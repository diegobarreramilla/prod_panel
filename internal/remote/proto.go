package remote

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/diegobarreramilla/prod_panel/internal/store"
)

// Protocol is the version of these messages. Each side sends its own; one
// that sees a newer version than it speaks asks the person to update. The PC
// still serves phones down to MinProtocol.
//
//	1: the first.
//	2: welcome carries the PC's current addresses (hosts).
//	3: the phone sends its changes of the shared look (look, look_ok).
const (
	Protocol    = 3
	MinProtocol = 1
)

// inviteVersion is the QR code's format, which has not changed since 1: a
// phone that speaks an older protocol can still read it.
const inviteVersion = 1

// maxHosts bounds the addresses a phone keeps for a PC.
const maxHosts = 8

// MaxLine bounds a message, so that a peer cannot exhaust memory.
const MaxLine = 8 << 20

// Message is one line of JSON, either way. Type says which fields apply:
//
//	phone → PC: pair {secret, name}, hello {protocol, name, cursor}, push {tasks},
//	            look {look: change}
//	PC → phone: paired {name}, welcome {protocol, name, hosts}, changes {tasks, cursor},
//	            synced {cursor}, ack, state {state}, look_ok {look}, error {code, detail}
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
	Hosts    []string        `json:"hosts,omitempty"` // in welcome: where the PC is now
	// In look, the phone's change; in look_ok, the PC's look after it. Their
	// format is the daemon's and the phone core's, not this package's.
	Look json.RawMessage `json:"look,omitempty"`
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
	q := url.Values{"v": {strconv.Itoa(inviteVersion)}, "h": {strings.Join(i.Hosts, ",")},
		"p": {strconv.Itoa(i.Port)}, "fp": {i.Fingerprint}, "s": {i.Secret}}
	return scheme + "://pair?" + q.Encode()
}

func ParseInvite(uri string) (Invite, error) {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != scheme || u.Host != "pair" {
		return Invite{}, errors.New("remote: not a ProdPanel pairing code")
	}
	q := u.Query()
	if v, _ := strconv.Atoi(q.Get("v")); v > inviteVersion {
		return Invite{}, &RemoteError{Code: ErrCodeUpdatePhone}
	}
	port, err := strconv.Atoi(q.Get("p"))
	i := Invite{Hosts: strings.Split(q.Get("h"), ","), Port: port, Fingerprint: q.Get("fp"), Secret: q.Get("s")}
	if err != nil || port <= 0 || port > 65535 || i.Hosts[0] == "" || i.Fingerprint == "" || i.Secret == "" {
		return Invite{}, fmt.Errorf("remote: incomplete pairing code")
	}
	return i, nil
}

// MergeHosts puts fresh addresses first and keeps older ones after them, in
// case the fresh ones are not reachable from where the phone is; without
// repeats and at most maxHosts. An address is only a place to try: the PC's
// pinned certificate is what makes a connection trusted.
func MergeHosts(fresh, old []string) []string {
	out := []string{}
	for _, h := range append(append([]string{}, fresh...), old...) {
		h = strings.TrimSpace(h)
		if h == "" || len(h) > 253 || strings.ContainsAny(h, " /?#@") || slices.Contains(out, h) {
			continue
		}
		if out = append(out, h); len(out) == maxHosts {
			break
		}
	}
	return out
}
