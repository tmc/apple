// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"fmt"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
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

var _gLKMathProject func(object GLKVector3, model GLKMatrix4, projection GLKMatrix4, viewport *int32) GLKVector3
var _gLKMathProjectErr error

// TryGLKMathProject is like [GLKMathProject] but returns an error
// instead of panicking if GLKMathProject is unavailable at run time.
func TryGLKMathProject(object GLKVector3, model GLKMatrix4, projection GLKMatrix4, viewport *int32) (GLKVector3, error) {
	if _gLKMathProject == nil {
		return *new(GLKVector3), symbolCallError("GLKMathProject", "10.8", _gLKMathProjectErr)
	}
	return _gLKMathProject(object, model, projection, viewport), nil
}

// GLKMathProject projects a point in object space into the window coordinate system.
//
// It panics if GLKMathProject is unavailable at run time;
// use [TryGLKMathProject] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMathProject(_:_:_:_:)
func GLKMathProject(object GLKVector3, model GLKMatrix4, projection GLKMatrix4, viewport *int32) GLKVector3 {
	result, callErr := TryGLKMathProject(object, model, projection, viewport)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMathUnproject func(window GLKVector3, model GLKMatrix4, projection GLKMatrix4, viewport *int32, success *bool) GLKVector3
var _gLKMathUnprojectErr error

// TryGLKMathUnproject is like [GLKMathUnproject] but returns an error
// instead of panicking if GLKMathUnproject is unavailable at run time.
func TryGLKMathUnproject(window GLKVector3, model GLKMatrix4, projection GLKMatrix4, viewport *int32, success *bool) (GLKVector3, error) {
	if _gLKMathUnproject == nil {
		return *new(GLKVector3), symbolCallError("GLKMathUnproject", "10.8", _gLKMathUnprojectErr)
	}
	return _gLKMathUnproject(window, model, projection, viewport, success), nil
}

// GLKMathUnproject projects a point in view space into object space.
//
// It panics if GLKMathUnproject is unavailable at run time;
// use [TryGLKMathUnproject] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMathUnproject(_:_:_:_:_:)
func GLKMathUnproject(window GLKVector3, model GLKMatrix4, projection GLKMatrix4, viewport *int32, success *bool) GLKVector3 {
	result, callErr := TryGLKMathUnproject(window, model, projection, viewport, success)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrix3Invert func(matrix GLKMatrix3, isInvertible *bool) GLKMatrix3
var _gLKMatrix3InvertErr error

// TryGLKMatrix3Invert is like [GLKMatrix3Invert] but returns an error
// instead of panicking if GLKMatrix3Invert is unavailable at run time.
func TryGLKMatrix3Invert(matrix GLKMatrix3, isInvertible *bool) (GLKMatrix3, error) {
	if _gLKMatrix3Invert == nil {
		return *new(GLKMatrix3), symbolCallError("GLKMatrix3Invert", "10.8", _gLKMatrix3InvertErr)
	}
	return _gLKMatrix3Invert(matrix, isInvertible), nil
}

// GLKMatrix3Invert returns the inverse of a matrix.
//
// It panics if GLKMatrix3Invert is unavailable at run time;
// use [TryGLKMatrix3Invert] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrix3Invert(_:_:)
func GLKMatrix3Invert(matrix GLKMatrix3, isInvertible *bool) GLKMatrix3 {
	result, callErr := TryGLKMatrix3Invert(matrix, isInvertible)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrix3InvertAndTranspose func(matrix GLKMatrix3, isInvertible *bool) GLKMatrix3
var _gLKMatrix3InvertAndTransposeErr error

// TryGLKMatrix3InvertAndTranspose is like [GLKMatrix3InvertAndTranspose] but returns an error
// instead of panicking if GLKMatrix3InvertAndTranspose is unavailable at run time.
func TryGLKMatrix3InvertAndTranspose(matrix GLKMatrix3, isInvertible *bool) (GLKMatrix3, error) {
	if _gLKMatrix3InvertAndTranspose == nil {
		return *new(GLKMatrix3), symbolCallError("GLKMatrix3InvertAndTranspose", "10.8", _gLKMatrix3InvertAndTransposeErr)
	}
	return _gLKMatrix3InvertAndTranspose(matrix, isInvertible), nil
}

// GLKMatrix3InvertAndTranspose returns the inverse transpose of a matrix.
//
// It panics if GLKMatrix3InvertAndTranspose is unavailable at run time;
// use [TryGLKMatrix3InvertAndTranspose] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrix3InvertAndTranspose(_:_:)
func GLKMatrix3InvertAndTranspose(matrix GLKMatrix3, isInvertible *bool) GLKMatrix3 {
	result, callErr := TryGLKMatrix3InvertAndTranspose(matrix, isInvertible)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrix4Invert func(matrix GLKMatrix4, isInvertible *bool) GLKMatrix4
var _gLKMatrix4InvertErr error

// TryGLKMatrix4Invert is like [GLKMatrix4Invert] but returns an error
// instead of panicking if GLKMatrix4Invert is unavailable at run time.
func TryGLKMatrix4Invert(matrix GLKMatrix4, isInvertible *bool) (GLKMatrix4, error) {
	if _gLKMatrix4Invert == nil {
		return *new(GLKMatrix4), symbolCallError("GLKMatrix4Invert", "10.8", _gLKMatrix4InvertErr)
	}
	return _gLKMatrix4Invert(matrix, isInvertible), nil
}

// GLKMatrix4Invert returns the inverse of a matrix.
//
// It panics if GLKMatrix4Invert is unavailable at run time;
// use [TryGLKMatrix4Invert] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrix4Invert(_:_:)
func GLKMatrix4Invert(matrix GLKMatrix4, isInvertible *bool) GLKMatrix4 {
	result, callErr := TryGLKMatrix4Invert(matrix, isInvertible)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrix4InvertAndTranspose func(matrix GLKMatrix4, isInvertible *bool) GLKMatrix4
var _gLKMatrix4InvertAndTransposeErr error

// TryGLKMatrix4InvertAndTranspose is like [GLKMatrix4InvertAndTranspose] but returns an error
// instead of panicking if GLKMatrix4InvertAndTranspose is unavailable at run time.
func TryGLKMatrix4InvertAndTranspose(matrix GLKMatrix4, isInvertible *bool) (GLKMatrix4, error) {
	if _gLKMatrix4InvertAndTranspose == nil {
		return *new(GLKMatrix4), symbolCallError("GLKMatrix4InvertAndTranspose", "10.8", _gLKMatrix4InvertAndTransposeErr)
	}
	return _gLKMatrix4InvertAndTranspose(matrix, isInvertible), nil
}

// GLKMatrix4InvertAndTranspose returns the inverse transpose of a matrix.
//
// It panics if GLKMatrix4InvertAndTranspose is unavailable at run time;
// use [TryGLKMatrix4InvertAndTranspose] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrix4InvertAndTranspose(_:_:)
func GLKMatrix4InvertAndTranspose(matrix GLKMatrix4, isInvertible *bool) GLKMatrix4 {
	result, callErr := TryGLKMatrix4InvertAndTranspose(matrix, isInvertible)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackCreate func(alloc corefoundation.CFAllocatorRef) GLKMatrixStackRef
var _gLKMatrixStackCreateErr error

// TryGLKMatrixStackCreate is like [GLKMatrixStackCreate] but returns an error
// instead of panicking if GLKMatrixStackCreate is unavailable at run time.
func TryGLKMatrixStackCreate(alloc corefoundation.CFAllocatorRef) (GLKMatrixStackRef, error) {
	if _gLKMatrixStackCreate == nil {
		return *new(GLKMatrixStackRef), symbolCallError("GLKMatrixStackCreate", "10.8", _gLKMatrixStackCreateErr)
	}
	return _gLKMatrixStackCreate(alloc), nil
}

// GLKMatrixStackCreate allocates and returns a new matrix stack.
//
// It panics if GLKMatrixStackCreate is unavailable at run time;
// use [TryGLKMatrixStackCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackCreate(_:)
func GLKMatrixStackCreate(alloc corefoundation.CFAllocatorRef) GLKMatrixStackRef {
	result, callErr := TryGLKMatrixStackCreate(alloc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackGetMatrix2 func(stack GLKMatrixStackRef) GLKMatrix2
var _gLKMatrixStackGetMatrix2Err error

// TryGLKMatrixStackGetMatrix2 is like [GLKMatrixStackGetMatrix2] but returns an error
// instead of panicking if GLKMatrixStackGetMatrix2 is unavailable at run time.
func TryGLKMatrixStackGetMatrix2(stack GLKMatrixStackRef) (GLKMatrix2, error) {
	if _gLKMatrixStackGetMatrix2 == nil {
		return *new(GLKMatrix2), symbolCallError("GLKMatrixStackGetMatrix2", "10.8", _gLKMatrixStackGetMatrix2Err)
	}
	return _gLKMatrixStackGetMatrix2(stack), nil
}

// GLKMatrixStackGetMatrix2 returns the top-left `2x2` corner of the top matrix.
//
// It panics if GLKMatrixStackGetMatrix2 is unavailable at run time;
// use [TryGLKMatrixStackGetMatrix2] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackGetMatrix2(_:)
func GLKMatrixStackGetMatrix2(stack GLKMatrixStackRef) GLKMatrix2 {
	result, callErr := TryGLKMatrixStackGetMatrix2(stack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackGetMatrix3 func(stack GLKMatrixStackRef) GLKMatrix3
var _gLKMatrixStackGetMatrix3Err error

// TryGLKMatrixStackGetMatrix3 is like [GLKMatrixStackGetMatrix3] but returns an error
// instead of panicking if GLKMatrixStackGetMatrix3 is unavailable at run time.
func TryGLKMatrixStackGetMatrix3(stack GLKMatrixStackRef) (GLKMatrix3, error) {
	if _gLKMatrixStackGetMatrix3 == nil {
		return *new(GLKMatrix3), symbolCallError("GLKMatrixStackGetMatrix3", "10.8", _gLKMatrixStackGetMatrix3Err)
	}
	return _gLKMatrixStackGetMatrix3(stack), nil
}

// GLKMatrixStackGetMatrix3 returns the top-left `3x3` corner of the top matrix.
//
// It panics if GLKMatrixStackGetMatrix3 is unavailable at run time;
// use [TryGLKMatrixStackGetMatrix3] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackGetMatrix3(_:)
func GLKMatrixStackGetMatrix3(stack GLKMatrixStackRef) GLKMatrix3 {
	result, callErr := TryGLKMatrixStackGetMatrix3(stack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackGetMatrix3Inverse func(stack GLKMatrixStackRef) GLKMatrix3
var _gLKMatrixStackGetMatrix3InverseErr error

// TryGLKMatrixStackGetMatrix3Inverse is like [GLKMatrixStackGetMatrix3Inverse] but returns an error
// instead of panicking if GLKMatrixStackGetMatrix3Inverse is unavailable at run time.
func TryGLKMatrixStackGetMatrix3Inverse(stack GLKMatrixStackRef) (GLKMatrix3, error) {
	if _gLKMatrixStackGetMatrix3Inverse == nil {
		return *new(GLKMatrix3), symbolCallError("GLKMatrixStackGetMatrix3Inverse", "10.8", _gLKMatrixStackGetMatrix3InverseErr)
	}
	return _gLKMatrixStackGetMatrix3Inverse(stack), nil
}

// GLKMatrixStackGetMatrix3Inverse fetches the top-left `3x3` corner of the top matrix and returns its inverse.
//
// It panics if GLKMatrixStackGetMatrix3Inverse is unavailable at run time;
// use [TryGLKMatrixStackGetMatrix3Inverse] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackGetMatrix3Inverse(_:)
func GLKMatrixStackGetMatrix3Inverse(stack GLKMatrixStackRef) GLKMatrix3 {
	result, callErr := TryGLKMatrixStackGetMatrix3Inverse(stack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackGetMatrix3InverseTranspose func(stack GLKMatrixStackRef) GLKMatrix3
var _gLKMatrixStackGetMatrix3InverseTransposeErr error

// TryGLKMatrixStackGetMatrix3InverseTranspose is like [GLKMatrixStackGetMatrix3InverseTranspose] but returns an error
// instead of panicking if GLKMatrixStackGetMatrix3InverseTranspose is unavailable at run time.
func TryGLKMatrixStackGetMatrix3InverseTranspose(stack GLKMatrixStackRef) (GLKMatrix3, error) {
	if _gLKMatrixStackGetMatrix3InverseTranspose == nil {
		return *new(GLKMatrix3), symbolCallError("GLKMatrixStackGetMatrix3InverseTranspose", "10.8", _gLKMatrixStackGetMatrix3InverseTransposeErr)
	}
	return _gLKMatrixStackGetMatrix3InverseTranspose(stack), nil
}

// GLKMatrixStackGetMatrix3InverseTranspose fetches the top-left `3x3` corner of the top matrix and returns its inverse transpose.
//
// It panics if GLKMatrixStackGetMatrix3InverseTranspose is unavailable at run time;
// use [TryGLKMatrixStackGetMatrix3InverseTranspose] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackGetMatrix3InverseTranspose(_:)
func GLKMatrixStackGetMatrix3InverseTranspose(stack GLKMatrixStackRef) GLKMatrix3 {
	result, callErr := TryGLKMatrixStackGetMatrix3InverseTranspose(stack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackGetMatrix4 func(stack GLKMatrixStackRef) GLKMatrix4
var _gLKMatrixStackGetMatrix4Err error

// TryGLKMatrixStackGetMatrix4 is like [GLKMatrixStackGetMatrix4] but returns an error
// instead of panicking if GLKMatrixStackGetMatrix4 is unavailable at run time.
func TryGLKMatrixStackGetMatrix4(stack GLKMatrixStackRef) (GLKMatrix4, error) {
	if _gLKMatrixStackGetMatrix4 == nil {
		return *new(GLKMatrix4), symbolCallError("GLKMatrixStackGetMatrix4", "10.8", _gLKMatrixStackGetMatrix4Err)
	}
	return _gLKMatrixStackGetMatrix4(stack), nil
}

// GLKMatrixStackGetMatrix4 returns a copy of the top matrix on the stack.
//
// It panics if GLKMatrixStackGetMatrix4 is unavailable at run time;
// use [TryGLKMatrixStackGetMatrix4] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackGetMatrix4(_:)
func GLKMatrixStackGetMatrix4(stack GLKMatrixStackRef) GLKMatrix4 {
	result, callErr := TryGLKMatrixStackGetMatrix4(stack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackGetMatrix4Inverse func(stack GLKMatrixStackRef) GLKMatrix4
var _gLKMatrixStackGetMatrix4InverseErr error

// TryGLKMatrixStackGetMatrix4Inverse is like [GLKMatrixStackGetMatrix4Inverse] but returns an error
// instead of panicking if GLKMatrixStackGetMatrix4Inverse is unavailable at run time.
func TryGLKMatrixStackGetMatrix4Inverse(stack GLKMatrixStackRef) (GLKMatrix4, error) {
	if _gLKMatrixStackGetMatrix4Inverse == nil {
		return *new(GLKMatrix4), symbolCallError("GLKMatrixStackGetMatrix4Inverse", "10.8", _gLKMatrixStackGetMatrix4InverseErr)
	}
	return _gLKMatrixStackGetMatrix4Inverse(stack), nil
}

// GLKMatrixStackGetMatrix4Inverse returns the inverse of the top matrix.
//
// It panics if GLKMatrixStackGetMatrix4Inverse is unavailable at run time;
// use [TryGLKMatrixStackGetMatrix4Inverse] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackGetMatrix4Inverse(_:)
func GLKMatrixStackGetMatrix4Inverse(stack GLKMatrixStackRef) GLKMatrix4 {
	result, callErr := TryGLKMatrixStackGetMatrix4Inverse(stack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackGetMatrix4InverseTranspose func(stack GLKMatrixStackRef) GLKMatrix4
var _gLKMatrixStackGetMatrix4InverseTransposeErr error

// TryGLKMatrixStackGetMatrix4InverseTranspose is like [GLKMatrixStackGetMatrix4InverseTranspose] but returns an error
// instead of panicking if GLKMatrixStackGetMatrix4InverseTranspose is unavailable at run time.
func TryGLKMatrixStackGetMatrix4InverseTranspose(stack GLKMatrixStackRef) (GLKMatrix4, error) {
	if _gLKMatrixStackGetMatrix4InverseTranspose == nil {
		return *new(GLKMatrix4), symbolCallError("GLKMatrixStackGetMatrix4InverseTranspose", "10.8", _gLKMatrixStackGetMatrix4InverseTransposeErr)
	}
	return _gLKMatrixStackGetMatrix4InverseTranspose(stack), nil
}

// GLKMatrixStackGetMatrix4InverseTranspose returns the inverse transpose of the top matrix.
//
// It panics if GLKMatrixStackGetMatrix4InverseTranspose is unavailable at run time;
// use [TryGLKMatrixStackGetMatrix4InverseTranspose] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackGetMatrix4InverseTranspose(_:)
func GLKMatrixStackGetMatrix4InverseTranspose(stack GLKMatrixStackRef) GLKMatrix4 {
	result, callErr := TryGLKMatrixStackGetMatrix4InverseTranspose(stack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackGetTypeID func() uint
var _gLKMatrixStackGetTypeIDErr error

// TryGLKMatrixStackGetTypeID is like [GLKMatrixStackGetTypeID] but returns an error
// instead of panicking if GLKMatrixStackGetTypeID is unavailable at run time.
func TryGLKMatrixStackGetTypeID() (uint, error) {
	if _gLKMatrixStackGetTypeID == nil {
		return 0, symbolCallError("GLKMatrixStackGetTypeID", "10.8", _gLKMatrixStackGetTypeIDErr)
	}
	return _gLKMatrixStackGetTypeID(), nil
}

// GLKMatrixStackGetTypeID returns the Core Foundation type for a matrix stack.
//
// It panics if GLKMatrixStackGetTypeID is unavailable at run time;
// use [TryGLKMatrixStackGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackGetTypeID()
func GLKMatrixStackGetTypeID() uint {
	result, callErr := TryGLKMatrixStackGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackLoadMatrix4 func(stack GLKMatrixStackRef, matrix GLKMatrix4)
var _gLKMatrixStackLoadMatrix4Err error

// TryGLKMatrixStackLoadMatrix4 is like [GLKMatrixStackLoadMatrix4] but returns an error
// instead of panicking if GLKMatrixStackLoadMatrix4 is unavailable at run time.
func TryGLKMatrixStackLoadMatrix4(stack GLKMatrixStackRef, matrix GLKMatrix4) error {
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
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackLoadMatrix4(_:_:)
func GLKMatrixStackLoadMatrix4(stack GLKMatrixStackRef, matrix GLKMatrix4) {
	if callErr := TryGLKMatrixStackLoadMatrix4(stack, matrix); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackMultiplyMatrix4 func(stack GLKMatrixStackRef, matrix GLKMatrix4)
var _gLKMatrixStackMultiplyMatrix4Err error

// TryGLKMatrixStackMultiplyMatrix4 is like [GLKMatrixStackMultiplyMatrix4] but returns an error
// instead of panicking if GLKMatrixStackMultiplyMatrix4 is unavailable at run time.
func TryGLKMatrixStackMultiplyMatrix4(stack GLKMatrixStackRef, matrix GLKMatrix4) error {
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
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackMultiplyMatrix4(_:_:)
func GLKMatrixStackMultiplyMatrix4(stack GLKMatrixStackRef, matrix GLKMatrix4) {
	if callErr := TryGLKMatrixStackMultiplyMatrix4(stack, matrix); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackMultiplyMatrixStack func(stackLeft GLKMatrixStackRef, stackRight GLKMatrixStackRef)
var _gLKMatrixStackMultiplyMatrixStackErr error

// TryGLKMatrixStackMultiplyMatrixStack is like [GLKMatrixStackMultiplyMatrixStack] but returns an error
// instead of panicking if GLKMatrixStackMultiplyMatrixStack is unavailable at run time.
func TryGLKMatrixStackMultiplyMatrixStack(stackLeft GLKMatrixStackRef, stackRight GLKMatrixStackRef) error {
	if _gLKMatrixStackMultiplyMatrixStack == nil {
		return symbolCallError("GLKMatrixStackMultiplyMatrixStack", "10.8", _gLKMatrixStackMultiplyMatrixStackErr)
	}
	_gLKMatrixStackMultiplyMatrixStack(stackLeft, stackRight)
	return nil
}

// GLKMatrixStackMultiplyMatrixStack replaces the contents of the top matrix with a matrix calculated by multiplying the contents of the top matrix by the top matrix of another matrix stack.
//
// It panics if GLKMatrixStackMultiplyMatrixStack is unavailable at run time;
// use [TryGLKMatrixStackMultiplyMatrixStack] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackMultiplyMatrixStack(_:_:)
func GLKMatrixStackMultiplyMatrixStack(stackLeft GLKMatrixStackRef, stackRight GLKMatrixStackRef) {
	if callErr := TryGLKMatrixStackMultiplyMatrixStack(stackLeft, stackRight); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackPop func(stack GLKMatrixStackRef)
var _gLKMatrixStackPopErr error

// TryGLKMatrixStackPop is like [GLKMatrixStackPop] but returns an error
// instead of panicking if GLKMatrixStackPop is unavailable at run time.
func TryGLKMatrixStackPop(stack GLKMatrixStackRef) error {
	if _gLKMatrixStackPop == nil {
		return symbolCallError("GLKMatrixStackPop", "10.8", _gLKMatrixStackPopErr)
	}
	_gLKMatrixStackPop(stack)
	return nil
}

// GLKMatrixStackPop removes the topmost entry from the stack.
//
// It panics if GLKMatrixStackPop is unavailable at run time;
// use [TryGLKMatrixStackPop] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackPop(_:)
func GLKMatrixStackPop(stack GLKMatrixStackRef) {
	if callErr := TryGLKMatrixStackPop(stack); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackPush func(stack GLKMatrixStackRef)
var _gLKMatrixStackPushErr error

// TryGLKMatrixStackPush is like [GLKMatrixStackPush] but returns an error
// instead of panicking if GLKMatrixStackPush is unavailable at run time.
func TryGLKMatrixStackPush(stack GLKMatrixStackRef) error {
	if _gLKMatrixStackPush == nil {
		return symbolCallError("GLKMatrixStackPush", "10.8", _gLKMatrixStackPushErr)
	}
	_gLKMatrixStackPush(stack)
	return nil
}

// GLKMatrixStackPush push a copy of the topmost matrix onto the top of the stack.
//
// It panics if GLKMatrixStackPush is unavailable at run time;
// use [TryGLKMatrixStackPush] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackPush(_:)
func GLKMatrixStackPush(stack GLKMatrixStackRef) {
	if callErr := TryGLKMatrixStackPush(stack); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackRotate func(stack GLKMatrixStackRef, radians float32, x float32, y float32, z float32)
var _gLKMatrixStackRotateErr error

// TryGLKMatrixStackRotate is like [GLKMatrixStackRotate] but returns an error
// instead of panicking if GLKMatrixStackRotate is unavailable at run time.
func TryGLKMatrixStackRotate(stack GLKMatrixStackRef, radians float32, x float32, y float32, z float32) error {
	if _gLKMatrixStackRotate == nil {
		return symbolCallError("GLKMatrixStackRotate", "10.8", _gLKMatrixStackRotateErr)
	}
	_gLKMatrixStackRotate(stack, radians, x, y, z)
	return nil
}

// GLKMatrixStackRotate replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a rotation around an arbitrary axis.
//
// It panics if GLKMatrixStackRotate is unavailable at run time;
// use [TryGLKMatrixStackRotate] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackRotate(_:_:_:_:_:)
func GLKMatrixStackRotate(stack GLKMatrixStackRef, radians float32, x float32, y float32, z float32) {
	if callErr := TryGLKMatrixStackRotate(stack, radians, x, y, z); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackRotateWithVector3 func(stack GLKMatrixStackRef, radians float32, axisVector GLKVector3)
var _gLKMatrixStackRotateWithVector3Err error

// TryGLKMatrixStackRotateWithVector3 is like [GLKMatrixStackRotateWithVector3] but returns an error
// instead of panicking if GLKMatrixStackRotateWithVector3 is unavailable at run time.
func TryGLKMatrixStackRotateWithVector3(stack GLKMatrixStackRef, radians float32, axisVector GLKVector3) error {
	if _gLKMatrixStackRotateWithVector3 == nil {
		return symbolCallError("GLKMatrixStackRotateWithVector3", "10.8", _gLKMatrixStackRotateWithVector3Err)
	}
	_gLKMatrixStackRotateWithVector3(stack, radians, axisVector)
	return nil
}

// GLKMatrixStackRotateWithVector3 replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a rotation around an arbitrary axis.
//
// It panics if GLKMatrixStackRotateWithVector3 is unavailable at run time;
// use [TryGLKMatrixStackRotateWithVector3] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackRotateWithVector3(_:_:_:)
func GLKMatrixStackRotateWithVector3(stack GLKMatrixStackRef, radians float32, axisVector GLKVector3) {
	if callErr := TryGLKMatrixStackRotateWithVector3(stack, radians, axisVector); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackRotateWithVector4 func(stack GLKMatrixStackRef, radians float32, axisVector GLKVector4)
var _gLKMatrixStackRotateWithVector4Err error

// TryGLKMatrixStackRotateWithVector4 is like [GLKMatrixStackRotateWithVector4] but returns an error
// instead of panicking if GLKMatrixStackRotateWithVector4 is unavailable at run time.
func TryGLKMatrixStackRotateWithVector4(stack GLKMatrixStackRef, radians float32, axisVector GLKVector4) error {
	if _gLKMatrixStackRotateWithVector4 == nil {
		return symbolCallError("GLKMatrixStackRotateWithVector4", "10.8", _gLKMatrixStackRotateWithVector4Err)
	}
	_gLKMatrixStackRotateWithVector4(stack, radians, axisVector)
	return nil
}

// GLKMatrixStackRotateWithVector4 replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a rotation around an arbitrary axis.
//
// It panics if GLKMatrixStackRotateWithVector4 is unavailable at run time;
// use [TryGLKMatrixStackRotateWithVector4] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackRotateWithVector4(_:_:_:)
func GLKMatrixStackRotateWithVector4(stack GLKMatrixStackRef, radians float32, axisVector GLKVector4) {
	if callErr := TryGLKMatrixStackRotateWithVector4(stack, radians, axisVector); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackRotateX func(stack GLKMatrixStackRef, radians float32)
var _gLKMatrixStackRotateXErr error

// TryGLKMatrixStackRotateX is like [GLKMatrixStackRotateX] but returns an error
// instead of panicking if GLKMatrixStackRotateX is unavailable at run time.
func TryGLKMatrixStackRotateX(stack GLKMatrixStackRef, radians float32) error {
	if _gLKMatrixStackRotateX == nil {
		return symbolCallError("GLKMatrixStackRotateX", "10.8", _gLKMatrixStackRotateXErr)
	}
	_gLKMatrixStackRotateX(stack, radians)
	return nil
}

// GLKMatrixStackRotateX replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a rotation around the positive-x axis.
//
// It panics if GLKMatrixStackRotateX is unavailable at run time;
// use [TryGLKMatrixStackRotateX] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackRotateX(_:_:)
func GLKMatrixStackRotateX(stack GLKMatrixStackRef, radians float32) {
	if callErr := TryGLKMatrixStackRotateX(stack, radians); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackRotateY func(stack GLKMatrixStackRef, radians float32)
var _gLKMatrixStackRotateYErr error

// TryGLKMatrixStackRotateY is like [GLKMatrixStackRotateY] but returns an error
// instead of panicking if GLKMatrixStackRotateY is unavailable at run time.
func TryGLKMatrixStackRotateY(stack GLKMatrixStackRef, radians float32) error {
	if _gLKMatrixStackRotateY == nil {
		return symbolCallError("GLKMatrixStackRotateY", "10.8", _gLKMatrixStackRotateYErr)
	}
	_gLKMatrixStackRotateY(stack, radians)
	return nil
}

// GLKMatrixStackRotateY replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a rotation around the positive-y axis.
//
// It panics if GLKMatrixStackRotateY is unavailable at run time;
// use [TryGLKMatrixStackRotateY] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackRotateY(_:_:)
func GLKMatrixStackRotateY(stack GLKMatrixStackRef, radians float32) {
	if callErr := TryGLKMatrixStackRotateY(stack, radians); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackRotateZ func(stack GLKMatrixStackRef, radians float32)
var _gLKMatrixStackRotateZErr error

// TryGLKMatrixStackRotateZ is like [GLKMatrixStackRotateZ] but returns an error
// instead of panicking if GLKMatrixStackRotateZ is unavailable at run time.
func TryGLKMatrixStackRotateZ(stack GLKMatrixStackRef, radians float32) error {
	if _gLKMatrixStackRotateZ == nil {
		return symbolCallError("GLKMatrixStackRotateZ", "10.8", _gLKMatrixStackRotateZErr)
	}
	_gLKMatrixStackRotateZ(stack, radians)
	return nil
}

// GLKMatrixStackRotateZ replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a rotation around the positive-z axis.
//
// It panics if GLKMatrixStackRotateZ is unavailable at run time;
// use [TryGLKMatrixStackRotateZ] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackRotateZ(_:_:)
func GLKMatrixStackRotateZ(stack GLKMatrixStackRef, radians float32) {
	if callErr := TryGLKMatrixStackRotateZ(stack, radians); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackScale func(stack GLKMatrixStackRef, sx float32, sy float32, sz float32)
var _gLKMatrixStackScaleErr error

// TryGLKMatrixStackScale is like [GLKMatrixStackScale] but returns an error
// instead of panicking if GLKMatrixStackScale is unavailable at run time.
func TryGLKMatrixStackScale(stack GLKMatrixStackRef, sx float32, sy float32, sz float32) error {
	if _gLKMatrixStackScale == nil {
		return symbolCallError("GLKMatrixStackScale", "10.8", _gLKMatrixStackScaleErr)
	}
	_gLKMatrixStackScale(stack, sx, sy, sz)
	return nil
}

// GLKMatrixStackScale replaces the contents of the top matrix with a matrix calculated by scaling the contents of the top matrix.
//
// It panics if GLKMatrixStackScale is unavailable at run time;
// use [TryGLKMatrixStackScale] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackScale(_:_:_:_:)
func GLKMatrixStackScale(stack GLKMatrixStackRef, sx float32, sy float32, sz float32) {
	if callErr := TryGLKMatrixStackScale(stack, sx, sy, sz); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackScaleWithVector3 func(stack GLKMatrixStackRef, scaleVector GLKVector3)
var _gLKMatrixStackScaleWithVector3Err error

// TryGLKMatrixStackScaleWithVector3 is like [GLKMatrixStackScaleWithVector3] but returns an error
// instead of panicking if GLKMatrixStackScaleWithVector3 is unavailable at run time.
func TryGLKMatrixStackScaleWithVector3(stack GLKMatrixStackRef, scaleVector GLKVector3) error {
	if _gLKMatrixStackScaleWithVector3 == nil {
		return symbolCallError("GLKMatrixStackScaleWithVector3", "10.8", _gLKMatrixStackScaleWithVector3Err)
	}
	_gLKMatrixStackScaleWithVector3(stack, scaleVector)
	return nil
}

// GLKMatrixStackScaleWithVector3 replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a scaling operation.
//
// It panics if GLKMatrixStackScaleWithVector3 is unavailable at run time;
// use [TryGLKMatrixStackScaleWithVector3] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackScaleWithVector3(_:_:)
func GLKMatrixStackScaleWithVector3(stack GLKMatrixStackRef, scaleVector GLKVector3) {
	if callErr := TryGLKMatrixStackScaleWithVector3(stack, scaleVector); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackScaleWithVector4 func(stack GLKMatrixStackRef, scaleVector GLKVector4)
var _gLKMatrixStackScaleWithVector4Err error

// TryGLKMatrixStackScaleWithVector4 is like [GLKMatrixStackScaleWithVector4] but returns an error
// instead of panicking if GLKMatrixStackScaleWithVector4 is unavailable at run time.
func TryGLKMatrixStackScaleWithVector4(stack GLKMatrixStackRef, scaleVector GLKVector4) error {
	if _gLKMatrixStackScaleWithVector4 == nil {
		return symbolCallError("GLKMatrixStackScaleWithVector4", "10.8", _gLKMatrixStackScaleWithVector4Err)
	}
	_gLKMatrixStackScaleWithVector4(stack, scaleVector)
	return nil
}

// GLKMatrixStackScaleWithVector4 replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a scaling operation defined by a vector.
//
// It panics if GLKMatrixStackScaleWithVector4 is unavailable at run time;
// use [TryGLKMatrixStackScaleWithVector4] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackScaleWithVector4(_:_:)
func GLKMatrixStackScaleWithVector4(stack GLKMatrixStackRef, scaleVector GLKVector4) {
	if callErr := TryGLKMatrixStackScaleWithVector4(stack, scaleVector); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackSize func(stack GLKMatrixStackRef) int32
var _gLKMatrixStackSizeErr error

// TryGLKMatrixStackSize is like [GLKMatrixStackSize] but returns an error
// instead of panicking if GLKMatrixStackSize is unavailable at run time.
func TryGLKMatrixStackSize(stack GLKMatrixStackRef) (int32, error) {
	if _gLKMatrixStackSize == nil {
		return 0, symbolCallError("GLKMatrixStackSize", "10.8", _gLKMatrixStackSizeErr)
	}
	return _gLKMatrixStackSize(stack), nil
}

// GLKMatrixStackSize returns the number of matrices present on the matrix stack.
//
// It panics if GLKMatrixStackSize is unavailable at run time;
// use [TryGLKMatrixStackSize] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackSize(_:)
func GLKMatrixStackSize(stack GLKMatrixStackRef) int32 {
	result, callErr := TryGLKMatrixStackSize(stack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKMatrixStackTranslate func(stack GLKMatrixStackRef, tx float32, ty float32, tz float32)
var _gLKMatrixStackTranslateErr error

// TryGLKMatrixStackTranslate is like [GLKMatrixStackTranslate] but returns an error
// instead of panicking if GLKMatrixStackTranslate is unavailable at run time.
func TryGLKMatrixStackTranslate(stack GLKMatrixStackRef, tx float32, ty float32, tz float32) error {
	if _gLKMatrixStackTranslate == nil {
		return symbolCallError("GLKMatrixStackTranslate", "10.8", _gLKMatrixStackTranslateErr)
	}
	_gLKMatrixStackTranslate(stack, tx, ty, tz)
	return nil
}

// GLKMatrixStackTranslate replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a translation operation.
//
// It panics if GLKMatrixStackTranslate is unavailable at run time;
// use [TryGLKMatrixStackTranslate] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackTranslate(_:_:_:_:)
func GLKMatrixStackTranslate(stack GLKMatrixStackRef, tx float32, ty float32, tz float32) {
	if callErr := TryGLKMatrixStackTranslate(stack, tx, ty, tz); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackTranslateWithVector3 func(stack GLKMatrixStackRef, translationVector GLKVector3)
var _gLKMatrixStackTranslateWithVector3Err error

// TryGLKMatrixStackTranslateWithVector3 is like [GLKMatrixStackTranslateWithVector3] but returns an error
// instead of panicking if GLKMatrixStackTranslateWithVector3 is unavailable at run time.
func TryGLKMatrixStackTranslateWithVector3(stack GLKMatrixStackRef, translationVector GLKVector3) error {
	if _gLKMatrixStackTranslateWithVector3 == nil {
		return symbolCallError("GLKMatrixStackTranslateWithVector3", "10.8", _gLKMatrixStackTranslateWithVector3Err)
	}
	_gLKMatrixStackTranslateWithVector3(stack, translationVector)
	return nil
}

// GLKMatrixStackTranslateWithVector3 replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a translation defined by a vector.
//
// It panics if GLKMatrixStackTranslateWithVector3 is unavailable at run time;
// use [TryGLKMatrixStackTranslateWithVector3] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackTranslateWithVector3(_:_:)
func GLKMatrixStackTranslateWithVector3(stack GLKMatrixStackRef, translationVector GLKVector3) {
	if callErr := TryGLKMatrixStackTranslateWithVector3(stack, translationVector); callErr != nil {
		panic(callErr)
	}
}

var _gLKMatrixStackTranslateWithVector4 func(stack GLKMatrixStackRef, translationVector GLKVector4)
var _gLKMatrixStackTranslateWithVector4Err error

// TryGLKMatrixStackTranslateWithVector4 is like [GLKMatrixStackTranslateWithVector4] but returns an error
// instead of panicking if GLKMatrixStackTranslateWithVector4 is unavailable at run time.
func TryGLKMatrixStackTranslateWithVector4(stack GLKMatrixStackRef, translationVector GLKVector4) error {
	if _gLKMatrixStackTranslateWithVector4 == nil {
		return symbolCallError("GLKMatrixStackTranslateWithVector4", "10.8", _gLKMatrixStackTranslateWithVector4Err)
	}
	_gLKMatrixStackTranslateWithVector4(stack, translationVector)
	return nil
}

// GLKMatrixStackTranslateWithVector4 replaces the contents of the top matrix with a matrix calculated by composing the top matrix with a translation defined by a vector.
//
// It panics if GLKMatrixStackTranslateWithVector4 is unavailable at run time;
// use [TryGLKMatrixStackTranslateWithVector4] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackTranslateWithVector4(_:_:)
func GLKMatrixStackTranslateWithVector4(stack GLKMatrixStackRef, translationVector GLKVector4) {
	if callErr := TryGLKMatrixStackTranslateWithVector4(stack, translationVector); callErr != nil {
		panic(callErr)
	}
}

var _gLKQuaternionAngle func(quaternion GLKQuaternion) float32
var _gLKQuaternionAngleErr error

// TryGLKQuaternionAngle is like [GLKQuaternionAngle] but returns an error
// instead of panicking if GLKQuaternionAngle is unavailable at run time.
func TryGLKQuaternionAngle(quaternion GLKQuaternion) (float32, error) {
	if _gLKQuaternionAngle == nil {
		return 0.0, symbolCallError("GLKQuaternionAngle", "10.8", _gLKQuaternionAngleErr)
	}
	return _gLKQuaternionAngle(quaternion), nil
}

// GLKQuaternionAngle returns the rotation angle of a quaternion.
//
// It panics if GLKQuaternionAngle is unavailable at run time;
// use [TryGLKQuaternionAngle] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKQuaternionAngle(_:)
func GLKQuaternionAngle(quaternion GLKQuaternion) float32 {
	result, callErr := TryGLKQuaternionAngle(quaternion)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKQuaternionAxis func(quaternion GLKQuaternion) GLKVector3
var _gLKQuaternionAxisErr error

// TryGLKQuaternionAxis is like [GLKQuaternionAxis] but returns an error
// instead of panicking if GLKQuaternionAxis is unavailable at run time.
func TryGLKQuaternionAxis(quaternion GLKQuaternion) (GLKVector3, error) {
	if _gLKQuaternionAxis == nil {
		return *new(GLKVector3), symbolCallError("GLKQuaternionAxis", "10.8", _gLKQuaternionAxisErr)
	}
	return _gLKQuaternionAxis(quaternion), nil
}

// GLKQuaternionAxis returns the axis of rotation of a quaternion.
//
// It panics if GLKQuaternionAxis is unavailable at run time;
// use [TryGLKQuaternionAxis] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKQuaternionAxis(_:)
func GLKQuaternionAxis(quaternion GLKQuaternion) GLKVector3 {
	result, callErr := TryGLKQuaternionAxis(quaternion)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKQuaternionMakeWithMatrix3 func(matrix GLKMatrix3) GLKQuaternion
var _gLKQuaternionMakeWithMatrix3Err error

// TryGLKQuaternionMakeWithMatrix3 is like [GLKQuaternionMakeWithMatrix3] but returns an error
// instead of panicking if GLKQuaternionMakeWithMatrix3 is unavailable at run time.
func TryGLKQuaternionMakeWithMatrix3(matrix GLKMatrix3) (GLKQuaternion, error) {
	if _gLKQuaternionMakeWithMatrix3 == nil {
		return *new(GLKQuaternion), symbolCallError("GLKQuaternionMakeWithMatrix3", "10.8", _gLKQuaternionMakeWithMatrix3Err)
	}
	return _gLKQuaternionMakeWithMatrix3(matrix), nil
}

// GLKQuaternionMakeWithMatrix3 creates a quaternion from a rotation matrix.
//
// It panics if GLKQuaternionMakeWithMatrix3 is unavailable at run time;
// use [TryGLKQuaternionMakeWithMatrix3] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKQuaternionMakeWithMatrix3(_:)
func GLKQuaternionMakeWithMatrix3(matrix GLKMatrix3) GLKQuaternion {
	result, callErr := TryGLKQuaternionMakeWithMatrix3(matrix)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKQuaternionMakeWithMatrix4 func(matrix GLKMatrix4) GLKQuaternion
var _gLKQuaternionMakeWithMatrix4Err error

// TryGLKQuaternionMakeWithMatrix4 is like [GLKQuaternionMakeWithMatrix4] but returns an error
// instead of panicking if GLKQuaternionMakeWithMatrix4 is unavailable at run time.
func TryGLKQuaternionMakeWithMatrix4(matrix GLKMatrix4) (GLKQuaternion, error) {
	if _gLKQuaternionMakeWithMatrix4 == nil {
		return *new(GLKQuaternion), symbolCallError("GLKQuaternionMakeWithMatrix4", "10.8", _gLKQuaternionMakeWithMatrix4Err)
	}
	return _gLKQuaternionMakeWithMatrix4(matrix), nil
}

// GLKQuaternionMakeWithMatrix4 creates a quaternion from a rotation matrix.
//
// It panics if GLKQuaternionMakeWithMatrix4 is unavailable at run time;
// use [TryGLKQuaternionMakeWithMatrix4] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKQuaternionMakeWithMatrix4(_:)
func GLKQuaternionMakeWithMatrix4(matrix GLKMatrix4) GLKQuaternion {
	result, callErr := TryGLKQuaternionMakeWithMatrix4(matrix)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gLKQuaternionRotateVector3Array func(quaternion GLKQuaternion, vectors *GLKVector3, vectorCount uintptr)
var _gLKQuaternionRotateVector3ArrayErr error

// TryGLKQuaternionRotateVector3Array is like [GLKQuaternionRotateVector3Array] but returns an error
// instead of panicking if GLKQuaternionRotateVector3Array is unavailable at run time.
func TryGLKQuaternionRotateVector3Array(quaternion GLKQuaternion, vectors *GLKVector3, vectorCount uintptr) error {
	if _gLKQuaternionRotateVector3Array == nil {
		return symbolCallError("GLKQuaternionRotateVector3Array", "10.8", _gLKQuaternionRotateVector3ArrayErr)
	}
	_gLKQuaternionRotateVector3Array(quaternion, vectors, vectorCount)
	return nil
}

// GLKQuaternionRotateVector3Array applies a quaternion rotation to an array of vectors.
//
// It panics if GLKQuaternionRotateVector3Array is unavailable at run time;
// use [TryGLKQuaternionRotateVector3Array] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKQuaternionRotateVector3Array(_:_:_:)
func GLKQuaternionRotateVector3Array(quaternion GLKQuaternion, vectors *GLKVector3, vectorCount uintptr) {
	if callErr := TryGLKQuaternionRotateVector3Array(quaternion, vectors, vectorCount); callErr != nil {
		panic(callErr)
	}
}

var _gLKQuaternionRotateVector4Array func(quaternion GLKQuaternion, vectors *GLKVector4, vectorCount uintptr)
var _gLKQuaternionRotateVector4ArrayErr error

// TryGLKQuaternionRotateVector4Array is like [GLKQuaternionRotateVector4Array] but returns an error
// instead of panicking if GLKQuaternionRotateVector4Array is unavailable at run time.
func TryGLKQuaternionRotateVector4Array(quaternion GLKQuaternion, vectors *GLKVector4, vectorCount uintptr) error {
	if _gLKQuaternionRotateVector4Array == nil {
		return symbolCallError("GLKQuaternionRotateVector4Array", "10.8", _gLKQuaternionRotateVector4ArrayErr)
	}
	_gLKQuaternionRotateVector4Array(quaternion, vectors, vectorCount)
	return nil
}

// GLKQuaternionRotateVector4Array applies a quaternion rotation to an array of vectors.
//
// It panics if GLKQuaternionRotateVector4Array is unavailable at run time;
// use [TryGLKQuaternionRotateVector4Array] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKQuaternionRotateVector4Array(_:_:_:)
func GLKQuaternionRotateVector4Array(quaternion GLKQuaternion, vectors *GLKVector4, vectorCount uintptr) {
	if callErr := TryGLKQuaternionRotateVector4Array(quaternion, vectors, vectorCount); callErr != nil {
		panic(callErr)
	}
}

var _gLKQuaternionSlerp func(quaternionStart GLKQuaternion, quaternionEnd GLKQuaternion, t float32) GLKQuaternion
var _gLKQuaternionSlerpErr error

// TryGLKQuaternionSlerp is like [GLKQuaternionSlerp] but returns an error
// instead of panicking if GLKQuaternionSlerp is unavailable at run time.
func TryGLKQuaternionSlerp(quaternionStart GLKQuaternion, quaternionEnd GLKQuaternion, t float32) (GLKQuaternion, error) {
	if _gLKQuaternionSlerp == nil {
		return *new(GLKQuaternion), symbolCallError("GLKQuaternionSlerp", "10.8", _gLKQuaternionSlerpErr)
	}
	return _gLKQuaternionSlerp(quaternionStart, quaternionEnd, t), nil
}

// GLKQuaternionSlerp returns the spherical linear interpolation of two quaternions.
//
// It panics if GLKQuaternionSlerp is unavailable at run time;
// use [TryGLKQuaternionSlerp] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/GLKQuaternionSlerp(_:_:_:)
func GLKQuaternionSlerp(quaternionStart GLKQuaternion, quaternionEnd GLKQuaternion, t float32) GLKQuaternion {
	result, callErr := TryGLKQuaternionSlerp(quaternionStart, quaternionEnd, t)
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
// See: https://developer.apple.com/documentation/GLKit/GLKVertexAttributeParametersFromModelIO(_:)
func GLKVertexAttributeParametersFromModelIO(vertexFormat uint) GLKVertexAttributeParameters {
	result, callErr := TryGLKVertexAttributeParametersFromModelIO(vertexFormat)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromGLKMatrix2 func(matrix GLKMatrix2) *foundation.NSString
var _nSStringFromGLKMatrix2Err error

// TryNSStringFromGLKMatrix2 is like [NSStringFromGLKMatrix2] but returns an error
// instead of panicking if NSStringFromGLKMatrix2 is unavailable at run time.
func TryNSStringFromGLKMatrix2(matrix GLKMatrix2) (*foundation.NSString, error) {
	if _nSStringFromGLKMatrix2 == nil {
		return nil, symbolCallError("NSStringFromGLKMatrix2", "10.8", _nSStringFromGLKMatrix2Err)
	}
	return _nSStringFromGLKMatrix2(matrix), nil
}

// NSStringFromGLKMatrix2 returns a string that represents the contents of a matrix.
//
// It panics if NSStringFromGLKMatrix2 is unavailable at run time;
// use [TryNSStringFromGLKMatrix2] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/NSStringFromGLKMatrix2(_:)
func NSStringFromGLKMatrix2(matrix GLKMatrix2) *foundation.NSString {
	result, callErr := TryNSStringFromGLKMatrix2(matrix)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromGLKMatrix3 func(matrix GLKMatrix3) *foundation.NSString
var _nSStringFromGLKMatrix3Err error

// TryNSStringFromGLKMatrix3 is like [NSStringFromGLKMatrix3] but returns an error
// instead of panicking if NSStringFromGLKMatrix3 is unavailable at run time.
func TryNSStringFromGLKMatrix3(matrix GLKMatrix3) (*foundation.NSString, error) {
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
// See: https://developer.apple.com/documentation/GLKit/NSStringFromGLKMatrix3(_:)
func NSStringFromGLKMatrix3(matrix GLKMatrix3) *foundation.NSString {
	result, callErr := TryNSStringFromGLKMatrix3(matrix)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromGLKMatrix4 func(matrix GLKMatrix4) *foundation.NSString
var _nSStringFromGLKMatrix4Err error

// TryNSStringFromGLKMatrix4 is like [NSStringFromGLKMatrix4] but returns an error
// instead of panicking if NSStringFromGLKMatrix4 is unavailable at run time.
func TryNSStringFromGLKMatrix4(matrix GLKMatrix4) (*foundation.NSString, error) {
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
// See: https://developer.apple.com/documentation/GLKit/NSStringFromGLKMatrix4(_:)
func NSStringFromGLKMatrix4(matrix GLKMatrix4) *foundation.NSString {
	result, callErr := TryNSStringFromGLKMatrix4(matrix)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromGLKQuaternion func(quaternion GLKQuaternion) *foundation.NSString
var _nSStringFromGLKQuaternionErr error

// TryNSStringFromGLKQuaternion is like [NSStringFromGLKQuaternion] but returns an error
// instead of panicking if NSStringFromGLKQuaternion is unavailable at run time.
func TryNSStringFromGLKQuaternion(quaternion GLKQuaternion) (*foundation.NSString, error) {
	if _nSStringFromGLKQuaternion == nil {
		return nil, symbolCallError("NSStringFromGLKQuaternion", "10.8", _nSStringFromGLKQuaternionErr)
	}
	return _nSStringFromGLKQuaternion(quaternion), nil
}

// NSStringFromGLKQuaternion returns a string that represents the contents of a quaternion.
//
// It panics if NSStringFromGLKQuaternion is unavailable at run time;
// use [TryNSStringFromGLKQuaternion] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/NSStringFromGLKQuaternion(_:)
func NSStringFromGLKQuaternion(quaternion GLKQuaternion) *foundation.NSString {
	result, callErr := TryNSStringFromGLKQuaternion(quaternion)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromGLKVector2 func(vector GLKVector2) *foundation.NSString
var _nSStringFromGLKVector2Err error

// TryNSStringFromGLKVector2 is like [NSStringFromGLKVector2] but returns an error
// instead of panicking if NSStringFromGLKVector2 is unavailable at run time.
func TryNSStringFromGLKVector2(vector GLKVector2) (*foundation.NSString, error) {
	if _nSStringFromGLKVector2 == nil {
		return nil, symbolCallError("NSStringFromGLKVector2", "10.8", _nSStringFromGLKVector2Err)
	}
	return _nSStringFromGLKVector2(vector), nil
}

// NSStringFromGLKVector2 returns a string that represents the contents of a vector.
//
// It panics if NSStringFromGLKVector2 is unavailable at run time;
// use [TryNSStringFromGLKVector2] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/NSStringFromGLKVector2(_:)
func NSStringFromGLKVector2(vector GLKVector2) *foundation.NSString {
	result, callErr := TryNSStringFromGLKVector2(vector)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromGLKVector3 func(vector GLKVector3) *foundation.NSString
var _nSStringFromGLKVector3Err error

// TryNSStringFromGLKVector3 is like [NSStringFromGLKVector3] but returns an error
// instead of panicking if NSStringFromGLKVector3 is unavailable at run time.
func TryNSStringFromGLKVector3(vector GLKVector3) (*foundation.NSString, error) {
	if _nSStringFromGLKVector3 == nil {
		return nil, symbolCallError("NSStringFromGLKVector3", "10.8", _nSStringFromGLKVector3Err)
	}
	return _nSStringFromGLKVector3(vector), nil
}

// NSStringFromGLKVector3 returns a string that represents the contents of a vector.
//
// It panics if NSStringFromGLKVector3 is unavailable at run time;
// use [TryNSStringFromGLKVector3] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/NSStringFromGLKVector3(_:)
func NSStringFromGLKVector3(vector GLKVector3) *foundation.NSString {
	result, callErr := TryNSStringFromGLKVector3(vector)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSStringFromGLKVector4 func(vector GLKVector4) *foundation.NSString
var _nSStringFromGLKVector4Err error

// TryNSStringFromGLKVector4 is like [NSStringFromGLKVector4] but returns an error
// instead of panicking if NSStringFromGLKVector4 is unavailable at run time.
func TryNSStringFromGLKVector4(vector GLKVector4) (*foundation.NSString, error) {
	if _nSStringFromGLKVector4 == nil {
		return nil, symbolCallError("NSStringFromGLKVector4", "10.8", _nSStringFromGLKVector4Err)
	}
	return _nSStringFromGLKVector4(vector), nil
}

// NSStringFromGLKVector4 returns a string that represents the contents of a vector.
//
// It panics if NSStringFromGLKVector4 is unavailable at run time;
// use [TryNSStringFromGLKVector4] to get an error instead.
//
// See: https://developer.apple.com/documentation/GLKit/NSStringFromGLKVector4(_:)
func NSStringFromGLKVector4(vector GLKVector4) *foundation.NSString {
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
	registerFunc(&_gLKMathProject, &_gLKMathProjectErr, frameworkHandle, "GLKMathProject", "10.8")
	registerFunc(&_gLKMathUnproject, &_gLKMathUnprojectErr, frameworkHandle, "GLKMathUnproject", "10.8")
	registerFunc(&_gLKMatrix3Invert, &_gLKMatrix3InvertErr, frameworkHandle, "GLKMatrix3Invert", "10.8")
	registerFunc(&_gLKMatrix3InvertAndTranspose, &_gLKMatrix3InvertAndTransposeErr, frameworkHandle, "GLKMatrix3InvertAndTranspose", "10.8")
	registerFunc(&_gLKMatrix4Invert, &_gLKMatrix4InvertErr, frameworkHandle, "GLKMatrix4Invert", "10.8")
	registerFunc(&_gLKMatrix4InvertAndTranspose, &_gLKMatrix4InvertAndTransposeErr, frameworkHandle, "GLKMatrix4InvertAndTranspose", "10.8")
	registerFunc(&_gLKMatrixStackCreate, &_gLKMatrixStackCreateErr, frameworkHandle, "GLKMatrixStackCreate", "10.8")
	registerFunc(&_gLKMatrixStackGetMatrix2, &_gLKMatrixStackGetMatrix2Err, frameworkHandle, "GLKMatrixStackGetMatrix2", "10.8")
	registerFunc(&_gLKMatrixStackGetMatrix3, &_gLKMatrixStackGetMatrix3Err, frameworkHandle, "GLKMatrixStackGetMatrix3", "10.8")
	registerFunc(&_gLKMatrixStackGetMatrix3Inverse, &_gLKMatrixStackGetMatrix3InverseErr, frameworkHandle, "GLKMatrixStackGetMatrix3Inverse", "10.8")
	registerFunc(&_gLKMatrixStackGetMatrix3InverseTranspose, &_gLKMatrixStackGetMatrix3InverseTransposeErr, frameworkHandle, "GLKMatrixStackGetMatrix3InverseTranspose", "10.8")
	registerFunc(&_gLKMatrixStackGetMatrix4, &_gLKMatrixStackGetMatrix4Err, frameworkHandle, "GLKMatrixStackGetMatrix4", "10.8")
	registerFunc(&_gLKMatrixStackGetMatrix4Inverse, &_gLKMatrixStackGetMatrix4InverseErr, frameworkHandle, "GLKMatrixStackGetMatrix4Inverse", "10.8")
	registerFunc(&_gLKMatrixStackGetMatrix4InverseTranspose, &_gLKMatrixStackGetMatrix4InverseTransposeErr, frameworkHandle, "GLKMatrixStackGetMatrix4InverseTranspose", "10.8")
	registerFunc(&_gLKMatrixStackGetTypeID, &_gLKMatrixStackGetTypeIDErr, frameworkHandle, "GLKMatrixStackGetTypeID", "10.8")
	registerFunc(&_gLKMatrixStackLoadMatrix4, &_gLKMatrixStackLoadMatrix4Err, frameworkHandle, "GLKMatrixStackLoadMatrix4", "10.8")
	registerFunc(&_gLKMatrixStackMultiplyMatrix4, &_gLKMatrixStackMultiplyMatrix4Err, frameworkHandle, "GLKMatrixStackMultiplyMatrix4", "10.8")
	registerFunc(&_gLKMatrixStackMultiplyMatrixStack, &_gLKMatrixStackMultiplyMatrixStackErr, frameworkHandle, "GLKMatrixStackMultiplyMatrixStack", "10.8")
	registerFunc(&_gLKMatrixStackPop, &_gLKMatrixStackPopErr, frameworkHandle, "GLKMatrixStackPop", "10.8")
	registerFunc(&_gLKMatrixStackPush, &_gLKMatrixStackPushErr, frameworkHandle, "GLKMatrixStackPush", "10.8")
	registerFunc(&_gLKMatrixStackRotate, &_gLKMatrixStackRotateErr, frameworkHandle, "GLKMatrixStackRotate", "10.8")
	registerFunc(&_gLKMatrixStackRotateWithVector3, &_gLKMatrixStackRotateWithVector3Err, frameworkHandle, "GLKMatrixStackRotateWithVector3", "10.8")
	registerFunc(&_gLKMatrixStackRotateWithVector4, &_gLKMatrixStackRotateWithVector4Err, frameworkHandle, "GLKMatrixStackRotateWithVector4", "10.8")
	registerFunc(&_gLKMatrixStackRotateX, &_gLKMatrixStackRotateXErr, frameworkHandle, "GLKMatrixStackRotateX", "10.8")
	registerFunc(&_gLKMatrixStackRotateY, &_gLKMatrixStackRotateYErr, frameworkHandle, "GLKMatrixStackRotateY", "10.8")
	registerFunc(&_gLKMatrixStackRotateZ, &_gLKMatrixStackRotateZErr, frameworkHandle, "GLKMatrixStackRotateZ", "10.8")
	registerFunc(&_gLKMatrixStackScale, &_gLKMatrixStackScaleErr, frameworkHandle, "GLKMatrixStackScale", "10.8")
	registerFunc(&_gLKMatrixStackScaleWithVector3, &_gLKMatrixStackScaleWithVector3Err, frameworkHandle, "GLKMatrixStackScaleWithVector3", "10.8")
	registerFunc(&_gLKMatrixStackScaleWithVector4, &_gLKMatrixStackScaleWithVector4Err, frameworkHandle, "GLKMatrixStackScaleWithVector4", "10.8")
	registerFunc(&_gLKMatrixStackSize, &_gLKMatrixStackSizeErr, frameworkHandle, "GLKMatrixStackSize", "10.8")
	registerFunc(&_gLKMatrixStackTranslate, &_gLKMatrixStackTranslateErr, frameworkHandle, "GLKMatrixStackTranslate", "10.8")
	registerFunc(&_gLKMatrixStackTranslateWithVector3, &_gLKMatrixStackTranslateWithVector3Err, frameworkHandle, "GLKMatrixStackTranslateWithVector3", "10.8")
	registerFunc(&_gLKMatrixStackTranslateWithVector4, &_gLKMatrixStackTranslateWithVector4Err, frameworkHandle, "GLKMatrixStackTranslateWithVector4", "10.8")
	registerFunc(&_gLKQuaternionAngle, &_gLKQuaternionAngleErr, frameworkHandle, "GLKQuaternionAngle", "10.8")
	registerFunc(&_gLKQuaternionAxis, &_gLKQuaternionAxisErr, frameworkHandle, "GLKQuaternionAxis", "10.8")
	registerFunc(&_gLKQuaternionMakeWithMatrix3, &_gLKQuaternionMakeWithMatrix3Err, frameworkHandle, "GLKQuaternionMakeWithMatrix3", "10.8")
	registerFunc(&_gLKQuaternionMakeWithMatrix4, &_gLKQuaternionMakeWithMatrix4Err, frameworkHandle, "GLKQuaternionMakeWithMatrix4", "10.8")
	registerFunc(&_gLKQuaternionRotateVector3Array, &_gLKQuaternionRotateVector3ArrayErr, frameworkHandle, "GLKQuaternionRotateVector3Array", "10.8")
	registerFunc(&_gLKQuaternionRotateVector4Array, &_gLKQuaternionRotateVector4ArrayErr, frameworkHandle, "GLKQuaternionRotateVector4Array", "10.8")
	registerFunc(&_gLKQuaternionSlerp, &_gLKQuaternionSlerpErr, frameworkHandle, "GLKQuaternionSlerp", "10.8")
	registerFunc(&_gLKVertexAttributeParametersFromModelIO, &_gLKVertexAttributeParametersFromModelIOErr, frameworkHandle, "GLKVertexAttributeParametersFromModelIO", "10.8")
	registerFunc(&_nSStringFromGLKMatrix2, &_nSStringFromGLKMatrix2Err, frameworkHandle, "NSStringFromGLKMatrix2", "10.8")
	registerFunc(&_nSStringFromGLKMatrix3, &_nSStringFromGLKMatrix3Err, frameworkHandle, "NSStringFromGLKMatrix3", "10.8")
	registerFunc(&_nSStringFromGLKMatrix4, &_nSStringFromGLKMatrix4Err, frameworkHandle, "NSStringFromGLKMatrix4", "10.8")
	registerFunc(&_nSStringFromGLKQuaternion, &_nSStringFromGLKQuaternionErr, frameworkHandle, "NSStringFromGLKQuaternion", "10.8")
	registerFunc(&_nSStringFromGLKVector2, &_nSStringFromGLKVector2Err, frameworkHandle, "NSStringFromGLKVector2", "10.8")
	registerFunc(&_nSStringFromGLKVector3, &_nSStringFromGLKVector3Err, frameworkHandle, "NSStringFromGLKVector3", "10.8")
	registerFunc(&_nSStringFromGLKVector4, &_nSStringFromGLKVector4Err, frameworkHandle, "NSStringFromGLKVector4", "10.8")
}
