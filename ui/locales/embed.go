// Package locales holds the texts of every language, for the interface (as Qt
// resources) and the daemon (embedded here), and the check that they are
// complete.
package locales

import "embed"

//go:embed *.json
var Files embed.FS
