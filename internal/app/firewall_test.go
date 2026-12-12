package app

import (
	"errors"
	"testing"

	"github.com/diegobarreramilla/prod_panel/internal/config"
	"github.com/diegobarreramilla/prod_panel/internal/firewall"
)

func TestFirewallEvents(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	d := &daemon{cfg: config.Default(), fw: newFwState()}
	port := d.cfg.Phone.Port
	blocked := firewall.State{Tool: "ufw", Blocked: true}

	d.fw.checking = true
	d.firewallEvent(fwEvent{st: blocked})
	if f := d.phoneFirewall(); !f.Blocked || f.Tool != "ufw" || f.Busy || f.Error != "" {
		t.Fatalf("after a check: %+v", f)
	}

	// The prompt is closed: say so, and look again.
	d.fw.busy = true
	d.firewallEvent(fwEvent{allow: true, err: firewall.ErrCancelled})
	if f := d.phoneFirewall(); f.Error != "cancelled" || f.Busy || !d.fw.checking {
		t.Fatalf("after cancelling: %+v, checking %v", f, d.fw.checking)
	}
	<-d.fw.done // the real check this machine ran
	d.firewallEvent(fwEvent{st: blocked})

	// It fails: show what to type.
	d.fw.busy = true
	d.firewallEvent(fwEvent{allow: true, err: errors.New("exit status 127")})
	<-d.fw.done
	d.firewallEvent(fwEvent{st: blocked})
	if f := d.phoneFirewall(); f.Error != "failed" || runtimeHasCommand() && f.Command == "" {
		t.Fatalf("after failing: %+v", f)
	}

	// It works, but ufw's rules cannot be read: remember it was opened.
	d.fw.busy = true
	d.firewallEvent(fwEvent{allow: true})
	<-d.fw.done
	if !d.allowedBefore(port) || d.allowedBefore(port+1) {
		t.Fatal("not remembered")
	}
	d.firewallEvent(fwEvent{st: firewall.State{Tool: "ufw", Blocked: true, Unsure: true}})
	if f := d.phoneFirewall(); f.Blocked || f.Error != "" {
		t.Fatalf("after opening: %+v", f)
	}

	// A check that fails asks for nothing.
	d.fw.checking = true
	d.firewallEvent(fwEvent{err: errors.New("powershell: not found")})
	if d.phoneFirewall().Blocked {
		t.Fatal("blocked without an answer")
	}

	// A check asked while one runs runs after it.
	d.checkFirewall()
	d.checkFirewall()
	if !d.fw.again {
		t.Fatal("second check lost")
	}
	d.firewallEvent(<-d.fw.done)
	if d.fw.again || !d.fw.checking {
		t.Fatal("second check not started")
	}
	<-d.fw.done
}

// firewall.Command has text only on Linux.
func runtimeHasCommand() bool { return firewall.Command(firewall.State{Tool: "ufw"}, 1) != "" }
