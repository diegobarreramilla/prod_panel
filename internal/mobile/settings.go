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
	Language string `json:"language"` // "auto" or a locale code
	// The phone's own look, used without a PC or when not shared with it.
	Theme  string `json:"theme"` // a theme id, "auto" included
	Accent string `json:"accent"`
	// Share the look with the PC: a change on either side reaches the
	// other. Changes not yet taken by the PC wait in LookPending, as config
	// values, stamped with LookAt (ms).
	SyncLook    bool                       `json:"sync_look"`
	LookPending map[string]json.RawMessage `json:"look_pending,omitempty"`
	LookAt      int64                      `json:"look_at,omitempty"`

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
		Language: "auto", Theme: "auto", SyncLook: true, TasksView: "all",
		// Tasks first: on the phone they are what is read most.
		Widgets: []string{"tasks", "focus", "stats", "inbox", "activity", "week", "repos"},
		Stats:   []string{"commits_today", "streak", "merged", "open"},
	}
}

func loadSettings(dir string) Settings {
	s := defaultSettings()
	if b, err := os.ReadFile(filepath.Join(dir, "settings.json")); err == nil {
		_ = json.Unmarshal(b, &s) // a damaged file keeps the defaults
		// Before sync_look, theme "pc" meant following the PC's; any other
		// theme was the phone's own, and stays so.
		var old struct {
			SyncLook *bool   `json:"sync_look"`
			Theme    *string `json:"theme"`
		}
		if json.Unmarshal(b, &old) == nil && old.SyncLook == nil {
			s.SyncLook = old.Theme == nil || *old.Theme == "pc" // "pc" was the default
		}
		if s.Theme == "pc" {
			s.Theme = "auto"
		}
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
	colorRE     = regexp.MustCompile(`^(#[0-9a-fA-F]{6}([0-9a-fA-F]{2})?)?$`)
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
	case "panel.accent":
		s.Accent, err = str(colorRE.MatchString)
	case "phone.sync_look":
		err = json.Unmarshal(value, &s.SyncLook)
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
	// What only the phone's settings show.
	Phone struct {
		SyncLook bool `json:"sync_look"` // the look is shared with the PC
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
	Updated    int64  `json:"updated,omitempty"` // when any of it last changed, in ms
}

// lookKeys are the options of the look the phone changes, and so shares.
var lookKeys = []string{"panel.theme", "panel.accent"}

// newer is the more recent of two looks; nil counts as the oldest.
func newer(a, b *Look) *Look {
	if a == nil || b != nil && b.Updated > a.Updated {
		return b
	}
	return a
}

func (s Settings) githubScope() string {
	if s.PrivateRepos {
		return github.ScopePrivate
	}
	return github.ScopePublic
}

// config resolves the settings. Sharing the look with a PC (paired) takes
// the PC's, if known, with the changes it has not taken yet on top.
func (s Settings) config(pc *Look, paired bool) Config {
	var c Config
	c.General.Language = s.Language
	p := &c.Panel
	p.Theme, p.Accent, p.Radius, p.Border = s.Theme, s.Accent, 12, true
	if s.SyncLook && paired {
		if pc != nil && pc.Theme != "" {
			p.Theme, p.Accent, p.Background, p.Text, p.Radius, p.Border = pc.Theme, pc.Accent, pc.Background, pc.Text, pc.Radius, pc.Border
		}
		for k, v := range s.LookPending {
			var str string
			if json.Unmarshal(v, &str) != nil {
				continue
			}
			switch k {
			case "panel.theme":
				p.Theme = str
			case "panel.accent":
				p.Accent = str
			}
		}
	}
	// Opaque tiles: there is no wallpaper behind the app.
	p.Opacity, p.Density = 1, "normal"
	p.Widgets, p.Stats, p.Private = s.Widgets, s.Stats, s.Private
	c.Tasks.View = s.TasksView
	c.GitHub.Private = s.PrivateRepos
	c.Phone.SyncLook = s.SyncLook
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
