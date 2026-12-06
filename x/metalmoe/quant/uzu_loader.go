package quant

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
)

// UzuMoEFormat identifies the quantized weight representation of an Uzu MoE layer.
type UzuMoEFormat string

const (
	UzuMoEMiraiM UzuMoEFormat = "mirai-m"
	UzuMoEMiraiS UzuMoEFormat = "mirai-s"
)

// UzuTrellisProjection holds a zero-copy view over one Mirai-S (QTIP Gaussian
// Trellis) MoE expert projection directly backed by a SafetensorsFile mmap.
//
// All byte slices (Codes, ScalesBytes) alias the mmap region directly and can
// be passed straight to Metal buffer creation without intermediate copies.
type UzuTrellisProjection struct {
	NumExperts        int
	Rows              int
	Cols              int
	VectorWidth       int
	RestartColumns    int
	Codebook          TrellisCodebook
	TransitionBits    []uint32 // [NumExperts], each in [3, 10]
	ExpertByteOffsets []uint32 // [NumExperts], byte offset into Codes
	ExpertMetaTable   []uint32 // [2*NumExperts] pairs of (byte_offset, transition_bits) for GPU
	Codes             []byte   // zero-copy mmap slice of concatenated expert codes
	ScalesBytes       []byte   // zero-copy mmap slice of [NumExperts, Rows] F32 row scales
	Signs             []int32  // [Cols] Kronecker Hadamard input signs (+1 or -1)
}

// ExpertRowBytes returns the encoded byte width of one row for expert e.
func (p *UzuTrellisProjection) ExpertRowBytes(e int) int {
	f := TrellisFormat{
		VectorWidth:    p.VectorWidth,
		TransitionBits: int(p.TransitionBits[e]),
		RestartColumns: p.RestartColumns,
	}
	return f.RowBytes(p.Cols)
}

// ExpertCodes returns the zero-copy byte slice of trellis codes for expert e.
func (p *UzuTrellisProjection) ExpertCodes(e int) ([]byte, error) {
	if e < 0 || e >= p.NumExperts {
		return nil, fmt.Errorf("quant: expert index %d out of [0, %d)", e, p.NumExperts)
	}
	off := int(p.ExpertByteOffsets[e])
	size := p.Rows * p.ExpertRowBytes(e)
	if off+size > len(p.Codes) {
		return nil, fmt.Errorf("quant: expert %d code range [%d, %d) exceeds codes len %d", e, off, off+size, len(p.Codes))
	}
	return p.Codes[off : off+size : off+size], nil
}

// ExpertRowScales decodes the float32 row scales [Rows] for expert e.
func (p *UzuTrellisProjection) ExpertRowScales(e int) ([]float32, error) {
	if e < 0 || e >= p.NumExperts {
		return nil, fmt.Errorf("quant: expert index %d out of [0, %d)", e, p.NumExperts)
	}
	byteOff := e * p.Rows * 4
	byteEnd := byteOff + p.Rows*4
	if byteEnd > len(p.ScalesBytes) {
		return nil, fmt.Errorf("quant: expert %d scales range [%d, %d) exceeds scales len %d", e, byteOff, byteEnd, len(p.ScalesBytes))
	}
	out := make([]float32, p.Rows)
	for r := range p.Rows {
		out[r] = math.Float32frombits(binary.LittleEndian.Uint32(p.ScalesBytes[byteOff+4*r : byteOff+4*r+4]))
	}
	return out, nil
}

// DequantizeExpert decodes expert e into a row-major [Rows, Cols] float32 matrix
// in the Kronecker-rotated input basis, matching Uzu's moe_trellis.h exactly.
func (p *UzuTrellisProjection) DequantizeExpert(e int) ([]float32, error) {
	codes, err := p.ExpertCodes(e)
	if err != nil {
		return nil, err
	}
	scales, err := p.ExpertRowScales(e)
	if err != nil {
		return nil, err
	}
	tm := &TrellisMatrix{
		Rows: p.Rows,
		Cols: p.Cols,
		Format: TrellisFormat{
			VectorWidth:    p.VectorWidth,
			TransitionBits: int(p.TransitionBits[e]),
			RestartColumns: p.RestartColumns,
		},
		Codebook:  p.Codebook,
		Codes:     codes,
		RowScales: scales,
	}
	return tm.Dequantize()
}

