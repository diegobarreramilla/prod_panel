package mobile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/mdns"
	"github.com/diegobarreramilla/prod_panel/internal/remote"
	"github.com/diegobarreramilla/prod_panel/internal/store"
)

// phone runs a core and keeps its snapshots.
type phone struct {
	*Core
	snaps chan Snapshot
}

func startPhone(t *testing.T, dir string) *phone {
	t.Helper()
	p := &phone{snaps: make(chan Snapshot, 64)}
	k, err := Start(dir, "Pixel", func(b []byte) {
		var s Snapshot
		if err := json.Unmarshal(b, &s); err != nil {
			t.Error(err)
		}
		p.snaps <- s
	})
	if err != nil {
		t.Fatal(err)
	}
	p.Core = k
	t.Cleanup(k.Stop)
	return p
}

// until waits for a snapshot that ok accepts.
func (p *phone) until(t *testing.T, what string, ok func(Snapshot) bool) Snapshot {
	t.Helper()
	timeout := time.After(10 * time.Second)
	for {
		select {
		case s := <-p.snaps:
			if ok(s) {
				return s
			}
		case <-timeout:
			t.Fatal("timed out waiting for", what)
		}
	}
}

func texts(l []store.Task) []string {
	var out []string
	for _, t := range l {
		out = append(out, t.Text)
	}
	return out
}

// pc is the daemon's side in miniature, as in internal/remote's tests.
type pc struct {
	srv *remote.Server
	st  *store.Store
	mu  sync.Mutex
}

func startPC(t *testing.T) *pc {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	id, _, _, err := remote.NewIdentity("pc")
	if err != nil {
		t.Fatal(err)
	}
	p := &pc{st: st}
	p.srv, err = remote.NewServer(remote.Config{Identity: id, Name: "Desk", Dir: t.TempDir(), Tasks: st,
		Hosts: func() []string { return []string{"127.0.0.1", "192.0.2.7"} }, // as if on two networks
		Push: func(l []store.Task) error {
			p.mu.Lock()
			defer p.mu.Unlock()
			_, err := p.st.Merge(l)
			p.srv.Notify()
			return err
		}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.srv.Close() })
	return p
}

func TestAloneThenPaired(t *testing.T) {
	dir := t.TempDir()
	ph := startPhone(t, dir)
	s := ph.until(t, "first snapshot", func(Snapshot) bool { return true })
	if s.PC != nil || len(s.Tasks) != 0 || s.Protocol != Protocol {
		t.Fatalf("%+v", s)
	}

	// Without a PC, tasks work on their own.
	ph.Send(`task add {"text":"buy milk","priority":2}`)
	s = ph.until(t, "the new task", func(s Snapshot) bool { return len(s.Tasks) == 1 })
	ph.Send(`task add {"text":"  "}`)
	ph.until(t, "an error", func(s Snapshot) bool { return s.Error != "" })

	pcSide := startPC(t)
	pcSide.mu.Lock()
	if err := pcSide.st.AddTask(&store.Task{Text: "review PR"}); err != nil {
		t.Fatal(err)
	}
	pcSide.mu.Unlock()
	inv := pcSide.srv.StartPairing([]string{"127.0.0.1"}, time.Now())
	ph.Send("pair " + inv.URI())
	s = ph.until(t, "paired and synced", func(s Snapshot) bool {
		return s.PC != nil && s.PC.LastSync > 0 && len(s.Tasks) == 2
	})
	if s.PC.Name != "Desk" || s.PC.ErrorCode != "" {
		t.Fatalf("%+v", s.PC)
	}
	pcTasks, _ := pcSide.st.Tasks()
	if !slices.Contains(texts(pcTasks), "buy milk") {
		t.Fatal("the PC did not get the phone's task:", texts(pcTasks))
	}

	// A change on the phone reaches the PC by itself.
	id := s.Tasks[slices.IndexFunc(s.Tasks, func(t store.Task) bool { return t.Text == "review PR" })].ID
	ph.Send(`task done ` + jsonInt(id))
	ph.until(t, "synced after done", func(s Snapshot) bool { return s.PC != nil && !s.PC.Syncing && s.Tasks[len(s.Tasks)-1].Done > 0 })
	deadline := time.Now().Add(5 * time.Second)
	for {
		pcTasks, _ = pcSide.st.Tasks()
		i := slices.IndexFunc(pcTasks, func(t store.Task) bool { return t.Text == "review PR" })
		if pcTasks[i].Done > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the PC did not see the task completed")
		}
		time.Sleep(20 * time.Millisecond)
	}

	// The pairing survives a restart.
	ph.Stop()
	ph = startPhone(t, dir)
	s = ph.until(t, "restarted", func(Snapshot) bool { return true })
	if s.PC == nil || s.PC.Name != "Desk" || len(s.Tasks) != 2 {
		t.Fatalf("%+v", s)
	}

	// Without the PC, the phone says it is offline and keeps working.
	pcSide.srv.Close()
	ph.Send("sync")
	ph.until(t, "offline", func(s Snapshot) bool { return s.PC != nil && !s.PC.Syncing && s.PC.ErrorCode == "offline" })

	ph.Send("unpair")
	s = ph.until(t, "unpaired", func(s Snapshot) bool { return s.PC == nil })
	if len(s.Tasks) != 2 {
		t.Fatal("unpairing kept the tasks", texts(s.Tasks))
	}
}

