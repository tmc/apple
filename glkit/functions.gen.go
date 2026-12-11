// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"fmt"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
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
// Introduced in macOS 10.8.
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
// Introduced in macOS 10.8.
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
// Introduced in macOS 10.8.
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
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackRotate(_:_:_:_:_:)
func GLKMatrixStackRotate(stack GLKMatrixStackRef, radians float32, x float32, y float32, z float32) {
	if callErr := TryGLKMatrixStackRotate(stack, radians, x, y, z); callErr != nil {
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
// Introduced in macOS 10.8.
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
// Introduced in macOS 10.8.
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
// Introduced in macOS 10.8.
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
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackScale(_:_:_:_:)
func GLKMatrixStackScale(stack GLKMatrixStackRef, sx float32, sy float32, sz float32) {
	if callErr := TryGLKMatrixStackScale(stack, sx, sy, sz); callErr != nil {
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
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStackTranslate(_:_:_:_:)
func GLKMatrixStackTranslate(stack GLKMatrixStackRef, tx float32, ty float32, tz float32) {
	if callErr := TryGLKMatrixStackTranslate(stack, tx, ty, tz); callErr != nil {
		panic(callErr)
	}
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

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_gLKMatrixStackCreate, &_gLKMatrixStackCreateErr, frameworkHandle, "GLKMatrixStackCreate", "10.8")
	registerSymbol(&_gLKMatrixStackGetTypeIDSymbol, &_gLKMatrixStackGetTypeIDErr, frameworkHandle, "GLKMatrixStackGetTypeID", "10.8")
	registerFunc(&_gLKMatrixStackMultiplyMatrixStack, &_gLKMatrixStackMultiplyMatrixStackErr, frameworkHandle, "GLKMatrixStackMultiplyMatrixStack", "10.8")
	registerFunc(&_gLKMatrixStackPop, &_gLKMatrixStackPopErr, frameworkHandle, "GLKMatrixStackPop", "10.8")
	registerFunc(&_gLKMatrixStackPush, &_gLKMatrixStackPushErr, frameworkHandle, "GLKMatrixStackPush", "10.8")
	registerFunc(&_gLKMatrixStackRotate, &_gLKMatrixStackRotateErr, frameworkHandle, "GLKMatrixStackRotate", "10.8")
	registerFunc(&_gLKMatrixStackRotateX, &_gLKMatrixStackRotateXErr, frameworkHandle, "GLKMatrixStackRotateX", "10.8")
	registerFunc(&_gLKMatrixStackRotateY, &_gLKMatrixStackRotateYErr, frameworkHandle, "GLKMatrixStackRotateY", "10.8")
	registerFunc(&_gLKMatrixStackRotateZ, &_gLKMatrixStackRotateZErr, frameworkHandle, "GLKMatrixStackRotateZ", "10.8")
	registerFunc(&_gLKMatrixStackScale, &_gLKMatrixStackScaleErr, frameworkHandle, "GLKMatrixStackScale", "10.8")
	registerFunc(&_gLKMatrixStackSize, &_gLKMatrixStackSizeErr, frameworkHandle, "GLKMatrixStackSize", "10.8")
	registerFunc(&_gLKMatrixStackTranslate, &_gLKMatrixStackTranslateErr, frameworkHandle, "GLKMatrixStackTranslate", "10.8")
	registerFunc(&_gLKVertexAttributeParametersFromModelIO, &_gLKVertexAttributeParametersFromModelIOErr, frameworkHandle, "GLKVertexAttributeParametersFromModelIO", "10.8")
}
