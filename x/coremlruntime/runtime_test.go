//go:build darwin

package coremlruntime_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/ane/mil"
	"github.com/tmc/apple/x/coremlcompiler"
	"github.com/tmc/apple/x/coremlconfig"
	"github.com/tmc/apple/x/coremlruntime"
)

func TestZeroValueGuards(t *testing.T) {
	t.Run("PixelBufferPool", func(t *testing.T) {
		var p coremlruntime.PixelBufferPool
		if p.Cache() != nil {
			t.Errorf("zero PixelBufferPool.Cache() = %v, want nil", p.Cache())
		}
		if _, err := p.CreatePixelBuffer(corefoundation.CGSize{Width: 4, Height: 4}, 0); err == nil {
			t.Error("zero PixelBufferPool.CreatePixelBuffer() = nil error, want error")
		}
	})

	t.Run("InputPortBinder", func(t *testing.T) {
		var b coremlruntime.InputPortBinder
		b.SetPixelBufferPool(coremlruntime.PixelBufferPool{})
		b.Reset()
		if err := b.CopyFeatureValue(coreml.MLFeatureValue{}); err == nil {
			t.Error("zero InputPortBinder.CopyFeatureValue() = nil error, want error")
		}
		if err := b.BindMemoryObject(coreml.MLFeatureValue{}); err == nil {
			t.Error("zero InputPortBinder.BindMemoryObject() = nil error, want error")
		}
		if reusable, direct := b.ReusableForFeatureValue(coreml.MLFeatureValue{}); reusable || direct {
			t.Errorf("zero InputPortBinder.ReusableForFeatureValue() = (%v, %v), want (false, false)", reusable, direct)
		}
	})

	t.Run("OutputPortBinder", func(t *testing.T) {
		var b coremlruntime.OutputPortBinder
		b.SetPixelBufferPool(coremlruntime.PixelBufferPool{})
		b.SetOutputBacking(nil)
		b.Reset()
		if err := b.Bind(); err == nil {
			t.Error("zero OutputPortBinder.Bind() = nil error, want error")
		}
		if err := b.DirectlyBindOutputBacking(nil); err == nil {
			t.Error("zero OutputPortBinder.DirectlyBindOutputBacking() = nil error, want error")
		}
		if _, err := b.MakeFeatureValue(); err == nil {
			t.Error("zero OutputPortBinder.MakeFeatureValue() = nil error, want error")
		}
		if _, err := b.MakeFeatureValueFromOutputBacking(nil); err == nil {
			t.Error("zero OutputPortBinder.MakeFeatureValueFromOutputBacking() = nil error, want error")
		}
		if reusable, direct := b.ReusableForOutputBacking(nil); reusable || direct {
			t.Errorf("zero OutputPortBinder.ReusableForOutputBacking() = (%v, %v), want (false, false)", reusable, direct)
		}
	})

	t.Run("OutputBackingsVerifier", func(t *testing.T) {
		var v coremlruntime.OutputBackingsVerifier
		if err := v.VerifyOutputBackings(nil, false); err == nil {
			t.Error("zero OutputBackingsVerifier.VerifyOutputBackings() = nil error, want error")
		}
		if err := v.VerifyOutputBacking(nil, nil); err == nil {
			t.Error("zero OutputBackingsVerifier.VerifyOutputBacking() = nil error, want error")
		}
		if err := v.VerifyPixelBufferOutputBacking(0, nil); err == nil {
			t.Error("zero OutputBackingsVerifier.VerifyPixelBufferOutputBacking() = nil error, want error")
		}
	})

	t.Run("ModelNilAndZero", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			m    *coremlruntime.Model
		}{
			{"nil", nil},
			{"zero", &coremlruntime.Model{}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				if tc.m.Raw().ID != 0 {
					t.Errorf("Raw().ID = %v, want 0", tc.m.Raw().ID)
				}
				if tc.m.NewState().ID != 0 {
					t.Errorf("NewState().ID = %v, want 0", tc.m.NewState().ID)
				}
				if tc.m.NewStateWithClientBuffers(nil).ID != 0 {
					t.Errorf("NewStateWithClientBuffers(nil).ID != 0")
				}
				tc.m.PrepareWithConcurrencyHint(1)
				if tc.m.SupportsConcurrentSubmissions() {
					t.Error("SupportsConcurrentSubmissions() = true, want false")
				}
				if _, err := tc.m.PredictProvider(nil); err == nil {
					t.Error("PredictProvider(nil) = nil error, want error")
				}
			})
		}
		if coremlruntime.Wrap(coreml.MLModel{}) != nil {
			t.Error("Wrap(zero) != nil")
		}
	})

	t.Run("PredictionNilAndZero", func(t *testing.T) {
		var p *coremlruntime.Prediction
		if p.FeatureNames() != nil {
			t.Error("nil Prediction.FeatureNames() != nil")
		}
		if p.FeatureValue("x").ID != 0 {
			t.Error("nil Prediction.FeatureValue() != 0")
		}
		if _, err := p.MultiArrays(); err == nil {
			t.Error("nil Prediction.MultiArrays() = nil error, want error")
		}
		if p.Provider().ID != 0 {
			t.Error("nil Prediction.Provider().ID != 0")
		}
		if err := p.Close(); err != nil {
			t.Errorf("nil Prediction.Close() = %v, want nil", err)
		}
	})
}

