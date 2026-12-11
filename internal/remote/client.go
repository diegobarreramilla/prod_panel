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

// dial tries each host in order and accepts only the PC's certificate.
func dial(ctx context.Context, hosts []string, port int, fingerprint string, id Identity) (*tls.Conn, error) {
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
			return c.(*tls.Conn), nil
		}
		errs = append(errs, err)
		if ctx.Err() != nil {
			break
		}
	}
	return nil, errors.Join(errs...)
}

// Session is a connection to the PC.
type Session struct {
	conn *tls.Conn
	in   *bufio.Scanner
	PC   string // its name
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
	c, err := dial(ctx, inv.Hosts, inv.Port, inv.Fingerprint, id)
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
// already received from this PC.
func Connect(ctx context.Context, pc PC, id Identity, name string, cursor int64) (*Session, error) {
	c, err := dial(ctx, pc.Hosts, pc.Port, pc.Fingerprint, id)
	if err != nil {
		return nil, err
	}
	s := newSession(c)
	c.SetDeadline(time.Now().Add(handshakeTTL))
	if err := s.Send(Message{Type: "hello", Protocol: Protocol, Name: name, Cursor: cursor}); err != nil {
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
	s.PC = m.Name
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

// Sync runs one round, as a background job does: send what changed here,
// take what changed there, and return the new cursors and the PC's state.
func Sync(ctx context.Context, pc PC, id Identity, name string, local Local, cur Cursors) (Cursors, json.RawMessage, error) {
	s, err := Connect(ctx, pc, id, name, cur.Received)
	if err != nil {
		return cur, nil, err
	}
	defer s.Close()
	stop := context.AfterFunc(ctx, func() { s.Close() })
	defer stop()

	out, err := local.Changes(cur.Sent)
	if err != nil {
		return cur, nil, err
	}
	next := cur
	if len(out) > 0 {
		if err := s.Send(Message{Type: "push", Tasks: out}); err != nil {
			return cur, nil, err
		}
	}
	var state json.RawMessage
	acked, synced := len(out) == 0, false
	for !acked || !synced {
		m, err := s.Next()
		if err != nil {
			return cur, nil, err
		}
		switch m.Type {
		case "changes":
			if _, err := local.Merge(m.Tasks); err != nil {
				return cur, nil, err
			}
			next.Received = m.Cursor
		case "state":
			state = m.State
		case "synced":
			synced = true
		case "ack":
			acked = true
			next.Sent = out[len(out)-1].Updated
		}
	}
	return next, state, nil
}
