package firewall

import (
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/remote"
)

// Check looks at ufw, then firewalld. It needs no privileges: ufw's files are
// readable on most distributions, and firewalld answers queries to anyone.
func Check(port int) (State, error) {
	if conf, err := os.ReadFile("/etc/ufw/ufw.conf"); err == nil && ufwEnabled(string(conf)) {
		if d, err := os.ReadFile("/etc/default/ufw"); err == nil && ufwDefaultAccept(string(d)) {
			return State{}, nil
		}
		rules, err := os.ReadFile("/etc/ufw/user.rules")
		if err != nil {
			return State{Tool: "ufw", Blocked: true, Unsure: true}, nil
		}
		return State{Tool: "ufw", Blocked: !ufwAllows(string(rules), port)}, nil
	}
	if !firewalldRunning() {
		return State{}, nil
	}
	zones, err := firewalldZones()
	if err != nil {
		return State{}, err
	}
	for _, z := range zones {
		out, err := firewallCmd("--zone="+z, "--list-all")
		if err != nil {
			return State{}, err
		}
		if !firewalldAllows(out, port) {
			return State{Tool: "firewalld", Blocked: true}, nil
		}
	}
	return State{Tool: "firewalld"}, nil
}

// Allow opens port to Local networks, as root through pkexec: the desktop's
// polkit agent asks for the password.
func Allow(ctx context.Context, port int) error {
	st, err := Check(port)
	if err != nil {
		return err
	}
	var script string
	switch st.Tool {
	case "ufw":
		script = ufwScript(port)
	case "firewalld":
		zones, err := firewalldZones()
		if err != nil {
			return err
		}
		script = firewalldScript(zones, port)
	default:
		return nil
	}
	err = exec.CommandContext(ctx, "pkexec", "/bin/sh", "-c", script).Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.ExitCode() == 126 { // the dialog was closed
		return ErrCancelled
	}
	return err
}

// Command is what to run by hand if Allow fails, e.g. without a polkit agent.
func Command(st State, port int) string {
	p := strconv.Itoa(port)
	var l []string
	switch st.Tool {
	case "ufw":
		for _, n := range localNets() {
			l = append(l, "sudo ufw allow proto tcp from "+n+" to any port "+p)
		}
	case "firewalld":
		l = append(l, "sudo firewall-cmd --permanent --add-port="+p+"/tcp", "sudo firewall-cmd --reload")
	}
	return strings.Join(l, "\n")
}

func firewallCmd(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "firewall-cmd", args...).Output()
	return string(out), err
}

func firewalldRunning() bool {
	out, err := firewallCmd("--state")
	return err == nil && strings.TrimSpace(out) == "running"
}

// firewalldZones are the zones of the interfaces on a local network, where a
// phone comes in; an interface without one is in the default zone.
func firewalldZones() ([]string, error) {
	var zones []string
	add := func(z string) error {
		z = strings.TrimSpace(z)
		if !validZone(z) {
			return errors.New("firewall: unexpected zone " + strconv.Quote(z))
		}
		for _, have := range zones {
			if have == z {
				return nil
			}
		}
		zones = append(zones, z)
		return nil
	}
	def := ""
	for _, ifc := range lanInterfaces() {
		z, err := firewallCmd("--get-zone-of-interface=" + ifc)
		if err != nil || strings.TrimSpace(z) == "" { // "no zone"
			if def == "" {
				if def, err = firewallCmd("--get-default-zone"); err != nil {
					return nil, err
				}
			}
			z = def
		}
		if err := add(z); err != nil {
			return nil, err
		}
	}
	if len(zones) == 0 {
		z, err := firewallCmd("--get-default-zone")
		if err != nil {
			return nil, err
		}
		if err := add(z); err != nil {
			return nil, err
		}
	}
	return zones, nil
}

// lanInterfaces have an address in a Local network and are not a
// container's or a virtual machine's.
func lanInterfaces() []string {
	var l []string
	for _, ifc := range interfaces() {
		if len(ifc.nets) > 0 {
			l = append(l, ifc.name)
		}
	}
	return l
}

// localNets are the Local networks this PC is on; all of them if none.
func localNets() []string {
	var l []string
	for _, ifc := range interfaces() {
		for _, n := range ifc.nets {
			if !contains(l, n) {
				l = append(l, n)
			}
		}
	}
	if len(l) == 0 {
		return Local
	}
	return l
}

type iface struct {
	name string
	nets []string // the Local networks its addresses are in
}

func interfaces() []iface {
	var l []iface
	all, _ := net.Interfaces()
	for _, ifc := range all {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 || remote.Virtual(ifc.Name) {
			continue
		}
		it := iface{name: ifc.Name}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			ip, _, _ := net.ParseCIDR(a.String())
			for _, n := range Local {
				_, cidr, _ := net.ParseCIDR(n)
				if ip != nil && cidr.Contains(ip) && !contains(it.nets, n) {
					it.nets = append(it.nets, n)
				}
			}
		}
		l = append(l, it)
	}
	return l
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}
