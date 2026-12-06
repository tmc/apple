package quant

import (
	"fmt"
	"math"
)

// GroupAffine stores a row-major [Rows, Cols] weight matrix quantized to Bits
// unsigned integer levels (2, 3, or 4) with per-group scale and zero-point.
//
// Groups partition each row along Cols into chunks of GroupSize elements.
// Element (r, c) in group g = c / GroupSize dequantizes as:
//
//	w = scale[r*numGroups+g] * (float32(code) - float32(zeroPoint[r*numGroups+g]))
type GroupAffine struct {
	Rows       int
	Cols       int
	Bits       int
	GroupSize  int
	Data       []byte    // bit-packed unsigned codes, LSB-first per row
	Scales     []float32 // [Rows * NumGroups]
	ZeroPoints []uint8   // [Rows * NumGroups]
}

// NumGroups returns the number of quantization groups per row.
func (q *GroupAffine) NumGroups() int {
	if q.GroupSize <= 0 {
		return 0
	}
	return (q.Cols + q.GroupSize - 1) / q.GroupSize
}

// PackBits packs unsigned n-bit codes (bits in {2, 3, 4}) into a byte slice
// LSB-first. Each value in codes must be < (1 << bits).
func PackBits(codes []uint8, bits int) ([]byte, error) {
	if bits != 2 && bits != 3 && bits != 4 {
		return nil, fmt.Errorf("quant: unsupported bit width %d (want 2, 3, or 4)", bits)
	}
	maxCode := uint8((1 << bits) - 1)
	totalBits := len(codes) * bits
	out := make([]byte, (totalBits+7)/8)
	bitPos := 0
	for i, c := range codes {
		if c > maxCode {
			return nil, fmt.Errorf("quant: code[%d]=%d exceeds %d-bit max %d", i, c, bits, maxCode)
		}
		byteIdx := bitPos / 8
		bitOff := bitPos % 8
		out[byteIdx] |= c << bitOff
		if bitOff+bits > 8 {
			out[byteIdx+1] |= c >> (8 - bitOff)
		}
		bitPos += bits
	}
	return out, nil
}

// UnpackBits unpacks count unsigned n-bit codes (bits in {2, 3, 4}) from an
// LSB-first byte slice produced by [PackBits].
func UnpackBits(packed []byte, count, bits int) ([]uint8, error) {
	if bits != 2 && bits != 3 && bits != 4 {
		return nil, fmt.Errorf("quant: unsupported bit width %d (want 2, 3, or 4)", bits)
	}
	if count < 0 {
		return nil, fmt.Errorf("quant: negative element count %d", count)
	}
	needBytes := (count*bits + 7) / 8
	if len(packed) < needBytes {
		return nil, fmt.Errorf("quant: packed buffer has %d bytes, need %d for %d x %d-bit codes", len(packed), needBytes, count, bits)
	}
	mask := uint8((1 << bits) - 1)
	out := make([]uint8, count)
	bitPos := 0
	for i := range count {
		byteIdx := bitPos / 8
		bitOff := bitPos % 8
		v := packed[byteIdx] >> bitOff
		if bitOff+bits > 8 {
			v |= packed[byteIdx+1] << (8 - bitOff)
		}
		out[i] = v & mask
		bitPos += bits
	}
	return out, nil
}

// QuantizeGroupAffine quantizes a row-major [rows, cols] float32 weight matrix
// using asymmetric min-max group quantization with the given bit width (2, 3, or 4)
// and group size.
func QuantizeGroupAffine(weights []float32, rows, cols, bits, groupSize int) (*GroupAffine, error) {
	if rows <= 0 || cols <= 0 {
		return nil, fmt.Errorf("quant: invalid matrix shape [%d, %d]", rows, cols)
	}
	if len(weights) != rows*cols {
		return nil, fmt.Errorf("quant: got %d weights for shape [%d, %d]", len(weights), rows, cols)
	}
	if bits != 2 && bits != 3 && bits != 4 {
		return nil, fmt.Errorf("quant: unsupported bit width %d (want 2, 3, or 4)", bits)
	}
	if groupSize <= 0 {
		return nil, fmt.Errorf("quant: invalid group size %d", groupSize)
	}

	numGroups := (cols + groupSize - 1) / groupSize
	maxLevel := float64((uint(1) << bits) - 1)
	scales := make([]float32, rows*numGroups)
	zeros := make([]uint8, rows*numGroups)
	rowBytes := (cols*bits + 7) / 8
	data := make([]byte, rows*rowBytes)
	rowCodes := make([]uint8, cols)

	for r := range rows {
		row := weights[r*cols : (r+1)*cols]
		for g := range numGroups {
			start := g * groupSize
			end := min(start+groupSize, cols)
			lo, hi := float64(row[start]), float64(row[start])
			for _, v := range row[start:end] {
				fv := float64(v)
				if math.IsNaN(fv) || math.IsInf(fv, 0) {
					return nil, fmt.Errorf("quant: non-finite weight at row %d", r)
				}
				if fv < lo {
					lo = fv
				}
				if fv > hi {
					hi = fv
				}
			}
			// Include zero so zero weights are represented accurately.
			if lo > 0 {
				lo = 0
			}
			if hi < 0 {
				hi = 0
			}
			scale := (hi - lo) / maxLevel
			var zp uint8
			if scale == 0 {
				scale = 1
				zp = 0
			} else {
				z := math.Round(-lo / scale)
				if z < 0 {
					z = 0
				}
				if z > maxLevel {
					z = maxLevel
				}
				zp = uint8(z)
			}
			idx := r*numGroups + g
			scales[idx] = float32(scale)
			zeros[idx] = zp

			invScale := 1.0 / float64(scales[idx])
			for c := start; c < end; c++ {
				q := math.Round(float64(row[c])*invScale) + float64(zp)
				if q < 0 {
					q = 0
				}
				if q > maxLevel {
					q = maxLevel
				}
				rowCodes[c] = uint8(q)
			}
		}
		packed, err := PackBits(rowCodes, bits)
		if err != nil {
			return nil, err
		}
		copy(data[r*rowBytes:(r+1)*rowBytes], packed)
	}

	return &GroupAffine{
		Rows:       rows,
		Cols:       cols,
		Bits:       bits,
		GroupSize:  groupSize,
		Data:       data,
		Scales:     scales,
		ZeroPoints: zeros,
	}, nil
}

