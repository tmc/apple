package metalmoe

import (
	"fmt"
	"math"
	"math/rand/v2"
)

// Config defines the dimensions and routing options for a synthetic MoE layer.
// All dimensions must be positive multiples of 4 so the Metal kernels can use
// aligned float4 vectorized loads without tail branches.
type Config struct {
	// HiddenDim is the model hidden size (H).
	HiddenDim int
	// NumExperts is the total number of routed experts (E).
	NumExperts int
	// TopK is the number of active routed experts per token (K <= E).
	TopK int
	// MoEInterDim is the intermediate (SwiGLU) dimension of each routed expert.
	MoEInterDim int
	// SharedInterDim is the intermediate (SwiGLU) dimension of the shared expert.
	SharedInterDim int
	// NormalizeTopK renormalizes the selected top-k softmax weights to sum to 1.
	NormalizeTopK bool
	// Seed seeds the deterministic PRNG for synthetic weight generation.
	Seed uint64
}

// SmallConfig returns a fast configuration suitable for unit and mutation tests.
func SmallConfig() Config {
	return Config{
		HiddenDim:      128,
		NumExperts:     16,
		TopK:           4,
		MoEInterDim:    64,
		SharedInterDim: 64,
		NormalizeTopK:  true,
		Seed:           0x51a7f00d12345678,
	}
}

// QwenA3BDecodeConfig returns a Qwen-A3B-like decode configuration
// (hidden=2048, num_experts=64, top_k=8, moe_inter=768, shared_inter=768).
// Total float32 weight footprint is ~1.14 GiB (1170.5 MiB); active bytes read
// per batch-1 decode layer is ~162.5 MiB (170.4 MB).
func QwenA3BDecodeConfig() Config {
	return Config{
		HiddenDim:      2048,
		NumExperts:     64,
		TopK:           8,
		MoEInterDim:    768,
		SharedInterDim: 768,
		NormalizeTopK:  true,
		Seed:           0x9e3779b97f4a7c15,
	}
}

// Qwen435BA3BConfig returns the exact Qwen4-35B-A3B MoE layer geometry
// (H=2048, E=256, K=8, MI=512, SI=512, SoftmaxRouting, SiLU, 1 shared expert
// with scalar gate). Total float32 weight footprint is ~3.01 GiB; active bytes
// per batch-1 decode layer is ~111.0 MiB (116.4 MB).
func Qwen435BA3BConfig() Config {
	return Config{
		HiddenDim:      2048,
		NumExperts:     256,
		TopK:           8,
		MoEInterDim:    512,
		SharedInterDim: 512,
		NormalizeTopK:  true,
		Seed:           0x9e3779b97f4a7c15,
	}
}

// Validate checks that c has valid, kernel-compatible dimensions.
func (c Config) Validate() error {
	if c.HiddenDim <= 0 || c.HiddenDim%4 != 0 {
		return fmt.Errorf("metalmoe: HiddenDim (%d) must be a positive multiple of 4", c.HiddenDim)
	}
	if c.NumExperts <= 0 || c.NumExperts > 256 {
		return fmt.Errorf("metalmoe: NumExperts (%d) must be in [1, 256]", c.NumExperts)
	}
	if c.TopK <= 0 || c.TopK > c.NumExperts || c.TopK > 32 {
		return fmt.Errorf("metalmoe: TopK (%d) must be in [1, min(NumExperts=%d, 32)]", c.TopK, c.NumExperts)
	}
	if c.MoEInterDim <= 0 || c.MoEInterDim%4 != 0 {
		return fmt.Errorf("metalmoe: MoEInterDim (%d) must be a positive multiple of 4", c.MoEInterDim)
	}
	if c.SharedInterDim <= 0 || c.SharedInterDim%4 != 0 {
		return fmt.Errorf("metalmoe: SharedInterDim (%d) must be a positive multiple of 4", c.SharedInterDim)
	}
	return nil
}

// TotalWeightBytes returns the total float32 weight buffer footprint in bytes.
func (c Config) TotalWeightBytes() int64 {
	h := int64(c.HiddenDim)
	e := int64(c.NumExperts)
	mi := int64(c.MoEInterDim)
	si := int64(c.SharedInterDim)

	elems := e*h + // Router
		h + // SharedScalarGate
		3*si*h + // SharedGate + SharedUp + SharedDown
		3*e*mi*h // ExpertGate + ExpertUp + ExpertDown
	return elems * 4
}

