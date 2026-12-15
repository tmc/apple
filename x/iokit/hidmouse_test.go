//go:build darwin

package iokit_test

import (
	"testing"

	xiokit "github.com/tmc/apple/x/iokit"
)

func TestOpenAndCloseHIDMouse(t *testing.T) {
	m, err := xiokit.OpenHIDMouse()
	if err != nil {
		t.Skipf("OpenHIDMouse unavailable in this environment: %v", err)
	}
	if err := m.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := m.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}
