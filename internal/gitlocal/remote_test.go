package gitlocal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGitHubURL(t *testing.T) {
	for in, want := range map[string]string{
		"git@github.com:ana/app.git":                "https://github.com/ana/app",
		"ssh://git@github.com/ana/app":              "https://github.com/ana/app",
		"https://github.com/ana/my.app.git":         "https://github.com/ana/my.app",
		"https://ana:secret@github.com/ana/app.git": "https://github.com/ana/app",
		"git@gitlab.com:ana/app.git":                "",
		"https://evil.test/github.com/ana/app":      "",
		"https://github.com.evil.test/ana/app":      "",
	} {
		repo := t.TempDir()
		os.Mkdir(filepath.Join(repo, ".git"), 0o755)
		os.WriteFile(filepath.Join(repo, ".git/config"),
			[]byte("[core]\n\tbare = false\n[remote \"up\"]\n\turl = git@github.com:x/y\n[remote \"origin\"]\n\turl = "+in+"\n\tfetch = a\n"), 0o644)
		if got := GitHubURL(repo); got != want {
			t.Errorf("%s: got %q want %q", in, got, want)
		}
	}
	if GitHubURL(t.TempDir()) != "" {
		t.Error("no config")
	}
}
