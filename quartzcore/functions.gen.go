// Code generated from Apple documentation for QuartzCore. DO NOT EDIT.

package quartzcore

import (
	"fmt"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
)

type unavailableSymbolError struct {
	symbol     string
	introduced string
	cause      error
}

func (e *unavailableSymbolError) Error() string {
	if e == nil {
		return ""
	}
	if e.introduced != "" {
		return fmt.Sprintf("QuartzCore: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("QuartzCore: symbol %s unavailable on this system", e.symbol)
}

func (e *unavailableSymbolError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func missingSymbolError(name, introduced string, cause error) error {
	return &unavailableSymbolError{
		symbol:     name,
		introduced: introduced,
		cause:      cause,
	}
}

func symbolCallError(name, introduced string, err error) error {
	if err != nil {
		return err
	}
	if frameworkHandle == 0 {
		return fmt.Errorf("QuartzCore: symbol %s unavailable because the framework could not be loaded", name)
	}
	return missingSymbolError(name, introduced, nil)
}

// registerFunc resolves a framework symbol and registers it as a Go function.
func registerFunc(fptr any, errDst *error, handle uintptr, name, introduced string) {
	sym, err := purego.Dlsym(handle, name)
	if err != nil || sym == 0 {
		*errDst = missingSymbolError(name, introduced, err)
		return
	}
	defer func() {
		if r := recover(); r != nil {
			*errDst = fmt.Errorf("QuartzCore: register symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	*errDst = nil
}

// registerSymbol resolves a framework symbol and stores its raw address.
func registerSymbol(dst *uintptr, errDst *error, handle uintptr, name, introduced string) {
	sym, err := purego.Dlsym(handle, name)
	if err != nil || sym == 0 {
		*errDst = missingSymbolError(name, introduced, err)
		return
	}
	*dst = sym
	*errDst = nil
}

// SymbolAddress returns the address of name in QuartzCore, whether or not
// this package generated a binding for it.
//
// What is generated is bounded by what is documented, and for a private
// framework that is whatever a manifest happened to enumerate. The dylib
// usually exports far more. Without this, a symbol nobody wrote down is
// unreachable from a package that has already loaded the image holding it, and
// the generated surface becomes a ceiling instead of a floor.
//
// The lookup is scoped to this framework's handle, not RTLD_DEFAULT, so a
// symbol some other loaded image exports is not reported as this one's.
func SymbolAddress(name string) (uintptr, error) {
	if frameworkHandle == 0 {
		return 0, fmt.Errorf("QuartzCore: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// BindFunc binds the QuartzCore symbol name into fptr, which must be a
// pointer to a func variable.
//
// The caller supplies the signature, and nothing checks it. A dylib records no
// argument count or types for a C symbol, so a wrong signature here is not a
// type error: it is the wrong number of machine words moved on a live stack,
// and the failure surfaces somewhere else entirely. Prefer a generated binding,
// whose signature carries recorded evidence, and reach for this only for a
// symbol that has none.
// purego.RegisterFunc panics on a signature it cannot lower; that is recovered
// and returned, because an escape hatch that takes down the process on a
// mistyped experiment is not one anybody can experiment with.
func BindFunc(fptr any, name string) (err error) {
	sym, err := SymbolAddress(name)
	if err != nil {
		return err
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("QuartzCore: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _cACurrentMediaTime func() corefoundation.CFTimeInterval
var _cACurrentMediaTimeErr error

// TryCACurrentMediaTime is like [CACurrentMediaTime] but returns an error
// instead of panicking if CACurrentMediaTime is unavailable at run time.
func TryCACurrentMediaTime() (corefoundation.CFTimeInterval, error) {
	if _cACurrentMediaTime == nil {
		return *new(corefoundation.CFTimeInterval), symbolCallError("CACurrentMediaTime", "10.5", _cACurrentMediaTimeErr)
	}
	return _cACurrentMediaTime(), nil
}

// CACurrentMediaTime returns the current absolute time, in seconds.
//
// It panics if CACurrentMediaTime is unavailable at run time;
// use [TryCACurrentMediaTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/QuartzCore/CACurrentMediaTime()
func CACurrentMediaTime() corefoundation.CFTimeInterval {
	result, callErr := TryCACurrentMediaTime()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAFrameRateRangeIsEqualToRange func(range_ CAFrameRateRange, other CAFrameRateRange) bool
var _cAFrameRateRangeIsEqualToRangeErr error

// TryCAFrameRateRangeIsEqualToRange is like [CAFrameRateRangeIsEqualToRange] but returns an error
// instead of panicking if CAFrameRateRangeIsEqualToRange is unavailable at run time.
func TryCAFrameRateRangeIsEqualToRange(range_ CAFrameRateRange, other CAFrameRateRange) (bool, error) {
	if _cAFrameRateRangeIsEqualToRange == nil {
		return false, symbolCallError("CAFrameRateRangeIsEqualToRange", "12.0", _cAFrameRateRangeIsEqualToRangeErr)
	}
	return _cAFrameRateRangeIsEqualToRange(range_, other), nil
}

// CAFrameRateRangeIsEqualToRange.
//
// It panics if CAFrameRateRangeIsEqualToRange is unavailable at run time;
// use [TryCAFrameRateRangeIsEqualToRange] to get an error instead.
//
// See: https://developer.apple.com/documentation/QuartzCore/CAFrameRateRangeIsEqualToRange
func CAFrameRateRangeIsEqualToRange(range_ CAFrameRateRange, other CAFrameRateRange) bool {
	result, callErr := TryCAFrameRateRangeIsEqualToRange(range_, other)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAFrameRateRangeMake func(minimum float32, maximum float32, preferred float32) CAFrameRateRange
var _cAFrameRateRangeMakeErr error

// TryCAFrameRateRangeMake is like [CAFrameRateRangeMake] but returns an error
// instead of panicking if CAFrameRateRangeMake is unavailable at run time.
func TryCAFrameRateRangeMake(minimum float32, maximum float32, preferred float32) (CAFrameRateRange, error) {
	if _cAFrameRateRangeMake == nil {
		return CAFrameRateRange{}, symbolCallError("CAFrameRateRangeMake", "12.0", _cAFrameRateRangeMakeErr)
	}
	return _cAFrameRateRangeMake(minimum, maximum, preferred), nil
}

// CAFrameRateRangeMake.
//
// It panics if CAFrameRateRangeMake is unavailable at run time;
// use [TryCAFrameRateRangeMake] to get an error instead.
//
// See: https://developer.apple.com/documentation/QuartzCore/CAFrameRateRangeMake
func CAFrameRateRangeMake(minimum float32, maximum float32, preferred float32) CAFrameRateRange {
	result, callErr := TryCAFrameRateRangeMake(minimum, maximum, preferred)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cATransform3DConcat func(a CATransform3D, b CATransform3D) CATransform3D
var _cATransform3DConcatErr error

// TryCATransform3DConcat is like [CATransform3DConcat] but returns an error
// instead of panicking if CATransform3DConcat is unavailable at run time.
func TryCATransform3DConcat(a CATransform3D, b CATransform3D) (CATransform3D, error) {
	if _cATransform3DConcat == nil {
		return CATransform3D{}, symbolCallError("CATransform3DConcat", "10.5", _cATransform3DConcatErr)
	}
	return _cATransform3DConcat(a, b), nil
}

// CATransform3DConcat concatenates `b` to `a` and returns the result: `t = a * b`.
//
// It panics if CATransform3DConcat is unavailable at run time;
// use [TryCATransform3DConcat] to get an error instead.
//
// See: https://developer.apple.com/documentation/QuartzCore/CATransform3DConcat(_:_:)
func CATransform3DConcat(a CATransform3D, b CATransform3D) CATransform3D {
	result, callErr := TryCATransform3DConcat(a, b)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cATransform3DEqualToTransform func(a CATransform3D, b CATransform3D) bool
var _cATransform3DEqualToTransformErr error

// TryCATransform3DEqualToTransform is like [CATransform3DEqualToTransform] but returns an error
// instead of panicking if CATransform3DEqualToTransform is unavailable at run time.
func TryCATransform3DEqualToTransform(a CATransform3D, b CATransform3D) (bool, error) {
	if _cATransform3DEqualToTransform == nil {
		return false, symbolCallError("CATransform3DEqualToTransform", "10.5", _cATransform3DEqualToTransformErr)
	}
	return _cATransform3DEqualToTransform(a, b), nil
}

// CATransform3DEqualToTransform returns a Boolean value that indicates whether the two transforms are exactly equal.
//
// It panics if CATransform3DEqualToTransform is unavailable at run time;
// use [TryCATransform3DEqualToTransform] to get an error instead.
//
// See: https://developer.apple.com/documentation/QuartzCore/CATransform3DEqualToTransform(_:_:)
func CATransform3DEqualToTransform(a CATransform3D, b CATransform3D) bool {
	result, callErr := TryCATransform3DEqualToTransform(a, b)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cATransform3DGetAffineTransform func(t CATransform3D) corefoundation.CGAffineTransform
var _cATransform3DGetAffineTransformErr error

// TryCATransform3DGetAffineTransform is like [CATransform3DGetAffineTransform] but returns an error
// instead of panicking if CATransform3DGetAffineTransform is unavailable at run time.
func TryCATransform3DGetAffineTransform(t CATransform3D) (corefoundation.CGAffineTransform, error) {
	if _cATransform3DGetAffineTransform == nil {
		return corefoundation.CGAffineTransform{}, symbolCallError("CATransform3DGetAffineTransform", "10.5", _cATransform3DGetAffineTransformErr)
	}
	return _cATransform3DGetAffineTransform(t), nil
}

// CATransform3DGetAffineTransform returns the affine transform represented by `t`.
//
// It panics if CATransform3DGetAffineTransform is unavailable at run time;
// use [TryCATransform3DGetAffineTransform] to get an error instead.
//
// See: https://developer.apple.com/documentation/QuartzCore/CATransform3DGetAffineTransform(_:)
func CATransform3DGetAffineTransform(t CATransform3D) corefoundation.CGAffineTransform {
	result, callErr := TryCATransform3DGetAffineTransform(t)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cATransform3DInvert func(t CATransform3D) CATransform3D
var _cATransform3DInvertErr error

// TryCATransform3DInvert is like [CATransform3DInvert] but returns an error
// instead of panicking if CATransform3DInvert is unavailable at run time.
func TryCATransform3DInvert(t CATransform3D) (CATransform3D, error) {
	if _cATransform3DInvert == nil {
		return CATransform3D{}, symbolCallError("CATransform3DInvert", "10.5", _cATransform3DInvertErr)
	}
	return _cATransform3DInvert(t), nil
}

// CATransform3DInvert inverts `t` and returns the result.
//
// It panics if CATransform3DInvert is unavailable at run time;
// use [TryCATransform3DInvert] to get an error instead.
//
// See: https://developer.apple.com/documentation/QuartzCore/CATransform3DInvert(_:)
func CATransform3DInvert(t CATransform3D) CATransform3D {
	result, callErr := TryCATransform3DInvert(t)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cATransform3DIsAffine func(t CATransform3D) bool
var _cATransform3DIsAffineErr error

// TryCATransform3DIsAffine is like [CATransform3DIsAffine] but returns an error
// instead of panicking if CATransform3DIsAffine is unavailable at run time.
func TryCATransform3DIsAffine(t CATransform3D) (bool, error) {
	if _cATransform3DIsAffine == nil {
		return false, symbolCallError("CATransform3DIsAffine", "10.5", _cATransform3DIsAffineErr)
	}
	return _cATransform3DIsAffine(t), nil
}

// CATransform3DIsAffine returns a Boolean value that indicates whether a transform can be exactly represented by an affine transform.
//
// It panics if CATransform3DIsAffine is unavailable at run time;
// use [TryCATransform3DIsAffine] to get an error instead.
//
// See: https://developer.apple.com/documentation/QuartzCore/CATransform3DIsAffine(_:)
func CATransform3DIsAffine(t CATransform3D) bool {
	result, callErr := TryCATransform3DIsAffine(t)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cATransform3DIsIdentity func(t CATransform3D) bool
var _cATransform3DIsIdentityErr error

// TryCATransform3DIsIdentity is like [CATransform3DIsIdentity] but returns an error
// instead of panicking if CATransform3DIsIdentity is unavailable at run time.
func TryCATransform3DIsIdentity(t CATransform3D) (bool, error) {
	if _cATransform3DIsIdentity == nil {
		return false, symbolCallError("CATransform3DIsIdentity", "10.5", _cATransform3DIsIdentityErr)
	}
	return _cATransform3DIsIdentity(t), nil
}

// CATransform3DIsIdentity returns a Boolean value that indicates whether the transform is the identity transform.
//
// It panics if CATransform3DIsIdentity is unavailable at run time;
// use [TryCATransform3DIsIdentity] to get an error instead.
//
// See: https://developer.apple.com/documentation/QuartzCore/CATransform3DIsIdentity(_:)
func CATransform3DIsIdentity(t CATransform3D) bool {
	result, callErr := TryCATransform3DIsIdentity(t)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cATransform3DMakeAffineTransform func(m corefoundation.CGAffineTransform) CATransform3D
var _cATransform3DMakeAffineTransformErr error

// TryCATransform3DMakeAffineTransform is like [CATransform3DMakeAffineTransform] but returns an error
// instead of panicking if CATransform3DMakeAffineTransform is unavailable at run time.
func TryCATransform3DMakeAffineTransform(m corefoundation.CGAffineTransform) (CATransform3D, error) {
	if _cATransform3DMakeAffineTransform == nil {
		return CATransform3D{}, symbolCallError("CATransform3DMakeAffineTransform", "10.5", _cATransform3DMakeAffineTransformErr)
	}
	return _cATransform3DMakeAffineTransform(m), nil
}

// CATransform3DMakeAffineTransform returns a transform with the same effect as affine transform `m`.
//
// It panics if CATransform3DMakeAffineTransform is unavailable at run time;
// use [TryCATransform3DMakeAffineTransform] to get an error instead.
//
// See: https://developer.apple.com/documentation/QuartzCore/CATransform3DMakeAffineTransform(_:)
func CATransform3DMakeAffineTransform(m corefoundation.CGAffineTransform) CATransform3D {
	result, callErr := TryCATransform3DMakeAffineTransform(m)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cATransform3DMakeRotation func(angle float64, x float64, y float64, z float64) CATransform3D
var _cATransform3DMakeRotationErr error

// TryCATransform3DMakeRotation is like [CATransform3DMakeRotation] but returns an error
// instead of panicking if CATransform3DMakeRotation is unavailable at run time.
func TryCATransform3DMakeRotation(angle float64, x float64, y float64, z float64) (CATransform3D, error) {
	if _cATransform3DMakeRotation == nil {
		return CATransform3D{}, symbolCallError("CATransform3DMakeRotation", "10.5", _cATransform3DMakeRotationErr)
	}
	return _cATransform3DMakeRotation(angle, x, y, z), nil
}

// CATransform3DMakeRotation returns a transform that rotates by `angle` radians about the vector `(x, y, z)`.
//
// It panics if CATransform3DMakeRotation is unavailable at run time;
// use [TryCATransform3DMakeRotation] to get an error instead.
//
// See: https://developer.apple.com/documentation/QuartzCore/CATransform3DMakeRotation(_:_:_:_:)
func CATransform3DMakeRotation(angle float64, x float64, y float64, z float64) CATransform3D {
	result, callErr := TryCATransform3DMakeRotation(angle, x, y, z)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cATransform3DMakeScale func(sx float64, sy float64, sz float64) CATransform3D
var _cATransform3DMakeScaleErr error

// TryCATransform3DMakeScale is like [CATransform3DMakeScale] but returns an error
// instead of panicking if CATransform3DMakeScale is unavailable at run time.
func TryCATransform3DMakeScale(sx float64, sy float64, sz float64) (CATransform3D, error) {
	if _cATransform3DMakeScale == nil {
		return CATransform3D{}, symbolCallError("CATransform3DMakeScale", "10.5", _cATransform3DMakeScaleErr)
	}
	return _cATransform3DMakeScale(sx, sy, sz), nil
}

// CATransform3DMakeScale returns a transform that scales by `(sx, sy, sz)`.
//
// It panics if CATransform3DMakeScale is unavailable at run time;
// use [TryCATransform3DMakeScale] to get an error instead.
//
// See: https://developer.apple.com/documentation/QuartzCore/CATransform3DMakeScale(_:_:_:)
func CATransform3DMakeScale(sx float64, sy float64, sz float64) CATransform3D {
	result, callErr := TryCATransform3DMakeScale(sx, sy, sz)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cATransform3DMakeTranslation func(tx float64, ty float64, tz float64) CATransform3D
var _cATransform3DMakeTranslationErr error

// TryCATransform3DMakeTranslation is like [CATransform3DMakeTranslation] but returns an error
// instead of panicking if CATransform3DMakeTranslation is unavailable at run time.
func TryCATransform3DMakeTranslation(tx float64, ty float64, tz float64) (CATransform3D, error) {
	if _cATransform3DMakeTranslation == nil {
		return CATransform3D{}, symbolCallError("CATransform3DMakeTranslation", "10.5", _cATransform3DMakeTranslationErr)
	}
	return _cATransform3DMakeTranslation(tx, ty, tz), nil
}

// CATransform3DMakeTranslation returns a transform that translates by `(tx, ty, tz)`.
//
// It panics if CATransform3DMakeTranslation is unavailable at run time;
// use [TryCATransform3DMakeTranslation] to get an error instead.
//
// See: https://developer.apple.com/documentation/QuartzCore/CATransform3DMakeTranslation(_:_:_:)
func CATransform3DMakeTranslation(tx float64, ty float64, tz float64) CATransform3D {
	result, callErr := TryCATransform3DMakeTranslation(tx, ty, tz)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cATransform3DRotate func(t CATransform3D, angle float64, x float64, y float64, z float64) CATransform3D
var _cATransform3DRotateErr error

// TryCATransform3DRotate is like [CATransform3DRotate] but returns an error
// instead of panicking if CATransform3DRotate is unavailable at run time.
func TryCATransform3DRotate(t CATransform3D, angle float64, x float64, y float64, z float64) (CATransform3D, error) {
	if _cATransform3DRotate == nil {
		return CATransform3D{}, symbolCallError("CATransform3DRotate", "10.5", _cATransform3DRotateErr)
	}
	return _cATransform3DRotate(t, angle, x, y, z), nil
}

// CATransform3DRotate rotates `t` by `angle` radians about the vector `(x, y, z)` and returns the result.
//
// It panics if CATransform3DRotate is unavailable at run time;
// use [TryCATransform3DRotate] to get an error instead.
//
// See: https://developer.apple.com/documentation/QuartzCore/CATransform3DRotate(_:_:_:_:_:)
func CATransform3DRotate(t CATransform3D, angle float64, x float64, y float64, z float64) CATransform3D {
	result, callErr := TryCATransform3DRotate(t, angle, x, y, z)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cATransform3DScale func(t CATransform3D, sx float64, sy float64, sz float64) CATransform3D
var _cATransform3DScaleErr error

// TryCATransform3DScale is like [CATransform3DScale] but returns an error
// instead of panicking if CATransform3DScale is unavailable at run time.
func TryCATransform3DScale(t CATransform3D, sx float64, sy float64, sz float64) (CATransform3D, error) {
	if _cATransform3DScale == nil {
		return CATransform3D{}, symbolCallError("CATransform3DScale", "10.5", _cATransform3DScaleErr)
	}
	return _cATransform3DScale(t, sx, sy, sz), nil
}

// CATransform3DScale scales `t` by `(sx, sy, sz)` and returns the result: `t = scale(sx, sy, sz) * t`.
//
// It panics if CATransform3DScale is unavailable at run time;
// use [TryCATransform3DScale] to get an error instead.
//
// See: https://developer.apple.com/documentation/QuartzCore/CATransform3DScale(_:_:_:_:)
func CATransform3DScale(t CATransform3D, sx float64, sy float64, sz float64) CATransform3D {
	result, callErr := TryCATransform3DScale(t, sx, sy, sz)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cATransform3DTranslate func(t CATransform3D, tx float64, ty float64, tz float64) CATransform3D
var _cATransform3DTranslateErr error

// TryCATransform3DTranslate is like [CATransform3DTranslate] but returns an error
// instead of panicking if CATransform3DTranslate is unavailable at run time.
func TryCATransform3DTranslate(t CATransform3D, tx float64, ty float64, tz float64) (CATransform3D, error) {
	if _cATransform3DTranslate == nil {
		return CATransform3D{}, symbolCallError("CATransform3DTranslate", "10.5", _cATransform3DTranslateErr)
	}
	return _cATransform3DTranslate(t, tx, ty, tz), nil
}

// CATransform3DTranslate translates `t` by `(tx, ty, tz)` and returns the result: `t` `= translate(tx, ty, tz) * t`.
//
// It panics if CATransform3DTranslate is unavailable at run time;
// use [TryCATransform3DTranslate] to get an error instead.
//
// See: https://developer.apple.com/documentation/QuartzCore/CATransform3DTranslate(_:_:_:_:)
func CATransform3DTranslate(t CATransform3D, tx float64, ty float64, tz float64) CATransform3D {
	result, callErr := TryCATransform3DTranslate(t, tx, ty, tz)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_cACurrentMediaTime, &_cACurrentMediaTimeErr, frameworkHandle, "CACurrentMediaTime", "10.5")
	registerFunc(&_cAFrameRateRangeIsEqualToRange, &_cAFrameRateRangeIsEqualToRangeErr, frameworkHandle, "CAFrameRateRangeIsEqualToRange", "12.0")
	registerFunc(&_cAFrameRateRangeMake, &_cAFrameRateRangeMakeErr, frameworkHandle, "CAFrameRateRangeMake", "12.0")
	registerFunc(&_cATransform3DConcat, &_cATransform3DConcatErr, frameworkHandle, "CATransform3DConcat", "10.5")
	registerFunc(&_cATransform3DEqualToTransform, &_cATransform3DEqualToTransformErr, frameworkHandle, "CATransform3DEqualToTransform", "10.5")
	registerFunc(&_cATransform3DGetAffineTransform, &_cATransform3DGetAffineTransformErr, frameworkHandle, "CATransform3DGetAffineTransform", "10.5")
	registerFunc(&_cATransform3DInvert, &_cATransform3DInvertErr, frameworkHandle, "CATransform3DInvert", "10.5")
	registerFunc(&_cATransform3DIsAffine, &_cATransform3DIsAffineErr, frameworkHandle, "CATransform3DIsAffine", "10.5")
	registerFunc(&_cATransform3DIsIdentity, &_cATransform3DIsIdentityErr, frameworkHandle, "CATransform3DIsIdentity", "10.5")
	registerFunc(&_cATransform3DMakeAffineTransform, &_cATransform3DMakeAffineTransformErr, frameworkHandle, "CATransform3DMakeAffineTransform", "10.5")
	registerFunc(&_cATransform3DMakeRotation, &_cATransform3DMakeRotationErr, frameworkHandle, "CATransform3DMakeRotation", "10.5")
	registerFunc(&_cATransform3DMakeScale, &_cATransform3DMakeScaleErr, frameworkHandle, "CATransform3DMakeScale", "10.5")
	registerFunc(&_cATransform3DMakeTranslation, &_cATransform3DMakeTranslationErr, frameworkHandle, "CATransform3DMakeTranslation", "10.5")
	registerFunc(&_cATransform3DRotate, &_cATransform3DRotateErr, frameworkHandle, "CATransform3DRotate", "10.5")
	registerFunc(&_cATransform3DScale, &_cATransform3DScaleErr, frameworkHandle, "CATransform3DScale", "10.5")
	registerFunc(&_cATransform3DTranslate, &_cATransform3DTranslateErr, frameworkHandle, "CATransform3DTranslate", "10.5")
}
