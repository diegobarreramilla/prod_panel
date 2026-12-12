//go:build !windows

package notify

import (
	"os/exec"
	"sync"

	"github.com/godbus/dbus/v5"
)

const (
	busName = "org.freedesktop.Notifications"
	objPath = "/org/freedesktop/Notifications"
)

// The freedesktop.org notification spec, which KDE, GNOME and the notification
// daemons of tiling desktops (mako, dunst, swaync) implement.
type dbusNotifier struct {
	conn     *dbus.Conn
	onAction func(key, action string)
	open     func(url string)
	mu       sync.Mutex
	shown    map[uint32]Notice
}

func newPlatform(onAction func(key, action string)) (Notifier, error) {
	conn, err := dbus.ConnectSessionBus() // a connection of our own
	if err != nil {
		return nil, err
	}
	return newDBus(conn, onAction, func(url string) { exec.Command("xdg-open", url).Start() })
}

func newDBus(conn *dbus.Conn, onAction func(key, action string), open func(string)) (*dbusNotifier, error) {
	if err := conn.AddMatchSignal(dbus.WithMatchObjectPath(objPath), dbus.WithMatchInterface(busName)); err != nil {
		conn.Close()
		return nil, err
	}
	n := &dbusNotifier{conn: conn, onAction: onAction, open: open, shown: map[uint32]Notice{}}
	signals := make(chan *dbus.Signal, 16)
	conn.Signal(signals)
	go n.listen(signals)
	return n, nil
}

func (n *dbusNotifier) Send(no Notice) error {
	actions := []string{}
	if safeURL(no.URL) {
		actions = append(actions, "default", "")
	}
	for _, a := range no.Actions {
		actions = append(actions, a.ID, a.Label)
	}
	hints := map[string]dbus.Variant{
		"desktop-entry": dbus.MakeVariant("prodpanel"),
		"urgency":       dbus.MakeVariant(byte(1)),
	}
	var id uint32
	err := n.conn.Object(busName, objPath).Call(busName+".Notify", 0,
		"ProdPanel", uint32(0), "prodpanel", no.Title, no.Body, actions, hints, int32(-1)).Store(&id)
	if err != nil {
		return err
	}
	n.mu.Lock()
	n.shown[id] = no
	n.mu.Unlock()
	return nil
}

func (n *dbusNotifier) listen(signals <-chan *dbus.Signal) {
	for s := range signals {
		if len(s.Body) < 2 {
			continue
		}
		id, _ := s.Body[0].(uint32)
		n.mu.Lock()
		no, ok := n.shown[id]
		if s.Name == busName+".NotificationClosed" {
			delete(n.shown, id)
		}
		n.mu.Unlock()
		if !ok || s.Name != busName+".ActionInvoked" {
			continue
		}
		switch action, _ := s.Body[1].(string); {
		case action == "default":
			if safeURL(no.URL) {
				n.open(no.URL)
			}
		case n.onAction != nil:
			n.onAction(no.Key, action)
		}
	}
}

func (n *dbusNotifier) Close() error { return n.conn.Close() }