func TestOutputBackingsDictionary(t *testing.T) {
	t.Run("Empty", func(t *testing.T) {
		dict, err := coremlruntime.OutputBackingsDictionary(nil)
		if err != nil {
			t.Fatalf("OutputBackingsDictionary(nil): %v", err)
		}
		if dict.ID == 0 {
			t.Fatal("OutputBackingsDictionary(nil) returned ID == 0")
		}
		if dict.Count() != 0 {
			t.Errorf("Count() = %d, want 0", dict.Count())
		}
	})

	t.Run("RejectNilInterface", func(t *testing.T) {
		_, err := coremlruntime.OutputBackingsDictionary(map[string]objectivec.IObject{
			"out": nil,
		})
		if err == nil {
			t.Fatal("OutputBackingsDictionary with nil interface value = nil error, want error")
		}
	})

	t.Run("RejectZeroID", func(t *testing.T) {
		_, err := coremlruntime.OutputBackingsDictionary(map[string]objectivec.IObject{
			"out": objectivec.Object{},
		})
		if err == nil {
			t.Fatal("OutputBackingsDictionary with ID==0 value = nil error, want error")
		}
	})

	t.Run("ValidBacking", func(t *testing.T) {
		val := foundation.NewStringWithString("backing")
		dict, err := coremlruntime.OutputBackingsDictionary(map[string]objectivec.IObject{
			"out": val,
		})
		if err != nil {
			t.Fatalf("OutputBackingsDictionary(valid): %v", err)
		}
		if dict.Count() != 1 {
			t.Errorf("Count() = %d, want 1", dict.Count())
		}
	})
}

func TestNewFeatureProviderRejectsNilValue(t *testing.T) {
	_, err := coremlruntime.NewFeatureProvider(map[string]coreml.MLFeatureValue{
		"x": {},
	})
	if err == nil {
		t.Fatal("NewFeatureProvider with zero MLFeatureValue = nil error, want error")
	}
}

func TestPixelBufferPoolLive(t *testing.T) {
	pool := coremlruntime.NewPixelBufferPool()
	if pool.Raw().ID == 0 {
		t.Fatal("NewPixelBufferPool returned zero ID")
	}
	// kCVPixelFormatType_32BGRA = 'BGRA' = 0x42475241
	const kCVPixelFormatType32BGRA uint32 = 0x42475241
	buf, err := pool.CreatePixelBuffer(corefoundation.CGSize{Width: 16, Height: 16}, kCVPixelFormatType32BGRA)
	if err != nil {
		t.Fatalf("CreatePixelBuffer: %v", err)
	}
	if buf == 0 {
		t.Fatal("CreatePixelBuffer returned zero buffer")
	}
	if pool.Cache() == nil {
		t.Error("Cache() returned nil")
	}
}

func TestLoadInvalidPath(t *testing.T) {
	if _, err := coremlruntime.Load("/nonexistent/model.mlmodelc", nil); err == nil {
		t.Fatal("Load nonexistent path = nil error, want error")
	}
}

