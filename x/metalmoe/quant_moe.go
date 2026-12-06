package metalmoe

import (
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/tmc/apple/x/metalmoe/quant"
)

// QuantFormat selects the fused quantized dequant-GEMV format for MoE weights.
type QuantFormat uint32

const (
	// QuantMiraiM uses 4-bit asymmetric group quantization (g=64 or g=32,
	// BF16 scales, packed U4 zero-points) with block-32 Walsh-Hadamard (H32)
	// incoherence rotation and zero-LUT BF16+128 bit-twiddle unpacking.
	QuantMiraiM QuantFormat = 1
	// QuantMiraiS uses QTIP Gaussian Trellis quantization (Tape-2 bit-reversed
	// stream, zero-LUT algebraic hash codebook) with Kronecker Hadamard
	// (H_(dim/32) x H_32) incoherence rotation.
	QuantMiraiS QuantFormat = 2
)

// String returns a human-readable name for f.
func (f QuantFormat) String() string {
	switch f {
	case QuantMiraiM:
		return "mirai-m-u4-h32"
	case QuantMiraiS:
		return "mirai-s-trellis"
	default:
		return fmt.Sprintf("QuantFormat(%d)", uint32(f))
	}
}

// U4Matrix stores a row-major [Rows, Cols] weight matrix quantized to 4-bit
// unsigned codes with per-group BF16 scales and 4-bit packed zero points.
// Optional Signs of length Cols (+1 or -1) enable block-32 Hadamard rotation.
type U4Matrix struct {
	Rows       int
	Cols       int
	GroupSize  int      // 32 or 64
	Weights    []byte   // [Rows * (Cols/2)], LSB-first 4-bit nibbles
	Scales     []uint16 // [Rows * NumGroups], BF16
	ZeroPoints []byte   // [Rows * ((NumGroups+1)/2)], LSB-first 4-bit nibbles
	Signs      []int32  // [Cols], +1 or -1 (nil disables H32 rotation)
}

// NumGroups returns the number of quantization groups per row.
func (m *U4Matrix) NumGroups() int {
	return m.Cols / m.GroupSize
}

// StorageBytes returns the on-device byte footprint of the matrix (weights +
// BF16 scales + packed 4-bit zero points).
func (m *U4Matrix) StorageBytes() int64 {
	return int64(len(m.Weights)) + int64(len(m.Scales))*2 + int64(len(m.ZeroPoints))
}

// TrellisExpertMeta locates one expert's Tape-2 code stream inside a
// TrellisExpertBank. Matches the 8-byte uint2(byte_offset, transition_bits)
// descriptor layout used by the Metal kernel.
type TrellisExpertMeta struct {
	ByteOffset     uint32
	TransitionBits uint32
}

// TrellisExpertBank stores NumExperts matrices of shape [Rows, Cols] encoded
// in Tape-2 QTIP Gaussian Trellis format with optional per-expert transition
// bit width T in [3, 10].
type TrellisExpertBank struct {
	NumExperts     int
	Rows           int
	Cols           int
	VectorWidth    int // 2 or 4
	RestartColumns int // 0 (connected) or 64
	Codebook       quant.TrellisCodebook
	Meta           []TrellisExpertMeta // [NumExperts]
	Codes          []byte              // concatenated 16B-aligned expert code blobs
	RowScales      []float32           // [NumExperts * Rows]
	Signs          []int32             // [Cols], +1 or -1 (nil disables Kronecker Hadamard)
}

// ExpertRowBytes returns the encoded byte stride of one row for transition width T.
func (b *TrellisExpertBank) ExpertRowBytes(transitionBits int) int {
	f := quant.TrellisFormat{
		VectorWidth:    b.VectorWidth,
		TransitionBits: transitionBits,
		RestartColumns: b.RestartColumns,
	}
	return f.RowBytes(b.Cols)
}

// ActiveExpertBytes returns the on-device bytes read for a single active expert.
func (b *TrellisExpertBank) ActiveExpertBytes(expert int) int64 {
	t := int(b.Meta[expert].TransitionBits)
	return int64(b.Rows*b.ExpertRowBytes(t)) + int64(b.Rows)*4
}

