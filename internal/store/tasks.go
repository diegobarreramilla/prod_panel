package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/hlc"
)

// Task is a to-do item. Due is local time: "" (none), "2006-01-02" (any time
// that day) or "2006-01-02T15:04".
//
// ID is only meaningful on this device; UID is the same on every device. A
// deleted task stays as a tombstone, without its text, so that the deletion
// reaches the other devices; GCTombstones removes it later.
type Task struct {
	ID       int64  `json:"id"`
	UID      string `json:"uid"`
	Text     string `json:"text"`
	Priority int    `json:"priority"` // 0 none, 1 low, 2 medium, 3 high
	Due      string `json:"due"`
	Done     int64  `json:"done"` // unix seconds when completed, 0 while pending
	Created  int64  `json:"created"`
	Updated  int64  `json:"updated"` // of the last change, see package hlc
	Deleted  bool   `json:"deleted,omitempty"`
}

const taskColumns = `id,uid,text,priority,due,done,created,updated,deleted`

// migrateTasks brings the tasks table to the current layout. Version 1 added
// uid, updated and deleted, for syncing.
func migrateTasks(db *sql.DB) error {
	var version int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	if version >= 1 {
		return nil
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS tasks (
  id INTEGER PRIMARY KEY, text TEXT NOT NULL, priority INTEGER NOT NULL DEFAULT 0,
  due TEXT NOT NULL DEFAULT '', done INTEGER NOT NULL DEFAULT 0, created INTEGER NOT NULL)`); err != nil {
		return err
	}
	if _, err := tx.Exec(`SELECT uid FROM tasks LIMIT 0`); err != nil { // the first layout
		for _, c := range []string{`uid TEXT NOT NULL DEFAULT ''`, `updated INTEGER NOT NULL DEFAULT 0`, `deleted INTEGER NOT NULL DEFAULT 0`} {
			if _, err := tx.Exec(`ALTER TABLE tasks ADD COLUMN ` + c); err != nil {
				return err
			}
		}
	}
	// Existing tasks get an identity, dated when they were created.
	rows, err := tx.Query(`SELECT id,created FROM tasks WHERE uid=''`)
	if err != nil {
		return err
	}
	type pending struct{ id, created int64 }
	var old []pending
	for rows.Next() {
		var p pending
		if err := rows.Scan(&p.id, &p.created); err != nil {
			rows.Close()
			return err
		}
		old = append(old, p)
	}
	rows.Close()
	for _, p := range old {
		if _, err := tx.Exec(`UPDATE tasks SET uid=?,updated=? WHERE id=?`, newUID(), hlc.At(time.Unix(p.created, 0)), p.id); err != nil {
			return err
		}
	}
	for _, q := range []string{
		`CREATE UNIQUE INDEX IF NOT EXISTS tasks_uid ON tasks(uid)`,
		`CREATE INDEX IF NOT EXISTS tasks_updated ON tasks(updated)`,
		`PRAGMA user_version = 1`,
	} {
		if _, err := tx.Exec(q); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func newUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// lastUpdate is the newest timestamp stored, where the clock resumes.
func lastUpdate(db *sql.DB) (int64, error) {
	var last sql.NullInt64
	err := db.QueryRow(`SELECT MAX(updated) FROM tasks`).Scan(&last)
	return last.Int64, err
}

// Tasks returns the tasks that are not deleted, in no particular order.
func (s *Store) Tasks() ([]Task, error) {
	return s.tasks(`SELECT ` + taskColumns + ` FROM tasks WHERE deleted=0`)
}

// Changes returns every task changed after the timestamp since, tombstones
// included, oldest change first: what another device has not seen yet.
func (s *Store) Changes(since int64) ([]Task, error) {
	return s.tasks(`SELECT `+taskColumns+` FROM tasks WHERE updated>? ORDER BY updated,id`, since)
}

func (s *Store) tasks(q string, args ...any) ([]Task, error) {
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Task{}
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.UID, &t.Text, &t.Priority, &t.Due, &t.Done, &t.Created, &t.Updated, &t.Deleted); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// AddTask inserts t as a new task, filling in its ID, UID, update time and,
// if unset, its creation time.
func (s *Store) AddTask(t *Task) error {
	if t.Created == 0 {
		t.Created = time.Now().Unix()
	}
	t.UID, t.Updated, t.Deleted = newUID(), s.clock.Now(), false
	r, err := s.db.Exec(`INSERT INTO tasks(uid,text,priority,due,done,created,updated) VALUES(?,?,?,?,?,?,?)`,
		t.UID, t.Text, t.Priority, t.Due, t.Done, t.Created, t.Updated)
	if err == nil {
		t.ID, err = r.LastInsertId()
	}
	return err
}

// EditTask changes the text, priority and due date of t.ID.
func (s *Store) EditTask(t Task) error {
	_, err := s.db.Exec(`UPDATE tasks SET text=?,priority=?,due=?,updated=? WHERE id=? AND deleted=0`,
		t.Text, t.Priority, t.Due, s.clock.Now(), t.ID)
	return err
}

// SetDone marks a task completed at the given time, or pending with zero.
func (s *Store) SetDone(id int64, at time.Time) error {
	var done int64
	if !at.IsZero() {
		done = at.Unix()
	}
	_, err := s.db.Exec(`UPDATE tasks SET done=?,updated=? WHERE id=? AND deleted=0`, done, s.clock.Now(), id)
	return err
}

// DeleteTask leaves a tombstone in place of the task.
func (s *Store) DeleteTask(id int64) error {
	_, err := s.db.Exec(`UPDATE tasks SET deleted=1,text='',updated=? WHERE id=? AND deleted=0`, s.clock.Now(), id)
	return err
}

// PurgeDone deletes the tasks completed at or before t and says how many there were.
func (s *Store) PurgeDone(t time.Time) (int64, error) {
	r, err := s.db.Exec(`UPDATE tasks SET deleted=1,text='',updated=? WHERE deleted=0 AND done>0 AND done<=?`,
		s.clock.Now(), t.Unix())
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

// GCTombstones forgets deletions made before t. A device that has not synced
// since then needs a full copy.
func (s *Store) GCTombstones(t time.Time) error {
	_, err := s.db.Exec(`DELETE FROM tasks WHERE deleted=1 AND updated<?`, hlc.At(t))
	return err
}

var errNoUID = errors.New("store: task without uid")

// Merge applies tasks from another device: the latest change to each task
// wins, by timestamp. The caller checks their contents first. It returns how
// many changed here.
func (s *Store) Merge(remote []Task) (int, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	changed := 0
	for _, r := range remote {
		if r.UID == "" {
			return 0, errNoUID
		}
		if r.Deleted {
			r.Text = ""
		}
		var l Task
		err := tx.QueryRow(`SELECT `+taskColumns+` FROM tasks WHERE uid=?`, r.UID).
			Scan(&l.ID, &l.UID, &l.Text, &l.Priority, &l.Due, &l.Done, &l.Created, &l.Updated, &l.Deleted)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			// Unknown tombstones are kept too, in case the task arrives later
			// from a third device.
			_, err = tx.Exec(`INSERT INTO tasks(uid,text,priority,due,done,created,updated,deleted) VALUES(?,?,?,?,?,?,?,?)`,
				r.UID, r.Text, r.Priority, r.Due, r.Done, r.Created, r.Updated, r.Deleted)
		case err != nil:
		case newer(r, l):
			_, err = tx.Exec(`UPDATE tasks SET text=?,priority=?,due=?,done=?,created=?,updated=?,deleted=? WHERE id=?`,
				r.Text, r.Priority, r.Due, r.Done, r.Created, r.Updated, r.Deleted, l.ID)
		default:
			continue // ours is the latest
		}
		if err != nil {
			return 0, err
		}
		changed++
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	for _, r := range remote {
		s.clock.Observe(r.Updated)
	}
	return changed, nil
}

// newer says whether a should replace b. Equal timestamps, from two devices
// at once, are settled by the contents, so that both devices agree.
func newer(a, b Task) bool {
	if a.Updated != b.Updated {
		return a.Updated > b.Updated
	}
	key := func(t Task) string {
		return fmt.Sprintf("%t\x00%d\x00%d\x00%s\x00%s", t.Deleted, t.Done, t.Priority, t.Due, t.Text)
	}
	return key(a) > key(b)
}
