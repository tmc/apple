//go:build !darwin || !arm64

package jaccl

func reduceUint8Sum(dst, src []byte)      { reduceUint8SumScalar(dst, src) }
func fuseUint8Sum(dst, a, b []byte)       { fuseUint8SumScalar(dst, a, b) }
func reduceFloat16Sum(dst, src []byte)    { reduceFloat16SumScalar(dst, src) }
func fuseFloat16Sum(dst, a, b []byte)     { fuseFloat16SumScalar(dst, a, b) }
func reduceFloat16Max(dst, src []byte)    { reduceFloat16MaxScalar(dst, src) }
func fuseFloat16Max(dst, a, b []byte)     { fuseFloat16MaxScalar(dst, a, b) }
func reduceFloat16Min(dst, src []byte)    { reduceFloat16MinScalar(dst, src) }
func fuseFloat16Min(dst, a, b []byte)     { fuseFloat16MinScalar(dst, a, b) }
func reduceBFloat16Sum(dst, src []byte)   { reduceBFloat16SumScalar(dst, src) }
func fuseBFloat16Sum(dst, a, b []byte)    { fuseBFloat16SumScalar(dst, a, b) }
func reduceBFloat16Max(dst, src []byte)   { reduceBFloat16MaxScalar(dst, src) }
func fuseBFloat16Max(dst, a, b []byte)    { fuseBFloat16MaxScalar(dst, a, b) }
func reduceBFloat16Min(dst, src []byte)   { reduceBFloat16MinScalar(dst, src) }
func fuseBFloat16Min(dst, a, b []byte)    { fuseBFloat16MinScalar(dst, a, b) }
func reduceFloat32Sum(dst, src []byte)    { reduceFloat32SumScalar(dst, src) }
func fuseFloat32Sum(dst, a, b []byte)     { fuseFloat32SumScalar(dst, a, b) }
func reduceFloat32Max(dst, src []byte)    { reduceFloat32MaxScalar(dst, src) }
func fuseFloat32Max(dst, a, b []byte)     { fuseFloat32MaxScalar(dst, a, b) }
func reduceFloat32Min(dst, src []byte)    { reduceFloat32MinScalar(dst, src) }
func fuseFloat32Min(dst, a, b []byte)     { fuseFloat32MinScalar(dst, a, b) }
func reduceUint32Sum(dst, src []byte)     { reduceUint32SumScalar(dst, src) }
func fuseUint32Sum(dst, a, b []byte)      { fuseUint32SumScalar(dst, a, b) }
func reduceInt32Max(dst, src []byte)      { reduceInt32MaxScalar(dst, src) }
func fuseInt32Max(dst, a, b []byte)       { fuseInt32MaxScalar(dst, a, b) }
func reduceInt32Min(dst, src []byte)      { reduceInt32MinScalar(dst, src) }
func fuseInt32Min(dst, a, b []byte)       { fuseInt32MinScalar(dst, a, b) }
func reduceUint32Max(dst, src []byte)     { reduceUint32MaxScalar(dst, src) }
func fuseUint32Max(dst, a, b []byte)      { fuseUint32MaxScalar(dst, a, b) }
func reduceUint32Min(dst, src []byte)     { reduceUint32MinScalar(dst, src) }
func fuseUint32Min(dst, a, b []byte)      { fuseUint32MinScalar(dst, a, b) }
func reduceUint64Sum(dst, src []byte)     { reduceUint64SumScalar(dst, src) }
func fuseUint64Sum(dst, a, b []byte)      { fuseUint64SumScalar(dst, a, b) }
func reduceInt64Max(dst, src []byte)      { reduceInt64MaxScalar(dst, src) }
func fuseInt64Max(dst, a, b []byte)       { fuseInt64MaxScalar(dst, a, b) }
func reduceInt64Min(dst, src []byte)      { reduceInt64MinScalar(dst, src) }
func fuseInt64Min(dst, a, b []byte)       { fuseInt64MinScalar(dst, a, b) }
func reduceUint64Max(dst, src []byte)     { reduceUint64MaxScalar(dst, src) }
func fuseUint64Max(dst, a, b []byte)      { fuseUint64MaxScalar(dst, a, b) }
func reduceUint64Min(dst, src []byte)     { reduceUint64MinScalar(dst, src) }
func fuseUint64Min(dst, a, b []byte)      { fuseUint64MinScalar(dst, a, b) }
