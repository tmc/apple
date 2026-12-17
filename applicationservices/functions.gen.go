// Code generated from Apple documentation for ApplicationServices. DO NOT EDIT.

package applicationservices

import (
	"fmt"
	"math"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/coreservices"
	"github.com/tmc/apple/internal/appleffi"
	"github.com/tmc/apple/kernel"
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
		return fmt.Sprintf("ApplicationServices: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("ApplicationServices: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("ApplicationServices: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("ApplicationServices: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in ApplicationServices, whether or not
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
		return 0, fmt.Errorf("ApplicationServices: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the ApplicationServices C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the ApplicationServices C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the ApplicationServices symbol name into fptr, which must be a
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
			err = fmt.Errorf("ApplicationServices: bind symbol %s: %v", name, r)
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

var _aXAPIEnabledSymbol uintptr
var _aXAPIEnabledErr error

// TryAXAPIEnabled is like [AXAPIEnabled] but returns an error
// instead of panicking if AXAPIEnabled is unavailable at run time.
func TryAXAPIEnabled() (bool, error) {
	if _aXAPIEnabledSymbol == 0 {
		return false, symbolCallError("AXAPIEnabled", "10.0", _aXAPIEnabledErr)
	}
	_r1 := appleffi.Call0(_aXAPIEnabledSymbol)
	return byte(_r1) != 0, nil
}

// AXAPIEnabled returns whether the accessibility API is enabled.
//
// It panics if AXAPIEnabled is unavailable at run time;
// use [TryAXAPIEnabled] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1462072-axapienabled
func AXAPIEnabled() bool {
	result, callErr := TryAXAPIEnabled()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXIsProcessTrustedSymbol uintptr
var _aXIsProcessTrustedErr error

// TryAXIsProcessTrusted is like [AXIsProcessTrusted] but returns an error
// instead of panicking if AXIsProcessTrusted is unavailable at run time.
func TryAXIsProcessTrusted() (bool, error) {
	if _aXIsProcessTrustedSymbol == 0 {
		return false, symbolCallError("AXIsProcessTrusted", "10.4", _aXIsProcessTrustedErr)
	}
	_r1 := appleffi.Call0(_aXIsProcessTrustedSymbol)
	return byte(_r1) != 0, nil
}

// AXIsProcessTrusted returns whether the current process is a trusted accessibility client.
//
// It panics if AXIsProcessTrusted is unavailable at run time;
// use [TryAXIsProcessTrusted] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1460720-axisprocesstrusted
func AXIsProcessTrusted() bool {
	result, callErr := TryAXIsProcessTrusted()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXIsProcessTrustedWithOptionsSymbol uintptr
var _aXIsProcessTrustedWithOptionsErr error

// TryAXIsProcessTrustedWithOptions is like [AXIsProcessTrustedWithOptions] but returns an error
// instead of panicking if AXIsProcessTrustedWithOptions is unavailable at run time.
func TryAXIsProcessTrustedWithOptions(options corefoundation.CFDictionaryRef) (bool, error) {
	if _aXIsProcessTrustedWithOptionsSymbol == 0 {
		return false, symbolCallError("AXIsProcessTrustedWithOptions", "10.9", _aXIsProcessTrustedWithOptionsErr)
	}
	_r1 := appleffi.Call1(_aXIsProcessTrustedWithOptionsSymbol, uintptr(options))
	return byte(_r1) != 0, nil
}

// AXIsProcessTrustedWithOptions returns whether the current process is a trusted accessibility client.
//
// It panics if AXIsProcessTrustedWithOptions is unavailable at run time;
// use [TryAXIsProcessTrustedWithOptions] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1459186-axisprocesstrustedwithoptions
func AXIsProcessTrustedWithOptions(options corefoundation.CFDictionaryRef) bool {
	result, callErr := TryAXIsProcessTrustedWithOptions(options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXMakeProcessTrustedSymbol uintptr
var _aXMakeProcessTrustedErr error

// TryAXMakeProcessTrusted is like [AXMakeProcessTrusted] but returns an error
// instead of panicking if AXMakeProcessTrusted is unavailable at run time.
func TryAXMakeProcessTrusted(executablePath corefoundation.CFStringRef) (AXError, error) {
	if _aXMakeProcessTrustedSymbol == 0 {
		return *new(AXError), symbolCallError("AXMakeProcessTrusted", "10.4", _aXMakeProcessTrustedErr)
	}
	_r1 := appleffi.Call1(_aXMakeProcessTrustedSymbol, uintptr(executablePath))
	return AXError(_r1), nil
}

// AXMakeProcessTrusted attempts to make the process represented by the specified path a trusted accessibility client.
//
// It panics if AXMakeProcessTrusted is unavailable at run time;
// use [TryAXMakeProcessTrusted] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1462083-axmakeprocesstrusted
func AXMakeProcessTrusted(executablePath corefoundation.CFStringRef) AXError {
	result, callErr := TryAXMakeProcessTrusted(executablePath)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXObserverAddNotification func(observer AXObserverRef, element AXUIElementRef, notification corefoundation.CFStringRef, refcon uintptr) AXError
var _aXObserverAddNotificationErr error

// TryAXObserverAddNotification is like [AXObserverAddNotification] but returns an error
// instead of panicking if AXObserverAddNotification is unavailable at run time.
func TryAXObserverAddNotification(observer AXObserverRef, element AXUIElementRef, notification corefoundation.CFStringRef, refcon uintptr) (AXError, error) {
	if _aXObserverAddNotification == nil {
		return *new(AXError), symbolCallError("AXObserverAddNotification", "10.2", _aXObserverAddNotificationErr)
	}
	return _aXObserverAddNotification(observer, element, notification, refcon), nil
}

// AXObserverAddNotification registers the specified observer to receive notifications from the specified accessibility object.
//
// It panics if AXObserverAddNotification is unavailable at run time;
// use [TryAXObserverAddNotification] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1462089-axobserveraddnotification
func AXObserverAddNotification(observer AXObserverRef, element AXUIElementRef, notification corefoundation.CFStringRef, refcon uintptr) AXError {
	result, callErr := TryAXObserverAddNotification(observer, element, notification, refcon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXObserverCreate func(application int32, callback unsafe.Pointer, outObserver *AXObserverRef) AXError
var _aXObserverCreateErr error

// TryAXObserverCreate is like [AXObserverCreate] but returns an error
// instead of panicking if AXObserverCreate is unavailable at run time.
func TryAXObserverCreate(application int32, callback AXObserverCallback, outObserver *AXObserverRef) (AXError, error) {
	if _aXObserverCreate == nil {
		return *new(AXError), symbolCallError("AXObserverCreate", "10.2", _aXObserverCreateErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 AXObserverRef, blockArg1 AXUIElementRef, blockArg2 corefoundation.CFStringRef, blockArg3 unsafe.Pointer) {
		callback(blockArg0, blockArg1, blockArg2, blockArg3)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _aXObserverCreate(application, _block0, outObserver), nil
}

// AXObserverCreate creates a new observer that can receive notifications from the specified application.
//
// It panics if AXObserverCreate is unavailable at run time;
// use [TryAXObserverCreate] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1460133-axobservercreate
func AXObserverCreate(application int32, callback AXObserverCallback, outObserver *AXObserverRef) AXError {
	result, callErr := TryAXObserverCreate(application, callback, outObserver)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXObserverCreateWithInfoCallback func(application int32, callback unsafe.Pointer, outObserver *AXObserverRef) AXError
var _aXObserverCreateWithInfoCallbackErr error

// TryAXObserverCreateWithInfoCallback is like [AXObserverCreateWithInfoCallback] but returns an error
// instead of panicking if AXObserverCreateWithInfoCallback is unavailable at run time.
func TryAXObserverCreateWithInfoCallback(application int32, callback AXObserverCallbackWithInfo, outObserver *AXObserverRef) (AXError, error) {
	if _aXObserverCreateWithInfoCallback == nil {
		return *new(AXError), symbolCallError("AXObserverCreateWithInfoCallback", "10.9", _aXObserverCreateWithInfoCallbackErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 AXObserverRef, blockArg1 AXUIElementRef, blockArg2 corefoundation.CFStringRef, blockArg3 corefoundation.CFDictionaryRef, blockArg4 unsafe.Pointer) {
		callback(blockArg0, blockArg1, blockArg2, blockArg3, blockArg4)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _aXObserverCreateWithInfoCallback(application, _block0, outObserver), nil
}

// AXObserverCreateWithInfoCallback creates a new observer that can receive notifications with an information dictionary from the specified application.
//
// It panics if AXObserverCreateWithInfoCallback is unavailable at run time;
// use [TryAXObserverCreateWithInfoCallback] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1460610-axobservercreatewithinfocallback
func AXObserverCreateWithInfoCallback(application int32, callback AXObserverCallbackWithInfo, outObserver *AXObserverRef) AXError {
	result, callErr := TryAXObserverCreateWithInfoCallback(application, callback, outObserver)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXObserverGetRunLoopSource func(observer AXObserverRef) corefoundation.CFRunLoopSourceRef
var _aXObserverGetRunLoopSourceErr error

// TryAXObserverGetRunLoopSource is like [AXObserverGetRunLoopSource] but returns an error
// instead of panicking if AXObserverGetRunLoopSource is unavailable at run time.
func TryAXObserverGetRunLoopSource(observer AXObserverRef) (corefoundation.CFRunLoopSourceRef, error) {
	if _aXObserverGetRunLoopSource == nil {
		return *new(corefoundation.CFRunLoopSourceRef), symbolCallError("AXObserverGetRunLoopSource", "10.2", _aXObserverGetRunLoopSourceErr)
	}
	return _aXObserverGetRunLoopSource(observer), nil
}

// AXObserverGetRunLoopSource returns the observer's run loop source.
//
// It panics if AXObserverGetRunLoopSource is unavailable at run time;
// use [TryAXObserverGetRunLoopSource] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1459139-axobservergetrunloopsource
func AXObserverGetRunLoopSource(observer AXObserverRef) corefoundation.CFRunLoopSourceRef {
	result, callErr := TryAXObserverGetRunLoopSource(observer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXObserverGetTypeIDSymbol uintptr
var _aXObserverGetTypeIDErr error

// TryAXObserverGetTypeID is like [AXObserverGetTypeID] but returns an error
// instead of panicking if AXObserverGetTypeID is unavailable at run time.
func TryAXObserverGetTypeID() (uint, error) {
	if _aXObserverGetTypeIDSymbol == 0 {
		return 0, symbolCallError("AXObserverGetTypeID", "10.2", _aXObserverGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_aXObserverGetTypeIDSymbol)
	return uint(_r1), nil
}

// AXObserverGetTypeID returns the unique type identifier for the AXObserverRef type.
//
// It panics if AXObserverGetTypeID is unavailable at run time;
// use [TryAXObserverGetTypeID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1461244-axobservergettypeid
func AXObserverGetTypeID() uint {
	result, callErr := TryAXObserverGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXObserverRemoveNotification func(observer AXObserverRef, element AXUIElementRef, notification corefoundation.CFStringRef) AXError
var _aXObserverRemoveNotificationErr error

// TryAXObserverRemoveNotification is like [AXObserverRemoveNotification] but returns an error
// instead of panicking if AXObserverRemoveNotification is unavailable at run time.
func TryAXObserverRemoveNotification(observer AXObserverRef, element AXUIElementRef, notification corefoundation.CFStringRef) (AXError, error) {
	if _aXObserverRemoveNotification == nil {
		return *new(AXError), symbolCallError("AXObserverRemoveNotification", "10.2", _aXObserverRemoveNotificationErr)
	}
	return _aXObserverRemoveNotification(observer, element, notification), nil
}

// AXObserverRemoveNotification removes the specified notification from the list of notifications the observer wants to receive from the accessibility object.
//
// It panics if AXObserverRemoveNotification is unavailable at run time;
// use [TryAXObserverRemoveNotification] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1462066-axobserverremovenotification
func AXObserverRemoveNotification(observer AXObserverRef, element AXUIElementRef, notification corefoundation.CFStringRef) AXError {
	result, callErr := TryAXObserverRemoveNotification(observer, element, notification)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXTextMarkerCreate func(allocator corefoundation.CFAllocatorRef, bytes *byte, length int) AXTextMarkerRef
var _aXTextMarkerCreateErr error

// TryAXTextMarkerCreate is like [AXTextMarkerCreate] but returns an error
// instead of panicking if AXTextMarkerCreate is unavailable at run time.
func TryAXTextMarkerCreate(allocator corefoundation.CFAllocatorRef, bytes []byte, length int) (AXTextMarkerRef, error) {
	if _aXTextMarkerCreate == nil {
		return *new(AXTextMarkerRef), symbolCallError("AXTextMarkerCreate", "12.0", _aXTextMarkerCreateErr)
	}
	return _aXTextMarkerCreate(allocator, unsafe.SliceData(bytes), length), nil
}

// AXTextMarkerCreate.
//
// It panics if AXTextMarkerCreate is unavailable at run time;
// use [TryAXTextMarkerCreate] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/applicationservices/3882823-axtextmarkercreate
func AXTextMarkerCreate(allocator corefoundation.CFAllocatorRef, bytes []byte, length int) AXTextMarkerRef {
	result, callErr := TryAXTextMarkerCreate(allocator, bytes, length)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXTextMarkerGetBytePtr func(theTextMarker AXTextMarkerRef) *uint8
var _aXTextMarkerGetBytePtrErr error

// TryAXTextMarkerGetBytePtr is like [AXTextMarkerGetBytePtr] but returns an error
// instead of panicking if AXTextMarkerGetBytePtr is unavailable at run time.
func TryAXTextMarkerGetBytePtr(theTextMarker AXTextMarkerRef) (*uint8, error) {
	if _aXTextMarkerGetBytePtr == nil {
		return nil, symbolCallError("AXTextMarkerGetBytePtr", "12.0", _aXTextMarkerGetBytePtrErr)
	}
	return _aXTextMarkerGetBytePtr(theTextMarker), nil
}

// AXTextMarkerGetBytePtr.
//
// It panics if AXTextMarkerGetBytePtr is unavailable at run time;
// use [TryAXTextMarkerGetBytePtr] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/applicationservices/3882824-axtextmarkergetbyteptr
func AXTextMarkerGetBytePtr(theTextMarker AXTextMarkerRef) *uint8 {
	result, callErr := TryAXTextMarkerGetBytePtr(theTextMarker)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXTextMarkerGetLength func(marker AXTextMarkerRef) int
var _aXTextMarkerGetLengthErr error

// TryAXTextMarkerGetLength is like [AXTextMarkerGetLength] but returns an error
// instead of panicking if AXTextMarkerGetLength is unavailable at run time.
func TryAXTextMarkerGetLength(marker AXTextMarkerRef) (int, error) {
	if _aXTextMarkerGetLength == nil {
		return 0, symbolCallError("AXTextMarkerGetLength", "12.0", _aXTextMarkerGetLengthErr)
	}
	return _aXTextMarkerGetLength(marker), nil
}

// AXTextMarkerGetLength.
//
// It panics if AXTextMarkerGetLength is unavailable at run time;
// use [TryAXTextMarkerGetLength] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/applicationservices/3882825-axtextmarkergetlength
func AXTextMarkerGetLength(marker AXTextMarkerRef) int {
	result, callErr := TryAXTextMarkerGetLength(marker)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXTextMarkerGetTypeIDSymbol uintptr
var _aXTextMarkerGetTypeIDErr error

// TryAXTextMarkerGetTypeID is like [AXTextMarkerGetTypeID] but returns an error
// instead of panicking if AXTextMarkerGetTypeID is unavailable at run time.
func TryAXTextMarkerGetTypeID() (uint, error) {
	if _aXTextMarkerGetTypeIDSymbol == 0 {
		return 0, symbolCallError("AXTextMarkerGetTypeID", "12.0", _aXTextMarkerGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_aXTextMarkerGetTypeIDSymbol)
	return uint(_r1), nil
}

// AXTextMarkerGetTypeID.
//
// It panics if AXTextMarkerGetTypeID is unavailable at run time;
// use [TryAXTextMarkerGetTypeID] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/applicationservices/3882826-axtextmarkergettypeid
func AXTextMarkerGetTypeID() uint {
	result, callErr := TryAXTextMarkerGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXTextMarkerRangeCopyEndMarker func(textMarkerRange AXTextMarkerRangeRef) AXTextMarkerRef
var _aXTextMarkerRangeCopyEndMarkerErr error

// TryAXTextMarkerRangeCopyEndMarker is like [AXTextMarkerRangeCopyEndMarker] but returns an error
// instead of panicking if AXTextMarkerRangeCopyEndMarker is unavailable at run time.
func TryAXTextMarkerRangeCopyEndMarker(textMarkerRange AXTextMarkerRangeRef) (AXTextMarkerRef, error) {
	if _aXTextMarkerRangeCopyEndMarker == nil {
		return *new(AXTextMarkerRef), symbolCallError("AXTextMarkerRangeCopyEndMarker", "12.0", _aXTextMarkerRangeCopyEndMarkerErr)
	}
	return _aXTextMarkerRangeCopyEndMarker(textMarkerRange), nil
}

// AXTextMarkerRangeCopyEndMarker.
//
// It panics if AXTextMarkerRangeCopyEndMarker is unavailable at run time;
// use [TryAXTextMarkerRangeCopyEndMarker] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/applicationservices/3882827-axtextmarkerrangecopyendmarker
func AXTextMarkerRangeCopyEndMarker(textMarkerRange AXTextMarkerRangeRef) AXTextMarkerRef {
	result, callErr := TryAXTextMarkerRangeCopyEndMarker(textMarkerRange)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXTextMarkerRangeCopyStartMarker func(textMarkerRange AXTextMarkerRangeRef) AXTextMarkerRef
var _aXTextMarkerRangeCopyStartMarkerErr error

// TryAXTextMarkerRangeCopyStartMarker is like [AXTextMarkerRangeCopyStartMarker] but returns an error
// instead of panicking if AXTextMarkerRangeCopyStartMarker is unavailable at run time.
func TryAXTextMarkerRangeCopyStartMarker(textMarkerRange AXTextMarkerRangeRef) (AXTextMarkerRef, error) {
	if _aXTextMarkerRangeCopyStartMarker == nil {
		return *new(AXTextMarkerRef), symbolCallError("AXTextMarkerRangeCopyStartMarker", "12.0", _aXTextMarkerRangeCopyStartMarkerErr)
	}
	return _aXTextMarkerRangeCopyStartMarker(textMarkerRange), nil
}

// AXTextMarkerRangeCopyStartMarker.
//
// It panics if AXTextMarkerRangeCopyStartMarker is unavailable at run time;
// use [TryAXTextMarkerRangeCopyStartMarker] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/applicationservices/3882828-axtextmarkerrangecopystartmarker
func AXTextMarkerRangeCopyStartMarker(textMarkerRange AXTextMarkerRangeRef) AXTextMarkerRef {
	result, callErr := TryAXTextMarkerRangeCopyStartMarker(textMarkerRange)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXTextMarkerRangeCreate func(allocator corefoundation.CFAllocatorRef, startMarker AXTextMarkerRef, endMarker AXTextMarkerRef) AXTextMarkerRangeRef
var _aXTextMarkerRangeCreateErr error

// TryAXTextMarkerRangeCreate is like [AXTextMarkerRangeCreate] but returns an error
// instead of panicking if AXTextMarkerRangeCreate is unavailable at run time.
func TryAXTextMarkerRangeCreate(allocator corefoundation.CFAllocatorRef, startMarker AXTextMarkerRef, endMarker AXTextMarkerRef) (AXTextMarkerRangeRef, error) {
	if _aXTextMarkerRangeCreate == nil {
		return *new(AXTextMarkerRangeRef), symbolCallError("AXTextMarkerRangeCreate", "12.0", _aXTextMarkerRangeCreateErr)
	}
	return _aXTextMarkerRangeCreate(allocator, startMarker, endMarker), nil
}

// AXTextMarkerRangeCreate.
//
// It panics if AXTextMarkerRangeCreate is unavailable at run time;
// use [TryAXTextMarkerRangeCreate] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/applicationservices/3882829-axtextmarkerrangecreate
func AXTextMarkerRangeCreate(allocator corefoundation.CFAllocatorRef, startMarker AXTextMarkerRef, endMarker AXTextMarkerRef) AXTextMarkerRangeRef {
	result, callErr := TryAXTextMarkerRangeCreate(allocator, startMarker, endMarker)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXTextMarkerRangeCreateWithBytes func(allocator corefoundation.CFAllocatorRef, startMarkerBytes *byte, startMarkerLength int, endMarkerBytes *byte, endMarkerLength int) AXTextMarkerRangeRef
var _aXTextMarkerRangeCreateWithBytesErr error

// TryAXTextMarkerRangeCreateWithBytes is like [AXTextMarkerRangeCreateWithBytes] but returns an error
// instead of panicking if AXTextMarkerRangeCreateWithBytes is unavailable at run time.
func TryAXTextMarkerRangeCreateWithBytes(allocator corefoundation.CFAllocatorRef, startMarkerBytes []byte, startMarkerLength int, endMarkerBytes []byte, endMarkerLength int) (AXTextMarkerRangeRef, error) {
	if _aXTextMarkerRangeCreateWithBytes == nil {
		return *new(AXTextMarkerRangeRef), symbolCallError("AXTextMarkerRangeCreateWithBytes", "12.0", _aXTextMarkerRangeCreateWithBytesErr)
	}
	return _aXTextMarkerRangeCreateWithBytes(allocator, unsafe.SliceData(startMarkerBytes), startMarkerLength, unsafe.SliceData(endMarkerBytes), endMarkerLength), nil
}

// AXTextMarkerRangeCreateWithBytes.
//
// It panics if AXTextMarkerRangeCreateWithBytes is unavailable at run time;
// use [TryAXTextMarkerRangeCreateWithBytes] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/applicationservices/3882830-axtextmarkerrangecreatewithbytes
func AXTextMarkerRangeCreateWithBytes(allocator corefoundation.CFAllocatorRef, startMarkerBytes []byte, startMarkerLength int, endMarkerBytes []byte, endMarkerLength int) AXTextMarkerRangeRef {
	result, callErr := TryAXTextMarkerRangeCreateWithBytes(allocator, startMarkerBytes, startMarkerLength, endMarkerBytes, endMarkerLength)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXTextMarkerRangeGetTypeIDSymbol uintptr
var _aXTextMarkerRangeGetTypeIDErr error

// TryAXTextMarkerRangeGetTypeID is like [AXTextMarkerRangeGetTypeID] but returns an error
// instead of panicking if AXTextMarkerRangeGetTypeID is unavailable at run time.
func TryAXTextMarkerRangeGetTypeID() (uint, error) {
	if _aXTextMarkerRangeGetTypeIDSymbol == 0 {
		return 0, symbolCallError("AXTextMarkerRangeGetTypeID", "12.0", _aXTextMarkerRangeGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_aXTextMarkerRangeGetTypeIDSymbol)
	return uint(_r1), nil
}

// AXTextMarkerRangeGetTypeID.
//
// It panics if AXTextMarkerRangeGetTypeID is unavailable at run time;
// use [TryAXTextMarkerRangeGetTypeID] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/applicationservices/3882831-axtextmarkerrangegettypeid
func AXTextMarkerRangeGetTypeID() uint {
	result, callErr := TryAXTextMarkerRangeGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementCopyActionDescription func(element AXUIElementRef, action corefoundation.CFStringRef, description *corefoundation.CFStringRef) AXError
var _aXUIElementCopyActionDescriptionErr error

// TryAXUIElementCopyActionDescription is like [AXUIElementCopyActionDescription] but returns an error
// instead of panicking if AXUIElementCopyActionDescription is unavailable at run time.
func TryAXUIElementCopyActionDescription(element AXUIElementRef, action corefoundation.CFStringRef, description *corefoundation.CFStringRef) (AXError, error) {
	if _aXUIElementCopyActionDescription == nil {
		return *new(AXError), symbolCallError("AXUIElementCopyActionDescription", "10.2", _aXUIElementCopyActionDescriptionErr)
	}
	return _aXUIElementCopyActionDescription(element, action, description), nil
}

// AXUIElementCopyActionDescription returns a localized description of the specified accessibility object's action.
//
// It panics if AXUIElementCopyActionDescription is unavailable at run time;
// use [TryAXUIElementCopyActionDescription] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1462075-axuielementcopyactiondescription
func AXUIElementCopyActionDescription(element AXUIElementRef, action corefoundation.CFStringRef, description *corefoundation.CFStringRef) AXError {
	result, callErr := TryAXUIElementCopyActionDescription(element, action, description)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementCopyActionNames func(element AXUIElementRef, names *corefoundation.CFArrayRef) AXError
var _aXUIElementCopyActionNamesErr error

// TryAXUIElementCopyActionNames is like [AXUIElementCopyActionNames] but returns an error
// instead of panicking if AXUIElementCopyActionNames is unavailable at run time.
func TryAXUIElementCopyActionNames(element AXUIElementRef, names *corefoundation.CFArrayRef) (AXError, error) {
	if _aXUIElementCopyActionNames == nil {
		return *new(AXError), symbolCallError("AXUIElementCopyActionNames", "10.2", _aXUIElementCopyActionNamesErr)
	}
	return _aXUIElementCopyActionNames(element, names), nil
}

// AXUIElementCopyActionNames returns a list of all the actions the specified accessibility object can perform.
//
// It panics if AXUIElementCopyActionNames is unavailable at run time;
// use [TryAXUIElementCopyActionNames] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1462053-axuielementcopyactionnames
func AXUIElementCopyActionNames(element AXUIElementRef, names *corefoundation.CFArrayRef) AXError {
	result, callErr := TryAXUIElementCopyActionNames(element, names)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementCopyAttributeNames func(element AXUIElementRef, names *corefoundation.CFArrayRef) AXError
var _aXUIElementCopyAttributeNamesErr error

// TryAXUIElementCopyAttributeNames is like [AXUIElementCopyAttributeNames] but returns an error
// instead of panicking if AXUIElementCopyAttributeNames is unavailable at run time.
func TryAXUIElementCopyAttributeNames(element AXUIElementRef, names *corefoundation.CFArrayRef) (AXError, error) {
	if _aXUIElementCopyAttributeNames == nil {
		return *new(AXError), symbolCallError("AXUIElementCopyAttributeNames", "10.2", _aXUIElementCopyAttributeNamesErr)
	}
	return _aXUIElementCopyAttributeNames(element, names), nil
}

// AXUIElementCopyAttributeNames returns a list of all the attributes supported by the specified accessibility object.
//
// It panics if AXUIElementCopyAttributeNames is unavailable at run time;
// use [TryAXUIElementCopyAttributeNames] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1459475-axuielementcopyattributenames
func AXUIElementCopyAttributeNames(element AXUIElementRef, names *corefoundation.CFArrayRef) AXError {
	result, callErr := TryAXUIElementCopyAttributeNames(element, names)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementCopyAttributeValue func(element AXUIElementRef, attribute corefoundation.CFStringRef, value *corefoundation.CFTypeRef) AXError
var _aXUIElementCopyAttributeValueErr error

// TryAXUIElementCopyAttributeValue is like [AXUIElementCopyAttributeValue] but returns an error
// instead of panicking if AXUIElementCopyAttributeValue is unavailable at run time.
func TryAXUIElementCopyAttributeValue(element AXUIElementRef, attribute corefoundation.CFStringRef, value *corefoundation.CFTypeRef) (AXError, error) {
	if _aXUIElementCopyAttributeValue == nil {
		return *new(AXError), symbolCallError("AXUIElementCopyAttributeValue", "10.2", _aXUIElementCopyAttributeValueErr)
	}
	return _aXUIElementCopyAttributeValue(element, attribute, value), nil
}

// AXUIElementCopyAttributeValue returns the value of an accessibility object's attribute.
//
// It panics if AXUIElementCopyAttributeValue is unavailable at run time;
// use [TryAXUIElementCopyAttributeValue] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1462085-axuielementcopyattributevalue
func AXUIElementCopyAttributeValue(element AXUIElementRef, attribute corefoundation.CFStringRef, value *corefoundation.CFTypeRef) AXError {
	result, callErr := TryAXUIElementCopyAttributeValue(element, attribute, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementCopyAttributeValues func(element AXUIElementRef, attribute corefoundation.CFStringRef, index int, maxValues int, values *corefoundation.CFArrayRef) AXError
var _aXUIElementCopyAttributeValuesErr error

// TryAXUIElementCopyAttributeValues is like [AXUIElementCopyAttributeValues] but returns an error
// instead of panicking if AXUIElementCopyAttributeValues is unavailable at run time.
func TryAXUIElementCopyAttributeValues(element AXUIElementRef, attribute corefoundation.CFStringRef, index int, maxValues int, values *corefoundation.CFArrayRef) (AXError, error) {
	if _aXUIElementCopyAttributeValues == nil {
		return *new(AXError), symbolCallError("AXUIElementCopyAttributeValues", "10.2", _aXUIElementCopyAttributeValuesErr)
	}
	return _aXUIElementCopyAttributeValues(element, attribute, index, maxValues, values), nil
}

// AXUIElementCopyAttributeValues returns an array of attribute values for the accessibility object's attribute, starting at the specified index.
//
// It panics if AXUIElementCopyAttributeValues is unavailable at run time;
// use [TryAXUIElementCopyAttributeValues] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1462060-axuielementcopyattributevalues
func AXUIElementCopyAttributeValues(element AXUIElementRef, attribute corefoundation.CFStringRef, index int, maxValues int, values *corefoundation.CFArrayRef) AXError {
	result, callErr := TryAXUIElementCopyAttributeValues(element, attribute, index, maxValues, values)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementCopyElementAtPosition func(application AXUIElementRef, x float32, y float32, element *AXUIElementRef) AXError
var _aXUIElementCopyElementAtPositionErr error

// TryAXUIElementCopyElementAtPosition is like [AXUIElementCopyElementAtPosition] but returns an error
// instead of panicking if AXUIElementCopyElementAtPosition is unavailable at run time.
func TryAXUIElementCopyElementAtPosition(application AXUIElementRef, x float32, y float32, element *AXUIElementRef) (AXError, error) {
	if _aXUIElementCopyElementAtPosition == nil {
		return *new(AXError), symbolCallError("AXUIElementCopyElementAtPosition", "10.2", _aXUIElementCopyElementAtPositionErr)
	}
	return _aXUIElementCopyElementAtPosition(application, x, y, element), nil
}

// AXUIElementCopyElementAtPosition returns the accessibility object at the specified position in top-left relative screen coordinates.
//
// It panics if AXUIElementCopyElementAtPosition is unavailable at run time;
// use [TryAXUIElementCopyElementAtPosition] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1462077-axuielementcopyelementatposition
func AXUIElementCopyElementAtPosition(application AXUIElementRef, x float32, y float32, element *AXUIElementRef) AXError {
	result, callErr := TryAXUIElementCopyElementAtPosition(application, x, y, element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementCopyMultipleAttributeValues func(element AXUIElementRef, attributes corefoundation.CFArrayRef, options AXCopyMultipleAttributeOptions, values *corefoundation.CFArrayRef) AXError
var _aXUIElementCopyMultipleAttributeValuesErr error

// TryAXUIElementCopyMultipleAttributeValues is like [AXUIElementCopyMultipleAttributeValues] but returns an error
// instead of panicking if AXUIElementCopyMultipleAttributeValues is unavailable at run time.
func TryAXUIElementCopyMultipleAttributeValues(element AXUIElementRef, attributes corefoundation.CFArrayRef, options AXCopyMultipleAttributeOptions, values *corefoundation.CFArrayRef) (AXError, error) {
	if _aXUIElementCopyMultipleAttributeValues == nil {
		return *new(AXError), symbolCallError("AXUIElementCopyMultipleAttributeValues", "10.4", _aXUIElementCopyMultipleAttributeValuesErr)
	}
	return _aXUIElementCopyMultipleAttributeValues(element, attributes, options, values), nil
}

// AXUIElementCopyMultipleAttributeValues returns the values of multiple attributes in the accessibility object.
//
// It panics if AXUIElementCopyMultipleAttributeValues is unavailable at run time;
// use [TryAXUIElementCopyMultipleAttributeValues] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1462051-axuielementcopymultipleattribute
func AXUIElementCopyMultipleAttributeValues(element AXUIElementRef, attributes corefoundation.CFArrayRef, options AXCopyMultipleAttributeOptions, values *corefoundation.CFArrayRef) AXError {
	result, callErr := TryAXUIElementCopyMultipleAttributeValues(element, attributes, options, values)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementCopyParameterizedAttributeNames func(element AXUIElementRef, names *corefoundation.CFArrayRef) AXError
var _aXUIElementCopyParameterizedAttributeNamesErr error

// TryAXUIElementCopyParameterizedAttributeNames is like [AXUIElementCopyParameterizedAttributeNames] but returns an error
// instead of panicking if AXUIElementCopyParameterizedAttributeNames is unavailable at run time.
func TryAXUIElementCopyParameterizedAttributeNames(element AXUIElementRef, names *corefoundation.CFArrayRef) (AXError, error) {
	if _aXUIElementCopyParameterizedAttributeNames == nil {
		return *new(AXError), symbolCallError("AXUIElementCopyParameterizedAttributeNames", "10.3", _aXUIElementCopyParameterizedAttributeNamesErr)
	}
	return _aXUIElementCopyParameterizedAttributeNames(element, names), nil
}

// AXUIElementCopyParameterizedAttributeNames returns a list of all the parameterized attributes supported by the specified accessibility object.
//
// It panics if AXUIElementCopyParameterizedAttributeNames is unavailable at run time;
// use [TryAXUIElementCopyParameterizedAttributeNames] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1458783-axuielementcopyparameterizedattr
func AXUIElementCopyParameterizedAttributeNames(element AXUIElementRef, names *corefoundation.CFArrayRef) AXError {
	result, callErr := TryAXUIElementCopyParameterizedAttributeNames(element, names)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementCopyParameterizedAttributeValue func(element AXUIElementRef, parameterizedAttribute corefoundation.CFStringRef, parameter corefoundation.CFTypeRef, result *corefoundation.CFTypeRef) AXError
var _aXUIElementCopyParameterizedAttributeValueErr error

// TryAXUIElementCopyParameterizedAttributeValue is like [AXUIElementCopyParameterizedAttributeValue] but returns an error
// instead of panicking if AXUIElementCopyParameterizedAttributeValue is unavailable at run time.
func TryAXUIElementCopyParameterizedAttributeValue(element AXUIElementRef, parameterizedAttribute corefoundation.CFStringRef, parameter corefoundation.CFTypeRef, result *corefoundation.CFTypeRef) (AXError, error) {
	if _aXUIElementCopyParameterizedAttributeValue == nil {
		return *new(AXError), symbolCallError("AXUIElementCopyParameterizedAttributeValue", "10.3", _aXUIElementCopyParameterizedAttributeValueErr)
	}
	return _aXUIElementCopyParameterizedAttributeValue(element, parameterizedAttribute, parameter, result), nil
}

// AXUIElementCopyParameterizedAttributeValue returns the value of an accessibility object's parameterized attribute.
//
// It panics if AXUIElementCopyParameterizedAttributeValue is unavailable at run time;
// use [TryAXUIElementCopyParameterizedAttributeValue] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1461203-axuielementcopyparameterizedattr
func AXUIElementCopyParameterizedAttributeValue(element AXUIElementRef, parameterizedAttribute corefoundation.CFStringRef, parameter corefoundation.CFTypeRef, result *corefoundation.CFTypeRef) AXError {
	result0, callErr := TryAXUIElementCopyParameterizedAttributeValue(element, parameterizedAttribute, parameter, result)
	if callErr != nil {
		panic(callErr)
	}
	return result0
}

var _aXUIElementCreateApplication func(pid int32) AXUIElementRef
var _aXUIElementCreateApplicationErr error

// TryAXUIElementCreateApplication is like [AXUIElementCreateApplication] but returns an error
// instead of panicking if AXUIElementCreateApplication is unavailable at run time.
func TryAXUIElementCreateApplication(pid int32) (AXUIElementRef, error) {
	if _aXUIElementCreateApplication == nil {
		return *new(AXUIElementRef), symbolCallError("AXUIElementCreateApplication", "10.2", _aXUIElementCreateApplicationErr)
	}
	return _aXUIElementCreateApplication(pid), nil
}

// AXUIElementCreateApplication creates and returns the top-level accessibility object for the application with the specified process ID.
//
// It panics if AXUIElementCreateApplication is unavailable at run time;
// use [TryAXUIElementCreateApplication] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1459374-axuielementcreateapplication
func AXUIElementCreateApplication(pid int32) AXUIElementRef {
	result, callErr := TryAXUIElementCreateApplication(pid)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementCreateSystemWide func() AXUIElementRef
var _aXUIElementCreateSystemWideErr error

// TryAXUIElementCreateSystemWide is like [AXUIElementCreateSystemWide] but returns an error
// instead of panicking if AXUIElementCreateSystemWide is unavailable at run time.
func TryAXUIElementCreateSystemWide() (AXUIElementRef, error) {
	if _aXUIElementCreateSystemWide == nil {
		return *new(AXUIElementRef), symbolCallError("AXUIElementCreateSystemWide", "10.2", _aXUIElementCreateSystemWideErr)
	}
	return _aXUIElementCreateSystemWide(), nil
}

// AXUIElementCreateSystemWide returns an accessibility object that provides access to system attributes.
//
// It panics if AXUIElementCreateSystemWide is unavailable at run time;
// use [TryAXUIElementCreateSystemWide] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1462095-axuielementcreatesystemwide
func AXUIElementCreateSystemWide() AXUIElementRef {
	result, callErr := TryAXUIElementCreateSystemWide()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementGetAttributeValueCount func(element AXUIElementRef, attribute corefoundation.CFStringRef, count *int) AXError
var _aXUIElementGetAttributeValueCountErr error

// TryAXUIElementGetAttributeValueCount is like [AXUIElementGetAttributeValueCount] but returns an error
// instead of panicking if AXUIElementGetAttributeValueCount is unavailable at run time.
func TryAXUIElementGetAttributeValueCount(element AXUIElementRef, attribute corefoundation.CFStringRef, count *int) (AXError, error) {
	if _aXUIElementGetAttributeValueCount == nil {
		return *new(AXError), symbolCallError("AXUIElementGetAttributeValueCount", "10.2", _aXUIElementGetAttributeValueCountErr)
	}
	return _aXUIElementGetAttributeValueCount(element, attribute, count), nil
}

// AXUIElementGetAttributeValueCount returns the count of the array of an accessibility object's attribute value.
//
// It panics if AXUIElementGetAttributeValueCount is unavailable at run time;
// use [TryAXUIElementGetAttributeValueCount] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1459066-axuielementgetattributevaluecoun
func AXUIElementGetAttributeValueCount(element AXUIElementRef, attribute corefoundation.CFStringRef, count *int) AXError {
	result, callErr := TryAXUIElementGetAttributeValueCount(element, attribute, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementGetPid func(element AXUIElementRef, pid *int32) AXError
var _aXUIElementGetPidErr error

// TryAXUIElementGetPid is like [AXUIElementGetPid] but returns an error
// instead of panicking if AXUIElementGetPid is unavailable at run time.
func TryAXUIElementGetPid(element AXUIElementRef, pid *int32) (AXError, error) {
	if _aXUIElementGetPid == nil {
		return *new(AXError), symbolCallError("AXUIElementGetPid", "10.2", _aXUIElementGetPidErr)
	}
	return _aXUIElementGetPid(element, pid), nil
}

// AXUIElementGetPid returns the process ID associated with the specified accessibility object.
//
// It panics if AXUIElementGetPid is unavailable at run time;
// use [TryAXUIElementGetPid] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1460337-axuielementgetpid
func AXUIElementGetPid(element AXUIElementRef, pid *int32) AXError {
	result, callErr := TryAXUIElementGetPid(element, pid)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementGetTypeIDSymbol uintptr
var _aXUIElementGetTypeIDErr error

// TryAXUIElementGetTypeID is like [AXUIElementGetTypeID] but returns an error
// instead of panicking if AXUIElementGetTypeID is unavailable at run time.
func TryAXUIElementGetTypeID() (uint, error) {
	if _aXUIElementGetTypeIDSymbol == 0 {
		return 0, symbolCallError("AXUIElementGetTypeID", "10.2", _aXUIElementGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_aXUIElementGetTypeIDSymbol)
	return uint(_r1), nil
}

// AXUIElementGetTypeID returns the unique type identifier for the AXUIElementRef type.
//
// It panics if AXUIElementGetTypeID is unavailable at run time;
// use [TryAXUIElementGetTypeID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1460085-axuielementgettypeid
func AXUIElementGetTypeID() uint {
	result, callErr := TryAXUIElementGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementIsAttributeSettable func(element AXUIElementRef, attribute corefoundation.CFStringRef, settable *bool) AXError
var _aXUIElementIsAttributeSettableErr error

// TryAXUIElementIsAttributeSettable is like [AXUIElementIsAttributeSettable] but returns an error
// instead of panicking if AXUIElementIsAttributeSettable is unavailable at run time.
func TryAXUIElementIsAttributeSettable(element AXUIElementRef, attribute corefoundation.CFStringRef, settable *bool) (AXError, error) {
	if _aXUIElementIsAttributeSettable == nil {
		return *new(AXError), symbolCallError("AXUIElementIsAttributeSettable", "10.2", _aXUIElementIsAttributeSettableErr)
	}
	return _aXUIElementIsAttributeSettable(element, attribute, settable), nil
}

// AXUIElementIsAttributeSettable returns whether the specified accessibility object's attribute can be modified.
//
// It panics if AXUIElementIsAttributeSettable is unavailable at run time;
// use [TryAXUIElementIsAttributeSettable] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1459972-axuielementisattributesettable
func AXUIElementIsAttributeSettable(element AXUIElementRef, attribute corefoundation.CFStringRef, settable *bool) AXError {
	result, callErr := TryAXUIElementIsAttributeSettable(element, attribute, settable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementPerformAction func(element AXUIElementRef, action corefoundation.CFStringRef) AXError
var _aXUIElementPerformActionErr error

// TryAXUIElementPerformAction is like [AXUIElementPerformAction] but returns an error
// instead of panicking if AXUIElementPerformAction is unavailable at run time.
func TryAXUIElementPerformAction(element AXUIElementRef, action corefoundation.CFStringRef) (AXError, error) {
	if _aXUIElementPerformAction == nil {
		return *new(AXError), symbolCallError("AXUIElementPerformAction", "10.2", _aXUIElementPerformActionErr)
	}
	return _aXUIElementPerformAction(element, action), nil
}

// AXUIElementPerformAction requests that the specified accessibility object perform the specified action.
//
// It panics if AXUIElementPerformAction is unavailable at run time;
// use [TryAXUIElementPerformAction] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1462091-axuielementperformaction
func AXUIElementPerformAction(element AXUIElementRef, action corefoundation.CFStringRef) AXError {
	result, callErr := TryAXUIElementPerformAction(element, action)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementPostKeyboardEvent func(application AXUIElementRef, keyChar uint16, virtualKey uint16, keyDown bool) AXError
var _aXUIElementPostKeyboardEventErr error

// TryAXUIElementPostKeyboardEvent is like [AXUIElementPostKeyboardEvent] but returns an error
// instead of panicking if AXUIElementPostKeyboardEvent is unavailable at run time.
func TryAXUIElementPostKeyboardEvent(application AXUIElementRef, keyChar uint16, virtualKey uint16, keyDown bool) (AXError, error) {
	if _aXUIElementPostKeyboardEvent == nil {
		return *new(AXError), symbolCallError("AXUIElementPostKeyboardEvent", "10.0", _aXUIElementPostKeyboardEventErr)
	}
	return _aXUIElementPostKeyboardEvent(application, keyChar, virtualKey, keyDown), nil
}

// AXUIElementPostKeyboardEvent posts keys to the specified application.
//
// It panics if AXUIElementPostKeyboardEvent is unavailable at run time;
// use [TryAXUIElementPostKeyboardEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1462057-axuielementpostkeyboardevent
func AXUIElementPostKeyboardEvent(application AXUIElementRef, keyChar uint16, virtualKey uint16, keyDown bool) AXError {
	result, callErr := TryAXUIElementPostKeyboardEvent(application, keyChar, virtualKey, keyDown)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementSetAttributeValue func(element AXUIElementRef, attribute corefoundation.CFStringRef, value corefoundation.CFTypeRef) AXError
var _aXUIElementSetAttributeValueErr error

// TryAXUIElementSetAttributeValue is like [AXUIElementSetAttributeValue] but returns an error
// instead of panicking if AXUIElementSetAttributeValue is unavailable at run time.
func TryAXUIElementSetAttributeValue(element AXUIElementRef, attribute corefoundation.CFStringRef, value corefoundation.CFTypeRef) (AXError, error) {
	if _aXUIElementSetAttributeValue == nil {
		return *new(AXError), symbolCallError("AXUIElementSetAttributeValue", "10.2", _aXUIElementSetAttributeValueErr)
	}
	return _aXUIElementSetAttributeValue(element, attribute, value), nil
}

// AXUIElementSetAttributeValue sets the accessibility object's attribute to the specified value.
//
// It panics if AXUIElementSetAttributeValue is unavailable at run time;
// use [TryAXUIElementSetAttributeValue] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1460434-axuielementsetattributevalue
func AXUIElementSetAttributeValue(element AXUIElementRef, attribute corefoundation.CFStringRef, value corefoundation.CFTypeRef) AXError {
	result, callErr := TryAXUIElementSetAttributeValue(element, attribute, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXUIElementSetMessagingTimeout func(element AXUIElementRef, timeoutInSeconds float32) AXError
var _aXUIElementSetMessagingTimeoutErr error

// TryAXUIElementSetMessagingTimeout is like [AXUIElementSetMessagingTimeout] but returns an error
// instead of panicking if AXUIElementSetMessagingTimeout is unavailable at run time.
func TryAXUIElementSetMessagingTimeout(element AXUIElementRef, timeoutInSeconds float32) (AXError, error) {
	if _aXUIElementSetMessagingTimeout == nil {
		return *new(AXError), symbolCallError("AXUIElementSetMessagingTimeout", "10.4", _aXUIElementSetMessagingTimeoutErr)
	}
	return _aXUIElementSetMessagingTimeout(element, timeoutInSeconds), nil
}

// AXUIElementSetMessagingTimeout sets the timeout value used in the accessibility API.
//
// It panics if AXUIElementSetMessagingTimeout is unavailable at run time;
// use [TryAXUIElementSetMessagingTimeout] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1459345-axuielementsetmessagingtimeout
func AXUIElementSetMessagingTimeout(element AXUIElementRef, timeoutInSeconds float32) AXError {
	result, callErr := TryAXUIElementSetMessagingTimeout(element, timeoutInSeconds)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXValueCreate func(theType AXValueType, valuePtr unsafe.Pointer) AXValueRef
var _aXValueCreateErr error

// TryAXValueCreate is like [AXValueCreate] but returns an error
// instead of panicking if AXValueCreate is unavailable at run time.
func TryAXValueCreate(theType AXValueType, valuePtr unsafe.Pointer) (AXValueRef, error) {
	if _aXValueCreate == nil {
		return *new(AXValueRef), symbolCallError("AXValueCreate", "10.2", _aXValueCreateErr)
	}
	return _aXValueCreate(theType, valuePtr), nil
}

// AXValueCreate.
//
// It panics if AXValueCreate is unavailable at run time;
// use [TryAXValueCreate] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1459351-axvaluecreate
func AXValueCreate(theType AXValueType, valuePtr unsafe.Pointer) AXValueRef {
	result, callErr := TryAXValueCreate(theType, valuePtr)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXValueGetType func(value AXValueRef) AXValueType
var _aXValueGetTypeErr error

// TryAXValueGetType is like [AXValueGetType] but returns an error
// instead of panicking if AXValueGetType is unavailable at run time.
func TryAXValueGetType(value AXValueRef) (AXValueType, error) {
	if _aXValueGetType == nil {
		return *new(AXValueType), symbolCallError("AXValueGetType", "10.2", _aXValueGetTypeErr)
	}
	return _aXValueGetType(value), nil
}

// AXValueGetType.
//
// It panics if AXValueGetType is unavailable at run time;
// use [TryAXValueGetType] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1460911-axvaluegettype
func AXValueGetType(value AXValueRef) AXValueType {
	result, callErr := TryAXValueGetType(value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXValueGetTypeIDSymbol uintptr
var _aXValueGetTypeIDErr error

// TryAXValueGetTypeID is like [AXValueGetTypeID] but returns an error
// instead of panicking if AXValueGetTypeID is unavailable at run time.
func TryAXValueGetTypeID() (uint, error) {
	if _aXValueGetTypeIDSymbol == 0 {
		return 0, symbolCallError("AXValueGetTypeID", "10.3", _aXValueGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_aXValueGetTypeIDSymbol)
	return uint(_r1), nil
}

// AXValueGetTypeID.
//
// It panics if AXValueGetTypeID is unavailable at run time;
// use [TryAXValueGetTypeID] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1460780-axvaluegettypeid
func AXValueGetTypeID() uint {
	result, callErr := TryAXValueGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXValueGetValue func(value AXValueRef, theType AXValueType, valuePtr unsafe.Pointer) bool
var _aXValueGetValueErr error

// TryAXValueGetValue is like [AXValueGetValue] but returns an error
// instead of panicking if AXValueGetValue is unavailable at run time.
func TryAXValueGetValue(value AXValueRef, theType AXValueType, valuePtr unsafe.Pointer) (bool, error) {
	if _aXValueGetValue == nil {
		return false, symbolCallError("AXValueGetValue", "10.2", _aXValueGetValueErr)
	}
	return _aXValueGetValue(value, theType, valuePtr), nil
}

// AXValueGetValue.
//
// It panics if AXValueGetValue is unavailable at run time;
// use [TryAXValueGetValue] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1462933-axvaluegetvalue
func AXValueGetValue(value AXValueRef, theType AXValueType, valuePtr unsafe.Pointer) bool {
	result, callErr := TryAXValueGetValue(value, theType, valuePtr)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _continueSpeechSymbol uintptr
var _continueSpeechErr error

// TryContinueSpeech is like [ContinueSpeech] but returns an error
// instead of panicking if ContinueSpeech is unavailable at run time.
func TryContinueSpeech(chan_ *SpeechChannelRecord) (int16, error) {
	if _continueSpeechSymbol == 0 {
		return 0, symbolCallError("ContinueSpeech", "10.0", _continueSpeechErr)
	}
	_r1 := appleffi.Call1(_continueSpeechSymbol, uintptr(unsafe.Pointer(chan_)))
	return int16(_r1), nil
}

// ContinueSpeech resumes speech paused by the [PauseSpeechAt] function.
//
// It panics if ContinueSpeech is unavailable at run time;
// use [TryContinueSpeech] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1462728-continuespeech
func ContinueSpeech(chan_ *SpeechChannelRecord) int16 {
	result, callErr := TryContinueSpeech(chan_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _copyPhonemesFromTextSymbol uintptr
var _copyPhonemesFromTextErr error

// TryCopyPhonemesFromText is like [CopyPhonemesFromText] but returns an error
// instead of panicking if CopyPhonemesFromText is unavailable at run time.
func TryCopyPhonemesFromText(chan_ *SpeechChannelRecord, text corefoundation.CFStringRef, phonemes *corefoundation.CFStringRef) (int16, error) {
	if _copyPhonemesFromTextSymbol == 0 {
		return 0, symbolCallError("CopyPhonemesFromText", "10.5", _copyPhonemesFromTextErr)
	}
	_r1 := appleffi.Call3(_copyPhonemesFromTextSymbol, uintptr(unsafe.Pointer(chan_)), uintptr(text), uintptr(unsafe.Pointer(phonemes)))
	return int16(_r1), nil
}

// CopyPhonemesFromText converts the specified text string into its equivalent phonemic representation.
//
// It panics if CopyPhonemesFromText is unavailable at run time;
// use [TryCopyPhonemesFromText] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1460918-copyphonemesfromtext
func CopyPhonemesFromText(chan_ *SpeechChannelRecord, text corefoundation.CFStringRef, phonemes *corefoundation.CFStringRef) int16 {
	result, callErr := TryCopyPhonemesFromText(chan_, text, phonemes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _copyProcessNameSymbol uintptr
var _copyProcessNameErr error

// TryCopyProcessName is like [CopyProcessName] but returns an error
// instead of panicking if CopyProcessName is unavailable at run time.
func TryCopyProcessName(psn *ProcessSerialNumber, name *corefoundation.CFStringRef) (int32, error) {
	if _copyProcessNameSymbol == 0 {
		return 0, symbolCallError("CopyProcessName", "10.0", _copyProcessNameErr)
	}
	_r1 := appleffi.Call2(_copyProcessNameSymbol, uintptr(unsafe.Pointer(psn)), uintptr(unsafe.Pointer(name)))
	return int32(_r1), nil
}

// CopyProcessName.
//
// It panics if CopyProcessName is unavailable at run time;
// use [TryCopyProcessName] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1501067-copyprocessname
func CopyProcessName(psn *ProcessSerialNumber, name *corefoundation.CFStringRef) int32 {
	result, callErr := TryCopyProcessName(psn, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _copySpeechPropertySymbol uintptr
var _copySpeechPropertyErr error

// TryCopySpeechProperty is like [CopySpeechProperty] but returns an error
// instead of panicking if CopySpeechProperty is unavailable at run time.
func TryCopySpeechProperty(chan_ *SpeechChannelRecord, property corefoundation.CFStringRef, object *corefoundation.CFTypeRef) (int16, error) {
	if _copySpeechPropertySymbol == 0 {
		return 0, symbolCallError("CopySpeechProperty", "10.5", _copySpeechPropertyErr)
	}
	_r1 := appleffi.Call3(_copySpeechPropertySymbol, uintptr(unsafe.Pointer(chan_)), uintptr(property), uintptr(unsafe.Pointer(object)))
	return int16(_r1), nil
}

// CopySpeechProperty gets the value associated with the specified property of a speech channel.
//
// It panics if CopySpeechProperty is unavailable at run time;
// use [TryCopySpeechProperty] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1459075-copyspeechproperty
func CopySpeechProperty(chan_ *SpeechChannelRecord, property corefoundation.CFStringRef, object *corefoundation.CFTypeRef) int16 {
	result, callErr := TryCopySpeechProperty(chan_, property, object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _countVoicesSymbol uintptr
var _countVoicesErr error

// TryCountVoices is like [CountVoices] but returns an error
// instead of panicking if CountVoices is unavailable at run time.
func TryCountVoices(numVoices *int16) (int16, error) {
	if _countVoicesSymbol == 0 {
		return 0, symbolCallError("CountVoices", "10.0", _countVoicesErr)
	}
	_r1 := appleffi.Call1(_countVoicesSymbol, uintptr(unsafe.Pointer(numVoices)))
	return int16(_r1), nil
}

// CountVoices determines how many voices are available.
//
// It panics if CountVoices is unavailable at run time;
// use [TryCountVoices] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1459947-countvoices
func CountVoices(numVoices *int16) int16 {
	result, callErr := TryCountVoices(numVoices)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _disposeIconActionUPP func(userUPP IconActionUPP)
var _disposeIconActionUPPErr error

// TryDisposeIconActionUPP is like [DisposeIconActionUPP] but returns an error
// instead of panicking if DisposeIconActionUPP is unavailable at run time.
func TryDisposeIconActionUPP(userUPP IconActionUPP) error {
	if _disposeIconActionUPP == nil {
		return symbolCallError("DisposeIconActionUPP", "10.0", _disposeIconActionUPPErr)
	}
	_disposeIconActionUPP(userUPP)
	return nil
}

// DisposeIconActionUPP.
//
// It panics if DisposeIconActionUPP is unavailable at run time;
// use [TryDisposeIconActionUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1461028-disposeiconactionupp
func DisposeIconActionUPP(userUPP IconActionUPP) {
	if callErr := TryDisposeIconActionUPP(userUPP); callErr != nil {
		panic(callErr)
	}
}

var _disposeIconGetterUPP func(userUPP IconGetterUPP)
var _disposeIconGetterUPPErr error

// TryDisposeIconGetterUPP is like [DisposeIconGetterUPP] but returns an error
// instead of panicking if DisposeIconGetterUPP is unavailable at run time.
func TryDisposeIconGetterUPP(userUPP IconGetterUPP) error {
	if _disposeIconGetterUPP == nil {
		return symbolCallError("DisposeIconGetterUPP", "10.0", _disposeIconGetterUPPErr)
	}
	_disposeIconGetterUPP(userUPP)
	return nil
}

// DisposeIconGetterUPP.
//
// It panics if DisposeIconGetterUPP is unavailable at run time;
// use [TryDisposeIconGetterUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1461061-disposeicongetterupp
func DisposeIconGetterUPP(userUPP IconGetterUPP) {
	if callErr := TryDisposeIconGetterUPP(userUPP); callErr != nil {
		panic(callErr)
	}
}

var _disposeSpeechChannelSymbol uintptr
var _disposeSpeechChannelErr error

// TryDisposeSpeechChannel is like [DisposeSpeechChannel] but returns an error
// instead of panicking if DisposeSpeechChannel is unavailable at run time.
func TryDisposeSpeechChannel(chan_ *SpeechChannelRecord) (int16, error) {
	if _disposeSpeechChannelSymbol == 0 {
		return 0, symbolCallError("DisposeSpeechChannel", "10.0", _disposeSpeechChannelErr)
	}
	_r1 := appleffi.Call1(_disposeSpeechChannelSymbol, uintptr(unsafe.Pointer(chan_)))
	return int16(_r1), nil
}

// DisposeSpeechChannel disposes of an existing speech channel.
//
// It panics if DisposeSpeechChannel is unavailable at run time;
// use [TryDisposeSpeechChannel] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1462081-disposespeechchannel
func DisposeSpeechChannel(chan_ *SpeechChannelRecord) int16 {
	result, callErr := TryDisposeSpeechChannel(chan_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _disposeSpeechDoneUPP func(userUPP SpeechDoneUPP)
var _disposeSpeechDoneUPPErr error

// TryDisposeSpeechDoneUPP is like [DisposeSpeechDoneUPP] but returns an error
// instead of panicking if DisposeSpeechDoneUPP is unavailable at run time.
func TryDisposeSpeechDoneUPP(userUPP SpeechDoneUPP) error {
	if _disposeSpeechDoneUPP == nil {
		return symbolCallError("DisposeSpeechDoneUPP", "10.0", _disposeSpeechDoneUPPErr)
	}
	_disposeSpeechDoneUPP(userUPP)
	return nil
}

// DisposeSpeechDoneUPP disposes of a universal procedure pointer (UPP) to a speech-donecallback function.
//
// It panics if DisposeSpeechDoneUPP is unavailable at run time;
// use [TryDisposeSpeechDoneUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552237-disposespeechdoneupp
func DisposeSpeechDoneUPP(userUPP SpeechDoneUPP) {
	if callErr := TryDisposeSpeechDoneUPP(userUPP); callErr != nil {
		panic(callErr)
	}
}

var _disposeSpeechErrorUPP func(userUPP SpeechErrorUPP)
var _disposeSpeechErrorUPPErr error

// TryDisposeSpeechErrorUPP is like [DisposeSpeechErrorUPP] but returns an error
// instead of panicking if DisposeSpeechErrorUPP is unavailable at run time.
func TryDisposeSpeechErrorUPP(userUPP SpeechErrorUPP) error {
	if _disposeSpeechErrorUPP == nil {
		return symbolCallError("DisposeSpeechErrorUPP", "10.0", _disposeSpeechErrorUPPErr)
	}
	_disposeSpeechErrorUPP(userUPP)
	return nil
}

// DisposeSpeechErrorUPP disposes of a universal procedure pointer (UPP) to anerror callback function.
//
// It panics if DisposeSpeechErrorUPP is unavailable at run time;
// use [TryDisposeSpeechErrorUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552245-disposespeecherrorupp
func DisposeSpeechErrorUPP(userUPP SpeechErrorUPP) {
	if callErr := TryDisposeSpeechErrorUPP(userUPP); callErr != nil {
		panic(callErr)
	}
}

var _disposeSpeechPhonemeUPP func(userUPP SpeechPhonemeUPP)
var _disposeSpeechPhonemeUPPErr error

// TryDisposeSpeechPhonemeUPP is like [DisposeSpeechPhonemeUPP] but returns an error
// instead of panicking if DisposeSpeechPhonemeUPP is unavailable at run time.
func TryDisposeSpeechPhonemeUPP(userUPP SpeechPhonemeUPP) error {
	if _disposeSpeechPhonemeUPP == nil {
		return symbolCallError("DisposeSpeechPhonemeUPP", "10.0", _disposeSpeechPhonemeUPPErr)
	}
	_disposeSpeechPhonemeUPP(userUPP)
	return nil
}

// DisposeSpeechPhonemeUPP disposes of a universal procedure pointer (UPP) to a phonemecallback function.
//
// It panics if DisposeSpeechPhonemeUPP is unavailable at run time;
// use [TryDisposeSpeechPhonemeUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552226-disposespeechphonemeupp
func DisposeSpeechPhonemeUPP(userUPP SpeechPhonemeUPP) {
	if callErr := TryDisposeSpeechPhonemeUPP(userUPP); callErr != nil {
		panic(callErr)
	}
}

var _disposeSpeechSyncUPP func(userUPP SpeechSyncUPP)
var _disposeSpeechSyncUPPErr error

// TryDisposeSpeechSyncUPP is like [DisposeSpeechSyncUPP] but returns an error
// instead of panicking if DisposeSpeechSyncUPP is unavailable at run time.
func TryDisposeSpeechSyncUPP(userUPP SpeechSyncUPP) error {
	if _disposeSpeechSyncUPP == nil {
		return symbolCallError("DisposeSpeechSyncUPP", "10.0", _disposeSpeechSyncUPPErr)
	}
	_disposeSpeechSyncUPP(userUPP)
	return nil
}

// DisposeSpeechSyncUPP disposes of a universal procedure pointer (UPP) to a synchronizationcallback function.
//
// It panics if DisposeSpeechSyncUPP is unavailable at run time;
// use [TryDisposeSpeechSyncUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552219-disposespeechsyncupp
func DisposeSpeechSyncUPP(userUPP SpeechSyncUPP) {
	if callErr := TryDisposeSpeechSyncUPP(userUPP); callErr != nil {
		panic(callErr)
	}
}

var _disposeSpeechTextDoneUPP func(userUPP SpeechTextDoneUPP)
var _disposeSpeechTextDoneUPPErr error

// TryDisposeSpeechTextDoneUPP is like [DisposeSpeechTextDoneUPP] but returns an error
// instead of panicking if DisposeSpeechTextDoneUPP is unavailable at run time.
func TryDisposeSpeechTextDoneUPP(userUPP SpeechTextDoneUPP) error {
	if _disposeSpeechTextDoneUPP == nil {
		return symbolCallError("DisposeSpeechTextDoneUPP", "10.0", _disposeSpeechTextDoneUPPErr)
	}
	_disposeSpeechTextDoneUPP(userUPP)
	return nil
}

// DisposeSpeechTextDoneUPP disposes of a universal procedure pointer (UPP) to a text-donecallback function.
//
// It panics if DisposeSpeechTextDoneUPP is unavailable at run time;
// use [TryDisposeSpeechTextDoneUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552229-disposespeechtextdoneupp
func DisposeSpeechTextDoneUPP(userUPP SpeechTextDoneUPP) {
	if callErr := TryDisposeSpeechTextDoneUPP(userUPP); callErr != nil {
		panic(callErr)
	}
}

var _disposeSpeechWordUPP func(userUPP SpeechWordUPP)
var _disposeSpeechWordUPPErr error

// TryDisposeSpeechWordUPP is like [DisposeSpeechWordUPP] but returns an error
// instead of panicking if DisposeSpeechWordUPP is unavailable at run time.
func TryDisposeSpeechWordUPP(userUPP SpeechWordUPP) error {
	if _disposeSpeechWordUPP == nil {
		return symbolCallError("DisposeSpeechWordUPP", "10.0", _disposeSpeechWordUPPErr)
	}
	_disposeSpeechWordUPP(userUPP)
	return nil
}

// DisposeSpeechWordUPP disposes of a universal procedure pointer (UPP) to a wordcallback function.
//
// It panics if DisposeSpeechWordUPP is unavailable at run time;
// use [TryDisposeSpeechWordUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552222-disposespeechwordupp
func DisposeSpeechWordUPP(userUPP SpeechWordUPP) {
	if callErr := TryDisposeSpeechWordUPP(userUPP); callErr != nil {
		panic(callErr)
	}
}

var _exitToShellSymbol uintptr
var _exitToShellErr error

// TryExitToShell is like [ExitToShell] but returns an error
// instead of panicking if ExitToShell is unavailable at run time.
func TryExitToShell() error {
	if _exitToShellSymbol == 0 {
		return symbolCallError("ExitToShell", "10.0", _exitToShellErr)
	}
	appleffi.Call0(_exitToShellSymbol)
	return nil
}

// ExitToShell.
//
// It panics if ExitToShell is unavailable at run time;
// use [TryExitToShell] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1500985-exittoshell
func ExitToShell() {
	if callErr := TryExitToShell(); callErr != nil {
		panic(callErr)
	}
}

var _getCurrentProcessSymbol uintptr
var _getCurrentProcessErr error

// TryGetCurrentProcess is like [GetCurrentProcess] but returns an error
// instead of panicking if GetCurrentProcess is unavailable at run time.
func TryGetCurrentProcess(pPSN *ProcessSerialNumber) (int16, error) {
	if _getCurrentProcessSymbol == 0 {
		return 0, symbolCallError("GetCurrentProcess", "10.0", _getCurrentProcessErr)
	}
	_r1 := appleffi.Call1(_getCurrentProcessSymbol, uintptr(unsafe.Pointer(pPSN)))
	return int16(_r1), nil
}

// GetCurrentProcess.
//
// It panics if GetCurrentProcess is unavailable at run time;
// use [TryGetCurrentProcess] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1501115-getcurrentprocess
func GetCurrentProcess(pPSN *ProcessSerialNumber) int16 {
	result, callErr := TryGetCurrentProcess(pPSN)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _getFrontProcessSymbol uintptr
var _getFrontProcessErr error

// TryGetFrontProcess is like [GetFrontProcess] but returns an error
// instead of panicking if GetFrontProcess is unavailable at run time.
func TryGetFrontProcess(pPSN *ProcessSerialNumber) (int16, error) {
	if _getFrontProcessSymbol == 0 {
		return 0, symbolCallError("GetFrontProcess", "10.0", _getFrontProcessErr)
	}
	_r1 := appleffi.Call1(_getFrontProcessSymbol, uintptr(unsafe.Pointer(pPSN)))
	return int16(_r1), nil
}

// GetFrontProcess.
//
// It panics if GetFrontProcess is unavailable at run time;
// use [TryGetFrontProcess] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1501050-getfrontprocess
func GetFrontProcess(pPSN *ProcessSerialNumber) int16 {
	result, callErr := TryGetFrontProcess(pPSN)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _getIconFamilyData func(iconFamily unsafe.Pointer, iconType uint32, h kernel.Handle) int16
var _getIconFamilyDataErr error

// TryGetIconFamilyData is like [GetIconFamilyData] but returns an error
// instead of panicking if GetIconFamilyData is unavailable at run time.
func TryGetIconFamilyData(iconFamily unsafe.Pointer, iconType uint32, h kernel.Handle) (int16, error) {
	if _getIconFamilyData == nil {
		return 0, symbolCallError("GetIconFamilyData", "10.0", _getIconFamilyDataErr)
	}
	return _getIconFamilyData(iconFamily, iconType, h), nil
}

// GetIconFamilyData.
//
// It panics if GetIconFamilyData is unavailable at run time;
// use [TryGetIconFamilyData] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1462743-geticonfamilydata
func GetIconFamilyData(iconFamily unsafe.Pointer, iconType uint32, h kernel.Handle) int16 {
	result, callErr := TryGetIconFamilyData(iconFamily, iconType, h)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _getIconRefVariantSymbol uintptr
var _getIconRefVariantErr error

// TryGetIconRefVariant is like [GetIconRefVariant] but returns an error
// instead of panicking if GetIconRefVariant is unavailable at run time.
func TryGetIconRefVariant(inIconRef unsafe.Pointer, inVariant uint32, outTransform *IconTransformType) (unsafe.Pointer, error) {
	if _getIconRefVariantSymbol == 0 {
		return nil, symbolCallError("GetIconRefVariant", "10.0", _getIconRefVariantErr)
	}
	_r1 := appleffi.Call3(_getIconRefVariantSymbol, uintptr(inIconRef), uintptr(inVariant), uintptr(unsafe.Pointer(outTransform)))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// GetIconRefVariant.
//
// It panics if GetIconRefVariant is unavailable at run time;
// use [TryGetIconRefVariant] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1463088-geticonrefvariant
func GetIconRefVariant(inIconRef unsafe.Pointer, inVariant uint32, outTransform *IconTransformType) unsafe.Pointer {
	result, callErr := TryGetIconRefVariant(inIconRef, inVariant, outTransform)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _getIndVoiceSymbol uintptr
var _getIndVoiceErr error

// TryGetIndVoice is like [GetIndVoice] but returns an error
// instead of panicking if GetIndVoice is unavailable at run time.
func TryGetIndVoice(index int16, voice *VoiceSpec) (int16, error) {
	if _getIndVoiceSymbol == 0 {
		return 0, symbolCallError("GetIndVoice", "10.0", _getIndVoiceErr)
	}
	_r1 := appleffi.Call2(_getIndVoiceSymbol, uintptr(index), uintptr(unsafe.Pointer(voice)))
	return int16(_r1), nil
}

// GetIndVoice gets a voice specification structure for a voice bypassing an index to the [GetIndVoice] function.
//
// It panics if GetIndVoice is unavailable at run time;
// use [TryGetIndVoice] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1464595-getindvoice
func GetIndVoice(index int16, voice *VoiceSpec) int16 {
	result, callErr := TryGetIndVoice(index, voice)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _getNextProcessSymbol uintptr
var _getNextProcessErr error

// TryGetNextProcess is like [GetNextProcess] but returns an error
// instead of panicking if GetNextProcess is unavailable at run time.
func TryGetNextProcess(pPSN *ProcessSerialNumber) (int16, error) {
	if _getNextProcessSymbol == 0 {
		return 0, symbolCallError("GetNextProcess", "10.0", _getNextProcessErr)
	}
	_r1 := appleffi.Call1(_getNextProcessSymbol, uintptr(unsafe.Pointer(pPSN)))
	return int16(_r1), nil
}

// GetNextProcess.
//
// It panics if GetNextProcess is unavailable at run time;
// use [TryGetNextProcess] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1501061-getnextprocess
func GetNextProcess(pPSN *ProcessSerialNumber) int16 {
	result, callErr := TryGetNextProcess(pPSN)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _getProcessBundleLocationSymbol uintptr
var _getProcessBundleLocationErr error

// TryGetProcessBundleLocation is like [GetProcessBundleLocation] but returns an error
// instead of panicking if GetProcessBundleLocation is unavailable at run time.
func TryGetProcessBundleLocation(psn *ProcessSerialNumber, location *coreservices.FSRef) (int32, error) {
	if _getProcessBundleLocationSymbol == 0 {
		return 0, symbolCallError("GetProcessBundleLocation", "10.0", _getProcessBundleLocationErr)
	}
	_r1 := appleffi.Call2(_getProcessBundleLocationSymbol, uintptr(unsafe.Pointer(psn)), uintptr(unsafe.Pointer(location)))
	return int32(_r1), nil
}

// GetProcessBundleLocation.
//
// It panics if GetProcessBundleLocation is unavailable at run time;
// use [TryGetProcessBundleLocation] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1501092-getprocessbundlelocation
func GetProcessBundleLocation(psn *ProcessSerialNumber, location *coreservices.FSRef) int32 {
	result, callErr := TryGetProcessBundleLocation(psn, location)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _getProcessForPIDSymbol uintptr
var _getProcessForPIDErr error

// TryGetProcessForPID is like [GetProcessForPID] but returns an error
// instead of panicking if GetProcessForPID is unavailable at run time.
func TryGetProcessForPID(pid int32, psn *ProcessSerialNumber) (int32, error) {
	if _getProcessForPIDSymbol == 0 {
		return 0, symbolCallError("GetProcessForPID", "10.0", _getProcessForPIDErr)
	}
	_r1 := appleffi.Call2(_getProcessForPIDSymbol, uintptr(pid), uintptr(unsafe.Pointer(psn)))
	return int32(_r1), nil
}

// GetProcessForPID.
//
// It panics if GetProcessForPID is unavailable at run time;
// use [TryGetProcessForPID] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1501069-getprocessforpid
func GetProcessForPID(pid int32, psn *ProcessSerialNumber) int32 {
	result, callErr := TryGetProcessForPID(pid, psn)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _getProcessInformationSymbol uintptr
var _getProcessInformationErr error

// TryGetProcessInformation is like [GetProcessInformation] but returns an error
// instead of panicking if GetProcessInformation is unavailable at run time.
func TryGetProcessInformation(PSN *ProcessSerialNumber, info *ProcessInfoRec) (int16, error) {
	if _getProcessInformationSymbol == 0 {
		return 0, symbolCallError("GetProcessInformation", "10.0", _getProcessInformationErr)
	}
	_r1 := appleffi.Call2(_getProcessInformationSymbol, uintptr(unsafe.Pointer(PSN)), uintptr(unsafe.Pointer(info)))
	return int16(_r1), nil
}

// GetProcessInformation.
//
// It panics if GetProcessInformation is unavailable at run time;
// use [TryGetProcessInformation] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1501011-getprocessinformation
func GetProcessInformation(PSN *ProcessSerialNumber, info *ProcessInfoRec) int16 {
	result, callErr := TryGetProcessInformation(PSN, info)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _getProcessPIDSymbol uintptr
var _getProcessPIDErr error

// TryGetProcessPID is like [GetProcessPID] but returns an error
// instead of panicking if GetProcessPID is unavailable at run time.
func TryGetProcessPID(psn *ProcessSerialNumber, pid *int32) (int32, error) {
	if _getProcessPIDSymbol == 0 {
		return 0, symbolCallError("GetProcessPID", "10.0", _getProcessPIDErr)
	}
	_r1 := appleffi.Call2(_getProcessPIDSymbol, uintptr(unsafe.Pointer(psn)), uintptr(unsafe.Pointer(pid)))
	return int32(_r1), nil
}

// GetProcessPID.
//
// It panics if GetProcessPID is unavailable at run time;
// use [TryGetProcessPID] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1500992-getprocesspid
func GetProcessPID(psn *ProcessSerialNumber, pid *int32) int32 {
	result, callErr := TryGetProcessPID(psn, pid)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _getSpeechInfoSymbol uintptr
var _getSpeechInfoErr error

// TryGetSpeechInfo is like [GetSpeechInfo] but returns an error
// instead of panicking if GetSpeechInfo is unavailable at run time.
func TryGetSpeechInfo(chan_ *SpeechChannelRecord, selector uint32, speechInfo unsafe.Pointer) (int16, error) {
	if _getSpeechInfoSymbol == 0 {
		return 0, symbolCallError("GetSpeechInfo", "10.0", _getSpeechInfoErr)
	}
	_r1 := appleffi.Call3(_getSpeechInfoSymbol, uintptr(unsafe.Pointer(chan_)), uintptr(selector), uintptr(speechInfo))
	return int16(_r1), nil
}

// GetSpeechInfo gets information about a designated speech channel.
//
// It panics if GetSpeechInfo is unavailable at run time;
// use [TryGetSpeechInfo] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552220-getspeechinfo
func GetSpeechInfo(chan_ *SpeechChannelRecord, selector uint32, speechInfo unsafe.Pointer) int16 {
	result, callErr := TryGetSpeechInfo(chan_, selector, speechInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _getSpeechPitchSymbol uintptr
var _getSpeechPitchErr error

// TryGetSpeechPitch is like [GetSpeechPitch] but returns an error
// instead of panicking if GetSpeechPitch is unavailable at run time.
func TryGetSpeechPitch(chan_ *SpeechChannelRecord, pitch *int32) (int16, error) {
	if _getSpeechPitchSymbol == 0 {
		return 0, symbolCallError("GetSpeechPitch", "10.0", _getSpeechPitchErr)
	}
	_r1 := appleffi.Call2(_getSpeechPitchSymbol, uintptr(unsafe.Pointer(chan_)), uintptr(unsafe.Pointer(pitch)))
	return int16(_r1), nil
}

// GetSpeechPitch gets a speech channel’s current speech pitch.
//
// It panics if GetSpeechPitch is unavailable at run time;
// use [TryGetSpeechPitch] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1464774-getspeechpitch
func GetSpeechPitch(chan_ *SpeechChannelRecord, pitch *int32) int16 {
	result, callErr := TryGetSpeechPitch(chan_, pitch)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _getSpeechRateSymbol uintptr
var _getSpeechRateErr error

// TryGetSpeechRate is like [GetSpeechRate] but returns an error
// instead of panicking if GetSpeechRate is unavailable at run time.
func TryGetSpeechRate(chan_ *SpeechChannelRecord, rate *int32) (int16, error) {
	if _getSpeechRateSymbol == 0 {
		return 0, symbolCallError("GetSpeechRate", "10.0", _getSpeechRateErr)
	}
	_r1 := appleffi.Call2(_getSpeechRateSymbol, uintptr(unsafe.Pointer(chan_)), uintptr(unsafe.Pointer(rate)))
	return int16(_r1), nil
}

// GetSpeechRate gets a speech channel’s current speech rate.
//
// It panics if GetSpeechRate is unavailable at run time;
// use [TryGetSpeechRate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1460797-getspeechrate
func GetSpeechRate(chan_ *SpeechChannelRecord, rate *int32) int16 {
	result, callErr := TryGetSpeechRate(chan_, rate)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _getVoiceDescriptionSymbol uintptr
var _getVoiceDescriptionErr error

// TryGetVoiceDescription is like [GetVoiceDescription] but returns an error
// instead of panicking if GetVoiceDescription is unavailable at run time.
func TryGetVoiceDescription(voice *VoiceSpec, info *VoiceDescription, infoLength int) (int16, error) {
	if _getVoiceDescriptionSymbol == 0 {
		return 0, symbolCallError("GetVoiceDescription", "10.0", _getVoiceDescriptionErr)
	}
	_r1 := appleffi.Call3(_getVoiceDescriptionSymbol, uintptr(unsafe.Pointer(voice)), uintptr(unsafe.Pointer(info)), uintptr(infoLength))
	return int16(_r1), nil
}

// GetVoiceDescription gets a description of a voice by using the [GetVoiceDescription] function.
//
// It panics if GetVoiceDescription is unavailable at run time;
// use [TryGetVoiceDescription] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1463940-getvoicedescription
func GetVoiceDescription(voice *VoiceSpec, info *VoiceDescription, infoLength int) int16 {
	result, callErr := TryGetVoiceDescription(voice, info, infoLength)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _getVoiceInfoSymbol uintptr
var _getVoiceInfoErr error

// TryGetVoiceInfo is like [GetVoiceInfo] but returns an error
// instead of panicking if GetVoiceInfo is unavailable at run time.
func TryGetVoiceInfo(voice *VoiceSpec, selector uint32, voiceInfo unsafe.Pointer) (int16, error) {
	if _getVoiceInfoSymbol == 0 {
		return 0, symbolCallError("GetVoiceInfo", "10.0", _getVoiceInfoErr)
	}
	_r1 := appleffi.Call3(_getVoiceInfoSymbol, uintptr(unsafe.Pointer(voice)), uintptr(selector), uintptr(voiceInfo))
	return int16(_r1), nil
}

// GetVoiceInfo gets the same information about a voice that the [GetVoiceDescription] function provides,or to determine in which file and resource a voice is stored.
//
// It panics if GetVoiceInfo is unavailable at run time;
// use [TryGetVoiceInfo] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1461410-getvoiceinfo
func GetVoiceInfo(voice *VoiceSpec, selector uint32, voiceInfo unsafe.Pointer) int16 {
	result, callErr := TryGetVoiceInfo(voice, selector, voiceInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeContainsPointSymbol uintptr
var _hIShapeContainsPointErr error

// TryHIShapeContainsPoint is like [HIShapeContainsPoint] but returns an error
// instead of panicking if HIShapeContainsPoint is unavailable at run time.
func TryHIShapeContainsPoint(inShape HIShapeRef, inPoint *corefoundation.CGPoint) (bool, error) {
	if _hIShapeContainsPointSymbol == 0 {
		return false, symbolCallError("HIShapeContainsPoint", "10.2", _hIShapeContainsPointErr)
	}
	_r1 := appleffi.Call2(_hIShapeContainsPointSymbol, uintptr(inShape), uintptr(unsafe.Pointer(inPoint)))
	return byte(_r1) != 0, nil
}

// HIShapeContainsPoint.
//
// It panics if HIShapeContainsPoint is unavailable at run time;
// use [TryHIShapeContainsPoint] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1464704-hishapecontainspoint
func HIShapeContainsPoint(inShape HIShapeRef, inPoint *corefoundation.CGPoint) bool {
	result, callErr := TryHIShapeContainsPoint(inShape, inPoint)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeCreateCopySymbol uintptr
var _hIShapeCreateCopyErr error

// TryHIShapeCreateCopy is like [HIShapeCreateCopy] but returns an error
// instead of panicking if HIShapeCreateCopy is unavailable at run time.
func TryHIShapeCreateCopy(inShape HIShapeRef) (HIShapeRef, error) {
	if _hIShapeCreateCopySymbol == 0 {
		return *new(HIShapeRef), symbolCallError("HIShapeCreateCopy", "10.2", _hIShapeCreateCopyErr)
	}
	_r1 := appleffi.Call1(_hIShapeCreateCopySymbol, uintptr(inShape))
	return HIShapeRef(_r1), nil
}

// HIShapeCreateCopy.
//
// It panics if HIShapeCreateCopy is unavailable at run time;
// use [TryHIShapeCreateCopy] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1463131-hishapecreatecopy
func HIShapeCreateCopy(inShape HIShapeRef) HIShapeRef {
	result, callErr := TryHIShapeCreateCopy(inShape)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeCreateDifferenceSymbol uintptr
var _hIShapeCreateDifferenceErr error

// TryHIShapeCreateDifference is like [HIShapeCreateDifference] but returns an error
// instead of panicking if HIShapeCreateDifference is unavailable at run time.
func TryHIShapeCreateDifference(inShape1 HIShapeRef, inShape2 HIShapeRef) (HIShapeRef, error) {
	if _hIShapeCreateDifferenceSymbol == 0 {
		return *new(HIShapeRef), symbolCallError("HIShapeCreateDifference", "10.2", _hIShapeCreateDifferenceErr)
	}
	_r1 := appleffi.Call2(_hIShapeCreateDifferenceSymbol, uintptr(inShape1), uintptr(inShape2))
	return HIShapeRef(_r1), nil
}

// HIShapeCreateDifference.
//
// It panics if HIShapeCreateDifference is unavailable at run time;
// use [TryHIShapeCreateDifference] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1460901-hishapecreatedifference
func HIShapeCreateDifference(inShape1 HIShapeRef, inShape2 HIShapeRef) HIShapeRef {
	result, callErr := TryHIShapeCreateDifference(inShape1, inShape2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeCreateEmptySymbol uintptr
var _hIShapeCreateEmptyErr error

// TryHIShapeCreateEmpty is like [HIShapeCreateEmpty] but returns an error
// instead of panicking if HIShapeCreateEmpty is unavailable at run time.
func TryHIShapeCreateEmpty() (HIShapeRef, error) {
	if _hIShapeCreateEmptySymbol == 0 {
		return *new(HIShapeRef), symbolCallError("HIShapeCreateEmpty", "10.4", _hIShapeCreateEmptyErr)
	}
	_r1 := appleffi.Call0(_hIShapeCreateEmptySymbol)
	return HIShapeRef(_r1), nil
}

// HIShapeCreateEmpty.
//
// It panics if HIShapeCreateEmpty is unavailable at run time;
// use [TryHIShapeCreateEmpty] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1462651-hishapecreateempty
func HIShapeCreateEmpty() HIShapeRef {
	result, callErr := TryHIShapeCreateEmpty()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeCreateIntersectionSymbol uintptr
var _hIShapeCreateIntersectionErr error

// TryHIShapeCreateIntersection is like [HIShapeCreateIntersection] but returns an error
// instead of panicking if HIShapeCreateIntersection is unavailable at run time.
func TryHIShapeCreateIntersection(inShape1 HIShapeRef, inShape2 HIShapeRef) (HIShapeRef, error) {
	if _hIShapeCreateIntersectionSymbol == 0 {
		return *new(HIShapeRef), symbolCallError("HIShapeCreateIntersection", "10.2", _hIShapeCreateIntersectionErr)
	}
	_r1 := appleffi.Call2(_hIShapeCreateIntersectionSymbol, uintptr(inShape1), uintptr(inShape2))
	return HIShapeRef(_r1), nil
}

// HIShapeCreateIntersection.
//
// It panics if HIShapeCreateIntersection is unavailable at run time;
// use [TryHIShapeCreateIntersection] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1464400-hishapecreateintersection
func HIShapeCreateIntersection(inShape1 HIShapeRef, inShape2 HIShapeRef) HIShapeRef {
	result, callErr := TryHIShapeCreateIntersection(inShape1, inShape2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeCreateMutableSymbol uintptr
var _hIShapeCreateMutableErr error

// TryHIShapeCreateMutable is like [HIShapeCreateMutable] but returns an error
// instead of panicking if HIShapeCreateMutable is unavailable at run time.
func TryHIShapeCreateMutable() (HIMutableShapeRef, error) {
	if _hIShapeCreateMutableSymbol == 0 {
		return *new(HIMutableShapeRef), symbolCallError("HIShapeCreateMutable", "10.2", _hIShapeCreateMutableErr)
	}
	_r1 := appleffi.Call0(_hIShapeCreateMutableSymbol)
	return HIMutableShapeRef(_r1), nil
}

// HIShapeCreateMutable.
//
// It panics if HIShapeCreateMutable is unavailable at run time;
// use [TryHIShapeCreateMutable] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1459565-hishapecreatemutable
func HIShapeCreateMutable() HIMutableShapeRef {
	result, callErr := TryHIShapeCreateMutable()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeCreateMutableCopySymbol uintptr
var _hIShapeCreateMutableCopyErr error

// TryHIShapeCreateMutableCopy is like [HIShapeCreateMutableCopy] but returns an error
// instead of panicking if HIShapeCreateMutableCopy is unavailable at run time.
func TryHIShapeCreateMutableCopy(inOrig HIShapeRef) (HIMutableShapeRef, error) {
	if _hIShapeCreateMutableCopySymbol == 0 {
		return *new(HIMutableShapeRef), symbolCallError("HIShapeCreateMutableCopy", "10.2", _hIShapeCreateMutableCopyErr)
	}
	_r1 := appleffi.Call1(_hIShapeCreateMutableCopySymbol, uintptr(inOrig))
	return HIMutableShapeRef(_r1), nil
}

// HIShapeCreateMutableCopy.
//
// It panics if HIShapeCreateMutableCopy is unavailable at run time;
// use [TryHIShapeCreateMutableCopy] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1463298-hishapecreatemutablecopy
func HIShapeCreateMutableCopy(inOrig HIShapeRef) HIMutableShapeRef {
	result, callErr := TryHIShapeCreateMutableCopy(inOrig)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeCreateMutableWithRectSymbol uintptr
var _hIShapeCreateMutableWithRectErr error

// TryHIShapeCreateMutableWithRect is like [HIShapeCreateMutableWithRect] but returns an error
// instead of panicking if HIShapeCreateMutableWithRect is unavailable at run time.
func TryHIShapeCreateMutableWithRect(inRect *corefoundation.CGRect) (HIMutableShapeRef, error) {
	if _hIShapeCreateMutableWithRectSymbol == 0 {
		return *new(HIMutableShapeRef), symbolCallError("HIShapeCreateMutableWithRect", "10.5", _hIShapeCreateMutableWithRectErr)
	}
	_r1 := appleffi.Call1(_hIShapeCreateMutableWithRectSymbol, uintptr(unsafe.Pointer(inRect)))
	return HIMutableShapeRef(_r1), nil
}

// HIShapeCreateMutableWithRect.
//
// It panics if HIShapeCreateMutableWithRect is unavailable at run time;
// use [TryHIShapeCreateMutableWithRect] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1459532-hishapecreatemutablewithrect
func HIShapeCreateMutableWithRect(inRect *corefoundation.CGRect) HIMutableShapeRef {
	result, callErr := TryHIShapeCreateMutableWithRect(inRect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeCreateUnionSymbol uintptr
var _hIShapeCreateUnionErr error

// TryHIShapeCreateUnion is like [HIShapeCreateUnion] but returns an error
// instead of panicking if HIShapeCreateUnion is unavailable at run time.
func TryHIShapeCreateUnion(inShape1 HIShapeRef, inShape2 HIShapeRef) (HIShapeRef, error) {
	if _hIShapeCreateUnionSymbol == 0 {
		return *new(HIShapeRef), symbolCallError("HIShapeCreateUnion", "10.2", _hIShapeCreateUnionErr)
	}
	_r1 := appleffi.Call2(_hIShapeCreateUnionSymbol, uintptr(inShape1), uintptr(inShape2))
	return HIShapeRef(_r1), nil
}

// HIShapeCreateUnion.
//
// It panics if HIShapeCreateUnion is unavailable at run time;
// use [TryHIShapeCreateUnion] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1460112-hishapecreateunion
func HIShapeCreateUnion(inShape1 HIShapeRef, inShape2 HIShapeRef) HIShapeRef {
	result, callErr := TryHIShapeCreateUnion(inShape1, inShape2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeCreateWithQDRgnSymbol uintptr
var _hIShapeCreateWithQDRgnErr error

// TryHIShapeCreateWithQDRgn is like [HIShapeCreateWithQDRgn] but returns an error
// instead of panicking if HIShapeCreateWithQDRgn is unavailable at run time.
func TryHIShapeCreateWithQDRgn(inRgn unsafe.Pointer) (HIShapeRef, error) {
	if _hIShapeCreateWithQDRgnSymbol == 0 {
		return *new(HIShapeRef), symbolCallError("HIShapeCreateWithQDRgn", "10.2", _hIShapeCreateWithQDRgnErr)
	}
	_r1 := appleffi.Call1(_hIShapeCreateWithQDRgnSymbol, uintptr(inRgn))
	return HIShapeRef(_r1), nil
}

// HIShapeCreateWithQDRgn.
//
// It panics if HIShapeCreateWithQDRgn is unavailable at run time;
// use [TryHIShapeCreateWithQDRgn] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1464296-hishapecreatewithqdrgn
func HIShapeCreateWithQDRgn(inRgn unsafe.Pointer) HIShapeRef {
	result, callErr := TryHIShapeCreateWithQDRgn(inRgn)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeCreateWithRectSymbol uintptr
var _hIShapeCreateWithRectErr error

// TryHIShapeCreateWithRect is like [HIShapeCreateWithRect] but returns an error
// instead of panicking if HIShapeCreateWithRect is unavailable at run time.
func TryHIShapeCreateWithRect(inRect *corefoundation.CGRect) (HIShapeRef, error) {
	if _hIShapeCreateWithRectSymbol == 0 {
		return *new(HIShapeRef), symbolCallError("HIShapeCreateWithRect", "10.2", _hIShapeCreateWithRectErr)
	}
	_r1 := appleffi.Call1(_hIShapeCreateWithRectSymbol, uintptr(unsafe.Pointer(inRect)))
	return HIShapeRef(_r1), nil
}

// HIShapeCreateWithRect.
//
// It panics if HIShapeCreateWithRect is unavailable at run time;
// use [TryHIShapeCreateWithRect] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1460650-hishapecreatewithrect
func HIShapeCreateWithRect(inRect *corefoundation.CGRect) HIShapeRef {
	result, callErr := TryHIShapeCreateWithRect(inRect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeCreateXorSymbol uintptr
var _hIShapeCreateXorErr error

// TryHIShapeCreateXor is like [HIShapeCreateXor] but returns an error
// instead of panicking if HIShapeCreateXor is unavailable at run time.
func TryHIShapeCreateXor(inShape1 HIShapeRef, inShape2 HIShapeRef) (HIShapeRef, error) {
	if _hIShapeCreateXorSymbol == 0 {
		return *new(HIShapeRef), symbolCallError("HIShapeCreateXor", "10.5", _hIShapeCreateXorErr)
	}
	_r1 := appleffi.Call2(_hIShapeCreateXorSymbol, uintptr(inShape1), uintptr(inShape2))
	return HIShapeRef(_r1), nil
}

// HIShapeCreateXor.
//
// It panics if HIShapeCreateXor is unavailable at run time;
// use [TryHIShapeCreateXor] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1459148-hishapecreatexor
func HIShapeCreateXor(inShape1 HIShapeRef, inShape2 HIShapeRef) HIShapeRef {
	result, callErr := TryHIShapeCreateXor(inShape1, inShape2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeDifferenceSymbol uintptr
var _hIShapeDifferenceErr error

// TryHIShapeDifference is like [HIShapeDifference] but returns an error
// instead of panicking if HIShapeDifference is unavailable at run time.
func TryHIShapeDifference(inShape1 HIShapeRef, inShape2 HIShapeRef, outResult HIMutableShapeRef) (int32, error) {
	if _hIShapeDifferenceSymbol == 0 {
		return 0, symbolCallError("HIShapeDifference", "10.2", _hIShapeDifferenceErr)
	}
	_r1 := appleffi.Call3(_hIShapeDifferenceSymbol, uintptr(inShape1), uintptr(inShape2), uintptr(outResult))
	return int32(_r1), nil
}

// HIShapeDifference.
//
// It panics if HIShapeDifference is unavailable at run time;
// use [TryHIShapeDifference] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1458876-hishapedifference
func HIShapeDifference(inShape1 HIShapeRef, inShape2 HIShapeRef, outResult HIMutableShapeRef) int32 {
	result, callErr := TryHIShapeDifference(inShape1, inShape2, outResult)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeEnumerate func(inShape HIShapeRef, inOptions uint32, inProc unsafe.Pointer, inRefcon unsafe.Pointer) int32
var _hIShapeEnumerateErr error

// TryHIShapeEnumerate is like [HIShapeEnumerate] but returns an error
// instead of panicking if HIShapeEnumerate is unavailable at run time.
func TryHIShapeEnumerate(inShape HIShapeRef, inOptions uint32, inProc HIShapeEnumerateProcPtr, inRefcon unsafe.Pointer) (int32, error) {
	if _hIShapeEnumerate == nil {
		return 0, symbolCallError("HIShapeEnumerate", "10.5", _hIShapeEnumerateErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 int32, blockArg1 HIShapeRef, blockArg2 unsafe.Pointer, blockArg3 unsafe.Pointer) int32 {
		return inProc(blockArg0, blockArg1, blockArg2, blockArg3)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _hIShapeEnumerate(inShape, inOptions, _block0, inRefcon), nil
}

// HIShapeEnumerate.
//
// It panics if HIShapeEnumerate is unavailable at run time;
// use [TryHIShapeEnumerate] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1459161-hishapeenumerate
func HIShapeEnumerate(inShape HIShapeRef, inOptions uint32, inProc HIShapeEnumerateProcPtr, inRefcon unsafe.Pointer) int32 {
	result, callErr := TryHIShapeEnumerate(inShape, inOptions, inProc, inRefcon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeGetAsQDRgnSymbol uintptr
var _hIShapeGetAsQDRgnErr error

// TryHIShapeGetAsQDRgn is like [HIShapeGetAsQDRgn] but returns an error
// instead of panicking if HIShapeGetAsQDRgn is unavailable at run time.
func TryHIShapeGetAsQDRgn(inShape HIShapeRef, outRgn unsafe.Pointer) (int32, error) {
	if _hIShapeGetAsQDRgnSymbol == 0 {
		return 0, symbolCallError("HIShapeGetAsQDRgn", "10.2", _hIShapeGetAsQDRgnErr)
	}
	_r1 := appleffi.Call2(_hIShapeGetAsQDRgnSymbol, uintptr(inShape), uintptr(outRgn))
	return int32(_r1), nil
}

// HIShapeGetAsQDRgn.
//
// It panics if HIShapeGetAsQDRgn is unavailable at run time;
// use [TryHIShapeGetAsQDRgn] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1464369-hishapegetasqdrgn
func HIShapeGetAsQDRgn(inShape HIShapeRef, outRgn unsafe.Pointer) int32 {
	result, callErr := TryHIShapeGetAsQDRgn(inShape, outRgn)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeGetBoundsSymbol uintptr
var _hIShapeGetBoundsErr error

// TryHIShapeGetBounds is like [HIShapeGetBounds] but returns an error
// instead of panicking if HIShapeGetBounds is unavailable at run time.
func TryHIShapeGetBounds(inShape HIShapeRef, outRect *corefoundation.CGRect) (*corefoundation.CGRect, error) {
	if _hIShapeGetBoundsSymbol == 0 {
		return nil, symbolCallError("HIShapeGetBounds", "10.2", _hIShapeGetBoundsErr)
	}
	_r1 := appleffi.Call2(_hIShapeGetBoundsSymbol, uintptr(inShape), uintptr(unsafe.Pointer(outRect)))
	return *(*(*corefoundation.CGRect))(unsafe.Pointer(&_r1)), nil
}

// HIShapeGetBounds.
//
// It panics if HIShapeGetBounds is unavailable at run time;
// use [TryHIShapeGetBounds] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1460255-hishapegetbounds
func HIShapeGetBounds(inShape HIShapeRef, outRect *corefoundation.CGRect) *corefoundation.CGRect {
	result, callErr := TryHIShapeGetBounds(inShape, outRect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeGetTypeIDSymbol uintptr
var _hIShapeGetTypeIDErr error

// TryHIShapeGetTypeID is like [HIShapeGetTypeID] but returns an error
// instead of panicking if HIShapeGetTypeID is unavailable at run time.
func TryHIShapeGetTypeID() (uint, error) {
	if _hIShapeGetTypeIDSymbol == 0 {
		return 0, symbolCallError("HIShapeGetTypeID", "10.2", _hIShapeGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_hIShapeGetTypeIDSymbol)
	return uint(_r1), nil
}

// HIShapeGetTypeID.
//
// It panics if HIShapeGetTypeID is unavailable at run time;
// use [TryHIShapeGetTypeID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1463371-hishapegettypeid
func HIShapeGetTypeID() uint {
	result, callErr := TryHIShapeGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeInsetSymbol uintptr
var _hIShapeInsetErr error

// TryHIShapeInset is like [HIShapeInset] but returns an error
// instead of panicking if HIShapeInset is unavailable at run time.
func TryHIShapeInset(inShape HIMutableShapeRef, inDX float64, inDY float64) (int32, error) {
	if _hIShapeInsetSymbol == 0 {
		return 0, symbolCallError("HIShapeInset", "10.5", _hIShapeInsetErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(inShape)
	_args[1] = uintptr(math.Float64bits(inDX))
	_args[2] = uintptr(math.Float64bits(inDY))
	_r1, _, _ := appleffi.Call(_hIShapeInsetSymbol, 3, &_args, 0x6)
	return int32(_r1), nil
}

// HIShapeInset.
//
// It panics if HIShapeInset is unavailable at run time;
// use [TryHIShapeInset] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1463337-hishapeinset
func HIShapeInset(inShape HIMutableShapeRef, inDX float64, inDY float64) int32 {
	result, callErr := TryHIShapeInset(inShape, inDX, inDY)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeIntersectSymbol uintptr
var _hIShapeIntersectErr error

// TryHIShapeIntersect is like [HIShapeIntersect] but returns an error
// instead of panicking if HIShapeIntersect is unavailable at run time.
func TryHIShapeIntersect(inShape1 HIShapeRef, inShape2 HIShapeRef, outResult HIMutableShapeRef) (int32, error) {
	if _hIShapeIntersectSymbol == 0 {
		return 0, symbolCallError("HIShapeIntersect", "10.2", _hIShapeIntersectErr)
	}
	_r1 := appleffi.Call3(_hIShapeIntersectSymbol, uintptr(inShape1), uintptr(inShape2), uintptr(outResult))
	return int32(_r1), nil
}

// HIShapeIntersect.
//
// It panics if HIShapeIntersect is unavailable at run time;
// use [TryHIShapeIntersect] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1462645-hishapeintersect
func HIShapeIntersect(inShape1 HIShapeRef, inShape2 HIShapeRef, outResult HIMutableShapeRef) int32 {
	result, callErr := TryHIShapeIntersect(inShape1, inShape2, outResult)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeIntersectsRectSymbol uintptr
var _hIShapeIntersectsRectErr error

// TryHIShapeIntersectsRect is like [HIShapeIntersectsRect] but returns an error
// instead of panicking if HIShapeIntersectsRect is unavailable at run time.
func TryHIShapeIntersectsRect(inShape HIShapeRef, inRect *corefoundation.CGRect) (bool, error) {
	if _hIShapeIntersectsRectSymbol == 0 {
		return false, symbolCallError("HIShapeIntersectsRect", "10.4", _hIShapeIntersectsRectErr)
	}
	_r1 := appleffi.Call2(_hIShapeIntersectsRectSymbol, uintptr(inShape), uintptr(unsafe.Pointer(inRect)))
	return byte(_r1) != 0, nil
}

// HIShapeIntersectsRect.
//
// It panics if HIShapeIntersectsRect is unavailable at run time;
// use [TryHIShapeIntersectsRect] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1459614-hishapeintersectsrect
func HIShapeIntersectsRect(inShape HIShapeRef, inRect *corefoundation.CGRect) bool {
	result, callErr := TryHIShapeIntersectsRect(inShape, inRect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeIsEmptySymbol uintptr
var _hIShapeIsEmptyErr error

// TryHIShapeIsEmpty is like [HIShapeIsEmpty] but returns an error
// instead of panicking if HIShapeIsEmpty is unavailable at run time.
func TryHIShapeIsEmpty(inShape HIShapeRef) (bool, error) {
	if _hIShapeIsEmptySymbol == 0 {
		return false, symbolCallError("HIShapeIsEmpty", "10.2", _hIShapeIsEmptyErr)
	}
	_r1 := appleffi.Call1(_hIShapeIsEmptySymbol, uintptr(inShape))
	return byte(_r1) != 0, nil
}

// HIShapeIsEmpty.
//
// It panics if HIShapeIsEmpty is unavailable at run time;
// use [TryHIShapeIsEmpty] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1461878-hishapeisempty
func HIShapeIsEmpty(inShape HIShapeRef) bool {
	result, callErr := TryHIShapeIsEmpty(inShape)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeIsRectangularSymbol uintptr
var _hIShapeIsRectangularErr error

// TryHIShapeIsRectangular is like [HIShapeIsRectangular] but returns an error
// instead of panicking if HIShapeIsRectangular is unavailable at run time.
func TryHIShapeIsRectangular(inShape HIShapeRef) (bool, error) {
	if _hIShapeIsRectangularSymbol == 0 {
		return false, symbolCallError("HIShapeIsRectangular", "10.2", _hIShapeIsRectangularErr)
	}
	_r1 := appleffi.Call1(_hIShapeIsRectangularSymbol, uintptr(inShape))
	return byte(_r1) != 0, nil
}

// HIShapeIsRectangular.
//
// It panics if HIShapeIsRectangular is unavailable at run time;
// use [TryHIShapeIsRectangular] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1461292-hishapeisrectangular
func HIShapeIsRectangular(inShape HIShapeRef) bool {
	result, callErr := TryHIShapeIsRectangular(inShape)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeOffsetSymbol uintptr
var _hIShapeOffsetErr error

// TryHIShapeOffset is like [HIShapeOffset] but returns an error
// instead of panicking if HIShapeOffset is unavailable at run time.
func TryHIShapeOffset(inShape HIMutableShapeRef, inDX float64, inDY float64) (int32, error) {
	if _hIShapeOffsetSymbol == 0 {
		return 0, symbolCallError("HIShapeOffset", "10.2", _hIShapeOffsetErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(inShape)
	_args[1] = uintptr(math.Float64bits(inDX))
	_args[2] = uintptr(math.Float64bits(inDY))
	_r1, _, _ := appleffi.Call(_hIShapeOffsetSymbol, 3, &_args, 0x6)
	return int32(_r1), nil
}

// HIShapeOffset.
//
// It panics if HIShapeOffset is unavailable at run time;
// use [TryHIShapeOffset] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1461775-hishapeoffset
func HIShapeOffset(inShape HIMutableShapeRef, inDX float64, inDY float64) int32 {
	result, callErr := TryHIShapeOffset(inShape, inDX, inDY)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeReplacePathInCGContextSymbol uintptr
var _hIShapeReplacePathInCGContextErr error

// TryHIShapeReplacePathInCGContext is like [HIShapeReplacePathInCGContext] but returns an error
// instead of panicking if HIShapeReplacePathInCGContext is unavailable at run time.
func TryHIShapeReplacePathInCGContext(inShape HIShapeRef, inContext coregraphics.CGContextRef) (int32, error) {
	if _hIShapeReplacePathInCGContextSymbol == 0 {
		return 0, symbolCallError("HIShapeReplacePathInCGContext", "10.2", _hIShapeReplacePathInCGContextErr)
	}
	_r1 := appleffi.Call2(_hIShapeReplacePathInCGContextSymbol, uintptr(inShape), uintptr(inContext))
	return int32(_r1), nil
}

// HIShapeReplacePathInCGContext.
//
// It panics if HIShapeReplacePathInCGContext is unavailable at run time;
// use [TryHIShapeReplacePathInCGContext] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1460747-hishapereplacepathincgcontext
func HIShapeReplacePathInCGContext(inShape HIShapeRef, inContext coregraphics.CGContextRef) int32 {
	result, callErr := TryHIShapeReplacePathInCGContext(inShape, inContext)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeSetEmptySymbol uintptr
var _hIShapeSetEmptyErr error

// TryHIShapeSetEmpty is like [HIShapeSetEmpty] but returns an error
// instead of panicking if HIShapeSetEmpty is unavailable at run time.
func TryHIShapeSetEmpty(inShape HIMutableShapeRef) (int32, error) {
	if _hIShapeSetEmptySymbol == 0 {
		return 0, symbolCallError("HIShapeSetEmpty", "10.2", _hIShapeSetEmptyErr)
	}
	_r1 := appleffi.Call1(_hIShapeSetEmptySymbol, uintptr(inShape))
	return int32(_r1), nil
}

// HIShapeSetEmpty.
//
// It panics if HIShapeSetEmpty is unavailable at run time;
// use [TryHIShapeSetEmpty] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1461259-hishapesetempty
func HIShapeSetEmpty(inShape HIMutableShapeRef) int32 {
	result, callErr := TryHIShapeSetEmpty(inShape)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeSetWithShapeSymbol uintptr
var _hIShapeSetWithShapeErr error

// TryHIShapeSetWithShape is like [HIShapeSetWithShape] but returns an error
// instead of panicking if HIShapeSetWithShape is unavailable at run time.
func TryHIShapeSetWithShape(inDestShape HIMutableShapeRef, inSrcShape HIShapeRef) (int32, error) {
	if _hIShapeSetWithShapeSymbol == 0 {
		return 0, symbolCallError("HIShapeSetWithShape", "10.5", _hIShapeSetWithShapeErr)
	}
	_r1 := appleffi.Call2(_hIShapeSetWithShapeSymbol, uintptr(inDestShape), uintptr(inSrcShape))
	return int32(_r1), nil
}

// HIShapeSetWithShape.
//
// It panics if HIShapeSetWithShape is unavailable at run time;
// use [TryHIShapeSetWithShape] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1462473-hishapesetwithshape
func HIShapeSetWithShape(inDestShape HIMutableShapeRef, inSrcShape HIShapeRef) int32 {
	result, callErr := TryHIShapeSetWithShape(inDestShape, inSrcShape)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeUnionSymbol uintptr
var _hIShapeUnionErr error

// TryHIShapeUnion is like [HIShapeUnion] but returns an error
// instead of panicking if HIShapeUnion is unavailable at run time.
func TryHIShapeUnion(inShape1 HIShapeRef, inShape2 HIShapeRef, outResult HIMutableShapeRef) (int32, error) {
	if _hIShapeUnionSymbol == 0 {
		return 0, symbolCallError("HIShapeUnion", "10.2", _hIShapeUnionErr)
	}
	_r1 := appleffi.Call3(_hIShapeUnionSymbol, uintptr(inShape1), uintptr(inShape2), uintptr(outResult))
	return int32(_r1), nil
}

// HIShapeUnion.
//
// It panics if HIShapeUnion is unavailable at run time;
// use [TryHIShapeUnion] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1459542-hishapeunion
func HIShapeUnion(inShape1 HIShapeRef, inShape2 HIShapeRef, outResult HIMutableShapeRef) int32 {
	result, callErr := TryHIShapeUnion(inShape1, inShape2, outResult)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeUnionWithRectSymbol uintptr
var _hIShapeUnionWithRectErr error

// TryHIShapeUnionWithRect is like [HIShapeUnionWithRect] but returns an error
// instead of panicking if HIShapeUnionWithRect is unavailable at run time.
func TryHIShapeUnionWithRect(inShape HIMutableShapeRef, inRect *corefoundation.CGRect) (int32, error) {
	if _hIShapeUnionWithRectSymbol == 0 {
		return 0, symbolCallError("HIShapeUnionWithRect", "10.5", _hIShapeUnionWithRectErr)
	}
	_r1 := appleffi.Call2(_hIShapeUnionWithRectSymbol, uintptr(inShape), uintptr(unsafe.Pointer(inRect)))
	return int32(_r1), nil
}

// HIShapeUnionWithRect.
//
// It panics if HIShapeUnionWithRect is unavailable at run time;
// use [TryHIShapeUnionWithRect] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1462757-hishapeunionwithrect
func HIShapeUnionWithRect(inShape HIMutableShapeRef, inRect *corefoundation.CGRect) int32 {
	result, callErr := TryHIShapeUnionWithRect(inShape, inRect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hIShapeXorSymbol uintptr
var _hIShapeXorErr error

// TryHIShapeXor is like [HIShapeXor] but returns an error
// instead of panicking if HIShapeXor is unavailable at run time.
func TryHIShapeXor(inShape1 HIShapeRef, inShape2 HIShapeRef, outResult HIMutableShapeRef) (int32, error) {
	if _hIShapeXorSymbol == 0 {
		return 0, symbolCallError("HIShapeXor", "10.5", _hIShapeXorErr)
	}
	_r1 := appleffi.Call3(_hIShapeXorSymbol, uintptr(inShape1), uintptr(inShape2), uintptr(outResult))
	return int32(_r1), nil
}

// HIShapeXor.
//
// It panics if HIShapeXor is unavailable at run time;
// use [TryHIShapeXor] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1461294-hishapexor
func HIShapeXor(inShape1 HIShapeRef, inShape2 HIShapeRef, outResult HIMutableShapeRef) int32 {
	result, callErr := TryHIShapeXor(inShape1, inShape2, outResult)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCAddMapEntry func(inst ICInstance, entries kernel.Handle, entry *ICMapEntry) int32
var _iCAddMapEntryErr error

// TryICAddMapEntry is like [ICAddMapEntry] but returns an error
// instead of panicking if ICAddMapEntry is unavailable at run time.
func TryICAddMapEntry(inst ICInstance, entries kernel.Handle, entry *ICMapEntry) (int32, error) {
	if _iCAddMapEntry == nil {
		return 0, symbolCallError("ICAddMapEntry", "10.0", _iCAddMapEntryErr)
	}
	return _iCAddMapEntry(inst, entries, entry), nil
}

// ICAddMapEntry.
//
// It panics if ICAddMapEntry is unavailable at run time;
// use [TryICAddMapEntry] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578495-icaddmapentry
func ICAddMapEntry(inst ICInstance, entries kernel.Handle, entry *ICMapEntry) int32 {
	result, callErr := TryICAddMapEntry(inst, entries, entry)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCAddProfile func(inst ICInstance, prototypeID ICProfileID, newID *ICProfileID) int32
var _iCAddProfileErr error

// TryICAddProfile is like [ICAddProfile] but returns an error
// instead of panicking if ICAddProfile is unavailable at run time.
func TryICAddProfile(inst ICInstance, prototypeID ICProfileID, newID *ICProfileID) (int32, error) {
	if _iCAddProfile == nil {
		return 0, symbolCallError("ICAddProfile", "10.0", _iCAddProfileErr)
	}
	return _iCAddProfile(inst, prototypeID, newID), nil
}

// ICAddProfile.
//
// It panics if ICAddProfile is unavailable at run time;
// use [TryICAddProfile] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578498-icaddprofile
func ICAddProfile(inst ICInstance, prototypeID ICProfileID, newID *ICProfileID) int32 {
	result, callErr := TryICAddProfile(inst, prototypeID, newID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCBegin func(inst ICInstance, perm ICPerm) int32
var _iCBeginErr error

// TryICBegin is like [ICBegin] but returns an error
// instead of panicking if ICBegin is unavailable at run time.
func TryICBegin(inst ICInstance, perm ICPerm) (int32, error) {
	if _iCBegin == nil {
		return 0, symbolCallError("ICBegin", "10.0", _iCBeginErr)
	}
	return _iCBegin(inst, perm), nil
}

// ICBegin.
//
// It panics if ICBegin is unavailable at run time;
// use [TryICBegin] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578517-icbegin
func ICBegin(inst ICInstance, perm ICPerm) int32 {
	result, callErr := TryICBegin(inst, perm)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCCountMapEntries func(inst ICInstance, entries kernel.Handle, count *int) int32
var _iCCountMapEntriesErr error

// TryICCountMapEntries is like [ICCountMapEntries] but returns an error
// instead of panicking if ICCountMapEntries is unavailable at run time.
func TryICCountMapEntries(inst ICInstance, entries kernel.Handle, count *int) (int32, error) {
	if _iCCountMapEntries == nil {
		return 0, symbolCallError("ICCountMapEntries", "10.0", _iCCountMapEntriesErr)
	}
	return _iCCountMapEntries(inst, entries, count), nil
}

// ICCountMapEntries.
//
// It panics if ICCountMapEntries is unavailable at run time;
// use [TryICCountMapEntries] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578509-iccountmapentries
func ICCountMapEntries(inst ICInstance, entries kernel.Handle, count *int) int32 {
	result, callErr := TryICCountMapEntries(inst, entries, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCCountPref func(inst ICInstance, count *int) int32
var _iCCountPrefErr error

// TryICCountPref is like [ICCountPref] but returns an error
// instead of panicking if ICCountPref is unavailable at run time.
func TryICCountPref(inst ICInstance, count *int) (int32, error) {
	if _iCCountPref == nil {
		return 0, symbolCallError("ICCountPref", "10.0", _iCCountPrefErr)
	}
	return _iCCountPref(inst, count), nil
}

// ICCountPref.
//
// It panics if ICCountPref is unavailable at run time;
// use [TryICCountPref] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578542-iccountpref
func ICCountPref(inst ICInstance, count *int) int32 {
	result, callErr := TryICCountPref(inst, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCCountProfiles func(inst ICInstance, count *int) int32
var _iCCountProfilesErr error

// TryICCountProfiles is like [ICCountProfiles] but returns an error
// instead of panicking if ICCountProfiles is unavailable at run time.
func TryICCountProfiles(inst ICInstance, count *int) (int32, error) {
	if _iCCountProfiles == nil {
		return 0, symbolCallError("ICCountProfiles", "10.0", _iCCountProfilesErr)
	}
	return _iCCountProfiles(inst, count), nil
}

// ICCountProfiles.
//
// It panics if ICCountProfiles is unavailable at run time;
// use [TryICCountProfiles] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578494-iccountprofiles
func ICCountProfiles(inst ICInstance, count *int) int32 {
	result, callErr := TryICCountProfiles(inst, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCCreateGURLEvent func(inst ICInstance, helperCreator uint32, urlH kernel.Handle, theEvent *coreservices.AppleEvent) int32
var _iCCreateGURLEventErr error

// TryICCreateGURLEvent is like [ICCreateGURLEvent] but returns an error
// instead of panicking if ICCreateGURLEvent is unavailable at run time.
func TryICCreateGURLEvent(inst ICInstance, helperCreator uint32, urlH kernel.Handle, theEvent *coreservices.AppleEvent) (int32, error) {
	if _iCCreateGURLEvent == nil {
		return 0, symbolCallError("ICCreateGURLEvent", "10.0", _iCCreateGURLEventErr)
	}
	return _iCCreateGURLEvent(inst, helperCreator, urlH, theEvent), nil
}

// ICCreateGURLEvent.
//
// It panics if ICCreateGURLEvent is unavailable at run time;
// use [TryICCreateGURLEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578532-iccreategurlevent
func ICCreateGURLEvent(inst ICInstance, helperCreator uint32, urlH kernel.Handle, theEvent *coreservices.AppleEvent) int32 {
	result, callErr := TryICCreateGURLEvent(inst, helperCreator, urlH, theEvent)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCDeleteMapEntry func(inst ICInstance, entries kernel.Handle, pos int) int32
var _iCDeleteMapEntryErr error

// TryICDeleteMapEntry is like [ICDeleteMapEntry] but returns an error
// instead of panicking if ICDeleteMapEntry is unavailable at run time.
func TryICDeleteMapEntry(inst ICInstance, entries kernel.Handle, pos int) (int32, error) {
	if _iCDeleteMapEntry == nil {
		return 0, symbolCallError("ICDeleteMapEntry", "10.0", _iCDeleteMapEntryErr)
	}
	return _iCDeleteMapEntry(inst, entries, pos), nil
}

// ICDeleteMapEntry.
//
// It panics if ICDeleteMapEntry is unavailable at run time;
// use [TryICDeleteMapEntry] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578488-icdeletemapentry
func ICDeleteMapEntry(inst ICInstance, entries kernel.Handle, pos int) int32 {
	result, callErr := TryICDeleteMapEntry(inst, entries, pos)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCDeletePref func(inst ICInstance, key unsafe.Pointer) int32
var _iCDeletePrefErr error

// TryICDeletePref is like [ICDeletePref] but returns an error
// instead of panicking if ICDeletePref is unavailable at run time.
func TryICDeletePref(inst ICInstance, key unsafe.Pointer) (int32, error) {
	if _iCDeletePref == nil {
		return 0, symbolCallError("ICDeletePref", "10.0", _iCDeletePrefErr)
	}
	return _iCDeletePref(inst, key), nil
}

// ICDeletePref.
//
// It panics if ICDeletePref is unavailable at run time;
// use [TryICDeletePref] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578534-icdeletepref
func ICDeletePref(inst ICInstance, key unsafe.Pointer) int32 {
	result, callErr := TryICDeletePref(inst, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCDeleteProfile func(inst ICInstance, thisID ICProfileID) int32
var _iCDeleteProfileErr error

// TryICDeleteProfile is like [ICDeleteProfile] but returns an error
// instead of panicking if ICDeleteProfile is unavailable at run time.
func TryICDeleteProfile(inst ICInstance, thisID ICProfileID) (int32, error) {
	if _iCDeleteProfile == nil {
		return 0, symbolCallError("ICDeleteProfile", "10.0", _iCDeleteProfileErr)
	}
	return _iCDeleteProfile(inst, thisID), nil
}

// ICDeleteProfile.
//
// It panics if ICDeleteProfile is unavailable at run time;
// use [TryICDeleteProfile] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578483-icdeleteprofile
func ICDeleteProfile(inst ICInstance, thisID ICProfileID) int32 {
	result, callErr := TryICDeleteProfile(inst, thisID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCEditPreferences func(inst ICInstance, key unsafe.Pointer) int32
var _iCEditPreferencesErr error

// TryICEditPreferences is like [ICEditPreferences] but returns an error
// instead of panicking if ICEditPreferences is unavailable at run time.
func TryICEditPreferences(inst ICInstance, key unsafe.Pointer) (int32, error) {
	if _iCEditPreferences == nil {
		return 0, symbolCallError("ICEditPreferences", "10.0", _iCEditPreferencesErr)
	}
	return _iCEditPreferences(inst, key), nil
}

// ICEditPreferences.
//
// It panics if ICEditPreferences is unavailable at run time;
// use [TryICEditPreferences] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578512-iceditpreferences
func ICEditPreferences(inst ICInstance, key unsafe.Pointer) int32 {
	result, callErr := TryICEditPreferences(inst, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCEnd func(inst ICInstance) int32
var _iCEndErr error

// TryICEnd is like [ICEnd] but returns an error
// instead of panicking if ICEnd is unavailable at run time.
func TryICEnd(inst ICInstance) (int32, error) {
	if _iCEnd == nil {
		return 0, symbolCallError("ICEnd", "10.0", _iCEndErr)
	}
	return _iCEnd(inst), nil
}

// ICEnd.
//
// It panics if ICEnd is unavailable at run time;
// use [TryICEnd] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578544-icend
func ICEnd(inst ICInstance) int32 {
	result, callErr := TryICEnd(inst)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCFindPrefHandle func(inst ICInstance, key unsafe.Pointer, attr *ICAttr, prefh kernel.Handle) int32
var _iCFindPrefHandleErr error

// TryICFindPrefHandle is like [ICFindPrefHandle] but returns an error
// instead of panicking if ICFindPrefHandle is unavailable at run time.
func TryICFindPrefHandle(inst ICInstance, key unsafe.Pointer, attr *ICAttr, prefh kernel.Handle) (int32, error) {
	if _iCFindPrefHandle == nil {
		return 0, symbolCallError("ICFindPrefHandle", "10.0", _iCFindPrefHandleErr)
	}
	return _iCFindPrefHandle(inst, key, attr, prefh), nil
}

// ICFindPrefHandle.
//
// It panics if ICFindPrefHandle is unavailable at run time;
// use [TryICFindPrefHandle] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578526-icfindprefhandle
func ICFindPrefHandle(inst ICInstance, key unsafe.Pointer, attr *ICAttr, prefh kernel.Handle) int32 {
	result, callErr := TryICFindPrefHandle(inst, key, attr, prefh)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCGetConfigName func(inst ICInstance, longname bool, name unsafe.Pointer) int32
var _iCGetConfigNameErr error

// TryICGetConfigName is like [ICGetConfigName] but returns an error
// instead of panicking if ICGetConfigName is unavailable at run time.
func TryICGetConfigName(inst ICInstance, longname bool, name unsafe.Pointer) (int32, error) {
	if _iCGetConfigName == nil {
		return 0, symbolCallError("ICGetConfigName", "10.0", _iCGetConfigNameErr)
	}
	return _iCGetConfigName(inst, longname, name), nil
}

// ICGetConfigName.
//
// It panics if ICGetConfigName is unavailable at run time;
// use [TryICGetConfigName] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578511-icgetconfigname
func ICGetConfigName(inst ICInstance, longname bool, name unsafe.Pointer) int32 {
	result, callErr := TryICGetConfigName(inst, longname, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCGetCurrentProfile func(inst ICInstance, currentID *ICProfileID) int32
var _iCGetCurrentProfileErr error

// TryICGetCurrentProfile is like [ICGetCurrentProfile] but returns an error
// instead of panicking if ICGetCurrentProfile is unavailable at run time.
func TryICGetCurrentProfile(inst ICInstance, currentID *ICProfileID) (int32, error) {
	if _iCGetCurrentProfile == nil {
		return 0, symbolCallError("ICGetCurrentProfile", "10.0", _iCGetCurrentProfileErr)
	}
	return _iCGetCurrentProfile(inst, currentID), nil
}

// ICGetCurrentProfile.
//
// It panics if ICGetCurrentProfile is unavailable at run time;
// use [TryICGetCurrentProfile] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578505-icgetcurrentprofile
func ICGetCurrentProfile(inst ICInstance, currentID *ICProfileID) int32 {
	result, callErr := TryICGetCurrentProfile(inst, currentID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCGetDefaultPref func(inst ICInstance, key unsafe.Pointer, prefH kernel.Handle) int32
var _iCGetDefaultPrefErr error

// TryICGetDefaultPref is like [ICGetDefaultPref] but returns an error
// instead of panicking if ICGetDefaultPref is unavailable at run time.
func TryICGetDefaultPref(inst ICInstance, key unsafe.Pointer, prefH kernel.Handle) (int32, error) {
	if _iCGetDefaultPref == nil {
		return 0, symbolCallError("ICGetDefaultPref", "10.0", _iCGetDefaultPrefErr)
	}
	return _iCGetDefaultPref(inst, key, prefH), nil
}

// ICGetDefaultPref.
//
// It panics if ICGetDefaultPref is unavailable at run time;
// use [TryICGetDefaultPref] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578528-icgetdefaultpref
func ICGetDefaultPref(inst ICInstance, key unsafe.Pointer, prefH kernel.Handle) int32 {
	result, callErr := TryICGetDefaultPref(inst, key, prefH)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCGetIndMapEntry func(inst ICInstance, entries kernel.Handle, index int, pos *int, entry *ICMapEntry) int32
var _iCGetIndMapEntryErr error

// TryICGetIndMapEntry is like [ICGetIndMapEntry] but returns an error
// instead of panicking if ICGetIndMapEntry is unavailable at run time.
func TryICGetIndMapEntry(inst ICInstance, entries kernel.Handle, index int, pos *int, entry *ICMapEntry) (int32, error) {
	if _iCGetIndMapEntry == nil {
		return 0, symbolCallError("ICGetIndMapEntry", "10.0", _iCGetIndMapEntryErr)
	}
	return _iCGetIndMapEntry(inst, entries, index, pos, entry), nil
}

// ICGetIndMapEntry.
//
// It panics if ICGetIndMapEntry is unavailable at run time;
// use [TryICGetIndMapEntry] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578493-icgetindmapentry
func ICGetIndMapEntry(inst ICInstance, entries kernel.Handle, index int, pos *int, entry *ICMapEntry) int32 {
	result, callErr := TryICGetIndMapEntry(inst, entries, index, pos, entry)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCGetIndPref func(inst ICInstance, index int, key unsafe.Pointer) int32
var _iCGetIndPrefErr error

// TryICGetIndPref is like [ICGetIndPref] but returns an error
// instead of panicking if ICGetIndPref is unavailable at run time.
func TryICGetIndPref(inst ICInstance, index int, key unsafe.Pointer) (int32, error) {
	if _iCGetIndPref == nil {
		return 0, symbolCallError("ICGetIndPref", "10.0", _iCGetIndPrefErr)
	}
	return _iCGetIndPref(inst, index, key), nil
}

// ICGetIndPref.
//
// It panics if ICGetIndPref is unavailable at run time;
// use [TryICGetIndPref] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578503-icgetindpref
func ICGetIndPref(inst ICInstance, index int, key unsafe.Pointer) int32 {
	result, callErr := TryICGetIndPref(inst, index, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCGetIndProfile func(inst ICInstance, index int, thisID *ICProfileID) int32
var _iCGetIndProfileErr error

// TryICGetIndProfile is like [ICGetIndProfile] but returns an error
// instead of panicking if ICGetIndProfile is unavailable at run time.
func TryICGetIndProfile(inst ICInstance, index int, thisID *ICProfileID) (int32, error) {
	if _iCGetIndProfile == nil {
		return 0, symbolCallError("ICGetIndProfile", "10.0", _iCGetIndProfileErr)
	}
	return _iCGetIndProfile(inst, index, thisID), nil
}

// ICGetIndProfile.
//
// It panics if ICGetIndProfile is unavailable at run time;
// use [TryICGetIndProfile] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578519-icgetindprofile
func ICGetIndProfile(inst ICInstance, index int, thisID *ICProfileID) int32 {
	result, callErr := TryICGetIndProfile(inst, index, thisID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCGetMapEntry func(inst ICInstance, entries kernel.Handle, pos int, entry *ICMapEntry) int32
var _iCGetMapEntryErr error

// TryICGetMapEntry is like [ICGetMapEntry] but returns an error
// instead of panicking if ICGetMapEntry is unavailable at run time.
func TryICGetMapEntry(inst ICInstance, entries kernel.Handle, pos int, entry *ICMapEntry) (int32, error) {
	if _iCGetMapEntry == nil {
		return 0, symbolCallError("ICGetMapEntry", "10.0", _iCGetMapEntryErr)
	}
	return _iCGetMapEntry(inst, entries, pos, entry), nil
}

// ICGetMapEntry.
//
// It panics if ICGetMapEntry is unavailable at run time;
// use [TryICGetMapEntry] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578510-icgetmapentry
func ICGetMapEntry(inst ICInstance, entries kernel.Handle, pos int, entry *ICMapEntry) int32 {
	result, callErr := TryICGetMapEntry(inst, entries, pos, entry)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCGetPerm func(inst ICInstance, perm *ICPerm) int32
var _iCGetPermErr error

// TryICGetPerm is like [ICGetPerm] but returns an error
// instead of panicking if ICGetPerm is unavailable at run time.
func TryICGetPerm(inst ICInstance, perm *ICPerm) (int32, error) {
	if _iCGetPerm == nil {
		return 0, symbolCallError("ICGetPerm", "10.0", _iCGetPermErr)
	}
	return _iCGetPerm(inst, perm), nil
}

// ICGetPerm.
//
// It panics if ICGetPerm is unavailable at run time;
// use [TryICGetPerm] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578492-icgetperm
func ICGetPerm(inst ICInstance, perm *ICPerm) int32 {
	result, callErr := TryICGetPerm(inst, perm)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCGetPref func(inst ICInstance, key unsafe.Pointer, attr *ICAttr, buf unsafe.Pointer, size *int) int32
var _iCGetPrefErr error

// TryICGetPref is like [ICGetPref] but returns an error
// instead of panicking if ICGetPref is unavailable at run time.
func TryICGetPref(inst ICInstance, key unsafe.Pointer, attr *ICAttr, buf unsafe.Pointer, size *int) (int32, error) {
	if _iCGetPref == nil {
		return 0, symbolCallError("ICGetPref", "10.0", _iCGetPrefErr)
	}
	return _iCGetPref(inst, key, attr, buf, size), nil
}

// ICGetPref.
//
// It panics if ICGetPref is unavailable at run time;
// use [TryICGetPref] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578522-icgetpref
func ICGetPref(inst ICInstance, key unsafe.Pointer, attr *ICAttr, buf unsafe.Pointer, size *int) int32 {
	result, callErr := TryICGetPref(inst, key, attr, buf, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCGetPrefHandle func(inst ICInstance, key unsafe.Pointer, attr *ICAttr, prefh *kernel.Handle) int32
var _iCGetPrefHandleErr error

// TryICGetPrefHandle is like [ICGetPrefHandle] but returns an error
// instead of panicking if ICGetPrefHandle is unavailable at run time.
func TryICGetPrefHandle(inst ICInstance, key unsafe.Pointer, attr *ICAttr, prefh *kernel.Handle) (int32, error) {
	if _iCGetPrefHandle == nil {
		return 0, symbolCallError("ICGetPrefHandle", "10.0", _iCGetPrefHandleErr)
	}
	return _iCGetPrefHandle(inst, key, attr, prefh), nil
}

// ICGetPrefHandle.
//
// It panics if ICGetPrefHandle is unavailable at run time;
// use [TryICGetPrefHandle] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578489-icgetprefhandle
func ICGetPrefHandle(inst ICInstance, key unsafe.Pointer, attr *ICAttr, prefh *kernel.Handle) int32 {
	result, callErr := TryICGetPrefHandle(inst, key, attr, prefh)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCGetProfileName func(inst ICInstance, thisID ICProfileID, name unsafe.Pointer) int32
var _iCGetProfileNameErr error

// TryICGetProfileName is like [ICGetProfileName] but returns an error
// instead of panicking if ICGetProfileName is unavailable at run time.
func TryICGetProfileName(inst ICInstance, thisID ICProfileID, name unsafe.Pointer) (int32, error) {
	if _iCGetProfileName == nil {
		return 0, symbolCallError("ICGetProfileName", "10.0", _iCGetProfileNameErr)
	}
	return _iCGetProfileName(inst, thisID, name), nil
}

// ICGetProfileName.
//
// It panics if ICGetProfileName is unavailable at run time;
// use [TryICGetProfileName] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578523-icgetprofilename
func ICGetProfileName(inst ICInstance, thisID ICProfileID, name unsafe.Pointer) int32 {
	result, callErr := TryICGetProfileName(inst, thisID, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCGetSeed func(inst ICInstance, seed *int) int32
var _iCGetSeedErr error

// TryICGetSeed is like [ICGetSeed] but returns an error
// instead of panicking if ICGetSeed is unavailable at run time.
func TryICGetSeed(inst ICInstance, seed *int) (int32, error) {
	if _iCGetSeed == nil {
		return 0, symbolCallError("ICGetSeed", "10.0", _iCGetSeedErr)
	}
	return _iCGetSeed(inst, seed), nil
}

// ICGetSeed.
//
// It panics if ICGetSeed is unavailable at run time;
// use [TryICGetSeed] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578514-icgetseed
func ICGetSeed(inst ICInstance, seed *int) int32 {
	result, callErr := TryICGetSeed(inst, seed)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCGetVersion func(inst ICInstance, whichVersion int, version *uint32) int32
var _iCGetVersionErr error

// TryICGetVersion is like [ICGetVersion] but returns an error
// instead of panicking if ICGetVersion is unavailable at run time.
func TryICGetVersion(inst ICInstance, whichVersion int, version *uint32) (int32, error) {
	if _iCGetVersion == nil {
		return 0, symbolCallError("ICGetVersion", "10.0", _iCGetVersionErr)
	}
	return _iCGetVersion(inst, whichVersion, version), nil
}

// ICGetVersion.
//
// It panics if ICGetVersion is unavailable at run time;
// use [TryICGetVersion] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578536-icgetversion
func ICGetVersion(inst ICInstance, whichVersion int, version *uint32) int32 {
	result, callErr := TryICGetVersion(inst, whichVersion, version)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCLaunchURL func(inst ICInstance, hint unsafe.Pointer, data unsafe.Pointer, len_ int, selStart *int, selEnd *int) int32
var _iCLaunchURLErr error

// TryICLaunchURL is like [ICLaunchURL] but returns an error
// instead of panicking if ICLaunchURL is unavailable at run time.
func TryICLaunchURL(inst ICInstance, hint unsafe.Pointer, data unsafe.Pointer, len_ int, selStart *int, selEnd *int) (int32, error) {
	if _iCLaunchURL == nil {
		return 0, symbolCallError("ICLaunchURL", "10.0", _iCLaunchURLErr)
	}
	return _iCLaunchURL(inst, hint, data, len_, selStart, selEnd), nil
}

// ICLaunchURL.
//
// It panics if ICLaunchURL is unavailable at run time;
// use [TryICLaunchURL] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578504-iclaunchurl
func ICLaunchURL(inst ICInstance, hint unsafe.Pointer, data unsafe.Pointer, len_ int, selStart *int, selEnd *int) int32 {
	result, callErr := TryICLaunchURL(inst, hint, data, len_, selStart, selEnd)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCMapEntriesFilename func(inst ICInstance, entries kernel.Handle, filename unsafe.Pointer, entry *ICMapEntry) int32
var _iCMapEntriesFilenameErr error

// TryICMapEntriesFilename is like [ICMapEntriesFilename] but returns an error
// instead of panicking if ICMapEntriesFilename is unavailable at run time.
func TryICMapEntriesFilename(inst ICInstance, entries kernel.Handle, filename unsafe.Pointer, entry *ICMapEntry) (int32, error) {
	if _iCMapEntriesFilename == nil {
		return 0, symbolCallError("ICMapEntriesFilename", "10.0", _iCMapEntriesFilenameErr)
	}
	return _iCMapEntriesFilename(inst, entries, filename, entry), nil
}

// ICMapEntriesFilename.
//
// It panics if ICMapEntriesFilename is unavailable at run time;
// use [TryICMapEntriesFilename] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578539-icmapentriesfilename
func ICMapEntriesFilename(inst ICInstance, entries kernel.Handle, filename unsafe.Pointer, entry *ICMapEntry) int32 {
	result, callErr := TryICMapEntriesFilename(inst, entries, filename, entry)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCMapEntriesTypeCreator func(inst ICInstance, entries kernel.Handle, fType uint32, fCreator uint32, filename unsafe.Pointer, entry *ICMapEntry) int32
var _iCMapEntriesTypeCreatorErr error

// TryICMapEntriesTypeCreator is like [ICMapEntriesTypeCreator] but returns an error
// instead of panicking if ICMapEntriesTypeCreator is unavailable at run time.
func TryICMapEntriesTypeCreator(inst ICInstance, entries kernel.Handle, fType uint32, fCreator uint32, filename unsafe.Pointer, entry *ICMapEntry) (int32, error) {
	if _iCMapEntriesTypeCreator == nil {
		return 0, symbolCallError("ICMapEntriesTypeCreator", "10.0", _iCMapEntriesTypeCreatorErr)
	}
	return _iCMapEntriesTypeCreator(inst, entries, fType, fCreator, filename, entry), nil
}

// ICMapEntriesTypeCreator.
//
// It panics if ICMapEntriesTypeCreator is unavailable at run time;
// use [TryICMapEntriesTypeCreator] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578486-icmapentriestypecreator
func ICMapEntriesTypeCreator(inst ICInstance, entries kernel.Handle, fType uint32, fCreator uint32, filename unsafe.Pointer, entry *ICMapEntry) int32 {
	result, callErr := TryICMapEntriesTypeCreator(inst, entries, fType, fCreator, filename, entry)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCMapFilename func(inst ICInstance, filename unsafe.Pointer, entry *ICMapEntry) int32
var _iCMapFilenameErr error

// TryICMapFilename is like [ICMapFilename] but returns an error
// instead of panicking if ICMapFilename is unavailable at run time.
func TryICMapFilename(inst ICInstance, filename unsafe.Pointer, entry *ICMapEntry) (int32, error) {
	if _iCMapFilename == nil {
		return 0, symbolCallError("ICMapFilename", "10.0", _iCMapFilenameErr)
	}
	return _iCMapFilename(inst, filename, entry), nil
}

// ICMapFilename.
//
// It panics if ICMapFilename is unavailable at run time;
// use [TryICMapFilename] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578490-icmapfilename
func ICMapFilename(inst ICInstance, filename unsafe.Pointer, entry *ICMapEntry) int32 {
	result, callErr := TryICMapFilename(inst, filename, entry)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCMapTypeCreator func(inst ICInstance, fType uint32, fCreator uint32, filename unsafe.Pointer, entry *ICMapEntry) int32
var _iCMapTypeCreatorErr error

// TryICMapTypeCreator is like [ICMapTypeCreator] but returns an error
// instead of panicking if ICMapTypeCreator is unavailable at run time.
func TryICMapTypeCreator(inst ICInstance, fType uint32, fCreator uint32, filename unsafe.Pointer, entry *ICMapEntry) (int32, error) {
	if _iCMapTypeCreator == nil {
		return 0, symbolCallError("ICMapTypeCreator", "10.0", _iCMapTypeCreatorErr)
	}
	return _iCMapTypeCreator(inst, fType, fCreator, filename, entry), nil
}

// ICMapTypeCreator.
//
// It panics if ICMapTypeCreator is unavailable at run time;
// use [TryICMapTypeCreator] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578520-icmaptypecreator
func ICMapTypeCreator(inst ICInstance, fType uint32, fCreator uint32, filename unsafe.Pointer, entry *ICMapEntry) int32 {
	result, callErr := TryICMapTypeCreator(inst, fType, fCreator, filename, entry)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCParseURL func(inst ICInstance, hint unsafe.Pointer, data unsafe.Pointer, len_ int, selStart *int, selEnd *int, url kernel.Handle) int32
var _iCParseURLErr error

// TryICParseURL is like [ICParseURL] but returns an error
// instead of panicking if ICParseURL is unavailable at run time.
func TryICParseURL(inst ICInstance, hint unsafe.Pointer, data unsafe.Pointer, len_ int, selStart *int, selEnd *int, url kernel.Handle) (int32, error) {
	if _iCParseURL == nil {
		return 0, symbolCallError("ICParseURL", "10.0", _iCParseURLErr)
	}
	return _iCParseURL(inst, hint, data, len_, selStart, selEnd, url), nil
}

// ICParseURL.
//
// It panics if ICParseURL is unavailable at run time;
// use [TryICParseURL] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578515-icparseurl
func ICParseURL(inst ICInstance, hint unsafe.Pointer, data unsafe.Pointer, len_ int, selStart *int, selEnd *int, url kernel.Handle) int32 {
	result, callErr := TryICParseURL(inst, hint, data, len_, selStart, selEnd, url)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCSendGURLEvent func(inst ICInstance, theEvent *coreservices.AppleEvent) int32
var _iCSendGURLEventErr error

// TryICSendGURLEvent is like [ICSendGURLEvent] but returns an error
// instead of panicking if ICSendGURLEvent is unavailable at run time.
func TryICSendGURLEvent(inst ICInstance, theEvent *coreservices.AppleEvent) (int32, error) {
	if _iCSendGURLEvent == nil {
		return 0, symbolCallError("ICSendGURLEvent", "10.0", _iCSendGURLEventErr)
	}
	return _iCSendGURLEvent(inst, theEvent), nil
}

// ICSendGURLEvent.
//
// It panics if ICSendGURLEvent is unavailable at run time;
// use [TryICSendGURLEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578487-icsendgurlevent
func ICSendGURLEvent(inst ICInstance, theEvent *coreservices.AppleEvent) int32 {
	result, callErr := TryICSendGURLEvent(inst, theEvent)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCSetCurrentProfile func(inst ICInstance, newID ICProfileID) int32
var _iCSetCurrentProfileErr error

// TryICSetCurrentProfile is like [ICSetCurrentProfile] but returns an error
// instead of panicking if ICSetCurrentProfile is unavailable at run time.
func TryICSetCurrentProfile(inst ICInstance, newID ICProfileID) (int32, error) {
	if _iCSetCurrentProfile == nil {
		return 0, symbolCallError("ICSetCurrentProfile", "10.0", _iCSetCurrentProfileErr)
	}
	return _iCSetCurrentProfile(inst, newID), nil
}

// ICSetCurrentProfile.
//
// It panics if ICSetCurrentProfile is unavailable at run time;
// use [TryICSetCurrentProfile] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578485-icsetcurrentprofile
func ICSetCurrentProfile(inst ICInstance, newID ICProfileID) int32 {
	result, callErr := TryICSetCurrentProfile(inst, newID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCSetMapEntry func(inst ICInstance, entries kernel.Handle, pos int, entry *ICMapEntry) int32
var _iCSetMapEntryErr error

// TryICSetMapEntry is like [ICSetMapEntry] but returns an error
// instead of panicking if ICSetMapEntry is unavailable at run time.
func TryICSetMapEntry(inst ICInstance, entries kernel.Handle, pos int, entry *ICMapEntry) (int32, error) {
	if _iCSetMapEntry == nil {
		return 0, symbolCallError("ICSetMapEntry", "10.0", _iCSetMapEntryErr)
	}
	return _iCSetMapEntry(inst, entries, pos, entry), nil
}

// ICSetMapEntry.
//
// It panics if ICSetMapEntry is unavailable at run time;
// use [TryICSetMapEntry] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578540-icsetmapentry
func ICSetMapEntry(inst ICInstance, entries kernel.Handle, pos int, entry *ICMapEntry) int32 {
	result, callErr := TryICSetMapEntry(inst, entries, pos, entry)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCSetPref func(inst ICInstance, key unsafe.Pointer, attr ICAttr, buf unsafe.Pointer, size int) int32
var _iCSetPrefErr error

// TryICSetPref is like [ICSetPref] but returns an error
// instead of panicking if ICSetPref is unavailable at run time.
func TryICSetPref(inst ICInstance, key unsafe.Pointer, attr ICAttr, buf unsafe.Pointer, size int) (int32, error) {
	if _iCSetPref == nil {
		return 0, symbolCallError("ICSetPref", "10.0", _iCSetPrefErr)
	}
	return _iCSetPref(inst, key, attr, buf, size), nil
}

// ICSetPref.
//
// It panics if ICSetPref is unavailable at run time;
// use [TryICSetPref] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578533-icsetpref
func ICSetPref(inst ICInstance, key unsafe.Pointer, attr ICAttr, buf unsafe.Pointer, size int) int32 {
	result, callErr := TryICSetPref(inst, key, attr, buf, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCSetPrefHandle func(inst ICInstance, key unsafe.Pointer, attr ICAttr, prefh kernel.Handle) int32
var _iCSetPrefHandleErr error

// TryICSetPrefHandle is like [ICSetPrefHandle] but returns an error
// instead of panicking if ICSetPrefHandle is unavailable at run time.
func TryICSetPrefHandle(inst ICInstance, key unsafe.Pointer, attr ICAttr, prefh kernel.Handle) (int32, error) {
	if _iCSetPrefHandle == nil {
		return 0, symbolCallError("ICSetPrefHandle", "10.0", _iCSetPrefHandleErr)
	}
	return _iCSetPrefHandle(inst, key, attr, prefh), nil
}

// ICSetPrefHandle.
//
// It panics if ICSetPrefHandle is unavailable at run time;
// use [TryICSetPrefHandle] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578545-icsetprefhandle
func ICSetPrefHandle(inst ICInstance, key unsafe.Pointer, attr ICAttr, prefh kernel.Handle) int32 {
	result, callErr := TryICSetPrefHandle(inst, key, attr, prefh)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCSetProfileName func(inst ICInstance, thisID ICProfileID, name unsafe.Pointer) int32
var _iCSetProfileNameErr error

// TryICSetProfileName is like [ICSetProfileName] but returns an error
// instead of panicking if ICSetProfileName is unavailable at run time.
func TryICSetProfileName(inst ICInstance, thisID ICProfileID, name unsafe.Pointer) (int32, error) {
	if _iCSetProfileName == nil {
		return 0, symbolCallError("ICSetProfileName", "10.0", _iCSetProfileNameErr)
	}
	return _iCSetProfileName(inst, thisID, name), nil
}

// ICSetProfileName.
//
// It panics if ICSetProfileName is unavailable at run time;
// use [TryICSetProfileName] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578501-icsetprofilename
func ICSetProfileName(inst ICInstance, thisID ICProfileID, name unsafe.Pointer) int32 {
	result, callErr := TryICSetProfileName(inst, thisID, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCStartSymbol uintptr
var _iCStartErr error

// TryICStart is like [ICStart] but returns an error
// instead of panicking if ICStart is unavailable at run time.
func TryICStart(inst *ICInstance, signature uint32) (int32, error) {
	if _iCStartSymbol == 0 {
		return 0, symbolCallError("ICStart", "10.0", _iCStartErr)
	}
	_r1 := appleffi.Call2(_iCStartSymbol, uintptr(unsafe.Pointer(inst)), uintptr(signature))
	return int32(_r1), nil
}

// ICStart.
//
// It panics if ICStart is unavailable at run time;
// use [TryICStart] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578513-icstart
func ICStart(inst *ICInstance, signature uint32) int32 {
	result, callErr := TryICStart(inst, signature)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iCStop func(inst ICInstance) int32
var _iCStopErr error

// TryICStop is like [ICStop] but returns an error
// instead of panicking if ICStop is unavailable at run time.
func TryICStop(inst ICInstance) (int32, error) {
	if _iCStop == nil {
		return 0, symbolCallError("ICStop", "10.0", _iCStopErr)
	}
	return _iCStop(inst), nil
}

// ICStop.
//
// It panics if ICStop is unavailable at run time;
// use [TryICStop] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/applicationservices/1578518-icstop
func ICStop(inst ICInstance) int32 {
	result, callErr := TryICStop(inst)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iconRefContainsCGPointSymbol uintptr
var _iconRefContainsCGPointErr error

// TryIconRefContainsCGPoint is like [IconRefContainsCGPoint] but returns an error
// instead of panicking if IconRefContainsCGPoint is unavailable at run time.
func TryIconRefContainsCGPoint(testPt *corefoundation.CGPoint, iconRect *corefoundation.CGRect, align IconAlignmentType, iconServicesUsageFlags uint32, theIconRef unsafe.Pointer) (bool, error) {
	if _iconRefContainsCGPointSymbol == 0 {
		return false, symbolCallError("IconRefContainsCGPoint", "10.5", _iconRefContainsCGPointErr)
	}
	_r1 := appleffi.Call5(_iconRefContainsCGPointSymbol, uintptr(unsafe.Pointer(testPt)), uintptr(unsafe.Pointer(iconRect)), uintptr(align), uintptr(iconServicesUsageFlags), uintptr(theIconRef))
	return byte(_r1) != 0, nil
}

// IconRefContainsCGPoint.
//
// It panics if IconRefContainsCGPoint is unavailable at run time;
// use [TryIconRefContainsCGPoint] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1461049-iconrefcontainscgpoint
func IconRefContainsCGPoint(testPt *corefoundation.CGPoint, iconRect *corefoundation.CGRect, align IconAlignmentType, iconServicesUsageFlags uint32, theIconRef unsafe.Pointer) bool {
	result, callErr := TryIconRefContainsCGPoint(testPt, iconRect, align, iconServicesUsageFlags, theIconRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iconRefIntersectsCGRectSymbol uintptr
var _iconRefIntersectsCGRectErr error

// TryIconRefIntersectsCGRect is like [IconRefIntersectsCGRect] but returns an error
// instead of panicking if IconRefIntersectsCGRect is unavailable at run time.
func TryIconRefIntersectsCGRect(testRect *corefoundation.CGRect, iconRect *corefoundation.CGRect, align IconAlignmentType, iconServicesUsageFlags uint32, theIconRef unsafe.Pointer) (bool, error) {
	if _iconRefIntersectsCGRectSymbol == 0 {
		return false, symbolCallError("IconRefIntersectsCGRect", "10.5", _iconRefIntersectsCGRectErr)
	}
	_r1 := appleffi.Call5(_iconRefIntersectsCGRectSymbol, uintptr(unsafe.Pointer(testRect)), uintptr(unsafe.Pointer(iconRect)), uintptr(align), uintptr(iconServicesUsageFlags), uintptr(theIconRef))
	return byte(_r1) != 0, nil
}

// IconRefIntersectsCGRect.
//
// It panics if IconRefIntersectsCGRect is unavailable at run time;
// use [TryIconRefIntersectsCGRect] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1462553-iconrefintersectscgrect
func IconRefIntersectsCGRect(testRect *corefoundation.CGRect, iconRect *corefoundation.CGRect, align IconAlignmentType, iconServicesUsageFlags uint32, theIconRef unsafe.Pointer) bool {
	result, callErr := TryIconRefIntersectsCGRect(testRect, iconRect, align, iconServicesUsageFlags, theIconRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iconRefToHIShapeSymbol uintptr
var _iconRefToHIShapeErr error

// TryIconRefToHIShape is like [IconRefToHIShape] but returns an error
// instead of panicking if IconRefToHIShape is unavailable at run time.
func TryIconRefToHIShape(iconRect *corefoundation.CGRect, align IconAlignmentType, iconServicesUsageFlags uint32, theIconRef unsafe.Pointer) (HIShapeRef, error) {
	if _iconRefToHIShapeSymbol == 0 {
		return *new(HIShapeRef), symbolCallError("IconRefToHIShape", "10.5", _iconRefToHIShapeErr)
	}
	_r1 := appleffi.Call4(_iconRefToHIShapeSymbol, uintptr(unsafe.Pointer(iconRect)), uintptr(align), uintptr(iconServicesUsageFlags), uintptr(theIconRef))
	return HIShapeRef(_r1), nil
}

// IconRefToHIShape.
//
// It panics if IconRefToHIShape is unavailable at run time;
// use [TryIconRefToHIShape] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1464005-iconreftohishape
func IconRefToHIShape(iconRect *corefoundation.CGRect, align IconAlignmentType, iconServicesUsageFlags uint32, theIconRef unsafe.Pointer) HIShapeRef {
	result, callErr := TryIconRefToHIShape(iconRect, align, iconServicesUsageFlags, theIconRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iconRefToIconFamilySymbol uintptr
var _iconRefToIconFamilyErr error

// TryIconRefToIconFamily is like [IconRefToIconFamily] but returns an error
// instead of panicking if IconRefToIconFamily is unavailable at run time.
func TryIconRefToIconFamily(theIconRef unsafe.Pointer, whichIcons IconSelectorValue, iconFamily *coreservices.IconFamilyHandle) (int16, error) {
	if _iconRefToIconFamilySymbol == 0 {
		return 0, symbolCallError("IconRefToIconFamily", "10.0", _iconRefToIconFamilyErr)
	}
	_r1 := appleffi.Call3(_iconRefToIconFamilySymbol, uintptr(theIconRef), uintptr(whichIcons), uintptr(unsafe.Pointer(iconFamily)))
	return int16(_r1), nil
}

// IconRefToIconFamily.
//
// It panics if IconRefToIconFamily is unavailable at run time;
// use [TryIconRefToIconFamily] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1459977-iconreftoiconfamily
func IconRefToIconFamily(theIconRef unsafe.Pointer, whichIcons IconSelectorValue, iconFamily *coreservices.IconFamilyHandle) int16 {
	result, callErr := TryIconRefToIconFamily(theIconRef, whichIcons, iconFamily)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _invokeIconActionUPP func(theType uint32, theIcon *kernel.Handle, yourDataPtr unsafe.Pointer, userUPP IconActionUPP) int16
var _invokeIconActionUPPErr error

// TryInvokeIconActionUPP is like [InvokeIconActionUPP] but returns an error
// instead of panicking if InvokeIconActionUPP is unavailable at run time.
func TryInvokeIconActionUPP(theType uint32, theIcon *kernel.Handle, yourDataPtr unsafe.Pointer, userUPP IconActionUPP) (int16, error) {
	if _invokeIconActionUPP == nil {
		return 0, symbolCallError("InvokeIconActionUPP", "10.0", _invokeIconActionUPPErr)
	}
	return _invokeIconActionUPP(theType, theIcon, yourDataPtr, userUPP), nil
}

// InvokeIconActionUPP.
//
// It panics if InvokeIconActionUPP is unavailable at run time;
// use [TryInvokeIconActionUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1464116-invokeiconactionupp
func InvokeIconActionUPP(theType uint32, theIcon *kernel.Handle, yourDataPtr unsafe.Pointer, userUPP IconActionUPP) int16 {
	result, callErr := TryInvokeIconActionUPP(theType, theIcon, yourDataPtr, userUPP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _invokeIconGetterUPP func(theType uint32, yourDataPtr unsafe.Pointer, userUPP IconGetterUPP) kernel.Handle
var _invokeIconGetterUPPErr error

// TryInvokeIconGetterUPP is like [InvokeIconGetterUPP] but returns an error
// instead of panicking if InvokeIconGetterUPP is unavailable at run time.
func TryInvokeIconGetterUPP(theType uint32, yourDataPtr unsafe.Pointer, userUPP IconGetterUPP) (kernel.Handle, error) {
	if _invokeIconGetterUPP == nil {
		return *new(kernel.Handle), symbolCallError("InvokeIconGetterUPP", "10.0", _invokeIconGetterUPPErr)
	}
	return _invokeIconGetterUPP(theType, yourDataPtr, userUPP), nil
}

// InvokeIconGetterUPP.
//
// It panics if InvokeIconGetterUPP is unavailable at run time;
// use [TryInvokeIconGetterUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1460976-invokeicongetterupp
func InvokeIconGetterUPP(theType uint32, yourDataPtr unsafe.Pointer, userUPP IconGetterUPP) kernel.Handle {
	result, callErr := TryInvokeIconGetterUPP(theType, yourDataPtr, userUPP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _invokeSpeechDoneUPP func(chan_ *SpeechChannelRecord, refCon uintptr, userUPP SpeechDoneUPP)
var _invokeSpeechDoneUPPErr error

// TryInvokeSpeechDoneUPP is like [InvokeSpeechDoneUPP] but returns an error
// instead of panicking if InvokeSpeechDoneUPP is unavailable at run time.
func TryInvokeSpeechDoneUPP(chan_ *SpeechChannelRecord, refCon uintptr, userUPP SpeechDoneUPP) error {
	if _invokeSpeechDoneUPP == nil {
		return symbolCallError("InvokeSpeechDoneUPP", "10.0", _invokeSpeechDoneUPPErr)
	}
	_invokeSpeechDoneUPP(chan_, refCon, userUPP)
	return nil
}

// InvokeSpeechDoneUPP invokes your speech-done callback function.
//
// It panics if InvokeSpeechDoneUPP is unavailable at run time;
// use [TryInvokeSpeechDoneUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552215-invokespeechdoneupp
func InvokeSpeechDoneUPP(chan_ *SpeechChannelRecord, refCon uintptr, userUPP SpeechDoneUPP) {
	if callErr := TryInvokeSpeechDoneUPP(chan_, refCon, userUPP); callErr != nil {
		panic(callErr)
	}
}

var _invokeSpeechErrorUPP func(chan_ *SpeechChannelRecord, refCon uintptr, theError int16, bytePos int, userUPP SpeechErrorUPP)
var _invokeSpeechErrorUPPErr error

// TryInvokeSpeechErrorUPP is like [InvokeSpeechErrorUPP] but returns an error
// instead of panicking if InvokeSpeechErrorUPP is unavailable at run time.
func TryInvokeSpeechErrorUPP(chan_ *SpeechChannelRecord, refCon uintptr, theError int16, bytePos int, userUPP SpeechErrorUPP) error {
	if _invokeSpeechErrorUPP == nil {
		return symbolCallError("InvokeSpeechErrorUPP", "10.0", _invokeSpeechErrorUPPErr)
	}
	_invokeSpeechErrorUPP(chan_, refCon, theError, bytePos, userUPP)
	return nil
}

// InvokeSpeechErrorUPP invokes your error callback function.
//
// It panics if InvokeSpeechErrorUPP is unavailable at run time;
// use [TryInvokeSpeechErrorUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552214-invokespeecherrorupp
func InvokeSpeechErrorUPP(chan_ *SpeechChannelRecord, refCon uintptr, theError int16, bytePos int, userUPP SpeechErrorUPP) {
	if callErr := TryInvokeSpeechErrorUPP(chan_, refCon, theError, bytePos, userUPP); callErr != nil {
		panic(callErr)
	}
}

var _invokeSpeechPhonemeUPP func(chan_ *SpeechChannelRecord, refCon uintptr, phonemeOpcode int16, userUPP SpeechPhonemeUPP)
var _invokeSpeechPhonemeUPPErr error

// TryInvokeSpeechPhonemeUPP is like [InvokeSpeechPhonemeUPP] but returns an error
// instead of panicking if InvokeSpeechPhonemeUPP is unavailable at run time.
func TryInvokeSpeechPhonemeUPP(chan_ *SpeechChannelRecord, refCon uintptr, phonemeOpcode int16, userUPP SpeechPhonemeUPP) error {
	if _invokeSpeechPhonemeUPP == nil {
		return symbolCallError("InvokeSpeechPhonemeUPP", "10.0", _invokeSpeechPhonemeUPPErr)
	}
	_invokeSpeechPhonemeUPP(chan_, refCon, phonemeOpcode, userUPP)
	return nil
}

// InvokeSpeechPhonemeUPP invokes your phoneme callback function.
//
// It panics if InvokeSpeechPhonemeUPP is unavailable at run time;
// use [TryInvokeSpeechPhonemeUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552234-invokespeechphonemeupp
func InvokeSpeechPhonemeUPP(chan_ *SpeechChannelRecord, refCon uintptr, phonemeOpcode int16, userUPP SpeechPhonemeUPP) {
	if callErr := TryInvokeSpeechPhonemeUPP(chan_, refCon, phonemeOpcode, userUPP); callErr != nil {
		panic(callErr)
	}
}

var _invokeSpeechSyncUPP func(chan_ *SpeechChannelRecord, refCon uintptr, syncMessage uint32, userUPP SpeechSyncUPP)
var _invokeSpeechSyncUPPErr error

// TryInvokeSpeechSyncUPP is like [InvokeSpeechSyncUPP] but returns an error
// instead of panicking if InvokeSpeechSyncUPP is unavailable at run time.
func TryInvokeSpeechSyncUPP(chan_ *SpeechChannelRecord, refCon uintptr, syncMessage uint32, userUPP SpeechSyncUPP) error {
	if _invokeSpeechSyncUPP == nil {
		return symbolCallError("InvokeSpeechSyncUPP", "10.0", _invokeSpeechSyncUPPErr)
	}
	_invokeSpeechSyncUPP(chan_, refCon, syncMessage, userUPP)
	return nil
}

// InvokeSpeechSyncUPP invokes your synchronization callback function.
//
// It panics if InvokeSpeechSyncUPP is unavailable at run time;
// use [TryInvokeSpeechSyncUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552243-invokespeechsyncupp
func InvokeSpeechSyncUPP(chan_ *SpeechChannelRecord, refCon uintptr, syncMessage uint32, userUPP SpeechSyncUPP) {
	if callErr := TryInvokeSpeechSyncUPP(chan_, refCon, syncMessage, userUPP); callErr != nil {
		panic(callErr)
	}
}

var _invokeSpeechTextDoneUPP func(chan_ *SpeechChannelRecord, refCon uintptr, nextBuf unsafe.Pointer, byteLen *uint, controlFlags *int32, userUPP SpeechTextDoneUPP)
var _invokeSpeechTextDoneUPPErr error

// TryInvokeSpeechTextDoneUPP is like [InvokeSpeechTextDoneUPP] but returns an error
// instead of panicking if InvokeSpeechTextDoneUPP is unavailable at run time.
func TryInvokeSpeechTextDoneUPP(chan_ *SpeechChannelRecord, refCon uintptr, nextBuf unsafe.Pointer, byteLen *uint, controlFlags *int32, userUPP SpeechTextDoneUPP) error {
	if _invokeSpeechTextDoneUPP == nil {
		return symbolCallError("InvokeSpeechTextDoneUPP", "10.0", _invokeSpeechTextDoneUPPErr)
	}
	_invokeSpeechTextDoneUPP(chan_, refCon, nextBuf, byteLen, controlFlags, userUPP)
	return nil
}

// InvokeSpeechTextDoneUPP invokes your text-done callback function.
//
// It panics if InvokeSpeechTextDoneUPP is unavailable at run time;
// use [TryInvokeSpeechTextDoneUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552249-invokespeechtextdoneupp
func InvokeSpeechTextDoneUPP(chan_ *SpeechChannelRecord, refCon uintptr, nextBuf unsafe.Pointer, byteLen *uint, controlFlags *int32, userUPP SpeechTextDoneUPP) {
	if callErr := TryInvokeSpeechTextDoneUPP(chan_, refCon, nextBuf, byteLen, controlFlags, userUPP); callErr != nil {
		panic(callErr)
	}
}

var _invokeSpeechWordUPP func(chan_ *SpeechChannelRecord, refCon uintptr, wordPos uint, wordLen uint16, userUPP SpeechWordUPP)
var _invokeSpeechWordUPPErr error

// TryInvokeSpeechWordUPP is like [InvokeSpeechWordUPP] but returns an error
// instead of panicking if InvokeSpeechWordUPP is unavailable at run time.
func TryInvokeSpeechWordUPP(chan_ *SpeechChannelRecord, refCon uintptr, wordPos uint, wordLen uint16, userUPP SpeechWordUPP) error {
	if _invokeSpeechWordUPP == nil {
		return symbolCallError("InvokeSpeechWordUPP", "10.0", _invokeSpeechWordUPPErr)
	}
	_invokeSpeechWordUPP(chan_, refCon, wordPos, wordLen, userUPP)
	return nil
}

// InvokeSpeechWordUPP invokes your word callback function.
//
// It panics if InvokeSpeechWordUPP is unavailable at run time;
// use [TryInvokeSpeechWordUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552227-invokespeechwordupp
func InvokeSpeechWordUPP(chan_ *SpeechChannelRecord, refCon uintptr, wordPos uint, wordLen uint16, userUPP SpeechWordUPP) {
	if callErr := TryInvokeSpeechWordUPP(chan_, refCon, wordPos, wordLen, userUPP); callErr != nil {
		panic(callErr)
	}
}

var _isIconRefMaskEmptySymbol uintptr
var _isIconRefMaskEmptyErr error

// TryIsIconRefMaskEmpty is like [IsIconRefMaskEmpty] but returns an error
// instead of panicking if IsIconRefMaskEmpty is unavailable at run time.
func TryIsIconRefMaskEmpty(iconRef unsafe.Pointer) (bool, error) {
	if _isIconRefMaskEmptySymbol == 0 {
		return false, symbolCallError("IsIconRefMaskEmpty", "10.0", _isIconRefMaskEmptyErr)
	}
	_r1 := appleffi.Call1(_isIconRefMaskEmptySymbol, uintptr(iconRef))
	return byte(_r1) != 0, nil
}

// IsIconRefMaskEmpty.
//
// It panics if IsIconRefMaskEmpty is unavailable at run time;
// use [TryIsIconRefMaskEmpty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1464419-isiconrefmaskempty
func IsIconRefMaskEmpty(iconRef unsafe.Pointer) bool {
	result, callErr := TryIsIconRefMaskEmpty(iconRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _isProcessVisibleSymbol uintptr
var _isProcessVisibleErr error

// TryIsProcessVisible is like [IsProcessVisible] but returns an error
// instead of panicking if IsProcessVisible is unavailable at run time.
func TryIsProcessVisible(psn *ProcessSerialNumber) (bool, error) {
	if _isProcessVisibleSymbol == 0 {
		return false, symbolCallError("IsProcessVisible", "10.1", _isProcessVisibleErr)
	}
	_r1 := appleffi.Call1(_isProcessVisibleSymbol, uintptr(unsafe.Pointer(psn)))
	return byte(_r1) != 0, nil
}

// IsProcessVisible.
//
// It panics if IsProcessVisible is unavailable at run time;
// use [TryIsProcessVisible] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1501035-isprocessvisible
func IsProcessVisible(psn *ProcessSerialNumber) bool {
	result, callErr := TryIsProcessVisible(psn)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _killProcessSymbol uintptr
var _killProcessErr error

// TryKillProcess is like [KillProcess] but returns an error
// instead of panicking if KillProcess is unavailable at run time.
func TryKillProcess(inProcess *ProcessSerialNumber) (int16, error) {
	if _killProcessSymbol == 0 {
		return 0, symbolCallError("KillProcess", "10.2", _killProcessErr)
	}
	_r1 := appleffi.Call1(_killProcessSymbol, uintptr(unsafe.Pointer(inProcess)))
	return int16(_r1), nil
}

// KillProcess.
//
// It panics if KillProcess is unavailable at run time;
// use [TryKillProcess] to get an error instead.
//
// Introduced in macOS 10.2.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1501110-killprocess
func KillProcess(inProcess *ProcessSerialNumber) int16 {
	result, callErr := TryKillProcess(inProcess)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _launchApplication func(LaunchParams LaunchPBPtr) int16
var _launchApplicationErr error

// TryLaunchApplication is like [LaunchApplication] but returns an error
// instead of panicking if LaunchApplication is unavailable at run time.
func TryLaunchApplication(LaunchParams LaunchPBPtr) (int16, error) {
	if _launchApplication == nil {
		return 0, symbolCallError("LaunchApplication", "10.0", _launchApplicationErr)
	}
	return _launchApplication(LaunchParams), nil
}

// LaunchApplication.
//
// It panics if LaunchApplication is unavailable at run time;
// use [TryLaunchApplication] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1501089-launchapplication
func LaunchApplication(LaunchParams LaunchPBPtr) int16 {
	result, callErr := TryLaunchApplication(LaunchParams)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _makeVoiceSpecSymbol uintptr
var _makeVoiceSpecErr error

// TryMakeVoiceSpec is like [MakeVoiceSpec] but returns an error
// instead of panicking if MakeVoiceSpec is unavailable at run time.
func TryMakeVoiceSpec(creator uint32, id uint32, voice *VoiceSpec) (int16, error) {
	if _makeVoiceSpecSymbol == 0 {
		return 0, symbolCallError("MakeVoiceSpec", "10.0", _makeVoiceSpecErr)
	}
	_r1 := appleffi.Call3(_makeVoiceSpecSymbol, uintptr(creator), uintptr(id), uintptr(unsafe.Pointer(voice)))
	return int16(_r1), nil
}

// MakeVoiceSpec sets the fields of a voice specification structure.
//
// It panics if MakeVoiceSpec is unavailable at run time;
// use [TryMakeVoiceSpec] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1461446-makevoicespec
func MakeVoiceSpec(creator uint32, id uint32, voice *VoiceSpec) int16 {
	result, callErr := TryMakeVoiceSpec(creator, id, voice)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _newIconActionUPP func(userRoutine unsafe.Pointer) IconActionUPP
var _newIconActionUPPErr error

// TryNewIconActionUPP is like [NewIconActionUPP] but returns an error
// instead of panicking if NewIconActionUPP is unavailable at run time.
func TryNewIconActionUPP(userRoutine IconActionProcPtr) (IconActionUPP, error) {
	if _newIconActionUPP == nil {
		return *new(IconActionUPP), symbolCallError("NewIconActionUPP", "10.0", _newIconActionUPPErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 uint32, blockArg1 unsafe.Pointer, blockArg2 unsafe.Pointer) int16 {
		return userRoutine(blockArg0, blockArg1, blockArg2)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _newIconActionUPP(_block0), nil
}

// NewIconActionUPP.
//
// It panics if NewIconActionUPP is unavailable at run time;
// use [TryNewIconActionUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1462738-newiconactionupp
func NewIconActionUPP(userRoutine IconActionProcPtr) IconActionUPP {
	result, callErr := TryNewIconActionUPP(userRoutine)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _newIconGetterUPP func(userRoutine unsafe.Pointer) IconGetterUPP
var _newIconGetterUPPErr error

// TryNewIconGetterUPP is like [NewIconGetterUPP] but returns an error
// instead of panicking if NewIconGetterUPP is unavailable at run time.
func TryNewIconGetterUPP(userRoutine IconGetterProcPtr) (IconGetterUPP, error) {
	if _newIconGetterUPP == nil {
		return *new(IconGetterUPP), symbolCallError("NewIconGetterUPP", "10.0", _newIconGetterUPPErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 uint32, blockArg1 unsafe.Pointer) kernel.Handle {
		return userRoutine(blockArg0, blockArg1)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _newIconGetterUPP(_block0), nil
}

// NewIconGetterUPP.
//
// It panics if NewIconGetterUPP is unavailable at run time;
// use [TryNewIconGetterUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1458777-newicongetterupp
func NewIconGetterUPP(userRoutine IconGetterProcPtr) IconGetterUPP {
	result, callErr := TryNewIconGetterUPP(userRoutine)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _newSpeechChannelSymbol uintptr
var _newSpeechChannelErr error

// TryNewSpeechChannel is like [NewSpeechChannel] but returns an error
// instead of panicking if NewSpeechChannel is unavailable at run time.
func TryNewSpeechChannel(voice *VoiceSpec, chan_ **SpeechChannelRecord) (int16, error) {
	if _newSpeechChannelSymbol == 0 {
		return 0, symbolCallError("NewSpeechChannel", "10.0", _newSpeechChannelErr)
	}
	_r1 := appleffi.Call2(_newSpeechChannelSymbol, uintptr(unsafe.Pointer(voice)), uintptr(unsafe.Pointer(chan_)))
	return int16(_r1), nil
}

// NewSpeechChannel creates a new speech channel.
//
// It panics if NewSpeechChannel is unavailable at run time;
// use [TryNewSpeechChannel] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1461367-newspeechchannel
func NewSpeechChannel(voice *VoiceSpec, chan_ **SpeechChannelRecord) int16 {
	result, callErr := TryNewSpeechChannel(voice, chan_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _newSpeechDoneUPP func(userRoutine unsafe.Pointer) SpeechDoneUPP
var _newSpeechDoneUPPErr error

// TryNewSpeechDoneUPP is like [NewSpeechDoneUPP] but returns an error
// instead of panicking if NewSpeechDoneUPP is unavailable at run time.
func TryNewSpeechDoneUPP(userRoutine SpeechDoneProcPtr) (SpeechDoneUPP, error) {
	if _newSpeechDoneUPP == nil {
		return *new(SpeechDoneUPP), symbolCallError("NewSpeechDoneUPP", "10.0", _newSpeechDoneUPPErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *SpeechChannelRecord, blockArg1 uintptr) {
		userRoutine(blockArg0, blockArg1)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _newSpeechDoneUPP(_block0), nil
}

// NewSpeechDoneUPP creates a new universal procedure pointer (UPP) to a speech-donecallback function.
//
// It panics if NewSpeechDoneUPP is unavailable at run time;
// use [TryNewSpeechDoneUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552218-newspeechdoneupp
func NewSpeechDoneUPP(userRoutine SpeechDoneProcPtr) SpeechDoneUPP {
	result, callErr := TryNewSpeechDoneUPP(userRoutine)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _newSpeechErrorUPP func(userRoutine unsafe.Pointer) SpeechErrorUPP
var _newSpeechErrorUPPErr error

// TryNewSpeechErrorUPP is like [NewSpeechErrorUPP] but returns an error
// instead of panicking if NewSpeechErrorUPP is unavailable at run time.
func TryNewSpeechErrorUPP(userRoutine SpeechErrorProcPtr) (SpeechErrorUPP, error) {
	if _newSpeechErrorUPP == nil {
		return *new(SpeechErrorUPP), symbolCallError("NewSpeechErrorUPP", "10.0", _newSpeechErrorUPPErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *SpeechChannelRecord, blockArg1 uintptr, blockArg2 int16, blockArg3 int32) {
		userRoutine(blockArg0, blockArg1, blockArg2, blockArg3)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _newSpeechErrorUPP(_block0), nil
}

// NewSpeechErrorUPP creates a new universal procedure pointer to an errorcallback function.
//
// It panics if NewSpeechErrorUPP is unavailable at run time;
// use [TryNewSpeechErrorUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552224-newspeecherrorupp
func NewSpeechErrorUPP(userRoutine SpeechErrorProcPtr) SpeechErrorUPP {
	result, callErr := TryNewSpeechErrorUPP(userRoutine)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _newSpeechPhonemeUPP func(userRoutine unsafe.Pointer) SpeechPhonemeUPP
var _newSpeechPhonemeUPPErr error

// TryNewSpeechPhonemeUPP is like [NewSpeechPhonemeUPP] but returns an error
// instead of panicking if NewSpeechPhonemeUPP is unavailable at run time.
func TryNewSpeechPhonemeUPP(userRoutine SpeechPhonemeProcPtr) (SpeechPhonemeUPP, error) {
	if _newSpeechPhonemeUPP == nil {
		return *new(SpeechPhonemeUPP), symbolCallError("NewSpeechPhonemeUPP", "10.0", _newSpeechPhonemeUPPErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *SpeechChannelRecord, blockArg1 uintptr, blockArg2 int16) {
		userRoutine(blockArg0, blockArg1, blockArg2)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _newSpeechPhonemeUPP(_block0), nil
}

// NewSpeechPhonemeUPP disposes of a universal procedure pointer (UPP) to a phonemecallback function.
//
// It panics if NewSpeechPhonemeUPP is unavailable at run time;
// use [TryNewSpeechPhonemeUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552225-newspeechphonemeupp
func NewSpeechPhonemeUPP(userRoutine SpeechPhonemeProcPtr) SpeechPhonemeUPP {
	result, callErr := TryNewSpeechPhonemeUPP(userRoutine)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _newSpeechSyncUPP func(userRoutine unsafe.Pointer) SpeechSyncUPP
var _newSpeechSyncUPPErr error

// TryNewSpeechSyncUPP is like [NewSpeechSyncUPP] but returns an error
// instead of panicking if NewSpeechSyncUPP is unavailable at run time.
func TryNewSpeechSyncUPP(userRoutine SpeechSyncProcPtr) (SpeechSyncUPP, error) {
	if _newSpeechSyncUPP == nil {
		return *new(SpeechSyncUPP), symbolCallError("NewSpeechSyncUPP", "10.0", _newSpeechSyncUPPErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *SpeechChannelRecord, blockArg1 uintptr, blockArg2 uint32) {
		userRoutine(blockArg0, blockArg1, blockArg2)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _newSpeechSyncUPP(_block0), nil
}

// NewSpeechSyncUPP creates a new universal procedure pointer (UPP) to a synchronizationcallback function.
//
// It panics if NewSpeechSyncUPP is unavailable at run time;
// use [TryNewSpeechSyncUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552244-newspeechsyncupp
func NewSpeechSyncUPP(userRoutine SpeechSyncProcPtr) SpeechSyncUPP {
	result, callErr := TryNewSpeechSyncUPP(userRoutine)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _newSpeechTextDoneUPP func(userRoutine unsafe.Pointer) SpeechTextDoneUPP
var _newSpeechTextDoneUPPErr error

// TryNewSpeechTextDoneUPP is like [NewSpeechTextDoneUPP] but returns an error
// instead of panicking if NewSpeechTextDoneUPP is unavailable at run time.
func TryNewSpeechTextDoneUPP(userRoutine SpeechTextDoneProcPtr) (SpeechTextDoneUPP, error) {
	if _newSpeechTextDoneUPP == nil {
		return *new(SpeechTextDoneUPP), symbolCallError("NewSpeechTextDoneUPP", "10.0", _newSpeechTextDoneUPPErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *SpeechChannelRecord, blockArg1 uintptr, blockArg2 unsafe.Pointer, blockArg3 unsafe.Pointer, blockArg4 unsafe.Pointer) {
		userRoutine(blockArg0, blockArg1, blockArg2, blockArg3, blockArg4)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _newSpeechTextDoneUPP(_block0), nil
}

// NewSpeechTextDoneUPP creates a new universal procedure pointer (UPP) to a text-donecallback function.
//
// It panics if NewSpeechTextDoneUPP is unavailable at run time;
// use [TryNewSpeechTextDoneUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552247-newspeechtextdoneupp
func NewSpeechTextDoneUPP(userRoutine SpeechTextDoneProcPtr) SpeechTextDoneUPP {
	result, callErr := TryNewSpeechTextDoneUPP(userRoutine)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _newSpeechWordUPP func(userRoutine unsafe.Pointer) SpeechWordUPP
var _newSpeechWordUPPErr error

// TryNewSpeechWordUPP is like [NewSpeechWordUPP] but returns an error
// instead of panicking if NewSpeechWordUPP is unavailable at run time.
func TryNewSpeechWordUPP(userRoutine SpeechWordProcPtr) (SpeechWordUPP, error) {
	if _newSpeechWordUPP == nil {
		return *new(SpeechWordUPP), symbolCallError("NewSpeechWordUPP", "10.0", _newSpeechWordUPPErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *SpeechChannelRecord, blockArg1 uintptr, blockArg2 uint, blockArg3 uint16) {
		userRoutine(blockArg0, blockArg1, blockArg2, blockArg3)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _newSpeechWordUPP(_block0), nil
}

// NewSpeechWordUPP creates a new universal procedure pointer (UPP) to a wordcallback function.
//
// It panics if NewSpeechWordUPP is unavailable at run time;
// use [TryNewSpeechWordUPP] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552230-newspeechwordupp
func NewSpeechWordUPP(userRoutine SpeechWordProcPtr) SpeechWordUPP {
	result, callErr := TryNewSpeechWordUPP(userRoutine)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMCGImageCreateWithEPSDataProviderSymbol uintptr
var _pMCGImageCreateWithEPSDataProviderErr error

// TryPMCGImageCreateWithEPSDataProvider is like [PMCGImageCreateWithEPSDataProvider] but returns an error
// instead of panicking if PMCGImageCreateWithEPSDataProvider is unavailable at run time.
func TryPMCGImageCreateWithEPSDataProvider(epsDataProvider coregraphics.CGDataProviderRef, epsPreview coregraphics.CGImageRef) (coregraphics.CGImageRef, error) {
	if _pMCGImageCreateWithEPSDataProviderSymbol == 0 {
		return *new(coregraphics.CGImageRef), symbolCallError("PMCGImageCreateWithEPSDataProvider", "10.1", _pMCGImageCreateWithEPSDataProviderErr)
	}
	_r1 := appleffi.Call2(_pMCGImageCreateWithEPSDataProviderSymbol, uintptr(epsDataProvider), uintptr(epsPreview))
	return coregraphics.CGImageRef(_r1), nil
}

// PMCGImageCreateWithEPSDataProvider creates an image that references both the PostScript contents of EPS data and a preview (proxy) image for the data.
//
// It panics if PMCGImageCreateWithEPSDataProvider is unavailable at run time;
// use [TryPMCGImageCreateWithEPSDataProvider] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.13.
//
// See: https://developer.apple.com/documentation/applicationservices/1462361-pmcgimagecreatewithepsdataprovid
func PMCGImageCreateWithEPSDataProvider(epsDataProvider coregraphics.CGDataProviderRef, epsPreview coregraphics.CGImageRef) coregraphics.CGImageRef {
	result, callErr := TryPMCGImageCreateWithEPSDataProvider(epsDataProvider, epsPreview)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMCopyAvailablePPDsSymbol uintptr
var _pMCopyAvailablePPDsErr error

// TryPMCopyAvailablePPDs is like [PMCopyAvailablePPDs] but returns an error
// instead of panicking if PMCopyAvailablePPDs is unavailable at run time.
func TryPMCopyAvailablePPDs(domain PMPPDDomain, ppds *corefoundation.CFArrayRef) (int32, error) {
	if _pMCopyAvailablePPDsSymbol == 0 {
		return 0, symbolCallError("PMCopyAvailablePPDs", "10.3", _pMCopyAvailablePPDsErr)
	}
	_r1 := appleffi.Call2(_pMCopyAvailablePPDsSymbol, uintptr(domain), uintptr(unsafe.Pointer(ppds)))
	return int32(_r1), nil
}

// PMCopyAvailablePPDs obtains the list of PostScript printer description (PPD) files in a PPD domain.
//
// It panics if PMCopyAvailablePPDs is unavailable at run time;
// use [TryPMCopyAvailablePPDs] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1464170-pmcopyavailableppds
func PMCopyAvailablePPDs(domain PMPPDDomain, ppds *corefoundation.CFArrayRef) int32 {
	result, callErr := TryPMCopyAvailablePPDs(domain, ppds)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMCopyLocalizedPPDSymbol uintptr
var _pMCopyLocalizedPPDErr error

// TryPMCopyLocalizedPPD is like [PMCopyLocalizedPPD] but returns an error
// instead of panicking if PMCopyLocalizedPPD is unavailable at run time.
func TryPMCopyLocalizedPPD(ppd corefoundation.CFURLRef, localizedPPD *corefoundation.CFURLRef) (int32, error) {
	if _pMCopyLocalizedPPDSymbol == 0 {
		return 0, symbolCallError("PMCopyLocalizedPPD", "10.3", _pMCopyLocalizedPPDErr)
	}
	_r1 := appleffi.Call2(_pMCopyLocalizedPPDSymbol, uintptr(ppd), uintptr(unsafe.Pointer(localizedPPD)))
	return int32(_r1), nil
}

// PMCopyLocalizedPPD obtains a localized PostScript printer description (PPD) file.
//
// It panics if PMCopyLocalizedPPD is unavailable at run time;
// use [TryPMCopyLocalizedPPD] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1459690-pmcopylocalizedppd
func PMCopyLocalizedPPD(ppd corefoundation.CFURLRef, localizedPPD *corefoundation.CFURLRef) int32 {
	result, callErr := TryPMCopyLocalizedPPD(ppd, localizedPPD)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMCopyPPDDataSymbol uintptr
var _pMCopyPPDDataErr error

// TryPMCopyPPDData is like [PMCopyPPDData] but returns an error
// instead of panicking if PMCopyPPDData is unavailable at run time.
func TryPMCopyPPDData(ppd corefoundation.CFURLRef, data *corefoundation.CFDataRef) (int32, error) {
	if _pMCopyPPDDataSymbol == 0 {
		return 0, symbolCallError("PMCopyPPDData", "10.3", _pMCopyPPDDataErr)
	}
	_r1 := appleffi.Call2(_pMCopyPPDDataSymbol, uintptr(ppd), uintptr(unsafe.Pointer(data)))
	return int32(_r1), nil
}

// PMCopyPPDData obtains the uncompressed PPD data for a PostScript printer description (PPD) file.
//
// It panics if PMCopyPPDData is unavailable at run time;
// use [TryPMCopyPPDData] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1460345-pmcopyppddata
func PMCopyPPDData(ppd corefoundation.CFURLRef, data *corefoundation.CFDataRef) int32 {
	result, callErr := TryPMCopyPPDData(ppd, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMCopyPageFormatSymbol uintptr
var _pMCopyPageFormatErr error

// TryPMCopyPageFormat is like [PMCopyPageFormat] but returns an error
// instead of panicking if PMCopyPageFormat is unavailable at run time.
func TryPMCopyPageFormat(formatSrc uintptr, formatDest uintptr) (int32, error) {
	if _pMCopyPageFormatSymbol == 0 {
		return 0, symbolCallError("PMCopyPageFormat", "10.0", _pMCopyPageFormatErr)
	}
	_r1 := appleffi.Call2(_pMCopyPageFormatSymbol, formatSrc, formatDest)
	return int32(_r1), nil
}

// PMCopyPageFormat copies the settings from one page format object into another.
//
// It panics if PMCopyPageFormat is unavailable at run time;
// use [TryPMCopyPageFormat] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1464669-pmcopypageformat
func PMCopyPageFormat(formatSrc uintptr, formatDest uintptr) int32 {
	result, callErr := TryPMCopyPageFormat(formatSrc, formatDest)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMCopyPrintSettingsSymbol uintptr
var _pMCopyPrintSettingsErr error

// TryPMCopyPrintSettings is like [PMCopyPrintSettings] but returns an error
// instead of panicking if PMCopyPrintSettings is unavailable at run time.
func TryPMCopyPrintSettings(settingSrc uintptr, settingDest uintptr) (int32, error) {
	if _pMCopyPrintSettingsSymbol == 0 {
		return 0, symbolCallError("PMCopyPrintSettings", "10.0", _pMCopyPrintSettingsErr)
	}
	_r1 := appleffi.Call2(_pMCopyPrintSettingsSymbol, settingSrc, settingDest)
	return int32(_r1), nil
}

// PMCopyPrintSettings copies the settings from one print settings object into another.
//
// It panics if PMCopyPrintSettings is unavailable at run time;
// use [TryPMCopyPrintSettings] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1462491-pmcopyprintsettings
func PMCopyPrintSettings(settingSrc uintptr, settingDest uintptr) int32 {
	result, callErr := TryPMCopyPrintSettings(settingSrc, settingDest)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMCreateGenericPrinterSymbol uintptr
var _pMCreateGenericPrinterErr error

// TryPMCreateGenericPrinter is like [PMCreateGenericPrinter] but returns an error
// instead of panicking if PMCreateGenericPrinter is unavailable at run time.
func TryPMCreateGenericPrinter(printer *uintptr) (int32, error) {
	if _pMCreateGenericPrinterSymbol == 0 {
		return 0, symbolCallError("PMCreateGenericPrinter", "10.5", _pMCreateGenericPrinterErr)
	}
	_r1 := appleffi.Call1(_pMCreateGenericPrinterSymbol, uintptr(unsafe.Pointer(printer)))
	return int32(_r1), nil
}

// PMCreateGenericPrinter creates a generic printer object.
//
// It panics if PMCreateGenericPrinter is unavailable at run time;
// use [TryPMCreateGenericPrinter] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1461960-pmcreategenericprinter
func PMCreateGenericPrinter(printer *uintptr) int32 {
	result, callErr := TryPMCreateGenericPrinter(printer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMCreatePageFormatSymbol uintptr
var _pMCreatePageFormatErr error

// TryPMCreatePageFormat is like [PMCreatePageFormat] but returns an error
// instead of panicking if PMCreatePageFormat is unavailable at run time.
func TryPMCreatePageFormat(pageFormat *uintptr) (int32, error) {
	if _pMCreatePageFormatSymbol == 0 {
		return 0, symbolCallError("PMCreatePageFormat", "10.0", _pMCreatePageFormatErr)
	}
	_r1 := appleffi.Call1(_pMCreatePageFormatSymbol, uintptr(unsafe.Pointer(pageFormat)))
	return int32(_r1), nil
}

// PMCreatePageFormat creates a new page format object.
//
// It panics if PMCreatePageFormat is unavailable at run time;
// use [TryPMCreatePageFormat] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1459485-pmcreatepageformat
func PMCreatePageFormat(pageFormat *uintptr) int32 {
	result, callErr := TryPMCreatePageFormat(pageFormat)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMCreatePageFormatWithPMPaperSymbol uintptr
var _pMCreatePageFormatWithPMPaperErr error

// TryPMCreatePageFormatWithPMPaper is like [PMCreatePageFormatWithPMPaper] but returns an error
// instead of panicking if PMCreatePageFormatWithPMPaper is unavailable at run time.
func TryPMCreatePageFormatWithPMPaper(pageFormat *uintptr, paper uintptr) (int32, error) {
	if _pMCreatePageFormatWithPMPaperSymbol == 0 {
		return 0, symbolCallError("PMCreatePageFormatWithPMPaper", "10.3", _pMCreatePageFormatWithPMPaperErr)
	}
	_r1 := appleffi.Call2(_pMCreatePageFormatWithPMPaperSymbol, uintptr(unsafe.Pointer(pageFormat)), paper)
	return int32(_r1), nil
}

// PMCreatePageFormatWithPMPaper creates a page format object with a specified paper.
//
// It panics if PMCreatePageFormatWithPMPaper is unavailable at run time;
// use [TryPMCreatePageFormatWithPMPaper] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1459274-pmcreatepageformatwithpmpaper
func PMCreatePageFormatWithPMPaper(pageFormat *uintptr, paper uintptr) int32 {
	result, callErr := TryPMCreatePageFormatWithPMPaper(pageFormat, paper)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMCreatePrintSettingsSymbol uintptr
var _pMCreatePrintSettingsErr error

// TryPMCreatePrintSettings is like [PMCreatePrintSettings] but returns an error
// instead of panicking if PMCreatePrintSettings is unavailable at run time.
func TryPMCreatePrintSettings(printSettings *uintptr) (int32, error) {
	if _pMCreatePrintSettingsSymbol == 0 {
		return 0, symbolCallError("PMCreatePrintSettings", "10.0", _pMCreatePrintSettingsErr)
	}
	_r1 := appleffi.Call1(_pMCreatePrintSettingsSymbol, uintptr(unsafe.Pointer(printSettings)))
	return int32(_r1), nil
}

// PMCreatePrintSettings creates a new print settings object.
//
// It panics if PMCreatePrintSettings is unavailable at run time;
// use [TryPMCreatePrintSettings] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1463239-pmcreateprintsettings
func PMCreatePrintSettings(printSettings *uintptr) int32 {
	result, callErr := TryPMCreatePrintSettings(printSettings)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMCreateSessionSymbol uintptr
var _pMCreateSessionErr error

// TryPMCreateSession is like [PMCreateSession] but returns an error
// instead of panicking if PMCreateSession is unavailable at run time.
func TryPMCreateSession(printSession *PMPrintSession) (int32, error) {
	if _pMCreateSessionSymbol == 0 {
		return 0, symbolCallError("PMCreateSession", "10.0", _pMCreateSessionErr)
	}
	_r1 := appleffi.Call1(_pMCreateSessionSymbol, uintptr(unsafe.Pointer(printSession)))
	return int32(_r1), nil
}

// PMCreateSession creates and initializes a printing session object and creates a context for printing operations.
//
// It panics if PMCreateSession is unavailable at run time;
// use [TryPMCreateSession] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1463247-pmcreatesession
func PMCreateSession(printSession *PMPrintSession) int32 {
	result, callErr := TryPMCreateSession(printSession)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMGetAdjustedPageRectSymbol uintptr
var _pMGetAdjustedPageRectErr error

// TryPMGetAdjustedPageRect is like [PMGetAdjustedPageRect] but returns an error
// instead of panicking if PMGetAdjustedPageRect is unavailable at run time.
func TryPMGetAdjustedPageRect(pageFormat uintptr, pageRect *PMRect) (int32, error) {
	if _pMGetAdjustedPageRectSymbol == 0 {
		return 0, symbolCallError("PMGetAdjustedPageRect", "10.0", _pMGetAdjustedPageRectErr)
	}
	_r1 := appleffi.Call2(_pMGetAdjustedPageRectSymbol, pageFormat, uintptr(unsafe.Pointer(pageRect)))
	return int32(_r1), nil
}

// PMGetAdjustedPageRect obtains the imageable area or page rectangle, taking into account orientation, application drawing resolution, and scaling settings.
//
// It panics if PMGetAdjustedPageRect is unavailable at run time;
// use [TryPMGetAdjustedPageRect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1461543-pmgetadjustedpagerect
func PMGetAdjustedPageRect(pageFormat uintptr, pageRect *PMRect) int32 {
	result, callErr := TryPMGetAdjustedPageRect(pageFormat, pageRect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMGetAdjustedPaperRectSymbol uintptr
var _pMGetAdjustedPaperRectErr error

// TryPMGetAdjustedPaperRect is like [PMGetAdjustedPaperRect] but returns an error
// instead of panicking if PMGetAdjustedPaperRect is unavailable at run time.
func TryPMGetAdjustedPaperRect(pageFormat uintptr, paperRect *PMRect) (int32, error) {
	if _pMGetAdjustedPaperRectSymbol == 0 {
		return 0, symbolCallError("PMGetAdjustedPaperRect", "10.0", _pMGetAdjustedPaperRectErr)
	}
	_r1 := appleffi.Call2(_pMGetAdjustedPaperRectSymbol, pageFormat, uintptr(unsafe.Pointer(paperRect)))
	return int32(_r1), nil
}

// PMGetAdjustedPaperRect obtains the rectangle defining the paper size, taking into account orientation, application drawing resolution, and scaling settings.
//
// It panics if PMGetAdjustedPaperRect is unavailable at run time;
// use [TryPMGetAdjustedPaperRect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1459167-pmgetadjustedpaperrect
func PMGetAdjustedPaperRect(pageFormat uintptr, paperRect *PMRect) int32 {
	result, callErr := TryPMGetAdjustedPaperRect(pageFormat, paperRect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMGetCollateSymbol uintptr
var _pMGetCollateErr error

// TryPMGetCollate is like [PMGetCollate] but returns an error
// instead of panicking if PMGetCollate is unavailable at run time.
func TryPMGetCollate(printSettings uintptr, collate *bool) (int32, error) {
	if _pMGetCollateSymbol == 0 {
		return 0, symbolCallError("PMGetCollate", "10.2", _pMGetCollateErr)
	}
	_r1 := appleffi.Call2(_pMGetCollateSymbol, printSettings, uintptr(unsafe.Pointer(collate)))
	return int32(_r1), nil
}

// PMGetCollate obtains a Boolean value that indicates whether the job collate option is selected.
//
// It panics if PMGetCollate is unavailable at run time;
// use [TryPMGetCollate] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1464492-pmgetcollate
func PMGetCollate(printSettings uintptr, collate *bool) int32 {
	result, callErr := TryPMGetCollate(printSettings, collate)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMGetCopiesSymbol uintptr
var _pMGetCopiesErr error

// TryPMGetCopies is like [PMGetCopies] but returns an error
// instead of panicking if PMGetCopies is unavailable at run time.
func TryPMGetCopies(printSettings uintptr, copies *uint32) (int32, error) {
	if _pMGetCopiesSymbol == 0 {
		return 0, symbolCallError("PMGetCopies", "10.0", _pMGetCopiesErr)
	}
	_r1 := appleffi.Call2(_pMGetCopiesSymbol, printSettings, uintptr(unsafe.Pointer(copies)))
	return int32(_r1), nil
}

// PMGetCopies obtains the number of copies that the user requests to be printed.
//
// It panics if PMGetCopies is unavailable at run time;
// use [TryPMGetCopies] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1464480-pmgetcopies
func PMGetCopies(printSettings uintptr, copies *uint32) int32 {
	result, callErr := TryPMGetCopies(printSettings, copies)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMGetDuplexSymbol uintptr
var _pMGetDuplexErr error

// TryPMGetDuplex is like [PMGetDuplex] but returns an error
// instead of panicking if PMGetDuplex is unavailable at run time.
func TryPMGetDuplex(printSettings uintptr, duplexSetting *PMDuplexMode) (int32, error) {
	if _pMGetDuplexSymbol == 0 {
		return 0, symbolCallError("PMGetDuplex", "10.4", _pMGetDuplexErr)
	}
	_r1 := appleffi.Call2(_pMGetDuplexSymbol, printSettings, uintptr(unsafe.Pointer(duplexSetting)))
	return int32(_r1), nil
}

// PMGetDuplex obtains the selected duplex mode.
//
// It panics if PMGetDuplex is unavailable at run time;
// use [TryPMGetDuplex] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1458921-pmgetduplex
func PMGetDuplex(printSettings uintptr, duplexSetting *PMDuplexMode) int32 {
	result, callErr := TryPMGetDuplex(printSettings, duplexSetting)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMGetFirstPageSymbol uintptr
var _pMGetFirstPageErr error

// TryPMGetFirstPage is like [PMGetFirstPage] but returns an error
// instead of panicking if PMGetFirstPage is unavailable at run time.
func TryPMGetFirstPage(printSettings uintptr, first *uint32) (int32, error) {
	if _pMGetFirstPageSymbol == 0 {
		return 0, symbolCallError("PMGetFirstPage", "10.0", _pMGetFirstPageErr)
	}
	_r1 := appleffi.Call2(_pMGetFirstPageSymbol, printSettings, uintptr(unsafe.Pointer(first)))
	return int32(_r1), nil
}

// PMGetFirstPage obtains the number of the first page to be printed.
//
// It panics if PMGetFirstPage is unavailable at run time;
// use [TryPMGetFirstPage] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1460271-pmgetfirstpage
func PMGetFirstPage(printSettings uintptr, first *uint32) int32 {
	result, callErr := TryPMGetFirstPage(printSettings, first)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMGetLastPageSymbol uintptr
var _pMGetLastPageErr error

// TryPMGetLastPage is like [PMGetLastPage] but returns an error
// instead of panicking if PMGetLastPage is unavailable at run time.
func TryPMGetLastPage(printSettings uintptr, last *uint32) (int32, error) {
	if _pMGetLastPageSymbol == 0 {
		return 0, symbolCallError("PMGetLastPage", "10.0", _pMGetLastPageErr)
	}
	_r1 := appleffi.Call2(_pMGetLastPageSymbol, printSettings, uintptr(unsafe.Pointer(last)))
	return int32(_r1), nil
}

// PMGetLastPage obtains the number of the last page to be printed.
//
// It panics if PMGetLastPage is unavailable at run time;
// use [TryPMGetLastPage] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1462747-pmgetlastpage
func PMGetLastPage(printSettings uintptr, last *uint32) int32 {
	result, callErr := TryPMGetLastPage(printSettings, last)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMGetOrientationSymbol uintptr
var _pMGetOrientationErr error

// TryPMGetOrientation is like [PMGetOrientation] but returns an error
// instead of panicking if PMGetOrientation is unavailable at run time.
func TryPMGetOrientation(pageFormat uintptr, orientation *PMOrientation) (int32, error) {
	if _pMGetOrientationSymbol == 0 {
		return 0, symbolCallError("PMGetOrientation", "10.0", _pMGetOrientationErr)
	}
	_r1 := appleffi.Call2(_pMGetOrientationSymbol, pageFormat, uintptr(unsafe.Pointer(orientation)))
	return int32(_r1), nil
}

// PMGetOrientation obtains the current setting for page orientation.
//
// It panics if PMGetOrientation is unavailable at run time;
// use [TryPMGetOrientation] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1459144-pmgetorientation
func PMGetOrientation(pageFormat uintptr, orientation *PMOrientation) int32 {
	result, callErr := TryPMGetOrientation(pageFormat, orientation)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMGetPageFormatExtendedDataSymbol uintptr
var _pMGetPageFormatExtendedDataErr error

// TryPMGetPageFormatExtendedData is like [PMGetPageFormatExtendedData] but returns an error
// instead of panicking if PMGetPageFormatExtendedData is unavailable at run time.
func TryPMGetPageFormatExtendedData(pageFormat uintptr, dataID uint32, size *uint32, extendedData unsafe.Pointer) (int32, error) {
	if _pMGetPageFormatExtendedDataSymbol == 0 {
		return 0, symbolCallError("PMGetPageFormatExtendedData", "10.0", _pMGetPageFormatExtendedDataErr)
	}
	_r1 := appleffi.Call4(_pMGetPageFormatExtendedDataSymbol, pageFormat, uintptr(dataID), uintptr(unsafe.Pointer(size)), uintptr(extendedData))
	return int32(_r1), nil
}

// PMGetPageFormatExtendedData obtains extended page format data previously stored by your application.
//
// It panics if PMGetPageFormatExtendedData is unavailable at run time;
// use [TryPMGetPageFormatExtendedData] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1464455-pmgetpageformatextendeddata
func PMGetPageFormatExtendedData(pageFormat uintptr, dataID uint32, size *uint32, extendedData unsafe.Pointer) int32 {
	result, callErr := TryPMGetPageFormatExtendedData(pageFormat, dataID, size, extendedData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMGetPageFormatPaperSymbol uintptr
var _pMGetPageFormatPaperErr error

// TryPMGetPageFormatPaper is like [PMGetPageFormatPaper] but returns an error
// instead of panicking if PMGetPageFormatPaper is unavailable at run time.
func TryPMGetPageFormatPaper(format uintptr, paper *uintptr) (int32, error) {
	if _pMGetPageFormatPaperSymbol == 0 {
		return 0, symbolCallError("PMGetPageFormatPaper", "10.3", _pMGetPageFormatPaperErr)
	}
	_r1 := appleffi.Call2(_pMGetPageFormatPaperSymbol, format, uintptr(unsafe.Pointer(paper)))
	return int32(_r1), nil
}

// PMGetPageFormatPaper obtains the paper associated with a page format object.
//
// It panics if PMGetPageFormatPaper is unavailable at run time;
// use [TryPMGetPageFormatPaper] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1461319-pmgetpageformatpaper
func PMGetPageFormatPaper(format uintptr, paper *uintptr) int32 {
	result, callErr := TryPMGetPageFormatPaper(format, paper)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMGetPageRangeSymbol uintptr
var _pMGetPageRangeErr error

// TryPMGetPageRange is like [PMGetPageRange] but returns an error
// instead of panicking if PMGetPageRange is unavailable at run time.
func TryPMGetPageRange(printSettings uintptr, minPage *uint32, maxPage *uint32) (int32, error) {
	if _pMGetPageRangeSymbol == 0 {
		return 0, symbolCallError("PMGetPageRange", "10.0", _pMGetPageRangeErr)
	}
	_r1 := appleffi.Call3(_pMGetPageRangeSymbol, printSettings, uintptr(unsafe.Pointer(minPage)), uintptr(unsafe.Pointer(maxPage)))
	return int32(_r1), nil
}

// PMGetPageRange obtains the valid range of pages that can be printed.
//
// It panics if PMGetPageRange is unavailable at run time;
// use [TryPMGetPageRange] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1459324-pmgetpagerange
func PMGetPageRange(printSettings uintptr, minPage *uint32, maxPage *uint32) int32 {
	result, callErr := TryPMGetPageRange(printSettings, minPage, maxPage)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMGetScale func(pageFormat uintptr, scale *float64) int32
var _pMGetScaleErr error

// TryPMGetScale is like [PMGetScale] but returns an error
// instead of panicking if PMGetScale is unavailable at run time.
func TryPMGetScale(pageFormat uintptr, scale []float64) (int32, error) {
	if _pMGetScale == nil {
		return 0, symbolCallError("PMGetScale", "10.0", _pMGetScaleErr)
	}
	return _pMGetScale(pageFormat, unsafe.SliceData(scale)), nil
}

// PMGetScale obtains the scaling factor currently applied to the page and paper rectangles.
//
// It panics if PMGetScale is unavailable at run time;
// use [TryPMGetScale] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1458796-pmgetscale
func PMGetScale(pageFormat uintptr, scale []float64) int32 {
	result, callErr := TryPMGetScale(pageFormat, scale)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMGetUnadjustedPageRectSymbol uintptr
var _pMGetUnadjustedPageRectErr error

// TryPMGetUnadjustedPageRect is like [PMGetUnadjustedPageRect] but returns an error
// instead of panicking if PMGetUnadjustedPageRect is unavailable at run time.
func TryPMGetUnadjustedPageRect(pageFormat uintptr, pageRect *PMRect) (int32, error) {
	if _pMGetUnadjustedPageRectSymbol == 0 {
		return 0, symbolCallError("PMGetUnadjustedPageRect", "10.0", _pMGetUnadjustedPageRectErr)
	}
	_r1 := appleffi.Call2(_pMGetUnadjustedPageRectSymbol, pageFormat, uintptr(unsafe.Pointer(pageRect)))
	return int32(_r1), nil
}

// PMGetUnadjustedPageRect obtains the imageable area or page rectangle, unaffected by orientation, resolution, or scaling.
//
// It panics if PMGetUnadjustedPageRect is unavailable at run time;
// use [TryPMGetUnadjustedPageRect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1462944-pmgetunadjustedpagerect
func PMGetUnadjustedPageRect(pageFormat uintptr, pageRect *PMRect) int32 {
	result, callErr := TryPMGetUnadjustedPageRect(pageFormat, pageRect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMGetUnadjustedPaperRectSymbol uintptr
var _pMGetUnadjustedPaperRectErr error

// TryPMGetUnadjustedPaperRect is like [PMGetUnadjustedPaperRect] but returns an error
// instead of panicking if PMGetUnadjustedPaperRect is unavailable at run time.
func TryPMGetUnadjustedPaperRect(pageFormat uintptr, paperRect *PMRect) (int32, error) {
	if _pMGetUnadjustedPaperRectSymbol == 0 {
		return 0, symbolCallError("PMGetUnadjustedPaperRect", "10.0", _pMGetUnadjustedPaperRectErr)
	}
	_r1 := appleffi.Call2(_pMGetUnadjustedPaperRectSymbol, pageFormat, uintptr(unsafe.Pointer(paperRect)))
	return int32(_r1), nil
}

// PMGetUnadjustedPaperRect obtains the paper rectangle, unaffected by rotation, resolution, or scaling.
//
// It panics if PMGetUnadjustedPaperRect is unavailable at run time;
// use [TryPMGetUnadjustedPaperRect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1462939-pmgetunadjustedpaperrect
func PMGetUnadjustedPaperRect(pageFormat uintptr, paperRect *PMRect) int32 {
	result, callErr := TryPMGetUnadjustedPaperRect(pageFormat, paperRect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPageFormatCreateDataRepresentationSymbol uintptr
var _pMPageFormatCreateDataRepresentationErr error

// TryPMPageFormatCreateDataRepresentation is like [PMPageFormatCreateDataRepresentation] but returns an error
// instead of panicking if PMPageFormatCreateDataRepresentation is unavailable at run time.
func TryPMPageFormatCreateDataRepresentation(pageFormat uintptr, data *corefoundation.CFDataRef, format PMDataFormat) (int32, error) {
	if _pMPageFormatCreateDataRepresentationSymbol == 0 {
		return 0, symbolCallError("PMPageFormatCreateDataRepresentation", "10.5", _pMPageFormatCreateDataRepresentationErr)
	}
	_r1 := appleffi.Call3(_pMPageFormatCreateDataRepresentationSymbol, pageFormat, uintptr(unsafe.Pointer(data)), uintptr(format))
	return int32(_r1), nil
}

// PMPageFormatCreateDataRepresentation creates a data representation of a page format object.
//
// It panics if PMPageFormatCreateDataRepresentation is unavailable at run time;
// use [TryPMPageFormatCreateDataRepresentation] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1464227-pmpageformatcreatedatarepresenta
func PMPageFormatCreateDataRepresentation(pageFormat uintptr, data *corefoundation.CFDataRef, format PMDataFormat) int32 {
	result, callErr := TryPMPageFormatCreateDataRepresentation(pageFormat, data, format)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPageFormatCreateWithDataRepresentationSymbol uintptr
var _pMPageFormatCreateWithDataRepresentationErr error

// TryPMPageFormatCreateWithDataRepresentation is like [PMPageFormatCreateWithDataRepresentation] but returns an error
// instead of panicking if PMPageFormatCreateWithDataRepresentation is unavailable at run time.
func TryPMPageFormatCreateWithDataRepresentation(data corefoundation.CFDataRef, pageFormat *uintptr) (int32, error) {
	if _pMPageFormatCreateWithDataRepresentationSymbol == 0 {
		return 0, symbolCallError("PMPageFormatCreateWithDataRepresentation", "10.5", _pMPageFormatCreateWithDataRepresentationErr)
	}
	_r1 := appleffi.Call2(_pMPageFormatCreateWithDataRepresentationSymbol, uintptr(data), uintptr(unsafe.Pointer(pageFormat)))
	return int32(_r1), nil
}

// PMPageFormatCreateWithDataRepresentation creates a page format object from a data representation.
//
// It panics if PMPageFormatCreateWithDataRepresentation is unavailable at run time;
// use [TryPMPageFormatCreateWithDataRepresentation] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1462876-pmpageformatcreatewithdatarepres
func PMPageFormatCreateWithDataRepresentation(data corefoundation.CFDataRef, pageFormat *uintptr) int32 {
	result, callErr := TryPMPageFormatCreateWithDataRepresentation(data, pageFormat)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPageFormatGetPrinterIDSymbol uintptr
var _pMPageFormatGetPrinterIDErr error

// TryPMPageFormatGetPrinterID is like [PMPageFormatGetPrinterID] but returns an error
// instead of panicking if PMPageFormatGetPrinterID is unavailable at run time.
func TryPMPageFormatGetPrinterID(pageFormat uintptr, printerID *corefoundation.CFStringRef) (int32, error) {
	if _pMPageFormatGetPrinterIDSymbol == 0 {
		return 0, symbolCallError("PMPageFormatGetPrinterID", "10.5", _pMPageFormatGetPrinterIDErr)
	}
	_r1 := appleffi.Call2(_pMPageFormatGetPrinterIDSymbol, pageFormat, uintptr(unsafe.Pointer(printerID)))
	return int32(_r1), nil
}

// PMPageFormatGetPrinterID obtains the identifier of the formatting printer for a page format object.
//
// It panics if PMPageFormatGetPrinterID is unavailable at run time;
// use [TryPMPageFormatGetPrinterID] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1462961-pmpageformatgetprinterid
func PMPageFormatGetPrinterID(pageFormat uintptr, printerID *corefoundation.CFStringRef) int32 {
	result, callErr := TryPMPageFormatGetPrinterID(pageFormat, printerID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPaperCreateCustomSymbol uintptr
var _pMPaperCreateCustomErr error

// TryPMPaperCreateCustom is like [PMPaperCreateCustom] but returns an error
// instead of panicking if PMPaperCreateCustom is unavailable at run time.
func TryPMPaperCreateCustom(printer uintptr, id corefoundation.CFStringRef, name corefoundation.CFStringRef, width float64, height float64, margins *PMPaperMargins, paperP *uintptr) (int32, error) {
	if _pMPaperCreateCustomSymbol == 0 {
		return 0, symbolCallError("PMPaperCreateCustom", "10.5", _pMPaperCreateCustomErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if margins != nil {
		_pinner.Pin(margins)
	}
	if paperP != nil {
		_pinner.Pin(paperP)
	}
	_args[0] = printer
	_args[1] = uintptr(id)
	_args[2] = uintptr(name)
	_args[3] = uintptr(math.Float64bits(width))
	_args[4] = uintptr(math.Float64bits(height))
	_args[5] = uintptr(unsafe.Pointer(margins))
	_args[6] = uintptr(unsafe.Pointer(paperP))
	_r1, _, _ := appleffi.Call(_pMPaperCreateCustomSymbol, 7, &_args, 0x18)
	return int32(_r1), nil
}

// PMPaperCreateCustom creates a custom paper object.
//
// It panics if PMPaperCreateCustom is unavailable at run time;
// use [TryPMPaperCreateCustom] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1459322-pmpapercreatecustom
func PMPaperCreateCustom(printer uintptr, id corefoundation.CFStringRef, name corefoundation.CFStringRef, width float64, height float64, margins *PMPaperMargins, paperP *uintptr) int32 {
	result, callErr := TryPMPaperCreateCustom(printer, id, name, width, height, margins, paperP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPaperCreateLocalizedNameSymbol uintptr
var _pMPaperCreateLocalizedNameErr error

// TryPMPaperCreateLocalizedName is like [PMPaperCreateLocalizedName] but returns an error
// instead of panicking if PMPaperCreateLocalizedName is unavailable at run time.
func TryPMPaperCreateLocalizedName(paper uintptr, printer uintptr, paperName *corefoundation.CFStringRef) (int32, error) {
	if _pMPaperCreateLocalizedNameSymbol == 0 {
		return 0, symbolCallError("PMPaperCreateLocalizedName", "10.5", _pMPaperCreateLocalizedNameErr)
	}
	_r1 := appleffi.Call3(_pMPaperCreateLocalizedNameSymbol, paper, printer, uintptr(unsafe.Pointer(paperName)))
	return int32(_r1), nil
}

// PMPaperCreateLocalizedName obtains the localized name for a given paper.
//
// It panics if PMPaperCreateLocalizedName is unavailable at run time;
// use [TryPMPaperCreateLocalizedName] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1460981-pmpapercreatelocalizedname
func PMPaperCreateLocalizedName(paper uintptr, printer uintptr, paperName *corefoundation.CFStringRef) int32 {
	result, callErr := TryPMPaperCreateLocalizedName(paper, printer, paperName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPaperGetHeight func(paper uintptr, paperHeight *float64) int32
var _pMPaperGetHeightErr error

// TryPMPaperGetHeight is like [PMPaperGetHeight] but returns an error
// instead of panicking if PMPaperGetHeight is unavailable at run time.
func TryPMPaperGetHeight(paper uintptr, paperHeight []float64) (int32, error) {
	if _pMPaperGetHeight == nil {
		return 0, symbolCallError("PMPaperGetHeight", "10.3", _pMPaperGetHeightErr)
	}
	return _pMPaperGetHeight(paper, unsafe.SliceData(paperHeight)), nil
}

// PMPaperGetHeight obtains the height of the sheet of paper represented by a paper object.
//
// It panics if PMPaperGetHeight is unavailable at run time;
// use [TryPMPaperGetHeight] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1460389-pmpapergetheight
func PMPaperGetHeight(paper uintptr, paperHeight []float64) int32 {
	result, callErr := TryPMPaperGetHeight(paper, paperHeight)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPaperGetIDSymbol uintptr
var _pMPaperGetIDErr error

// TryPMPaperGetID is like [PMPaperGetID] but returns an error
// instead of panicking if PMPaperGetID is unavailable at run time.
func TryPMPaperGetID(paper uintptr, paperID *corefoundation.CFStringRef) (int32, error) {
	if _pMPaperGetIDSymbol == 0 {
		return 0, symbolCallError("PMPaperGetID", "10.3", _pMPaperGetIDErr)
	}
	_r1 := appleffi.Call2(_pMPaperGetIDSymbol, paper, uintptr(unsafe.Pointer(paperID)))
	return int32(_r1), nil
}

// PMPaperGetID obtains the identifier of a paper object.
//
// It panics if PMPaperGetID is unavailable at run time;
// use [TryPMPaperGetID] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1462910-pmpapergetid
func PMPaperGetID(paper uintptr, paperID *corefoundation.CFStringRef) int32 {
	result, callErr := TryPMPaperGetID(paper, paperID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPaperGetMarginsSymbol uintptr
var _pMPaperGetMarginsErr error

// TryPMPaperGetMargins is like [PMPaperGetMargins] but returns an error
// instead of panicking if PMPaperGetMargins is unavailable at run time.
func TryPMPaperGetMargins(paper uintptr, paperMargins *PMPaperMargins) (int32, error) {
	if _pMPaperGetMarginsSymbol == 0 {
		return 0, symbolCallError("PMPaperGetMargins", "10.3", _pMPaperGetMarginsErr)
	}
	_r1 := appleffi.Call2(_pMPaperGetMarginsSymbol, paper, uintptr(unsafe.Pointer(paperMargins)))
	return int32(_r1), nil
}

// PMPaperGetMargins obtains the margins describing the unprintable area of the sheet represented by a paper object.
//
// It panics if PMPaperGetMargins is unavailable at run time;
// use [TryPMPaperGetMargins] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1461994-pmpapergetmargins
func PMPaperGetMargins(paper uintptr, paperMargins *PMPaperMargins) int32 {
	result, callErr := TryPMPaperGetMargins(paper, paperMargins)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPaperGetPPDPaperNameSymbol uintptr
var _pMPaperGetPPDPaperNameErr error

// TryPMPaperGetPPDPaperName is like [PMPaperGetPPDPaperName] but returns an error
// instead of panicking if PMPaperGetPPDPaperName is unavailable at run time.
func TryPMPaperGetPPDPaperName(paper uintptr, paperName *corefoundation.CFStringRef) (int32, error) {
	if _pMPaperGetPPDPaperNameSymbol == 0 {
		return 0, symbolCallError("PMPaperGetPPDPaperName", "10.5", _pMPaperGetPPDPaperNameErr)
	}
	_r1 := appleffi.Call2(_pMPaperGetPPDPaperNameSymbol, paper, uintptr(unsafe.Pointer(paperName)))
	return int32(_r1), nil
}

// PMPaperGetPPDPaperName obtains the PPD paper name for a given paper.
//
// It panics if PMPaperGetPPDPaperName is unavailable at run time;
// use [TryPMPaperGetPPDPaperName] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1461039-pmpapergetppdpapername
func PMPaperGetPPDPaperName(paper uintptr, paperName *corefoundation.CFStringRef) int32 {
	result, callErr := TryPMPaperGetPPDPaperName(paper, paperName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPaperGetPrinterIDSymbol uintptr
var _pMPaperGetPrinterIDErr error

// TryPMPaperGetPrinterID is like [PMPaperGetPrinterID] but returns an error
// instead of panicking if PMPaperGetPrinterID is unavailable at run time.
func TryPMPaperGetPrinterID(paper uintptr, printerID *corefoundation.CFStringRef) (int32, error) {
	if _pMPaperGetPrinterIDSymbol == 0 {
		return 0, symbolCallError("PMPaperGetPrinterID", "10.5", _pMPaperGetPrinterIDErr)
	}
	_r1 := appleffi.Call2(_pMPaperGetPrinterIDSymbol, paper, uintptr(unsafe.Pointer(printerID)))
	return int32(_r1), nil
}

// PMPaperGetPrinterID obtains the printer ID of the printer to which a given paper corresponds.
//
// It panics if PMPaperGetPrinterID is unavailable at run time;
// use [TryPMPaperGetPrinterID] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1461737-pmpapergetprinterid
func PMPaperGetPrinterID(paper uintptr, printerID *corefoundation.CFStringRef) int32 {
	result, callErr := TryPMPaperGetPrinterID(paper, printerID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPaperGetWidth func(paper uintptr, paperWidth *float64) int32
var _pMPaperGetWidthErr error

// TryPMPaperGetWidth is like [PMPaperGetWidth] but returns an error
// instead of panicking if PMPaperGetWidth is unavailable at run time.
func TryPMPaperGetWidth(paper uintptr, paperWidth []float64) (int32, error) {
	if _pMPaperGetWidth == nil {
		return 0, symbolCallError("PMPaperGetWidth", "10.3", _pMPaperGetWidthErr)
	}
	return _pMPaperGetWidth(paper, unsafe.SliceData(paperWidth)), nil
}

// PMPaperGetWidth obtains the width of the sheet of paper represented by a paper object.
//
// It panics if PMPaperGetWidth is unavailable at run time;
// use [TryPMPaperGetWidth] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1459209-pmpapergetwidth
func PMPaperGetWidth(paper uintptr, paperWidth []float64) int32 {
	result, callErr := TryPMPaperGetWidth(paper, paperWidth)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPaperIsCustomSymbol uintptr
var _pMPaperIsCustomErr error

// TryPMPaperIsCustom is like [PMPaperIsCustom] but returns an error
// instead of panicking if PMPaperIsCustom is unavailable at run time.
func TryPMPaperIsCustom(paper uintptr) (bool, error) {
	if _pMPaperIsCustomSymbol == 0 {
		return false, symbolCallError("PMPaperIsCustom", "10.5", _pMPaperIsCustomErr)
	}
	_r1 := appleffi.Call1(_pMPaperIsCustomSymbol, paper)
	return byte(_r1) != 0, nil
}

// PMPaperIsCustom returns a Boolean value indicating whether a specified paper is a custom paper.
//
// It panics if PMPaperIsCustom is unavailable at run time;
// use [TryPMPaperIsCustom] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1459526-pmpaperiscustom
func PMPaperIsCustom(paper uintptr) bool {
	result, callErr := TryPMPaperIsCustom(paper)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPresetCopyName func(preset PMPreset, name *corefoundation.CFStringRef) int32
var _pMPresetCopyNameErr error

// TryPMPresetCopyName is like [PMPresetCopyName] but returns an error
// instead of panicking if PMPresetCopyName is unavailable at run time.
func TryPMPresetCopyName(preset PMPreset, name *corefoundation.CFStringRef) (int32, error) {
	if _pMPresetCopyName == nil {
		return 0, symbolCallError("PMPresetCopyName", "10.3", _pMPresetCopyNameErr)
	}
	return _pMPresetCopyName(preset, name), nil
}

// PMPresetCopyName obtains the localized name for a preset.
//
// It panics if PMPresetCopyName is unavailable at run time;
// use [TryPMPresetCopyName] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1460343-pmpresetcopyname
func PMPresetCopyName(preset PMPreset, name *corefoundation.CFStringRef) int32 {
	result, callErr := TryPMPresetCopyName(preset, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPresetCreatePrintSettings func(preset PMPreset, session PMPrintSession, printSettings *uintptr) int32
var _pMPresetCreatePrintSettingsErr error

// TryPMPresetCreatePrintSettings is like [PMPresetCreatePrintSettings] but returns an error
// instead of panicking if PMPresetCreatePrintSettings is unavailable at run time.
func TryPMPresetCreatePrintSettings(preset PMPreset, session PMPrintSession, printSettings *uintptr) (int32, error) {
	if _pMPresetCreatePrintSettings == nil {
		return 0, symbolCallError("PMPresetCreatePrintSettings", "10.3", _pMPresetCreatePrintSettingsErr)
	}
	return _pMPresetCreatePrintSettings(preset, session, printSettings), nil
}

// PMPresetCreatePrintSettings creates a print settings object with settings that correspond to a preset.
//
// It panics if PMPresetCreatePrintSettings is unavailable at run time;
// use [TryPMPresetCreatePrintSettings] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1463414-pmpresetcreateprintsettings
func PMPresetCreatePrintSettings(preset PMPreset, session PMPrintSession, printSettings *uintptr) int32 {
	result, callErr := TryPMPresetCreatePrintSettings(preset, session, printSettings)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPresetGetAttributes func(preset PMPreset, attributes *corefoundation.CFDictionaryRef) int32
var _pMPresetGetAttributesErr error

// TryPMPresetGetAttributes is like [PMPresetGetAttributes] but returns an error
// instead of panicking if PMPresetGetAttributes is unavailable at run time.
func TryPMPresetGetAttributes(preset PMPreset, attributes *corefoundation.CFDictionaryRef) (int32, error) {
	if _pMPresetGetAttributes == nil {
		return 0, symbolCallError("PMPresetGetAttributes", "10.3", _pMPresetGetAttributesErr)
	}
	return _pMPresetGetAttributes(preset, attributes), nil
}

// PMPresetGetAttributes obtains the attributes of a preset.
//
// It panics if PMPresetGetAttributes is unavailable at run time;
// use [TryPMPresetGetAttributes] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1459042-pmpresetgetattributes
func PMPresetGetAttributes(preset PMPreset, attributes *corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryPMPresetGetAttributes(preset, attributes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrintSettingsCopyAsDictionarySymbol uintptr
var _pMPrintSettingsCopyAsDictionaryErr error

// TryPMPrintSettingsCopyAsDictionary is like [PMPrintSettingsCopyAsDictionary] but returns an error
// instead of panicking if PMPrintSettingsCopyAsDictionary is unavailable at run time.
func TryPMPrintSettingsCopyAsDictionary(printSettings uintptr, settingsDictionary *corefoundation.CFDictionaryRef) (int32, error) {
	if _pMPrintSettingsCopyAsDictionarySymbol == 0 {
		return 0, symbolCallError("PMPrintSettingsCopyAsDictionary", "10.5", _pMPrintSettingsCopyAsDictionaryErr)
	}
	_r1 := appleffi.Call2(_pMPrintSettingsCopyAsDictionarySymbol, printSettings, uintptr(unsafe.Pointer(settingsDictionary)))
	return int32(_r1), nil
}

// PMPrintSettingsCopyAsDictionary creates a dictionary that contains the settings in a print settings object.
//
// It panics if PMPrintSettingsCopyAsDictionary is unavailable at run time;
// use [TryPMPrintSettingsCopyAsDictionary] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1459088-pmprintsettingscopyasdictionary
func PMPrintSettingsCopyAsDictionary(printSettings uintptr, settingsDictionary *corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryPMPrintSettingsCopyAsDictionary(printSettings, settingsDictionary)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrintSettingsCopyKeysSymbol uintptr
var _pMPrintSettingsCopyKeysErr error

// TryPMPrintSettingsCopyKeys is like [PMPrintSettingsCopyKeys] but returns an error
// instead of panicking if PMPrintSettingsCopyKeys is unavailable at run time.
func TryPMPrintSettingsCopyKeys(printSettings uintptr, settingsKeys *corefoundation.CFArrayRef) (int32, error) {
	if _pMPrintSettingsCopyKeysSymbol == 0 {
		return 0, symbolCallError("PMPrintSettingsCopyKeys", "10.5", _pMPrintSettingsCopyKeysErr)
	}
	_r1 := appleffi.Call2(_pMPrintSettingsCopyKeysSymbol, printSettings, uintptr(unsafe.Pointer(settingsKeys)))
	return int32(_r1), nil
}

// PMPrintSettingsCopyKeys obtains the keys for items in a print settings object.
//
// It panics if PMPrintSettingsCopyKeys is unavailable at run time;
// use [TryPMPrintSettingsCopyKeys] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1462730-pmprintsettingscopykeys
func PMPrintSettingsCopyKeys(printSettings uintptr, settingsKeys *corefoundation.CFArrayRef) int32 {
	result, callErr := TryPMPrintSettingsCopyKeys(printSettings, settingsKeys)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrintSettingsCreateDataRepresentationSymbol uintptr
var _pMPrintSettingsCreateDataRepresentationErr error

// TryPMPrintSettingsCreateDataRepresentation is like [PMPrintSettingsCreateDataRepresentation] but returns an error
// instead of panicking if PMPrintSettingsCreateDataRepresentation is unavailable at run time.
func TryPMPrintSettingsCreateDataRepresentation(printSettings uintptr, data *corefoundation.CFDataRef, format PMDataFormat) (int32, error) {
	if _pMPrintSettingsCreateDataRepresentationSymbol == 0 {
		return 0, symbolCallError("PMPrintSettingsCreateDataRepresentation", "10.5", _pMPrintSettingsCreateDataRepresentationErr)
	}
	_r1 := appleffi.Call3(_pMPrintSettingsCreateDataRepresentationSymbol, printSettings, uintptr(unsafe.Pointer(data)), uintptr(format))
	return int32(_r1), nil
}

// PMPrintSettingsCreateDataRepresentation creates a data representation of a print settings object.
//
// It panics if PMPrintSettingsCreateDataRepresentation is unavailable at run time;
// use [TryPMPrintSettingsCreateDataRepresentation] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1464570-pmprintsettingscreatedatareprese
func PMPrintSettingsCreateDataRepresentation(printSettings uintptr, data *corefoundation.CFDataRef, format PMDataFormat) int32 {
	result, callErr := TryPMPrintSettingsCreateDataRepresentation(printSettings, data, format)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrintSettingsCreateWithDataRepresentationSymbol uintptr
var _pMPrintSettingsCreateWithDataRepresentationErr error

// TryPMPrintSettingsCreateWithDataRepresentation is like [PMPrintSettingsCreateWithDataRepresentation] but returns an error
// instead of panicking if PMPrintSettingsCreateWithDataRepresentation is unavailable at run time.
func TryPMPrintSettingsCreateWithDataRepresentation(data corefoundation.CFDataRef, printSettings *uintptr) (int32, error) {
	if _pMPrintSettingsCreateWithDataRepresentationSymbol == 0 {
		return 0, symbolCallError("PMPrintSettingsCreateWithDataRepresentation", "10.5", _pMPrintSettingsCreateWithDataRepresentationErr)
	}
	_r1 := appleffi.Call2(_pMPrintSettingsCreateWithDataRepresentationSymbol, uintptr(data), uintptr(unsafe.Pointer(printSettings)))
	return int32(_r1), nil
}

// PMPrintSettingsCreateWithDataRepresentation creates a print settings object from a data representation.
//
// It panics if PMPrintSettingsCreateWithDataRepresentation is unavailable at run time;
// use [TryPMPrintSettingsCreateWithDataRepresentation] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1462203-pmprintsettingscreatewithdatarep
func PMPrintSettingsCreateWithDataRepresentation(data corefoundation.CFDataRef, printSettings *uintptr) int32 {
	result, callErr := TryPMPrintSettingsCreateWithDataRepresentation(data, printSettings)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrintSettingsGetJobNameSymbol uintptr
var _pMPrintSettingsGetJobNameErr error

// TryPMPrintSettingsGetJobName is like [PMPrintSettingsGetJobName] but returns an error
// instead of panicking if PMPrintSettingsGetJobName is unavailable at run time.
func TryPMPrintSettingsGetJobName(printSettings uintptr, name *corefoundation.CFStringRef) (int32, error) {
	if _pMPrintSettingsGetJobNameSymbol == 0 {
		return 0, symbolCallError("PMPrintSettingsGetJobName", "10.4", _pMPrintSettingsGetJobNameErr)
	}
	_r1 := appleffi.Call2(_pMPrintSettingsGetJobNameSymbol, printSettings, uintptr(unsafe.Pointer(name)))
	return int32(_r1), nil
}

// PMPrintSettingsGetJobName obtains the name of a print job.
//
// It panics if PMPrintSettingsGetJobName is unavailable at run time;
// use [TryPMPrintSettingsGetJobName] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1459233-pmprintsettingsgetjobname
func PMPrintSettingsGetJobName(printSettings uintptr, name *corefoundation.CFStringRef) int32 {
	result, callErr := TryPMPrintSettingsGetJobName(printSettings, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrintSettingsGetValueSymbol uintptr
var _pMPrintSettingsGetValueErr error

// TryPMPrintSettingsGetValue is like [PMPrintSettingsGetValue] but returns an error
// instead of panicking if PMPrintSettingsGetValue is unavailable at run time.
func TryPMPrintSettingsGetValue(printSettings uintptr, key corefoundation.CFStringRef, value *corefoundation.CFTypeRef) (int32, error) {
	if _pMPrintSettingsGetValueSymbol == 0 {
		return 0, symbolCallError("PMPrintSettingsGetValue", "10.4", _pMPrintSettingsGetValueErr)
	}
	_r1 := appleffi.Call3(_pMPrintSettingsGetValueSymbol, printSettings, uintptr(key), uintptr(unsafe.Pointer(value)))
	return int32(_r1), nil
}

// PMPrintSettingsGetValue obtains the value of a setting in a print settings object.
//
// It panics if PMPrintSettingsGetValue is unavailable at run time;
// use [TryPMPrintSettingsGetValue] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1460602-pmprintsettingsgetvalue
func PMPrintSettingsGetValue(printSettings uintptr, key corefoundation.CFStringRef, value *corefoundation.CFTypeRef) int32 {
	result, callErr := TryPMPrintSettingsGetValue(printSettings, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrintSettingsSetJobNameSymbol uintptr
var _pMPrintSettingsSetJobNameErr error

// TryPMPrintSettingsSetJobName is like [PMPrintSettingsSetJobName] but returns an error
// instead of panicking if PMPrintSettingsSetJobName is unavailable at run time.
func TryPMPrintSettingsSetJobName(printSettings uintptr, name corefoundation.CFStringRef) (int32, error) {
	if _pMPrintSettingsSetJobNameSymbol == 0 {
		return 0, symbolCallError("PMPrintSettingsSetJobName", "10.4", _pMPrintSettingsSetJobNameErr)
	}
	_r1 := appleffi.Call2(_pMPrintSettingsSetJobNameSymbol, printSettings, uintptr(name))
	return int32(_r1), nil
}

// PMPrintSettingsSetJobName specifies the name of a print job.
//
// It panics if PMPrintSettingsSetJobName is unavailable at run time;
// use [TryPMPrintSettingsSetJobName] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1460149-pmprintsettingssetjobname
func PMPrintSettingsSetJobName(printSettings uintptr, name corefoundation.CFStringRef) int32 {
	result, callErr := TryPMPrintSettingsSetJobName(printSettings, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrintSettingsSetValue func(printSettings uintptr, key corefoundation.CFStringRef, value corefoundation.CFTypeRef, locked bool) int32
var _pMPrintSettingsSetValueErr error

// TryPMPrintSettingsSetValue is like [PMPrintSettingsSetValue] but returns an error
// instead of panicking if PMPrintSettingsSetValue is unavailable at run time.
func TryPMPrintSettingsSetValue(printSettings uintptr, key corefoundation.CFStringRef, value corefoundation.CFTypeRef, locked bool) (int32, error) {
	if _pMPrintSettingsSetValue == nil {
		return 0, symbolCallError("PMPrintSettingsSetValue", "10.4", _pMPrintSettingsSetValueErr)
	}
	return _pMPrintSettingsSetValue(printSettings, key, value, locked), nil
}

// PMPrintSettingsSetValue stores the value of a setting in a print settings object.
//
// It panics if PMPrintSettingsSetValue is unavailable at run time;
// use [TryPMPrintSettingsSetValue] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1461697-pmprintsettingssetvalue
func PMPrintSettingsSetValue(printSettings uintptr, key corefoundation.CFStringRef, value corefoundation.CFTypeRef, locked bool) int32 {
	result, callErr := TryPMPrintSettingsSetValue(printSettings, key, value, locked)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrintSettingsToOptionsSymbol uintptr
var _pMPrintSettingsToOptionsErr error

// TryPMPrintSettingsToOptions is like [PMPrintSettingsToOptions] but returns an error
// instead of panicking if PMPrintSettingsToOptions is unavailable at run time.
func TryPMPrintSettingsToOptions(settings uintptr, options **byte) (int32, error) {
	if _pMPrintSettingsToOptionsSymbol == 0 {
		return 0, symbolCallError("PMPrintSettingsToOptions", "10.3", _pMPrintSettingsToOptionsErr)
	}
	_r1 := appleffi.Call2(_pMPrintSettingsToOptionsSymbol, settings, uintptr(unsafe.Pointer(options)))
	return int32(_r1), nil
}

// PMPrintSettingsToOptions converts print settings into a CUPS options string.
//
// It panics if PMPrintSettingsToOptions is unavailable at run time;
// use [TryPMPrintSettingsToOptions] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1459069-pmprintsettingstooptions
func PMPrintSettingsToOptions(settings uintptr, options **byte) int32 {
	result, callErr := TryPMPrintSettingsToOptions(settings, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrintSettingsToOptionsWithPrinterAndPageFormatSymbol uintptr
var _pMPrintSettingsToOptionsWithPrinterAndPageFormatErr error

// TryPMPrintSettingsToOptionsWithPrinterAndPageFormat is like [PMPrintSettingsToOptionsWithPrinterAndPageFormat] but returns an error
// instead of panicking if PMPrintSettingsToOptionsWithPrinterAndPageFormat is unavailable at run time.
func TryPMPrintSettingsToOptionsWithPrinterAndPageFormat(settings uintptr, printer uintptr, pageFormat uintptr, options **byte) (int32, error) {
	if _pMPrintSettingsToOptionsWithPrinterAndPageFormatSymbol == 0 {
		return 0, symbolCallError("PMPrintSettingsToOptionsWithPrinterAndPageFormat", "10.5", _pMPrintSettingsToOptionsWithPrinterAndPageFormatErr)
	}
	_r1 := appleffi.Call4(_pMPrintSettingsToOptionsWithPrinterAndPageFormatSymbol, settings, printer, pageFormat, uintptr(unsafe.Pointer(options)))
	return int32(_r1), nil
}

// PMPrintSettingsToOptionsWithPrinterAndPageFormat converts print settings and page format data into a CUPS options string for a specified printer.
//
// It panics if PMPrintSettingsToOptionsWithPrinterAndPageFormat is unavailable at run time;
// use [TryPMPrintSettingsToOptionsWithPrinterAndPageFormat] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1459435-pmprintsettingstooptionswithprin
func PMPrintSettingsToOptionsWithPrinterAndPageFormat(settings uintptr, printer uintptr, pageFormat uintptr, options **byte) int32 {
	result, callErr := TryPMPrintSettingsToOptionsWithPrinterAndPageFormat(settings, printer, pageFormat, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterCopyDescriptionURLSymbol uintptr
var _pMPrinterCopyDescriptionURLErr error

// TryPMPrinterCopyDescriptionURL is like [PMPrinterCopyDescriptionURL] but returns an error
// instead of panicking if PMPrinterCopyDescriptionURL is unavailable at run time.
func TryPMPrinterCopyDescriptionURL(printer uintptr, descriptionType corefoundation.CFStringRef, fileURL *corefoundation.CFURLRef) (int32, error) {
	if _pMPrinterCopyDescriptionURLSymbol == 0 {
		return 0, symbolCallError("PMPrinterCopyDescriptionURL", "10.4", _pMPrinterCopyDescriptionURLErr)
	}
	_r1 := appleffi.Call3(_pMPrinterCopyDescriptionURLSymbol, printer, uintptr(descriptionType), uintptr(unsafe.Pointer(fileURL)))
	return int32(_r1), nil
}

// PMPrinterCopyDescriptionURL obtains the URL of the description file for a given printer.
//
// It panics if PMPrinterCopyDescriptionURL is unavailable at run time;
// use [TryPMPrinterCopyDescriptionURL] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1459187-pmprintercopydescriptionurl
func PMPrinterCopyDescriptionURL(printer uintptr, descriptionType corefoundation.CFStringRef, fileURL *corefoundation.CFURLRef) int32 {
	result, callErr := TryPMPrinterCopyDescriptionURL(printer, descriptionType, fileURL)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterCopyDeviceURISymbol uintptr
var _pMPrinterCopyDeviceURIErr error

// TryPMPrinterCopyDeviceURI is like [PMPrinterCopyDeviceURI] but returns an error
// instead of panicking if PMPrinterCopyDeviceURI is unavailable at run time.
func TryPMPrinterCopyDeviceURI(printer uintptr, deviceURI *corefoundation.CFURLRef) (int32, error) {
	if _pMPrinterCopyDeviceURISymbol == 0 {
		return 0, symbolCallError("PMPrinterCopyDeviceURI", "10.4", _pMPrinterCopyDeviceURIErr)
	}
	_r1 := appleffi.Call2(_pMPrinterCopyDeviceURISymbol, printer, uintptr(unsafe.Pointer(deviceURI)))
	return int32(_r1), nil
}

// PMPrinterCopyDeviceURI obtains the device URI of a given printer.
//
// It panics if PMPrinterCopyDeviceURI is unavailable at run time;
// use [TryPMPrinterCopyDeviceURI] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1460543-pmprintercopydeviceuri
func PMPrinterCopyDeviceURI(printer uintptr, deviceURI *corefoundation.CFURLRef) int32 {
	result, callErr := TryPMPrinterCopyDeviceURI(printer, deviceURI)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterCopyHostNameSymbol uintptr
var _pMPrinterCopyHostNameErr error

// TryPMPrinterCopyHostName is like [PMPrinterCopyHostName] but returns an error
// instead of panicking if PMPrinterCopyHostName is unavailable at run time.
func TryPMPrinterCopyHostName(printer uintptr, hostNameP *corefoundation.CFStringRef) (int32, error) {
	if _pMPrinterCopyHostNameSymbol == 0 {
		return 0, symbolCallError("PMPrinterCopyHostName", "10.3", _pMPrinterCopyHostNameErr)
	}
	_r1 := appleffi.Call2(_pMPrinterCopyHostNameSymbol, printer, uintptr(unsafe.Pointer(hostNameP)))
	return int32(_r1), nil
}

// PMPrinterCopyHostName obtains the name of the server hosting the print queue for a given printer.
//
// It panics if PMPrinterCopyHostName is unavailable at run time;
// use [TryPMPrinterCopyHostName] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1462076-pmprintercopyhostname
func PMPrinterCopyHostName(printer uintptr, hostNameP *corefoundation.CFStringRef) int32 {
	result, callErr := TryPMPrinterCopyHostName(printer, hostNameP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterCopyPresetsSymbol uintptr
var _pMPrinterCopyPresetsErr error

// TryPMPrinterCopyPresets is like [PMPrinterCopyPresets] but returns an error
// instead of panicking if PMPrinterCopyPresets is unavailable at run time.
func TryPMPrinterCopyPresets(printer uintptr, presetList *corefoundation.CFArrayRef) (int32, error) {
	if _pMPrinterCopyPresetsSymbol == 0 {
		return 0, symbolCallError("PMPrinterCopyPresets", "10.3", _pMPrinterCopyPresetsErr)
	}
	_r1 := appleffi.Call2(_pMPrinterCopyPresetsSymbol, printer, uintptr(unsafe.Pointer(presetList)))
	return int32(_r1), nil
}

// PMPrinterCopyPresets obtains a list of print settings presets for a printer.
//
// It panics if PMPrinterCopyPresets is unavailable at run time;
// use [TryPMPrinterCopyPresets] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1459117-pmprintercopypresets
func PMPrinterCopyPresets(printer uintptr, presetList *corefoundation.CFArrayRef) int32 {
	result, callErr := TryPMPrinterCopyPresets(printer, presetList)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterCopyStateSymbol uintptr
var _pMPrinterCopyStateErr error

// TryPMPrinterCopyState is like [PMPrinterCopyState] but returns an error
// instead of panicking if PMPrinterCopyState is unavailable at run time.
func TryPMPrinterCopyState(printer uintptr, stateDict *corefoundation.CFDictionaryRef) (int32, error) {
	if _pMPrinterCopyStateSymbol == 0 {
		return 0, symbolCallError("PMPrinterCopyState", "10.6", _pMPrinterCopyStateErr)
	}
	_r1 := appleffi.Call2(_pMPrinterCopyStateSymbol, printer, uintptr(unsafe.Pointer(stateDict)))
	return int32(_r1), nil
}

// PMPrinterCopyState.
//
// It panics if PMPrinterCopyState is unavailable at run time;
// use [TryPMPrinterCopyState] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/1460381-pmprintercopystate
func PMPrinterCopyState(printer uintptr, stateDict *corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryPMPrinterCopyState(printer, stateDict)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterCreateFromPrinterIDSymbol uintptr
var _pMPrinterCreateFromPrinterIDErr error

// TryPMPrinterCreateFromPrinterID is like [PMPrinterCreateFromPrinterID] but returns an error
// instead of panicking if PMPrinterCreateFromPrinterID is unavailable at run time.
func TryPMPrinterCreateFromPrinterID(printerID corefoundation.CFStringRef) (uintptr, error) {
	if _pMPrinterCreateFromPrinterIDSymbol == 0 {
		return 0, symbolCallError("PMPrinterCreateFromPrinterID", "10.4", _pMPrinterCreateFromPrinterIDErr)
	}
	_r1 := appleffi.Call1(_pMPrinterCreateFromPrinterIDSymbol, uintptr(printerID))
	return _r1, nil
}

// PMPrinterCreateFromPrinterID creates a printer object from a print queue identifier.
//
// It panics if PMPrinterCreateFromPrinterID is unavailable at run time;
// use [TryPMPrinterCreateFromPrinterID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1461363-pmprintercreatefromprinterid
func PMPrinterCreateFromPrinterID(printerID corefoundation.CFStringRef) uintptr {
	result, callErr := TryPMPrinterCreateFromPrinterID(printerID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterGetCommInfoSymbol uintptr
var _pMPrinterGetCommInfoErr error

// TryPMPrinterGetCommInfo is like [PMPrinterGetCommInfo] but returns an error
// instead of panicking if PMPrinterGetCommInfo is unavailable at run time.
func TryPMPrinterGetCommInfo(printer uintptr, supportsControlCharRangeP *bool, supportsEightBitP *bool) (int32, error) {
	if _pMPrinterGetCommInfoSymbol == 0 {
		return 0, symbolCallError("PMPrinterGetCommInfo", "10.3", _pMPrinterGetCommInfoErr)
	}
	_r1 := appleffi.Call3(_pMPrinterGetCommInfoSymbol, printer, uintptr(unsafe.Pointer(supportsControlCharRangeP)), uintptr(unsafe.Pointer(supportsEightBitP)))
	return int32(_r1), nil
}

// PMPrinterGetCommInfo obtains information about the communication channel for a printer.
//
// It panics if PMPrinterGetCommInfo is unavailable at run time;
// use [TryPMPrinterGetCommInfo] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1461069-pmprintergetcomminfo
func PMPrinterGetCommInfo(printer uintptr, supportsControlCharRangeP *bool, supportsEightBitP *bool) int32 {
	result, callErr := TryPMPrinterGetCommInfo(printer, supportsControlCharRangeP, supportsEightBitP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterGetDriverCreatorSymbol uintptr
var _pMPrinterGetDriverCreatorErr error

// TryPMPrinterGetDriverCreator is like [PMPrinterGetDriverCreator] but returns an error
// instead of panicking if PMPrinterGetDriverCreator is unavailable at run time.
func TryPMPrinterGetDriverCreator(printer uintptr, creator *uint32) (int32, error) {
	if _pMPrinterGetDriverCreatorSymbol == 0 {
		return 0, symbolCallError("PMPrinterGetDriverCreator", "10.0", _pMPrinterGetDriverCreatorErr)
	}
	_r1 := appleffi.Call2(_pMPrinterGetDriverCreatorSymbol, printer, uintptr(unsafe.Pointer(creator)))
	return int32(_r1), nil
}

// PMPrinterGetDriverCreator obtains the creator of the driver associated with the specified printer.
//
// It panics if PMPrinterGetDriverCreator is unavailable at run time;
// use [TryPMPrinterGetDriverCreator] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1459107-pmprintergetdrivercreator
func PMPrinterGetDriverCreator(printer uintptr, creator *uint32) int32 {
	result, callErr := TryPMPrinterGetDriverCreator(printer, creator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterGetDriverReleaseInfoSymbol uintptr
var _pMPrinterGetDriverReleaseInfoErr error

// TryPMPrinterGetDriverReleaseInfo is like [PMPrinterGetDriverReleaseInfo] but returns an error
// instead of panicking if PMPrinterGetDriverReleaseInfo is unavailable at run time.
func TryPMPrinterGetDriverReleaseInfo(printer uintptr, release *uintptr) (int32, error) {
	if _pMPrinterGetDriverReleaseInfoSymbol == 0 {
		return 0, symbolCallError("PMPrinterGetDriverReleaseInfo", "10.0", _pMPrinterGetDriverReleaseInfoErr)
	}
	_r1 := appleffi.Call2(_pMPrinterGetDriverReleaseInfoSymbol, printer, uintptr(unsafe.Pointer(release)))
	return int32(_r1), nil
}

// PMPrinterGetDriverReleaseInfo obtains version information for the driver associated with the specified printer.
//
// It panics if PMPrinterGetDriverReleaseInfo is unavailable at run time;
// use [TryPMPrinterGetDriverReleaseInfo] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1464149-pmprintergetdriverreleaseinfo
func PMPrinterGetDriverReleaseInfo(printer uintptr, release *uintptr) int32 {
	result, callErr := TryPMPrinterGetDriverReleaseInfo(printer, release)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterGetIDSymbol uintptr
var _pMPrinterGetIDErr error

// TryPMPrinterGetID is like [PMPrinterGetID] but returns an error
// instead of panicking if PMPrinterGetID is unavailable at run time.
func TryPMPrinterGetID(printer uintptr) (corefoundation.CFStringRef, error) {
	if _pMPrinterGetIDSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("PMPrinterGetID", "10.2", _pMPrinterGetIDErr)
	}
	_r1 := appleffi.Call1(_pMPrinterGetIDSymbol, printer)
	return corefoundation.CFStringRef(_r1), nil
}

// PMPrinterGetID returns the unique identifier of a printer.
//
// It panics if PMPrinterGetID is unavailable at run time;
// use [TryPMPrinterGetID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1459606-pmprintergetid
func PMPrinterGetID(printer uintptr) corefoundation.CFStringRef {
	result, callErr := TryPMPrinterGetID(printer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterGetIndexedPrinterResolutionSymbol uintptr
var _pMPrinterGetIndexedPrinterResolutionErr error

// TryPMPrinterGetIndexedPrinterResolution is like [PMPrinterGetIndexedPrinterResolution] but returns an error
// instead of panicking if PMPrinterGetIndexedPrinterResolution is unavailable at run time.
func TryPMPrinterGetIndexedPrinterResolution(printer uintptr, index uint32, resolutionP *PMResolution) (int32, error) {
	if _pMPrinterGetIndexedPrinterResolutionSymbol == 0 {
		return 0, symbolCallError("PMPrinterGetIndexedPrinterResolution", "10.0", _pMPrinterGetIndexedPrinterResolutionErr)
	}
	_r1 := appleffi.Call3(_pMPrinterGetIndexedPrinterResolutionSymbol, printer, uintptr(index), uintptr(unsafe.Pointer(resolutionP)))
	return int32(_r1), nil
}

// PMPrinterGetIndexedPrinterResolution obtains a resolution setting based on an index into the range of settings supported by the specified printer.
//
// It panics if PMPrinterGetIndexedPrinterResolution is unavailable at run time;
// use [TryPMPrinterGetIndexedPrinterResolution] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1464490-pmprintergetindexedprinterresolu
func PMPrinterGetIndexedPrinterResolution(printer uintptr, index uint32, resolutionP *PMResolution) int32 {
	result, callErr := TryPMPrinterGetIndexedPrinterResolution(printer, index, resolutionP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterGetLanguageInfoSymbol uintptr
var _pMPrinterGetLanguageInfoErr error

// TryPMPrinterGetLanguageInfo is like [PMPrinterGetLanguageInfo] but returns an error
// instead of panicking if PMPrinterGetLanguageInfo is unavailable at run time.
func TryPMPrinterGetLanguageInfo(printer uintptr, info *PMLanguageInfo) (int32, error) {
	if _pMPrinterGetLanguageInfoSymbol == 0 {
		return 0, symbolCallError("PMPrinterGetLanguageInfo", "10.0", _pMPrinterGetLanguageInfoErr)
	}
	_r1 := appleffi.Call2(_pMPrinterGetLanguageInfoSymbol, printer, uintptr(unsafe.Pointer(info)))
	return int32(_r1), nil
}

// PMPrinterGetLanguageInfo obtains information about the imaging language for the specified printer.
//
// It panics if PMPrinterGetLanguageInfo is unavailable at run time;
// use [TryPMPrinterGetLanguageInfo] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1458956-pmprintergetlanguageinfo
func PMPrinterGetLanguageInfo(printer uintptr, info *PMLanguageInfo) int32 {
	result, callErr := TryPMPrinterGetLanguageInfo(printer, info)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterGetLocationSymbol uintptr
var _pMPrinterGetLocationErr error

// TryPMPrinterGetLocation is like [PMPrinterGetLocation] but returns an error
// instead of panicking if PMPrinterGetLocation is unavailable at run time.
func TryPMPrinterGetLocation(printer uintptr) (corefoundation.CFStringRef, error) {
	if _pMPrinterGetLocationSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("PMPrinterGetLocation", "10.2", _pMPrinterGetLocationErr)
	}
	_r1 := appleffi.Call1(_pMPrinterGetLocationSymbol, printer)
	return corefoundation.CFStringRef(_r1), nil
}

// PMPrinterGetLocation returns the location of a printer.
//
// It panics if PMPrinterGetLocation is unavailable at run time;
// use [TryPMPrinterGetLocation] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1461467-pmprintergetlocation
func PMPrinterGetLocation(printer uintptr) corefoundation.CFStringRef {
	result, callErr := TryPMPrinterGetLocation(printer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterGetMakeAndModelNameSymbol uintptr
var _pMPrinterGetMakeAndModelNameErr error

// TryPMPrinterGetMakeAndModelName is like [PMPrinterGetMakeAndModelName] but returns an error
// instead of panicking if PMPrinterGetMakeAndModelName is unavailable at run time.
func TryPMPrinterGetMakeAndModelName(printer uintptr, makeAndModel *corefoundation.CFStringRef) (int32, error) {
	if _pMPrinterGetMakeAndModelNameSymbol == 0 {
		return 0, symbolCallError("PMPrinterGetMakeAndModelName", "10.2", _pMPrinterGetMakeAndModelNameErr)
	}
	_r1 := appleffi.Call2(_pMPrinterGetMakeAndModelNameSymbol, printer, uintptr(unsafe.Pointer(makeAndModel)))
	return int32(_r1), nil
}

// PMPrinterGetMakeAndModelName obtains the manufacturer and model name of the specified printer.
//
// It panics if PMPrinterGetMakeAndModelName is unavailable at run time;
// use [TryPMPrinterGetMakeAndModelName] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1463347-pmprintergetmakeandmodelname
func PMPrinterGetMakeAndModelName(printer uintptr, makeAndModel *corefoundation.CFStringRef) int32 {
	result, callErr := TryPMPrinterGetMakeAndModelName(printer, makeAndModel)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterGetMimeTypesSymbol uintptr
var _pMPrinterGetMimeTypesErr error

// TryPMPrinterGetMimeTypes is like [PMPrinterGetMimeTypes] but returns an error
// instead of panicking if PMPrinterGetMimeTypes is unavailable at run time.
func TryPMPrinterGetMimeTypes(printer uintptr, settings uintptr, mimeTypes *corefoundation.CFArrayRef) (int32, error) {
	if _pMPrinterGetMimeTypesSymbol == 0 {
		return 0, symbolCallError("PMPrinterGetMimeTypes", "10.3", _pMPrinterGetMimeTypesErr)
	}
	_r1 := appleffi.Call3(_pMPrinterGetMimeTypesSymbol, printer, settings, uintptr(unsafe.Pointer(mimeTypes)))
	return int32(_r1), nil
}

// PMPrinterGetMimeTypes obtains a list of MIME content types supported by a printer using the specified print settings.
//
// It panics if PMPrinterGetMimeTypes is unavailable at run time;
// use [TryPMPrinterGetMimeTypes] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1460125-pmprintergetmimetypes
func PMPrinterGetMimeTypes(printer uintptr, settings uintptr, mimeTypes *corefoundation.CFArrayRef) int32 {
	result, callErr := TryPMPrinterGetMimeTypes(printer, settings, mimeTypes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterGetNameSymbol uintptr
var _pMPrinterGetNameErr error

// TryPMPrinterGetName is like [PMPrinterGetName] but returns an error
// instead of panicking if PMPrinterGetName is unavailable at run time.
func TryPMPrinterGetName(printer uintptr) (corefoundation.CFStringRef, error) {
	if _pMPrinterGetNameSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("PMPrinterGetName", "10.2", _pMPrinterGetNameErr)
	}
	_r1 := appleffi.Call1(_pMPrinterGetNameSymbol, printer)
	return corefoundation.CFStringRef(_r1), nil
}

// PMPrinterGetName returns the human-readable name of a printer.
//
// It panics if PMPrinterGetName is unavailable at run time;
// use [TryPMPrinterGetName] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1459018-pmprintergetname
func PMPrinterGetName(printer uintptr) corefoundation.CFStringRef {
	result, callErr := TryPMPrinterGetName(printer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterGetOutputResolutionSymbol uintptr
var _pMPrinterGetOutputResolutionErr error

// TryPMPrinterGetOutputResolution is like [PMPrinterGetOutputResolution] but returns an error
// instead of panicking if PMPrinterGetOutputResolution is unavailable at run time.
func TryPMPrinterGetOutputResolution(printer uintptr, printSettings uintptr, resolutionP *PMResolution) (int32, error) {
	if _pMPrinterGetOutputResolutionSymbol == 0 {
		return 0, symbolCallError("PMPrinterGetOutputResolution", "10.5", _pMPrinterGetOutputResolutionErr)
	}
	_r1 := appleffi.Call3(_pMPrinterGetOutputResolutionSymbol, printer, printSettings, uintptr(unsafe.Pointer(resolutionP)))
	return int32(_r1), nil
}

// PMPrinterGetOutputResolution obtains the printer hardware output resolution for the specified print settings.
//
// It panics if PMPrinterGetOutputResolution is unavailable at run time;
// use [TryPMPrinterGetOutputResolution] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1459076-pmprintergetoutputresolution
func PMPrinterGetOutputResolution(printer uintptr, printSettings uintptr, resolutionP *PMResolution) int32 {
	result, callErr := TryPMPrinterGetOutputResolution(printer, printSettings, resolutionP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterGetPaperListSymbol uintptr
var _pMPrinterGetPaperListErr error

// TryPMPrinterGetPaperList is like [PMPrinterGetPaperList] but returns an error
// instead of panicking if PMPrinterGetPaperList is unavailable at run time.
func TryPMPrinterGetPaperList(printer uintptr, paperList *corefoundation.CFArrayRef) (int32, error) {
	if _pMPrinterGetPaperListSymbol == 0 {
		return 0, symbolCallError("PMPrinterGetPaperList", "10.3", _pMPrinterGetPaperListErr)
	}
	_r1 := appleffi.Call2(_pMPrinterGetPaperListSymbol, printer, uintptr(unsafe.Pointer(paperList)))
	return int32(_r1), nil
}

// PMPrinterGetPaperList obtains the list of papers available for a printer.
//
// It panics if PMPrinterGetPaperList is unavailable at run time;
// use [TryPMPrinterGetPaperList] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1460088-pmprintergetpaperlist
func PMPrinterGetPaperList(printer uintptr, paperList *corefoundation.CFArrayRef) int32 {
	result, callErr := TryPMPrinterGetPaperList(printer, paperList)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterGetPrinterResolutionCountSymbol uintptr
var _pMPrinterGetPrinterResolutionCountErr error

// TryPMPrinterGetPrinterResolutionCount is like [PMPrinterGetPrinterResolutionCount] but returns an error
// instead of panicking if PMPrinterGetPrinterResolutionCount is unavailable at run time.
func TryPMPrinterGetPrinterResolutionCount(printer uintptr, countP *uint32) (int32, error) {
	if _pMPrinterGetPrinterResolutionCountSymbol == 0 {
		return 0, symbolCallError("PMPrinterGetPrinterResolutionCount", "10.0", _pMPrinterGetPrinterResolutionCountErr)
	}
	_r1 := appleffi.Call2(_pMPrinterGetPrinterResolutionCountSymbol, printer, uintptr(unsafe.Pointer(countP)))
	return int32(_r1), nil
}

// PMPrinterGetPrinterResolutionCount obtains the number of resolution settings supported by the specified printer.
//
// It panics if PMPrinterGetPrinterResolutionCount is unavailable at run time;
// use [TryPMPrinterGetPrinterResolutionCount] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1462004-pmprintergetprinterresolutioncou
func PMPrinterGetPrinterResolutionCount(printer uintptr, countP *uint32) int32 {
	result, callErr := TryPMPrinterGetPrinterResolutionCount(printer, countP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterGetStateSymbol uintptr
var _pMPrinterGetStateErr error

// TryPMPrinterGetState is like [PMPrinterGetState] but returns an error
// instead of panicking if PMPrinterGetState is unavailable at run time.
func TryPMPrinterGetState(printer uintptr, state *PMPrinterState) (int32, error) {
	if _pMPrinterGetStateSymbol == 0 {
		return 0, symbolCallError("PMPrinterGetState", "10.2", _pMPrinterGetStateErr)
	}
	_r1 := appleffi.Call2(_pMPrinterGetStateSymbol, printer, uintptr(unsafe.Pointer(state)))
	return int32(_r1), nil
}

// PMPrinterGetState obtains the current state of the print queue for a printer.
//
// It panics if PMPrinterGetState is unavailable at run time;
// use [TryPMPrinterGetState] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1462954-pmprintergetstate
func PMPrinterGetState(printer uintptr, state *PMPrinterState) int32 {
	result, callErr := TryPMPrinterGetState(printer, state)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterIsDefaultSymbol uintptr
var _pMPrinterIsDefaultErr error

// TryPMPrinterIsDefault is like [PMPrinterIsDefault] but returns an error
// instead of panicking if PMPrinterIsDefault is unavailable at run time.
func TryPMPrinterIsDefault(printer uintptr) (bool, error) {
	if _pMPrinterIsDefaultSymbol == 0 {
		return false, symbolCallError("PMPrinterIsDefault", "10.2", _pMPrinterIsDefaultErr)
	}
	_r1 := appleffi.Call1(_pMPrinterIsDefaultSymbol, printer)
	return byte(_r1) != 0, nil
}

// PMPrinterIsDefault returns a Boolean value indicating whether a printer is the default printer for the current user.
//
// It panics if PMPrinterIsDefault is unavailable at run time;
// use [TryPMPrinterIsDefault] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1459030-pmprinterisdefault
func PMPrinterIsDefault(printer uintptr) bool {
	result, callErr := TryPMPrinterIsDefault(printer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterIsFavoriteSymbol uintptr
var _pMPrinterIsFavoriteErr error

// TryPMPrinterIsFavorite is like [PMPrinterIsFavorite] but returns an error
// instead of panicking if PMPrinterIsFavorite is unavailable at run time.
func TryPMPrinterIsFavorite(printer uintptr) (bool, error) {
	if _pMPrinterIsFavoriteSymbol == 0 {
		return false, symbolCallError("PMPrinterIsFavorite", "10.2", _pMPrinterIsFavoriteErr)
	}
	_r1 := appleffi.Call1(_pMPrinterIsFavoriteSymbol, printer)
	return byte(_r1) != 0, nil
}

// PMPrinterIsFavorite returns a Boolean value indicating whether a printer is in the user’s list of favorite printers.
//
// It panics if PMPrinterIsFavorite is unavailable at run time;
// use [TryPMPrinterIsFavorite] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1462074-pmprinterisfavorite
func PMPrinterIsFavorite(printer uintptr) bool {
	result, callErr := TryPMPrinterIsFavorite(printer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterIsPostScriptCapableSymbol uintptr
var _pMPrinterIsPostScriptCapableErr error

// TryPMPrinterIsPostScriptCapable is like [PMPrinterIsPostScriptCapable] but returns an error
// instead of panicking if PMPrinterIsPostScriptCapable is unavailable at run time.
func TryPMPrinterIsPostScriptCapable(printer uintptr) (bool, error) {
	if _pMPrinterIsPostScriptCapableSymbol == 0 {
		return false, symbolCallError("PMPrinterIsPostScriptCapable", "10.2", _pMPrinterIsPostScriptCapableErr)
	}
	_r1 := appleffi.Call1(_pMPrinterIsPostScriptCapableSymbol, printer)
	return byte(_r1) != 0, nil
}

// PMPrinterIsPostScriptCapable returns a Boolean value indicating whether a printer is PostScript capable.
//
// It panics if PMPrinterIsPostScriptCapable is unavailable at run time;
// use [TryPMPrinterIsPostScriptCapable] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1464168-pmprinterispostscriptcapable
func PMPrinterIsPostScriptCapable(printer uintptr) bool {
	result, callErr := TryPMPrinterIsPostScriptCapable(printer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterIsPostScriptPrinterSymbol uintptr
var _pMPrinterIsPostScriptPrinterErr error

// TryPMPrinterIsPostScriptPrinter is like [PMPrinterIsPostScriptPrinter] but returns an error
// instead of panicking if PMPrinterIsPostScriptPrinter is unavailable at run time.
func TryPMPrinterIsPostScriptPrinter(printer uintptr, isPSPrinter *bool) (int32, error) {
	if _pMPrinterIsPostScriptPrinterSymbol == 0 {
		return 0, symbolCallError("PMPrinterIsPostScriptPrinter", "10.5", _pMPrinterIsPostScriptPrinterErr)
	}
	_r1 := appleffi.Call2(_pMPrinterIsPostScriptPrinterSymbol, printer, uintptr(unsafe.Pointer(isPSPrinter)))
	return int32(_r1), nil
}

// PMPrinterIsPostScriptPrinter determines whether a printer is a PostScript printer.
//
// It panics if PMPrinterIsPostScriptPrinter is unavailable at run time;
// use [TryPMPrinterIsPostScriptPrinter] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1462257-pmprinterispostscriptprinter
func PMPrinterIsPostScriptPrinter(printer uintptr, isPSPrinter *bool) int32 {
	result, callErr := TryPMPrinterIsPostScriptPrinter(printer, isPSPrinter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterIsRemoteSymbol uintptr
var _pMPrinterIsRemoteErr error

// TryPMPrinterIsRemote is like [PMPrinterIsRemote] but returns an error
// instead of panicking if PMPrinterIsRemote is unavailable at run time.
func TryPMPrinterIsRemote(printer uintptr, isRemoteP *bool) (int32, error) {
	if _pMPrinterIsRemoteSymbol == 0 {
		return 0, symbolCallError("PMPrinterIsRemote", "10.3", _pMPrinterIsRemoteErr)
	}
	_r1 := appleffi.Call2(_pMPrinterIsRemoteSymbol, printer, uintptr(unsafe.Pointer(isRemoteP)))
	return int32(_r1), nil
}

// PMPrinterIsRemote indicates whether a printer is hosted by a remote print server.
//
// It panics if PMPrinterIsRemote is unavailable at run time;
// use [TryPMPrinterIsRemote] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1461377-pmprinterisremote
func PMPrinterIsRemote(printer uintptr, isRemoteP *bool) int32 {
	result, callErr := TryPMPrinterIsRemote(printer, isRemoteP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterPrintWithFileSymbol uintptr
var _pMPrinterPrintWithFileErr error

// TryPMPrinterPrintWithFile is like [PMPrinterPrintWithFile] but returns an error
// instead of panicking if PMPrinterPrintWithFile is unavailable at run time.
func TryPMPrinterPrintWithFile(printer uintptr, settings uintptr, format uintptr, mimeType corefoundation.CFStringRef, fileURL corefoundation.CFURLRef) (int32, error) {
	if _pMPrinterPrintWithFileSymbol == 0 {
		return 0, symbolCallError("PMPrinterPrintWithFile", "10.3", _pMPrinterPrintWithFileErr)
	}
	_r1 := appleffi.Call5(_pMPrinterPrintWithFileSymbol, printer, settings, format, uintptr(mimeType), uintptr(fileURL))
	return int32(_r1), nil
}

// PMPrinterPrintWithFile submits a print job to a specified printer using a file that contains print data.
//
// It panics if PMPrinterPrintWithFile is unavailable at run time;
// use [TryPMPrinterPrintWithFile] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1464600-pmprinterprintwithfile
func PMPrinterPrintWithFile(printer uintptr, settings uintptr, format uintptr, mimeType corefoundation.CFStringRef, fileURL corefoundation.CFURLRef) int32 {
	result, callErr := TryPMPrinterPrintWithFile(printer, settings, format, mimeType, fileURL)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterPrintWithProviderSymbol uintptr
var _pMPrinterPrintWithProviderErr error

// TryPMPrinterPrintWithProvider is like [PMPrinterPrintWithProvider] but returns an error
// instead of panicking if PMPrinterPrintWithProvider is unavailable at run time.
func TryPMPrinterPrintWithProvider(printer uintptr, settings uintptr, format uintptr, mimeType corefoundation.CFStringRef, provider coregraphics.CGDataProviderRef) (int32, error) {
	if _pMPrinterPrintWithProviderSymbol == 0 {
		return 0, symbolCallError("PMPrinterPrintWithProvider", "10.3", _pMPrinterPrintWithProviderErr)
	}
	_r1 := appleffi.Call5(_pMPrinterPrintWithProviderSymbol, printer, settings, format, uintptr(mimeType), uintptr(provider))
	return int32(_r1), nil
}

// PMPrinterPrintWithProvider submits a print job to a specified printer using a Quartz data provider to obtain the print data.
//
// It panics if PMPrinterPrintWithProvider is unavailable at run time;
// use [TryPMPrinterPrintWithProvider] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1461110-pmprinterprintwithprovider
func PMPrinterPrintWithProvider(printer uintptr, settings uintptr, format uintptr, mimeType corefoundation.CFStringRef, provider coregraphics.CGDataProviderRef) int32 {
	result, callErr := TryPMPrinterPrintWithProvider(printer, settings, format, mimeType, provider)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterSendCommandSymbol uintptr
var _pMPrinterSendCommandErr error

// TryPMPrinterSendCommand is like [PMPrinterSendCommand] but returns an error
// instead of panicking if PMPrinterSendCommand is unavailable at run time.
func TryPMPrinterSendCommand(printer uintptr, commandString corefoundation.CFStringRef, jobTitle corefoundation.CFStringRef, options corefoundation.CFDictionaryRef) (int32, error) {
	if _pMPrinterSendCommandSymbol == 0 {
		return 0, symbolCallError("PMPrinterSendCommand", "10.6", _pMPrinterSendCommandErr)
	}
	_r1 := appleffi.Call4(_pMPrinterSendCommandSymbol, printer, uintptr(commandString), uintptr(jobTitle), uintptr(options))
	return int32(_r1), nil
}

// PMPrinterSendCommand.
//
// It panics if PMPrinterSendCommand is unavailable at run time;
// use [TryPMPrinterSendCommand] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/1463872-pmprintersendcommand
func PMPrinterSendCommand(printer uintptr, commandString corefoundation.CFStringRef, jobTitle corefoundation.CFStringRef, options corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryPMPrinterSendCommand(printer, commandString, jobTitle, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterSetDefaultSymbol uintptr
var _pMPrinterSetDefaultErr error

// TryPMPrinterSetDefault is like [PMPrinterSetDefault] but returns an error
// instead of panicking if PMPrinterSetDefault is unavailable at run time.
func TryPMPrinterSetDefault(printer uintptr) (int32, error) {
	if _pMPrinterSetDefaultSymbol == 0 {
		return 0, symbolCallError("PMPrinterSetDefault", "10.5", _pMPrinterSetDefaultErr)
	}
	_r1 := appleffi.Call1(_pMPrinterSetDefaultSymbol, printer)
	return int32(_r1), nil
}

// PMPrinterSetDefault sets the default printer for the current user.
//
// It panics if PMPrinterSetDefault is unavailable at run time;
// use [TryPMPrinterSetDefault] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1461118-pmprintersetdefault
func PMPrinterSetDefault(printer uintptr) int32 {
	result, callErr := TryPMPrinterSetDefault(printer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterSetOutputResolutionSymbol uintptr
var _pMPrinterSetOutputResolutionErr error

// TryPMPrinterSetOutputResolution is like [PMPrinterSetOutputResolution] but returns an error
// instead of panicking if PMPrinterSetOutputResolution is unavailable at run time.
func TryPMPrinterSetOutputResolution(printer uintptr, printSettings uintptr, resolutionP *PMResolution) (int32, error) {
	if _pMPrinterSetOutputResolutionSymbol == 0 {
		return 0, symbolCallError("PMPrinterSetOutputResolution", "10.5", _pMPrinterSetOutputResolutionErr)
	}
	_r1 := appleffi.Call3(_pMPrinterSetOutputResolutionSymbol, printer, printSettings, uintptr(unsafe.Pointer(resolutionP)))
	return int32(_r1), nil
}

// PMPrinterSetOutputResolution sets the print settings to reflect the specified printer hardware output resolution.
//
// It panics if PMPrinterSetOutputResolution is unavailable at run time;
// use [TryPMPrinterSetOutputResolution] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1459931-pmprintersetoutputresolution
func PMPrinterSetOutputResolution(printer uintptr, printSettings uintptr, resolutionP *PMResolution) int32 {
	result, callErr := TryPMPrinterSetOutputResolution(printer, printSettings, resolutionP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMPrinterWritePostScriptToURLSymbol uintptr
var _pMPrinterWritePostScriptToURLErr error

// TryPMPrinterWritePostScriptToURL is like [PMPrinterWritePostScriptToURL] but returns an error
// instead of panicking if PMPrinterWritePostScriptToURL is unavailable at run time.
func TryPMPrinterWritePostScriptToURL(printer uintptr, settings uintptr, format uintptr, mimeType corefoundation.CFStringRef, sourceFileURL corefoundation.CFURLRef, destinationFileURL corefoundation.CFURLRef) (int32, error) {
	if _pMPrinterWritePostScriptToURLSymbol == 0 {
		return 0, symbolCallError("PMPrinterWritePostScriptToURL", "10.5", _pMPrinterWritePostScriptToURLErr)
	}
	_r1 := appleffi.Call6(_pMPrinterWritePostScriptToURLSymbol, printer, settings, format, uintptr(mimeType), uintptr(sourceFileURL), uintptr(destinationFileURL))
	return int32(_r1), nil
}

// PMPrinterWritePostScriptToURL converts an input file of the specified MIME type to printer-ready PostScript for a destination printer.
//
// It panics if PMPrinterWritePostScriptToURL is unavailable at run time;
// use [TryPMPrinterWritePostScriptToURL] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 10.13.
//
// See: https://developer.apple.com/documentation/applicationservices/1459729-pmprinterwritepostscripttourl
func PMPrinterWritePostScriptToURL(printer uintptr, settings uintptr, format uintptr, mimeType corefoundation.CFStringRef, sourceFileURL corefoundation.CFURLRef, destinationFileURL corefoundation.CFURLRef) int32 {
	result, callErr := TryPMPrinterWritePostScriptToURL(printer, settings, format, mimeType, sourceFileURL, destinationFileURL)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMRelease func(object PMObject) int32
var _pMReleaseErr error

// TryPMRelease is like [PMRelease] but returns an error
// instead of panicking if PMRelease is unavailable at run time.
func TryPMRelease(object PMObject) (int32, error) {
	if _pMRelease == nil {
		return 0, symbolCallError("PMRelease", "10.0", _pMReleaseErr)
	}
	return _pMRelease(object), nil
}

// PMRelease releases a printing object by decrementing its reference count.
//
// It panics if PMRelease is unavailable at run time;
// use [TryPMRelease] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1461402-pmrelease
func PMRelease(object PMObject) int32 {
	result, callErr := TryPMRelease(object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMRetain func(object PMObject) int32
var _pMRetainErr error

// TryPMRetain is like [PMRetain] but returns an error
// instead of panicking if PMRetain is unavailable at run time.
func TryPMRetain(object PMObject) (int32, error) {
	if _pMRetain == nil {
		return 0, symbolCallError("PMRetain", "10.0", _pMRetainErr)
	}
	return _pMRetain(object), nil
}

// PMRetain retains a printing object by incrementing its reference count.
//
// It panics if PMRetain is unavailable at run time;
// use [TryPMRetain] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1460190-pmretain
func PMRetain(object PMObject) int32 {
	result, callErr := TryPMRetain(object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMServerCreatePrinterList func(server PMServer, printerList *corefoundation.CFArrayRef) int32
var _pMServerCreatePrinterListErr error

// TryPMServerCreatePrinterList is like [PMServerCreatePrinterList] but returns an error
// instead of panicking if PMServerCreatePrinterList is unavailable at run time.
func TryPMServerCreatePrinterList(server PMServer, printerList *corefoundation.CFArrayRef) (int32, error) {
	if _pMServerCreatePrinterList == nil {
		return 0, symbolCallError("PMServerCreatePrinterList", "10.2", _pMServerCreatePrinterListErr)
	}
	return _pMServerCreatePrinterList(server, printerList), nil
}

// PMServerCreatePrinterList creates a list of printers available to a print server.
//
// It panics if PMServerCreatePrinterList is unavailable at run time;
// use [TryPMServerCreatePrinterList] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1459953-pmservercreateprinterlist
func PMServerCreatePrinterList(server PMServer, printerList *corefoundation.CFArrayRef) int32 {
	result, callErr := TryPMServerCreatePrinterList(server, printerList)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMServerLaunchPrinterBrowser func(server PMServer, options corefoundation.CFDictionaryRef) int32
var _pMServerLaunchPrinterBrowserErr error

// TryPMServerLaunchPrinterBrowser is like [PMServerLaunchPrinterBrowser] but returns an error
// instead of panicking if PMServerLaunchPrinterBrowser is unavailable at run time.
func TryPMServerLaunchPrinterBrowser(server PMServer, options corefoundation.CFDictionaryRef) (int32, error) {
	if _pMServerLaunchPrinterBrowser == nil {
		return 0, symbolCallError("PMServerLaunchPrinterBrowser", "10.5", _pMServerLaunchPrinterBrowserErr)
	}
	return _pMServerLaunchPrinterBrowser(server, options), nil
}

// PMServerLaunchPrinterBrowser launches the printer browser to browse the printers available for a print server.
//
// It panics if PMServerLaunchPrinterBrowser is unavailable at run time;
// use [TryPMServerLaunchPrinterBrowser] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/applicationservices/1460175-pmserverlaunchprinterbrowser
func PMServerLaunchPrinterBrowser(server PMServer, options corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryPMServerLaunchPrinterBrowser(server, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionBeginCGDocumentNoDialog func(printSession PMPrintSession, printSettings uintptr, pageFormat uintptr) int32
var _pMSessionBeginCGDocumentNoDialogErr error

// TryPMSessionBeginCGDocumentNoDialog is like [PMSessionBeginCGDocumentNoDialog] but returns an error
// instead of panicking if PMSessionBeginCGDocumentNoDialog is unavailable at run time.
func TryPMSessionBeginCGDocumentNoDialog(printSession PMPrintSession, printSettings uintptr, pageFormat uintptr) (int32, error) {
	if _pMSessionBeginCGDocumentNoDialog == nil {
		return 0, symbolCallError("PMSessionBeginCGDocumentNoDialog", "10.4", _pMSessionBeginCGDocumentNoDialogErr)
	}
	return _pMSessionBeginCGDocumentNoDialog(printSession, printSettings, pageFormat), nil
}

// PMSessionBeginCGDocumentNoDialog begins a print job that draws into a Quartz graphics context and suppresses the printing status dialog.
//
// It panics if PMSessionBeginCGDocumentNoDialog is unavailable at run time;
// use [TryPMSessionBeginCGDocumentNoDialog] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1460101-pmsessionbegincgdocumentnodialog
func PMSessionBeginCGDocumentNoDialog(printSession PMPrintSession, printSettings uintptr, pageFormat uintptr) int32 {
	result, callErr := TryPMSessionBeginCGDocumentNoDialog(printSession, printSettings, pageFormat)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionBeginPageNoDialog func(printSession PMPrintSession, pageFormat uintptr, pageFrame *PMRect) int32
var _pMSessionBeginPageNoDialogErr error

// TryPMSessionBeginPageNoDialog is like [PMSessionBeginPageNoDialog] but returns an error
// instead of panicking if PMSessionBeginPageNoDialog is unavailable at run time.
func TryPMSessionBeginPageNoDialog(printSession PMPrintSession, pageFormat uintptr, pageFrame *PMRect) (int32, error) {
	if _pMSessionBeginPageNoDialog == nil {
		return 0, symbolCallError("PMSessionBeginPageNoDialog", "10.2", _pMSessionBeginPageNoDialogErr)
	}
	return _pMSessionBeginPageNoDialog(printSession, pageFormat, pageFrame), nil
}

// PMSessionBeginPageNoDialog starts a new page for printing in the specified printing session and suppresses the printing status dialog.
//
// It panics if PMSessionBeginPageNoDialog is unavailable at run time;
// use [TryPMSessionBeginPageNoDialog] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1463416-pmsessionbeginpagenodialog
func PMSessionBeginPageNoDialog(printSession PMPrintSession, pageFormat uintptr, pageFrame *PMRect) int32 {
	result, callErr := TryPMSessionBeginPageNoDialog(printSession, pageFormat, pageFrame)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionCopyDestinationFormat func(printSession PMPrintSession, printSettings uintptr, destFormatP *corefoundation.CFStringRef) int32
var _pMSessionCopyDestinationFormatErr error

// TryPMSessionCopyDestinationFormat is like [PMSessionCopyDestinationFormat] but returns an error
// instead of panicking if PMSessionCopyDestinationFormat is unavailable at run time.
func TryPMSessionCopyDestinationFormat(printSession PMPrintSession, printSettings uintptr, destFormatP *corefoundation.CFStringRef) (int32, error) {
	if _pMSessionCopyDestinationFormat == nil {
		return 0, symbolCallError("PMSessionCopyDestinationFormat", "10.1", _pMSessionCopyDestinationFormatErr)
	}
	return _pMSessionCopyDestinationFormat(printSession, printSettings, destFormatP), nil
}

// PMSessionCopyDestinationFormat obtains the destination format for a print job.
//
// It panics if PMSessionCopyDestinationFormat is unavailable at run time;
// use [TryPMSessionCopyDestinationFormat] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/applicationservices/1464266-pmsessioncopydestinationformat
func PMSessionCopyDestinationFormat(printSession PMPrintSession, printSettings uintptr, destFormatP *corefoundation.CFStringRef) int32 {
	result, callErr := TryPMSessionCopyDestinationFormat(printSession, printSettings, destFormatP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionCopyDestinationLocation func(printSession PMPrintSession, printSettings uintptr, destLocationP *corefoundation.CFURLRef) int32
var _pMSessionCopyDestinationLocationErr error

// TryPMSessionCopyDestinationLocation is like [PMSessionCopyDestinationLocation] but returns an error
// instead of panicking if PMSessionCopyDestinationLocation is unavailable at run time.
func TryPMSessionCopyDestinationLocation(printSession PMPrintSession, printSettings uintptr, destLocationP *corefoundation.CFURLRef) (int32, error) {
	if _pMSessionCopyDestinationLocation == nil {
		return 0, symbolCallError("PMSessionCopyDestinationLocation", "10.1", _pMSessionCopyDestinationLocationErr)
	}
	return _pMSessionCopyDestinationLocation(printSession, printSettings, destLocationP), nil
}

// PMSessionCopyDestinationLocation obtains a destination location for a print job.
//
// It panics if PMSessionCopyDestinationLocation is unavailable at run time;
// use [TryPMSessionCopyDestinationLocation] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/applicationservices/1462967-pmsessioncopydestinationlocation
func PMSessionCopyDestinationLocation(printSession PMPrintSession, printSettings uintptr, destLocationP *corefoundation.CFURLRef) int32 {
	result, callErr := TryPMSessionCopyDestinationLocation(printSession, printSettings, destLocationP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionCopyOutputFormatList func(printSession PMPrintSession, destType PMDestinationType, documentFormatP *corefoundation.CFArrayRef) int32
var _pMSessionCopyOutputFormatListErr error

// TryPMSessionCopyOutputFormatList is like [PMSessionCopyOutputFormatList] but returns an error
// instead of panicking if PMSessionCopyOutputFormatList is unavailable at run time.
func TryPMSessionCopyOutputFormatList(printSession PMPrintSession, destType PMDestinationType, documentFormatP *corefoundation.CFArrayRef) (int32, error) {
	if _pMSessionCopyOutputFormatList == nil {
		return 0, symbolCallError("PMSessionCopyOutputFormatList", "10.1", _pMSessionCopyOutputFormatListErr)
	}
	return _pMSessionCopyOutputFormatList(printSession, destType, documentFormatP), nil
}

// PMSessionCopyOutputFormatList obtains an array of destination formats supported by the current print destination.
//
// It panics if PMSessionCopyOutputFormatList is unavailable at run time;
// use [TryPMSessionCopyOutputFormatList] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/applicationservices/1461332-pmsessioncopyoutputformatlist
func PMSessionCopyOutputFormatList(printSession PMPrintSession, destType PMDestinationType, documentFormatP *corefoundation.CFArrayRef) int32 {
	result, callErr := TryPMSessionCopyOutputFormatList(printSession, destType, documentFormatP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionCreatePageFormatList func(printSession PMPrintSession, printer uintptr, pageFormatList *corefoundation.CFArrayRef) int32
var _pMSessionCreatePageFormatListErr error

// TryPMSessionCreatePageFormatList is like [PMSessionCreatePageFormatList] but returns an error
// instead of panicking if PMSessionCreatePageFormatList is unavailable at run time.
func TryPMSessionCreatePageFormatList(printSession PMPrintSession, printer uintptr, pageFormatList *corefoundation.CFArrayRef) (int32, error) {
	if _pMSessionCreatePageFormatList == nil {
		return 0, symbolCallError("PMSessionCreatePageFormatList", "10.1", _pMSessionCreatePageFormatListErr)
	}
	return _pMSessionCreatePageFormatList(printSession, printer, pageFormatList), nil
}

// PMSessionCreatePageFormatList obtains a list of page format objects, each of which describes a paper size available on the specified printer.
//
// It panics if PMSessionCreatePageFormatList is unavailable at run time;
// use [TryPMSessionCreatePageFormatList] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/applicationservices/1463985-pmsessioncreatepageformatlist
func PMSessionCreatePageFormatList(printSession PMPrintSession, printer uintptr, pageFormatList *corefoundation.CFArrayRef) int32 {
	result, callErr := TryPMSessionCreatePageFormatList(printSession, printer, pageFormatList)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionCreatePrinterList func(printSession PMPrintSession, printerList *corefoundation.CFArrayRef, currentIndex *int, currentPrinter *uintptr) int32
var _pMSessionCreatePrinterListErr error

// TryPMSessionCreatePrinterList is like [PMSessionCreatePrinterList] but returns an error
// instead of panicking if PMSessionCreatePrinterList is unavailable at run time.
func TryPMSessionCreatePrinterList(printSession PMPrintSession, printerList *corefoundation.CFArrayRef, currentIndex *int, currentPrinter *uintptr) (int32, error) {
	if _pMSessionCreatePrinterList == nil {
		return 0, symbolCallError("PMSessionCreatePrinterList", "10.1", _pMSessionCreatePrinterListErr)
	}
	return _pMSessionCreatePrinterList(printSession, printerList, currentIndex, currentPrinter), nil
}

// PMSessionCreatePrinterList creates a list of printers available in the specified printing session.
//
// It panics if PMSessionCreatePrinterList is unavailable at run time;
// use [TryPMSessionCreatePrinterList] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/applicationservices/1460119-pmsessioncreateprinterlist
func PMSessionCreatePrinterList(printSession PMPrintSession, printerList *corefoundation.CFArrayRef, currentIndex *int, currentPrinter *uintptr) int32 {
	result, callErr := TryPMSessionCreatePrinterList(printSession, printerList, currentIndex, currentPrinter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionDefaultPageFormat func(printSession PMPrintSession, pageFormat uintptr) int32
var _pMSessionDefaultPageFormatErr error

// TryPMSessionDefaultPageFormat is like [PMSessionDefaultPageFormat] but returns an error
// instead of panicking if PMSessionDefaultPageFormat is unavailable at run time.
func TryPMSessionDefaultPageFormat(printSession PMPrintSession, pageFormat uintptr) (int32, error) {
	if _pMSessionDefaultPageFormat == nil {
		return 0, symbolCallError("PMSessionDefaultPageFormat", "10.0", _pMSessionDefaultPageFormatErr)
	}
	return _pMSessionDefaultPageFormat(printSession, pageFormat), nil
}

// PMSessionDefaultPageFormat assigns default parameter values to a page format object used in the specified printing session.
//
// It panics if PMSessionDefaultPageFormat is unavailable at run time;
// use [TryPMSessionDefaultPageFormat] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1462217-pmsessiondefaultpageformat
func PMSessionDefaultPageFormat(printSession PMPrintSession, pageFormat uintptr) int32 {
	result, callErr := TryPMSessionDefaultPageFormat(printSession, pageFormat)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionDefaultPrintSettings func(printSession PMPrintSession, printSettings uintptr) int32
var _pMSessionDefaultPrintSettingsErr error

// TryPMSessionDefaultPrintSettings is like [PMSessionDefaultPrintSettings] but returns an error
// instead of panicking if PMSessionDefaultPrintSettings is unavailable at run time.
func TryPMSessionDefaultPrintSettings(printSession PMPrintSession, printSettings uintptr) (int32, error) {
	if _pMSessionDefaultPrintSettings == nil {
		return 0, symbolCallError("PMSessionDefaultPrintSettings", "10.0", _pMSessionDefaultPrintSettingsErr)
	}
	return _pMSessionDefaultPrintSettings(printSession, printSettings), nil
}

// PMSessionDefaultPrintSettings assigns default parameter values to a print settings object for the specified printing session.
//
// It panics if PMSessionDefaultPrintSettings is unavailable at run time;
// use [TryPMSessionDefaultPrintSettings] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1460138-pmsessiondefaultprintsettings
func PMSessionDefaultPrintSettings(printSession PMPrintSession, printSettings uintptr) int32 {
	result, callErr := TryPMSessionDefaultPrintSettings(printSession, printSettings)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionEndDocumentNoDialog func(printSession PMPrintSession) int32
var _pMSessionEndDocumentNoDialogErr error

// TryPMSessionEndDocumentNoDialog is like [PMSessionEndDocumentNoDialog] but returns an error
// instead of panicking if PMSessionEndDocumentNoDialog is unavailable at run time.
func TryPMSessionEndDocumentNoDialog(printSession PMPrintSession) (int32, error) {
	if _pMSessionEndDocumentNoDialog == nil {
		return 0, symbolCallError("PMSessionEndDocumentNoDialog", "10.2", _pMSessionEndDocumentNoDialogErr)
	}
	return _pMSessionEndDocumentNoDialog(printSession), nil
}

// PMSessionEndDocumentNoDialog ends a print job started by calling the function PMSessionBeginCGDocumentNoDialog(_:_:_:) or PMSessionBeginDocumentNoDialog.
//
// It panics if PMSessionEndDocumentNoDialog is unavailable at run time;
// use [TryPMSessionEndDocumentNoDialog] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1464527-pmsessionenddocumentnodialog
func PMSessionEndDocumentNoDialog(printSession PMPrintSession) int32 {
	result, callErr := TryPMSessionEndDocumentNoDialog(printSession)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionEndPageNoDialog func(printSession PMPrintSession) int32
var _pMSessionEndPageNoDialogErr error

// TryPMSessionEndPageNoDialog is like [PMSessionEndPageNoDialog] but returns an error
// instead of panicking if PMSessionEndPageNoDialog is unavailable at run time.
func TryPMSessionEndPageNoDialog(printSession PMPrintSession) (int32, error) {
	if _pMSessionEndPageNoDialog == nil {
		return 0, symbolCallError("PMSessionEndPageNoDialog", "10.2", _pMSessionEndPageNoDialogErr)
	}
	return _pMSessionEndPageNoDialog(printSession), nil
}

// PMSessionEndPageNoDialog indicates the end of drawing the current page for the specified printing session.
//
// It panics if PMSessionEndPageNoDialog is unavailable at run time;
// use [TryPMSessionEndPageNoDialog] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1462014-pmsessionendpagenodialog
func PMSessionEndPageNoDialog(printSession PMPrintSession) int32 {
	result, callErr := TryPMSessionEndPageNoDialog(printSession)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionError func(printSession PMPrintSession) int32
var _pMSessionErrorErr error

// TryPMSessionError is like [PMSessionError] but returns an error
// instead of panicking if PMSessionError is unavailable at run time.
func TryPMSessionError(printSession PMPrintSession) (int32, error) {
	if _pMSessionError == nil {
		return 0, symbolCallError("PMSessionError", "10.0", _pMSessionErrorErr)
	}
	return _pMSessionError(printSession), nil
}

// PMSessionError obtains the result code for any error returned by the printing session.
//
// It panics if PMSessionError is unavailable at run time;
// use [TryPMSessionError] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1460003-pmsessionerror
func PMSessionError(printSession PMPrintSession) int32 {
	result, callErr := TryPMSessionError(printSession)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionGetCGGraphicsContext func(printSession PMPrintSession, context *coregraphics.CGContextRef) int32
var _pMSessionGetCGGraphicsContextErr error

// TryPMSessionGetCGGraphicsContext is like [PMSessionGetCGGraphicsContext] but returns an error
// instead of panicking if PMSessionGetCGGraphicsContext is unavailable at run time.
func TryPMSessionGetCGGraphicsContext(printSession PMPrintSession, context *coregraphics.CGContextRef) (int32, error) {
	if _pMSessionGetCGGraphicsContext == nil {
		return 0, symbolCallError("PMSessionGetCGGraphicsContext", "10.4", _pMSessionGetCGGraphicsContextErr)
	}
	return _pMSessionGetCGGraphicsContext(printSession, context), nil
}

// PMSessionGetCGGraphicsContext obtains the Quartz graphics context for the current page in a printing session.
//
// It panics if PMSessionGetCGGraphicsContext is unavailable at run time;
// use [TryPMSessionGetCGGraphicsContext] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1461952-pmsessiongetcggraphicscontext
func PMSessionGetCGGraphicsContext(printSession PMPrintSession, context *coregraphics.CGContextRef) int32 {
	result, callErr := TryPMSessionGetCGGraphicsContext(printSession, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionGetCurrentPrinter func(printSession PMPrintSession, currentPrinter *uintptr) int32
var _pMSessionGetCurrentPrinterErr error

// TryPMSessionGetCurrentPrinter is like [PMSessionGetCurrentPrinter] but returns an error
// instead of panicking if PMSessionGetCurrentPrinter is unavailable at run time.
func TryPMSessionGetCurrentPrinter(printSession PMPrintSession, currentPrinter *uintptr) (int32, error) {
	if _pMSessionGetCurrentPrinter == nil {
		return 0, symbolCallError("PMSessionGetCurrentPrinter", "10.0", _pMSessionGetCurrentPrinterErr)
	}
	return _pMSessionGetCurrentPrinter(printSession, currentPrinter), nil
}

// PMSessionGetCurrentPrinter obtains the current printer associated with a printing session.
//
// It panics if PMSessionGetCurrentPrinter is unavailable at run time;
// use [TryPMSessionGetCurrentPrinter] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1458998-pmsessiongetcurrentprinter
func PMSessionGetCurrentPrinter(printSession PMPrintSession, currentPrinter *uintptr) int32 {
	result, callErr := TryPMSessionGetCurrentPrinter(printSession, currentPrinter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionGetDataFromSession func(printSession PMPrintSession, key corefoundation.CFStringRef, data *corefoundation.CFTypeRef) int32
var _pMSessionGetDataFromSessionErr error

// TryPMSessionGetDataFromSession is like [PMSessionGetDataFromSession] but returns an error
// instead of panicking if PMSessionGetDataFromSession is unavailable at run time.
func TryPMSessionGetDataFromSession(printSession PMPrintSession, key corefoundation.CFStringRef, data *corefoundation.CFTypeRef) (int32, error) {
	if _pMSessionGetDataFromSession == nil {
		return 0, symbolCallError("PMSessionGetDataFromSession", "10.0", _pMSessionGetDataFromSessionErr)
	}
	return _pMSessionGetDataFromSession(printSession, key, data), nil
}

// PMSessionGetDataFromSession obtains application-specific data previously stored in a printing session object.
//
// It panics if PMSessionGetDataFromSession is unavailable at run time;
// use [TryPMSessionGetDataFromSession] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1462964-pmsessiongetdatafromsession
func PMSessionGetDataFromSession(printSession PMPrintSession, key corefoundation.CFStringRef, data *corefoundation.CFTypeRef) int32 {
	result, callErr := TryPMSessionGetDataFromSession(printSession, key, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionGetDestinationType func(printSession PMPrintSession, printSettings uintptr, destTypeP *PMDestinationType) int32
var _pMSessionGetDestinationTypeErr error

// TryPMSessionGetDestinationType is like [PMSessionGetDestinationType] but returns an error
// instead of panicking if PMSessionGetDestinationType is unavailable at run time.
func TryPMSessionGetDestinationType(printSession PMPrintSession, printSettings uintptr, destTypeP *PMDestinationType) (int32, error) {
	if _pMSessionGetDestinationType == nil {
		return 0, symbolCallError("PMSessionGetDestinationType", "10.1", _pMSessionGetDestinationTypeErr)
	}
	return _pMSessionGetDestinationType(printSession, printSettings, destTypeP), nil
}

// PMSessionGetDestinationType obtains the output destination for a print job.
//
// It panics if PMSessionGetDestinationType is unavailable at run time;
// use [TryPMSessionGetDestinationType] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/applicationservices/1461071-pmsessiongetdestinationtype
func PMSessionGetDestinationType(printSession PMPrintSession, printSettings uintptr, destTypeP *PMDestinationType) int32 {
	result, callErr := TryPMSessionGetDestinationType(printSession, printSettings, destTypeP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionSetCurrentPMPrinter func(session PMPrintSession, printer uintptr) int32
var _pMSessionSetCurrentPMPrinterErr error

// TryPMSessionSetCurrentPMPrinter is like [PMSessionSetCurrentPMPrinter] but returns an error
// instead of panicking if PMSessionSetCurrentPMPrinter is unavailable at run time.
func TryPMSessionSetCurrentPMPrinter(session PMPrintSession, printer uintptr) (int32, error) {
	if _pMSessionSetCurrentPMPrinter == nil {
		return 0, symbolCallError("PMSessionSetCurrentPMPrinter", "10.3", _pMSessionSetCurrentPMPrinterErr)
	}
	return _pMSessionSetCurrentPMPrinter(session, printer), nil
}

// PMSessionSetCurrentPMPrinter changes the current printer for a printing session.
//
// It panics if PMSessionSetCurrentPMPrinter is unavailable at run time;
// use [TryPMSessionSetCurrentPMPrinter] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1461096-pmsessionsetcurrentpmprinter
func PMSessionSetCurrentPMPrinter(session PMPrintSession, printer uintptr) int32 {
	result, callErr := TryPMSessionSetCurrentPMPrinter(session, printer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionSetDataInSession func(printSession PMPrintSession, key corefoundation.CFStringRef, data corefoundation.CFTypeRef) int32
var _pMSessionSetDataInSessionErr error

// TryPMSessionSetDataInSession is like [PMSessionSetDataInSession] but returns an error
// instead of panicking if PMSessionSetDataInSession is unavailable at run time.
func TryPMSessionSetDataInSession(printSession PMPrintSession, key corefoundation.CFStringRef, data corefoundation.CFTypeRef) (int32, error) {
	if _pMSessionSetDataInSession == nil {
		return 0, symbolCallError("PMSessionSetDataInSession", "10.0", _pMSessionSetDataInSessionErr)
	}
	return _pMSessionSetDataInSession(printSession, key, data), nil
}

// PMSessionSetDataInSession stores your application-specific data in a printing session object.
//
// It panics if PMSessionSetDataInSession is unavailable at run time;
// use [TryPMSessionSetDataInSession] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1461902-pmsessionsetdatainsession
func PMSessionSetDataInSession(printSession PMPrintSession, key corefoundation.CFStringRef, data corefoundation.CFTypeRef) int32 {
	result, callErr := TryPMSessionSetDataInSession(printSession, key, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionSetDestination func(printSession PMPrintSession, printSettings uintptr, destType PMDestinationType, destFormat corefoundation.CFStringRef, destLocation corefoundation.CFURLRef) int32
var _pMSessionSetDestinationErr error

// TryPMSessionSetDestination is like [PMSessionSetDestination] but returns an error
// instead of panicking if PMSessionSetDestination is unavailable at run time.
func TryPMSessionSetDestination(printSession PMPrintSession, printSettings uintptr, destType PMDestinationType, destFormat corefoundation.CFStringRef, destLocation corefoundation.CFURLRef) (int32, error) {
	if _pMSessionSetDestination == nil {
		return 0, symbolCallError("PMSessionSetDestination", "10.1", _pMSessionSetDestinationErr)
	}
	return _pMSessionSetDestination(printSession, printSettings, destType, destFormat, destLocation), nil
}

// PMSessionSetDestination sets the destination location, format, and type for a print job.
//
// It panics if PMSessionSetDestination is unavailable at run time;
// use [TryPMSessionSetDestination] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/applicationservices/1459855-pmsessionsetdestination
func PMSessionSetDestination(printSession PMPrintSession, printSettings uintptr, destType PMDestinationType, destFormat corefoundation.CFStringRef, destLocation corefoundation.CFURLRef) int32 {
	result, callErr := TryPMSessionSetDestination(printSession, printSettings, destType, destFormat, destLocation)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionSetError func(printSession PMPrintSession, printError int32) int32
var _pMSessionSetErrorErr error

// TryPMSessionSetError is like [PMSessionSetError] but returns an error
// instead of panicking if PMSessionSetError is unavailable at run time.
func TryPMSessionSetError(printSession PMPrintSession, printError int32) (int32, error) {
	if _pMSessionSetError == nil {
		return 0, symbolCallError("PMSessionSetError", "10.0", _pMSessionSetErrorErr)
	}
	return _pMSessionSetError(printSession, printError), nil
}

// PMSessionSetError sets the value of the current result code for the specified printing session.
//
// It panics if PMSessionSetError is unavailable at run time;
// use [TryPMSessionSetError] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1460216-pmsessionseterror
func PMSessionSetError(printSession PMPrintSession, printError int32) int32 {
	result, callErr := TryPMSessionSetError(printSession, printError)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionValidatePageFormat func(printSession PMPrintSession, pageFormat uintptr, changed *bool) int32
var _pMSessionValidatePageFormatErr error

// TryPMSessionValidatePageFormat is like [PMSessionValidatePageFormat] but returns an error
// instead of panicking if PMSessionValidatePageFormat is unavailable at run time.
func TryPMSessionValidatePageFormat(printSession PMPrintSession, pageFormat uintptr, changed *bool) (int32, error) {
	if _pMSessionValidatePageFormat == nil {
		return 0, symbolCallError("PMSessionValidatePageFormat", "10.0", _pMSessionValidatePageFormatErr)
	}
	return _pMSessionValidatePageFormat(printSession, pageFormat, changed), nil
}

// PMSessionValidatePageFormat updates the values in a page format object and validates them against the current formatting printer.
//
// It panics if PMSessionValidatePageFormat is unavailable at run time;
// use [TryPMSessionValidatePageFormat] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1459090-pmsessionvalidatepageformat
func PMSessionValidatePageFormat(printSession PMPrintSession, pageFormat uintptr, changed *bool) int32 {
	result, callErr := TryPMSessionValidatePageFormat(printSession, pageFormat, changed)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSessionValidatePrintSettings func(printSession PMPrintSession, printSettings uintptr, changed *bool) int32
var _pMSessionValidatePrintSettingsErr error

// TryPMSessionValidatePrintSettings is like [PMSessionValidatePrintSettings] but returns an error
// instead of panicking if PMSessionValidatePrintSettings is unavailable at run time.
func TryPMSessionValidatePrintSettings(printSession PMPrintSession, printSettings uintptr, changed *bool) (int32, error) {
	if _pMSessionValidatePrintSettings == nil {
		return 0, symbolCallError("PMSessionValidatePrintSettings", "10.0", _pMSessionValidatePrintSettingsErr)
	}
	return _pMSessionValidatePrintSettings(printSession, printSettings, changed), nil
}

// PMSessionValidatePrintSettings validates a print settings object within the context of the specified printing session.
//
// It panics if PMSessionValidatePrintSettings is unavailable at run time;
// use [TryPMSessionValidatePrintSettings] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1458994-pmsessionvalidateprintsettings
func PMSessionValidatePrintSettings(printSession PMPrintSession, printSettings uintptr, changed *bool) int32 {
	result, callErr := TryPMSessionValidatePrintSettings(printSession, printSettings, changed)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSetCollateSymbol uintptr
var _pMSetCollateErr error

// TryPMSetCollate is like [PMSetCollate] but returns an error
// instead of panicking if PMSetCollate is unavailable at run time.
func TryPMSetCollate(printSettings uintptr, collate bool) (int32, error) {
	if _pMSetCollateSymbol == 0 {
		return 0, symbolCallError("PMSetCollate", "10.2", _pMSetCollateErr)
	}
	_r1 := appleffi.Call2(_pMSetCollateSymbol, printSettings, ffiBoolToUintptr(collate))
	return int32(_r1), nil
}

// PMSetCollate specifies whether the job collate option is selected.
//
// It panics if PMSetCollate is unavailable at run time;
// use [TryPMSetCollate] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/applicationservices/1463223-pmsetcollate
func PMSetCollate(printSettings uintptr, collate bool) int32 {
	result, callErr := TryPMSetCollate(printSettings, collate)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSetCopiesSymbol uintptr
var _pMSetCopiesErr error

// TryPMSetCopies is like [PMSetCopies] but returns an error
// instead of panicking if PMSetCopies is unavailable at run time.
func TryPMSetCopies(printSettings uintptr, copies uint32, lock bool) (int32, error) {
	if _pMSetCopiesSymbol == 0 {
		return 0, symbolCallError("PMSetCopies", "10.0", _pMSetCopiesErr)
	}
	_r1 := appleffi.Call3(_pMSetCopiesSymbol, printSettings, uintptr(copies), ffiBoolToUintptr(lock))
	return int32(_r1), nil
}

// PMSetCopies sets the initial value for the number of copies to be printed.
//
// It panics if PMSetCopies is unavailable at run time;
// use [TryPMSetCopies] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1463804-pmsetcopies
func PMSetCopies(printSettings uintptr, copies uint32, lock bool) int32 {
	result, callErr := TryPMSetCopies(printSettings, copies, lock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSetDuplexSymbol uintptr
var _pMSetDuplexErr error

// TryPMSetDuplex is like [PMSetDuplex] but returns an error
// instead of panicking if PMSetDuplex is unavailable at run time.
func TryPMSetDuplex(printSettings uintptr, duplexSetting PMDuplexMode) (int32, error) {
	if _pMSetDuplexSymbol == 0 {
		return 0, symbolCallError("PMSetDuplex", "10.4", _pMSetDuplexErr)
	}
	_r1 := appleffi.Call2(_pMSetDuplexSymbol, printSettings, uintptr(duplexSetting))
	return int32(_r1), nil
}

// PMSetDuplex sets the duplex mode.
//
// It panics if PMSetDuplex is unavailable at run time;
// use [TryPMSetDuplex] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1462000-pmsetduplex
func PMSetDuplex(printSettings uintptr, duplexSetting PMDuplexMode) int32 {
	result, callErr := TryPMSetDuplex(printSettings, duplexSetting)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSetFirstPageSymbol uintptr
var _pMSetFirstPageErr error

// TryPMSetFirstPage is like [PMSetFirstPage] but returns an error
// instead of panicking if PMSetFirstPage is unavailable at run time.
func TryPMSetFirstPage(printSettings uintptr, first uint32, lock bool) (int32, error) {
	if _pMSetFirstPageSymbol == 0 {
		return 0, symbolCallError("PMSetFirstPage", "10.0", _pMSetFirstPageErr)
	}
	_r1 := appleffi.Call3(_pMSetFirstPageSymbol, printSettings, uintptr(first), ffiBoolToUintptr(lock))
	return int32(_r1), nil
}

// PMSetFirstPage sets the default page number of the first page to be printed.
//
// It panics if PMSetFirstPage is unavailable at run time;
// use [TryPMSetFirstPage] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1461519-pmsetfirstpage
func PMSetFirstPage(printSettings uintptr, first uint32, lock bool) int32 {
	result, callErr := TryPMSetFirstPage(printSettings, first, lock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSetLastPageSymbol uintptr
var _pMSetLastPageErr error

// TryPMSetLastPage is like [PMSetLastPage] but returns an error
// instead of panicking if PMSetLastPage is unavailable at run time.
func TryPMSetLastPage(printSettings uintptr, last uint32, lock bool) (int32, error) {
	if _pMSetLastPageSymbol == 0 {
		return 0, symbolCallError("PMSetLastPage", "10.0", _pMSetLastPageErr)
	}
	_r1 := appleffi.Call3(_pMSetLastPageSymbol, printSettings, uintptr(last), ffiBoolToUintptr(lock))
	return int32(_r1), nil
}

// PMSetLastPage sets the page number of the last page to be printed.
//
// It panics if PMSetLastPage is unavailable at run time;
// use [TryPMSetLastPage] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1463595-pmsetlastpage
func PMSetLastPage(printSettings uintptr, last uint32, lock bool) int32 {
	result, callErr := TryPMSetLastPage(printSettings, last, lock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSetOrientationSymbol uintptr
var _pMSetOrientationErr error

// TryPMSetOrientation is like [PMSetOrientation] but returns an error
// instead of panicking if PMSetOrientation is unavailable at run time.
func TryPMSetOrientation(pageFormat uintptr, orientation PMOrientation, lock bool) (int32, error) {
	if _pMSetOrientationSymbol == 0 {
		return 0, symbolCallError("PMSetOrientation", "10.0", _pMSetOrientationErr)
	}
	_r1 := appleffi.Call3(_pMSetOrientationSymbol, pageFormat, uintptr(orientation), ffiBoolToUintptr(lock))
	return int32(_r1), nil
}

// PMSetOrientation sets the page orientation for printing.
//
// It panics if PMSetOrientation is unavailable at run time;
// use [TryPMSetOrientation] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1459016-pmsetorientation
func PMSetOrientation(pageFormat uintptr, orientation PMOrientation, lock bool) int32 {
	result, callErr := TryPMSetOrientation(pageFormat, orientation, lock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSetPageFormatExtendedDataSymbol uintptr
var _pMSetPageFormatExtendedDataErr error

// TryPMSetPageFormatExtendedData is like [PMSetPageFormatExtendedData] but returns an error
// instead of panicking if PMSetPageFormatExtendedData is unavailable at run time.
func TryPMSetPageFormatExtendedData(pageFormat uintptr, dataID uint32, size uint32, extendedData unsafe.Pointer) (int32, error) {
	if _pMSetPageFormatExtendedDataSymbol == 0 {
		return 0, symbolCallError("PMSetPageFormatExtendedData", "10.0", _pMSetPageFormatExtendedDataErr)
	}
	_r1 := appleffi.Call4(_pMSetPageFormatExtendedDataSymbol, pageFormat, uintptr(dataID), uintptr(size), uintptr(extendedData))
	return int32(_r1), nil
}

// PMSetPageFormatExtendedData stores your application-specific data in a page format object.
//
// It panics if PMSetPageFormatExtendedData is unavailable at run time;
// use [TryPMSetPageFormatExtendedData] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1463464-pmsetpageformatextendeddata
func PMSetPageFormatExtendedData(pageFormat uintptr, dataID uint32, size uint32, extendedData unsafe.Pointer) int32 {
	result, callErr := TryPMSetPageFormatExtendedData(pageFormat, dataID, size, extendedData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSetPageRangeSymbol uintptr
var _pMSetPageRangeErr error

// TryPMSetPageRange is like [PMSetPageRange] but returns an error
// instead of panicking if PMSetPageRange is unavailable at run time.
func TryPMSetPageRange(printSettings uintptr, minPage uint32, maxPage uint32) (int32, error) {
	if _pMSetPageRangeSymbol == 0 {
		return 0, symbolCallError("PMSetPageRange", "10.0", _pMSetPageRangeErr)
	}
	_r1 := appleffi.Call3(_pMSetPageRangeSymbol, printSettings, uintptr(minPage), uintptr(maxPage))
	return int32(_r1), nil
}

// PMSetPageRange sets the valid range of pages that can be printed.
//
// It panics if PMSetPageRange is unavailable at run time;
// use [TryPMSetPageRange] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1462294-pmsetpagerange
func PMSetPageRange(printSettings uintptr, minPage uint32, maxPage uint32) int32 {
	result, callErr := TryPMSetPageRange(printSettings, minPage, maxPage)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMSetScaleSymbol uintptr
var _pMSetScaleErr error

// TryPMSetScale is like [PMSetScale] but returns an error
// instead of panicking if PMSetScale is unavailable at run time.
func TryPMSetScale(pageFormat uintptr, scale float64) (int32, error) {
	if _pMSetScaleSymbol == 0 {
		return 0, symbolCallError("PMSetScale", "10.0", _pMSetScaleErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = pageFormat
	_args[1] = uintptr(math.Float64bits(scale))
	_r1, _, _ := appleffi.Call(_pMSetScaleSymbol, 2, &_args, 0x2)
	return int32(_r1), nil
}

// PMSetScale sets the scaling factor for the page and paper rectangles.
//
// It panics if PMSetScale is unavailable at run time;
// use [TryPMSetScale] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1463343-pmsetscale
func PMSetScale(pageFormat uintptr, scale float64) int32 {
	result, callErr := TryPMSetScale(pageFormat, scale)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMWorkflowCopyItemsSymbol uintptr
var _pMWorkflowCopyItemsErr error

// TryPMWorkflowCopyItems is like [PMWorkflowCopyItems] but returns an error
// instead of panicking if PMWorkflowCopyItems is unavailable at run time.
func TryPMWorkflowCopyItems(workflowItems *corefoundation.CFArrayRef) (int32, error) {
	if _pMWorkflowCopyItemsSymbol == 0 {
		return 0, symbolCallError("PMWorkflowCopyItems", "10.3", _pMWorkflowCopyItemsErr)
	}
	_r1 := appleffi.Call1(_pMWorkflowCopyItemsSymbol, uintptr(unsafe.Pointer(workflowItems)))
	return int32(_r1), nil
}

// PMWorkflowCopyItems obtains an array of the available PDF workflow items.
//
// It panics if PMWorkflowCopyItems is unavailable at run time;
// use [TryPMWorkflowCopyItems] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1459914-pmworkflowcopyitems
func PMWorkflowCopyItems(workflowItems *corefoundation.CFArrayRef) int32 {
	result, callErr := TryPMWorkflowCopyItems(workflowItems)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMWorkflowSubmitPDFWithOptions func(workflowItem corefoundation.CFURLRef, title corefoundation.CFStringRef, options string, pdfFile corefoundation.CFURLRef) int32
var _pMWorkflowSubmitPDFWithOptionsErr error

// TryPMWorkflowSubmitPDFWithOptions is like [PMWorkflowSubmitPDFWithOptions] but returns an error
// instead of panicking if PMWorkflowSubmitPDFWithOptions is unavailable at run time.
func TryPMWorkflowSubmitPDFWithOptions(workflowItem corefoundation.CFURLRef, title corefoundation.CFStringRef, options string, pdfFile corefoundation.CFURLRef) (int32, error) {
	if _pMWorkflowSubmitPDFWithOptions == nil {
		return 0, symbolCallError("PMWorkflowSubmitPDFWithOptions", "10.3", _pMWorkflowSubmitPDFWithOptionsErr)
	}
	return _pMWorkflowSubmitPDFWithOptions(workflowItem, title, options, pdfFile), nil
}

// PMWorkflowSubmitPDFWithOptions submits a PDF file for workflow processing using the specified CUPS options string.
//
// It panics if PMWorkflowSubmitPDFWithOptions is unavailable at run time;
// use [TryPMWorkflowSubmitPDFWithOptions] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1463747-pmworkflowsubmitpdfwithoptions
func PMWorkflowSubmitPDFWithOptions(workflowItem corefoundation.CFURLRef, title corefoundation.CFStringRef, options string, pdfFile corefoundation.CFURLRef) int32 {
	result, callErr := TryPMWorkflowSubmitPDFWithOptions(workflowItem, title, options, pdfFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pMWorkflowSubmitPDFWithSettingsSymbol uintptr
var _pMWorkflowSubmitPDFWithSettingsErr error

// TryPMWorkflowSubmitPDFWithSettings is like [PMWorkflowSubmitPDFWithSettings] but returns an error
// instead of panicking if PMWorkflowSubmitPDFWithSettings is unavailable at run time.
func TryPMWorkflowSubmitPDFWithSettings(workflowItem corefoundation.CFURLRef, settings uintptr, pdfFile corefoundation.CFURLRef) (int32, error) {
	if _pMWorkflowSubmitPDFWithSettingsSymbol == 0 {
		return 0, symbolCallError("PMWorkflowSubmitPDFWithSettings", "10.3", _pMWorkflowSubmitPDFWithSettingsErr)
	}
	_r1 := appleffi.Call3(_pMWorkflowSubmitPDFWithSettingsSymbol, uintptr(workflowItem), settings, uintptr(pdfFile))
	return int32(_r1), nil
}

// PMWorkflowSubmitPDFWithSettings submits a PDF file for workflow processing using the specified print settings.
//
// It panics if PMWorkflowSubmitPDFWithSettings is unavailable at run time;
// use [TryPMWorkflowSubmitPDFWithSettings] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1458874-pmworkflowsubmitpdfwithsettings
func PMWorkflowSubmitPDFWithSettings(workflowItem corefoundation.CFURLRef, settings uintptr, pdfFile corefoundation.CFURLRef) int32 {
	result, callErr := TryPMWorkflowSubmitPDFWithSettings(workflowItem, settings, pdfFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pasteboardClear func(inPasteboard PasteboardRef) int32
var _pasteboardClearErr error

// TryPasteboardClear is like [PasteboardClear] but returns an error
// instead of panicking if PasteboardClear is unavailable at run time.
func TryPasteboardClear(inPasteboard PasteboardRef) (int32, error) {
	if _pasteboardClear == nil {
		return 0, symbolCallError("PasteboardClear", "10.3", _pasteboardClearErr)
	}
	return _pasteboardClear(inPasteboard), nil
}

// PasteboardClear.
//
// It panics if PasteboardClear is unavailable at run time;
// use [TryPasteboardClear] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1460800-pasteboardclear
func PasteboardClear(inPasteboard PasteboardRef) int32 {
	result, callErr := TryPasteboardClear(inPasteboard)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pasteboardCopyItemFlavorData func(inPasteboard PasteboardRef, inItem PasteboardItemID, inFlavorType corefoundation.CFStringRef, outData *corefoundation.CFDataRef) int32
var _pasteboardCopyItemFlavorDataErr error

// TryPasteboardCopyItemFlavorData is like [PasteboardCopyItemFlavorData] but returns an error
// instead of panicking if PasteboardCopyItemFlavorData is unavailable at run time.
func TryPasteboardCopyItemFlavorData(inPasteboard PasteboardRef, inItem PasteboardItemID, inFlavorType corefoundation.CFStringRef, outData *corefoundation.CFDataRef) (int32, error) {
	if _pasteboardCopyItemFlavorData == nil {
		return 0, symbolCallError("PasteboardCopyItemFlavorData", "10.3", _pasteboardCopyItemFlavorDataErr)
	}
	return _pasteboardCopyItemFlavorData(inPasteboard, inItem, inFlavorType, outData), nil
}

// PasteboardCopyItemFlavorData.
//
// It panics if PasteboardCopyItemFlavorData is unavailable at run time;
// use [TryPasteboardCopyItemFlavorData] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1458917-pasteboardcopyitemflavordata
func PasteboardCopyItemFlavorData(inPasteboard PasteboardRef, inItem PasteboardItemID, inFlavorType corefoundation.CFStringRef, outData *corefoundation.CFDataRef) int32 {
	result, callErr := TryPasteboardCopyItemFlavorData(inPasteboard, inItem, inFlavorType, outData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pasteboardCopyItemFlavors func(inPasteboard PasteboardRef, inItem PasteboardItemID, outFlavorTypes *corefoundation.CFArrayRef) int32
var _pasteboardCopyItemFlavorsErr error

// TryPasteboardCopyItemFlavors is like [PasteboardCopyItemFlavors] but returns an error
// instead of panicking if PasteboardCopyItemFlavors is unavailable at run time.
func TryPasteboardCopyItemFlavors(inPasteboard PasteboardRef, inItem PasteboardItemID, outFlavorTypes *corefoundation.CFArrayRef) (int32, error) {
	if _pasteboardCopyItemFlavors == nil {
		return 0, symbolCallError("PasteboardCopyItemFlavors", "10.3", _pasteboardCopyItemFlavorsErr)
	}
	return _pasteboardCopyItemFlavors(inPasteboard, inItem, outFlavorTypes), nil
}

// PasteboardCopyItemFlavors.
//
// It panics if PasteboardCopyItemFlavors is unavailable at run time;
// use [TryPasteboardCopyItemFlavors] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1460005-pasteboardcopyitemflavors
func PasteboardCopyItemFlavors(inPasteboard PasteboardRef, inItem PasteboardItemID, outFlavorTypes *corefoundation.CFArrayRef) int32 {
	result, callErr := TryPasteboardCopyItemFlavors(inPasteboard, inItem, outFlavorTypes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pasteboardCopyName func(inPasteboard PasteboardRef, outName *corefoundation.CFStringRef) int32
var _pasteboardCopyNameErr error

// TryPasteboardCopyName is like [PasteboardCopyName] but returns an error
// instead of panicking if PasteboardCopyName is unavailable at run time.
func TryPasteboardCopyName(inPasteboard PasteboardRef, outName *corefoundation.CFStringRef) (int32, error) {
	if _pasteboardCopyName == nil {
		return 0, symbolCallError("PasteboardCopyName", "10.4", _pasteboardCopyNameErr)
	}
	return _pasteboardCopyName(inPasteboard, outName), nil
}

// PasteboardCopyName.
//
// It panics if PasteboardCopyName is unavailable at run time;
// use [TryPasteboardCopyName] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1459455-pasteboardcopyname
func PasteboardCopyName(inPasteboard PasteboardRef, outName *corefoundation.CFStringRef) int32 {
	result, callErr := TryPasteboardCopyName(inPasteboard, outName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pasteboardCopyPasteLocation func(inPasteboard PasteboardRef, outPasteLocation *corefoundation.CFURLRef) int32
var _pasteboardCopyPasteLocationErr error

// TryPasteboardCopyPasteLocation is like [PasteboardCopyPasteLocation] but returns an error
// instead of panicking if PasteboardCopyPasteLocation is unavailable at run time.
func TryPasteboardCopyPasteLocation(inPasteboard PasteboardRef, outPasteLocation *corefoundation.CFURLRef) (int32, error) {
	if _pasteboardCopyPasteLocation == nil {
		return 0, symbolCallError("PasteboardCopyPasteLocation", "10.3", _pasteboardCopyPasteLocationErr)
	}
	return _pasteboardCopyPasteLocation(inPasteboard, outPasteLocation), nil
}

// PasteboardCopyPasteLocation.
//
// It panics if PasteboardCopyPasteLocation is unavailable at run time;
// use [TryPasteboardCopyPasteLocation] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1462546-pasteboardcopypastelocation
func PasteboardCopyPasteLocation(inPasteboard PasteboardRef, outPasteLocation *corefoundation.CFURLRef) int32 {
	result, callErr := TryPasteboardCopyPasteLocation(inPasteboard, outPasteLocation)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pasteboardCreateSymbol uintptr
var _pasteboardCreateErr error

// TryPasteboardCreate is like [PasteboardCreate] but returns an error
// instead of panicking if PasteboardCreate is unavailable at run time.
func TryPasteboardCreate(inName corefoundation.CFStringRef, outPasteboard *PasteboardRef) (int32, error) {
	if _pasteboardCreateSymbol == 0 {
		return 0, symbolCallError("PasteboardCreate", "10.3", _pasteboardCreateErr)
	}
	_r1 := appleffi.Call2(_pasteboardCreateSymbol, uintptr(inName), uintptr(unsafe.Pointer(outPasteboard)))
	return int32(_r1), nil
}

// PasteboardCreate.
//
// It panics if PasteboardCreate is unavailable at run time;
// use [TryPasteboardCreate] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1461248-pasteboardcreate
func PasteboardCreate(inName corefoundation.CFStringRef, outPasteboard *PasteboardRef) int32 {
	result, callErr := TryPasteboardCreate(inName, outPasteboard)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pasteboardGetItemCount func(inPasteboard PasteboardRef, outItemCount *uint) int32
var _pasteboardGetItemCountErr error

// TryPasteboardGetItemCount is like [PasteboardGetItemCount] but returns an error
// instead of panicking if PasteboardGetItemCount is unavailable at run time.
func TryPasteboardGetItemCount(inPasteboard PasteboardRef, outItemCount *uint) (int32, error) {
	if _pasteboardGetItemCount == nil {
		return 0, symbolCallError("PasteboardGetItemCount", "10.3", _pasteboardGetItemCountErr)
	}
	return _pasteboardGetItemCount(inPasteboard, outItemCount), nil
}

// PasteboardGetItemCount.
//
// It panics if PasteboardGetItemCount is unavailable at run time;
// use [TryPasteboardGetItemCount] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1459551-pasteboardgetitemcount
func PasteboardGetItemCount(inPasteboard PasteboardRef, outItemCount *uint) int32 {
	result, callErr := TryPasteboardGetItemCount(inPasteboard, outItemCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pasteboardGetItemFlavorFlags func(inPasteboard PasteboardRef, inItem PasteboardItemID, inFlavorType corefoundation.CFStringRef, outFlags *PasteboardFlavorFlags) int32
var _pasteboardGetItemFlavorFlagsErr error

// TryPasteboardGetItemFlavorFlags is like [PasteboardGetItemFlavorFlags] but returns an error
// instead of panicking if PasteboardGetItemFlavorFlags is unavailable at run time.
func TryPasteboardGetItemFlavorFlags(inPasteboard PasteboardRef, inItem PasteboardItemID, inFlavorType corefoundation.CFStringRef, outFlags *PasteboardFlavorFlags) (int32, error) {
	if _pasteboardGetItemFlavorFlags == nil {
		return 0, symbolCallError("PasteboardGetItemFlavorFlags", "10.3", _pasteboardGetItemFlavorFlagsErr)
	}
	return _pasteboardGetItemFlavorFlags(inPasteboard, inItem, inFlavorType, outFlags), nil
}

// PasteboardGetItemFlavorFlags.
//
// It panics if PasteboardGetItemFlavorFlags is unavailable at run time;
// use [TryPasteboardGetItemFlavorFlags] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1459353-pasteboardgetitemflavorflags
func PasteboardGetItemFlavorFlags(inPasteboard PasteboardRef, inItem PasteboardItemID, inFlavorType corefoundation.CFStringRef, outFlags *PasteboardFlavorFlags) int32 {
	result, callErr := TryPasteboardGetItemFlavorFlags(inPasteboard, inItem, inFlavorType, outFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pasteboardGetItemIdentifier func(inPasteboard PasteboardRef, inIndex int, outItem *PasteboardItemID) int32
var _pasteboardGetItemIdentifierErr error

// TryPasteboardGetItemIdentifier is like [PasteboardGetItemIdentifier] but returns an error
// instead of panicking if PasteboardGetItemIdentifier is unavailable at run time.
func TryPasteboardGetItemIdentifier(inPasteboard PasteboardRef, inIndex int, outItem *PasteboardItemID) (int32, error) {
	if _pasteboardGetItemIdentifier == nil {
		return 0, symbolCallError("PasteboardGetItemIdentifier", "10.3", _pasteboardGetItemIdentifierErr)
	}
	return _pasteboardGetItemIdentifier(inPasteboard, inIndex, outItem), nil
}

// PasteboardGetItemIdentifier.
//
// It panics if PasteboardGetItemIdentifier is unavailable at run time;
// use [TryPasteboardGetItemIdentifier] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1463412-pasteboardgetitemidentifier
func PasteboardGetItemIdentifier(inPasteboard PasteboardRef, inIndex int, outItem *PasteboardItemID) int32 {
	result, callErr := TryPasteboardGetItemIdentifier(inPasteboard, inIndex, outItem)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pasteboardGetTypeIDSymbol uintptr
var _pasteboardGetTypeIDErr error

// TryPasteboardGetTypeID is like [PasteboardGetTypeID] but returns an error
// instead of panicking if PasteboardGetTypeID is unavailable at run time.
func TryPasteboardGetTypeID() (uint, error) {
	if _pasteboardGetTypeIDSymbol == 0 {
		return 0, symbolCallError("PasteboardGetTypeID", "10.3", _pasteboardGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_pasteboardGetTypeIDSymbol)
	return uint(_r1), nil
}

// PasteboardGetTypeID.
//
// It panics if PasteboardGetTypeID is unavailable at run time;
// use [TryPasteboardGetTypeID] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1463386-pasteboardgettypeid
func PasteboardGetTypeID() uint {
	result, callErr := TryPasteboardGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pasteboardPutItemFlavor func(inPasteboard PasteboardRef, inItem PasteboardItemID, inFlavorType corefoundation.CFStringRef, inData corefoundation.CFDataRef, inFlags PasteboardFlavorFlags) int32
var _pasteboardPutItemFlavorErr error

// TryPasteboardPutItemFlavor is like [PasteboardPutItemFlavor] but returns an error
// instead of panicking if PasteboardPutItemFlavor is unavailable at run time.
func TryPasteboardPutItemFlavor(inPasteboard PasteboardRef, inItem PasteboardItemID, inFlavorType corefoundation.CFStringRef, inData corefoundation.CFDataRef, inFlags PasteboardFlavorFlags) (int32, error) {
	if _pasteboardPutItemFlavor == nil {
		return 0, symbolCallError("PasteboardPutItemFlavor", "10.3", _pasteboardPutItemFlavorErr)
	}
	return _pasteboardPutItemFlavor(inPasteboard, inItem, inFlavorType, inData, inFlags), nil
}

// PasteboardPutItemFlavor.
//
// It panics if PasteboardPutItemFlavor is unavailable at run time;
// use [TryPasteboardPutItemFlavor] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1463184-pasteboardputitemflavor
func PasteboardPutItemFlavor(inPasteboard PasteboardRef, inItem PasteboardItemID, inFlavorType corefoundation.CFStringRef, inData corefoundation.CFDataRef, inFlags PasteboardFlavorFlags) int32 {
	result, callErr := TryPasteboardPutItemFlavor(inPasteboard, inItem, inFlavorType, inData, inFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pasteboardResolvePromises func(inPasteboard PasteboardRef) int32
var _pasteboardResolvePromisesErr error

// TryPasteboardResolvePromises is like [PasteboardResolvePromises] but returns an error
// instead of panicking if PasteboardResolvePromises is unavailable at run time.
func TryPasteboardResolvePromises(inPasteboard PasteboardRef) (int32, error) {
	if _pasteboardResolvePromises == nil {
		return 0, symbolCallError("PasteboardResolvePromises", "10.3", _pasteboardResolvePromisesErr)
	}
	return _pasteboardResolvePromises(inPasteboard), nil
}

// PasteboardResolvePromises.
//
// It panics if PasteboardResolvePromises is unavailable at run time;
// use [TryPasteboardResolvePromises] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1460816-pasteboardresolvepromises
func PasteboardResolvePromises(inPasteboard PasteboardRef) int32 {
	result, callErr := TryPasteboardResolvePromises(inPasteboard)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pasteboardSetPasteLocation func(inPasteboard PasteboardRef, inPasteLocation corefoundation.CFURLRef) int32
var _pasteboardSetPasteLocationErr error

// TryPasteboardSetPasteLocation is like [PasteboardSetPasteLocation] but returns an error
// instead of panicking if PasteboardSetPasteLocation is unavailable at run time.
func TryPasteboardSetPasteLocation(inPasteboard PasteboardRef, inPasteLocation corefoundation.CFURLRef) (int32, error) {
	if _pasteboardSetPasteLocation == nil {
		return 0, symbolCallError("PasteboardSetPasteLocation", "10.3", _pasteboardSetPasteLocationErr)
	}
	return _pasteboardSetPasteLocation(inPasteboard, inPasteLocation), nil
}

// PasteboardSetPasteLocation.
//
// It panics if PasteboardSetPasteLocation is unavailable at run time;
// use [TryPasteboardSetPasteLocation] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1460572-pasteboardsetpastelocation
func PasteboardSetPasteLocation(inPasteboard PasteboardRef, inPasteLocation corefoundation.CFURLRef) int32 {
	result, callErr := TryPasteboardSetPasteLocation(inPasteboard, inPasteLocation)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pasteboardSetPromiseKeeper func(inPasteboard PasteboardRef, inPromiseKeeper unsafe.Pointer, inContext unsafe.Pointer) int32
var _pasteboardSetPromiseKeeperErr error

// TryPasteboardSetPromiseKeeper is like [PasteboardSetPromiseKeeper] but returns an error
// instead of panicking if PasteboardSetPromiseKeeper is unavailable at run time.
func TryPasteboardSetPromiseKeeper(inPasteboard PasteboardRef, inPromiseKeeper PasteboardPromiseKeeperProcPtr, inContext unsafe.Pointer) (int32, error) {
	if _pasteboardSetPromiseKeeper == nil {
		return 0, symbolCallError("PasteboardSetPromiseKeeper", "10.3", _pasteboardSetPromiseKeeperErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 PasteboardRef, blockArg1 PasteboardItemID, blockArg2 corefoundation.CFStringRef, blockArg3 unsafe.Pointer) int32 {
		return inPromiseKeeper(blockArg0, blockArg1, blockArg2, blockArg3)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _pasteboardSetPromiseKeeper(inPasteboard, _block0, inContext), nil
}

// PasteboardSetPromiseKeeper.
//
// It panics if PasteboardSetPromiseKeeper is unavailable at run time;
// use [TryPasteboardSetPromiseKeeper] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1463604-pasteboardsetpromisekeeper
func PasteboardSetPromiseKeeper(inPasteboard PasteboardRef, inPromiseKeeper PasteboardPromiseKeeperProcPtr, inContext unsafe.Pointer) int32 {
	result, callErr := TryPasteboardSetPromiseKeeper(inPasteboard, inPromiseKeeper, inContext)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pasteboardSynchronize func(inPasteboard PasteboardRef) PasteboardSyncFlags
var _pasteboardSynchronizeErr error

// TryPasteboardSynchronize is like [PasteboardSynchronize] but returns an error
// instead of panicking if PasteboardSynchronize is unavailable at run time.
func TryPasteboardSynchronize(inPasteboard PasteboardRef) (PasteboardSyncFlags, error) {
	if _pasteboardSynchronize == nil {
		return *new(PasteboardSyncFlags), symbolCallError("PasteboardSynchronize", "10.3", _pasteboardSynchronizeErr)
	}
	return _pasteboardSynchronize(inPasteboard), nil
}

// PasteboardSynchronize.
//
// It panics if PasteboardSynchronize is unavailable at run time;
// use [TryPasteboardSynchronize] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1459590-pasteboardsynchronize
func PasteboardSynchronize(inPasteboard PasteboardRef) PasteboardSyncFlags {
	result, callErr := TryPasteboardSynchronize(inPasteboard)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pauseSpeechAtSymbol uintptr
var _pauseSpeechAtErr error

// TryPauseSpeechAt is like [PauseSpeechAt] but returns an error
// instead of panicking if PauseSpeechAt is unavailable at run time.
func TryPauseSpeechAt(chan_ *SpeechChannelRecord, whereToPause int32) (int16, error) {
	if _pauseSpeechAtSymbol == 0 {
		return 0, symbolCallError("PauseSpeechAt", "10.0", _pauseSpeechAtErr)
	}
	_r1 := appleffi.Call2(_pauseSpeechAtSymbol, uintptr(unsafe.Pointer(chan_)), uintptr(whereToPause))
	return int16(_r1), nil
}

// PauseSpeechAt pauses speech on a speech channel.
//
// It panics if PauseSpeechAt is unavailable at run time;
// use [TryPauseSpeechAt] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1461174-pausespeechat
func PauseSpeechAt(chan_ *SpeechChannelRecord, whereToPause int32) int16 {
	result, callErr := TryPauseSpeechAt(chan_, whereToPause)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _plotIconRefInContextSymbol uintptr
var _plotIconRefInContextErr error

// TryPlotIconRefInContext is like [PlotIconRefInContext] but returns an error
// instead of panicking if PlotIconRefInContext is unavailable at run time.
func TryPlotIconRefInContext(inContext coregraphics.CGContextRef, inRect *corefoundation.CGRect, inAlign IconAlignmentType, inTransform IconTransformType, inLabelColor *RGBColor, inFlags PlotIconRefFlags, inIconRef unsafe.Pointer) (int32, error) {
	if _plotIconRefInContextSymbol == 0 {
		return 0, symbolCallError("PlotIconRefInContext", "10.1", _plotIconRefInContextErr)
	}
	_r1 := appleffi.Call7(_plotIconRefInContextSymbol, uintptr(inContext), uintptr(unsafe.Pointer(inRect)), uintptr(inAlign), uintptr(inTransform), uintptr(unsafe.Pointer(inLabelColor)), uintptr(inFlags), uintptr(inIconRef))
	return int32(_r1), nil
}

// PlotIconRefInContext.
//
// It panics if PlotIconRefInContext is unavailable at run time;
// use [TryPlotIconRefInContext] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/applicationservices/1463721-ploticonrefincontext
func PlotIconRefInContext(inContext coregraphics.CGContextRef, inRect *corefoundation.CGRect, inAlign IconAlignmentType, inTransform IconTransformType, inLabelColor *RGBColor, inFlags PlotIconRefFlags, inIconRef unsafe.Pointer) int32 {
	result, callErr := TryPlotIconRefInContext(inContext, inRect, inAlign, inTransform, inLabelColor, inFlags, inIconRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _processInformationCopyDictionarySymbol uintptr
var _processInformationCopyDictionaryErr error

// TryProcessInformationCopyDictionary is like [ProcessInformationCopyDictionary] but returns an error
// instead of panicking if ProcessInformationCopyDictionary is unavailable at run time.
func TryProcessInformationCopyDictionary(PSN *ProcessSerialNumber, infoToReturn uint32) (corefoundation.CFDictionaryRef, error) {
	if _processInformationCopyDictionarySymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ProcessInformationCopyDictionary", "10.2", _processInformationCopyDictionaryErr)
	}
	_r1 := appleffi.Call2(_processInformationCopyDictionarySymbol, uintptr(unsafe.Pointer(PSN)), uintptr(infoToReturn))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// ProcessInformationCopyDictionary.
//
// It panics if ProcessInformationCopyDictionary is unavailable at run time;
// use [TryProcessInformationCopyDictionary] to get an error instead.
//
// Introduced in macOS 10.2.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1501104-processinformationcopydictionary
func ProcessInformationCopyDictionary(PSN *ProcessSerialNumber, infoToReturn uint32) corefoundation.CFDictionaryRef {
	result, callErr := TryProcessInformationCopyDictionary(PSN, infoToReturn)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sameProcessSymbol uintptr
var _sameProcessErr error

// TrySameProcess is like [SameProcess] but returns an error
// instead of panicking if SameProcess is unavailable at run time.
func TrySameProcess(PSN1 *ProcessSerialNumber, PSN2 *ProcessSerialNumber, result *bool) (int16, error) {
	if _sameProcessSymbol == 0 {
		return 0, symbolCallError("SameProcess", "10.0", _sameProcessErr)
	}
	_r1 := appleffi.Call3(_sameProcessSymbol, uintptr(unsafe.Pointer(PSN1)), uintptr(unsafe.Pointer(PSN2)), uintptr(unsafe.Pointer(result)))
	return int16(_r1), nil
}

// SameProcess.
//
// It panics if SameProcess is unavailable at run time;
// use [TrySameProcess] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1501087-sameprocess
func SameProcess(PSN1 *ProcessSerialNumber, PSN2 *ProcessSerialNumber, result *bool) int16 {
	result0, callErr := TrySameProcess(PSN1, PSN2, result)
	if callErr != nil {
		panic(callErr)
	}
	return result0
}

var _setFrontProcessSymbol uintptr
var _setFrontProcessErr error

// TrySetFrontProcess is like [SetFrontProcess] but returns an error
// instead of panicking if SetFrontProcess is unavailable at run time.
func TrySetFrontProcess(pPSN *ProcessSerialNumber) (int16, error) {
	if _setFrontProcessSymbol == 0 {
		return 0, symbolCallError("SetFrontProcess", "10.0", _setFrontProcessErr)
	}
	_r1 := appleffi.Call1(_setFrontProcessSymbol, uintptr(unsafe.Pointer(pPSN)))
	return int16(_r1), nil
}

// SetFrontProcess.
//
// It panics if SetFrontProcess is unavailable at run time;
// use [TrySetFrontProcess] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1501042-setfrontprocess
func SetFrontProcess(pPSN *ProcessSerialNumber) int16 {
	result, callErr := TrySetFrontProcess(pPSN)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _setFrontProcessWithOptionsSymbol uintptr
var _setFrontProcessWithOptionsErr error

// TrySetFrontProcessWithOptions is like [SetFrontProcessWithOptions] but returns an error
// instead of panicking if SetFrontProcessWithOptions is unavailable at run time.
func TrySetFrontProcessWithOptions(inProcess *ProcessSerialNumber, inOptions uint32) (int32, error) {
	if _setFrontProcessWithOptionsSymbol == 0 {
		return 0, symbolCallError("SetFrontProcessWithOptions", "10.2", _setFrontProcessWithOptionsErr)
	}
	_r1 := appleffi.Call2(_setFrontProcessWithOptionsSymbol, uintptr(unsafe.Pointer(inProcess)), uintptr(inOptions))
	return int32(_r1), nil
}

// SetFrontProcessWithOptions.
//
// It panics if SetFrontProcessWithOptions is unavailable at run time;
// use [TrySetFrontProcessWithOptions] to get an error instead.
//
// Introduced in macOS 10.2.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1501003-setfrontprocesswithoptions
func SetFrontProcessWithOptions(inProcess *ProcessSerialNumber, inOptions uint32) int32 {
	result, callErr := TrySetFrontProcessWithOptions(inProcess, inOptions)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _setIconFamilyData func(iconFamily unsafe.Pointer, iconType uint32, h kernel.Handle) int16
var _setIconFamilyDataErr error

// TrySetIconFamilyData is like [SetIconFamilyData] but returns an error
// instead of panicking if SetIconFamilyData is unavailable at run time.
func TrySetIconFamilyData(iconFamily unsafe.Pointer, iconType uint32, h kernel.Handle) (int16, error) {
	if _setIconFamilyData == nil {
		return 0, symbolCallError("SetIconFamilyData", "10.0", _setIconFamilyDataErr)
	}
	return _setIconFamilyData(iconFamily, iconType, h), nil
}

// SetIconFamilyData.
//
// It panics if SetIconFamilyData is unavailable at run time;
// use [TrySetIconFamilyData] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1462050-seticonfamilydata
func SetIconFamilyData(iconFamily unsafe.Pointer, iconType uint32, h kernel.Handle) int16 {
	result, callErr := TrySetIconFamilyData(iconFamily, iconType, h)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _setSpeechInfoSymbol uintptr
var _setSpeechInfoErr error

// TrySetSpeechInfo is like [SetSpeechInfo] but returns an error
// instead of panicking if SetSpeechInfo is unavailable at run time.
func TrySetSpeechInfo(chan_ *SpeechChannelRecord, selector uint32, speechInfo unsafe.Pointer) (int16, error) {
	if _setSpeechInfoSymbol == 0 {
		return 0, symbolCallError("SetSpeechInfo", "10.0", _setSpeechInfoErr)
	}
	_r1 := appleffi.Call3(_setSpeechInfoSymbol, uintptr(unsafe.Pointer(chan_)), uintptr(selector), uintptr(speechInfo))
	return int16(_r1), nil
}

// SetSpeechInfo changes a setting of a particular speech channel.
//
// It panics if SetSpeechInfo is unavailable at run time;
// use [TrySetSpeechInfo] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552223-setspeechinfo
func SetSpeechInfo(chan_ *SpeechChannelRecord, selector uint32, speechInfo unsafe.Pointer) int16 {
	result, callErr := TrySetSpeechInfo(chan_, selector, speechInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _setSpeechPitchSymbol uintptr
var _setSpeechPitchErr error

// TrySetSpeechPitch is like [SetSpeechPitch] but returns an error
// instead of panicking if SetSpeechPitch is unavailable at run time.
func TrySetSpeechPitch(chan_ *SpeechChannelRecord, pitch int32) (int16, error) {
	if _setSpeechPitchSymbol == 0 {
		return 0, symbolCallError("SetSpeechPitch", "10.0", _setSpeechPitchErr)
	}
	_r1 := appleffi.Call2(_setSpeechPitchSymbol, uintptr(unsafe.Pointer(chan_)), uintptr(pitch))
	return int16(_r1), nil
}

// SetSpeechPitch sets the speech pitch on a designated speech channel.
//
// It panics if SetSpeechPitch is unavailable at run time;
// use [TrySetSpeechPitch] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1462674-setspeechpitch
func SetSpeechPitch(chan_ *SpeechChannelRecord, pitch int32) int16 {
	result, callErr := TrySetSpeechPitch(chan_, pitch)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _setSpeechProperty func(chan_ *SpeechChannelRecord, property corefoundation.CFStringRef, object corefoundation.CFTypeRef) int16
var _setSpeechPropertyErr error

// TrySetSpeechProperty is like [SetSpeechProperty] but returns an error
// instead of panicking if SetSpeechProperty is unavailable at run time.
func TrySetSpeechProperty(chan_ *SpeechChannelRecord, property corefoundation.CFStringRef, object corefoundation.CFTypeRef) (int16, error) {
	if _setSpeechProperty == nil {
		return 0, symbolCallError("SetSpeechProperty", "10.5", _setSpeechPropertyErr)
	}
	return _setSpeechProperty(chan_, property, object), nil
}

// SetSpeechProperty sets the value of the specified speech-channel property.
//
// It panics if SetSpeechProperty is unavailable at run time;
// use [TrySetSpeechProperty] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1459256-setspeechproperty
func SetSpeechProperty(chan_ *SpeechChannelRecord, property corefoundation.CFStringRef, object corefoundation.CFTypeRef) int16 {
	result, callErr := TrySetSpeechProperty(chan_, property, object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _setSpeechRateSymbol uintptr
var _setSpeechRateErr error

// TrySetSpeechRate is like [SetSpeechRate] but returns an error
// instead of panicking if SetSpeechRate is unavailable at run time.
func TrySetSpeechRate(chan_ *SpeechChannelRecord, rate int32) (int16, error) {
	if _setSpeechRateSymbol == 0 {
		return 0, symbolCallError("SetSpeechRate", "10.0", _setSpeechRateErr)
	}
	_r1 := appleffi.Call2(_setSpeechRateSymbol, uintptr(unsafe.Pointer(chan_)), uintptr(rate))
	return int16(_r1), nil
}

// SetSpeechRate sets the speech rate of a designated speech channel.
//
// It panics if SetSpeechRate is unavailable at run time;
// use [TrySetSpeechRate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1459896-setspeechrate
func SetSpeechRate(chan_ *SpeechChannelRecord, rate int32) int16 {
	result, callErr := TrySetSpeechRate(chan_, rate)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _showHideProcessSymbol uintptr
var _showHideProcessErr error

// TryShowHideProcess is like [ShowHideProcess] but returns an error
// instead of panicking if ShowHideProcess is unavailable at run time.
func TryShowHideProcess(psn *ProcessSerialNumber, visible bool) (int16, error) {
	if _showHideProcessSymbol == 0 {
		return 0, symbolCallError("ShowHideProcess", "10.1", _showHideProcessErr)
	}
	_r1 := appleffi.Call2(_showHideProcessSymbol, uintptr(unsafe.Pointer(psn)), ffiBoolToUintptr(visible))
	return int16(_r1), nil
}

// ShowHideProcess.
//
// It panics if ShowHideProcess is unavailable at run time;
// use [TryShowHideProcess] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1501053-showhideprocess
func ShowHideProcess(psn *ProcessSerialNumber, visible bool) int16 {
	result, callErr := TryShowHideProcess(psn, visible)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _speakBufferSymbol uintptr
var _speakBufferErr error

// TrySpeakBuffer is like [SpeakBuffer] but returns an error
// instead of panicking if SpeakBuffer is unavailable at run time.
func TrySpeakBuffer(chan_ *SpeechChannelRecord, textBuf unsafe.Pointer, textBytes uint, controlFlags int32) (int16, error) {
	if _speakBufferSymbol == 0 {
		return 0, symbolCallError("SpeakBuffer", "10.0", _speakBufferErr)
	}
	_r1 := appleffi.Call4(_speakBufferSymbol, uintptr(unsafe.Pointer(chan_)), uintptr(textBuf), uintptr(textBytes), uintptr(controlFlags))
	return int16(_r1), nil
}

// SpeakBuffer speaks a buffer of text, using certain flags to controlspeech behavior.
//
// It panics if SpeakBuffer is unavailable at run time;
// use [TrySpeakBuffer] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552252-speakbuffer
func SpeakBuffer(chan_ *SpeechChannelRecord, textBuf unsafe.Pointer, textBytes uint, controlFlags int32) int16 {
	result, callErr := TrySpeakBuffer(chan_, textBuf, textBytes, controlFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _speakCFStringSymbol uintptr
var _speakCFStringErr error

// TrySpeakCFString is like [SpeakCFString] but returns an error
// instead of panicking if SpeakCFString is unavailable at run time.
func TrySpeakCFString(chan_ *SpeechChannelRecord, aString corefoundation.CFStringRef, options corefoundation.CFDictionaryRef) (int16, error) {
	if _speakCFStringSymbol == 0 {
		return 0, symbolCallError("SpeakCFString", "10.5", _speakCFStringErr)
	}
	_r1 := appleffi.Call3(_speakCFStringSymbol, uintptr(unsafe.Pointer(chan_)), uintptr(aString), uintptr(options))
	return int16(_r1), nil
}

// SpeakCFString begins speaking a string represented as a [CFString] object.
//
// It panics if SpeakCFString is unavailable at run time;
// use [TrySpeakCFString] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1461621-speakcfstring
func SpeakCFString(chan_ *SpeechChannelRecord, aString corefoundation.CFStringRef, options corefoundation.CFDictionaryRef) int16 {
	result, callErr := TrySpeakCFString(chan_, aString, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _speakStringSymbol uintptr
var _speakStringErr error

// TrySpeakString is like [SpeakString] but returns an error
// instead of panicking if SpeakString is unavailable at run time.
func TrySpeakString(textToBeSpoken unsafe.Pointer) (int16, error) {
	if _speakStringSymbol == 0 {
		return 0, symbolCallError("SpeakString", "10.0", _speakStringErr)
	}
	_r1 := appleffi.Call1(_speakStringSymbol, uintptr(textToBeSpoken))
	return int16(_r1), nil
}

// SpeakString begins speaking a text string.
//
// It panics if SpeakString is unavailable at run time;
// use [TrySpeakString] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552250-speakstring
func SpeakString(textToBeSpoken unsafe.Pointer) int16 {
	result, callErr := TrySpeakString(textToBeSpoken)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _speakTextSymbol uintptr
var _speakTextErr error

// TrySpeakText is like [SpeakText] but returns an error
// instead of panicking if SpeakText is unavailable at run time.
func TrySpeakText(chan_ *SpeechChannelRecord, textBuf unsafe.Pointer, textBytes uint) (int16, error) {
	if _speakTextSymbol == 0 {
		return 0, symbolCallError("SpeakText", "10.0", _speakTextErr)
	}
	_r1 := appleffi.Call3(_speakTextSymbol, uintptr(unsafe.Pointer(chan_)), uintptr(textBuf), uintptr(textBytes))
	return int16(_r1), nil
}

// SpeakText begins speaking a buffer of text.
//
// It panics if SpeakText is unavailable at run time;
// use [TrySpeakText] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552236-speaktext
func SpeakText(chan_ *SpeechChannelRecord, textBuf unsafe.Pointer, textBytes uint) int16 {
	result, callErr := TrySpeakText(chan_, textBuf, textBytes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _speechBusySymbol uintptr
var _speechBusyErr error

// TrySpeechBusy is like [SpeechBusy] but returns an error
// instead of panicking if SpeechBusy is unavailable at run time.
func TrySpeechBusy() (int16, error) {
	if _speechBusySymbol == 0 {
		return 0, symbolCallError("SpeechBusy", "10.0", _speechBusyErr)
	}
	_r1 := appleffi.Call0(_speechBusySymbol)
	return int16(_r1), nil
}

// SpeechBusy determines whether any channels of speech are currentlysynthesizing speech.
//
// It panics if SpeechBusy is unavailable at run time;
// use [TrySpeechBusy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1464581-speechbusy
func SpeechBusy() int16 {
	result, callErr := TrySpeechBusy()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _speechBusySystemWideSymbol uintptr
var _speechBusySystemWideErr error

// TrySpeechBusySystemWide is like [SpeechBusySystemWide] but returns an error
// instead of panicking if SpeechBusySystemWide is unavailable at run time.
func TrySpeechBusySystemWide() (int16, error) {
	if _speechBusySystemWideSymbol == 0 {
		return 0, symbolCallError("SpeechBusySystemWide", "10.0", _speechBusySystemWideErr)
	}
	_r1 := appleffi.Call0(_speechBusySystemWideSymbol)
	return int16(_r1), nil
}

// SpeechBusySystemWide determines if any speech is currently being synthesizedin your application or elsewhere on the computer.
//
// It panics if SpeechBusySystemWide is unavailable at run time;
// use [TrySpeechBusySystemWide] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1460113-speechbusysystemwide
func SpeechBusySystemWide() int16 {
	result, callErr := TrySpeechBusySystemWide()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _speechManagerVersion func() uint32
var _speechManagerVersionErr error

// TrySpeechManagerVersion is like [SpeechManagerVersion] but returns an error
// instead of panicking if SpeechManagerVersion is unavailable at run time.
func TrySpeechManagerVersion() (uint32, error) {
	if _speechManagerVersion == nil {
		return 0, symbolCallError("SpeechManagerVersion", "10.0", _speechManagerVersionErr)
	}
	return _speechManagerVersion(), nil
}

// SpeechManagerVersion determines the current version of the Speech SynthesisManager installed in the system.
//
// It panics if SpeechManagerVersion is unavailable at run time;
// use [TrySpeechManagerVersion] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1462334-speechmanagerversion
func SpeechManagerVersion() uint32 {
	result, callErr := TrySpeechManagerVersion()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _speechSynthesisRegisterModuleURLSymbol uintptr
var _speechSynthesisRegisterModuleURLErr error

// TrySpeechSynthesisRegisterModuleURL is like [SpeechSynthesisRegisterModuleURL] but returns an error
// instead of panicking if SpeechSynthesisRegisterModuleURL is unavailable at run time.
func TrySpeechSynthesisRegisterModuleURL(url corefoundation.CFURLRef) (int16, error) {
	if _speechSynthesisRegisterModuleURLSymbol == 0 {
		return 0, symbolCallError("SpeechSynthesisRegisterModuleURL", "10.6", _speechSynthesisRegisterModuleURLErr)
	}
	_r1 := appleffi.Call1(_speechSynthesisRegisterModuleURLSymbol, uintptr(url))
	return int16(_r1), nil
}

// SpeechSynthesisRegisterModuleURL registers and makes available a speech synthesizer or voice.
//
// It panics if SpeechSynthesisRegisterModuleURL is unavailable at run time;
// use [TrySpeechSynthesisRegisterModuleURL] to get an error instead.
//
// Introduced in macOS 10.6.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1459624-speechsynthesisregistermoduleurl
func SpeechSynthesisRegisterModuleURL(url corefoundation.CFURLRef) int16 {
	result, callErr := TrySpeechSynthesisRegisterModuleURL(url)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _speechSynthesisUnregisterModuleURLSymbol uintptr
var _speechSynthesisUnregisterModuleURLErr error

// TrySpeechSynthesisUnregisterModuleURL is like [SpeechSynthesisUnregisterModuleURL] but returns an error
// instead of panicking if SpeechSynthesisUnregisterModuleURL is unavailable at run time.
func TrySpeechSynthesisUnregisterModuleURL(url corefoundation.CFURLRef) (int16, error) {
	if _speechSynthesisUnregisterModuleURLSymbol == 0 {
		return 0, symbolCallError("SpeechSynthesisUnregisterModuleURL", "10.6", _speechSynthesisUnregisterModuleURLErr)
	}
	_r1 := appleffi.Call1(_speechSynthesisUnregisterModuleURLSymbol, uintptr(url))
	return int16(_r1), nil
}

// SpeechSynthesisUnregisterModuleURL unregisters a registered speech synthesizer or voice.
//
// It panics if SpeechSynthesisUnregisterModuleURL is unavailable at run time;
// use [TrySpeechSynthesisUnregisterModuleURL] to get an error instead.
//
// Introduced in macOS 10.6.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1462511-speechsynthesisunregistermoduleu
func SpeechSynthesisUnregisterModuleURL(url corefoundation.CFURLRef) int16 {
	result, callErr := TrySpeechSynthesisUnregisterModuleURL(url)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _stopSpeechSymbol uintptr
var _stopSpeechErr error

// TryStopSpeech is like [StopSpeech] but returns an error
// instead of panicking if StopSpeech is unavailable at run time.
func TryStopSpeech(chan_ *SpeechChannelRecord) (int16, error) {
	if _stopSpeechSymbol == 0 {
		return 0, symbolCallError("StopSpeech", "10.0", _stopSpeechErr)
	}
	_r1 := appleffi.Call1(_stopSpeechSymbol, uintptr(unsafe.Pointer(chan_)))
	return int16(_r1), nil
}

// StopSpeech terminates speech immediately on the specified channel.
//
// It panics if StopSpeech is unavailable at run time;
// use [TryStopSpeech] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1462745-stopspeech
func StopSpeech(chan_ *SpeechChannelRecord) int16 {
	result, callErr := TryStopSpeech(chan_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _stopSpeechAtSymbol uintptr
var _stopSpeechAtErr error

// TryStopSpeechAt is like [StopSpeechAt] but returns an error
// instead of panicking if StopSpeechAt is unavailable at run time.
func TryStopSpeechAt(chan_ *SpeechChannelRecord, whereToStop int32) (int16, error) {
	if _stopSpeechAtSymbol == 0 {
		return 0, symbolCallError("StopSpeechAt", "10.0", _stopSpeechAtErr)
	}
	_r1 := appleffi.Call2(_stopSpeechAtSymbol, uintptr(unsafe.Pointer(chan_)), uintptr(whereToStop))
	return int16(_r1), nil
}

// StopSpeechAt terminates speech delivery on a specified channel eitherimmediately or at the end of the current word or sentence.
//
// It panics if StopSpeechAt is unavailable at run time;
// use [TryStopSpeechAt] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1459780-stopspeechat
func StopSpeechAt(chan_ *SpeechChannelRecord, whereToStop int32) int16 {
	result, callErr := TryStopSpeechAt(chan_, whereToStop)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _textToPhonemes func(chan_ *SpeechChannelRecord, textBuf unsafe.Pointer, textBytes uint, phonemeBuf kernel.Handle, phonemeBytes *int) int16
var _textToPhonemesErr error

// TryTextToPhonemes is like [TextToPhonemes] but returns an error
// instead of panicking if TextToPhonemes is unavailable at run time.
func TryTextToPhonemes(chan_ *SpeechChannelRecord, textBuf unsafe.Pointer, textBytes uint, phonemeBuf kernel.Handle, phonemeBytes *int) (int16, error) {
	if _textToPhonemes == nil {
		return 0, symbolCallError("TextToPhonemes", "10.0", _textToPhonemesErr)
	}
	return _textToPhonemes(chan_, textBuf, textBytes, phonemeBuf, phonemeBytes), nil
}

// TextToPhonemes converts a buffer of textual data into phonemic data.
//
// It panics if TextToPhonemes is unavailable at run time;
// use [TryTextToPhonemes] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552235-texttophonemes
func TextToPhonemes(chan_ *SpeechChannelRecord, textBuf unsafe.Pointer, textBytes uint, phonemeBuf kernel.Handle, phonemeBytes *int) int16 {
	result, callErr := TryTextToPhonemes(chan_, textBuf, textBytes, phonemeBuf, phonemeBytes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _transformProcessTypeSymbol uintptr
var _transformProcessTypeErr error

// TryTransformProcessType is like [TransformProcessType] but returns an error
// instead of panicking if TransformProcessType is unavailable at run time.
func TryTransformProcessType(psn *ProcessSerialNumber, transformState ProcessApplicationTransformState) (int32, error) {
	if _transformProcessTypeSymbol == 0 {
		return 0, symbolCallError("TransformProcessType", "10.3", _transformProcessTypeErr)
	}
	_r1 := appleffi.Call2(_transformProcessTypeSymbol, uintptr(unsafe.Pointer(psn)), uintptr(transformState))
	return int32(_r1), nil
}

// TransformProcessType.
//
// It panics if TransformProcessType is unavailable at run time;
// use [TryTransformProcessType] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1462420-transformprocesstype
func TransformProcessType(psn *ProcessSerialNumber, transformState ProcessApplicationTransformState) int32 {
	result, callErr := TryTransformProcessType(psn, transformState)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _translationCopyDestinationTypeSymbol uintptr
var _translationCopyDestinationTypeErr error

// TryTranslationCopyDestinationType is like [TranslationCopyDestinationType] but returns an error
// instead of panicking if TranslationCopyDestinationType is unavailable at run time.
func TryTranslationCopyDestinationType(inTranslation TranslationRef, outDestinationType *corefoundation.CFStringRef) (int32, error) {
	if _translationCopyDestinationTypeSymbol == 0 {
		return 0, symbolCallError("TranslationCopyDestinationType", "10.3", _translationCopyDestinationTypeErr)
	}
	_r1 := appleffi.Call2(_translationCopyDestinationTypeSymbol, uintptr(inTranslation), uintptr(unsafe.Pointer(outDestinationType)))
	return int32(_r1), nil
}

// TranslationCopyDestinationType.
//
// It panics if TranslationCopyDestinationType is unavailable at run time;
// use [TryTranslationCopyDestinationType] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1459620-translationcopydestinationtype
func TranslationCopyDestinationType(inTranslation TranslationRef, outDestinationType *corefoundation.CFStringRef) int32 {
	result, callErr := TryTranslationCopyDestinationType(inTranslation, outDestinationType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _translationCopySourceTypeSymbol uintptr
var _translationCopySourceTypeErr error

// TryTranslationCopySourceType is like [TranslationCopySourceType] but returns an error
// instead of panicking if TranslationCopySourceType is unavailable at run time.
func TryTranslationCopySourceType(inTranslation TranslationRef, outSourceType *corefoundation.CFStringRef) (int32, error) {
	if _translationCopySourceTypeSymbol == 0 {
		return 0, symbolCallError("TranslationCopySourceType", "10.3", _translationCopySourceTypeErr)
	}
	_r1 := appleffi.Call2(_translationCopySourceTypeSymbol, uintptr(inTranslation), uintptr(unsafe.Pointer(outSourceType)))
	return int32(_r1), nil
}

// TranslationCopySourceType.
//
// It panics if TranslationCopySourceType is unavailable at run time;
// use [TryTranslationCopySourceType] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1459344-translationcopysourcetype
func TranslationCopySourceType(inTranslation TranslationRef, outSourceType *corefoundation.CFStringRef) int32 {
	result, callErr := TryTranslationCopySourceType(inTranslation, outSourceType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _translationCreateSymbol uintptr
var _translationCreateErr error

// TryTranslationCreate is like [TranslationCreate] but returns an error
// instead of panicking if TranslationCreate is unavailable at run time.
func TryTranslationCreate(inSourceType corefoundation.CFStringRef, inDestinationType corefoundation.CFStringRef, inTranslationFlags TranslationFlags, outTranslation *TranslationRef) (int32, error) {
	if _translationCreateSymbol == 0 {
		return 0, symbolCallError("TranslationCreate", "10.3", _translationCreateErr)
	}
	_r1 := appleffi.Call4(_translationCreateSymbol, uintptr(inSourceType), uintptr(inDestinationType), uintptr(inTranslationFlags), uintptr(unsafe.Pointer(outTranslation)))
	return int32(_r1), nil
}

// TranslationCreate.
//
// It panics if TranslationCreate is unavailable at run time;
// use [TryTranslationCreate] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1459231-translationcreate
func TranslationCreate(inSourceType corefoundation.CFStringRef, inDestinationType corefoundation.CFStringRef, inTranslationFlags TranslationFlags, outTranslation *TranslationRef) int32 {
	result, callErr := TryTranslationCreate(inSourceType, inDestinationType, inTranslationFlags, outTranslation)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _translationCreateWithSourceArraySymbol uintptr
var _translationCreateWithSourceArrayErr error

// TryTranslationCreateWithSourceArray is like [TranslationCreateWithSourceArray] but returns an error
// instead of panicking if TranslationCreateWithSourceArray is unavailable at run time.
func TryTranslationCreateWithSourceArray(inSourceTypes corefoundation.CFArrayRef, inTranslationFlags TranslationFlags, outDestinationTypes *corefoundation.CFArrayRef, outTranslations *corefoundation.CFDictionaryRef) (int32, error) {
	if _translationCreateWithSourceArraySymbol == 0 {
		return 0, symbolCallError("TranslationCreateWithSourceArray", "10.3", _translationCreateWithSourceArrayErr)
	}
	_r1 := appleffi.Call4(_translationCreateWithSourceArraySymbol, uintptr(inSourceTypes), uintptr(inTranslationFlags), uintptr(unsafe.Pointer(outDestinationTypes)), uintptr(unsafe.Pointer(outTranslations)))
	return int32(_r1), nil
}

// TranslationCreateWithSourceArray.
//
// It panics if TranslationCreateWithSourceArray is unavailable at run time;
// use [TryTranslationCreateWithSourceArray] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1464306-translationcreatewithsourcearray
func TranslationCreateWithSourceArray(inSourceTypes corefoundation.CFArrayRef, inTranslationFlags TranslationFlags, outDestinationTypes *corefoundation.CFArrayRef, outTranslations *corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryTranslationCreateWithSourceArray(inSourceTypes, inTranslationFlags, outDestinationTypes, outTranslations)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _translationGetTranslationFlagsSymbol uintptr
var _translationGetTranslationFlagsErr error

// TryTranslationGetTranslationFlags is like [TranslationGetTranslationFlags] but returns an error
// instead of panicking if TranslationGetTranslationFlags is unavailable at run time.
func TryTranslationGetTranslationFlags(inTranslation TranslationRef, outTranslationFlags *TranslationFlags) (int32, error) {
	if _translationGetTranslationFlagsSymbol == 0 {
		return 0, symbolCallError("TranslationGetTranslationFlags", "10.3", _translationGetTranslationFlagsErr)
	}
	_r1 := appleffi.Call2(_translationGetTranslationFlagsSymbol, uintptr(inTranslation), uintptr(unsafe.Pointer(outTranslationFlags)))
	return int32(_r1), nil
}

// TranslationGetTranslationFlags.
//
// It panics if TranslationGetTranslationFlags is unavailable at run time;
// use [TryTranslationGetTranslationFlags] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1459307-translationgettranslationflags
func TranslationGetTranslationFlags(inTranslation TranslationRef, outTranslationFlags *TranslationFlags) int32 {
	result, callErr := TryTranslationGetTranslationFlags(inTranslation, outTranslationFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _translationGetTypeIDSymbol uintptr
var _translationGetTypeIDErr error

// TryTranslationGetTypeID is like [TranslationGetTypeID] but returns an error
// instead of panicking if TranslationGetTypeID is unavailable at run time.
func TryTranslationGetTypeID() (uint, error) {
	if _translationGetTypeIDSymbol == 0 {
		return 0, symbolCallError("TranslationGetTypeID", "10.3", _translationGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_translationGetTypeIDSymbol)
	return uint(_r1), nil
}

// TranslationGetTypeID.
//
// It panics if TranslationGetTypeID is unavailable at run time;
// use [TryTranslationGetTypeID] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1463809-translationgettypeid
func TranslationGetTypeID() uint {
	result, callErr := TryTranslationGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _translationPerformForDataSymbol uintptr
var _translationPerformForDataErr error

// TryTranslationPerformForData is like [TranslationPerformForData] but returns an error
// instead of panicking if TranslationPerformForData is unavailable at run time.
func TryTranslationPerformForData(inTranslation TranslationRef, inSourceData corefoundation.CFDataRef, outDestinationData *corefoundation.CFDataRef) (int32, error) {
	if _translationPerformForDataSymbol == 0 {
		return 0, symbolCallError("TranslationPerformForData", "10.3", _translationPerformForDataErr)
	}
	_r1 := appleffi.Call3(_translationPerformForDataSymbol, uintptr(inTranslation), uintptr(inSourceData), uintptr(unsafe.Pointer(outDestinationData)))
	return int32(_r1), nil
}

// TranslationPerformForData.
//
// It panics if TranslationPerformForData is unavailable at run time;
// use [TryTranslationPerformForData] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1460828-translationperformfordata
func TranslationPerformForData(inTranslation TranslationRef, inSourceData corefoundation.CFDataRef, outDestinationData *corefoundation.CFDataRef) int32 {
	result, callErr := TryTranslationPerformForData(inTranslation, inSourceData, outDestinationData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _translationPerformForFileSymbol uintptr
var _translationPerformForFileErr error

// TryTranslationPerformForFile is like [TranslationPerformForFile] but returns an error
// instead of panicking if TranslationPerformForFile is unavailable at run time.
func TryTranslationPerformForFile(inTranslation TranslationRef, inSourceFile *coreservices.FSRef, inDestinationDirectory *coreservices.FSRef, inDestinationName corefoundation.CFStringRef, outTranslatedFile *coreservices.FSRef) (int32, error) {
	if _translationPerformForFileSymbol == 0 {
		return 0, symbolCallError("TranslationPerformForFile", "10.3", _translationPerformForFileErr)
	}
	_r1 := appleffi.Call5(_translationPerformForFileSymbol, uintptr(inTranslation), uintptr(unsafe.Pointer(inSourceFile)), uintptr(unsafe.Pointer(inDestinationDirectory)), uintptr(inDestinationName), uintptr(unsafe.Pointer(outTranslatedFile)))
	return int32(_r1), nil
}

// TranslationPerformForFile.
//
// It panics if TranslationPerformForFile is unavailable at run time;
// use [TryTranslationPerformForFile] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1464541-translationperformforfile
func TranslationPerformForFile(inTranslation TranslationRef, inSourceFile *coreservices.FSRef, inDestinationDirectory *coreservices.FSRef, inDestinationName corefoundation.CFStringRef, outTranslatedFile *coreservices.FSRef) int32 {
	result, callErr := TryTranslationPerformForFile(inTranslation, inSourceFile, inDestinationDirectory, inDestinationName, outTranslatedFile)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _translationPerformForURLSymbol uintptr
var _translationPerformForURLErr error

// TryTranslationPerformForURL is like [TranslationPerformForURL] but returns an error
// instead of panicking if TranslationPerformForURL is unavailable at run time.
func TryTranslationPerformForURL(inTranslation TranslationRef, inSourceURL corefoundation.CFURLRef, inDestinationURL corefoundation.CFURLRef, outTranslatedURL *corefoundation.CFURLRef) (int32, error) {
	if _translationPerformForURLSymbol == 0 {
		return 0, symbolCallError("TranslationPerformForURL", "10.3", _translationPerformForURLErr)
	}
	_r1 := appleffi.Call4(_translationPerformForURLSymbol, uintptr(inTranslation), uintptr(inSourceURL), uintptr(inDestinationURL), uintptr(unsafe.Pointer(outTranslatedURL)))
	return int32(_r1), nil
}

// TranslationPerformForURL.
//
// It panics if TranslationPerformForURL is unavailable at run time;
// use [TryTranslationPerformForURL] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/applicationservices/1460118-translationperformforurl
func TranslationPerformForURL(inTranslation TranslationRef, inSourceURL corefoundation.CFURLRef, inDestinationURL corefoundation.CFURLRef, outTranslatedURL *corefoundation.CFURLRef) int32 {
	result, callErr := TryTranslationPerformForURL(inTranslation, inSourceURL, inDestinationURL, outTranslatedURL)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _uAZoomChangeFocusSymbol uintptr
var _uAZoomChangeFocusErr error

// TryUAZoomChangeFocus is like [UAZoomChangeFocus] but returns an error
// instead of panicking if UAZoomChangeFocus is unavailable at run time.
func TryUAZoomChangeFocus(inRect *corefoundation.CGRect, inHighlightRect *corefoundation.CGRect, inType UAZoomChangeFocusType) (int32, error) {
	if _uAZoomChangeFocusSymbol == 0 {
		return 0, symbolCallError("UAZoomChangeFocus", "10.4", _uAZoomChangeFocusErr)
	}
	_r1 := appleffi.Call3(_uAZoomChangeFocusSymbol, uintptr(unsafe.Pointer(inRect)), uintptr(unsafe.Pointer(inHighlightRect)), uintptr(inType))
	return int32(_r1), nil
}

// UAZoomChangeFocus tells the Universal Access zoom feature where it should focus.
//
// It panics if UAZoomChangeFocus is unavailable at run time;
// use [TryUAZoomChangeFocus] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1458830-uazoomchangefocus
func UAZoomChangeFocus(inRect *corefoundation.CGRect, inHighlightRect *corefoundation.CGRect, inType UAZoomChangeFocusType) int32 {
	result, callErr := TryUAZoomChangeFocus(inRect, inHighlightRect, inType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _uAZoomEnabledSymbol uintptr
var _uAZoomEnabledErr error

// TryUAZoomEnabled is like [UAZoomEnabled] but returns an error
// instead of panicking if UAZoomEnabled is unavailable at run time.
func TryUAZoomEnabled() (bool, error) {
	if _uAZoomEnabledSymbol == 0 {
		return false, symbolCallError("UAZoomEnabled", "10.4", _uAZoomEnabledErr)
	}
	_r1 := appleffi.Call0(_uAZoomEnabledSymbol)
	return byte(_r1) != 0, nil
}

// UAZoomEnabled determines if the Universal Access zoom feature is enabled.
//
// It panics if UAZoomEnabled is unavailable at run time;
// use [TryUAZoomEnabled] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/applicationservices/1462288-uazoomenabled
func UAZoomEnabled() bool {
	result, callErr := TryUAZoomEnabled()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _useDictionary func(chan_ *SpeechChannelRecord, dictionary kernel.Handle) int16
var _useDictionaryErr error

// TryUseDictionary is like [UseDictionary] but returns an error
// instead of panicking if UseDictionary is unavailable at run time.
func TryUseDictionary(chan_ *SpeechChannelRecord, dictionary kernel.Handle) (int16, error) {
	if _useDictionary == nil {
		return 0, symbolCallError("UseDictionary", "10.0", _useDictionaryErr)
	}
	return _useDictionary(chan_, dictionary), nil
}

// UseDictionary installs the designated dictionary into a speech channel.
//
// It panics if UseDictionary is unavailable at run time;
// use [TryUseDictionary] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/applicationservices/1552255-usedictionary
func UseDictionary(chan_ *SpeechChannelRecord, dictionary kernel.Handle) int16 {
	result, callErr := TryUseDictionary(chan_, dictionary)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _useSpeechDictionarySymbol uintptr
var _useSpeechDictionaryErr error

// TryUseSpeechDictionary is like [UseSpeechDictionary] but returns an error
// instead of panicking if UseSpeechDictionary is unavailable at run time.
func TryUseSpeechDictionary(chan_ *SpeechChannelRecord, speechDictionary corefoundation.CFDictionaryRef) (int16, error) {
	if _useSpeechDictionarySymbol == 0 {
		return 0, symbolCallError("UseSpeechDictionary", "10.5", _useSpeechDictionaryErr)
	}
	_r1 := appleffi.Call2(_useSpeechDictionarySymbol, uintptr(unsafe.Pointer(chan_)), uintptr(speechDictionary))
	return int16(_r1), nil
}

// UseSpeechDictionary registers a speech dictionary with a speech channel.
//
// It panics if UseSpeechDictionary is unavailable at run time;
// use [TryUseSpeechDictionary] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 13.0.
//
// See: https://developer.apple.com/documentation/applicationservices/1463688-usespeechdictionary
func UseSpeechDictionary(chan_ *SpeechChannelRecord, speechDictionary corefoundation.CFDictionaryRef) int16 {
	result, callErr := TryUseSpeechDictionary(chan_, speechDictionary)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _wakeUpProcessSymbol uintptr
var _wakeUpProcessErr error

// TryWakeUpProcess is like [WakeUpProcess] but returns an error
// instead of panicking if WakeUpProcess is unavailable at run time.
func TryWakeUpProcess(PSN *ProcessSerialNumber) (int16, error) {
	if _wakeUpProcessSymbol == 0 {
		return 0, symbolCallError("WakeUpProcess", "10.0", _wakeUpProcessErr)
	}
	_r1 := appleffi.Call1(_wakeUpProcessSymbol, uintptr(unsafe.Pointer(PSN)))
	return int16(_r1), nil
}

// WakeUpProcess.
//
// It panics if WakeUpProcess is unavailable at run time;
// use [TryWakeUpProcess] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/applicationservices/1501091-wakeupprocess
func WakeUpProcess(PSN *ProcessSerialNumber) int16 {
	result, callErr := TryWakeUpProcess(PSN)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_aXAPIEnabledSymbol, &_aXAPIEnabledErr, frameworkHandle, "AXAPIEnabled", "10.0")
	registerSymbol(&_aXIsProcessTrustedSymbol, &_aXIsProcessTrustedErr, frameworkHandle, "AXIsProcessTrusted", "10.4")
	registerSymbol(&_aXIsProcessTrustedWithOptionsSymbol, &_aXIsProcessTrustedWithOptionsErr, frameworkHandle, "AXIsProcessTrustedWithOptions", "10.9")
	registerSymbol(&_aXMakeProcessTrustedSymbol, &_aXMakeProcessTrustedErr, frameworkHandle, "AXMakeProcessTrusted", "10.4")
	registerFunc(&_aXObserverAddNotification, &_aXObserverAddNotificationErr, frameworkHandle, "AXObserverAddNotification", "10.2")
	registerFunc(&_aXObserverCreate, &_aXObserverCreateErr, frameworkHandle, "AXObserverCreate", "10.2")
	registerFunc(&_aXObserverCreateWithInfoCallback, &_aXObserverCreateWithInfoCallbackErr, frameworkHandle, "AXObserverCreateWithInfoCallback", "10.9")
	registerFunc(&_aXObserverGetRunLoopSource, &_aXObserverGetRunLoopSourceErr, frameworkHandle, "AXObserverGetRunLoopSource", "10.2")
	registerSymbol(&_aXObserverGetTypeIDSymbol, &_aXObserverGetTypeIDErr, frameworkHandle, "AXObserverGetTypeID", "10.2")
	registerFunc(&_aXObserverRemoveNotification, &_aXObserverRemoveNotificationErr, frameworkHandle, "AXObserverRemoveNotification", "10.2")
	registerFunc(&_aXTextMarkerCreate, &_aXTextMarkerCreateErr, frameworkHandle, "AXTextMarkerCreate", "12.0")
	registerFunc(&_aXTextMarkerGetBytePtr, &_aXTextMarkerGetBytePtrErr, frameworkHandle, "AXTextMarkerGetBytePtr", "12.0")
	registerFunc(&_aXTextMarkerGetLength, &_aXTextMarkerGetLengthErr, frameworkHandle, "AXTextMarkerGetLength", "12.0")
	registerSymbol(&_aXTextMarkerGetTypeIDSymbol, &_aXTextMarkerGetTypeIDErr, frameworkHandle, "AXTextMarkerGetTypeID", "12.0")
	registerFunc(&_aXTextMarkerRangeCopyEndMarker, &_aXTextMarkerRangeCopyEndMarkerErr, frameworkHandle, "AXTextMarkerRangeCopyEndMarker", "12.0")
	registerFunc(&_aXTextMarkerRangeCopyStartMarker, &_aXTextMarkerRangeCopyStartMarkerErr, frameworkHandle, "AXTextMarkerRangeCopyStartMarker", "12.0")
	registerFunc(&_aXTextMarkerRangeCreate, &_aXTextMarkerRangeCreateErr, frameworkHandle, "AXTextMarkerRangeCreate", "12.0")
	registerFunc(&_aXTextMarkerRangeCreateWithBytes, &_aXTextMarkerRangeCreateWithBytesErr, frameworkHandle, "AXTextMarkerRangeCreateWithBytes", "12.0")
	registerSymbol(&_aXTextMarkerRangeGetTypeIDSymbol, &_aXTextMarkerRangeGetTypeIDErr, frameworkHandle, "AXTextMarkerRangeGetTypeID", "12.0")
	registerFunc(&_aXUIElementCopyActionDescription, &_aXUIElementCopyActionDescriptionErr, frameworkHandle, "AXUIElementCopyActionDescription", "10.2")
	registerFunc(&_aXUIElementCopyActionNames, &_aXUIElementCopyActionNamesErr, frameworkHandle, "AXUIElementCopyActionNames", "10.2")
	registerFunc(&_aXUIElementCopyAttributeNames, &_aXUIElementCopyAttributeNamesErr, frameworkHandle, "AXUIElementCopyAttributeNames", "10.2")
	registerFunc(&_aXUIElementCopyAttributeValue, &_aXUIElementCopyAttributeValueErr, frameworkHandle, "AXUIElementCopyAttributeValue", "10.2")
	registerFunc(&_aXUIElementCopyAttributeValues, &_aXUIElementCopyAttributeValuesErr, frameworkHandle, "AXUIElementCopyAttributeValues", "10.2")
	registerFunc(&_aXUIElementCopyElementAtPosition, &_aXUIElementCopyElementAtPositionErr, frameworkHandle, "AXUIElementCopyElementAtPosition", "10.2")
	registerFunc(&_aXUIElementCopyMultipleAttributeValues, &_aXUIElementCopyMultipleAttributeValuesErr, frameworkHandle, "AXUIElementCopyMultipleAttributeValues", "10.4")
	registerFunc(&_aXUIElementCopyParameterizedAttributeNames, &_aXUIElementCopyParameterizedAttributeNamesErr, frameworkHandle, "AXUIElementCopyParameterizedAttributeNames", "10.3")
	registerFunc(&_aXUIElementCopyParameterizedAttributeValue, &_aXUIElementCopyParameterizedAttributeValueErr, frameworkHandle, "AXUIElementCopyParameterizedAttributeValue", "10.3")
	registerFunc(&_aXUIElementCreateApplication, &_aXUIElementCreateApplicationErr, frameworkHandle, "AXUIElementCreateApplication", "10.2")
	registerFunc(&_aXUIElementCreateSystemWide, &_aXUIElementCreateSystemWideErr, frameworkHandle, "AXUIElementCreateSystemWide", "10.2")
	registerFunc(&_aXUIElementGetAttributeValueCount, &_aXUIElementGetAttributeValueCountErr, frameworkHandle, "AXUIElementGetAttributeValueCount", "10.2")
	registerFunc(&_aXUIElementGetPid, &_aXUIElementGetPidErr, frameworkHandle, "AXUIElementGetPid", "10.2")
	registerSymbol(&_aXUIElementGetTypeIDSymbol, &_aXUIElementGetTypeIDErr, frameworkHandle, "AXUIElementGetTypeID", "10.2")
	registerFunc(&_aXUIElementIsAttributeSettable, &_aXUIElementIsAttributeSettableErr, frameworkHandle, "AXUIElementIsAttributeSettable", "10.2")
	registerFunc(&_aXUIElementPerformAction, &_aXUIElementPerformActionErr, frameworkHandle, "AXUIElementPerformAction", "10.2")
	registerFunc(&_aXUIElementPostKeyboardEvent, &_aXUIElementPostKeyboardEventErr, frameworkHandle, "AXUIElementPostKeyboardEvent", "10.0")
	registerFunc(&_aXUIElementSetAttributeValue, &_aXUIElementSetAttributeValueErr, frameworkHandle, "AXUIElementSetAttributeValue", "10.2")
	registerFunc(&_aXUIElementSetMessagingTimeout, &_aXUIElementSetMessagingTimeoutErr, frameworkHandle, "AXUIElementSetMessagingTimeout", "10.4")
	registerFunc(&_aXValueCreate, &_aXValueCreateErr, frameworkHandle, "AXValueCreate", "10.2")
	registerFunc(&_aXValueGetType, &_aXValueGetTypeErr, frameworkHandle, "AXValueGetType", "10.2")
	registerSymbol(&_aXValueGetTypeIDSymbol, &_aXValueGetTypeIDErr, frameworkHandle, "AXValueGetTypeID", "10.3")
	registerFunc(&_aXValueGetValue, &_aXValueGetValueErr, frameworkHandle, "AXValueGetValue", "10.2")
	registerSymbol(&_continueSpeechSymbol, &_continueSpeechErr, frameworkHandle, "ContinueSpeech", "10.0")
	registerSymbol(&_copyPhonemesFromTextSymbol, &_copyPhonemesFromTextErr, frameworkHandle, "CopyPhonemesFromText", "10.5")
	registerSymbol(&_copyProcessNameSymbol, &_copyProcessNameErr, frameworkHandle, "CopyProcessName", "10.0")
	registerSymbol(&_copySpeechPropertySymbol, &_copySpeechPropertyErr, frameworkHandle, "CopySpeechProperty", "10.5")
	registerSymbol(&_countVoicesSymbol, &_countVoicesErr, frameworkHandle, "CountVoices", "10.0")
	registerFunc(&_disposeIconActionUPP, &_disposeIconActionUPPErr, frameworkHandle, "DisposeIconActionUPP", "10.0")
	registerFunc(&_disposeIconGetterUPP, &_disposeIconGetterUPPErr, frameworkHandle, "DisposeIconGetterUPP", "10.0")
	registerSymbol(&_disposeSpeechChannelSymbol, &_disposeSpeechChannelErr, frameworkHandle, "DisposeSpeechChannel", "10.0")
	registerFunc(&_disposeSpeechDoneUPP, &_disposeSpeechDoneUPPErr, frameworkHandle, "DisposeSpeechDoneUPP", "10.0")
	registerFunc(&_disposeSpeechErrorUPP, &_disposeSpeechErrorUPPErr, frameworkHandle, "DisposeSpeechErrorUPP", "10.0")
	registerFunc(&_disposeSpeechPhonemeUPP, &_disposeSpeechPhonemeUPPErr, frameworkHandle, "DisposeSpeechPhonemeUPP", "10.0")
	registerFunc(&_disposeSpeechSyncUPP, &_disposeSpeechSyncUPPErr, frameworkHandle, "DisposeSpeechSyncUPP", "10.0")
	registerFunc(&_disposeSpeechTextDoneUPP, &_disposeSpeechTextDoneUPPErr, frameworkHandle, "DisposeSpeechTextDoneUPP", "10.0")
	registerFunc(&_disposeSpeechWordUPP, &_disposeSpeechWordUPPErr, frameworkHandle, "DisposeSpeechWordUPP", "10.0")
	registerSymbol(&_exitToShellSymbol, &_exitToShellErr, frameworkHandle, "ExitToShell", "10.0")
	registerSymbol(&_getCurrentProcessSymbol, &_getCurrentProcessErr, frameworkHandle, "GetCurrentProcess", "10.0")
	registerSymbol(&_getFrontProcessSymbol, &_getFrontProcessErr, frameworkHandle, "GetFrontProcess", "10.0")
	registerFunc(&_getIconFamilyData, &_getIconFamilyDataErr, frameworkHandle, "GetIconFamilyData", "10.0")
	registerSymbol(&_getIconRefVariantSymbol, &_getIconRefVariantErr, frameworkHandle, "GetIconRefVariant", "10.0")
	registerSymbol(&_getIndVoiceSymbol, &_getIndVoiceErr, frameworkHandle, "GetIndVoice", "10.0")
	registerSymbol(&_getNextProcessSymbol, &_getNextProcessErr, frameworkHandle, "GetNextProcess", "10.0")
	registerSymbol(&_getProcessBundleLocationSymbol, &_getProcessBundleLocationErr, frameworkHandle, "GetProcessBundleLocation", "10.0")
	registerSymbol(&_getProcessForPIDSymbol, &_getProcessForPIDErr, frameworkHandle, "GetProcessForPID", "10.0")
	registerSymbol(&_getProcessInformationSymbol, &_getProcessInformationErr, frameworkHandle, "GetProcessInformation", "10.0")
	registerSymbol(&_getProcessPIDSymbol, &_getProcessPIDErr, frameworkHandle, "GetProcessPID", "10.0")
	registerSymbol(&_getSpeechInfoSymbol, &_getSpeechInfoErr, frameworkHandle, "GetSpeechInfo", "10.0")
	registerSymbol(&_getSpeechPitchSymbol, &_getSpeechPitchErr, frameworkHandle, "GetSpeechPitch", "10.0")
	registerSymbol(&_getSpeechRateSymbol, &_getSpeechRateErr, frameworkHandle, "GetSpeechRate", "10.0")
	registerSymbol(&_getVoiceDescriptionSymbol, &_getVoiceDescriptionErr, frameworkHandle, "GetVoiceDescription", "10.0")
	registerSymbol(&_getVoiceInfoSymbol, &_getVoiceInfoErr, frameworkHandle, "GetVoiceInfo", "10.0")
	registerSymbol(&_hIShapeContainsPointSymbol, &_hIShapeContainsPointErr, frameworkHandle, "HIShapeContainsPoint", "10.2")
	registerSymbol(&_hIShapeCreateCopySymbol, &_hIShapeCreateCopyErr, frameworkHandle, "HIShapeCreateCopy", "10.2")
	registerSymbol(&_hIShapeCreateDifferenceSymbol, &_hIShapeCreateDifferenceErr, frameworkHandle, "HIShapeCreateDifference", "10.2")
	registerSymbol(&_hIShapeCreateEmptySymbol, &_hIShapeCreateEmptyErr, frameworkHandle, "HIShapeCreateEmpty", "10.4")
	registerSymbol(&_hIShapeCreateIntersectionSymbol, &_hIShapeCreateIntersectionErr, frameworkHandle, "HIShapeCreateIntersection", "10.2")
	registerSymbol(&_hIShapeCreateMutableSymbol, &_hIShapeCreateMutableErr, frameworkHandle, "HIShapeCreateMutable", "10.2")
	registerSymbol(&_hIShapeCreateMutableCopySymbol, &_hIShapeCreateMutableCopyErr, frameworkHandle, "HIShapeCreateMutableCopy", "10.2")
	registerSymbol(&_hIShapeCreateMutableWithRectSymbol, &_hIShapeCreateMutableWithRectErr, frameworkHandle, "HIShapeCreateMutableWithRect", "10.5")
	registerSymbol(&_hIShapeCreateUnionSymbol, &_hIShapeCreateUnionErr, frameworkHandle, "HIShapeCreateUnion", "10.2")
	registerSymbol(&_hIShapeCreateWithQDRgnSymbol, &_hIShapeCreateWithQDRgnErr, frameworkHandle, "HIShapeCreateWithQDRgn", "10.2")
	registerSymbol(&_hIShapeCreateWithRectSymbol, &_hIShapeCreateWithRectErr, frameworkHandle, "HIShapeCreateWithRect", "10.2")
	registerSymbol(&_hIShapeCreateXorSymbol, &_hIShapeCreateXorErr, frameworkHandle, "HIShapeCreateXor", "10.5")
	registerSymbol(&_hIShapeDifferenceSymbol, &_hIShapeDifferenceErr, frameworkHandle, "HIShapeDifference", "10.2")
	registerFunc(&_hIShapeEnumerate, &_hIShapeEnumerateErr, frameworkHandle, "HIShapeEnumerate", "10.5")
	registerSymbol(&_hIShapeGetAsQDRgnSymbol, &_hIShapeGetAsQDRgnErr, frameworkHandle, "HIShapeGetAsQDRgn", "10.2")
	registerSymbol(&_hIShapeGetBoundsSymbol, &_hIShapeGetBoundsErr, frameworkHandle, "HIShapeGetBounds", "10.2")
	registerSymbol(&_hIShapeGetTypeIDSymbol, &_hIShapeGetTypeIDErr, frameworkHandle, "HIShapeGetTypeID", "10.2")
	registerSymbol(&_hIShapeInsetSymbol, &_hIShapeInsetErr, frameworkHandle, "HIShapeInset", "10.5")
	registerSymbol(&_hIShapeIntersectSymbol, &_hIShapeIntersectErr, frameworkHandle, "HIShapeIntersect", "10.2")
	registerSymbol(&_hIShapeIntersectsRectSymbol, &_hIShapeIntersectsRectErr, frameworkHandle, "HIShapeIntersectsRect", "10.4")
	registerSymbol(&_hIShapeIsEmptySymbol, &_hIShapeIsEmptyErr, frameworkHandle, "HIShapeIsEmpty", "10.2")
	registerSymbol(&_hIShapeIsRectangularSymbol, &_hIShapeIsRectangularErr, frameworkHandle, "HIShapeIsRectangular", "10.2")
	registerSymbol(&_hIShapeOffsetSymbol, &_hIShapeOffsetErr, frameworkHandle, "HIShapeOffset", "10.2")
	registerSymbol(&_hIShapeReplacePathInCGContextSymbol, &_hIShapeReplacePathInCGContextErr, frameworkHandle, "HIShapeReplacePathInCGContext", "10.2")
	registerSymbol(&_hIShapeSetEmptySymbol, &_hIShapeSetEmptyErr, frameworkHandle, "HIShapeSetEmpty", "10.2")
	registerSymbol(&_hIShapeSetWithShapeSymbol, &_hIShapeSetWithShapeErr, frameworkHandle, "HIShapeSetWithShape", "10.5")
	registerSymbol(&_hIShapeUnionSymbol, &_hIShapeUnionErr, frameworkHandle, "HIShapeUnion", "10.2")
	registerSymbol(&_hIShapeUnionWithRectSymbol, &_hIShapeUnionWithRectErr, frameworkHandle, "HIShapeUnionWithRect", "10.5")
	registerSymbol(&_hIShapeXorSymbol, &_hIShapeXorErr, frameworkHandle, "HIShapeXor", "10.5")
	registerFunc(&_iCAddMapEntry, &_iCAddMapEntryErr, frameworkHandle, "ICAddMapEntry", "10.0")
	registerFunc(&_iCAddProfile, &_iCAddProfileErr, frameworkHandle, "ICAddProfile", "10.0")
	registerFunc(&_iCBegin, &_iCBeginErr, frameworkHandle, "ICBegin", "10.0")
	registerFunc(&_iCCountMapEntries, &_iCCountMapEntriesErr, frameworkHandle, "ICCountMapEntries", "10.0")
	registerFunc(&_iCCountPref, &_iCCountPrefErr, frameworkHandle, "ICCountPref", "10.0")
	registerFunc(&_iCCountProfiles, &_iCCountProfilesErr, frameworkHandle, "ICCountProfiles", "10.0")
	registerFunc(&_iCCreateGURLEvent, &_iCCreateGURLEventErr, frameworkHandle, "ICCreateGURLEvent", "10.0")
	registerFunc(&_iCDeleteMapEntry, &_iCDeleteMapEntryErr, frameworkHandle, "ICDeleteMapEntry", "10.0")
	registerFunc(&_iCDeletePref, &_iCDeletePrefErr, frameworkHandle, "ICDeletePref", "10.0")
	registerFunc(&_iCDeleteProfile, &_iCDeleteProfileErr, frameworkHandle, "ICDeleteProfile", "10.0")
	registerFunc(&_iCEditPreferences, &_iCEditPreferencesErr, frameworkHandle, "ICEditPreferences", "10.0")
	registerFunc(&_iCEnd, &_iCEndErr, frameworkHandle, "ICEnd", "10.0")
	registerFunc(&_iCFindPrefHandle, &_iCFindPrefHandleErr, frameworkHandle, "ICFindPrefHandle", "10.0")
	registerFunc(&_iCGetConfigName, &_iCGetConfigNameErr, frameworkHandle, "ICGetConfigName", "10.0")
	registerFunc(&_iCGetCurrentProfile, &_iCGetCurrentProfileErr, frameworkHandle, "ICGetCurrentProfile", "10.0")
	registerFunc(&_iCGetDefaultPref, &_iCGetDefaultPrefErr, frameworkHandle, "ICGetDefaultPref", "10.0")
	registerFunc(&_iCGetIndMapEntry, &_iCGetIndMapEntryErr, frameworkHandle, "ICGetIndMapEntry", "10.0")
	registerFunc(&_iCGetIndPref, &_iCGetIndPrefErr, frameworkHandle, "ICGetIndPref", "10.0")
	registerFunc(&_iCGetIndProfile, &_iCGetIndProfileErr, frameworkHandle, "ICGetIndProfile", "10.0")
	registerFunc(&_iCGetMapEntry, &_iCGetMapEntryErr, frameworkHandle, "ICGetMapEntry", "10.0")
	registerFunc(&_iCGetPerm, &_iCGetPermErr, frameworkHandle, "ICGetPerm", "10.0")
	registerFunc(&_iCGetPref, &_iCGetPrefErr, frameworkHandle, "ICGetPref", "10.0")
	registerFunc(&_iCGetPrefHandle, &_iCGetPrefHandleErr, frameworkHandle, "ICGetPrefHandle", "10.0")
	registerFunc(&_iCGetProfileName, &_iCGetProfileNameErr, frameworkHandle, "ICGetProfileName", "10.0")
	registerFunc(&_iCGetSeed, &_iCGetSeedErr, frameworkHandle, "ICGetSeed", "10.0")
	registerFunc(&_iCGetVersion, &_iCGetVersionErr, frameworkHandle, "ICGetVersion", "10.0")
	registerFunc(&_iCLaunchURL, &_iCLaunchURLErr, frameworkHandle, "ICLaunchURL", "10.0")
	registerFunc(&_iCMapEntriesFilename, &_iCMapEntriesFilenameErr, frameworkHandle, "ICMapEntriesFilename", "10.0")
	registerFunc(&_iCMapEntriesTypeCreator, &_iCMapEntriesTypeCreatorErr, frameworkHandle, "ICMapEntriesTypeCreator", "10.0")
	registerFunc(&_iCMapFilename, &_iCMapFilenameErr, frameworkHandle, "ICMapFilename", "10.0")
	registerFunc(&_iCMapTypeCreator, &_iCMapTypeCreatorErr, frameworkHandle, "ICMapTypeCreator", "10.0")
	registerFunc(&_iCParseURL, &_iCParseURLErr, frameworkHandle, "ICParseURL", "10.0")
	registerFunc(&_iCSendGURLEvent, &_iCSendGURLEventErr, frameworkHandle, "ICSendGURLEvent", "10.0")
	registerFunc(&_iCSetCurrentProfile, &_iCSetCurrentProfileErr, frameworkHandle, "ICSetCurrentProfile", "10.0")
	registerFunc(&_iCSetMapEntry, &_iCSetMapEntryErr, frameworkHandle, "ICSetMapEntry", "10.0")
	registerFunc(&_iCSetPref, &_iCSetPrefErr, frameworkHandle, "ICSetPref", "10.0")
	registerFunc(&_iCSetPrefHandle, &_iCSetPrefHandleErr, frameworkHandle, "ICSetPrefHandle", "10.0")
	registerFunc(&_iCSetProfileName, &_iCSetProfileNameErr, frameworkHandle, "ICSetProfileName", "10.0")
	registerSymbol(&_iCStartSymbol, &_iCStartErr, frameworkHandle, "ICStart", "10.0")
	registerFunc(&_iCStop, &_iCStopErr, frameworkHandle, "ICStop", "10.0")
	registerSymbol(&_iconRefContainsCGPointSymbol, &_iconRefContainsCGPointErr, frameworkHandle, "IconRefContainsCGPoint", "10.5")
	registerSymbol(&_iconRefIntersectsCGRectSymbol, &_iconRefIntersectsCGRectErr, frameworkHandle, "IconRefIntersectsCGRect", "10.5")
	registerSymbol(&_iconRefToHIShapeSymbol, &_iconRefToHIShapeErr, frameworkHandle, "IconRefToHIShape", "10.5")
	registerSymbol(&_iconRefToIconFamilySymbol, &_iconRefToIconFamilyErr, frameworkHandle, "IconRefToIconFamily", "10.0")
	registerFunc(&_invokeIconActionUPP, &_invokeIconActionUPPErr, frameworkHandle, "InvokeIconActionUPP", "10.0")
	registerFunc(&_invokeIconGetterUPP, &_invokeIconGetterUPPErr, frameworkHandle, "InvokeIconGetterUPP", "10.0")
	registerFunc(&_invokeSpeechDoneUPP, &_invokeSpeechDoneUPPErr, frameworkHandle, "InvokeSpeechDoneUPP", "10.0")
	registerFunc(&_invokeSpeechErrorUPP, &_invokeSpeechErrorUPPErr, frameworkHandle, "InvokeSpeechErrorUPP", "10.0")
	registerFunc(&_invokeSpeechPhonemeUPP, &_invokeSpeechPhonemeUPPErr, frameworkHandle, "InvokeSpeechPhonemeUPP", "10.0")
	registerFunc(&_invokeSpeechSyncUPP, &_invokeSpeechSyncUPPErr, frameworkHandle, "InvokeSpeechSyncUPP", "10.0")
	registerFunc(&_invokeSpeechTextDoneUPP, &_invokeSpeechTextDoneUPPErr, frameworkHandle, "InvokeSpeechTextDoneUPP", "10.0")
	registerFunc(&_invokeSpeechWordUPP, &_invokeSpeechWordUPPErr, frameworkHandle, "InvokeSpeechWordUPP", "10.0")
	registerSymbol(&_isIconRefMaskEmptySymbol, &_isIconRefMaskEmptyErr, frameworkHandle, "IsIconRefMaskEmpty", "10.0")
	registerSymbol(&_isProcessVisibleSymbol, &_isProcessVisibleErr, frameworkHandle, "IsProcessVisible", "10.1")
	registerSymbol(&_killProcessSymbol, &_killProcessErr, frameworkHandle, "KillProcess", "10.2")
	registerFunc(&_launchApplication, &_launchApplicationErr, frameworkHandle, "LaunchApplication", "10.0")
	registerSymbol(&_makeVoiceSpecSymbol, &_makeVoiceSpecErr, frameworkHandle, "MakeVoiceSpec", "10.0")
	registerFunc(&_newIconActionUPP, &_newIconActionUPPErr, frameworkHandle, "NewIconActionUPP", "10.0")
	registerFunc(&_newIconGetterUPP, &_newIconGetterUPPErr, frameworkHandle, "NewIconGetterUPP", "10.0")
	registerSymbol(&_newSpeechChannelSymbol, &_newSpeechChannelErr, frameworkHandle, "NewSpeechChannel", "10.0")
	registerFunc(&_newSpeechDoneUPP, &_newSpeechDoneUPPErr, frameworkHandle, "NewSpeechDoneUPP", "10.0")
	registerFunc(&_newSpeechErrorUPP, &_newSpeechErrorUPPErr, frameworkHandle, "NewSpeechErrorUPP", "10.0")
	registerFunc(&_newSpeechPhonemeUPP, &_newSpeechPhonemeUPPErr, frameworkHandle, "NewSpeechPhonemeUPP", "10.0")
	registerFunc(&_newSpeechSyncUPP, &_newSpeechSyncUPPErr, frameworkHandle, "NewSpeechSyncUPP", "10.0")
	registerFunc(&_newSpeechTextDoneUPP, &_newSpeechTextDoneUPPErr, frameworkHandle, "NewSpeechTextDoneUPP", "10.0")
	registerFunc(&_newSpeechWordUPP, &_newSpeechWordUPPErr, frameworkHandle, "NewSpeechWordUPP", "10.0")
	registerSymbol(&_pMCGImageCreateWithEPSDataProviderSymbol, &_pMCGImageCreateWithEPSDataProviderErr, frameworkHandle, "PMCGImageCreateWithEPSDataProvider", "10.1")
	registerSymbol(&_pMCopyAvailablePPDsSymbol, &_pMCopyAvailablePPDsErr, frameworkHandle, "PMCopyAvailablePPDs", "10.3")
	registerSymbol(&_pMCopyLocalizedPPDSymbol, &_pMCopyLocalizedPPDErr, frameworkHandle, "PMCopyLocalizedPPD", "10.3")
	registerSymbol(&_pMCopyPPDDataSymbol, &_pMCopyPPDDataErr, frameworkHandle, "PMCopyPPDData", "10.3")
	registerSymbol(&_pMCopyPageFormatSymbol, &_pMCopyPageFormatErr, frameworkHandle, "PMCopyPageFormat", "10.0")
	registerSymbol(&_pMCopyPrintSettingsSymbol, &_pMCopyPrintSettingsErr, frameworkHandle, "PMCopyPrintSettings", "10.0")
	registerSymbol(&_pMCreateGenericPrinterSymbol, &_pMCreateGenericPrinterErr, frameworkHandle, "PMCreateGenericPrinter", "10.5")
	registerSymbol(&_pMCreatePageFormatSymbol, &_pMCreatePageFormatErr, frameworkHandle, "PMCreatePageFormat", "10.0")
	registerSymbol(&_pMCreatePageFormatWithPMPaperSymbol, &_pMCreatePageFormatWithPMPaperErr, frameworkHandle, "PMCreatePageFormatWithPMPaper", "10.3")
	registerSymbol(&_pMCreatePrintSettingsSymbol, &_pMCreatePrintSettingsErr, frameworkHandle, "PMCreatePrintSettings", "10.0")
	registerSymbol(&_pMCreateSessionSymbol, &_pMCreateSessionErr, frameworkHandle, "PMCreateSession", "10.0")
	registerSymbol(&_pMGetAdjustedPageRectSymbol, &_pMGetAdjustedPageRectErr, frameworkHandle, "PMGetAdjustedPageRect", "10.0")
	registerSymbol(&_pMGetAdjustedPaperRectSymbol, &_pMGetAdjustedPaperRectErr, frameworkHandle, "PMGetAdjustedPaperRect", "10.0")
	registerSymbol(&_pMGetCollateSymbol, &_pMGetCollateErr, frameworkHandle, "PMGetCollate", "10.2")
	registerSymbol(&_pMGetCopiesSymbol, &_pMGetCopiesErr, frameworkHandle, "PMGetCopies", "10.0")
	registerSymbol(&_pMGetDuplexSymbol, &_pMGetDuplexErr, frameworkHandle, "PMGetDuplex", "10.4")
	registerSymbol(&_pMGetFirstPageSymbol, &_pMGetFirstPageErr, frameworkHandle, "PMGetFirstPage", "10.0")
	registerSymbol(&_pMGetLastPageSymbol, &_pMGetLastPageErr, frameworkHandle, "PMGetLastPage", "10.0")
	registerSymbol(&_pMGetOrientationSymbol, &_pMGetOrientationErr, frameworkHandle, "PMGetOrientation", "10.0")
	registerSymbol(&_pMGetPageFormatExtendedDataSymbol, &_pMGetPageFormatExtendedDataErr, frameworkHandle, "PMGetPageFormatExtendedData", "10.0")
	registerSymbol(&_pMGetPageFormatPaperSymbol, &_pMGetPageFormatPaperErr, frameworkHandle, "PMGetPageFormatPaper", "10.3")
	registerSymbol(&_pMGetPageRangeSymbol, &_pMGetPageRangeErr, frameworkHandle, "PMGetPageRange", "10.0")
	registerFunc(&_pMGetScale, &_pMGetScaleErr, frameworkHandle, "PMGetScale", "10.0")
	registerSymbol(&_pMGetUnadjustedPageRectSymbol, &_pMGetUnadjustedPageRectErr, frameworkHandle, "PMGetUnadjustedPageRect", "10.0")
	registerSymbol(&_pMGetUnadjustedPaperRectSymbol, &_pMGetUnadjustedPaperRectErr, frameworkHandle, "PMGetUnadjustedPaperRect", "10.0")
	registerSymbol(&_pMPageFormatCreateDataRepresentationSymbol, &_pMPageFormatCreateDataRepresentationErr, frameworkHandle, "PMPageFormatCreateDataRepresentation", "10.5")
	registerSymbol(&_pMPageFormatCreateWithDataRepresentationSymbol, &_pMPageFormatCreateWithDataRepresentationErr, frameworkHandle, "PMPageFormatCreateWithDataRepresentation", "10.5")
	registerSymbol(&_pMPageFormatGetPrinterIDSymbol, &_pMPageFormatGetPrinterIDErr, frameworkHandle, "PMPageFormatGetPrinterID", "10.5")
	registerSymbol(&_pMPaperCreateCustomSymbol, &_pMPaperCreateCustomErr, frameworkHandle, "PMPaperCreateCustom", "10.5")
	registerSymbol(&_pMPaperCreateLocalizedNameSymbol, &_pMPaperCreateLocalizedNameErr, frameworkHandle, "PMPaperCreateLocalizedName", "10.5")
	registerFunc(&_pMPaperGetHeight, &_pMPaperGetHeightErr, frameworkHandle, "PMPaperGetHeight", "10.3")
	registerSymbol(&_pMPaperGetIDSymbol, &_pMPaperGetIDErr, frameworkHandle, "PMPaperGetID", "10.3")
	registerSymbol(&_pMPaperGetMarginsSymbol, &_pMPaperGetMarginsErr, frameworkHandle, "PMPaperGetMargins", "10.3")
	registerSymbol(&_pMPaperGetPPDPaperNameSymbol, &_pMPaperGetPPDPaperNameErr, frameworkHandle, "PMPaperGetPPDPaperName", "10.5")
	registerSymbol(&_pMPaperGetPrinterIDSymbol, &_pMPaperGetPrinterIDErr, frameworkHandle, "PMPaperGetPrinterID", "10.5")
	registerFunc(&_pMPaperGetWidth, &_pMPaperGetWidthErr, frameworkHandle, "PMPaperGetWidth", "10.3")
	registerSymbol(&_pMPaperIsCustomSymbol, &_pMPaperIsCustomErr, frameworkHandle, "PMPaperIsCustom", "10.5")
	registerFunc(&_pMPresetCopyName, &_pMPresetCopyNameErr, frameworkHandle, "PMPresetCopyName", "10.3")
	registerFunc(&_pMPresetCreatePrintSettings, &_pMPresetCreatePrintSettingsErr, frameworkHandle, "PMPresetCreatePrintSettings", "10.3")
	registerFunc(&_pMPresetGetAttributes, &_pMPresetGetAttributesErr, frameworkHandle, "PMPresetGetAttributes", "10.3")
	registerSymbol(&_pMPrintSettingsCopyAsDictionarySymbol, &_pMPrintSettingsCopyAsDictionaryErr, frameworkHandle, "PMPrintSettingsCopyAsDictionary", "10.5")
	registerSymbol(&_pMPrintSettingsCopyKeysSymbol, &_pMPrintSettingsCopyKeysErr, frameworkHandle, "PMPrintSettingsCopyKeys", "10.5")
	registerSymbol(&_pMPrintSettingsCreateDataRepresentationSymbol, &_pMPrintSettingsCreateDataRepresentationErr, frameworkHandle, "PMPrintSettingsCreateDataRepresentation", "10.5")
	registerSymbol(&_pMPrintSettingsCreateWithDataRepresentationSymbol, &_pMPrintSettingsCreateWithDataRepresentationErr, frameworkHandle, "PMPrintSettingsCreateWithDataRepresentation", "10.5")
	registerSymbol(&_pMPrintSettingsGetJobNameSymbol, &_pMPrintSettingsGetJobNameErr, frameworkHandle, "PMPrintSettingsGetJobName", "10.4")
	registerSymbol(&_pMPrintSettingsGetValueSymbol, &_pMPrintSettingsGetValueErr, frameworkHandle, "PMPrintSettingsGetValue", "10.4")
	registerSymbol(&_pMPrintSettingsSetJobNameSymbol, &_pMPrintSettingsSetJobNameErr, frameworkHandle, "PMPrintSettingsSetJobName", "10.4")
	registerFunc(&_pMPrintSettingsSetValue, &_pMPrintSettingsSetValueErr, frameworkHandle, "PMPrintSettingsSetValue", "10.4")
	registerSymbol(&_pMPrintSettingsToOptionsSymbol, &_pMPrintSettingsToOptionsErr, frameworkHandle, "PMPrintSettingsToOptions", "10.3")
	registerSymbol(&_pMPrintSettingsToOptionsWithPrinterAndPageFormatSymbol, &_pMPrintSettingsToOptionsWithPrinterAndPageFormatErr, frameworkHandle, "PMPrintSettingsToOptionsWithPrinterAndPageFormat", "10.5")
	registerSymbol(&_pMPrinterCopyDescriptionURLSymbol, &_pMPrinterCopyDescriptionURLErr, frameworkHandle, "PMPrinterCopyDescriptionURL", "10.4")
	registerSymbol(&_pMPrinterCopyDeviceURISymbol, &_pMPrinterCopyDeviceURIErr, frameworkHandle, "PMPrinterCopyDeviceURI", "10.4")
	registerSymbol(&_pMPrinterCopyHostNameSymbol, &_pMPrinterCopyHostNameErr, frameworkHandle, "PMPrinterCopyHostName", "10.3")
	registerSymbol(&_pMPrinterCopyPresetsSymbol, &_pMPrinterCopyPresetsErr, frameworkHandle, "PMPrinterCopyPresets", "10.3")
	registerSymbol(&_pMPrinterCopyStateSymbol, &_pMPrinterCopyStateErr, frameworkHandle, "PMPrinterCopyState", "10.6")
	registerSymbol(&_pMPrinterCreateFromPrinterIDSymbol, &_pMPrinterCreateFromPrinterIDErr, frameworkHandle, "PMPrinterCreateFromPrinterID", "10.4")
	registerSymbol(&_pMPrinterGetCommInfoSymbol, &_pMPrinterGetCommInfoErr, frameworkHandle, "PMPrinterGetCommInfo", "10.3")
	registerSymbol(&_pMPrinterGetDriverCreatorSymbol, &_pMPrinterGetDriverCreatorErr, frameworkHandle, "PMPrinterGetDriverCreator", "10.0")
	registerSymbol(&_pMPrinterGetDriverReleaseInfoSymbol, &_pMPrinterGetDriverReleaseInfoErr, frameworkHandle, "PMPrinterGetDriverReleaseInfo", "10.0")
	registerSymbol(&_pMPrinterGetIDSymbol, &_pMPrinterGetIDErr, frameworkHandle, "PMPrinterGetID", "10.2")
	registerSymbol(&_pMPrinterGetIndexedPrinterResolutionSymbol, &_pMPrinterGetIndexedPrinterResolutionErr, frameworkHandle, "PMPrinterGetIndexedPrinterResolution", "10.0")
	registerSymbol(&_pMPrinterGetLanguageInfoSymbol, &_pMPrinterGetLanguageInfoErr, frameworkHandle, "PMPrinterGetLanguageInfo", "10.0")
	registerSymbol(&_pMPrinterGetLocationSymbol, &_pMPrinterGetLocationErr, frameworkHandle, "PMPrinterGetLocation", "10.2")
	registerSymbol(&_pMPrinterGetMakeAndModelNameSymbol, &_pMPrinterGetMakeAndModelNameErr, frameworkHandle, "PMPrinterGetMakeAndModelName", "10.2")
	registerSymbol(&_pMPrinterGetMimeTypesSymbol, &_pMPrinterGetMimeTypesErr, frameworkHandle, "PMPrinterGetMimeTypes", "10.3")
	registerSymbol(&_pMPrinterGetNameSymbol, &_pMPrinterGetNameErr, frameworkHandle, "PMPrinterGetName", "10.2")
	registerSymbol(&_pMPrinterGetOutputResolutionSymbol, &_pMPrinterGetOutputResolutionErr, frameworkHandle, "PMPrinterGetOutputResolution", "10.5")
	registerSymbol(&_pMPrinterGetPaperListSymbol, &_pMPrinterGetPaperListErr, frameworkHandle, "PMPrinterGetPaperList", "10.3")
	registerSymbol(&_pMPrinterGetPrinterResolutionCountSymbol, &_pMPrinterGetPrinterResolutionCountErr, frameworkHandle, "PMPrinterGetPrinterResolutionCount", "10.0")
	registerSymbol(&_pMPrinterGetStateSymbol, &_pMPrinterGetStateErr, frameworkHandle, "PMPrinterGetState", "10.2")
	registerSymbol(&_pMPrinterIsDefaultSymbol, &_pMPrinterIsDefaultErr, frameworkHandle, "PMPrinterIsDefault", "10.2")
	registerSymbol(&_pMPrinterIsFavoriteSymbol, &_pMPrinterIsFavoriteErr, frameworkHandle, "PMPrinterIsFavorite", "10.2")
	registerSymbol(&_pMPrinterIsPostScriptCapableSymbol, &_pMPrinterIsPostScriptCapableErr, frameworkHandle, "PMPrinterIsPostScriptCapable", "10.2")
	registerSymbol(&_pMPrinterIsPostScriptPrinterSymbol, &_pMPrinterIsPostScriptPrinterErr, frameworkHandle, "PMPrinterIsPostScriptPrinter", "10.5")
	registerSymbol(&_pMPrinterIsRemoteSymbol, &_pMPrinterIsRemoteErr, frameworkHandle, "PMPrinterIsRemote", "10.3")
	registerSymbol(&_pMPrinterPrintWithFileSymbol, &_pMPrinterPrintWithFileErr, frameworkHandle, "PMPrinterPrintWithFile", "10.3")
	registerSymbol(&_pMPrinterPrintWithProviderSymbol, &_pMPrinterPrintWithProviderErr, frameworkHandle, "PMPrinterPrintWithProvider", "10.3")
	registerSymbol(&_pMPrinterSendCommandSymbol, &_pMPrinterSendCommandErr, frameworkHandle, "PMPrinterSendCommand", "10.6")
	registerSymbol(&_pMPrinterSetDefaultSymbol, &_pMPrinterSetDefaultErr, frameworkHandle, "PMPrinterSetDefault", "10.5")
	registerSymbol(&_pMPrinterSetOutputResolutionSymbol, &_pMPrinterSetOutputResolutionErr, frameworkHandle, "PMPrinterSetOutputResolution", "10.5")
	registerSymbol(&_pMPrinterWritePostScriptToURLSymbol, &_pMPrinterWritePostScriptToURLErr, frameworkHandle, "PMPrinterWritePostScriptToURL", "10.5")
	registerFunc(&_pMRelease, &_pMReleaseErr, frameworkHandle, "PMRelease", "10.0")
	registerFunc(&_pMRetain, &_pMRetainErr, frameworkHandle, "PMRetain", "10.0")
	registerFunc(&_pMServerCreatePrinterList, &_pMServerCreatePrinterListErr, frameworkHandle, "PMServerCreatePrinterList", "10.2")
	registerFunc(&_pMServerLaunchPrinterBrowser, &_pMServerLaunchPrinterBrowserErr, frameworkHandle, "PMServerLaunchPrinterBrowser", "10.5")
	registerFunc(&_pMSessionBeginCGDocumentNoDialog, &_pMSessionBeginCGDocumentNoDialogErr, frameworkHandle, "PMSessionBeginCGDocumentNoDialog", "10.4")
	registerFunc(&_pMSessionBeginPageNoDialog, &_pMSessionBeginPageNoDialogErr, frameworkHandle, "PMSessionBeginPageNoDialog", "10.2")
	registerFunc(&_pMSessionCopyDestinationFormat, &_pMSessionCopyDestinationFormatErr, frameworkHandle, "PMSessionCopyDestinationFormat", "10.1")
	registerFunc(&_pMSessionCopyDestinationLocation, &_pMSessionCopyDestinationLocationErr, frameworkHandle, "PMSessionCopyDestinationLocation", "10.1")
	registerFunc(&_pMSessionCopyOutputFormatList, &_pMSessionCopyOutputFormatListErr, frameworkHandle, "PMSessionCopyOutputFormatList", "10.1")
	registerFunc(&_pMSessionCreatePageFormatList, &_pMSessionCreatePageFormatListErr, frameworkHandle, "PMSessionCreatePageFormatList", "10.1")
	registerFunc(&_pMSessionCreatePrinterList, &_pMSessionCreatePrinterListErr, frameworkHandle, "PMSessionCreatePrinterList", "10.1")
	registerFunc(&_pMSessionDefaultPageFormat, &_pMSessionDefaultPageFormatErr, frameworkHandle, "PMSessionDefaultPageFormat", "10.0")
	registerFunc(&_pMSessionDefaultPrintSettings, &_pMSessionDefaultPrintSettingsErr, frameworkHandle, "PMSessionDefaultPrintSettings", "10.0")
	registerFunc(&_pMSessionEndDocumentNoDialog, &_pMSessionEndDocumentNoDialogErr, frameworkHandle, "PMSessionEndDocumentNoDialog", "10.2")
	registerFunc(&_pMSessionEndPageNoDialog, &_pMSessionEndPageNoDialogErr, frameworkHandle, "PMSessionEndPageNoDialog", "10.2")
	registerFunc(&_pMSessionError, &_pMSessionErrorErr, frameworkHandle, "PMSessionError", "10.0")
	registerFunc(&_pMSessionGetCGGraphicsContext, &_pMSessionGetCGGraphicsContextErr, frameworkHandle, "PMSessionGetCGGraphicsContext", "10.4")
	registerFunc(&_pMSessionGetCurrentPrinter, &_pMSessionGetCurrentPrinterErr, frameworkHandle, "PMSessionGetCurrentPrinter", "10.0")
	registerFunc(&_pMSessionGetDataFromSession, &_pMSessionGetDataFromSessionErr, frameworkHandle, "PMSessionGetDataFromSession", "10.0")
	registerFunc(&_pMSessionGetDestinationType, &_pMSessionGetDestinationTypeErr, frameworkHandle, "PMSessionGetDestinationType", "10.1")
	registerFunc(&_pMSessionSetCurrentPMPrinter, &_pMSessionSetCurrentPMPrinterErr, frameworkHandle, "PMSessionSetCurrentPMPrinter", "10.3")
	registerFunc(&_pMSessionSetDataInSession, &_pMSessionSetDataInSessionErr, frameworkHandle, "PMSessionSetDataInSession", "10.0")
	registerFunc(&_pMSessionSetDestination, &_pMSessionSetDestinationErr, frameworkHandle, "PMSessionSetDestination", "10.1")
	registerFunc(&_pMSessionSetError, &_pMSessionSetErrorErr, frameworkHandle, "PMSessionSetError", "10.0")
	registerFunc(&_pMSessionValidatePageFormat, &_pMSessionValidatePageFormatErr, frameworkHandle, "PMSessionValidatePageFormat", "10.0")
	registerFunc(&_pMSessionValidatePrintSettings, &_pMSessionValidatePrintSettingsErr, frameworkHandle, "PMSessionValidatePrintSettings", "10.0")
	registerSymbol(&_pMSetCollateSymbol, &_pMSetCollateErr, frameworkHandle, "PMSetCollate", "10.2")
	registerSymbol(&_pMSetCopiesSymbol, &_pMSetCopiesErr, frameworkHandle, "PMSetCopies", "10.0")
	registerSymbol(&_pMSetDuplexSymbol, &_pMSetDuplexErr, frameworkHandle, "PMSetDuplex", "10.4")
	registerSymbol(&_pMSetFirstPageSymbol, &_pMSetFirstPageErr, frameworkHandle, "PMSetFirstPage", "10.0")
	registerSymbol(&_pMSetLastPageSymbol, &_pMSetLastPageErr, frameworkHandle, "PMSetLastPage", "10.0")
	registerSymbol(&_pMSetOrientationSymbol, &_pMSetOrientationErr, frameworkHandle, "PMSetOrientation", "10.0")
	registerSymbol(&_pMSetPageFormatExtendedDataSymbol, &_pMSetPageFormatExtendedDataErr, frameworkHandle, "PMSetPageFormatExtendedData", "10.0")
	registerSymbol(&_pMSetPageRangeSymbol, &_pMSetPageRangeErr, frameworkHandle, "PMSetPageRange", "10.0")
	registerSymbol(&_pMSetScaleSymbol, &_pMSetScaleErr, frameworkHandle, "PMSetScale", "10.0")
	registerSymbol(&_pMWorkflowCopyItemsSymbol, &_pMWorkflowCopyItemsErr, frameworkHandle, "PMWorkflowCopyItems", "10.3")
	registerFunc(&_pMWorkflowSubmitPDFWithOptions, &_pMWorkflowSubmitPDFWithOptionsErr, frameworkHandle, "PMWorkflowSubmitPDFWithOptions", "10.3")
	registerSymbol(&_pMWorkflowSubmitPDFWithSettingsSymbol, &_pMWorkflowSubmitPDFWithSettingsErr, frameworkHandle, "PMWorkflowSubmitPDFWithSettings", "10.3")
	registerFunc(&_pasteboardClear, &_pasteboardClearErr, frameworkHandle, "PasteboardClear", "10.3")
	registerFunc(&_pasteboardCopyItemFlavorData, &_pasteboardCopyItemFlavorDataErr, frameworkHandle, "PasteboardCopyItemFlavorData", "10.3")
	registerFunc(&_pasteboardCopyItemFlavors, &_pasteboardCopyItemFlavorsErr, frameworkHandle, "PasteboardCopyItemFlavors", "10.3")
	registerFunc(&_pasteboardCopyName, &_pasteboardCopyNameErr, frameworkHandle, "PasteboardCopyName", "10.4")
	registerFunc(&_pasteboardCopyPasteLocation, &_pasteboardCopyPasteLocationErr, frameworkHandle, "PasteboardCopyPasteLocation", "10.3")
	registerSymbol(&_pasteboardCreateSymbol, &_pasteboardCreateErr, frameworkHandle, "PasteboardCreate", "10.3")
	registerFunc(&_pasteboardGetItemCount, &_pasteboardGetItemCountErr, frameworkHandle, "PasteboardGetItemCount", "10.3")
	registerFunc(&_pasteboardGetItemFlavorFlags, &_pasteboardGetItemFlavorFlagsErr, frameworkHandle, "PasteboardGetItemFlavorFlags", "10.3")
	registerFunc(&_pasteboardGetItemIdentifier, &_pasteboardGetItemIdentifierErr, frameworkHandle, "PasteboardGetItemIdentifier", "10.3")
	registerSymbol(&_pasteboardGetTypeIDSymbol, &_pasteboardGetTypeIDErr, frameworkHandle, "PasteboardGetTypeID", "10.3")
	registerFunc(&_pasteboardPutItemFlavor, &_pasteboardPutItemFlavorErr, frameworkHandle, "PasteboardPutItemFlavor", "10.3")
	registerFunc(&_pasteboardResolvePromises, &_pasteboardResolvePromisesErr, frameworkHandle, "PasteboardResolvePromises", "10.3")
	registerFunc(&_pasteboardSetPasteLocation, &_pasteboardSetPasteLocationErr, frameworkHandle, "PasteboardSetPasteLocation", "10.3")
	registerFunc(&_pasteboardSetPromiseKeeper, &_pasteboardSetPromiseKeeperErr, frameworkHandle, "PasteboardSetPromiseKeeper", "10.3")
	registerFunc(&_pasteboardSynchronize, &_pasteboardSynchronizeErr, frameworkHandle, "PasteboardSynchronize", "10.3")
	registerSymbol(&_pauseSpeechAtSymbol, &_pauseSpeechAtErr, frameworkHandle, "PauseSpeechAt", "10.0")
	registerSymbol(&_plotIconRefInContextSymbol, &_plotIconRefInContextErr, frameworkHandle, "PlotIconRefInContext", "10.1")
	registerSymbol(&_processInformationCopyDictionarySymbol, &_processInformationCopyDictionaryErr, frameworkHandle, "ProcessInformationCopyDictionary", "10.2")
	registerSymbol(&_sameProcessSymbol, &_sameProcessErr, frameworkHandle, "SameProcess", "10.0")
	registerSymbol(&_setFrontProcessSymbol, &_setFrontProcessErr, frameworkHandle, "SetFrontProcess", "10.0")
	registerSymbol(&_setFrontProcessWithOptionsSymbol, &_setFrontProcessWithOptionsErr, frameworkHandle, "SetFrontProcessWithOptions", "10.2")
	registerFunc(&_setIconFamilyData, &_setIconFamilyDataErr, frameworkHandle, "SetIconFamilyData", "10.0")
	registerSymbol(&_setSpeechInfoSymbol, &_setSpeechInfoErr, frameworkHandle, "SetSpeechInfo", "10.0")
	registerSymbol(&_setSpeechPitchSymbol, &_setSpeechPitchErr, frameworkHandle, "SetSpeechPitch", "10.0")
	registerFunc(&_setSpeechProperty, &_setSpeechPropertyErr, frameworkHandle, "SetSpeechProperty", "10.5")
	registerSymbol(&_setSpeechRateSymbol, &_setSpeechRateErr, frameworkHandle, "SetSpeechRate", "10.0")
	registerSymbol(&_showHideProcessSymbol, &_showHideProcessErr, frameworkHandle, "ShowHideProcess", "10.1")
	registerSymbol(&_speakBufferSymbol, &_speakBufferErr, frameworkHandle, "SpeakBuffer", "10.0")
	registerSymbol(&_speakCFStringSymbol, &_speakCFStringErr, frameworkHandle, "SpeakCFString", "10.5")
	registerSymbol(&_speakStringSymbol, &_speakStringErr, frameworkHandle, "SpeakString", "10.0")
	registerSymbol(&_speakTextSymbol, &_speakTextErr, frameworkHandle, "SpeakText", "10.0")
	registerSymbol(&_speechBusySymbol, &_speechBusyErr, frameworkHandle, "SpeechBusy", "10.0")
	registerSymbol(&_speechBusySystemWideSymbol, &_speechBusySystemWideErr, frameworkHandle, "SpeechBusySystemWide", "10.0")
	registerFunc(&_speechManagerVersion, &_speechManagerVersionErr, frameworkHandle, "SpeechManagerVersion", "10.0")
	registerSymbol(&_speechSynthesisRegisterModuleURLSymbol, &_speechSynthesisRegisterModuleURLErr, frameworkHandle, "SpeechSynthesisRegisterModuleURL", "10.6")
	registerSymbol(&_speechSynthesisUnregisterModuleURLSymbol, &_speechSynthesisUnregisterModuleURLErr, frameworkHandle, "SpeechSynthesisUnregisterModuleURL", "10.6")
	registerSymbol(&_stopSpeechSymbol, &_stopSpeechErr, frameworkHandle, "StopSpeech", "10.0")
	registerSymbol(&_stopSpeechAtSymbol, &_stopSpeechAtErr, frameworkHandle, "StopSpeechAt", "10.0")
	registerFunc(&_textToPhonemes, &_textToPhonemesErr, frameworkHandle, "TextToPhonemes", "10.0")
	registerSymbol(&_transformProcessTypeSymbol, &_transformProcessTypeErr, frameworkHandle, "TransformProcessType", "10.3")
	registerSymbol(&_translationCopyDestinationTypeSymbol, &_translationCopyDestinationTypeErr, frameworkHandle, "TranslationCopyDestinationType", "10.3")
	registerSymbol(&_translationCopySourceTypeSymbol, &_translationCopySourceTypeErr, frameworkHandle, "TranslationCopySourceType", "10.3")
	registerSymbol(&_translationCreateSymbol, &_translationCreateErr, frameworkHandle, "TranslationCreate", "10.3")
	registerSymbol(&_translationCreateWithSourceArraySymbol, &_translationCreateWithSourceArrayErr, frameworkHandle, "TranslationCreateWithSourceArray", "10.3")
	registerSymbol(&_translationGetTranslationFlagsSymbol, &_translationGetTranslationFlagsErr, frameworkHandle, "TranslationGetTranslationFlags", "10.3")
	registerSymbol(&_translationGetTypeIDSymbol, &_translationGetTypeIDErr, frameworkHandle, "TranslationGetTypeID", "10.3")
	registerSymbol(&_translationPerformForDataSymbol, &_translationPerformForDataErr, frameworkHandle, "TranslationPerformForData", "10.3")
	registerSymbol(&_translationPerformForFileSymbol, &_translationPerformForFileErr, frameworkHandle, "TranslationPerformForFile", "10.3")
	registerSymbol(&_translationPerformForURLSymbol, &_translationPerformForURLErr, frameworkHandle, "TranslationPerformForURL", "10.3")
	registerSymbol(&_uAZoomChangeFocusSymbol, &_uAZoomChangeFocusErr, frameworkHandle, "UAZoomChangeFocus", "10.4")
	registerSymbol(&_uAZoomEnabledSymbol, &_uAZoomEnabledErr, frameworkHandle, "UAZoomEnabled", "10.4")
	registerFunc(&_useDictionary, &_useDictionaryErr, frameworkHandle, "UseDictionary", "10.0")
	registerSymbol(&_useSpeechDictionarySymbol, &_useSpeechDictionaryErr, frameworkHandle, "UseSpeechDictionary", "10.5")
	registerSymbol(&_wakeUpProcessSymbol, &_wakeUpProcessErr, frameworkHandle, "WakeUpProcess", "10.0")
}
