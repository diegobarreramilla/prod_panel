// Package config loads the user's TOML file on top of the embedded defaults.
package config

import (
	_ "embed"
	"errors"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

//go:embed default.toml
var defaultTOML string

// Config is also sent to the UI, so the JSON names match the TOML ones.
type Config struct {
	General  General  `toml:"general" json:"general"`
	GitHub   GitHub   `toml:"github" json:"github"`
	Tracking Tracking `toml:"tracking" json:"tracking"`
	Panel    Panel    `toml:"panel" json:"panel"`
	Tasks    Tasks    `toml:"tasks" json:"tasks"`
	Notify   Notify   `toml:"notifications" json:"notifications"`
	Phone    Phone    `toml:"phone" json:"phone"`
}

type Phone struct {
	Port int `toml:"port" json:"port"`
}

type General struct {
	Version      int    `toml:"version" json:"version"`
	Language     string `toml:"language" json:"language"`
	CheckUpdates bool   `toml:"check_updates" json:"check_updates"`
	Welcomed     bool   `toml:"welcomed" json:"welcomed"`
}

type GitHub struct {
	PollSeconds int  `toml:"poll_seconds" json:"poll_seconds"`
	Private     bool `toml:"private" json:"private"`
}

type Tracking struct {
	Roots          []string `toml:"roots" json:"roots"`
	IdleMinutes    int      `toml:"idle_minutes" json:"idle_minutes"`
	DailyGoalHours float64  `toml:"daily_goal_hours" json:"daily_goal_hours"`
	Editors        bool     `toml:"editors" json:"editors"`
}

type Panel struct {
	Layout     string   `toml:"layout" json:"layout"`
	Columns    int      `toml:"columns" json:"columns"`
	Position   string   `toml:"position" json:"position"`
	Margin     int      `toml:"margin" json:"margin"`
	Screen     string   `toml:"screen" json:"screen"`
	Scale      float64  `toml:"scale" json:"scale"`
	Density    string   `toml:"density" json:"density"`
	Theme      string   `toml:"theme" json:"theme"`
	Accent     string   `toml:"accent" json:"accent"`
	Background string   `toml:"background" json:"background"`
	Text       string   `toml:"text" json:"text"`
	Opacity    float64  `toml:"opacity" json:"opacity"`
	Blur       bool     `toml:"blur" json:"blur"`
	Radius     int      `toml:"radius" json:"radius"`
	Border     bool     `toml:"border" json:"border"`
	Font       string   `toml:"font" json:"font"`
	Widgets    []string `toml:"widgets" json:"widgets"`
	Stats      []string `toml:"stats" json:"stats"`
	Private    bool     `toml:"private" json:"private"`
}

type Tasks struct {
	KeepHours int    `toml:"keep_hours" json:"keep_hours"`
	View      string `toml:"view" json:"view"`
}

type Notify struct {
	Enabled         bool   `toml:"enabled" json:"enabled"`
	TaskLeadMinutes int    `toml:"task_lead_minutes" json:"task_lead_minutes"`
	Morning         string `toml:"morning" json:"morning"`
	Evening         string `toml:"evening" json:"evening"`
	GitHubCI        bool   `toml:"github_ci" json:"github_ci"`
	GitHubReviews   bool   `toml:"github_reviews" json:"github_reviews"`
	GitHubMerged    bool   `toml:"github_merged" json:"github_merged"`
}

// ClockTime reads "HH:MM"; ok is false for "" or anything else.
func ClockTime(s string) (h, m int, ok bool) {
	t, err := time.Parse("15:04", s)
	if err != nil || len(s) != 5 {
		return 0, 0, false
	}
	return t.Hour(), t.Minute(), true
}

func Default() Config {
	var c Config
	if _, err := toml.Decode(defaultTOML, &c); err != nil {
		panic(err)
	}
	return c
}

// Dir is XDG_CONFIG_HOME/prodpanel, or %AppData%\prodpanel on Windows.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	return filepath.Join(base, "prodpanel"), err
}

// DataDir is XDG_DATA_HOME/prodpanel, or %LocalAppData%\prodpanel on Windows.
func DataDir() string {
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "prodpanel")
	}
	if d := os.Getenv("LocalAppData"); d != "" && runtime.GOOS == "windows" {
		return filepath.Join(d, "prodpanel")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "prodpanel")
}

