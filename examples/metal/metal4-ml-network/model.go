//go:build darwin

package main

import (
	"math"

	"github.com/tmc/apple/x/coremlcompiler"
)

// MLPConfig defines the dimensions of a 2-layer ReLU MLP:
// y = linear(relu(linear(x, W1, b1)), W2, b2).
type MLPConfig struct {
	Batch  int
	In     int
	Hidden int
	Out    int
}

// MLPParams holds deterministic weights, biases, and sample input for the MLP.
type MLPParams struct {
	Config MLPConfig
	X      []float32 // [Batch, In]
	W1     []float32 // [Hidden, In]
	B1     []float32 // [Hidden]
	W2     []float32 // [Out, Hidden]
	B2     []float32 // [Out]
}

// MakeMLPParams generates deterministic, well-conditioned inputs and weights.
func MakeMLPParams(cfg MLPConfig) MLPParams {
	scale1 := float32(1.0 / math.Sqrt(float64(cfg.In)))
	scale2 := float32(1.0 / math.Sqrt(float64(cfg.Hidden)))

	x := make([]float32, cfg.Batch*cfg.In)
	for i := range x {
		x[i] = float32(math.Sin(float64(i)*0.13+0.5)) * 0.8
	}

	w1 := make([]float32, cfg.Hidden*cfg.In)
	for i := range w1 {
		w1[i] = float32(math.Cos(float64(i)*0.07-0.3)) * scale1
	}
	b1 := make([]float32, cfg.Hidden)
	for i := range b1 {
		b1[i] = float32(math.Sin(float64(i)*0.21)) * 0.05
	}

	w2 := make([]float32, cfg.Out*cfg.Hidden)
	for i := range w2 {
		w2[i] = float32(math.Sin(float64(i)*0.11+0.2)) * scale2
	}
	b2 := make([]float32, cfg.Out)
	for i := range b2 {
		b2[i] = float32(math.Cos(float64(i)*0.17)) * 0.05
	}

	return MLPParams{
		Config: cfg,
		X:      x,
		W1:     w1,
		B1:     b1,
		W2:     w2,
		B2:     b2,
	}
}

// CPUForward computes the 2-layer ReLU MLP in float64 precision.
func CPUForward(p MLPParams) []float32 {
	cfg := p.Config
	hidden := make([]float64, cfg.Batch*cfg.Hidden)
	for b := range cfg.Batch {
		for h := range cfg.Hidden {
			acc := float64(p.B1[h])
			for i := range cfg.In {
				acc += float64(p.X[b*cfg.In+i]) * float64(p.W1[h*cfg.In+i])
			}
			if acc < 0 {
				acc = 0
			}
			hidden[b*cfg.Hidden+h] = acc
		}
	}

	out := make([]float32, cfg.Batch*cfg.Out)
	for b := range cfg.Batch {
		for o := range cfg.Out {
			acc := float64(p.B2[o])
			for h := range cfg.Hidden {
				acc += hidden[b*cfg.Hidden+h] * float64(p.W2[o*cfg.Hidden+h])
			}
			out[b*cfg.Out+o] = float32(acc)
		}
	}
	return out
}

// WriteMLPPackage writes a Core ML MLProgram .mlpackage for the 2-layer MLP
// using pure-Go protobuf serialization from x/coremlcompiler.
func WriteMLPPackage(path string, p MLPParams) error {
	cfg := p.Config
	inFD, err := coremlcompiler.TensorFeatureDescription("x", "fp32", []int64{int64(cfg.Batch), int64(cfg.In)})
	if err != nil {
		return err
	}
	outFD, err := coremlcompiler.TensorFeatureDescription("y", "fp32", []int64{int64(cfg.Batch), int64(cfg.Out)})
	if err != nil {
		return err
	}

	inType := tensorValueType(coremlcompiler.DataTypeFloat32, uint64(cfg.Batch), uint64(cfg.In))
	w1Type := tensorValueType(coremlcompiler.DataTypeFloat32, uint64(cfg.Hidden), uint64(cfg.In))
	b1Type := tensorValueType(coremlcompiler.DataTypeFloat32, uint64(cfg.Hidden))
	hType := tensorValueType(coremlcompiler.DataTypeFloat32, uint64(cfg.Batch), uint64(cfg.Hidden))
	w2Type := tensorValueType(coremlcompiler.DataTypeFloat32, uint64(cfg.Out), uint64(cfg.Hidden))
	b2Type := tensorValueType(coremlcompiler.DataTypeFloat32, uint64(cfg.Out))
	outType := tensorValueType(coremlcompiler.DataTypeFloat32, uint64(cfg.Batch), uint64(cfg.Out))

	prog := &coremlcompiler.Program{
		Version: 1,
		Functions: map[string]*coremlcompiler.Function{
			"main": {
				Inputs: []coremlcompiler.NamedValueType{{Name: "x", Type: inType}},
				OpSet:  "CoreML7",
				BlockSpecializations: map[string]*coremlcompiler.Block{
					"CoreML7": {
						Operations: []*coremlcompiler.Operation{
							{
								Type: "linear",
								Inputs: map[string]*coremlcompiler.Argument{
									"x":      {Bindings: []coremlcompiler.Binding{{Name: "x"}}},
									"weight": immediateFloatArg(w1Type, p.W1),
									"bias":   immediateFloatArg(b1Type, p.B1),
								},
								Outputs: []coremlcompiler.NamedValueType{{Name: "h1", Type: hType}},
							},
							{
								Type: "relu",
								Inputs: map[string]*coremlcompiler.Argument{
									"x": {Bindings: []coremlcompiler.Binding{{Name: "h1"}}},
								},
								Outputs: []coremlcompiler.NamedValueType{{Name: "h1_act", Type: hType}},
							},
							{
								Type: "linear",
								Inputs: map[string]*coremlcompiler.Argument{
									"x":      {Bindings: []coremlcompiler.Binding{{Name: "h1_act"}}},
									"weight": immediateFloatArg(w2Type, p.W2),
									"bias":   immediateFloatArg(b2Type, p.B2),
								},
								Outputs: []coremlcompiler.NamedValueType{{Name: "y", Type: outType}},
							},
						},
						Outputs: []string{"y"},
					},
				},
			},
		},
	}

	model := &coremlcompiler.Model{
		SpecVersion: 8,
		Description: coremlcompiler.ModelDescription{
			Inputs:  []coremlcompiler.FeatureDescription{inFD},
			Outputs: []coremlcompiler.FeatureDescription{outFD},
		},
		MLProgram: prog,
	}
	protoBytes := coremlcompiler.EncodeModel(model)
	return coremlcompiler.WriteMLPackage(path, protoBytes, "")
}

func immediateFloatArg(vt *coremlcompiler.ValueType, vals []float32) *coremlcompiler.Argument {
	return &coremlcompiler.Argument{
		Bindings: []coremlcompiler.Binding{{
			Value: &coremlcompiler.Value{
				Type: vt,
				Immediate: &coremlcompiler.ImmediateValue{
					Tensor: &coremlcompiler.TensorValue{Floats: vals},
				},
			},
		}},
	}
}

func tensorValueType(dt coremlcompiler.DataType, dims ...uint64) *coremlcompiler.ValueType {
	d := make([]coremlcompiler.Dimension, len(dims))
	for i, v := range dims {
		d[i] = coremlcompiler.Dimension{Constant: v}
	}
	return &coremlcompiler.ValueType{
		TensorType: &coremlcompiler.TensorType{
			DataType:   dt,
			Rank:       int64(len(dims)),
			Dimensions: d,
		},
	}
}
