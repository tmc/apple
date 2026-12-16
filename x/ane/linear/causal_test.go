//go:build darwin

package linear

import (
	"fmt"
	"math"
	"testing"

	"github.com/tmc/apple/x/ane/mil"
	"github.com/tmc/apple/x/ane/model"
)

// TestCausalMaskFutureTokenPerturbation compiles mil.GenSDPAForward with
// mil.BuildCausalMaskBlob and verifies that perturbing future tokens leaves
// all prefix outputs bit-exact, while moving future outputs in agreement with
// a float64 CPU reference.
func TestCausalMaskFutureTokenPerturbation(t *testing.T) {
	requireANE(t)

	const (
		dim   = 32
		heads = 4
		seq   = 8
	)

	w := newCausalSDPAWeights(dim)
	k, err := compileCausalSDPA(dim, heads, seq, w)
	if err != nil {
		t.Fatalf("compile causal SDPA: %v", err)
	}
	defer k.Close()

	// Channel-first input [dim, seq]: x[c*seq + s].
	baseIn := make([]float32, dim*seq)
	for c := 0; c < dim; c++ {
		for s := 0; s < seq; s++ {
			baseIn[c*seq+s] = float32(0.6 * math.Sin(float64(c*seq+s)*0.37+float64(s)*0.19))
		}
	}

	baseRef, spread := causalSDPAReference(baseIn, w, dim, heads, seq)
	if spread < 1.0 {
		t.Fatalf("attention score spread = %.3f < 1.0; softmax is too uniform to test causal masking", spread)
	}

	evalSDPA := func(in []float32) []float32 {
		t.Helper()
		if err := k.WriteInputFP16(0, in); err != nil {
			t.Fatalf("WriteInputFP16: %v", err)
		}
		if err := k.Eval(); err != nil {
			t.Fatalf("Eval: %v", err)
		}
		out := make([]float32, dim*seq)
		if err := k.ReadOutputFP16(0, out); err != nil {
			t.Fatalf("ReadOutputFP16: %v", err)
		}
		return out
	}

	baseOut := evalSDPA(baseIn)
	assertFiniteWithinTol(t, "baseline causal SDPA", baseOut, baseRef, 0.01, 0.02)

	// Perturb future tokens s >= cutoff and assert prefix s < cutoff is unchanged.
	for _, cutoff := range []int{1, seq / 2, seq - 1} {
		t.Run(fmt.Sprintf("cutoff_%d", cutoff), func(t *testing.T) {
			perturbedIn := append([]float32(nil), baseIn...)
			for c := 0; c < dim; c++ {
				for s := cutoff; s < seq; s++ {
					perturbedIn[c*seq+s] = -perturbedIn[c*seq+s] + 1.5*float32(((c+s)%5)-2)
				}
			}

			got := evalSDPA(perturbedIn)
			want, _ := causalSDPAReference(perturbedIn, w, dim, heads, seq)
			assertFiniteWithinTol(t, "perturbed causal SDPA", got, want, 0.01, 0.02)

			// Prefix tokens [0, cutoff) must be bit-exact with baseline.
			for c := 0; c < dim; c++ {
				for s := 0; s < cutoff; s++ {
					idx := c*seq + s
					if math.Float32bits(got[idx]) != math.Float32bits(baseOut[idx]) {
						t.Errorf("prefix leak at channel=%d pos=%d (cutoff=%d): got=%v base=%v",
							c, s, cutoff, got[idx], baseOut[idx])
					}
				}
			}

			// Positive control: future tokens [cutoff, seq) must have moved.
			var maxFutureDelta float64
			for c := 0; c < dim; c++ {
				for s := cutoff; s < seq; s++ {
					idx := c*seq + s
					d := math.Abs(float64(got[idx] - baseOut[idx]))
					if d > maxFutureDelta {
						maxFutureDelta = d
					}
				}
			}
			if maxFutureDelta < 0.1 {
				t.Errorf("future perturbation at cutoff=%d barely moved future outputs (maxDelta=%.6g)",
					cutoff, maxFutureDelta)
			}
		})
	}

	// Past-token control: perturbing token 0 must move future tokens s > 0,
	// confirming tokens attend backward rather than ignoring keys/values.
	t.Run("past_token_0_moves_future", func(t *testing.T) {
		perturbedIn := append([]float32(nil), baseIn...)
		for c := 0; c < dim; c++ {
			perturbedIn[c*seq+0] = -perturbedIn[c*seq+0] + 2.0
		}
		got := evalSDPA(perturbedIn)
		want, _ := causalSDPAReference(perturbedIn, w, dim, heads, seq)
		assertFiniteWithinTol(t, "past-perturbed causal SDPA", got, want, 0.01, 0.02)

		var maxLaterDelta float64
		for c := 0; c < dim; c++ {
			for s := 1; s < seq; s++ {
				idx := c*seq + s
				d := math.Abs(float64(got[idx] - baseOut[idx]))
				if d > maxLaterDelta {
					maxLaterDelta = d
				}
			}
		}
		if maxLaterDelta < 0.01 {
			t.Errorf("perturbing token 0 did not propagate to future tokens (maxDelta=%.6g)", maxLaterDelta)
		}
	})
}

type causalSDPAWeights struct {
	rms1 []float32
	wq   []float32
	wk   []float32
	wv   []float32
	wo   []float32
}

