package remote

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/diegobarreramilla/prod_panel/internal/store"
)

const (
	pairingTTL   = 5 * time.Minute
	maxTries     = 5 // wrong codes before pairing is cancelled
	maxPush      = 10000
	maxName      = 60
	handshakeTTL = 10 * time.Second
	writeTTL     = 30 * time.Second
)

// Device is a paired phone.
type Device struct {
	ID          string    `json:"id"` // short form of the fingerprint
	Name        string    `json:"name"`
	Fingerprint string    `json:"fingerprint"`
	Paired      time.Time `json:"paired"`
	LastSeen    time.Time `json:"last_seen"`
}

// Pairing is an invitation waiting for a phone.
type Pairing struct {
	Invite  Invite
	Expires time.Time
	tries   int
}

// Tasks is what the server reads from the store, from any goroutine.
type Tasks interface {
	Changes(since int64) ([]store.Task, error)
}

type Config struct {
	Identity Identity
	Name     string // of this PC, as the phone shows it
	Port     int
	Dir      string // where devices.json is kept
	Tasks    Tasks
	// Push applies tasks sent by a phone. It is called from a connection's
	// goroutine and must hand them to whoever owns the store, and wait.
	Push func([]store.Task) error
	// Changed is called, from any goroutine, when the devices, the pairing or
	// the listening state change.
	Changed func()
	// Hosts lists where phones can reach this PC now (remote.Hosts); welcome
	// carries it so that a phone follows the PC to a new address. Optional.
	Hosts func() []string
	// Look takes a phone's change of the shared look (protocol 3) and
	// returns the look as it is after it. The format is the daemon's
	// (internal/app/look.go). Optional.
	Look func(change json.RawMessage) (json.RawMessage, error)
	// Announce publishes the PC on the local network while it listens
	// (internal/mdns), for phones that lost its address. Optional.
	Announce func(port int) (io.Closer, error)
}

// Server accepts paired phones. It only listens while a phone is paired or
// one is being paired.
type Server struct {
	cfg     Config
	mu      sync.Mutex
	devices []Device
	pairing *Pairing
	ln      net.Listener
	port    int // listened on; Config.Port, unless that is 0 (tests)
	listErr error
	ad      io.Closer // the announcement, while listening
	speaks  int       // Protocol; older in tests, to play an older PC
	conns   map[*conn]struct{}
	state   []byte
}

func NewServer(cfg Config) (*Server, error) {
	s := &Server{cfg: cfg, conns: map[*conn]struct{}{}, speaks: Protocol}
	b, err := os.ReadFile(s.devicesPath())
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if b != nil {
		if err := json.Unmarshal(b, &s.devices); err != nil {
			return nil, err
		}
	}
	s.mu.Lock()
	s.listen()
	s.mu.Unlock()
	return s, nil
}

func (s *Server) devicesPath() string { return filepath.Join(s.cfg.Dir, "devices.json") }

// saveDevices runs with mu held.
func (s *Server) saveDevices() {
	b, _ := json.MarshalIndent(s.devices, "", "  ")
	os.MkdirAll(s.cfg.Dir, 0o700)
	tmp := s.devicesPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		log.Printf("phone: %v", err)
		return
	}
	if err := os.Rename(tmp, s.devicesPath()); err != nil {
		log.Printf("phone: %v", err)
	}
}

// listen starts or stops listening as needed; with mu held.
func (s *Server) listen() {
	want := len(s.devices) > 0 || s.pairing != nil
	switch {
	case want && s.ln == nil:
		ln, err := net.Listen("tcp", ":"+strconv.Itoa(s.cfg.Port))
		s.listErr = err
		if err != nil {
			log.Printf("phone: %v", err)
			return
		}
		s.port = ln.Addr().(*net.TCPAddr).Port
		s.ln = tls.NewListener(ln, &tls.Config{
			MinVersion:   tls.VersionTLS13,
			Certificates: []tls.Certificate{s.cfg.Identity.Cert},
			ClientAuth:   tls.RequireAnyClientCert, // checked against the paired ones
		})
		go s.accept(s.ln)
		if s.cfg.Announce != nil {
			if s.ad, err = s.cfg.Announce(s.port); err != nil {
				log.Printf("phone: not announced on the local network: %v", err)
			}
		}
	case !want && s.ln != nil:
		s.ln.Close()
		s.ln, s.listErr = nil, nil
		s.unannounce()
	}
}

// unannounce withdraws the announcement; with mu held.
func (s *Server) unannounce() {
	if s.ad != nil {
		s.ad.Close()
		s.ad = nil
	}
}

