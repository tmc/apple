//go:build darwin

package network

import "testing"

func FuzzParse(f *testing.F) {
	seeds := []string{
		"",
		"none",
		"nat",
		"host-only",
		"vmnet",
		"bridged",
		"bridged:en0",
		"bridged:en0,macnat",
		"invalid:foo:bar",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		cfg, err := Parse(s)
		if err != nil {
			return
		}
		// Valid parsed configs must always have a recognized mode.
		switch cfg.Mode {
		case ModeNone, ModeNAT, ModeBridged, ModeHostOnly, ModeVMNet:
		default:
			t.Fatalf("Parse(%q) returned unknown mode %q", s, cfg.Mode)
		}
	})
}
