package remote

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/diegobarreramilla/prod_panel/internal/store"
)

// Protocol is the version of these messages. Each side sends its own; one
// that sees a newer version than it speaks asks the person to update.
const Protocol = 1

// MaxLine bounds a message, so that a peer cannot exhaust memory.
const MaxLine = 8 << 20

// Message is one line of JSON, either way. Type says which fields apply:
//
//	phone → PC: pair {secret, name}, hello {protocol, name, cursor}, push {tasks}
//	PC → phone: paired {name}, welcome {protocol, name}, changes {tasks, cursor},
//	            synced {cursor}, ack, state {state}, error {code, detail}
type Message struct {
	Type     string          `json:"type"`
	Protocol int             `json:"protocol,omitempty"`
	Name     string          `json:"name,omitempty"`
	Secret   string          `json:"secret,omitempty"`
	Cursor   int64           `json:"cursor,omitempty"`
	Tasks    []store.Task    `json:"tasks,omitempty"`
	State    json.RawMessage `json:"state,omitempty"`
	Code     string          `json:"code,omitempty"`
	Detail   string          `json:"detail,omitempty"`
}

// Error codes.
const (
	ErrCodeUnpaired    = "unpaired"     // this phone is not, or no longer, paired
	ErrCodeBadSecret   = "bad_secret"   // wrong or expired pairing code
	ErrCodeUpdatePC    = "update_pc"    // the phone speaks a newer protocol
	ErrCodeUpdatePhone = "update_phone" // the PC speaks a newer protocol
	ErrCodeBadMessage  = "bad_message"
)

// RemoteError is an error message from the other side.
type RemoteError struct{ Code, Detail string }

func (e *RemoteError) Error() string { return "remote: " + e.Code + " " + e.Detail }

// Invite is what the QR code carries: where the PC is, how to recognize it
// and a code that lets one phone pair once.
type Invite struct {
	Hosts       []string // LAN addresses and, if any, the Tailscale name
	Port        int
	Fingerprint string // of the PC's certificate
	Secret      string
}

const scheme = "prodpanel"

// URI writes the invite as prodpanel://pair?v=1&h=…&p=…&fp=…&s=….
func (i Invite) URI() string {
	q := url.Values{"v": {strconv.Itoa(Protocol)}, "h": {strings.Join(i.Hosts, ",")},
		"p": {strconv.Itoa(i.Port)}, "fp": {i.Fingerprint}, "s": {i.Secret}}
	return scheme + "://pair?" + q.Encode()
}

func ParseInvite(uri string) (Invite, error) {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != scheme || u.Host != "pair" {
		return Invite{}, errors.New("remote: not a ProdPanel pairing code")
	}
	q := u.Query()
	if v, _ := strconv.Atoi(q.Get("v")); v > Protocol {
		return Invite{}, &RemoteError{Code: ErrCodeUpdatePhone}
	}
	port, err := strconv.Atoi(q.Get("p"))
	i := Invite{Hosts: strings.Split(q.Get("h"), ","), Port: port, Fingerprint: q.Get("fp"), Secret: q.Get("s")}
	if err != nil || port <= 0 || port > 65535 || i.Hosts[0] == "" || i.Fingerprint == "" || i.Secret == "" {
		return Invite{}, fmt.Errorf("remote: incomplete pairing code")
	}
	return i, nil
}
