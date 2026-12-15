//go:build darwin

package axuiautomation

import (
	"bytes"
	"testing"
	"unsafe"
)

func TestAXTextMarkerRoundTrip(t *testing.T) {
	payload := []byte("marker-start")
	m1 := AXTextMarkerCreate(0, payload)
	if m1 == 0 {
		t.Fatal("AXTextMarkerCreate returned 0")
	}
	defer cfRelease(m1)

	n := AXTextMarkerGetLength(m1)
	if n != len(payload) {
		t.Fatalf("AXTextMarkerGetLength = %d, want %d", n, len(payload))
	}
	ptr := AXTextMarkerGetBytePtr(m1)
	if ptr == nil {
		t.Fatal("AXTextMarkerGetBytePtr returned nil")
	}
	got := unsafe.Slice((*byte)(ptr), n)
	if !bytes.Equal(got, payload) {
		t.Fatalf("marker bytes = %q, want %q", got, payload)
	}

	m2 := AXTextMarkerCreate(0, []byte("marker-end"))
	if m2 == 0 {
		t.Fatal("second AXTextMarkerCreate returned 0")
	}
	defer cfRelease(m2)

	r := AXTextMarkerRangeCreate(0, m1, m2)
	if r == 0 {
		t.Fatal("AXTextMarkerRangeCreate returned 0")
	}
	defer cfRelease(r)

	start := AXTextMarkerRangeCopyStartMarker(r)
	end := AXTextMarkerRangeCopyEndMarker(r)
	if start == 0 || end == 0 {
		t.Fatalf("range markers = (%#x, %#x), want non-zero", start, end)
	}
	cfRelease(start)
	cfRelease(end)
}

func TestIsTrustedForTargetDoesNotPanic(t *testing.T) {
	_ = IsTrustedForTarget(false, "com.apple.finder")
}
