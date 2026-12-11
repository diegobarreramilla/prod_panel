package remote

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/store"
)

func openStore(t *testing.T) *store.Store {
	t.Helper()
	s, err := store.Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func identity(t *testing.T, name string) Identity {
	t.Helper()
	id, _, _, err := NewIdentity(name)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// pc is a daemon in miniature: a store owned by one goroutine, as in the
// real loop, and the server.
type pc struct {
	srv *Server
	st  *store.Store
	mu  sync.Mutex
}

func newPC(t *testing.T, dir string) *pc {
	t.Helper()
	p := &pc{st: openStore(t)}
	srv, err := NewServer(Config{Identity: identity(t, "pc"), Name: "Desk", Port: 0, Dir: dir, Tasks: p.st,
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
	p.srv = srv
	t.Cleanup(func() { srv.Close() })
	return p
}

func ctx(t *testing.T) context.Context {
	c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return c
}

func TestInviteURI(t *testing.T) {
	i := Invite{Hosts: []string{"192.168.1.20", "desk.tail1.ts.net"}, Port: 7381, Fingerprint: "abc_-", Secret: "s3"}
	got, err := ParseInvite(i.URI())
	if err != nil || got.Port != 7381 || len(got.Hosts) != 2 || got.Hosts[1] != "desk.tail1.ts.net" || got.Fingerprint != "abc_-" || got.Secret != "s3" {
		t.Fatal(got, err)
	}
	for _, bad := range []string{"https://pair?p=1", "prodpanel://pair?h=a&p=0&fp=x&s=y", "prodpanel://pair?h=a&p=1&fp=x"} {
		if _, err := ParseInvite(bad); err == nil {
			t.Error("accepted", bad)
		}
	}
	var re *RemoteError
	if _, err := ParseInvite("prodpanel://pair?v=99&h=a&p=1&fp=x&s=y"); !errors.As(err, &re) || re.Code != ErrCodeUpdatePhone {
		t.Fatal("a newer code asks to update the phone:", err)
	}
}

func TestPairAndSync(t *testing.T) {
	dialTimeout = 300 * time.Millisecond
	t.Cleanup(func() { dialTimeout = 3 * time.Second })
	dir := t.TempDir()
	p := newPC(t, dir)
	if on, _ := p.srv.Status(); on {
		t.Fatal("nothing paired: it must not listen")
	}
	phone, phoneID := openStore(t), identity(t, "phone")

	inv := p.srv.StartPairing([]string{"192.0.2.1", "127.0.0.1"}, time.Now()) // the first does not answer
	if on, _ := p.srv.Status(); !on {
		t.Fatal("pairing must listen")
	}
	// A stranger with a wrong code gets nothing.
	bad := inv
	bad.Secret = "nope"
	var re *RemoteError
	if _, err := Pair(ctx(t), bad.URI(), identity(t, "x"), "x"); !errors.As(err, &re) || re.Code != ErrCodeBadSecret {
		t.Fatal(err)
	}
	pcInfo, err := Pair(ctx(t), inv.URI(), phoneID, "Pixel 8")
	if err != nil || pcInfo.Name != "Desk" || pcInfo.Fingerprint != inv.Fingerprint {
		t.Fatal(pcInfo, err)
	}
	if d := p.srv.Devices(); len(d) != 1 || d[0].Name != "Pixel 8" || p.srv.Pairing() != nil {
		t.Fatal("one device, and the code is used up:", d)
	}
	if _, err := Pair(ctx(t), inv.URI(), identity(t, "y"), "y"); err == nil {
		t.Fatal("a code pairs only once")
	}

	// Tasks on both sides before the first sync.
	a := store.Task{Text: "from the PC", Priority: 3}
	p.st.AddTask(&a)
	b := store.Task{Text: "from the phone"}
	phone.AddTask(&b)
	p.srv.SetState(json.RawMessage(`{"focus":{"today":3600}}`))

	cur, state, err := Sync(ctx(t), pcInfo, phoneID, "Pixel 8", phone, Cursors{})
	if err != nil {
		t.Fatal(err)
	}
	if string(state) != `{"focus":{"today":3600}}` || cur.Received == 0 || cur.Sent != b.Updated {
		t.Fatal(string(state), cur)
	}
	for _, s := range []*store.Store{p.st, phone} {
		if l, _ := s.Tasks(); len(l) != 2 {
			t.Fatal("both have both:", l)
		}
	}

	// Later, the phone completes a task; the next round brings it to the PC.
	l, _ := phone.Tasks()
	for _, x := range l {
		if x.UID == a.UID {
			phone.SetDone(x.ID, time.Now())
		}
	}
	if cur, _, err = Sync(ctx(t), pcInfo, phoneID, "Pixel 8", phone, cur); err != nil {
		t.Fatal(err)
	}
	pl, _ := p.st.Tasks()
	for _, x := range pl {
		if x.UID == a.UID && x.Done == 0 {
			t.Fatal("not completed on the PC")
		}
	}

	// Paired phones survive a restart of the daemon.
	p.srv.Close()
	p2, err := NewServer(Config{Identity: p.srv.cfg.Identity, Name: "Desk", Dir: dir, Tasks: p.st, Push: p.srv.cfg.Push})
	if err != nil || len(p2.Devices()) != 1 {
		t.Fatal(err)
	}
	p2.Close()
}

func TestLiveAndUnpair(t *testing.T) {
	p := newPC(t, t.TempDir())
	inv := p.srv.StartPairing([]string{"127.0.0.1"}, time.Now())
	phoneID := identity(t, "phone")
	pcInfo, err := Pair(ctx(t), inv.URI(), phoneID, "Pixel")
	if err != nil {
		t.Fatal(err)
	}
	pcInfo.Port = p.srv.port

	s, err := Connect(ctx(t), pcInfo, phoneID, "Pixel", 0)
	if err != nil || s.PC != "Desk" {
		t.Fatal(err)
	}
	defer s.Close()
	if m, _ := s.Next(); m.Type != "synced" {
		t.Fatal("nothing yet, so synced at once:", m)
	}
	// A task added on the PC arrives while connected.
	n := store.Task{Text: "live"}
	p.st.AddTask(&n)
	p.srv.Notify()
	if m, err := s.Next(); err != nil || m.Type != "changes" || len(m.Tasks) != 1 || m.Tasks[0].UID != n.UID || m.Cursor != n.Updated {
		t.Fatal(m, err)
	}

	// Unpairing closes the connection and refuses the next one.
	p.srv.RemoveDevice(p.srv.Devices()[0].ID)
	if _, err := s.Next(); err == nil {
		t.Fatal("still connected")
	}
	if on, _ := p.srv.Status(); on {
		t.Fatal("nothing paired: it must stop listening")
	}
	p.srv.StartPairing(nil, time.Now()) // listen again, for the check
	pcInfo.Port = p.srv.port
	var re *RemoteError
	if _, err := Connect(ctx(t), pcInfo, phoneID, "Pixel", 0); !errors.As(err, &re) || re.Code != ErrCodeUnpaired {
		t.Fatal(err)
	}
}

func TestWrongPC(t *testing.T) {
	p := newPC(t, t.TempDir())
	inv := p.srv.StartPairing([]string{"127.0.0.1"}, time.Now())
	inv.Fingerprint = Fingerprint([]byte("another PC"))
	if _, err := Pair(ctx(t), inv.URI(), identity(t, "phone"), "x"); err == nil {
		t.Fatal("a PC with another certificate must be refused")
	}
	if p.srv.Pairing() == nil {
		t.Fatal("the phone left before sending the code")
	}
}

func TestPairingLimits(t *testing.T) {
	p := newPC(t, t.TempDir())
	now := time.Now()
	inv := p.srv.StartPairing([]string{"127.0.0.1"}, now)
	bad := inv
	bad.Secret = "x"
	for range maxTries {
		Pair(ctx(t), bad.URI(), identity(t, "x"), "x")
	}
	if p.srv.Pairing() != nil {
		t.Fatal("too many wrong codes cancel the pairing")
	}
	p.srv.StartPairing(nil, now)
	if p.srv.Expire(now.Add(pairingTTL - time.Second)) || !p.srv.Expire(now.Add(pairingTTL)) || p.srv.Pairing() != nil {
		t.Fatal("expiry")
	}
}

func TestProtocolMismatch(t *testing.T) {
	p := newPC(t, t.TempDir())
	inv := p.srv.StartPairing([]string{"127.0.0.1"}, time.Now())
	id := identity(t, "phone")
	pcInfo, err := Pair(ctx(t), inv.URI(), id, "x")
	if err != nil {
		t.Fatal(err)
	}
	c, err := dial(ctx(t), pcInfo.Hosts, pcInfo.Port, pcInfo.Fingerprint, id)
	if err != nil {
		t.Fatal(err)
	}
	s := newSession(c)
	defer s.Close()
	s.Send(Message{Type: "hello", Protocol: Protocol + 1})
	var re *RemoteError
	if _, err := s.Next(); !errors.As(err, &re) || re.Code != ErrCodeUpdatePC {
		t.Fatal(err)
	}
}

func TestLoadIdentity(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "remote")
	a, err := LoadIdentity(dir, "pc")
	if err != nil {
		t.Fatal(err)
	}
	b, err := LoadIdentity(dir, "pc")
	if err != nil || a.Fingerprint != b.Fingerprint {
		t.Fatal("the same identity every time", err)
	}
}
