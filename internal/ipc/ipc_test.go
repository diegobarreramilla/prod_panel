package ipc

import (
	"errors"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestServer(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.sock")
	if runtime.GOOS == "windows" {
		p = `\\.\pipe\prodpanel-test`
	}
	cmds := make(chan string, 1)
	s, err := Listen(p, func(c string) { cmds <- c })
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := Listen(p, nil); !errors.Is(err, ErrRunning) {
		t.Fatal(err)
	}
	s.Publish([]byte("one"))
	s.Publish([]byte("two"))
	if b, err := Snapshot(p); err != nil || string(b) != "two\n" {
		t.Fatalf("%q %v", b, err)
	}
	if err := Send(p, "refresh"); err != nil {
		t.Fatal(err)
	}
	select {
	case c := <-cmds:
		if c != "refresh" {
			t.Fatal(c)
		}
	case <-time.After(time.Second):
		t.Fatal("command lost")
	}
}
