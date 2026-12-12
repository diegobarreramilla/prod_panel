package remote

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"net"
	"strconv"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/store"
)

// PC is what a phone remembers of a paired PC.
type PC struct {
	Name        string   `json:"name"`
	Hosts       []string `json:"hosts"`
	Port        int      `json:"port"`
	Fingerprint string   `json:"fingerprint"`
}

// dialTimeout per address: the LAN answers at once; a host that is not
// there should not hold up the next one for long.
var dialTimeout = 3 * time.Second

// dial tries each host in order and accepts only the PC's certificate. It
// also says which host answered.
func dial(ctx context.Context, hosts []string, port int, fingerprint string, id Identity) (*tls.Conn, string, error) {
	cfg := &tls.Config{
		MinVersion:         tls.VersionTLS13,
		Certificates:       []tls.Certificate{id.Cert},
		InsecureSkipVerify: true, // no authority: the fingerprint is checked instead
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 || Fingerprint(cs.PeerCertificates[0].Raw) != fingerprint {
				return errors.New("remote: this is not the paired PC")
			}
			return nil
		},
	}
	var errs []error
	for _, h := range hosts {
		d := tls.Dialer{NetDialer: &net.Dialer{Timeout: dialTimeout}, Config: cfg}
		c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(h, strconv.Itoa(port)))
		if err == nil {
			return c.(*tls.Conn), h, nil
		}
		errs = append(errs, err)
		if ctx.Err() != nil {
			break
		}
	}
	return nil, "", errors.Join(errs...)
}

// Session is a connection to the PC.
type Session struct {
	conn     *tls.Conn
	in       *bufio.Scanner
	PC       string   // its name
	Protocol int      // the version it speaks
	Hosts    []string // where it is now, if it said (protocol 2)
	Via      string   // the address that answered
}

func newSession(c *tls.Conn) *Session {
	in := bufio.NewScanner(c)
	in.Buffer(make([]byte, 64<<10), MaxLine)
	return &Session{conn: c, in: in}
}

func (s *Session) Send(m Message) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	s.conn.SetWriteDeadline(time.Now().Add(writeTTL))
	_, err = s.conn.Write(append(b, '\n'))
	return err
}

// Next waits for the PC's next message; an error message becomes a
// *RemoteError.
func (s *Session) Next() (Message, error) {
	var m Message
	if !s.in.Scan() {
		if err := s.in.Err(); err != nil {
			return m, err
		}
		return m, errors.New("remote: the PC closed the connection")
	}
	if err := json.Unmarshal(s.in.Bytes(), &m); err != nil {
		return m, err
	}
	if m.Type == "error" {
		return m, &RemoteError{Code: m.Code, Detail: m.Detail}
	}
	return m, nil
}

func (s *Session) Close() error { return s.conn.Close() }

// Pair uses the code scanned from the PC's screen. name is this phone's, as
// the PC lists it.
func Pair(ctx context.Context, uri string, id Identity, name string) (PC, error) {
	inv, err := ParseInvite(uri)
	if err != nil {
		return PC{}, err
	}
	c, _, err := dial(ctx, inv.Hosts, inv.Port, inv.Fingerprint, id)
	if err != nil {
		return PC{}, err
	}
	s := newSession(c)
	defer s.Close()
	c.SetDeadline(time.Now().Add(handshakeTTL))
	if err := s.Send(Message{Type: "pair", Secret: inv.Secret, Name: name}); err != nil {
		return PC{}, err
	}
	m, err := s.Next()
	if err != nil {
		return PC{}, err
	}
	if m.Type != "paired" {
		return PC{}, &RemoteError{Code: ErrCodeBadMessage, Detail: m.Type}
	}
	return PC{Name: m.Name, Hosts: inv.Hosts, Port: inv.Port, Fingerprint: inv.Fingerprint}, nil
}

