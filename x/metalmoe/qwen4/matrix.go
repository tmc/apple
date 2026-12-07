package qwen4

import (
	"encoding/binary"
	"fmt"
	"math"
	"runtime"
	"sync"
)

// A matrix is a linear map from Cols inputs to Rows outputs.
type matrix interface {
	Rows() int
	Cols() int
	// MulVec sets dst[r] = sum_k W[r][k] * x[k] for every row r.
	MulVec(dst, x []float32)
}

// bf16Matrix is a dense row-major [rows][cols] BF16 matrix.
type bf16Matrix struct {
	data       []byte
	rows, cols int
}

func (m *bf16Matrix) Rows() int { return m.rows }
func (m *bf16Matrix) Cols() int { return m.cols }

func (m *bf16Matrix) MulVec(dst, x []float32) {
	parallelRows(m.rows, func(lo, hi int) {
		for r := lo; r < hi; r++ {
			dst[r] = m.dotRow(r, x)
		}
	})
}

func (m *bf16Matrix) dotRow(r int, x []float32) float32 {
	row := m.data[2*r*m.cols : 2*(r+1)*m.cols]
	var s0, s1, s2, s3 float32
	k := 0
	for ; k+4 <= m.cols; k += 4 {
		s0 += bf16(row[2*k:]) * x[k]
		s1 += bf16(row[2*k+2:]) * x[k+1]
		s2 += bf16(row[2*k+4:]) * x[k+2]
		s3 += bf16(row[2*k+6:]) * x[k+3]
	}
	for ; k < m.cols; k++ {
		s0 += bf16(row[2*k:]) * x[k]
	}
	return (s0 + s1) + (s2 + s3)
}

// row decodes row r into dst.
func (m *bf16Matrix) row(r int, dst []float32) {
	row := m.data[2*r*m.cols:]
	for k := range m.cols {
		dst[k] = bf16(row[2*k:])
	}
}

func bf16(b []byte) float32 {
	return math.Float32frombits(uint32(binary.LittleEndian.Uint16(b)) << 16)
}

// trellisCodebook maps a trellis level to a weight:
// w = rowScale * (Scale*level + Offsets[col%4]).
type trellisCodebook struct {
	Scale   float32
	Offsets [4]float32
}

// trellisRows is a block of QTIP Gaussian trellis rows with vector width 2,
// tape 2, and no restarts, in the rotated input basis.
type trellisRows struct {
	codes          []byte
	rowScales      []float32
	rows, cols     int
	transitionBits int
	rowBytes       int
	codebook       trellisCodebook
}

// trellisRowBytes returns the encoded size of one row of cols columns.
func trellisRowBytes(cols, transitionBits int) int {
	bits := 16 + (cols/2-1)*transitionBits
	return (bits + 7) / 8
}

// level decodes the trellis level of (row, col). It follows Uzu's
// decode_level in backends/cpu/kernel/matmul/reference.rs.
func trellisLevel(row []byte, cols, transitionBits, col int) int32 {
	blockBits := 16 + (cols/2-1)*transitionBits
	start := blockBits - 16 - col/2*transitionBits
	state := readBits16(row, start)
	h := state*0xCFCCB83F + 0x584B4AA3
	h = (h ^ h>>16) * 0x85EBCA6B
	b := ((h ^ h>>16) >> (8 * uint(col%2))) & 0xFF
	sum := b&3 + b>>2&3 + b>>4&3 + b>>6&3
	return int32(8*sum+((3*(b&15))&15)) - 54
}

// readBits16 returns the little-endian 16-bit field starting at bit off.
func readBits16(b []byte, off int) uint32 {
	i := off / 8
	var w uint32
	for j := 0; j < 3 && i+j < len(b); j++ {
		w |= uint32(b[i+j]) << (8 * j)
	}
	return w >> uint(off%8) & 0xFFFF
}

