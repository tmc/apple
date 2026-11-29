//go:build darwin

package ane_test

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/ane/mil"
	"github.com/tmc/apple/x/coremlcompiler"
	"github.com/tmc/apple/x/coremlcompiler/nnproto"
)

func compileScalePackageModel(t *testing.T, client *ane.Client, channels, spatial int) *ane.Model {
	t.Helper()
	weights := make([]float32, channels*channels)
	for c := 0; c < channels; c++ {
		weights[c*channels+c] = 2.0
	}
	conv, err := nnproto.Conv1x1("scale2", "x", "out", channels, channels, weights)
	if err != nil {
		t.Fatalf("nnproto.Conv1x1: %v", err)
	}
	m := nnproto.Model{
		Inputs:  []nnproto.Feature{{Name: "x", Shape: []int64{int64(channels), 1, int64(spatial)}}},
		Outputs: []nnproto.Feature{{Name: "out", Shape: []int64{int64(channels), 1, int64(spatial)}}},
		Layers:  []nnproto.Layer{conv},
	}
	protoBytes, err := m.Encode()
	if err != nil {
		t.Fatalf("nnproto encode: %v", err)
	}
	mlmodelPath := filepath.Join(t.TempDir(), "scale2.mlmodel")
	if err := os.WriteFile(mlmodelPath, protoBytes, 0o644); err != nil {
		t.Fatalf("write mlmodel: %v", err)
	}
	modelcPath, err := coremlcompiler.CompileMLModelAtURL(mlmodelPath)
	if err != nil {
		t.Fatalf("CompileMLModelAtURL: %v", err)
	}
	compiled, err := client.Compile(ane.CompileOptions{
		ModelType:   ane.ModelTypePackage,
		PackagePath: modelcPath,
	})
	if err != nil {
		t.Fatalf("client.Compile(ModelTypePackage): %v", err)
	}
	return compiled
}

func writeReadInputOutput(t *testing.T, m *ane.Model, in []float32) []float32 {
	t.Helper()
	out := make([]float32, len(in))
	if m.InputLayout(0).ElemSize == 2 {
		if err := m.ReadOutputFP16(0, out); err != nil {
			t.Fatalf("ReadOutputFP16: %v", err)
		}
	} else {
		if err := m.ReadOutputF32(0, out); err != nil {
			t.Fatalf("ReadOutputF32: %v", err)
		}
	}
	return out
}

func writeModelInput(t *testing.T, m *ane.Model, in []float32) {
	t.Helper()
	if m.InputLayout(0).ElemSize == 2 {
		if err := m.WriteInputFP16(0, in); err != nil {
			t.Fatalf("WriteInputFP16: %v", err)
		}
	} else {
		if err := m.WriteInputF32(0, in); err != nil {
			t.Fatalf("WriteInputF32: %v", err)
		}
	}
}

// TestSharedEventEvalWithCompletionHandler is a regression test for the macOS
// 26.6.2 (25G83) crash where _ANEProgramForEvaluation dereferenced a NULL
// completionHandler block pointer on shared-event ANERequests.
func TestSharedEventEvalWithCompletionHandler(t *testing.T) {
	client, err := ane.Open()
	if errors.Is(err, ane.ErrNoANE) {
		t.Skip("no ANE available")
	}
	if err != nil {
		t.Fatalf("ane.Open: %v", err)
	}
	defer client.Close()

	const (
		channels = 4
		spatial  = 16
	)
	m := compileScalePackageModel(t, client, channels, spatial)
	defer m.Close()

	ev, err := ane.NewSharedEvent()
	if err != nil {
		t.Fatalf("NewSharedEvent: %v", err)
	}
	defer ev.Close()

	in := make([]float32, channels*spatial)
	cfg := ane.SharedEventEvalOptions{
		DisableIOFencesUseSharedEvents: true,
	}

	t.Run("EvalWithSignal", func(t *testing.T) {
		for i := range in {
			in[i] = float32((i % 16) + 1)
		}
		writeModelInput(t, m, in)

		if err := m.EvalWithSignal(ev, 1, cfg); err != nil {
			t.Fatalf("EvalWithSignal: %v", err)
		}
		if !ev.Wait(1, 2*time.Second) {
			t.Fatalf("timed out waiting for shared event value 1 (got %d)", ev.SignaledValue())
		}
		out := writeReadInputOutput(t, m, in)
		for i, got := range out {
			want := 2 * in[i]
			if math.Abs(float64(got-want)) > 0.1 {
				t.Fatalf("out[%d] = %v, want %v", i, got, want)
			}
		}
	})

	t.Run("EvalBidirectionalEvents", func(t *testing.T) {
		val := ev.SignaledValue()
		for iter := range 5 {
			for i := range in {
				in[i] = float32((i%16)+1) + float32(iter)
			}
			writeModelInput(t, m, in)

			waitVal := val + 1
			sigVal := val + 2
			val = sigVal

			// Signal waitVal from CPU before ANE waits on it.
			ev.Signal(waitVal)
			if err := m.EvalBidirectionalEvents(ev, waitVal, ev, sigVal, cfg); err != nil {
				t.Fatalf("iter %d: EvalBidirectionalEvents: %v", iter, err)
			}
			if !ev.Wait(sigVal, 2*time.Second) {
				t.Fatalf("iter %d: timed out waiting for signal %d (got %d)", iter, sigVal, ev.SignaledValue())
			}
			out := writeReadInputOutput(t, m, in)
			for i, got := range out {
				want := 2 * in[i]
				if math.Abs(float64(got-want)) > 0.1 {
					t.Fatalf("iter %d: out[%d] = %v, want %v", iter, i, got, want)
				}
			}
		}
	})

	t.Run("MILReturnsErrSharedEventRequiresPackage", func(t *testing.T) {
		milText := mil.GenIdentity(1, 1)
		blob, err := mil.BuildIdentityWeightBlob(1)
		if err != nil {
			t.Fatalf("BuildIdentityWeightBlob: %v", err)
		}
		milModel, err := client.Compile(ane.CompileOptions{
			ModelType:  ane.ModelTypeMIL,
			MILText:    []byte(milText),
			WeightBlob: blob,
		})
		if err != nil {
			t.Fatalf("compile MIL: %v", err)
		}
		defer milModel.Close()

		err = milModel.EvalWithSignal(ev, 999, cfg)
		if !errors.Is(err, ane.ErrSharedEventRequiresPackage) {
			t.Fatalf("EvalWithSignal on MIL = %v, want ErrSharedEventRequiresPackage", err)
		}
	})
}
