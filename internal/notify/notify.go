// Package notify shows desktop notifications: through D-Bus on Linux and the
// BSDs, as toasts on Windows. Where neither works, nothing is shown.
package notify

import (
	"log"
	"strings"
)

type Notice struct {
	Key     string // what it is about, handed back with its actions
	Title   string
	Body    string
	URL     string // opened by a click on it; https only
	Actions []Action
}

type Action struct{ ID, Label string }

type Notifier interface {
	Send(Notice) error
	Close() error
}

// New connects to the system's notifications. onAction receives the Key of a
// notice and the ID of the button pressed on it, from another goroutine.
func New(onAction func(key, action string)) Notifier {
	n, err := newPlatform(onAction)
	if err != nil {
		log.Printf("notify: %v (notifications are off)", err)
		return none{}
	}
	return n
}

type none struct{}

func (none) Send(Notice) error { return nil }
func (none) Close() error      { return nil }

func safeURL(u string) bool { return strings.HasPrefix(u, "https://") }
