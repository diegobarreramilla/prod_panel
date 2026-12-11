package store

import "time"

// Task is a to-do item. Due is local time: "" (none), "2006-01-02" (any time
// that day) or "2006-01-02T15:04".
type Task struct {
	ID       int64  `json:"id"`
	Text     string `json:"text"`
	Priority int    `json:"priority"` // 0 none, 1 low, 2 medium, 3 high
	Due      string `json:"due"`
	Done     int64  `json:"done"` // unix seconds when completed, 0 while pending
	Created  int64  `json:"created"`
}

const taskSchema = `
CREATE TABLE IF NOT EXISTS tasks (
  id INTEGER PRIMARY KEY, text TEXT NOT NULL, priority INTEGER NOT NULL DEFAULT 0,
  due TEXT NOT NULL DEFAULT '', done INTEGER NOT NULL DEFAULT 0, created INTEGER NOT NULL);`

// Tasks returns every task, in no particular order.
func (s *Store) Tasks() ([]Task, error) {
	rows, err := s.db.Query(`SELECT id,text,priority,due,done,created FROM tasks`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Task{}
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Text, &t.Priority, &t.Due, &t.Done, &t.Created); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// AddTask inserts t, filling in its ID and, if unset, its creation time.
func (s *Store) AddTask(t *Task) error {
	if t.Created == 0 {
		t.Created = time.Now().Unix()
	}
	r, err := s.db.Exec(`INSERT INTO tasks(text,priority,due,done,created) VALUES(?,?,?,?,?)`,
		t.Text, t.Priority, t.Due, t.Done, t.Created)
	if err == nil {
		t.ID, err = r.LastInsertId()
	}
	return err
}

// EditTask changes the text, priority and due date of t.ID.
func (s *Store) EditTask(t Task) error {
	_, err := s.db.Exec(`UPDATE tasks SET text=?,priority=?,due=? WHERE id=?`, t.Text, t.Priority, t.Due, t.ID)
	return err
}

// SetDone marks a task completed at the given time, or pending with zero.
func (s *Store) SetDone(id int64, at time.Time) error {
	var done int64
	if !at.IsZero() {
		done = at.Unix()
	}
	_, err := s.db.Exec(`UPDATE tasks SET done=? WHERE id=?`, done, id)
	return err
}

func (s *Store) DeleteTask(id int64) error {
	_, err := s.db.Exec(`DELETE FROM tasks WHERE id=?`, id)
	return err
}

// PurgeDone deletes the tasks completed at or before t and says how many there were.
func (s *Store) PurgeDone(t time.Time) (int64, error) {
	r, err := s.db.Exec(`DELETE FROM tasks WHERE done>0 AND done<=?`, t.Unix())
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}
