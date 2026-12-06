package quant

import (
	"fmt"
	"math"
)

// Constants matching Uzu's QTIP-style zero-LUT hash trellis decoder
// (crates/uzu-engine/src/backends/metal/kernel/matmul/gemm/common/quantized/trellis.h).
const (
	TrellisStateBits               = 16
	TrellisWeightBias              = 54
	TrellisRowAlignment            = 16
	trellisHashMultiplier   uint32 = 0xCFCCB83F
	trellisHashIncrement    uint32 = 0x584B4AA3
	trellisHashAvalancheMul uint32 = 0x85EBCA6B
	trellisTwoBitMask       uint32 = 0x33333333
	trellisByteNibblesMask  uint32 = 0x0F0F0F0F
)

// TrellisFormat describes the bit-stream geometry of a QTIP-style trellis matrix.
//
// VectorWidth is the number of weights emitted per 16-bit trellis state (2 or 4).
// TransitionBits is the number of bits shifted in per state transition (e.g. 3..10),
// giving an asymptotic code rate of TransitionBits / VectorWidth bits per weight.
// RestartColumns, when non-zero, splits each row into independent blocks of that
// many columns and pads each row to 16 bytes; when zero, rows are connected and
// byte-aligned.
type TrellisFormat struct {
	VectorWidth    int
	TransitionBits int
	RestartColumns int
}

// Validate checks that f is a supported trellis configuration.
func (f TrellisFormat) Validate(cols int) error {
	if f.VectorWidth != 2 && f.VectorWidth != 4 {
		return fmt.Errorf("quant: trellis VectorWidth=%d (want 2 or 4)", f.VectorWidth)
	}
	if f.TransitionBits < 1 || f.TransitionBits > 12 {
		return fmt.Errorf("quant: trellis TransitionBits=%d out of range [1, 12]", f.TransitionBits)
	}
	if cols <= 0 || cols%f.VectorWidth != 0 {
		return fmt.Errorf("quant: cols=%d must be positive and divisible by VectorWidth=%d", cols, f.VectorWidth)
	}
	if f.RestartColumns < 0 {
		return fmt.Errorf("quant: negative RestartColumns=%d", f.RestartColumns)
	}
	if f.RestartColumns > 0 && (f.RestartColumns%f.VectorWidth != 0 || cols%f.RestartColumns != 0) {
		return fmt.Errorf("quant: RestartColumns=%d must divide cols=%d and be divisible by VectorWidth=%d", f.RestartColumns, cols, f.VectorWidth)
	}
	return nil
}

// BlockBits returns the bit length of one trellis block of blockCols columns.
func (f TrellisFormat) BlockBits(blockCols int) int {
	stateCount := blockCols / f.VectorWidth
	return TrellisStateBits + (stateCount-1)*f.TransitionBits
}

// RowBytes returns the byte length of one encoded row of cols columns,
// matching trellis.h:row_bytes.
func (f TrellisFormat) RowBytes(cols int) int {
	if f.RestartColumns == 0 {
		return (f.BlockBits(cols) + 7) / 8
	}
	streamBits := (cols / f.RestartColumns) * f.BlockBits(f.RestartColumns)
	streamBytes := (streamBits + 7) / 8
	return ((streamBytes + TrellisRowAlignment - 1) / TrellisRowAlignment) * TrellisRowAlignment
}

// TrellisCodebook holds the global scale and 4-column-group offsets shared
// across a projection (matching uzu::trellis::TrellisCodebook).
type TrellisCodebook struct {
	Scale   float32
	Offsets [4]float32
}

// DefaultTrellisCodebook returns a unit-variance codebook calibrated for the
// algebraic hash distribution (whose integer levels have std ~ 19.7).
func DefaultTrellisCodebook() TrellisCodebook {
	return TrellisCodebook{
		Scale:   1.0 / 20.0,
		Offsets: [4]float32{0, 0, 0, 0},
	}
}

// TrellisHashWithoutFinalFold computes the pre-fold 32-bit hash of a 16-bit
// trellis state, matching trellis.h:hash_without_final_fold.
func TrellisHashWithoutFinalFold(state uint16) uint32 {
	h := uint32(state)*trellisHashMultiplier + trellisHashIncrement
	h ^= h >> 16
	return h * trellisHashAvalancheMul
}

