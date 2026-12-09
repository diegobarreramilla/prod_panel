package gitlocal

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Unpushed is work that exists only on this machine.
type Unpushed struct {
	Commits int // on the current branch and no remote one
	Changes int // files not committed
}

func (u Unpushed) Any() bool { return u.Commits > 0 || u.Changes > 0 }

var errNoRemote = errors.New("no remote")

// CheckUnpushed asks git. Repositories without a remote have nowhere to push
// to, so they report nothing.
func CheckUnpushed(ctx context.Context, repo string) (Unpushed, error) {
	var u Unpushed
	if !hasRemote(repo) {
		return u, errNoRemote
	}
	out, err := git(ctx, repo, "status", "--porcelain", "--ignore-submodules=dirty")
	if err != nil {
		return u, err
	}
	u.Changes = bytes.Count(out, []byte{'\n'})
	// Fails before the first commit, when there is nothing to push either.
	if out, err = git(ctx, repo, "rev-list", "--count", "HEAD", "--not", "--remotes"); err == nil {
		u.Commits, _ = strconv.Atoi(strings.TrimSpace(string(out)))
	}
	return u, ctx.Err()
}

func hasRemote(repo string) bool {
	b, err := os.ReadFile(filepath.Join(repo, ".git", "config"))
	return err == nil && bytes.Contains(b, []byte(`[remote "`))
}

func git(ctx context.Context, repo string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	// No optional locks: never get in the way of the user's own git, nor write
	// to the index, which would look like activity. No fsmonitor: it is a
	// program named by the repository.
	cmd := exec.CommandContext(ctx, "git", append([]string{"--no-optional-locks", "-c", "core.fsmonitor=false", "-C", repo}, args...)...)
	cmd.WaitDelay = time.Second
	return cmd.Output()
}
