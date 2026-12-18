// Code generated from Apple documentation for CoreAudio. DO NOT EDIT.

package coreaudio

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/coreaudiotypes"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/dispatch"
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
		return fmt.Sprintf("CoreAudio: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("CoreAudio: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("CoreAudio: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("CoreAudio: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in CoreAudio, whether or not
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
		return 0, fmt.Errorf("CoreAudio: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the CoreAudio C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the CoreAudio C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the CoreAudio symbol name into fptr, which must be a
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
			err = fmt.Errorf("CoreAudio: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

func ffiBoolToUintptr(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

var _audioConvertHostTimeToNanosSymbol uintptr
var _audioConvertHostTimeToNanosErr error

// TryAudioConvertHostTimeToNanos is like [AudioConvertHostTimeToNanos] but returns an error
// instead of panicking if AudioConvertHostTimeToNanos is unavailable at run time.
func TryAudioConvertHostTimeToNanos(inHostTime uint64) (uint64, error) {
	if _audioConvertHostTimeToNanosSymbol == 0 {
		return 0, symbolCallError("AudioConvertHostTimeToNanos", "10.0", _audioConvertHostTimeToNanosErr)
	}
	_r1 := appleffi.Call1(_audioConvertHostTimeToNanosSymbol, uintptr(inHostTime))
	return uint64(_r1), nil
}

// AudioConvertHostTimeToNanos.
//
// It panics if AudioConvertHostTimeToNanos is unavailable at run time;
// use [TryAudioConvertHostTimeToNanos] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioConvertHostTimeToNanos(_:)
func AudioConvertHostTimeToNanos(inHostTime uint64) uint64 {
	result, callErr := TryAudioConvertHostTimeToNanos(inHostTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioConvertNanosToHostTimeSymbol uintptr
var _audioConvertNanosToHostTimeErr error

// TryAudioConvertNanosToHostTime is like [AudioConvertNanosToHostTime] but returns an error
// instead of panicking if AudioConvertNanosToHostTime is unavailable at run time.
func TryAudioConvertNanosToHostTime(inNanos uint64) (uint64, error) {
	if _audioConvertNanosToHostTimeSymbol == 0 {
		return 0, symbolCallError("AudioConvertNanosToHostTime", "10.0", _audioConvertNanosToHostTimeErr)
	}
	_r1 := appleffi.Call1(_audioConvertNanosToHostTimeSymbol, uintptr(inNanos))
	return uint64(_r1), nil
}

// AudioConvertNanosToHostTime.
//
// It panics if AudioConvertNanosToHostTime is unavailable at run time;
// use [TryAudioConvertNanosToHostTime] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioConvertNanosToHostTime(_:)
func AudioConvertNanosToHostTime(inNanos uint64) uint64 {
	result, callErr := TryAudioConvertNanosToHostTime(inNanos)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceAddIOProc func(inDevice AudioDeviceID, inProc AudioDeviceIOProc, inClientData unsafe.Pointer) int32
var _audioDeviceAddIOProcErr error

// TryAudioDeviceAddIOProc is like [AudioDeviceAddIOProc] but returns an error
// instead of panicking if AudioDeviceAddIOProc is unavailable at run time.
func TryAudioDeviceAddIOProc(inDevice AudioDeviceID, inProc AudioDeviceIOProc, inClientData unsafe.Pointer) (int32, error) {
	if _audioDeviceAddIOProc == nil {
		return 0, symbolCallError("AudioDeviceAddIOProc", "10.0", _audioDeviceAddIOProcErr)
	}
	return _audioDeviceAddIOProc(inDevice, inProc, inClientData), nil
}

// AudioDeviceAddIOProc.
//
// It panics if AudioDeviceAddIOProc is unavailable at run time;
// use [TryAudioDeviceAddIOProc] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceAddIOProc
func AudioDeviceAddIOProc(inDevice AudioDeviceID, inProc AudioDeviceIOProc, inClientData unsafe.Pointer) int32 {
	result, callErr := TryAudioDeviceAddIOProc(inDevice, inProc, inClientData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceAddPropertyListener func(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, inProc AudioDevicePropertyListenerProc, inClientData unsafe.Pointer) int32
var _audioDeviceAddPropertyListenerErr error

// TryAudioDeviceAddPropertyListener is like [AudioDeviceAddPropertyListener] but returns an error
// instead of panicking if AudioDeviceAddPropertyListener is unavailable at run time.
func TryAudioDeviceAddPropertyListener(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, inProc AudioDevicePropertyListenerProc, inClientData unsafe.Pointer) (int32, error) {
	if _audioDeviceAddPropertyListener == nil {
		return 0, symbolCallError("AudioDeviceAddPropertyListener", "10.0", _audioDeviceAddPropertyListenerErr)
	}
	return _audioDeviceAddPropertyListener(inDevice, inChannel, isInput, inPropertyID, inProc, inClientData), nil
}

// AudioDeviceAddPropertyListener.
//
// It panics if AudioDeviceAddPropertyListener is unavailable at run time;
// use [TryAudioDeviceAddPropertyListener] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceAddPropertyListener
func AudioDeviceAddPropertyListener(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, inProc AudioDevicePropertyListenerProc, inClientData unsafe.Pointer) int32 {
	result, callErr := TryAudioDeviceAddPropertyListener(inDevice, inChannel, isInput, inPropertyID, inProc, inClientData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceCreateIOProcID func(inDevice AudioObjectID, inProc AudioDeviceIOProc, inClientData unsafe.Pointer, outIOProcID *AudioDeviceIOProcID) int32
var _audioDeviceCreateIOProcIDErr error

// TryAudioDeviceCreateIOProcID is like [AudioDeviceCreateIOProcID] but returns an error
// instead of panicking if AudioDeviceCreateIOProcID is unavailable at run time.
func TryAudioDeviceCreateIOProcID(inDevice AudioObjectID, inProc AudioDeviceIOProc, inClientData unsafe.Pointer, outIOProcID *AudioDeviceIOProcID) (int32, error) {
	if _audioDeviceCreateIOProcID == nil {
		return 0, symbolCallError("AudioDeviceCreateIOProcID", "10.5", _audioDeviceCreateIOProcIDErr)
	}
	return _audioDeviceCreateIOProcID(inDevice, inProc, inClientData, outIOProcID), nil
}

// AudioDeviceCreateIOProcID.
//
// It panics if AudioDeviceCreateIOProcID is unavailable at run time;
// use [TryAudioDeviceCreateIOProcID] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceCreateIOProcID(_:_:_:_:)
func AudioDeviceCreateIOProcID(inDevice AudioObjectID, inProc AudioDeviceIOProc, inClientData unsafe.Pointer, outIOProcID *AudioDeviceIOProcID) int32 {
	result, callErr := TryAudioDeviceCreateIOProcID(inDevice, inProc, inClientData, outIOProcID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceCreateIOProcIDWithBlock func(outIOProcID *AudioDeviceIOProcID, inDevice AudioObjectID, inDispatchQueue uintptr, inIOBlock unsafe.Pointer) int32
var _audioDeviceCreateIOProcIDWithBlockErr error

// TryAudioDeviceCreateIOProcIDWithBlock is like [AudioDeviceCreateIOProcIDWithBlock] but returns an error
// instead of panicking if AudioDeviceCreateIOProcIDWithBlock is unavailable at run time.
func TryAudioDeviceCreateIOProcIDWithBlock(outIOProcID *AudioDeviceIOProcID, inDevice AudioObjectID, inDispatchQueue dispatch.Queue, inIOBlock AudioDeviceIOBlock) (int32, error) {
	if _audioDeviceCreateIOProcIDWithBlock == nil {
		return 0, symbolCallError("AudioDeviceCreateIOProcIDWithBlock", "10.7", _audioDeviceCreateIOProcIDWithBlockErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 unsafe.Pointer, blockArg1 unsafe.Pointer, blockArg2 unsafe.Pointer, blockArg3 unsafe.Pointer, blockArg4 unsafe.Pointer) {
		inIOBlock((*coreaudiotypes.AudioTimeStamp)(blockArg0), (*coreaudiotypes.AudioBufferList)(blockArg1), (*coreaudiotypes.AudioTimeStamp)(blockArg2), (*coreaudiotypes.AudioBufferList)(blockArg3), (*coreaudiotypes.AudioTimeStamp)(blockArg4))
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _audioDeviceCreateIOProcIDWithBlock(outIOProcID, inDevice, uintptr(inDispatchQueue.Handle()), _block0), nil
}

// AudioDeviceCreateIOProcIDWithBlock.
//
// It panics if AudioDeviceCreateIOProcIDWithBlock is unavailable at run time;
// use [TryAudioDeviceCreateIOProcIDWithBlock] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceCreateIOProcIDWithBlock(_:_:_:_:)
func AudioDeviceCreateIOProcIDWithBlock(outIOProcID *AudioDeviceIOProcID, inDevice AudioObjectID, inDispatchQueue dispatch.Queue, inIOBlock AudioDeviceIOBlock) int32 {
	result, callErr := TryAudioDeviceCreateIOProcIDWithBlock(outIOProcID, inDevice, inDispatchQueue, inIOBlock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceDestroyIOProcID func(inDevice AudioObjectID, inIOProcID AudioDeviceIOProcID) int32
var _audioDeviceDestroyIOProcIDErr error

// TryAudioDeviceDestroyIOProcID is like [AudioDeviceDestroyIOProcID] but returns an error
// instead of panicking if AudioDeviceDestroyIOProcID is unavailable at run time.
func TryAudioDeviceDestroyIOProcID(inDevice AudioObjectID, inIOProcID AudioDeviceIOProcID) (int32, error) {
	if _audioDeviceDestroyIOProcID == nil {
		return 0, symbolCallError("AudioDeviceDestroyIOProcID", "10.5", _audioDeviceDestroyIOProcIDErr)
	}
	return _audioDeviceDestroyIOProcID(inDevice, inIOProcID), nil
}

// AudioDeviceDestroyIOProcID.
//
// It panics if AudioDeviceDestroyIOProcID is unavailable at run time;
// use [TryAudioDeviceDestroyIOProcID] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceDestroyIOProcID(_:_:)
func AudioDeviceDestroyIOProcID(inDevice AudioObjectID, inIOProcID AudioDeviceIOProcID) int32 {
	result, callErr := TryAudioDeviceDestroyIOProcID(inDevice, inIOProcID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceGetCurrentTimeSymbol uintptr
var _audioDeviceGetCurrentTimeErr error

// TryAudioDeviceGetCurrentTime is like [AudioDeviceGetCurrentTime] but returns an error
// instead of panicking if AudioDeviceGetCurrentTime is unavailable at run time.
func TryAudioDeviceGetCurrentTime(inDevice AudioObjectID, outTime *coreaudiotypes.AudioTimeStamp) (int32, error) {
	if _audioDeviceGetCurrentTimeSymbol == 0 {
		return 0, symbolCallError("AudioDeviceGetCurrentTime", "10.0", _audioDeviceGetCurrentTimeErr)
	}
	_r1 := appleffi.Call2(_audioDeviceGetCurrentTimeSymbol, uintptr(inDevice), uintptr(unsafe.Pointer(outTime)))
	return int32(_r1), nil
}

// AudioDeviceGetCurrentTime.
//
// It panics if AudioDeviceGetCurrentTime is unavailable at run time;
// use [TryAudioDeviceGetCurrentTime] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceGetCurrentTime(_:_:)
func AudioDeviceGetCurrentTime(inDevice AudioObjectID, outTime *coreaudiotypes.AudioTimeStamp) int32 {
	result, callErr := TryAudioDeviceGetCurrentTime(inDevice, outTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceGetNearestStartTimeSymbol uintptr
var _audioDeviceGetNearestStartTimeErr error

// TryAudioDeviceGetNearestStartTime is like [AudioDeviceGetNearestStartTime] but returns an error
// instead of panicking if AudioDeviceGetNearestStartTime is unavailable at run time.
func TryAudioDeviceGetNearestStartTime(inDevice AudioObjectID, ioRequestedStartTime *coreaudiotypes.AudioTimeStamp, inFlags uint32) (int32, error) {
	if _audioDeviceGetNearestStartTimeSymbol == 0 {
		return 0, symbolCallError("AudioDeviceGetNearestStartTime", "10.3", _audioDeviceGetNearestStartTimeErr)
	}
	_r1 := appleffi.Call3(_audioDeviceGetNearestStartTimeSymbol, uintptr(inDevice), uintptr(unsafe.Pointer(ioRequestedStartTime)), uintptr(inFlags))
	return int32(_r1), nil
}

// AudioDeviceGetNearestStartTime.
//
// It panics if AudioDeviceGetNearestStartTime is unavailable at run time;
// use [TryAudioDeviceGetNearestStartTime] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceGetNearestStartTime(_:_:_:)
func AudioDeviceGetNearestStartTime(inDevice AudioObjectID, ioRequestedStartTime *coreaudiotypes.AudioTimeStamp, inFlags uint32) int32 {
	result, callErr := TryAudioDeviceGetNearestStartTime(inDevice, ioRequestedStartTime, inFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceGetPropertySymbol uintptr
var _audioDeviceGetPropertyErr error

// TryAudioDeviceGetProperty is like [AudioDeviceGetProperty] but returns an error
// instead of panicking if AudioDeviceGetProperty is unavailable at run time.
func TryAudioDeviceGetProperty(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioDeviceGetPropertySymbol == 0 {
		return 0, symbolCallError("AudioDeviceGetProperty", "10.0", _audioDeviceGetPropertyErr)
	}
	_r1 := appleffi.Call6(_audioDeviceGetPropertySymbol, uintptr(inDevice), uintptr(inChannel), ffiBoolToUintptr(isInput), uintptr(inPropertyID), uintptr(unsafe.Pointer(ioPropertyDataSize)), uintptr(outPropertyData))
	return int32(_r1), nil
}

// AudioDeviceGetProperty.
//
// It panics if AudioDeviceGetProperty is unavailable at run time;
// use [TryAudioDeviceGetProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceGetProperty
func AudioDeviceGetProperty(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioDeviceGetProperty(inDevice, inChannel, isInput, inPropertyID, ioPropertyDataSize, outPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceGetPropertyInfoSymbol uintptr
var _audioDeviceGetPropertyInfoErr error

// TryAudioDeviceGetPropertyInfo is like [AudioDeviceGetPropertyInfo] but returns an error
// instead of panicking if AudioDeviceGetPropertyInfo is unavailable at run time.
func TryAudioDeviceGetPropertyInfo(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, outSize *uint32, outWritable *bool) (int32, error) {
	if _audioDeviceGetPropertyInfoSymbol == 0 {
		return 0, symbolCallError("AudioDeviceGetPropertyInfo", "10.0", _audioDeviceGetPropertyInfoErr)
	}
	_r1 := appleffi.Call6(_audioDeviceGetPropertyInfoSymbol, uintptr(inDevice), uintptr(inChannel), ffiBoolToUintptr(isInput), uintptr(inPropertyID), uintptr(unsafe.Pointer(outSize)), uintptr(unsafe.Pointer(outWritable)))
	return int32(_r1), nil
}

// AudioDeviceGetPropertyInfo.
//
// It panics if AudioDeviceGetPropertyInfo is unavailable at run time;
// use [TryAudioDeviceGetPropertyInfo] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceGetPropertyInfo
func AudioDeviceGetPropertyInfo(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, outSize *uint32, outWritable *bool) int32 {
	result, callErr := TryAudioDeviceGetPropertyInfo(inDevice, inChannel, isInput, inPropertyID, outSize, outWritable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceReadSymbol uintptr
var _audioDeviceReadErr error

// TryAudioDeviceRead is like [AudioDeviceRead] but returns an error
// instead of panicking if AudioDeviceRead is unavailable at run time.
func TryAudioDeviceRead(inDevice AudioDeviceID, inStartTime *coreaudiotypes.AudioTimeStamp, outData *coreaudiotypes.AudioBufferList) (int32, error) {
	if _audioDeviceReadSymbol == 0 {
		return 0, symbolCallError("AudioDeviceRead", "10.1", _audioDeviceReadErr)
	}
	_r1 := appleffi.Call3(_audioDeviceReadSymbol, uintptr(inDevice), uintptr(unsafe.Pointer(inStartTime)), uintptr(unsafe.Pointer(outData)))
	return int32(_r1), nil
}

// AudioDeviceRead.
//
// It panics if AudioDeviceRead is unavailable at run time;
// use [TryAudioDeviceRead] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceRead
func AudioDeviceRead(inDevice AudioDeviceID, inStartTime *coreaudiotypes.AudioTimeStamp, outData *coreaudiotypes.AudioBufferList) int32 {
	result, callErr := TryAudioDeviceRead(inDevice, inStartTime, outData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceRemoveIOProc func(inDevice AudioDeviceID, inProc AudioDeviceIOProc) int32
var _audioDeviceRemoveIOProcErr error

// TryAudioDeviceRemoveIOProc is like [AudioDeviceRemoveIOProc] but returns an error
// instead of panicking if AudioDeviceRemoveIOProc is unavailable at run time.
func TryAudioDeviceRemoveIOProc(inDevice AudioDeviceID, inProc AudioDeviceIOProc) (int32, error) {
	if _audioDeviceRemoveIOProc == nil {
		return 0, symbolCallError("AudioDeviceRemoveIOProc", "10.0", _audioDeviceRemoveIOProcErr)
	}
	return _audioDeviceRemoveIOProc(inDevice, inProc), nil
}

// AudioDeviceRemoveIOProc.
//
// It panics if AudioDeviceRemoveIOProc is unavailable at run time;
// use [TryAudioDeviceRemoveIOProc] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceRemoveIOProc
func AudioDeviceRemoveIOProc(inDevice AudioDeviceID, inProc AudioDeviceIOProc) int32 {
	result, callErr := TryAudioDeviceRemoveIOProc(inDevice, inProc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceRemovePropertyListener func(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, inProc AudioDevicePropertyListenerProc) int32
var _audioDeviceRemovePropertyListenerErr error

// TryAudioDeviceRemovePropertyListener is like [AudioDeviceRemovePropertyListener] but returns an error
// instead of panicking if AudioDeviceRemovePropertyListener is unavailable at run time.
func TryAudioDeviceRemovePropertyListener(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, inProc AudioDevicePropertyListenerProc) (int32, error) {
	if _audioDeviceRemovePropertyListener == nil {
		return 0, symbolCallError("AudioDeviceRemovePropertyListener", "10.0", _audioDeviceRemovePropertyListenerErr)
	}
	return _audioDeviceRemovePropertyListener(inDevice, inChannel, isInput, inPropertyID, inProc), nil
}

// AudioDeviceRemovePropertyListener.
//
// It panics if AudioDeviceRemovePropertyListener is unavailable at run time;
// use [TryAudioDeviceRemovePropertyListener] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceRemovePropertyListener
func AudioDeviceRemovePropertyListener(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, inProc AudioDevicePropertyListenerProc) int32 {
	result, callErr := TryAudioDeviceRemovePropertyListener(inDevice, inChannel, isInput, inPropertyID, inProc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceSetPropertySymbol uintptr
var _audioDeviceSetPropertyErr error

// TryAudioDeviceSetProperty is like [AudioDeviceSetProperty] but returns an error
// instead of panicking if AudioDeviceSetProperty is unavailable at run time.
func TryAudioDeviceSetProperty(inDevice AudioDeviceID, inWhen *coreaudiotypes.AudioTimeStamp, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _audioDeviceSetPropertySymbol == 0 {
		return 0, symbolCallError("AudioDeviceSetProperty", "10.0", _audioDeviceSetPropertyErr)
	}
	_r1 := appleffi.Call7(_audioDeviceSetPropertySymbol, uintptr(inDevice), uintptr(unsafe.Pointer(inWhen)), uintptr(inChannel), ffiBoolToUintptr(isInput), uintptr(inPropertyID), uintptr(inPropertyDataSize), uintptr(inPropertyData))
	return int32(_r1), nil
}

// AudioDeviceSetProperty.
//
// It panics if AudioDeviceSetProperty is unavailable at run time;
// use [TryAudioDeviceSetProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceSetProperty
func AudioDeviceSetProperty(inDevice AudioDeviceID, inWhen *coreaudiotypes.AudioTimeStamp, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioDeviceSetProperty(inDevice, inWhen, inChannel, isInput, inPropertyID, inPropertyDataSize, inPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceStart func(inDevice AudioObjectID, inProcID AudioDeviceIOProcID) int32
var _audioDeviceStartErr error

// TryAudioDeviceStart is like [AudioDeviceStart] but returns an error
// instead of panicking if AudioDeviceStart is unavailable at run time.
func TryAudioDeviceStart(inDevice AudioObjectID, inProcID AudioDeviceIOProcID) (int32, error) {
	if _audioDeviceStart == nil {
		return 0, symbolCallError("AudioDeviceStart", "10.0", _audioDeviceStartErr)
	}
	return _audioDeviceStart(inDevice, inProcID), nil
}

// AudioDeviceStart.
//
// It panics if AudioDeviceStart is unavailable at run time;
// use [TryAudioDeviceStart] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceStart(_:_:)
func AudioDeviceStart(inDevice AudioObjectID, inProcID AudioDeviceIOProcID) int32 {
	result, callErr := TryAudioDeviceStart(inDevice, inProcID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceStartAtTime func(inDevice AudioObjectID, inProcID AudioDeviceIOProcID, ioRequestedStartTime *coreaudiotypes.AudioTimeStamp, inFlags uint32) int32
var _audioDeviceStartAtTimeErr error

// TryAudioDeviceStartAtTime is like [AudioDeviceStartAtTime] but returns an error
// instead of panicking if AudioDeviceStartAtTime is unavailable at run time.
func TryAudioDeviceStartAtTime(inDevice AudioObjectID, inProcID AudioDeviceIOProcID, ioRequestedStartTime *coreaudiotypes.AudioTimeStamp, inFlags uint32) (int32, error) {
	if _audioDeviceStartAtTime == nil {
		return 0, symbolCallError("AudioDeviceStartAtTime", "10.3", _audioDeviceStartAtTimeErr)
	}
	return _audioDeviceStartAtTime(inDevice, inProcID, ioRequestedStartTime, inFlags), nil
}

// AudioDeviceStartAtTime.
//
// It panics if AudioDeviceStartAtTime is unavailable at run time;
// use [TryAudioDeviceStartAtTime] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceStartAtTime(_:_:_:_:)
func AudioDeviceStartAtTime(inDevice AudioObjectID, inProcID AudioDeviceIOProcID, ioRequestedStartTime *coreaudiotypes.AudioTimeStamp, inFlags uint32) int32 {
	result, callErr := TryAudioDeviceStartAtTime(inDevice, inProcID, ioRequestedStartTime, inFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceStop func(inDevice AudioObjectID, inProcID AudioDeviceIOProcID) int32
var _audioDeviceStopErr error

// TryAudioDeviceStop is like [AudioDeviceStop] but returns an error
// instead of panicking if AudioDeviceStop is unavailable at run time.
func TryAudioDeviceStop(inDevice AudioObjectID, inProcID AudioDeviceIOProcID) (int32, error) {
	if _audioDeviceStop == nil {
		return 0, symbolCallError("AudioDeviceStop", "10.0", _audioDeviceStopErr)
	}
	return _audioDeviceStop(inDevice, inProcID), nil
}

// AudioDeviceStop.
//
// It panics if AudioDeviceStop is unavailable at run time;
// use [TryAudioDeviceStop] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceStop(_:_:)
func AudioDeviceStop(inDevice AudioObjectID, inProcID AudioDeviceIOProcID) int32 {
	result, callErr := TryAudioDeviceStop(inDevice, inProcID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceTranslateTimeSymbol uintptr
var _audioDeviceTranslateTimeErr error

// TryAudioDeviceTranslateTime is like [AudioDeviceTranslateTime] but returns an error
// instead of panicking if AudioDeviceTranslateTime is unavailable at run time.
func TryAudioDeviceTranslateTime(inDevice AudioObjectID, inTime *coreaudiotypes.AudioTimeStamp, outTime *coreaudiotypes.AudioTimeStamp) (int32, error) {
	if _audioDeviceTranslateTimeSymbol == 0 {
		return 0, symbolCallError("AudioDeviceTranslateTime", "10.0", _audioDeviceTranslateTimeErr)
	}
	_r1 := appleffi.Call3(_audioDeviceTranslateTimeSymbol, uintptr(inDevice), uintptr(unsafe.Pointer(inTime)), uintptr(unsafe.Pointer(outTime)))
	return int32(_r1), nil
}

// AudioDeviceTranslateTime.
//
// It panics if AudioDeviceTranslateTime is unavailable at run time;
// use [TryAudioDeviceTranslateTime] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceTranslateTime(_:_:_:)
func AudioDeviceTranslateTime(inDevice AudioObjectID, inTime *coreaudiotypes.AudioTimeStamp, outTime *coreaudiotypes.AudioTimeStamp) int32 {
	result, callErr := TryAudioDeviceTranslateTime(inDevice, inTime, outTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDriverPlugInCloseSymbol uintptr
var _audioDriverPlugInCloseErr error

// TryAudioDriverPlugInClose is like [AudioDriverPlugInClose] but returns an error
// instead of panicking if AudioDriverPlugInClose is unavailable at run time.
func TryAudioDriverPlugInClose(inDevice AudioDeviceID) (int32, error) {
	if _audioDriverPlugInCloseSymbol == 0 {
		return 0, symbolCallError("AudioDriverPlugInClose", "", _audioDriverPlugInCloseErr)
	}
	_r1 := appleffi.Call1(_audioDriverPlugInCloseSymbol, uintptr(inDevice))
	return int32(_r1), nil
}

// AudioDriverPlugInClose.
//
// It panics if AudioDriverPlugInClose is unavailable at run time;
// use [TryAudioDriverPlugInClose] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDriverPlugInClose
func AudioDriverPlugInClose(inDevice AudioDeviceID) int32 {
	result, callErr := TryAudioDriverPlugInClose(inDevice)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDriverPlugInDeviceGetPropertySymbol uintptr
var _audioDriverPlugInDeviceGetPropertyErr error

// TryAudioDriverPlugInDeviceGetProperty is like [AudioDriverPlugInDeviceGetProperty] but returns an error
// instead of panicking if AudioDriverPlugInDeviceGetProperty is unavailable at run time.
func TryAudioDriverPlugInDeviceGetProperty(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioDriverPlugInDeviceGetPropertySymbol == 0 {
		return 0, symbolCallError("AudioDriverPlugInDeviceGetProperty", "", _audioDriverPlugInDeviceGetPropertyErr)
	}
	_r1 := appleffi.Call6(_audioDriverPlugInDeviceGetPropertySymbol, uintptr(inDevice), uintptr(inChannel), ffiBoolToUintptr(isInput), uintptr(inPropertyID), uintptr(unsafe.Pointer(ioPropertyDataSize)), uintptr(outPropertyData))
	return int32(_r1), nil
}

// AudioDriverPlugInDeviceGetProperty.
//
// It panics if AudioDriverPlugInDeviceGetProperty is unavailable at run time;
// use [TryAudioDriverPlugInDeviceGetProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDriverPlugInDeviceGetProperty
func AudioDriverPlugInDeviceGetProperty(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioDriverPlugInDeviceGetProperty(inDevice, inChannel, isInput, inPropertyID, ioPropertyDataSize, outPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDriverPlugInDeviceGetPropertyInfoSymbol uintptr
var _audioDriverPlugInDeviceGetPropertyInfoErr error

// TryAudioDriverPlugInDeviceGetPropertyInfo is like [AudioDriverPlugInDeviceGetPropertyInfo] but returns an error
// instead of panicking if AudioDriverPlugInDeviceGetPropertyInfo is unavailable at run time.
func TryAudioDriverPlugInDeviceGetPropertyInfo(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, outSize *uint32, outWritable *bool) (int32, error) {
	if _audioDriverPlugInDeviceGetPropertyInfoSymbol == 0 {
		return 0, symbolCallError("AudioDriverPlugInDeviceGetPropertyInfo", "", _audioDriverPlugInDeviceGetPropertyInfoErr)
	}
	_r1 := appleffi.Call6(_audioDriverPlugInDeviceGetPropertyInfoSymbol, uintptr(inDevice), uintptr(inChannel), ffiBoolToUintptr(isInput), uintptr(inPropertyID), uintptr(unsafe.Pointer(outSize)), uintptr(unsafe.Pointer(outWritable)))
	return int32(_r1), nil
}

// AudioDriverPlugInDeviceGetPropertyInfo.
//
// It panics if AudioDriverPlugInDeviceGetPropertyInfo is unavailable at run time;
// use [TryAudioDriverPlugInDeviceGetPropertyInfo] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDriverPlugInDeviceGetPropertyInfo
func AudioDriverPlugInDeviceGetPropertyInfo(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, outSize *uint32, outWritable *bool) int32 {
	result, callErr := TryAudioDriverPlugInDeviceGetPropertyInfo(inDevice, inChannel, isInput, inPropertyID, outSize, outWritable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDriverPlugInDeviceSetPropertySymbol uintptr
var _audioDriverPlugInDeviceSetPropertyErr error

// TryAudioDriverPlugInDeviceSetProperty is like [AudioDriverPlugInDeviceSetProperty] but returns an error
// instead of panicking if AudioDriverPlugInDeviceSetProperty is unavailable at run time.
func TryAudioDriverPlugInDeviceSetProperty(inDevice AudioDeviceID, inWhen *coreaudiotypes.AudioTimeStamp, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _audioDriverPlugInDeviceSetPropertySymbol == 0 {
		return 0, symbolCallError("AudioDriverPlugInDeviceSetProperty", "", _audioDriverPlugInDeviceSetPropertyErr)
	}
	_r1 := appleffi.Call7(_audioDriverPlugInDeviceSetPropertySymbol, uintptr(inDevice), uintptr(unsafe.Pointer(inWhen)), uintptr(inChannel), ffiBoolToUintptr(isInput), uintptr(inPropertyID), uintptr(inPropertyDataSize), uintptr(inPropertyData))
	return int32(_r1), nil
}

// AudioDriverPlugInDeviceSetProperty.
//
// It panics if AudioDriverPlugInDeviceSetProperty is unavailable at run time;
// use [TryAudioDriverPlugInDeviceSetProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDriverPlugInDeviceSetProperty
func AudioDriverPlugInDeviceSetProperty(inDevice AudioDeviceID, inWhen *coreaudiotypes.AudioTimeStamp, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioDriverPlugInDeviceSetProperty(inDevice, inWhen, inChannel, isInput, inPropertyID, inPropertyDataSize, inPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDriverPlugInOpenSymbol uintptr
var _audioDriverPlugInOpenErr error

// TryAudioDriverPlugInOpen is like [AudioDriverPlugInOpen] but returns an error
// instead of panicking if AudioDriverPlugInOpen is unavailable at run time.
func TryAudioDriverPlugInOpen(inHostInfo *AudioDriverPlugInHostInfo) (int32, error) {
	if _audioDriverPlugInOpenSymbol == 0 {
		return 0, symbolCallError("AudioDriverPlugInOpen", "", _audioDriverPlugInOpenErr)
	}
	_r1 := appleffi.Call1(_audioDriverPlugInOpenSymbol, uintptr(unsafe.Pointer(inHostInfo)))
	return int32(_r1), nil
}

// AudioDriverPlugInOpen.
//
// It panics if AudioDriverPlugInOpen is unavailable at run time;
// use [TryAudioDriverPlugInOpen] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDriverPlugInOpen
func AudioDriverPlugInOpen(inHostInfo *AudioDriverPlugInHostInfo) int32 {
	result, callErr := TryAudioDriverPlugInOpen(inHostInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDriverPlugInStreamGetPropertySymbol uintptr
var _audioDriverPlugInStreamGetPropertyErr error

// TryAudioDriverPlugInStreamGetProperty is like [AudioDriverPlugInStreamGetProperty] but returns an error
// instead of panicking if AudioDriverPlugInStreamGetProperty is unavailable at run time.
func TryAudioDriverPlugInStreamGetProperty(inDevice AudioDeviceID, inIOAudioStream uint32, inChannel uint32, inPropertyID AudioDevicePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioDriverPlugInStreamGetPropertySymbol == 0 {
		return 0, symbolCallError("AudioDriverPlugInStreamGetProperty", "", _audioDriverPlugInStreamGetPropertyErr)
	}
	_r1 := appleffi.Call6(_audioDriverPlugInStreamGetPropertySymbol, uintptr(inDevice), uintptr(inIOAudioStream), uintptr(inChannel), uintptr(inPropertyID), uintptr(unsafe.Pointer(ioPropertyDataSize)), uintptr(outPropertyData))
	return int32(_r1), nil
}

// AudioDriverPlugInStreamGetProperty.
//
// It panics if AudioDriverPlugInStreamGetProperty is unavailable at run time;
// use [TryAudioDriverPlugInStreamGetProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDriverPlugInStreamGetProperty
func AudioDriverPlugInStreamGetProperty(inDevice AudioDeviceID, inIOAudioStream uint32, inChannel uint32, inPropertyID AudioDevicePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioDriverPlugInStreamGetProperty(inDevice, inIOAudioStream, inChannel, inPropertyID, ioPropertyDataSize, outPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDriverPlugInStreamGetPropertyInfoSymbol uintptr
var _audioDriverPlugInStreamGetPropertyInfoErr error

// TryAudioDriverPlugInStreamGetPropertyInfo is like [AudioDriverPlugInStreamGetPropertyInfo] but returns an error
// instead of panicking if AudioDriverPlugInStreamGetPropertyInfo is unavailable at run time.
func TryAudioDriverPlugInStreamGetPropertyInfo(inDevice AudioDeviceID, inIOAudioStream uint32, inChannel uint32, inPropertyID AudioDevicePropertyID, outSize *uint32, outWritable *bool) (int32, error) {
	if _audioDriverPlugInStreamGetPropertyInfoSymbol == 0 {
		return 0, symbolCallError("AudioDriverPlugInStreamGetPropertyInfo", "", _audioDriverPlugInStreamGetPropertyInfoErr)
	}
	_r1 := appleffi.Call6(_audioDriverPlugInStreamGetPropertyInfoSymbol, uintptr(inDevice), uintptr(inIOAudioStream), uintptr(inChannel), uintptr(inPropertyID), uintptr(unsafe.Pointer(outSize)), uintptr(unsafe.Pointer(outWritable)))
	return int32(_r1), nil
}

// AudioDriverPlugInStreamGetPropertyInfo.
//
// It panics if AudioDriverPlugInStreamGetPropertyInfo is unavailable at run time;
// use [TryAudioDriverPlugInStreamGetPropertyInfo] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDriverPlugInStreamGetPropertyInfo
func AudioDriverPlugInStreamGetPropertyInfo(inDevice AudioDeviceID, inIOAudioStream uint32, inChannel uint32, inPropertyID AudioDevicePropertyID, outSize *uint32, outWritable *bool) int32 {
	result, callErr := TryAudioDriverPlugInStreamGetPropertyInfo(inDevice, inIOAudioStream, inChannel, inPropertyID, outSize, outWritable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDriverPlugInStreamSetPropertySymbol uintptr
var _audioDriverPlugInStreamSetPropertyErr error

// TryAudioDriverPlugInStreamSetProperty is like [AudioDriverPlugInStreamSetProperty] but returns an error
// instead of panicking if AudioDriverPlugInStreamSetProperty is unavailable at run time.
func TryAudioDriverPlugInStreamSetProperty(inDevice AudioDeviceID, inIOAudioStream uint32, inWhen *coreaudiotypes.AudioTimeStamp, inChannel uint32, inPropertyID AudioDevicePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _audioDriverPlugInStreamSetPropertySymbol == 0 {
		return 0, symbolCallError("AudioDriverPlugInStreamSetProperty", "", _audioDriverPlugInStreamSetPropertyErr)
	}
	_r1 := appleffi.Call7(_audioDriverPlugInStreamSetPropertySymbol, uintptr(inDevice), uintptr(inIOAudioStream), uintptr(unsafe.Pointer(inWhen)), uintptr(inChannel), uintptr(inPropertyID), uintptr(inPropertyDataSize), uintptr(inPropertyData))
	return int32(_r1), nil
}

// AudioDriverPlugInStreamSetProperty.
//
// It panics if AudioDriverPlugInStreamSetProperty is unavailable at run time;
// use [TryAudioDriverPlugInStreamSetProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDriverPlugInStreamSetProperty
func AudioDriverPlugInStreamSetProperty(inDevice AudioDeviceID, inIOAudioStream uint32, inWhen *coreaudiotypes.AudioTimeStamp, inChannel uint32, inPropertyID AudioDevicePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioDriverPlugInStreamSetProperty(inDevice, inIOAudioStream, inWhen, inChannel, inPropertyID, inPropertyDataSize, inPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioGetCurrentHostTimeSymbol uintptr
var _audioGetCurrentHostTimeErr error

// TryAudioGetCurrentHostTime is like [AudioGetCurrentHostTime] but returns an error
// instead of panicking if AudioGetCurrentHostTime is unavailable at run time.
func TryAudioGetCurrentHostTime() (uint64, error) {
	if _audioGetCurrentHostTimeSymbol == 0 {
		return 0, symbolCallError("AudioGetCurrentHostTime", "10.0", _audioGetCurrentHostTimeErr)
	}
	_r1 := appleffi.Call0(_audioGetCurrentHostTimeSymbol)
	return uint64(_r1), nil
}

// AudioGetCurrentHostTime.
//
// It panics if AudioGetCurrentHostTime is unavailable at run time;
// use [TryAudioGetCurrentHostTime] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioGetCurrentHostTime()
func AudioGetCurrentHostTime() uint64 {
	result, callErr := TryAudioGetCurrentHostTime()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioGetHostClockFrequencySymbol uintptr
var _audioGetHostClockFrequencyErr error

// TryAudioGetHostClockFrequency is like [AudioGetHostClockFrequency] but returns an error
// instead of panicking if AudioGetHostClockFrequency is unavailable at run time.
func TryAudioGetHostClockFrequency() (float64, error) {
	if _audioGetHostClockFrequencySymbol == 0 {
		return 0.0, symbolCallError("AudioGetHostClockFrequency", "10.0", _audioGetHostClockFrequencyErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_, _rf1 := appleffi.CallFloat(_audioGetHostClockFrequencySymbol, 0, &_args, 0)
	return math.Float64frombits(uint64(_rf1)), nil
}

// AudioGetHostClockFrequency.
//
// It panics if AudioGetHostClockFrequency is unavailable at run time;
// use [TryAudioGetHostClockFrequency] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioGetHostClockFrequency()
func AudioGetHostClockFrequency() float64 {
	result, callErr := TryAudioGetHostClockFrequency()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioGetHostClockMinimumTimeDeltaSymbol uintptr
var _audioGetHostClockMinimumTimeDeltaErr error

// TryAudioGetHostClockMinimumTimeDelta is like [AudioGetHostClockMinimumTimeDelta] but returns an error
// instead of panicking if AudioGetHostClockMinimumTimeDelta is unavailable at run time.
func TryAudioGetHostClockMinimumTimeDelta() (uint32, error) {
	if _audioGetHostClockMinimumTimeDeltaSymbol == 0 {
		return 0, symbolCallError("AudioGetHostClockMinimumTimeDelta", "10.0", _audioGetHostClockMinimumTimeDeltaErr)
	}
	_r1 := appleffi.Call0(_audioGetHostClockMinimumTimeDeltaSymbol)
	return uint32(_r1), nil
}

// AudioGetHostClockMinimumTimeDelta.
//
// It panics if AudioGetHostClockMinimumTimeDelta is unavailable at run time;
// use [TryAudioGetHostClockMinimumTimeDelta] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioGetHostClockMinimumTimeDelta()
func AudioGetHostClockMinimumTimeDelta() uint32 {
	result, callErr := TryAudioGetHostClockMinimumTimeDelta()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareAddPropertyListener func(inPropertyID AudioHardwarePropertyID, inProc AudioHardwarePropertyListenerProc, inClientData unsafe.Pointer) int32
var _audioHardwareAddPropertyListenerErr error

// TryAudioHardwareAddPropertyListener is like [AudioHardwareAddPropertyListener] but returns an error
// instead of panicking if AudioHardwareAddPropertyListener is unavailable at run time.
func TryAudioHardwareAddPropertyListener(inPropertyID AudioHardwarePropertyID, inProc AudioHardwarePropertyListenerProc, inClientData unsafe.Pointer) (int32, error) {
	if _audioHardwareAddPropertyListener == nil {
		return 0, symbolCallError("AudioHardwareAddPropertyListener", "10.0", _audioHardwareAddPropertyListenerErr)
	}
	return _audioHardwareAddPropertyListener(inPropertyID, inProc, inClientData), nil
}

// AudioHardwareAddPropertyListener.
//
// It panics if AudioHardwareAddPropertyListener is unavailable at run time;
// use [TryAudioHardwareAddPropertyListener] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioHardwareAddPropertyListener
func AudioHardwareAddPropertyListener(inPropertyID AudioHardwarePropertyID, inProc AudioHardwarePropertyListenerProc, inClientData unsafe.Pointer) int32 {
	result, callErr := TryAudioHardwareAddPropertyListener(inPropertyID, inProc, inClientData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareAddRunLoopSourceSymbol uintptr
var _audioHardwareAddRunLoopSourceErr error

// TryAudioHardwareAddRunLoopSource is like [AudioHardwareAddRunLoopSource] but returns an error
// instead of panicking if AudioHardwareAddRunLoopSource is unavailable at run time.
func TryAudioHardwareAddRunLoopSource(inRunLoopSource corefoundation.CFRunLoopSourceRef) (int32, error) {
	if _audioHardwareAddRunLoopSourceSymbol == 0 {
		return 0, symbolCallError("AudioHardwareAddRunLoopSource", "10.3", _audioHardwareAddRunLoopSourceErr)
	}
	_r1 := appleffi.Call1(_audioHardwareAddRunLoopSourceSymbol, uintptr(inRunLoopSource))
	return int32(_r1), nil
}

// AudioHardwareAddRunLoopSource.
//
// It panics if AudioHardwareAddRunLoopSource is unavailable at run time;
// use [TryAudioHardwareAddRunLoopSource] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioHardwareAddRunLoopSource
func AudioHardwareAddRunLoopSource(inRunLoopSource corefoundation.CFRunLoopSourceRef) int32 {
	result, callErr := TryAudioHardwareAddRunLoopSource(inRunLoopSource)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareCreateAggregateDeviceSymbol uintptr
var _audioHardwareCreateAggregateDeviceErr error

// TryAudioHardwareCreateAggregateDevice is like [AudioHardwareCreateAggregateDevice] but returns an error
// instead of panicking if AudioHardwareCreateAggregateDevice is unavailable at run time.
func TryAudioHardwareCreateAggregateDevice(inDescription corefoundation.CFDictionaryRef, outDeviceID *AudioObjectID) (int32, error) {
	if _audioHardwareCreateAggregateDeviceSymbol == 0 {
		return 0, symbolCallError("AudioHardwareCreateAggregateDevice", "10.9", _audioHardwareCreateAggregateDeviceErr)
	}
	_r1 := appleffi.Call2(_audioHardwareCreateAggregateDeviceSymbol, uintptr(inDescription), uintptr(unsafe.Pointer(outDeviceID)))
	return int32(_r1), nil
}

// AudioHardwareCreateAggregateDevice.
//
// It panics if AudioHardwareCreateAggregateDevice is unavailable at run time;
// use [TryAudioHardwareCreateAggregateDevice] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioHardwareCreateAggregateDevice(_:_:)
func AudioHardwareCreateAggregateDevice(inDescription corefoundation.CFDictionaryRef, outDeviceID *AudioObjectID) int32 {
	result, callErr := TryAudioHardwareCreateAggregateDevice(inDescription, outDeviceID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareCreateProcessTap func(inDescription CATapDescription, outTapID *AudioObjectID) int32
var _audioHardwareCreateProcessTapErr error

// TryAudioHardwareCreateProcessTap is like [AudioHardwareCreateProcessTap] but returns an error
// instead of panicking if AudioHardwareCreateProcessTap is unavailable at run time.
func TryAudioHardwareCreateProcessTap(inDescription CATapDescription, outTapID *AudioObjectID) (int32, error) {
	if _audioHardwareCreateProcessTap == nil {
		return 0, symbolCallError("AudioHardwareCreateProcessTap", "14.2", _audioHardwareCreateProcessTapErr)
	}
	return _audioHardwareCreateProcessTap(inDescription, outTapID), nil
}

// AudioHardwareCreateProcessTap.
//
// It panics if AudioHardwareCreateProcessTap is unavailable at run time;
// use [TryAudioHardwareCreateProcessTap] to get an error instead.
//
// Introduced in macOS 14.2.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioHardwareCreateProcessTap(_:_:)
func AudioHardwareCreateProcessTap(inDescription CATapDescription, outTapID *AudioObjectID) int32 {
	result, callErr := TryAudioHardwareCreateProcessTap(inDescription, outTapID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareDestroyAggregateDeviceSymbol uintptr
var _audioHardwareDestroyAggregateDeviceErr error

// TryAudioHardwareDestroyAggregateDevice is like [AudioHardwareDestroyAggregateDevice] but returns an error
// instead of panicking if AudioHardwareDestroyAggregateDevice is unavailable at run time.
func TryAudioHardwareDestroyAggregateDevice(inDeviceID AudioObjectID) (int32, error) {
	if _audioHardwareDestroyAggregateDeviceSymbol == 0 {
		return 0, symbolCallError("AudioHardwareDestroyAggregateDevice", "10.9", _audioHardwareDestroyAggregateDeviceErr)
	}
	_r1 := appleffi.Call1(_audioHardwareDestroyAggregateDeviceSymbol, uintptr(inDeviceID))
	return int32(_r1), nil
}

// AudioHardwareDestroyAggregateDevice.
//
// It panics if AudioHardwareDestroyAggregateDevice is unavailable at run time;
// use [TryAudioHardwareDestroyAggregateDevice] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioHardwareDestroyAggregateDevice(_:)
func AudioHardwareDestroyAggregateDevice(inDeviceID AudioObjectID) int32 {
	result, callErr := TryAudioHardwareDestroyAggregateDevice(inDeviceID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareDestroyProcessTapSymbol uintptr
var _audioHardwareDestroyProcessTapErr error

// TryAudioHardwareDestroyProcessTap is like [AudioHardwareDestroyProcessTap] but returns an error
// instead of panicking if AudioHardwareDestroyProcessTap is unavailable at run time.
func TryAudioHardwareDestroyProcessTap(inTapID AudioObjectID) (int32, error) {
	if _audioHardwareDestroyProcessTapSymbol == 0 {
		return 0, symbolCallError("AudioHardwareDestroyProcessTap", "14.2", _audioHardwareDestroyProcessTapErr)
	}
	_r1 := appleffi.Call1(_audioHardwareDestroyProcessTapSymbol, uintptr(inTapID))
	return int32(_r1), nil
}

// AudioHardwareDestroyProcessTap.
//
// It panics if AudioHardwareDestroyProcessTap is unavailable at run time;
// use [TryAudioHardwareDestroyProcessTap] to get an error instead.
//
// Introduced in macOS 14.2.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioHardwareDestroyProcessTap(_:)
func AudioHardwareDestroyProcessTap(inTapID AudioObjectID) int32 {
	result, callErr := TryAudioHardwareDestroyProcessTap(inTapID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareGetPropertySymbol uintptr
var _audioHardwareGetPropertyErr error

// TryAudioHardwareGetProperty is like [AudioHardwareGetProperty] but returns an error
// instead of panicking if AudioHardwareGetProperty is unavailable at run time.
func TryAudioHardwareGetProperty(inPropertyID AudioHardwarePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioHardwareGetPropertySymbol == 0 {
		return 0, symbolCallError("AudioHardwareGetProperty", "10.0", _audioHardwareGetPropertyErr)
	}
	_r1 := appleffi.Call3(_audioHardwareGetPropertySymbol, uintptr(inPropertyID), uintptr(unsafe.Pointer(ioPropertyDataSize)), uintptr(outPropertyData))
	return int32(_r1), nil
}

// AudioHardwareGetProperty.
//
// It panics if AudioHardwareGetProperty is unavailable at run time;
// use [TryAudioHardwareGetProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioHardwareGetProperty
func AudioHardwareGetProperty(inPropertyID AudioHardwarePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioHardwareGetProperty(inPropertyID, ioPropertyDataSize, outPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareGetPropertyInfoSymbol uintptr
var _audioHardwareGetPropertyInfoErr error

// TryAudioHardwareGetPropertyInfo is like [AudioHardwareGetPropertyInfo] but returns an error
// instead of panicking if AudioHardwareGetPropertyInfo is unavailable at run time.
func TryAudioHardwareGetPropertyInfo(inPropertyID AudioHardwarePropertyID, outSize *uint32, outWritable *bool) (int32, error) {
	if _audioHardwareGetPropertyInfoSymbol == 0 {
		return 0, symbolCallError("AudioHardwareGetPropertyInfo", "10.0", _audioHardwareGetPropertyInfoErr)
	}
	_r1 := appleffi.Call3(_audioHardwareGetPropertyInfoSymbol, uintptr(inPropertyID), uintptr(unsafe.Pointer(outSize)), uintptr(unsafe.Pointer(outWritable)))
	return int32(_r1), nil
}

// AudioHardwareGetPropertyInfo.
//
// It panics if AudioHardwareGetPropertyInfo is unavailable at run time;
// use [TryAudioHardwareGetPropertyInfo] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioHardwareGetPropertyInfo
func AudioHardwareGetPropertyInfo(inPropertyID AudioHardwarePropertyID, outSize *uint32, outWritable *bool) int32 {
	result, callErr := TryAudioHardwareGetPropertyInfo(inPropertyID, outSize, outWritable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareRemovePropertyListener func(inPropertyID AudioHardwarePropertyID, inProc AudioHardwarePropertyListenerProc) int32
var _audioHardwareRemovePropertyListenerErr error

// TryAudioHardwareRemovePropertyListener is like [AudioHardwareRemovePropertyListener] but returns an error
// instead of panicking if AudioHardwareRemovePropertyListener is unavailable at run time.
func TryAudioHardwareRemovePropertyListener(inPropertyID AudioHardwarePropertyID, inProc AudioHardwarePropertyListenerProc) (int32, error) {
	if _audioHardwareRemovePropertyListener == nil {
		return 0, symbolCallError("AudioHardwareRemovePropertyListener", "10.0", _audioHardwareRemovePropertyListenerErr)
	}
	return _audioHardwareRemovePropertyListener(inPropertyID, inProc), nil
}

// AudioHardwareRemovePropertyListener.
//
// It panics if AudioHardwareRemovePropertyListener is unavailable at run time;
// use [TryAudioHardwareRemovePropertyListener] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioHardwareRemovePropertyListener
func AudioHardwareRemovePropertyListener(inPropertyID AudioHardwarePropertyID, inProc AudioHardwarePropertyListenerProc) int32 {
	result, callErr := TryAudioHardwareRemovePropertyListener(inPropertyID, inProc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareRemoveRunLoopSourceSymbol uintptr
var _audioHardwareRemoveRunLoopSourceErr error

// TryAudioHardwareRemoveRunLoopSource is like [AudioHardwareRemoveRunLoopSource] but returns an error
// instead of panicking if AudioHardwareRemoveRunLoopSource is unavailable at run time.
func TryAudioHardwareRemoveRunLoopSource(inRunLoopSource corefoundation.CFRunLoopSourceRef) (int32, error) {
	if _audioHardwareRemoveRunLoopSourceSymbol == 0 {
		return 0, symbolCallError("AudioHardwareRemoveRunLoopSource", "10.3", _audioHardwareRemoveRunLoopSourceErr)
	}
	_r1 := appleffi.Call1(_audioHardwareRemoveRunLoopSourceSymbol, uintptr(inRunLoopSource))
	return int32(_r1), nil
}

// AudioHardwareRemoveRunLoopSource.
//
// It panics if AudioHardwareRemoveRunLoopSource is unavailable at run time;
// use [TryAudioHardwareRemoveRunLoopSource] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioHardwareRemoveRunLoopSource
func AudioHardwareRemoveRunLoopSource(inRunLoopSource corefoundation.CFRunLoopSourceRef) int32 {
	result, callErr := TryAudioHardwareRemoveRunLoopSource(inRunLoopSource)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareSetPropertySymbol uintptr
var _audioHardwareSetPropertyErr error

// TryAudioHardwareSetProperty is like [AudioHardwareSetProperty] but returns an error
// instead of panicking if AudioHardwareSetProperty is unavailable at run time.
func TryAudioHardwareSetProperty(inPropertyID AudioHardwarePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _audioHardwareSetPropertySymbol == 0 {
		return 0, symbolCallError("AudioHardwareSetProperty", "10.0", _audioHardwareSetPropertyErr)
	}
	_r1 := appleffi.Call3(_audioHardwareSetPropertySymbol, uintptr(inPropertyID), uintptr(inPropertyDataSize), uintptr(inPropertyData))
	return int32(_r1), nil
}

// AudioHardwareSetProperty.
//
// It panics if AudioHardwareSetProperty is unavailable at run time;
// use [TryAudioHardwareSetProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioHardwareSetProperty
func AudioHardwareSetProperty(inPropertyID AudioHardwarePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioHardwareSetProperty(inPropertyID, inPropertyDataSize, inPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareUnloadSymbol uintptr
var _audioHardwareUnloadErr error

// TryAudioHardwareUnload is like [AudioHardwareUnload] but returns an error
// instead of panicking if AudioHardwareUnload is unavailable at run time.
func TryAudioHardwareUnload() (int32, error) {
	if _audioHardwareUnloadSymbol == 0 {
		return 0, symbolCallError("AudioHardwareUnload", "10.1", _audioHardwareUnloadErr)
	}
	_r1 := appleffi.Call0(_audioHardwareUnloadSymbol)
	return int32(_r1), nil
}

// AudioHardwareUnload.
//
// It panics if AudioHardwareUnload is unavailable at run time;
// use [TryAudioHardwareUnload] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioHardwareUnload()
func AudioHardwareUnload() int32 {
	result, callErr := TryAudioHardwareUnload()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioObjectAddPropertyListener func(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inListener AudioObjectPropertyListenerProc, inClientData unsafe.Pointer) int32
var _audioObjectAddPropertyListenerErr error

// TryAudioObjectAddPropertyListener is like [AudioObjectAddPropertyListener] but returns an error
// instead of panicking if AudioObjectAddPropertyListener is unavailable at run time.
func TryAudioObjectAddPropertyListener(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inListener AudioObjectPropertyListenerProc, inClientData unsafe.Pointer) (int32, error) {
	if _audioObjectAddPropertyListener == nil {
		return 0, symbolCallError("AudioObjectAddPropertyListener", "10.4", _audioObjectAddPropertyListenerErr)
	}
	return _audioObjectAddPropertyListener(inObjectID, inAddress, inListener, inClientData), nil
}

// AudioObjectAddPropertyListener.
//
// It panics if AudioObjectAddPropertyListener is unavailable at run time;
// use [TryAudioObjectAddPropertyListener] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioObjectAddPropertyListener(_:_:_:_:)
func AudioObjectAddPropertyListener(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inListener AudioObjectPropertyListenerProc, inClientData unsafe.Pointer) int32 {
	result, callErr := TryAudioObjectAddPropertyListener(inObjectID, inAddress, inListener, inClientData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioObjectAddPropertyListenerBlock func(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inDispatchQueue uintptr, inListener unsafe.Pointer) int32
var _audioObjectAddPropertyListenerBlockErr error

// TryAudioObjectAddPropertyListenerBlock is like [AudioObjectAddPropertyListenerBlock] but returns an error
// instead of panicking if AudioObjectAddPropertyListenerBlock is unavailable at run time.
func TryAudioObjectAddPropertyListenerBlock(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inDispatchQueue dispatch.Queue, inListener AudioObjectPropertyListenerBlock) (int32, error) {
	if _audioObjectAddPropertyListenerBlock == nil {
		return 0, symbolCallError("AudioObjectAddPropertyListenerBlock", "10.7", _audioObjectAddPropertyListenerBlockErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 uint32, blockArg1 *AudioObjectPropertyAddress) {
		inListener(blockArg0, blockArg1)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _audioObjectAddPropertyListenerBlock(inObjectID, inAddress, uintptr(inDispatchQueue.Handle()), _block0), nil
}

// AudioObjectAddPropertyListenerBlock.
//
// It panics if AudioObjectAddPropertyListenerBlock is unavailable at run time;
// use [TryAudioObjectAddPropertyListenerBlock] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioObjectAddPropertyListenerBlock(_:_:_:_:)
func AudioObjectAddPropertyListenerBlock(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inDispatchQueue dispatch.Queue, inListener AudioObjectPropertyListenerBlock) int32 {
	result, callErr := TryAudioObjectAddPropertyListenerBlock(inObjectID, inAddress, inDispatchQueue, inListener)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioObjectGetPropertyDataSymbol uintptr
var _audioObjectGetPropertyDataErr error

// TryAudioObjectGetPropertyData is like [AudioObjectGetPropertyData] but returns an error
// instead of panicking if AudioObjectGetPropertyData is unavailable at run time.
func TryAudioObjectGetPropertyData(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, ioDataSize *uint32, outData unsafe.Pointer) (int32, error) {
	if _audioObjectGetPropertyDataSymbol == 0 {
		return 0, symbolCallError("AudioObjectGetPropertyData", "10.4", _audioObjectGetPropertyDataErr)
	}
	_r1 := appleffi.Call6(_audioObjectGetPropertyDataSymbol, uintptr(inObjectID), uintptr(unsafe.Pointer(inAddress)), uintptr(inQualifierDataSize), uintptr(inQualifierData), uintptr(unsafe.Pointer(ioDataSize)), uintptr(outData))
	return int32(_r1), nil
}

// AudioObjectGetPropertyData.
//
// It panics if AudioObjectGetPropertyData is unavailable at run time;
// use [TryAudioObjectGetPropertyData] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioObjectGetPropertyData(_:_:_:_:_:_:)
func AudioObjectGetPropertyData(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, ioDataSize *uint32, outData unsafe.Pointer) int32 {
	result, callErr := TryAudioObjectGetPropertyData(inObjectID, inAddress, inQualifierDataSize, inQualifierData, ioDataSize, outData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioObjectGetPropertyDataSizeSymbol uintptr
var _audioObjectGetPropertyDataSizeErr error

// TryAudioObjectGetPropertyDataSize is like [AudioObjectGetPropertyDataSize] but returns an error
// instead of panicking if AudioObjectGetPropertyDataSize is unavailable at run time.
func TryAudioObjectGetPropertyDataSize(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, outDataSize *uint32) (int32, error) {
	if _audioObjectGetPropertyDataSizeSymbol == 0 {
		return 0, symbolCallError("AudioObjectGetPropertyDataSize", "10.4", _audioObjectGetPropertyDataSizeErr)
	}
	_r1 := appleffi.Call5(_audioObjectGetPropertyDataSizeSymbol, uintptr(inObjectID), uintptr(unsafe.Pointer(inAddress)), uintptr(inQualifierDataSize), uintptr(inQualifierData), uintptr(unsafe.Pointer(outDataSize)))
	return int32(_r1), nil
}

// AudioObjectGetPropertyDataSize.
//
// It panics if AudioObjectGetPropertyDataSize is unavailable at run time;
// use [TryAudioObjectGetPropertyDataSize] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioObjectGetPropertyDataSize(_:_:_:_:_:)
func AudioObjectGetPropertyDataSize(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, outDataSize *uint32) int32 {
	result, callErr := TryAudioObjectGetPropertyDataSize(inObjectID, inAddress, inQualifierDataSize, inQualifierData, outDataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioObjectHasPropertySymbol uintptr
var _audioObjectHasPropertyErr error

// TryAudioObjectHasProperty is like [AudioObjectHasProperty] but returns an error
// instead of panicking if AudioObjectHasProperty is unavailable at run time.
func TryAudioObjectHasProperty(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress) (bool, error) {
	if _audioObjectHasPropertySymbol == 0 {
		return false, symbolCallError("AudioObjectHasProperty", "10.4", _audioObjectHasPropertyErr)
	}
	_r1 := appleffi.Call2(_audioObjectHasPropertySymbol, uintptr(inObjectID), uintptr(unsafe.Pointer(inAddress)))
	return byte(_r1) != 0, nil
}

// AudioObjectHasProperty.
//
// It panics if AudioObjectHasProperty is unavailable at run time;
// use [TryAudioObjectHasProperty] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioObjectHasProperty(_:_:)
func AudioObjectHasProperty(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress) bool {
	result, callErr := TryAudioObjectHasProperty(inObjectID, inAddress)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioObjectIsPropertySettableSymbol uintptr
var _audioObjectIsPropertySettableErr error

// TryAudioObjectIsPropertySettable is like [AudioObjectIsPropertySettable] but returns an error
// instead of panicking if AudioObjectIsPropertySettable is unavailable at run time.
func TryAudioObjectIsPropertySettable(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, outIsSettable *bool) (int32, error) {
	if _audioObjectIsPropertySettableSymbol == 0 {
		return 0, symbolCallError("AudioObjectIsPropertySettable", "10.4", _audioObjectIsPropertySettableErr)
	}
	_r1 := appleffi.Call3(_audioObjectIsPropertySettableSymbol, uintptr(inObjectID), uintptr(unsafe.Pointer(inAddress)), uintptr(unsafe.Pointer(outIsSettable)))
	return int32(_r1), nil
}

// AudioObjectIsPropertySettable.
//
// It panics if AudioObjectIsPropertySettable is unavailable at run time;
// use [TryAudioObjectIsPropertySettable] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioObjectIsPropertySettable(_:_:_:)
func AudioObjectIsPropertySettable(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, outIsSettable *bool) int32 {
	result, callErr := TryAudioObjectIsPropertySettable(inObjectID, inAddress, outIsSettable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioObjectRemovePropertyListener func(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inListener AudioObjectPropertyListenerProc, inClientData unsafe.Pointer) int32
var _audioObjectRemovePropertyListenerErr error

// TryAudioObjectRemovePropertyListener is like [AudioObjectRemovePropertyListener] but returns an error
// instead of panicking if AudioObjectRemovePropertyListener is unavailable at run time.
func TryAudioObjectRemovePropertyListener(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inListener AudioObjectPropertyListenerProc, inClientData unsafe.Pointer) (int32, error) {
	if _audioObjectRemovePropertyListener == nil {
		return 0, symbolCallError("AudioObjectRemovePropertyListener", "10.4", _audioObjectRemovePropertyListenerErr)
	}
	return _audioObjectRemovePropertyListener(inObjectID, inAddress, inListener, inClientData), nil
}

// AudioObjectRemovePropertyListener.
//
// It panics if AudioObjectRemovePropertyListener is unavailable at run time;
// use [TryAudioObjectRemovePropertyListener] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioObjectRemovePropertyListener(_:_:_:_:)
func AudioObjectRemovePropertyListener(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inListener AudioObjectPropertyListenerProc, inClientData unsafe.Pointer) int32 {
	result, callErr := TryAudioObjectRemovePropertyListener(inObjectID, inAddress, inListener, inClientData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioObjectRemovePropertyListenerBlock func(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inDispatchQueue uintptr, inListener unsafe.Pointer) int32
var _audioObjectRemovePropertyListenerBlockErr error

// TryAudioObjectRemovePropertyListenerBlock is like [AudioObjectRemovePropertyListenerBlock] but returns an error
// instead of panicking if AudioObjectRemovePropertyListenerBlock is unavailable at run time.
func TryAudioObjectRemovePropertyListenerBlock(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inDispatchQueue dispatch.Queue, inListener AudioObjectPropertyListenerBlock) (int32, error) {
	if _audioObjectRemovePropertyListenerBlock == nil {
		return 0, symbolCallError("AudioObjectRemovePropertyListenerBlock", "10.7", _audioObjectRemovePropertyListenerBlockErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 uint32, blockArg1 *AudioObjectPropertyAddress) {
		inListener(blockArg0, blockArg1)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _audioObjectRemovePropertyListenerBlock(inObjectID, inAddress, uintptr(inDispatchQueue.Handle()), _block0), nil
}

// AudioObjectRemovePropertyListenerBlock.
//
// It panics if AudioObjectRemovePropertyListenerBlock is unavailable at run time;
// use [TryAudioObjectRemovePropertyListenerBlock] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioObjectRemovePropertyListenerBlock(_:_:_:_:)
func AudioObjectRemovePropertyListenerBlock(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inDispatchQueue dispatch.Queue, inListener AudioObjectPropertyListenerBlock) int32 {
	result, callErr := TryAudioObjectRemovePropertyListenerBlock(inObjectID, inAddress, inDispatchQueue, inListener)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioObjectSetPropertyDataSymbol uintptr
var _audioObjectSetPropertyDataErr error

// TryAudioObjectSetPropertyData is like [AudioObjectSetPropertyData] but returns an error
// instead of panicking if AudioObjectSetPropertyData is unavailable at run time.
func TryAudioObjectSetPropertyData(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, inDataSize uint32, inData unsafe.Pointer) (int32, error) {
	if _audioObjectSetPropertyDataSymbol == 0 {
		return 0, symbolCallError("AudioObjectSetPropertyData", "10.4", _audioObjectSetPropertyDataErr)
	}
	_r1 := appleffi.Call6(_audioObjectSetPropertyDataSymbol, uintptr(inObjectID), uintptr(unsafe.Pointer(inAddress)), uintptr(inQualifierDataSize), uintptr(inQualifierData), uintptr(inDataSize), uintptr(inData))
	return int32(_r1), nil
}

// AudioObjectSetPropertyData.
//
// It panics if AudioObjectSetPropertyData is unavailable at run time;
// use [TryAudioObjectSetPropertyData] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioObjectSetPropertyData(_:_:_:_:_:_:)
func AudioObjectSetPropertyData(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, inDataSize uint32, inData unsafe.Pointer) int32 {
	result, callErr := TryAudioObjectSetPropertyData(inObjectID, inAddress, inQualifierDataSize, inQualifierData, inDataSize, inData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioObjectShowSymbol uintptr
var _audioObjectShowErr error

// TryAudioObjectShow is like [AudioObjectShow] but returns an error
// instead of panicking if AudioObjectShow is unavailable at run time.
func TryAudioObjectShow(inObjectID AudioObjectID) error {
	if _audioObjectShowSymbol == 0 {
		return symbolCallError("AudioObjectShow", "10.4", _audioObjectShowErr)
	}
	appleffi.Call1(_audioObjectShowSymbol, uintptr(inObjectID))
	return nil
}

// AudioObjectShow.
//
// It panics if AudioObjectShow is unavailable at run time;
// use [TryAudioObjectShow] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioObjectShow(_:)
func AudioObjectShow(inObjectID AudioObjectID) {
	if callErr := TryAudioObjectShow(inObjectID); callErr != nil {
		panic(callErr)
	}
}

var _audioStreamAddPropertyListener func(inStream AudioStreamID, inChannel uint32, inPropertyID AudioDevicePropertyID, inProc AudioStreamPropertyListenerProc, inClientData unsafe.Pointer) int32
var _audioStreamAddPropertyListenerErr error

// TryAudioStreamAddPropertyListener is like [AudioStreamAddPropertyListener] but returns an error
// instead of panicking if AudioStreamAddPropertyListener is unavailable at run time.
func TryAudioStreamAddPropertyListener(inStream AudioStreamID, inChannel uint32, inPropertyID AudioDevicePropertyID, inProc AudioStreamPropertyListenerProc, inClientData unsafe.Pointer) (int32, error) {
	if _audioStreamAddPropertyListener == nil {
		return 0, symbolCallError("AudioStreamAddPropertyListener", "10.1", _audioStreamAddPropertyListenerErr)
	}
	return _audioStreamAddPropertyListener(inStream, inChannel, inPropertyID, inProc, inClientData), nil
}

// AudioStreamAddPropertyListener.
//
// It panics if AudioStreamAddPropertyListener is unavailable at run time;
// use [TryAudioStreamAddPropertyListener] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioStreamAddPropertyListener
func AudioStreamAddPropertyListener(inStream AudioStreamID, inChannel uint32, inPropertyID AudioDevicePropertyID, inProc AudioStreamPropertyListenerProc, inClientData unsafe.Pointer) int32 {
	result, callErr := TryAudioStreamAddPropertyListener(inStream, inChannel, inPropertyID, inProc, inClientData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioStreamGetPropertySymbol uintptr
var _audioStreamGetPropertyErr error

// TryAudioStreamGetProperty is like [AudioStreamGetProperty] but returns an error
// instead of panicking if AudioStreamGetProperty is unavailable at run time.
func TryAudioStreamGetProperty(inStream AudioStreamID, inChannel uint32, inPropertyID AudioDevicePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioStreamGetPropertySymbol == 0 {
		return 0, symbolCallError("AudioStreamGetProperty", "10.1", _audioStreamGetPropertyErr)
	}
	_r1 := appleffi.Call5(_audioStreamGetPropertySymbol, uintptr(inStream), uintptr(inChannel), uintptr(inPropertyID), uintptr(unsafe.Pointer(ioPropertyDataSize)), uintptr(outPropertyData))
	return int32(_r1), nil
}

// AudioStreamGetProperty.
//
// It panics if AudioStreamGetProperty is unavailable at run time;
// use [TryAudioStreamGetProperty] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioStreamGetProperty
func AudioStreamGetProperty(inStream AudioStreamID, inChannel uint32, inPropertyID AudioDevicePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioStreamGetProperty(inStream, inChannel, inPropertyID, ioPropertyDataSize, outPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioStreamGetPropertyInfoSymbol uintptr
var _audioStreamGetPropertyInfoErr error

// TryAudioStreamGetPropertyInfo is like [AudioStreamGetPropertyInfo] but returns an error
// instead of panicking if AudioStreamGetPropertyInfo is unavailable at run time.
func TryAudioStreamGetPropertyInfo(inStream AudioStreamID, inChannel uint32, inPropertyID AudioDevicePropertyID, outSize *uint32, outWritable *bool) (int32, error) {
	if _audioStreamGetPropertyInfoSymbol == 0 {
		return 0, symbolCallError("AudioStreamGetPropertyInfo", "10.1", _audioStreamGetPropertyInfoErr)
	}
	_r1 := appleffi.Call5(_audioStreamGetPropertyInfoSymbol, uintptr(inStream), uintptr(inChannel), uintptr(inPropertyID), uintptr(unsafe.Pointer(outSize)), uintptr(unsafe.Pointer(outWritable)))
	return int32(_r1), nil
}

// AudioStreamGetPropertyInfo.
//
// It panics if AudioStreamGetPropertyInfo is unavailable at run time;
// use [TryAudioStreamGetPropertyInfo] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioStreamGetPropertyInfo
func AudioStreamGetPropertyInfo(inStream AudioStreamID, inChannel uint32, inPropertyID AudioDevicePropertyID, outSize *uint32, outWritable *bool) int32 {
	result, callErr := TryAudioStreamGetPropertyInfo(inStream, inChannel, inPropertyID, outSize, outWritable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioStreamRemovePropertyListener func(inStream AudioStreamID, inChannel uint32, inPropertyID AudioDevicePropertyID, inProc AudioStreamPropertyListenerProc) int32
var _audioStreamRemovePropertyListenerErr error

// TryAudioStreamRemovePropertyListener is like [AudioStreamRemovePropertyListener] but returns an error
// instead of panicking if AudioStreamRemovePropertyListener is unavailable at run time.
func TryAudioStreamRemovePropertyListener(inStream AudioStreamID, inChannel uint32, inPropertyID AudioDevicePropertyID, inProc AudioStreamPropertyListenerProc) (int32, error) {
	if _audioStreamRemovePropertyListener == nil {
		return 0, symbolCallError("AudioStreamRemovePropertyListener", "10.1", _audioStreamRemovePropertyListenerErr)
	}
	return _audioStreamRemovePropertyListener(inStream, inChannel, inPropertyID, inProc), nil
}

// AudioStreamRemovePropertyListener.
//
// It panics if AudioStreamRemovePropertyListener is unavailable at run time;
// use [TryAudioStreamRemovePropertyListener] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioStreamRemovePropertyListener
func AudioStreamRemovePropertyListener(inStream AudioStreamID, inChannel uint32, inPropertyID AudioDevicePropertyID, inProc AudioStreamPropertyListenerProc) int32 {
	result, callErr := TryAudioStreamRemovePropertyListener(inStream, inChannel, inPropertyID, inProc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioStreamSetPropertySymbol uintptr
var _audioStreamSetPropertyErr error

// TryAudioStreamSetProperty is like [AudioStreamSetProperty] but returns an error
// instead of panicking if AudioStreamSetProperty is unavailable at run time.
func TryAudioStreamSetProperty(inStream AudioStreamID, inWhen *coreaudiotypes.AudioTimeStamp, inChannel uint32, inPropertyID AudioDevicePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _audioStreamSetPropertySymbol == 0 {
		return 0, symbolCallError("AudioStreamSetProperty", "10.1", _audioStreamSetPropertyErr)
	}
	_r1 := appleffi.Call6(_audioStreamSetPropertySymbol, uintptr(inStream), uintptr(unsafe.Pointer(inWhen)), uintptr(inChannel), uintptr(inPropertyID), uintptr(inPropertyDataSize), uintptr(inPropertyData))
	return int32(_r1), nil
}

// AudioStreamSetProperty.
//
// It panics if AudioStreamSetProperty is unavailable at run time;
// use [TryAudioStreamSetProperty] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioStreamSetProperty
func AudioStreamSetProperty(inStream AudioStreamID, inWhen *coreaudiotypes.AudioTimeStamp, inChannel uint32, inPropertyID AudioDevicePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioStreamSetProperty(inStream, inWhen, inChannel, inPropertyID, inPropertyDataSize, inPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_audioConvertHostTimeToNanosSymbol, &_audioConvertHostTimeToNanosErr, frameworkHandle, "AudioConvertHostTimeToNanos", "10.0")
	registerSymbol(&_audioConvertNanosToHostTimeSymbol, &_audioConvertNanosToHostTimeErr, frameworkHandle, "AudioConvertNanosToHostTime", "10.0")
	registerFunc(&_audioDeviceAddIOProc, &_audioDeviceAddIOProcErr, frameworkHandle, "AudioDeviceAddIOProc", "10.0")
	registerFunc(&_audioDeviceAddPropertyListener, &_audioDeviceAddPropertyListenerErr, frameworkHandle, "AudioDeviceAddPropertyListener", "10.0")
	registerFunc(&_audioDeviceCreateIOProcID, &_audioDeviceCreateIOProcIDErr, frameworkHandle, "AudioDeviceCreateIOProcID", "10.5")
	registerFunc(&_audioDeviceCreateIOProcIDWithBlock, &_audioDeviceCreateIOProcIDWithBlockErr, frameworkHandle, "AudioDeviceCreateIOProcIDWithBlock", "10.7")
	registerFunc(&_audioDeviceDestroyIOProcID, &_audioDeviceDestroyIOProcIDErr, frameworkHandle, "AudioDeviceDestroyIOProcID", "10.5")
	registerSymbol(&_audioDeviceGetCurrentTimeSymbol, &_audioDeviceGetCurrentTimeErr, frameworkHandle, "AudioDeviceGetCurrentTime", "10.0")
	registerSymbol(&_audioDeviceGetNearestStartTimeSymbol, &_audioDeviceGetNearestStartTimeErr, frameworkHandle, "AudioDeviceGetNearestStartTime", "10.3")
	registerSymbol(&_audioDeviceGetPropertySymbol, &_audioDeviceGetPropertyErr, frameworkHandle, "AudioDeviceGetProperty", "10.0")
	registerSymbol(&_audioDeviceGetPropertyInfoSymbol, &_audioDeviceGetPropertyInfoErr, frameworkHandle, "AudioDeviceGetPropertyInfo", "10.0")
	registerSymbol(&_audioDeviceReadSymbol, &_audioDeviceReadErr, frameworkHandle, "AudioDeviceRead", "10.1")
	registerFunc(&_audioDeviceRemoveIOProc, &_audioDeviceRemoveIOProcErr, frameworkHandle, "AudioDeviceRemoveIOProc", "10.0")
	registerFunc(&_audioDeviceRemovePropertyListener, &_audioDeviceRemovePropertyListenerErr, frameworkHandle, "AudioDeviceRemovePropertyListener", "10.0")
	registerSymbol(&_audioDeviceSetPropertySymbol, &_audioDeviceSetPropertyErr, frameworkHandle, "AudioDeviceSetProperty", "10.0")
	registerFunc(&_audioDeviceStart, &_audioDeviceStartErr, frameworkHandle, "AudioDeviceStart", "10.0")
	registerFunc(&_audioDeviceStartAtTime, &_audioDeviceStartAtTimeErr, frameworkHandle, "AudioDeviceStartAtTime", "10.3")
	registerFunc(&_audioDeviceStop, &_audioDeviceStopErr, frameworkHandle, "AudioDeviceStop", "10.0")
	registerSymbol(&_audioDeviceTranslateTimeSymbol, &_audioDeviceTranslateTimeErr, frameworkHandle, "AudioDeviceTranslateTime", "10.0")
	registerSymbol(&_audioDriverPlugInCloseSymbol, &_audioDriverPlugInCloseErr, frameworkHandle, "AudioDriverPlugInClose", "")
	registerSymbol(&_audioDriverPlugInDeviceGetPropertySymbol, &_audioDriverPlugInDeviceGetPropertyErr, frameworkHandle, "AudioDriverPlugInDeviceGetProperty", "")
	registerSymbol(&_audioDriverPlugInDeviceGetPropertyInfoSymbol, &_audioDriverPlugInDeviceGetPropertyInfoErr, frameworkHandle, "AudioDriverPlugInDeviceGetPropertyInfo", "")
	registerSymbol(&_audioDriverPlugInDeviceSetPropertySymbol, &_audioDriverPlugInDeviceSetPropertyErr, frameworkHandle, "AudioDriverPlugInDeviceSetProperty", "")
	registerSymbol(&_audioDriverPlugInOpenSymbol, &_audioDriverPlugInOpenErr, frameworkHandle, "AudioDriverPlugInOpen", "")
	registerSymbol(&_audioDriverPlugInStreamGetPropertySymbol, &_audioDriverPlugInStreamGetPropertyErr, frameworkHandle, "AudioDriverPlugInStreamGetProperty", "")
	registerSymbol(&_audioDriverPlugInStreamGetPropertyInfoSymbol, &_audioDriverPlugInStreamGetPropertyInfoErr, frameworkHandle, "AudioDriverPlugInStreamGetPropertyInfo", "")
	registerSymbol(&_audioDriverPlugInStreamSetPropertySymbol, &_audioDriverPlugInStreamSetPropertyErr, frameworkHandle, "AudioDriverPlugInStreamSetProperty", "")
	registerSymbol(&_audioGetCurrentHostTimeSymbol, &_audioGetCurrentHostTimeErr, frameworkHandle, "AudioGetCurrentHostTime", "10.0")
	registerSymbol(&_audioGetHostClockFrequencySymbol, &_audioGetHostClockFrequencyErr, frameworkHandle, "AudioGetHostClockFrequency", "10.0")
	registerSymbol(&_audioGetHostClockMinimumTimeDeltaSymbol, &_audioGetHostClockMinimumTimeDeltaErr, frameworkHandle, "AudioGetHostClockMinimumTimeDelta", "10.0")
	registerFunc(&_audioHardwareAddPropertyListener, &_audioHardwareAddPropertyListenerErr, frameworkHandle, "AudioHardwareAddPropertyListener", "10.0")
	registerSymbol(&_audioHardwareAddRunLoopSourceSymbol, &_audioHardwareAddRunLoopSourceErr, frameworkHandle, "AudioHardwareAddRunLoopSource", "10.3")
	registerSymbol(&_audioHardwareCreateAggregateDeviceSymbol, &_audioHardwareCreateAggregateDeviceErr, frameworkHandle, "AudioHardwareCreateAggregateDevice", "10.9")
	registerFunc(&_audioHardwareCreateProcessTap, &_audioHardwareCreateProcessTapErr, frameworkHandle, "AudioHardwareCreateProcessTap", "14.2")
	registerSymbol(&_audioHardwareDestroyAggregateDeviceSymbol, &_audioHardwareDestroyAggregateDeviceErr, frameworkHandle, "AudioHardwareDestroyAggregateDevice", "10.9")
	registerSymbol(&_audioHardwareDestroyProcessTapSymbol, &_audioHardwareDestroyProcessTapErr, frameworkHandle, "AudioHardwareDestroyProcessTap", "14.2")
	registerSymbol(&_audioHardwareGetPropertySymbol, &_audioHardwareGetPropertyErr, frameworkHandle, "AudioHardwareGetProperty", "10.0")
	registerSymbol(&_audioHardwareGetPropertyInfoSymbol, &_audioHardwareGetPropertyInfoErr, frameworkHandle, "AudioHardwareGetPropertyInfo", "10.0")
	registerFunc(&_audioHardwareRemovePropertyListener, &_audioHardwareRemovePropertyListenerErr, frameworkHandle, "AudioHardwareRemovePropertyListener", "10.0")
	registerSymbol(&_audioHardwareRemoveRunLoopSourceSymbol, &_audioHardwareRemoveRunLoopSourceErr, frameworkHandle, "AudioHardwareRemoveRunLoopSource", "10.3")
	registerSymbol(&_audioHardwareSetPropertySymbol, &_audioHardwareSetPropertyErr, frameworkHandle, "AudioHardwareSetProperty", "10.0")
	registerSymbol(&_audioHardwareUnloadSymbol, &_audioHardwareUnloadErr, frameworkHandle, "AudioHardwareUnload", "10.1")
	registerFunc(&_audioObjectAddPropertyListener, &_audioObjectAddPropertyListenerErr, frameworkHandle, "AudioObjectAddPropertyListener", "10.4")
	registerFunc(&_audioObjectAddPropertyListenerBlock, &_audioObjectAddPropertyListenerBlockErr, frameworkHandle, "AudioObjectAddPropertyListenerBlock", "10.7")
	registerSymbol(&_audioObjectGetPropertyDataSymbol, &_audioObjectGetPropertyDataErr, frameworkHandle, "AudioObjectGetPropertyData", "10.4")
	registerSymbol(&_audioObjectGetPropertyDataSizeSymbol, &_audioObjectGetPropertyDataSizeErr, frameworkHandle, "AudioObjectGetPropertyDataSize", "10.4")
	registerSymbol(&_audioObjectHasPropertySymbol, &_audioObjectHasPropertyErr, frameworkHandle, "AudioObjectHasProperty", "10.4")
	registerSymbol(&_audioObjectIsPropertySettableSymbol, &_audioObjectIsPropertySettableErr, frameworkHandle, "AudioObjectIsPropertySettable", "10.4")
	registerFunc(&_audioObjectRemovePropertyListener, &_audioObjectRemovePropertyListenerErr, frameworkHandle, "AudioObjectRemovePropertyListener", "10.4")
	registerFunc(&_audioObjectRemovePropertyListenerBlock, &_audioObjectRemovePropertyListenerBlockErr, frameworkHandle, "AudioObjectRemovePropertyListenerBlock", "10.7")
	registerSymbol(&_audioObjectSetPropertyDataSymbol, &_audioObjectSetPropertyDataErr, frameworkHandle, "AudioObjectSetPropertyData", "10.4")
	registerSymbol(&_audioObjectShowSymbol, &_audioObjectShowErr, frameworkHandle, "AudioObjectShow", "10.4")
	registerFunc(&_audioStreamAddPropertyListener, &_audioStreamAddPropertyListenerErr, frameworkHandle, "AudioStreamAddPropertyListener", "10.1")
	registerSymbol(&_audioStreamGetPropertySymbol, &_audioStreamGetPropertyErr, frameworkHandle, "AudioStreamGetProperty", "10.1")
	registerSymbol(&_audioStreamGetPropertyInfoSymbol, &_audioStreamGetPropertyInfoErr, frameworkHandle, "AudioStreamGetPropertyInfo", "10.1")
	registerFunc(&_audioStreamRemovePropertyListener, &_audioStreamRemovePropertyListenerErr, frameworkHandle, "AudioStreamRemovePropertyListener", "10.1")
	registerSymbol(&_audioStreamSetPropertySymbol, &_audioStreamSetPropertyErr, frameworkHandle, "AudioStreamSetProperty", "10.1")
}
