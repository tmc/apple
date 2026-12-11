// Code generated from Apple documentation for MetalPerformanceShaders. DO NOT EDIT.

package metalperformanceshaders

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/internal/appleffi"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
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
		return fmt.Sprintf("MetalPerformanceShaders: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("MetalPerformanceShaders: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("MetalPerformanceShaders: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("MetalPerformanceShaders: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in MetalPerformanceShaders, whether or not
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
		return 0, fmt.Errorf("MetalPerformanceShaders: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the MetalPerformanceShaders C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the MetalPerformanceShaders C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the MetalPerformanceShaders symbol name into fptr, which must be a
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
			err = fmt.Errorf("MetalPerformanceShaders: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _mPSGetImageType func(image MPSImage) MPSImageType
var _mPSGetImageTypeErr error

// TryMPSGetImageType is like [MPSGetImageType] but returns an error
// instead of panicking if MPSGetImageType is unavailable at run time.
func TryMPSGetImageType(image MPSImage) (MPSImageType, error) {
	if _mPSGetImageType == nil {
		return *new(MPSImageType), symbolCallError("MPSGetImageType", "", _mPSGetImageTypeErr)
	}
	return _mPSGetImageType(image), nil
}

// MPSGetImageType.
//
// It panics if MPSGetImageType is unavailable at run time;
// use [TryMPSGetImageType] to get an error instead.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSGetImageType(_:)
func MPSGetImageType(image MPSImage) MPSImageType {
	result, callErr := TryMPSGetImageType(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mPSGetPreferredDevice func(options MPSDeviceOptions) unsafe.Pointer
var _mPSGetPreferredDeviceErr error

// TryMPSGetPreferredDevice is like [MPSGetPreferredDevice] but returns an error
// instead of panicking if MPSGetPreferredDevice is unavailable at run time.
func TryMPSGetPreferredDevice(options MPSDeviceOptions) (metal.MTLDeviceObject, error) {
	if _mPSGetPreferredDevice == nil {
		return metal.MTLDeviceObject{}, symbolCallError("MPSGetPreferredDevice", "10.14.4", _mPSGetPreferredDeviceErr)
	}
	rv := _mPSGetPreferredDevice(options)
	return metal.MTLDeviceObjectFromID(objc.IDFrom(rv)), nil
}

// MPSGetPreferredDevice.
//
// It panics if MPSGetPreferredDevice is unavailable at run time;
// use [TryMPSGetPreferredDevice] to get an error instead.
//
// Introduced in macOS 10.14.4.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSGetPreferredDevice(_:)
func MPSGetPreferredDevice(options MPSDeviceOptions) metal.MTLDeviceObject {
	result, callErr := TryMPSGetPreferredDevice(options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mPSHintTemporaryMemoryHighWaterMark func(cmdBuf metal.MTLCommandBufferObject, bytes uint)
var _mPSHintTemporaryMemoryHighWaterMarkErr error

// TryMPSHintTemporaryMemoryHighWaterMark is like [MPSHintTemporaryMemoryHighWaterMark] but returns an error
// instead of panicking if MPSHintTemporaryMemoryHighWaterMark is unavailable at run time.
func TryMPSHintTemporaryMemoryHighWaterMark(cmdBuf metal.MTLCommandBufferObject, bytes uint) error {
	if _mPSHintTemporaryMemoryHighWaterMark == nil {
		return symbolCallError("MPSHintTemporaryMemoryHighWaterMark", "", _mPSHintTemporaryMemoryHighWaterMarkErr)
	}
	_mPSHintTemporaryMemoryHighWaterMark(cmdBuf, bytes)
	return nil
}

// MPSHintTemporaryMemoryHighWaterMark triggers Metal Performance Shaders to prefetch a Metal heap of the indicated size into its internal cache.
//
// It panics if MPSHintTemporaryMemoryHighWaterMark is unavailable at run time;
// use [TryMPSHintTemporaryMemoryHighWaterMark] to get an error instead.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSHintTemporaryMemoryHighWaterMark(_:_:)
func MPSHintTemporaryMemoryHighWaterMark(cmdBuf metal.MTLCommandBufferObject, bytes uint) {
	if callErr := TryMPSHintTemporaryMemoryHighWaterMark(cmdBuf, bytes); callErr != nil {
		panic(callErr)
	}
}

var _mPSImageBatchIncrementReadCountSymbol uintptr
var _mPSImageBatchIncrementReadCountErr error

// TryMPSImageBatchIncrementReadCount is like [MPSImageBatchIncrementReadCount] but returns an error
// instead of panicking if MPSImageBatchIncrementReadCount is unavailable at run time.
func TryMPSImageBatchIncrementReadCount(batch *MPSImageBatch, amount int) (uint, error) {
	if _mPSImageBatchIncrementReadCountSymbol == 0 {
		return 0, symbolCallError("MPSImageBatchIncrementReadCount", "10.13.4", _mPSImageBatchIncrementReadCountErr)
	}
	_r1 := appleffi.Call2(_mPSImageBatchIncrementReadCountSymbol, uintptr(unsafe.Pointer(batch)), uintptr(amount))
	return uint(_r1), nil
}

// MPSImageBatchIncrementReadCount increments or decrements the read count of an image batch by a specified amount.
//
// It panics if MPSImageBatchIncrementReadCount is unavailable at run time;
// use [TryMPSImageBatchIncrementReadCount] to get an error instead.
//
// Introduced in macOS 10.13.4.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSImageBatchIncrementReadCount(_:_:)
func MPSImageBatchIncrementReadCount(batch *MPSImageBatch, amount int) uint {
	result, callErr := TryMPSImageBatchIncrementReadCount(batch, amount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mPSImageBatchIterate func(batch *MPSImageBatch, iteratorBlock func(*MPSImage, uint) int) int
var _mPSImageBatchIterateErr error

// TryMPSImageBatchIterate is like [MPSImageBatchIterate] but returns an error
// instead of panicking if MPSImageBatchIterate is unavailable at run time.
func TryMPSImageBatchIterate(batch *MPSImageBatch, iteratorBlock func(*MPSImage, uint) int) (int, error) {
	if _mPSImageBatchIterate == nil {
		return 0, symbolCallError("MPSImageBatchIterate", "10.15", _mPSImageBatchIterateErr)
	}
	return _mPSImageBatchIterate(batch, iteratorBlock), nil
}

// MPSImageBatchIterate executes a callback block once for each unique image in a batch.
//
// It panics if MPSImageBatchIterate is unavailable at run time;
// use [TryMPSImageBatchIterate] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSImageBatchIterate(_:_:)
func MPSImageBatchIterate(batch *MPSImageBatch, iteratorBlock func(*MPSImage, uint) int) int {
	result, callErr := TryMPSImageBatchIterate(batch, iteratorBlock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mPSImageBatchResourceSizeSymbol uintptr
var _mPSImageBatchResourceSizeErr error

// TryMPSImageBatchResourceSize is like [MPSImageBatchResourceSize] but returns an error
// instead of panicking if MPSImageBatchResourceSize is unavailable at run time.
func TryMPSImageBatchResourceSize(batch *MPSImageBatch) (uint, error) {
	if _mPSImageBatchResourceSizeSymbol == 0 {
		return 0, symbolCallError("MPSImageBatchResourceSize", "10.14", _mPSImageBatchResourceSizeErr)
	}
	_r1 := appleffi.Call1(_mPSImageBatchResourceSizeSymbol, uintptr(unsafe.Pointer(batch)))
	return uint(_r1), nil
}

// MPSImageBatchResourceSize returns the number of bytes used to allocate the specified image batch.
//
// It panics if MPSImageBatchResourceSize is unavailable at run time;
// use [TryMPSImageBatchResourceSize] to get an error instead.
//
// Introduced in macOS 10.14.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSImageBatchResourceSize(_:)
func MPSImageBatchResourceSize(batch *MPSImageBatch) uint {
	result, callErr := TryMPSImageBatchResourceSize(batch)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mPSImageBatchSynchronize func(batch *MPSImageBatch, cmdBuf metal.MTLCommandBufferObject)
var _mPSImageBatchSynchronizeErr error

// TryMPSImageBatchSynchronize is like [MPSImageBatchSynchronize] but returns an error
// instead of panicking if MPSImageBatchSynchronize is unavailable at run time.
func TryMPSImageBatchSynchronize(batch *MPSImageBatch, cmdBuf metal.MTLCommandBufferObject) error {
	if _mPSImageBatchSynchronize == nil {
		return symbolCallError("MPSImageBatchSynchronize", "10.13.4", _mPSImageBatchSynchronizeErr)
	}
	_mPSImageBatchSynchronize(batch, cmdBuf)
	return nil
}

// MPSImageBatchSynchronize removes any copy of the specified image batch from the device’s caches, and, if needed, invalidates any CPU caches.
//
// It panics if MPSImageBatchSynchronize is unavailable at run time;
// use [TryMPSImageBatchSynchronize] to get an error instead.
//
// Introduced in macOS 10.13.4.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSImageBatchSynchronize(_:_:)
func MPSImageBatchSynchronize(batch *MPSImageBatch, cmdBuf metal.MTLCommandBufferObject) {
	if callErr := TryMPSImageBatchSynchronize(batch, cmdBuf); callErr != nil {
		panic(callErr)
	}
}

var _mPSSetHeapCacheDuration func(cmdBuf metal.MTLCommandBufferObject, seconds float64)
var _mPSSetHeapCacheDurationErr error

// TryMPSSetHeapCacheDuration is like [MPSSetHeapCacheDuration] but returns an error
// instead of panicking if MPSSetHeapCacheDuration is unavailable at run time.
func TryMPSSetHeapCacheDuration(cmdBuf metal.MTLCommandBufferObject, seconds float64) error {
	if _mPSSetHeapCacheDuration == nil {
		return symbolCallError("MPSSetHeapCacheDuration", "", _mPSSetHeapCacheDurationErr)
	}
	_mPSSetHeapCacheDuration(cmdBuf, seconds)
	return nil
}

// MPSSetHeapCacheDuration sets the timeout after which unused cached Metal heaps are released.
//
// It panics if MPSSetHeapCacheDuration is unavailable at run time;
// use [TryMPSSetHeapCacheDuration] to get an error instead.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSSetHeapCacheDuration(_:_:)
func MPSSetHeapCacheDuration(cmdBuf metal.MTLCommandBufferObject, seconds float64) {
	if callErr := TryMPSSetHeapCacheDuration(cmdBuf, seconds); callErr != nil {
		panic(callErr)
	}
}

var _mPSStateBatchIncrementReadCountSymbol uintptr
var _mPSStateBatchIncrementReadCountErr error

// TryMPSStateBatchIncrementReadCount is like [MPSStateBatchIncrementReadCount] but returns an error
// instead of panicking if MPSStateBatchIncrementReadCount is unavailable at run time.
func TryMPSStateBatchIncrementReadCount(batch *MPSStateBatch, amount int) (uint, error) {
	if _mPSStateBatchIncrementReadCountSymbol == 0 {
		return 0, symbolCallError("MPSStateBatchIncrementReadCount", "10.13.4", _mPSStateBatchIncrementReadCountErr)
	}
	_r1 := appleffi.Call2(_mPSStateBatchIncrementReadCountSymbol, uintptr(unsafe.Pointer(batch)), uintptr(amount))
	return uint(_r1), nil
}

// MPSStateBatchIncrementReadCount increments or decrements the read count of a state batch by a specified amount.
//
// It panics if MPSStateBatchIncrementReadCount is unavailable at run time;
// use [TryMPSStateBatchIncrementReadCount] to get an error instead.
//
// Introduced in macOS 10.13.4.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSStateBatchIncrementReadCount(_:_:)
func MPSStateBatchIncrementReadCount(batch *MPSStateBatch, amount int) uint {
	result, callErr := TryMPSStateBatchIncrementReadCount(batch, amount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mPSStateBatchResourceSizeSymbol uintptr
var _mPSStateBatchResourceSizeErr error

// TryMPSStateBatchResourceSize is like [MPSStateBatchResourceSize] but returns an error
// instead of panicking if MPSStateBatchResourceSize is unavailable at run time.
func TryMPSStateBatchResourceSize(batch *MPSStateBatch) (uint, error) {
	if _mPSStateBatchResourceSizeSymbol == 0 {
		return 0, symbolCallError("MPSStateBatchResourceSize", "10.14", _mPSStateBatchResourceSizeErr)
	}
	_r1 := appleffi.Call1(_mPSStateBatchResourceSizeSymbol, uintptr(unsafe.Pointer(batch)))
	return uint(_r1), nil
}

// MPSStateBatchResourceSize returns the number of bytes used to allocate the specified state batch.
//
// It panics if MPSStateBatchResourceSize is unavailable at run time;
// use [TryMPSStateBatchResourceSize] to get an error instead.
//
// Introduced in macOS 10.14.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSStateBatchResourceSize(_:)
func MPSStateBatchResourceSize(batch *MPSStateBatch) uint {
	result, callErr := TryMPSStateBatchResourceSize(batch)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mPSStateBatchSynchronize func(batch *MPSStateBatch, cmdBuf metal.MTLCommandBufferObject)
var _mPSStateBatchSynchronizeErr error

// TryMPSStateBatchSynchronize is like [MPSStateBatchSynchronize] but returns an error
// instead of panicking if MPSStateBatchSynchronize is unavailable at run time.
func TryMPSStateBatchSynchronize(batch *MPSStateBatch, cmdBuf metal.MTLCommandBufferObject) error {
	if _mPSStateBatchSynchronize == nil {
		return symbolCallError("MPSStateBatchSynchronize", "10.13.4", _mPSStateBatchSynchronizeErr)
	}
	_mPSStateBatchSynchronize(batch, cmdBuf)
	return nil
}

// MPSStateBatchSynchronize removes any copy of the specified state batch from the device’s caches, and, if needed, invalidates any CPU caches.
//
// It panics if MPSStateBatchSynchronize is unavailable at run time;
// use [TryMPSStateBatchSynchronize] to get an error instead.
//
// Introduced in macOS 10.13.4.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSStateBatchSynchronize(_:_:)
func MPSStateBatchSynchronize(batch *MPSStateBatch, cmdBuf metal.MTLCommandBufferObject) {
	if callErr := TryMPSStateBatchSynchronize(batch, cmdBuf); callErr != nil {
		panic(callErr)
	}
}

var _mPSSupportsMTLDevice func(device metal.MTLDeviceObject) bool
var _mPSSupportsMTLDeviceErr error

// TryMPSSupportsMTLDevice is like [MPSSupportsMTLDevice] but returns an error
// instead of panicking if MPSSupportsMTLDevice is unavailable at run time.
func TryMPSSupportsMTLDevice(device metal.MTLDeviceObject) (bool, error) {
	if _mPSSupportsMTLDevice == nil {
		return false, symbolCallError("MPSSupportsMTLDevice", "10.13", _mPSSupportsMTLDeviceErr)
	}
	return _mPSSupportsMTLDevice(device), nil
}

// MPSSupportsMTLDevice determines whether the Metal Performance Shaders framework supports a Metal device.
//
// It panics if MPSSupportsMTLDevice is unavailable at run time;
// use [TryMPSSupportsMTLDevice] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSSupportsMTLDevice(_:)
func MPSSupportsMTLDevice(device metal.MTLDeviceObject) bool {
	result, callErr := TryMPSSupportsMTLDevice(device)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_mPSGetImageType, &_mPSGetImageTypeErr, frameworkHandle, "MPSGetImageType", "")
	registerFunc(&_mPSGetPreferredDevice, &_mPSGetPreferredDeviceErr, frameworkHandle, "MPSGetPreferredDevice", "10.14.4")
	registerFunc(&_mPSHintTemporaryMemoryHighWaterMark, &_mPSHintTemporaryMemoryHighWaterMarkErr, frameworkHandle, "MPSHintTemporaryMemoryHighWaterMark", "")
	registerSymbol(&_mPSImageBatchIncrementReadCountSymbol, &_mPSImageBatchIncrementReadCountErr, frameworkHandle, "MPSImageBatchIncrementReadCount", "10.13.4")
	registerFunc(&_mPSImageBatchIterate, &_mPSImageBatchIterateErr, frameworkHandle, "MPSImageBatchIterate", "10.15")
	registerSymbol(&_mPSImageBatchResourceSizeSymbol, &_mPSImageBatchResourceSizeErr, frameworkHandle, "MPSImageBatchResourceSize", "10.14")
	registerFunc(&_mPSImageBatchSynchronize, &_mPSImageBatchSynchronizeErr, frameworkHandle, "MPSImageBatchSynchronize", "10.13.4")
	registerFunc(&_mPSSetHeapCacheDuration, &_mPSSetHeapCacheDurationErr, frameworkHandle, "MPSSetHeapCacheDuration", "")
	registerSymbol(&_mPSStateBatchIncrementReadCountSymbol, &_mPSStateBatchIncrementReadCountErr, frameworkHandle, "MPSStateBatchIncrementReadCount", "10.13.4")
	registerSymbol(&_mPSStateBatchResourceSizeSymbol, &_mPSStateBatchResourceSizeErr, frameworkHandle, "MPSStateBatchResourceSize", "10.14")
	registerFunc(&_mPSStateBatchSynchronize, &_mPSStateBatchSynchronizeErr, frameworkHandle, "MPSStateBatchSynchronize", "10.13.4")
	registerFunc(&_mPSSupportsMTLDevice, &_mPSSupportsMTLDeviceErr, frameworkHandle, "MPSSupportsMTLDevice", "10.13")
}