// TotalStorageBytes returns the total on-device byte footprint of all experts.
func (b *TrellisExpertBank) TotalStorageBytes() int64 {
	return int64(len(b.Codes)) + int64(len(b.RowScales))*4 + int64(len(b.Meta))*8 + 20
}

// QuantWeights holds quantized weights for one MoE layer. Router and
// SharedScalarGate remain in FP32 (tiny footprint, high routing sensitivity).
type QuantWeights struct {
	Format           QuantFormat
	Router           []float32 // [E, H]
	SharedScalarGate []float32 // [H]

	// Mirai-M (QuantMiraiM) fields:
	U4SharedGate *U4Matrix // [SI, H]
	U4SharedUp   *U4Matrix // [SI, H]
	U4SharedDown *U4Matrix // [H, SI]
	U4ExpertGate *U4Matrix // [E*MI, H]
	U4ExpertUp   *U4Matrix // [E*MI, H]
	U4ExpertDown *U4Matrix // [E*H, MI]

	// Mirai-S (QuantMiraiS) fields:
	TrSharedGate *TrellisExpertBank // [1, SI, H]
	TrSharedUp   *TrellisExpertBank // [1, SI, H]
	TrSharedDown *TrellisExpertBank // [1, H, SI]
	TrExpertGate *TrellisExpertBank // [E, MI, H]
	TrExpertUp   *TrellisExpertBank // [E, MI, H]
	TrExpertDown *TrellisExpertBank // [E, H, MI]
}

// TotalWeightBytes returns the total on-device weight footprint in bytes.
func (w *QuantWeights) TotalWeightBytes() int64 {
	base := int64(len(w.Router)+len(w.SharedScalarGate)) * 4
	switch w.Format {
	case QuantMiraiM:
		return base +
			w.U4SharedGate.StorageBytes() + w.U4SharedUp.StorageBytes() + w.U4SharedDown.StorageBytes() +
			w.U4ExpertGate.StorageBytes() + w.U4ExpertUp.StorageBytes() + w.U4ExpertDown.StorageBytes()
	case QuantMiraiS:
		total := base + w.TrSharedGate.TotalStorageBytes() + w.TrSharedDown.TotalStorageBytes() +
			w.TrExpertGate.TotalStorageBytes() + w.TrExpertDown.TotalStorageBytes()
		if w.TrSharedUp != w.TrSharedGate {
			total += w.TrSharedUp.TotalStorageBytes()
		}
		if w.TrExpertUp != w.TrExpertGate {
			total += w.TrExpertUp.TotalStorageBytes()
		}
		return total
	default:
		return base
	}
}

// ActiveBytes returns the minimum algorithmic bytes transferred (active
// quantized weights + router + scalar gate + input + output) for one batch-1
// decode layer evaluation.
func (w *QuantWeights) ActiveBytes(cfg Config) int64 {
	h := int64(cfg.HiddenDim)
	k := int64(cfg.TopK)
	base := (h + h + int64(len(w.Router)) + int64(len(w.SharedScalarGate))) * 4
	switch w.Format {
	case QuantMiraiM:
		sharedBytes := w.U4SharedGate.StorageBytes() + w.U4SharedUp.StorageBytes() + w.U4SharedDown.StorageBytes()
		perExpert := (w.U4ExpertGate.StorageBytes() + w.U4ExpertUp.StorageBytes() + w.U4ExpertDown.StorageBytes()) / int64(cfg.NumExperts)
		return base + sharedBytes + k*perExpert
	case QuantMiraiS:
		sharedBytes := w.TrSharedGate.ActiveExpertBytes(0) + w.TrSharedDown.ActiveExpertBytes(0)
		if w.TrSharedUp != w.TrSharedGate {
			sharedBytes += w.TrSharedUp.ActiveExpertBytes(0)
		}
		// Average active expert bytes (exact when uniform T; representative when mixed T).
		var sumExpert int64
		for e := range cfg.NumExperts {
			sumExpert += w.TrExpertGate.ActiveExpertBytes(e) + w.TrExpertDown.ActiveExpertBytes(e)
			if w.TrExpertUp != w.TrExpertGate {
				sumExpert += w.TrExpertUp.ActiveExpertBytes(e)
			}
		}
		avgExpert := sumExpert / int64(cfg.NumExperts)
		return base + sharedBytes + k*avgExpert
	default:
		return base
	}
}