func TestLiveModelPredictionAndVerifier(t *testing.T) {
	const dim, hidden, seq = 16, 32, 4
	dir := t.TempDir()
	weights := filepath.Join(dir, "weights")
	if err := os.MkdirAll(weights, 0o755); err != nil {
		t.Fatal(err)
	}
	vals := make([]float32, hidden*dim)
	for i := range vals {
		vals[i] = float32(i%5) * 0.01
	}
	w1, err := mil.BuildWeightBlob(vals, hidden, dim)
	if err != nil {
		t.Fatal(err)
	}
	w2, err := mil.BuildWeightBlob(vals[:dim*hidden], dim, hidden)
	if err != nil {
		t.Fatal(err)
	}
	for name, blob := range map[string][]byte{"w1.bin": w1, "w2.bin": w2} {
		if err := os.WriteFile(filepath.Join(weights, name), blob, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	modelc := filepath.Join(dir, "ffn.mlmodelc")
	featType := &coremlcompiler.FeatureType{
		MultiArrayType: &coremlcompiler.ArrayFeatureType{
			Shape:    []int64{1, dim, 1, seq},
			DataType: coremlcompiler.ArrayDataTypeFloat16,
		},
	}
	desc := coremlcompiler.ModelDescription{
		Inputs:  []coremlcompiler.FeatureDescription{{Name: "x", Type: featType}},
		Outputs: []coremlcompiler.FeatureDescription{{Name: "out", Type: featType}},
	}
	if err := coremlcompiler.CompileMILText(mil.GenFFNForwardReLU2(dim, hidden, seq), 8, desc, dir, modelc); err != nil {
		t.Fatalf("CompileMILText: %v", err)
	}

	cfg := coremlconfig.NewConfig()
	cfg.SetComputeUnits(coreml.MLComputeUnitsCPUOnly)

	m, err := coremlruntime.Load(modelc, cfg)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if m.Raw().ID == 0 {
		t.Fatal("loaded model has zero ID")
	}
	wrapped := coremlruntime.Wrap(m.Raw())
	if wrapped == nil || wrapped.Raw().ID != m.Raw().ID {
		t.Fatal("Wrap did not preserve raw model ID")
	}
	m.PrepareWithConcurrencyHint(1)
	_ = m.SupportsConcurrentSubmissions()

	shape := []foundation.NSNumber{
		foundation.NewNumberWithInt(1),
		foundation.NewNumberWithInt(dim),
		foundation.NewNumberWithInt(1),
		foundation.NewNumberWithInt(seq),
	}
	arr, err := coreml.NewMLMultiArrayWithShapeDataTypeError(shape, coreml.MLMultiArrayDataTypeFloat16)
	if err != nil {
		t.Fatalf("NewMLMultiArrayWithShapeDataTypeError: %v", err)
	}
	fv := coreml.NewMLFeatureValueWithMultiArray(arr)
	pred, err := m.PredictFeatureValues(map[string]coreml.MLFeatureValue{"x": fv})
	if err != nil {
		t.Fatalf("PredictFeatureValues: %v", err)
	}
	defer pred.Close()

	names := pred.FeatureNames()
	if len(names) == 0 {
		t.Fatal("FeatureNames() returned empty slice")
	}
	outFV := pred.FeatureValue("out")
	if outFV.ID == 0 {
		t.Fatal("FeatureValue(\"out\") returned zero ID")
	}
	arrays, err := pred.MultiArrays()
	if err != nil {
		t.Fatalf("MultiArrays: %v", err)
	}
	if arrays["out"].ID == 0 {
		t.Fatal("MultiArrays() missing \"out\"")
	}
	if pred.Provider().ID == 0 {
		t.Fatal("Provider() returned zero ID")
	}

	// Verify output backings with live MLOutputBackingsVerifier + OutputBackingsDictionary.
	outArr, err := coreml.NewMLMultiArrayWithShapeDataTypeError(shape, coreml.MLMultiArrayDataTypeFloat16)
	if err != nil {
		t.Fatalf("NewMLMultiArrayWithShapeDataTypeError(out): %v", err)
	}
	backingsDict, err := coremlruntime.OutputBackingsDictionary(map[string]objectivec.IObject{
		"out": outArr,
	})
	if err != nil {
		t.Fatalf("OutputBackingsDictionary: %v", err)
	}
	outDescs := m.Raw().ModelDescription().OutputDescriptionsByName()
	verifier := coremlruntime.NewOutputBackingsVerifier(outDescs)
	if err := verifier.VerifyOutputBackings(backingsDict, false); err != nil {
		t.Fatalf("VerifyOutputBackings: %v", err)
	}

	// Close and verify post-close guards.
	if err := pred.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := pred.MultiArrays(); err == nil {
		t.Error("MultiArrays() after Close() = nil error, want error")
	}
	if err := wrapped.Close(); err != nil {
		t.Fatalf("wrapped.Close: %v", err)
	}
	if err := m.Close(); err != nil {
		t.Fatalf("m.Close: %v", err)
	}
	if err := m.Close(); err != nil {
		t.Fatalf("second m.Close: %v", err)
	}
	if m.Raw().ID != 0 {
		t.Errorf("m.Raw().ID after Close = %v, want 0", m.Raw().ID)
	}
}
