//go:build !darwin

package ane

import (
	"errors"
	"math"
	"testing"
)

func TestNonDarwinGracefulDegradation(t *testing.T) {
	if _, err := Probe(); !errors.Is(err, ErrNoANE) {
		t.Errorf("Probe: got %v, want ErrNoANE", err)
	}
	if _, err := Open(); !errors.Is(err, ErrNoANE) {
		t.Errorf("Open: got %v, want ErrNoANE", err)
	}
	if err := EnsureANELoaded(); !errors.Is(err, ErrNoANE) {
		t.Errorf("EnsureANELoaded: got %v, want ErrNoANE", err)
	}
	if err := EnsureCoreMLLoaded(); !errors.Is(err, ErrNoANE) {
		t.Errorf("EnsureCoreMLLoaded: got %v, want ErrNoANE", err)
	}
	if err := EnsureEspressoLoaded(); !errors.Is(err, ErrNoANE) {
		t.Errorf("EnsureEspressoLoaded: got %v, want ErrNoANE", err)
	}
	if name, cls := FirstClass("_ANEClient"); name != "" || cls != 0 {
		t.Errorf("FirstClass: got (%q, %d), want (\"\", 0)", name, cls)
	}

	var c Client
	if _, err := c.Compile(CompileOptions{}); !errors.Is(err, ErrNoANE) {
		t.Errorf("Client.Compile: got %v, want ErrNoANE", err)
	}
	if _, err := c.BeginRealTimeTask(); !errors.Is(err, ErrNoANE) {
		t.Errorf("Client.BeginRealTimeTask: got %v, want ErrNoANE", err)
	}
	if err := c.Close(); err != nil {
		t.Errorf("Client.Close: got %v, want nil", err)
	}

	var m Model
	if err := m.Eval(); !errors.Is(err, ErrNoANE) {
		t.Errorf("Model.Eval: got %v, want ErrNoANE", err)
	}
	if err := <-m.EvalAsync(); !errors.Is(err, ErrNoANE) {
		t.Errorf("Model.EvalAsync: got %v, want ErrNoANE", err)
	}
	var cbErr error
	m.EvalAsyncWithCallback(func(err error) { cbErr = err })
	if !errors.Is(cbErr, ErrNoANE) {
		t.Errorf("Model.EvalAsyncWithCallback: got %v, want ErrNoANE", cbErr)
	}
	if err := ShareSurface(&m, 0, &m, 0); !errors.Is(err, ErrNoANE) {
		t.Errorf("ShareSurface: got %v, want ErrNoANE", err)
	}
	if err := m.PrepareChain(nil); !errors.Is(err, ErrNoANE) {
		t.Errorf("Model.PrepareChain: got %v, want ErrNoANE", err)
	}
	if _, err := ConnectDaemon(); !errors.Is(err, ErrNoANE) {
		t.Errorf("ConnectDaemon: got %v, want ErrNoANE", err)
	}
	if _, err := NewMultiSurfaceEvalPlan(&m, nil, nil, DefaultMultiSurfaceEvalPlanConfig()); !errors.Is(err, ErrNoANE) {
		t.Errorf("NewMultiSurfaceEvalPlan: got %v, want ErrNoANE", err)
	}
	if _, err := NewIOSurfaceFloat32(4); !errors.Is(err, ErrNoANE) {
		t.Errorf("NewIOSurfaceFloat32: got %v, want ErrNoANE", err)
	}
	if _, err := NewIOSurfaceTensor([]int{1, 4}); !errors.Is(err, ErrNoANE) {
		t.Errorf("NewIOSurfaceTensor: got %v, want ErrNoANE", err)
	}
	if _, err := NewPipelinedIO(&m); !errors.Is(err, ErrNoANE) {
		t.Errorf("NewPipelinedIO: got %v, want ErrNoANE", err)
	}
	if _, err := NewPlanarScatterPipeline(nil); !errors.Is(err, ErrNoANE) {
		t.Errorf("NewPlanarScatterPipeline: got %v, want ErrNoANE", err)
	}
	if _, err := ParseAnalytics(nil); !errors.Is(err, ErrNoANE) {
		t.Errorf("ParseAnalytics: got %v, want ErrNoANE", err)
	}
	if err := WithMultiArrayBytes(nil, nil); !errors.Is(err, ErrNoANE) {
		t.Errorf("WithMultiArrayBytes: got %v, want ErrNoANE", err)
	}
}

func TestNonDarwinFP16RoundTrip(t *testing.T) {
	for _, want := range []float32{0, 1, -1, 0.5, -2.5, 65504} {
		h := Float32ToFP16(want)
		got := FP16ToFloat32(h)
		if got != want {
			t.Errorf("FP16 round-trip(%v): bits=0x%04x got %v", want, h, got)
		}
	}
	if !math.IsNaN(float64(FP16ToFloat32(Float32ToFP16(float32(math.NaN()))))) {
		t.Errorf("FP16 round-trip(NaN): expected NaN")
	}
}
