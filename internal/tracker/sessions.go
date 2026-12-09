// Package tracker turns file, git and editor activity into work sessions.
package tracker

import (
	"log"
	"sync"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/store"
)

// leadIn is credited to the first signal after a break: something was being
// done before the first save.
const leadIn = time.Minute

// minStep avoids a database write for every event in a burst.
const minStep = 15 * time.Second

// Sessions builds one global timeline: at any instant at most one project is
// being worked on, so totals never count the same minute twice.
type Sessions struct {
	mu   sync.Mutex
	st   *store.Store
	last *store.Session
	idle time.Duration
}

func NewSessions(st *store.Store, idle time.Duration) (*Sessions, error) {
	last, err := st.Last()
	return &Sessions{st: st, last: last, idle: idle}, err
}

func (s *Sessions) SetIdle(d time.Duration) { s.mu.Lock(); s.idle = d; s.mu.Unlock() }

// Beat records activity on project at t and reports whether anything changed.
func (s *Sessions) Beat(project string, t time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.last
	if l != nil {
		gap := t.Sub(l.End)
		if gap < 0 || (gap < minStep && l.Project == project) {
			return false
		}
		if gap <= s.idle {
			l.End = t // the time up to now belongs to the previous project
			s.save(l)
			if l.Project != project {
				s.last = &store.Session{Project: project, Start: t, End: t}
				s.save(s.last)
			}
			return true
		}
	}
	start := t.Add(-leadIn)
	if l != nil && l.End.After(start) {
		start = l.End
	}
	s.last = &store.Session{Project: project, Start: start, End: t}
	s.save(s.last)
	return true
}

func (s *Sessions) save(se *store.Session) {
	if err := s.st.Save(se); err != nil {
		log.Printf("sessions: %v", err)
	}
}

// Current returns the project in progress, or "".
func (s *Sessions) Current(now time.Time) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.last == nil || now.Sub(s.last.End) > s.idle {
		return ""
	}
	return s.last.Project
}

// Overlap is the time se spends inside [from, to).
func Overlap(se store.Session, from, to time.Time) time.Duration {
	a, b := se.Start, se.End
	if a.Before(from) {
		a = from
	}
	if b.After(to) {
		b = to
	}
	return max(b.Sub(a), 0)
}
