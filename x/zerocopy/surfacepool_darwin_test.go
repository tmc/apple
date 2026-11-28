//go:build darwin

package zerocopy_test

import (
	"fmt"
	"testing"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/zerocopy"
)

func TestSurfacePoolAcquireReuseAndVerify(t *testing.T) {
	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		t.Skipf("Metal unavailable: %v", err)
	}
	defer pool.Close()

	slab, err := pool.Acquire(4096)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	if slab.Surface() == 0 {
		t.Fatal("slab.Surface() == 0")
	}
	if slab.Buffer().GetID() == 0 {
		t.Fatal("slab.Buffer() is nil")
	}
	if slab.Size() < 4096 {
		t.Fatalf("slab.Size() = %d, want >= 4096", slab.Size())
	}
	if err := slab.Verify(); err != nil {
		t.Fatalf("slab.Verify: %v", err)
	}

	// Write through Bytes() and confirm Verify preserves contents.
	b := slab.Bytes()
	if len(b) != slab.Size() {
		t.Fatalf("len(Bytes()) = %d, want %d", len(b), slab.Size())
	}
	b[0] = 0x5a
	b[len(b)-1] = 0xa5
	if err := slab.Verify(); err != nil {
		t.Fatalf("slab.Verify after write: %v", err)
	}
	if b[0] != 0x5a || b[len(b)-1] != 0xa5 {
		t.Fatalf("Verify did not restore sentinel bytes: got %#x / %#x", b[0], b[len(b)-1])
	}

	firstSurface := slab.Surface()
	slab.Release()

	// Acquiring the same size again should reuse the pooled IOSurface.
	slab2, err := pool.Acquire(4096)
	if err != nil {
		t.Fatalf("second Acquire: %v", err)
	}
	if slab2.Surface() != firstSurface {
		t.Fatalf("expected pooled reuse of IOSurface %v, got %v", firstSurface, slab2.Surface())
	}
	if err := slab2.Verify(); err != nil {
		t.Fatalf("reused slab.Verify: %v", err)
	}
	slab2.Release()
}

func TestSurfacePoolReuseUnalignedAndDoubleRelease(t *testing.T) {
	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		t.Skipf("Metal unavailable: %v", err)
	}
	defer pool.Close()

	// Request a small size that rounds differently for align64 (128) vs page-rounded IOSurface alloc size.
	slab1, err := pool.Acquire(100)
	if err != nil {
		t.Fatalf("Acquire(100): %v", err)
	}
	firstSurface := slab1.Surface()

	// Double Release must be idempotent and never push duplicate entries into the pool.
	slab1.Release()
	slab1.Release()

	slab2, err := pool.Acquire(100)
	if err != nil {
		t.Fatalf("second Acquire(100): %v", err)
	}
	defer slab2.Release()
	if slab2.Surface() != firstSurface {
		t.Fatalf("expected pooled reuse of IOSurface %v (slab.Size=%d), got %v", firstSurface, slab2.Size(), slab2.Surface())
	}

	// A concurrent third Acquire must allocate a distinct slab, not hand out slab2 again.
	slab3, err := pool.Acquire(100)
	if err != nil {
		t.Fatalf("third Acquire(100): %v", err)
	}
	defer slab3.Release()
	if slab3.Surface() == firstSurface {
		t.Fatalf("double Release leaked duplicate slab %v into pool", firstSurface)
	}
}

func TestSurfacePoolWrapExternal(t *testing.T) {
	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		t.Skipf("Metal unavailable: %v", err)
	}
	defer pool.Close()

	owned, err := pool.Acquire(2048)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	defer owned.Close()

	wrapped, err := pool.Wrap(owned.Surface())
	if err != nil {
		t.Fatalf("Wrap: %v", err)
	}
	if err := wrapped.Verify(); err != nil {
		t.Fatalf("wrapped.Verify: %v", err)
	}
	// Closing wrapped must release only its MTLBuffer, not the borrowed IOSurface.
	if err := wrapped.Close(); err != nil {
		t.Fatalf("wrapped.Close: %v", err)
	}
	if err := owned.Verify(); err != nil {
		t.Fatalf("owned.Verify after wrapped.Close: %v", err)
	}
}

func TestSurfacePoolSharedEvent(t *testing.T) {
	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		t.Skipf("Metal unavailable: %v", err)
	}
	defer pool.Close()

	if pool.EventPort() == 0 {
		t.Fatal("EventPort() == 0")
	}
	v1 := pool.NextEventValue()
	v2 := pool.NextEventValue()
	if v1 != 1 || v2 != 2 {
		t.Fatalf("NextEventValue() = (%d, %d), want (1, 2)", v1, v2)
	}

	pool.SharedEvent().SetSignaledValue(v2)
	if got := pool.SignaledValue(); got != v2 {
		t.Fatalf("SignaledValue() = %d, want %d", got, v2)
	}
	if got := pool.MetalEvent().SignaledValue(); got != v2 {
		t.Fatalf("MetalEvent().SignaledValue() = %d, want %d", got, v2)
	}
}

func TestSurfacePoolErrors(t *testing.T) {
	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		t.Skipf("Metal unavailable: %v", err)
	}

	if _, err := pool.Acquire(0); err == nil {
		t.Error("Acquire(0) = nil, want error")
	}
	if _, err := pool.Acquire(-1); err == nil {
		t.Error("Acquire(-1) = nil, want error")
	}
	if _, err := pool.Wrap(0); err == nil {
		t.Error("Wrap(0) = nil, want error")
	}

	if err := pool.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := pool.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if _, err := pool.Acquire(64); err == nil {
		t.Error("Acquire after Close = nil, want error")
	}
	if _, err := pool.Wrap(1); err == nil {
		t.Error("Wrap after Close = nil, want error")
	}
}

func ExampleSurfacePool() {
	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer pool.Close()

	slab, err := pool.Acquire(4096)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer slab.Release()

	fmt.Println("aliased:", slab.Verify() == nil)
	// Output:
	// aliased: true
}
