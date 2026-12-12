package app

import (
	"context"
	"log"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/notify"
	"github.com/diegobarreramilla/prod_panel/internal/update"
	"github.com/diegobarreramilla/prod_panel/internal/version"
)

// notifiedKey holds the last version the user was told about, so that each
// one is announced once, even across restarts.
const notifiedKey = "update.notified"

type updateResult struct {
	release *update.Release
	err     error
}

// wantsUpdates: a released build, with the check left on. A build from a
// checkout ("dev") never asks.
func (d *daemon) wantsUpdates() bool {
	return version.Released() && d.cfg.General.CheckUpdates
}

func checkUpdate(ctx context.Context, out chan<- updateResult) {
	r, err := update.Latest(ctx, update.Endpoint)
	select {
	case out <- updateResult{r, err}:
	case <-ctx.Done():
	}
}

// foundUpdate keeps a newer release, and says so once per version.
func (d *daemon) foundUpdate(r updateResult) []notify.Notice {
	if r.err != nil {
		log.Printf("%v", r.err) // e.g. offline, or no release yet: ask again later
		return nil
	}
	if !version.Newer(r.release.Version, version.Version) {
		d.update = nil
		return nil
	}
	d.update = r.release
	if string(d.st.Get(notifiedKey)) == r.release.Version || !d.cfg.Notify.Enabled {
		return nil
	}
	d.st.Set(notifiedKey, []byte(r.release.Version))
	return []notify.Notice{{
		Key:   "update",
		Title: d.tr.T("notify.update", map[string]any{"version": r.release.Version}),
		Body:  d.tr.T("notify.update_body", nil),
		URL:   r.release.URL,
	}}
}

// updateSnapshot is the newer release for the snapshot, or nil.
func (d *daemon) updateSnapshot() *update.Release {
	if !d.wantsUpdates() {
		return nil
	}
	return d.update
}

// firstUpdateCheck waits a little after start: the network may not be up yet.
const firstUpdateCheck = 2 * time.Minute
