//go:build darwin

package espresso

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeMinimalReluNet writes a minimal valid Espresso network (single ReLU
// activation layer on a [1, 1, 1, 4] tensor: x -> y) into t.TempDir() and
// returns the path to model.espresso.net.
func writeMinimalReluNet(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	netPath := filepath.Join(dir, "model.espresso.net")
	shapePath := filepath.Join(dir, "model.espresso.shape")

	netJSON := `{
  "storage": "model.espresso.weights",
  "format_version": 200,
  "layers": [
    {
      "name": "relu0",
      "type": "activation",
      "mode": 0,
      "bottom": "x",
      "top": "y",
      "weights": {}
    }
  ]
}
`
	shapeJSON := `{
  "layer_shapes": {
    "x": {
      "k": 1,
      "w": 4,
      "n": 1,
      "h": 1,
      "_rank": 4
    },
    "y": {
      "k": 1,
      "w": 4,
      "n": 1,
      "h": 1,
      "_rank": 4
    }
  }
}
`
	if err := os.WriteFile(netPath, []byte(netJSON), 0o600); err != nil {
		t.Fatalf("write net: %v", err)
	}
	if err := os.WriteFile(shapePath, []byte(shapeJSON), 0o600); err != nil {
		t.Fatalf("write shape: %v", err)
	}
	// Write a non-empty weights file (mmap fails with EINVAL on 0-byte files).
	if err := os.WriteFile(filepath.Join(dir, "model.espresso.weights"), make([]byte, 16), 0o600); err != nil {
		t.Fatalf("write weights: %v", err)
	}
	return netPath
}

func TestOpenPlatforms(t *testing.T) {
	for _, tc := range []struct {
		name     string
		platform Platform
	}{
		{"Auto", PlatformAuto},
		{"CPU", PlatformCPU},
		{"GPU", PlatformGPU},
		{"ANE", PlatformANE},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, err := Open(WithPlatform(tc.platform))
			if err != nil {
				t.Fatalf("Open(%s): %v", tc.name, err)
			}
			// Calling Platform() on a NULL-backed _ctx.__ptr_ SIGSEGVs.
			got := ctx.Platform()
			if got < 0 {
				t.Errorf("Open(%s).Platform() = %d, want >= 0", tc.name, got)
			}
			if err := ctx.Close(); err != nil {
				t.Fatalf("Close(%s): %v", tc.name, err)
			}
			if err := ctx.Close(); err != nil {
				t.Fatalf("second Close(%s): %v", tc.name, err)
			}
		})
	}
}

func TestOpenInvalidPlatformRejected(t *testing.T) {
	ctx, err := Open(WithPlatform(Platform(99999)))
	if err == nil {
		_ = ctx.Close()
		t.Fatal("Open(99999) succeeded, want error (NULL-backed context must be rejected)")
	}
	if !errors.Is(err, ErrFramework) {
		t.Errorf("Open(99999) err = %v, want wrapping ErrFramework", err)
	}
}

func TestOpenCloseLifecycleRepeat(t *testing.T) {
	for i := range 10 {
		ctx, err := Open(WithPlatform(PlatformCPU))
		if err != nil {
			t.Fatalf("iter %d: Open: %v", i, err)
		}
		_ = ctx.Platform()
		if err := ctx.Close(); err != nil {
			t.Fatalf("iter %d: Close: %v", i, err)
		}
	}
}