func float32ToBF16(f float32) uint16 {
	u := math.Float32bits(f)
	// Round-to-nearest-even to BF16.
	rounding := uint32(0x7FFF) + ((u >> 16) & 1)
	return uint16((u + rounding) >> 16)
}

func bf16ToFloat32(b uint16) float32 {
	return math.Float32frombits(uint32(b) << 16)
}

// QuantizeU4H32 applies optional block-32 Hadamard rotation (H32(signs * row))
// to each row of a [rows, cols] float32 matrix and quantizes it to Mirai-M
// 4-bit asymmetric group format (BF16 scales, packed 4-bit zero points).
func QuantizeU4H32(weights []float32, rows, cols, groupSize int, signs []int32) (*U4Matrix, error) {
	if rows <= 0 || cols <= 0 || cols%groupSize != 0 || (groupSize != 32 && groupSize != 64) {
		return nil, fmt.Errorf("metalmoe: invalid U4 shape [%d, %d] g=%d", rows, cols, groupSize)
	}
	if len(weights) != rows*cols {
		return nil, fmt.Errorf("metalmoe: weights len %d != %d", len(weights), rows*cols)
	}
	if signs != nil && len(signs) != cols {
		return nil, fmt.Errorf("metalmoe: signs len %d != cols %d", len(signs), cols)
	}

	rotated := make([]float32, len(weights))
	copy(rotated, weights)
	if signs != nil {
		s8 := make([]int8, cols)
		for i, s := range signs {
			s8[i] = int8(s)
		}
		for r := range rows {
			if err := quant.Hadamard32(rotated[r*cols:(r+1)*cols], s8, true); err != nil {
				return nil, err
			}
		}
	}

	ga, err := quant.QuantizeGroupAffine(rotated, rows, cols, 4, groupSize)
	if err != nil {
		return nil, err
	}

	numGroups := cols / groupSize
	scalesBF16 := make([]uint16, len(ga.Scales))
	for i, s := range ga.Scales {
		scalesBF16[i] = float32ToBF16(s)
	}
	zpRowBytes := (numGroups + 1) / 2
	zpPacked := make([]byte, rows*zpRowBytes)
	for r := range rows {
		for g := range numGroups {
			zp := ga.ZeroPoints[r*numGroups+g] & 0xF
			idx := r*zpRowBytes + g/2
			if g%2 == 0 {
				zpPacked[idx] |= zp
			} else {
				zpPacked[idx] |= zp << 4
			}
		}
	}

	var signsCopy []int32
	if signs != nil {
		signsCopy = make([]int32, len(signs))
		copy(signsCopy, signs)
	}

	return &U4Matrix{
		Rows:       rows,
		Cols:       cols,
		GroupSize:  groupSize,
		Weights:    ga.Data,
		Scales:     scalesBF16,
		ZeroPoints: zpPacked,
		Signs:      signsCopy,
	}, nil
}

