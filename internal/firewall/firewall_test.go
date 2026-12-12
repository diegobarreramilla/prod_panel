package firewall

import (
	"encoding/base64"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestUFW(t *testing.T) {
	if !ufwEnabled("# comment\nENABLED=yes\nLOGLEVEL=low\n") || ufwEnabled("ENABLED=no\n") || ufwEnabled("") {
		t.Error("ufw.conf")
	}
	if !ufwDefaultAccept(`DEFAULT_INPUT_POLICY="ACCEPT"`) || ufwDefaultAccept(`DEFAULT_INPUT_POLICY="DROP"`) {
		t.Error("/etc/default/ufw")
	}
	// From a real user.rules: KDE Connect and a port, but not ProdPanel's.
	rules := `*filter
:ufw-user-input - [0:0]
### tuple ### allow tcp 1714:1764 0.0.0.0/0 any 0.0.0.0/0 KDE%20Connect - in
-A ufw-user-input -p udp -m multiport --dports 1714:1764 -j ACCEPT -m comment --comment 'dapp_KDE%20Connect'
-A ufw-user-input -p tcp -m multiport --dports 1714:1764 -j ACCEPT -m comment --comment 'dapp_KDE%20Connect'
-A ufw-user-input -p tcp --dport 8787 -j ACCEPT
-A ufw-user-output -p tcp --dport 7381 -j ACCEPT
COMMIT
`
	for _, c := range []struct {
		rules string
		want  bool
	}{
		{rules, false},
		{rules + "-A ufw-user-input -p tcp --dport 7381 -s 192.168.0.0/16 -j ACCEPT -m comment --comment 'ProdPanel (phone)'\n", true},
		{rules + "-A ufw-user-input -p udp --dport 7381 -j ACCEPT\n", false},
		{rules + "-A ufw-user-input -p tcp --dport 7381 -j DROP\n", false},
		{rules + "-A ufw-user-input -p tcp -m multiport --dports 22,7000:8000 -j ACCEPT\n", true},
		{rules + "-A ufw-user-input -s 192.168.86.43 -j ACCEPT\n", true}, // everything from the phone
		{rules + "-A ufw-user-input -p tcp --dport 7381 -j ufw-user-limit-accept\n", true},
	} {
		if got := ufwAllows(c.rules, 7381); got != c.want {
			t.Errorf("ufwAllows = %v, want %v, for:\n%s", got, c.want, c.rules[len(rules):])
		}
	}
}

func TestFirewalld(t *testing.T) {
	zone := func(target, services, ports, rich string) string {
		return "public (active)\n  target: " + target + "\n  icmp-block-inversion: no\n  interfaces: wlan0\n  sources: \n  services: " + services +
			"\n  ports: " + ports + "\n  protocols: \n  forward: yes\n  masquerade: no\n  forward-ports: \n  source-ports: \n  icmp-blocks: \n  rich rules: \n" + rich
	}
	for _, c := range []struct {
		out  string
		want bool
	}{
		{zone("default", "dhcpv6-client mdns ssh", "", ""), false},
		{zone("default", "ssh", "1025-65535/udp", ""), false},
		{zone("default", "ssh", "1025-65535/udp 1025-65535/tcp", ""), true}, // Fedora Workstation
		{zone("default", "ssh", "7381/tcp", ""), true},
		{zone("ACCEPT", "", "", ""), true}, // trusted
		{zone("default", "ssh prodpanel", "", ""), true},
		{zone("default", "ssh", "", "\trule family=\"ipv4\" source address=\"192.168.0.0/16\" port port=\"7381\" protocol=\"tcp\" accept\n"), true},
		{zone("default", "ssh", "", "\trule family=\"ipv4\" source address=\"192.168.0.0/16\" port port=\"7381\" protocol=\"tcp\" reject\n"), false},
	} {
		if got := firewalldAllows(c.out, 7381); got != c.want {
			t.Errorf("firewalldAllows = %v, want %v, for:\n%s", got, c.want, c.out)
		}
	}
}

func TestScripts(t *testing.T) {
	s := ufwScript(7381)
	if strings.Count(s, "ufw allow proto tcp from ") != len(Local) || !strings.Contains(s, "from 192.168.0.0/16 to any port 7381 comment 'ProdPanel (phone)'") {
		t.Errorf("ufw script:\n%s", s)
	}
	if strings.Contains(s, "0.0.0.0/0") || strings.Contains(s, "from any") {
		t.Errorf("ufw script opens to everyone:\n%s", s)
	}
	s = firewalldScript([]string{"home"}, 7381)
	if strings.Count(s, "--permanent") != len(Local) || strings.Count(s, "--add-rich-rule") != 2*len(Local) ||
		!strings.Contains(s, `--zone='home' --add-rich-rule='rule family="ipv4" source address="10.0.0.0/8" port port="7381" protocol="tcp" accept'`) {
		t.Errorf("firewalld script:\n%s", s)
	}
	for _, z := range []string{"public", "FedoraWorkstation", "my-zone_1"} {
		if !validZone(z) {
			t.Errorf("validZone(%q) = false", z)
		}
	}
	for _, z := range []string{"", "a b", "x;rm", "it's", strings.Repeat("a", 65)} {
		if validZone(z) {
			t.Errorf("validZone(%q) = true", z)
		}
	}
}

func TestInRange(t *testing.T) {
	for _, c := range []struct {
		list string
		want bool
	}{{"7381", true}, {"7380", false}, {"22,7381", true}, {"7000:8000", true}, {"1025-65535", true}, {"1-80", false}, {"x:y", false}, {"", false}} {
		if got := inRange(c.list, 7381); got != c.want {
			t.Errorf("inRange(%q) = %v", c.list, got)
		}
	}
}

func TestWindows(t *testing.T) {
	for _, c := range []struct {
		out  string
		want State
	}{
		{"0 0 0\r\n", State{}},                               // firewall off
		{"3 0 0\r\n", State{Tool: "windows", Blocked: true}}, // no rule: Windows will ask
		{"3 1 0\r\n", State{Tool: "windows"}},
		{"3 1 2\r\n", State{Tool: "windows", Blocked: true}}, // the prompt was closed
	} {
		got, err := parseWinCheck(c.out)
		if err != nil || got != c.want {
			t.Errorf("parseWinCheck(%q) = %+v, %v", c.out, got, err)
		}
	}
	if _, err := parseWinCheck("Get-NetFirewallProfile : error"); err == nil {
		t.Error("parseWinCheck took an error message")
	}

	exe := `C:\Users\O'Brien\AppData\Local\Programs\ProdPanel\prodpanel.exe`
	s := winAllowScript(exe, 7381)
	for _, want := range []string{`'C:\Users\O''Brien\AppData`, "-LocalPort 7381", "'LocalSubnet','10.0.0.0/8'", "-Profile Any", "Remove-NetFirewallRule", "-DisplayName 'ProdPanel (phone)'"} {
		if !strings.Contains(s, want) {
			t.Errorf("allow script lacks %q:\n%s", want, s)
		}
	}
	if c := winCheckScript(exe); !strings.Contains(c, `'C:\Users\O''Brien`) || !strings.Contains(c, "Get-NetConnectionProfile") {
		t.Errorf("check script:\n%s", c)
	}

	// -EncodedCommand is base64 of UTF-16LE, accents included.
	b, _ := base64.StdEncoding.DecodeString(psEncode("teléfono"))
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
	}
	if string(utf16.Decode(u)) != "teléfono" {
		t.Errorf("psEncode decodes to %q", string(utf16.Decode(u)))
	}
	if e := winElevateScript("exit 0"); !strings.Contains(e, "-Verb RunAs") || !strings.Contains(e, "exit 1223") {
		t.Errorf("elevate script:\n%s", e)
	}
}
