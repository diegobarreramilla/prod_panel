package mobile

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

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
	if s.PC != nil {
		t.Fatal("paired with a wrong code")
	}
	ph.Send("pair not-a-uri")
	ph.until(t, "an error", func(s Snapshot) bool { return s.Error != "" })
}

func jsonInt(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