// NewSyntheticQuantWeights generates deterministic quantized MoE weights for
// benchmarking and CPU-vs-GPU correctness testing. For QuantMiraiM it uses
// 4-bit U4 (g=64, asymmetric) + H32; for QuantMiraiS it uses QTIP Gaussian
// Trellis (VectorWidth=2, T=4, connected) + Kronecker Hadamard.
func NewSyntheticQuantWeights(cfg Config, format QuantFormat) (*QuantWeights, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.HiddenDim%64 != 0 || cfg.MoEInterDim%64 != 0 || cfg.SharedInterDim%64 != 0 {
		return nil, fmt.Errorf("metalmoe: quantized dims H=%d MI=%d SI=%d must be multiples of 64",
			cfg.HiddenDim, cfg.MoEInterDim, cfg.SharedInterDim)
	}

	rng := rand.New(rand.NewPCG(cfg.Seed^uint64(format)*0x9e3779b9, cfg.Seed^0xa5a5a5a55a5a5a5a))
	h, e, mi, si := cfg.HiddenDim, cfg.NumExperts, cfg.MoEInterDim, cfg.SharedInterDim
	scaleH := float32(1.0 / math.Sqrt(float64(h)))

	qw := &QuantWeights{
		Format:           format,
		Router:           make([]float32, e*h),
		SharedScalarGate: make([]float32, h),
	}
	fillUniform(rng, qw.Router, scaleH*2.0)
	fillUniform(rng, qw.SharedScalarGate, scaleH*1.5)

	makeSigns := func(n int) []int32 {
		s := make([]int32, n)
		for i := range s {
			if rng.Uint32()&1 == 0 {
				s[i] = 1
			} else {
				s[i] = -1
			}
		}
		return s
	}

	switch format {
	case QuantMiraiM:
		const g = 64
		signsH := makeSigns(h)
		signsSI := makeSigns(si)
		signsMI := makeSigns(mi)

		genU4 := func(rows, cols int, signs []int32, baseScale float32) *U4Matrix {
			numGroups := cols / g
			wBytes := make([]byte, rows*(cols/2))
			fillRandomBytes(rng, wBytes)
			scales := make([]uint16, rows*numGroups)
			for i := range scales {
				// Positive BF16 scales around baseScale/7.5 so values match ~[-baseScale, +baseScale].
				u := float32(rng.Uint32()>>9) / float32(1<<23)
				scales[i] = float32ToBF16(baseScale * (0.06 + 0.14*u))
			}
			zpRowBytes := (numGroups + 1) / 2
			zps := make([]byte, rows*zpRowBytes)
			for i := range zps {
				z0 := byte(6 + rng.Uint32()%4)
				z1 := byte(6 + rng.Uint32()%4)
				zps[i] = (z1 << 4) | z0
			}
			sc := make([]int32, len(signs))
			copy(sc, signs)
			return &U4Matrix{
				Rows:       rows,
				Cols:       cols,
				GroupSize:  g,
				Weights:    wBytes,
				Scales:     scales,
				ZeroPoints: zps,
				Signs:      sc,
			}
		}

		scaleSI := float32(1.0 / math.Sqrt(float64(si)))
		scaleMI := float32(1.0 / math.Sqrt(float64(mi)))
		qw.U4SharedGate = genU4(si, h, signsH, scaleH)
		qw.U4SharedUp = genU4(si, h, signsH, scaleH)
		qw.U4SharedDown = genU4(h, si, signsSI, scaleSI)
		qw.U4ExpertGate = genU4(e*mi, h, signsH, scaleH)
		qw.U4ExpertUp = genU4(e*mi, h, signsH, scaleH)
		qw.U4ExpertDown = genU4(e*h, mi, signsMI, scaleMI)
		return qw, nil

	case QuantMiraiS:
		// VectorWidth=2, TransitionBits=4, RestartColumns=0 (connected Tape-2),
		// matching Uzu's MoeMega TrellisSlice fast path (~2.0 bpw).
		const (
			vecW = 2
			tBit = 4
		)
		signsH := makeSigns(h)
		signsSI := makeSigns(si)
		signsMI := makeSigns(mi)
		cb := quant.TrellisCodebook{
			Scale:   0.05,
			Offsets: [4]float32{-0.04, -0.02, 0.02, 0.04},
		}

		genTrellis := func(numExperts, rows, cols int, signs []int32, baseScale float32) *TrellisExpertBank {
			f := quant.TrellisFormat{VectorWidth: vecW, TransitionBits: tBit, RestartColumns: 0}
			rowBytes := f.RowBytes(cols)
			// Pad each expert blob to a 16-byte multiple so uint32 loads stay aligned and in-bounds.
			expertBytes := ((rows*rowBytes + 15) / 16) * 16
			codes := make([]byte, numExperts*expertBytes+16)
			fillRandomBytes(rng, codes[:numExperts*expertBytes])
			meta := make([]TrellisExpertMeta, numExperts)
			for ex := range numExperts {
				meta[ex] = TrellisExpertMeta{
					ByteOffset:     uint32(ex * expertBytes),
					TransitionBits: tBit,
				}
			}
			rowScales := make([]float32, numExperts*rows)
			for i := range rowScales {
				u := float32(rng.Uint32()>>9) / float32(1<<23)
				rowScales[i] = baseScale * (0.5 + u)
			}
			sc := make([]int32, len(signs))
			copy(sc, signs)
			return &TrellisExpertBank{
				NumExperts:     numExperts,
				Rows:           rows,
				Cols:           cols,
				VectorWidth:    vecW,
				RestartColumns: 0,
				Codebook:       cb,
				Meta:           meta,
				Codes:          codes,
				RowScales:      rowScales,
				Signs:          sc,
			}
		}

		scaleSI := float32(1.0 / math.Sqrt(float64(si)))
		scaleMI := float32(1.0 / math.Sqrt(float64(mi)))
		qw.TrSharedGate = genTrellis(1, si, h, signsH, scaleH)
		qw.TrSharedUp = genTrellis(1, si, h, signsH, scaleH)
		qw.TrSharedDown = genTrellis(1, h, si, signsSI, scaleSI)
		qw.TrExpertGate = genTrellis(e, mi, h, signsH, scaleH)
		qw.TrExpertUp = genTrellis(e, mi, h, signsH, scaleH)
		qw.TrExpertDown = genTrellis(e, h, mi, signsMI, scaleMI)
		return qw, nil

	default:
		return nil, fmt.Errorf("metalmoe: unsupported QuantFormat %v", format)
	}
}