func TestPlanExecuteSyncRelu(t *testing.T) {
	netPath := writeMinimalReluNet(t)

	for _, tc := range []struct {
		name     string
		platform Platform
	}{
		{"CPU", PlatformCPU},
		{"GPU", PlatformGPU},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := OpenPlan(WithPlatform(tc.platform))
			if err != nil {
				t.Fatalf("OpenPlan(%s): %v", tc.name, err)
			}
			defer plan.Close()

			net, err := plan.AddNetwork(netPath, StorageFP32)
			if err != nil {
				t.Fatalf("AddNetwork: %v", err)
			}
			if err := plan.Build(); err != nil {
				t.Fatalf("Build: %v", err)
			}

			dims, err := net.QueryBlobDimensions("x")
			if err != nil {
				t.Fatalf("QueryBlobDimensions(x): %v", err)
			}
			if dims[0] != 4 {
				t.Errorf("QueryBlobDimensions(x) = %v, want dims[0]=4", dims)
			}

			inBuf, err := net.BindBuffer("x")
			if err != nil {
				t.Fatalf("BindBuffer(x): %v", err)
			}
			outBuf, err := net.BindBuffer("y")
			if err != nil {
				t.Fatalf("BindBuffer(y): %v", err)
			}

			inSlice := inBuf.Float32()
			if len(inSlice) < 4 {
				t.Fatalf("len(inBuf.Float32()) = %d (raw=%+v), want >= 4", len(inSlice), inBuf.raw)
			}
			copy(inSlice, []float32{-2.5, -0.25, 0.0, 3.75})

			if err := plan.ExecuteSync(); err != nil {
				t.Fatalf("ExecuteSync: %v", err)
			}

			outSlice := outBuf.Float32()
			if len(outSlice) < 4 {
				t.Fatalf("len(outBuf.Float32()) = %d, want >= 4", len(outSlice))
			}
			want := []float32{0.0, 0.0, 0.0, 3.75}
			for i, w := range want {
				if math.Abs(float64(outSlice[i]-w)) > 1e-4 {
					t.Errorf("out[%d] = %v, want %v (full=%v)", i, outSlice[i], w, outSlice[:4])
				}
			}
		})
	}
}

func TestPlanErrorInfo(t *testing.T) {
	plan, err := OpenPlan(WithPlatform(PlatformCPU))
	if err != nil {
		t.Fatalf("OpenPlan: %v", err)
	}
	defer plan.Close()

	_, err = plan.AddNetwork("/nonexistent/model.espresso.net", StorageFP32)
	if err == nil {
		t.Fatal("AddNetwork on nonexistent path succeeded, want error")
	}
	t.Logf("AddNetwork error = %v", err)
	if !errors.Is(err, ErrLoad) {
		t.Errorf("AddNetwork err = %v, want wrapping ErrLoad", err)
	}
	phase, status, desc := plan.ErrorInfo()
	t.Logf("ErrorInfo = (phase=%d, status=%d, desc=%q)", phase, status, desc)
	if status == 0 {
		t.Errorf("ErrorInfo status = 0, want non-zero")
	}
	if strings.TrimSpace(desc) == "" {
		t.Errorf("ErrorInfo description is empty")
	}
}

func TestFrameSetGroundTruthAndNilCVPixelBuffer(t *testing.T) {
	f := NewFrame()
	gt := []float32{1, 2, 3, 4}
	if err := f.SetGroundTruth("target", gt, Shape{Batch: 1, Channels: 1, Height: 1, Width: 4}); err != nil {
		t.Fatalf("SetGroundTruth: %v", err)
	}
	if len(f.groundTruth["target"]) != 16 {
		t.Errorf("groundTruth pin len = %d, want 16", len(f.groundTruth["target"]))
	}
	if err := f.SetGroundTruth("short", []float32{1}, Shape{Batch: 1, Channels: 1, Height: 1, Width: 4}); err == nil {
		t.Error("SetGroundTruth with short slice succeeded, want error")
	}
	if err := f.SetInputCVPixelBuffer("img", 0); err == nil {
		t.Error("SetInputCVPixelBuffer(0) succeeded, want error")
	}
}

func TestGuardedUnsupportedABISafe(t *testing.T) {
	// Pass.Run on nil/zero Network must return false instead of panicking on Net().
	p := FuseAddReLU()
	if p.Run(nil) {
		t.Error("Pass.Run(nil) = true, want false")
	}
	if p.Run(&Network{}) {
		t.Error("Pass.Run(&Network{}) = true, want false")
	}

	// ANESurface.AliasingMem / SetAliasingMem must not panic on C++ std::shared_ptr ABI.
	s := NewANESurface()
	defer s.Cleanup()
	if got := s.AliasingMem(); got != nil {
		t.Errorf("AliasingMem() = %v, want nil", got)
	}
	s.SetAliasingMem(nil)
}
