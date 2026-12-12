package app

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/diegobarreramilla/prod_panel/internal/config"
	"github.com/diegobarreramilla/prod_panel/internal/i18n"
	"github.com/diegobarreramilla/prod_panel/internal/store"
	"github.com/diegobarreramilla/prod_panel/internal/update"
	"github.com/diegobarreramilla/prod_panel/internal/version"
)

func TestFoundUpdate(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "x.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	old := version.Version
	t.Cleanup(func() { version.Version = old })
	version.Version = "0.1.0"
	d := &daemon{st: st, cfg: config.Default(), tr: i18n.Load("en")}
	r := &update.Release{Version: "0.2.0", URL: "https://github.com/o/r/releases/tag/v0.2.0"}

	if n := d.foundUpdate(updateResult{release: r}); len(n) != 1 || n[0].URL != r.URL || n[0].Title == "" {
		t.Fatalf("newer: one notice, %+v", n)
	}
	if d.updateSnapshot() != r {
		t.Fatal("shown in the snapshot")
	}
	if n := d.foundUpdate(updateResult{release: r}); len(n) != 0 || d.update != r {
		t.Fatal("told once per version, still shown")
	}
	if n := d.foundUpdate(updateResult{err: errors.New("offline")}); n != nil || d.update != r {
		t.Fatal("an error keeps what was known")
	}
	if d.foundUpdate(updateResult{release: &update.Release{Version: "0.1.0"}}); d.update != nil {
		t.Fatal("the same version is no update")
	}
	d.cfg.General.CheckUpdates = false
	d.update = r
	if d.updateSnapshot() != nil {
		t.Fatal("turned off")
	}
	d.cfg.General.CheckUpdates = true
	version.Version = "dev"
	if d.wantsUpdates() {
		t.Fatal("a build from a checkout never asks")
	}
}
