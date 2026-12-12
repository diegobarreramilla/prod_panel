package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/config"
	"github.com/diegobarreramilla/prod_panel/internal/store"
)

func lookDaemon(t *testing.T) *daemon {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "x.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("[panel]\n# mine\ntheme = \"nord\"\naccent = \"\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &daemon{st: st, cfgPath: path}
	if d.cfg, err = config.Load(path); err != nil {
		t.Fatal(err)
	}
	d.loadLook()
	return d
}

func change(at int64, set map[string]any) json.RawMessage {
	m := map[string]json.RawMessage{}
	for k, v := range set {
		m[k], _ = json.Marshal(v)
	}
	b, _ := json.Marshal(lookChange{Updated: at, Set: m})
	return b
}

func (d *daemon) reloadForTest(t *testing.T) {
	t.Helper()
	c, err := config.Load(d.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	d.cfg = c
	d.restampLook(time.Now())
}

func TestLookFromPhone(t *testing.T) {
	d := lookDaemon(t)
	if d.phoneLook().Theme != "nord" || d.lookUpdated() != 0 {
		t.Fatalf("a first start stamps nothing: %+v", d.look)
	}

	// The phone's change is newer: taken, and reading the file back is not
	// a change on the PC.
	at := time.Now().UnixMilli()
	if ok, err := d.applyLook(change(at, map[string]any{"panel.accent": "#30d158"})); !ok || err != nil {
		t.Fatal(ok, err)
	}
	d.reloadForTest(t)
	if l := d.phoneLook(); l.Accent != "#30d158" || l.Theme != "nord" || l.Updated != at {
		t.Fatalf("%+v", l)
	}
	if b, _ := os.ReadFile(d.cfgPath); !strings.Contains(string(b), "# mine") {
		t.Fatal("the user's comments must stay:", string(b))
	}

	// The PC changes its theme later; an older change from the phone loses,
	// field by field: its accent, newer than the PC's accent, still counts.
	time.Sleep(2 * time.Millisecond)
	if err := config.Set(d.cfgPath, "panel.theme", []byte(`"dracula"`)); err != nil {
		t.Fatal(err)
	}
	d.reloadForTest(t)
	pcAt := d.look.At["panel.theme"]
	if pcAt <= at {
		t.Fatal("the PC's change must be stamped:", d.look.At)
	}
	if ok, _ := d.applyLook(change(pcAt-1, map[string]any{"panel.theme": "solarized", "panel.accent": "#ff375f"})); !ok {
		t.Fatal("the accent is newer")
	}
	d.reloadForTest(t)
	if l := d.phoneLook(); l.Theme != "dracula" || l.Accent != "#ff375f" {
		t.Fatalf("%+v", l)
	}

	// Stamps survive a restart.
	d2 := &daemon{st: d.st, cfgPath: d.cfgPath, cfg: d.cfg}
	d2.loadLook()
	if d2.look.At["panel.theme"] != pcAt {
		t.Fatal(d2.look.At)
	}
}

func TestLookRefusesBadChanges(t *testing.T) {
	d := lookDaemon(t)
	now := time.Now().UnixMilli()
	for _, bad := range []json.RawMessage{
		change(now, map[string]any{"panel.theme": "../x"}),
		change(now, map[string]any{"panel.accent": "red; x"}),
		change(now, map[string]any{"panel.radius": 99}),
		change(now, map[string]any{"panel.font": "x"}),
		change(now, map[string]any{"github.token": "x"}),
		change(0, map[string]any{"panel.theme": "nord"}),
		change(now, nil),
		json.RawMessage(`{`),
	} {
		if ok, err := d.applyLook(bad); ok || err == nil {
			t.Errorf("took %s", bad)
		}
	}
	if d.phoneLook().Theme != "nord" {
		t.Fatal("changed anyway")
	}
}
