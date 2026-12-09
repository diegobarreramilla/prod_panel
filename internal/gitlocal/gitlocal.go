// Package gitlocal reads local repositories without running git.
package gitlocal

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const maxDepth = 4

var skip = map[string]bool{
	"node_modules": true, "target": true, "dist": true, "build": true, "out": true,
	"vendor": true, "venv": true, "__pycache__": true, "coverage": true, "Pods": true,
}

// SkipDir reports folders of generated or third-party content.
func SkipDir(name string) bool { return strings.HasPrefix(name, ".") || skip[name] }

// Discover finds repositories up to maxDepth levels below roots.
func Discover(roots []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, root := range roots {
		filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if !d.IsDir() {
				return nil
			}
			if p != root && SkipDir(d.Name()) {
				return fs.SkipDir
			}
			if isRepo(p) {
				if !seen[p] {
					seen[p] = true
					out = append(out, p)
				}
				return fs.SkipDir
			}
			rel, _ := filepath.Rel(root, p)
			if rel != "." && strings.Count(rel, string(filepath.Separator))+1 >= maxDepth {
				return fs.SkipDir
			}
			return nil
		})
	}
	return out
}

func isRepo(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

// RepoRoot returns the repository containing dir, or dir itself.
func RepoRoot(dir string) string {
	for p := dir; ; {
		if isRepo(p) {
			return p
		}
		up := filepath.Dir(p)
		if up == p {
			return dir
		}
		p = up
	}
}

// CommitsSince counts commits made on this machine, from the HEAD reflog.
// Amends, rebases and pulls do not count.
func CommitsSince(repo string, since time.Time) int {
	path := filepath.Join(repo, ".git", "logs", "HEAD")
	st, err := os.Stat(path)
	if err != nil || st.ModTime().Before(since) {
		return 0
	}
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()
	n := 0
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		// <old> <new> Name <email> <unix> <tz>\t<action>: <message>
		head, msg, ok := strings.Cut(sc.Text(), "\t")
		if !ok || !(strings.HasPrefix(msg, "commit: ") || strings.HasPrefix(msg, "commit (initial): ") ||
			strings.HasPrefix(msg, "commit (merge): ")) {
			continue
		}
		fields := strings.Fields(head)
		if len(fields) < 2 {
			continue
		}
		ts, err := strconv.ParseInt(fields[len(fields)-2], 10, 64)
		if err == nil && ts >= since.Unix() {
			n++
		}
	}
	return n
}
