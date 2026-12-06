package quant

import "fmt"

// MatrixScheme describes the storage cost of a quantized linear weight matrix.
type MatrixScheme struct {
	Name        string
	CodeBits    float64 // raw code bits per weight (e.g. 4.0, 3.0, 2.0, 2.5)
	ScaleBits   float64 // scale metadata bits per weight (e.g. 16/64 = 0.25 for BF16 g=64)
	ZeroBits    float64 // zero-point / bias metadata bits per weight (e.g. 4/64 = 0.0625)
	RowOverhead int     // fixed extra bits per output row (e.g. 16 for trellis initial state)
}

// EffectiveBPW returns the effective bits per weight for a matrix with cols input columns.
func (s MatrixScheme) EffectiveBPW(cols int) float64 {
	rowExtra := 0.0
	if cols > 0 && s.RowOverhead > 0 {
		rowExtra = float64(s.RowOverhead) / float64(cols)
	}
	return s.CodeBits + s.ScaleBits + s.ZeroBits + rowExtra
}

// Bytes returns the storage size in bytes for a [rows, cols] matrix.
func (s MatrixScheme) Bytes(rows, cols int) int64 {
	bits := float64(rows) * float64(cols) * s.EffectiveBPW(cols)
	return int64((bits + 7) / 8)
}

// Common quantization schemes for MoE footprint modeling.
var (
	SchemeBF16 = MatrixScheme{Name: "bf16", CodeBits: 16}
	SchemeQ8G64 = MatrixScheme{
		Name:      "u8_g64",
		CodeBits:  8,
		ScaleBits: 16.0 / 64.0,
		ZeroBits:  8.0 / 64.0,
	}
	// SchemeMiraiM matches Uzu's MoeExpertFormat::MiraiM:
	// U4, group_size=64, BF16 scales, packed 4-bit zero points + H32 signs.
	SchemeMiraiM = MatrixScheme{
		Name:      "mirai-m_u4_g64",
		CodeBits:  4,
		ScaleBits: 16.0 / 64.0,
		ZeroBits:  4.0 / 64.0,
	}
	SchemeU3G64 = MatrixScheme{
		Name:      "u3_g64",
		CodeBits:  3,
		ScaleBits: 16.0 / 64.0,
		ZeroBits:  3.0 / 64.0,
	}
	SchemeU2G64 = MatrixScheme{
		Name:      "u2_g64",
		CodeBits:  2,
		ScaleBits: 16.0 / 64.0,
		ZeroBits:  2.0 / 64.0,
	}
)

// SchemeMiraiSTrellis returns the storage scheme for Uzu's QTIP-style trellis
// format with VectorWidth=2, average transition_bits avgT (effective code rate
// avgT/2 bpw), 16-bit initial state per row, and float32 per-row scale.
func SchemeMiraiSTrellis(avgT float64) MatrixScheme {
	return MatrixScheme{
		Name:        fmt.Sprintf("mirai-s_v2_t%.2f", avgT),
		CodeBits:    avgT / 2.0,
		RowOverhead: 16 + 32, // 16-bit initial trellis state + 32-bit float row scale
	}
}

// MoESpec describes the parameter geometry of a sparse Mixture-of-Experts
// transformer for memory footprint and decode bandwidth modeling.
type MoESpec struct {
	Name               string
	NumLayers          int
	HiddenDim          int
	VocabSize          int
	TiedEmbeddings     bool
	AttnParamsPerLayer int64 // Q/K/V/O or hybrid GDN+attention projections per layer
	NumRoutedExperts   int
	TopK               int
	RoutedInterDim     int // per-expert SwiGLU intermediate dim (3 matrices: gate, up, down)
	NumSharedExperts   int
	SharedInterDim     int // shared-expert SwiGLU intermediate dim (3 matrices)
	HasSharedGate      bool
}

// Qwen35BA3B returns an architectural parameter spec representative of a
// Qwen-35B-A3B-class hybrid MoE model (~35B total params, ~3B active params).
func Qwen35BA3B() MoESpec {
	return MoESpec{
		Name:               "Qwen-35B-A3B-class",
		NumLayers:          40,
		HiddenDim:          2048,
		VocabSize:          248320,
		TiedEmbeddings:     false,
		AttnParamsPerLayer: 18_874_368, // ~18.9M/layer (GQA / GDN hybrid projections)
		NumRoutedExperts:   256,
		TopK:               8,
		RoutedInterDim:     512, // 3 * 2048 * 512 = 3.145M/expert * 256 * 40 = 32.2B routed
		NumSharedExperts:   1,
		SharedInterDim:     512,
		HasSharedGate:      true,
	}
}

// PrecisionPlan assigns a quantization scheme to each model component.
type PrecisionPlan struct {
	Name              string
	Embedding         MatrixScheme
	LMHead            MatrixScheme
	Attention         MatrixScheme
	Router            MatrixScheme
	SharedExperts     MatrixScheme
	RoutedExperts     MatrixScheme
	KVCacheBytesPerTok int64
	ContextLen        int
}

