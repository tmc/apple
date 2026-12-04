//go:build darwin

package metal_test

import (
	"bytes"
	"errors"
	"fmt"
	"sync"
	"testing"
	"unsafe"

	apple "github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/metal"
)

const ownershipKernel = `
#include <metal_stdlib>
using namespace metal;
kernel void ownership_noop(device uint *out [[buffer(0)]], uint i [[thread_position_in_grid]]) {
	out[i] = i;
}
`

func TestDeviceCloseInvalidatesOwnedHandles(t *testing.T) {
	dev, err := metal.NewDevice()
	if err != nil {
		t.Skipf("Metal device unavailable: %v", err)
	}
	if dev.Name() == "" {
		t.Error("dev.Name() is empty")
	}
	lib, err := dev.CompileLibrary(ownershipKernel)
	if err != nil {
		t.Fatal(err)
	}
	pso, err := dev.NewComputePipeline(lib, "ownership_noop")
	if err != nil {
		t.Fatal(err)
	}
	buf, err := dev.AllocBuffer(4)
	if err != nil {
		t.Fatal(err)
	}
	objectivec.ObjectFromID(buf.GetID()).Release()
	objectivec.ObjectFromID(pso.GetID()).Release()
	objectivec.ObjectFromID(lib.GetID()).Release()
	if err := dev.Close(); err != nil {
		t.Fatal(err)
	}
	if err := dev.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if dev.Raw() != nil || dev.Queue() != nil || dev.Name() != "" {
		t.Fatal("closed device retained a borrowed handle")
	}
	if _, err := dev.CompileLibrary(ownershipKernel); !errors.Is(err, metal.ErrClosed) {
		t.Fatalf("CompileLibrary after Close = %v, want ErrClosed", err)
	}
	if _, err := dev.AllocBuffer(4); !errors.Is(err, metal.ErrClosed) {
		t.Fatalf("AllocBuffer after Close = %v, want ErrClosed", err)
	}
	if _, err := dev.AllocBufferBytes([]byte{1, 2, 3, 4}); !errors.Is(err, metal.ErrClosed) {
		t.Fatalf("AllocBufferBytes after Close = %v, want ErrClosed", err)
	}
	if _, err := dev.AllocBufferBytes(nil); !errors.Is(err, metal.ErrClosed) {
		t.Fatalf("empty AllocBufferBytes after Close = %v, want ErrClosed", err)
	}
	if _, err := dev.NewComputePipeline(lib, "ownership_noop"); !errors.Is(err, metal.ErrClosed) {
		t.Fatalf("NewComputePipeline after Close = %v, want ErrClosed", err)
	}
}

func TestNilDevice(t *testing.T) {
	var dev *metal.Device
	if err := dev.Close(); err != nil {
		t.Fatalf("nil Close: %v", err)
	}
	if dev.Raw() != nil || dev.Queue() != nil || dev.Name() != "" {
		t.Fatal("nil Device returned non-zero handle or name")
	}
	if _, err := dev.CompileLibrary(ownershipKernel); !errors.Is(err, metal.ErrClosed) {
		t.Fatalf("nil CompileLibrary = %v, want ErrClosed", err)
	}
	if _, err := dev.AllocBuffer(4); !errors.Is(err, metal.ErrClosed) {
		t.Fatalf("nil AllocBuffer = %v, want ErrClosed", err)
	}
	if _, err := dev.AllocBufferBytes([]byte{1}); !errors.Is(err, metal.ErrClosed) {
		t.Fatalf("nil AllocBufferBytes = %v, want ErrClosed", err)
	}
	if _, err := dev.NewComputePipeline(nil, "noop"); !errors.Is(err, metal.ErrClosed) {
		t.Fatalf("nil NewComputePipeline = %v, want ErrClosed", err)
	}
}

func TestWrapDevice(t *testing.T) {
	if _, err := metal.WrapDevice(nil); err == nil {
		t.Fatal("WrapDevice(nil) succeeded")
	}
	if _, err := metal.WrapDevice(apple.MTLDeviceObject{}); err == nil {
		t.Fatal("WrapDevice(zero ID) succeeded")
	}

	orig, err := metal.NewDevice()
	if err != nil {
		t.Skipf("Metal device unavailable: %v", err)
	}
	defer orig.Close()

	wrapped, err := metal.WrapDevice(orig.Raw())
	if err != nil {
		t.Fatalf("WrapDevice: %v", err)
	}
	if wrapped.Raw().GetID() != orig.Raw().GetID() {
		t.Fatalf("wrapped Raw ID = %v, want %v", wrapped.Raw().GetID(), orig.Raw().GetID())
	}
	if wrapped.Name() != orig.Name() {
		t.Fatalf("wrapped Name = %q, want %q", wrapped.Name(), orig.Name())
	}
	if wrapped.Queue() == nil || wrapped.Queue().GetID() == 0 {
		t.Fatal("wrapped Queue is nil")
	}

	// Closing the wrapper must not invalidate orig because WrapDevice retained raw.
	if err := wrapped.Close(); err != nil {
		t.Fatalf("wrapped.Close: %v", err)
	}
	buf, err := orig.AllocBuffer(16)
	if err != nil {
		t.Fatalf("orig.AllocBuffer after wrapped.Close: %v", err)
	}
	objectivec.ObjectFromID(buf.GetID()).Release()
}