// Dequantize unpacks and dequantizes the matrix to a row-major float32 slice.
func (q *GroupAffine) Dequantize() ([]float32, error) {
	if q == nil {
		return nil, fmt.Errorf("quant: nil GroupAffine")
	}
	numGroups := q.NumGroups()
	rowBytes := (q.Cols*q.Bits + 7) / 8
	if len(q.Data) != q.Rows*rowBytes {
		return nil, fmt.Errorf("quant: data len %d != expected %d", len(q.Data), q.Rows*rowBytes)
	}
	if len(q.Scales) != q.Rows*numGroups || len(q.ZeroPoints) != q.Rows*numGroups {
		return nil, fmt.Errorf("quant: metadata length mismatch")
	}
	out := make([]float32, q.Rows*q.Cols)
	for r := range q.Rows {
		codes, err := UnpackBits(q.Data[r*rowBytes:(r+1)*rowBytes], q.Cols, q.Bits)
		if err != nil {
			return nil, err
		}
		dst := out[r*q.Cols : (r+1)*q.Cols]
		for c, code := range codes {
			g := c / q.GroupSize
			idx := r*numGroups + g
			dst[c] = q.Scales[idx] * (float32(code) - float32(q.ZeroPoints[idx]))
		}
	}
	return out, nil
}

// MatVec computes y = W * x with fused on-the-fly dequantization.
func (q *GroupAffine) MatVec(x []float32) ([]float32, error) {
	if q == nil {
		return nil, fmt.Errorf("quant: nil GroupAffine")
	}
	if len(x) != q.Cols {
		return nil, fmt.Errorf("quant: input len %d != cols %d", len(x), q.Cols)
	}
	numGroups := q.NumGroups()
	rowBytes := (q.Cols*q.Bits + 7) / 8
	y := make([]float32, q.Rows)
	for r := range q.Rows {
		codes, err := UnpackBits(q.Data[r*rowBytes:(r+1)*rowBytes], q.Cols, q.Bits)
		if err != nil {
			return nil, err
		}
		var sum float64
		for g := range numGroups {
			start := g * q.GroupSize
			end := min(start+q.GroupSize, q.Cols)
			idx := r*numGroups + g
			scale := float64(q.Scales[idx])
			zp := float64(q.ZeroPoints[idx])
			var dotCode, sumX float64
			for c := start; c < end; c++ {
				xc := float64(x[c])
				dotCode += float64(codes[c]) * xc
				sumX += xc
			}
			sum += scale * (dotCode - zp*sumX)
		}
		y[r] = float32(sum)
	}
	return y, nil
}

// StorageBytes returns the on-device byte footprint assuming BF16/FP16 scales
// (2 bytes each) and bit-packed zero points (Bits bits each), matching Mirai-M.
func (q *GroupAffine) StorageBytes() int64 {
	numGroups := int64(q.NumGroups())
	weightBytes := int64(len(q.Data))
	scaleBytes := int64(q.Rows) * numGroups * 2
	zpBytes := (int64(q.Rows)*numGroups*int64(q.Bits) + 7) / 8
	return weightBytes + scaleBytes + zpBytes
}

// Hadamard32 applies a normalized block-32 Walsh-Hadamard transform in-place
// with optional per-element sign flips (+1 or -1). When forward is true it
// computes H32(signs * v); when forward is false it computes signs * H32(v),
// which is the exact inverse of the forward transform.
func Hadamard32(v []float32, signs []int8, forward bool) error {
	if len(v)%32 != 0 {
		return fmt.Errorf("quant: Hadamard32 length %d is not a multiple of 32", len(v))
	}
	if signs != nil && len(signs) != len(v) {
		return fmt.Errorf("quant: signs length %d != vector length %d", len(signs), len(v))
	}
	const invSqrt32 = 0.17677669529663687 // 1 / sqrt(32)
	if forward && signs != nil {
		for i, s := range signs {
			v[i] *= float32(s)
		}
	}
	for base := 0; base < len(v); base += 32 {
		blk := v[base : base+32]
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
	if !forward && signs != nil {
		for i, s := range signs {
			v[i] *= float32(s)
		}
	}
	return nil
}
