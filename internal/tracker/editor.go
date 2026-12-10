package tracker

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/gitlocal"
)

const editorPoll = 30 * time.Second

var editorDirs = []string{"Code", "Code - OSS", "Code - Insiders", "VSCodium", "Cursor", "Windsurf"}

// WatchEditors follows VS Code and its forks: each open workspace saves its UI
// state (open tabs, cursor…) to state.vscdb shortly after it changes. Checking
// the modification time needs no extension and no window-focus permission.
func WatchEditors(ctx context.Context, configDir string, enabled func() bool, beat BeatFunc) {
	seen := map[string]time.Time{}
	tick := time.NewTicker(editorPoll)
	defer tick.Stop()
	for {
		pollEditors(configDir, seen, func(p string, t time.Time) {
			if enabled() {
				beat(p, t, false)
			}
		})
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func pollEditors(configDir string, seen map[string]time.Time, hit func(string, time.Time)) {
	baseline := len(seen) == 0
	for _, ed := range editorDirs {
		// configDir is not glob-escaped, but the names below it are fixed.
		files, _ := filepath.Glob(filepath.Join(configDir, ed, "User", "workspaceStorage", "*", "state.vscdb"))
		for _, f := range files {
			st, err := os.Stat(f)
			if err != nil {
				continue
			}
			m := st.ModTime()
			prev, known := seen[f]
			seen[f] = m
			if baseline || (known && !m.After(prev)) {
				continue
			}
			if folder := workspaceFolder(filepath.Dir(f)); folder != "" {
				hit(gitlocal.RepoRoot(folder), m)
			}
		}
	}
}

func workspaceFolder(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, "workspace.json"))
	if err != nil {
		return ""
	}
	var ws struct {
		Folder string `json:"folder"`
	}
	if json.Unmarshal(data, &ws) != nil {
		return ""
	}
	u, err := url.Parse(ws.Folder)
	if err != nil || u.Scheme != "file" {
		return ""
	}
	return localPath(u.Host, u.Path, runtime.GOOS == "windows")
}

// localPath turns the parts of a file: URL into a path. On Windows they look
// like "/c:/Users/me", or "server" and "/share".
func localPath(host, path string, windows bool) string {
	if !windows {
		return filepath.Clean(path)
	}
	if host != "" {
		return filepath.Clean(`\\` + host + filepath.FromSlash(path))
	}
	path = strings.TrimPrefix(path, "/")
	if len(path) > 1 && path[1] == ':' {
		path = strings.ToUpper(path[:1]) + path[1:] // as the rest of the system writes it
	}
	return filepath.Clean(filepath.FromSlash(path))
}
