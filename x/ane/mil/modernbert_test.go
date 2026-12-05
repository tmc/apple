//go:build darwin

package mil_test

import (
	"math"
	"testing"

	"github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/ane/mil"
)

func TestGenLayerNormValues(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	const channels, spatial = 4, 3
	const eps = 1e-5

	weights := []float32{1, 2, 3, 4}
	biases := []float32{0.5, -0.5, 0.25, -0.25}
	// Column 0: normal values; Column 1: constant (tests zero-variance NaN safety);
	// Column 2: all zeros (tests padded token NaN safety).
	input := []float32{
		1, 5, 0,
		2, 5, 0,
		3, 5, 0,
		4, 5, 0,
	}

	wBlob, err := mil.BuildWeightBlobV1(weights)
	if err != nil {
		t.Fatal(err)
	}
	bBlob, err := mil.BuildWeightBlobV1(biases)
	if err != nil {
		t.Fatal(err)
	}

	m, err := c.Compile(ane.CompileOptions{
		ModelType: ane.ModelTypeMIL,
		MILText:   []byte(mil.GenLayerNorm(channels, spatial, eps, true)),
		WeightFiles: []ane.WeightFile{
			{Path: "@model_path/weights/weight.bin", Blob: wBlob},
			{Path: "@model_path/weights/bias.bin", Blob: bBlob},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	if err := m.WriteInputFP16(0, input); err != nil {
		t.Fatal(err)
	}
	if err := m.Eval(); err != nil {
		t.Fatal(err)
	}
	got := make([]float32, channels*spatial)
	if err := m.ReadOutputFP16(0, got); err != nil {
		t.Fatal(err)
	}

	want := layerNormReference(input, weights, biases, channels, spatial, eps)
	const tol = 0.01
	for i := range want {
		if math.IsNaN(float64(got[i])) {
			t.Fatalf("out[%d] is NaN, want %v", i, want[i])
		}
		if d := math.Abs(float64(got[i] - want[i])); d > tol {
			t.Errorf("out[%d] = %v, want %v (diff %v)", i, got[i], want[i], d)
		}
	}
}

func layerNormReference(x, w, b []float32, channels, spatial int, eps float64) []float32 {
	out := make([]float32, channels*spatial)
	for s := range spatial {
		var mean float64
		for c := range channels {
			mean += float64(x[c*spatial+s])
		}
		mean /= float64(channels)
		var variance float64
		for c := range channels {
			d := float64(x[c*spatial+s]) - mean
			variance += d * d
		}
		variance /= float64(channels)
		std := math.Sqrt(variance + eps)
		for c := range channels {
			v := (float64(x[c*spatial+s]) - mean) / std * float64(w[c])
			if b != nil {
				v += float64(b[c])
			}
			out[c*spatial+s] = float32(v)
		}
	}
	return out
}
