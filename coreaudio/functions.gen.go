// Code generated from Apple documentation for CoreAudio. DO NOT EDIT.

package coreaudio

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/coreaudiotypes"
	"github.com/tmc/apple/corefoundation"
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

var _audioConvertHostTimeToNanos func(inHostTime uint64) uint64
var _audioConvertHostTimeToNanosErr error

// TryAudioConvertHostTimeToNanos is like [AudioConvertHostTimeToNanos] but returns an error
// instead of panicking if AudioConvertHostTimeToNanos is unavailable at run time.
func TryAudioConvertHostTimeToNanos(inHostTime uint64) (uint64, error) {
	if _audioConvertHostTimeToNanos == nil {
		return 0, symbolCallError("AudioConvertHostTimeToNanos", "10.0", _audioConvertHostTimeToNanosErr)
	}
	return _audioConvertHostTimeToNanos(inHostTime), nil
}

// AudioConvertHostTimeToNanos.
//
// It panics if AudioConvertHostTimeToNanos is unavailable at run time;
// use [TryAudioConvertHostTimeToNanos] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioConvertHostTimeToNanos(_:)
func AudioConvertHostTimeToNanos(inHostTime uint64) uint64 {
	result, callErr := TryAudioConvertHostTimeToNanos(inHostTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioConvertNanosToHostTime func(inNanos uint64) uint64
var _audioConvertNanosToHostTimeErr error

// TryAudioConvertNanosToHostTime is like [AudioConvertNanosToHostTime] but returns an error
// instead of panicking if AudioConvertNanosToHostTime is unavailable at run time.
func TryAudioConvertNanosToHostTime(inNanos uint64) (uint64, error) {
	if _audioConvertNanosToHostTime == nil {
		return 0, symbolCallError("AudioConvertNanosToHostTime", "10.0", _audioConvertNanosToHostTimeErr)
	}
	return _audioConvertNanosToHostTime(inNanos), nil
}

// AudioConvertNanosToHostTime.
//
// It panics if AudioConvertNanosToHostTime is unavailable at run time;
// use [TryAudioConvertNanosToHostTime] to get an error instead.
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
	_block0 := unsafe.Pointer(_block0Value)
	return _audioDeviceCreateIOProcIDWithBlock(outIOProcID, inDevice, uintptr(inDispatchQueue.Handle()), _block0), nil
}

// AudioDeviceCreateIOProcIDWithBlock.
//
// It panics if AudioDeviceCreateIOProcIDWithBlock is unavailable at run time;
// use [TryAudioDeviceCreateIOProcIDWithBlock] to get an error instead.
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
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceDestroyIOProcID(_:_:)
func AudioDeviceDestroyIOProcID(inDevice AudioObjectID, inIOProcID AudioDeviceIOProcID) int32 {
	result, callErr := TryAudioDeviceDestroyIOProcID(inDevice, inIOProcID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceGetCurrentTime func(inDevice AudioObjectID, outTime *coreaudiotypes.AudioTimeStamp) int32
var _audioDeviceGetCurrentTimeErr error

// TryAudioDeviceGetCurrentTime is like [AudioDeviceGetCurrentTime] but returns an error
// instead of panicking if AudioDeviceGetCurrentTime is unavailable at run time.
func TryAudioDeviceGetCurrentTime(inDevice AudioObjectID, outTime *coreaudiotypes.AudioTimeStamp) (int32, error) {
	if _audioDeviceGetCurrentTime == nil {
		return 0, symbolCallError("AudioDeviceGetCurrentTime", "10.0", _audioDeviceGetCurrentTimeErr)
	}
	return _audioDeviceGetCurrentTime(inDevice, outTime), nil
}

// AudioDeviceGetCurrentTime.
//
// It panics if AudioDeviceGetCurrentTime is unavailable at run time;
// use [TryAudioDeviceGetCurrentTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceGetCurrentTime(_:_:)
func AudioDeviceGetCurrentTime(inDevice AudioObjectID, outTime *coreaudiotypes.AudioTimeStamp) int32 {
	result, callErr := TryAudioDeviceGetCurrentTime(inDevice, outTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceGetNearestStartTime func(inDevice AudioObjectID, ioRequestedStartTime *coreaudiotypes.AudioTimeStamp, inFlags uint32) int32
var _audioDeviceGetNearestStartTimeErr error

// TryAudioDeviceGetNearestStartTime is like [AudioDeviceGetNearestStartTime] but returns an error
// instead of panicking if AudioDeviceGetNearestStartTime is unavailable at run time.
func TryAudioDeviceGetNearestStartTime(inDevice AudioObjectID, ioRequestedStartTime *coreaudiotypes.AudioTimeStamp, inFlags uint32) (int32, error) {
	if _audioDeviceGetNearestStartTime == nil {
		return 0, symbolCallError("AudioDeviceGetNearestStartTime", "10.3", _audioDeviceGetNearestStartTimeErr)
	}
	return _audioDeviceGetNearestStartTime(inDevice, ioRequestedStartTime, inFlags), nil
}

// AudioDeviceGetNearestStartTime.
//
// It panics if AudioDeviceGetNearestStartTime is unavailable at run time;
// use [TryAudioDeviceGetNearestStartTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceGetNearestStartTime(_:_:_:)
func AudioDeviceGetNearestStartTime(inDevice AudioObjectID, ioRequestedStartTime *coreaudiotypes.AudioTimeStamp, inFlags uint32) int32 {
	result, callErr := TryAudioDeviceGetNearestStartTime(inDevice, ioRequestedStartTime, inFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceGetProperty func(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32
var _audioDeviceGetPropertyErr error

// TryAudioDeviceGetProperty is like [AudioDeviceGetProperty] but returns an error
// instead of panicking if AudioDeviceGetProperty is unavailable at run time.
func TryAudioDeviceGetProperty(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioDeviceGetProperty == nil {
		return 0, symbolCallError("AudioDeviceGetProperty", "10.0", _audioDeviceGetPropertyErr)
	}
	return _audioDeviceGetProperty(inDevice, inChannel, isInput, inPropertyID, ioPropertyDataSize, outPropertyData), nil
}

// AudioDeviceGetProperty.
//
// It panics if AudioDeviceGetProperty is unavailable at run time;
// use [TryAudioDeviceGetProperty] to get an error instead.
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

var _audioDeviceGetPropertyInfo func(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, outSize *uint32, outWritable *bool) int32
var _audioDeviceGetPropertyInfoErr error

// TryAudioDeviceGetPropertyInfo is like [AudioDeviceGetPropertyInfo] but returns an error
// instead of panicking if AudioDeviceGetPropertyInfo is unavailable at run time.
func TryAudioDeviceGetPropertyInfo(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, outSize *uint32, outWritable *bool) (int32, error) {
	if _audioDeviceGetPropertyInfo == nil {
		return 0, symbolCallError("AudioDeviceGetPropertyInfo", "10.0", _audioDeviceGetPropertyInfoErr)
	}
	return _audioDeviceGetPropertyInfo(inDevice, inChannel, isInput, inPropertyID, outSize, outWritable), nil
}

// AudioDeviceGetPropertyInfo.
//
// It panics if AudioDeviceGetPropertyInfo is unavailable at run time;
// use [TryAudioDeviceGetPropertyInfo] to get an error instead.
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

var _audioDeviceRead func(inDevice AudioDeviceID, inStartTime *coreaudiotypes.AudioTimeStamp, outData *coreaudiotypes.AudioBufferList) int32
var _audioDeviceReadErr error

// TryAudioDeviceRead is like [AudioDeviceRead] but returns an error
// instead of panicking if AudioDeviceRead is unavailable at run time.
func TryAudioDeviceRead(inDevice AudioDeviceID, inStartTime *coreaudiotypes.AudioTimeStamp, outData *coreaudiotypes.AudioBufferList) (int32, error) {
	if _audioDeviceRead == nil {
		return 0, symbolCallError("AudioDeviceRead", "10.1", _audioDeviceReadErr)
	}
	return _audioDeviceRead(inDevice, inStartTime, outData), nil
}

// AudioDeviceRead.
//
// It panics if AudioDeviceRead is unavailable at run time;
// use [TryAudioDeviceRead] to get an error instead.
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

var _audioDeviceSetProperty func(inDevice AudioDeviceID, inWhen *coreaudiotypes.AudioTimeStamp, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) int32
var _audioDeviceSetPropertyErr error

// TryAudioDeviceSetProperty is like [AudioDeviceSetProperty] but returns an error
// instead of panicking if AudioDeviceSetProperty is unavailable at run time.
func TryAudioDeviceSetProperty(inDevice AudioDeviceID, inWhen *coreaudiotypes.AudioTimeStamp, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _audioDeviceSetProperty == nil {
		return 0, symbolCallError("AudioDeviceSetProperty", "10.0", _audioDeviceSetPropertyErr)
	}
	return _audioDeviceSetProperty(inDevice, inWhen, inChannel, isInput, inPropertyID, inPropertyDataSize, inPropertyData), nil
}

// AudioDeviceSetProperty.
//
// It panics if AudioDeviceSetProperty is unavailable at run time;
// use [TryAudioDeviceSetProperty] to get an error instead.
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
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceStop(_:_:)
func AudioDeviceStop(inDevice AudioObjectID, inProcID AudioDeviceIOProcID) int32 {
	result, callErr := TryAudioDeviceStop(inDevice, inProcID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDeviceTranslateTime func(inDevice AudioObjectID, inTime *coreaudiotypes.AudioTimeStamp, outTime *coreaudiotypes.AudioTimeStamp) int32
var _audioDeviceTranslateTimeErr error

// TryAudioDeviceTranslateTime is like [AudioDeviceTranslateTime] but returns an error
// instead of panicking if AudioDeviceTranslateTime is unavailable at run time.
func TryAudioDeviceTranslateTime(inDevice AudioObjectID, inTime *coreaudiotypes.AudioTimeStamp, outTime *coreaudiotypes.AudioTimeStamp) (int32, error) {
	if _audioDeviceTranslateTime == nil {
		return 0, symbolCallError("AudioDeviceTranslateTime", "10.0", _audioDeviceTranslateTimeErr)
	}
	return _audioDeviceTranslateTime(inDevice, inTime, outTime), nil
}

// AudioDeviceTranslateTime.
//
// It panics if AudioDeviceTranslateTime is unavailable at run time;
// use [TryAudioDeviceTranslateTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceTranslateTime(_:_:_:)
func AudioDeviceTranslateTime(inDevice AudioObjectID, inTime *coreaudiotypes.AudioTimeStamp, outTime *coreaudiotypes.AudioTimeStamp) int32 {
	result, callErr := TryAudioDeviceTranslateTime(inDevice, inTime, outTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioDriverPlugInClose func(inDevice AudioDeviceID) int32
var _audioDriverPlugInCloseErr error

// TryAudioDriverPlugInClose is like [AudioDriverPlugInClose] but returns an error
// instead of panicking if AudioDriverPlugInClose is unavailable at run time.
func TryAudioDriverPlugInClose(inDevice AudioDeviceID) (int32, error) {
	if _audioDriverPlugInClose == nil {
		return 0, symbolCallError("AudioDriverPlugInClose", "", _audioDriverPlugInCloseErr)
	}
	return _audioDriverPlugInClose(inDevice), nil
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

var _audioDriverPlugInDeviceGetProperty func(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32
var _audioDriverPlugInDeviceGetPropertyErr error

// TryAudioDriverPlugInDeviceGetProperty is like [AudioDriverPlugInDeviceGetProperty] but returns an error
// instead of panicking if AudioDriverPlugInDeviceGetProperty is unavailable at run time.
func TryAudioDriverPlugInDeviceGetProperty(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioDriverPlugInDeviceGetProperty == nil {
		return 0, symbolCallError("AudioDriverPlugInDeviceGetProperty", "", _audioDriverPlugInDeviceGetPropertyErr)
	}
	return _audioDriverPlugInDeviceGetProperty(inDevice, inChannel, isInput, inPropertyID, ioPropertyDataSize, outPropertyData), nil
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

var _audioDriverPlugInDeviceGetPropertyInfo func(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, outSize *uint32, outWritable *bool) int32
var _audioDriverPlugInDeviceGetPropertyInfoErr error

// TryAudioDriverPlugInDeviceGetPropertyInfo is like [AudioDriverPlugInDeviceGetPropertyInfo] but returns an error
// instead of panicking if AudioDriverPlugInDeviceGetPropertyInfo is unavailable at run time.
func TryAudioDriverPlugInDeviceGetPropertyInfo(inDevice AudioDeviceID, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, outSize *uint32, outWritable *bool) (int32, error) {
	if _audioDriverPlugInDeviceGetPropertyInfo == nil {
		return 0, symbolCallError("AudioDriverPlugInDeviceGetPropertyInfo", "", _audioDriverPlugInDeviceGetPropertyInfoErr)
	}
	return _audioDriverPlugInDeviceGetPropertyInfo(inDevice, inChannel, isInput, inPropertyID, outSize, outWritable), nil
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

var _audioDriverPlugInDeviceSetProperty func(inDevice AudioDeviceID, inWhen *coreaudiotypes.AudioTimeStamp, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) int32
var _audioDriverPlugInDeviceSetPropertyErr error

// TryAudioDriverPlugInDeviceSetProperty is like [AudioDriverPlugInDeviceSetProperty] but returns an error
// instead of panicking if AudioDriverPlugInDeviceSetProperty is unavailable at run time.
func TryAudioDriverPlugInDeviceSetProperty(inDevice AudioDeviceID, inWhen *coreaudiotypes.AudioTimeStamp, inChannel uint32, isInput bool, inPropertyID AudioDevicePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _audioDriverPlugInDeviceSetProperty == nil {
		return 0, symbolCallError("AudioDriverPlugInDeviceSetProperty", "", _audioDriverPlugInDeviceSetPropertyErr)
	}
	return _audioDriverPlugInDeviceSetProperty(inDevice, inWhen, inChannel, isInput, inPropertyID, inPropertyDataSize, inPropertyData), nil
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

var _audioDriverPlugInOpen func(inHostInfo *AudioDriverPlugInHostInfo) int32
var _audioDriverPlugInOpenErr error

// TryAudioDriverPlugInOpen is like [AudioDriverPlugInOpen] but returns an error
// instead of panicking if AudioDriverPlugInOpen is unavailable at run time.
func TryAudioDriverPlugInOpen(inHostInfo *AudioDriverPlugInHostInfo) (int32, error) {
	if _audioDriverPlugInOpen == nil {
		return 0, symbolCallError("AudioDriverPlugInOpen", "", _audioDriverPlugInOpenErr)
	}
	return _audioDriverPlugInOpen(inHostInfo), nil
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

var _audioDriverPlugInStreamGetProperty func(inDevice AudioDeviceID, inIOAudioStream uint32, inChannel uint32, inPropertyID AudioDevicePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32
var _audioDriverPlugInStreamGetPropertyErr error

// TryAudioDriverPlugInStreamGetProperty is like [AudioDriverPlugInStreamGetProperty] but returns an error
// instead of panicking if AudioDriverPlugInStreamGetProperty is unavailable at run time.
func TryAudioDriverPlugInStreamGetProperty(inDevice AudioDeviceID, inIOAudioStream uint32, inChannel uint32, inPropertyID AudioDevicePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioDriverPlugInStreamGetProperty == nil {
		return 0, symbolCallError("AudioDriverPlugInStreamGetProperty", "", _audioDriverPlugInStreamGetPropertyErr)
	}
	return _audioDriverPlugInStreamGetProperty(inDevice, inIOAudioStream, inChannel, inPropertyID, ioPropertyDataSize, outPropertyData), nil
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

var _audioDriverPlugInStreamGetPropertyInfo func(inDevice AudioDeviceID, inIOAudioStream uint32, inChannel uint32, inPropertyID AudioDevicePropertyID, outSize *uint32, outWritable *bool) int32
var _audioDriverPlugInStreamGetPropertyInfoErr error

// TryAudioDriverPlugInStreamGetPropertyInfo is like [AudioDriverPlugInStreamGetPropertyInfo] but returns an error
// instead of panicking if AudioDriverPlugInStreamGetPropertyInfo is unavailable at run time.
func TryAudioDriverPlugInStreamGetPropertyInfo(inDevice AudioDeviceID, inIOAudioStream uint32, inChannel uint32, inPropertyID AudioDevicePropertyID, outSize *uint32, outWritable *bool) (int32, error) {
	if _audioDriverPlugInStreamGetPropertyInfo == nil {
		return 0, symbolCallError("AudioDriverPlugInStreamGetPropertyInfo", "", _audioDriverPlugInStreamGetPropertyInfoErr)
	}
	return _audioDriverPlugInStreamGetPropertyInfo(inDevice, inIOAudioStream, inChannel, inPropertyID, outSize, outWritable), nil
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

var _audioDriverPlugInStreamSetProperty func(inDevice AudioDeviceID, inIOAudioStream uint32, inWhen *coreaudiotypes.AudioTimeStamp, inChannel uint32, inPropertyID AudioDevicePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) int32
var _audioDriverPlugInStreamSetPropertyErr error

// TryAudioDriverPlugInStreamSetProperty is like [AudioDriverPlugInStreamSetProperty] but returns an error
// instead of panicking if AudioDriverPlugInStreamSetProperty is unavailable at run time.
func TryAudioDriverPlugInStreamSetProperty(inDevice AudioDeviceID, inIOAudioStream uint32, inWhen *coreaudiotypes.AudioTimeStamp, inChannel uint32, inPropertyID AudioDevicePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _audioDriverPlugInStreamSetProperty == nil {
		return 0, symbolCallError("AudioDriverPlugInStreamSetProperty", "", _audioDriverPlugInStreamSetPropertyErr)
	}
	return _audioDriverPlugInStreamSetProperty(inDevice, inIOAudioStream, inWhen, inChannel, inPropertyID, inPropertyDataSize, inPropertyData), nil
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

var _audioGetCurrentHostTime func() uint64
var _audioGetCurrentHostTimeErr error

// TryAudioGetCurrentHostTime is like [AudioGetCurrentHostTime] but returns an error
// instead of panicking if AudioGetCurrentHostTime is unavailable at run time.
func TryAudioGetCurrentHostTime() (uint64, error) {
	if _audioGetCurrentHostTime == nil {
		return 0, symbolCallError("AudioGetCurrentHostTime", "10.0", _audioGetCurrentHostTimeErr)
	}
	return _audioGetCurrentHostTime(), nil
}

// AudioGetCurrentHostTime.
//
// It panics if AudioGetCurrentHostTime is unavailable at run time;
// use [TryAudioGetCurrentHostTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioGetCurrentHostTime()
func AudioGetCurrentHostTime() uint64 {
	result, callErr := TryAudioGetCurrentHostTime()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioGetHostClockFrequency func() float64
var _audioGetHostClockFrequencyErr error

// TryAudioGetHostClockFrequency is like [AudioGetHostClockFrequency] but returns an error
// instead of panicking if AudioGetHostClockFrequency is unavailable at run time.
func TryAudioGetHostClockFrequency() (float64, error) {
	if _audioGetHostClockFrequency == nil {
		return 0.0, symbolCallError("AudioGetHostClockFrequency", "10.0", _audioGetHostClockFrequencyErr)
	}
	return _audioGetHostClockFrequency(), nil
}

// AudioGetHostClockFrequency.
//
// It panics if AudioGetHostClockFrequency is unavailable at run time;
// use [TryAudioGetHostClockFrequency] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioGetHostClockFrequency()
func AudioGetHostClockFrequency() float64 {
	result, callErr := TryAudioGetHostClockFrequency()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioGetHostClockMinimumTimeDelta func() uint32
var _audioGetHostClockMinimumTimeDeltaErr error

// TryAudioGetHostClockMinimumTimeDelta is like [AudioGetHostClockMinimumTimeDelta] but returns an error
// instead of panicking if AudioGetHostClockMinimumTimeDelta is unavailable at run time.
func TryAudioGetHostClockMinimumTimeDelta() (uint32, error) {
	if _audioGetHostClockMinimumTimeDelta == nil {
		return 0, symbolCallError("AudioGetHostClockMinimumTimeDelta", "10.0", _audioGetHostClockMinimumTimeDeltaErr)
	}
	return _audioGetHostClockMinimumTimeDelta(), nil
}

// AudioGetHostClockMinimumTimeDelta.
//
// It panics if AudioGetHostClockMinimumTimeDelta is unavailable at run time;
// use [TryAudioGetHostClockMinimumTimeDelta] to get an error instead.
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

var _audioHardwareAddRunLoopSource func(inRunLoopSource corefoundation.CFRunLoopSourceRef) int32
var _audioHardwareAddRunLoopSourceErr error

// TryAudioHardwareAddRunLoopSource is like [AudioHardwareAddRunLoopSource] but returns an error
// instead of panicking if AudioHardwareAddRunLoopSource is unavailable at run time.
func TryAudioHardwareAddRunLoopSource(inRunLoopSource corefoundation.CFRunLoopSourceRef) (int32, error) {
	if _audioHardwareAddRunLoopSource == nil {
		return 0, symbolCallError("AudioHardwareAddRunLoopSource", "10.3", _audioHardwareAddRunLoopSourceErr)
	}
	return _audioHardwareAddRunLoopSource(inRunLoopSource), nil
}

// AudioHardwareAddRunLoopSource.
//
// It panics if AudioHardwareAddRunLoopSource is unavailable at run time;
// use [TryAudioHardwareAddRunLoopSource] to get an error instead.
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

var _audioHardwareCreateAggregateDevice func(inDescription corefoundation.CFDictionaryRef, outDeviceID *AudioObjectID) int32
var _audioHardwareCreateAggregateDeviceErr error

// TryAudioHardwareCreateAggregateDevice is like [AudioHardwareCreateAggregateDevice] but returns an error
// instead of panicking if AudioHardwareCreateAggregateDevice is unavailable at run time.
func TryAudioHardwareCreateAggregateDevice(inDescription corefoundation.CFDictionaryRef, outDeviceID *AudioObjectID) (int32, error) {
	if _audioHardwareCreateAggregateDevice == nil {
		return 0, symbolCallError("AudioHardwareCreateAggregateDevice", "10.9", _audioHardwareCreateAggregateDeviceErr)
	}
	return _audioHardwareCreateAggregateDevice(inDescription, outDeviceID), nil
}

// AudioHardwareCreateAggregateDevice.
//
// It panics if AudioHardwareCreateAggregateDevice is unavailable at run time;
// use [TryAudioHardwareCreateAggregateDevice] to get an error instead.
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
// See: https://developer.apple.com/documentation/CoreAudio/AudioHardwareCreateProcessTap(_:_:)
func AudioHardwareCreateProcessTap(inDescription CATapDescription, outTapID *AudioObjectID) int32 {
	result, callErr := TryAudioHardwareCreateProcessTap(inDescription, outTapID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareDestroyAggregateDevice func(inDeviceID AudioObjectID) int32
var _audioHardwareDestroyAggregateDeviceErr error

// TryAudioHardwareDestroyAggregateDevice is like [AudioHardwareDestroyAggregateDevice] but returns an error
// instead of panicking if AudioHardwareDestroyAggregateDevice is unavailable at run time.
func TryAudioHardwareDestroyAggregateDevice(inDeviceID AudioObjectID) (int32, error) {
	if _audioHardwareDestroyAggregateDevice == nil {
		return 0, symbolCallError("AudioHardwareDestroyAggregateDevice", "10.9", _audioHardwareDestroyAggregateDeviceErr)
	}
	return _audioHardwareDestroyAggregateDevice(inDeviceID), nil
}

// AudioHardwareDestroyAggregateDevice.
//
// It panics if AudioHardwareDestroyAggregateDevice is unavailable at run time;
// use [TryAudioHardwareDestroyAggregateDevice] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioHardwareDestroyAggregateDevice(_:)
func AudioHardwareDestroyAggregateDevice(inDeviceID AudioObjectID) int32 {
	result, callErr := TryAudioHardwareDestroyAggregateDevice(inDeviceID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareDestroyProcessTap func(inTapID AudioObjectID) int32
var _audioHardwareDestroyProcessTapErr error

// TryAudioHardwareDestroyProcessTap is like [AudioHardwareDestroyProcessTap] but returns an error
// instead of panicking if AudioHardwareDestroyProcessTap is unavailable at run time.
func TryAudioHardwareDestroyProcessTap(inTapID AudioObjectID) (int32, error) {
	if _audioHardwareDestroyProcessTap == nil {
		return 0, symbolCallError("AudioHardwareDestroyProcessTap", "14.2", _audioHardwareDestroyProcessTapErr)
	}
	return _audioHardwareDestroyProcessTap(inTapID), nil
}

// AudioHardwareDestroyProcessTap.
//
// It panics if AudioHardwareDestroyProcessTap is unavailable at run time;
// use [TryAudioHardwareDestroyProcessTap] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioHardwareDestroyProcessTap(_:)
func AudioHardwareDestroyProcessTap(inTapID AudioObjectID) int32 {
	result, callErr := TryAudioHardwareDestroyProcessTap(inTapID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareGetProperty func(inPropertyID AudioHardwarePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32
var _audioHardwareGetPropertyErr error

// TryAudioHardwareGetProperty is like [AudioHardwareGetProperty] but returns an error
// instead of panicking if AudioHardwareGetProperty is unavailable at run time.
func TryAudioHardwareGetProperty(inPropertyID AudioHardwarePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioHardwareGetProperty == nil {
		return 0, symbolCallError("AudioHardwareGetProperty", "10.0", _audioHardwareGetPropertyErr)
	}
	return _audioHardwareGetProperty(inPropertyID, ioPropertyDataSize, outPropertyData), nil
}

// AudioHardwareGetProperty.
//
// It panics if AudioHardwareGetProperty is unavailable at run time;
// use [TryAudioHardwareGetProperty] to get an error instead.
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

var _audioHardwareGetPropertyInfo func(inPropertyID AudioHardwarePropertyID, outSize *uint32, outWritable *bool) int32
var _audioHardwareGetPropertyInfoErr error

// TryAudioHardwareGetPropertyInfo is like [AudioHardwareGetPropertyInfo] but returns an error
// instead of panicking if AudioHardwareGetPropertyInfo is unavailable at run time.
func TryAudioHardwareGetPropertyInfo(inPropertyID AudioHardwarePropertyID, outSize *uint32, outWritable *bool) (int32, error) {
	if _audioHardwareGetPropertyInfo == nil {
		return 0, symbolCallError("AudioHardwareGetPropertyInfo", "10.0", _audioHardwareGetPropertyInfoErr)
	}
	return _audioHardwareGetPropertyInfo(inPropertyID, outSize, outWritable), nil
}

// AudioHardwareGetPropertyInfo.
//
// It panics if AudioHardwareGetPropertyInfo is unavailable at run time;
// use [TryAudioHardwareGetPropertyInfo] to get an error instead.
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

var _audioHardwareRemoveRunLoopSource func(inRunLoopSource corefoundation.CFRunLoopSourceRef) int32
var _audioHardwareRemoveRunLoopSourceErr error

// TryAudioHardwareRemoveRunLoopSource is like [AudioHardwareRemoveRunLoopSource] but returns an error
// instead of panicking if AudioHardwareRemoveRunLoopSource is unavailable at run time.
func TryAudioHardwareRemoveRunLoopSource(inRunLoopSource corefoundation.CFRunLoopSourceRef) (int32, error) {
	if _audioHardwareRemoveRunLoopSource == nil {
		return 0, symbolCallError("AudioHardwareRemoveRunLoopSource", "10.3", _audioHardwareRemoveRunLoopSourceErr)
	}
	return _audioHardwareRemoveRunLoopSource(inRunLoopSource), nil
}

// AudioHardwareRemoveRunLoopSource.
//
// It panics if AudioHardwareRemoveRunLoopSource is unavailable at run time;
// use [TryAudioHardwareRemoveRunLoopSource] to get an error instead.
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

var _audioHardwareSetProperty func(inPropertyID AudioHardwarePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) int32
var _audioHardwareSetPropertyErr error

// TryAudioHardwareSetProperty is like [AudioHardwareSetProperty] but returns an error
// instead of panicking if AudioHardwareSetProperty is unavailable at run time.
func TryAudioHardwareSetProperty(inPropertyID AudioHardwarePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _audioHardwareSetProperty == nil {
		return 0, symbolCallError("AudioHardwareSetProperty", "10.0", _audioHardwareSetPropertyErr)
	}
	return _audioHardwareSetProperty(inPropertyID, inPropertyDataSize, inPropertyData), nil
}

// AudioHardwareSetProperty.
//
// It panics if AudioHardwareSetProperty is unavailable at run time;
// use [TryAudioHardwareSetProperty] to get an error instead.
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

var _audioHardwareUnload func() int32
var _audioHardwareUnloadErr error

// TryAudioHardwareUnload is like [AudioHardwareUnload] but returns an error
// instead of panicking if AudioHardwareUnload is unavailable at run time.
func TryAudioHardwareUnload() (int32, error) {
	if _audioHardwareUnload == nil {
		return 0, symbolCallError("AudioHardwareUnload", "10.1", _audioHardwareUnloadErr)
	}
	return _audioHardwareUnload(), nil
}

// AudioHardwareUnload.
//
// It panics if AudioHardwareUnload is unavailable at run time;
// use [TryAudioHardwareUnload] to get an error instead.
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
	_block0 := unsafe.Pointer(_block0Value)
	return _audioObjectAddPropertyListenerBlock(inObjectID, inAddress, uintptr(inDispatchQueue.Handle()), _block0), nil
}

// AudioObjectAddPropertyListenerBlock.
//
// It panics if AudioObjectAddPropertyListenerBlock is unavailable at run time;
// use [TryAudioObjectAddPropertyListenerBlock] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioObjectAddPropertyListenerBlock(_:_:_:_:)
func AudioObjectAddPropertyListenerBlock(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inDispatchQueue dispatch.Queue, inListener AudioObjectPropertyListenerBlock) int32 {
	result, callErr := TryAudioObjectAddPropertyListenerBlock(inObjectID, inAddress, inDispatchQueue, inListener)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioObjectGetPropertyData func(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, ioDataSize *uint32, outData unsafe.Pointer) int32
var _audioObjectGetPropertyDataErr error

// TryAudioObjectGetPropertyData is like [AudioObjectGetPropertyData] but returns an error
// instead of panicking if AudioObjectGetPropertyData is unavailable at run time.
func TryAudioObjectGetPropertyData(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, ioDataSize *uint32, outData unsafe.Pointer) (int32, error) {
	if _audioObjectGetPropertyData == nil {
		return 0, symbolCallError("AudioObjectGetPropertyData", "10.4", _audioObjectGetPropertyDataErr)
	}
	return _audioObjectGetPropertyData(inObjectID, inAddress, inQualifierDataSize, inQualifierData, ioDataSize, outData), nil
}

// AudioObjectGetPropertyData.
//
// It panics if AudioObjectGetPropertyData is unavailable at run time;
// use [TryAudioObjectGetPropertyData] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioObjectGetPropertyData(_:_:_:_:_:_:)
func AudioObjectGetPropertyData(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, ioDataSize *uint32, outData unsafe.Pointer) int32 {
	result, callErr := TryAudioObjectGetPropertyData(inObjectID, inAddress, inQualifierDataSize, inQualifierData, ioDataSize, outData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioObjectGetPropertyDataSize func(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, outDataSize *uint32) int32
var _audioObjectGetPropertyDataSizeErr error

// TryAudioObjectGetPropertyDataSize is like [AudioObjectGetPropertyDataSize] but returns an error
// instead of panicking if AudioObjectGetPropertyDataSize is unavailable at run time.
func TryAudioObjectGetPropertyDataSize(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, outDataSize *uint32) (int32, error) {
	if _audioObjectGetPropertyDataSize == nil {
		return 0, symbolCallError("AudioObjectGetPropertyDataSize", "10.4", _audioObjectGetPropertyDataSizeErr)
	}
	return _audioObjectGetPropertyDataSize(inObjectID, inAddress, inQualifierDataSize, inQualifierData, outDataSize), nil
}

// AudioObjectGetPropertyDataSize.
//
// It panics if AudioObjectGetPropertyDataSize is unavailable at run time;
// use [TryAudioObjectGetPropertyDataSize] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioObjectGetPropertyDataSize(_:_:_:_:_:)
func AudioObjectGetPropertyDataSize(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, outDataSize *uint32) int32 {
	result, callErr := TryAudioObjectGetPropertyDataSize(inObjectID, inAddress, inQualifierDataSize, inQualifierData, outDataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioObjectHasProperty func(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress) bool
var _audioObjectHasPropertyErr error

// TryAudioObjectHasProperty is like [AudioObjectHasProperty] but returns an error
// instead of panicking if AudioObjectHasProperty is unavailable at run time.
func TryAudioObjectHasProperty(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress) (bool, error) {
	if _audioObjectHasProperty == nil {
		return false, symbolCallError("AudioObjectHasProperty", "10.4", _audioObjectHasPropertyErr)
	}
	return _audioObjectHasProperty(inObjectID, inAddress), nil
}

// AudioObjectHasProperty.
//
// It panics if AudioObjectHasProperty is unavailable at run time;
// use [TryAudioObjectHasProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioObjectHasProperty(_:_:)
func AudioObjectHasProperty(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress) bool {
	result, callErr := TryAudioObjectHasProperty(inObjectID, inAddress)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioObjectIsPropertySettable func(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, outIsSettable *bool) int32
var _audioObjectIsPropertySettableErr error

// TryAudioObjectIsPropertySettable is like [AudioObjectIsPropertySettable] but returns an error
// instead of panicking if AudioObjectIsPropertySettable is unavailable at run time.
func TryAudioObjectIsPropertySettable(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, outIsSettable *bool) (int32, error) {
	if _audioObjectIsPropertySettable == nil {
		return 0, symbolCallError("AudioObjectIsPropertySettable", "10.4", _audioObjectIsPropertySettableErr)
	}
	return _audioObjectIsPropertySettable(inObjectID, inAddress, outIsSettable), nil
}

// AudioObjectIsPropertySettable.
//
// It panics if AudioObjectIsPropertySettable is unavailable at run time;
// use [TryAudioObjectIsPropertySettable] to get an error instead.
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
	_block0 := unsafe.Pointer(_block0Value)
	return _audioObjectRemovePropertyListenerBlock(inObjectID, inAddress, uintptr(inDispatchQueue.Handle()), _block0), nil
}

// AudioObjectRemovePropertyListenerBlock.
//
// It panics if AudioObjectRemovePropertyListenerBlock is unavailable at run time;
// use [TryAudioObjectRemovePropertyListenerBlock] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioObjectRemovePropertyListenerBlock(_:_:_:_:)
func AudioObjectRemovePropertyListenerBlock(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inDispatchQueue dispatch.Queue, inListener AudioObjectPropertyListenerBlock) int32 {
	result, callErr := TryAudioObjectRemovePropertyListenerBlock(inObjectID, inAddress, inDispatchQueue, inListener)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioObjectSetPropertyData func(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, inDataSize uint32, inData unsafe.Pointer) int32
var _audioObjectSetPropertyDataErr error

// TryAudioObjectSetPropertyData is like [AudioObjectSetPropertyData] but returns an error
// instead of panicking if AudioObjectSetPropertyData is unavailable at run time.
func TryAudioObjectSetPropertyData(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, inDataSize uint32, inData unsafe.Pointer) (int32, error) {
	if _audioObjectSetPropertyData == nil {
		return 0, symbolCallError("AudioObjectSetPropertyData", "10.4", _audioObjectSetPropertyDataErr)
	}
	return _audioObjectSetPropertyData(inObjectID, inAddress, inQualifierDataSize, inQualifierData, inDataSize, inData), nil
}

// AudioObjectSetPropertyData.
//
// It panics if AudioObjectSetPropertyData is unavailable at run time;
// use [TryAudioObjectSetPropertyData] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreAudio/AudioObjectSetPropertyData(_:_:_:_:_:_:)
func AudioObjectSetPropertyData(inObjectID AudioObjectID, inAddress *AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, inDataSize uint32, inData unsafe.Pointer) int32 {
	result, callErr := TryAudioObjectSetPropertyData(inObjectID, inAddress, inQualifierDataSize, inQualifierData, inDataSize, inData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioObjectShow func(inObjectID AudioObjectID)
var _audioObjectShowErr error

// TryAudioObjectShow is like [AudioObjectShow] but returns an error
// instead of panicking if AudioObjectShow is unavailable at run time.
func TryAudioObjectShow(inObjectID AudioObjectID) error {
	if _audioObjectShow == nil {
		return symbolCallError("AudioObjectShow", "10.4", _audioObjectShowErr)
	}
	_audioObjectShow(inObjectID)
	return nil
}

// AudioObjectShow.
//
// It panics if AudioObjectShow is unavailable at run time;
// use [TryAudioObjectShow] to get an error instead.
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

var _audioStreamGetProperty func(inStream AudioStreamID, inChannel uint32, inPropertyID AudioDevicePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32
var _audioStreamGetPropertyErr error

// TryAudioStreamGetProperty is like [AudioStreamGetProperty] but returns an error
// instead of panicking if AudioStreamGetProperty is unavailable at run time.
func TryAudioStreamGetProperty(inStream AudioStreamID, inChannel uint32, inPropertyID AudioDevicePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioStreamGetProperty == nil {
		return 0, symbolCallError("AudioStreamGetProperty", "10.1", _audioStreamGetPropertyErr)
	}
	return _audioStreamGetProperty(inStream, inChannel, inPropertyID, ioPropertyDataSize, outPropertyData), nil
}

// AudioStreamGetProperty.
//
// It panics if AudioStreamGetProperty is unavailable at run time;
// use [TryAudioStreamGetProperty] to get an error instead.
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

var _audioStreamGetPropertyInfo func(inStream AudioStreamID, inChannel uint32, inPropertyID AudioDevicePropertyID, outSize *uint32, outWritable *bool) int32
var _audioStreamGetPropertyInfoErr error

// TryAudioStreamGetPropertyInfo is like [AudioStreamGetPropertyInfo] but returns an error
// instead of panicking if AudioStreamGetPropertyInfo is unavailable at run time.
func TryAudioStreamGetPropertyInfo(inStream AudioStreamID, inChannel uint32, inPropertyID AudioDevicePropertyID, outSize *uint32, outWritable *bool) (int32, error) {
	if _audioStreamGetPropertyInfo == nil {
		return 0, symbolCallError("AudioStreamGetPropertyInfo", "10.1", _audioStreamGetPropertyInfoErr)
	}
	return _audioStreamGetPropertyInfo(inStream, inChannel, inPropertyID, outSize, outWritable), nil
}

// AudioStreamGetPropertyInfo.
//
// It panics if AudioStreamGetPropertyInfo is unavailable at run time;
// use [TryAudioStreamGetPropertyInfo] to get an error instead.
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

var _audioStreamSetProperty func(inStream AudioStreamID, inWhen *coreaudiotypes.AudioTimeStamp, inChannel uint32, inPropertyID AudioDevicePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) int32
var _audioStreamSetPropertyErr error

// TryAudioStreamSetProperty is like [AudioStreamSetProperty] but returns an error
// instead of panicking if AudioStreamSetProperty is unavailable at run time.
func TryAudioStreamSetProperty(inStream AudioStreamID, inWhen *coreaudiotypes.AudioTimeStamp, inChannel uint32, inPropertyID AudioDevicePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _audioStreamSetProperty == nil {
		return 0, symbolCallError("AudioStreamSetProperty", "10.1", _audioStreamSetPropertyErr)
	}
	return _audioStreamSetProperty(inStream, inWhen, inChannel, inPropertyID, inPropertyDataSize, inPropertyData), nil
}

// AudioStreamSetProperty.
//
// It panics if AudioStreamSetProperty is unavailable at run time;
// use [TryAudioStreamSetProperty] to get an error instead.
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
	registerFunc(&_audioConvertHostTimeToNanos, &_audioConvertHostTimeToNanosErr, frameworkHandle, "AudioConvertHostTimeToNanos", "10.0")
	registerFunc(&_audioConvertNanosToHostTime, &_audioConvertNanosToHostTimeErr, frameworkHandle, "AudioConvertNanosToHostTime", "10.0")
	registerFunc(&_audioDeviceAddIOProc, &_audioDeviceAddIOProcErr, frameworkHandle, "AudioDeviceAddIOProc", "10.0")
	registerFunc(&_audioDeviceAddPropertyListener, &_audioDeviceAddPropertyListenerErr, frameworkHandle, "AudioDeviceAddPropertyListener", "10.0")
	registerFunc(&_audioDeviceCreateIOProcID, &_audioDeviceCreateIOProcIDErr, frameworkHandle, "AudioDeviceCreateIOProcID", "10.5")
	registerFunc(&_audioDeviceCreateIOProcIDWithBlock, &_audioDeviceCreateIOProcIDWithBlockErr, frameworkHandle, "AudioDeviceCreateIOProcIDWithBlock", "10.7")
	registerFunc(&_audioDeviceDestroyIOProcID, &_audioDeviceDestroyIOProcIDErr, frameworkHandle, "AudioDeviceDestroyIOProcID", "10.5")
	registerFunc(&_audioDeviceGetCurrentTime, &_audioDeviceGetCurrentTimeErr, frameworkHandle, "AudioDeviceGetCurrentTime", "10.0")
	registerFunc(&_audioDeviceGetNearestStartTime, &_audioDeviceGetNearestStartTimeErr, frameworkHandle, "AudioDeviceGetNearestStartTime", "10.3")
	registerFunc(&_audioDeviceGetProperty, &_audioDeviceGetPropertyErr, frameworkHandle, "AudioDeviceGetProperty", "10.0")
	registerFunc(&_audioDeviceGetPropertyInfo, &_audioDeviceGetPropertyInfoErr, frameworkHandle, "AudioDeviceGetPropertyInfo", "10.0")
	registerFunc(&_audioDeviceRead, &_audioDeviceReadErr, frameworkHandle, "AudioDeviceRead", "10.1")
	registerFunc(&_audioDeviceRemoveIOProc, &_audioDeviceRemoveIOProcErr, frameworkHandle, "AudioDeviceRemoveIOProc", "10.0")
	registerFunc(&_audioDeviceRemovePropertyListener, &_audioDeviceRemovePropertyListenerErr, frameworkHandle, "AudioDeviceRemovePropertyListener", "10.0")
	registerFunc(&_audioDeviceSetProperty, &_audioDeviceSetPropertyErr, frameworkHandle, "AudioDeviceSetProperty", "10.0")
	registerFunc(&_audioDeviceStart, &_audioDeviceStartErr, frameworkHandle, "AudioDeviceStart", "10.0")
	registerFunc(&_audioDeviceStartAtTime, &_audioDeviceStartAtTimeErr, frameworkHandle, "AudioDeviceStartAtTime", "10.3")
	registerFunc(&_audioDeviceStop, &_audioDeviceStopErr, frameworkHandle, "AudioDeviceStop", "10.0")
	registerFunc(&_audioDeviceTranslateTime, &_audioDeviceTranslateTimeErr, frameworkHandle, "AudioDeviceTranslateTime", "10.0")
	registerFunc(&_audioDriverPlugInClose, &_audioDriverPlugInCloseErr, frameworkHandle, "AudioDriverPlugInClose", "")
	registerFunc(&_audioDriverPlugInDeviceGetProperty, &_audioDriverPlugInDeviceGetPropertyErr, frameworkHandle, "AudioDriverPlugInDeviceGetProperty", "")
	registerFunc(&_audioDriverPlugInDeviceGetPropertyInfo, &_audioDriverPlugInDeviceGetPropertyInfoErr, frameworkHandle, "AudioDriverPlugInDeviceGetPropertyInfo", "")
	registerFunc(&_audioDriverPlugInDeviceSetProperty, &_audioDriverPlugInDeviceSetPropertyErr, frameworkHandle, "AudioDriverPlugInDeviceSetProperty", "")
	registerFunc(&_audioDriverPlugInOpen, &_audioDriverPlugInOpenErr, frameworkHandle, "AudioDriverPlugInOpen", "")
	registerFunc(&_audioDriverPlugInStreamGetProperty, &_audioDriverPlugInStreamGetPropertyErr, frameworkHandle, "AudioDriverPlugInStreamGetProperty", "")
	registerFunc(&_audioDriverPlugInStreamGetPropertyInfo, &_audioDriverPlugInStreamGetPropertyInfoErr, frameworkHandle, "AudioDriverPlugInStreamGetPropertyInfo", "")
	registerFunc(&_audioDriverPlugInStreamSetProperty, &_audioDriverPlugInStreamSetPropertyErr, frameworkHandle, "AudioDriverPlugInStreamSetProperty", "")
	registerFunc(&_audioGetCurrentHostTime, &_audioGetCurrentHostTimeErr, frameworkHandle, "AudioGetCurrentHostTime", "10.0")
	registerFunc(&_audioGetHostClockFrequency, &_audioGetHostClockFrequencyErr, frameworkHandle, "AudioGetHostClockFrequency", "10.0")
	registerFunc(&_audioGetHostClockMinimumTimeDelta, &_audioGetHostClockMinimumTimeDeltaErr, frameworkHandle, "AudioGetHostClockMinimumTimeDelta", "10.0")
	registerFunc(&_audioHardwareAddPropertyListener, &_audioHardwareAddPropertyListenerErr, frameworkHandle, "AudioHardwareAddPropertyListener", "10.0")
	registerFunc(&_audioHardwareAddRunLoopSource, &_audioHardwareAddRunLoopSourceErr, frameworkHandle, "AudioHardwareAddRunLoopSource", "10.3")
	registerFunc(&_audioHardwareCreateAggregateDevice, &_audioHardwareCreateAggregateDeviceErr, frameworkHandle, "AudioHardwareCreateAggregateDevice", "10.9")
	registerFunc(&_audioHardwareCreateProcessTap, &_audioHardwareCreateProcessTapErr, frameworkHandle, "AudioHardwareCreateProcessTap", "14.2")
	registerFunc(&_audioHardwareDestroyAggregateDevice, &_audioHardwareDestroyAggregateDeviceErr, frameworkHandle, "AudioHardwareDestroyAggregateDevice", "10.9")
	registerFunc(&_audioHardwareDestroyProcessTap, &_audioHardwareDestroyProcessTapErr, frameworkHandle, "AudioHardwareDestroyProcessTap", "14.2")
	registerFunc(&_audioHardwareGetProperty, &_audioHardwareGetPropertyErr, frameworkHandle, "AudioHardwareGetProperty", "10.0")
	registerFunc(&_audioHardwareGetPropertyInfo, &_audioHardwareGetPropertyInfoErr, frameworkHandle, "AudioHardwareGetPropertyInfo", "10.0")
	registerFunc(&_audioHardwareRemovePropertyListener, &_audioHardwareRemovePropertyListenerErr, frameworkHandle, "AudioHardwareRemovePropertyListener", "10.0")
	registerFunc(&_audioHardwareRemoveRunLoopSource, &_audioHardwareRemoveRunLoopSourceErr, frameworkHandle, "AudioHardwareRemoveRunLoopSource", "10.3")
	registerFunc(&_audioHardwareSetProperty, &_audioHardwareSetPropertyErr, frameworkHandle, "AudioHardwareSetProperty", "10.0")
	registerFunc(&_audioHardwareUnload, &_audioHardwareUnloadErr, frameworkHandle, "AudioHardwareUnload", "10.1")
	registerFunc(&_audioObjectAddPropertyListener, &_audioObjectAddPropertyListenerErr, frameworkHandle, "AudioObjectAddPropertyListener", "10.4")
	registerFunc(&_audioObjectAddPropertyListenerBlock, &_audioObjectAddPropertyListenerBlockErr, frameworkHandle, "AudioObjectAddPropertyListenerBlock", "10.7")
	registerFunc(&_audioObjectGetPropertyData, &_audioObjectGetPropertyDataErr, frameworkHandle, "AudioObjectGetPropertyData", "10.4")
	registerFunc(&_audioObjectGetPropertyDataSize, &_audioObjectGetPropertyDataSizeErr, frameworkHandle, "AudioObjectGetPropertyDataSize", "10.4")
	registerFunc(&_audioObjectHasProperty, &_audioObjectHasPropertyErr, frameworkHandle, "AudioObjectHasProperty", "10.4")
	registerFunc(&_audioObjectIsPropertySettable, &_audioObjectIsPropertySettableErr, frameworkHandle, "AudioObjectIsPropertySettable", "10.4")
	registerFunc(&_audioObjectRemovePropertyListener, &_audioObjectRemovePropertyListenerErr, frameworkHandle, "AudioObjectRemovePropertyListener", "10.4")
	registerFunc(&_audioObjectRemovePropertyListenerBlock, &_audioObjectRemovePropertyListenerBlockErr, frameworkHandle, "AudioObjectRemovePropertyListenerBlock", "10.7")
	registerFunc(&_audioObjectSetPropertyData, &_audioObjectSetPropertyDataErr, frameworkHandle, "AudioObjectSetPropertyData", "10.4")
	registerFunc(&_audioObjectShow, &_audioObjectShowErr, frameworkHandle, "AudioObjectShow", "10.4")
	registerFunc(&_audioStreamAddPropertyListener, &_audioStreamAddPropertyListenerErr, frameworkHandle, "AudioStreamAddPropertyListener", "10.1")
	registerFunc(&_audioStreamGetProperty, &_audioStreamGetPropertyErr, frameworkHandle, "AudioStreamGetProperty", "10.1")
	registerFunc(&_audioStreamGetPropertyInfo, &_audioStreamGetPropertyInfoErr, frameworkHandle, "AudioStreamGetPropertyInfo", "10.1")
	registerFunc(&_audioStreamRemovePropertyListener, &_audioStreamRemovePropertyListenerErr, frameworkHandle, "AudioStreamRemovePropertyListener", "10.1")
	registerFunc(&_audioStreamSetProperty, &_audioStreamSetPropertyErr, frameworkHandle, "AudioStreamSetProperty", "10.1")
}
