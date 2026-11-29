//go:build darwin

package metalcache

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
)

const testMSL = `
#include <metal_stdlib>
using namespace metal;
kernel void add_one(device const float *in [[buffer(0)]],
                    device float *out [[buffer(1)]],
                    uint id [[thread_position_in_grid]]) {
    out[id] = in[id] + 1.0f;
}
`

const testMSLMutated = `
#include <metal_stdlib>
using namespace metal;
kernel void add_one(device const float *in [[buffer(0)]],
                    device float *out [[buffer(1)]],
                    uint id [[thread_position_in_grid]]) {
    out[id] = in[id] + 2.0f;
}
`

func requireMetalDevice(t *testing.T) metal.MTLDevice {
	t.Helper()
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}
	return dev
}

func makeComputeDesc(t *testing.T, dev metal.MTLDevice, src, fnName string) (metal.MTLComputePipelineDescriptor, func()) {
	t.Helper()
	lib, err := dev.NewLibraryWithSourceOptionsError(src, nil)
	if err != nil {
		t.Fatalf("compile library: %v", err)
	}
	fn := lib.NewFunctionWithName(fnName)
	if fn == nil || fn.GetID() == 0 {
		objectivec.ObjectFromID(lib.GetID()).Release()
		t.Fatalf("function %q not found", fnName)
	}
	desc := metal.NewMTLComputePipelineDescriptor()
	desc.SetComputeFunction(fn)
	cleanup := func() {
		desc.Release()
		objectivec.ObjectFromID(fn.GetID()).Release()
		objectivec.ObjectFromID(lib.GetID()).Release()
	}
	return desc, cleanup
}

func TestCacheKey(t *testing.T) {
	dev := requireMetalDevice(t)

	if _, err := CacheKey(nil, testMSL, KeyOptions{}); err == nil {
		t.Fatal("CacheKey(nil, ...) succeeded; want error")
	}

	base, err := CacheKey(dev, testMSL, KeyOptions{
		Label:     "bench",
		Constants: map[string]string{"A": "1", "B": "2"},
		Extra:     []string{"fast-math"},
	})
	if err != nil {
		t.Fatalf("CacheKey base: %v", err)
	}
	if !base.Valid() || len(base.Digest) != 64 || len(base.Short()) != 16 {
		t.Fatalf("unexpected key format: %+v", base)
	}
	if base.GPUName == "" || base.OSBuild == "" || len(base.SourceSHA256) != 64 {
		t.Fatalf("incomplete key metadata: %+v", base)
	}

	// Deterministic across map iteration order.
	same, err := CacheKey(dev, testMSL, KeyOptions{
		Label:     "bench",
		Constants: map[string]string{"B": "2", "A": "1"},
		Extra:     []string{"fast-math"},
	})
	if err != nil {
		t.Fatalf("CacheKey same: %v", err)
	}
	if same.Digest != base.Digest {
		t.Fatalf("digest not deterministic: got %s, want %s", same.Digest, base.Digest)
	}

	cases := []struct {
		name string
		src  string
		opts KeyOptions
	}{
		{
			name: "mutated MSL",
			src:  testMSLMutated,
			opts: KeyOptions{Label: "bench", Constants: map[string]string{"A": "1", "B": "2"}, Extra: []string{"fast-math"}},
		},
		{
			name: "different label",
			src:  testMSL,
			opts: KeyOptions{Label: "other", Constants: map[string]string{"A": "1", "B": "2"}, Extra: []string{"fast-math"}},
		},
		{
			name: "different constant value",
			src:  testMSL,
			opts: KeyOptions{Label: "bench", Constants: map[string]string{"A": "9", "B": "2"}, Extra: []string{"fast-math"}},
		},
		{
			name: "different extra",
			src:  testMSL,
			opts: KeyOptions{Label: "bench", Constants: map[string]string{"A": "1", "B": "2"}, Extra: []string{"no-fast-math"}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CacheKey(dev, tc.src, tc.opts)
			if err != nil {
				t.Fatalf("CacheKey: %v", err)
			}
			if got.Digest == base.Digest {
				t.Fatalf("expected distinct digest for %s, got identical %s", tc.name, got.Digest)
			}
		})
	}
}

