package tracker

import (
	"context"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/diegobarreramilla/prod_panel/internal/gitlocal"
)

// maxDirs bounds our share of the user's inotify watches.
const maxDirs = 20000

const rescanEvery = 10 * time.Minute

// BeatFunc receives activity; git marks signals that may mean a new commit.
type BeatFunc func(project string, t time.Time, git bool)

type Watcher struct {
	beat  BeatFunc
	roots chan []string
	w     *fsnotify.Watcher
	dirs  map[string]string // watched dir -> project
	full  bool
}

func NewWatcher(beat BeatFunc) *Watcher {
	return &Watcher{beat: beat, roots: make(chan []string, 1)}
}

// SetRoots replaces the folders being watched.
func (w *Watcher) SetRoots(r []string) {
	select {
	case <-w.roots:
	default:
	}
	w.roots <- r
}

func (w *Watcher) Run(ctx context.Context) error {
	var roots []string
	tick := time.NewTicker(rescanEvery)
	defer tick.Stop()
	if err := w.reset(); err != nil {
		return err
	}
	defer func() { w.w.Close() }()
	for {
		select {
		case <-ctx.Done():
			return nil
		case roots = <-w.roots:
			w.w.Close()
			if err := w.reset(); err != nil {
				return err
			}
			w.scan(roots)
		case <-tick.C:
			w.scan(roots)
		case ev, ok := <-w.w.Events:
			if ok {
				w.handle(ev)
			}
		case err, ok := <-w.w.Errors:
			if ok {
				log.Printf("watch: %v", err)
			}
		}
	}
}

func (w *Watcher) reset() (err error) {
	w.dirs, w.full = map[string]string{}, false
	w.w, err = fsnotify.NewWatcher()
	return err
}

func (w *Watcher) scan(roots []string) {
	for _, repo := range gitlocal.Discover(roots) {
		w.addTree(repo, repo)
		// logs/ does not exist until the first commit, so watch its parent too.
		w.add(filepath.Join(repo, ".git"), repo)
		w.add(filepath.Join(repo, ".git", "logs"), repo)
	}
}

func (w *Watcher) addTree(dir, project string) {
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if p != project && gitlocal.SkipDir(d.Name()) {
			return fs.SkipDir
		}
		if !w.add(p, project) {
			return fs.SkipAll
		}
		return nil
	})
}

func (w *Watcher) add(dir, project string) bool {
	if _, ok := w.dirs[dir]; ok {
		return true
	}
	if w.full {
		return false
	}
	if len(w.dirs) >= maxDirs {
		w.full = true
		log.Printf("watch: limit of %d folders reached; the rest is not tracked", maxDirs)
		return false
	}
	if err := w.w.Add(dir); err != nil {
		if !os.IsNotExist(err) {
			log.Printf("watch %s: %v", dir, err)
		}
		return true
	}
	w.dirs[dir] = project
	return true
}

func (w *Watcher) handle(ev fsnotify.Event) {
	dir, name := filepath.Split(ev.Name)
	dir = filepath.Clean(dir)
	if ev.Has(fsnotify.Remove) || ev.Has(fsnotify.Rename) {
		delete(w.dirs, ev.Name) // the kernel already dropped the watch
	}
	project, ok := w.dirs[dir]
	if !ok {
		return
	}
	gitDir := filepath.Join(project, ".git")
	if dir == gitDir {
		if name == "logs" && ev.Has(fsnotify.Create) {
			w.add(ev.Name, project)
			w.beat(project, time.Now(), true)
		}
		return
	}
	if dir == filepath.Join(gitDir, "logs") {
		if name == "HEAD" {
			w.beat(project, time.Now(), true)
		}
		return
	}
	if ev.Has(fsnotify.Create) {
		if st, err := os.Lstat(ev.Name); err == nil && st.IsDir() {
			if !gitlocal.SkipDir(name) {
				w.addTree(ev.Name, project)
			}
			return
		}
	}
	if (ev.Has(fsnotify.Write) || ev.Has(fsnotify.Create)) && !noise(name) {
		w.beat(project, time.Now(), false)
	}
}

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