func fillRandomBytes(rng *rand.Rand, dst []byte) {
	i := 0
	for ; i+8 <= len(dst); i += 8 {
		v := rng.Uint64()
		dst[i] = byte(v)
		dst[i+1] = byte(v >> 8)
		dst[i+2] = byte(v >> 16)
		dst[i+3] = byte(v >> 24)
		dst[i+4] = byte(v >> 32)
		dst[i+5] = byte(v >> 40)
		dst[i+6] = byte(v >> 48)
		dst[i+7] = byte(v >> 56)
	}
	for ; i < len(dst); i++ {
		dst[i] = byte(rng.Uint32())
	}
}

// Hadamard32Rotate applies normalized block-32 WHT with optional int32 signs:
// out = H_32(signs * in).
func Hadamard32Rotate(in []float32, signs []int32) []float32 {
	out := make([]float32, len(in))
	copy(out, in)
	if signs != nil {
		for i, s := range signs {
			out[i] *= float32(s)
		}
	}
	const invSqrt32 = float32(0.17677669529663687)
	for base := 0; base < len(out); base += 32 {
		blk := out[base : base+32]
		for stride := 1; stride < 32; stride <<= 1 {
			for i := 0; i < 32; i += 2 * stride {
				for j := range stride {
					a := blk[i+j]
					b := blk[i+j+stride]
					blk[i+j] = a + b
					blk[i+j+stride] = a - b
				}
			}
		}
		for i := range 32 {
			blk[i] *= invSqrt32
		}
	}
	return out
}

// KroneckerHadamardRotate applies normalized (H_(dim/32) x H_32)(signs * in)
// matching Uzu's trellis_rotate_row_4sg for power-of-two dim >= 32.
func KroneckerHadamardRotate(in []float32, signs []int32) []float32 {
	dim := len(in)
	out := Hadamard32Rotate(in, signs)
	blocks := dim / 32
	if blocks <= 1 {
		return out
	}
	invSqrtBlocks := float32(1.0 / math.Sqrt(float64(blocks)))
	for col := range 32 {
		for stride := 1; stride < blocks; stride <<= 1 {
			for i := 0; i < blocks; i += 2 * stride {
				for j := range stride {
					idxA := (i+j)*32 + col
					idxB := (i+j+stride)*32 + col
					a := out[idxA]
					b := out[idxB]
					out[idxA] = a + b
					out[idxB] = a - b
				}
			}
		}
		for b := range blocks {
			out[b*32+col] *= invSqrtBlocks
		}
	}
	return out
}

