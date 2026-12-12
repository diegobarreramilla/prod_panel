package app

import (
	"encoding/json"
	"log"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/config"
	"github.com/diegobarreramilla/prod_panel/internal/github"
	"github.com/diegobarreramilla/prod_panel/internal/i18n"
	"github.com/diegobarreramilla/prod_panel/internal/notify"
	"github.com/diegobarreramilla/prod_panel/internal/store"
	"github.com/diegobarreramilla/prod_panel/internal/tasks"
)

const (
	noticesKey = "notices"
	snoozeFor  = 15 * time.Minute
	// More notices than this at once become one.
	maxNotices = 3
	// Timers stop while the computer sleeps: wake at least this often, so that
	// a reminder is never later than this after resuming.
	maxReminderWait = time.Minute
)

// noticeState is what has been notified, kept across restarts so that nothing
// is said twice.
type noticeState struct {
	Sent    map[string]int64 `json:"sent"`    // key → unix time
	Snoozed map[string]int64 `json:"snoozed"` // task uid → unix time to remind again
}

// reminder is something to say at a time of day. A notice without a title
// has nothing to say (an empty summary) and is only marked as done.
type reminder struct {
	at     time.Time
	grace  time.Duration // how late it may still be shown, e.g. after a restart
	notice notify.Notice
}

// summary holds what the summaries talk about.
type summary struct {
	unpushed []Unpushed
	private  bool // hide project names
}

func taskActions(tr *i18n.Texts) []notify.Action {
	return []notify.Action{{ID: "done", Label: tr.T("notify.done", nil)}, {ID: "snooze", Label: tr.T("notify.snooze", nil)}}
}

// reminders lists today's reminders, by key: tasks about to be due and due,
// snoozed ones and the two summaries. Sent or not; see dueReminders.
func reminders(list []store.Task, sum summary, cfg config.Notify, st noticeState, tr *i18n.Texts, now time.Time) map[string]reminder {
	out := map[string]reminder{}
	if !cfg.Enabled {
		return out
	}
	lead := time.Duration(cfg.TaskLeadMinutes) * time.Minute
	dueText := func(due time.Time) string {
		if now.Sub(due) < 5*time.Minute {
			return tr.T("notify.task_due", nil)
		}
		return tr.T("notify.task_late", map[string]any{"time": tr.Clock(due)})
	}
	for _, t := range list {
		if t.Done != 0 {
			continue
		}
		task := func(body string) notify.Notice {
			return notify.Notice{Key: "task:" + t.UID, Title: t.Text, Body: body, Actions: taskActions(tr)}
		}
		if until, ok := st.Snoozed[t.UID]; ok {
			at := time.Unix(until, 0)
			out["snooze:"+t.UID+":"+at.Format(time.RFC3339)] = reminder{at, 12 * time.Hour, task(tr.T("notify.task_snoozed", nil))}
		}
		if t.Due == "" || len(t.Due) == len(time.DateOnly) {
			continue // undated, or any time that day: the morning summary covers it
		}
		due := tasks.DueAt(t.Due)
		key := "task:" + t.UID + ":" + t.Due
		if lead > 0 {
			out[key+":soon"] = reminder{due.Add(-lead), lead, task(tr.T("notify.task_soon", map[string]any{"time": tr.Clock(due)}))}
		}
		out[key+":due"] = reminder{due, 12 * time.Hour, task(dueText(due))}
	}

	today := startOfDay(now)
	day := today.Format(time.DateOnly)
	if h, m, ok := config.ClockTime(cfg.Morning); ok {
		at := today.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute)
		var forToday, overdue int
		for _, t := range list {
			switch {
			case t.Done != 0 || t.Due == "":
			case tasks.DueAt(t.Due).Before(at):
				overdue++
			case strings.HasPrefix(t.Due, day):
				forToday++
			}
		}
		n := notify.Notice{Key: "morning"}
		if forToday+overdue > 0 {
			parts := []string{}
			if forToday > 0 {
				parts = append(parts, tr.N("notify.morning_today", forToday, nil))
			}
			if overdue > 0 {
				parts = append(parts, tr.N("notify.morning_overdue", overdue, nil))
			}
			n.Title, n.Body = tr.T("notify.morning", nil), strings.Join(parts, " · ")
		}
		out["morning:"+day] = reminder{at, 6 * time.Hour, n}
	}
	if h, m, ok := config.ClockTime(cfg.Evening); ok {
		at := today.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute)
		n := notify.Notice{Key: "evening"}
		if len(sum.unpushed) > 0 {
			n.Title = tr.N("notify.evening", len(sum.unpushed), nil)
			if !sum.private {
				names := []string{}
				for _, u := range sum.unpushed {
					names = append(names, u.Name)
				}
				n.Body = strings.Join(names, ", ")
			}
		}
		out["evening:"+day] = reminder{at, 3 * time.Hour, n}
	}
	return out
}

