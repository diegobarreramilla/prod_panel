package gitlocal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCheckUnpushed(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	dir := t.TempDir()
	repo, bare := filepath.Join(dir, "repo"), filepath.Join(dir, "bare")
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	expect := func(step string, commits, changes int) {
		t.Helper()
		u, err := CheckUnpushed(context.Background(), repo)
		if err != nil || u.Commits != commits || u.Changes != changes {
			t.Fatalf("%s: %+v %v", step, u, err)
		}
	}
	os.Mkdir(repo, 0o755)
	run("init", "-q")
	run("init", "-q", "--bare", bare)
	if _, err := CheckUnpushed(context.Background(), repo); err != errNoRemote {
		t.Fatal(err)
	}
	run("remote", "add", "origin", bare)
	expect("empty", 0, 0)
	os.WriteFile(filepath.Join(repo, "a"), nil, 0o644)
	os.WriteFile(filepath.Join(repo, "b"), nil, 0o644)
	expect("untracked", 0, 2)
	run("add", "-A")
	run("commit", "-qm", "x")
	expect("committed, never pushed", 1, 0)
	run("push", "-q", "origin", "HEAD")
	expect("pushed without upstream", 0, 0)
	run("switch", "-qc", "topic")
	run("commit", "-q", "--allow-empty", "-m", "y")
	os.Remove(filepath.Join(repo, "a"))
	expect("new branch", 1, 1)
}
