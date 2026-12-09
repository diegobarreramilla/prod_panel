// Package config loads the user's TOML file on top of the embedded defaults.
package config

import (
	_ "embed"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

//go:embed default.toml
var defaultTOML string

type Config struct {
	GitHub   GitHub   `toml:"github"`
	Tracking Tracking `toml:"tracking"`
	Panel    Panel    `toml:"panel"`
}

type GitHub struct {
	PollSeconds int `toml:"poll_seconds"`
}

type Tracking struct {
	Roots          []string `toml:"roots"`
	IdleMinutes    int      `toml:"idle_minutes"`
	DailyGoalHours float64  `toml:"daily_goal_hours"`
	Editors        bool     `toml:"editors"`
}

// Panel is forwarded verbatim to the UI.
type Panel struct {
	Position string   `toml:"position" json:"position"`
	Margin   int      `toml:"margin" json:"margin"`
	Screen   string   `toml:"screen" json:"screen"`
	Scale    float64  `toml:"scale" json:"scale"`
	Theme    string   `toml:"theme" json:"theme"`
	Accent   string   `toml:"accent" json:"accent"`
	Opacity  float64  `toml:"opacity" json:"opacity"`
	Radius   int      `toml:"radius" json:"radius"`
	Blur     bool     `toml:"blur" json:"blur"`
	Font     string   `toml:"font" json:"font"`
	Widgets  []string `toml:"widgets" json:"widgets"`
}

func Default() Config {
	var c Config
	if _, err := toml.Decode(defaultTOML, &c); err != nil {
		panic(err)
	}
	return c
}

// Dir is XDG_CONFIG_HOME/prodpanel.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	return filepath.Join(base, "prodpanel"), err
}

// DataDir is XDG_DATA_HOME/prodpanel.
func DataDir() string {
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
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
	if _, err := toml.Decode(string(data), &c); err != nil {
		return Default(), err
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
	c.Panel.Margin = max(c.Panel.Margin, 0)
}

// ProjectRoots expands the configured roots, or finds the usual ones.
func (t Tracking) ProjectRoots() []string {
	home, _ := os.UserHomeDir()
	candidates := t.Roots
	if len(candidates) == 0 {
		for _, d := range []string{"Projects", "projects", "Proyectos", "proyectos",
			"Code", "code", "src", "dev", "git", "repos", "workspace",
			"Documents/projects", "Documents/proyectos", "Downloads/proyectos"} {
			candidates = append(candidates, filepath.Join(home, d))
		}
	}
	var out []string
	for _, r := range candidates {
		if r == "~" || strings.HasPrefix(r, "~/") {
			r = filepath.Join(home, r[1:])
		}
		if st, err := os.Stat(r); err == nil && st.IsDir() {
			out = append(out, filepath.Clean(r))
		}
	}
	return out
}
