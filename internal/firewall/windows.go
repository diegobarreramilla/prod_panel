package firewall

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
)

// Windows Defender Firewall, through PowerShell's NetSecurity module: it
// reads rules without being administrator, and is there since Windows 8.
// The scripts are built here, on any system, so the tests see them.

// psQuote quotes s for PowerShell.
func psQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// psEncode is the form -EncodedCommand takes: no quoting to get wrong.
func psEncode(script string) string {
	u := utf16.Encode([]rune(script))
	b := make([]byte, 2*len(u))
	for i, c := range u {
		binary.LittleEndian.PutUint16(b[2*i:], c)
	}
	return base64.StdEncoding.EncodeToString(b)
}

// winCheckScript prints "<profiles that filter> <allow rules> <block rules>"
// for inbound rules on the daemon's program, counting only allow rules that
// apply on the networks the PC is on now.
//
// When a program first listens, Windows asks whether to let it in; closing
// that prompt leaves rules that block it, and a block rule wins over any
// allow rule. Hence counting both.
func winCheckScript(exe string) string {
	return `$ErrorActionPreference = 'Stop'
$exe = ` + psQuote(exe) + `
$on = @(Get-NetFirewallProfile -PolicyStore ActiveStore | Where-Object { $_.Enabled -eq 'True' -and $_.DefaultInboundAction -ne 'Allow' }).Count
$r = @(Get-NetFirewallApplicationFilter -Program $exe -PolicyStore ActiveStore -ErrorAction SilentlyContinue | Get-NetFirewallRule -ErrorAction SilentlyContinue | Where-Object { $_.Direction -eq 'Inbound' -and $_.Enabled -eq 'True' })
# An allow rule counts if it covers the profile of every network the PC is on:
# the prompt's own rule is only for private networks.
$need = @(Get-NetConnectionProfile -ErrorAction SilentlyContinue | ForEach-Object { $_.NetworkCategory.ToString() -replace 'Authenticated', '' })
function Covers($rule) {
  $p = $rule.Profile.ToString()
  if ($p -eq 'Any') { return $true }
  foreach ($c in $need) { if ($p -notmatch $c) { return $false } }
  return $true
}
$allow = @($r | Where-Object { $_.Action -eq 'Allow' -and (Covers $_) }).Count
$block = @($r | Where-Object { $_.Action -eq 'Block' }).Count
"$on $allow $block"
`
}

// parseWinCheck reads winCheckScript's output.
func parseWinCheck(out string) (State, error) {
	f := strings.Fields(out)
	if len(f) != 3 {
		return State{}, fmt.Errorf("firewall: unexpected answer %q", out)
	}
	var n [3]int
	for i := range f {
		v, err := strconv.Atoi(f[i])
		if err != nil {
			return State{}, fmt.Errorf("firewall: unexpected answer %q", out)
		}
		n[i] = v
	}
	if n[0] == 0 {
		return State{}, nil
	}
	return State{Tool: "windows", Blocked: n[2] > 0 || n[1] == 0}, nil
}

// winAllowScript runs as administrator: it drops every inbound rule on the
// program, those the prompt left included, and adds one that lets local
// networks reach the port, on every network profile (home Wi-Fi is often
// marked public).
func winAllowScript(exe string, port int) string {
	nets := []string{psQuote("LocalSubnet")}
	for _, n := range Local {
		nets = append(nets, psQuote(n))
	}
	return `$ErrorActionPreference = 'Stop'
try {
  $exe = ` + psQuote(exe) + `
  Get-NetFirewallApplicationFilter -Program $exe -ErrorAction SilentlyContinue | Get-NetFirewallRule -ErrorAction SilentlyContinue | Where-Object { $_.Direction -eq 'Inbound' } | Remove-NetFirewallRule
  New-NetFirewallRule -DisplayName ` + psQuote(RuleName) + ` -Direction Inbound -Action Allow -Program $exe -Protocol TCP -LocalPort ` + strconv.Itoa(port) + ` -RemoteAddress @(` + strings.Join(nets, ",") + `) -Profile Any | Out-Null
  exit 0
} catch { exit 2 }
`
}

// winCancelled is the exit code winElevateScript gives when the UAC prompt
// is dismissed (ERROR_CANCELLED).
const winCancelled = 1223

// winElevateScript runs, without privileges, script as administrator: UAC
// asks first.
func winElevateScript(script string) string {
	return `try {
  $p = Start-Process -FilePath powershell.exe -Verb RunAs -Wait -PassThru -WindowStyle Hidden -ArgumentList '-NoProfile','-NonInteractive','-EncodedCommand',` + psQuote(psEncode(script)) + `
  exit $p.ExitCode
} catch { exit ` + strconv.Itoa(winCancelled) + ` }
`
}