// Connect opens a session and says hello: cursor is the newest change
// already received from this PC. A PC of an older protocol asks the phone to
// update it; the phone then speaks that older protocol instead, without what
// came after it, so that the two can be updated at different times.
func Connect(ctx context.Context, pc PC, id Identity, name string, cursor int64) (*Session, error) {
	s, err := connect(ctx, pc, id, name, cursor, Protocol)
	var re *RemoteError
	if errors.As(err, &re) && re.Code == ErrCodeUpdatePC && Protocol > MinProtocol {
		return connect(ctx, pc, id, name, cursor, MinProtocol)
	}
	return s, err
}

func connect(ctx context.Context, pc PC, id Identity, name string, cursor int64, protocol int) (*Session, error) {
	c, via, err := dial(ctx, pc.Hosts, pc.Port, pc.Fingerprint, id)
	if err != nil {
		return nil, err
	}
	s := newSession(c)
	s.Via = via
	c.SetDeadline(time.Now().Add(handshakeTTL))
	if err := s.Send(Message{Type: "hello", Protocol: protocol, Name: name, Cursor: cursor}); err != nil {
		s.Close()
		return nil, err
	}
	m, err := s.Next()
	if err == nil && m.Type != "welcome" {
		err = &RemoteError{Code: ErrCodeBadMessage, Detail: m.Type}
	}
	if err != nil {
		s.Close()
		return nil, err
	}
	c.SetDeadline(time.Time{})
	s.PC, s.Protocol, s.Hosts = m.Name, min(m.Protocol, protocol), m.Hosts
	return s, nil
}

// Local is the phone's own store.
type Local interface {
	Changes(since int64) ([]store.Task, error)
	Merge([]store.Task) (int, error)
}

// Cursors remember, per PC, how far each side has got: Received is the
// newest change taken from the PC, Sent the newest local one sent to it.
type Cursors struct {
	Received int64 `json:"received"`
	Sent     int64 `json:"sent"`
}

// Round is what a sync returns: the new cursors, the PC's state, and where
// the PC is, for the phone to remember: the address that answered first, then
// the ones the PC gave.
type Round struct {
	Cursors Cursors
	State   json.RawMessage
	Hosts   []string
	// The PC answered the look change: Look is its look after it, or nil if
	// it refused the change. A PC of protocol 2 or older is not sent one.
	LookDone bool
	Look     json.RawMessage
}

// Sync runs one round, as a background job does: send what changed here,
// take what changed there, and return the new cursors and the PC's state.
// look, if not nil, is a change of the shared look to send first. On error
// the cursors are the ones given.
func Sync(ctx context.Context, pc PC, id Identity, name string, local Local, cur Cursors, look json.RawMessage) (Round, error) {
	failed := Round{Cursors: cur}
	s, err := Connect(ctx, pc, id, name, cur.Received)
	if err != nil {
		return failed, err
	}
	defer s.Close()
	stop := context.AfterFunc(ctx, func() { s.Close() })
	defer stop()

	out, err := local.Changes(cur.Sent)
	if err != nil {
		return failed, err
	}
	r := Round{Cursors: cur, Hosts: MergeHosts([]string{s.Via}, s.Hosts)}
	sendLook := look != nil && s.Protocol >= 3
	if sendLook {
		if err := s.Send(Message{Type: "look", Look: look}); err != nil {
			return failed, err
		}
	}
	if len(out) > 0 {
		if err := s.Send(Message{Type: "push", Tasks: out}); err != nil {
			return failed, err
		}
	}
	acked, synced := len(out) == 0, false
	for !acked || !synced || sendLook && !r.LookDone {
		m, err := s.Next()
		var re *RemoteError
		if errors.As(err, &re) && m.Type == "error" && sendLook && !r.LookDone {
			// The PC answers in order, the look first: it refused it, and
			// the round goes on.
			r.LookDone = true
			continue
		}
		if err != nil {
			return failed, err
		}
		switch m.Type {
		case "changes":
			if _, err := local.Merge(m.Tasks); err != nil {
				return failed, err
			}
			r.Cursors.Received = m.Cursor
		case "state":
			r.State = m.State
		case "synced":
			synced = true
		case "ack":
			acked = true
			r.Cursors.Sent = out[len(out)-1].Updated
		case "look_ok":
			r.LookDone, r.Look = true, m.Look
		}
	}
	return r, nil
}