// TrellisFinalFold applies the final 16-bit XOR fold.
func TrellisFinalFold(h uint32) uint32 {
	return h ^ (h >> 16)
}

// TrellisBiasedWeights maps four hash bytes into four biased integer weights
// in [0, 111] (representing signed levels in [-54, +57] with bias 54),
// matching trellis.h:biased_weights.
func TrellisBiasedWeights(hashBytes uint32) uint32 {
	nibbleFieldSums := hashBytes - 3*((hashBytes>>2)&trellisTwoBitMask)
	byteFieldSums := (nibbleFieldSums + (nibbleFieldSums >> 4)) & trellisByteNibblesMask
	lowNibbleDither := ((hashBytes & trellisByteNibblesMask) * 3) & trellisByteNibblesMask
	return (byteFieldSums << 3) + lowNibbleDither
}

// TrellisStateWeightsV4 decodes 4 signed integer levels from a single 16-bit
// state for VectorWidth=4.
func TrellisStateWeightsV4(state uint16) [4]int8 {
	bw := TrellisBiasedWeights(TrellisFinalFold(TrellisHashWithoutFinalFold(state)))
	return [4]int8{
		int8(int(bw&0xFF) - TrellisWeightBias),
		int8(int((bw>>8)&0xFF) - TrellisWeightBias),
		int8(int((bw>>16)&0xFF) - TrellisWeightBias),
		int8(int((bw>>24)&0xFF) - TrellisWeightBias),
	}
}

// TrellisStateWeightsV2 decodes 2 signed integer levels from a single 16-bit
// state for VectorWidth=2. In Uzu's state_pair_weights(first, second), each
// state contributes 2 bytes (the low 16 bits of its folded hash).
func TrellisStateWeightsV2(state uint16) [2]int8 {
	h := TrellisFinalFold(TrellisHashWithoutFinalFold(state))
	bw := TrellisBiasedWeights(h)
	return [2]int8{
		int8(int(bw&0xFF) - TrellisWeightBias),
		int8(int((bw>>8)&0xFF) - TrellisWeightBias),
	}
}

// TrellisStatePairWeights matches trellis.h:state_pair_weights for VectorWidth=2,
// packing 4 biased weight bytes for (first, second) into one uint32.
func TrellisStatePairWeights(first, second uint16) uint32 {
	h1 := TrellisHashWithoutFinalFold(first)
	h2 := TrellisHashWithoutFinalFold(second)
	lowHalves := (h1 & 0xFFFF) | ((h2 & 0xFFFF) << 16)
	highHalves := (h1 >> 16) | (h2 & 0xFFFF0000)
	return TrellisBiasedWeights(lowHalves ^ highHalves)
}

// TrellisMatrix holds a QTIP-style Tape-2 bit-reversed trellis-encoded matrix.
type TrellisMatrix struct {
	Rows      int
	Cols      int
	Format    TrellisFormat
	Codebook  TrellisCodebook
	Codes     []byte    // [Rows * Format.RowBytes(Cols)]
	RowScales []float32 // [Rows]
}

