// Package hlc is a hybrid logical clock. Its timestamps follow the wall clock,
// in milliseconds, but never repeat or go back when the clock does, and they
// move past any timestamp seen from another device. Comparing two of them
// tells which change came last, across devices.
package hlc

import (
	"sync"
	"time"
)

// counterBits are the low bits that count changes within one millisecond.
const counterBits = 16

type Clock struct {
	mu   sync.Mutex
	last int64
	wall func() time.Time
}

// New starts after last, the newest timestamp already stored.
func New(last int64) *Clock { return &Clock{last: last, wall: time.Now} }

// Now returns a timestamp greater than any returned or observed before.
func (c *Clock) Now() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	if w := c.wall().UnixMilli() << counterBits; w > c.last {
		c.last = w
	} else {
		c.last++
	}
	return c.last
}

// Observe takes in a timestamp from elsewhere, so that the next one is later.
func (c *Clock) Observe(ts int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.last = max(c.last, ts)
}

// At is the first timestamp of a moment, to compare stored ones with it.
func At(t time.Time) int64 { return t.UnixMilli() << counterBits }

// Time is the wall-clock moment of a timestamp.
func Time(ts int64) time.Time { return time.UnixMilli(ts >> counterBits) }