// dotU4Row computes dot(xRot, row r of m) matching the GPU BF16+128 bit-twiddle.
func dotU4Row(m *U4Matrix, r int, xRot []float32) float32 {
	gSize := m.GroupSize
	numGroups := m.Cols / gSize
	rowW := m.Weights[r*(m.Cols/2) : (r+1)*(m.Cols/2)]
	rowS := m.Scales[r*numGroups : (r+1)*numGroups]
	zpStride := (numGroups + 1) / 2
	rowZ := m.ZeroPoints[r*zpStride : (r+1)*zpStride]

	var total float32
	for g := range numGroups {
		scale := bf16ToFloat32(rowS[g])
		zpByte := rowZ[g/2]
		zp := float32((zpByte >> ((g & 1) * 4)) & 0xF)
		base := g * gSize
		var dotCode, sumX float32
		for j := 0; j < gSize; j += 2 {
			b := rowW[(base+j)/2]
			c0 := float32(b & 0xF)
			c1 := float32(b >> 4)
			x0 := xRot[base+j]
			x1 := xRot[base+j+1]
			dotCode += c0*x0 + c1*x1
			sumX += x0 + x1
		}
		total += scale * (dotCode - zp*sumX)
	}
	return total
}

// dotTrellisRow computes dot(xRot, row r of expert ex in bank) matching the GPU
// zero-LUT Tape-2 QTIP hash codebook decoder.
func dotTrellisRow(b *TrellisExpertBank, ex, r int, xRot []float32) float32 {
	meta := b.Meta[ex]
	tBit := int(meta.TransitionBits)
	f := quant.TrellisFormat{
		VectorWidth:    b.VectorWidth,
		TransitionBits: tBit,
		RestartColumns: b.RestartColumns,
	}
	rowBytes := f.RowBytes(b.Cols)
	rowStart := int(meta.ByteOffset) + r*rowBytes
	rowBuf := b.Codes[rowStart : rowStart+rowBytes]
	rs := b.RowScales[ex*b.Rows+r]

	blockCols := b.Cols
	if b.RestartColumns > 0 {
		blockCols = b.RestartColumns
	}
	numBlocks := b.Cols / blockCols
	blockStates := blockCols / b.VectorWidth
	blockBits := f.BlockBits(blockCols)

	readBits := func(bitPos, nBits int) uint32 {
		var out uint32
		for i := range nBits {
			p := bitPos + i
			if (rowBuf[p/8]>>(p%8))&1 != 0 {
				out |= 1 << i
			}
		}
		return out
	}

	var acc float32
	for blk := range numBlocks {
		bitBase := blk * blockBits
		colBase := blk * blockCols
		for si := range blockStates {
			firstBit := bitBase + blockBits - quant.TrellisStateBits - si*tBit
			state := uint16(readBits(firstBit, quant.TrellisStateBits))
			col := colBase + si*b.VectorWidth
			if b.VectorWidth == 2 {
				lv := quant.TrellisStateWeightsV2(state)
				w0 := rs * (b.Codebook.Scale*float32(lv[0]) + b.Codebook.Offsets[col%4])
				w1 := rs * (b.Codebook.Scale*float32(lv[1]) + b.Codebook.Offsets[(col+1)%4])
				acc += w0*xRot[col] + w1*xRot[col+1]
			} else {
				lv := quant.TrellisStateWeightsV4(state)
				for j := range 4 {
					wj := rs * (b.Codebook.Scale*float32(lv[j]) + b.Codebook.Offsets[(col+j)%4])
					acc += wj * xRot[col+j]
				}
			}
		}
	}
	return acc
}