// DequantizeExpertUnrotated decodes expert e and applies the inverse Kronecker
// Hadamard transform + input signs to each row, yielding dense weights in the
// original unrotated input basis.
func (p *UzuTrellisProjection) DequantizeExpertUnrotated(e int) ([]float32, error) {
	w, err := p.DequantizeExpert(e)
	if err != nil {
		return nil, err
	}
	for r := range p.Rows {
		if err := KroneckerHadamard(w[r*p.Cols:(r+1)*p.Cols], p.Signs, false); err != nil {
			return nil, err
		}
	}
	return w, nil
}

// KroneckerHadamard applies the normalized power-of-two Walsh-Hadamard transform
// matching Uzu's moe_trellis.h:trellis_rotate_row_4sg (H_(dim/32) x H_32 = H_dim).
// When forward is true it computes H_N(signs * v); when forward is false it
// computes signs * H_N(v), which is the exact inverse.
func KroneckerHadamard(v []float32, signs []int32, forward bool) error {
	n := len(v)
	if n == 0 || (n&(n-1)) != 0 {
		return fmt.Errorf("quant: KroneckerHadamard length %d must be a power of 2", n)
	}
	if signs != nil && len(signs) != n {
		return fmt.Errorf("quant: signs length %d != vector length %d", len(signs), n)
	}
	if forward && signs != nil {
		for i, s := range signs {
			v[i] *= float32(s)
		}
	}
	for stride := 1; stride < n; stride <<= 1 {
		for i := 0; i < n; i += 2 * stride {
			for j := range stride {
				a := v[i+j]
				b := v[i+j+stride]
				v[i+j] = a + b
				v[i+j+stride] = a - b
			}
		}
	}
	invSqrtN := float32(1.0 / math.Sqrt(float64(n)))
	for i := range v {
		v[i] *= invSqrtN
	}
	if !forward && signs != nil {
		for i, s := range signs {
			v[i] *= float32(s)
		}
	}
	return nil
}

// UzuMiraiMProjection holds a zero-copy view over one Mirai-M (U4, group_size=64,
// asymmetric, H32 input+output incoherence) MoE expert projection directly
// backed by a SafetensorsFile mmap.
type UzuMiraiMProjection struct {
	NumExperts      int
	Rows            int
	Cols            int
	Groups          int // ceil(Cols / 64)
	PaddedRows      int // next_multiple_of(Rows, 4)
	WeightsBytes    []byte  // zero-copy mmap slice [NumExperts, Rows, Cols/2] U8
	ScalesBytes     []byte  // zero-copy mmap slice [NumExperts, Groups, PaddedRows] BF16
	ZeroPointsBytes []byte  // zero-copy mmap slice [NumExperts, Groups, PaddedRows/2] U8
	InputSigns      []int32 // [Cols] H32 input signs
	OutputSigns     []int32 // [Rows] H32 output signs (shared across experts)
}

// DequantizeExpert decodes expert e from Uzu's transposed Mirai-M layout into a
// row-major [Rows, Cols] float32 matrix in the H32-rotated basis.
func (p *UzuMiraiMProjection) DequantizeExpert(e int) ([]float32, error) {
	if e < 0 || e >= p.NumExperts {
		return nil, fmt.Errorf("quant: expert index %d out of [0, %d)", e, p.NumExperts)
	}
	rowBytes := p.Cols / 2
	wBase := e * p.Rows * rowBytes
	sBase := e * p.Groups * p.PaddedRows * 2
	zBase := e * p.Groups * (p.PaddedRows / 2)

	out := make([]float32, p.Rows*p.Cols)
	for r := range p.Rows {
		wRow := p.WeightsBytes[wBase+r*rowBytes : wBase+(r+1)*rowBytes]
		dst := out[r*p.Cols : (r+1)*p.Cols]
		for g := range p.Groups {
			sIdx := sBase + (g*p.PaddedRows+r)*2
			scale := BF16ToFloat32(binary.LittleEndian.Uint16(p.ScalesBytes[sIdx : sIdx+2]))
			zByte := p.ZeroPointsBytes[zBase+g*(p.PaddedRows/2)+r/2]
			zp := float32((zByte >> uint((r%2)*4)) & 0xF)

			cStart := g * 64
			cEnd := min(cStart+64, p.Cols)
			for c := cStart; c < cEnd; c++ {
				b := wRow[c/2]
				code := (b >> uint((c%2)*4)) & 0xF
				dst[c] = scale * (float32(code) - zp)
			}
		}
	}
	return out, nil
}

