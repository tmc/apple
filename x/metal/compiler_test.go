//go:build darwin

package metal_test

import (
	"errors"
	"sync"
	"testing"

	apple "github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metal"
)

const sampleKernel = `
#include <metal_stdlib>
using namespace metal;

kernel void VectorAdd(
    device const float* a [[buffer(0)]],
    device const float* b [[buffer(1)]],
    device float* c       [[buffer(2)]],
    uint id               [[thread_position_in_grid]]
) {
    c[id] = a[id] + b[id];
}

kernel void VectorSub(
    device const float* a [[buffer(0)]],
    device const float* b [[buffer(1)]],
    device float* c       [[buffer(2)]],
    uint id               [[thread_position_in_grid]]
) {
    c[id] = a[id] - b[id];
}
`

func TestCompilerCompileAndCache(t *testing.T) {
	dev, err := metal.NewDevice()
	if err != nil {
		t.Skipf("Metal device unavailable: %v", err)
	}
	defer dev.Close()

	compiler, err := metal.NewCompiler(dev.Raw())
	if err != nil {
		t.Fatal(err)
	}
	defer compiler.Close()

	pso, err := compiler.Compile(sampleKernel, "VectorAdd")
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	if pso == nil || pso.GetID() == 0 {
		t.Fatal("expected valid PSO handle")
	}

	// Cache hit returns identical PSO.
	pso2, err := compiler.Compile(sampleKernel, "VectorAdd")
	if err != nil {
		t.Fatalf("cached Compile failed: %v", err)
	}
	if pso2.GetID() != pso.GetID() {
		t.Errorf("expected cached PSO ID %v, got %v", pso.GetID(), pso2.GetID())
	}

	// Different kernel name in same source returns distinct PSO.
	psoSub, err := compiler.Compile(sampleKernel, "VectorSub")
	if err != nil {
		t.Fatalf("Compile VectorSub failed: %v", err)
	}
	if psoSub.GetID() == pso.GetID() {
		t.Error("expected distinct PSO IDs for VectorAdd and VectorSub")
	}
}

func TestCompilerClose(t *testing.T) {
	dev, err := metal.NewDevice()
	if err != nil {
		t.Skipf("Metal device unavailable: %v", err)
	}
	defer dev.Close()

	compiler, err := metal.NewCompiler(dev.Raw())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := compiler.Compile(sampleKernel, "VectorAdd"); err != nil {
		t.Fatal(err)
	}
	if err := compiler.Close(); err != nil {
		t.Fatal(err)
	}
	if err := compiler.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if _, err := compiler.Compile(sampleKernel, "VectorAdd"); !errors.Is(err, metal.ErrClosed) {
		t.Fatalf("Compile after Close = %v, want ErrClosed", err)
	}
}

func TestCompilerRecoversFromCompileFailures(t *testing.T) {
	dev, err := metal.NewDevice()
	if err != nil {
		t.Skipf("Metal device unavailable: %v", err)
	}
	defer dev.Close()

	compiler, err := metal.NewCompiler(dev.Raw())
	if err != nil {
		t.Fatal(err)
	}
	defer compiler.Close()

	if _, err := compiler.Compile("not valid Metal source", "VectorAdd"); err == nil {
		t.Fatal("malformed source compiled")
	}
	if _, err := compiler.Compile(sampleKernel, "Missing"); err == nil {
		t.Fatal("missing function compiled")
	}
	pso, err := compiler.Compile(sampleKernel, "VectorAdd")
	if err != nil {
		t.Fatalf("compile after failures: %v", err)
	}
	if pso == nil || pso.GetID() == 0 {
		t.Fatal("compile after failures returned no pipeline")
	}
}

func TestCompilerConcurrentCompileClose(t *testing.T) {
	dev, err := metal.NewDevice()
	if err != nil {
		t.Skipf("Metal device unavailable: %v", err)
	}
	defer dev.Close()

	compiler, err := metal.NewCompiler(dev.Raw())
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 16)
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := compiler.Compile(sampleKernel, "VectorAdd")
			errs <- err
		}()
	}
	if err := compiler.Close(); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil && !errors.Is(err, metal.ErrClosed) {
			t.Errorf("Compile = %v", err)
		}
	}
}

func TestCompilerRejectsNil(t *testing.T) {
	if _, err := metal.NewCompiler(nil); err == nil {
		t.Fatal("NewCompiler(nil) succeeded")
	}
	if _, err := metal.NewCompiler(apple.MTLDeviceObject{}); err == nil {
		t.Fatal("NewCompiler(zero ID) succeeded")
	}
	var compiler *metal.Compiler
	if _, err := compiler.Compile(sampleKernel, "VectorAdd"); err == nil {
		t.Fatal("nil Compiler.Compile succeeded")
	}
	if err := compiler.Close(); err != nil {
		t.Fatalf("nil Compiler.Close: %v", err)
	}
}

func TestCompilerOwnersAreIndependent(t *testing.T) {
	dev, err := metal.NewDevice()
	if err != nil {
		t.Skipf("Metal device unavailable: %v", err)
	}
	defer dev.Close()

	a, err := metal.NewCompiler(dev.Raw())
	if err != nil {
		t.Fatal(err)
	}
	b, err := metal.NewCompiler(dev.Raw())
	if err != nil {
		a.Close()
		t.Fatal(err)
	}
	defer b.Close()

	if _, err := a.Compile(sampleKernel, "VectorAdd"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Compile(sampleKernel, "VectorAdd"); err != nil {
		t.Fatal(err)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Compile(sampleKernel, "VectorAdd"); err != nil {
		t.Fatalf("second owner after first Close: %v", err)
	}
}
