package app

import (
	"cmp"
	"context"
	"path/filepath"
	"slices"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/gitlocal"
)

// unpushedTracker decides which repositories to ask git about: those with
// activity, those already listed (a push leaves no trace we watch) and, now and
// then, all of them.
type unpushedTracker struct {
	found    map[string]gitlocal.Unpushed
	touched  map[string]bool
	lastFull time.Time
	busy     bool
}

const fullCheckEvery = 10 * time.Minute

func (t *unpushedTracker) touch(repo string) {
	if t.touched == nil {
		t.touched = map[string]bool{}
	}
	t.touched[repo] = true
}

// start returns the repositories to check; the caller must then call finish.
// It returns none while a check is under way.
func (t *unpushedTracker) start(repos []string, now time.Time) []string {
	if t.busy {
		return nil
	}
	for r := range t.found {
		if !slices.Contains(repos, r) {
			delete(t.found, r)
		}
	}
	due := repos
	if now.Sub(t.lastFull) < fullCheckEvery {
		due = nil
		for _, r := range repos {
			if _, listed := t.found[r]; listed || t.touched[r] {
				due = append(due, r)
			}
		}
	} else {
		t.lastFull = now
	}
	t.touched = nil
	t.busy = len(due) > 0
	return due
}

func (t *unpushedTracker) finish(results map[string]gitlocal.Unpushed) {
	t.busy = false
	if t.found == nil {
		t.found = map[string]gitlocal.Unpushed{}
	}
	for r, u := range results {
		if u.Any() {
			t.found[r] = u
		} else {
			delete(t.found, r)
		}
	}
}

// list puts commits before mere changes, the most first.
func (t *unpushedTracker) list() []Unpushed {
	out := []Unpushed{}
	for r, u := range t.found {
		out = append(out, Unpushed{filepath.Base(r), gitlocal.GitHubURL(r), u.Commits, u.Changes})
	}
	slices.SortFunc(out, func(a, b Unpushed) int {
		return cmp.Or(cmp.Compare(b.Commits, a.Commits), cmp.Compare(b.Changes, a.Changes),
			cmp.Compare(a.Name, b.Name), cmp.Compare(a.URL, b.URL))
	})
	return out
}

// checkRepos includes repositories that fail, as having nothing to push.
func checkRepos(ctx context.Context, repos []string) map[string]gitlocal.Unpushed {
	out := map[string]gitlocal.Unpushed{}
	for _, r := range repos {
		u, err := gitlocal.CheckUnpushed(ctx, r)
		if err != nil {
			u = gitlocal.Unpushed{}
		}
		out[r] = u
	}
	return out
}
