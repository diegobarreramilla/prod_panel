package firewall

import (
	"strconv"
	"strings"
)

// The parsers here read what the firewalls print or keep; they build on any
// system so the tests run everywhere.

// ufwEnabled reads /etc/ufw/ufw.conf.
func ufwEnabled(conf string) bool {
	for _, l := range strings.Split(conf, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(l), "=")
		if ok && k == "ENABLED" {
			return strings.Trim(v, `"' `) == "yes"
		}
	}
	return false
}

// ufwDefaultAccept reads /etc/default/ufw: some people let everything in.
func ufwDefaultAccept(defaults string) bool {
	for _, l := range strings.Split(defaults, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(l), "=")
		if ok && k == "DEFAULT_INPUT_POLICY" {
			return strings.Trim(v, `"' `) == "ACCEPT"
		}
	}
	return false
}

// ufwAllows reads /etc/ufw/user.rules and tells whether a rule lets TCP to
// port in, from anywhere or from some network.
func ufwAllows(rules string, port int) bool {
	for _, l := range strings.Split(rules, "\n") {
		f := strings.Fields(l)
		if len(f) < 2 || f[0] != "-A" || f[1] != "ufw-user-input" {
			continue
		}
		var proto, ports, target string
		for i := 2; i+1 < len(f); i++ {
			switch f[i] {
			case "-p":
				proto = f[i+1]
			case "--dport", "--dports":
				ports = f[i+1]
			case "-j":
				target = f[i+1]
			}
		}
		if target != "ACCEPT" && target != "ufw-user-limit-accept" {
			continue
		}
		if proto != "" && proto != "tcp" && proto != "all" {
			continue
		}
		if ports == "" || inRange(ports, port) {
			return true
		}
	}
	return false
}

// firewalldAllows reads `firewall-cmd --zone=Z --list-all` and tells
// whether the zone lets TCP to port in.
func firewalldAllows(listAll string, port int) bool {
	p := strconv.Itoa(port)
	for _, l := range strings.Split(listAll, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(l), ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch k {
		case "target":
			if v == "ACCEPT" {
				return true
			}
		case "services":
			for _, s := range strings.Fields(v) {
				if s == "prodpanel" {
					return true
				}
			}
		case "ports":
			for _, pp := range strings.Fields(v) {
				r, proto, _ := strings.Cut(pp, "/")
				if proto == "tcp" && inRange(r, port) {
					return true
				}
			}
		}
	}
	// Rich rules: one per line, after "rich rules:".
	for _, l := range strings.Split(listAll, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "rule ") && strings.HasSuffix(l, " accept") &&
			strings.Contains(l, `port port="`+p+`"`) && strings.Contains(l, `protocol="tcp"`) {
			return true
		}
	}
	return false
}

// shellQuote quotes s for /bin/sh.
func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// ufwScript is what Allow runs as root for ufw.
func ufwScript(port int) string {
	var b strings.Builder
	b.WriteString("set -e\n")
	for _, n := range Local {
		b.WriteString("ufw allow proto tcp from " + n + " to any port " + strconv.Itoa(port) + " comment " + shellQuote(RuleName) + "\n")
	}
	return b.String()
}

// firewalldScript is what Allow runs as root for firewalld: the same rules
// now and after a restart, in each zone the phone may come in through.
func firewalldScript(zones []string, port int) string {
	var b strings.Builder
	b.WriteString("set -e\n")
	for _, z := range zones {
		for _, n := range Local {
			rule := `rule family="ipv4" source address="` + n + `" port port="` + strconv.Itoa(port) + `" protocol="tcp" accept`
			for _, perm := range []string{"", " --permanent"} {
				b.WriteString("firewall-cmd -q" + perm + " --zone=" + shellQuote(z) + " --add-rich-rule=" + shellQuote(rule) + "\n")
			}
		}
	}
	return b.String()
}

// validZone: zone names come from firewall-cmd, but end up in a root shell.
func validZone(z string) bool {
	if z == "" || len(z) > 64 {
		return false
	}
	for _, r := range z {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}