// Load reads path, writing the commented defaults there on first run.
func Load(path string) (Config, error) {
	c := Default()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return c, err
		}
		return c, os.WriteFile(path, []byte(defaultTOML), 0o644)
	}
	if err != nil {
		return c, err
	}
	if migrated, ok := migrate(data); ok {
		if err := write(path, migrated); err != nil {
			return c, err
		}
		data = migrated
	}
	if _, err := toml.Decode(string(data), &c); err != nil {
		return Default(), err
	}
	if changed, err := upgrade(path, string(data)); err != nil {
		log.Printf("config: %v", err) // e.g. a read-only file: carry on without it
	} else if changed {
		return Load(path)
	}
	c.sanitize()
	return c, nil
}

func (c *Config) sanitize() {
	c.GitHub.PollSeconds = max(c.GitHub.PollSeconds, 30)
	c.Tracking.IdleMinutes = min(max(c.Tracking.IdleMinutes, 1), 120)
	c.Tracking.DailyGoalHours = min(max(c.Tracking.DailyGoalHours, 0.25), 24)
	c.Panel.Scale = min(max(c.Panel.Scale, 0.6), 2.5)
	c.Panel.Opacity = min(max(c.Panel.Opacity, 0), 1)
	c.Panel.Radius = min(max(c.Panel.Radius, 0), 48)
	c.Panel.Margin = min(max(c.Panel.Margin, 0), 1000)
	c.Panel.Columns = min(max(c.Panel.Columns, 0), 8)
	c.Tasks.KeepHours = min(max(c.Tasks.KeepHours, 0), 24*30)
	if c.Phone.Port < 1024 || c.Phone.Port > 65535 {
		c.Phone.Port = 7381
	}
	c.Notify.TaskLeadMinutes = min(max(c.Notify.TaskLeadMinutes, 0), 24*60)
	for _, s := range []*string{&c.Notify.Morning, &c.Notify.Evening} {
		if _, _, ok := ClockTime(*s); !ok {
			*s = ""
		}
	}
	if !slices.Contains([]string{"today", "week", "month", "all"}, c.Tasks.View) {
		c.Tasks.View = "all"
	}
}

// usualRoots are where people tend to keep their projects.
var usualRoots = []string{"Projects", "projects", "Proyectos", "proyectos",
	"Code", "code", "src", "dev", "git", "repos", "workspace",
	"Documents/projects", "Documents/proyectos", "Downloads/proyectos",
	"source/repos", "Documents/GitHub"} // Visual Studio and GitHub Desktop

// UsualRoots returns the usual project folders that exist on this machine.
func UsualRoots() []string {
	home, _ := os.UserHomeDir()
	var candidates []string
	for _, d := range usualRoots {
		candidates = append(candidates, filepath.Join(home, d))
	}
	return existingDirs(candidates)
}

// ProjectRoots returns the usual project folders plus the ones the user added.
func (t Tracking) ProjectRoots() []string {
	home, _ := os.UserHomeDir()
	candidates := UsualRoots()
	for _, r := range t.Roots {
		candidates = append(candidates, expandHome(r, home))
	}
	return existingDirs(candidates)
}

// ShortPath writes a path under the home folder as "~/...", for display.
func ShortPath(p string) string {
	home, _ := os.UserHomeDir()
	if rel, err := filepath.Rel(home, p); home != "" && err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		if rel == "." {
			return "~"
		}
		return "~" + string(filepath.Separator) + rel
	}
	return p
}

func expandHome(r, home string) string {
	if r == "~" || strings.HasPrefix(r, "~/") || strings.HasPrefix(r, `~\`) {
		return filepath.Join(home, r[1:])
	}
	return r
}

// existingDirs keeps the folders that exist, each once.
func existingDirs(candidates []string) []string {
	var out []string
	var seen []os.FileInfo
	for _, r := range candidates {
		st, err := os.Stat(r)
		// "Code" and "code" are the same folder where case does not matter.
		if err != nil || !st.IsDir() || slices.ContainsFunc(seen, func(o os.FileInfo) bool { return os.SameFile(o, st) }) {
			continue
		}
		seen = append(seen, st)
		out = append(out, filepath.Clean(r))
	}
	return out
}
