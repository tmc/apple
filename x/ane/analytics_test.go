//go:build darwin

package ane

import (
	"context"
	"encoding/binary"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/tmc/apple/foundation"
	pe "github.com/tmc/apple/private/espresso"
)

func TestParseAnalyticsEmptyBuffer(t *testing.T) {
	if _, err := ParseAnalytics(nil); err == nil {
		t.Fatal("ParseAnalytics(nil) = nil error, want error")
	}
	if _, err := ParseAnalytics([]byte{}); err == nil {
		t.Fatal("ParseAnalytics([]) = nil error, want error")
	}
}

func TestParseAnalyticsUsesInputBuffer(t *testing.T) {
	// A 1-byte buffer is too small for the 48-byte _AnalyticsProcedureInfo header.
	if _, err := ParseAnalytics([]byte{0xff}); err == nil {
		t.Fatal("ParseAnalytics(tiny) = nil error, want error")
	}

	// A 128-byte zeroed buffer is a valid empty analytics buffer (0 groups, 0 metrics).
	buf := make([]byte, 128)
	a, err := ParseAnalytics(buf)
	if err != nil {
		t.Fatalf("ParseAnalytics: %v", err)
	}
	defer a.Close()
	if got := a.BufferSize(); got != len(buf) {
		t.Errorf("BufferSize() = %d, want %d", got, len(buf))
	}
	if !a.Populate() {
		t.Errorf("Populate() on zeroed buffer = false, want true")
	}
	if groups := a.Groups(); len(groups) != 0 {
		t.Errorf("Groups() on zeroed buffer = %v, want empty", groups)
	}

	// Close is idempotent and clears the handle.
	if err := a.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := a.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if a.Populate() {
		t.Errorf("Populate() after Close = true, want false")
	}
	if got := a.BufferSize(); got != 0 {
		t.Errorf("BufferSize() after Close = %d, want 0", got)
	}
}

func TestParseAnalyticsValidBinaryBuffer(t *testing.T) {
	// Construct a minimal valid _ANECompilerAnalytics binary buffer:
	//   [0..48)     _AnalyticsProcedureInfo (1 group, 0 proc metrics)
	//   [48..56)    group offset table -> [56]
	//   [56..88)    _AnalyticsGroupInfo (1 layer, 0 tasks)
	//   [88..96)    layer offset table -> [96]
	//   [96..228)   _AnalyticsLayerInfo (name="relu0", weight=2.5)
	buf := make([]byte, 256)
	binary.LittleEndian.PutUint32(buf[0x10:0x14], 1)  // groupCount = 1
	binary.LittleEndian.PutUint64(buf[0x18:0x20], 48) // groupTableOff = 48
	binary.LittleEndian.PutUint64(buf[48:56], 56)     // group[0] at 56

	binary.LittleEndian.PutUint32(buf[56:60], 1)  // layerCount = 1
	binary.LittleEndian.PutUint64(buf[64:72], 88) // layerTableOff = 88
	binary.LittleEndian.PutUint64(buf[88:96], 96) // layer[0] at 96

	copy(buf[96:160], "relu0\x00")
	binary.LittleEndian.PutUint32(buf[96+128:96+132], math.Float32bits(2.5))

	a, err := ParseAnalytics(buf)
	if err != nil {
		t.Fatalf("ParseAnalytics(valid): %v", err)
	}
	defer a.Close()

	if !a.Populate() {
		t.Fatal("Populate() = false, want true")
	}
	groups := a.Groups()
	if len(groups) != 1 {
		t.Fatalf("len(Groups()) = %d, want 1", len(groups))
	}
	if len(groups[0].Layers) != 1 {
		t.Fatalf("len(Layers) = %d, want 1", len(groups[0].Layers))
	}
	if got := groups[0].Layers[0].Name; got != "relu0" {
		t.Errorf("Layer.Name = %q, want %q", got, "relu0")
	}
	if got := groups[0].Layers[0].Weight; math.Abs(got-2.5) > 1e-6 {
		t.Errorf("Layer.Weight = %v, want 2.5", got)
	}
}

