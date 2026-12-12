package app

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/config"
	"github.com/diegobarreramilla/prod_panel/internal/github"
	"github.com/diegobarreramilla/prod_panel/internal/store"
)

func TestBuildFocus(t *testing.T) {
	now := time.Date(2026, 3, 10, 15, 0, 0, 0, time.Local)
	mid := startOfDay(now)
	f := buildFocus([]store.Session{
		{Project: "/x/a", Start: mid.Add(-time.Hour), End: mid.Add(time.Hour)},
		{Project: "/x/b", Start: mid.Add(9 * time.Hour), End: mid.Add(12 * time.Hour)},
	}, now, 4, "/x/b")
	if f.Today != 4*3600 || f.Week[5].Seconds != 3600 || len(f.Week) != 7 || f.Goal != 4*3600 ||
		f.Project != "b" || len(f.Top) != 2 || f.Top[0].Name != "b" {
		t.Fatalf("%+v", f)
	}
}

func TestApplyKeepsCacheOnErrorAndBacksOff(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "x.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	d := &daemon{st: st, cfg: config.Default()}
	d.apply(fetchResult{data: &github.Data{Login: "ana"}}, time.Now())
	if d.gh.Status != statusOK || st.Get(cacheKey) == nil || d.nextPoll() != 2*time.Minute {
		t.Fatalf("%+v", d.gh)
	}
	for range 20 {
		d.apply(fetchResult{err: errors.New("offline")}, time.Now())
	}
	if d.gh.Status != statusError || d.gh.Data == nil || d.nextPoll() != maxBackoff {
		t.Fatalf("%+v %v", d.gh, d.nextPoll())
	}
	d.apply(fetchResult{disconnected: true}, time.Now())
	if d.gh.Data != nil || st.Get(cacheKey) != nil {
		t.Fatal("logging out must drop cached data")
	}
}

func TestApplyWaitsForNetworkAtBoot(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "x.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	d := &daemon{st: st, cfg: config.Default(), gh: GitHub{Status: statusLoading}}
	boot := time.Now()
	off := fetchResult{err: &github.Error{Code: "offline", Detail: "tls"}}
	d.apply(off, boot)
	if d.gh.Status != statusLoading || d.nextPoll() != offlineRetry {
		t.Fatalf("first offline error must not be shown: %+v %v", d.gh, d.nextPoll())
	}
	d.apply(off, boot.Add(10*time.Second))
	if d.gh.Status != statusLoading || d.nextPoll() != 2*offlineRetry {
		t.Fatalf("%+v %v", d.gh, d.nextPoll())
	}
	for range 10 {
		d.apply(off, boot.Add(offlineGrace))
	}
	if d.gh.Status != statusError || d.gh.ErrorCode != "offline" || d.nextPoll() != 2*time.Minute {
		t.Fatalf("a lasting outage is shown, retried at the normal interval: %+v %v", d.gh, d.nextPoll())
	}
	d.apply(fetchResult{data: &github.Data{Login: "ana"}}, boot.Add(3*time.Minute))
	if d.gh.Status != statusOK || !d.offlineSince.IsZero() || d.nextPoll() != 2*time.Minute {
		t.Fatalf("%+v", d.gh)
	}
}

// With private repositories asked for, a token without "repo" asks to connect
// again and keeps its data; unknown scopes ask for nothing.
func TestScopeNotice(t *testing.T) {
	d := &daemon{cfg: config.Default()}
	d.gh = GitHub{Status: statusOK, Data: &github.Data{Login: "ana", Scopes: []string{"read:user"}}}
	if g := d.githubSnapshot(); g.ErrorCode != "" {
		t.Fatal("public only:", g.ErrorCode)
	}
	d.cfg.GitHub.Private = true
	if g := d.githubSnapshot(); g.ErrorCode != ErrScope || g.Status != statusOK || g.Data == nil {
		t.Fatalf("%+v", g)
	}
	if d.gh.ErrorCode != "" {
		t.Fatal("the daemon's own state must not change")
	}
	for _, s := range [][]string{{"read:user", "repo"}, nil} {
		d.gh.Data.Scopes = s
		if g := d.githubSnapshot(); g.ErrorCode != "" {
			t.Fatalf("%v: %s", s, g.ErrorCode)
		}
	}
}
