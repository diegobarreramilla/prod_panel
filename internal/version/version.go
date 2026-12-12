// Package version is ProdPanel's version, set when a release is built:
//
//	go build -ldflags "-X github.com/diegobarreramilla/prod_panel/internal/version.Version=1.2.3"
//
// A build without it, from a checkout, says "dev".
package version

import (
	"strconv"
	"strings"
)

var Version = "dev"

// Released tells whether this is a released build, not one from a checkout.
func Released() bool { _, ok := parse(Version); return ok }

// Newer tells whether a is later than b. Both are "x.y.z", with or without a
// leading "v"; anything else is never newer, nor older.
func Newer(a, b string) bool {
	x, ok1 := parse(a)
	y, ok2 := parse(b)
	if !ok1 || !ok2 {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

func parse(v string) ([3]int, bool) {
	var out [3]int
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}