// dueReminders picks, among all, the keys of those to show now, oldest first,
// and says when the next one is due (zero if none).
func dueReminders(all map[string]reminder, st noticeState, now time.Time) (keys []string, next time.Time) {
	for k, r := range all {
		switch {
		case st.Sent[k] != 0:
		case r.at.After(now):
			if next.IsZero() || r.at.Before(next) {
				next = r.at
			}
		case now.Sub(r.at) <= r.grace:
			keys = append(keys, k)
		}
	}
	slices.SortFunc(keys, func(a, b string) int {
		if c := all[a].at.Compare(all[b].at); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
	return keys, next
}

// group turns more than maxNotices notices into a single one.
func group(l []notify.Notice, title func(n int) string, url string) []notify.Notice {
	if len(l) <= maxNotices {
		return l
	}
	titles := []string{}
	for _, n := range l[:maxNotices] {
		titles = append(titles, n.Title)
	}
	return []notify.Notice{{Key: "group", Title: title(len(l)), Body: strings.Join(titles, " · ") + "…", URL: url}}
}

// githubNotices compares two syncs: a check that starts failing on a pull
// request of the user's, a review newly requested, a pull request merged.
// Without a previous sync there is nothing to compare with.
func githubNotices(prev, next *github.Data, cfg config.Notify, tr *i18n.Texts) []notify.Notice {
	if prev == nil || next == nil || !cfg.Enabled {
		return nil
	}
	byURL := func(l []github.Pull) map[string]github.Pull {
		m := map[string]github.Pull{}
		for _, p := range l {
			m[p.URL] = p
		}
		return m
	}
	name := func(p github.Pull) string {
		return p.Repo[strings.LastIndex(p.Repo, "/")+1:] + " #" + strconv.Itoa(p.Number) + " · " + p.Title
	}
	was, now := byURL(prev.Pulls), byURL(next.Pulls)
	var out []notify.Notice
	if cfg.GitHubCI {
		for _, p := range next.Pulls {
			if old, ok := was[p.URL]; p.CI == "failure" && (!ok || old.CI != "failure") {
				out = append(out, notify.Notice{Key: "ci", Title: tr.T("notify.ci_failed", nil), Body: name(p), URL: p.URL + "/checks"})
			}
		}
	}
	if cfg.GitHubReviews {
		asked := byURL(prev.Reviews)
		for _, p := range next.Reviews {
			if _, ok := asked[p.URL]; !ok {
				out = append(out, notify.Notice{Key: "review", Title: tr.T("notify.review", map[string]any{"author": p.Author}), Body: name(p), URL: p.URL})
			}
		}
	}
	// A pull request that leaves the open ones while the merged count goes up
	// was merged; as many as the count went up.
	if merged := next.Merged - prev.Merged; cfg.GitHubMerged && merged > 0 {
		for _, p := range prev.Pulls {
			if _, open := now[p.URL]; !open && merged > 0 {
				merged--
				out = append(out, notify.Notice{Key: "merged", Title: tr.T("notify.merged", nil), Body: name(p), URL: p.URL})
			}
		}
	}
	return group(out, func(n int) string { return tr.N("notify.github_many", n, nil) }, "https://github.com/pulls")
}

// --- in the daemon ---

func (d *daemon) loadNotices() {
	d.notes = noticeState{Sent: map[string]int64{}, Snoozed: map[string]int64{}}
	if b := d.st.Get(noticesKey); b != nil {
		json.Unmarshal(b, &d.notes)
	}
	if d.notes.Sent == nil {
		d.notes.Sent = map[string]int64{}
	}
	if d.notes.Snoozed == nil {
		d.notes.Snoozed = map[string]int64{}
	}
}

// saveNotices keeps the state small: what was sent in the last days, and
// snoozes of tasks still pending.
func (d *daemon) saveNotices(now time.Time) {
	for k, at := range d.notes.Sent {
		if now.Sub(time.Unix(at, 0)) > 72*time.Hour {
			delete(d.notes.Sent, k)
		}
	}
	for uid, until := range d.notes.Snoozed {
		pending := slices.ContainsFunc(d.tasks, func(t store.Task) bool { return t.UID == uid && t.Done == 0 })
		if !pending || now.Sub(time.Unix(until, 0)) > 24*time.Hour {
			delete(d.notes.Snoozed, uid)
		}
	}
	if b, err := json.Marshal(d.notes); err == nil {
		d.st.Set(noticesKey, b)
	}
}

// remind shows the reminders that are due and returns how long to wait for
// the next one.
func (d *daemon) remind(now time.Time) time.Duration {
	all := reminders(d.tasks, summary{d.unpushed.list(), d.cfg.Panel.Private}, d.cfg.Notify, d.notes, d.tr, now)
	keys, next := dueReminders(all, d.notes, now)
	if len(keys) > 0 {
		var taskNotes, other []notify.Notice
		for _, k := range keys {
			d.notes.Sent[k] = now.Unix()
			switch n := all[k].notice; {
			case n.Title == "":
			case strings.HasPrefix(n.Key, "task:"):
				taskNotes = append(taskNotes, n)
			default:
				other = append(other, n)
			}
		}
		taskNotes = group(taskNotes, func(n int) string { return d.tr.N("notify.tasks_many", n, nil) }, "")
		d.send(append(taskNotes, other...))
		d.saveNotices(now)
	}
	wait := maxReminderWait
	if !next.IsZero() {
		wait = min(wait, next.Sub(now))
	}
	return max(wait, time.Second)
}

func (d *daemon) send(l []notify.Notice) {
	for _, n := range l {
		if err := d.notifier.Send(n); err != nil {
			log.Printf("notify: %v", err)
		}
	}
}

// noticeAction runs a button pressed on a task's notification: "done" or
// "snooze", with the notice's key, "task:<uid>".
func (d *daemon) noticeAction(action, key string, now time.Time) {
	uid, ok := strings.CutPrefix(key, "task:")
	if !ok {
		return
	}
	i := slices.IndexFunc(d.tasks, func(t store.Task) bool { return t.UID == uid })
	if i < 0 {
		return
	}
	switch action {
	case "done":
		if err := d.st.SetDone(d.tasks[i].ID, now); err != nil {
			log.Printf("store: %v", err)
		}
		d.loadTasks()
	case "snooze":
		d.notes.Snoozed[uid] = now.Add(snoozeFor).Unix()
	}
	d.saveNotices(now)
}
