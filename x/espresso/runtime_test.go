//go:build darwin

package espresso

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	pe "github.com/tmc/apple/private/espresso"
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
		wantAny  []int
	}{
		{"Auto", PlatformAuto, []int{int(pe.EspressoPlatformANE), int(pe.EspressoPlatformGPU), int(pe.EspressoPlatformCPU)}},
		{"CPU", PlatformCPU, []int{int(pe.EspressoPlatformCPU)}},
		{"GPU", PlatformGPU, []int{int(pe.EspressoPlatformGPU), int(pe.EspressoPlatformMPS)}},
		{"ANE", PlatformANE, []int{int(pe.EspressoPlatformANE)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, err := Open(WithPlatform(tc.platform))
			if err != nil {
				t.Fatalf("Open(%s): %v", tc.name, err)
			}
			// Calling Platform() on a NULL-backed _ctx.__ptr_ SIGSEGVs.
			got := ctx.Platform()
			if !slices.Contains(tc.wantAny, got) {
				t.Errorf("Open(%s).Platform() = %d, want one of %v", tc.name, got, tc.wantAny)
			}
			if err := ctx.Close(); err != nil {
				t.Fatalf("Close(%s): %v", tc.name, err)
			}
			if gotAfter := ctx.Platform(); gotAfter != 0 {
				t.Errorf("Platform() after Close = %d, want 0", gotAfter)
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

func TestBufferAfterPlanClose(t *testing.T) {
	netPath := writeMinimalReluNet(t)
	plan, err := OpenPlan(WithPlatform(PlatformCPU))
	if err != nil {
		t.Fatalf("OpenPlan: %v", err)
	}
	net, err := plan.AddNetwork(netPath, StorageFP32)
	if err != nil {
		_ = plan.Close()
		t.Fatalf("AddNetwork: %v", err)
	}
	if err := plan.Build(); err != nil {
		_ = plan.Close()
		t.Fatalf("Build: %v", err)
	}
	inBuf, err := net.BindBuffer("x")
	if err != nil {
		_ = plan.Close()
		t.Fatalf("BindBuffer(x): %v", err)
	}
	outBuf, err := net.BindBuffer("y")
	if err != nil {
		_ = plan.Close()
		t.Fatalf("BindBuffer(y): %v", err)
	}
	if inBuf.Float32() == nil || inBuf.Bytes() == nil {
		_ = plan.Close()
		t.Fatal("inBuf slices nil before Plan.Close")
	}

	if err := plan.Close(); err != nil {
		t.Fatalf("Plan.Close: %v", err)
	}
	if got := inBuf.Float32(); got != nil {
		t.Errorf("inBuf.Float32() after Plan.Close = len %d, want nil", len(got))
	}
	if got := inBuf.Bytes(); got != nil {
		t.Errorf("inBuf.Bytes() after Plan.Close = len %d, want nil", len(got))
	}
	if got := outBuf.Float32(); got != nil {
		t.Errorf("outBuf.Float32() after Plan.Close = len %d, want nil", len(got))
	}
	if got := outBuf.Bytes(); got != nil {
		t.Errorf("outBuf.Bytes() after Plan.Close = len %d, want nil", len(got))
	}
}

func TestNetworkEval(t *testing.T) {
	netPath := writeMinimalReluNet(t)

	for _, tc := range []struct {
		name     string
		platform Platform
	}{
		{"CPU", PlatformCPU},
		{"GPU", PlatformGPU},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, err := Open(WithPlatform(tc.platform))
			if err != nil {
				t.Fatalf("Open(%s): %v", tc.name, err)
			}
			defer ctx.Close()

			net, err := ctx.LoadNetworkFromFile(netPath)
			if err != nil {
				t.Fatalf("LoadNetworkFromFile: %v", err)
			}
			defer net.Close()

			if got := net.LayerCount(); got != 1 {
				t.Errorf("LayerCount() = %d, want 1", got)
			}
			if !net.HasLayer("relu0") {
				t.Errorf("HasLayer(relu0) = false, want true (layers=%v)", net.LayerNames())
			}

			shape := Shape{Batch: 1, Channels: 1, Height: 1, Width: 4}
			input := []float32{-2.5, -0.25, 0.0, 3.75}
			want := []float32{0.0, 0.0, 0.0, 3.75}

			f := NewFrame()
			if err := f.SetInput("x", input, shape); err != nil {
				t.Fatalf("SetInput: %v", err)
			}
			if err := net.Eval(f); err != nil {
				t.Fatalf("Eval: %v", err)
			}
			out, err := f.Output("y")
			if err != nil {
				t.Fatalf("Output(y): %v", err)
			}
			if len(out) < len(want) {
				t.Fatalf("len(Output(y)) = %d, want >= %d", len(out), len(want))
			}
			for i, w := range want {
				if math.Abs(float64(out[i]-w)) > 1e-4 {
					t.Errorf("Eval out[%d] = %v, want %v (full=%v)", i, out[i], w, out[:4])
				}
			}

			// Verify EvalAsync as well.
			f2 := NewFrame()
			if err := f2.SetInput("x", []float32{-1.0, 2.0, -3.0, 4.5}, shape); err != nil {
				t.Fatalf("SetInput(f2): %v", err)
			}
			if err := <-net.EvalAsync(f2); err != nil {
				t.Fatalf("EvalAsync: %v", err)
			}
			out2, err := f2.Output("y")
			if err != nil {
				t.Fatalf("Output(y) after EvalAsync: %v", err)
			}
			want2 := []float32{0.0, 2.0, 0.0, 4.5}
			for i, w := range want2 {
				if math.Abs(float64(out2[i]-w)) > 1e-4 {
					t.Errorf("EvalAsync out[%d] = %v, want %v", i, out2[i], w)
				}
			}

			// Verify EvalWithStorage.
			f3 := NewFrame()
			if err := f3.SetInput("x", []float32{1.25, -4.0, 0.5, -0.1}, shape); err != nil {
				t.Fatalf("SetInput(f3): %v", err)
			}
			fs := NewFrameStorage(f3)
			if err := net.EvalWithStorage(fs, EvalOptions{}); err != nil {
				t.Fatalf("EvalWithStorage: %v", err)
			}
			out3, err := f3.Output("y")
			if err != nil {
				t.Fatalf("Output(y) after EvalWithStorage: %v", err)
			}
			want3 := []float32{1.25, 0.0, 0.5, 0.0}
			for i, w := range want3 {
				if math.Abs(float64(out3[i]-w)) > 1e-4 {
					t.Errorf("EvalWithStorage out[%d] = %v, want %v", i, out3[i], w)
				}
			}

			// Closed network must return ErrClosed.
			if err := net.Close(); err != nil {
				t.Fatalf("Close: %v", err)
			}
			if err := net.Eval(f); !errors.Is(err, ErrClosed) {
				t.Errorf("Eval after Close = %v, want ErrClosed", err)
			}
		})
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

	// Verify the ObjC EspressoDataFrame actually stored the ground truth attachment.
	names := nsArrayToStrings(f.df.GroundTruthAttachmentNames())
	if !slices.Contains(names, "target") {
		t.Errorf("GroundTruthAttachmentNames() = %v, want to contain %q", names, "target")
	}
	att := f.df.GetGroundTruthAttachment(objectivec.Object{ID: objc.String("target")})
	if att == nil || att.GetID() == 0 {
		t.Fatal("GetGroundTruthAttachment(target) returned nil")
	}
	dfa := pe.EspressoDataFrameAttachmentFromID(att.GetID())
	if got := dfa.Size(); got != 16 {
		t.Errorf("ground truth attachment Size() = %d, want 16", got)
	}
	ptr := dfa.RawPointer()
	if ptr == nil {
		t.Fatal("ground truth attachment RawPointer() is nil")
	}
	gotVals := unsafe.Slice((*float32)(ptr), 4)
	for i, w := range gt {
		if gotVals[i] != w {
			t.Errorf("ground truth[%d] = %v, want %v", i, gotVals[i], w)
		}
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