func TestBadPairingCode(t *testing.T) {
	ph := startPhone(t, t.TempDir())
	pcSide := startPC(t)
	inv := pcSide.srv.StartPairing([]string{"127.0.0.1"}, time.Now())
	inv.Secret = "wrong"
	ph.Send("pair " + inv.URI())
	s := ph.until(t, "an error", func(s Snapshot) bool { return s.Error != "" })
	if s.PC != nil || s.PairError != remote.ErrCodeBadSecret {
		t.Fatalf("paired with a wrong code, or did not say why: %+v", s)
	}
	ph.Send("pair not-a-uri")
	ph.until(t, "a bad link", func(s Snapshot) bool { return s.PairError == ErrCodeBadLink })
}

func jsonInt(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func TestSettings(t *testing.T) {
	dir := t.TempDir()
	ph := startPhone(t, dir)
	s := ph.until(t, "first snapshot", func(Snapshot) bool { return true })
	if s.Config.Panel.Theme != "auto" || s.Config.Phone.Theme != "pc" || s.Config.Tasks.View != "all" || s.Config.Panel.Widgets[0] != "tasks" {
		t.Fatalf("defaults: %+v", s.Config)
	}
	ph.Send(`set panel.theme "nord"`)
	ph.Send(`set tasks.view "week"`)
	ph.Send(`set general.language "es"`)
	ph.until(t, "settings applied", func(s Snapshot) bool {
		return s.Config.Panel.Theme == "nord" && s.Config.Tasks.View == "week" && s.Config.General.Language == "es"
	})
	for _, bad := range []string{`set tasks.view "year"`, `set panel.theme "../x"`, `set panel.widgets ["a b"]`, `set general.language 3`, `set panel.font "x"`} {
		ph.Send(bad)
		ph.until(t, "an error for "+bad, func(s Snapshot) bool { return s.Error != "" })
	}
	ph.Stop()
	ph = startPhone(t, dir)
	s = ph.until(t, "restarted", func(Snapshot) bool { return true })
	if s.Config.Panel.Theme != "nord" || s.Config.Tasks.View != "week" {
		t.Fatalf("settings were not kept: %+v", s.Config)
	}
}

func TestFromPCAndWidget(t *testing.T) {
	dir := t.TempDir()
	ph := startPhone(t, dir)
	ph.Send(`set widget.style {"surface":"#2e3440"}`)
	ph.Send(`task add {"text":"call","priority":3,"due":"2026-12-12"}`)
	ph.until(t, "the task", func(s Snapshot) bool { return len(s.Tasks) == 1 })

	pcSide := startPC(t)
	pcSide.srv.SetState([]byte(`{"focus":{"today":5400,"goal":14400,"week":[]},"commits_today":4,"unpushed":[],
		"github":{"login":"me","pulls":[{"ci":"failure"},{"ci":"success"}],"reviews":[{}]},"streak":6,
		"look":{"theme":"dracula","accent":"#ff0000","radius":4,"border":false}}`))
	ph.Send("pair " + pcSide.srv.StartPairing([]string{"127.0.0.1"}, time.Now()).URI())
	s := ph.until(t, "synced", func(s Snapshot) bool { return s.PC != nil && s.PC.LastSync > 0 })
	p := s.Config.Panel
	if p.Theme != "dracula" || p.Accent != "#ff0000" || p.Radius != 4 || p.Border {
		t.Fatalf("does not follow the PC's look: %+v", p)
	}
	if s.CommitsToday == nil || *s.CommitsToday != 4 || s.GitHub == nil || s.GitHub.Streak != 6 || !present(s.Focus) {
		t.Fatalf("PC data missing: %+v", s)
	}

	b, err := os.ReadFile(filepath.Join(dir, "widget.json"))
	if err != nil {
		t.Fatal(err)
	}
	var w widgetFile
	if err := json.Unmarshal(b, &w); err != nil {
		t.Fatal(err)
	}
	if w.Pending != 1 || w.Tasks[0].Text != "call" || w.Focus == nil || w.Focus.Today != 5400 || w.CIFailing != 1 || w.Reviews != 1 || string(w.Style) != `{"surface":"#2e3440"}` {
		t.Fatalf("widget.json: %s", b)
	}

	// Choosing a theme overrides the PC's.
	ph.Send(`set panel.theme "light"`)
	ph.until(t, "own theme", func(s Snapshot) bool { return s.Config.Panel.Theme == "light" && s.Config.Panel.Accent == "" })
}

// readPC is what the phone keeps about its PC.
func readPC(t *testing.T, dir string) pcFile {
	t.Helper()
	var f pcFile
	b, err := os.ReadFile(filepath.Join(dir, "pc.json"))
	if err != nil || json.Unmarshal(b, &f) != nil {
		t.Fatal("pc.json:", err)
	}
	return f
}

// The phone learns where the PC is at every sync, and scanning the same PC
// again (it moved to another address) keeps what it knew.
func TestFollowsThePC(t *testing.T) {
	dir := t.TempDir()
	ph := startPhone(t, dir)
	pcSide := startPC(t)
	inv := pcSide.srv.StartPairing([]string{"localhost"}, time.Now())
	ph.Send("pair " + inv.URI())
	ph.until(t, "synced", func(s Snapshot) bool { return s.PC != nil && s.PC.LastSync > 0 })
	if h := readPC(t, dir).PC.Hosts; !slices.Equal(h, []string{"localhost", "127.0.0.1", "192.0.2.7"}) {
		t.Fatal("the address that answered, then the PC's:", h)
	}

	ph.Send(`task add {"text":"keep me"}`)
	ph.until(t, "sent", func(s Snapshot) bool { return len(s.Tasks) == 1 && s.PC != nil && !s.PC.Syncing })
	before := readPC(t, dir)
	if before.Cursors.Sent == 0 {
		t.Fatal("nothing sent yet")
	}
	inv = pcSide.srv.StartPairing([]string{"127.0.0.1"}, time.Now())
	ph.Send("pair " + inv.URI())
	ph.until(t, "scanned again", func(s Snapshot) bool { return s.PC != nil && s.PC.LastSync >= before.LastSync && !s.PC.Syncing })
	after := readPC(t, dir)
	if after.Cursors.Sent < before.Cursors.Sent || after.PC.Hosts[0] != "127.0.0.1" || !slices.Contains(after.PC.Hosts, "localhost") {
		t.Fatalf("before %+v\nafter %+v", before, after)
	}
}

func TestRepaired(t *testing.T) {
	old := &pcFile{PC: remote.PC{Name: "Desk", Hosts: []string{"192.168.1.20"}, Port: 7381, Fingerprint: "fp1"},
		Cursors: remote.Cursors{Received: 5, Sent: 7}, LastSync: 9}
	same := repaired(old, remote.PC{Name: "Desk 2", Hosts: []string{"192.168.1.30"}, Port: 7382, Fingerprint: "fp1"})
	if same.Cursors != old.Cursors || same.LastSync != 9 || same.PC.Name != "Desk 2" || same.PC.Port != 7382 ||
		!slices.Equal(same.PC.Hosts, []string{"192.168.1.30", "192.168.1.20"}) {
		t.Fatalf("%+v", same)
	}
	if old.PC.Hosts[0] != "192.168.1.20" {
		t.Fatal("the old one must not change")
	}
	other := repaired(old, remote.PC{Name: "Laptop", Hosts: []string{"10.0.0.2"}, Fingerprint: "fp2"})
	if other.Cursors != (remote.Cursors{}) || other.PC.Name != "Laptop" {
		t.Fatalf("another PC starts from scratch: %+v", other)
	}
	if repaired(nil, remote.PC{Fingerprint: "fp1"}).PC.Fingerprint != "fp1" {
		t.Fatal("first pairing")
	}
}

// A PC announced on the local network with the paired PC's fingerprint is
// tried at once; another PC is ignored.
func TestFoundOnTheNetwork(t *testing.T) {
	dir := t.TempDir()
	ph := startPhone(t, dir)
	pcSide := startPC(t)
	inv := pcSide.srv.StartPairing([]string{"127.0.0.1"}, time.Now())
	ph.Send("pair " + inv.URI())
	ph.until(t, "synced", func(s Snapshot) bool { return s.PC != nil && s.PC.LastSync > 0 && !s.PC.Syncing })
	f := readPC(t, dir)
	fp := f.PC.Fingerprint[:announcedFP]

	ph.Send("found " + strings.Repeat("x", announcedFP) + " 192.0.2.50 7381")
	ph.Send("found " + fp + " localhost " + strconv.Itoa(f.PC.Port))
	ph.until(t, "a round through the new address", func(s Snapshot) bool {
		got := readPC(t, dir)
		return s.PC != nil && !s.PC.Syncing && len(got.PC.Hosts) > 0 && got.PC.Hosts[0] == "localhost"
	})
	if got := readPC(t, dir).PC.Hosts; slices.Contains(got, "192.0.2.50") || !slices.Contains(got, "127.0.0.1") {
		t.Fatal("another PC's address, or the old one lost:", got)
	}
	ph.Send("found " + fp + " localhost 0")
	ph.until(t, "a bad port refused", func(s Snapshot) bool { return s.Error != "" })
}

func TestAnnouncedFP(t *testing.T) {
	if announcedFP != mdns.FingerprintLen {
		t.Fatal("the phone must match what the PC announces")
	}
}
