package gitlocal

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDiscover(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"a/.git", "b/c/.git", "a/nested/.git", "node_modules/x/.git", "1/2/3/4/.git", "1/2/3/4b/5/.git"} {
		os.MkdirAll(filepath.Join(root, d), 0o755)
	}
	got := Discover([]string{root, root})
	want := []string{"1/2/3/4", "a", "b/c"}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != filepath.Join(root, want[i]) {
			t.Fatalf("got %v", got)
		}
	}
	if RepoRoot(filepath.Join(root, "b/c/d/e")) != filepath.Join(root, "b/c") {
		t.Fatal("RepoRoot")
	}
}

func TestCommitsSince(t *testing.T) {
	repo := t.TempDir()
	os.MkdirAll(filepath.Join(repo, ".git/logs"), 0o755)
	now := time.Now()
	line := func(at time.Time, msg string) string {
		return fmt.Sprintf("0 1 Ana B <a@b.c> %d +0100\t%s\n", at.Unix(), msg)
	}
	log := line(now.Add(-48*time.Hour), "commit: old") + line(now, "commit (initial): x") +
		line(now, "commit: y") + line(now, "commit (amend): y") + line(now, "pull: Fast-forward") + line(now, "commit (merge): z")
	os.WriteFile(filepath.Join(repo, ".git/logs/HEAD"), []byte(log), 0o644)
	if n := CommitsSince(repo, now.Add(-time.Hour)); n != 3 {
		t.Fatalf("got %d", n)
	}
}
