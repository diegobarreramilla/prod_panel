package mobile

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/diegobarreramilla/prod_panel/internal/github"
)

// Settings are the phone's own options, in settings.json. The UI changes them
// with "set <key> <json>", as on the desktop, and reads them back in the
// snapshot's config.
type Settings struct {
	Language  string   `json:"language"` // "auto" or a locale code
	Theme     string   `json:"theme"`    // "pc": the PC's, or "auto" without one; else a theme id
	Widgets   []string `json:"widgets"`
	Stats     []string `json:"stats"`
	Private   bool     `json:"private"`
	TasksView string   `json:"tasks_view"`
	// Also private repositories, asked for when connecting GitHub.
	PrivateRepos bool `json:"private_repos"`
	// Colors and texts of the home screen widget, from the app, which knows
	// the themes and the languages. Passed on in widget.json as they are.
	WidgetStyle json.RawMessage `json:"widget_style,omitempty"`
}

func defaultSettings() Settings {
	return Settings{
		Language: "auto", Theme: "pc", TasksView: "all",
		// Tasks first: on the phone they are what is read most.
		Widgets: []string{"tasks", "focus", "stats", "inbox", "activity", "week", "repos"},
		Stats:   []string{"commits_today", "streak", "merged", "open"},
	}
}

func loadSettings(dir string) Settings {
	s := defaultSettings()
	if b, err := os.ReadFile(filepath.Join(dir, "settings.json")); err == nil {
		_ = json.Unmarshal(b, &s) // a damaged file keeps the defaults
	}
	return s
}

func (s Settings) save(dir string) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(dir, "settings.json"), b)
}

var (
	errSetting  = errors.New("setting")
	idPattern   = regexp.MustCompile(`^[a-z0-9_-]{1,24}$`)
	langPattern = regexp.MustCompile(`^(auto|[a-zA-Z]{2,3}([_-][a-zA-Z0-9]{2,8})?)$`)
	taskViews   = []string{"all", "today", "week", "month"}
)

const maxWidgetStyle = 16 << 10

// set changes one option from "set <key> <json>".
func (s *Settings) set(key string, value []byte) error {
	str := func(ok func(string) bool) (string, error) {
		var v string
		if err := json.Unmarshal(value, &v); err != nil || !ok(v) {
			return "", fmt.Errorf("%w: bad value for %s", errSetting, key)
		}
		return v, nil
	}
	ids := func() ([]string, error) {
		var v []string
		if err := json.Unmarshal(value, &v); err != nil || len(v) > 16 || slices.ContainsFunc(v, func(id string) bool { return !idPattern.MatchString(id) }) {
			return nil, fmt.Errorf("%w: bad value for %s", errSetting, key)
		}
		return v, nil
	}
	var err error
	switch key {
	case "general.language":
		s.Language, err = str(langPattern.MatchString)
	case "panel.theme":
		s.Theme, err = str(idPattern.MatchString)
	case "panel.widgets":
		s.Widgets, err = ids()
	case "panel.stats":
		s.Stats, err = ids()
	case "panel.private":
		err = json.Unmarshal(value, &s.Private)
	case "github.private":
		err = json.Unmarshal(value, &s.PrivateRepos)
	case "tasks.view":
		s.TasksView, err = str(func(v string) bool { return slices.Contains(taskViews, v) })
	case "widget.style":
		var obj map[string]any
		if len(value) > maxWidgetStyle || json.Unmarshal(value, &obj) != nil {
			return fmt.Errorf("%w: bad value for %s", errSetting, key)
		}
		s.WidgetStyle = json.RawMessage(value)
	default:
		return fmt.Errorf("%w: unknown %s", errSetting, key)
	}
	return err
}

// Config has the shape of the desktop's config, as far as the shared QML
// reads it.
type Config struct {
	General struct {
		Language string `json:"language"`
	} `json:"general"`
	Panel struct {
		Theme      string   `json:"theme"`
		Accent     string   `json:"accent"`
		Background string   `json:"background"`
		Text       string   `json:"text"`
		Radius     int      `json:"radius"`
		Border     bool     `json:"border"`
		Opacity    float64  `json:"opacity"`
		Density    string   `json:"density"`
		Widgets    []string `json:"widgets"`
		Stats      []string `json:"stats"`
		Private    bool     `json:"private"`
	} `json:"panel"`
	Tasks struct {
		View string `json:"view"`
	} `json:"tasks"`
	GitHub struct {
		Private bool `json:"private"`
	} `json:"github"`
	// What the phone's settings show: the theme as chosen ("pc" included).
	Phone struct {
		Theme string `json:"theme"`
	} `json:"phone"`
}

// Look is the PC's panel look, as the PC sends it (internal/app.PhoneLook).
type Look struct {
	Theme      string `json:"theme"`
	Accent     string `json:"accent"`
	Background string `json:"background"`
	Text       string `json:"text"`
	Radius     int    `json:"radius"`
	Border     bool   `json:"border"`
}

func (s Settings) githubScope() string {
	if s.PrivateRepos {
		return github.ScopePrivate
	}
	return github.ScopePublic
}

// config resolves the settings: following the PC takes its look, if known.
func (s Settings) config(pc *Look) Config {
	var c Config
	c.General.Language = s.Language
	p := &c.Panel
	p.Theme, p.Radius, p.Border = s.Theme, 12, true
	if s.Theme == "pc" {
		p.Theme = "auto"
		if pc != nil && pc.Theme != "" {
			p.Theme, p.Accent, p.Background, p.Text, p.Radius, p.Border = pc.Theme, pc.Accent, pc.Background, pc.Text, pc.Radius, pc.Border
		}
	}
	// Opaque tiles: there is no wallpaper behind the app.
	p.Opacity, p.Density = 1, "normal"
	p.Widgets, p.Stats, p.Private = s.Widgets, s.Stats, s.Private
	c.Tasks.View = s.TasksView
	c.GitHub.Private = s.PrivateRepos
	c.Phone.Theme = s.Theme
	return c
}

// writeFile replaces a file at once, so that a reader never sees half of it.
func writeFile(path string, b []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