// UzuMoELayer holds zero-copy views of all weights for one Uzu MoE layer so
// callers (such as x/metalmoe) can upload them directly into Metal buffers.
type UzuMoELayer struct {
	LayerIndex int
	Prefix     string
	Format     UzuMoEFormat
	HiddenDim  int
	InterDim   int
	NumRouted  int
	NumShared  int

	// Router weights [NumRouted, HiddenDim] BF16 (zero-copy mmap slice).
	RouterWeightsBF16 []byte
	RouterBiasBF16    []byte // nil if no router bias

	// Shared expert scalar gate [1, HiddenDim] BF16 (nil if absent).
	SharedGateWeightsBF16 []byte

	// Mirai-S (Trellis) projections (populated when Format == UzuMoEMiraiS).
	TrellisRoutedUp   *UzuTrellisProjection
	TrellisRoutedDown *UzuTrellisProjection
	TrellisSharedUp   *UzuTrellisProjection
	TrellisSharedDown *UzuTrellisProjection

	// Mirai-M (U4+g64+H32) projections (populated when Format == UzuMoEMiraiM).
	MiraiMRoutedUp   *UzuMiraiMProjection
	MiraiMRoutedDown *UzuMiraiMProjection
	MiraiMSharedUp   *UzuMiraiMProjection
	MiraiMSharedDown *UzuMiraiMProjection
}

// RouterFloat32 decodes RouterWeightsBF16 to [NumRouted * HiddenDim] float32.
func (l *UzuMoELayer) RouterFloat32() []float32 {
	return decodeBF16Slice(l.RouterWeightsBF16)
}

// SharedGateFloat32 decodes SharedGateWeightsBF16 to [HiddenDim] float32, or nil if absent.
func (l *UzuMoELayer) SharedGateFloat32() []float32 {
	if len(l.SharedGateWeightsBF16) == 0 {
		return nil
	}
	return decodeBF16Slice(l.SharedGateWeightsBF16)
}

func decodeBF16Slice(raw []byte) []float32 {
	out := make([]float32, len(raw)/2)
	for i := range out {
		out[i] = BF16ToFloat32(binary.LittleEndian.Uint16(raw[2*i : 2*i+2]))
	}
	return out
}

// JSON mirror of Uzu's AnyWeightMatrixSpec metadata entries.
type uzuWeightSpecEnvelope struct {
	Type              string                  `json:"type"`
	QuantizationSpec  *uzuWeightSpecEnvelope  `json:"quantization_spec,omitempty"`
	IncoherenceSpec   *uzuIncoherenceSpec     `json:"incoherence_spec,omitempty"`
	VectorWidth       int                     `json:"vector_width,omitempty"`
	TransitionBits    []uint32                `json:"transition_bits,omitempty"`
	RestartColumns    int                     `json:"restart_columns,omitempty"`
	Codebook          *uzuTrellisCodebookJSON `json:"codebook,omitempty"`
	Bits              int                     `json:"bits,omitempty"`
	GroupSize         int                     `json:"group_size,omitempty"`
	IsSymmetric       bool                    `json:"is_symmetric,omitempty"`
	Layout            string                  `json:"layout,omitempty"`
}

type uzuIncoherenceSpec struct {
	Type           string `json:"type"`
	BlockSize      int    `json:"block_size,omitempty"`
	ProcessingMode string `json:"processing_mode,omitempty"`
}

type uzuTrellisCodebookJSON struct {
	Scale   float32    `json:"scale"`
	Offsets [4]float32 `json:"offsets"`
}