// dotRow returns row r of the trellis matrix dotted with the rotated input
// xr, given off = sum_k Offsets[k%4]*xr[k].
func (t *trellisRows) dotRow(r int, xr []float32, off float32) float32 {
	row := t.codes[r*t.rowBytes : (r+1)*t.rowBytes]
	T := t.transitionBits
	blockBits := 16 + (t.cols/2-1)*T
	var acc0, acc1 float32
	for p := 0; p < t.cols/2; p++ {
		start := blockBits - 16 - p*T
		i := start / 8
		var w uint32
		w = uint32(row[i]) | uint32(row[i+1])<<8
		if i+2 < len(row) {
			w |= uint32(row[i+2]) << 16
		}
		state := w >> uint(start%8) & 0xFFFF
		h := state*0xCFCCB83F + 0x584B4AA3
		h = (h ^ h>>16) * 0x85EBCA6B
		h ^= h >> 16
		b0 := h & 0xFF
		b1 := h >> 8 & 0xFF
		l0 := int32(8*(b0&3+b0>>2&3+b0>>4&3+b0>>6&3)+((3*(b0&15))&15)) - 54
		l1 := int32(8*(b1&3+b1>>2&3+b1>>4&3+b1>>6&3)+((3*(b1&15))&15)) - 54
		acc0 += float32(l0) * xr[2*p]
		acc1 += float32(l1) * xr[2*p+1]
	}
	return t.rowScales[r] * (t.codebook.Scale*(acc0+acc1) + off)
}

// decodeRow writes the dequantized row r (rotated basis) into dst.
func (t *trellisRows) decodeRow(r int, dst []float32) {
	row := t.codes[r*t.rowBytes : (r+1)*t.rowBytes]
	for k := range t.cols {
		l := trellisLevel(row, t.cols, t.transitionBits, k)
		dst[k] = t.rowScales[r] * (t.codebook.Scale*float32(l) + t.codebook.Offsets[k%4])
	}
}

func (t *trellisRows) offset(xr []float32) float32 {
	var off [4]float32
	for k, v := range xr {
		off[k%4] += v
	}
	return t.codebook.Offsets[0]*off[0] + t.codebook.Offsets[1]*off[1] +
		t.codebook.Offsets[2]*off[2] + t.codebook.Offsets[3]*off[3]
}

// qtipMatrix is a dense QTIP trellis matrix with a Kronecker-Hadamard input
// rotation: W x = T (H (signs * x) * orth).
type qtipMatrix struct {
	t     trellisRows
	signs []int32
	orth  float32
}

func (m *qtipMatrix) Rows() int { return m.t.rows }
func (m *qtipMatrix) Cols() int { return m.t.cols }

func (m *qtipMatrix) MulVec(dst, x []float32) {
	xr := rotate(x, m.signs, m.orth)
	off := m.t.offset(xr)
	parallelRows(m.t.rows, func(lo, hi int) {
		for r := lo; r < hi; r++ {
			dst[r] = m.t.dotRow(r, xr, off)
		}
	})
}

// rotate returns orth * H(signs * x) with the orthonormal Walsh-Hadamard
// transform H over len(x), a power of two.
func rotate(x []float32, signs []int32, orth float32) []float32 {
	n := len(x)
	if n&(n-1) != 0 || len(signs) != n {
		panic(fmt.Sprintf("qwen4: rotate length %d with %d signs", n, len(signs)))
	}
	v := make([]float32, n)
	for i := range v {
		v[i] = x[i] * float32(signs[i])
	}
	hadamard(v)
	if orth != 1 {
		for i := range v {
			v[i] *= orth
		}
	}
	return v
}

// hadamard applies the orthonormal Walsh-Hadamard transform in place.
func hadamard(v []float32) {
	for s := 1; s < len(v); s <<= 1 {
		for i := range v {
			if i&s == 0 {
				a, b := v[i], v[i|s]
				v[i], v[i|s] = a+b, a-b
			}
		}
	}
	scale := float32(1 / math.Sqrt(float64(len(v))))
	for i := range v {
		v[i] *= scale
	}
}

// stackMatrix concatenates the outputs of its parts, which share Cols.
type stackMatrix struct {
	parts []matrix
	rows  int
}

func (m *stackMatrix) Rows() int { return m.rows }
func (m *stackMatrix) Cols() int { return m.parts[0].Cols() }

func (m *stackMatrix) MulVec(dst, x []float32) {
	o := 0
	for _, p := range m.parts {
		p.MulVec(dst[o:o+p.Rows()], x)
		o += p.Rows()
	}
}

// parallelRows splits [0, n) across GOMAXPROCS goroutines.
func parallelRows(n int, f func(lo, hi int)) {
	w := runtime.GOMAXPROCS(0)
	if n < 256 || w == 1 {
		f(0, n)
		return
	}
	chunk := (n + 4*w - 1) / (4 * w)
	var wg sync.WaitGroup
	for lo := 0; lo < n; lo += chunk {
		hi := min(lo+chunk, n)
		wg.Add(1)
		go func() {
			defer wg.Done()
			f(lo, hi)
		}()
	}
	wg.Wait()
}

// parallelEach runs f(i) for i in [0, n) on separate goroutines.
func parallelEach(n int, f func(i int)) {
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f(i)
		}()
	}
	wg.Wait()
}
