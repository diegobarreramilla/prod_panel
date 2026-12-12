package store

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/hlc"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestMigrateFirstLayout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db")
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	// As feat/tasks created it, before syncing existed.
	for _, q := range []string{
		`CREATE TABLE tasks (id INTEGER PRIMARY KEY, text TEXT NOT NULL, priority INTEGER NOT NULL DEFAULT 0,
		  due TEXT NOT NULL DEFAULT '', done INTEGER NOT NULL DEFAULT 0, created INTEGER NOT NULL)`,
		`INSERT INTO tasks(text,priority,due,done,created) VALUES('a',3,'2026-12-24',0,1765000000),('b',0,'',1765100000,1765000100)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()

	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	l, _ := s.Tasks()
	if len(l) != 2 || l[0].UID == "" || l[0].UID == l[1].UID || l[0].Text != "a" || l[0].Due != "2026-12-24" {
		t.Fatal(l)
	}
	if !hlc.Time(l[0].Updated).Equal(time.Unix(1765000000, 0)) {
		t.Fatal("updated must start at creation:", hlc.Time(l[0].Updated))
	}
	// The clock resumes after what is stored, and opening again changes nothing.
	uid := l[0].UID
	s.Close()
	if s, err = Open(path); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if l, _ = s.Tasks(); l[0].UID != uid {
		t.Fatal("migrated twice")
	}
	n := Task{Text: "c"}
	s.AddTask(&n)
	if n.Updated <= l[1].Updated {
		t.Fatal("clock went back")
	}
}

func TestTombstones(t *testing.T) {
	s := open(t)
	a, b := Task{Text: "a"}, Task{Text: "b", Done: time.Now().Add(-5 * time.Hour).Unix()}
	s.AddTask(&a)
	s.AddTask(&b)

	s.DeleteTask(a.ID)
	c, _ := s.Changes(b.Updated)
	since := c[0].Updated
	if len(c) != 1 || c[0].UID != a.UID || !c[0].Deleted {
		t.Fatal("only the deletion is new:", c)
	}
	if n, _ := s.PurgeDone(time.Now().Add(-3 * time.Hour)); n != 1 {
		t.Fatal("purge", n)
	}
	if l, _ := s.Tasks(); len(l) != 0 {
		t.Fatal("deleted tasks are not listed:", l)
	}
	// Deleting again, or editing a deleted task, changes nothing.
	s.DeleteTask(a.ID)
	s.EditTask(Task{ID: a.ID, Text: "back"})
	s.SetDone(a.ID, time.Now())

	if c, _ = s.Changes(since); len(c) != 1 || c[0].UID != b.UID {
		t.Fatal("then only the purge:", c)
	}
	all, _ := s.Changes(0)
	if len(all) != 2 || !all[0].Deleted || !all[1].Deleted || all[0].Text != "" || all[0].Updated > all[1].Updated {
		t.Fatal("both are tombstones, without their text, oldest first:", all)
	}

	s.GCTombstones(time.Now().Add(-time.Hour))
	if all, _ = s.Changes(0); len(all) != 2 {
		t.Fatal("recent tombstones are kept")
	}
	s.GCTombstones(time.Now().Add(time.Hour))
	if all, _ = s.Changes(0); len(all) != 0 {
		t.Fatal("old tombstones are forgotten:", all)
	}
}

// Two devices editing apart end up with the same tasks once each takes the
// other's changes.
func TestMerge(t *testing.T) {
	pc, phone := open(t), open(t)
	sync := func(from, to *Store, since int64) {
		t.Helper()
		c, err := from.Changes(since)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := to.Merge(c); err != nil {
			t.Fatal(err)
		}
	}
	a, b := Task{Text: "call the bank", Priority: 3}, Task{Text: "buy coffee"}
	pc.AddTask(&a)
	pc.AddTask(&b)
	sync(pc, phone, 0)
	l, _ := phone.Tasks()
	if len(l) != 2 {
		t.Fatal(l)
	}
	var pa, pb Task // the phone's copies, with its own ids
	for _, x := range l {
		if x.UID == a.UID {
			pa = x
		} else {
			pb = x
		}
	}
	if pa.Text != a.Text || pa.Priority != 3 || pa.Updated != a.Updated {
		t.Fatal(pa)
	}

	// Offline, the phone completes a and deletes b; later, the PC edits a.
	phone.SetDone(pa.ID, time.Now())
	phone.DeleteTask(pb.ID)
	time.Sleep(2 * time.Millisecond)
	pc.EditTask(Task{ID: a.ID, Text: "call the bank at 10", Priority: 2})

	sync(phone, pc, 0)
	sync(pc, phone, 0)
	for _, s := range []*Store{pc, phone} {
		l, _ := s.Tasks()
		// Per task, the last change wins: the PC's edit replaces the whole task.
		if len(l) != 1 || l[0].Text != "call the bank at 10" || l[0].Done != 0 {
			t.Fatal(l)
		}
	}

	// Taking the same changes twice, or older ones, changes nothing.
	c, _ := pc.Changes(0)
	if n, _ := phone.Merge(c); n != 0 {
		t.Fatal("merged again:", n)
	}
	// After merging, a new change on the phone is later than everything seen.
	n := Task{Text: "new"}
	phone.AddTask(&n)
	for _, x := range c {
		if n.Updated <= x.Updated {
			t.Fatal("clock did not move past the PC")
		}
	}
	if _, err := phone.Merge([]Task{{Text: "x"}}); err == nil {
		t.Fatal("a task without uid must be refused")
	}
}

func TestNewerTie(t *testing.T) {
	a := Task{Updated: 5, Text: "a"}
	b := Task{Updated: 5, Text: "b"}
	if newer(a, b) == newer(b, a) {
		t.Fatal("a tie must have one winner, the same on every device")
	}
	if !newer(Task{Updated: 6}, b) || newer(b, Task{Updated: 6}) {
		t.Fatal("later wins")
	}
}
