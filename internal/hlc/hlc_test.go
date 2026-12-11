package hlc

import (
	"testing"
	"time"
)

func TestClock(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	c := New(0)
	c.wall = func() time.Time { return now }
	a := c.Now()
	if a != At(now) || !Time(a).Equal(now) {
		t.Fatal(a)
	}
	// Same millisecond, then the wall clock going back: still increasing.
	b := c.Now()
	now = now.Add(-time.Hour)
	d := c.Now()
	if !(a < b && b < d) {
		t.Fatal(a, b, d)
	}
	// A device ahead of us pulls the clock forward.
	ahead := At(now.Add(48 * time.Hour))
	c.Observe(ahead)
	if e := c.Now(); e <= ahead {
		t.Fatal(e, ahead)
	}
	c.Observe(1) // an older one changes nothing
	if f := c.Now(); f <= ahead+1 {
		t.Fatal(f)
	}
	// Restarting from the newest stored timestamp keeps the order.
	if New(ahead+5).Now() <= ahead+5 {
		t.Fatal("restart went back")
	}
}
