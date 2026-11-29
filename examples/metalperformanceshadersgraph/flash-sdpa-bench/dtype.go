//go:build darwin

package main

import (
	"fmt"
	"math"

	mps "github.com/tmc/apple/metalperformanceshaders"
)

// floatDType identifies a 16-bit floating-point tensor precision.
type floatDType int

const (
	dtypeFP16 floatDType = iota
	dtypeBF16
)

func (d floatDType) String() string {
	switch d {
	case dtypeFP16:
		return "fp16"
	case dtypeBF16:
		return "bf16"
	default:
		return fmt.Sprintf("floatDType(%d)", int(d))
	}
}

func (d floatDType) mpsDataType() uint32 {
	switch d {
	case dtypeFP16:
		return uint32(mps.MPSDataTypeFloat16)
	case dtypeBF16:
		return uint32(mps.MPSDataTypeBFloat16)
	default:
		panic(fmt.Sprintf("unsupported floatDType: %v", d))
	}
}

func (d floatDType) maxAbsTol() float64 {
	switch d {
	case dtypeFP16:
		return 1e-2
	case dtypeBF16:
		return 2e-2
	default:
		return 1e-2
	}
}

func (d floatDType) encode(src []float32) []uint16 {
	out := make([]uint16, len(src))
	if d == dtypeBF16 {
		for i, v := range src {
			out[i] = float32ToBF16(v)
		}
		return out
	}
	for i, v := range src {
		out[i] = float32ToFP16(v)
	}
	return out
}

func (d floatDType) decodeToFloat64(src []uint16) []float64 {
	out := make([]float64, len(src))
	if d == dtypeBF16 {
		for i, bits := range src {
			out[i] = float64(bf16ToFloat32(bits))
		}
		return out
	}
	for i, bits := range src {
		out[i] = float64(fp16ToFloat32(bits))
	}
	return out
}

// float32ToBF16 converts a float32 to IEEE bfloat16 using round-to-nearest-even.
func float32ToBF16(f float32) uint16 {
	bits := math.Float32bits(f)
	if (bits & 0x7fffffff) > 0x7f800000 {
		// NaN: preserve quiet NaN.
		return uint16(bits>>16) | 0x0040
	}
	// Round-to-nearest-even on the low 16 bits.
	lsb := (bits >> 16) & 1
	roundingBias := uint32(0x7fff) + lsb
	return uint16((bits + roundingBias) >> 16)
}

// bf16ToFloat32 converts a bfloat16 bit pattern to float32.
func bf16ToFloat32(h uint16) float32 {
	return math.Float32frombits(uint32(h) << 16)
}

// float32ToFP16 converts a float32 to IEEE 754 binary16 (round-to-nearest-even).
func float32ToFP16(f float32) uint16 {
	bits := math.Float32bits(f)
	sign := uint16((bits >> 16) & 0x8000)
	exp := int((bits >> 23) & 0xff)
	mant := bits & 0x007fffff

	switch {
	case exp == 0xff:
		// Inf or NaN.
		if mant != 0 {
			return sign | 0x7e00 | uint16(mant>>13)
		}
		return sign | 0x7c00
	case exp == 0:
		// Zero or float32 subnormal -> fp16 zero.
		return sign
	}

	// Rebias exponent from 127 to 15.
	newExp := exp - 127 + 15
	if newExp >= 31 {
		// Overflow to Inf.
		return sign | 0x7c00
	}
	if newExp <= 0 {
		if newExp < -10 {
			return sign
		}
		// Subnormal fp16.
		mant |= 0x00800000
		shift := uint(14 - newExp)
		half := uint32(1) << (shift - 1)
		lsb := (mant >> shift) & 1
		rounded := (mant + half - 1 + lsb) >> shift
		return sign | uint16(rounded)
	}

	// Normal fp16 with round-to-nearest-even.
	roundBit := uint32(0x00001000)
	lsb := (mant >> 13) & 1
	roundedMant := mant + roundBit - 1 + lsb
	if roundedMant&0x00800000 != 0 {
		roundedMant = 0
		newExp++
		if newExp >= 31 {
			return sign | 0x7c00
		}
	}
	return sign | uint16(newExp<<10) | uint16(roundedMant>>13)
}

// fp16ToFloat32 converts an IEEE 754 binary16 bit pattern to float32.
func fp16ToFloat32(h uint16) float32 {
	sign := uint32(h&0x8000) << 16
	exp := uint32((h >> 10) & 0x1f)
	mant := uint32(h & 0x03ff)

	switch exp {
	case 0:
		if mant == 0 {
			return math.Float32frombits(sign)
		}
		// Subnormal fp16 -> normalize to float32.
		e := int32(127 - 14)
		for (mant & 0x0400) == 0 {
			mant <<= 1
			e--
		}
		mant &= 0x03ff
		return math.Float32frombits(sign | uint32(e<<23) | (mant << 13))
	case 31:
		// Inf or NaN.
		if mant != 0 {
			return math.Float32frombits(sign | 0x7fc00000 | (mant << 13))
		}
		return math.Float32frombits(sign | 0x7f800000)
	default:
		return math.Float32frombits(sign | ((exp + 127 - 15) << 23) | (mant << 13))
	}
}

// packInt4 packs signed 4-bit two's-complement values in [-8, 7] into bytes,
// placing element 2*i in the low nibble and element 2*i+1 in the high nibble.
func packInt4(vals []int8) []byte {
	n := (len(vals) + 1) / 2
	out := make([]byte, n)
	for i := range n {
		lo := byte(vals[2*i]) & 0x0f
		var hi byte
		if 2*i+1 < len(vals) {
			hi = byte(vals[2*i+1]) & 0x0f
		}
		out[i] = lo | (hi << 4)
	}
	return out
}

// unpackInt4 unpacks n signed 4-bit two's-complement values from packed bytes.
func unpackInt4(packed []byte, n int) []int8 {
	out := make([]int8, n)
	for i := range n {
		b := packed[i/2]
		var nib byte
		if i%2 == 0 {
			nib = b & 0x0f
		} else {
			nib = (b >> 4) & 0x0f
		}
		// Sign-extend 4-bit two's-complement to int8.
		if nib&0x08 != 0 {
			out[i] = int8(nib | 0xf0)
		} else {
			out[i] = int8(nib)
		}
	}
	return out
}
