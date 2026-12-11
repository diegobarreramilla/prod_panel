package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/store"
)

func TestCleanTask(t *testing.T) {
	ok := store.Task{Text: "  write   the\tdocs ", Priority: 3, Due: "2026-12-10T09:30"}
	if err := CleanTask(&ok); err != nil || ok.Text != "write the docs" {
		t.Fatal(ok, err)
	}
	for _, bad := range []store.Task{
		{Text: "   "},
		{Text: "x", Priority: 4},
		{Text: "x", Priority: -1},
		{Text: "x", Due: "tomorrow"},
		{Text: "x", Due: "2026-13-01"},
		{Text: string(make([]rune, maxTaskText+1))},
	} {
		if CleanTask(&bad) == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestSortTasks(t *testing.T) {
	l := []store.Task{
		{ID: 1, Priority: 1},
		{ID: 2, Priority: 3, Due: "2026-12-11"},
		{ID: 3, Priority: 3, Due: "2026-12-11T10:00"},
		{ID: 4, Priority: 3, Done: 100},
		{ID: 5, Priority: 0, Due: "2026-12-01"},
		{ID: 6, Priority: 3},
		{ID: 7, Done: 200},
		{ID: 8, Priority: 1, Created: -1},
	}
	sortTasks(l)
	var got []int64
	for _, x := range l {
		got = append(got, x.ID)
	}
	// Priority, then due date (a date without time ends that day; none is
	// last), then age; completed after, latest first.
	want := []int64{3, 2, 6, 8, 1, 5, 7, 4}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestTaskCommands(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.Local)
	run := func(c string) error {
		t.Helper()
		handled, err := taskCommand(st, c, now)
		if !handled {
			t.Fatalf("%q not handled", c)
		}
		return err
	}
	if h, _ := taskCommand(st, "set panel.theme \"nord\"", now); h {
		t.Fatal("config commands are not tasks")
	}
	if err := run(`task add {"text":"a","priority":2,"due":"2026-12-12","done":5,"id":9}`); err != nil {
		t.Fatal(err)
	}
	if run(`task add {"text":""}`) == nil || run(`task add nope`) == nil || run(`task fly 1`) == nil {
		t.Fatal("bad commands must fail")
	}
	l, _ := st.Tasks()
	if len(l) != 1 || l[0].Done != 0 || l[0].Created != now.Unix() || l[0].Due != "2026-12-12" {
		t.Fatal("add must ignore id and done:", l)
	}
	id := l[0].ID
	run(`task edit {"id":1,"text":"b","priority":3,"due":""}`)
	run("task done 1")
	l, _ = st.Tasks()
	if l[0].ID != id || l[0].Text != "b" || l[0].Priority != 3 || l[0].Due != "" || l[0].Done != now.Unix() {
		t.Fatal(l)
	}

	keep := 3 * time.Hour
	if expired(l, keep, now.Add(keep-time.Second)) || !expired(l, keep, now.Add(keep+time.Second)) || expired(l, 0, now.Add(1000*time.Hour)) {
		t.Fatal("expired")
	}
	if n, _ := st.PurgeDone(now.Add(-time.Second)); n != 0 {
		t.Fatal("purged too soon")
	}
	run("task undo 1")
	if n, _ := st.PurgeDone(now.Add(time.Hour)); n != 0 {
		t.Fatal("purged a pending task")
	}
	run("task delete 1")
	if l, _ = st.Tasks(); len(l) != 0 {
		t.Fatal(l)
	}
}
