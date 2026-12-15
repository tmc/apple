package appkit

import "testing"

func TestSafeVisibleFrameNotification(t *testing.T) {
	if NSApplicationDidChangeSafeVisibleFrameNotification == "" {
		t.Skip("NSApplicationDidChangeSafeVisibleFrameNotification unavailable on this macOS version")
	}
	if ApplicationDidChangeSafeVisibleFrameNotification != NSApplicationDidChangeSafeVisibleFrameNotification {
		t.Errorf("alias mismatch: %q != %q", ApplicationDidChangeSafeVisibleFrameNotification, NSApplicationDidChangeSafeVisibleFrameNotification)
	}
}
