package app

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/config"
	"github.com/diegobarreramilla/prod_panel/internal/firewall"
)

// PhoneFirewall says whether the system firewall lets phones in, and how
// opening it went.
type PhoneFirewall struct {
	Tool    string `json:"tool"`    // "ufw", "firewalld", "windows"
	Blocked bool   `json:"blocked"` // phones cannot reach the port
	Busy    bool   `json:"busy"`    // the password or UAC prompt is open
	Error   string `json:"error"`   // of the last try: "cancelled" or "failed"
	Command string `json:"command"` // to type by hand after "failed"
}

// fwState is the daemon loop's view of the firewall.
type fwState struct {
	st       firewall.State
	checking bool // a Check is running
	again    bool // check again when it ends
	busy     bool // an Allow is running
	err      string
	done     chan fwEvent
}

// fwEvent is a Check or an Allow that ended.
type fwEvent struct {
	allow bool
	st    firewall.State
	err   error
}

// allowTimeout leaves time to type the password.
const allowTimeout = 5 * time.Minute

func newFwState() fwState { return fwState{done: make(chan fwEvent, 4)} } // never more than a check and an allow

// checkFirewall looks again, off the loop: on Windows it takes a second.
func (d *daemon) checkFirewall() {
	if d.fw.checking {
		d.fw.again = true
		return
	}
	d.fw.checking = true
	port := d.cfg.Phone.Port
	go func() {
		st, err := firewall.Check(port)
		d.fw.done <- fwEvent{st: st, err: err}
	}()
}

// allowFirewall asks the system to open the port, once the person pressed
// the button.
func (d *daemon) allowFirewall() {
	if d.fw.busy {
		return
	}
	d.fw.busy, d.fw.err = true, ""
	port := d.cfg.Phone.Port
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), allowTimeout)
		defer cancel()
		d.fw.done <- fwEvent{allow: true, err: firewall.Allow(ctx, port)}
	}()
}

func (d *daemon) firewallEvent(e fwEvent) {
	if e.allow {
		d.fw.busy = false
		switch {
		case e.err == nil:
			d.fw.err = ""
			d.markAllowed(d.cfg.Phone.Port)
		case errors.Is(e.err, firewall.ErrCancelled):
			d.fw.err = "cancelled"
		default:
			d.fw.err = "failed"
			log.Printf("firewall: %v", e.err)
		}
		d.checkFirewall()
		return
	}
	d.fw.checking = false
	if e.err != nil {
		// Without an answer, say nothing rather than ask for a password
		// that may not be needed.
		log.Printf("firewall: %v", e.err)
		d.fw.st = firewall.State{}
	} else {
		d.fw.st = e.st
		if e.st.Unsure && d.allowedBefore(d.cfg.Phone.Port) {
			d.fw.st.Blocked = false
		}
	}
	if !d.fw.st.Blocked && d.fw.err == "cancelled" {
		d.fw.err = "" // opened some other way
	}
	if d.fw.again {
		d.fw.again = false
		d.checkFirewall()
	}
}

// The firewall's rules cannot always be read without being root, so after
// opening it ProdPanel remembers having done so.
func allowedPath() string { return filepath.Join(config.DataDir(), "remote", "firewall-allowed") }

func (d *daemon) markAllowed(port int) {
	os.MkdirAll(filepath.Dir(allowedPath()), 0o700)
	if err := os.WriteFile(allowedPath(), []byte(strconv.Itoa(port)+"\n"), 0o600); err != nil {
		log.Printf("firewall: %v", err)
	}
}

func (d *daemon) allowedBefore(port int) bool {
	b, err := os.ReadFile(allowedPath())
	return err == nil && strings.TrimSpace(string(b)) == strconv.Itoa(port)
}

// phoneFirewall is the snapshot's part, while the port is open or opening.
func (d *daemon) phoneFirewall() *PhoneFirewall {
	f := &PhoneFirewall{Tool: d.fw.st.Tool, Blocked: d.fw.st.Blocked, Busy: d.fw.busy, Error: d.fw.err}
	if f.Error == "failed" {
		f.Command = firewall.Command(d.fw.st, d.cfg.Phone.Port)
	}
	return f
}
