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
	d.apply(fetchResult{data: &github.Data{Login: "ana"}})
	if d.gh.Status != statusOK || st.Get(cacheKey) == nil || d.nextPoll() != 2*time.Minute {
		t.Fatalf("%+v", d.gh)
	}
	for range 20 {
		d.apply(fetchResult{err: errors.New("offline")})
	}
	if d.gh.Status != statusError || d.gh.Data == nil || d.nextPoll() != maxBackoff {
		t.Fatalf("%+v %v", d.gh, d.nextPoll())
	}
	d.apply(fetchResult{disconnected: true})
	if d.gh.Data != nil || st.Get(cacheKey) != nil {
		t.Fatal("logging out must drop cached data")
	}
}
