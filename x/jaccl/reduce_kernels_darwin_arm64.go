//go:build darwin && arm64

package jaccl

import "syscall"

var hasARM64BF16 = func() bool {
	v, err := syscall.SysctlUint32("hw.optional.arm.FEAT_BF16")
	return err == nil && v == 1
}()

func reduceUint8Sum(dst, src []byte) {
	n := len(src) &^ 31
	if n != 0 {
		reduceUint8SumNEON(dst[:n], src[:n])
	}
	reduceUint8SumScalar(dst[n:], src[n:])
}

func fuseUint8Sum(dst, a, b []byte) {
	n := len(a) &^ 31
	if n != 0 {
		fuseUint8SumNEON(dst[:n], a[:n], b[:n])
	}
	fuseUint8SumScalar(dst[n:], a[n:], b[n:])
}

func reduceFloat16Sum(dst, src []byte) {
	n := len(src) &^ 31
	if n != 0 {
		reduceFloat16SumNEON(dst[:n], src[:n])
	}
	if n < len(src) {
		reduceFloat16SumScalar(dst[n:], src[n:])
	}
}

func fuseFloat16Sum(dst, a, b []byte) {
	n := len(a) &^ 31
	if n != 0 {
		fuseFloat16SumNEON(dst[:n], a[:n], b[:n])
	}
	if n < len(a) {
		fuseFloat16SumScalar(dst[n:], a[n:], b[n:])
	}
}

func reduceFloat16Max(dst, src []byte) {
	n := len(src) &^ 31
	if n != 0 {
		reduceFloat16MaxNEON(dst[:n], src[:n])
	}
	reduceFloat16MaxScalar(dst[n:], src[n:])
}

func fuseFloat16Max(dst, a, b []byte) {
	n := len(a) &^ 31
	if n != 0 {
		fuseFloat16MaxNEON(dst[:n], a[:n], b[:n])
	}
	fuseFloat16MaxScalar(dst[n:], a[n:], b[n:])
}

func reduceFloat16Min(dst, src []byte) {
	n := len(src) &^ 31
	if n != 0 {
		reduceFloat16MinNEON(dst[:n], src[:n])
	}
	reduceFloat16MinScalar(dst[n:], src[n:])
}

func fuseFloat16Min(dst, a, b []byte) {
	n := len(a) &^ 31
	if n != 0 {
		fuseFloat16MinNEON(dst[:n], a[:n], b[:n])
	}
	fuseFloat16MinScalar(dst[n:], a[n:], b[n:])
}

func reduceBFloat16Sum(dst, src []byte) {
	n := len(src) &^ 15
	if n != 0 {
		if hasARM64BF16 {
			reduceBFloat16SumBF16(dst[:n], src[:n])
		} else {
			reduceBFloat16SumNEON(dst[:n], src[:n])
		}
	}
	if n < len(src) {
		reduceBFloat16SumScalar(dst[n:], src[n:])
	}
}

func fuseBFloat16Sum(dst, a, b []byte) {
	n := len(a) &^ 15
	if n != 0 {
		if hasARM64BF16 {
			fuseBFloat16SumBF16(dst[:n], a[:n], b[:n])
		} else {
			fuseBFloat16SumNEON(dst[:n], a[:n], b[:n])
		}
	}
	if n < len(a) {
		fuseBFloat16SumScalar(dst[n:], a[n:], b[n:])
	}
}

func reduceBFloat16Max(dst, src []byte) {
	n := len(src) &^ 15
	if n != 0 {
		reduceBFloat16MaxNEON(dst[:n], src[:n])
	}
	reduceBFloat16MaxScalar(dst[n:], src[n:])
}

func fuseBFloat16Max(dst, a, b []byte) {
	n := len(a) &^ 15
	if n != 0 {
		fuseBFloat16MaxNEON(dst[:n], a[:n], b[:n])
	}
	fuseBFloat16MaxScalar(dst[n:], a[n:], b[n:])
}

func reduceBFloat16Min(dst, src []byte) {
	n := len(src) &^ 15
	if n != 0 {
		reduceBFloat16MinNEON(dst[:n], src[:n])
	}
	reduceBFloat16MinScalar(dst[n:], src[n:])
}

func fuseBFloat16Min(dst, a, b []byte) {
	n := len(a) &^ 15
	if n != 0 {
		fuseBFloat16MinNEON(dst[:n], a[:n], b[:n])
	}
	fuseBFloat16MinScalar(dst[n:], a[n:], b[n:])
}

func reduceFloat32Sum(dst, src []byte) {
	n := len(src) &^ 31
	if n != 0 {
		reduceFloat32SumNEON(dst[:n], src[:n])
	}
	if n < len(src) {
		reduceFloat32SumScalar(dst[n:], src[n:])
	}
}

