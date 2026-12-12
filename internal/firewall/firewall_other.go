//go:build !linux && !windows

package firewall

import "context"

// Elsewhere ProdPanel does not look at the firewall.
func Check(int) (State, error)         { return State{}, nil }
func Allow(context.Context, int) error { return nil }
func Command(State, int) string        { return "" }
