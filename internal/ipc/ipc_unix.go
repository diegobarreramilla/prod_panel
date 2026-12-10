//go:build !windows

package ipc

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
)

// SocketPath must match socketPath() in the UI.
func SocketPath() string {
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return filepath.Join(d, "prodpanel.sock")
	}
	return filepath.Join(os.TempDir(), fmt.Sprintf("prodpanel-%d.sock", os.Getuid()))
}

func listen(path string) (net.Listener, error) {
	if c, err := dial(path, time.Second); err == nil {
		c.Close()
		return nil, ErrRunning
	}
	os.Remove(path) // left over from a crash
	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		ln.Close()
		return nil, err
	}
	return ln, nil
}

func dial(path string, timeout time.Duration) (net.Conn, error) {
	return net.DialTimeout("unix", path, timeout)
}
