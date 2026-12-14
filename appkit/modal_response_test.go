// Copyright 2026 The tmc/apple Authors. All rights reserved.

package appkit

import "testing"

func TestNSModalResponses(t *testing.T) {
	// The older AppKit constants have the same values as their replacements.
	for _, tt := range []struct {
		name      string
		got, want NSModalResponse
	}{
		{"OK", NSModalResponses.OK, NSModalResponse(NSOKButton)},
		{"Cancel", NSModalResponses.Cancel, NSModalResponse(NSCancelButton)},
		{"Stop", NSModalResponses.Stop, NSModalResponse(NSRunStoppedResponse)},
		{"Abort", NSModalResponses.Abort, NSModalResponse(NSRunAbortedResponse)},
		{"Continue", NSModalResponses.Continue, NSModalResponse(NSRunContinuesResponse)},
	} {
		if tt.got != tt.want {
			t.Errorf("NSModalResponses.%s = %d, want %d", tt.name, tt.got, tt.want)
		}
	}
}
