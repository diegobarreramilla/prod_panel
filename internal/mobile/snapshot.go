package mobile

import (
	"bytes"
	"encoding/json"
	"path/filepath"

	"github.com/diegobarreramilla/prod_panel/internal/github"
	"github.com/diegobarreramilla/prod_panel/internal/store"
)

// Snapshot is what the phone's UI renders. Its fields have the names and
// shapes of the desktop snapshot, so that the same tiles read them; the ones
// only the PC knows are missing until a PC is paired and synced.
type Snapshot struct {
	Protocol int          `json:"protocol"`
	Error    string       `json:"error"` // of the last command, or ""
	Config   Config       `json:"config"`
	Tasks    []store.Task `json:"tasks"` // pending first; see tasks.Sort
	PC       *PCStatus    `json:"pc"`    // null until paired
	// Why the last pairing failed, as PCStatus.ErrorCode, or "".
	PairError string `json:"pair_error"`

	Focus        json.RawMessage `json:"focus,omitempty"`
	CommitsToday *int            `json:"commits_today,omitempty"`
	Unpushed     json.RawMessage `json:"unpushed,omitempty"`
	GitHub       *GitHub         `json:"github,omitempty"`
	// The phone's own GitHub account, or "" when it shows the PC's.
	GitHubUser string `json:"github_user"`

	// Goes up each time widget.json changes, for the app to redraw the
	// home screen widget.
	WidgetRev int `json:"widget_rev"`
}

// GitHub is the desktop's github section: the phone's own data or the PC's.
type GitHub struct {
	Status    string             `json:"status"` // as on the desktop: ok, loading, error, disconnected
	ErrorCode string             `json:"error_code"`
	Error     string             `json:"error"`
	Streak    int                `json:"streak"`
	Data      json.RawMessage    `json:"data"`
	Login     *github.DeviceCode `json:"login"` // while connecting
}

// PCStatus is the paired PC and how the last sync went.
type PCStatus struct {
	Name      string `json:"name"`
	Syncing   bool   `json:"syncing"`
	LastSync  int64  `json:"last_sync"`  // unix seconds of the last good round, 0 if none
	ErrorCode string `json:"error_code"` // of the last round: see remote.ErrCode*, or "offline"
}

// pcState is the PC's "state" message (internal/app.phoneData).
type pcState struct {
	Focus        json.RawMessage `json:"focus"`
	CommitsToday int             `json:"commits_today"`
	Unpushed     json.RawMessage `json:"unpushed"`
	GitHub       json.RawMessage `json:"github"`
	Streak       int             `json:"streak"`
	Look         *Look           `json:"look"`
}

func present(r json.RawMessage) bool { return len(r) > 0 && !bytes.Equal(r, []byte("null")) }

func (c *core) snapshot(l []store.Task) Snapshot {
	s := Snapshot{Protocol: Protocol, Error: c.lastErr, Tasks: l, PairError: c.pairErr, WidgetRev: c.widgetRev}
	var st pcState
	if c.pc != nil {
		s.PC = &PCStatus{Name: c.pc.PC.Name, Syncing: c.syncing, LastSync: c.pc.LastSync, ErrorCode: c.errCode}
		if present(c.pc.State) && json.Unmarshal(c.pc.State, &st) == nil {
			if present(st.Focus) {
				s.Focus, s.CommitsToday, s.Unpushed = st.Focus, &st.CommitsToday, st.Unpushed
			}
		}
	}
	s.GitHub = c.githubSection(st.GitHub, st.Streak)
	if c.gh.token != "" && c.gh.data != nil {
		s.GitHubUser = c.gh.data.Login
	}
	s.Config = c.settings.config(c.pcLook(), c.pc != nil)
	return s
}

// widgetFile is widget.json, which the home screen widget reads without the
// app running: what to show and, in style, how.
type widgetFile struct {
	Tasks   []widgetTask `json:"tasks"` // pending ones, the most pressing first
	Pending int          `json:"pending"`
	// Today's time, from the PC; null without one. Synced says how fresh it is.
	Focus     *widgetFocus    `json:"focus"`
	Synced    int64           `json:"synced"`
	CIFailing int             `json:"ci_failing"` // of the user's pull requests
	Reviews   int             `json:"reviews"`    // waiting for the user
	Style     json.RawMessage `json:"style"`
}

type widgetTask struct {
	Text     string `json:"text"`
	Priority int    `json:"priority"`
	Due      string `json:"due"`
}

type widgetFocus struct {
	Today int `json:"today"`
	Goal  int `json:"goal"`
}

const widgetTasks = 8 // more than the largest widget shows

// writeWidget updates widget.json when what it shows changes.
func (c *core) writeWidget(s Snapshot) {
	w := widgetFile{Tasks: []widgetTask{}, Style: c.settings.WidgetStyle}
	for _, t := range s.Tasks {
		if t.Done > 0 {
			continue
		}
		w.Pending++
		if len(w.Tasks) < widgetTasks {
			w.Tasks = append(w.Tasks, widgetTask{t.Text, t.Priority, t.Due})
		}
	}
	if s.PC != nil {
		w.Synced = s.PC.LastSync
	}
	if present(s.Focus) {
		var f widgetFocus
		if json.Unmarshal(s.Focus, &f) == nil {
			w.Focus = &f
		}
	}
	if s.GitHub != nil && present(s.GitHub.Data) {
		var gh struct {
			Pulls   []struct{ CI string } `json:"pulls"`
			Reviews []json.RawMessage     `json:"reviews"`
		}
		if json.Unmarshal(s.GitHub.Data, &gh) == nil {
			for _, p := range gh.Pulls {
				if p.CI == "failure" {
					w.CIFailing++
				}
			}
			w.Reviews = len(gh.Reviews)
		}
	}
	b, err := json.Marshal(w)
	if err != nil || bytes.Equal(b, c.widget) {
		return
	}
	if err := writeFile(filepath.Join(c.dir, "widget.json"), b); err != nil {
		c.lastErr = err.Error()
		return
	}
	c.widget = b
	c.widgetRev++
}
