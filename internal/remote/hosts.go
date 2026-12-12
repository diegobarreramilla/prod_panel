package remote

import (
	"context"
	"encoding/json"
	"net"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// virtual are interfaces a phone never reaches the PC through.
var virtual = []string{"docker", "br-", "veth", "virbr", "vmnet", "vboxnet", "lxc", "podman", "cni", "flannel"}

// Hosts lists where a phone may find this PC, the likeliest first: addresses
// on the local network, then Tailscale's (its 100.x address comes with the
// interfaces) and its MagicDNS name, which works from anywhere on the tailnet.
func Hosts() []string {
	var lan, tail []string
	ifaces, _ := net.Interfaces()
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 || Virtual(ifc.Name) {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			ip, _, _ := net.ParseCIDR(a.String())
			if ip == nil || ip.To4() == nil || ip.IsLinkLocalUnicast() {
				continue
			}
			if tailscaleIP(ip) {
				tail = append(tail, ip.String())
			} else {
				lan = append(lan, ip.String())
			}
		}
	}
	if name := tailscaleName(); name != "" {
		tail = append(tail, name)
	}
	return append(lan, tail...)
}

// Virtual tells interfaces of containers and virtual machines, which a phone
// never reaches the PC through, from real ones.
func Virtual(name string) bool {
	for _, p := range virtual {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// tailscaleIP: Tailscale hands out addresses in 100.64.0.0/10 (CGNAT).
func tailscaleIP(ip net.IP) bool {
	_, cgnat, _ := net.ParseCIDR("100.64.0.0/10")
	return cgnat.Contains(ip)
}

// tailscaleName asks the Tailscale client, if installed, for this machine's
// MagicDNS name.
func tailscaleName() string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "tailscale", "status", "--self", "--peers=false", "--json").Output()
	if err != nil {
		return ""
	}
	var st struct{ Self struct{ DNSName string } }
	if json.Unmarshal(out, &st) != nil {
		return ""
	}
	return strings.TrimSuffix(st.Self.DNSName, ".")
}

// CachedHosts is Hosts, worked out again at most every ttl: asking Tailscale
// for its name takes a moment, and phones ask at every connection.
func CachedHosts(ttl time.Duration) func() []string {
	var (
		mu   sync.Mutex
		at   time.Time
		last []string
	)
	return func() []string {
		mu.Lock()
		defer mu.Unlock()
		if last == nil || time.Since(at) > ttl {
			last, at = Hosts(), time.Now()
		}
		return append([]string{}, last...)
	}
}
