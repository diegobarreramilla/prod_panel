// Package ipc publishes snapshots on a Unix socket, one JSON document per line.
package ipc

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

func SocketPath() string {
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return filepath.Join(d, "prodpanel.sock")
	}
	return filepath.Join(os.TempDir(), fmt.Sprintf("prodpanel-%d.sock", os.Getuid()))
}

var ErrRunning = errors.New("prodpanel ya se está ejecutando")

type Server struct {
	ln    net.Listener
	onCmd func(string)
	mu    sync.Mutex
	last  []byte
	conns map[net.Conn]chan []byte
}

func Listen(path string, onCmd func(string)) (*Server, error) {
	if c, err := net.Dial("unix", path); err == nil {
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
	s := &Server{ln: ln, onCmd: onCmd, conns: map[net.Conn]chan []byte{}}
	go s.accept()
	return s, nil
}

func (s *Server) accept() {
	for {
		c, err := s.ln.Accept()
		if err != nil {
			return
		}
		out := make(chan []byte, 1)
		s.mu.Lock()
		s.conns[c] = out
		if s.last != nil {
			out <- s.last
		}
		s.mu.Unlock()
		go s.write(c, out)
		go s.read(c)
	}
}

func (s *Server) write(c net.Conn, out chan []byte) {
	for b := range out {
		c.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if _, err := c.Write(b); err != nil {
			c.Close() // read() then unregisters it
			return
		}
	}
}

func (s *Server) read(c net.Conn) {
	sc := bufio.NewScanner(c)
	for sc.Scan() {
		s.onCmd(strings.TrimSpace(sc.Text()))
	}
	s.mu.Lock()
	close(s.conns[c])
	delete(s.conns, c)
	s.mu.Unlock()
	c.Close()
}

// Publish sends doc to every client if it differs from the previous one. A slow
// client skips straight to the newest document.
func (s *Server) Publish(doc []byte) {
	line := append(bytes.Clone(doc), '\n')
	s.mu.Lock()
	defer s.mu.Unlock()
	if bytes.Equal(line, s.last) {
		return
	}
	s.last = line
	for _, out := range s.conns {
		select {
		case <-out:
		default:
		}
		out <- line
	}
}

func (s *Server) Close() error { return s.ln.Close() }

// Snapshot returns the running daemon's current document.
func Snapshot(path string) ([]byte, error) {
	c, err := net.DialTimeout("unix", path, time.Second)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	return bufio.NewReader(c).ReadBytes('\n')
}

// Send delivers a command to the running daemon.
func Send(path, cmd string) error {
	c, err := net.DialTimeout("unix", path, time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	_, err = fmt.Fprintln(c, cmd)
	return err
}
