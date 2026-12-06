package metalmoe

import (
	"fmt"
	"math"
)

// ReferenceResult holds the CPU reference output and intermediate routing
// metadata for verification and debugging.
type ReferenceResult struct {
	Output           []float32
	TopKIndices      []int
	TopKWeights      []float32
	SharedScalarGate float32
}

// ForwardCPU computes the exact float32 CPU reference for one batch-1 MoE layer.
func ForwardCPU(cfg Config, w *Weights, x []float32) (*ReferenceResult, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if w == nil {
		return nil, fmt.Errorf("metalmoe: nil weights")
	}
	if len(x) != cfg.HiddenDim {
		return nil, fmt.Errorf("metalmoe: input length %d != HiddenDim %d", len(x), cfg.HiddenDim)
	}

	h := cfg.HiddenDim
	e := cfg.NumExperts
	k := cfg.TopK
	mi := cfg.MoEInterDim
	si := cfg.SharedInterDim

	// 1. Router projection + softmax + top-k selection.
	logits := make([]float32, e)
	maxLogit := float32(-math.MaxFloat32)
	for i := range e {
		v := dotF32(x, w.Router[i*h:(i+1)*h])
		logits[i] = v
		if v > maxLogit {
			maxLogit = v
		}
	}

	probs := make([]float32, e)
	var sumExp float32
	for i := range e {
		p := float32(math.Exp(float64(logits[i] - maxLogit)))
		probs[i] = p
		sumExp += p
	}
	invSumExp := float32(1.0) / sumExp
	for i := range e {
		probs[i] *= invSumExp
	}

	topIdx := make([]int, k)
	topW := make([]float32, k)
	used := make([]bool, e)
	for slot := range k {
		bestIdx := -1
		bestVal := float32(-1.0)
		for i := range e {
			if used[i] {
				continue
			}
			if probs[i] > bestVal {
				bestVal = probs[i]
				bestIdx = i
			}
		}
		used[bestIdx] = true
		topIdx[slot] = bestIdx
		topW[slot] = bestVal
	}
	if cfg.NormalizeTopK {
		var sumW float32
		for slot := range k {
			sumW += topW[slot]
		}
		if sumW > 0 {
			invW := float32(1.0) / sumW
			for slot := range k {
				topW[slot] *= invW
			}
		}
	}

	// 2. Shared-expert scalar gate: sigmoid(dot(x, w_scalar_gate)).
	scalarLogit := dotF32(x, w.SharedScalarGate)
	scalarGate := sigmoidF32(scalarLogit)

	// 3. Shared-expert SwiGLU hidden: silu(W_gate * x) * (W_up * x).
	sharedH := make([]float32, si)
	for j := range si {
		g := dotF32(x, w.SharedGate[j*h:(j+1)*h])
		u := dotF32(x, w.SharedUp[j*h:(j+1)*h])
		sharedH[j] = siluF32(g) * u
	}

	// 4. Routed top-k experts SwiGLU hidden.
	expertH := make([]float32, k*mi)
	for slot := range k {
		ex := topIdx[slot]
		base := ex * mi * h
		for j := range mi {
			off := base + j*h
			g := dotF32(x, w.ExpertGate[off:off+h])
			u := dotF32(x, w.ExpertUp[off:off+h])
			expertH[slot*mi+j] = siluF32(g) * u
		}
	}

	// 5. Fused down-projection + weighted sum + scalar-gated shared combine.
	out := make([]float32, h)
	for o := range h {
		sharedO := dotF32(sharedH, w.SharedDown[o*si:(o+1)*si])
		var routedO float32
		for slot := range k {
			ex := topIdx[slot]
			off := (ex*h + o) * mi
			routedO += topW[slot] * dotF32(expertH[slot*mi:(slot+1)*mi], w.ExpertDown[off:off+mi])
		}
		out[o] = routedO + scalarGate*sharedO
	}

	return &ReferenceResult{
		Output:           out,
		TopKIndices:      topIdx,
		TopKWeights:      topW,
		SharedScalarGate: scalarGate,
	}, nil
}

func dotF32(a, b []float32) float32 {
	var sum float32
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

func sigmoidF32(x float32) float32 {
	return float32(1.0 / (1.0 + math.Exp(float64(-x))))
}

func siluF32(x float32) float32 {
	return x * sigmoidF32(x)
}
