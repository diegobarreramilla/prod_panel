// Package tasks holds the rules for to-do items that every device shares:
// what a valid task is, how tasks are ordered and the task commands.
package tasks

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/diegobarreramilla/prod_panel/internal/store"
)

const (
	MaxText = 300 // runes
	dueTime = "2006-01-02T15:04"
)

var ErrInvalid = errors.New("task: invalid")

// Clean trims the text and checks every field, as the CLI and the
// socket accept tasks from anywhere.
func Clean(t *store.Task) error {
	t.Text = strings.Join(strings.Fields(t.Text), " ")
	if t.Text == "" || utf8.RuneCountInString(t.Text) > MaxText {
		return fmt.Errorf("%w: text must have 1 to %d characters", ErrInvalid, MaxText)
	}
	if t.Priority < 0 || t.Priority > 3 {
		return fmt.Errorf("%w: priority must be 0 to 3", ErrInvalid)
	}
	if t.Due != "" && DueAt(t.Due).IsZero() {
		return fmt.Errorf("%w: due must be YYYY-MM-DD or YYYY-MM-DDTHH:MM", ErrInvalid)
	}
	return nil
}

// DueAt is when a due date ends: its time, or the end of a date without one.
// Zero when it does not parse.
func DueAt(due string) time.Time {
	if t, err := time.ParseInLocation(dueTime, due, time.Local); err == nil {
		return t
	}
	if t, err := time.ParseInLocation(time.DateOnly, due, time.Local); err == nil {
		return t.AddDate(0, 0, 1).Add(-time.Second)
	}
	return time.Time{}
}

// Sort puts pending tasks first, by priority, then due date (undated
// last), then age; completed ones follow, the latest first.
func Sort(l []store.Task) {
	key := func(t store.Task) string { // sorts as text
		if t.Due == "" {
			return "~"
		}
		if len(t.Due) == len(time.DateOnly) {
			return t.Due + "T24:00" // after any time that day
		}
		return t.Due
	}
	slices.SortStableFunc(l, func(a, b store.Task) int {
		switch {
		case (a.Done == 0) != (b.Done == 0):
			if a.Done == 0 {
				return -1
			}
			return 1
		case a.Done != 0:
			return cmpInt(b.Done, a.Done)
		case a.Priority != b.Priority:
			return b.Priority - a.Priority
		}
		if c := strings.Compare(key(a), key(b)); c != 0 {
			return c
		}
		return cmpInt(a.Created, b.Created)
	})
}

func cmpInt(a, b int64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// Command runs "task <verb> <json>": add {task}, edit {task}, and done,
// undo or delete with an id.
func Command(st *store.Store, c string, now time.Time) (handled bool, err error) {
	verb, arg, ok := strings.Cut(strings.TrimPrefix(c, "task "), " ")
	if !strings.HasPrefix(c, "task ") || !ok {
		return false, nil
	}
	switch verb {
	case "add", "edit":
		var t store.Task
		if err := json.Unmarshal([]byte(arg), &t); err != nil {
			return true, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		if err := Clean(&t); err != nil {
			return true, err
		}
		if verb == "edit" {
			return true, st.EditTask(t)
		}
		t.ID, t.Done, t.Created = 0, 0, now.Unix()
		return true, st.AddTask(&t)
	case "done", "undo", "delete":
		var id int64
		if err := json.Unmarshal([]byte(arg), &id); err != nil {
			return true, fmt.Errorf("%w: id: %v", ErrInvalid, err)
		}
		switch verb {
		case "done":
			return true, st.SetDone(id, now)
		case "undo":
			return true, st.SetDone(id, time.Time{})
		}
		return true, st.DeleteTask(id)
	}
	return true, fmt.Errorf("%w: unknown command %q", ErrInvalid, verb)
}

// Expired says whether some task was completed longer than keep ago, so that
// purging only touches the database when there is something to delete.
func Expired(l []store.Task, keep time.Duration, now time.Time) bool {
	if keep <= 0 {
		return false
	}
	return slices.ContainsFunc(l, func(t store.Task) bool { return t.Done > 0 && now.Sub(time.Unix(t.Done, 0)) >= keep })
}
