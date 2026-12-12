package mdns

import (
	"errors"
	"io"

	"github.com/godbus/dbus/v5"
)

// On Linux, through Avahi, which the desktop distributions run: its own
// responder already holds port 5353.
const (
	avahi      = "org.freedesktop.Avahi"
	avahiGroup = "org.freedesktop.Avahi.EntryGroup"
)

type avahiEntry struct {
	conn  *dbus.Conn
	group dbus.BusObject
}

func announce(name string, port int, txt []string) (io.Closer, error) {
	if port <= 0 || port > 65535 {
		return nil, errors.New("mdns: bad port")
	}
	// A connection of our own: closing it makes Avahi drop the entry, even
	// if Close is never called.
	conn, err := dbus.ConnectSystemBus()
	if err != nil {
		return nil, err
	}
	var path dbus.ObjectPath
	if err := conn.Object(avahi, "/").Call("org.freedesktop.Avahi.Server.EntryGroupNew", 0).Store(&path); err != nil {
		conn.Close()
		return nil, err
	}
	group := conn.Object(avahi, path)
	records := make([][]byte, len(txt))
	for i, t := range txt {
		records[i] = []byte(t)
	}
	// interface and protocol -1: all of them; domain and host "": the defaults.
	if err := group.Call(avahiGroup+".AddService", 0, int32(-1), int32(-1), uint32(0),
		name, Service, "", "", uint16(port), records).Err; err != nil {
		conn.Close()
		return nil, err
	}
	if err := group.Call(avahiGroup+".Commit", 0).Err; err != nil {
		conn.Close()
		return nil, err
	}
	return &avahiEntry{conn: conn, group: group}, nil
}

func (e *avahiEntry) Close() error {
	e.group.Call(avahiGroup+".Free", 0)
	return e.conn.Close()
}