// EncodeTrellis encodes a row-major [rows, cols] float32 matrix into Tape-2
// trellis format using beam search over the 16-bit trellis state graph.
//
// Each state i in a block occupies bits [B - 16 - i*T .. B - 1 - i*T] of the
// block's LSB-first bit stream, so state[i+1] = ((state[i] << T) & 0xFFFF) | step.
func EncodeTrellis(weights []float32, rows, cols int, format TrellisFormat, codebook TrellisCodebook, beamWidth int) (*TrellisMatrix, error) {
	if rows <= 0 || cols <= 0 {
		return nil, fmt.Errorf("quant: invalid matrix shape [%d, %d]", rows, cols)
	}
	if len(weights) != rows*cols {
		return nil, fmt.Errorf("quant: got %d weights for shape [%d, %d]", len(weights), rows, cols)
	}
	if err := format.Validate(cols); err != nil {
		return nil, err
	}
	if codebook.Scale == 0 || math.IsNaN(float64(codebook.Scale)) || math.IsInf(float64(codebook.Scale), 0) {
		return nil, fmt.Errorf("quant: invalid codebook scale %v", codebook.Scale)
	}
	if beamWidth < 1 {
		beamWidth = 16
	}

	rowBytes := format.RowBytes(cols)
	codes := make([]byte, rows*rowBytes)
	rowScales := make([]float32, rows)

	blockCols := cols
	if format.RestartColumns > 0 {
		blockCols = format.RestartColumns
	}
	numBlocks := cols / blockCols
	blockStates := blockCols / format.VectorWidth
	blockBits := format.BlockBits(blockCols)
	numTransitions := 1 << format.TransitionBits

	// Precompute candidate levels for all 65536 states for fast beam search.
	levelsV2 := make([][2]float32, 65536)
	levelsV4 := make([][4]float32, 65536)
	if format.VectorWidth == 2 {
		for s := range 65536 {
			w := TrellisStateWeightsV2(uint16(s))
			levelsV2[s] = [2]float32{float32(w[0]) * codebook.Scale, float32(w[1]) * codebook.Scale}
		}
	} else {
		for s := range 65536 {
			w := TrellisStateWeightsV4(uint16(s))
			levelsV4[s] = [4]float32{
				float32(w[0]) * codebook.Scale,
				float32(w[1]) * codebook.Scale,
				float32(w[2]) * codebook.Scale,
				float32(w[3]) * codebook.Scale,
			}
		}
	}

	for r := range rows {
		row := weights[r*cols : (r+1)*cols]
		// Row RMS scale calibrated to unit-std codebook.
		var sumSq float64
		for _, v := range row {
			fv := float64(v)
			if math.IsNaN(fv) || math.IsInf(fv, 0) {
				return nil, fmt.Errorf("quant: non-finite weight at row %d", r)
			}
			sumSq += fv * fv
		}
		rms := math.Sqrt(sumSq / float64(cols))
		if rms == 0 {
			rms = 1
		}
		rowScales[r] = float32(rms)
		invRowScale := 1.0 / rms

		rowBuf := codes[r*rowBytes : (r+1)*rowBytes]
		for b := range numBlocks {
			colBase := b * blockCols
			beam := make([]trellisBeamEntry, 0, beamWidth)
			scoreState := func(s uint16, col int) float64 {
				if format.VectorWidth == 2 {
					lv := levelsV2[s]
					d0 := float64(row[col])*invRowScale - (float64(lv[0]) + float64(codebook.Offsets[col%4]))
					d1 := float64(row[col+1])*invRowScale - (float64(lv[1]) + float64(codebook.Offsets[(col+1)%4]))
					return d0*d0 + d1*d1
				}
				lv := levelsV4[s]
				var err float64
				for j := range 4 {
					d := float64(row[col+j])*invRowScale - (float64(lv[j]) + float64(codebook.Offsets[(col+j)%4]))
					err += d * d
				}
				return err
			}

			// Seed beam from 256 evenly spaced initial states.
			for k := range 256 {
				s := uint16(k * 257)
				c := scoreState(s, colBase)
				beam = insertTrellisBeam(beam, trellisBeamEntry{state: s, cost: c, path: []uint16{s}}, beamWidth)
			}

			// Advance through remaining states in the block.
			for si := 1; si < blockStates; si++ {
				col := colBase + si*format.VectorWidth
				nextBeam := make([]trellisBeamEntry, 0, beamWidth)
				for _, entry := range beam {
					shifted := uint16((uint32(entry.state) << format.TransitionBits) & 0xFFFF)
					for step := range numTransitions {
						ns := shifted | uint16(step)
						nc := entry.cost + scoreState(ns, col)
						if len(nextBeam) < beamWidth || nc < nextBeam[len(nextBeam)-1].cost {
							p := make([]uint16, len(entry.path)+1)
							copy(p, entry.path)
							p[len(entry.path)] = ns
							nextBeam = insertTrellisBeam(nextBeam, trellisBeamEntry{state: ns, cost: nc, path: p}, beamWidth)
						}
					}
				}
				beam = nextBeam
			}

			// Write best path in Tape-2 bit-reversed order:
			// state 0 at bit [B-16 .. B-1], each subsequent state i shifts down by T bits.
			best := beam[0].path
			bitBase := b * blockBits
			writeBitsLE(rowBuf, bitBase+blockBits-TrellisStateBits, uint32(best[0]), TrellisStateBits)
			maskT := uint32((1 << format.TransitionBits) - 1)
			for si := 1; si < blockStates; si++ {
				pos := bitBase + blockBits - TrellisStateBits - si*format.TransitionBits
				writeBitsLE(rowBuf, pos, uint32(best[si])&maskT, format.TransitionBits)
			}
		}
	}

	return &TrellisMatrix{
		Rows:      rows,
		Cols:      cols,
		Format:    format,
		Codebook:  codebook,
		Codes:     codes,
		RowScales: rowScales,
	}, nil
}

