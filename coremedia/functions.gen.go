// Code generated from Apple documentation for CoreMedia. DO NOT EDIT.

package coremedia

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/audiotoolbox"
	"github.com/tmc/apple/coreaudiotypes"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/dispatch"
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
		return fmt.Sprintf("CoreMedia: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("CoreMedia: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("CoreMedia: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("CoreMedia: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in CoreMedia, whether or not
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
		return 0, fmt.Errorf("CoreMedia: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// BindFunc binds the CoreMedia symbol name into fptr, which must be a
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
			err = fmt.Errorf("CoreMedia: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _cMAudioDeviceClockCreate func(allocator corefoundation.CFAllocatorRef, deviceUID corefoundation.CFStringRef, clockOut *CMClockRef) int32
var _cMAudioDeviceClockCreateErr error

// TryCMAudioDeviceClockCreate is like [CMAudioDeviceClockCreate] but returns an error
// instead of panicking if CMAudioDeviceClockCreate is unavailable at run time.
func TryCMAudioDeviceClockCreate(allocator corefoundation.CFAllocatorRef, deviceUID corefoundation.CFStringRef, clockOut *CMClockRef) (int32, error) {
	if _cMAudioDeviceClockCreate == nil {
		return 0, symbolCallError("CMAudioDeviceClockCreate", "10.8", _cMAudioDeviceClockCreateErr)
	}
	return _cMAudioDeviceClockCreate(allocator, deviceUID, clockOut), nil
}

// CMAudioDeviceClockCreate creates a clock that tracks playback through a Core Audio device with the specified unique identifier.
//
// It panics if CMAudioDeviceClockCreate is unavailable at run time;
// use [TryCMAudioDeviceClockCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioDeviceClockCreate(allocator:deviceUID:clockOut:)
func CMAudioDeviceClockCreate(allocator corefoundation.CFAllocatorRef, deviceUID corefoundation.CFStringRef, clockOut *CMClockRef) int32 {
	result, callErr := TryCMAudioDeviceClockCreate(allocator, deviceUID, clockOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioDeviceClockCreateFromAudioDeviceID func(allocator corefoundation.CFAllocatorRef, deviceID uint32, clockOut *CMClockRef) int32
var _cMAudioDeviceClockCreateFromAudioDeviceIDErr error

// TryCMAudioDeviceClockCreateFromAudioDeviceID is like [CMAudioDeviceClockCreateFromAudioDeviceID] but returns an error
// instead of panicking if CMAudioDeviceClockCreateFromAudioDeviceID is unavailable at run time.
func TryCMAudioDeviceClockCreateFromAudioDeviceID(allocator corefoundation.CFAllocatorRef, deviceID uint32, clockOut *CMClockRef) (int32, error) {
	if _cMAudioDeviceClockCreateFromAudioDeviceID == nil {
		return 0, symbolCallError("CMAudioDeviceClockCreateFromAudioDeviceID", "10.8", _cMAudioDeviceClockCreateFromAudioDeviceIDErr)
	}
	return _cMAudioDeviceClockCreateFromAudioDeviceID(allocator, deviceID, clockOut), nil
}

// CMAudioDeviceClockCreateFromAudioDeviceID creates a clock that tracks playback through a Core Audio device with the specified identifier.
//
// It panics if CMAudioDeviceClockCreateFromAudioDeviceID is unavailable at run time;
// use [TryCMAudioDeviceClockCreateFromAudioDeviceID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioDeviceClockCreateFromAudioDeviceID(allocator:deviceID:clockOut:)
func CMAudioDeviceClockCreateFromAudioDeviceID(allocator corefoundation.CFAllocatorRef, deviceID uint32, clockOut *CMClockRef) int32 {
	result, callErr := TryCMAudioDeviceClockCreateFromAudioDeviceID(allocator, deviceID, clockOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioDeviceClockGetAudioDevice func(clock CMClockRef, deviceUIDOut *corefoundation.CFStringRef, deviceIDOut *uint32, trackingDefaultDeviceOut *bool) int32
var _cMAudioDeviceClockGetAudioDeviceErr error

// TryCMAudioDeviceClockGetAudioDevice is like [CMAudioDeviceClockGetAudioDevice] but returns an error
// instead of panicking if CMAudioDeviceClockGetAudioDevice is unavailable at run time.
func TryCMAudioDeviceClockGetAudioDevice(clock CMClockRef, deviceUIDOut *corefoundation.CFStringRef, deviceIDOut *uint32, trackingDefaultDeviceOut *bool) (int32, error) {
	if _cMAudioDeviceClockGetAudioDevice == nil {
		return 0, symbolCallError("CMAudioDeviceClockGetAudioDevice", "10.8", _cMAudioDeviceClockGetAudioDeviceErr)
	}
	return _cMAudioDeviceClockGetAudioDevice(clock, deviceUIDOut, deviceIDOut, trackingDefaultDeviceOut), nil
}

// CMAudioDeviceClockGetAudioDevice returns the Core Audio device the clock is tracking.
//
// It panics if CMAudioDeviceClockGetAudioDevice is unavailable at run time;
// use [TryCMAudioDeviceClockGetAudioDevice] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioDeviceClockGetAudioDevice(_:deviceUIDOut:deviceIDOut:trackingDefaultDeviceOut:)
func CMAudioDeviceClockGetAudioDevice(clock CMClockRef, deviceUIDOut *corefoundation.CFStringRef, deviceIDOut *uint32, trackingDefaultDeviceOut *bool) int32 {
	result, callErr := TryCMAudioDeviceClockGetAudioDevice(clock, deviceUIDOut, deviceIDOut, trackingDefaultDeviceOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioDeviceClockSetAudioDeviceID func(clock CMClockRef, deviceID uint32) int32
var _cMAudioDeviceClockSetAudioDeviceIDErr error

// TryCMAudioDeviceClockSetAudioDeviceID is like [CMAudioDeviceClockSetAudioDeviceID] but returns an error
// instead of panicking if CMAudioDeviceClockSetAudioDeviceID is unavailable at run time.
func TryCMAudioDeviceClockSetAudioDeviceID(clock CMClockRef, deviceID uint32) (int32, error) {
	if _cMAudioDeviceClockSetAudioDeviceID == nil {
		return 0, symbolCallError("CMAudioDeviceClockSetAudioDeviceID", "10.8", _cMAudioDeviceClockSetAudioDeviceIDErr)
	}
	return _cMAudioDeviceClockSetAudioDeviceID(clock, deviceID), nil
}

// CMAudioDeviceClockSetAudioDeviceID changes the Core Audio device the clock is tracking by specifying a new device identifier.
//
// It panics if CMAudioDeviceClockSetAudioDeviceID is unavailable at run time;
// use [TryCMAudioDeviceClockSetAudioDeviceID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioDeviceClockSetAudioDeviceID(_:deviceID:)
func CMAudioDeviceClockSetAudioDeviceID(clock CMClockRef, deviceID uint32) int32 {
	result, callErr := TryCMAudioDeviceClockSetAudioDeviceID(clock, deviceID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioDeviceClockSetAudioDeviceUID func(clock CMClockRef, deviceUID corefoundation.CFStringRef) int32
var _cMAudioDeviceClockSetAudioDeviceUIDErr error

// TryCMAudioDeviceClockSetAudioDeviceUID is like [CMAudioDeviceClockSetAudioDeviceUID] but returns an error
// instead of panicking if CMAudioDeviceClockSetAudioDeviceUID is unavailable at run time.
func TryCMAudioDeviceClockSetAudioDeviceUID(clock CMClockRef, deviceUID corefoundation.CFStringRef) (int32, error) {
	if _cMAudioDeviceClockSetAudioDeviceUID == nil {
		return 0, symbolCallError("CMAudioDeviceClockSetAudioDeviceUID", "10.8", _cMAudioDeviceClockSetAudioDeviceUIDErr)
	}
	return _cMAudioDeviceClockSetAudioDeviceUID(clock, deviceUID), nil
}

// CMAudioDeviceClockSetAudioDeviceUID changes the Core Audio device the clock is tracking by specifying a new device unique identifier.
//
// It panics if CMAudioDeviceClockSetAudioDeviceUID is unavailable at run time;
// use [TryCMAudioDeviceClockSetAudioDeviceUID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioDeviceClockSetAudioDeviceUID(_:deviceUID:)
func CMAudioDeviceClockSetAudioDeviceUID(clock CMClockRef, deviceUID corefoundation.CFStringRef) int32 {
	result, callErr := TryCMAudioDeviceClockSetAudioDeviceUID(clock, deviceUID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBuffer func(allocator corefoundation.CFAllocatorRef, audioFormatDescription CMAudioFormatDescriptionRef, flavor CMSoundDescriptionFlavor, blockBufferOut *uintptr) int32
var _cMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBufferErr error

// TryCMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBuffer is like [CMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBuffer] but returns an error
// instead of panicking if CMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBuffer is unavailable at run time.
func TryCMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, audioFormatDescription CMAudioFormatDescriptionRef, flavor CMSoundDescriptionFlavor, blockBufferOut *uintptr) (int32, error) {
	if _cMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBuffer == nil {
		return 0, symbolCallError("CMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBuffer", "10.10", _cMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBufferErr)
	}
	return _cMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBuffer(allocator, audioFormatDescription, flavor, blockBufferOut), nil
}

// CMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBuffer copies the contents of an audio format description to a buffer in big-endian byte ordering.
//
// It panics if CMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBuffer is unavailable at run time;
// use [TryCMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBuffer(allocator:audioFormatDescription:flavor:blockBufferOut:)
func CMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, audioFormatDescription CMAudioFormatDescriptionRef, flavor CMSoundDescriptionFlavor, blockBufferOut *uintptr) int32 {
	result, callErr := TryCMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBuffer(allocator, audioFormatDescription, flavor, blockBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioFormatDescriptionCreate func(allocator corefoundation.CFAllocatorRef, asbd *coreaudiotypes.AudioStreamBasicDescription, layoutSize uintptr, layout *coreaudiotypes.AudioChannelLayout, magicCookieSize uintptr, magicCookie unsafe.Pointer, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMAudioFormatDescriptionRef) int32
var _cMAudioFormatDescriptionCreateErr error

// TryCMAudioFormatDescriptionCreate is like [CMAudioFormatDescriptionCreate] but returns an error
// instead of panicking if CMAudioFormatDescriptionCreate is unavailable at run time.
func TryCMAudioFormatDescriptionCreate(allocator corefoundation.CFAllocatorRef, asbd *coreaudiotypes.AudioStreamBasicDescription, layoutSize uintptr, layout *coreaudiotypes.AudioChannelLayout, magicCookieSize uintptr, magicCookie unsafe.Pointer, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMAudioFormatDescriptionRef) (int32, error) {
	if _cMAudioFormatDescriptionCreate == nil {
		return 0, symbolCallError("CMAudioFormatDescriptionCreate", "10.7", _cMAudioFormatDescriptionCreateErr)
	}
	return _cMAudioFormatDescriptionCreate(allocator, asbd, layoutSize, layout, magicCookieSize, magicCookie, extensions, formatDescriptionOut), nil
}

// CMAudioFormatDescriptionCreate creates a format description for an audio media stream.
//
// It panics if CMAudioFormatDescriptionCreate is unavailable at run time;
// use [TryCMAudioFormatDescriptionCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioFormatDescriptionCreate(allocator:asbd:layoutSize:layout:magicCookieSize:magicCookie:extensions:formatDescriptionOut:)
func CMAudioFormatDescriptionCreate(allocator corefoundation.CFAllocatorRef, asbd *coreaudiotypes.AudioStreamBasicDescription, layoutSize uintptr, layout *coreaudiotypes.AudioChannelLayout, magicCookieSize uintptr, magicCookie unsafe.Pointer, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMAudioFormatDescriptionRef) int32 {
	result, callErr := TryCMAudioFormatDescriptionCreate(allocator, asbd, layoutSize, layout, magicCookieSize, magicCookie, extensions, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBuffer func(allocator corefoundation.CFAllocatorRef, soundDescriptionBlockBuffer CMBlockBufferRef, flavor CMSoundDescriptionFlavor, formatDescriptionOut *CMAudioFormatDescriptionRef) int32
var _cMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBufferErr error

// TryCMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBuffer is like [CMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBuffer] but returns an error
// instead of panicking if CMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBuffer is unavailable at run time.
func TryCMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, soundDescriptionBlockBuffer CMBlockBufferRef, flavor CMSoundDescriptionFlavor, formatDescriptionOut *CMAudioFormatDescriptionRef) (int32, error) {
	if _cMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBuffer == nil {
		return 0, symbolCallError("CMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBuffer", "10.10", _cMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBufferErr)
	}
	return _cMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBuffer(allocator, soundDescriptionBlockBuffer, flavor, formatDescriptionOut), nil
}

// CMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBuffer creates an audio format description from a big-endian sound description data structure in a buffer.
//
// It panics if CMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBuffer is unavailable at run time;
// use [TryCMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBuffer(allocator:bigEndianSoundDescriptionBlockBuffer:flavor:formatDescriptionOut:)
func CMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, soundDescriptionBlockBuffer CMBlockBufferRef, flavor CMSoundDescriptionFlavor, formatDescriptionOut *CMAudioFormatDescriptionRef) int32 {
	result, callErr := TryCMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBuffer(allocator, soundDescriptionBlockBuffer, flavor, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionData func(allocator corefoundation.CFAllocatorRef, soundDescriptionData *byte, size uintptr, flavor CMSoundDescriptionFlavor, formatDescriptionOut *CMAudioFormatDescriptionRef) int32
var _cMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionDataErr error

// TryCMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionData is like [CMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionData] but returns an error
// instead of panicking if CMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionData is unavailable at run time.
func TryCMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionData(allocator corefoundation.CFAllocatorRef, soundDescriptionData []byte, size uintptr, flavor CMSoundDescriptionFlavor, formatDescriptionOut *CMAudioFormatDescriptionRef) (int32, error) {
	if _cMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionData == nil {
		return 0, symbolCallError("CMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionData", "10.10", _cMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionDataErr)
	}
	return _cMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionData(allocator, unsafe.SliceData(soundDescriptionData), size, flavor, formatDescriptionOut), nil
}

// CMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionData creates an audio format description from a big-endian sound description data structure.
//
// It panics if CMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionData is unavailable at run time;
// use [TryCMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionData] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionData(allocator:bigEndianSoundDescriptionData:size:flavor:formatDescriptionOut:)
func CMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionData(allocator corefoundation.CFAllocatorRef, soundDescriptionData []byte, size uintptr, flavor CMSoundDescriptionFlavor, formatDescriptionOut *CMAudioFormatDescriptionRef) int32 {
	result, callErr := TryCMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionData(allocator, soundDescriptionData, size, flavor, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioFormatDescriptionCreateSummary func(allocator corefoundation.CFAllocatorRef, formatDescriptionArray corefoundation.CFArrayRef, flags uint32, formatDescriptionOut *CMAudioFormatDescriptionRef) int32
var _cMAudioFormatDescriptionCreateSummaryErr error

// TryCMAudioFormatDescriptionCreateSummary is like [CMAudioFormatDescriptionCreateSummary] but returns an error
// instead of panicking if CMAudioFormatDescriptionCreateSummary is unavailable at run time.
func TryCMAudioFormatDescriptionCreateSummary(allocator corefoundation.CFAllocatorRef, formatDescriptionArray corefoundation.CFArrayRef, flags uint32, formatDescriptionOut *CMAudioFormatDescriptionRef) (int32, error) {
	if _cMAudioFormatDescriptionCreateSummary == nil {
		return 0, symbolCallError("CMAudioFormatDescriptionCreateSummary", "10.7", _cMAudioFormatDescriptionCreateSummaryErr)
	}
	return _cMAudioFormatDescriptionCreateSummary(allocator, formatDescriptionArray, flags, formatDescriptionOut), nil
}

// CMAudioFormatDescriptionCreateSummary creates a summary audio format description from an array of descriptions.
//
// It panics if CMAudioFormatDescriptionCreateSummary is unavailable at run time;
// use [TryCMAudioFormatDescriptionCreateSummary] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioFormatDescriptionCreateSummary(allocator:formatDescriptionArray:flags:formatDescriptionOut:)
func CMAudioFormatDescriptionCreateSummary(allocator corefoundation.CFAllocatorRef, formatDescriptionArray corefoundation.CFArrayRef, flags uint32, formatDescriptionOut *CMAudioFormatDescriptionRef) int32 {
	result, callErr := TryCMAudioFormatDescriptionCreateSummary(allocator, formatDescriptionArray, flags, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioFormatDescriptionEqual func(formatDescription CMAudioFormatDescriptionRef, otherFormatDescription CMAudioFormatDescriptionRef, equalityMask CMAudioFormatDescriptionMask, equalityMaskOut *CMAudioFormatDescriptionMask) bool
var _cMAudioFormatDescriptionEqualErr error

// TryCMAudioFormatDescriptionEqual is like [CMAudioFormatDescriptionEqual] but returns an error
// instead of panicking if CMAudioFormatDescriptionEqual is unavailable at run time.
func TryCMAudioFormatDescriptionEqual(formatDescription CMAudioFormatDescriptionRef, otherFormatDescription CMAudioFormatDescriptionRef, equalityMask CMAudioFormatDescriptionMask, equalityMaskOut *CMAudioFormatDescriptionMask) (bool, error) {
	if _cMAudioFormatDescriptionEqual == nil {
		return false, symbolCallError("CMAudioFormatDescriptionEqual", "10.7", _cMAudioFormatDescriptionEqualErr)
	}
	return _cMAudioFormatDescriptionEqual(formatDescription, otherFormatDescription, equalityMask, equalityMaskOut), nil
}

// CMAudioFormatDescriptionEqual returns a Boolean value that indicates whether the two audio format descriptions are equal.
//
// It panics if CMAudioFormatDescriptionEqual is unavailable at run time;
// use [TryCMAudioFormatDescriptionEqual] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioFormatDescriptionEqual(_:otherFormatDescription:equalityMask:equalityMaskOut:)
func CMAudioFormatDescriptionEqual(formatDescription CMAudioFormatDescriptionRef, otherFormatDescription CMAudioFormatDescriptionRef, equalityMask CMAudioFormatDescriptionMask, equalityMaskOut *CMAudioFormatDescriptionMask) bool {
	result, callErr := TryCMAudioFormatDescriptionEqual(formatDescription, otherFormatDescription, equalityMask, equalityMaskOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioFormatDescriptionGetChannelLayout func(desc CMAudioFormatDescriptionRef, sizeOut *uintptr) *coreaudiotypes.AudioChannelLayout
var _cMAudioFormatDescriptionGetChannelLayoutErr error

// TryCMAudioFormatDescriptionGetChannelLayout is like [CMAudioFormatDescriptionGetChannelLayout] but returns an error
// instead of panicking if CMAudioFormatDescriptionGetChannelLayout is unavailable at run time.
func TryCMAudioFormatDescriptionGetChannelLayout(desc CMAudioFormatDescriptionRef, sizeOut *uintptr) (*coreaudiotypes.AudioChannelLayout, error) {
	if _cMAudioFormatDescriptionGetChannelLayout == nil {
		return nil, symbolCallError("CMAudioFormatDescriptionGetChannelLayout", "10.7", _cMAudioFormatDescriptionGetChannelLayoutErr)
	}
	return _cMAudioFormatDescriptionGetChannelLayout(desc, sizeOut), nil
}

// CMAudioFormatDescriptionGetChannelLayout returns a read-only pointer to, and the size of, the audio channel layout inside an audio format description.
//
// It panics if CMAudioFormatDescriptionGetChannelLayout is unavailable at run time;
// use [TryCMAudioFormatDescriptionGetChannelLayout] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioFormatDescriptionGetChannelLayout(_:sizeOut:)
func CMAudioFormatDescriptionGetChannelLayout(desc CMAudioFormatDescriptionRef, sizeOut *uintptr) *coreaudiotypes.AudioChannelLayout {
	result, callErr := TryCMAudioFormatDescriptionGetChannelLayout(desc, sizeOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioFormatDescriptionGetFormatList func(desc CMAudioFormatDescriptionRef, sizeOut *uintptr) *audiotoolbox.AudioFormatListItem
var _cMAudioFormatDescriptionGetFormatListErr error

// TryCMAudioFormatDescriptionGetFormatList is like [CMAudioFormatDescriptionGetFormatList] but returns an error
// instead of panicking if CMAudioFormatDescriptionGetFormatList is unavailable at run time.
func TryCMAudioFormatDescriptionGetFormatList(desc CMAudioFormatDescriptionRef, sizeOut *uintptr) (*audiotoolbox.AudioFormatListItem, error) {
	if _cMAudioFormatDescriptionGetFormatList == nil {
		return nil, symbolCallError("CMAudioFormatDescriptionGetFormatList", "10.7", _cMAudioFormatDescriptionGetFormatListErr)
	}
	return _cMAudioFormatDescriptionGetFormatList(desc, sizeOut), nil
}

// CMAudioFormatDescriptionGetFormatList returns a read-only pointer to, and size of, the array of audio format list item structures in an audio format description.
//
// It panics if CMAudioFormatDescriptionGetFormatList is unavailable at run time;
// use [TryCMAudioFormatDescriptionGetFormatList] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioFormatDescriptionGetFormatList(_:sizeOut:)
func CMAudioFormatDescriptionGetFormatList(desc CMAudioFormatDescriptionRef, sizeOut *uintptr) *audiotoolbox.AudioFormatListItem {
	result, callErr := TryCMAudioFormatDescriptionGetFormatList(desc, sizeOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioFormatDescriptionGetMagicCookie func(desc CMAudioFormatDescriptionRef, sizeOut *uintptr) unsafe.Pointer
var _cMAudioFormatDescriptionGetMagicCookieErr error

// TryCMAudioFormatDescriptionGetMagicCookie is like [CMAudioFormatDescriptionGetMagicCookie] but returns an error
// instead of panicking if CMAudioFormatDescriptionGetMagicCookie is unavailable at run time.
func TryCMAudioFormatDescriptionGetMagicCookie(desc CMAudioFormatDescriptionRef, sizeOut *uintptr) (unsafe.Pointer, error) {
	if _cMAudioFormatDescriptionGetMagicCookie == nil {
		return nil, symbolCallError("CMAudioFormatDescriptionGetMagicCookie", "10.7", _cMAudioFormatDescriptionGetMagicCookieErr)
	}
	return _cMAudioFormatDescriptionGetMagicCookie(desc, sizeOut), nil
}

// CMAudioFormatDescriptionGetMagicCookie returns a read-only pointer to, and size of, the magic cookie in an audio format description.
//
// It panics if CMAudioFormatDescriptionGetMagicCookie is unavailable at run time;
// use [TryCMAudioFormatDescriptionGetMagicCookie] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioFormatDescriptionGetMagicCookie(_:sizeOut:)
func CMAudioFormatDescriptionGetMagicCookie(desc CMAudioFormatDescriptionRef, sizeOut *uintptr) unsafe.Pointer {
	result, callErr := TryCMAudioFormatDescriptionGetMagicCookie(desc, sizeOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioFormatDescriptionGetMostCompatibleFormat func(desc CMAudioFormatDescriptionRef) *audiotoolbox.AudioFormatListItem
var _cMAudioFormatDescriptionGetMostCompatibleFormatErr error

// TryCMAudioFormatDescriptionGetMostCompatibleFormat is like [CMAudioFormatDescriptionGetMostCompatibleFormat] but returns an error
// instead of panicking if CMAudioFormatDescriptionGetMostCompatibleFormat is unavailable at run time.
func TryCMAudioFormatDescriptionGetMostCompatibleFormat(desc CMAudioFormatDescriptionRef) (*audiotoolbox.AudioFormatListItem, error) {
	if _cMAudioFormatDescriptionGetMostCompatibleFormat == nil {
		return nil, symbolCallError("CMAudioFormatDescriptionGetMostCompatibleFormat", "10.7", _cMAudioFormatDescriptionGetMostCompatibleFormatErr)
	}
	return _cMAudioFormatDescriptionGetMostCompatibleFormat(desc), nil
}

// CMAudioFormatDescriptionGetMostCompatibleFormat returns a read-only pointer to the appropriate audio format list item in an audio format description.
//
// It panics if CMAudioFormatDescriptionGetMostCompatibleFormat is unavailable at run time;
// use [TryCMAudioFormatDescriptionGetMostCompatibleFormat] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioFormatDescriptionGetMostCompatibleFormat(_:)
func CMAudioFormatDescriptionGetMostCompatibleFormat(desc CMAudioFormatDescriptionRef) *audiotoolbox.AudioFormatListItem {
	result, callErr := TryCMAudioFormatDescriptionGetMostCompatibleFormat(desc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioFormatDescriptionGetRichestDecodableFormat func(desc CMAudioFormatDescriptionRef) *audiotoolbox.AudioFormatListItem
var _cMAudioFormatDescriptionGetRichestDecodableFormatErr error

// TryCMAudioFormatDescriptionGetRichestDecodableFormat is like [CMAudioFormatDescriptionGetRichestDecodableFormat] but returns an error
// instead of panicking if CMAudioFormatDescriptionGetRichestDecodableFormat is unavailable at run time.
func TryCMAudioFormatDescriptionGetRichestDecodableFormat(desc CMAudioFormatDescriptionRef) (*audiotoolbox.AudioFormatListItem, error) {
	if _cMAudioFormatDescriptionGetRichestDecodableFormat == nil {
		return nil, symbolCallError("CMAudioFormatDescriptionGetRichestDecodableFormat", "10.7", _cMAudioFormatDescriptionGetRichestDecodableFormatErr)
	}
	return _cMAudioFormatDescriptionGetRichestDecodableFormat(desc), nil
}

// CMAudioFormatDescriptionGetRichestDecodableFormat returns a read-only pointer to the appropriate audio format list item in an audio format description.
//
// It panics if CMAudioFormatDescriptionGetRichestDecodableFormat is unavailable at run time;
// use [TryCMAudioFormatDescriptionGetRichestDecodableFormat] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioFormatDescriptionGetRichestDecodableFormat(_:)
func CMAudioFormatDescriptionGetRichestDecodableFormat(desc CMAudioFormatDescriptionRef) *audiotoolbox.AudioFormatListItem {
	result, callErr := TryCMAudioFormatDescriptionGetRichestDecodableFormat(desc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioFormatDescriptionGetStreamBasicDescription func(desc CMAudioFormatDescriptionRef) *coreaudiotypes.AudioStreamBasicDescription
var _cMAudioFormatDescriptionGetStreamBasicDescriptionErr error

// TryCMAudioFormatDescriptionGetStreamBasicDescription is like [CMAudioFormatDescriptionGetStreamBasicDescription] but returns an error
// instead of panicking if CMAudioFormatDescriptionGetStreamBasicDescription is unavailable at run time.
func TryCMAudioFormatDescriptionGetStreamBasicDescription(desc CMAudioFormatDescriptionRef) (*coreaudiotypes.AudioStreamBasicDescription, error) {
	if _cMAudioFormatDescriptionGetStreamBasicDescription == nil {
		return nil, symbolCallError("CMAudioFormatDescriptionGetStreamBasicDescription", "10.7", _cMAudioFormatDescriptionGetStreamBasicDescriptionErr)
	}
	return _cMAudioFormatDescriptionGetStreamBasicDescription(desc), nil
}

// CMAudioFormatDescriptionGetStreamBasicDescription returns a read-only pointer to the audio stream description in an audio format description.
//
// It panics if CMAudioFormatDescriptionGetStreamBasicDescription is unavailable at run time;
// use [TryCMAudioFormatDescriptionGetStreamBasicDescription] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioFormatDescriptionGetStreamBasicDescription(_:)
func CMAudioFormatDescriptionGetStreamBasicDescription(desc CMAudioFormatDescriptionRef) *coreaudiotypes.AudioStreamBasicDescription {
	result, callErr := TryCMAudioFormatDescriptionGetStreamBasicDescription(desc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioSampleBufferCreateReadyWithPacketDescriptions func(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, presentationTimeStamp CMTime, packetDescriptions *coreaudiotypes.AudioStreamPacketDescription, sampleBufferOut *CMSampleBufferRef) int32
var _cMAudioSampleBufferCreateReadyWithPacketDescriptionsErr error

// TryCMAudioSampleBufferCreateReadyWithPacketDescriptions is like [CMAudioSampleBufferCreateReadyWithPacketDescriptions] but returns an error
// instead of panicking if CMAudioSampleBufferCreateReadyWithPacketDescriptions is unavailable at run time.
func TryCMAudioSampleBufferCreateReadyWithPacketDescriptions(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, presentationTimeStamp CMTime, packetDescriptions *coreaudiotypes.AudioStreamPacketDescription, sampleBufferOut *CMSampleBufferRef) (int32, error) {
	if _cMAudioSampleBufferCreateReadyWithPacketDescriptions == nil {
		return 0, symbolCallError("CMAudioSampleBufferCreateReadyWithPacketDescriptions", "10.10", _cMAudioSampleBufferCreateReadyWithPacketDescriptionsErr)
	}
	return _cMAudioSampleBufferCreateReadyWithPacketDescriptions(allocator, dataBuffer, formatDescription, numSamples, presentationTimeStamp, packetDescriptions, sampleBufferOut), nil
}

// CMAudioSampleBufferCreateReadyWithPacketDescriptions creates a sample buffer with packet descriptions.
//
// It panics if CMAudioSampleBufferCreateReadyWithPacketDescriptions is unavailable at run time;
// use [TryCMAudioSampleBufferCreateReadyWithPacketDescriptions] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioSampleBufferCreateReadyWithPacketDescriptions(allocator:dataBuffer:formatDescription:sampleCount:presentationTimeStamp:packetDescriptions:sampleBufferOut:)
func CMAudioSampleBufferCreateReadyWithPacketDescriptions(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, presentationTimeStamp CMTime, packetDescriptions *coreaudiotypes.AudioStreamPacketDescription, sampleBufferOut *CMSampleBufferRef) int32 {
	result, callErr := TryCMAudioSampleBufferCreateReadyWithPacketDescriptions(allocator, dataBuffer, formatDescription, numSamples, presentationTimeStamp, packetDescriptions, sampleBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioSampleBufferCreateWithPacketDescriptions func(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, dataReady bool, makeDataReadyCallback CMSampleBufferMakeDataReadyCallback, makeDataReadyRefcon unsafe.Pointer, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, presentationTimeStamp CMTime, packetDescriptions *coreaudiotypes.AudioStreamPacketDescription, sampleBufferOut *CMSampleBufferRef) int32
var _cMAudioSampleBufferCreateWithPacketDescriptionsErr error

// TryCMAudioSampleBufferCreateWithPacketDescriptions is like [CMAudioSampleBufferCreateWithPacketDescriptions] but returns an error
// instead of panicking if CMAudioSampleBufferCreateWithPacketDescriptions is unavailable at run time.
func TryCMAudioSampleBufferCreateWithPacketDescriptions(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, dataReady bool, makeDataReadyCallback CMSampleBufferMakeDataReadyCallback, makeDataReadyRefcon unsafe.Pointer, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, presentationTimeStamp CMTime, packetDescriptions *coreaudiotypes.AudioStreamPacketDescription, sampleBufferOut *CMSampleBufferRef) (int32, error) {
	if _cMAudioSampleBufferCreateWithPacketDescriptions == nil {
		return 0, symbolCallError("CMAudioSampleBufferCreateWithPacketDescriptions", "10.7", _cMAudioSampleBufferCreateWithPacketDescriptionsErr)
	}
	return _cMAudioSampleBufferCreateWithPacketDescriptions(allocator, dataBuffer, dataReady, makeDataReadyCallback, makeDataReadyRefcon, formatDescription, numSamples, presentationTimeStamp, packetDescriptions, sampleBufferOut), nil
}

// CMAudioSampleBufferCreateWithPacketDescriptions creates a sample buffer with packet descriptions and a callback to make the data ready for use.
//
// It panics if CMAudioSampleBufferCreateWithPacketDescriptions is unavailable at run time;
// use [TryCMAudioSampleBufferCreateWithPacketDescriptions] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioSampleBufferCreateWithPacketDescriptions(allocator:dataBuffer:dataReady:makeDataReadyCallback:refcon:formatDescription:sampleCount:presentationTimeStamp:packetDescriptions:sampleBufferOut:)
func CMAudioSampleBufferCreateWithPacketDescriptions(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, dataReady bool, makeDataReadyCallback CMSampleBufferMakeDataReadyCallback, makeDataReadyRefcon unsafe.Pointer, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, presentationTimeStamp CMTime, packetDescriptions *coreaudiotypes.AudioStreamPacketDescription, sampleBufferOut *CMSampleBufferRef) int32 {
	result, callErr := TryCMAudioSampleBufferCreateWithPacketDescriptions(allocator, dataBuffer, dataReady, makeDataReadyCallback, makeDataReadyRefcon, formatDescription, numSamples, presentationTimeStamp, packetDescriptions, sampleBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandler func(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, dataReady bool, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, presentationTimeStamp CMTime, packetDescriptions *coreaudiotypes.AudioStreamPacketDescription, sampleBufferOut *CMSampleBufferRef, makeDataReadyHandler unsafe.Pointer) int32
var _cMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandlerErr error

// TryCMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandler is like [CMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandler] but returns an error
// instead of panicking if CMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandler is unavailable at run time.
func TryCMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandler(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, dataReady bool, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, presentationTimeStamp CMTime, packetDescriptions *coreaudiotypes.AudioStreamPacketDescription, sampleBufferOut *CMSampleBufferRef, makeDataReadyHandler CMSampleBufferMakeDataReadyHandler) (int32, error) {
	if _cMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandler == nil {
		return 0, symbolCallError("CMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandler", "10.14.4", _cMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandlerErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 unsafe.Pointer) int32 { return makeDataReadyHandler(blockArg0) })
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	return _cMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandler(allocator, dataBuffer, dataReady, formatDescription, numSamples, presentationTimeStamp, packetDescriptions, sampleBufferOut, _block0), nil
}

// CMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandler creates a sample buffer with packet descriptions and a handler to make the data ready for use.
//
// It panics if CMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandler is unavailable at run time;
// use [TryCMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandler] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandler(_:_:_:_:_:_:_:_:_:)
func CMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandler(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, dataReady bool, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, presentationTimeStamp CMTime, packetDescriptions *coreaudiotypes.AudioStreamPacketDescription, sampleBufferOut *CMSampleBufferRef, makeDataReadyHandler CMSampleBufferMakeDataReadyHandler) int32 {
	result, callErr := TryCMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandler(allocator, dataBuffer, dataReady, formatDescription, numSamples, presentationTimeStamp, packetDescriptions, sampleBufferOut, makeDataReadyHandler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBlockBufferAccessDataBytes func(theBuffer CMBlockBufferRef, offset uintptr, length uintptr, temporaryBlock unsafe.Pointer, returnedPointerOut **byte) int32
var _cMBlockBufferAccessDataBytesErr error

// TryCMBlockBufferAccessDataBytes is like [CMBlockBufferAccessDataBytes] but returns an error
// instead of panicking if CMBlockBufferAccessDataBytes is unavailable at run time.
func TryCMBlockBufferAccessDataBytes(theBuffer CMBlockBufferRef, offset uintptr, length uintptr, temporaryBlock unsafe.Pointer, returnedPointerOut **byte) (int32, error) {
	if _cMBlockBufferAccessDataBytes == nil {
		return 0, symbolCallError("CMBlockBufferAccessDataBytes", "10.7", _cMBlockBufferAccessDataBytesErr)
	}
	return _cMBlockBufferAccessDataBytes(theBuffer, offset, length, temporaryBlock, returnedPointerOut), nil
}

// CMBlockBufferAccessDataBytes accesses potentially noncontiguous data in a block buffer.
//
// It panics if CMBlockBufferAccessDataBytes is unavailable at run time;
// use [TryCMBlockBufferAccessDataBytes] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBlockBufferAccessDataBytes(_:atOffset:length:temporaryBlock:returnedPointerOut:)
func CMBlockBufferAccessDataBytes(theBuffer CMBlockBufferRef, offset uintptr, length uintptr, temporaryBlock unsafe.Pointer, returnedPointerOut **byte) int32 {
	result, callErr := TryCMBlockBufferAccessDataBytes(theBuffer, offset, length, temporaryBlock, returnedPointerOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBlockBufferAppendBufferReference func(theBuffer CMBlockBufferRef, targetBBuf CMBlockBufferRef, offsetToData uintptr, dataLength uintptr, flags CMBlockBufferFlags) int32
var _cMBlockBufferAppendBufferReferenceErr error

// TryCMBlockBufferAppendBufferReference is like [CMBlockBufferAppendBufferReference] but returns an error
// instead of panicking if CMBlockBufferAppendBufferReference is unavailable at run time.
func TryCMBlockBufferAppendBufferReference(theBuffer CMBlockBufferRef, targetBBuf CMBlockBufferRef, offsetToData uintptr, dataLength uintptr, flags CMBlockBufferFlags) (int32, error) {
	if _cMBlockBufferAppendBufferReference == nil {
		return 0, symbolCallError("CMBlockBufferAppendBufferReference", "10.7", _cMBlockBufferAppendBufferReferenceErr)
	}
	return _cMBlockBufferAppendBufferReference(theBuffer, targetBBuf, offsetToData, dataLength, flags), nil
}

// CMBlockBufferAppendBufferReference adds a reference to an existing block buffer.
//
// It panics if CMBlockBufferAppendBufferReference is unavailable at run time;
// use [TryCMBlockBufferAppendBufferReference] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBlockBufferAppendBufferReference(_:targetBBuf:offsetToData:dataLength:flags:)
func CMBlockBufferAppendBufferReference(theBuffer CMBlockBufferRef, targetBBuf CMBlockBufferRef, offsetToData uintptr, dataLength uintptr, flags CMBlockBufferFlags) int32 {
	result, callErr := TryCMBlockBufferAppendBufferReference(theBuffer, targetBBuf, offsetToData, dataLength, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBlockBufferAppendMemoryBlock func(theBuffer CMBlockBufferRef, memoryBlock unsafe.Pointer, blockLength uintptr, blockAllocator corefoundation.CFAllocatorRef, customBlockSource *CMBlockBufferCustomBlockSource, offsetToData uintptr, dataLength uintptr, flags CMBlockBufferFlags) int32
var _cMBlockBufferAppendMemoryBlockErr error

// TryCMBlockBufferAppendMemoryBlock is like [CMBlockBufferAppendMemoryBlock] but returns an error
// instead of panicking if CMBlockBufferAppendMemoryBlock is unavailable at run time.
func TryCMBlockBufferAppendMemoryBlock(theBuffer CMBlockBufferRef, memoryBlock unsafe.Pointer, blockLength uintptr, blockAllocator corefoundation.CFAllocatorRef, customBlockSource *CMBlockBufferCustomBlockSource, offsetToData uintptr, dataLength uintptr, flags CMBlockBufferFlags) (int32, error) {
	if _cMBlockBufferAppendMemoryBlock == nil {
		return 0, symbolCallError("CMBlockBufferAppendMemoryBlock", "10.7", _cMBlockBufferAppendMemoryBlockErr)
	}
	return _cMBlockBufferAppendMemoryBlock(theBuffer, memoryBlock, blockLength, blockAllocator, customBlockSource, offsetToData, dataLength, flags), nil
}

// CMBlockBufferAppendMemoryBlock adds a memory block to an existing block buffer.
//
// It panics if CMBlockBufferAppendMemoryBlock is unavailable at run time;
// use [TryCMBlockBufferAppendMemoryBlock] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBlockBufferAppendMemoryBlock(_:memoryBlock:length:blockAllocator:customBlockSource:offsetToData:dataLength:flags:)
func CMBlockBufferAppendMemoryBlock(theBuffer CMBlockBufferRef, memoryBlock unsafe.Pointer, blockLength uintptr, blockAllocator corefoundation.CFAllocatorRef, customBlockSource *CMBlockBufferCustomBlockSource, offsetToData uintptr, dataLength uintptr, flags CMBlockBufferFlags) int32 {
	result, callErr := TryCMBlockBufferAppendMemoryBlock(theBuffer, memoryBlock, blockLength, blockAllocator, customBlockSource, offsetToData, dataLength, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBlockBufferAssureBlockMemory func(theBuffer CMBlockBufferRef) int32
var _cMBlockBufferAssureBlockMemoryErr error

// TryCMBlockBufferAssureBlockMemory is like [CMBlockBufferAssureBlockMemory] but returns an error
// instead of panicking if CMBlockBufferAssureBlockMemory is unavailable at run time.
func TryCMBlockBufferAssureBlockMemory(theBuffer CMBlockBufferRef) (int32, error) {
	if _cMBlockBufferAssureBlockMemory == nil {
		return 0, symbolCallError("CMBlockBufferAssureBlockMemory", "10.7", _cMBlockBufferAssureBlockMemoryErr)
	}
	return _cMBlockBufferAssureBlockMemory(theBuffer), nil
}

// CMBlockBufferAssureBlockMemory assures that the system allocates memory for all memory blocks in a block buffer.
//
// It panics if CMBlockBufferAssureBlockMemory is unavailable at run time;
// use [TryCMBlockBufferAssureBlockMemory] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBlockBufferAssureBlockMemory(_:)
func CMBlockBufferAssureBlockMemory(theBuffer CMBlockBufferRef) int32 {
	result, callErr := TryCMBlockBufferAssureBlockMemory(theBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBlockBufferCopyDataBytes func(theSourceBuffer CMBlockBufferRef, offsetToData uintptr, dataLength uintptr, destination unsafe.Pointer) int32
var _cMBlockBufferCopyDataBytesErr error

// TryCMBlockBufferCopyDataBytes is like [CMBlockBufferCopyDataBytes] but returns an error
// instead of panicking if CMBlockBufferCopyDataBytes is unavailable at run time.
func TryCMBlockBufferCopyDataBytes(theSourceBuffer CMBlockBufferRef, offsetToData uintptr, dataLength uintptr, destination unsafe.Pointer) (int32, error) {
	if _cMBlockBufferCopyDataBytes == nil {
		return 0, symbolCallError("CMBlockBufferCopyDataBytes", "10.7", _cMBlockBufferCopyDataBytesErr)
	}
	return _cMBlockBufferCopyDataBytes(theSourceBuffer, offsetToData, dataLength, destination), nil
}

// CMBlockBufferCopyDataBytes copies bytes from a block buffer into a provided memory area.
//
// It panics if CMBlockBufferCopyDataBytes is unavailable at run time;
// use [TryCMBlockBufferCopyDataBytes] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBlockBufferCopyDataBytes(_:atOffset:dataLength:destination:)
func CMBlockBufferCopyDataBytes(theSourceBuffer CMBlockBufferRef, offsetToData uintptr, dataLength uintptr, destination unsafe.Pointer) int32 {
	result, callErr := TryCMBlockBufferCopyDataBytes(theSourceBuffer, offsetToData, dataLength, destination)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBlockBufferCreateContiguous func(structureAllocator corefoundation.CFAllocatorRef, sourceBuffer CMBlockBufferRef, blockAllocator corefoundation.CFAllocatorRef, customBlockSource *CMBlockBufferCustomBlockSource, offsetToData uintptr, dataLength uintptr, flags CMBlockBufferFlags, blockBufferOut *uintptr) int32
var _cMBlockBufferCreateContiguousErr error

// TryCMBlockBufferCreateContiguous is like [CMBlockBufferCreateContiguous] but returns an error
// instead of panicking if CMBlockBufferCreateContiguous is unavailable at run time.
func TryCMBlockBufferCreateContiguous(structureAllocator corefoundation.CFAllocatorRef, sourceBuffer CMBlockBufferRef, blockAllocator corefoundation.CFAllocatorRef, customBlockSource *CMBlockBufferCustomBlockSource, offsetToData uintptr, dataLength uintptr, flags CMBlockBufferFlags, blockBufferOut *uintptr) (int32, error) {
	if _cMBlockBufferCreateContiguous == nil {
		return 0, symbolCallError("CMBlockBufferCreateContiguous", "10.7", _cMBlockBufferCreateContiguousErr)
	}
	return _cMBlockBufferCreateContiguous(structureAllocator, sourceBuffer, blockAllocator, customBlockSource, offsetToData, dataLength, flags, blockBufferOut), nil
}

// CMBlockBufferCreateContiguous creates a block buffer that contains a contiguous copy of, or reference to, the data specified by the parameters.
//
// It panics if CMBlockBufferCreateContiguous is unavailable at run time;
// use [TryCMBlockBufferCreateContiguous] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBlockBufferCreateContiguous(allocator:sourceBuffer:blockAllocator:customBlockSource:offsetToData:dataLength:flags:blockBufferOut:)
func CMBlockBufferCreateContiguous(structureAllocator corefoundation.CFAllocatorRef, sourceBuffer CMBlockBufferRef, blockAllocator corefoundation.CFAllocatorRef, customBlockSource *CMBlockBufferCustomBlockSource, offsetToData uintptr, dataLength uintptr, flags CMBlockBufferFlags, blockBufferOut *uintptr) int32 {
	result, callErr := TryCMBlockBufferCreateContiguous(structureAllocator, sourceBuffer, blockAllocator, customBlockSource, offsetToData, dataLength, flags, blockBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBlockBufferCreateEmpty func(structureAllocator corefoundation.CFAllocatorRef, subBlockCapacity uint32, flags CMBlockBufferFlags, blockBufferOut *uintptr) int32
var _cMBlockBufferCreateEmptyErr error

// TryCMBlockBufferCreateEmpty is like [CMBlockBufferCreateEmpty] but returns an error
// instead of panicking if CMBlockBufferCreateEmpty is unavailable at run time.
func TryCMBlockBufferCreateEmpty(structureAllocator corefoundation.CFAllocatorRef, subBlockCapacity uint32, flags CMBlockBufferFlags, blockBufferOut *uintptr) (int32, error) {
	if _cMBlockBufferCreateEmpty == nil {
		return 0, symbolCallError("CMBlockBufferCreateEmpty", "10.7", _cMBlockBufferCreateEmptyErr)
	}
	return _cMBlockBufferCreateEmpty(structureAllocator, subBlockCapacity, flags, blockBufferOut), nil
}

// CMBlockBufferCreateEmpty creates an empty block buffer.
//
// It panics if CMBlockBufferCreateEmpty is unavailable at run time;
// use [TryCMBlockBufferCreateEmpty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBlockBufferCreateEmpty(allocator:capacity:flags:blockBufferOut:)
func CMBlockBufferCreateEmpty(structureAllocator corefoundation.CFAllocatorRef, subBlockCapacity uint32, flags CMBlockBufferFlags, blockBufferOut *uintptr) int32 {
	result, callErr := TryCMBlockBufferCreateEmpty(structureAllocator, subBlockCapacity, flags, blockBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBlockBufferCreateWithBufferReference func(structureAllocator corefoundation.CFAllocatorRef, bufferReference CMBlockBufferRef, offsetToData uintptr, dataLength uintptr, flags CMBlockBufferFlags, blockBufferOut *uintptr) int32
var _cMBlockBufferCreateWithBufferReferenceErr error

// TryCMBlockBufferCreateWithBufferReference is like [CMBlockBufferCreateWithBufferReference] but returns an error
// instead of panicking if CMBlockBufferCreateWithBufferReference is unavailable at run time.
func TryCMBlockBufferCreateWithBufferReference(structureAllocator corefoundation.CFAllocatorRef, bufferReference CMBlockBufferRef, offsetToData uintptr, dataLength uintptr, flags CMBlockBufferFlags, blockBufferOut *uintptr) (int32, error) {
	if _cMBlockBufferCreateWithBufferReference == nil {
		return 0, symbolCallError("CMBlockBufferCreateWithBufferReference", "10.7", _cMBlockBufferCreateWithBufferReferenceErr)
	}
	return _cMBlockBufferCreateWithBufferReference(structureAllocator, bufferReference, offsetToData, dataLength, flags, blockBufferOut), nil
}

// CMBlockBufferCreateWithBufferReference creates a block buffer that refers to another block buffer object.
//
// It panics if CMBlockBufferCreateWithBufferReference is unavailable at run time;
// use [TryCMBlockBufferCreateWithBufferReference] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBlockBufferCreateWithBufferReference(allocator:referenceBuffer:offsetToData:dataLength:flags:blockBufferOut:)
func CMBlockBufferCreateWithBufferReference(structureAllocator corefoundation.CFAllocatorRef, bufferReference CMBlockBufferRef, offsetToData uintptr, dataLength uintptr, flags CMBlockBufferFlags, blockBufferOut *uintptr) int32 {
	result, callErr := TryCMBlockBufferCreateWithBufferReference(structureAllocator, bufferReference, offsetToData, dataLength, flags, blockBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBlockBufferCreateWithMemoryBlock func(structureAllocator corefoundation.CFAllocatorRef, memoryBlock unsafe.Pointer, blockLength uintptr, blockAllocator corefoundation.CFAllocatorRef, customBlockSource *CMBlockBufferCustomBlockSource, offsetToData uintptr, dataLength uintptr, flags CMBlockBufferFlags, blockBufferOut *uintptr) int32
var _cMBlockBufferCreateWithMemoryBlockErr error

// TryCMBlockBufferCreateWithMemoryBlock is like [CMBlockBufferCreateWithMemoryBlock] but returns an error
// instead of panicking if CMBlockBufferCreateWithMemoryBlock is unavailable at run time.
func TryCMBlockBufferCreateWithMemoryBlock(structureAllocator corefoundation.CFAllocatorRef, memoryBlock unsafe.Pointer, blockLength uintptr, blockAllocator corefoundation.CFAllocatorRef, customBlockSource *CMBlockBufferCustomBlockSource, offsetToData uintptr, dataLength uintptr, flags CMBlockBufferFlags, blockBufferOut *uintptr) (int32, error) {
	if _cMBlockBufferCreateWithMemoryBlock == nil {
		return 0, symbolCallError("CMBlockBufferCreateWithMemoryBlock", "10.7", _cMBlockBufferCreateWithMemoryBlockErr)
	}
	return _cMBlockBufferCreateWithMemoryBlock(structureAllocator, memoryBlock, blockLength, blockAllocator, customBlockSource, offsetToData, dataLength, flags, blockBufferOut), nil
}

// CMBlockBufferCreateWithMemoryBlock creates a block buffer that’s backed by a memory block.
//
// It panics if CMBlockBufferCreateWithMemoryBlock is unavailable at run time;
// use [TryCMBlockBufferCreateWithMemoryBlock] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBlockBufferCreateWithMemoryBlock(allocator:memoryBlock:blockLength:blockAllocator:customBlockSource:offsetToData:dataLength:flags:blockBufferOut:)
func CMBlockBufferCreateWithMemoryBlock(structureAllocator corefoundation.CFAllocatorRef, memoryBlock unsafe.Pointer, blockLength uintptr, blockAllocator corefoundation.CFAllocatorRef, customBlockSource *CMBlockBufferCustomBlockSource, offsetToData uintptr, dataLength uintptr, flags CMBlockBufferFlags, blockBufferOut *uintptr) int32 {
	result, callErr := TryCMBlockBufferCreateWithMemoryBlock(structureAllocator, memoryBlock, blockLength, blockAllocator, customBlockSource, offsetToData, dataLength, flags, blockBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBlockBufferFillDataBytes func(fillByte int8, destinationBuffer CMBlockBufferRef, offsetIntoDestination uintptr, dataLength uintptr) int32
var _cMBlockBufferFillDataBytesErr error

// TryCMBlockBufferFillDataBytes is like [CMBlockBufferFillDataBytes] but returns an error
// instead of panicking if CMBlockBufferFillDataBytes is unavailable at run time.
func TryCMBlockBufferFillDataBytes(fillByte int8, destinationBuffer CMBlockBufferRef, offsetIntoDestination uintptr, dataLength uintptr) (int32, error) {
	if _cMBlockBufferFillDataBytes == nil {
		return 0, symbolCallError("CMBlockBufferFillDataBytes", "10.7", _cMBlockBufferFillDataBytesErr)
	}
	return _cMBlockBufferFillDataBytes(fillByte, destinationBuffer, offsetIntoDestination, dataLength), nil
}

// CMBlockBufferFillDataBytes fills the destination buffer with the specified data byte.
//
// It panics if CMBlockBufferFillDataBytes is unavailable at run time;
// use [TryCMBlockBufferFillDataBytes] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBlockBufferFillDataBytes(with:blockBuffer:offsetIntoDestination:dataLength:)
func CMBlockBufferFillDataBytes(fillByte int8, destinationBuffer CMBlockBufferRef, offsetIntoDestination uintptr, dataLength uintptr) int32 {
	result, callErr := TryCMBlockBufferFillDataBytes(fillByte, destinationBuffer, offsetIntoDestination, dataLength)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBlockBufferGetDataLength func(theBuffer CMBlockBufferRef) uintptr
var _cMBlockBufferGetDataLengthErr error

// TryCMBlockBufferGetDataLength is like [CMBlockBufferGetDataLength] but returns an error
// instead of panicking if CMBlockBufferGetDataLength is unavailable at run time.
func TryCMBlockBufferGetDataLength(theBuffer CMBlockBufferRef) (uintptr, error) {
	if _cMBlockBufferGetDataLength == nil {
		return 0, symbolCallError("CMBlockBufferGetDataLength", "10.7", _cMBlockBufferGetDataLengthErr)
	}
	return _cMBlockBufferGetDataLength(theBuffer), nil
}

// CMBlockBufferGetDataLength returns the total length of data that’s accessible by a block buffer.
//
// It panics if CMBlockBufferGetDataLength is unavailable at run time;
// use [TryCMBlockBufferGetDataLength] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBlockBufferGetDataLength(_:)
func CMBlockBufferGetDataLength(theBuffer CMBlockBufferRef) uintptr {
	result, callErr := TryCMBlockBufferGetDataLength(theBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBlockBufferGetDataPointer func(theBuffer CMBlockBufferRef, offset uintptr, lengthAtOffsetOut *uintptr, totalLengthOut *uintptr, dataPointerOut **byte) int32
var _cMBlockBufferGetDataPointerErr error

// TryCMBlockBufferGetDataPointer is like [CMBlockBufferGetDataPointer] but returns an error
// instead of panicking if CMBlockBufferGetDataPointer is unavailable at run time.
func TryCMBlockBufferGetDataPointer(theBuffer CMBlockBufferRef, offset uintptr, lengthAtOffsetOut *uintptr, totalLengthOut *uintptr, dataPointerOut **byte) (int32, error) {
	if _cMBlockBufferGetDataPointer == nil {
		return 0, symbolCallError("CMBlockBufferGetDataPointer", "10.7", _cMBlockBufferGetDataPointerErr)
	}
	return _cMBlockBufferGetDataPointer(theBuffer, offset, lengthAtOffsetOut, totalLengthOut, dataPointerOut), nil
}

// CMBlockBufferGetDataPointer gains access to the data represented by a block buffer.
//
// It panics if CMBlockBufferGetDataPointer is unavailable at run time;
// use [TryCMBlockBufferGetDataPointer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBlockBufferGetDataPointer(_:atOffset:lengthAtOffsetOut:totalLengthOut:dataPointerOut:)
func CMBlockBufferGetDataPointer(theBuffer CMBlockBufferRef, offset uintptr, lengthAtOffsetOut *uintptr, totalLengthOut *uintptr, dataPointerOut **byte) int32 {
	result, callErr := TryCMBlockBufferGetDataPointer(theBuffer, offset, lengthAtOffsetOut, totalLengthOut, dataPointerOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBlockBufferGetTypeID func() uint
var _cMBlockBufferGetTypeIDErr error

// TryCMBlockBufferGetTypeID is like [CMBlockBufferGetTypeID] but returns an error
// instead of panicking if CMBlockBufferGetTypeID is unavailable at run time.
func TryCMBlockBufferGetTypeID() (uint, error) {
	if _cMBlockBufferGetTypeID == nil {
		return 0, symbolCallError("CMBlockBufferGetTypeID", "10.7", _cMBlockBufferGetTypeIDErr)
	}
	return _cMBlockBufferGetTypeID(), nil
}

// CMBlockBufferGetTypeID returns the type identifier for block buffer objects.
//
// It panics if CMBlockBufferGetTypeID is unavailable at run time;
// use [TryCMBlockBufferGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBlockBufferGetTypeID()
func CMBlockBufferGetTypeID() uint {
	result, callErr := TryCMBlockBufferGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBlockBufferIsEmpty func(theBuffer CMBlockBufferRef) bool
var _cMBlockBufferIsEmptyErr error

// TryCMBlockBufferIsEmpty is like [CMBlockBufferIsEmpty] but returns an error
// instead of panicking if CMBlockBufferIsEmpty is unavailable at run time.
func TryCMBlockBufferIsEmpty(theBuffer CMBlockBufferRef) (bool, error) {
	if _cMBlockBufferIsEmpty == nil {
		return false, symbolCallError("CMBlockBufferIsEmpty", "10.7", _cMBlockBufferIsEmptyErr)
	}
	return _cMBlockBufferIsEmpty(theBuffer), nil
}

// CMBlockBufferIsEmpty returns a Boolean value that indicates whether the buffer is empty.
//
// It panics if CMBlockBufferIsEmpty is unavailable at run time;
// use [TryCMBlockBufferIsEmpty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBlockBufferIsEmpty(_:)
func CMBlockBufferIsEmpty(theBuffer CMBlockBufferRef) bool {
	result, callErr := TryCMBlockBufferIsEmpty(theBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBlockBufferIsRangeContiguous func(theBuffer CMBlockBufferRef, offset uintptr, length uintptr) bool
var _cMBlockBufferIsRangeContiguousErr error

// TryCMBlockBufferIsRangeContiguous is like [CMBlockBufferIsRangeContiguous] but returns an error
// instead of panicking if CMBlockBufferIsRangeContiguous is unavailable at run time.
func TryCMBlockBufferIsRangeContiguous(theBuffer CMBlockBufferRef, offset uintptr, length uintptr) (bool, error) {
	if _cMBlockBufferIsRangeContiguous == nil {
		return false, symbolCallError("CMBlockBufferIsRangeContiguous", "10.7", _cMBlockBufferIsRangeContiguousErr)
	}
	return _cMBlockBufferIsRangeContiguous(theBuffer, offset, length), nil
}

// CMBlockBufferIsRangeContiguous returns a Boolean value that indicates whether the specified range within a block buffer is contiguous.
//
// It panics if CMBlockBufferIsRangeContiguous is unavailable at run time;
// use [TryCMBlockBufferIsRangeContiguous] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBlockBufferIsRangeContiguous(_:atOffset:length:)
func CMBlockBufferIsRangeContiguous(theBuffer CMBlockBufferRef, offset uintptr, length uintptr) bool {
	result, callErr := TryCMBlockBufferIsRangeContiguous(theBuffer, offset, length)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBlockBufferReplaceDataBytes func(sourceBytes unsafe.Pointer, destinationBuffer CMBlockBufferRef, offsetIntoDestination uintptr, dataLength uintptr) int32
var _cMBlockBufferReplaceDataBytesErr error

// TryCMBlockBufferReplaceDataBytes is like [CMBlockBufferReplaceDataBytes] but returns an error
// instead of panicking if CMBlockBufferReplaceDataBytes is unavailable at run time.
func TryCMBlockBufferReplaceDataBytes(sourceBytes unsafe.Pointer, destinationBuffer CMBlockBufferRef, offsetIntoDestination uintptr, dataLength uintptr) (int32, error) {
	if _cMBlockBufferReplaceDataBytes == nil {
		return 0, symbolCallError("CMBlockBufferReplaceDataBytes", "10.7", _cMBlockBufferReplaceDataBytesErr)
	}
	return _cMBlockBufferReplaceDataBytes(sourceBytes, destinationBuffer, offsetIntoDestination, dataLength), nil
}

// CMBlockBufferReplaceDataBytes copies bytes from a given memory block into a block buffer replacing bytes in the underlying data blocks.
//
// It panics if CMBlockBufferReplaceDataBytes is unavailable at run time;
// use [TryCMBlockBufferReplaceDataBytes] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBlockBufferReplaceDataBytes(with:blockBuffer:offsetIntoDestination:dataLength:)
func CMBlockBufferReplaceDataBytes(sourceBytes unsafe.Pointer, destinationBuffer CMBlockBufferRef, offsetIntoDestination uintptr, dataLength uintptr) int32 {
	result, callErr := TryCMBlockBufferReplaceDataBytes(sourceBytes, destinationBuffer, offsetIntoDestination, dataLength)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueCallForEachBuffer func(queue CMBufferQueueRef, callback func(unsafe.Pointer, unsafe.Pointer) int32, refcon uintptr) int32
var _cMBufferQueueCallForEachBufferErr error

// TryCMBufferQueueCallForEachBuffer is like [CMBufferQueueCallForEachBuffer] but returns an error
// instead of panicking if CMBufferQueueCallForEachBuffer is unavailable at run time.
func TryCMBufferQueueCallForEachBuffer(queue CMBufferQueueRef, callback func(unsafe.Pointer, unsafe.Pointer) int32, refcon uintptr) (int32, error) {
	if _cMBufferQueueCallForEachBuffer == nil {
		return 0, symbolCallError("CMBufferQueueCallForEachBuffer", "10.7", _cMBufferQueueCallForEachBufferErr)
	}
	return _cMBufferQueueCallForEachBuffer(queue, callback, refcon), nil
}

// CMBufferQueueCallForEachBuffer calls a function for every buffer in a queue.
//
// It panics if CMBufferQueueCallForEachBuffer is unavailable at run time;
// use [TryCMBufferQueueCallForEachBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueCallForEachBuffer(_:callback:refcon:)
func CMBufferQueueCallForEachBuffer(queue CMBufferQueueRef, callback func(unsafe.Pointer, unsafe.Pointer) int32, refcon uintptr) int32 {
	result, callErr := TryCMBufferQueueCallForEachBuffer(queue, callback, refcon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueContainsEndOfData func(queue CMBufferQueueRef) bool
var _cMBufferQueueContainsEndOfDataErr error

// TryCMBufferQueueContainsEndOfData is like [CMBufferQueueContainsEndOfData] but returns an error
// instead of panicking if CMBufferQueueContainsEndOfData is unavailable at run time.
func TryCMBufferQueueContainsEndOfData(queue CMBufferQueueRef) (bool, error) {
	if _cMBufferQueueContainsEndOfData == nil {
		return false, symbolCallError("CMBufferQueueContainsEndOfData", "10.7", _cMBufferQueueContainsEndOfDataErr)
	}
	return _cMBufferQueueContainsEndOfData(queue), nil
}

// CMBufferQueueContainsEndOfData returns a Boolean value that indicates whether a buffer queue has its end-of-data marker set.
//
// It panics if CMBufferQueueContainsEndOfData is unavailable at run time;
// use [TryCMBufferQueueContainsEndOfData] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueContainsEndOfData(_:)
func CMBufferQueueContainsEndOfData(queue CMBufferQueueRef) bool {
	result, callErr := TryCMBufferQueueContainsEndOfData(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueCopyHead func(queue CMBufferQueueRef) CMBufferRef
var _cMBufferQueueCopyHeadErr error

// TryCMBufferQueueCopyHead is like [CMBufferQueueCopyHead] but returns an error
// instead of panicking if CMBufferQueueCopyHead is unavailable at run time.
func TryCMBufferQueueCopyHead(queue CMBufferQueueRef) (CMBufferRef, error) {
	if _cMBufferQueueCopyHead == nil {
		return *new(CMBufferRef), symbolCallError("CMBufferQueueCopyHead", "14.0", _cMBufferQueueCopyHeadErr)
	}
	return _cMBufferQueueCopyHead(queue), nil
}

// CMBufferQueueCopyHead.
//
// It panics if CMBufferQueueCopyHead is unavailable at run time;
// use [TryCMBufferQueueCopyHead] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueCopyHead(_:)
func CMBufferQueueCopyHead(queue CMBufferQueueRef) CMBufferRef {
	result, callErr := TryCMBufferQueueCopyHead(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueCreate func(allocator corefoundation.CFAllocatorRef, capacity CMItemCount, callbacks *CMBufferCallbacks, queueOut *CMBufferQueueRef) int32
var _cMBufferQueueCreateErr error

// TryCMBufferQueueCreate is like [CMBufferQueueCreate] but returns an error
// instead of panicking if CMBufferQueueCreate is unavailable at run time.
func TryCMBufferQueueCreate(allocator corefoundation.CFAllocatorRef, capacity CMItemCount, callbacks *CMBufferCallbacks, queueOut *CMBufferQueueRef) (int32, error) {
	if _cMBufferQueueCreate == nil {
		return 0, symbolCallError("CMBufferQueueCreate", "10.7", _cMBufferQueueCreateErr)
	}
	return _cMBufferQueueCreate(allocator, capacity, callbacks, queueOut), nil
}

// CMBufferQueueCreate creates a buffer queue with callbacks to inspect buffers.
//
// It panics if CMBufferQueueCreate is unavailable at run time;
// use [TryCMBufferQueueCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueCreate(allocator:capacity:callbacks:queueOut:)
func CMBufferQueueCreate(allocator corefoundation.CFAllocatorRef, capacity CMItemCount, callbacks *CMBufferCallbacks, queueOut *CMBufferQueueRef) int32 {
	result, callErr := TryCMBufferQueueCreate(allocator, capacity, callbacks, queueOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueCreateWithHandlers func(allocator corefoundation.CFAllocatorRef, capacity CMItemCount, handlers *CMBufferHandlers, queueOut *CMBufferQueueRef) int32
var _cMBufferQueueCreateWithHandlersErr error

// TryCMBufferQueueCreateWithHandlers is like [CMBufferQueueCreateWithHandlers] but returns an error
// instead of panicking if CMBufferQueueCreateWithHandlers is unavailable at run time.
func TryCMBufferQueueCreateWithHandlers(allocator corefoundation.CFAllocatorRef, capacity CMItemCount, handlers *CMBufferHandlers, queueOut *CMBufferQueueRef) (int32, error) {
	if _cMBufferQueueCreateWithHandlers == nil {
		return 0, symbolCallError("CMBufferQueueCreateWithHandlers", "10.14.4", _cMBufferQueueCreateWithHandlersErr)
	}
	return _cMBufferQueueCreateWithHandlers(allocator, capacity, handlers, queueOut), nil
}

// CMBufferQueueCreateWithHandlers creates a buffer queue with handlers to inspect buffers.
//
// It panics if CMBufferQueueCreateWithHandlers is unavailable at run time;
// use [TryCMBufferQueueCreateWithHandlers] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueCreateWithHandlers(_:_:_:_:)
func CMBufferQueueCreateWithHandlers(allocator corefoundation.CFAllocatorRef, capacity CMItemCount, handlers *CMBufferHandlers, queueOut *CMBufferQueueRef) int32 {
	result, callErr := TryCMBufferQueueCreateWithHandlers(allocator, capacity, handlers, queueOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueDequeueAndRetain func(queue CMBufferQueueRef) CMBufferRef
var _cMBufferQueueDequeueAndRetainErr error

// TryCMBufferQueueDequeueAndRetain is like [CMBufferQueueDequeueAndRetain] but returns an error
// instead of panicking if CMBufferQueueDequeueAndRetain is unavailable at run time.
func TryCMBufferQueueDequeueAndRetain(queue CMBufferQueueRef) (CMBufferRef, error) {
	if _cMBufferQueueDequeueAndRetain == nil {
		return *new(CMBufferRef), symbolCallError("CMBufferQueueDequeueAndRetain", "10.7", _cMBufferQueueDequeueAndRetainErr)
	}
	return _cMBufferQueueDequeueAndRetain(queue), nil
}

// CMBufferQueueDequeueAndRetain dequeues a buffer from a queue.
//
// It panics if CMBufferQueueDequeueAndRetain is unavailable at run time;
// use [TryCMBufferQueueDequeueAndRetain] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueDequeue(_:)
func CMBufferQueueDequeueAndRetain(queue CMBufferQueueRef) CMBufferRef {
	result, callErr := TryCMBufferQueueDequeueAndRetain(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueDequeueIfDataReadyAndRetain func(queue CMBufferQueueRef) CMBufferRef
var _cMBufferQueueDequeueIfDataReadyAndRetainErr error

// TryCMBufferQueueDequeueIfDataReadyAndRetain is like [CMBufferQueueDequeueIfDataReadyAndRetain] but returns an error
// instead of panicking if CMBufferQueueDequeueIfDataReadyAndRetain is unavailable at run time.
func TryCMBufferQueueDequeueIfDataReadyAndRetain(queue CMBufferQueueRef) (CMBufferRef, error) {
	if _cMBufferQueueDequeueIfDataReadyAndRetain == nil {
		return *new(CMBufferRef), symbolCallError("CMBufferQueueDequeueIfDataReadyAndRetain", "10.7", _cMBufferQueueDequeueIfDataReadyAndRetainErr)
	}
	return _cMBufferQueueDequeueIfDataReadyAndRetain(queue), nil
}

// CMBufferQueueDequeueIfDataReadyAndRetain dequeues a buffer from a queue, if it’s ready.
//
// It panics if CMBufferQueueDequeueIfDataReadyAndRetain is unavailable at run time;
// use [TryCMBufferQueueDequeueIfDataReadyAndRetain] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueDequeueIfDataReady(_:)
func CMBufferQueueDequeueIfDataReadyAndRetain(queue CMBufferQueueRef) CMBufferRef {
	result, callErr := TryCMBufferQueueDequeueIfDataReadyAndRetain(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueEnqueue func(queue CMBufferQueueRef, buf CMBufferRef) int32
var _cMBufferQueueEnqueueErr error

// TryCMBufferQueueEnqueue is like [CMBufferQueueEnqueue] but returns an error
// instead of panicking if CMBufferQueueEnqueue is unavailable at run time.
func TryCMBufferQueueEnqueue(queue CMBufferQueueRef, buf CMBufferRef) (int32, error) {
	if _cMBufferQueueEnqueue == nil {
		return 0, symbolCallError("CMBufferQueueEnqueue", "10.7", _cMBufferQueueEnqueueErr)
	}
	return _cMBufferQueueEnqueue(queue, buf), nil
}

// CMBufferQueueEnqueue enqueues a buffer onto a queue.
//
// It panics if CMBufferQueueEnqueue is unavailable at run time;
// use [TryCMBufferQueueEnqueue] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueEnqueue(_:buffer:)
func CMBufferQueueEnqueue(queue CMBufferQueueRef, buf CMBufferRef) int32 {
	result, callErr := TryCMBufferQueueEnqueue(queue, buf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueGetBufferCount func(queue CMBufferQueueRef) CMItemCount
var _cMBufferQueueGetBufferCountErr error

// TryCMBufferQueueGetBufferCount is like [CMBufferQueueGetBufferCount] but returns an error
// instead of panicking if CMBufferQueueGetBufferCount is unavailable at run time.
func TryCMBufferQueueGetBufferCount(queue CMBufferQueueRef) (CMItemCount, error) {
	if _cMBufferQueueGetBufferCount == nil {
		return *new(CMItemCount), symbolCallError("CMBufferQueueGetBufferCount", "10.7", _cMBufferQueueGetBufferCountErr)
	}
	return _cMBufferQueueGetBufferCount(queue), nil
}

// CMBufferQueueGetBufferCount gets the number of buffers in the queue.
//
// It panics if CMBufferQueueGetBufferCount is unavailable at run time;
// use [TryCMBufferQueueGetBufferCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueGetBufferCount(_:)
func CMBufferQueueGetBufferCount(queue CMBufferQueueRef) CMItemCount {
	result, callErr := TryCMBufferQueueGetBufferCount(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTS func() *CMBufferCallbacks
var _cMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTSErr error

// TryCMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTS is like [CMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTS] but returns an error
// instead of panicking if CMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTS is unavailable at run time.
func TryCMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTS() (*CMBufferCallbacks, error) {
	if _cMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTS == nil {
		return nil, symbolCallError("CMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTS", "10.7", _cMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTSErr)
	}
	return _cMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTS(), nil
}

// CMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTS returns a pointer to a structure that contains callbacks to sort sample buffers by output presentation timestamp.
//
// It panics if CMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTS is unavailable at run time;
// use [TryCMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTS] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTS()
func CMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTS() *CMBufferCallbacks {
	result, callErr := TryCMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTS()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueGetCallbacksForUnsortedSampleBuffers func() *CMBufferCallbacks
var _cMBufferQueueGetCallbacksForUnsortedSampleBuffersErr error

// TryCMBufferQueueGetCallbacksForUnsortedSampleBuffers is like [CMBufferQueueGetCallbacksForUnsortedSampleBuffers] but returns an error
// instead of panicking if CMBufferQueueGetCallbacksForUnsortedSampleBuffers is unavailable at run time.
func TryCMBufferQueueGetCallbacksForUnsortedSampleBuffers() (*CMBufferCallbacks, error) {
	if _cMBufferQueueGetCallbacksForUnsortedSampleBuffers == nil {
		return nil, symbolCallError("CMBufferQueueGetCallbacksForUnsortedSampleBuffers", "10.7", _cMBufferQueueGetCallbacksForUnsortedSampleBuffersErr)
	}
	return _cMBufferQueueGetCallbacksForUnsortedSampleBuffers(), nil
}

// CMBufferQueueGetCallbacksForUnsortedSampleBuffers returns a pointer to a callback structure for unsorted sample buffers.
//
// It panics if CMBufferQueueGetCallbacksForUnsortedSampleBuffers is unavailable at run time;
// use [TryCMBufferQueueGetCallbacksForUnsortedSampleBuffers] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueGetCallbacksForUnsortedSampleBuffers()
func CMBufferQueueGetCallbacksForUnsortedSampleBuffers() *CMBufferCallbacks {
	result, callErr := TryCMBufferQueueGetCallbacksForUnsortedSampleBuffers()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueGetDuration func(queue CMBufferQueueRef) CMTime
var _cMBufferQueueGetDurationErr error

// TryCMBufferQueueGetDuration is like [CMBufferQueueGetDuration] but returns an error
// instead of panicking if CMBufferQueueGetDuration is unavailable at run time.
func TryCMBufferQueueGetDuration(queue CMBufferQueueRef) (CMTime, error) {
	if _cMBufferQueueGetDuration == nil {
		return CMTime{}, symbolCallError("CMBufferQueueGetDuration", "10.7", _cMBufferQueueGetDurationErr)
	}
	return _cMBufferQueueGetDuration(queue), nil
}

// CMBufferQueueGetDuration gets the duration of a buffer queue.
//
// It panics if CMBufferQueueGetDuration is unavailable at run time;
// use [TryCMBufferQueueGetDuration] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueGetDuration(_:)
func CMBufferQueueGetDuration(queue CMBufferQueueRef) CMTime {
	result, callErr := TryCMBufferQueueGetDuration(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueGetEndPresentationTimeStamp func(queue CMBufferQueueRef) CMTime
var _cMBufferQueueGetEndPresentationTimeStampErr error

// TryCMBufferQueueGetEndPresentationTimeStamp is like [CMBufferQueueGetEndPresentationTimeStamp] but returns an error
// instead of panicking if CMBufferQueueGetEndPresentationTimeStamp is unavailable at run time.
func TryCMBufferQueueGetEndPresentationTimeStamp(queue CMBufferQueueRef) (CMTime, error) {
	if _cMBufferQueueGetEndPresentationTimeStamp == nil {
		return CMTime{}, symbolCallError("CMBufferQueueGetEndPresentationTimeStamp", "10.7", _cMBufferQueueGetEndPresentationTimeStampErr)
	}
	return _cMBufferQueueGetEndPresentationTimeStamp(queue), nil
}

// CMBufferQueueGetEndPresentationTimeStamp gets the greatest end presentation timestamp of a buffer queue.
//
// It panics if CMBufferQueueGetEndPresentationTimeStamp is unavailable at run time;
// use [TryCMBufferQueueGetEndPresentationTimeStamp] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueGetEndPresentationTimeStamp(_:)
func CMBufferQueueGetEndPresentationTimeStamp(queue CMBufferQueueRef) CMTime {
	result, callErr := TryCMBufferQueueGetEndPresentationTimeStamp(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueGetFirstDecodeTimeStamp func(queue CMBufferQueueRef) CMTime
var _cMBufferQueueGetFirstDecodeTimeStampErr error

// TryCMBufferQueueGetFirstDecodeTimeStamp is like [CMBufferQueueGetFirstDecodeTimeStamp] but returns an error
// instead of panicking if CMBufferQueueGetFirstDecodeTimeStamp is unavailable at run time.
func TryCMBufferQueueGetFirstDecodeTimeStamp(queue CMBufferQueueRef) (CMTime, error) {
	if _cMBufferQueueGetFirstDecodeTimeStamp == nil {
		return CMTime{}, symbolCallError("CMBufferQueueGetFirstDecodeTimeStamp", "10.7", _cMBufferQueueGetFirstDecodeTimeStampErr)
	}
	return _cMBufferQueueGetFirstDecodeTimeStamp(queue), nil
}

// CMBufferQueueGetFirstDecodeTimeStamp gets the decode timestamp of the first buffer in a buffer queue.
//
// It panics if CMBufferQueueGetFirstDecodeTimeStamp is unavailable at run time;
// use [TryCMBufferQueueGetFirstDecodeTimeStamp] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueGetFirstDecodeTimeStamp(_:)
func CMBufferQueueGetFirstDecodeTimeStamp(queue CMBufferQueueRef) CMTime {
	result, callErr := TryCMBufferQueueGetFirstDecodeTimeStamp(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueGetFirstPresentationTimeStamp func(queue CMBufferQueueRef) CMTime
var _cMBufferQueueGetFirstPresentationTimeStampErr error

// TryCMBufferQueueGetFirstPresentationTimeStamp is like [CMBufferQueueGetFirstPresentationTimeStamp] but returns an error
// instead of panicking if CMBufferQueueGetFirstPresentationTimeStamp is unavailable at run time.
func TryCMBufferQueueGetFirstPresentationTimeStamp(queue CMBufferQueueRef) (CMTime, error) {
	if _cMBufferQueueGetFirstPresentationTimeStamp == nil {
		return CMTime{}, symbolCallError("CMBufferQueueGetFirstPresentationTimeStamp", "10.7", _cMBufferQueueGetFirstPresentationTimeStampErr)
	}
	return _cMBufferQueueGetFirstPresentationTimeStamp(queue), nil
}

// CMBufferQueueGetFirstPresentationTimeStamp gets the presentation timestamp of the first buffer in a buffer queue.
//
// It panics if CMBufferQueueGetFirstPresentationTimeStamp is unavailable at run time;
// use [TryCMBufferQueueGetFirstPresentationTimeStamp] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueGetFirstPresentationTimeStamp(_:)
func CMBufferQueueGetFirstPresentationTimeStamp(queue CMBufferQueueRef) CMTime {
	result, callErr := TryCMBufferQueueGetFirstPresentationTimeStamp(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueGetHead func(queue CMBufferQueueRef) CMBufferRef
var _cMBufferQueueGetHeadErr error

// TryCMBufferQueueGetHead is like [CMBufferQueueGetHead] but returns an error
// instead of panicking if CMBufferQueueGetHead is unavailable at run time.
func TryCMBufferQueueGetHead(queue CMBufferQueueRef) (CMBufferRef, error) {
	if _cMBufferQueueGetHead == nil {
		return *new(CMBufferRef), symbolCallError("CMBufferQueueGetHead", "10.7", _cMBufferQueueGetHeadErr)
	}
	return _cMBufferQueueGetHead(queue), nil
}

// CMBufferQueueGetHead retrieves the next buffer from a queue, but doesn’t remove it.
//
// It panics if CMBufferQueueGetHead is unavailable at run time;
// use [TryCMBufferQueueGetHead] to get an error instead.
//
// Deprecated: Deprecated since macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueGetHead(_:)
func CMBufferQueueGetHead(queue CMBufferQueueRef) CMBufferRef {
	result, callErr := TryCMBufferQueueGetHead(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueGetMaxPresentationTimeStamp func(queue CMBufferQueueRef) CMTime
var _cMBufferQueueGetMaxPresentationTimeStampErr error

// TryCMBufferQueueGetMaxPresentationTimeStamp is like [CMBufferQueueGetMaxPresentationTimeStamp] but returns an error
// instead of panicking if CMBufferQueueGetMaxPresentationTimeStamp is unavailable at run time.
func TryCMBufferQueueGetMaxPresentationTimeStamp(queue CMBufferQueueRef) (CMTime, error) {
	if _cMBufferQueueGetMaxPresentationTimeStamp == nil {
		return CMTime{}, symbolCallError("CMBufferQueueGetMaxPresentationTimeStamp", "10.7", _cMBufferQueueGetMaxPresentationTimeStampErr)
	}
	return _cMBufferQueueGetMaxPresentationTimeStamp(queue), nil
}

// CMBufferQueueGetMaxPresentationTimeStamp gets the greatest presentation timestamp of a buffer queue.
//
// It panics if CMBufferQueueGetMaxPresentationTimeStamp is unavailable at run time;
// use [TryCMBufferQueueGetMaxPresentationTimeStamp] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueGetMaxPresentationTimeStamp(_:)
func CMBufferQueueGetMaxPresentationTimeStamp(queue CMBufferQueueRef) CMTime {
	result, callErr := TryCMBufferQueueGetMaxPresentationTimeStamp(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueGetMinDecodeTimeStamp func(queue CMBufferQueueRef) CMTime
var _cMBufferQueueGetMinDecodeTimeStampErr error

// TryCMBufferQueueGetMinDecodeTimeStamp is like [CMBufferQueueGetMinDecodeTimeStamp] but returns an error
// instead of panicking if CMBufferQueueGetMinDecodeTimeStamp is unavailable at run time.
func TryCMBufferQueueGetMinDecodeTimeStamp(queue CMBufferQueueRef) (CMTime, error) {
	if _cMBufferQueueGetMinDecodeTimeStamp == nil {
		return CMTime{}, symbolCallError("CMBufferQueueGetMinDecodeTimeStamp", "10.7", _cMBufferQueueGetMinDecodeTimeStampErr)
	}
	return _cMBufferQueueGetMinDecodeTimeStamp(queue), nil
}

// CMBufferQueueGetMinDecodeTimeStamp gets the earliest decode timestamp of a buffer queue.
//
// It panics if CMBufferQueueGetMinDecodeTimeStamp is unavailable at run time;
// use [TryCMBufferQueueGetMinDecodeTimeStamp] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueGetMinDecodeTimeStamp(_:)
func CMBufferQueueGetMinDecodeTimeStamp(queue CMBufferQueueRef) CMTime {
	result, callErr := TryCMBufferQueueGetMinDecodeTimeStamp(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueGetMinPresentationTimeStamp func(queue CMBufferQueueRef) CMTime
var _cMBufferQueueGetMinPresentationTimeStampErr error

// TryCMBufferQueueGetMinPresentationTimeStamp is like [CMBufferQueueGetMinPresentationTimeStamp] but returns an error
// instead of panicking if CMBufferQueueGetMinPresentationTimeStamp is unavailable at run time.
func TryCMBufferQueueGetMinPresentationTimeStamp(queue CMBufferQueueRef) (CMTime, error) {
	if _cMBufferQueueGetMinPresentationTimeStamp == nil {
		return CMTime{}, symbolCallError("CMBufferQueueGetMinPresentationTimeStamp", "10.7", _cMBufferQueueGetMinPresentationTimeStampErr)
	}
	return _cMBufferQueueGetMinPresentationTimeStamp(queue), nil
}

// CMBufferQueueGetMinPresentationTimeStamp gets the earliest presentation timestamp of a buffer queue.
//
// It panics if CMBufferQueueGetMinPresentationTimeStamp is unavailable at run time;
// use [TryCMBufferQueueGetMinPresentationTimeStamp] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueGetMinPresentationTimeStamp(_:)
func CMBufferQueueGetMinPresentationTimeStamp(queue CMBufferQueueRef) CMTime {
	result, callErr := TryCMBufferQueueGetMinPresentationTimeStamp(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueGetTotalSize func(queue CMBufferQueueRef) uintptr
var _cMBufferQueueGetTotalSizeErr error

// TryCMBufferQueueGetTotalSize is like [CMBufferQueueGetTotalSize] but returns an error
// instead of panicking if CMBufferQueueGetTotalSize is unavailable at run time.
func TryCMBufferQueueGetTotalSize(queue CMBufferQueueRef) (uintptr, error) {
	if _cMBufferQueueGetTotalSize == nil {
		return 0, symbolCallError("CMBufferQueueGetTotalSize", "10.10", _cMBufferQueueGetTotalSizeErr)
	}
	return _cMBufferQueueGetTotalSize(queue), nil
}

// CMBufferQueueGetTotalSize gets the total size of all sample buffers of a buffer queue.
//
// It panics if CMBufferQueueGetTotalSize is unavailable at run time;
// use [TryCMBufferQueueGetTotalSize] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueGetTotalSize(_:)
func CMBufferQueueGetTotalSize(queue CMBufferQueueRef) uintptr {
	result, callErr := TryCMBufferQueueGetTotalSize(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueGetTypeID func() uint
var _cMBufferQueueGetTypeIDErr error

// TryCMBufferQueueGetTypeID is like [CMBufferQueueGetTypeID] but returns an error
// instead of panicking if CMBufferQueueGetTypeID is unavailable at run time.
func TryCMBufferQueueGetTypeID() (uint, error) {
	if _cMBufferQueueGetTypeID == nil {
		return 0, symbolCallError("CMBufferQueueGetTypeID", "10.7", _cMBufferQueueGetTypeIDErr)
	}
	return _cMBufferQueueGetTypeID(), nil
}

// CMBufferQueueGetTypeID returns the type identifier of buffer queue objects.
//
// It panics if CMBufferQueueGetTypeID is unavailable at run time;
// use [TryCMBufferQueueGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueGetTypeID()
func CMBufferQueueGetTypeID() uint {
	result, callErr := TryCMBufferQueueGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueInstallTrigger func(queue CMBufferQueueRef, callback CMBufferQueueTriggerCallback, refcon uintptr, condition CMBufferQueueTriggerCondition, time CMTime, triggerTokenOut *CMBufferQueueTriggerToken) int32
var _cMBufferQueueInstallTriggerErr error

// TryCMBufferQueueInstallTrigger is like [CMBufferQueueInstallTrigger] but returns an error
// instead of panicking if CMBufferQueueInstallTrigger is unavailable at run time.
func TryCMBufferQueueInstallTrigger(queue CMBufferQueueRef, callback CMBufferQueueTriggerCallback, refcon uintptr, condition CMBufferQueueTriggerCondition, time CMTime, triggerTokenOut *CMBufferQueueTriggerToken) (int32, error) {
	if _cMBufferQueueInstallTrigger == nil {
		return 0, symbolCallError("CMBufferQueueInstallTrigger", "10.7", _cMBufferQueueInstallTriggerErr)
	}
	return _cMBufferQueueInstallTrigger(queue, callback, refcon, condition, time, triggerTokenOut), nil
}

// CMBufferQueueInstallTrigger installs a trigger with a callback on a buffer queue.
//
// It panics if CMBufferQueueInstallTrigger is unavailable at run time;
// use [TryCMBufferQueueInstallTrigger] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueInstallTrigger(_:callback:refcon:condition:time:triggerTokenOut:)
func CMBufferQueueInstallTrigger(queue CMBufferQueueRef, callback CMBufferQueueTriggerCallback, refcon uintptr, condition CMBufferQueueTriggerCondition, time CMTime, triggerTokenOut *CMBufferQueueTriggerToken) int32 {
	result, callErr := TryCMBufferQueueInstallTrigger(queue, callback, refcon, condition, time, triggerTokenOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueInstallTriggerHandler func(queue CMBufferQueueRef, condition CMBufferQueueTriggerCondition, time CMTime, triggerTokenOut *CMBufferQueueTriggerToken, handler unsafe.Pointer) int32
var _cMBufferQueueInstallTriggerHandlerErr error

// TryCMBufferQueueInstallTriggerHandler is like [CMBufferQueueInstallTriggerHandler] but returns an error
// instead of panicking if CMBufferQueueInstallTriggerHandler is unavailable at run time.
func TryCMBufferQueueInstallTriggerHandler(queue CMBufferQueueRef, condition CMBufferQueueTriggerCondition, time CMTime, triggerTokenOut *CMBufferQueueTriggerToken, handler CMBufferQueueTriggerHandler) (int32, error) {
	if _cMBufferQueueInstallTriggerHandler == nil {
		return 0, symbolCallError("CMBufferQueueInstallTriggerHandler", "10.14.4", _cMBufferQueueInstallTriggerHandlerErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 unsafe.Pointer) { handler(blockArg0) })
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	return _cMBufferQueueInstallTriggerHandler(queue, condition, time, triggerTokenOut, _block0), nil
}

// CMBufferQueueInstallTriggerHandler installs a trigger with a handler on a buffer queue.
//
// It panics if CMBufferQueueInstallTriggerHandler is unavailable at run time;
// use [TryCMBufferQueueInstallTriggerHandler] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueInstallTriggerHandler(_:_:_:_:_:)
func CMBufferQueueInstallTriggerHandler(queue CMBufferQueueRef, condition CMBufferQueueTriggerCondition, time CMTime, triggerTokenOut *CMBufferQueueTriggerToken, handler CMBufferQueueTriggerHandler) int32 {
	result, callErr := TryCMBufferQueueInstallTriggerHandler(queue, condition, time, triggerTokenOut, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueInstallTriggerHandlerWithIntegerThreshold func(queue CMBufferQueueRef, condition CMBufferQueueTriggerCondition, threshold CMItemCount, triggerTokenOut *CMBufferQueueTriggerToken, handler unsafe.Pointer) int32
var _cMBufferQueueInstallTriggerHandlerWithIntegerThresholdErr error

// TryCMBufferQueueInstallTriggerHandlerWithIntegerThreshold is like [CMBufferQueueInstallTriggerHandlerWithIntegerThreshold] but returns an error
// instead of panicking if CMBufferQueueInstallTriggerHandlerWithIntegerThreshold is unavailable at run time.
func TryCMBufferQueueInstallTriggerHandlerWithIntegerThreshold(queue CMBufferQueueRef, condition CMBufferQueueTriggerCondition, threshold CMItemCount, triggerTokenOut *CMBufferQueueTriggerToken, handler CMBufferQueueTriggerHandler) (int32, error) {
	if _cMBufferQueueInstallTriggerHandlerWithIntegerThreshold == nil {
		return 0, symbolCallError("CMBufferQueueInstallTriggerHandlerWithIntegerThreshold", "10.14.4", _cMBufferQueueInstallTriggerHandlerWithIntegerThresholdErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 unsafe.Pointer) { handler(blockArg0) })
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	return _cMBufferQueueInstallTriggerHandlerWithIntegerThreshold(queue, condition, threshold, triggerTokenOut, _block0), nil
}

// CMBufferQueueInstallTriggerHandlerWithIntegerThreshold installs a trigger with a handler and threshold on a buffer queue.
//
// It panics if CMBufferQueueInstallTriggerHandlerWithIntegerThreshold is unavailable at run time;
// use [TryCMBufferQueueInstallTriggerHandlerWithIntegerThreshold] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueInstallTriggerHandlerWithIntegerThreshold(_:_:_:_:_:)
func CMBufferQueueInstallTriggerHandlerWithIntegerThreshold(queue CMBufferQueueRef, condition CMBufferQueueTriggerCondition, threshold CMItemCount, triggerTokenOut *CMBufferQueueTriggerToken, handler CMBufferQueueTriggerHandler) int32 {
	result, callErr := TryCMBufferQueueInstallTriggerHandlerWithIntegerThreshold(queue, condition, threshold, triggerTokenOut, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueInstallTriggerWithIntegerThreshold func(queue CMBufferQueueRef, callback CMBufferQueueTriggerCallback, refcon uintptr, condition CMBufferQueueTriggerCondition, threshold CMItemCount, triggerTokenOut *CMBufferQueueTriggerToken) int32
var _cMBufferQueueInstallTriggerWithIntegerThresholdErr error

// TryCMBufferQueueInstallTriggerWithIntegerThreshold is like [CMBufferQueueInstallTriggerWithIntegerThreshold] but returns an error
// instead of panicking if CMBufferQueueInstallTriggerWithIntegerThreshold is unavailable at run time.
func TryCMBufferQueueInstallTriggerWithIntegerThreshold(queue CMBufferQueueRef, callback CMBufferQueueTriggerCallback, refcon uintptr, condition CMBufferQueueTriggerCondition, threshold CMItemCount, triggerTokenOut *CMBufferQueueTriggerToken) (int32, error) {
	if _cMBufferQueueInstallTriggerWithIntegerThreshold == nil {
		return 0, symbolCallError("CMBufferQueueInstallTriggerWithIntegerThreshold", "10.7", _cMBufferQueueInstallTriggerWithIntegerThresholdErr)
	}
	return _cMBufferQueueInstallTriggerWithIntegerThreshold(queue, callback, refcon, condition, threshold, triggerTokenOut), nil
}

// CMBufferQueueInstallTriggerWithIntegerThreshold installs a trigger with a callback and threshold on a buffer queue.
//
// It panics if CMBufferQueueInstallTriggerWithIntegerThreshold is unavailable at run time;
// use [TryCMBufferQueueInstallTriggerWithIntegerThreshold] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueInstallTriggerWithIntegerThreshold(_:callback:refcon:condition:threshold:triggerTokenOut:)
func CMBufferQueueInstallTriggerWithIntegerThreshold(queue CMBufferQueueRef, callback CMBufferQueueTriggerCallback, refcon uintptr, condition CMBufferQueueTriggerCondition, threshold CMItemCount, triggerTokenOut *CMBufferQueueTriggerToken) int32 {
	result, callErr := TryCMBufferQueueInstallTriggerWithIntegerThreshold(queue, callback, refcon, condition, threshold, triggerTokenOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueIsAtEndOfData func(queue CMBufferQueueRef) bool
var _cMBufferQueueIsAtEndOfDataErr error

// TryCMBufferQueueIsAtEndOfData is like [CMBufferQueueIsAtEndOfData] but returns an error
// instead of panicking if CMBufferQueueIsAtEndOfData is unavailable at run time.
func TryCMBufferQueueIsAtEndOfData(queue CMBufferQueueRef) (bool, error) {
	if _cMBufferQueueIsAtEndOfData == nil {
		return false, symbolCallError("CMBufferQueueIsAtEndOfData", "10.7", _cMBufferQueueIsAtEndOfDataErr)
	}
	return _cMBufferQueueIsAtEndOfData(queue), nil
}

// CMBufferQueueIsAtEndOfData returns a Boolean value that indicates whether a buffer queue has its end-of-data marker set, and is now empty.
//
// It panics if CMBufferQueueIsAtEndOfData is unavailable at run time;
// use [TryCMBufferQueueIsAtEndOfData] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueIsAtEndOfData(_:)
func CMBufferQueueIsAtEndOfData(queue CMBufferQueueRef) bool {
	result, callErr := TryCMBufferQueueIsAtEndOfData(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueIsEmpty func(queue CMBufferQueueRef) bool
var _cMBufferQueueIsEmptyErr error

// TryCMBufferQueueIsEmpty is like [CMBufferQueueIsEmpty] but returns an error
// instead of panicking if CMBufferQueueIsEmpty is unavailable at run time.
func TryCMBufferQueueIsEmpty(queue CMBufferQueueRef) (bool, error) {
	if _cMBufferQueueIsEmpty == nil {
		return false, symbolCallError("CMBufferQueueIsEmpty", "10.7", _cMBufferQueueIsEmptyErr)
	}
	return _cMBufferQueueIsEmpty(queue), nil
}

// CMBufferQueueIsEmpty returns a Boolean value that indicates whether a buffer queue is empty.
//
// It panics if CMBufferQueueIsEmpty is unavailable at run time;
// use [TryCMBufferQueueIsEmpty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueIsEmpty(_:)
func CMBufferQueueIsEmpty(queue CMBufferQueueRef) bool {
	result, callErr := TryCMBufferQueueIsEmpty(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueMarkEndOfData func(queue CMBufferQueueRef) int32
var _cMBufferQueueMarkEndOfDataErr error

// TryCMBufferQueueMarkEndOfData is like [CMBufferQueueMarkEndOfData] but returns an error
// instead of panicking if CMBufferQueueMarkEndOfData is unavailable at run time.
func TryCMBufferQueueMarkEndOfData(queue CMBufferQueueRef) (int32, error) {
	if _cMBufferQueueMarkEndOfData == nil {
		return 0, symbolCallError("CMBufferQueueMarkEndOfData", "10.7", _cMBufferQueueMarkEndOfDataErr)
	}
	return _cMBufferQueueMarkEndOfData(queue), nil
}

// CMBufferQueueMarkEndOfData sets a marker to indicate this queue doesn’t allow enqueuing new buffers.
//
// It panics if CMBufferQueueMarkEndOfData is unavailable at run time;
// use [TryCMBufferQueueMarkEndOfData] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueMarkEndOfData(_:)
func CMBufferQueueMarkEndOfData(queue CMBufferQueueRef) int32 {
	result, callErr := TryCMBufferQueueMarkEndOfData(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueRemoveTrigger func(queue CMBufferQueueRef, triggerToken CMBufferQueueTriggerToken) int32
var _cMBufferQueueRemoveTriggerErr error

// TryCMBufferQueueRemoveTrigger is like [CMBufferQueueRemoveTrigger] but returns an error
// instead of panicking if CMBufferQueueRemoveTrigger is unavailable at run time.
func TryCMBufferQueueRemoveTrigger(queue CMBufferQueueRef, triggerToken CMBufferQueueTriggerToken) (int32, error) {
	if _cMBufferQueueRemoveTrigger == nil {
		return 0, symbolCallError("CMBufferQueueRemoveTrigger", "10.7", _cMBufferQueueRemoveTriggerErr)
	}
	return _cMBufferQueueRemoveTrigger(queue, triggerToken), nil
}

// CMBufferQueueRemoveTrigger removes a previously installed trigger from a buffer queue.
//
// It panics if CMBufferQueueRemoveTrigger is unavailable at run time;
// use [TryCMBufferQueueRemoveTrigger] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueRemoveTrigger(_:triggerToken:)
func CMBufferQueueRemoveTrigger(queue CMBufferQueueRef, triggerToken CMBufferQueueTriggerToken) int32 {
	result, callErr := TryCMBufferQueueRemoveTrigger(queue, triggerToken)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueReset func(queue CMBufferQueueRef) int32
var _cMBufferQueueResetErr error

// TryCMBufferQueueReset is like [CMBufferQueueReset] but returns an error
// instead of panicking if CMBufferQueueReset is unavailable at run time.
func TryCMBufferQueueReset(queue CMBufferQueueRef) (int32, error) {
	if _cMBufferQueueReset == nil {
		return 0, symbolCallError("CMBufferQueueReset", "10.7", _cMBufferQueueResetErr)
	}
	return _cMBufferQueueReset(queue), nil
}

// CMBufferQueueReset resets a buffer queue, which allows it to enqueue new buffers.
//
// It panics if CMBufferQueueReset is unavailable at run time;
// use [TryCMBufferQueueReset] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueReset(_:)
func CMBufferQueueReset(queue CMBufferQueueRef) int32 {
	result, callErr := TryCMBufferQueueReset(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueResetWithCallback func(queue CMBufferQueueRef, callback func(unsafe.Pointer, unsafe.Pointer), refcon uintptr) int32
var _cMBufferQueueResetWithCallbackErr error

// TryCMBufferQueueResetWithCallback is like [CMBufferQueueResetWithCallback] but returns an error
// instead of panicking if CMBufferQueueResetWithCallback is unavailable at run time.
func TryCMBufferQueueResetWithCallback(queue CMBufferQueueRef, callback func(unsafe.Pointer, unsafe.Pointer), refcon uintptr) (int32, error) {
	if _cMBufferQueueResetWithCallback == nil {
		return 0, symbolCallError("CMBufferQueueResetWithCallback", "10.7", _cMBufferQueueResetWithCallbackErr)
	}
	return _cMBufferQueueResetWithCallback(queue, callback, refcon), nil
}

// CMBufferQueueResetWithCallback a callback that invokes a function for every buffer in a queue and then resets the queue.
//
// It panics if CMBufferQueueResetWithCallback is unavailable at run time;
// use [TryCMBufferQueueResetWithCallback] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueResetWithCallback(_:callback:refcon:)
func CMBufferQueueResetWithCallback(queue CMBufferQueueRef, callback func(unsafe.Pointer, unsafe.Pointer), refcon uintptr) int32 {
	result, callErr := TryCMBufferQueueResetWithCallback(queue, callback, refcon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueSetValidationCallback func(queue CMBufferQueueRef, callback CMBufferValidationCallback, refcon uintptr) int32
var _cMBufferQueueSetValidationCallbackErr error

// TryCMBufferQueueSetValidationCallback is like [CMBufferQueueSetValidationCallback] but returns an error
// instead of panicking if CMBufferQueueSetValidationCallback is unavailable at run time.
func TryCMBufferQueueSetValidationCallback(queue CMBufferQueueRef, callback CMBufferValidationCallback, refcon uintptr) (int32, error) {
	if _cMBufferQueueSetValidationCallback == nil {
		return 0, symbolCallError("CMBufferQueueSetValidationCallback", "10.7", _cMBufferQueueSetValidationCallbackErr)
	}
	return _cMBufferQueueSetValidationCallback(queue, callback, refcon), nil
}

// CMBufferQueueSetValidationCallback a validation callback for the queue to call before enqueuing buffers.
//
// It panics if CMBufferQueueSetValidationCallback is unavailable at run time;
// use [TryCMBufferQueueSetValidationCallback] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueSetValidationCallback(_:callback:refcon:)
func CMBufferQueueSetValidationCallback(queue CMBufferQueueRef, callback CMBufferValidationCallback, refcon uintptr) int32 {
	result, callErr := TryCMBufferQueueSetValidationCallback(queue, callback, refcon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueSetValidationHandler func(queue CMBufferQueueRef, handler unsafe.Pointer) int32
var _cMBufferQueueSetValidationHandlerErr error

// TryCMBufferQueueSetValidationHandler is like [CMBufferQueueSetValidationHandler] but returns an error
// instead of panicking if CMBufferQueueSetValidationHandler is unavailable at run time.
func TryCMBufferQueueSetValidationHandler(queue CMBufferQueueRef, handler CMBufferValidationHandler) (int32, error) {
	if _cMBufferQueueSetValidationHandler == nil {
		return 0, symbolCallError("CMBufferQueueSetValidationHandler", "10.14.4", _cMBufferQueueSetValidationHandlerErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 unsafe.Pointer, blockArg1 unsafe.Pointer) int32 {
		return handler(blockArg0, blockArg1)
	})
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	return _cMBufferQueueSetValidationHandler(queue, _block0), nil
}

// CMBufferQueueSetValidationHandler a validation handler for the queue to call before enqueuing buffers.
//
// It panics if CMBufferQueueSetValidationHandler is unavailable at run time;
// use [TryCMBufferQueueSetValidationHandler] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueSetValidationHandler(_:_:)
func CMBufferQueueSetValidationHandler(queue CMBufferQueueRef, handler CMBufferValidationHandler) int32 {
	result, callErr := TryCMBufferQueueSetValidationHandler(queue, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMBufferQueueTestTrigger func(queue CMBufferQueueRef, triggerToken CMBufferQueueTriggerToken) bool
var _cMBufferQueueTestTriggerErr error

// TryCMBufferQueueTestTrigger is like [CMBufferQueueTestTrigger] but returns an error
// instead of panicking if CMBufferQueueTestTrigger is unavailable at run time.
func TryCMBufferQueueTestTrigger(queue CMBufferQueueRef, triggerToken CMBufferQueueTriggerToken) (bool, error) {
	if _cMBufferQueueTestTrigger == nil {
		return false, symbolCallError("CMBufferQueueTestTrigger", "10.7", _cMBufferQueueTestTriggerErr)
	}
	return _cMBufferQueueTestTrigger(queue, triggerToken), nil
}

// CMBufferQueueTestTrigger tests whether the trigger condition is true for the specified buffer queue.
//
// It panics if CMBufferQueueTestTrigger is unavailable at run time;
// use [TryCMBufferQueueTestTrigger] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMBufferQueueTestTrigger(_:triggerToken:)
func CMBufferQueueTestTrigger(queue CMBufferQueueRef, triggerToken CMBufferQueueTriggerToken) bool {
	result, callErr := TryCMBufferQueueTestTrigger(queue, triggerToken)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMClockConvertHostTimeToSystemUnits func(hostTime CMTime) uint64
var _cMClockConvertHostTimeToSystemUnitsErr error

// TryCMClockConvertHostTimeToSystemUnits is like [CMClockConvertHostTimeToSystemUnits] but returns an error
// instead of panicking if CMClockConvertHostTimeToSystemUnits is unavailable at run time.
func TryCMClockConvertHostTimeToSystemUnits(hostTime CMTime) (uint64, error) {
	if _cMClockConvertHostTimeToSystemUnits == nil {
		return 0, symbolCallError("CMClockConvertHostTimeToSystemUnits", "10.8", _cMClockConvertHostTimeToSystemUnitsErr)
	}
	return _cMClockConvertHostTimeToSystemUnits(hostTime), nil
}

// CMClockConvertHostTimeToSystemUnits converts a host time from a core media time structure to the host time’s native units.
//
// It panics if CMClockConvertHostTimeToSystemUnits is unavailable at run time;
// use [TryCMClockConvertHostTimeToSystemUnits] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMClockConvertHostTimeToSystemUnits(_:)
func CMClockConvertHostTimeToSystemUnits(hostTime CMTime) uint64 {
	result, callErr := TryCMClockConvertHostTimeToSystemUnits(hostTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMClockGetAnchorTime func(clock CMClockRef, clockTimeOut *CMTime, referenceClockTimeOut *CMTime) int32
var _cMClockGetAnchorTimeErr error

// TryCMClockGetAnchorTime is like [CMClockGetAnchorTime] but returns an error
// instead of panicking if CMClockGetAnchorTime is unavailable at run time.
func TryCMClockGetAnchorTime(clock CMClockRef, clockTimeOut *CMTime, referenceClockTimeOut *CMTime) (int32, error) {
	if _cMClockGetAnchorTime == nil {
		return 0, symbolCallError("CMClockGetAnchorTime", "10.8", _cMClockGetAnchorTimeErr)
	}
	return _cMClockGetAnchorTime(clock, clockTimeOut, referenceClockTimeOut), nil
}

// CMClockGetAnchorTime returns the current time from a clock and the matching time from the clock’s reference clock.
//
// It panics if CMClockGetAnchorTime is unavailable at run time;
// use [TryCMClockGetAnchorTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMClockGetAnchorTime(_:clockTimeOut:referenceClockTimeOut:)
func CMClockGetAnchorTime(clock CMClockRef, clockTimeOut *CMTime, referenceClockTimeOut *CMTime) int32 {
	result, callErr := TryCMClockGetAnchorTime(clock, clockTimeOut, referenceClockTimeOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMClockGetHostTimeClock func() CMClockRef
var _cMClockGetHostTimeClockErr error

// TryCMClockGetHostTimeClock is like [CMClockGetHostTimeClock] but returns an error
// instead of panicking if CMClockGetHostTimeClock is unavailable at run time.
func TryCMClockGetHostTimeClock() (CMClockRef, error) {
	if _cMClockGetHostTimeClock == nil {
		return *new(CMClockRef), symbolCallError("CMClockGetHostTimeClock", "10.8", _cMClockGetHostTimeClockErr)
	}
	return _cMClockGetHostTimeClock(), nil
}

// CMClockGetHostTimeClock returns a reference to the singleton clock that reflects the host time.
//
// It panics if CMClockGetHostTimeClock is unavailable at run time;
// use [TryCMClockGetHostTimeClock] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMClockGetHostTimeClock()
func CMClockGetHostTimeClock() CMClockRef {
	result, callErr := TryCMClockGetHostTimeClock()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMClockGetTime func(clock CMClockRef) CMTime
var _cMClockGetTimeErr error

// TryCMClockGetTime is like [CMClockGetTime] but returns an error
// instead of panicking if CMClockGetTime is unavailable at run time.
func TryCMClockGetTime(clock CMClockRef) (CMTime, error) {
	if _cMClockGetTime == nil {
		return CMTime{}, symbolCallError("CMClockGetTime", "10.8", _cMClockGetTimeErr)
	}
	return _cMClockGetTime(clock), nil
}

// CMClockGetTime returns the current time from a clock.
//
// It panics if CMClockGetTime is unavailable at run time;
// use [TryCMClockGetTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMClockGetTime(_:)
func CMClockGetTime(clock CMClockRef) CMTime {
	result, callErr := TryCMClockGetTime(clock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMClockGetTypeID func() uint
var _cMClockGetTypeIDErr error

// TryCMClockGetTypeID is like [CMClockGetTypeID] but returns an error
// instead of panicking if CMClockGetTypeID is unavailable at run time.
func TryCMClockGetTypeID() (uint, error) {
	if _cMClockGetTypeID == nil {
		return 0, symbolCallError("CMClockGetTypeID", "10.8", _cMClockGetTypeIDErr)
	}
	return _cMClockGetTypeID(), nil
}

// CMClockGetTypeID returns the core foundation type identifier of a clock type.
//
// It panics if CMClockGetTypeID is unavailable at run time;
// use [TryCMClockGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMClockGetTypeID()
func CMClockGetTypeID() uint {
	result, callErr := TryCMClockGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMClockInvalidate func(clock CMClockRef)
var _cMClockInvalidateErr error

// TryCMClockInvalidate is like [CMClockInvalidate] but returns an error
// instead of panicking if CMClockInvalidate is unavailable at run time.
func TryCMClockInvalidate(clock CMClockRef) error {
	if _cMClockInvalidate == nil {
		return symbolCallError("CMClockInvalidate", "10.8", _cMClockInvalidateErr)
	}
	_cMClockInvalidate(clock)
	return nil
}

// CMClockInvalidate stops the clock.
//
// It panics if CMClockInvalidate is unavailable at run time;
// use [TryCMClockInvalidate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMClockInvalidate(_:)
func CMClockInvalidate(clock CMClockRef) {
	if callErr := TryCMClockInvalidate(clock); callErr != nil {
		panic(callErr)
	}
}

var _cMClockMakeHostTimeFromSystemUnits func(hostTime uint64) CMTime
var _cMClockMakeHostTimeFromSystemUnitsErr error

// TryCMClockMakeHostTimeFromSystemUnits is like [CMClockMakeHostTimeFromSystemUnits] but returns an error
// instead of panicking if CMClockMakeHostTimeFromSystemUnits is unavailable at run time.
func TryCMClockMakeHostTimeFromSystemUnits(hostTime uint64) (CMTime, error) {
	if _cMClockMakeHostTimeFromSystemUnits == nil {
		return CMTime{}, symbolCallError("CMClockMakeHostTimeFromSystemUnits", "10.8", _cMClockMakeHostTimeFromSystemUnitsErr)
	}
	return _cMClockMakeHostTimeFromSystemUnits(hostTime), nil
}

// CMClockMakeHostTimeFromSystemUnits converts a host time from native units to a core media time structure.
//
// It panics if CMClockMakeHostTimeFromSystemUnits is unavailable at run time;
// use [TryCMClockMakeHostTimeFromSystemUnits] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMClockMakeHostTimeFromSystemUnits(_:)
func CMClockMakeHostTimeFromSystemUnits(hostTime uint64) CMTime {
	result, callErr := TryCMClockMakeHostTimeFromSystemUnits(hostTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMClockMightDrift func(clock CMClockRef, otherClock CMClockRef) bool
var _cMClockMightDriftErr error

// TryCMClockMightDrift is like [CMClockMightDrift] but returns an error
// instead of panicking if CMClockMightDrift is unavailable at run time.
func TryCMClockMightDrift(clock CMClockRef, otherClock CMClockRef) (bool, error) {
	if _cMClockMightDrift == nil {
		return false, symbolCallError("CMClockMightDrift", "10.8", _cMClockMightDriftErr)
	}
	return _cMClockMightDrift(clock, otherClock), nil
}

// CMClockMightDrift returns a Boolean value that indicates whether it’s possible for two clocks to drift relative to each other.
//
// It panics if CMClockMightDrift is unavailable at run time;
// use [TryCMClockMightDrift] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMClockMightDrift(_:otherClock:)
func CMClockMightDrift(clock CMClockRef, otherClock CMClockRef) bool {
	result, callErr := TryCMClockMightDrift(clock, otherClock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBuffer func(allocator corefoundation.CFAllocatorRef, closedCaptionFormatDescription CMClosedCaptionFormatDescriptionRef, flavor CMClosedCaptionDescriptionFlavor, blockBufferOut *uintptr) int32
var _cMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBufferErr error

// TryCMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBuffer is like [CMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBuffer] but returns an error
// instead of panicking if CMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBuffer is unavailable at run time.
func TryCMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, closedCaptionFormatDescription CMClosedCaptionFormatDescriptionRef, flavor CMClosedCaptionDescriptionFlavor, blockBufferOut *uintptr) (int32, error) {
	if _cMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBuffer == nil {
		return 0, symbolCallError("CMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBuffer", "10.10", _cMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBufferErr)
	}
	return _cMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBuffer(allocator, closedCaptionFormatDescription, flavor, blockBufferOut), nil
}

// CMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBuffer copies the contents of a closed caption format description to a buffer in big-endian byte order.
//
// It panics if CMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBuffer is unavailable at run time;
// use [TryCMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBuffer(allocator:closedCaptionFormatDescription:flavor:blockBufferOut:)
func CMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, closedCaptionFormatDescription CMClosedCaptionFormatDescriptionRef, flavor CMClosedCaptionDescriptionFlavor, blockBufferOut *uintptr) int32 {
	result, callErr := TryCMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBuffer(allocator, closedCaptionFormatDescription, flavor, blockBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBuffer func(allocator corefoundation.CFAllocatorRef, closedCaptionDescriptionBlockBuffer CMBlockBufferRef, flavor CMClosedCaptionDescriptionFlavor, formatDescriptionOut *CMClosedCaptionFormatDescriptionRef) int32
var _cMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBufferErr error

// TryCMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBuffer is like [CMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBuffer] but returns an error
// instead of panicking if CMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBuffer is unavailable at run time.
func TryCMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, closedCaptionDescriptionBlockBuffer CMBlockBufferRef, flavor CMClosedCaptionDescriptionFlavor, formatDescriptionOut *CMClosedCaptionFormatDescriptionRef) (int32, error) {
	if _cMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBuffer == nil {
		return 0, symbolCallError("CMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBuffer", "10.10", _cMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBufferErr)
	}
	return _cMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBuffer(allocator, closedCaptionDescriptionBlockBuffer, flavor, formatDescriptionOut), nil
}

// CMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBuffer creates a closed caption format description from a big-endian closed caption description structure in a buffer.
//
// It panics if CMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBuffer is unavailable at run time;
// use [TryCMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBuffer(allocator:bigEndianClosedCaptionDescriptionBlockBuffer:flavor:formatDescriptionOut:)
func CMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, closedCaptionDescriptionBlockBuffer CMBlockBufferRef, flavor CMClosedCaptionDescriptionFlavor, formatDescriptionOut *CMClosedCaptionFormatDescriptionRef) int32 {
	result, callErr := TryCMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBuffer(allocator, closedCaptionDescriptionBlockBuffer, flavor, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionData func(allocator corefoundation.CFAllocatorRef, closedCaptionDescriptionData *byte, size uintptr, flavor CMClosedCaptionDescriptionFlavor, formatDescriptionOut *CMClosedCaptionFormatDescriptionRef) int32
var _cMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionDataErr error

// TryCMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionData is like [CMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionData] but returns an error
// instead of panicking if CMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionData is unavailable at run time.
func TryCMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionData(allocator corefoundation.CFAllocatorRef, closedCaptionDescriptionData []byte, size uintptr, flavor CMClosedCaptionDescriptionFlavor, formatDescriptionOut *CMClosedCaptionFormatDescriptionRef) (int32, error) {
	if _cMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionData == nil {
		return 0, symbolCallError("CMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionData", "10.10", _cMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionDataErr)
	}
	return _cMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionData(allocator, unsafe.SliceData(closedCaptionDescriptionData), size, flavor, formatDescriptionOut), nil
}

// CMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionData creates a closed caption format description from a big-endian closed caption description structure.
//
// It panics if CMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionData is unavailable at run time;
// use [TryCMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionData] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionData(allocator:bigEndianClosedCaptionDescriptionData:size:flavor:formatDescriptionOut:)
func CMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionData(allocator corefoundation.CFAllocatorRef, closedCaptionDescriptionData []byte, size uintptr, flavor CMClosedCaptionDescriptionFlavor, formatDescriptionOut *CMClosedCaptionFormatDescriptionRef) int32 {
	result, callErr := TryCMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionData(allocator, closedCaptionDescriptionData, size, flavor, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMCopyDictionaryOfAttachments func(allocator corefoundation.CFAllocatorRef, target CMAttachmentBearerRef, attachmentMode uint32) corefoundation.CFDictionaryRef
var _cMCopyDictionaryOfAttachmentsErr error

// TryCMCopyDictionaryOfAttachments is like [CMCopyDictionaryOfAttachments] but returns an error
// instead of panicking if CMCopyDictionaryOfAttachments is unavailable at run time.
func TryCMCopyDictionaryOfAttachments(allocator corefoundation.CFAllocatorRef, target CMAttachmentBearerRef, attachmentMode uint32) (corefoundation.CFDictionaryRef, error) {
	if _cMCopyDictionaryOfAttachments == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CMCopyDictionaryOfAttachments", "10.7", _cMCopyDictionaryOfAttachmentsErr)
	}
	return _cMCopyDictionaryOfAttachments(allocator, target, attachmentMode), nil
}

// CMCopyDictionaryOfAttachments returns a dictionary of all attachments for an attachment bearer object.
//
// It panics if CMCopyDictionaryOfAttachments is unavailable at run time;
// use [TryCMCopyDictionaryOfAttachments] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMCopyDictionaryOfAttachments(allocator:target:attachmentMode:)
func CMCopyDictionaryOfAttachments(allocator corefoundation.CFAllocatorRef, target CMAttachmentBearerRef, attachmentMode uint32) corefoundation.CFDictionaryRef {
	result, callErr := TryCMCopyDictionaryOfAttachments(allocator, target, attachmentMode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayout func(soundDescriptionBlockBuffer CMBlockBufferRef, flavor CMSoundDescriptionFlavor) bool
var _cMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayoutErr error

// TryCMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayout is like [CMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayout] but returns an error
// instead of panicking if CMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayout is unavailable at run time.
func TryCMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayout(soundDescriptionBlockBuffer CMBlockBufferRef, flavor CMSoundDescriptionFlavor) (bool, error) {
	if _cMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayout == nil {
		return false, symbolCallError("CMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayout", "10.10", _cMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayoutErr)
	}
	return _cMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayout(soundDescriptionBlockBuffer, flavor), nil
}

// CMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayout returns a Boolean value that indicates whether the sample tables need to use the legacy constant bit-rate encoding layout.
//
// It panics if CMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayout is unavailable at run time;
// use [TryCMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayout] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayout(_:flavor:)
func CMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayout(soundDescriptionBlockBuffer CMBlockBufferRef, flavor CMSoundDescriptionFlavor) bool {
	result, callErr := TryCMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayout(soundDescriptionBlockBuffer, flavor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMFormatDescriptionCreate func(allocator corefoundation.CFAllocatorRef, mediaType CMMediaType, mediaSubType uint32, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMFormatDescriptionRef) int32
var _cMFormatDescriptionCreateErr error

// TryCMFormatDescriptionCreate is like [CMFormatDescriptionCreate] but returns an error
// instead of panicking if CMFormatDescriptionCreate is unavailable at run time.
func TryCMFormatDescriptionCreate(allocator corefoundation.CFAllocatorRef, mediaType CMMediaType, mediaSubType uint32, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMFormatDescriptionRef) (int32, error) {
	if _cMFormatDescriptionCreate == nil {
		return 0, symbolCallError("CMFormatDescriptionCreate", "10.7", _cMFormatDescriptionCreateErr)
	}
	return _cMFormatDescriptionCreate(allocator, mediaType, mediaSubType, extensions, formatDescriptionOut), nil
}

// CMFormatDescriptionCreate creates a format description for general use.
//
// It panics if CMFormatDescriptionCreate is unavailable at run time;
// use [TryCMFormatDescriptionCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMFormatDescriptionCreate(allocator:mediaType:mediaSubType:extensions:formatDescriptionOut:)
func CMFormatDescriptionCreate(allocator corefoundation.CFAllocatorRef, mediaType CMMediaType, mediaSubType uint32, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMFormatDescriptionRef) int32 {
	result, callErr := TryCMFormatDescriptionCreate(allocator, mediaType, mediaSubType, extensions, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMFormatDescriptionEqual func(formatDescription CMFormatDescriptionRef, otherFormatDescription CMFormatDescriptionRef) bool
var _cMFormatDescriptionEqualErr error

// TryCMFormatDescriptionEqual is like [CMFormatDescriptionEqual] but returns an error
// instead of panicking if CMFormatDescriptionEqual is unavailable at run time.
func TryCMFormatDescriptionEqual(formatDescription CMFormatDescriptionRef, otherFormatDescription CMFormatDescriptionRef) (bool, error) {
	if _cMFormatDescriptionEqual == nil {
		return false, symbolCallError("CMFormatDescriptionEqual", "10.7", _cMFormatDescriptionEqualErr)
	}
	return _cMFormatDescriptionEqual(formatDescription, otherFormatDescription), nil
}

// CMFormatDescriptionEqual returns a Boolean value that indicates whether two format descriptions are equal.
//
// It panics if CMFormatDescriptionEqual is unavailable at run time;
// use [TryCMFormatDescriptionEqual] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMFormatDescriptionEqual(_:otherFormatDescription:)
func CMFormatDescriptionEqual(formatDescription CMFormatDescriptionRef, otherFormatDescription CMFormatDescriptionRef) bool {
	result, callErr := TryCMFormatDescriptionEqual(formatDescription, otherFormatDescription)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMFormatDescriptionEqualIgnoringExtensionKeys func(formatDescription CMFormatDescriptionRef, otherFormatDescription CMFormatDescriptionRef, formatDescriptionExtensionKeysToIgnore corefoundation.CFTypeRef, sampleDescriptionExtensionAtomKeysToIgnore corefoundation.CFTypeRef) bool
var _cMFormatDescriptionEqualIgnoringExtensionKeysErr error

// TryCMFormatDescriptionEqualIgnoringExtensionKeys is like [CMFormatDescriptionEqualIgnoringExtensionKeys] but returns an error
// instead of panicking if CMFormatDescriptionEqualIgnoringExtensionKeys is unavailable at run time.
func TryCMFormatDescriptionEqualIgnoringExtensionKeys(formatDescription CMFormatDescriptionRef, otherFormatDescription CMFormatDescriptionRef, formatDescriptionExtensionKeysToIgnore corefoundation.CFTypeRef, sampleDescriptionExtensionAtomKeysToIgnore corefoundation.CFTypeRef) (bool, error) {
	if _cMFormatDescriptionEqualIgnoringExtensionKeys == nil {
		return false, symbolCallError("CMFormatDescriptionEqualIgnoringExtensionKeys", "10.7", _cMFormatDescriptionEqualIgnoringExtensionKeysErr)
	}
	return _cMFormatDescriptionEqualIgnoringExtensionKeys(formatDescription, otherFormatDescription, formatDescriptionExtensionKeysToIgnore, sampleDescriptionExtensionAtomKeysToIgnore), nil
}

// CMFormatDescriptionEqualIgnoringExtensionKeys returns a Boolean value that indicates whether two format descriptions are equal, ignoring differences in the extension keys you specify.
//
// It panics if CMFormatDescriptionEqualIgnoringExtensionKeys is unavailable at run time;
// use [TryCMFormatDescriptionEqualIgnoringExtensionKeys] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMFormatDescriptionEqualIgnoringExtensionKeys(_:otherFormatDescription:extensionKeysToIgnore:sampleDescriptionExtensionAtomKeysToIgnore:)
func CMFormatDescriptionEqualIgnoringExtensionKeys(formatDescription CMFormatDescriptionRef, otherFormatDescription CMFormatDescriptionRef, formatDescriptionExtensionKeysToIgnore corefoundation.CFTypeRef, sampleDescriptionExtensionAtomKeysToIgnore corefoundation.CFTypeRef) bool {
	result, callErr := TryCMFormatDescriptionEqualIgnoringExtensionKeys(formatDescription, otherFormatDescription, formatDescriptionExtensionKeysToIgnore, sampleDescriptionExtensionAtomKeysToIgnore)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMFormatDescriptionGetExtension func(desc CMFormatDescriptionRef, extensionKey corefoundation.CFStringRef) corefoundation.CFPropertyListRef
var _cMFormatDescriptionGetExtensionErr error

// TryCMFormatDescriptionGetExtension is like [CMFormatDescriptionGetExtension] but returns an error
// instead of panicking if CMFormatDescriptionGetExtension is unavailable at run time.
func TryCMFormatDescriptionGetExtension(desc CMFormatDescriptionRef, extensionKey corefoundation.CFStringRef) (corefoundation.CFPropertyListRef, error) {
	if _cMFormatDescriptionGetExtension == nil {
		return *new(corefoundation.CFPropertyListRef), symbolCallError("CMFormatDescriptionGetExtension", "10.7", _cMFormatDescriptionGetExtensionErr)
	}
	return _cMFormatDescriptionGetExtension(desc, extensionKey), nil
}

// CMFormatDescriptionGetExtension returns an extension from the format description by using an extension key.
//
// It panics if CMFormatDescriptionGetExtension is unavailable at run time;
// use [TryCMFormatDescriptionGetExtension] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMFormatDescriptionGetExtension(_:extensionKey:)
func CMFormatDescriptionGetExtension(desc CMFormatDescriptionRef, extensionKey corefoundation.CFStringRef) corefoundation.CFPropertyListRef {
	result, callErr := TryCMFormatDescriptionGetExtension(desc, extensionKey)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMFormatDescriptionGetExtensions func(desc CMFormatDescriptionRef) corefoundation.CFDictionaryRef
var _cMFormatDescriptionGetExtensionsErr error

// TryCMFormatDescriptionGetExtensions is like [CMFormatDescriptionGetExtensions] but returns an error
// instead of panicking if CMFormatDescriptionGetExtensions is unavailable at run time.
func TryCMFormatDescriptionGetExtensions(desc CMFormatDescriptionRef) (corefoundation.CFDictionaryRef, error) {
	if _cMFormatDescriptionGetExtensions == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CMFormatDescriptionGetExtensions", "10.7", _cMFormatDescriptionGetExtensionsErr)
	}
	return _cMFormatDescriptionGetExtensions(desc), nil
}

// CMFormatDescriptionGetExtensions returns all of the extensions for a format description.
//
// It panics if CMFormatDescriptionGetExtensions is unavailable at run time;
// use [TryCMFormatDescriptionGetExtensions] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMFormatDescriptionGetExtensions(_:)
func CMFormatDescriptionGetExtensions(desc CMFormatDescriptionRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCMFormatDescriptionGetExtensions(desc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMFormatDescriptionGetMediaSubType func(desc CMFormatDescriptionRef) uint32
var _cMFormatDescriptionGetMediaSubTypeErr error

// TryCMFormatDescriptionGetMediaSubType is like [CMFormatDescriptionGetMediaSubType] but returns an error
// instead of panicking if CMFormatDescriptionGetMediaSubType is unavailable at run time.
func TryCMFormatDescriptionGetMediaSubType(desc CMFormatDescriptionRef) (uint32, error) {
	if _cMFormatDescriptionGetMediaSubType == nil {
		return 0, symbolCallError("CMFormatDescriptionGetMediaSubType", "10.7", _cMFormatDescriptionGetMediaSubTypeErr)
	}
	return _cMFormatDescriptionGetMediaSubType(desc), nil
}

// CMFormatDescriptionGetMediaSubType returns the media subtype of a format description.
//
// It panics if CMFormatDescriptionGetMediaSubType is unavailable at run time;
// use [TryCMFormatDescriptionGetMediaSubType] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMFormatDescriptionGetMediaSubType(_:)
func CMFormatDescriptionGetMediaSubType(desc CMFormatDescriptionRef) uint32 {
	result, callErr := TryCMFormatDescriptionGetMediaSubType(desc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMFormatDescriptionGetMediaType func(desc CMFormatDescriptionRef) CMMediaType
var _cMFormatDescriptionGetMediaTypeErr error

// TryCMFormatDescriptionGetMediaType is like [CMFormatDescriptionGetMediaType] but returns an error
// instead of panicking if CMFormatDescriptionGetMediaType is unavailable at run time.
func TryCMFormatDescriptionGetMediaType(desc CMFormatDescriptionRef) (CMMediaType, error) {
	if _cMFormatDescriptionGetMediaType == nil {
		return *new(CMMediaType), symbolCallError("CMFormatDescriptionGetMediaType", "10.7", _cMFormatDescriptionGetMediaTypeErr)
	}
	return _cMFormatDescriptionGetMediaType(desc), nil
}

// CMFormatDescriptionGetMediaType returns the media type of a format description.
//
// It panics if CMFormatDescriptionGetMediaType is unavailable at run time;
// use [TryCMFormatDescriptionGetMediaType] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMFormatDescriptionGetMediaType(_:)
func CMFormatDescriptionGetMediaType(desc CMFormatDescriptionRef) CMMediaType {
	result, callErr := TryCMFormatDescriptionGetMediaType(desc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMFormatDescriptionGetTypeID func() uint
var _cMFormatDescriptionGetTypeIDErr error

// TryCMFormatDescriptionGetTypeID is like [CMFormatDescriptionGetTypeID] but returns an error
// instead of panicking if CMFormatDescriptionGetTypeID is unavailable at run time.
func TryCMFormatDescriptionGetTypeID() (uint, error) {
	if _cMFormatDescriptionGetTypeID == nil {
		return 0, symbolCallError("CMFormatDescriptionGetTypeID", "10.7", _cMFormatDescriptionGetTypeIDErr)
	}
	return _cMFormatDescriptionGetTypeID(), nil
}

// CMFormatDescriptionGetTypeID returns the Core Foundation type identifier that identifies format description objects.
//
// It panics if CMFormatDescriptionGetTypeID is unavailable at run time;
// use [TryCMFormatDescriptionGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMFormatDescriptionGetTypeID()
func CMFormatDescriptionGetTypeID() uint {
	result, callErr := TryCMFormatDescriptionGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMGetAttachment func(target CMAttachmentBearerRef, key corefoundation.CFStringRef, attachmentModeOut *uint32) corefoundation.CFTypeRef
var _cMGetAttachmentErr error

// TryCMGetAttachment is like [CMGetAttachment] but returns an error
// instead of panicking if CMGetAttachment is unavailable at run time.
func TryCMGetAttachment(target CMAttachmentBearerRef, key corefoundation.CFStringRef, attachmentModeOut *uint32) (corefoundation.CFTypeRef, error) {
	if _cMGetAttachment == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("CMGetAttachment", "10.7", _cMGetAttachmentErr)
	}
	return _cMGetAttachment(target, key, attachmentModeOut), nil
}

// CMGetAttachment returns an attachment from an attachment bearer object.
//
// It panics if CMGetAttachment is unavailable at run time;
// use [TryCMGetAttachment] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMGetAttachment(_:key:attachmentModeOut:)
func CMGetAttachment(target CMAttachmentBearerRef, key corefoundation.CFStringRef, attachmentModeOut *uint32) corefoundation.CFTypeRef {
	result, callErr := TryCMGetAttachment(target, key, attachmentModeOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMemoryPoolCreate func(options corefoundation.CFDictionaryRef) CMMemoryPoolRef
var _cMMemoryPoolCreateErr error

// TryCMMemoryPoolCreate is like [CMMemoryPoolCreate] but returns an error
// instead of panicking if CMMemoryPoolCreate is unavailable at run time.
func TryCMMemoryPoolCreate(options corefoundation.CFDictionaryRef) (CMMemoryPoolRef, error) {
	if _cMMemoryPoolCreate == nil {
		return *new(CMMemoryPoolRef), symbolCallError("CMMemoryPoolCreate", "10.8", _cMMemoryPoolCreateErr)
	}
	return _cMMemoryPoolCreate(options), nil
}

// CMMemoryPoolCreate creates a memory pool.
//
// It panics if CMMemoryPoolCreate is unavailable at run time;
// use [TryCMMemoryPoolCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMemoryPoolCreate(options:)
func CMMemoryPoolCreate(options corefoundation.CFDictionaryRef) CMMemoryPoolRef {
	result, callErr := TryCMMemoryPoolCreate(options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMemoryPoolFlush func(pool CMMemoryPoolRef)
var _cMMemoryPoolFlushErr error

// TryCMMemoryPoolFlush is like [CMMemoryPoolFlush] but returns an error
// instead of panicking if CMMemoryPoolFlush is unavailable at run time.
func TryCMMemoryPoolFlush(pool CMMemoryPoolRef) error {
	if _cMMemoryPoolFlush == nil {
		return symbolCallError("CMMemoryPoolFlush", "10.8", _cMMemoryPoolFlushErr)
	}
	_cMMemoryPoolFlush(pool)
	return nil
}

// CMMemoryPoolFlush deallocates all memory the pool holds.
//
// It panics if CMMemoryPoolFlush is unavailable at run time;
// use [TryCMMemoryPoolFlush] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMemoryPoolFlush(_:)
func CMMemoryPoolFlush(pool CMMemoryPoolRef) {
	if callErr := TryCMMemoryPoolFlush(pool); callErr != nil {
		panic(callErr)
	}
}

var _cMMemoryPoolGetAllocator func(pool CMMemoryPoolRef) corefoundation.CFAllocatorRef
var _cMMemoryPoolGetAllocatorErr error

// TryCMMemoryPoolGetAllocator is like [CMMemoryPoolGetAllocator] but returns an error
// instead of panicking if CMMemoryPoolGetAllocator is unavailable at run time.
func TryCMMemoryPoolGetAllocator(pool CMMemoryPoolRef) (corefoundation.CFAllocatorRef, error) {
	if _cMMemoryPoolGetAllocator == nil {
		return *new(corefoundation.CFAllocatorRef), symbolCallError("CMMemoryPoolGetAllocator", "10.8", _cMMemoryPoolGetAllocatorErr)
	}
	return _cMMemoryPoolGetAllocator(pool), nil
}

// CMMemoryPoolGetAllocator returns the allocator for the memory pool.
//
// It panics if CMMemoryPoolGetAllocator is unavailable at run time;
// use [TryCMMemoryPoolGetAllocator] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMemoryPoolGetAllocator(_:)
func CMMemoryPoolGetAllocator(pool CMMemoryPoolRef) corefoundation.CFAllocatorRef {
	result, callErr := TryCMMemoryPoolGetAllocator(pool)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMemoryPoolGetTypeID func() uint
var _cMMemoryPoolGetTypeIDErr error

// TryCMMemoryPoolGetTypeID is like [CMMemoryPoolGetTypeID] but returns an error
// instead of panicking if CMMemoryPoolGetTypeID is unavailable at run time.
func TryCMMemoryPoolGetTypeID() (uint, error) {
	if _cMMemoryPoolGetTypeID == nil {
		return 0, symbolCallError("CMMemoryPoolGetTypeID", "10.8", _cMMemoryPoolGetTypeIDErr)
	}
	return _cMMemoryPoolGetTypeID(), nil
}

// CMMemoryPoolGetTypeID returns the type identifier of memory pool objects.
//
// It panics if CMMemoryPoolGetTypeID is unavailable at run time;
// use [TryCMMemoryPoolGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMemoryPoolGetTypeID()
func CMMemoryPoolGetTypeID() uint {
	result, callErr := TryCMMemoryPoolGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMemoryPoolInvalidate func(pool CMMemoryPoolRef)
var _cMMemoryPoolInvalidateErr error

// TryCMMemoryPoolInvalidate is like [CMMemoryPoolInvalidate] but returns an error
// instead of panicking if CMMemoryPoolInvalidate is unavailable at run time.
func TryCMMemoryPoolInvalidate(pool CMMemoryPoolRef) error {
	if _cMMemoryPoolInvalidate == nil {
		return symbolCallError("CMMemoryPoolInvalidate", "10.8", _cMMemoryPoolInvalidateErr)
	}
	_cMMemoryPoolInvalidate(pool)
	return nil
}

// CMMemoryPoolInvalidate invalidates the memory pool, which causes its allocator to stop recycling memory.
//
// It panics if CMMemoryPoolInvalidate is unavailable at run time;
// use [TryCMMemoryPoolInvalidate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMemoryPoolInvalidate(_:)
func CMMemoryPoolInvalidate(pool CMMemoryPoolRef) {
	if callErr := TryCMMemoryPoolInvalidate(pool); callErr != nil {
		panic(callErr)
	}
}

var _cMMetadataCreateIdentifierForKeyAndKeySpace func(allocator corefoundation.CFAllocatorRef, key corefoundation.CFTypeRef, keySpace corefoundation.CFStringRef, identifierOut *corefoundation.CFStringRef) int32
var _cMMetadataCreateIdentifierForKeyAndKeySpaceErr error

// TryCMMetadataCreateIdentifierForKeyAndKeySpace is like [CMMetadataCreateIdentifierForKeyAndKeySpace] but returns an error
// instead of panicking if CMMetadataCreateIdentifierForKeyAndKeySpace is unavailable at run time.
func TryCMMetadataCreateIdentifierForKeyAndKeySpace(allocator corefoundation.CFAllocatorRef, key corefoundation.CFTypeRef, keySpace corefoundation.CFStringRef, identifierOut *corefoundation.CFStringRef) (int32, error) {
	if _cMMetadataCreateIdentifierForKeyAndKeySpace == nil {
		return 0, symbolCallError("CMMetadataCreateIdentifierForKeyAndKeySpace", "10.10", _cMMetadataCreateIdentifierForKeyAndKeySpaceErr)
	}
	return _cMMetadataCreateIdentifierForKeyAndKeySpace(allocator, key, keySpace, identifierOut), nil
}

// CMMetadataCreateIdentifierForKeyAndKeySpace creates a URL-like string identifier that represents a key or keyspace tuple.
//
// It panics if CMMetadataCreateIdentifierForKeyAndKeySpace is unavailable at run time;
// use [TryCMMetadataCreateIdentifierForKeyAndKeySpace] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataCreateIdentifierForKeyAndKeySpace(allocator:key:keySpace:identifierOut:)
func CMMetadataCreateIdentifierForKeyAndKeySpace(allocator corefoundation.CFAllocatorRef, key corefoundation.CFTypeRef, keySpace corefoundation.CFStringRef, identifierOut *corefoundation.CFStringRef) int32 {
	result, callErr := TryCMMetadataCreateIdentifierForKeyAndKeySpace(allocator, key, keySpace, identifierOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataCreateKeyFromIdentifier func(allocator corefoundation.CFAllocatorRef, identifier corefoundation.CFStringRef, keyOut *corefoundation.CFTypeRef) int32
var _cMMetadataCreateKeyFromIdentifierErr error

// TryCMMetadataCreateKeyFromIdentifier is like [CMMetadataCreateKeyFromIdentifier] but returns an error
// instead of panicking if CMMetadataCreateKeyFromIdentifier is unavailable at run time.
func TryCMMetadataCreateKeyFromIdentifier(allocator corefoundation.CFAllocatorRef, identifier corefoundation.CFStringRef, keyOut *corefoundation.CFTypeRef) (int32, error) {
	if _cMMetadataCreateKeyFromIdentifier == nil {
		return 0, symbolCallError("CMMetadataCreateKeyFromIdentifier", "10.10", _cMMetadataCreateKeyFromIdentifierErr)
	}
	return _cMMetadataCreateKeyFromIdentifier(allocator, identifier, keyOut), nil
}

// CMMetadataCreateKeyFromIdentifier creates a copy of the key by using an identifier.
//
// It panics if CMMetadataCreateKeyFromIdentifier is unavailable at run time;
// use [TryCMMetadataCreateKeyFromIdentifier] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataCreateKeyFromIdentifier(allocator:identifier:keyOut:)
func CMMetadataCreateKeyFromIdentifier(allocator corefoundation.CFAllocatorRef, identifier corefoundation.CFStringRef, keyOut *corefoundation.CFTypeRef) int32 {
	result, callErr := TryCMMetadataCreateKeyFromIdentifier(allocator, identifier, keyOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataCreateKeyFromIdentifierAsCFData func(allocator corefoundation.CFAllocatorRef, identifier corefoundation.CFStringRef, keyOut *corefoundation.CFDataRef) int32
var _cMMetadataCreateKeyFromIdentifierAsCFDataErr error

// TryCMMetadataCreateKeyFromIdentifierAsCFData is like [CMMetadataCreateKeyFromIdentifierAsCFData] but returns an error
// instead of panicking if CMMetadataCreateKeyFromIdentifierAsCFData is unavailable at run time.
func TryCMMetadataCreateKeyFromIdentifierAsCFData(allocator corefoundation.CFAllocatorRef, identifier corefoundation.CFStringRef, keyOut *corefoundation.CFDataRef) (int32, error) {
	if _cMMetadataCreateKeyFromIdentifierAsCFData == nil {
		return 0, symbolCallError("CMMetadataCreateKeyFromIdentifierAsCFData", "10.10", _cMMetadataCreateKeyFromIdentifierAsCFDataErr)
	}
	return _cMMetadataCreateKeyFromIdentifierAsCFData(allocator, identifier, keyOut), nil
}

// CMMetadataCreateKeyFromIdentifierAsCFData creates a copy of the key by using an identifier, and results in a core foundation data object.
//
// It panics if CMMetadataCreateKeyFromIdentifierAsCFData is unavailable at run time;
// use [TryCMMetadataCreateKeyFromIdentifierAsCFData] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataCreateKeyFromIdentifierAsCFData(allocator:identifier:keyOut:)
func CMMetadataCreateKeyFromIdentifierAsCFData(allocator corefoundation.CFAllocatorRef, identifier corefoundation.CFStringRef, keyOut *corefoundation.CFDataRef) int32 {
	result, callErr := TryCMMetadataCreateKeyFromIdentifierAsCFData(allocator, identifier, keyOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataCreateKeySpaceFromIdentifier func(allocator corefoundation.CFAllocatorRef, identifier corefoundation.CFStringRef, keySpaceOut *corefoundation.CFStringRef) int32
var _cMMetadataCreateKeySpaceFromIdentifierErr error

// TryCMMetadataCreateKeySpaceFromIdentifier is like [CMMetadataCreateKeySpaceFromIdentifier] but returns an error
// instead of panicking if CMMetadataCreateKeySpaceFromIdentifier is unavailable at run time.
func TryCMMetadataCreateKeySpaceFromIdentifier(allocator corefoundation.CFAllocatorRef, identifier corefoundation.CFStringRef, keySpaceOut *corefoundation.CFStringRef) (int32, error) {
	if _cMMetadataCreateKeySpaceFromIdentifier == nil {
		return 0, symbolCallError("CMMetadataCreateKeySpaceFromIdentifier", "10.10", _cMMetadataCreateKeySpaceFromIdentifierErr)
	}
	return _cMMetadataCreateKeySpaceFromIdentifier(allocator, identifier, keySpaceOut), nil
}

// CMMetadataCreateKeySpaceFromIdentifier creates a copy of the keyspace by using an identifier.
//
// It panics if CMMetadataCreateKeySpaceFromIdentifier is unavailable at run time;
// use [TryCMMetadataCreateKeySpaceFromIdentifier] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataCreateKeySpaceFromIdentifier(allocator:identifier:keySpaceOut:)
func CMMetadataCreateKeySpaceFromIdentifier(allocator corefoundation.CFAllocatorRef, identifier corefoundation.CFStringRef, keySpaceOut *corefoundation.CFStringRef) int32 {
	result, callErr := TryCMMetadataCreateKeySpaceFromIdentifier(allocator, identifier, keySpaceOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataDataTypeRegistryDataTypeConformsToDataType func(dataType corefoundation.CFStringRef, conformsToDataType corefoundation.CFStringRef) bool
var _cMMetadataDataTypeRegistryDataTypeConformsToDataTypeErr error

// TryCMMetadataDataTypeRegistryDataTypeConformsToDataType is like [CMMetadataDataTypeRegistryDataTypeConformsToDataType] but returns an error
// instead of panicking if CMMetadataDataTypeRegistryDataTypeConformsToDataType is unavailable at run time.
func TryCMMetadataDataTypeRegistryDataTypeConformsToDataType(dataType corefoundation.CFStringRef, conformsToDataType corefoundation.CFStringRef) (bool, error) {
	if _cMMetadataDataTypeRegistryDataTypeConformsToDataType == nil {
		return false, symbolCallError("CMMetadataDataTypeRegistryDataTypeConformsToDataType", "10.10", _cMMetadataDataTypeRegistryDataTypeConformsToDataTypeErr)
	}
	return _cMMetadataDataTypeRegistryDataTypeConformsToDataType(dataType, conformsToDataType), nil
}

// CMMetadataDataTypeRegistryDataTypeConformsToDataType returns a Boolean value that indicates whether a data type conforms to another data type.
//
// It panics if CMMetadataDataTypeRegistryDataTypeConformsToDataType is unavailable at run time;
// use [TryCMMetadataDataTypeRegistryDataTypeConformsToDataType] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataDataTypeRegistryDataTypeConformsToDataType(_:conformsTo:)
func CMMetadataDataTypeRegistryDataTypeConformsToDataType(dataType corefoundation.CFStringRef, conformsToDataType corefoundation.CFStringRef) bool {
	result, callErr := TryCMMetadataDataTypeRegistryDataTypeConformsToDataType(dataType, conformsToDataType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataDataTypeRegistryDataTypeIsBaseDataType func(dataType corefoundation.CFStringRef) bool
var _cMMetadataDataTypeRegistryDataTypeIsBaseDataTypeErr error

// TryCMMetadataDataTypeRegistryDataTypeIsBaseDataType is like [CMMetadataDataTypeRegistryDataTypeIsBaseDataType] but returns an error
// instead of panicking if CMMetadataDataTypeRegistryDataTypeIsBaseDataType is unavailable at run time.
func TryCMMetadataDataTypeRegistryDataTypeIsBaseDataType(dataType corefoundation.CFStringRef) (bool, error) {
	if _cMMetadataDataTypeRegistryDataTypeIsBaseDataType == nil {
		return false, symbolCallError("CMMetadataDataTypeRegistryDataTypeIsBaseDataType", "10.10", _cMMetadataDataTypeRegistryDataTypeIsBaseDataTypeErr)
	}
	return _cMMetadataDataTypeRegistryDataTypeIsBaseDataType(dataType), nil
}

// CMMetadataDataTypeRegistryDataTypeIsBaseDataType returns a Boolean value that indicates whether a data type identifier represents a base data type.
//
// It panics if CMMetadataDataTypeRegistryDataTypeIsBaseDataType is unavailable at run time;
// use [TryCMMetadataDataTypeRegistryDataTypeIsBaseDataType] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataDataTypeRegistryDataTypeIsBaseDataType(_:)
func CMMetadataDataTypeRegistryDataTypeIsBaseDataType(dataType corefoundation.CFStringRef) bool {
	result, callErr := TryCMMetadataDataTypeRegistryDataTypeIsBaseDataType(dataType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataDataTypeRegistryDataTypeIsRegistered func(dataType corefoundation.CFStringRef) bool
var _cMMetadataDataTypeRegistryDataTypeIsRegisteredErr error

// TryCMMetadataDataTypeRegistryDataTypeIsRegistered is like [CMMetadataDataTypeRegistryDataTypeIsRegistered] but returns an error
// instead of panicking if CMMetadataDataTypeRegistryDataTypeIsRegistered is unavailable at run time.
func TryCMMetadataDataTypeRegistryDataTypeIsRegistered(dataType corefoundation.CFStringRef) (bool, error) {
	if _cMMetadataDataTypeRegistryDataTypeIsRegistered == nil {
		return false, symbolCallError("CMMetadataDataTypeRegistryDataTypeIsRegistered", "10.10", _cMMetadataDataTypeRegistryDataTypeIsRegisteredErr)
	}
	return _cMMetadataDataTypeRegistryDataTypeIsRegistered(dataType), nil
}

// CMMetadataDataTypeRegistryDataTypeIsRegistered returns a Boolean value that indicates the registration status of a data type identifier.
//
// It panics if CMMetadataDataTypeRegistryDataTypeIsRegistered is unavailable at run time;
// use [TryCMMetadataDataTypeRegistryDataTypeIsRegistered] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataDataTypeRegistryDataTypeIsRegistered(_:)
func CMMetadataDataTypeRegistryDataTypeIsRegistered(dataType corefoundation.CFStringRef) bool {
	result, callErr := TryCMMetadataDataTypeRegistryDataTypeIsRegistered(dataType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataType func(dataType corefoundation.CFStringRef) corefoundation.CFStringRef
var _cMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataTypeErr error

// TryCMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataType is like [CMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataType] but returns an error
// instead of panicking if CMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataType is unavailable at run time.
func TryCMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataType(dataType corefoundation.CFStringRef) (corefoundation.CFStringRef, error) {
	if _cMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataType == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataType", "10.10", _cMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataTypeErr)
	}
	return _cMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataType(dataType), nil
}

// CMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataType returns the base data type identifier that a data type conforms to.
//
// It panics if CMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataType is unavailable at run time;
// use [TryCMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataType] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataType(_:)
func CMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataType(dataType corefoundation.CFStringRef) corefoundation.CFStringRef {
	result, callErr := TryCMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataType(dataType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataDataTypeRegistryGetBaseDataTypes func() corefoundation.CFArrayRef
var _cMMetadataDataTypeRegistryGetBaseDataTypesErr error

// TryCMMetadataDataTypeRegistryGetBaseDataTypes is like [CMMetadataDataTypeRegistryGetBaseDataTypes] but returns an error
// instead of panicking if CMMetadataDataTypeRegistryGetBaseDataTypes is unavailable at run time.
func TryCMMetadataDataTypeRegistryGetBaseDataTypes() (corefoundation.CFArrayRef, error) {
	if _cMMetadataDataTypeRegistryGetBaseDataTypes == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CMMetadataDataTypeRegistryGetBaseDataTypes", "10.10", _cMMetadataDataTypeRegistryGetBaseDataTypesErr)
	}
	return _cMMetadataDataTypeRegistryGetBaseDataTypes(), nil
}

// CMMetadataDataTypeRegistryGetBaseDataTypes returns an array of base data type identifiers.
//
// It panics if CMMetadataDataTypeRegistryGetBaseDataTypes is unavailable at run time;
// use [TryCMMetadataDataTypeRegistryGetBaseDataTypes] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataDataTypeRegistryGetBaseDataTypes()
func CMMetadataDataTypeRegistryGetBaseDataTypes() corefoundation.CFArrayRef {
	result, callErr := TryCMMetadataDataTypeRegistryGetBaseDataTypes()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataDataTypeRegistryGetConformingDataTypes func(dataType corefoundation.CFStringRef) corefoundation.CFArrayRef
var _cMMetadataDataTypeRegistryGetConformingDataTypesErr error

// TryCMMetadataDataTypeRegistryGetConformingDataTypes is like [CMMetadataDataTypeRegistryGetConformingDataTypes] but returns an error
// instead of panicking if CMMetadataDataTypeRegistryGetConformingDataTypes is unavailable at run time.
func TryCMMetadataDataTypeRegistryGetConformingDataTypes(dataType corefoundation.CFStringRef) (corefoundation.CFArrayRef, error) {
	if _cMMetadataDataTypeRegistryGetConformingDataTypes == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CMMetadataDataTypeRegistryGetConformingDataTypes", "10.10", _cMMetadataDataTypeRegistryGetConformingDataTypesErr)
	}
	return _cMMetadataDataTypeRegistryGetConformingDataTypes(dataType), nil
}

// CMMetadataDataTypeRegistryGetConformingDataTypes returns the conforming data types for the data type, if any.
//
// It panics if CMMetadataDataTypeRegistryGetConformingDataTypes is unavailable at run time;
// use [TryCMMetadataDataTypeRegistryGetConformingDataTypes] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataDataTypeRegistryGetConformingDataTypes(_:)
func CMMetadataDataTypeRegistryGetConformingDataTypes(dataType corefoundation.CFStringRef) corefoundation.CFArrayRef {
	result, callErr := TryCMMetadataDataTypeRegistryGetConformingDataTypes(dataType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataDataTypeRegistryGetDataTypeDescription func(dataType corefoundation.CFStringRef) corefoundation.CFStringRef
var _cMMetadataDataTypeRegistryGetDataTypeDescriptionErr error

// TryCMMetadataDataTypeRegistryGetDataTypeDescription is like [CMMetadataDataTypeRegistryGetDataTypeDescription] but returns an error
// instead of panicking if CMMetadataDataTypeRegistryGetDataTypeDescription is unavailable at run time.
func TryCMMetadataDataTypeRegistryGetDataTypeDescription(dataType corefoundation.CFStringRef) (corefoundation.CFStringRef, error) {
	if _cMMetadataDataTypeRegistryGetDataTypeDescription == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CMMetadataDataTypeRegistryGetDataTypeDescription", "10.10", _cMMetadataDataTypeRegistryGetDataTypeDescriptionErr)
	}
	return _cMMetadataDataTypeRegistryGetDataTypeDescription(dataType), nil
}

// CMMetadataDataTypeRegistryGetDataTypeDescription returns the data type description if it exists.
//
// It panics if CMMetadataDataTypeRegistryGetDataTypeDescription is unavailable at run time;
// use [TryCMMetadataDataTypeRegistryGetDataTypeDescription] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataDataTypeRegistryGetDataTypeDescription(_:)
func CMMetadataDataTypeRegistryGetDataTypeDescription(dataType corefoundation.CFStringRef) corefoundation.CFStringRef {
	result, callErr := TryCMMetadataDataTypeRegistryGetDataTypeDescription(dataType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataDataTypeRegistryRegisterDataType func(dataType corefoundation.CFStringRef, description corefoundation.CFStringRef, conformingDataTypes corefoundation.CFArrayRef) int32
var _cMMetadataDataTypeRegistryRegisterDataTypeErr error

// TryCMMetadataDataTypeRegistryRegisterDataType is like [CMMetadataDataTypeRegistryRegisterDataType] but returns an error
// instead of panicking if CMMetadataDataTypeRegistryRegisterDataType is unavailable at run time.
func TryCMMetadataDataTypeRegistryRegisterDataType(dataType corefoundation.CFStringRef, description corefoundation.CFStringRef, conformingDataTypes corefoundation.CFArrayRef) (int32, error) {
	if _cMMetadataDataTypeRegistryRegisterDataType == nil {
		return 0, symbolCallError("CMMetadataDataTypeRegistryRegisterDataType", "10.10", _cMMetadataDataTypeRegistryRegisterDataTypeErr)
	}
	return _cMMetadataDataTypeRegistryRegisterDataType(dataType, description, conformingDataTypes), nil
}

// CMMetadataDataTypeRegistryRegisterDataType register a data type with the data type registry.
//
// It panics if CMMetadataDataTypeRegistryRegisterDataType is unavailable at run time;
// use [TryCMMetadataDataTypeRegistryRegisterDataType] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataDataTypeRegistryRegisterDataType(_:description:conformingDataTypes:)
func CMMetadataDataTypeRegistryRegisterDataType(dataType corefoundation.CFStringRef, description corefoundation.CFStringRef, conformingDataTypes corefoundation.CFArrayRef) int32 {
	result, callErr := TryCMMetadataDataTypeRegistryRegisterDataType(dataType, description, conformingDataTypes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBuffer func(allocator corefoundation.CFAllocatorRef, metadataFormatDescription CMMetadataFormatDescriptionRef, flavor CMMetadataDescriptionFlavor, blockBufferOut *uintptr) int32
var _cMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBufferErr error

// TryCMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBuffer is like [CMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBuffer] but returns an error
// instead of panicking if CMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBuffer is unavailable at run time.
func TryCMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, metadataFormatDescription CMMetadataFormatDescriptionRef, flavor CMMetadataDescriptionFlavor, blockBufferOut *uintptr) (int32, error) {
	if _cMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBuffer == nil {
		return 0, symbolCallError("CMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBuffer", "10.10", _cMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBufferErr)
	}
	return _cMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBuffer(allocator, metadataFormatDescription, flavor, blockBufferOut), nil
}

// CMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBuffer copies the contents of a metadata format description to a buffer in big-endian byte order.
//
// It panics if CMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBuffer is unavailable at run time;
// use [TryCMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBuffer(allocator:metadataFormatDescription:flavor:blockBufferOut:)
func CMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, metadataFormatDescription CMMetadataFormatDescriptionRef, flavor CMMetadataDescriptionFlavor, blockBufferOut *uintptr) int32 {
	result, callErr := TryCMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBuffer(allocator, metadataFormatDescription, flavor, blockBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptions func(allocator corefoundation.CFAllocatorRef, sourceDescription CMMetadataFormatDescriptionRef, otherSourceDescription CMMetadataFormatDescriptionRef, formatDescriptionOut *CMMetadataFormatDescriptionRef) int32
var _cMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptionsErr error

// TryCMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptions is like [CMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptions] but returns an error
// instead of panicking if CMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptions is unavailable at run time.
func TryCMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptions(allocator corefoundation.CFAllocatorRef, sourceDescription CMMetadataFormatDescriptionRef, otherSourceDescription CMMetadataFormatDescriptionRef, formatDescriptionOut *CMMetadataFormatDescriptionRef) (int32, error) {
	if _cMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptions == nil {
		return 0, symbolCallError("CMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptions", "10.10", _cMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptionsErr)
	}
	return _cMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptions(allocator, sourceDescription, otherSourceDescription, formatDescriptionOut), nil
}

// CMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptions creates a metadata format description object by merging with another description.
//
// It panics if CMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptions is unavailable at run time;
// use [TryCMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptions] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptions(allocator:sourceDescription:otherSourceDescription:formatDescriptionOut:)
func CMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptions(allocator corefoundation.CFAllocatorRef, sourceDescription CMMetadataFormatDescriptionRef, otherSourceDescription CMMetadataFormatDescriptionRef, formatDescriptionOut *CMMetadataFormatDescriptionRef) int32 {
	result, callErr := TryCMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptions(allocator, sourceDescription, otherSourceDescription, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBuffer func(allocator corefoundation.CFAllocatorRef, metadataDescriptionBlockBuffer CMBlockBufferRef, flavor CMMetadataDescriptionFlavor, formatDescriptionOut *CMMetadataFormatDescriptionRef) int32
var _cMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBufferErr error

// TryCMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBuffer is like [CMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBuffer] but returns an error
// instead of panicking if CMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBuffer is unavailable at run time.
func TryCMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, metadataDescriptionBlockBuffer CMBlockBufferRef, flavor CMMetadataDescriptionFlavor, formatDescriptionOut *CMMetadataFormatDescriptionRef) (int32, error) {
	if _cMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBuffer == nil {
		return 0, symbolCallError("CMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBuffer", "10.10", _cMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBufferErr)
	}
	return _cMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBuffer(allocator, metadataDescriptionBlockBuffer, flavor, formatDescriptionOut), nil
}

// CMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBuffer creates a metadata format description from a big-endian metadata description structure inside a buffer.
//
// It panics if CMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBuffer is unavailable at run time;
// use [TryCMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBuffer(allocator:bigEndianMetadataDescriptionBlockBuffer:flavor:formatDescriptionOut:)
func CMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, metadataDescriptionBlockBuffer CMBlockBufferRef, flavor CMMetadataDescriptionFlavor, formatDescriptionOut *CMMetadataFormatDescriptionRef) int32 {
	result, callErr := TryCMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBuffer(allocator, metadataDescriptionBlockBuffer, flavor, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionData func(allocator corefoundation.CFAllocatorRef, metadataDescriptionData *byte, size uintptr, flavor CMMetadataDescriptionFlavor, formatDescriptionOut *CMMetadataFormatDescriptionRef) int32
var _cMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionDataErr error

// TryCMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionData is like [CMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionData] but returns an error
// instead of panicking if CMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionData is unavailable at run time.
func TryCMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionData(allocator corefoundation.CFAllocatorRef, metadataDescriptionData []byte, size uintptr, flavor CMMetadataDescriptionFlavor, formatDescriptionOut *CMMetadataFormatDescriptionRef) (int32, error) {
	if _cMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionData == nil {
		return 0, symbolCallError("CMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionData", "10.10", _cMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionDataErr)
	}
	return _cMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionData(allocator, unsafe.SliceData(metadataDescriptionData), size, flavor, formatDescriptionOut), nil
}

// CMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionData creates a metadata format description from a big-endian metadata description structure.
//
// It panics if CMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionData is unavailable at run time;
// use [TryCMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionData] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionData(allocator:bigEndianMetadataDescriptionData:size:flavor:formatDescriptionOut:)
func CMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionData(allocator corefoundation.CFAllocatorRef, metadataDescriptionData []byte, size uintptr, flavor CMMetadataDescriptionFlavor, formatDescriptionOut *CMMetadataFormatDescriptionRef) int32 {
	result, callErr := TryCMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionData(allocator, metadataDescriptionData, size, flavor, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataFormatDescriptionCreateWithKeys func(allocator corefoundation.CFAllocatorRef, metadataType CMMetadataFormatType, keys corefoundation.CFArrayRef, formatDescriptionOut *CMMetadataFormatDescriptionRef) int32
var _cMMetadataFormatDescriptionCreateWithKeysErr error

// TryCMMetadataFormatDescriptionCreateWithKeys is like [CMMetadataFormatDescriptionCreateWithKeys] but returns an error
// instead of panicking if CMMetadataFormatDescriptionCreateWithKeys is unavailable at run time.
func TryCMMetadataFormatDescriptionCreateWithKeys(allocator corefoundation.CFAllocatorRef, metadataType CMMetadataFormatType, keys corefoundation.CFArrayRef, formatDescriptionOut *CMMetadataFormatDescriptionRef) (int32, error) {
	if _cMMetadataFormatDescriptionCreateWithKeys == nil {
		return 0, symbolCallError("CMMetadataFormatDescriptionCreateWithKeys", "10.7", _cMMetadataFormatDescriptionCreateWithKeysErr)
	}
	return _cMMetadataFormatDescriptionCreateWithKeys(allocator, metadataType, keys, formatDescriptionOut), nil
}

// CMMetadataFormatDescriptionCreateWithKeys creates a metadata format description with the metadata keys you specify.
//
// It panics if CMMetadataFormatDescriptionCreateWithKeys is unavailable at run time;
// use [TryCMMetadataFormatDescriptionCreateWithKeys] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataFormatDescriptionCreateWithKeys(allocator:metadataType:keys:formatDescriptionOut:)
func CMMetadataFormatDescriptionCreateWithKeys(allocator corefoundation.CFAllocatorRef, metadataType CMMetadataFormatType, keys corefoundation.CFArrayRef, formatDescriptionOut *CMMetadataFormatDescriptionRef) int32 {
	result, callErr := TryCMMetadataFormatDescriptionCreateWithKeys(allocator, metadataType, keys, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecifications func(allocator corefoundation.CFAllocatorRef, sourceDescription CMMetadataFormatDescriptionRef, metadataSpecifications corefoundation.CFArrayRef, formatDescriptionOut *CMMetadataFormatDescriptionRef) int32
var _cMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecificationsErr error

// TryCMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecifications is like [CMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecifications] but returns an error
// instead of panicking if CMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecifications is unavailable at run time.
func TryCMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecifications(allocator corefoundation.CFAllocatorRef, sourceDescription CMMetadataFormatDescriptionRef, metadataSpecifications corefoundation.CFArrayRef, formatDescriptionOut *CMMetadataFormatDescriptionRef) (int32, error) {
	if _cMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecifications == nil {
		return 0, symbolCallError("CMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecifications", "10.10", _cMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecificationsErr)
	}
	return _cMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecifications(allocator, sourceDescription, metadataSpecifications, formatDescriptionOut), nil
}

// CMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecifications creates a metadata format description by extending an existing description with the values you specify.
//
// It panics if CMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecifications is unavailable at run time;
// use [TryCMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecifications] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecifications(allocator:sourceDescription:metadataSpecifications:formatDescriptionOut:)
func CMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecifications(allocator corefoundation.CFAllocatorRef, sourceDescription CMMetadataFormatDescriptionRef, metadataSpecifications corefoundation.CFArrayRef, formatDescriptionOut *CMMetadataFormatDescriptionRef) int32 {
	result, callErr := TryCMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecifications(allocator, sourceDescription, metadataSpecifications, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataFormatDescriptionCreateWithMetadataSpecifications func(allocator corefoundation.CFAllocatorRef, metadataType CMMetadataFormatType, metadataSpecifications corefoundation.CFArrayRef, formatDescriptionOut *CMMetadataFormatDescriptionRef) int32
var _cMMetadataFormatDescriptionCreateWithMetadataSpecificationsErr error

// TryCMMetadataFormatDescriptionCreateWithMetadataSpecifications is like [CMMetadataFormatDescriptionCreateWithMetadataSpecifications] but returns an error
// instead of panicking if CMMetadataFormatDescriptionCreateWithMetadataSpecifications is unavailable at run time.
func TryCMMetadataFormatDescriptionCreateWithMetadataSpecifications(allocator corefoundation.CFAllocatorRef, metadataType CMMetadataFormatType, metadataSpecifications corefoundation.CFArrayRef, formatDescriptionOut *CMMetadataFormatDescriptionRef) (int32, error) {
	if _cMMetadataFormatDescriptionCreateWithMetadataSpecifications == nil {
		return 0, symbolCallError("CMMetadataFormatDescriptionCreateWithMetadataSpecifications", "10.10", _cMMetadataFormatDescriptionCreateWithMetadataSpecificationsErr)
	}
	return _cMMetadataFormatDescriptionCreateWithMetadataSpecifications(allocator, metadataType, metadataSpecifications, formatDescriptionOut), nil
}

// CMMetadataFormatDescriptionCreateWithMetadataSpecifications creates a metadata format description with the specifications you specify.
//
// It panics if CMMetadataFormatDescriptionCreateWithMetadataSpecifications is unavailable at run time;
// use [TryCMMetadataFormatDescriptionCreateWithMetadataSpecifications] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataFormatDescriptionCreateWithMetadataSpecifications(allocator:metadataType:metadataSpecifications:formatDescriptionOut:)
func CMMetadataFormatDescriptionCreateWithMetadataSpecifications(allocator corefoundation.CFAllocatorRef, metadataType CMMetadataFormatType, metadataSpecifications corefoundation.CFArrayRef, formatDescriptionOut *CMMetadataFormatDescriptionRef) int32 {
	result, callErr := TryCMMetadataFormatDescriptionCreateWithMetadataSpecifications(allocator, metadataType, metadataSpecifications, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataFormatDescriptionGetIdentifiers func(desc CMMetadataFormatDescriptionRef) corefoundation.CFArrayRef
var _cMMetadataFormatDescriptionGetIdentifiersErr error

// TryCMMetadataFormatDescriptionGetIdentifiers is like [CMMetadataFormatDescriptionGetIdentifiers] but returns an error
// instead of panicking if CMMetadataFormatDescriptionGetIdentifiers is unavailable at run time.
func TryCMMetadataFormatDescriptionGetIdentifiers(desc CMMetadataFormatDescriptionRef) (corefoundation.CFArrayRef, error) {
	if _cMMetadataFormatDescriptionGetIdentifiers == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CMMetadataFormatDescriptionGetIdentifiers", "10.10", _cMMetadataFormatDescriptionGetIdentifiersErr)
	}
	return _cMMetadataFormatDescriptionGetIdentifiers(desc), nil
}

// CMMetadataFormatDescriptionGetIdentifiers returns an array of metadata identifiers from a metadata format description.
//
// It panics if CMMetadataFormatDescriptionGetIdentifiers is unavailable at run time;
// use [TryCMMetadataFormatDescriptionGetIdentifiers] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataFormatDescriptionGetIdentifiers(_:)
func CMMetadataFormatDescriptionGetIdentifiers(desc CMMetadataFormatDescriptionRef) corefoundation.CFArrayRef {
	result, callErr := TryCMMetadataFormatDescriptionGetIdentifiers(desc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMetadataFormatDescriptionGetKeyWithLocalID func(desc CMMetadataFormatDescriptionRef, localKeyID uint32) corefoundation.CFDictionaryRef
var _cMMetadataFormatDescriptionGetKeyWithLocalIDErr error

// TryCMMetadataFormatDescriptionGetKeyWithLocalID is like [CMMetadataFormatDescriptionGetKeyWithLocalID] but returns an error
// instead of panicking if CMMetadataFormatDescriptionGetKeyWithLocalID is unavailable at run time.
func TryCMMetadataFormatDescriptionGetKeyWithLocalID(desc CMMetadataFormatDescriptionRef, localKeyID uint32) (corefoundation.CFDictionaryRef, error) {
	if _cMMetadataFormatDescriptionGetKeyWithLocalID == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CMMetadataFormatDescriptionGetKeyWithLocalID", "10.7", _cMMetadataFormatDescriptionGetKeyWithLocalIDErr)
	}
	return _cMMetadataFormatDescriptionGetKeyWithLocalID(desc, localKeyID), nil
}

// CMMetadataFormatDescriptionGetKeyWithLocalID returns the key for the local identifier.
//
// It panics if CMMetadataFormatDescriptionGetKeyWithLocalID is unavailable at run time;
// use [TryCMMetadataFormatDescriptionGetKeyWithLocalID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMetadataFormatDescriptionGetKeyWithLocalID(_:localKeyID:)
func CMMetadataFormatDescriptionGetKeyWithLocalID(desc CMMetadataFormatDescriptionRef, localKeyID uint32) corefoundation.CFDictionaryRef {
	result, callErr := TryCMMetadataFormatDescriptionGetKeyWithLocalID(desc, localKeyID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMMuxedFormatDescriptionCreate func(allocator corefoundation.CFAllocatorRef, muxType CMMuxedStreamType, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMMuxedFormatDescriptionRef) int32
var _cMMuxedFormatDescriptionCreateErr error

// TryCMMuxedFormatDescriptionCreate is like [CMMuxedFormatDescriptionCreate] but returns an error
// instead of panicking if CMMuxedFormatDescriptionCreate is unavailable at run time.
func TryCMMuxedFormatDescriptionCreate(allocator corefoundation.CFAllocatorRef, muxType CMMuxedStreamType, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMMuxedFormatDescriptionRef) (int32, error) {
	if _cMMuxedFormatDescriptionCreate == nil {
		return 0, symbolCallError("CMMuxedFormatDescriptionCreate", "10.7", _cMMuxedFormatDescriptionCreateErr)
	}
	return _cMMuxedFormatDescriptionCreate(allocator, muxType, extensions, formatDescriptionOut), nil
}

// CMMuxedFormatDescriptionCreate creates a format description for a muxed media stream.
//
// It panics if CMMuxedFormatDescriptionCreate is unavailable at run time;
// use [TryCMMuxedFormatDescriptionCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMMuxedFormatDescriptionCreate(allocator:muxType:extensions:formatDescriptionOut:)
func CMMuxedFormatDescriptionCreate(allocator corefoundation.CFAllocatorRef, muxType CMMuxedStreamType, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMMuxedFormatDescriptionRef) int32 {
	result, callErr := TryCMMuxedFormatDescriptionCreate(allocator, muxType, extensions, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMPropagateAttachments func(source CMAttachmentBearerRef, destination CMAttachmentBearerRef)
var _cMPropagateAttachmentsErr error

// TryCMPropagateAttachments is like [CMPropagateAttachments] but returns an error
// instead of panicking if CMPropagateAttachments is unavailable at run time.
func TryCMPropagateAttachments(source CMAttachmentBearerRef, destination CMAttachmentBearerRef) error {
	if _cMPropagateAttachments == nil {
		return symbolCallError("CMPropagateAttachments", "10.7", _cMPropagateAttachmentsErr)
	}
	_cMPropagateAttachments(source, destination)
	return nil
}

// CMPropagateAttachments copies all propagable attachments from one attachment bearer object to another.
//
// It panics if CMPropagateAttachments is unavailable at run time;
// use [TryCMPropagateAttachments] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMPropagateAttachments(_:destination:)
func CMPropagateAttachments(source CMAttachmentBearerRef, destination CMAttachmentBearerRef) {
	if callErr := TryCMPropagateAttachments(source, destination); callErr != nil {
		panic(callErr)
	}
}

var _cMRemoveAllAttachments func(target CMAttachmentBearerRef)
var _cMRemoveAllAttachmentsErr error

// TryCMRemoveAllAttachments is like [CMRemoveAllAttachments] but returns an error
// instead of panicking if CMRemoveAllAttachments is unavailable at run time.
func TryCMRemoveAllAttachments(target CMAttachmentBearerRef) error {
	if _cMRemoveAllAttachments == nil {
		return symbolCallError("CMRemoveAllAttachments", "10.7", _cMRemoveAllAttachmentsErr)
	}
	_cMRemoveAllAttachments(target)
	return nil
}

// CMRemoveAllAttachments removes all attachments from an attachment bearer object.
//
// It panics if CMRemoveAllAttachments is unavailable at run time;
// use [TryCMRemoveAllAttachments] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMRemoveAllAttachments(_:)
func CMRemoveAllAttachments(target CMAttachmentBearerRef) {
	if callErr := TryCMRemoveAllAttachments(target); callErr != nil {
		panic(callErr)
	}
}

var _cMRemoveAttachment func(target CMAttachmentBearerRef, key corefoundation.CFStringRef)
var _cMRemoveAttachmentErr error

// TryCMRemoveAttachment is like [CMRemoveAttachment] but returns an error
// instead of panicking if CMRemoveAttachment is unavailable at run time.
func TryCMRemoveAttachment(target CMAttachmentBearerRef, key corefoundation.CFStringRef) error {
	if _cMRemoveAttachment == nil {
		return symbolCallError("CMRemoveAttachment", "10.7", _cMRemoveAttachmentErr)
	}
	_cMRemoveAttachment(target, key)
	return nil
}

// CMRemoveAttachment removes a specific attachment from an attachment bearer object.
//
// It panics if CMRemoveAttachment is unavailable at run time;
// use [TryCMRemoveAttachment] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMRemoveAttachment(_:key:)
func CMRemoveAttachment(target CMAttachmentBearerRef, key corefoundation.CFStringRef) {
	if callErr := TryCMRemoveAttachment(target, key); callErr != nil {
		panic(callErr)
	}
}

var _cMSampleBufferCallBlockForEachSample func(sbuf CMSampleBufferRef, handler func(uintptr, int) int32) int32
var _cMSampleBufferCallBlockForEachSampleErr error

// TryCMSampleBufferCallBlockForEachSample is like [CMSampleBufferCallBlockForEachSample] but returns an error
// instead of panicking if CMSampleBufferCallBlockForEachSample is unavailable at run time.
func TryCMSampleBufferCallBlockForEachSample(sbuf CMSampleBufferRef, handler func(uintptr, int) int32) (int32, error) {
	if _cMSampleBufferCallBlockForEachSample == nil {
		return 0, symbolCallError("CMSampleBufferCallBlockForEachSample", "10.10", _cMSampleBufferCallBlockForEachSampleErr)
	}
	return _cMSampleBufferCallBlockForEachSample(sbuf, handler), nil
}

// CMSampleBufferCallBlockForEachSample calls a block for every individual sample in a sample buffer.
//
// It panics if CMSampleBufferCallBlockForEachSample is unavailable at run time;
// use [TryCMSampleBufferCallBlockForEachSample] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferCallBlockForEachSample(_:_:)
func CMSampleBufferCallBlockForEachSample(sbuf CMSampleBufferRef, handler func(uintptr, int) int32) int32 {
	result, callErr := TryCMSampleBufferCallBlockForEachSample(sbuf, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferCallForEachSample func(sbuf CMSampleBufferRef, callback func(CMSampleBufferRef, int, unsafe.Pointer) int32, refcon uintptr) int32
var _cMSampleBufferCallForEachSampleErr error

// TryCMSampleBufferCallForEachSample is like [CMSampleBufferCallForEachSample] but returns an error
// instead of panicking if CMSampleBufferCallForEachSample is unavailable at run time.
func TryCMSampleBufferCallForEachSample(sbuf CMSampleBufferRef, callback func(CMSampleBufferRef, int, unsafe.Pointer) int32, refcon uintptr) (int32, error) {
	if _cMSampleBufferCallForEachSample == nil {
		return 0, symbolCallError("CMSampleBufferCallForEachSample", "10.7", _cMSampleBufferCallForEachSampleErr)
	}
	return _cMSampleBufferCallForEachSample(sbuf, callback, refcon), nil
}

// CMSampleBufferCallForEachSample calls a function for every individual sample in a sample buffer.
//
// It panics if CMSampleBufferCallForEachSample is unavailable at run time;
// use [TryCMSampleBufferCallForEachSample] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferCallForEachSample(_:callback:refcon:)
func CMSampleBufferCallForEachSample(sbuf CMSampleBufferRef, callback func(CMSampleBufferRef, int, unsafe.Pointer) int32, refcon uintptr) int32 {
	result, callErr := TryCMSampleBufferCallForEachSample(sbuf, callback, refcon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferCopyPCMDataIntoAudioBufferList func(sbuf CMSampleBufferRef, frameOffset int32, numFrames int32, bufferList *coreaudiotypes.AudioBufferList) int32
var _cMSampleBufferCopyPCMDataIntoAudioBufferListErr error

// TryCMSampleBufferCopyPCMDataIntoAudioBufferList is like [CMSampleBufferCopyPCMDataIntoAudioBufferList] but returns an error
// instead of panicking if CMSampleBufferCopyPCMDataIntoAudioBufferList is unavailable at run time.
func TryCMSampleBufferCopyPCMDataIntoAudioBufferList(sbuf CMSampleBufferRef, frameOffset int32, numFrames int32, bufferList *coreaudiotypes.AudioBufferList) (int32, error) {
	if _cMSampleBufferCopyPCMDataIntoAudioBufferList == nil {
		return 0, symbolCallError("CMSampleBufferCopyPCMDataIntoAudioBufferList", "10.9", _cMSampleBufferCopyPCMDataIntoAudioBufferListErr)
	}
	return _cMSampleBufferCopyPCMDataIntoAudioBufferList(sbuf, frameOffset, numFrames, bufferList), nil
}

// CMSampleBufferCopyPCMDataIntoAudioBufferList copies PCM audio data from a sample buffer into an audio buffer list.
//
// It panics if CMSampleBufferCopyPCMDataIntoAudioBufferList is unavailable at run time;
// use [TryCMSampleBufferCopyPCMDataIntoAudioBufferList] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferCopyPCMDataIntoAudioBufferList(_:at:frameCount:into:)
func CMSampleBufferCopyPCMDataIntoAudioBufferList(sbuf CMSampleBufferRef, frameOffset int32, numFrames int32, bufferList *coreaudiotypes.AudioBufferList) int32 {
	result, callErr := TryCMSampleBufferCopyPCMDataIntoAudioBufferList(sbuf, frameOffset, numFrames, bufferList)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferCopySampleBufferForRange func(allocator corefoundation.CFAllocatorRef, sbuf CMSampleBufferRef, sampleRange corefoundation.CFRange, sampleBufferOut *CMSampleBufferRef) int32
var _cMSampleBufferCopySampleBufferForRangeErr error

// TryCMSampleBufferCopySampleBufferForRange is like [CMSampleBufferCopySampleBufferForRange] but returns an error
// instead of panicking if CMSampleBufferCopySampleBufferForRange is unavailable at run time.
func TryCMSampleBufferCopySampleBufferForRange(allocator corefoundation.CFAllocatorRef, sbuf CMSampleBufferRef, sampleRange corefoundation.CFRange, sampleBufferOut *CMSampleBufferRef) (int32, error) {
	if _cMSampleBufferCopySampleBufferForRange == nil {
		return 0, symbolCallError("CMSampleBufferCopySampleBufferForRange", "10.7", _cMSampleBufferCopySampleBufferForRangeErr)
	}
	return _cMSampleBufferCopySampleBufferForRange(allocator, sbuf, sampleRange, sampleBufferOut), nil
}

// CMSampleBufferCopySampleBufferForRange creates a sample buffer that contains a range of samples from an existing sample buffer.
//
// It panics if CMSampleBufferCopySampleBufferForRange is unavailable at run time;
// use [TryCMSampleBufferCopySampleBufferForRange] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferCopySampleBufferForRange(allocator:sampleBuffer:sampleRange:sampleBufferOut:)
func CMSampleBufferCopySampleBufferForRange(allocator corefoundation.CFAllocatorRef, sbuf CMSampleBufferRef, sampleRange corefoundation.CFRange, sampleBufferOut *CMSampleBufferRef) int32 {
	result, callErr := TryCMSampleBufferCopySampleBufferForRange(allocator, sbuf, sampleRange, sampleBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferCreate func(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, dataReady bool, makeDataReadyCallback CMSampleBufferMakeDataReadyCallback, makeDataReadyRefcon unsafe.Pointer, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, numSampleTimingEntries CMItemCount, sampleTimingArray *CMSampleTimingInfo, numSampleSizeEntries CMItemCount, sampleSizeArray *uintptr, sampleBufferOut *CMSampleBufferRef) int32
var _cMSampleBufferCreateErr error

// TryCMSampleBufferCreate is like [CMSampleBufferCreate] but returns an error
// instead of panicking if CMSampleBufferCreate is unavailable at run time.
func TryCMSampleBufferCreate(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, dataReady bool, makeDataReadyCallback CMSampleBufferMakeDataReadyCallback, makeDataReadyRefcon unsafe.Pointer, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, numSampleTimingEntries CMItemCount, sampleTimingArray *CMSampleTimingInfo, numSampleSizeEntries CMItemCount, sampleSizeArray *uintptr, sampleBufferOut *CMSampleBufferRef) (int32, error) {
	if _cMSampleBufferCreate == nil {
		return 0, symbolCallError("CMSampleBufferCreate", "10.7", _cMSampleBufferCreateErr)
	}
	return _cMSampleBufferCreate(allocator, dataBuffer, dataReady, makeDataReadyCallback, makeDataReadyRefcon, formatDescription, numSamples, numSampleTimingEntries, sampleTimingArray, numSampleSizeEntries, sampleSizeArray, sampleBufferOut), nil
}

// CMSampleBufferCreate creates a sample buffer with a callback to make the data ready for use.
//
// It panics if CMSampleBufferCreate is unavailable at run time;
// use [TryCMSampleBufferCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferCreate(allocator:dataBuffer:dataReady:makeDataReadyCallback:refcon:formatDescription:sampleCount:sampleTimingEntryCount:sampleTimingArray:sampleSizeEntryCount:sampleSizeArray:sampleBufferOut:)
func CMSampleBufferCreate(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, dataReady bool, makeDataReadyCallback CMSampleBufferMakeDataReadyCallback, makeDataReadyRefcon unsafe.Pointer, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, numSampleTimingEntries CMItemCount, sampleTimingArray *CMSampleTimingInfo, numSampleSizeEntries CMItemCount, sampleSizeArray *uintptr, sampleBufferOut *CMSampleBufferRef) int32 {
	result, callErr := TryCMSampleBufferCreate(allocator, dataBuffer, dataReady, makeDataReadyCallback, makeDataReadyRefcon, formatDescription, numSamples, numSampleTimingEntries, sampleTimingArray, numSampleSizeEntries, sampleSizeArray, sampleBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferCreateCopy func(allocator corefoundation.CFAllocatorRef, sbuf CMSampleBufferRef, sampleBufferOut *CMSampleBufferRef) int32
var _cMSampleBufferCreateCopyErr error

// TryCMSampleBufferCreateCopy is like [CMSampleBufferCreateCopy] but returns an error
// instead of panicking if CMSampleBufferCreateCopy is unavailable at run time.
func TryCMSampleBufferCreateCopy(allocator corefoundation.CFAllocatorRef, sbuf CMSampleBufferRef, sampleBufferOut *CMSampleBufferRef) (int32, error) {
	if _cMSampleBufferCreateCopy == nil {
		return 0, symbolCallError("CMSampleBufferCreateCopy", "10.7", _cMSampleBufferCreateCopyErr)
	}
	return _cMSampleBufferCreateCopy(allocator, sbuf, sampleBufferOut), nil
}

// CMSampleBufferCreateCopy creates a copy of a sample buffer.
//
// It panics if CMSampleBufferCreateCopy is unavailable at run time;
// use [TryCMSampleBufferCreateCopy] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferCreateCopy(allocator:sampleBuffer:sampleBufferOut:)
func CMSampleBufferCreateCopy(allocator corefoundation.CFAllocatorRef, sbuf CMSampleBufferRef, sampleBufferOut *CMSampleBufferRef) int32 {
	result, callErr := TryCMSampleBufferCreateCopy(allocator, sbuf, sampleBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferCreateCopyWithNewTiming func(allocator corefoundation.CFAllocatorRef, originalSBuf CMSampleBufferRef, numSampleTimingEntries CMItemCount, sampleTimingArray *CMSampleTimingInfo, sampleBufferOut *CMSampleBufferRef) int32
var _cMSampleBufferCreateCopyWithNewTimingErr error

// TryCMSampleBufferCreateCopyWithNewTiming is like [CMSampleBufferCreateCopyWithNewTiming] but returns an error
// instead of panicking if CMSampleBufferCreateCopyWithNewTiming is unavailable at run time.
func TryCMSampleBufferCreateCopyWithNewTiming(allocator corefoundation.CFAllocatorRef, originalSBuf CMSampleBufferRef, numSampleTimingEntries CMItemCount, sampleTimingArray *CMSampleTimingInfo, sampleBufferOut *CMSampleBufferRef) (int32, error) {
	if _cMSampleBufferCreateCopyWithNewTiming == nil {
		return 0, symbolCallError("CMSampleBufferCreateCopyWithNewTiming", "10.7", _cMSampleBufferCreateCopyWithNewTimingErr)
	}
	return _cMSampleBufferCreateCopyWithNewTiming(allocator, originalSBuf, numSampleTimingEntries, sampleTimingArray, sampleBufferOut), nil
}

// CMSampleBufferCreateCopyWithNewTiming creates a copy of a sample buffer with new timing information.
//
// It panics if CMSampleBufferCreateCopyWithNewTiming is unavailable at run time;
// use [TryCMSampleBufferCreateCopyWithNewTiming] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferCreateCopyWithNewTiming(allocator:sampleBuffer:sampleTimingEntryCount:sampleTimingArray:sampleBufferOut:)
func CMSampleBufferCreateCopyWithNewTiming(allocator corefoundation.CFAllocatorRef, originalSBuf CMSampleBufferRef, numSampleTimingEntries CMItemCount, sampleTimingArray *CMSampleTimingInfo, sampleBufferOut *CMSampleBufferRef) int32 {
	result, callErr := TryCMSampleBufferCreateCopyWithNewTiming(allocator, originalSBuf, numSampleTimingEntries, sampleTimingArray, sampleBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferCreateForImageBuffer func(allocator corefoundation.CFAllocatorRef, imageBuffer corevideo.CVImageBufferRef, dataReady bool, makeDataReadyCallback CMSampleBufferMakeDataReadyCallback, makeDataReadyRefcon unsafe.Pointer, formatDescription CMVideoFormatDescriptionRef, sampleTiming *CMSampleTimingInfo, sampleBufferOut *CMSampleBufferRef) int32
var _cMSampleBufferCreateForImageBufferErr error

// TryCMSampleBufferCreateForImageBuffer is like [CMSampleBufferCreateForImageBuffer] but returns an error
// instead of panicking if CMSampleBufferCreateForImageBuffer is unavailable at run time.
func TryCMSampleBufferCreateForImageBuffer(allocator corefoundation.CFAllocatorRef, imageBuffer corevideo.CVImageBufferRef, dataReady bool, makeDataReadyCallback CMSampleBufferMakeDataReadyCallback, makeDataReadyRefcon unsafe.Pointer, formatDescription CMVideoFormatDescriptionRef, sampleTiming *CMSampleTimingInfo, sampleBufferOut *CMSampleBufferRef) (int32, error) {
	if _cMSampleBufferCreateForImageBuffer == nil {
		return 0, symbolCallError("CMSampleBufferCreateForImageBuffer", "10.7", _cMSampleBufferCreateForImageBufferErr)
	}
	return _cMSampleBufferCreateForImageBuffer(allocator, imageBuffer, dataReady, makeDataReadyCallback, makeDataReadyRefcon, formatDescription, sampleTiming, sampleBufferOut), nil
}

// CMSampleBufferCreateForImageBuffer creates a sample buffer with an image buffer and a callback to make the data ready for use.
//
// It panics if CMSampleBufferCreateForImageBuffer is unavailable at run time;
// use [TryCMSampleBufferCreateForImageBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferCreateForImageBuffer(allocator:imageBuffer:dataReady:makeDataReadyCallback:refcon:formatDescription:sampleTiming:sampleBufferOut:)
func CMSampleBufferCreateForImageBuffer(allocator corefoundation.CFAllocatorRef, imageBuffer corevideo.CVImageBufferRef, dataReady bool, makeDataReadyCallback CMSampleBufferMakeDataReadyCallback, makeDataReadyRefcon unsafe.Pointer, formatDescription CMVideoFormatDescriptionRef, sampleTiming *CMSampleTimingInfo, sampleBufferOut *CMSampleBufferRef) int32 {
	result, callErr := TryCMSampleBufferCreateForImageBuffer(allocator, imageBuffer, dataReady, makeDataReadyCallback, makeDataReadyRefcon, formatDescription, sampleTiming, sampleBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferCreateForImageBufferWithMakeDataReadyHandler func(allocator corefoundation.CFAllocatorRef, imageBuffer corevideo.CVImageBufferRef, dataReady bool, formatDescription CMVideoFormatDescriptionRef, sampleTiming *CMSampleTimingInfo, sampleBufferOut *CMSampleBufferRef, makeDataReadyHandler unsafe.Pointer) int32
var _cMSampleBufferCreateForImageBufferWithMakeDataReadyHandlerErr error

// TryCMSampleBufferCreateForImageBufferWithMakeDataReadyHandler is like [CMSampleBufferCreateForImageBufferWithMakeDataReadyHandler] but returns an error
// instead of panicking if CMSampleBufferCreateForImageBufferWithMakeDataReadyHandler is unavailable at run time.
func TryCMSampleBufferCreateForImageBufferWithMakeDataReadyHandler(allocator corefoundation.CFAllocatorRef, imageBuffer corevideo.CVImageBufferRef, dataReady bool, formatDescription CMVideoFormatDescriptionRef, sampleTiming *CMSampleTimingInfo, sampleBufferOut *CMSampleBufferRef, makeDataReadyHandler CMSampleBufferMakeDataReadyHandler) (int32, error) {
	if _cMSampleBufferCreateForImageBufferWithMakeDataReadyHandler == nil {
		return 0, symbolCallError("CMSampleBufferCreateForImageBufferWithMakeDataReadyHandler", "10.14.4", _cMSampleBufferCreateForImageBufferWithMakeDataReadyHandlerErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 unsafe.Pointer) int32 { return makeDataReadyHandler(blockArg0) })
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	return _cMSampleBufferCreateForImageBufferWithMakeDataReadyHandler(allocator, imageBuffer, dataReady, formatDescription, sampleTiming, sampleBufferOut, _block0), nil
}

// CMSampleBufferCreateForImageBufferWithMakeDataReadyHandler creates a sample buffer with an image buffer and a handler to make the data ready for use.
//
// It panics if CMSampleBufferCreateForImageBufferWithMakeDataReadyHandler is unavailable at run time;
// use [TryCMSampleBufferCreateForImageBufferWithMakeDataReadyHandler] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferCreateForImageBufferWithMakeDataReadyHandler(_:_:_:_:_:_:_:)
func CMSampleBufferCreateForImageBufferWithMakeDataReadyHandler(allocator corefoundation.CFAllocatorRef, imageBuffer corevideo.CVImageBufferRef, dataReady bool, formatDescription CMVideoFormatDescriptionRef, sampleTiming *CMSampleTimingInfo, sampleBufferOut *CMSampleBufferRef, makeDataReadyHandler CMSampleBufferMakeDataReadyHandler) int32 {
	result, callErr := TryCMSampleBufferCreateForImageBufferWithMakeDataReadyHandler(allocator, imageBuffer, dataReady, formatDescription, sampleTiming, sampleBufferOut, makeDataReadyHandler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferCreateForTaggedBufferGroup func(allocator corefoundation.CFAllocatorRef, taggedBufferGroup CMTaggedBufferGroupRef, sbufPTS CMTime, sbufDuration CMTime, formatDescription CMTaggedBufferGroupFormatDescriptionRef, sBufOut *CMSampleBufferRef) int32
var _cMSampleBufferCreateForTaggedBufferGroupErr error

// TryCMSampleBufferCreateForTaggedBufferGroup is like [CMSampleBufferCreateForTaggedBufferGroup] but returns an error
// instead of panicking if CMSampleBufferCreateForTaggedBufferGroup is unavailable at run time.
func TryCMSampleBufferCreateForTaggedBufferGroup(allocator corefoundation.CFAllocatorRef, taggedBufferGroup CMTaggedBufferGroupRef, sbufPTS CMTime, sbufDuration CMTime, formatDescription CMTaggedBufferGroupFormatDescriptionRef, sBufOut *CMSampleBufferRef) (int32, error) {
	if _cMSampleBufferCreateForTaggedBufferGroup == nil {
		return 0, symbolCallError("CMSampleBufferCreateForTaggedBufferGroup", "14.0", _cMSampleBufferCreateForTaggedBufferGroupErr)
	}
	return _cMSampleBufferCreateForTaggedBufferGroup(allocator, taggedBufferGroup, sbufPTS, sbufDuration, formatDescription, sBufOut), nil
}

// CMSampleBufferCreateForTaggedBufferGroup creates a new sample buffer from a tagged buffer group.
//
// It panics if CMSampleBufferCreateForTaggedBufferGroup is unavailable at run time;
// use [TryCMSampleBufferCreateForTaggedBufferGroup] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferCreateForTaggedBufferGroup
func CMSampleBufferCreateForTaggedBufferGroup(allocator corefoundation.CFAllocatorRef, taggedBufferGroup CMTaggedBufferGroupRef, sbufPTS CMTime, sbufDuration CMTime, formatDescription CMTaggedBufferGroupFormatDescriptionRef, sBufOut *CMSampleBufferRef) int32 {
	result, callErr := TryCMSampleBufferCreateForTaggedBufferGroup(allocator, taggedBufferGroup, sbufPTS, sbufDuration, formatDescription, sBufOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferCreateReady func(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, numSampleTimingEntries CMItemCount, sampleTimingArray *CMSampleTimingInfo, numSampleSizeEntries CMItemCount, sampleSizeArray *uintptr, sampleBufferOut *CMSampleBufferRef) int32
var _cMSampleBufferCreateReadyErr error

// TryCMSampleBufferCreateReady is like [CMSampleBufferCreateReady] but returns an error
// instead of panicking if CMSampleBufferCreateReady is unavailable at run time.
func TryCMSampleBufferCreateReady(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, numSampleTimingEntries CMItemCount, sampleTimingArray *CMSampleTimingInfo, numSampleSizeEntries CMItemCount, sampleSizeArray *uintptr, sampleBufferOut *CMSampleBufferRef) (int32, error) {
	if _cMSampleBufferCreateReady == nil {
		return 0, symbolCallError("CMSampleBufferCreateReady", "10.10", _cMSampleBufferCreateReadyErr)
	}
	return _cMSampleBufferCreateReady(allocator, dataBuffer, formatDescription, numSamples, numSampleTimingEntries, sampleTimingArray, numSampleSizeEntries, sampleSizeArray, sampleBufferOut), nil
}

// CMSampleBufferCreateReady creates a sample buffer with media data.
//
// It panics if CMSampleBufferCreateReady is unavailable at run time;
// use [TryCMSampleBufferCreateReady] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferCreateReady(allocator:dataBuffer:formatDescription:sampleCount:sampleTimingEntryCount:sampleTimingArray:sampleSizeEntryCount:sampleSizeArray:sampleBufferOut:)
func CMSampleBufferCreateReady(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, numSampleTimingEntries CMItemCount, sampleTimingArray *CMSampleTimingInfo, numSampleSizeEntries CMItemCount, sampleSizeArray *uintptr, sampleBufferOut *CMSampleBufferRef) int32 {
	result, callErr := TryCMSampleBufferCreateReady(allocator, dataBuffer, formatDescription, numSamples, numSampleTimingEntries, sampleTimingArray, numSampleSizeEntries, sampleSizeArray, sampleBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferCreateReadyWithImageBuffer func(allocator corefoundation.CFAllocatorRef, imageBuffer corevideo.CVImageBufferRef, formatDescription CMVideoFormatDescriptionRef, sampleTiming *CMSampleTimingInfo, sampleBufferOut *CMSampleBufferRef) int32
var _cMSampleBufferCreateReadyWithImageBufferErr error

// TryCMSampleBufferCreateReadyWithImageBuffer is like [CMSampleBufferCreateReadyWithImageBuffer] but returns an error
// instead of panicking if CMSampleBufferCreateReadyWithImageBuffer is unavailable at run time.
func TryCMSampleBufferCreateReadyWithImageBuffer(allocator corefoundation.CFAllocatorRef, imageBuffer corevideo.CVImageBufferRef, formatDescription CMVideoFormatDescriptionRef, sampleTiming *CMSampleTimingInfo, sampleBufferOut *CMSampleBufferRef) (int32, error) {
	if _cMSampleBufferCreateReadyWithImageBuffer == nil {
		return 0, symbolCallError("CMSampleBufferCreateReadyWithImageBuffer", "10.10", _cMSampleBufferCreateReadyWithImageBufferErr)
	}
	return _cMSampleBufferCreateReadyWithImageBuffer(allocator, imageBuffer, formatDescription, sampleTiming, sampleBufferOut), nil
}

// CMSampleBufferCreateReadyWithImageBuffer creates a sample buffer with image data.
//
// It panics if CMSampleBufferCreateReadyWithImageBuffer is unavailable at run time;
// use [TryCMSampleBufferCreateReadyWithImageBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferCreateReadyWithImageBuffer(allocator:imageBuffer:formatDescription:sampleTiming:sampleBufferOut:)
func CMSampleBufferCreateReadyWithImageBuffer(allocator corefoundation.CFAllocatorRef, imageBuffer corevideo.CVImageBufferRef, formatDescription CMVideoFormatDescriptionRef, sampleTiming *CMSampleTimingInfo, sampleBufferOut *CMSampleBufferRef) int32 {
	result, callErr := TryCMSampleBufferCreateReadyWithImageBuffer(allocator, imageBuffer, formatDescription, sampleTiming, sampleBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferCreateWithMakeDataReadyHandler func(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, dataReady bool, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, numSampleTimingEntries CMItemCount, sampleTimingArray *CMSampleTimingInfo, numSampleSizeEntries CMItemCount, sampleSizeArray *uintptr, sampleBufferOut *CMSampleBufferRef, makeDataReadyHandler unsafe.Pointer) int32
var _cMSampleBufferCreateWithMakeDataReadyHandlerErr error

// TryCMSampleBufferCreateWithMakeDataReadyHandler is like [CMSampleBufferCreateWithMakeDataReadyHandler] but returns an error
// instead of panicking if CMSampleBufferCreateWithMakeDataReadyHandler is unavailable at run time.
func TryCMSampleBufferCreateWithMakeDataReadyHandler(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, dataReady bool, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, numSampleTimingEntries CMItemCount, sampleTimingArray *CMSampleTimingInfo, numSampleSizeEntries CMItemCount, sampleSizeArray *uintptr, sampleBufferOut *CMSampleBufferRef, makeDataReadyHandler CMSampleBufferMakeDataReadyHandler) (int32, error) {
	if _cMSampleBufferCreateWithMakeDataReadyHandler == nil {
		return 0, symbolCallError("CMSampleBufferCreateWithMakeDataReadyHandler", "10.14.4", _cMSampleBufferCreateWithMakeDataReadyHandlerErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 unsafe.Pointer) int32 { return makeDataReadyHandler(blockArg0) })
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	return _cMSampleBufferCreateWithMakeDataReadyHandler(allocator, dataBuffer, dataReady, formatDescription, numSamples, numSampleTimingEntries, sampleTimingArray, numSampleSizeEntries, sampleSizeArray, sampleBufferOut, _block0), nil
}

// CMSampleBufferCreateWithMakeDataReadyHandler creates a sample buffer with a handler to make the data ready for use.
//
// It panics if CMSampleBufferCreateWithMakeDataReadyHandler is unavailable at run time;
// use [TryCMSampleBufferCreateWithMakeDataReadyHandler] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferCreateWithMakeDataReadyHandler(_:_:_:_:_:_:_:_:_:_:_:)
func CMSampleBufferCreateWithMakeDataReadyHandler(allocator corefoundation.CFAllocatorRef, dataBuffer CMBlockBufferRef, dataReady bool, formatDescription CMFormatDescriptionRef, numSamples CMItemCount, numSampleTimingEntries CMItemCount, sampleTimingArray *CMSampleTimingInfo, numSampleSizeEntries CMItemCount, sampleSizeArray *uintptr, sampleBufferOut *CMSampleBufferRef, makeDataReadyHandler CMSampleBufferMakeDataReadyHandler) int32 {
	result, callErr := TryCMSampleBufferCreateWithMakeDataReadyHandler(allocator, dataBuffer, dataReady, formatDescription, numSamples, numSampleTimingEntries, sampleTimingArray, numSampleSizeEntries, sampleSizeArray, sampleBufferOut, makeDataReadyHandler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferDataIsReady func(sbuf CMSampleBufferRef) bool
var _cMSampleBufferDataIsReadyErr error

// TryCMSampleBufferDataIsReady is like [CMSampleBufferDataIsReady] but returns an error
// instead of panicking if CMSampleBufferDataIsReady is unavailable at run time.
func TryCMSampleBufferDataIsReady(sbuf CMSampleBufferRef) (bool, error) {
	if _cMSampleBufferDataIsReady == nil {
		return false, symbolCallError("CMSampleBufferDataIsReady", "10.7", _cMSampleBufferDataIsReadyErr)
	}
	return _cMSampleBufferDataIsReady(sbuf), nil
}

// CMSampleBufferDataIsReady returns a Boolean value that indicates whether the sample buffer’s data is ready for use.
//
// It panics if CMSampleBufferDataIsReady is unavailable at run time;
// use [TryCMSampleBufferDataIsReady] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferDataIsReady(_:)
func CMSampleBufferDataIsReady(sbuf CMSampleBufferRef) bool {
	result, callErr := TryCMSampleBufferDataIsReady(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetAudioBufferListWithRetainedBlockBuffer func(sbuf CMSampleBufferRef, bufferListSizeNeededOut *uintptr, bufferListOut *coreaudiotypes.AudioBufferList, bufferListSize uintptr, blockBufferStructureAllocator corefoundation.CFAllocatorRef, blockBufferBlockAllocator corefoundation.CFAllocatorRef, flags uint32, blockBufferOut *uintptr) int32
var _cMSampleBufferGetAudioBufferListWithRetainedBlockBufferErr error

// TryCMSampleBufferGetAudioBufferListWithRetainedBlockBuffer is like [CMSampleBufferGetAudioBufferListWithRetainedBlockBuffer] but returns an error
// instead of panicking if CMSampleBufferGetAudioBufferListWithRetainedBlockBuffer is unavailable at run time.
func TryCMSampleBufferGetAudioBufferListWithRetainedBlockBuffer(sbuf CMSampleBufferRef, bufferListSizeNeededOut *uintptr, bufferListOut *coreaudiotypes.AudioBufferList, bufferListSize uintptr, blockBufferStructureAllocator corefoundation.CFAllocatorRef, blockBufferBlockAllocator corefoundation.CFAllocatorRef, flags uint32, blockBufferOut *uintptr) (int32, error) {
	if _cMSampleBufferGetAudioBufferListWithRetainedBlockBuffer == nil {
		return 0, symbolCallError("CMSampleBufferGetAudioBufferListWithRetainedBlockBuffer", "10.7", _cMSampleBufferGetAudioBufferListWithRetainedBlockBufferErr)
	}
	return _cMSampleBufferGetAudioBufferListWithRetainedBlockBuffer(sbuf, bufferListSizeNeededOut, bufferListOut, bufferListSize, blockBufferStructureAllocator, blockBufferBlockAllocator, flags, blockBufferOut), nil
}

// CMSampleBufferGetAudioBufferListWithRetainedBlockBuffer returns an audio buffer list that contains the media data.
//
// It panics if CMSampleBufferGetAudioBufferListWithRetainedBlockBuffer is unavailable at run time;
// use [TryCMSampleBufferGetAudioBufferListWithRetainedBlockBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetAudioBufferListWithRetainedBlockBuffer(_:bufferListSizeNeededOut:bufferListOut:bufferListSize:blockBufferAllocator:blockBufferMemoryAllocator:flags:blockBufferOut:)
func CMSampleBufferGetAudioBufferListWithRetainedBlockBuffer(sbuf CMSampleBufferRef, bufferListSizeNeededOut *uintptr, bufferListOut *coreaudiotypes.AudioBufferList, bufferListSize uintptr, blockBufferStructureAllocator corefoundation.CFAllocatorRef, blockBufferBlockAllocator corefoundation.CFAllocatorRef, flags uint32, blockBufferOut *uintptr) int32 {
	result, callErr := TryCMSampleBufferGetAudioBufferListWithRetainedBlockBuffer(sbuf, bufferListSizeNeededOut, bufferListOut, bufferListSize, blockBufferStructureAllocator, blockBufferBlockAllocator, flags, blockBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetAudioStreamPacketDescriptions func(sbuf CMSampleBufferRef, packetDescriptionsSize uintptr, packetDescriptionsOut *coreaudiotypes.AudioStreamPacketDescription, packetDescriptionsSizeNeededOut *uintptr) int32
var _cMSampleBufferGetAudioStreamPacketDescriptionsErr error

// TryCMSampleBufferGetAudioStreamPacketDescriptions is like [CMSampleBufferGetAudioStreamPacketDescriptions] but returns an error
// instead of panicking if CMSampleBufferGetAudioStreamPacketDescriptions is unavailable at run time.
func TryCMSampleBufferGetAudioStreamPacketDescriptions(sbuf CMSampleBufferRef, packetDescriptionsSize uintptr, packetDescriptionsOut *coreaudiotypes.AudioStreamPacketDescription, packetDescriptionsSizeNeededOut *uintptr) (int32, error) {
	if _cMSampleBufferGetAudioStreamPacketDescriptions == nil {
		return 0, symbolCallError("CMSampleBufferGetAudioStreamPacketDescriptions", "10.7", _cMSampleBufferGetAudioStreamPacketDescriptionsErr)
	}
	return _cMSampleBufferGetAudioStreamPacketDescriptions(sbuf, packetDescriptionsSize, packetDescriptionsOut, packetDescriptionsSizeNeededOut), nil
}

// CMSampleBufferGetAudioStreamPacketDescriptions creates an array of audio stream packet descriptions.
//
// It panics if CMSampleBufferGetAudioStreamPacketDescriptions is unavailable at run time;
// use [TryCMSampleBufferGetAudioStreamPacketDescriptions] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetAudioStreamPacketDescriptions(_:allocatedSize:packetDescriptionsOut:packetDescriptionsSizeNeededOut:)
func CMSampleBufferGetAudioStreamPacketDescriptions(sbuf CMSampleBufferRef, packetDescriptionsSize uintptr, packetDescriptionsOut *coreaudiotypes.AudioStreamPacketDescription, packetDescriptionsSizeNeededOut *uintptr) int32 {
	result, callErr := TryCMSampleBufferGetAudioStreamPacketDescriptions(sbuf, packetDescriptionsSize, packetDescriptionsOut, packetDescriptionsSizeNeededOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetAudioStreamPacketDescriptionsPtr func(sbuf CMSampleBufferRef, packetDescriptionsPointerOut *objc.ID, packetDescriptionsSizeOut *uintptr) int32
var _cMSampleBufferGetAudioStreamPacketDescriptionsPtrErr error

// TryCMSampleBufferGetAudioStreamPacketDescriptionsPtr is like [CMSampleBufferGetAudioStreamPacketDescriptionsPtr] but returns an error
// instead of panicking if CMSampleBufferGetAudioStreamPacketDescriptionsPtr is unavailable at run time.
func TryCMSampleBufferGetAudioStreamPacketDescriptionsPtr(sbuf CMSampleBufferRef, packetDescriptionsPointerOut *objc.ID, packetDescriptionsSizeOut *uintptr) (int32, error) {
	if _cMSampleBufferGetAudioStreamPacketDescriptionsPtr == nil {
		return 0, symbolCallError("CMSampleBufferGetAudioStreamPacketDescriptionsPtr", "10.7", _cMSampleBufferGetAudioStreamPacketDescriptionsPtrErr)
	}
	return _cMSampleBufferGetAudioStreamPacketDescriptionsPtr(sbuf, packetDescriptionsPointerOut, packetDescriptionsSizeOut), nil
}

// CMSampleBufferGetAudioStreamPacketDescriptionsPtr returns a pointer to a constant array of audio stream packet descriptions.
//
// It panics if CMSampleBufferGetAudioStreamPacketDescriptionsPtr is unavailable at run time;
// use [TryCMSampleBufferGetAudioStreamPacketDescriptionsPtr] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetAudioStreamPacketDescriptionsPtr(_:packetDescriptionsPointerOut:sizeOut:)
func CMSampleBufferGetAudioStreamPacketDescriptionsPtr(sbuf CMSampleBufferRef, packetDescriptionsPointerOut *objc.ID, packetDescriptionsSizeOut *uintptr) int32 {
	result, callErr := TryCMSampleBufferGetAudioStreamPacketDescriptionsPtr(sbuf, packetDescriptionsPointerOut, packetDescriptionsSizeOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetDataBuffer func(sbuf CMSampleBufferRef) CMBlockBufferRef
var _cMSampleBufferGetDataBufferErr error

// TryCMSampleBufferGetDataBuffer is like [CMSampleBufferGetDataBuffer] but returns an error
// instead of panicking if CMSampleBufferGetDataBuffer is unavailable at run time.
func TryCMSampleBufferGetDataBuffer(sbuf CMSampleBufferRef) (CMBlockBufferRef, error) {
	if _cMSampleBufferGetDataBuffer == nil {
		return *new(CMBlockBufferRef), symbolCallError("CMSampleBufferGetDataBuffer", "10.7", _cMSampleBufferGetDataBufferErr)
	}
	return _cMSampleBufferGetDataBuffer(sbuf), nil
}

// CMSampleBufferGetDataBuffer returns a block buffer that contains the media data.
//
// It panics if CMSampleBufferGetDataBuffer is unavailable at run time;
// use [TryCMSampleBufferGetDataBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetDataBuffer(_:)
func CMSampleBufferGetDataBuffer(sbuf CMSampleBufferRef) CMBlockBufferRef {
	result, callErr := TryCMSampleBufferGetDataBuffer(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetDecodeTimeStamp func(sbuf CMSampleBufferRef) CMTime
var _cMSampleBufferGetDecodeTimeStampErr error

// TryCMSampleBufferGetDecodeTimeStamp is like [CMSampleBufferGetDecodeTimeStamp] but returns an error
// instead of panicking if CMSampleBufferGetDecodeTimeStamp is unavailable at run time.
func TryCMSampleBufferGetDecodeTimeStamp(sbuf CMSampleBufferRef) (CMTime, error) {
	if _cMSampleBufferGetDecodeTimeStamp == nil {
		return CMTime{}, symbolCallError("CMSampleBufferGetDecodeTimeStamp", "10.7", _cMSampleBufferGetDecodeTimeStampErr)
	}
	return _cMSampleBufferGetDecodeTimeStamp(sbuf), nil
}

// CMSampleBufferGetDecodeTimeStamp returns the decode timestamp that’s the earliest numerically of all the samples in a sample buffer.
//
// It panics if CMSampleBufferGetDecodeTimeStamp is unavailable at run time;
// use [TryCMSampleBufferGetDecodeTimeStamp] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetDecodeTimeStamp(_:)
func CMSampleBufferGetDecodeTimeStamp(sbuf CMSampleBufferRef) CMTime {
	result, callErr := TryCMSampleBufferGetDecodeTimeStamp(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetDuration func(sbuf CMSampleBufferRef) CMTime
var _cMSampleBufferGetDurationErr error

// TryCMSampleBufferGetDuration is like [CMSampleBufferGetDuration] but returns an error
// instead of panicking if CMSampleBufferGetDuration is unavailable at run time.
func TryCMSampleBufferGetDuration(sbuf CMSampleBufferRef) (CMTime, error) {
	if _cMSampleBufferGetDuration == nil {
		return CMTime{}, symbolCallError("CMSampleBufferGetDuration", "10.7", _cMSampleBufferGetDurationErr)
	}
	return _cMSampleBufferGetDuration(sbuf), nil
}

// CMSampleBufferGetDuration returns the total duration of a sample buffer.
//
// It panics if CMSampleBufferGetDuration is unavailable at run time;
// use [TryCMSampleBufferGetDuration] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetDuration(_:)
func CMSampleBufferGetDuration(sbuf CMSampleBufferRef) CMTime {
	result, callErr := TryCMSampleBufferGetDuration(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetFormatDescription func(sbuf CMSampleBufferRef) CMFormatDescriptionRef
var _cMSampleBufferGetFormatDescriptionErr error

// TryCMSampleBufferGetFormatDescription is like [CMSampleBufferGetFormatDescription] but returns an error
// instead of panicking if CMSampleBufferGetFormatDescription is unavailable at run time.
func TryCMSampleBufferGetFormatDescription(sbuf CMSampleBufferRef) (CMFormatDescriptionRef, error) {
	if _cMSampleBufferGetFormatDescription == nil {
		return *new(CMFormatDescriptionRef), symbolCallError("CMSampleBufferGetFormatDescription", "10.7", _cMSampleBufferGetFormatDescriptionErr)
	}
	return _cMSampleBufferGetFormatDescription(sbuf), nil
}

// CMSampleBufferGetFormatDescription returns the format description of the samples in a sample buffer.
//
// It panics if CMSampleBufferGetFormatDescription is unavailable at run time;
// use [TryCMSampleBufferGetFormatDescription] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetFormatDescription(_:)
func CMSampleBufferGetFormatDescription(sbuf CMSampleBufferRef) CMFormatDescriptionRef {
	result, callErr := TryCMSampleBufferGetFormatDescription(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetImageBuffer func(sbuf CMSampleBufferRef) corevideo.CVImageBufferRef
var _cMSampleBufferGetImageBufferErr error

// TryCMSampleBufferGetImageBuffer is like [CMSampleBufferGetImageBuffer] but returns an error
// instead of panicking if CMSampleBufferGetImageBuffer is unavailable at run time.
func TryCMSampleBufferGetImageBuffer(sbuf CMSampleBufferRef) (corevideo.CVImageBufferRef, error) {
	if _cMSampleBufferGetImageBuffer == nil {
		return *new(corevideo.CVImageBufferRef), symbolCallError("CMSampleBufferGetImageBuffer", "10.7", _cMSampleBufferGetImageBufferErr)
	}
	return _cMSampleBufferGetImageBuffer(sbuf), nil
}

// CMSampleBufferGetImageBuffer returns an image buffer that contains the media data.
//
// It panics if CMSampleBufferGetImageBuffer is unavailable at run time;
// use [TryCMSampleBufferGetImageBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetImageBuffer(_:)
func CMSampleBufferGetImageBuffer(sbuf CMSampleBufferRef) corevideo.CVImageBufferRef {
	result, callErr := TryCMSampleBufferGetImageBuffer(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetNumSamples func(sbuf CMSampleBufferRef) CMItemCount
var _cMSampleBufferGetNumSamplesErr error

// TryCMSampleBufferGetNumSamples is like [CMSampleBufferGetNumSamples] but returns an error
// instead of panicking if CMSampleBufferGetNumSamples is unavailable at run time.
func TryCMSampleBufferGetNumSamples(sbuf CMSampleBufferRef) (CMItemCount, error) {
	if _cMSampleBufferGetNumSamples == nil {
		return *new(CMItemCount), symbolCallError("CMSampleBufferGetNumSamples", "10.7", _cMSampleBufferGetNumSamplesErr)
	}
	return _cMSampleBufferGetNumSamples(sbuf), nil
}

// CMSampleBufferGetNumSamples returns the number of media samples in a sample buffer.
//
// It panics if CMSampleBufferGetNumSamples is unavailable at run time;
// use [TryCMSampleBufferGetNumSamples] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetNumSamples(_:)
func CMSampleBufferGetNumSamples(sbuf CMSampleBufferRef) CMItemCount {
	result, callErr := TryCMSampleBufferGetNumSamples(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetOutputDecodeTimeStamp func(sbuf CMSampleBufferRef) CMTime
var _cMSampleBufferGetOutputDecodeTimeStampErr error

// TryCMSampleBufferGetOutputDecodeTimeStamp is like [CMSampleBufferGetOutputDecodeTimeStamp] but returns an error
// instead of panicking if CMSampleBufferGetOutputDecodeTimeStamp is unavailable at run time.
func TryCMSampleBufferGetOutputDecodeTimeStamp(sbuf CMSampleBufferRef) (CMTime, error) {
	if _cMSampleBufferGetOutputDecodeTimeStamp == nil {
		return CMTime{}, symbolCallError("CMSampleBufferGetOutputDecodeTimeStamp", "10.7", _cMSampleBufferGetOutputDecodeTimeStampErr)
	}
	return _cMSampleBufferGetOutputDecodeTimeStamp(sbuf), nil
}

// CMSampleBufferGetOutputDecodeTimeStamp returns the output decode timestamp of a sample buffer.
//
// It panics if CMSampleBufferGetOutputDecodeTimeStamp is unavailable at run time;
// use [TryCMSampleBufferGetOutputDecodeTimeStamp] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetOutputDecodeTimeStamp(_:)
func CMSampleBufferGetOutputDecodeTimeStamp(sbuf CMSampleBufferRef) CMTime {
	result, callErr := TryCMSampleBufferGetOutputDecodeTimeStamp(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetOutputDuration func(sbuf CMSampleBufferRef) CMTime
var _cMSampleBufferGetOutputDurationErr error

// TryCMSampleBufferGetOutputDuration is like [CMSampleBufferGetOutputDuration] but returns an error
// instead of panicking if CMSampleBufferGetOutputDuration is unavailable at run time.
func TryCMSampleBufferGetOutputDuration(sbuf CMSampleBufferRef) (CMTime, error) {
	if _cMSampleBufferGetOutputDuration == nil {
		return CMTime{}, symbolCallError("CMSampleBufferGetOutputDuration", "10.7", _cMSampleBufferGetOutputDurationErr)
	}
	return _cMSampleBufferGetOutputDuration(sbuf), nil
}

// CMSampleBufferGetOutputDuration returns the output duration of a sample buffer.
//
// It panics if CMSampleBufferGetOutputDuration is unavailable at run time;
// use [TryCMSampleBufferGetOutputDuration] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetOutputDuration(_:)
func CMSampleBufferGetOutputDuration(sbuf CMSampleBufferRef) CMTime {
	result, callErr := TryCMSampleBufferGetOutputDuration(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetOutputPresentationTimeStamp func(sbuf CMSampleBufferRef) CMTime
var _cMSampleBufferGetOutputPresentationTimeStampErr error

// TryCMSampleBufferGetOutputPresentationTimeStamp is like [CMSampleBufferGetOutputPresentationTimeStamp] but returns an error
// instead of panicking if CMSampleBufferGetOutputPresentationTimeStamp is unavailable at run time.
func TryCMSampleBufferGetOutputPresentationTimeStamp(sbuf CMSampleBufferRef) (CMTime, error) {
	if _cMSampleBufferGetOutputPresentationTimeStamp == nil {
		return CMTime{}, symbolCallError("CMSampleBufferGetOutputPresentationTimeStamp", "10.7", _cMSampleBufferGetOutputPresentationTimeStampErr)
	}
	return _cMSampleBufferGetOutputPresentationTimeStamp(sbuf), nil
}

// CMSampleBufferGetOutputPresentationTimeStamp returns the output presentation timestamp of a sample buffer.
//
// It panics if CMSampleBufferGetOutputPresentationTimeStamp is unavailable at run time;
// use [TryCMSampleBufferGetOutputPresentationTimeStamp] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetOutputPresentationTimeStamp(_:)
func CMSampleBufferGetOutputPresentationTimeStamp(sbuf CMSampleBufferRef) CMTime {
	result, callErr := TryCMSampleBufferGetOutputPresentationTimeStamp(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetOutputSampleTimingInfoArray func(sbuf CMSampleBufferRef, timingArrayEntries CMItemCount, timingArrayOut *CMSampleTimingInfo, timingArrayEntriesNeededOut *CMItemCount) int32
var _cMSampleBufferGetOutputSampleTimingInfoArrayErr error

// TryCMSampleBufferGetOutputSampleTimingInfoArray is like [CMSampleBufferGetOutputSampleTimingInfoArray] but returns an error
// instead of panicking if CMSampleBufferGetOutputSampleTimingInfoArray is unavailable at run time.
func TryCMSampleBufferGetOutputSampleTimingInfoArray(sbuf CMSampleBufferRef, timingArrayEntries CMItemCount, timingArrayOut *CMSampleTimingInfo, timingArrayEntriesNeededOut *CMItemCount) (int32, error) {
	if _cMSampleBufferGetOutputSampleTimingInfoArray == nil {
		return 0, symbolCallError("CMSampleBufferGetOutputSampleTimingInfoArray", "10.7", _cMSampleBufferGetOutputSampleTimingInfoArrayErr)
	}
	return _cMSampleBufferGetOutputSampleTimingInfoArray(sbuf, timingArrayEntries, timingArrayOut, timingArrayEntriesNeededOut), nil
}

// CMSampleBufferGetOutputSampleTimingInfoArray retrieves an array of output timing information structures that represents each sample in a sample buffer.
//
// It panics if CMSampleBufferGetOutputSampleTimingInfoArray is unavailable at run time;
// use [TryCMSampleBufferGetOutputSampleTimingInfoArray] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetOutputSampleTimingInfoArray(_:entryCount:arrayToFill:entriesNeededOut:)
func CMSampleBufferGetOutputSampleTimingInfoArray(sbuf CMSampleBufferRef, timingArrayEntries CMItemCount, timingArrayOut *CMSampleTimingInfo, timingArrayEntriesNeededOut *CMItemCount) int32 {
	result, callErr := TryCMSampleBufferGetOutputSampleTimingInfoArray(sbuf, timingArrayEntries, timingArrayOut, timingArrayEntriesNeededOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetPresentationTimeStamp func(sbuf CMSampleBufferRef) CMTime
var _cMSampleBufferGetPresentationTimeStampErr error

// TryCMSampleBufferGetPresentationTimeStamp is like [CMSampleBufferGetPresentationTimeStamp] but returns an error
// instead of panicking if CMSampleBufferGetPresentationTimeStamp is unavailable at run time.
func TryCMSampleBufferGetPresentationTimeStamp(sbuf CMSampleBufferRef) (CMTime, error) {
	if _cMSampleBufferGetPresentationTimeStamp == nil {
		return CMTime{}, symbolCallError("CMSampleBufferGetPresentationTimeStamp", "10.7", _cMSampleBufferGetPresentationTimeStampErr)
	}
	return _cMSampleBufferGetPresentationTimeStamp(sbuf), nil
}

// CMSampleBufferGetPresentationTimeStamp returns the presentation timestamp that’s the earliest numerically of all the samples in a sample buffer.
//
// It panics if CMSampleBufferGetPresentationTimeStamp is unavailable at run time;
// use [TryCMSampleBufferGetPresentationTimeStamp] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetPresentationTimeStamp(_:)
func CMSampleBufferGetPresentationTimeStamp(sbuf CMSampleBufferRef) CMTime {
	result, callErr := TryCMSampleBufferGetPresentationTimeStamp(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetSampleAttachmentsArray func(sbuf CMSampleBufferRef, createIfNecessary bool) corefoundation.CFArrayRef
var _cMSampleBufferGetSampleAttachmentsArrayErr error

// TryCMSampleBufferGetSampleAttachmentsArray is like [CMSampleBufferGetSampleAttachmentsArray] but returns an error
// instead of panicking if CMSampleBufferGetSampleAttachmentsArray is unavailable at run time.
func TryCMSampleBufferGetSampleAttachmentsArray(sbuf CMSampleBufferRef, createIfNecessary bool) (corefoundation.CFArrayRef, error) {
	if _cMSampleBufferGetSampleAttachmentsArray == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CMSampleBufferGetSampleAttachmentsArray", "10.7", _cMSampleBufferGetSampleAttachmentsArrayErr)
	}
	return _cMSampleBufferGetSampleAttachmentsArray(sbuf, createIfNecessary), nil
}

// CMSampleBufferGetSampleAttachmentsArray retrieves an array of sample attachment dictionaries that represents each sample in a sample buffer.
//
// It panics if CMSampleBufferGetSampleAttachmentsArray is unavailable at run time;
// use [TryCMSampleBufferGetSampleAttachmentsArray] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetSampleAttachmentsArray(_:createIfNecessary:)
func CMSampleBufferGetSampleAttachmentsArray(sbuf CMSampleBufferRef, createIfNecessary bool) corefoundation.CFArrayRef {
	result, callErr := TryCMSampleBufferGetSampleAttachmentsArray(sbuf, createIfNecessary)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetSampleSize func(sbuf CMSampleBufferRef, sampleIndex CMItemIndex) uintptr
var _cMSampleBufferGetSampleSizeErr error

// TryCMSampleBufferGetSampleSize is like [CMSampleBufferGetSampleSize] but returns an error
// instead of panicking if CMSampleBufferGetSampleSize is unavailable at run time.
func TryCMSampleBufferGetSampleSize(sbuf CMSampleBufferRef, sampleIndex CMItemIndex) (uintptr, error) {
	if _cMSampleBufferGetSampleSize == nil {
		return 0, symbolCallError("CMSampleBufferGetSampleSize", "10.7", _cMSampleBufferGetSampleSizeErr)
	}
	return _cMSampleBufferGetSampleSize(sbuf, sampleIndex), nil
}

// CMSampleBufferGetSampleSize returns the size in bytes of a specified sample in a sample buffer.
//
// It panics if CMSampleBufferGetSampleSize is unavailable at run time;
// use [TryCMSampleBufferGetSampleSize] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetSampleSize(_:at:)
func CMSampleBufferGetSampleSize(sbuf CMSampleBufferRef, sampleIndex CMItemIndex) uintptr {
	result, callErr := TryCMSampleBufferGetSampleSize(sbuf, sampleIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetSampleSizeArray func(sbuf CMSampleBufferRef, sizeArrayEntries CMItemCount, sizeArrayOut *uintptr, sizeArrayEntriesNeededOut *CMItemCount) int32
var _cMSampleBufferGetSampleSizeArrayErr error

// TryCMSampleBufferGetSampleSizeArray is like [CMSampleBufferGetSampleSizeArray] but returns an error
// instead of panicking if CMSampleBufferGetSampleSizeArray is unavailable at run time.
func TryCMSampleBufferGetSampleSizeArray(sbuf CMSampleBufferRef, sizeArrayEntries CMItemCount, sizeArrayOut *uintptr, sizeArrayEntriesNeededOut *CMItemCount) (int32, error) {
	if _cMSampleBufferGetSampleSizeArray == nil {
		return 0, symbolCallError("CMSampleBufferGetSampleSizeArray", "10.7", _cMSampleBufferGetSampleSizeArrayErr)
	}
	return _cMSampleBufferGetSampleSizeArray(sbuf, sizeArrayEntries, sizeArrayOut, sizeArrayEntriesNeededOut), nil
}

// CMSampleBufferGetSampleSizeArray retrieves an array of sample sizes that represents each sample in a sample buffer.
//
// It panics if CMSampleBufferGetSampleSizeArray is unavailable at run time;
// use [TryCMSampleBufferGetSampleSizeArray] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetSampleSizeArray(_:entryCount:arrayToFill:entriesNeededOut:)
func CMSampleBufferGetSampleSizeArray(sbuf CMSampleBufferRef, sizeArrayEntries CMItemCount, sizeArrayOut *uintptr, sizeArrayEntriesNeededOut *CMItemCount) int32 {
	result, callErr := TryCMSampleBufferGetSampleSizeArray(sbuf, sizeArrayEntries, sizeArrayOut, sizeArrayEntriesNeededOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetSampleTimingInfo func(sbuf CMSampleBufferRef, sampleIndex CMItemIndex, timingInfoOut *CMSampleTimingInfo) int32
var _cMSampleBufferGetSampleTimingInfoErr error

// TryCMSampleBufferGetSampleTimingInfo is like [CMSampleBufferGetSampleTimingInfo] but returns an error
// instead of panicking if CMSampleBufferGetSampleTimingInfo is unavailable at run time.
func TryCMSampleBufferGetSampleTimingInfo(sbuf CMSampleBufferRef, sampleIndex CMItemIndex, timingInfoOut *CMSampleTimingInfo) (int32, error) {
	if _cMSampleBufferGetSampleTimingInfo == nil {
		return 0, symbolCallError("CMSampleBufferGetSampleTimingInfo", "10.7", _cMSampleBufferGetSampleTimingInfoErr)
	}
	return _cMSampleBufferGetSampleTimingInfo(sbuf, sampleIndex, timingInfoOut), nil
}

// CMSampleBufferGetSampleTimingInfo retrieves a timing information structure that describes a specified sample in a sample buffer.
//
// It panics if CMSampleBufferGetSampleTimingInfo is unavailable at run time;
// use [TryCMSampleBufferGetSampleTimingInfo] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetSampleTimingInfo(_:at:timingInfoOut:)
func CMSampleBufferGetSampleTimingInfo(sbuf CMSampleBufferRef, sampleIndex CMItemIndex, timingInfoOut *CMSampleTimingInfo) int32 {
	result, callErr := TryCMSampleBufferGetSampleTimingInfo(sbuf, sampleIndex, timingInfoOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetSampleTimingInfoArray func(sbuf CMSampleBufferRef, numSampleTimingEntries CMItemCount, timingArrayOut *CMSampleTimingInfo, timingArrayEntriesNeededOut *CMItemCount) int32
var _cMSampleBufferGetSampleTimingInfoArrayErr error

// TryCMSampleBufferGetSampleTimingInfoArray is like [CMSampleBufferGetSampleTimingInfoArray] but returns an error
// instead of panicking if CMSampleBufferGetSampleTimingInfoArray is unavailable at run time.
func TryCMSampleBufferGetSampleTimingInfoArray(sbuf CMSampleBufferRef, numSampleTimingEntries CMItemCount, timingArrayOut *CMSampleTimingInfo, timingArrayEntriesNeededOut *CMItemCount) (int32, error) {
	if _cMSampleBufferGetSampleTimingInfoArray == nil {
		return 0, symbolCallError("CMSampleBufferGetSampleTimingInfoArray", "10.7", _cMSampleBufferGetSampleTimingInfoArrayErr)
	}
	return _cMSampleBufferGetSampleTimingInfoArray(sbuf, numSampleTimingEntries, timingArrayOut, timingArrayEntriesNeededOut), nil
}

// CMSampleBufferGetSampleTimingInfoArray retrieves an array of sample timing information structures that represents each sample in a sample buffer.
//
// It panics if CMSampleBufferGetSampleTimingInfoArray is unavailable at run time;
// use [TryCMSampleBufferGetSampleTimingInfoArray] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetSampleTimingInfoArray(_:entryCount:arrayToFill:entriesNeededOut:)
func CMSampleBufferGetSampleTimingInfoArray(sbuf CMSampleBufferRef, numSampleTimingEntries CMItemCount, timingArrayOut *CMSampleTimingInfo, timingArrayEntriesNeededOut *CMItemCount) int32 {
	result, callErr := TryCMSampleBufferGetSampleTimingInfoArray(sbuf, numSampleTimingEntries, timingArrayOut, timingArrayEntriesNeededOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetTaggedBufferGroup func(sbuf CMSampleBufferRef) CMTaggedBufferGroupRef
var _cMSampleBufferGetTaggedBufferGroupErr error

// TryCMSampleBufferGetTaggedBufferGroup is like [CMSampleBufferGetTaggedBufferGroup] but returns an error
// instead of panicking if CMSampleBufferGetTaggedBufferGroup is unavailable at run time.
func TryCMSampleBufferGetTaggedBufferGroup(sbuf CMSampleBufferRef) (CMTaggedBufferGroupRef, error) {
	if _cMSampleBufferGetTaggedBufferGroup == nil {
		return *new(CMTaggedBufferGroupRef), symbolCallError("CMSampleBufferGetTaggedBufferGroup", "14.0", _cMSampleBufferGetTaggedBufferGroupErr)
	}
	return _cMSampleBufferGetTaggedBufferGroup(sbuf), nil
}

// CMSampleBufferGetTaggedBufferGroup gets the tagged buffer group of a sample buffer.
//
// It panics if CMSampleBufferGetTaggedBufferGroup is unavailable at run time;
// use [TryCMSampleBufferGetTaggedBufferGroup] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetTaggedBufferGroup
func CMSampleBufferGetTaggedBufferGroup(sbuf CMSampleBufferRef) CMTaggedBufferGroupRef {
	result, callErr := TryCMSampleBufferGetTaggedBufferGroup(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetTotalSampleSize func(sbuf CMSampleBufferRef) uintptr
var _cMSampleBufferGetTotalSampleSizeErr error

// TryCMSampleBufferGetTotalSampleSize is like [CMSampleBufferGetTotalSampleSize] but returns an error
// instead of panicking if CMSampleBufferGetTotalSampleSize is unavailable at run time.
func TryCMSampleBufferGetTotalSampleSize(sbuf CMSampleBufferRef) (uintptr, error) {
	if _cMSampleBufferGetTotalSampleSize == nil {
		return 0, symbolCallError("CMSampleBufferGetTotalSampleSize", "10.7", _cMSampleBufferGetTotalSampleSizeErr)
	}
	return _cMSampleBufferGetTotalSampleSize(sbuf), nil
}

// CMSampleBufferGetTotalSampleSize returns the total size in bytes of sample data in a sample buffer.
//
// It panics if CMSampleBufferGetTotalSampleSize is unavailable at run time;
// use [TryCMSampleBufferGetTotalSampleSize] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetTotalSampleSize(_:)
func CMSampleBufferGetTotalSampleSize(sbuf CMSampleBufferRef) uintptr {
	result, callErr := TryCMSampleBufferGetTotalSampleSize(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferGetTypeID func() uint
var _cMSampleBufferGetTypeIDErr error

// TryCMSampleBufferGetTypeID is like [CMSampleBufferGetTypeID] but returns an error
// instead of panicking if CMSampleBufferGetTypeID is unavailable at run time.
func TryCMSampleBufferGetTypeID() (uint, error) {
	if _cMSampleBufferGetTypeID == nil {
		return 0, symbolCallError("CMSampleBufferGetTypeID", "10.7", _cMSampleBufferGetTypeIDErr)
	}
	return _cMSampleBufferGetTypeID(), nil
}

// CMSampleBufferGetTypeID returns the type identifier of sample buffer objects.
//
// It panics if CMSampleBufferGetTypeID is unavailable at run time;
// use [TryCMSampleBufferGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferGetTypeID()
func CMSampleBufferGetTypeID() uint {
	result, callErr := TryCMSampleBufferGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferHasDataFailed func(sbuf CMSampleBufferRef, statusOut *int32) bool
var _cMSampleBufferHasDataFailedErr error

// TryCMSampleBufferHasDataFailed is like [CMSampleBufferHasDataFailed] but returns an error
// instead of panicking if CMSampleBufferHasDataFailed is unavailable at run time.
func TryCMSampleBufferHasDataFailed(sbuf CMSampleBufferRef, statusOut *int32) (bool, error) {
	if _cMSampleBufferHasDataFailed == nil {
		return false, symbolCallError("CMSampleBufferHasDataFailed", "10.10", _cMSampleBufferHasDataFailedErr)
	}
	return _cMSampleBufferHasDataFailed(sbuf, statusOut), nil
}

// CMSampleBufferHasDataFailed returns a Boolean value that indicates whether the sample buffer’s data loading request failed.
//
// It panics if CMSampleBufferHasDataFailed is unavailable at run time;
// use [TryCMSampleBufferHasDataFailed] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferHasDataFailed(_:statusOut:)
func CMSampleBufferHasDataFailed(sbuf CMSampleBufferRef, statusOut *int32) bool {
	result, callErr := TryCMSampleBufferHasDataFailed(sbuf, statusOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferInvalidate func(sbuf CMSampleBufferRef) int32
var _cMSampleBufferInvalidateErr error

// TryCMSampleBufferInvalidate is like [CMSampleBufferInvalidate] but returns an error
// instead of panicking if CMSampleBufferInvalidate is unavailable at run time.
func TryCMSampleBufferInvalidate(sbuf CMSampleBufferRef) (int32, error) {
	if _cMSampleBufferInvalidate == nil {
		return 0, symbolCallError("CMSampleBufferInvalidate", "10.7", _cMSampleBufferInvalidateErr)
	}
	return _cMSampleBufferInvalidate(sbuf), nil
}

// CMSampleBufferInvalidate invalidates a sample buffer by calling its invalidation callback.
//
// It panics if CMSampleBufferInvalidate is unavailable at run time;
// use [TryCMSampleBufferInvalidate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferInvalidate(_:)
func CMSampleBufferInvalidate(sbuf CMSampleBufferRef) int32 {
	result, callErr := TryCMSampleBufferInvalidate(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferIsValid func(sbuf CMSampleBufferRef) bool
var _cMSampleBufferIsValidErr error

// TryCMSampleBufferIsValid is like [CMSampleBufferIsValid] but returns an error
// instead of panicking if CMSampleBufferIsValid is unavailable at run time.
func TryCMSampleBufferIsValid(sbuf CMSampleBufferRef) (bool, error) {
	if _cMSampleBufferIsValid == nil {
		return false, symbolCallError("CMSampleBufferIsValid", "10.7", _cMSampleBufferIsValidErr)
	}
	return _cMSampleBufferIsValid(sbuf), nil
}

// CMSampleBufferIsValid returns a Boolean value that indicates whether a sample buffer is valid.
//
// It panics if CMSampleBufferIsValid is unavailable at run time;
// use [TryCMSampleBufferIsValid] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferIsValid(_:)
func CMSampleBufferIsValid(sbuf CMSampleBufferRef) bool {
	result, callErr := TryCMSampleBufferIsValid(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferMakeDataReady func(sbuf CMSampleBufferRef) int32
var _cMSampleBufferMakeDataReadyErr error

// TryCMSampleBufferMakeDataReady is like [CMSampleBufferMakeDataReady] but returns an error
// instead of panicking if CMSampleBufferMakeDataReady is unavailable at run time.
func TryCMSampleBufferMakeDataReady(sbuf CMSampleBufferRef) (int32, error) {
	if _cMSampleBufferMakeDataReady == nil {
		return 0, symbolCallError("CMSampleBufferMakeDataReady", "10.7", _cMSampleBufferMakeDataReadyErr)
	}
	return _cMSampleBufferMakeDataReady(sbuf), nil
}

// CMSampleBufferMakeDataReady makes the sample buffer’s data ready for use by invoking its callback to load the data.
//
// It panics if CMSampleBufferMakeDataReady is unavailable at run time;
// use [TryCMSampleBufferMakeDataReady] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferMakeDataReady(_:)
func CMSampleBufferMakeDataReady(sbuf CMSampleBufferRef) int32 {
	result, callErr := TryCMSampleBufferMakeDataReady(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferSetDataBuffer func(sbuf CMSampleBufferRef, dataBuffer CMBlockBufferRef) int32
var _cMSampleBufferSetDataBufferErr error

// TryCMSampleBufferSetDataBuffer is like [CMSampleBufferSetDataBuffer] but returns an error
// instead of panicking if CMSampleBufferSetDataBuffer is unavailable at run time.
func TryCMSampleBufferSetDataBuffer(sbuf CMSampleBufferRef, dataBuffer CMBlockBufferRef) (int32, error) {
	if _cMSampleBufferSetDataBuffer == nil {
		return 0, symbolCallError("CMSampleBufferSetDataBuffer", "10.7", _cMSampleBufferSetDataBufferErr)
	}
	return _cMSampleBufferSetDataBuffer(sbuf, dataBuffer), nil
}

// CMSampleBufferSetDataBuffer sets a block buffer of media data on a sample buffer.
//
// It panics if CMSampleBufferSetDataBuffer is unavailable at run time;
// use [TryCMSampleBufferSetDataBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferSetDataBuffer(_:newValue:)
func CMSampleBufferSetDataBuffer(sbuf CMSampleBufferRef, dataBuffer CMBlockBufferRef) int32 {
	result, callErr := TryCMSampleBufferSetDataBuffer(sbuf, dataBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferSetDataBufferFromAudioBufferList func(sbuf CMSampleBufferRef, blockBufferStructureAllocator corefoundation.CFAllocatorRef, blockBufferBlockAllocator corefoundation.CFAllocatorRef, flags uint32, bufferList *coreaudiotypes.AudioBufferList) int32
var _cMSampleBufferSetDataBufferFromAudioBufferListErr error

// TryCMSampleBufferSetDataBufferFromAudioBufferList is like [CMSampleBufferSetDataBufferFromAudioBufferList] but returns an error
// instead of panicking if CMSampleBufferSetDataBufferFromAudioBufferList is unavailable at run time.
func TryCMSampleBufferSetDataBufferFromAudioBufferList(sbuf CMSampleBufferRef, blockBufferStructureAllocator corefoundation.CFAllocatorRef, blockBufferBlockAllocator corefoundation.CFAllocatorRef, flags uint32, bufferList *coreaudiotypes.AudioBufferList) (int32, error) {
	if _cMSampleBufferSetDataBufferFromAudioBufferList == nil {
		return 0, symbolCallError("CMSampleBufferSetDataBufferFromAudioBufferList", "10.7", _cMSampleBufferSetDataBufferFromAudioBufferListErr)
	}
	return _cMSampleBufferSetDataBufferFromAudioBufferList(sbuf, blockBufferStructureAllocator, blockBufferBlockAllocator, flags, bufferList), nil
}

// CMSampleBufferSetDataBufferFromAudioBufferList creates a block buffer that contains a copy of the data from an audio buffer list.
//
// It panics if CMSampleBufferSetDataBufferFromAudioBufferList is unavailable at run time;
// use [TryCMSampleBufferSetDataBufferFromAudioBufferList] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferSetDataBufferFromAudioBufferList(_:blockBufferAllocator:blockBufferMemoryAllocator:flags:bufferList:)
func CMSampleBufferSetDataBufferFromAudioBufferList(sbuf CMSampleBufferRef, blockBufferStructureAllocator corefoundation.CFAllocatorRef, blockBufferBlockAllocator corefoundation.CFAllocatorRef, flags uint32, bufferList *coreaudiotypes.AudioBufferList) int32 {
	result, callErr := TryCMSampleBufferSetDataBufferFromAudioBufferList(sbuf, blockBufferStructureAllocator, blockBufferBlockAllocator, flags, bufferList)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferSetDataFailed func(sbuf CMSampleBufferRef, status int32) int32
var _cMSampleBufferSetDataFailedErr error

// TryCMSampleBufferSetDataFailed is like [CMSampleBufferSetDataFailed] but returns an error
// instead of panicking if CMSampleBufferSetDataFailed is unavailable at run time.
func TryCMSampleBufferSetDataFailed(sbuf CMSampleBufferRef, status int32) (int32, error) {
	if _cMSampleBufferSetDataFailed == nil {
		return 0, symbolCallError("CMSampleBufferSetDataFailed", "10.10", _cMSampleBufferSetDataFailedErr)
	}
	return _cMSampleBufferSetDataFailed(sbuf, status), nil
}

// CMSampleBufferSetDataFailed marks the sample buffer’s data as failed to indicate that it won’t become ready.
//
// It panics if CMSampleBufferSetDataFailed is unavailable at run time;
// use [TryCMSampleBufferSetDataFailed] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferSetDataFailed(_:status:)
func CMSampleBufferSetDataFailed(sbuf CMSampleBufferRef, status int32) int32 {
	result, callErr := TryCMSampleBufferSetDataFailed(sbuf, status)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferSetDataReady func(sbuf CMSampleBufferRef) int32
var _cMSampleBufferSetDataReadyErr error

// TryCMSampleBufferSetDataReady is like [CMSampleBufferSetDataReady] but returns an error
// instead of panicking if CMSampleBufferSetDataReady is unavailable at run time.
func TryCMSampleBufferSetDataReady(sbuf CMSampleBufferRef) (int32, error) {
	if _cMSampleBufferSetDataReady == nil {
		return 0, symbolCallError("CMSampleBufferSetDataReady", "10.7", _cMSampleBufferSetDataReadyErr)
	}
	return _cMSampleBufferSetDataReady(sbuf), nil
}

// CMSampleBufferSetDataReady marks a sample buffer’s data as ready for use.
//
// It panics if CMSampleBufferSetDataReady is unavailable at run time;
// use [TryCMSampleBufferSetDataReady] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferSetDataReady(_:)
func CMSampleBufferSetDataReady(sbuf CMSampleBufferRef) int32 {
	result, callErr := TryCMSampleBufferSetDataReady(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferSetInvalidateCallback func(sbuf CMSampleBufferRef, invalidateCallback CMSampleBufferInvalidateCallback, invalidateRefCon uint64) int32
var _cMSampleBufferSetInvalidateCallbackErr error

// TryCMSampleBufferSetInvalidateCallback is like [CMSampleBufferSetInvalidateCallback] but returns an error
// instead of panicking if CMSampleBufferSetInvalidateCallback is unavailable at run time.
func TryCMSampleBufferSetInvalidateCallback(sbuf CMSampleBufferRef, invalidateCallback CMSampleBufferInvalidateCallback, invalidateRefCon uint64) (int32, error) {
	if _cMSampleBufferSetInvalidateCallback == nil {
		return 0, symbolCallError("CMSampleBufferSetInvalidateCallback", "10.7", _cMSampleBufferSetInvalidateCallbackErr)
	}
	return _cMSampleBufferSetInvalidateCallback(sbuf, invalidateCallback, invalidateRefCon), nil
}

// CMSampleBufferSetInvalidateCallback sets the sample buffer’s invalidation callback.
//
// It panics if CMSampleBufferSetInvalidateCallback is unavailable at run time;
// use [TryCMSampleBufferSetInvalidateCallback] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferSetInvalidateCallback(_:callback:refcon:)
func CMSampleBufferSetInvalidateCallback(sbuf CMSampleBufferRef, invalidateCallback CMSampleBufferInvalidateCallback, invalidateRefCon uint64) int32 {
	result, callErr := TryCMSampleBufferSetInvalidateCallback(sbuf, invalidateCallback, invalidateRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferSetInvalidateHandler func(sbuf CMSampleBufferRef, invalidateHandler unsafe.Pointer) int32
var _cMSampleBufferSetInvalidateHandlerErr error

// TryCMSampleBufferSetInvalidateHandler is like [CMSampleBufferSetInvalidateHandler] but returns an error
// instead of panicking if CMSampleBufferSetInvalidateHandler is unavailable at run time.
func TryCMSampleBufferSetInvalidateHandler(sbuf CMSampleBufferRef, invalidateHandler CMSampleBufferInvalidateHandler) (int32, error) {
	if _cMSampleBufferSetInvalidateHandler == nil {
		return 0, symbolCallError("CMSampleBufferSetInvalidateHandler", "10.10", _cMSampleBufferSetInvalidateHandlerErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 unsafe.Pointer) { invalidateHandler(blockArg0) })
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	return _cMSampleBufferSetInvalidateHandler(sbuf, _block0), nil
}

// CMSampleBufferSetInvalidateHandler sets the sample buffer’s invalidation handler.
//
// It panics if CMSampleBufferSetInvalidateHandler is unavailable at run time;
// use [TryCMSampleBufferSetInvalidateHandler] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferSetInvalidateHandler(_:invalidateHandler:)
func CMSampleBufferSetInvalidateHandler(sbuf CMSampleBufferRef, invalidateHandler CMSampleBufferInvalidateHandler) int32 {
	result, callErr := TryCMSampleBufferSetInvalidateHandler(sbuf, invalidateHandler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferSetOutputPresentationTimeStamp func(sbuf CMSampleBufferRef, outputPresentationTimeStamp CMTime) int32
var _cMSampleBufferSetOutputPresentationTimeStampErr error

// TryCMSampleBufferSetOutputPresentationTimeStamp is like [CMSampleBufferSetOutputPresentationTimeStamp] but returns an error
// instead of panicking if CMSampleBufferSetOutputPresentationTimeStamp is unavailable at run time.
func TryCMSampleBufferSetOutputPresentationTimeStamp(sbuf CMSampleBufferRef, outputPresentationTimeStamp CMTime) (int32, error) {
	if _cMSampleBufferSetOutputPresentationTimeStamp == nil {
		return 0, symbolCallError("CMSampleBufferSetOutputPresentationTimeStamp", "10.7", _cMSampleBufferSetOutputPresentationTimeStampErr)
	}
	return _cMSampleBufferSetOutputPresentationTimeStamp(sbuf, outputPresentationTimeStamp), nil
}

// CMSampleBufferSetOutputPresentationTimeStamp sets an output presentation timestamp to use in place of a calculated value.
//
// It panics if CMSampleBufferSetOutputPresentationTimeStamp is unavailable at run time;
// use [TryCMSampleBufferSetOutputPresentationTimeStamp] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferSetOutputPresentationTimeStamp(_:newValue:)
func CMSampleBufferSetOutputPresentationTimeStamp(sbuf CMSampleBufferRef, outputPresentationTimeStamp CMTime) int32 {
	result, callErr := TryCMSampleBufferSetOutputPresentationTimeStamp(sbuf, outputPresentationTimeStamp)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSampleBufferTrackDataReadiness func(sbuf CMSampleBufferRef, sampleBufferToTrack CMSampleBufferRef) int32
var _cMSampleBufferTrackDataReadinessErr error

// TryCMSampleBufferTrackDataReadiness is like [CMSampleBufferTrackDataReadiness] but returns an error
// instead of panicking if CMSampleBufferTrackDataReadiness is unavailable at run time.
func TryCMSampleBufferTrackDataReadiness(sbuf CMSampleBufferRef, sampleBufferToTrack CMSampleBufferRef) (int32, error) {
	if _cMSampleBufferTrackDataReadiness == nil {
		return 0, symbolCallError("CMSampleBufferTrackDataReadiness", "10.7", _cMSampleBufferTrackDataReadinessErr)
	}
	return _cMSampleBufferTrackDataReadiness(sbuf, sampleBufferToTrack), nil
}

// CMSampleBufferTrackDataReadiness associates a sample buffer’s data readiness with that of another sample buffer.
//
// It panics if CMSampleBufferTrackDataReadiness is unavailable at run time;
// use [TryCMSampleBufferTrackDataReadiness] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSampleBufferTrackDataReadiness(_:sampleBufferToTrack:)
func CMSampleBufferTrackDataReadiness(sbuf CMSampleBufferRef, sampleBufferToTrack CMSampleBufferRef) int32 {
	result, callErr := TryCMSampleBufferTrackDataReadiness(sbuf, sampleBufferToTrack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSetAttachment func(target CMAttachmentBearerRef, key corefoundation.CFStringRef, value corefoundation.CFTypeRef, attachmentMode uint32)
var _cMSetAttachmentErr error

// TryCMSetAttachment is like [CMSetAttachment] but returns an error
// instead of panicking if CMSetAttachment is unavailable at run time.
func TryCMSetAttachment(target CMAttachmentBearerRef, key corefoundation.CFStringRef, value corefoundation.CFTypeRef, attachmentMode uint32) error {
	if _cMSetAttachment == nil {
		return symbolCallError("CMSetAttachment", "10.7", _cMSetAttachmentErr)
	}
	_cMSetAttachment(target, key, value, attachmentMode)
	return nil
}

// CMSetAttachment sets or adds an attachment to an attachment bearer object.
//
// It panics if CMSetAttachment is unavailable at run time;
// use [TryCMSetAttachment] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSetAttachment(_:key:value:attachmentMode:)
func CMSetAttachment(target CMAttachmentBearerRef, key corefoundation.CFStringRef, value corefoundation.CFTypeRef, attachmentMode uint32) {
	if callErr := TryCMSetAttachment(target, key, value, attachmentMode); callErr != nil {
		panic(callErr)
	}
}

var _cMSetAttachments func(target CMAttachmentBearerRef, theAttachments corefoundation.CFDictionaryRef, attachmentMode uint32)
var _cMSetAttachmentsErr error

// TryCMSetAttachments is like [CMSetAttachments] but returns an error
// instead of panicking if CMSetAttachments is unavailable at run time.
func TryCMSetAttachments(target CMAttachmentBearerRef, theAttachments corefoundation.CFDictionaryRef, attachmentMode uint32) error {
	if _cMSetAttachments == nil {
		return symbolCallError("CMSetAttachments", "10.7", _cMSetAttachmentsErr)
	}
	_cMSetAttachments(target, theAttachments, attachmentMode)
	return nil
}

// CMSetAttachments sets a dictionary of attachments on an attachment bearer object.
//
// It panics if CMSetAttachments is unavailable at run time;
// use [TryCMSetAttachments] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSetAttachments(_:attachments:attachmentMode:)
func CMSetAttachments(target CMAttachmentBearerRef, theAttachments corefoundation.CFDictionaryRef, attachmentMode uint32) {
	if callErr := TryCMSetAttachments(target, theAttachments, attachmentMode); callErr != nil {
		panic(callErr)
	}
}

var _cMSimpleQueueCreate func(allocator corefoundation.CFAllocatorRef, capacity int32, queueOut *CMSimpleQueueRef) int32
var _cMSimpleQueueCreateErr error

// TryCMSimpleQueueCreate is like [CMSimpleQueueCreate] but returns an error
// instead of panicking if CMSimpleQueueCreate is unavailable at run time.
func TryCMSimpleQueueCreate(allocator corefoundation.CFAllocatorRef, capacity int32, queueOut *CMSimpleQueueRef) (int32, error) {
	if _cMSimpleQueueCreate == nil {
		return 0, symbolCallError("CMSimpleQueueCreate", "10.7", _cMSimpleQueueCreateErr)
	}
	return _cMSimpleQueueCreate(allocator, capacity, queueOut), nil
}

// CMSimpleQueueCreate creates a queue that has the specified capacity.
//
// It panics if CMSimpleQueueCreate is unavailable at run time;
// use [TryCMSimpleQueueCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSimpleQueueCreate(allocator:capacity:queueOut:)
func CMSimpleQueueCreate(allocator corefoundation.CFAllocatorRef, capacity int32, queueOut *CMSimpleQueueRef) int32 {
	result, callErr := TryCMSimpleQueueCreate(allocator, capacity, queueOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSimpleQueueDequeue func(queue CMSimpleQueueRef) unsafe.Pointer
var _cMSimpleQueueDequeueErr error

// TryCMSimpleQueueDequeue is like [CMSimpleQueueDequeue] but returns an error
// instead of panicking if CMSimpleQueueDequeue is unavailable at run time.
func TryCMSimpleQueueDequeue(queue CMSimpleQueueRef) (unsafe.Pointer, error) {
	if _cMSimpleQueueDequeue == nil {
		return nil, symbolCallError("CMSimpleQueueDequeue", "10.7", _cMSimpleQueueDequeueErr)
	}
	return _cMSimpleQueueDequeue(queue), nil
}

// CMSimpleQueueDequeue dequeues an element from the queue.
//
// It panics if CMSimpleQueueDequeue is unavailable at run time;
// use [TryCMSimpleQueueDequeue] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSimpleQueueDequeue(_:)
func CMSimpleQueueDequeue(queue CMSimpleQueueRef) unsafe.Pointer {
	result, callErr := TryCMSimpleQueueDequeue(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSimpleQueueEnqueue func(queue CMSimpleQueueRef, element unsafe.Pointer) int32
var _cMSimpleQueueEnqueueErr error

// TryCMSimpleQueueEnqueue is like [CMSimpleQueueEnqueue] but returns an error
// instead of panicking if CMSimpleQueueEnqueue is unavailable at run time.
func TryCMSimpleQueueEnqueue(queue CMSimpleQueueRef, element unsafe.Pointer) (int32, error) {
	if _cMSimpleQueueEnqueue == nil {
		return 0, symbolCallError("CMSimpleQueueEnqueue", "10.7", _cMSimpleQueueEnqueueErr)
	}
	return _cMSimpleQueueEnqueue(queue, element), nil
}

// CMSimpleQueueEnqueue enqueues an element in the queue.
//
// It panics if CMSimpleQueueEnqueue is unavailable at run time;
// use [TryCMSimpleQueueEnqueue] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSimpleQueueEnqueue(_:element:)
func CMSimpleQueueEnqueue(queue CMSimpleQueueRef, element unsafe.Pointer) int32 {
	result, callErr := TryCMSimpleQueueEnqueue(queue, element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSimpleQueueGetCapacity func(queue CMSimpleQueueRef) int32
var _cMSimpleQueueGetCapacityErr error

// TryCMSimpleQueueGetCapacity is like [CMSimpleQueueGetCapacity] but returns an error
// instead of panicking if CMSimpleQueueGetCapacity is unavailable at run time.
func TryCMSimpleQueueGetCapacity(queue CMSimpleQueueRef) (int32, error) {
	if _cMSimpleQueueGetCapacity == nil {
		return 0, symbolCallError("CMSimpleQueueGetCapacity", "10.7", _cMSimpleQueueGetCapacityErr)
	}
	return _cMSimpleQueueGetCapacity(queue), nil
}

// CMSimpleQueueGetCapacity returns the number of elements that the queue can hold.
//
// It panics if CMSimpleQueueGetCapacity is unavailable at run time;
// use [TryCMSimpleQueueGetCapacity] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSimpleQueueGetCapacity(_:)
func CMSimpleQueueGetCapacity(queue CMSimpleQueueRef) int32 {
	result, callErr := TryCMSimpleQueueGetCapacity(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSimpleQueueGetCount func(queue CMSimpleQueueRef) int32
var _cMSimpleQueueGetCountErr error

// TryCMSimpleQueueGetCount is like [CMSimpleQueueGetCount] but returns an error
// instead of panicking if CMSimpleQueueGetCount is unavailable at run time.
func TryCMSimpleQueueGetCount(queue CMSimpleQueueRef) (int32, error) {
	if _cMSimpleQueueGetCount == nil {
		return 0, symbolCallError("CMSimpleQueueGetCount", "10.7", _cMSimpleQueueGetCountErr)
	}
	return _cMSimpleQueueGetCount(queue), nil
}

// CMSimpleQueueGetCount returns the number of elements currently in the queue.
//
// It panics if CMSimpleQueueGetCount is unavailable at run time;
// use [TryCMSimpleQueueGetCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSimpleQueueGetCount(_:)
func CMSimpleQueueGetCount(queue CMSimpleQueueRef) int32 {
	result, callErr := TryCMSimpleQueueGetCount(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSimpleQueueGetHead func(queue CMSimpleQueueRef) unsafe.Pointer
var _cMSimpleQueueGetHeadErr error

// TryCMSimpleQueueGetHead is like [CMSimpleQueueGetHead] but returns an error
// instead of panicking if CMSimpleQueueGetHead is unavailable at run time.
func TryCMSimpleQueueGetHead(queue CMSimpleQueueRef) (unsafe.Pointer, error) {
	if _cMSimpleQueueGetHead == nil {
		return nil, symbolCallError("CMSimpleQueueGetHead", "10.7", _cMSimpleQueueGetHeadErr)
	}
	return _cMSimpleQueueGetHead(queue), nil
}

// CMSimpleQueueGetHead returns the element at the head of the queue.
//
// It panics if CMSimpleQueueGetHead is unavailable at run time;
// use [TryCMSimpleQueueGetHead] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSimpleQueueGetHead(_:)
func CMSimpleQueueGetHead(queue CMSimpleQueueRef) unsafe.Pointer {
	result, callErr := TryCMSimpleQueueGetHead(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSimpleQueueGetTypeID func() uint
var _cMSimpleQueueGetTypeIDErr error

// TryCMSimpleQueueGetTypeID is like [CMSimpleQueueGetTypeID] but returns an error
// instead of panicking if CMSimpleQueueGetTypeID is unavailable at run time.
func TryCMSimpleQueueGetTypeID() (uint, error) {
	if _cMSimpleQueueGetTypeID == nil {
		return 0, symbolCallError("CMSimpleQueueGetTypeID", "10.7", _cMSimpleQueueGetTypeIDErr)
	}
	return _cMSimpleQueueGetTypeID(), nil
}

// CMSimpleQueueGetTypeID returns the type identifier of sample buffer objects.
//
// It panics if CMSimpleQueueGetTypeID is unavailable at run time;
// use [TryCMSimpleQueueGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSimpleQueueGetTypeID()
func CMSimpleQueueGetTypeID() uint {
	result, callErr := TryCMSimpleQueueGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSimpleQueueReset func(queue CMSimpleQueueRef) int32
var _cMSimpleQueueResetErr error

// TryCMSimpleQueueReset is like [CMSimpleQueueReset] but returns an error
// instead of panicking if CMSimpleQueueReset is unavailable at run time.
func TryCMSimpleQueueReset(queue CMSimpleQueueRef) (int32, error) {
	if _cMSimpleQueueReset == nil {
		return 0, symbolCallError("CMSimpleQueueReset", "10.7", _cMSimpleQueueResetErr)
	}
	return _cMSimpleQueueReset(queue), nil
}

// CMSimpleQueueReset resets the queue.
//
// It panics if CMSimpleQueueReset is unavailable at run time;
// use [TryCMSimpleQueueReset] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSimpleQueueReset(_:)
func CMSimpleQueueReset(queue CMSimpleQueueRef) int32 {
	result, callErr := TryCMSimpleQueueReset(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSwapBigEndianClosedCaptionDescriptionToHost func(closedCaptionDescriptionData *byte, closedCaptionDescriptionSize uintptr) int32
var _cMSwapBigEndianClosedCaptionDescriptionToHostErr error

// TryCMSwapBigEndianClosedCaptionDescriptionToHost is like [CMSwapBigEndianClosedCaptionDescriptionToHost] but returns an error
// instead of panicking if CMSwapBigEndianClosedCaptionDescriptionToHost is unavailable at run time.
func TryCMSwapBigEndianClosedCaptionDescriptionToHost(closedCaptionDescriptionData []byte, closedCaptionDescriptionSize uintptr) (int32, error) {
	if _cMSwapBigEndianClosedCaptionDescriptionToHost == nil {
		return 0, symbolCallError("CMSwapBigEndianClosedCaptionDescriptionToHost", "10.10", _cMSwapBigEndianClosedCaptionDescriptionToHostErr)
	}
	return _cMSwapBigEndianClosedCaptionDescriptionToHost(unsafe.SliceData(closedCaptionDescriptionData), closedCaptionDescriptionSize), nil
}

// CMSwapBigEndianClosedCaptionDescriptionToHost converts a closed caption description structure from big-endian to host-endian, in place.
//
// It panics if CMSwapBigEndianClosedCaptionDescriptionToHost is unavailable at run time;
// use [TryCMSwapBigEndianClosedCaptionDescriptionToHost] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSwapBigEndianClosedCaptionDescriptionToHost(_:_:)
func CMSwapBigEndianClosedCaptionDescriptionToHost(closedCaptionDescriptionData []byte, closedCaptionDescriptionSize uintptr) int32 {
	result, callErr := TryCMSwapBigEndianClosedCaptionDescriptionToHost(closedCaptionDescriptionData, closedCaptionDescriptionSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSwapBigEndianImageDescriptionToHost func(imageDescriptionData *byte, imageDescriptionSize uintptr) int32
var _cMSwapBigEndianImageDescriptionToHostErr error

// TryCMSwapBigEndianImageDescriptionToHost is like [CMSwapBigEndianImageDescriptionToHost] but returns an error
// instead of panicking if CMSwapBigEndianImageDescriptionToHost is unavailable at run time.
func TryCMSwapBigEndianImageDescriptionToHost(imageDescriptionData []byte, imageDescriptionSize uintptr) (int32, error) {
	if _cMSwapBigEndianImageDescriptionToHost == nil {
		return 0, symbolCallError("CMSwapBigEndianImageDescriptionToHost", "10.10", _cMSwapBigEndianImageDescriptionToHostErr)
	}
	return _cMSwapBigEndianImageDescriptionToHost(unsafe.SliceData(imageDescriptionData), imageDescriptionSize), nil
}

// CMSwapBigEndianImageDescriptionToHost converts an image description data structure from big-endian to host-endian, in place.
//
// It panics if CMSwapBigEndianImageDescriptionToHost is unavailable at run time;
// use [TryCMSwapBigEndianImageDescriptionToHost] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSwapBigEndianImageDescriptionToHost(_:_:)
func CMSwapBigEndianImageDescriptionToHost(imageDescriptionData []byte, imageDescriptionSize uintptr) int32 {
	result, callErr := TryCMSwapBigEndianImageDescriptionToHost(imageDescriptionData, imageDescriptionSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSwapBigEndianMetadataDescriptionToHost func(metadataDescriptionData *byte, metadataDescriptionSize uintptr) int32
var _cMSwapBigEndianMetadataDescriptionToHostErr error

// TryCMSwapBigEndianMetadataDescriptionToHost is like [CMSwapBigEndianMetadataDescriptionToHost] but returns an error
// instead of panicking if CMSwapBigEndianMetadataDescriptionToHost is unavailable at run time.
func TryCMSwapBigEndianMetadataDescriptionToHost(metadataDescriptionData []byte, metadataDescriptionSize uintptr) (int32, error) {
	if _cMSwapBigEndianMetadataDescriptionToHost == nil {
		return 0, symbolCallError("CMSwapBigEndianMetadataDescriptionToHost", "10.10", _cMSwapBigEndianMetadataDescriptionToHostErr)
	}
	return _cMSwapBigEndianMetadataDescriptionToHost(unsafe.SliceData(metadataDescriptionData), metadataDescriptionSize), nil
}

// CMSwapBigEndianMetadataDescriptionToHost converts a metadata description data structure from big-endian to host-endian, in place.
//
// It panics if CMSwapBigEndianMetadataDescriptionToHost is unavailable at run time;
// use [TryCMSwapBigEndianMetadataDescriptionToHost] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSwapBigEndianMetadataDescriptionToHost(_:_:)
func CMSwapBigEndianMetadataDescriptionToHost(metadataDescriptionData []byte, metadataDescriptionSize uintptr) int32 {
	result, callErr := TryCMSwapBigEndianMetadataDescriptionToHost(metadataDescriptionData, metadataDescriptionSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSwapBigEndianSoundDescriptionToHost func(soundDescriptionData *byte, soundDescriptionSize uintptr) int32
var _cMSwapBigEndianSoundDescriptionToHostErr error

// TryCMSwapBigEndianSoundDescriptionToHost is like [CMSwapBigEndianSoundDescriptionToHost] but returns an error
// instead of panicking if CMSwapBigEndianSoundDescriptionToHost is unavailable at run time.
func TryCMSwapBigEndianSoundDescriptionToHost(soundDescriptionData []byte, soundDescriptionSize uintptr) (int32, error) {
	if _cMSwapBigEndianSoundDescriptionToHost == nil {
		return 0, symbolCallError("CMSwapBigEndianSoundDescriptionToHost", "10.10", _cMSwapBigEndianSoundDescriptionToHostErr)
	}
	return _cMSwapBigEndianSoundDescriptionToHost(unsafe.SliceData(soundDescriptionData), soundDescriptionSize), nil
}

// CMSwapBigEndianSoundDescriptionToHost converts a sound description data structure from big-endian to host-endian, in place.
//
// It panics if CMSwapBigEndianSoundDescriptionToHost is unavailable at run time;
// use [TryCMSwapBigEndianSoundDescriptionToHost] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSwapBigEndianSoundDescriptionToHost(_:_:)
func CMSwapBigEndianSoundDescriptionToHost(soundDescriptionData []byte, soundDescriptionSize uintptr) int32 {
	result, callErr := TryCMSwapBigEndianSoundDescriptionToHost(soundDescriptionData, soundDescriptionSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSwapBigEndianTextDescriptionToHost func(textDescriptionData *byte, textDescriptionSize uintptr) int32
var _cMSwapBigEndianTextDescriptionToHostErr error

// TryCMSwapBigEndianTextDescriptionToHost is like [CMSwapBigEndianTextDescriptionToHost] but returns an error
// instead of panicking if CMSwapBigEndianTextDescriptionToHost is unavailable at run time.
func TryCMSwapBigEndianTextDescriptionToHost(textDescriptionData []byte, textDescriptionSize uintptr) (int32, error) {
	if _cMSwapBigEndianTextDescriptionToHost == nil {
		return 0, symbolCallError("CMSwapBigEndianTextDescriptionToHost", "10.10", _cMSwapBigEndianTextDescriptionToHostErr)
	}
	return _cMSwapBigEndianTextDescriptionToHost(unsafe.SliceData(textDescriptionData), textDescriptionSize), nil
}

// CMSwapBigEndianTextDescriptionToHost converts a text description structure from big-endian to host-endian, in place.
//
// It panics if CMSwapBigEndianTextDescriptionToHost is unavailable at run time;
// use [TryCMSwapBigEndianTextDescriptionToHost] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSwapBigEndianTextDescriptionToHost(_:_:)
func CMSwapBigEndianTextDescriptionToHost(textDescriptionData []byte, textDescriptionSize uintptr) int32 {
	result, callErr := TryCMSwapBigEndianTextDescriptionToHost(textDescriptionData, textDescriptionSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSwapBigEndianTimeCodeDescriptionToHost func(timeCodeDescriptionData *byte, timeCodeDescriptionSize uintptr) int32
var _cMSwapBigEndianTimeCodeDescriptionToHostErr error

// TryCMSwapBigEndianTimeCodeDescriptionToHost is like [CMSwapBigEndianTimeCodeDescriptionToHost] but returns an error
// instead of panicking if CMSwapBigEndianTimeCodeDescriptionToHost is unavailable at run time.
func TryCMSwapBigEndianTimeCodeDescriptionToHost(timeCodeDescriptionData []byte, timeCodeDescriptionSize uintptr) (int32, error) {
	if _cMSwapBigEndianTimeCodeDescriptionToHost == nil {
		return 0, symbolCallError("CMSwapBigEndianTimeCodeDescriptionToHost", "10.10", _cMSwapBigEndianTimeCodeDescriptionToHostErr)
	}
	return _cMSwapBigEndianTimeCodeDescriptionToHost(unsafe.SliceData(timeCodeDescriptionData), timeCodeDescriptionSize), nil
}

// CMSwapBigEndianTimeCodeDescriptionToHost converts a time code description data structure from big-endian to host-endian, in place.
//
// It panics if CMSwapBigEndianTimeCodeDescriptionToHost is unavailable at run time;
// use [TryCMSwapBigEndianTimeCodeDescriptionToHost] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSwapBigEndianTimeCodeDescriptionToHost(_:_:)
func CMSwapBigEndianTimeCodeDescriptionToHost(timeCodeDescriptionData []byte, timeCodeDescriptionSize uintptr) int32 {
	result, callErr := TryCMSwapBigEndianTimeCodeDescriptionToHost(timeCodeDescriptionData, timeCodeDescriptionSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSwapHostEndianClosedCaptionDescriptionToBig func(closedCaptionDescriptionData *byte, closedCaptionDescriptionSize uintptr) int32
var _cMSwapHostEndianClosedCaptionDescriptionToBigErr error

// TryCMSwapHostEndianClosedCaptionDescriptionToBig is like [CMSwapHostEndianClosedCaptionDescriptionToBig] but returns an error
// instead of panicking if CMSwapHostEndianClosedCaptionDescriptionToBig is unavailable at run time.
func TryCMSwapHostEndianClosedCaptionDescriptionToBig(closedCaptionDescriptionData []byte, closedCaptionDescriptionSize uintptr) (int32, error) {
	if _cMSwapHostEndianClosedCaptionDescriptionToBig == nil {
		return 0, symbolCallError("CMSwapHostEndianClosedCaptionDescriptionToBig", "10.10", _cMSwapHostEndianClosedCaptionDescriptionToBigErr)
	}
	return _cMSwapHostEndianClosedCaptionDescriptionToBig(unsafe.SliceData(closedCaptionDescriptionData), closedCaptionDescriptionSize), nil
}

// CMSwapHostEndianClosedCaptionDescriptionToBig converts a closed caption description structure from host-endian to big-endian, in place.
//
// It panics if CMSwapHostEndianClosedCaptionDescriptionToBig is unavailable at run time;
// use [TryCMSwapHostEndianClosedCaptionDescriptionToBig] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSwapHostEndianClosedCaptionDescriptionToBig(_:_:)
func CMSwapHostEndianClosedCaptionDescriptionToBig(closedCaptionDescriptionData []byte, closedCaptionDescriptionSize uintptr) int32 {
	result, callErr := TryCMSwapHostEndianClosedCaptionDescriptionToBig(closedCaptionDescriptionData, closedCaptionDescriptionSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSwapHostEndianImageDescriptionToBig func(imageDescriptionData *byte, imageDescriptionSize uintptr) int32
var _cMSwapHostEndianImageDescriptionToBigErr error

// TryCMSwapHostEndianImageDescriptionToBig is like [CMSwapHostEndianImageDescriptionToBig] but returns an error
// instead of panicking if CMSwapHostEndianImageDescriptionToBig is unavailable at run time.
func TryCMSwapHostEndianImageDescriptionToBig(imageDescriptionData []byte, imageDescriptionSize uintptr) (int32, error) {
	if _cMSwapHostEndianImageDescriptionToBig == nil {
		return 0, symbolCallError("CMSwapHostEndianImageDescriptionToBig", "10.10", _cMSwapHostEndianImageDescriptionToBigErr)
	}
	return _cMSwapHostEndianImageDescriptionToBig(unsafe.SliceData(imageDescriptionData), imageDescriptionSize), nil
}

// CMSwapHostEndianImageDescriptionToBig converts an image description data structure from host-endian to big-endian, in place.
//
// It panics if CMSwapHostEndianImageDescriptionToBig is unavailable at run time;
// use [TryCMSwapHostEndianImageDescriptionToBig] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSwapHostEndianImageDescriptionToBig(_:_:)
func CMSwapHostEndianImageDescriptionToBig(imageDescriptionData []byte, imageDescriptionSize uintptr) int32 {
	result, callErr := TryCMSwapHostEndianImageDescriptionToBig(imageDescriptionData, imageDescriptionSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSwapHostEndianMetadataDescriptionToBig func(metadataDescriptionData *byte, metadataDescriptionSize uintptr) int32
var _cMSwapHostEndianMetadataDescriptionToBigErr error

// TryCMSwapHostEndianMetadataDescriptionToBig is like [CMSwapHostEndianMetadataDescriptionToBig] but returns an error
// instead of panicking if CMSwapHostEndianMetadataDescriptionToBig is unavailable at run time.
func TryCMSwapHostEndianMetadataDescriptionToBig(metadataDescriptionData []byte, metadataDescriptionSize uintptr) (int32, error) {
	if _cMSwapHostEndianMetadataDescriptionToBig == nil {
		return 0, symbolCallError("CMSwapHostEndianMetadataDescriptionToBig", "10.10", _cMSwapHostEndianMetadataDescriptionToBigErr)
	}
	return _cMSwapHostEndianMetadataDescriptionToBig(unsafe.SliceData(metadataDescriptionData), metadataDescriptionSize), nil
}

// CMSwapHostEndianMetadataDescriptionToBig converts a metadata description data structure from host-endian to big-endian, in place.
//
// It panics if CMSwapHostEndianMetadataDescriptionToBig is unavailable at run time;
// use [TryCMSwapHostEndianMetadataDescriptionToBig] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSwapHostEndianMetadataDescriptionToBig(_:_:)
func CMSwapHostEndianMetadataDescriptionToBig(metadataDescriptionData []byte, metadataDescriptionSize uintptr) int32 {
	result, callErr := TryCMSwapHostEndianMetadataDescriptionToBig(metadataDescriptionData, metadataDescriptionSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSwapHostEndianSoundDescriptionToBig func(soundDescriptionData *byte, soundDescriptionSize uintptr) int32
var _cMSwapHostEndianSoundDescriptionToBigErr error

// TryCMSwapHostEndianSoundDescriptionToBig is like [CMSwapHostEndianSoundDescriptionToBig] but returns an error
// instead of panicking if CMSwapHostEndianSoundDescriptionToBig is unavailable at run time.
func TryCMSwapHostEndianSoundDescriptionToBig(soundDescriptionData []byte, soundDescriptionSize uintptr) (int32, error) {
	if _cMSwapHostEndianSoundDescriptionToBig == nil {
		return 0, symbolCallError("CMSwapHostEndianSoundDescriptionToBig", "10.10", _cMSwapHostEndianSoundDescriptionToBigErr)
	}
	return _cMSwapHostEndianSoundDescriptionToBig(unsafe.SliceData(soundDescriptionData), soundDescriptionSize), nil
}

// CMSwapHostEndianSoundDescriptionToBig converts a sound description data structure from host-endian to big-endian, in place.
//
// It panics if CMSwapHostEndianSoundDescriptionToBig is unavailable at run time;
// use [TryCMSwapHostEndianSoundDescriptionToBig] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSwapHostEndianSoundDescriptionToBig(_:_:)
func CMSwapHostEndianSoundDescriptionToBig(soundDescriptionData []byte, soundDescriptionSize uintptr) int32 {
	result, callErr := TryCMSwapHostEndianSoundDescriptionToBig(soundDescriptionData, soundDescriptionSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSwapHostEndianTextDescriptionToBig func(textDescriptionData *byte, textDescriptionSize uintptr) int32
var _cMSwapHostEndianTextDescriptionToBigErr error

// TryCMSwapHostEndianTextDescriptionToBig is like [CMSwapHostEndianTextDescriptionToBig] but returns an error
// instead of panicking if CMSwapHostEndianTextDescriptionToBig is unavailable at run time.
func TryCMSwapHostEndianTextDescriptionToBig(textDescriptionData []byte, textDescriptionSize uintptr) (int32, error) {
	if _cMSwapHostEndianTextDescriptionToBig == nil {
		return 0, symbolCallError("CMSwapHostEndianTextDescriptionToBig", "10.10", _cMSwapHostEndianTextDescriptionToBigErr)
	}
	return _cMSwapHostEndianTextDescriptionToBig(unsafe.SliceData(textDescriptionData), textDescriptionSize), nil
}

// CMSwapHostEndianTextDescriptionToBig converts a text description structure from host-endian to big-endian, in place.
//
// It panics if CMSwapHostEndianTextDescriptionToBig is unavailable at run time;
// use [TryCMSwapHostEndianTextDescriptionToBig] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSwapHostEndianTextDescriptionToBig(_:_:)
func CMSwapHostEndianTextDescriptionToBig(textDescriptionData []byte, textDescriptionSize uintptr) int32 {
	result, callErr := TryCMSwapHostEndianTextDescriptionToBig(textDescriptionData, textDescriptionSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSwapHostEndianTimeCodeDescriptionToBig func(timeCodeDescriptionData *byte, timeCodeDescriptionSize uintptr) int32
var _cMSwapHostEndianTimeCodeDescriptionToBigErr error

// TryCMSwapHostEndianTimeCodeDescriptionToBig is like [CMSwapHostEndianTimeCodeDescriptionToBig] but returns an error
// instead of panicking if CMSwapHostEndianTimeCodeDescriptionToBig is unavailable at run time.
func TryCMSwapHostEndianTimeCodeDescriptionToBig(timeCodeDescriptionData []byte, timeCodeDescriptionSize uintptr) (int32, error) {
	if _cMSwapHostEndianTimeCodeDescriptionToBig == nil {
		return 0, symbolCallError("CMSwapHostEndianTimeCodeDescriptionToBig", "10.10", _cMSwapHostEndianTimeCodeDescriptionToBigErr)
	}
	return _cMSwapHostEndianTimeCodeDescriptionToBig(unsafe.SliceData(timeCodeDescriptionData), timeCodeDescriptionSize), nil
}

// CMSwapHostEndianTimeCodeDescriptionToBig converts a time code description data structure from host-endian to big-endian, in place.
//
// It panics if CMSwapHostEndianTimeCodeDescriptionToBig is unavailable at run time;
// use [TryCMSwapHostEndianTimeCodeDescriptionToBig] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSwapHostEndianTimeCodeDescriptionToBig(_:_:)
func CMSwapHostEndianTimeCodeDescriptionToBig(timeCodeDescriptionData []byte, timeCodeDescriptionSize uintptr) int32 {
	result, callErr := TryCMSwapHostEndianTimeCodeDescriptionToBig(timeCodeDescriptionData, timeCodeDescriptionSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSyncConvertTime func(time CMTime, fromClockOrTimebase CMClockOrTimebaseRef, toClockOrTimebase CMClockOrTimebaseRef) CMTime
var _cMSyncConvertTimeErr error

// TryCMSyncConvertTime is like [CMSyncConvertTime] but returns an error
// instead of panicking if CMSyncConvertTime is unavailable at run time.
func TryCMSyncConvertTime(time CMTime, fromClockOrTimebase CMClockOrTimebaseRef, toClockOrTimebase CMClockOrTimebaseRef) (CMTime, error) {
	if _cMSyncConvertTime == nil {
		return CMTime{}, symbolCallError("CMSyncConvertTime", "10.8", _cMSyncConvertTimeErr)
	}
	return _cMSyncConvertTime(time, fromClockOrTimebase, toClockOrTimebase), nil
}

// CMSyncConvertTime converts a time from one timebase or clock to another timebase or clock.
//
// It panics if CMSyncConvertTime is unavailable at run time;
// use [TryCMSyncConvertTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSyncConvertTime(_:from:to:)
func CMSyncConvertTime(time CMTime, fromClockOrTimebase CMClockOrTimebaseRef, toClockOrTimebase CMClockOrTimebaseRef) CMTime {
	result, callErr := TryCMSyncConvertTime(time, fromClockOrTimebase, toClockOrTimebase)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSyncGetRelativeRate func(ofClockOrTimebase CMClockOrTimebaseRef, relativeToClockOrTimebase CMClockOrTimebaseRef) float64
var _cMSyncGetRelativeRateErr error

// TryCMSyncGetRelativeRate is like [CMSyncGetRelativeRate] but returns an error
// instead of panicking if CMSyncGetRelativeRate is unavailable at run time.
func TryCMSyncGetRelativeRate(ofClockOrTimebase CMClockOrTimebaseRef, relativeToClockOrTimebase CMClockOrTimebaseRef) (float64, error) {
	if _cMSyncGetRelativeRate == nil {
		return 0.0, symbolCallError("CMSyncGetRelativeRate", "10.8", _cMSyncGetRelativeRateErr)
	}
	return _cMSyncGetRelativeRate(ofClockOrTimebase, relativeToClockOrTimebase), nil
}

// CMSyncGetRelativeRate returns the relative rate of one timebase or clock relative to another timebase or clock.
//
// It panics if CMSyncGetRelativeRate is unavailable at run time;
// use [TryCMSyncGetRelativeRate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSyncGetRelativeRate(_:relativeTo:)
func CMSyncGetRelativeRate(ofClockOrTimebase CMClockOrTimebaseRef, relativeToClockOrTimebase CMClockOrTimebaseRef) float64 {
	result, callErr := TryCMSyncGetRelativeRate(ofClockOrTimebase, relativeToClockOrTimebase)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSyncGetRelativeRateAndAnchorTime func(ofClockOrTimebase CMClockOrTimebaseRef, relativeToClockOrTimebase CMClockOrTimebaseRef, outRelativeRate *float64, outOfClockOrTimebaseAnchorTime *CMTime, outRelativeToClockOrTimebaseAnchorTime *CMTime) int32
var _cMSyncGetRelativeRateAndAnchorTimeErr error

// TryCMSyncGetRelativeRateAndAnchorTime is like [CMSyncGetRelativeRateAndAnchorTime] but returns an error
// instead of panicking if CMSyncGetRelativeRateAndAnchorTime is unavailable at run time.
func TryCMSyncGetRelativeRateAndAnchorTime(ofClockOrTimebase CMClockOrTimebaseRef, relativeToClockOrTimebase CMClockOrTimebaseRef, outRelativeRate *float64, outOfClockOrTimebaseAnchorTime *CMTime, outRelativeToClockOrTimebaseAnchorTime *CMTime) (int32, error) {
	if _cMSyncGetRelativeRateAndAnchorTime == nil {
		return 0, symbolCallError("CMSyncGetRelativeRateAndAnchorTime", "10.8", _cMSyncGetRelativeRateAndAnchorTimeErr)
	}
	return _cMSyncGetRelativeRateAndAnchorTime(ofClockOrTimebase, relativeToClockOrTimebase, outRelativeRate, outOfClockOrTimebaseAnchorTime, outRelativeToClockOrTimebaseAnchorTime), nil
}

// CMSyncGetRelativeRateAndAnchorTime returns the relative rate of one timebase or clock relative to another timebase or clock and the times of each timebase or clock at which the relative rate went into effect.
//
// It panics if CMSyncGetRelativeRateAndAnchorTime is unavailable at run time;
// use [TryCMSyncGetRelativeRateAndAnchorTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSyncGetRelativeRateAndAnchorTime(_:relativeTo:relativeRateOut:anchorTimeOut:relativeToAnchorTimeOut:)
func CMSyncGetRelativeRateAndAnchorTime(ofClockOrTimebase CMClockOrTimebaseRef, relativeToClockOrTimebase CMClockOrTimebaseRef, outRelativeRate *float64, outOfClockOrTimebaseAnchorTime *CMTime, outRelativeToClockOrTimebaseAnchorTime *CMTime) int32 {
	result, callErr := TryCMSyncGetRelativeRateAndAnchorTime(ofClockOrTimebase, relativeToClockOrTimebase, outRelativeRate, outOfClockOrTimebaseAnchorTime, outRelativeToClockOrTimebaseAnchorTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSyncGetTime func(clockOrTimebase CMClockOrTimebaseRef) CMTime
var _cMSyncGetTimeErr error

// TryCMSyncGetTime is like [CMSyncGetTime] but returns an error
// instead of panicking if CMSyncGetTime is unavailable at run time.
func TryCMSyncGetTime(clockOrTimebase CMClockOrTimebaseRef) (CMTime, error) {
	if _cMSyncGetTime == nil {
		return CMTime{}, symbolCallError("CMSyncGetTime", "10.8", _cMSyncGetTimeErr)
	}
	return _cMSyncGetTime(clockOrTimebase), nil
}

// CMSyncGetTime returns the time from a clock or timebase.
//
// It panics if CMSyncGetTime is unavailable at run time;
// use [TryCMSyncGetTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSyncGetTime(_:)
func CMSyncGetTime(clockOrTimebase CMClockOrTimebaseRef) CMTime {
	result, callErr := TryCMSyncGetTime(clockOrTimebase)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMSyncMightDrift func(clockOrTimebase1 CMClockOrTimebaseRef, clockOrTimebase2 CMClockOrTimebaseRef) bool
var _cMSyncMightDriftErr error

// TryCMSyncMightDrift is like [CMSyncMightDrift] but returns an error
// instead of panicking if CMSyncMightDrift is unavailable at run time.
func TryCMSyncMightDrift(clockOrTimebase1 CMClockOrTimebaseRef, clockOrTimebase2 CMClockOrTimebaseRef) (bool, error) {
	if _cMSyncMightDrift == nil {
		return false, symbolCallError("CMSyncMightDrift", "10.8", _cMSyncMightDriftErr)
	}
	return _cMSyncMightDrift(clockOrTimebase1, clockOrTimebase2), nil
}

// CMSyncMightDrift returns a Boolean value that indicates whether it’s possible for one timebase or clock to drift relative to the other.
//
// It panics if CMSyncMightDrift is unavailable at run time;
// use [TryCMSyncMightDrift] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMSyncMightDrift(_:_:)
func CMSyncMightDrift(clockOrTimebase1 CMClockOrTimebaseRef, clockOrTimebase2 CMClockOrTimebaseRef) bool {
	result, callErr := TryCMSyncMightDrift(clockOrTimebase1, clockOrTimebase2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionAddTag func(tagCollection CMMutableTagCollectionRef, tagToAdd CMTag) int32
var _cMTagCollectionAddTagErr error

// TryCMTagCollectionAddTag is like [CMTagCollectionAddTag] but returns an error
// instead of panicking if CMTagCollectionAddTag is unavailable at run time.
func TryCMTagCollectionAddTag(tagCollection CMMutableTagCollectionRef, tagToAdd CMTag) (int32, error) {
	if _cMTagCollectionAddTag == nil {
		return 0, symbolCallError("CMTagCollectionAddTag", "14.0", _cMTagCollectionAddTagErr)
	}
	return _cMTagCollectionAddTag(tagCollection, tagToAdd), nil
}

// CMTagCollectionAddTag adds a new tag to an existing collection.
//
// It panics if CMTagCollectionAddTag is unavailable at run time;
// use [TryCMTagCollectionAddTag] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionAddTag
func CMTagCollectionAddTag(tagCollection CMMutableTagCollectionRef, tagToAdd CMTag) int32 {
	result, callErr := TryCMTagCollectionAddTag(tagCollection, tagToAdd)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionAddTagsFromArray func(tagCollection CMMutableTagCollectionRef, tags *CMTag, tagCount CMItemCount) int32
var _cMTagCollectionAddTagsFromArrayErr error

// TryCMTagCollectionAddTagsFromArray is like [CMTagCollectionAddTagsFromArray] but returns an error
// instead of panicking if CMTagCollectionAddTagsFromArray is unavailable at run time.
func TryCMTagCollectionAddTagsFromArray(tagCollection CMMutableTagCollectionRef, tags *CMTag, tagCount CMItemCount) (int32, error) {
	if _cMTagCollectionAddTagsFromArray == nil {
		return 0, symbolCallError("CMTagCollectionAddTagsFromArray", "14.0", _cMTagCollectionAddTagsFromArrayErr)
	}
	return _cMTagCollectionAddTagsFromArray(tagCollection, tags, tagCount), nil
}

// CMTagCollectionAddTagsFromArray adds the tags contained in a C-style array to a tag collection.
//
// It panics if CMTagCollectionAddTagsFromArray is unavailable at run time;
// use [TryCMTagCollectionAddTagsFromArray] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionAddTagsFromArray
func CMTagCollectionAddTagsFromArray(tagCollection CMMutableTagCollectionRef, tags *CMTag, tagCount CMItemCount) int32 {
	result, callErr := TryCMTagCollectionAddTagsFromArray(tagCollection, tags, tagCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionAddTagsFromCollection func(tagCollection CMMutableTagCollectionRef, collectionWithTagsToAdd CMTagCollectionRef) int32
var _cMTagCollectionAddTagsFromCollectionErr error

// TryCMTagCollectionAddTagsFromCollection is like [CMTagCollectionAddTagsFromCollection] but returns an error
// instead of panicking if CMTagCollectionAddTagsFromCollection is unavailable at run time.
func TryCMTagCollectionAddTagsFromCollection(tagCollection CMMutableTagCollectionRef, collectionWithTagsToAdd CMTagCollectionRef) (int32, error) {
	if _cMTagCollectionAddTagsFromCollection == nil {
		return 0, symbolCallError("CMTagCollectionAddTagsFromCollection", "14.0", _cMTagCollectionAddTagsFromCollectionErr)
	}
	return _cMTagCollectionAddTagsFromCollection(tagCollection, collectionWithTagsToAdd), nil
}

// CMTagCollectionAddTagsFromCollection add the tags contained in one collection to another.
//
// It panics if CMTagCollectionAddTagsFromCollection is unavailable at run time;
// use [TryCMTagCollectionAddTagsFromCollection] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionAddTagsFromCollection
func CMTagCollectionAddTagsFromCollection(tagCollection CMMutableTagCollectionRef, collectionWithTagsToAdd CMTagCollectionRef) int32 {
	result, callErr := TryCMTagCollectionAddTagsFromCollection(tagCollection, collectionWithTagsToAdd)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionApply func(tagCollection CMTagCollectionRef, applier CMTagCollectionApplierFunction, context unsafe.Pointer)
var _cMTagCollectionApplyErr error

// TryCMTagCollectionApply is like [CMTagCollectionApply] but returns an error
// instead of panicking if CMTagCollectionApply is unavailable at run time.
func TryCMTagCollectionApply(tagCollection CMTagCollectionRef, applier CMTagCollectionApplierFunction, context unsafe.Pointer) error {
	if _cMTagCollectionApply == nil {
		return symbolCallError("CMTagCollectionApply", "14.0", _cMTagCollectionApplyErr)
	}
	_cMTagCollectionApply(tagCollection, applier, context)
	return nil
}

// CMTagCollectionApply applies a function to all tags in a collection.
//
// It panics if CMTagCollectionApply is unavailable at run time;
// use [TryCMTagCollectionApply] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionApply
func CMTagCollectionApply(tagCollection CMTagCollectionRef, applier CMTagCollectionApplierFunction, context unsafe.Pointer) {
	if callErr := TryCMTagCollectionApply(tagCollection, applier, context); callErr != nil {
		panic(callErr)
	}
}

var _cMTagCollectionApplyUntil func(tagCollection CMTagCollectionRef, applier CMTagCollectionTagFilterFunction, context unsafe.Pointer) CMTag
var _cMTagCollectionApplyUntilErr error

// TryCMTagCollectionApplyUntil is like [CMTagCollectionApplyUntil] but returns an error
// instead of panicking if CMTagCollectionApplyUntil is unavailable at run time.
func TryCMTagCollectionApplyUntil(tagCollection CMTagCollectionRef, applier CMTagCollectionTagFilterFunction, context unsafe.Pointer) (CMTag, error) {
	if _cMTagCollectionApplyUntil == nil {
		return CMTag{}, symbolCallError("CMTagCollectionApplyUntil", "14.0", _cMTagCollectionApplyUntilErr)
	}
	return _cMTagCollectionApplyUntil(tagCollection, applier, context), nil
}

// CMTagCollectionApplyUntil applies a Boolean function to tags in a collection, stopping when it returns true.
//
// It panics if CMTagCollectionApplyUntil is unavailable at run time;
// use [TryCMTagCollectionApplyUntil] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionApplyUntil
func CMTagCollectionApplyUntil(tagCollection CMTagCollectionRef, applier CMTagCollectionTagFilterFunction, context unsafe.Pointer) CMTag {
	result, callErr := TryCMTagCollectionApplyUntil(tagCollection, applier, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionContainsCategory func(tagCollection CMTagCollectionRef, category CMTagCategory) bool
var _cMTagCollectionContainsCategoryErr error

// TryCMTagCollectionContainsCategory is like [CMTagCollectionContainsCategory] but returns an error
// instead of panicking if CMTagCollectionContainsCategory is unavailable at run time.
func TryCMTagCollectionContainsCategory(tagCollection CMTagCollectionRef, category CMTagCategory) (bool, error) {
	if _cMTagCollectionContainsCategory == nil {
		return false, symbolCallError("CMTagCollectionContainsCategory", "14.0", _cMTagCollectionContainsCategoryErr)
	}
	return _cMTagCollectionContainsCategory(tagCollection, category), nil
}

// CMTagCollectionContainsCategory determines if a tag collection contains tags for a given category.
//
// It panics if CMTagCollectionContainsCategory is unavailable at run time;
// use [TryCMTagCollectionContainsCategory] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionContainsCategory
func CMTagCollectionContainsCategory(tagCollection CMTagCollectionRef, category CMTagCategory) bool {
	result, callErr := TryCMTagCollectionContainsCategory(tagCollection, category)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionContainsSpecifiedTags func(tagCollection CMTagCollectionRef, containedTags *CMTag, containedTagCount CMItemCount) bool
var _cMTagCollectionContainsSpecifiedTagsErr error

// TryCMTagCollectionContainsSpecifiedTags is like [CMTagCollectionContainsSpecifiedTags] but returns an error
// instead of panicking if CMTagCollectionContainsSpecifiedTags is unavailable at run time.
func TryCMTagCollectionContainsSpecifiedTags(tagCollection CMTagCollectionRef, containedTags *CMTag, containedTagCount CMItemCount) (bool, error) {
	if _cMTagCollectionContainsSpecifiedTags == nil {
		return false, symbolCallError("CMTagCollectionContainsSpecifiedTags", "14.0", _cMTagCollectionContainsSpecifiedTagsErr)
	}
	return _cMTagCollectionContainsSpecifiedTags(tagCollection, containedTags, containedTagCount), nil
}

// CMTagCollectionContainsSpecifiedTags determines if a tag collection contains a subset of tags.
//
// It panics if CMTagCollectionContainsSpecifiedTags is unavailable at run time;
// use [TryCMTagCollectionContainsSpecifiedTags] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionContainsSpecifiedTags
func CMTagCollectionContainsSpecifiedTags(tagCollection CMTagCollectionRef, containedTags *CMTag, containedTagCount CMItemCount) bool {
	result, callErr := TryCMTagCollectionContainsSpecifiedTags(tagCollection, containedTags, containedTagCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionContainsTag func(tagCollection CMTagCollectionRef, tag CMTag) bool
var _cMTagCollectionContainsTagErr error

// TryCMTagCollectionContainsTag is like [CMTagCollectionContainsTag] but returns an error
// instead of panicking if CMTagCollectionContainsTag is unavailable at run time.
func TryCMTagCollectionContainsTag(tagCollection CMTagCollectionRef, tag CMTag) (bool, error) {
	if _cMTagCollectionContainsTag == nil {
		return false, symbolCallError("CMTagCollectionContainsTag", "14.0", _cMTagCollectionContainsTagErr)
	}
	return _cMTagCollectionContainsTag(tagCollection, tag), nil
}

// CMTagCollectionContainsTag determines if a tag collection contains a specific tag.
//
// It panics if CMTagCollectionContainsTag is unavailable at run time;
// use [TryCMTagCollectionContainsTag] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionContainsTag
func CMTagCollectionContainsTag(tagCollection CMTagCollectionRef, tag CMTag) bool {
	result, callErr := TryCMTagCollectionContainsTag(tagCollection, tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionContainsTagsOfCollection func(tagCollection CMTagCollectionRef, containedTagCollection CMTagCollectionRef) bool
var _cMTagCollectionContainsTagsOfCollectionErr error

// TryCMTagCollectionContainsTagsOfCollection is like [CMTagCollectionContainsTagsOfCollection] but returns an error
// instead of panicking if CMTagCollectionContainsTagsOfCollection is unavailable at run time.
func TryCMTagCollectionContainsTagsOfCollection(tagCollection CMTagCollectionRef, containedTagCollection CMTagCollectionRef) (bool, error) {
	if _cMTagCollectionContainsTagsOfCollection == nil {
		return false, symbolCallError("CMTagCollectionContainsTagsOfCollection", "14.0", _cMTagCollectionContainsTagsOfCollectionErr)
	}
	return _cMTagCollectionContainsTagsOfCollection(tagCollection, containedTagCollection), nil
}

// CMTagCollectionContainsTagsOfCollection determines if one collection of tags contains every tag from another collection.
//
// It panics if CMTagCollectionContainsTagsOfCollection is unavailable at run time;
// use [TryCMTagCollectionContainsTagsOfCollection] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionContainsTagsOfCollection
func CMTagCollectionContainsTagsOfCollection(tagCollection CMTagCollectionRef, containedTagCollection CMTagCollectionRef) bool {
	result, callErr := TryCMTagCollectionContainsTagsOfCollection(tagCollection, containedTagCollection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionCopyAsData func(tagCollection CMTagCollectionRef, allocator corefoundation.CFAllocatorRef) corefoundation.CFDataRef
var _cMTagCollectionCopyAsDataErr error

// TryCMTagCollectionCopyAsData is like [CMTagCollectionCopyAsData] but returns an error
// instead of panicking if CMTagCollectionCopyAsData is unavailable at run time.
func TryCMTagCollectionCopyAsData(tagCollection CMTagCollectionRef, allocator corefoundation.CFAllocatorRef) (corefoundation.CFDataRef, error) {
	if _cMTagCollectionCopyAsData == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("CMTagCollectionCopyAsData", "14.0", _cMTagCollectionCopyAsDataErr)
	}
	return _cMTagCollectionCopyAsData(tagCollection, allocator), nil
}

// CMTagCollectionCopyAsData creates a new Core Foundation data instance from a tag collection.
//
// It panics if CMTagCollectionCopyAsData is unavailable at run time;
// use [TryCMTagCollectionCopyAsData] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionCopyAsData
func CMTagCollectionCopyAsData(tagCollection CMTagCollectionRef, allocator corefoundation.CFAllocatorRef) corefoundation.CFDataRef {
	result, callErr := TryCMTagCollectionCopyAsData(tagCollection, allocator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionCopyAsDictionary func(tagCollection CMTagCollectionRef, allocator corefoundation.CFAllocatorRef) corefoundation.CFDictionaryRef
var _cMTagCollectionCopyAsDictionaryErr error

// TryCMTagCollectionCopyAsDictionary is like [CMTagCollectionCopyAsDictionary] but returns an error
// instead of panicking if CMTagCollectionCopyAsDictionary is unavailable at run time.
func TryCMTagCollectionCopyAsDictionary(tagCollection CMTagCollectionRef, allocator corefoundation.CFAllocatorRef) (corefoundation.CFDictionaryRef, error) {
	if _cMTagCollectionCopyAsDictionary == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CMTagCollectionCopyAsDictionary", "14.0", _cMTagCollectionCopyAsDictionaryErr)
	}
	return _cMTagCollectionCopyAsDictionary(tagCollection, allocator), nil
}

// CMTagCollectionCopyAsDictionary creates a new Core Foundation dictionary from a tag collection.
//
// It panics if CMTagCollectionCopyAsDictionary is unavailable at run time;
// use [TryCMTagCollectionCopyAsDictionary] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionCopyAsDictionary
func CMTagCollectionCopyAsDictionary(tagCollection CMTagCollectionRef, allocator corefoundation.CFAllocatorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCMTagCollectionCopyAsDictionary(tagCollection, allocator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionCopyDescription func(allocator corefoundation.CFAllocatorRef, tagCollection CMTagCollectionRef) corefoundation.CFStringRef
var _cMTagCollectionCopyDescriptionErr error

// TryCMTagCollectionCopyDescription is like [CMTagCollectionCopyDescription] but returns an error
// instead of panicking if CMTagCollectionCopyDescription is unavailable at run time.
func TryCMTagCollectionCopyDescription(allocator corefoundation.CFAllocatorRef, tagCollection CMTagCollectionRef) (corefoundation.CFStringRef, error) {
	if _cMTagCollectionCopyDescription == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CMTagCollectionCopyDescription", "14.0", _cMTagCollectionCopyDescriptionErr)
	}
	return _cMTagCollectionCopyDescription(allocator, tagCollection), nil
}

// CMTagCollectionCopyDescription retrieves a copy of the tag collection’s description.
//
// It panics if CMTagCollectionCopyDescription is unavailable at run time;
// use [TryCMTagCollectionCopyDescription] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionCopyDescription
func CMTagCollectionCopyDescription(allocator corefoundation.CFAllocatorRef, tagCollection CMTagCollectionRef) corefoundation.CFStringRef {
	result, callErr := TryCMTagCollectionCopyDescription(allocator, tagCollection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionCopyTagsOfCategories func(allocator corefoundation.CFAllocatorRef, tagCollection CMTagCollectionRef, categories *CMTagCategory, categoriesCount CMItemCount, collectionWithTagsOfCategories *CMTagCollectionRef) int32
var _cMTagCollectionCopyTagsOfCategoriesErr error

// TryCMTagCollectionCopyTagsOfCategories is like [CMTagCollectionCopyTagsOfCategories] but returns an error
// instead of panicking if CMTagCollectionCopyTagsOfCategories is unavailable at run time.
func TryCMTagCollectionCopyTagsOfCategories(allocator corefoundation.CFAllocatorRef, tagCollection CMTagCollectionRef, categories *CMTagCategory, categoriesCount CMItemCount, collectionWithTagsOfCategories *CMTagCollectionRef) (int32, error) {
	if _cMTagCollectionCopyTagsOfCategories == nil {
		return 0, symbolCallError("CMTagCollectionCopyTagsOfCategories", "14.0", _cMTagCollectionCopyTagsOfCategoriesErr)
	}
	return _cMTagCollectionCopyTagsOfCategories(allocator, tagCollection, categories, categoriesCount, collectionWithTagsOfCategories), nil
}

// CMTagCollectionCopyTagsOfCategories creates a new tag collection from an existing collection, copying all tags which match a list of categories.
//
// It panics if CMTagCollectionCopyTagsOfCategories is unavailable at run time;
// use [TryCMTagCollectionCopyTagsOfCategories] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionCopyTagsOfCategories
func CMTagCollectionCopyTagsOfCategories(allocator corefoundation.CFAllocatorRef, tagCollection CMTagCollectionRef, categories *CMTagCategory, categoriesCount CMItemCount, collectionWithTagsOfCategories *CMTagCollectionRef) int32 {
	result, callErr := TryCMTagCollectionCopyTagsOfCategories(allocator, tagCollection, categories, categoriesCount, collectionWithTagsOfCategories)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionCountTagsWithFilterFunction func(tagCollection CMTagCollectionRef, filterApplier CMTagCollectionTagFilterFunction, context unsafe.Pointer) CMItemCount
var _cMTagCollectionCountTagsWithFilterFunctionErr error

// TryCMTagCollectionCountTagsWithFilterFunction is like [CMTagCollectionCountTagsWithFilterFunction] but returns an error
// instead of panicking if CMTagCollectionCountTagsWithFilterFunction is unavailable at run time.
func TryCMTagCollectionCountTagsWithFilterFunction(tagCollection CMTagCollectionRef, filterApplier CMTagCollectionTagFilterFunction, context unsafe.Pointer) (CMItemCount, error) {
	if _cMTagCollectionCountTagsWithFilterFunction == nil {
		return *new(CMItemCount), symbolCallError("CMTagCollectionCountTagsWithFilterFunction", "14.0", _cMTagCollectionCountTagsWithFilterFunctionErr)
	}
	return _cMTagCollectionCountTagsWithFilterFunction(tagCollection, filterApplier, context), nil
}

// CMTagCollectionCountTagsWithFilterFunction counts the number of tags in a collection matching an evaluation function.
//
// It panics if CMTagCollectionCountTagsWithFilterFunction is unavailable at run time;
// use [TryCMTagCollectionCountTagsWithFilterFunction] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionCountTagsWithFilterFunction
func CMTagCollectionCountTagsWithFilterFunction(tagCollection CMTagCollectionRef, filterApplier CMTagCollectionTagFilterFunction, context unsafe.Pointer) CMItemCount {
	result, callErr := TryCMTagCollectionCountTagsWithFilterFunction(tagCollection, filterApplier, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionCreate func(allocator corefoundation.CFAllocatorRef, tags *CMTag, tagCount CMItemCount, newCollectionOut *CMTagCollectionRef) int32
var _cMTagCollectionCreateErr error

// TryCMTagCollectionCreate is like [CMTagCollectionCreate] but returns an error
// instead of panicking if CMTagCollectionCreate is unavailable at run time.
func TryCMTagCollectionCreate(allocator corefoundation.CFAllocatorRef, tags *CMTag, tagCount CMItemCount, newCollectionOut *CMTagCollectionRef) (int32, error) {
	if _cMTagCollectionCreate == nil {
		return 0, symbolCallError("CMTagCollectionCreate", "14.0", _cMTagCollectionCreateErr)
	}
	return _cMTagCollectionCreate(allocator, tags, tagCount, newCollectionOut), nil
}

// CMTagCollectionCreate creates a new tag collection from an existing C-style array of tags.
//
// It panics if CMTagCollectionCreate is unavailable at run time;
// use [TryCMTagCollectionCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionCreate
func CMTagCollectionCreate(allocator corefoundation.CFAllocatorRef, tags *CMTag, tagCount CMItemCount, newCollectionOut *CMTagCollectionRef) int32 {
	result, callErr := TryCMTagCollectionCreate(allocator, tags, tagCount, newCollectionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionCreateCopy func(tagCollection CMTagCollectionRef, allocator corefoundation.CFAllocatorRef, newCollectionCopyOut *CMTagCollectionRef) int32
var _cMTagCollectionCreateCopyErr error

// TryCMTagCollectionCreateCopy is like [CMTagCollectionCreateCopy] but returns an error
// instead of panicking if CMTagCollectionCreateCopy is unavailable at run time.
func TryCMTagCollectionCreateCopy(tagCollection CMTagCollectionRef, allocator corefoundation.CFAllocatorRef, newCollectionCopyOut *CMTagCollectionRef) (int32, error) {
	if _cMTagCollectionCreateCopy == nil {
		return 0, symbolCallError("CMTagCollectionCreateCopy", "14.0", _cMTagCollectionCreateCopyErr)
	}
	return _cMTagCollectionCreateCopy(tagCollection, allocator, newCollectionCopyOut), nil
}

// CMTagCollectionCreateCopy creates a copy of a tag collection.
//
// It panics if CMTagCollectionCreateCopy is unavailable at run time;
// use [TryCMTagCollectionCreateCopy] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionCreateCopy
func CMTagCollectionCreateCopy(tagCollection CMTagCollectionRef, allocator corefoundation.CFAllocatorRef, newCollectionCopyOut *CMTagCollectionRef) int32 {
	result, callErr := TryCMTagCollectionCreateCopy(tagCollection, allocator, newCollectionCopyOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionCreateDifference func(tagCollectionMinuend CMTagCollectionRef, tagCollectionSubtrahend CMTagCollectionRef, tagCollectionOut *CMTagCollectionRef) int32
var _cMTagCollectionCreateDifferenceErr error

// TryCMTagCollectionCreateDifference is like [CMTagCollectionCreateDifference] but returns an error
// instead of panicking if CMTagCollectionCreateDifference is unavailable at run time.
func TryCMTagCollectionCreateDifference(tagCollectionMinuend CMTagCollectionRef, tagCollectionSubtrahend CMTagCollectionRef, tagCollectionOut *CMTagCollectionRef) (int32, error) {
	if _cMTagCollectionCreateDifference == nil {
		return 0, symbolCallError("CMTagCollectionCreateDifference", "14.0", _cMTagCollectionCreateDifferenceErr)
	}
	return _cMTagCollectionCreateDifference(tagCollectionMinuend, tagCollectionSubtrahend, tagCollectionOut), nil
}

// CMTagCollectionCreateDifference creates a new tag collection with the difference of two existing collections.
//
// It panics if CMTagCollectionCreateDifference is unavailable at run time;
// use [TryCMTagCollectionCreateDifference] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionCreateDifference
func CMTagCollectionCreateDifference(tagCollectionMinuend CMTagCollectionRef, tagCollectionSubtrahend CMTagCollectionRef, tagCollectionOut *CMTagCollectionRef) int32 {
	result, callErr := TryCMTagCollectionCreateDifference(tagCollectionMinuend, tagCollectionSubtrahend, tagCollectionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionCreateExclusiveOr func(tagCollection1 CMTagCollectionRef, tagCollection2 CMTagCollectionRef, tagCollectionOut *CMTagCollectionRef) int32
var _cMTagCollectionCreateExclusiveOrErr error

// TryCMTagCollectionCreateExclusiveOr is like [CMTagCollectionCreateExclusiveOr] but returns an error
// instead of panicking if CMTagCollectionCreateExclusiveOr is unavailable at run time.
func TryCMTagCollectionCreateExclusiveOr(tagCollection1 CMTagCollectionRef, tagCollection2 CMTagCollectionRef, tagCollectionOut *CMTagCollectionRef) (int32, error) {
	if _cMTagCollectionCreateExclusiveOr == nil {
		return 0, symbolCallError("CMTagCollectionCreateExclusiveOr", "14.0", _cMTagCollectionCreateExclusiveOrErr)
	}
	return _cMTagCollectionCreateExclusiveOr(tagCollection1, tagCollection2, tagCollectionOut), nil
}

// CMTagCollectionCreateExclusiveOr creates a new tag collection from two existing tag collections, copying elements which are in one collection or the other, but not both.
//
// It panics if CMTagCollectionCreateExclusiveOr is unavailable at run time;
// use [TryCMTagCollectionCreateExclusiveOr] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionCreateExclusiveOr
func CMTagCollectionCreateExclusiveOr(tagCollection1 CMTagCollectionRef, tagCollection2 CMTagCollectionRef, tagCollectionOut *CMTagCollectionRef) int32 {
	result, callErr := TryCMTagCollectionCreateExclusiveOr(tagCollection1, tagCollection2, tagCollectionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionCreateFromData func(data corefoundation.CFDataRef, allocator corefoundation.CFAllocatorRef, newCollectionOut *CMTagCollectionRef) int32
var _cMTagCollectionCreateFromDataErr error

// TryCMTagCollectionCreateFromData is like [CMTagCollectionCreateFromData] but returns an error
// instead of panicking if CMTagCollectionCreateFromData is unavailable at run time.
func TryCMTagCollectionCreateFromData(data corefoundation.CFDataRef, allocator corefoundation.CFAllocatorRef, newCollectionOut *CMTagCollectionRef) (int32, error) {
	if _cMTagCollectionCreateFromData == nil {
		return 0, symbolCallError("CMTagCollectionCreateFromData", "14.0", _cMTagCollectionCreateFromDataErr)
	}
	return _cMTagCollectionCreateFromData(data, allocator, newCollectionOut), nil
}

// CMTagCollectionCreateFromData creates a new tag collection from an existing Core Foundation data instance.
//
// It panics if CMTagCollectionCreateFromData is unavailable at run time;
// use [TryCMTagCollectionCreateFromData] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionCreateFromData
func CMTagCollectionCreateFromData(data corefoundation.CFDataRef, allocator corefoundation.CFAllocatorRef, newCollectionOut *CMTagCollectionRef) int32 {
	result, callErr := TryCMTagCollectionCreateFromData(data, allocator, newCollectionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionCreateFromDictionary func(dict corefoundation.CFDictionaryRef, allocator corefoundation.CFAllocatorRef, newCollectionOut *CMTagCollectionRef) int32
var _cMTagCollectionCreateFromDictionaryErr error

// TryCMTagCollectionCreateFromDictionary is like [CMTagCollectionCreateFromDictionary] but returns an error
// instead of panicking if CMTagCollectionCreateFromDictionary is unavailable at run time.
func TryCMTagCollectionCreateFromDictionary(dict corefoundation.CFDictionaryRef, allocator corefoundation.CFAllocatorRef, newCollectionOut *CMTagCollectionRef) (int32, error) {
	if _cMTagCollectionCreateFromDictionary == nil {
		return 0, symbolCallError("CMTagCollectionCreateFromDictionary", "14.0", _cMTagCollectionCreateFromDictionaryErr)
	}
	return _cMTagCollectionCreateFromDictionary(dict, allocator, newCollectionOut), nil
}

// CMTagCollectionCreateFromDictionary creates a new tag collection from an existing Core Foundation dictionary.
//
// It panics if CMTagCollectionCreateFromDictionary is unavailable at run time;
// use [TryCMTagCollectionCreateFromDictionary] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionCreateFromDictionary
func CMTagCollectionCreateFromDictionary(dict corefoundation.CFDictionaryRef, allocator corefoundation.CFAllocatorRef, newCollectionOut *CMTagCollectionRef) int32 {
	result, callErr := TryCMTagCollectionCreateFromDictionary(dict, allocator, newCollectionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionCreateIntersection func(tagCollection1 CMTagCollectionRef, tagCollection2 CMTagCollectionRef, tagCollectionOut *CMTagCollectionRef) int32
var _cMTagCollectionCreateIntersectionErr error

// TryCMTagCollectionCreateIntersection is like [CMTagCollectionCreateIntersection] but returns an error
// instead of panicking if CMTagCollectionCreateIntersection is unavailable at run time.
func TryCMTagCollectionCreateIntersection(tagCollection1 CMTagCollectionRef, tagCollection2 CMTagCollectionRef, tagCollectionOut *CMTagCollectionRef) (int32, error) {
	if _cMTagCollectionCreateIntersection == nil {
		return 0, symbolCallError("CMTagCollectionCreateIntersection", "14.0", _cMTagCollectionCreateIntersectionErr)
	}
	return _cMTagCollectionCreateIntersection(tagCollection1, tagCollection2, tagCollectionOut), nil
}

// CMTagCollectionCreateIntersection creates a new tag collection containing only the tags from two existing collections which match.
//
// It panics if CMTagCollectionCreateIntersection is unavailable at run time;
// use [TryCMTagCollectionCreateIntersection] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionCreateIntersection
func CMTagCollectionCreateIntersection(tagCollection1 CMTagCollectionRef, tagCollection2 CMTagCollectionRef, tagCollectionOut *CMTagCollectionRef) int32 {
	result, callErr := TryCMTagCollectionCreateIntersection(tagCollection1, tagCollection2, tagCollectionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionCreateMutable func(allocator corefoundation.CFAllocatorRef, capacity int, newMutableCollectionOut *CMMutableTagCollectionRef) int32
var _cMTagCollectionCreateMutableErr error

// TryCMTagCollectionCreateMutable is like [CMTagCollectionCreateMutable] but returns an error
// instead of panicking if CMTagCollectionCreateMutable is unavailable at run time.
func TryCMTagCollectionCreateMutable(allocator corefoundation.CFAllocatorRef, capacity int, newMutableCollectionOut *CMMutableTagCollectionRef) (int32, error) {
	if _cMTagCollectionCreateMutable == nil {
		return 0, symbolCallError("CMTagCollectionCreateMutable", "14.0", _cMTagCollectionCreateMutableErr)
	}
	return _cMTagCollectionCreateMutable(allocator, capacity, newMutableCollectionOut), nil
}

// CMTagCollectionCreateMutable creates a new, mutable, empty tag collection.
//
// It panics if CMTagCollectionCreateMutable is unavailable at run time;
// use [TryCMTagCollectionCreateMutable] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionCreateMutable
func CMTagCollectionCreateMutable(allocator corefoundation.CFAllocatorRef, capacity int, newMutableCollectionOut *CMMutableTagCollectionRef) int32 {
	result, callErr := TryCMTagCollectionCreateMutable(allocator, capacity, newMutableCollectionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionCreateMutableCopy func(tagCollection CMTagCollectionRef, allocator corefoundation.CFAllocatorRef, newMutableCollectionCopyOut *CMMutableTagCollectionRef) int32
var _cMTagCollectionCreateMutableCopyErr error

// TryCMTagCollectionCreateMutableCopy is like [CMTagCollectionCreateMutableCopy] but returns an error
// instead of panicking if CMTagCollectionCreateMutableCopy is unavailable at run time.
func TryCMTagCollectionCreateMutableCopy(tagCollection CMTagCollectionRef, allocator corefoundation.CFAllocatorRef, newMutableCollectionCopyOut *CMMutableTagCollectionRef) (int32, error) {
	if _cMTagCollectionCreateMutableCopy == nil {
		return 0, symbolCallError("CMTagCollectionCreateMutableCopy", "14.0", _cMTagCollectionCreateMutableCopyErr)
	}
	return _cMTagCollectionCreateMutableCopy(tagCollection, allocator, newMutableCollectionCopyOut), nil
}

// CMTagCollectionCreateMutableCopy creates a new mutable copy from an existing tag collection.
//
// It panics if CMTagCollectionCreateMutableCopy is unavailable at run time;
// use [TryCMTagCollectionCreateMutableCopy] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionCreateMutableCopy
func CMTagCollectionCreateMutableCopy(tagCollection CMTagCollectionRef, allocator corefoundation.CFAllocatorRef, newMutableCollectionCopyOut *CMMutableTagCollectionRef) int32 {
	result, callErr := TryCMTagCollectionCreateMutableCopy(tagCollection, allocator, newMutableCollectionCopyOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionCreateUnion func(tagCollection1 CMTagCollectionRef, tagCollection2 CMTagCollectionRef, tagCollectionOut *CMTagCollectionRef) int32
var _cMTagCollectionCreateUnionErr error

// TryCMTagCollectionCreateUnion is like [CMTagCollectionCreateUnion] but returns an error
// instead of panicking if CMTagCollectionCreateUnion is unavailable at run time.
func TryCMTagCollectionCreateUnion(tagCollection1 CMTagCollectionRef, tagCollection2 CMTagCollectionRef, tagCollectionOut *CMTagCollectionRef) (int32, error) {
	if _cMTagCollectionCreateUnion == nil {
		return 0, symbolCallError("CMTagCollectionCreateUnion", "14.0", _cMTagCollectionCreateUnionErr)
	}
	return _cMTagCollectionCreateUnion(tagCollection1, tagCollection2, tagCollectionOut), nil
}

// CMTagCollectionCreateUnion creates a new tag collection containing all tags from two collections without duplicates.
//
// It panics if CMTagCollectionCreateUnion is unavailable at run time;
// use [TryCMTagCollectionCreateUnion] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionCreateUnion
func CMTagCollectionCreateUnion(tagCollection1 CMTagCollectionRef, tagCollection2 CMTagCollectionRef, tagCollectionOut *CMTagCollectionRef) int32 {
	result, callErr := TryCMTagCollectionCreateUnion(tagCollection1, tagCollection2, tagCollectionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionGetCount func(tagCollection CMTagCollectionRef) CMItemCount
var _cMTagCollectionGetCountErr error

// TryCMTagCollectionGetCount is like [CMTagCollectionGetCount] but returns an error
// instead of panicking if CMTagCollectionGetCount is unavailable at run time.
func TryCMTagCollectionGetCount(tagCollection CMTagCollectionRef) (CMItemCount, error) {
	if _cMTagCollectionGetCount == nil {
		return *new(CMItemCount), symbolCallError("CMTagCollectionGetCount", "14.0", _cMTagCollectionGetCountErr)
	}
	return _cMTagCollectionGetCount(tagCollection), nil
}

// CMTagCollectionGetCount gets the number of tags in a tag collection.
//
// It panics if CMTagCollectionGetCount is unavailable at run time;
// use [TryCMTagCollectionGetCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionGetCount
func CMTagCollectionGetCount(tagCollection CMTagCollectionRef) CMItemCount {
	result, callErr := TryCMTagCollectionGetCount(tagCollection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionGetCountOfCategory func(tagCollection CMTagCollectionRef, category CMTagCategory) CMItemCount
var _cMTagCollectionGetCountOfCategoryErr error

// TryCMTagCollectionGetCountOfCategory is like [CMTagCollectionGetCountOfCategory] but returns an error
// instead of panicking if CMTagCollectionGetCountOfCategory is unavailable at run time.
func TryCMTagCollectionGetCountOfCategory(tagCollection CMTagCollectionRef, category CMTagCategory) (CMItemCount, error) {
	if _cMTagCollectionGetCountOfCategory == nil {
		return *new(CMItemCount), symbolCallError("CMTagCollectionGetCountOfCategory", "14.0", _cMTagCollectionGetCountOfCategoryErr)
	}
	return _cMTagCollectionGetCountOfCategory(tagCollection, category), nil
}

// CMTagCollectionGetCountOfCategory retrieves the number of tags in the collection matching a given category.
//
// It panics if CMTagCollectionGetCountOfCategory is unavailable at run time;
// use [TryCMTagCollectionGetCountOfCategory] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionGetCountOfCategory
func CMTagCollectionGetCountOfCategory(tagCollection CMTagCollectionRef, category CMTagCategory) CMItemCount {
	result, callErr := TryCMTagCollectionGetCountOfCategory(tagCollection, category)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionGetTags func(tagCollection CMTagCollectionRef, tagBuffer *CMTag, tagBufferCount CMItemCount, numberOfTagsCopied *CMItemCount) int32
var _cMTagCollectionGetTagsErr error

// TryCMTagCollectionGetTags is like [CMTagCollectionGetTags] but returns an error
// instead of panicking if CMTagCollectionGetTags is unavailable at run time.
func TryCMTagCollectionGetTags(tagCollection CMTagCollectionRef, tagBuffer *CMTag, tagBufferCount CMItemCount, numberOfTagsCopied *CMItemCount) (int32, error) {
	if _cMTagCollectionGetTags == nil {
		return 0, symbolCallError("CMTagCollectionGetTags", "14.0", _cMTagCollectionGetTagsErr)
	}
	return _cMTagCollectionGetTags(tagCollection, tagBuffer, tagBufferCount, numberOfTagsCopied), nil
}

// CMTagCollectionGetTags retrieves an arbitrary number of tags from the collection.
//
// It panics if CMTagCollectionGetTags is unavailable at run time;
// use [TryCMTagCollectionGetTags] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionGetTags
func CMTagCollectionGetTags(tagCollection CMTagCollectionRef, tagBuffer *CMTag, tagBufferCount CMItemCount, numberOfTagsCopied *CMItemCount) int32 {
	result, callErr := TryCMTagCollectionGetTags(tagCollection, tagBuffer, tagBufferCount, numberOfTagsCopied)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionGetTagsWithCategory func(tagCollection CMTagCollectionRef, category CMTagCategory, tagBuffer *CMTag, tagBufferCount CMItemCount, numberOfTagsCopied *CMItemCount) int32
var _cMTagCollectionGetTagsWithCategoryErr error

// TryCMTagCollectionGetTagsWithCategory is like [CMTagCollectionGetTagsWithCategory] but returns an error
// instead of panicking if CMTagCollectionGetTagsWithCategory is unavailable at run time.
func TryCMTagCollectionGetTagsWithCategory(tagCollection CMTagCollectionRef, category CMTagCategory, tagBuffer *CMTag, tagBufferCount CMItemCount, numberOfTagsCopied *CMItemCount) (int32, error) {
	if _cMTagCollectionGetTagsWithCategory == nil {
		return 0, symbolCallError("CMTagCollectionGetTagsWithCategory", "14.0", _cMTagCollectionGetTagsWithCategoryErr)
	}
	return _cMTagCollectionGetTagsWithCategory(tagCollection, category, tagBuffer, tagBufferCount, numberOfTagsCopied), nil
}

// CMTagCollectionGetTagsWithCategory retrieves a C-style array of tags with a given category from a tag collection.
//
// It panics if CMTagCollectionGetTagsWithCategory is unavailable at run time;
// use [TryCMTagCollectionGetTagsWithCategory] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionGetTagsWithCategory
func CMTagCollectionGetTagsWithCategory(tagCollection CMTagCollectionRef, category CMTagCategory, tagBuffer *CMTag, tagBufferCount CMItemCount, numberOfTagsCopied *CMItemCount) int32 {
	result, callErr := TryCMTagCollectionGetTagsWithCategory(tagCollection, category, tagBuffer, tagBufferCount, numberOfTagsCopied)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionGetTagsWithFilterFunction func(tagCollection CMTagCollectionRef, tagBuffer *CMTag, tagBufferCount CMItemCount, numberOfTagsCopied *CMItemCount, filter CMTagCollectionTagFilterFunction, context unsafe.Pointer) int32
var _cMTagCollectionGetTagsWithFilterFunctionErr error

// TryCMTagCollectionGetTagsWithFilterFunction is like [CMTagCollectionGetTagsWithFilterFunction] but returns an error
// instead of panicking if CMTagCollectionGetTagsWithFilterFunction is unavailable at run time.
func TryCMTagCollectionGetTagsWithFilterFunction(tagCollection CMTagCollectionRef, tagBuffer *CMTag, tagBufferCount CMItemCount, numberOfTagsCopied *CMItemCount, filter CMTagCollectionTagFilterFunction, context unsafe.Pointer) (int32, error) {
	if _cMTagCollectionGetTagsWithFilterFunction == nil {
		return 0, symbolCallError("CMTagCollectionGetTagsWithFilterFunction", "14.0", _cMTagCollectionGetTagsWithFilterFunctionErr)
	}
	return _cMTagCollectionGetTagsWithFilterFunction(tagCollection, tagBuffer, tagBufferCount, numberOfTagsCopied, filter, context), nil
}

// CMTagCollectionGetTagsWithFilterFunction gets all tags in a collection matching an evaluation function.
//
// It panics if CMTagCollectionGetTagsWithFilterFunction is unavailable at run time;
// use [TryCMTagCollectionGetTagsWithFilterFunction] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionGetTagsWithFilterFunction
func CMTagCollectionGetTagsWithFilterFunction(tagCollection CMTagCollectionRef, tagBuffer *CMTag, tagBufferCount CMItemCount, numberOfTagsCopied *CMItemCount, filter CMTagCollectionTagFilterFunction, context unsafe.Pointer) int32 {
	result, callErr := TryCMTagCollectionGetTagsWithFilterFunction(tagCollection, tagBuffer, tagBufferCount, numberOfTagsCopied, filter, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionGetTypeID func() uint
var _cMTagCollectionGetTypeIDErr error

// TryCMTagCollectionGetTypeID is like [CMTagCollectionGetTypeID] but returns an error
// instead of panicking if CMTagCollectionGetTypeID is unavailable at run time.
func TryCMTagCollectionGetTypeID() (uint, error) {
	if _cMTagCollectionGetTypeID == nil {
		return 0, symbolCallError("CMTagCollectionGetTypeID", "14.0", _cMTagCollectionGetTypeIDErr)
	}
	return _cMTagCollectionGetTypeID(), nil
}

// CMTagCollectionGetTypeID retrieves the internal type ID for tag collections.
//
// It panics if CMTagCollectionGetTypeID is unavailable at run time;
// use [TryCMTagCollectionGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionGetTypeID
func CMTagCollectionGetTypeID() uint {
	result, callErr := TryCMTagCollectionGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionIsEmpty func(tagCollection CMTagCollectionRef) bool
var _cMTagCollectionIsEmptyErr error

// TryCMTagCollectionIsEmpty is like [CMTagCollectionIsEmpty] but returns an error
// instead of panicking if CMTagCollectionIsEmpty is unavailable at run time.
func TryCMTagCollectionIsEmpty(tagCollection CMTagCollectionRef) (bool, error) {
	if _cMTagCollectionIsEmpty == nil {
		return false, symbolCallError("CMTagCollectionIsEmpty", "14.0", _cMTagCollectionIsEmptyErr)
	}
	return _cMTagCollectionIsEmpty(tagCollection), nil
}

// CMTagCollectionIsEmpty checks if a tag collection has no elements.
//
// It panics if CMTagCollectionIsEmpty is unavailable at run time;
// use [TryCMTagCollectionIsEmpty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionIsEmpty
func CMTagCollectionIsEmpty(tagCollection CMTagCollectionRef) bool {
	result, callErr := TryCMTagCollectionIsEmpty(tagCollection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionRemoveAllTags func(tagCollection CMMutableTagCollectionRef) int32
var _cMTagCollectionRemoveAllTagsErr error

// TryCMTagCollectionRemoveAllTags is like [CMTagCollectionRemoveAllTags] but returns an error
// instead of panicking if CMTagCollectionRemoveAllTags is unavailable at run time.
func TryCMTagCollectionRemoveAllTags(tagCollection CMMutableTagCollectionRef) (int32, error) {
	if _cMTagCollectionRemoveAllTags == nil {
		return 0, symbolCallError("CMTagCollectionRemoveAllTags", "14.0", _cMTagCollectionRemoveAllTagsErr)
	}
	return _cMTagCollectionRemoveAllTags(tagCollection), nil
}

// CMTagCollectionRemoveAllTags removes all tags from a collection.
//
// It panics if CMTagCollectionRemoveAllTags is unavailable at run time;
// use [TryCMTagCollectionRemoveAllTags] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionRemoveAllTags
func CMTagCollectionRemoveAllTags(tagCollection CMMutableTagCollectionRef) int32 {
	result, callErr := TryCMTagCollectionRemoveAllTags(tagCollection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionRemoveAllTagsOfCategory func(tagCollection CMMutableTagCollectionRef, category CMTagCategory) int32
var _cMTagCollectionRemoveAllTagsOfCategoryErr error

// TryCMTagCollectionRemoveAllTagsOfCategory is like [CMTagCollectionRemoveAllTagsOfCategory] but returns an error
// instead of panicking if CMTagCollectionRemoveAllTagsOfCategory is unavailable at run time.
func TryCMTagCollectionRemoveAllTagsOfCategory(tagCollection CMMutableTagCollectionRef, category CMTagCategory) (int32, error) {
	if _cMTagCollectionRemoveAllTagsOfCategory == nil {
		return 0, symbolCallError("CMTagCollectionRemoveAllTagsOfCategory", "14.0", _cMTagCollectionRemoveAllTagsOfCategoryErr)
	}
	return _cMTagCollectionRemoveAllTagsOfCategory(tagCollection, category), nil
}

// CMTagCollectionRemoveAllTagsOfCategory removes all tags of a given category from a collection.
//
// It panics if CMTagCollectionRemoveAllTagsOfCategory is unavailable at run time;
// use [TryCMTagCollectionRemoveAllTagsOfCategory] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionRemoveAllTagsOfCategory
func CMTagCollectionRemoveAllTagsOfCategory(tagCollection CMMutableTagCollectionRef, category CMTagCategory) int32 {
	result, callErr := TryCMTagCollectionRemoveAllTagsOfCategory(tagCollection, category)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCollectionRemoveTag func(tagCollection CMMutableTagCollectionRef, tagToRemove CMTag) int32
var _cMTagCollectionRemoveTagErr error

// TryCMTagCollectionRemoveTag is like [CMTagCollectionRemoveTag] but returns an error
// instead of panicking if CMTagCollectionRemoveTag is unavailable at run time.
func TryCMTagCollectionRemoveTag(tagCollection CMMutableTagCollectionRef, tagToRemove CMTag) (int32, error) {
	if _cMTagCollectionRemoveTag == nil {
		return 0, symbolCallError("CMTagCollectionRemoveTag", "14.0", _cMTagCollectionRemoveTagErr)
	}
	return _cMTagCollectionRemoveTag(tagCollection, tagToRemove), nil
}

// CMTagCollectionRemoveTag removes a specific tag from a collection.
//
// It panics if CMTagCollectionRemoveTag is unavailable at run time;
// use [TryCMTagCollectionRemoveTag] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCollectionRemoveTag
func CMTagCollectionRemoveTag(tagCollection CMMutableTagCollectionRef, tagToRemove CMTag) int32 {
	result, callErr := TryCMTagCollectionRemoveTag(tagCollection, tagToRemove)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCompare func(tag1 CMTag, tag2 CMTag) corefoundation.CFComparisonResult
var _cMTagCompareErr error

// TryCMTagCompare is like [CMTagCompare] but returns an error
// instead of panicking if CMTagCompare is unavailable at run time.
func TryCMTagCompare(tag1 CMTag, tag2 CMTag) (corefoundation.CFComparisonResult, error) {
	if _cMTagCompare == nil {
		return *new(corefoundation.CFComparisonResult), symbolCallError("CMTagCompare", "14.0", _cMTagCompareErr)
	}
	return _cMTagCompare(tag1, tag2), nil
}

// CMTagCompare compares two tags in terms of partial equality.
//
// It panics if CMTagCompare is unavailable at run time;
// use [TryCMTagCompare] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCompare
func CMTagCompare(tag1 CMTag, tag2 CMTag) corefoundation.CFComparisonResult {
	result, callErr := TryCMTagCompare(tag1, tag2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCopyAsDictionary func(tag CMTag, allocator corefoundation.CFAllocatorRef) corefoundation.CFDictionaryRef
var _cMTagCopyAsDictionaryErr error

// TryCMTagCopyAsDictionary is like [CMTagCopyAsDictionary] but returns an error
// instead of panicking if CMTagCopyAsDictionary is unavailable at run time.
func TryCMTagCopyAsDictionary(tag CMTag, allocator corefoundation.CFAllocatorRef) (corefoundation.CFDictionaryRef, error) {
	if _cMTagCopyAsDictionary == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CMTagCopyAsDictionary", "14.0", _cMTagCopyAsDictionaryErr)
	}
	return _cMTagCopyAsDictionary(tag, allocator), nil
}

// CMTagCopyAsDictionary copies an existing tag to a new dictionary object.
//
// It panics if CMTagCopyAsDictionary is unavailable at run time;
// use [TryCMTagCopyAsDictionary] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCopyAsDictionary
func CMTagCopyAsDictionary(tag CMTag, allocator corefoundation.CFAllocatorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCMTagCopyAsDictionary(tag, allocator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagCopyDescription func(allocator corefoundation.CFAllocatorRef, tag CMTag) corefoundation.CFStringRef
var _cMTagCopyDescriptionErr error

// TryCMTagCopyDescription is like [CMTagCopyDescription] but returns an error
// instead of panicking if CMTagCopyDescription is unavailable at run time.
func TryCMTagCopyDescription(allocator corefoundation.CFAllocatorRef, tag CMTag) (corefoundation.CFStringRef, error) {
	if _cMTagCopyDescription == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CMTagCopyDescription", "14.0", _cMTagCopyDescriptionErr)
	}
	return _cMTagCopyDescription(allocator, tag), nil
}

// CMTagCopyDescription copies the description of a tag to a new string.
//
// It panics if CMTagCopyDescription is unavailable at run time;
// use [TryCMTagCopyDescription] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagCopyDescription
func CMTagCopyDescription(allocator corefoundation.CFAllocatorRef, tag CMTag) corefoundation.CFStringRef {
	result, callErr := TryCMTagCopyDescription(allocator, tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagEqualToTag func(tag1 CMTag, tag2 CMTag) bool
var _cMTagEqualToTagErr error

// TryCMTagEqualToTag is like [CMTagEqualToTag] but returns an error
// instead of panicking if CMTagEqualToTag is unavailable at run time.
func TryCMTagEqualToTag(tag1 CMTag, tag2 CMTag) (bool, error) {
	if _cMTagEqualToTag == nil {
		return false, symbolCallError("CMTagEqualToTag", "14.0", _cMTagEqualToTagErr)
	}
	return _cMTagEqualToTag(tag1, tag2), nil
}

// CMTagEqualToTag compares two tags for strict equality.
//
// It panics if CMTagEqualToTag is unavailable at run time;
// use [TryCMTagEqualToTag] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagEqualToTag
func CMTagEqualToTag(tag1 CMTag, tag2 CMTag) bool {
	result, callErr := TryCMTagEqualToTag(tag1, tag2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagGetFlagsValue func(tag CMTag) uint64
var _cMTagGetFlagsValueErr error

// TryCMTagGetFlagsValue is like [CMTagGetFlagsValue] but returns an error
// instead of panicking if CMTagGetFlagsValue is unavailable at run time.
func TryCMTagGetFlagsValue(tag CMTag) (uint64, error) {
	if _cMTagGetFlagsValue == nil {
		return 0, symbolCallError("CMTagGetFlagsValue", "14.0", _cMTagGetFlagsValueErr)
	}
	return _cMTagGetFlagsValue(tag), nil
}

// CMTagGetFlagsValue retrieves a tag’s value as a 64-bit field flag.
//
// It panics if CMTagGetFlagsValue is unavailable at run time;
// use [TryCMTagGetFlagsValue] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagGetFlagsValue
func CMTagGetFlagsValue(tag CMTag) uint64 {
	result, callErr := TryCMTagGetFlagsValue(tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagGetFloat64Value func(tag CMTag) float64
var _cMTagGetFloat64ValueErr error

// TryCMTagGetFloat64Value is like [CMTagGetFloat64Value] but returns an error
// instead of panicking if CMTagGetFloat64Value is unavailable at run time.
func TryCMTagGetFloat64Value(tag CMTag) (float64, error) {
	if _cMTagGetFloat64Value == nil {
		return 0.0, symbolCallError("CMTagGetFloat64Value", "14.0", _cMTagGetFloat64ValueErr)
	}
	return _cMTagGetFloat64Value(tag), nil
}

// CMTagGetFloat64Value retrieves a tag’s value as a 64-bit floating point number.
//
// It panics if CMTagGetFloat64Value is unavailable at run time;
// use [TryCMTagGetFloat64Value] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagGetFloat64Value
func CMTagGetFloat64Value(tag CMTag) float64 {
	result, callErr := TryCMTagGetFloat64Value(tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagGetOSTypeValue func(tag CMTag) uint32
var _cMTagGetOSTypeValueErr error

// TryCMTagGetOSTypeValue is like [CMTagGetOSTypeValue] but returns an error
// instead of panicking if CMTagGetOSTypeValue is unavailable at run time.
func TryCMTagGetOSTypeValue(tag CMTag) (uint32, error) {
	if _cMTagGetOSTypeValue == nil {
		return 0, symbolCallError("CMTagGetOSTypeValue", "14.0", _cMTagGetOSTypeValueErr)
	}
	return _cMTagGetOSTypeValue(tag), nil
}

// CMTagGetOSTypeValue retrieves a tag’s value for use by the operating system.
//
// It panics if CMTagGetOSTypeValue is unavailable at run time;
// use [TryCMTagGetOSTypeValue] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagGetOSTypeValue
func CMTagGetOSTypeValue(tag CMTag) uint32 {
	result, callErr := TryCMTagGetOSTypeValue(tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagGetSInt64Value func(tag CMTag) int64
var _cMTagGetSInt64ValueErr error

// TryCMTagGetSInt64Value is like [CMTagGetSInt64Value] but returns an error
// instead of panicking if CMTagGetSInt64Value is unavailable at run time.
func TryCMTagGetSInt64Value(tag CMTag) (int64, error) {
	if _cMTagGetSInt64Value == nil {
		return 0, symbolCallError("CMTagGetSInt64Value", "14.0", _cMTagGetSInt64ValueErr)
	}
	return _cMTagGetSInt64Value(tag), nil
}

// CMTagGetSInt64Value retrieves a tag’s value as a signed 64-bit integer.
//
// It panics if CMTagGetSInt64Value is unavailable at run time;
// use [TryCMTagGetSInt64Value] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagGetSInt64Value
func CMTagGetSInt64Value(tag CMTag) int64 {
	result, callErr := TryCMTagGetSInt64Value(tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagGetValueDataType func(tag CMTag) CMTagDataType
var _cMTagGetValueDataTypeErr error

// TryCMTagGetValueDataType is like [CMTagGetValueDataType] but returns an error
// instead of panicking if CMTagGetValueDataType is unavailable at run time.
func TryCMTagGetValueDataType(tag CMTag) (CMTagDataType, error) {
	if _cMTagGetValueDataType == nil {
		return *new(CMTagDataType), symbolCallError("CMTagGetValueDataType", "14.0", _cMTagGetValueDataTypeErr)
	}
	return _cMTagGetValueDataType(tag), nil
}

// CMTagGetValueDataType retrieves the data type of a tag.
//
// It panics if CMTagGetValueDataType is unavailable at run time;
// use [TryCMTagGetValueDataType] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagGetValueDataType
func CMTagGetValueDataType(tag CMTag) CMTagDataType {
	result, callErr := TryCMTagGetValueDataType(tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagHasFlagsValue func(tag CMTag) bool
var _cMTagHasFlagsValueErr error

// TryCMTagHasFlagsValue is like [CMTagHasFlagsValue] but returns an error
// instead of panicking if CMTagHasFlagsValue is unavailable at run time.
func TryCMTagHasFlagsValue(tag CMTag) (bool, error) {
	if _cMTagHasFlagsValue == nil {
		return false, symbolCallError("CMTagHasFlagsValue", "14.0", _cMTagHasFlagsValueErr)
	}
	return _cMTagHasFlagsValue(tag), nil
}

// CMTagHasFlagsValue whether a given tag contains a value for a 64-bit flag field.
//
// It panics if CMTagHasFlagsValue is unavailable at run time;
// use [TryCMTagHasFlagsValue] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagHasFlagsValue
func CMTagHasFlagsValue(tag CMTag) bool {
	result, callErr := TryCMTagHasFlagsValue(tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagHasFloat64Value func(tag CMTag) bool
var _cMTagHasFloat64ValueErr error

// TryCMTagHasFloat64Value is like [CMTagHasFloat64Value] but returns an error
// instead of panicking if CMTagHasFloat64Value is unavailable at run time.
func TryCMTagHasFloat64Value(tag CMTag) (bool, error) {
	if _cMTagHasFloat64Value == nil {
		return false, symbolCallError("CMTagHasFloat64Value", "14.0", _cMTagHasFloat64ValueErr)
	}
	return _cMTagHasFloat64Value(tag), nil
}

// CMTagHasFloat64Value whether a given tag contains a value for a 64-bit floating point number.
//
// It panics if CMTagHasFloat64Value is unavailable at run time;
// use [TryCMTagHasFloat64Value] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagHasFloat64Value
func CMTagHasFloat64Value(tag CMTag) bool {
	result, callErr := TryCMTagHasFloat64Value(tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagHasOSTypeValue func(tag CMTag) bool
var _cMTagHasOSTypeValueErr error

// TryCMTagHasOSTypeValue is like [CMTagHasOSTypeValue] but returns an error
// instead of panicking if CMTagHasOSTypeValue is unavailable at run time.
func TryCMTagHasOSTypeValue(tag CMTag) (bool, error) {
	if _cMTagHasOSTypeValue == nil {
		return false, symbolCallError("CMTagHasOSTypeValue", "14.0", _cMTagHasOSTypeValueErr)
	}
	return _cMTagHasOSTypeValue(tag), nil
}

// CMTagHasOSTypeValue whether a given tag contains a value for use by the operating system.
//
// It panics if CMTagHasOSTypeValue is unavailable at run time;
// use [TryCMTagHasOSTypeValue] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagHasOSTypeValue
func CMTagHasOSTypeValue(tag CMTag) bool {
	result, callErr := TryCMTagHasOSTypeValue(tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagHasSInt64Value func(tag CMTag) bool
var _cMTagHasSInt64ValueErr error

// TryCMTagHasSInt64Value is like [CMTagHasSInt64Value] but returns an error
// instead of panicking if CMTagHasSInt64Value is unavailable at run time.
func TryCMTagHasSInt64Value(tag CMTag) (bool, error) {
	if _cMTagHasSInt64Value == nil {
		return false, symbolCallError("CMTagHasSInt64Value", "14.0", _cMTagHasSInt64ValueErr)
	}
	return _cMTagHasSInt64Value(tag), nil
}

// CMTagHasSInt64Value whether a given tag contains a value for a signed 64-bit integer.
//
// It panics if CMTagHasSInt64Value is unavailable at run time;
// use [TryCMTagHasSInt64Value] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagHasSInt64Value
func CMTagHasSInt64Value(tag CMTag) bool {
	result, callErr := TryCMTagHasSInt64Value(tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagHash func(tag CMTag) uint
var _cMTagHashErr error

// TryCMTagHash is like [CMTagHash] but returns an error
// instead of panicking if CMTagHash is unavailable at run time.
func TryCMTagHash(tag CMTag) (uint, error) {
	if _cMTagHash == nil {
		return 0, symbolCallError("CMTagHash", "14.0", _cMTagHashErr)
	}
	return _cMTagHash(tag), nil
}

// CMTagHash generates a hash identifier for a tag.
//
// It panics if CMTagHash is unavailable at run time;
// use [TryCMTagHash] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagHash
func CMTagHash(tag CMTag) uint {
	result, callErr := TryCMTagHash(tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagMakeFromDictionary func(dict corefoundation.CFDictionaryRef) CMTag
var _cMTagMakeFromDictionaryErr error

// TryCMTagMakeFromDictionary is like [CMTagMakeFromDictionary] but returns an error
// instead of panicking if CMTagMakeFromDictionary is unavailable at run time.
func TryCMTagMakeFromDictionary(dict corefoundation.CFDictionaryRef) (CMTag, error) {
	if _cMTagMakeFromDictionary == nil {
		return CMTag{}, symbolCallError("CMTagMakeFromDictionary", "14.0", _cMTagMakeFromDictionaryErr)
	}
	return _cMTagMakeFromDictionary(dict), nil
}

// CMTagMakeFromDictionary create a new tag from a dictionary object.
//
// It panics if CMTagMakeFromDictionary is unavailable at run time;
// use [TryCMTagMakeFromDictionary] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagMakeFromDictionary
func CMTagMakeFromDictionary(dict corefoundation.CFDictionaryRef) CMTag {
	result, callErr := TryCMTagMakeFromDictionary(dict)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagMakeWithFlagsValue func(category CMTagCategory, flagsForTag uint64) CMTag
var _cMTagMakeWithFlagsValueErr error

// TryCMTagMakeWithFlagsValue is like [CMTagMakeWithFlagsValue] but returns an error
// instead of panicking if CMTagMakeWithFlagsValue is unavailable at run time.
func TryCMTagMakeWithFlagsValue(category CMTagCategory, flagsForTag uint64) (CMTag, error) {
	if _cMTagMakeWithFlagsValue == nil {
		return CMTag{}, symbolCallError("CMTagMakeWithFlagsValue", "14.0", _cMTagMakeWithFlagsValueErr)
	}
	return _cMTagMakeWithFlagsValue(category, flagsForTag), nil
}

// CMTagMakeWithFlagsValue creates a new tag with a given category and a value interpreted as a 64-bit flag field.
//
// It panics if CMTagMakeWithFlagsValue is unavailable at run time;
// use [TryCMTagMakeWithFlagsValue] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagMakeWithFlagsValue
func CMTagMakeWithFlagsValue(category CMTagCategory, flagsForTag uint64) CMTag {
	result, callErr := TryCMTagMakeWithFlagsValue(category, flagsForTag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagMakeWithFloat64Value func(category CMTagCategory, value float64) CMTag
var _cMTagMakeWithFloat64ValueErr error

// TryCMTagMakeWithFloat64Value is like [CMTagMakeWithFloat64Value] but returns an error
// instead of panicking if CMTagMakeWithFloat64Value is unavailable at run time.
func TryCMTagMakeWithFloat64Value(category CMTagCategory, value float64) (CMTag, error) {
	if _cMTagMakeWithFloat64Value == nil {
		return CMTag{}, symbolCallError("CMTagMakeWithFloat64Value", "14.0", _cMTagMakeWithFloat64ValueErr)
	}
	return _cMTagMakeWithFloat64Value(category, value), nil
}

// CMTagMakeWithFloat64Value creates a new tag with a given category and a 64-bit floating point value.
//
// It panics if CMTagMakeWithFloat64Value is unavailable at run time;
// use [TryCMTagMakeWithFloat64Value] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagMakeWithFloat64Value
func CMTagMakeWithFloat64Value(category CMTagCategory, value float64) CMTag {
	result, callErr := TryCMTagMakeWithFloat64Value(category, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagMakeWithOSTypeValue func(category CMTagCategory, value uint32) CMTag
var _cMTagMakeWithOSTypeValueErr error

// TryCMTagMakeWithOSTypeValue is like [CMTagMakeWithOSTypeValue] but returns an error
// instead of panicking if CMTagMakeWithOSTypeValue is unavailable at run time.
func TryCMTagMakeWithOSTypeValue(category CMTagCategory, value uint32) (CMTag, error) {
	if _cMTagMakeWithOSTypeValue == nil {
		return CMTag{}, symbolCallError("CMTagMakeWithOSTypeValue", "14.0", _cMTagMakeWithOSTypeValueErr)
	}
	return _cMTagMakeWithOSTypeValue(category, value), nil
}

// CMTagMakeWithOSTypeValue creates a new tag with a given category and a 64-bit value for use by the framework.
//
// It panics if CMTagMakeWithOSTypeValue is unavailable at run time;
// use [TryCMTagMakeWithOSTypeValue] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagMakeWithOSTypeValue
func CMTagMakeWithOSTypeValue(category CMTagCategory, value uint32) CMTag {
	result, callErr := TryCMTagMakeWithOSTypeValue(category, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTagMakeWithSInt64Value func(category CMTagCategory, value int64) CMTag
var _cMTagMakeWithSInt64ValueErr error

// TryCMTagMakeWithSInt64Value is like [CMTagMakeWithSInt64Value] but returns an error
// instead of panicking if CMTagMakeWithSInt64Value is unavailable at run time.
func TryCMTagMakeWithSInt64Value(category CMTagCategory, value int64) (CMTag, error) {
	if _cMTagMakeWithSInt64Value == nil {
		return CMTag{}, symbolCallError("CMTagMakeWithSInt64Value", "14.0", _cMTagMakeWithSInt64ValueErr)
	}
	return _cMTagMakeWithSInt64Value(category, value), nil
}

// CMTagMakeWithSInt64Value creates a new tag with a given category and a 64-bit signed integer.
//
// It panics if CMTagMakeWithSInt64Value is unavailable at run time;
// use [TryCMTagMakeWithSInt64Value] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTagMakeWithSInt64Value
func CMTagMakeWithSInt64Value(category CMTagCategory, value int64) CMTag {
	result, callErr := TryCMTagMakeWithSInt64Value(category, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTaggedBufferGroupCreate func(allocator corefoundation.CFAllocatorRef, tagCollections corefoundation.CFArrayRef, buffers corefoundation.CFArrayRef, groupOut *CMTaggedBufferGroupRef) int32
var _cMTaggedBufferGroupCreateErr error

// TryCMTaggedBufferGroupCreate is like [CMTaggedBufferGroupCreate] but returns an error
// instead of panicking if CMTaggedBufferGroupCreate is unavailable at run time.
func TryCMTaggedBufferGroupCreate(allocator corefoundation.CFAllocatorRef, tagCollections corefoundation.CFArrayRef, buffers corefoundation.CFArrayRef, groupOut *CMTaggedBufferGroupRef) (int32, error) {
	if _cMTaggedBufferGroupCreate == nil {
		return 0, symbolCallError("CMTaggedBufferGroupCreate", "14.0", _cMTaggedBufferGroupCreateErr)
	}
	return _cMTaggedBufferGroupCreate(allocator, tagCollections, buffers, groupOut), nil
}

// CMTaggedBufferGroupCreate creates a new tagged buffer group from a pair of buffers and the tags to associate with them.
//
// It panics if CMTaggedBufferGroupCreate is unavailable at run time;
// use [TryCMTaggedBufferGroupCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTaggedBufferGroupCreate
func CMTaggedBufferGroupCreate(allocator corefoundation.CFAllocatorRef, tagCollections corefoundation.CFArrayRef, buffers corefoundation.CFArrayRef, groupOut *CMTaggedBufferGroupRef) int32 {
	result, callErr := TryCMTaggedBufferGroupCreate(allocator, tagCollections, buffers, groupOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTaggedBufferGroupCreateCombined func(allocator corefoundation.CFAllocatorRef, taggedBufferGroups corefoundation.CFArrayRef, groupOut *CMTaggedBufferGroupRef) int32
var _cMTaggedBufferGroupCreateCombinedErr error

// TryCMTaggedBufferGroupCreateCombined is like [CMTaggedBufferGroupCreateCombined] but returns an error
// instead of panicking if CMTaggedBufferGroupCreateCombined is unavailable at run time.
func TryCMTaggedBufferGroupCreateCombined(allocator corefoundation.CFAllocatorRef, taggedBufferGroups corefoundation.CFArrayRef, groupOut *CMTaggedBufferGroupRef) (int32, error) {
	if _cMTaggedBufferGroupCreateCombined == nil {
		return 0, symbolCallError("CMTaggedBufferGroupCreateCombined", "14.0", _cMTaggedBufferGroupCreateCombinedErr)
	}
	return _cMTaggedBufferGroupCreateCombined(allocator, taggedBufferGroups, groupOut), nil
}

// CMTaggedBufferGroupCreateCombined creates a new tagged buffer group from an array of existing tagged buffer groups.
//
// It panics if CMTaggedBufferGroupCreateCombined is unavailable at run time;
// use [TryCMTaggedBufferGroupCreateCombined] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTaggedBufferGroupCreateCombined
func CMTaggedBufferGroupCreateCombined(allocator corefoundation.CFAllocatorRef, taggedBufferGroups corefoundation.CFArrayRef, groupOut *CMTaggedBufferGroupRef) int32 {
	result, callErr := TryCMTaggedBufferGroupCreateCombined(allocator, taggedBufferGroups, groupOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroup func(allocator corefoundation.CFAllocatorRef, taggedBufferGroup CMTaggedBufferGroupRef, formatDescriptionOut *CMTaggedBufferGroupFormatDescriptionRef) int32
var _cMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupErr error

// TryCMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroup is like [CMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroup] but returns an error
// instead of panicking if CMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroup is unavailable at run time.
func TryCMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroup(allocator corefoundation.CFAllocatorRef, taggedBufferGroup CMTaggedBufferGroupRef, formatDescriptionOut *CMTaggedBufferGroupFormatDescriptionRef) (int32, error) {
	if _cMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroup == nil {
		return 0, symbolCallError("CMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroup", "14.0", _cMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupErr)
	}
	return _cMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroup(allocator, taggedBufferGroup, formatDescriptionOut), nil
}

// CMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroup creates a new format description for a tagged buffer group.
//
// It panics if CMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroup is unavailable at run time;
// use [TryCMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroup] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroup
func CMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroup(allocator corefoundation.CFAllocatorRef, taggedBufferGroup CMTaggedBufferGroupRef, formatDescriptionOut *CMTaggedBufferGroupFormatDescriptionRef) int32 {
	result, callErr := TryCMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroup(allocator, taggedBufferGroup, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensions func(allocator corefoundation.CFAllocatorRef, taggedBufferGroup CMTaggedBufferGroupRef, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMTaggedBufferGroupFormatDescriptionRef) int32
var _cMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensionsErr error

// TryCMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensions is like [CMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensions] but returns an error
// instead of panicking if CMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensions is unavailable at run time.
func TryCMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensions(allocator corefoundation.CFAllocatorRef, taggedBufferGroup CMTaggedBufferGroupRef, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMTaggedBufferGroupFormatDescriptionRef) (int32, error) {
	if _cMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensions == nil {
		return 0, symbolCallError("CMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensions", "26.0", _cMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensionsErr)
	}
	return _cMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensions(allocator, taggedBufferGroup, extensions, formatDescriptionOut), nil
}

// CMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensions.
//
// It panics if CMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensions is unavailable at run time;
// use [TryCMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensions] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensions
func CMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensions(allocator corefoundation.CFAllocatorRef, taggedBufferGroup CMTaggedBufferGroupRef, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMTaggedBufferGroupFormatDescriptionRef) int32 {
	result, callErr := TryCMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensions(allocator, taggedBufferGroup, extensions, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroup func(desc CMTaggedBufferGroupFormatDescriptionRef, taggedBufferGroup CMTaggedBufferGroupRef) bool
var _cMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroupErr error

// TryCMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroup is like [CMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroup] but returns an error
// instead of panicking if CMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroup is unavailable at run time.
func TryCMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroup(desc CMTaggedBufferGroupFormatDescriptionRef, taggedBufferGroup CMTaggedBufferGroupRef) (bool, error) {
	if _cMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroup == nil {
		return false, symbolCallError("CMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroup", "14.0", _cMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroupErr)
	}
	return _cMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroup(desc, taggedBufferGroup), nil
}

// CMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroup checks to see if a tagged buffer group’s format matches an existing format description.
//
// It panics if CMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroup is unavailable at run time;
// use [TryCMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroup] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroup
func CMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroup(desc CMTaggedBufferGroupFormatDescriptionRef, taggedBufferGroup CMTaggedBufferGroupRef) bool {
	result, callErr := TryCMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroup(desc, taggedBufferGroup)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTaggedBufferGroupGetCMSampleBufferAtIndex func(group CMTaggedBufferGroupRef, index int) CMSampleBufferRef
var _cMTaggedBufferGroupGetCMSampleBufferAtIndexErr error

// TryCMTaggedBufferGroupGetCMSampleBufferAtIndex is like [CMTaggedBufferGroupGetCMSampleBufferAtIndex] but returns an error
// instead of panicking if CMTaggedBufferGroupGetCMSampleBufferAtIndex is unavailable at run time.
func TryCMTaggedBufferGroupGetCMSampleBufferAtIndex(group CMTaggedBufferGroupRef, index int) (CMSampleBufferRef, error) {
	if _cMTaggedBufferGroupGetCMSampleBufferAtIndex == nil {
		return *new(CMSampleBufferRef), symbolCallError("CMTaggedBufferGroupGetCMSampleBufferAtIndex", "14.0", _cMTaggedBufferGroupGetCMSampleBufferAtIndexErr)
	}
	return _cMTaggedBufferGroupGetCMSampleBufferAtIndex(group, index), nil
}

// CMTaggedBufferGroupGetCMSampleBufferAtIndex gets the sample buffer at a given index in the buffer group.
//
// It panics if CMTaggedBufferGroupGetCMSampleBufferAtIndex is unavailable at run time;
// use [TryCMTaggedBufferGroupGetCMSampleBufferAtIndex] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTaggedBufferGroupGetCMSampleBufferAtIndex
func CMTaggedBufferGroupGetCMSampleBufferAtIndex(group CMTaggedBufferGroupRef, index int) CMSampleBufferRef {
	result, callErr := TryCMTaggedBufferGroupGetCMSampleBufferAtIndex(group, index)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTaggedBufferGroupGetCMSampleBufferForTag func(group CMTaggedBufferGroupRef, tag CMTag, indexOut *int) CMSampleBufferRef
var _cMTaggedBufferGroupGetCMSampleBufferForTagErr error

// TryCMTaggedBufferGroupGetCMSampleBufferForTag is like [CMTaggedBufferGroupGetCMSampleBufferForTag] but returns an error
// instead of panicking if CMTaggedBufferGroupGetCMSampleBufferForTag is unavailable at run time.
func TryCMTaggedBufferGroupGetCMSampleBufferForTag(group CMTaggedBufferGroupRef, tag CMTag, indexOut *int) (CMSampleBufferRef, error) {
	if _cMTaggedBufferGroupGetCMSampleBufferForTag == nil {
		return *new(CMSampleBufferRef), symbolCallError("CMTaggedBufferGroupGetCMSampleBufferForTag", "14.0", _cMTaggedBufferGroupGetCMSampleBufferForTagErr)
	}
	return _cMTaggedBufferGroupGetCMSampleBufferForTag(group, tag, indexOut), nil
}

// CMTaggedBufferGroupGetCMSampleBufferForTag gets the single sample buffer in a group which contains a given tag, if present.
//
// It panics if CMTaggedBufferGroupGetCMSampleBufferForTag is unavailable at run time;
// use [TryCMTaggedBufferGroupGetCMSampleBufferForTag] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTaggedBufferGroupGetCMSampleBufferForTag
func CMTaggedBufferGroupGetCMSampleBufferForTag(group CMTaggedBufferGroupRef, tag CMTag, indexOut *int) CMSampleBufferRef {
	result, callErr := TryCMTaggedBufferGroupGetCMSampleBufferForTag(group, tag, indexOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTaggedBufferGroupGetCMSampleBufferForTagCollection func(group CMTaggedBufferGroupRef, tagCollection CMTagCollectionRef, indexOut *int) CMSampleBufferRef
var _cMTaggedBufferGroupGetCMSampleBufferForTagCollectionErr error

// TryCMTaggedBufferGroupGetCMSampleBufferForTagCollection is like [CMTaggedBufferGroupGetCMSampleBufferForTagCollection] but returns an error
// instead of panicking if CMTaggedBufferGroupGetCMSampleBufferForTagCollection is unavailable at run time.
func TryCMTaggedBufferGroupGetCMSampleBufferForTagCollection(group CMTaggedBufferGroupRef, tagCollection CMTagCollectionRef, indexOut *int) (CMSampleBufferRef, error) {
	if _cMTaggedBufferGroupGetCMSampleBufferForTagCollection == nil {
		return *new(CMSampleBufferRef), symbolCallError("CMTaggedBufferGroupGetCMSampleBufferForTagCollection", "14.0", _cMTaggedBufferGroupGetCMSampleBufferForTagCollectionErr)
	}
	return _cMTaggedBufferGroupGetCMSampleBufferForTagCollection(group, tagCollection, indexOut), nil
}

// CMTaggedBufferGroupGetCMSampleBufferForTagCollection gets the single sample buffer in a group which contains a given tag collection, if present.
//
// It panics if CMTaggedBufferGroupGetCMSampleBufferForTagCollection is unavailable at run time;
// use [TryCMTaggedBufferGroupGetCMSampleBufferForTagCollection] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTaggedBufferGroupGetCMSampleBufferForTagCollection
func CMTaggedBufferGroupGetCMSampleBufferForTagCollection(group CMTaggedBufferGroupRef, tagCollection CMTagCollectionRef, indexOut *int) CMSampleBufferRef {
	result, callErr := TryCMTaggedBufferGroupGetCMSampleBufferForTagCollection(group, tagCollection, indexOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTaggedBufferGroupGetCVPixelBufferAtIndex func(group CMTaggedBufferGroupRef, index int) corevideo.CVPixelBufferRef
var _cMTaggedBufferGroupGetCVPixelBufferAtIndexErr error

// TryCMTaggedBufferGroupGetCVPixelBufferAtIndex is like [CMTaggedBufferGroupGetCVPixelBufferAtIndex] but returns an error
// instead of panicking if CMTaggedBufferGroupGetCVPixelBufferAtIndex is unavailable at run time.
func TryCMTaggedBufferGroupGetCVPixelBufferAtIndex(group CMTaggedBufferGroupRef, index int) (corevideo.CVPixelBufferRef, error) {
	if _cMTaggedBufferGroupGetCVPixelBufferAtIndex == nil {
		return *new(corevideo.CVPixelBufferRef), symbolCallError("CMTaggedBufferGroupGetCVPixelBufferAtIndex", "14.0", _cMTaggedBufferGroupGetCVPixelBufferAtIndexErr)
	}
	return _cMTaggedBufferGroupGetCVPixelBufferAtIndex(group, index), nil
}

// CMTaggedBufferGroupGetCVPixelBufferAtIndex gets the pixel buffer at a given index in the buffer group.
//
// It panics if CMTaggedBufferGroupGetCVPixelBufferAtIndex is unavailable at run time;
// use [TryCMTaggedBufferGroupGetCVPixelBufferAtIndex] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTaggedBufferGroupGetCVPixelBufferAtIndex
func CMTaggedBufferGroupGetCVPixelBufferAtIndex(group CMTaggedBufferGroupRef, index int) corevideo.CVPixelBufferRef {
	result, callErr := TryCMTaggedBufferGroupGetCVPixelBufferAtIndex(group, index)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTaggedBufferGroupGetCVPixelBufferForTag func(group CMTaggedBufferGroupRef, tag CMTag, indexOut *int) corevideo.CVPixelBufferRef
var _cMTaggedBufferGroupGetCVPixelBufferForTagErr error

// TryCMTaggedBufferGroupGetCVPixelBufferForTag is like [CMTaggedBufferGroupGetCVPixelBufferForTag] but returns an error
// instead of panicking if CMTaggedBufferGroupGetCVPixelBufferForTag is unavailable at run time.
func TryCMTaggedBufferGroupGetCVPixelBufferForTag(group CMTaggedBufferGroupRef, tag CMTag, indexOut *int) (corevideo.CVPixelBufferRef, error) {
	if _cMTaggedBufferGroupGetCVPixelBufferForTag == nil {
		return *new(corevideo.CVPixelBufferRef), symbolCallError("CMTaggedBufferGroupGetCVPixelBufferForTag", "14.0", _cMTaggedBufferGroupGetCVPixelBufferForTagErr)
	}
	return _cMTaggedBufferGroupGetCVPixelBufferForTag(group, tag, indexOut), nil
}

// CMTaggedBufferGroupGetCVPixelBufferForTag gets the single pixel buffer in a group which contains a given tag, if present.
//
// It panics if CMTaggedBufferGroupGetCVPixelBufferForTag is unavailable at run time;
// use [TryCMTaggedBufferGroupGetCVPixelBufferForTag] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTaggedBufferGroupGetCVPixelBufferForTag
func CMTaggedBufferGroupGetCVPixelBufferForTag(group CMTaggedBufferGroupRef, tag CMTag, indexOut *int) corevideo.CVPixelBufferRef {
	result, callErr := TryCMTaggedBufferGroupGetCVPixelBufferForTag(group, tag, indexOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTaggedBufferGroupGetCVPixelBufferForTagCollection func(group CMTaggedBufferGroupRef, tagCollection CMTagCollectionRef, indexOut *int) corevideo.CVPixelBufferRef
var _cMTaggedBufferGroupGetCVPixelBufferForTagCollectionErr error

// TryCMTaggedBufferGroupGetCVPixelBufferForTagCollection is like [CMTaggedBufferGroupGetCVPixelBufferForTagCollection] but returns an error
// instead of panicking if CMTaggedBufferGroupGetCVPixelBufferForTagCollection is unavailable at run time.
func TryCMTaggedBufferGroupGetCVPixelBufferForTagCollection(group CMTaggedBufferGroupRef, tagCollection CMTagCollectionRef, indexOut *int) (corevideo.CVPixelBufferRef, error) {
	if _cMTaggedBufferGroupGetCVPixelBufferForTagCollection == nil {
		return *new(corevideo.CVPixelBufferRef), symbolCallError("CMTaggedBufferGroupGetCVPixelBufferForTagCollection", "14.0", _cMTaggedBufferGroupGetCVPixelBufferForTagCollectionErr)
	}
	return _cMTaggedBufferGroupGetCVPixelBufferForTagCollection(group, tagCollection, indexOut), nil
}

// CMTaggedBufferGroupGetCVPixelBufferForTagCollection gets the single pixel buffer in a group which contains a given tag collection, if present.
//
// It panics if CMTaggedBufferGroupGetCVPixelBufferForTagCollection is unavailable at run time;
// use [TryCMTaggedBufferGroupGetCVPixelBufferForTagCollection] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTaggedBufferGroupGetCVPixelBufferForTagCollection
func CMTaggedBufferGroupGetCVPixelBufferForTagCollection(group CMTaggedBufferGroupRef, tagCollection CMTagCollectionRef, indexOut *int) corevideo.CVPixelBufferRef {
	result, callErr := TryCMTaggedBufferGroupGetCVPixelBufferForTagCollection(group, tagCollection, indexOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTaggedBufferGroupGetCount func(group CMTaggedBufferGroupRef) CMItemCount
var _cMTaggedBufferGroupGetCountErr error

// TryCMTaggedBufferGroupGetCount is like [CMTaggedBufferGroupGetCount] but returns an error
// instead of panicking if CMTaggedBufferGroupGetCount is unavailable at run time.
func TryCMTaggedBufferGroupGetCount(group CMTaggedBufferGroupRef) (CMItemCount, error) {
	if _cMTaggedBufferGroupGetCount == nil {
		return *new(CMItemCount), symbolCallError("CMTaggedBufferGroupGetCount", "14.0", _cMTaggedBufferGroupGetCountErr)
	}
	return _cMTaggedBufferGroupGetCount(group), nil
}

// CMTaggedBufferGroupGetCount gets the number of buffers contained within a tagged buffer group.
//
// It panics if CMTaggedBufferGroupGetCount is unavailable at run time;
// use [TryCMTaggedBufferGroupGetCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTaggedBufferGroupGetCount
func CMTaggedBufferGroupGetCount(group CMTaggedBufferGroupRef) CMItemCount {
	result, callErr := TryCMTaggedBufferGroupGetCount(group)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTaggedBufferGroupGetNumberOfMatchesForTagCollection func(group CMTaggedBufferGroupRef, tagCollection CMTagCollectionRef) CMItemCount
var _cMTaggedBufferGroupGetNumberOfMatchesForTagCollectionErr error

// TryCMTaggedBufferGroupGetNumberOfMatchesForTagCollection is like [CMTaggedBufferGroupGetNumberOfMatchesForTagCollection] but returns an error
// instead of panicking if CMTaggedBufferGroupGetNumberOfMatchesForTagCollection is unavailable at run time.
func TryCMTaggedBufferGroupGetNumberOfMatchesForTagCollection(group CMTaggedBufferGroupRef, tagCollection CMTagCollectionRef) (CMItemCount, error) {
	if _cMTaggedBufferGroupGetNumberOfMatchesForTagCollection == nil {
		return *new(CMItemCount), symbolCallError("CMTaggedBufferGroupGetNumberOfMatchesForTagCollection", "14.0", _cMTaggedBufferGroupGetNumberOfMatchesForTagCollectionErr)
	}
	return _cMTaggedBufferGroupGetNumberOfMatchesForTagCollection(group, tagCollection), nil
}

// CMTaggedBufferGroupGetNumberOfMatchesForTagCollection gets the number of buffers in the group associated with a given tag collection.
//
// It panics if CMTaggedBufferGroupGetNumberOfMatchesForTagCollection is unavailable at run time;
// use [TryCMTaggedBufferGroupGetNumberOfMatchesForTagCollection] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTaggedBufferGroupGetNumberOfMatchesForTagCollection
func CMTaggedBufferGroupGetNumberOfMatchesForTagCollection(group CMTaggedBufferGroupRef, tagCollection CMTagCollectionRef) CMItemCount {
	result, callErr := TryCMTaggedBufferGroupGetNumberOfMatchesForTagCollection(group, tagCollection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTaggedBufferGroupGetTagCollectionAtIndex func(group CMTaggedBufferGroupRef, index int) CMTagCollectionRef
var _cMTaggedBufferGroupGetTagCollectionAtIndexErr error

// TryCMTaggedBufferGroupGetTagCollectionAtIndex is like [CMTaggedBufferGroupGetTagCollectionAtIndex] but returns an error
// instead of panicking if CMTaggedBufferGroupGetTagCollectionAtIndex is unavailable at run time.
func TryCMTaggedBufferGroupGetTagCollectionAtIndex(group CMTaggedBufferGroupRef, index int) (CMTagCollectionRef, error) {
	if _cMTaggedBufferGroupGetTagCollectionAtIndex == nil {
		return *new(CMTagCollectionRef), symbolCallError("CMTaggedBufferGroupGetTagCollectionAtIndex", "14.0", _cMTaggedBufferGroupGetTagCollectionAtIndexErr)
	}
	return _cMTaggedBufferGroupGetTagCollectionAtIndex(group, index), nil
}

// CMTaggedBufferGroupGetTagCollectionAtIndex gets the collection of tags for a buffer at a given index in the group.
//
// It panics if CMTaggedBufferGroupGetTagCollectionAtIndex is unavailable at run time;
// use [TryCMTaggedBufferGroupGetTagCollectionAtIndex] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTaggedBufferGroupGetTagCollectionAtIndex
func CMTaggedBufferGroupGetTagCollectionAtIndex(group CMTaggedBufferGroupRef, index int) CMTagCollectionRef {
	result, callErr := TryCMTaggedBufferGroupGetTagCollectionAtIndex(group, index)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTaggedBufferGroupGetTypeID func() uint
var _cMTaggedBufferGroupGetTypeIDErr error

// TryCMTaggedBufferGroupGetTypeID is like [CMTaggedBufferGroupGetTypeID] but returns an error
// instead of panicking if CMTaggedBufferGroupGetTypeID is unavailable at run time.
func TryCMTaggedBufferGroupGetTypeID() (uint, error) {
	if _cMTaggedBufferGroupGetTypeID == nil {
		return 0, symbolCallError("CMTaggedBufferGroupGetTypeID", "14.0", _cMTaggedBufferGroupGetTypeIDErr)
	}
	return _cMTaggedBufferGroupGetTypeID(), nil
}

// CMTaggedBufferGroupGetTypeID gets the internal type ID for a tagged buffer group.
//
// It panics if CMTaggedBufferGroupGetTypeID is unavailable at run time;
// use [TryCMTaggedBufferGroupGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTaggedBufferGroupGetTypeID
func CMTaggedBufferGroupGetTypeID() uint {
	result, callErr := TryCMTaggedBufferGroupGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBuffer func(allocator corefoundation.CFAllocatorRef, textFormatDescription CMTextFormatDescriptionRef, flavor CMTextDescriptionFlavor, blockBufferOut *uintptr) int32
var _cMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBufferErr error

// TryCMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBuffer is like [CMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBuffer] but returns an error
// instead of panicking if CMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBuffer is unavailable at run time.
func TryCMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, textFormatDescription CMTextFormatDescriptionRef, flavor CMTextDescriptionFlavor, blockBufferOut *uintptr) (int32, error) {
	if _cMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBuffer == nil {
		return 0, symbolCallError("CMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBuffer", "10.10", _cMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBufferErr)
	}
	return _cMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBuffer(allocator, textFormatDescription, flavor, blockBufferOut), nil
}

// CMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBuffer copies the contents of a text format description to a buffer in big-endian byte order.
//
// It panics if CMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBuffer is unavailable at run time;
// use [TryCMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBuffer(allocator:textFormatDescription:flavor:blockBufferOut:)
func CMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, textFormatDescription CMTextFormatDescriptionRef, flavor CMTextDescriptionFlavor, blockBufferOut *uintptr) int32 {
	result, callErr := TryCMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBuffer(allocator, textFormatDescription, flavor, blockBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBuffer func(allocator corefoundation.CFAllocatorRef, textDescriptionBlockBuffer CMBlockBufferRef, flavor CMTextDescriptionFlavor, mediaType CMMediaType, formatDescriptionOut *CMTextFormatDescriptionRef) int32
var _cMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBufferErr error

// TryCMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBuffer is like [CMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBuffer] but returns an error
// instead of panicking if CMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBuffer is unavailable at run time.
func TryCMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, textDescriptionBlockBuffer CMBlockBufferRef, flavor CMTextDescriptionFlavor, mediaType CMMediaType, formatDescriptionOut *CMTextFormatDescriptionRef) (int32, error) {
	if _cMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBuffer == nil {
		return 0, symbolCallError("CMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBuffer", "10.10", _cMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBufferErr)
	}
	return _cMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBuffer(allocator, textDescriptionBlockBuffer, flavor, mediaType, formatDescriptionOut), nil
}

// CMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBuffer creates a text format description from a big-endian text description structure inside a buffer.
//
// It panics if CMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBuffer is unavailable at run time;
// use [TryCMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBuffer(allocator:bigEndianTextDescriptionBlockBuffer:flavor:mediaType:formatDescriptionOut:)
func CMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, textDescriptionBlockBuffer CMBlockBufferRef, flavor CMTextDescriptionFlavor, mediaType CMMediaType, formatDescriptionOut *CMTextFormatDescriptionRef) int32 {
	result, callErr := TryCMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBuffer(allocator, textDescriptionBlockBuffer, flavor, mediaType, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTextFormatDescriptionCreateFromBigEndianTextDescriptionData func(allocator corefoundation.CFAllocatorRef, textDescriptionData *byte, size uintptr, flavor CMTextDescriptionFlavor, mediaType CMMediaType, formatDescriptionOut *CMTextFormatDescriptionRef) int32
var _cMTextFormatDescriptionCreateFromBigEndianTextDescriptionDataErr error

// TryCMTextFormatDescriptionCreateFromBigEndianTextDescriptionData is like [CMTextFormatDescriptionCreateFromBigEndianTextDescriptionData] but returns an error
// instead of panicking if CMTextFormatDescriptionCreateFromBigEndianTextDescriptionData is unavailable at run time.
func TryCMTextFormatDescriptionCreateFromBigEndianTextDescriptionData(allocator corefoundation.CFAllocatorRef, textDescriptionData []byte, size uintptr, flavor CMTextDescriptionFlavor, mediaType CMMediaType, formatDescriptionOut *CMTextFormatDescriptionRef) (int32, error) {
	if _cMTextFormatDescriptionCreateFromBigEndianTextDescriptionData == nil {
		return 0, symbolCallError("CMTextFormatDescriptionCreateFromBigEndianTextDescriptionData", "10.10", _cMTextFormatDescriptionCreateFromBigEndianTextDescriptionDataErr)
	}
	return _cMTextFormatDescriptionCreateFromBigEndianTextDescriptionData(allocator, unsafe.SliceData(textDescriptionData), size, flavor, mediaType, formatDescriptionOut), nil
}

// CMTextFormatDescriptionCreateFromBigEndianTextDescriptionData creates a text format description from a big-endian text description structure.
//
// It panics if CMTextFormatDescriptionCreateFromBigEndianTextDescriptionData is unavailable at run time;
// use [TryCMTextFormatDescriptionCreateFromBigEndianTextDescriptionData] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTextFormatDescriptionCreateFromBigEndianTextDescriptionData(allocator:bigEndianTextDescriptionData:size:flavor:mediaType:formatDescriptionOut:)
func CMTextFormatDescriptionCreateFromBigEndianTextDescriptionData(allocator corefoundation.CFAllocatorRef, textDescriptionData []byte, size uintptr, flavor CMTextDescriptionFlavor, mediaType CMMediaType, formatDescriptionOut *CMTextFormatDescriptionRef) int32 {
	result, callErr := TryCMTextFormatDescriptionCreateFromBigEndianTextDescriptionData(allocator, textDescriptionData, size, flavor, mediaType, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTextFormatDescriptionGetDefaultStyle func(desc CMFormatDescriptionRef, localFontIDOut *uint16, boldOut *bool, italicOut *bool, underlineOut *bool, fontSizeOut *float64, colorComponentsOut float64) int32
var _cMTextFormatDescriptionGetDefaultStyleErr error

// TryCMTextFormatDescriptionGetDefaultStyle is like [CMTextFormatDescriptionGetDefaultStyle] but returns an error
// instead of panicking if CMTextFormatDescriptionGetDefaultStyle is unavailable at run time.
func TryCMTextFormatDescriptionGetDefaultStyle(desc CMFormatDescriptionRef, localFontIDOut *uint16, boldOut *bool, italicOut *bool, underlineOut *bool, fontSizeOut *float64, colorComponentsOut float64) (int32, error) {
	if _cMTextFormatDescriptionGetDefaultStyle == nil {
		return 0, symbolCallError("CMTextFormatDescriptionGetDefaultStyle", "10.7", _cMTextFormatDescriptionGetDefaultStyleErr)
	}
	return _cMTextFormatDescriptionGetDefaultStyle(desc, localFontIDOut, boldOut, italicOut, underlineOut, fontSizeOut, colorComponentsOut), nil
}

// CMTextFormatDescriptionGetDefaultStyle returns the default text style.
//
// It panics if CMTextFormatDescriptionGetDefaultStyle is unavailable at run time;
// use [TryCMTextFormatDescriptionGetDefaultStyle] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTextFormatDescriptionGetDefaultStyle(_:localFontIDOut:boldOut:italicOut:underlineOut:fontSizeOut:colorComponentsOut:)
func CMTextFormatDescriptionGetDefaultStyle(desc CMFormatDescriptionRef, localFontIDOut *uint16, boldOut *bool, italicOut *bool, underlineOut *bool, fontSizeOut *float64, colorComponentsOut float64) int32 {
	result, callErr := TryCMTextFormatDescriptionGetDefaultStyle(desc, localFontIDOut, boldOut, italicOut, underlineOut, fontSizeOut, colorComponentsOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTextFormatDescriptionGetDefaultTextBox func(desc CMFormatDescriptionRef, originIsAtTopLeft bool, heightOfTextTrack float64, defaultTextBoxOut *corefoundation.CGRect) int32
var _cMTextFormatDescriptionGetDefaultTextBoxErr error

// TryCMTextFormatDescriptionGetDefaultTextBox is like [CMTextFormatDescriptionGetDefaultTextBox] but returns an error
// instead of panicking if CMTextFormatDescriptionGetDefaultTextBox is unavailable at run time.
func TryCMTextFormatDescriptionGetDefaultTextBox(desc CMFormatDescriptionRef, originIsAtTopLeft bool, heightOfTextTrack float64, defaultTextBoxOut *corefoundation.CGRect) (int32, error) {
	if _cMTextFormatDescriptionGetDefaultTextBox == nil {
		return 0, symbolCallError("CMTextFormatDescriptionGetDefaultTextBox", "10.7", _cMTextFormatDescriptionGetDefaultTextBoxErr)
	}
	return _cMTextFormatDescriptionGetDefaultTextBox(desc, originIsAtTopLeft, heightOfTextTrack, defaultTextBoxOut), nil
}

// CMTextFormatDescriptionGetDefaultTextBox returns the default text box.
//
// It panics if CMTextFormatDescriptionGetDefaultTextBox is unavailable at run time;
// use [TryCMTextFormatDescriptionGetDefaultTextBox] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTextFormatDescriptionGetDefaultTextBox(_:originIsAtTopLeft:heightOfTextTrack:defaultTextBoxOut:)
func CMTextFormatDescriptionGetDefaultTextBox(desc CMFormatDescriptionRef, originIsAtTopLeft bool, heightOfTextTrack float64, defaultTextBoxOut *corefoundation.CGRect) int32 {
	result, callErr := TryCMTextFormatDescriptionGetDefaultTextBox(desc, originIsAtTopLeft, heightOfTextTrack, defaultTextBoxOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTextFormatDescriptionGetDisplayFlags func(desc CMFormatDescriptionRef, displayFlagsOut *CMTextDisplayFlags) int32
var _cMTextFormatDescriptionGetDisplayFlagsErr error

// TryCMTextFormatDescriptionGetDisplayFlags is like [CMTextFormatDescriptionGetDisplayFlags] but returns an error
// instead of panicking if CMTextFormatDescriptionGetDisplayFlags is unavailable at run time.
func TryCMTextFormatDescriptionGetDisplayFlags(desc CMFormatDescriptionRef, displayFlagsOut *CMTextDisplayFlags) (int32, error) {
	if _cMTextFormatDescriptionGetDisplayFlags == nil {
		return 0, symbolCallError("CMTextFormatDescriptionGetDisplayFlags", "10.7", _cMTextFormatDescriptionGetDisplayFlagsErr)
	}
	return _cMTextFormatDescriptionGetDisplayFlags(desc, displayFlagsOut), nil
}

// CMTextFormatDescriptionGetDisplayFlags returns the display flags.
//
// It panics if CMTextFormatDescriptionGetDisplayFlags is unavailable at run time;
// use [TryCMTextFormatDescriptionGetDisplayFlags] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTextFormatDescriptionGetDisplayFlags(_:displayFlagsOut:)
func CMTextFormatDescriptionGetDisplayFlags(desc CMFormatDescriptionRef, displayFlagsOut *CMTextDisplayFlags) int32 {
	result, callErr := TryCMTextFormatDescriptionGetDisplayFlags(desc, displayFlagsOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTextFormatDescriptionGetFontName func(desc CMFormatDescriptionRef, localFontID uint16, fontNameOut *corefoundation.CFStringRef) int32
var _cMTextFormatDescriptionGetFontNameErr error

// TryCMTextFormatDescriptionGetFontName is like [CMTextFormatDescriptionGetFontName] but returns an error
// instead of panicking if CMTextFormatDescriptionGetFontName is unavailable at run time.
func TryCMTextFormatDescriptionGetFontName(desc CMFormatDescriptionRef, localFontID uint16, fontNameOut *corefoundation.CFStringRef) (int32, error) {
	if _cMTextFormatDescriptionGetFontName == nil {
		return 0, symbolCallError("CMTextFormatDescriptionGetFontName", "10.7", _cMTextFormatDescriptionGetFontNameErr)
	}
	return _cMTextFormatDescriptionGetFontName(desc, localFontID, fontNameOut), nil
}

// CMTextFormatDescriptionGetFontName returns a font name for a local font identifier.
//
// It panics if CMTextFormatDescriptionGetFontName is unavailable at run time;
// use [TryCMTextFormatDescriptionGetFontName] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTextFormatDescriptionGetFontName(_:localFontID:fontNameOut:)
func CMTextFormatDescriptionGetFontName(desc CMFormatDescriptionRef, localFontID uint16, fontNameOut *corefoundation.CFStringRef) int32 {
	result, callErr := TryCMTextFormatDescriptionGetFontName(desc, localFontID, fontNameOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTextFormatDescriptionGetJustification func(desc CMFormatDescriptionRef, horizontaJustificationlOut *CMTextJustificationValue, verticalJustificationOut *CMTextJustificationValue) int32
var _cMTextFormatDescriptionGetJustificationErr error

// TryCMTextFormatDescriptionGetJustification is like [CMTextFormatDescriptionGetJustification] but returns an error
// instead of panicking if CMTextFormatDescriptionGetJustification is unavailable at run time.
func TryCMTextFormatDescriptionGetJustification(desc CMFormatDescriptionRef, horizontaJustificationlOut *CMTextJustificationValue, verticalJustificationOut *CMTextJustificationValue) (int32, error) {
	if _cMTextFormatDescriptionGetJustification == nil {
		return 0, symbolCallError("CMTextFormatDescriptionGetJustification", "10.7", _cMTextFormatDescriptionGetJustificationErr)
	}
	return _cMTextFormatDescriptionGetJustification(desc, horizontaJustificationlOut, verticalJustificationOut), nil
}

// CMTextFormatDescriptionGetJustification returns the horizontal and vertical justification.
//
// It panics if CMTextFormatDescriptionGetJustification is unavailable at run time;
// use [TryCMTextFormatDescriptionGetJustification] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTextFormatDescriptionGetJustification(_:horizontalOut:verticalOut:)
func CMTextFormatDescriptionGetJustification(desc CMFormatDescriptionRef, horizontaJustificationlOut *CMTextJustificationValue, verticalJustificationOut *CMTextJustificationValue) int32 {
	result, callErr := TryCMTextFormatDescriptionGetJustification(desc, horizontaJustificationlOut, verticalJustificationOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeAbsoluteValue func(time CMTime) CMTime
var _cMTimeAbsoluteValueErr error

// TryCMTimeAbsoluteValue is like [CMTimeAbsoluteValue] but returns an error
// instead of panicking if CMTimeAbsoluteValue is unavailable at run time.
func TryCMTimeAbsoluteValue(time CMTime) (CMTime, error) {
	if _cMTimeAbsoluteValue == nil {
		return CMTime{}, symbolCallError("CMTimeAbsoluteValue", "10.7", _cMTimeAbsoluteValueErr)
	}
	return _cMTimeAbsoluteValue(time), nil
}

// CMTimeAbsoluteValue returns the absolute value of a time.
//
// It panics if CMTimeAbsoluteValue is unavailable at run time;
// use [TryCMTimeAbsoluteValue] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeAbsoluteValue(_:)
func CMTimeAbsoluteValue(time CMTime) CMTime {
	result, callErr := TryCMTimeAbsoluteValue(time)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeAdd func(lhs CMTime, rhs CMTime) CMTime
var _cMTimeAddErr error

// TryCMTimeAdd is like [CMTimeAdd] but returns an error
// instead of panicking if CMTimeAdd is unavailable at run time.
func TryCMTimeAdd(lhs CMTime, rhs CMTime) (CMTime, error) {
	if _cMTimeAdd == nil {
		return CMTime{}, symbolCallError("CMTimeAdd", "10.7", _cMTimeAddErr)
	}
	return _cMTimeAdd(lhs, rhs), nil
}

// CMTimeAdd returns the sum of two times.
//
// It panics if CMTimeAdd is unavailable at run time;
// use [TryCMTimeAdd] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeAdd(_:_:)
func CMTimeAdd(lhs CMTime, rhs CMTime) CMTime {
	result, callErr := TryCMTimeAdd(lhs, rhs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeClampToRange func(time CMTime, range_ CMTimeRange) CMTime
var _cMTimeClampToRangeErr error

// TryCMTimeClampToRange is like [CMTimeClampToRange] but returns an error
// instead of panicking if CMTimeClampToRange is unavailable at run time.
func TryCMTimeClampToRange(time CMTime, range_ CMTimeRange) (CMTime, error) {
	if _cMTimeClampToRange == nil {
		return CMTime{}, symbolCallError("CMTimeClampToRange", "10.7", _cMTimeClampToRangeErr)
	}
	return _cMTimeClampToRange(time, range_), nil
}

// CMTimeClampToRange returns the nearest time value inside the time range.
//
// It panics if CMTimeClampToRange is unavailable at run time;
// use [TryCMTimeClampToRange] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeClampToRange(_:range:)
func CMTimeClampToRange(time CMTime, range_ CMTimeRange) CMTime {
	result, callErr := TryCMTimeClampToRange(time, range_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBuffer func(allocator corefoundation.CFAllocatorRef, timeCodeFormatDescription CMTimeCodeFormatDescriptionRef, flavor CMTimeCodeDescriptionFlavor, blockBufferOut *uintptr) int32
var _cMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBufferErr error

// TryCMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBuffer is like [CMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBuffer] but returns an error
// instead of panicking if CMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBuffer is unavailable at run time.
func TryCMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, timeCodeFormatDescription CMTimeCodeFormatDescriptionRef, flavor CMTimeCodeDescriptionFlavor, blockBufferOut *uintptr) (int32, error) {
	if _cMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBuffer == nil {
		return 0, symbolCallError("CMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBuffer", "10.10", _cMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBufferErr)
	}
	return _cMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBuffer(allocator, timeCodeFormatDescription, flavor, blockBufferOut), nil
}

// CMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBuffer copies the contents of a time code format description to a buffer in big-endian byte order.
//
// It panics if CMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBuffer is unavailable at run time;
// use [TryCMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBuffer(allocator:timeCodeFormatDescription:flavor:blockBufferOut:)
func CMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, timeCodeFormatDescription CMTimeCodeFormatDescriptionRef, flavor CMTimeCodeDescriptionFlavor, blockBufferOut *uintptr) int32 {
	result, callErr := TryCMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBuffer(allocator, timeCodeFormatDescription, flavor, blockBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeCodeFormatDescriptionCreate func(allocator corefoundation.CFAllocatorRef, timeCodeFormatType CMTimeCodeFormatType, frameDuration CMTime, frameQuanta uint32, flags uint32, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMTimeCodeFormatDescriptionRef) int32
var _cMTimeCodeFormatDescriptionCreateErr error

// TryCMTimeCodeFormatDescriptionCreate is like [CMTimeCodeFormatDescriptionCreate] but returns an error
// instead of panicking if CMTimeCodeFormatDescriptionCreate is unavailable at run time.
func TryCMTimeCodeFormatDescriptionCreate(allocator corefoundation.CFAllocatorRef, timeCodeFormatType CMTimeCodeFormatType, frameDuration CMTime, frameQuanta uint32, flags uint32, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMTimeCodeFormatDescriptionRef) (int32, error) {
	if _cMTimeCodeFormatDescriptionCreate == nil {
		return 0, symbolCallError("CMTimeCodeFormatDescriptionCreate", "10.7", _cMTimeCodeFormatDescriptionCreateErr)
	}
	return _cMTimeCodeFormatDescriptionCreate(allocator, timeCodeFormatType, frameDuration, frameQuanta, flags, extensions, formatDescriptionOut), nil
}

// CMTimeCodeFormatDescriptionCreate creates a format description for time code media.
//
// It panics if CMTimeCodeFormatDescriptionCreate is unavailable at run time;
// use [TryCMTimeCodeFormatDescriptionCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeCodeFormatDescriptionCreate(allocator:timeCodeFormatType:frameDuration:frameQuanta:flags:extensions:formatDescriptionOut:)
func CMTimeCodeFormatDescriptionCreate(allocator corefoundation.CFAllocatorRef, timeCodeFormatType CMTimeCodeFormatType, frameDuration CMTime, frameQuanta uint32, flags uint32, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMTimeCodeFormatDescriptionRef) int32 {
	result, callErr := TryCMTimeCodeFormatDescriptionCreate(allocator, timeCodeFormatType, frameDuration, frameQuanta, flags, extensions, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBuffer func(allocator corefoundation.CFAllocatorRef, timeCodeDescriptionBlockBuffer CMBlockBufferRef, flavor CMTimeCodeDescriptionFlavor, formatDescriptionOut *CMTimeCodeFormatDescriptionRef) int32
var _cMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBufferErr error

// TryCMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBuffer is like [CMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBuffer] but returns an error
// instead of panicking if CMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBuffer is unavailable at run time.
func TryCMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, timeCodeDescriptionBlockBuffer CMBlockBufferRef, flavor CMTimeCodeDescriptionFlavor, formatDescriptionOut *CMTimeCodeFormatDescriptionRef) (int32, error) {
	if _cMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBuffer == nil {
		return 0, symbolCallError("CMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBuffer", "10.10", _cMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBufferErr)
	}
	return _cMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBuffer(allocator, timeCodeDescriptionBlockBuffer, flavor, formatDescriptionOut), nil
}

// CMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBuffer creates a time code format description from a big-endian time code description data structure in a buffer.
//
// It panics if CMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBuffer is unavailable at run time;
// use [TryCMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBuffer(allocator:bigEndianTimeCodeDescriptionBlockBuffer:flavor:formatDescriptionOut:)
func CMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, timeCodeDescriptionBlockBuffer CMBlockBufferRef, flavor CMTimeCodeDescriptionFlavor, formatDescriptionOut *CMTimeCodeFormatDescriptionRef) int32 {
	result, callErr := TryCMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBuffer(allocator, timeCodeDescriptionBlockBuffer, flavor, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionData func(allocator corefoundation.CFAllocatorRef, timeCodeDescriptionData *byte, size uintptr, flavor CMTimeCodeDescriptionFlavor, formatDescriptionOut *CMTimeCodeFormatDescriptionRef) int32
var _cMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionDataErr error

// TryCMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionData is like [CMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionData] but returns an error
// instead of panicking if CMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionData is unavailable at run time.
func TryCMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionData(allocator corefoundation.CFAllocatorRef, timeCodeDescriptionData []byte, size uintptr, flavor CMTimeCodeDescriptionFlavor, formatDescriptionOut *CMTimeCodeFormatDescriptionRef) (int32, error) {
	if _cMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionData == nil {
		return 0, symbolCallError("CMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionData", "10.10", _cMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionDataErr)
	}
	return _cMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionData(allocator, unsafe.SliceData(timeCodeDescriptionData), size, flavor, formatDescriptionOut), nil
}

// CMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionData creates a time code format description from a big-endian time code description structure.
//
// It panics if CMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionData is unavailable at run time;
// use [TryCMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionData] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionData(allocator:bigEndianTimeCodeDescriptionData:size:flavor:formatDescriptionOut:)
func CMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionData(allocator corefoundation.CFAllocatorRef, timeCodeDescriptionData []byte, size uintptr, flavor CMTimeCodeDescriptionFlavor, formatDescriptionOut *CMTimeCodeFormatDescriptionRef) int32 {
	result, callErr := TryCMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionData(allocator, timeCodeDescriptionData, size, flavor, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeCodeFormatDescriptionGetFrameDuration func(timeCodeFormatDescription CMTimeCodeFormatDescriptionRef) CMTime
var _cMTimeCodeFormatDescriptionGetFrameDurationErr error

// TryCMTimeCodeFormatDescriptionGetFrameDuration is like [CMTimeCodeFormatDescriptionGetFrameDuration] but returns an error
// instead of panicking if CMTimeCodeFormatDescriptionGetFrameDuration is unavailable at run time.
func TryCMTimeCodeFormatDescriptionGetFrameDuration(timeCodeFormatDescription CMTimeCodeFormatDescriptionRef) (CMTime, error) {
	if _cMTimeCodeFormatDescriptionGetFrameDuration == nil {
		return CMTime{}, symbolCallError("CMTimeCodeFormatDescriptionGetFrameDuration", "10.7", _cMTimeCodeFormatDescriptionGetFrameDurationErr)
	}
	return _cMTimeCodeFormatDescriptionGetFrameDuration(timeCodeFormatDescription), nil
}

// CMTimeCodeFormatDescriptionGetFrameDuration returns the duration of each frame.
//
// It panics if CMTimeCodeFormatDescriptionGetFrameDuration is unavailable at run time;
// use [TryCMTimeCodeFormatDescriptionGetFrameDuration] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeCodeFormatDescriptionGetFrameDuration(_:)
func CMTimeCodeFormatDescriptionGetFrameDuration(timeCodeFormatDescription CMTimeCodeFormatDescriptionRef) CMTime {
	result, callErr := TryCMTimeCodeFormatDescriptionGetFrameDuration(timeCodeFormatDescription)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeCodeFormatDescriptionGetFrameQuanta func(timeCodeFormatDescription CMTimeCodeFormatDescriptionRef) uint32
var _cMTimeCodeFormatDescriptionGetFrameQuantaErr error

// TryCMTimeCodeFormatDescriptionGetFrameQuanta is like [CMTimeCodeFormatDescriptionGetFrameQuanta] but returns an error
// instead of panicking if CMTimeCodeFormatDescriptionGetFrameQuanta is unavailable at run time.
func TryCMTimeCodeFormatDescriptionGetFrameQuanta(timeCodeFormatDescription CMTimeCodeFormatDescriptionRef) (uint32, error) {
	if _cMTimeCodeFormatDescriptionGetFrameQuanta == nil {
		return 0, symbolCallError("CMTimeCodeFormatDescriptionGetFrameQuanta", "10.7", _cMTimeCodeFormatDescriptionGetFrameQuantaErr)
	}
	return _cMTimeCodeFormatDescriptionGetFrameQuanta(timeCodeFormatDescription), nil
}

// CMTimeCodeFormatDescriptionGetFrameQuanta returns the frames per second for a time code, or frames per tick in counter mode.
//
// It panics if CMTimeCodeFormatDescriptionGetFrameQuanta is unavailable at run time;
// use [TryCMTimeCodeFormatDescriptionGetFrameQuanta] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeCodeFormatDescriptionGetFrameQuanta(_:)
func CMTimeCodeFormatDescriptionGetFrameQuanta(timeCodeFormatDescription CMTimeCodeFormatDescriptionRef) uint32 {
	result, callErr := TryCMTimeCodeFormatDescriptionGetFrameQuanta(timeCodeFormatDescription)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeCodeFormatDescriptionGetTimeCodeFlags func(desc CMTimeCodeFormatDescriptionRef) uint32
var _cMTimeCodeFormatDescriptionGetTimeCodeFlagsErr error

// TryCMTimeCodeFormatDescriptionGetTimeCodeFlags is like [CMTimeCodeFormatDescriptionGetTimeCodeFlags] but returns an error
// instead of panicking if CMTimeCodeFormatDescriptionGetTimeCodeFlags is unavailable at run time.
func TryCMTimeCodeFormatDescriptionGetTimeCodeFlags(desc CMTimeCodeFormatDescriptionRef) (uint32, error) {
	if _cMTimeCodeFormatDescriptionGetTimeCodeFlags == nil {
		return 0, symbolCallError("CMTimeCodeFormatDescriptionGetTimeCodeFlags", "10.7", _cMTimeCodeFormatDescriptionGetTimeCodeFlagsErr)
	}
	return _cMTimeCodeFormatDescriptionGetTimeCodeFlags(desc), nil
}

// CMTimeCodeFormatDescriptionGetTimeCodeFlags returns time code flags.
//
// It panics if CMTimeCodeFormatDescriptionGetTimeCodeFlags is unavailable at run time;
// use [TryCMTimeCodeFormatDescriptionGetTimeCodeFlags] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeCodeFormatDescriptionGetTimeCodeFlags(_:)
func CMTimeCodeFormatDescriptionGetTimeCodeFlags(desc CMTimeCodeFormatDescriptionRef) uint32 {
	result, callErr := TryCMTimeCodeFormatDescriptionGetTimeCodeFlags(desc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeCompare func(time1 CMTime, time2 CMTime) int32
var _cMTimeCompareErr error

// TryCMTimeCompare is like [CMTimeCompare] but returns an error
// instead of panicking if CMTimeCompare is unavailable at run time.
func TryCMTimeCompare(time1 CMTime, time2 CMTime) (int32, error) {
	if _cMTimeCompare == nil {
		return 0, symbolCallError("CMTimeCompare", "10.7", _cMTimeCompareErr)
	}
	return _cMTimeCompare(time1, time2), nil
}

// CMTimeCompare returns the numerical relationship of two times.
//
// It panics if CMTimeCompare is unavailable at run time;
// use [TryCMTimeCompare] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeCompare(_:_:)
func CMTimeCompare(time1 CMTime, time2 CMTime) int32 {
	result, callErr := TryCMTimeCompare(time1, time2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeConvertScale func(time CMTime, newTimescale int32, method CMTimeRoundingMethod) CMTime
var _cMTimeConvertScaleErr error

// TryCMTimeConvertScale is like [CMTimeConvertScale] but returns an error
// instead of panicking if CMTimeConvertScale is unavailable at run time.
func TryCMTimeConvertScale(time CMTime, newTimescale int32, method CMTimeRoundingMethod) (CMTime, error) {
	if _cMTimeConvertScale == nil {
		return CMTime{}, symbolCallError("CMTimeConvertScale", "10.7", _cMTimeConvertScaleErr)
	}
	return _cMTimeConvertScale(time, newTimescale, method), nil
}

// CMTimeConvertScale converts the source time to a new timescale using the specified rounding method.
//
// It panics if CMTimeConvertScale is unavailable at run time;
// use [TryCMTimeConvertScale] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeConvertScale(_:timescale:method:)
func CMTimeConvertScale(time CMTime, newTimescale int32, method CMTimeRoundingMethod) CMTime {
	result, callErr := TryCMTimeConvertScale(time, newTimescale, method)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeCopyAsDictionary func(time CMTime, allocator corefoundation.CFAllocatorRef) corefoundation.CFDictionaryRef
var _cMTimeCopyAsDictionaryErr error

// TryCMTimeCopyAsDictionary is like [CMTimeCopyAsDictionary] but returns an error
// instead of panicking if CMTimeCopyAsDictionary is unavailable at run time.
func TryCMTimeCopyAsDictionary(time CMTime, allocator corefoundation.CFAllocatorRef) (corefoundation.CFDictionaryRef, error) {
	if _cMTimeCopyAsDictionary == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CMTimeCopyAsDictionary", "10.7", _cMTimeCopyAsDictionaryErr)
	}
	return _cMTimeCopyAsDictionary(time, allocator), nil
}

// CMTimeCopyAsDictionary creates a dictionary representation of the time.
//
// It panics if CMTimeCopyAsDictionary is unavailable at run time;
// use [TryCMTimeCopyAsDictionary] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeCopyAsDictionary(_:allocator:)
func CMTimeCopyAsDictionary(time CMTime, allocator corefoundation.CFAllocatorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCMTimeCopyAsDictionary(time, allocator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeCopyDescription func(allocator corefoundation.CFAllocatorRef, time CMTime) corefoundation.CFStringRef
var _cMTimeCopyDescriptionErr error

// TryCMTimeCopyDescription is like [CMTimeCopyDescription] but returns an error
// instead of panicking if CMTimeCopyDescription is unavailable at run time.
func TryCMTimeCopyDescription(allocator corefoundation.CFAllocatorRef, time CMTime) (corefoundation.CFStringRef, error) {
	if _cMTimeCopyDescription == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CMTimeCopyDescription", "10.7", _cMTimeCopyDescriptionErr)
	}
	return _cMTimeCopyDescription(allocator, time), nil
}

// CMTimeCopyDescription creates a string representation of the time.
//
// It panics if CMTimeCopyDescription is unavailable at run time;
// use [TryCMTimeCopyDescription] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeCopyDescription(allocator:time:)
func CMTimeCopyDescription(allocator corefoundation.CFAllocatorRef, time CMTime) corefoundation.CFStringRef {
	result, callErr := TryCMTimeCopyDescription(allocator, time)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeFoldIntoRange func(time CMTime, foldRange CMTimeRange) CMTime
var _cMTimeFoldIntoRangeErr error

// TryCMTimeFoldIntoRange is like [CMTimeFoldIntoRange] but returns an error
// instead of panicking if CMTimeFoldIntoRange is unavailable at run time.
func TryCMTimeFoldIntoRange(time CMTime, foldRange CMTimeRange) (CMTime, error) {
	if _cMTimeFoldIntoRange == nil {
		return CMTime{}, symbolCallError("CMTimeFoldIntoRange", "10.14", _cMTimeFoldIntoRangeErr)
	}
	return _cMTimeFoldIntoRange(time, foldRange), nil
}

// CMTimeFoldIntoRange folds a time into a time range.
//
// It panics if CMTimeFoldIntoRange is unavailable at run time;
// use [TryCMTimeFoldIntoRange] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeFoldIntoRange(_:foldRange:)
func CMTimeFoldIntoRange(time CMTime, foldRange CMTimeRange) CMTime {
	result, callErr := TryCMTimeFoldIntoRange(time, foldRange)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeGetSeconds func(time CMTime) float64
var _cMTimeGetSecondsErr error

// TryCMTimeGetSeconds is like [CMTimeGetSeconds] but returns an error
// instead of panicking if CMTimeGetSeconds is unavailable at run time.
func TryCMTimeGetSeconds(time CMTime) (float64, error) {
	if _cMTimeGetSeconds == nil {
		return 0.0, symbolCallError("CMTimeGetSeconds", "10.7", _cMTimeGetSecondsErr)
	}
	return _cMTimeGetSeconds(time), nil
}

// CMTimeGetSeconds returns a representation of the time in seconds.
//
// It panics if CMTimeGetSeconds is unavailable at run time;
// use [TryCMTimeGetSeconds] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeGetSeconds(_:)
func CMTimeGetSeconds(time CMTime) float64 {
	result, callErr := TryCMTimeGetSeconds(time)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeMake func(value int64, timescale int32) CMTime
var _cMTimeMakeErr error

// TryCMTimeMake is like [CMTimeMake] but returns an error
// instead of panicking if CMTimeMake is unavailable at run time.
func TryCMTimeMake(value int64, timescale int32) (CMTime, error) {
	if _cMTimeMake == nil {
		return CMTime{}, symbolCallError("CMTimeMake", "10.7", _cMTimeMakeErr)
	}
	return _cMTimeMake(value, timescale), nil
}

// CMTimeMake creates a time with a value and timescale.
//
// It panics if CMTimeMake is unavailable at run time;
// use [TryCMTimeMake] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeMake(value:timescale:)
func CMTimeMake(value int64, timescale int32) CMTime {
	result, callErr := TryCMTimeMake(value, timescale)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeMakeFromDictionary func(dictionaryRepresentation corefoundation.CFDictionaryRef) CMTime
var _cMTimeMakeFromDictionaryErr error

// TryCMTimeMakeFromDictionary is like [CMTimeMakeFromDictionary] but returns an error
// instead of panicking if CMTimeMakeFromDictionary is unavailable at run time.
func TryCMTimeMakeFromDictionary(dictionaryRepresentation corefoundation.CFDictionaryRef) (CMTime, error) {
	if _cMTimeMakeFromDictionary == nil {
		return CMTime{}, symbolCallError("CMTimeMakeFromDictionary", "10.7", _cMTimeMakeFromDictionaryErr)
	}
	return _cMTimeMakeFromDictionary(dictionaryRepresentation), nil
}

// CMTimeMakeFromDictionary creates a time from a dictionary representation of its fields.
//
// It panics if CMTimeMakeFromDictionary is unavailable at run time;
// use [TryCMTimeMakeFromDictionary] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeMakeFromDictionary(_:)
func CMTimeMakeFromDictionary(dictionaryRepresentation corefoundation.CFDictionaryRef) CMTime {
	result, callErr := TryCMTimeMakeFromDictionary(dictionaryRepresentation)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeMakeWithEpoch func(value int64, timescale int32, epoch int64) CMTime
var _cMTimeMakeWithEpochErr error

// TryCMTimeMakeWithEpoch is like [CMTimeMakeWithEpoch] but returns an error
// instead of panicking if CMTimeMakeWithEpoch is unavailable at run time.
func TryCMTimeMakeWithEpoch(value int64, timescale int32, epoch int64) (CMTime, error) {
	if _cMTimeMakeWithEpoch == nil {
		return CMTime{}, symbolCallError("CMTimeMakeWithEpoch", "10.7", _cMTimeMakeWithEpochErr)
	}
	return _cMTimeMakeWithEpoch(value, timescale, epoch), nil
}

// CMTimeMakeWithEpoch creates a time with a value, timescale, and epoch.
//
// It panics if CMTimeMakeWithEpoch is unavailable at run time;
// use [TryCMTimeMakeWithEpoch] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeMakeWithEpoch(value:timescale:epoch:)
func CMTimeMakeWithEpoch(value int64, timescale int32, epoch int64) CMTime {
	result, callErr := TryCMTimeMakeWithEpoch(value, timescale, epoch)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeMakeWithSeconds func(seconds float64, preferredTimescale int32) CMTime
var _cMTimeMakeWithSecondsErr error

// TryCMTimeMakeWithSeconds is like [CMTimeMakeWithSeconds] but returns an error
// instead of panicking if CMTimeMakeWithSeconds is unavailable at run time.
func TryCMTimeMakeWithSeconds(seconds float64, preferredTimescale int32) (CMTime, error) {
	if _cMTimeMakeWithSeconds == nil {
		return CMTime{}, symbolCallError("CMTimeMakeWithSeconds", "10.7", _cMTimeMakeWithSecondsErr)
	}
	return _cMTimeMakeWithSeconds(seconds, preferredTimescale), nil
}

// CMTimeMakeWithSeconds creates a time that represents a number of seconds in a preferred timescale.
//
// It panics if CMTimeMakeWithSeconds is unavailable at run time;
// use [TryCMTimeMakeWithSeconds] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeMakeWithSeconds(_:preferredTimescale:)
func CMTimeMakeWithSeconds(seconds float64, preferredTimescale int32) CMTime {
	result, callErr := TryCMTimeMakeWithSeconds(seconds, preferredTimescale)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeMapDurationFromRangeToRange func(dur CMTime, fromRange CMTimeRange, toRange CMTimeRange) CMTime
var _cMTimeMapDurationFromRangeToRangeErr error

// TryCMTimeMapDurationFromRangeToRange is like [CMTimeMapDurationFromRangeToRange] but returns an error
// instead of panicking if CMTimeMapDurationFromRangeToRange is unavailable at run time.
func TryCMTimeMapDurationFromRangeToRange(dur CMTime, fromRange CMTimeRange, toRange CMTimeRange) (CMTime, error) {
	if _cMTimeMapDurationFromRangeToRange == nil {
		return CMTime{}, symbolCallError("CMTimeMapDurationFromRangeToRange", "10.7", _cMTimeMapDurationFromRangeToRangeErr)
	}
	return _cMTimeMapDurationFromRangeToRange(dur, fromRange, toRange), nil
}

// CMTimeMapDurationFromRangeToRange translates a duration through a mapping from two time ranges.
//
// It panics if CMTimeMapDurationFromRangeToRange is unavailable at run time;
// use [TryCMTimeMapDurationFromRangeToRange] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeMapDurationFromRangeToRange(_:fromRange:toRange:)
func CMTimeMapDurationFromRangeToRange(dur CMTime, fromRange CMTimeRange, toRange CMTimeRange) CMTime {
	result, callErr := TryCMTimeMapDurationFromRangeToRange(dur, fromRange, toRange)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeMapTimeFromRangeToRange func(t CMTime, fromRange CMTimeRange, toRange CMTimeRange) CMTime
var _cMTimeMapTimeFromRangeToRangeErr error

// TryCMTimeMapTimeFromRangeToRange is like [CMTimeMapTimeFromRangeToRange] but returns an error
// instead of panicking if CMTimeMapTimeFromRangeToRange is unavailable at run time.
func TryCMTimeMapTimeFromRangeToRange(t CMTime, fromRange CMTimeRange, toRange CMTimeRange) (CMTime, error) {
	if _cMTimeMapTimeFromRangeToRange == nil {
		return CMTime{}, symbolCallError("CMTimeMapTimeFromRangeToRange", "10.7", _cMTimeMapTimeFromRangeToRangeErr)
	}
	return _cMTimeMapTimeFromRangeToRange(t, fromRange, toRange), nil
}

// CMTimeMapTimeFromRangeToRange translates a time through a mapping from two time ranges.
//
// It panics if CMTimeMapTimeFromRangeToRange is unavailable at run time;
// use [TryCMTimeMapTimeFromRangeToRange] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeMapTimeFromRangeToRange(_:fromRange:toRange:)
func CMTimeMapTimeFromRangeToRange(t CMTime, fromRange CMTimeRange, toRange CMTimeRange) CMTime {
	result, callErr := TryCMTimeMapTimeFromRangeToRange(t, fromRange, toRange)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeMappingCopyAsDictionary func(mapping CMTimeMapping, allocator corefoundation.CFAllocatorRef) corefoundation.CFDictionaryRef
var _cMTimeMappingCopyAsDictionaryErr error

// TryCMTimeMappingCopyAsDictionary is like [CMTimeMappingCopyAsDictionary] but returns an error
// instead of panicking if CMTimeMappingCopyAsDictionary is unavailable at run time.
func TryCMTimeMappingCopyAsDictionary(mapping CMTimeMapping, allocator corefoundation.CFAllocatorRef) (corefoundation.CFDictionaryRef, error) {
	if _cMTimeMappingCopyAsDictionary == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CMTimeMappingCopyAsDictionary", "10.11", _cMTimeMappingCopyAsDictionaryErr)
	}
	return _cMTimeMappingCopyAsDictionary(mapping, allocator), nil
}

// CMTimeMappingCopyAsDictionary returns a dictionary representation of a time mapping.
//
// It panics if CMTimeMappingCopyAsDictionary is unavailable at run time;
// use [TryCMTimeMappingCopyAsDictionary] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeMappingCopyAsDictionary(_:allocator:)
func CMTimeMappingCopyAsDictionary(mapping CMTimeMapping, allocator corefoundation.CFAllocatorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCMTimeMappingCopyAsDictionary(mapping, allocator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeMappingCopyDescription func(allocator corefoundation.CFAllocatorRef, mapping CMTimeMapping) corefoundation.CFStringRef
var _cMTimeMappingCopyDescriptionErr error

// TryCMTimeMappingCopyDescription is like [CMTimeMappingCopyDescription] but returns an error
// instead of panicking if CMTimeMappingCopyDescription is unavailable at run time.
func TryCMTimeMappingCopyDescription(allocator corefoundation.CFAllocatorRef, mapping CMTimeMapping) (corefoundation.CFStringRef, error) {
	if _cMTimeMappingCopyDescription == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CMTimeMappingCopyDescription", "10.11", _cMTimeMappingCopyDescriptionErr)
	}
	return _cMTimeMappingCopyDescription(allocator, mapping), nil
}

// CMTimeMappingCopyDescription copies a string description of a time mapping.
//
// It panics if CMTimeMappingCopyDescription is unavailable at run time;
// use [TryCMTimeMappingCopyDescription] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeMappingCopyDescription(allocator:mapping:)
func CMTimeMappingCopyDescription(allocator corefoundation.CFAllocatorRef, mapping CMTimeMapping) corefoundation.CFStringRef {
	result, callErr := TryCMTimeMappingCopyDescription(allocator, mapping)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeMappingMake func(source CMTimeRange, target CMTimeRange) CMTimeMapping
var _cMTimeMappingMakeErr error

// TryCMTimeMappingMake is like [CMTimeMappingMake] but returns an error
// instead of panicking if CMTimeMappingMake is unavailable at run time.
func TryCMTimeMappingMake(source CMTimeRange, target CMTimeRange) (CMTimeMapping, error) {
	if _cMTimeMappingMake == nil {
		return CMTimeMapping{}, symbolCallError("CMTimeMappingMake", "10.11", _cMTimeMappingMakeErr)
	}
	return _cMTimeMappingMake(source, target), nil
}

// CMTimeMappingMake creates a time mapping with a source and target time range.
//
// It panics if CMTimeMappingMake is unavailable at run time;
// use [TryCMTimeMappingMake] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeMappingMake(source:target:)
func CMTimeMappingMake(source CMTimeRange, target CMTimeRange) CMTimeMapping {
	result, callErr := TryCMTimeMappingMake(source, target)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeMappingMakeEmpty func(target CMTimeRange) CMTimeMapping
var _cMTimeMappingMakeEmptyErr error

// TryCMTimeMappingMakeEmpty is like [CMTimeMappingMakeEmpty] but returns an error
// instead of panicking if CMTimeMappingMakeEmpty is unavailable at run time.
func TryCMTimeMappingMakeEmpty(target CMTimeRange) (CMTimeMapping, error) {
	if _cMTimeMappingMakeEmpty == nil {
		return CMTimeMapping{}, symbolCallError("CMTimeMappingMakeEmpty", "10.11", _cMTimeMappingMakeEmptyErr)
	}
	return _cMTimeMappingMakeEmpty(target), nil
}

// CMTimeMappingMakeEmpty creates a valid time mapping with an empty source.
//
// It panics if CMTimeMappingMakeEmpty is unavailable at run time;
// use [TryCMTimeMappingMakeEmpty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeMappingMakeEmpty(target:)
func CMTimeMappingMakeEmpty(target CMTimeRange) CMTimeMapping {
	result, callErr := TryCMTimeMappingMakeEmpty(target)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeMappingMakeFromDictionary func(dictionaryRepresentation corefoundation.CFDictionaryRef) CMTimeMapping
var _cMTimeMappingMakeFromDictionaryErr error

// TryCMTimeMappingMakeFromDictionary is like [CMTimeMappingMakeFromDictionary] but returns an error
// instead of panicking if CMTimeMappingMakeFromDictionary is unavailable at run time.
func TryCMTimeMappingMakeFromDictionary(dictionaryRepresentation corefoundation.CFDictionaryRef) (CMTimeMapping, error) {
	if _cMTimeMappingMakeFromDictionary == nil {
		return CMTimeMapping{}, symbolCallError("CMTimeMappingMakeFromDictionary", "10.11", _cMTimeMappingMakeFromDictionaryErr)
	}
	return _cMTimeMappingMakeFromDictionary(dictionaryRepresentation), nil
}

// CMTimeMappingMakeFromDictionary creates a time mapping from a dictionary representation.
//
// It panics if CMTimeMappingMakeFromDictionary is unavailable at run time;
// use [TryCMTimeMappingMakeFromDictionary] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeMappingMakeFromDictionary(_:)
func CMTimeMappingMakeFromDictionary(dictionaryRepresentation corefoundation.CFDictionaryRef) CMTimeMapping {
	result, callErr := TryCMTimeMappingMakeFromDictionary(dictionaryRepresentation)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeMappingShow func(mapping CMTimeMapping)
var _cMTimeMappingShowErr error

// TryCMTimeMappingShow is like [CMTimeMappingShow] but returns an error
// instead of panicking if CMTimeMappingShow is unavailable at run time.
func TryCMTimeMappingShow(mapping CMTimeMapping) error {
	if _cMTimeMappingShow == nil {
		return symbolCallError("CMTimeMappingShow", "10.11", _cMTimeMappingShowErr)
	}
	_cMTimeMappingShow(mapping)
	return nil
}

// CMTimeMappingShow prints a description of a time mapping to standard output.
//
// It panics if CMTimeMappingShow is unavailable at run time;
// use [TryCMTimeMappingShow] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeMappingShow(_:)
func CMTimeMappingShow(mapping CMTimeMapping) {
	if callErr := TryCMTimeMappingShow(mapping); callErr != nil {
		panic(callErr)
	}
}

var _cMTimeMaximum func(time1 CMTime, time2 CMTime) CMTime
var _cMTimeMaximumErr error

// TryCMTimeMaximum is like [CMTimeMaximum] but returns an error
// instead of panicking if CMTimeMaximum is unavailable at run time.
func TryCMTimeMaximum(time1 CMTime, time2 CMTime) (CMTime, error) {
	if _cMTimeMaximum == nil {
		return CMTime{}, symbolCallError("CMTimeMaximum", "10.7", _cMTimeMaximumErr)
	}
	return _cMTimeMaximum(time1, time2), nil
}

// CMTimeMaximum returns the greater of two time values.
//
// It panics if CMTimeMaximum is unavailable at run time;
// use [TryCMTimeMaximum] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeMaximum(_:_:)
func CMTimeMaximum(time1 CMTime, time2 CMTime) CMTime {
	result, callErr := TryCMTimeMaximum(time1, time2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeMinimum func(time1 CMTime, time2 CMTime) CMTime
var _cMTimeMinimumErr error

// TryCMTimeMinimum is like [CMTimeMinimum] but returns an error
// instead of panicking if CMTimeMinimum is unavailable at run time.
func TryCMTimeMinimum(time1 CMTime, time2 CMTime) (CMTime, error) {
	if _cMTimeMinimum == nil {
		return CMTime{}, symbolCallError("CMTimeMinimum", "10.7", _cMTimeMinimumErr)
	}
	return _cMTimeMinimum(time1, time2), nil
}

// CMTimeMinimum returns the lesser of two time values.
//
// It panics if CMTimeMinimum is unavailable at run time;
// use [TryCMTimeMinimum] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeMinimum(_:_:)
func CMTimeMinimum(time1 CMTime, time2 CMTime) CMTime {
	result, callErr := TryCMTimeMinimum(time1, time2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeMultiply func(time CMTime, multiplier int32) CMTime
var _cMTimeMultiplyErr error

// TryCMTimeMultiply is like [CMTimeMultiply] but returns an error
// instead of panicking if CMTimeMultiply is unavailable at run time.
func TryCMTimeMultiply(time CMTime, multiplier int32) (CMTime, error) {
	if _cMTimeMultiply == nil {
		return CMTime{}, symbolCallError("CMTimeMultiply", "10.7", _cMTimeMultiplyErr)
	}
	return _cMTimeMultiply(time, multiplier), nil
}

// CMTimeMultiply returns the result of multiplying a time by an integer multiplier.
//
// It panics if CMTimeMultiply is unavailable at run time;
// use [TryCMTimeMultiply] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeMultiply(_:multiplier:)
func CMTimeMultiply(time CMTime, multiplier int32) CMTime {
	result, callErr := TryCMTimeMultiply(time, multiplier)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeMultiplyByFloat64 func(time CMTime, multiplier float64) CMTime
var _cMTimeMultiplyByFloat64Err error

// TryCMTimeMultiplyByFloat64 is like [CMTimeMultiplyByFloat64] but returns an error
// instead of panicking if CMTimeMultiplyByFloat64 is unavailable at run time.
func TryCMTimeMultiplyByFloat64(time CMTime, multiplier float64) (CMTime, error) {
	if _cMTimeMultiplyByFloat64 == nil {
		return CMTime{}, symbolCallError("CMTimeMultiplyByFloat64", "10.7", _cMTimeMultiplyByFloat64Err)
	}
	return _cMTimeMultiplyByFloat64(time, multiplier), nil
}

// CMTimeMultiplyByFloat64 returns the result of multiplying a time by a floating-point multiplier.
//
// It panics if CMTimeMultiplyByFloat64 is unavailable at run time;
// use [TryCMTimeMultiplyByFloat64] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeMultiplyByFloat64(_:multiplier:)
func CMTimeMultiplyByFloat64(time CMTime, multiplier float64) CMTime {
	result, callErr := TryCMTimeMultiplyByFloat64(time, multiplier)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeMultiplyByRatio func(time CMTime, multiplier int32, divisor int32) CMTime
var _cMTimeMultiplyByRatioErr error

// TryCMTimeMultiplyByRatio is like [CMTimeMultiplyByRatio] but returns an error
// instead of panicking if CMTimeMultiplyByRatio is unavailable at run time.
func TryCMTimeMultiplyByRatio(time CMTime, multiplier int32, divisor int32) (CMTime, error) {
	if _cMTimeMultiplyByRatio == nil {
		return CMTime{}, symbolCallError("CMTimeMultiplyByRatio", "10.10", _cMTimeMultiplyByRatioErr)
	}
	return _cMTimeMultiplyByRatio(time, multiplier, divisor), nil
}

// CMTimeMultiplyByRatio returns the result of multiplying a time by an integer multiplier, and then dividing the result by the divisor.
//
// It panics if CMTimeMultiplyByRatio is unavailable at run time;
// use [TryCMTimeMultiplyByRatio] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeMultiplyByRatio(_:multiplier:divisor:)
func CMTimeMultiplyByRatio(time CMTime, multiplier int32, divisor int32) CMTime {
	result, callErr := TryCMTimeMultiplyByRatio(time, multiplier, divisor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeRangeContainsTime func(range_ CMTimeRange, time CMTime) bool
var _cMTimeRangeContainsTimeErr error

// TryCMTimeRangeContainsTime is like [CMTimeRangeContainsTime] but returns an error
// instead of panicking if CMTimeRangeContainsTime is unavailable at run time.
func TryCMTimeRangeContainsTime(range_ CMTimeRange, time CMTime) (bool, error) {
	if _cMTimeRangeContainsTime == nil {
		return false, symbolCallError("CMTimeRangeContainsTime", "10.7", _cMTimeRangeContainsTimeErr)
	}
	return _cMTimeRangeContainsTime(range_, time), nil
}

// CMTimeRangeContainsTime returns a Boolean value that indicates whether a time range contains a time.
//
// It panics if CMTimeRangeContainsTime is unavailable at run time;
// use [TryCMTimeRangeContainsTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeRangeContainsTime(_:time:)
func CMTimeRangeContainsTime(range_ CMTimeRange, time CMTime) bool {
	result, callErr := TryCMTimeRangeContainsTime(range_, time)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeRangeContainsTimeRange func(range_ CMTimeRange, otherRange CMTimeRange) bool
var _cMTimeRangeContainsTimeRangeErr error

// TryCMTimeRangeContainsTimeRange is like [CMTimeRangeContainsTimeRange] but returns an error
// instead of panicking if CMTimeRangeContainsTimeRange is unavailable at run time.
func TryCMTimeRangeContainsTimeRange(range_ CMTimeRange, otherRange CMTimeRange) (bool, error) {
	if _cMTimeRangeContainsTimeRange == nil {
		return false, symbolCallError("CMTimeRangeContainsTimeRange", "10.7", _cMTimeRangeContainsTimeRangeErr)
	}
	return _cMTimeRangeContainsTimeRange(range_, otherRange), nil
}

// CMTimeRangeContainsTimeRange returns a Boolean value that indicates whether a time range contains another time range.
//
// It panics if CMTimeRangeContainsTimeRange is unavailable at run time;
// use [TryCMTimeRangeContainsTimeRange] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeRangeContainsTimeRange(_:otherRange:)
func CMTimeRangeContainsTimeRange(range_ CMTimeRange, otherRange CMTimeRange) bool {
	result, callErr := TryCMTimeRangeContainsTimeRange(range_, otherRange)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeRangeCopyAsDictionary func(range_ CMTimeRange, allocator corefoundation.CFAllocatorRef) corefoundation.CFDictionaryRef
var _cMTimeRangeCopyAsDictionaryErr error

// TryCMTimeRangeCopyAsDictionary is like [CMTimeRangeCopyAsDictionary] but returns an error
// instead of panicking if CMTimeRangeCopyAsDictionary is unavailable at run time.
func TryCMTimeRangeCopyAsDictionary(range_ CMTimeRange, allocator corefoundation.CFAllocatorRef) (corefoundation.CFDictionaryRef, error) {
	if _cMTimeRangeCopyAsDictionary == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CMTimeRangeCopyAsDictionary", "10.7", _cMTimeRangeCopyAsDictionaryErr)
	}
	return _cMTimeRangeCopyAsDictionary(range_, allocator), nil
}

// CMTimeRangeCopyAsDictionary returns a dictionary representation of a time range.
//
// It panics if CMTimeRangeCopyAsDictionary is unavailable at run time;
// use [TryCMTimeRangeCopyAsDictionary] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeRangeCopyAsDictionary(_:allocator:)
func CMTimeRangeCopyAsDictionary(range_ CMTimeRange, allocator corefoundation.CFAllocatorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCMTimeRangeCopyAsDictionary(range_, allocator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeRangeCopyDescription func(allocator corefoundation.CFAllocatorRef, range_ CMTimeRange) corefoundation.CFStringRef
var _cMTimeRangeCopyDescriptionErr error

// TryCMTimeRangeCopyDescription is like [CMTimeRangeCopyDescription] but returns an error
// instead of panicking if CMTimeRangeCopyDescription is unavailable at run time.
func TryCMTimeRangeCopyDescription(allocator corefoundation.CFAllocatorRef, range_ CMTimeRange) (corefoundation.CFStringRef, error) {
	if _cMTimeRangeCopyDescription == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CMTimeRangeCopyDescription", "10.7", _cMTimeRangeCopyDescriptionErr)
	}
	return _cMTimeRangeCopyDescription(allocator, range_), nil
}

// CMTimeRangeCopyDescription returns a string with a description of a time range.
//
// It panics if CMTimeRangeCopyDescription is unavailable at run time;
// use [TryCMTimeRangeCopyDescription] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeRangeCopyDescription(allocator:range:)
func CMTimeRangeCopyDescription(allocator corefoundation.CFAllocatorRef, range_ CMTimeRange) corefoundation.CFStringRef {
	result, callErr := TryCMTimeRangeCopyDescription(allocator, range_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeRangeEqual func(range1 CMTimeRange, range2 CMTimeRange) bool
var _cMTimeRangeEqualErr error

// TryCMTimeRangeEqual is like [CMTimeRangeEqual] but returns an error
// instead of panicking if CMTimeRangeEqual is unavailable at run time.
func TryCMTimeRangeEqual(range1 CMTimeRange, range2 CMTimeRange) (bool, error) {
	if _cMTimeRangeEqual == nil {
		return false, symbolCallError("CMTimeRangeEqual", "10.7", _cMTimeRangeEqualErr)
	}
	return _cMTimeRangeEqual(range1, range2), nil
}

// CMTimeRangeEqual returns a Boolean value that indicates whether two time ranges are equal.
//
// It panics if CMTimeRangeEqual is unavailable at run time;
// use [TryCMTimeRangeEqual] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeRangeEqual(_:_:)
func CMTimeRangeEqual(range1 CMTimeRange, range2 CMTimeRange) bool {
	result, callErr := TryCMTimeRangeEqual(range1, range2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeRangeFromTimeToTime func(start CMTime, end CMTime) CMTimeRange
var _cMTimeRangeFromTimeToTimeErr error

// TryCMTimeRangeFromTimeToTime is like [CMTimeRangeFromTimeToTime] but returns an error
// instead of panicking if CMTimeRangeFromTimeToTime is unavailable at run time.
func TryCMTimeRangeFromTimeToTime(start CMTime, end CMTime) (CMTimeRange, error) {
	if _cMTimeRangeFromTimeToTime == nil {
		return CMTimeRange{}, symbolCallError("CMTimeRangeFromTimeToTime", "10.7", _cMTimeRangeFromTimeToTimeErr)
	}
	return _cMTimeRangeFromTimeToTime(start, end), nil
}

// CMTimeRangeFromTimeToTime creates a valid time range from a start and end time.
//
// It panics if CMTimeRangeFromTimeToTime is unavailable at run time;
// use [TryCMTimeRangeFromTimeToTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeRangeFromTimeToTime(start:end:)
func CMTimeRangeFromTimeToTime(start CMTime, end CMTime) CMTimeRange {
	result, callErr := TryCMTimeRangeFromTimeToTime(start, end)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeRangeGetEnd func(range_ CMTimeRange) CMTime
var _cMTimeRangeGetEndErr error

// TryCMTimeRangeGetEnd is like [CMTimeRangeGetEnd] but returns an error
// instead of panicking if CMTimeRangeGetEnd is unavailable at run time.
func TryCMTimeRangeGetEnd(range_ CMTimeRange) (CMTime, error) {
	if _cMTimeRangeGetEnd == nil {
		return CMTime{}, symbolCallError("CMTimeRangeGetEnd", "10.7", _cMTimeRangeGetEndErr)
	}
	return _cMTimeRangeGetEnd(range_), nil
}

// CMTimeRangeGetEnd returns a time value that represents the end of a time range.
//
// It panics if CMTimeRangeGetEnd is unavailable at run time;
// use [TryCMTimeRangeGetEnd] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeRangeGetEnd(_:)
func CMTimeRangeGetEnd(range_ CMTimeRange) CMTime {
	result, callErr := TryCMTimeRangeGetEnd(range_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeRangeGetIntersection func(range_ CMTimeRange, otherRange CMTimeRange) CMTimeRange
var _cMTimeRangeGetIntersectionErr error

// TryCMTimeRangeGetIntersection is like [CMTimeRangeGetIntersection] but returns an error
// instead of panicking if CMTimeRangeGetIntersection is unavailable at run time.
func TryCMTimeRangeGetIntersection(range_ CMTimeRange, otherRange CMTimeRange) (CMTimeRange, error) {
	if _cMTimeRangeGetIntersection == nil {
		return CMTimeRange{}, symbolCallError("CMTimeRangeGetIntersection", "10.7", _cMTimeRangeGetIntersectionErr)
	}
	return _cMTimeRangeGetIntersection(range_, otherRange), nil
}

// CMTimeRangeGetIntersection returns a new time range with the time elements that are common between the input.
//
// It panics if CMTimeRangeGetIntersection is unavailable at run time;
// use [TryCMTimeRangeGetIntersection] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeRangeGetIntersection(_:otherRange:)
func CMTimeRangeGetIntersection(range_ CMTimeRange, otherRange CMTimeRange) CMTimeRange {
	result, callErr := TryCMTimeRangeGetIntersection(range_, otherRange)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeRangeGetUnion func(range_ CMTimeRange, otherRange CMTimeRange) CMTimeRange
var _cMTimeRangeGetUnionErr error

// TryCMTimeRangeGetUnion is like [CMTimeRangeGetUnion] but returns an error
// instead of panicking if CMTimeRangeGetUnion is unavailable at run time.
func TryCMTimeRangeGetUnion(range_ CMTimeRange, otherRange CMTimeRange) (CMTimeRange, error) {
	if _cMTimeRangeGetUnion == nil {
		return CMTimeRange{}, symbolCallError("CMTimeRangeGetUnion", "10.7", _cMTimeRangeGetUnionErr)
	}
	return _cMTimeRangeGetUnion(range_, otherRange), nil
}

// CMTimeRangeGetUnion returns a new time range with the time elements of the input.
//
// It panics if CMTimeRangeGetUnion is unavailable at run time;
// use [TryCMTimeRangeGetUnion] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeRangeGetUnion(_:otherRange:)
func CMTimeRangeGetUnion(range_ CMTimeRange, otherRange CMTimeRange) CMTimeRange {
	result, callErr := TryCMTimeRangeGetUnion(range_, otherRange)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeRangeMake func(start CMTime, duration CMTime) CMTimeRange
var _cMTimeRangeMakeErr error

// TryCMTimeRangeMake is like [CMTimeRangeMake] but returns an error
// instead of panicking if CMTimeRangeMake is unavailable at run time.
func TryCMTimeRangeMake(start CMTime, duration CMTime) (CMTimeRange, error) {
	if _cMTimeRangeMake == nil {
		return CMTimeRange{}, symbolCallError("CMTimeRangeMake", "10.7", _cMTimeRangeMakeErr)
	}
	return _cMTimeRangeMake(start, duration), nil
}

// CMTimeRangeMake creates a valid time range with a start time and duration.
//
// It panics if CMTimeRangeMake is unavailable at run time;
// use [TryCMTimeRangeMake] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeRangeMake(start:duration:)
func CMTimeRangeMake(start CMTime, duration CMTime) CMTimeRange {
	result, callErr := TryCMTimeRangeMake(start, duration)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeRangeMakeFromDictionary func(dictionaryRepresentation corefoundation.CFDictionaryRef) CMTimeRange
var _cMTimeRangeMakeFromDictionaryErr error

// TryCMTimeRangeMakeFromDictionary is like [CMTimeRangeMakeFromDictionary] but returns an error
// instead of panicking if CMTimeRangeMakeFromDictionary is unavailable at run time.
func TryCMTimeRangeMakeFromDictionary(dictionaryRepresentation corefoundation.CFDictionaryRef) (CMTimeRange, error) {
	if _cMTimeRangeMakeFromDictionary == nil {
		return CMTimeRange{}, symbolCallError("CMTimeRangeMakeFromDictionary", "10.7", _cMTimeRangeMakeFromDictionaryErr)
	}
	return _cMTimeRangeMakeFromDictionary(dictionaryRepresentation), nil
}

// CMTimeRangeMakeFromDictionary creates a time range from a dictionary representation of its fields.
//
// It panics if CMTimeRangeMakeFromDictionary is unavailable at run time;
// use [TryCMTimeRangeMakeFromDictionary] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeRangeMakeFromDictionary(_:)
func CMTimeRangeMakeFromDictionary(dictionaryRepresentation corefoundation.CFDictionaryRef) CMTimeRange {
	result, callErr := TryCMTimeRangeMakeFromDictionary(dictionaryRepresentation)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimeRangeShow func(range_ CMTimeRange)
var _cMTimeRangeShowErr error

// TryCMTimeRangeShow is like [CMTimeRangeShow] but returns an error
// instead of panicking if CMTimeRangeShow is unavailable at run time.
func TryCMTimeRangeShow(range_ CMTimeRange) error {
	if _cMTimeRangeShow == nil {
		return symbolCallError("CMTimeRangeShow", "10.7", _cMTimeRangeShowErr)
	}
	_cMTimeRangeShow(range_)
	return nil
}

// CMTimeRangeShow prints a description of the time range to standard error.
//
// It panics if CMTimeRangeShow is unavailable at run time;
// use [TryCMTimeRangeShow] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeRangeShow(_:)
func CMTimeRangeShow(range_ CMTimeRange) {
	if callErr := TryCMTimeRangeShow(range_); callErr != nil {
		panic(callErr)
	}
}

var _cMTimeShow func(time CMTime)
var _cMTimeShowErr error

// TryCMTimeShow is like [CMTimeShow] but returns an error
// instead of panicking if CMTimeShow is unavailable at run time.
func TryCMTimeShow(time CMTime) error {
	if _cMTimeShow == nil {
		return symbolCallError("CMTimeShow", "10.7", _cMTimeShowErr)
	}
	_cMTimeShow(time)
	return nil
}

// CMTimeShow prints a description of the time to the console.
//
// It panics if CMTimeShow is unavailable at run time;
// use [TryCMTimeShow] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeShow(_:)
func CMTimeShow(time CMTime) {
	if callErr := TryCMTimeShow(time); callErr != nil {
		panic(callErr)
	}
}

var _cMTimeSubtract func(lhs CMTime, rhs CMTime) CMTime
var _cMTimeSubtractErr error

// TryCMTimeSubtract is like [CMTimeSubtract] but returns an error
// instead of panicking if CMTimeSubtract is unavailable at run time.
func TryCMTimeSubtract(lhs CMTime, rhs CMTime) (CMTime, error) {
	if _cMTimeSubtract == nil {
		return CMTime{}, symbolCallError("CMTimeSubtract", "10.7", _cMTimeSubtractErr)
	}
	return _cMTimeSubtract(lhs, rhs), nil
}

// CMTimeSubtract returns the difference between two times.
//
// It panics if CMTimeSubtract is unavailable at run time;
// use [TryCMTimeSubtract] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimeSubtract(_:_:)
func CMTimeSubtract(lhs CMTime, rhs CMTime) CMTime {
	result, callErr := TryCMTimeSubtract(lhs, rhs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseAddTimer func(timebase CMTimebaseRef, timer corefoundation.CFRunLoopTimerRef, runloop corefoundation.CFRunLoopRef) int32
var _cMTimebaseAddTimerErr error

// TryCMTimebaseAddTimer is like [CMTimebaseAddTimer] but returns an error
// instead of panicking if CMTimebaseAddTimer is unavailable at run time.
func TryCMTimebaseAddTimer(timebase CMTimebaseRef, timer corefoundation.CFRunLoopTimerRef, runloop corefoundation.CFRunLoopRef) (int32, error) {
	if _cMTimebaseAddTimer == nil {
		return 0, symbolCallError("CMTimebaseAddTimer", "10.8", _cMTimebaseAddTimerErr)
	}
	return _cMTimebaseAddTimer(timebase, timer, runloop), nil
}

// CMTimebaseAddTimer adds the timer to the list of timers the timebase manages.
//
// It panics if CMTimebaseAddTimer is unavailable at run time;
// use [TryCMTimebaseAddTimer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseAddTimer(_:timer:runloop:)
func CMTimebaseAddTimer(timebase CMTimebaseRef, timer corefoundation.CFRunLoopTimerRef, runloop corefoundation.CFRunLoopRef) int32 {
	result, callErr := TryCMTimebaseAddTimer(timebase, timer, runloop)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseAddTimerDispatchSource func(timebase CMTimebaseRef, timerSource uintptr) int32
var _cMTimebaseAddTimerDispatchSourceErr error

// TryCMTimebaseAddTimerDispatchSource is like [CMTimebaseAddTimerDispatchSource] but returns an error
// instead of panicking if CMTimebaseAddTimerDispatchSource is unavailable at run time.
func TryCMTimebaseAddTimerDispatchSource(timebase CMTimebaseRef, timerSource dispatch.Source) (int32, error) {
	if _cMTimebaseAddTimerDispatchSource == nil {
		return 0, symbolCallError("CMTimebaseAddTimerDispatchSource", "10.8", _cMTimebaseAddTimerDispatchSourceErr)
	}
	return _cMTimebaseAddTimerDispatchSource(timebase, uintptr(timerSource.Handle())), nil
}

// CMTimebaseAddTimerDispatchSource adds the timer dispatch source to the list of timers the timebase manages.
//
// It panics if CMTimebaseAddTimerDispatchSource is unavailable at run time;
// use [TryCMTimebaseAddTimerDispatchSource] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseAddTimerDispatchSource(_:timerSource:)
func CMTimebaseAddTimerDispatchSource(timebase CMTimebaseRef, timerSource dispatch.Source) int32 {
	result, callErr := TryCMTimebaseAddTimerDispatchSource(timebase, timerSource)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseCopySource func(timebase CMTimebaseRef) CMClockOrTimebaseRef
var _cMTimebaseCopySourceErr error

// TryCMTimebaseCopySource is like [CMTimebaseCopySource] but returns an error
// instead of panicking if CMTimebaseCopySource is unavailable at run time.
func TryCMTimebaseCopySource(timebase CMTimebaseRef) (CMClockOrTimebaseRef, error) {
	if _cMTimebaseCopySource == nil {
		return *new(CMClockOrTimebaseRef), symbolCallError("CMTimebaseCopySource", "10.11", _cMTimebaseCopySourceErr)
	}
	return _cMTimebaseCopySource(timebase), nil
}

// CMTimebaseCopySource returns the immediate source — either a clock or timebase — of a timebase.
//
// It panics if CMTimebaseCopySource is unavailable at run time;
// use [TryCMTimebaseCopySource] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseCopySource(_:)
func CMTimebaseCopySource(timebase CMTimebaseRef) CMClockOrTimebaseRef {
	result, callErr := TryCMTimebaseCopySource(timebase)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseCopySourceClock func(timebase CMTimebaseRef) CMClockRef
var _cMTimebaseCopySourceClockErr error

// TryCMTimebaseCopySourceClock is like [CMTimebaseCopySourceClock] but returns an error
// instead of panicking if CMTimebaseCopySourceClock is unavailable at run time.
func TryCMTimebaseCopySourceClock(timebase CMTimebaseRef) (CMClockRef, error) {
	if _cMTimebaseCopySourceClock == nil {
		return *new(CMClockRef), symbolCallError("CMTimebaseCopySourceClock", "10.11", _cMTimebaseCopySourceClockErr)
	}
	return _cMTimebaseCopySourceClock(timebase), nil
}

// CMTimebaseCopySourceClock returns the immediate source clock of a timebase.
//
// It panics if CMTimebaseCopySourceClock is unavailable at run time;
// use [TryCMTimebaseCopySourceClock] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseCopySourceClock(_:)
func CMTimebaseCopySourceClock(timebase CMTimebaseRef) CMClockRef {
	result, callErr := TryCMTimebaseCopySourceClock(timebase)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseCopySourceTimebase func(timebase CMTimebaseRef) CMTimebaseRef
var _cMTimebaseCopySourceTimebaseErr error

// TryCMTimebaseCopySourceTimebase is like [CMTimebaseCopySourceTimebase] but returns an error
// instead of panicking if CMTimebaseCopySourceTimebase is unavailable at run time.
func TryCMTimebaseCopySourceTimebase(timebase CMTimebaseRef) (CMTimebaseRef, error) {
	if _cMTimebaseCopySourceTimebase == nil {
		return *new(CMTimebaseRef), symbolCallError("CMTimebaseCopySourceTimebase", "10.11", _cMTimebaseCopySourceTimebaseErr)
	}
	return _cMTimebaseCopySourceTimebase(timebase), nil
}

// CMTimebaseCopySourceTimebase returns the immediate source timebase of a timebase.
//
// It panics if CMTimebaseCopySourceTimebase is unavailable at run time;
// use [TryCMTimebaseCopySourceTimebase] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseCopySourceTimebase(_:)
func CMTimebaseCopySourceTimebase(timebase CMTimebaseRef) CMTimebaseRef {
	result, callErr := TryCMTimebaseCopySourceTimebase(timebase)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseCopyUltimateSourceClock func(timebase CMTimebaseRef) CMClockRef
var _cMTimebaseCopyUltimateSourceClockErr error

// TryCMTimebaseCopyUltimateSourceClock is like [CMTimebaseCopyUltimateSourceClock] but returns an error
// instead of panicking if CMTimebaseCopyUltimateSourceClock is unavailable at run time.
func TryCMTimebaseCopyUltimateSourceClock(timebase CMTimebaseRef) (CMClockRef, error) {
	if _cMTimebaseCopyUltimateSourceClock == nil {
		return *new(CMClockRef), symbolCallError("CMTimebaseCopyUltimateSourceClock", "10.11", _cMTimebaseCopyUltimateSourceClockErr)
	}
	return _cMTimebaseCopyUltimateSourceClock(timebase), nil
}

// CMTimebaseCopyUltimateSourceClock returns the source clock that’s the source of all of a timebase’s source timebases.
//
// It panics if CMTimebaseCopyUltimateSourceClock is unavailable at run time;
// use [TryCMTimebaseCopyUltimateSourceClock] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseCopyUltimateSourceClock(_:)
func CMTimebaseCopyUltimateSourceClock(timebase CMTimebaseRef) CMClockRef {
	result, callErr := TryCMTimebaseCopyUltimateSourceClock(timebase)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseCreateWithSourceClock func(allocator corefoundation.CFAllocatorRef, sourceClock CMClockRef, timebaseOut *CMTimebaseRef) int32
var _cMTimebaseCreateWithSourceClockErr error

// TryCMTimebaseCreateWithSourceClock is like [CMTimebaseCreateWithSourceClock] but returns an error
// instead of panicking if CMTimebaseCreateWithSourceClock is unavailable at run time.
func TryCMTimebaseCreateWithSourceClock(allocator corefoundation.CFAllocatorRef, sourceClock CMClockRef, timebaseOut *CMTimebaseRef) (int32, error) {
	if _cMTimebaseCreateWithSourceClock == nil {
		return 0, symbolCallError("CMTimebaseCreateWithSourceClock", "10.8", _cMTimebaseCreateWithSourceClockErr)
	}
	return _cMTimebaseCreateWithSourceClock(allocator, sourceClock, timebaseOut), nil
}

// CMTimebaseCreateWithSourceClock creates a timebase by using a source clock.
//
// It panics if CMTimebaseCreateWithSourceClock is unavailable at run time;
// use [TryCMTimebaseCreateWithSourceClock] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseCreateWithSourceClock(allocator:sourceClock:timebaseOut:)
func CMTimebaseCreateWithSourceClock(allocator corefoundation.CFAllocatorRef, sourceClock CMClockRef, timebaseOut *CMTimebaseRef) int32 {
	result, callErr := TryCMTimebaseCreateWithSourceClock(allocator, sourceClock, timebaseOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseCreateWithSourceTimebase func(allocator corefoundation.CFAllocatorRef, sourceTimebase CMTimebaseRef, timebaseOut *CMTimebaseRef) int32
var _cMTimebaseCreateWithSourceTimebaseErr error

// TryCMTimebaseCreateWithSourceTimebase is like [CMTimebaseCreateWithSourceTimebase] but returns an error
// instead of panicking if CMTimebaseCreateWithSourceTimebase is unavailable at run time.
func TryCMTimebaseCreateWithSourceTimebase(allocator corefoundation.CFAllocatorRef, sourceTimebase CMTimebaseRef, timebaseOut *CMTimebaseRef) (int32, error) {
	if _cMTimebaseCreateWithSourceTimebase == nil {
		return 0, symbolCallError("CMTimebaseCreateWithSourceTimebase", "10.8", _cMTimebaseCreateWithSourceTimebaseErr)
	}
	return _cMTimebaseCreateWithSourceTimebase(allocator, sourceTimebase, timebaseOut), nil
}

// CMTimebaseCreateWithSourceTimebase creates a timebase by using a source timebase.
//
// It panics if CMTimebaseCreateWithSourceTimebase is unavailable at run time;
// use [TryCMTimebaseCreateWithSourceTimebase] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseCreateWithSourceTimebase(allocator:sourceTimebase:timebaseOut:)
func CMTimebaseCreateWithSourceTimebase(allocator corefoundation.CFAllocatorRef, sourceTimebase CMTimebaseRef, timebaseOut *CMTimebaseRef) int32 {
	result, callErr := TryCMTimebaseCreateWithSourceTimebase(allocator, sourceTimebase, timebaseOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseGetEffectiveRate func(timebase CMTimebaseRef) float64
var _cMTimebaseGetEffectiveRateErr error

// TryCMTimebaseGetEffectiveRate is like [CMTimebaseGetEffectiveRate] but returns an error
// instead of panicking if CMTimebaseGetEffectiveRate is unavailable at run time.
func TryCMTimebaseGetEffectiveRate(timebase CMTimebaseRef) (float64, error) {
	if _cMTimebaseGetEffectiveRate == nil {
		return 0.0, symbolCallError("CMTimebaseGetEffectiveRate", "10.8", _cMTimebaseGetEffectiveRateErr)
	}
	return _cMTimebaseGetEffectiveRate(timebase), nil
}

// CMTimebaseGetEffectiveRate returns the effective rate of a timebase, which combines its rate with the rates of all its host timebases.
//
// It panics if CMTimebaseGetEffectiveRate is unavailable at run time;
// use [TryCMTimebaseGetEffectiveRate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseGetEffectiveRate(_:)
func CMTimebaseGetEffectiveRate(timebase CMTimebaseRef) float64 {
	result, callErr := TryCMTimebaseGetEffectiveRate(timebase)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseGetMaster func(timebase CMTimebaseRef) CMClockOrTimebaseRef
var _cMTimebaseGetMasterErr error

// TryCMTimebaseGetMaster is like [CMTimebaseGetMaster] but returns an error
// instead of panicking if CMTimebaseGetMaster is unavailable at run time.
func TryCMTimebaseGetMaster(timebase CMTimebaseRef) (CMClockOrTimebaseRef, error) {
	if _cMTimebaseGetMaster == nil {
		return *new(CMClockOrTimebaseRef), symbolCallError("CMTimebaseGetMaster", "10.8", _cMTimebaseGetMasterErr)
	}
	return _cMTimebaseGetMaster(timebase), nil
}

// CMTimebaseGetMaster returns the immediate host (either timebase or clock) of a timebase.
//
// It panics if CMTimebaseGetMaster is unavailable at run time;
// use [TryCMTimebaseGetMaster] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.11. Use [CMTimebaseCopySource(_:)](<https://developer.apple.com/documentation/CoreMedia/CMTimebaseCopySource(_:)>) instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseGetMaster(_:)
func CMTimebaseGetMaster(timebase CMTimebaseRef) CMClockOrTimebaseRef {
	result, callErr := TryCMTimebaseGetMaster(timebase)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseGetMasterClock func(timebase CMTimebaseRef) CMClockRef
var _cMTimebaseGetMasterClockErr error

// TryCMTimebaseGetMasterClock is like [CMTimebaseGetMasterClock] but returns an error
// instead of panicking if CMTimebaseGetMasterClock is unavailable at run time.
func TryCMTimebaseGetMasterClock(timebase CMTimebaseRef) (CMClockRef, error) {
	if _cMTimebaseGetMasterClock == nil {
		return *new(CMClockRef), symbolCallError("CMTimebaseGetMasterClock", "10.8", _cMTimebaseGetMasterClockErr)
	}
	return _cMTimebaseGetMasterClock(timebase), nil
}

// CMTimebaseGetMasterClock returns the immediate host clock of a timebase.
//
// It panics if CMTimebaseGetMasterClock is unavailable at run time;
// use [TryCMTimebaseGetMasterClock] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.11. Use [CMTimebaseCopySourceClock(_:)](<https://developer.apple.com/documentation/CoreMedia/CMTimebaseCopySourceClock(_:)>) instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseGetMasterClock(_:)
func CMTimebaseGetMasterClock(timebase CMTimebaseRef) CMClockRef {
	result, callErr := TryCMTimebaseGetMasterClock(timebase)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseGetMasterTimebase func(timebase CMTimebaseRef) CMTimebaseRef
var _cMTimebaseGetMasterTimebaseErr error

// TryCMTimebaseGetMasterTimebase is like [CMTimebaseGetMasterTimebase] but returns an error
// instead of panicking if CMTimebaseGetMasterTimebase is unavailable at run time.
func TryCMTimebaseGetMasterTimebase(timebase CMTimebaseRef) (CMTimebaseRef, error) {
	if _cMTimebaseGetMasterTimebase == nil {
		return *new(CMTimebaseRef), symbolCallError("CMTimebaseGetMasterTimebase", "10.8", _cMTimebaseGetMasterTimebaseErr)
	}
	return _cMTimebaseGetMasterTimebase(timebase), nil
}

// CMTimebaseGetMasterTimebase returns the immediate host timebase of a timebase.
//
// It panics if CMTimebaseGetMasterTimebase is unavailable at run time;
// use [TryCMTimebaseGetMasterTimebase] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.11. Use [CMTimebaseCopySourceTimebase(_:)](<https://developer.apple.com/documentation/CoreMedia/CMTimebaseCopySourceTimebase(_:)>) instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseGetMasterTimebase(_:)
func CMTimebaseGetMasterTimebase(timebase CMTimebaseRef) CMTimebaseRef {
	result, callErr := TryCMTimebaseGetMasterTimebase(timebase)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseGetRate func(timebase CMTimebaseRef) float64
var _cMTimebaseGetRateErr error

// TryCMTimebaseGetRate is like [CMTimebaseGetRate] but returns an error
// instead of panicking if CMTimebaseGetRate is unavailable at run time.
func TryCMTimebaseGetRate(timebase CMTimebaseRef) (float64, error) {
	if _cMTimebaseGetRate == nil {
		return 0.0, symbolCallError("CMTimebaseGetRate", "10.8", _cMTimebaseGetRateErr)
	}
	return _cMTimebaseGetRate(timebase), nil
}

// CMTimebaseGetRate returns the current rate of a timebase.
//
// It panics if CMTimebaseGetRate is unavailable at run time;
// use [TryCMTimebaseGetRate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseGetRate(_:)
func CMTimebaseGetRate(timebase CMTimebaseRef) float64 {
	result, callErr := TryCMTimebaseGetRate(timebase)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseGetTime func(timebase CMTimebaseRef) CMTime
var _cMTimebaseGetTimeErr error

// TryCMTimebaseGetTime is like [CMTimebaseGetTime] but returns an error
// instead of panicking if CMTimebaseGetTime is unavailable at run time.
func TryCMTimebaseGetTime(timebase CMTimebaseRef) (CMTime, error) {
	if _cMTimebaseGetTime == nil {
		return CMTime{}, symbolCallError("CMTimebaseGetTime", "10.8", _cMTimebaseGetTimeErr)
	}
	return _cMTimebaseGetTime(timebase), nil
}

// CMTimebaseGetTime returns the current time from a timebase.
//
// It panics if CMTimebaseGetTime is unavailable at run time;
// use [TryCMTimebaseGetTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseGetTime(_:)
func CMTimebaseGetTime(timebase CMTimebaseRef) CMTime {
	result, callErr := TryCMTimebaseGetTime(timebase)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseGetTimeAndRate func(timebase CMTimebaseRef, timeOut *CMTime, rateOut *float64) int32
var _cMTimebaseGetTimeAndRateErr error

// TryCMTimebaseGetTimeAndRate is like [CMTimebaseGetTimeAndRate] but returns an error
// instead of panicking if CMTimebaseGetTimeAndRate is unavailable at run time.
func TryCMTimebaseGetTimeAndRate(timebase CMTimebaseRef, timeOut *CMTime, rateOut *float64) (int32, error) {
	if _cMTimebaseGetTimeAndRate == nil {
		return 0, symbolCallError("CMTimebaseGetTimeAndRate", "10.8", _cMTimebaseGetTimeAndRateErr)
	}
	return _cMTimebaseGetTimeAndRate(timebase, timeOut, rateOut), nil
}

// CMTimebaseGetTimeAndRate returns the current time and rate of a timebase.
//
// It panics if CMTimebaseGetTimeAndRate is unavailable at run time;
// use [TryCMTimebaseGetTimeAndRate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseGetTimeAndRate(_:timeOut:rateOut:)
func CMTimebaseGetTimeAndRate(timebase CMTimebaseRef, timeOut *CMTime, rateOut *float64) int32 {
	result, callErr := TryCMTimebaseGetTimeAndRate(timebase, timeOut, rateOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseGetTimeWithTimeScale func(timebase CMTimebaseRef, timescale CMTimeScale, method CMTimeRoundingMethod) CMTime
var _cMTimebaseGetTimeWithTimeScaleErr error

// TryCMTimebaseGetTimeWithTimeScale is like [CMTimebaseGetTimeWithTimeScale] but returns an error
// instead of panicking if CMTimebaseGetTimeWithTimeScale is unavailable at run time.
func TryCMTimebaseGetTimeWithTimeScale(timebase CMTimebaseRef, timescale CMTimeScale, method CMTimeRoundingMethod) (CMTime, error) {
	if _cMTimebaseGetTimeWithTimeScale == nil {
		return CMTime{}, symbolCallError("CMTimebaseGetTimeWithTimeScale", "10.8", _cMTimebaseGetTimeWithTimeScaleErr)
	}
	return _cMTimebaseGetTimeWithTimeScale(timebase, timescale, method), nil
}

// CMTimebaseGetTimeWithTimeScale returns the current time from a timebase in the specified timescale.
//
// It panics if CMTimebaseGetTimeWithTimeScale is unavailable at run time;
// use [TryCMTimebaseGetTimeWithTimeScale] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseGetTimeWithTimeScale(_:timescale:method:)
func CMTimebaseGetTimeWithTimeScale(timebase CMTimebaseRef, timescale CMTimeScale, method CMTimeRoundingMethod) CMTime {
	result, callErr := TryCMTimebaseGetTimeWithTimeScale(timebase, timescale, method)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseGetTypeID func() uint
var _cMTimebaseGetTypeIDErr error

// TryCMTimebaseGetTypeID is like [CMTimebaseGetTypeID] but returns an error
// instead of panicking if CMTimebaseGetTypeID is unavailable at run time.
func TryCMTimebaseGetTypeID() (uint, error) {
	if _cMTimebaseGetTypeID == nil {
		return 0, symbolCallError("CMTimebaseGetTypeID", "10.8", _cMTimebaseGetTypeIDErr)
	}
	return _cMTimebaseGetTypeID(), nil
}

// CMTimebaseGetTypeID returns the Core Foundation type identifier that identifies a timebase object.
//
// It panics if CMTimebaseGetTypeID is unavailable at run time;
// use [TryCMTimebaseGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseGetTypeID()
func CMTimebaseGetTypeID() uint {
	result, callErr := TryCMTimebaseGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseGetUltimateMasterClock func(timebase CMTimebaseRef) CMClockRef
var _cMTimebaseGetUltimateMasterClockErr error

// TryCMTimebaseGetUltimateMasterClock is like [CMTimebaseGetUltimateMasterClock] but returns an error
// instead of panicking if CMTimebaseGetUltimateMasterClock is unavailable at run time.
func TryCMTimebaseGetUltimateMasterClock(timebase CMTimebaseRef) (CMClockRef, error) {
	if _cMTimebaseGetUltimateMasterClock == nil {
		return *new(CMClockRef), symbolCallError("CMTimebaseGetUltimateMasterClock", "10.8", _cMTimebaseGetUltimateMasterClockErr)
	}
	return _cMTimebaseGetUltimateMasterClock(timebase), nil
}

// CMTimebaseGetUltimateMasterClock returns the host clock that is the host of all of a timebase’s host timebases.
//
// It panics if CMTimebaseGetUltimateMasterClock is unavailable at run time;
// use [TryCMTimebaseGetUltimateMasterClock] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.11. Use [CMTimebaseCopyUltimateSourceClock(_:)](<https://developer.apple.com/documentation/CoreMedia/CMTimebaseCopyUltimateSourceClock(_:)>) instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseGetUltimateMasterClock(_:)
func CMTimebaseGetUltimateMasterClock(timebase CMTimebaseRef) CMClockRef {
	result, callErr := TryCMTimebaseGetUltimateMasterClock(timebase)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseNotificationBarrier func(timebase CMTimebaseRef) int32
var _cMTimebaseNotificationBarrierErr error

// TryCMTimebaseNotificationBarrier is like [CMTimebaseNotificationBarrier] but returns an error
// instead of panicking if CMTimebaseNotificationBarrier is unavailable at run time.
func TryCMTimebaseNotificationBarrier(timebase CMTimebaseRef) (int32, error) {
	if _cMTimebaseNotificationBarrier == nil {
		return 0, symbolCallError("CMTimebaseNotificationBarrier", "10.8", _cMTimebaseNotificationBarrierErr)
	}
	return _cMTimebaseNotificationBarrier(timebase), nil
}

// CMTimebaseNotificationBarrier requests that the timebase wait until it isn’t posting notifications.
//
// It panics if CMTimebaseNotificationBarrier is unavailable at run time;
// use [TryCMTimebaseNotificationBarrier] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseNotificationBarrier(_:)
func CMTimebaseNotificationBarrier(timebase CMTimebaseRef) int32 {
	result, callErr := TryCMTimebaseNotificationBarrier(timebase)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseRemoveTimer func(timebase CMTimebaseRef, timer corefoundation.CFRunLoopTimerRef) int32
var _cMTimebaseRemoveTimerErr error

// TryCMTimebaseRemoveTimer is like [CMTimebaseRemoveTimer] but returns an error
// instead of panicking if CMTimebaseRemoveTimer is unavailable at run time.
func TryCMTimebaseRemoveTimer(timebase CMTimebaseRef, timer corefoundation.CFRunLoopTimerRef) (int32, error) {
	if _cMTimebaseRemoveTimer == nil {
		return 0, symbolCallError("CMTimebaseRemoveTimer", "10.8", _cMTimebaseRemoveTimerErr)
	}
	return _cMTimebaseRemoveTimer(timebase, timer), nil
}

// CMTimebaseRemoveTimer removes the timer from the list of timers the timebase manages.
//
// It panics if CMTimebaseRemoveTimer is unavailable at run time;
// use [TryCMTimebaseRemoveTimer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseRemoveTimer(_:timer:)
func CMTimebaseRemoveTimer(timebase CMTimebaseRef, timer corefoundation.CFRunLoopTimerRef) int32 {
	result, callErr := TryCMTimebaseRemoveTimer(timebase, timer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseRemoveTimerDispatchSource func(timebase CMTimebaseRef, timerSource uintptr) int32
var _cMTimebaseRemoveTimerDispatchSourceErr error

// TryCMTimebaseRemoveTimerDispatchSource is like [CMTimebaseRemoveTimerDispatchSource] but returns an error
// instead of panicking if CMTimebaseRemoveTimerDispatchSource is unavailable at run time.
func TryCMTimebaseRemoveTimerDispatchSource(timebase CMTimebaseRef, timerSource dispatch.Source) (int32, error) {
	if _cMTimebaseRemoveTimerDispatchSource == nil {
		return 0, symbolCallError("CMTimebaseRemoveTimerDispatchSource", "10.8", _cMTimebaseRemoveTimerDispatchSourceErr)
	}
	return _cMTimebaseRemoveTimerDispatchSource(timebase, uintptr(timerSource.Handle())), nil
}

// CMTimebaseRemoveTimerDispatchSource removes the timer dispatch source from the list of timers the timebase manages.
//
// It panics if CMTimebaseRemoveTimerDispatchSource is unavailable at run time;
// use [TryCMTimebaseRemoveTimerDispatchSource] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseRemoveTimerDispatchSource(_:timerSource:)
func CMTimebaseRemoveTimerDispatchSource(timebase CMTimebaseRef, timerSource dispatch.Source) int32 {
	result, callErr := TryCMTimebaseRemoveTimerDispatchSource(timebase, timerSource)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseSetAnchorTime func(timebase CMTimebaseRef, timebaseTime CMTime, immediateSourceTime CMTime) int32
var _cMTimebaseSetAnchorTimeErr error

// TryCMTimebaseSetAnchorTime is like [CMTimebaseSetAnchorTime] but returns an error
// instead of panicking if CMTimebaseSetAnchorTime is unavailable at run time.
func TryCMTimebaseSetAnchorTime(timebase CMTimebaseRef, timebaseTime CMTime, immediateSourceTime CMTime) (int32, error) {
	if _cMTimebaseSetAnchorTime == nil {
		return 0, symbolCallError("CMTimebaseSetAnchorTime", "10.8", _cMTimebaseSetAnchorTimeErr)
	}
	return _cMTimebaseSetAnchorTime(timebase, timebaseTime, immediateSourceTime), nil
}

// CMTimebaseSetAnchorTime sets the time of a timebase at a particular host time.
//
// It panics if CMTimebaseSetAnchorTime is unavailable at run time;
// use [TryCMTimebaseSetAnchorTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseSetAnchorTime(_:timebaseTime:immediateSourceTime:)
func CMTimebaseSetAnchorTime(timebase CMTimebaseRef, timebaseTime CMTime, immediateSourceTime CMTime) int32 {
	result, callErr := TryCMTimebaseSetAnchorTime(timebase, timebaseTime, immediateSourceTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseSetRate func(timebase CMTimebaseRef, rate float64) int32
var _cMTimebaseSetRateErr error

// TryCMTimebaseSetRate is like [CMTimebaseSetRate] but returns an error
// instead of panicking if CMTimebaseSetRate is unavailable at run time.
func TryCMTimebaseSetRate(timebase CMTimebaseRef, rate float64) (int32, error) {
	if _cMTimebaseSetRate == nil {
		return 0, symbolCallError("CMTimebaseSetRate", "10.8", _cMTimebaseSetRateErr)
	}
	return _cMTimebaseSetRate(timebase, rate), nil
}

// CMTimebaseSetRate sets the rate of a timebase.
//
// It panics if CMTimebaseSetRate is unavailable at run time;
// use [TryCMTimebaseSetRate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseSetRate(_:rate:)
func CMTimebaseSetRate(timebase CMTimebaseRef, rate float64) int32 {
	result, callErr := TryCMTimebaseSetRate(timebase, rate)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseSetRateAndAnchorTime func(timebase CMTimebaseRef, rate float64, timebaseTime CMTime, immediateSourceTime CMTime) int32
var _cMTimebaseSetRateAndAnchorTimeErr error

// TryCMTimebaseSetRateAndAnchorTime is like [CMTimebaseSetRateAndAnchorTime] but returns an error
// instead of panicking if CMTimebaseSetRateAndAnchorTime is unavailable at run time.
func TryCMTimebaseSetRateAndAnchorTime(timebase CMTimebaseRef, rate float64, timebaseTime CMTime, immediateSourceTime CMTime) (int32, error) {
	if _cMTimebaseSetRateAndAnchorTime == nil {
		return 0, symbolCallError("CMTimebaseSetRateAndAnchorTime", "10.8", _cMTimebaseSetRateAndAnchorTimeErr)
	}
	return _cMTimebaseSetRateAndAnchorTime(timebase, rate, timebaseTime, immediateSourceTime), nil
}

// CMTimebaseSetRateAndAnchorTime sets the time of a timebase at a particular host time, and changes the rate at exactly that time.
//
// It panics if CMTimebaseSetRateAndAnchorTime is unavailable at run time;
// use [TryCMTimebaseSetRateAndAnchorTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseSetRateAndAnchorTime(_:rate:anchorTime:immediateSourceTime:)
func CMTimebaseSetRateAndAnchorTime(timebase CMTimebaseRef, rate float64, timebaseTime CMTime, immediateSourceTime CMTime) int32 {
	result, callErr := TryCMTimebaseSetRateAndAnchorTime(timebase, rate, timebaseTime, immediateSourceTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseSetSourceClock func(timebase CMTimebaseRef, newSourceClock CMClockRef) int32
var _cMTimebaseSetSourceClockErr error

// TryCMTimebaseSetSourceClock is like [CMTimebaseSetSourceClock] but returns an error
// instead of panicking if CMTimebaseSetSourceClock is unavailable at run time.
func TryCMTimebaseSetSourceClock(timebase CMTimebaseRef, newSourceClock CMClockRef) (int32, error) {
	if _cMTimebaseSetSourceClock == nil {
		return 0, symbolCallError("CMTimebaseSetSourceClock", "10.8", _cMTimebaseSetSourceClockErr)
	}
	return _cMTimebaseSetSourceClock(timebase, newSourceClock), nil
}

// CMTimebaseSetSourceClock sets the source clock of a timebase.
//
// It panics if CMTimebaseSetSourceClock is unavailable at run time;
// use [TryCMTimebaseSetSourceClock] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseSetSourceClock(_:_:)
func CMTimebaseSetSourceClock(timebase CMTimebaseRef, newSourceClock CMClockRef) int32 {
	result, callErr := TryCMTimebaseSetSourceClock(timebase, newSourceClock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseSetSourceTimebase func(timebase CMTimebaseRef, newSourceTimebase CMTimebaseRef) int32
var _cMTimebaseSetSourceTimebaseErr error

// TryCMTimebaseSetSourceTimebase is like [CMTimebaseSetSourceTimebase] but returns an error
// instead of panicking if CMTimebaseSetSourceTimebase is unavailable at run time.
func TryCMTimebaseSetSourceTimebase(timebase CMTimebaseRef, newSourceTimebase CMTimebaseRef) (int32, error) {
	if _cMTimebaseSetSourceTimebase == nil {
		return 0, symbolCallError("CMTimebaseSetSourceTimebase", "10.8", _cMTimebaseSetSourceTimebaseErr)
	}
	return _cMTimebaseSetSourceTimebase(timebase, newSourceTimebase), nil
}

// CMTimebaseSetSourceTimebase sets the source timebase of a timebase.
//
// It panics if CMTimebaseSetSourceTimebase is unavailable at run time;
// use [TryCMTimebaseSetSourceTimebase] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseSetSourceTimebase(_:_:)
func CMTimebaseSetSourceTimebase(timebase CMTimebaseRef, newSourceTimebase CMTimebaseRef) int32 {
	result, callErr := TryCMTimebaseSetSourceTimebase(timebase, newSourceTimebase)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseSetTime func(timebase CMTimebaseRef, time CMTime) int32
var _cMTimebaseSetTimeErr error

// TryCMTimebaseSetTime is like [CMTimebaseSetTime] but returns an error
// instead of panicking if CMTimebaseSetTime is unavailable at run time.
func TryCMTimebaseSetTime(timebase CMTimebaseRef, time CMTime) (int32, error) {
	if _cMTimebaseSetTime == nil {
		return 0, symbolCallError("CMTimebaseSetTime", "10.8", _cMTimebaseSetTimeErr)
	}
	return _cMTimebaseSetTime(timebase, time), nil
}

// CMTimebaseSetTime sets the current time of a timebase.
//
// It panics if CMTimebaseSetTime is unavailable at run time;
// use [TryCMTimebaseSetTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseSetTime(_:time:)
func CMTimebaseSetTime(timebase CMTimebaseRef, time CMTime) int32 {
	result, callErr := TryCMTimebaseSetTime(timebase, time)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseSetTimerDispatchSourceNextFireTime func(timebase CMTimebaseRef, timerSource uintptr, fireTime CMTime, flags uint32) int32
var _cMTimebaseSetTimerDispatchSourceNextFireTimeErr error

// TryCMTimebaseSetTimerDispatchSourceNextFireTime is like [CMTimebaseSetTimerDispatchSourceNextFireTime] but returns an error
// instead of panicking if CMTimebaseSetTimerDispatchSourceNextFireTime is unavailable at run time.
func TryCMTimebaseSetTimerDispatchSourceNextFireTime(timebase CMTimebaseRef, timerSource dispatch.Source, fireTime CMTime, flags uint32) (int32, error) {
	if _cMTimebaseSetTimerDispatchSourceNextFireTime == nil {
		return 0, symbolCallError("CMTimebaseSetTimerDispatchSourceNextFireTime", "10.8", _cMTimebaseSetTimerDispatchSourceNextFireTimeErr)
	}
	return _cMTimebaseSetTimerDispatchSourceNextFireTime(timebase, uintptr(timerSource.Handle()), fireTime, flags), nil
}

// CMTimebaseSetTimerDispatchSourceNextFireTime sets the time on the timebase’s timeline at which the timer dispatch source should fire next.
//
// It panics if CMTimebaseSetTimerDispatchSourceNextFireTime is unavailable at run time;
// use [TryCMTimebaseSetTimerDispatchSourceNextFireTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseSetTimerDispatchSourceNextFireTime(_:timerSource:fireTime:flags:)
func CMTimebaseSetTimerDispatchSourceNextFireTime(timebase CMTimebaseRef, timerSource dispatch.Source, fireTime CMTime, flags uint32) int32 {
	result, callErr := TryCMTimebaseSetTimerDispatchSourceNextFireTime(timebase, timerSource, fireTime, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseSetTimerDispatchSourceToFireImmediately func(timebase CMTimebaseRef, timerSource uintptr) int32
var _cMTimebaseSetTimerDispatchSourceToFireImmediatelyErr error

// TryCMTimebaseSetTimerDispatchSourceToFireImmediately is like [CMTimebaseSetTimerDispatchSourceToFireImmediately] but returns an error
// instead of panicking if CMTimebaseSetTimerDispatchSourceToFireImmediately is unavailable at run time.
func TryCMTimebaseSetTimerDispatchSourceToFireImmediately(timebase CMTimebaseRef, timerSource dispatch.Source) (int32, error) {
	if _cMTimebaseSetTimerDispatchSourceToFireImmediately == nil {
		return 0, symbolCallError("CMTimebaseSetTimerDispatchSourceToFireImmediately", "10.8", _cMTimebaseSetTimerDispatchSourceToFireImmediatelyErr)
	}
	return _cMTimebaseSetTimerDispatchSourceToFireImmediately(timebase, uintptr(timerSource.Handle())), nil
}

// CMTimebaseSetTimerDispatchSourceToFireImmediately sets the timer dispatch source to fire immediately once, overriding any previous timer call.
//
// It panics if CMTimebaseSetTimerDispatchSourceToFireImmediately is unavailable at run time;
// use [TryCMTimebaseSetTimerDispatchSourceToFireImmediately] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseSetTimerDispatchSourceToFireImmediately(_:timerSource:)
func CMTimebaseSetTimerDispatchSourceToFireImmediately(timebase CMTimebaseRef, timerSource dispatch.Source) int32 {
	result, callErr := TryCMTimebaseSetTimerDispatchSourceToFireImmediately(timebase, timerSource)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseSetTimerNextFireTime func(timebase CMTimebaseRef, timer corefoundation.CFRunLoopTimerRef, fireTime CMTime, flags uint32) int32
var _cMTimebaseSetTimerNextFireTimeErr error

// TryCMTimebaseSetTimerNextFireTime is like [CMTimebaseSetTimerNextFireTime] but returns an error
// instead of panicking if CMTimebaseSetTimerNextFireTime is unavailable at run time.
func TryCMTimebaseSetTimerNextFireTime(timebase CMTimebaseRef, timer corefoundation.CFRunLoopTimerRef, fireTime CMTime, flags uint32) (int32, error) {
	if _cMTimebaseSetTimerNextFireTime == nil {
		return 0, symbolCallError("CMTimebaseSetTimerNextFireTime", "10.8", _cMTimebaseSetTimerNextFireTimeErr)
	}
	return _cMTimebaseSetTimerNextFireTime(timebase, timer, fireTime, flags), nil
}

// CMTimebaseSetTimerNextFireTime sets the time on the timebase’s timeline at which the timer should fire next.
//
// It panics if CMTimebaseSetTimerNextFireTime is unavailable at run time;
// use [TryCMTimebaseSetTimerNextFireTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseSetTimerNextFireTime(_:timer:fireTime:flags:)
func CMTimebaseSetTimerNextFireTime(timebase CMTimebaseRef, timer corefoundation.CFRunLoopTimerRef, fireTime CMTime, flags uint32) int32 {
	result, callErr := TryCMTimebaseSetTimerNextFireTime(timebase, timer, fireTime, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMTimebaseSetTimerToFireImmediately func(timebase CMTimebaseRef, timer corefoundation.CFRunLoopTimerRef) int32
var _cMTimebaseSetTimerToFireImmediatelyErr error

// TryCMTimebaseSetTimerToFireImmediately is like [CMTimebaseSetTimerToFireImmediately] but returns an error
// instead of panicking if CMTimebaseSetTimerToFireImmediately is unavailable at run time.
func TryCMTimebaseSetTimerToFireImmediately(timebase CMTimebaseRef, timer corefoundation.CFRunLoopTimerRef) (int32, error) {
	if _cMTimebaseSetTimerToFireImmediately == nil {
		return 0, symbolCallError("CMTimebaseSetTimerToFireImmediately", "10.8", _cMTimebaseSetTimerToFireImmediatelyErr)
	}
	return _cMTimebaseSetTimerToFireImmediately(timebase, timer), nil
}

// CMTimebaseSetTimerToFireImmediately sets the timer to fire immediately once, overriding any previous timer calls.
//
// It panics if CMTimebaseSetTimerToFireImmediately is unavailable at run time;
// use [TryCMTimebaseSetTimerToFireImmediately] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMTimebaseSetTimerToFireImmediately(_:timer:)
func CMTimebaseSetTimerToFireImmediately(timebase CMTimebaseRef, timer corefoundation.CFRunLoopTimerRef) int32 {
	result, callErr := TryCMTimebaseSetTimerToFireImmediately(timebase, timer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBuffer func(allocator corefoundation.CFAllocatorRef, videoFormatDescription CMVideoFormatDescriptionRef, stringEncoding uint32, flavor CMImageDescriptionFlavor, blockBufferOut *uintptr) int32
var _cMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBufferErr error

// TryCMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBuffer is like [CMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBuffer] but returns an error
// instead of panicking if CMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBuffer is unavailable at run time.
func TryCMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, videoFormatDescription CMVideoFormatDescriptionRef, stringEncoding uint32, flavor CMImageDescriptionFlavor, blockBufferOut *uintptr) (int32, error) {
	if _cMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBuffer == nil {
		return 0, symbolCallError("CMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBuffer", "10.10", _cMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBufferErr)
	}
	return _cMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBuffer(allocator, videoFormatDescription, stringEncoding, flavor, blockBufferOut), nil
}

// CMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBuffer copies the contents of a video format description to a buffer in big-endian byte ordering.
//
// It panics if CMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBuffer is unavailable at run time;
// use [TryCMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBuffer(allocator:videoFormatDescription:stringEncoding:flavor:blockBufferOut:)
func CMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, videoFormatDescription CMVideoFormatDescriptionRef, stringEncoding uint32, flavor CMImageDescriptionFlavor, blockBufferOut *uintptr) int32 {
	result, callErr := TryCMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBuffer(allocator, videoFormatDescription, stringEncoding, flavor, blockBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMVideoFormatDescriptionCopyTagCollectionArray func(formatDescription CMVideoFormatDescriptionRef, tagCollectionsOut *corefoundation.CFArrayRef) int32
var _cMVideoFormatDescriptionCopyTagCollectionArrayErr error

// TryCMVideoFormatDescriptionCopyTagCollectionArray is like [CMVideoFormatDescriptionCopyTagCollectionArray] but returns an error
// instead of panicking if CMVideoFormatDescriptionCopyTagCollectionArray is unavailable at run time.
func TryCMVideoFormatDescriptionCopyTagCollectionArray(formatDescription CMVideoFormatDescriptionRef, tagCollectionsOut *corefoundation.CFArrayRef) (int32, error) {
	if _cMVideoFormatDescriptionCopyTagCollectionArray == nil {
		return 0, symbolCallError("CMVideoFormatDescriptionCopyTagCollectionArray", "14.0", _cMVideoFormatDescriptionCopyTagCollectionArrayErr)
	}
	return _cMVideoFormatDescriptionCopyTagCollectionArray(formatDescription, tagCollectionsOut), nil
}

// CMVideoFormatDescriptionCopyTagCollectionArray copies the multi-image encoding properties as an array of CMTagCollections.
//
// It panics if CMVideoFormatDescriptionCopyTagCollectionArray is unavailable at run time;
// use [TryCMVideoFormatDescriptionCopyTagCollectionArray] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMVideoFormatDescriptionCopyTagCollectionArray
func CMVideoFormatDescriptionCopyTagCollectionArray(formatDescription CMVideoFormatDescriptionRef, tagCollectionsOut *corefoundation.CFArrayRef) int32 {
	result, callErr := TryCMVideoFormatDescriptionCopyTagCollectionArray(formatDescription, tagCollectionsOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMVideoFormatDescriptionCreate func(allocator corefoundation.CFAllocatorRef, codecType CMVideoCodecType, width int32, height int32, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMVideoFormatDescriptionRef) int32
var _cMVideoFormatDescriptionCreateErr error

// TryCMVideoFormatDescriptionCreate is like [CMVideoFormatDescriptionCreate] but returns an error
// instead of panicking if CMVideoFormatDescriptionCreate is unavailable at run time.
func TryCMVideoFormatDescriptionCreate(allocator corefoundation.CFAllocatorRef, codecType CMVideoCodecType, width int32, height int32, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMVideoFormatDescriptionRef) (int32, error) {
	if _cMVideoFormatDescriptionCreate == nil {
		return 0, symbolCallError("CMVideoFormatDescriptionCreate", "10.7", _cMVideoFormatDescriptionCreateErr)
	}
	return _cMVideoFormatDescriptionCreate(allocator, codecType, width, height, extensions, formatDescriptionOut), nil
}

// CMVideoFormatDescriptionCreate creates a format description for a video media stream.
//
// It panics if CMVideoFormatDescriptionCreate is unavailable at run time;
// use [TryCMVideoFormatDescriptionCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMVideoFormatDescriptionCreate(allocator:codecType:width:height:extensions:formatDescriptionOut:)
func CMVideoFormatDescriptionCreate(allocator corefoundation.CFAllocatorRef, codecType CMVideoCodecType, width int32, height int32, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMVideoFormatDescriptionRef) int32 {
	result, callErr := TryCMVideoFormatDescriptionCreate(allocator, codecType, width, height, extensions, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMVideoFormatDescriptionCreateForImageBuffer func(allocator corefoundation.CFAllocatorRef, imageBuffer corevideo.CVImageBufferRef, formatDescriptionOut *CMVideoFormatDescriptionRef) int32
var _cMVideoFormatDescriptionCreateForImageBufferErr error

// TryCMVideoFormatDescriptionCreateForImageBuffer is like [CMVideoFormatDescriptionCreateForImageBuffer] but returns an error
// instead of panicking if CMVideoFormatDescriptionCreateForImageBuffer is unavailable at run time.
func TryCMVideoFormatDescriptionCreateForImageBuffer(allocator corefoundation.CFAllocatorRef, imageBuffer corevideo.CVImageBufferRef, formatDescriptionOut *CMVideoFormatDescriptionRef) (int32, error) {
	if _cMVideoFormatDescriptionCreateForImageBuffer == nil {
		return 0, symbolCallError("CMVideoFormatDescriptionCreateForImageBuffer", "10.7", _cMVideoFormatDescriptionCreateForImageBufferErr)
	}
	return _cMVideoFormatDescriptionCreateForImageBuffer(allocator, imageBuffer, formatDescriptionOut), nil
}

// CMVideoFormatDescriptionCreateForImageBuffer creates a format description for a video media stream by using an image buffer.
//
// It panics if CMVideoFormatDescriptionCreateForImageBuffer is unavailable at run time;
// use [TryCMVideoFormatDescriptionCreateForImageBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMVideoFormatDescriptionCreateForImageBuffer(allocator:imageBuffer:formatDescriptionOut:)
func CMVideoFormatDescriptionCreateForImageBuffer(allocator corefoundation.CFAllocatorRef, imageBuffer corevideo.CVImageBufferRef, formatDescriptionOut *CMVideoFormatDescriptionRef) int32 {
	result, callErr := TryCMVideoFormatDescriptionCreateForImageBuffer(allocator, imageBuffer, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBuffer func(allocator corefoundation.CFAllocatorRef, imageDescriptionBlockBuffer CMBlockBufferRef, stringEncoding uint32, flavor CMImageDescriptionFlavor, formatDescriptionOut *CMVideoFormatDescriptionRef) int32
var _cMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBufferErr error

// TryCMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBuffer is like [CMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBuffer] but returns an error
// instead of panicking if CMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBuffer is unavailable at run time.
func TryCMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, imageDescriptionBlockBuffer CMBlockBufferRef, stringEncoding uint32, flavor CMImageDescriptionFlavor, formatDescriptionOut *CMVideoFormatDescriptionRef) (int32, error) {
	if _cMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBuffer == nil {
		return 0, symbolCallError("CMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBuffer", "10.10", _cMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBufferErr)
	}
	return _cMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBuffer(allocator, imageDescriptionBlockBuffer, stringEncoding, flavor, formatDescriptionOut), nil
}

// CMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBuffer creates a video format description from a big-endian image description inside a buffer.
//
// It panics if CMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBuffer is unavailable at run time;
// use [TryCMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBuffer(allocator:bigEndianImageDescriptionBlockBuffer:stringEncoding:flavor:formatDescriptionOut:)
func CMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBuffer(allocator corefoundation.CFAllocatorRef, imageDescriptionBlockBuffer CMBlockBufferRef, stringEncoding uint32, flavor CMImageDescriptionFlavor, formatDescriptionOut *CMVideoFormatDescriptionRef) int32 {
	result, callErr := TryCMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBuffer(allocator, imageDescriptionBlockBuffer, stringEncoding, flavor, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMVideoFormatDescriptionCreateFromBigEndianImageDescriptionData func(allocator corefoundation.CFAllocatorRef, imageDescriptionData *byte, size uintptr, stringEncoding uint32, flavor CMImageDescriptionFlavor, formatDescriptionOut *CMVideoFormatDescriptionRef) int32
var _cMVideoFormatDescriptionCreateFromBigEndianImageDescriptionDataErr error

// TryCMVideoFormatDescriptionCreateFromBigEndianImageDescriptionData is like [CMVideoFormatDescriptionCreateFromBigEndianImageDescriptionData] but returns an error
// instead of panicking if CMVideoFormatDescriptionCreateFromBigEndianImageDescriptionData is unavailable at run time.
func TryCMVideoFormatDescriptionCreateFromBigEndianImageDescriptionData(allocator corefoundation.CFAllocatorRef, imageDescriptionData []byte, size uintptr, stringEncoding uint32, flavor CMImageDescriptionFlavor, formatDescriptionOut *CMVideoFormatDescriptionRef) (int32, error) {
	if _cMVideoFormatDescriptionCreateFromBigEndianImageDescriptionData == nil {
		return 0, symbolCallError("CMVideoFormatDescriptionCreateFromBigEndianImageDescriptionData", "10.10", _cMVideoFormatDescriptionCreateFromBigEndianImageDescriptionDataErr)
	}
	return _cMVideoFormatDescriptionCreateFromBigEndianImageDescriptionData(allocator, unsafe.SliceData(imageDescriptionData), size, stringEncoding, flavor, formatDescriptionOut), nil
}

// CMVideoFormatDescriptionCreateFromBigEndianImageDescriptionData creates a video format description from a big-endian image description structure.
//
// It panics if CMVideoFormatDescriptionCreateFromBigEndianImageDescriptionData is unavailable at run time;
// use [TryCMVideoFormatDescriptionCreateFromBigEndianImageDescriptionData] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMVideoFormatDescriptionCreateFromBigEndianImageDescriptionData(allocator:bigEndianImageDescriptionData:size:stringEncoding:flavor:formatDescriptionOut:)
func CMVideoFormatDescriptionCreateFromBigEndianImageDescriptionData(allocator corefoundation.CFAllocatorRef, imageDescriptionData []byte, size uintptr, stringEncoding uint32, flavor CMImageDescriptionFlavor, formatDescriptionOut *CMVideoFormatDescriptionRef) int32 {
	result, callErr := TryCMVideoFormatDescriptionCreateFromBigEndianImageDescriptionData(allocator, imageDescriptionData, size, stringEncoding, flavor, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMVideoFormatDescriptionCreateFromH264ParameterSets func(allocator corefoundation.CFAllocatorRef, parameterSetCount uintptr, parameterSetPointers *byte, parameterSetSizes *uintptr, NALUnitHeaderLength int32, formatDescriptionOut *CMFormatDescriptionRef) int32
var _cMVideoFormatDescriptionCreateFromH264ParameterSetsErr error

// TryCMVideoFormatDescriptionCreateFromH264ParameterSets is like [CMVideoFormatDescriptionCreateFromH264ParameterSets] but returns an error
// instead of panicking if CMVideoFormatDescriptionCreateFromH264ParameterSets is unavailable at run time.
func TryCMVideoFormatDescriptionCreateFromH264ParameterSets(allocator corefoundation.CFAllocatorRef, parameterSetCount uintptr, parameterSetPointers []byte, parameterSetSizes *uintptr, NALUnitHeaderLength int32, formatDescriptionOut *CMFormatDescriptionRef) (int32, error) {
	if _cMVideoFormatDescriptionCreateFromH264ParameterSets == nil {
		return 0, symbolCallError("CMVideoFormatDescriptionCreateFromH264ParameterSets", "10.9", _cMVideoFormatDescriptionCreateFromH264ParameterSetsErr)
	}
	return _cMVideoFormatDescriptionCreateFromH264ParameterSets(allocator, parameterSetCount, unsafe.SliceData(parameterSetPointers), parameterSetSizes, NALUnitHeaderLength, formatDescriptionOut), nil
}

// CMVideoFormatDescriptionCreateFromH264ParameterSets creates a format description for a video media stream that the parameter set describes.
//
// It panics if CMVideoFormatDescriptionCreateFromH264ParameterSets is unavailable at run time;
// use [TryCMVideoFormatDescriptionCreateFromH264ParameterSets] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMVideoFormatDescriptionCreateFromH264ParameterSets(allocator:parameterSetCount:parameterSetPointers:parameterSetSizes:nalUnitHeaderLength:formatDescriptionOut:)
func CMVideoFormatDescriptionCreateFromH264ParameterSets(allocator corefoundation.CFAllocatorRef, parameterSetCount uintptr, parameterSetPointers []byte, parameterSetSizes *uintptr, NALUnitHeaderLength int32, formatDescriptionOut *CMFormatDescriptionRef) int32 {
	result, callErr := TryCMVideoFormatDescriptionCreateFromH264ParameterSets(allocator, parameterSetCount, parameterSetPointers, parameterSetSizes, NALUnitHeaderLength, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMVideoFormatDescriptionCreateFromHEVCParameterSets func(allocator corefoundation.CFAllocatorRef, parameterSetCount uintptr, parameterSetPointers *byte, parameterSetSizes *uintptr, NALUnitHeaderLength int32, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMFormatDescriptionRef) int32
var _cMVideoFormatDescriptionCreateFromHEVCParameterSetsErr error

// TryCMVideoFormatDescriptionCreateFromHEVCParameterSets is like [CMVideoFormatDescriptionCreateFromHEVCParameterSets] but returns an error
// instead of panicking if CMVideoFormatDescriptionCreateFromHEVCParameterSets is unavailable at run time.
func TryCMVideoFormatDescriptionCreateFromHEVCParameterSets(allocator corefoundation.CFAllocatorRef, parameterSetCount uintptr, parameterSetPointers []byte, parameterSetSizes *uintptr, NALUnitHeaderLength int32, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMFormatDescriptionRef) (int32, error) {
	if _cMVideoFormatDescriptionCreateFromHEVCParameterSets == nil {
		return 0, symbolCallError("CMVideoFormatDescriptionCreateFromHEVCParameterSets", "10.13", _cMVideoFormatDescriptionCreateFromHEVCParameterSetsErr)
	}
	return _cMVideoFormatDescriptionCreateFromHEVCParameterSets(allocator, parameterSetCount, unsafe.SliceData(parameterSetPointers), parameterSetSizes, NALUnitHeaderLength, extensions, formatDescriptionOut), nil
}

// CMVideoFormatDescriptionCreateFromHEVCParameterSets creates a format description for a video media stream using HEVC (H.265) parameter set NAL units.
//
// It panics if CMVideoFormatDescriptionCreateFromHEVCParameterSets is unavailable at run time;
// use [TryCMVideoFormatDescriptionCreateFromHEVCParameterSets] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMVideoFormatDescriptionCreateFromHEVCParameterSets(allocator:parameterSetCount:parameterSetPointers:parameterSetSizes:nalUnitHeaderLength:extensions:formatDescriptionOut:)
func CMVideoFormatDescriptionCreateFromHEVCParameterSets(allocator corefoundation.CFAllocatorRef, parameterSetCount uintptr, parameterSetPointers []byte, parameterSetSizes *uintptr, NALUnitHeaderLength int32, extensions corefoundation.CFDictionaryRef, formatDescriptionOut *CMFormatDescriptionRef) int32 {
	result, callErr := TryCMVideoFormatDescriptionCreateFromHEVCParameterSets(allocator, parameterSetCount, parameterSetPointers, parameterSetSizes, NALUnitHeaderLength, extensions, formatDescriptionOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMVideoFormatDescriptionGetCleanAperture func(videoDesc CMVideoFormatDescriptionRef, originIsAtTopLeft bool) corefoundation.CGRect
var _cMVideoFormatDescriptionGetCleanApertureErr error

// TryCMVideoFormatDescriptionGetCleanAperture is like [CMVideoFormatDescriptionGetCleanAperture] but returns an error
// instead of panicking if CMVideoFormatDescriptionGetCleanAperture is unavailable at run time.
func TryCMVideoFormatDescriptionGetCleanAperture(videoDesc CMVideoFormatDescriptionRef, originIsAtTopLeft bool) (corefoundation.CGRect, error) {
	if _cMVideoFormatDescriptionGetCleanAperture == nil {
		return corefoundation.CGRect{}, symbolCallError("CMVideoFormatDescriptionGetCleanAperture", "10.7", _cMVideoFormatDescriptionGetCleanApertureErr)
	}
	return _cMVideoFormatDescriptionGetCleanAperture(videoDesc, originIsAtTopLeft), nil
}

// CMVideoFormatDescriptionGetCleanAperture returns a rectangle that defines the portion of the encoded pixel dimensions that represent the image data that’s valid for displaying.
//
// It panics if CMVideoFormatDescriptionGetCleanAperture is unavailable at run time;
// use [TryCMVideoFormatDescriptionGetCleanAperture] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMVideoFormatDescriptionGetCleanAperture(_:originIsAtTopLeft:)
func CMVideoFormatDescriptionGetCleanAperture(videoDesc CMVideoFormatDescriptionRef, originIsAtTopLeft bool) corefoundation.CGRect {
	result, callErr := TryCMVideoFormatDescriptionGetCleanAperture(videoDesc, originIsAtTopLeft)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMVideoFormatDescriptionGetDimensions func(videoDesc CMVideoFormatDescriptionRef) CMVideoDimensions
var _cMVideoFormatDescriptionGetDimensionsErr error

// TryCMVideoFormatDescriptionGetDimensions is like [CMVideoFormatDescriptionGetDimensions] but returns an error
// instead of panicking if CMVideoFormatDescriptionGetDimensions is unavailable at run time.
func TryCMVideoFormatDescriptionGetDimensions(videoDesc CMVideoFormatDescriptionRef) (CMVideoDimensions, error) {
	if _cMVideoFormatDescriptionGetDimensions == nil {
		return CMVideoDimensions{}, symbolCallError("CMVideoFormatDescriptionGetDimensions", "10.7", _cMVideoFormatDescriptionGetDimensionsErr)
	}
	return _cMVideoFormatDescriptionGetDimensions(videoDesc), nil
}

// CMVideoFormatDescriptionGetDimensions returns the video dimensions, in encoded pixels.
//
// It panics if CMVideoFormatDescriptionGetDimensions is unavailable at run time;
// use [TryCMVideoFormatDescriptionGetDimensions] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMVideoFormatDescriptionGetDimensions(_:)
func CMVideoFormatDescriptionGetDimensions(videoDesc CMVideoFormatDescriptionRef) CMVideoDimensions {
	result, callErr := TryCMVideoFormatDescriptionGetDimensions(videoDesc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffers func() corefoundation.CFArrayRef
var _cMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffersErr error

// TryCMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffers is like [CMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffers] but returns an error
// instead of panicking if CMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffers is unavailable at run time.
func TryCMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffers() (corefoundation.CFArrayRef, error) {
	if _cMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffers == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffers", "10.7", _cMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffersErr)
	}
	return _cMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffers(), nil
}

// CMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffers returns an array of keys that you use for video format description extensions, image buffer attachments, and attributes.
//
// It panics if CMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffers is unavailable at run time;
// use [TryCMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffers] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffers()
func CMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffers() corefoundation.CFArrayRef {
	result, callErr := TryCMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffers()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMVideoFormatDescriptionGetH264ParameterSetAtIndex func(videoDesc CMFormatDescriptionRef, parameterSetIndex uintptr, parameterSetPointerOut **uint8, parameterSetSizeOut *uintptr, parameterSetCountOut *uintptr, NALUnitHeaderLengthOut *int32) int32
var _cMVideoFormatDescriptionGetH264ParameterSetAtIndexErr error

// TryCMVideoFormatDescriptionGetH264ParameterSetAtIndex is like [CMVideoFormatDescriptionGetH264ParameterSetAtIndex] but returns an error
// instead of panicking if CMVideoFormatDescriptionGetH264ParameterSetAtIndex is unavailable at run time.
func TryCMVideoFormatDescriptionGetH264ParameterSetAtIndex(videoDesc CMFormatDescriptionRef, parameterSetIndex uintptr, parameterSetPointerOut **uint8, parameterSetSizeOut *uintptr, parameterSetCountOut *uintptr, NALUnitHeaderLengthOut *int32) (int32, error) {
	if _cMVideoFormatDescriptionGetH264ParameterSetAtIndex == nil {
		return 0, symbolCallError("CMVideoFormatDescriptionGetH264ParameterSetAtIndex", "10.9", _cMVideoFormatDescriptionGetH264ParameterSetAtIndexErr)
	}
	return _cMVideoFormatDescriptionGetH264ParameterSetAtIndex(videoDesc, parameterSetIndex, parameterSetPointerOut, parameterSetSizeOut, parameterSetCountOut, NALUnitHeaderLengthOut), nil
}

// CMVideoFormatDescriptionGetH264ParameterSetAtIndex returns a parameter set that an H.264 format description contains.
//
// It panics if CMVideoFormatDescriptionGetH264ParameterSetAtIndex is unavailable at run time;
// use [TryCMVideoFormatDescriptionGetH264ParameterSetAtIndex] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMVideoFormatDescriptionGetH264ParameterSetAtIndex(_:parameterSetIndex:parameterSetPointerOut:parameterSetSizeOut:parameterSetCountOut:nalUnitHeaderLengthOut:)
func CMVideoFormatDescriptionGetH264ParameterSetAtIndex(videoDesc CMFormatDescriptionRef, parameterSetIndex uintptr, parameterSetPointerOut **uint8, parameterSetSizeOut *uintptr, parameterSetCountOut *uintptr, NALUnitHeaderLengthOut *int32) int32 {
	result, callErr := TryCMVideoFormatDescriptionGetH264ParameterSetAtIndex(videoDesc, parameterSetIndex, parameterSetPointerOut, parameterSetSizeOut, parameterSetCountOut, NALUnitHeaderLengthOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMVideoFormatDescriptionGetHEVCParameterSetAtIndex func(videoDesc CMFormatDescriptionRef, parameterSetIndex uintptr, parameterSetPointerOut **uint8, parameterSetSizeOut *uintptr, parameterSetCountOut *uintptr, NALUnitHeaderLengthOut *int32) int32
var _cMVideoFormatDescriptionGetHEVCParameterSetAtIndexErr error

// TryCMVideoFormatDescriptionGetHEVCParameterSetAtIndex is like [CMVideoFormatDescriptionGetHEVCParameterSetAtIndex] but returns an error
// instead of panicking if CMVideoFormatDescriptionGetHEVCParameterSetAtIndex is unavailable at run time.
func TryCMVideoFormatDescriptionGetHEVCParameterSetAtIndex(videoDesc CMFormatDescriptionRef, parameterSetIndex uintptr, parameterSetPointerOut **uint8, parameterSetSizeOut *uintptr, parameterSetCountOut *uintptr, NALUnitHeaderLengthOut *int32) (int32, error) {
	if _cMVideoFormatDescriptionGetHEVCParameterSetAtIndex == nil {
		return 0, symbolCallError("CMVideoFormatDescriptionGetHEVCParameterSetAtIndex", "10.13", _cMVideoFormatDescriptionGetHEVCParameterSetAtIndexErr)
	}
	return _cMVideoFormatDescriptionGetHEVCParameterSetAtIndex(videoDesc, parameterSetIndex, parameterSetPointerOut, parameterSetSizeOut, parameterSetCountOut, NALUnitHeaderLengthOut), nil
}

// CMVideoFormatDescriptionGetHEVCParameterSetAtIndex returns a parameter set contained in an HEVC (H.265) format description.
//
// It panics if CMVideoFormatDescriptionGetHEVCParameterSetAtIndex is unavailable at run time;
// use [TryCMVideoFormatDescriptionGetHEVCParameterSetAtIndex] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMVideoFormatDescriptionGetHEVCParameterSetAtIndex(_:parameterSetIndex:parameterSetPointerOut:parameterSetSizeOut:parameterSetCountOut:nalUnitHeaderLengthOut:)
func CMVideoFormatDescriptionGetHEVCParameterSetAtIndex(videoDesc CMFormatDescriptionRef, parameterSetIndex uintptr, parameterSetPointerOut **uint8, parameterSetSizeOut *uintptr, parameterSetCountOut *uintptr, NALUnitHeaderLengthOut *int32) int32 {
	result, callErr := TryCMVideoFormatDescriptionGetHEVCParameterSetAtIndex(videoDesc, parameterSetIndex, parameterSetPointerOut, parameterSetSizeOut, parameterSetCountOut, NALUnitHeaderLengthOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMVideoFormatDescriptionGetPresentationDimensions func(videoDesc CMVideoFormatDescriptionRef, usePixelAspectRatio bool, useCleanAperture bool) corefoundation.CGSize
var _cMVideoFormatDescriptionGetPresentationDimensionsErr error

// TryCMVideoFormatDescriptionGetPresentationDimensions is like [CMVideoFormatDescriptionGetPresentationDimensions] but returns an error
// instead of panicking if CMVideoFormatDescriptionGetPresentationDimensions is unavailable at run time.
func TryCMVideoFormatDescriptionGetPresentationDimensions(videoDesc CMVideoFormatDescriptionRef, usePixelAspectRatio bool, useCleanAperture bool) (corefoundation.CGSize, error) {
	if _cMVideoFormatDescriptionGetPresentationDimensions == nil {
		return corefoundation.CGSize{}, symbolCallError("CMVideoFormatDescriptionGetPresentationDimensions", "10.7", _cMVideoFormatDescriptionGetPresentationDimensionsErr)
	}
	return _cMVideoFormatDescriptionGetPresentationDimensions(videoDesc, usePixelAspectRatio, useCleanAperture), nil
}

// CMVideoFormatDescriptionGetPresentationDimensions returns the dimensions after taking the pixel aspect ratio and clean aperture into account.
//
// It panics if CMVideoFormatDescriptionGetPresentationDimensions is unavailable at run time;
// use [TryCMVideoFormatDescriptionGetPresentationDimensions] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMVideoFormatDescriptionGetPresentationDimensions(_:usePixelAspectRatio:useCleanAperture:)
func CMVideoFormatDescriptionGetPresentationDimensions(videoDesc CMVideoFormatDescriptionRef, usePixelAspectRatio bool, useCleanAperture bool) corefoundation.CGSize {
	result, callErr := TryCMVideoFormatDescriptionGetPresentationDimensions(videoDesc, usePixelAspectRatio, useCleanAperture)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMVideoFormatDescriptionMatchesImageBuffer func(desc CMVideoFormatDescriptionRef, imageBuffer corevideo.CVImageBufferRef) bool
var _cMVideoFormatDescriptionMatchesImageBufferErr error

// TryCMVideoFormatDescriptionMatchesImageBuffer is like [CMVideoFormatDescriptionMatchesImageBuffer] but returns an error
// instead of panicking if CMVideoFormatDescriptionMatchesImageBuffer is unavailable at run time.
func TryCMVideoFormatDescriptionMatchesImageBuffer(desc CMVideoFormatDescriptionRef, imageBuffer corevideo.CVImageBufferRef) (bool, error) {
	if _cMVideoFormatDescriptionMatchesImageBuffer == nil {
		return false, symbolCallError("CMVideoFormatDescriptionMatchesImageBuffer", "10.7", _cMVideoFormatDescriptionMatchesImageBufferErr)
	}
	return _cMVideoFormatDescriptionMatchesImageBuffer(desc, imageBuffer), nil
}

// CMVideoFormatDescriptionMatchesImageBuffer returns a Boolean value that indicates whether a format description matches an image buffer.
//
// It panics if CMVideoFormatDescriptionMatchesImageBuffer is unavailable at run time;
// use [TryCMVideoFormatDescriptionMatchesImageBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMVideoFormatDescriptionMatchesImageBuffer(_:imageBuffer:)
func CMVideoFormatDescriptionMatchesImageBuffer(desc CMVideoFormatDescriptionRef, imageBuffer corevideo.CVImageBufferRef) bool {
	result, callErr := TryCMVideoFormatDescriptionMatchesImageBuffer(desc, imageBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_cMAudioDeviceClockCreate, &_cMAudioDeviceClockCreateErr, frameworkHandle, "CMAudioDeviceClockCreate", "10.8")
	registerFunc(&_cMAudioDeviceClockCreateFromAudioDeviceID, &_cMAudioDeviceClockCreateFromAudioDeviceIDErr, frameworkHandle, "CMAudioDeviceClockCreateFromAudioDeviceID", "10.8")
	registerFunc(&_cMAudioDeviceClockGetAudioDevice, &_cMAudioDeviceClockGetAudioDeviceErr, frameworkHandle, "CMAudioDeviceClockGetAudioDevice", "10.8")
	registerFunc(&_cMAudioDeviceClockSetAudioDeviceID, &_cMAudioDeviceClockSetAudioDeviceIDErr, frameworkHandle, "CMAudioDeviceClockSetAudioDeviceID", "10.8")
	registerFunc(&_cMAudioDeviceClockSetAudioDeviceUID, &_cMAudioDeviceClockSetAudioDeviceUIDErr, frameworkHandle, "CMAudioDeviceClockSetAudioDeviceUID", "10.8")
	registerFunc(&_cMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBuffer, &_cMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBufferErr, frameworkHandle, "CMAudioFormatDescriptionCopyAsBigEndianSoundDescriptionBlockBuffer", "10.10")
	registerFunc(&_cMAudioFormatDescriptionCreate, &_cMAudioFormatDescriptionCreateErr, frameworkHandle, "CMAudioFormatDescriptionCreate", "10.7")
	registerFunc(&_cMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBuffer, &_cMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBufferErr, frameworkHandle, "CMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionBlockBuffer", "10.10")
	registerFunc(&_cMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionData, &_cMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionDataErr, frameworkHandle, "CMAudioFormatDescriptionCreateFromBigEndianSoundDescriptionData", "10.10")
	registerFunc(&_cMAudioFormatDescriptionCreateSummary, &_cMAudioFormatDescriptionCreateSummaryErr, frameworkHandle, "CMAudioFormatDescriptionCreateSummary", "10.7")
	registerFunc(&_cMAudioFormatDescriptionEqual, &_cMAudioFormatDescriptionEqualErr, frameworkHandle, "CMAudioFormatDescriptionEqual", "10.7")
	registerFunc(&_cMAudioFormatDescriptionGetChannelLayout, &_cMAudioFormatDescriptionGetChannelLayoutErr, frameworkHandle, "CMAudioFormatDescriptionGetChannelLayout", "10.7")
	registerFunc(&_cMAudioFormatDescriptionGetFormatList, &_cMAudioFormatDescriptionGetFormatListErr, frameworkHandle, "CMAudioFormatDescriptionGetFormatList", "10.7")
	registerFunc(&_cMAudioFormatDescriptionGetMagicCookie, &_cMAudioFormatDescriptionGetMagicCookieErr, frameworkHandle, "CMAudioFormatDescriptionGetMagicCookie", "10.7")
	registerFunc(&_cMAudioFormatDescriptionGetMostCompatibleFormat, &_cMAudioFormatDescriptionGetMostCompatibleFormatErr, frameworkHandle, "CMAudioFormatDescriptionGetMostCompatibleFormat", "10.7")
	registerFunc(&_cMAudioFormatDescriptionGetRichestDecodableFormat, &_cMAudioFormatDescriptionGetRichestDecodableFormatErr, frameworkHandle, "CMAudioFormatDescriptionGetRichestDecodableFormat", "10.7")
	registerFunc(&_cMAudioFormatDescriptionGetStreamBasicDescription, &_cMAudioFormatDescriptionGetStreamBasicDescriptionErr, frameworkHandle, "CMAudioFormatDescriptionGetStreamBasicDescription", "10.7")
	registerFunc(&_cMAudioSampleBufferCreateReadyWithPacketDescriptions, &_cMAudioSampleBufferCreateReadyWithPacketDescriptionsErr, frameworkHandle, "CMAudioSampleBufferCreateReadyWithPacketDescriptions", "10.10")
	registerFunc(&_cMAudioSampleBufferCreateWithPacketDescriptions, &_cMAudioSampleBufferCreateWithPacketDescriptionsErr, frameworkHandle, "CMAudioSampleBufferCreateWithPacketDescriptions", "10.7")
	registerFunc(&_cMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandler, &_cMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandlerErr, frameworkHandle, "CMAudioSampleBufferCreateWithPacketDescriptionsAndMakeDataReadyHandler", "10.14.4")
	registerFunc(&_cMBlockBufferAccessDataBytes, &_cMBlockBufferAccessDataBytesErr, frameworkHandle, "CMBlockBufferAccessDataBytes", "10.7")
	registerFunc(&_cMBlockBufferAppendBufferReference, &_cMBlockBufferAppendBufferReferenceErr, frameworkHandle, "CMBlockBufferAppendBufferReference", "10.7")
	registerFunc(&_cMBlockBufferAppendMemoryBlock, &_cMBlockBufferAppendMemoryBlockErr, frameworkHandle, "CMBlockBufferAppendMemoryBlock", "10.7")
	registerFunc(&_cMBlockBufferAssureBlockMemory, &_cMBlockBufferAssureBlockMemoryErr, frameworkHandle, "CMBlockBufferAssureBlockMemory", "10.7")
	registerFunc(&_cMBlockBufferCopyDataBytes, &_cMBlockBufferCopyDataBytesErr, frameworkHandle, "CMBlockBufferCopyDataBytes", "10.7")
	registerFunc(&_cMBlockBufferCreateContiguous, &_cMBlockBufferCreateContiguousErr, frameworkHandle, "CMBlockBufferCreateContiguous", "10.7")
	registerFunc(&_cMBlockBufferCreateEmpty, &_cMBlockBufferCreateEmptyErr, frameworkHandle, "CMBlockBufferCreateEmpty", "10.7")
	registerFunc(&_cMBlockBufferCreateWithBufferReference, &_cMBlockBufferCreateWithBufferReferenceErr, frameworkHandle, "CMBlockBufferCreateWithBufferReference", "10.7")
	registerFunc(&_cMBlockBufferCreateWithMemoryBlock, &_cMBlockBufferCreateWithMemoryBlockErr, frameworkHandle, "CMBlockBufferCreateWithMemoryBlock", "10.7")
	registerFunc(&_cMBlockBufferFillDataBytes, &_cMBlockBufferFillDataBytesErr, frameworkHandle, "CMBlockBufferFillDataBytes", "10.7")
	registerFunc(&_cMBlockBufferGetDataLength, &_cMBlockBufferGetDataLengthErr, frameworkHandle, "CMBlockBufferGetDataLength", "10.7")
	registerFunc(&_cMBlockBufferGetDataPointer, &_cMBlockBufferGetDataPointerErr, frameworkHandle, "CMBlockBufferGetDataPointer", "10.7")
	registerFunc(&_cMBlockBufferGetTypeID, &_cMBlockBufferGetTypeIDErr, frameworkHandle, "CMBlockBufferGetTypeID", "10.7")
	registerFunc(&_cMBlockBufferIsEmpty, &_cMBlockBufferIsEmptyErr, frameworkHandle, "CMBlockBufferIsEmpty", "10.7")
	registerFunc(&_cMBlockBufferIsRangeContiguous, &_cMBlockBufferIsRangeContiguousErr, frameworkHandle, "CMBlockBufferIsRangeContiguous", "10.7")
	registerFunc(&_cMBlockBufferReplaceDataBytes, &_cMBlockBufferReplaceDataBytesErr, frameworkHandle, "CMBlockBufferReplaceDataBytes", "10.7")
	registerFunc(&_cMBufferQueueCallForEachBuffer, &_cMBufferQueueCallForEachBufferErr, frameworkHandle, "CMBufferQueueCallForEachBuffer", "10.7")
	registerFunc(&_cMBufferQueueContainsEndOfData, &_cMBufferQueueContainsEndOfDataErr, frameworkHandle, "CMBufferQueueContainsEndOfData", "10.7")
	registerFunc(&_cMBufferQueueCopyHead, &_cMBufferQueueCopyHeadErr, frameworkHandle, "CMBufferQueueCopyHead", "14.0")
	registerFunc(&_cMBufferQueueCreate, &_cMBufferQueueCreateErr, frameworkHandle, "CMBufferQueueCreate", "10.7")
	registerFunc(&_cMBufferQueueCreateWithHandlers, &_cMBufferQueueCreateWithHandlersErr, frameworkHandle, "CMBufferQueueCreateWithHandlers", "10.14.4")
	registerFunc(&_cMBufferQueueDequeueAndRetain, &_cMBufferQueueDequeueAndRetainErr, frameworkHandle, "CMBufferQueueDequeueAndRetain", "10.7")
	registerFunc(&_cMBufferQueueDequeueIfDataReadyAndRetain, &_cMBufferQueueDequeueIfDataReadyAndRetainErr, frameworkHandle, "CMBufferQueueDequeueIfDataReadyAndRetain", "10.7")
	registerFunc(&_cMBufferQueueEnqueue, &_cMBufferQueueEnqueueErr, frameworkHandle, "CMBufferQueueEnqueue", "10.7")
	registerFunc(&_cMBufferQueueGetBufferCount, &_cMBufferQueueGetBufferCountErr, frameworkHandle, "CMBufferQueueGetBufferCount", "10.7")
	registerFunc(&_cMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTS, &_cMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTSErr, frameworkHandle, "CMBufferQueueGetCallbacksForSampleBuffersSortedByOutputPTS", "10.7")
	registerFunc(&_cMBufferQueueGetCallbacksForUnsortedSampleBuffers, &_cMBufferQueueGetCallbacksForUnsortedSampleBuffersErr, frameworkHandle, "CMBufferQueueGetCallbacksForUnsortedSampleBuffers", "10.7")
	registerFunc(&_cMBufferQueueGetDuration, &_cMBufferQueueGetDurationErr, frameworkHandle, "CMBufferQueueGetDuration", "10.7")
	registerFunc(&_cMBufferQueueGetEndPresentationTimeStamp, &_cMBufferQueueGetEndPresentationTimeStampErr, frameworkHandle, "CMBufferQueueGetEndPresentationTimeStamp", "10.7")
	registerFunc(&_cMBufferQueueGetFirstDecodeTimeStamp, &_cMBufferQueueGetFirstDecodeTimeStampErr, frameworkHandle, "CMBufferQueueGetFirstDecodeTimeStamp", "10.7")
	registerFunc(&_cMBufferQueueGetFirstPresentationTimeStamp, &_cMBufferQueueGetFirstPresentationTimeStampErr, frameworkHandle, "CMBufferQueueGetFirstPresentationTimeStamp", "10.7")
	registerFunc(&_cMBufferQueueGetHead, &_cMBufferQueueGetHeadErr, frameworkHandle, "CMBufferQueueGetHead", "10.7")
	registerFunc(&_cMBufferQueueGetMaxPresentationTimeStamp, &_cMBufferQueueGetMaxPresentationTimeStampErr, frameworkHandle, "CMBufferQueueGetMaxPresentationTimeStamp", "10.7")
	registerFunc(&_cMBufferQueueGetMinDecodeTimeStamp, &_cMBufferQueueGetMinDecodeTimeStampErr, frameworkHandle, "CMBufferQueueGetMinDecodeTimeStamp", "10.7")
	registerFunc(&_cMBufferQueueGetMinPresentationTimeStamp, &_cMBufferQueueGetMinPresentationTimeStampErr, frameworkHandle, "CMBufferQueueGetMinPresentationTimeStamp", "10.7")
	registerFunc(&_cMBufferQueueGetTotalSize, &_cMBufferQueueGetTotalSizeErr, frameworkHandle, "CMBufferQueueGetTotalSize", "10.10")
	registerFunc(&_cMBufferQueueGetTypeID, &_cMBufferQueueGetTypeIDErr, frameworkHandle, "CMBufferQueueGetTypeID", "10.7")
	registerFunc(&_cMBufferQueueInstallTrigger, &_cMBufferQueueInstallTriggerErr, frameworkHandle, "CMBufferQueueInstallTrigger", "10.7")
	registerFunc(&_cMBufferQueueInstallTriggerHandler, &_cMBufferQueueInstallTriggerHandlerErr, frameworkHandle, "CMBufferQueueInstallTriggerHandler", "10.14.4")
	registerFunc(&_cMBufferQueueInstallTriggerHandlerWithIntegerThreshold, &_cMBufferQueueInstallTriggerHandlerWithIntegerThresholdErr, frameworkHandle, "CMBufferQueueInstallTriggerHandlerWithIntegerThreshold", "10.14.4")
	registerFunc(&_cMBufferQueueInstallTriggerWithIntegerThreshold, &_cMBufferQueueInstallTriggerWithIntegerThresholdErr, frameworkHandle, "CMBufferQueueInstallTriggerWithIntegerThreshold", "10.7")
	registerFunc(&_cMBufferQueueIsAtEndOfData, &_cMBufferQueueIsAtEndOfDataErr, frameworkHandle, "CMBufferQueueIsAtEndOfData", "10.7")
	registerFunc(&_cMBufferQueueIsEmpty, &_cMBufferQueueIsEmptyErr, frameworkHandle, "CMBufferQueueIsEmpty", "10.7")
	registerFunc(&_cMBufferQueueMarkEndOfData, &_cMBufferQueueMarkEndOfDataErr, frameworkHandle, "CMBufferQueueMarkEndOfData", "10.7")
	registerFunc(&_cMBufferQueueRemoveTrigger, &_cMBufferQueueRemoveTriggerErr, frameworkHandle, "CMBufferQueueRemoveTrigger", "10.7")
	registerFunc(&_cMBufferQueueReset, &_cMBufferQueueResetErr, frameworkHandle, "CMBufferQueueReset", "10.7")
	registerFunc(&_cMBufferQueueResetWithCallback, &_cMBufferQueueResetWithCallbackErr, frameworkHandle, "CMBufferQueueResetWithCallback", "10.7")
	registerFunc(&_cMBufferQueueSetValidationCallback, &_cMBufferQueueSetValidationCallbackErr, frameworkHandle, "CMBufferQueueSetValidationCallback", "10.7")
	registerFunc(&_cMBufferQueueSetValidationHandler, &_cMBufferQueueSetValidationHandlerErr, frameworkHandle, "CMBufferQueueSetValidationHandler", "10.14.4")
	registerFunc(&_cMBufferQueueTestTrigger, &_cMBufferQueueTestTriggerErr, frameworkHandle, "CMBufferQueueTestTrigger", "10.7")
	registerFunc(&_cMClockConvertHostTimeToSystemUnits, &_cMClockConvertHostTimeToSystemUnitsErr, frameworkHandle, "CMClockConvertHostTimeToSystemUnits", "10.8")
	registerFunc(&_cMClockGetAnchorTime, &_cMClockGetAnchorTimeErr, frameworkHandle, "CMClockGetAnchorTime", "10.8")
	registerFunc(&_cMClockGetHostTimeClock, &_cMClockGetHostTimeClockErr, frameworkHandle, "CMClockGetHostTimeClock", "10.8")
	registerFunc(&_cMClockGetTime, &_cMClockGetTimeErr, frameworkHandle, "CMClockGetTime", "10.8")
	registerFunc(&_cMClockGetTypeID, &_cMClockGetTypeIDErr, frameworkHandle, "CMClockGetTypeID", "10.8")
	registerFunc(&_cMClockInvalidate, &_cMClockInvalidateErr, frameworkHandle, "CMClockInvalidate", "10.8")
	registerFunc(&_cMClockMakeHostTimeFromSystemUnits, &_cMClockMakeHostTimeFromSystemUnitsErr, frameworkHandle, "CMClockMakeHostTimeFromSystemUnits", "10.8")
	registerFunc(&_cMClockMightDrift, &_cMClockMightDriftErr, frameworkHandle, "CMClockMightDrift", "10.8")
	registerFunc(&_cMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBuffer, &_cMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBufferErr, frameworkHandle, "CMClosedCaptionFormatDescriptionCopyAsBigEndianClosedCaptionDescriptionBlockBuffer", "10.10")
	registerFunc(&_cMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBuffer, &_cMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBufferErr, frameworkHandle, "CMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionBlockBuffer", "10.10")
	registerFunc(&_cMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionData, &_cMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionDataErr, frameworkHandle, "CMClosedCaptionFormatDescriptionCreateFromBigEndianClosedCaptionDescriptionData", "10.10")
	registerFunc(&_cMCopyDictionaryOfAttachments, &_cMCopyDictionaryOfAttachmentsErr, frameworkHandle, "CMCopyDictionaryOfAttachments", "10.7")
	registerFunc(&_cMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayout, &_cMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayoutErr, frameworkHandle, "CMDoesBigEndianSoundDescriptionRequireLegacyCBRSampleTableLayout", "10.10")
	registerFunc(&_cMFormatDescriptionCreate, &_cMFormatDescriptionCreateErr, frameworkHandle, "CMFormatDescriptionCreate", "10.7")
	registerFunc(&_cMFormatDescriptionEqual, &_cMFormatDescriptionEqualErr, frameworkHandle, "CMFormatDescriptionEqual", "10.7")
	registerFunc(&_cMFormatDescriptionEqualIgnoringExtensionKeys, &_cMFormatDescriptionEqualIgnoringExtensionKeysErr, frameworkHandle, "CMFormatDescriptionEqualIgnoringExtensionKeys", "10.7")
	registerFunc(&_cMFormatDescriptionGetExtension, &_cMFormatDescriptionGetExtensionErr, frameworkHandle, "CMFormatDescriptionGetExtension", "10.7")
	registerFunc(&_cMFormatDescriptionGetExtensions, &_cMFormatDescriptionGetExtensionsErr, frameworkHandle, "CMFormatDescriptionGetExtensions", "10.7")
	registerFunc(&_cMFormatDescriptionGetMediaSubType, &_cMFormatDescriptionGetMediaSubTypeErr, frameworkHandle, "CMFormatDescriptionGetMediaSubType", "10.7")
	registerFunc(&_cMFormatDescriptionGetMediaType, &_cMFormatDescriptionGetMediaTypeErr, frameworkHandle, "CMFormatDescriptionGetMediaType", "10.7")
	registerFunc(&_cMFormatDescriptionGetTypeID, &_cMFormatDescriptionGetTypeIDErr, frameworkHandle, "CMFormatDescriptionGetTypeID", "10.7")
	registerFunc(&_cMGetAttachment, &_cMGetAttachmentErr, frameworkHandle, "CMGetAttachment", "10.7")
	registerFunc(&_cMMemoryPoolCreate, &_cMMemoryPoolCreateErr, frameworkHandle, "CMMemoryPoolCreate", "10.8")
	registerFunc(&_cMMemoryPoolFlush, &_cMMemoryPoolFlushErr, frameworkHandle, "CMMemoryPoolFlush", "10.8")
	registerFunc(&_cMMemoryPoolGetAllocator, &_cMMemoryPoolGetAllocatorErr, frameworkHandle, "CMMemoryPoolGetAllocator", "10.8")
	registerFunc(&_cMMemoryPoolGetTypeID, &_cMMemoryPoolGetTypeIDErr, frameworkHandle, "CMMemoryPoolGetTypeID", "10.8")
	registerFunc(&_cMMemoryPoolInvalidate, &_cMMemoryPoolInvalidateErr, frameworkHandle, "CMMemoryPoolInvalidate", "10.8")
	registerFunc(&_cMMetadataCreateIdentifierForKeyAndKeySpace, &_cMMetadataCreateIdentifierForKeyAndKeySpaceErr, frameworkHandle, "CMMetadataCreateIdentifierForKeyAndKeySpace", "10.10")
	registerFunc(&_cMMetadataCreateKeyFromIdentifier, &_cMMetadataCreateKeyFromIdentifierErr, frameworkHandle, "CMMetadataCreateKeyFromIdentifier", "10.10")
	registerFunc(&_cMMetadataCreateKeyFromIdentifierAsCFData, &_cMMetadataCreateKeyFromIdentifierAsCFDataErr, frameworkHandle, "CMMetadataCreateKeyFromIdentifierAsCFData", "10.10")
	registerFunc(&_cMMetadataCreateKeySpaceFromIdentifier, &_cMMetadataCreateKeySpaceFromIdentifierErr, frameworkHandle, "CMMetadataCreateKeySpaceFromIdentifier", "10.10")
	registerFunc(&_cMMetadataDataTypeRegistryDataTypeConformsToDataType, &_cMMetadataDataTypeRegistryDataTypeConformsToDataTypeErr, frameworkHandle, "CMMetadataDataTypeRegistryDataTypeConformsToDataType", "10.10")
	registerFunc(&_cMMetadataDataTypeRegistryDataTypeIsBaseDataType, &_cMMetadataDataTypeRegistryDataTypeIsBaseDataTypeErr, frameworkHandle, "CMMetadataDataTypeRegistryDataTypeIsBaseDataType", "10.10")
	registerFunc(&_cMMetadataDataTypeRegistryDataTypeIsRegistered, &_cMMetadataDataTypeRegistryDataTypeIsRegisteredErr, frameworkHandle, "CMMetadataDataTypeRegistryDataTypeIsRegistered", "10.10")
	registerFunc(&_cMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataType, &_cMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataTypeErr, frameworkHandle, "CMMetadataDataTypeRegistryGetBaseDataTypeForConformingDataType", "10.10")
	registerFunc(&_cMMetadataDataTypeRegistryGetBaseDataTypes, &_cMMetadataDataTypeRegistryGetBaseDataTypesErr, frameworkHandle, "CMMetadataDataTypeRegistryGetBaseDataTypes", "10.10")
	registerFunc(&_cMMetadataDataTypeRegistryGetConformingDataTypes, &_cMMetadataDataTypeRegistryGetConformingDataTypesErr, frameworkHandle, "CMMetadataDataTypeRegistryGetConformingDataTypes", "10.10")
	registerFunc(&_cMMetadataDataTypeRegistryGetDataTypeDescription, &_cMMetadataDataTypeRegistryGetDataTypeDescriptionErr, frameworkHandle, "CMMetadataDataTypeRegistryGetDataTypeDescription", "10.10")
	registerFunc(&_cMMetadataDataTypeRegistryRegisterDataType, &_cMMetadataDataTypeRegistryRegisterDataTypeErr, frameworkHandle, "CMMetadataDataTypeRegistryRegisterDataType", "10.10")
	registerFunc(&_cMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBuffer, &_cMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBufferErr, frameworkHandle, "CMMetadataFormatDescriptionCopyAsBigEndianMetadataDescriptionBlockBuffer", "10.10")
	registerFunc(&_cMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptions, &_cMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptionsErr, frameworkHandle, "CMMetadataFormatDescriptionCreateByMergingMetadataFormatDescriptions", "10.10")
	registerFunc(&_cMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBuffer, &_cMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBufferErr, frameworkHandle, "CMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionBlockBuffer", "10.10")
	registerFunc(&_cMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionData, &_cMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionDataErr, frameworkHandle, "CMMetadataFormatDescriptionCreateFromBigEndianMetadataDescriptionData", "10.10")
	registerFunc(&_cMMetadataFormatDescriptionCreateWithKeys, &_cMMetadataFormatDescriptionCreateWithKeysErr, frameworkHandle, "CMMetadataFormatDescriptionCreateWithKeys", "10.7")
	registerFunc(&_cMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecifications, &_cMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecificationsErr, frameworkHandle, "CMMetadataFormatDescriptionCreateWithMetadataFormatDescriptionAndMetadataSpecifications", "10.10")
	registerFunc(&_cMMetadataFormatDescriptionCreateWithMetadataSpecifications, &_cMMetadataFormatDescriptionCreateWithMetadataSpecificationsErr, frameworkHandle, "CMMetadataFormatDescriptionCreateWithMetadataSpecifications", "10.10")
	registerFunc(&_cMMetadataFormatDescriptionGetIdentifiers, &_cMMetadataFormatDescriptionGetIdentifiersErr, frameworkHandle, "CMMetadataFormatDescriptionGetIdentifiers", "10.10")
	registerFunc(&_cMMetadataFormatDescriptionGetKeyWithLocalID, &_cMMetadataFormatDescriptionGetKeyWithLocalIDErr, frameworkHandle, "CMMetadataFormatDescriptionGetKeyWithLocalID", "10.7")
	registerFunc(&_cMMuxedFormatDescriptionCreate, &_cMMuxedFormatDescriptionCreateErr, frameworkHandle, "CMMuxedFormatDescriptionCreate", "10.7")
	registerFunc(&_cMPropagateAttachments, &_cMPropagateAttachmentsErr, frameworkHandle, "CMPropagateAttachments", "10.7")
	registerFunc(&_cMRemoveAllAttachments, &_cMRemoveAllAttachmentsErr, frameworkHandle, "CMRemoveAllAttachments", "10.7")
	registerFunc(&_cMRemoveAttachment, &_cMRemoveAttachmentErr, frameworkHandle, "CMRemoveAttachment", "10.7")
	registerFunc(&_cMSampleBufferCallBlockForEachSample, &_cMSampleBufferCallBlockForEachSampleErr, frameworkHandle, "CMSampleBufferCallBlockForEachSample", "10.10")
	registerFunc(&_cMSampleBufferCallForEachSample, &_cMSampleBufferCallForEachSampleErr, frameworkHandle, "CMSampleBufferCallForEachSample", "10.7")
	registerFunc(&_cMSampleBufferCopyPCMDataIntoAudioBufferList, &_cMSampleBufferCopyPCMDataIntoAudioBufferListErr, frameworkHandle, "CMSampleBufferCopyPCMDataIntoAudioBufferList", "10.9")
	registerFunc(&_cMSampleBufferCopySampleBufferForRange, &_cMSampleBufferCopySampleBufferForRangeErr, frameworkHandle, "CMSampleBufferCopySampleBufferForRange", "10.7")
	registerFunc(&_cMSampleBufferCreate, &_cMSampleBufferCreateErr, frameworkHandle, "CMSampleBufferCreate", "10.7")
	registerFunc(&_cMSampleBufferCreateCopy, &_cMSampleBufferCreateCopyErr, frameworkHandle, "CMSampleBufferCreateCopy", "10.7")
	registerFunc(&_cMSampleBufferCreateCopyWithNewTiming, &_cMSampleBufferCreateCopyWithNewTimingErr, frameworkHandle, "CMSampleBufferCreateCopyWithNewTiming", "10.7")
	registerFunc(&_cMSampleBufferCreateForImageBuffer, &_cMSampleBufferCreateForImageBufferErr, frameworkHandle, "CMSampleBufferCreateForImageBuffer", "10.7")
	registerFunc(&_cMSampleBufferCreateForImageBufferWithMakeDataReadyHandler, &_cMSampleBufferCreateForImageBufferWithMakeDataReadyHandlerErr, frameworkHandle, "CMSampleBufferCreateForImageBufferWithMakeDataReadyHandler", "10.14.4")
	registerFunc(&_cMSampleBufferCreateForTaggedBufferGroup, &_cMSampleBufferCreateForTaggedBufferGroupErr, frameworkHandle, "CMSampleBufferCreateForTaggedBufferGroup", "14.0")
	registerFunc(&_cMSampleBufferCreateReady, &_cMSampleBufferCreateReadyErr, frameworkHandle, "CMSampleBufferCreateReady", "10.10")
	registerFunc(&_cMSampleBufferCreateReadyWithImageBuffer, &_cMSampleBufferCreateReadyWithImageBufferErr, frameworkHandle, "CMSampleBufferCreateReadyWithImageBuffer", "10.10")
	registerFunc(&_cMSampleBufferCreateWithMakeDataReadyHandler, &_cMSampleBufferCreateWithMakeDataReadyHandlerErr, frameworkHandle, "CMSampleBufferCreateWithMakeDataReadyHandler", "10.14.4")
	registerFunc(&_cMSampleBufferDataIsReady, &_cMSampleBufferDataIsReadyErr, frameworkHandle, "CMSampleBufferDataIsReady", "10.7")
	registerFunc(&_cMSampleBufferGetAudioBufferListWithRetainedBlockBuffer, &_cMSampleBufferGetAudioBufferListWithRetainedBlockBufferErr, frameworkHandle, "CMSampleBufferGetAudioBufferListWithRetainedBlockBuffer", "10.7")
	registerFunc(&_cMSampleBufferGetAudioStreamPacketDescriptions, &_cMSampleBufferGetAudioStreamPacketDescriptionsErr, frameworkHandle, "CMSampleBufferGetAudioStreamPacketDescriptions", "10.7")
	registerFunc(&_cMSampleBufferGetAudioStreamPacketDescriptionsPtr, &_cMSampleBufferGetAudioStreamPacketDescriptionsPtrErr, frameworkHandle, "CMSampleBufferGetAudioStreamPacketDescriptionsPtr", "10.7")
	registerFunc(&_cMSampleBufferGetDataBuffer, &_cMSampleBufferGetDataBufferErr, frameworkHandle, "CMSampleBufferGetDataBuffer", "10.7")
	registerFunc(&_cMSampleBufferGetDecodeTimeStamp, &_cMSampleBufferGetDecodeTimeStampErr, frameworkHandle, "CMSampleBufferGetDecodeTimeStamp", "10.7")
	registerFunc(&_cMSampleBufferGetDuration, &_cMSampleBufferGetDurationErr, frameworkHandle, "CMSampleBufferGetDuration", "10.7")
	registerFunc(&_cMSampleBufferGetFormatDescription, &_cMSampleBufferGetFormatDescriptionErr, frameworkHandle, "CMSampleBufferGetFormatDescription", "10.7")
	registerFunc(&_cMSampleBufferGetImageBuffer, &_cMSampleBufferGetImageBufferErr, frameworkHandle, "CMSampleBufferGetImageBuffer", "10.7")
	registerFunc(&_cMSampleBufferGetNumSamples, &_cMSampleBufferGetNumSamplesErr, frameworkHandle, "CMSampleBufferGetNumSamples", "10.7")
	registerFunc(&_cMSampleBufferGetOutputDecodeTimeStamp, &_cMSampleBufferGetOutputDecodeTimeStampErr, frameworkHandle, "CMSampleBufferGetOutputDecodeTimeStamp", "10.7")
	registerFunc(&_cMSampleBufferGetOutputDuration, &_cMSampleBufferGetOutputDurationErr, frameworkHandle, "CMSampleBufferGetOutputDuration", "10.7")
	registerFunc(&_cMSampleBufferGetOutputPresentationTimeStamp, &_cMSampleBufferGetOutputPresentationTimeStampErr, frameworkHandle, "CMSampleBufferGetOutputPresentationTimeStamp", "10.7")
	registerFunc(&_cMSampleBufferGetOutputSampleTimingInfoArray, &_cMSampleBufferGetOutputSampleTimingInfoArrayErr, frameworkHandle, "CMSampleBufferGetOutputSampleTimingInfoArray", "10.7")
	registerFunc(&_cMSampleBufferGetPresentationTimeStamp, &_cMSampleBufferGetPresentationTimeStampErr, frameworkHandle, "CMSampleBufferGetPresentationTimeStamp", "10.7")
	registerFunc(&_cMSampleBufferGetSampleAttachmentsArray, &_cMSampleBufferGetSampleAttachmentsArrayErr, frameworkHandle, "CMSampleBufferGetSampleAttachmentsArray", "10.7")
	registerFunc(&_cMSampleBufferGetSampleSize, &_cMSampleBufferGetSampleSizeErr, frameworkHandle, "CMSampleBufferGetSampleSize", "10.7")
	registerFunc(&_cMSampleBufferGetSampleSizeArray, &_cMSampleBufferGetSampleSizeArrayErr, frameworkHandle, "CMSampleBufferGetSampleSizeArray", "10.7")
	registerFunc(&_cMSampleBufferGetSampleTimingInfo, &_cMSampleBufferGetSampleTimingInfoErr, frameworkHandle, "CMSampleBufferGetSampleTimingInfo", "10.7")
	registerFunc(&_cMSampleBufferGetSampleTimingInfoArray, &_cMSampleBufferGetSampleTimingInfoArrayErr, frameworkHandle, "CMSampleBufferGetSampleTimingInfoArray", "10.7")
	registerFunc(&_cMSampleBufferGetTaggedBufferGroup, &_cMSampleBufferGetTaggedBufferGroupErr, frameworkHandle, "CMSampleBufferGetTaggedBufferGroup", "14.0")
	registerFunc(&_cMSampleBufferGetTotalSampleSize, &_cMSampleBufferGetTotalSampleSizeErr, frameworkHandle, "CMSampleBufferGetTotalSampleSize", "10.7")
	registerFunc(&_cMSampleBufferGetTypeID, &_cMSampleBufferGetTypeIDErr, frameworkHandle, "CMSampleBufferGetTypeID", "10.7")
	registerFunc(&_cMSampleBufferHasDataFailed, &_cMSampleBufferHasDataFailedErr, frameworkHandle, "CMSampleBufferHasDataFailed", "10.10")
	registerFunc(&_cMSampleBufferInvalidate, &_cMSampleBufferInvalidateErr, frameworkHandle, "CMSampleBufferInvalidate", "10.7")
	registerFunc(&_cMSampleBufferIsValid, &_cMSampleBufferIsValidErr, frameworkHandle, "CMSampleBufferIsValid", "10.7")
	registerFunc(&_cMSampleBufferMakeDataReady, &_cMSampleBufferMakeDataReadyErr, frameworkHandle, "CMSampleBufferMakeDataReady", "10.7")
	registerFunc(&_cMSampleBufferSetDataBuffer, &_cMSampleBufferSetDataBufferErr, frameworkHandle, "CMSampleBufferSetDataBuffer", "10.7")
	registerFunc(&_cMSampleBufferSetDataBufferFromAudioBufferList, &_cMSampleBufferSetDataBufferFromAudioBufferListErr, frameworkHandle, "CMSampleBufferSetDataBufferFromAudioBufferList", "10.7")
	registerFunc(&_cMSampleBufferSetDataFailed, &_cMSampleBufferSetDataFailedErr, frameworkHandle, "CMSampleBufferSetDataFailed", "10.10")
	registerFunc(&_cMSampleBufferSetDataReady, &_cMSampleBufferSetDataReadyErr, frameworkHandle, "CMSampleBufferSetDataReady", "10.7")
	registerFunc(&_cMSampleBufferSetInvalidateCallback, &_cMSampleBufferSetInvalidateCallbackErr, frameworkHandle, "CMSampleBufferSetInvalidateCallback", "10.7")
	registerFunc(&_cMSampleBufferSetInvalidateHandler, &_cMSampleBufferSetInvalidateHandlerErr, frameworkHandle, "CMSampleBufferSetInvalidateHandler", "10.10")
	registerFunc(&_cMSampleBufferSetOutputPresentationTimeStamp, &_cMSampleBufferSetOutputPresentationTimeStampErr, frameworkHandle, "CMSampleBufferSetOutputPresentationTimeStamp", "10.7")
	registerFunc(&_cMSampleBufferTrackDataReadiness, &_cMSampleBufferTrackDataReadinessErr, frameworkHandle, "CMSampleBufferTrackDataReadiness", "10.7")
	registerFunc(&_cMSetAttachment, &_cMSetAttachmentErr, frameworkHandle, "CMSetAttachment", "10.7")
	registerFunc(&_cMSetAttachments, &_cMSetAttachmentsErr, frameworkHandle, "CMSetAttachments", "10.7")
	registerFunc(&_cMSimpleQueueCreate, &_cMSimpleQueueCreateErr, frameworkHandle, "CMSimpleQueueCreate", "10.7")
	registerFunc(&_cMSimpleQueueDequeue, &_cMSimpleQueueDequeueErr, frameworkHandle, "CMSimpleQueueDequeue", "10.7")
	registerFunc(&_cMSimpleQueueEnqueue, &_cMSimpleQueueEnqueueErr, frameworkHandle, "CMSimpleQueueEnqueue", "10.7")
	registerFunc(&_cMSimpleQueueGetCapacity, &_cMSimpleQueueGetCapacityErr, frameworkHandle, "CMSimpleQueueGetCapacity", "10.7")
	registerFunc(&_cMSimpleQueueGetCount, &_cMSimpleQueueGetCountErr, frameworkHandle, "CMSimpleQueueGetCount", "10.7")
	registerFunc(&_cMSimpleQueueGetHead, &_cMSimpleQueueGetHeadErr, frameworkHandle, "CMSimpleQueueGetHead", "10.7")
	registerFunc(&_cMSimpleQueueGetTypeID, &_cMSimpleQueueGetTypeIDErr, frameworkHandle, "CMSimpleQueueGetTypeID", "10.7")
	registerFunc(&_cMSimpleQueueReset, &_cMSimpleQueueResetErr, frameworkHandle, "CMSimpleQueueReset", "10.7")
	registerFunc(&_cMSwapBigEndianClosedCaptionDescriptionToHost, &_cMSwapBigEndianClosedCaptionDescriptionToHostErr, frameworkHandle, "CMSwapBigEndianClosedCaptionDescriptionToHost", "10.10")
	registerFunc(&_cMSwapBigEndianImageDescriptionToHost, &_cMSwapBigEndianImageDescriptionToHostErr, frameworkHandle, "CMSwapBigEndianImageDescriptionToHost", "10.10")
	registerFunc(&_cMSwapBigEndianMetadataDescriptionToHost, &_cMSwapBigEndianMetadataDescriptionToHostErr, frameworkHandle, "CMSwapBigEndianMetadataDescriptionToHost", "10.10")
	registerFunc(&_cMSwapBigEndianSoundDescriptionToHost, &_cMSwapBigEndianSoundDescriptionToHostErr, frameworkHandle, "CMSwapBigEndianSoundDescriptionToHost", "10.10")
	registerFunc(&_cMSwapBigEndianTextDescriptionToHost, &_cMSwapBigEndianTextDescriptionToHostErr, frameworkHandle, "CMSwapBigEndianTextDescriptionToHost", "10.10")
	registerFunc(&_cMSwapBigEndianTimeCodeDescriptionToHost, &_cMSwapBigEndianTimeCodeDescriptionToHostErr, frameworkHandle, "CMSwapBigEndianTimeCodeDescriptionToHost", "10.10")
	registerFunc(&_cMSwapHostEndianClosedCaptionDescriptionToBig, &_cMSwapHostEndianClosedCaptionDescriptionToBigErr, frameworkHandle, "CMSwapHostEndianClosedCaptionDescriptionToBig", "10.10")
	registerFunc(&_cMSwapHostEndianImageDescriptionToBig, &_cMSwapHostEndianImageDescriptionToBigErr, frameworkHandle, "CMSwapHostEndianImageDescriptionToBig", "10.10")
	registerFunc(&_cMSwapHostEndianMetadataDescriptionToBig, &_cMSwapHostEndianMetadataDescriptionToBigErr, frameworkHandle, "CMSwapHostEndianMetadataDescriptionToBig", "10.10")
	registerFunc(&_cMSwapHostEndianSoundDescriptionToBig, &_cMSwapHostEndianSoundDescriptionToBigErr, frameworkHandle, "CMSwapHostEndianSoundDescriptionToBig", "10.10")
	registerFunc(&_cMSwapHostEndianTextDescriptionToBig, &_cMSwapHostEndianTextDescriptionToBigErr, frameworkHandle, "CMSwapHostEndianTextDescriptionToBig", "10.10")
	registerFunc(&_cMSwapHostEndianTimeCodeDescriptionToBig, &_cMSwapHostEndianTimeCodeDescriptionToBigErr, frameworkHandle, "CMSwapHostEndianTimeCodeDescriptionToBig", "10.10")
	registerFunc(&_cMSyncConvertTime, &_cMSyncConvertTimeErr, frameworkHandle, "CMSyncConvertTime", "10.8")
	registerFunc(&_cMSyncGetRelativeRate, &_cMSyncGetRelativeRateErr, frameworkHandle, "CMSyncGetRelativeRate", "10.8")
	registerFunc(&_cMSyncGetRelativeRateAndAnchorTime, &_cMSyncGetRelativeRateAndAnchorTimeErr, frameworkHandle, "CMSyncGetRelativeRateAndAnchorTime", "10.8")
	registerFunc(&_cMSyncGetTime, &_cMSyncGetTimeErr, frameworkHandle, "CMSyncGetTime", "10.8")
	registerFunc(&_cMSyncMightDrift, &_cMSyncMightDriftErr, frameworkHandle, "CMSyncMightDrift", "10.8")
	registerFunc(&_cMTagCollectionAddTag, &_cMTagCollectionAddTagErr, frameworkHandle, "CMTagCollectionAddTag", "14.0")
	registerFunc(&_cMTagCollectionAddTagsFromArray, &_cMTagCollectionAddTagsFromArrayErr, frameworkHandle, "CMTagCollectionAddTagsFromArray", "14.0")
	registerFunc(&_cMTagCollectionAddTagsFromCollection, &_cMTagCollectionAddTagsFromCollectionErr, frameworkHandle, "CMTagCollectionAddTagsFromCollection", "14.0")
	registerFunc(&_cMTagCollectionApply, &_cMTagCollectionApplyErr, frameworkHandle, "CMTagCollectionApply", "14.0")
	registerFunc(&_cMTagCollectionApplyUntil, &_cMTagCollectionApplyUntilErr, frameworkHandle, "CMTagCollectionApplyUntil", "14.0")
	registerFunc(&_cMTagCollectionContainsCategory, &_cMTagCollectionContainsCategoryErr, frameworkHandle, "CMTagCollectionContainsCategory", "14.0")
	registerFunc(&_cMTagCollectionContainsSpecifiedTags, &_cMTagCollectionContainsSpecifiedTagsErr, frameworkHandle, "CMTagCollectionContainsSpecifiedTags", "14.0")
	registerFunc(&_cMTagCollectionContainsTag, &_cMTagCollectionContainsTagErr, frameworkHandle, "CMTagCollectionContainsTag", "14.0")
	registerFunc(&_cMTagCollectionContainsTagsOfCollection, &_cMTagCollectionContainsTagsOfCollectionErr, frameworkHandle, "CMTagCollectionContainsTagsOfCollection", "14.0")
	registerFunc(&_cMTagCollectionCopyAsData, &_cMTagCollectionCopyAsDataErr, frameworkHandle, "CMTagCollectionCopyAsData", "14.0")
	registerFunc(&_cMTagCollectionCopyAsDictionary, &_cMTagCollectionCopyAsDictionaryErr, frameworkHandle, "CMTagCollectionCopyAsDictionary", "14.0")
	registerFunc(&_cMTagCollectionCopyDescription, &_cMTagCollectionCopyDescriptionErr, frameworkHandle, "CMTagCollectionCopyDescription", "14.0")
	registerFunc(&_cMTagCollectionCopyTagsOfCategories, &_cMTagCollectionCopyTagsOfCategoriesErr, frameworkHandle, "CMTagCollectionCopyTagsOfCategories", "14.0")
	registerFunc(&_cMTagCollectionCountTagsWithFilterFunction, &_cMTagCollectionCountTagsWithFilterFunctionErr, frameworkHandle, "CMTagCollectionCountTagsWithFilterFunction", "14.0")
	registerFunc(&_cMTagCollectionCreate, &_cMTagCollectionCreateErr, frameworkHandle, "CMTagCollectionCreate", "14.0")
	registerFunc(&_cMTagCollectionCreateCopy, &_cMTagCollectionCreateCopyErr, frameworkHandle, "CMTagCollectionCreateCopy", "14.0")
	registerFunc(&_cMTagCollectionCreateDifference, &_cMTagCollectionCreateDifferenceErr, frameworkHandle, "CMTagCollectionCreateDifference", "14.0")
	registerFunc(&_cMTagCollectionCreateExclusiveOr, &_cMTagCollectionCreateExclusiveOrErr, frameworkHandle, "CMTagCollectionCreateExclusiveOr", "14.0")
	registerFunc(&_cMTagCollectionCreateFromData, &_cMTagCollectionCreateFromDataErr, frameworkHandle, "CMTagCollectionCreateFromData", "14.0")
	registerFunc(&_cMTagCollectionCreateFromDictionary, &_cMTagCollectionCreateFromDictionaryErr, frameworkHandle, "CMTagCollectionCreateFromDictionary", "14.0")
	registerFunc(&_cMTagCollectionCreateIntersection, &_cMTagCollectionCreateIntersectionErr, frameworkHandle, "CMTagCollectionCreateIntersection", "14.0")
	registerFunc(&_cMTagCollectionCreateMutable, &_cMTagCollectionCreateMutableErr, frameworkHandle, "CMTagCollectionCreateMutable", "14.0")
	registerFunc(&_cMTagCollectionCreateMutableCopy, &_cMTagCollectionCreateMutableCopyErr, frameworkHandle, "CMTagCollectionCreateMutableCopy", "14.0")
	registerFunc(&_cMTagCollectionCreateUnion, &_cMTagCollectionCreateUnionErr, frameworkHandle, "CMTagCollectionCreateUnion", "14.0")
	registerFunc(&_cMTagCollectionGetCount, &_cMTagCollectionGetCountErr, frameworkHandle, "CMTagCollectionGetCount", "14.0")
	registerFunc(&_cMTagCollectionGetCountOfCategory, &_cMTagCollectionGetCountOfCategoryErr, frameworkHandle, "CMTagCollectionGetCountOfCategory", "14.0")
	registerFunc(&_cMTagCollectionGetTags, &_cMTagCollectionGetTagsErr, frameworkHandle, "CMTagCollectionGetTags", "14.0")
	registerFunc(&_cMTagCollectionGetTagsWithCategory, &_cMTagCollectionGetTagsWithCategoryErr, frameworkHandle, "CMTagCollectionGetTagsWithCategory", "14.0")
	registerFunc(&_cMTagCollectionGetTagsWithFilterFunction, &_cMTagCollectionGetTagsWithFilterFunctionErr, frameworkHandle, "CMTagCollectionGetTagsWithFilterFunction", "14.0")
	registerFunc(&_cMTagCollectionGetTypeID, &_cMTagCollectionGetTypeIDErr, frameworkHandle, "CMTagCollectionGetTypeID", "14.0")
	registerFunc(&_cMTagCollectionIsEmpty, &_cMTagCollectionIsEmptyErr, frameworkHandle, "CMTagCollectionIsEmpty", "14.0")
	registerFunc(&_cMTagCollectionRemoveAllTags, &_cMTagCollectionRemoveAllTagsErr, frameworkHandle, "CMTagCollectionRemoveAllTags", "14.0")
	registerFunc(&_cMTagCollectionRemoveAllTagsOfCategory, &_cMTagCollectionRemoveAllTagsOfCategoryErr, frameworkHandle, "CMTagCollectionRemoveAllTagsOfCategory", "14.0")
	registerFunc(&_cMTagCollectionRemoveTag, &_cMTagCollectionRemoveTagErr, frameworkHandle, "CMTagCollectionRemoveTag", "14.0")
	registerFunc(&_cMTagCompare, &_cMTagCompareErr, frameworkHandle, "CMTagCompare", "14.0")
	registerFunc(&_cMTagCopyAsDictionary, &_cMTagCopyAsDictionaryErr, frameworkHandle, "CMTagCopyAsDictionary", "14.0")
	registerFunc(&_cMTagCopyDescription, &_cMTagCopyDescriptionErr, frameworkHandle, "CMTagCopyDescription", "14.0")
	registerFunc(&_cMTagEqualToTag, &_cMTagEqualToTagErr, frameworkHandle, "CMTagEqualToTag", "14.0")
	registerFunc(&_cMTagGetFlagsValue, &_cMTagGetFlagsValueErr, frameworkHandle, "CMTagGetFlagsValue", "14.0")
	registerFunc(&_cMTagGetFloat64Value, &_cMTagGetFloat64ValueErr, frameworkHandle, "CMTagGetFloat64Value", "14.0")
	registerFunc(&_cMTagGetOSTypeValue, &_cMTagGetOSTypeValueErr, frameworkHandle, "CMTagGetOSTypeValue", "14.0")
	registerFunc(&_cMTagGetSInt64Value, &_cMTagGetSInt64ValueErr, frameworkHandle, "CMTagGetSInt64Value", "14.0")
	registerFunc(&_cMTagGetValueDataType, &_cMTagGetValueDataTypeErr, frameworkHandle, "CMTagGetValueDataType", "14.0")
	registerFunc(&_cMTagHasFlagsValue, &_cMTagHasFlagsValueErr, frameworkHandle, "CMTagHasFlagsValue", "14.0")
	registerFunc(&_cMTagHasFloat64Value, &_cMTagHasFloat64ValueErr, frameworkHandle, "CMTagHasFloat64Value", "14.0")
	registerFunc(&_cMTagHasOSTypeValue, &_cMTagHasOSTypeValueErr, frameworkHandle, "CMTagHasOSTypeValue", "14.0")
	registerFunc(&_cMTagHasSInt64Value, &_cMTagHasSInt64ValueErr, frameworkHandle, "CMTagHasSInt64Value", "14.0")
	registerFunc(&_cMTagHash, &_cMTagHashErr, frameworkHandle, "CMTagHash", "14.0")
	registerFunc(&_cMTagMakeFromDictionary, &_cMTagMakeFromDictionaryErr, frameworkHandle, "CMTagMakeFromDictionary", "14.0")
	registerFunc(&_cMTagMakeWithFlagsValue, &_cMTagMakeWithFlagsValueErr, frameworkHandle, "CMTagMakeWithFlagsValue", "14.0")
	registerFunc(&_cMTagMakeWithFloat64Value, &_cMTagMakeWithFloat64ValueErr, frameworkHandle, "CMTagMakeWithFloat64Value", "14.0")
	registerFunc(&_cMTagMakeWithOSTypeValue, &_cMTagMakeWithOSTypeValueErr, frameworkHandle, "CMTagMakeWithOSTypeValue", "14.0")
	registerFunc(&_cMTagMakeWithSInt64Value, &_cMTagMakeWithSInt64ValueErr, frameworkHandle, "CMTagMakeWithSInt64Value", "14.0")
	registerFunc(&_cMTaggedBufferGroupCreate, &_cMTaggedBufferGroupCreateErr, frameworkHandle, "CMTaggedBufferGroupCreate", "14.0")
	registerFunc(&_cMTaggedBufferGroupCreateCombined, &_cMTaggedBufferGroupCreateCombinedErr, frameworkHandle, "CMTaggedBufferGroupCreateCombined", "14.0")
	registerFunc(&_cMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroup, &_cMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupErr, frameworkHandle, "CMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroup", "14.0")
	registerFunc(&_cMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensions, &_cMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensionsErr, frameworkHandle, "CMTaggedBufferGroupFormatDescriptionCreateForTaggedBufferGroupWithExtensions", "26.0")
	registerFunc(&_cMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroup, &_cMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroupErr, frameworkHandle, "CMTaggedBufferGroupFormatDescriptionMatchesTaggedBufferGroup", "14.0")
	registerFunc(&_cMTaggedBufferGroupGetCMSampleBufferAtIndex, &_cMTaggedBufferGroupGetCMSampleBufferAtIndexErr, frameworkHandle, "CMTaggedBufferGroupGetCMSampleBufferAtIndex", "14.0")
	registerFunc(&_cMTaggedBufferGroupGetCMSampleBufferForTag, &_cMTaggedBufferGroupGetCMSampleBufferForTagErr, frameworkHandle, "CMTaggedBufferGroupGetCMSampleBufferForTag", "14.0")
	registerFunc(&_cMTaggedBufferGroupGetCMSampleBufferForTagCollection, &_cMTaggedBufferGroupGetCMSampleBufferForTagCollectionErr, frameworkHandle, "CMTaggedBufferGroupGetCMSampleBufferForTagCollection", "14.0")
	registerFunc(&_cMTaggedBufferGroupGetCVPixelBufferAtIndex, &_cMTaggedBufferGroupGetCVPixelBufferAtIndexErr, frameworkHandle, "CMTaggedBufferGroupGetCVPixelBufferAtIndex", "14.0")
	registerFunc(&_cMTaggedBufferGroupGetCVPixelBufferForTag, &_cMTaggedBufferGroupGetCVPixelBufferForTagErr, frameworkHandle, "CMTaggedBufferGroupGetCVPixelBufferForTag", "14.0")
	registerFunc(&_cMTaggedBufferGroupGetCVPixelBufferForTagCollection, &_cMTaggedBufferGroupGetCVPixelBufferForTagCollectionErr, frameworkHandle, "CMTaggedBufferGroupGetCVPixelBufferForTagCollection", "14.0")
	registerFunc(&_cMTaggedBufferGroupGetCount, &_cMTaggedBufferGroupGetCountErr, frameworkHandle, "CMTaggedBufferGroupGetCount", "14.0")
	registerFunc(&_cMTaggedBufferGroupGetNumberOfMatchesForTagCollection, &_cMTaggedBufferGroupGetNumberOfMatchesForTagCollectionErr, frameworkHandle, "CMTaggedBufferGroupGetNumberOfMatchesForTagCollection", "14.0")
	registerFunc(&_cMTaggedBufferGroupGetTagCollectionAtIndex, &_cMTaggedBufferGroupGetTagCollectionAtIndexErr, frameworkHandle, "CMTaggedBufferGroupGetTagCollectionAtIndex", "14.0")
	registerFunc(&_cMTaggedBufferGroupGetTypeID, &_cMTaggedBufferGroupGetTypeIDErr, frameworkHandle, "CMTaggedBufferGroupGetTypeID", "14.0")
	registerFunc(&_cMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBuffer, &_cMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBufferErr, frameworkHandle, "CMTextFormatDescriptionCopyAsBigEndianTextDescriptionBlockBuffer", "10.10")
	registerFunc(&_cMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBuffer, &_cMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBufferErr, frameworkHandle, "CMTextFormatDescriptionCreateFromBigEndianTextDescriptionBlockBuffer", "10.10")
	registerFunc(&_cMTextFormatDescriptionCreateFromBigEndianTextDescriptionData, &_cMTextFormatDescriptionCreateFromBigEndianTextDescriptionDataErr, frameworkHandle, "CMTextFormatDescriptionCreateFromBigEndianTextDescriptionData", "10.10")
	registerFunc(&_cMTextFormatDescriptionGetDefaultStyle, &_cMTextFormatDescriptionGetDefaultStyleErr, frameworkHandle, "CMTextFormatDescriptionGetDefaultStyle", "10.7")
	registerFunc(&_cMTextFormatDescriptionGetDefaultTextBox, &_cMTextFormatDescriptionGetDefaultTextBoxErr, frameworkHandle, "CMTextFormatDescriptionGetDefaultTextBox", "10.7")
	registerFunc(&_cMTextFormatDescriptionGetDisplayFlags, &_cMTextFormatDescriptionGetDisplayFlagsErr, frameworkHandle, "CMTextFormatDescriptionGetDisplayFlags", "10.7")
	registerFunc(&_cMTextFormatDescriptionGetFontName, &_cMTextFormatDescriptionGetFontNameErr, frameworkHandle, "CMTextFormatDescriptionGetFontName", "10.7")
	registerFunc(&_cMTextFormatDescriptionGetJustification, &_cMTextFormatDescriptionGetJustificationErr, frameworkHandle, "CMTextFormatDescriptionGetJustification", "10.7")
	registerFunc(&_cMTimeAbsoluteValue, &_cMTimeAbsoluteValueErr, frameworkHandle, "CMTimeAbsoluteValue", "10.7")
	registerFunc(&_cMTimeAdd, &_cMTimeAddErr, frameworkHandle, "CMTimeAdd", "10.7")
	registerFunc(&_cMTimeClampToRange, &_cMTimeClampToRangeErr, frameworkHandle, "CMTimeClampToRange", "10.7")
	registerFunc(&_cMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBuffer, &_cMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBufferErr, frameworkHandle, "CMTimeCodeFormatDescriptionCopyAsBigEndianTimeCodeDescriptionBlockBuffer", "10.10")
	registerFunc(&_cMTimeCodeFormatDescriptionCreate, &_cMTimeCodeFormatDescriptionCreateErr, frameworkHandle, "CMTimeCodeFormatDescriptionCreate", "10.7")
	registerFunc(&_cMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBuffer, &_cMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBufferErr, frameworkHandle, "CMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionBlockBuffer", "10.10")
	registerFunc(&_cMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionData, &_cMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionDataErr, frameworkHandle, "CMTimeCodeFormatDescriptionCreateFromBigEndianTimeCodeDescriptionData", "10.10")
	registerFunc(&_cMTimeCodeFormatDescriptionGetFrameDuration, &_cMTimeCodeFormatDescriptionGetFrameDurationErr, frameworkHandle, "CMTimeCodeFormatDescriptionGetFrameDuration", "10.7")
	registerFunc(&_cMTimeCodeFormatDescriptionGetFrameQuanta, &_cMTimeCodeFormatDescriptionGetFrameQuantaErr, frameworkHandle, "CMTimeCodeFormatDescriptionGetFrameQuanta", "10.7")
	registerFunc(&_cMTimeCodeFormatDescriptionGetTimeCodeFlags, &_cMTimeCodeFormatDescriptionGetTimeCodeFlagsErr, frameworkHandle, "CMTimeCodeFormatDescriptionGetTimeCodeFlags", "10.7")
	registerFunc(&_cMTimeCompare, &_cMTimeCompareErr, frameworkHandle, "CMTimeCompare", "10.7")
	registerFunc(&_cMTimeConvertScale, &_cMTimeConvertScaleErr, frameworkHandle, "CMTimeConvertScale", "10.7")
	registerFunc(&_cMTimeCopyAsDictionary, &_cMTimeCopyAsDictionaryErr, frameworkHandle, "CMTimeCopyAsDictionary", "10.7")
	registerFunc(&_cMTimeCopyDescription, &_cMTimeCopyDescriptionErr, frameworkHandle, "CMTimeCopyDescription", "10.7")
	registerFunc(&_cMTimeFoldIntoRange, &_cMTimeFoldIntoRangeErr, frameworkHandle, "CMTimeFoldIntoRange", "10.14")
	registerFunc(&_cMTimeGetSeconds, &_cMTimeGetSecondsErr, frameworkHandle, "CMTimeGetSeconds", "10.7")
	registerFunc(&_cMTimeMake, &_cMTimeMakeErr, frameworkHandle, "CMTimeMake", "10.7")
	registerFunc(&_cMTimeMakeFromDictionary, &_cMTimeMakeFromDictionaryErr, frameworkHandle, "CMTimeMakeFromDictionary", "10.7")
	registerFunc(&_cMTimeMakeWithEpoch, &_cMTimeMakeWithEpochErr, frameworkHandle, "CMTimeMakeWithEpoch", "10.7")
	registerFunc(&_cMTimeMakeWithSeconds, &_cMTimeMakeWithSecondsErr, frameworkHandle, "CMTimeMakeWithSeconds", "10.7")
	registerFunc(&_cMTimeMapDurationFromRangeToRange, &_cMTimeMapDurationFromRangeToRangeErr, frameworkHandle, "CMTimeMapDurationFromRangeToRange", "10.7")
	registerFunc(&_cMTimeMapTimeFromRangeToRange, &_cMTimeMapTimeFromRangeToRangeErr, frameworkHandle, "CMTimeMapTimeFromRangeToRange", "10.7")
	registerFunc(&_cMTimeMappingCopyAsDictionary, &_cMTimeMappingCopyAsDictionaryErr, frameworkHandle, "CMTimeMappingCopyAsDictionary", "10.11")
	registerFunc(&_cMTimeMappingCopyDescription, &_cMTimeMappingCopyDescriptionErr, frameworkHandle, "CMTimeMappingCopyDescription", "10.11")
	registerFunc(&_cMTimeMappingMake, &_cMTimeMappingMakeErr, frameworkHandle, "CMTimeMappingMake", "10.11")
	registerFunc(&_cMTimeMappingMakeEmpty, &_cMTimeMappingMakeEmptyErr, frameworkHandle, "CMTimeMappingMakeEmpty", "10.11")
	registerFunc(&_cMTimeMappingMakeFromDictionary, &_cMTimeMappingMakeFromDictionaryErr, frameworkHandle, "CMTimeMappingMakeFromDictionary", "10.11")
	registerFunc(&_cMTimeMappingShow, &_cMTimeMappingShowErr, frameworkHandle, "CMTimeMappingShow", "10.11")
	registerFunc(&_cMTimeMaximum, &_cMTimeMaximumErr, frameworkHandle, "CMTimeMaximum", "10.7")
	registerFunc(&_cMTimeMinimum, &_cMTimeMinimumErr, frameworkHandle, "CMTimeMinimum", "10.7")
	registerFunc(&_cMTimeMultiply, &_cMTimeMultiplyErr, frameworkHandle, "CMTimeMultiply", "10.7")
	registerFunc(&_cMTimeMultiplyByFloat64, &_cMTimeMultiplyByFloat64Err, frameworkHandle, "CMTimeMultiplyByFloat64", "10.7")
	registerFunc(&_cMTimeMultiplyByRatio, &_cMTimeMultiplyByRatioErr, frameworkHandle, "CMTimeMultiplyByRatio", "10.10")
	registerFunc(&_cMTimeRangeContainsTime, &_cMTimeRangeContainsTimeErr, frameworkHandle, "CMTimeRangeContainsTime", "10.7")
	registerFunc(&_cMTimeRangeContainsTimeRange, &_cMTimeRangeContainsTimeRangeErr, frameworkHandle, "CMTimeRangeContainsTimeRange", "10.7")
	registerFunc(&_cMTimeRangeCopyAsDictionary, &_cMTimeRangeCopyAsDictionaryErr, frameworkHandle, "CMTimeRangeCopyAsDictionary", "10.7")
	registerFunc(&_cMTimeRangeCopyDescription, &_cMTimeRangeCopyDescriptionErr, frameworkHandle, "CMTimeRangeCopyDescription", "10.7")
	registerFunc(&_cMTimeRangeEqual, &_cMTimeRangeEqualErr, frameworkHandle, "CMTimeRangeEqual", "10.7")
	registerFunc(&_cMTimeRangeFromTimeToTime, &_cMTimeRangeFromTimeToTimeErr, frameworkHandle, "CMTimeRangeFromTimeToTime", "10.7")
	registerFunc(&_cMTimeRangeGetEnd, &_cMTimeRangeGetEndErr, frameworkHandle, "CMTimeRangeGetEnd", "10.7")
	registerFunc(&_cMTimeRangeGetIntersection, &_cMTimeRangeGetIntersectionErr, frameworkHandle, "CMTimeRangeGetIntersection", "10.7")
	registerFunc(&_cMTimeRangeGetUnion, &_cMTimeRangeGetUnionErr, frameworkHandle, "CMTimeRangeGetUnion", "10.7")
	registerFunc(&_cMTimeRangeMake, &_cMTimeRangeMakeErr, frameworkHandle, "CMTimeRangeMake", "10.7")
	registerFunc(&_cMTimeRangeMakeFromDictionary, &_cMTimeRangeMakeFromDictionaryErr, frameworkHandle, "CMTimeRangeMakeFromDictionary", "10.7")
	registerFunc(&_cMTimeRangeShow, &_cMTimeRangeShowErr, frameworkHandle, "CMTimeRangeShow", "10.7")
	registerFunc(&_cMTimeShow, &_cMTimeShowErr, frameworkHandle, "CMTimeShow", "10.7")
	registerFunc(&_cMTimeSubtract, &_cMTimeSubtractErr, frameworkHandle, "CMTimeSubtract", "10.7")
	registerFunc(&_cMTimebaseAddTimer, &_cMTimebaseAddTimerErr, frameworkHandle, "CMTimebaseAddTimer", "10.8")
	registerFunc(&_cMTimebaseAddTimerDispatchSource, &_cMTimebaseAddTimerDispatchSourceErr, frameworkHandle, "CMTimebaseAddTimerDispatchSource", "10.8")
	registerFunc(&_cMTimebaseCopySource, &_cMTimebaseCopySourceErr, frameworkHandle, "CMTimebaseCopySource", "10.11")
	registerFunc(&_cMTimebaseCopySourceClock, &_cMTimebaseCopySourceClockErr, frameworkHandle, "CMTimebaseCopySourceClock", "10.11")
	registerFunc(&_cMTimebaseCopySourceTimebase, &_cMTimebaseCopySourceTimebaseErr, frameworkHandle, "CMTimebaseCopySourceTimebase", "10.11")
	registerFunc(&_cMTimebaseCopyUltimateSourceClock, &_cMTimebaseCopyUltimateSourceClockErr, frameworkHandle, "CMTimebaseCopyUltimateSourceClock", "10.11")
	registerFunc(&_cMTimebaseCreateWithSourceClock, &_cMTimebaseCreateWithSourceClockErr, frameworkHandle, "CMTimebaseCreateWithSourceClock", "10.8")
	registerFunc(&_cMTimebaseCreateWithSourceTimebase, &_cMTimebaseCreateWithSourceTimebaseErr, frameworkHandle, "CMTimebaseCreateWithSourceTimebase", "10.8")
	registerFunc(&_cMTimebaseGetEffectiveRate, &_cMTimebaseGetEffectiveRateErr, frameworkHandle, "CMTimebaseGetEffectiveRate", "10.8")
	registerFunc(&_cMTimebaseGetMaster, &_cMTimebaseGetMasterErr, frameworkHandle, "CMTimebaseGetMaster", "10.8")
	registerFunc(&_cMTimebaseGetMasterClock, &_cMTimebaseGetMasterClockErr, frameworkHandle, "CMTimebaseGetMasterClock", "10.8")
	registerFunc(&_cMTimebaseGetMasterTimebase, &_cMTimebaseGetMasterTimebaseErr, frameworkHandle, "CMTimebaseGetMasterTimebase", "10.8")
	registerFunc(&_cMTimebaseGetRate, &_cMTimebaseGetRateErr, frameworkHandle, "CMTimebaseGetRate", "10.8")
	registerFunc(&_cMTimebaseGetTime, &_cMTimebaseGetTimeErr, frameworkHandle, "CMTimebaseGetTime", "10.8")
	registerFunc(&_cMTimebaseGetTimeAndRate, &_cMTimebaseGetTimeAndRateErr, frameworkHandle, "CMTimebaseGetTimeAndRate", "10.8")
	registerFunc(&_cMTimebaseGetTimeWithTimeScale, &_cMTimebaseGetTimeWithTimeScaleErr, frameworkHandle, "CMTimebaseGetTimeWithTimeScale", "10.8")
	registerFunc(&_cMTimebaseGetTypeID, &_cMTimebaseGetTypeIDErr, frameworkHandle, "CMTimebaseGetTypeID", "10.8")
	registerFunc(&_cMTimebaseGetUltimateMasterClock, &_cMTimebaseGetUltimateMasterClockErr, frameworkHandle, "CMTimebaseGetUltimateMasterClock", "10.8")
	registerFunc(&_cMTimebaseNotificationBarrier, &_cMTimebaseNotificationBarrierErr, frameworkHandle, "CMTimebaseNotificationBarrier", "10.8")
	registerFunc(&_cMTimebaseRemoveTimer, &_cMTimebaseRemoveTimerErr, frameworkHandle, "CMTimebaseRemoveTimer", "10.8")
	registerFunc(&_cMTimebaseRemoveTimerDispatchSource, &_cMTimebaseRemoveTimerDispatchSourceErr, frameworkHandle, "CMTimebaseRemoveTimerDispatchSource", "10.8")
	registerFunc(&_cMTimebaseSetAnchorTime, &_cMTimebaseSetAnchorTimeErr, frameworkHandle, "CMTimebaseSetAnchorTime", "10.8")
	registerFunc(&_cMTimebaseSetRate, &_cMTimebaseSetRateErr, frameworkHandle, "CMTimebaseSetRate", "10.8")
	registerFunc(&_cMTimebaseSetRateAndAnchorTime, &_cMTimebaseSetRateAndAnchorTimeErr, frameworkHandle, "CMTimebaseSetRateAndAnchorTime", "10.8")
	registerFunc(&_cMTimebaseSetSourceClock, &_cMTimebaseSetSourceClockErr, frameworkHandle, "CMTimebaseSetSourceClock", "10.8")
	registerFunc(&_cMTimebaseSetSourceTimebase, &_cMTimebaseSetSourceTimebaseErr, frameworkHandle, "CMTimebaseSetSourceTimebase", "10.8")
	registerFunc(&_cMTimebaseSetTime, &_cMTimebaseSetTimeErr, frameworkHandle, "CMTimebaseSetTime", "10.8")
	registerFunc(&_cMTimebaseSetTimerDispatchSourceNextFireTime, &_cMTimebaseSetTimerDispatchSourceNextFireTimeErr, frameworkHandle, "CMTimebaseSetTimerDispatchSourceNextFireTime", "10.8")
	registerFunc(&_cMTimebaseSetTimerDispatchSourceToFireImmediately, &_cMTimebaseSetTimerDispatchSourceToFireImmediatelyErr, frameworkHandle, "CMTimebaseSetTimerDispatchSourceToFireImmediately", "10.8")
	registerFunc(&_cMTimebaseSetTimerNextFireTime, &_cMTimebaseSetTimerNextFireTimeErr, frameworkHandle, "CMTimebaseSetTimerNextFireTime", "10.8")
	registerFunc(&_cMTimebaseSetTimerToFireImmediately, &_cMTimebaseSetTimerToFireImmediatelyErr, frameworkHandle, "CMTimebaseSetTimerToFireImmediately", "10.8")
	registerFunc(&_cMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBuffer, &_cMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBufferErr, frameworkHandle, "CMVideoFormatDescriptionCopyAsBigEndianImageDescriptionBlockBuffer", "10.10")
	registerFunc(&_cMVideoFormatDescriptionCopyTagCollectionArray, &_cMVideoFormatDescriptionCopyTagCollectionArrayErr, frameworkHandle, "CMVideoFormatDescriptionCopyTagCollectionArray", "14.0")
	registerFunc(&_cMVideoFormatDescriptionCreate, &_cMVideoFormatDescriptionCreateErr, frameworkHandle, "CMVideoFormatDescriptionCreate", "10.7")
	registerFunc(&_cMVideoFormatDescriptionCreateForImageBuffer, &_cMVideoFormatDescriptionCreateForImageBufferErr, frameworkHandle, "CMVideoFormatDescriptionCreateForImageBuffer", "10.7")
	registerFunc(&_cMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBuffer, &_cMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBufferErr, frameworkHandle, "CMVideoFormatDescriptionCreateFromBigEndianImageDescriptionBlockBuffer", "10.10")
	registerFunc(&_cMVideoFormatDescriptionCreateFromBigEndianImageDescriptionData, &_cMVideoFormatDescriptionCreateFromBigEndianImageDescriptionDataErr, frameworkHandle, "CMVideoFormatDescriptionCreateFromBigEndianImageDescriptionData", "10.10")
	registerFunc(&_cMVideoFormatDescriptionCreateFromH264ParameterSets, &_cMVideoFormatDescriptionCreateFromH264ParameterSetsErr, frameworkHandle, "CMVideoFormatDescriptionCreateFromH264ParameterSets", "10.9")
	registerFunc(&_cMVideoFormatDescriptionCreateFromHEVCParameterSets, &_cMVideoFormatDescriptionCreateFromHEVCParameterSetsErr, frameworkHandle, "CMVideoFormatDescriptionCreateFromHEVCParameterSets", "10.13")
	registerFunc(&_cMVideoFormatDescriptionGetCleanAperture, &_cMVideoFormatDescriptionGetCleanApertureErr, frameworkHandle, "CMVideoFormatDescriptionGetCleanAperture", "10.7")
	registerFunc(&_cMVideoFormatDescriptionGetDimensions, &_cMVideoFormatDescriptionGetDimensionsErr, frameworkHandle, "CMVideoFormatDescriptionGetDimensions", "10.7")
	registerFunc(&_cMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffers, &_cMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffersErr, frameworkHandle, "CMVideoFormatDescriptionGetExtensionKeysCommonWithImageBuffers", "10.7")
	registerFunc(&_cMVideoFormatDescriptionGetH264ParameterSetAtIndex, &_cMVideoFormatDescriptionGetH264ParameterSetAtIndexErr, frameworkHandle, "CMVideoFormatDescriptionGetH264ParameterSetAtIndex", "10.9")
	registerFunc(&_cMVideoFormatDescriptionGetHEVCParameterSetAtIndex, &_cMVideoFormatDescriptionGetHEVCParameterSetAtIndexErr, frameworkHandle, "CMVideoFormatDescriptionGetHEVCParameterSetAtIndex", "10.13")
	registerFunc(&_cMVideoFormatDescriptionGetPresentationDimensions, &_cMVideoFormatDescriptionGetPresentationDimensionsErr, frameworkHandle, "CMVideoFormatDescriptionGetPresentationDimensions", "10.7")
	registerFunc(&_cMVideoFormatDescriptionMatchesImageBuffer, &_cMVideoFormatDescriptionMatchesImageBufferErr, frameworkHandle, "CMVideoFormatDescriptionMatchesImageBuffer", "10.7")
}