// FootprintReport summarizes parameter counts, static weight footprint, runtime
// KV cache, effective bits per weight, and single-token decode bandwidth demand.
type FootprintReport struct {
	ModelName           string
	PlanName            string
	TotalParams         int64
	ActiveParams        int64
	EmbeddingBytes      int64
	LMHeadBytes         int64
	AttentionBytes      int64
	RouterBytes         int64
	SharedExpertBytes   int64
	RoutedExpertBytes   int64
	TotalWeightBytes    int64
	KVCacheBytes        int64
	TotalRuntimeBytes   int64
	EffectiveBPW        float64
	ActiveBytesPerToken int64
	M4MaxRooflineTokS   float64 // theoretical ceiling at 546 GB/s
}

// Footprint computes the exact memory footprint and decode bandwidth roofline
// for spec under plan.
func (spec MoESpec) Footprint(plan PrecisionPlan) FootprintReport {
	embedParams := int64(spec.VocabSize) * int64(spec.HiddenDim)
	lmHeadParams := int64(0)
	if !spec.TiedEmbeddings {
		lmHeadParams = embedParams
	}
	attnParams := int64(spec.NumLayers) * spec.AttnParamsPerLayer
	routerPerLayer := int64(spec.NumRoutedExperts) * int64(spec.HiddenDim)
	if spec.HasSharedGate {
		routerPerLayer += int64(spec.HiddenDim)
	}
	routerParams := int64(spec.NumLayers) * routerPerLayer

	// SwiGLU expert has gate [inter, hidden], up [inter, hidden], down [hidden, inter].
	sharedPerExpert := 3 * int64(spec.HiddenDim) * int64(spec.SharedInterDim)
	sharedParams := int64(spec.NumLayers) * int64(spec.NumSharedExperts) * sharedPerExpert

	routedPerExpert := 3 * int64(spec.HiddenDim) * int64(spec.RoutedInterDim)
	routedParams := int64(spec.NumLayers) * int64(spec.NumRoutedExperts) * routedPerExpert

	totalParams := embedParams + lmHeadParams + attnParams + routerParams + sharedParams + routedParams
	activeRoutedParams := int64(spec.NumLayers) * int64(spec.TopK) * routedPerExpert
	activeParams := lmHeadParams + attnParams + routerParams + sharedParams + activeRoutedParams

	embedBytes := plan.Embedding.Bytes(spec.VocabSize, spec.HiddenDim)
	lmHeadBytes := int64(0)
	if !spec.TiedEmbeddings {
		lmHeadBytes = plan.LMHead.Bytes(spec.VocabSize, spec.HiddenDim)
	}
	attnBytes := int64(spec.NumLayers) * int64((float64(spec.AttnParamsPerLayer)*plan.Attention.EffectiveBPW(spec.HiddenDim)+7)/8)
	routerBytes := int64(spec.NumLayers) * plan.Router.Bytes(spec.NumRoutedExperts+btoi(spec.HasSharedGate), spec.HiddenDim)

	sharedUpBytes := plan.SharedExperts.Bytes(2*spec.SharedInterDim, spec.HiddenDim)
	sharedDownBytes := plan.SharedExperts.Bytes(spec.HiddenDim, spec.SharedInterDim)
	sharedBytes := int64(spec.NumLayers) * int64(spec.NumSharedExperts) * (sharedUpBytes + sharedDownBytes)

	routedUpBytes := plan.RoutedExperts.Bytes(2*spec.RoutedInterDim, spec.HiddenDim)
	routedDownBytes := plan.RoutedExperts.Bytes(spec.HiddenDim, spec.RoutedInterDim)
	routedOneExpertBytes := routedUpBytes + routedDownBytes
	routedBytes := int64(spec.NumLayers) * int64(spec.NumRoutedExperts) * routedOneExpertBytes

	totalWeightBytes := embedBytes + lmHeadBytes + attnBytes + routerBytes + sharedBytes + routedBytes
	kvBytes := plan.KVCacheBytesPerTok * int64(plan.ContextLen)
	totalRuntimeBytes := totalWeightBytes + kvBytes

	activeBytes := lmHeadBytes + attnBytes + routerBytes + sharedBytes +
		int64(spec.NumLayers)*int64(spec.TopK)*routedOneExpertBytes + kvBytes

	const m4MaxBandwidthBytesPerSec = 546e9
	roofline := 0.0
	if activeBytes > 0 {
		roofline = m4MaxBandwidthBytesPerSec / float64(activeBytes)
	}

	effBPW := 0.0
	if totalParams > 0 {
		effBPW = float64(totalWeightBytes) * 8.0 / float64(totalParams)
	}

	return FootprintReport{
		ModelName:           spec.Name,
		PlanName:            plan.Name,
		TotalParams:         totalParams,
		ActiveParams:        activeParams,
		EmbeddingBytes:      embedBytes,
		LMHeadBytes:         lmHeadBytes,
		AttentionBytes:      attnBytes,
		RouterBytes:         routerBytes,
		SharedExpertBytes:   sharedBytes,
		RoutedExpertBytes:   routedBytes,
		TotalWeightBytes:    totalWeightBytes,
		KVCacheBytes:        kvBytes,
		TotalRuntimeBytes:   totalRuntimeBytes,
		EffectiveBPW:        effBPW,
		ActiveBytesPerToken: activeBytes,
		M4MaxRooflineTokS:   roofline,
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}