// findMoELayerPrefix locates the dotted prefix for layer layerIdx's MoE body in sf.
func findMoELayerPrefix(sf *SafetensorsFile, layerIdx int) (string, error) {
	candidates := []string{
		fmt.Sprintf("transformer.layers.%d.mlp.body.", layerIdx),
		fmt.Sprintf("decoder.transformer.layers.%d.mlp.body.", layerIdx),
		fmt.Sprintf("language_model.transformer.layers.%d.mlp.body.", layerIdx),
		fmt.Sprintf("layers.%d.mlp.body.", layerIdx),
		fmt.Sprintf("transformer.layers.%d.mlp.", layerIdx),
	}
	for _, p := range candidates {
		if _, ok := sf.MetadataValue(p + "routed_experts.up_projection.weights.spec"); ok {
			return p, nil
		}
	}
	// Fallback scan of metadata keys for any matching layer index.
	suffix := fmt.Sprintf("layers.%d.mlp.body.routed_experts.up_projection.weights.spec", layerIdx)
	for k := range sf.metadata {
		if strings.HasSuffix(k, suffix) {
			return strings.TrimSuffix(k, "routed_experts.up_projection.weights.spec"), nil
		}
	}
	return "", fmt.Errorf("quant: MoE layer %d not found in %q", layerIdx, sf.path)
}

// LoadUzuMoELayer loads zero-copy views of one MoE layer (both Mirai-S Trellis
// and Mirai-M U4+g64+H32) from an Uzu-format SafetensorsFile.
func LoadUzuMoELayer(sf *SafetensorsFile, layerIdx int) (*UzuMoELayer, error) {
	if sf == nil {
		return nil, fmt.Errorf("quant: nil SafetensorsFile")
	}
	prefix, err := findMoELayerPrefix(sf, layerIdx)
	if err != nil {
		return nil, err
	}
	body := &ParameterTree{sf: sf, prefix: prefix}

	routedUpTree := body.Subtree("routed_experts").Subtree("up_projection").Subtree("weights")
	var upSpec uzuWeightSpecEnvelope
	if err := routedUpTree.MetadataJSON("spec", &upSpec); err != nil {
		return nil, err
	}

	layer := &UzuMoELayer{
		LayerIndex: layerIdx,
		Prefix:     prefix,
	}

	// Determine format from up_projection spec.
	switch {
	case isUzuTrellisSpec(&upSpec):
		layer.Format = UzuMoEMiraiS
		up, err := loadUzuTrellisProjection(routedUpTree, &upSpec)
		if err != nil {
			return nil, fmt.Errorf("quant: layer %d routed_experts.up: %w", layerIdx, err)
		}
		downTree := body.Subtree("routed_experts").Subtree("down_projection").Subtree("weights")
		var downSpec uzuWeightSpecEnvelope
		if err := downTree.MetadataJSON("spec", &downSpec); err != nil {
			return nil, err
		}
		down, err := loadUzuTrellisProjection(downTree, &downSpec)
		if err != nil {
			return nil, fmt.Errorf("quant: layer %d routed_experts.down: %w", layerIdx, err)
		}
		layer.NumRouted = up.NumExperts
		layer.HiddenDim = up.Cols
		layer.InterDim = up.Rows / 2
		layer.TrellisRoutedUp = up
		layer.TrellisRoutedDown = down

		// Optional shared experts.
		sharedUpTree := body.Subtree("shared_experts").Subtree("up_projection").Subtree("weights")
		if sharedUpTree.HasMetadata("spec") {
			var sUpSpec, sDownSpec uzuWeightSpecEnvelope
			if err := sharedUpTree.MetadataJSON("spec", &sUpSpec); err != nil {
				return nil, err
			}
			sUp, err := loadUzuTrellisProjection(sharedUpTree, &sUpSpec)
			if err != nil {
				return nil, fmt.Errorf("quant: layer %d shared_experts.up: %w", layerIdx, err)
			}
			sharedDownTree := body.Subtree("shared_experts").Subtree("down_projection").Subtree("weights")
			if err := sharedDownTree.MetadataJSON("spec", &sDownSpec); err != nil {
				return nil, err
			}
			sDown, err := loadUzuTrellisProjection(sharedDownTree, &sDownSpec)
			if err != nil {
				return nil, fmt.Errorf("quant: layer %d shared_experts.down: %w", layerIdx, err)
			}
			layer.NumShared = sUp.NumExperts
			layer.TrellisSharedUp = sUp
			layer.TrellisSharedDown = sDown
		}

		// Router & optional shared gate (unrotated BF16 for Mirai-S).
		routerRaw, _, err := body.Subtree("router").Subtree("weights").TensorBytes("weights", []int{layer.NumRouted, layer.HiddenDim}, DTypeBF16)
		if err != nil {
			return nil, err
		}
		layer.RouterWeightsBF16 = routerRaw
		if biasRaw, _, err := body.Subtree("router").TensorBytes("biases", []int{layer.NumRouted}, DTypeBF16); err == nil {
			layer.RouterBiasBF16 = biasRaw
		}
		if gateRaw, _, err := body.Subtree("gate").Subtree("weights").TensorBytes("weights", []int{1, layer.HiddenDim}, DTypeBF16); err == nil {
			layer.SharedGateWeightsBF16 = gateRaw
		}

	case isUzuMiraiMSpec(&upSpec):
		layer.Format = UzuMoEMiraiM
		up, err := loadUzuMiraiMProjection(routedUpTree)
		if err != nil {
			return nil, fmt.Errorf("quant: layer %d routed_experts.up: %w", layerIdx, err)
		}
		downTree := body.Subtree("routed_experts").Subtree("down_projection").Subtree("weights")
		down, err := loadUzuMiraiMProjection(downTree)
		if err != nil {
			return nil, fmt.Errorf("quant: layer %d routed_experts.down: %w", layerIdx, err)
		}
		layer.NumRouted = up.NumExperts
		layer.HiddenDim = up.Cols
		layer.InterDim = up.Rows / 2
		layer.MiraiMRoutedUp = up
		layer.MiraiMRoutedDown = down

		sharedUpTree := body.Subtree("shared_experts").Subtree("up_projection").Subtree("weights")
		if sharedUpTree.HasMetadata("spec") {
			sUp, err := loadUzuMiraiMProjection(sharedUpTree)
			if err != nil {
				return nil, fmt.Errorf("quant: layer %d shared_experts.up: %w", layerIdx, err)
			}
			sharedDownTree := body.Subtree("shared_experts").Subtree("down_projection").Subtree("weights")
			sDown, err := loadUzuMiraiMProjection(sharedDownTree)
			if err != nil {
				return nil, fmt.Errorf("quant: layer %d shared_experts.down: %w", layerIdx, err)
			}
			layer.NumShared = sUp.NumExperts
			layer.MiraiMSharedUp = sUp
			layer.MiraiMSharedDown = sDown
		}

		// Router & optional shared gate (H32-rotated BF16 under quantized.weights for Mirai-M).
		routerTree := body.Subtree("router").Subtree("weights")
		routerRaw, _, err := routerTree.Subtree("quantized").TensorBytes("weights", []int{layer.NumRouted, layer.HiddenDim}, DTypeBF16)
		if err != nil {
			// Fallback to unrotated router if present.
			routerRaw, _, err = routerTree.TensorBytes("weights", []int{layer.NumRouted, layer.HiddenDim}, DTypeBF16)
			if err != nil {
				return nil, err
			}
		}
		layer.RouterWeightsBF16 = routerRaw
		if biasRaw, _, err := body.Subtree("router").TensorBytes("biases", []int{layer.NumRouted}, DTypeBF16); err == nil {
			layer.RouterBiasBF16 = biasRaw
		}
		gateTree := body.Subtree("gate").Subtree("weights")
		if gateRaw, _, err := gateTree.Subtree("quantized").TensorBytes("weights", []int{1, layer.HiddenDim}, DTypeBF16); err == nil {
			layer.SharedGateWeightsBF16 = gateRaw
		} else if gateRaw, _, err := gateTree.TensorBytes("weights", []int{1, layer.HiddenDim}, DTypeBF16); err == nil {
			layer.SharedGateWeightsBF16 = gateRaw
		}

	default:
		return nil, fmt.Errorf("quant: unsupported MoE spec type %q at %s", upSpec.Type, prefix)
	}

	return layer, nil
}

