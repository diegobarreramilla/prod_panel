package app

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"rsc.io/qr"

	"github.com/diegobarreramilla/prod_panel/internal/config"
	"github.com/diegobarreramilla/prod_panel/internal/github"
	"github.com/diegobarreramilla/prod_panel/internal/remote"
	"github.com/diegobarreramilla/prod_panel/internal/store"
	"github.com/diegobarreramilla/prod_panel/internal/tasks"
)

// Phone is what the settings show about phones; see docs/PROTOCOLO_MOVIL.md.
type Phone struct {
	Port      int             `json:"port"`
	Listening bool            `json:"listening"`
	Error     string          `json:"error"` // why it cannot listen, e.g. the port is taken
	Pairing   *PhonePairing   `json:"pairing"`
	Devices   []remote.Device `json:"devices"`
	Firewall  *PhoneFirewall  `json:"firewall"` // null while the port is closed
}

// PhonePairing is the QR code to scan, while it lasts.
type PhonePairing struct {
	URI     string    `json:"uri"`
	QR      []string  `json:"qr"` // rows of "0" and "1"
	Hosts   []string  `json:"hosts"`
	Expires time.Time `json:"expires"`
}

// phoneData is what only the PC knows, sent to phones as their "state".
type phoneData struct {
	Focus        Focus        `json:"focus"`
	CommitsToday int          `json:"commits_today"`
	Unpushed     []Unpushed   `json:"unpushed"`
	GitHub       *github.Data `json:"github"` // a start for the phone; it fetches its own
	Streak       int          `json:"streak"`
	// The panel's look, for a phone that follows the PC's theme.
	Look PhoneLook `json:"look"`
}

// PhoneLook is the part of [panel] that decides colors and shapes.
type PhoneLook struct {
	Theme      string `json:"theme"`
	Accent     string `json:"accent"`
	Background string `json:"background"`
	Text       string `json:"text"`
	Radius     int    `json:"radius"`
	Border     bool   `json:"border"`
}

// pushRequest carries tasks from a phone's connection to the daemon loop,
// which owns the store, and the result back.
type pushRequest struct {
	tasks []store.Task
	reply chan error
}

func pcName() string {
	if h, err := os.Hostname(); err == nil && h != "" {
		return h
	}
	return "ProdPanel"
}

// startPhone prepares the server for phones. Without it, everything else
// still works.
func (d *daemon) startPhone(pushes chan<- pushRequest, changed chan<- struct{}) {
	dir := filepath.Join(config.DataDir(), "remote")
	id, err := remote.LoadIdentity(dir, pcName())
	if err == nil {
		d.phone, err = remote.NewServer(remote.Config{
			Identity: id, Name: pcName(), Port: d.cfg.Phone.Port, Dir: dir, Tasks: d.st,
			Push: func(l []store.Task) error {
				r := pushRequest{l, make(chan error, 1)}
				pushes <- r
				return <-r.reply
			},
			Changed: func() {
				select {
				case changed <- struct{}{}:
				default:
				}
			},
		})
	}
	if err != nil {
		log.Printf("phone: %v", err)
		return
	}
	if on, _ := d.phone.Status(); on {
		d.checkFirewall()
	}
}

// mergeFromPhone checks every task before taking any: the phone is trusted
// to be the person's, not to be bug-free.
func (d *daemon) mergeFromPhone(l []store.Task) error {
	for i := range l {
		t := &l[i]
		if t.UID == "" || len(t.UID) > 64 {
			return errors.New("task without a valid uid")
		}
		if !t.Deleted {
			if err := tasks.Clean(t); err != nil {
				return err
			}
		}
	}
	if _, err := d.st.Merge(l); err != nil {
		return err
	}
	d.loadTasks()
	return nil
}

// phoneCommand runs "pair start", "pair cancel", "unpair <id>" and
// "firewall allow".
func (d *daemon) phoneCommand(c string, now time.Time) bool {
	if d.phone == nil {
		return strings.HasPrefix(c, "pair ") || strings.HasPrefix(c, "unpair ") || c == "firewall allow"
	}
	switch {
	case c == "pair start":
		inv := d.phone.StartPairing(remote.Hosts(), now)
		d.pairQR = qrRows(inv.URI())
		d.checkFirewall()
	case c == "firewall allow":
		d.allowFirewall()
	case c == "pair cancel":
		d.phone.CancelPairing()
	case strings.HasPrefix(c, "unpair "):
		d.phone.RemoveDevice(strings.TrimPrefix(c, "unpair "))
	default:
		return false
	}
	return true
}

func qrRows(text string) []string {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		log.Printf("phone: %v", err)
		return nil
	}
	rows := make([]string, code.Size)
	for y := range code.Size {
		var b strings.Builder
		for x := range code.Size {
			if code.Black(x, y) {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		}
		rows[y] = b.String()
	}
	return rows
}

// phoneSnapshot is the phones' part of the snapshot, and hands the phones the
// PC's latest state.
func (d *daemon) phoneSnapshot(f Focus) *Phone {
	if d.phone == nil {
		return nil
	}
	var gh *github.Data
	look := d.cfg.Panel
	if d.gh.Data != nil {
		c := *d.gh.Data
		c.Avatars = nil // images the phone can fetch itself
		gh = &c
	}
	if b, err := json.Marshal(phoneData{Focus: f, CommitsToday: d.commits, Unpushed: d.unpushed.list(), GitHub: gh, Streak: d.gh.Streak,
		Look: PhoneLook{Theme: look.Theme, Accent: look.Accent, Background: look.Background, Text: look.Text, Radius: look.Radius, Border: look.Border}}); err == nil {
		d.phone.SetState(b)
	}
	d.phone.Notify()

	on, err := d.phone.Status()
	p := &Phone{Port: d.cfg.Phone.Port, Listening: on, Devices: d.phone.Devices()}
	if err != nil {
		p.Error = err.Error()
	}
	if on {
		p.Firewall = d.phoneFirewall()
	}
	if pr := d.phone.Pairing(); pr != nil {
		p.Pairing = &PhonePairing{URI: pr.Invite.URI(), QR: d.pairQR, Hosts: pr.Invite.Hosts, Expires: pr.Expires}
	}
	return p
}