func TestArchiveRoundTripAndInvalidation(t *testing.T) {
	dev := requireMetalDevice(t)
	dir := t.TempDir()

	key, err := CacheKey(dev, testMSL, KeyOptions{Label: "roundtrip"})
	if err != nil {
		t.Fatalf("CacheKey: %v", err)
	}

	desc, cleanup := makeComputeDesc(t, dev, testMSL, "add_one")
	defer cleanup()

	// Cold open -> add -> serialize.
	cold, err := Open(dev, dir, key)
	if err != nil {
		t.Fatalf("Open cold: %v", err)
	}
	if cold.Loaded() || cold.Invalidated() {
		t.Fatalf("cold archive flags: loaded=%v invalidated=%v, want false/false", cold.Loaded(), cold.Invalidated())
	}
	if err := cold.AddComputePipeline(desc); err != nil {
		t.Fatalf("AddComputePipeline: %v", err)
	}
	if err := cold.Serialize(); err != nil {
		t.Fatalf("Serialize: %v", err)
	}
	if err := cold.Close(); err != nil {
		t.Fatalf("Close cold: %v", err)
	}
	// Closing twice is a no-op; using after close returns ErrClosed.
	if err := cold.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if err := cold.Serialize(); !errors.Is(err, ErrClosed) {
		t.Fatalf("Serialize after Close = %v, want ErrClosed", err)
	}

	// Verify no leftover temp files in dir.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("leftover temp file in cache dir: %s", e.Name())
		}
	}

	// Warm reopen -> strict hit from binary archive.
	warm, err := Open(dev, dir, key)
	if err != nil {
		t.Fatalf("Open warm: %v", err)
	}
	defer warm.Close()
	if !warm.Loaded() || warm.Invalidated() {
		t.Fatalf("warm archive flags: loaded=%v invalidated=%v, want true/false", warm.Loaded(), warm.Invalidated())
	}
	pso, err := warm.NewComputePipelineStrict(desc)
	if err != nil {
		t.Fatalf("NewComputePipelineStrict: %v", err)
	}
	objectivec.ObjectFromID(pso.GetID()).Release()

	// Mutated MSL -> automatic invalidation.
	mutKey, err := CacheKey(dev, testMSLMutated, KeyOptions{Label: "roundtrip"})
	if err != nil {
		t.Fatalf("CacheKey mutated: %v", err)
	}
	inv, err := Open(dev, dir, mutKey)
	if err != nil {
		t.Fatalf("Open mutated: %v", err)
	}
	defer inv.Close()
	if inv.Loaded() || !inv.Invalidated() {
		t.Fatalf("mutated archive flags: loaded=%v invalidated=%v, want false/true", inv.Loaded(), inv.Invalidated())
	}
	// Strict lookup on fresh invalidated archive must fail (cache miss).
	if _, err := inv.NewComputePipelineStrict(desc); err == nil {
		t.Fatal("NewComputePipelineStrict succeeded on fresh invalidated archive; want miss error")
	}
}

func TestArchiveCorruptRecovery(t *testing.T) {
	dev := requireMetalDevice(t)
	dir := t.TempDir()

	key, err := CacheKey(dev, testMSL, KeyOptions{Label: "corrupt"})
	if err != nil {
		t.Fatalf("CacheKey: %v", err)
	}

	// Write corrupt archive bytes with matching metadata.
	archPath := filepath.Join(dir, "corrupt.metallib")
	metaPath := filepath.Join(dir, "corrupt.meta.json")
	if err := os.WriteFile(archPath, []byte("not-a-valid-metallib"), 0o600); err != nil {
		t.Fatalf("write corrupt archive: %v", err)
	}
	if err := writeMetaAtomic(dir, metaPath, key); err != nil {
		t.Fatalf("write meta: %v", err)
	}

	a, err := Open(dev, dir, key)
	if err != nil {
		t.Fatalf("Open corrupt: %v", err)
	}
	defer a.Close()
	if a.Loaded() || !a.Invalidated() {
		t.Fatalf("corrupt recovery flags: loaded=%v invalidated=%v, want false/true", a.Loaded(), a.Invalidated())
	}
}

