package app

import (
	"path/filepath"
	"sort"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/config"
	"github.com/diegobarreramilla/prod_panel/internal/github"
	"github.com/diegobarreramilla/prod_panel/internal/gitlocal"
	"github.com/diegobarreramilla/prod_panel/internal/store"
	"github.com/diegobarreramilla/prod_panel/internal/tracker"
	"github.com/diegobarreramilla/prod_panel/internal/update"
)

// Protocol is the version of the snapshot and of the commands. It goes up when
// an older client could no longer understand them, so that a phone and a PC
// with different versions can tell the person to update instead of failing.
const Protocol = 1

// Snapshot is everything the UI needs; see docs/ARQUITECTURA.md.
type Snapshot struct {
	Protocol    int             `json:"protocol"`
	Config      config.Config   `json:"config"`
	ConfigError string          `json:"config_error"`
	Version     string          `json:"version"` // see internal/version
	Update      *update.Release `json:"update"`  // a newer release, or null
	// UsualRoots are the project folders found without configuring, as "~/...".
	UsualRoots   []string     `json:"usual_roots"`
	Focus        Focus        `json:"focus"`
	CommitsToday int          `json:"commits_today"`
	Unpushed     []Unpushed   `json:"unpushed"`
	GitHub       GitHub       `json:"github"`
	Tasks        []store.Task `json:"tasks"` // pending first; see tasks.Sort
	Phone        *Phone       `json:"phone"` // null if phones cannot be served
}

// Unpushed is a repository with work that only exists on this machine.
type Unpushed struct {
	Name    string `json:"name"`
	URL     string `json:"url"` // on GitHub, or ""
	Commits int    `json:"commits"`
	Changes int    `json:"changes"`
}

type Focus struct {
	Today   int       `json:"today"` // seconds
	Goal    int       `json:"goal"`
	Project string    `json:"project"` // in progress, or ""
	URL     string    `json:"url"`     // of that project on GitHub, or ""
	Week    []DayTime `json:"week"`    // seven days, today last
	Top     []Project `json:"top"`     // today's projects
}

type DayTime struct {
	Date    string `json:"date"`
	Seconds int    `json:"seconds"`
}

type Project struct {
	Name    string `json:"name"`
	Seconds int    `json:"seconds"`
}

// GitHub status values.
const (
	statusLoading      = "loading"
	statusOK           = "ok"
	statusDisconnected = "disconnected"
	statusError        = "error"
)

type GitHub struct {
	Status    string       `json:"status"`
	ErrorCode string       `json:"error_code"` // see github.Error
	Error     string       `json:"error"`
	Streak    int          `json:"streak"`
	Data      *github.Data `json:"data"`   // may be cached; null before the first sync
	Source    string       `json:"source"` // of the token: env, keyring or gh
	// While connecting: the code to type on GitHub.
	Login *github.DeviceCode `json:"login"`
}

func startOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func buildFocus(sessions []store.Session, now time.Time, goalHours float64, current string) Focus {
	f := Focus{Goal: int(goalHours * 3600), Week: []DayTime{}, Top: []Project{}}
	if current != "" {
		f.Project = filepath.Base(current)
		f.URL = gitlocal.GitHubURL(current)
	}
	today := startOfDay(now)
	for i := -6; i <= 0; i++ {
		from, to := today.AddDate(0, 0, i), today.AddDate(0, 0, i+1)
		var sum time.Duration
		for _, se := range sessions {
			sum += tracker.Overlap(se, from, to)
		}
		f.Week = append(f.Week, DayTime{from.Format(time.DateOnly), int(sum.Seconds())})
	}
	f.Today = f.Week[6].Seconds

	per := map[string]int{}
	for _, se := range sessions {
		if s := int(tracker.Overlap(se, today, today.AddDate(0, 0, 1)).Seconds()); s > 0 {
			per[se.Project] += s
		}
	}
	for p, s := range per {
		f.Top = append(f.Top, Project{filepath.Base(p), s})
	}
	sort.Slice(f.Top, func(i, j int) bool {
		if f.Top[i].Seconds != f.Top[j].Seconds {
			return f.Top[i].Seconds > f.Top[j].Seconds
		}
		return f.Top[i].Name < f.Top[j].Name
	})
	return f
}
