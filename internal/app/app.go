// Package app wires the trackers, GitHub and the socket together.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/diegobarreramilla/prod_panel/internal/config"
	"github.com/diegobarreramilla/prod_panel/internal/github"
	"github.com/diegobarreramilla/prod_panel/internal/gitlocal"
	"github.com/diegobarreramilla/prod_panel/internal/i18n"
	"github.com/diegobarreramilla/prod_panel/internal/ipc"
	"github.com/diegobarreramilla/prod_panel/internal/notify"
	"github.com/diegobarreramilla/prod_panel/internal/remote"
	"github.com/diegobarreramilla/prod_panel/internal/store"
	"github.com/diegobarreramilla/prod_panel/internal/tasks"
	"github.com/diegobarreramilla/prod_panel/internal/tracker"
	"github.com/diegobarreramilla/prod_panel/internal/update"
	"github.com/diegobarreramilla/prod_panel/internal/version"
)

const (
	cacheKey   = "github"
	maxBackoff = 15 * time.Minute
	// minFetchGap keeps the refresh button from hammering the API.
	minFetchGap  = 10 * time.Second
	repoCacheTTL = 10 * time.Minute
	// At boot or after resume the network takes a while (DHCP, captive
	// portals): offline errors are retried quickly and only shown once they
	// have lasted offlineGrace.
	offlineRetry = 5 * time.Second
	offlineGrace = 90 * time.Second
	// Deleted tasks are remembered this long, for devices that sync late.
	tombstoneTTL = 30 * 24 * time.Hour
)

// daemon state is owned by the goroutine in Run.
type daemon struct {
	st       *store.Store
	sess     *tracker.Sessions
	srv      *ipc.Server
	cfgPath  string
	cfg      config.Config
	cfgErr   string
	gh       GitHub
	failures int
	// offlineSince is when the current run of offline errors began.
	offlineSince time.Time
	repos        []string
	reposAt      time.Time
	commits      int
	unpushed     unpushedTracker
	tasks        []store.Task // sorted, as published
	gcAt         time.Time    // of the last cleanup of deleted tasks
	notifier     notify.Notifier
	notes        noticeState
	tr           *i18n.Texts // for notifications
	phone        *remote.Server
	look         lookState // the shared look's stamps (look.go)
	pairQR       []string  // of the pairing in progress
	fw           fwState
	update       *update.Release // newer than this build, see update.go
}

// activity is a signal from the trackers; git means there may be a new commit.
type activity struct {
	project string
	git     bool
}

type fetchResult struct {
	data         *github.Data
	source       string // of the token, see github.Lookup
	disconnected bool
	err          error
}

