// Package mdns announces the daemon on the local network (DNS-SD over
// multicast DNS, as printers and Chromecasts do), so that a phone that lost
// the PC's address finds it again: _prodpanel._tcp, with the start of the
// PC's certificate fingerprint in its TXT record.
//
// It finds nothing and trusts nothing: an announced address is only a place
// to try, and the phone accepts the PC by its pinned certificate.
package mdns

import "io"

// Service is what phones look for.
const Service = "_prodpanel._tcp"

// FingerprintLen is how much of the fingerprint the TXT record carries:
// enough to tell PCs apart, not to trust one.
const FingerprintLen = 16

// Announce publishes this PC as name on port until the result is closed.
// fingerprint is the PC's certificate fingerprint.
func Announce(name string, port int, fingerprint string) (io.Closer, error) {
	fp := fingerprint
	if len(fp) > FingerprintLen {
		fp = fp[:FingerprintLen]
	}
	return announce(name, port, []string{"v=1", "fp=" + fp})
}
