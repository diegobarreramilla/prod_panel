// Package firewall tells whether the system firewall keeps phones from
// reaching the daemon's port, and opens that port for local networks once the
// person agrees: polkit asks for the password on Linux, UAC on Windows.
//
// Nothing here changes the firewall on its own: Allow runs only when the
// person presses the button in the settings.
package firewall

import (
	"errors"
	"strings"
)

// Local are the networks a phone reaches the PC from: the private ranges of
// home and office networks, and Tailscale's. The port is never opened to the
// whole internet.
var Local = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "100.64.0.0/10"}

// RuleName names the rule ProdPanel adds, where the firewall keeps names.
const RuleName = "ProdPanel (phone)"

// State is what Check found.
type State struct {
	Tool    string `json:"tool"`    // "ufw", "firewalld" or "windows"; "" without a firewall that filters
	Blocked bool   `json:"blocked"` // the port is not open to local networks
	// Unsure: the firewall is on but its rules cannot be read without being
	// root (ufw on some distributions). Blocked is then true.
	Unsure bool `json:"-"`
}

// ErrCancelled: the person closed the password or UAC prompt.
var ErrCancelled = errors.New("firewall: cancelled")

// inRange tells whether port is in a list like "22,80:90" (iptables) or
// "1025-65535" (firewalld).
func inRange(list string, port int) bool {
	for _, p := range strings.FieldsFunc(list, func(r rune) bool { return r == ',' || r == ' ' }) {
		lo, hi, ok := strings.Cut(p, ":")
		if !ok {
			lo, hi, ok = strings.Cut(p, "-")
		}
		if !ok {
			hi = lo
		}
		a, err1 := atoi(lo)
		b, err2 := atoi(hi)
		if err1 == nil && err2 == nil && a <= port && port <= b {
			return true
		}
	}
	return false
}

func atoi(s string) (int, error) {
	n := 0
	if s == "" {
		return 0, errors.New("empty")
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, errors.New("not a number")
		}
		n = n*10 + int(r-'0')
		if n > 65535 {
			return 0, errors.New("too big")
		}
	}
	return n, nil
}
