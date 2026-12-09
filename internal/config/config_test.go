package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "config.toml")
	c, err := Load(p)
	if err != nil || c.Panel.Theme != "auto" {
		t.Fatalf("first run: %+v %v", c, err)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatal("defaults not written")
	}
	os.WriteFile(p, []byte("[github]\npoll_seconds=1\n[panel]\ntheme='nord'\n"), 0o644)
	c, err = Load(p)
	if err != nil || c.GitHub.PollSeconds != 30 || c.Panel.Theme != "nord" || c.Panel.Margin != 32 {
		t.Fatalf("override: %+v %v", c, err)
	}
	os.WriteFile(p, []byte("not toml ["), 0o644)
	if c, err = Load(p); err == nil || c.Panel.Theme != "auto" {
		t.Fatal("broken file must report an error and yield defaults")
	}
}
