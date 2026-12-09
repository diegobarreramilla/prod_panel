package tracker

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/store"
)

func newSessions(t *testing.T) (*Sessions, *store.Store) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "x.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	s, err := NewSessions(st, 10*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	return s, st
}

func TestSessionsTimeline(t *testing.T) {
	s, st := newSessions(t)
	t0 := time.Unix(1_800_000_000, 0)
	at := func(m int) time.Time { return t0.Add(time.Duration(m) * time.Minute) }

	s.Beat("/a", at(0))  // starts with 1 min lead-in
	s.Beat("/a", at(5))  // a: 6 min
	s.Beat("/b", at(8))  // a: 9 min, b begins
	s.Beat("/b", at(12)) // b: 4 min
	s.Beat("/a", at(3))  // in the past: ignored
	s.Beat("/b", at(60)) // break: new session, 1 min

	got := map[string]time.Duration{}
	all, _ := st.Since(time.Unix(0, 0))
	for _, se := range all {
		got[se.Project] += se.End.Sub(se.Start)
	}
	if got["/a"] != 9*time.Minute || got["/b"] != 5*time.Minute {
		t.Fatalf("got %v", got)
	}
	if s.Current(at(65)) != "/b" || s.Current(at(90)) != "" {
		t.Fatal("current project")
	}
}

func TestSessionsSurviveRestart(t *testing.T) {
	s, st := newSessions(t)
	t0 := time.Unix(1_800_000_000, 0)
	s.Beat("/a", t0)
	s2, _ := NewSessions(st, 10*time.Minute)
	s2.Beat("/a", t0.Add(5*time.Minute))
	all, _ := st.Since(time.Unix(0, 0))
	if len(all) != 1 || all[0].End.Sub(all[0].Start) != 6*time.Minute {
		t.Fatalf("got %+v", all)
	}
}

func TestOverlapSplitsMidnight(t *testing.T) {
	mid := time.Date(2026, 1, 2, 0, 0, 0, 0, time.Local)
	se := store.Session{Start: mid.Add(-20 * time.Minute), End: mid.Add(10 * time.Minute)}
	if Overlap(se, mid.AddDate(0, 0, -1), mid) != 20*time.Minute ||
		Overlap(se, mid, mid.AddDate(0, 0, 1)) != 10*time.Minute ||
		Overlap(se, mid.AddDate(0, 0, 5), mid.AddDate(0, 0, 6)) != 0 {
		t.Fatal("overlap")
	}
}

func TestWatcher(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	for _, d := range []string{".git", "src", "node_modules/x"} {
		os.MkdirAll(filepath.Join(repo, d), 0o755)
	}
	type hit struct {
		p   string
		git bool
	}
	hits := make(chan hit, 100)
	w := NewWatcher(func(p string, _ time.Time, git bool) { hits <- hit{p, git} })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { w.Run(ctx); close(done) }()
	defer func() { cancel(); <-done }()
	w.SetRoots([]string{root})
	time.Sleep(200 * time.Millisecond)

	write := func(p string) { os.WriteFile(filepath.Join(repo, p), []byte("x"), 0o644) }
	expect := func(p string, want, git bool) {
		t.Helper()
		write(p)
		time.Sleep(150 * time.Millisecond)
		got := false
		for len(hits) > 0 {
			if h := <-hits; h.p == repo && h.git == git {
				got = true
			}
		}
		if got != want {
			t.Errorf("%s: got %v want %v", p, got, want)
		}
	}
	expect("src/main.go", true, false)
	expect("node_modules/x/a.js", false, false)
	expect("src/app.log", false, false)
	expect(".git/index", false, true)
	os.Mkdir(filepath.Join(repo, ".git/logs"), 0o755) // first commit in a new repository
	time.Sleep(150 * time.Millisecond)
	expect(".git/logs/HEAD", true, true)
	expect(".git/logs/HEAD", true, true)
	os.Mkdir(filepath.Join(repo, "new"), 0o755)
	time.Sleep(150 * time.Millisecond)
	expect("new/file.go", true, false)
}

func TestEditors(t *testing.T) {
	dir := t.TempDir()
	ws := filepath.Join(dir, "Code", "User", "workspaceStorage", "abc")
	os.MkdirAll(ws, 0o755)
	db := filepath.Join(ws, "state.vscdb")
	os.WriteFile(db, nil, 0o644)
	folder := `{"folder":"file:///nope/mi%20app"}`
	if runtime.GOOS == "windows" {
		folder = `{"folder":"file:///c%3A/nope/mi%20app"}`
	}
	os.WriteFile(filepath.Join(ws, "workspace.json"), []byte(folder), 0o644)
	var hits []string
	seen := map[string]time.Time{}
	poll := func() { pollEditors(dir, seen, func(p string, _ time.Time) { hits = append(hits, p) }) }
	poll()
	poll()
	if len(hits) != 0 {
		t.Fatal("old state must not count")
	}
	os.Chtimes(db, time.Now(), time.Now().Add(time.Minute))
	poll()
	want := "/nope/mi app"
	if runtime.GOOS == "windows" {
		want = `C:\nope\mi app`
	}
	if len(hits) != 1 || hits[0] != want {
		t.Fatalf("got %v", hits)
	}
}