func (s *Server) changed() {
	if s.cfg.Changed != nil {
		go s.cfg.Changed()
	}
}

// Status says whether it listens, and why not if it should.
func (s *Server) Status() (listening bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ln != nil, s.listErr
}

func (s *Server) Devices() []Device {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Device{}, s.devices...) // [] rather than null in JSON
}

// Pairing returns the invitation in progress, or nil.
func (s *Server) Pairing() *Pairing {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pairing == nil {
		return nil
	}
	p := *s.pairing
	return &p
}

// StartPairing invites one phone, reachable at hosts, for a few minutes.
func (s *Server) StartPairing(hosts []string, now time.Time) Invite {
	secret := make([]byte, 16)
	rand.Read(secret)
	s.mu.Lock()
	s.pairing = &Pairing{Expires: now.Add(pairingTTL)}
	s.listen()
	inv := Invite{Hosts: hosts, Port: s.port, Fingerprint: s.cfg.Identity.Fingerprint,
		Secret: base64.RawURLEncoding.EncodeToString(secret)}
	s.pairing.Invite = inv
	s.mu.Unlock()
	s.changed()
	return inv
}

func (s *Server) CancelPairing() {
	s.mu.Lock()
	s.pairing = nil
	s.listen()
	s.mu.Unlock()
	s.changed()
}

// Expire ends a pairing past its time, and says whether it did.
func (s *Server) Expire(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pairing == nil || now.Before(s.pairing.Expires) {
		return false
	}
	s.pairing = nil
	s.listen()
	s.changed()
	return true
}

// RemoveDevice unpairs a phone and closes its connections.
func (s *Server) RemoveDevice(id string) {
	s.mu.Lock()
	i := slices.IndexFunc(s.devices, func(d Device) bool { return d.ID == id })
	if i < 0 {
		s.mu.Unlock()
		return
	}
	fp := s.devices[i].Fingerprint
	s.devices = slices.Delete(s.devices, i, i+1)
	s.saveDevices()
	for c := range s.conns {
		if c.fingerprint == fp {
			c.Close()
		}
	}
	s.listen()
	s.mu.Unlock()
	s.changed()
}

// SetState sets what the PC alone knows (time, unpushed work…), sent to
// phones whenever it changes.
func (s *Server) SetState(b []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if bytes.Equal(b, s.state) {
		return
	}
	s.state = b
	for c := range s.conns {
		c.wakeUp()
	}
}

// Notify tells the connected phones that tasks may have changed.
func (s *Server) Notify() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.conns {
		c.wakeUp()
	}
}

func (s *Server) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.conns {
		c.Close()
	}
	if s.ln != nil {
		s.ln.Close()
		s.ln = nil
	}
	s.unannounce()
	return nil
}

func (s *Server) accept(ln net.Listener) {
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		go s.serve(c.(*tls.Conn))
	}
}

type conn struct {
	*tls.Conn
	fingerprint string
	mu          sync.Mutex // writes
	wake        chan struct{}
}

func (c *conn) send(m Message) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.SetWriteDeadline(time.Now().Add(writeTTL))
	_, err = c.Write(append(b, '\n'))
	return err
}

