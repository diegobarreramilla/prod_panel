package tracker

import (
	"path/filepath"
	"strings"
	"time"
)

const rescanEvery = 10 * time.Minute

// BeatFunc receives activity; git marks signals that may mean a new commit.
type BeatFunc func(project string, t time.Time, git bool)

// noise reports files that programs write without anyone at the keyboard.
func noise(name string) bool {
	if strings.HasPrefix(name, ".") || strings.HasSuffix(name, "~") {
		return true
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".log", ".tmp", ".swp", ".swx", ".pid", ".lock", ".db", ".db-wal", ".db-shm",
		".db-journal", ".sqlite", ".sqlite3", ".sqlite-wal", ".sqlite-shm", ".o", ".pyc", ".class":
		return true
	}
	return false
}
