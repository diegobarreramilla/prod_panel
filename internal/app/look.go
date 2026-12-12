package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"regexp"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/config"
)

// The panel's look (theme and colors) is shared with the phones: a change on
// either side reaches the other. Each option carries the time it last
// changed, and the newest change of each option wins; see "El aspecto" in
// docs/PROTOCOLO_MOVIL.md.

// lookKeys are the options a phone may change.
var lookKeys = []string{"panel.theme", "panel.accent", "panel.background", "panel.text", "panel.radius", "panel.border"}

const lookStoreKey = "phone.look"

var (
	themeRE = regexp.MustCompile(`^[a-z0-9_-]{1,24}$`)
	colorRE = regexp.MustCompile(`^(#[0-9a-fA-F]{6}([0-9a-fA-F]{2})?)?$`)
)

// lookState is what the PC remembers about its look: the values last seen
// and when each changed, in milliseconds.
type lookState struct {
	Last PhoneLook        `json:"last"`
	At   map[string]int64 `json:"at"`
}

// lookChange is a phone's change: options and their JSON values, as of a time.
type lookChange struct {
	Updated int64                      `json:"updated"`
	Set     map[string]json.RawMessage `json:"set"`
}

// lookRequest carries a phone's change to the daemon loop, which owns the
// configuration, and the resulting look back.
type lookRequest struct {
	change json.RawMessage
	reply  chan lookReply
}

type lookReply struct {
	look json.RawMessage
	err  error
}

func panelLook(p config.Panel) PhoneLook {
	return PhoneLook{Theme: p.Theme, Accent: p.Accent, Background: p.Background, Text: p.Text, Radius: p.Radius, Border: p.Border}
}

// fields lists a look's options with their values, in lookKeys' order.
func (l PhoneLook) fields() map[string]any {
	return map[string]any{"panel.theme": l.Theme, "panel.accent": l.Accent, "panel.background": l.Background,
		"panel.text": l.Text, "panel.radius": l.Radius, "panel.border": l.Border}
}

func (d *daemon) loadLook() {
	d.look = lookState{Last: panelLook(d.cfg.Panel), At: map[string]int64{}}
	if b := d.st.Get(lookStoreKey); b != nil {
		var s lookState
		if json.Unmarshal(b, &s) == nil && s.At != nil {
			d.look = s
		}
	}
	d.restampLook(time.Now())
}

// restampLook notes the options that changed on the PC since last seen:
// from its settings, or by hand in config.toml.
func (d *daemon) restampLook(now time.Time) {
	if d.look.At == nil {
		d.look = lookState{Last: panelLook(d.cfg.Panel), At: map[string]int64{}}
	}
	cur := panelLook(d.cfg.Panel)
	if cur == d.look.Last {
		return
	}
	before, after := d.look.Last.fields(), cur.fields()
	for _, k := range lookKeys {
		if before[k] != after[k] {
			d.look.At[k] = max(now.UnixMilli(), d.look.At[k]+1)
		}
	}
	d.look.Last = cur
	d.saveLook()
}

func (d *daemon) saveLook() {
	if b, err := json.Marshal(d.look); err == nil {
		if err := d.st.Set(lookStoreKey, b); err != nil {
			log.Printf("phone: %v", err)
		}
	}
}

// lookUpdated is when the look last changed, for the phones.
func (d *daemon) lookUpdated() int64 {
	var t int64
	for _, at := range d.look.At {
		t = max(t, at)
	}
	return t
}

// phoneLook is the look as phones receive it.
func (d *daemon) phoneLook() PhoneLook {
	l := panelLook(d.cfg.Panel)
	l.Updated = d.lookUpdated()
	return l
}

// checkLook validates a phone's value for one option.
func checkLook(key string, raw json.RawMessage) error {
	bad := fmt.Errorf("look: bad value for %s", key)
	switch key {
	case "panel.theme", "panel.accent", "panel.background", "panel.text":
		var s string
		if json.Unmarshal(raw, &s) != nil {
			return bad
		}
		if key == "panel.theme" && !themeRE.MatchString(s) || key != "panel.theme" && !colorRE.MatchString(s) {
			return bad
		}
	case "panel.radius":
		var n int
		if json.Unmarshal(raw, &n) != nil || n < 0 || n > 48 {
			return bad
		}
	case "panel.border":
		var b bool
		if json.Unmarshal(raw, &b) != nil {
			return bad
		}
	default:
		return fmt.Errorf("look: %s is not part of the look", key)
	}
	return nil
}

// applyLook takes a phone's change: each option newer than the PC's. The
// stamps are kept before the file is written, so that reading it back does
// not count as a change on the PC. It reports whether anything changed.
func (d *daemon) applyLook(raw json.RawMessage) (bool, error) {
	var c lookChange
	if json.Unmarshal(raw, &c) != nil || c.Updated <= 0 || len(c.Set) == 0 || len(c.Set) > len(lookKeys) {
		return false, errors.New("look: bad change")
	}
	for k, v := range c.Set {
		if err := checkLook(k, v); err != nil {
			return false, err
		}
	}
	changed := false
	for _, k := range lookKeys {
		v, ok := c.Set[k]
		if !ok || c.Updated <= d.look.At[k] {
			continue // the PC's is newer
		}
		if err := config.Set(d.cfgPath, k, v); err != nil {
			return changed, err
		}
		d.look.At[k] = c.Updated
		changed = true
	}
	if changed {
		if cfg, err := config.Load(d.cfgPath); err == nil {
			d.look.Last = panelLook(cfg.Panel)
		}
		d.saveLook()
	}
	return changed, nil
}
