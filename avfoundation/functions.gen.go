// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coremedia"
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
		return fmt.Sprintf("AVFoundation: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("AVFoundation: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("AVFoundation: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("AVFoundation: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in AVFoundation, whether or not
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
		return 0, fmt.Errorf("AVFoundation: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the AVFoundation C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the AVFoundation C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the AVFoundation symbol name into fptr, which must be a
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
			err = fmt.Errorf("AVFoundation: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _aVCaptionDimensionMake func(value float64, units AVCaptionUnitsType) AVCaptionDimension
var _aVCaptionDimensionMakeErr error

// TryAVCaptionDimensionMake is like [AVCaptionDimensionMake] but returns an error
// instead of panicking if AVCaptionDimensionMake is unavailable at run time.
func TryAVCaptionDimensionMake(value float64, units AVCaptionUnitsType) (AVCaptionDimension, error) {
	if _aVCaptionDimensionMake == nil {
		return AVCaptionDimension{}, symbolCallError("AVCaptionDimensionMake", "12.0", _aVCaptionDimensionMakeErr)
	}
	return _aVCaptionDimensionMake(value, units), nil
}

// AVCaptionDimensionMake creates a caption dimension with a value and unit type.
//
// It panics if AVCaptionDimensionMake is unavailable at run time;
// use [TryAVCaptionDimensionMake] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptionDimensionMake
func AVCaptionDimensionMake(value float64, units AVCaptionUnitsType) AVCaptionDimension {
	result, callErr := TryAVCaptionDimensionMake(value, units)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aVCaptionPointMake func(x AVCaptionDimension, y AVCaptionDimension) AVCaptionPoint
var _aVCaptionPointMakeErr error

// TryAVCaptionPointMake is like [AVCaptionPointMake] but returns an error
// instead of panicking if AVCaptionPointMake is unavailable at run time.
func TryAVCaptionPointMake(x AVCaptionDimension, y AVCaptionDimension) (AVCaptionPoint, error) {
	if _aVCaptionPointMake == nil {
		return AVCaptionPoint{}, symbolCallError("AVCaptionPointMake", "12.0", _aVCaptionPointMakeErr)
	}
	return _aVCaptionPointMake(x, y), nil
}

// AVCaptionPointMake creates a caption point with the specified x and y positions.
//
// It panics if AVCaptionPointMake is unavailable at run time;
// use [TryAVCaptionPointMake] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptionPointMake
func AVCaptionPointMake(x AVCaptionDimension, y AVCaptionDimension) AVCaptionPoint {
	result, callErr := TryAVCaptionPointMake(x, y)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aVCaptionSizeMake func(width AVCaptionDimension, height AVCaptionDimension) AVCaptionSize
var _aVCaptionSizeMakeErr error

// TryAVCaptionSizeMake is like [AVCaptionSizeMake] but returns an error
// instead of panicking if AVCaptionSizeMake is unavailable at run time.
func TryAVCaptionSizeMake(width AVCaptionDimension, height AVCaptionDimension) (AVCaptionSize, error) {
	if _aVCaptionSizeMake == nil {
		return AVCaptionSize{}, symbolCallError("AVCaptionSizeMake", "12.0", _aVCaptionSizeMakeErr)
	}
	return _aVCaptionSizeMake(width, height), nil
}

// AVCaptionSizeMake creates a caption size with the specified width and height.
//
// It panics if AVCaptionSizeMake is unavailable at run time;
// use [TryAVCaptionSizeMake] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptionSizeMake
func AVCaptionSizeMake(width AVCaptionDimension, height AVCaptionDimension) AVCaptionSize {
	result, callErr := TryAVCaptionSizeMake(width, height)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aVCaptureReactionSystemImageNameForType func(reactionType AVCaptureReactionType) *foundation.NSString
var _aVCaptureReactionSystemImageNameForTypeErr error

// TryAVCaptureReactionSystemImageNameForType is like [AVCaptureReactionSystemImageNameForType] but returns an error
// instead of panicking if AVCaptureReactionSystemImageNameForType is unavailable at run time.
func TryAVCaptureReactionSystemImageNameForType(reactionType AVCaptureReactionType) (*foundation.NSString, error) {
	if _aVCaptureReactionSystemImageNameForType == nil {
		return nil, symbolCallError("AVCaptureReactionSystemImageNameForType", "14.0", _aVCaptureReactionSystemImageNameForTypeErr)
	}
	return _aVCaptureReactionSystemImageNameForType(reactionType), nil
}

// AVCaptureReactionSystemImageNameForType returns the name of a system image that displays the recommended iconography for a specified reaction type.
//
// It panics if AVCaptureReactionSystemImageNameForType is unavailable at run time;
// use [TryAVCaptureReactionSystemImageNameForType] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureReactionType/systemImageName
func AVCaptureReactionSystemImageNameForType(reactionType AVCaptureReactionType) *foundation.NSString {
	result, callErr := TryAVCaptureReactionSystemImageNameForType(reactionType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aVCaptureTimecodeAdvancedByFrames func(timecode AVCaptureTimecode, framesToAdd int64) AVCaptureTimecode
var _aVCaptureTimecodeAdvancedByFramesErr error

// TryAVCaptureTimecodeAdvancedByFrames is like [AVCaptureTimecodeAdvancedByFrames] but returns an error
// instead of panicking if AVCaptureTimecodeAdvancedByFrames is unavailable at run time.
func TryAVCaptureTimecodeAdvancedByFrames(timecode AVCaptureTimecode, framesToAdd int64) (AVCaptureTimecode, error) {
	if _aVCaptureTimecodeAdvancedByFrames == nil {
		return AVCaptureTimecode{}, symbolCallError("AVCaptureTimecodeAdvancedByFrames", "26.0", _aVCaptureTimecodeAdvancedByFramesErr)
	}
	return _aVCaptureTimecodeAdvancedByFrames(timecode, framesToAdd), nil
}

// AVCaptureTimecodeAdvancedByFrames generates a new timecode by adding a specified number of frames to the given timecode, handling overflow for seconds, minutes, and hours.
//
// It panics if AVCaptureTimecodeAdvancedByFrames is unavailable at run time;
// use [TryAVCaptureTimecodeAdvancedByFrames] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureTimecode/advanced(_:by:)
func AVCaptureTimecodeAdvancedByFrames(timecode AVCaptureTimecode, framesToAdd int64) AVCaptureTimecode {
	result, callErr := TryAVCaptureTimecodeAdvancedByFrames(timecode, framesToAdd)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStamp func(timecode AVCaptureTimecode, presentationTimeStamp coremedia.CMTime) uintptr
var _aVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStampErr error

// TryAVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStamp is like [AVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStamp] but returns an error
// instead of panicking if AVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStamp is unavailable at run time.
func TryAVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStamp(timecode AVCaptureTimecode, presentationTimeStamp coremedia.CMTime) (uintptr, error) {
	if _aVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStamp == nil {
		return 0, symbolCallError("AVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStamp", "26.0", _aVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStampErr)
	}
	return _aVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStamp(timecode, presentationTimeStamp), nil
}

// AVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStamp creates a sample buffer containing Timecode Media Description metadata for integration with a video track.
//
// It panics if AVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStamp is unavailable at run time;
// use [TryAVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStamp] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureTimecode/createMetadataSampleBuffer(from:associatedWithPresentationTimeStamp:)
func AVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStamp(timecode AVCaptureTimecode, presentationTimeStamp coremedia.CMTime) uintptr {
	result, callErr := TryAVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStamp(timecode, presentationTimeStamp)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aVCaptureTimecodeCreateMetadataSampleBufferForDuration func(timecode AVCaptureTimecode, duration coremedia.CMTime) uintptr
var _aVCaptureTimecodeCreateMetadataSampleBufferForDurationErr error

// TryAVCaptureTimecodeCreateMetadataSampleBufferForDuration is like [AVCaptureTimecodeCreateMetadataSampleBufferForDuration] but returns an error
// instead of panicking if AVCaptureTimecodeCreateMetadataSampleBufferForDuration is unavailable at run time.
func TryAVCaptureTimecodeCreateMetadataSampleBufferForDuration(timecode AVCaptureTimecode, duration coremedia.CMTime) (uintptr, error) {
	if _aVCaptureTimecodeCreateMetadataSampleBufferForDuration == nil {
		return 0, symbolCallError("AVCaptureTimecodeCreateMetadataSampleBufferForDuration", "26.0", _aVCaptureTimecodeCreateMetadataSampleBufferForDurationErr)
	}
	return _aVCaptureTimecodeCreateMetadataSampleBufferForDuration(timecode, duration), nil
}

// AVCaptureTimecodeCreateMetadataSampleBufferForDuration creates a sample buffer containing Timecode Media Description metadata for a specified duration.
//
// It panics if AVCaptureTimecodeCreateMetadataSampleBufferForDuration is unavailable at run time;
// use [TryAVCaptureTimecodeCreateMetadataSampleBufferForDuration] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureTimecode/createMetadataSampleBuffer(from:forDuration:)
func AVCaptureTimecodeCreateMetadataSampleBufferForDuration(timecode AVCaptureTimecode, duration coremedia.CMTime) uintptr {
	result, callErr := TryAVCaptureTimecodeCreateMetadataSampleBufferForDuration(timecode, duration)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aVMakeRectWithAspectRatioInsideRect func(aspectRatio corefoundation.CGSize, boundingRect corefoundation.CGRect) corefoundation.CGRect
var _aVMakeRectWithAspectRatioInsideRectErr error

// TryAVMakeRectWithAspectRatioInsideRect is like [AVMakeRectWithAspectRatioInsideRect] but returns an error
// instead of panicking if AVMakeRectWithAspectRatioInsideRect is unavailable at run time.
func TryAVMakeRectWithAspectRatioInsideRect(aspectRatio corefoundation.CGSize, boundingRect corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _aVMakeRectWithAspectRatioInsideRect == nil {
		return corefoundation.CGRect{}, symbolCallError("AVMakeRectWithAspectRatioInsideRect", "10.7", _aVMakeRectWithAspectRatioInsideRectErr)
	}
	return _aVMakeRectWithAspectRatioInsideRect(aspectRatio, boundingRect), nil
}

// AVMakeRectWithAspectRatioInsideRect returns a scaled rectangle that maintains the specified aspect ratio within a bounding rectangle.
//
// It panics if AVMakeRectWithAspectRatioInsideRect is unavailable at run time;
// use [TryAVMakeRectWithAspectRatioInsideRect] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMakeRect(aspectRatio:insideRect:)
func AVMakeRectWithAspectRatioInsideRect(aspectRatio corefoundation.CGSize, boundingRect corefoundation.CGRect) corefoundation.CGRect {
	result, callErr := TryAVMakeRectWithAspectRatioInsideRect(aspectRatio, boundingRect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aVSampleBufferAttachContentKey func(sbuf uintptr, contentKey AVContentKey, outError *foundation.NSError) bool
var _aVSampleBufferAttachContentKeyErr error

// TryAVSampleBufferAttachContentKey is like [AVSampleBufferAttachContentKey] but returns an error
// instead of panicking if AVSampleBufferAttachContentKey is unavailable at run time.
func TryAVSampleBufferAttachContentKey(sbuf uintptr, contentKey AVContentKey, outError *foundation.NSError) (bool, error) {
	if _aVSampleBufferAttachContentKey == nil {
		return false, symbolCallError("AVSampleBufferAttachContentKey", "10.10", _aVSampleBufferAttachContentKeyErr)
	}
	return _aVSampleBufferAttachContentKey(sbuf, contentKey, outError), nil
}

// AVSampleBufferAttachContentKey attaches a content key to a sample buffer for the purpose of content decryption.
//
// It panics if AVSampleBufferAttachContentKey is unavailable at run time;
// use [TryAVSampleBufferAttachContentKey] to get an error instead.
//
// Introduced in macOS 10.10.
//
// Deprecated: Deprecated since macOS 11.0.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleBufferAttachContentKey(_:_:_:)
func AVSampleBufferAttachContentKey(sbuf uintptr, contentKey AVContentKey, outError *foundation.NSError) bool {
	result, callErr := TryAVSampleBufferAttachContentKey(sbuf, contentKey, outError)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionCreateWithVideoOutputPresetSymbol uintptr
var _cMTagCollectionCreateWithVideoOutputPresetErr error

// TryCMTagCollectionCreateWithVideoOutputPreset is like [CMTagCollectionCreateWithVideoOutputPreset] but returns an error
// instead of panicking if CMTagCollectionCreateWithVideoOutputPreset is unavailable at run time.
func TryCMTagCollectionCreateWithVideoOutputPreset(allocator corefoundation.CFAllocatorRef, preset CMTagCollectionVideoOutputPreset, newCollectionOut *coremedia.CMTagCollectionRef) (int32, error) {
	if _cMTagCollectionCreateWithVideoOutputPresetSymbol == 0 {
		return 0, symbolCallError("CMTagCollectionCreateWithVideoOutputPreset", "14.2", _cMTagCollectionCreateWithVideoOutputPresetErr)
	}
	_r1 := appleffi.Call3(_cMTagCollectionCreateWithVideoOutputPresetSymbol, uintptr(allocator), uintptr(preset), uintptr(unsafe.Pointer(newCollectionOut)))
	return int32(_r1), nil
}

// CMTagCollectionCreateWithVideoOutputPreset creates a collection with the required tags to describe the specified video output requirements.
//
// It panics if CMTagCollectionCreateWithVideoOutputPreset is unavailable at run time;
// use [TryCMTagCollectionCreateWithVideoOutputPreset] to get an error instead.
//
// Introduced in macOS 14.2.
//
// See: https://developer.apple.com/documentation/AVFoundation/CMTagCollectionCreateWithVideoOutputPreset
func CMTagCollectionCreateWithVideoOutputPreset(allocator corefoundation.CFAllocatorRef, preset CMTagCollectionVideoOutputPreset, newCollectionOut *coremedia.CMTagCollectionRef) int32 {
	result, callErr := TryCMTagCollectionCreateWithVideoOutputPreset(allocator, preset, newCollectionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_aVCaptionDimensionMake, &_aVCaptionDimensionMakeErr, frameworkHandle, "AVCaptionDimensionMake", "12.0")
	registerFunc(&_aVCaptionPointMake, &_aVCaptionPointMakeErr, frameworkHandle, "AVCaptionPointMake", "12.0")
	registerFunc(&_aVCaptionSizeMake, &_aVCaptionSizeMakeErr, frameworkHandle, "AVCaptionSizeMake", "12.0")
	registerFunc(&_aVCaptureReactionSystemImageNameForType, &_aVCaptureReactionSystemImageNameForTypeErr, frameworkHandle, "AVCaptureReactionSystemImageNameForType", "14.0")
	registerFunc(&_aVCaptureTimecodeAdvancedByFrames, &_aVCaptureTimecodeAdvancedByFramesErr, frameworkHandle, "AVCaptureTimecodeAdvancedByFrames", "26.0")
	registerFunc(&_aVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStamp, &_aVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStampErr, frameworkHandle, "AVCaptureTimecodeCreateMetadataSampleBufferAssociatedWithPresentationTimeStamp", "26.0")
	registerFunc(&_aVCaptureTimecodeCreateMetadataSampleBufferForDuration, &_aVCaptureTimecodeCreateMetadataSampleBufferForDurationErr, frameworkHandle, "AVCaptureTimecodeCreateMetadataSampleBufferForDuration", "26.0")
	registerFunc(&_aVMakeRectWithAspectRatioInsideRect, &_aVMakeRectWithAspectRatioInsideRectErr, frameworkHandle, "AVMakeRectWithAspectRatioInsideRect", "10.7")
	registerFunc(&_aVSampleBufferAttachContentKey, &_aVSampleBufferAttachContentKeyErr, frameworkHandle, "AVSampleBufferAttachContentKey", "10.10")
	registerSymbol(&_cMTagCollectionCreateWithVideoOutputPresetSymbol, &_cMTagCollectionCreateWithVideoOutputPresetErr, frameworkHandle, "CMTagCollectionCreateWithVideoOutputPreset", "14.2")
}
