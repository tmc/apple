//go:build darwin

package coregraphics_test

import (
	"bytes"
	"testing"

	"github.com/tmc/apple/coregraphics"
)

func TestCGColorSpaceCreateIndexedEmbeddedNUL(t *testing.T) {
	base := coregraphics.CGColorSpaceCreateDeviceRGB()
	if base == 0 {
		t.Fatal("CGColorSpaceCreateDeviceRGB returned 0")
	}
	defer coregraphics.CGColorSpaceRelease(base)

	// Embedded 0x00 bytes must not be NUL-truncated as a C string.
	palette := []byte{0x00, 0x11, 0x22, 0xff, 0x00, 0x80}
	indexed := coregraphics.CGColorSpaceCreateIndexed(base, 1, palette)
	if indexed == 0 {
		t.Fatal("CGColorSpaceCreateIndexed returned 0")
	}
	defer coregraphics.CGColorSpaceRelease(indexed)

	if count := coregraphics.CGColorSpaceGetColorTableCount(indexed); count != 2 {
		t.Fatalf("CGColorSpaceGetColorTableCount = %d, want 2", count)
	}

	got := make([]byte, len(palette))
	coregraphics.CGColorSpaceGetColorTable(indexed, got)
	if !bytes.Equal(got, palette) {
		t.Fatalf("CGColorSpaceGetColorTable = %x, want %x", got, palette)
	}
}