func fuseFloat32Sum(dst, a, b []byte) {
	n := len(a) &^ 31
	if n != 0 {
		fuseFloat32SumNEON(dst[:n], a[:n], b[:n])
	}
	if n < len(a) {
		fuseFloat32SumScalar(dst[n:], a[n:], b[n:])
	}
}

func reduceFloat32Max(dst, src []byte) {
	n := len(src) &^ 31
	if n != 0 {
		reduceFloat32MaxNEON(dst[:n], src[:n])
	}
	reduceFloat32MaxScalar(dst[n:], src[n:])
}

func fuseFloat32Max(dst, a, b []byte) {
	n := len(a) &^ 31
	if n != 0 {
		fuseFloat32MaxNEON(dst[:n], a[:n], b[:n])
	}
	fuseFloat32MaxScalar(dst[n:], a[n:], b[n:])
}

func reduceFloat32Min(dst, src []byte) {
	n := len(src) &^ 31
	if n != 0 {
		reduceFloat32MinNEON(dst[:n], src[:n])
	}
	reduceFloat32MinScalar(dst[n:], src[n:])
}

func fuseFloat32Min(dst, a, b []byte) {
	n := len(a) &^ 31
	if n != 0 {
		fuseFloat32MinNEON(dst[:n], a[:n], b[:n])
	}
	fuseFloat32MinScalar(dst[n:], a[n:], b[n:])
}

func reduceUint32Sum(dst, src []byte) {
	n := len(src) &^ 31
	if n != 0 {
		reduceUint32SumNEON(dst[:n], src[:n])
	}
	reduceUint32SumScalar(dst[n:], src[n:])
}

func fuseUint32Sum(dst, a, b []byte) {
	n := len(a) &^ 31
	if n != 0 {
		fuseUint32SumNEON(dst[:n], a[:n], b[:n])
	}
	fuseUint32SumScalar(dst[n:], a[n:], b[n:])
}

func reduceInt32Max(dst, src []byte) {
	n := len(src) &^ 31
	if n != 0 {
		reduceInt32MaxNEON(dst[:n], src[:n])
	}
	reduceInt32MaxScalar(dst[n:], src[n:])
}

func fuseInt32Max(dst, a, b []byte) {
	n := len(a) &^ 31
	if n != 0 {
		fuseInt32MaxNEON(dst[:n], a[:n], b[:n])
	}
	fuseInt32MaxScalar(dst[n:], a[n:], b[n:])
}

func reduceInt32Min(dst, src []byte) {
	n := len(src) &^ 31
	if n != 0 {
		reduceInt32MinNEON(dst[:n], src[:n])
	}
	reduceInt32MinScalar(dst[n:], src[n:])
}

func fuseInt32Min(dst, a, b []byte) {
	n := len(a) &^ 31
	if n != 0 {
		fuseInt32MinNEON(dst[:n], a[:n], b[:n])
	}
	fuseInt32MinScalar(dst[n:], a[n:], b[n:])
}

func reduceUint32Max(dst, src []byte) {
	n := len(src) &^ 31
	if n != 0 {
		reduceUint32MaxNEON(dst[:n], src[:n])
	}
	reduceUint32MaxScalar(dst[n:], src[n:])
}

func fuseUint32Max(dst, a, b []byte) {
	n := len(a) &^ 31
	if n != 0 {
		fuseUint32MaxNEON(dst[:n], a[:n], b[:n])
	}
	fuseUint32MaxScalar(dst[n:], a[n:], b[n:])
}

func reduceUint32Min(dst, src []byte) {
	n := len(src) &^ 31
	if n != 0 {
		reduceUint32MinNEON(dst[:n], src[:n])
	}
	reduceUint32MinScalar(dst[n:], src[n:])
}

func fuseUint32Min(dst, a, b []byte) {
	n := len(a) &^ 31
	if n != 0 {
		fuseUint32MinNEON(dst[:n], a[:n], b[:n])
	}
	fuseUint32MinScalar(dst[n:], a[n:], b[n:])
}

func reduceUint64Sum(dst, src []byte) {
	n := len(src) &^ 31
	if n != 0 {
		reduceUint64SumNEON(dst[:n], src[:n])
	}
	reduceUint64SumScalar(dst[n:], src[n:])
}

func fuseUint64Sum(dst, a, b []byte) {
	n := len(a) &^ 31
	if n != 0 {
		fuseUint64SumNEON(dst[:n], a[:n], b[:n])
	}
	fuseUint64SumScalar(dst[n:], a[n:], b[n:])
}

func reduceInt64Max(dst, src []byte) {
	n := len(src) &^ 31
	if n != 0 {
		reduceInt64MaxNEON(dst[:n], src[:n])
	}
	reduceInt64MaxScalar(dst[n:], src[n:])
}

func fuseInt64Max(dst, a, b []byte) {
	n := len(a) &^ 31
	if n != 0 {
		fuseInt64MaxNEON(dst[:n], a[:n], b[:n])
	}
	fuseInt64MaxScalar(dst[n:], a[n:], b[n:])
}

