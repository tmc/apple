//go:build darwin

package mil_test

import (
	"errors"
	"math"
	"testing"

	"github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/ane/mil"
	"github.com/tmc/apple/x/appletest"
)

func openOrSkip(t *testing.T) *ane.Client {
	t.Helper()
	c, err := ane.Open()
	if errors.Is(err, ane.ErrNoANE) {
		t.Skip("no ANE available")
	}
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCompileGenerators(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	tests := []struct {
		name     string
		minMacOS [2]int
		opts     ane.CompileOptions
	}{
		{
			name: "GenIdentity",
			opts: func() ane.CompileOptions {
				blob, err := mil.BuildIdentityWeightBlob(4)
				if err != nil {
					t.Fatal(err)
				}
				return ane.CompileOptions{
					ModelType:  ane.ModelTypeMIL,
					MILText:    []byte(mil.GenIdentity(4, 1)),
					WeightBlob: blob,
				}
			}(),
		},
		{
			name: "GenIdentityFP16IO",
			opts: func() ane.CompileOptions {
				blob, err := mil.BuildIdentityWeightBlob(4)
				if err != nil {
					t.Fatal(err)
				}
				return ane.CompileOptions{
					ModelType:  ane.ModelTypeMIL,
					MILText:    []byte(mil.GenIdentityFP16IO(4, 1)),
					WeightBlob: blob,
				}
			}(),
		},
		{
			name: "GenConvFP32",
			opts: func() ane.CompileOptions {
				blob, err := mil.BuildWeightBlob(identityWeights(4), 4, 4)
				if err != nil {
					t.Fatal(err)
				}
				return ane.CompileOptions{
					ModelType:  ane.ModelTypeMIL,
					MILText:    []byte(mil.GenConvFP32(4, 4, 1)),
					WeightBlob: blob,
				}
			}(),
		},
		{
			name: "GenScaleFP16IO",
			opts: func() ane.CompileOptions {
				blob, err := mil.BuildWeightBlob([]float32{2.0}, 1, 1)
				if err != nil {
					t.Fatal(err)
				}
				return ane.CompileOptions{
					ModelType:  ane.ModelTypeMIL,
					MILText:    []byte(mil.GenScaleFP16IO(4)),
					WeightBlob: blob,
				}
			}(),
		},
		{
			name: "GenRMSNorm",
			opts: func() ane.CompileOptions {
				blob, err := mil.BuildWeightBlobV1(onesWeights(4))
				if err != nil {
					t.Fatal(err)
				}
				return ane.CompileOptions{
					ModelType:  ane.ModelTypeMIL,
					MILText:    []byte(mil.GenRMSNorm(4, 1, 1e-6)),
					WeightBlob: blob,
				}
			}(),
		},
		{
			name:     "GenSDPA",
			minMacOS: [2]int{26, 0}, // native scaled_dot_product_attention lowering is unsupported on macOS 15 ANE compiler
			opts: ane.CompileOptions{
				ModelType: ane.ModelTypeMIL,
				MILText:   []byte(mil.GenSDPA(64, 4, 32)),
			},
		},
		{
			name: "GenSDPADecomposed",
			opts: ane.CompileOptions{
				ModelType: ane.ModelTypeMIL,
				MILText:   []byte(mil.GenSDPADecomposed(64, 4, 32)),
			},
		},
		{
			name: "GenGQAExpand",
			opts: ane.CompileOptions{
				ModelType: ane.ModelTypeMIL,
				MILText:   []byte(mil.GenGQAExpand(2, 8, 64, 1)),
			},
		},
		{
			name: "GenFFNForwardReLU2",
			opts: func() ane.CompileOptions {
				w1Blob, err := mil.BuildWeightBlob(onesWeights(1024*256), 1024, 256)
				if err != nil {
					t.Fatal(err)
				}
				w2Blob, err := mil.BuildWeightBlob(onesWeights(256*1024), 256, 1024)
				if err != nil {
					t.Fatal(err)
				}
				return ane.CompileOptions{
					ModelType: ane.ModelTypeMIL,
					MILText:   []byte(mil.GenFFNForwardReLU2(256, 1024, 32)),
					WeightFiles: []ane.WeightFile{
						{Path: "@model_path/weights/w1.bin", Blob: w1Blob},
						{Path: "@model_path/weights/w2.bin", Blob: w2Blob},
					},
				}
			}(),
		},
		{
			name: "GenFFNForwardRMSReLU2",
			opts: func() ane.CompileOptions {
				const dim, hidden = 4, 8
				rmsBlob, err := mil.BuildWeightBlobV1(onesWeights(dim))
				if err != nil {
					t.Fatal(err)
				}
				w1Blob, err := mil.BuildWeightBlob(onesWeights(hidden*dim), hidden, dim)
				if err != nil {
					t.Fatal(err)
				}
				w2Blob, err := mil.BuildWeightBlob(onesWeights(dim*hidden), dim, hidden)
				if err != nil {
					t.Fatal(err)
				}
				return ane.CompileOptions{
					ModelType: ane.ModelTypeMIL,
					MILText:   []byte(mil.GenFFNForwardRMSReLU2(dim, hidden, 1)),
					WeightFiles: []ane.WeightFile{
						{Path: "@model_path/weights/rms2.bin", Blob: rmsBlob},
						{Path: "@model_path/weights/w1.bin", Blob: w1Blob},
						{Path: "@model_path/weights/w2.bin", Blob: w2Blob},
					},
				}
			}(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.minMacOS[0] > 0 {
				appletest.RequireMacOS(t, tt.minMacOS[0], tt.minMacOS[1])
			}
			m, err := c.Compile(tt.opts)
			if err != nil {
				t.Fatal(err)
			}
			defer m.Close()

			if err := m.Eval(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestGenSDPAMatchesCPU(t *testing.T) {
	appletest.RequireMacOS(t, 26, 0)
	checkSDPA(t, mil.GenSDPA)
}

func TestGenSDPADecomposedMatchesCPU(t *testing.T) {
	checkSDPA(t, mil.GenSDPADecomposed)
}

func checkSDPA(t *testing.T, generate func(int, int, int) string) {
	t.Helper()
	c := openOrSkip(t)
	defer c.Close()

	const (
		nHeads  = 2
		seqLen  = 8
		headDim = 16
	)
	m, err := c.Compile(ane.CompileOptions{
		ModelType: ane.ModelTypeMIL,
		MILText:   []byte(generate(headDim, nHeads, seqLen)),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	total := nHeads * seqLen * headDim
	q := make([]float32, total)
	k := make([]float32, total)
	v := make([]float32, total)
	for i := range total {
		q[i] = float32((i%11)-5) * 0.125
		k[i] = float32(((i*3+1)%11)-5) * 0.125
		v[i] = float32(((i*5+2)%13)-6) * 0.125
	}

	// Bind Q, K, V by compiled input name/symbol since LiveInputList order can
	// differ from MIL parameter declaration order.
	inputsByName := map[string][]float32{"Q": q, "K": k, "V": v}
	if m.NumInputs() != 3 {
		t.Fatalf("NumInputs = %d, want 3", m.NumInputs())
	}
	for i := range m.NumInputs() {
		name := m.InputName(i)
		if name == "" {
			name = m.InputSymbol(i)
		}
		data, ok := inputsByName[name]
		if !ok {
			t.Fatalf("unexpected input[%d] name=%q symbol=%q", i, m.InputName(i), m.InputSymbol(i))
		}
		if err := m.WriteInputFP16Channels(i, 0, data); err != nil {
			t.Fatalf("WriteInputFP16Channels(%d/%s): %v", i, name, err)
		}
	}

	if err := m.Eval(); err != nil {
		t.Fatalf("Eval: %v", err)
	}
	got := make([]float32, total)
	if err := m.ReadOutputFP16Channels(0, 0, got); err != nil {
		t.Fatalf("ReadOutputFP16Channels: %v", err)
	}

	want := sdpaCPU(q, k, v, nHeads, seqLen, headDim)
	var maxDiff float64
	for i := range want {
		d := math.Abs(float64(got[i] - want[i]))
		if math.IsNaN(d) {
			t.Fatalf("output[%d] = %g, want %g", i, got[i], want[i])
		}
		if d > maxDiff {
			maxDiff = d
		}
	}
	if maxDiff > 2e-2 {
		t.Errorf("SDPA maxAbsDiff = %g, want <= 2e-2", maxDiff)
	}
}

func sdpaCPU(q, k, v []float32, nHeads, seqLen, headDim int) []float32 {
	out := make([]float32, nHeads*seqLen*headDim)
	scale := 1.0 / math.Sqrt(float64(headDim))
	scores := make([]float64, seqLen)
	for h := range nHeads {
		headOff := h * seqLen * headDim
		for i := range seqLen {
			maxScore := math.Inf(-1)
			for j := range seqLen {
				var dot float64
				for d := range headDim {
					dot += float64(q[headOff+i*headDim+d]) * float64(k[headOff+j*headDim+d])
				}
				scores[j] = dot * scale
				if scores[j] > maxScore {
					maxScore = scores[j]
				}
			}
			var sumExp float64
			for j := range seqLen {
				scores[j] = math.Exp(scores[j] - maxScore)
				sumExp += scores[j]
			}
			for j := range seqLen {
				scores[j] /= sumExp
			}
			for d := range headDim {
				var acc float64
				for j := range seqLen {
					acc += scores[j] * float64(v[headOff+j*headDim+d])
				}
				out[headOff+i*headDim+d] = float32(acc)
			}
		}
	}
	return out
}

func identityWeights(n int) []float32 {
	w := make([]float32, n*n)
	for i := range n {
		w[i*n+i] = 1.0
	}
	return w
}

func onesWeights(n int) []float32 {
	w := make([]float32, n)
	for i := range w {
		w[i] = 1.0
	}
	return w
}
