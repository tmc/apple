// Code generated from Apple documentation for VideoToolbox. DO NOT EDIT.

package videotoolbox

import (
	"fmt"
	"math"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/internal/appleffi"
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
		return fmt.Sprintf("VideoToolbox: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("VideoToolbox: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("VideoToolbox: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("VideoToolbox: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in VideoToolbox, whether or not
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
		return 0, fmt.Errorf("VideoToolbox: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the VideoToolbox C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the VideoToolbox C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the VideoToolbox symbol name into fptr, which must be a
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
			err = fmt.Errorf("VideoToolbox: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _vTCompressionSessionBeginPassSymbol uintptr
var _vTCompressionSessionBeginPassErr error

// TryVTCompressionSessionBeginPass is like [VTCompressionSessionBeginPass] but returns an error
// instead of panicking if VTCompressionSessionBeginPass is unavailable at run time.
func TryVTCompressionSessionBeginPass(session VTCompressionSessionRef, beginPassFlags VTCompressionSessionOptionFlags, reserved *uint32) (int32, error) {
	if _vTCompressionSessionBeginPassSymbol == 0 {
		return 0, symbolCallError("VTCompressionSessionBeginPass", "10.10", _vTCompressionSessionBeginPassErr)
	}
	_r1 := appleffi.Call3(_vTCompressionSessionBeginPassSymbol, uintptr(session), uintptr(beginPassFlags), uintptr(unsafe.Pointer(reserved)))
	return int32(_r1), nil
}

// VTCompressionSessionBeginPass marks the start of a specific compression pass.
//
// It panics if VTCompressionSessionBeginPass is unavailable at run time;
// use [TryVTCompressionSessionBeginPass] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCompressionSessionBeginPass(_:flags:_:)
func VTCompressionSessionBeginPass(session VTCompressionSessionRef, beginPassFlags VTCompressionSessionOptionFlags, reserved *uint32) int32 {
	result, callErr := TryVTCompressionSessionBeginPass(session, beginPassFlags, reserved)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTCompressionSessionCompleteFrames func(session VTCompressionSessionRef, completeUntilPresentationTimeStamp coremedia.CMTime) int32
var _vTCompressionSessionCompleteFramesErr error

// TryVTCompressionSessionCompleteFrames is like [VTCompressionSessionCompleteFrames] but returns an error
// instead of panicking if VTCompressionSessionCompleteFrames is unavailable at run time.
func TryVTCompressionSessionCompleteFrames(session VTCompressionSessionRef, completeUntilPresentationTimeStamp coremedia.CMTime) (int32, error) {
	if _vTCompressionSessionCompleteFrames == nil {
		return 0, symbolCallError("VTCompressionSessionCompleteFrames", "10.8", _vTCompressionSessionCompleteFramesErr)
	}
	return _vTCompressionSessionCompleteFrames(session, completeUntilPresentationTimeStamp), nil
}

// VTCompressionSessionCompleteFrames forces the compression session to complete the encoding of frames.
//
// It panics if VTCompressionSessionCompleteFrames is unavailable at run time;
// use [TryVTCompressionSessionCompleteFrames] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCompressionSessionCompleteFrames(_:untilPresentationTimeStamp:)
func VTCompressionSessionCompleteFrames(session VTCompressionSessionRef, completeUntilPresentationTimeStamp coremedia.CMTime) int32 {
	result, callErr := TryVTCompressionSessionCompleteFrames(session, completeUntilPresentationTimeStamp)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTCompressionSessionCreate func(allocator corefoundation.CFAllocatorRef, width int32, height int32, codecType uint32, encoderSpecification corefoundation.CFDictionaryRef, sourceImageBufferAttributes corefoundation.CFDictionaryRef, compressedDataAllocator corefoundation.CFAllocatorRef, outputCallback VTCompressionOutputCallback, outputCallbackRefCon unsafe.Pointer, compressionSessionOut *VTCompressionSessionRef) int32
var _vTCompressionSessionCreateErr error

// TryVTCompressionSessionCreate is like [VTCompressionSessionCreate] but returns an error
// instead of panicking if VTCompressionSessionCreate is unavailable at run time.
func TryVTCompressionSessionCreate(allocator corefoundation.CFAllocatorRef, width int32, height int32, codecType uint32, encoderSpecification corefoundation.CFDictionaryRef, sourceImageBufferAttributes corefoundation.CFDictionaryRef, compressedDataAllocator corefoundation.CFAllocatorRef, outputCallback VTCompressionOutputCallback, outputCallbackRefCon unsafe.Pointer, compressionSessionOut *VTCompressionSessionRef) (int32, error) {
	if _vTCompressionSessionCreate == nil {
		return 0, symbolCallError("VTCompressionSessionCreate", "10.8", _vTCompressionSessionCreateErr)
	}
	return _vTCompressionSessionCreate(allocator, width, height, codecType, encoderSpecification, sourceImageBufferAttributes, compressedDataAllocator, outputCallback, outputCallbackRefCon, compressionSessionOut), nil
}

// VTCompressionSessionCreate creates an object that compresses video frames.
//
// It panics if VTCompressionSessionCreate is unavailable at run time;
// use [TryVTCompressionSessionCreate] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCompressionSessionCreate(allocator:width:height:codecType:encoderSpecification:imageBufferAttributes:compressedDataAllocator:outputCallback:refcon:compressionSessionOut:)
func VTCompressionSessionCreate(allocator corefoundation.CFAllocatorRef, width int32, height int32, codecType uint32, encoderSpecification corefoundation.CFDictionaryRef, sourceImageBufferAttributes corefoundation.CFDictionaryRef, compressedDataAllocator corefoundation.CFAllocatorRef, outputCallback VTCompressionOutputCallback, outputCallbackRefCon unsafe.Pointer, compressionSessionOut *VTCompressionSessionRef) int32 {
	result, callErr := TryVTCompressionSessionCreate(allocator, width, height, codecType, encoderSpecification, sourceImageBufferAttributes, compressedDataAllocator, outputCallback, outputCallbackRefCon, compressionSessionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTCompressionSessionEncodeFrame func(session VTCompressionSessionRef, imageBuffer corevideo.CVImageBufferRef, presentationTimeStamp coremedia.CMTime, duration coremedia.CMTime, frameProperties corefoundation.CFDictionaryRef, sourceFrameRefcon unsafe.Pointer, infoFlagsOut *VTEncodeInfoFlags) int32
var _vTCompressionSessionEncodeFrameErr error

// TryVTCompressionSessionEncodeFrame is like [VTCompressionSessionEncodeFrame] but returns an error
// instead of panicking if VTCompressionSessionEncodeFrame is unavailable at run time.
func TryVTCompressionSessionEncodeFrame(session VTCompressionSessionRef, imageBuffer corevideo.CVImageBufferRef, presentationTimeStamp coremedia.CMTime, duration coremedia.CMTime, frameProperties corefoundation.CFDictionaryRef, sourceFrameRefcon unsafe.Pointer, infoFlagsOut *VTEncodeInfoFlags) (int32, error) {
	if _vTCompressionSessionEncodeFrame == nil {
		return 0, symbolCallError("VTCompressionSessionEncodeFrame", "10.8", _vTCompressionSessionEncodeFrameErr)
	}
	return _vTCompressionSessionEncodeFrame(session, imageBuffer, presentationTimeStamp, duration, frameProperties, sourceFrameRefcon, infoFlagsOut), nil
}

// VTCompressionSessionEncodeFrame presents frames to the compression session.
//
// It panics if VTCompressionSessionEncodeFrame is unavailable at run time;
// use [TryVTCompressionSessionEncodeFrame] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCompressionSessionEncodeFrame(_:imageBuffer:presentationTimeStamp:duration:frameProperties:sourceFrameRefcon:infoFlagsOut:)
func VTCompressionSessionEncodeFrame(session VTCompressionSessionRef, imageBuffer corevideo.CVImageBufferRef, presentationTimeStamp coremedia.CMTime, duration coremedia.CMTime, frameProperties corefoundation.CFDictionaryRef, sourceFrameRefcon unsafe.Pointer, infoFlagsOut *VTEncodeInfoFlags) int32 {
	result, callErr := TryVTCompressionSessionEncodeFrame(session, imageBuffer, presentationTimeStamp, duration, frameProperties, sourceFrameRefcon, infoFlagsOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTCompressionSessionEncodeFrameWithOutputHandler func(session VTCompressionSessionRef, imageBuffer corevideo.CVImageBufferRef, presentationTimeStamp coremedia.CMTime, duration coremedia.CMTime, frameProperties corefoundation.CFDictionaryRef, infoFlagsOut *VTEncodeInfoFlags, outputHandler unsafe.Pointer) int32
var _vTCompressionSessionEncodeFrameWithOutputHandlerErr error

// TryVTCompressionSessionEncodeFrameWithOutputHandler is like [VTCompressionSessionEncodeFrameWithOutputHandler] but returns an error
// instead of panicking if VTCompressionSessionEncodeFrameWithOutputHandler is unavailable at run time.
func TryVTCompressionSessionEncodeFrameWithOutputHandler(session VTCompressionSessionRef, imageBuffer corevideo.CVImageBufferRef, presentationTimeStamp coremedia.CMTime, duration coremedia.CMTime, frameProperties corefoundation.CFDictionaryRef, infoFlagsOut *VTEncodeInfoFlags, outputHandler VTCompressionOutputHandler) (int32, error) {
	if _vTCompressionSessionEncodeFrameWithOutputHandler == nil {
		return 0, symbolCallError("VTCompressionSessionEncodeFrameWithOutputHandler", "10.11", _vTCompressionSessionEncodeFrameWithOutputHandlerErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 int32, blockArg1 uint, blockArg2 unsafe.Pointer) {
		outputHandler(blockArg0, blockArg1, blockArg2)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _vTCompressionSessionEncodeFrameWithOutputHandler(session, imageBuffer, presentationTimeStamp, duration, frameProperties, infoFlagsOut, _block0), nil
}

// VTCompressionSessionEncodeFrameWithOutputHandler presents frames to the compression session and invokes the output callback when compression is complete.
//
// It panics if VTCompressionSessionEncodeFrameWithOutputHandler is unavailable at run time;
// use [TryVTCompressionSessionEncodeFrameWithOutputHandler] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCompressionSessionEncodeFrame(_:imageBuffer:presentationTimeStamp:duration:frameProperties:infoFlagsOut:outputHandler:)
func VTCompressionSessionEncodeFrameWithOutputHandler(session VTCompressionSessionRef, imageBuffer corevideo.CVImageBufferRef, presentationTimeStamp coremedia.CMTime, duration coremedia.CMTime, frameProperties corefoundation.CFDictionaryRef, infoFlagsOut *VTEncodeInfoFlags, outputHandler VTCompressionOutputHandler) int32 {
	result, callErr := TryVTCompressionSessionEncodeFrameWithOutputHandler(session, imageBuffer, presentationTimeStamp, duration, frameProperties, infoFlagsOut, outputHandler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTCompressionSessionEncodeMultiImageFrame func(session VTCompressionSessionRef, taggedBufferGroup coremedia.CMTaggedBufferGroupRef, presentationTimeStamp coremedia.CMTime, duration coremedia.CMTime, frameProperties corefoundation.CFDictionaryRef, sourceFrameRefcon unsafe.Pointer, infoFlagsOut *VTEncodeInfoFlags) int32
var _vTCompressionSessionEncodeMultiImageFrameErr error

// TryVTCompressionSessionEncodeMultiImageFrame is like [VTCompressionSessionEncodeMultiImageFrame] but returns an error
// instead of panicking if VTCompressionSessionEncodeMultiImageFrame is unavailable at run time.
func TryVTCompressionSessionEncodeMultiImageFrame(session VTCompressionSessionRef, taggedBufferGroup coremedia.CMTaggedBufferGroupRef, presentationTimeStamp coremedia.CMTime, duration coremedia.CMTime, frameProperties corefoundation.CFDictionaryRef, sourceFrameRefcon unsafe.Pointer, infoFlagsOut *VTEncodeInfoFlags) (int32, error) {
	if _vTCompressionSessionEncodeMultiImageFrame == nil {
		return 0, symbolCallError("VTCompressionSessionEncodeMultiImageFrame", "14.0", _vTCompressionSessionEncodeMultiImageFrameErr)
	}
	return _vTCompressionSessionEncodeMultiImageFrame(session, taggedBufferGroup, presentationTimeStamp, duration, frameProperties, sourceFrameRefcon, infoFlagsOut), nil
}

// VTCompressionSessionEncodeMultiImageFrame passes a multi-image frame to a compression session for encoding.
//
// It panics if VTCompressionSessionEncodeMultiImageFrame is unavailable at run time;
// use [TryVTCompressionSessionEncodeMultiImageFrame] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCompressionSessionEncodeMultiImageFrame
func VTCompressionSessionEncodeMultiImageFrame(session VTCompressionSessionRef, taggedBufferGroup coremedia.CMTaggedBufferGroupRef, presentationTimeStamp coremedia.CMTime, duration coremedia.CMTime, frameProperties corefoundation.CFDictionaryRef, sourceFrameRefcon unsafe.Pointer, infoFlagsOut *VTEncodeInfoFlags) int32 {
	result, callErr := TryVTCompressionSessionEncodeMultiImageFrame(session, taggedBufferGroup, presentationTimeStamp, duration, frameProperties, sourceFrameRefcon, infoFlagsOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTCompressionSessionEncodeMultiImageFrameWithOutputHandler func(session VTCompressionSessionRef, taggedBufferGroup coremedia.CMTaggedBufferGroupRef, presentationTimeStamp coremedia.CMTime, duration coremedia.CMTime, frameProperties corefoundation.CFDictionaryRef, infoFlagsOut *VTEncodeInfoFlags, outputHandler unsafe.Pointer) int32
var _vTCompressionSessionEncodeMultiImageFrameWithOutputHandlerErr error

// TryVTCompressionSessionEncodeMultiImageFrameWithOutputHandler is like [VTCompressionSessionEncodeMultiImageFrameWithOutputHandler] but returns an error
// instead of panicking if VTCompressionSessionEncodeMultiImageFrameWithOutputHandler is unavailable at run time.
func TryVTCompressionSessionEncodeMultiImageFrameWithOutputHandler(session VTCompressionSessionRef, taggedBufferGroup coremedia.CMTaggedBufferGroupRef, presentationTimeStamp coremedia.CMTime, duration coremedia.CMTime, frameProperties corefoundation.CFDictionaryRef, infoFlagsOut *VTEncodeInfoFlags, outputHandler VTCompressionOutputHandler) (int32, error) {
	if _vTCompressionSessionEncodeMultiImageFrameWithOutputHandler == nil {
		return 0, symbolCallError("VTCompressionSessionEncodeMultiImageFrameWithOutputHandler", "14.0", _vTCompressionSessionEncodeMultiImageFrameWithOutputHandlerErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 int32, blockArg1 uint, blockArg2 unsafe.Pointer) {
		outputHandler(blockArg0, blockArg1, blockArg2)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _vTCompressionSessionEncodeMultiImageFrameWithOutputHandler(session, taggedBufferGroup, presentationTimeStamp, duration, frameProperties, infoFlagsOut, _block0), nil
}

// VTCompressionSessionEncodeMultiImageFrameWithOutputHandler passes a multi-image frame to a compression session for encoding and provides a callback to handle the output.
//
// It panics if VTCompressionSessionEncodeMultiImageFrameWithOutputHandler is unavailable at run time;
// use [TryVTCompressionSessionEncodeMultiImageFrameWithOutputHandler] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCompressionSessionEncodeMultiImageFrameWithOutputHandler
func VTCompressionSessionEncodeMultiImageFrameWithOutputHandler(session VTCompressionSessionRef, taggedBufferGroup coremedia.CMTaggedBufferGroupRef, presentationTimeStamp coremedia.CMTime, duration coremedia.CMTime, frameProperties corefoundation.CFDictionaryRef, infoFlagsOut *VTEncodeInfoFlags, outputHandler VTCompressionOutputHandler) int32 {
	result, callErr := TryVTCompressionSessionEncodeMultiImageFrameWithOutputHandler(session, taggedBufferGroup, presentationTimeStamp, duration, frameProperties, infoFlagsOut, outputHandler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTCompressionSessionEndPassSymbol uintptr
var _vTCompressionSessionEndPassErr error

// TryVTCompressionSessionEndPass is like [VTCompressionSessionEndPass] but returns an error
// instead of panicking if VTCompressionSessionEndPass is unavailable at run time.
func TryVTCompressionSessionEndPass(session VTCompressionSessionRef, furtherPassesRequestedOut *bool, reserved *uint32) (int32, error) {
	if _vTCompressionSessionEndPassSymbol == 0 {
		return 0, symbolCallError("VTCompressionSessionEndPass", "10.10", _vTCompressionSessionEndPassErr)
	}
	_r1 := appleffi.Call3(_vTCompressionSessionEndPassSymbol, uintptr(session), uintptr(unsafe.Pointer(furtherPassesRequestedOut)), uintptr(unsafe.Pointer(reserved)))
	return int32(_r1), nil
}

// VTCompressionSessionEndPass marks the end of a compression pass.
//
// It panics if VTCompressionSessionEndPass is unavailable at run time;
// use [TryVTCompressionSessionEndPass] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCompressionSessionEndPass(_:furtherPassesRequestedOut:_:)
func VTCompressionSessionEndPass(session VTCompressionSessionRef, furtherPassesRequestedOut *bool, reserved *uint32) int32 {
	result, callErr := TryVTCompressionSessionEndPass(session, furtherPassesRequestedOut, reserved)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTCompressionSessionGetPixelBufferPoolSymbol uintptr
var _vTCompressionSessionGetPixelBufferPoolErr error

// TryVTCompressionSessionGetPixelBufferPool is like [VTCompressionSessionGetPixelBufferPool] but returns an error
// instead of panicking if VTCompressionSessionGetPixelBufferPool is unavailable at run time.
func TryVTCompressionSessionGetPixelBufferPool(session VTCompressionSessionRef) (corevideo.CVPixelBufferPoolRef, error) {
	if _vTCompressionSessionGetPixelBufferPoolSymbol == 0 {
		return *new(corevideo.CVPixelBufferPoolRef), symbolCallError("VTCompressionSessionGetPixelBufferPool", "10.8", _vTCompressionSessionGetPixelBufferPoolErr)
	}
	_r1 := appleffi.Call1(_vTCompressionSessionGetPixelBufferPoolSymbol, uintptr(session))
	return corevideo.CVPixelBufferPoolRef(_r1), nil
}

// VTCompressionSessionGetPixelBufferPool returns a pool that provides ideal source pixel buffers for a compression session.
//
// It panics if VTCompressionSessionGetPixelBufferPool is unavailable at run time;
// use [TryVTCompressionSessionGetPixelBufferPool] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCompressionSessionGetPixelBufferPool(_:)
func VTCompressionSessionGetPixelBufferPool(session VTCompressionSessionRef) corevideo.CVPixelBufferPoolRef {
	result, callErr := TryVTCompressionSessionGetPixelBufferPool(session)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTCompressionSessionGetTimeRangesForNextPassSymbol uintptr
var _vTCompressionSessionGetTimeRangesForNextPassErr error

// TryVTCompressionSessionGetTimeRangesForNextPass is like [VTCompressionSessionGetTimeRangesForNextPass] but returns an error
// instead of panicking if VTCompressionSessionGetTimeRangesForNextPass is unavailable at run time.
func TryVTCompressionSessionGetTimeRangesForNextPass(session VTCompressionSessionRef, timeRangeCountOut *int, timeRangeArrayOut unsafe.Pointer) (int32, error) {
	if _vTCompressionSessionGetTimeRangesForNextPassSymbol == 0 {
		return 0, symbolCallError("VTCompressionSessionGetTimeRangesForNextPass", "10.10", _vTCompressionSessionGetTimeRangesForNextPassErr)
	}
	_r1 := appleffi.Call3(_vTCompressionSessionGetTimeRangesForNextPassSymbol, uintptr(session), uintptr(unsafe.Pointer(timeRangeCountOut)), uintptr(timeRangeArrayOut))
	return int32(_r1), nil
}

// VTCompressionSessionGetTimeRangesForNextPass retrieves the time ranges for the next pass.
//
// It panics if VTCompressionSessionGetTimeRangesForNextPass is unavailable at run time;
// use [TryVTCompressionSessionGetTimeRangesForNextPass] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCompressionSessionGetTimeRangesForNextPass(_:timeRangeCountOut:timeRangeArrayOut:)
func VTCompressionSessionGetTimeRangesForNextPass(session VTCompressionSessionRef, timeRangeCountOut *int, timeRangeArrayOut unsafe.Pointer) int32 {
	result, callErr := TryVTCompressionSessionGetTimeRangesForNextPass(session, timeRangeCountOut, timeRangeArrayOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTCompressionSessionGetTypeIDSymbol uintptr
var _vTCompressionSessionGetTypeIDErr error

// TryVTCompressionSessionGetTypeID is like [VTCompressionSessionGetTypeID] but returns an error
// instead of panicking if VTCompressionSessionGetTypeID is unavailable at run time.
func TryVTCompressionSessionGetTypeID() (uint, error) {
	if _vTCompressionSessionGetTypeIDSymbol == 0 {
		return 0, symbolCallError("VTCompressionSessionGetTypeID", "10.8", _vTCompressionSessionGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_vTCompressionSessionGetTypeIDSymbol)
	return uint(_r1), nil
}

// VTCompressionSessionGetTypeID retrieves the Core Foundation type identifier for the compression session.
//
// It panics if VTCompressionSessionGetTypeID is unavailable at run time;
// use [TryVTCompressionSessionGetTypeID] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCompressionSessionGetTypeID()
func VTCompressionSessionGetTypeID() uint {
	result, callErr := TryVTCompressionSessionGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTCompressionSessionInvalidateSymbol uintptr
var _vTCompressionSessionInvalidateErr error

// TryVTCompressionSessionInvalidate is like [VTCompressionSessionInvalidate] but returns an error
// instead of panicking if VTCompressionSessionInvalidate is unavailable at run time.
func TryVTCompressionSessionInvalidate(session VTCompressionSessionRef) error {
	if _vTCompressionSessionInvalidateSymbol == 0 {
		return symbolCallError("VTCompressionSessionInvalidate", "10.8", _vTCompressionSessionInvalidateErr)
	}
	appleffi.Call1(_vTCompressionSessionInvalidateSymbol, uintptr(session))
	return nil
}

// VTCompressionSessionInvalidate tears down a compression session.
//
// It panics if VTCompressionSessionInvalidate is unavailable at run time;
// use [TryVTCompressionSessionInvalidate] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCompressionSessionInvalidate(_:)
func VTCompressionSessionInvalidate(session VTCompressionSessionRef) {
	if callErr := TryVTCompressionSessionInvalidate(session); callErr != nil {
		panic(callErr)
	}
}

var _vTCompressionSessionPrepareToEncodeFramesSymbol uintptr
var _vTCompressionSessionPrepareToEncodeFramesErr error

// TryVTCompressionSessionPrepareToEncodeFrames is like [VTCompressionSessionPrepareToEncodeFrames] but returns an error
// instead of panicking if VTCompressionSessionPrepareToEncodeFrames is unavailable at run time.
func TryVTCompressionSessionPrepareToEncodeFrames(session VTCompressionSessionRef) (int32, error) {
	if _vTCompressionSessionPrepareToEncodeFramesSymbol == 0 {
		return 0, symbolCallError("VTCompressionSessionPrepareToEncodeFrames", "10.9", _vTCompressionSessionPrepareToEncodeFramesErr)
	}
	_r1 := appleffi.Call1(_vTCompressionSessionPrepareToEncodeFramesSymbol, uintptr(session))
	return int32(_r1), nil
}

// VTCompressionSessionPrepareToEncodeFrames enables the encoder to perform any necessary resource allocation before the encoder begins encoding frames (optional).
//
// It panics if VTCompressionSessionPrepareToEncodeFrames is unavailable at run time;
// use [TryVTCompressionSessionPrepareToEncodeFrames] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCompressionSessionPrepareToEncodeFrames(_:)
func VTCompressionSessionPrepareToEncodeFrames(session VTCompressionSessionRef) int32 {
	result, callErr := TryVTCompressionSessionPrepareToEncodeFrames(session)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTCopyRAWProcessorExtensionPropertiesSymbol uintptr
var _vTCopyRAWProcessorExtensionPropertiesErr error

// TryVTCopyRAWProcessorExtensionProperties is like [VTCopyRAWProcessorExtensionProperties] but returns an error
// instead of panicking if VTCopyRAWProcessorExtensionProperties is unavailable at run time.
func TryVTCopyRAWProcessorExtensionProperties(formatDesc uintptr, mediaExtensionPropertiesOut *corefoundation.CFDictionaryRef) (int32, error) {
	if _vTCopyRAWProcessorExtensionPropertiesSymbol == 0 {
		return 0, symbolCallError("VTCopyRAWProcessorExtensionProperties", "15.0", _vTCopyRAWProcessorExtensionPropertiesErr)
	}
	_r1 := appleffi.Call2(_vTCopyRAWProcessorExtensionPropertiesSymbol, formatDesc, uintptr(unsafe.Pointer(mediaExtensionPropertiesOut)))
	return int32(_r1), nil
}

// VTCopyRAWProcessorExtensionProperties returns information about the Media Extension RAW processor supporting the specified format.
//
// It panics if VTCopyRAWProcessorExtensionProperties is unavailable at run time;
// use [TryVTCopyRAWProcessorExtensionProperties] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCopyRAWProcessorExtensionProperties
func VTCopyRAWProcessorExtensionProperties(formatDesc uintptr, mediaExtensionPropertiesOut *corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryVTCopyRAWProcessorExtensionProperties(formatDesc, mediaExtensionPropertiesOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTCopySupportedPropertyDictionaryForEncoderSymbol uintptr
var _vTCopySupportedPropertyDictionaryForEncoderErr error

// TryVTCopySupportedPropertyDictionaryForEncoder is like [VTCopySupportedPropertyDictionaryForEncoder] but returns an error
// instead of panicking if VTCopySupportedPropertyDictionaryForEncoder is unavailable at run time.
func TryVTCopySupportedPropertyDictionaryForEncoder(width int32, height int32, codecType uint32, encoderSpecification corefoundation.CFDictionaryRef, encoderIDOut *corefoundation.CFStringRef, supportedPropertiesOut *corefoundation.CFDictionaryRef) (int32, error) {
	if _vTCopySupportedPropertyDictionaryForEncoderSymbol == 0 {
		return 0, symbolCallError("VTCopySupportedPropertyDictionaryForEncoder", "10.13", _vTCopySupportedPropertyDictionaryForEncoderErr)
	}
	_r1 := appleffi.Call6(_vTCopySupportedPropertyDictionaryForEncoderSymbol, uintptr(width), uintptr(height), uintptr(codecType), uintptr(encoderSpecification), uintptr(unsafe.Pointer(encoderIDOut)), uintptr(unsafe.Pointer(supportedPropertiesOut)))
	return int32(_r1), nil
}

// VTCopySupportedPropertyDictionaryForEncoder builds a list of supported properties and encoder ID for an encoder.
//
// It panics if VTCopySupportedPropertyDictionaryForEncoder is unavailable at run time;
// use [TryVTCopySupportedPropertyDictionaryForEncoder] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCopySupportedPropertyDictionaryForEncoder(width:height:codecType:encoderSpecification:encoderIDOut:supportedPropertiesOut:)
func VTCopySupportedPropertyDictionaryForEncoder(width int32, height int32, codecType uint32, encoderSpecification corefoundation.CFDictionaryRef, encoderIDOut *corefoundation.CFStringRef, supportedPropertiesOut *corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryVTCopySupportedPropertyDictionaryForEncoder(width, height, codecType, encoderSpecification, encoderIDOut, supportedPropertiesOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTCopyVideoDecoderExtensionPropertiesSymbol uintptr
var _vTCopyVideoDecoderExtensionPropertiesErr error

// TryVTCopyVideoDecoderExtensionProperties is like [VTCopyVideoDecoderExtensionProperties] but returns an error
// instead of panicking if VTCopyVideoDecoderExtensionProperties is unavailable at run time.
func TryVTCopyVideoDecoderExtensionProperties(formatDesc uintptr, mediaExtensionPropertiesOut *corefoundation.CFDictionaryRef) (int32, error) {
	if _vTCopyVideoDecoderExtensionPropertiesSymbol == 0 {
		return 0, symbolCallError("VTCopyVideoDecoderExtensionProperties", "15.0", _vTCopyVideoDecoderExtensionPropertiesErr)
	}
	_r1 := appleffi.Call2(_vTCopyVideoDecoderExtensionPropertiesSymbol, formatDesc, uintptr(unsafe.Pointer(mediaExtensionPropertiesOut)))
	return int32(_r1), nil
}

// VTCopyVideoDecoderExtensionProperties returns information about the Media Extension video decoder required to decode the specified format.
//
// It panics if VTCopyVideoDecoderExtensionProperties is unavailable at run time;
// use [TryVTCopyVideoDecoderExtensionProperties] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCopyVideoDecoderExtensionProperties
func VTCopyVideoDecoderExtensionProperties(formatDesc uintptr, mediaExtensionPropertiesOut *corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryVTCopyVideoDecoderExtensionProperties(formatDesc, mediaExtensionPropertiesOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTCopyVideoEncoderListSymbol uintptr
var _vTCopyVideoEncoderListErr error

// TryVTCopyVideoEncoderList is like [VTCopyVideoEncoderList] but returns an error
// instead of panicking if VTCopyVideoEncoderList is unavailable at run time.
func TryVTCopyVideoEncoderList(options corefoundation.CFDictionaryRef, listOfVideoEncodersOut *corefoundation.CFArrayRef) (int32, error) {
	if _vTCopyVideoEncoderListSymbol == 0 {
		return 0, symbolCallError("VTCopyVideoEncoderList", "10.8", _vTCopyVideoEncoderListErr)
	}
	_r1 := appleffi.Call2(_vTCopyVideoEncoderListSymbol, uintptr(options), uintptr(unsafe.Pointer(listOfVideoEncodersOut)))
	return int32(_r1), nil
}

// VTCopyVideoEncoderList builds a list of available video encoders.
//
// It panics if VTCopyVideoEncoderList is unavailable at run time;
// use [TryVTCopyVideoEncoderList] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCopyVideoEncoderList(_:_:)
func VTCopyVideoEncoderList(options corefoundation.CFDictionaryRef, listOfVideoEncodersOut *corefoundation.CFArrayRef) int32 {
	result, callErr := TryVTCopyVideoEncoderList(options, listOfVideoEncodersOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTCreateCGImageFromCVPixelBuffer func(pixelBuffer corevideo.CVPixelBufferRef, options corefoundation.CFDictionaryRef, imageOut *coregraphics.CGImageRef) int32
var _vTCreateCGImageFromCVPixelBufferErr error

// TryVTCreateCGImageFromCVPixelBuffer is like [VTCreateCGImageFromCVPixelBuffer] but returns an error
// instead of panicking if VTCreateCGImageFromCVPixelBuffer is unavailable at run time.
func TryVTCreateCGImageFromCVPixelBuffer(pixelBuffer corevideo.CVPixelBufferRef, options corefoundation.CFDictionaryRef, imageOut *coregraphics.CGImageRef) (int32, error) {
	if _vTCreateCGImageFromCVPixelBuffer == nil {
		return 0, symbolCallError("VTCreateCGImageFromCVPixelBuffer", "10.11", _vTCreateCGImageFromCVPixelBufferErr)
	}
	return _vTCreateCGImageFromCVPixelBuffer(pixelBuffer, options, imageOut), nil
}

// VTCreateCGImageFromCVPixelBuffer creates a Core Graphics bitmap image or image mask using the provided pixel buffer.
//
// It panics if VTCreateCGImageFromCVPixelBuffer is unavailable at run time;
// use [TryVTCreateCGImageFromCVPixelBuffer] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTCreateCGImageFromCVPixelBuffer(_:options:imageOut:)
func VTCreateCGImageFromCVPixelBuffer(pixelBuffer corevideo.CVPixelBufferRef, options corefoundation.CFDictionaryRef, imageOut *coregraphics.CGImageRef) int32 {
	result, callErr := TryVTCreateCGImageFromCVPixelBuffer(pixelBuffer, options, imageOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTDecompressionSessionCanAcceptFormatDescriptionSymbol uintptr
var _vTDecompressionSessionCanAcceptFormatDescriptionErr error

// TryVTDecompressionSessionCanAcceptFormatDescription is like [VTDecompressionSessionCanAcceptFormatDescription] but returns an error
// instead of panicking if VTDecompressionSessionCanAcceptFormatDescription is unavailable at run time.
func TryVTDecompressionSessionCanAcceptFormatDescription(session VTDecompressionSessionRef, newFormatDesc uintptr) (bool, error) {
	if _vTDecompressionSessionCanAcceptFormatDescriptionSymbol == 0 {
		return false, symbolCallError("VTDecompressionSessionCanAcceptFormatDescription", "10.8", _vTDecompressionSessionCanAcceptFormatDescriptionErr)
	}
	_r1 := appleffi.Call2(_vTDecompressionSessionCanAcceptFormatDescriptionSymbol, uintptr(session), newFormatDesc)
	return byte(_r1) != 0, nil
}

// VTDecompressionSessionCanAcceptFormatDescription indicates whether the session can decode frames with the given format description.
//
// It panics if VTDecompressionSessionCanAcceptFormatDescription is unavailable at run time;
// use [TryVTDecompressionSessionCanAcceptFormatDescription] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTDecompressionSessionCanAcceptFormatDescription(_:formatDescription:)
func VTDecompressionSessionCanAcceptFormatDescription(session VTDecompressionSessionRef, newFormatDesc uintptr) bool {
	result, callErr := TryVTDecompressionSessionCanAcceptFormatDescription(session, newFormatDesc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTDecompressionSessionCopyBlackPixelBufferSymbol uintptr
var _vTDecompressionSessionCopyBlackPixelBufferErr error

// TryVTDecompressionSessionCopyBlackPixelBuffer is like [VTDecompressionSessionCopyBlackPixelBuffer] but returns an error
// instead of panicking if VTDecompressionSessionCopyBlackPixelBuffer is unavailable at run time.
func TryVTDecompressionSessionCopyBlackPixelBuffer(session VTDecompressionSessionRef, pixelBufferOut *corevideo.CVImageBufferRef) (int32, error) {
	if _vTDecompressionSessionCopyBlackPixelBufferSymbol == 0 {
		return 0, symbolCallError("VTDecompressionSessionCopyBlackPixelBuffer", "10.8", _vTDecompressionSessionCopyBlackPixelBufferErr)
	}
	_r1 := appleffi.Call2(_vTDecompressionSessionCopyBlackPixelBufferSymbol, uintptr(session), uintptr(unsafe.Pointer(pixelBufferOut)))
	return int32(_r1), nil
}

// VTDecompressionSessionCopyBlackPixelBuffer copies a black pixel buffer from the decompression session.
//
// It panics if VTDecompressionSessionCopyBlackPixelBuffer is unavailable at run time;
// use [TryVTDecompressionSessionCopyBlackPixelBuffer] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTDecompressionSessionCopyBlackPixelBuffer(_:pixelBufferOut:)
func VTDecompressionSessionCopyBlackPixelBuffer(session VTDecompressionSessionRef, pixelBufferOut *corevideo.CVImageBufferRef) int32 {
	result, callErr := TryVTDecompressionSessionCopyBlackPixelBuffer(session, pixelBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTDecompressionSessionCreateSymbol uintptr
var _vTDecompressionSessionCreateErr error

// TryVTDecompressionSessionCreate is like [VTDecompressionSessionCreate] but returns an error
// instead of panicking if VTDecompressionSessionCreate is unavailable at run time.
func TryVTDecompressionSessionCreate(allocator corefoundation.CFAllocatorRef, videoFormatDescription uintptr, videoDecoderSpecification corefoundation.CFDictionaryRef, destinationImageBufferAttributes corefoundation.CFDictionaryRef, outputCallback *VTDecompressionOutputCallbackRecord, decompressionSessionOut *VTDecompressionSessionRef) (int32, error) {
	if _vTDecompressionSessionCreateSymbol == 0 {
		return 0, symbolCallError("VTDecompressionSessionCreate", "10.8", _vTDecompressionSessionCreateErr)
	}
	_r1 := appleffi.Call6(_vTDecompressionSessionCreateSymbol, uintptr(allocator), videoFormatDescription, uintptr(videoDecoderSpecification), uintptr(destinationImageBufferAttributes), uintptr(unsafe.Pointer(outputCallback)), uintptr(unsafe.Pointer(decompressionSessionOut)))
	return int32(_r1), nil
}

// VTDecompressionSessionCreate creates a session for decompressing video frames.
//
// It panics if VTDecompressionSessionCreate is unavailable at run time;
// use [TryVTDecompressionSessionCreate] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTDecompressionSessionCreate(allocator:formatDescription:decoderSpecification:imageBufferAttributes:outputCallback:decompressionSessionOut:)
func VTDecompressionSessionCreate(allocator corefoundation.CFAllocatorRef, videoFormatDescription uintptr, videoDecoderSpecification corefoundation.CFDictionaryRef, destinationImageBufferAttributes corefoundation.CFDictionaryRef, outputCallback *VTDecompressionOutputCallbackRecord, decompressionSessionOut *VTDecompressionSessionRef) int32 {
	result, callErr := TryVTDecompressionSessionCreate(allocator, videoFormatDescription, videoDecoderSpecification, destinationImageBufferAttributes, outputCallback, decompressionSessionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTDecompressionSessionDecodeFrameSymbol uintptr
var _vTDecompressionSessionDecodeFrameErr error

// TryVTDecompressionSessionDecodeFrame is like [VTDecompressionSessionDecodeFrame] but returns an error
// instead of panicking if VTDecompressionSessionDecodeFrame is unavailable at run time.
func TryVTDecompressionSessionDecodeFrame(session VTDecompressionSessionRef, sampleBuffer uintptr, decodeFlags VTDecodeFrameFlags, sourceFrameRefCon unsafe.Pointer, infoFlagsOut *VTDecodeInfoFlags) (int32, error) {
	if _vTDecompressionSessionDecodeFrameSymbol == 0 {
		return 0, symbolCallError("VTDecompressionSessionDecodeFrame", "10.8", _vTDecompressionSessionDecodeFrameErr)
	}
	_r1 := appleffi.Call5(_vTDecompressionSessionDecodeFrameSymbol, uintptr(session), sampleBuffer, uintptr(decodeFlags), uintptr(sourceFrameRefCon), uintptr(unsafe.Pointer(infoFlagsOut)))
	return int32(_r1), nil
}

// VTDecompressionSessionDecodeFrame decompresses a video frame.
//
// It panics if VTDecompressionSessionDecodeFrame is unavailable at run time;
// use [TryVTDecompressionSessionDecodeFrame] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTDecompressionSessionDecodeFrame(_:sampleBuffer:flags:frameRefcon:infoFlagsOut:)
func VTDecompressionSessionDecodeFrame(session VTDecompressionSessionRef, sampleBuffer uintptr, decodeFlags VTDecodeFrameFlags, sourceFrameRefCon unsafe.Pointer, infoFlagsOut *VTDecodeInfoFlags) int32 {
	result, callErr := TryVTDecompressionSessionDecodeFrame(session, sampleBuffer, decodeFlags, sourceFrameRefCon, infoFlagsOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandler func(session VTDecompressionSessionRef, sampleBuffer uintptr, decodeFlags VTDecodeFrameFlags, infoFlagsOut *VTDecodeInfoFlags, multiImageCapableOutputHandler unsafe.Pointer) int32
var _vTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandlerErr error

// TryVTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandler is like [VTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandler] but returns an error
// instead of panicking if VTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandler is unavailable at run time.
func TryVTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandler(session VTDecompressionSessionRef, sampleBuffer uintptr, decodeFlags VTDecodeFrameFlags, infoFlagsOut *VTDecodeInfoFlags, multiImageCapableOutputHandler VTDecompressionMultiImageCapableOutputHandler) (int32, error) {
	if _vTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandler == nil {
		return 0, symbolCallError("VTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandler", "14.0", _vTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandlerErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 int32, blockArg1 uint, blockArg2 corevideo.CVImageBufferRef, blockArg3 *uintptr, blockArg4 coremedia.CMTime, blockArg5 coremedia.CMTime) {
		multiImageCapableOutputHandler(blockArg0, blockArg1, blockArg2, blockArg3, blockArg4, blockArg5)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _vTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandler(session, sampleBuffer, decodeFlags, infoFlagsOut, _block0), nil
}

// VTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandler decompresses a multi-image frame and calls the specified output handler upon completion.
//
// It panics if VTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandler is unavailable at run time;
// use [TryVTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandler] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandler
func VTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandler(session VTDecompressionSessionRef, sampleBuffer uintptr, decodeFlags VTDecodeFrameFlags, infoFlagsOut *VTDecodeInfoFlags, multiImageCapableOutputHandler VTDecompressionMultiImageCapableOutputHandler) int32 {
	result, callErr := TryVTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandler(session, sampleBuffer, decodeFlags, infoFlagsOut, multiImageCapableOutputHandler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTDecompressionSessionDecodeFrameWithOptionsSymbol uintptr
var _vTDecompressionSessionDecodeFrameWithOptionsErr error

// TryVTDecompressionSessionDecodeFrameWithOptions is like [VTDecompressionSessionDecodeFrameWithOptions] but returns an error
// instead of panicking if VTDecompressionSessionDecodeFrameWithOptions is unavailable at run time.
func TryVTDecompressionSessionDecodeFrameWithOptions(session VTDecompressionSessionRef, sampleBuffer uintptr, decodeFlags VTDecodeFrameFlags, frameOptions corefoundation.CFDictionaryRef, sourceFrameRefCon unsafe.Pointer, infoFlagsOut *VTDecodeInfoFlags) (int32, error) {
	if _vTDecompressionSessionDecodeFrameWithOptionsSymbol == 0 {
		return 0, symbolCallError("VTDecompressionSessionDecodeFrameWithOptions", "15.0", _vTDecompressionSessionDecodeFrameWithOptionsErr)
	}
	_r1 := appleffi.Call6(_vTDecompressionSessionDecodeFrameWithOptionsSymbol, uintptr(session), sampleBuffer, uintptr(decodeFlags), uintptr(frameOptions), uintptr(sourceFrameRefCon), uintptr(unsafe.Pointer(infoFlagsOut)))
	return int32(_r1), nil
}

// VTDecompressionSessionDecodeFrameWithOptions.
//
// It panics if VTDecompressionSessionDecodeFrameWithOptions is unavailable at run time;
// use [TryVTDecompressionSessionDecodeFrameWithOptions] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTDecompressionSessionDecodeFrame(_:sampleBuffer:flags:frameOptions:frameRefcon:infoFlagsOut:)
func VTDecompressionSessionDecodeFrameWithOptions(session VTDecompressionSessionRef, sampleBuffer uintptr, decodeFlags VTDecodeFrameFlags, frameOptions corefoundation.CFDictionaryRef, sourceFrameRefCon unsafe.Pointer, infoFlagsOut *VTDecodeInfoFlags) int32 {
	result, callErr := TryVTDecompressionSessionDecodeFrameWithOptions(session, sampleBuffer, decodeFlags, frameOptions, sourceFrameRefCon, infoFlagsOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTDecompressionSessionDecodeFrameWithOptionsAndOutputHandler func(session VTDecompressionSessionRef, sampleBuffer uintptr, decodeFlags VTDecodeFrameFlags, frameOptions corefoundation.CFDictionaryRef, infoFlagsOut *VTDecodeInfoFlags, outputHandler unsafe.Pointer) int32
var _vTDecompressionSessionDecodeFrameWithOptionsAndOutputHandlerErr error

// TryVTDecompressionSessionDecodeFrameWithOptionsAndOutputHandler is like [VTDecompressionSessionDecodeFrameWithOptionsAndOutputHandler] but returns an error
// instead of panicking if VTDecompressionSessionDecodeFrameWithOptionsAndOutputHandler is unavailable at run time.
func TryVTDecompressionSessionDecodeFrameWithOptionsAndOutputHandler(session VTDecompressionSessionRef, sampleBuffer uintptr, decodeFlags VTDecodeFrameFlags, frameOptions corefoundation.CFDictionaryRef, infoFlagsOut *VTDecodeInfoFlags, outputHandler VTDecompressionOutputHandler) (int32, error) {
	if _vTDecompressionSessionDecodeFrameWithOptionsAndOutputHandler == nil {
		return 0, symbolCallError("VTDecompressionSessionDecodeFrameWithOptionsAndOutputHandler", "15.0", _vTDecompressionSessionDecodeFrameWithOptionsAndOutputHandlerErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 int32, blockArg1 uint, blockArg2 corevideo.CVImageBufferRef, blockArg3 coremedia.CMTime, blockArg4 coremedia.CMTime) {
		outputHandler(blockArg0, blockArg1, blockArg2, blockArg3, blockArg4)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _vTDecompressionSessionDecodeFrameWithOptionsAndOutputHandler(session, sampleBuffer, decodeFlags, frameOptions, infoFlagsOut, _block0), nil
}

// VTDecompressionSessionDecodeFrameWithOptionsAndOutputHandler.
//
// It panics if VTDecompressionSessionDecodeFrameWithOptionsAndOutputHandler is unavailable at run time;
// use [TryVTDecompressionSessionDecodeFrameWithOptionsAndOutputHandler] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTDecompressionSessionDecodeFrame(_:sampleBuffer:flags:frameOptions:infoFlagsOut:outputHandler:)
func VTDecompressionSessionDecodeFrameWithOptionsAndOutputHandler(session VTDecompressionSessionRef, sampleBuffer uintptr, decodeFlags VTDecodeFrameFlags, frameOptions corefoundation.CFDictionaryRef, infoFlagsOut *VTDecodeInfoFlags, outputHandler VTDecompressionOutputHandler) int32 {
	result, callErr := TryVTDecompressionSessionDecodeFrameWithOptionsAndOutputHandler(session, sampleBuffer, decodeFlags, frameOptions, infoFlagsOut, outputHandler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTDecompressionSessionDecodeFrameWithOutputHandler func(session VTDecompressionSessionRef, sampleBuffer uintptr, decodeFlags VTDecodeFrameFlags, infoFlagsOut *VTDecodeInfoFlags, outputHandler unsafe.Pointer) int32
var _vTDecompressionSessionDecodeFrameWithOutputHandlerErr error

// TryVTDecompressionSessionDecodeFrameWithOutputHandler is like [VTDecompressionSessionDecodeFrameWithOutputHandler] but returns an error
// instead of panicking if VTDecompressionSessionDecodeFrameWithOutputHandler is unavailable at run time.
func TryVTDecompressionSessionDecodeFrameWithOutputHandler(session VTDecompressionSessionRef, sampleBuffer uintptr, decodeFlags VTDecodeFrameFlags, infoFlagsOut *VTDecodeInfoFlags, outputHandler VTDecompressionOutputHandler) (int32, error) {
	if _vTDecompressionSessionDecodeFrameWithOutputHandler == nil {
		return 0, symbolCallError("VTDecompressionSessionDecodeFrameWithOutputHandler", "10.11", _vTDecompressionSessionDecodeFrameWithOutputHandlerErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 int32, blockArg1 uint, blockArg2 corevideo.CVImageBufferRef, blockArg3 coremedia.CMTime, blockArg4 coremedia.CMTime) {
		outputHandler(blockArg0, blockArg1, blockArg2, blockArg3, blockArg4)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _vTDecompressionSessionDecodeFrameWithOutputHandler(session, sampleBuffer, decodeFlags, infoFlagsOut, _block0), nil
}

// VTDecompressionSessionDecodeFrameWithOutputHandler decompresses a video frame and invokes the output callback when the decompression completes.
//
// It panics if VTDecompressionSessionDecodeFrameWithOutputHandler is unavailable at run time;
// use [TryVTDecompressionSessionDecodeFrameWithOutputHandler] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTDecompressionSessionDecodeFrame(_:sampleBuffer:flags:infoFlagsOut:outputHandler:)
func VTDecompressionSessionDecodeFrameWithOutputHandler(session VTDecompressionSessionRef, sampleBuffer uintptr, decodeFlags VTDecodeFrameFlags, infoFlagsOut *VTDecodeInfoFlags, outputHandler VTDecompressionOutputHandler) int32 {
	result, callErr := TryVTDecompressionSessionDecodeFrameWithOutputHandler(session, sampleBuffer, decodeFlags, infoFlagsOut, outputHandler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTDecompressionSessionFinishDelayedFramesSymbol uintptr
var _vTDecompressionSessionFinishDelayedFramesErr error

// TryVTDecompressionSessionFinishDelayedFrames is like [VTDecompressionSessionFinishDelayedFrames] but returns an error
// instead of panicking if VTDecompressionSessionFinishDelayedFrames is unavailable at run time.
func TryVTDecompressionSessionFinishDelayedFrames(session VTDecompressionSessionRef) (int32, error) {
	if _vTDecompressionSessionFinishDelayedFramesSymbol == 0 {
		return 0, symbolCallError("VTDecompressionSessionFinishDelayedFrames", "10.8", _vTDecompressionSessionFinishDelayedFramesErr)
	}
	_r1 := appleffi.Call1(_vTDecompressionSessionFinishDelayedFramesSymbol, uintptr(session))
	return int32(_r1), nil
}

// VTDecompressionSessionFinishDelayedFrames directs the decompression session to emit all delayed frames.
//
// It panics if VTDecompressionSessionFinishDelayedFrames is unavailable at run time;
// use [TryVTDecompressionSessionFinishDelayedFrames] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTDecompressionSessionFinishDelayedFrames(_:)
func VTDecompressionSessionFinishDelayedFrames(session VTDecompressionSessionRef) int32 {
	result, callErr := TryVTDecompressionSessionFinishDelayedFrames(session)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTDecompressionSessionGetTypeIDSymbol uintptr
var _vTDecompressionSessionGetTypeIDErr error

// TryVTDecompressionSessionGetTypeID is like [VTDecompressionSessionGetTypeID] but returns an error
// instead of panicking if VTDecompressionSessionGetTypeID is unavailable at run time.
func TryVTDecompressionSessionGetTypeID() (uint, error) {
	if _vTDecompressionSessionGetTypeIDSymbol == 0 {
		return 0, symbolCallError("VTDecompressionSessionGetTypeID", "10.8", _vTDecompressionSessionGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_vTDecompressionSessionGetTypeIDSymbol)
	return uint(_r1), nil
}

// VTDecompressionSessionGetTypeID returns the Core Foundation type identifier for the decompression session.
//
// It panics if VTDecompressionSessionGetTypeID is unavailable at run time;
// use [TryVTDecompressionSessionGetTypeID] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTDecompressionSessionGetTypeID()
func VTDecompressionSessionGetTypeID() uint {
	result, callErr := TryVTDecompressionSessionGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTDecompressionSessionInvalidateSymbol uintptr
var _vTDecompressionSessionInvalidateErr error

// TryVTDecompressionSessionInvalidate is like [VTDecompressionSessionInvalidate] but returns an error
// instead of panicking if VTDecompressionSessionInvalidate is unavailable at run time.
func TryVTDecompressionSessionInvalidate(session VTDecompressionSessionRef) error {
	if _vTDecompressionSessionInvalidateSymbol == 0 {
		return symbolCallError("VTDecompressionSessionInvalidate", "10.8", _vTDecompressionSessionInvalidateErr)
	}
	appleffi.Call1(_vTDecompressionSessionInvalidateSymbol, uintptr(session))
	return nil
}

// VTDecompressionSessionInvalidate tears down a decompression session.
//
// It panics if VTDecompressionSessionInvalidate is unavailable at run time;
// use [TryVTDecompressionSessionInvalidate] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTDecompressionSessionInvalidate(_:)
func VTDecompressionSessionInvalidate(session VTDecompressionSessionRef) {
	if callErr := TryVTDecompressionSessionInvalidate(session); callErr != nil {
		panic(callErr)
	}
}

var _vTDecompressionSessionSetMultiImageCallback func(decompressionSession VTDecompressionSessionRef, outputMultiImageCallback VTDecompressionOutputMultiImageCallback, outputMultiImageRefcon unsafe.Pointer) int32
var _vTDecompressionSessionSetMultiImageCallbackErr error

// TryVTDecompressionSessionSetMultiImageCallback is like [VTDecompressionSessionSetMultiImageCallback] but returns an error
// instead of panicking if VTDecompressionSessionSetMultiImageCallback is unavailable at run time.
func TryVTDecompressionSessionSetMultiImageCallback(decompressionSession VTDecompressionSessionRef, outputMultiImageCallback VTDecompressionOutputMultiImageCallback, outputMultiImageRefcon unsafe.Pointer) (int32, error) {
	if _vTDecompressionSessionSetMultiImageCallback == nil {
		return 0, symbolCallError("VTDecompressionSessionSetMultiImageCallback", "14.0", _vTDecompressionSessionSetMultiImageCallbackErr)
	}
	return _vTDecompressionSessionSetMultiImageCallback(decompressionSession, outputMultiImageCallback, outputMultiImageRefcon), nil
}

// VTDecompressionSessionSetMultiImageCallback provides a callback capable of receiving multiple images for individual frame decoding requests.
//
// It panics if VTDecompressionSessionSetMultiImageCallback is unavailable at run time;
// use [TryVTDecompressionSessionSetMultiImageCallback] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTDecompressionSessionSetMultiImageCallback
func VTDecompressionSessionSetMultiImageCallback(decompressionSession VTDecompressionSessionRef, outputMultiImageCallback VTDecompressionOutputMultiImageCallback, outputMultiImageRefcon unsafe.Pointer) int32 {
	result, callErr := TryVTDecompressionSessionSetMultiImageCallback(decompressionSession, outputMultiImageCallback, outputMultiImageRefcon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTDecompressionSessionWaitForAsynchronousFramesSymbol uintptr
var _vTDecompressionSessionWaitForAsynchronousFramesErr error

// TryVTDecompressionSessionWaitForAsynchronousFrames is like [VTDecompressionSessionWaitForAsynchronousFrames] but returns an error
// instead of panicking if VTDecompressionSessionWaitForAsynchronousFrames is unavailable at run time.
func TryVTDecompressionSessionWaitForAsynchronousFrames(session VTDecompressionSessionRef) (int32, error) {
	if _vTDecompressionSessionWaitForAsynchronousFramesSymbol == 0 {
		return 0, symbolCallError("VTDecompressionSessionWaitForAsynchronousFrames", "10.8", _vTDecompressionSessionWaitForAsynchronousFramesErr)
	}
	_r1 := appleffi.Call1(_vTDecompressionSessionWaitForAsynchronousFramesSymbol, uintptr(session))
	return int32(_r1), nil
}

// VTDecompressionSessionWaitForAsynchronousFrames waits for any and all outstanding asynchronous and delayed frames to complete, then returns.
//
// It panics if VTDecompressionSessionWaitForAsynchronousFrames is unavailable at run time;
// use [TryVTDecompressionSessionWaitForAsynchronousFrames] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTDecompressionSessionWaitForAsynchronousFrames(_:)
func VTDecompressionSessionWaitForAsynchronousFrames(session VTDecompressionSessionRef) int32 {
	result, callErr := TryVTDecompressionSessionWaitForAsynchronousFrames(session)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTFrameSiloAddSampleBufferSymbol uintptr
var _vTFrameSiloAddSampleBufferErr error

// TryVTFrameSiloAddSampleBuffer is like [VTFrameSiloAddSampleBuffer] but returns an error
// instead of panicking if VTFrameSiloAddSampleBuffer is unavailable at run time.
func TryVTFrameSiloAddSampleBuffer(silo VTFrameSiloRef, sampleBuffer uintptr) (int32, error) {
	if _vTFrameSiloAddSampleBufferSymbol == 0 {
		return 0, symbolCallError("VTFrameSiloAddSampleBuffer", "10.10", _vTFrameSiloAddSampleBufferErr)
	}
	_r1 := appleffi.Call2(_vTFrameSiloAddSampleBufferSymbol, uintptr(silo), sampleBuffer)
	return int32(_r1), nil
}

// VTFrameSiloAddSampleBuffer adds a sample buffer to a frame silo object.
//
// It panics if VTFrameSiloAddSampleBuffer is unavailable at run time;
// use [TryVTFrameSiloAddSampleBuffer] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTFrameSiloAddSampleBuffer(_:sampleBuffer:)
func VTFrameSiloAddSampleBuffer(silo VTFrameSiloRef, sampleBuffer uintptr) int32 {
	result, callErr := TryVTFrameSiloAddSampleBuffer(silo, sampleBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTFrameSiloCallBlockForEachSampleBuffer func(silo VTFrameSiloRef, timeRange coremedia.CMTimeRange, handler func(uintptr) int32) int32
var _vTFrameSiloCallBlockForEachSampleBufferErr error

// TryVTFrameSiloCallBlockForEachSampleBuffer is like [VTFrameSiloCallBlockForEachSampleBuffer] but returns an error
// instead of panicking if VTFrameSiloCallBlockForEachSampleBuffer is unavailable at run time.
func TryVTFrameSiloCallBlockForEachSampleBuffer(silo VTFrameSiloRef, timeRange coremedia.CMTimeRange, handler func(uintptr) int32) (int32, error) {
	if _vTFrameSiloCallBlockForEachSampleBuffer == nil {
		return 0, symbolCallError("VTFrameSiloCallBlockForEachSampleBuffer", "10.10", _vTFrameSiloCallBlockForEachSampleBufferErr)
	}
	return _vTFrameSiloCallBlockForEachSampleBuffer(silo, timeRange, handler), nil
}

// VTFrameSiloCallBlockForEachSampleBuffer retrieves sample buffers from a frame silo object.
//
// It panics if VTFrameSiloCallBlockForEachSampleBuffer is unavailable at run time;
// use [TryVTFrameSiloCallBlockForEachSampleBuffer] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTFrameSiloCallBlockForEachSampleBuffer(_:in:handler:)
func VTFrameSiloCallBlockForEachSampleBuffer(silo VTFrameSiloRef, timeRange coremedia.CMTimeRange, handler func(uintptr) int32) int32 {
	result, callErr := TryVTFrameSiloCallBlockForEachSampleBuffer(silo, timeRange, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTFrameSiloCallFunctionForEachSampleBuffer func(silo VTFrameSiloRef, timeRange coremedia.CMTimeRange, refcon uintptr, callback func(unsafe.Pointer, uintptr) int32) int32
var _vTFrameSiloCallFunctionForEachSampleBufferErr error

// TryVTFrameSiloCallFunctionForEachSampleBuffer is like [VTFrameSiloCallFunctionForEachSampleBuffer] but returns an error
// instead of panicking if VTFrameSiloCallFunctionForEachSampleBuffer is unavailable at run time.
func TryVTFrameSiloCallFunctionForEachSampleBuffer(silo VTFrameSiloRef, timeRange coremedia.CMTimeRange, refcon uintptr, callback func(unsafe.Pointer, uintptr) int32) (int32, error) {
	if _vTFrameSiloCallFunctionForEachSampleBuffer == nil {
		return 0, symbolCallError("VTFrameSiloCallFunctionForEachSampleBuffer", "10.10", _vTFrameSiloCallFunctionForEachSampleBufferErr)
	}
	return _vTFrameSiloCallFunctionForEachSampleBuffer(silo, timeRange, refcon, callback), nil
}

// VTFrameSiloCallFunctionForEachSampleBuffer retrieves sample buffers from a frame silo object.
//
// It panics if VTFrameSiloCallFunctionForEachSampleBuffer is unavailable at run time;
// use [TryVTFrameSiloCallFunctionForEachSampleBuffer] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTFrameSiloCallFunctionForEachSampleBuffer(_:in:refcon:callback:)
func VTFrameSiloCallFunctionForEachSampleBuffer(silo VTFrameSiloRef, timeRange coremedia.CMTimeRange, refcon uintptr, callback func(unsafe.Pointer, uintptr) int32) int32 {
	result, callErr := TryVTFrameSiloCallFunctionForEachSampleBuffer(silo, timeRange, refcon, callback)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTFrameSiloCreate func(allocator corefoundation.CFAllocatorRef, fileURL corefoundation.CFURLRef, timeRange coremedia.CMTimeRange, options corefoundation.CFDictionaryRef, frameSiloOut *VTFrameSiloRef) int32
var _vTFrameSiloCreateErr error

// TryVTFrameSiloCreate is like [VTFrameSiloCreate] but returns an error
// instead of panicking if VTFrameSiloCreate is unavailable at run time.
func TryVTFrameSiloCreate(allocator corefoundation.CFAllocatorRef, fileURL corefoundation.CFURLRef, timeRange coremedia.CMTimeRange, options corefoundation.CFDictionaryRef, frameSiloOut *VTFrameSiloRef) (int32, error) {
	if _vTFrameSiloCreate == nil {
		return 0, symbolCallError("VTFrameSiloCreate", "10.10", _vTFrameSiloCreateErr)
	}
	return _vTFrameSiloCreate(allocator, fileURL, timeRange, options, frameSiloOut), nil
}

// VTFrameSiloCreate creates a frame silo object using a temporary file.
//
// It panics if VTFrameSiloCreate is unavailable at run time;
// use [TryVTFrameSiloCreate] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTFrameSiloCreate(allocator:fileURL:timeRange:options:frameSiloOut:)
func VTFrameSiloCreate(allocator corefoundation.CFAllocatorRef, fileURL corefoundation.CFURLRef, timeRange coremedia.CMTimeRange, options corefoundation.CFDictionaryRef, frameSiloOut *VTFrameSiloRef) int32 {
	result, callErr := TryVTFrameSiloCreate(allocator, fileURL, timeRange, options, frameSiloOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTFrameSiloGetProgressOfCurrentPassSymbol uintptr
var _vTFrameSiloGetProgressOfCurrentPassErr error

// TryVTFrameSiloGetProgressOfCurrentPass is like [VTFrameSiloGetProgressOfCurrentPass] but returns an error
// instead of panicking if VTFrameSiloGetProgressOfCurrentPass is unavailable at run time.
func TryVTFrameSiloGetProgressOfCurrentPass(silo VTFrameSiloRef, progressOut *float32) (int32, error) {
	if _vTFrameSiloGetProgressOfCurrentPassSymbol == 0 {
		return 0, symbolCallError("VTFrameSiloGetProgressOfCurrentPass", "10.10", _vTFrameSiloGetProgressOfCurrentPassErr)
	}
	_r1 := appleffi.Call2(_vTFrameSiloGetProgressOfCurrentPassSymbol, uintptr(silo), uintptr(unsafe.Pointer(progressOut)))
	return int32(_r1), nil
}

// VTFrameSiloGetProgressOfCurrentPass gets the progress of the current pass.
//
// It panics if VTFrameSiloGetProgressOfCurrentPass is unavailable at run time;
// use [TryVTFrameSiloGetProgressOfCurrentPass] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTFrameSiloGetProgressOfCurrentPass(_:progressOut:)
func VTFrameSiloGetProgressOfCurrentPass(silo VTFrameSiloRef, progressOut *float32) int32 {
	result, callErr := TryVTFrameSiloGetProgressOfCurrentPass(silo, progressOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTFrameSiloGetTypeIDSymbol uintptr
var _vTFrameSiloGetTypeIDErr error

// TryVTFrameSiloGetTypeID is like [VTFrameSiloGetTypeID] but returns an error
// instead of panicking if VTFrameSiloGetTypeID is unavailable at run time.
func TryVTFrameSiloGetTypeID() (uint, error) {
	if _vTFrameSiloGetTypeIDSymbol == 0 {
		return 0, symbolCallError("VTFrameSiloGetTypeID", "10.10", _vTFrameSiloGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_vTFrameSiloGetTypeIDSymbol)
	return uint(_r1), nil
}

// VTFrameSiloGetTypeID retrieves the Core Foundation type identifier for the frame silo object.
//
// It panics if VTFrameSiloGetTypeID is unavailable at run time;
// use [TryVTFrameSiloGetTypeID] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTFrameSiloGetTypeID()
func VTFrameSiloGetTypeID() uint {
	result, callErr := TryVTFrameSiloGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTFrameSiloSetTimeRangesForNextPassSymbol uintptr
var _vTFrameSiloSetTimeRangesForNextPassErr error

// TryVTFrameSiloSetTimeRangesForNextPass is like [VTFrameSiloSetTimeRangesForNextPass] but returns an error
// instead of panicking if VTFrameSiloSetTimeRangesForNextPass is unavailable at run time.
func TryVTFrameSiloSetTimeRangesForNextPass(silo VTFrameSiloRef, timeRangeCount int, timeRangeArray *coremedia.CMTimeRange) (int32, error) {
	if _vTFrameSiloSetTimeRangesForNextPassSymbol == 0 {
		return 0, symbolCallError("VTFrameSiloSetTimeRangesForNextPass", "10.10", _vTFrameSiloSetTimeRangesForNextPassErr)
	}
	_r1 := appleffi.Call3(_vTFrameSiloSetTimeRangesForNextPassSymbol, uintptr(silo), uintptr(timeRangeCount), uintptr(unsafe.Pointer(timeRangeArray)))
	return int32(_r1), nil
}

// VTFrameSiloSetTimeRangesForNextPass begins a new pass of samples to be added to a frame silo object.
//
// It panics if VTFrameSiloSetTimeRangesForNextPass is unavailable at run time;
// use [TryVTFrameSiloSetTimeRangesForNextPass] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTFrameSiloSetTimeRangesForNextPass(_:timeRangeCount:timeRangeArray:)
func VTFrameSiloSetTimeRangesForNextPass(silo VTFrameSiloRef, timeRangeCount int, timeRangeArray *coremedia.CMTimeRange) int32 {
	result, callErr := TryVTFrameSiloSetTimeRangesForNextPass(silo, timeRangeCount, timeRangeArray)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTHDRPerFrameMetadataGenerationSessionAttachMetadata func(hdrPerFrameMetadataGenerationSession VTHDRPerFrameMetadataGenerationSessionRef, pixelBuffer corevideo.CVPixelBufferRef, sceneChange bool) int32
var _vTHDRPerFrameMetadataGenerationSessionAttachMetadataErr error

// TryVTHDRPerFrameMetadataGenerationSessionAttachMetadata is like [VTHDRPerFrameMetadataGenerationSessionAttachMetadata] but returns an error
// instead of panicking if VTHDRPerFrameMetadataGenerationSessionAttachMetadata is unavailable at run time.
func TryVTHDRPerFrameMetadataGenerationSessionAttachMetadata(hdrPerFrameMetadataGenerationSession VTHDRPerFrameMetadataGenerationSessionRef, pixelBuffer corevideo.CVPixelBufferRef, sceneChange bool) (int32, error) {
	if _vTHDRPerFrameMetadataGenerationSessionAttachMetadata == nil {
		return 0, symbolCallError("VTHDRPerFrameMetadataGenerationSessionAttachMetadata", "15.0", _vTHDRPerFrameMetadataGenerationSessionAttachMetadataErr)
	}
	return _vTHDRPerFrameMetadataGenerationSessionAttachMetadata(hdrPerFrameMetadataGenerationSession, pixelBuffer, sceneChange), nil
}

// VTHDRPerFrameMetadataGenerationSessionAttachMetadata attaches per-frame metadata to the pixel buffer and the backing IOSurface.
//
// It panics if VTHDRPerFrameMetadataGenerationSessionAttachMetadata is unavailable at run time;
// use [TryVTHDRPerFrameMetadataGenerationSessionAttachMetadata] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTHDRPerFrameMetadataGenerationSessionAttachMetadata
func VTHDRPerFrameMetadataGenerationSessionAttachMetadata(hdrPerFrameMetadataGenerationSession VTHDRPerFrameMetadataGenerationSessionRef, pixelBuffer corevideo.CVPixelBufferRef, sceneChange bool) int32 {
	result, callErr := TryVTHDRPerFrameMetadataGenerationSessionAttachMetadata(hdrPerFrameMetadataGenerationSession, pixelBuffer, sceneChange)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTHDRPerFrameMetadataGenerationSessionCreateSymbol uintptr
var _vTHDRPerFrameMetadataGenerationSessionCreateErr error

// TryVTHDRPerFrameMetadataGenerationSessionCreate is like [VTHDRPerFrameMetadataGenerationSessionCreate] but returns an error
// instead of panicking if VTHDRPerFrameMetadataGenerationSessionCreate is unavailable at run time.
func TryVTHDRPerFrameMetadataGenerationSessionCreate(allocator corefoundation.CFAllocatorRef, framesPerSecond float32, options corefoundation.CFDictionaryRef, hdrPerFrameMetadataGenerationSessionOut *VTHDRPerFrameMetadataGenerationSessionRef) (int32, error) {
	if _vTHDRPerFrameMetadataGenerationSessionCreateSymbol == 0 {
		return 0, symbolCallError("VTHDRPerFrameMetadataGenerationSessionCreate", "15.0", _vTHDRPerFrameMetadataGenerationSessionCreateErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if hdrPerFrameMetadataGenerationSessionOut != nil {
		_pinner.Pin(hdrPerFrameMetadataGenerationSessionOut)
	}
	_args[0] = uintptr(allocator)
	_args[1] = uintptr(math.Float32bits(framesPerSecond))
	_args[2] = uintptr(options)
	_args[3] = uintptr(unsafe.Pointer(hdrPerFrameMetadataGenerationSessionOut))
	_r1, _, _ := appleffi.Call(_vTHDRPerFrameMetadataGenerationSessionCreateSymbol, 4, &_args, 0x2)
	return int32(_r1), nil
}

// VTHDRPerFrameMetadataGenerationSessionCreate creates a metadata generation session object.
//
// It panics if VTHDRPerFrameMetadataGenerationSessionCreate is unavailable at run time;
// use [TryVTHDRPerFrameMetadataGenerationSessionCreate] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTHDRPerFrameMetadataGenerationSessionCreate
func VTHDRPerFrameMetadataGenerationSessionCreate(allocator corefoundation.CFAllocatorRef, framesPerSecond float32, options corefoundation.CFDictionaryRef, hdrPerFrameMetadataGenerationSessionOut *VTHDRPerFrameMetadataGenerationSessionRef) int32 {
	result, callErr := TryVTHDRPerFrameMetadataGenerationSessionCreate(allocator, framesPerSecond, options, hdrPerFrameMetadataGenerationSessionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTHDRPerFrameMetadataGenerationSessionGetTypeIDSymbol uintptr
var _vTHDRPerFrameMetadataGenerationSessionGetTypeIDErr error

// TryVTHDRPerFrameMetadataGenerationSessionGetTypeID is like [VTHDRPerFrameMetadataGenerationSessionGetTypeID] but returns an error
// instead of panicking if VTHDRPerFrameMetadataGenerationSessionGetTypeID is unavailable at run time.
func TryVTHDRPerFrameMetadataGenerationSessionGetTypeID() (uint, error) {
	if _vTHDRPerFrameMetadataGenerationSessionGetTypeIDSymbol == 0 {
		return 0, symbolCallError("VTHDRPerFrameMetadataGenerationSessionGetTypeID", "15.0", _vTHDRPerFrameMetadataGenerationSessionGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_vTHDRPerFrameMetadataGenerationSessionGetTypeIDSymbol)
	return uint(_r1), nil
}

// VTHDRPerFrameMetadataGenerationSessionGetTypeID retrieves the Core Foundation type identifier for the session.
//
// It panics if VTHDRPerFrameMetadataGenerationSessionGetTypeID is unavailable at run time;
// use [TryVTHDRPerFrameMetadataGenerationSessionGetTypeID] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTHDRPerFrameMetadataGenerationSessionGetTypeID
func VTHDRPerFrameMetadataGenerationSessionGetTypeID() uint {
	result, callErr := TryVTHDRPerFrameMetadataGenerationSessionGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTIsHardwareDecodeSupportedSymbol uintptr
var _vTIsHardwareDecodeSupportedErr error

// TryVTIsHardwareDecodeSupported is like [VTIsHardwareDecodeSupported] but returns an error
// instead of panicking if VTIsHardwareDecodeSupported is unavailable at run time.
func TryVTIsHardwareDecodeSupported(codecType uint32) (bool, error) {
	if _vTIsHardwareDecodeSupportedSymbol == 0 {
		return false, symbolCallError("VTIsHardwareDecodeSupported", "10.13", _vTIsHardwareDecodeSupportedErr)
	}
	_r1 := appleffi.Call1(_vTIsHardwareDecodeSupportedSymbol, uintptr(codecType))
	return byte(_r1) != 0, nil
}

// VTIsHardwareDecodeSupported returns a Boolean value that indicates whether the current system supports hardware decode for the specified codec.
//
// It panics if VTIsHardwareDecodeSupported is unavailable at run time;
// use [TryVTIsHardwareDecodeSupported] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTIsHardwareDecodeSupported(_:)
func VTIsHardwareDecodeSupported(codecType uint32) bool {
	result, callErr := TryVTIsHardwareDecodeSupported(codecType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTIsStereoMVHEVCDecodeSupportedSymbol uintptr
var _vTIsStereoMVHEVCDecodeSupportedErr error

// TryVTIsStereoMVHEVCDecodeSupported is like [VTIsStereoMVHEVCDecodeSupported] but returns an error
// instead of panicking if VTIsStereoMVHEVCDecodeSupported is unavailable at run time.
func TryVTIsStereoMVHEVCDecodeSupported() (bool, error) {
	if _vTIsStereoMVHEVCDecodeSupportedSymbol == 0 {
		return false, symbolCallError("VTIsStereoMVHEVCDecodeSupported", "14.0", _vTIsStereoMVHEVCDecodeSupportedErr)
	}
	_r1 := appleffi.Call0(_vTIsStereoMVHEVCDecodeSupportedSymbol)
	return byte(_r1) != 0, nil
}

// VTIsStereoMVHEVCDecodeSupported returns a Boolean value that indicates whether the system supports MV-HEVC decoding.
//
// It panics if VTIsStereoMVHEVCDecodeSupported is unavailable at run time;
// use [TryVTIsStereoMVHEVCDecodeSupported] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTIsStereoMVHEVCDecodeSupported()
func VTIsStereoMVHEVCDecodeSupported() bool {
	result, callErr := TryVTIsStereoMVHEVCDecodeSupported()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTIsStereoMVHEVCEncodeSupportedSymbol uintptr
var _vTIsStereoMVHEVCEncodeSupportedErr error

// TryVTIsStereoMVHEVCEncodeSupported is like [VTIsStereoMVHEVCEncodeSupported] but returns an error
// instead of panicking if VTIsStereoMVHEVCEncodeSupported is unavailable at run time.
func TryVTIsStereoMVHEVCEncodeSupported() (bool, error) {
	if _vTIsStereoMVHEVCEncodeSupportedSymbol == 0 {
		return false, symbolCallError("VTIsStereoMVHEVCEncodeSupported", "14.0", _vTIsStereoMVHEVCEncodeSupportedErr)
	}
	_r1 := appleffi.Call0(_vTIsStereoMVHEVCEncodeSupportedSymbol)
	return byte(_r1) != 0, nil
}

// VTIsStereoMVHEVCEncodeSupported returns a Boolean value that indicates whether the system supports MV-HEVC encoding.
//
// It panics if VTIsStereoMVHEVCEncodeSupported is unavailable at run time;
// use [TryVTIsStereoMVHEVCEncodeSupported] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTIsStereoMVHEVCEncodeSupported()
func VTIsStereoMVHEVCEncodeSupported() bool {
	result, callErr := TryVTIsStereoMVHEVCEncodeSupported()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTMotionEstimationSessionCompleteFramesSymbol uintptr
var _vTMotionEstimationSessionCompleteFramesErr error

// TryVTMotionEstimationSessionCompleteFrames is like [VTMotionEstimationSessionCompleteFrames] but returns an error
// instead of panicking if VTMotionEstimationSessionCompleteFrames is unavailable at run time.
func TryVTMotionEstimationSessionCompleteFrames(session VTMotionEstimationSessionRef) (int32, error) {
	if _vTMotionEstimationSessionCompleteFramesSymbol == 0 {
		return 0, symbolCallError("VTMotionEstimationSessionCompleteFrames", "26.0", _vTMotionEstimationSessionCompleteFramesErr)
	}
	_r1 := appleffi.Call1(_vTMotionEstimationSessionCompleteFramesSymbol, uintptr(session))
	return int32(_r1), nil
}

// VTMotionEstimationSessionCompleteFrames directs the motion-estimation session to emit all pending frames and waits for completion.
//
// It panics if VTMotionEstimationSessionCompleteFrames is unavailable at run time;
// use [TryVTMotionEstimationSessionCompleteFrames] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTMotionEstimationSessionCompleteFrames
func VTMotionEstimationSessionCompleteFrames(session VTMotionEstimationSessionRef) int32 {
	result, callErr := TryVTMotionEstimationSessionCompleteFrames(session)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTMotionEstimationSessionCopySourcePixelBufferAttributesSymbol uintptr
var _vTMotionEstimationSessionCopySourcePixelBufferAttributesErr error

// TryVTMotionEstimationSessionCopySourcePixelBufferAttributes is like [VTMotionEstimationSessionCopySourcePixelBufferAttributes] but returns an error
// instead of panicking if VTMotionEstimationSessionCopySourcePixelBufferAttributes is unavailable at run time.
func TryVTMotionEstimationSessionCopySourcePixelBufferAttributes(motionEstimationSession VTMotionEstimationSessionRef, attributesOut *corefoundation.CFDictionaryRef) (int32, error) {
	if _vTMotionEstimationSessionCopySourcePixelBufferAttributesSymbol == 0 {
		return 0, symbolCallError("VTMotionEstimationSessionCopySourcePixelBufferAttributes", "26.0", _vTMotionEstimationSessionCopySourcePixelBufferAttributesErr)
	}
	_r1 := appleffi.Call2(_vTMotionEstimationSessionCopySourcePixelBufferAttributesSymbol, uintptr(motionEstimationSession), uintptr(unsafe.Pointer(attributesOut)))
	return int32(_r1), nil
}

// VTMotionEstimationSessionCopySourcePixelBufferAttributes copies the attributes for source pixel buffers expected by motion-estimation session.
//
// It panics if VTMotionEstimationSessionCopySourcePixelBufferAttributes is unavailable at run time;
// use [TryVTMotionEstimationSessionCopySourcePixelBufferAttributes] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTMotionEstimationSessionCopySourcePixelBufferAttributes
func VTMotionEstimationSessionCopySourcePixelBufferAttributes(motionEstimationSession VTMotionEstimationSessionRef, attributesOut *corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryVTMotionEstimationSessionCopySourcePixelBufferAttributes(motionEstimationSession, attributesOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTMotionEstimationSessionCreateSymbol uintptr
var _vTMotionEstimationSessionCreateErr error

// TryVTMotionEstimationSessionCreate is like [VTMotionEstimationSessionCreate] but returns an error
// instead of panicking if VTMotionEstimationSessionCreate is unavailable at run time.
func TryVTMotionEstimationSessionCreate(allocator corefoundation.CFAllocatorRef, motionVectorProcessorSelectionOptions corefoundation.CFDictionaryRef, width uint32, height uint32, motionEstimationSessionOut *VTMotionEstimationSessionRef) (int32, error) {
	if _vTMotionEstimationSessionCreateSymbol == 0 {
		return 0, symbolCallError("VTMotionEstimationSessionCreate", "26.0", _vTMotionEstimationSessionCreateErr)
	}
	_r1 := appleffi.Call5(_vTMotionEstimationSessionCreateSymbol, uintptr(allocator), uintptr(motionVectorProcessorSelectionOptions), uintptr(width), uintptr(height), uintptr(unsafe.Pointer(motionEstimationSessionOut)))
	return int32(_r1), nil
}

// VTMotionEstimationSessionCreate creates a session you use to generate a pixel buffer of motion vectors from two pixel buffers.
//
// It panics if VTMotionEstimationSessionCreate is unavailable at run time;
// use [TryVTMotionEstimationSessionCreate] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTMotionEstimationSessionCreate
func VTMotionEstimationSessionCreate(allocator corefoundation.CFAllocatorRef, motionVectorProcessorSelectionOptions corefoundation.CFDictionaryRef, width uint32, height uint32, motionEstimationSessionOut *VTMotionEstimationSessionRef) int32 {
	result, callErr := TryVTMotionEstimationSessionCreate(allocator, motionVectorProcessorSelectionOptions, width, height, motionEstimationSessionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTMotionEstimationSessionEstimateMotionVectors func(session VTMotionEstimationSessionRef, referenceImage corevideo.CVPixelBufferRef, currentImage corevideo.CVPixelBufferRef, motionEstimationFrameFlags VTMotionEstimationFrameFlags, additionalFrameOptions corefoundation.CFDictionaryRef, outputHandler unsafe.Pointer) int32
var _vTMotionEstimationSessionEstimateMotionVectorsErr error

// TryVTMotionEstimationSessionEstimateMotionVectors is like [VTMotionEstimationSessionEstimateMotionVectors] but returns an error
// instead of panicking if VTMotionEstimationSessionEstimateMotionVectors is unavailable at run time.
func TryVTMotionEstimationSessionEstimateMotionVectors(session VTMotionEstimationSessionRef, referenceImage corevideo.CVPixelBufferRef, currentImage corevideo.CVPixelBufferRef, motionEstimationFrameFlags VTMotionEstimationFrameFlags, additionalFrameOptions corefoundation.CFDictionaryRef, outputHandler VTMotionEstimationOutputHandler) (int32, error) {
	if _vTMotionEstimationSessionEstimateMotionVectors == nil {
		return 0, symbolCallError("VTMotionEstimationSessionEstimateMotionVectors", "26.0", _vTMotionEstimationSessionEstimateMotionVectorsErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 int32, blockArg1 uint, blockArg2 corefoundation.CFDictionaryRef, blockArg3 corevideo.CVImageBufferRef) {
		outputHandler(blockArg0, blockArg1, blockArg2, blockArg3)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _vTMotionEstimationSessionEstimateMotionVectors(session, referenceImage, currentImage, motionEstimationFrameFlags, additionalFrameOptions, _block0), nil
}

// VTMotionEstimationSessionEstimateMotionVectors creates a new pixel buffer that contains motion vectors between the input pixel buffers.
//
// It panics if VTMotionEstimationSessionEstimateMotionVectors is unavailable at run time;
// use [TryVTMotionEstimationSessionEstimateMotionVectors] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTMotionEstimationSessionEstimateMotionVectors
func VTMotionEstimationSessionEstimateMotionVectors(session VTMotionEstimationSessionRef, referenceImage corevideo.CVPixelBufferRef, currentImage corevideo.CVPixelBufferRef, motionEstimationFrameFlags VTMotionEstimationFrameFlags, additionalFrameOptions corefoundation.CFDictionaryRef, outputHandler VTMotionEstimationOutputHandler) int32 {
	result, callErr := TryVTMotionEstimationSessionEstimateMotionVectors(session, referenceImage, currentImage, motionEstimationFrameFlags, additionalFrameOptions, outputHandler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTMotionEstimationSessionGetTypeIDSymbol uintptr
var _vTMotionEstimationSessionGetTypeIDErr error

// TryVTMotionEstimationSessionGetTypeID is like [VTMotionEstimationSessionGetTypeID] but returns an error
// instead of panicking if VTMotionEstimationSessionGetTypeID is unavailable at run time.
func TryVTMotionEstimationSessionGetTypeID() (uint, error) {
	if _vTMotionEstimationSessionGetTypeIDSymbol == 0 {
		return 0, symbolCallError("VTMotionEstimationSessionGetTypeID", "26.0", _vTMotionEstimationSessionGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_vTMotionEstimationSessionGetTypeIDSymbol)
	return uint(_r1), nil
}

// VTMotionEstimationSessionGetTypeID get the CoreFoundation type identifier for motion-estimation session type.
//
// It panics if VTMotionEstimationSessionGetTypeID is unavailable at run time;
// use [TryVTMotionEstimationSessionGetTypeID] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTMotionEstimationSessionGetTypeID
func VTMotionEstimationSessionGetTypeID() uint {
	result, callErr := TryVTMotionEstimationSessionGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTMotionEstimationSessionInvalidateSymbol uintptr
var _vTMotionEstimationSessionInvalidateErr error

// TryVTMotionEstimationSessionInvalidate is like [VTMotionEstimationSessionInvalidate] but returns an error
// instead of panicking if VTMotionEstimationSessionInvalidate is unavailable at run time.
func TryVTMotionEstimationSessionInvalidate(session VTMotionEstimationSessionRef) error {
	if _vTMotionEstimationSessionInvalidateSymbol == 0 {
		return symbolCallError("VTMotionEstimationSessionInvalidate", "26.0", _vTMotionEstimationSessionInvalidateErr)
	}
	appleffi.Call1(_vTMotionEstimationSessionInvalidateSymbol, uintptr(session))
	return nil
}

// VTMotionEstimationSessionInvalidate tears down a motion-estimation session.
//
// It panics if VTMotionEstimationSessionInvalidate is unavailable at run time;
// use [TryVTMotionEstimationSessionInvalidate] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTMotionEstimationSessionInvalidate
func VTMotionEstimationSessionInvalidate(session VTMotionEstimationSessionRef) {
	if callErr := TryVTMotionEstimationSessionInvalidate(session); callErr != nil {
		panic(callErr)
	}
}

var _vTMultiPassStorageCloseSymbol uintptr
var _vTMultiPassStorageCloseErr error

// TryVTMultiPassStorageClose is like [VTMultiPassStorageClose] but returns an error
// instead of panicking if VTMultiPassStorageClose is unavailable at run time.
func TryVTMultiPassStorageClose(multiPassStorage VTMultiPassStorageRef) (int32, error) {
	if _vTMultiPassStorageCloseSymbol == 0 {
		return 0, symbolCallError("VTMultiPassStorageClose", "10.10", _vTMultiPassStorageCloseErr)
	}
	_r1 := appleffi.Call1(_vTMultiPassStorageCloseSymbol, uintptr(multiPassStorage))
	return int32(_r1), nil
}

// VTMultiPassStorageClose ensures that any pending data is written to the multipass storage file and closes the file.
//
// It panics if VTMultiPassStorageClose is unavailable at run time;
// use [TryVTMultiPassStorageClose] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTMultiPassStorageClose(_:)
func VTMultiPassStorageClose(multiPassStorage VTMultiPassStorageRef) int32 {
	result, callErr := TryVTMultiPassStorageClose(multiPassStorage)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTMultiPassStorageCreate func(allocator corefoundation.CFAllocatorRef, fileURL corefoundation.CFURLRef, timeRange coremedia.CMTimeRange, options corefoundation.CFDictionaryRef, multiPassStorageOut *VTMultiPassStorageRef) int32
var _vTMultiPassStorageCreateErr error

// TryVTMultiPassStorageCreate is like [VTMultiPassStorageCreate] but returns an error
// instead of panicking if VTMultiPassStorageCreate is unavailable at run time.
func TryVTMultiPassStorageCreate(allocator corefoundation.CFAllocatorRef, fileURL corefoundation.CFURLRef, timeRange coremedia.CMTimeRange, options corefoundation.CFDictionaryRef, multiPassStorageOut *VTMultiPassStorageRef) (int32, error) {
	if _vTMultiPassStorageCreate == nil {
		return 0, symbolCallError("VTMultiPassStorageCreate", "10.10", _vTMultiPassStorageCreateErr)
	}
	return _vTMultiPassStorageCreate(allocator, fileURL, timeRange, options, multiPassStorageOut), nil
}

// VTMultiPassStorageCreate creates a multipass storage object using a temporary file.
//
// It panics if VTMultiPassStorageCreate is unavailable at run time;
// use [TryVTMultiPassStorageCreate] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTMultiPassStorageCreate(allocator:fileURL:timeRange:options:multiPassStorageOut:)
func VTMultiPassStorageCreate(allocator corefoundation.CFAllocatorRef, fileURL corefoundation.CFURLRef, timeRange coremedia.CMTimeRange, options corefoundation.CFDictionaryRef, multiPassStorageOut *VTMultiPassStorageRef) int32 {
	result, callErr := TryVTMultiPassStorageCreate(allocator, fileURL, timeRange, options, multiPassStorageOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTMultiPassStorageGetTypeIDSymbol uintptr
var _vTMultiPassStorageGetTypeIDErr error

// TryVTMultiPassStorageGetTypeID is like [VTMultiPassStorageGetTypeID] but returns an error
// instead of panicking if VTMultiPassStorageGetTypeID is unavailable at run time.
func TryVTMultiPassStorageGetTypeID() (uint, error) {
	if _vTMultiPassStorageGetTypeIDSymbol == 0 {
		return 0, symbolCallError("VTMultiPassStorageGetTypeID", "10.10", _vTMultiPassStorageGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_vTMultiPassStorageGetTypeIDSymbol)
	return uint(_r1), nil
}

// VTMultiPassStorageGetTypeID retrieves the Core Foundation type identifier for the multipass storage object.
//
// It panics if VTMultiPassStorageGetTypeID is unavailable at run time;
// use [TryVTMultiPassStorageGetTypeID] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTMultiPassStorageGetTypeID()
func VTMultiPassStorageGetTypeID() uint {
	result, callErr := TryVTMultiPassStorageGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTPixelRotationSessionCreateSymbol uintptr
var _vTPixelRotationSessionCreateErr error

// TryVTPixelRotationSessionCreate is like [VTPixelRotationSessionCreate] but returns an error
// instead of panicking if VTPixelRotationSessionCreate is unavailable at run time.
func TryVTPixelRotationSessionCreate(allocator corefoundation.CFAllocatorRef, pixelRotationSessionOut *VTPixelRotationSessionRef) (int32, error) {
	if _vTPixelRotationSessionCreateSymbol == 0 {
		return 0, symbolCallError("VTPixelRotationSessionCreate", "13.0", _vTPixelRotationSessionCreateErr)
	}
	_r1 := appleffi.Call2(_vTPixelRotationSessionCreateSymbol, uintptr(allocator), uintptr(unsafe.Pointer(pixelRotationSessionOut)))
	return int32(_r1), nil
}

// VTPixelRotationSessionCreate creates a session to rotate images between pixel buffers.
//
// It panics if VTPixelRotationSessionCreate is unavailable at run time;
// use [TryVTPixelRotationSessionCreate] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTPixelRotationSessionCreate(_:_:)
func VTPixelRotationSessionCreate(allocator corefoundation.CFAllocatorRef, pixelRotationSessionOut *VTPixelRotationSessionRef) int32 {
	result, callErr := TryVTPixelRotationSessionCreate(allocator, pixelRotationSessionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTPixelRotationSessionGetTypeIDSymbol uintptr
var _vTPixelRotationSessionGetTypeIDErr error

// TryVTPixelRotationSessionGetTypeID is like [VTPixelRotationSessionGetTypeID] but returns an error
// instead of panicking if VTPixelRotationSessionGetTypeID is unavailable at run time.
func TryVTPixelRotationSessionGetTypeID() (uint, error) {
	if _vTPixelRotationSessionGetTypeIDSymbol == 0 {
		return 0, symbolCallError("VTPixelRotationSessionGetTypeID", "13.0", _vTPixelRotationSessionGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_vTPixelRotationSessionGetTypeIDSymbol)
	return uint(_r1), nil
}

// VTPixelRotationSessionGetTypeID returns the Core Foundation type identifier for the rotation session.
//
// It panics if VTPixelRotationSessionGetTypeID is unavailable at run time;
// use [TryVTPixelRotationSessionGetTypeID] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTPixelRotationSessionGetTypeID()
func VTPixelRotationSessionGetTypeID() uint {
	result, callErr := TryVTPixelRotationSessionGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTPixelRotationSessionInvalidateSymbol uintptr
var _vTPixelRotationSessionInvalidateErr error

// TryVTPixelRotationSessionInvalidate is like [VTPixelRotationSessionInvalidate] but returns an error
// instead of panicking if VTPixelRotationSessionInvalidate is unavailable at run time.
func TryVTPixelRotationSessionInvalidate(session VTPixelRotationSessionRef) error {
	if _vTPixelRotationSessionInvalidateSymbol == 0 {
		return symbolCallError("VTPixelRotationSessionInvalidate", "13.0", _vTPixelRotationSessionInvalidateErr)
	}
	appleffi.Call1(_vTPixelRotationSessionInvalidateSymbol, uintptr(session))
	return nil
}

// VTPixelRotationSessionInvalidate tears down a pixel rotation session.
//
// It panics if VTPixelRotationSessionInvalidate is unavailable at run time;
// use [TryVTPixelRotationSessionInvalidate] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTPixelRotationSessionInvalidate(_:)
func VTPixelRotationSessionInvalidate(session VTPixelRotationSessionRef) {
	if callErr := TryVTPixelRotationSessionInvalidate(session); callErr != nil {
		panic(callErr)
	}
}

var _vTPixelRotationSessionRotateImage func(session VTPixelRotationSessionRef, sourceBuffer corevideo.CVPixelBufferRef, destinationBuffer corevideo.CVPixelBufferRef) int32
var _vTPixelRotationSessionRotateImageErr error

// TryVTPixelRotationSessionRotateImage is like [VTPixelRotationSessionRotateImage] but returns an error
// instead of panicking if VTPixelRotationSessionRotateImage is unavailable at run time.
func TryVTPixelRotationSessionRotateImage(session VTPixelRotationSessionRef, sourceBuffer corevideo.CVPixelBufferRef, destinationBuffer corevideo.CVPixelBufferRef) (int32, error) {
	if _vTPixelRotationSessionRotateImage == nil {
		return 0, symbolCallError("VTPixelRotationSessionRotateImage", "13.0", _vTPixelRotationSessionRotateImageErr)
	}
	return _vTPixelRotationSessionRotateImage(session, sourceBuffer, destinationBuffer), nil
}

// VTPixelRotationSessionRotateImage rotates a source pixel buffer and writes the output to the destination pixel buffer.
//
// It panics if VTPixelRotationSessionRotateImage is unavailable at run time;
// use [TryVTPixelRotationSessionRotateImage] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTPixelRotationSessionRotateImage(_:_:_:)
func VTPixelRotationSessionRotateImage(session VTPixelRotationSessionRef, sourceBuffer corevideo.CVPixelBufferRef, destinationBuffer corevideo.CVPixelBufferRef) int32 {
	result, callErr := TryVTPixelRotationSessionRotateImage(session, sourceBuffer, destinationBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTPixelTransferSessionCreateSymbol uintptr
var _vTPixelTransferSessionCreateErr error

// TryVTPixelTransferSessionCreate is like [VTPixelTransferSessionCreate] but returns an error
// instead of panicking if VTPixelTransferSessionCreate is unavailable at run time.
func TryVTPixelTransferSessionCreate(allocator corefoundation.CFAllocatorRef, pixelTransferSessionOut *VTPixelTransferSessionRef) (int32, error) {
	if _vTPixelTransferSessionCreateSymbol == 0 {
		return 0, symbolCallError("VTPixelTransferSessionCreate", "10.8", _vTPixelTransferSessionCreateErr)
	}
	_r1 := appleffi.Call2(_vTPixelTransferSessionCreateSymbol, uintptr(allocator), uintptr(unsafe.Pointer(pixelTransferSessionOut)))
	return int32(_r1), nil
}

// VTPixelTransferSessionCreate creates a session for transferring images between Core Video image buffers that hold pixels in main memory.
//
// It panics if VTPixelTransferSessionCreate is unavailable at run time;
// use [TryVTPixelTransferSessionCreate] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTPixelTransferSessionCreate(allocator:pixelTransferSessionOut:)
func VTPixelTransferSessionCreate(allocator corefoundation.CFAllocatorRef, pixelTransferSessionOut *VTPixelTransferSessionRef) int32 {
	result, callErr := TryVTPixelTransferSessionCreate(allocator, pixelTransferSessionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTPixelTransferSessionGetTypeIDSymbol uintptr
var _vTPixelTransferSessionGetTypeIDErr error

// TryVTPixelTransferSessionGetTypeID is like [VTPixelTransferSessionGetTypeID] but returns an error
// instead of panicking if VTPixelTransferSessionGetTypeID is unavailable at run time.
func TryVTPixelTransferSessionGetTypeID() (uint, error) {
	if _vTPixelTransferSessionGetTypeIDSymbol == 0 {
		return 0, symbolCallError("VTPixelTransferSessionGetTypeID", "10.8", _vTPixelTransferSessionGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_vTPixelTransferSessionGetTypeIDSymbol)
	return uint(_r1), nil
}

// VTPixelTransferSessionGetTypeID retrieves the Core Foundation type identifier for the pixel transfer session.
//
// It panics if VTPixelTransferSessionGetTypeID is unavailable at run time;
// use [TryVTPixelTransferSessionGetTypeID] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTPixelTransferSessionGetTypeID()
func VTPixelTransferSessionGetTypeID() uint {
	result, callErr := TryVTPixelTransferSessionGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTPixelTransferSessionInvalidateSymbol uintptr
var _vTPixelTransferSessionInvalidateErr error

// TryVTPixelTransferSessionInvalidate is like [VTPixelTransferSessionInvalidate] but returns an error
// instead of panicking if VTPixelTransferSessionInvalidate is unavailable at run time.
func TryVTPixelTransferSessionInvalidate(session VTPixelTransferSessionRef) error {
	if _vTPixelTransferSessionInvalidateSymbol == 0 {
		return symbolCallError("VTPixelTransferSessionInvalidate", "10.8", _vTPixelTransferSessionInvalidateErr)
	}
	appleffi.Call1(_vTPixelTransferSessionInvalidateSymbol, uintptr(session))
	return nil
}

// VTPixelTransferSessionInvalidate tears down a pixel transfer session.
//
// It panics if VTPixelTransferSessionInvalidate is unavailable at run time;
// use [TryVTPixelTransferSessionInvalidate] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTPixelTransferSessionInvalidate(_:)
func VTPixelTransferSessionInvalidate(session VTPixelTransferSessionRef) {
	if callErr := TryVTPixelTransferSessionInvalidate(session); callErr != nil {
		panic(callErr)
	}
}

var _vTPixelTransferSessionTransferImage func(session VTPixelTransferSessionRef, sourceBuffer corevideo.CVPixelBufferRef, destinationBuffer corevideo.CVPixelBufferRef) int32
var _vTPixelTransferSessionTransferImageErr error

// TryVTPixelTransferSessionTransferImage is like [VTPixelTransferSessionTransferImage] but returns an error
// instead of panicking if VTPixelTransferSessionTransferImage is unavailable at run time.
func TryVTPixelTransferSessionTransferImage(session VTPixelTransferSessionRef, sourceBuffer corevideo.CVPixelBufferRef, destinationBuffer corevideo.CVPixelBufferRef) (int32, error) {
	if _vTPixelTransferSessionTransferImage == nil {
		return 0, symbolCallError("VTPixelTransferSessionTransferImage", "10.8", _vTPixelTransferSessionTransferImageErr)
	}
	return _vTPixelTransferSessionTransferImage(session, sourceBuffer, destinationBuffer), nil
}

// VTPixelTransferSessionTransferImage copies and/or converts an image from one pixel buffer to another.
//
// It panics if VTPixelTransferSessionTransferImage is unavailable at run time;
// use [TryVTPixelTransferSessionTransferImage] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTPixelTransferSessionTransferImage(_:from:to:)
func VTPixelTransferSessionTransferImage(session VTPixelTransferSessionRef, sourceBuffer corevideo.CVPixelBufferRef, destinationBuffer corevideo.CVPixelBufferRef) int32 {
	result, callErr := TryVTPixelTransferSessionTransferImage(session, sourceBuffer, destinationBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTRAWProcessingSessionCompleteFramesSymbol uintptr
var _vTRAWProcessingSessionCompleteFramesErr error

// TryVTRAWProcessingSessionCompleteFrames is like [VTRAWProcessingSessionCompleteFrames] but returns an error
// instead of panicking if VTRAWProcessingSessionCompleteFrames is unavailable at run time.
func TryVTRAWProcessingSessionCompleteFrames(session VTRAWProcessingSessionRef) (int32, error) {
	if _vTRAWProcessingSessionCompleteFramesSymbol == 0 {
		return 0, symbolCallError("VTRAWProcessingSessionCompleteFrames", "15.0", _vTRAWProcessingSessionCompleteFramesErr)
	}
	_r1 := appleffi.Call1(_vTRAWProcessingSessionCompleteFramesSymbol, uintptr(session))
	return int32(_r1), nil
}

// VTRAWProcessingSessionCompleteFrames forces the RAW Processor to complete processing frames.
//
// It panics if VTRAWProcessingSessionCompleteFrames is unavailable at run time;
// use [TryVTRAWProcessingSessionCompleteFrames] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTRAWProcessingSessionCompleteFrames
func VTRAWProcessingSessionCompleteFrames(session VTRAWProcessingSessionRef) int32 {
	result, callErr := TryVTRAWProcessingSessionCompleteFrames(session)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTRAWProcessingSessionCopyProcessingParametersSymbol uintptr
var _vTRAWProcessingSessionCopyProcessingParametersErr error

// TryVTRAWProcessingSessionCopyProcessingParameters is like [VTRAWProcessingSessionCopyProcessingParameters] but returns an error
// instead of panicking if VTRAWProcessingSessionCopyProcessingParameters is unavailable at run time.
func TryVTRAWProcessingSessionCopyProcessingParameters(session VTRAWProcessingSessionRef, outParameterArray *corefoundation.CFArrayRef) (int32, error) {
	if _vTRAWProcessingSessionCopyProcessingParametersSymbol == 0 {
		return 0, symbolCallError("VTRAWProcessingSessionCopyProcessingParameters", "15.0", _vTRAWProcessingSessionCopyProcessingParametersErr)
	}
	_r1 := appleffi.Call2(_vTRAWProcessingSessionCopyProcessingParametersSymbol, uintptr(session), uintptr(unsafe.Pointer(outParameterArray)))
	return int32(_r1), nil
}

// VTRAWProcessingSessionCopyProcessingParameters copies an array of dictionaries describing the parameters provided by the RAW Processor for frame processing.
//
// It panics if VTRAWProcessingSessionCopyProcessingParameters is unavailable at run time;
// use [TryVTRAWProcessingSessionCopyProcessingParameters] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTRAWProcessingSessionCopyProcessingParameters
func VTRAWProcessingSessionCopyProcessingParameters(session VTRAWProcessingSessionRef, outParameterArray *corefoundation.CFArrayRef) int32 {
	result, callErr := TryVTRAWProcessingSessionCopyProcessingParameters(session, outParameterArray)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTRAWProcessingSessionCreateSymbol uintptr
var _vTRAWProcessingSessionCreateErr error

// TryVTRAWProcessingSessionCreate is like [VTRAWProcessingSessionCreate] but returns an error
// instead of panicking if VTRAWProcessingSessionCreate is unavailable at run time.
func TryVTRAWProcessingSessionCreate(allocator corefoundation.CFAllocatorRef, formatDescription uintptr, outputPixelBufferAttributes corefoundation.CFDictionaryRef, processingSessionOptions corefoundation.CFDictionaryRef, processingSessionOut *VTRAWProcessingSessionRef) (int32, error) {
	if _vTRAWProcessingSessionCreateSymbol == 0 {
		return 0, symbolCallError("VTRAWProcessingSessionCreate", "15.0", _vTRAWProcessingSessionCreateErr)
	}
	_r1 := appleffi.Call5(_vTRAWProcessingSessionCreateSymbol, uintptr(allocator), formatDescription, uintptr(outputPixelBufferAttributes), uintptr(processingSessionOptions), uintptr(unsafe.Pointer(processingSessionOut)))
	return int32(_r1), nil
}

// VTRAWProcessingSessionCreate creates a RAW video frame processing session.
//
// It panics if VTRAWProcessingSessionCreate is unavailable at run time;
// use [TryVTRAWProcessingSessionCreate] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTRAWProcessingSessionCreate
func VTRAWProcessingSessionCreate(allocator corefoundation.CFAllocatorRef, formatDescription uintptr, outputPixelBufferAttributes corefoundation.CFDictionaryRef, processingSessionOptions corefoundation.CFDictionaryRef, processingSessionOut *VTRAWProcessingSessionRef) int32 {
	result, callErr := TryVTRAWProcessingSessionCreate(allocator, formatDescription, outputPixelBufferAttributes, processingSessionOptions, processingSessionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTRAWProcessingSessionGetTypeIDSymbol uintptr
var _vTRAWProcessingSessionGetTypeIDErr error

// TryVTRAWProcessingSessionGetTypeID is like [VTRAWProcessingSessionGetTypeID] but returns an error
// instead of panicking if VTRAWProcessingSessionGetTypeID is unavailable at run time.
func TryVTRAWProcessingSessionGetTypeID() (uint, error) {
	if _vTRAWProcessingSessionGetTypeIDSymbol == 0 {
		return 0, symbolCallError("VTRAWProcessingSessionGetTypeID", "15.0", _vTRAWProcessingSessionGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_vTRAWProcessingSessionGetTypeIDSymbol)
	return uint(_r1), nil
}

// VTRAWProcessingSessionGetTypeID returns the type identifier for a RAW processing session.
//
// It panics if VTRAWProcessingSessionGetTypeID is unavailable at run time;
// use [TryVTRAWProcessingSessionGetTypeID] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTRAWProcessingSessionGetTypeID
func VTRAWProcessingSessionGetTypeID() uint {
	result, callErr := TryVTRAWProcessingSessionGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTRAWProcessingSessionInvalidateSymbol uintptr
var _vTRAWProcessingSessionInvalidateErr error

// TryVTRAWProcessingSessionInvalidate is like [VTRAWProcessingSessionInvalidate] but returns an error
// instead of panicking if VTRAWProcessingSessionInvalidate is unavailable at run time.
func TryVTRAWProcessingSessionInvalidate(session VTRAWProcessingSessionRef) error {
	if _vTRAWProcessingSessionInvalidateSymbol == 0 {
		return symbolCallError("VTRAWProcessingSessionInvalidate", "15.0", _vTRAWProcessingSessionInvalidateErr)
	}
	appleffi.Call1(_vTRAWProcessingSessionInvalidateSymbol, uintptr(session))
	return nil
}

// VTRAWProcessingSessionInvalidate tears down a RAW processing session.
//
// It panics if VTRAWProcessingSessionInvalidate is unavailable at run time;
// use [TryVTRAWProcessingSessionInvalidate] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTRAWProcessingSessionInvalidate
func VTRAWProcessingSessionInvalidate(session VTRAWProcessingSessionRef) {
	if callErr := TryVTRAWProcessingSessionInvalidate(session); callErr != nil {
		panic(callErr)
	}
}

var _vTRAWProcessingSessionProcessFrame func(session VTRAWProcessingSessionRef, inputPixelBuffer corevideo.CVPixelBufferRef, frameOptions corefoundation.CFDictionaryRef, outputHandler unsafe.Pointer) int32
var _vTRAWProcessingSessionProcessFrameErr error

// TryVTRAWProcessingSessionProcessFrame is like [VTRAWProcessingSessionProcessFrame] but returns an error
// instead of panicking if VTRAWProcessingSessionProcessFrame is unavailable at run time.
func TryVTRAWProcessingSessionProcessFrame(session VTRAWProcessingSessionRef, inputPixelBuffer corevideo.CVPixelBufferRef, frameOptions corefoundation.CFDictionaryRef, outputHandler VTRAWProcessingOutputHandler) (int32, error) {
	if _vTRAWProcessingSessionProcessFrame == nil {
		return 0, symbolCallError("VTRAWProcessingSessionProcessFrame", "15.0", _vTRAWProcessingSessionProcessFrameErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 int32, blockArg1 corevideo.CVImageBufferRef) {
		outputHandler(blockArg0, blockArg1)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _vTRAWProcessingSessionProcessFrame(session, inputPixelBuffer, frameOptions, _block0), nil
}

// VTRAWProcessingSessionProcessFrame submits RAW frames for format-specific processing using sequence and frame level parameters.
//
// It panics if VTRAWProcessingSessionProcessFrame is unavailable at run time;
// use [TryVTRAWProcessingSessionProcessFrame] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTRAWProcessingSessionProcessFrame
func VTRAWProcessingSessionProcessFrame(session VTRAWProcessingSessionRef, inputPixelBuffer corevideo.CVPixelBufferRef, frameOptions corefoundation.CFDictionaryRef, outputHandler VTRAWProcessingOutputHandler) int32 {
	result, callErr := TryVTRAWProcessingSessionProcessFrame(session, inputPixelBuffer, frameOptions, outputHandler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTRAWProcessingSessionSetParameterChangedHander func(session VTRAWProcessingSessionRef, parameterChangeHandler unsafe.Pointer) int32
var _vTRAWProcessingSessionSetParameterChangedHanderErr error

// TryVTRAWProcessingSessionSetParameterChangedHander is like [VTRAWProcessingSessionSetParameterChangedHander] but returns an error
// instead of panicking if VTRAWProcessingSessionSetParameterChangedHander is unavailable at run time.
func TryVTRAWProcessingSessionSetParameterChangedHander(session VTRAWProcessingSessionRef, parameterChangeHandler VTRAWProcessingParameterChangeHandler) (int32, error) {
	if _vTRAWProcessingSessionSetParameterChangedHander == nil {
		return 0, symbolCallError("VTRAWProcessingSessionSetParameterChangedHander", "15.0", _vTRAWProcessingSessionSetParameterChangedHanderErr)
	}
	var _block0 unsafe.Pointer
	if parameterChangeHandler != nil {
		_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 corefoundation.CFArrayRef) { parameterChangeHandler(blockArg0) })
		defer _block0Value.Release()
		_block0 = *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	}
	return _vTRAWProcessingSessionSetParameterChangedHander(session, _block0), nil
}

// VTRAWProcessingSessionSetParameterChangedHander provides a block which will be called when the session changes the set of processing parameters.
//
// It panics if VTRAWProcessingSessionSetParameterChangedHander is unavailable at run time;
// use [TryVTRAWProcessingSessionSetParameterChangedHander] to get an error instead.
//
// Introduced in macOS 15.0.
//
// Deprecated: Deprecated since macOS 26.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTRAWProcessingSessionSetParameterChangedHander
func VTRAWProcessingSessionSetParameterChangedHander(session VTRAWProcessingSessionRef, parameterChangeHandler VTRAWProcessingParameterChangeHandler) int32 {
	result, callErr := TryVTRAWProcessingSessionSetParameterChangedHander(session, parameterChangeHandler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTRAWProcessingSessionSetParameterChangedHandler func(session VTRAWProcessingSessionRef, parameterChangeHandler unsafe.Pointer) int32
var _vTRAWProcessingSessionSetParameterChangedHandlerErr error

// TryVTRAWProcessingSessionSetParameterChangedHandler is like [VTRAWProcessingSessionSetParameterChangedHandler] but returns an error
// instead of panicking if VTRAWProcessingSessionSetParameterChangedHandler is unavailable at run time.
func TryVTRAWProcessingSessionSetParameterChangedHandler(session VTRAWProcessingSessionRef, parameterChangeHandler VTRAWProcessingParameterChangeHandler) (int32, error) {
	if _vTRAWProcessingSessionSetParameterChangedHandler == nil {
		return 0, symbolCallError("VTRAWProcessingSessionSetParameterChangedHandler", "26.0", _vTRAWProcessingSessionSetParameterChangedHandlerErr)
	}
	var _block0 unsafe.Pointer
	if parameterChangeHandler != nil {
		_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 corefoundation.CFArrayRef) { parameterChangeHandler(blockArg0) })
		defer _block0Value.Release()
		_block0 = *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	}
	return _vTRAWProcessingSessionSetParameterChangedHandler(session, _block0), nil
}

// VTRAWProcessingSessionSetParameterChangedHandler.
//
// It panics if VTRAWProcessingSessionSetParameterChangedHandler is unavailable at run time;
// use [TryVTRAWProcessingSessionSetParameterChangedHandler] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTRAWProcessingSessionSetParameterChangedHandler
func VTRAWProcessingSessionSetParameterChangedHandler(session VTRAWProcessingSessionRef, parameterChangeHandler VTRAWProcessingParameterChangeHandler) int32 {
	result, callErr := TryVTRAWProcessingSessionSetParameterChangedHandler(session, parameterChangeHandler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTRAWProcessingSessionSetProcessingParametersSymbol uintptr
var _vTRAWProcessingSessionSetProcessingParametersErr error

// TryVTRAWProcessingSessionSetProcessingParameters is like [VTRAWProcessingSessionSetProcessingParameters] but returns an error
// instead of panicking if VTRAWProcessingSessionSetProcessingParameters is unavailable at run time.
func TryVTRAWProcessingSessionSetProcessingParameters(session VTRAWProcessingSessionRef, processingParameters corefoundation.CFDictionaryRef) (int32, error) {
	if _vTRAWProcessingSessionSetProcessingParametersSymbol == 0 {
		return 0, symbolCallError("VTRAWProcessingSessionSetProcessingParameters", "15.0", _vTRAWProcessingSessionSetProcessingParametersErr)
	}
	_r1 := appleffi.Call2(_vTRAWProcessingSessionSetProcessingParametersSymbol, uintptr(session), uintptr(processingParameters))
	return int32(_r1), nil
}

// VTRAWProcessingSessionSetProcessingParameters sets a collection of RAW Processing parameters.
//
// It panics if VTRAWProcessingSessionSetProcessingParameters is unavailable at run time;
// use [TryVTRAWProcessingSessionSetProcessingParameters] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTRAWProcessingSessionSetProcessingParameters
func VTRAWProcessingSessionSetProcessingParameters(session VTRAWProcessingSessionRef, processingParameters corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryVTRAWProcessingSessionSetProcessingParameters(session, processingParameters)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTRegisterProfessionalVideoWorkflowVideoDecodersSymbol uintptr
var _vTRegisterProfessionalVideoWorkflowVideoDecodersErr error

// TryVTRegisterProfessionalVideoWorkflowVideoDecoders is like [VTRegisterProfessionalVideoWorkflowVideoDecoders] but returns an error
// instead of panicking if VTRegisterProfessionalVideoWorkflowVideoDecoders is unavailable at run time.
func TryVTRegisterProfessionalVideoWorkflowVideoDecoders() error {
	if _vTRegisterProfessionalVideoWorkflowVideoDecodersSymbol == 0 {
		return symbolCallError("VTRegisterProfessionalVideoWorkflowVideoDecoders", "10.9", _vTRegisterProfessionalVideoWorkflowVideoDecodersErr)
	}
	appleffi.Call0(_vTRegisterProfessionalVideoWorkflowVideoDecodersSymbol)
	return nil
}

// VTRegisterProfessionalVideoWorkflowVideoDecoders loads decoders appropriate for the client’s professional video workflows.
//
// It panics if VTRegisterProfessionalVideoWorkflowVideoDecoders is unavailable at run time;
// use [TryVTRegisterProfessionalVideoWorkflowVideoDecoders] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTRegisterProfessionalVideoWorkflowVideoDecoders()
func VTRegisterProfessionalVideoWorkflowVideoDecoders() {
	if callErr := TryVTRegisterProfessionalVideoWorkflowVideoDecoders(); callErr != nil {
		panic(callErr)
	}
}

var _vTRegisterProfessionalVideoWorkflowVideoEncodersSymbol uintptr
var _vTRegisterProfessionalVideoWorkflowVideoEncodersErr error

// TryVTRegisterProfessionalVideoWorkflowVideoEncoders is like [VTRegisterProfessionalVideoWorkflowVideoEncoders] but returns an error
// instead of panicking if VTRegisterProfessionalVideoWorkflowVideoEncoders is unavailable at run time.
func TryVTRegisterProfessionalVideoWorkflowVideoEncoders() error {
	if _vTRegisterProfessionalVideoWorkflowVideoEncodersSymbol == 0 {
		return symbolCallError("VTRegisterProfessionalVideoWorkflowVideoEncoders", "10.10", _vTRegisterProfessionalVideoWorkflowVideoEncodersErr)
	}
	appleffi.Call0(_vTRegisterProfessionalVideoWorkflowVideoEncodersSymbol)
	return nil
}

// VTRegisterProfessionalVideoWorkflowVideoEncoders loads encoders appropriate for the client’s professional video workflows.
//
// It panics if VTRegisterProfessionalVideoWorkflowVideoEncoders is unavailable at run time;
// use [TryVTRegisterProfessionalVideoWorkflowVideoEncoders] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTRegisterProfessionalVideoWorkflowVideoEncoders()
func VTRegisterProfessionalVideoWorkflowVideoEncoders() {
	if callErr := TryVTRegisterProfessionalVideoWorkflowVideoEncoders(); callErr != nil {
		panic(callErr)
	}
}

var _vTRegisterSupplementalVideoDecoderIfAvailableSymbol uintptr
var _vTRegisterSupplementalVideoDecoderIfAvailableErr error

// TryVTRegisterSupplementalVideoDecoderIfAvailable is like [VTRegisterSupplementalVideoDecoderIfAvailable] but returns an error
// instead of panicking if VTRegisterSupplementalVideoDecoderIfAvailable is unavailable at run time.
func TryVTRegisterSupplementalVideoDecoderIfAvailable(codecType uint32) error {
	if _vTRegisterSupplementalVideoDecoderIfAvailableSymbol == 0 {
		return symbolCallError("VTRegisterSupplementalVideoDecoderIfAvailable", "11.0", _vTRegisterSupplementalVideoDecoderIfAvailableErr)
	}
	appleffi.Call1(_vTRegisterSupplementalVideoDecoderIfAvailableSymbol, uintptr(codecType))
	return nil
}

// VTRegisterSupplementalVideoDecoderIfAvailable registers a video decoder for the specified codec type, if one exists on the current system.
//
// It panics if VTRegisterSupplementalVideoDecoderIfAvailable is unavailable at run time;
// use [TryVTRegisterSupplementalVideoDecoderIfAvailable] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTRegisterSupplementalVideoDecoderIfAvailable(_:)
func VTRegisterSupplementalVideoDecoderIfAvailable(codecType uint32) {
	if callErr := TryVTRegisterSupplementalVideoDecoderIfAvailable(codecType); callErr != nil {
		panic(callErr)
	}
}

var _vTSessionCopyProperty func(session VTSessionRef, propertyKey corefoundation.CFStringRef, allocator corefoundation.CFAllocatorRef, propertyValueOut unsafe.Pointer) int32
var _vTSessionCopyPropertyErr error

// TryVTSessionCopyProperty is like [VTSessionCopyProperty] but returns an error
// instead of panicking if VTSessionCopyProperty is unavailable at run time.
func TryVTSessionCopyProperty(session VTSessionRef, propertyKey corefoundation.CFStringRef, allocator corefoundation.CFAllocatorRef, propertyValueOut unsafe.Pointer) (int32, error) {
	if _vTSessionCopyProperty == nil {
		return 0, symbolCallError("VTSessionCopyProperty", "10.8", _vTSessionCopyPropertyErr)
	}
	return _vTSessionCopyProperty(session, propertyKey, allocator, propertyValueOut), nil
}

// VTSessionCopyProperty retrieves a property on a Video Toolbox session.
//
// It panics if VTSessionCopyProperty is unavailable at run time;
// use [TryVTSessionCopyProperty] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTSessionCopyProperty(_:key:allocator:valueOut:)
func VTSessionCopyProperty(session VTSessionRef, propertyKey corefoundation.CFStringRef, allocator corefoundation.CFAllocatorRef, propertyValueOut unsafe.Pointer) int32 {
	result, callErr := TryVTSessionCopyProperty(session, propertyKey, allocator, propertyValueOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTSessionCopySerializableProperties func(session VTSessionRef, allocator corefoundation.CFAllocatorRef, dictionaryOut *corefoundation.CFDictionaryRef) int32
var _vTSessionCopySerializablePropertiesErr error

// TryVTSessionCopySerializableProperties is like [VTSessionCopySerializableProperties] but returns an error
// instead of panicking if VTSessionCopySerializableProperties is unavailable at run time.
func TryVTSessionCopySerializableProperties(session VTSessionRef, allocator corefoundation.CFAllocatorRef, dictionaryOut *corefoundation.CFDictionaryRef) (int32, error) {
	if _vTSessionCopySerializableProperties == nil {
		return 0, symbolCallError("VTSessionCopySerializableProperties", "10.8", _vTSessionCopySerializablePropertiesErr)
	}
	return _vTSessionCopySerializableProperties(session, allocator, dictionaryOut), nil
}

// VTSessionCopySerializableProperties retrieves the set of serializable property keys and their current values.
//
// It panics if VTSessionCopySerializableProperties is unavailable at run time;
// use [TryVTSessionCopySerializableProperties] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTSessionCopySerializableProperties(_:allocator:dictionaryOut:)
func VTSessionCopySerializableProperties(session VTSessionRef, allocator corefoundation.CFAllocatorRef, dictionaryOut *corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryVTSessionCopySerializableProperties(session, allocator, dictionaryOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTSessionCopySupportedPropertyDictionary func(session VTSessionRef, supportedPropertyDictionaryOut *corefoundation.CFDictionaryRef) int32
var _vTSessionCopySupportedPropertyDictionaryErr error

// TryVTSessionCopySupportedPropertyDictionary is like [VTSessionCopySupportedPropertyDictionary] but returns an error
// instead of panicking if VTSessionCopySupportedPropertyDictionary is unavailable at run time.
func TryVTSessionCopySupportedPropertyDictionary(session VTSessionRef, supportedPropertyDictionaryOut *corefoundation.CFDictionaryRef) (int32, error) {
	if _vTSessionCopySupportedPropertyDictionary == nil {
		return 0, symbolCallError("VTSessionCopySupportedPropertyDictionary", "10.8", _vTSessionCopySupportedPropertyDictionaryErr)
	}
	return _vTSessionCopySupportedPropertyDictionary(session, supportedPropertyDictionaryOut), nil
}

// VTSessionCopySupportedPropertyDictionary retrieves a dictionary enumerating all the supported properties of a video toolbox session.
//
// It panics if VTSessionCopySupportedPropertyDictionary is unavailable at run time;
// use [TryVTSessionCopySupportedPropertyDictionary] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTSessionCopySupportedPropertyDictionary(_:supportedPropertyDictionaryOut:)
func VTSessionCopySupportedPropertyDictionary(session VTSessionRef, supportedPropertyDictionaryOut *corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryVTSessionCopySupportedPropertyDictionary(session, supportedPropertyDictionaryOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTSessionSetProperties func(session VTSessionRef, propertyDictionary corefoundation.CFDictionaryRef) int32
var _vTSessionSetPropertiesErr error

// TryVTSessionSetProperties is like [VTSessionSetProperties] but returns an error
// instead of panicking if VTSessionSetProperties is unavailable at run time.
func TryVTSessionSetProperties(session VTSessionRef, propertyDictionary corefoundation.CFDictionaryRef) (int32, error) {
	if _vTSessionSetProperties == nil {
		return 0, symbolCallError("VTSessionSetProperties", "10.8", _vTSessionSetPropertiesErr)
	}
	return _vTSessionSetProperties(session, propertyDictionary), nil
}

// VTSessionSetProperties sets multiple properties at once.
//
// It panics if VTSessionSetProperties is unavailable at run time;
// use [TryVTSessionSetProperties] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTSessionSetProperties(_:propertyDictionary:)
func VTSessionSetProperties(session VTSessionRef, propertyDictionary corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryVTSessionSetProperties(session, propertyDictionary)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vTSessionSetProperty func(session VTSessionRef, propertyKey corefoundation.CFStringRef, propertyValue corefoundation.CFTypeRef) int32
var _vTSessionSetPropertyErr error

// TryVTSessionSetProperty is like [VTSessionSetProperty] but returns an error
// instead of panicking if VTSessionSetProperty is unavailable at run time.
func TryVTSessionSetProperty(session VTSessionRef, propertyKey corefoundation.CFStringRef, propertyValue corefoundation.CFTypeRef) (int32, error) {
	if _vTSessionSetProperty == nil {
		return 0, symbolCallError("VTSessionSetProperty", "10.8", _vTSessionSetPropertyErr)
	}
	return _vTSessionSetProperty(session, propertyKey, propertyValue), nil
}

// VTSessionSetProperty sets a property on a VideoToolbox session.
//
// It panics if VTSessionSetProperty is unavailable at run time;
// use [TryVTSessionSetProperty] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/VideoToolbox/VTSessionSetProperty(_:key:value:)
func VTSessionSetProperty(session VTSessionRef, propertyKey corefoundation.CFStringRef, propertyValue corefoundation.CFTypeRef) int32 {
	result, callErr := TryVTSessionSetProperty(session, propertyKey, propertyValue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_vTCompressionSessionBeginPassSymbol, &_vTCompressionSessionBeginPassErr, frameworkHandle, "VTCompressionSessionBeginPass", "10.10")
	registerFunc(&_vTCompressionSessionCompleteFrames, &_vTCompressionSessionCompleteFramesErr, frameworkHandle, "VTCompressionSessionCompleteFrames", "10.8")
	registerFunc(&_vTCompressionSessionCreate, &_vTCompressionSessionCreateErr, frameworkHandle, "VTCompressionSessionCreate", "10.8")
	registerFunc(&_vTCompressionSessionEncodeFrame, &_vTCompressionSessionEncodeFrameErr, frameworkHandle, "VTCompressionSessionEncodeFrame", "10.8")
	registerFunc(&_vTCompressionSessionEncodeFrameWithOutputHandler, &_vTCompressionSessionEncodeFrameWithOutputHandlerErr, frameworkHandle, "VTCompressionSessionEncodeFrameWithOutputHandler", "10.11")
	registerFunc(&_vTCompressionSessionEncodeMultiImageFrame, &_vTCompressionSessionEncodeMultiImageFrameErr, frameworkHandle, "VTCompressionSessionEncodeMultiImageFrame", "14.0")
	registerFunc(&_vTCompressionSessionEncodeMultiImageFrameWithOutputHandler, &_vTCompressionSessionEncodeMultiImageFrameWithOutputHandlerErr, frameworkHandle, "VTCompressionSessionEncodeMultiImageFrameWithOutputHandler", "14.0")
	registerSymbol(&_vTCompressionSessionEndPassSymbol, &_vTCompressionSessionEndPassErr, frameworkHandle, "VTCompressionSessionEndPass", "10.10")
	registerSymbol(&_vTCompressionSessionGetPixelBufferPoolSymbol, &_vTCompressionSessionGetPixelBufferPoolErr, frameworkHandle, "VTCompressionSessionGetPixelBufferPool", "10.8")
	registerSymbol(&_vTCompressionSessionGetTimeRangesForNextPassSymbol, &_vTCompressionSessionGetTimeRangesForNextPassErr, frameworkHandle, "VTCompressionSessionGetTimeRangesForNextPass", "10.10")
	registerSymbol(&_vTCompressionSessionGetTypeIDSymbol, &_vTCompressionSessionGetTypeIDErr, frameworkHandle, "VTCompressionSessionGetTypeID", "10.8")
	registerSymbol(&_vTCompressionSessionInvalidateSymbol, &_vTCompressionSessionInvalidateErr, frameworkHandle, "VTCompressionSessionInvalidate", "10.8")
	registerSymbol(&_vTCompressionSessionPrepareToEncodeFramesSymbol, &_vTCompressionSessionPrepareToEncodeFramesErr, frameworkHandle, "VTCompressionSessionPrepareToEncodeFrames", "10.9")
	registerSymbol(&_vTCopyRAWProcessorExtensionPropertiesSymbol, &_vTCopyRAWProcessorExtensionPropertiesErr, frameworkHandle, "VTCopyRAWProcessorExtensionProperties", "15.0")
	registerSymbol(&_vTCopySupportedPropertyDictionaryForEncoderSymbol, &_vTCopySupportedPropertyDictionaryForEncoderErr, frameworkHandle, "VTCopySupportedPropertyDictionaryForEncoder", "10.13")
	registerSymbol(&_vTCopyVideoDecoderExtensionPropertiesSymbol, &_vTCopyVideoDecoderExtensionPropertiesErr, frameworkHandle, "VTCopyVideoDecoderExtensionProperties", "15.0")
	registerSymbol(&_vTCopyVideoEncoderListSymbol, &_vTCopyVideoEncoderListErr, frameworkHandle, "VTCopyVideoEncoderList", "10.8")
	registerFunc(&_vTCreateCGImageFromCVPixelBuffer, &_vTCreateCGImageFromCVPixelBufferErr, frameworkHandle, "VTCreateCGImageFromCVPixelBuffer", "10.11")
	registerSymbol(&_vTDecompressionSessionCanAcceptFormatDescriptionSymbol, &_vTDecompressionSessionCanAcceptFormatDescriptionErr, frameworkHandle, "VTDecompressionSessionCanAcceptFormatDescription", "10.8")
	registerSymbol(&_vTDecompressionSessionCopyBlackPixelBufferSymbol, &_vTDecompressionSessionCopyBlackPixelBufferErr, frameworkHandle, "VTDecompressionSessionCopyBlackPixelBuffer", "10.8")
	registerSymbol(&_vTDecompressionSessionCreateSymbol, &_vTDecompressionSessionCreateErr, frameworkHandle, "VTDecompressionSessionCreate", "10.8")
	registerSymbol(&_vTDecompressionSessionDecodeFrameSymbol, &_vTDecompressionSessionDecodeFrameErr, frameworkHandle, "VTDecompressionSessionDecodeFrame", "10.8")
	registerFunc(&_vTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandler, &_vTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandlerErr, frameworkHandle, "VTDecompressionSessionDecodeFrameWithMultiImageCapableOutputHandler", "14.0")
	registerSymbol(&_vTDecompressionSessionDecodeFrameWithOptionsSymbol, &_vTDecompressionSessionDecodeFrameWithOptionsErr, frameworkHandle, "VTDecompressionSessionDecodeFrameWithOptions", "15.0")
	registerFunc(&_vTDecompressionSessionDecodeFrameWithOptionsAndOutputHandler, &_vTDecompressionSessionDecodeFrameWithOptionsAndOutputHandlerErr, frameworkHandle, "VTDecompressionSessionDecodeFrameWithOptionsAndOutputHandler", "15.0")
	registerFunc(&_vTDecompressionSessionDecodeFrameWithOutputHandler, &_vTDecompressionSessionDecodeFrameWithOutputHandlerErr, frameworkHandle, "VTDecompressionSessionDecodeFrameWithOutputHandler", "10.11")
	registerSymbol(&_vTDecompressionSessionFinishDelayedFramesSymbol, &_vTDecompressionSessionFinishDelayedFramesErr, frameworkHandle, "VTDecompressionSessionFinishDelayedFrames", "10.8")
	registerSymbol(&_vTDecompressionSessionGetTypeIDSymbol, &_vTDecompressionSessionGetTypeIDErr, frameworkHandle, "VTDecompressionSessionGetTypeID", "10.8")
	registerSymbol(&_vTDecompressionSessionInvalidateSymbol, &_vTDecompressionSessionInvalidateErr, frameworkHandle, "VTDecompressionSessionInvalidate", "10.8")
	registerFunc(&_vTDecompressionSessionSetMultiImageCallback, &_vTDecompressionSessionSetMultiImageCallbackErr, frameworkHandle, "VTDecompressionSessionSetMultiImageCallback", "14.0")
	registerSymbol(&_vTDecompressionSessionWaitForAsynchronousFramesSymbol, &_vTDecompressionSessionWaitForAsynchronousFramesErr, frameworkHandle, "VTDecompressionSessionWaitForAsynchronousFrames", "10.8")
	registerSymbol(&_vTFrameSiloAddSampleBufferSymbol, &_vTFrameSiloAddSampleBufferErr, frameworkHandle, "VTFrameSiloAddSampleBuffer", "10.10")
	registerFunc(&_vTFrameSiloCallBlockForEachSampleBuffer, &_vTFrameSiloCallBlockForEachSampleBufferErr, frameworkHandle, "VTFrameSiloCallBlockForEachSampleBuffer", "10.10")
	registerFunc(&_vTFrameSiloCallFunctionForEachSampleBuffer, &_vTFrameSiloCallFunctionForEachSampleBufferErr, frameworkHandle, "VTFrameSiloCallFunctionForEachSampleBuffer", "10.10")
	registerFunc(&_vTFrameSiloCreate, &_vTFrameSiloCreateErr, frameworkHandle, "VTFrameSiloCreate", "10.10")
	registerSymbol(&_vTFrameSiloGetProgressOfCurrentPassSymbol, &_vTFrameSiloGetProgressOfCurrentPassErr, frameworkHandle, "VTFrameSiloGetProgressOfCurrentPass", "10.10")
	registerSymbol(&_vTFrameSiloGetTypeIDSymbol, &_vTFrameSiloGetTypeIDErr, frameworkHandle, "VTFrameSiloGetTypeID", "10.10")
	registerSymbol(&_vTFrameSiloSetTimeRangesForNextPassSymbol, &_vTFrameSiloSetTimeRangesForNextPassErr, frameworkHandle, "VTFrameSiloSetTimeRangesForNextPass", "10.10")
	registerFunc(&_vTHDRPerFrameMetadataGenerationSessionAttachMetadata, &_vTHDRPerFrameMetadataGenerationSessionAttachMetadataErr, frameworkHandle, "VTHDRPerFrameMetadataGenerationSessionAttachMetadata", "15.0")
	registerSymbol(&_vTHDRPerFrameMetadataGenerationSessionCreateSymbol, &_vTHDRPerFrameMetadataGenerationSessionCreateErr, frameworkHandle, "VTHDRPerFrameMetadataGenerationSessionCreate", "15.0")
	registerSymbol(&_vTHDRPerFrameMetadataGenerationSessionGetTypeIDSymbol, &_vTHDRPerFrameMetadataGenerationSessionGetTypeIDErr, frameworkHandle, "VTHDRPerFrameMetadataGenerationSessionGetTypeID", "15.0")
	registerSymbol(&_vTIsHardwareDecodeSupportedSymbol, &_vTIsHardwareDecodeSupportedErr, frameworkHandle, "VTIsHardwareDecodeSupported", "10.13")
	registerSymbol(&_vTIsStereoMVHEVCDecodeSupportedSymbol, &_vTIsStereoMVHEVCDecodeSupportedErr, frameworkHandle, "VTIsStereoMVHEVCDecodeSupported", "14.0")
	registerSymbol(&_vTIsStereoMVHEVCEncodeSupportedSymbol, &_vTIsStereoMVHEVCEncodeSupportedErr, frameworkHandle, "VTIsStereoMVHEVCEncodeSupported", "14.0")
	registerSymbol(&_vTMotionEstimationSessionCompleteFramesSymbol, &_vTMotionEstimationSessionCompleteFramesErr, frameworkHandle, "VTMotionEstimationSessionCompleteFrames", "26.0")
	registerSymbol(&_vTMotionEstimationSessionCopySourcePixelBufferAttributesSymbol, &_vTMotionEstimationSessionCopySourcePixelBufferAttributesErr, frameworkHandle, "VTMotionEstimationSessionCopySourcePixelBufferAttributes", "26.0")
	registerSymbol(&_vTMotionEstimationSessionCreateSymbol, &_vTMotionEstimationSessionCreateErr, frameworkHandle, "VTMotionEstimationSessionCreate", "26.0")
	registerFunc(&_vTMotionEstimationSessionEstimateMotionVectors, &_vTMotionEstimationSessionEstimateMotionVectorsErr, frameworkHandle, "VTMotionEstimationSessionEstimateMotionVectors", "26.0")
	registerSymbol(&_vTMotionEstimationSessionGetTypeIDSymbol, &_vTMotionEstimationSessionGetTypeIDErr, frameworkHandle, "VTMotionEstimationSessionGetTypeID", "26.0")
	registerSymbol(&_vTMotionEstimationSessionInvalidateSymbol, &_vTMotionEstimationSessionInvalidateErr, frameworkHandle, "VTMotionEstimationSessionInvalidate", "26.0")
	registerSymbol(&_vTMultiPassStorageCloseSymbol, &_vTMultiPassStorageCloseErr, frameworkHandle, "VTMultiPassStorageClose", "10.10")
	registerFunc(&_vTMultiPassStorageCreate, &_vTMultiPassStorageCreateErr, frameworkHandle, "VTMultiPassStorageCreate", "10.10")
	registerSymbol(&_vTMultiPassStorageGetTypeIDSymbol, &_vTMultiPassStorageGetTypeIDErr, frameworkHandle, "VTMultiPassStorageGetTypeID", "10.10")
	registerSymbol(&_vTPixelRotationSessionCreateSymbol, &_vTPixelRotationSessionCreateErr, frameworkHandle, "VTPixelRotationSessionCreate", "13.0")
	registerSymbol(&_vTPixelRotationSessionGetTypeIDSymbol, &_vTPixelRotationSessionGetTypeIDErr, frameworkHandle, "VTPixelRotationSessionGetTypeID", "13.0")
	registerSymbol(&_vTPixelRotationSessionInvalidateSymbol, &_vTPixelRotationSessionInvalidateErr, frameworkHandle, "VTPixelRotationSessionInvalidate", "13.0")
	registerFunc(&_vTPixelRotationSessionRotateImage, &_vTPixelRotationSessionRotateImageErr, frameworkHandle, "VTPixelRotationSessionRotateImage", "13.0")
	registerSymbol(&_vTPixelTransferSessionCreateSymbol, &_vTPixelTransferSessionCreateErr, frameworkHandle, "VTPixelTransferSessionCreate", "10.8")
	registerSymbol(&_vTPixelTransferSessionGetTypeIDSymbol, &_vTPixelTransferSessionGetTypeIDErr, frameworkHandle, "VTPixelTransferSessionGetTypeID", "10.8")
	registerSymbol(&_vTPixelTransferSessionInvalidateSymbol, &_vTPixelTransferSessionInvalidateErr, frameworkHandle, "VTPixelTransferSessionInvalidate", "10.8")
	registerFunc(&_vTPixelTransferSessionTransferImage, &_vTPixelTransferSessionTransferImageErr, frameworkHandle, "VTPixelTransferSessionTransferImage", "10.8")
	registerSymbol(&_vTRAWProcessingSessionCompleteFramesSymbol, &_vTRAWProcessingSessionCompleteFramesErr, frameworkHandle, "VTRAWProcessingSessionCompleteFrames", "15.0")
	registerSymbol(&_vTRAWProcessingSessionCopyProcessingParametersSymbol, &_vTRAWProcessingSessionCopyProcessingParametersErr, frameworkHandle, "VTRAWProcessingSessionCopyProcessingParameters", "15.0")
	registerSymbol(&_vTRAWProcessingSessionCreateSymbol, &_vTRAWProcessingSessionCreateErr, frameworkHandle, "VTRAWProcessingSessionCreate", "15.0")
	registerSymbol(&_vTRAWProcessingSessionGetTypeIDSymbol, &_vTRAWProcessingSessionGetTypeIDErr, frameworkHandle, "VTRAWProcessingSessionGetTypeID", "15.0")
	registerSymbol(&_vTRAWProcessingSessionInvalidateSymbol, &_vTRAWProcessingSessionInvalidateErr, frameworkHandle, "VTRAWProcessingSessionInvalidate", "15.0")
	registerFunc(&_vTRAWProcessingSessionProcessFrame, &_vTRAWProcessingSessionProcessFrameErr, frameworkHandle, "VTRAWProcessingSessionProcessFrame", "15.0")
	registerFunc(&_vTRAWProcessingSessionSetParameterChangedHander, &_vTRAWProcessingSessionSetParameterChangedHanderErr, frameworkHandle, "VTRAWProcessingSessionSetParameterChangedHander", "15.0")
	registerFunc(&_vTRAWProcessingSessionSetParameterChangedHandler, &_vTRAWProcessingSessionSetParameterChangedHandlerErr, frameworkHandle, "VTRAWProcessingSessionSetParameterChangedHandler", "26.0")
	registerSymbol(&_vTRAWProcessingSessionSetProcessingParametersSymbol, &_vTRAWProcessingSessionSetProcessingParametersErr, frameworkHandle, "VTRAWProcessingSessionSetProcessingParameters", "15.0")
	registerSymbol(&_vTRegisterProfessionalVideoWorkflowVideoDecodersSymbol, &_vTRegisterProfessionalVideoWorkflowVideoDecodersErr, frameworkHandle, "VTRegisterProfessionalVideoWorkflowVideoDecoders", "10.9")
	registerSymbol(&_vTRegisterProfessionalVideoWorkflowVideoEncodersSymbol, &_vTRegisterProfessionalVideoWorkflowVideoEncodersErr, frameworkHandle, "VTRegisterProfessionalVideoWorkflowVideoEncoders", "10.10")
	registerSymbol(&_vTRegisterSupplementalVideoDecoderIfAvailableSymbol, &_vTRegisterSupplementalVideoDecoderIfAvailableErr, frameworkHandle, "VTRegisterSupplementalVideoDecoderIfAvailable", "11.0")
	registerFunc(&_vTSessionCopyProperty, &_vTSessionCopyPropertyErr, frameworkHandle, "VTSessionCopyProperty", "10.8")
	registerFunc(&_vTSessionCopySerializableProperties, &_vTSessionCopySerializablePropertiesErr, frameworkHandle, "VTSessionCopySerializableProperties", "10.8")
	registerFunc(&_vTSessionCopySupportedPropertyDictionary, &_vTSessionCopySupportedPropertyDictionaryErr, frameworkHandle, "VTSessionCopySupportedPropertyDictionary", "10.8")
	registerFunc(&_vTSessionSetProperties, &_vTSessionSetPropertiesErr, frameworkHandle, "VTSessionSetProperties", "10.8")
	registerFunc(&_vTSessionSetProperty, &_vTSessionSetPropertyErr, frameworkHandle, "VTSessionSetProperty", "10.8")
}