// ActiveBytes returns the minimum algorithmic float32 bytes transferred
// (active weights read + input read + output written) for one batch-1 decode
// layer evaluation. This denominator is used for effective GB/s reporting.
func (c Config) ActiveBytes() int64 {
	h := int64(c.HiddenDim)
	e := int64(c.NumExperts)
	k := int64(c.TopK)
	mi := int64(c.MoEInterDim)
	si := int64(c.SharedInterDim)

	elems := h + // input vector x
		h + // output vector y
		e*h + // Router
		h + // SharedScalarGate
		3*si*h + // SharedGate + SharedUp + SharedDown
		3*k*mi*h // Active TopK ExpertGate + ExpertUp + ExpertDown
	return elems * 4
}

// Weights holds the float32 tensors for one MoE layer in row-major layout.
type Weights struct {
	// Router has shape [NumExperts, HiddenDim].
	Router []float32
	// SharedScalarGate has shape [HiddenDim].
	SharedScalarGate []float32
	// SharedGate has shape [SharedInterDim, HiddenDim].
	SharedGate []float32
	// SharedUp has shape [SharedInterDim, HiddenDim].
	SharedUp []float32
	// SharedDown has shape [HiddenDim, SharedInterDim].
	SharedDown []float32
	// ExpertGate has shape [NumExperts, MoEInterDim, HiddenDim].
	ExpertGate []float32
	// ExpertUp has shape [NumExperts, MoEInterDim, HiddenDim].
	ExpertUp []float32
	// ExpertDown has shape [NumExperts, HiddenDim, MoEInterDim].
	ExpertDown []float32
}

// NewSyntheticWeights deterministically generates synthetic float32 weights
// scaled by 1/sqrt(fan_in) so activations and router logits remain well-conditioned.
func NewSyntheticWeights(cfg Config) (*Weights, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	rng := rand.New(rand.NewPCG(cfg.Seed, cfg.Seed^0xa5a5a5a55a5a5a5a))

	h := cfg.HiddenDim
	e := cfg.NumExperts
	mi := cfg.MoEInterDim
	si := cfg.SharedInterDim

	scaleH := float32(1.0 / math.Sqrt(float64(h)))
	scaleSI := float32(1.0 / math.Sqrt(float64(si)))
	scaleMI := float32(1.0 / math.Sqrt(float64(mi)))

	w := &Weights{
		Router:           make([]float32, e*h),
		SharedScalarGate: make([]float32, h),
		SharedGate:       make([]float32, si*h),
		SharedUp:         make([]float32, si*h),
		SharedDown:       make([]float32, h*si),
		ExpertGate:       make([]float32, e*mi*h),
		ExpertUp:         make([]float32, e*mi*h),
		ExpertDown:       make([]float32, e*h*mi),
	}

	fillUniform(rng, w.Router, scaleH*2.0)
	fillUniform(rng, w.SharedScalarGate, scaleH*1.5)
	fillUniform(rng, w.SharedGate, scaleH)
	fillUniform(rng, w.SharedUp, scaleH)
	fillUniform(rng, w.SharedDown, scaleSI)
	fillUniform(rng, w.ExpertGate, scaleH)
	fillUniform(rng, w.ExpertUp, scaleH)
	fillUniform(rng, w.ExpertDown, scaleMI)

	return w, nil
}

// NewSyntheticInput generates a deterministic batch-1 input hidden state of length hiddenDim.
func NewSyntheticInput(hiddenDim int, seed uint64) []float32 {
	rng := rand.New(rand.NewPCG(seed, seed^0x3c6ef372fe94f82b))
	x := make([]float32, hiddenDim)
	fillUniform(rng, x, 1.0)
	return x
}

// fillUniform fills dst with deterministic uniform values in [-scale, +scale].
func fillUniform(rng *rand.Rand, dst []float32, scale float32) {
	const inv = 1.0 / float32(1<<23)
	s2 := scale * 2.0
	for i := range dst {
		// Use top 23 bits of Uint32 for fast, exact, reproducible float32 generation.
		u := float32(rng.Uint32()>>9) * inv
		dst[i] = u*s2 - scale
	}
}
