// Package mobile is ProdPanel's core on the phone: the tasks, pairing with a
// PC and syncing with it. The Android app loads it as a shared library
// (cmd/prodcore) and talks to it as prodpanel-ui talks to the daemon: it
// sends command lines and receives whole snapshots.
//
// Like the daemon, one goroutine owns all state; sync rounds run on their
// own and report back to it.
package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/remote"
	"github.com/diegobarreramilla/prod_panel/internal/store"
	"github.com/diegobarreramilla/prod_panel/internal/tasks"
)

// Protocol is the version of the snapshot and of the commands, as in the
// desktop daemon.
const Protocol = 1

// syncTimeout bounds one round with the PC, including trying every address.
const syncTimeout = 30 * time.Second

// Snapshot is what the phone's UI renders. Its fields have the names and
// shapes of the desktop snapshot, so that the same tiles can read them.
type Snapshot struct {
	Protocol int          `json:"protocol"`
	Error    string       `json:"error"` // of the last command, or ""
	Tasks    []store.Task `json:"tasks"` // pending first; see tasks.Sort
	PC       *PCStatus    `json:"pc"`    // null until paired
	// From the PC, as its last sync left them: focus, commits_today,
	// unpushed and github. Null without a PC.
	FromPC json.RawMessage `json:"from_pc"`
}

// PCStatus is the paired PC and how the last sync went.
type PCStatus struct {
	Name      string `json:"name"`
	Syncing   bool   `json:"syncing"`
	LastSync  int64  `json:"last_sync"`  // unix seconds of the last good round, 0 if none
	ErrorCode string `json:"error_code"` // of the last round: see remote.ErrCode*, or "offline"
}

// pcFile is what the phone keeps about its PC, in pc.json.
type pcFile struct {
	PC       remote.PC       `json:"pc"`
	Cursors  remote.Cursors  `json:"cursors"`
	LastSync int64           `json:"last_sync"`
	State    json.RawMessage `json:"state"`
}

// Core is a running phone core.
type Core struct {
	cmds    chan string
	results chan syncResult
	done    chan struct{}
	stopped chan struct{}
}

type syncResult struct {
	pc    *pcFile // paired PC, after pairing
	cur   remote.Cursors
	state json.RawMessage
	err   error
}

type core struct {
	dir     string
	name    string
	id      remote.Identity
	st      *store.Store
	pc      *pcFile
	syncing bool
	again   bool // something changed during a round: sync once more
	errCode string
	lastErr string
	emit    func([]byte)
	results chan syncResult
}

// Start opens the phone's data in dir (the app's private storage) and calls
// emit with each new snapshot, the first one right away. name is the phone's,
// as the PC lists it. emit is called from the core's goroutine, one call at
// a time.
func Start(dir, name string, emit func([]byte)) (*Core, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	id, err := remote.LoadIdentity(filepath.Join(dir, "remote"), name)
	if err != nil {
		return nil, err
	}
	st, err := store.Open(filepath.Join(dir, "prodpanel.db"))
	if err != nil {
		return nil, err
	}
	c := &core{dir: dir, name: name, id: id, st: st, emit: emit, results: make(chan syncResult, 1)}
	c.pc = c.loadPC()
	k := &Core{cmds: make(chan string, 16), results: c.results, done: make(chan struct{}), stopped: make(chan struct{})}
	go c.run(k)
	return k, nil
}

// Send queues a command line: "task <verb> <json>" as on the desktop,
// "pair <uri>", "sync" or "unpair".
func (k *Core) Send(line string) {
	select {
	case k.cmds <- line:
	case <-k.done:
	}
}

// Stop ends the core and closes its data. A round in progress is abandoned;
// its cursors are not saved, so the next one repeats it.
func (k *Core) Stop() {
	select {
	case <-k.done:
	default:
		close(k.done)
	}
	<-k.stopped
}

func (c *core) run(k *Core) {
	defer close(k.stopped)
	defer c.st.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c.publish()
	if c.pc != nil {
		c.startSync(ctx, "")
	}
	tick := time.NewTicker(5 * time.Minute) // while the app is open
	defer tick.Stop()
	for {
		select {
		case <-k.done:
			return
		case line := <-k.cmds:
			c.lastErr = ""
			if err := c.command(ctx, strings.TrimSpace(line)); err != nil {
				c.lastErr = err.Error()
			}
		case r := <-c.results:
			c.finishSync(ctx, r)
		case <-tick.C:
			if c.pc != nil {
				c.startSync(ctx, "")
			}
		}
		c.publish()
	}
}

