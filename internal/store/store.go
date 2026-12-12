// Package store persists work sessions, tasks and the GitHub cache in SQLite.
package store

import (
	"database/sql"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"github.com/diegobarreramilla/prod_panel/internal/hlc"
)

type Store struct {
	db    *sql.DB
	clock *hlc.Clock // stamps every change to a task
}

type Session struct {
	ID         int64
	Project    string // absolute path
	Start, End time.Time
}

const schema = `
CREATE TABLE IF NOT EXISTS sessions (
  id INTEGER PRIMARY KEY, project TEXT NOT NULL,
  start INTEGER NOT NULL, "end" INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS sessions_end ON sessions("end");
CREATE TABLE IF NOT EXISTS kv (k TEXT PRIMARY KEY, v BLOB NOT NULL);`

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(3000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	if err := migrateTasks(db); err != nil {
		db.Close()
		return nil, err
	}
	last, err := lastUpdate(db)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db, hlc.New(last)}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// Save inserts se when its ID is zero, otherwise updates its end.
func (s *Store) Save(se *Session) error {
	if se.ID != 0 {
		_, err := s.db.Exec(`UPDATE sessions SET "end"=? WHERE id=?`, se.End.Unix(), se.ID)
		return err
	}
	r, err := s.db.Exec(`INSERT INTO sessions(project,start,"end") VALUES(?,?,?)`,
		se.Project, se.Start.Unix(), se.End.Unix())
	if err == nil {
		se.ID, err = r.LastInsertId()
	}
	return err
}

// Since returns sessions ending at or after t, oldest first.
func (s *Store) Since(t time.Time) ([]Session, error) {
	return s.query(`SELECT id,project,start,"end" FROM sessions WHERE "end">=? ORDER BY "end",id`, t.Unix())
}

// Last returns the most recent session, or nil.
func (s *Store) Last() (*Session, error) {
	l, err := s.query(`SELECT id,project,start,"end" FROM sessions ORDER BY "end" DESC, id DESC LIMIT 1`)
	if err != nil || len(l) == 0 {
		return nil, err
	}
	return &l[0], nil
}

func (s *Store) query(q string, args ...any) ([]Session, error) {
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Session
	for rows.Next() {
		var se Session
		var a, b int64
		if err := rows.Scan(&se.ID, &se.Project, &a, &b); err != nil {
			return nil, err
		}
		se.Start, se.End = time.Unix(a, 0), time.Unix(b, 0)
		out = append(out, se)
	}
	return out, rows.Err()
}

func (s *Store) Get(k string) []byte {
	var v []byte
	s.db.QueryRow(`SELECT v FROM kv WHERE k=?`, k).Scan(&v)
	return v
}

func (s *Store) Set(k string, v []byte) error {
	_, err := s.db.Exec(`INSERT INTO kv VALUES(?,?) ON CONFLICT(k) DO UPDATE SET v=excluded.v`, k, v)
	return err
}

func (s *Store) Delete(k string) error {
	_, err := s.db.Exec(`DELETE FROM kv WHERE k=?`, k)
	return err
}
