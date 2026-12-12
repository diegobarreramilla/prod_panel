package app

import (
	"context"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/github"
)

// loginEvent is a step of connecting GitHub: first the code to show, then
// the token or why there is none. gen tells apart a login that was replaced.
type loginEvent struct {
	gen   int
	code  *github.DeviceCode
	token string
	err   error
	done  bool
}

// runLogin connects GitHub with the device flow: the person types the code on
// github.com and the token arrives here, without a terminal or a browser of
// ours, which also suits the panel on Windows and the AppImage.
func runLogin(ctx context.Context, gen int, scope string, out chan<- loginEvent) {
	send := func(e loginEvent) {
		e.gen = gen
		select {
		case out <- e:
		case <-ctx.Done():
		}
	}
	dc, err := github.StartLogin(ctx, github.GitHubDevice, scope, time.Now())
	if err != nil {
		send(loginEvent{err: err, done: true})
		return
	}
	send(loginEvent{code: dc})
	tok, err := github.FinishLogin(ctx, github.GitHubDevice, dc)
	send(loginEvent{token: tok, err: err, done: true})
}

// githubSnapshot is the snapshot's github section. With private repositories
// asked for, a token that cannot read them asks to connect again, while its
// data stays on the panel.
func (d *daemon) githubSnapshot() GitHub {
	g := d.gh
	if d.cfg.GitHub.Private && g.Status == statusOK && g.ErrorCode == "" && !g.Data.CanReadPrivate() {
		g.ErrorCode = ErrScope
	}
	return g
}

// ErrScope asks to connect again for private repositories. As a login_ code,
// the panel offers to connect.
const ErrScope = "login_scope"

func loginScope(private bool) string {
	if private {
		return github.ScopePrivate
	}
	return github.ScopePublic
}
