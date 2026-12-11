//go:build !windows

package notify

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// A bus of our own, never the session's: see docs/CONTRIBUIR.md.
func privateBus(t *testing.T) string {
	t.Helper()
	bin, err := exec.LookPath("dbus-daemon")
	if err != nil {
		t.Skip("no dbus-daemon")
	}
	dir := t.TempDir()
	conf := filepath.Join(dir, "bus.conf")
	os.WriteFile(conf, []byte(`<!DOCTYPE busconfig PUBLIC "-//freedesktop//DTD D-Bus Bus Configuration 1.0//EN"
 "http://www.freedesktop.org/standards/dbus/1.0/busconfig.dtd">
<busconfig><type>session</type><listen>unix:path=`+filepath.Join(dir, "bus")+`</listen>
<policy context="default"><allow send_destination="*" eavesdrop="true"/><allow eavesdrop="true"/><allow own="*"/></policy>
</busconfig>`), 0o600)
	cmd := exec.Command(bin, "--config-file="+conf, "--nofork", "--print-address")
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	addr, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(addr)
}

// server stands in for the desktop's notification daemon.
type server struct {
	got chan []any
}

func (s *server) Notify(app string, replaces uint32, icon, title, body string, actions []string, hints map[string]dbus.Variant, timeout int32) (uint32, *dbus.Error) {
	s.got <- []any{app, title, body, actions, hints["desktop-entry"].Value()}
	return 7, nil
}

func TestDBus(t *testing.T) {
	addr := privateBus(t)
	connect := func() *dbus.Conn {
		c, err := dbus.Connect(addr)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		return c
	}
	desk := connect()
	srv := &server{got: make(chan []any, 1)}
	desk.Export(srv, objPath, busName)
	if r, err := desk.RequestName(busName, dbus.NameFlagDoNotQueue); err != nil || r != dbus.RequestNameReplyPrimaryOwner {
		t.Fatal(r, err)
	}

	actions, opened := make(chan string, 1), make(chan string, 1)
	n, err := newDBus(connect(), func(key, action string) { actions <- key + " " + action }, func(u string) { opened <- u })
	if err != nil {
		t.Fatal(err)
	}
	err = n.Send(Notice{Key: "task:1", Title: "Call the bank", Body: "Due at 10:00", URL: "https://github.com/pulls",
		Actions: []Action{{"done", "Done"}, {"snooze", "Snooze"}}})
	if err != nil {
		t.Fatal(err)
	}
	got := <-srv.got
	if got[0] != "ProdPanel" || got[1] != "Call the bank" || strings.Join(got[3].([]string), ",") != "default,,done,Done,snooze,Snooze" || got[4] != "prodpanel" {
		t.Fatal(got)
	}

	emit := func(name string, body ...any) {
		if err := desk.Emit(objPath, busName+"."+name, body...); err != nil {
			t.Fatal(err)
		}
	}
	wait := func(c chan string, want string) {
		t.Helper()
		select {
		case v := <-c:
			if v != want {
				t.Fatalf("got %q, want %q", v, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("no %q", want)
		}
	}
	emit("ActionInvoked", uint32(99), "done") // someone else's notification
	emit("ActionInvoked", uint32(7), "done")
	wait(actions, "task:1 done")
	emit("ActionInvoked", uint32(7), "default")
	wait(opened, "https://github.com/pulls")
	emit("NotificationClosed", uint32(7), uint32(2))
	emit("ActionInvoked", uint32(7), "snooze") // closed: forgotten
	select {
	case a := <-actions:
		t.Fatal("action after close:", a)
	case <-time.After(200 * time.Millisecond):
	}
}
