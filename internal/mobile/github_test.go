package mobile

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/diegobarreramilla/prod_panel/internal/github"
)

// fakeGitHub answers the device login with token "gho_x" and the query with
// the account "ana", or 401 while refuse is set.
func fakeGitHub(t *testing.T, refuse *atomic.Bool) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		switch r.URL.Path {
		case "/code":
			if r.Form.Get("scope") != github.ScopePrivate {
				t.Errorf("scope %q", r.Form.Get("scope"))
			}
			io.WriteString(w, `{"device_code":"dev","user_code":"WDJB-MJHT","verification_uri":"https://github.com/login/device","expires_in":900,"interval":1}`)
		case "/token":
			io.WriteString(w, `{"access_token":"gho_x","token_type":"bearer"}`)
		case "/graphql":
			if refuse.Load() || r.Header.Get("Authorization") != "Bearer gho_x" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			// No avatar addresses GitHub would serve: nothing leaves the machine.
			io.WriteString(w, `{"data":{"viewer":{"login":"ana","avatarUrl":"",
			 "year":{"contributionCalendar":{"totalContributions":7,"weeks":[{"contributionDays":[{"date":"2026-01-01","contributionCount":3}]}]}},
			 "recent":{"totalCommitContributions":5,"commitContributionsByRepository":[]}},
			 "merged":{"issueCount":4},"open":{"issueCount":1,"nodes":[{"title":"T","url":"u","repository":{"nameWithOwner":"a/b"},"author":{"login":"ana"},"statusCheckRollup":{"state":"FAILURE"}}]},
			 "review":{"issueCount":0,"nodes":[]}}}`)
		}
	}))
	t.Cleanup(srv.Close)
	api, device := githubAPI, githubDevice
	githubAPI, githubDevice = srv.URL+"/graphql", github.DeviceEndpoints{Code: srv.URL + "/code", Token: srv.URL + "/token"}
	t.Cleanup(func() { githubAPI, githubDevice = api, device })
}

func TestOwnGitHub(t *testing.T) {
	var refuse atomic.Bool
	fakeGitHub(t, &refuse)
	dir := t.TempDir()
	p := startPhone(t, dir)

	// Alone and without an account, the panel asks to connect.
	s := p.until(t, "first snapshot", func(Snapshot) bool { return true })
	if s.GitHub == nil || s.GitHub.Status != "disconnected" || present(s.GitHub.Data) || s.GitHubUser != "" {
		t.Fatalf("%+v", s.GitHub)
	}

	p.Send(`set github.private true`)
	p.Send("login")
	s = p.until(t, "the code", func(s Snapshot) bool { return s.GitHub.Login != nil })
	if s.GitHub.Login.UserCode != "WDJB-MJHT" {
		t.Fatalf("%+v", s.GitHub.Login)
	}
	s = p.until(t, "the account", func(s Snapshot) bool { return s.GitHubUser == "ana" })
	if s.GitHub.Status != "ok" || s.GitHub.Login != nil {
		t.Fatalf("%+v", s.GitHub)
	}
	if fi, err := os.Stat(filepath.Join(dir, tokenFile)); err != nil || fi.Mode().Perm() != 0o600 && runtime.GOOS != "windows" { // no Unix modes there
		t.Fatal(fi, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "widget.json")); !strings.Contains(string(b), `"ci_failing":1`) {
		t.Errorf("widget.json: %s", b)
	}

	// Started again, it shows the last data at once.
	p.Stop()
	p = startPhone(t, dir)
	s = p.until(t, "first snapshot again", func(Snapshot) bool { return true })
	if s.GitHubUser != "ana" || s.GitHub.Status != "ok" {
		t.Fatalf("%q %+v", s.GitHubUser, s.GitHub)
	}

	// A revoked token asks to connect again, keeping what it had.
	refuse.Store(true)
	p.Send("sync")
	s = p.until(t, "unauthorized", func(s Snapshot) bool { return s.GitHub.ErrorCode == "unauthorized" })
	if s.GitHub.Status != "error" || !present(s.GitHub.Data) {
		t.Fatalf("%+v", s.GitHub)
	}

	p.Send("logout")
	s = p.until(t, "logged out", func(s Snapshot) bool { return s.GitHubUser == "" })
	if s.GitHub.Status != "disconnected" || present(s.GitHub.Data) {
		t.Fatalf("%+v", s.GitHub)
	}
	for _, f := range []string{tokenFile, githubFile} {
		if _, err := os.Stat(filepath.Join(dir, f)); !os.IsNotExist(err) {
			t.Error(f, "still there")
		}
	}
}
