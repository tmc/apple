//go:build darwin

package coremlcompiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckLoadable(t *testing.T) {
	for _, tt := range []struct {
		name, mil string
		reject    bool
	}{
		{"affine_inputs", `x = constexpr_affine_dequantize(data = x)`, true},
		{"multiline", "x = constexpr_affine_dequantize(\n data = x)", true},
		{"attributes", `x = constexpr_affine_dequantize()[data = x]`, false},
		{"blockwise", `x = constexpr_blockwise_shift_scale(data = x)`, false},
		{"lut", `x = constexpr_lut_to_dense(indices = x)`, false},
		{"string", `x = const()[val = "= constexpr_affine_dequantize(data = x)"]`, false},
		{"comment", "// x = constexpr_affine_dequantize(data = x)\nx = const()", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "model.mil"), []byte(tt.mil), 0600); err != nil {
				t.Fatal(err)
			}
			err := checkLoadable(dir)
			if (err != nil) != tt.reject {
				t.Fatalf("checkLoadable = %v, reject = %v", err, tt.reject)
			}
			if tt.reject && !strings.Contains(err.Error(), "constexpr_affine_dequantize") {
				t.Fatal(err)
			}
		})
	}
}

func TestCheckLoadableReadError(t *testing.T) {
	dir := t.TempDir()
	if err := checkLoadable(dir); err != nil {
		t.Fatalf("absent MIL: %v", err)
	}
	path := filepath.Join(dir, "model.mil")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := checkLoadable(dir); err == nil {
		t.Fatal("directory accepted as readable MIL")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x = constexpr_affine_dequantize(data = x)"), 0000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(path, 0600) })
	if _, err := os.ReadFile(path); err == nil {
		t.Skip("host can read mode-000 files")
	}
	if err := checkLoadable(dir); err == nil {
		t.Fatal("unreadable MIL accepted")
	}
}

// Compile both spellings and inspect the compiled architecture without loading
// the invalid arm: loading it can crash the process on macOS 27.
func TestCheckLoadableCompiledAffine(t *testing.T) {
	q, packed, err := QuantizeAffinePerChannel(constexprTestWeights(), []int64{constexprOut, constexprIn}, 0, DataTypeInt8)
	if err != nil {
		t.Fatal(err)
	}
	q.OutputType = DataTypeFloat32
	files, refs, err := BuildWeights([]WeightTensor{{Name: "w", DType: BlobDataTypeInt8, Data: packed}}, BlobLayoutSingleFile)
	if err != nil {
		t.Fatal(err)
	}
	attrs, err := q.Operation("w", refs["w"])
	if err != nil {
		t.Fatal(err)
	}
	inputs := &Operation{Type: attrs.Type, Outputs: attrs.Outputs, Inputs: map[string]*Argument{}}
	for k, v := range attrs.Attributes {
		inputs.Inputs[k] = &Argument{Bindings: []Binding{{Value: v}}}
	}
	in, err := TensorFeatureDescription("x", "fp32", []int64{1, constexprIn})
	if err != nil {
		t.Fatal(err)
	}
	out, err := TensorFeatureDescription("y", "fp32", []int64{1, constexprOut})
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name   string
		op     *Operation
		reject bool
	}{{"attributes", attrs, false}, {"inputs", inputs, true}} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			weights := filepath.Join(dir, "weights")
			if err := WriteWeightRoot(weights, files); err != nil {
				t.Fatal(err)
			}
			bundle := filepath.Join(dir, "model.mlmodelc")
			if err := CompileProgram(constexprProg([]*Operation{tt.op, constexprLinear()}), 9, ModelDescription{Inputs: []FeatureDescription{in}, Outputs: []FeatureDescription{out}}, weights, bundle); err != nil {
				t.Fatal(err)
			}
			mil, err := os.ReadFile(filepath.Join(bundle, "model.mil"))
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, line := range strings.Split(string(mil), "\n") {
				if strings.Contains(line, "constexpr_affine_dequantize") {
					t.Log(line)
					found = true
				}
			}
			if !found {
				t.Fatal("compiled architecture omitted affine operation")
			}
			if err := checkLoadable(bundle); (err != nil) != tt.reject {
				t.Fatalf("compiled check = %v, reject = %v", err, tt.reject)
			}
		})
	}
}