func reduceInt64Min(dst, src []byte) {
	n := len(src) &^ 31
	if n != 0 {
		reduceInt64MinNEON(dst[:n], src[:n])
	}
	reduceInt64MinScalar(dst[n:], src[n:])
}

func fuseInt64Min(dst, a, b []byte) {
	n := len(a) &^ 31
	if n != 0 {
		fuseInt64MinNEON(dst[:n], a[:n], b[:n])
	}
	fuseInt64MinScalar(dst[n:], a[n:], b[n:])
}

func reduceUint64Max(dst, src []byte) {
	n := len(src) &^ 31
	if n != 0 {
		reduceUint64MaxNEON(dst[:n], src[:n])
	}
	reduceUint64MaxScalar(dst[n:], src[n:])
}

func fuseUint64Max(dst, a, b []byte) {
	n := len(a) &^ 31
	if n != 0 {
		fuseUint64MaxNEON(dst[:n], a[:n], b[:n])
	}
	fuseUint64MaxScalar(dst[n:], a[n:], b[n:])
}

func reduceUint64Min(dst, src []byte) {
	n := len(src) &^ 31
	if n != 0 {
		reduceUint64MinNEON(dst[:n], src[:n])
	}
	reduceUint64MinScalar(dst[n:], src[n:])
}

func fuseUint64Min(dst, a, b []byte) {
	n := len(a) &^ 31
	if n != 0 {
		fuseUint64MinNEON(dst[:n], a[:n], b[:n])
	}
	fuseUint64MinScalar(dst[n:], a[n:], b[n:])
}

//go:noescape
func reduceUint8SumNEON(dst, src []byte)

//go:noescape
func fuseUint8SumNEON(dst, a, b []byte)

//go:noescape
func reduceFloat16SumNEON(dst, src []byte)

//go:noescape
func fuseFloat16SumNEON(dst, a, b []byte)

//go:noescape
func reduceFloat16MaxNEON(dst, src []byte)

//go:noescape
func fuseFloat16MaxNEON(dst, a, b []byte)

//go:noescape
func reduceFloat16MinNEON(dst, src []byte)

//go:noescape
func fuseFloat16MinNEON(dst, a, b []byte)

//go:noescape
func reduceBFloat16SumNEON(dst, src []byte)

//go:noescape
func reduceBFloat16SumBF16(dst, src []byte)

//go:noescape
func fuseBFloat16SumNEON(dst, a, b []byte)

//go:noescape
func fuseBFloat16SumBF16(dst, a, b []byte)

//go:noescape
func reduceBFloat16MaxNEON(dst, src []byte)

//go:noescape
func fuseBFloat16MaxNEON(dst, a, b []byte)

//go:noescape
func reduceBFloat16MinNEON(dst, src []byte)

//go:noescape
func fuseBFloat16MinNEON(dst, a, b []byte)

//go:noescape
func reduceFloat32SumNEON(dst, src []byte)

//go:noescape
func fuseFloat32SumNEON(dst, a, b []byte)

//go:noescape
func reduceFloat32MaxNEON(dst, src []byte)

//go:noescape
func fuseFloat32MaxNEON(dst, a, b []byte)

//go:noescape
func reduceFloat32MinNEON(dst, src []byte)

//go:noescape
func fuseFloat32MinNEON(dst, a, b []byte)

//go:noescape
func reduceUint32SumNEON(dst, src []byte)

//go:noescape
func fuseUint32SumNEON(dst, a, b []byte)

//go:noescape
func reduceInt32MaxNEON(dst, src []byte)

//go:noescape
func fuseInt32MaxNEON(dst, a, b []byte)

//go:noescape
func reduceInt32MinNEON(dst, src []byte)

//go:noescape
func fuseInt32MinNEON(dst, a, b []byte)

//go:noescape
func reduceUint32MaxNEON(dst, src []byte)

//go:noescape
func fuseUint32MaxNEON(dst, a, b []byte)

//go:noescape
func reduceUint32MinNEON(dst, src []byte)

//go:noescape
func fuseUint32MinNEON(dst, a, b []byte)

//go:noescape
func reduceUint64SumNEON(dst, src []byte)

//go:noescape
func fuseUint64SumNEON(dst, a, b []byte)

//go:noescape
func reduceInt64MaxNEON(dst, src []byte)

//go:noescape
func fuseInt64MaxNEON(dst, a, b []byte)

//go:noescape
func reduceInt64MinNEON(dst, src []byte)

//go:noescape
func fuseInt64MinNEON(dst, a, b []byte)

//go:noescape
func reduceUint64MaxNEON(dst, src []byte)

//go:noescape
func fuseUint64MaxNEON(dst, a, b []byte)

//go:noescape
func reduceUint64MinNEON(dst, src []byte)

//go:noescape
func fuseUint64MinNEON(dst, a, b []byte)