func (c *core) command(ctx context.Context, line string) error {
	switch {
	case line == "sync":
		if c.pc == nil {
			return errors.New("no PC paired")
		}
		c.startSync(ctx, "")
		return nil
	case strings.HasPrefix(line, "pair "):
		if c.syncing {
			return errors.New("busy syncing, try again")
		}
		c.startSync(ctx, strings.TrimSpace(strings.TrimPrefix(line, "pair ")))
		return nil
	case line == "unpair":
		c.pc = nil
		c.errCode = ""
		return os.Remove(filepath.Join(c.dir, "pc.json"))
	}
	handled, err := tasks.Command(c.st, line, time.Now())
	if !handled {
		return errors.New("unknown command")
	}
	if err == nil && c.pc != nil {
		c.startSync(ctx, "")
	}
	return err
}

// startSync runs a round on its own goroutine; with uri, it pairs first.
// One round at a time: a change during a round asks for another one.
func (c *core) startSync(ctx context.Context, uri string) {
	if c.syncing {
		c.again = true
		return
	}
	c.syncing, c.again = true, false
	pc := c.pc
	id, name, st, out := c.id, c.name, c.st, c.results
	go func() {
		ctx, cancel := context.WithTimeout(ctx, syncTimeout)
		defer cancel()
		var r syncResult
		if uri != "" {
			p, err := remote.Pair(ctx, uri, id, name)
			if err != nil {
				out <- syncResult{err: err}
				return
			}
			pc, r.pc = &pcFile{PC: p}, &pcFile{PC: p}
		}
		r.cur, r.state, r.err = remote.Sync(ctx, pc.PC, id, name, st, pc.Cursors)
		out <- r
	}()
}

func (c *core) finishSync(ctx context.Context, r syncResult) {
	c.syncing = false
	if r.pc != nil { // paired, even if the first round failed
		c.pc = r.pc
	}
	if c.pc == nil { // pairing failed
		c.lastErr, c.errCode = r.err.Error(), errCode(r.err)
		return
	}
	c.errCode = errCode(r.err)
	if r.err == nil {
		c.pc.Cursors, c.pc.LastSync = r.cur, time.Now().Unix()
		if r.state != nil {
			c.pc.State = r.state
		}
	}
	if r.err == nil || r.pc != nil {
		if err := c.savePC(); err != nil {
			c.lastErr = err.Error()
		}
	}
	if c.again {
		c.startSync(ctx, "")
	}
}

// errCode turns a round's error into what the UI explains: a protocol code,
// or "offline" when the PC could not be reached.
func errCode(err error) string {
	var re *remote.RemoteError
	switch {
	case err == nil:
		return ""
	case errors.As(err, &re):
		return re.Code
	}
	return "offline"
}

func (c *core) publish() {
	l, err := c.st.Tasks()
	if err != nil {
		c.lastErr = err.Error()
	}
	tasks.Sort(l)
	s := Snapshot{Protocol: Protocol, Error: c.lastErr, Tasks: l}
	if c.pc != nil {
		s.PC = &PCStatus{Name: c.pc.PC.Name, Syncing: c.syncing, LastSync: c.pc.LastSync, ErrorCode: c.errCode}
		s.FromPC = c.pc.State
	}
	b, err := json.Marshal(s)
	if err == nil {
		c.emit(b)
	}
}

func (c *core) loadPC() *pcFile {
	b, err := os.ReadFile(filepath.Join(c.dir, "pc.json"))
	if err != nil {
		return nil
	}
	var p pcFile
	if json.Unmarshal(b, &p) != nil || p.PC.Fingerprint == "" {
		return nil
	}
	return &p
}

func (c *core) savePC() error {
	b, err := json.Marshal(c.pc)
	if err != nil {
		return err
	}
	tmp := filepath.Join(c.dir, "pc.json.tmp")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(c.dir, "pc.json"))
}
