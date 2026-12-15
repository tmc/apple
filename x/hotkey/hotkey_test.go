//go:build darwin

package hotkey_test

import (
	"testing"

	"github.com/tmc/apple/x/hotkey"
)

func TestTranslateKey(t *testing.T) {
	// Virtual keycode 0 is 'a' on ANSI US ASCII-capable layout.
	s, err := hotkey.TranslateKey(0, 0)
	if err != nil {
		t.Fatalf("TranslateKey(0, 0): %v", err)
	}
	if s == "" {
		t.Error("TranslateKey(0, 0) returned empty string")
	}
	t.Logf("TranslateKey(0, 0) = %q", s)
}

func TestManagerLifecycle(t *testing.T) {
	m, err := hotkey.NewManager(0x746d6374) // 'tmct'
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	if err := m.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// Idempotent close.
	if err := m.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}