// Dequantize decodes the Tape-2 trellis bitstream back into a row-major float32 matrix.
func (m *TrellisMatrix) Dequantize() ([]float32, error) {
	if m == nil {
		return nil, fmt.Errorf("quant: nil TrellisMatrix")
	}
	if err := m.Format.Validate(m.Cols); err != nil {
		return nil, err
	}
	rowBytes := m.Format.RowBytes(m.Cols)
	if len(m.Codes) != m.Rows*rowBytes {
		return nil, fmt.Errorf("quant: trellis codes len %d != expected %d", len(m.Codes), m.Rows*rowBytes)
	}
	if len(m.RowScales) != m.Rows {
		return nil, fmt.Errorf("quant: trellis row_scales len %d != rows %d", len(m.RowScales), m.Rows)
	}

	blockCols := m.Cols
	if m.Format.RestartColumns > 0 {
		blockCols = m.Format.RestartColumns
	}
	numBlocks := m.Cols / blockCols
	blockStates := blockCols / m.Format.VectorWidth
	blockBits := m.Format.BlockBits(blockCols)

	out := make([]float32, m.Rows*m.Cols)
	for r := range m.Rows {
		rowBuf := m.Codes[r*rowBytes : (r+1)*rowBytes]
		dst := out[r*m.Cols : (r+1)*m.Cols]
		rs := m.RowScales[r]
		for b := range numBlocks {
			bitBase := b * blockBits
			colBase := b * blockCols
			for si := range blockStates {
				firstBit := bitBase + blockBits - TrellisStateBits - si*m.Format.TransitionBits
				state := uint16(readBitsLE(rowBuf, firstBit, TrellisStateBits))
				col := colBase + si*m.Format.VectorWidth
				if m.Format.VectorWidth == 2 {
					lv := TrellisStateWeightsV2(state)
					dst[col] = rs * (m.Codebook.Scale*float32(lv[0]) + m.Codebook.Offsets[col%4])
					dst[col+1] = rs * (m.Codebook.Scale*float32(lv[1]) + m.Codebook.Offsets[(col+1)%4])
				} else {
					lv := TrellisStateWeightsV4(state)
					for j := range 4 {
						dst[col+j] = rs * (m.Codebook.Scale*float32(lv[j]) + m.Codebook.Offsets[(col+j)%4])
					}
				}
			}
		}
	}
	return out, nil
}

// StorageBytes returns the on-device byte footprint (codes + float32 row scales + 20B codebook).
func (m *TrellisMatrix) StorageBytes() int64 {
	return int64(len(m.Codes)) + int64(len(m.RowScales))*4 + 20
}

// LUTMatrix represents a scalar lookup-table (palettized) quantized matrix,
// modeling MPSNDArrayLUTDequantize and Core ML / ANE constexpr_lut_to_dense.
type LUTMatrix struct {
	Rows    int
	Cols    int
	Bits    int       // 2, 3, or 4 (palette size = 1 << Bits)
	Palette []float32 // [1 << Bits]
	Indices []byte    // bit-packed palette indices, LSB-first per row
}

