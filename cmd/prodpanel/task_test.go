package main

import (
	"testing"
	"time"
)

func TestParseTask(t *testing.T) {
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.Local)
	for _, c := range []struct {
		args      []string
		text, due string
		priority  int
	}{
		{[]string{"comprar", "café"}, "comprar café", "", 0},
		{[]string{"-p", "alta", "llamar", "-d", "mañana"}, "llamar", "2026-12-11", 3},
		{[]string{"deploy", "-t", "18:30", "-p", "baja"}, "deploy", "2026-12-10T18:30", 1},
		{[]string{"x", "-d", "2027-01-05", "-t", "9:05"}, "x", "2027-01-05T09:05", 0},
	} {
		got, err := parseTask(c.args, now)
		if err != nil || got.Text != c.text || got.Due != c.due || got.Priority != c.priority {
			t.Errorf("%v: %+v %v", c.args, got, err)
		}
	}
	for _, bad := range [][]string{{}, {"-p", "alta"}, {"x", "-p", "urgente"}, {"x", "-d", "lunes"}, {"x", "-t", "25:00"}, {"x", "-d"}} {
		if _, err := parseTask(bad, now); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}