// ForwardQuantCPU computes the exact CPU reference for one batch-1 quantized
// MoE layer (QuantMiraiM or QuantMiraiS).
func ForwardQuantCPU(cfg Config, w *QuantWeights, x []float32) (*ReferenceResult, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if w == nil {
		return nil, fmt.Errorf("metalmoe: nil QuantWeights")
	}
	if len(x) != cfg.HiddenDim {
		return nil, fmt.Errorf("metalmoe: input length %d != HiddenDim %d", len(x), cfg.HiddenDim)
	}

	h, e, k, mi, si := cfg.HiddenDim, cfg.NumExperts, cfg.TopK, cfg.MoEInterDim, cfg.SharedInterDim

	// 1. Router projection + softmax + top-k (FP32).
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

	// 2. Shared-expert scalar gate (FP32).
	scalarGate := sigmoidF32(dotF32(x, w.SharedScalarGate))

	sharedH := make([]float32, si)
	expertH := make([]float32, k*mi)
	out := make([]float32, h)

	switch w.Format {
	case QuantMiraiM:
		xRot := x
		if w.U4SharedGate.Signs != nil {
			xRot = Hadamard32Rotate(x, w.U4SharedGate.Signs)
		}
		for j := range si {
			g := dotU4Row(w.U4SharedGate, j, xRot)
			u := dotU4Row(w.U4SharedUp, j, xRot)
			sharedH[j] = siluF32(g) * u
		}
		for slot := range k {
			ex := topIdx[slot]
			for j := range mi {
				g := dotU4Row(w.U4ExpertGate, ex*mi+j, xRot)
				u := dotU4Row(w.U4ExpertUp, ex*mi+j, xRot)
				expertH[slot*mi+j] = siluF32(g) * u
			}
		}
		sharedHRot := sharedH
		if w.U4SharedDown.Signs != nil {
			sharedHRot = Hadamard32Rotate(sharedH, w.U4SharedDown.Signs)
		}
		expertHRot := make([]float32, k*mi)
		for slot := range k {
			src := expertH[slot*mi : (slot+1)*mi]
			if w.U4ExpertDown.Signs != nil {
				copy(expertHRot[slot*mi:], Hadamard32Rotate(src, w.U4ExpertDown.Signs))
			} else {
				copy(expertHRot[slot*mi:], src)
			}
		}
		for o := range h {
			sharedO := dotU4Row(w.U4SharedDown, o, sharedHRot)
			var routedO float32
			for slot := range k {
				ex := topIdx[slot]
				d := dotU4Row(w.U4ExpertDown, ex*h+o, expertHRot[slot*mi:(slot+1)*mi])
				routedO += topW[slot] * d
			}
			out[o] = routedO + scalarGate*sharedO
		}

	case QuantMiraiS:
		xRot := x
		if w.TrSharedGate.Signs != nil {
			xRot = KroneckerHadamardRotate(x, w.TrSharedGate.Signs)
		}
		sharedFused := w.TrSharedGate == w.TrSharedUp
		expertFused := w.TrExpertGate == w.TrExpertUp
		for j := range si {
			gRow := j
			if sharedFused {
				gRow = si + j
			}
			g := dotTrellisRow(w.TrSharedGate, 0, gRow, xRot)
			u := dotTrellisRow(w.TrSharedUp, 0, j, xRot)
			sharedH[j] = siluF32(g) * u
		}
		for slot := range k {
			ex := topIdx[slot]
			for j := range mi {
				gRow := j
				if expertFused {
					gRow = mi + j
				}
				g := dotTrellisRow(w.TrExpertGate, ex, gRow, xRot)
				u := dotTrellisRow(w.TrExpertUp, ex, j, xRot)
				expertH[slot*mi+j] = siluF32(g) * u
			}
		}
		sharedHRot := sharedH
		if w.TrSharedDown.Signs != nil {
			sharedHRot = KroneckerHadamardRotate(sharedH, w.TrSharedDown.Signs)
		}
		expertHRot := make([]float32, k*mi)
		for slot := range k {
			src := expertH[slot*mi : (slot+1)*mi]
			if w.TrExpertDown.Signs != nil {
				copy(expertHRot[slot*mi:], KroneckerHadamardRotate(src, w.TrExpertDown.Signs))
			} else {
				copy(expertHRot[slot*mi:], src)
			}
		}
		for o := range h {
			sharedO := dotTrellisRow(w.TrSharedDown, 0, o, sharedHRot)
			var routedO float32
			for slot := range k {
				ex := topIdx[slot]
				d := dotTrellisRow(w.TrExpertDown, ex, o, expertHRot[slot*mi:(slot+1)*mi])
				routedO += topW[slot] * d
			}
			out[o] = routedO + scalarGate*sharedO
		}

	default:
		return nil, fmt.Errorf("metalmoe: unsupported QuantFormat %v", w.Format)
	}

	return &ReferenceResult{
		Output:           out,
		TopKIndices:      topIdx,
		TopKWeights:      topW,
		SharedScalarGate: scalarGate,
	}, nil
}