func newCausalSDPAWeights(dim int) *causalSDPAWeights {
	randVec := func(n int, spread float64, seed uint64) []float32 {
		state := seed*2862933555777941757 + 3037000493
		out := make([]float32, n)
		for i := range out {
			state ^= state << 13
			state ^= state >> 7
			state ^= state << 17
			v := float64(state>>11)/(1<<52) - 1
			out[i] = float32(v * spread)
		}
		return out
	}
	rms := randVec(dim, 0.2, 11)
	for i := range rms {
		rms[i] += 1.0
	}
	inv := 1.0 / math.Sqrt(float64(dim))
	return &causalSDPAWeights{
		rms1: rms,
		wq:   randVec(dim*dim, 2.0*inv, 22),
		wk:   randVec(dim*dim, 2.0*inv, 33),
		wv:   randVec(dim*dim, inv, 44),
		wo:   randVec(dim*dim, 0.75*inv, 55),
	}
}

func compileCausalSDPA(dim, heads, seq int, w *causalSDPAWeights) (*model.Kernel, error) {
	rms1, err := mil.BuildVectorWeightBlob(w.rms1)
	if err != nil {
		return nil, fmt.Errorf("build rms1 blob: %w", err)
	}
	wq, err := mil.BuildWeightBlob(w.wq, dim, dim)
	if err != nil {
		return nil, fmt.Errorf("build wq blob: %w", err)
	}
	wk, err := mil.BuildWeightBlob(w.wk, dim, dim)
	if err != nil {
		return nil, fmt.Errorf("build wk blob: %w", err)
	}
	wv, err := mil.BuildWeightBlob(w.wv, dim, dim)
	if err != nil {
		return nil, fmt.Errorf("build wv blob: %w", err)
	}
	wo, err := mil.BuildWeightBlob(w.wo, dim, dim)
	if err != nil {
		return nil, fmt.Errorf("build wo blob: %w", err)
	}
	mask, err := mil.BuildCausalMaskBlob(seq)
	if err != nil {
		return nil, fmt.Errorf("build causal mask blob: %w", err)
	}
	return model.Compile(model.CompileOptions{
		MILText: mil.GenSDPAForward(dim, heads, seq),
		WeightFiles: []model.WeightFile{
			{Path: "@model_path/weights/rms1.bin", Blob: rms1},
			{Path: "@model_path/weights/wq.bin", Blob: wq},
			{Path: "@model_path/weights/wk.bin", Blob: wk},
			{Path: "@model_path/weights/wv.bin", Blob: wv},
			{Path: "@model_path/weights/wo.bin", Blob: wo},
			{Path: "@model_path/weights/mask.bin", Blob: mask},
		},
		QoS: defaultQoS,
	})
}

func causalSDPAReference(x []float32, w *causalSDPAWeights, dim, heads, seq int) (out []float64, scoreSpread float64) {
	headDim := dim / heads
	in := make([]float64, len(x))
	for i, v := range x {
		in[i] = float64(v)
	}

	// RMSNorm over channels per position.
	xn := make([]float64, dim*seq)
	for s := 0; s < seq; s++ {
		var sum float64
		for c := 0; c < dim; c++ {
			v := in[c*seq+s]
			sum += v * v
		}
		inv := math.Pow(sum/float64(dim)+1e-5, -0.5)
		for c := 0; c < dim; c++ {
			xn[c*seq+s] = in[c*seq+s] * inv * float64(w.rms1[c])
		}
	}

	projectCF := func(src []float64, weight []float32) []float64 {
		dst := make([]float64, dim*seq)
		for o := 0; o < dim; o++ {
			row := weight[o*dim : (o+1)*dim]
			for s := 0; s < seq; s++ {
				var acc float64
				for i := 0; i < dim; i++ {
					acc += float64(row[i]) * src[i*seq+s]
				}
				dst[o*seq+s] = acc
			}
		}
		return dst
	}

	q := projectCF(xn, w.wq)
	k := projectCF(xn, w.wk)
	v := projectCF(xn, w.wv)

	attn := make([]float64, dim*seq)
	scale := 1.0 / math.Sqrt(float64(headDim))
	lo, hi := math.Inf(1), math.Inf(-1)
	for h := 0; h < heads; h++ {
		for i := 0; i < seq; i++ {
			scores := make([]float64, i+1)
			maxScore := math.Inf(-1)
			for j := 0; j <= i; j++ {
				var dot float64
				for d := 0; d < headDim; d++ {
					c := h*headDim + d
					dot += q[c*seq+i] * k[c*seq+j]
				}
				sc := dot * scale
				scores[j] = sc
				if sc < lo {
					lo = sc
				}
				if sc > hi {
					hi = sc
				}
				if sc > maxScore {
					maxScore = sc
				}
			}
			var sum float64
			for j := range scores {
				scores[j] = math.Exp(scores[j] - maxScore)
				sum += scores[j]
			}
			for d := 0; d < headDim; d++ {
				c := h*headDim + d
				var acc float64
				for j := range scores {
					acc += scores[j] * v[c*seq+j]
				}
				attn[c*seq+i] = acc / sum
			}
		}
	}

	proj := projectCF(attn, w.wo)
	out = make([]float64, dim*seq)
	for i := range out {
		out[i] = in[i] + proj[i]
	}
	return out, hi - lo
}
