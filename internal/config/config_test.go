package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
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

func TestSet(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.toml")
	os.WriteFile(p, []byte("# mine\n[panel]\ntheme = \"nord\" # x\n\n[github]\npoll_seconds = 60\n"), 0o600)
	for _, c := range [][2]string{
		{"panel.theme", `"gru\"v"`}, {"panel.radius", "0"}, {"panel.opacity", "1"}, {"panel.blur", "false"},
		{"panel.widgets", `["stats"]`}, {"panel.stats", `[]`}, {"general.language", `"ja"`}, {"tracking.daily_goal_hours", "6"},
	} {
		if err := Set(p, c[0], []byte(c[1])); err != nil {
			t.Fatal(c, err)
		}
	}
	c, err := Load(p)
	if err != nil || c.Panel.Theme != `gru"v` || c.Panel.Radius != 0 || c.Panel.Opacity != 1 || c.Panel.Blur ||
		len(c.Panel.Widgets) != 1 || len(c.Panel.Stats) != 0 || c.General.Language != "ja" ||
		c.Tracking.DailyGoalHours != 6 || c.GitHub.PollSeconds != 60 {
		t.Fatalf("%+v %v", c, err)
	}
	b, _ := os.ReadFile(p)
	if !strings.HasPrefix(string(b), "# mine\n") {
		t.Fatal("comment lost")
	}
	if st, _ := os.Stat(p); st.Mode().Perm() != 0o600 && runtime.GOOS != "windows" {
		t.Fatal("permissions changed")
	}
	for _, c := range [][2]string{{"panel.nope", "1"}, {"panel", "1"}, {"panel.radius", `"x"`}, {"panel.widgets", "null"}, {"panel.theme", ""}} {
		if Set(p, c[0], []byte(c[1])) == nil {
			t.Error("accepted", c)
		}
	}
	if err := Reset(p, "panel.widgets", "panel.radius", "tracking.daily_goal_hours"); err != nil {
		t.Fatal(err)
	}
	if c, _ := Load(p); !reflect.DeepEqual(c.Panel.Widgets, Default().Panel.Widgets) || c.Panel.Radius != 12 ||
		c.Tracking.DailyGoalHours != 4 || c.Panel.Blur || c.General.Language != "ja" {
		t.Fatalf("%+v", c)
	}
	if Reset(p, "panel.nope") == nil {
		t.Fatal("accepted an unknown option")
	}
}

func TestSetRefusesWhatItCannotEdit(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.toml")
	doc := "[panel]\nwidgets = [\n  \"focus\",\n]\n"
	os.WriteFile(p, []byte(doc), 0o644)
	if Set(p, "panel.widgets", []byte(`["stats"]`)) == nil {
		t.Fatal("expected an error")
	}
	if b, _ := os.ReadFile(p); string(b) != doc {
		t.Fatal("file was modified")
	}
}

func TestEveryOptionHasADefault(t *testing.T) {
	b, _ := json.Marshal(Default())
	var fields, def map[string]map[string]any
	json.Unmarshal(b, &fields)
	def = tables(defaultTOML)
	for s, opts := range fields {
		for k := range opts {
			if _, ok := def[s][k]; !ok {
				t.Errorf("%s.%s missing from default.toml", s, k)
			}
		}
	}
}

func TestUpgrade(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.toml")
	load := func(doc string) Panel {
		t.Helper()
		os.WriteFile(p, []byte(doc), 0o644)
		c, err := Load(p)
		if err != nil || c.General.Version != Default().General.Version {
			t.Fatal(c, err)
		}
		return c.Panel
	}
	for _, w := range oldDefaults.widgets {
		b, _ := json.Marshal(w)
		if got := load("[panel]\nwidth = 900\nradius = 6\nwidgets = " + string(b) + "\n"); !reflect.DeepEqual(got.Widgets, Default().Panel.Widgets) || got.Radius != 12 {
			t.Fatal("an old default must become the new one:", got.Widgets)
		}
	}
	if c, _ := Load(p); !c.General.Welcomed {
		t.Fatal("someone who used it before needs no welcome")
	}
	fresh := filepath.Join(t.TempDir(), "config.toml")
	if c, err := Load(fresh); err != nil || c.General.Welcomed {
		t.Fatal("a first start is welcomed:", c.General, err)
	}
	// Choosing an old default again must stick.
	if err := Set(p, "panel.widgets", []byte(`["focus","activity","repos","stats"]`)); err != nil {
		t.Fatal(err)
	}
	if c, _ := Load(p); len(c.Panel.Widgets) != 4 {
		t.Fatal(c.Panel.Widgets)
	}
	got := load("[panel]\nwidgets = [\"pulls\", \"stats\", \"reviews\"]\nstats = [\"open\"]\n")
	if !reflect.DeepEqual(got.Widgets, []string{"inbox", "stats"}) || len(got.Stats) != 1 {
		t.Fatal(got)
	}
}

func TestProjectRoots(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	// "src" has one spelling: "code" would also match "Code", the same folder
	// on Windows and macOS.
	for _, d := range []string{"src", "work/client"} {
		os.MkdirAll(filepath.Join(home, d), 0o755)
	}
	if got, want := UsualRoots(), []string{filepath.Join(home, "src")}; !reflect.DeepEqual(got, want) {
		t.Fatalf("usual: %v, want %v", got, want)
	}
	// Added folders extend the usual ones; missing and repeated ones are dropped.
	tr := Tracking{Roots: []string{"~/work/client", "~/missing", filepath.Join(home, "src")}}
	if got, want := tr.ProjectRoots(), []string{filepath.Join(home, "src"), filepath.Join(home, "work", "client")}; !reflect.DeepEqual(got, want) {
		t.Fatalf("roots: %v, want %v", got, want)
	}
	if got, want := ShortPath(filepath.Join(home, "work", "client")), filepath.Join("~", "work", "client"); got != want {
		t.Fatalf("short: %q, want %q", got, want)
	}
	if got := ShortPath(filepath.Join(filepath.Dir(home), "other")); strings.HasPrefix(got, "~") {
		t.Fatalf("outside home shortened: %q", got)
	}
}