func TestMetal4ArchiveRoundTrip(t *testing.T) {
	dev := requireMetalDevice(t)
	if !SupportsMetal4(dev) {
		t.Skip("device does not support Metal 4")
	}

	dir := t.TempDir()
	key, err := CacheKey(dev, testMSL, KeyOptions{Label: "m4"})
	if err != nil {
		t.Fatalf("CacheKey: %v", err)
	}

	cold, err := OpenMetal4(dev, dir, key)
	if err != nil {
		t.Fatalf("OpenMetal4 cold: %v", err)
	}
	if cold.Loaded() || cold.Invalidated() {
		t.Fatalf("Metal 4 cold flags: loaded=%v invalidated=%v, want false/false", cold.Loaded(), cold.Invalidated())
	}

	libDesc := metal.NewMTL4LibraryDescriptor()
	defer libDesc.Release()
	libDesc.SetSource(testMSL)
	lib, err := cold.Compiler().NewLibraryWithDescriptorError(libDesc)
	if err != nil {
		cold.Close()
		t.Fatalf("Metal 4 compile library: %v", err)
	}
	defer objectivec.ObjectFromID(lib.GetID()).Release()

	fnDesc := metal.NewMTL4LibraryFunctionDescriptor()
	defer fnDesc.Release()
	fnDesc.SetLibrary(lib)
	fnDesc.SetName("add_one")

	pipeDesc := metal.NewMTL4ComputePipelineDescriptor()
	defer pipeDesc.Release()
	pipeDesc.SetComputeFunctionDescriptor(fnDesc)

	pso, err := cold.NewComputePipeline(pipeDesc)
	if err != nil {
		cold.Close()
		t.Fatalf("Metal 4 cold NewComputePipeline: %v", err)
	}
	objectivec.ObjectFromID(pso.GetID()).Release()

	if err := cold.Serialize(); err != nil {
		cold.Close()
		t.Fatalf("Metal 4 Serialize: %v", err)
	}
	cold.Close()

	// Reopen warm and instantiate strictly from the serialized MTL4Archive.
	warm, err := OpenMetal4(dev, dir, key)
	if err != nil {
		t.Fatalf("OpenMetal4 warm: %v", err)
	}
	defer warm.Close()
	if !warm.Loaded() || warm.Invalidated() {
		t.Fatalf("Metal 4 warm flags: loaded=%v invalidated=%v, want true/false", warm.Loaded(), warm.Invalidated())
	}

	psoWarm, err := warm.NewComputePipelineFromArchive(pipeDesc)
	if err != nil {
		t.Fatalf("Metal 4 NewComputePipelineFromArchive: %v", err)
	}
	objectivec.ObjectFromID(psoWarm.GetID()).Release()

	// Mutated key invalidates Metal 4 archive.
	mutKey, err := CacheKey(dev, testMSLMutated, KeyOptions{Label: "m4"})
	if err != nil {
		t.Fatalf("CacheKey mutated: %v", err)
	}
	inv, err := OpenMetal4(dev, dir, mutKey)
	if err != nil {
		t.Fatalf("OpenMetal4 mutated: %v", err)
	}
	defer inv.Close()
	if inv.Loaded() || !inv.Invalidated() {
		t.Fatalf("Metal 4 mutated flags: loaded=%v invalidated=%v, want false/true", inv.Loaded(), inv.Invalidated())
	}
}