func (c *conn) wakeUp() {
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

func (c *conn) fail(code, detail string) {
	c.send(Message{Type: "error", Code: code, Detail: detail})
	c.Close()
}

func (s *Server) device(fp string) *Device {
	i := slices.IndexFunc(s.devices, func(d Device) bool { return d.Fingerprint == fp })
	if i < 0 {
		return nil
	}
	return &s.devices[i]
}

func (s *Server) serve(tc *tls.Conn) {
	defer tc.Close()
	tc.SetDeadline(time.Now().Add(handshakeTTL))
	if err := tc.Handshake(); err != nil {
		return
	}
	c := &conn{Conn: tc, fingerprint: Fingerprint(tc.ConnectionState().PeerCertificates[0].Raw), wake: make(chan struct{}, 1)}
	in := bufio.NewScanner(c)
	in.Buffer(make([]byte, 64<<10), MaxLine)
	read := func() (Message, bool) {
		var m Message
		if !in.Scan() || json.Unmarshal(in.Bytes(), &m) != nil {
			return m, false
		}
		return m, true
	}

	m, ok := read()
	if !ok {
		return
	}
	if m.Type == "pair" {
		if !s.pair(c, m) {
			return
		}
		if m, ok = read(); !ok {
			return
		}
	}
	s.mu.Lock()
	paired := s.device(c.fingerprint) != nil
	s.mu.Unlock()
	if !paired {
		c.fail(ErrCodeUnpaired, "")
		return
	}
	if m.Type != "hello" {
		c.fail(ErrCodeBadMessage, "hello first")
		return
	}
	switch {
	case m.Protocol > s.speaks:
		c.fail(ErrCodeUpdatePC, "")
		return
	case m.Protocol < MinProtocol:
		c.fail(ErrCodeUpdatePhone, "")
		return
	}
	tc.SetDeadline(time.Time{})
	s.mu.Lock()
	d := s.device(c.fingerprint)
	if d == nil { // unpaired meanwhile
		s.mu.Unlock()
		return
	}
	d.LastSeen = time.Now()
	if n := clean(m.Name); n != "" {
		d.Name = n
	}
	s.saveDevices()
	s.conns[c] = struct{}{}
	s.mu.Unlock()
	s.changed()
	defer func() {
		s.mu.Lock()
		delete(s.conns, c)
		s.mu.Unlock()
	}()
	welcome := Message{Type: "welcome", Protocol: s.speaks, Name: s.cfg.Name}
	if m.Protocol >= 2 && s.cfg.Hosts != nil {
		welcome.Hosts = s.cfg.Hosts()
	}
	if c.send(welcome) != nil {
		return
	}

	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go s.write(ctx, c, m.Cursor)
	for {
		m, ok := read()
		if !ok {
			return
		}
		switch m.Type {
		case "push":
			if len(m.Tasks) > maxPush {
				c.fail(ErrCodeBadMessage, "too many tasks")
				return
			}
			if err := s.cfg.Push(m.Tasks); err != nil {
				c.send(Message{Type: "error", Code: ErrCodeBadMessage, Detail: err.Error()})
				continue
			}
			c.send(Message{Type: "ack"})
		case "look":
			if s.cfg.Look == nil {
				c.fail(ErrCodeBadMessage, m.Type)
				return
			}
			look, err := s.cfg.Look(m.Look)
			if err != nil {
				c.send(Message{Type: "error", Code: ErrCodeBadMessage, Detail: err.Error()})
				continue
			}
			c.send(Message{Type: "look_ok", Look: look})
		default:
			c.fail(ErrCodeBadMessage, m.Type)
			return
		}
	}
}

// pair checks a pairing request and, if right, remembers the phone.
func (s *Server) pair(c *conn, m Message) bool {
	s.mu.Lock()
	p := s.pairing
	ok := p != nil && time.Now().Before(p.Expires) &&
		subtle.ConstantTimeCompare([]byte(m.Secret), []byte(p.Invite.Secret)) == 1
	if !ok {
		if p != nil {
			if p.tries++; p.tries >= maxTries {
				s.pairing = nil
				s.listen()
				s.changed()
			}
		}
		s.mu.Unlock()
		c.fail(ErrCodeBadSecret, "")
		return false
	}
	if d := s.device(c.fingerprint); d == nil {
		now := time.Now()
		s.devices = append(s.devices, Device{ID: c.fingerprint[:12], Name: clean(m.Name), Fingerprint: c.fingerprint, Paired: now, LastSeen: now})
		s.saveDevices()
	}
	s.pairing = nil // one phone per code
	s.mu.Unlock()
	s.changed()
	return c.send(Message{Type: "paired", Name: s.cfg.Name}) == nil
}

// write sends the phone what changed since its cursor, then the PC's state,
// then "synced"; and again whenever woken.
func (s *Server) write(ctx context.Context, c *conn, cursor int64) {
	var sentState []byte
	first := true
	for {
		tasks, err := s.cfg.Tasks.Changes(cursor)
		if err != nil {
			log.Printf("phone: %v", err)
		}
		if len(tasks) > 0 {
			cursor = tasks[len(tasks)-1].Updated // oldest change first
			if c.send(Message{Type: "changes", Tasks: tasks, Cursor: cursor}) != nil {
				return
			}
		}
		s.mu.Lock()
		state := s.state
		s.mu.Unlock()
		if state != nil && !bytes.Equal(state, sentState) {
			if c.send(Message{Type: "state", State: state}) != nil {
				return
			}
			sentState = state
		}
		if first {
			first = false
			if c.send(Message{Type: "synced", Cursor: cursor}) != nil {
				return
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-c.wake:
		}
	}
}

// clean keeps a device name short and printable.
func clean(s string) string {
	out := []rune{}
	for _, r := range s {
		if r >= ' ' && r != utf8.RuneError && len(out) < maxName {
			out = append(out, r)
		}
	}
	return string(out)
}
