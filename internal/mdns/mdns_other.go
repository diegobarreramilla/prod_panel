//go:build !linux && !windows

package mdns

import (
	"errors"
	"io"
)

func announce(string, int, []string) (io.Closer, error) {
	return nil, errors.New("mdns: not on this system")
}
