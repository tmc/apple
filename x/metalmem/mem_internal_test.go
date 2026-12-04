//go:build darwin

package metalmem

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
)

func TestMMapDeallocatorDefersUntilLastRetain(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}

	path := filepath.Join(t.TempDir(), "defer.bin")
	if err := os.WriteFile(path, make([]byte, os.Getpagesize()), 0o400); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var unmapped atomic.Int32
	hook := func() { unmapped.Add(1) }
	onMMapUnmap.Store(&hook)
	t.Cleanup(func() { onMMapUnmap.Store(nil) })

	s, err := AllocMMapZeroCopy[byte](dev, f, 0, os.Getpagesize())
	if err != nil {
		t.Fatalf("AllocMMapZeroCopy: %v", err)
	}

	// Simulate an in-flight command buffer retaining the MTLBuffer.
	retained := objectivec.ObjectFromID(s.Buffer().GetID())
	retained.Retain()

	if err := s.Close(); err != nil {
		retained.Release()
		t.Fatalf("Close: %v", err)
	}
	if got := unmapped.Load(); got != 0 {
		retained.Release()
		t.Fatalf("unmapped count after Close while retained = %d, want 0", got)
	}

	// Releasing the final retain must trigger Metal's deallocator and munmap.
	retained.Release()
	if got := unmapped.Load(); got != 1 {
		t.Fatalf("unmapped count after final Release = %d, want 1", got)
	}
}