func isUzuTrellisSpec(s *uzuWeightSpecEnvelope) bool {
	if s == nil {
		return false
	}
	if s.Type == "QtipGaussianExpertsSpec" {
		return true
	}
	if s.Type == "HybridSpec" && s.QuantizationSpec != nil && s.QuantizationSpec.Type == "QtipGaussianExpertsSpec" {
		return true
	}
	return false
}

func isUzuMiraiMSpec(s *uzuWeightSpecEnvelope) bool {
	if s == nil {
		return false
	}
	if s.Type == "HybridSpec" && s.QuantizationSpec != nil && s.QuantizationSpec.Type == "IntSpec" {
		return s.QuantizationSpec.Bits == 4 && s.QuantizationSpec.GroupSize == 64 && !s.QuantizationSpec.IsSymmetric
	}
	return false
}

func loadUzuTrellisProjection(tree *ParameterTree, env *uzuWeightSpecEnvelope) (*UzuTrellisProjection, error) {
	qs := env
	if env.Type == "HybridSpec" && env.QuantizationSpec != nil {
		qs = env.QuantizationSpec
	}
	if qs.Codebook == nil {
		return nil, fmt.Errorf("missing trellis codebook in spec")
	}
	q := tree.Subtree("quantized")
	scalesRaw, scalesMeta, err := q.TensorBytes("scales", nil, DTypeF32)
	if err != nil {
		return nil, err
	}
	if len(scalesMeta.Shape) != 2 {
		return nil, fmt.Errorf("trellis scales shape %v, want 2D [experts, rows]", scalesMeta.Shape)
	}
	numExperts, rows := scalesMeta.Shape[0], scalesMeta.Shape[1]
	if len(qs.TransitionBits) != numExperts {
		return nil, fmt.Errorf("transition_bits len %d != numExperts %d", len(qs.TransitionBits), numExperts)
	}
	signs, err := tree.ReadInt32("incoherence_signs.signs", nil)
	if err != nil {
		return nil, err
	}
	cols := len(signs)
	orth, err := tree.ReadFloat32("incoherence_signs.orthogonal_factor", []int{1, 1})
	if err != nil {
		return nil, err
	}
	if len(orth) != 1 || orth[0] != 1.0 {
		return nil, fmt.Errorf("unexpected trellis orthogonal_factor %v (want [1.0])", orth)
	}

	offsets := make([]uint32, numExperts)
	metaTable := make([]uint32, 2*numExperts)
	var totalOffset uint32
	for e, tb := range qs.TransitionBits {
		if tb < 3 || tb > 10 {
			return nil, fmt.Errorf("expert %d transition_bits=%d out of [3, 10]", e, tb)
		}
		offsets[e] = totalOffset
		metaTable[2*e] = totalOffset
		metaTable[2*e+1] = tb
		f := TrellisFormat{
			VectorWidth:    qs.VectorWidth,
			TransitionBits: int(tb),
			RestartColumns: qs.RestartColumns,
		}
		if err := f.Validate(cols); err != nil {
			return nil, err
		}
		totalOffset += uint32(rows * f.RowBytes(cols))
	}

	codesRaw, _, err := q.TensorBytes("codes", []int{int(totalOffset)}, DTypeU8)
	if err != nil {
		return nil, err
	}
	tbCopy := slices.Clone(qs.TransitionBits)
	return &UzuTrellisProjection{
		NumExperts:        numExperts,
		Rows:              rows,
		Cols:              cols,
		VectorWidth:       qs.VectorWidth,
		RestartColumns:    qs.RestartColumns,
		Codebook:          TrellisCodebook{Scale: qs.Codebook.Scale, Offsets: qs.Codebook.Offsets},
		TransitionBits:    tbCopy,
		ExpertByteOffsets: offsets,
		ExpertMetaTable:   metaTable,
		Codes:             codesRaw,
		ScalesBytes:       scalesRaw,
		Signs:             signs,
	}, nil
}

