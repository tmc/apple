//go:build darwin

package metalmem_test

import (
	"testing"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metalmem"
)

func TestArenaValidationAndNilSafety(t *testing.T) {
	var zeroDev metal.MTLDeviceObject
	if _, err := metalmem.NewArena(nil); err == nil {
		t.Fatal("NewArena(nil) succeeded, want error")
	}
	if _, err := metalmem.NewArena(zeroDev); err == nil {
		t.Fatal("NewArena(zeroDev) succeeded, want error")
	}
	if _, err := metalmem.NewTrackedArena(nil, nil); err == nil {
		t.Fatal("NewTrackedArena(nil, nil) succeeded, want error")
	}

	// Nil *Arena must be safe on all methods and helpers.
	var nilArena *metalmem.Arena
	if nilArena.Device() != nil {
		t.Fatal("nilArena.Device() != nil")
	}
	if nilArena.Err() != nil {
		t.Fatalf("nilArena.Err() = %v, want nil", nilArena.Err())
	}
	if s := metalmem.AllocIn[float32](nilArena, 4); s.Len() != 0 || s.Buffer() != nil {
		t.Fatal("AllocIn(nil, 4) returned non-zero Slice")
	}
	if s := metalmem.UploadIn(nilArena, []float32{1, 2}); s.Len() != 0 || s.Buffer() != nil {
		t.Fatal("UploadIn(nil, ...) returned non-zero Slice")
	}
	if err := nilArena.Close(); err != nil {
		t.Fatalf("nilArena.Close() = %v, want nil", err)
	}

	// Zero-value &Arena{} must fail cleanly without panicking.
	var zeroArena metalmem.Arena
	_ = metalmem.AllocIn[float32](&zeroArena, 4)
	if zeroArena.Err() == nil {
		t.Fatal("zeroArena.Err() = nil after AllocIn, want error")
	}
	if err := zeroArena.Close(); err != nil {
		t.Fatalf("zeroArena.Close() = %v, want nil", err)
	}
}

func TestArenaEmptyAndStickyError(t *testing.T) {
	dev := testDevice(t)

	a, err := metalmem.NewArena(dev)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	if a.Device() == nil || a.Device().GetID() != dev.GetID() {
		t.Fatal("Arena.Device() mismatch")
	}

	empty := metalmem.AllocIn[float32](a, 0)
	uploaded := metalmem.UploadIn[float32](a, nil)
	if err := a.Err(); err != nil {
		t.Fatalf("Err after empty allocations = %v, want nil", err)
	}
	for _, s := range []metalmem.Slice[float32]{empty, uploaded} {
		if s.Len() != 0 || s.Buffer() != nil {
			t.Fatal("empty allocation returned non-zero Slice")
		}
	}

	// Real allocation succeeds.
	okSlice := metalmem.UploadIn(a, []uint32{7, 8, 9})
	if err := a.Err(); err != nil {
		t.Fatalf("UploadIn failed: %v", err)
	}
	if okSlice.Len() != 3 || okSlice.HostSlice()[1] != 8 {
		t.Fatalf("unexpected uploaded slice: len=%d data=%v", okSlice.Len(), okSlice.HostSlice())
	}

	// First error sticks and short-circuits subsequent allocations.
	bad := metalmem.AllocIn[float32](a, -1)
	if bad.Len() != 0 || bad.Buffer() != nil {
		t.Fatal("failed AllocIn returned non-zero Slice")
	}
	firstErr := a.Err()
	if firstErr == nil {
		t.Fatal("Err() = nil after negative AllocIn")
	}
	afterErr := metalmem.AllocIn[float32](a, 8)
	if afterErr.Len() != 0 || afterErr.Buffer() != nil {
		t.Fatal("AllocIn after error returned non-zero Slice")
	}
	if a.Err() != firstErr {
		t.Fatalf("Err() changed from %v to %v", firstErr, a.Err())
	}

	// Close is idempotent and releases previously allocated slices.
	if err := a.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := a.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if okSlice.Buffer() != nil {
		t.Fatal("slice still accessible after Arena.Close")
	}
}

func TestArenaClosedRejectsNewAllocations(t *testing.T) {
	dev := testDevice(t)

	a, err := metalmem.NewArena(dev)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	_ = metalmem.AllocIn[float32](a, 4)
	if a.Err() == nil {
		t.Fatal("AllocIn on closed Arena did not set Err()")
	}
}
