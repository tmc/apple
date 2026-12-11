//go:build darwin && amd64

// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"math"
	"runtime"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/appleffi"
)

var _gLKMatrixStackGetMatrix2Symbol uintptr
var _gLKMatrixStackGetMatrix2Err error

// TryGLKMatrixStackGetMatrix2 is like [GLKMatrixStackGetMatrix2] but returns an error
// instead of panicking if GLKMatrixStackGetMatrix2 is unavailable at run time.
func TryGLKMatrixStackGetMatrix2(stack GLKMatrixStackRef) (struct{ M [4]float32 }, error) {
	if _gLKMatrixStackGetMatrix2Symbol == 0 {
		return *new(struct{ M [4]float32 }), symbolCallError("GLKMatrixStackGetMatrix2", "10.8", _gLKMatrixStackGetMatrix2Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(stack)
	_f1, _f2, _, _ := appleffi.CallFloat4Widths(_gLKMatrixStackGetMatrix2Symbol, 1, &_args, 0, 0)
	_ret := [4]float32{math.Float32frombits(uint32(uint64(_f1))), math.Float32frombits(uint32(uint64(_f1) >> 32)), math.Float32frombits(uint32(uint64(_f2))), math.Float32frombits(uint32(uint64(_f2) >> 32))}
	return *(*struct{ M [4]float32 })(unsafe.Pointer(&_ret)), nil
}

// GLKMatrixStackGetMatrix2 returns the top-left `2x2` corner of the top matrix.
//
// It panics if GLKMatrixStackGetMatrix2 is unavailable at run time;
// use [TryGLKMatrixStackGetMatrix2] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackGetMatrix2(_:)
func GLKMatrixStackGetMatrix2(stack GLKMatrixStackRef) struct{ M [4]float32 } {
	result, callErr := TryGLKMatrixStackGetMatrix2(stack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackRotateWithVector3Symbol uintptr
var _gLKMatrixStackRotateWithVector3Err error

// TryGLKMatrixStackRotateWithVector3 is like [GLKMatrixStackRotateWithVector3] but returns an error
// instead of panicking if GLKMatrixStackRotateWithVector3 is unavailable at run time.
func TryGLKMatrixStackRotateWithVector3(stack GLKMatrixStackRef, radians float32, axisVector struct{ V [3]float32 }) error {
	if _gLKMatrixStackRotateWithVector3Symbol == 0 {
		return symbolCallError("GLKMatrixStackRotateWithVector3", "10.8", _gLKMatrixStackRotateWithVector3Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(stack)
	_args[1] = uintptr(math.Float32bits(radians))
	_hfa2 := *(*[3]float32)(unsafe.Pointer(&axisVector))
	_args[2] = uintptr(uint64(math.Float32bits(_hfa2[0])) | uint64(math.Float32bits(_hfa2[1]))<<32)
	_args[3] = uintptr(math.Float32bits(_hfa2[2]))
	appleffi.Call(_gLKMatrixStackRotateWithVector3Symbol, 4, &_args, 0xe)
	return nil
}

// GLKMatrixStackRotateWithVector3 replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a rotation around an arbitrary axis.
//
// It panics if GLKMatrixStackRotateWithVector3 is unavailable at run time;
// use [TryGLKMatrixStackRotateWithVector3] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackRotateWithVector3(_:_:_:)
func GLKMatrixStackRotateWithVector3(stack GLKMatrixStackRef, radians float32, axisVector struct{ V [3]float32 }) {
	if callErr := TryGLKMatrixStackRotateWithVector3(stack, radians, axisVector); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackRotateWithVector4Symbol uintptr
var _gLKMatrixStackRotateWithVector4Err error

// TryGLKMatrixStackRotateWithVector4 is like [GLKMatrixStackRotateWithVector4] but returns an error
// instead of panicking if GLKMatrixStackRotateWithVector4 is unavailable at run time.
func TryGLKMatrixStackRotateWithVector4(stack GLKMatrixStackRef, radians float32, axisVector struct{ V [4]float32 }) error {
	if _gLKMatrixStackRotateWithVector4Symbol == 0 {
		return symbolCallError("GLKMatrixStackRotateWithVector4", "10.8", _gLKMatrixStackRotateWithVector4Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(stack)
	_args[1] = uintptr(math.Float32bits(radians))
	_hfa2 := *(*[4]float32)(unsafe.Pointer(&axisVector))
	_args[2] = uintptr(uint64(math.Float32bits(_hfa2[0])) | uint64(math.Float32bits(_hfa2[1]))<<32)
	_args[3] = uintptr(uint64(math.Float32bits(_hfa2[2])) | uint64(math.Float32bits(_hfa2[3]))<<32)
	appleffi.Call(_gLKMatrixStackRotateWithVector4Symbol, 4, &_args, 0xe)
	return nil
}

// GLKMatrixStackRotateWithVector4 replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a rotation around an arbitrary axis.
//
// It panics if GLKMatrixStackRotateWithVector4 is unavailable at run time;
// use [TryGLKMatrixStackRotateWithVector4] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackRotateWithVector4(_:_:_:)
func GLKMatrixStackRotateWithVector4(stack GLKMatrixStackRef, radians float32, axisVector struct{ V [4]float32 }) {
	if callErr := TryGLKMatrixStackRotateWithVector4(stack, radians, axisVector); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackScaleWithVector3Symbol uintptr
var _gLKMatrixStackScaleWithVector3Err error

// TryGLKMatrixStackScaleWithVector3 is like [GLKMatrixStackScaleWithVector3] but returns an error
// instead of panicking if GLKMatrixStackScaleWithVector3 is unavailable at run time.
func TryGLKMatrixStackScaleWithVector3(stack GLKMatrixStackRef, scaleVector struct{ V [3]float32 }) error {
	if _gLKMatrixStackScaleWithVector3Symbol == 0 {
		return symbolCallError("GLKMatrixStackScaleWithVector3", "10.8", _gLKMatrixStackScaleWithVector3Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(stack)
	_hfa1 := *(*[3]float32)(unsafe.Pointer(&scaleVector))
	_args[1] = uintptr(uint64(math.Float32bits(_hfa1[0])) | uint64(math.Float32bits(_hfa1[1]))<<32)
	_args[2] = uintptr(math.Float32bits(_hfa1[2]))
	appleffi.Call(_gLKMatrixStackScaleWithVector3Symbol, 3, &_args, 0x6)
	return nil
}

// GLKMatrixStackScaleWithVector3 replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a scaling operation.
//
// It panics if GLKMatrixStackScaleWithVector3 is unavailable at run time;
// use [TryGLKMatrixStackScaleWithVector3] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackScaleWithVector3(_:_:)
func GLKMatrixStackScaleWithVector3(stack GLKMatrixStackRef, scaleVector struct{ V [3]float32 }) {
	if callErr := TryGLKMatrixStackScaleWithVector3(stack, scaleVector); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackScaleWithVector4Symbol uintptr
var _gLKMatrixStackScaleWithVector4Err error

// TryGLKMatrixStackScaleWithVector4 is like [GLKMatrixStackScaleWithVector4] but returns an error
// instead of panicking if GLKMatrixStackScaleWithVector4 is unavailable at run time.
func TryGLKMatrixStackScaleWithVector4(stack GLKMatrixStackRef, scaleVector struct{ V [4]float32 }) error {
	if _gLKMatrixStackScaleWithVector4Symbol == 0 {
		return symbolCallError("GLKMatrixStackScaleWithVector4", "10.8", _gLKMatrixStackScaleWithVector4Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(stack)
	_hfa1 := *(*[4]float32)(unsafe.Pointer(&scaleVector))
	_args[1] = uintptr(uint64(math.Float32bits(_hfa1[0])) | uint64(math.Float32bits(_hfa1[1]))<<32)
	_args[2] = uintptr(uint64(math.Float32bits(_hfa1[2])) | uint64(math.Float32bits(_hfa1[3]))<<32)
	appleffi.Call(_gLKMatrixStackScaleWithVector4Symbol, 3, &_args, 0x6)
	return nil
}

// GLKMatrixStackScaleWithVector4 replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a scaling operation defined by a vector.
//
// It panics if GLKMatrixStackScaleWithVector4 is unavailable at run time;
// use [TryGLKMatrixStackScaleWithVector4] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackScaleWithVector4(_:_:)
func GLKMatrixStackScaleWithVector4(stack GLKMatrixStackRef, scaleVector struct{ V [4]float32 }) {
	if callErr := TryGLKMatrixStackScaleWithVector4(stack, scaleVector); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackTranslateWithVector3Symbol uintptr
var _gLKMatrixStackTranslateWithVector3Err error

// TryGLKMatrixStackTranslateWithVector3 is like [GLKMatrixStackTranslateWithVector3] but returns an error
// instead of panicking if GLKMatrixStackTranslateWithVector3 is unavailable at run time.
func TryGLKMatrixStackTranslateWithVector3(stack GLKMatrixStackRef, translationVector struct{ V [3]float32 }) error {
	if _gLKMatrixStackTranslateWithVector3Symbol == 0 {
		return symbolCallError("GLKMatrixStackTranslateWithVector3", "10.8", _gLKMatrixStackTranslateWithVector3Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(stack)
	_hfa1 := *(*[3]float32)(unsafe.Pointer(&translationVector))
	_args[1] = uintptr(uint64(math.Float32bits(_hfa1[0])) | uint64(math.Float32bits(_hfa1[1]))<<32)
	_args[2] = uintptr(math.Float32bits(_hfa1[2]))
	appleffi.Call(_gLKMatrixStackTranslateWithVector3Symbol, 3, &_args, 0x6)
	return nil
}

// GLKMatrixStackTranslateWithVector3 replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a translation defined by a vector.
//
// It panics if GLKMatrixStackTranslateWithVector3 is unavailable at run time;
// use [TryGLKMatrixStackTranslateWithVector3] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackTranslateWithVector3(_:_:)
func GLKMatrixStackTranslateWithVector3(stack GLKMatrixStackRef, translationVector struct{ V [3]float32 }) {
	if callErr := TryGLKMatrixStackTranslateWithVector3(stack, translationVector); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackTranslateWithVector4Symbol uintptr
var _gLKMatrixStackTranslateWithVector4Err error

// TryGLKMatrixStackTranslateWithVector4 is like [GLKMatrixStackTranslateWithVector4] but returns an error
// instead of panicking if GLKMatrixStackTranslateWithVector4 is unavailable at run time.
func TryGLKMatrixStackTranslateWithVector4(stack GLKMatrixStackRef, translationVector struct{ V [4]float32 }) error {
	if _gLKMatrixStackTranslateWithVector4Symbol == 0 {
		return symbolCallError("GLKMatrixStackTranslateWithVector4", "10.8", _gLKMatrixStackTranslateWithVector4Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(stack)
	_hfa1 := *(*[4]float32)(unsafe.Pointer(&translationVector))
	_args[1] = uintptr(uint64(math.Float32bits(_hfa1[0])) | uint64(math.Float32bits(_hfa1[1]))<<32)
	_args[2] = uintptr(uint64(math.Float32bits(_hfa1[2])) | uint64(math.Float32bits(_hfa1[3]))<<32)
	appleffi.Call(_gLKMatrixStackTranslateWithVector4Symbol, 3, &_args, 0x6)
	return nil
}

// GLKMatrixStackTranslateWithVector4 replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a translation defined by a vector.
//
// It panics if GLKMatrixStackTranslateWithVector4 is unavailable at run time;
// use [TryGLKMatrixStackTranslateWithVector4] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackTranslateWithVector4(_:_:)
func GLKMatrixStackTranslateWithVector4(stack GLKMatrixStackRef, translationVector struct{ V [4]float32 }) {
	if callErr := TryGLKMatrixStackTranslateWithVector4(stack, translationVector); callErr != nil {
		panic(callErr)
	}
}

var _gLKQuaternionAngleSymbol uintptr
var _gLKQuaternionAngleErr error

// TryGLKQuaternionAngle is like [GLKQuaternionAngle] but returns an error
// instead of panicking if GLKQuaternionAngle is unavailable at run time.
func TryGLKQuaternionAngle(quaternion struct{ Q [4]float32 }) (float32, error) {
	if _gLKQuaternionAngleSymbol == 0 {
		return 0.0, symbolCallError("GLKQuaternionAngle", "10.8", _gLKQuaternionAngleErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float32)(unsafe.Pointer(&quaternion))
	_args[0] = uintptr(uint64(math.Float32bits(_hfa0[0])) | uint64(math.Float32bits(_hfa0[1]))<<32)
	_args[1] = uintptr(uint64(math.Float32bits(_hfa0[2])) | uint64(math.Float32bits(_hfa0[3]))<<32)
	_, _rf1 := appleffi.CallFloat(_gLKQuaternionAngleSymbol, 2, &_args, 0x3)
	return math.Float32frombits(uint32(_rf1)), nil
}

// GLKQuaternionAngle returns the rotation angle of a quaternion.
//
// It panics if GLKQuaternionAngle is unavailable at run time;
// use [TryGLKQuaternionAngle] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKQuaternionAngle(_:)
func GLKQuaternionAngle(quaternion struct{ Q [4]float32 }) float32 {
	result, callErr := TryGLKQuaternionAngle(quaternion)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKQuaternionAxisSymbol uintptr
var _gLKQuaternionAxisErr error

// TryGLKQuaternionAxis is like [GLKQuaternionAxis] but returns an error
// instead of panicking if GLKQuaternionAxis is unavailable at run time.
func TryGLKQuaternionAxis(quaternion struct{ Q [4]float32 }) (struct{ V [3]float32 }, error) {
	if _gLKQuaternionAxisSymbol == 0 {
		return *new(struct{ V [3]float32 }), symbolCallError("GLKQuaternionAxis", "10.8", _gLKQuaternionAxisErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float32)(unsafe.Pointer(&quaternion))
	_args[0] = uintptr(uint64(math.Float32bits(_hfa0[0])) | uint64(math.Float32bits(_hfa0[1]))<<32)
	_args[1] = uintptr(uint64(math.Float32bits(_hfa0[2])) | uint64(math.Float32bits(_hfa0[3]))<<32)
	_f1, _f2, _, _ := appleffi.CallFloat4Widths(_gLKQuaternionAxisSymbol, 2, &_args, 0x3, 0)
	_ret := [3]float32{math.Float32frombits(uint32(uint64(_f1))), math.Float32frombits(uint32(uint64(_f1) >> 32)), math.Float32frombits(uint32(uint64(_f2)))}
	return *(*struct{ V [3]float32 })(unsafe.Pointer(&_ret)), nil
}

// GLKQuaternionAxis returns the axis of rotation of a quaternion.
//
// It panics if GLKQuaternionAxis is unavailable at run time;
// use [TryGLKQuaternionAxis] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKQuaternionAxis(_:)
func GLKQuaternionAxis(quaternion struct{ Q [4]float32 }) struct{ V [3]float32 } {
	result, callErr := TryGLKQuaternionAxis(quaternion)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKQuaternionRotateVector3ArraySymbol uintptr
var _gLKQuaternionRotateVector3ArrayErr error

// TryGLKQuaternionRotateVector3Array is like [GLKQuaternionRotateVector3Array] but returns an error
// instead of panicking if GLKQuaternionRotateVector3Array is unavailable at run time.
func TryGLKQuaternionRotateVector3Array(quaternion struct{ Q [4]float32 }, vectors *struct{ V [3]float32 }, vectorCount uintptr) error {
	if _gLKQuaternionRotateVector3ArraySymbol == 0 {
		return symbolCallError("GLKQuaternionRotateVector3Array", "10.8", _gLKQuaternionRotateVector3ArrayErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if vectors != nil {
		_pinner.Pin(vectors)
	}
	_hfa0 := *(*[4]float32)(unsafe.Pointer(&quaternion))
	_args[0] = uintptr(uint64(math.Float32bits(_hfa0[0])) | uint64(math.Float32bits(_hfa0[1]))<<32)
	_args[1] = uintptr(uint64(math.Float32bits(_hfa0[2])) | uint64(math.Float32bits(_hfa0[3]))<<32)
	_args[2] = uintptr(unsafe.Pointer(vectors))
	_args[3] = vectorCount
	appleffi.Call(_gLKQuaternionRotateVector3ArraySymbol, 4, &_args, 0x3)
	return nil
}

// GLKQuaternionRotateVector3Array applies a quaternion rotation to an array of vectors.
//
// It panics if GLKQuaternionRotateVector3Array is unavailable at run time;
// use [TryGLKQuaternionRotateVector3Array] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKQuaternionRotateVector3Array(_:_:_:)
func GLKQuaternionRotateVector3Array(quaternion struct{ Q [4]float32 }, vectors *struct{ V [3]float32 }, vectorCount uintptr) {
	if callErr := TryGLKQuaternionRotateVector3Array(quaternion, vectors, vectorCount); callErr != nil {
		panic(callErr)
	}
}

var _gLKQuaternionRotateVector4ArraySymbol uintptr
var _gLKQuaternionRotateVector4ArrayErr error

// TryGLKQuaternionRotateVector4Array is like [GLKQuaternionRotateVector4Array] but returns an error
// instead of panicking if GLKQuaternionRotateVector4Array is unavailable at run time.
func TryGLKQuaternionRotateVector4Array(quaternion struct{ Q [4]float32 }, vectors *struct{ V [4]float32 }, vectorCount uintptr) error {
	if _gLKQuaternionRotateVector4ArraySymbol == 0 {
		return symbolCallError("GLKQuaternionRotateVector4Array", "10.8", _gLKQuaternionRotateVector4ArrayErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if vectors != nil {
		_pinner.Pin(vectors)
	}
	_hfa0 := *(*[4]float32)(unsafe.Pointer(&quaternion))
	_args[0] = uintptr(uint64(math.Float32bits(_hfa0[0])) | uint64(math.Float32bits(_hfa0[1]))<<32)
	_args[1] = uintptr(uint64(math.Float32bits(_hfa0[2])) | uint64(math.Float32bits(_hfa0[3]))<<32)
	_args[2] = uintptr(unsafe.Pointer(vectors))
	_args[3] = vectorCount
	appleffi.Call(_gLKQuaternionRotateVector4ArraySymbol, 4, &_args, 0x3)
	return nil
}

// GLKQuaternionRotateVector4Array applies a quaternion rotation to an array of vectors.
//
// It panics if GLKQuaternionRotateVector4Array is unavailable at run time;
// use [TryGLKQuaternionRotateVector4Array] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKQuaternionRotateVector4Array(_:_:_:)
func GLKQuaternionRotateVector4Array(quaternion struct{ Q [4]float32 }, vectors *struct{ V [4]float32 }, vectorCount uintptr) {
	if callErr := TryGLKQuaternionRotateVector4Array(quaternion, vectors, vectorCount); callErr != nil {
		panic(callErr)
	}
}

var _gLKQuaternionSlerpSymbol uintptr
var _gLKQuaternionSlerpErr error

// TryGLKQuaternionSlerp is like [GLKQuaternionSlerp] but returns an error
// instead of panicking if GLKQuaternionSlerp is unavailable at run time.
func TryGLKQuaternionSlerp(quaternionStart struct{ Q [4]float32 }, quaternionEnd struct{ Q [4]float32 }, t float32) (struct{ Q [4]float32 }, error) {
	if _gLKQuaternionSlerpSymbol == 0 {
		return *new(struct{ Q [4]float32 }), symbolCallError("GLKQuaternionSlerp", "10.8", _gLKQuaternionSlerpErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float32)(unsafe.Pointer(&quaternionStart))
	_args[0] = uintptr(uint64(math.Float32bits(_hfa0[0])) | uint64(math.Float32bits(_hfa0[1]))<<32)
	_args[1] = uintptr(uint64(math.Float32bits(_hfa0[2])) | uint64(math.Float32bits(_hfa0[3]))<<32)
	_hfa1 := *(*[4]float32)(unsafe.Pointer(&quaternionEnd))
	_args[2] = uintptr(uint64(math.Float32bits(_hfa1[0])) | uint64(math.Float32bits(_hfa1[1]))<<32)
	_args[3] = uintptr(uint64(math.Float32bits(_hfa1[2])) | uint64(math.Float32bits(_hfa1[3]))<<32)
	_args[4] = uintptr(math.Float32bits(t))
	_f1, _f2, _, _ := appleffi.CallFloat4Widths(_gLKQuaternionSlerpSymbol, 5, &_args, 0x1f, 0x300)
	_ret := [4]float32{math.Float32frombits(uint32(uint64(_f1))), math.Float32frombits(uint32(uint64(_f1) >> 32)), math.Float32frombits(uint32(uint64(_f2))), math.Float32frombits(uint32(uint64(_f2) >> 32))}
	return *(*struct{ Q [4]float32 })(unsafe.Pointer(&_ret)), nil
}

// GLKQuaternionSlerp returns the spherical linear interpolation of two quaternions.
//
// It panics if GLKQuaternionSlerp is unavailable at run time;
// use [TryGLKQuaternionSlerp] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKQuaternionSlerp(_:_:_:)
func GLKQuaternionSlerp(quaternionStart struct{ Q [4]float32 }, quaternionEnd struct{ Q [4]float32 }, t float32) struct{ Q [4]float32 } {
	result, callErr := TryGLKQuaternionSlerp(quaternionStart, quaternionEnd, t)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromGLKMatrix2Symbol uintptr
var _nSStringFromGLKMatrix2Err error

// TryNSStringFromGLKMatrix2 is like [NSStringFromGLKMatrix2] but returns an error
// instead of panicking if NSStringFromGLKMatrix2 is unavailable at run time.
func TryNSStringFromGLKMatrix2(matrix struct{ M [4]float32 }) (*foundation.NSString, error) {
	if _nSStringFromGLKMatrix2Symbol == 0 {
		return nil, symbolCallError("NSStringFromGLKMatrix2", "10.8", _nSStringFromGLKMatrix2Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float32)(unsafe.Pointer(&matrix))
	_args[0] = uintptr(uint64(math.Float32bits(_hfa0[0])) | uint64(math.Float32bits(_hfa0[1]))<<32)
	_args[1] = uintptr(uint64(math.Float32bits(_hfa0[2])) | uint64(math.Float32bits(_hfa0[3]))<<32)
	_r1, _, _ := appleffi.Call(_nSStringFromGLKMatrix2Symbol, 2, &_args, 0x3)
	return *(*(*foundation.NSString))(unsafe.Pointer(&_r1)), nil
}

// NSStringFromGLKMatrix2 returns a string that represents the contents of a matrix.
//
// It panics if NSStringFromGLKMatrix2 is unavailable at run time;
// use [TryNSStringFromGLKMatrix2] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/NSStringFromGLKMatrix2(_:)
func NSStringFromGLKMatrix2(matrix struct{ M [4]float32 }) *foundation.NSString {
	result, callErr := TryNSStringFromGLKMatrix2(matrix)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromGLKQuaternionSymbol uintptr
var _nSStringFromGLKQuaternionErr error

// TryNSStringFromGLKQuaternion is like [NSStringFromGLKQuaternion] but returns an error
// instead of panicking if NSStringFromGLKQuaternion is unavailable at run time.
func TryNSStringFromGLKQuaternion(quaternion struct{ Q [4]float32 }) (*foundation.NSString, error) {
	if _nSStringFromGLKQuaternionSymbol == 0 {
		return nil, symbolCallError("NSStringFromGLKQuaternion", "10.8", _nSStringFromGLKQuaternionErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float32)(unsafe.Pointer(&quaternion))
	_args[0] = uintptr(uint64(math.Float32bits(_hfa0[0])) | uint64(math.Float32bits(_hfa0[1]))<<32)
	_args[1] = uintptr(uint64(math.Float32bits(_hfa0[2])) | uint64(math.Float32bits(_hfa0[3]))<<32)
	_r1, _, _ := appleffi.Call(_nSStringFromGLKQuaternionSymbol, 2, &_args, 0x3)
	return *(*(*foundation.NSString))(unsafe.Pointer(&_r1)), nil
}

// NSStringFromGLKQuaternion returns a string that represents the contents of a quaternion.
//
// It panics if NSStringFromGLKQuaternion is unavailable at run time;
// use [TryNSStringFromGLKQuaternion] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/NSStringFromGLKQuaternion(_:)
func NSStringFromGLKQuaternion(quaternion struct{ Q [4]float32 }) *foundation.NSString {
	result, callErr := TryNSStringFromGLKQuaternion(quaternion)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromGLKVector2Symbol uintptr
var _nSStringFromGLKVector2Err error

// TryNSStringFromGLKVector2 is like [NSStringFromGLKVector2] but returns an error
// instead of panicking if NSStringFromGLKVector2 is unavailable at run time.
func TryNSStringFromGLKVector2(vector struct{ V [2]float32 }) (*foundation.NSString, error) {
	if _nSStringFromGLKVector2Symbol == 0 {
		return nil, symbolCallError("NSStringFromGLKVector2", "10.8", _nSStringFromGLKVector2Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[2]float32)(unsafe.Pointer(&vector))
	_args[0] = uintptr(uint64(math.Float32bits(_hfa0[0])) | uint64(math.Float32bits(_hfa0[1]))<<32)
	_r1, _, _ := appleffi.Call(_nSStringFromGLKVector2Symbol, 1, &_args, 0x1)
	return *(*(*foundation.NSString))(unsafe.Pointer(&_r1)), nil
}

// NSStringFromGLKVector2 returns a string that represents the contents of a vector.
//
// It panics if NSStringFromGLKVector2 is unavailable at run time;
// use [TryNSStringFromGLKVector2] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/NSStringFromGLKVector2(_:)
func NSStringFromGLKVector2(vector struct{ V [2]float32 }) *foundation.NSString {
	result, callErr := TryNSStringFromGLKVector2(vector)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromGLKVector3Symbol uintptr
var _nSStringFromGLKVector3Err error

// TryNSStringFromGLKVector3 is like [NSStringFromGLKVector3] but returns an error
// instead of panicking if NSStringFromGLKVector3 is unavailable at run time.
func TryNSStringFromGLKVector3(vector struct{ V [3]float32 }) (*foundation.NSString, error) {
	if _nSStringFromGLKVector3Symbol == 0 {
		return nil, symbolCallError("NSStringFromGLKVector3", "10.8", _nSStringFromGLKVector3Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[3]float32)(unsafe.Pointer(&vector))
	_args[0] = uintptr(uint64(math.Float32bits(_hfa0[0])) | uint64(math.Float32bits(_hfa0[1]))<<32)
	_args[1] = uintptr(math.Float32bits(_hfa0[2]))
	_r1, _, _ := appleffi.Call(_nSStringFromGLKVector3Symbol, 2, &_args, 0x3)
	return *(*(*foundation.NSString))(unsafe.Pointer(&_r1)), nil
}

// NSStringFromGLKVector3 returns a string that represents the contents of a vector.
//
// It panics if NSStringFromGLKVector3 is unavailable at run time;
// use [TryNSStringFromGLKVector3] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/NSStringFromGLKVector3(_:)
func NSStringFromGLKVector3(vector struct{ V [3]float32 }) *foundation.NSString {
	result, callErr := TryNSStringFromGLKVector3(vector)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromGLKVector4Symbol uintptr
var _nSStringFromGLKVector4Err error

// TryNSStringFromGLKVector4 is like [NSStringFromGLKVector4] but returns an error
// instead of panicking if NSStringFromGLKVector4 is unavailable at run time.
func TryNSStringFromGLKVector4(vector struct{ V [4]float32 }) (*foundation.NSString, error) {
	if _nSStringFromGLKVector4Symbol == 0 {
		return nil, symbolCallError("NSStringFromGLKVector4", "10.8", _nSStringFromGLKVector4Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float32)(unsafe.Pointer(&vector))
	_args[0] = uintptr(uint64(math.Float32bits(_hfa0[0])) | uint64(math.Float32bits(_hfa0[1]))<<32)
	_args[1] = uintptr(uint64(math.Float32bits(_hfa0[2])) | uint64(math.Float32bits(_hfa0[3]))<<32)
	_r1, _, _ := appleffi.Call(_nSStringFromGLKVector4Symbol, 2, &_args, 0x3)
	return *(*(*foundation.NSString))(unsafe.Pointer(&_r1)), nil
}

// NSStringFromGLKVector4 returns a string that represents the contents of a vector.
//
// It panics if NSStringFromGLKVector4 is unavailable at run time;
// use [TryNSStringFromGLKVector4] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/NSStringFromGLKVector4(_:)
func NSStringFromGLKVector4(vector struct{ V [4]float32 }) *foundation.NSString {
	result, callErr := TryNSStringFromGLKVector4(vector)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_gLKMatrixStackGetMatrix2Symbol, &_gLKMatrixStackGetMatrix2Err, frameworkHandle, "GLKMatrixStackGetMatrix2", "10.8")
	registerSymbol(&_gLKMatrixStackRotateWithVector3Symbol, &_gLKMatrixStackRotateWithVector3Err, frameworkHandle, "GLKMatrixStackRotateWithVector3", "10.8")
	registerSymbol(&_gLKMatrixStackRotateWithVector4Symbol, &_gLKMatrixStackRotateWithVector4Err, frameworkHandle, "GLKMatrixStackRotateWithVector4", "10.8")
	registerSymbol(&_gLKMatrixStackScaleWithVector3Symbol, &_gLKMatrixStackScaleWithVector3Err, frameworkHandle, "GLKMatrixStackScaleWithVector3", "10.8")
	registerSymbol(&_gLKMatrixStackScaleWithVector4Symbol, &_gLKMatrixStackScaleWithVector4Err, frameworkHandle, "GLKMatrixStackScaleWithVector4", "10.8")
	registerSymbol(&_gLKMatrixStackTranslateWithVector3Symbol, &_gLKMatrixStackTranslateWithVector3Err, frameworkHandle, "GLKMatrixStackTranslateWithVector3", "10.8")
	registerSymbol(&_gLKMatrixStackTranslateWithVector4Symbol, &_gLKMatrixStackTranslateWithVector4Err, frameworkHandle, "GLKMatrixStackTranslateWithVector4", "10.8")
	registerSymbol(&_gLKQuaternionAngleSymbol, &_gLKQuaternionAngleErr, frameworkHandle, "GLKQuaternionAngle", "10.8")
	registerSymbol(&_gLKQuaternionAxisSymbol, &_gLKQuaternionAxisErr, frameworkHandle, "GLKQuaternionAxis", "10.8")
	registerSymbol(&_gLKQuaternionRotateVector3ArraySymbol, &_gLKQuaternionRotateVector3ArrayErr, frameworkHandle, "GLKQuaternionRotateVector3Array", "10.8")
	registerSymbol(&_gLKQuaternionRotateVector4ArraySymbol, &_gLKQuaternionRotateVector4ArrayErr, frameworkHandle, "GLKQuaternionRotateVector4Array", "10.8")
	registerSymbol(&_gLKQuaternionSlerpSymbol, &_gLKQuaternionSlerpErr, frameworkHandle, "GLKQuaternionSlerp", "10.8")
	registerSymbol(&_nSStringFromGLKMatrix2Symbol, &_nSStringFromGLKMatrix2Err, frameworkHandle, "NSStringFromGLKMatrix2", "10.8")
	registerSymbol(&_nSStringFromGLKQuaternionSymbol, &_nSStringFromGLKQuaternionErr, frameworkHandle, "NSStringFromGLKQuaternion", "10.8")
	registerSymbol(&_nSStringFromGLKVector2Symbol, &_nSStringFromGLKVector2Err, frameworkHandle, "NSStringFromGLKVector2", "10.8")
	registerSymbol(&_nSStringFromGLKVector3Symbol, &_nSStringFromGLKVector3Err, frameworkHandle, "NSStringFromGLKVector3", "10.8")
	registerSymbol(&_nSStringFromGLKVector4Symbol, &_nSStringFromGLKVector4Err, frameworkHandle, "NSStringFromGLKVector4", "10.8")
}
