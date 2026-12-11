// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"fmt"
	"math"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/appleffi"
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
		return fmt.Sprintf("GLKit: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("GLKit: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("GLKit: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("GLKit: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in GLKit, whether or not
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
		return 0, fmt.Errorf("GLKit: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the GLKit C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the GLKit C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the GLKit symbol name into fptr, which must be a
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
			err = fmt.Errorf("GLKit: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _gLKMathProject func(object struct{ V [3]float32 }, model struct{ M [16]float32 }, projection struct{ M [16]float32 }, viewport *int32) struct{ V [3]float32 }
var _gLKMathProjectErr error

// TryGLKMathProject is like [GLKMathProject] but returns an error
// instead of panicking if GLKMathProject is unavailable at run time.
func TryGLKMathProject(object struct{ V [3]float32 }, model struct{ M [16]float32 }, projection struct{ M [16]float32 }, viewport *int32) (struct{ V [3]float32 }, error) {
	if _gLKMathProject == nil {
		return *new(struct{ V [3]float32 }), symbolCallError("GLKMathProject", "10.8", _gLKMathProjectErr)
	}
	return _gLKMathProject(object, model, projection, viewport), nil
}

// GLKMathProject projects a point in object space into the window coordinate system.
//
// It panics if GLKMathProject is unavailable at run time;
// use [TryGLKMathProject] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMathProject(_:_:_:_:)
func GLKMathProject(object struct{ V [3]float32 }, model struct{ M [16]float32 }, projection struct{ M [16]float32 }, viewport *int32) struct{ V [3]float32 } {
	result, callErr := TryGLKMathProject(object, model, projection, viewport)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMathUnproject func(window struct{ V [3]float32 }, model struct{ M [16]float32 }, projection struct{ M [16]float32 }, viewport *int32, success *bool) struct{ V [3]float32 }
var _gLKMathUnprojectErr error

// TryGLKMathUnproject is like [GLKMathUnproject] but returns an error
// instead of panicking if GLKMathUnproject is unavailable at run time.
func TryGLKMathUnproject(window struct{ V [3]float32 }, model struct{ M [16]float32 }, projection struct{ M [16]float32 }, viewport *int32, success *bool) (struct{ V [3]float32 }, error) {
	if _gLKMathUnproject == nil {
		return *new(struct{ V [3]float32 }), symbolCallError("GLKMathUnproject", "10.8", _gLKMathUnprojectErr)
	}
	return _gLKMathUnproject(window, model, projection, viewport, success), nil
}

// GLKMathUnproject projects a point in view space into object space.
//
// It panics if GLKMathUnproject is unavailable at run time;
// use [TryGLKMathUnproject] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMathUnproject(_:_:_:_:_:)
func GLKMathUnproject(window struct{ V [3]float32 }, model struct{ M [16]float32 }, projection struct{ M [16]float32 }, viewport *int32, success *bool) struct{ V [3]float32 } {
	result, callErr := TryGLKMathUnproject(window, model, projection, viewport, success)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrix3Invert func(matrix struct{ M [9]float32 }, isInvertible *bool) struct{ M [9]float32 }
var _gLKMatrix3InvertErr error

// TryGLKMatrix3Invert is like [GLKMatrix3Invert] but returns an error
// instead of panicking if GLKMatrix3Invert is unavailable at run time.
func TryGLKMatrix3Invert(matrix struct{ M [9]float32 }, isInvertible *bool) (struct{ M [9]float32 }, error) {
	if _gLKMatrix3Invert == nil {
		return *new(struct{ M [9]float32 }), symbolCallError("GLKMatrix3Invert", "10.8", _gLKMatrix3InvertErr)
	}
	return _gLKMatrix3Invert(matrix, isInvertible), nil
}

// GLKMatrix3Invert returns the inverse of a matrix.
//
// It panics if GLKMatrix3Invert is unavailable at run time;
// use [TryGLKMatrix3Invert] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrix3Invert(_:_:)
func GLKMatrix3Invert(matrix struct{ M [9]float32 }, isInvertible *bool) struct{ M [9]float32 } {
	result, callErr := TryGLKMatrix3Invert(matrix, isInvertible)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrix3InvertAndTranspose func(matrix struct{ M [9]float32 }, isInvertible *bool) struct{ M [9]float32 }
var _gLKMatrix3InvertAndTransposeErr error

// TryGLKMatrix3InvertAndTranspose is like [GLKMatrix3InvertAndTranspose] but returns an error
// instead of panicking if GLKMatrix3InvertAndTranspose is unavailable at run time.
func TryGLKMatrix3InvertAndTranspose(matrix struct{ M [9]float32 }, isInvertible *bool) (struct{ M [9]float32 }, error) {
	if _gLKMatrix3InvertAndTranspose == nil {
		return *new(struct{ M [9]float32 }), symbolCallError("GLKMatrix3InvertAndTranspose", "10.8", _gLKMatrix3InvertAndTransposeErr)
	}
	return _gLKMatrix3InvertAndTranspose(matrix, isInvertible), nil
}

// GLKMatrix3InvertAndTranspose returns the inverse transpose of a matrix.
//
// It panics if GLKMatrix3InvertAndTranspose is unavailable at run time;
// use [TryGLKMatrix3InvertAndTranspose] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrix3InvertAndTranspose(_:_:)
func GLKMatrix3InvertAndTranspose(matrix struct{ M [9]float32 }, isInvertible *bool) struct{ M [9]float32 } {
	result, callErr := TryGLKMatrix3InvertAndTranspose(matrix, isInvertible)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrix4Invert func(matrix struct{ M [16]float32 }, isInvertible *bool) struct{ M [16]float32 }
var _gLKMatrix4InvertErr error

// TryGLKMatrix4Invert is like [GLKMatrix4Invert] but returns an error
// instead of panicking if GLKMatrix4Invert is unavailable at run time.
func TryGLKMatrix4Invert(matrix struct{ M [16]float32 }, isInvertible *bool) (struct{ M [16]float32 }, error) {
	if _gLKMatrix4Invert == nil {
		return *new(struct{ M [16]float32 }), symbolCallError("GLKMatrix4Invert", "10.8", _gLKMatrix4InvertErr)
	}
	return _gLKMatrix4Invert(matrix, isInvertible), nil
}

// GLKMatrix4Invert returns the inverse of a matrix.
//
// It panics if GLKMatrix4Invert is unavailable at run time;
// use [TryGLKMatrix4Invert] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrix4Invert(_:_:)
func GLKMatrix4Invert(matrix struct{ M [16]float32 }, isInvertible *bool) struct{ M [16]float32 } {
	result, callErr := TryGLKMatrix4Invert(matrix, isInvertible)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrix4InvertAndTranspose func(matrix struct{ M [16]float32 }, isInvertible *bool) struct{ M [16]float32 }
var _gLKMatrix4InvertAndTransposeErr error

// TryGLKMatrix4InvertAndTranspose is like [GLKMatrix4InvertAndTranspose] but returns an error
// instead of panicking if GLKMatrix4InvertAndTranspose is unavailable at run time.
func TryGLKMatrix4InvertAndTranspose(matrix struct{ M [16]float32 }, isInvertible *bool) (struct{ M [16]float32 }, error) {
	if _gLKMatrix4InvertAndTranspose == nil {
		return *new(struct{ M [16]float32 }), symbolCallError("GLKMatrix4InvertAndTranspose", "10.8", _gLKMatrix4InvertAndTransposeErr)
	}
	return _gLKMatrix4InvertAndTranspose(matrix, isInvertible), nil
}

// GLKMatrix4InvertAndTranspose returns the inverse transpose of a matrix.
//
// It panics if GLKMatrix4InvertAndTranspose is unavailable at run time;
// use [TryGLKMatrix4InvertAndTranspose] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrix4InvertAndTranspose(_:_:)
func GLKMatrix4InvertAndTranspose(matrix struct{ M [16]float32 }, isInvertible *bool) struct{ M [16]float32 } {
	result, callErr := TryGLKMatrix4InvertAndTranspose(matrix, isInvertible)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackCreateSymbol uintptr
var _gLKMatrixStackCreateErr error

// TryGLKMatrixStackCreate is like [GLKMatrixStackCreate] but returns an error
// instead of panicking if GLKMatrixStackCreate is unavailable at run time.
func TryGLKMatrixStackCreate(alloc corefoundation.CFAllocatorRef) (GLKMatrixStackRef, error) {
	if _gLKMatrixStackCreateSymbol == 0 {
		return *new(GLKMatrixStackRef), symbolCallError("GLKMatrixStackCreate", "10.8", _gLKMatrixStackCreateErr)
	}
	_r1 := appleffi.Call1(_gLKMatrixStackCreateSymbol, uintptr(alloc))
	return GLKMatrixStackRef(_r1), nil
}

// GLKMatrixStackCreate allocates and returns a new matrix stack.
//
// It panics if GLKMatrixStackCreate is unavailable at run time;
// use [TryGLKMatrixStackCreate] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackCreate(_:)
func GLKMatrixStackCreate(alloc corefoundation.CFAllocatorRef) GLKMatrixStackRef {
	result, callErr := TryGLKMatrixStackCreate(alloc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackGetMatrix3 func(stack GLKMatrixStackRef) struct{ M [9]float32 }
var _gLKMatrixStackGetMatrix3Err error

// TryGLKMatrixStackGetMatrix3 is like [GLKMatrixStackGetMatrix3] but returns an error
// instead of panicking if GLKMatrixStackGetMatrix3 is unavailable at run time.
func TryGLKMatrixStackGetMatrix3(stack GLKMatrixStackRef) (struct{ M [9]float32 }, error) {
	if _gLKMatrixStackGetMatrix3 == nil {
		return *new(struct{ M [9]float32 }), symbolCallError("GLKMatrixStackGetMatrix3", "10.8", _gLKMatrixStackGetMatrix3Err)
	}
	return _gLKMatrixStackGetMatrix3(stack), nil
}

// GLKMatrixStackGetMatrix3 returns the top-left `3x3` corner of the top matrix.
//
// It panics if GLKMatrixStackGetMatrix3 is unavailable at run time;
// use [TryGLKMatrixStackGetMatrix3] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackGetMatrix3(_:)
func GLKMatrixStackGetMatrix3(stack GLKMatrixStackRef) struct{ M [9]float32 } {
	result, callErr := TryGLKMatrixStackGetMatrix3(stack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackGetMatrix3Inverse func(stack GLKMatrixStackRef) struct{ M [9]float32 }
var _gLKMatrixStackGetMatrix3InverseErr error

// TryGLKMatrixStackGetMatrix3Inverse is like [GLKMatrixStackGetMatrix3Inverse] but returns an error
// instead of panicking if GLKMatrixStackGetMatrix3Inverse is unavailable at run time.
func TryGLKMatrixStackGetMatrix3Inverse(stack GLKMatrixStackRef) (struct{ M [9]float32 }, error) {
	if _gLKMatrixStackGetMatrix3Inverse == nil {
		return *new(struct{ M [9]float32 }), symbolCallError("GLKMatrixStackGetMatrix3Inverse", "10.8", _gLKMatrixStackGetMatrix3InverseErr)
	}
	return _gLKMatrixStackGetMatrix3Inverse(stack), nil
}

// GLKMatrixStackGetMatrix3Inverse fetches the top-left `3x3` corner of the top matrix and returns its inverse.
//
// It panics if GLKMatrixStackGetMatrix3Inverse is unavailable at run time;
// use [TryGLKMatrixStackGetMatrix3Inverse] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackGetMatrix3Inverse(_:)
func GLKMatrixStackGetMatrix3Inverse(stack GLKMatrixStackRef) struct{ M [9]float32 } {
	result, callErr := TryGLKMatrixStackGetMatrix3Inverse(stack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackGetMatrix3InverseTranspose func(stack GLKMatrixStackRef) struct{ M [9]float32 }
var _gLKMatrixStackGetMatrix3InverseTransposeErr error

// TryGLKMatrixStackGetMatrix3InverseTranspose is like [GLKMatrixStackGetMatrix3InverseTranspose] but returns an error
// instead of panicking if GLKMatrixStackGetMatrix3InverseTranspose is unavailable at run time.
func TryGLKMatrixStackGetMatrix3InverseTranspose(stack GLKMatrixStackRef) (struct{ M [9]float32 }, error) {
	if _gLKMatrixStackGetMatrix3InverseTranspose == nil {
		return *new(struct{ M [9]float32 }), symbolCallError("GLKMatrixStackGetMatrix3InverseTranspose", "10.8", _gLKMatrixStackGetMatrix3InverseTransposeErr)
	}
	return _gLKMatrixStackGetMatrix3InverseTranspose(stack), nil
}

// GLKMatrixStackGetMatrix3InverseTranspose fetches the top-left `3x3` corner of the top matrix and returns its inverse transpose.
//
// It panics if GLKMatrixStackGetMatrix3InverseTranspose is unavailable at run time;
// use [TryGLKMatrixStackGetMatrix3InverseTranspose] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackGetMatrix3InverseTranspose(_:)
func GLKMatrixStackGetMatrix3InverseTranspose(stack GLKMatrixStackRef) struct{ M [9]float32 } {
	result, callErr := TryGLKMatrixStackGetMatrix3InverseTranspose(stack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackGetMatrix4 func(stack GLKMatrixStackRef) struct{ M [16]float32 }
var _gLKMatrixStackGetMatrix4Err error

// TryGLKMatrixStackGetMatrix4 is like [GLKMatrixStackGetMatrix4] but returns an error
// instead of panicking if GLKMatrixStackGetMatrix4 is unavailable at run time.
func TryGLKMatrixStackGetMatrix4(stack GLKMatrixStackRef) (struct{ M [16]float32 }, error) {
	if _gLKMatrixStackGetMatrix4 == nil {
		return *new(struct{ M [16]float32 }), symbolCallError("GLKMatrixStackGetMatrix4", "10.8", _gLKMatrixStackGetMatrix4Err)
	}
	return _gLKMatrixStackGetMatrix4(stack), nil
}

// GLKMatrixStackGetMatrix4 returns a copy of the top matrix on the stack.
//
// It panics if GLKMatrixStackGetMatrix4 is unavailable at run time;
// use [TryGLKMatrixStackGetMatrix4] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackGetMatrix4(_:)
func GLKMatrixStackGetMatrix4(stack GLKMatrixStackRef) struct{ M [16]float32 } {
	result, callErr := TryGLKMatrixStackGetMatrix4(stack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackGetMatrix4Inverse func(stack GLKMatrixStackRef) struct{ M [16]float32 }
var _gLKMatrixStackGetMatrix4InverseErr error

// TryGLKMatrixStackGetMatrix4Inverse is like [GLKMatrixStackGetMatrix4Inverse] but returns an error
// instead of panicking if GLKMatrixStackGetMatrix4Inverse is unavailable at run time.
func TryGLKMatrixStackGetMatrix4Inverse(stack GLKMatrixStackRef) (struct{ M [16]float32 }, error) {
	if _gLKMatrixStackGetMatrix4Inverse == nil {
		return *new(struct{ M [16]float32 }), symbolCallError("GLKMatrixStackGetMatrix4Inverse", "10.8", _gLKMatrixStackGetMatrix4InverseErr)
	}
	return _gLKMatrixStackGetMatrix4Inverse(stack), nil
}

// GLKMatrixStackGetMatrix4Inverse returns the inverse of the top matrix.
//
// It panics if GLKMatrixStackGetMatrix4Inverse is unavailable at run time;
// use [TryGLKMatrixStackGetMatrix4Inverse] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackGetMatrix4Inverse(_:)
func GLKMatrixStackGetMatrix4Inverse(stack GLKMatrixStackRef) struct{ M [16]float32 } {
	result, callErr := TryGLKMatrixStackGetMatrix4Inverse(stack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackGetMatrix4InverseTranspose func(stack GLKMatrixStackRef) struct{ M [16]float32 }
var _gLKMatrixStackGetMatrix4InverseTransposeErr error

// TryGLKMatrixStackGetMatrix4InverseTranspose is like [GLKMatrixStackGetMatrix4InverseTranspose] but returns an error
// instead of panicking if GLKMatrixStackGetMatrix4InverseTranspose is unavailable at run time.
func TryGLKMatrixStackGetMatrix4InverseTranspose(stack GLKMatrixStackRef) (struct{ M [16]float32 }, error) {
	if _gLKMatrixStackGetMatrix4InverseTranspose == nil {
		return *new(struct{ M [16]float32 }), symbolCallError("GLKMatrixStackGetMatrix4InverseTranspose", "10.8", _gLKMatrixStackGetMatrix4InverseTransposeErr)
	}
	return _gLKMatrixStackGetMatrix4InverseTranspose(stack), nil
}

// GLKMatrixStackGetMatrix4InverseTranspose returns the inverse transpose of the top matrix.
//
// It panics if GLKMatrixStackGetMatrix4InverseTranspose is unavailable at run time;
// use [TryGLKMatrixStackGetMatrix4InverseTranspose] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackGetMatrix4InverseTranspose(_:)
func GLKMatrixStackGetMatrix4InverseTranspose(stack GLKMatrixStackRef) struct{ M [16]float32 } {
	result, callErr := TryGLKMatrixStackGetMatrix4InverseTranspose(stack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackGetTypeIDSymbol uintptr
var _gLKMatrixStackGetTypeIDErr error

// TryGLKMatrixStackGetTypeID is like [GLKMatrixStackGetTypeID] but returns an error
// instead of panicking if GLKMatrixStackGetTypeID is unavailable at run time.
func TryGLKMatrixStackGetTypeID() (uint, error) {
	if _gLKMatrixStackGetTypeIDSymbol == 0 {
		return 0, symbolCallError("GLKMatrixStackGetTypeID", "10.8", _gLKMatrixStackGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_gLKMatrixStackGetTypeIDSymbol)
	return uint(_r1), nil
}

// GLKMatrixStackGetTypeID returns the Core Foundation type for a matrix stack.
//
// It panics if GLKMatrixStackGetTypeID is unavailable at run time;
// use [TryGLKMatrixStackGetTypeID] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackGetTypeID()
func GLKMatrixStackGetTypeID() uint {
	result, callErr := TryGLKMatrixStackGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackLoadMatrix4 func(stack GLKMatrixStackRef, matrix struct{ M [16]float32 })
var _gLKMatrixStackLoadMatrix4Err error

// TryGLKMatrixStackLoadMatrix4 is like [GLKMatrixStackLoadMatrix4] but returns an error
// instead of panicking if GLKMatrixStackLoadMatrix4 is unavailable at run time.
func TryGLKMatrixStackLoadMatrix4(stack GLKMatrixStackRef, matrix struct{ M [16]float32 }) error {
	if _gLKMatrixStackLoadMatrix4 == nil {
		return symbolCallError("GLKMatrixStackLoadMatrix4", "10.8", _gLKMatrixStackLoadMatrix4Err)
	}
	_gLKMatrixStackLoadMatrix4(stack, matrix)
	return nil
}

// GLKMatrixStackLoadMatrix4 replaces the contents of the top matrix with a new matrix.
//
// It panics if GLKMatrixStackLoadMatrix4 is unavailable at run time;
// use [TryGLKMatrixStackLoadMatrix4] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackLoadMatrix4(_:_:)
func GLKMatrixStackLoadMatrix4(stack GLKMatrixStackRef, matrix struct{ M [16]float32 }) {
	if callErr := TryGLKMatrixStackLoadMatrix4(stack, matrix); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackMultiplyMatrix4 func(stack GLKMatrixStackRef, matrix struct{ M [16]float32 })
var _gLKMatrixStackMultiplyMatrix4Err error

// TryGLKMatrixStackMultiplyMatrix4 is like [GLKMatrixStackMultiplyMatrix4] but returns an error
// instead of panicking if GLKMatrixStackMultiplyMatrix4 is unavailable at run time.
func TryGLKMatrixStackMultiplyMatrix4(stack GLKMatrixStackRef, matrix struct{ M [16]float32 }) error {
	if _gLKMatrixStackMultiplyMatrix4 == nil {
		return symbolCallError("GLKMatrixStackMultiplyMatrix4", "10.8", _gLKMatrixStackMultiplyMatrix4Err)
	}
	_gLKMatrixStackMultiplyMatrix4(stack, matrix)
	return nil
}

// GLKMatrixStackMultiplyMatrix4 replaces the contents of the top matrix with a matrix calculated by multiplying the contents of the top matrix by another matrix.
//
// It panics if GLKMatrixStackMultiplyMatrix4 is unavailable at run time;
// use [TryGLKMatrixStackMultiplyMatrix4] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackMultiplyMatrix4(_:_:)
func GLKMatrixStackMultiplyMatrix4(stack GLKMatrixStackRef, matrix struct{ M [16]float32 }) {
	if callErr := TryGLKMatrixStackMultiplyMatrix4(stack, matrix); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackMultiplyMatrixStackSymbol uintptr
var _gLKMatrixStackMultiplyMatrixStackErr error

// TryGLKMatrixStackMultiplyMatrixStack is like [GLKMatrixStackMultiplyMatrixStack] but returns an error
// instead of panicking if GLKMatrixStackMultiplyMatrixStack is unavailable at run time.
func TryGLKMatrixStackMultiplyMatrixStack(stackLeft GLKMatrixStackRef, stackRight GLKMatrixStackRef) error {
	if _gLKMatrixStackMultiplyMatrixStackSymbol == 0 {
		return symbolCallError("GLKMatrixStackMultiplyMatrixStack", "10.8", _gLKMatrixStackMultiplyMatrixStackErr)
	}
	appleffi.Call2(_gLKMatrixStackMultiplyMatrixStackSymbol, uintptr(stackLeft), uintptr(stackRight))
	return nil
}

// GLKMatrixStackMultiplyMatrixStack replaces the contents of the top matrix with a matrix calculated by multiplying the contents of the top matrix by the top matrix of another matrix stack.
//
// It panics if GLKMatrixStackMultiplyMatrixStack is unavailable at run time;
// use [TryGLKMatrixStackMultiplyMatrixStack] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackMultiplyMatrixStack(_:_:)
func GLKMatrixStackMultiplyMatrixStack(stackLeft GLKMatrixStackRef, stackRight GLKMatrixStackRef) {
	if callErr := TryGLKMatrixStackMultiplyMatrixStack(stackLeft, stackRight); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackPopSymbol uintptr
var _gLKMatrixStackPopErr error

// TryGLKMatrixStackPop is like [GLKMatrixStackPop] but returns an error
// instead of panicking if GLKMatrixStackPop is unavailable at run time.
func TryGLKMatrixStackPop(stack GLKMatrixStackRef) error {
	if _gLKMatrixStackPopSymbol == 0 {
		return symbolCallError("GLKMatrixStackPop", "10.8", _gLKMatrixStackPopErr)
	}
	appleffi.Call1(_gLKMatrixStackPopSymbol, uintptr(stack))
	return nil
}

// GLKMatrixStackPop removes the topmost entry from the stack.
//
// It panics if GLKMatrixStackPop is unavailable at run time;
// use [TryGLKMatrixStackPop] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackPop(_:)
func GLKMatrixStackPop(stack GLKMatrixStackRef) {
	if callErr := TryGLKMatrixStackPop(stack); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackPushSymbol uintptr
var _gLKMatrixStackPushErr error

// TryGLKMatrixStackPush is like [GLKMatrixStackPush] but returns an error
// instead of panicking if GLKMatrixStackPush is unavailable at run time.
func TryGLKMatrixStackPush(stack GLKMatrixStackRef) error {
	if _gLKMatrixStackPushSymbol == 0 {
		return symbolCallError("GLKMatrixStackPush", "10.8", _gLKMatrixStackPushErr)
	}
	appleffi.Call1(_gLKMatrixStackPushSymbol, uintptr(stack))
	return nil
}

// GLKMatrixStackPush push a copy of the topmost matrix onto the top of the stack.
//
// It panics if GLKMatrixStackPush is unavailable at run time;
// use [TryGLKMatrixStackPush] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackPush(_:)
func GLKMatrixStackPush(stack GLKMatrixStackRef) {
	if callErr := TryGLKMatrixStackPush(stack); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackRotateSymbol uintptr
var _gLKMatrixStackRotateErr error

// TryGLKMatrixStackRotate is like [GLKMatrixStackRotate] but returns an error
// instead of panicking if GLKMatrixStackRotate is unavailable at run time.
func TryGLKMatrixStackRotate(stack GLKMatrixStackRef, radians float32, x float32, y float32, z float32) error {
	if _gLKMatrixStackRotateSymbol == 0 {
		return symbolCallError("GLKMatrixStackRotate", "10.8", _gLKMatrixStackRotateErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(stack)
	_args[1] = uintptr(math.Float32bits(radians))
	_args[2] = uintptr(math.Float32bits(x))
	_args[3] = uintptr(math.Float32bits(y))
	_args[4] = uintptr(math.Float32bits(z))
	appleffi.Call(_gLKMatrixStackRotateSymbol, 5, &_args, 0x1e)
	return nil
}

// GLKMatrixStackRotate replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a rotation around an arbitrary axis.
//
// It panics if GLKMatrixStackRotate is unavailable at run time;
// use [TryGLKMatrixStackRotate] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackRotate(_:_:_:_:_:)
func GLKMatrixStackRotate(stack GLKMatrixStackRef, radians float32, x float32, y float32, z float32) {
	if callErr := TryGLKMatrixStackRotate(stack, radians, x, y, z); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackRotateXSymbol uintptr
var _gLKMatrixStackRotateXErr error

// TryGLKMatrixStackRotateX is like [GLKMatrixStackRotateX] but returns an error
// instead of panicking if GLKMatrixStackRotateX is unavailable at run time.
func TryGLKMatrixStackRotateX(stack GLKMatrixStackRef, radians float32) error {
	if _gLKMatrixStackRotateXSymbol == 0 {
		return symbolCallError("GLKMatrixStackRotateX", "10.8", _gLKMatrixStackRotateXErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(stack)
	_args[1] = uintptr(math.Float32bits(radians))
	appleffi.Call(_gLKMatrixStackRotateXSymbol, 2, &_args, 0x2)
	return nil
}

// GLKMatrixStackRotateX replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a rotation around the positive-x axis.
//
// It panics if GLKMatrixStackRotateX is unavailable at run time;
// use [TryGLKMatrixStackRotateX] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackRotateX(_:_:)
func GLKMatrixStackRotateX(stack GLKMatrixStackRef, radians float32) {
	if callErr := TryGLKMatrixStackRotateX(stack, radians); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackRotateYSymbol uintptr
var _gLKMatrixStackRotateYErr error

// TryGLKMatrixStackRotateY is like [GLKMatrixStackRotateY] but returns an error
// instead of panicking if GLKMatrixStackRotateY is unavailable at run time.
func TryGLKMatrixStackRotateY(stack GLKMatrixStackRef, radians float32) error {
	if _gLKMatrixStackRotateYSymbol == 0 {
		return symbolCallError("GLKMatrixStackRotateY", "10.8", _gLKMatrixStackRotateYErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(stack)
	_args[1] = uintptr(math.Float32bits(radians))
	appleffi.Call(_gLKMatrixStackRotateYSymbol, 2, &_args, 0x2)
	return nil
}

// GLKMatrixStackRotateY replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a rotation around the positive-y axis.
//
// It panics if GLKMatrixStackRotateY is unavailable at run time;
// use [TryGLKMatrixStackRotateY] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackRotateY(_:_:)
func GLKMatrixStackRotateY(stack GLKMatrixStackRef, radians float32) {
	if callErr := TryGLKMatrixStackRotateY(stack, radians); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackRotateZSymbol uintptr
var _gLKMatrixStackRotateZErr error

// TryGLKMatrixStackRotateZ is like [GLKMatrixStackRotateZ] but returns an error
// instead of panicking if GLKMatrixStackRotateZ is unavailable at run time.
func TryGLKMatrixStackRotateZ(stack GLKMatrixStackRef, radians float32) error {
	if _gLKMatrixStackRotateZSymbol == 0 {
		return symbolCallError("GLKMatrixStackRotateZ", "10.8", _gLKMatrixStackRotateZErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(stack)
	_args[1] = uintptr(math.Float32bits(radians))
	appleffi.Call(_gLKMatrixStackRotateZSymbol, 2, &_args, 0x2)
	return nil
}

// GLKMatrixStackRotateZ replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a rotation around the positive-z axis.
//
// It panics if GLKMatrixStackRotateZ is unavailable at run time;
// use [TryGLKMatrixStackRotateZ] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackRotateZ(_:_:)
func GLKMatrixStackRotateZ(stack GLKMatrixStackRef, radians float32) {
	if callErr := TryGLKMatrixStackRotateZ(stack, radians); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackScaleSymbol uintptr
var _gLKMatrixStackScaleErr error

// TryGLKMatrixStackScale is like [GLKMatrixStackScale] but returns an error
// instead of panicking if GLKMatrixStackScale is unavailable at run time.
func TryGLKMatrixStackScale(stack GLKMatrixStackRef, sx float32, sy float32, sz float32) error {
	if _gLKMatrixStackScaleSymbol == 0 {
		return symbolCallError("GLKMatrixStackScale", "10.8", _gLKMatrixStackScaleErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(stack)
	_args[1] = uintptr(math.Float32bits(sx))
	_args[2] = uintptr(math.Float32bits(sy))
	_args[3] = uintptr(math.Float32bits(sz))
	appleffi.Call(_gLKMatrixStackScaleSymbol, 4, &_args, 0xe)
	return nil
}

// GLKMatrixStackScale replaces the contents of the top matrix with a matrix calculated by scaling the contents of the top matrix.
//
// It panics if GLKMatrixStackScale is unavailable at run time;
// use [TryGLKMatrixStackScale] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackScale(_:_:_:_:)
func GLKMatrixStackScale(stack GLKMatrixStackRef, sx float32, sy float32, sz float32) {
	if callErr := TryGLKMatrixStackScale(stack, sx, sy, sz); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackSizeSymbol uintptr
var _gLKMatrixStackSizeErr error

// TryGLKMatrixStackSize is like [GLKMatrixStackSize] but returns an error
// instead of panicking if GLKMatrixStackSize is unavailable at run time.
func TryGLKMatrixStackSize(stack GLKMatrixStackRef) (int32, error) {
	if _gLKMatrixStackSizeSymbol == 0 {
		return 0, symbolCallError("GLKMatrixStackSize", "10.8", _gLKMatrixStackSizeErr)
	}
	_r1 := appleffi.Call1(_gLKMatrixStackSizeSymbol, uintptr(stack))
	return int32(_r1), nil
}

// GLKMatrixStackSize returns the number of matrices present on the matrix stack.
//
// It panics if GLKMatrixStackSize is unavailable at run time;
// use [TryGLKMatrixStackSize] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackSize(_:)
func GLKMatrixStackSize(stack GLKMatrixStackRef) int32 {
	result, callErr := TryGLKMatrixStackSize(stack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackTranslateSymbol uintptr
var _gLKMatrixStackTranslateErr error

// TryGLKMatrixStackTranslate is like [GLKMatrixStackTranslate] but returns an error
// instead of panicking if GLKMatrixStackTranslate is unavailable at run time.
func TryGLKMatrixStackTranslate(stack GLKMatrixStackRef, tx float32, ty float32, tz float32) error {
	if _gLKMatrixStackTranslateSymbol == 0 {
		return symbolCallError("GLKMatrixStackTranslate", "10.8", _gLKMatrixStackTranslateErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(stack)
	_args[1] = uintptr(math.Float32bits(tx))
	_args[2] = uintptr(math.Float32bits(ty))
	_args[3] = uintptr(math.Float32bits(tz))
	appleffi.Call(_gLKMatrixStackTranslateSymbol, 4, &_args, 0xe)
	return nil
}

// GLKMatrixStackTranslate replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a translation operation.
//
// It panics if GLKMatrixStackTranslate is unavailable at run time;
// use [TryGLKMatrixStackTranslate] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackTranslate(_:_:_:_:)
func GLKMatrixStackTranslate(stack GLKMatrixStackRef, tx float32, ty float32, tz float32) {
	if callErr := TryGLKMatrixStackTranslate(stack, tx, ty, tz); callErr != nil {
		panic(callErr)
	}
}

var _gLKQuaternionMakeWithMatrix3 func(matrix struct{ M [9]float32 }) struct{ Q [4]float32 }
var _gLKQuaternionMakeWithMatrix3Err error

// TryGLKQuaternionMakeWithMatrix3 is like [GLKQuaternionMakeWithMatrix3] but returns an error
// instead of panicking if GLKQuaternionMakeWithMatrix3 is unavailable at run time.
func TryGLKQuaternionMakeWithMatrix3(matrix struct{ M [9]float32 }) (struct{ Q [4]float32 }, error) {
	if _gLKQuaternionMakeWithMatrix3 == nil {
		return *new(struct{ Q [4]float32 }), symbolCallError("GLKQuaternionMakeWithMatrix3", "10.8", _gLKQuaternionMakeWithMatrix3Err)
	}
	return _gLKQuaternionMakeWithMatrix3(matrix), nil
}

// GLKQuaternionMakeWithMatrix3 creates a quaternion from a rotation matrix.
//
// It panics if GLKQuaternionMakeWithMatrix3 is unavailable at run time;
// use [TryGLKQuaternionMakeWithMatrix3] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKQuaternionMakeWithMatrix3(_:)
func GLKQuaternionMakeWithMatrix3(matrix struct{ M [9]float32 }) struct{ Q [4]float32 } {
	result, callErr := TryGLKQuaternionMakeWithMatrix3(matrix)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKQuaternionMakeWithMatrix4 func(matrix struct{ M [16]float32 }) struct{ Q [4]float32 }
var _gLKQuaternionMakeWithMatrix4Err error

// TryGLKQuaternionMakeWithMatrix4 is like [GLKQuaternionMakeWithMatrix4] but returns an error
// instead of panicking if GLKQuaternionMakeWithMatrix4 is unavailable at run time.
func TryGLKQuaternionMakeWithMatrix4(matrix struct{ M [16]float32 }) (struct{ Q [4]float32 }, error) {
	if _gLKQuaternionMakeWithMatrix4 == nil {
		return *new(struct{ Q [4]float32 }), symbolCallError("GLKQuaternionMakeWithMatrix4", "10.8", _gLKQuaternionMakeWithMatrix4Err)
	}
	return _gLKQuaternionMakeWithMatrix4(matrix), nil
}

// GLKQuaternionMakeWithMatrix4 creates a quaternion from a rotation matrix.
//
// It panics if GLKQuaternionMakeWithMatrix4 is unavailable at run time;
// use [TryGLKQuaternionMakeWithMatrix4] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKQuaternionMakeWithMatrix4(_:)
func GLKQuaternionMakeWithMatrix4(matrix struct{ M [16]float32 }) struct{ Q [4]float32 } {
	result, callErr := TryGLKQuaternionMakeWithMatrix4(matrix)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKVertexAttributeParametersFromModelIO func(vertexFormat uint) GLKVertexAttributeParameters
var _gLKVertexAttributeParametersFromModelIOErr error

// TryGLKVertexAttributeParametersFromModelIO is like [GLKVertexAttributeParametersFromModelIO] but returns an error
// instead of panicking if GLKVertexAttributeParametersFromModelIO is unavailable at run time.
func TryGLKVertexAttributeParametersFromModelIO(vertexFormat uint) (GLKVertexAttributeParameters, error) {
	if _gLKVertexAttributeParametersFromModelIO == nil {
		return *new(GLKVertexAttributeParameters), symbolCallError("GLKVertexAttributeParametersFromModelIO", "10.8", _gLKVertexAttributeParametersFromModelIOErr)
	}
	return _gLKVertexAttributeParametersFromModelIO(vertexFormat), nil
}

// GLKVertexAttributeParametersFromModelIO.
//
// It panics if GLKVertexAttributeParametersFromModelIO is unavailable at run time;
// use [TryGLKVertexAttributeParametersFromModelIO] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKVertexAttributeParametersFromModelIO(_:)
func GLKVertexAttributeParametersFromModelIO(vertexFormat uint) GLKVertexAttributeParameters {
	result, callErr := TryGLKVertexAttributeParametersFromModelIO(vertexFormat)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromGLKMatrix3 func(matrix struct{ M [9]float32 }) *foundation.NSString
var _nSStringFromGLKMatrix3Err error

// TryNSStringFromGLKMatrix3 is like [NSStringFromGLKMatrix3] but returns an error
// instead of panicking if NSStringFromGLKMatrix3 is unavailable at run time.
func TryNSStringFromGLKMatrix3(matrix struct{ M [9]float32 }) (*foundation.NSString, error) {
	if _nSStringFromGLKMatrix3 == nil {
		return nil, symbolCallError("NSStringFromGLKMatrix3", "10.8", _nSStringFromGLKMatrix3Err)
	}
	return _nSStringFromGLKMatrix3(matrix), nil
}

// NSStringFromGLKMatrix3 returns a string that represents the contents of a matrix.
//
// It panics if NSStringFromGLKMatrix3 is unavailable at run time;
// use [TryNSStringFromGLKMatrix3] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/NSStringFromGLKMatrix3(_:)
func NSStringFromGLKMatrix3(matrix struct{ M [9]float32 }) *foundation.NSString {
	result, callErr := TryNSStringFromGLKMatrix3(matrix)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromGLKMatrix4 func(matrix struct{ M [16]float32 }) *foundation.NSString
var _nSStringFromGLKMatrix4Err error

// TryNSStringFromGLKMatrix4 is like [NSStringFromGLKMatrix4] but returns an error
// instead of panicking if NSStringFromGLKMatrix4 is unavailable at run time.
func TryNSStringFromGLKMatrix4(matrix struct{ M [16]float32 }) (*foundation.NSString, error) {
	if _nSStringFromGLKMatrix4 == nil {
		return nil, symbolCallError("NSStringFromGLKMatrix4", "10.8", _nSStringFromGLKMatrix4Err)
	}
	return _nSStringFromGLKMatrix4(matrix), nil
}

// NSStringFromGLKMatrix4 returns a string that represents the contents of a matrix.
//
// It panics if NSStringFromGLKMatrix4 is unavailable at run time;
// use [TryNSStringFromGLKMatrix4] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/NSStringFromGLKMatrix4(_:)
func NSStringFromGLKMatrix4(matrix struct{ M [16]float32 }) *foundation.NSString {
	result, callErr := TryNSStringFromGLKMatrix4(matrix)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_gLKMathProject, &_gLKMathProjectErr, frameworkHandle, "GLKMathProject", "10.8")
	registerFunc(&_gLKMathUnproject, &_gLKMathUnprojectErr, frameworkHandle, "GLKMathUnproject", "10.8")
	registerFunc(&_gLKMatrix3Invert, &_gLKMatrix3InvertErr, frameworkHandle, "GLKMatrix3Invert", "10.8")
	registerFunc(&_gLKMatrix3InvertAndTranspose, &_gLKMatrix3InvertAndTransposeErr, frameworkHandle, "GLKMatrix3InvertAndTranspose", "10.8")
	registerFunc(&_gLKMatrix4Invert, &_gLKMatrix4InvertErr, frameworkHandle, "GLKMatrix4Invert", "10.8")
	registerFunc(&_gLKMatrix4InvertAndTranspose, &_gLKMatrix4InvertAndTransposeErr, frameworkHandle, "GLKMatrix4InvertAndTranspose", "10.8")
	registerSymbol(&_gLKMatrixStackCreateSymbol, &_gLKMatrixStackCreateErr, frameworkHandle, "GLKMatrixStackCreate", "10.8")
	registerFunc(&_gLKMatrixStackGetMatrix3, &_gLKMatrixStackGetMatrix3Err, frameworkHandle, "GLKMatrixStackGetMatrix3", "10.8")
	registerFunc(&_gLKMatrixStackGetMatrix3Inverse, &_gLKMatrixStackGetMatrix3InverseErr, frameworkHandle, "GLKMatrixStackGetMatrix3Inverse", "10.8")
	registerFunc(&_gLKMatrixStackGetMatrix3InverseTranspose, &_gLKMatrixStackGetMatrix3InverseTransposeErr, frameworkHandle, "GLKMatrixStackGetMatrix3InverseTranspose", "10.8")
	registerFunc(&_gLKMatrixStackGetMatrix4, &_gLKMatrixStackGetMatrix4Err, frameworkHandle, "GLKMatrixStackGetMatrix4", "10.8")
	registerFunc(&_gLKMatrixStackGetMatrix4Inverse, &_gLKMatrixStackGetMatrix4InverseErr, frameworkHandle, "GLKMatrixStackGetMatrix4Inverse", "10.8")
	registerFunc(&_gLKMatrixStackGetMatrix4InverseTranspose, &_gLKMatrixStackGetMatrix4InverseTransposeErr, frameworkHandle, "GLKMatrixStackGetMatrix4InverseTranspose", "10.8")
	registerSymbol(&_gLKMatrixStackGetTypeIDSymbol, &_gLKMatrixStackGetTypeIDErr, frameworkHandle, "GLKMatrixStackGetTypeID", "10.8")
	registerFunc(&_gLKMatrixStackLoadMatrix4, &_gLKMatrixStackLoadMatrix4Err, frameworkHandle, "GLKMatrixStackLoadMatrix4", "10.8")
	registerFunc(&_gLKMatrixStackMultiplyMatrix4, &_gLKMatrixStackMultiplyMatrix4Err, frameworkHandle, "GLKMatrixStackMultiplyMatrix4", "10.8")
	registerSymbol(&_gLKMatrixStackMultiplyMatrixStackSymbol, &_gLKMatrixStackMultiplyMatrixStackErr, frameworkHandle, "GLKMatrixStackMultiplyMatrixStack", "10.8")
	registerSymbol(&_gLKMatrixStackPopSymbol, &_gLKMatrixStackPopErr, frameworkHandle, "GLKMatrixStackPop", "10.8")
	registerSymbol(&_gLKMatrixStackPushSymbol, &_gLKMatrixStackPushErr, frameworkHandle, "GLKMatrixStackPush", "10.8")
	registerSymbol(&_gLKMatrixStackRotateSymbol, &_gLKMatrixStackRotateErr, frameworkHandle, "GLKMatrixStackRotate", "10.8")
	registerSymbol(&_gLKMatrixStackRotateXSymbol, &_gLKMatrixStackRotateXErr, frameworkHandle, "GLKMatrixStackRotateX", "10.8")
	registerSymbol(&_gLKMatrixStackRotateYSymbol, &_gLKMatrixStackRotateYErr, frameworkHandle, "GLKMatrixStackRotateY", "10.8")
	registerSymbol(&_gLKMatrixStackRotateZSymbol, &_gLKMatrixStackRotateZErr, frameworkHandle, "GLKMatrixStackRotateZ", "10.8")
	registerSymbol(&_gLKMatrixStackScaleSymbol, &_gLKMatrixStackScaleErr, frameworkHandle, "GLKMatrixStackScale", "10.8")
	registerSymbol(&_gLKMatrixStackSizeSymbol, &_gLKMatrixStackSizeErr, frameworkHandle, "GLKMatrixStackSize", "10.8")
	registerSymbol(&_gLKMatrixStackTranslateSymbol, &_gLKMatrixStackTranslateErr, frameworkHandle, "GLKMatrixStackTranslate", "10.8")
	registerFunc(&_gLKQuaternionMakeWithMatrix3, &_gLKQuaternionMakeWithMatrix3Err, frameworkHandle, "GLKQuaternionMakeWithMatrix3", "10.8")
	registerFunc(&_gLKQuaternionMakeWithMatrix4, &_gLKQuaternionMakeWithMatrix4Err, frameworkHandle, "GLKQuaternionMakeWithMatrix4", "10.8")
	registerFunc(&_gLKVertexAttributeParametersFromModelIO, &_gLKVertexAttributeParametersFromModelIOErr, frameworkHandle, "GLKVertexAttributeParametersFromModelIO", "10.8")
	registerFunc(&_nSStringFromGLKMatrix3, &_nSStringFromGLKMatrix3Err, frameworkHandle, "NSStringFromGLKMatrix3", "10.8")
	registerFunc(&_nSStringFromGLKMatrix4, &_nSStringFromGLKMatrix4Err, frameworkHandle, "NSStringFromGLKMatrix4", "10.8")
}