func TestParseAnalyticsMalformedBuffersSubprocess(t *testing.T) {
	if os.Getenv("ANE_TEST_ANALYTICS_FUZZ_CHILD") == "1" {
		rng := rand.New(rand.NewSource(42))
		// 500 random/corrupted payloads covering <48 and >=48 bytes.
		for i := range 500 {
			size := 1 + rng.Intn(256)
			if i >= 50 {
				size = 48 + rng.Intn(256)
			}
			buf := make([]byte, size)
			rng.Read(buf)
			a, err := ParseAnalytics(buf)
			if err == nil {
				_ = a.Populate()
				_ = a.Groups()
				_ = a.Close()
			}
		}

		// Targeted edge cases: wrapping offsets, huge counts, unterminated
		// layer name, truncated 0x0f string payload.
		edgeCases := [][]byte{
			// Huge groupCount with small buffer
			func() []byte {
				b := make([]byte, 64)
				binary.LittleEndian.PutUint32(b[0x10:0x14], 0xffffffff)
				return b
			}(),
			// Wrapping groupTableOff
			func() []byte {
				b := make([]byte, 64)
				binary.LittleEndian.PutUint32(b[0x10:0x14], 1)
				binary.LittleEndian.PutUint64(b[0x18:0x20], math.MaxUint64-4)
				return b
			}(),
			// Unterminated 64-byte layer name
			func() []byte {
				b := make([]byte, 256)
				binary.LittleEndian.PutUint32(b[0x10:0x14], 1)
				binary.LittleEndian.PutUint64(b[0x18:0x20], 48)
				binary.LittleEndian.PutUint64(b[48:56], 56)
				binary.LittleEndian.PutUint32(b[56:60], 1)
				binary.LittleEndian.PutUint64(b[64:72], 88)
				binary.LittleEndian.PutUint64(b[88:96], 96)
				for i := 96; i < 160; i++ {
					b[i] = 'A'
				}
				return b
			}(),
			// Truncated 0x0f string data
			func() []byte {
				b := make([]byte, 80)
				binary.LittleEndian.PutUint32(b[0x20:0x24], 1)
				binary.LittleEndian.PutUint64(b[0x28:0x30], 48)
				binary.LittleEndian.PutUint64(b[48:56], 56)
				binary.LittleEndian.PutUint32(b[56:60], 0x0f)
				binary.LittleEndian.PutUint32(b[60:64], 4096)
				return b
			}(),
		}
		for i, buf := range edgeCases {
			if a, err := ParseAnalytics(buf); err == nil {
				_ = a.Close()
				t.Fatalf("edgeCase[%d] unexpectedly succeeded", i)
			}
		}
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestParseAnalyticsMalformedBuffersSubprocess$", "-test.v")
	cmd.Env = append(os.Environ(), "ANE_TEST_ANALYTICS_FUZZ_CHILD=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("malformed analytics subprocess failed (crash/SIGSEGV?): %v\n%s", err, out)
	}
}

func TestAnalyticsGroupsProcedureHierarchy(t *testing.T) {
	if err := EnsureEspressoLoaded(); err != nil {
		t.Fatalf("EnsureEspressoLoaded: %v", err)
	}

	layer := pe.NewANEAnalyticsLayerWithNameWeight(
		foundation.NewStringWithString("conv0"),
		foundation.GetNSNumberClass().NumberWithDouble(1.5),
	)
	if layer.GetID() == 0 {
		t.Fatal("failed to construct _ANEAnalyticsLayer")
	}
	defer layer.Release()

	layers := foundation.NewNSMutableArray()
	defer layers.Release()
	layers.AddObject(layer)

	tasks := foundation.NewNSMutableArray()
	defer tasks.Release()

	grp := pe.NewANEAnalyticsGroupWithIDLayersTasks(
		foundation.GetNSNumberClass().NumberWithInt(7),
		layers,
		tasks,
	)
	if grp.GetID() == 0 {
		t.Fatal("failed to construct _ANEAnalyticsGroup")
	}
	defer grp.Release()

	grps := foundation.NewNSMutableArray()
	defer grps.Release()
	grps.AddObject(grp)

	metrics := foundation.NewNSMutableDictionary()
	defer metrics.Release()

	proc := pe.NewANEAnalyticsProcedureWithGroupsProcedureMetricsIndentifier(
		grps,
		metrics,
		foundation.NewStringWithString("main"),
	)
	if proc.GetID() == 0 {
		t.Fatal("failed to construct _ANEAnalyticsProcedure")
	}
	defer proc.Release()

	procs := foundation.NewNSMutableArray()
	defer procs.Release()
	procs.AddObject(proc)

	raw := pe.NewANECompilerAnalyticsWithBuffer(foundation.NewDataFromBytes(make([]byte, 64)))
	if raw.GetID() == 0 {
		t.Fatal("failed to allocate _ANECompilerAnalytics")
	}
	defer raw.Release()
	raw.SetProcedureAnalytics(procs)

	a := ParseAnalyticsFromObj(raw)
	got := a.Groups()
	if len(got) != 1 {
		t.Fatalf("len(Groups()) = %d, want 1", len(got))
	}
	if got[0].GroupID != 7 {
		t.Errorf("GroupID = %d, want 7", got[0].GroupID)
	}
	if len(got[0].Layers) != 1 {
		t.Fatalf("len(Layers) = %d, want 1", len(got[0].Layers))
	}
	if got[0].Layers[0].Name != "conv0" {
		t.Errorf("Layer.Name = %q, want %q", got[0].Layers[0].Name, "conv0")
	}
	if math.Abs(got[0].Layers[0].Weight-1.5) > 1e-6 {
		t.Errorf("Layer.Weight = %v, want 1.5", got[0].Layers[0].Weight)
	}
}
