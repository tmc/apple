//go:build darwin

package coremlcompiler

import (
	"encoding/binary"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/tmc/apple/coreml"
)

func compileTestReluModel(t *testing.T) string {
	t.Helper()
	f32 := &ValueType{TensorType: &TensorType{
		DataType:   DataTypeFloat32,
		Rank:       2,
		Dimensions: []Dimension{{Constant: 1}, {Constant: 4}},
	}}
	prog := &Program{
		Version: 1,
		Functions: map[string]*Function{
			"main": {
				OpSet:  "CoreML7",
				Inputs: []NamedValueType{{Name: "x", Type: f32}},
				BlockSpecializations: map[string]*Block{
					"CoreML7": {
						Outputs: []string{"y"},
						Operations: []*Operation{{
							Type:    "relu",
							Inputs:  map[string]*Argument{"x": {Bindings: []Binding{{Name: "x"}}}},
							Outputs: []NamedValueType{{Name: "y", Type: f32}},
							Attributes: map[string]*Value{
								"name": {
									Type:      &ValueType{TensorType: &TensorType{DataType: DataTypeString}},
									Immediate: &ImmediateValue{Tensor: &TensorValue{Strings: []string{"relu_0"}}},
								},
							},
						}},
					},
				},
			},
		},
	}
	in, err := TensorFeatureDescription("x", "fp32", []int64{1, 4})
	if err != nil {
		t.Fatal(err)
	}
	out, err := TensorFeatureDescription("y", "fp32", []int64{1, 4})
	if err != nil {
		t.Fatal(err)
	}
	bundle := filepath.Join(t.TempDir(), "relu.mlmodelc")
	if err := CompileProgram(prog, 9, ModelDescription{
		Inputs:  []FeatureDescription{in},
		Outputs: []FeatureDescription{out},
	}, "", bundle); err != nil {
		t.Fatalf("CompileProgram: %v", err)
	}
	return bundle
}

func TestCoreMLModelLifecycle(t *testing.T) {
	// Nil receiver guards.
	var nilModel *CoreMLModel
	nilModel.Close()
	if _, err := nilModel.Predict(nil, "y"); err == nil {
		t.Fatal("nilModel.Predict succeeded, want error")
	}

	bundle := compileTestReluModel(t)
	m, err := LoadCoreMLModel(bundle)
	if err != nil {
		t.Fatalf("LoadCoreMLModel: %v", err)
	}
	defer m.Close()

	x := []float32{-1.5, 0.0, 2.25, -0.5}
	want := []float32{0.0, 0.0, 2.25, 0.0}
	inputs := []PredictInput{{
		Name:    "x",
		Data:    unsafe.Pointer(&x[0]),
		Shape:   []int{1, 4},
		Strides: []int{4, 1},
		DType:   coreml.MLMultiArrayDataTypeFloat32,
	}}

	// Missing output name must return an explicit error (not empty bytes).
	if out, err := m.Predict(inputs, "does_not_exist"); err == nil {
		t.Fatalf("Predict(missing output) = %+v, nil; want error", out)
	} else if !strings.Contains(err.Error(), "not found") {
		t.Fatalf("Predict(missing output) error = %v, want 'not found'", err)
	}

	// 10x Predict lifecycle to exercise retain/release paths.
	for i := range 10 {
		out, err := m.Predict(inputs, "y")
		if err != nil {
			t.Fatalf("Predict[%d]: %v", i, err)
		}
		if len(out.Bytes) != len(want)*4 {
			t.Fatalf("Predict[%d]: got %d bytes, want %d", i, len(out.Bytes), len(want)*4)
		}
		for j, w := range want {
			got := math.Float32frombits(binary.LittleEndian.Uint32(out.Bytes[j*4:]))
			if math.Abs(float64(got-w)) > 1e-5 {
				t.Fatalf("Predict[%d][%d] = %v, want %v", i, j, got, w)
			}
		}
	}

	// Double-Close must be idempotent.
	m.Close()
	m.Close()

	// Post-Close Predict must return an explicit error.
	if out, err := m.Predict(inputs, "y"); err == nil {
		t.Fatalf("post-Close Predict = %+v, nil; want error", out)
	} else if !strings.Contains(err.Error(), "closed") {
		t.Fatalf("post-Close Predict error = %v, want 'closed'", err)
	}
}
