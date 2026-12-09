package app

import (
	"reflect"
	"testing"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/gitlocal"
)

func TestUnpushedTracker(t *testing.T) {
	var u unpushedTracker
	now := time.Now()
	repos := []string{"/a", "/b", "/c"}
	if got := u.start(repos, now); len(got) != 3 {
		t.Fatal("the first check covers everything:", got)
	}
	u.touch("/c")
	if u.start(repos, now) != nil {
		t.Fatal("one check at a time")
	}
	u.finish(map[string]gitlocal.Unpushed{"/a": {Commits: 1}, "/b": {}, "/c": {}})
	if got := u.start(repos, now); !reflect.DeepEqual(got, []string{"/a", "/c"}) {
		t.Fatal("listed and touched only:", got)
	}
	u.finish(map[string]gitlocal.Unpushed{"/a": {}, "/c": {Changes: 2}})
	if l := u.list(); len(l) != 1 || l[0].Name != "c" || l[0].Changes != 2 {
		t.Fatal(l)
	}
	if got := u.start(repos, now.Add(fullCheckEvery)); len(got) != 3 {
		t.Fatal("full check:", got)
	}
	u.finish(nil)
	u.start([]string{"/a"}, now.Add(fullCheckEvery))
	if len(u.list()) != 0 {
		t.Fatal("a repository no longer watched must go")
	}
}
