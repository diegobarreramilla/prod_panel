package app

import (
	"strings"
	"testing"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/config"
	"github.com/diegobarreramilla/prod_panel/internal/github"
	"github.com/diegobarreramilla/prod_panel/internal/i18n"
	"github.com/diegobarreramilla/prod_panel/internal/notify"
	"github.com/diegobarreramilla/prod_panel/internal/store"
)

var en = i18n.Load("en")

func notifyConfig() config.Notify { return config.Default().Notify }

func TestReminders(t *testing.T) {
	day := time.Date(2026, 12, 10, 0, 0, 0, 0, time.Local)
	at := func(h, m int) time.Time { return day.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute) }
	tasks := []store.Task{
		{UID: "a", Text: "Call the bank", Due: "2026-12-10T17:00"},
		{UID: "b", Text: "Write notes", Due: "2026-12-10"},
		{UID: "c", Text: "Old", Due: "2026-12-08"},
		{UID: "d", Text: "Done", Due: "2026-12-10T12:00", Done: 1},
		{UID: "e", Text: "Someday"},
	}
	sum := summary{unpushed: []Unpushed{{Name: "prod_panel"}, {Name: "dotfiles"}}}
	st := noticeState{Sent: map[string]int64{}, Snoozed: map[string]int64{}}
	cfg := notifyConfig()
	plan := func(now time.Time) ([]string, time.Time, map[string]reminder) {
		all := reminders(tasks, sum, cfg, st, en, now)
		keys, next := dueReminders(all, st, now)
		return keys, next, all
	}

	// 08:00: nothing yet; the morning summary is next.
	keys, next, _ := plan(at(8, 0))
	if len(keys) != 0 || !next.Equal(at(9, 0)) {
		t.Fatal(keys, next)
	}
	// 09:00: one for today (b; a is later today too), one overdue (c).
	keys, next, all := plan(at(9, 0))
	if len(keys) != 1 || keys[0] != "morning:2026-12-10" || !next.Equal(at(16, 45)) {
		t.Fatal(keys, next)
	}
	if n := all[keys[0]].notice; n.Body != "2 for today · 1 overdue" {
		t.Fatalf("%+v", n)
	}
	st.Sent[keys[0]] = at(9, 0).Unix()

	// 16:45, 15 minutes before: with Done and Snooze.
	keys, _, all = plan(at(16, 45))
	if len(keys) != 1 || !strings.HasSuffix(keys[0], ":soon") {
		t.Fatal(keys)
	}
	n := all[keys[0]].notice
	if n.Key != "task:a" || n.Title != "Call the bank" || n.Body != "Due at 5:00 PM" || len(n.Actions) != 2 {
		t.Fatalf("%+v", n)
	}
	st.Sent[keys[0]] = 1

	// Started at 17:30, after it was due: said once, late; the "soon" one is
	// past its time and dropped.
	keys, next, all = plan(at(17, 30))
	if len(keys) != 1 || all[keys[0]].notice.Body != "Was due at 5:00 PM" || !next.Equal(at(18, 30)) {
		t.Fatal(keys, next)
	}
	st.Sent[keys[0]] = 1

	// Snoozed: again at the time asked.
	st.Snoozed["a"] = at(17, 45).Unix()
	if keys, next, _ = plan(at(17, 31)); len(keys) != 0 || !next.Equal(at(17, 45)) {
		t.Fatal(keys, next)
	}
	if keys, _, _ = plan(at(17, 46)); len(keys) != 1 || !strings.HasPrefix(keys[0], "snooze:a:") {
		t.Fatal(keys)
	}
	delete(st.Snoozed, "a")

	// 18:30: the work not pushed; hidden names stay hidden.
	keys, _, all = plan(at(18, 30))
	if n := all[keys[0]].notice; len(keys) != 1 || n.Title != "2 projects not pushed" || n.Body != "prod_panel, dotfiles" {
		t.Fatal(keys, n)
	}
	sum.private = true
	if n := reminders(tasks, sum, cfg, st, en, at(18, 30))[keys[0]].notice; n.Body != "" {
		t.Fatal("private:", n.Body)
	}
	// Too late for the evening summary: dropped, not said at midnight.
	if keys, _, _ = plan(at(23, 0)); len(keys) != 0 {
		t.Fatal(keys)
	}

	// Without lead time, only when due; switched off, nothing.
	cfg.TaskLeadMinutes = 0
	if _, ok := reminders(tasks, sum, cfg, st, en, at(8, 0))["task:a:2026-12-10T17:00:soon"]; ok {
		t.Fatal("no lead time")
	}
	cfg.Enabled = false
	if len(reminders(tasks, sum, cfg, st, en, at(9, 0))) != 0 {
		t.Fatal("disabled")
	}
}

func TestGitHubNotices(t *testing.T) {
	pr := func(n int, ci string) github.Pull {
		return github.Pull{Title: "PR", URL: "https://github.com/o/r/pull/" + string(rune('0'+n)), Repo: "o/r", Number: n, Author: "ana", CI: ci}
	}
	prev := &github.Data{Merged: 4, Pulls: []github.Pull{pr(1, "pending"), pr(2, "failure"), pr(3, "success")}, Reviews: []github.Pull{pr(5, "")}}
	next := &github.Data{Merged: 5, Pulls: []github.Pull{pr(1, "failure"), pr(2, "failure")}, Reviews: []github.Pull{pr(5, ""), pr(6, "")}}
	cfg := notifyConfig()
	got := githubNotices(prev, next, cfg, en)
	var keys []string
	for _, n := range got {
		keys = append(keys, n.Key)
	}
	// 1 starts failing (2 already was), 6 is a new review, 3 left and the
	// merged count went up.
	if strings.Join(keys, ",") != "ci,review,merged" {
		t.Fatal(keys)
	}
	if got[0].URL != pr(1, "").URL+"/checks" || got[0].Body != "r #1 · PR" || got[1].Title != "ana asks for your review" {
		t.Fatalf("%+v", got)
	}
	if githubNotices(nil, next, cfg, en) != nil {
		t.Fatal("the first sync is only a reference")
	}
	cfg.GitHubCI, cfg.GitHubMerged = false, false
	if got = githubNotices(prev, next, cfg, en); len(got) != 1 || got[0].Key != "review" {
		t.Fatal(got)
	}
	// Without the merged count going up, a closed pull request says nothing.
	cfg = notifyConfig()
	next.Merged = 4
	for _, n := range githubNotices(prev, next, cfg, en) {
		if n.Key == "merged" {
			t.Fatal("closed is not merged")
		}
	}
}

func TestGroup(t *testing.T) {
	l := []notify.Notice{{Title: "a"}, {Title: "b"}, {Title: "c"}}
	if len(group(l, nil, "")) != 3 {
		t.Fatal("three stay apart")
	}
	g := group(append(l, notify.Notice{Title: "d"}), func(n int) string { return en.N("notify.tasks_many", n, nil) }, "")
	if len(g) != 1 || g[0].Title != "4 tasks need you" || g[0].Body != "a · b · c…" {
		t.Fatal(g)
	}
}