// QuantizeLUT quantizes a row-major [rows, cols] float32 matrix to a 2-, 3-,
// or 4-bit scalar palette using 1D Lloyd-Max (k-means) iterations.
func QuantizeLUT(weights []float32, rows, cols, bits, iters int) (*LUTMatrix, error) {
	if rows <= 0 || cols <= 0 {
		return nil, fmt.Errorf("quant: invalid matrix shape [%d, %d]", rows, cols)
	}
	if len(weights) != rows*cols {
		return nil, fmt.Errorf("quant: got %d weights for shape [%d, %d]", len(weights), rows, cols)
	}
	if bits != 2 && bits != 3 && bits != 4 {
		return nil, fmt.Errorf("quant: unsupported LUT bit width %d (want 2, 3, or 4)", bits)
	}
	if iters < 1 {
		iters = 12
	}
	k := 1 << bits
	lo, hi := float64(weights[0]), float64(weights[0])
	for _, v := range weights {
		fv := float64(v)
		if math.IsNaN(fv) || math.IsInf(fv, 0) {
			return nil, fmt.Errorf("quant: non-finite weight in LUT input")
		}
		if fv < lo {
			lo = fv
		}
		if fv > hi {
			hi = fv
		}
	}
	palette := make([]float32, k)
	for i := range k {
		if k == 1 || hi == lo {
			palette[i] = float32(lo)
		} else {
			palette[i] = float32(lo + (hi-lo)*float64(i)/float64(k-1))
		}
	}

	assign := make([]uint8, len(weights))
	sums := make([]float64, k)
	counts := make([]int, k)
	for range iters {
		clear(sums)
		clear(counts)
		for i, v := range weights {
			bestIdx := 0
			bestDist := math.Abs(float64(v - palette[0]))
			for p := 1; p < k; p++ {
				if d := math.Abs(float64(v - palette[p])); d < bestDist {
					bestDist = d
					bestIdx = p
				}
			}
			assign[i] = uint8(bestIdx)
			sums[bestIdx] += float64(v)
			counts[bestIdx]++
		}
		for p := range k {
			if counts[p] > 0 {
				palette[p] = float32(sums[p] / float64(counts[p]))
			}
		}
	}

	rowBytes := (cols*bits + 7) / 8
	indices := make([]byte, rows*rowBytes)
	for r := range rows {
		packed, err := PackBits(assign[r*cols:(r+1)*cols], bits)
		if err != nil {
			return nil, err
		}
		copy(indices[r*rowBytes:(r+1)*rowBytes], packed)
	}
	return &LUTMatrix{
		Rows:    rows,
		Cols:    cols,
		Bits:    bits,
		Palette: palette,
		Indices: indices,
	}, nil
}

// Dequantize recovers the matrix by looking up each packed index in Palette.
func (m *LUTMatrix) Dequantize() ([]float32, error) {
	if m == nil {
		return nil, fmt.Errorf("quant: nil LUTMatrix")
	}
	if len(m.Palette) != (1 << m.Bits) {
		return nil, fmt.Errorf("quant: palette len %d != %d", len(m.Palette), 1<<m.Bits)
	}
	rowBytes := (m.Cols*m.Bits + 7) / 8
	if len(m.Indices) != m.Rows*rowBytes {
		return nil, fmt.Errorf("quant: indices len %d != expected %d", len(m.Indices), m.Rows*rowBytes)
	}
	out := make([]float32, m.Rows*m.Cols)
	for r := range m.Rows {
		codes, err := UnpackBits(m.Indices[r*rowBytes:(r+1)*rowBytes], m.Cols, m.Bits)
		if err != nil {
			return nil, err
		}
		dst := out[r*m.Cols : (r+1)*m.Cols]
		for c, idx := range codes {
			dst[c] = m.Palette[idx]
		}
	}
	return out, nil
}

// StorageBytes returns the on-device byte footprint (packed indices + FP16 palette).
func (m *LUTMatrix) StorageBytes() int64 {
	return int64(len(m.Indices)) + int64(len(m.Palette))*2
}

func writeBitsLE(buf []byte, bitPos int, val uint32, nBits int) {
	for i := range nBits {
		if (val>>i)&1 != 0 {
			p := bitPos + i
			buf[p/8] |= 1 << (p % 8)
		}
	}
}

func readBitsLE(buf []byte, bitPos, nBits int) uint32 {
	var out uint32
	for i := range nBits {
		p := bitPos + i
		if (buf[p/8]>>(p%8))&1 != 0 {
			out |= 1 << i
		}
	}
	return out
}

type trellisBeamEntry struct {
	state uint16
	cost  float64
	path  []uint16
}

func insertTrellisBeam(beam []trellisBeamEntry, entry trellisBeamEntry, maxWidth int) []trellisBeamEntry {
	i := len(beam)
	for i > 0 && beam[i-1].cost > entry.cost {
		i--
	}
	if i >= maxWidth {
		return beam
	}
	if len(beam) < maxWidth {
		beam = append(beam, trellisBeamEntry{})
	}
	copy(beam[i+1:], beam[i:])
	beam[i] = entry
	return beam
}