func TestAllocBufferSizesAndBytes(t *testing.T) {
	dev, err := metal.NewDevice()
	if err != nil {
		t.Skipf("Metal device unavailable: %v", err)
	}
	defer dev.Close()

	if _, err := dev.AllocBuffer(-1); err == nil {
		t.Fatal("AllocBuffer(-1) succeeded, want error")
	}
	if _, err := dev.AllocBuffer(-4096); err == nil {
		t.Fatal("AllocBuffer(-4096) succeeded, want error")
	}

	zeroBuf, err := dev.AllocBuffer(0)
	if err != nil {
		t.Fatalf("AllocBuffer(0): %v", err)
	}
	if zeroBuf.Length() != 4 {
		t.Fatalf("AllocBuffer(0).Length() = %d, want 4", zeroBuf.Length())
	}
	objectivec.ObjectFromID(zeroBuf.GetID()).Release()

	want := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	dataBuf, err := dev.AllocBufferBytes(want)
	if err != nil {
		t.Fatalf("AllocBufferBytes: %v", err)
	}
	defer objectivec.ObjectFromID(dataBuf.GetID()).Release()
	if dataBuf.Length() != uint(len(want)) {
		t.Fatalf("Length() = %d, want %d", dataBuf.Length(), len(want))
	}
	got := unsafe.Slice((*byte)(dataBuf.Contents()), len(want))
	if !bytes.Equal(got, want) {
		t.Fatalf("buffer contents = %v, want %v", got, want)
	}

	emptyBuf, err := dev.AllocBufferBytes(nil)
	if err != nil {
		t.Fatalf("AllocBufferBytes(nil): %v", err)
	}
	if emptyBuf.Length() != 4 {
		t.Fatalf("AllocBufferBytes(nil).Length() = %d, want 4", emptyBuf.Length())
	}
	objectivec.ObjectFromID(emptyBuf.GetID()).Release()

	if _, err := dev.NewComputePipeline(nil, "ownership_noop"); err == nil {
		t.Fatal("NewComputePipeline(nil, ...) succeeded")
	}
}

func TestDeviceConcurrentCompileClose(t *testing.T) {
	dev, err := metal.NewDevice()
	if err != nil {
		t.Skipf("Metal device unavailable: %v", err)
	}
	const workers = 16
	start := make(chan struct{})
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			lib, err := dev.CompileLibrary(ownershipKernel)
			if lib != nil {
				objectivec.ObjectFromID(lib.GetID()).Release()
			}
			errs <- err
		}()
	}
	close(start)
	if err := dev.Close(); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil && !errors.Is(err, metal.ErrClosed) {
			t.Errorf("CompileLibrary concurrent with Close: %v", err)
		}
	}
}

func TestDeviceConcurrentDerivedObjectLifetime(t *testing.T) {
	dev, err := metal.NewDevice()
	if err != nil {
		t.Skipf("Metal device unavailable: %v", err)
	}
	lib, err := dev.CompileLibrary(ownershipKernel)
	if err != nil {
		dev.Close()
		t.Fatal(err)
	}

	const workers = 16
	start := make(chan struct{})
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			pso, err := dev.NewComputePipeline(lib, "ownership_noop")
			if err != nil {
				errs <- err
				return
			}
			buf, err := dev.AllocBuffer(4096)
			if err != nil {
				objectivec.ObjectFromID(pso.GetID()).Release()
				errs <- err
				return
			}
			if buf.GetID() == 0 || pso.GetID() == 0 {
				errs <- fmt.Errorf("constructed a nil derived object")
			}
			objectivec.ObjectFromID(buf.GetID()).Release()
			objectivec.ObjectFromID(pso.GetID()).Release()
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	if _, err := dev.NewComputePipeline(lib, "missing_function"); err == nil {
		t.Error("missing function did not fail")
	}
	objectivec.ObjectFromID(lib.GetID()).Release()
	if err := dev.Close(); err != nil {
		t.Fatal(err)
	}
	if err := dev.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}
