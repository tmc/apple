// Code generated from Apple documentation for AudioToolbox. DO NOT EDIT.

package audiotoolbox

import (
	"fmt"
	"math"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/coreaudio"
	"github.com/tmc/apple/coreaudiotypes"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coremidi"
	"github.com/tmc/apple/coreservices"
	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/internal/appleffi"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/os"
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
		return fmt.Sprintf("AudioToolbox: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("AudioToolbox: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("AudioToolbox: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("AudioToolbox: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in AudioToolbox, whether or not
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
		return 0, fmt.Errorf("AudioToolbox: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the AudioToolbox C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the AudioToolbox C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the AudioToolbox symbol name into fptr, which must be a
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
			err = fmt.Errorf("AudioToolbox: bind symbol %s: %v", name, r)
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

var _aUEventListenerAddEventTypeSymbol uintptr
var _aUEventListenerAddEventTypeErr error

// TryAUEventListenerAddEventType is like [AUEventListenerAddEventType] but returns an error
// instead of panicking if AUEventListenerAddEventType is unavailable at run time.
func TryAUEventListenerAddEventType(inListener AUEventListenerRef, inObject unsafe.Pointer, inEvent *AudioUnitEvent) (int32, error) {
	if _aUEventListenerAddEventTypeSymbol == 0 {
		return 0, symbolCallError("AUEventListenerAddEventType", "10.3", _aUEventListenerAddEventTypeErr)
	}
	_r1 := appleffi.Call3(_aUEventListenerAddEventTypeSymbol, uintptr(inListener), uintptr(inObject), uintptr(unsafe.Pointer(inEvent)))
	return int32(_r1), nil
}

// AUEventListenerAddEventType.
//
// It panics if AUEventListenerAddEventType is unavailable at run time;
// use [TryAUEventListenerAddEventType] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUEventListenerAddEventType(_:_:_:)
func AUEventListenerAddEventType(inListener AUEventListenerRef, inObject unsafe.Pointer, inEvent *AudioUnitEvent) int32 {
	result, callErr := TryAUEventListenerAddEventType(inListener, inObject, inEvent)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUEventListenerCreate func(inProc AUEventListenerProc, inUserData unsafe.Pointer, inRunLoop corefoundation.CFRunLoopRef, inRunLoopMode corefoundation.CFStringRef, inNotificationInterval float32, inValueChangeGranularity float32, outListener *AUEventListenerRef) int32
var _aUEventListenerCreateErr error

// TryAUEventListenerCreate is like [AUEventListenerCreate] but returns an error
// instead of panicking if AUEventListenerCreate is unavailable at run time.
func TryAUEventListenerCreate(inProc AUEventListenerProc, inUserData unsafe.Pointer, inRunLoop corefoundation.CFRunLoopRef, inRunLoopMode corefoundation.CFStringRef, inNotificationInterval float32, inValueChangeGranularity float32, outListener *AUEventListenerRef) (int32, error) {
	if _aUEventListenerCreate == nil {
		return 0, symbolCallError("AUEventListenerCreate", "10.3", _aUEventListenerCreateErr)
	}
	return _aUEventListenerCreate(inProc, inUserData, inRunLoop, inRunLoopMode, inNotificationInterval, inValueChangeGranularity, outListener), nil
}

// AUEventListenerCreate.
//
// It panics if AUEventListenerCreate is unavailable at run time;
// use [TryAUEventListenerCreate] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUEventListenerCreate(_:_:_:_:_:_:_:)
func AUEventListenerCreate(inProc AUEventListenerProc, inUserData unsafe.Pointer, inRunLoop corefoundation.CFRunLoopRef, inRunLoopMode corefoundation.CFStringRef, inNotificationInterval float32, inValueChangeGranularity float32, outListener *AUEventListenerRef) int32 {
	result, callErr := TryAUEventListenerCreate(inProc, inUserData, inRunLoop, inRunLoopMode, inNotificationInterval, inValueChangeGranularity, outListener)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUEventListenerCreateWithDispatchQueue func(outListener *AUEventListenerRef, inNotificationInterval float32, inValueChangeGranularity float32, inDispatchQueue uintptr, inBlock unsafe.Pointer) int32
var _aUEventListenerCreateWithDispatchQueueErr error

// TryAUEventListenerCreateWithDispatchQueue is like [AUEventListenerCreateWithDispatchQueue] but returns an error
// instead of panicking if AUEventListenerCreateWithDispatchQueue is unavailable at run time.
func TryAUEventListenerCreateWithDispatchQueue(outListener *AUEventListenerRef, inNotificationInterval float32, inValueChangeGranularity float32, inDispatchQueue dispatch.Queue, inBlock AUEventListenerBlock) (int32, error) {
	if _aUEventListenerCreateWithDispatchQueue == nil {
		return 0, symbolCallError("AUEventListenerCreateWithDispatchQueue", "10.6", _aUEventListenerCreateWithDispatchQueueErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 unsafe.Pointer, blockArg1 *AudioUnitEvent, blockArg2 uint64, blockArg3 float32) {
		inBlock(blockArg0, blockArg1, blockArg2, blockArg3)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _aUEventListenerCreateWithDispatchQueue(outListener, inNotificationInterval, inValueChangeGranularity, uintptr(inDispatchQueue.Handle()), _block0), nil
}

// AUEventListenerCreateWithDispatchQueue.
//
// It panics if AUEventListenerCreateWithDispatchQueue is unavailable at run time;
// use [TryAUEventListenerCreateWithDispatchQueue] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUEventListenerCreateWithDispatchQueue(_:_:_:_:_:)
func AUEventListenerCreateWithDispatchQueue(outListener *AUEventListenerRef, inNotificationInterval float32, inValueChangeGranularity float32, inDispatchQueue dispatch.Queue, inBlock AUEventListenerBlock) int32 {
	result, callErr := TryAUEventListenerCreateWithDispatchQueue(outListener, inNotificationInterval, inValueChangeGranularity, inDispatchQueue, inBlock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUEventListenerNotifySymbol uintptr
var _aUEventListenerNotifyErr error

// TryAUEventListenerNotify is like [AUEventListenerNotify] but returns an error
// instead of panicking if AUEventListenerNotify is unavailable at run time.
func TryAUEventListenerNotify(inSendingListener AUEventListenerRef, inSendingObject unsafe.Pointer, inEvent *AudioUnitEvent) (int32, error) {
	if _aUEventListenerNotifySymbol == 0 {
		return 0, symbolCallError("AUEventListenerNotify", "10.3", _aUEventListenerNotifyErr)
	}
	_r1 := appleffi.Call3(_aUEventListenerNotifySymbol, uintptr(inSendingListener), uintptr(inSendingObject), uintptr(unsafe.Pointer(inEvent)))
	return int32(_r1), nil
}

// AUEventListenerNotify.
//
// It panics if AUEventListenerNotify is unavailable at run time;
// use [TryAUEventListenerNotify] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUEventListenerNotify(_:_:_:)
func AUEventListenerNotify(inSendingListener AUEventListenerRef, inSendingObject unsafe.Pointer, inEvent *AudioUnitEvent) int32 {
	result, callErr := TryAUEventListenerNotify(inSendingListener, inSendingObject, inEvent)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUEventListenerRemoveEventTypeSymbol uintptr
var _aUEventListenerRemoveEventTypeErr error

// TryAUEventListenerRemoveEventType is like [AUEventListenerRemoveEventType] but returns an error
// instead of panicking if AUEventListenerRemoveEventType is unavailable at run time.
func TryAUEventListenerRemoveEventType(inListener AUEventListenerRef, inObject unsafe.Pointer, inEvent *AudioUnitEvent) (int32, error) {
	if _aUEventListenerRemoveEventTypeSymbol == 0 {
		return 0, symbolCallError("AUEventListenerRemoveEventType", "10.3", _aUEventListenerRemoveEventTypeErr)
	}
	_r1 := appleffi.Call3(_aUEventListenerRemoveEventTypeSymbol, uintptr(inListener), uintptr(inObject), uintptr(unsafe.Pointer(inEvent)))
	return int32(_r1), nil
}

// AUEventListenerRemoveEventType.
//
// It panics if AUEventListenerRemoveEventType is unavailable at run time;
// use [TryAUEventListenerRemoveEventType] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUEventListenerRemoveEventType(_:_:_:)
func AUEventListenerRemoveEventType(inListener AUEventListenerRef, inObject unsafe.Pointer, inEvent *AudioUnitEvent) int32 {
	result, callErr := TryAUEventListenerRemoveEventType(inListener, inObject, inEvent)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphAddNodeSymbol uintptr
var _aUGraphAddNodeErr error

// TryAUGraphAddNode is like [AUGraphAddNode] but returns an error
// instead of panicking if AUGraphAddNode is unavailable at run time.
func TryAUGraphAddNode(inGraph AUGraph, inDescription *AudioComponentDescription, outNode *AUNode) (int32, error) {
	if _aUGraphAddNodeSymbol == 0 {
		return 0, symbolCallError("AUGraphAddNode", "10.5", _aUGraphAddNodeErr)
	}
	_r1 := appleffi.Call3(_aUGraphAddNodeSymbol, uintptr(inGraph), uintptr(unsafe.Pointer(inDescription)), uintptr(unsafe.Pointer(outNode)))
	return int32(_r1), nil
}

// AUGraphAddNode adds a node to an audio processing graph.
//
// It panics if AUGraphAddNode is unavailable at run time;
// use [TryAUGraphAddNode] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphAddNode(_:_:_:)
func AUGraphAddNode(inGraph AUGraph, inDescription *AudioComponentDescription, outNode *AUNode) int32 {
	result, callErr := TryAUGraphAddNode(inGraph, inDescription, outNode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphAddRenderNotify func(inGraph AUGraph, inCallback AURenderCallback, inRefCon unsafe.Pointer) int32
var _aUGraphAddRenderNotifyErr error

// TryAUGraphAddRenderNotify is like [AUGraphAddRenderNotify] but returns an error
// instead of panicking if AUGraphAddRenderNotify is unavailable at run time.
func TryAUGraphAddRenderNotify(inGraph AUGraph, inCallback AURenderCallback, inRefCon unsafe.Pointer) (int32, error) {
	if _aUGraphAddRenderNotify == nil {
		return 0, symbolCallError("AUGraphAddRenderNotify", "10.2", _aUGraphAddRenderNotifyErr)
	}
	return _aUGraphAddRenderNotify(inGraph, inCallback, inRefCon), nil
}

// AUGraphAddRenderNotify adds a render notification callback to an audio processing graph.
//
// It panics if AUGraphAddRenderNotify is unavailable at run time;
// use [TryAUGraphAddRenderNotify] to get an error instead.
//
// Introduced in macOS 10.2.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphAddRenderNotify(_:_:_:)
func AUGraphAddRenderNotify(inGraph AUGraph, inCallback AURenderCallback, inRefCon unsafe.Pointer) int32 {
	result, callErr := TryAUGraphAddRenderNotify(inGraph, inCallback, inRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphClearConnectionsSymbol uintptr
var _aUGraphClearConnectionsErr error

// TryAUGraphClearConnections is like [AUGraphClearConnections] but returns an error
// instead of panicking if AUGraphClearConnections is unavailable at run time.
func TryAUGraphClearConnections(inGraph AUGraph) (int32, error) {
	if _aUGraphClearConnectionsSymbol == 0 {
		return 0, symbolCallError("AUGraphClearConnections", "10.0", _aUGraphClearConnectionsErr)
	}
	_r1 := appleffi.Call1(_aUGraphClearConnectionsSymbol, uintptr(inGraph))
	return int32(_r1), nil
}

// AUGraphClearConnections clears all of the interactions in an audio unit processing graph.
//
// It panics if AUGraphClearConnections is unavailable at run time;
// use [TryAUGraphClearConnections] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphClearConnections(_:)
func AUGraphClearConnections(inGraph AUGraph) int32 {
	result, callErr := TryAUGraphClearConnections(inGraph)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphCloseSymbol uintptr
var _aUGraphCloseErr error

// TryAUGraphClose is like [AUGraphClose] but returns an error
// instead of panicking if AUGraphClose is unavailable at run time.
func TryAUGraphClose(inGraph AUGraph) (int32, error) {
	if _aUGraphCloseSymbol == 0 {
		return 0, symbolCallError("AUGraphClose", "10.0", _aUGraphCloseErr)
	}
	_r1 := appleffi.Call1(_aUGraphCloseSymbol, uintptr(inGraph))
	return int32(_r1), nil
}

// AUGraphClose closes an audio unit processing graph.
//
// It panics if AUGraphClose is unavailable at run time;
// use [TryAUGraphClose] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphClose(_:)
func AUGraphClose(inGraph AUGraph) int32 {
	result, callErr := TryAUGraphClose(inGraph)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphConnectNodeInputSymbol uintptr
var _aUGraphConnectNodeInputErr error

// TryAUGraphConnectNodeInput is like [AUGraphConnectNodeInput] but returns an error
// instead of panicking if AUGraphConnectNodeInput is unavailable at run time.
func TryAUGraphConnectNodeInput(inGraph AUGraph, inSourceNode AUNode, inSourceOutputNumber uint32, inDestNode AUNode, inDestInputNumber uint32) (int32, error) {
	if _aUGraphConnectNodeInputSymbol == 0 {
		return 0, symbolCallError("AUGraphConnectNodeInput", "10.0", _aUGraphConnectNodeInputErr)
	}
	_r1 := appleffi.Call5(_aUGraphConnectNodeInputSymbol, uintptr(inGraph), uintptr(inSourceNode), uintptr(inSourceOutputNumber), uintptr(inDestNode), uintptr(inDestInputNumber))
	return int32(_r1), nil
}

// AUGraphConnectNodeInput connects one node’s output to another node’s input.
//
// It panics if AUGraphConnectNodeInput is unavailable at run time;
// use [TryAUGraphConnectNodeInput] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphConnectNodeInput(_:_:_:_:_:)
func AUGraphConnectNodeInput(inGraph AUGraph, inSourceNode AUNode, inSourceOutputNumber uint32, inDestNode AUNode, inDestInputNumber uint32) int32 {
	result, callErr := TryAUGraphConnectNodeInput(inGraph, inSourceNode, inSourceOutputNumber, inDestNode, inDestInputNumber)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphCountNodeConnectionsSymbol uintptr
var _aUGraphCountNodeConnectionsErr error

// TryAUGraphCountNodeConnections is like [AUGraphCountNodeConnections] but returns an error
// instead of panicking if AUGraphCountNodeConnections is unavailable at run time.
func TryAUGraphCountNodeConnections(inGraph AUGraph, inNode AUNode, outNumConnections *uint32) (int32, error) {
	if _aUGraphCountNodeConnectionsSymbol == 0 {
		return 0, symbolCallError("AUGraphCountNodeConnections", "10.3", _aUGraphCountNodeConnectionsErr)
	}
	_r1 := appleffi.Call3(_aUGraphCountNodeConnectionsSymbol, uintptr(inGraph), uintptr(inNode), uintptr(unsafe.Pointer(outNumConnections)))
	return int32(_r1), nil
}

// AUGraphCountNodeConnections deprecated in OS X v10.5.
//
// It panics if AUGraphCountNodeConnections is unavailable at run time;
// use [TryAUGraphCountNodeConnections] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphCountNodeConnections
func AUGraphCountNodeConnections(inGraph AUGraph, inNode AUNode, outNumConnections *uint32) int32 {
	result, callErr := TryAUGraphCountNodeConnections(inGraph, inNode, outNumConnections)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphCountNodeInteractionsSymbol uintptr
var _aUGraphCountNodeInteractionsErr error

// TryAUGraphCountNodeInteractions is like [AUGraphCountNodeInteractions] but returns an error
// instead of panicking if AUGraphCountNodeInteractions is unavailable at run time.
func TryAUGraphCountNodeInteractions(inGraph AUGraph, inNode AUNode, outNumInteractions *uint32) (int32, error) {
	if _aUGraphCountNodeInteractionsSymbol == 0 {
		return 0, symbolCallError("AUGraphCountNodeInteractions", "10.5", _aUGraphCountNodeInteractionsErr)
	}
	_r1 := appleffi.Call3(_aUGraphCountNodeInteractionsSymbol, uintptr(inGraph), uintptr(inNode), uintptr(unsafe.Pointer(outNumInteractions)))
	return int32(_r1), nil
}

// AUGraphCountNodeInteractions retrieves the number of interactions of an audio processing graph’s node.
//
// It panics if AUGraphCountNodeInteractions is unavailable at run time;
// use [TryAUGraphCountNodeInteractions] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphCountNodeInteractions(_:_:_:)
func AUGraphCountNodeInteractions(inGraph AUGraph, inNode AUNode, outNumInteractions *uint32) int32 {
	result, callErr := TryAUGraphCountNodeInteractions(inGraph, inNode, outNumInteractions)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphDisconnectNodeInputSymbol uintptr
var _aUGraphDisconnectNodeInputErr error

// TryAUGraphDisconnectNodeInput is like [AUGraphDisconnectNodeInput] but returns an error
// instead of panicking if AUGraphDisconnectNodeInput is unavailable at run time.
func TryAUGraphDisconnectNodeInput(inGraph AUGraph, inDestNode AUNode, inDestInputNumber uint32) (int32, error) {
	if _aUGraphDisconnectNodeInputSymbol == 0 {
		return 0, symbolCallError("AUGraphDisconnectNodeInput", "10.0", _aUGraphDisconnectNodeInputErr)
	}
	_r1 := appleffi.Call3(_aUGraphDisconnectNodeInputSymbol, uintptr(inGraph), uintptr(inDestNode), uintptr(inDestInputNumber))
	return int32(_r1), nil
}

// AUGraphDisconnectNodeInput disconnects a node’s input.
//
// It panics if AUGraphDisconnectNodeInput is unavailable at run time;
// use [TryAUGraphDisconnectNodeInput] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphDisconnectNodeInput(_:_:_:)
func AUGraphDisconnectNodeInput(inGraph AUGraph, inDestNode AUNode, inDestInputNumber uint32) int32 {
	result, callErr := TryAUGraphDisconnectNodeInput(inGraph, inDestNode, inDestInputNumber)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphGetCPULoadSymbol uintptr
var _aUGraphGetCPULoadErr error

// TryAUGraphGetCPULoad is like [AUGraphGetCPULoad] but returns an error
// instead of panicking if AUGraphGetCPULoad is unavailable at run time.
func TryAUGraphGetCPULoad(inGraph AUGraph, outAverageCPULoad *float32) (int32, error) {
	if _aUGraphGetCPULoadSymbol == 0 {
		return 0, symbolCallError("AUGraphGetCPULoad", "10.1", _aUGraphGetCPULoadErr)
	}
	_r1 := appleffi.Call2(_aUGraphGetCPULoadSymbol, uintptr(inGraph), uintptr(unsafe.Pointer(outAverageCPULoad)))
	return int32(_r1), nil
}

// AUGraphGetCPULoad obtains the short-term running average of the current CPU load of the audio processing graph.
//
// It panics if AUGraphGetCPULoad is unavailable at run time;
// use [TryAUGraphGetCPULoad] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphGetCPULoad(_:_:)
func AUGraphGetCPULoad(inGraph AUGraph, outAverageCPULoad *float32) int32 {
	result, callErr := TryAUGraphGetCPULoad(inGraph, outAverageCPULoad)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphGetConnectionInfoSymbol uintptr
var _aUGraphGetConnectionInfoErr error

// TryAUGraphGetConnectionInfo is like [AUGraphGetConnectionInfo] but returns an error
// instead of panicking if AUGraphGetConnectionInfo is unavailable at run time.
func TryAUGraphGetConnectionInfo(inGraph AUGraph, inConnectionIndex uint32, outSourceNode *AUNode, outSourceOutputNumber *uint32, outDestNode *AUNode, outDestInputNumber *uint32) (int32, error) {
	if _aUGraphGetConnectionInfoSymbol == 0 {
		return 0, symbolCallError("AUGraphGetConnectionInfo", "10.1", _aUGraphGetConnectionInfoErr)
	}
	_r1 := appleffi.Call6(_aUGraphGetConnectionInfoSymbol, uintptr(inGraph), uintptr(inConnectionIndex), uintptr(unsafe.Pointer(outSourceNode)), uintptr(unsafe.Pointer(outSourceOutputNumber)), uintptr(unsafe.Pointer(outDestNode)), uintptr(unsafe.Pointer(outDestInputNumber)))
	return int32(_r1), nil
}

// AUGraphGetConnectionInfo deprecated in OS X v10.5.
//
// It panics if AUGraphGetConnectionInfo is unavailable at run time;
// use [TryAUGraphGetConnectionInfo] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphGetConnectionInfo
func AUGraphGetConnectionInfo(inGraph AUGraph, inConnectionIndex uint32, outSourceNode *AUNode, outSourceOutputNumber *uint32, outDestNode *AUNode, outDestInputNumber *uint32) int32 {
	result, callErr := TryAUGraphGetConnectionInfo(inGraph, inConnectionIndex, outSourceNode, outSourceOutputNumber, outDestNode, outDestInputNumber)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphGetIndNodeSymbol uintptr
var _aUGraphGetIndNodeErr error

// TryAUGraphGetIndNode is like [AUGraphGetIndNode] but returns an error
// instead of panicking if AUGraphGetIndNode is unavailable at run time.
func TryAUGraphGetIndNode(inGraph AUGraph, inIndex uint32, outNode *AUNode) (int32, error) {
	if _aUGraphGetIndNodeSymbol == 0 {
		return 0, symbolCallError("AUGraphGetIndNode", "10.0", _aUGraphGetIndNodeErr)
	}
	_r1 := appleffi.Call3(_aUGraphGetIndNodeSymbol, uintptr(inGraph), uintptr(inIndex), uintptr(unsafe.Pointer(outNode)))
	return int32(_r1), nil
}

// AUGraphGetIndNode gets the audio processing graph node at a given index.
//
// It panics if AUGraphGetIndNode is unavailable at run time;
// use [TryAUGraphGetIndNode] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphGetIndNode(_:_:_:)
func AUGraphGetIndNode(inGraph AUGraph, inIndex uint32, outNode *AUNode) int32 {
	result, callErr := TryAUGraphGetIndNode(inGraph, inIndex, outNode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphGetInteractionInfoSymbol uintptr
var _aUGraphGetInteractionInfoErr error

// TryAUGraphGetInteractionInfo is like [AUGraphGetInteractionInfo] but returns an error
// instead of panicking if AUGraphGetInteractionInfo is unavailable at run time.
func TryAUGraphGetInteractionInfo(inGraph AUGraph, inInteractionIndex uint32, outInteraction *AUNodeInteraction) (int32, error) {
	if _aUGraphGetInteractionInfoSymbol == 0 {
		return 0, symbolCallError("AUGraphGetInteractionInfo", "10.5", _aUGraphGetInteractionInfoErr)
	}
	_r1 := appleffi.Call3(_aUGraphGetInteractionInfoSymbol, uintptr(inGraph), uintptr(inInteractionIndex), uintptr(unsafe.Pointer(outInteraction)))
	return int32(_r1), nil
}

// AUGraphGetInteractionInfo retrieves information about a particular interaction in an audio processing graph.
//
// It panics if AUGraphGetInteractionInfo is unavailable at run time;
// use [TryAUGraphGetInteractionInfo] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphGetInteractionInfo(_:_:_:)
func AUGraphGetInteractionInfo(inGraph AUGraph, inInteractionIndex uint32, outInteraction *AUNodeInteraction) int32 {
	result, callErr := TryAUGraphGetInteractionInfo(inGraph, inInteractionIndex, outInteraction)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphGetMaxCPULoadSymbol uintptr
var _aUGraphGetMaxCPULoadErr error

// TryAUGraphGetMaxCPULoad is like [AUGraphGetMaxCPULoad] but returns an error
// instead of panicking if AUGraphGetMaxCPULoad is unavailable at run time.
func TryAUGraphGetMaxCPULoad(inGraph AUGraph, outMaxLoad *float32) (int32, error) {
	if _aUGraphGetMaxCPULoadSymbol == 0 {
		return 0, symbolCallError("AUGraphGetMaxCPULoad", "10.3", _aUGraphGetMaxCPULoadErr)
	}
	_r1 := appleffi.Call2(_aUGraphGetMaxCPULoadSymbol, uintptr(inGraph), uintptr(unsafe.Pointer(outMaxLoad)))
	return int32(_r1), nil
}

// AUGraphGetMaxCPULoad obtains the maximum CPU load of an audio processing graph since this call was last made or since the graph was last started.
//
// It panics if AUGraphGetMaxCPULoad is unavailable at run time;
// use [TryAUGraphGetMaxCPULoad] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphGetMaxCPULoad(_:_:)
func AUGraphGetMaxCPULoad(inGraph AUGraph, outMaxLoad *float32) int32 {
	result, callErr := TryAUGraphGetMaxCPULoad(inGraph, outMaxLoad)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphGetNodeConnectionsSymbol uintptr
var _aUGraphGetNodeConnectionsErr error

// TryAUGraphGetNodeConnections is like [AUGraphGetNodeConnections] but returns an error
// instead of panicking if AUGraphGetNodeConnections is unavailable at run time.
func TryAUGraphGetNodeConnections(inGraph AUGraph, inNode AUNode, outConnections *AudioUnitNodeConnection, ioNumConnections *uint32) (int32, error) {
	if _aUGraphGetNodeConnectionsSymbol == 0 {
		return 0, symbolCallError("AUGraphGetNodeConnections", "10.3", _aUGraphGetNodeConnectionsErr)
	}
	_r1 := appleffi.Call4(_aUGraphGetNodeConnectionsSymbol, uintptr(inGraph), uintptr(inNode), uintptr(unsafe.Pointer(outConnections)), uintptr(unsafe.Pointer(ioNumConnections)))
	return int32(_r1), nil
}

// AUGraphGetNodeConnections deprecated in OS X v10.5.
//
// It panics if AUGraphGetNodeConnections is unavailable at run time;
// use [TryAUGraphGetNodeConnections] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphGetNodeConnections
func AUGraphGetNodeConnections(inGraph AUGraph, inNode AUNode, outConnections *AudioUnitNodeConnection, ioNumConnections *uint32) int32 {
	result, callErr := TryAUGraphGetNodeConnections(inGraph, inNode, outConnections, ioNumConnections)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphGetNodeCountSymbol uintptr
var _aUGraphGetNodeCountErr error

// TryAUGraphGetNodeCount is like [AUGraphGetNodeCount] but returns an error
// instead of panicking if AUGraphGetNodeCount is unavailable at run time.
func TryAUGraphGetNodeCount(inGraph AUGraph, outNumberOfNodes *uint32) (int32, error) {
	if _aUGraphGetNodeCountSymbol == 0 {
		return 0, symbolCallError("AUGraphGetNodeCount", "10.0", _aUGraphGetNodeCountErr)
	}
	_r1 := appleffi.Call2(_aUGraphGetNodeCountSymbol, uintptr(inGraph), uintptr(unsafe.Pointer(outNumberOfNodes)))
	return int32(_r1), nil
}

// AUGraphGetNodeCount the number of nodes in an audio processing graph.
//
// It panics if AUGraphGetNodeCount is unavailable at run time;
// use [TryAUGraphGetNodeCount] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphGetNodeCount(_:_:)
func AUGraphGetNodeCount(inGraph AUGraph, outNumberOfNodes *uint32) int32 {
	result, callErr := TryAUGraphGetNodeCount(inGraph, outNumberOfNodes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphGetNodeInfo func(inGraph AUGraph, inNode AUNode, outDescription uintptr, outClassDataSize *uint32, outClassData unsafe.Pointer, outAudioUnit AudioUnit) int32
var _aUGraphGetNodeInfoErr error

// TryAUGraphGetNodeInfo is like [AUGraphGetNodeInfo] but returns an error
// instead of panicking if AUGraphGetNodeInfo is unavailable at run time.
func TryAUGraphGetNodeInfo(inGraph AUGraph, inNode AUNode, outDescription uintptr, outClassDataSize *uint32, outClassData unsafe.Pointer, outAudioUnit AudioUnit) (int32, error) {
	if _aUGraphGetNodeInfo == nil {
		return 0, symbolCallError("AUGraphGetNodeInfo", "10.0", _aUGraphGetNodeInfoErr)
	}
	return _aUGraphGetNodeInfo(inGraph, inNode, outDescription, outClassDataSize, outClassData, outAudioUnit), nil
}

// AUGraphGetNodeInfo deprecated in OS X v10.5.
//
// It panics if AUGraphGetNodeInfo is unavailable at run time;
// use [TryAUGraphGetNodeInfo] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphGetNodeInfo
func AUGraphGetNodeInfo(inGraph AUGraph, inNode AUNode, outDescription uintptr, outClassDataSize *uint32, outClassData unsafe.Pointer, outAudioUnit AudioUnit) int32 {
	result, callErr := TryAUGraphGetNodeInfo(inGraph, inNode, outDescription, outClassDataSize, outClassData, outAudioUnit)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphGetNodeInfoSubGraphSymbol uintptr
var _aUGraphGetNodeInfoSubGraphErr error

// TryAUGraphGetNodeInfoSubGraph is like [AUGraphGetNodeInfoSubGraph] but returns an error
// instead of panicking if AUGraphGetNodeInfoSubGraph is unavailable at run time.
func TryAUGraphGetNodeInfoSubGraph(inGraph AUGraph, inNode AUNode, outSubGraph *AUGraph) (int32, error) {
	if _aUGraphGetNodeInfoSubGraphSymbol == 0 {
		return 0, symbolCallError("AUGraphGetNodeInfoSubGraph", "10.2", _aUGraphGetNodeInfoSubGraphErr)
	}
	_r1 := appleffi.Call3(_aUGraphGetNodeInfoSubGraphSymbol, uintptr(inGraph), uintptr(inNode), uintptr(unsafe.Pointer(outSubGraph)))
	return int32(_r1), nil
}

// AUGraphGetNodeInfoSubGraph gets the audio processing subgraph object represented by a node.
//
// It panics if AUGraphGetNodeInfoSubGraph is unavailable at run time;
// use [TryAUGraphGetNodeInfoSubGraph] to get an error instead.
//
// Introduced in macOS 10.2.
//
// Deprecated: Deprecated since macOS 27.0. no longer supported
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphGetNodeInfoSubGraph(_:_:_:)
func AUGraphGetNodeInfoSubGraph(inGraph AUGraph, inNode AUNode, outSubGraph *AUGraph) int32 {
	result, callErr := TryAUGraphGetNodeInfoSubGraph(inGraph, inNode, outSubGraph)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphGetNodeInteractionsSymbol uintptr
var _aUGraphGetNodeInteractionsErr error

// TryAUGraphGetNodeInteractions is like [AUGraphGetNodeInteractions] but returns an error
// instead of panicking if AUGraphGetNodeInteractions is unavailable at run time.
func TryAUGraphGetNodeInteractions(inGraph AUGraph, inNode AUNode, ioNumInteractions *uint32, outInteractions *AUNodeInteraction) (int32, error) {
	if _aUGraphGetNodeInteractionsSymbol == 0 {
		return 0, symbolCallError("AUGraphGetNodeInteractions", "10.5", _aUGraphGetNodeInteractionsErr)
	}
	_r1 := appleffi.Call4(_aUGraphGetNodeInteractionsSymbol, uintptr(inGraph), uintptr(inNode), uintptr(unsafe.Pointer(ioNumInteractions)), uintptr(unsafe.Pointer(outInteractions)))
	return int32(_r1), nil
}

// AUGraphGetNodeInteractions retrieves information about the interactions in an audio processing graph for a given node.
//
// It panics if AUGraphGetNodeInteractions is unavailable at run time;
// use [TryAUGraphGetNodeInteractions] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphGetNodeInteractions(_:_:_:_:)
func AUGraphGetNodeInteractions(inGraph AUGraph, inNode AUNode, ioNumInteractions *uint32, outInteractions *AUNodeInteraction) int32 {
	result, callErr := TryAUGraphGetNodeInteractions(inGraph, inNode, ioNumInteractions, outInteractions)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphGetNumberOfConnectionsSymbol uintptr
var _aUGraphGetNumberOfConnectionsErr error

// TryAUGraphGetNumberOfConnections is like [AUGraphGetNumberOfConnections] but returns an error
// instead of panicking if AUGraphGetNumberOfConnections is unavailable at run time.
func TryAUGraphGetNumberOfConnections(inGraph AUGraph, outNumConnections *uint32) (int32, error) {
	if _aUGraphGetNumberOfConnectionsSymbol == 0 {
		return 0, symbolCallError("AUGraphGetNumberOfConnections", "10.1", _aUGraphGetNumberOfConnectionsErr)
	}
	_r1 := appleffi.Call2(_aUGraphGetNumberOfConnectionsSymbol, uintptr(inGraph), uintptr(unsafe.Pointer(outNumConnections)))
	return int32(_r1), nil
}

// AUGraphGetNumberOfConnections deprecated in OS X v10.5.
//
// It panics if AUGraphGetNumberOfConnections is unavailable at run time;
// use [TryAUGraphGetNumberOfConnections] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphGetNumberOfConnections
func AUGraphGetNumberOfConnections(inGraph AUGraph, outNumConnections *uint32) int32 {
	result, callErr := TryAUGraphGetNumberOfConnections(inGraph, outNumConnections)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphGetNumberOfInteractionsSymbol uintptr
var _aUGraphGetNumberOfInteractionsErr error

// TryAUGraphGetNumberOfInteractions is like [AUGraphGetNumberOfInteractions] but returns an error
// instead of panicking if AUGraphGetNumberOfInteractions is unavailable at run time.
func TryAUGraphGetNumberOfInteractions(inGraph AUGraph, outNumInteractions *uint32) (int32, error) {
	if _aUGraphGetNumberOfInteractionsSymbol == 0 {
		return 0, symbolCallError("AUGraphGetNumberOfInteractions", "10.5", _aUGraphGetNumberOfInteractionsErr)
	}
	_r1 := appleffi.Call2(_aUGraphGetNumberOfInteractionsSymbol, uintptr(inGraph), uintptr(unsafe.Pointer(outNumInteractions)))
	return int32(_r1), nil
}

// AUGraphGetNumberOfInteractions retrieves the number of interactions for an audio processing graph.
//
// It panics if AUGraphGetNumberOfInteractions is unavailable at run time;
// use [TryAUGraphGetNumberOfInteractions] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphGetNumberOfInteractions(_:_:)
func AUGraphGetNumberOfInteractions(inGraph AUGraph, outNumInteractions *uint32) int32 {
	result, callErr := TryAUGraphGetNumberOfInteractions(inGraph, outNumInteractions)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphInitializeSymbol uintptr
var _aUGraphInitializeErr error

// TryAUGraphInitialize is like [AUGraphInitialize] but returns an error
// instead of panicking if AUGraphInitialize is unavailable at run time.
func TryAUGraphInitialize(inGraph AUGraph) (int32, error) {
	if _aUGraphInitializeSymbol == 0 {
		return 0, symbolCallError("AUGraphInitialize", "10.0", _aUGraphInitializeErr)
	}
	_r1 := appleffi.Call1(_aUGraphInitializeSymbol, uintptr(inGraph))
	return int32(_r1), nil
}

// AUGraphInitialize initializes an audio processing graph.
//
// It panics if AUGraphInitialize is unavailable at run time;
// use [TryAUGraphInitialize] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphInitialize(_:)
func AUGraphInitialize(inGraph AUGraph) int32 {
	result, callErr := TryAUGraphInitialize(inGraph)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphIsInitializedSymbol uintptr
var _aUGraphIsInitializedErr error

// TryAUGraphIsInitialized is like [AUGraphIsInitialized] but returns an error
// instead of panicking if AUGraphIsInitialized is unavailable at run time.
func TryAUGraphIsInitialized(inGraph AUGraph, outIsInitialized *bool) (int32, error) {
	if _aUGraphIsInitializedSymbol == 0 {
		return 0, symbolCallError("AUGraphIsInitialized", "10.0", _aUGraphIsInitializedErr)
	}
	_r1 := appleffi.Call2(_aUGraphIsInitializedSymbol, uintptr(inGraph), uintptr(unsafe.Pointer(outIsInitialized)))
	return int32(_r1), nil
}

// AUGraphIsInitialized determines whether an audio processing graph is initialized.
//
// It panics if AUGraphIsInitialized is unavailable at run time;
// use [TryAUGraphIsInitialized] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphIsInitialized(_:_:)
func AUGraphIsInitialized(inGraph AUGraph, outIsInitialized *bool) int32 {
	result, callErr := TryAUGraphIsInitialized(inGraph, outIsInitialized)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphIsNodeSubGraphSymbol uintptr
var _aUGraphIsNodeSubGraphErr error

// TryAUGraphIsNodeSubGraph is like [AUGraphIsNodeSubGraph] but returns an error
// instead of panicking if AUGraphIsNodeSubGraph is unavailable at run time.
func TryAUGraphIsNodeSubGraph(inGraph AUGraph, inNode AUNode, outFlag *bool) (int32, error) {
	if _aUGraphIsNodeSubGraphSymbol == 0 {
		return 0, symbolCallError("AUGraphIsNodeSubGraph", "10.2", _aUGraphIsNodeSubGraphErr)
	}
	_r1 := appleffi.Call3(_aUGraphIsNodeSubGraphSymbol, uintptr(inGraph), uintptr(inNode), uintptr(unsafe.Pointer(outFlag)))
	return int32(_r1), nil
}

// AUGraphIsNodeSubGraph determines whether a node object represent an audio processing graph or an audio unit.
//
// It panics if AUGraphIsNodeSubGraph is unavailable at run time;
// use [TryAUGraphIsNodeSubGraph] to get an error instead.
//
// Introduced in macOS 10.2.
//
// Deprecated: Deprecated since macOS 27.0. no longer supported
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphIsNodeSubGraph(_:_:_:)
func AUGraphIsNodeSubGraph(inGraph AUGraph, inNode AUNode, outFlag *bool) int32 {
	result, callErr := TryAUGraphIsNodeSubGraph(inGraph, inNode, outFlag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphIsOpenSymbol uintptr
var _aUGraphIsOpenErr error

// TryAUGraphIsOpen is like [AUGraphIsOpen] but returns an error
// instead of panicking if AUGraphIsOpen is unavailable at run time.
func TryAUGraphIsOpen(inGraph AUGraph, outIsOpen *bool) (int32, error) {
	if _aUGraphIsOpenSymbol == 0 {
		return 0, symbolCallError("AUGraphIsOpen", "10.0", _aUGraphIsOpenErr)
	}
	_r1 := appleffi.Call2(_aUGraphIsOpenSymbol, uintptr(inGraph), uintptr(unsafe.Pointer(outIsOpen)))
	return int32(_r1), nil
}

// AUGraphIsOpen determines whether an audio processing graph is open.
//
// It panics if AUGraphIsOpen is unavailable at run time;
// use [TryAUGraphIsOpen] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphIsOpen(_:_:)
func AUGraphIsOpen(inGraph AUGraph, outIsOpen *bool) int32 {
	result, callErr := TryAUGraphIsOpen(inGraph, outIsOpen)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphIsRunningSymbol uintptr
var _aUGraphIsRunningErr error

// TryAUGraphIsRunning is like [AUGraphIsRunning] but returns an error
// instead of panicking if AUGraphIsRunning is unavailable at run time.
func TryAUGraphIsRunning(inGraph AUGraph, outIsRunning *bool) (int32, error) {
	if _aUGraphIsRunningSymbol == 0 {
		return 0, symbolCallError("AUGraphIsRunning", "10.0", _aUGraphIsRunningErr)
	}
	_r1 := appleffi.Call2(_aUGraphIsRunningSymbol, uintptr(inGraph), uintptr(unsafe.Pointer(outIsRunning)))
	return int32(_r1), nil
}

// AUGraphIsRunning determines whether an audio processing graph running.
//
// It panics if AUGraphIsRunning is unavailable at run time;
// use [TryAUGraphIsRunning] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphIsRunning(_:_:)
func AUGraphIsRunning(inGraph AUGraph, outIsRunning *bool) int32 {
	result, callErr := TryAUGraphIsRunning(inGraph, outIsRunning)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphNewNodeSymbol uintptr
var _aUGraphNewNodeErr error

// TryAUGraphNewNode is like [AUGraphNewNode] but returns an error
// instead of panicking if AUGraphNewNode is unavailable at run time.
func TryAUGraphNewNode(inGraph AUGraph, inDescription uintptr, inClassDataSize uint32, inClassData unsafe.Pointer, outNode *AUNode) (int32, error) {
	if _aUGraphNewNodeSymbol == 0 {
		return 0, symbolCallError("AUGraphNewNode", "10.0", _aUGraphNewNodeErr)
	}
	_r1 := appleffi.Call5(_aUGraphNewNodeSymbol, uintptr(inGraph), inDescription, uintptr(inClassDataSize), uintptr(inClassData), uintptr(unsafe.Pointer(outNode)))
	return int32(_r1), nil
}

// AUGraphNewNode deprecated in OS X v10.5.
//
// It panics if AUGraphNewNode is unavailable at run time;
// use [TryAUGraphNewNode] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphNewNode
func AUGraphNewNode(inGraph AUGraph, inDescription uintptr, inClassDataSize uint32, inClassData unsafe.Pointer, outNode *AUNode) int32 {
	result, callErr := TryAUGraphNewNode(inGraph, inDescription, inClassDataSize, inClassData, outNode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphNewNodeSubGraphSymbol uintptr
var _aUGraphNewNodeSubGraphErr error

// TryAUGraphNewNodeSubGraph is like [AUGraphNewNodeSubGraph] but returns an error
// instead of panicking if AUGraphNewNodeSubGraph is unavailable at run time.
func TryAUGraphNewNodeSubGraph(inGraph AUGraph, outNode *AUNode) (int32, error) {
	if _aUGraphNewNodeSubGraphSymbol == 0 {
		return 0, symbolCallError("AUGraphNewNodeSubGraph", "10.2", _aUGraphNewNodeSubGraphErr)
	}
	_r1 := appleffi.Call2(_aUGraphNewNodeSubGraphSymbol, uintptr(inGraph), uintptr(unsafe.Pointer(outNode)))
	return int32(_r1), nil
}

// AUGraphNewNodeSubGraph creates a node object to represent a subgraph.
//
// It panics if AUGraphNewNodeSubGraph is unavailable at run time;
// use [TryAUGraphNewNodeSubGraph] to get an error instead.
//
// Introduced in macOS 10.2.
//
// Deprecated: Deprecated since macOS 27.0. no longer supported
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphNewNodeSubGraph(_:_:)
func AUGraphNewNodeSubGraph(inGraph AUGraph, outNode *AUNode) int32 {
	result, callErr := TryAUGraphNewNodeSubGraph(inGraph, outNode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphNodeInfo func(inGraph AUGraph, inNode AUNode, outDescription *AudioComponentDescription, outAudioUnit AudioUnit) int32
var _aUGraphNodeInfoErr error

// TryAUGraphNodeInfo is like [AUGraphNodeInfo] but returns an error
// instead of panicking if AUGraphNodeInfo is unavailable at run time.
func TryAUGraphNodeInfo(inGraph AUGraph, inNode AUNode, outDescription *AudioComponentDescription, outAudioUnit AudioUnit) (int32, error) {
	if _aUGraphNodeInfo == nil {
		return 0, symbolCallError("AUGraphNodeInfo", "10.5", _aUGraphNodeInfoErr)
	}
	return _aUGraphNodeInfo(inGraph, inNode, outDescription, outAudioUnit), nil
}

// AUGraphNodeInfo returns information about a node object.
//
// It panics if AUGraphNodeInfo is unavailable at run time;
// use [TryAUGraphNodeInfo] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphNodeInfo(_:_:_:_:)
func AUGraphNodeInfo(inGraph AUGraph, inNode AUNode, outDescription *AudioComponentDescription, outAudioUnit AudioUnit) int32 {
	result, callErr := TryAUGraphNodeInfo(inGraph, inNode, outDescription, outAudioUnit)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphOpenSymbol uintptr
var _aUGraphOpenErr error

// TryAUGraphOpen is like [AUGraphOpen] but returns an error
// instead of panicking if AUGraphOpen is unavailable at run time.
func TryAUGraphOpen(inGraph AUGraph) (int32, error) {
	if _aUGraphOpenSymbol == 0 {
		return 0, symbolCallError("AUGraphOpen", "10.0", _aUGraphOpenErr)
	}
	_r1 := appleffi.Call1(_aUGraphOpenSymbol, uintptr(inGraph))
	return int32(_r1), nil
}

// AUGraphOpen opens an audio processing graph.
//
// It panics if AUGraphOpen is unavailable at run time;
// use [TryAUGraphOpen] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphOpen(_:)
func AUGraphOpen(inGraph AUGraph) int32 {
	result, callErr := TryAUGraphOpen(inGraph)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphRemoveNodeSymbol uintptr
var _aUGraphRemoveNodeErr error

// TryAUGraphRemoveNode is like [AUGraphRemoveNode] but returns an error
// instead of panicking if AUGraphRemoveNode is unavailable at run time.
func TryAUGraphRemoveNode(inGraph AUGraph, inNode AUNode) (int32, error) {
	if _aUGraphRemoveNodeSymbol == 0 {
		return 0, symbolCallError("AUGraphRemoveNode", "10.0", _aUGraphRemoveNodeErr)
	}
	_r1 := appleffi.Call2(_aUGraphRemoveNodeSymbol, uintptr(inGraph), uintptr(inNode))
	return int32(_r1), nil
}

// AUGraphRemoveNode removes a node from an audio processing graph.
//
// It panics if AUGraphRemoveNode is unavailable at run time;
// use [TryAUGraphRemoveNode] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphRemoveNode(_:_:)
func AUGraphRemoveNode(inGraph AUGraph, inNode AUNode) int32 {
	result, callErr := TryAUGraphRemoveNode(inGraph, inNode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphRemoveRenderNotify func(inGraph AUGraph, inCallback AURenderCallback, inRefCon unsafe.Pointer) int32
var _aUGraphRemoveRenderNotifyErr error

// TryAUGraphRemoveRenderNotify is like [AUGraphRemoveRenderNotify] but returns an error
// instead of panicking if AUGraphRemoveRenderNotify is unavailable at run time.
func TryAUGraphRemoveRenderNotify(inGraph AUGraph, inCallback AURenderCallback, inRefCon unsafe.Pointer) (int32, error) {
	if _aUGraphRemoveRenderNotify == nil {
		return 0, symbolCallError("AUGraphRemoveRenderNotify", "10.2", _aUGraphRemoveRenderNotifyErr)
	}
	return _aUGraphRemoveRenderNotify(inGraph, inCallback, inRefCon), nil
}

// AUGraphRemoveRenderNotify removes a notification callback from an audio processing graph.
//
// It panics if AUGraphRemoveRenderNotify is unavailable at run time;
// use [TryAUGraphRemoveRenderNotify] to get an error instead.
//
// Introduced in macOS 10.2.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphRemoveRenderNotify(_:_:_:)
func AUGraphRemoveRenderNotify(inGraph AUGraph, inCallback AURenderCallback, inRefCon unsafe.Pointer) int32 {
	result, callErr := TryAUGraphRemoveRenderNotify(inGraph, inCallback, inRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphSetNodeInputCallbackSymbol uintptr
var _aUGraphSetNodeInputCallbackErr error

// TryAUGraphSetNodeInputCallback is like [AUGraphSetNodeInputCallback] but returns an error
// instead of panicking if AUGraphSetNodeInputCallback is unavailable at run time.
func TryAUGraphSetNodeInputCallback(inGraph AUGraph, inDestNode AUNode, inDestInputNumber uint32, inInputCallback *AURenderCallbackStruct) (int32, error) {
	if _aUGraphSetNodeInputCallbackSymbol == 0 {
		return 0, symbolCallError("AUGraphSetNodeInputCallback", "10.5", _aUGraphSetNodeInputCallbackErr)
	}
	_r1 := appleffi.Call4(_aUGraphSetNodeInputCallbackSymbol, uintptr(inGraph), uintptr(inDestNode), uintptr(inDestInputNumber), uintptr(unsafe.Pointer(inInputCallback)))
	return int32(_r1), nil
}

// AUGraphSetNodeInputCallback sets an input callback function for a node.
//
// It panics if AUGraphSetNodeInputCallback is unavailable at run time;
// use [TryAUGraphSetNodeInputCallback] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphSetNodeInputCallback(_:_:_:_:)
func AUGraphSetNodeInputCallback(inGraph AUGraph, inDestNode AUNode, inDestInputNumber uint32, inInputCallback *AURenderCallbackStruct) int32 {
	result, callErr := TryAUGraphSetNodeInputCallback(inGraph, inDestNode, inDestInputNumber, inInputCallback)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphStartSymbol uintptr
var _aUGraphStartErr error

// TryAUGraphStart is like [AUGraphStart] but returns an error
// instead of panicking if AUGraphStart is unavailable at run time.
func TryAUGraphStart(inGraph AUGraph) (int32, error) {
	if _aUGraphStartSymbol == 0 {
		return 0, symbolCallError("AUGraphStart", "10.0", _aUGraphStartErr)
	}
	_r1 := appleffi.Call1(_aUGraphStartSymbol, uintptr(inGraph))
	return int32(_r1), nil
}

// AUGraphStart starts an audio processing graph.
//
// It panics if AUGraphStart is unavailable at run time;
// use [TryAUGraphStart] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphStart(_:)
func AUGraphStart(inGraph AUGraph) int32 {
	result, callErr := TryAUGraphStart(inGraph)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphStopSymbol uintptr
var _aUGraphStopErr error

// TryAUGraphStop is like [AUGraphStop] but returns an error
// instead of panicking if AUGraphStop is unavailable at run time.
func TryAUGraphStop(inGraph AUGraph) (int32, error) {
	if _aUGraphStopSymbol == 0 {
		return 0, symbolCallError("AUGraphStop", "10.0", _aUGraphStopErr)
	}
	_r1 := appleffi.Call1(_aUGraphStopSymbol, uintptr(inGraph))
	return int32(_r1), nil
}

// AUGraphStop stops an audio processing graph.
//
// It panics if AUGraphStop is unavailable at run time;
// use [TryAUGraphStop] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphStop(_:)
func AUGraphStop(inGraph AUGraph) int32 {
	result, callErr := TryAUGraphStop(inGraph)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphUninitializeSymbol uintptr
var _aUGraphUninitializeErr error

// TryAUGraphUninitialize is like [AUGraphUninitialize] but returns an error
// instead of panicking if AUGraphUninitialize is unavailable at run time.
func TryAUGraphUninitialize(inGraph AUGraph) (int32, error) {
	if _aUGraphUninitializeSymbol == 0 {
		return 0, symbolCallError("AUGraphUninitialize", "10.0", _aUGraphUninitializeErr)
	}
	_r1 := appleffi.Call1(_aUGraphUninitializeSymbol, uintptr(inGraph))
	return int32(_r1), nil
}

// AUGraphUninitialize uninitializes an audio processing graph.
//
// It panics if AUGraphUninitialize is unavailable at run time;
// use [TryAUGraphUninitialize] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphUninitialize(_:)
func AUGraphUninitialize(inGraph AUGraph) int32 {
	result, callErr := TryAUGraphUninitialize(inGraph)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUGraphUpdateSymbol uintptr
var _aUGraphUpdateErr error

// TryAUGraphUpdate is like [AUGraphUpdate] but returns an error
// instead of panicking if AUGraphUpdate is unavailable at run time.
func TryAUGraphUpdate(inGraph AUGraph, outIsUpdated *bool) (int32, error) {
	if _aUGraphUpdateSymbol == 0 {
		return 0, symbolCallError("AUGraphUpdate", "10.0", _aUGraphUpdateErr)
	}
	_r1 := appleffi.Call2(_aUGraphUpdateSymbol, uintptr(inGraph), uintptr(unsafe.Pointer(outIsUpdated)))
	return int32(_r1), nil
}

// AUGraphUpdate updates the state of a running audio processing graph.
//
// It panics if AUGraphUpdate is unavailable at run time;
// use [TryAUGraphUpdate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUGraphUpdate(_:_:)
func AUGraphUpdate(inGraph AUGraph, outIsUpdated *bool) int32 {
	result, callErr := TryAUGraphUpdate(inGraph, outIsUpdated)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUListenerAddParameterSymbol uintptr
var _aUListenerAddParameterErr error

// TryAUListenerAddParameter is like [AUListenerAddParameter] but returns an error
// instead of panicking if AUListenerAddParameter is unavailable at run time.
func TryAUListenerAddParameter(inListener AUParameterListenerRef, inObject unsafe.Pointer, inParameter *AudioUnitParameter) (int32, error) {
	if _aUListenerAddParameterSymbol == 0 {
		return 0, symbolCallError("AUListenerAddParameter", "10.2", _aUListenerAddParameterErr)
	}
	_r1 := appleffi.Call3(_aUListenerAddParameterSymbol, uintptr(inListener), uintptr(inObject), uintptr(unsafe.Pointer(inParameter)))
	return int32(_r1), nil
}

// AUListenerAddParameter.
//
// It panics if AUListenerAddParameter is unavailable at run time;
// use [TryAUListenerAddParameter] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUListenerAddParameter(_:_:_:)
func AUListenerAddParameter(inListener AUParameterListenerRef, inObject unsafe.Pointer, inParameter *AudioUnitParameter) int32 {
	result, callErr := TryAUListenerAddParameter(inListener, inObject, inParameter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUListenerCreate func(inProc AUParameterListenerProc, inUserData unsafe.Pointer, inRunLoop corefoundation.CFRunLoopRef, inRunLoopMode corefoundation.CFStringRef, inNotificationInterval float32, outListener *AUParameterListenerRef) int32
var _aUListenerCreateErr error

// TryAUListenerCreate is like [AUListenerCreate] but returns an error
// instead of panicking if AUListenerCreate is unavailable at run time.
func TryAUListenerCreate(inProc AUParameterListenerProc, inUserData unsafe.Pointer, inRunLoop corefoundation.CFRunLoopRef, inRunLoopMode corefoundation.CFStringRef, inNotificationInterval float32, outListener *AUParameterListenerRef) (int32, error) {
	if _aUListenerCreate == nil {
		return 0, symbolCallError("AUListenerCreate", "10.2", _aUListenerCreateErr)
	}
	return _aUListenerCreate(inProc, inUserData, inRunLoop, inRunLoopMode, inNotificationInterval, outListener), nil
}

// AUListenerCreate.
//
// It panics if AUListenerCreate is unavailable at run time;
// use [TryAUListenerCreate] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUListenerCreate(_:_:_:_:_:_:)
func AUListenerCreate(inProc AUParameterListenerProc, inUserData unsafe.Pointer, inRunLoop corefoundation.CFRunLoopRef, inRunLoopMode corefoundation.CFStringRef, inNotificationInterval float32, outListener *AUParameterListenerRef) int32 {
	result, callErr := TryAUListenerCreate(inProc, inUserData, inRunLoop, inRunLoopMode, inNotificationInterval, outListener)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUListenerCreateWithDispatchQueue func(outListener *AUParameterListenerRef, inNotificationInterval float32, inDispatchQueue uintptr, inBlock unsafe.Pointer) int32
var _aUListenerCreateWithDispatchQueueErr error

// TryAUListenerCreateWithDispatchQueue is like [AUListenerCreateWithDispatchQueue] but returns an error
// instead of panicking if AUListenerCreateWithDispatchQueue is unavailable at run time.
func TryAUListenerCreateWithDispatchQueue(outListener *AUParameterListenerRef, inNotificationInterval float32, inDispatchQueue dispatch.Queue, inBlock AUParameterListenerBlock) (int32, error) {
	if _aUListenerCreateWithDispatchQueue == nil {
		return 0, symbolCallError("AUListenerCreateWithDispatchQueue", "10.6", _aUListenerCreateWithDispatchQueueErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 unsafe.Pointer, blockArg1 *AudioUnitParameter, blockArg2 float32) {
		inBlock(blockArg0, blockArg1, blockArg2)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _aUListenerCreateWithDispatchQueue(outListener, inNotificationInterval, uintptr(inDispatchQueue.Handle()), _block0), nil
}

// AUListenerCreateWithDispatchQueue.
//
// It panics if AUListenerCreateWithDispatchQueue is unavailable at run time;
// use [TryAUListenerCreateWithDispatchQueue] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUListenerCreateWithDispatchQueue(_:_:_:_:)
func AUListenerCreateWithDispatchQueue(outListener *AUParameterListenerRef, inNotificationInterval float32, inDispatchQueue dispatch.Queue, inBlock AUParameterListenerBlock) int32 {
	result, callErr := TryAUListenerCreateWithDispatchQueue(outListener, inNotificationInterval, inDispatchQueue, inBlock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUListenerDisposeSymbol uintptr
var _aUListenerDisposeErr error

// TryAUListenerDispose is like [AUListenerDispose] but returns an error
// instead of panicking if AUListenerDispose is unavailable at run time.
func TryAUListenerDispose(inListener AUParameterListenerRef) (int32, error) {
	if _aUListenerDisposeSymbol == 0 {
		return 0, symbolCallError("AUListenerDispose", "10.2", _aUListenerDisposeErr)
	}
	_r1 := appleffi.Call1(_aUListenerDisposeSymbol, uintptr(inListener))
	return int32(_r1), nil
}

// AUListenerDispose.
//
// It panics if AUListenerDispose is unavailable at run time;
// use [TryAUListenerDispose] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUListenerDispose(_:)
func AUListenerDispose(inListener AUParameterListenerRef) int32 {
	result, callErr := TryAUListenerDispose(inListener)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUListenerRemoveParameterSymbol uintptr
var _aUListenerRemoveParameterErr error

// TryAUListenerRemoveParameter is like [AUListenerRemoveParameter] but returns an error
// instead of panicking if AUListenerRemoveParameter is unavailable at run time.
func TryAUListenerRemoveParameter(inListener AUParameterListenerRef, inObject unsafe.Pointer, inParameter *AudioUnitParameter) (int32, error) {
	if _aUListenerRemoveParameterSymbol == 0 {
		return 0, symbolCallError("AUListenerRemoveParameter", "10.2", _aUListenerRemoveParameterErr)
	}
	_r1 := appleffi.Call3(_aUListenerRemoveParameterSymbol, uintptr(inListener), uintptr(inObject), uintptr(unsafe.Pointer(inParameter)))
	return int32(_r1), nil
}

// AUListenerRemoveParameter.
//
// It panics if AUListenerRemoveParameter is unavailable at run time;
// use [TryAUListenerRemoveParameter] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUListenerRemoveParameter(_:_:_:)
func AUListenerRemoveParameter(inListener AUParameterListenerRef, inObject unsafe.Pointer, inParameter *AudioUnitParameter) int32 {
	result, callErr := TryAUListenerRemoveParameter(inListener, inObject, inParameter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUParameterFormatValueSymbol uintptr
var _aUParameterFormatValueErr error

// TryAUParameterFormatValue is like [AUParameterFormatValue] but returns an error
// instead of panicking if AUParameterFormatValue is unavailable at run time.
func TryAUParameterFormatValue(inParameterValue float64, inParameter *AudioUnitParameter, inTextBuffer *byte, inDigits uint32) (*byte, error) {
	if _aUParameterFormatValueSymbol == 0 {
		return nil, symbolCallError("AUParameterFormatValue", "10.2", _aUParameterFormatValueErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if inParameter != nil {
		_pinner.Pin(inParameter)
	}
	if inTextBuffer != nil {
		_pinner.Pin(inTextBuffer)
	}
	_args[0] = uintptr(math.Float64bits(inParameterValue))
	_args[1] = uintptr(unsafe.Pointer(inParameter))
	_args[2] = uintptr(unsafe.Pointer(inTextBuffer))
	_args[3] = uintptr(inDigits)
	_r1, _, _ := appleffi.Call(_aUParameterFormatValueSymbol, 4, &_args, 0x1)
	return *(*(*byte))(unsafe.Pointer(&_r1)), nil
}

// AUParameterFormatValue.
//
// It panics if AUParameterFormatValue is unavailable at run time;
// use [TryAUParameterFormatValue] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUParameterFormatValue(_:_:_:_:)
func AUParameterFormatValue(inParameterValue float64, inParameter *AudioUnitParameter, inTextBuffer *byte, inDigits uint32) *byte {
	result, callErr := TryAUParameterFormatValue(inParameterValue, inParameter, inTextBuffer, inDigits)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUParameterListenerNotifySymbol uintptr
var _aUParameterListenerNotifyErr error

// TryAUParameterListenerNotify is like [AUParameterListenerNotify] but returns an error
// instead of panicking if AUParameterListenerNotify is unavailable at run time.
func TryAUParameterListenerNotify(inSendingListener AUParameterListenerRef, inSendingObject unsafe.Pointer, inParameter *AudioUnitParameter) (int32, error) {
	if _aUParameterListenerNotifySymbol == 0 {
		return 0, symbolCallError("AUParameterListenerNotify", "10.2", _aUParameterListenerNotifyErr)
	}
	_r1 := appleffi.Call3(_aUParameterListenerNotifySymbol, uintptr(inSendingListener), uintptr(inSendingObject), uintptr(unsafe.Pointer(inParameter)))
	return int32(_r1), nil
}

// AUParameterListenerNotify.
//
// It panics if AUParameterListenerNotify is unavailable at run time;
// use [TryAUParameterListenerNotify] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUParameterListenerNotify(_:_:_:)
func AUParameterListenerNotify(inSendingListener AUParameterListenerRef, inSendingObject unsafe.Pointer, inParameter *AudioUnitParameter) int32 {
	result, callErr := TryAUParameterListenerNotify(inSendingListener, inSendingObject, inParameter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUParameterSetSymbol uintptr
var _aUParameterSetErr error

// TryAUParameterSet is like [AUParameterSet] but returns an error
// instead of panicking if AUParameterSet is unavailable at run time.
func TryAUParameterSet(inSendingListener AUParameterListenerRef, inSendingObject unsafe.Pointer, inParameter *AudioUnitParameter, inValue AudioUnitParameterValue, inBufferOffsetInFrames uint32) (int32, error) {
	if _aUParameterSetSymbol == 0 {
		return 0, symbolCallError("AUParameterSet", "10.2", _aUParameterSetErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if inSendingObject != nil {
		_pinner.Pin(inSendingObject)
	}
	if inParameter != nil {
		_pinner.Pin(inParameter)
	}
	_args[0] = uintptr(inSendingListener)
	_args[1] = uintptr(inSendingObject)
	_args[2] = uintptr(unsafe.Pointer(inParameter))
	_args[3] = uintptr(math.Float32bits(float32(inValue)))
	_args[4] = uintptr(inBufferOffsetInFrames)
	_r1, _, _ := appleffi.Call(_aUParameterSetSymbol, 5, &_args, 0x8)
	return int32(_r1), nil
}

// AUParameterSet.
//
// It panics if AUParameterSet is unavailable at run time;
// use [TryAUParameterSet] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUParameterSet(_:_:_:_:_:)
func AUParameterSet(inSendingListener AUParameterListenerRef, inSendingObject unsafe.Pointer, inParameter *AudioUnitParameter, inValue AudioUnitParameterValue, inBufferOffsetInFrames uint32) int32 {
	result, callErr := TryAUParameterSet(inSendingListener, inSendingObject, inParameter, inValue, inBufferOffsetInFrames)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUParameterValueFromLinearSymbol uintptr
var _aUParameterValueFromLinearErr error

// TryAUParameterValueFromLinear is like [AUParameterValueFromLinear] but returns an error
// instead of panicking if AUParameterValueFromLinear is unavailable at run time.
func TryAUParameterValueFromLinear(inLinearValue float32, inParameter *AudioUnitParameter) (AudioUnitParameterValue, error) {
	if _aUParameterValueFromLinearSymbol == 0 {
		return *new(AudioUnitParameterValue), symbolCallError("AUParameterValueFromLinear", "10.2", _aUParameterValueFromLinearErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if inParameter != nil {
		_pinner.Pin(inParameter)
	}
	_args[0] = uintptr(math.Float32bits(inLinearValue))
	_args[1] = uintptr(unsafe.Pointer(inParameter))
	_, _rf1 := appleffi.CallFloat(_aUParameterValueFromLinearSymbol, 2, &_args, 0x1)
	return AudioUnitParameterValue(math.Float32frombits(uint32(_rf1))), nil
}

// AUParameterValueFromLinear.
//
// It panics if AUParameterValueFromLinear is unavailable at run time;
// use [TryAUParameterValueFromLinear] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUParameterValueFromLinear(_:_:)
func AUParameterValueFromLinear(inLinearValue float32, inParameter *AudioUnitParameter) AudioUnitParameterValue {
	result, callErr := TryAUParameterValueFromLinear(inLinearValue, inParameter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aUParameterValueToLinearSymbol uintptr
var _aUParameterValueToLinearErr error

// TryAUParameterValueToLinear is like [AUParameterValueToLinear] but returns an error
// instead of panicking if AUParameterValueToLinear is unavailable at run time.
func TryAUParameterValueToLinear(inParameterValue AudioUnitParameterValue, inParameter *AudioUnitParameter) (float32, error) {
	if _aUParameterValueToLinearSymbol == 0 {
		return 0.0, symbolCallError("AUParameterValueToLinear", "10.2", _aUParameterValueToLinearErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if inParameter != nil {
		_pinner.Pin(inParameter)
	}
	_args[0] = uintptr(math.Float32bits(float32(inParameterValue)))
	_args[1] = uintptr(unsafe.Pointer(inParameter))
	_, _rf1 := appleffi.CallFloat(_aUParameterValueToLinearSymbol, 2, &_args, 0x1)
	return math.Float32frombits(uint32(_rf1)), nil
}

// AUParameterValueToLinear.
//
// It panics if AUParameterValueToLinear is unavailable at run time;
// use [TryAUParameterValueToLinear] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AUParameterValueToLinear(_:_:)
func AUParameterValueToLinear(inParameterValue AudioUnitParameterValue, inParameter *AudioUnitParameter) float32 {
	result, callErr := TryAUParameterValueToLinear(inParameterValue, inParameter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioCodecAppendInputBufferListSymbol uintptr
var _audioCodecAppendInputBufferListErr error

// TryAudioCodecAppendInputBufferList is like [AudioCodecAppendInputBufferList] but returns an error
// instead of panicking if AudioCodecAppendInputBufferList is unavailable at run time.
func TryAudioCodecAppendInputBufferList(inCodec AudioCodec, inBufferList *coreaudiotypes.AudioBufferList, ioNumberPackets *uint32, inPacketDescription *coreaudiotypes.AudioStreamPacketDescription, outBytesConsumed *uint32) (int32, error) {
	if _audioCodecAppendInputBufferListSymbol == 0 {
		return 0, symbolCallError("AudioCodecAppendInputBufferList", "10.7", _audioCodecAppendInputBufferListErr)
	}
	_r1 := appleffi.Call5(_audioCodecAppendInputBufferListSymbol, uintptr(inCodec), uintptr(unsafe.Pointer(inBufferList)), uintptr(unsafe.Pointer(ioNumberPackets)), uintptr(unsafe.Pointer(inPacketDescription)), uintptr(unsafe.Pointer(outBytesConsumed)))
	return int32(_r1), nil
}

// AudioCodecAppendInputBufferList.
//
// It panics if AudioCodecAppendInputBufferList is unavailable at run time;
// use [TryAudioCodecAppendInputBufferList] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioCodecAppendInputBufferList(_:_:_:_:_:)
func AudioCodecAppendInputBufferList(inCodec AudioCodec, inBufferList *coreaudiotypes.AudioBufferList, ioNumberPackets *uint32, inPacketDescription *coreaudiotypes.AudioStreamPacketDescription, outBytesConsumed *uint32) int32 {
	result, callErr := TryAudioCodecAppendInputBufferList(inCodec, inBufferList, ioNumberPackets, inPacketDescription, outBytesConsumed)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioCodecAppendInputDataSymbol uintptr
var _audioCodecAppendInputDataErr error

// TryAudioCodecAppendInputData is like [AudioCodecAppendInputData] but returns an error
// instead of panicking if AudioCodecAppendInputData is unavailable at run time.
func TryAudioCodecAppendInputData(inCodec AudioCodec, inInputData unsafe.Pointer, ioInputDataByteSize *uint32, ioNumberPackets *uint32, inPacketDescription *coreaudiotypes.AudioStreamPacketDescription) (int32, error) {
	if _audioCodecAppendInputDataSymbol == 0 {
		return 0, symbolCallError("AudioCodecAppendInputData", "10.2", _audioCodecAppendInputDataErr)
	}
	_r1 := appleffi.Call5(_audioCodecAppendInputDataSymbol, uintptr(inCodec), uintptr(inInputData), uintptr(unsafe.Pointer(ioInputDataByteSize)), uintptr(unsafe.Pointer(ioNumberPackets)), uintptr(unsafe.Pointer(inPacketDescription)))
	return int32(_r1), nil
}

// AudioCodecAppendInputData appends audio data to the codec’s input buffer.
//
// It panics if AudioCodecAppendInputData is unavailable at run time;
// use [TryAudioCodecAppendInputData] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioCodecAppendInputData(_:_:_:_:_:)
func AudioCodecAppendInputData(inCodec AudioCodec, inInputData unsafe.Pointer, ioInputDataByteSize *uint32, ioNumberPackets *uint32, inPacketDescription *coreaudiotypes.AudioStreamPacketDescription) int32 {
	result, callErr := TryAudioCodecAppendInputData(inCodec, inInputData, ioInputDataByteSize, ioNumberPackets, inPacketDescription)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioCodecGetPropertySymbol uintptr
var _audioCodecGetPropertyErr error

// TryAudioCodecGetProperty is like [AudioCodecGetProperty] but returns an error
// instead of panicking if AudioCodecGetProperty is unavailable at run time.
func TryAudioCodecGetProperty(inCodec AudioCodec, inPropertyID AudioCodecPropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioCodecGetPropertySymbol == 0 {
		return 0, symbolCallError("AudioCodecGetProperty", "10.2", _audioCodecGetPropertyErr)
	}
	_r1 := appleffi.Call4(_audioCodecGetPropertySymbol, uintptr(inCodec), uintptr(inPropertyID), uintptr(unsafe.Pointer(ioPropertyDataSize)), uintptr(outPropertyData))
	return int32(_r1), nil
}

// AudioCodecGetProperty retrieves the value of a codec property.
//
// It panics if AudioCodecGetProperty is unavailable at run time;
// use [TryAudioCodecGetProperty] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioCodecGetProperty(_:_:_:_:)
func AudioCodecGetProperty(inCodec AudioCodec, inPropertyID AudioCodecPropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioCodecGetProperty(inCodec, inPropertyID, ioPropertyDataSize, outPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioCodecGetPropertyInfoSymbol uintptr
var _audioCodecGetPropertyInfoErr error

// TryAudioCodecGetPropertyInfo is like [AudioCodecGetPropertyInfo] but returns an error
// instead of panicking if AudioCodecGetPropertyInfo is unavailable at run time.
func TryAudioCodecGetPropertyInfo(inCodec AudioCodec, inPropertyID AudioCodecPropertyID, outSize *uint32, outWritable *bool) (int32, error) {
	if _audioCodecGetPropertyInfoSymbol == 0 {
		return 0, symbolCallError("AudioCodecGetPropertyInfo", "10.2", _audioCodecGetPropertyInfoErr)
	}
	_r1 := appleffi.Call4(_audioCodecGetPropertyInfoSymbol, uintptr(inCodec), uintptr(inPropertyID), uintptr(unsafe.Pointer(outSize)), uintptr(unsafe.Pointer(outWritable)))
	return int32(_r1), nil
}

// AudioCodecGetPropertyInfo retrieves information about a codec property.
//
// It panics if AudioCodecGetPropertyInfo is unavailable at run time;
// use [TryAudioCodecGetPropertyInfo] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioCodecGetPropertyInfo(_:_:_:_:)
func AudioCodecGetPropertyInfo(inCodec AudioCodec, inPropertyID AudioCodecPropertyID, outSize *uint32, outWritable *bool) int32 {
	result, callErr := TryAudioCodecGetPropertyInfo(inCodec, inPropertyID, outSize, outWritable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioCodecInitializeSymbol uintptr
var _audioCodecInitializeErr error

// TryAudioCodecInitialize is like [AudioCodecInitialize] but returns an error
// instead of panicking if AudioCodecInitialize is unavailable at run time.
func TryAudioCodecInitialize(inCodec AudioCodec, inInputFormat *coreaudiotypes.AudioStreamBasicDescription, inOutputFormat *coreaudiotypes.AudioStreamBasicDescription, inMagicCookie unsafe.Pointer, inMagicCookieByteSize uint32) (int32, error) {
	if _audioCodecInitializeSymbol == 0 {
		return 0, symbolCallError("AudioCodecInitialize", "10.2", _audioCodecInitializeErr)
	}
	_r1 := appleffi.Call5(_audioCodecInitializeSymbol, uintptr(inCodec), uintptr(unsafe.Pointer(inInputFormat)), uintptr(unsafe.Pointer(inOutputFormat)), uintptr(inMagicCookie), uintptr(inMagicCookieByteSize))
	return int32(_r1), nil
}

// AudioCodecInitialize sets up the specified codec to perform a data format translation.
//
// It panics if AudioCodecInitialize is unavailable at run time;
// use [TryAudioCodecInitialize] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioCodecInitialize(_:_:_:_:_:)
func AudioCodecInitialize(inCodec AudioCodec, inInputFormat *coreaudiotypes.AudioStreamBasicDescription, inOutputFormat *coreaudiotypes.AudioStreamBasicDescription, inMagicCookie unsafe.Pointer, inMagicCookieByteSize uint32) int32 {
	result, callErr := TryAudioCodecInitialize(inCodec, inInputFormat, inOutputFormat, inMagicCookie, inMagicCookieByteSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioCodecProduceOutputBufferListSymbol uintptr
var _audioCodecProduceOutputBufferListErr error

// TryAudioCodecProduceOutputBufferList is like [AudioCodecProduceOutputBufferList] but returns an error
// instead of panicking if AudioCodecProduceOutputBufferList is unavailable at run time.
func TryAudioCodecProduceOutputBufferList(inCodec AudioCodec, ioBufferList *coreaudiotypes.AudioBufferList, ioNumberPackets *uint32, outPacketDescription *coreaudiotypes.AudioStreamPacketDescription, outStatus *uint32) (int32, error) {
	if _audioCodecProduceOutputBufferListSymbol == 0 {
		return 0, symbolCallError("AudioCodecProduceOutputBufferList", "10.7", _audioCodecProduceOutputBufferListErr)
	}
	_r1 := appleffi.Call5(_audioCodecProduceOutputBufferListSymbol, uintptr(inCodec), uintptr(unsafe.Pointer(ioBufferList)), uintptr(unsafe.Pointer(ioNumberPackets)), uintptr(unsafe.Pointer(outPacketDescription)), uintptr(unsafe.Pointer(outStatus)))
	return int32(_r1), nil
}

// AudioCodecProduceOutputBufferList.
//
// It panics if AudioCodecProduceOutputBufferList is unavailable at run time;
// use [TryAudioCodecProduceOutputBufferList] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioCodecProduceOutputBufferList(_:_:_:_:_:)
func AudioCodecProduceOutputBufferList(inCodec AudioCodec, ioBufferList *coreaudiotypes.AudioBufferList, ioNumberPackets *uint32, outPacketDescription *coreaudiotypes.AudioStreamPacketDescription, outStatus *uint32) int32 {
	result, callErr := TryAudioCodecProduceOutputBufferList(inCodec, ioBufferList, ioNumberPackets, outPacketDescription, outStatus)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioCodecProduceOutputPacketsSymbol uintptr
var _audioCodecProduceOutputPacketsErr error

// TryAudioCodecProduceOutputPackets is like [AudioCodecProduceOutputPackets] but returns an error
// instead of panicking if AudioCodecProduceOutputPackets is unavailable at run time.
func TryAudioCodecProduceOutputPackets(inCodec AudioCodec, outOutputData unsafe.Pointer, ioOutputDataByteSize *uint32, ioNumberPackets *uint32, outPacketDescription *coreaudiotypes.AudioStreamPacketDescription, outStatus *uint32) (int32, error) {
	if _audioCodecProduceOutputPacketsSymbol == 0 {
		return 0, symbolCallError("AudioCodecProduceOutputPackets", "10.2", _audioCodecProduceOutputPacketsErr)
	}
	_r1 := appleffi.Call6(_audioCodecProduceOutputPacketsSymbol, uintptr(inCodec), uintptr(outOutputData), uintptr(unsafe.Pointer(ioOutputDataByteSize)), uintptr(unsafe.Pointer(ioNumberPackets)), uintptr(unsafe.Pointer(outPacketDescription)), uintptr(unsafe.Pointer(outStatus)))
	return int32(_r1), nil
}

// AudioCodecProduceOutputPackets retrieves output data from a codec.
//
// It panics if AudioCodecProduceOutputPackets is unavailable at run time;
// use [TryAudioCodecProduceOutputPackets] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioCodecProduceOutputPackets(_:_:_:_:_:_:)
func AudioCodecProduceOutputPackets(inCodec AudioCodec, outOutputData unsafe.Pointer, ioOutputDataByteSize *uint32, ioNumberPackets *uint32, outPacketDescription *coreaudiotypes.AudioStreamPacketDescription, outStatus *uint32) int32 {
	result, callErr := TryAudioCodecProduceOutputPackets(inCodec, outOutputData, ioOutputDataByteSize, ioNumberPackets, outPacketDescription, outStatus)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioCodecResetSymbol uintptr
var _audioCodecResetErr error

// TryAudioCodecReset is like [AudioCodecReset] but returns an error
// instead of panicking if AudioCodecReset is unavailable at run time.
func TryAudioCodecReset(inCodec AudioCodec) (int32, error) {
	if _audioCodecResetSymbol == 0 {
		return 0, symbolCallError("AudioCodecReset", "10.2", _audioCodecResetErr)
	}
	_r1 := appleffi.Call1(_audioCodecResetSymbol, uintptr(inCodec))
	return int32(_r1), nil
}

// AudioCodecReset flushes all the audio data in the codec and clears the input buffer.
//
// It panics if AudioCodecReset is unavailable at run time;
// use [TryAudioCodecReset] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioCodecReset(_:)
func AudioCodecReset(inCodec AudioCodec) int32 {
	result, callErr := TryAudioCodecReset(inCodec)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioCodecSetPropertySymbol uintptr
var _audioCodecSetPropertyErr error

// TryAudioCodecSetProperty is like [AudioCodecSetProperty] but returns an error
// instead of panicking if AudioCodecSetProperty is unavailable at run time.
func TryAudioCodecSetProperty(inCodec AudioCodec, inPropertyID AudioCodecPropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _audioCodecSetPropertySymbol == 0 {
		return 0, symbolCallError("AudioCodecSetProperty", "10.2", _audioCodecSetPropertyErr)
	}
	_r1 := appleffi.Call4(_audioCodecSetPropertySymbol, uintptr(inCodec), uintptr(inPropertyID), uintptr(inPropertyDataSize), uintptr(inPropertyData))
	return int32(_r1), nil
}

// AudioCodecSetProperty sets the value of a codec property.
//
// It panics if AudioCodecSetProperty is unavailable at run time;
// use [TryAudioCodecSetProperty] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioCodecSetProperty(_:_:_:_:)
func AudioCodecSetProperty(inCodec AudioCodec, inPropertyID AudioCodecPropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioCodecSetProperty(inCodec, inPropertyID, inPropertyDataSize, inPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioCodecUninitializeSymbol uintptr
var _audioCodecUninitializeErr error

// TryAudioCodecUninitialize is like [AudioCodecUninitialize] but returns an error
// instead of panicking if AudioCodecUninitialize is unavailable at run time.
func TryAudioCodecUninitialize(inCodec AudioCodec) (int32, error) {
	if _audioCodecUninitializeSymbol == 0 {
		return 0, symbolCallError("AudioCodecUninitialize", "10.2", _audioCodecUninitializeErr)
	}
	_r1 := appleffi.Call1(_audioCodecUninitializeSymbol, uintptr(inCodec))
	return int32(_r1), nil
}

// AudioCodecUninitialize moves the codec from the initialized state back to the uninitialized state.
//
// It panics if AudioCodecUninitialize is unavailable at run time;
// use [TryAudioCodecUninitialize] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioCodecUninitialize(_:)
func AudioCodecUninitialize(inCodec AudioCodec) int32 {
	result, callErr := TryAudioCodecUninitialize(inCodec)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioComponentCopyConfigurationInfoSymbol uintptr
var _audioComponentCopyConfigurationInfoErr error

// TryAudioComponentCopyConfigurationInfo is like [AudioComponentCopyConfigurationInfo] but returns an error
// instead of panicking if AudioComponentCopyConfigurationInfo is unavailable at run time.
func TryAudioComponentCopyConfigurationInfo(inComponent AudioComponent, outConfigurationInfo *corefoundation.CFDictionaryRef) (int32, error) {
	if _audioComponentCopyConfigurationInfoSymbol == 0 {
		return 0, symbolCallError("AudioComponentCopyConfigurationInfo", "10.7", _audioComponentCopyConfigurationInfoErr)
	}
	_r1 := appleffi.Call2(_audioComponentCopyConfigurationInfoSymbol, uintptr(inComponent), uintptr(unsafe.Pointer(outConfigurationInfo)))
	return int32(_r1), nil
}

// AudioComponentCopyConfigurationInfo.
//
// It panics if AudioComponentCopyConfigurationInfo is unavailable at run time;
// use [TryAudioComponentCopyConfigurationInfo] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioComponentCopyConfigurationInfo(_:_:)
func AudioComponentCopyConfigurationInfo(inComponent AudioComponent, outConfigurationInfo *corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryAudioComponentCopyConfigurationInfo(inComponent, outConfigurationInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioComponentCopyIconSymbol uintptr
var _audioComponentCopyIconErr error

// TryAudioComponentCopyIcon is like [AudioComponentCopyIcon] but returns an error
// instead of panicking if AudioComponentCopyIcon is unavailable at run time.
func TryAudioComponentCopyIcon(comp AudioComponent) (*objc.ID, error) {
	if _audioComponentCopyIconSymbol == 0 {
		return nil, symbolCallError("AudioComponentCopyIcon", "11.0", _audioComponentCopyIconErr)
	}
	_r1 := appleffi.Call1(_audioComponentCopyIconSymbol, uintptr(comp))
	return *(*(*objc.ID))(unsafe.Pointer(&_r1)), nil
}

// AudioComponentCopyIcon.
//
// It panics if AudioComponentCopyIcon is unavailable at run time;
// use [TryAudioComponentCopyIcon] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioComponentCopyIcon(_:)
func AudioComponentCopyIcon(comp AudioComponent) *objc.ID {
	result, callErr := TryAudioComponentCopyIcon(comp)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioComponentCopyNameSymbol uintptr
var _audioComponentCopyNameErr error

// TryAudioComponentCopyName is like [AudioComponentCopyName] but returns an error
// instead of panicking if AudioComponentCopyName is unavailable at run time.
func TryAudioComponentCopyName(inComponent AudioComponent, outName *corefoundation.CFStringRef) (int32, error) {
	if _audioComponentCopyNameSymbol == 0 {
		return 0, symbolCallError("AudioComponentCopyName", "10.6", _audioComponentCopyNameErr)
	}
	_r1 := appleffi.Call2(_audioComponentCopyNameSymbol, uintptr(inComponent), uintptr(unsafe.Pointer(outName)))
	return int32(_r1), nil
}

// AudioComponentCopyName returns the generic name of an audio component.
//
// It panics if AudioComponentCopyName is unavailable at run time;
// use [TryAudioComponentCopyName] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioComponentCopyName(_:_:)
func AudioComponentCopyName(inComponent AudioComponent, outName *corefoundation.CFStringRef) int32 {
	result, callErr := TryAudioComponentCopyName(inComponent, outName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioComponentCountSymbol uintptr
var _audioComponentCountErr error

// TryAudioComponentCount is like [AudioComponentCount] but returns an error
// instead of panicking if AudioComponentCount is unavailable at run time.
func TryAudioComponentCount(inDesc *AudioComponentDescription) (uint32, error) {
	if _audioComponentCountSymbol == 0 {
		return 0, symbolCallError("AudioComponentCount", "10.6", _audioComponentCountErr)
	}
	_r1 := appleffi.Call1(_audioComponentCountSymbol, uintptr(unsafe.Pointer(inDesc)))
	return uint32(_r1), nil
}

// AudioComponentCount returns the number of audio components that match a specified [AudioComponentDescription] structure.
//
// It panics if AudioComponentCount is unavailable at run time;
// use [TryAudioComponentCount] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioComponentCount(_:)
func AudioComponentCount(inDesc *AudioComponentDescription) uint32 {
	result, callErr := TryAudioComponentCount(inDesc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioComponentFindNextSymbol uintptr
var _audioComponentFindNextErr error

// TryAudioComponentFindNext is like [AudioComponentFindNext] but returns an error
// instead of panicking if AudioComponentFindNext is unavailable at run time.
func TryAudioComponentFindNext(inComponent AudioComponent, inDesc *AudioComponentDescription) (AudioComponent, error) {
	if _audioComponentFindNextSymbol == 0 {
		return *new(AudioComponent), symbolCallError("AudioComponentFindNext", "10.6", _audioComponentFindNextErr)
	}
	_r1 := appleffi.Call2(_audioComponentFindNextSymbol, uintptr(inComponent), uintptr(unsafe.Pointer(inDesc)))
	return AudioComponent(_r1), nil
}

// AudioComponentFindNext finds the next component that matches a specified [AudioComponentDescription] structure after a specified audio component.
//
// It panics if AudioComponentFindNext is unavailable at run time;
// use [TryAudioComponentFindNext] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioComponentFindNext(_:_:)
func AudioComponentFindNext(inComponent AudioComponent, inDesc *AudioComponentDescription) AudioComponent {
	result, callErr := TryAudioComponentFindNext(inComponent, inDesc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioComponentGetDescriptionSymbol uintptr
var _audioComponentGetDescriptionErr error

// TryAudioComponentGetDescription is like [AudioComponentGetDescription] but returns an error
// instead of panicking if AudioComponentGetDescription is unavailable at run time.
func TryAudioComponentGetDescription(inComponent AudioComponent, outDesc *AudioComponentDescription) (int32, error) {
	if _audioComponentGetDescriptionSymbol == 0 {
		return 0, symbolCallError("AudioComponentGetDescription", "10.6", _audioComponentGetDescriptionErr)
	}
	_r1 := appleffi.Call2(_audioComponentGetDescriptionSymbol, uintptr(inComponent), uintptr(unsafe.Pointer(outDesc)))
	return int32(_r1), nil
}

// AudioComponentGetDescription gets the class description, as an [AudioComponentDescription] structure, of an audio component.
//
// It panics if AudioComponentGetDescription is unavailable at run time;
// use [TryAudioComponentGetDescription] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioComponentGetDescription(_:_:)
func AudioComponentGetDescription(inComponent AudioComponent, outDesc *AudioComponentDescription) int32 {
	result, callErr := TryAudioComponentGetDescription(inComponent, outDesc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioComponentGetIconSymbol uintptr
var _audioComponentGetIconErr error

// TryAudioComponentGetIcon is like [AudioComponentGetIcon] but returns an error
// instead of panicking if AudioComponentGetIcon is unavailable at run time.
func TryAudioComponentGetIcon(comp AudioComponent) (*objc.ID, error) {
	if _audioComponentGetIconSymbol == 0 {
		return nil, symbolCallError("AudioComponentGetIcon", "10.11", _audioComponentGetIconErr)
	}
	_r1 := appleffi.Call1(_audioComponentGetIconSymbol, uintptr(comp))
	return *(*(*objc.ID))(unsafe.Pointer(&_r1)), nil
}

// AudioComponentGetIcon the UIImage of the audio component’s icon.
//
// It panics if AudioComponentGetIcon is unavailable at run time;
// use [TryAudioComponentGetIcon] to get an error instead.
//
// Introduced in macOS 10.11.
//
// Deprecated: Deprecated since macOS 11.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioComponentGetIcon(_:_:)
func AudioComponentGetIcon(comp AudioComponent) *objc.ID {
	result, callErr := TryAudioComponentGetIcon(comp)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioComponentGetVersionSymbol uintptr
var _audioComponentGetVersionErr error

// TryAudioComponentGetVersion is like [AudioComponentGetVersion] but returns an error
// instead of panicking if AudioComponentGetVersion is unavailable at run time.
func TryAudioComponentGetVersion(inComponent AudioComponent, outVersion *uint32) (int32, error) {
	if _audioComponentGetVersionSymbol == 0 {
		return 0, symbolCallError("AudioComponentGetVersion", "10.6", _audioComponentGetVersionErr)
	}
	_r1 := appleffi.Call2(_audioComponentGetVersionSymbol, uintptr(inComponent), uintptr(unsafe.Pointer(outVersion)))
	return int32(_r1), nil
}

// AudioComponentGetVersion gets the version of an audio component in hexadecimal form as `0xMMMMmmDD` (major, minor, dot).
//
// It panics if AudioComponentGetVersion is unavailable at run time;
// use [TryAudioComponentGetVersion] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioComponentGetVersion(_:_:)
func AudioComponentGetVersion(inComponent AudioComponent, outVersion *uint32) int32 {
	result, callErr := TryAudioComponentGetVersion(inComponent, outVersion)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioComponentInstanceCanDoSymbol uintptr
var _audioComponentInstanceCanDoErr error

// TryAudioComponentInstanceCanDo is like [AudioComponentInstanceCanDo] but returns an error
// instead of panicking if AudioComponentInstanceCanDo is unavailable at run time.
func TryAudioComponentInstanceCanDo(inInstance AudioComponentInstance, inSelectorID int16) (bool, error) {
	if _audioComponentInstanceCanDoSymbol == 0 {
		return false, symbolCallError("AudioComponentInstanceCanDo", "10.6", _audioComponentInstanceCanDoErr)
	}
	_r1 := appleffi.Call2(_audioComponentInstanceCanDoSymbol, uintptr(inInstance), uintptr(inSelectorID))
	return byte(_r1) != 0, nil
}

// AudioComponentInstanceCanDo determines if an audio component instance implements a particular function.
//
// It panics if AudioComponentInstanceCanDo is unavailable at run time;
// use [TryAudioComponentInstanceCanDo] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioComponentInstanceCanDo(_:_:)
func AudioComponentInstanceCanDo(inInstance AudioComponentInstance, inSelectorID int16) bool {
	result, callErr := TryAudioComponentInstanceCanDo(inInstance, inSelectorID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioComponentInstanceDisposeSymbol uintptr
var _audioComponentInstanceDisposeErr error

// TryAudioComponentInstanceDispose is like [AudioComponentInstanceDispose] but returns an error
// instead of panicking if AudioComponentInstanceDispose is unavailable at run time.
func TryAudioComponentInstanceDispose(inInstance AudioComponentInstance) (int32, error) {
	if _audioComponentInstanceDisposeSymbol == 0 {
		return 0, symbolCallError("AudioComponentInstanceDispose", "10.6", _audioComponentInstanceDisposeErr)
	}
	_r1 := appleffi.Call1(_audioComponentInstanceDisposeSymbol, uintptr(inInstance))
	return int32(_r1), nil
}

// AudioComponentInstanceDispose disposes of an audio component instance.
//
// It panics if AudioComponentInstanceDispose is unavailable at run time;
// use [TryAudioComponentInstanceDispose] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioComponentInstanceDispose(_:)
func AudioComponentInstanceDispose(inInstance AudioComponentInstance) int32 {
	result, callErr := TryAudioComponentInstanceDispose(inInstance)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioComponentInstanceGetComponentSymbol uintptr
var _audioComponentInstanceGetComponentErr error

// TryAudioComponentInstanceGetComponent is like [AudioComponentInstanceGetComponent] but returns an error
// instead of panicking if AudioComponentInstanceGetComponent is unavailable at run time.
func TryAudioComponentInstanceGetComponent(inInstance AudioComponentInstance) (AudioComponent, error) {
	if _audioComponentInstanceGetComponentSymbol == 0 {
		return *new(AudioComponent), symbolCallError("AudioComponentInstanceGetComponent", "10.6", _audioComponentInstanceGetComponentErr)
	}
	_r1 := appleffi.Call1(_audioComponentInstanceGetComponentSymbol, uintptr(inInstance))
	return AudioComponent(_r1), nil
}

// AudioComponentInstanceGetComponent retrieves a reference to an audio component from an instance of that audio component.
//
// It panics if AudioComponentInstanceGetComponent is unavailable at run time;
// use [TryAudioComponentInstanceGetComponent] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioComponentInstanceGetComponent(_:)
func AudioComponentInstanceGetComponent(inInstance AudioComponentInstance) AudioComponent {
	result, callErr := TryAudioComponentInstanceGetComponent(inInstance)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioComponentInstanceNewSymbol uintptr
var _audioComponentInstanceNewErr error

// TryAudioComponentInstanceNew is like [AudioComponentInstanceNew] but returns an error
// instead of panicking if AudioComponentInstanceNew is unavailable at run time.
func TryAudioComponentInstanceNew(inComponent AudioComponent, outInstance *AudioComponentInstance) (int32, error) {
	if _audioComponentInstanceNewSymbol == 0 {
		return 0, symbolCallError("AudioComponentInstanceNew", "10.6", _audioComponentInstanceNewErr)
	}
	_r1 := appleffi.Call2(_audioComponentInstanceNewSymbol, uintptr(inComponent), uintptr(unsafe.Pointer(outInstance)))
	return int32(_r1), nil
}

// AudioComponentInstanceNew creates a new instance of an audio component.
//
// It panics if AudioComponentInstanceNew is unavailable at run time;
// use [TryAudioComponentInstanceNew] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioComponentInstanceNew(_:_:)
func AudioComponentInstanceNew(inComponent AudioComponent, outInstance *AudioComponentInstance) int32 {
	result, callErr := TryAudioComponentInstanceNew(inComponent, outInstance)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioComponentInstantiate func(inComponent AudioComponent, inOptions AudioComponentInstantiationOptions, inCompletionHandler func(*coreservices.ComponentInstanceRecord, int32))
var _audioComponentInstantiateErr error

// TryAudioComponentInstantiate is like [AudioComponentInstantiate] but returns an error
// instead of panicking if AudioComponentInstantiate is unavailable at run time.
func TryAudioComponentInstantiate(inComponent AudioComponent, inOptions AudioComponentInstantiationOptions, inCompletionHandler func(*coreservices.ComponentInstanceRecord, int32)) error {
	if _audioComponentInstantiate == nil {
		return symbolCallError("AudioComponentInstantiate", "10.11", _audioComponentInstantiateErr)
	}
	_audioComponentInstantiate(inComponent, inOptions, inCompletionHandler)
	return nil
}

// AudioComponentInstantiate.
//
// It panics if AudioComponentInstantiate is unavailable at run time;
// use [TryAudioComponentInstantiate] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioComponentInstantiate(_:_:_:)
func AudioComponentInstantiate(inComponent AudioComponent, inOptions AudioComponentInstantiationOptions, inCompletionHandler func(*coreservices.ComponentInstanceRecord, int32)) {
	if callErr := TryAudioComponentInstantiate(inComponent, inOptions, inCompletionHandler); callErr != nil {
		panic(callErr)
	}
}

var _audioComponentRegister func(inDesc *AudioComponentDescription, inName corefoundation.CFStringRef, inVersion uint32, inFactory AudioComponentFactoryFunction) AudioComponent
var _audioComponentRegisterErr error

// TryAudioComponentRegister is like [AudioComponentRegister] but returns an error
// instead of panicking if AudioComponentRegister is unavailable at run time.
func TryAudioComponentRegister(inDesc *AudioComponentDescription, inName corefoundation.CFStringRef, inVersion uint32, inFactory AudioComponentFactoryFunction) (AudioComponent, error) {
	if _audioComponentRegister == nil {
		return *new(AudioComponent), symbolCallError("AudioComponentRegister", "10.7", _audioComponentRegisterErr)
	}
	return _audioComponentRegister(inDesc, inName, inVersion, inFactory), nil
}

// AudioComponentRegister.
//
// It panics if AudioComponentRegister is unavailable at run time;
// use [TryAudioComponentRegister] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioComponentRegister(_:_:_:_:)
func AudioComponentRegister(inDesc *AudioComponentDescription, inName corefoundation.CFStringRef, inVersion uint32, inFactory AudioComponentFactoryFunction) AudioComponent {
	result, callErr := TryAudioComponentRegister(inDesc, inName, inVersion, inFactory)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioComponentValidateSymbol uintptr
var _audioComponentValidateErr error

// TryAudioComponentValidate is like [AudioComponentValidate] but returns an error
// instead of panicking if AudioComponentValidate is unavailable at run time.
func TryAudioComponentValidate(inComponent AudioComponent, inValidationParameters corefoundation.CFDictionaryRef, outValidationResult *AudioComponentValidationResult) (int32, error) {
	if _audioComponentValidateSymbol == 0 {
		return 0, symbolCallError("AudioComponentValidate", "10.7", _audioComponentValidateErr)
	}
	_r1 := appleffi.Call3(_audioComponentValidateSymbol, uintptr(inComponent), uintptr(inValidationParameters), uintptr(unsafe.Pointer(outValidationResult)))
	return int32(_r1), nil
}

// AudioComponentValidate.
//
// It panics if AudioComponentValidate is unavailable at run time;
// use [TryAudioComponentValidate] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioComponentValidate(_:_:_:)
func AudioComponentValidate(inComponent AudioComponent, inValidationParameters corefoundation.CFDictionaryRef, outValidationResult *AudioComponentValidationResult) int32 {
	result, callErr := TryAudioComponentValidate(inComponent, inValidationParameters, outValidationResult)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioComponentValidateWithResults func(inComponent AudioComponent, inValidationParameters corefoundation.CFDictionaryRef, inCompletionHandler func(uint32, corefoundation.CFDictionaryRef)) int32
var _audioComponentValidateWithResultsErr error

// TryAudioComponentValidateWithResults is like [AudioComponentValidateWithResults] but returns an error
// instead of panicking if AudioComponentValidateWithResults is unavailable at run time.
func TryAudioComponentValidateWithResults(inComponent AudioComponent, inValidationParameters corefoundation.CFDictionaryRef, inCompletionHandler func(uint32, corefoundation.CFDictionaryRef)) (int32, error) {
	if _audioComponentValidateWithResults == nil {
		return 0, symbolCallError("AudioComponentValidateWithResults", "13.0", _audioComponentValidateWithResultsErr)
	}
	return _audioComponentValidateWithResults(inComponent, inValidationParameters, inCompletionHandler), nil
}

// AudioComponentValidateWithResults.
//
// It panics if AudioComponentValidateWithResults is unavailable at run time;
// use [TryAudioComponentValidateWithResults] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioComponentValidateWithResults(_:_:_:)
func AudioComponentValidateWithResults(inComponent AudioComponent, inValidationParameters corefoundation.CFDictionaryRef, inCompletionHandler func(uint32, corefoundation.CFDictionaryRef)) int32 {
	result, callErr := TryAudioComponentValidateWithResults(inComponent, inValidationParameters, inCompletionHandler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioConverterConvertBufferSymbol uintptr
var _audioConverterConvertBufferErr error

// TryAudioConverterConvertBuffer is like [AudioConverterConvertBuffer] but returns an error
// instead of panicking if AudioConverterConvertBuffer is unavailable at run time.
func TryAudioConverterConvertBuffer(inAudioConverter AudioConverterRef, inInputDataSize uint32, inInputData unsafe.Pointer, ioOutputDataSize *uint32, outOutputData unsafe.Pointer) (int32, error) {
	if _audioConverterConvertBufferSymbol == 0 {
		return 0, symbolCallError("AudioConverterConvertBuffer", "10.1", _audioConverterConvertBufferErr)
	}
	_r1 := appleffi.Call5(_audioConverterConvertBufferSymbol, uintptr(inAudioConverter), uintptr(inInputDataSize), uintptr(inInputData), uintptr(unsafe.Pointer(ioOutputDataSize)), uintptr(outOutputData))
	return int32(_r1), nil
}

// AudioConverterConvertBuffer converts audio data from one linear PCM format to another.
//
// It panics if AudioConverterConvertBuffer is unavailable at run time;
// use [TryAudioConverterConvertBuffer] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioConverterConvertBuffer(_:_:_:_:_:)
func AudioConverterConvertBuffer(inAudioConverter AudioConverterRef, inInputDataSize uint32, inInputData unsafe.Pointer, ioOutputDataSize *uint32, outOutputData unsafe.Pointer) int32 {
	result, callErr := TryAudioConverterConvertBuffer(inAudioConverter, inInputDataSize, inInputData, ioOutputDataSize, outOutputData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioConverterConvertComplexBufferSymbol uintptr
var _audioConverterConvertComplexBufferErr error

// TryAudioConverterConvertComplexBuffer is like [AudioConverterConvertComplexBuffer] but returns an error
// instead of panicking if AudioConverterConvertComplexBuffer is unavailable at run time.
func TryAudioConverterConvertComplexBuffer(inAudioConverter AudioConverterRef, inNumberPCMFrames uint32, inInputData *coreaudiotypes.AudioBufferList, outOutputData *coreaudiotypes.AudioBufferList) (int32, error) {
	if _audioConverterConvertComplexBufferSymbol == 0 {
		return 0, symbolCallError("AudioConverterConvertComplexBuffer", "10.7", _audioConverterConvertComplexBufferErr)
	}
	_r1 := appleffi.Call4(_audioConverterConvertComplexBufferSymbol, uintptr(inAudioConverter), uintptr(inNumberPCMFrames), uintptr(unsafe.Pointer(inInputData)), uintptr(unsafe.Pointer(outOutputData)))
	return int32(_r1), nil
}

// AudioConverterConvertComplexBuffer converts audio data from one linear PCM format to another, where both use the same sample rate.
//
// It panics if AudioConverterConvertComplexBuffer is unavailable at run time;
// use [TryAudioConverterConvertComplexBuffer] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioConverterConvertComplexBuffer(_:_:_:_:)
func AudioConverterConvertComplexBuffer(inAudioConverter AudioConverterRef, inNumberPCMFrames uint32, inInputData *coreaudiotypes.AudioBufferList, outOutputData *coreaudiotypes.AudioBufferList) int32 {
	result, callErr := TryAudioConverterConvertComplexBuffer(inAudioConverter, inNumberPCMFrames, inInputData, outOutputData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioConverterDisposeSymbol uintptr
var _audioConverterDisposeErr error

// TryAudioConverterDispose is like [AudioConverterDispose] but returns an error
// instead of panicking if AudioConverterDispose is unavailable at run time.
func TryAudioConverterDispose(inAudioConverter AudioConverterRef) (int32, error) {
	if _audioConverterDisposeSymbol == 0 {
		return 0, symbolCallError("AudioConverterDispose", "10.1", _audioConverterDisposeErr)
	}
	_r1 := appleffi.Call1(_audioConverterDisposeSymbol, uintptr(inAudioConverter))
	return int32(_r1), nil
}

// AudioConverterDispose disposes of an audio converter object.
//
// It panics if AudioConverterDispose is unavailable at run time;
// use [TryAudioConverterDispose] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioConverterDispose(_:)
func AudioConverterDispose(inAudioConverter AudioConverterRef) int32 {
	result, callErr := TryAudioConverterDispose(inAudioConverter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioConverterFillBuffer func(inAudioConverter AudioConverterRef, inInputDataProc AudioConverterInputDataProc, inInputDataProcUserData unsafe.Pointer, ioOutputDataSize *uint32, outOutputData unsafe.Pointer) int32
var _audioConverterFillBufferErr error

// TryAudioConverterFillBuffer is like [AudioConverterFillBuffer] but returns an error
// instead of panicking if AudioConverterFillBuffer is unavailable at run time.
func TryAudioConverterFillBuffer(inAudioConverter AudioConverterRef, inInputDataProc AudioConverterInputDataProc, inInputDataProcUserData unsafe.Pointer, ioOutputDataSize *uint32, outOutputData unsafe.Pointer) (int32, error) {
	if _audioConverterFillBuffer == nil {
		return 0, symbolCallError("AudioConverterFillBuffer", "10.1", _audioConverterFillBufferErr)
	}
	return _audioConverterFillBuffer(inAudioConverter, inInputDataProc, inInputDataProcUserData, ioOutputDataSize, outOutputData), nil
}

// AudioConverterFillBuffer.
//
// It panics if AudioConverterFillBuffer is unavailable at run time;
// use [TryAudioConverterFillBuffer] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.5. Deprecated. Use [AudioConverterFillComplexBuffer(_:_:_:_:_:_:)](<https://developer.apple.com/documentation/AudioToolbox/AudioConverterFillComplexBuffer(_:_:_:_:_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioConverterFillBuffer
func AudioConverterFillBuffer(inAudioConverter AudioConverterRef, inInputDataProc AudioConverterInputDataProc, inInputDataProcUserData unsafe.Pointer, ioOutputDataSize *uint32, outOutputData unsafe.Pointer) int32 {
	result, callErr := TryAudioConverterFillBuffer(inAudioConverter, inInputDataProc, inInputDataProcUserData, ioOutputDataSize, outOutputData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioConverterFillComplexBuffer func(inAudioConverter AudioConverterRef, inInputDataProc AudioConverterComplexInputDataProc, inInputDataProcUserData unsafe.Pointer, ioOutputDataPacketSize *uint32, outOutputData *coreaudiotypes.AudioBufferList, outPacketDescription *coreaudiotypes.AudioStreamPacketDescription) int32
var _audioConverterFillComplexBufferErr error

// TryAudioConverterFillComplexBuffer is like [AudioConverterFillComplexBuffer] but returns an error
// instead of panicking if AudioConverterFillComplexBuffer is unavailable at run time.
func TryAudioConverterFillComplexBuffer(inAudioConverter AudioConverterRef, inInputDataProc AudioConverterComplexInputDataProc, inInputDataProcUserData unsafe.Pointer, ioOutputDataPacketSize *uint32, outOutputData *coreaudiotypes.AudioBufferList, outPacketDescription *coreaudiotypes.AudioStreamPacketDescription) (int32, error) {
	if _audioConverterFillComplexBuffer == nil {
		return 0, symbolCallError("AudioConverterFillComplexBuffer", "10.2", _audioConverterFillComplexBufferErr)
	}
	return _audioConverterFillComplexBuffer(inAudioConverter, inInputDataProc, inInputDataProcUserData, ioOutputDataPacketSize, outOutputData, outPacketDescription), nil
}

// AudioConverterFillComplexBuffer converts audio data supplied by a callback function, supporting non-interleaved and packetized formats.
//
// It panics if AudioConverterFillComplexBuffer is unavailable at run time;
// use [TryAudioConverterFillComplexBuffer] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioConverterFillComplexBuffer(_:_:_:_:_:_:)
func AudioConverterFillComplexBuffer(inAudioConverter AudioConverterRef, inInputDataProc AudioConverterComplexInputDataProc, inInputDataProcUserData unsafe.Pointer, ioOutputDataPacketSize *uint32, outOutputData *coreaudiotypes.AudioBufferList, outPacketDescription *coreaudiotypes.AudioStreamPacketDescription) int32 {
	result, callErr := TryAudioConverterFillComplexBuffer(inAudioConverter, inInputDataProc, inInputDataProcUserData, ioOutputDataPacketSize, outOutputData, outPacketDescription)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioConverterFillComplexBufferRealtimeSafe func(inAudioConverter AudioConverterRef, inInputDataProc AudioConverterComplexInputDataProcRealtimeSafe, inInputDataProcUserData unsafe.Pointer, ioOutputDataPacketSize *uint32, outOutputData *coreaudiotypes.AudioBufferList, outPacketDescription *coreaudiotypes.AudioStreamPacketDescription) int32
var _audioConverterFillComplexBufferRealtimeSafeErr error

// TryAudioConverterFillComplexBufferRealtimeSafe is like [AudioConverterFillComplexBufferRealtimeSafe] but returns an error
// instead of panicking if AudioConverterFillComplexBufferRealtimeSafe is unavailable at run time.
func TryAudioConverterFillComplexBufferRealtimeSafe(inAudioConverter AudioConverterRef, inInputDataProc AudioConverterComplexInputDataProcRealtimeSafe, inInputDataProcUserData unsafe.Pointer, ioOutputDataPacketSize *uint32, outOutputData *coreaudiotypes.AudioBufferList, outPacketDescription *coreaudiotypes.AudioStreamPacketDescription) (int32, error) {
	if _audioConverterFillComplexBufferRealtimeSafe == nil {
		return 0, symbolCallError("AudioConverterFillComplexBufferRealtimeSafe", "26.0", _audioConverterFillComplexBufferRealtimeSafeErr)
	}
	return _audioConverterFillComplexBufferRealtimeSafe(inAudioConverter, inInputDataProc, inInputDataProcUserData, ioOutputDataPacketSize, outOutputData, outPacketDescription), nil
}

// AudioConverterFillComplexBufferRealtimeSafe.
//
// It panics if AudioConverterFillComplexBufferRealtimeSafe is unavailable at run time;
// use [TryAudioConverterFillComplexBufferRealtimeSafe] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioConverterFillComplexBufferRealtimeSafe(_:_:_:_:_:_:)
func AudioConverterFillComplexBufferRealtimeSafe(inAudioConverter AudioConverterRef, inInputDataProc AudioConverterComplexInputDataProcRealtimeSafe, inInputDataProcUserData unsafe.Pointer, ioOutputDataPacketSize *uint32, outOutputData *coreaudiotypes.AudioBufferList, outPacketDescription *coreaudiotypes.AudioStreamPacketDescription) int32 {
	result, callErr := TryAudioConverterFillComplexBufferRealtimeSafe(inAudioConverter, inInputDataProc, inInputDataProcUserData, ioOutputDataPacketSize, outOutputData, outPacketDescription)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioConverterFillComplexBufferWithPacketDependencies func(inAudioConverter AudioConverterRef, inInputDataProc AudioConverterComplexInputDataProc, inInputDataProcUserData unsafe.Pointer, ioOutputDataPacketSize *uint32, outOutputData *coreaudiotypes.AudioBufferList, outPacketDescriptions *coreaudiotypes.AudioStreamPacketDescription, outPacketDependencies *coreaudiotypes.AudioStreamPacketDependencyDescription) int32
var _audioConverterFillComplexBufferWithPacketDependenciesErr error

// TryAudioConverterFillComplexBufferWithPacketDependencies is like [AudioConverterFillComplexBufferWithPacketDependencies] but returns an error
// instead of panicking if AudioConverterFillComplexBufferWithPacketDependencies is unavailable at run time.
func TryAudioConverterFillComplexBufferWithPacketDependencies(inAudioConverter AudioConverterRef, inInputDataProc AudioConverterComplexInputDataProc, inInputDataProcUserData unsafe.Pointer, ioOutputDataPacketSize *uint32, outOutputData *coreaudiotypes.AudioBufferList, outPacketDescriptions *coreaudiotypes.AudioStreamPacketDescription, outPacketDependencies *coreaudiotypes.AudioStreamPacketDependencyDescription) (int32, error) {
	if _audioConverterFillComplexBufferWithPacketDependencies == nil {
		return 0, symbolCallError("AudioConverterFillComplexBufferWithPacketDependencies", "26.0", _audioConverterFillComplexBufferWithPacketDependenciesErr)
	}
	return _audioConverterFillComplexBufferWithPacketDependencies(inAudioConverter, inInputDataProc, inInputDataProcUserData, ioOutputDataPacketSize, outOutputData, outPacketDescriptions, outPacketDependencies), nil
}

// AudioConverterFillComplexBufferWithPacketDependencies.
//
// It panics if AudioConverterFillComplexBufferWithPacketDependencies is unavailable at run time;
// use [TryAudioConverterFillComplexBufferWithPacketDependencies] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioConverterFillComplexBufferWithPacketDependencies(_:_:_:_:_:_:_:)
func AudioConverterFillComplexBufferWithPacketDependencies(inAudioConverter AudioConverterRef, inInputDataProc AudioConverterComplexInputDataProc, inInputDataProcUserData unsafe.Pointer, ioOutputDataPacketSize *uint32, outOutputData *coreaudiotypes.AudioBufferList, outPacketDescriptions *coreaudiotypes.AudioStreamPacketDescription, outPacketDependencies *coreaudiotypes.AudioStreamPacketDependencyDescription) int32 {
	result, callErr := TryAudioConverterFillComplexBufferWithPacketDependencies(inAudioConverter, inInputDataProc, inInputDataProcUserData, ioOutputDataPacketSize, outOutputData, outPacketDescriptions, outPacketDependencies)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioConverterGetPropertySymbol uintptr
var _audioConverterGetPropertyErr error

// TryAudioConverterGetProperty is like [AudioConverterGetProperty] but returns an error
// instead of panicking if AudioConverterGetProperty is unavailable at run time.
func TryAudioConverterGetProperty(inAudioConverter AudioConverterRef, inPropertyID AudioConverterPropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioConverterGetPropertySymbol == 0 {
		return 0, symbolCallError("AudioConverterGetProperty", "10.1", _audioConverterGetPropertyErr)
	}
	_r1 := appleffi.Call4(_audioConverterGetPropertySymbol, uintptr(inAudioConverter), uintptr(inPropertyID), uintptr(unsafe.Pointer(ioPropertyDataSize)), uintptr(outPropertyData))
	return int32(_r1), nil
}

// AudioConverterGetProperty gets an audio converter property value.
//
// It panics if AudioConverterGetProperty is unavailable at run time;
// use [TryAudioConverterGetProperty] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioConverterGetProperty(_:_:_:_:)
func AudioConverterGetProperty(inAudioConverter AudioConverterRef, inPropertyID AudioConverterPropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioConverterGetProperty(inAudioConverter, inPropertyID, ioPropertyDataSize, outPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioConverterGetPropertyInfoSymbol uintptr
var _audioConverterGetPropertyInfoErr error

// TryAudioConverterGetPropertyInfo is like [AudioConverterGetPropertyInfo] but returns an error
// instead of panicking if AudioConverterGetPropertyInfo is unavailable at run time.
func TryAudioConverterGetPropertyInfo(inAudioConverter AudioConverterRef, inPropertyID AudioConverterPropertyID, outSize *uint32, outWritable *bool) (int32, error) {
	if _audioConverterGetPropertyInfoSymbol == 0 {
		return 0, symbolCallError("AudioConverterGetPropertyInfo", "10.1", _audioConverterGetPropertyInfoErr)
	}
	_r1 := appleffi.Call4(_audioConverterGetPropertyInfoSymbol, uintptr(inAudioConverter), uintptr(inPropertyID), uintptr(unsafe.Pointer(outSize)), uintptr(unsafe.Pointer(outWritable)))
	return int32(_r1), nil
}

// AudioConverterGetPropertyInfo gets information about an audio converter property.
//
// It panics if AudioConverterGetPropertyInfo is unavailable at run time;
// use [TryAudioConverterGetPropertyInfo] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioConverterGetPropertyInfo(_:_:_:_:)
func AudioConverterGetPropertyInfo(inAudioConverter AudioConverterRef, inPropertyID AudioConverterPropertyID, outSize *uint32, outWritable *bool) int32 {
	result, callErr := TryAudioConverterGetPropertyInfo(inAudioConverter, inPropertyID, outSize, outWritable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioConverterNewSymbol uintptr
var _audioConverterNewErr error

// TryAudioConverterNew is like [AudioConverterNew] but returns an error
// instead of panicking if AudioConverterNew is unavailable at run time.
func TryAudioConverterNew(inSourceFormat *coreaudiotypes.AudioStreamBasicDescription, inDestinationFormat *coreaudiotypes.AudioStreamBasicDescription, outAudioConverter *AudioConverterRef) (int32, error) {
	if _audioConverterNewSymbol == 0 {
		return 0, symbolCallError("AudioConverterNew", "10.1", _audioConverterNewErr)
	}
	_r1 := appleffi.Call3(_audioConverterNewSymbol, uintptr(unsafe.Pointer(inSourceFormat)), uintptr(unsafe.Pointer(inDestinationFormat)), uintptr(unsafe.Pointer(outAudioConverter)))
	return int32(_r1), nil
}

// AudioConverterNew creates a new audio converter object based on specified audio formats.
//
// It panics if AudioConverterNew is unavailable at run time;
// use [TryAudioConverterNew] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioConverterNew(_:_:_:)
func AudioConverterNew(inSourceFormat *coreaudiotypes.AudioStreamBasicDescription, inDestinationFormat *coreaudiotypes.AudioStreamBasicDescription, outAudioConverter *AudioConverterRef) int32 {
	result, callErr := TryAudioConverterNew(inSourceFormat, inDestinationFormat, outAudioConverter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioConverterNewSpecificSymbol uintptr
var _audioConverterNewSpecificErr error

// TryAudioConverterNewSpecific is like [AudioConverterNewSpecific] but returns an error
// instead of panicking if AudioConverterNewSpecific is unavailable at run time.
func TryAudioConverterNewSpecific(inSourceFormat *coreaudiotypes.AudioStreamBasicDescription, inDestinationFormat *coreaudiotypes.AudioStreamBasicDescription, inNumberClassDescriptions uint32, inClassDescriptions *coreaudiotypes.AudioClassDescription, outAudioConverter *AudioConverterRef) (int32, error) {
	if _audioConverterNewSpecificSymbol == 0 {
		return 0, symbolCallError("AudioConverterNewSpecific", "10.4", _audioConverterNewSpecificErr)
	}
	_r1 := appleffi.Call5(_audioConverterNewSpecificSymbol, uintptr(unsafe.Pointer(inSourceFormat)), uintptr(unsafe.Pointer(inDestinationFormat)), uintptr(inNumberClassDescriptions), uintptr(unsafe.Pointer(inClassDescriptions)), uintptr(unsafe.Pointer(outAudioConverter)))
	return int32(_r1), nil
}

// AudioConverterNewSpecific creates a new audio converter object using a specified codec.
//
// It panics if AudioConverterNewSpecific is unavailable at run time;
// use [TryAudioConverterNewSpecific] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioConverterNewSpecific(_:_:_:_:_:)
func AudioConverterNewSpecific(inSourceFormat *coreaudiotypes.AudioStreamBasicDescription, inDestinationFormat *coreaudiotypes.AudioStreamBasicDescription, inNumberClassDescriptions uint32, inClassDescriptions *coreaudiotypes.AudioClassDescription, outAudioConverter *AudioConverterRef) int32 {
	result, callErr := TryAudioConverterNewSpecific(inSourceFormat, inDestinationFormat, inNumberClassDescriptions, inClassDescriptions, outAudioConverter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioConverterNewWithOptionsSymbol uintptr
var _audioConverterNewWithOptionsErr error

// TryAudioConverterNewWithOptions is like [AudioConverterNewWithOptions] but returns an error
// instead of panicking if AudioConverterNewWithOptions is unavailable at run time.
func TryAudioConverterNewWithOptions(inSourceFormat *coreaudiotypes.AudioStreamBasicDescription, inDestinationFormat *coreaudiotypes.AudioStreamBasicDescription, inOptions AudioConverterOptions, outAudioConverter *AudioConverterRef) (int32, error) {
	if _audioConverterNewWithOptionsSymbol == 0 {
		return 0, symbolCallError("AudioConverterNewWithOptions", "15.0", _audioConverterNewWithOptionsErr)
	}
	_r1 := appleffi.Call4(_audioConverterNewWithOptionsSymbol, uintptr(unsafe.Pointer(inSourceFormat)), uintptr(unsafe.Pointer(inDestinationFormat)), uintptr(inOptions), uintptr(unsafe.Pointer(outAudioConverter)))
	return int32(_r1), nil
}

// AudioConverterNewWithOptions.
//
// It panics if AudioConverterNewWithOptions is unavailable at run time;
// use [TryAudioConverterNewWithOptions] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioConverterNewWithOptions(_:_:_:_:)
func AudioConverterNewWithOptions(inSourceFormat *coreaudiotypes.AudioStreamBasicDescription, inDestinationFormat *coreaudiotypes.AudioStreamBasicDescription, inOptions AudioConverterOptions, outAudioConverter *AudioConverterRef) int32 {
	result, callErr := TryAudioConverterNewWithOptions(inSourceFormat, inDestinationFormat, inOptions, outAudioConverter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioConverterPrepare func(inFlags uint32, ioReserved unsafe.Pointer, inCompletionBlock func(int32))
var _audioConverterPrepareErr error

// TryAudioConverterPrepare is like [AudioConverterPrepare] but returns an error
// instead of panicking if AudioConverterPrepare is unavailable at run time.
func TryAudioConverterPrepare(inFlags uint32, ioReserved unsafe.Pointer, inCompletionBlock func(int32)) error {
	if _audioConverterPrepare == nil {
		return symbolCallError("AudioConverterPrepare", "15.0", _audioConverterPrepareErr)
	}
	_audioConverterPrepare(inFlags, ioReserved, inCompletionBlock)
	return nil
}

// AudioConverterPrepare.
//
// It panics if AudioConverterPrepare is unavailable at run time;
// use [TryAudioConverterPrepare] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioConverterPrepare(_:_:_:)
func AudioConverterPrepare(inFlags uint32, ioReserved unsafe.Pointer, inCompletionBlock func(int32)) {
	if callErr := TryAudioConverterPrepare(inFlags, ioReserved, inCompletionBlock); callErr != nil {
		panic(callErr)
	}
}

var _audioConverterResetSymbol uintptr
var _audioConverterResetErr error

// TryAudioConverterReset is like [AudioConverterReset] but returns an error
// instead of panicking if AudioConverterReset is unavailable at run time.
func TryAudioConverterReset(inAudioConverter AudioConverterRef) (int32, error) {
	if _audioConverterResetSymbol == 0 {
		return 0, symbolCallError("AudioConverterReset", "10.1", _audioConverterResetErr)
	}
	_r1 := appleffi.Call1(_audioConverterResetSymbol, uintptr(inAudioConverter))
	return int32(_r1), nil
}

// AudioConverterReset resets an audio converter object, clearing and flushing its buffers.
//
// It panics if AudioConverterReset is unavailable at run time;
// use [TryAudioConverterReset] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioConverterReset(_:)
func AudioConverterReset(inAudioConverter AudioConverterRef) int32 {
	result, callErr := TryAudioConverterReset(inAudioConverter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioConverterSetPropertySymbol uintptr
var _audioConverterSetPropertyErr error

// TryAudioConverterSetProperty is like [AudioConverterSetProperty] but returns an error
// instead of panicking if AudioConverterSetProperty is unavailable at run time.
func TryAudioConverterSetProperty(inAudioConverter AudioConverterRef, inPropertyID AudioConverterPropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _audioConverterSetPropertySymbol == 0 {
		return 0, symbolCallError("AudioConverterSetProperty", "10.1", _audioConverterSetPropertyErr)
	}
	_r1 := appleffi.Call4(_audioConverterSetPropertySymbol, uintptr(inAudioConverter), uintptr(inPropertyID), uintptr(inPropertyDataSize), uintptr(inPropertyData))
	return int32(_r1), nil
}

// AudioConverterSetProperty sets the value of an audio converter object property.
//
// It panics if AudioConverterSetProperty is unavailable at run time;
// use [TryAudioConverterSetProperty] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioConverterSetProperty(_:_:_:_:)
func AudioConverterSetProperty(inAudioConverter AudioConverterRef, inPropertyID AudioConverterPropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioConverterSetProperty(inAudioConverter, inPropertyID, inPropertyDataSize, inPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileCloseSymbol uintptr
var _audioFileCloseErr error

// TryAudioFileClose is like [AudioFileClose] but returns an error
// instead of panicking if AudioFileClose is unavailable at run time.
func TryAudioFileClose(inAudioFile AudioFileID) (int32, error) {
	if _audioFileCloseSymbol == 0 {
		return 0, symbolCallError("AudioFileClose", "10.2", _audioFileCloseErr)
	}
	_r1 := appleffi.Call1(_audioFileCloseSymbol, uintptr(inAudioFile))
	return int32(_r1), nil
}

// AudioFileClose closes an audio file.
//
// It panics if AudioFileClose is unavailable at run time;
// use [TryAudioFileClose] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileClose(_:)
func AudioFileClose(inAudioFile AudioFileID) int32 {
	result, callErr := TryAudioFileClose(inAudioFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentCloseFileSymbol uintptr
var _audioFileComponentCloseFileErr error

// TryAudioFileComponentCloseFile is like [AudioFileComponentCloseFile] but returns an error
// instead of panicking if AudioFileComponentCloseFile is unavailable at run time.
func TryAudioFileComponentCloseFile(inComponent AudioFileComponent) (int32, error) {
	if _audioFileComponentCloseFileSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentCloseFile", "10.4", _audioFileComponentCloseFileErr)
	}
	_r1 := appleffi.Call1(_audioFileComponentCloseFileSymbol, uintptr(inComponent))
	return int32(_r1), nil
}

// AudioFileComponentCloseFile.
//
// It panics if AudioFileComponentCloseFile is unavailable at run time;
// use [TryAudioFileComponentCloseFile] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentCloseFile(_:)
func AudioFileComponentCloseFile(inComponent AudioFileComponent) int32 {
	result, callErr := TryAudioFileComponentCloseFile(inComponent)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentCountUserDataSymbol uintptr
var _audioFileComponentCountUserDataErr error

// TryAudioFileComponentCountUserData is like [AudioFileComponentCountUserData] but returns an error
// instead of panicking if AudioFileComponentCountUserData is unavailable at run time.
func TryAudioFileComponentCountUserData(inComponent AudioFileComponent, inUserDataID uint32, outNumberItems *uint32) (int32, error) {
	if _audioFileComponentCountUserDataSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentCountUserData", "10.4", _audioFileComponentCountUserDataErr)
	}
	_r1 := appleffi.Call3(_audioFileComponentCountUserDataSymbol, uintptr(inComponent), uintptr(inUserDataID), uintptr(unsafe.Pointer(outNumberItems)))
	return int32(_r1), nil
}

// AudioFileComponentCountUserData.
//
// It panics if AudioFileComponentCountUserData is unavailable at run time;
// use [TryAudioFileComponentCountUserData] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentCountUserData(_:_:_:)
func AudioFileComponentCountUserData(inComponent AudioFileComponent, inUserDataID uint32, outNumberItems *uint32) int32 {
	result, callErr := TryAudioFileComponentCountUserData(inComponent, inUserDataID, outNumberItems)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentCreateSymbol uintptr
var _audioFileComponentCreateErr error

// TryAudioFileComponentCreate is like [AudioFileComponentCreate] but returns an error
// instead of panicking if AudioFileComponentCreate is unavailable at run time.
func TryAudioFileComponentCreate(inComponent AudioFileComponent, inParentRef uintptr, inFileName corefoundation.CFStringRef, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags uint32, outNewFileRef uintptr) (int32, error) {
	if _audioFileComponentCreateSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentCreate", "10.4", _audioFileComponentCreateErr)
	}
	_r1 := appleffi.Call6(_audioFileComponentCreateSymbol, uintptr(inComponent), inParentRef, uintptr(inFileName), uintptr(unsafe.Pointer(inFormat)), uintptr(inFlags), outNewFileRef)
	return int32(_r1), nil
}

// AudioFileComponentCreate.
//
// It panics if AudioFileComponentCreate is unavailable at run time;
// use [TryAudioFileComponentCreate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentCreate
func AudioFileComponentCreate(inComponent AudioFileComponent, inParentRef uintptr, inFileName corefoundation.CFStringRef, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags uint32, outNewFileRef uintptr) int32 {
	result, callErr := TryAudioFileComponentCreate(inComponent, inParentRef, inFileName, inFormat, inFlags, outNewFileRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentCreateURLSymbol uintptr
var _audioFileComponentCreateURLErr error

// TryAudioFileComponentCreateURL is like [AudioFileComponentCreateURL] but returns an error
// instead of panicking if AudioFileComponentCreateURL is unavailable at run time.
func TryAudioFileComponentCreateURL(inComponent AudioFileComponent, inFileRef corefoundation.CFURLRef, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags uint32) (int32, error) {
	if _audioFileComponentCreateURLSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentCreateURL", "10.5", _audioFileComponentCreateURLErr)
	}
	_r1 := appleffi.Call4(_audioFileComponentCreateURLSymbol, uintptr(inComponent), uintptr(inFileRef), uintptr(unsafe.Pointer(inFormat)), uintptr(inFlags))
	return int32(_r1), nil
}

// AudioFileComponentCreateURL.
//
// It panics if AudioFileComponentCreateURL is unavailable at run time;
// use [TryAudioFileComponentCreateURL] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentCreateURL(_:_:_:_:)
func AudioFileComponentCreateURL(inComponent AudioFileComponent, inFileRef corefoundation.CFURLRef, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags uint32) int32 {
	result, callErr := TryAudioFileComponentCreateURL(inComponent, inFileRef, inFormat, inFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentDataIsThisFormat func(inComponent AudioFileComponent, inClientData unsafe.Pointer, inReadFunc AudioFile_ReadProc, inWriteFunc AudioFile_WriteProc, inGetSizeFunc AudioFile_GetSizeProc, inSetSizeFunc AudioFile_SetSizeProc, outResult *uint32) int32
var _audioFileComponentDataIsThisFormatErr error

// TryAudioFileComponentDataIsThisFormat is like [AudioFileComponentDataIsThisFormat] but returns an error
// instead of panicking if AudioFileComponentDataIsThisFormat is unavailable at run time.
func TryAudioFileComponentDataIsThisFormat(inComponent AudioFileComponent, inClientData unsafe.Pointer, inReadFunc AudioFile_ReadProc, inWriteFunc AudioFile_WriteProc, inGetSizeFunc AudioFile_GetSizeProc, inSetSizeFunc AudioFile_SetSizeProc, outResult *uint32) (int32, error) {
	if _audioFileComponentDataIsThisFormat == nil {
		return 0, symbolCallError("AudioFileComponentDataIsThisFormat", "10.4", _audioFileComponentDataIsThisFormatErr)
	}
	return _audioFileComponentDataIsThisFormat(inComponent, inClientData, inReadFunc, inWriteFunc, inGetSizeFunc, inSetSizeFunc, outResult), nil
}

// AudioFileComponentDataIsThisFormat.
//
// It panics if AudioFileComponentDataIsThisFormat is unavailable at run time;
// use [TryAudioFileComponentDataIsThisFormat] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentDataIsThisFormat
func AudioFileComponentDataIsThisFormat(inComponent AudioFileComponent, inClientData unsafe.Pointer, inReadFunc AudioFile_ReadProc, inWriteFunc AudioFile_WriteProc, inGetSizeFunc AudioFile_GetSizeProc, inSetSizeFunc AudioFile_SetSizeProc, outResult *uint32) int32 {
	result, callErr := TryAudioFileComponentDataIsThisFormat(inComponent, inClientData, inReadFunc, inWriteFunc, inGetSizeFunc, inSetSizeFunc, outResult)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentExtensionIsThisFormatSymbol uintptr
var _audioFileComponentExtensionIsThisFormatErr error

// TryAudioFileComponentExtensionIsThisFormat is like [AudioFileComponentExtensionIsThisFormat] but returns an error
// instead of panicking if AudioFileComponentExtensionIsThisFormat is unavailable at run time.
func TryAudioFileComponentExtensionIsThisFormat(inComponent AudioFileComponent, inExtension corefoundation.CFStringRef, outResult *uint32) (int32, error) {
	if _audioFileComponentExtensionIsThisFormatSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentExtensionIsThisFormat", "10.4", _audioFileComponentExtensionIsThisFormatErr)
	}
	_r1 := appleffi.Call3(_audioFileComponentExtensionIsThisFormatSymbol, uintptr(inComponent), uintptr(inExtension), uintptr(unsafe.Pointer(outResult)))
	return int32(_r1), nil
}

// AudioFileComponentExtensionIsThisFormat.
//
// It panics if AudioFileComponentExtensionIsThisFormat is unavailable at run time;
// use [TryAudioFileComponentExtensionIsThisFormat] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentExtensionIsThisFormat(_:_:_:)
func AudioFileComponentExtensionIsThisFormat(inComponent AudioFileComponent, inExtension corefoundation.CFStringRef, outResult *uint32) int32 {
	result, callErr := TryAudioFileComponentExtensionIsThisFormat(inComponent, inExtension, outResult)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentFileDataIsThisFormatSymbol uintptr
var _audioFileComponentFileDataIsThisFormatErr error

// TryAudioFileComponentFileDataIsThisFormat is like [AudioFileComponentFileDataIsThisFormat] but returns an error
// instead of panicking if AudioFileComponentFileDataIsThisFormat is unavailable at run time.
func TryAudioFileComponentFileDataIsThisFormat(inComponent AudioFileComponent, inDataByteSize uint32, inData unsafe.Pointer, outResult *uint32) (int32, error) {
	if _audioFileComponentFileDataIsThisFormatSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentFileDataIsThisFormat", "10.4", _audioFileComponentFileDataIsThisFormatErr)
	}
	_r1 := appleffi.Call4(_audioFileComponentFileDataIsThisFormatSymbol, uintptr(inComponent), uintptr(inDataByteSize), uintptr(inData), uintptr(unsafe.Pointer(outResult)))
	return int32(_r1), nil
}

// AudioFileComponentFileDataIsThisFormat.
//
// It panics if AudioFileComponentFileDataIsThisFormat is unavailable at run time;
// use [TryAudioFileComponentFileDataIsThisFormat] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentFileDataIsThisFormat(_:_:_:_:)
func AudioFileComponentFileDataIsThisFormat(inComponent AudioFileComponent, inDataByteSize uint32, inData unsafe.Pointer, outResult *uint32) int32 {
	result, callErr := TryAudioFileComponentFileDataIsThisFormat(inComponent, inDataByteSize, inData, outResult)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentFileIsThisFormatSymbol uintptr
var _audioFileComponentFileIsThisFormatErr error

// TryAudioFileComponentFileIsThisFormat is like [AudioFileComponentFileIsThisFormat] but returns an error
// instead of panicking if AudioFileComponentFileIsThisFormat is unavailable at run time.
func TryAudioFileComponentFileIsThisFormat(inComponent AudioFileComponent, inFileRefNum int16, outResult *uint32) (int32, error) {
	if _audioFileComponentFileIsThisFormatSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentFileIsThisFormat", "10.4", _audioFileComponentFileIsThisFormatErr)
	}
	_r1 := appleffi.Call3(_audioFileComponentFileIsThisFormatSymbol, uintptr(inComponent), uintptr(inFileRefNum), uintptr(unsafe.Pointer(outResult)))
	return int32(_r1), nil
}

// AudioFileComponentFileIsThisFormat.
//
// It panics if AudioFileComponentFileIsThisFormat is unavailable at run time;
// use [TryAudioFileComponentFileIsThisFormat] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentFileIsThisFormat
func AudioFileComponentFileIsThisFormat(inComponent AudioFileComponent, inFileRefNum int16, outResult *uint32) int32 {
	result, callErr := TryAudioFileComponentFileIsThisFormat(inComponent, inFileRefNum, outResult)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentGetGlobalInfoSymbol uintptr
var _audioFileComponentGetGlobalInfoErr error

// TryAudioFileComponentGetGlobalInfo is like [AudioFileComponentGetGlobalInfo] but returns an error
// instead of panicking if AudioFileComponentGetGlobalInfo is unavailable at run time.
func TryAudioFileComponentGetGlobalInfo(inComponent AudioFileComponent, inPropertyID AudioFileComponentPropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioFileComponentGetGlobalInfoSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentGetGlobalInfo", "10.4", _audioFileComponentGetGlobalInfoErr)
	}
	_r1 := appleffi.Call6(_audioFileComponentGetGlobalInfoSymbol, uintptr(inComponent), uintptr(inPropertyID), uintptr(inSpecifierSize), uintptr(inSpecifier), uintptr(unsafe.Pointer(ioPropertyDataSize)), uintptr(outPropertyData))
	return int32(_r1), nil
}

// AudioFileComponentGetGlobalInfo.
//
// It panics if AudioFileComponentGetGlobalInfo is unavailable at run time;
// use [TryAudioFileComponentGetGlobalInfo] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentGetGlobalInfo(_:_:_:_:_:_:)
func AudioFileComponentGetGlobalInfo(inComponent AudioFileComponent, inPropertyID AudioFileComponentPropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioFileComponentGetGlobalInfo(inComponent, inPropertyID, inSpecifierSize, inSpecifier, ioPropertyDataSize, outPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentGetGlobalInfoSizeSymbol uintptr
var _audioFileComponentGetGlobalInfoSizeErr error

// TryAudioFileComponentGetGlobalInfoSize is like [AudioFileComponentGetGlobalInfoSize] but returns an error
// instead of panicking if AudioFileComponentGetGlobalInfoSize is unavailable at run time.
func TryAudioFileComponentGetGlobalInfoSize(inComponent AudioFileComponent, inPropertyID AudioFileComponentPropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, outPropertySize *uint32) (int32, error) {
	if _audioFileComponentGetGlobalInfoSizeSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentGetGlobalInfoSize", "10.4", _audioFileComponentGetGlobalInfoSizeErr)
	}
	_r1 := appleffi.Call5(_audioFileComponentGetGlobalInfoSizeSymbol, uintptr(inComponent), uintptr(inPropertyID), uintptr(inSpecifierSize), uintptr(inSpecifier), uintptr(unsafe.Pointer(outPropertySize)))
	return int32(_r1), nil
}

// AudioFileComponentGetGlobalInfoSize.
//
// It panics if AudioFileComponentGetGlobalInfoSize is unavailable at run time;
// use [TryAudioFileComponentGetGlobalInfoSize] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentGetGlobalInfoSize(_:_:_:_:_:)
func AudioFileComponentGetGlobalInfoSize(inComponent AudioFileComponent, inPropertyID AudioFileComponentPropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, outPropertySize *uint32) int32 {
	result, callErr := TryAudioFileComponentGetGlobalInfoSize(inComponent, inPropertyID, inSpecifierSize, inSpecifier, outPropertySize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentGetPropertySymbol uintptr
var _audioFileComponentGetPropertyErr error

// TryAudioFileComponentGetProperty is like [AudioFileComponentGetProperty] but returns an error
// instead of panicking if AudioFileComponentGetProperty is unavailable at run time.
func TryAudioFileComponentGetProperty(inComponent AudioFileComponent, inPropertyID AudioFileComponentPropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioFileComponentGetPropertySymbol == 0 {
		return 0, symbolCallError("AudioFileComponentGetProperty", "10.4", _audioFileComponentGetPropertyErr)
	}
	_r1 := appleffi.Call4(_audioFileComponentGetPropertySymbol, uintptr(inComponent), uintptr(inPropertyID), uintptr(unsafe.Pointer(ioPropertyDataSize)), uintptr(outPropertyData))
	return int32(_r1), nil
}

// AudioFileComponentGetProperty.
//
// It panics if AudioFileComponentGetProperty is unavailable at run time;
// use [TryAudioFileComponentGetProperty] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentGetProperty(_:_:_:_:)
func AudioFileComponentGetProperty(inComponent AudioFileComponent, inPropertyID AudioFileComponentPropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioFileComponentGetProperty(inComponent, inPropertyID, ioPropertyDataSize, outPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentGetPropertyInfoSymbol uintptr
var _audioFileComponentGetPropertyInfoErr error

// TryAudioFileComponentGetPropertyInfo is like [AudioFileComponentGetPropertyInfo] but returns an error
// instead of panicking if AudioFileComponentGetPropertyInfo is unavailable at run time.
func TryAudioFileComponentGetPropertyInfo(inComponent AudioFileComponent, inPropertyID AudioFileComponentPropertyID, outPropertySize *uint32, outWritable *uint32) (int32, error) {
	if _audioFileComponentGetPropertyInfoSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentGetPropertyInfo", "10.4", _audioFileComponentGetPropertyInfoErr)
	}
	_r1 := appleffi.Call4(_audioFileComponentGetPropertyInfoSymbol, uintptr(inComponent), uintptr(inPropertyID), uintptr(unsafe.Pointer(outPropertySize)), uintptr(unsafe.Pointer(outWritable)))
	return int32(_r1), nil
}

// AudioFileComponentGetPropertyInfo.
//
// It panics if AudioFileComponentGetPropertyInfo is unavailable at run time;
// use [TryAudioFileComponentGetPropertyInfo] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentGetPropertyInfo(_:_:_:_:)
func AudioFileComponentGetPropertyInfo(inComponent AudioFileComponent, inPropertyID AudioFileComponentPropertyID, outPropertySize *uint32, outWritable *uint32) int32 {
	result, callErr := TryAudioFileComponentGetPropertyInfo(inComponent, inPropertyID, outPropertySize, outWritable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentGetUserDataSymbol uintptr
var _audioFileComponentGetUserDataErr error

// TryAudioFileComponentGetUserData is like [AudioFileComponentGetUserData] but returns an error
// instead of panicking if AudioFileComponentGetUserData is unavailable at run time.
func TryAudioFileComponentGetUserData(inComponent AudioFileComponent, inUserDataID uint32, inIndex uint32, ioUserDataSize *uint32, outUserData unsafe.Pointer) (int32, error) {
	if _audioFileComponentGetUserDataSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentGetUserData", "10.4", _audioFileComponentGetUserDataErr)
	}
	_r1 := appleffi.Call5(_audioFileComponentGetUserDataSymbol, uintptr(inComponent), uintptr(inUserDataID), uintptr(inIndex), uintptr(unsafe.Pointer(ioUserDataSize)), uintptr(outUserData))
	return int32(_r1), nil
}

// AudioFileComponentGetUserData.
//
// It panics if AudioFileComponentGetUserData is unavailable at run time;
// use [TryAudioFileComponentGetUserData] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentGetUserData(_:_:_:_:_:)
func AudioFileComponentGetUserData(inComponent AudioFileComponent, inUserDataID uint32, inIndex uint32, ioUserDataSize *uint32, outUserData unsafe.Pointer) int32 {
	result, callErr := TryAudioFileComponentGetUserData(inComponent, inUserDataID, inIndex, ioUserDataSize, outUserData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentGetUserDataAtOffsetSymbol uintptr
var _audioFileComponentGetUserDataAtOffsetErr error

// TryAudioFileComponentGetUserDataAtOffset is like [AudioFileComponentGetUserDataAtOffset] but returns an error
// instead of panicking if AudioFileComponentGetUserDataAtOffset is unavailable at run time.
func TryAudioFileComponentGetUserDataAtOffset(inComponent AudioFileComponent, inUserDataID uint32, inIndex uint32, inOffset int64, ioUserDataSize *uint32, outUserData unsafe.Pointer) (int32, error) {
	if _audioFileComponentGetUserDataAtOffsetSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentGetUserDataAtOffset", "14.0", _audioFileComponentGetUserDataAtOffsetErr)
	}
	_r1 := appleffi.Call6(_audioFileComponentGetUserDataAtOffsetSymbol, uintptr(inComponent), uintptr(inUserDataID), uintptr(inIndex), uintptr(inOffset), uintptr(unsafe.Pointer(ioUserDataSize)), uintptr(outUserData))
	return int32(_r1), nil
}

// AudioFileComponentGetUserDataAtOffset.
//
// It panics if AudioFileComponentGetUserDataAtOffset is unavailable at run time;
// use [TryAudioFileComponentGetUserDataAtOffset] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentGetUserDataAtOffset(_:_:_:_:_:_:)
func AudioFileComponentGetUserDataAtOffset(inComponent AudioFileComponent, inUserDataID uint32, inIndex uint32, inOffset int64, ioUserDataSize *uint32, outUserData unsafe.Pointer) int32 {
	result, callErr := TryAudioFileComponentGetUserDataAtOffset(inComponent, inUserDataID, inIndex, inOffset, ioUserDataSize, outUserData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentGetUserDataSizeSymbol uintptr
var _audioFileComponentGetUserDataSizeErr error

// TryAudioFileComponentGetUserDataSize is like [AudioFileComponentGetUserDataSize] but returns an error
// instead of panicking if AudioFileComponentGetUserDataSize is unavailable at run time.
func TryAudioFileComponentGetUserDataSize(inComponent AudioFileComponent, inUserDataID uint32, inIndex uint32, outUserDataSize *uint32) (int32, error) {
	if _audioFileComponentGetUserDataSizeSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentGetUserDataSize", "10.4", _audioFileComponentGetUserDataSizeErr)
	}
	_r1 := appleffi.Call4(_audioFileComponentGetUserDataSizeSymbol, uintptr(inComponent), uintptr(inUserDataID), uintptr(inIndex), uintptr(unsafe.Pointer(outUserDataSize)))
	return int32(_r1), nil
}

// AudioFileComponentGetUserDataSize.
//
// It panics if AudioFileComponentGetUserDataSize is unavailable at run time;
// use [TryAudioFileComponentGetUserDataSize] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentGetUserDataSize(_:_:_:_:)
func AudioFileComponentGetUserDataSize(inComponent AudioFileComponent, inUserDataID uint32, inIndex uint32, outUserDataSize *uint32) int32 {
	result, callErr := TryAudioFileComponentGetUserDataSize(inComponent, inUserDataID, inIndex, outUserDataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentGetUserDataSize64Symbol uintptr
var _audioFileComponentGetUserDataSize64Err error

// TryAudioFileComponentGetUserDataSize64 is like [AudioFileComponentGetUserDataSize64] but returns an error
// instead of panicking if AudioFileComponentGetUserDataSize64 is unavailable at run time.
func TryAudioFileComponentGetUserDataSize64(inComponent AudioFileComponent, inUserDataID uint32, inIndex uint32, outUserDataSize *uint64) (int32, error) {
	if _audioFileComponentGetUserDataSize64Symbol == 0 {
		return 0, symbolCallError("AudioFileComponentGetUserDataSize64", "14.0", _audioFileComponentGetUserDataSize64Err)
	}
	_r1 := appleffi.Call4(_audioFileComponentGetUserDataSize64Symbol, uintptr(inComponent), uintptr(inUserDataID), uintptr(inIndex), uintptr(unsafe.Pointer(outUserDataSize)))
	return int32(_r1), nil
}

// AudioFileComponentGetUserDataSize64.
//
// It panics if AudioFileComponentGetUserDataSize64 is unavailable at run time;
// use [TryAudioFileComponentGetUserDataSize64] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentGetUserDataSize64(_:_:_:_:)
func AudioFileComponentGetUserDataSize64(inComponent AudioFileComponent, inUserDataID uint32, inIndex uint32, outUserDataSize *uint64) int32 {
	result, callErr := TryAudioFileComponentGetUserDataSize64(inComponent, inUserDataID, inIndex, outUserDataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentInitializeSymbol uintptr
var _audioFileComponentInitializeErr error

// TryAudioFileComponentInitialize is like [AudioFileComponentInitialize] but returns an error
// instead of panicking if AudioFileComponentInitialize is unavailable at run time.
func TryAudioFileComponentInitialize(inComponent AudioFileComponent, inFileRef uintptr, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags uint32) (int32, error) {
	if _audioFileComponentInitializeSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentInitialize", "10.4", _audioFileComponentInitializeErr)
	}
	_r1 := appleffi.Call4(_audioFileComponentInitializeSymbol, uintptr(inComponent), inFileRef, uintptr(unsafe.Pointer(inFormat)), uintptr(inFlags))
	return int32(_r1), nil
}

// AudioFileComponentInitialize.
//
// It panics if AudioFileComponentInitialize is unavailable at run time;
// use [TryAudioFileComponentInitialize] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentInitialize
func AudioFileComponentInitialize(inComponent AudioFileComponent, inFileRef uintptr, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags uint32) int32 {
	result, callErr := TryAudioFileComponentInitialize(inComponent, inFileRef, inFormat, inFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentInitializeWithCallbacks func(inComponent AudioFileComponent, inClientData unsafe.Pointer, inReadFunc AudioFile_ReadProc, inWriteFunc AudioFile_WriteProc, inGetSizeFunc AudioFile_GetSizeProc, inSetSizeFunc AudioFile_SetSizeProc, inFileType uint32, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags uint32) int32
var _audioFileComponentInitializeWithCallbacksErr error

// TryAudioFileComponentInitializeWithCallbacks is like [AudioFileComponentInitializeWithCallbacks] but returns an error
// instead of panicking if AudioFileComponentInitializeWithCallbacks is unavailable at run time.
func TryAudioFileComponentInitializeWithCallbacks(inComponent AudioFileComponent, inClientData unsafe.Pointer, inReadFunc AudioFile_ReadProc, inWriteFunc AudioFile_WriteProc, inGetSizeFunc AudioFile_GetSizeProc, inSetSizeFunc AudioFile_SetSizeProc, inFileType uint32, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags uint32) (int32, error) {
	if _audioFileComponentInitializeWithCallbacks == nil {
		return 0, symbolCallError("AudioFileComponentInitializeWithCallbacks", "10.4", _audioFileComponentInitializeWithCallbacksErr)
	}
	return _audioFileComponentInitializeWithCallbacks(inComponent, inClientData, inReadFunc, inWriteFunc, inGetSizeFunc, inSetSizeFunc, inFileType, inFormat, inFlags), nil
}

// AudioFileComponentInitializeWithCallbacks.
//
// It panics if AudioFileComponentInitializeWithCallbacks is unavailable at run time;
// use [TryAudioFileComponentInitializeWithCallbacks] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentInitializeWithCallbacks(_:_:_:_:_:_:_:_:_:)
func AudioFileComponentInitializeWithCallbacks(inComponent AudioFileComponent, inClientData unsafe.Pointer, inReadFunc AudioFile_ReadProc, inWriteFunc AudioFile_WriteProc, inGetSizeFunc AudioFile_GetSizeProc, inSetSizeFunc AudioFile_SetSizeProc, inFileType uint32, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags uint32) int32 {
	result, callErr := TryAudioFileComponentInitializeWithCallbacks(inComponent, inClientData, inReadFunc, inWriteFunc, inGetSizeFunc, inSetSizeFunc, inFileType, inFormat, inFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentOpenFileSymbol uintptr
var _audioFileComponentOpenFileErr error

// TryAudioFileComponentOpenFile is like [AudioFileComponentOpenFile] but returns an error
// instead of panicking if AudioFileComponentOpenFile is unavailable at run time.
func TryAudioFileComponentOpenFile(inComponent AudioFileComponent, inFileRef uintptr, inPermissions int8, inRefNum int16) (int32, error) {
	if _audioFileComponentOpenFileSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentOpenFile", "10.4", _audioFileComponentOpenFileErr)
	}
	_r1 := appleffi.Call4(_audioFileComponentOpenFileSymbol, uintptr(inComponent), inFileRef, uintptr(inPermissions), uintptr(inRefNum))
	return int32(_r1), nil
}

// AudioFileComponentOpenFile.
//
// It panics if AudioFileComponentOpenFile is unavailable at run time;
// use [TryAudioFileComponentOpenFile] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentOpenFile
func AudioFileComponentOpenFile(inComponent AudioFileComponent, inFileRef uintptr, inPermissions int8, inRefNum int16) int32 {
	result, callErr := TryAudioFileComponentOpenFile(inComponent, inFileRef, inPermissions, inRefNum)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentOpenURLSymbol uintptr
var _audioFileComponentOpenURLErr error

// TryAudioFileComponentOpenURL is like [AudioFileComponentOpenURL] but returns an error
// instead of panicking if AudioFileComponentOpenURL is unavailable at run time.
func TryAudioFileComponentOpenURL(inComponent AudioFileComponent, inFileRef corefoundation.CFURLRef, inPermissions int8, inFileDescriptor int32) (int32, error) {
	if _audioFileComponentOpenURLSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentOpenURL", "10.5", _audioFileComponentOpenURLErr)
	}
	_r1 := appleffi.Call4(_audioFileComponentOpenURLSymbol, uintptr(inComponent), uintptr(inFileRef), uintptr(inPermissions), uintptr(inFileDescriptor))
	return int32(_r1), nil
}

// AudioFileComponentOpenURL.
//
// It panics if AudioFileComponentOpenURL is unavailable at run time;
// use [TryAudioFileComponentOpenURL] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentOpenURL(_:_:_:_:)
func AudioFileComponentOpenURL(inComponent AudioFileComponent, inFileRef corefoundation.CFURLRef, inPermissions int8, inFileDescriptor int32) int32 {
	result, callErr := TryAudioFileComponentOpenURL(inComponent, inFileRef, inPermissions, inFileDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentOpenWithCallbacks func(inComponent AudioFileComponent, inClientData unsafe.Pointer, inReadFunc AudioFile_ReadProc, inWriteFunc AudioFile_WriteProc, inGetSizeFunc AudioFile_GetSizeProc, inSetSizeFunc AudioFile_SetSizeProc) int32
var _audioFileComponentOpenWithCallbacksErr error

// TryAudioFileComponentOpenWithCallbacks is like [AudioFileComponentOpenWithCallbacks] but returns an error
// instead of panicking if AudioFileComponentOpenWithCallbacks is unavailable at run time.
func TryAudioFileComponentOpenWithCallbacks(inComponent AudioFileComponent, inClientData unsafe.Pointer, inReadFunc AudioFile_ReadProc, inWriteFunc AudioFile_WriteProc, inGetSizeFunc AudioFile_GetSizeProc, inSetSizeFunc AudioFile_SetSizeProc) (int32, error) {
	if _audioFileComponentOpenWithCallbacks == nil {
		return 0, symbolCallError("AudioFileComponentOpenWithCallbacks", "10.4", _audioFileComponentOpenWithCallbacksErr)
	}
	return _audioFileComponentOpenWithCallbacks(inComponent, inClientData, inReadFunc, inWriteFunc, inGetSizeFunc, inSetSizeFunc), nil
}

// AudioFileComponentOpenWithCallbacks.
//
// It panics if AudioFileComponentOpenWithCallbacks is unavailable at run time;
// use [TryAudioFileComponentOpenWithCallbacks] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentOpenWithCallbacks(_:_:_:_:_:_:)
func AudioFileComponentOpenWithCallbacks(inComponent AudioFileComponent, inClientData unsafe.Pointer, inReadFunc AudioFile_ReadProc, inWriteFunc AudioFile_WriteProc, inGetSizeFunc AudioFile_GetSizeProc, inSetSizeFunc AudioFile_SetSizeProc) int32 {
	result, callErr := TryAudioFileComponentOpenWithCallbacks(inComponent, inClientData, inReadFunc, inWriteFunc, inGetSizeFunc, inSetSizeFunc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentOptimizeSymbol uintptr
var _audioFileComponentOptimizeErr error

// TryAudioFileComponentOptimize is like [AudioFileComponentOptimize] but returns an error
// instead of panicking if AudioFileComponentOptimize is unavailable at run time.
func TryAudioFileComponentOptimize(inComponent AudioFileComponent) (int32, error) {
	if _audioFileComponentOptimizeSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentOptimize", "10.4", _audioFileComponentOptimizeErr)
	}
	_r1 := appleffi.Call1(_audioFileComponentOptimizeSymbol, uintptr(inComponent))
	return int32(_r1), nil
}

// AudioFileComponentOptimize.
//
// It panics if AudioFileComponentOptimize is unavailable at run time;
// use [TryAudioFileComponentOptimize] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentOptimize(_:)
func AudioFileComponentOptimize(inComponent AudioFileComponent) int32 {
	result, callErr := TryAudioFileComponentOptimize(inComponent)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentReadBytesSymbol uintptr
var _audioFileComponentReadBytesErr error

// TryAudioFileComponentReadBytes is like [AudioFileComponentReadBytes] but returns an error
// instead of panicking if AudioFileComponentReadBytes is unavailable at run time.
func TryAudioFileComponentReadBytes(inComponent AudioFileComponent, inUseCache bool, inStartingByte int64, ioNumBytes *uint32, outBuffer unsafe.Pointer) (int32, error) {
	if _audioFileComponentReadBytesSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentReadBytes", "10.4", _audioFileComponentReadBytesErr)
	}
	_r1 := appleffi.Call5(_audioFileComponentReadBytesSymbol, uintptr(inComponent), ffiBoolToUintptr(inUseCache), uintptr(inStartingByte), uintptr(unsafe.Pointer(ioNumBytes)), uintptr(outBuffer))
	return int32(_r1), nil
}

// AudioFileComponentReadBytes.
//
// It panics if AudioFileComponentReadBytes is unavailable at run time;
// use [TryAudioFileComponentReadBytes] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentReadBytes(_:_:_:_:_:)
func AudioFileComponentReadBytes(inComponent AudioFileComponent, inUseCache bool, inStartingByte int64, ioNumBytes *uint32, outBuffer unsafe.Pointer) int32 {
	result, callErr := TryAudioFileComponentReadBytes(inComponent, inUseCache, inStartingByte, ioNumBytes, outBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentReadPacketDataSymbol uintptr
var _audioFileComponentReadPacketDataErr error

// TryAudioFileComponentReadPacketData is like [AudioFileComponentReadPacketData] but returns an error
// instead of panicking if AudioFileComponentReadPacketData is unavailable at run time.
func TryAudioFileComponentReadPacketData(inComponent AudioFileComponent, inUseCache bool, ioNumBytes *uint32, outPacketDescriptions *coreaudiotypes.AudioStreamPacketDescription, inStartingPacket int64, ioNumPackets *uint32, outBuffer unsafe.Pointer) (int32, error) {
	if _audioFileComponentReadPacketDataSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentReadPacketData", "10.4", _audioFileComponentReadPacketDataErr)
	}
	_r1 := appleffi.Call7(_audioFileComponentReadPacketDataSymbol, uintptr(inComponent), ffiBoolToUintptr(inUseCache), uintptr(unsafe.Pointer(ioNumBytes)), uintptr(unsafe.Pointer(outPacketDescriptions)), uintptr(inStartingPacket), uintptr(unsafe.Pointer(ioNumPackets)), uintptr(outBuffer))
	return int32(_r1), nil
}

// AudioFileComponentReadPacketData.
//
// It panics if AudioFileComponentReadPacketData is unavailable at run time;
// use [TryAudioFileComponentReadPacketData] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentReadPacketData(_:_:_:_:_:_:_:)
func AudioFileComponentReadPacketData(inComponent AudioFileComponent, inUseCache bool, ioNumBytes *uint32, outPacketDescriptions *coreaudiotypes.AudioStreamPacketDescription, inStartingPacket int64, ioNumPackets *uint32, outBuffer unsafe.Pointer) int32 {
	result, callErr := TryAudioFileComponentReadPacketData(inComponent, inUseCache, ioNumBytes, outPacketDescriptions, inStartingPacket, ioNumPackets, outBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentReadPacketsSymbol uintptr
var _audioFileComponentReadPacketsErr error

// TryAudioFileComponentReadPackets is like [AudioFileComponentReadPackets] but returns an error
// instead of panicking if AudioFileComponentReadPackets is unavailable at run time.
func TryAudioFileComponentReadPackets(inComponent AudioFileComponent, inUseCache bool, outNumBytes *uint32, outPacketDescriptions *coreaudiotypes.AudioStreamPacketDescription, inStartingPacket int64, ioNumPackets *uint32, outBuffer unsafe.Pointer) (int32, error) {
	if _audioFileComponentReadPacketsSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentReadPackets", "10.4", _audioFileComponentReadPacketsErr)
	}
	_r1 := appleffi.Call7(_audioFileComponentReadPacketsSymbol, uintptr(inComponent), ffiBoolToUintptr(inUseCache), uintptr(unsafe.Pointer(outNumBytes)), uintptr(unsafe.Pointer(outPacketDescriptions)), uintptr(inStartingPacket), uintptr(unsafe.Pointer(ioNumPackets)), uintptr(outBuffer))
	return int32(_r1), nil
}

// AudioFileComponentReadPackets.
//
// It panics if AudioFileComponentReadPackets is unavailable at run time;
// use [TryAudioFileComponentReadPackets] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentReadPackets(_:_:_:_:_:_:_:)
func AudioFileComponentReadPackets(inComponent AudioFileComponent, inUseCache bool, outNumBytes *uint32, outPacketDescriptions *coreaudiotypes.AudioStreamPacketDescription, inStartingPacket int64, ioNumPackets *uint32, outBuffer unsafe.Pointer) int32 {
	result, callErr := TryAudioFileComponentReadPackets(inComponent, inUseCache, outNumBytes, outPacketDescriptions, inStartingPacket, ioNumPackets, outBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentRemoveUserDataSymbol uintptr
var _audioFileComponentRemoveUserDataErr error

// TryAudioFileComponentRemoveUserData is like [AudioFileComponentRemoveUserData] but returns an error
// instead of panicking if AudioFileComponentRemoveUserData is unavailable at run time.
func TryAudioFileComponentRemoveUserData(inComponent AudioFileComponent, inUserDataID uint32, inIndex uint32) (int32, error) {
	if _audioFileComponentRemoveUserDataSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentRemoveUserData", "10.5", _audioFileComponentRemoveUserDataErr)
	}
	_r1 := appleffi.Call3(_audioFileComponentRemoveUserDataSymbol, uintptr(inComponent), uintptr(inUserDataID), uintptr(inIndex))
	return int32(_r1), nil
}

// AudioFileComponentRemoveUserData.
//
// It panics if AudioFileComponentRemoveUserData is unavailable at run time;
// use [TryAudioFileComponentRemoveUserData] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentRemoveUserData(_:_:_:)
func AudioFileComponentRemoveUserData(inComponent AudioFileComponent, inUserDataID uint32, inIndex uint32) int32 {
	result, callErr := TryAudioFileComponentRemoveUserData(inComponent, inUserDataID, inIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentSetPropertySymbol uintptr
var _audioFileComponentSetPropertyErr error

// TryAudioFileComponentSetProperty is like [AudioFileComponentSetProperty] but returns an error
// instead of panicking if AudioFileComponentSetProperty is unavailable at run time.
func TryAudioFileComponentSetProperty(inComponent AudioFileComponent, inPropertyID AudioFileComponentPropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _audioFileComponentSetPropertySymbol == 0 {
		return 0, symbolCallError("AudioFileComponentSetProperty", "10.4", _audioFileComponentSetPropertyErr)
	}
	_r1 := appleffi.Call4(_audioFileComponentSetPropertySymbol, uintptr(inComponent), uintptr(inPropertyID), uintptr(inPropertyDataSize), uintptr(inPropertyData))
	return int32(_r1), nil
}

// AudioFileComponentSetProperty.
//
// It panics if AudioFileComponentSetProperty is unavailable at run time;
// use [TryAudioFileComponentSetProperty] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentSetProperty(_:_:_:_:)
func AudioFileComponentSetProperty(inComponent AudioFileComponent, inPropertyID AudioFileComponentPropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioFileComponentSetProperty(inComponent, inPropertyID, inPropertyDataSize, inPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentSetUserDataSymbol uintptr
var _audioFileComponentSetUserDataErr error

// TryAudioFileComponentSetUserData is like [AudioFileComponentSetUserData] but returns an error
// instead of panicking if AudioFileComponentSetUserData is unavailable at run time.
func TryAudioFileComponentSetUserData(inComponent AudioFileComponent, inUserDataID uint32, inIndex uint32, inUserDataSize uint32, inUserData unsafe.Pointer) (int32, error) {
	if _audioFileComponentSetUserDataSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentSetUserData", "10.4", _audioFileComponentSetUserDataErr)
	}
	_r1 := appleffi.Call5(_audioFileComponentSetUserDataSymbol, uintptr(inComponent), uintptr(inUserDataID), uintptr(inIndex), uintptr(inUserDataSize), uintptr(inUserData))
	return int32(_r1), nil
}

// AudioFileComponentSetUserData.
//
// It panics if AudioFileComponentSetUserData is unavailable at run time;
// use [TryAudioFileComponentSetUserData] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentSetUserData(_:_:_:_:_:)
func AudioFileComponentSetUserData(inComponent AudioFileComponent, inUserDataID uint32, inIndex uint32, inUserDataSize uint32, inUserData unsafe.Pointer) int32 {
	result, callErr := TryAudioFileComponentSetUserData(inComponent, inUserDataID, inIndex, inUserDataSize, inUserData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentWriteBytesSymbol uintptr
var _audioFileComponentWriteBytesErr error

// TryAudioFileComponentWriteBytes is like [AudioFileComponentWriteBytes] but returns an error
// instead of panicking if AudioFileComponentWriteBytes is unavailable at run time.
func TryAudioFileComponentWriteBytes(inComponent AudioFileComponent, inUseCache bool, inStartingByte int64, ioNumBytes *uint32, inBuffer unsafe.Pointer) (int32, error) {
	if _audioFileComponentWriteBytesSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentWriteBytes", "10.4", _audioFileComponentWriteBytesErr)
	}
	_r1 := appleffi.Call5(_audioFileComponentWriteBytesSymbol, uintptr(inComponent), ffiBoolToUintptr(inUseCache), uintptr(inStartingByte), uintptr(unsafe.Pointer(ioNumBytes)), uintptr(inBuffer))
	return int32(_r1), nil
}

// AudioFileComponentWriteBytes.
//
// It panics if AudioFileComponentWriteBytes is unavailable at run time;
// use [TryAudioFileComponentWriteBytes] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentWriteBytes(_:_:_:_:_:)
func AudioFileComponentWriteBytes(inComponent AudioFileComponent, inUseCache bool, inStartingByte int64, ioNumBytes *uint32, inBuffer unsafe.Pointer) int32 {
	result, callErr := TryAudioFileComponentWriteBytes(inComponent, inUseCache, inStartingByte, ioNumBytes, inBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileComponentWritePacketsSymbol uintptr
var _audioFileComponentWritePacketsErr error

// TryAudioFileComponentWritePackets is like [AudioFileComponentWritePackets] but returns an error
// instead of panicking if AudioFileComponentWritePackets is unavailable at run time.
func TryAudioFileComponentWritePackets(inComponent AudioFileComponent, inUseCache bool, inNumBytes uint32, inPacketDescriptions *coreaudiotypes.AudioStreamPacketDescription, inStartingPacket int64, ioNumPackets *uint32, inBuffer unsafe.Pointer) (int32, error) {
	if _audioFileComponentWritePacketsSymbol == 0 {
		return 0, symbolCallError("AudioFileComponentWritePackets", "10.4", _audioFileComponentWritePacketsErr)
	}
	_r1 := appleffi.Call7(_audioFileComponentWritePacketsSymbol, uintptr(inComponent), ffiBoolToUintptr(inUseCache), uintptr(inNumBytes), uintptr(unsafe.Pointer(inPacketDescriptions)), uintptr(inStartingPacket), uintptr(unsafe.Pointer(ioNumPackets)), uintptr(inBuffer))
	return int32(_r1), nil
}

// AudioFileComponentWritePackets.
//
// It panics if AudioFileComponentWritePackets is unavailable at run time;
// use [TryAudioFileComponentWritePackets] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileComponentWritePackets(_:_:_:_:_:_:_:)
func AudioFileComponentWritePackets(inComponent AudioFileComponent, inUseCache bool, inNumBytes uint32, inPacketDescriptions *coreaudiotypes.AudioStreamPacketDescription, inStartingPacket int64, ioNumPackets *uint32, inBuffer unsafe.Pointer) int32 {
	result, callErr := TryAudioFileComponentWritePackets(inComponent, inUseCache, inNumBytes, inPacketDescriptions, inStartingPacket, ioNumPackets, inBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileCountUserDataSymbol uintptr
var _audioFileCountUserDataErr error

// TryAudioFileCountUserData is like [AudioFileCountUserData] but returns an error
// instead of panicking if AudioFileCountUserData is unavailable at run time.
func TryAudioFileCountUserData(inAudioFile AudioFileID, inUserDataID uint32, outNumberItems *uint32) (int32, error) {
	if _audioFileCountUserDataSymbol == 0 {
		return 0, symbolCallError("AudioFileCountUserData", "10.4", _audioFileCountUserDataErr)
	}
	_r1 := appleffi.Call3(_audioFileCountUserDataSymbol, uintptr(inAudioFile), uintptr(inUserDataID), uintptr(unsafe.Pointer(outNumberItems)))
	return int32(_r1), nil
}

// AudioFileCountUserData gets the number of user data items with a specified ID in a file.
//
// It panics if AudioFileCountUserData is unavailable at run time;
// use [TryAudioFileCountUserData] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileCountUserData(_:_:_:)
func AudioFileCountUserData(inAudioFile AudioFileID, inUserDataID uint32, outNumberItems *uint32) int32 {
	result, callErr := TryAudioFileCountUserData(inAudioFile, inUserDataID, outNumberItems)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileCreateSymbol uintptr
var _audioFileCreateErr error

// TryAudioFileCreate is like [AudioFileCreate] but returns an error
// instead of panicking if AudioFileCreate is unavailable at run time.
func TryAudioFileCreate(inParentRef uintptr, inFileName corefoundation.CFStringRef, inFileType AudioFileTypeID, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags AudioFileFlags, outNewFileRef uintptr, outAudioFile *AudioFileID) (int32, error) {
	if _audioFileCreateSymbol == 0 {
		return 0, symbolCallError("AudioFileCreate", "10.2", _audioFileCreateErr)
	}
	_r1 := appleffi.Call7(_audioFileCreateSymbol, inParentRef, uintptr(inFileName), uintptr(inFileType), uintptr(unsafe.Pointer(inFormat)), uintptr(inFlags), outNewFileRef, uintptr(unsafe.Pointer(outAudioFile)))
	return int32(_r1), nil
}

// AudioFileCreate.
//
// It panics if AudioFileCreate is unavailable at run time;
// use [TryAudioFileCreate] to get an error instead.
//
// Introduced in macOS 10.2.
//
// Deprecated: Deprecated since macOS 10.6. Deprecated. Use [AudioFileCreateWithURL(_:_:_:_:_:)](<https://developer.apple.com/documentation/AudioToolbox/AudioFileCreateWithURL(_:_:_:_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileCreate
func AudioFileCreate(inParentRef uintptr, inFileName corefoundation.CFStringRef, inFileType AudioFileTypeID, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags AudioFileFlags, outNewFileRef uintptr, outAudioFile *AudioFileID) int32 {
	result, callErr := TryAudioFileCreate(inParentRef, inFileName, inFileType, inFormat, inFlags, outNewFileRef, outAudioFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileCreateWithURLSymbol uintptr
var _audioFileCreateWithURLErr error

// TryAudioFileCreateWithURL is like [AudioFileCreateWithURL] but returns an error
// instead of panicking if AudioFileCreateWithURL is unavailable at run time.
func TryAudioFileCreateWithURL(inFileRef corefoundation.CFURLRef, inFileType AudioFileTypeID, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags AudioFileFlags, outAudioFile *AudioFileID) (int32, error) {
	if _audioFileCreateWithURLSymbol == 0 {
		return 0, symbolCallError("AudioFileCreateWithURL", "10.5", _audioFileCreateWithURLErr)
	}
	_r1 := appleffi.Call5(_audioFileCreateWithURLSymbol, uintptr(inFileRef), uintptr(inFileType), uintptr(unsafe.Pointer(inFormat)), uintptr(inFlags), uintptr(unsafe.Pointer(outAudioFile)))
	return int32(_r1), nil
}

// AudioFileCreateWithURL creates a new audio file, or initializes an existing file, specified by a URL.
//
// It panics if AudioFileCreateWithURL is unavailable at run time;
// use [TryAudioFileCreateWithURL] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileCreateWithURL(_:_:_:_:_:)
func AudioFileCreateWithURL(inFileRef corefoundation.CFURLRef, inFileType AudioFileTypeID, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags AudioFileFlags, outAudioFile *AudioFileID) int32 {
	result, callErr := TryAudioFileCreateWithURL(inFileRef, inFileType, inFormat, inFlags, outAudioFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileGetGlobalInfoSymbol uintptr
var _audioFileGetGlobalInfoErr error

// TryAudioFileGetGlobalInfo is like [AudioFileGetGlobalInfo] but returns an error
// instead of panicking if AudioFileGetGlobalInfo is unavailable at run time.
func TryAudioFileGetGlobalInfo(inPropertyID AudioFilePropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, ioDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioFileGetGlobalInfoSymbol == 0 {
		return 0, symbolCallError("AudioFileGetGlobalInfo", "10.3", _audioFileGetGlobalInfoErr)
	}
	_r1 := appleffi.Call5(_audioFileGetGlobalInfoSymbol, uintptr(inPropertyID), uintptr(inSpecifierSize), uintptr(inSpecifier), uintptr(unsafe.Pointer(ioDataSize)), uintptr(outPropertyData))
	return int32(_r1), nil
}

// AudioFileGetGlobalInfo copies the value of a global property into a buffer.
//
// It panics if AudioFileGetGlobalInfo is unavailable at run time;
// use [TryAudioFileGetGlobalInfo] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileGetGlobalInfo(_:_:_:_:_:)
func AudioFileGetGlobalInfo(inPropertyID AudioFilePropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, ioDataSize *uint32, outPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioFileGetGlobalInfo(inPropertyID, inSpecifierSize, inSpecifier, ioDataSize, outPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileGetGlobalInfoSizeSymbol uintptr
var _audioFileGetGlobalInfoSizeErr error

// TryAudioFileGetGlobalInfoSize is like [AudioFileGetGlobalInfoSize] but returns an error
// instead of panicking if AudioFileGetGlobalInfoSize is unavailable at run time.
func TryAudioFileGetGlobalInfoSize(inPropertyID AudioFilePropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, outDataSize *uint32) (int32, error) {
	if _audioFileGetGlobalInfoSizeSymbol == 0 {
		return 0, symbolCallError("AudioFileGetGlobalInfoSize", "10.3", _audioFileGetGlobalInfoSizeErr)
	}
	_r1 := appleffi.Call4(_audioFileGetGlobalInfoSizeSymbol, uintptr(inPropertyID), uintptr(inSpecifierSize), uintptr(inSpecifier), uintptr(unsafe.Pointer(outDataSize)))
	return int32(_r1), nil
}

// AudioFileGetGlobalInfoSize gets the size of a global audio file property.
//
// It panics if AudioFileGetGlobalInfoSize is unavailable at run time;
// use [TryAudioFileGetGlobalInfoSize] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileGetGlobalInfoSize(_:_:_:_:)
func AudioFileGetGlobalInfoSize(inPropertyID AudioFilePropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, outDataSize *uint32) int32 {
	result, callErr := TryAudioFileGetGlobalInfoSize(inPropertyID, inSpecifierSize, inSpecifier, outDataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileGetPropertySymbol uintptr
var _audioFileGetPropertyErr error

// TryAudioFileGetProperty is like [AudioFileGetProperty] but returns an error
// instead of panicking if AudioFileGetProperty is unavailable at run time.
func TryAudioFileGetProperty(inAudioFile AudioFileID, inPropertyID AudioFilePropertyID, ioDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioFileGetPropertySymbol == 0 {
		return 0, symbolCallError("AudioFileGetProperty", "10.2", _audioFileGetPropertyErr)
	}
	_r1 := appleffi.Call4(_audioFileGetPropertySymbol, uintptr(inAudioFile), uintptr(inPropertyID), uintptr(unsafe.Pointer(ioDataSize)), uintptr(outPropertyData))
	return int32(_r1), nil
}

// AudioFileGetProperty gets the value of an audio file property.
//
// It panics if AudioFileGetProperty is unavailable at run time;
// use [TryAudioFileGetProperty] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileGetProperty(_:_:_:_:)
func AudioFileGetProperty(inAudioFile AudioFileID, inPropertyID AudioFilePropertyID, ioDataSize *uint32, outPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioFileGetProperty(inAudioFile, inPropertyID, ioDataSize, outPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileGetPropertyInfoSymbol uintptr
var _audioFileGetPropertyInfoErr error

// TryAudioFileGetPropertyInfo is like [AudioFileGetPropertyInfo] but returns an error
// instead of panicking if AudioFileGetPropertyInfo is unavailable at run time.
func TryAudioFileGetPropertyInfo(inAudioFile AudioFileID, inPropertyID AudioFilePropertyID, outDataSize *uint32, isWritable *uint32) (int32, error) {
	if _audioFileGetPropertyInfoSymbol == 0 {
		return 0, symbolCallError("AudioFileGetPropertyInfo", "10.2", _audioFileGetPropertyInfoErr)
	}
	_r1 := appleffi.Call4(_audioFileGetPropertyInfoSymbol, uintptr(inAudioFile), uintptr(inPropertyID), uintptr(unsafe.Pointer(outDataSize)), uintptr(unsafe.Pointer(isWritable)))
	return int32(_r1), nil
}

// AudioFileGetPropertyInfo gets information about an audio file property, including the size of the property value and whether the value is writable.
//
// It panics if AudioFileGetPropertyInfo is unavailable at run time;
// use [TryAudioFileGetPropertyInfo] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileGetPropertyInfo(_:_:_:_:)
func AudioFileGetPropertyInfo(inAudioFile AudioFileID, inPropertyID AudioFilePropertyID, outDataSize *uint32, isWritable *uint32) int32 {
	result, callErr := TryAudioFileGetPropertyInfo(inAudioFile, inPropertyID, outDataSize, isWritable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileGetUserDataSymbol uintptr
var _audioFileGetUserDataErr error

// TryAudioFileGetUserData is like [AudioFileGetUserData] but returns an error
// instead of panicking if AudioFileGetUserData is unavailable at run time.
func TryAudioFileGetUserData(inAudioFile AudioFileID, inUserDataID uint32, inIndex uint32, ioUserDataSize *uint32, outUserData unsafe.Pointer) (int32, error) {
	if _audioFileGetUserDataSymbol == 0 {
		return 0, symbolCallError("AudioFileGetUserData", "10.4", _audioFileGetUserDataErr)
	}
	_r1 := appleffi.Call5(_audioFileGetUserDataSymbol, uintptr(inAudioFile), uintptr(inUserDataID), uintptr(inIndex), uintptr(unsafe.Pointer(ioUserDataSize)), uintptr(outUserData))
	return int32(_r1), nil
}

// AudioFileGetUserData gets a chunk from an audio file.
//
// It panics if AudioFileGetUserData is unavailable at run time;
// use [TryAudioFileGetUserData] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileGetUserData(_:_:_:_:_:)
func AudioFileGetUserData(inAudioFile AudioFileID, inUserDataID uint32, inIndex uint32, ioUserDataSize *uint32, outUserData unsafe.Pointer) int32 {
	result, callErr := TryAudioFileGetUserData(inAudioFile, inUserDataID, inIndex, ioUserDataSize, outUserData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileGetUserDataAtOffsetSymbol uintptr
var _audioFileGetUserDataAtOffsetErr error

// TryAudioFileGetUserDataAtOffset is like [AudioFileGetUserDataAtOffset] but returns an error
// instead of panicking if AudioFileGetUserDataAtOffset is unavailable at run time.
func TryAudioFileGetUserDataAtOffset(inAudioFile AudioFileID, inUserDataID uint32, inIndex uint32, inOffset int64, ioUserDataSize *uint32, outUserData unsafe.Pointer) (int32, error) {
	if _audioFileGetUserDataAtOffsetSymbol == 0 {
		return 0, symbolCallError("AudioFileGetUserDataAtOffset", "14.0", _audioFileGetUserDataAtOffsetErr)
	}
	_r1 := appleffi.Call6(_audioFileGetUserDataAtOffsetSymbol, uintptr(inAudioFile), uintptr(inUserDataID), uintptr(inIndex), uintptr(inOffset), uintptr(unsafe.Pointer(ioUserDataSize)), uintptr(outUserData))
	return int32(_r1), nil
}

// AudioFileGetUserDataAtOffset gets part of the data from a chunk in an audio file.
//
// It panics if AudioFileGetUserDataAtOffset is unavailable at run time;
// use [TryAudioFileGetUserDataAtOffset] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileGetUserDataAtOffset(_:_:_:_:_:_:)
func AudioFileGetUserDataAtOffset(inAudioFile AudioFileID, inUserDataID uint32, inIndex uint32, inOffset int64, ioUserDataSize *uint32, outUserData unsafe.Pointer) int32 {
	result, callErr := TryAudioFileGetUserDataAtOffset(inAudioFile, inUserDataID, inIndex, inOffset, ioUserDataSize, outUserData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileGetUserDataSizeSymbol uintptr
var _audioFileGetUserDataSizeErr error

// TryAudioFileGetUserDataSize is like [AudioFileGetUserDataSize] but returns an error
// instead of panicking if AudioFileGetUserDataSize is unavailable at run time.
func TryAudioFileGetUserDataSize(inAudioFile AudioFileID, inUserDataID uint32, inIndex uint32, outUserDataSize *uint32) (int32, error) {
	if _audioFileGetUserDataSizeSymbol == 0 {
		return 0, symbolCallError("AudioFileGetUserDataSize", "10.4", _audioFileGetUserDataSizeErr)
	}
	_r1 := appleffi.Call4(_audioFileGetUserDataSizeSymbol, uintptr(inAudioFile), uintptr(inUserDataID), uintptr(inIndex), uintptr(unsafe.Pointer(outUserDataSize)))
	return int32(_r1), nil
}

// AudioFileGetUserDataSize gets the size of a user data item in an audio file.
//
// It panics if AudioFileGetUserDataSize is unavailable at run time;
// use [TryAudioFileGetUserDataSize] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileGetUserDataSize(_:_:_:_:)
func AudioFileGetUserDataSize(inAudioFile AudioFileID, inUserDataID uint32, inIndex uint32, outUserDataSize *uint32) int32 {
	result, callErr := TryAudioFileGetUserDataSize(inAudioFile, inUserDataID, inIndex, outUserDataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileGetUserDataSize64Symbol uintptr
var _audioFileGetUserDataSize64Err error

// TryAudioFileGetUserDataSize64 is like [AudioFileGetUserDataSize64] but returns an error
// instead of panicking if AudioFileGetUserDataSize64 is unavailable at run time.
func TryAudioFileGetUserDataSize64(inAudioFile AudioFileID, inUserDataID uint32, inIndex uint32, outUserDataSize *uint64) (int32, error) {
	if _audioFileGetUserDataSize64Symbol == 0 {
		return 0, symbolCallError("AudioFileGetUserDataSize64", "14.0", _audioFileGetUserDataSize64Err)
	}
	_r1 := appleffi.Call4(_audioFileGetUserDataSize64Symbol, uintptr(inAudioFile), uintptr(inUserDataID), uintptr(inIndex), uintptr(unsafe.Pointer(outUserDataSize)))
	return int32(_r1), nil
}

// AudioFileGetUserDataSize64 gets the size of a user data item in an audio file.
//
// It panics if AudioFileGetUserDataSize64 is unavailable at run time;
// use [TryAudioFileGetUserDataSize64] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileGetUserDataSize64(_:_:_:_:)
func AudioFileGetUserDataSize64(inAudioFile AudioFileID, inUserDataID uint32, inIndex uint32, outUserDataSize *uint64) int32 {
	result, callErr := TryAudioFileGetUserDataSize64(inAudioFile, inUserDataID, inIndex, outUserDataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileInitializeSymbol uintptr
var _audioFileInitializeErr error

// TryAudioFileInitialize is like [AudioFileInitialize] but returns an error
// instead of panicking if AudioFileInitialize is unavailable at run time.
func TryAudioFileInitialize(inFileRef uintptr, inFileType AudioFileTypeID, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags AudioFileFlags, outAudioFile *AudioFileID) (int32, error) {
	if _audioFileInitializeSymbol == 0 {
		return 0, symbolCallError("AudioFileInitialize", "10.2", _audioFileInitializeErr)
	}
	_r1 := appleffi.Call5(_audioFileInitializeSymbol, inFileRef, uintptr(inFileType), uintptr(unsafe.Pointer(inFormat)), uintptr(inFlags), uintptr(unsafe.Pointer(outAudioFile)))
	return int32(_r1), nil
}

// AudioFileInitialize.
//
// It panics if AudioFileInitialize is unavailable at run time;
// use [TryAudioFileInitialize] to get an error instead.
//
// Introduced in macOS 10.2.
//
// Deprecated: Deprecated since macOS 10.6. Deprecated. Use [AudioFileInitializeWithCallbacks(_:_:_:_:_:_:_:_:_:)](<https://developer.apple.com/documentation/AudioToolbox/AudioFileInitializeWithCallbacks(_:_:_:_:_:_:_:_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileInitialize
func AudioFileInitialize(inFileRef uintptr, inFileType AudioFileTypeID, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags AudioFileFlags, outAudioFile *AudioFileID) int32 {
	result, callErr := TryAudioFileInitialize(inFileRef, inFileType, inFormat, inFlags, outAudioFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileInitializeWithCallbacks func(inClientData unsafe.Pointer, inReadFunc AudioFile_ReadProc, inWriteFunc AudioFile_WriteProc, inGetSizeFunc AudioFile_GetSizeProc, inSetSizeFunc AudioFile_SetSizeProc, inFileType AudioFileTypeID, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags AudioFileFlags, outAudioFile *AudioFileID) int32
var _audioFileInitializeWithCallbacksErr error

// TryAudioFileInitializeWithCallbacks is like [AudioFileInitializeWithCallbacks] but returns an error
// instead of panicking if AudioFileInitializeWithCallbacks is unavailable at run time.
func TryAudioFileInitializeWithCallbacks(inClientData unsafe.Pointer, inReadFunc AudioFile_ReadProc, inWriteFunc AudioFile_WriteProc, inGetSizeFunc AudioFile_GetSizeProc, inSetSizeFunc AudioFile_SetSizeProc, inFileType AudioFileTypeID, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags AudioFileFlags, outAudioFile *AudioFileID) (int32, error) {
	if _audioFileInitializeWithCallbacks == nil {
		return 0, symbolCallError("AudioFileInitializeWithCallbacks", "10.3", _audioFileInitializeWithCallbacksErr)
	}
	return _audioFileInitializeWithCallbacks(inClientData, inReadFunc, inWriteFunc, inGetSizeFunc, inSetSizeFunc, inFileType, inFormat, inFlags, outAudioFile), nil
}

// AudioFileInitializeWithCallbacks deletes the content of an existing file and assigns callbacks to the audio file object.
//
// It panics if AudioFileInitializeWithCallbacks is unavailable at run time;
// use [TryAudioFileInitializeWithCallbacks] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileInitializeWithCallbacks(_:_:_:_:_:_:_:_:_:)
func AudioFileInitializeWithCallbacks(inClientData unsafe.Pointer, inReadFunc AudioFile_ReadProc, inWriteFunc AudioFile_WriteProc, inGetSizeFunc AudioFile_GetSizeProc, inSetSizeFunc AudioFile_SetSizeProc, inFileType AudioFileTypeID, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags AudioFileFlags, outAudioFile *AudioFileID) int32 {
	result, callErr := TryAudioFileInitializeWithCallbacks(inClientData, inReadFunc, inWriteFunc, inGetSizeFunc, inSetSizeFunc, inFileType, inFormat, inFlags, outAudioFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileOpenSymbol uintptr
var _audioFileOpenErr error

// TryAudioFileOpen is like [AudioFileOpen] but returns an error
// instead of panicking if AudioFileOpen is unavailable at run time.
func TryAudioFileOpen(inFileRef uintptr, inPermissions AudioFilePermissions, inFileTypeHint AudioFileTypeID, outAudioFile *AudioFileID) (int32, error) {
	if _audioFileOpenSymbol == 0 {
		return 0, symbolCallError("AudioFileOpen", "10.2", _audioFileOpenErr)
	}
	_r1 := appleffi.Call4(_audioFileOpenSymbol, inFileRef, uintptr(inPermissions), uintptr(inFileTypeHint), uintptr(unsafe.Pointer(outAudioFile)))
	return int32(_r1), nil
}

// AudioFileOpen.
//
// It panics if AudioFileOpen is unavailable at run time;
// use [TryAudioFileOpen] to get an error instead.
//
// Introduced in macOS 10.2.
//
// Deprecated: Deprecated since macOS 10.6. Deprecated. Use [AudioFileOpenURL(_:_:_:_:)](<https://developer.apple.com/documentation/AudioToolbox/AudioFileOpenURL(_:_:_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileOpen
func AudioFileOpen(inFileRef uintptr, inPermissions AudioFilePermissions, inFileTypeHint AudioFileTypeID, outAudioFile *AudioFileID) int32 {
	result, callErr := TryAudioFileOpen(inFileRef, inPermissions, inFileTypeHint, outAudioFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileOpenURLSymbol uintptr
var _audioFileOpenURLErr error

// TryAudioFileOpenURL is like [AudioFileOpenURL] but returns an error
// instead of panicking if AudioFileOpenURL is unavailable at run time.
func TryAudioFileOpenURL(inFileRef corefoundation.CFURLRef, inPermissions AudioFilePermissions, inFileTypeHint AudioFileTypeID, outAudioFile *AudioFileID) (int32, error) {
	if _audioFileOpenURLSymbol == 0 {
		return 0, symbolCallError("AudioFileOpenURL", "10.5", _audioFileOpenURLErr)
	}
	_r1 := appleffi.Call4(_audioFileOpenURLSymbol, uintptr(inFileRef), uintptr(inPermissions), uintptr(inFileTypeHint), uintptr(unsafe.Pointer(outAudioFile)))
	return int32(_r1), nil
}

// AudioFileOpenURL open an existing audio file specified by a URL.
//
// It panics if AudioFileOpenURL is unavailable at run time;
// use [TryAudioFileOpenURL] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileOpenURL(_:_:_:_:)
func AudioFileOpenURL(inFileRef corefoundation.CFURLRef, inPermissions AudioFilePermissions, inFileTypeHint AudioFileTypeID, outAudioFile *AudioFileID) int32 {
	result, callErr := TryAudioFileOpenURL(inFileRef, inPermissions, inFileTypeHint, outAudioFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileOpenWithCallbacks func(inClientData unsafe.Pointer, inReadFunc AudioFile_ReadProc, inWriteFunc AudioFile_WriteProc, inGetSizeFunc AudioFile_GetSizeProc, inSetSizeFunc AudioFile_SetSizeProc, inFileTypeHint AudioFileTypeID, outAudioFile *AudioFileID) int32
var _audioFileOpenWithCallbacksErr error

// TryAudioFileOpenWithCallbacks is like [AudioFileOpenWithCallbacks] but returns an error
// instead of panicking if AudioFileOpenWithCallbacks is unavailable at run time.
func TryAudioFileOpenWithCallbacks(inClientData unsafe.Pointer, inReadFunc AudioFile_ReadProc, inWriteFunc AudioFile_WriteProc, inGetSizeFunc AudioFile_GetSizeProc, inSetSizeFunc AudioFile_SetSizeProc, inFileTypeHint AudioFileTypeID, outAudioFile *AudioFileID) (int32, error) {
	if _audioFileOpenWithCallbacks == nil {
		return 0, symbolCallError("AudioFileOpenWithCallbacks", "10.3", _audioFileOpenWithCallbacksErr)
	}
	return _audioFileOpenWithCallbacks(inClientData, inReadFunc, inWriteFunc, inGetSizeFunc, inSetSizeFunc, inFileTypeHint, outAudioFile), nil
}

// AudioFileOpenWithCallbacks opens an existing file with callbacks you provide.
//
// It panics if AudioFileOpenWithCallbacks is unavailable at run time;
// use [TryAudioFileOpenWithCallbacks] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileOpenWithCallbacks(_:_:_:_:_:_:_:)
func AudioFileOpenWithCallbacks(inClientData unsafe.Pointer, inReadFunc AudioFile_ReadProc, inWriteFunc AudioFile_WriteProc, inGetSizeFunc AudioFile_GetSizeProc, inSetSizeFunc AudioFile_SetSizeProc, inFileTypeHint AudioFileTypeID, outAudioFile *AudioFileID) int32 {
	result, callErr := TryAudioFileOpenWithCallbacks(inClientData, inReadFunc, inWriteFunc, inGetSizeFunc, inSetSizeFunc, inFileTypeHint, outAudioFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileOptimizeSymbol uintptr
var _audioFileOptimizeErr error

// TryAudioFileOptimize is like [AudioFileOptimize] but returns an error
// instead of panicking if AudioFileOptimize is unavailable at run time.
func TryAudioFileOptimize(inAudioFile AudioFileID) (int32, error) {
	if _audioFileOptimizeSymbol == 0 {
		return 0, symbolCallError("AudioFileOptimize", "10.2", _audioFileOptimizeErr)
	}
	_r1 := appleffi.Call1(_audioFileOptimizeSymbol, uintptr(inAudioFile))
	return int32(_r1), nil
}

// AudioFileOptimize consolidates audio data and performs other internal optimizations of the file structure.
//
// It panics if AudioFileOptimize is unavailable at run time;
// use [TryAudioFileOptimize] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileOptimize(_:)
func AudioFileOptimize(inAudioFile AudioFileID) int32 {
	result, callErr := TryAudioFileOptimize(inAudioFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileReadBytesSymbol uintptr
var _audioFileReadBytesErr error

// TryAudioFileReadBytes is like [AudioFileReadBytes] but returns an error
// instead of panicking if AudioFileReadBytes is unavailable at run time.
func TryAudioFileReadBytes(inAudioFile AudioFileID, inUseCache bool, inStartingByte int64, ioNumBytes *uint32, outBuffer unsafe.Pointer) (int32, error) {
	if _audioFileReadBytesSymbol == 0 {
		return 0, symbolCallError("AudioFileReadBytes", "10.2", _audioFileReadBytesErr)
	}
	_r1 := appleffi.Call5(_audioFileReadBytesSymbol, uintptr(inAudioFile), ffiBoolToUintptr(inUseCache), uintptr(inStartingByte), uintptr(unsafe.Pointer(ioNumBytes)), uintptr(outBuffer))
	return int32(_r1), nil
}

// AudioFileReadBytes reads bytes of audio data from an audio file.
//
// It panics if AudioFileReadBytes is unavailable at run time;
// use [TryAudioFileReadBytes] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileReadBytes(_:_:_:_:_:)
func AudioFileReadBytes(inAudioFile AudioFileID, inUseCache bool, inStartingByte int64, ioNumBytes *uint32, outBuffer unsafe.Pointer) int32 {
	result, callErr := TryAudioFileReadBytes(inAudioFile, inUseCache, inStartingByte, ioNumBytes, outBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileReadPacketDataSymbol uintptr
var _audioFileReadPacketDataErr error

// TryAudioFileReadPacketData is like [AudioFileReadPacketData] but returns an error
// instead of panicking if AudioFileReadPacketData is unavailable at run time.
func TryAudioFileReadPacketData(inAudioFile AudioFileID, inUseCache bool, ioNumBytes *uint32, outPacketDescriptions *coreaudiotypes.AudioStreamPacketDescription, inStartingPacket int64, ioNumPackets *uint32, outBuffer unsafe.Pointer) (int32, error) {
	if _audioFileReadPacketDataSymbol == 0 {
		return 0, symbolCallError("AudioFileReadPacketData", "10.6", _audioFileReadPacketDataErr)
	}
	_r1 := appleffi.Call7(_audioFileReadPacketDataSymbol, uintptr(inAudioFile), ffiBoolToUintptr(inUseCache), uintptr(unsafe.Pointer(ioNumBytes)), uintptr(unsafe.Pointer(outPacketDescriptions)), uintptr(inStartingPacket), uintptr(unsafe.Pointer(ioNumPackets)), uintptr(outBuffer))
	return int32(_r1), nil
}

// AudioFileReadPacketData reads packets of audio data from an audio file.
//
// It panics if AudioFileReadPacketData is unavailable at run time;
// use [TryAudioFileReadPacketData] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileReadPacketData(_:_:_:_:_:_:_:)
func AudioFileReadPacketData(inAudioFile AudioFileID, inUseCache bool, ioNumBytes *uint32, outPacketDescriptions *coreaudiotypes.AudioStreamPacketDescription, inStartingPacket int64, ioNumPackets *uint32, outBuffer unsafe.Pointer) int32 {
	result, callErr := TryAudioFileReadPacketData(inAudioFile, inUseCache, ioNumBytes, outPacketDescriptions, inStartingPacket, ioNumPackets, outBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileReadPacketsSymbol uintptr
var _audioFileReadPacketsErr error

// TryAudioFileReadPackets is like [AudioFileReadPackets] but returns an error
// instead of panicking if AudioFileReadPackets is unavailable at run time.
func TryAudioFileReadPackets(inAudioFile AudioFileID, inUseCache bool, outNumBytes *uint32, outPacketDescriptions *coreaudiotypes.AudioStreamPacketDescription, inStartingPacket int64, ioNumPackets *uint32, outBuffer unsafe.Pointer) (int32, error) {
	if _audioFileReadPacketsSymbol == 0 {
		return 0, symbolCallError("AudioFileReadPackets", "10.2", _audioFileReadPacketsErr)
	}
	_r1 := appleffi.Call7(_audioFileReadPacketsSymbol, uintptr(inAudioFile), ffiBoolToUintptr(inUseCache), uintptr(unsafe.Pointer(outNumBytes)), uintptr(unsafe.Pointer(outPacketDescriptions)), uintptr(inStartingPacket), uintptr(unsafe.Pointer(ioNumPackets)), uintptr(outBuffer))
	return int32(_r1), nil
}

// AudioFileReadPackets reads a fixed duration of audio data from an audio file.
//
// It panics if AudioFileReadPackets is unavailable at run time;
// use [TryAudioFileReadPackets] to get an error instead.
//
// Introduced in macOS 10.2.
//
// Deprecated: Deprecated since macOS 10.10. no longer supported
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileReadPackets(_:_:_:_:_:_:_:)
func AudioFileReadPackets(inAudioFile AudioFileID, inUseCache bool, outNumBytes *uint32, outPacketDescriptions *coreaudiotypes.AudioStreamPacketDescription, inStartingPacket int64, ioNumPackets *uint32, outBuffer unsafe.Pointer) int32 {
	result, callErr := TryAudioFileReadPackets(inAudioFile, inUseCache, outNumBytes, outPacketDescriptions, inStartingPacket, ioNumPackets, outBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileRemoveUserDataSymbol uintptr
var _audioFileRemoveUserDataErr error

// TryAudioFileRemoveUserData is like [AudioFileRemoveUserData] but returns an error
// instead of panicking if AudioFileRemoveUserData is unavailable at run time.
func TryAudioFileRemoveUserData(inAudioFile AudioFileID, inUserDataID uint32, inIndex uint32) (int32, error) {
	if _audioFileRemoveUserDataSymbol == 0 {
		return 0, symbolCallError("AudioFileRemoveUserData", "10.5", _audioFileRemoveUserDataErr)
	}
	_r1 := appleffi.Call3(_audioFileRemoveUserDataSymbol, uintptr(inAudioFile), uintptr(inUserDataID), uintptr(inIndex))
	return int32(_r1), nil
}

// AudioFileRemoveUserData removes a user data item from an audio file.
//
// It panics if AudioFileRemoveUserData is unavailable at run time;
// use [TryAudioFileRemoveUserData] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileRemoveUserData(_:_:_:)
func AudioFileRemoveUserData(inAudioFile AudioFileID, inUserDataID uint32, inIndex uint32) int32 {
	result, callErr := TryAudioFileRemoveUserData(inAudioFile, inUserDataID, inIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileSetPropertySymbol uintptr
var _audioFileSetPropertyErr error

// TryAudioFileSetProperty is like [AudioFileSetProperty] but returns an error
// instead of panicking if AudioFileSetProperty is unavailable at run time.
func TryAudioFileSetProperty(inAudioFile AudioFileID, inPropertyID AudioFilePropertyID, inDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _audioFileSetPropertySymbol == 0 {
		return 0, symbolCallError("AudioFileSetProperty", "10.2", _audioFileSetPropertyErr)
	}
	_r1 := appleffi.Call4(_audioFileSetPropertySymbol, uintptr(inAudioFile), uintptr(inPropertyID), uintptr(inDataSize), uintptr(inPropertyData))
	return int32(_r1), nil
}

// AudioFileSetProperty sets the value of an audio file property
//
// It panics if AudioFileSetProperty is unavailable at run time;
// use [TryAudioFileSetProperty] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileSetProperty(_:_:_:_:)
func AudioFileSetProperty(inAudioFile AudioFileID, inPropertyID AudioFilePropertyID, inDataSize uint32, inPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioFileSetProperty(inAudioFile, inPropertyID, inDataSize, inPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileSetUserDataSymbol uintptr
var _audioFileSetUserDataErr error

// TryAudioFileSetUserData is like [AudioFileSetUserData] but returns an error
// instead of panicking if AudioFileSetUserData is unavailable at run time.
func TryAudioFileSetUserData(inAudioFile AudioFileID, inUserDataID uint32, inIndex uint32, inUserDataSize uint32, inUserData unsafe.Pointer) (int32, error) {
	if _audioFileSetUserDataSymbol == 0 {
		return 0, symbolCallError("AudioFileSetUserData", "10.4", _audioFileSetUserDataErr)
	}
	_r1 := appleffi.Call5(_audioFileSetUserDataSymbol, uintptr(inAudioFile), uintptr(inUserDataID), uintptr(inIndex), uintptr(inUserDataSize), uintptr(inUserData))
	return int32(_r1), nil
}

// AudioFileSetUserData sets a user data item in an audio file.
//
// It panics if AudioFileSetUserData is unavailable at run time;
// use [TryAudioFileSetUserData] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileSetUserData(_:_:_:_:_:)
func AudioFileSetUserData(inAudioFile AudioFileID, inUserDataID uint32, inIndex uint32, inUserDataSize uint32, inUserData unsafe.Pointer) int32 {
	result, callErr := TryAudioFileSetUserData(inAudioFile, inUserDataID, inIndex, inUserDataSize, inUserData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileStreamCloseSymbol uintptr
var _audioFileStreamCloseErr error

// TryAudioFileStreamClose is like [AudioFileStreamClose] but returns an error
// instead of panicking if AudioFileStreamClose is unavailable at run time.
func TryAudioFileStreamClose(inAudioFileStream AudioFileStreamID) (int32, error) {
	if _audioFileStreamCloseSymbol == 0 {
		return 0, symbolCallError("AudioFileStreamClose", "10.5", _audioFileStreamCloseErr)
	}
	_r1 := appleffi.Call1(_audioFileStreamCloseSymbol, uintptr(inAudioFileStream))
	return int32(_r1), nil
}

// AudioFileStreamClose closes and deallocates the specified audio file stream parser.
//
// It panics if AudioFileStreamClose is unavailable at run time;
// use [TryAudioFileStreamClose] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileStreamClose(_:)
func AudioFileStreamClose(inAudioFileStream AudioFileStreamID) int32 {
	result, callErr := TryAudioFileStreamClose(inAudioFileStream)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileStreamGetPropertySymbol uintptr
var _audioFileStreamGetPropertyErr error

// TryAudioFileStreamGetProperty is like [AudioFileStreamGetProperty] but returns an error
// instead of panicking if AudioFileStreamGetProperty is unavailable at run time.
func TryAudioFileStreamGetProperty(inAudioFileStream AudioFileStreamID, inPropertyID AudioFileStreamPropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioFileStreamGetPropertySymbol == 0 {
		return 0, symbolCallError("AudioFileStreamGetProperty", "10.5", _audioFileStreamGetPropertyErr)
	}
	_r1 := appleffi.Call4(_audioFileStreamGetPropertySymbol, uintptr(inAudioFileStream), uintptr(inPropertyID), uintptr(unsafe.Pointer(ioPropertyDataSize)), uintptr(outPropertyData))
	return int32(_r1), nil
}

// AudioFileStreamGetProperty retrieves the value of the specified property.
//
// It panics if AudioFileStreamGetProperty is unavailable at run time;
// use [TryAudioFileStreamGetProperty] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileStreamGetProperty(_:_:_:_:)
func AudioFileStreamGetProperty(inAudioFileStream AudioFileStreamID, inPropertyID AudioFileStreamPropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioFileStreamGetProperty(inAudioFileStream, inPropertyID, ioPropertyDataSize, outPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileStreamGetPropertyInfoSymbol uintptr
var _audioFileStreamGetPropertyInfoErr error

// TryAudioFileStreamGetPropertyInfo is like [AudioFileStreamGetPropertyInfo] but returns an error
// instead of panicking if AudioFileStreamGetPropertyInfo is unavailable at run time.
func TryAudioFileStreamGetPropertyInfo(inAudioFileStream AudioFileStreamID, inPropertyID AudioFileStreamPropertyID, outPropertyDataSize *uint32, outWritable *bool) (int32, error) {
	if _audioFileStreamGetPropertyInfoSymbol == 0 {
		return 0, symbolCallError("AudioFileStreamGetPropertyInfo", "10.5", _audioFileStreamGetPropertyInfoErr)
	}
	_r1 := appleffi.Call4(_audioFileStreamGetPropertyInfoSymbol, uintptr(inAudioFileStream), uintptr(inPropertyID), uintptr(unsafe.Pointer(outPropertyDataSize)), uintptr(unsafe.Pointer(outWritable)))
	return int32(_r1), nil
}

// AudioFileStreamGetPropertyInfo retrieves information about a property value.
//
// It panics if AudioFileStreamGetPropertyInfo is unavailable at run time;
// use [TryAudioFileStreamGetPropertyInfo] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileStreamGetPropertyInfo(_:_:_:_:)
func AudioFileStreamGetPropertyInfo(inAudioFileStream AudioFileStreamID, inPropertyID AudioFileStreamPropertyID, outPropertyDataSize *uint32, outWritable *bool) int32 {
	result, callErr := TryAudioFileStreamGetPropertyInfo(inAudioFileStream, inPropertyID, outPropertyDataSize, outWritable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileStreamOpen func(inClientData unsafe.Pointer, inPropertyListenerProc AudioFileStream_PropertyListenerProc, inPacketsProc AudioFileStream_PacketsProc, inFileTypeHint AudioFileTypeID, outAudioFileStream *AudioFileStreamID) int32
var _audioFileStreamOpenErr error

// TryAudioFileStreamOpen is like [AudioFileStreamOpen] but returns an error
// instead of panicking if AudioFileStreamOpen is unavailable at run time.
func TryAudioFileStreamOpen(inClientData unsafe.Pointer, inPropertyListenerProc AudioFileStream_PropertyListenerProc, inPacketsProc AudioFileStream_PacketsProc, inFileTypeHint AudioFileTypeID, outAudioFileStream *AudioFileStreamID) (int32, error) {
	if _audioFileStreamOpen == nil {
		return 0, symbolCallError("AudioFileStreamOpen", "10.5", _audioFileStreamOpenErr)
	}
	return _audioFileStreamOpen(inClientData, inPropertyListenerProc, inPacketsProc, inFileTypeHint, outAudioFileStream), nil
}

// AudioFileStreamOpen creates and opens a new audio file stream parser.
//
// It panics if AudioFileStreamOpen is unavailable at run time;
// use [TryAudioFileStreamOpen] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileStreamOpen(_:_:_:_:_:)
func AudioFileStreamOpen(inClientData unsafe.Pointer, inPropertyListenerProc AudioFileStream_PropertyListenerProc, inPacketsProc AudioFileStream_PacketsProc, inFileTypeHint AudioFileTypeID, outAudioFileStream *AudioFileStreamID) int32 {
	result, callErr := TryAudioFileStreamOpen(inClientData, inPropertyListenerProc, inPacketsProc, inFileTypeHint, outAudioFileStream)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileStreamParseBytesSymbol uintptr
var _audioFileStreamParseBytesErr error

// TryAudioFileStreamParseBytes is like [AudioFileStreamParseBytes] but returns an error
// instead of panicking if AudioFileStreamParseBytes is unavailable at run time.
func TryAudioFileStreamParseBytes(inAudioFileStream AudioFileStreamID, inDataByteSize uint32, inData unsafe.Pointer, inFlags AudioFileStreamParseFlags) (int32, error) {
	if _audioFileStreamParseBytesSymbol == 0 {
		return 0, symbolCallError("AudioFileStreamParseBytes", "10.5", _audioFileStreamParseBytesErr)
	}
	_r1 := appleffi.Call4(_audioFileStreamParseBytesSymbol, uintptr(inAudioFileStream), uintptr(inDataByteSize), uintptr(inData), uintptr(inFlags))
	return int32(_r1), nil
}

// AudioFileStreamParseBytes passes audio file stream data to the parser.
//
// It panics if AudioFileStreamParseBytes is unavailable at run time;
// use [TryAudioFileStreamParseBytes] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileStreamParseBytes(_:_:_:_:)
func AudioFileStreamParseBytes(inAudioFileStream AudioFileStreamID, inDataByteSize uint32, inData unsafe.Pointer, inFlags AudioFileStreamParseFlags) int32 {
	result, callErr := TryAudioFileStreamParseBytes(inAudioFileStream, inDataByteSize, inData, inFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileStreamSeekSymbol uintptr
var _audioFileStreamSeekErr error

// TryAudioFileStreamSeek is like [AudioFileStreamSeek] but returns an error
// instead of panicking if AudioFileStreamSeek is unavailable at run time.
func TryAudioFileStreamSeek(inAudioFileStream AudioFileStreamID, inPacketOffset int64, outDataByteOffset *int64, ioFlags *AudioFileStreamSeekFlags) (int32, error) {
	if _audioFileStreamSeekSymbol == 0 {
		return 0, symbolCallError("AudioFileStreamSeek", "10.5", _audioFileStreamSeekErr)
	}
	_r1 := appleffi.Call4(_audioFileStreamSeekSymbol, uintptr(inAudioFileStream), uintptr(inPacketOffset), uintptr(unsafe.Pointer(outDataByteOffset)), uintptr(unsafe.Pointer(ioFlags)))
	return int32(_r1), nil
}

// AudioFileStreamSeek provides a byte offset for a specified packet in the data stream.
//
// It panics if AudioFileStreamSeek is unavailable at run time;
// use [TryAudioFileStreamSeek] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileStreamSeek(_:_:_:_:)
func AudioFileStreamSeek(inAudioFileStream AudioFileStreamID, inPacketOffset int64, outDataByteOffset *int64, ioFlags *AudioFileStreamSeekFlags) int32 {
	result, callErr := TryAudioFileStreamSeek(inAudioFileStream, inPacketOffset, outDataByteOffset, ioFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileStreamSetPropertySymbol uintptr
var _audioFileStreamSetPropertyErr error

// TryAudioFileStreamSetProperty is like [AudioFileStreamSetProperty] but returns an error
// instead of panicking if AudioFileStreamSetProperty is unavailable at run time.
func TryAudioFileStreamSetProperty(inAudioFileStream AudioFileStreamID, inPropertyID AudioFileStreamPropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _audioFileStreamSetPropertySymbol == 0 {
		return 0, symbolCallError("AudioFileStreamSetProperty", "10.5", _audioFileStreamSetPropertyErr)
	}
	_r1 := appleffi.Call4(_audioFileStreamSetPropertySymbol, uintptr(inAudioFileStream), uintptr(inPropertyID), uintptr(inPropertyDataSize), uintptr(inPropertyData))
	return int32(_r1), nil
}

// AudioFileStreamSetProperty sets the value of the specified property.
//
// It panics if AudioFileStreamSetProperty is unavailable at run time;
// use [TryAudioFileStreamSetProperty] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileStreamSetProperty(_:_:_:_:)
func AudioFileStreamSetProperty(inAudioFileStream AudioFileStreamID, inPropertyID AudioFileStreamPropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioFileStreamSetProperty(inAudioFileStream, inPropertyID, inPropertyDataSize, inPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileWriteBytesSymbol uintptr
var _audioFileWriteBytesErr error

// TryAudioFileWriteBytes is like [AudioFileWriteBytes] but returns an error
// instead of panicking if AudioFileWriteBytes is unavailable at run time.
func TryAudioFileWriteBytes(inAudioFile AudioFileID, inUseCache bool, inStartingByte int64, ioNumBytes *uint32, inBuffer unsafe.Pointer) (int32, error) {
	if _audioFileWriteBytesSymbol == 0 {
		return 0, symbolCallError("AudioFileWriteBytes", "10.2", _audioFileWriteBytesErr)
	}
	_r1 := appleffi.Call5(_audioFileWriteBytesSymbol, uintptr(inAudioFile), ffiBoolToUintptr(inUseCache), uintptr(inStartingByte), uintptr(unsafe.Pointer(ioNumBytes)), uintptr(inBuffer))
	return int32(_r1), nil
}

// AudioFileWriteBytes writes bytes of audio data to an audio file.
//
// It panics if AudioFileWriteBytes is unavailable at run time;
// use [TryAudioFileWriteBytes] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileWriteBytes(_:_:_:_:_:)
func AudioFileWriteBytes(inAudioFile AudioFileID, inUseCache bool, inStartingByte int64, ioNumBytes *uint32, inBuffer unsafe.Pointer) int32 {
	result, callErr := TryAudioFileWriteBytes(inAudioFile, inUseCache, inStartingByte, ioNumBytes, inBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileWritePacketsSymbol uintptr
var _audioFileWritePacketsErr error

// TryAudioFileWritePackets is like [AudioFileWritePackets] but returns an error
// instead of panicking if AudioFileWritePackets is unavailable at run time.
func TryAudioFileWritePackets(inAudioFile AudioFileID, inUseCache bool, inNumBytes uint32, inPacketDescriptions *coreaudiotypes.AudioStreamPacketDescription, inStartingPacket int64, ioNumPackets *uint32, inBuffer unsafe.Pointer) (int32, error) {
	if _audioFileWritePacketsSymbol == 0 {
		return 0, symbolCallError("AudioFileWritePackets", "10.2", _audioFileWritePacketsErr)
	}
	_r1 := appleffi.Call7(_audioFileWritePacketsSymbol, uintptr(inAudioFile), ffiBoolToUintptr(inUseCache), uintptr(inNumBytes), uintptr(unsafe.Pointer(inPacketDescriptions)), uintptr(inStartingPacket), uintptr(unsafe.Pointer(ioNumPackets)), uintptr(inBuffer))
	return int32(_r1), nil
}

// AudioFileWritePackets writes packets of audio data to an audio data file.
//
// It panics if AudioFileWritePackets is unavailable at run time;
// use [TryAudioFileWritePackets] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileWritePackets(_:_:_:_:_:_:_:)
func AudioFileWritePackets(inAudioFile AudioFileID, inUseCache bool, inNumBytes uint32, inPacketDescriptions *coreaudiotypes.AudioStreamPacketDescription, inStartingPacket int64, ioNumPackets *uint32, inBuffer unsafe.Pointer) int32 {
	result, callErr := TryAudioFileWritePackets(inAudioFile, inUseCache, inNumBytes, inPacketDescriptions, inStartingPacket, ioNumPackets, inBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFileWritePacketsWithDependenciesSymbol uintptr
var _audioFileWritePacketsWithDependenciesErr error

// TryAudioFileWritePacketsWithDependencies is like [AudioFileWritePacketsWithDependencies] but returns an error
// instead of panicking if AudioFileWritePacketsWithDependencies is unavailable at run time.
func TryAudioFileWritePacketsWithDependencies(inAudioFile AudioFileID, inUseCache bool, inNumBytes uint32, inPacketDescriptions *coreaudiotypes.AudioStreamPacketDescription, inPacketDependencies *coreaudiotypes.AudioStreamPacketDependencyDescription, inStartingPacket int64, ioNumPackets *uint32, inBuffer unsafe.Pointer) (int32, error) {
	if _audioFileWritePacketsWithDependenciesSymbol == 0 {
		return 0, symbolCallError("AudioFileWritePacketsWithDependencies", "26.0", _audioFileWritePacketsWithDependenciesErr)
	}
	_r1 := appleffi.Call8(_audioFileWritePacketsWithDependenciesSymbol, uintptr(inAudioFile), ffiBoolToUintptr(inUseCache), uintptr(inNumBytes), uintptr(unsafe.Pointer(inPacketDescriptions)), uintptr(unsafe.Pointer(inPacketDependencies)), uintptr(inStartingPacket), uintptr(unsafe.Pointer(ioNumPackets)), uintptr(inBuffer))
	return int32(_r1), nil
}

// AudioFileWritePacketsWithDependencies.
//
// It panics if AudioFileWritePacketsWithDependencies is unavailable at run time;
// use [TryAudioFileWritePacketsWithDependencies] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFileWritePacketsWithDependencies(_:_:_:_:_:_:_:_:)
func AudioFileWritePacketsWithDependencies(inAudioFile AudioFileID, inUseCache bool, inNumBytes uint32, inPacketDescriptions *coreaudiotypes.AudioStreamPacketDescription, inPacketDependencies *coreaudiotypes.AudioStreamPacketDependencyDescription, inStartingPacket int64, ioNumPackets *uint32, inBuffer unsafe.Pointer) int32 {
	result, callErr := TryAudioFileWritePacketsWithDependencies(inAudioFile, inUseCache, inNumBytes, inPacketDescriptions, inPacketDependencies, inStartingPacket, ioNumPackets, inBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFormatGetPropertySymbol uintptr
var _audioFormatGetPropertyErr error

// TryAudioFormatGetProperty is like [AudioFormatGetProperty] but returns an error
// instead of panicking if AudioFormatGetProperty is unavailable at run time.
func TryAudioFormatGetProperty(inPropertyID AudioFormatPropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioFormatGetPropertySymbol == 0 {
		return 0, symbolCallError("AudioFormatGetProperty", "10.3", _audioFormatGetPropertyErr)
	}
	_r1 := appleffi.Call5(_audioFormatGetPropertySymbol, uintptr(inPropertyID), uintptr(inSpecifierSize), uintptr(inSpecifier), uintptr(unsafe.Pointer(ioPropertyDataSize)), uintptr(outPropertyData))
	return int32(_r1), nil
}

// AudioFormatGetProperty gets the value of an audio format property.
//
// It panics if AudioFormatGetProperty is unavailable at run time;
// use [TryAudioFormatGetProperty] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFormatGetProperty(_:_:_:_:_:)
func AudioFormatGetProperty(inPropertyID AudioFormatPropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioFormatGetProperty(inPropertyID, inSpecifierSize, inSpecifier, ioPropertyDataSize, outPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioFormatGetPropertyInfoSymbol uintptr
var _audioFormatGetPropertyInfoErr error

// TryAudioFormatGetPropertyInfo is like [AudioFormatGetPropertyInfo] but returns an error
// instead of panicking if AudioFormatGetPropertyInfo is unavailable at run time.
func TryAudioFormatGetPropertyInfo(inPropertyID AudioFormatPropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, outPropertyDataSize *uint32) (int32, error) {
	if _audioFormatGetPropertyInfoSymbol == 0 {
		return 0, symbolCallError("AudioFormatGetPropertyInfo", "10.3", _audioFormatGetPropertyInfoErr)
	}
	_r1 := appleffi.Call4(_audioFormatGetPropertyInfoSymbol, uintptr(inPropertyID), uintptr(inSpecifierSize), uintptr(inSpecifier), uintptr(unsafe.Pointer(outPropertyDataSize)))
	return int32(_r1), nil
}

// AudioFormatGetPropertyInfo gets information about an audio format property.
//
// It panics if AudioFormatGetPropertyInfo is unavailable at run time;
// use [TryAudioFormatGetPropertyInfo] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioFormatGetPropertyInfo(_:_:_:_:)
func AudioFormatGetPropertyInfo(inPropertyID AudioFormatPropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, outPropertyDataSize *uint32) int32 {
	result, callErr := TryAudioFormatGetPropertyInfo(inPropertyID, inSpecifierSize, inSpecifier, outPropertyDataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareServiceAddPropertyListenerSymbol uintptr
var _audioHardwareServiceAddPropertyListenerErr error

// TryAudioHardwareServiceAddPropertyListener is like [AudioHardwareServiceAddPropertyListener] but returns an error
// instead of panicking if AudioHardwareServiceAddPropertyListener is unavailable at run time.
func TryAudioHardwareServiceAddPropertyListener(inObjectID coreaudio.AudioObjectID, inAddress *coreaudio.AudioObjectPropertyAddress, inListener unsafe.Pointer, inClientData unsafe.Pointer) (int32, error) {
	if _audioHardwareServiceAddPropertyListenerSymbol == 0 {
		return 0, symbolCallError("AudioHardwareServiceAddPropertyListener", "10.5", _audioHardwareServiceAddPropertyListenerErr)
	}
	_r1 := appleffi.Call4(_audioHardwareServiceAddPropertyListenerSymbol, uintptr(inObjectID), uintptr(unsafe.Pointer(inAddress)), uintptr(inListener), uintptr(inClientData))
	return int32(_r1), nil
}

// AudioHardwareServiceAddPropertyListener registers a HAL audio object property listener callback function to be invoked when a specified property changes.
//
// It panics if AudioHardwareServiceAddPropertyListener is unavailable at run time;
// use [TryAudioHardwareServiceAddPropertyListener] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 10.11. no longer supported
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioHardwareServiceAddPropertyListener(_:_:_:_:)
func AudioHardwareServiceAddPropertyListener(inObjectID coreaudio.AudioObjectID, inAddress *coreaudio.AudioObjectPropertyAddress, inListener unsafe.Pointer, inClientData unsafe.Pointer) int32 {
	result, callErr := TryAudioHardwareServiceAddPropertyListener(inObjectID, inAddress, inListener, inClientData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareServiceGetPropertyDataSymbol uintptr
var _audioHardwareServiceGetPropertyDataErr error

// TryAudioHardwareServiceGetPropertyData is like [AudioHardwareServiceGetPropertyData] but returns an error
// instead of panicking if AudioHardwareServiceGetPropertyData is unavailable at run time.
func TryAudioHardwareServiceGetPropertyData(inObjectID coreaudio.AudioObjectID, inAddress *coreaudio.AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, ioDataSize *uint32, outData unsafe.Pointer) (int32, error) {
	if _audioHardwareServiceGetPropertyDataSymbol == 0 {
		return 0, symbolCallError("AudioHardwareServiceGetPropertyData", "10.5", _audioHardwareServiceGetPropertyDataErr)
	}
	_r1 := appleffi.Call6(_audioHardwareServiceGetPropertyDataSymbol, uintptr(inObjectID), uintptr(unsafe.Pointer(inAddress)), uintptr(inQualifierDataSize), uintptr(inQualifierData), uintptr(unsafe.Pointer(ioDataSize)), uintptr(outData))
	return int32(_r1), nil
}

// AudioHardwareServiceGetPropertyData gets the value for a specified property.
//
// It panics if AudioHardwareServiceGetPropertyData is unavailable at run time;
// use [TryAudioHardwareServiceGetPropertyData] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 10.11. no longer supported
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioHardwareServiceGetPropertyData(_:_:_:_:_:_:)
func AudioHardwareServiceGetPropertyData(inObjectID coreaudio.AudioObjectID, inAddress *coreaudio.AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, ioDataSize *uint32, outData unsafe.Pointer) int32 {
	result, callErr := TryAudioHardwareServiceGetPropertyData(inObjectID, inAddress, inQualifierDataSize, inQualifierData, ioDataSize, outData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareServiceGetPropertyDataSizeSymbol uintptr
var _audioHardwareServiceGetPropertyDataSizeErr error

// TryAudioHardwareServiceGetPropertyDataSize is like [AudioHardwareServiceGetPropertyDataSize] but returns an error
// instead of panicking if AudioHardwareServiceGetPropertyDataSize is unavailable at run time.
func TryAudioHardwareServiceGetPropertyDataSize(inObjectID coreaudio.AudioObjectID, inAddress *coreaudio.AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, outDataSize *uint32) (int32, error) {
	if _audioHardwareServiceGetPropertyDataSizeSymbol == 0 {
		return 0, symbolCallError("AudioHardwareServiceGetPropertyDataSize", "10.5", _audioHardwareServiceGetPropertyDataSizeErr)
	}
	_r1 := appleffi.Call5(_audioHardwareServiceGetPropertyDataSizeSymbol, uintptr(inObjectID), uintptr(unsafe.Pointer(inAddress)), uintptr(inQualifierDataSize), uintptr(inQualifierData), uintptr(unsafe.Pointer(outDataSize)))
	return int32(_r1), nil
}

// AudioHardwareServiceGetPropertyDataSize gets the payload size for a given property.
//
// It panics if AudioHardwareServiceGetPropertyDataSize is unavailable at run time;
// use [TryAudioHardwareServiceGetPropertyDataSize] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 10.11. no longer supported
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioHardwareServiceGetPropertyDataSize(_:_:_:_:_:)
func AudioHardwareServiceGetPropertyDataSize(inObjectID coreaudio.AudioObjectID, inAddress *coreaudio.AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, outDataSize *uint32) int32 {
	result, callErr := TryAudioHardwareServiceGetPropertyDataSize(inObjectID, inAddress, inQualifierDataSize, inQualifierData, outDataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareServiceHasPropertySymbol uintptr
var _audioHardwareServiceHasPropertyErr error

// TryAudioHardwareServiceHasProperty is like [AudioHardwareServiceHasProperty] but returns an error
// instead of panicking if AudioHardwareServiceHasProperty is unavailable at run time.
func TryAudioHardwareServiceHasProperty(inObjectID coreaudio.AudioObjectID, inAddress *coreaudio.AudioObjectPropertyAddress) (bool, error) {
	if _audioHardwareServiceHasPropertySymbol == 0 {
		return false, symbolCallError("AudioHardwareServiceHasProperty", "10.5", _audioHardwareServiceHasPropertyErr)
	}
	_r1 := appleffi.Call2(_audioHardwareServiceHasPropertySymbol, uintptr(inObjectID), uintptr(unsafe.Pointer(inAddress)))
	return byte(_r1) != 0, nil
}

// AudioHardwareServiceHasProperty queries a HAL audio object about whether or not it has a specified property.
//
// It panics if AudioHardwareServiceHasProperty is unavailable at run time;
// use [TryAudioHardwareServiceHasProperty] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 10.11. no longer supported
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioHardwareServiceHasProperty(_:_:)
func AudioHardwareServiceHasProperty(inObjectID coreaudio.AudioObjectID, inAddress *coreaudio.AudioObjectPropertyAddress) bool {
	result, callErr := TryAudioHardwareServiceHasProperty(inObjectID, inAddress)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareServiceIsPropertySettableSymbol uintptr
var _audioHardwareServiceIsPropertySettableErr error

// TryAudioHardwareServiceIsPropertySettable is like [AudioHardwareServiceIsPropertySettable] but returns an error
// instead of panicking if AudioHardwareServiceIsPropertySettable is unavailable at run time.
func TryAudioHardwareServiceIsPropertySettable(inObjectID coreaudio.AudioObjectID, inAddress *coreaudio.AudioObjectPropertyAddress, outIsSettable *bool) (int32, error) {
	if _audioHardwareServiceIsPropertySettableSymbol == 0 {
		return 0, symbolCallError("AudioHardwareServiceIsPropertySettable", "10.5", _audioHardwareServiceIsPropertySettableErr)
	}
	_r1 := appleffi.Call3(_audioHardwareServiceIsPropertySettableSymbol, uintptr(inObjectID), uintptr(unsafe.Pointer(inAddress)), uintptr(unsafe.Pointer(outIsSettable)))
	return int32(_r1), nil
}

// AudioHardwareServiceIsPropertySettable queries a HAL audio object about whether a specified property is settable.
//
// It panics if AudioHardwareServiceIsPropertySettable is unavailable at run time;
// use [TryAudioHardwareServiceIsPropertySettable] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 10.11. no longer supported
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioHardwareServiceIsPropertySettable(_:_:_:)
func AudioHardwareServiceIsPropertySettable(inObjectID coreaudio.AudioObjectID, inAddress *coreaudio.AudioObjectPropertyAddress, outIsSettable *bool) int32 {
	result, callErr := TryAudioHardwareServiceIsPropertySettable(inObjectID, inAddress, outIsSettable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareServiceRemovePropertyListenerSymbol uintptr
var _audioHardwareServiceRemovePropertyListenerErr error

// TryAudioHardwareServiceRemovePropertyListener is like [AudioHardwareServiceRemovePropertyListener] but returns an error
// instead of panicking if AudioHardwareServiceRemovePropertyListener is unavailable at run time.
func TryAudioHardwareServiceRemovePropertyListener(inObjectID coreaudio.AudioObjectID, inAddress *coreaudio.AudioObjectPropertyAddress, inListener unsafe.Pointer, inClientData unsafe.Pointer) (int32, error) {
	if _audioHardwareServiceRemovePropertyListenerSymbol == 0 {
		return 0, symbolCallError("AudioHardwareServiceRemovePropertyListener", "10.5", _audioHardwareServiceRemovePropertyListenerErr)
	}
	_r1 := appleffi.Call4(_audioHardwareServiceRemovePropertyListenerSymbol, uintptr(inObjectID), uintptr(unsafe.Pointer(inAddress)), uintptr(inListener), uintptr(inClientData))
	return int32(_r1), nil
}

// AudioHardwareServiceRemovePropertyListener unregisters a HAL audio object property listener callback function.
//
// It panics if AudioHardwareServiceRemovePropertyListener is unavailable at run time;
// use [TryAudioHardwareServiceRemovePropertyListener] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 10.11. no longer supported
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioHardwareServiceRemovePropertyListener(_:_:_:_:)
func AudioHardwareServiceRemovePropertyListener(inObjectID coreaudio.AudioObjectID, inAddress *coreaudio.AudioObjectPropertyAddress, inListener unsafe.Pointer, inClientData unsafe.Pointer) int32 {
	result, callErr := TryAudioHardwareServiceRemovePropertyListener(inObjectID, inAddress, inListener, inClientData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioHardwareServiceSetPropertyDataSymbol uintptr
var _audioHardwareServiceSetPropertyDataErr error

// TryAudioHardwareServiceSetPropertyData is like [AudioHardwareServiceSetPropertyData] but returns an error
// instead of panicking if AudioHardwareServiceSetPropertyData is unavailable at run time.
func TryAudioHardwareServiceSetPropertyData(inObjectID coreaudio.AudioObjectID, inAddress *coreaudio.AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, inDataSize uint32, inData unsafe.Pointer) (int32, error) {
	if _audioHardwareServiceSetPropertyDataSymbol == 0 {
		return 0, symbolCallError("AudioHardwareServiceSetPropertyData", "10.5", _audioHardwareServiceSetPropertyDataErr)
	}
	_r1 := appleffi.Call6(_audioHardwareServiceSetPropertyDataSymbol, uintptr(inObjectID), uintptr(unsafe.Pointer(inAddress)), uintptr(inQualifierDataSize), uintptr(inQualifierData), uintptr(inDataSize), uintptr(inData))
	return int32(_r1), nil
}

// AudioHardwareServiceSetPropertyData asks a HAL audio object to change the value of a specified property.
//
// It panics if AudioHardwareServiceSetPropertyData is unavailable at run time;
// use [TryAudioHardwareServiceSetPropertyData] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 10.11. no longer supported
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioHardwareServiceSetPropertyData(_:_:_:_:_:_:)
func AudioHardwareServiceSetPropertyData(inObjectID coreaudio.AudioObjectID, inAddress *coreaudio.AudioObjectPropertyAddress, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, inDataSize uint32, inData unsafe.Pointer) int32 {
	result, callErr := TryAudioHardwareServiceSetPropertyData(inObjectID, inAddress, inQualifierDataSize, inQualifierData, inDataSize, inData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioOutputUnitStart func(ci AudioUnit) int32
var _audioOutputUnitStartErr error

// TryAudioOutputUnitStart is like [AudioOutputUnitStart] but returns an error
// instead of panicking if AudioOutputUnitStart is unavailable at run time.
func TryAudioOutputUnitStart(ci AudioUnit) (int32, error) {
	if _audioOutputUnitStart == nil {
		return 0, symbolCallError("AudioOutputUnitStart", "10.0", _audioOutputUnitStartErr)
	}
	return _audioOutputUnitStart(ci), nil
}

// AudioOutputUnitStart starts an I/O audio unit, which in turn starts the audio unit processing graph that it is connected to.
//
// It panics if AudioOutputUnitStart is unavailable at run time;
// use [TryAudioOutputUnitStart] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioOutputUnitStart(_:)
func AudioOutputUnitStart(ci AudioUnit) int32 {
	result, callErr := TryAudioOutputUnitStart(ci)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioOutputUnitStop func(ci AudioUnit) int32
var _audioOutputUnitStopErr error

// TryAudioOutputUnitStop is like [AudioOutputUnitStop] but returns an error
// instead of panicking if AudioOutputUnitStop is unavailable at run time.
func TryAudioOutputUnitStop(ci AudioUnit) (int32, error) {
	if _audioOutputUnitStop == nil {
		return 0, symbolCallError("AudioOutputUnitStop", "10.0", _audioOutputUnitStopErr)
	}
	return _audioOutputUnitStop(ci), nil
}

// AudioOutputUnitStop stops an I/O audio unit, which in turn stops the audio unit processing graph that it is connected to.
//
// It panics if AudioOutputUnitStop is unavailable at run time;
// use [TryAudioOutputUnitStop] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioOutputUnitStop(_:)
func AudioOutputUnitStop(ci AudioUnit) int32 {
	result, callErr := TryAudioOutputUnitStop(ci)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueAddPropertyListener func(inAQ AudioQueueRef, inID AudioQueuePropertyID, inProc AudioQueuePropertyListenerProc, inUserData unsafe.Pointer) int32
var _audioQueueAddPropertyListenerErr error

// TryAudioQueueAddPropertyListener is like [AudioQueueAddPropertyListener] but returns an error
// instead of panicking if AudioQueueAddPropertyListener is unavailable at run time.
func TryAudioQueueAddPropertyListener(inAQ AudioQueueRef, inID AudioQueuePropertyID, inProc AudioQueuePropertyListenerProc, inUserData unsafe.Pointer) (int32, error) {
	if _audioQueueAddPropertyListener == nil {
		return 0, symbolCallError("AudioQueueAddPropertyListener", "10.5", _audioQueueAddPropertyListenerErr)
	}
	return _audioQueueAddPropertyListener(inAQ, inID, inProc, inUserData), nil
}

// AudioQueueAddPropertyListener adds a property listener callback to an audio queue.
//
// It panics if AudioQueueAddPropertyListener is unavailable at run time;
// use [TryAudioQueueAddPropertyListener] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueAddPropertyListener(_:_:_:_:)
func AudioQueueAddPropertyListener(inAQ AudioQueueRef, inID AudioQueuePropertyID, inProc AudioQueuePropertyListenerProc, inUserData unsafe.Pointer) int32 {
	result, callErr := TryAudioQueueAddPropertyListener(inAQ, inID, inProc, inUserData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueAllocateBufferSymbol uintptr
var _audioQueueAllocateBufferErr error

// TryAudioQueueAllocateBuffer is like [AudioQueueAllocateBuffer] but returns an error
// instead of panicking if AudioQueueAllocateBuffer is unavailable at run time.
func TryAudioQueueAllocateBuffer(inAQ AudioQueueRef, inBufferByteSize uint32, outBuffer *AudioQueueBufferRef) (int32, error) {
	if _audioQueueAllocateBufferSymbol == 0 {
		return 0, symbolCallError("AudioQueueAllocateBuffer", "10.5", _audioQueueAllocateBufferErr)
	}
	_r1 := appleffi.Call3(_audioQueueAllocateBufferSymbol, uintptr(inAQ), uintptr(inBufferByteSize), uintptr(unsafe.Pointer(outBuffer)))
	return int32(_r1), nil
}

// AudioQueueAllocateBuffer asks an audio queue object to allocate an audio queue buffer.
//
// It panics if AudioQueueAllocateBuffer is unavailable at run time;
// use [TryAudioQueueAllocateBuffer] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueAllocateBuffer(_:_:_:)
func AudioQueueAllocateBuffer(inAQ AudioQueueRef, inBufferByteSize uint32, outBuffer *AudioQueueBufferRef) int32 {
	result, callErr := TryAudioQueueAllocateBuffer(inAQ, inBufferByteSize, outBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueAllocateBufferWithPacketDescriptionsSymbol uintptr
var _audioQueueAllocateBufferWithPacketDescriptionsErr error

// TryAudioQueueAllocateBufferWithPacketDescriptions is like [AudioQueueAllocateBufferWithPacketDescriptions] but returns an error
// instead of panicking if AudioQueueAllocateBufferWithPacketDescriptions is unavailable at run time.
func TryAudioQueueAllocateBufferWithPacketDescriptions(inAQ AudioQueueRef, inBufferByteSize uint32, inNumberPacketDescriptions uint32, outBuffer *AudioQueueBufferRef) (int32, error) {
	if _audioQueueAllocateBufferWithPacketDescriptionsSymbol == 0 {
		return 0, symbolCallError("AudioQueueAllocateBufferWithPacketDescriptions", "10.6", _audioQueueAllocateBufferWithPacketDescriptionsErr)
	}
	_r1 := appleffi.Call4(_audioQueueAllocateBufferWithPacketDescriptionsSymbol, uintptr(inAQ), uintptr(inBufferByteSize), uintptr(inNumberPacketDescriptions), uintptr(unsafe.Pointer(outBuffer)))
	return int32(_r1), nil
}

// AudioQueueAllocateBufferWithPacketDescriptions asks an audio queue object to allocate an audio queue buffer with space for packet descriptions.
//
// It panics if AudioQueueAllocateBufferWithPacketDescriptions is unavailable at run time;
// use [TryAudioQueueAllocateBufferWithPacketDescriptions] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueAllocateBufferWithPacketDescriptions(_:_:_:_:)
func AudioQueueAllocateBufferWithPacketDescriptions(inAQ AudioQueueRef, inBufferByteSize uint32, inNumberPacketDescriptions uint32, outBuffer *AudioQueueBufferRef) int32 {
	result, callErr := TryAudioQueueAllocateBufferWithPacketDescriptions(inAQ, inBufferByteSize, inNumberPacketDescriptions, outBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueCreateTimelineSymbol uintptr
var _audioQueueCreateTimelineErr error

// TryAudioQueueCreateTimeline is like [AudioQueueCreateTimeline] but returns an error
// instead of panicking if AudioQueueCreateTimeline is unavailable at run time.
func TryAudioQueueCreateTimeline(inAQ AudioQueueRef, outTimeline *AudioQueueTimelineRef) (int32, error) {
	if _audioQueueCreateTimelineSymbol == 0 {
		return 0, symbolCallError("AudioQueueCreateTimeline", "10.5", _audioQueueCreateTimelineErr)
	}
	_r1 := appleffi.Call2(_audioQueueCreateTimelineSymbol, uintptr(inAQ), uintptr(unsafe.Pointer(outTimeline)))
	return int32(_r1), nil
}

// AudioQueueCreateTimeline creates a timeline object for an audio queue.
//
// It panics if AudioQueueCreateTimeline is unavailable at run time;
// use [TryAudioQueueCreateTimeline] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueCreateTimeline(_:_:)
func AudioQueueCreateTimeline(inAQ AudioQueueRef, outTimeline *AudioQueueTimelineRef) int32 {
	result, callErr := TryAudioQueueCreateTimeline(inAQ, outTimeline)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueDeviceGetCurrentTimeSymbol uintptr
var _audioQueueDeviceGetCurrentTimeErr error

// TryAudioQueueDeviceGetCurrentTime is like [AudioQueueDeviceGetCurrentTime] but returns an error
// instead of panicking if AudioQueueDeviceGetCurrentTime is unavailable at run time.
func TryAudioQueueDeviceGetCurrentTime(inAQ AudioQueueRef, outTimeStamp *coreaudiotypes.AudioTimeStamp) (int32, error) {
	if _audioQueueDeviceGetCurrentTimeSymbol == 0 {
		return 0, symbolCallError("AudioQueueDeviceGetCurrentTime", "10.5", _audioQueueDeviceGetCurrentTimeErr)
	}
	_r1 := appleffi.Call2(_audioQueueDeviceGetCurrentTimeSymbol, uintptr(inAQ), uintptr(unsafe.Pointer(outTimeStamp)))
	return int32(_r1), nil
}

// AudioQueueDeviceGetCurrentTime gets the current time of the audio hardware device associated with an audio queue.
//
// It panics if AudioQueueDeviceGetCurrentTime is unavailable at run time;
// use [TryAudioQueueDeviceGetCurrentTime] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueDeviceGetCurrentTime(_:_:)
func AudioQueueDeviceGetCurrentTime(inAQ AudioQueueRef, outTimeStamp *coreaudiotypes.AudioTimeStamp) int32 {
	result, callErr := TryAudioQueueDeviceGetCurrentTime(inAQ, outTimeStamp)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueDeviceGetNearestStartTimeSymbol uintptr
var _audioQueueDeviceGetNearestStartTimeErr error

// TryAudioQueueDeviceGetNearestStartTime is like [AudioQueueDeviceGetNearestStartTime] but returns an error
// instead of panicking if AudioQueueDeviceGetNearestStartTime is unavailable at run time.
func TryAudioQueueDeviceGetNearestStartTime(inAQ AudioQueueRef, ioRequestedStartTime *coreaudiotypes.AudioTimeStamp, inFlags uint32) (int32, error) {
	if _audioQueueDeviceGetNearestStartTimeSymbol == 0 {
		return 0, symbolCallError("AudioQueueDeviceGetNearestStartTime", "10.5", _audioQueueDeviceGetNearestStartTimeErr)
	}
	_r1 := appleffi.Call3(_audioQueueDeviceGetNearestStartTimeSymbol, uintptr(inAQ), uintptr(unsafe.Pointer(ioRequestedStartTime)), uintptr(inFlags))
	return int32(_r1), nil
}

// AudioQueueDeviceGetNearestStartTime gets the start time, for an audio hardware device, that is closest to a requested start time.
//
// It panics if AudioQueueDeviceGetNearestStartTime is unavailable at run time;
// use [TryAudioQueueDeviceGetNearestStartTime] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueDeviceGetNearestStartTime(_:_:_:)
func AudioQueueDeviceGetNearestStartTime(inAQ AudioQueueRef, ioRequestedStartTime *coreaudiotypes.AudioTimeStamp, inFlags uint32) int32 {
	result, callErr := TryAudioQueueDeviceGetNearestStartTime(inAQ, ioRequestedStartTime, inFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueDeviceTranslateTimeSymbol uintptr
var _audioQueueDeviceTranslateTimeErr error

// TryAudioQueueDeviceTranslateTime is like [AudioQueueDeviceTranslateTime] but returns an error
// instead of panicking if AudioQueueDeviceTranslateTime is unavailable at run time.
func TryAudioQueueDeviceTranslateTime(inAQ AudioQueueRef, inTime *coreaudiotypes.AudioTimeStamp, outTime *coreaudiotypes.AudioTimeStamp) (int32, error) {
	if _audioQueueDeviceTranslateTimeSymbol == 0 {
		return 0, symbolCallError("AudioQueueDeviceTranslateTime", "10.5", _audioQueueDeviceTranslateTimeErr)
	}
	_r1 := appleffi.Call3(_audioQueueDeviceTranslateTimeSymbol, uintptr(inAQ), uintptr(unsafe.Pointer(inTime)), uintptr(unsafe.Pointer(outTime)))
	return int32(_r1), nil
}

// AudioQueueDeviceTranslateTime converts the time for an audio queue’s associated audio hardware device from one time base representation to another.
//
// It panics if AudioQueueDeviceTranslateTime is unavailable at run time;
// use [TryAudioQueueDeviceTranslateTime] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueDeviceTranslateTime(_:_:_:)
func AudioQueueDeviceTranslateTime(inAQ AudioQueueRef, inTime *coreaudiotypes.AudioTimeStamp, outTime *coreaudiotypes.AudioTimeStamp) int32 {
	result, callErr := TryAudioQueueDeviceTranslateTime(inAQ, inTime, outTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueDisposeSymbol uintptr
var _audioQueueDisposeErr error

// TryAudioQueueDispose is like [AudioQueueDispose] but returns an error
// instead of panicking if AudioQueueDispose is unavailable at run time.
func TryAudioQueueDispose(inAQ AudioQueueRef, inImmediate bool) (int32, error) {
	if _audioQueueDisposeSymbol == 0 {
		return 0, symbolCallError("AudioQueueDispose", "10.5", _audioQueueDisposeErr)
	}
	_r1 := appleffi.Call2(_audioQueueDisposeSymbol, uintptr(inAQ), ffiBoolToUintptr(inImmediate))
	return int32(_r1), nil
}

// AudioQueueDispose disposes of an audio queue.
//
// It panics if AudioQueueDispose is unavailable at run time;
// use [TryAudioQueueDispose] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueDispose(_:_:)
func AudioQueueDispose(inAQ AudioQueueRef, inImmediate bool) int32 {
	result, callErr := TryAudioQueueDispose(inAQ, inImmediate)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueDisposeTimelineSymbol uintptr
var _audioQueueDisposeTimelineErr error

// TryAudioQueueDisposeTimeline is like [AudioQueueDisposeTimeline] but returns an error
// instead of panicking if AudioQueueDisposeTimeline is unavailable at run time.
func TryAudioQueueDisposeTimeline(inAQ AudioQueueRef, inTimeline AudioQueueTimelineRef) (int32, error) {
	if _audioQueueDisposeTimelineSymbol == 0 {
		return 0, symbolCallError("AudioQueueDisposeTimeline", "10.5", _audioQueueDisposeTimelineErr)
	}
	_r1 := appleffi.Call2(_audioQueueDisposeTimelineSymbol, uintptr(inAQ), uintptr(inTimeline))
	return int32(_r1), nil
}

// AudioQueueDisposeTimeline disposes of an audio queue’s timeline object.
//
// It panics if AudioQueueDisposeTimeline is unavailable at run time;
// use [TryAudioQueueDisposeTimeline] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueDisposeTimeline(_:_:)
func AudioQueueDisposeTimeline(inAQ AudioQueueRef, inTimeline AudioQueueTimelineRef) int32 {
	result, callErr := TryAudioQueueDisposeTimeline(inAQ, inTimeline)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueEnqueueBufferSymbol uintptr
var _audioQueueEnqueueBufferErr error

// TryAudioQueueEnqueueBuffer is like [AudioQueueEnqueueBuffer] but returns an error
// instead of panicking if AudioQueueEnqueueBuffer is unavailable at run time.
func TryAudioQueueEnqueueBuffer(inAQ AudioQueueRef, inBuffer AudioQueueBufferRef, inNumPacketDescs uint32, inPacketDescs *coreaudiotypes.AudioStreamPacketDescription) (int32, error) {
	if _audioQueueEnqueueBufferSymbol == 0 {
		return 0, symbolCallError("AudioQueueEnqueueBuffer", "10.5", _audioQueueEnqueueBufferErr)
	}
	_r1 := appleffi.Call4(_audioQueueEnqueueBufferSymbol, uintptr(inAQ), uintptr(unsafe.Pointer(inBuffer)), uintptr(inNumPacketDescs), uintptr(unsafe.Pointer(inPacketDescs)))
	return int32(_r1), nil
}

// AudioQueueEnqueueBuffer adds a buffer to the buffer queue of a recording or playback audio queue.
//
// It panics if AudioQueueEnqueueBuffer is unavailable at run time;
// use [TryAudioQueueEnqueueBuffer] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueEnqueueBuffer(_:_:_:_:)
func AudioQueueEnqueueBuffer(inAQ AudioQueueRef, inBuffer AudioQueueBufferRef, inNumPacketDescs uint32, inPacketDescs *coreaudiotypes.AudioStreamPacketDescription) int32 {
	result, callErr := TryAudioQueueEnqueueBuffer(inAQ, inBuffer, inNumPacketDescs, inPacketDescs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueEnqueueBufferWithParametersSymbol uintptr
var _audioQueueEnqueueBufferWithParametersErr error

// TryAudioQueueEnqueueBufferWithParameters is like [AudioQueueEnqueueBufferWithParameters] but returns an error
// instead of panicking if AudioQueueEnqueueBufferWithParameters is unavailable at run time.
func TryAudioQueueEnqueueBufferWithParameters(inAQ AudioQueueRef, inBuffer AudioQueueBufferRef, inNumPacketDescs uint32, inPacketDescs *coreaudiotypes.AudioStreamPacketDescription, inTrimFramesAtStart uint32, inTrimFramesAtEnd uint32, inNumParamValues uint32, inParamValues *AudioQueueParameterEvent, inStartTime *coreaudiotypes.AudioTimeStamp, outActualStartTime *coreaudiotypes.AudioTimeStamp) (int32, error) {
	if _audioQueueEnqueueBufferWithParametersSymbol == 0 {
		return 0, symbolCallError("AudioQueueEnqueueBufferWithParameters", "10.5", _audioQueueEnqueueBufferWithParametersErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if inBuffer != nil {
		_pinner.Pin(inBuffer)
	}
	if inPacketDescs != nil {
		_pinner.Pin(inPacketDescs)
	}
	if inParamValues != nil {
		_pinner.Pin(inParamValues)
	}
	if inStartTime != nil {
		_pinner.Pin(inStartTime)
	}
	if outActualStartTime != nil {
		_pinner.Pin(outActualStartTime)
	}
	_args[0] = uintptr(inAQ)
	_args[1] = uintptr(unsafe.Pointer(inBuffer))
	_args[2] = uintptr(inNumPacketDescs)
	_args[3] = uintptr(unsafe.Pointer(inPacketDescs))
	_args[4] = uintptr(inTrimFramesAtStart)
	_args[5] = uintptr(inTrimFramesAtEnd)
	_args[6] = uintptr(inNumParamValues)
	_args[7] = uintptr(unsafe.Pointer(inParamValues))
	_args[8] = uintptr(unsafe.Pointer(inStartTime))
	_args[9] = uintptr(unsafe.Pointer(outActualStartTime))
	_r1, _, _ := appleffi.Call(_audioQueueEnqueueBufferWithParametersSymbol, 10, &_args, 0)
	return int32(_r1), nil
}

// AudioQueueEnqueueBufferWithParameters adds a buffer to the buffer queue of a playback audio queue object, specifying start time and other settings.
//
// It panics if AudioQueueEnqueueBufferWithParameters is unavailable at run time;
// use [TryAudioQueueEnqueueBufferWithParameters] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueEnqueueBufferWithParameters(_:_:_:_:_:_:_:_:_:_:)
func AudioQueueEnqueueBufferWithParameters(inAQ AudioQueueRef, inBuffer AudioQueueBufferRef, inNumPacketDescs uint32, inPacketDescs *coreaudiotypes.AudioStreamPacketDescription, inTrimFramesAtStart uint32, inTrimFramesAtEnd uint32, inNumParamValues uint32, inParamValues *AudioQueueParameterEvent, inStartTime *coreaudiotypes.AudioTimeStamp, outActualStartTime *coreaudiotypes.AudioTimeStamp) int32 {
	result, callErr := TryAudioQueueEnqueueBufferWithParameters(inAQ, inBuffer, inNumPacketDescs, inPacketDescs, inTrimFramesAtStart, inTrimFramesAtEnd, inNumParamValues, inParamValues, inStartTime, outActualStartTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueFlushSymbol uintptr
var _audioQueueFlushErr error

// TryAudioQueueFlush is like [AudioQueueFlush] but returns an error
// instead of panicking if AudioQueueFlush is unavailable at run time.
func TryAudioQueueFlush(inAQ AudioQueueRef) (int32, error) {
	if _audioQueueFlushSymbol == 0 {
		return 0, symbolCallError("AudioQueueFlush", "10.5", _audioQueueFlushErr)
	}
	_r1 := appleffi.Call1(_audioQueueFlushSymbol, uintptr(inAQ))
	return int32(_r1), nil
}

// AudioQueueFlush resets an audio queue’s decoder state.
//
// It panics if AudioQueueFlush is unavailable at run time;
// use [TryAudioQueueFlush] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueFlush(_:)
func AudioQueueFlush(inAQ AudioQueueRef) int32 {
	result, callErr := TryAudioQueueFlush(inAQ)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueFreeBufferSymbol uintptr
var _audioQueueFreeBufferErr error

// TryAudioQueueFreeBuffer is like [AudioQueueFreeBuffer] but returns an error
// instead of panicking if AudioQueueFreeBuffer is unavailable at run time.
func TryAudioQueueFreeBuffer(inAQ AudioQueueRef, inBuffer AudioQueueBufferRef) (int32, error) {
	if _audioQueueFreeBufferSymbol == 0 {
		return 0, symbolCallError("AudioQueueFreeBuffer", "10.5", _audioQueueFreeBufferErr)
	}
	_r1 := appleffi.Call2(_audioQueueFreeBufferSymbol, uintptr(inAQ), uintptr(unsafe.Pointer(inBuffer)))
	return int32(_r1), nil
}

// AudioQueueFreeBuffer asks an audio queue to dispose of an audio queue buffer.
//
// It panics if AudioQueueFreeBuffer is unavailable at run time;
// use [TryAudioQueueFreeBuffer] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueFreeBuffer(_:_:)
func AudioQueueFreeBuffer(inAQ AudioQueueRef, inBuffer AudioQueueBufferRef) int32 {
	result, callErr := TryAudioQueueFreeBuffer(inAQ, inBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueGetCurrentTimeSymbol uintptr
var _audioQueueGetCurrentTimeErr error

// TryAudioQueueGetCurrentTime is like [AudioQueueGetCurrentTime] but returns an error
// instead of panicking if AudioQueueGetCurrentTime is unavailable at run time.
func TryAudioQueueGetCurrentTime(inAQ AudioQueueRef, inTimeline AudioQueueTimelineRef, outTimeStamp *coreaudiotypes.AudioTimeStamp, outTimelineDiscontinuity *bool) (int32, error) {
	if _audioQueueGetCurrentTimeSymbol == 0 {
		return 0, symbolCallError("AudioQueueGetCurrentTime", "10.5", _audioQueueGetCurrentTimeErr)
	}
	_r1 := appleffi.Call4(_audioQueueGetCurrentTimeSymbol, uintptr(inAQ), uintptr(inTimeline), uintptr(unsafe.Pointer(outTimeStamp)), uintptr(unsafe.Pointer(outTimelineDiscontinuity)))
	return int32(_r1), nil
}

// AudioQueueGetCurrentTime gets the current audio queue time.
//
// It panics if AudioQueueGetCurrentTime is unavailable at run time;
// use [TryAudioQueueGetCurrentTime] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueGetCurrentTime(_:_:_:_:)
func AudioQueueGetCurrentTime(inAQ AudioQueueRef, inTimeline AudioQueueTimelineRef, outTimeStamp *coreaudiotypes.AudioTimeStamp, outTimelineDiscontinuity *bool) int32 {
	result, callErr := TryAudioQueueGetCurrentTime(inAQ, inTimeline, outTimeStamp, outTimelineDiscontinuity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueGetParameterSymbol uintptr
var _audioQueueGetParameterErr error

// TryAudioQueueGetParameter is like [AudioQueueGetParameter] but returns an error
// instead of panicking if AudioQueueGetParameter is unavailable at run time.
func TryAudioQueueGetParameter(inAQ AudioQueueRef, inParamID AudioQueueParameterID, outValue *AudioQueueParameterValue) (int32, error) {
	if _audioQueueGetParameterSymbol == 0 {
		return 0, symbolCallError("AudioQueueGetParameter", "10.5", _audioQueueGetParameterErr)
	}
	_r1 := appleffi.Call3(_audioQueueGetParameterSymbol, uintptr(inAQ), uintptr(inParamID), uintptr(unsafe.Pointer(outValue)))
	return int32(_r1), nil
}

// AudioQueueGetParameter gets an audio queue parameter value.
//
// It panics if AudioQueueGetParameter is unavailable at run time;
// use [TryAudioQueueGetParameter] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueGetParameter(_:_:_:)
func AudioQueueGetParameter(inAQ AudioQueueRef, inParamID AudioQueueParameterID, outValue *AudioQueueParameterValue) int32 {
	result, callErr := TryAudioQueueGetParameter(inAQ, inParamID, outValue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueGetPropertySymbol uintptr
var _audioQueueGetPropertyErr error

// TryAudioQueueGetProperty is like [AudioQueueGetProperty] but returns an error
// instead of panicking if AudioQueueGetProperty is unavailable at run time.
func TryAudioQueueGetProperty(inAQ AudioQueueRef, inID AudioQueuePropertyID, outData unsafe.Pointer, ioDataSize *uint32) (int32, error) {
	if _audioQueueGetPropertySymbol == 0 {
		return 0, symbolCallError("AudioQueueGetProperty", "10.5", _audioQueueGetPropertyErr)
	}
	_r1 := appleffi.Call4(_audioQueueGetPropertySymbol, uintptr(inAQ), uintptr(inID), uintptr(outData), uintptr(unsafe.Pointer(ioDataSize)))
	return int32(_r1), nil
}

// AudioQueueGetProperty gets an audio queue property value.
//
// It panics if AudioQueueGetProperty is unavailable at run time;
// use [TryAudioQueueGetProperty] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueGetProperty(_:_:_:_:)
func AudioQueueGetProperty(inAQ AudioQueueRef, inID AudioQueuePropertyID, outData unsafe.Pointer, ioDataSize *uint32) int32 {
	result, callErr := TryAudioQueueGetProperty(inAQ, inID, outData, ioDataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueGetPropertySizeSymbol uintptr
var _audioQueueGetPropertySizeErr error

// TryAudioQueueGetPropertySize is like [AudioQueueGetPropertySize] but returns an error
// instead of panicking if AudioQueueGetPropertySize is unavailable at run time.
func TryAudioQueueGetPropertySize(inAQ AudioQueueRef, inID AudioQueuePropertyID, outDataSize *uint32) (int32, error) {
	if _audioQueueGetPropertySizeSymbol == 0 {
		return 0, symbolCallError("AudioQueueGetPropertySize", "10.5", _audioQueueGetPropertySizeErr)
	}
	_r1 := appleffi.Call3(_audioQueueGetPropertySizeSymbol, uintptr(inAQ), uintptr(inID), uintptr(unsafe.Pointer(outDataSize)))
	return int32(_r1), nil
}

// AudioQueueGetPropertySize gets the size of the value of an audio queue property.
//
// It panics if AudioQueueGetPropertySize is unavailable at run time;
// use [TryAudioQueueGetPropertySize] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueGetPropertySize(_:_:_:)
func AudioQueueGetPropertySize(inAQ AudioQueueRef, inID AudioQueuePropertyID, outDataSize *uint32) int32 {
	result, callErr := TryAudioQueueGetPropertySize(inAQ, inID, outDataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueNewInput func(inFormat *coreaudiotypes.AudioStreamBasicDescription, inCallbackProc AudioQueueInputCallback, inUserData unsafe.Pointer, inCallbackRunLoop corefoundation.CFRunLoopRef, inCallbackRunLoopMode corefoundation.CFStringRef, inFlags uint32, outAQ *AudioQueueRef) int32
var _audioQueueNewInputErr error

// TryAudioQueueNewInput is like [AudioQueueNewInput] but returns an error
// instead of panicking if AudioQueueNewInput is unavailable at run time.
func TryAudioQueueNewInput(inFormat *coreaudiotypes.AudioStreamBasicDescription, inCallbackProc AudioQueueInputCallback, inUserData unsafe.Pointer, inCallbackRunLoop corefoundation.CFRunLoopRef, inCallbackRunLoopMode corefoundation.CFStringRef, inFlags uint32, outAQ *AudioQueueRef) (int32, error) {
	if _audioQueueNewInput == nil {
		return 0, symbolCallError("AudioQueueNewInput", "10.5", _audioQueueNewInputErr)
	}
	return _audioQueueNewInput(inFormat, inCallbackProc, inUserData, inCallbackRunLoop, inCallbackRunLoopMode, inFlags, outAQ), nil
}

// AudioQueueNewInput creates a new recording audio queue object.
//
// It panics if AudioQueueNewInput is unavailable at run time;
// use [TryAudioQueueNewInput] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueNewInput(_:_:_:_:_:_:_:)
func AudioQueueNewInput(inFormat *coreaudiotypes.AudioStreamBasicDescription, inCallbackProc AudioQueueInputCallback, inUserData unsafe.Pointer, inCallbackRunLoop corefoundation.CFRunLoopRef, inCallbackRunLoopMode corefoundation.CFStringRef, inFlags uint32, outAQ *AudioQueueRef) int32 {
	result, callErr := TryAudioQueueNewInput(inFormat, inCallbackProc, inUserData, inCallbackRunLoop, inCallbackRunLoopMode, inFlags, outAQ)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueNewInputWithDispatchQueue func(outAQ *AudioQueueRef, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags uint32, inCallbackDispatchQueue uintptr, inCallbackBlock unsafe.Pointer) int32
var _audioQueueNewInputWithDispatchQueueErr error

// TryAudioQueueNewInputWithDispatchQueue is like [AudioQueueNewInputWithDispatchQueue] but returns an error
// instead of panicking if AudioQueueNewInputWithDispatchQueue is unavailable at run time.
func TryAudioQueueNewInputWithDispatchQueue(outAQ *AudioQueueRef, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags uint32, inCallbackDispatchQueue dispatch.Queue, inCallbackBlock AudioQueueInputCallbackBlock) (int32, error) {
	if _audioQueueNewInputWithDispatchQueue == nil {
		return 0, symbolCallError("AudioQueueNewInputWithDispatchQueue", "10.6", _audioQueueNewInputWithDispatchQueueErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *uintptr, blockArg1 *AudioQueueBuffer, blockArg2 unsafe.Pointer, blockArg3 uint32, blockArg4 unsafe.Pointer) {
		inCallbackBlock(blockArg0, blockArg1, (*coreaudiotypes.AudioTimeStamp)(blockArg2), blockArg3, (*coreaudiotypes.AudioStreamPacketDescription)(blockArg4))
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _audioQueueNewInputWithDispatchQueue(outAQ, inFormat, inFlags, uintptr(inCallbackDispatchQueue.Handle()), _block0), nil
}

// AudioQueueNewInputWithDispatchQueue.
//
// It panics if AudioQueueNewInputWithDispatchQueue is unavailable at run time;
// use [TryAudioQueueNewInputWithDispatchQueue] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueNewInputWithDispatchQueue(_:_:_:_:_:)
func AudioQueueNewInputWithDispatchQueue(outAQ *AudioQueueRef, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags uint32, inCallbackDispatchQueue dispatch.Queue, inCallbackBlock AudioQueueInputCallbackBlock) int32 {
	result, callErr := TryAudioQueueNewInputWithDispatchQueue(outAQ, inFormat, inFlags, inCallbackDispatchQueue, inCallbackBlock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueNewOutput func(inFormat *coreaudiotypes.AudioStreamBasicDescription, inCallbackProc AudioQueueOutputCallback, inUserData unsafe.Pointer, inCallbackRunLoop corefoundation.CFRunLoopRef, inCallbackRunLoopMode corefoundation.CFStringRef, inFlags uint32, outAQ *AudioQueueRef) int32
var _audioQueueNewOutputErr error

// TryAudioQueueNewOutput is like [AudioQueueNewOutput] but returns an error
// instead of panicking if AudioQueueNewOutput is unavailable at run time.
func TryAudioQueueNewOutput(inFormat *coreaudiotypes.AudioStreamBasicDescription, inCallbackProc AudioQueueOutputCallback, inUserData unsafe.Pointer, inCallbackRunLoop corefoundation.CFRunLoopRef, inCallbackRunLoopMode corefoundation.CFStringRef, inFlags uint32, outAQ *AudioQueueRef) (int32, error) {
	if _audioQueueNewOutput == nil {
		return 0, symbolCallError("AudioQueueNewOutput", "10.5", _audioQueueNewOutputErr)
	}
	return _audioQueueNewOutput(inFormat, inCallbackProc, inUserData, inCallbackRunLoop, inCallbackRunLoopMode, inFlags, outAQ), nil
}

// AudioQueueNewOutput creates a new playback audio queue object.
//
// It panics if AudioQueueNewOutput is unavailable at run time;
// use [TryAudioQueueNewOutput] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueNewOutput(_:_:_:_:_:_:_:)
func AudioQueueNewOutput(inFormat *coreaudiotypes.AudioStreamBasicDescription, inCallbackProc AudioQueueOutputCallback, inUserData unsafe.Pointer, inCallbackRunLoop corefoundation.CFRunLoopRef, inCallbackRunLoopMode corefoundation.CFStringRef, inFlags uint32, outAQ *AudioQueueRef) int32 {
	result, callErr := TryAudioQueueNewOutput(inFormat, inCallbackProc, inUserData, inCallbackRunLoop, inCallbackRunLoopMode, inFlags, outAQ)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueNewOutputWithDispatchQueue func(outAQ *AudioQueueRef, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags uint32, inCallbackDispatchQueue uintptr, inCallbackBlock unsafe.Pointer) int32
var _audioQueueNewOutputWithDispatchQueueErr error

// TryAudioQueueNewOutputWithDispatchQueue is like [AudioQueueNewOutputWithDispatchQueue] but returns an error
// instead of panicking if AudioQueueNewOutputWithDispatchQueue is unavailable at run time.
func TryAudioQueueNewOutputWithDispatchQueue(outAQ *AudioQueueRef, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags uint32, inCallbackDispatchQueue dispatch.Queue, inCallbackBlock AudioQueueOutputCallbackBlock) (int32, error) {
	if _audioQueueNewOutputWithDispatchQueue == nil {
		return 0, symbolCallError("AudioQueueNewOutputWithDispatchQueue", "10.6", _audioQueueNewOutputWithDispatchQueueErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *uintptr, blockArg1 *AudioQueueBuffer) {
		inCallbackBlock(blockArg0, blockArg1)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _audioQueueNewOutputWithDispatchQueue(outAQ, inFormat, inFlags, uintptr(inCallbackDispatchQueue.Handle()), _block0), nil
}

// AudioQueueNewOutputWithDispatchQueue.
//
// It panics if AudioQueueNewOutputWithDispatchQueue is unavailable at run time;
// use [TryAudioQueueNewOutputWithDispatchQueue] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueNewOutputWithDispatchQueue(_:_:_:_:_:)
func AudioQueueNewOutputWithDispatchQueue(outAQ *AudioQueueRef, inFormat *coreaudiotypes.AudioStreamBasicDescription, inFlags uint32, inCallbackDispatchQueue dispatch.Queue, inCallbackBlock AudioQueueOutputCallbackBlock) int32 {
	result, callErr := TryAudioQueueNewOutputWithDispatchQueue(outAQ, inFormat, inFlags, inCallbackDispatchQueue, inCallbackBlock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueOfflineRenderSymbol uintptr
var _audioQueueOfflineRenderErr error

// TryAudioQueueOfflineRender is like [AudioQueueOfflineRender] but returns an error
// instead of panicking if AudioQueueOfflineRender is unavailable at run time.
func TryAudioQueueOfflineRender(inAQ AudioQueueRef, inTimestamp *coreaudiotypes.AudioTimeStamp, ioBuffer AudioQueueBufferRef, inNumberFrames uint32) (int32, error) {
	if _audioQueueOfflineRenderSymbol == 0 {
		return 0, symbolCallError("AudioQueueOfflineRender", "10.5", _audioQueueOfflineRenderErr)
	}
	_r1 := appleffi.Call4(_audioQueueOfflineRenderSymbol, uintptr(inAQ), uintptr(unsafe.Pointer(inTimestamp)), uintptr(unsafe.Pointer(ioBuffer)), uintptr(inNumberFrames))
	return int32(_r1), nil
}

// AudioQueueOfflineRender exports audio to a buffer, instead of to a device, using a playback audio queue.
//
// It panics if AudioQueueOfflineRender is unavailable at run time;
// use [TryAudioQueueOfflineRender] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueOfflineRender(_:_:_:_:)
func AudioQueueOfflineRender(inAQ AudioQueueRef, inTimestamp *coreaudiotypes.AudioTimeStamp, ioBuffer AudioQueueBufferRef, inNumberFrames uint32) int32 {
	result, callErr := TryAudioQueueOfflineRender(inAQ, inTimestamp, ioBuffer, inNumberFrames)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueuePauseSymbol uintptr
var _audioQueuePauseErr error

// TryAudioQueuePause is like [AudioQueuePause] but returns an error
// instead of panicking if AudioQueuePause is unavailable at run time.
func TryAudioQueuePause(inAQ AudioQueueRef) (int32, error) {
	if _audioQueuePauseSymbol == 0 {
		return 0, symbolCallError("AudioQueuePause", "10.5", _audioQueuePauseErr)
	}
	_r1 := appleffi.Call1(_audioQueuePauseSymbol, uintptr(inAQ))
	return int32(_r1), nil
}

// AudioQueuePause pauses audio playback or recording.
//
// It panics if AudioQueuePause is unavailable at run time;
// use [TryAudioQueuePause] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueuePause(_:)
func AudioQueuePause(inAQ AudioQueueRef) int32 {
	result, callErr := TryAudioQueuePause(inAQ)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueuePrimeSymbol uintptr
var _audioQueuePrimeErr error

// TryAudioQueuePrime is like [AudioQueuePrime] but returns an error
// instead of panicking if AudioQueuePrime is unavailable at run time.
func TryAudioQueuePrime(inAQ AudioQueueRef, inNumberOfFramesToPrepare uint32, outNumberOfFramesPrepared *uint32) (int32, error) {
	if _audioQueuePrimeSymbol == 0 {
		return 0, symbolCallError("AudioQueuePrime", "10.5", _audioQueuePrimeErr)
	}
	_r1 := appleffi.Call3(_audioQueuePrimeSymbol, uintptr(inAQ), uintptr(inNumberOfFramesToPrepare), uintptr(unsafe.Pointer(outNumberOfFramesPrepared)))
	return int32(_r1), nil
}

// AudioQueuePrime decodes enqueued buffers in preparation for playback.
//
// It panics if AudioQueuePrime is unavailable at run time;
// use [TryAudioQueuePrime] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueuePrime(_:_:_:)
func AudioQueuePrime(inAQ AudioQueueRef, inNumberOfFramesToPrepare uint32, outNumberOfFramesPrepared *uint32) int32 {
	result, callErr := TryAudioQueuePrime(inAQ, inNumberOfFramesToPrepare, outNumberOfFramesPrepared)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueProcessingTapDisposeSymbol uintptr
var _audioQueueProcessingTapDisposeErr error

// TryAudioQueueProcessingTapDispose is like [AudioQueueProcessingTapDispose] but returns an error
// instead of panicking if AudioQueueProcessingTapDispose is unavailable at run time.
func TryAudioQueueProcessingTapDispose(inAQTap AudioQueueProcessingTapRef) (int32, error) {
	if _audioQueueProcessingTapDisposeSymbol == 0 {
		return 0, symbolCallError("AudioQueueProcessingTapDispose", "10.7", _audioQueueProcessingTapDisposeErr)
	}
	_r1 := appleffi.Call1(_audioQueueProcessingTapDisposeSymbol, uintptr(inAQTap))
	return int32(_r1), nil
}

// AudioQueueProcessingTapDispose.
//
// It panics if AudioQueueProcessingTapDispose is unavailable at run time;
// use [TryAudioQueueProcessingTapDispose] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueProcessingTapDispose(_:)
func AudioQueueProcessingTapDispose(inAQTap AudioQueueProcessingTapRef) int32 {
	result, callErr := TryAudioQueueProcessingTapDispose(inAQTap)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueProcessingTapGetQueueTimeSymbol uintptr
var _audioQueueProcessingTapGetQueueTimeErr error

// TryAudioQueueProcessingTapGetQueueTime is like [AudioQueueProcessingTapGetQueueTime] but returns an error
// instead of panicking if AudioQueueProcessingTapGetQueueTime is unavailable at run time.
func TryAudioQueueProcessingTapGetQueueTime(inAQTap AudioQueueProcessingTapRef, outQueueSampleTime *float64, outQueueFrameCount *uint32) (int32, error) {
	if _audioQueueProcessingTapGetQueueTimeSymbol == 0 {
		return 0, symbolCallError("AudioQueueProcessingTapGetQueueTime", "10.8", _audioQueueProcessingTapGetQueueTimeErr)
	}
	_r1 := appleffi.Call3(_audioQueueProcessingTapGetQueueTimeSymbol, uintptr(inAQTap), uintptr(unsafe.Pointer(outQueueSampleTime)), uintptr(unsafe.Pointer(outQueueFrameCount)))
	return int32(_r1), nil
}

// AudioQueueProcessingTapGetQueueTime.
//
// It panics if AudioQueueProcessingTapGetQueueTime is unavailable at run time;
// use [TryAudioQueueProcessingTapGetQueueTime] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueProcessingTapGetQueueTime(_:_:_:)
func AudioQueueProcessingTapGetQueueTime(inAQTap AudioQueueProcessingTapRef, outQueueSampleTime *float64, outQueueFrameCount *uint32) int32 {
	result, callErr := TryAudioQueueProcessingTapGetQueueTime(inAQTap, outQueueSampleTime, outQueueFrameCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueProcessingTapGetSourceAudioSymbol uintptr
var _audioQueueProcessingTapGetSourceAudioErr error

// TryAudioQueueProcessingTapGetSourceAudio is like [AudioQueueProcessingTapGetSourceAudio] but returns an error
// instead of panicking if AudioQueueProcessingTapGetSourceAudio is unavailable at run time.
func TryAudioQueueProcessingTapGetSourceAudio(inAQTap AudioQueueProcessingTapRef, inNumberFrames uint32, ioTimeStamp *coreaudiotypes.AudioTimeStamp, outFlags *AudioQueueProcessingTapFlags, outNumberFrames *uint32, ioData *coreaudiotypes.AudioBufferList) (int32, error) {
	if _audioQueueProcessingTapGetSourceAudioSymbol == 0 {
		return 0, symbolCallError("AudioQueueProcessingTapGetSourceAudio", "10.7", _audioQueueProcessingTapGetSourceAudioErr)
	}
	_r1 := appleffi.Call6(_audioQueueProcessingTapGetSourceAudioSymbol, uintptr(inAQTap), uintptr(inNumberFrames), uintptr(unsafe.Pointer(ioTimeStamp)), uintptr(unsafe.Pointer(outFlags)), uintptr(unsafe.Pointer(outNumberFrames)), uintptr(unsafe.Pointer(ioData)))
	return int32(_r1), nil
}

// AudioQueueProcessingTapGetSourceAudio.
//
// It panics if AudioQueueProcessingTapGetSourceAudio is unavailable at run time;
// use [TryAudioQueueProcessingTapGetSourceAudio] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueProcessingTapGetSourceAudio(_:_:_:_:_:_:)
func AudioQueueProcessingTapGetSourceAudio(inAQTap AudioQueueProcessingTapRef, inNumberFrames uint32, ioTimeStamp *coreaudiotypes.AudioTimeStamp, outFlags *AudioQueueProcessingTapFlags, outNumberFrames *uint32, ioData *coreaudiotypes.AudioBufferList) int32 {
	result, callErr := TryAudioQueueProcessingTapGetSourceAudio(inAQTap, inNumberFrames, ioTimeStamp, outFlags, outNumberFrames, ioData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueProcessingTapNew func(inAQ AudioQueueRef, inCallback AudioQueueProcessingTapCallback, inClientData unsafe.Pointer, inFlags AudioQueueProcessingTapFlags, outMaxFrames *uint32, outProcessingFormat *coreaudiotypes.AudioStreamBasicDescription, outAQTap *AudioQueueProcessingTapRef) int32
var _audioQueueProcessingTapNewErr error

// TryAudioQueueProcessingTapNew is like [AudioQueueProcessingTapNew] but returns an error
// instead of panicking if AudioQueueProcessingTapNew is unavailable at run time.
func TryAudioQueueProcessingTapNew(inAQ AudioQueueRef, inCallback AudioQueueProcessingTapCallback, inClientData unsafe.Pointer, inFlags AudioQueueProcessingTapFlags, outMaxFrames *uint32, outProcessingFormat *coreaudiotypes.AudioStreamBasicDescription, outAQTap *AudioQueueProcessingTapRef) (int32, error) {
	if _audioQueueProcessingTapNew == nil {
		return 0, symbolCallError("AudioQueueProcessingTapNew", "10.7", _audioQueueProcessingTapNewErr)
	}
	return _audioQueueProcessingTapNew(inAQ, inCallback, inClientData, inFlags, outMaxFrames, outProcessingFormat, outAQTap), nil
}

// AudioQueueProcessingTapNew.
//
// It panics if AudioQueueProcessingTapNew is unavailable at run time;
// use [TryAudioQueueProcessingTapNew] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueProcessingTapNew(_:_:_:_:_:_:_:)
func AudioQueueProcessingTapNew(inAQ AudioQueueRef, inCallback AudioQueueProcessingTapCallback, inClientData unsafe.Pointer, inFlags AudioQueueProcessingTapFlags, outMaxFrames *uint32, outProcessingFormat *coreaudiotypes.AudioStreamBasicDescription, outAQTap *AudioQueueProcessingTapRef) int32 {
	result, callErr := TryAudioQueueProcessingTapNew(inAQ, inCallback, inClientData, inFlags, outMaxFrames, outProcessingFormat, outAQTap)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueRemovePropertyListener func(inAQ AudioQueueRef, inID AudioQueuePropertyID, inProc AudioQueuePropertyListenerProc, inUserData unsafe.Pointer) int32
var _audioQueueRemovePropertyListenerErr error

// TryAudioQueueRemovePropertyListener is like [AudioQueueRemovePropertyListener] but returns an error
// instead of panicking if AudioQueueRemovePropertyListener is unavailable at run time.
func TryAudioQueueRemovePropertyListener(inAQ AudioQueueRef, inID AudioQueuePropertyID, inProc AudioQueuePropertyListenerProc, inUserData unsafe.Pointer) (int32, error) {
	if _audioQueueRemovePropertyListener == nil {
		return 0, symbolCallError("AudioQueueRemovePropertyListener", "10.5", _audioQueueRemovePropertyListenerErr)
	}
	return _audioQueueRemovePropertyListener(inAQ, inID, inProc, inUserData), nil
}

// AudioQueueRemovePropertyListener removes a property listener callback from an audio queue.
//
// It panics if AudioQueueRemovePropertyListener is unavailable at run time;
// use [TryAudioQueueRemovePropertyListener] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueRemovePropertyListener(_:_:_:_:)
func AudioQueueRemovePropertyListener(inAQ AudioQueueRef, inID AudioQueuePropertyID, inProc AudioQueuePropertyListenerProc, inUserData unsafe.Pointer) int32 {
	result, callErr := TryAudioQueueRemovePropertyListener(inAQ, inID, inProc, inUserData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueResetSymbol uintptr
var _audioQueueResetErr error

// TryAudioQueueReset is like [AudioQueueReset] but returns an error
// instead of panicking if AudioQueueReset is unavailable at run time.
func TryAudioQueueReset(inAQ AudioQueueRef) (int32, error) {
	if _audioQueueResetSymbol == 0 {
		return 0, symbolCallError("AudioQueueReset", "10.5", _audioQueueResetErr)
	}
	_r1 := appleffi.Call1(_audioQueueResetSymbol, uintptr(inAQ))
	return int32(_r1), nil
}

// AudioQueueReset resets an audio queue.
//
// It panics if AudioQueueReset is unavailable at run time;
// use [TryAudioQueueReset] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueReset(_:)
func AudioQueueReset(inAQ AudioQueueRef) int32 {
	result, callErr := TryAudioQueueReset(inAQ)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueSetOfflineRenderFormatSymbol uintptr
var _audioQueueSetOfflineRenderFormatErr error

// TryAudioQueueSetOfflineRenderFormat is like [AudioQueueSetOfflineRenderFormat] but returns an error
// instead of panicking if AudioQueueSetOfflineRenderFormat is unavailable at run time.
func TryAudioQueueSetOfflineRenderFormat(inAQ AudioQueueRef, inFormat *coreaudiotypes.AudioStreamBasicDescription, inLayout *coreaudiotypes.AudioChannelLayout) (int32, error) {
	if _audioQueueSetOfflineRenderFormatSymbol == 0 {
		return 0, symbolCallError("AudioQueueSetOfflineRenderFormat", "10.5", _audioQueueSetOfflineRenderFormatErr)
	}
	_r1 := appleffi.Call3(_audioQueueSetOfflineRenderFormatSymbol, uintptr(inAQ), uintptr(unsafe.Pointer(inFormat)), uintptr(unsafe.Pointer(inLayout)))
	return int32(_r1), nil
}

// AudioQueueSetOfflineRenderFormat sets the rendering mode and audio format for a playback audio queue.
//
// It panics if AudioQueueSetOfflineRenderFormat is unavailable at run time;
// use [TryAudioQueueSetOfflineRenderFormat] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueSetOfflineRenderFormat(_:_:_:)
func AudioQueueSetOfflineRenderFormat(inAQ AudioQueueRef, inFormat *coreaudiotypes.AudioStreamBasicDescription, inLayout *coreaudiotypes.AudioChannelLayout) int32 {
	result, callErr := TryAudioQueueSetOfflineRenderFormat(inAQ, inFormat, inLayout)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueSetParameterSymbol uintptr
var _audioQueueSetParameterErr error

// TryAudioQueueSetParameter is like [AudioQueueSetParameter] but returns an error
// instead of panicking if AudioQueueSetParameter is unavailable at run time.
func TryAudioQueueSetParameter(inAQ AudioQueueRef, inParamID AudioQueueParameterID, inValue AudioQueueParameterValue) (int32, error) {
	if _audioQueueSetParameterSymbol == 0 {
		return 0, symbolCallError("AudioQueueSetParameter", "10.5", _audioQueueSetParameterErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(inAQ)
	_args[1] = uintptr(inParamID)
	_args[2] = uintptr(math.Float32bits(float32(inValue)))
	_r1, _, _ := appleffi.Call(_audioQueueSetParameterSymbol, 3, &_args, 0x4)
	return int32(_r1), nil
}

// AudioQueueSetParameter sets a playback audio queue parameter value.
//
// It panics if AudioQueueSetParameter is unavailable at run time;
// use [TryAudioQueueSetParameter] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueSetParameter(_:_:_:)
func AudioQueueSetParameter(inAQ AudioQueueRef, inParamID AudioQueueParameterID, inValue AudioQueueParameterValue) int32 {
	result, callErr := TryAudioQueueSetParameter(inAQ, inParamID, inValue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueSetPropertySymbol uintptr
var _audioQueueSetPropertyErr error

// TryAudioQueueSetProperty is like [AudioQueueSetProperty] but returns an error
// instead of panicking if AudioQueueSetProperty is unavailable at run time.
func TryAudioQueueSetProperty(inAQ AudioQueueRef, inID AudioQueuePropertyID, inData unsafe.Pointer, inDataSize uint32) (int32, error) {
	if _audioQueueSetPropertySymbol == 0 {
		return 0, symbolCallError("AudioQueueSetProperty", "10.5", _audioQueueSetPropertyErr)
	}
	_r1 := appleffi.Call4(_audioQueueSetPropertySymbol, uintptr(inAQ), uintptr(inID), uintptr(inData), uintptr(inDataSize))
	return int32(_r1), nil
}

// AudioQueueSetProperty sets an audio queue property value.
//
// It panics if AudioQueueSetProperty is unavailable at run time;
// use [TryAudioQueueSetProperty] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueSetProperty(_:_:_:_:)
func AudioQueueSetProperty(inAQ AudioQueueRef, inID AudioQueuePropertyID, inData unsafe.Pointer, inDataSize uint32) int32 {
	result, callErr := TryAudioQueueSetProperty(inAQ, inID, inData, inDataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueStartSymbol uintptr
var _audioQueueStartErr error

// TryAudioQueueStart is like [AudioQueueStart] but returns an error
// instead of panicking if AudioQueueStart is unavailable at run time.
func TryAudioQueueStart(inAQ AudioQueueRef, inStartTime *coreaudiotypes.AudioTimeStamp) (int32, error) {
	if _audioQueueStartSymbol == 0 {
		return 0, symbolCallError("AudioQueueStart", "10.5", _audioQueueStartErr)
	}
	_r1 := appleffi.Call2(_audioQueueStartSymbol, uintptr(inAQ), uintptr(unsafe.Pointer(inStartTime)))
	return int32(_r1), nil
}

// AudioQueueStart begins playing or recording audio.
//
// It panics if AudioQueueStart is unavailable at run time;
// use [TryAudioQueueStart] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueStart(_:_:)
func AudioQueueStart(inAQ AudioQueueRef, inStartTime *coreaudiotypes.AudioTimeStamp) int32 {
	result, callErr := TryAudioQueueStart(inAQ, inStartTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioQueueStopSymbol uintptr
var _audioQueueStopErr error

// TryAudioQueueStop is like [AudioQueueStop] but returns an error
// instead of panicking if AudioQueueStop is unavailable at run time.
func TryAudioQueueStop(inAQ AudioQueueRef, inImmediate bool) (int32, error) {
	if _audioQueueStopSymbol == 0 {
		return 0, symbolCallError("AudioQueueStop", "10.5", _audioQueueStopErr)
	}
	_r1 := appleffi.Call2(_audioQueueStopSymbol, uintptr(inAQ), ffiBoolToUintptr(inImmediate))
	return int32(_r1), nil
}

// AudioQueueStop stops playing or recording audio.
//
// It panics if AudioQueueStop is unavailable at run time;
// use [TryAudioQueueStop] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioQueueStop(_:_:)
func AudioQueueStop(inAQ AudioQueueRef, inImmediate bool) int32 {
	result, callErr := TryAudioQueueStop(inAQ, inImmediate)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioServicesAddSystemSoundCompletion func(inSystemSoundID SystemSoundID, inRunLoop corefoundation.CFRunLoopRef, inRunLoopMode corefoundation.CFStringRef, inCompletionRoutine AudioServicesSystemSoundCompletionProc, inClientData unsafe.Pointer) int32
var _audioServicesAddSystemSoundCompletionErr error

// TryAudioServicesAddSystemSoundCompletion is like [AudioServicesAddSystemSoundCompletion] but returns an error
// instead of panicking if AudioServicesAddSystemSoundCompletion is unavailable at run time.
func TryAudioServicesAddSystemSoundCompletion(inSystemSoundID SystemSoundID, inRunLoop corefoundation.CFRunLoopRef, inRunLoopMode corefoundation.CFStringRef, inCompletionRoutine AudioServicesSystemSoundCompletionProc, inClientData unsafe.Pointer) (int32, error) {
	if _audioServicesAddSystemSoundCompletion == nil {
		return 0, symbolCallError("AudioServicesAddSystemSoundCompletion", "10.5", _audioServicesAddSystemSoundCompletionErr)
	}
	return _audioServicesAddSystemSoundCompletion(inSystemSoundID, inRunLoop, inRunLoopMode, inCompletionRoutine, inClientData), nil
}

// AudioServicesAddSystemSoundCompletion registers a callback function that is invoked when a specified system sound finishes playing.
//
// It panics if AudioServicesAddSystemSoundCompletion is unavailable at run time;
// use [TryAudioServicesAddSystemSoundCompletion] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioServicesAddSystemSoundCompletion(_:_:_:_:_:)
func AudioServicesAddSystemSoundCompletion(inSystemSoundID SystemSoundID, inRunLoop corefoundation.CFRunLoopRef, inRunLoopMode corefoundation.CFStringRef, inCompletionRoutine AudioServicesSystemSoundCompletionProc, inClientData unsafe.Pointer) int32 {
	result, callErr := TryAudioServicesAddSystemSoundCompletion(inSystemSoundID, inRunLoop, inRunLoopMode, inCompletionRoutine, inClientData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioServicesCreateSystemSoundIDSymbol uintptr
var _audioServicesCreateSystemSoundIDErr error

// TryAudioServicesCreateSystemSoundID is like [AudioServicesCreateSystemSoundID] but returns an error
// instead of panicking if AudioServicesCreateSystemSoundID is unavailable at run time.
func TryAudioServicesCreateSystemSoundID(inFileURL corefoundation.CFURLRef, outSystemSoundID *SystemSoundID) (int32, error) {
	if _audioServicesCreateSystemSoundIDSymbol == 0 {
		return 0, symbolCallError("AudioServicesCreateSystemSoundID", "10.5", _audioServicesCreateSystemSoundIDErr)
	}
	_r1 := appleffi.Call2(_audioServicesCreateSystemSoundIDSymbol, uintptr(inFileURL), uintptr(unsafe.Pointer(outSystemSoundID)))
	return int32(_r1), nil
}

// AudioServicesCreateSystemSoundID creates a system sound object.
//
// It panics if AudioServicesCreateSystemSoundID is unavailable at run time;
// use [TryAudioServicesCreateSystemSoundID] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioServicesCreateSystemSoundID(_:_:)
func AudioServicesCreateSystemSoundID(inFileURL corefoundation.CFURLRef, outSystemSoundID *SystemSoundID) int32 {
	result, callErr := TryAudioServicesCreateSystemSoundID(inFileURL, outSystemSoundID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioServicesDisposeSystemSoundIDSymbol uintptr
var _audioServicesDisposeSystemSoundIDErr error

// TryAudioServicesDisposeSystemSoundID is like [AudioServicesDisposeSystemSoundID] but returns an error
// instead of panicking if AudioServicesDisposeSystemSoundID is unavailable at run time.
func TryAudioServicesDisposeSystemSoundID(inSystemSoundID SystemSoundID) (int32, error) {
	if _audioServicesDisposeSystemSoundIDSymbol == 0 {
		return 0, symbolCallError("AudioServicesDisposeSystemSoundID", "10.5", _audioServicesDisposeSystemSoundIDErr)
	}
	_r1 := appleffi.Call1(_audioServicesDisposeSystemSoundIDSymbol, uintptr(inSystemSoundID))
	return int32(_r1), nil
}

// AudioServicesDisposeSystemSoundID disposes of a system sound object and associated resources.
//
// It panics if AudioServicesDisposeSystemSoundID is unavailable at run time;
// use [TryAudioServicesDisposeSystemSoundID] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioServicesDisposeSystemSoundID(_:)
func AudioServicesDisposeSystemSoundID(inSystemSoundID SystemSoundID) int32 {
	result, callErr := TryAudioServicesDisposeSystemSoundID(inSystemSoundID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioServicesGetPropertySymbol uintptr
var _audioServicesGetPropertyErr error

// TryAudioServicesGetProperty is like [AudioServicesGetProperty] but returns an error
// instead of panicking if AudioServicesGetProperty is unavailable at run time.
func TryAudioServicesGetProperty(inPropertyID AudioServicesPropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _audioServicesGetPropertySymbol == 0 {
		return 0, symbolCallError("AudioServicesGetProperty", "10.5", _audioServicesGetPropertyErr)
	}
	_r1 := appleffi.Call5(_audioServicesGetPropertySymbol, uintptr(inPropertyID), uintptr(inSpecifierSize), uintptr(inSpecifier), uintptr(unsafe.Pointer(ioPropertyDataSize)), uintptr(outPropertyData))
	return int32(_r1), nil
}

// AudioServicesGetProperty gets a specified System Sound Services property value.
//
// It panics if AudioServicesGetProperty is unavailable at run time;
// use [TryAudioServicesGetProperty] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioServicesGetProperty(_:_:_:_:_:)
func AudioServicesGetProperty(inPropertyID AudioServicesPropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioServicesGetProperty(inPropertyID, inSpecifierSize, inSpecifier, ioPropertyDataSize, outPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioServicesGetPropertyInfoSymbol uintptr
var _audioServicesGetPropertyInfoErr error

// TryAudioServicesGetPropertyInfo is like [AudioServicesGetPropertyInfo] but returns an error
// instead of panicking if AudioServicesGetPropertyInfo is unavailable at run time.
func TryAudioServicesGetPropertyInfo(inPropertyID AudioServicesPropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, outPropertyDataSize *uint32, outWritable *bool) (int32, error) {
	if _audioServicesGetPropertyInfoSymbol == 0 {
		return 0, symbolCallError("AudioServicesGetPropertyInfo", "10.5", _audioServicesGetPropertyInfoErr)
	}
	_r1 := appleffi.Call5(_audioServicesGetPropertyInfoSymbol, uintptr(inPropertyID), uintptr(inSpecifierSize), uintptr(inSpecifier), uintptr(unsafe.Pointer(outPropertyDataSize)), uintptr(unsafe.Pointer(outWritable)))
	return int32(_r1), nil
}

// AudioServicesGetPropertyInfo gets information about a System Sound Services property.
//
// It panics if AudioServicesGetPropertyInfo is unavailable at run time;
// use [TryAudioServicesGetPropertyInfo] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioServicesGetPropertyInfo(_:_:_:_:_:)
func AudioServicesGetPropertyInfo(inPropertyID AudioServicesPropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, outPropertyDataSize *uint32, outWritable *bool) int32 {
	result, callErr := TryAudioServicesGetPropertyInfo(inPropertyID, inSpecifierSize, inSpecifier, outPropertyDataSize, outWritable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioServicesPlayAlertSoundSymbol uintptr
var _audioServicesPlayAlertSoundErr error

// TryAudioServicesPlayAlertSound is like [AudioServicesPlayAlertSound] but returns an error
// instead of panicking if AudioServicesPlayAlertSound is unavailable at run time.
func TryAudioServicesPlayAlertSound(inSystemSoundID SystemSoundID) error {
	if _audioServicesPlayAlertSoundSymbol == 0 {
		return symbolCallError("AudioServicesPlayAlertSound", "10.5", _audioServicesPlayAlertSoundErr)
	}
	appleffi.Call1(_audioServicesPlayAlertSoundSymbol, uintptr(inSystemSoundID))
	return nil
}

// AudioServicesPlayAlertSound plays a system sound as an alert.
//
// It panics if AudioServicesPlayAlertSound is unavailable at run time;
// use [TryAudioServicesPlayAlertSound] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioServicesPlayAlertSound(_:)
func AudioServicesPlayAlertSound(inSystemSoundID SystemSoundID) {
	if callErr := TryAudioServicesPlayAlertSound(inSystemSoundID); callErr != nil {
		panic(callErr)
	}
}

var _audioServicesPlayAlertSoundWithCompletion func(inSystemSoundID SystemSoundID, inCompletionBlock func())
var _audioServicesPlayAlertSoundWithCompletionErr error

// TryAudioServicesPlayAlertSoundWithCompletion is like [AudioServicesPlayAlertSoundWithCompletion] but returns an error
// instead of panicking if AudioServicesPlayAlertSoundWithCompletion is unavailable at run time.
func TryAudioServicesPlayAlertSoundWithCompletion(inSystemSoundID SystemSoundID, inCompletionBlock func()) error {
	if _audioServicesPlayAlertSoundWithCompletion == nil {
		return symbolCallError("AudioServicesPlayAlertSoundWithCompletion", "10.11", _audioServicesPlayAlertSoundWithCompletionErr)
	}
	_audioServicesPlayAlertSoundWithCompletion(inSystemSoundID, inCompletionBlock)
	return nil
}

// AudioServicesPlayAlertSoundWithCompletion.
//
// It panics if AudioServicesPlayAlertSoundWithCompletion is unavailable at run time;
// use [TryAudioServicesPlayAlertSoundWithCompletion] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioServicesPlayAlertSoundWithCompletion(_:_:)
func AudioServicesPlayAlertSoundWithCompletion(inSystemSoundID SystemSoundID, inCompletionBlock func()) {
	if callErr := TryAudioServicesPlayAlertSoundWithCompletion(inSystemSoundID, inCompletionBlock); callErr != nil {
		panic(callErr)
	}
}

var _audioServicesPlaySystemSoundSymbol uintptr
var _audioServicesPlaySystemSoundErr error

// TryAudioServicesPlaySystemSound is like [AudioServicesPlaySystemSound] but returns an error
// instead of panicking if AudioServicesPlaySystemSound is unavailable at run time.
func TryAudioServicesPlaySystemSound(inSystemSoundID SystemSoundID) error {
	if _audioServicesPlaySystemSoundSymbol == 0 {
		return symbolCallError("AudioServicesPlaySystemSound", "10.5", _audioServicesPlaySystemSoundErr)
	}
	appleffi.Call1(_audioServicesPlaySystemSoundSymbol, uintptr(inSystemSoundID))
	return nil
}

// AudioServicesPlaySystemSound plays a system sound object.
//
// It panics if AudioServicesPlaySystemSound is unavailable at run time;
// use [TryAudioServicesPlaySystemSound] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioServicesPlaySystemSound(_:)
func AudioServicesPlaySystemSound(inSystemSoundID SystemSoundID) {
	if callErr := TryAudioServicesPlaySystemSound(inSystemSoundID); callErr != nil {
		panic(callErr)
	}
}

var _audioServicesPlaySystemSoundWithCompletion func(inSystemSoundID SystemSoundID, inCompletionBlock func())
var _audioServicesPlaySystemSoundWithCompletionErr error

// TryAudioServicesPlaySystemSoundWithCompletion is like [AudioServicesPlaySystemSoundWithCompletion] but returns an error
// instead of panicking if AudioServicesPlaySystemSoundWithCompletion is unavailable at run time.
func TryAudioServicesPlaySystemSoundWithCompletion(inSystemSoundID SystemSoundID, inCompletionBlock func()) error {
	if _audioServicesPlaySystemSoundWithCompletion == nil {
		return symbolCallError("AudioServicesPlaySystemSoundWithCompletion", "10.11", _audioServicesPlaySystemSoundWithCompletionErr)
	}
	_audioServicesPlaySystemSoundWithCompletion(inSystemSoundID, inCompletionBlock)
	return nil
}

// AudioServicesPlaySystemSoundWithCompletion.
//
// It panics if AudioServicesPlaySystemSoundWithCompletion is unavailable at run time;
// use [TryAudioServicesPlaySystemSoundWithCompletion] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioServicesPlaySystemSoundWithCompletion(_:_:)
func AudioServicesPlaySystemSoundWithCompletion(inSystemSoundID SystemSoundID, inCompletionBlock func()) {
	if callErr := TryAudioServicesPlaySystemSoundWithCompletion(inSystemSoundID, inCompletionBlock); callErr != nil {
		panic(callErr)
	}
}

var _audioServicesRemoveSystemSoundCompletionSymbol uintptr
var _audioServicesRemoveSystemSoundCompletionErr error

// TryAudioServicesRemoveSystemSoundCompletion is like [AudioServicesRemoveSystemSoundCompletion] but returns an error
// instead of panicking if AudioServicesRemoveSystemSoundCompletion is unavailable at run time.
func TryAudioServicesRemoveSystemSoundCompletion(inSystemSoundID SystemSoundID) error {
	if _audioServicesRemoveSystemSoundCompletionSymbol == 0 {
		return symbolCallError("AudioServicesRemoveSystemSoundCompletion", "10.5", _audioServicesRemoveSystemSoundCompletionErr)
	}
	appleffi.Call1(_audioServicesRemoveSystemSoundCompletionSymbol, uintptr(inSystemSoundID))
	return nil
}

// AudioServicesRemoveSystemSoundCompletion unregisters any completion callback functions that were registered for a specified system sound.
//
// It panics if AudioServicesRemoveSystemSoundCompletion is unavailable at run time;
// use [TryAudioServicesRemoveSystemSoundCompletion] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioServicesRemoveSystemSoundCompletion(_:)
func AudioServicesRemoveSystemSoundCompletion(inSystemSoundID SystemSoundID) {
	if callErr := TryAudioServicesRemoveSystemSoundCompletion(inSystemSoundID); callErr != nil {
		panic(callErr)
	}
}

var _audioServicesSetPropertySymbol uintptr
var _audioServicesSetPropertyErr error

// TryAudioServicesSetProperty is like [AudioServicesSetProperty] but returns an error
// instead of panicking if AudioServicesSetProperty is unavailable at run time.
func TryAudioServicesSetProperty(inPropertyID AudioServicesPropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _audioServicesSetPropertySymbol == 0 {
		return 0, symbolCallError("AudioServicesSetProperty", "10.5", _audioServicesSetPropertyErr)
	}
	_r1 := appleffi.Call5(_audioServicesSetPropertySymbol, uintptr(inPropertyID), uintptr(inSpecifierSize), uintptr(inSpecifier), uintptr(inPropertyDataSize), uintptr(inPropertyData))
	return int32(_r1), nil
}

// AudioServicesSetProperty sets the value for a specified System Sound Services property.
//
// It panics if AudioServicesSetProperty is unavailable at run time;
// use [TryAudioServicesSetProperty] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioServicesSetProperty(_:_:_:_:_:)
func AudioServicesSetProperty(inPropertyID AudioServicesPropertyID, inSpecifierSize uint32, inSpecifier unsafe.Pointer, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) int32 {
	result, callErr := TryAudioServicesSetProperty(inPropertyID, inSpecifierSize, inSpecifier, inPropertyDataSize, inPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitAddPropertyListener func(inUnit AudioUnit, inID AudioUnitPropertyID, inProc AudioUnitPropertyListenerProc, inProcUserData unsafe.Pointer) int32
var _audioUnitAddPropertyListenerErr error

// TryAudioUnitAddPropertyListener is like [AudioUnitAddPropertyListener] but returns an error
// instead of panicking if AudioUnitAddPropertyListener is unavailable at run time.
func TryAudioUnitAddPropertyListener(inUnit AudioUnit, inID AudioUnitPropertyID, inProc AudioUnitPropertyListenerProc, inProcUserData unsafe.Pointer) (int32, error) {
	if _audioUnitAddPropertyListener == nil {
		return 0, symbolCallError("AudioUnitAddPropertyListener", "10.0", _audioUnitAddPropertyListenerErr)
	}
	return _audioUnitAddPropertyListener(inUnit, inID, inProc, inProcUserData), nil
}

// AudioUnitAddPropertyListener registers a callback to receive audio unit property change notifications.
//
// It panics if AudioUnitAddPropertyListener is unavailable at run time;
// use [TryAudioUnitAddPropertyListener] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitAddPropertyListener(_:_:_:_:)
func AudioUnitAddPropertyListener(inUnit AudioUnit, inID AudioUnitPropertyID, inProc AudioUnitPropertyListenerProc, inProcUserData unsafe.Pointer) int32 {
	result, callErr := TryAudioUnitAddPropertyListener(inUnit, inID, inProc, inProcUserData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitAddRenderNotify func(inUnit AudioUnit, inProc AURenderCallback, inProcUserData unsafe.Pointer) int32
var _audioUnitAddRenderNotifyErr error

// TryAudioUnitAddRenderNotify is like [AudioUnitAddRenderNotify] but returns an error
// instead of panicking if AudioUnitAddRenderNotify is unavailable at run time.
func TryAudioUnitAddRenderNotify(inUnit AudioUnit, inProc AURenderCallback, inProcUserData unsafe.Pointer) (int32, error) {
	if _audioUnitAddRenderNotify == nil {
		return 0, symbolCallError("AudioUnitAddRenderNotify", "10.2", _audioUnitAddRenderNotifyErr)
	}
	return _audioUnitAddRenderNotify(inUnit, inProc, inProcUserData), nil
}

// AudioUnitAddRenderNotify registers a callback to receive audio unit render notifications.
//
// It panics if AudioUnitAddRenderNotify is unavailable at run time;
// use [TryAudioUnitAddRenderNotify] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitAddRenderNotify(_:_:_:)
func AudioUnitAddRenderNotify(inUnit AudioUnit, inProc AURenderCallback, inProcUserData unsafe.Pointer) int32 {
	result, callErr := TryAudioUnitAddRenderNotify(inUnit, inProc, inProcUserData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitExtensionCopyComponentListSymbol uintptr
var _audioUnitExtensionCopyComponentListErr error

// TryAudioUnitExtensionCopyComponentList is like [AudioUnitExtensionCopyComponentList] but returns an error
// instead of panicking if AudioUnitExtensionCopyComponentList is unavailable at run time.
func TryAudioUnitExtensionCopyComponentList(extensionIdentifier corefoundation.CFStringRef) (corefoundation.CFArrayRef, error) {
	if _audioUnitExtensionCopyComponentListSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("AudioUnitExtensionCopyComponentList", "10.13", _audioUnitExtensionCopyComponentListErr)
	}
	_r1 := appleffi.Call1(_audioUnitExtensionCopyComponentListSymbol, uintptr(extensionIdentifier))
	return corefoundation.CFArrayRef(_r1), nil
}

// AudioUnitExtensionCopyComponentList returns the component registrations for a given audio unit extension.
//
// It panics if AudioUnitExtensionCopyComponentList is unavailable at run time;
// use [TryAudioUnitExtensionCopyComponentList] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitExtensionCopyComponentList(_:)
func AudioUnitExtensionCopyComponentList(extensionIdentifier corefoundation.CFStringRef) corefoundation.CFArrayRef {
	result, callErr := TryAudioUnitExtensionCopyComponentList(extensionIdentifier)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitExtensionSetComponentListSymbol uintptr
var _audioUnitExtensionSetComponentListErr error

// TryAudioUnitExtensionSetComponentList is like [AudioUnitExtensionSetComponentList] but returns an error
// instead of panicking if AudioUnitExtensionSetComponentList is unavailable at run time.
func TryAudioUnitExtensionSetComponentList(extensionIdentifier corefoundation.CFStringRef, audioComponentInfo corefoundation.CFArrayRef) (int32, error) {
	if _audioUnitExtensionSetComponentListSymbol == 0 {
		return 0, symbolCallError("AudioUnitExtensionSetComponentList", "10.13", _audioUnitExtensionSetComponentListErr)
	}
	_r1 := appleffi.Call2(_audioUnitExtensionSetComponentListSymbol, uintptr(extensionIdentifier), uintptr(audioComponentInfo))
	return int32(_r1), nil
}

// AudioUnitExtensionSetComponentList allows the implementor of an audio unit extension to dynamically modify the list of component registrations for the extension.
//
// It panics if AudioUnitExtensionSetComponentList is unavailable at run time;
// use [TryAudioUnitExtensionSetComponentList] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitExtensionSetComponentList(_:_:)
func AudioUnitExtensionSetComponentList(extensionIdentifier corefoundation.CFStringRef, audioComponentInfo corefoundation.CFArrayRef) int32 {
	result, callErr := TryAudioUnitExtensionSetComponentList(extensionIdentifier, audioComponentInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitGetParameter func(inUnit AudioUnit, inID AudioUnitParameterID, inScope AudioUnitScope, inElement AudioUnitElement, outValue *AudioUnitParameterValue) int32
var _audioUnitGetParameterErr error

// TryAudioUnitGetParameter is like [AudioUnitGetParameter] but returns an error
// instead of panicking if AudioUnitGetParameter is unavailable at run time.
func TryAudioUnitGetParameter(inUnit AudioUnit, inID AudioUnitParameterID, inScope AudioUnitScope, inElement AudioUnitElement, outValue *AudioUnitParameterValue) (int32, error) {
	if _audioUnitGetParameter == nil {
		return 0, symbolCallError("AudioUnitGetParameter", "10.0", _audioUnitGetParameterErr)
	}
	return _audioUnitGetParameter(inUnit, inID, inScope, inElement, outValue), nil
}

// AudioUnitGetParameter gets the value of an audio unit parameter.
//
// It panics if AudioUnitGetParameter is unavailable at run time;
// use [TryAudioUnitGetParameter] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitGetParameter(_:_:_:_:_:)
func AudioUnitGetParameter(inUnit AudioUnit, inID AudioUnitParameterID, inScope AudioUnitScope, inElement AudioUnitElement, outValue *AudioUnitParameterValue) int32 {
	result, callErr := TryAudioUnitGetParameter(inUnit, inID, inScope, inElement, outValue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitGetProperty func(inUnit AudioUnit, inID AudioUnitPropertyID, inScope AudioUnitScope, inElement AudioUnitElement, outData unsafe.Pointer, ioDataSize *uint32) int32
var _audioUnitGetPropertyErr error

// TryAudioUnitGetProperty is like [AudioUnitGetProperty] but returns an error
// instead of panicking if AudioUnitGetProperty is unavailable at run time.
func TryAudioUnitGetProperty(inUnit AudioUnit, inID AudioUnitPropertyID, inScope AudioUnitScope, inElement AudioUnitElement, outData unsafe.Pointer, ioDataSize *uint32) (int32, error) {
	if _audioUnitGetProperty == nil {
		return 0, symbolCallError("AudioUnitGetProperty", "10.0", _audioUnitGetPropertyErr)
	}
	return _audioUnitGetProperty(inUnit, inID, inScope, inElement, outData, ioDataSize), nil
}

// AudioUnitGetProperty gets the value of an audio unit property.
//
// It panics if AudioUnitGetProperty is unavailable at run time;
// use [TryAudioUnitGetProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitGetProperty(_:_:_:_:_:_:)
func AudioUnitGetProperty(inUnit AudioUnit, inID AudioUnitPropertyID, inScope AudioUnitScope, inElement AudioUnitElement, outData unsafe.Pointer, ioDataSize *uint32) int32 {
	result, callErr := TryAudioUnitGetProperty(inUnit, inID, inScope, inElement, outData, ioDataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitGetPropertyInfo func(inUnit AudioUnit, inID AudioUnitPropertyID, inScope AudioUnitScope, inElement AudioUnitElement, outDataSize *uint32, outWritable *bool) int32
var _audioUnitGetPropertyInfoErr error

// TryAudioUnitGetPropertyInfo is like [AudioUnitGetPropertyInfo] but returns an error
// instead of panicking if AudioUnitGetPropertyInfo is unavailable at run time.
func TryAudioUnitGetPropertyInfo(inUnit AudioUnit, inID AudioUnitPropertyID, inScope AudioUnitScope, inElement AudioUnitElement, outDataSize *uint32, outWritable *bool) (int32, error) {
	if _audioUnitGetPropertyInfo == nil {
		return 0, symbolCallError("AudioUnitGetPropertyInfo", "10.0", _audioUnitGetPropertyInfoErr)
	}
	return _audioUnitGetPropertyInfo(inUnit, inID, inScope, inElement, outDataSize, outWritable), nil
}

// AudioUnitGetPropertyInfo gets information about an audio unit property.
//
// It panics if AudioUnitGetPropertyInfo is unavailable at run time;
// use [TryAudioUnitGetPropertyInfo] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitGetPropertyInfo(_:_:_:_:_:_:)
func AudioUnitGetPropertyInfo(inUnit AudioUnit, inID AudioUnitPropertyID, inScope AudioUnitScope, inElement AudioUnitElement, outDataSize *uint32, outWritable *bool) int32 {
	result, callErr := TryAudioUnitGetPropertyInfo(inUnit, inID, inScope, inElement, outDataSize, outWritable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitInitialize func(inUnit AudioUnit) int32
var _audioUnitInitializeErr error

// TryAudioUnitInitialize is like [AudioUnitInitialize] but returns an error
// instead of panicking if AudioUnitInitialize is unavailable at run time.
func TryAudioUnitInitialize(inUnit AudioUnit) (int32, error) {
	if _audioUnitInitialize == nil {
		return 0, symbolCallError("AudioUnitInitialize", "10.0", _audioUnitInitializeErr)
	}
	return _audioUnitInitialize(inUnit), nil
}

// AudioUnitInitialize initializes an audio unit
//
// It panics if AudioUnitInitialize is unavailable at run time;
// use [TryAudioUnitInitialize] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitInitialize(_:)
func AudioUnitInitialize(inUnit AudioUnit) int32 {
	result, callErr := TryAudioUnitInitialize(inUnit)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitProcess func(inUnit AudioUnit, ioActionFlags *AudioUnitRenderActionFlags, inTimeStamp *coreaudiotypes.AudioTimeStamp, inNumberFrames uint32, ioData *coreaudiotypes.AudioBufferList) int32
var _audioUnitProcessErr error

// TryAudioUnitProcess is like [AudioUnitProcess] but returns an error
// instead of panicking if AudioUnitProcess is unavailable at run time.
func TryAudioUnitProcess(inUnit AudioUnit, ioActionFlags *AudioUnitRenderActionFlags, inTimeStamp *coreaudiotypes.AudioTimeStamp, inNumberFrames uint32, ioData *coreaudiotypes.AudioBufferList) (int32, error) {
	if _audioUnitProcess == nil {
		return 0, symbolCallError("AudioUnitProcess", "10.7", _audioUnitProcessErr)
	}
	return _audioUnitProcess(inUnit, ioActionFlags, inTimeStamp, inNumberFrames, ioData), nil
}

// AudioUnitProcess.
//
// It panics if AudioUnitProcess is unavailable at run time;
// use [TryAudioUnitProcess] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitProcess(_:_:_:_:_:)
func AudioUnitProcess(inUnit AudioUnit, ioActionFlags *AudioUnitRenderActionFlags, inTimeStamp *coreaudiotypes.AudioTimeStamp, inNumberFrames uint32, ioData *coreaudiotypes.AudioBufferList) int32 {
	result, callErr := TryAudioUnitProcess(inUnit, ioActionFlags, inTimeStamp, inNumberFrames, ioData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitProcessMultiple func(inUnit AudioUnit, ioActionFlags *AudioUnitRenderActionFlags, inTimeStamp *coreaudiotypes.AudioTimeStamp, inNumberFrames uint32, inNumberInputBufferLists uint32, inInputBufferLists unsafe.Pointer, inNumberOutputBufferLists uint32, ioOutputBufferLists unsafe.Pointer) int32
var _audioUnitProcessMultipleErr error

// TryAudioUnitProcessMultiple is like [AudioUnitProcessMultiple] but returns an error
// instead of panicking if AudioUnitProcessMultiple is unavailable at run time.
func TryAudioUnitProcessMultiple(inUnit AudioUnit, ioActionFlags *AudioUnitRenderActionFlags, inTimeStamp *coreaudiotypes.AudioTimeStamp, inNumberFrames uint32, inNumberInputBufferLists uint32, inInputBufferLists unsafe.Pointer, inNumberOutputBufferLists uint32, ioOutputBufferLists unsafe.Pointer) (int32, error) {
	if _audioUnitProcessMultiple == nil {
		return 0, symbolCallError("AudioUnitProcessMultiple", "10.7", _audioUnitProcessMultipleErr)
	}
	return _audioUnitProcessMultiple(inUnit, ioActionFlags, inTimeStamp, inNumberFrames, inNumberInputBufferLists, inInputBufferLists, inNumberOutputBufferLists, ioOutputBufferLists), nil
}

// AudioUnitProcessMultiple.
//
// It panics if AudioUnitProcessMultiple is unavailable at run time;
// use [TryAudioUnitProcessMultiple] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitProcessMultiple(_:_:_:_:_:_:_:_:)
func AudioUnitProcessMultiple(inUnit AudioUnit, ioActionFlags *AudioUnitRenderActionFlags, inTimeStamp *coreaudiotypes.AudioTimeStamp, inNumberFrames uint32, inNumberInputBufferLists uint32, inInputBufferLists unsafe.Pointer, inNumberOutputBufferLists uint32, ioOutputBufferLists unsafe.Pointer) int32 {
	result, callErr := TryAudioUnitProcessMultiple(inUnit, ioActionFlags, inTimeStamp, inNumberFrames, inNumberInputBufferLists, inInputBufferLists, inNumberOutputBufferLists, ioOutputBufferLists)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitRemovePropertyListenerWithUserData func(inUnit AudioUnit, inID AudioUnitPropertyID, inProc AudioUnitPropertyListenerProc, inProcUserData unsafe.Pointer) int32
var _audioUnitRemovePropertyListenerWithUserDataErr error

// TryAudioUnitRemovePropertyListenerWithUserData is like [AudioUnitRemovePropertyListenerWithUserData] but returns an error
// instead of panicking if AudioUnitRemovePropertyListenerWithUserData is unavailable at run time.
func TryAudioUnitRemovePropertyListenerWithUserData(inUnit AudioUnit, inID AudioUnitPropertyID, inProc AudioUnitPropertyListenerProc, inProcUserData unsafe.Pointer) (int32, error) {
	if _audioUnitRemovePropertyListenerWithUserData == nil {
		return 0, symbolCallError("AudioUnitRemovePropertyListenerWithUserData", "10.5", _audioUnitRemovePropertyListenerWithUserDataErr)
	}
	return _audioUnitRemovePropertyListenerWithUserData(inUnit, inID, inProc, inProcUserData), nil
}

// AudioUnitRemovePropertyListenerWithUserData unregisters a previously-registered property listener callback function.
//
// It panics if AudioUnitRemovePropertyListenerWithUserData is unavailable at run time;
// use [TryAudioUnitRemovePropertyListenerWithUserData] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitRemovePropertyListenerWithUserData(_:_:_:_:)
func AudioUnitRemovePropertyListenerWithUserData(inUnit AudioUnit, inID AudioUnitPropertyID, inProc AudioUnitPropertyListenerProc, inProcUserData unsafe.Pointer) int32 {
	result, callErr := TryAudioUnitRemovePropertyListenerWithUserData(inUnit, inID, inProc, inProcUserData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitRemoveRenderNotify func(inUnit AudioUnit, inProc AURenderCallback, inProcUserData unsafe.Pointer) int32
var _audioUnitRemoveRenderNotifyErr error

// TryAudioUnitRemoveRenderNotify is like [AudioUnitRemoveRenderNotify] but returns an error
// instead of panicking if AudioUnitRemoveRenderNotify is unavailable at run time.
func TryAudioUnitRemoveRenderNotify(inUnit AudioUnit, inProc AURenderCallback, inProcUserData unsafe.Pointer) (int32, error) {
	if _audioUnitRemoveRenderNotify == nil {
		return 0, symbolCallError("AudioUnitRemoveRenderNotify", "10.2", _audioUnitRemoveRenderNotifyErr)
	}
	return _audioUnitRemoveRenderNotify(inUnit, inProc, inProcUserData), nil
}

// AudioUnitRemoveRenderNotify unregisters a previously-registered render listener callback function.
//
// It panics if AudioUnitRemoveRenderNotify is unavailable at run time;
// use [TryAudioUnitRemoveRenderNotify] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitRemoveRenderNotify(_:_:_:)
func AudioUnitRemoveRenderNotify(inUnit AudioUnit, inProc AURenderCallback, inProcUserData unsafe.Pointer) int32 {
	result, callErr := TryAudioUnitRemoveRenderNotify(inUnit, inProc, inProcUserData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitRender func(inUnit AudioUnit, ioActionFlags *AudioUnitRenderActionFlags, inTimeStamp *coreaudiotypes.AudioTimeStamp, inOutputBusNumber uint32, inNumberFrames uint32, ioData *coreaudiotypes.AudioBufferList) int32
var _audioUnitRenderErr error

// TryAudioUnitRender is like [AudioUnitRender] but returns an error
// instead of panicking if AudioUnitRender is unavailable at run time.
func TryAudioUnitRender(inUnit AudioUnit, ioActionFlags *AudioUnitRenderActionFlags, inTimeStamp *coreaudiotypes.AudioTimeStamp, inOutputBusNumber uint32, inNumberFrames uint32, ioData *coreaudiotypes.AudioBufferList) (int32, error) {
	if _audioUnitRender == nil {
		return 0, symbolCallError("AudioUnitRender", "10.2", _audioUnitRenderErr)
	}
	return _audioUnitRender(inUnit, ioActionFlags, inTimeStamp, inOutputBusNumber, inNumberFrames, ioData), nil
}

// AudioUnitRender initiates a rendering cycle for an audio unit.
//
// It panics if AudioUnitRender is unavailable at run time;
// use [TryAudioUnitRender] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitRender(_:_:_:_:_:_:)
func AudioUnitRender(inUnit AudioUnit, ioActionFlags *AudioUnitRenderActionFlags, inTimeStamp *coreaudiotypes.AudioTimeStamp, inOutputBusNumber uint32, inNumberFrames uint32, ioData *coreaudiotypes.AudioBufferList) int32 {
	result, callErr := TryAudioUnitRender(inUnit, ioActionFlags, inTimeStamp, inOutputBusNumber, inNumberFrames, ioData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitReset func(inUnit AudioUnit, inScope AudioUnitScope, inElement AudioUnitElement) int32
var _audioUnitResetErr error

// TryAudioUnitReset is like [AudioUnitReset] but returns an error
// instead of panicking if AudioUnitReset is unavailable at run time.
func TryAudioUnitReset(inUnit AudioUnit, inScope AudioUnitScope, inElement AudioUnitElement) (int32, error) {
	if _audioUnitReset == nil {
		return 0, symbolCallError("AudioUnitReset", "10.0", _audioUnitResetErr)
	}
	return _audioUnitReset(inUnit, inScope, inElement), nil
}

// AudioUnitReset resets an audio unit’s render state.
//
// It panics if AudioUnitReset is unavailable at run time;
// use [TryAudioUnitReset] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitReset(_:_:_:)
func AudioUnitReset(inUnit AudioUnit, inScope AudioUnitScope, inElement AudioUnitElement) int32 {
	result, callErr := TryAudioUnitReset(inUnit, inScope, inElement)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitScheduleParameters func(inUnit AudioUnit, inParameterEvent *AudioUnitParameterEvent, inNumParamEvents uint32) int32
var _audioUnitScheduleParametersErr error

// TryAudioUnitScheduleParameters is like [AudioUnitScheduleParameters] but returns an error
// instead of panicking if AudioUnitScheduleParameters is unavailable at run time.
func TryAudioUnitScheduleParameters(inUnit AudioUnit, inParameterEvent *AudioUnitParameterEvent, inNumParamEvents uint32) (int32, error) {
	if _audioUnitScheduleParameters == nil {
		return 0, symbolCallError("AudioUnitScheduleParameters", "10.2", _audioUnitScheduleParametersErr)
	}
	return _audioUnitScheduleParameters(inUnit, inParameterEvent, inNumParamEvents), nil
}

// AudioUnitScheduleParameters schedules changes to the value of an audio unit parameter.
//
// It panics if AudioUnitScheduleParameters is unavailable at run time;
// use [TryAudioUnitScheduleParameters] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitScheduleParameters(_:_:_:)
func AudioUnitScheduleParameters(inUnit AudioUnit, inParameterEvent *AudioUnitParameterEvent, inNumParamEvents uint32) int32 {
	result, callErr := TryAudioUnitScheduleParameters(inUnit, inParameterEvent, inNumParamEvents)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitSetParameter func(inUnit AudioUnit, inID AudioUnitParameterID, inScope AudioUnitScope, inElement AudioUnitElement, inValue AudioUnitParameterValue, inBufferOffsetInFrames uint32) int32
var _audioUnitSetParameterErr error

// TryAudioUnitSetParameter is like [AudioUnitSetParameter] but returns an error
// instead of panicking if AudioUnitSetParameter is unavailable at run time.
func TryAudioUnitSetParameter(inUnit AudioUnit, inID AudioUnitParameterID, inScope AudioUnitScope, inElement AudioUnitElement, inValue AudioUnitParameterValue, inBufferOffsetInFrames uint32) (int32, error) {
	if _audioUnitSetParameter == nil {
		return 0, symbolCallError("AudioUnitSetParameter", "10.0", _audioUnitSetParameterErr)
	}
	return _audioUnitSetParameter(inUnit, inID, inScope, inElement, inValue, inBufferOffsetInFrames), nil
}

// AudioUnitSetParameter sets the value of an audio unit parameter.
//
// It panics if AudioUnitSetParameter is unavailable at run time;
// use [TryAudioUnitSetParameter] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitSetParameter(_:_:_:_:_:_:)
func AudioUnitSetParameter(inUnit AudioUnit, inID AudioUnitParameterID, inScope AudioUnitScope, inElement AudioUnitElement, inValue AudioUnitParameterValue, inBufferOffsetInFrames uint32) int32 {
	result, callErr := TryAudioUnitSetParameter(inUnit, inID, inScope, inElement, inValue, inBufferOffsetInFrames)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitSetProperty func(inUnit AudioUnit, inID AudioUnitPropertyID, inScope AudioUnitScope, inElement AudioUnitElement, inData unsafe.Pointer, inDataSize uint32) int32
var _audioUnitSetPropertyErr error

// TryAudioUnitSetProperty is like [AudioUnitSetProperty] but returns an error
// instead of panicking if AudioUnitSetProperty is unavailable at run time.
func TryAudioUnitSetProperty(inUnit AudioUnit, inID AudioUnitPropertyID, inScope AudioUnitScope, inElement AudioUnitElement, inData unsafe.Pointer, inDataSize uint32) (int32, error) {
	if _audioUnitSetProperty == nil {
		return 0, symbolCallError("AudioUnitSetProperty", "10.0", _audioUnitSetPropertyErr)
	}
	return _audioUnitSetProperty(inUnit, inID, inScope, inElement, inData, inDataSize), nil
}

// AudioUnitSetProperty sets the value of an audio unit property.
//
// It panics if AudioUnitSetProperty is unavailable at run time;
// use [TryAudioUnitSetProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitSetProperty(_:_:_:_:_:_:)
func AudioUnitSetProperty(inUnit AudioUnit, inID AudioUnitPropertyID, inScope AudioUnitScope, inElement AudioUnitElement, inData unsafe.Pointer, inDataSize uint32) int32 {
	result, callErr := TryAudioUnitSetProperty(inUnit, inID, inScope, inElement, inData, inDataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioUnitUninitialize func(inUnit AudioUnit) int32
var _audioUnitUninitializeErr error

// TryAudioUnitUninitialize is like [AudioUnitUninitialize] but returns an error
// instead of panicking if AudioUnitUninitialize is unavailable at run time.
func TryAudioUnitUninitialize(inUnit AudioUnit) (int32, error) {
	if _audioUnitUninitialize == nil {
		return 0, symbolCallError("AudioUnitUninitialize", "10.0", _audioUnitUninitializeErr)
	}
	return _audioUnitUninitialize(inUnit), nil
}

// AudioUnitUninitialize uninitializes an audio unit.
//
// It panics if AudioUnitUninitialize is unavailable at run time;
// use [TryAudioUnitUninitialize] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioUnitUninitialize(_:)
func AudioUnitUninitialize(inUnit AudioUnit) int32 {
	result, callErr := TryAudioUnitUninitialize(inUnit)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _audioWorkIntervalCreate func(name string, clock os.Os_clockid_t, attr os.Os_workgroup_attr_t) os.Os_workgroup_interval_t
var _audioWorkIntervalCreateErr error

// TryAudioWorkIntervalCreate is like [AudioWorkIntervalCreate] but returns an error
// instead of panicking if AudioWorkIntervalCreate is unavailable at run time.
func TryAudioWorkIntervalCreate(name string, clock os.Os_clockid_t, attr os.Os_workgroup_attr_t) (os.Os_workgroup_interval_t, error) {
	if _audioWorkIntervalCreate == nil {
		return *new(os.Os_workgroup_interval_t), symbolCallError("AudioWorkIntervalCreate", "11.0", _audioWorkIntervalCreateErr)
	}
	return _audioWorkIntervalCreate(name, clock, attr), nil
}

// AudioWorkIntervalCreate creates a new interval workgroup for managing real-time audio threads.
//
// It panics if AudioWorkIntervalCreate is unavailable at run time;
// use [TryAudioWorkIntervalCreate] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/AudioWorkIntervalCreate
func AudioWorkIntervalCreate(name string, clock os.Os_clockid_t, attr os.Os_workgroup_attr_t) os.Os_workgroup_interval_t {
	result, callErr := TryAudioWorkIntervalCreate(name, clock, attr)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockAddListener func(inCAClock CAClockRef, inListenerProc CAClockListenerProc, inUserData unsafe.Pointer) int32
var _cAClockAddListenerErr error

// TryCAClockAddListener is like [CAClockAddListener] but returns an error
// instead of panicking if CAClockAddListener is unavailable at run time.
func TryCAClockAddListener(inCAClock CAClockRef, inListenerProc CAClockListenerProc, inUserData unsafe.Pointer) (int32, error) {
	if _cAClockAddListener == nil {
		return 0, symbolCallError("CAClockAddListener", "10.4", _cAClockAddListenerErr)
	}
	return _cAClockAddListener(inCAClock, inListenerProc, inUserData), nil
}

// CAClockAddListener.
//
// It panics if CAClockAddListener is unavailable at run time;
// use [TryCAClockAddListener] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockAddListener(_:_:_:)
func CAClockAddListener(inCAClock CAClockRef, inListenerProc CAClockListenerProc, inUserData unsafe.Pointer) int32 {
	result, callErr := TryCAClockAddListener(inCAClock, inListenerProc, inUserData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockArmSymbol uintptr
var _cAClockArmErr error

// TryCAClockArm is like [CAClockArm] but returns an error
// instead of panicking if CAClockArm is unavailable at run time.
func TryCAClockArm(inCAClock CAClockRef) (int32, error) {
	if _cAClockArmSymbol == 0 {
		return 0, symbolCallError("CAClockArm", "10.4", _cAClockArmErr)
	}
	_r1 := appleffi.Call1(_cAClockArmSymbol, uintptr(inCAClock))
	return int32(_r1), nil
}

// CAClockArm.
//
// It panics if CAClockArm is unavailable at run time;
// use [TryCAClockArm] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockArm(_:)
func CAClockArm(inCAClock CAClockRef) int32 {
	result, callErr := TryCAClockArm(inCAClock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockBarBeatTimeToBeatsSymbol uintptr
var _cAClockBarBeatTimeToBeatsErr error

// TryCAClockBarBeatTimeToBeats is like [CAClockBarBeatTimeToBeats] but returns an error
// instead of panicking if CAClockBarBeatTimeToBeats is unavailable at run time.
func TryCAClockBarBeatTimeToBeats(inCAClock CAClockRef, inBarBeatTime *CABarBeatTime, outBeats *CAClockBeats) (int32, error) {
	if _cAClockBarBeatTimeToBeatsSymbol == 0 {
		return 0, symbolCallError("CAClockBarBeatTimeToBeats", "10.4", _cAClockBarBeatTimeToBeatsErr)
	}
	_r1 := appleffi.Call3(_cAClockBarBeatTimeToBeatsSymbol, uintptr(inCAClock), uintptr(unsafe.Pointer(inBarBeatTime)), uintptr(unsafe.Pointer(outBeats)))
	return int32(_r1), nil
}

// CAClockBarBeatTimeToBeats.
//
// It panics if CAClockBarBeatTimeToBeats is unavailable at run time;
// use [TryCAClockBarBeatTimeToBeats] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockBarBeatTimeToBeats(_:_:_:)
func CAClockBarBeatTimeToBeats(inCAClock CAClockRef, inBarBeatTime *CABarBeatTime, outBeats *CAClockBeats) int32 {
	result, callErr := TryCAClockBarBeatTimeToBeats(inCAClock, inBarBeatTime, outBeats)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockBeatsToBarBeatTimeSymbol uintptr
var _cAClockBeatsToBarBeatTimeErr error

// TryCAClockBeatsToBarBeatTime is like [CAClockBeatsToBarBeatTime] but returns an error
// instead of panicking if CAClockBeatsToBarBeatTime is unavailable at run time.
func TryCAClockBeatsToBarBeatTime(inCAClock CAClockRef, inBeats CAClockBeats, inSubbeatDivisor uint16, outBarBeatTime *CABarBeatTime) (int32, error) {
	if _cAClockBeatsToBarBeatTimeSymbol == 0 {
		return 0, symbolCallError("CAClockBeatsToBarBeatTime", "10.4", _cAClockBeatsToBarBeatTimeErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if outBarBeatTime != nil {
		_pinner.Pin(outBarBeatTime)
	}
	_args[0] = uintptr(inCAClock)
	_args[1] = uintptr(math.Float64bits(float64(inBeats)))
	_args[2] = uintptr(inSubbeatDivisor)
	_args[3] = uintptr(unsafe.Pointer(outBarBeatTime))
	_r1, _, _ := appleffi.Call(_cAClockBeatsToBarBeatTimeSymbol, 4, &_args, 0x2)
	return int32(_r1), nil
}

// CAClockBeatsToBarBeatTime.
//
// It panics if CAClockBeatsToBarBeatTime is unavailable at run time;
// use [TryCAClockBeatsToBarBeatTime] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockBeatsToBarBeatTime(_:_:_:_:)
func CAClockBeatsToBarBeatTime(inCAClock CAClockRef, inBeats CAClockBeats, inSubbeatDivisor uint16, outBarBeatTime *CABarBeatTime) int32 {
	result, callErr := TryCAClockBeatsToBarBeatTime(inCAClock, inBeats, inSubbeatDivisor, outBarBeatTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockDisarmSymbol uintptr
var _cAClockDisarmErr error

// TryCAClockDisarm is like [CAClockDisarm] but returns an error
// instead of panicking if CAClockDisarm is unavailable at run time.
func TryCAClockDisarm(inCAClock CAClockRef) (int32, error) {
	if _cAClockDisarmSymbol == 0 {
		return 0, symbolCallError("CAClockDisarm", "10.4", _cAClockDisarmErr)
	}
	_r1 := appleffi.Call1(_cAClockDisarmSymbol, uintptr(inCAClock))
	return int32(_r1), nil
}

// CAClockDisarm.
//
// It panics if CAClockDisarm is unavailable at run time;
// use [TryCAClockDisarm] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockDisarm(_:)
func CAClockDisarm(inCAClock CAClockRef) int32 {
	result, callErr := TryCAClockDisarm(inCAClock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockDisposeSymbol uintptr
var _cAClockDisposeErr error

// TryCAClockDispose is like [CAClockDispose] but returns an error
// instead of panicking if CAClockDispose is unavailable at run time.
func TryCAClockDispose(inCAClock CAClockRef) (int32, error) {
	if _cAClockDisposeSymbol == 0 {
		return 0, symbolCallError("CAClockDispose", "10.4", _cAClockDisposeErr)
	}
	_r1 := appleffi.Call1(_cAClockDisposeSymbol, uintptr(inCAClock))
	return int32(_r1), nil
}

// CAClockDispose.
//
// It panics if CAClockDispose is unavailable at run time;
// use [TryCAClockDispose] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockDispose(_:)
func CAClockDispose(inCAClock CAClockRef) int32 {
	result, callErr := TryCAClockDispose(inCAClock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockGetCurrentTempoSymbol uintptr
var _cAClockGetCurrentTempoErr error

// TryCAClockGetCurrentTempo is like [CAClockGetCurrentTempo] but returns an error
// instead of panicking if CAClockGetCurrentTempo is unavailable at run time.
func TryCAClockGetCurrentTempo(inCAClock CAClockRef, outTempo *CAClockTempo, outTimestamp *CAClockTime) (int32, error) {
	if _cAClockGetCurrentTempoSymbol == 0 {
		return 0, symbolCallError("CAClockGetCurrentTempo", "10.4", _cAClockGetCurrentTempoErr)
	}
	_r1 := appleffi.Call3(_cAClockGetCurrentTempoSymbol, uintptr(inCAClock), uintptr(unsafe.Pointer(outTempo)), uintptr(unsafe.Pointer(outTimestamp)))
	return int32(_r1), nil
}

// CAClockGetCurrentTempo.
//
// It panics if CAClockGetCurrentTempo is unavailable at run time;
// use [TryCAClockGetCurrentTempo] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockGetCurrentTempo(_:_:_:)
func CAClockGetCurrentTempo(inCAClock CAClockRef, outTempo *CAClockTempo, outTimestamp *CAClockTime) int32 {
	result, callErr := TryCAClockGetCurrentTempo(inCAClock, outTempo, outTimestamp)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockGetCurrentTimeSymbol uintptr
var _cAClockGetCurrentTimeErr error

// TryCAClockGetCurrentTime is like [CAClockGetCurrentTime] but returns an error
// instead of panicking if CAClockGetCurrentTime is unavailable at run time.
func TryCAClockGetCurrentTime(inCAClock CAClockRef, inTimeFormat CAClockTimeFormat, outTime *CAClockTime) (int32, error) {
	if _cAClockGetCurrentTimeSymbol == 0 {
		return 0, symbolCallError("CAClockGetCurrentTime", "10.4", _cAClockGetCurrentTimeErr)
	}
	_r1 := appleffi.Call3(_cAClockGetCurrentTimeSymbol, uintptr(inCAClock), uintptr(inTimeFormat), uintptr(unsafe.Pointer(outTime)))
	return int32(_r1), nil
}

// CAClockGetCurrentTime.
//
// It panics if CAClockGetCurrentTime is unavailable at run time;
// use [TryCAClockGetCurrentTime] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockGetCurrentTime(_:_:_:)
func CAClockGetCurrentTime(inCAClock CAClockRef, inTimeFormat CAClockTimeFormat, outTime *CAClockTime) int32 {
	result, callErr := TryCAClockGetCurrentTime(inCAClock, inTimeFormat, outTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockGetPlayRateSymbol uintptr
var _cAClockGetPlayRateErr error

// TryCAClockGetPlayRate is like [CAClockGetPlayRate] but returns an error
// instead of panicking if CAClockGetPlayRate is unavailable at run time.
func TryCAClockGetPlayRate(inCAClock CAClockRef, outPlayRate *float64) (int32, error) {
	if _cAClockGetPlayRateSymbol == 0 {
		return 0, symbolCallError("CAClockGetPlayRate", "10.4", _cAClockGetPlayRateErr)
	}
	_r1 := appleffi.Call2(_cAClockGetPlayRateSymbol, uintptr(inCAClock), uintptr(unsafe.Pointer(outPlayRate)))
	return int32(_r1), nil
}

// CAClockGetPlayRate.
//
// It panics if CAClockGetPlayRate is unavailable at run time;
// use [TryCAClockGetPlayRate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockGetPlayRate(_:_:)
func CAClockGetPlayRate(inCAClock CAClockRef, outPlayRate *float64) int32 {
	result, callErr := TryCAClockGetPlayRate(inCAClock, outPlayRate)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockGetPropertySymbol uintptr
var _cAClockGetPropertyErr error

// TryCAClockGetProperty is like [CAClockGetProperty] but returns an error
// instead of panicking if CAClockGetProperty is unavailable at run time.
func TryCAClockGetProperty(inCAClock CAClockRef, inPropertyID CAClockPropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _cAClockGetPropertySymbol == 0 {
		return 0, symbolCallError("CAClockGetProperty", "10.4", _cAClockGetPropertyErr)
	}
	_r1 := appleffi.Call4(_cAClockGetPropertySymbol, uintptr(inCAClock), uintptr(inPropertyID), uintptr(unsafe.Pointer(ioPropertyDataSize)), uintptr(outPropertyData))
	return int32(_r1), nil
}

// CAClockGetProperty.
//
// It panics if CAClockGetProperty is unavailable at run time;
// use [TryCAClockGetProperty] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockGetProperty(_:_:_:_:)
func CAClockGetProperty(inCAClock CAClockRef, inPropertyID CAClockPropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32 {
	result, callErr := TryCAClockGetProperty(inCAClock, inPropertyID, ioPropertyDataSize, outPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockGetPropertyInfoSymbol uintptr
var _cAClockGetPropertyInfoErr error

// TryCAClockGetPropertyInfo is like [CAClockGetPropertyInfo] but returns an error
// instead of panicking if CAClockGetPropertyInfo is unavailable at run time.
func TryCAClockGetPropertyInfo(inCAClock CAClockRef, inPropertyID CAClockPropertyID, outSize *uint32, outWritable *bool) (int32, error) {
	if _cAClockGetPropertyInfoSymbol == 0 {
		return 0, symbolCallError("CAClockGetPropertyInfo", "10.4", _cAClockGetPropertyInfoErr)
	}
	_r1 := appleffi.Call4(_cAClockGetPropertyInfoSymbol, uintptr(inCAClock), uintptr(inPropertyID), uintptr(unsafe.Pointer(outSize)), uintptr(unsafe.Pointer(outWritable)))
	return int32(_r1), nil
}

// CAClockGetPropertyInfo.
//
// It panics if CAClockGetPropertyInfo is unavailable at run time;
// use [TryCAClockGetPropertyInfo] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockGetPropertyInfo(_:_:_:_:)
func CAClockGetPropertyInfo(inCAClock CAClockRef, inPropertyID CAClockPropertyID, outSize *uint32, outWritable *bool) int32 {
	result, callErr := TryCAClockGetPropertyInfo(inCAClock, inPropertyID, outSize, outWritable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockGetStartTimeSymbol uintptr
var _cAClockGetStartTimeErr error

// TryCAClockGetStartTime is like [CAClockGetStartTime] but returns an error
// instead of panicking if CAClockGetStartTime is unavailable at run time.
func TryCAClockGetStartTime(inCAClock CAClockRef, inTimeFormat CAClockTimeFormat, outTime *CAClockTime) (int32, error) {
	if _cAClockGetStartTimeSymbol == 0 {
		return 0, symbolCallError("CAClockGetStartTime", "10.4", _cAClockGetStartTimeErr)
	}
	_r1 := appleffi.Call3(_cAClockGetStartTimeSymbol, uintptr(inCAClock), uintptr(inTimeFormat), uintptr(unsafe.Pointer(outTime)))
	return int32(_r1), nil
}

// CAClockGetStartTime.
//
// It panics if CAClockGetStartTime is unavailable at run time;
// use [TryCAClockGetStartTime] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockGetStartTime(_:_:_:)
func CAClockGetStartTime(inCAClock CAClockRef, inTimeFormat CAClockTimeFormat, outTime *CAClockTime) int32 {
	result, callErr := TryCAClockGetStartTime(inCAClock, inTimeFormat, outTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockNewSymbol uintptr
var _cAClockNewErr error

// TryCAClockNew is like [CAClockNew] but returns an error
// instead of panicking if CAClockNew is unavailable at run time.
func TryCAClockNew(inReservedFlags uint32, outCAClock *CAClockRef) (int32, error) {
	if _cAClockNewSymbol == 0 {
		return 0, symbolCallError("CAClockNew", "10.4", _cAClockNewErr)
	}
	_r1 := appleffi.Call2(_cAClockNewSymbol, uintptr(inReservedFlags), uintptr(unsafe.Pointer(outCAClock)))
	return int32(_r1), nil
}

// CAClockNew.
//
// It panics if CAClockNew is unavailable at run time;
// use [TryCAClockNew] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockNew(_:_:)
func CAClockNew(inReservedFlags uint32, outCAClock *CAClockRef) int32 {
	result, callErr := TryCAClockNew(inReservedFlags, outCAClock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockParseMIDISymbol uintptr
var _cAClockParseMIDIErr error

// TryCAClockParseMIDI is like [CAClockParseMIDI] but returns an error
// instead of panicking if CAClockParseMIDI is unavailable at run time.
func TryCAClockParseMIDI(inCAClock CAClockRef, inMIDIPacketList uintptr) (int32, error) {
	if _cAClockParseMIDISymbol == 0 {
		return 0, symbolCallError("CAClockParseMIDI", "10.5", _cAClockParseMIDIErr)
	}
	_r1 := appleffi.Call2(_cAClockParseMIDISymbol, uintptr(inCAClock), inMIDIPacketList)
	return int32(_r1), nil
}

// CAClockParseMIDI.
//
// It panics if CAClockParseMIDI is unavailable at run time;
// use [TryCAClockParseMIDI] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockParseMIDI(_:_:)
func CAClockParseMIDI(inCAClock CAClockRef, inMIDIPacketList uintptr) int32 {
	result, callErr := TryCAClockParseMIDI(inCAClock, inMIDIPacketList)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockRemoveListener func(inCAClock CAClockRef, inListenerProc CAClockListenerProc, inUserData unsafe.Pointer) int32
var _cAClockRemoveListenerErr error

// TryCAClockRemoveListener is like [CAClockRemoveListener] but returns an error
// instead of panicking if CAClockRemoveListener is unavailable at run time.
func TryCAClockRemoveListener(inCAClock CAClockRef, inListenerProc CAClockListenerProc, inUserData unsafe.Pointer) (int32, error) {
	if _cAClockRemoveListener == nil {
		return 0, symbolCallError("CAClockRemoveListener", "10.4", _cAClockRemoveListenerErr)
	}
	return _cAClockRemoveListener(inCAClock, inListenerProc, inUserData), nil
}

// CAClockRemoveListener.
//
// It panics if CAClockRemoveListener is unavailable at run time;
// use [TryCAClockRemoveListener] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockRemoveListener(_:_:_:)
func CAClockRemoveListener(inCAClock CAClockRef, inListenerProc CAClockListenerProc, inUserData unsafe.Pointer) int32 {
	result, callErr := TryCAClockRemoveListener(inCAClock, inListenerProc, inUserData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockSMPTETimeToSecondsSymbol uintptr
var _cAClockSMPTETimeToSecondsErr error

// TryCAClockSMPTETimeToSeconds is like [CAClockSMPTETimeToSeconds] but returns an error
// instead of panicking if CAClockSMPTETimeToSeconds is unavailable at run time.
func TryCAClockSMPTETimeToSeconds(inCAClock CAClockRef, inSMPTETime *coreaudiotypes.SMPTETime, outSeconds *CAClockSeconds) (int32, error) {
	if _cAClockSMPTETimeToSecondsSymbol == 0 {
		return 0, symbolCallError("CAClockSMPTETimeToSeconds", "10.4", _cAClockSMPTETimeToSecondsErr)
	}
	_r1 := appleffi.Call3(_cAClockSMPTETimeToSecondsSymbol, uintptr(inCAClock), uintptr(unsafe.Pointer(inSMPTETime)), uintptr(unsafe.Pointer(outSeconds)))
	return int32(_r1), nil
}

// CAClockSMPTETimeToSeconds.
//
// It panics if CAClockSMPTETimeToSeconds is unavailable at run time;
// use [TryCAClockSMPTETimeToSeconds] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockSMPTETimeToSeconds(_:_:_:)
func CAClockSMPTETimeToSeconds(inCAClock CAClockRef, inSMPTETime *coreaudiotypes.SMPTETime, outSeconds *CAClockSeconds) int32 {
	result, callErr := TryCAClockSMPTETimeToSeconds(inCAClock, inSMPTETime, outSeconds)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockSecondsToSMPTETimeSymbol uintptr
var _cAClockSecondsToSMPTETimeErr error

// TryCAClockSecondsToSMPTETime is like [CAClockSecondsToSMPTETime] but returns an error
// instead of panicking if CAClockSecondsToSMPTETime is unavailable at run time.
func TryCAClockSecondsToSMPTETime(inCAClock CAClockRef, inSeconds CAClockSeconds, inSubframeDivisor uint16, outSMPTETime *coreaudiotypes.SMPTETime) (int32, error) {
	if _cAClockSecondsToSMPTETimeSymbol == 0 {
		return 0, symbolCallError("CAClockSecondsToSMPTETime", "10.4", _cAClockSecondsToSMPTETimeErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if outSMPTETime != nil {
		_pinner.Pin(outSMPTETime)
	}
	_args[0] = uintptr(inCAClock)
	_args[1] = uintptr(math.Float64bits(float64(inSeconds)))
	_args[2] = uintptr(inSubframeDivisor)
	_args[3] = uintptr(unsafe.Pointer(outSMPTETime))
	_r1, _, _ := appleffi.Call(_cAClockSecondsToSMPTETimeSymbol, 4, &_args, 0x2)
	return int32(_r1), nil
}

// CAClockSecondsToSMPTETime.
//
// It panics if CAClockSecondsToSMPTETime is unavailable at run time;
// use [TryCAClockSecondsToSMPTETime] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockSecondsToSMPTETime(_:_:_:_:)
func CAClockSecondsToSMPTETime(inCAClock CAClockRef, inSeconds CAClockSeconds, inSubframeDivisor uint16, outSMPTETime *coreaudiotypes.SMPTETime) int32 {
	result, callErr := TryCAClockSecondsToSMPTETime(inCAClock, inSeconds, inSubframeDivisor, outSMPTETime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockSetCurrentTempoSymbol uintptr
var _cAClockSetCurrentTempoErr error

// TryCAClockSetCurrentTempo is like [CAClockSetCurrentTempo] but returns an error
// instead of panicking if CAClockSetCurrentTempo is unavailable at run time.
func TryCAClockSetCurrentTempo(inCAClock CAClockRef, inTempo CAClockTempo, inTimestamp *CAClockTime) (int32, error) {
	if _cAClockSetCurrentTempoSymbol == 0 {
		return 0, symbolCallError("CAClockSetCurrentTempo", "10.4", _cAClockSetCurrentTempoErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if inTimestamp != nil {
		_pinner.Pin(inTimestamp)
	}
	_args[0] = uintptr(inCAClock)
	_args[1] = uintptr(math.Float64bits(float64(inTempo)))
	_args[2] = uintptr(unsafe.Pointer(inTimestamp))
	_r1, _, _ := appleffi.Call(_cAClockSetCurrentTempoSymbol, 3, &_args, 0x2)
	return int32(_r1), nil
}

// CAClockSetCurrentTempo.
//
// It panics if CAClockSetCurrentTempo is unavailable at run time;
// use [TryCAClockSetCurrentTempo] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockSetCurrentTempo(_:_:_:)
func CAClockSetCurrentTempo(inCAClock CAClockRef, inTempo CAClockTempo, inTimestamp *CAClockTime) int32 {
	result, callErr := TryCAClockSetCurrentTempo(inCAClock, inTempo, inTimestamp)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockSetCurrentTimeSymbol uintptr
var _cAClockSetCurrentTimeErr error

// TryCAClockSetCurrentTime is like [CAClockSetCurrentTime] but returns an error
// instead of panicking if CAClockSetCurrentTime is unavailable at run time.
func TryCAClockSetCurrentTime(inCAClock CAClockRef, inTime *CAClockTime) (int32, error) {
	if _cAClockSetCurrentTimeSymbol == 0 {
		return 0, symbolCallError("CAClockSetCurrentTime", "10.4", _cAClockSetCurrentTimeErr)
	}
	_r1 := appleffi.Call2(_cAClockSetCurrentTimeSymbol, uintptr(inCAClock), uintptr(unsafe.Pointer(inTime)))
	return int32(_r1), nil
}

// CAClockSetCurrentTime.
//
// It panics if CAClockSetCurrentTime is unavailable at run time;
// use [TryCAClockSetCurrentTime] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockSetCurrentTime(_:_:)
func CAClockSetCurrentTime(inCAClock CAClockRef, inTime *CAClockTime) int32 {
	result, callErr := TryCAClockSetCurrentTime(inCAClock, inTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockSetPlayRateSymbol uintptr
var _cAClockSetPlayRateErr error

// TryCAClockSetPlayRate is like [CAClockSetPlayRate] but returns an error
// instead of panicking if CAClockSetPlayRate is unavailable at run time.
func TryCAClockSetPlayRate(inCAClock CAClockRef, inPlayRate float64) (int32, error) {
	if _cAClockSetPlayRateSymbol == 0 {
		return 0, symbolCallError("CAClockSetPlayRate", "10.4", _cAClockSetPlayRateErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(inCAClock)
	_args[1] = uintptr(math.Float64bits(inPlayRate))
	_r1, _, _ := appleffi.Call(_cAClockSetPlayRateSymbol, 2, &_args, 0x2)
	return int32(_r1), nil
}

// CAClockSetPlayRate.
//
// It panics if CAClockSetPlayRate is unavailable at run time;
// use [TryCAClockSetPlayRate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockSetPlayRate(_:_:)
func CAClockSetPlayRate(inCAClock CAClockRef, inPlayRate float64) int32 {
	result, callErr := TryCAClockSetPlayRate(inCAClock, inPlayRate)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockSetPropertySymbol uintptr
var _cAClockSetPropertyErr error

// TryCAClockSetProperty is like [CAClockSetProperty] but returns an error
// instead of panicking if CAClockSetProperty is unavailable at run time.
func TryCAClockSetProperty(inCAClock CAClockRef, inPropertyID CAClockPropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _cAClockSetPropertySymbol == 0 {
		return 0, symbolCallError("CAClockSetProperty", "10.4", _cAClockSetPropertyErr)
	}
	_r1 := appleffi.Call4(_cAClockSetPropertySymbol, uintptr(inCAClock), uintptr(inPropertyID), uintptr(inPropertyDataSize), uintptr(inPropertyData))
	return int32(_r1), nil
}

// CAClockSetProperty.
//
// It panics if CAClockSetProperty is unavailable at run time;
// use [TryCAClockSetProperty] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockSetProperty(_:_:_:_:)
func CAClockSetProperty(inCAClock CAClockRef, inPropertyID CAClockPropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) int32 {
	result, callErr := TryCAClockSetProperty(inCAClock, inPropertyID, inPropertyDataSize, inPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockStartSymbol uintptr
var _cAClockStartErr error

// TryCAClockStart is like [CAClockStart] but returns an error
// instead of panicking if CAClockStart is unavailable at run time.
func TryCAClockStart(inCAClock CAClockRef) (int32, error) {
	if _cAClockStartSymbol == 0 {
		return 0, symbolCallError("CAClockStart", "10.4", _cAClockStartErr)
	}
	_r1 := appleffi.Call1(_cAClockStartSymbol, uintptr(inCAClock))
	return int32(_r1), nil
}

// CAClockStart.
//
// It panics if CAClockStart is unavailable at run time;
// use [TryCAClockStart] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockStart(_:)
func CAClockStart(inCAClock CAClockRef) int32 {
	result, callErr := TryCAClockStart(inCAClock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockStopSymbol uintptr
var _cAClockStopErr error

// TryCAClockStop is like [CAClockStop] but returns an error
// instead of panicking if CAClockStop is unavailable at run time.
func TryCAClockStop(inCAClock CAClockRef) (int32, error) {
	if _cAClockStopSymbol == 0 {
		return 0, symbolCallError("CAClockStop", "10.4", _cAClockStopErr)
	}
	_r1 := appleffi.Call1(_cAClockStopSymbol, uintptr(inCAClock))
	return int32(_r1), nil
}

// CAClockStop.
//
// It panics if CAClockStop is unavailable at run time;
// use [TryCAClockStop] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockStop(_:)
func CAClockStop(inCAClock CAClockRef) int32 {
	result, callErr := TryCAClockStop(inCAClock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAClockTranslateTimeSymbol uintptr
var _cAClockTranslateTimeErr error

// TryCAClockTranslateTime is like [CAClockTranslateTime] but returns an error
// instead of panicking if CAClockTranslateTime is unavailable at run time.
func TryCAClockTranslateTime(inCAClock CAClockRef, inTime *CAClockTime, inOutputTimeFormat CAClockTimeFormat, outTime *CAClockTime) (int32, error) {
	if _cAClockTranslateTimeSymbol == 0 {
		return 0, symbolCallError("CAClockTranslateTime", "10.4", _cAClockTranslateTimeErr)
	}
	_r1 := appleffi.Call4(_cAClockTranslateTimeSymbol, uintptr(inCAClock), uintptr(unsafe.Pointer(inTime)), uintptr(inOutputTimeFormat), uintptr(unsafe.Pointer(outTime)))
	return int32(_r1), nil
}

// CAClockTranslateTime.
//
// It panics if CAClockTranslateTime is unavailable at run time;
// use [TryCAClockTranslateTime] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAClockTranslateTime(_:_:_:_:)
func CAClockTranslateTime(inCAClock CAClockRef, inTime *CAClockTime, inOutputTimeFormat CAClockTimeFormat, outTime *CAClockTime) int32 {
	result, callErr := TryCAClockTranslateTime(inCAClock, inTime, inOutputTimeFormat, outTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAShowSymbol uintptr
var _cAShowErr error

// TryCAShow is like [CAShow] but returns an error
// instead of panicking if CAShow is unavailable at run time.
func TryCAShow(inObject unsafe.Pointer) error {
	if _cAShowSymbol == 0 {
		return symbolCallError("CAShow", "10.2", _cAShowErr)
	}
	appleffi.Call1(_cAShowSymbol, uintptr(inObject))
	return nil
}

// CAShow prints the internal state of an object to `stdio`.
//
// It panics if CAShow is unavailable at run time;
// use [TryCAShow] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAShow(_:)
func CAShow(inObject unsafe.Pointer) {
	if callErr := TryCAShow(inObject); callErr != nil {
		panic(callErr)
	}
}

var _cAShowFileSymbol uintptr
var _cAShowFileErr error

// TryCAShowFile is like [CAShowFile] but returns an error
// instead of panicking if CAShowFile is unavailable at run time.
func TryCAShowFile(inObject unsafe.Pointer, inFile unsafe.Pointer) error {
	if _cAShowFileSymbol == 0 {
		return symbolCallError("CAShowFile", "10.2", _cAShowFileErr)
	}
	appleffi.Call2(_cAShowFileSymbol, uintptr(inObject), uintptr(inFile))
	return nil
}

// CAShowFile prints the internal state of an object to a file.
//
// It panics if CAShowFile is unavailable at run time;
// use [TryCAShowFile] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CAShowFile(_:_:)
func CAShowFile(inObject unsafe.Pointer, inFile unsafe.Pointer) {
	if callErr := TryCAShowFile(inObject, inFile); callErr != nil {
		panic(callErr)
	}
}

var _copyInstrumentInfoFromSoundBankSymbol uintptr
var _copyInstrumentInfoFromSoundBankErr error

// TryCopyInstrumentInfoFromSoundBank is like [CopyInstrumentInfoFromSoundBank] but returns an error
// instead of panicking if CopyInstrumentInfoFromSoundBank is unavailable at run time.
func TryCopyInstrumentInfoFromSoundBank(inURL corefoundation.CFURLRef, outInstrumentInfo *corefoundation.CFArrayRef) (int32, error) {
	if _copyInstrumentInfoFromSoundBankSymbol == 0 {
		return 0, symbolCallError("CopyInstrumentInfoFromSoundBank", "10.8", _copyInstrumentInfoFromSoundBankErr)
	}
	_r1 := appleffi.Call2(_copyInstrumentInfoFromSoundBankSymbol, uintptr(inURL), uintptr(unsafe.Pointer(outInstrumentInfo)))
	return int32(_r1), nil
}

// CopyInstrumentInfoFromSoundBank.
//
// It panics if CopyInstrumentInfoFromSoundBank is unavailable at run time;
// use [TryCopyInstrumentInfoFromSoundBank] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CopyInstrumentInfoFromSoundBank(_:_:)
func CopyInstrumentInfoFromSoundBank(inURL corefoundation.CFURLRef, outInstrumentInfo *corefoundation.CFArrayRef) int32 {
	result, callErr := TryCopyInstrumentInfoFromSoundBank(inURL, outInstrumentInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _copyNameFromSoundBankSymbol uintptr
var _copyNameFromSoundBankErr error

// TryCopyNameFromSoundBank is like [CopyNameFromSoundBank] but returns an error
// instead of panicking if CopyNameFromSoundBank is unavailable at run time.
func TryCopyNameFromSoundBank(inURL corefoundation.CFURLRef, outName *corefoundation.CFStringRef) (int32, error) {
	if _copyNameFromSoundBankSymbol == 0 {
		return 0, symbolCallError("CopyNameFromSoundBank", "10.5", _copyNameFromSoundBankErr)
	}
	_r1 := appleffi.Call2(_copyNameFromSoundBankSymbol, uintptr(inURL), uintptr(unsafe.Pointer(outName)))
	return int32(_r1), nil
}

// CopyNameFromSoundBank copies the name of a sound bank from a sound bank file at a specified URL.
//
// It panics if CopyNameFromSoundBank is unavailable at run time;
// use [TryCopyNameFromSoundBank] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/CopyNameFromSoundBank(_:_:)
func CopyNameFromSoundBank(inURL corefoundation.CFURLRef, outName *corefoundation.CFStringRef) int32 {
	result, callErr := TryCopyNameFromSoundBank(inURL, outName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _disposeAUGraphSymbol uintptr
var _disposeAUGraphErr error

// TryDisposeAUGraph is like [DisposeAUGraph] but returns an error
// instead of panicking if DisposeAUGraph is unavailable at run time.
func TryDisposeAUGraph(inGraph AUGraph) (int32, error) {
	if _disposeAUGraphSymbol == 0 {
		return 0, symbolCallError("DisposeAUGraph", "10.0", _disposeAUGraphErr)
	}
	_r1 := appleffi.Call1(_disposeAUGraphSymbol, uintptr(inGraph))
	return int32(_r1), nil
}

// DisposeAUGraph disposes of an audio processing graph.
//
// It panics if DisposeAUGraph is unavailable at run time;
// use [TryDisposeAUGraph] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 27.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/DisposeAUGraph(_:)
func DisposeAUGraph(inGraph AUGraph) int32 {
	result, callErr := TryDisposeAUGraph(inGraph)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _disposeMusicEventIteratorSymbol uintptr
var _disposeMusicEventIteratorErr error

// TryDisposeMusicEventIterator is like [DisposeMusicEventIterator] but returns an error
// instead of panicking if DisposeMusicEventIterator is unavailable at run time.
func TryDisposeMusicEventIterator(inIterator MusicEventIterator) (int32, error) {
	if _disposeMusicEventIteratorSymbol == 0 {
		return 0, symbolCallError("DisposeMusicEventIterator", "10.0", _disposeMusicEventIteratorErr)
	}
	_r1 := appleffi.Call1(_disposeMusicEventIteratorSymbol, uintptr(inIterator))
	return int32(_r1), nil
}

// DisposeMusicEventIterator disposes of a music event iterator.
//
// It panics if DisposeMusicEventIterator is unavailable at run time;
// use [TryDisposeMusicEventIterator] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/DisposeMusicEventIterator(_:)
func DisposeMusicEventIterator(inIterator MusicEventIterator) int32 {
	result, callErr := TryDisposeMusicEventIterator(inIterator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _disposeMusicPlayerSymbol uintptr
var _disposeMusicPlayerErr error

// TryDisposeMusicPlayer is like [DisposeMusicPlayer] but returns an error
// instead of panicking if DisposeMusicPlayer is unavailable at run time.
func TryDisposeMusicPlayer(inPlayer MusicPlayer) (int32, error) {
	if _disposeMusicPlayerSymbol == 0 {
		return 0, symbolCallError("DisposeMusicPlayer", "10.0", _disposeMusicPlayerErr)
	}
	_r1 := appleffi.Call1(_disposeMusicPlayerSymbol, uintptr(inPlayer))
	return int32(_r1), nil
}

// DisposeMusicPlayer disposes of a music player.
//
// It panics if DisposeMusicPlayer is unavailable at run time;
// use [TryDisposeMusicPlayer] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/DisposeMusicPlayer(_:)
func DisposeMusicPlayer(inPlayer MusicPlayer) int32 {
	result, callErr := TryDisposeMusicPlayer(inPlayer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _disposeMusicSequenceSymbol uintptr
var _disposeMusicSequenceErr error

// TryDisposeMusicSequence is like [DisposeMusicSequence] but returns an error
// instead of panicking if DisposeMusicSequence is unavailable at run time.
func TryDisposeMusicSequence(inSequence MusicSequence) (int32, error) {
	if _disposeMusicSequenceSymbol == 0 {
		return 0, symbolCallError("DisposeMusicSequence", "10.0", _disposeMusicSequenceErr)
	}
	_r1 := appleffi.Call1(_disposeMusicSequenceSymbol, uintptr(inSequence))
	return int32(_r1), nil
}

// DisposeMusicSequence disposes of a music sequence.
//
// It panics if DisposeMusicSequence is unavailable at run time;
// use [TryDisposeMusicSequence] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/DisposeMusicSequence(_:)
func DisposeMusicSequence(inSequence MusicSequence) int32 {
	result, callErr := TryDisposeMusicSequence(inSequence)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _extAudioFileCreateNewSymbol uintptr
var _extAudioFileCreateNewErr error

// TryExtAudioFileCreateNew is like [ExtAudioFileCreateNew] but returns an error
// instead of panicking if ExtAudioFileCreateNew is unavailable at run time.
func TryExtAudioFileCreateNew(inParentDir uintptr, inFileName corefoundation.CFStringRef, inFileType AudioFileTypeID, inStreamDesc *coreaudiotypes.AudioStreamBasicDescription, inChannelLayout *coreaudiotypes.AudioChannelLayout, outExtAudioFile *ExtAudioFileRef) (int32, error) {
	if _extAudioFileCreateNewSymbol == 0 {
		return 0, symbolCallError("ExtAudioFileCreateNew", "10.4", _extAudioFileCreateNewErr)
	}
	_r1 := appleffi.Call6(_extAudioFileCreateNewSymbol, inParentDir, uintptr(inFileName), uintptr(inFileType), uintptr(unsafe.Pointer(inStreamDesc)), uintptr(unsafe.Pointer(inChannelLayout)), uintptr(unsafe.Pointer(outExtAudioFile)))
	return int32(_r1), nil
}

// ExtAudioFileCreateNew deprecated.
//
// It panics if ExtAudioFileCreateNew is unavailable at run time;
// use [TryExtAudioFileCreateNew] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/ExtAudioFileCreateNew
func ExtAudioFileCreateNew(inParentDir uintptr, inFileName corefoundation.CFStringRef, inFileType AudioFileTypeID, inStreamDesc *coreaudiotypes.AudioStreamBasicDescription, inChannelLayout *coreaudiotypes.AudioChannelLayout, outExtAudioFile *ExtAudioFileRef) int32 {
	result, callErr := TryExtAudioFileCreateNew(inParentDir, inFileName, inFileType, inStreamDesc, inChannelLayout, outExtAudioFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _extAudioFileCreateWithURLSymbol uintptr
var _extAudioFileCreateWithURLErr error

// TryExtAudioFileCreateWithURL is like [ExtAudioFileCreateWithURL] but returns an error
// instead of panicking if ExtAudioFileCreateWithURL is unavailable at run time.
func TryExtAudioFileCreateWithURL(inURL corefoundation.CFURLRef, inFileType AudioFileTypeID, inStreamDesc *coreaudiotypes.AudioStreamBasicDescription, inChannelLayout *coreaudiotypes.AudioChannelLayout, inFlags uint32, outExtAudioFile *ExtAudioFileRef) (int32, error) {
	if _extAudioFileCreateWithURLSymbol == 0 {
		return 0, symbolCallError("ExtAudioFileCreateWithURL", "10.5", _extAudioFileCreateWithURLErr)
	}
	_r1 := appleffi.Call6(_extAudioFileCreateWithURLSymbol, uintptr(inURL), uintptr(inFileType), uintptr(unsafe.Pointer(inStreamDesc)), uintptr(unsafe.Pointer(inChannelLayout)), uintptr(inFlags), uintptr(unsafe.Pointer(outExtAudioFile)))
	return int32(_r1), nil
}

// ExtAudioFileCreateWithURL creates a new audio file and associates it with a new extended audio file object.
//
// It panics if ExtAudioFileCreateWithURL is unavailable at run time;
// use [TryExtAudioFileCreateWithURL] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/ExtAudioFileCreateWithURL(_:_:_:_:_:_:)
func ExtAudioFileCreateWithURL(inURL corefoundation.CFURLRef, inFileType AudioFileTypeID, inStreamDesc *coreaudiotypes.AudioStreamBasicDescription, inChannelLayout *coreaudiotypes.AudioChannelLayout, inFlags uint32, outExtAudioFile *ExtAudioFileRef) int32 {
	result, callErr := TryExtAudioFileCreateWithURL(inURL, inFileType, inStreamDesc, inChannelLayout, inFlags, outExtAudioFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _extAudioFileDisposeSymbol uintptr
var _extAudioFileDisposeErr error

// TryExtAudioFileDispose is like [ExtAudioFileDispose] but returns an error
// instead of panicking if ExtAudioFileDispose is unavailable at run time.
func TryExtAudioFileDispose(inExtAudioFile ExtAudioFileRef) (int32, error) {
	if _extAudioFileDisposeSymbol == 0 {
		return 0, symbolCallError("ExtAudioFileDispose", "10.4", _extAudioFileDisposeErr)
	}
	_r1 := appleffi.Call1(_extAudioFileDisposeSymbol, uintptr(inExtAudioFile))
	return int32(_r1), nil
}

// ExtAudioFileDispose disposes of an extended audio file object and closes the associated file.
//
// It panics if ExtAudioFileDispose is unavailable at run time;
// use [TryExtAudioFileDispose] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/ExtAudioFileDispose(_:)
func ExtAudioFileDispose(inExtAudioFile ExtAudioFileRef) int32 {
	result, callErr := TryExtAudioFileDispose(inExtAudioFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _extAudioFileGetPropertySymbol uintptr
var _extAudioFileGetPropertyErr error

// TryExtAudioFileGetProperty is like [ExtAudioFileGetProperty] but returns an error
// instead of panicking if ExtAudioFileGetProperty is unavailable at run time.
func TryExtAudioFileGetProperty(inExtAudioFile ExtAudioFileRef, inPropertyID ExtAudioFilePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) (int32, error) {
	if _extAudioFileGetPropertySymbol == 0 {
		return 0, symbolCallError("ExtAudioFileGetProperty", "10.4", _extAudioFileGetPropertyErr)
	}
	_r1 := appleffi.Call4(_extAudioFileGetPropertySymbol, uintptr(inExtAudioFile), uintptr(inPropertyID), uintptr(unsafe.Pointer(ioPropertyDataSize)), uintptr(outPropertyData))
	return int32(_r1), nil
}

// ExtAudioFileGetProperty gets a property value from an extended audio file object.
//
// It panics if ExtAudioFileGetProperty is unavailable at run time;
// use [TryExtAudioFileGetProperty] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/ExtAudioFileGetProperty(_:_:_:_:)
func ExtAudioFileGetProperty(inExtAudioFile ExtAudioFileRef, inPropertyID ExtAudioFilePropertyID, ioPropertyDataSize *uint32, outPropertyData unsafe.Pointer) int32 {
	result, callErr := TryExtAudioFileGetProperty(inExtAudioFile, inPropertyID, ioPropertyDataSize, outPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _extAudioFileGetPropertyInfoSymbol uintptr
var _extAudioFileGetPropertyInfoErr error

// TryExtAudioFileGetPropertyInfo is like [ExtAudioFileGetPropertyInfo] but returns an error
// instead of panicking if ExtAudioFileGetPropertyInfo is unavailable at run time.
func TryExtAudioFileGetPropertyInfo(inExtAudioFile ExtAudioFileRef, inPropertyID ExtAudioFilePropertyID, outSize *uint32, outWritable *bool) (int32, error) {
	if _extAudioFileGetPropertyInfoSymbol == 0 {
		return 0, symbolCallError("ExtAudioFileGetPropertyInfo", "10.4", _extAudioFileGetPropertyInfoErr)
	}
	_r1 := appleffi.Call4(_extAudioFileGetPropertyInfoSymbol, uintptr(inExtAudioFile), uintptr(inPropertyID), uintptr(unsafe.Pointer(outSize)), uintptr(unsafe.Pointer(outWritable)))
	return int32(_r1), nil
}

// ExtAudioFileGetPropertyInfo gets information about an extended audio file object property.
//
// It panics if ExtAudioFileGetPropertyInfo is unavailable at run time;
// use [TryExtAudioFileGetPropertyInfo] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/ExtAudioFileGetPropertyInfo(_:_:_:_:)
func ExtAudioFileGetPropertyInfo(inExtAudioFile ExtAudioFileRef, inPropertyID ExtAudioFilePropertyID, outSize *uint32, outWritable *bool) int32 {
	result, callErr := TryExtAudioFileGetPropertyInfo(inExtAudioFile, inPropertyID, outSize, outWritable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _extAudioFileOpenSymbol uintptr
var _extAudioFileOpenErr error

// TryExtAudioFileOpen is like [ExtAudioFileOpen] but returns an error
// instead of panicking if ExtAudioFileOpen is unavailable at run time.
func TryExtAudioFileOpen(inFSRef uintptr, outExtAudioFile *ExtAudioFileRef) (int32, error) {
	if _extAudioFileOpenSymbol == 0 {
		return 0, symbolCallError("ExtAudioFileOpen", "10.4", _extAudioFileOpenErr)
	}
	_r1 := appleffi.Call2(_extAudioFileOpenSymbol, inFSRef, uintptr(unsafe.Pointer(outExtAudioFile)))
	return int32(_r1), nil
}

// ExtAudioFileOpen deprecated.
//
// It panics if ExtAudioFileOpen is unavailable at run time;
// use [TryExtAudioFileOpen] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/ExtAudioFileOpen
func ExtAudioFileOpen(inFSRef uintptr, outExtAudioFile *ExtAudioFileRef) int32 {
	result, callErr := TryExtAudioFileOpen(inFSRef, outExtAudioFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _extAudioFileOpenURLSymbol uintptr
var _extAudioFileOpenURLErr error

// TryExtAudioFileOpenURL is like [ExtAudioFileOpenURL] but returns an error
// instead of panicking if ExtAudioFileOpenURL is unavailable at run time.
func TryExtAudioFileOpenURL(inURL corefoundation.CFURLRef, outExtAudioFile *ExtAudioFileRef) (int32, error) {
	if _extAudioFileOpenURLSymbol == 0 {
		return 0, symbolCallError("ExtAudioFileOpenURL", "10.5", _extAudioFileOpenURLErr)
	}
	_r1 := appleffi.Call2(_extAudioFileOpenURLSymbol, uintptr(inURL), uintptr(unsafe.Pointer(outExtAudioFile)))
	return int32(_r1), nil
}

// ExtAudioFileOpenURL opens an existing audio file for reading, and associates it with a new extended audio file object.
//
// It panics if ExtAudioFileOpenURL is unavailable at run time;
// use [TryExtAudioFileOpenURL] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/ExtAudioFileOpenURL(_:_:)
func ExtAudioFileOpenURL(inURL corefoundation.CFURLRef, outExtAudioFile *ExtAudioFileRef) int32 {
	result, callErr := TryExtAudioFileOpenURL(inURL, outExtAudioFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _extAudioFileReadSymbol uintptr
var _extAudioFileReadErr error

// TryExtAudioFileRead is like [ExtAudioFileRead] but returns an error
// instead of panicking if ExtAudioFileRead is unavailable at run time.
func TryExtAudioFileRead(inExtAudioFile ExtAudioFileRef, ioNumberFrames *uint32, ioData *coreaudiotypes.AudioBufferList) (int32, error) {
	if _extAudioFileReadSymbol == 0 {
		return 0, symbolCallError("ExtAudioFileRead", "10.4", _extAudioFileReadErr)
	}
	_r1 := appleffi.Call3(_extAudioFileReadSymbol, uintptr(inExtAudioFile), uintptr(unsafe.Pointer(ioNumberFrames)), uintptr(unsafe.Pointer(ioData)))
	return int32(_r1), nil
}

// ExtAudioFileRead performs a synchronous, sequential read operation on an audio file.
//
// It panics if ExtAudioFileRead is unavailable at run time;
// use [TryExtAudioFileRead] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/ExtAudioFileRead(_:_:_:)
func ExtAudioFileRead(inExtAudioFile ExtAudioFileRef, ioNumberFrames *uint32, ioData *coreaudiotypes.AudioBufferList) int32 {
	result, callErr := TryExtAudioFileRead(inExtAudioFile, ioNumberFrames, ioData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _extAudioFileSeekSymbol uintptr
var _extAudioFileSeekErr error

// TryExtAudioFileSeek is like [ExtAudioFileSeek] but returns an error
// instead of panicking if ExtAudioFileSeek is unavailable at run time.
func TryExtAudioFileSeek(inExtAudioFile ExtAudioFileRef, inFrameOffset int64) (int32, error) {
	if _extAudioFileSeekSymbol == 0 {
		return 0, symbolCallError("ExtAudioFileSeek", "10.4", _extAudioFileSeekErr)
	}
	_r1 := appleffi.Call2(_extAudioFileSeekSymbol, uintptr(inExtAudioFile), uintptr(inFrameOffset))
	return int32(_r1), nil
}

// ExtAudioFileSeek seeks to a specified frame in a file.
//
// It panics if ExtAudioFileSeek is unavailable at run time;
// use [TryExtAudioFileSeek] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/ExtAudioFileSeek(_:_:)
func ExtAudioFileSeek(inExtAudioFile ExtAudioFileRef, inFrameOffset int64) int32 {
	result, callErr := TryExtAudioFileSeek(inExtAudioFile, inFrameOffset)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _extAudioFileSetPropertySymbol uintptr
var _extAudioFileSetPropertyErr error

// TryExtAudioFileSetProperty is like [ExtAudioFileSetProperty] but returns an error
// instead of panicking if ExtAudioFileSetProperty is unavailable at run time.
func TryExtAudioFileSetProperty(inExtAudioFile ExtAudioFileRef, inPropertyID ExtAudioFilePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) (int32, error) {
	if _extAudioFileSetPropertySymbol == 0 {
		return 0, symbolCallError("ExtAudioFileSetProperty", "10.4", _extAudioFileSetPropertyErr)
	}
	_r1 := appleffi.Call4(_extAudioFileSetPropertySymbol, uintptr(inExtAudioFile), uintptr(inPropertyID), uintptr(inPropertyDataSize), uintptr(inPropertyData))
	return int32(_r1), nil
}

// ExtAudioFileSetProperty sets a property value for an extended audio file object.
//
// It panics if ExtAudioFileSetProperty is unavailable at run time;
// use [TryExtAudioFileSetProperty] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/ExtAudioFileSetProperty(_:_:_:_:)
func ExtAudioFileSetProperty(inExtAudioFile ExtAudioFileRef, inPropertyID ExtAudioFilePropertyID, inPropertyDataSize uint32, inPropertyData unsafe.Pointer) int32 {
	result, callErr := TryExtAudioFileSetProperty(inExtAudioFile, inPropertyID, inPropertyDataSize, inPropertyData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _extAudioFileTellSymbol uintptr
var _extAudioFileTellErr error

// TryExtAudioFileTell is like [ExtAudioFileTell] but returns an error
// instead of panicking if ExtAudioFileTell is unavailable at run time.
func TryExtAudioFileTell(inExtAudioFile ExtAudioFileRef, outFrameOffset *int64) (int32, error) {
	if _extAudioFileTellSymbol == 0 {
		return 0, symbolCallError("ExtAudioFileTell", "10.4", _extAudioFileTellErr)
	}
	_r1 := appleffi.Call2(_extAudioFileTellSymbol, uintptr(inExtAudioFile), uintptr(unsafe.Pointer(outFrameOffset)))
	return int32(_r1), nil
}

// ExtAudioFileTell gets an audio file’s read/write position.
//
// It panics if ExtAudioFileTell is unavailable at run time;
// use [TryExtAudioFileTell] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/ExtAudioFileTell(_:_:)
func ExtAudioFileTell(inExtAudioFile ExtAudioFileRef, outFrameOffset *int64) int32 {
	result, callErr := TryExtAudioFileTell(inExtAudioFile, outFrameOffset)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _extAudioFileWrapAudioFileIDSymbol uintptr
var _extAudioFileWrapAudioFileIDErr error

// TryExtAudioFileWrapAudioFileID is like [ExtAudioFileWrapAudioFileID] but returns an error
// instead of panicking if ExtAudioFileWrapAudioFileID is unavailable at run time.
func TryExtAudioFileWrapAudioFileID(inFileID AudioFileID, inForWriting bool, outExtAudioFile *ExtAudioFileRef) (int32, error) {
	if _extAudioFileWrapAudioFileIDSymbol == 0 {
		return 0, symbolCallError("ExtAudioFileWrapAudioFileID", "10.4", _extAudioFileWrapAudioFileIDErr)
	}
	_r1 := appleffi.Call3(_extAudioFileWrapAudioFileIDSymbol, uintptr(inFileID), ffiBoolToUintptr(inForWriting), uintptr(unsafe.Pointer(outExtAudioFile)))
	return int32(_r1), nil
}

// ExtAudioFileWrapAudioFileID wraps an audio file object in an extended audio file object.
//
// It panics if ExtAudioFileWrapAudioFileID is unavailable at run time;
// use [TryExtAudioFileWrapAudioFileID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/ExtAudioFileWrapAudioFileID(_:_:_:)
func ExtAudioFileWrapAudioFileID(inFileID AudioFileID, inForWriting bool, outExtAudioFile *ExtAudioFileRef) int32 {
	result, callErr := TryExtAudioFileWrapAudioFileID(inFileID, inForWriting, outExtAudioFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _extAudioFileWriteSymbol uintptr
var _extAudioFileWriteErr error

// TryExtAudioFileWrite is like [ExtAudioFileWrite] but returns an error
// instead of panicking if ExtAudioFileWrite is unavailable at run time.
func TryExtAudioFileWrite(inExtAudioFile ExtAudioFileRef, inNumberFrames uint32, ioData *coreaudiotypes.AudioBufferList) (int32, error) {
	if _extAudioFileWriteSymbol == 0 {
		return 0, symbolCallError("ExtAudioFileWrite", "10.4", _extAudioFileWriteErr)
	}
	_r1 := appleffi.Call3(_extAudioFileWriteSymbol, uintptr(inExtAudioFile), uintptr(inNumberFrames), uintptr(unsafe.Pointer(ioData)))
	return int32(_r1), nil
}

// ExtAudioFileWrite performs a synchronous, sequential write operation on an audio file.
//
// It panics if ExtAudioFileWrite is unavailable at run time;
// use [TryExtAudioFileWrite] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/ExtAudioFileWrite(_:_:_:)
func ExtAudioFileWrite(inExtAudioFile ExtAudioFileRef, inNumberFrames uint32, ioData *coreaudiotypes.AudioBufferList) int32 {
	result, callErr := TryExtAudioFileWrite(inExtAudioFile, inNumberFrames, ioData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _extAudioFileWriteAsyncSymbol uintptr
var _extAudioFileWriteAsyncErr error

// TryExtAudioFileWriteAsync is like [ExtAudioFileWriteAsync] but returns an error
// instead of panicking if ExtAudioFileWriteAsync is unavailable at run time.
func TryExtAudioFileWriteAsync(inExtAudioFile ExtAudioFileRef, inNumberFrames uint32, ioData *coreaudiotypes.AudioBufferList) (int32, error) {
	if _extAudioFileWriteAsyncSymbol == 0 {
		return 0, symbolCallError("ExtAudioFileWriteAsync", "10.4", _extAudioFileWriteAsyncErr)
	}
	_r1 := appleffi.Call3(_extAudioFileWriteAsyncSymbol, uintptr(inExtAudioFile), uintptr(inNumberFrames), uintptr(unsafe.Pointer(ioData)))
	return int32(_r1), nil
}

// ExtAudioFileWriteAsync perform an asynchronous, sequential write operation on an audio file.
//
// It panics if ExtAudioFileWriteAsync is unavailable at run time;
// use [TryExtAudioFileWriteAsync] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/AudioToolbox/ExtAudioFileWriteAsync(_:_:_:)
func ExtAudioFileWriteAsync(inExtAudioFile ExtAudioFileRef, inNumberFrames uint32, ioData *coreaudiotypes.AudioBufferList) int32 {
	result, callErr := TryExtAudioFileWriteAsync(inExtAudioFile, inNumberFrames, ioData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _getNameFromSoundBankSymbol uintptr
var _getNameFromSoundBankErr error

// TryGetNameFromSoundBank is like [GetNameFromSoundBank] but returns an error
// instead of panicking if GetNameFromSoundBank is unavailable at run time.
func TryGetNameFromSoundBank(inSoundBankRef uintptr, outName *corefoundation.CFStringRef) (int32, error) {
	if _getNameFromSoundBankSymbol == 0 {
		return 0, symbolCallError("GetNameFromSoundBank", "10.2", _getNameFromSoundBankErr)
	}
	_r1 := appleffi.Call2(_getNameFromSoundBankSymbol, inSoundBankRef, uintptr(unsafe.Pointer(outName)))
	return int32(_r1), nil
}

// GetNameFromSoundBank gets the name of a sound bank from a sound bank file.
//
// It panics if GetNameFromSoundBank is unavailable at run time;
// use [TryGetNameFromSoundBank] to get an error instead.
//
// Introduced in macOS 10.2.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/GetNameFromSoundBank
func GetNameFromSoundBank(inSoundBankRef uintptr, outName *corefoundation.CFStringRef) int32 {
	result, callErr := TryGetNameFromSoundBank(inSoundBankRef, outName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicDeviceMIDIEventSymbol uintptr
var _musicDeviceMIDIEventErr error

// TryMusicDeviceMIDIEvent is like [MusicDeviceMIDIEvent] but returns an error
// instead of panicking if MusicDeviceMIDIEvent is unavailable at run time.
func TryMusicDeviceMIDIEvent(inUnit MusicDeviceComponent, inStatus uint32, inData1 uint32, inData2 uint32, inOffsetSampleFrame uint32) (int32, error) {
	if _musicDeviceMIDIEventSymbol == 0 {
		return 0, symbolCallError("MusicDeviceMIDIEvent", "10.0", _musicDeviceMIDIEventErr)
	}
	_r1 := appleffi.Call5(_musicDeviceMIDIEventSymbol, uintptr(inUnit), uintptr(inStatus), uintptr(inData1), uintptr(inData2), uintptr(inOffsetSampleFrame))
	return int32(_r1), nil
}

// MusicDeviceMIDIEvent.
//
// It panics if MusicDeviceMIDIEvent is unavailable at run time;
// use [TryMusicDeviceMIDIEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicDeviceMIDIEvent(_:_:_:_:_:)
func MusicDeviceMIDIEvent(inUnit MusicDeviceComponent, inStatus uint32, inData1 uint32, inData2 uint32, inOffsetSampleFrame uint32) int32 {
	result, callErr := TryMusicDeviceMIDIEvent(inUnit, inStatus, inData1, inData2, inOffsetSampleFrame)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicDeviceMIDIEventListSymbol uintptr
var _musicDeviceMIDIEventListErr error

// TryMusicDeviceMIDIEventList is like [MusicDeviceMIDIEventList] but returns an error
// instead of panicking if MusicDeviceMIDIEventList is unavailable at run time.
func TryMusicDeviceMIDIEventList(inUnit MusicDeviceComponent, inOffsetSampleFrame uint32, evtList uintptr) (int32, error) {
	if _musicDeviceMIDIEventListSymbol == 0 {
		return 0, symbolCallError("MusicDeviceMIDIEventList", "12.0", _musicDeviceMIDIEventListErr)
	}
	_r1 := appleffi.Call3(_musicDeviceMIDIEventListSymbol, uintptr(inUnit), uintptr(inOffsetSampleFrame), evtList)
	return int32(_r1), nil
}

// MusicDeviceMIDIEventList.
//
// It panics if MusicDeviceMIDIEventList is unavailable at run time;
// use [TryMusicDeviceMIDIEventList] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicDeviceMIDIEventList(_:_:_:)
func MusicDeviceMIDIEventList(inUnit MusicDeviceComponent, inOffsetSampleFrame uint32, evtList uintptr) int32 {
	result, callErr := TryMusicDeviceMIDIEventList(inUnit, inOffsetSampleFrame, evtList)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicDevicePrepareInstrumentSymbol uintptr
var _musicDevicePrepareInstrumentErr error

// TryMusicDevicePrepareInstrument is like [MusicDevicePrepareInstrument] but returns an error
// instead of panicking if MusicDevicePrepareInstrument is unavailable at run time.
func TryMusicDevicePrepareInstrument(inUnit MusicDeviceComponent, inInstrument MusicDeviceInstrumentID) (int32, error) {
	if _musicDevicePrepareInstrumentSymbol == 0 {
		return 0, symbolCallError("MusicDevicePrepareInstrument", "10.0", _musicDevicePrepareInstrumentErr)
	}
	_r1 := appleffi.Call2(_musicDevicePrepareInstrumentSymbol, uintptr(inUnit), uintptr(inInstrument))
	return int32(_r1), nil
}

// MusicDevicePrepareInstrument.
//
// It panics if MusicDevicePrepareInstrument is unavailable at run time;
// use [TryMusicDevicePrepareInstrument] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicDevicePrepareInstrument
func MusicDevicePrepareInstrument(inUnit MusicDeviceComponent, inInstrument MusicDeviceInstrumentID) int32 {
	result, callErr := TryMusicDevicePrepareInstrument(inUnit, inInstrument)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicDeviceReleaseInstrumentSymbol uintptr
var _musicDeviceReleaseInstrumentErr error

// TryMusicDeviceReleaseInstrument is like [MusicDeviceReleaseInstrument] but returns an error
// instead of panicking if MusicDeviceReleaseInstrument is unavailable at run time.
func TryMusicDeviceReleaseInstrument(inUnit MusicDeviceComponent, inInstrument MusicDeviceInstrumentID) (int32, error) {
	if _musicDeviceReleaseInstrumentSymbol == 0 {
		return 0, symbolCallError("MusicDeviceReleaseInstrument", "10.0", _musicDeviceReleaseInstrumentErr)
	}
	_r1 := appleffi.Call2(_musicDeviceReleaseInstrumentSymbol, uintptr(inUnit), uintptr(inInstrument))
	return int32(_r1), nil
}

// MusicDeviceReleaseInstrument.
//
// It panics if MusicDeviceReleaseInstrument is unavailable at run time;
// use [TryMusicDeviceReleaseInstrument] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicDeviceReleaseInstrument
func MusicDeviceReleaseInstrument(inUnit MusicDeviceComponent, inInstrument MusicDeviceInstrumentID) int32 {
	result, callErr := TryMusicDeviceReleaseInstrument(inUnit, inInstrument)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicDeviceStartNoteSymbol uintptr
var _musicDeviceStartNoteErr error

// TryMusicDeviceStartNote is like [MusicDeviceStartNote] but returns an error
// instead of panicking if MusicDeviceStartNote is unavailable at run time.
func TryMusicDeviceStartNote(inUnit MusicDeviceComponent, inInstrument MusicDeviceInstrumentID, inGroupID MusicDeviceGroupID, outNoteInstanceID *NoteInstanceID, inOffsetSampleFrame uint32, inParams *MusicDeviceNoteParams) (int32, error) {
	if _musicDeviceStartNoteSymbol == 0 {
		return 0, symbolCallError("MusicDeviceStartNote", "10.0", _musicDeviceStartNoteErr)
	}
	_r1 := appleffi.Call6(_musicDeviceStartNoteSymbol, uintptr(inUnit), uintptr(inInstrument), uintptr(inGroupID), uintptr(unsafe.Pointer(outNoteInstanceID)), uintptr(inOffsetSampleFrame), uintptr(unsafe.Pointer(inParams)))
	return int32(_r1), nil
}

// MusicDeviceStartNote.
//
// It panics if MusicDeviceStartNote is unavailable at run time;
// use [TryMusicDeviceStartNote] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicDeviceStartNote(_:_:_:_:_:_:)
func MusicDeviceStartNote(inUnit MusicDeviceComponent, inInstrument MusicDeviceInstrumentID, inGroupID MusicDeviceGroupID, outNoteInstanceID *NoteInstanceID, inOffsetSampleFrame uint32, inParams *MusicDeviceNoteParams) int32 {
	result, callErr := TryMusicDeviceStartNote(inUnit, inInstrument, inGroupID, outNoteInstanceID, inOffsetSampleFrame, inParams)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicDeviceStopNoteSymbol uintptr
var _musicDeviceStopNoteErr error

// TryMusicDeviceStopNote is like [MusicDeviceStopNote] but returns an error
// instead of panicking if MusicDeviceStopNote is unavailable at run time.
func TryMusicDeviceStopNote(inUnit MusicDeviceComponent, inGroupID MusicDeviceGroupID, inNoteInstanceID NoteInstanceID, inOffsetSampleFrame uint32) (int32, error) {
	if _musicDeviceStopNoteSymbol == 0 {
		return 0, symbolCallError("MusicDeviceStopNote", "10.0", _musicDeviceStopNoteErr)
	}
	_r1 := appleffi.Call4(_musicDeviceStopNoteSymbol, uintptr(inUnit), uintptr(inGroupID), uintptr(inNoteInstanceID), uintptr(inOffsetSampleFrame))
	return int32(_r1), nil
}

// MusicDeviceStopNote.
//
// It panics if MusicDeviceStopNote is unavailable at run time;
// use [TryMusicDeviceStopNote] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicDeviceStopNote(_:_:_:_:)
func MusicDeviceStopNote(inUnit MusicDeviceComponent, inGroupID MusicDeviceGroupID, inNoteInstanceID NoteInstanceID, inOffsetSampleFrame uint32) int32 {
	result, callErr := TryMusicDeviceStopNote(inUnit, inGroupID, inNoteInstanceID, inOffsetSampleFrame)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicDeviceSysEx func(inUnit MusicDeviceComponent, inData *byte, inLength uint32) int32
var _musicDeviceSysExErr error

// TryMusicDeviceSysEx is like [MusicDeviceSysEx] but returns an error
// instead of panicking if MusicDeviceSysEx is unavailable at run time.
func TryMusicDeviceSysEx(inUnit MusicDeviceComponent, inData []byte, inLength uint32) (int32, error) {
	if _musicDeviceSysEx == nil {
		return 0, symbolCallError("MusicDeviceSysEx", "10.0", _musicDeviceSysExErr)
	}
	return _musicDeviceSysEx(inUnit, unsafe.SliceData(inData), inLength), nil
}

// MusicDeviceSysEx.
//
// It panics if MusicDeviceSysEx is unavailable at run time;
// use [TryMusicDeviceSysEx] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicDeviceSysEx(_:_:_:)
func MusicDeviceSysEx(inUnit MusicDeviceComponent, inData []byte, inLength uint32) int32 {
	result, callErr := TryMusicDeviceSysEx(inUnit, inData, inLength)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicEventIteratorDeleteEventSymbol uintptr
var _musicEventIteratorDeleteEventErr error

// TryMusicEventIteratorDeleteEvent is like [MusicEventIteratorDeleteEvent] but returns an error
// instead of panicking if MusicEventIteratorDeleteEvent is unavailable at run time.
func TryMusicEventIteratorDeleteEvent(inIterator MusicEventIterator) (int32, error) {
	if _musicEventIteratorDeleteEventSymbol == 0 {
		return 0, symbolCallError("MusicEventIteratorDeleteEvent", "10.0", _musicEventIteratorDeleteEventErr)
	}
	_r1 := appleffi.Call1(_musicEventIteratorDeleteEventSymbol, uintptr(inIterator))
	return int32(_r1), nil
}

// MusicEventIteratorDeleteEvent deletes the event at a music event iterator’s current position.
//
// It panics if MusicEventIteratorDeleteEvent is unavailable at run time;
// use [TryMusicEventIteratorDeleteEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicEventIteratorDeleteEvent(_:)
func MusicEventIteratorDeleteEvent(inIterator MusicEventIterator) int32 {
	result, callErr := TryMusicEventIteratorDeleteEvent(inIterator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicEventIteratorGetEventInfoSymbol uintptr
var _musicEventIteratorGetEventInfoErr error

// TryMusicEventIteratorGetEventInfo is like [MusicEventIteratorGetEventInfo] but returns an error
// instead of panicking if MusicEventIteratorGetEventInfo is unavailable at run time.
func TryMusicEventIteratorGetEventInfo(inIterator MusicEventIterator, outTimeStamp *MusicTimeStamp, outEventType *MusicEventType, outEventData unsafe.Pointer, outEventDataSize *uint32) (int32, error) {
	if _musicEventIteratorGetEventInfoSymbol == 0 {
		return 0, symbolCallError("MusicEventIteratorGetEventInfo", "10.0", _musicEventIteratorGetEventInfoErr)
	}
	_r1 := appleffi.Call5(_musicEventIteratorGetEventInfoSymbol, uintptr(inIterator), uintptr(unsafe.Pointer(outTimeStamp)), uintptr(unsafe.Pointer(outEventType)), uintptr(outEventData), uintptr(unsafe.Pointer(outEventDataSize)))
	return int32(_r1), nil
}

// MusicEventIteratorGetEventInfo gets information about the event at a music event iterator’s current position.
//
// It panics if MusicEventIteratorGetEventInfo is unavailable at run time;
// use [TryMusicEventIteratorGetEventInfo] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicEventIteratorGetEventInfo(_:_:_:_:_:)
func MusicEventIteratorGetEventInfo(inIterator MusicEventIterator, outTimeStamp *MusicTimeStamp, outEventType *MusicEventType, outEventData unsafe.Pointer, outEventDataSize *uint32) int32 {
	result, callErr := TryMusicEventIteratorGetEventInfo(inIterator, outTimeStamp, outEventType, outEventData, outEventDataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicEventIteratorHasCurrentEventSymbol uintptr
var _musicEventIteratorHasCurrentEventErr error

// TryMusicEventIteratorHasCurrentEvent is like [MusicEventIteratorHasCurrentEvent] but returns an error
// instead of panicking if MusicEventIteratorHasCurrentEvent is unavailable at run time.
func TryMusicEventIteratorHasCurrentEvent(inIterator MusicEventIterator, outHasCurEvent *bool) (int32, error) {
	if _musicEventIteratorHasCurrentEventSymbol == 0 {
		return 0, symbolCallError("MusicEventIteratorHasCurrentEvent", "10.2", _musicEventIteratorHasCurrentEventErr)
	}
	_r1 := appleffi.Call2(_musicEventIteratorHasCurrentEventSymbol, uintptr(inIterator), uintptr(unsafe.Pointer(outHasCurEvent)))
	return int32(_r1), nil
}

// MusicEventIteratorHasCurrentEvent indicates whether or not a music track contains an event at the music event iterator’s current position.
//
// It panics if MusicEventIteratorHasCurrentEvent is unavailable at run time;
// use [TryMusicEventIteratorHasCurrentEvent] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicEventIteratorHasCurrentEvent(_:_:)
func MusicEventIteratorHasCurrentEvent(inIterator MusicEventIterator, outHasCurEvent *bool) int32 {
	result, callErr := TryMusicEventIteratorHasCurrentEvent(inIterator, outHasCurEvent)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicEventIteratorHasNextEventSymbol uintptr
var _musicEventIteratorHasNextEventErr error

// TryMusicEventIteratorHasNextEvent is like [MusicEventIteratorHasNextEvent] but returns an error
// instead of panicking if MusicEventIteratorHasNextEvent is unavailable at run time.
func TryMusicEventIteratorHasNextEvent(inIterator MusicEventIterator, outHasNextEvent *bool) (int32, error) {
	if _musicEventIteratorHasNextEventSymbol == 0 {
		return 0, symbolCallError("MusicEventIteratorHasNextEvent", "10.0", _musicEventIteratorHasNextEventErr)
	}
	_r1 := appleffi.Call2(_musicEventIteratorHasNextEventSymbol, uintptr(inIterator), uintptr(unsafe.Pointer(outHasNextEvent)))
	return int32(_r1), nil
}

// MusicEventIteratorHasNextEvent indicates whether or not a music track contains an event beyond the music event iterator’s current position.
//
// It panics if MusicEventIteratorHasNextEvent is unavailable at run time;
// use [TryMusicEventIteratorHasNextEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicEventIteratorHasNextEvent(_:_:)
func MusicEventIteratorHasNextEvent(inIterator MusicEventIterator, outHasNextEvent *bool) int32 {
	result, callErr := TryMusicEventIteratorHasNextEvent(inIterator, outHasNextEvent)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicEventIteratorHasPreviousEventSymbol uintptr
var _musicEventIteratorHasPreviousEventErr error

// TryMusicEventIteratorHasPreviousEvent is like [MusicEventIteratorHasPreviousEvent] but returns an error
// instead of panicking if MusicEventIteratorHasPreviousEvent is unavailable at run time.
func TryMusicEventIteratorHasPreviousEvent(inIterator MusicEventIterator, outHasPrevEvent *bool) (int32, error) {
	if _musicEventIteratorHasPreviousEventSymbol == 0 {
		return 0, symbolCallError("MusicEventIteratorHasPreviousEvent", "10.0", _musicEventIteratorHasPreviousEventErr)
	}
	_r1 := appleffi.Call2(_musicEventIteratorHasPreviousEventSymbol, uintptr(inIterator), uintptr(unsafe.Pointer(outHasPrevEvent)))
	return int32(_r1), nil
}

// MusicEventIteratorHasPreviousEvent indicates whether or not a music track contains an event before the music event iterator’s current position.
//
// It panics if MusicEventIteratorHasPreviousEvent is unavailable at run time;
// use [TryMusicEventIteratorHasPreviousEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicEventIteratorHasPreviousEvent(_:_:)
func MusicEventIteratorHasPreviousEvent(inIterator MusicEventIterator, outHasPrevEvent *bool) int32 {
	result, callErr := TryMusicEventIteratorHasPreviousEvent(inIterator, outHasPrevEvent)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicEventIteratorNextEventSymbol uintptr
var _musicEventIteratorNextEventErr error

// TryMusicEventIteratorNextEvent is like [MusicEventIteratorNextEvent] but returns an error
// instead of panicking if MusicEventIteratorNextEvent is unavailable at run time.
func TryMusicEventIteratorNextEvent(inIterator MusicEventIterator) (int32, error) {
	if _musicEventIteratorNextEventSymbol == 0 {
		return 0, symbolCallError("MusicEventIteratorNextEvent", "10.0", _musicEventIteratorNextEventErr)
	}
	_r1 := appleffi.Call1(_musicEventIteratorNextEventSymbol, uintptr(inIterator))
	return int32(_r1), nil
}

// MusicEventIteratorNextEvent positions a music event iterator at the next event on a music track.
//
// It panics if MusicEventIteratorNextEvent is unavailable at run time;
// use [TryMusicEventIteratorNextEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicEventIteratorNextEvent(_:)
func MusicEventIteratorNextEvent(inIterator MusicEventIterator) int32 {
	result, callErr := TryMusicEventIteratorNextEvent(inIterator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicEventIteratorPreviousEventSymbol uintptr
var _musicEventIteratorPreviousEventErr error

// TryMusicEventIteratorPreviousEvent is like [MusicEventIteratorPreviousEvent] but returns an error
// instead of panicking if MusicEventIteratorPreviousEvent is unavailable at run time.
func TryMusicEventIteratorPreviousEvent(inIterator MusicEventIterator) (int32, error) {
	if _musicEventIteratorPreviousEventSymbol == 0 {
		return 0, symbolCallError("MusicEventIteratorPreviousEvent", "10.0", _musicEventIteratorPreviousEventErr)
	}
	_r1 := appleffi.Call1(_musicEventIteratorPreviousEventSymbol, uintptr(inIterator))
	return int32(_r1), nil
}

// MusicEventIteratorPreviousEvent positions a music event iterator at the previous event on a music track.
//
// It panics if MusicEventIteratorPreviousEvent is unavailable at run time;
// use [TryMusicEventIteratorPreviousEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicEventIteratorPreviousEvent(_:)
func MusicEventIteratorPreviousEvent(inIterator MusicEventIterator) int32 {
	result, callErr := TryMusicEventIteratorPreviousEvent(inIterator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicEventIteratorSeekSymbol uintptr
var _musicEventIteratorSeekErr error

// TryMusicEventIteratorSeek is like [MusicEventIteratorSeek] but returns an error
// instead of panicking if MusicEventIteratorSeek is unavailable at run time.
func TryMusicEventIteratorSeek(inIterator MusicEventIterator, inTimeStamp MusicTimeStamp) (int32, error) {
	if _musicEventIteratorSeekSymbol == 0 {
		return 0, symbolCallError("MusicEventIteratorSeek", "10.0", _musicEventIteratorSeekErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(inIterator)
	_args[1] = uintptr(math.Float64bits(float64(inTimeStamp)))
	_r1, _, _ := appleffi.Call(_musicEventIteratorSeekSymbol, 2, &_args, 0x2)
	return int32(_r1), nil
}

// MusicEventIteratorSeek positions a music event iterator at a specified timestamp, in beats.
//
// It panics if MusicEventIteratorSeek is unavailable at run time;
// use [TryMusicEventIteratorSeek] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicEventIteratorSeek(_:_:)
func MusicEventIteratorSeek(inIterator MusicEventIterator, inTimeStamp MusicTimeStamp) int32 {
	result, callErr := TryMusicEventIteratorSeek(inIterator, inTimeStamp)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicEventIteratorSetEventInfoSymbol uintptr
var _musicEventIteratorSetEventInfoErr error

// TryMusicEventIteratorSetEventInfo is like [MusicEventIteratorSetEventInfo] but returns an error
// instead of panicking if MusicEventIteratorSetEventInfo is unavailable at run time.
func TryMusicEventIteratorSetEventInfo(inIterator MusicEventIterator, inEventType MusicEventType, inEventData unsafe.Pointer) (int32, error) {
	if _musicEventIteratorSetEventInfoSymbol == 0 {
		return 0, symbolCallError("MusicEventIteratorSetEventInfo", "10.2", _musicEventIteratorSetEventInfoErr)
	}
	_r1 := appleffi.Call3(_musicEventIteratorSetEventInfoSymbol, uintptr(inIterator), uintptr(inEventType), uintptr(inEventData))
	return int32(_r1), nil
}

// MusicEventIteratorSetEventInfo sets information for the event at a music event iterator’s current position.
//
// It panics if MusicEventIteratorSetEventInfo is unavailable at run time;
// use [TryMusicEventIteratorSetEventInfo] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicEventIteratorSetEventInfo(_:_:_:)
func MusicEventIteratorSetEventInfo(inIterator MusicEventIterator, inEventType MusicEventType, inEventData unsafe.Pointer) int32 {
	result, callErr := TryMusicEventIteratorSetEventInfo(inIterator, inEventType, inEventData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicEventIteratorSetEventTimeSymbol uintptr
var _musicEventIteratorSetEventTimeErr error

// TryMusicEventIteratorSetEventTime is like [MusicEventIteratorSetEventTime] but returns an error
// instead of panicking if MusicEventIteratorSetEventTime is unavailable at run time.
func TryMusicEventIteratorSetEventTime(inIterator MusicEventIterator, inTimeStamp MusicTimeStamp) (int32, error) {
	if _musicEventIteratorSetEventTimeSymbol == 0 {
		return 0, symbolCallError("MusicEventIteratorSetEventTime", "10.0", _musicEventIteratorSetEventTimeErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(inIterator)
	_args[1] = uintptr(math.Float64bits(float64(inTimeStamp)))
	_r1, _, _ := appleffi.Call(_musicEventIteratorSetEventTimeSymbol, 2, &_args, 0x2)
	return int32(_r1), nil
}

// MusicEventIteratorSetEventTime sets the timestamp for the event at a music event iterator’s current position.
//
// It panics if MusicEventIteratorSetEventTime is unavailable at run time;
// use [TryMusicEventIteratorSetEventTime] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicEventIteratorSetEventTime(_:_:)
func MusicEventIteratorSetEventTime(inIterator MusicEventIterator, inTimeStamp MusicTimeStamp) int32 {
	result, callErr := TryMusicEventIteratorSetEventTime(inIterator, inTimeStamp)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicPlayerGetBeatsForHostTimeSymbol uintptr
var _musicPlayerGetBeatsForHostTimeErr error

// TryMusicPlayerGetBeatsForHostTime is like [MusicPlayerGetBeatsForHostTime] but returns an error
// instead of panicking if MusicPlayerGetBeatsForHostTime is unavailable at run time.
func TryMusicPlayerGetBeatsForHostTime(inPlayer MusicPlayer, inHostTime uint64, outBeats *MusicTimeStamp) (int32, error) {
	if _musicPlayerGetBeatsForHostTimeSymbol == 0 {
		return 0, symbolCallError("MusicPlayerGetBeatsForHostTime", "10.2", _musicPlayerGetBeatsForHostTimeErr)
	}
	_r1 := appleffi.Call3(_musicPlayerGetBeatsForHostTimeSymbol, uintptr(inPlayer), uintptr(inHostTime), uintptr(unsafe.Pointer(outBeats)))
	return int32(_r1), nil
}

// MusicPlayerGetBeatsForHostTime gets the beat number associated a specified host time.
//
// It panics if MusicPlayerGetBeatsForHostTime is unavailable at run time;
// use [TryMusicPlayerGetBeatsForHostTime] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicPlayerGetBeatsForHostTime(_:_:_:)
func MusicPlayerGetBeatsForHostTime(inPlayer MusicPlayer, inHostTime uint64, outBeats *MusicTimeStamp) int32 {
	result, callErr := TryMusicPlayerGetBeatsForHostTime(inPlayer, inHostTime, outBeats)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicPlayerGetHostTimeForBeatsSymbol uintptr
var _musicPlayerGetHostTimeForBeatsErr error

// TryMusicPlayerGetHostTimeForBeats is like [MusicPlayerGetHostTimeForBeats] but returns an error
// instead of panicking if MusicPlayerGetHostTimeForBeats is unavailable at run time.
func TryMusicPlayerGetHostTimeForBeats(inPlayer MusicPlayer, inBeats MusicTimeStamp, outHostTime *uint64) (int32, error) {
	if _musicPlayerGetHostTimeForBeatsSymbol == 0 {
		return 0, symbolCallError("MusicPlayerGetHostTimeForBeats", "10.2", _musicPlayerGetHostTimeForBeatsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if outHostTime != nil {
		_pinner.Pin(outHostTime)
	}
	_args[0] = uintptr(inPlayer)
	_args[1] = uintptr(math.Float64bits(float64(inBeats)))
	_args[2] = uintptr(unsafe.Pointer(outHostTime))
	_r1, _, _ := appleffi.Call(_musicPlayerGetHostTimeForBeatsSymbol, 3, &_args, 0x2)
	return int32(_r1), nil
}

// MusicPlayerGetHostTimeForBeats gets the host time associated with a specified beat.
//
// It panics if MusicPlayerGetHostTimeForBeats is unavailable at run time;
// use [TryMusicPlayerGetHostTimeForBeats] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicPlayerGetHostTimeForBeats(_:_:_:)
func MusicPlayerGetHostTimeForBeats(inPlayer MusicPlayer, inBeats MusicTimeStamp, outHostTime *uint64) int32 {
	result, callErr := TryMusicPlayerGetHostTimeForBeats(inPlayer, inBeats, outHostTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicPlayerGetPlayRateScalarSymbol uintptr
var _musicPlayerGetPlayRateScalarErr error

// TryMusicPlayerGetPlayRateScalar is like [MusicPlayerGetPlayRateScalar] but returns an error
// instead of panicking if MusicPlayerGetPlayRateScalar is unavailable at run time.
func TryMusicPlayerGetPlayRateScalar(inPlayer MusicPlayer, outScaleRate *float64) (int32, error) {
	if _musicPlayerGetPlayRateScalarSymbol == 0 {
		return 0, symbolCallError("MusicPlayerGetPlayRateScalar", "10.3", _musicPlayerGetPlayRateScalarErr)
	}
	_r1 := appleffi.Call2(_musicPlayerGetPlayRateScalarSymbol, uintptr(inPlayer), uintptr(unsafe.Pointer(outScaleRate)))
	return int32(_r1), nil
}

// MusicPlayerGetPlayRateScalar gets the playback rate multiplier for a music player.
//
// It panics if MusicPlayerGetPlayRateScalar is unavailable at run time;
// use [TryMusicPlayerGetPlayRateScalar] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicPlayerGetPlayRateScalar(_:_:)
func MusicPlayerGetPlayRateScalar(inPlayer MusicPlayer, outScaleRate *float64) int32 {
	result, callErr := TryMusicPlayerGetPlayRateScalar(inPlayer, outScaleRate)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicPlayerGetSequenceSymbol uintptr
var _musicPlayerGetSequenceErr error

// TryMusicPlayerGetSequence is like [MusicPlayerGetSequence] but returns an error
// instead of panicking if MusicPlayerGetSequence is unavailable at run time.
func TryMusicPlayerGetSequence(inPlayer MusicPlayer, outSequence *MusicSequence) (int32, error) {
	if _musicPlayerGetSequenceSymbol == 0 {
		return 0, symbolCallError("MusicPlayerGetSequence", "10.3", _musicPlayerGetSequenceErr)
	}
	_r1 := appleffi.Call2(_musicPlayerGetSequenceSymbol, uintptr(inPlayer), uintptr(unsafe.Pointer(outSequence)))
	return int32(_r1), nil
}

// MusicPlayerGetSequence gets the music sequence associated with a music player.
//
// It panics if MusicPlayerGetSequence is unavailable at run time;
// use [TryMusicPlayerGetSequence] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicPlayerGetSequence(_:_:)
func MusicPlayerGetSequence(inPlayer MusicPlayer, outSequence *MusicSequence) int32 {
	result, callErr := TryMusicPlayerGetSequence(inPlayer, outSequence)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicPlayerGetTimeSymbol uintptr
var _musicPlayerGetTimeErr error

// TryMusicPlayerGetTime is like [MusicPlayerGetTime] but returns an error
// instead of panicking if MusicPlayerGetTime is unavailable at run time.
func TryMusicPlayerGetTime(inPlayer MusicPlayer, outTime *MusicTimeStamp) (int32, error) {
	if _musicPlayerGetTimeSymbol == 0 {
		return 0, symbolCallError("MusicPlayerGetTime", "10.0", _musicPlayerGetTimeErr)
	}
	_r1 := appleffi.Call2(_musicPlayerGetTimeSymbol, uintptr(inPlayer), uintptr(unsafe.Pointer(outTime)))
	return int32(_r1), nil
}

// MusicPlayerGetTime gets the playback point for a music player, in beats.
//
// It panics if MusicPlayerGetTime is unavailable at run time;
// use [TryMusicPlayerGetTime] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicPlayerGetTime(_:_:)
func MusicPlayerGetTime(inPlayer MusicPlayer, outTime *MusicTimeStamp) int32 {
	result, callErr := TryMusicPlayerGetTime(inPlayer, outTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicPlayerIsPlayingSymbol uintptr
var _musicPlayerIsPlayingErr error

// TryMusicPlayerIsPlaying is like [MusicPlayerIsPlaying] but returns an error
// instead of panicking if MusicPlayerIsPlaying is unavailable at run time.
func TryMusicPlayerIsPlaying(inPlayer MusicPlayer, outIsPlaying *bool) (int32, error) {
	if _musicPlayerIsPlayingSymbol == 0 {
		return 0, symbolCallError("MusicPlayerIsPlaying", "10.2", _musicPlayerIsPlayingErr)
	}
	_r1 := appleffi.Call2(_musicPlayerIsPlayingSymbol, uintptr(inPlayer), uintptr(unsafe.Pointer(outIsPlaying)))
	return int32(_r1), nil
}

// MusicPlayerIsPlaying indicates whether or not a music player is playing.
//
// It panics if MusicPlayerIsPlaying is unavailable at run time;
// use [TryMusicPlayerIsPlaying] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicPlayerIsPlaying(_:_:)
func MusicPlayerIsPlaying(inPlayer MusicPlayer, outIsPlaying *bool) int32 {
	result, callErr := TryMusicPlayerIsPlaying(inPlayer, outIsPlaying)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicPlayerPrerollSymbol uintptr
var _musicPlayerPrerollErr error

// TryMusicPlayerPreroll is like [MusicPlayerPreroll] but returns an error
// instead of panicking if MusicPlayerPreroll is unavailable at run time.
func TryMusicPlayerPreroll(inPlayer MusicPlayer) (int32, error) {
	if _musicPlayerPrerollSymbol == 0 {
		return 0, symbolCallError("MusicPlayerPreroll", "10.0", _musicPlayerPrerollErr)
	}
	_r1 := appleffi.Call1(_musicPlayerPrerollSymbol, uintptr(inPlayer))
	return int32(_r1), nil
}

// MusicPlayerPreroll prepares a music player to play.
//
// It panics if MusicPlayerPreroll is unavailable at run time;
// use [TryMusicPlayerPreroll] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicPlayerPreroll(_:)
func MusicPlayerPreroll(inPlayer MusicPlayer) int32 {
	result, callErr := TryMusicPlayerPreroll(inPlayer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicPlayerSetPlayRateScalarSymbol uintptr
var _musicPlayerSetPlayRateScalarErr error

// TryMusicPlayerSetPlayRateScalar is like [MusicPlayerSetPlayRateScalar] but returns an error
// instead of panicking if MusicPlayerSetPlayRateScalar is unavailable at run time.
func TryMusicPlayerSetPlayRateScalar(inPlayer MusicPlayer, inScaleRate float64) (int32, error) {
	if _musicPlayerSetPlayRateScalarSymbol == 0 {
		return 0, symbolCallError("MusicPlayerSetPlayRateScalar", "10.3", _musicPlayerSetPlayRateScalarErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(inPlayer)
	_args[1] = uintptr(math.Float64bits(inScaleRate))
	_r1, _, _ := appleffi.Call(_musicPlayerSetPlayRateScalarSymbol, 2, &_args, 0x2)
	return int32(_r1), nil
}

// MusicPlayerSetPlayRateScalar sets a playback rate multiplier for a music player.
//
// It panics if MusicPlayerSetPlayRateScalar is unavailable at run time;
// use [TryMusicPlayerSetPlayRateScalar] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicPlayerSetPlayRateScalar(_:_:)
func MusicPlayerSetPlayRateScalar(inPlayer MusicPlayer, inScaleRate float64) int32 {
	result, callErr := TryMusicPlayerSetPlayRateScalar(inPlayer, inScaleRate)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicPlayerSetSequenceSymbol uintptr
var _musicPlayerSetSequenceErr error

// TryMusicPlayerSetSequence is like [MusicPlayerSetSequence] but returns an error
// instead of panicking if MusicPlayerSetSequence is unavailable at run time.
func TryMusicPlayerSetSequence(inPlayer MusicPlayer, inSequence MusicSequence) (int32, error) {
	if _musicPlayerSetSequenceSymbol == 0 {
		return 0, symbolCallError("MusicPlayerSetSequence", "10.0", _musicPlayerSetSequenceErr)
	}
	_r1 := appleffi.Call2(_musicPlayerSetSequenceSymbol, uintptr(inPlayer), uintptr(inSequence))
	return int32(_r1), nil
}

// MusicPlayerSetSequence sets the music sequence for the music player to play.
//
// It panics if MusicPlayerSetSequence is unavailable at run time;
// use [TryMusicPlayerSetSequence] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicPlayerSetSequence(_:_:)
func MusicPlayerSetSequence(inPlayer MusicPlayer, inSequence MusicSequence) int32 {
	result, callErr := TryMusicPlayerSetSequence(inPlayer, inSequence)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicPlayerSetTimeSymbol uintptr
var _musicPlayerSetTimeErr error

// TryMusicPlayerSetTime is like [MusicPlayerSetTime] but returns an error
// instead of panicking if MusicPlayerSetTime is unavailable at run time.
func TryMusicPlayerSetTime(inPlayer MusicPlayer, inTime MusicTimeStamp) (int32, error) {
	if _musicPlayerSetTimeSymbol == 0 {
		return 0, symbolCallError("MusicPlayerSetTime", "10.0", _musicPlayerSetTimeErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(inPlayer)
	_args[1] = uintptr(math.Float64bits(float64(inTime)))
	_r1, _, _ := appleffi.Call(_musicPlayerSetTimeSymbol, 2, &_args, 0x2)
	return int32(_r1), nil
}

// MusicPlayerSetTime sets the playback point for a music player, in beats.
//
// It panics if MusicPlayerSetTime is unavailable at run time;
// use [TryMusicPlayerSetTime] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicPlayerSetTime(_:_:)
func MusicPlayerSetTime(inPlayer MusicPlayer, inTime MusicTimeStamp) int32 {
	result, callErr := TryMusicPlayerSetTime(inPlayer, inTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicPlayerStartSymbol uintptr
var _musicPlayerStartErr error

// TryMusicPlayerStart is like [MusicPlayerStart] but returns an error
// instead of panicking if MusicPlayerStart is unavailable at run time.
func TryMusicPlayerStart(inPlayer MusicPlayer) (int32, error) {
	if _musicPlayerStartSymbol == 0 {
		return 0, symbolCallError("MusicPlayerStart", "10.0", _musicPlayerStartErr)
	}
	_r1 := appleffi.Call1(_musicPlayerStartSymbol, uintptr(inPlayer))
	return int32(_r1), nil
}

// MusicPlayerStart starts playback of a music player.
//
// It panics if MusicPlayerStart is unavailable at run time;
// use [TryMusicPlayerStart] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicPlayerStart(_:)
func MusicPlayerStart(inPlayer MusicPlayer) int32 {
	result, callErr := TryMusicPlayerStart(inPlayer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicPlayerStopSymbol uintptr
var _musicPlayerStopErr error

// TryMusicPlayerStop is like [MusicPlayerStop] but returns an error
// instead of panicking if MusicPlayerStop is unavailable at run time.
func TryMusicPlayerStop(inPlayer MusicPlayer) (int32, error) {
	if _musicPlayerStopSymbol == 0 {
		return 0, symbolCallError("MusicPlayerStop", "10.0", _musicPlayerStopErr)
	}
	_r1 := appleffi.Call1(_musicPlayerStopSymbol, uintptr(inPlayer))
	return int32(_r1), nil
}

// MusicPlayerStop stops playback of a music player.
//
// It panics if MusicPlayerStop is unavailable at run time;
// use [TryMusicPlayerStop] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicPlayerStop(_:)
func MusicPlayerStop(inPlayer MusicPlayer) int32 {
	result, callErr := TryMusicPlayerStop(inPlayer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceBarBeatTimeToBeatsSymbol uintptr
var _musicSequenceBarBeatTimeToBeatsErr error

// TryMusicSequenceBarBeatTimeToBeats is like [MusicSequenceBarBeatTimeToBeats] but returns an error
// instead of panicking if MusicSequenceBarBeatTimeToBeats is unavailable at run time.
func TryMusicSequenceBarBeatTimeToBeats(inSequence MusicSequence, inBarBeatTime *CABarBeatTime, outBeats *MusicTimeStamp) (int32, error) {
	if _musicSequenceBarBeatTimeToBeatsSymbol == 0 {
		return 0, symbolCallError("MusicSequenceBarBeatTimeToBeats", "10.5", _musicSequenceBarBeatTimeToBeatsErr)
	}
	_r1 := appleffi.Call3(_musicSequenceBarBeatTimeToBeatsSymbol, uintptr(inSequence), uintptr(unsafe.Pointer(inBarBeatTime)), uintptr(unsafe.Pointer(outBeats)))
	return int32(_r1), nil
}

// MusicSequenceBarBeatTimeToBeats formats a music sequence’s bar-beat time to its beat time.
//
// It panics if MusicSequenceBarBeatTimeToBeats is unavailable at run time;
// use [TryMusicSequenceBarBeatTimeToBeats] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceBarBeatTimeToBeats(_:_:_:)
func MusicSequenceBarBeatTimeToBeats(inSequence MusicSequence, inBarBeatTime *CABarBeatTime, outBeats *MusicTimeStamp) int32 {
	result, callErr := TryMusicSequenceBarBeatTimeToBeats(inSequence, inBarBeatTime, outBeats)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceBeatsToBarBeatTimeSymbol uintptr
var _musicSequenceBeatsToBarBeatTimeErr error

// TryMusicSequenceBeatsToBarBeatTime is like [MusicSequenceBeatsToBarBeatTime] but returns an error
// instead of panicking if MusicSequenceBeatsToBarBeatTime is unavailable at run time.
func TryMusicSequenceBeatsToBarBeatTime(inSequence MusicSequence, inBeats MusicTimeStamp, inSubbeatDivisor uint32, outBarBeatTime *CABarBeatTime) (int32, error) {
	if _musicSequenceBeatsToBarBeatTimeSymbol == 0 {
		return 0, symbolCallError("MusicSequenceBeatsToBarBeatTime", "10.5", _musicSequenceBeatsToBarBeatTimeErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if outBarBeatTime != nil {
		_pinner.Pin(outBarBeatTime)
	}
	_args[0] = uintptr(inSequence)
	_args[1] = uintptr(math.Float64bits(float64(inBeats)))
	_args[2] = uintptr(inSubbeatDivisor)
	_args[3] = uintptr(unsafe.Pointer(outBarBeatTime))
	_r1, _, _ := appleffi.Call(_musicSequenceBeatsToBarBeatTimeSymbol, 4, &_args, 0x2)
	return int32(_r1), nil
}

// MusicSequenceBeatsToBarBeatTime formats a music sequence’s beat time to its bar-beat time.
//
// It panics if MusicSequenceBeatsToBarBeatTime is unavailable at run time;
// use [TryMusicSequenceBeatsToBarBeatTime] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceBeatsToBarBeatTime(_:_:_:_:)
func MusicSequenceBeatsToBarBeatTime(inSequence MusicSequence, inBeats MusicTimeStamp, inSubbeatDivisor uint32, outBarBeatTime *CABarBeatTime) int32 {
	result, callErr := TryMusicSequenceBeatsToBarBeatTime(inSequence, inBeats, inSubbeatDivisor, outBarBeatTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceDisposeTrackSymbol uintptr
var _musicSequenceDisposeTrackErr error

// TryMusicSequenceDisposeTrack is like [MusicSequenceDisposeTrack] but returns an error
// instead of panicking if MusicSequenceDisposeTrack is unavailable at run time.
func TryMusicSequenceDisposeTrack(inSequence MusicSequence, inTrack MusicTrack) (int32, error) {
	if _musicSequenceDisposeTrackSymbol == 0 {
		return 0, symbolCallError("MusicSequenceDisposeTrack", "10.0", _musicSequenceDisposeTrackErr)
	}
	_r1 := appleffi.Call2(_musicSequenceDisposeTrackSymbol, uintptr(inSequence), uintptr(inTrack))
	return int32(_r1), nil
}

// MusicSequenceDisposeTrack removes a music track from a music sequence, and disposes of the track.
//
// It panics if MusicSequenceDisposeTrack is unavailable at run time;
// use [TryMusicSequenceDisposeTrack] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceDisposeTrack(_:_:)
func MusicSequenceDisposeTrack(inSequence MusicSequence, inTrack MusicTrack) int32 {
	result, callErr := TryMusicSequenceDisposeTrack(inSequence, inTrack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceFileCreateSymbol uintptr
var _musicSequenceFileCreateErr error

// TryMusicSequenceFileCreate is like [MusicSequenceFileCreate] but returns an error
// instead of panicking if MusicSequenceFileCreate is unavailable at run time.
func TryMusicSequenceFileCreate(inSequence MusicSequence, inFileRef corefoundation.CFURLRef, inFileType MusicSequenceFileTypeID, inFlags MusicSequenceFileFlags, inResolution int16) (int32, error) {
	if _musicSequenceFileCreateSymbol == 0 {
		return 0, symbolCallError("MusicSequenceFileCreate", "10.5", _musicSequenceFileCreateErr)
	}
	_r1 := appleffi.Call5(_musicSequenceFileCreateSymbol, uintptr(inSequence), uintptr(inFileRef), uintptr(inFileType), uintptr(inFlags), uintptr(inResolution))
	return int32(_r1), nil
}

// MusicSequenceFileCreate creates a MIDI file from the events in a music sequence.
//
// It panics if MusicSequenceFileCreate is unavailable at run time;
// use [TryMusicSequenceFileCreate] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceFileCreate(_:_:_:_:_:)
func MusicSequenceFileCreate(inSequence MusicSequence, inFileRef corefoundation.CFURLRef, inFileType MusicSequenceFileTypeID, inFlags MusicSequenceFileFlags, inResolution int16) int32 {
	result, callErr := TryMusicSequenceFileCreate(inSequence, inFileRef, inFileType, inFlags, inResolution)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceFileCreateDataSymbol uintptr
var _musicSequenceFileCreateDataErr error

// TryMusicSequenceFileCreateData is like [MusicSequenceFileCreateData] but returns an error
// instead of panicking if MusicSequenceFileCreateData is unavailable at run time.
func TryMusicSequenceFileCreateData(inSequence MusicSequence, inFileType MusicSequenceFileTypeID, inFlags MusicSequenceFileFlags, inResolution int16, outData *corefoundation.CFDataRef) (int32, error) {
	if _musicSequenceFileCreateDataSymbol == 0 {
		return 0, symbolCallError("MusicSequenceFileCreateData", "10.5", _musicSequenceFileCreateDataErr)
	}
	_r1 := appleffi.Call5(_musicSequenceFileCreateDataSymbol, uintptr(inSequence), uintptr(inFileType), uintptr(inFlags), uintptr(inResolution), uintptr(unsafe.Pointer(outData)))
	return int32(_r1), nil
}

// MusicSequenceFileCreateData creates a data object containing the events from a music sequence.
//
// It panics if MusicSequenceFileCreateData is unavailable at run time;
// use [TryMusicSequenceFileCreateData] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceFileCreateData(_:_:_:_:_:)
func MusicSequenceFileCreateData(inSequence MusicSequence, inFileType MusicSequenceFileTypeID, inFlags MusicSequenceFileFlags, inResolution int16, outData *corefoundation.CFDataRef) int32 {
	result, callErr := TryMusicSequenceFileCreateData(inSequence, inFileType, inFlags, inResolution, outData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceFileLoadSymbol uintptr
var _musicSequenceFileLoadErr error

// TryMusicSequenceFileLoad is like [MusicSequenceFileLoad] but returns an error
// instead of panicking if MusicSequenceFileLoad is unavailable at run time.
func TryMusicSequenceFileLoad(inSequence MusicSequence, inFileRef corefoundation.CFURLRef, inFileTypeHint MusicSequenceFileTypeID, inFlags MusicSequenceLoadFlags) (int32, error) {
	if _musicSequenceFileLoadSymbol == 0 {
		return 0, symbolCallError("MusicSequenceFileLoad", "10.5", _musicSequenceFileLoadErr)
	}
	_r1 := appleffi.Call4(_musicSequenceFileLoadSymbol, uintptr(inSequence), uintptr(inFileRef), uintptr(inFileTypeHint), uintptr(inFlags))
	return int32(_r1), nil
}

// MusicSequenceFileLoad loads data into a music sequence from a URL reference.
//
// It panics if MusicSequenceFileLoad is unavailable at run time;
// use [TryMusicSequenceFileLoad] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceFileLoad(_:_:_:_:)
func MusicSequenceFileLoad(inSequence MusicSequence, inFileRef corefoundation.CFURLRef, inFileTypeHint MusicSequenceFileTypeID, inFlags MusicSequenceLoadFlags) int32 {
	result, callErr := TryMusicSequenceFileLoad(inSequence, inFileRef, inFileTypeHint, inFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceFileLoadDataSymbol uintptr
var _musicSequenceFileLoadDataErr error

// TryMusicSequenceFileLoadData is like [MusicSequenceFileLoadData] but returns an error
// instead of panicking if MusicSequenceFileLoadData is unavailable at run time.
func TryMusicSequenceFileLoadData(inSequence MusicSequence, inData corefoundation.CFDataRef, inFileTypeHint MusicSequenceFileTypeID, inFlags MusicSequenceLoadFlags) (int32, error) {
	if _musicSequenceFileLoadDataSymbol == 0 {
		return 0, symbolCallError("MusicSequenceFileLoadData", "10.5", _musicSequenceFileLoadDataErr)
	}
	_r1 := appleffi.Call4(_musicSequenceFileLoadDataSymbol, uintptr(inSequence), uintptr(inData), uintptr(inFileTypeHint), uintptr(inFlags))
	return int32(_r1), nil
}

// MusicSequenceFileLoadData load data into a music sequence from a data reference.
//
// It panics if MusicSequenceFileLoadData is unavailable at run time;
// use [TryMusicSequenceFileLoadData] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceFileLoadData(_:_:_:_:)
func MusicSequenceFileLoadData(inSequence MusicSequence, inData corefoundation.CFDataRef, inFileTypeHint MusicSequenceFileTypeID, inFlags MusicSequenceLoadFlags) int32 {
	result, callErr := TryMusicSequenceFileLoadData(inSequence, inData, inFileTypeHint, inFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceGetAUGraphSymbol uintptr
var _musicSequenceGetAUGraphErr error

// TryMusicSequenceGetAUGraph is like [MusicSequenceGetAUGraph] but returns an error
// instead of panicking if MusicSequenceGetAUGraph is unavailable at run time.
func TryMusicSequenceGetAUGraph(inSequence MusicSequence, outGraph *AUGraph) (int32, error) {
	if _musicSequenceGetAUGraphSymbol == 0 {
		return 0, symbolCallError("MusicSequenceGetAUGraph", "10.0", _musicSequenceGetAUGraphErr)
	}
	_r1 := appleffi.Call2(_musicSequenceGetAUGraphSymbol, uintptr(inSequence), uintptr(unsafe.Pointer(outGraph)))
	return int32(_r1), nil
}

// MusicSequenceGetAUGraph gets the audio processing graph associated with a music sequence.
//
// It panics if MusicSequenceGetAUGraph is unavailable at run time;
// use [TryMusicSequenceGetAUGraph] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceGetAUGraph(_:_:)
func MusicSequenceGetAUGraph(inSequence MusicSequence, outGraph *AUGraph) int32 {
	result, callErr := TryMusicSequenceGetAUGraph(inSequence, outGraph)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceGetBeatsForSecondsSymbol uintptr
var _musicSequenceGetBeatsForSecondsErr error

// TryMusicSequenceGetBeatsForSeconds is like [MusicSequenceGetBeatsForSeconds] but returns an error
// instead of panicking if MusicSequenceGetBeatsForSeconds is unavailable at run time.
func TryMusicSequenceGetBeatsForSeconds(inSequence MusicSequence, inSeconds float64, outBeats *MusicTimeStamp) (int32, error) {
	if _musicSequenceGetBeatsForSecondsSymbol == 0 {
		return 0, symbolCallError("MusicSequenceGetBeatsForSeconds", "10.2", _musicSequenceGetBeatsForSecondsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if outBeats != nil {
		_pinner.Pin(outBeats)
	}
	_args[0] = uintptr(inSequence)
	_args[1] = uintptr(math.Float64bits(inSeconds))
	_args[2] = uintptr(unsafe.Pointer(outBeats))
	_r1, _, _ := appleffi.Call(_musicSequenceGetBeatsForSecondsSymbol, 3, &_args, 0x2)
	return int32(_r1), nil
}

// MusicSequenceGetBeatsForSeconds calculates the number of beats that correspond to a number of seconds.
//
// It panics if MusicSequenceGetBeatsForSeconds is unavailable at run time;
// use [TryMusicSequenceGetBeatsForSeconds] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceGetBeatsForSeconds(_:_:_:)
func MusicSequenceGetBeatsForSeconds(inSequence MusicSequence, inSeconds float64, outBeats *MusicTimeStamp) int32 {
	result, callErr := TryMusicSequenceGetBeatsForSeconds(inSequence, inSeconds, outBeats)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceGetIndTrackSymbol uintptr
var _musicSequenceGetIndTrackErr error

// TryMusicSequenceGetIndTrack is like [MusicSequenceGetIndTrack] but returns an error
// instead of panicking if MusicSequenceGetIndTrack is unavailable at run time.
func TryMusicSequenceGetIndTrack(inSequence MusicSequence, inTrackIndex uint32, outTrack *MusicTrack) (int32, error) {
	if _musicSequenceGetIndTrackSymbol == 0 {
		return 0, symbolCallError("MusicSequenceGetIndTrack", "10.0", _musicSequenceGetIndTrackErr)
	}
	_r1 := appleffi.Call3(_musicSequenceGetIndTrackSymbol, uintptr(inSequence), uintptr(inTrackIndex), uintptr(unsafe.Pointer(outTrack)))
	return int32(_r1), nil
}

// MusicSequenceGetIndTrack gets the music track at the specified track index.
//
// It panics if MusicSequenceGetIndTrack is unavailable at run time;
// use [TryMusicSequenceGetIndTrack] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceGetIndTrack(_:_:_:)
func MusicSequenceGetIndTrack(inSequence MusicSequence, inTrackIndex uint32, outTrack *MusicTrack) int32 {
	result, callErr := TryMusicSequenceGetIndTrack(inSequence, inTrackIndex, outTrack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceGetInfoDictionarySymbol uintptr
var _musicSequenceGetInfoDictionaryErr error

// TryMusicSequenceGetInfoDictionary is like [MusicSequenceGetInfoDictionary] but returns an error
// instead of panicking if MusicSequenceGetInfoDictionary is unavailable at run time.
func TryMusicSequenceGetInfoDictionary(inSequence MusicSequence) (corefoundation.CFDictionaryRef, error) {
	if _musicSequenceGetInfoDictionarySymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("MusicSequenceGetInfoDictionary", "10.5", _musicSequenceGetInfoDictionaryErr)
	}
	_r1 := appleffi.Call1(_musicSequenceGetInfoDictionarySymbol, uintptr(inSequence))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// MusicSequenceGetInfoDictionary returns a dictionary containing music sequence information.
//
// It panics if MusicSequenceGetInfoDictionary is unavailable at run time;
// use [TryMusicSequenceGetInfoDictionary] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceGetInfoDictionary(_:)
func MusicSequenceGetInfoDictionary(inSequence MusicSequence) corefoundation.CFDictionaryRef {
	result, callErr := TryMusicSequenceGetInfoDictionary(inSequence)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceGetSecondsForBeatsSymbol uintptr
var _musicSequenceGetSecondsForBeatsErr error

// TryMusicSequenceGetSecondsForBeats is like [MusicSequenceGetSecondsForBeats] but returns an error
// instead of panicking if MusicSequenceGetSecondsForBeats is unavailable at run time.
func TryMusicSequenceGetSecondsForBeats(inSequence MusicSequence, inBeats MusicTimeStamp, outSeconds *float64) (int32, error) {
	if _musicSequenceGetSecondsForBeatsSymbol == 0 {
		return 0, symbolCallError("MusicSequenceGetSecondsForBeats", "10.2", _musicSequenceGetSecondsForBeatsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if outSeconds != nil {
		_pinner.Pin(outSeconds)
	}
	_args[0] = uintptr(inSequence)
	_args[1] = uintptr(math.Float64bits(float64(inBeats)))
	_args[2] = uintptr(unsafe.Pointer(outSeconds))
	_r1, _, _ := appleffi.Call(_musicSequenceGetSecondsForBeatsSymbol, 3, &_args, 0x2)
	return int32(_r1), nil
}

// MusicSequenceGetSecondsForBeats calculates the number of seconds that correspond to a number of beats.
//
// It panics if MusicSequenceGetSecondsForBeats is unavailable at run time;
// use [TryMusicSequenceGetSecondsForBeats] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceGetSecondsForBeats(_:_:_:)
func MusicSequenceGetSecondsForBeats(inSequence MusicSequence, inBeats MusicTimeStamp, outSeconds *float64) int32 {
	result, callErr := TryMusicSequenceGetSecondsForBeats(inSequence, inBeats, outSeconds)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceGetSequenceTypeSymbol uintptr
var _musicSequenceGetSequenceTypeErr error

// TryMusicSequenceGetSequenceType is like [MusicSequenceGetSequenceType] but returns an error
// instead of panicking if MusicSequenceGetSequenceType is unavailable at run time.
func TryMusicSequenceGetSequenceType(inSequence MusicSequence, outType *MusicSequenceType) (int32, error) {
	if _musicSequenceGetSequenceTypeSymbol == 0 {
		return 0, symbolCallError("MusicSequenceGetSequenceType", "10.5", _musicSequenceGetSequenceTypeErr)
	}
	_r1 := appleffi.Call2(_musicSequenceGetSequenceTypeSymbol, uintptr(inSequence), uintptr(unsafe.Pointer(outType)))
	return int32(_r1), nil
}

// MusicSequenceGetSequenceType gets the sequence type for a music sequence.
//
// It panics if MusicSequenceGetSequenceType is unavailable at run time;
// use [TryMusicSequenceGetSequenceType] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceGetSequenceType(_:_:)
func MusicSequenceGetSequenceType(inSequence MusicSequence, outType *MusicSequenceType) int32 {
	result, callErr := TryMusicSequenceGetSequenceType(inSequence, outType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceGetTempoTrackSymbol uintptr
var _musicSequenceGetTempoTrackErr error

// TryMusicSequenceGetTempoTrack is like [MusicSequenceGetTempoTrack] but returns an error
// instead of panicking if MusicSequenceGetTempoTrack is unavailable at run time.
func TryMusicSequenceGetTempoTrack(inSequence MusicSequence, outTrack *MusicTrack) (int32, error) {
	if _musicSequenceGetTempoTrackSymbol == 0 {
		return 0, symbolCallError("MusicSequenceGetTempoTrack", "10.1", _musicSequenceGetTempoTrackErr)
	}
	_r1 := appleffi.Call2(_musicSequenceGetTempoTrackSymbol, uintptr(inSequence), uintptr(unsafe.Pointer(outTrack)))
	return int32(_r1), nil
}

// MusicSequenceGetTempoTrack gets the tempo track for a music sequence.
//
// It panics if MusicSequenceGetTempoTrack is unavailable at run time;
// use [TryMusicSequenceGetTempoTrack] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceGetTempoTrack(_:_:)
func MusicSequenceGetTempoTrack(inSequence MusicSequence, outTrack *MusicTrack) int32 {
	result, callErr := TryMusicSequenceGetTempoTrack(inSequence, outTrack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceGetTrackCountSymbol uintptr
var _musicSequenceGetTrackCountErr error

// TryMusicSequenceGetTrackCount is like [MusicSequenceGetTrackCount] but returns an error
// instead of panicking if MusicSequenceGetTrackCount is unavailable at run time.
func TryMusicSequenceGetTrackCount(inSequence MusicSequence, outNumberOfTracks *uint32) (int32, error) {
	if _musicSequenceGetTrackCountSymbol == 0 {
		return 0, symbolCallError("MusicSequenceGetTrackCount", "10.0", _musicSequenceGetTrackCountErr)
	}
	_r1 := appleffi.Call2(_musicSequenceGetTrackCountSymbol, uintptr(inSequence), uintptr(unsafe.Pointer(outNumberOfTracks)))
	return int32(_r1), nil
}

// MusicSequenceGetTrackCount gets the number of music tracks owned by a music sequence.
//
// It panics if MusicSequenceGetTrackCount is unavailable at run time;
// use [TryMusicSequenceGetTrackCount] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceGetTrackCount(_:_:)
func MusicSequenceGetTrackCount(inSequence MusicSequence, outNumberOfTracks *uint32) int32 {
	result, callErr := TryMusicSequenceGetTrackCount(inSequence, outNumberOfTracks)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceGetTrackIndexSymbol uintptr
var _musicSequenceGetTrackIndexErr error

// TryMusicSequenceGetTrackIndex is like [MusicSequenceGetTrackIndex] but returns an error
// instead of panicking if MusicSequenceGetTrackIndex is unavailable at run time.
func TryMusicSequenceGetTrackIndex(inSequence MusicSequence, inTrack MusicTrack, outTrackIndex *uint32) (int32, error) {
	if _musicSequenceGetTrackIndexSymbol == 0 {
		return 0, symbolCallError("MusicSequenceGetTrackIndex", "10.0", _musicSequenceGetTrackIndexErr)
	}
	_r1 := appleffi.Call3(_musicSequenceGetTrackIndexSymbol, uintptr(inSequence), uintptr(inTrack), uintptr(unsafe.Pointer(outTrackIndex)))
	return int32(_r1), nil
}

// MusicSequenceGetTrackIndex gets the index number for a specified music track.
//
// It panics if MusicSequenceGetTrackIndex is unavailable at run time;
// use [TryMusicSequenceGetTrackIndex] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceGetTrackIndex(_:_:_:)
func MusicSequenceGetTrackIndex(inSequence MusicSequence, inTrack MusicTrack, outTrackIndex *uint32) int32 {
	result, callErr := TryMusicSequenceGetTrackIndex(inSequence, inTrack, outTrackIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceLoadSMFDataWithFlagsSymbol uintptr
var _musicSequenceLoadSMFDataWithFlagsErr error

// TryMusicSequenceLoadSMFDataWithFlags is like [MusicSequenceLoadSMFDataWithFlags] but returns an error
// instead of panicking if MusicSequenceLoadSMFDataWithFlags is unavailable at run time.
func TryMusicSequenceLoadSMFDataWithFlags(inSequence MusicSequence, inData corefoundation.CFDataRef, inFlags MusicSequenceLoadFlags) (int32, error) {
	if _musicSequenceLoadSMFDataWithFlagsSymbol == 0 {
		return 0, symbolCallError("MusicSequenceLoadSMFDataWithFlags", "10.3", _musicSequenceLoadSMFDataWithFlagsErr)
	}
	_r1 := appleffi.Call3(_musicSequenceLoadSMFDataWithFlagsSymbol, uintptr(inSequence), uintptr(inData), uintptr(inFlags))
	return int32(_r1), nil
}

// MusicSequenceLoadSMFDataWithFlags.
//
// It panics if MusicSequenceLoadSMFDataWithFlags is unavailable at run time;
// use [TryMusicSequenceLoadSMFDataWithFlags] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceLoadSMFDataWithFlags
func MusicSequenceLoadSMFDataWithFlags(inSequence MusicSequence, inData corefoundation.CFDataRef, inFlags MusicSequenceLoadFlags) int32 {
	result, callErr := TryMusicSequenceLoadSMFDataWithFlags(inSequence, inData, inFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceLoadSMFWithFlagsSymbol uintptr
var _musicSequenceLoadSMFWithFlagsErr error

// TryMusicSequenceLoadSMFWithFlags is like [MusicSequenceLoadSMFWithFlags] but returns an error
// instead of panicking if MusicSequenceLoadSMFWithFlags is unavailable at run time.
func TryMusicSequenceLoadSMFWithFlags(inSequence MusicSequence, inFileRef uintptr, inFlags MusicSequenceLoadFlags) (int32, error) {
	if _musicSequenceLoadSMFWithFlagsSymbol == 0 {
		return 0, symbolCallError("MusicSequenceLoadSMFWithFlags", "10.3", _musicSequenceLoadSMFWithFlagsErr)
	}
	_r1 := appleffi.Call3(_musicSequenceLoadSMFWithFlagsSymbol, uintptr(inSequence), inFileRef, uintptr(inFlags))
	return int32(_r1), nil
}

// MusicSequenceLoadSMFWithFlags.
//
// It panics if MusicSequenceLoadSMFWithFlags is unavailable at run time;
// use [TryMusicSequenceLoadSMFWithFlags] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceLoadSMFWithFlags
func MusicSequenceLoadSMFWithFlags(inSequence MusicSequence, inFileRef uintptr, inFlags MusicSequenceLoadFlags) int32 {
	result, callErr := TryMusicSequenceLoadSMFWithFlags(inSequence, inFileRef, inFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceNewTrackSymbol uintptr
var _musicSequenceNewTrackErr error

// TryMusicSequenceNewTrack is like [MusicSequenceNewTrack] but returns an error
// instead of panicking if MusicSequenceNewTrack is unavailable at run time.
func TryMusicSequenceNewTrack(inSequence MusicSequence, outTrack *MusicTrack) (int32, error) {
	if _musicSequenceNewTrackSymbol == 0 {
		return 0, symbolCallError("MusicSequenceNewTrack", "10.0", _musicSequenceNewTrackErr)
	}
	_r1 := appleffi.Call2(_musicSequenceNewTrackSymbol, uintptr(inSequence), uintptr(unsafe.Pointer(outTrack)))
	return int32(_r1), nil
}

// MusicSequenceNewTrack add a new, empty music track to a music sequence.
//
// It panics if MusicSequenceNewTrack is unavailable at run time;
// use [TryMusicSequenceNewTrack] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceNewTrack(_:_:)
func MusicSequenceNewTrack(inSequence MusicSequence, outTrack *MusicTrack) int32 {
	result, callErr := TryMusicSequenceNewTrack(inSequence, outTrack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceReverseSymbol uintptr
var _musicSequenceReverseErr error

// TryMusicSequenceReverse is like [MusicSequenceReverse] but returns an error
// instead of panicking if MusicSequenceReverse is unavailable at run time.
func TryMusicSequenceReverse(inSequence MusicSequence) (int32, error) {
	if _musicSequenceReverseSymbol == 0 {
		return 0, symbolCallError("MusicSequenceReverse", "10.0", _musicSequenceReverseErr)
	}
	_r1 := appleffi.Call1(_musicSequenceReverseSymbol, uintptr(inSequence))
	return int32(_r1), nil
}

// MusicSequenceReverse reverses the MIDI and tempo events in a music sequence, so the start becomes the end.
//
// It panics if MusicSequenceReverse is unavailable at run time;
// use [TryMusicSequenceReverse] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceReverse(_:)
func MusicSequenceReverse(inSequence MusicSequence) int32 {
	result, callErr := TryMusicSequenceReverse(inSequence)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceSaveMIDIFileSymbol uintptr
var _musicSequenceSaveMIDIFileErr error

// TryMusicSequenceSaveMIDIFile is like [MusicSequenceSaveMIDIFile] but returns an error
// instead of panicking if MusicSequenceSaveMIDIFile is unavailable at run time.
func TryMusicSequenceSaveMIDIFile(inSequence MusicSequence, inParentDirectory uintptr, inFileName corefoundation.CFStringRef, inResolution uint16, inFlags uint32) (int32, error) {
	if _musicSequenceSaveMIDIFileSymbol == 0 {
		return 0, symbolCallError("MusicSequenceSaveMIDIFile", "10.4", _musicSequenceSaveMIDIFileErr)
	}
	_r1 := appleffi.Call5(_musicSequenceSaveMIDIFileSymbol, uintptr(inSequence), inParentDirectory, uintptr(inFileName), uintptr(inResolution), uintptr(inFlags))
	return int32(_r1), nil
}

// MusicSequenceSaveMIDIFile.
//
// It panics if MusicSequenceSaveMIDIFile is unavailable at run time;
// use [TryMusicSequenceSaveMIDIFile] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceSaveMIDIFile
func MusicSequenceSaveMIDIFile(inSequence MusicSequence, inParentDirectory uintptr, inFileName corefoundation.CFStringRef, inResolution uint16, inFlags uint32) int32 {
	result, callErr := TryMusicSequenceSaveMIDIFile(inSequence, inParentDirectory, inFileName, inResolution, inFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceSaveSMFDataSymbol uintptr
var _musicSequenceSaveSMFDataErr error

// TryMusicSequenceSaveSMFData is like [MusicSequenceSaveSMFData] but returns an error
// instead of panicking if MusicSequenceSaveSMFData is unavailable at run time.
func TryMusicSequenceSaveSMFData(inSequence MusicSequence, outData *corefoundation.CFDataRef, inResolution uint16) (int32, error) {
	if _musicSequenceSaveSMFDataSymbol == 0 {
		return 0, symbolCallError("MusicSequenceSaveSMFData", "10.2", _musicSequenceSaveSMFDataErr)
	}
	_r1 := appleffi.Call3(_musicSequenceSaveSMFDataSymbol, uintptr(inSequence), uintptr(unsafe.Pointer(outData)), uintptr(inResolution))
	return int32(_r1), nil
}

// MusicSequenceSaveSMFData.
//
// It panics if MusicSequenceSaveSMFData is unavailable at run time;
// use [TryMusicSequenceSaveSMFData] to get an error instead.
//
// Introduced in macOS 10.2.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceSaveSMFData
func MusicSequenceSaveSMFData(inSequence MusicSequence, outData *corefoundation.CFDataRef, inResolution uint16) int32 {
	result, callErr := TryMusicSequenceSaveSMFData(inSequence, outData, inResolution)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceSetAUGraphSymbol uintptr
var _musicSequenceSetAUGraphErr error

// TryMusicSequenceSetAUGraph is like [MusicSequenceSetAUGraph] but returns an error
// instead of panicking if MusicSequenceSetAUGraph is unavailable at run time.
func TryMusicSequenceSetAUGraph(inSequence MusicSequence, inGraph AUGraph) (int32, error) {
	if _musicSequenceSetAUGraphSymbol == 0 {
		return 0, symbolCallError("MusicSequenceSetAUGraph", "10.0", _musicSequenceSetAUGraphErr)
	}
	_r1 := appleffi.Call2(_musicSequenceSetAUGraphSymbol, uintptr(inSequence), uintptr(inGraph))
	return int32(_r1), nil
}

// MusicSequenceSetAUGraph associates an audio processing graph with a music sequence.
//
// It panics if MusicSequenceSetAUGraph is unavailable at run time;
// use [TryMusicSequenceSetAUGraph] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceSetAUGraph(_:_:)
func MusicSequenceSetAUGraph(inSequence MusicSequence, inGraph AUGraph) int32 {
	result, callErr := TryMusicSequenceSetAUGraph(inSequence, inGraph)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceSetMIDIEndpointSymbol uintptr
var _musicSequenceSetMIDIEndpointErr error

// TryMusicSequenceSetMIDIEndpoint is like [MusicSequenceSetMIDIEndpoint] but returns an error
// instead of panicking if MusicSequenceSetMIDIEndpoint is unavailable at run time.
func TryMusicSequenceSetMIDIEndpoint(inSequence MusicSequence, inEndpoint uint32) (int32, error) {
	if _musicSequenceSetMIDIEndpointSymbol == 0 {
		return 0, symbolCallError("MusicSequenceSetMIDIEndpoint", "10.1", _musicSequenceSetMIDIEndpointErr)
	}
	_r1 := appleffi.Call2(_musicSequenceSetMIDIEndpointSymbol, uintptr(inSequence), uintptr(inEndpoint))
	return int32(_r1), nil
}

// MusicSequenceSetMIDIEndpoint associates a specified MIDI endpoint with all music tracks in a music sequence.
//
// It panics if MusicSequenceSetMIDIEndpoint is unavailable at run time;
// use [TryMusicSequenceSetMIDIEndpoint] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceSetMIDIEndpoint(_:_:)
func MusicSequenceSetMIDIEndpoint(inSequence MusicSequence, inEndpoint uint32) int32 {
	result, callErr := TryMusicSequenceSetMIDIEndpoint(inSequence, inEndpoint)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceSetSequenceTypeSymbol uintptr
var _musicSequenceSetSequenceTypeErr error

// TryMusicSequenceSetSequenceType is like [MusicSequenceSetSequenceType] but returns an error
// instead of panicking if MusicSequenceSetSequenceType is unavailable at run time.
func TryMusicSequenceSetSequenceType(inSequence MusicSequence, inType MusicSequenceType) (int32, error) {
	if _musicSequenceSetSequenceTypeSymbol == 0 {
		return 0, symbolCallError("MusicSequenceSetSequenceType", "10.5", _musicSequenceSetSequenceTypeErr)
	}
	_r1 := appleffi.Call2(_musicSequenceSetSequenceTypeSymbol, uintptr(inSequence), uintptr(inType))
	return int32(_r1), nil
}

// MusicSequenceSetSequenceType sets the sequence type for a music sequence.
//
// It panics if MusicSequenceSetSequenceType is unavailable at run time;
// use [TryMusicSequenceSetSequenceType] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceSetSequenceType(_:_:)
func MusicSequenceSetSequenceType(inSequence MusicSequence, inType MusicSequenceType) int32 {
	result, callErr := TryMusicSequenceSetSequenceType(inSequence, inType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicSequenceSetUserCallback func(inSequence MusicSequence, inCallback MusicSequenceUserCallback, inClientData unsafe.Pointer) int32
var _musicSequenceSetUserCallbackErr error

// TryMusicSequenceSetUserCallback is like [MusicSequenceSetUserCallback] but returns an error
// instead of panicking if MusicSequenceSetUserCallback is unavailable at run time.
func TryMusicSequenceSetUserCallback(inSequence MusicSequence, inCallback MusicSequenceUserCallback, inClientData unsafe.Pointer) (int32, error) {
	if _musicSequenceSetUserCallback == nil {
		return 0, symbolCallError("MusicSequenceSetUserCallback", "10.3", _musicSequenceSetUserCallbackErr)
	}
	return _musicSequenceSetUserCallback(inSequence, inCallback, inClientData), nil
}

// MusicSequenceSetUserCallback registers a user callback function with a music sequence.
//
// It panics if MusicSequenceSetUserCallback is unavailable at run time;
// use [TryMusicSequenceSetUserCallback] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicSequenceSetUserCallback(_:_:_:)
func MusicSequenceSetUserCallback(inSequence MusicSequence, inCallback MusicSequenceUserCallback, inClientData unsafe.Pointer) int32 {
	result, callErr := TryMusicSequenceSetUserCallback(inSequence, inCallback, inClientData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackClearSymbol uintptr
var _musicTrackClearErr error

// TryMusicTrackClear is like [MusicTrackClear] but returns an error
// instead of panicking if MusicTrackClear is unavailable at run time.
func TryMusicTrackClear(inTrack MusicTrack, inStartTime MusicTimeStamp, inEndTime MusicTimeStamp) (int32, error) {
	if _musicTrackClearSymbol == 0 {
		return 0, symbolCallError("MusicTrackClear", "10.0", _musicTrackClearErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(inTrack)
	_args[1] = uintptr(math.Float64bits(float64(inStartTime)))
	_args[2] = uintptr(math.Float64bits(float64(inEndTime)))
	_r1, _, _ := appleffi.Call(_musicTrackClearSymbol, 3, &_args, 0x6)
	return int32(_r1), nil
}

// MusicTrackClear removes a specified range of music track events.
//
// It panics if MusicTrackClear is unavailable at run time;
// use [TryMusicTrackClear] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackClear(_:_:_:)
func MusicTrackClear(inTrack MusicTrack, inStartTime MusicTimeStamp, inEndTime MusicTimeStamp) int32 {
	result, callErr := TryMusicTrackClear(inTrack, inStartTime, inEndTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackCopyInsertSymbol uintptr
var _musicTrackCopyInsertErr error

// TryMusicTrackCopyInsert is like [MusicTrackCopyInsert] but returns an error
// instead of panicking if MusicTrackCopyInsert is unavailable at run time.
func TryMusicTrackCopyInsert(inSourceTrack MusicTrack, inSourceStartTime MusicTimeStamp, inSourceEndTime MusicTimeStamp, inDestTrack MusicTrack, inDestInsertTime MusicTimeStamp) (int32, error) {
	if _musicTrackCopyInsertSymbol == 0 {
		return 0, symbolCallError("MusicTrackCopyInsert", "10.0", _musicTrackCopyInsertErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(inSourceTrack)
	_args[1] = uintptr(math.Float64bits(float64(inSourceStartTime)))
	_args[2] = uintptr(math.Float64bits(float64(inSourceEndTime)))
	_args[3] = uintptr(inDestTrack)
	_args[4] = uintptr(math.Float64bits(float64(inDestInsertTime)))
	_r1, _, _ := appleffi.Call(_musicTrackCopyInsertSymbol, 5, &_args, 0x16)
	return int32(_r1), nil
}

// MusicTrackCopyInsert copies a range of events from one music track and inserts them into another music track.
//
// It panics if MusicTrackCopyInsert is unavailable at run time;
// use [TryMusicTrackCopyInsert] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackCopyInsert(_:_:_:_:_:)
func MusicTrackCopyInsert(inSourceTrack MusicTrack, inSourceStartTime MusicTimeStamp, inSourceEndTime MusicTimeStamp, inDestTrack MusicTrack, inDestInsertTime MusicTimeStamp) int32 {
	result, callErr := TryMusicTrackCopyInsert(inSourceTrack, inSourceStartTime, inSourceEndTime, inDestTrack, inDestInsertTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackCutSymbol uintptr
var _musicTrackCutErr error

// TryMusicTrackCut is like [MusicTrackCut] but returns an error
// instead of panicking if MusicTrackCut is unavailable at run time.
func TryMusicTrackCut(inTrack MusicTrack, inStartTime MusicTimeStamp, inEndTime MusicTimeStamp) (int32, error) {
	if _musicTrackCutSymbol == 0 {
		return 0, symbolCallError("MusicTrackCut", "10.0", _musicTrackCutErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(inTrack)
	_args[1] = uintptr(math.Float64bits(float64(inStartTime)))
	_args[2] = uintptr(math.Float64bits(float64(inEndTime)))
	_r1, _, _ := appleffi.Call(_musicTrackCutSymbol, 3, &_args, 0x6)
	return int32(_r1), nil
}

// MusicTrackCut removes a specified range of music track events, and shifts later events toward the start of the track to fill in the gap.
//
// It panics if MusicTrackCut is unavailable at run time;
// use [TryMusicTrackCut] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackCut(_:_:_:)
func MusicTrackCut(inTrack MusicTrack, inStartTime MusicTimeStamp, inEndTime MusicTimeStamp) int32 {
	result, callErr := TryMusicTrackCut(inTrack, inStartTime, inEndTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackGetDestMIDIEndpointSymbol uintptr
var _musicTrackGetDestMIDIEndpointErr error

// TryMusicTrackGetDestMIDIEndpoint is like [MusicTrackGetDestMIDIEndpoint] but returns an error
// instead of panicking if MusicTrackGetDestMIDIEndpoint is unavailable at run time.
func TryMusicTrackGetDestMIDIEndpoint(inTrack MusicTrack, outEndpoint *coremidi.MIDIEndpointRef) (int32, error) {
	if _musicTrackGetDestMIDIEndpointSymbol == 0 {
		return 0, symbolCallError("MusicTrackGetDestMIDIEndpoint", "10.1", _musicTrackGetDestMIDIEndpointErr)
	}
	_r1 := appleffi.Call2(_musicTrackGetDestMIDIEndpointSymbol, uintptr(inTrack), uintptr(unsafe.Pointer(outEndpoint)))
	return int32(_r1), nil
}

// MusicTrackGetDestMIDIEndpoint gets the MIDI endpoint that is the event target for a music track.
//
// It panics if MusicTrackGetDestMIDIEndpoint is unavailable at run time;
// use [TryMusicTrackGetDestMIDIEndpoint] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackGetDestMIDIEndpoint(_:_:)
func MusicTrackGetDestMIDIEndpoint(inTrack MusicTrack, outEndpoint *coremidi.MIDIEndpointRef) int32 {
	result, callErr := TryMusicTrackGetDestMIDIEndpoint(inTrack, outEndpoint)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackGetDestNodeSymbol uintptr
var _musicTrackGetDestNodeErr error

// TryMusicTrackGetDestNode is like [MusicTrackGetDestNode] but returns an error
// instead of panicking if MusicTrackGetDestNode is unavailable at run time.
func TryMusicTrackGetDestNode(inTrack MusicTrack, outNode *AUNode) (int32, error) {
	if _musicTrackGetDestNodeSymbol == 0 {
		return 0, symbolCallError("MusicTrackGetDestNode", "10.1", _musicTrackGetDestNodeErr)
	}
	_r1 := appleffi.Call2(_musicTrackGetDestNodeSymbol, uintptr(inTrack), uintptr(unsafe.Pointer(outNode)))
	return int32(_r1), nil
}

// MusicTrackGetDestNode gets the audio unit node that is the event target for a music track.
//
// It panics if MusicTrackGetDestNode is unavailable at run time;
// use [TryMusicTrackGetDestNode] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackGetDestNode(_:_:)
func MusicTrackGetDestNode(inTrack MusicTrack, outNode *AUNode) int32 {
	result, callErr := TryMusicTrackGetDestNode(inTrack, outNode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackGetPropertySymbol uintptr
var _musicTrackGetPropertyErr error

// TryMusicTrackGetProperty is like [MusicTrackGetProperty] but returns an error
// instead of panicking if MusicTrackGetProperty is unavailable at run time.
func TryMusicTrackGetProperty(inTrack MusicTrack, inPropertyID uint32, outData unsafe.Pointer, ioLength *uint32) (int32, error) {
	if _musicTrackGetPropertySymbol == 0 {
		return 0, symbolCallError("MusicTrackGetProperty", "10.0", _musicTrackGetPropertyErr)
	}
	_r1 := appleffi.Call4(_musicTrackGetPropertySymbol, uintptr(inTrack), uintptr(inPropertyID), uintptr(outData), uintptr(unsafe.Pointer(ioLength)))
	return int32(_r1), nil
}

// MusicTrackGetProperty gets a music track property value.
//
// It panics if MusicTrackGetProperty is unavailable at run time;
// use [TryMusicTrackGetProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackGetProperty(_:_:_:_:)
func MusicTrackGetProperty(inTrack MusicTrack, inPropertyID uint32, outData unsafe.Pointer, ioLength *uint32) int32 {
	result, callErr := TryMusicTrackGetProperty(inTrack, inPropertyID, outData, ioLength)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackGetSequenceSymbol uintptr
var _musicTrackGetSequenceErr error

// TryMusicTrackGetSequence is like [MusicTrackGetSequence] but returns an error
// instead of panicking if MusicTrackGetSequence is unavailable at run time.
func TryMusicTrackGetSequence(inTrack MusicTrack, outSequence *MusicSequence) (int32, error) {
	if _musicTrackGetSequenceSymbol == 0 {
		return 0, symbolCallError("MusicTrackGetSequence", "10.0", _musicTrackGetSequenceErr)
	}
	_r1 := appleffi.Call2(_musicTrackGetSequenceSymbol, uintptr(inTrack), uintptr(unsafe.Pointer(outSequence)))
	return int32(_r1), nil
}

// MusicTrackGetSequence gets the music sequence that the music track is a member of.
//
// It panics if MusicTrackGetSequence is unavailable at run time;
// use [TryMusicTrackGetSequence] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackGetSequence(_:_:)
func MusicTrackGetSequence(inTrack MusicTrack, outSequence *MusicSequence) int32 {
	result, callErr := TryMusicTrackGetSequence(inTrack, outSequence)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackMergeSymbol uintptr
var _musicTrackMergeErr error

// TryMusicTrackMerge is like [MusicTrackMerge] but returns an error
// instead of panicking if MusicTrackMerge is unavailable at run time.
func TryMusicTrackMerge(inSourceTrack MusicTrack, inSourceStartTime MusicTimeStamp, inSourceEndTime MusicTimeStamp, inDestTrack MusicTrack, inDestInsertTime MusicTimeStamp) (int32, error) {
	if _musicTrackMergeSymbol == 0 {
		return 0, symbolCallError("MusicTrackMerge", "10.0", _musicTrackMergeErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(inSourceTrack)
	_args[1] = uintptr(math.Float64bits(float64(inSourceStartTime)))
	_args[2] = uintptr(math.Float64bits(float64(inSourceEndTime)))
	_args[3] = uintptr(inDestTrack)
	_args[4] = uintptr(math.Float64bits(float64(inDestInsertTime)))
	_r1, _, _ := appleffi.Call(_musicTrackMergeSymbol, 5, &_args, 0x16)
	return int32(_r1), nil
}

// MusicTrackMerge copies a range of events from one music track and merges them into another music track.
//
// It panics if MusicTrackMerge is unavailable at run time;
// use [TryMusicTrackMerge] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackMerge(_:_:_:_:_:)
func MusicTrackMerge(inSourceTrack MusicTrack, inSourceStartTime MusicTimeStamp, inSourceEndTime MusicTimeStamp, inDestTrack MusicTrack, inDestInsertTime MusicTimeStamp) int32 {
	result, callErr := TryMusicTrackMerge(inSourceTrack, inSourceStartTime, inSourceEndTime, inDestTrack, inDestInsertTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackMoveEventsSymbol uintptr
var _musicTrackMoveEventsErr error

// TryMusicTrackMoveEvents is like [MusicTrackMoveEvents] but returns an error
// instead of panicking if MusicTrackMoveEvents is unavailable at run time.
func TryMusicTrackMoveEvents(inTrack MusicTrack, inStartTime MusicTimeStamp, inEndTime MusicTimeStamp, inMoveTime MusicTimeStamp) (int32, error) {
	if _musicTrackMoveEventsSymbol == 0 {
		return 0, symbolCallError("MusicTrackMoveEvents", "10.0", _musicTrackMoveEventsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(inTrack)
	_args[1] = uintptr(math.Float64bits(float64(inStartTime)))
	_args[2] = uintptr(math.Float64bits(float64(inEndTime)))
	_args[3] = uintptr(math.Float64bits(float64(inMoveTime)))
	_r1, _, _ := appleffi.Call(_musicTrackMoveEventsSymbol, 4, &_args, 0xe)
	return int32(_r1), nil
}

// MusicTrackMoveEvents shifts music track events forward or backward in time, in terms of beats.
//
// It panics if MusicTrackMoveEvents is unavailable at run time;
// use [TryMusicTrackMoveEvents] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackMoveEvents(_:_:_:_:)
func MusicTrackMoveEvents(inTrack MusicTrack, inStartTime MusicTimeStamp, inEndTime MusicTimeStamp, inMoveTime MusicTimeStamp) int32 {
	result, callErr := TryMusicTrackMoveEvents(inTrack, inStartTime, inEndTime, inMoveTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackNewAUPresetEventSymbol uintptr
var _musicTrackNewAUPresetEventErr error

// TryMusicTrackNewAUPresetEvent is like [MusicTrackNewAUPresetEvent] but returns an error
// instead of panicking if MusicTrackNewAUPresetEvent is unavailable at run time.
func TryMusicTrackNewAUPresetEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inPresetEvent *AUPresetEvent) (int32, error) {
	if _musicTrackNewAUPresetEventSymbol == 0 {
		return 0, symbolCallError("MusicTrackNewAUPresetEvent", "10.3", _musicTrackNewAUPresetEventErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if inPresetEvent != nil {
		_pinner.Pin(inPresetEvent)
	}
	_args[0] = uintptr(inTrack)
	_args[1] = uintptr(math.Float64bits(float64(inTimeStamp)))
	_args[2] = uintptr(unsafe.Pointer(inPresetEvent))
	_r1, _, _ := appleffi.Call(_musicTrackNewAUPresetEventSymbol, 3, &_args, 0x2)
	return int32(_r1), nil
}

// MusicTrackNewAUPresetEvent adds an event of type [AUPresetEvent] to a music track.
//
// It panics if MusicTrackNewAUPresetEvent is unavailable at run time;
// use [TryMusicTrackNewAUPresetEvent] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackNewAUPresetEvent(_:_:_:)
func MusicTrackNewAUPresetEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inPresetEvent *AUPresetEvent) int32 {
	result, callErr := TryMusicTrackNewAUPresetEvent(inTrack, inTimeStamp, inPresetEvent)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackNewExtendedControlEventSymbol uintptr
var _musicTrackNewExtendedControlEventErr error

// TryMusicTrackNewExtendedControlEvent is like [MusicTrackNewExtendedControlEvent] but returns an error
// instead of panicking if MusicTrackNewExtendedControlEvent is unavailable at run time.
func TryMusicTrackNewExtendedControlEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inInfo *ExtendedControlEvent) (int32, error) {
	if _musicTrackNewExtendedControlEventSymbol == 0 {
		return 0, symbolCallError("MusicTrackNewExtendedControlEvent", "10.0", _musicTrackNewExtendedControlEventErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if inInfo != nil {
		_pinner.Pin(inInfo)
	}
	_args[0] = uintptr(inTrack)
	_args[1] = uintptr(math.Float64bits(float64(inTimeStamp)))
	_args[2] = uintptr(unsafe.Pointer(inInfo))
	_r1, _, _ := appleffi.Call(_musicTrackNewExtendedControlEventSymbol, 3, &_args, 0x2)
	return int32(_r1), nil
}

// MusicTrackNewExtendedControlEvent.
//
// It panics if MusicTrackNewExtendedControlEvent is unavailable at run time;
// use [TryMusicTrackNewExtendedControlEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackNewExtendedControlEvent
func MusicTrackNewExtendedControlEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inInfo *ExtendedControlEvent) int32 {
	result, callErr := TryMusicTrackNewExtendedControlEvent(inTrack, inTimeStamp, inInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackNewExtendedNoteEventSymbol uintptr
var _musicTrackNewExtendedNoteEventErr error

// TryMusicTrackNewExtendedNoteEvent is like [MusicTrackNewExtendedNoteEvent] but returns an error
// instead of panicking if MusicTrackNewExtendedNoteEvent is unavailable at run time.
func TryMusicTrackNewExtendedNoteEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inInfo *ExtendedNoteOnEvent) (int32, error) {
	if _musicTrackNewExtendedNoteEventSymbol == 0 {
		return 0, symbolCallError("MusicTrackNewExtendedNoteEvent", "10.0", _musicTrackNewExtendedNoteEventErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if inInfo != nil {
		_pinner.Pin(inInfo)
	}
	_args[0] = uintptr(inTrack)
	_args[1] = uintptr(math.Float64bits(float64(inTimeStamp)))
	_args[2] = uintptr(unsafe.Pointer(inInfo))
	_r1, _, _ := appleffi.Call(_musicTrackNewExtendedNoteEventSymbol, 3, &_args, 0x2)
	return int32(_r1), nil
}

// MusicTrackNewExtendedNoteEvent adds an event of type [ExtendedNoteOnEvent] to a music track.
//
// It panics if MusicTrackNewExtendedNoteEvent is unavailable at run time;
// use [TryMusicTrackNewExtendedNoteEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackNewExtendedNoteEvent(_:_:_:)
func MusicTrackNewExtendedNoteEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inInfo *ExtendedNoteOnEvent) int32 {
	result, callErr := TryMusicTrackNewExtendedNoteEvent(inTrack, inTimeStamp, inInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackNewExtendedTempoEventSymbol uintptr
var _musicTrackNewExtendedTempoEventErr error

// TryMusicTrackNewExtendedTempoEvent is like [MusicTrackNewExtendedTempoEvent] but returns an error
// instead of panicking if MusicTrackNewExtendedTempoEvent is unavailable at run time.
func TryMusicTrackNewExtendedTempoEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inBPM float64) (int32, error) {
	if _musicTrackNewExtendedTempoEventSymbol == 0 {
		return 0, symbolCallError("MusicTrackNewExtendedTempoEvent", "10.0", _musicTrackNewExtendedTempoEventErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(inTrack)
	_args[1] = uintptr(math.Float64bits(float64(inTimeStamp)))
	_args[2] = uintptr(math.Float64bits(inBPM))
	_r1, _, _ := appleffi.Call(_musicTrackNewExtendedTempoEventSymbol, 3, &_args, 0x6)
	return int32(_r1), nil
}

// MusicTrackNewExtendedTempoEvent adds a tempo to a music track.
//
// It panics if MusicTrackNewExtendedTempoEvent is unavailable at run time;
// use [TryMusicTrackNewExtendedTempoEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackNewExtendedTempoEvent(_:_:_:)
func MusicTrackNewExtendedTempoEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inBPM float64) int32 {
	result, callErr := TryMusicTrackNewExtendedTempoEvent(inTrack, inTimeStamp, inBPM)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackNewMIDIChannelEventSymbol uintptr
var _musicTrackNewMIDIChannelEventErr error

// TryMusicTrackNewMIDIChannelEvent is like [MusicTrackNewMIDIChannelEvent] but returns an error
// instead of panicking if MusicTrackNewMIDIChannelEvent is unavailable at run time.
func TryMusicTrackNewMIDIChannelEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inMessage *MIDIChannelMessage) (int32, error) {
	if _musicTrackNewMIDIChannelEventSymbol == 0 {
		return 0, symbolCallError("MusicTrackNewMIDIChannelEvent", "10.0", _musicTrackNewMIDIChannelEventErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if inMessage != nil {
		_pinner.Pin(inMessage)
	}
	_args[0] = uintptr(inTrack)
	_args[1] = uintptr(math.Float64bits(float64(inTimeStamp)))
	_args[2] = uintptr(unsafe.Pointer(inMessage))
	_r1, _, _ := appleffi.Call(_musicTrackNewMIDIChannelEventSymbol, 3, &_args, 0x2)
	return int32(_r1), nil
}

// MusicTrackNewMIDIChannelEvent adds an event of type [MIDIChannelMessage] to a music track.
//
// It panics if MusicTrackNewMIDIChannelEvent is unavailable at run time;
// use [TryMusicTrackNewMIDIChannelEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackNewMIDIChannelEvent(_:_:_:)
func MusicTrackNewMIDIChannelEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inMessage *MIDIChannelMessage) int32 {
	result, callErr := TryMusicTrackNewMIDIChannelEvent(inTrack, inTimeStamp, inMessage)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackNewMIDINoteEventSymbol uintptr
var _musicTrackNewMIDINoteEventErr error

// TryMusicTrackNewMIDINoteEvent is like [MusicTrackNewMIDINoteEvent] but returns an error
// instead of panicking if MusicTrackNewMIDINoteEvent is unavailable at run time.
func TryMusicTrackNewMIDINoteEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inMessage *MIDINoteMessage) (int32, error) {
	if _musicTrackNewMIDINoteEventSymbol == 0 {
		return 0, symbolCallError("MusicTrackNewMIDINoteEvent", "10.0", _musicTrackNewMIDINoteEventErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if inMessage != nil {
		_pinner.Pin(inMessage)
	}
	_args[0] = uintptr(inTrack)
	_args[1] = uintptr(math.Float64bits(float64(inTimeStamp)))
	_args[2] = uintptr(unsafe.Pointer(inMessage))
	_r1, _, _ := appleffi.Call(_musicTrackNewMIDINoteEventSymbol, 3, &_args, 0x2)
	return int32(_r1), nil
}

// MusicTrackNewMIDINoteEvent adds an event of type [MIDINoteMessage] to a music track.
//
// It panics if MusicTrackNewMIDINoteEvent is unavailable at run time;
// use [TryMusicTrackNewMIDINoteEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackNewMIDINoteEvent(_:_:_:)
func MusicTrackNewMIDINoteEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inMessage *MIDINoteMessage) int32 {
	result, callErr := TryMusicTrackNewMIDINoteEvent(inTrack, inTimeStamp, inMessage)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackNewMIDIRawDataEventSymbol uintptr
var _musicTrackNewMIDIRawDataEventErr error

// TryMusicTrackNewMIDIRawDataEvent is like [MusicTrackNewMIDIRawDataEvent] but returns an error
// instead of panicking if MusicTrackNewMIDIRawDataEvent is unavailable at run time.
func TryMusicTrackNewMIDIRawDataEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inRawData *MIDIRawData) (int32, error) {
	if _musicTrackNewMIDIRawDataEventSymbol == 0 {
		return 0, symbolCallError("MusicTrackNewMIDIRawDataEvent", "10.0", _musicTrackNewMIDIRawDataEventErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if inRawData != nil {
		_pinner.Pin(inRawData)
	}
	_args[0] = uintptr(inTrack)
	_args[1] = uintptr(math.Float64bits(float64(inTimeStamp)))
	_args[2] = uintptr(unsafe.Pointer(inRawData))
	_r1, _, _ := appleffi.Call(_musicTrackNewMIDIRawDataEventSymbol, 3, &_args, 0x2)
	return int32(_r1), nil
}

// MusicTrackNewMIDIRawDataEvent adds an event of type [MIDIRawData] to a music track.
//
// It panics if MusicTrackNewMIDIRawDataEvent is unavailable at run time;
// use [TryMusicTrackNewMIDIRawDataEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackNewMIDIRawDataEvent(_:_:_:)
func MusicTrackNewMIDIRawDataEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inRawData *MIDIRawData) int32 {
	result, callErr := TryMusicTrackNewMIDIRawDataEvent(inTrack, inTimeStamp, inRawData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackNewMetaEventSymbol uintptr
var _musicTrackNewMetaEventErr error

// TryMusicTrackNewMetaEvent is like [MusicTrackNewMetaEvent] but returns an error
// instead of panicking if MusicTrackNewMetaEvent is unavailable at run time.
func TryMusicTrackNewMetaEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inMetaEvent *MIDIMetaEvent) (int32, error) {
	if _musicTrackNewMetaEventSymbol == 0 {
		return 0, symbolCallError("MusicTrackNewMetaEvent", "10.0", _musicTrackNewMetaEventErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if inMetaEvent != nil {
		_pinner.Pin(inMetaEvent)
	}
	_args[0] = uintptr(inTrack)
	_args[1] = uintptr(math.Float64bits(float64(inTimeStamp)))
	_args[2] = uintptr(unsafe.Pointer(inMetaEvent))
	_r1, _, _ := appleffi.Call(_musicTrackNewMetaEventSymbol, 3, &_args, 0x2)
	return int32(_r1), nil
}

// MusicTrackNewMetaEvent adds an event of type [MIDIMetaEvent] to a music track.
//
// It panics if MusicTrackNewMetaEvent is unavailable at run time;
// use [TryMusicTrackNewMetaEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackNewMetaEvent(_:_:_:)
func MusicTrackNewMetaEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inMetaEvent *MIDIMetaEvent) int32 {
	result, callErr := TryMusicTrackNewMetaEvent(inTrack, inTimeStamp, inMetaEvent)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackNewParameterEventSymbol uintptr
var _musicTrackNewParameterEventErr error

// TryMusicTrackNewParameterEvent is like [MusicTrackNewParameterEvent] but returns an error
// instead of panicking if MusicTrackNewParameterEvent is unavailable at run time.
func TryMusicTrackNewParameterEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inInfo *ParameterEvent) (int32, error) {
	if _musicTrackNewParameterEventSymbol == 0 {
		return 0, symbolCallError("MusicTrackNewParameterEvent", "10.2", _musicTrackNewParameterEventErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if inInfo != nil {
		_pinner.Pin(inInfo)
	}
	_args[0] = uintptr(inTrack)
	_args[1] = uintptr(math.Float64bits(float64(inTimeStamp)))
	_args[2] = uintptr(unsafe.Pointer(inInfo))
	_r1, _, _ := appleffi.Call(_musicTrackNewParameterEventSymbol, 3, &_args, 0x2)
	return int32(_r1), nil
}

// MusicTrackNewParameterEvent adds an event of type [ParameterEvent] to a music track.
//
// It panics if MusicTrackNewParameterEvent is unavailable at run time;
// use [TryMusicTrackNewParameterEvent] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackNewParameterEvent(_:_:_:)
func MusicTrackNewParameterEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inInfo *ParameterEvent) int32 {
	result, callErr := TryMusicTrackNewParameterEvent(inTrack, inTimeStamp, inInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackNewUserEventSymbol uintptr
var _musicTrackNewUserEventErr error

// TryMusicTrackNewUserEvent is like [MusicTrackNewUserEvent] but returns an error
// instead of panicking if MusicTrackNewUserEvent is unavailable at run time.
func TryMusicTrackNewUserEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inUserData *MusicEventUserData) (int32, error) {
	if _musicTrackNewUserEventSymbol == 0 {
		return 0, symbolCallError("MusicTrackNewUserEvent", "10.0", _musicTrackNewUserEventErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if inUserData != nil {
		_pinner.Pin(inUserData)
	}
	_args[0] = uintptr(inTrack)
	_args[1] = uintptr(math.Float64bits(float64(inTimeStamp)))
	_args[2] = uintptr(unsafe.Pointer(inUserData))
	_r1, _, _ := appleffi.Call(_musicTrackNewUserEventSymbol, 3, &_args, 0x2)
	return int32(_r1), nil
}

// MusicTrackNewUserEvent adds an event of type [MusicEventUserData] to a music track.
//
// It panics if MusicTrackNewUserEvent is unavailable at run time;
// use [TryMusicTrackNewUserEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackNewUserEvent(_:_:_:)
func MusicTrackNewUserEvent(inTrack MusicTrack, inTimeStamp MusicTimeStamp, inUserData *MusicEventUserData) int32 {
	result, callErr := TryMusicTrackNewUserEvent(inTrack, inTimeStamp, inUserData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackSetDestMIDIEndpointSymbol uintptr
var _musicTrackSetDestMIDIEndpointErr error

// TryMusicTrackSetDestMIDIEndpoint is like [MusicTrackSetDestMIDIEndpoint] but returns an error
// instead of panicking if MusicTrackSetDestMIDIEndpoint is unavailable at run time.
func TryMusicTrackSetDestMIDIEndpoint(inTrack MusicTrack, inEndpoint uint32) (int32, error) {
	if _musicTrackSetDestMIDIEndpointSymbol == 0 {
		return 0, symbolCallError("MusicTrackSetDestMIDIEndpoint", "10.1", _musicTrackSetDestMIDIEndpointErr)
	}
	_r1 := appleffi.Call2(_musicTrackSetDestMIDIEndpointSymbol, uintptr(inTrack), uintptr(inEndpoint))
	return int32(_r1), nil
}

// MusicTrackSetDestMIDIEndpoint sets the music track’s event target to a MIDI endpoint.
//
// It panics if MusicTrackSetDestMIDIEndpoint is unavailable at run time;
// use [TryMusicTrackSetDestMIDIEndpoint] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackSetDestMIDIEndpoint(_:_:)
func MusicTrackSetDestMIDIEndpoint(inTrack MusicTrack, inEndpoint uint32) int32 {
	result, callErr := TryMusicTrackSetDestMIDIEndpoint(inTrack, inEndpoint)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackSetDestNodeSymbol uintptr
var _musicTrackSetDestNodeErr error

// TryMusicTrackSetDestNode is like [MusicTrackSetDestNode] but returns an error
// instead of panicking if MusicTrackSetDestNode is unavailable at run time.
func TryMusicTrackSetDestNode(inTrack MusicTrack, inNode AUNode) (int32, error) {
	if _musicTrackSetDestNodeSymbol == 0 {
		return 0, symbolCallError("MusicTrackSetDestNode", "10.0", _musicTrackSetDestNodeErr)
	}
	_r1 := appleffi.Call2(_musicTrackSetDestNodeSymbol, uintptr(inTrack), uintptr(inNode))
	return int32(_r1), nil
}

// MusicTrackSetDestNode sets the music track’s event target to an audio unit node.
//
// It panics if MusicTrackSetDestNode is unavailable at run time;
// use [TryMusicTrackSetDestNode] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackSetDestNode(_:_:)
func MusicTrackSetDestNode(inTrack MusicTrack, inNode AUNode) int32 {
	result, callErr := TryMusicTrackSetDestNode(inTrack, inNode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _musicTrackSetPropertySymbol uintptr
var _musicTrackSetPropertyErr error

// TryMusicTrackSetProperty is like [MusicTrackSetProperty] but returns an error
// instead of panicking if MusicTrackSetProperty is unavailable at run time.
func TryMusicTrackSetProperty(inTrack MusicTrack, inPropertyID uint32, inData unsafe.Pointer, inLength uint32) (int32, error) {
	if _musicTrackSetPropertySymbol == 0 {
		return 0, symbolCallError("MusicTrackSetProperty", "10.0", _musicTrackSetPropertyErr)
	}
	_r1 := appleffi.Call4(_musicTrackSetPropertySymbol, uintptr(inTrack), uintptr(inPropertyID), uintptr(inData), uintptr(inLength))
	return int32(_r1), nil
}

// MusicTrackSetProperty sets a music track property value.
//
// It panics if MusicTrackSetProperty is unavailable at run time;
// use [TryMusicTrackSetProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/MusicTrackSetProperty(_:_:_:_:)
func MusicTrackSetProperty(inTrack MusicTrack, inPropertyID uint32, inData unsafe.Pointer, inLength uint32) int32 {
	result, callErr := TryMusicTrackSetProperty(inTrack, inPropertyID, inData, inLength)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _newAUGraphSymbol uintptr
var _newAUGraphErr error

// TryNewAUGraph is like [NewAUGraph] but returns an error
// instead of panicking if NewAUGraph is unavailable at run time.
func TryNewAUGraph(outGraph *AUGraph) (int32, error) {
	if _newAUGraphSymbol == 0 {
		return 0, symbolCallError("NewAUGraph", "10.0", _newAUGraphErr)
	}
	_r1 := appleffi.Call1(_newAUGraphSymbol, uintptr(unsafe.Pointer(outGraph)))
	return int32(_r1), nil
}

// NewAUGraph creates a new audio processing graph.
//
// It panics if NewAUGraph is unavailable at run time;
// use [TryNewAUGraph] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 11.0. AUGraph is deprecated in favor of AVAudioEngine
//
// See: https://developer.apple.com/documentation/AudioToolbox/NewAUGraph(_:)
func NewAUGraph(outGraph *AUGraph) int32 {
	result, callErr := TryNewAUGraph(outGraph)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _newMusicEventIteratorSymbol uintptr
var _newMusicEventIteratorErr error

// TryNewMusicEventIterator is like [NewMusicEventIterator] but returns an error
// instead of panicking if NewMusicEventIterator is unavailable at run time.
func TryNewMusicEventIterator(inTrack MusicTrack, outIterator *MusicEventIterator) (int32, error) {
	if _newMusicEventIteratorSymbol == 0 {
		return 0, symbolCallError("NewMusicEventIterator", "10.0", _newMusicEventIteratorErr)
	}
	_r1 := appleffi.Call2(_newMusicEventIteratorSymbol, uintptr(inTrack), uintptr(unsafe.Pointer(outIterator)))
	return int32(_r1), nil
}

// NewMusicEventIterator creates a new music event iterator.
//
// It panics if NewMusicEventIterator is unavailable at run time;
// use [TryNewMusicEventIterator] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/NewMusicEventIterator(_:_:)
func NewMusicEventIterator(inTrack MusicTrack, outIterator *MusicEventIterator) int32 {
	result, callErr := TryNewMusicEventIterator(inTrack, outIterator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _newMusicPlayerSymbol uintptr
var _newMusicPlayerErr error

// TryNewMusicPlayer is like [NewMusicPlayer] but returns an error
// instead of panicking if NewMusicPlayer is unavailable at run time.
func TryNewMusicPlayer(outPlayer *MusicPlayer) (int32, error) {
	if _newMusicPlayerSymbol == 0 {
		return 0, symbolCallError("NewMusicPlayer", "10.0", _newMusicPlayerErr)
	}
	_r1 := appleffi.Call1(_newMusicPlayerSymbol, uintptr(unsafe.Pointer(outPlayer)))
	return int32(_r1), nil
}

// NewMusicPlayer creates a new music player.
//
// It panics if NewMusicPlayer is unavailable at run time;
// use [TryNewMusicPlayer] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/NewMusicPlayer(_:)
func NewMusicPlayer(outPlayer *MusicPlayer) int32 {
	result, callErr := TryNewMusicPlayer(outPlayer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _newMusicSequenceSymbol uintptr
var _newMusicSequenceErr error

// TryNewMusicSequence is like [NewMusicSequence] but returns an error
// instead of panicking if NewMusicSequence is unavailable at run time.
func TryNewMusicSequence(outSequence *MusicSequence) (int32, error) {
	if _newMusicSequenceSymbol == 0 {
		return 0, symbolCallError("NewMusicSequence", "10.0", _newMusicSequenceErr)
	}
	_r1 := appleffi.Call1(_newMusicSequenceSymbol, uintptr(unsafe.Pointer(outSequence)))
	return int32(_r1), nil
}

// NewMusicSequence creates a new empty music sequence.
//
// It panics if NewMusicSequence is unavailable at run time;
// use [TryNewMusicSequence] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/AudioToolbox/NewMusicSequence(_:)
func NewMusicSequence(outSequence *MusicSequence) int32 {
	result, callErr := TryNewMusicSequence(outSequence)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _newMusicTrackFromSymbol uintptr
var _newMusicTrackFromErr error

// TryNewMusicTrackFrom is like [NewMusicTrackFrom] but returns an error
// instead of panicking if NewMusicTrackFrom is unavailable at run time.
func TryNewMusicTrackFrom(inSourceTrack MusicTrack, inSourceStartTime MusicTimeStamp, inSourceEndTime MusicTimeStamp, outNewTrack *MusicTrack) (int32, error) {
	if _newMusicTrackFromSymbol == 0 {
		return 0, symbolCallError("NewMusicTrackFrom", "10.0", _newMusicTrackFromErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if outNewTrack != nil {
		_pinner.Pin(outNewTrack)
	}
	_args[0] = uintptr(inSourceTrack)
	_args[1] = uintptr(math.Float64bits(float64(inSourceStartTime)))
	_args[2] = uintptr(math.Float64bits(float64(inSourceEndTime)))
	_args[3] = uintptr(unsafe.Pointer(outNewTrack))
	_r1, _, _ := appleffi.Call(_newMusicTrackFromSymbol, 4, &_args, 0x6)
	return int32(_r1), nil
}

// NewMusicTrackFrom.
//
// It panics if NewMusicTrackFrom is unavailable at run time;
// use [TryNewMusicTrackFrom] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/AudioToolbox/NewMusicTrackFrom
func NewMusicTrackFrom(inSourceTrack MusicTrack, inSourceStartTime MusicTimeStamp, inSourceEndTime MusicTimeStamp, outNewTrack *MusicTrack) int32 {
	result, callErr := TryNewMusicTrackFrom(inSourceTrack, inSourceStartTime, inSourceEndTime, outNewTrack)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_aUEventListenerAddEventTypeSymbol, &_aUEventListenerAddEventTypeErr, frameworkHandle, "AUEventListenerAddEventType", "10.3")
	registerFunc(&_aUEventListenerCreate, &_aUEventListenerCreateErr, frameworkHandle, "AUEventListenerCreate", "10.3")
	registerFunc(&_aUEventListenerCreateWithDispatchQueue, &_aUEventListenerCreateWithDispatchQueueErr, frameworkHandle, "AUEventListenerCreateWithDispatchQueue", "10.6")
	registerSymbol(&_aUEventListenerNotifySymbol, &_aUEventListenerNotifyErr, frameworkHandle, "AUEventListenerNotify", "10.3")
	registerSymbol(&_aUEventListenerRemoveEventTypeSymbol, &_aUEventListenerRemoveEventTypeErr, frameworkHandle, "AUEventListenerRemoveEventType", "10.3")
	registerSymbol(&_aUGraphAddNodeSymbol, &_aUGraphAddNodeErr, frameworkHandle, "AUGraphAddNode", "10.5")
	registerFunc(&_aUGraphAddRenderNotify, &_aUGraphAddRenderNotifyErr, frameworkHandle, "AUGraphAddRenderNotify", "10.2")
	registerSymbol(&_aUGraphClearConnectionsSymbol, &_aUGraphClearConnectionsErr, frameworkHandle, "AUGraphClearConnections", "10.0")
	registerSymbol(&_aUGraphCloseSymbol, &_aUGraphCloseErr, frameworkHandle, "AUGraphClose", "10.0")
	registerSymbol(&_aUGraphConnectNodeInputSymbol, &_aUGraphConnectNodeInputErr, frameworkHandle, "AUGraphConnectNodeInput", "10.0")
	registerSymbol(&_aUGraphCountNodeConnectionsSymbol, &_aUGraphCountNodeConnectionsErr, frameworkHandle, "AUGraphCountNodeConnections", "10.3")
	registerSymbol(&_aUGraphCountNodeInteractionsSymbol, &_aUGraphCountNodeInteractionsErr, frameworkHandle, "AUGraphCountNodeInteractions", "10.5")
	registerSymbol(&_aUGraphDisconnectNodeInputSymbol, &_aUGraphDisconnectNodeInputErr, frameworkHandle, "AUGraphDisconnectNodeInput", "10.0")
	registerSymbol(&_aUGraphGetCPULoadSymbol, &_aUGraphGetCPULoadErr, frameworkHandle, "AUGraphGetCPULoad", "10.1")
	registerSymbol(&_aUGraphGetConnectionInfoSymbol, &_aUGraphGetConnectionInfoErr, frameworkHandle, "AUGraphGetConnectionInfo", "10.1")
	registerSymbol(&_aUGraphGetIndNodeSymbol, &_aUGraphGetIndNodeErr, frameworkHandle, "AUGraphGetIndNode", "10.0")
	registerSymbol(&_aUGraphGetInteractionInfoSymbol, &_aUGraphGetInteractionInfoErr, frameworkHandle, "AUGraphGetInteractionInfo", "10.5")
	registerSymbol(&_aUGraphGetMaxCPULoadSymbol, &_aUGraphGetMaxCPULoadErr, frameworkHandle, "AUGraphGetMaxCPULoad", "10.3")
	registerSymbol(&_aUGraphGetNodeConnectionsSymbol, &_aUGraphGetNodeConnectionsErr, frameworkHandle, "AUGraphGetNodeConnections", "10.3")
	registerSymbol(&_aUGraphGetNodeCountSymbol, &_aUGraphGetNodeCountErr, frameworkHandle, "AUGraphGetNodeCount", "10.0")
	registerFunc(&_aUGraphGetNodeInfo, &_aUGraphGetNodeInfoErr, frameworkHandle, "AUGraphGetNodeInfo", "10.0")
	registerSymbol(&_aUGraphGetNodeInfoSubGraphSymbol, &_aUGraphGetNodeInfoSubGraphErr, frameworkHandle, "AUGraphGetNodeInfoSubGraph", "10.2")
	registerSymbol(&_aUGraphGetNodeInteractionsSymbol, &_aUGraphGetNodeInteractionsErr, frameworkHandle, "AUGraphGetNodeInteractions", "10.5")
	registerSymbol(&_aUGraphGetNumberOfConnectionsSymbol, &_aUGraphGetNumberOfConnectionsErr, frameworkHandle, "AUGraphGetNumberOfConnections", "10.1")
	registerSymbol(&_aUGraphGetNumberOfInteractionsSymbol, &_aUGraphGetNumberOfInteractionsErr, frameworkHandle, "AUGraphGetNumberOfInteractions", "10.5")
	registerSymbol(&_aUGraphInitializeSymbol, &_aUGraphInitializeErr, frameworkHandle, "AUGraphInitialize", "10.0")
	registerSymbol(&_aUGraphIsInitializedSymbol, &_aUGraphIsInitializedErr, frameworkHandle, "AUGraphIsInitialized", "10.0")
	registerSymbol(&_aUGraphIsNodeSubGraphSymbol, &_aUGraphIsNodeSubGraphErr, frameworkHandle, "AUGraphIsNodeSubGraph", "10.2")
	registerSymbol(&_aUGraphIsOpenSymbol, &_aUGraphIsOpenErr, frameworkHandle, "AUGraphIsOpen", "10.0")
	registerSymbol(&_aUGraphIsRunningSymbol, &_aUGraphIsRunningErr, frameworkHandle, "AUGraphIsRunning", "10.0")
	registerSymbol(&_aUGraphNewNodeSymbol, &_aUGraphNewNodeErr, frameworkHandle, "AUGraphNewNode", "10.0")
	registerSymbol(&_aUGraphNewNodeSubGraphSymbol, &_aUGraphNewNodeSubGraphErr, frameworkHandle, "AUGraphNewNodeSubGraph", "10.2")
	registerFunc(&_aUGraphNodeInfo, &_aUGraphNodeInfoErr, frameworkHandle, "AUGraphNodeInfo", "10.5")
	registerSymbol(&_aUGraphOpenSymbol, &_aUGraphOpenErr, frameworkHandle, "AUGraphOpen", "10.0")
	registerSymbol(&_aUGraphRemoveNodeSymbol, &_aUGraphRemoveNodeErr, frameworkHandle, "AUGraphRemoveNode", "10.0")
	registerFunc(&_aUGraphRemoveRenderNotify, &_aUGraphRemoveRenderNotifyErr, frameworkHandle, "AUGraphRemoveRenderNotify", "10.2")
	registerSymbol(&_aUGraphSetNodeInputCallbackSymbol, &_aUGraphSetNodeInputCallbackErr, frameworkHandle, "AUGraphSetNodeInputCallback", "10.5")
	registerSymbol(&_aUGraphStartSymbol, &_aUGraphStartErr, frameworkHandle, "AUGraphStart", "10.0")
	registerSymbol(&_aUGraphStopSymbol, &_aUGraphStopErr, frameworkHandle, "AUGraphStop", "10.0")
	registerSymbol(&_aUGraphUninitializeSymbol, &_aUGraphUninitializeErr, frameworkHandle, "AUGraphUninitialize", "10.0")
	registerSymbol(&_aUGraphUpdateSymbol, &_aUGraphUpdateErr, frameworkHandle, "AUGraphUpdate", "10.0")
	registerSymbol(&_aUListenerAddParameterSymbol, &_aUListenerAddParameterErr, frameworkHandle, "AUListenerAddParameter", "10.2")
	registerFunc(&_aUListenerCreate, &_aUListenerCreateErr, frameworkHandle, "AUListenerCreate", "10.2")
	registerFunc(&_aUListenerCreateWithDispatchQueue, &_aUListenerCreateWithDispatchQueueErr, frameworkHandle, "AUListenerCreateWithDispatchQueue", "10.6")
	registerSymbol(&_aUListenerDisposeSymbol, &_aUListenerDisposeErr, frameworkHandle, "AUListenerDispose", "10.2")
	registerSymbol(&_aUListenerRemoveParameterSymbol, &_aUListenerRemoveParameterErr, frameworkHandle, "AUListenerRemoveParameter", "10.2")
	registerSymbol(&_aUParameterFormatValueSymbol, &_aUParameterFormatValueErr, frameworkHandle, "AUParameterFormatValue", "10.2")
	registerSymbol(&_aUParameterListenerNotifySymbol, &_aUParameterListenerNotifyErr, frameworkHandle, "AUParameterListenerNotify", "10.2")
	registerSymbol(&_aUParameterSetSymbol, &_aUParameterSetErr, frameworkHandle, "AUParameterSet", "10.2")
	registerSymbol(&_aUParameterValueFromLinearSymbol, &_aUParameterValueFromLinearErr, frameworkHandle, "AUParameterValueFromLinear", "10.2")
	registerSymbol(&_aUParameterValueToLinearSymbol, &_aUParameterValueToLinearErr, frameworkHandle, "AUParameterValueToLinear", "10.2")
	registerSymbol(&_audioCodecAppendInputBufferListSymbol, &_audioCodecAppendInputBufferListErr, frameworkHandle, "AudioCodecAppendInputBufferList", "10.7")
	registerSymbol(&_audioCodecAppendInputDataSymbol, &_audioCodecAppendInputDataErr, frameworkHandle, "AudioCodecAppendInputData", "10.2")
	registerSymbol(&_audioCodecGetPropertySymbol, &_audioCodecGetPropertyErr, frameworkHandle, "AudioCodecGetProperty", "10.2")
	registerSymbol(&_audioCodecGetPropertyInfoSymbol, &_audioCodecGetPropertyInfoErr, frameworkHandle, "AudioCodecGetPropertyInfo", "10.2")
	registerSymbol(&_audioCodecInitializeSymbol, &_audioCodecInitializeErr, frameworkHandle, "AudioCodecInitialize", "10.2")
	registerSymbol(&_audioCodecProduceOutputBufferListSymbol, &_audioCodecProduceOutputBufferListErr, frameworkHandle, "AudioCodecProduceOutputBufferList", "10.7")
	registerSymbol(&_audioCodecProduceOutputPacketsSymbol, &_audioCodecProduceOutputPacketsErr, frameworkHandle, "AudioCodecProduceOutputPackets", "10.2")
	registerSymbol(&_audioCodecResetSymbol, &_audioCodecResetErr, frameworkHandle, "AudioCodecReset", "10.2")
	registerSymbol(&_audioCodecSetPropertySymbol, &_audioCodecSetPropertyErr, frameworkHandle, "AudioCodecSetProperty", "10.2")
	registerSymbol(&_audioCodecUninitializeSymbol, &_audioCodecUninitializeErr, frameworkHandle, "AudioCodecUninitialize", "10.2")
	registerSymbol(&_audioComponentCopyConfigurationInfoSymbol, &_audioComponentCopyConfigurationInfoErr, frameworkHandle, "AudioComponentCopyConfigurationInfo", "10.7")
	registerSymbol(&_audioComponentCopyIconSymbol, &_audioComponentCopyIconErr, frameworkHandle, "AudioComponentCopyIcon", "11.0")
	registerSymbol(&_audioComponentCopyNameSymbol, &_audioComponentCopyNameErr, frameworkHandle, "AudioComponentCopyName", "10.6")
	registerSymbol(&_audioComponentCountSymbol, &_audioComponentCountErr, frameworkHandle, "AudioComponentCount", "10.6")
	registerSymbol(&_audioComponentFindNextSymbol, &_audioComponentFindNextErr, frameworkHandle, "AudioComponentFindNext", "10.6")
	registerSymbol(&_audioComponentGetDescriptionSymbol, &_audioComponentGetDescriptionErr, frameworkHandle, "AudioComponentGetDescription", "10.6")
	registerSymbol(&_audioComponentGetIconSymbol, &_audioComponentGetIconErr, frameworkHandle, "AudioComponentGetIcon", "10.11")
	registerSymbol(&_audioComponentGetVersionSymbol, &_audioComponentGetVersionErr, frameworkHandle, "AudioComponentGetVersion", "10.6")
	registerSymbol(&_audioComponentInstanceCanDoSymbol, &_audioComponentInstanceCanDoErr, frameworkHandle, "AudioComponentInstanceCanDo", "10.6")
	registerSymbol(&_audioComponentInstanceDisposeSymbol, &_audioComponentInstanceDisposeErr, frameworkHandle, "AudioComponentInstanceDispose", "10.6")
	registerSymbol(&_audioComponentInstanceGetComponentSymbol, &_audioComponentInstanceGetComponentErr, frameworkHandle, "AudioComponentInstanceGetComponent", "10.6")
	registerSymbol(&_audioComponentInstanceNewSymbol, &_audioComponentInstanceNewErr, frameworkHandle, "AudioComponentInstanceNew", "10.6")
	registerFunc(&_audioComponentInstantiate, &_audioComponentInstantiateErr, frameworkHandle, "AudioComponentInstantiate", "10.11")
	registerFunc(&_audioComponentRegister, &_audioComponentRegisterErr, frameworkHandle, "AudioComponentRegister", "10.7")
	registerSymbol(&_audioComponentValidateSymbol, &_audioComponentValidateErr, frameworkHandle, "AudioComponentValidate", "10.7")
	registerFunc(&_audioComponentValidateWithResults, &_audioComponentValidateWithResultsErr, frameworkHandle, "AudioComponentValidateWithResults", "13.0")
	registerSymbol(&_audioConverterConvertBufferSymbol, &_audioConverterConvertBufferErr, frameworkHandle, "AudioConverterConvertBuffer", "10.1")
	registerSymbol(&_audioConverterConvertComplexBufferSymbol, &_audioConverterConvertComplexBufferErr, frameworkHandle, "AudioConverterConvertComplexBuffer", "10.7")
	registerSymbol(&_audioConverterDisposeSymbol, &_audioConverterDisposeErr, frameworkHandle, "AudioConverterDispose", "10.1")
	registerFunc(&_audioConverterFillBuffer, &_audioConverterFillBufferErr, frameworkHandle, "AudioConverterFillBuffer", "10.1")
	registerFunc(&_audioConverterFillComplexBuffer, &_audioConverterFillComplexBufferErr, frameworkHandle, "AudioConverterFillComplexBuffer", "10.2")
	registerFunc(&_audioConverterFillComplexBufferRealtimeSafe, &_audioConverterFillComplexBufferRealtimeSafeErr, frameworkHandle, "AudioConverterFillComplexBufferRealtimeSafe", "26.0")
	registerFunc(&_audioConverterFillComplexBufferWithPacketDependencies, &_audioConverterFillComplexBufferWithPacketDependenciesErr, frameworkHandle, "AudioConverterFillComplexBufferWithPacketDependencies", "26.0")
	registerSymbol(&_audioConverterGetPropertySymbol, &_audioConverterGetPropertyErr, frameworkHandle, "AudioConverterGetProperty", "10.1")
	registerSymbol(&_audioConverterGetPropertyInfoSymbol, &_audioConverterGetPropertyInfoErr, frameworkHandle, "AudioConverterGetPropertyInfo", "10.1")
	registerSymbol(&_audioConverterNewSymbol, &_audioConverterNewErr, frameworkHandle, "AudioConverterNew", "10.1")
	registerSymbol(&_audioConverterNewSpecificSymbol, &_audioConverterNewSpecificErr, frameworkHandle, "AudioConverterNewSpecific", "10.4")
	registerSymbol(&_audioConverterNewWithOptionsSymbol, &_audioConverterNewWithOptionsErr, frameworkHandle, "AudioConverterNewWithOptions", "15.0")
	registerFunc(&_audioConverterPrepare, &_audioConverterPrepareErr, frameworkHandle, "AudioConverterPrepare", "15.0")
	registerSymbol(&_audioConverterResetSymbol, &_audioConverterResetErr, frameworkHandle, "AudioConverterReset", "10.1")
	registerSymbol(&_audioConverterSetPropertySymbol, &_audioConverterSetPropertyErr, frameworkHandle, "AudioConverterSetProperty", "10.1")
	registerSymbol(&_audioFileCloseSymbol, &_audioFileCloseErr, frameworkHandle, "AudioFileClose", "10.2")
	registerSymbol(&_audioFileComponentCloseFileSymbol, &_audioFileComponentCloseFileErr, frameworkHandle, "AudioFileComponentCloseFile", "10.4")
	registerSymbol(&_audioFileComponentCountUserDataSymbol, &_audioFileComponentCountUserDataErr, frameworkHandle, "AudioFileComponentCountUserData", "10.4")
	registerSymbol(&_audioFileComponentCreateSymbol, &_audioFileComponentCreateErr, frameworkHandle, "AudioFileComponentCreate", "10.4")
	registerSymbol(&_audioFileComponentCreateURLSymbol, &_audioFileComponentCreateURLErr, frameworkHandle, "AudioFileComponentCreateURL", "10.5")
	registerFunc(&_audioFileComponentDataIsThisFormat, &_audioFileComponentDataIsThisFormatErr, frameworkHandle, "AudioFileComponentDataIsThisFormat", "10.4")
	registerSymbol(&_audioFileComponentExtensionIsThisFormatSymbol, &_audioFileComponentExtensionIsThisFormatErr, frameworkHandle, "AudioFileComponentExtensionIsThisFormat", "10.4")
	registerSymbol(&_audioFileComponentFileDataIsThisFormatSymbol, &_audioFileComponentFileDataIsThisFormatErr, frameworkHandle, "AudioFileComponentFileDataIsThisFormat", "10.4")
	registerSymbol(&_audioFileComponentFileIsThisFormatSymbol, &_audioFileComponentFileIsThisFormatErr, frameworkHandle, "AudioFileComponentFileIsThisFormat", "10.4")
	registerSymbol(&_audioFileComponentGetGlobalInfoSymbol, &_audioFileComponentGetGlobalInfoErr, frameworkHandle, "AudioFileComponentGetGlobalInfo", "10.4")
	registerSymbol(&_audioFileComponentGetGlobalInfoSizeSymbol, &_audioFileComponentGetGlobalInfoSizeErr, frameworkHandle, "AudioFileComponentGetGlobalInfoSize", "10.4")
	registerSymbol(&_audioFileComponentGetPropertySymbol, &_audioFileComponentGetPropertyErr, frameworkHandle, "AudioFileComponentGetProperty", "10.4")
	registerSymbol(&_audioFileComponentGetPropertyInfoSymbol, &_audioFileComponentGetPropertyInfoErr, frameworkHandle, "AudioFileComponentGetPropertyInfo", "10.4")
	registerSymbol(&_audioFileComponentGetUserDataSymbol, &_audioFileComponentGetUserDataErr, frameworkHandle, "AudioFileComponentGetUserData", "10.4")
	registerSymbol(&_audioFileComponentGetUserDataAtOffsetSymbol, &_audioFileComponentGetUserDataAtOffsetErr, frameworkHandle, "AudioFileComponentGetUserDataAtOffset", "14.0")
	registerSymbol(&_audioFileComponentGetUserDataSizeSymbol, &_audioFileComponentGetUserDataSizeErr, frameworkHandle, "AudioFileComponentGetUserDataSize", "10.4")
	registerSymbol(&_audioFileComponentGetUserDataSize64Symbol, &_audioFileComponentGetUserDataSize64Err, frameworkHandle, "AudioFileComponentGetUserDataSize64", "14.0")
	registerSymbol(&_audioFileComponentInitializeSymbol, &_audioFileComponentInitializeErr, frameworkHandle, "AudioFileComponentInitialize", "10.4")
	registerFunc(&_audioFileComponentInitializeWithCallbacks, &_audioFileComponentInitializeWithCallbacksErr, frameworkHandle, "AudioFileComponentInitializeWithCallbacks", "10.4")
	registerSymbol(&_audioFileComponentOpenFileSymbol, &_audioFileComponentOpenFileErr, frameworkHandle, "AudioFileComponentOpenFile", "10.4")
	registerSymbol(&_audioFileComponentOpenURLSymbol, &_audioFileComponentOpenURLErr, frameworkHandle, "AudioFileComponentOpenURL", "10.5")
	registerFunc(&_audioFileComponentOpenWithCallbacks, &_audioFileComponentOpenWithCallbacksErr, frameworkHandle, "AudioFileComponentOpenWithCallbacks", "10.4")
	registerSymbol(&_audioFileComponentOptimizeSymbol, &_audioFileComponentOptimizeErr, frameworkHandle, "AudioFileComponentOptimize", "10.4")
	registerSymbol(&_audioFileComponentReadBytesSymbol, &_audioFileComponentReadBytesErr, frameworkHandle, "AudioFileComponentReadBytes", "10.4")
	registerSymbol(&_audioFileComponentReadPacketDataSymbol, &_audioFileComponentReadPacketDataErr, frameworkHandle, "AudioFileComponentReadPacketData", "10.4")
	registerSymbol(&_audioFileComponentReadPacketsSymbol, &_audioFileComponentReadPacketsErr, frameworkHandle, "AudioFileComponentReadPackets", "10.4")
	registerSymbol(&_audioFileComponentRemoveUserDataSymbol, &_audioFileComponentRemoveUserDataErr, frameworkHandle, "AudioFileComponentRemoveUserData", "10.5")
	registerSymbol(&_audioFileComponentSetPropertySymbol, &_audioFileComponentSetPropertyErr, frameworkHandle, "AudioFileComponentSetProperty", "10.4")
	registerSymbol(&_audioFileComponentSetUserDataSymbol, &_audioFileComponentSetUserDataErr, frameworkHandle, "AudioFileComponentSetUserData", "10.4")
	registerSymbol(&_audioFileComponentWriteBytesSymbol, &_audioFileComponentWriteBytesErr, frameworkHandle, "AudioFileComponentWriteBytes", "10.4")
	registerSymbol(&_audioFileComponentWritePacketsSymbol, &_audioFileComponentWritePacketsErr, frameworkHandle, "AudioFileComponentWritePackets", "10.4")
	registerSymbol(&_audioFileCountUserDataSymbol, &_audioFileCountUserDataErr, frameworkHandle, "AudioFileCountUserData", "10.4")
	registerSymbol(&_audioFileCreateSymbol, &_audioFileCreateErr, frameworkHandle, "AudioFileCreate", "10.2")
	registerSymbol(&_audioFileCreateWithURLSymbol, &_audioFileCreateWithURLErr, frameworkHandle, "AudioFileCreateWithURL", "10.5")
	registerSymbol(&_audioFileGetGlobalInfoSymbol, &_audioFileGetGlobalInfoErr, frameworkHandle, "AudioFileGetGlobalInfo", "10.3")
	registerSymbol(&_audioFileGetGlobalInfoSizeSymbol, &_audioFileGetGlobalInfoSizeErr, frameworkHandle, "AudioFileGetGlobalInfoSize", "10.3")
	registerSymbol(&_audioFileGetPropertySymbol, &_audioFileGetPropertyErr, frameworkHandle, "AudioFileGetProperty", "10.2")
	registerSymbol(&_audioFileGetPropertyInfoSymbol, &_audioFileGetPropertyInfoErr, frameworkHandle, "AudioFileGetPropertyInfo", "10.2")
	registerSymbol(&_audioFileGetUserDataSymbol, &_audioFileGetUserDataErr, frameworkHandle, "AudioFileGetUserData", "10.4")
	registerSymbol(&_audioFileGetUserDataAtOffsetSymbol, &_audioFileGetUserDataAtOffsetErr, frameworkHandle, "AudioFileGetUserDataAtOffset", "14.0")
	registerSymbol(&_audioFileGetUserDataSizeSymbol, &_audioFileGetUserDataSizeErr, frameworkHandle, "AudioFileGetUserDataSize", "10.4")
	registerSymbol(&_audioFileGetUserDataSize64Symbol, &_audioFileGetUserDataSize64Err, frameworkHandle, "AudioFileGetUserDataSize64", "14.0")
	registerSymbol(&_audioFileInitializeSymbol, &_audioFileInitializeErr, frameworkHandle, "AudioFileInitialize", "10.2")
	registerFunc(&_audioFileInitializeWithCallbacks, &_audioFileInitializeWithCallbacksErr, frameworkHandle, "AudioFileInitializeWithCallbacks", "10.3")
	registerSymbol(&_audioFileOpenSymbol, &_audioFileOpenErr, frameworkHandle, "AudioFileOpen", "10.2")
	registerSymbol(&_audioFileOpenURLSymbol, &_audioFileOpenURLErr, frameworkHandle, "AudioFileOpenURL", "10.5")
	registerFunc(&_audioFileOpenWithCallbacks, &_audioFileOpenWithCallbacksErr, frameworkHandle, "AudioFileOpenWithCallbacks", "10.3")
	registerSymbol(&_audioFileOptimizeSymbol, &_audioFileOptimizeErr, frameworkHandle, "AudioFileOptimize", "10.2")
	registerSymbol(&_audioFileReadBytesSymbol, &_audioFileReadBytesErr, frameworkHandle, "AudioFileReadBytes", "10.2")
	registerSymbol(&_audioFileReadPacketDataSymbol, &_audioFileReadPacketDataErr, frameworkHandle, "AudioFileReadPacketData", "10.6")
	registerSymbol(&_audioFileReadPacketsSymbol, &_audioFileReadPacketsErr, frameworkHandle, "AudioFileReadPackets", "10.2")
	registerSymbol(&_audioFileRemoveUserDataSymbol, &_audioFileRemoveUserDataErr, frameworkHandle, "AudioFileRemoveUserData", "10.5")
	registerSymbol(&_audioFileSetPropertySymbol, &_audioFileSetPropertyErr, frameworkHandle, "AudioFileSetProperty", "10.2")
	registerSymbol(&_audioFileSetUserDataSymbol, &_audioFileSetUserDataErr, frameworkHandle, "AudioFileSetUserData", "10.4")
	registerSymbol(&_audioFileStreamCloseSymbol, &_audioFileStreamCloseErr, frameworkHandle, "AudioFileStreamClose", "10.5")
	registerSymbol(&_audioFileStreamGetPropertySymbol, &_audioFileStreamGetPropertyErr, frameworkHandle, "AudioFileStreamGetProperty", "10.5")
	registerSymbol(&_audioFileStreamGetPropertyInfoSymbol, &_audioFileStreamGetPropertyInfoErr, frameworkHandle, "AudioFileStreamGetPropertyInfo", "10.5")
	registerFunc(&_audioFileStreamOpen, &_audioFileStreamOpenErr, frameworkHandle, "AudioFileStreamOpen", "10.5")
	registerSymbol(&_audioFileStreamParseBytesSymbol, &_audioFileStreamParseBytesErr, frameworkHandle, "AudioFileStreamParseBytes", "10.5")
	registerSymbol(&_audioFileStreamSeekSymbol, &_audioFileStreamSeekErr, frameworkHandle, "AudioFileStreamSeek", "10.5")
	registerSymbol(&_audioFileStreamSetPropertySymbol, &_audioFileStreamSetPropertyErr, frameworkHandle, "AudioFileStreamSetProperty", "10.5")
	registerSymbol(&_audioFileWriteBytesSymbol, &_audioFileWriteBytesErr, frameworkHandle, "AudioFileWriteBytes", "10.2")
	registerSymbol(&_audioFileWritePacketsSymbol, &_audioFileWritePacketsErr, frameworkHandle, "AudioFileWritePackets", "10.2")
	registerSymbol(&_audioFileWritePacketsWithDependenciesSymbol, &_audioFileWritePacketsWithDependenciesErr, frameworkHandle, "AudioFileWritePacketsWithDependencies", "26.0")
	registerSymbol(&_audioFormatGetPropertySymbol, &_audioFormatGetPropertyErr, frameworkHandle, "AudioFormatGetProperty", "10.3")
	registerSymbol(&_audioFormatGetPropertyInfoSymbol, &_audioFormatGetPropertyInfoErr, frameworkHandle, "AudioFormatGetPropertyInfo", "10.3")
	registerSymbol(&_audioHardwareServiceAddPropertyListenerSymbol, &_audioHardwareServiceAddPropertyListenerErr, frameworkHandle, "AudioHardwareServiceAddPropertyListener", "10.5")
	registerSymbol(&_audioHardwareServiceGetPropertyDataSymbol, &_audioHardwareServiceGetPropertyDataErr, frameworkHandle, "AudioHardwareServiceGetPropertyData", "10.5")
	registerSymbol(&_audioHardwareServiceGetPropertyDataSizeSymbol, &_audioHardwareServiceGetPropertyDataSizeErr, frameworkHandle, "AudioHardwareServiceGetPropertyDataSize", "10.5")
	registerSymbol(&_audioHardwareServiceHasPropertySymbol, &_audioHardwareServiceHasPropertyErr, frameworkHandle, "AudioHardwareServiceHasProperty", "10.5")
	registerSymbol(&_audioHardwareServiceIsPropertySettableSymbol, &_audioHardwareServiceIsPropertySettableErr, frameworkHandle, "AudioHardwareServiceIsPropertySettable", "10.5")
	registerSymbol(&_audioHardwareServiceRemovePropertyListenerSymbol, &_audioHardwareServiceRemovePropertyListenerErr, frameworkHandle, "AudioHardwareServiceRemovePropertyListener", "10.5")
	registerSymbol(&_audioHardwareServiceSetPropertyDataSymbol, &_audioHardwareServiceSetPropertyDataErr, frameworkHandle, "AudioHardwareServiceSetPropertyData", "10.5")
	registerFunc(&_audioOutputUnitStart, &_audioOutputUnitStartErr, frameworkHandle, "AudioOutputUnitStart", "10.0")
	registerFunc(&_audioOutputUnitStop, &_audioOutputUnitStopErr, frameworkHandle, "AudioOutputUnitStop", "10.0")
	registerFunc(&_audioQueueAddPropertyListener, &_audioQueueAddPropertyListenerErr, frameworkHandle, "AudioQueueAddPropertyListener", "10.5")
	registerSymbol(&_audioQueueAllocateBufferSymbol, &_audioQueueAllocateBufferErr, frameworkHandle, "AudioQueueAllocateBuffer", "10.5")
	registerSymbol(&_audioQueueAllocateBufferWithPacketDescriptionsSymbol, &_audioQueueAllocateBufferWithPacketDescriptionsErr, frameworkHandle, "AudioQueueAllocateBufferWithPacketDescriptions", "10.6")
	registerSymbol(&_audioQueueCreateTimelineSymbol, &_audioQueueCreateTimelineErr, frameworkHandle, "AudioQueueCreateTimeline", "10.5")
	registerSymbol(&_audioQueueDeviceGetCurrentTimeSymbol, &_audioQueueDeviceGetCurrentTimeErr, frameworkHandle, "AudioQueueDeviceGetCurrentTime", "10.5")
	registerSymbol(&_audioQueueDeviceGetNearestStartTimeSymbol, &_audioQueueDeviceGetNearestStartTimeErr, frameworkHandle, "AudioQueueDeviceGetNearestStartTime", "10.5")
	registerSymbol(&_audioQueueDeviceTranslateTimeSymbol, &_audioQueueDeviceTranslateTimeErr, frameworkHandle, "AudioQueueDeviceTranslateTime", "10.5")
	registerSymbol(&_audioQueueDisposeSymbol, &_audioQueueDisposeErr, frameworkHandle, "AudioQueueDispose", "10.5")
	registerSymbol(&_audioQueueDisposeTimelineSymbol, &_audioQueueDisposeTimelineErr, frameworkHandle, "AudioQueueDisposeTimeline", "10.5")
	registerSymbol(&_audioQueueEnqueueBufferSymbol, &_audioQueueEnqueueBufferErr, frameworkHandle, "AudioQueueEnqueueBuffer", "10.5")
	registerSymbol(&_audioQueueEnqueueBufferWithParametersSymbol, &_audioQueueEnqueueBufferWithParametersErr, frameworkHandle, "AudioQueueEnqueueBufferWithParameters", "10.5")
	registerSymbol(&_audioQueueFlushSymbol, &_audioQueueFlushErr, frameworkHandle, "AudioQueueFlush", "10.5")
	registerSymbol(&_audioQueueFreeBufferSymbol, &_audioQueueFreeBufferErr, frameworkHandle, "AudioQueueFreeBuffer", "10.5")
	registerSymbol(&_audioQueueGetCurrentTimeSymbol, &_audioQueueGetCurrentTimeErr, frameworkHandle, "AudioQueueGetCurrentTime", "10.5")
	registerSymbol(&_audioQueueGetParameterSymbol, &_audioQueueGetParameterErr, frameworkHandle, "AudioQueueGetParameter", "10.5")
	registerSymbol(&_audioQueueGetPropertySymbol, &_audioQueueGetPropertyErr, frameworkHandle, "AudioQueueGetProperty", "10.5")
	registerSymbol(&_audioQueueGetPropertySizeSymbol, &_audioQueueGetPropertySizeErr, frameworkHandle, "AudioQueueGetPropertySize", "10.5")
	registerFunc(&_audioQueueNewInput, &_audioQueueNewInputErr, frameworkHandle, "AudioQueueNewInput", "10.5")
	registerFunc(&_audioQueueNewInputWithDispatchQueue, &_audioQueueNewInputWithDispatchQueueErr, frameworkHandle, "AudioQueueNewInputWithDispatchQueue", "10.6")
	registerFunc(&_audioQueueNewOutput, &_audioQueueNewOutputErr, frameworkHandle, "AudioQueueNewOutput", "10.5")
	registerFunc(&_audioQueueNewOutputWithDispatchQueue, &_audioQueueNewOutputWithDispatchQueueErr, frameworkHandle, "AudioQueueNewOutputWithDispatchQueue", "10.6")
	registerSymbol(&_audioQueueOfflineRenderSymbol, &_audioQueueOfflineRenderErr, frameworkHandle, "AudioQueueOfflineRender", "10.5")
	registerSymbol(&_audioQueuePauseSymbol, &_audioQueuePauseErr, frameworkHandle, "AudioQueuePause", "10.5")
	registerSymbol(&_audioQueuePrimeSymbol, &_audioQueuePrimeErr, frameworkHandle, "AudioQueuePrime", "10.5")
	registerSymbol(&_audioQueueProcessingTapDisposeSymbol, &_audioQueueProcessingTapDisposeErr, frameworkHandle, "AudioQueueProcessingTapDispose", "10.7")
	registerSymbol(&_audioQueueProcessingTapGetQueueTimeSymbol, &_audioQueueProcessingTapGetQueueTimeErr, frameworkHandle, "AudioQueueProcessingTapGetQueueTime", "10.8")
	registerSymbol(&_audioQueueProcessingTapGetSourceAudioSymbol, &_audioQueueProcessingTapGetSourceAudioErr, frameworkHandle, "AudioQueueProcessingTapGetSourceAudio", "10.7")
	registerFunc(&_audioQueueProcessingTapNew, &_audioQueueProcessingTapNewErr, frameworkHandle, "AudioQueueProcessingTapNew", "10.7")
	registerFunc(&_audioQueueRemovePropertyListener, &_audioQueueRemovePropertyListenerErr, frameworkHandle, "AudioQueueRemovePropertyListener", "10.5")
	registerSymbol(&_audioQueueResetSymbol, &_audioQueueResetErr, frameworkHandle, "AudioQueueReset", "10.5")
	registerSymbol(&_audioQueueSetOfflineRenderFormatSymbol, &_audioQueueSetOfflineRenderFormatErr, frameworkHandle, "AudioQueueSetOfflineRenderFormat", "10.5")
	registerSymbol(&_audioQueueSetParameterSymbol, &_audioQueueSetParameterErr, frameworkHandle, "AudioQueueSetParameter", "10.5")
	registerSymbol(&_audioQueueSetPropertySymbol, &_audioQueueSetPropertyErr, frameworkHandle, "AudioQueueSetProperty", "10.5")
	registerSymbol(&_audioQueueStartSymbol, &_audioQueueStartErr, frameworkHandle, "AudioQueueStart", "10.5")
	registerSymbol(&_audioQueueStopSymbol, &_audioQueueStopErr, frameworkHandle, "AudioQueueStop", "10.5")
	registerFunc(&_audioServicesAddSystemSoundCompletion, &_audioServicesAddSystemSoundCompletionErr, frameworkHandle, "AudioServicesAddSystemSoundCompletion", "10.5")
	registerSymbol(&_audioServicesCreateSystemSoundIDSymbol, &_audioServicesCreateSystemSoundIDErr, frameworkHandle, "AudioServicesCreateSystemSoundID", "10.5")
	registerSymbol(&_audioServicesDisposeSystemSoundIDSymbol, &_audioServicesDisposeSystemSoundIDErr, frameworkHandle, "AudioServicesDisposeSystemSoundID", "10.5")
	registerSymbol(&_audioServicesGetPropertySymbol, &_audioServicesGetPropertyErr, frameworkHandle, "AudioServicesGetProperty", "10.5")
	registerSymbol(&_audioServicesGetPropertyInfoSymbol, &_audioServicesGetPropertyInfoErr, frameworkHandle, "AudioServicesGetPropertyInfo", "10.5")
	registerSymbol(&_audioServicesPlayAlertSoundSymbol, &_audioServicesPlayAlertSoundErr, frameworkHandle, "AudioServicesPlayAlertSound", "10.5")
	registerFunc(&_audioServicesPlayAlertSoundWithCompletion, &_audioServicesPlayAlertSoundWithCompletionErr, frameworkHandle, "AudioServicesPlayAlertSoundWithCompletion", "10.11")
	registerSymbol(&_audioServicesPlaySystemSoundSymbol, &_audioServicesPlaySystemSoundErr, frameworkHandle, "AudioServicesPlaySystemSound", "10.5")
	registerFunc(&_audioServicesPlaySystemSoundWithCompletion, &_audioServicesPlaySystemSoundWithCompletionErr, frameworkHandle, "AudioServicesPlaySystemSoundWithCompletion", "10.11")
	registerSymbol(&_audioServicesRemoveSystemSoundCompletionSymbol, &_audioServicesRemoveSystemSoundCompletionErr, frameworkHandle, "AudioServicesRemoveSystemSoundCompletion", "10.5")
	registerSymbol(&_audioServicesSetPropertySymbol, &_audioServicesSetPropertyErr, frameworkHandle, "AudioServicesSetProperty", "10.5")
	registerFunc(&_audioUnitAddPropertyListener, &_audioUnitAddPropertyListenerErr, frameworkHandle, "AudioUnitAddPropertyListener", "10.0")
	registerFunc(&_audioUnitAddRenderNotify, &_audioUnitAddRenderNotifyErr, frameworkHandle, "AudioUnitAddRenderNotify", "10.2")
	registerSymbol(&_audioUnitExtensionCopyComponentListSymbol, &_audioUnitExtensionCopyComponentListErr, frameworkHandle, "AudioUnitExtensionCopyComponentList", "10.13")
	registerSymbol(&_audioUnitExtensionSetComponentListSymbol, &_audioUnitExtensionSetComponentListErr, frameworkHandle, "AudioUnitExtensionSetComponentList", "10.13")
	registerFunc(&_audioUnitGetParameter, &_audioUnitGetParameterErr, frameworkHandle, "AudioUnitGetParameter", "10.0")
	registerFunc(&_audioUnitGetProperty, &_audioUnitGetPropertyErr, frameworkHandle, "AudioUnitGetProperty", "10.0")
	registerFunc(&_audioUnitGetPropertyInfo, &_audioUnitGetPropertyInfoErr, frameworkHandle, "AudioUnitGetPropertyInfo", "10.0")
	registerFunc(&_audioUnitInitialize, &_audioUnitInitializeErr, frameworkHandle, "AudioUnitInitialize", "10.0")
	registerFunc(&_audioUnitProcess, &_audioUnitProcessErr, frameworkHandle, "AudioUnitProcess", "10.7")
	registerFunc(&_audioUnitProcessMultiple, &_audioUnitProcessMultipleErr, frameworkHandle, "AudioUnitProcessMultiple", "10.7")
	registerFunc(&_audioUnitRemovePropertyListenerWithUserData, &_audioUnitRemovePropertyListenerWithUserDataErr, frameworkHandle, "AudioUnitRemovePropertyListenerWithUserData", "10.5")
	registerFunc(&_audioUnitRemoveRenderNotify, &_audioUnitRemoveRenderNotifyErr, frameworkHandle, "AudioUnitRemoveRenderNotify", "10.2")
	registerFunc(&_audioUnitRender, &_audioUnitRenderErr, frameworkHandle, "AudioUnitRender", "10.2")
	registerFunc(&_audioUnitReset, &_audioUnitResetErr, frameworkHandle, "AudioUnitReset", "10.0")
	registerFunc(&_audioUnitScheduleParameters, &_audioUnitScheduleParametersErr, frameworkHandle, "AudioUnitScheduleParameters", "10.2")
	registerFunc(&_audioUnitSetParameter, &_audioUnitSetParameterErr, frameworkHandle, "AudioUnitSetParameter", "10.0")
	registerFunc(&_audioUnitSetProperty, &_audioUnitSetPropertyErr, frameworkHandle, "AudioUnitSetProperty", "10.0")
	registerFunc(&_audioUnitUninitialize, &_audioUnitUninitializeErr, frameworkHandle, "AudioUnitUninitialize", "10.0")
	registerFunc(&_audioWorkIntervalCreate, &_audioWorkIntervalCreateErr, frameworkHandle, "AudioWorkIntervalCreate", "11.0")
	registerFunc(&_cAClockAddListener, &_cAClockAddListenerErr, frameworkHandle, "CAClockAddListener", "10.4")
	registerSymbol(&_cAClockArmSymbol, &_cAClockArmErr, frameworkHandle, "CAClockArm", "10.4")
	registerSymbol(&_cAClockBarBeatTimeToBeatsSymbol, &_cAClockBarBeatTimeToBeatsErr, frameworkHandle, "CAClockBarBeatTimeToBeats", "10.4")
	registerSymbol(&_cAClockBeatsToBarBeatTimeSymbol, &_cAClockBeatsToBarBeatTimeErr, frameworkHandle, "CAClockBeatsToBarBeatTime", "10.4")
	registerSymbol(&_cAClockDisarmSymbol, &_cAClockDisarmErr, frameworkHandle, "CAClockDisarm", "10.4")
	registerSymbol(&_cAClockDisposeSymbol, &_cAClockDisposeErr, frameworkHandle, "CAClockDispose", "10.4")
	registerSymbol(&_cAClockGetCurrentTempoSymbol, &_cAClockGetCurrentTempoErr, frameworkHandle, "CAClockGetCurrentTempo", "10.4")
	registerSymbol(&_cAClockGetCurrentTimeSymbol, &_cAClockGetCurrentTimeErr, frameworkHandle, "CAClockGetCurrentTime", "10.4")
	registerSymbol(&_cAClockGetPlayRateSymbol, &_cAClockGetPlayRateErr, frameworkHandle, "CAClockGetPlayRate", "10.4")
	registerSymbol(&_cAClockGetPropertySymbol, &_cAClockGetPropertyErr, frameworkHandle, "CAClockGetProperty", "10.4")
	registerSymbol(&_cAClockGetPropertyInfoSymbol, &_cAClockGetPropertyInfoErr, frameworkHandle, "CAClockGetPropertyInfo", "10.4")
	registerSymbol(&_cAClockGetStartTimeSymbol, &_cAClockGetStartTimeErr, frameworkHandle, "CAClockGetStartTime", "10.4")
	registerSymbol(&_cAClockNewSymbol, &_cAClockNewErr, frameworkHandle, "CAClockNew", "10.4")
	registerSymbol(&_cAClockParseMIDISymbol, &_cAClockParseMIDIErr, frameworkHandle, "CAClockParseMIDI", "10.5")
	registerFunc(&_cAClockRemoveListener, &_cAClockRemoveListenerErr, frameworkHandle, "CAClockRemoveListener", "10.4")
	registerSymbol(&_cAClockSMPTETimeToSecondsSymbol, &_cAClockSMPTETimeToSecondsErr, frameworkHandle, "CAClockSMPTETimeToSeconds", "10.4")
	registerSymbol(&_cAClockSecondsToSMPTETimeSymbol, &_cAClockSecondsToSMPTETimeErr, frameworkHandle, "CAClockSecondsToSMPTETime", "10.4")
	registerSymbol(&_cAClockSetCurrentTempoSymbol, &_cAClockSetCurrentTempoErr, frameworkHandle, "CAClockSetCurrentTempo", "10.4")
	registerSymbol(&_cAClockSetCurrentTimeSymbol, &_cAClockSetCurrentTimeErr, frameworkHandle, "CAClockSetCurrentTime", "10.4")
	registerSymbol(&_cAClockSetPlayRateSymbol, &_cAClockSetPlayRateErr, frameworkHandle, "CAClockSetPlayRate", "10.4")
	registerSymbol(&_cAClockSetPropertySymbol, &_cAClockSetPropertyErr, frameworkHandle, "CAClockSetProperty", "10.4")
	registerSymbol(&_cAClockStartSymbol, &_cAClockStartErr, frameworkHandle, "CAClockStart", "10.4")
	registerSymbol(&_cAClockStopSymbol, &_cAClockStopErr, frameworkHandle, "CAClockStop", "10.4")
	registerSymbol(&_cAClockTranslateTimeSymbol, &_cAClockTranslateTimeErr, frameworkHandle, "CAClockTranslateTime", "10.4")
	registerSymbol(&_cAShowSymbol, &_cAShowErr, frameworkHandle, "CAShow", "10.2")
	registerSymbol(&_cAShowFileSymbol, &_cAShowFileErr, frameworkHandle, "CAShowFile", "10.2")
	registerSymbol(&_copyInstrumentInfoFromSoundBankSymbol, &_copyInstrumentInfoFromSoundBankErr, frameworkHandle, "CopyInstrumentInfoFromSoundBank", "10.8")
	registerSymbol(&_copyNameFromSoundBankSymbol, &_copyNameFromSoundBankErr, frameworkHandle, "CopyNameFromSoundBank", "10.5")
	registerSymbol(&_disposeAUGraphSymbol, &_disposeAUGraphErr, frameworkHandle, "DisposeAUGraph", "10.0")
	registerSymbol(&_disposeMusicEventIteratorSymbol, &_disposeMusicEventIteratorErr, frameworkHandle, "DisposeMusicEventIterator", "10.0")
	registerSymbol(&_disposeMusicPlayerSymbol, &_disposeMusicPlayerErr, frameworkHandle, "DisposeMusicPlayer", "10.0")
	registerSymbol(&_disposeMusicSequenceSymbol, &_disposeMusicSequenceErr, frameworkHandle, "DisposeMusicSequence", "10.0")
	registerSymbol(&_extAudioFileCreateNewSymbol, &_extAudioFileCreateNewErr, frameworkHandle, "ExtAudioFileCreateNew", "10.4")
	registerSymbol(&_extAudioFileCreateWithURLSymbol, &_extAudioFileCreateWithURLErr, frameworkHandle, "ExtAudioFileCreateWithURL", "10.5")
	registerSymbol(&_extAudioFileDisposeSymbol, &_extAudioFileDisposeErr, frameworkHandle, "ExtAudioFileDispose", "10.4")
	registerSymbol(&_extAudioFileGetPropertySymbol, &_extAudioFileGetPropertyErr, frameworkHandle, "ExtAudioFileGetProperty", "10.4")
	registerSymbol(&_extAudioFileGetPropertyInfoSymbol, &_extAudioFileGetPropertyInfoErr, frameworkHandle, "ExtAudioFileGetPropertyInfo", "10.4")
	registerSymbol(&_extAudioFileOpenSymbol, &_extAudioFileOpenErr, frameworkHandle, "ExtAudioFileOpen", "10.4")
	registerSymbol(&_extAudioFileOpenURLSymbol, &_extAudioFileOpenURLErr, frameworkHandle, "ExtAudioFileOpenURL", "10.5")
	registerSymbol(&_extAudioFileReadSymbol, &_extAudioFileReadErr, frameworkHandle, "ExtAudioFileRead", "10.4")
	registerSymbol(&_extAudioFileSeekSymbol, &_extAudioFileSeekErr, frameworkHandle, "ExtAudioFileSeek", "10.4")
	registerSymbol(&_extAudioFileSetPropertySymbol, &_extAudioFileSetPropertyErr, frameworkHandle, "ExtAudioFileSetProperty", "10.4")
	registerSymbol(&_extAudioFileTellSymbol, &_extAudioFileTellErr, frameworkHandle, "ExtAudioFileTell", "10.4")
	registerSymbol(&_extAudioFileWrapAudioFileIDSymbol, &_extAudioFileWrapAudioFileIDErr, frameworkHandle, "ExtAudioFileWrapAudioFileID", "10.4")
	registerSymbol(&_extAudioFileWriteSymbol, &_extAudioFileWriteErr, frameworkHandle, "ExtAudioFileWrite", "10.4")
	registerSymbol(&_extAudioFileWriteAsyncSymbol, &_extAudioFileWriteAsyncErr, frameworkHandle, "ExtAudioFileWriteAsync", "10.4")
	registerSymbol(&_getNameFromSoundBankSymbol, &_getNameFromSoundBankErr, frameworkHandle, "GetNameFromSoundBank", "10.2")
	registerSymbol(&_musicDeviceMIDIEventSymbol, &_musicDeviceMIDIEventErr, frameworkHandle, "MusicDeviceMIDIEvent", "10.0")
	registerSymbol(&_musicDeviceMIDIEventListSymbol, &_musicDeviceMIDIEventListErr, frameworkHandle, "MusicDeviceMIDIEventList", "12.0")
	registerSymbol(&_musicDevicePrepareInstrumentSymbol, &_musicDevicePrepareInstrumentErr, frameworkHandle, "MusicDevicePrepareInstrument", "10.0")
	registerSymbol(&_musicDeviceReleaseInstrumentSymbol, &_musicDeviceReleaseInstrumentErr, frameworkHandle, "MusicDeviceReleaseInstrument", "10.0")
	registerSymbol(&_musicDeviceStartNoteSymbol, &_musicDeviceStartNoteErr, frameworkHandle, "MusicDeviceStartNote", "10.0")
	registerSymbol(&_musicDeviceStopNoteSymbol, &_musicDeviceStopNoteErr, frameworkHandle, "MusicDeviceStopNote", "10.0")
	registerFunc(&_musicDeviceSysEx, &_musicDeviceSysExErr, frameworkHandle, "MusicDeviceSysEx", "10.0")
	registerSymbol(&_musicEventIteratorDeleteEventSymbol, &_musicEventIteratorDeleteEventErr, frameworkHandle, "MusicEventIteratorDeleteEvent", "10.0")
	registerSymbol(&_musicEventIteratorGetEventInfoSymbol, &_musicEventIteratorGetEventInfoErr, frameworkHandle, "MusicEventIteratorGetEventInfo", "10.0")
	registerSymbol(&_musicEventIteratorHasCurrentEventSymbol, &_musicEventIteratorHasCurrentEventErr, frameworkHandle, "MusicEventIteratorHasCurrentEvent", "10.2")
	registerSymbol(&_musicEventIteratorHasNextEventSymbol, &_musicEventIteratorHasNextEventErr, frameworkHandle, "MusicEventIteratorHasNextEvent", "10.0")
	registerSymbol(&_musicEventIteratorHasPreviousEventSymbol, &_musicEventIteratorHasPreviousEventErr, frameworkHandle, "MusicEventIteratorHasPreviousEvent", "10.0")
	registerSymbol(&_musicEventIteratorNextEventSymbol, &_musicEventIteratorNextEventErr, frameworkHandle, "MusicEventIteratorNextEvent", "10.0")
	registerSymbol(&_musicEventIteratorPreviousEventSymbol, &_musicEventIteratorPreviousEventErr, frameworkHandle, "MusicEventIteratorPreviousEvent", "10.0")
	registerSymbol(&_musicEventIteratorSeekSymbol, &_musicEventIteratorSeekErr, frameworkHandle, "MusicEventIteratorSeek", "10.0")
	registerSymbol(&_musicEventIteratorSetEventInfoSymbol, &_musicEventIteratorSetEventInfoErr, frameworkHandle, "MusicEventIteratorSetEventInfo", "10.2")
	registerSymbol(&_musicEventIteratorSetEventTimeSymbol, &_musicEventIteratorSetEventTimeErr, frameworkHandle, "MusicEventIteratorSetEventTime", "10.0")
	registerSymbol(&_musicPlayerGetBeatsForHostTimeSymbol, &_musicPlayerGetBeatsForHostTimeErr, frameworkHandle, "MusicPlayerGetBeatsForHostTime", "10.2")
	registerSymbol(&_musicPlayerGetHostTimeForBeatsSymbol, &_musicPlayerGetHostTimeForBeatsErr, frameworkHandle, "MusicPlayerGetHostTimeForBeats", "10.2")
	registerSymbol(&_musicPlayerGetPlayRateScalarSymbol, &_musicPlayerGetPlayRateScalarErr, frameworkHandle, "MusicPlayerGetPlayRateScalar", "10.3")
	registerSymbol(&_musicPlayerGetSequenceSymbol, &_musicPlayerGetSequenceErr, frameworkHandle, "MusicPlayerGetSequence", "10.3")
	registerSymbol(&_musicPlayerGetTimeSymbol, &_musicPlayerGetTimeErr, frameworkHandle, "MusicPlayerGetTime", "10.0")
	registerSymbol(&_musicPlayerIsPlayingSymbol, &_musicPlayerIsPlayingErr, frameworkHandle, "MusicPlayerIsPlaying", "10.2")
	registerSymbol(&_musicPlayerPrerollSymbol, &_musicPlayerPrerollErr, frameworkHandle, "MusicPlayerPreroll", "10.0")
	registerSymbol(&_musicPlayerSetPlayRateScalarSymbol, &_musicPlayerSetPlayRateScalarErr, frameworkHandle, "MusicPlayerSetPlayRateScalar", "10.3")
	registerSymbol(&_musicPlayerSetSequenceSymbol, &_musicPlayerSetSequenceErr, frameworkHandle, "MusicPlayerSetSequence", "10.0")
	registerSymbol(&_musicPlayerSetTimeSymbol, &_musicPlayerSetTimeErr, frameworkHandle, "MusicPlayerSetTime", "10.0")
	registerSymbol(&_musicPlayerStartSymbol, &_musicPlayerStartErr, frameworkHandle, "MusicPlayerStart", "10.0")
	registerSymbol(&_musicPlayerStopSymbol, &_musicPlayerStopErr, frameworkHandle, "MusicPlayerStop", "10.0")
	registerSymbol(&_musicSequenceBarBeatTimeToBeatsSymbol, &_musicSequenceBarBeatTimeToBeatsErr, frameworkHandle, "MusicSequenceBarBeatTimeToBeats", "10.5")
	registerSymbol(&_musicSequenceBeatsToBarBeatTimeSymbol, &_musicSequenceBeatsToBarBeatTimeErr, frameworkHandle, "MusicSequenceBeatsToBarBeatTime", "10.5")
	registerSymbol(&_musicSequenceDisposeTrackSymbol, &_musicSequenceDisposeTrackErr, frameworkHandle, "MusicSequenceDisposeTrack", "10.0")
	registerSymbol(&_musicSequenceFileCreateSymbol, &_musicSequenceFileCreateErr, frameworkHandle, "MusicSequenceFileCreate", "10.5")
	registerSymbol(&_musicSequenceFileCreateDataSymbol, &_musicSequenceFileCreateDataErr, frameworkHandle, "MusicSequenceFileCreateData", "10.5")
	registerSymbol(&_musicSequenceFileLoadSymbol, &_musicSequenceFileLoadErr, frameworkHandle, "MusicSequenceFileLoad", "10.5")
	registerSymbol(&_musicSequenceFileLoadDataSymbol, &_musicSequenceFileLoadDataErr, frameworkHandle, "MusicSequenceFileLoadData", "10.5")
	registerSymbol(&_musicSequenceGetAUGraphSymbol, &_musicSequenceGetAUGraphErr, frameworkHandle, "MusicSequenceGetAUGraph", "10.0")
	registerSymbol(&_musicSequenceGetBeatsForSecondsSymbol, &_musicSequenceGetBeatsForSecondsErr, frameworkHandle, "MusicSequenceGetBeatsForSeconds", "10.2")
	registerSymbol(&_musicSequenceGetIndTrackSymbol, &_musicSequenceGetIndTrackErr, frameworkHandle, "MusicSequenceGetIndTrack", "10.0")
	registerSymbol(&_musicSequenceGetInfoDictionarySymbol, &_musicSequenceGetInfoDictionaryErr, frameworkHandle, "MusicSequenceGetInfoDictionary", "10.5")
	registerSymbol(&_musicSequenceGetSecondsForBeatsSymbol, &_musicSequenceGetSecondsForBeatsErr, frameworkHandle, "MusicSequenceGetSecondsForBeats", "10.2")
	registerSymbol(&_musicSequenceGetSequenceTypeSymbol, &_musicSequenceGetSequenceTypeErr, frameworkHandle, "MusicSequenceGetSequenceType", "10.5")
	registerSymbol(&_musicSequenceGetTempoTrackSymbol, &_musicSequenceGetTempoTrackErr, frameworkHandle, "MusicSequenceGetTempoTrack", "10.1")
	registerSymbol(&_musicSequenceGetTrackCountSymbol, &_musicSequenceGetTrackCountErr, frameworkHandle, "MusicSequenceGetTrackCount", "10.0")
	registerSymbol(&_musicSequenceGetTrackIndexSymbol, &_musicSequenceGetTrackIndexErr, frameworkHandle, "MusicSequenceGetTrackIndex", "10.0")
	registerSymbol(&_musicSequenceLoadSMFDataWithFlagsSymbol, &_musicSequenceLoadSMFDataWithFlagsErr, frameworkHandle, "MusicSequenceLoadSMFDataWithFlags", "10.3")
	registerSymbol(&_musicSequenceLoadSMFWithFlagsSymbol, &_musicSequenceLoadSMFWithFlagsErr, frameworkHandle, "MusicSequenceLoadSMFWithFlags", "10.3")
	registerSymbol(&_musicSequenceNewTrackSymbol, &_musicSequenceNewTrackErr, frameworkHandle, "MusicSequenceNewTrack", "10.0")
	registerSymbol(&_musicSequenceReverseSymbol, &_musicSequenceReverseErr, frameworkHandle, "MusicSequenceReverse", "10.0")
	registerSymbol(&_musicSequenceSaveMIDIFileSymbol, &_musicSequenceSaveMIDIFileErr, frameworkHandle, "MusicSequenceSaveMIDIFile", "10.4")
	registerSymbol(&_musicSequenceSaveSMFDataSymbol, &_musicSequenceSaveSMFDataErr, frameworkHandle, "MusicSequenceSaveSMFData", "10.2")
	registerSymbol(&_musicSequenceSetAUGraphSymbol, &_musicSequenceSetAUGraphErr, frameworkHandle, "MusicSequenceSetAUGraph", "10.0")
	registerSymbol(&_musicSequenceSetMIDIEndpointSymbol, &_musicSequenceSetMIDIEndpointErr, frameworkHandle, "MusicSequenceSetMIDIEndpoint", "10.1")
	registerSymbol(&_musicSequenceSetSequenceTypeSymbol, &_musicSequenceSetSequenceTypeErr, frameworkHandle, "MusicSequenceSetSequenceType", "10.5")
	registerFunc(&_musicSequenceSetUserCallback, &_musicSequenceSetUserCallbackErr, frameworkHandle, "MusicSequenceSetUserCallback", "10.3")
	registerSymbol(&_musicTrackClearSymbol, &_musicTrackClearErr, frameworkHandle, "MusicTrackClear", "10.0")
	registerSymbol(&_musicTrackCopyInsertSymbol, &_musicTrackCopyInsertErr, frameworkHandle, "MusicTrackCopyInsert", "10.0")
	registerSymbol(&_musicTrackCutSymbol, &_musicTrackCutErr, frameworkHandle, "MusicTrackCut", "10.0")
	registerSymbol(&_musicTrackGetDestMIDIEndpointSymbol, &_musicTrackGetDestMIDIEndpointErr, frameworkHandle, "MusicTrackGetDestMIDIEndpoint", "10.1")
	registerSymbol(&_musicTrackGetDestNodeSymbol, &_musicTrackGetDestNodeErr, frameworkHandle, "MusicTrackGetDestNode", "10.1")
	registerSymbol(&_musicTrackGetPropertySymbol, &_musicTrackGetPropertyErr, frameworkHandle, "MusicTrackGetProperty", "10.0")
	registerSymbol(&_musicTrackGetSequenceSymbol, &_musicTrackGetSequenceErr, frameworkHandle, "MusicTrackGetSequence", "10.0")
	registerSymbol(&_musicTrackMergeSymbol, &_musicTrackMergeErr, frameworkHandle, "MusicTrackMerge", "10.0")
	registerSymbol(&_musicTrackMoveEventsSymbol, &_musicTrackMoveEventsErr, frameworkHandle, "MusicTrackMoveEvents", "10.0")
	registerSymbol(&_musicTrackNewAUPresetEventSymbol, &_musicTrackNewAUPresetEventErr, frameworkHandle, "MusicTrackNewAUPresetEvent", "10.3")
	registerSymbol(&_musicTrackNewExtendedControlEventSymbol, &_musicTrackNewExtendedControlEventErr, frameworkHandle, "MusicTrackNewExtendedControlEvent", "10.0")
	registerSymbol(&_musicTrackNewExtendedNoteEventSymbol, &_musicTrackNewExtendedNoteEventErr, frameworkHandle, "MusicTrackNewExtendedNoteEvent", "10.0")
	registerSymbol(&_musicTrackNewExtendedTempoEventSymbol, &_musicTrackNewExtendedTempoEventErr, frameworkHandle, "MusicTrackNewExtendedTempoEvent", "10.0")
	registerSymbol(&_musicTrackNewMIDIChannelEventSymbol, &_musicTrackNewMIDIChannelEventErr, frameworkHandle, "MusicTrackNewMIDIChannelEvent", "10.0")
	registerSymbol(&_musicTrackNewMIDINoteEventSymbol, &_musicTrackNewMIDINoteEventErr, frameworkHandle, "MusicTrackNewMIDINoteEvent", "10.0")
	registerSymbol(&_musicTrackNewMIDIRawDataEventSymbol, &_musicTrackNewMIDIRawDataEventErr, frameworkHandle, "MusicTrackNewMIDIRawDataEvent", "10.0")
	registerSymbol(&_musicTrackNewMetaEventSymbol, &_musicTrackNewMetaEventErr, frameworkHandle, "MusicTrackNewMetaEvent", "10.0")
	registerSymbol(&_musicTrackNewParameterEventSymbol, &_musicTrackNewParameterEventErr, frameworkHandle, "MusicTrackNewParameterEvent", "10.2")
	registerSymbol(&_musicTrackNewUserEventSymbol, &_musicTrackNewUserEventErr, frameworkHandle, "MusicTrackNewUserEvent", "10.0")
	registerSymbol(&_musicTrackSetDestMIDIEndpointSymbol, &_musicTrackSetDestMIDIEndpointErr, frameworkHandle, "MusicTrackSetDestMIDIEndpoint", "10.1")
	registerSymbol(&_musicTrackSetDestNodeSymbol, &_musicTrackSetDestNodeErr, frameworkHandle, "MusicTrackSetDestNode", "10.0")
	registerSymbol(&_musicTrackSetPropertySymbol, &_musicTrackSetPropertyErr, frameworkHandle, "MusicTrackSetProperty", "10.0")
	registerSymbol(&_newAUGraphSymbol, &_newAUGraphErr, frameworkHandle, "NewAUGraph", "10.0")
	registerSymbol(&_newMusicEventIteratorSymbol, &_newMusicEventIteratorErr, frameworkHandle, "NewMusicEventIterator", "10.0")
	registerSymbol(&_newMusicPlayerSymbol, &_newMusicPlayerErr, frameworkHandle, "NewMusicPlayer", "10.0")
	registerSymbol(&_newMusicSequenceSymbol, &_newMusicSequenceErr, frameworkHandle, "NewMusicSequence", "10.0")
	registerSymbol(&_newMusicTrackFromSymbol, &_newMusicTrackFromErr, frameworkHandle, "NewMusicTrackFrom", "10.0")
}