func loadUzuMiraiMProjection(tree *ParameterTree) (*UzuMiraiMProjection, error) {
	q := tree.Subtree("quantized")
	wRaw, wMeta, err := q.TensorBytes("weights", nil, DTypeU8)
	if err != nil {
		return nil, err
	}
	if len(wMeta.Shape) != 3 {
		return nil, fmt.Errorf("mirai-m weights shape %v, want 3D [experts, rows, cols/2]", wMeta.Shape)
	}
	numExperts, rows, cols := wMeta.Shape[0], wMeta.Shape[1], wMeta.Shape[2]*2
	groups := (cols + 63) / 64
	paddedRows := ((rows + 3) / 4) * 4

	sRaw, _, err := q.TensorBytes("scales", []int{numExperts, groups, paddedRows}, DTypeBF16)
	if err != nil {
		return nil, err
	}
	zRaw, _, err := q.TensorBytes("zero_points", []int{numExperts, groups, paddedRows / 2}, DTypeU8)
	if err != nil {
		return nil, err
	}
	inSigns, err := tree.ReadInt32("incoherence_signs.input_signs", []int{cols})
	if err != nil {
		return nil, err
	}
	outSignsAll, err := tree.ReadInt32("incoherence_signs.output_signs", []int{numExperts, rows})
	if err != nil {
		return nil, err
	}
	outSigns := slices.Clone(outSignsAll[:rows])
	return &UzuMiraiMProjection{
		NumExperts:      numExperts,
		Rows:            rows,
		Cols:            cols,
		Groups:          groups,
		PaddedRows:      paddedRows,
		WeightsBytes:    wRaw,
		ScalesBytes:     sRaw,
		ZeroPointsBytes: zRaw,
		InputSigns:      inSigns,
		OutputSigns:     outSigns,
	}, nil
}

