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
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/remote"
	"github.com/diegobarreramilla/prod_panel/internal/store"
	"github.com/diegobarreramilla/prod_panel/internal/tasks"
)

// Protocol is the version of the snapshot and of the commands, as in the
// desktop daemon.
const Protocol = 1

// ErrCodeBadLink is a pairing link that is not one; the others are remote's.
const ErrCodeBadLink = "bad_link"

// ErrCodeNoAnswer: pairing reached no address of the PC in time.
const ErrCodeNoAnswer = "no_answer"

// syncTimeout bounds one round with the PC, including trying every address.
const syncTimeout = 30 * time.Second

// pcFile is what the phone keeps about its PC, in pc.json.
type pcFile struct {
	PC       remote.PC       `json:"pc"`
	Cursors  remote.Cursors  `json:"cursors"`
	LastSync int64           `json:"last_sync"`
	State    json.RawMessage `json:"state"`
	// The PC's look as it answered the phone's last change: newer, for a
	// moment, than the one in State.
	Look *Look `json:"look,omitempty"`
}

// Core is a running phone core.
type Core struct {
	cmds    chan string
	done    chan struct{}
	stopped chan struct{}
}

type syncResult struct {
	pc    *pcFile // paired PC, after pairing
	cur   remote.Cursors
	state json.RawMessage
	hosts []string // where the PC is now, if it said
	// The PC answered the look change stamped lookAt: look is its look
	// after it, nil if refused.
	lookDone bool
	lookAt   int64
	look     json.RawMessage
	err      error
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

	pairErr   string // code of the last failed pairing, until the next one
	settings  Settings
	widget    []byte // widget.json as last written
	widgetRev int
	results   chan syncResult

	gh      ghState
	fetched chan fetchResult
	logins  chan loginEvent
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
	c := &core{dir: dir, name: name, id: id, st: st, emit: emit, settings: loadSettings(dir),
		results: make(chan syncResult, 1), fetched: make(chan fetchResult, 1), logins: make(chan loginEvent, 1)}
	c.pc = c.loadPC()
	c.loadGitHub()
	k := &Core{cmds: make(chan string, 16), done: make(chan struct{}), stopped: make(chan struct{})}
	go c.run(k)
	return k, nil
}

// Send queues a command line: "task <verb> <json>", "set <key> <json>",
// "login" and "login cancel" as on the desktop, and "logout", "pair <uri>",
// "sync" (with the PC and GitHub) or "unpair".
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
	defer c.gh.stopLogin()
	c.publish()
	if c.pc != nil {
		c.startSync(ctx, "")
	}
	c.fetchGitHub(ctx)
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
		case r := <-c.fetched:
			c.fetchDone(ctx, r)
		case e := <-c.logins:
			c.loginStep(ctx, e)
		case <-tick.C:
			if c.pc != nil {
				c.startSync(ctx, "")
			}
			if time.Since(c.gh.last) >= githubEvery {
				c.fetchGitHub(ctx)
			}
		}
		c.publish()
	}
}