func Run(ctx context.Context) error {
	cfgDir, err := config.Dir()
	if err != nil {
		return err
	}
	d := &daemon{cfgPath: filepath.Join(cfgDir, "config.toml"), gh: GitHub{Status: statusLoading}}
	if d.cfg, err = config.Load(d.cfgPath); err != nil {
		log.Printf("config: %v", err)
		d.cfgErr = err.Error()
	}

	dirty := make(chan activity, 64)
	cmds := make(chan string, 8)
	// Listening first guarantees a single instance before the database is used.
	if d.srv, err = ipc.Listen(ipc.SocketPath(), func(c string) {
		select {
		case cmds <- c:
		case <-ctx.Done():
		}
	}); err != nil {
		return err
	}
	defer d.srv.Close()

	if d.st, err = store.Open(filepath.Join(config.DataDir(), "prodpanel.db")); err != nil {
		return err
	}
	defer d.st.Close()
	if d.sess, err = tracker.NewSessions(d.st, d.idle()); err != nil {
		return err
	}
	d.loadTasks()
	d.purgeTasks(time.Now())
	d.loadNotices()
	d.tr = i18n.Load(d.cfg.General.Language)
	// Buttons pressed on a notification come back as commands.
	d.notifier = notify.New(func(key, action string) {
		select {
		case cmds <- "notice " + action + " " + key:
		case <-ctx.Done():
		}
	})
	defer d.notifier.Close()
	pushes, looks, phoneChanged := make(chan pushRequest), make(chan lookRequest), make(chan struct{}, 1)
	d.loadLook()
	d.fw = newFwState()
	d.startPhone(pushes, looks, phoneChanged)
	if d.phone != nil {
		defer d.phone.Close()
	}
	if b := d.st.Get(cacheKey); b != nil {
		var c github.Data
		if json.Unmarshal(b, &c) == nil {
			d.setData(&c)
		}
	}

	beat := func(project string, t time.Time, git bool) {
		if d.sess.Beat(project, t) || git {
			select {
			case dirty <- activity{project, git}:
			default:
			}
		}
	}
	w := tracker.NewWatcher(beat)
	w.SetRoots(d.cfg.Tracking.ProjectRoots())
	go func() {
		if err := w.Run(ctx); err != nil {
			log.Printf("watch: %v", err)
		}
	}()
	var editors atomic.Bool
	editors.Store(d.cfg.Tracking.Editors)
	go tracker.WatchEditors(ctx, filepath.Dir(cfgDir), editors.Load, beat)

	cfgChanged := make(chan struct{}, 1)
	go watchFile(ctx, d.cfgPath, cfgChanged)

	results := make(chan fetchResult, 1)
	fetching, again := false, false
	var lastFetch time.Time
	fetch := func() {
		if fetching {
			return
		}
		fetching, lastFetch = true, time.Now()
		prev := d.gh.Data
		go func() { results <- fetchGitHub(ctx, prev) }()
	}
	checked := make(chan map[string]gitlocal.Unpushed, 1)
	check := func() {
		if repos := d.unpushed.start(d.repos, time.Now()); len(repos) > 0 {
			go func() { checked <- checkRepos(ctx, repos) }()
		}
	}
	logins := make(chan loginEvent, 1)
	loginGen, stopLogin := 0, context.CancelFunc(func() {})
	defer func() { stopLogin() }()
	poll := time.NewTimer(0)
	reminder := time.NewTimer(0)
	defer reminder.Stop()
	// After anything that may change what to remind, or when.
	remind := func() { reminder.Reset(d.remind(time.Now())) }
	minute := time.NewTicker(time.Minute)
	defer minute.Stop()
	updates := make(chan updateResult, 1)
	updateTimer := time.NewTimer(firstUpdateCheck)
	defer updateTimer.Stop()

	reload := func() {
		c, err := config.Load(d.cfgPath)
		if err != nil {
			d.cfgErr = err.Error() // keep the last good configuration
		} else {
			old := d.cfg
			d.cfg, d.cfgErr = c, ""
			d.restampLook(time.Now())
			d.tr = i18n.Load(c.General.Language)
			d.sess.SetIdle(d.idle())
			editors.Store(c.Tracking.Editors)
			a, b := old.Tracking.ProjectRoots(), c.Tracking.ProjectRoots()
			if !equal(a, b) {
				d.reposAt = time.Time{}
				w.SetRoots(b)
			}
		}
		d.publish()
	}

	d.countCommits()
	check()
	d.publish()
	for {
		select {
		case <-ctx.Done():
			return nil
		case a := <-dirty:
			d.unpushed.touch(a.project)
			if a.git {
				d.countCommits()
				check()
			}
			d.publish()
		case <-minute.C:
			d.countCommits() // also rolls over at midnight
			check()
			d.purgeTasks(time.Now())
			if d.phone != nil {
				d.phone.Expire(time.Now())
				// Opened by hand, or Windows' own prompt answered.
				if on, _ := d.phone.Status(); on && d.fw.st.Blocked {
					d.checkFirewall()
				}
			}
			d.publish()
		case r := <-checked:
			d.unpushed.finish(r)
			d.publish()
		case <-poll.C:
			fetch()
		case <-updateTimer.C:
			if d.wantsUpdates() {
				go checkUpdate(ctx, updates)
			}
			updateTimer.Reset(update.Every)
		case r := <-updates:
			if d.notifier != nil {
				d.send(d.foundUpdate(r))
			} else {
				d.foundUpdate(r)
			}
			d.publish()
		case r := <-results:
			fetching = false
			d.apply(r, time.Now())
			d.publish()
			next := d.nextPoll()
			if again {
				again, next = false, 0
			}
			poll.Reset(next)
		case c := <-cmds:
			switch {
			case c == "reload-token" && fetching:
				again = true // the fetch in flight may hold the old token
			case c == "reload-token", c == "refresh" && time.Since(lastFetch) > minFetchGap:
				fetch()
			case c == "logout":
				// The token kept by ProdPanel; one from gh or the environment stays.
				if err := github.DeleteToken(); err != nil {
					log.Printf("github logout: %v", err)
				}
				if fetching {
					again = true
				} else {
					fetch()
				}
			case c == "login", c == "login cancel":
				stopLogin()
				loginGen++
				d.gh.Login = nil
				if c == "login" {
					lctx, cancel := context.WithCancel(ctx)
					stopLogin = cancel
					go runLogin(lctx, loginGen, loginScope(d.cfg.GitHub.Private), logins)
				}
				d.publish()
			case d.phoneCommand(c, time.Now()):
				d.publish()
			case strings.HasPrefix(c, "notice "):
				f := strings.Fields(c)
				if len(f) == 3 {
					d.noticeAction(f[1], f[2], time.Now())
					d.publish()
					remind()
				}
			default:
				if handled, err := tasks.Command(d.st, c, time.Now()); handled {
					if err != nil {
						log.Printf("%v", err)
					}
					d.loadTasks()
					d.publish()
					remind()
				} else if handled, err := configCommand(d.cfgPath, c); err != nil {
					log.Printf("%v", err)
				} else if handled {
					reload()
					remind()
				}
			}
		case <-cfgChanged:
			reload()
			remind()
		case <-reminder.C:
			remind()
		case r := <-pushes:
			r.reply <- d.mergeFromPhone(r.tasks)
			d.publish()
			remind()
		case r := <-looks:
			changed, err := d.applyLook(r.change)
			if changed {
				reload()
			}
			b, _ := json.Marshal(d.phoneLook())
			r.reply <- lookReply{b, err}
		case <-phoneChanged:
			d.publish()
		case e := <-d.fw.done:
			d.firewallEvent(e)
			d.publish()
		case e := <-logins:
			if e.gen != loginGen {
				continue // replaced or cancelled
			}
			if e.code != nil {
				d.gh.Login = e.code
			}
			if e.done {
				d.gh.Login = nil
				d.finishLogin(e)
				if e.err == nil && fetching {
					again = true
				} else if e.err == nil {
					fetch()
				}
			}
			d.publish()
		}
	}
}