// TensorGroupStats summarizes the tensor count and total payload bytes for one
// semantic component of a safetensors model file.
type TensorGroupStats struct {
	Group   string
	Tensors int
	Bytes   int64
}

// SafetensorsBreakdown summarizes a model's exact byte composition by component.
type SafetensorsBreakdown struct {
	Path             string
	FileSize         int64
	HeaderSize       int64
	TotalTensors     int
	TotalTensorBytes int64
	Groups           []TensorGroupStats
}

// AnalyzeSafetensors classifies every tensor in sf into architectural groups
// (vision_encoder, embeddings, lm_head, attention_deltanet, moe_router,
// moe_routed_experts, moe_shared_experts, dense_mlp, speculator, norms, other)
// and computes exact byte totals.
func AnalyzeSafetensors(sf *SafetensorsFile) SafetensorsBreakdown {
	order := []string{
		"token_embeddings",
		"lm_head",
		"ngram_embeddings",
		"vision_encoder",
		"attention_deltanet",
		"moe_router",
		"moe_routed_experts",
		"moe_shared_experts",
		"gated_residual",
		"dense_mlp",
		"speculator",
		"norms",
		"other",
	}
	byGroup := make(map[string]*TensorGroupStats, len(order))
	for _, g := range order {
		byGroup[g] = &TensorGroupStats{Group: g}
	}

	var totalBytes int64
	for _, name := range sf.names {
		m := sf.tensors[name]
		b := m.NumBytes()
		totalBytes += b
		g := classifyUzuTensor(name)
		st := byGroup[g]
		st.Tensors++
		st.Bytes += b
	}

	groups := make([]TensorGroupStats, 0, len(order))
	for _, g := range order {
		if st := byGroup[g]; st.Tensors > 0 {
			groups = append(groups, *st)
		}
	}
	return SafetensorsBreakdown{
		Path:             sf.path,
		FileSize:         sf.fileSize,
		HeaderSize:       sf.headerSize,
		TotalTensors:     len(sf.names),
		TotalTensorBytes: totalBytes,
		Groups:           groups,
	}
}

func classifyUzuTensor(name string) string {
	switch {
	case strings.HasPrefix(name, "vision.") || strings.Contains(name, ".vision.") || strings.HasPrefix(name, "vision_"):
		return "vision_encoder"
	case strings.Contains(name, "ngram_embedding"):
		return "ngram_embeddings"
	case strings.HasPrefix(name, "speculator.") || strings.HasPrefix(name, "dflash.") || strings.Contains(name, "speculator"):
		return "speculator"
	case strings.Contains(name, "routed_experts"):
		return "moe_routed_experts"
	case strings.Contains(name, "shared_experts") || strings.Contains(name, ".mlp.body.gate."):
		return "moe_shared_experts"
	case strings.Contains(name, ".mlp.body.router.") || strings.Contains(name, ".mlp.body.expert_bias"):
		return "moe_router"
	case strings.Contains(name, ".connection."):
		return "gated_residual"
	case strings.Contains(name, ".mlp."):
		return "dense_mlp"
	case strings.Contains(name, ".mixer.") || strings.Contains(name, ".attention.") || strings.Contains(name, ".delta_net.") || strings.Contains(name, ".short_conv."):
		return "attention_deltanet"
	case strings.Contains(name, "output_embedding") || strings.Contains(name, "readout") || strings.Contains(name, "lm_head"):
		return "lm_head"
	case strings.Contains(name, "embedding"):
		return "token_embeddings"
	case strings.Contains(name, "norm"):
		return "norms"
	default:
		return "other"
	}
}

// Unused import guard for json in case callers inspect raw specs.
var _ = json.Valid
