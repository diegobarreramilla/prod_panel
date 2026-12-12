//go:build !windows

package i18n

import (
	"os"
	"strings"
)

// systemLanguages reads the locale variables, most specific first.
func systemLanguages() []string {
	var out []string
	for _, v := range []string{"LANGUAGE", "LC_ALL", "LC_MESSAGES", "LANG"} {
		for _, l := range strings.Split(os.Getenv(v), ":") {
			if l, _, _ = strings.Cut(l, "."); l != "" && l != "C" && l != "POSIX" {
				out = append(out, l)
			}
		}
	}
	return out
}
