package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/github"
)

// The phone's own GitHub account: the desktop's device login and queries.
// The token lives in the app's private storage, which only the app can read
// (a library has no keyring on Android). Without an account of its own the
// phone shows the copy its PC sends.

const (
	tokenFile    = "github.token"
	githubFile   = "github.json" // the last data, shown at once on start
	githubEvery  = 15 * time.Minute
	fetchTimeout = time.Minute
)

// GitHub's addresses; tests point them elsewhere.
var (
	githubAPI    = github.Endpoint
	githubDevice = github.GitHubDevice
)

type ghState struct {
	token     string
	data      *github.Data
	status    string // "loading" until the first answer, then "ok" or "error"
	errCode   string // a github.Error code
	err       string
	login     *github.DeviceCode // while connecting
	stopLogin context.CancelFunc
	loginGen  int
	fetching  bool
	again     bool // asked again during a fetch
	last      time.Time
}

type fetchResult struct {
	data  *github.Data
	err   error
	token string // the token it used: a logout meanwhile drops the answer
}

type loginEvent struct {
	gen   int
	code  *github.DeviceCode
	token string
	err   error
	done  bool
}

func (c *core) loadGitHub() {
	c.gh.stopLogin = func() {}
	b, err := os.ReadFile(filepath.Join(c.dir, tokenFile))
	if err != nil {
		return
	}
	c.gh.token = strings.TrimSpace(string(b))
	if c.gh.token == "" {
		return
	}
	c.gh.status = "loading"
	if b, err := os.ReadFile(filepath.Join(c.dir, githubFile)); err == nil {
		var d github.Data
		if json.Unmarshal(b, &d) == nil {
			c.gh.data, c.gh.status = &d, "ok"
		}
	}
}

// githubCommand handles login, login cancel and logout.
func (c *core) githubCommand(ctx context.Context, line string) (bool, error) {
	switch line {
	case "login", "login cancel":
		c.gh.stopLogin()
		c.gh.loginGen++
		c.gh.login, c.gh.errCode, c.gh.err = nil, "", ""
		if line == "login" {
			lctx, cancel := context.WithCancel(ctx)
			c.gh.stopLogin = cancel
			go runLogin(lctx, c.gh.loginGen, c.settings.githubScope(), c.logins)
		}
		return true, nil
	case "logout":
		c.gh.stopLogin()
		c.gh = ghState{stopLogin: func() {}, loginGen: c.gh.loginGen + 1}
		err := errors.Join(remove(filepath.Join(c.dir, tokenFile)), remove(filepath.Join(c.dir, githubFile)))
		return true, err
	}
	return false, nil
}

func remove(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func runLogin(ctx context.Context, gen int, scope string, out chan<- loginEvent) {
	send := func(e loginEvent) {
		e.gen = gen
		select {
		case out <- e:
		case <-ctx.Done():
		}
	}
	dc, err := github.StartLogin(ctx, githubDevice, scope, time.Now())
	if err != nil {
		send(loginEvent{err: err, done: true})
		return
	}
	send(loginEvent{code: dc})
	tok, err := github.FinishLogin(ctx, githubDevice, dc)
	send(loginEvent{token: tok, err: err, done: true})
}

func (c *core) loginStep(ctx context.Context, e loginEvent) {
	if e.gen != c.gh.loginGen {
		return // replaced or cancelled
	}
	if !e.done {
		c.gh.login = e.code
		return
	}
	c.gh.login = nil
	err := e.err
	if err == nil {
		err = writeFile(filepath.Join(c.dir, tokenFile), []byte(e.token))
	}
	if err != nil {
		c.gh.errCode, c.gh.err = githubErr(err)
		return
	}
	c.gh.token, c.gh.data, c.gh.status, c.gh.errCode, c.gh.err = e.token, nil, "loading", "", ""
	c.fetchGitHub(ctx)
}

// fetchGitHub asks GitHub on its own goroutine, one query at a time.
func (c *core) fetchGitHub(ctx context.Context) {
	if c.gh.token == "" {
		return
	}
	if c.gh.fetching {
		c.gh.again = true
		return
	}
	c.gh.fetching, c.gh.again, c.gh.last = true, false, time.Now()
	tok, prev, out := c.gh.token, c.gh.data, c.fetched
	go func() {
		ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
		defer cancel()
		data, err := github.Fetch(ctx, githubAPI, tok, time.Now())
		if err == nil {
			github.LoadAvatars(ctx, data, prev)
		}
		select {
		case out <- fetchResult{data: data, err: err, token: tok}:
		case <-ctx.Done():
		}
	}()
}

func (c *core) fetchDone(ctx context.Context, r fetchResult) {
	c.gh.fetching = false
	if r.token != c.gh.token {
		return // logged out or in again meanwhile
	}
	code, detail := githubErr(r.err)
	switch {
	case r.err == nil:
		c.gh.data, c.gh.status, c.gh.errCode, c.gh.err = r.data, "ok", "", ""
		if b, err := json.Marshal(r.data); err == nil {
			if err := writeFile(filepath.Join(c.dir, githubFile), b); err != nil {
				c.lastErr = err.Error()
			}
		}
	case code == "offline" && c.gh.data != nil:
		// A phone is often offline: keep showing what it has, quietly.
	default:
		c.gh.status, c.gh.errCode, c.gh.err = "error", code, detail
	}
	if c.gh.again {
		c.fetchGitHub(ctx)
	}
}

func githubErr(err error) (code, detail string) {
	var ge *github.Error
	switch {
	case err == nil:
		return "", ""
	case errors.As(err, &ge):
		return ge.Code, ge.Detail
	}
	return "", err.Error()
}

// githubSection is the snapshot's github: the phone's own account if it has
// one, else the PC's copy, else a request to connect.
func (c *core) githubSection(pcData json.RawMessage, pcStreak int) *GitHub {
	g := &GitHub{Status: c.gh.status, ErrorCode: c.gh.errCode, Error: c.gh.err, Login: c.gh.login}
	// As on the desktop: private repositories asked for, but not granted.
	if c.settings.PrivateRepos && c.gh.token != "" && g.Status == "ok" && g.ErrorCode == "" && !c.gh.data.CanReadPrivate() {
		g.ErrorCode = "login_scope"
	}
	switch {
	case c.gh.data != nil:
		g.Streak = github.Streak(c.gh.data.Days)
		g.Data, _ = json.Marshal(c.gh.data)
	case present(pcData):
		g.Streak, g.Data = pcStreak, pcData
	}
	if c.gh.token == "" {
		g.Status = "disconnected"
		if present(g.Data) && c.gh.login == nil && c.gh.errCode == "" {
			g.Status = "ok" // the PC's: nothing to ask for
		}
	}
	return g
}