// configCommand runs "set <section.key> <json>" and "reset <section.key>...".
func configCommand(path, c string) (handled bool, err error) {
	verb, rest, _ := strings.Cut(c, " ")
	switch verb {
	case "set":
		key, value, _ := strings.Cut(rest, " ")
		return true, config.Set(path, key, []byte(value))
	case "reset":
		return true, config.Reset(path, strings.Fields(rest)...)
	}
	return false, nil
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (d *daemon) idle() time.Duration {
	return time.Duration(d.cfg.Tracking.IdleMinutes) * time.Minute
}

func fetchGitHub(ctx context.Context, prev *github.Data) fetchResult {
	tok, source, err := github.Lookup()
	if err != nil {
		return fetchResult{err: &github.Error{Code: "keyring", Detail: err.Error()}}
	}
	if tok == "" {
		return fetchResult{disconnected: true}
	}
	data, err := github.Fetch(ctx, github.Endpoint, tok, time.Now())
	if err == nil {
		github.LoadAvatars(ctx, data, prev)
	}
	return fetchResult{data: data, source: source, err: err}
}

// finishLogin keeps the token of a finished login, or says why there is none.
func (d *daemon) finishLogin(e loginEvent) {
	err := e.err
	if err == nil {
		if err = github.SaveToken(e.token); err != nil {
			err = &github.Error{Code: "keyring", Detail: err.Error()}
		}
	}
	if err == nil {
		return
	}
	log.Printf("github login: %v", err)
	var ge *github.Error
	if errors.As(err, &ge) {
		d.gh.ErrorCode, d.gh.Error = ge.Code, ge.Detail
	} else {
		d.gh.ErrorCode, d.gh.Error = "", err.Error()
	}
}

func (d *daemon) apply(r fetchResult, now time.Time) {
	// A login in progress outlives the sync.
	defer func(login *github.DeviceCode) { d.gh.Login = login }(d.gh.Login)
	var ge *github.Error
	offline := r.err != nil && errors.As(r.err, &ge) && ge.Code == "offline"
	if !offline {
		d.offlineSince = time.Time{}
	} else if d.offlineSince.IsZero() {
		d.offlineSince = now
	}
	switch {
	case offline && now.Sub(d.offlineSince) < offlineGrace:
		// Probably still connecting: keep the current status and data.
		d.failures++
		log.Printf("github: %v (retrying)", r.err)
	case r.disconnected:
		d.failures = 0
		d.gh = GitHub{Status: statusDisconnected}
		d.st.Delete(cacheKey)
	case r.err != nil:
		d.failures++
		log.Printf("github: %v", r.err)
		// Keep the cached data.
		d.gh.Status, d.gh.ErrorCode, d.gh.Error = statusError, "", r.err.Error()
		if errors.As(r.err, &ge) {
			d.gh.ErrorCode, d.gh.Error = ge.Code, ge.Detail
		}
	default:
		d.failures = 0
		prev := d.gh.Data
		d.gh = GitHub{Status: statusOK, Source: r.source}
		d.setData(r.data)
		if d.notifier != nil {
			d.send(githubNotices(prev, r.data, d.cfg.Notify, d.tr))
		}
		if b, err := json.Marshal(r.data); err == nil {
			d.st.Set(cacheKey, b)
		}
	}
}

func (d *daemon) setData(g *github.Data) {
	d.gh.Data, d.gh.Streak = g, github.Streak(g.Days)
}

func (d *daemon) nextPoll() time.Duration {
	p := time.Duration(d.cfg.GitHub.PollSeconds) * time.Second
	if !d.offlineSince.IsZero() {
		// Waiting for the network: 5 s, 10 s, 20 s... up to the normal interval.
		r := offlineRetry
		for i := 1; i < d.failures && r < p; i++ {
			r *= 2
		}
		return min(r, p)
	}
	for i := 0; i < d.failures && p < maxBackoff; i++ {
		p = min(p*2, maxBackoff)
	}
	return p
}

func (d *daemon) countCommits() {
	now := time.Now()
	if now.Sub(d.reposAt) > repoCacheTTL {
		d.repos, d.reposAt = gitlocal.Discover(d.cfg.Tracking.ProjectRoots()), now
	}
	d.commits = 0
	for _, r := range d.repos {
		d.commits += gitlocal.CommitsSince(r, startOfDay(now))
	}
}

func usualRoots() []string {
	out := []string{} // [] rather than null for the UI
	for _, r := range config.UsualRoots() {
		out = append(out, config.ShortPath(r))
	}
	return out
}

func (d *daemon) loadTasks() {
	l, err := d.st.Tasks()
	if err != nil {
		log.Printf("store: %v", err)
		return
	}
	tasks.Sort(l)
	d.tasks = l
}

// purgeTasks deletes the tasks completed longer ago than the user keeps them
// and, once a day, forgets old deletions.
func (d *daemon) purgeTasks(now time.Time) {
	if now.Sub(d.gcAt) >= 24*time.Hour {
		d.gcAt = now
		if err := d.st.GCTombstones(now.Add(-tombstoneTTL)); err != nil {
			log.Printf("store: %v", err)
		}
	}
	keep := time.Duration(d.cfg.Tasks.KeepHours) * time.Hour
	if !tasks.Expired(d.tasks, keep, now) {
		return
	}
	if _, err := d.st.PurgeDone(now.Add(-keep)); err != nil {
		log.Printf("store: %v", err)
	}
	d.loadTasks()
}

func (d *daemon) publish() {
	now := time.Now()
	sessions, err := d.st.Since(startOfDay(now).AddDate(0, 0, -6))
	if err != nil {
		log.Printf("store: %v", err)
	}
	focus := buildFocus(sessions, now, d.cfg.Tracking.DailyGoalHours, d.sess.Current(now))
	b, err := json.Marshal(Snapshot{
		Protocol: Protocol,
		Config:   d.cfg, ConfigError: d.cfgErr, Version: version.Version, Update: d.updateSnapshot(), UsualRoots: usualRoots(), CommitsToday: d.commits, Unpushed: d.unpushed.list(), GitHub: d.githubSnapshot(), Tasks: d.tasks,
		Focus: focus, Phone: d.phoneSnapshot(focus),
	})
	if err != nil {
		log.Printf("snapshot: %v", err)
		return
	}
	d.srv.Publish(b)
}

// watchFile signals when path changes. It watches the folder because editors
// replace files instead of writing to them.
func watchFile(ctx context.Context, path string, out chan<- struct{}) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		log.Printf("config watch: %v", err)
		return
	}
	defer w.Close()
	if err := w.Add(filepath.Dir(path)); err != nil {
		log.Printf("config watch: %v", err)
		return
	}
	var settle <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-w.Events:
			if !ok {
				return
			}
			if ev.Name == path && !ev.Has(fsnotify.Chmod) {
				settle = time.After(150 * time.Millisecond)
			}
		case <-settle:
			// Never recreate the defaults while an editor is mid-replace.
			if _, err := os.Stat(path); err == nil {
				select {
				case out <- struct{}{}:
				default:
				}
			}
		}
	}
}