func (c *core) command(ctx context.Context, line string) error {
	if ok, err := c.githubCommand(ctx, line); ok {
		return err
	}
	switch {
	case line == "sync":
		if c.pc == nil && c.gh.token == "" {
			return errors.New("nothing to sync with")
		}
		if c.pc != nil {
			c.startSync(ctx, "")
		}
		c.fetchGitHub(ctx)
		return nil
	case strings.HasPrefix(line, "pair "):
		if c.syncing {
			return errors.New("busy syncing, try again")
		}
		c.pairErr = ""
		c.startSync(ctx, strings.TrimSpace(strings.TrimPrefix(line, "pair ")))
		return nil
	case strings.HasPrefix(line, "set "):
		key, value, _ := strings.Cut(strings.TrimPrefix(line, "set "), " ")
		next := c.settings
		if err := next.set(key, []byte(value)); err != nil {
			return err
		}
		share := next.SyncLook && c.pc != nil
		switch {
		case slices.Contains(lookKeys, key) && share:
			if next.LookPending == nil {
				next.LookPending = map[string]json.RawMessage{}
			}
			next.LookPending[key] = json.RawMessage(value)
			// Newer than anything seen from the PC, even with its clock ahead.
			var seen int64
			if l := c.pcLook(); l != nil {
				seen = l.Updated
			}
			next.LookAt = max(time.Now().UnixMilli(), seen+1, next.LookAt+1)
		case key == "phone.sync_look" && !next.SyncLook && c.settings.SyncLook:
			// Keep looking the same: the shared look becomes the phone's own.
			p := c.settings.config(c.pcLook(), c.pc != nil).Panel
			next.Theme, next.Accent = p.Theme, p.Accent
			next.LookPending, next.LookAt = nil, 0
		case key == "phone.sync_look":
			next.LookPending, next.LookAt = nil, 0 // sharing again: the PC's look
		}
		c.settings = next
		if err := c.settings.save(c.dir); err != nil {
			return err
		}
		if len(c.settings.LookPending) > 0 && share {
			c.startSync(ctx, "")
		}
		return nil
	case strings.HasPrefix(line, "found "):
		return c.found(ctx, strings.Fields(strings.TrimPrefix(line, "found ")))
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
	look, lookAt := c.lookChange()
	go func() {
		ctx, cancel := context.WithTimeout(ctx, syncTimeout)
		defer cancel()
		var r syncResult
		if uri != "" {
			if _, err := remote.ParseInvite(uri); err != nil {
				var re *remote.RemoteError
				if !errors.As(err, &re) {
					err = &remote.RemoteError{Code: ErrCodeBadLink, Detail: err.Error()}
				}
				out <- syncResult{err: err}
				return
			}
			p, err := remote.Pair(ctx, uri, id, name)
			if err != nil {
				out <- syncResult{err: err}
				return
			}
			pc = repaired(pc, p)
			r.pc = pc
		}
		round, err := remote.Sync(ctx, pc.PC, id, name, st, pc.Cursors, look)
		r.cur, r.state, r.hosts, r.err = round.Cursors, round.State, round.Hosts, err
		r.lookDone, r.lookAt, r.look = round.LookDone, lookAt, round.Look
		out <- r
	}()
}

func (c *core) finishSync(ctx context.Context, r syncResult) {
	c.syncing = false
	if r.pc != nil { // paired, even if the first round failed
		c.pc = r.pc
	}
	if c.pc == nil { // pairing failed
		c.lastErr, c.pairErr = r.err.Error(), pairErrCode(r.err)
		return
	}
	c.errCode = errCode(r.err)
	if r.err == nil {
		c.pc.Cursors, c.pc.LastSync = r.cur, time.Now().Unix()
		if r.state != nil {
			c.pc.State = r.state
		}
		// Follow the PC if its address changed (a new lease, another network).
		c.pc.PC.Hosts = remote.MergeHosts(r.hosts, c.pc.PC.Hosts)
		c.lookAnswered(r)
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

// pcLook is the newest look known from the PC, or nil.
func (c *core) pcLook() *Look {
	if c.pc == nil {
		return nil
	}
	var st pcState
	if present(c.pc.State) {
		_ = json.Unmarshal(c.pc.State, &st)
	}
	return newer(st.Look, c.pc.Look)
}

// lookChange is the look change the PC has not taken yet, as the "look"
// message carries it (internal/app.lookChange), and its stamp.
func (c *core) lookChange() (json.RawMessage, int64) {
	s := c.settings
	if !s.SyncLook || len(s.LookPending) == 0 {
		return nil, 0
	}
	b, err := json.Marshal(struct {
		Updated int64                      `json:"updated"`
		Set     map[string]json.RawMessage `json:"set"`
	}{s.LookAt, s.LookPending})
	if err != nil {
		return nil, 0
	}
	return b, s.LookAt
}

// lookAnswered takes the PC's answer to a look change: its look after it,
// and the change is no longer pending unless another came meanwhile.
func (c *core) lookAnswered(r syncResult) {
	if !r.lookDone {
		return
	}
	var l Look
	if r.look != nil && json.Unmarshal(r.look, &l) == nil {
		c.pc.Look = newer(c.pc.Look, &l)
	}
	if c.settings.LookAt == r.lookAt {
		c.settings.LookPending, c.settings.LookAt = nil, 0
		if err := c.settings.save(c.dir); err != nil {
			c.lastErr = err.Error()
		}
	}
}

// announcedFP is how much of its fingerprint a PC announces on the local
// network (internal/mdns.FingerprintLen).
const announcedFP = 16

// found takes a PC announced on the local network, "<fingerprint> <host>
// <port>" as the app's discovery reports it (Native.java). If it is the
// paired PC at an address the phone did not try first, the phone tries it
// now. The fingerprint is only a hint: the connection checks the whole one.
func (c *core) found(ctx context.Context, f []string) error {
	if len(f) != 3 {
		return errors.New("found: want <fingerprint> <host> <port>")
	}
	port, err := strconv.Atoi(f[2])
	if err != nil || port <= 0 || port > 65535 {
		return errors.New("found: bad port")
	}
	if c.pc == nil || len(f[0]) < announcedFP || !strings.HasPrefix(c.pc.PC.Fingerprint, f[0]) {
		return nil // another PC on the network
	}
	hosts := remote.MergeHosts([]string{f[1]}, c.pc.PC.Hosts)
	if len(hosts) == 0 || (len(c.pc.PC.Hosts) > 0 && hosts[0] == c.pc.PC.Hosts[0] && port == c.pc.PC.Port) {
		return nil // nothing new
	}
	c.pc.PC.Hosts, c.pc.PC.Port = hosts, port
	if err := c.savePC(); err != nil {
		return err
	}
	c.startSync(ctx, "")
	return nil
}

// repaired is the PC after scanning its code: a new one starts from scratch,
// but the same PC (same certificate) scanned again, typically because it
// moved to another address, keeps what the phone knew and only learns where
// it is now.
func repaired(old *pcFile, p remote.PC) *pcFile {
	if old == nil || old.PC.Fingerprint != p.Fingerprint {
		return &pcFile{PC: p}
	}
	next := *old
	next.PC.Name, next.PC.Port = p.Name, p.Port
	next.PC.Hosts = remote.MergeHosts(p.Hosts, old.PC.Hosts)
	return &next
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

// pairErrCode is errCode for a pairing. The phone has just read the PC's
// address from its screen, so when nothing answers there, the likely cause is
// the PC's firewall: "no_answer" sends the person to the PC's settings, which
// offer to open it.
func pairErrCode(err error) string {
	var ne net.Error
	if code := errCode(err); code != "offline" || !errors.As(err, &ne) || !ne.Timeout() {
		return code
	}
	return ErrCodeNoAnswer
}

func (c *core) publish() {
	l, err := c.st.Tasks()
	if err != nil {
		c.lastErr = err.Error()
	}
	tasks.Sort(l)
	s := c.snapshot(l)
	c.writeWidget(s)
	s.WidgetRev = c.widgetRev
	if b, err := json.Marshal(s); err == nil {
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
	return writeFile(filepath.Join(c.dir, "pc.json"), b)
}
