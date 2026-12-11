// Code generated from Apple documentation for CoreVideo. DO NOT EDIT.

package corevideo

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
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
		return fmt.Sprintf("CoreVideo: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("CoreVideo: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("CoreVideo: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("CoreVideo: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in CoreVideo, whether or not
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
		return 0, fmt.Errorf("CoreVideo: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the CoreVideo C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the CoreVideo C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the CoreVideo symbol name into fptr, which must be a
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
			err = fmt.Errorf("CoreVideo: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _cVBufferCopyAttachment func(buffer CVBufferRef, key corefoundation.CFStringRef, attachmentMode *CVAttachmentMode) corefoundation.CFTypeRef
var _cVBufferCopyAttachmentErr error

// TryCVBufferCopyAttachment is like [CVBufferCopyAttachment] but returns an error
// instead of panicking if CVBufferCopyAttachment is unavailable at run time.
func TryCVBufferCopyAttachment(buffer CVBufferRef, key corefoundation.CFStringRef, attachmentMode *CVAttachmentMode) (corefoundation.CFTypeRef, error) {
	if _cVBufferCopyAttachment == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("CVBufferCopyAttachment", "12.0", _cVBufferCopyAttachmentErr)
	}
	return _cVBufferCopyAttachment(buffer, key, attachmentMode), nil
}

// CVBufferCopyAttachment returns a copy of an attachment from a Core Video buffer.
//
// It panics if CVBufferCopyAttachment is unavailable at run time;
// use [TryCVBufferCopyAttachment] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVBufferCopyAttachment(_:_:_:)
func CVBufferCopyAttachment(buffer CVBufferRef, key corefoundation.CFStringRef, attachmentMode *CVAttachmentMode) corefoundation.CFTypeRef {
	result, callErr := TryCVBufferCopyAttachment(buffer, key, attachmentMode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVBufferCopyAttachments func(buffer CVBufferRef, attachmentMode CVAttachmentMode) corefoundation.CFDictionaryRef
var _cVBufferCopyAttachmentsErr error

// TryCVBufferCopyAttachments is like [CVBufferCopyAttachments] but returns an error
// instead of panicking if CVBufferCopyAttachments is unavailable at run time.
func TryCVBufferCopyAttachments(buffer CVBufferRef, attachmentMode CVAttachmentMode) (corefoundation.CFDictionaryRef, error) {
	if _cVBufferCopyAttachments == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CVBufferCopyAttachments", "12.0", _cVBufferCopyAttachmentsErr)
	}
	return _cVBufferCopyAttachments(buffer, attachmentMode), nil
}

// CVBufferCopyAttachments returns a copy of all attachments from a Core Video buffer.
//
// It panics if CVBufferCopyAttachments is unavailable at run time;
// use [TryCVBufferCopyAttachments] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVBufferCopyAttachments(_:_:)
func CVBufferCopyAttachments(buffer CVBufferRef, attachmentMode CVAttachmentMode) corefoundation.CFDictionaryRef {
	result, callErr := TryCVBufferCopyAttachments(buffer, attachmentMode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVBufferGetAttachment func(buffer CVBufferRef, key corefoundation.CFStringRef, attachmentMode *CVAttachmentMode) corefoundation.CFTypeRef
var _cVBufferGetAttachmentErr error

// TryCVBufferGetAttachment is like [CVBufferGetAttachment] but returns an error
// instead of panicking if CVBufferGetAttachment is unavailable at run time.
func TryCVBufferGetAttachment(buffer CVBufferRef, key corefoundation.CFStringRef, attachmentMode *CVAttachmentMode) (corefoundation.CFTypeRef, error) {
	if _cVBufferGetAttachment == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("CVBufferGetAttachment", "10.4", _cVBufferGetAttachmentErr)
	}
	return _cVBufferGetAttachment(buffer, key, attachmentMode), nil
}

// CVBufferGetAttachment retrieves a specific attachment of a Core Video buffer.
//
// It panics if CVBufferGetAttachment is unavailable at run time;
// use [TryCVBufferGetAttachment] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 12.0. Use [CVBufferCopyAttachment(_:_:_:)](<https://developer.apple.com/documentation/CoreVideo/CVBufferCopyAttachment(_:_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVBufferGetAttachment(_:_:_:)
func CVBufferGetAttachment(buffer CVBufferRef, key corefoundation.CFStringRef, attachmentMode *CVAttachmentMode) corefoundation.CFTypeRef {
	result, callErr := TryCVBufferGetAttachment(buffer, key, attachmentMode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVBufferGetAttachments func(buffer CVBufferRef, attachmentMode CVAttachmentMode) corefoundation.CFDictionaryRef
var _cVBufferGetAttachmentsErr error

// TryCVBufferGetAttachments is like [CVBufferGetAttachments] but returns an error
// instead of panicking if CVBufferGetAttachments is unavailable at run time.
func TryCVBufferGetAttachments(buffer CVBufferRef, attachmentMode CVAttachmentMode) (corefoundation.CFDictionaryRef, error) {
	if _cVBufferGetAttachments == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CVBufferGetAttachments", "10.4", _cVBufferGetAttachmentsErr)
	}
	return _cVBufferGetAttachments(buffer, attachmentMode), nil
}

// CVBufferGetAttachments retrieves all attachments of a Core Video buffer.
//
// It panics if CVBufferGetAttachments is unavailable at run time;
// use [TryCVBufferGetAttachments] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 12.0. Use [CVBufferCopyAttachments(_:_:)](<https://developer.apple.com/documentation/CoreVideo/CVBufferCopyAttachments(_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVBufferGetAttachments(_:_:)
func CVBufferGetAttachments(buffer CVBufferRef, attachmentMode CVAttachmentMode) corefoundation.CFDictionaryRef {
	result, callErr := TryCVBufferGetAttachments(buffer, attachmentMode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVBufferHasAttachment func(buffer CVBufferRef, key corefoundation.CFStringRef) bool
var _cVBufferHasAttachmentErr error

// TryCVBufferHasAttachment is like [CVBufferHasAttachment] but returns an error
// instead of panicking if CVBufferHasAttachment is unavailable at run time.
func TryCVBufferHasAttachment(buffer CVBufferRef, key corefoundation.CFStringRef) (bool, error) {
	if _cVBufferHasAttachment == nil {
		return false, symbolCallError("CVBufferHasAttachment", "12.0", _cVBufferHasAttachmentErr)
	}
	return _cVBufferHasAttachment(buffer, key), nil
}

// CVBufferHasAttachment returns a Boolean value that indicates whether a Core Video buffer contains a specified attachment.
//
// It panics if CVBufferHasAttachment is unavailable at run time;
// use [TryCVBufferHasAttachment] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVBufferHasAttachment(_:_:)
func CVBufferHasAttachment(buffer CVBufferRef, key corefoundation.CFStringRef) bool {
	result, callErr := TryCVBufferHasAttachment(buffer, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVBufferPropagateAttachments func(sourceBuffer CVBufferRef, destinationBuffer CVBufferRef)
var _cVBufferPropagateAttachmentsErr error

// TryCVBufferPropagateAttachments is like [CVBufferPropagateAttachments] but returns an error
// instead of panicking if CVBufferPropagateAttachments is unavailable at run time.
func TryCVBufferPropagateAttachments(sourceBuffer CVBufferRef, destinationBuffer CVBufferRef) error {
	if _cVBufferPropagateAttachments == nil {
		return symbolCallError("CVBufferPropagateAttachments", "10.4", _cVBufferPropagateAttachmentsErr)
	}
	_cVBufferPropagateAttachments(sourceBuffer, destinationBuffer)
	return nil
}

// CVBufferPropagateAttachments copies all attachments that Core Video can propagate from one buffer to another.
//
// It panics if CVBufferPropagateAttachments is unavailable at run time;
// use [TryCVBufferPropagateAttachments] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVBufferPropagateAttachments(_:_:)
func CVBufferPropagateAttachments(sourceBuffer CVBufferRef, destinationBuffer CVBufferRef) {
	if callErr := TryCVBufferPropagateAttachments(sourceBuffer, destinationBuffer); callErr != nil {
		panic(callErr)
	}
}

var _cVBufferRelease func(buffer CVBufferRef)
var _cVBufferReleaseErr error

// TryCVBufferRelease is like [CVBufferRelease] but returns an error
// instead of panicking if CVBufferRelease is unavailable at run time.
func TryCVBufferRelease(buffer CVBufferRef) error {
	if _cVBufferRelease == nil {
		return symbolCallError("CVBufferRelease", "10.4", _cVBufferReleaseErr)
	}
	_cVBufferRelease(buffer)
	return nil
}

// CVBufferRelease releases a Core Video buffer.
//
// It panics if CVBufferRelease is unavailable at run time;
// use [TryCVBufferRelease] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVBufferRelease
func CVBufferRelease(buffer CVBufferRef) {
	if callErr := TryCVBufferRelease(buffer); callErr != nil {
		panic(callErr)
	}
}

var _cVBufferRemoveAllAttachments func(buffer CVBufferRef)
var _cVBufferRemoveAllAttachmentsErr error

// TryCVBufferRemoveAllAttachments is like [CVBufferRemoveAllAttachments] but returns an error
// instead of panicking if CVBufferRemoveAllAttachments is unavailable at run time.
func TryCVBufferRemoveAllAttachments(buffer CVBufferRef) error {
	if _cVBufferRemoveAllAttachments == nil {
		return symbolCallError("CVBufferRemoveAllAttachments", "10.4", _cVBufferRemoveAllAttachmentsErr)
	}
	_cVBufferRemoveAllAttachments(buffer)
	return nil
}

// CVBufferRemoveAllAttachments removes all attachments from a Core Video buffer.
//
// It panics if CVBufferRemoveAllAttachments is unavailable at run time;
// use [TryCVBufferRemoveAllAttachments] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVBufferRemoveAllAttachments(_:)
func CVBufferRemoveAllAttachments(buffer CVBufferRef) {
	if callErr := TryCVBufferRemoveAllAttachments(buffer); callErr != nil {
		panic(callErr)
	}
}

var _cVBufferRemoveAttachment func(buffer CVBufferRef, key corefoundation.CFStringRef)
var _cVBufferRemoveAttachmentErr error

// TryCVBufferRemoveAttachment is like [CVBufferRemoveAttachment] but returns an error
// instead of panicking if CVBufferRemoveAttachment is unavailable at run time.
func TryCVBufferRemoveAttachment(buffer CVBufferRef, key corefoundation.CFStringRef) error {
	if _cVBufferRemoveAttachment == nil {
		return symbolCallError("CVBufferRemoveAttachment", "10.4", _cVBufferRemoveAttachmentErr)
	}
	_cVBufferRemoveAttachment(buffer, key)
	return nil
}

// CVBufferRemoveAttachment removes the attachment you specify from a Core Video buffer.
//
// It panics if CVBufferRemoveAttachment is unavailable at run time;
// use [TryCVBufferRemoveAttachment] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVBufferRemoveAttachment(_:_:)
func CVBufferRemoveAttachment(buffer CVBufferRef, key corefoundation.CFStringRef) {
	if callErr := TryCVBufferRemoveAttachment(buffer, key); callErr != nil {
		panic(callErr)
	}
}

var _cVBufferRetain func(buffer CVBufferRef) CVBufferRef
var _cVBufferRetainErr error

// TryCVBufferRetain is like [CVBufferRetain] but returns an error
// instead of panicking if CVBufferRetain is unavailable at run time.
func TryCVBufferRetain(buffer CVBufferRef) (CVBufferRef, error) {
	if _cVBufferRetain == nil {
		return *new(CVBufferRef), symbolCallError("CVBufferRetain", "10.4", _cVBufferRetainErr)
	}
	return _cVBufferRetain(buffer), nil
}

// CVBufferRetain retains a Core Video buffer.
//
// It panics if CVBufferRetain is unavailable at run time;
// use [TryCVBufferRetain] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVBufferRetain
func CVBufferRetain(buffer CVBufferRef) CVBufferRef {
	result, callErr := TryCVBufferRetain(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVBufferSetAttachment func(buffer CVBufferRef, key corefoundation.CFStringRef, value corefoundation.CFTypeRef, attachmentMode CVAttachmentMode)
var _cVBufferSetAttachmentErr error

// TryCVBufferSetAttachment is like [CVBufferSetAttachment] but returns an error
// instead of panicking if CVBufferSetAttachment is unavailable at run time.
func TryCVBufferSetAttachment(buffer CVBufferRef, key corefoundation.CFStringRef, value corefoundation.CFTypeRef, attachmentMode CVAttachmentMode) error {
	if _cVBufferSetAttachment == nil {
		return symbolCallError("CVBufferSetAttachment", "10.4", _cVBufferSetAttachmentErr)
	}
	_cVBufferSetAttachment(buffer, key, value, attachmentMode)
	return nil
}

// CVBufferSetAttachment sets or adds an attachment to a Core Video buffer.
//
// It panics if CVBufferSetAttachment is unavailable at run time;
// use [TryCVBufferSetAttachment] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVBufferSetAttachment(_:_:_:_:)
func CVBufferSetAttachment(buffer CVBufferRef, key corefoundation.CFStringRef, value corefoundation.CFTypeRef, attachmentMode CVAttachmentMode) {
	if callErr := TryCVBufferSetAttachment(buffer, key, value, attachmentMode); callErr != nil {
		panic(callErr)
	}
}

var _cVBufferSetAttachments func(buffer CVBufferRef, theAttachments corefoundation.CFDictionaryRef, attachmentMode CVAttachmentMode)
var _cVBufferSetAttachmentsErr error

// TryCVBufferSetAttachments is like [CVBufferSetAttachments] but returns an error
// instead of panicking if CVBufferSetAttachments is unavailable at run time.
func TryCVBufferSetAttachments(buffer CVBufferRef, theAttachments corefoundation.CFDictionaryRef, attachmentMode CVAttachmentMode) error {
	if _cVBufferSetAttachments == nil {
		return symbolCallError("CVBufferSetAttachments", "10.4", _cVBufferSetAttachmentsErr)
	}
	_cVBufferSetAttachments(buffer, theAttachments, attachmentMode)
	return nil
}

// CVBufferSetAttachments sets a dictionary of attachments on a Core Video buffer.
//
// It panics if CVBufferSetAttachments is unavailable at run time;
// use [TryCVBufferSetAttachments] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVBufferSetAttachments(_:_:_:)
func CVBufferSetAttachments(buffer CVBufferRef, theAttachments corefoundation.CFDictionaryRef, attachmentMode CVAttachmentMode) {
	if callErr := TryCVBufferSetAttachments(buffer, theAttachments, attachmentMode); callErr != nil {
		panic(callErr)
	}
}

var _cVColorPrimariesGetIntegerCodePointForStringSymbol uintptr
var _cVColorPrimariesGetIntegerCodePointForStringErr error

// TryCVColorPrimariesGetIntegerCodePointForString is like [CVColorPrimariesGetIntegerCodePointForString] but returns an error
// instead of panicking if CVColorPrimariesGetIntegerCodePointForString is unavailable at run time.
func TryCVColorPrimariesGetIntegerCodePointForString(colorPrimariesString corefoundation.CFStringRef) (int32, error) {
	if _cVColorPrimariesGetIntegerCodePointForStringSymbol == 0 {
		return 0, symbolCallError("CVColorPrimariesGetIntegerCodePointForString", "10.13", _cVColorPrimariesGetIntegerCodePointForStringErr)
	}
	_r1 := appleffi.Call1(_cVColorPrimariesGetIntegerCodePointForStringSymbol, uintptr(colorPrimariesString))
	return int32(_r1), nil
}

// CVColorPrimariesGetIntegerCodePointForString returns the standard integer code point corresponding to the Core Video color primaries constant string that you specify.
//
// It panics if CVColorPrimariesGetIntegerCodePointForString is unavailable at run time;
// use [TryCVColorPrimariesGetIntegerCodePointForString] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVColorPrimariesGetIntegerCodePointForString(_:)
func CVColorPrimariesGetIntegerCodePointForString(colorPrimariesString corefoundation.CFStringRef) int32 {
	result, callErr := TryCVColorPrimariesGetIntegerCodePointForString(colorPrimariesString)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVColorPrimariesGetStringForIntegerCodePointSymbol uintptr
var _cVColorPrimariesGetStringForIntegerCodePointErr error

// TryCVColorPrimariesGetStringForIntegerCodePoint is like [CVColorPrimariesGetStringForIntegerCodePoint] but returns an error
// instead of panicking if CVColorPrimariesGetStringForIntegerCodePoint is unavailable at run time.
func TryCVColorPrimariesGetStringForIntegerCodePoint(colorPrimariesCodePoint int32) (corefoundation.CFStringRef, error) {
	if _cVColorPrimariesGetStringForIntegerCodePointSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("CVColorPrimariesGetStringForIntegerCodePoint", "10.13", _cVColorPrimariesGetStringForIntegerCodePointErr)
	}
	_r1 := appleffi.Call1(_cVColorPrimariesGetStringForIntegerCodePointSymbol, uintptr(colorPrimariesCodePoint))
	return corefoundation.CFStringRef(_r1), nil
}

// CVColorPrimariesGetStringForIntegerCodePoint returns the Core Video color primaries string corresponding to the standard integer code point that you specify.
//
// It panics if CVColorPrimariesGetStringForIntegerCodePoint is unavailable at run time;
// use [TryCVColorPrimariesGetStringForIntegerCodePoint] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVColorPrimariesGetStringForIntegerCodePoint(_:)
func CVColorPrimariesGetStringForIntegerCodePoint(colorPrimariesCodePoint int32) corefoundation.CFStringRef {
	result, callErr := TryCVColorPrimariesGetStringForIntegerCodePoint(colorPrimariesCodePoint)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkCreateWithActiveCGDisplaysSymbol uintptr
var _cVDisplayLinkCreateWithActiveCGDisplaysErr error

// TryCVDisplayLinkCreateWithActiveCGDisplays is like [CVDisplayLinkCreateWithActiveCGDisplays] but returns an error
// instead of panicking if CVDisplayLinkCreateWithActiveCGDisplays is unavailable at run time.
func TryCVDisplayLinkCreateWithActiveCGDisplays(displayLinkOut *CVDisplayLinkRef) (CVReturn, error) {
	if _cVDisplayLinkCreateWithActiveCGDisplaysSymbol == 0 {
		return *new(CVReturn), symbolCallError("CVDisplayLinkCreateWithActiveCGDisplays", "10.4", _cVDisplayLinkCreateWithActiveCGDisplaysErr)
	}
	_r1 := appleffi.Call1(_cVDisplayLinkCreateWithActiveCGDisplaysSymbol, uintptr(unsafe.Pointer(displayLinkOut)))
	return CVReturn(_r1), nil
}

// CVDisplayLinkCreateWithActiveCGDisplays creates a display link capable of being used with all active displays.
//
// It panics if CVDisplayLinkCreateWithActiveCGDisplays is unavailable at run time;
// use [TryCVDisplayLinkCreateWithActiveCGDisplays] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkCreateWithActiveCGDisplays(_:)
func CVDisplayLinkCreateWithActiveCGDisplays(displayLinkOut *CVDisplayLinkRef) CVReturn {
	result, callErr := TryCVDisplayLinkCreateWithActiveCGDisplays(displayLinkOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkCreateWithCGDisplaySymbol uintptr
var _cVDisplayLinkCreateWithCGDisplayErr error

// TryCVDisplayLinkCreateWithCGDisplay is like [CVDisplayLinkCreateWithCGDisplay] but returns an error
// instead of panicking if CVDisplayLinkCreateWithCGDisplay is unavailable at run time.
func TryCVDisplayLinkCreateWithCGDisplay(displayID uint32, displayLinkOut *CVDisplayLinkRef) (CVReturn, error) {
	if _cVDisplayLinkCreateWithCGDisplaySymbol == 0 {
		return *new(CVReturn), symbolCallError("CVDisplayLinkCreateWithCGDisplay", "10.4", _cVDisplayLinkCreateWithCGDisplayErr)
	}
	_r1 := appleffi.Call2(_cVDisplayLinkCreateWithCGDisplaySymbol, uintptr(displayID), uintptr(unsafe.Pointer(displayLinkOut)))
	return CVReturn(_r1), nil
}

// CVDisplayLinkCreateWithCGDisplay creates a display link for a single display.
//
// It panics if CVDisplayLinkCreateWithCGDisplay is unavailable at run time;
// use [TryCVDisplayLinkCreateWithCGDisplay] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkCreateWithCGDisplay(_:_:)
func CVDisplayLinkCreateWithCGDisplay(displayID uint32, displayLinkOut *CVDisplayLinkRef) CVReturn {
	result, callErr := TryCVDisplayLinkCreateWithCGDisplay(displayID, displayLinkOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkCreateWithCGDisplaysSymbol uintptr
var _cVDisplayLinkCreateWithCGDisplaysErr error

// TryCVDisplayLinkCreateWithCGDisplays is like [CVDisplayLinkCreateWithCGDisplays] but returns an error
// instead of panicking if CVDisplayLinkCreateWithCGDisplays is unavailable at run time.
func TryCVDisplayLinkCreateWithCGDisplays(displayArray *uint32, count int, displayLinkOut *CVDisplayLinkRef) (CVReturn, error) {
	if _cVDisplayLinkCreateWithCGDisplaysSymbol == 0 {
		return *new(CVReturn), symbolCallError("CVDisplayLinkCreateWithCGDisplays", "10.4", _cVDisplayLinkCreateWithCGDisplaysErr)
	}
	_r1 := appleffi.Call3(_cVDisplayLinkCreateWithCGDisplaysSymbol, uintptr(unsafe.Pointer(displayArray)), uintptr(count), uintptr(unsafe.Pointer(displayLinkOut)))
	return CVReturn(_r1), nil
}

// CVDisplayLinkCreateWithCGDisplays creates a display link for an array of displays.
//
// It panics if CVDisplayLinkCreateWithCGDisplays is unavailable at run time;
// use [TryCVDisplayLinkCreateWithCGDisplays] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkCreateWithCGDisplays(_:_:_:)
func CVDisplayLinkCreateWithCGDisplays(displayArray *uint32, count int, displayLinkOut *CVDisplayLinkRef) CVReturn {
	result, callErr := TryCVDisplayLinkCreateWithCGDisplays(displayArray, count, displayLinkOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkCreateWithOpenGLDisplayMaskSymbol uintptr
var _cVDisplayLinkCreateWithOpenGLDisplayMaskErr error

// TryCVDisplayLinkCreateWithOpenGLDisplayMask is like [CVDisplayLinkCreateWithOpenGLDisplayMask] but returns an error
// instead of panicking if CVDisplayLinkCreateWithOpenGLDisplayMask is unavailable at run time.
func TryCVDisplayLinkCreateWithOpenGLDisplayMask(mask uint32, displayLinkOut *CVDisplayLinkRef) (CVReturn, error) {
	if _cVDisplayLinkCreateWithOpenGLDisplayMaskSymbol == 0 {
		return *new(CVReturn), symbolCallError("CVDisplayLinkCreateWithOpenGLDisplayMask", "10.4", _cVDisplayLinkCreateWithOpenGLDisplayMaskErr)
	}
	_r1 := appleffi.Call2(_cVDisplayLinkCreateWithOpenGLDisplayMaskSymbol, uintptr(mask), uintptr(unsafe.Pointer(displayLinkOut)))
	return CVReturn(_r1), nil
}

// CVDisplayLinkCreateWithOpenGLDisplayMask creates a display link from an OpenGL display mask.
//
// It panics if CVDisplayLinkCreateWithOpenGLDisplayMask is unavailable at run time;
// use [TryCVDisplayLinkCreateWithOpenGLDisplayMask] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkCreateWithOpenGLDisplayMask(_:_:)
func CVDisplayLinkCreateWithOpenGLDisplayMask(mask uint32, displayLinkOut *CVDisplayLinkRef) CVReturn {
	result, callErr := TryCVDisplayLinkCreateWithOpenGLDisplayMask(mask, displayLinkOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkGetActualOutputVideoRefreshPeriod func(displayLink CVDisplayLinkRef) float64
var _cVDisplayLinkGetActualOutputVideoRefreshPeriodErr error

// TryCVDisplayLinkGetActualOutputVideoRefreshPeriod is like [CVDisplayLinkGetActualOutputVideoRefreshPeriod] but returns an error
// instead of panicking if CVDisplayLinkGetActualOutputVideoRefreshPeriod is unavailable at run time.
func TryCVDisplayLinkGetActualOutputVideoRefreshPeriod(displayLink CVDisplayLinkRef) (float64, error) {
	if _cVDisplayLinkGetActualOutputVideoRefreshPeriod == nil {
		return 0.0, symbolCallError("CVDisplayLinkGetActualOutputVideoRefreshPeriod", "10.4", _cVDisplayLinkGetActualOutputVideoRefreshPeriodErr)
	}
	return _cVDisplayLinkGetActualOutputVideoRefreshPeriod(displayLink), nil
}

// CVDisplayLinkGetActualOutputVideoRefreshPeriod retrieves the actual output refresh period of a display as measured by the system time.
//
// It panics if CVDisplayLinkGetActualOutputVideoRefreshPeriod is unavailable at run time;
// use [TryCVDisplayLinkGetActualOutputVideoRefreshPeriod] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkGetActualOutputVideoRefreshPeriod(_:)
func CVDisplayLinkGetActualOutputVideoRefreshPeriod(displayLink CVDisplayLinkRef) float64 {
	result, callErr := TryCVDisplayLinkGetActualOutputVideoRefreshPeriod(displayLink)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkGetCurrentCGDisplay func(displayLink CVDisplayLinkRef) uint32
var _cVDisplayLinkGetCurrentCGDisplayErr error

// TryCVDisplayLinkGetCurrentCGDisplay is like [CVDisplayLinkGetCurrentCGDisplay] but returns an error
// instead of panicking if CVDisplayLinkGetCurrentCGDisplay is unavailable at run time.
func TryCVDisplayLinkGetCurrentCGDisplay(displayLink CVDisplayLinkRef) (uint32, error) {
	if _cVDisplayLinkGetCurrentCGDisplay == nil {
		return 0, symbolCallError("CVDisplayLinkGetCurrentCGDisplay", "10.4", _cVDisplayLinkGetCurrentCGDisplayErr)
	}
	return _cVDisplayLinkGetCurrentCGDisplay(displayLink), nil
}

// CVDisplayLinkGetCurrentCGDisplay gets the current display associated with a display link.
//
// It panics if CVDisplayLinkGetCurrentCGDisplay is unavailable at run time;
// use [TryCVDisplayLinkGetCurrentCGDisplay] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkGetCurrentCGDisplay(_:)
func CVDisplayLinkGetCurrentCGDisplay(displayLink CVDisplayLinkRef) uint32 {
	result, callErr := TryCVDisplayLinkGetCurrentCGDisplay(displayLink)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkGetCurrentTime func(displayLink CVDisplayLinkRef, outTime *CVTimeStamp) CVReturn
var _cVDisplayLinkGetCurrentTimeErr error

// TryCVDisplayLinkGetCurrentTime is like [CVDisplayLinkGetCurrentTime] but returns an error
// instead of panicking if CVDisplayLinkGetCurrentTime is unavailable at run time.
func TryCVDisplayLinkGetCurrentTime(displayLink CVDisplayLinkRef, outTime *CVTimeStamp) (CVReturn, error) {
	if _cVDisplayLinkGetCurrentTime == nil {
		return *new(CVReturn), symbolCallError("CVDisplayLinkGetCurrentTime", "10.4", _cVDisplayLinkGetCurrentTimeErr)
	}
	return _cVDisplayLinkGetCurrentTime(displayLink, outTime), nil
}

// CVDisplayLinkGetCurrentTime retrieves the current (“now”) time of a given display link.
//
// It panics if CVDisplayLinkGetCurrentTime is unavailable at run time;
// use [TryCVDisplayLinkGetCurrentTime] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkGetCurrentTime(_:_:)
func CVDisplayLinkGetCurrentTime(displayLink CVDisplayLinkRef, outTime *CVTimeStamp) CVReturn {
	result, callErr := TryCVDisplayLinkGetCurrentTime(displayLink, outTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkGetNominalOutputVideoRefreshPeriod func(displayLink CVDisplayLinkRef) CVTime
var _cVDisplayLinkGetNominalOutputVideoRefreshPeriodErr error

// TryCVDisplayLinkGetNominalOutputVideoRefreshPeriod is like [CVDisplayLinkGetNominalOutputVideoRefreshPeriod] but returns an error
// instead of panicking if CVDisplayLinkGetNominalOutputVideoRefreshPeriod is unavailable at run time.
func TryCVDisplayLinkGetNominalOutputVideoRefreshPeriod(displayLink CVDisplayLinkRef) (CVTime, error) {
	if _cVDisplayLinkGetNominalOutputVideoRefreshPeriod == nil {
		return CVTime{}, symbolCallError("CVDisplayLinkGetNominalOutputVideoRefreshPeriod", "10.4", _cVDisplayLinkGetNominalOutputVideoRefreshPeriodErr)
	}
	return _cVDisplayLinkGetNominalOutputVideoRefreshPeriod(displayLink), nil
}

// CVDisplayLinkGetNominalOutputVideoRefreshPeriod retrieves the nominal refresh period of a display link.
//
// It panics if CVDisplayLinkGetNominalOutputVideoRefreshPeriod is unavailable at run time;
// use [TryCVDisplayLinkGetNominalOutputVideoRefreshPeriod] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkGetNominalOutputVideoRefreshPeriod(_:)
func CVDisplayLinkGetNominalOutputVideoRefreshPeriod(displayLink CVDisplayLinkRef) CVTime {
	result, callErr := TryCVDisplayLinkGetNominalOutputVideoRefreshPeriod(displayLink)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkGetOutputVideoLatency func(displayLink CVDisplayLinkRef) CVTime
var _cVDisplayLinkGetOutputVideoLatencyErr error

// TryCVDisplayLinkGetOutputVideoLatency is like [CVDisplayLinkGetOutputVideoLatency] but returns an error
// instead of panicking if CVDisplayLinkGetOutputVideoLatency is unavailable at run time.
func TryCVDisplayLinkGetOutputVideoLatency(displayLink CVDisplayLinkRef) (CVTime, error) {
	if _cVDisplayLinkGetOutputVideoLatency == nil {
		return CVTime{}, symbolCallError("CVDisplayLinkGetOutputVideoLatency", "10.4", _cVDisplayLinkGetOutputVideoLatencyErr)
	}
	return _cVDisplayLinkGetOutputVideoLatency(displayLink), nil
}

// CVDisplayLinkGetOutputVideoLatency retrieves the nominal latency of a display link.
//
// It panics if CVDisplayLinkGetOutputVideoLatency is unavailable at run time;
// use [TryCVDisplayLinkGetOutputVideoLatency] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkGetOutputVideoLatency(_:)
func CVDisplayLinkGetOutputVideoLatency(displayLink CVDisplayLinkRef) CVTime {
	result, callErr := TryCVDisplayLinkGetOutputVideoLatency(displayLink)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkGetTypeIDSymbol uintptr
var _cVDisplayLinkGetTypeIDErr error

// TryCVDisplayLinkGetTypeID is like [CVDisplayLinkGetTypeID] but returns an error
// instead of panicking if CVDisplayLinkGetTypeID is unavailable at run time.
func TryCVDisplayLinkGetTypeID() (uint, error) {
	if _cVDisplayLinkGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CVDisplayLinkGetTypeID", "10.4", _cVDisplayLinkGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cVDisplayLinkGetTypeIDSymbol)
	return uint(_r1), nil
}

// CVDisplayLinkGetTypeID obtains the Core Foundation ID for the display link data type.
//
// It panics if CVDisplayLinkGetTypeID is unavailable at run time;
// use [TryCVDisplayLinkGetTypeID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkGetTypeID()
func CVDisplayLinkGetTypeID() uint {
	result, callErr := TryCVDisplayLinkGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkIsRunning func(displayLink CVDisplayLinkRef) bool
var _cVDisplayLinkIsRunningErr error

// TryCVDisplayLinkIsRunning is like [CVDisplayLinkIsRunning] but returns an error
// instead of panicking if CVDisplayLinkIsRunning is unavailable at run time.
func TryCVDisplayLinkIsRunning(displayLink CVDisplayLinkRef) (bool, error) {
	if _cVDisplayLinkIsRunning == nil {
		return false, symbolCallError("CVDisplayLinkIsRunning", "10.4", _cVDisplayLinkIsRunningErr)
	}
	return _cVDisplayLinkIsRunning(displayLink), nil
}

// CVDisplayLinkIsRunning indicates whether a given display link is running.
//
// It panics if CVDisplayLinkIsRunning is unavailable at run time;
// use [TryCVDisplayLinkIsRunning] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkIsRunning(_:)
func CVDisplayLinkIsRunning(displayLink CVDisplayLinkRef) bool {
	result, callErr := TryCVDisplayLinkIsRunning(displayLink)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkRelease func(displayLink CVDisplayLinkRef)
var _cVDisplayLinkReleaseErr error

// TryCVDisplayLinkRelease is like [CVDisplayLinkRelease] but returns an error
// instead of panicking if CVDisplayLinkRelease is unavailable at run time.
func TryCVDisplayLinkRelease(displayLink CVDisplayLinkRef) error {
	if _cVDisplayLinkRelease == nil {
		return symbolCallError("CVDisplayLinkRelease", "10.4", _cVDisplayLinkReleaseErr)
	}
	_cVDisplayLinkRelease(displayLink)
	return nil
}

// CVDisplayLinkRelease releases a display link.
//
// It panics if CVDisplayLinkRelease is unavailable at run time;
// use [TryCVDisplayLinkRelease] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkRelease
func CVDisplayLinkRelease(displayLink CVDisplayLinkRef) {
	if callErr := TryCVDisplayLinkRelease(displayLink); callErr != nil {
		panic(callErr)
	}
}

var _cVDisplayLinkRetain func(displayLink CVDisplayLinkRef) CVDisplayLinkRef
var _cVDisplayLinkRetainErr error

// TryCVDisplayLinkRetain is like [CVDisplayLinkRetain] but returns an error
// instead of panicking if CVDisplayLinkRetain is unavailable at run time.
func TryCVDisplayLinkRetain(displayLink CVDisplayLinkRef) (CVDisplayLinkRef, error) {
	if _cVDisplayLinkRetain == nil {
		return *new(CVDisplayLinkRef), symbolCallError("CVDisplayLinkRetain", "10.4", _cVDisplayLinkRetainErr)
	}
	return _cVDisplayLinkRetain(displayLink), nil
}

// CVDisplayLinkRetain retains a display link.
//
// It panics if CVDisplayLinkRetain is unavailable at run time;
// use [TryCVDisplayLinkRetain] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkRetain
func CVDisplayLinkRetain(displayLink CVDisplayLinkRef) CVDisplayLinkRef {
	result, callErr := TryCVDisplayLinkRetain(displayLink)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkSetCurrentCGDisplay func(displayLink CVDisplayLinkRef, displayID uint32) CVReturn
var _cVDisplayLinkSetCurrentCGDisplayErr error

// TryCVDisplayLinkSetCurrentCGDisplay is like [CVDisplayLinkSetCurrentCGDisplay] but returns an error
// instead of panicking if CVDisplayLinkSetCurrentCGDisplay is unavailable at run time.
func TryCVDisplayLinkSetCurrentCGDisplay(displayLink CVDisplayLinkRef, displayID uint32) (CVReturn, error) {
	if _cVDisplayLinkSetCurrentCGDisplay == nil {
		return *new(CVReturn), symbolCallError("CVDisplayLinkSetCurrentCGDisplay", "10.4", _cVDisplayLinkSetCurrentCGDisplayErr)
	}
	return _cVDisplayLinkSetCurrentCGDisplay(displayLink, displayID), nil
}

// CVDisplayLinkSetCurrentCGDisplay sets the current display of a display link.
//
// It panics if CVDisplayLinkSetCurrentCGDisplay is unavailable at run time;
// use [TryCVDisplayLinkSetCurrentCGDisplay] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkSetCurrentCGDisplay(_:_:)
func CVDisplayLinkSetCurrentCGDisplay(displayLink CVDisplayLinkRef, displayID uint32) CVReturn {
	result, callErr := TryCVDisplayLinkSetCurrentCGDisplay(displayLink, displayID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkSetCurrentCGDisplayFromOpenGLContext func(displayLink CVDisplayLinkRef, cglContext unsafe.Pointer, cglPixelFormat unsafe.Pointer) CVReturn
var _cVDisplayLinkSetCurrentCGDisplayFromOpenGLContextErr error

// TryCVDisplayLinkSetCurrentCGDisplayFromOpenGLContext is like [CVDisplayLinkSetCurrentCGDisplayFromOpenGLContext] but returns an error
// instead of panicking if CVDisplayLinkSetCurrentCGDisplayFromOpenGLContext is unavailable at run time.
func TryCVDisplayLinkSetCurrentCGDisplayFromOpenGLContext(displayLink CVDisplayLinkRef, cglContext unsafe.Pointer, cglPixelFormat unsafe.Pointer) (CVReturn, error) {
	if _cVDisplayLinkSetCurrentCGDisplayFromOpenGLContext == nil {
		return *new(CVReturn), symbolCallError("CVDisplayLinkSetCurrentCGDisplayFromOpenGLContext", "10.4", _cVDisplayLinkSetCurrentCGDisplayFromOpenGLContextErr)
	}
	return _cVDisplayLinkSetCurrentCGDisplayFromOpenGLContext(displayLink, cglContext, cglPixelFormat), nil
}

// CVDisplayLinkSetCurrentCGDisplayFromOpenGLContext selects the display link most optimal for the current renderer of an OpenGL context.
//
// It panics if CVDisplayLinkSetCurrentCGDisplayFromOpenGLContext is unavailable at run time;
// use [TryCVDisplayLinkSetCurrentCGDisplayFromOpenGLContext] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkSetCurrentCGDisplayFromOpenGLContext(_:_:_:)
func CVDisplayLinkSetCurrentCGDisplayFromOpenGLContext(displayLink CVDisplayLinkRef, cglContext unsafe.Pointer, cglPixelFormat unsafe.Pointer) CVReturn {
	result, callErr := TryCVDisplayLinkSetCurrentCGDisplayFromOpenGLContext(displayLink, cglContext, cglPixelFormat)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkSetOutputCallback func(displayLink CVDisplayLinkRef, callback CVDisplayLinkOutputCallback, userInfo unsafe.Pointer) CVReturn
var _cVDisplayLinkSetOutputCallbackErr error

// TryCVDisplayLinkSetOutputCallback is like [CVDisplayLinkSetOutputCallback] but returns an error
// instead of panicking if CVDisplayLinkSetOutputCallback is unavailable at run time.
func TryCVDisplayLinkSetOutputCallback(displayLink CVDisplayLinkRef, callback CVDisplayLinkOutputCallback, userInfo unsafe.Pointer) (CVReturn, error) {
	if _cVDisplayLinkSetOutputCallback == nil {
		return *new(CVReturn), symbolCallError("CVDisplayLinkSetOutputCallback", "10.4", _cVDisplayLinkSetOutputCallbackErr)
	}
	return _cVDisplayLinkSetOutputCallback(displayLink, callback, userInfo), nil
}

// CVDisplayLinkSetOutputCallback sets the renderer output callback function.
//
// It panics if CVDisplayLinkSetOutputCallback is unavailable at run time;
// use [TryCVDisplayLinkSetOutputCallback] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkSetOutputCallback(_:_:_:)
func CVDisplayLinkSetOutputCallback(displayLink CVDisplayLinkRef, callback CVDisplayLinkOutputCallback, userInfo unsafe.Pointer) CVReturn {
	result, callErr := TryCVDisplayLinkSetOutputCallback(displayLink, callback, userInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkSetOutputHandler func(displayLink CVDisplayLinkRef, handler unsafe.Pointer) CVReturn
var _cVDisplayLinkSetOutputHandlerErr error

// TryCVDisplayLinkSetOutputHandler is like [CVDisplayLinkSetOutputHandler] but returns an error
// instead of panicking if CVDisplayLinkSetOutputHandler is unavailable at run time.
func TryCVDisplayLinkSetOutputHandler(displayLink CVDisplayLinkRef, handler CVDisplayLinkOutputHandler) (CVReturn, error) {
	if _cVDisplayLinkSetOutputHandler == nil {
		return *new(CVReturn), symbolCallError("CVDisplayLinkSetOutputHandler", "10.4", _cVDisplayLinkSetOutputHandlerErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *CVDisplayLinkRef, blockArg1 *CVTimeStamp, blockArg2 *CVTimeStamp, blockArg3 uint64, blockArg4 *uint64) int32 {
		return handler(blockArg0, blockArg1, blockArg2, blockArg3, blockArg4)
	})
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	return _cVDisplayLinkSetOutputHandler(displayLink, _block0), nil
}

// CVDisplayLinkSetOutputHandler.
//
// It panics if CVDisplayLinkSetOutputHandler is unavailable at run time;
// use [TryCVDisplayLinkSetOutputHandler] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkSetOutputHandler(_:_:)
func CVDisplayLinkSetOutputHandler(displayLink CVDisplayLinkRef, handler CVDisplayLinkOutputHandler) CVReturn {
	result, callErr := TryCVDisplayLinkSetOutputHandler(displayLink, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkStart func(displayLink CVDisplayLinkRef) CVReturn
var _cVDisplayLinkStartErr error

// TryCVDisplayLinkStart is like [CVDisplayLinkStart] but returns an error
// instead of panicking if CVDisplayLinkStart is unavailable at run time.
func TryCVDisplayLinkStart(displayLink CVDisplayLinkRef) (CVReturn, error) {
	if _cVDisplayLinkStart == nil {
		return *new(CVReturn), symbolCallError("CVDisplayLinkStart", "10.4", _cVDisplayLinkStartErr)
	}
	return _cVDisplayLinkStart(displayLink), nil
}

// CVDisplayLinkStart activates a display link.
//
// It panics if CVDisplayLinkStart is unavailable at run time;
// use [TryCVDisplayLinkStart] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkStart(_:)
func CVDisplayLinkStart(displayLink CVDisplayLinkRef) CVReturn {
	result, callErr := TryCVDisplayLinkStart(displayLink)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkStop func(displayLink CVDisplayLinkRef) CVReturn
var _cVDisplayLinkStopErr error

// TryCVDisplayLinkStop is like [CVDisplayLinkStop] but returns an error
// instead of panicking if CVDisplayLinkStop is unavailable at run time.
func TryCVDisplayLinkStop(displayLink CVDisplayLinkRef) (CVReturn, error) {
	if _cVDisplayLinkStop == nil {
		return *new(CVReturn), symbolCallError("CVDisplayLinkStop", "10.4", _cVDisplayLinkStopErr)
	}
	return _cVDisplayLinkStop(displayLink), nil
}

// CVDisplayLinkStop stops a display link.
//
// It panics if CVDisplayLinkStop is unavailable at run time;
// use [TryCVDisplayLinkStop] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkStop(_:)
func CVDisplayLinkStop(displayLink CVDisplayLinkRef) CVReturn {
	result, callErr := TryCVDisplayLinkStop(displayLink)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVDisplayLinkTranslateTime func(displayLink CVDisplayLinkRef, inTime *CVTimeStamp, outTime *CVTimeStamp) CVReturn
var _cVDisplayLinkTranslateTimeErr error

// TryCVDisplayLinkTranslateTime is like [CVDisplayLinkTranslateTime] but returns an error
// instead of panicking if CVDisplayLinkTranslateTime is unavailable at run time.
func TryCVDisplayLinkTranslateTime(displayLink CVDisplayLinkRef, inTime *CVTimeStamp, outTime *CVTimeStamp) (CVReturn, error) {
	if _cVDisplayLinkTranslateTime == nil {
		return *new(CVReturn), symbolCallError("CVDisplayLinkTranslateTime", "10.4", _cVDisplayLinkTranslateTimeErr)
	}
	return _cVDisplayLinkTranslateTime(displayLink, inTime, outTime), nil
}

// CVDisplayLinkTranslateTime translates the time in the display link’s time base from one representation to another.
//
// It panics if CVDisplayLinkTranslateTime is unavailable at run time;
// use [TryCVDisplayLinkTranslateTime] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 15.0. use NSView.displayLink(target:selector:), NSWindow.displayLink(target:selector:), or NSScreen.displayLink(target:selector:)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVDisplayLinkTranslateTime(_:_:_:)
func CVDisplayLinkTranslateTime(displayLink CVDisplayLinkRef, inTime *CVTimeStamp, outTime *CVTimeStamp) CVReturn {
	result, callErr := TryCVDisplayLinkTranslateTime(displayLink, inTime, outTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVGetCurrentHostTimeSymbol uintptr
var _cVGetCurrentHostTimeErr error

// TryCVGetCurrentHostTime is like [CVGetCurrentHostTime] but returns an error
// instead of panicking if CVGetCurrentHostTime is unavailable at run time.
func TryCVGetCurrentHostTime() (uint64, error) {
	if _cVGetCurrentHostTimeSymbol == 0 {
		return 0, symbolCallError("CVGetCurrentHostTime", "10.4", _cVGetCurrentHostTimeErr)
	}
	_r1 := appleffi.Call0(_cVGetCurrentHostTimeSymbol)
	return uint64(_r1), nil
}

// CVGetCurrentHostTime returns the current system time.
//
// It panics if CVGetCurrentHostTime is unavailable at run time;
// use [TryCVGetCurrentHostTime] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVGetCurrentHostTime()
func CVGetCurrentHostTime() uint64 {
	result, callErr := TryCVGetCurrentHostTime()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVGetHostClockFrequencySymbol uintptr
var _cVGetHostClockFrequencyErr error

// TryCVGetHostClockFrequency is like [CVGetHostClockFrequency] but returns an error
// instead of panicking if CVGetHostClockFrequency is unavailable at run time.
func TryCVGetHostClockFrequency() (float64, error) {
	if _cVGetHostClockFrequencySymbol == 0 {
		return 0.0, symbolCallError("CVGetHostClockFrequency", "10.4", _cVGetHostClockFrequencyErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_, _rf1 := appleffi.CallFloat(_cVGetHostClockFrequencySymbol, 0, &_args, 0)
	return math.Float64frombits(uint64(_rf1)), nil
}

// CVGetHostClockFrequency returns the frequency of updates to the system time.
//
// It panics if CVGetHostClockFrequency is unavailable at run time;
// use [TryCVGetHostClockFrequency] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVGetHostClockFrequency()
func CVGetHostClockFrequency() float64 {
	result, callErr := TryCVGetHostClockFrequency()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVGetHostClockMinimumTimeDeltaSymbol uintptr
var _cVGetHostClockMinimumTimeDeltaErr error

// TryCVGetHostClockMinimumTimeDelta is like [CVGetHostClockMinimumTimeDelta] but returns an error
// instead of panicking if CVGetHostClockMinimumTimeDelta is unavailable at run time.
func TryCVGetHostClockMinimumTimeDelta() (uint32, error) {
	if _cVGetHostClockMinimumTimeDeltaSymbol == 0 {
		return 0, symbolCallError("CVGetHostClockMinimumTimeDelta", "10.4", _cVGetHostClockMinimumTimeDeltaErr)
	}
	_r1 := appleffi.Call0(_cVGetHostClockMinimumTimeDeltaSymbol)
	return uint32(_r1), nil
}

// CVGetHostClockMinimumTimeDelta returns the smallest possible increment in the system time.
//
// It panics if CVGetHostClockMinimumTimeDelta is unavailable at run time;
// use [TryCVGetHostClockMinimumTimeDelta] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVGetHostClockMinimumTimeDelta()
func CVGetHostClockMinimumTimeDelta() uint32 {
	result, callErr := TryCVGetHostClockMinimumTimeDelta()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVImageBufferCreateColorSpaceFromAttachmentsSymbol uintptr
var _cVImageBufferCreateColorSpaceFromAttachmentsErr error

// TryCVImageBufferCreateColorSpaceFromAttachments is like [CVImageBufferCreateColorSpaceFromAttachments] but returns an error
// instead of panicking if CVImageBufferCreateColorSpaceFromAttachments is unavailable at run time.
func TryCVImageBufferCreateColorSpaceFromAttachments(attachments corefoundation.CFDictionaryRef) (coregraphics.CGColorSpaceRef, error) {
	if _cVImageBufferCreateColorSpaceFromAttachmentsSymbol == 0 {
		return *new(coregraphics.CGColorSpaceRef), symbolCallError("CVImageBufferCreateColorSpaceFromAttachments", "10.8", _cVImageBufferCreateColorSpaceFromAttachmentsErr)
	}
	_r1 := appleffi.Call1(_cVImageBufferCreateColorSpaceFromAttachmentsSymbol, uintptr(attachments))
	return coregraphics.CGColorSpaceRef(_r1), nil
}

// CVImageBufferCreateColorSpaceFromAttachments attempts to create a Core Graphics color space from the image buffer’s attachments that you specify.
//
// It panics if CVImageBufferCreateColorSpaceFromAttachments is unavailable at run time;
// use [TryCVImageBufferCreateColorSpaceFromAttachments] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVImageBufferCreateColorSpaceFromAttachments(_:)
func CVImageBufferCreateColorSpaceFromAttachments(attachments corefoundation.CFDictionaryRef) coregraphics.CGColorSpaceRef {
	result, callErr := TryCVImageBufferCreateColorSpaceFromAttachments(attachments)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVImageBufferGetCleanRect func(imageBuffer CVImageBufferRef) corefoundation.CGRect
var _cVImageBufferGetCleanRectErr error

// TryCVImageBufferGetCleanRect is like [CVImageBufferGetCleanRect] but returns an error
// instead of panicking if CVImageBufferGetCleanRect is unavailable at run time.
func TryCVImageBufferGetCleanRect(imageBuffer CVImageBufferRef) (corefoundation.CGRect, error) {
	if _cVImageBufferGetCleanRect == nil {
		return corefoundation.CGRect{}, symbolCallError("CVImageBufferGetCleanRect", "10.4", _cVImageBufferGetCleanRectErr)
	}
	return _cVImageBufferGetCleanRect(imageBuffer), nil
}

// CVImageBufferGetCleanRect returns the source rectangle of a Core Video image buffer that represents the clean aperture of the buffer in encoded pixels.
//
// It panics if CVImageBufferGetCleanRect is unavailable at run time;
// use [TryCVImageBufferGetCleanRect] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVImageBufferGetCleanRect(_:)
func CVImageBufferGetCleanRect(imageBuffer CVImageBufferRef) corefoundation.CGRect {
	result, callErr := TryCVImageBufferGetCleanRect(imageBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVImageBufferGetColorSpaceSymbol uintptr
var _cVImageBufferGetColorSpaceErr error

// TryCVImageBufferGetColorSpace is like [CVImageBufferGetColorSpace] but returns an error
// instead of panicking if CVImageBufferGetColorSpace is unavailable at run time.
func TryCVImageBufferGetColorSpace(imageBuffer CVImageBufferRef) (coregraphics.CGColorSpaceRef, error) {
	if _cVImageBufferGetColorSpaceSymbol == 0 {
		return *new(coregraphics.CGColorSpaceRef), symbolCallError("CVImageBufferGetColorSpace", "10.4", _cVImageBufferGetColorSpaceErr)
	}
	_r1 := appleffi.Call1(_cVImageBufferGetColorSpaceSymbol, uintptr(imageBuffer))
	return coregraphics.CGColorSpaceRef(_r1), nil
}

// CVImageBufferGetColorSpace returns the color space of a Core Video image buffer.
//
// It panics if CVImageBufferGetColorSpace is unavailable at run time;
// use [TryCVImageBufferGetColorSpace] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVImageBufferGetColorSpace(_:)
func CVImageBufferGetColorSpace(imageBuffer CVImageBufferRef) coregraphics.CGColorSpaceRef {
	result, callErr := TryCVImageBufferGetColorSpace(imageBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVImageBufferGetDisplaySize func(imageBuffer CVImageBufferRef) corefoundation.CGSize
var _cVImageBufferGetDisplaySizeErr error

// TryCVImageBufferGetDisplaySize is like [CVImageBufferGetDisplaySize] but returns an error
// instead of panicking if CVImageBufferGetDisplaySize is unavailable at run time.
func TryCVImageBufferGetDisplaySize(imageBuffer CVImageBufferRef) (corefoundation.CGSize, error) {
	if _cVImageBufferGetDisplaySize == nil {
		return corefoundation.CGSize{}, symbolCallError("CVImageBufferGetDisplaySize", "10.4", _cVImageBufferGetDisplaySizeErr)
	}
	return _cVImageBufferGetDisplaySize(imageBuffer), nil
}

// CVImageBufferGetDisplaySize returns the nominal output display size, in square pixels, of a Core Video image buffer.
//
// It panics if CVImageBufferGetDisplaySize is unavailable at run time;
// use [TryCVImageBufferGetDisplaySize] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVImageBufferGetDisplaySize(_:)
func CVImageBufferGetDisplaySize(imageBuffer CVImageBufferRef) corefoundation.CGSize {
	result, callErr := TryCVImageBufferGetDisplaySize(imageBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVImageBufferGetEncodedSize func(imageBuffer CVImageBufferRef) corefoundation.CGSize
var _cVImageBufferGetEncodedSizeErr error

// TryCVImageBufferGetEncodedSize is like [CVImageBufferGetEncodedSize] but returns an error
// instead of panicking if CVImageBufferGetEncodedSize is unavailable at run time.
func TryCVImageBufferGetEncodedSize(imageBuffer CVImageBufferRef) (corefoundation.CGSize, error) {
	if _cVImageBufferGetEncodedSize == nil {
		return corefoundation.CGSize{}, symbolCallError("CVImageBufferGetEncodedSize", "10.4", _cVImageBufferGetEncodedSizeErr)
	}
	return _cVImageBufferGetEncodedSize(imageBuffer), nil
}

// CVImageBufferGetEncodedSize returns the full encoded dimensions of a Core Video image buffer.
//
// It panics if CVImageBufferGetEncodedSize is unavailable at run time;
// use [TryCVImageBufferGetEncodedSize] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVImageBufferGetEncodedSize(_:)
func CVImageBufferGetEncodedSize(imageBuffer CVImageBufferRef) corefoundation.CGSize {
	result, callErr := TryCVImageBufferGetEncodedSize(imageBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVImageBufferIsFlippedSymbol uintptr
var _cVImageBufferIsFlippedErr error

// TryCVImageBufferIsFlipped is like [CVImageBufferIsFlipped] but returns an error
// instead of panicking if CVImageBufferIsFlipped is unavailable at run time.
func TryCVImageBufferIsFlipped(imageBuffer CVImageBufferRef) (bool, error) {
	if _cVImageBufferIsFlippedSymbol == 0 {
		return false, symbolCallError("CVImageBufferIsFlipped", "10.4", _cVImageBufferIsFlippedErr)
	}
	_r1 := appleffi.Call1(_cVImageBufferIsFlippedSymbol, uintptr(imageBuffer))
	return byte(_r1) != 0, nil
}

// CVImageBufferIsFlipped returns a Boolean value indicating whether the image is vertically flipped.
//
// It panics if CVImageBufferIsFlipped is unavailable at run time;
// use [TryCVImageBufferIsFlipped] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVImageBufferIsFlipped(_:)
func CVImageBufferIsFlipped(imageBuffer CVImageBufferRef) bool {
	result, callErr := TryCVImageBufferIsFlipped(imageBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVIsCompressedPixelFormatAvailableSymbol uintptr
var _cVIsCompressedPixelFormatAvailableErr error

// TryCVIsCompressedPixelFormatAvailable is like [CVIsCompressedPixelFormatAvailable] but returns an error
// instead of panicking if CVIsCompressedPixelFormatAvailable is unavailable at run time.
func TryCVIsCompressedPixelFormatAvailable(pixelFormatType uint32) (bool, error) {
	if _cVIsCompressedPixelFormatAvailableSymbol == 0 {
		return false, symbolCallError("CVIsCompressedPixelFormatAvailable", "12.0", _cVIsCompressedPixelFormatAvailableErr)
	}
	_r1 := appleffi.Call1(_cVIsCompressedPixelFormatAvailableSymbol, uintptr(pixelFormatType))
	return byte(_r1) != 0, nil
}

// CVIsCompressedPixelFormatAvailable.
//
// It panics if CVIsCompressedPixelFormatAvailable is unavailable at run time;
// use [TryCVIsCompressedPixelFormatAvailable] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVIsCompressedPixelFormatAvailable(_:)
func CVIsCompressedPixelFormatAvailable(pixelFormatType uint32) bool {
	result, callErr := TryCVIsCompressedPixelFormatAvailable(pixelFormatType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVMetalBufferCacheCreate func(allocator corefoundation.CFAllocatorRef, cacheAttributes corefoundation.CFDictionaryRef, metalDevice metal.MTLDeviceObject, cacheOut *CVMetalBufferCacheRef) CVReturn
var _cVMetalBufferCacheCreateErr error

// TryCVMetalBufferCacheCreate is like [CVMetalBufferCacheCreate] but returns an error
// instead of panicking if CVMetalBufferCacheCreate is unavailable at run time.
func TryCVMetalBufferCacheCreate(allocator corefoundation.CFAllocatorRef, cacheAttributes corefoundation.CFDictionaryRef, metalDevice metal.MTLDeviceObject, cacheOut *CVMetalBufferCacheRef) (CVReturn, error) {
	if _cVMetalBufferCacheCreate == nil {
		return *new(CVReturn), symbolCallError("CVMetalBufferCacheCreate", "15.0", _cVMetalBufferCacheCreateErr)
	}
	return _cVMetalBufferCacheCreate(allocator, cacheAttributes, metalDevice, cacheOut), nil
}

// CVMetalBufferCacheCreate.
//
// It panics if CVMetalBufferCacheCreate is unavailable at run time;
// use [TryCVMetalBufferCacheCreate] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVMetalBufferCacheCreate(_:_:_:_:)
func CVMetalBufferCacheCreate(allocator corefoundation.CFAllocatorRef, cacheAttributes corefoundation.CFDictionaryRef, metalDevice metal.MTLDeviceObject, cacheOut *CVMetalBufferCacheRef) CVReturn {
	result, callErr := TryCVMetalBufferCacheCreate(allocator, cacheAttributes, metalDevice, cacheOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVMetalBufferCacheCreateBufferFromImage func(allocator corefoundation.CFAllocatorRef, bufferCache CVMetalBufferCacheRef, imageBuffer CVImageBufferRef, bufferOut *CVMetalBufferRef) CVReturn
var _cVMetalBufferCacheCreateBufferFromImageErr error

// TryCVMetalBufferCacheCreateBufferFromImage is like [CVMetalBufferCacheCreateBufferFromImage] but returns an error
// instead of panicking if CVMetalBufferCacheCreateBufferFromImage is unavailable at run time.
func TryCVMetalBufferCacheCreateBufferFromImage(allocator corefoundation.CFAllocatorRef, bufferCache CVMetalBufferCacheRef, imageBuffer CVImageBufferRef, bufferOut *CVMetalBufferRef) (CVReturn, error) {
	if _cVMetalBufferCacheCreateBufferFromImage == nil {
		return *new(CVReturn), symbolCallError("CVMetalBufferCacheCreateBufferFromImage", "15.0", _cVMetalBufferCacheCreateBufferFromImageErr)
	}
	return _cVMetalBufferCacheCreateBufferFromImage(allocator, bufferCache, imageBuffer, bufferOut), nil
}

// CVMetalBufferCacheCreateBufferFromImage.
//
// It panics if CVMetalBufferCacheCreateBufferFromImage is unavailable at run time;
// use [TryCVMetalBufferCacheCreateBufferFromImage] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVMetalBufferCacheCreateBufferFromImage(_:_:_:_:)
func CVMetalBufferCacheCreateBufferFromImage(allocator corefoundation.CFAllocatorRef, bufferCache CVMetalBufferCacheRef, imageBuffer CVImageBufferRef, bufferOut *CVMetalBufferRef) CVReturn {
	result, callErr := TryCVMetalBufferCacheCreateBufferFromImage(allocator, bufferCache, imageBuffer, bufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVMetalBufferCacheFlush func(bufferCache CVMetalBufferCacheRef, options CVOptionFlags)
var _cVMetalBufferCacheFlushErr error

// TryCVMetalBufferCacheFlush is like [CVMetalBufferCacheFlush] but returns an error
// instead of panicking if CVMetalBufferCacheFlush is unavailable at run time.
func TryCVMetalBufferCacheFlush(bufferCache CVMetalBufferCacheRef, options CVOptionFlags) error {
	if _cVMetalBufferCacheFlush == nil {
		return symbolCallError("CVMetalBufferCacheFlush", "15.0", _cVMetalBufferCacheFlushErr)
	}
	_cVMetalBufferCacheFlush(bufferCache, options)
	return nil
}

// CVMetalBufferCacheFlush.
//
// It panics if CVMetalBufferCacheFlush is unavailable at run time;
// use [TryCVMetalBufferCacheFlush] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVMetalBufferCacheFlush(_:_:)
func CVMetalBufferCacheFlush(bufferCache CVMetalBufferCacheRef, options CVOptionFlags) {
	if callErr := TryCVMetalBufferCacheFlush(bufferCache, options); callErr != nil {
		panic(callErr)
	}
}

var _cVMetalBufferCacheGetTypeIDSymbol uintptr
var _cVMetalBufferCacheGetTypeIDErr error

// TryCVMetalBufferCacheGetTypeID is like [CVMetalBufferCacheGetTypeID] but returns an error
// instead of panicking if CVMetalBufferCacheGetTypeID is unavailable at run time.
func TryCVMetalBufferCacheGetTypeID() (uint, error) {
	if _cVMetalBufferCacheGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CVMetalBufferCacheGetTypeID", "15.0", _cVMetalBufferCacheGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cVMetalBufferCacheGetTypeIDSymbol)
	return uint(_r1), nil
}

// CVMetalBufferCacheGetTypeID.
//
// It panics if CVMetalBufferCacheGetTypeID is unavailable at run time;
// use [TryCVMetalBufferCacheGetTypeID] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVMetalBufferCacheGetTypeID()
func CVMetalBufferCacheGetTypeID() uint {
	result, callErr := TryCVMetalBufferCacheGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVMetalBufferGetBuffer func(buffer CVMetalBufferRef) unsafe.Pointer
var _cVMetalBufferGetBufferErr error

// TryCVMetalBufferGetBuffer is like [CVMetalBufferGetBuffer] but returns an error
// instead of panicking if CVMetalBufferGetBuffer is unavailable at run time.
func TryCVMetalBufferGetBuffer(buffer CVMetalBufferRef) (metal.MTLBufferObject, error) {
	if _cVMetalBufferGetBuffer == nil {
		return metal.MTLBufferObject{}, symbolCallError("CVMetalBufferGetBuffer", "15.0", _cVMetalBufferGetBufferErr)
	}
	rv := _cVMetalBufferGetBuffer(buffer)
	return metal.MTLBufferObjectFromID(objc.IDFrom(rv)), nil
}

// CVMetalBufferGetBuffer.
//
// It panics if CVMetalBufferGetBuffer is unavailable at run time;
// use [TryCVMetalBufferGetBuffer] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVMetalBufferGetBuffer(_:)
func CVMetalBufferGetBuffer(buffer CVMetalBufferRef) metal.MTLBufferObject {
	result, callErr := TryCVMetalBufferGetBuffer(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVMetalBufferGetTypeIDSymbol uintptr
var _cVMetalBufferGetTypeIDErr error

// TryCVMetalBufferGetTypeID is like [CVMetalBufferGetTypeID] but returns an error
// instead of panicking if CVMetalBufferGetTypeID is unavailable at run time.
func TryCVMetalBufferGetTypeID() (uint, error) {
	if _cVMetalBufferGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CVMetalBufferGetTypeID", "15.0", _cVMetalBufferGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cVMetalBufferGetTypeIDSymbol)
	return uint(_r1), nil
}

// CVMetalBufferGetTypeID.
//
// It panics if CVMetalBufferGetTypeID is unavailable at run time;
// use [TryCVMetalBufferGetTypeID] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVMetalBufferGetTypeID()
func CVMetalBufferGetTypeID() uint {
	result, callErr := TryCVMetalBufferGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVMetalTextureCacheCreate func(allocator corefoundation.CFAllocatorRef, cacheAttributes corefoundation.CFDictionaryRef, metalDevice metal.MTLDeviceObject, textureAttributes corefoundation.CFDictionaryRef, cacheOut *CVMetalTextureCacheRef) CVReturn
var _cVMetalTextureCacheCreateErr error

// TryCVMetalTextureCacheCreate is like [CVMetalTextureCacheCreate] but returns an error
// instead of panicking if CVMetalTextureCacheCreate is unavailable at run time.
func TryCVMetalTextureCacheCreate(allocator corefoundation.CFAllocatorRef, cacheAttributes corefoundation.CFDictionaryRef, metalDevice metal.MTLDeviceObject, textureAttributes corefoundation.CFDictionaryRef, cacheOut *CVMetalTextureCacheRef) (CVReturn, error) {
	if _cVMetalTextureCacheCreate == nil {
		return *new(CVReturn), symbolCallError("CVMetalTextureCacheCreate", "10.11", _cVMetalTextureCacheCreateErr)
	}
	return _cVMetalTextureCacheCreate(allocator, cacheAttributes, metalDevice, textureAttributes, cacheOut), nil
}

// CVMetalTextureCacheCreate creates a new texture cache.
//
// It panics if CVMetalTextureCacheCreate is unavailable at run time;
// use [TryCVMetalTextureCacheCreate] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVMetalTextureCacheCreate(_:_:_:_:_:)
func CVMetalTextureCacheCreate(allocator corefoundation.CFAllocatorRef, cacheAttributes corefoundation.CFDictionaryRef, metalDevice metal.MTLDeviceObject, textureAttributes corefoundation.CFDictionaryRef, cacheOut *CVMetalTextureCacheRef) CVReturn {
	result, callErr := TryCVMetalTextureCacheCreate(allocator, cacheAttributes, metalDevice, textureAttributes, cacheOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVMetalTextureCacheCreateTextureFromImage func(allocator corefoundation.CFAllocatorRef, textureCache CVMetalTextureCacheRef, sourceImage CVImageBufferRef, textureAttributes corefoundation.CFDictionaryRef, pixelFormat metal.MTLPixelFormat, width uintptr, height uintptr, planeIndex uintptr, textureOut *CVMetalTextureRef) CVReturn
var _cVMetalTextureCacheCreateTextureFromImageErr error

// TryCVMetalTextureCacheCreateTextureFromImage is like [CVMetalTextureCacheCreateTextureFromImage] but returns an error
// instead of panicking if CVMetalTextureCacheCreateTextureFromImage is unavailable at run time.
func TryCVMetalTextureCacheCreateTextureFromImage(allocator corefoundation.CFAllocatorRef, textureCache CVMetalTextureCacheRef, sourceImage CVImageBufferRef, textureAttributes corefoundation.CFDictionaryRef, pixelFormat metal.MTLPixelFormat, width uintptr, height uintptr, planeIndex uintptr, textureOut *CVMetalTextureRef) (CVReturn, error) {
	if _cVMetalTextureCacheCreateTextureFromImage == nil {
		return *new(CVReturn), symbolCallError("CVMetalTextureCacheCreateTextureFromImage", "10.11", _cVMetalTextureCacheCreateTextureFromImageErr)
	}
	return _cVMetalTextureCacheCreateTextureFromImage(allocator, textureCache, sourceImage, textureAttributes, pixelFormat, width, height, planeIndex, textureOut), nil
}

// CVMetalTextureCacheCreateTextureFromImage creates a Core Video Metal texture buffer from an existing image buffer.
//
// It panics if CVMetalTextureCacheCreateTextureFromImage is unavailable at run time;
// use [TryCVMetalTextureCacheCreateTextureFromImage] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVMetalTextureCacheCreateTextureFromImage(_:_:_:_:_:_:_:_:_:)
func CVMetalTextureCacheCreateTextureFromImage(allocator corefoundation.CFAllocatorRef, textureCache CVMetalTextureCacheRef, sourceImage CVImageBufferRef, textureAttributes corefoundation.CFDictionaryRef, pixelFormat metal.MTLPixelFormat, width uintptr, height uintptr, planeIndex uintptr, textureOut *CVMetalTextureRef) CVReturn {
	result, callErr := TryCVMetalTextureCacheCreateTextureFromImage(allocator, textureCache, sourceImage, textureAttributes, pixelFormat, width, height, planeIndex, textureOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVMetalTextureCacheFlush func(textureCache CVMetalTextureCacheRef, options CVOptionFlags)
var _cVMetalTextureCacheFlushErr error

// TryCVMetalTextureCacheFlush is like [CVMetalTextureCacheFlush] but returns an error
// instead of panicking if CVMetalTextureCacheFlush is unavailable at run time.
func TryCVMetalTextureCacheFlush(textureCache CVMetalTextureCacheRef, options CVOptionFlags) error {
	if _cVMetalTextureCacheFlush == nil {
		return symbolCallError("CVMetalTextureCacheFlush", "10.11", _cVMetalTextureCacheFlushErr)
	}
	_cVMetalTextureCacheFlush(textureCache, options)
	return nil
}

// CVMetalTextureCacheFlush manually flushes the contents of the provided texture cache.
//
// It panics if CVMetalTextureCacheFlush is unavailable at run time;
// use [TryCVMetalTextureCacheFlush] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVMetalTextureCacheFlush(_:_:)
func CVMetalTextureCacheFlush(textureCache CVMetalTextureCacheRef, options CVOptionFlags) {
	if callErr := TryCVMetalTextureCacheFlush(textureCache, options); callErr != nil {
		panic(callErr)
	}
}

var _cVMetalTextureCacheGetTypeIDSymbol uintptr
var _cVMetalTextureCacheGetTypeIDErr error

// TryCVMetalTextureCacheGetTypeID is like [CVMetalTextureCacheGetTypeID] but returns an error
// instead of panicking if CVMetalTextureCacheGetTypeID is unavailable at run time.
func TryCVMetalTextureCacheGetTypeID() (uint, error) {
	if _cVMetalTextureCacheGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CVMetalTextureCacheGetTypeID", "10.11", _cVMetalTextureCacheGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cVMetalTextureCacheGetTypeIDSymbol)
	return uint(_r1), nil
}

// CVMetalTextureCacheGetTypeID returns the Core Foundation type identifier for a Core Video Metal texture cache.
//
// It panics if CVMetalTextureCacheGetTypeID is unavailable at run time;
// use [TryCVMetalTextureCacheGetTypeID] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVMetalTextureCacheGetTypeID()
func CVMetalTextureCacheGetTypeID() uint {
	result, callErr := TryCVMetalTextureCacheGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVMetalTextureGetCleanTexCoords func(image CVMetalTextureRef, lowerLeft *float32, lowerRight *float32, upperRight *float32, upperLeft *float32)
var _cVMetalTextureGetCleanTexCoordsErr error

// TryCVMetalTextureGetCleanTexCoords is like [CVMetalTextureGetCleanTexCoords] but returns an error
// instead of panicking if CVMetalTextureGetCleanTexCoords is unavailable at run time.
func TryCVMetalTextureGetCleanTexCoords(image CVMetalTextureRef, lowerLeft []float32, lowerRight []float32, upperRight []float32, upperLeft []float32) error {
	if _cVMetalTextureGetCleanTexCoords == nil {
		return symbolCallError("CVMetalTextureGetCleanTexCoords", "10.11", _cVMetalTextureGetCleanTexCoordsErr)
	}
	_cVMetalTextureGetCleanTexCoords(image, unsafe.SliceData(lowerLeft), unsafe.SliceData(lowerRight), unsafe.SliceData(upperRight), unsafe.SliceData(upperLeft))
	return nil
}

// CVMetalTextureGetCleanTexCoords returns convenient normalized texture coordinates for the part of the image that should be displayed.
//
// It panics if CVMetalTextureGetCleanTexCoords is unavailable at run time;
// use [TryCVMetalTextureGetCleanTexCoords] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVMetalTextureGetCleanTexCoords(_:_:_:_:_:)
func CVMetalTextureGetCleanTexCoords(image CVMetalTextureRef, lowerLeft []float32, lowerRight []float32, upperRight []float32, upperLeft []float32) {
	if callErr := TryCVMetalTextureGetCleanTexCoords(image, lowerLeft, lowerRight, upperRight, upperLeft); callErr != nil {
		panic(callErr)
	}
}

var _cVMetalTextureGetTexture func(image CVMetalTextureRef) unsafe.Pointer
var _cVMetalTextureGetTextureErr error

// TryCVMetalTextureGetTexture is like [CVMetalTextureGetTexture] but returns an error
// instead of panicking if CVMetalTextureGetTexture is unavailable at run time.
func TryCVMetalTextureGetTexture(image CVMetalTextureRef) (metal.MTLTextureObject, error) {
	if _cVMetalTextureGetTexture == nil {
		return metal.MTLTextureObject{}, symbolCallError("CVMetalTextureGetTexture", "10.11", _cVMetalTextureGetTextureErr)
	}
	rv := _cVMetalTextureGetTexture(image)
	return metal.MTLTextureObjectFromID(objc.IDFrom(rv)), nil
}

// CVMetalTextureGetTexture returns the Metal texture object for the image buffer.
//
// It panics if CVMetalTextureGetTexture is unavailable at run time;
// use [TryCVMetalTextureGetTexture] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVMetalTextureGetTexture(_:)
func CVMetalTextureGetTexture(image CVMetalTextureRef) metal.MTLTextureObject {
	result, callErr := TryCVMetalTextureGetTexture(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVMetalTextureGetTypeIDSymbol uintptr
var _cVMetalTextureGetTypeIDErr error

// TryCVMetalTextureGetTypeID is like [CVMetalTextureGetTypeID] but returns an error
// instead of panicking if CVMetalTextureGetTypeID is unavailable at run time.
func TryCVMetalTextureGetTypeID() (uint, error) {
	if _cVMetalTextureGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CVMetalTextureGetTypeID", "10.11", _cVMetalTextureGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cVMetalTextureGetTypeIDSymbol)
	return uint(_r1), nil
}

// CVMetalTextureGetTypeID returns the Core Foundation type identifier for a CoreVideo Metal texture-based image buffer.
//
// It panics if CVMetalTextureGetTypeID is unavailable at run time;
// use [TryCVMetalTextureGetTypeID] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVMetalTextureGetTypeID()
func CVMetalTextureGetTypeID() uint {
	result, callErr := TryCVMetalTextureGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVMetalTextureIsFlippedSymbol uintptr
var _cVMetalTextureIsFlippedErr error

// TryCVMetalTextureIsFlipped is like [CVMetalTextureIsFlipped] but returns an error
// instead of panicking if CVMetalTextureIsFlipped is unavailable at run time.
func TryCVMetalTextureIsFlipped(image CVMetalTextureRef) (bool, error) {
	if _cVMetalTextureIsFlippedSymbol == 0 {
		return false, symbolCallError("CVMetalTextureIsFlipped", "10.11", _cVMetalTextureIsFlippedErr)
	}
	_r1 := appleffi.Call1(_cVMetalTextureIsFlippedSymbol, uintptr(image))
	return byte(_r1) != 0, nil
}

// CVMetalTextureIsFlipped returns a Boolean value indicating whether the texture image is vertically flipped.
//
// It panics if CVMetalTextureIsFlipped is unavailable at run time;
// use [TryCVMetalTextureIsFlipped] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVMetalTextureIsFlipped(_:)
func CVMetalTextureIsFlipped(image CVMetalTextureRef) bool {
	result, callErr := TryCVMetalTextureIsFlipped(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLBufferAttachSymbol uintptr
var _cVOpenGLBufferAttachErr error

// TryCVOpenGLBufferAttach is like [CVOpenGLBufferAttach] but returns an error
// instead of panicking if CVOpenGLBufferAttach is unavailable at run time.
func TryCVOpenGLBufferAttach(openGLBuffer CVOpenGLBufferRef, cglContext unsafe.Pointer, face uint32, level int32, screen int32) (CVReturn, error) {
	if _cVOpenGLBufferAttachSymbol == 0 {
		return *new(CVReturn), symbolCallError("CVOpenGLBufferAttach", "10.4", _cVOpenGLBufferAttachErr)
	}
	_r1 := appleffi.Call5(_cVOpenGLBufferAttachSymbol, uintptr(openGLBuffer), uintptr(cglContext), uintptr(face), uintptr(level), uintptr(screen))
	return CVReturn(_r1), nil
}

// CVOpenGLBufferAttach attaches an OpenGL context to a Core Video OpenGL buffer.
//
// It panics if CVOpenGLBufferAttach is unavailable at run time;
// use [TryCVOpenGLBufferAttach] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLBufferAttach(_:_:_:_:_:)
func CVOpenGLBufferAttach(openGLBuffer CVOpenGLBufferRef, cglContext unsafe.Pointer, face uint32, level int32, screen int32) CVReturn {
	result, callErr := TryCVOpenGLBufferAttach(openGLBuffer, cglContext, face, level, screen)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLBufferCreateSymbol uintptr
var _cVOpenGLBufferCreateErr error

// TryCVOpenGLBufferCreate is like [CVOpenGLBufferCreate] but returns an error
// instead of panicking if CVOpenGLBufferCreate is unavailable at run time.
func TryCVOpenGLBufferCreate(allocator corefoundation.CFAllocatorRef, width uintptr, height uintptr, attributes corefoundation.CFDictionaryRef, bufferOut *CVOpenGLBufferRef) (CVReturn, error) {
	if _cVOpenGLBufferCreateSymbol == 0 {
		return *new(CVReturn), symbolCallError("CVOpenGLBufferCreate", "10.4", _cVOpenGLBufferCreateErr)
	}
	_r1 := appleffi.Call5(_cVOpenGLBufferCreateSymbol, uintptr(allocator), width, height, uintptr(attributes), uintptr(unsafe.Pointer(bufferOut)))
	return CVReturn(_r1), nil
}

// CVOpenGLBufferCreate creates a new Core Video OpenGL buffer that can be used for OpenGL rendering purposes
//
// It panics if CVOpenGLBufferCreate is unavailable at run time;
// use [TryCVOpenGLBufferCreate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLBufferCreate(_:_:_:_:_:)
func CVOpenGLBufferCreate(allocator corefoundation.CFAllocatorRef, width uintptr, height uintptr, attributes corefoundation.CFDictionaryRef, bufferOut *CVOpenGLBufferRef) CVReturn {
	result, callErr := TryCVOpenGLBufferCreate(allocator, width, height, attributes, bufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLBufferGetAttributesSymbol uintptr
var _cVOpenGLBufferGetAttributesErr error

// TryCVOpenGLBufferGetAttributes is like [CVOpenGLBufferGetAttributes] but returns an error
// instead of panicking if CVOpenGLBufferGetAttributes is unavailable at run time.
func TryCVOpenGLBufferGetAttributes(openGLBuffer CVOpenGLBufferRef) (corefoundation.CFDictionaryRef, error) {
	if _cVOpenGLBufferGetAttributesSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CVOpenGLBufferGetAttributes", "10.4", _cVOpenGLBufferGetAttributesErr)
	}
	_r1 := appleffi.Call1(_cVOpenGLBufferGetAttributesSymbol, uintptr(openGLBuffer))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// CVOpenGLBufferGetAttributes obtains the attributes of a Core Video OpenGL buffer.
//
// It panics if CVOpenGLBufferGetAttributes is unavailable at run time;
// use [TryCVOpenGLBufferGetAttributes] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLBufferGetAttributes(_:)
func CVOpenGLBufferGetAttributes(openGLBuffer CVOpenGLBufferRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCVOpenGLBufferGetAttributes(openGLBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLBufferGetTypeIDSymbol uintptr
var _cVOpenGLBufferGetTypeIDErr error

// TryCVOpenGLBufferGetTypeID is like [CVOpenGLBufferGetTypeID] but returns an error
// instead of panicking if CVOpenGLBufferGetTypeID is unavailable at run time.
func TryCVOpenGLBufferGetTypeID() (uint, error) {
	if _cVOpenGLBufferGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CVOpenGLBufferGetTypeID", "10.4", _cVOpenGLBufferGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cVOpenGLBufferGetTypeIDSymbol)
	return uint(_r1), nil
}

// CVOpenGLBufferGetTypeID obtains the Core Foundation type ID for the OpenGL buffer type.
//
// It panics if CVOpenGLBufferGetTypeID is unavailable at run time;
// use [TryCVOpenGLBufferGetTypeID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLBufferGetTypeID()
func CVOpenGLBufferGetTypeID() uint {
	result, callErr := TryCVOpenGLBufferGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLBufferPoolCreateSymbol uintptr
var _cVOpenGLBufferPoolCreateErr error

// TryCVOpenGLBufferPoolCreate is like [CVOpenGLBufferPoolCreate] but returns an error
// instead of panicking if CVOpenGLBufferPoolCreate is unavailable at run time.
func TryCVOpenGLBufferPoolCreate(allocator corefoundation.CFAllocatorRef, poolAttributes corefoundation.CFDictionaryRef, openGLBufferAttributes corefoundation.CFDictionaryRef, poolOut *CVOpenGLBufferPoolRef) (CVReturn, error) {
	if _cVOpenGLBufferPoolCreateSymbol == 0 {
		return *new(CVReturn), symbolCallError("CVOpenGLBufferPoolCreate", "10.4", _cVOpenGLBufferPoolCreateErr)
	}
	_r1 := appleffi.Call4(_cVOpenGLBufferPoolCreateSymbol, uintptr(allocator), uintptr(poolAttributes), uintptr(openGLBufferAttributes), uintptr(unsafe.Pointer(poolOut)))
	return CVReturn(_r1), nil
}

// CVOpenGLBufferPoolCreate creates a new OpenGL buffer pool.
//
// It panics if CVOpenGLBufferPoolCreate is unavailable at run time;
// use [TryCVOpenGLBufferPoolCreate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLBufferPoolCreate(_:_:_:_:)
func CVOpenGLBufferPoolCreate(allocator corefoundation.CFAllocatorRef, poolAttributes corefoundation.CFDictionaryRef, openGLBufferAttributes corefoundation.CFDictionaryRef, poolOut *CVOpenGLBufferPoolRef) CVReturn {
	result, callErr := TryCVOpenGLBufferPoolCreate(allocator, poolAttributes, openGLBufferAttributes, poolOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLBufferPoolCreateOpenGLBuffer func(allocator corefoundation.CFAllocatorRef, openGLBufferPool CVOpenGLBufferPoolRef, openGLBufferOut *CVOpenGLBufferRef) CVReturn
var _cVOpenGLBufferPoolCreateOpenGLBufferErr error

// TryCVOpenGLBufferPoolCreateOpenGLBuffer is like [CVOpenGLBufferPoolCreateOpenGLBuffer] but returns an error
// instead of panicking if CVOpenGLBufferPoolCreateOpenGLBuffer is unavailable at run time.
func TryCVOpenGLBufferPoolCreateOpenGLBuffer(allocator corefoundation.CFAllocatorRef, openGLBufferPool CVOpenGLBufferPoolRef, openGLBufferOut *CVOpenGLBufferRef) (CVReturn, error) {
	if _cVOpenGLBufferPoolCreateOpenGLBuffer == nil {
		return *new(CVReturn), symbolCallError("CVOpenGLBufferPoolCreateOpenGLBuffer", "10.4", _cVOpenGLBufferPoolCreateOpenGLBufferErr)
	}
	return _cVOpenGLBufferPoolCreateOpenGLBuffer(allocator, openGLBufferPool, openGLBufferOut), nil
}

// CVOpenGLBufferPoolCreateOpenGLBuffer creates a new OpenGL buffer from an OpenGL buffer pool.
//
// It panics if CVOpenGLBufferPoolCreateOpenGLBuffer is unavailable at run time;
// use [TryCVOpenGLBufferPoolCreateOpenGLBuffer] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLBufferPoolCreateOpenGLBuffer(_:_:_:)
func CVOpenGLBufferPoolCreateOpenGLBuffer(allocator corefoundation.CFAllocatorRef, openGLBufferPool CVOpenGLBufferPoolRef, openGLBufferOut *CVOpenGLBufferRef) CVReturn {
	result, callErr := TryCVOpenGLBufferPoolCreateOpenGLBuffer(allocator, openGLBufferPool, openGLBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLBufferPoolGetAttributes func(pool CVOpenGLBufferPoolRef) corefoundation.CFDictionaryRef
var _cVOpenGLBufferPoolGetAttributesErr error

// TryCVOpenGLBufferPoolGetAttributes is like [CVOpenGLBufferPoolGetAttributes] but returns an error
// instead of panicking if CVOpenGLBufferPoolGetAttributes is unavailable at run time.
func TryCVOpenGLBufferPoolGetAttributes(pool CVOpenGLBufferPoolRef) (corefoundation.CFDictionaryRef, error) {
	if _cVOpenGLBufferPoolGetAttributes == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CVOpenGLBufferPoolGetAttributes", "10.4", _cVOpenGLBufferPoolGetAttributesErr)
	}
	return _cVOpenGLBufferPoolGetAttributes(pool), nil
}

// CVOpenGLBufferPoolGetAttributes returns the pool attributes dictionary for an Open GL buffer pool.
//
// It panics if CVOpenGLBufferPoolGetAttributes is unavailable at run time;
// use [TryCVOpenGLBufferPoolGetAttributes] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLBufferPoolGetAttributes(_:)
func CVOpenGLBufferPoolGetAttributes(pool CVOpenGLBufferPoolRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCVOpenGLBufferPoolGetAttributes(pool)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLBufferPoolGetOpenGLBufferAttributes func(pool CVOpenGLBufferPoolRef) corefoundation.CFDictionaryRef
var _cVOpenGLBufferPoolGetOpenGLBufferAttributesErr error

// TryCVOpenGLBufferPoolGetOpenGLBufferAttributes is like [CVOpenGLBufferPoolGetOpenGLBufferAttributes] but returns an error
// instead of panicking if CVOpenGLBufferPoolGetOpenGLBufferAttributes is unavailable at run time.
func TryCVOpenGLBufferPoolGetOpenGLBufferAttributes(pool CVOpenGLBufferPoolRef) (corefoundation.CFDictionaryRef, error) {
	if _cVOpenGLBufferPoolGetOpenGLBufferAttributes == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CVOpenGLBufferPoolGetOpenGLBufferAttributes", "10.4", _cVOpenGLBufferPoolGetOpenGLBufferAttributesErr)
	}
	return _cVOpenGLBufferPoolGetOpenGLBufferAttributes(pool), nil
}

// CVOpenGLBufferPoolGetOpenGLBufferAttributes returns the attributes of OpenGL buffers that will be created from a buffer pool.
//
// It panics if CVOpenGLBufferPoolGetOpenGLBufferAttributes is unavailable at run time;
// use [TryCVOpenGLBufferPoolGetOpenGLBufferAttributes] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLBufferPoolGetOpenGLBufferAttributes(_:)
func CVOpenGLBufferPoolGetOpenGLBufferAttributes(pool CVOpenGLBufferPoolRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCVOpenGLBufferPoolGetOpenGLBufferAttributes(pool)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLBufferPoolGetTypeIDSymbol uintptr
var _cVOpenGLBufferPoolGetTypeIDErr error

// TryCVOpenGLBufferPoolGetTypeID is like [CVOpenGLBufferPoolGetTypeID] but returns an error
// instead of panicking if CVOpenGLBufferPoolGetTypeID is unavailable at run time.
func TryCVOpenGLBufferPoolGetTypeID() (uint, error) {
	if _cVOpenGLBufferPoolGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CVOpenGLBufferPoolGetTypeID", "10.4", _cVOpenGLBufferPoolGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cVOpenGLBufferPoolGetTypeIDSymbol)
	return uint(_r1), nil
}

// CVOpenGLBufferPoolGetTypeID obtains the Core Foundation ID for the OpenGL buffer pool type.
//
// It panics if CVOpenGLBufferPoolGetTypeID is unavailable at run time;
// use [TryCVOpenGLBufferPoolGetTypeID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLBufferPoolGetTypeID()
func CVOpenGLBufferPoolGetTypeID() uint {
	result, callErr := TryCVOpenGLBufferPoolGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLBufferPoolRelease func(openGLBufferPool CVOpenGLBufferPoolRef)
var _cVOpenGLBufferPoolReleaseErr error

// TryCVOpenGLBufferPoolRelease is like [CVOpenGLBufferPoolRelease] but returns an error
// instead of panicking if CVOpenGLBufferPoolRelease is unavailable at run time.
func TryCVOpenGLBufferPoolRelease(openGLBufferPool CVOpenGLBufferPoolRef) error {
	if _cVOpenGLBufferPoolRelease == nil {
		return symbolCallError("CVOpenGLBufferPoolRelease", "10.4", _cVOpenGLBufferPoolReleaseErr)
	}
	_cVOpenGLBufferPoolRelease(openGLBufferPool)
	return nil
}

// CVOpenGLBufferPoolRelease releases an OpenGL buffer pool.
//
// It panics if CVOpenGLBufferPoolRelease is unavailable at run time;
// use [TryCVOpenGLBufferPoolRelease] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLBufferPoolRelease
func CVOpenGLBufferPoolRelease(openGLBufferPool CVOpenGLBufferPoolRef) {
	if callErr := TryCVOpenGLBufferPoolRelease(openGLBufferPool); callErr != nil {
		panic(callErr)
	}
}

var _cVOpenGLBufferPoolRetain func(openGLBufferPool CVOpenGLBufferPoolRef) CVOpenGLBufferPoolRef
var _cVOpenGLBufferPoolRetainErr error

// TryCVOpenGLBufferPoolRetain is like [CVOpenGLBufferPoolRetain] but returns an error
// instead of panicking if CVOpenGLBufferPoolRetain is unavailable at run time.
func TryCVOpenGLBufferPoolRetain(openGLBufferPool CVOpenGLBufferPoolRef) (CVOpenGLBufferPoolRef, error) {
	if _cVOpenGLBufferPoolRetain == nil {
		return *new(CVOpenGLBufferPoolRef), symbolCallError("CVOpenGLBufferPoolRetain", "10.4", _cVOpenGLBufferPoolRetainErr)
	}
	return _cVOpenGLBufferPoolRetain(openGLBufferPool), nil
}

// CVOpenGLBufferPoolRetain retains an OpenGL buffer pool.
//
// It panics if CVOpenGLBufferPoolRetain is unavailable at run time;
// use [TryCVOpenGLBufferPoolRetain] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLBufferPoolRetain
func CVOpenGLBufferPoolRetain(openGLBufferPool CVOpenGLBufferPoolRef) CVOpenGLBufferPoolRef {
	result, callErr := TryCVOpenGLBufferPoolRetain(openGLBufferPool)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLBufferReleaseSymbol uintptr
var _cVOpenGLBufferReleaseErr error

// TryCVOpenGLBufferRelease is like [CVOpenGLBufferRelease] but returns an error
// instead of panicking if CVOpenGLBufferRelease is unavailable at run time.
func TryCVOpenGLBufferRelease(buffer CVOpenGLBufferRef) error {
	if _cVOpenGLBufferReleaseSymbol == 0 {
		return symbolCallError("CVOpenGLBufferRelease", "10.4", _cVOpenGLBufferReleaseErr)
	}
	appleffi.Call1(_cVOpenGLBufferReleaseSymbol, uintptr(buffer))
	return nil
}

// CVOpenGLBufferRelease releases a Core Video OpenGL buffer.
//
// It panics if CVOpenGLBufferRelease is unavailable at run time;
// use [TryCVOpenGLBufferRelease] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLBufferRelease
func CVOpenGLBufferRelease(buffer CVOpenGLBufferRef) {
	if callErr := TryCVOpenGLBufferRelease(buffer); callErr != nil {
		panic(callErr)
	}
}

var _cVOpenGLBufferRetainSymbol uintptr
var _cVOpenGLBufferRetainErr error

// TryCVOpenGLBufferRetain is like [CVOpenGLBufferRetain] but returns an error
// instead of panicking if CVOpenGLBufferRetain is unavailable at run time.
func TryCVOpenGLBufferRetain(buffer CVOpenGLBufferRef) (CVOpenGLBufferRef, error) {
	if _cVOpenGLBufferRetainSymbol == 0 {
		return *new(CVOpenGLBufferRef), symbolCallError("CVOpenGLBufferRetain", "10.4", _cVOpenGLBufferRetainErr)
	}
	_r1 := appleffi.Call1(_cVOpenGLBufferRetainSymbol, uintptr(buffer))
	return CVOpenGLBufferRef(_r1), nil
}

// CVOpenGLBufferRetain retains a Core Video OpenGL buffer.
//
// It panics if CVOpenGLBufferRetain is unavailable at run time;
// use [TryCVOpenGLBufferRetain] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLBufferRetain
func CVOpenGLBufferRetain(buffer CVOpenGLBufferRef) CVOpenGLBufferRef {
	result, callErr := TryCVOpenGLBufferRetain(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLTextureCacheCreateSymbol uintptr
var _cVOpenGLTextureCacheCreateErr error

// TryCVOpenGLTextureCacheCreate is like [CVOpenGLTextureCacheCreate] but returns an error
// instead of panicking if CVOpenGLTextureCacheCreate is unavailable at run time.
func TryCVOpenGLTextureCacheCreate(allocator corefoundation.CFAllocatorRef, cacheAttributes corefoundation.CFDictionaryRef, cglContext unsafe.Pointer, cglPixelFormat unsafe.Pointer, textureAttributes corefoundation.CFDictionaryRef, cacheOut *CVOpenGLTextureCacheRef) (CVReturn, error) {
	if _cVOpenGLTextureCacheCreateSymbol == 0 {
		return *new(CVReturn), symbolCallError("CVOpenGLTextureCacheCreate", "10.4", _cVOpenGLTextureCacheCreateErr)
	}
	_r1 := appleffi.Call6(_cVOpenGLTextureCacheCreateSymbol, uintptr(allocator), uintptr(cacheAttributes), uintptr(cglContext), uintptr(cglPixelFormat), uintptr(textureAttributes), uintptr(unsafe.Pointer(cacheOut)))
	return CVReturn(_r1), nil
}

// CVOpenGLTextureCacheCreate creates a new texture cache.
//
// It panics if CVOpenGLTextureCacheCreate is unavailable at run time;
// use [TryCVOpenGLTextureCacheCreate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLTextureCacheCreate(_:_:_:_:_:_:)
func CVOpenGLTextureCacheCreate(allocator corefoundation.CFAllocatorRef, cacheAttributes corefoundation.CFDictionaryRef, cglContext unsafe.Pointer, cglPixelFormat unsafe.Pointer, textureAttributes corefoundation.CFDictionaryRef, cacheOut *CVOpenGLTextureCacheRef) CVReturn {
	result, callErr := TryCVOpenGLTextureCacheCreate(allocator, cacheAttributes, cglContext, cglPixelFormat, textureAttributes, cacheOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLTextureCacheCreateTextureFromImage func(allocator corefoundation.CFAllocatorRef, textureCache CVOpenGLTextureCacheRef, sourceImage CVImageBufferRef, attributes corefoundation.CFDictionaryRef, textureOut *CVOpenGLTextureRef) CVReturn
var _cVOpenGLTextureCacheCreateTextureFromImageErr error

// TryCVOpenGLTextureCacheCreateTextureFromImage is like [CVOpenGLTextureCacheCreateTextureFromImage] but returns an error
// instead of panicking if CVOpenGLTextureCacheCreateTextureFromImage is unavailable at run time.
func TryCVOpenGLTextureCacheCreateTextureFromImage(allocator corefoundation.CFAllocatorRef, textureCache CVOpenGLTextureCacheRef, sourceImage CVImageBufferRef, attributes corefoundation.CFDictionaryRef, textureOut *CVOpenGLTextureRef) (CVReturn, error) {
	if _cVOpenGLTextureCacheCreateTextureFromImage == nil {
		return *new(CVReturn), symbolCallError("CVOpenGLTextureCacheCreateTextureFromImage", "10.4", _cVOpenGLTextureCacheCreateTextureFromImageErr)
	}
	return _cVOpenGLTextureCacheCreateTextureFromImage(allocator, textureCache, sourceImage, attributes, textureOut), nil
}

// CVOpenGLTextureCacheCreateTextureFromImage creates a CVOpenGLTexture object from an existing CVImageBuffer.
//
// It panics if CVOpenGLTextureCacheCreateTextureFromImage is unavailable at run time;
// use [TryCVOpenGLTextureCacheCreateTextureFromImage] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLTextureCacheCreateTextureFromImage(_:_:_:_:_:)
func CVOpenGLTextureCacheCreateTextureFromImage(allocator corefoundation.CFAllocatorRef, textureCache CVOpenGLTextureCacheRef, sourceImage CVImageBufferRef, attributes corefoundation.CFDictionaryRef, textureOut *CVOpenGLTextureRef) CVReturn {
	result, callErr := TryCVOpenGLTextureCacheCreateTextureFromImage(allocator, textureCache, sourceImage, attributes, textureOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLTextureCacheFlush func(textureCache CVOpenGLTextureCacheRef, options CVOptionFlags)
var _cVOpenGLTextureCacheFlushErr error

// TryCVOpenGLTextureCacheFlush is like [CVOpenGLTextureCacheFlush] but returns an error
// instead of panicking if CVOpenGLTextureCacheFlush is unavailable at run time.
func TryCVOpenGLTextureCacheFlush(textureCache CVOpenGLTextureCacheRef, options CVOptionFlags) error {
	if _cVOpenGLTextureCacheFlush == nil {
		return symbolCallError("CVOpenGLTextureCacheFlush", "10.4", _cVOpenGLTextureCacheFlushErr)
	}
	_cVOpenGLTextureCacheFlush(textureCache, options)
	return nil
}

// CVOpenGLTextureCacheFlush performs internal housekeeping/recycling operations on the cache.
//
// It panics if CVOpenGLTextureCacheFlush is unavailable at run time;
// use [TryCVOpenGLTextureCacheFlush] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLTextureCacheFlush(_:_:)
func CVOpenGLTextureCacheFlush(textureCache CVOpenGLTextureCacheRef, options CVOptionFlags) {
	if callErr := TryCVOpenGLTextureCacheFlush(textureCache, options); callErr != nil {
		panic(callErr)
	}
}

var _cVOpenGLTextureCacheGetTypeIDSymbol uintptr
var _cVOpenGLTextureCacheGetTypeIDErr error

// TryCVOpenGLTextureCacheGetTypeID is like [CVOpenGLTextureCacheGetTypeID] but returns an error
// instead of panicking if CVOpenGLTextureCacheGetTypeID is unavailable at run time.
func TryCVOpenGLTextureCacheGetTypeID() (uint, error) {
	if _cVOpenGLTextureCacheGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CVOpenGLTextureCacheGetTypeID", "10.4", _cVOpenGLTextureCacheGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cVOpenGLTextureCacheGetTypeIDSymbol)
	return uint(_r1), nil
}

// CVOpenGLTextureCacheGetTypeID returns the Core Foundation type identifier for a the texture cache.
//
// It panics if CVOpenGLTextureCacheGetTypeID is unavailable at run time;
// use [TryCVOpenGLTextureCacheGetTypeID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLTextureCacheGetTypeID()
func CVOpenGLTextureCacheGetTypeID() uint {
	result, callErr := TryCVOpenGLTextureCacheGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLTextureCacheRelease func(textureCache CVOpenGLTextureCacheRef)
var _cVOpenGLTextureCacheReleaseErr error

// TryCVOpenGLTextureCacheRelease is like [CVOpenGLTextureCacheRelease] but returns an error
// instead of panicking if CVOpenGLTextureCacheRelease is unavailable at run time.
func TryCVOpenGLTextureCacheRelease(textureCache CVOpenGLTextureCacheRef) error {
	if _cVOpenGLTextureCacheRelease == nil {
		return symbolCallError("CVOpenGLTextureCacheRelease", "10.4", _cVOpenGLTextureCacheReleaseErr)
	}
	_cVOpenGLTextureCacheRelease(textureCache)
	return nil
}

// CVOpenGLTextureCacheRelease releases a texture cache object.
//
// It panics if CVOpenGLTextureCacheRelease is unavailable at run time;
// use [TryCVOpenGLTextureCacheRelease] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLTextureCacheRelease
func CVOpenGLTextureCacheRelease(textureCache CVOpenGLTextureCacheRef) {
	if callErr := TryCVOpenGLTextureCacheRelease(textureCache); callErr != nil {
		panic(callErr)
	}
}

var _cVOpenGLTextureCacheRetain func(textureCache CVOpenGLTextureCacheRef) CVOpenGLTextureCacheRef
var _cVOpenGLTextureCacheRetainErr error

// TryCVOpenGLTextureCacheRetain is like [CVOpenGLTextureCacheRetain] but returns an error
// instead of panicking if CVOpenGLTextureCacheRetain is unavailable at run time.
func TryCVOpenGLTextureCacheRetain(textureCache CVOpenGLTextureCacheRef) (CVOpenGLTextureCacheRef, error) {
	if _cVOpenGLTextureCacheRetain == nil {
		return *new(CVOpenGLTextureCacheRef), symbolCallError("CVOpenGLTextureCacheRetain", "10.4", _cVOpenGLTextureCacheRetainErr)
	}
	return _cVOpenGLTextureCacheRetain(textureCache), nil
}

// CVOpenGLTextureCacheRetain retains a texture cache object.
//
// It panics if CVOpenGLTextureCacheRetain is unavailable at run time;
// use [TryCVOpenGLTextureCacheRetain] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLTextureCacheRetain
func CVOpenGLTextureCacheRetain(textureCache CVOpenGLTextureCacheRef) CVOpenGLTextureCacheRef {
	result, callErr := TryCVOpenGLTextureCacheRetain(textureCache)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLTextureGetCleanTexCoordsSymbol uintptr
var _cVOpenGLTextureGetCleanTexCoordsErr error

// TryCVOpenGLTextureGetCleanTexCoords is like [CVOpenGLTextureGetCleanTexCoords] but returns an error
// instead of panicking if CVOpenGLTextureGetCleanTexCoords is unavailable at run time.
func TryCVOpenGLTextureGetCleanTexCoords(image CVOpenGLTextureRef, lowerLeft float32, lowerRight float32, upperRight float32, upperLeft float32) error {
	if _cVOpenGLTextureGetCleanTexCoordsSymbol == 0 {
		return symbolCallError("CVOpenGLTextureGetCleanTexCoords", "10.4", _cVOpenGLTextureGetCleanTexCoordsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(image)
	_args[1] = uintptr(math.Float32bits(lowerLeft))
	_args[2] = uintptr(math.Float32bits(lowerRight))
	_args[3] = uintptr(math.Float32bits(upperRight))
	_args[4] = uintptr(math.Float32bits(upperLeft))
	appleffi.Call(_cVOpenGLTextureGetCleanTexCoordsSymbol, 5, &_args, 0x1e)
	return nil
}

// CVOpenGLTextureGetCleanTexCoords returns the texture coordinates for the part of the image that should be displayed.
//
// It panics if CVOpenGLTextureGetCleanTexCoords is unavailable at run time;
// use [TryCVOpenGLTextureGetCleanTexCoords] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLTextureGetCleanTexCoords(_:_:_:_:_:)
func CVOpenGLTextureGetCleanTexCoords(image CVOpenGLTextureRef, lowerLeft float32, lowerRight float32, upperRight float32, upperLeft float32) {
	if callErr := TryCVOpenGLTextureGetCleanTexCoords(image, lowerLeft, lowerRight, upperRight, upperLeft); callErr != nil {
		panic(callErr)
	}
}

var _cVOpenGLTextureGetNameSymbol uintptr
var _cVOpenGLTextureGetNameErr error

// TryCVOpenGLTextureGetName is like [CVOpenGLTextureGetName] but returns an error
// instead of panicking if CVOpenGLTextureGetName is unavailable at run time.
func TryCVOpenGLTextureGetName(image CVOpenGLTextureRef) (uint32, error) {
	if _cVOpenGLTextureGetNameSymbol == 0 {
		return 0, symbolCallError("CVOpenGLTextureGetName", "10.4", _cVOpenGLTextureGetNameErr)
	}
	_r1 := appleffi.Call1(_cVOpenGLTextureGetNameSymbol, uintptr(image))
	return uint32(_r1), nil
}

// CVOpenGLTextureGetName returns the texture target name of a CoreVideo OpenGL texture.
//
// It panics if CVOpenGLTextureGetName is unavailable at run time;
// use [TryCVOpenGLTextureGetName] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLTextureGetName(_:)
func CVOpenGLTextureGetName(image CVOpenGLTextureRef) uint32 {
	result, callErr := TryCVOpenGLTextureGetName(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLTextureGetTargetSymbol uintptr
var _cVOpenGLTextureGetTargetErr error

// TryCVOpenGLTextureGetTarget is like [CVOpenGLTextureGetTarget] but returns an error
// instead of panicking if CVOpenGLTextureGetTarget is unavailable at run time.
func TryCVOpenGLTextureGetTarget(image CVOpenGLTextureRef) (uint32, error) {
	if _cVOpenGLTextureGetTargetSymbol == 0 {
		return 0, symbolCallError("CVOpenGLTextureGetTarget", "10.4", _cVOpenGLTextureGetTargetErr)
	}
	_r1 := appleffi.Call1(_cVOpenGLTextureGetTargetSymbol, uintptr(image))
	return uint32(_r1), nil
}

// CVOpenGLTextureGetTarget returns the texture target (for example, `GL_TEXTURE_2D`) of an OpenGL texture.
//
// It panics if CVOpenGLTextureGetTarget is unavailable at run time;
// use [TryCVOpenGLTextureGetTarget] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLTextureGetTarget(_:)
func CVOpenGLTextureGetTarget(image CVOpenGLTextureRef) uint32 {
	result, callErr := TryCVOpenGLTextureGetTarget(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLTextureGetTypeIDSymbol uintptr
var _cVOpenGLTextureGetTypeIDErr error

// TryCVOpenGLTextureGetTypeID is like [CVOpenGLTextureGetTypeID] but returns an error
// instead of panicking if CVOpenGLTextureGetTypeID is unavailable at run time.
func TryCVOpenGLTextureGetTypeID() (uint, error) {
	if _cVOpenGLTextureGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CVOpenGLTextureGetTypeID", "10.4", _cVOpenGLTextureGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cVOpenGLTextureGetTypeIDSymbol)
	return uint(_r1), nil
}

// CVOpenGLTextureGetTypeID obtains the Core Foundation ID for the Core Video OpenGL texture type.
//
// It panics if CVOpenGLTextureGetTypeID is unavailable at run time;
// use [TryCVOpenGLTextureGetTypeID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLTextureGetTypeID()
func CVOpenGLTextureGetTypeID() uint {
	result, callErr := TryCVOpenGLTextureGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLTextureIsFlippedSymbol uintptr
var _cVOpenGLTextureIsFlippedErr error

// TryCVOpenGLTextureIsFlipped is like [CVOpenGLTextureIsFlipped] but returns an error
// instead of panicking if CVOpenGLTextureIsFlipped is unavailable at run time.
func TryCVOpenGLTextureIsFlipped(image CVOpenGLTextureRef) (bool, error) {
	if _cVOpenGLTextureIsFlippedSymbol == 0 {
		return false, symbolCallError("CVOpenGLTextureIsFlipped", "10.4", _cVOpenGLTextureIsFlippedErr)
	}
	_r1 := appleffi.Call1(_cVOpenGLTextureIsFlippedSymbol, uintptr(image))
	return byte(_r1) != 0, nil
}

// CVOpenGLTextureIsFlipped determines whether an OpenGL texture is flipped vertically.
//
// It panics if CVOpenGLTextureIsFlipped is unavailable at run time;
// use [TryCVOpenGLTextureIsFlipped] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14. OpenGL/OpenGLES is no longer supported. Use Metal APIs instead. (Define COREVIDEO_SILENCE_GL_DEPRECATION to silence these warnings)
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLTextureIsFlipped(_:)
func CVOpenGLTextureIsFlipped(image CVOpenGLTextureRef) bool {
	result, callErr := TryCVOpenGLTextureIsFlipped(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVOpenGLTextureReleaseSymbol uintptr
var _cVOpenGLTextureReleaseErr error

// TryCVOpenGLTextureRelease is like [CVOpenGLTextureRelease] but returns an error
// instead of panicking if CVOpenGLTextureRelease is unavailable at run time.
func TryCVOpenGLTextureRelease(texture CVOpenGLTextureRef) error {
	if _cVOpenGLTextureReleaseSymbol == 0 {
		return symbolCallError("CVOpenGLTextureRelease", "10.4", _cVOpenGLTextureReleaseErr)
	}
	appleffi.Call1(_cVOpenGLTextureReleaseSymbol, uintptr(texture))
	return nil
}

// CVOpenGLTextureRelease releases a Core Video OpenGL texture.
//
// It panics if CVOpenGLTextureRelease is unavailable at run time;
// use [TryCVOpenGLTextureRelease] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLTextureRelease
func CVOpenGLTextureRelease(texture CVOpenGLTextureRef) {
	if callErr := TryCVOpenGLTextureRelease(texture); callErr != nil {
		panic(callErr)
	}
}

var _cVOpenGLTextureRetainSymbol uintptr
var _cVOpenGLTextureRetainErr error

// TryCVOpenGLTextureRetain is like [CVOpenGLTextureRetain] but returns an error
// instead of panicking if CVOpenGLTextureRetain is unavailable at run time.
func TryCVOpenGLTextureRetain(texture CVOpenGLTextureRef) (CVOpenGLTextureRef, error) {
	if _cVOpenGLTextureRetainSymbol == 0 {
		return *new(CVOpenGLTextureRef), symbolCallError("CVOpenGLTextureRetain", "10.4", _cVOpenGLTextureRetainErr)
	}
	_r1 := appleffi.Call1(_cVOpenGLTextureRetainSymbol, uintptr(texture))
	return CVOpenGLTextureRef(_r1), nil
}

// CVOpenGLTextureRetain retains a Core Video OpenGL texture.
//
// It panics if CVOpenGLTextureRetain is unavailable at run time;
// use [TryCVOpenGLTextureRetain] to get an error instead.
//
// Introduced in macOS 10.4.
//
// Deprecated: Deprecated since macOS 10.14.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVOpenGLTextureRetain
func CVOpenGLTextureRetain(texture CVOpenGLTextureRef) CVOpenGLTextureRef {
	result, callErr := TryCVOpenGLTextureRetain(texture)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferCopyCreationAttributesSymbol uintptr
var _cVPixelBufferCopyCreationAttributesErr error

// TryCVPixelBufferCopyCreationAttributes is like [CVPixelBufferCopyCreationAttributes] but returns an error
// instead of panicking if CVPixelBufferCopyCreationAttributes is unavailable at run time.
func TryCVPixelBufferCopyCreationAttributes(pixelBuffer CVPixelBufferRef) (corefoundation.CFDictionaryRef, error) {
	if _cVPixelBufferCopyCreationAttributesSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CVPixelBufferCopyCreationAttributes", "12.0", _cVPixelBufferCopyCreationAttributesErr)
	}
	_r1 := appleffi.Call1(_cVPixelBufferCopyCreationAttributesSymbol, uintptr(pixelBuffer))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// CVPixelBufferCopyCreationAttributes.
//
// It panics if CVPixelBufferCopyCreationAttributes is unavailable at run time;
// use [TryCVPixelBufferCopyCreationAttributes] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferCopyCreationAttributes(_:)
func CVPixelBufferCopyCreationAttributes(pixelBuffer CVPixelBufferRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCVPixelBufferCopyCreationAttributes(pixelBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferCreateSymbol uintptr
var _cVPixelBufferCreateErr error

// TryCVPixelBufferCreate is like [CVPixelBufferCreate] but returns an error
// instead of panicking if CVPixelBufferCreate is unavailable at run time.
func TryCVPixelBufferCreate(allocator corefoundation.CFAllocatorRef, width uintptr, height uintptr, pixelFormatType uint32, pixelBufferAttributes corefoundation.CFDictionaryRef, pixelBufferOut *CVPixelBufferRef) (CVReturn, error) {
	if _cVPixelBufferCreateSymbol == 0 {
		return *new(CVReturn), symbolCallError("CVPixelBufferCreate", "10.4", _cVPixelBufferCreateErr)
	}
	_r1 := appleffi.Call6(_cVPixelBufferCreateSymbol, uintptr(allocator), width, height, uintptr(pixelFormatType), uintptr(pixelBufferAttributes), uintptr(unsafe.Pointer(pixelBufferOut)))
	return CVReturn(_r1), nil
}

// CVPixelBufferCreate creates a single pixel buffer for a given size and pixel format.
//
// It panics if CVPixelBufferCreate is unavailable at run time;
// use [TryCVPixelBufferCreate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferCreate(_:_:_:_:_:_:)
func CVPixelBufferCreate(allocator corefoundation.CFAllocatorRef, width uintptr, height uintptr, pixelFormatType uint32, pixelBufferAttributes corefoundation.CFDictionaryRef, pixelBufferOut *CVPixelBufferRef) CVReturn {
	result, callErr := TryCVPixelBufferCreate(allocator, width, height, pixelFormatType, pixelBufferAttributes, pixelBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferCreateResolvedAttributesDictionarySymbol uintptr
var _cVPixelBufferCreateResolvedAttributesDictionaryErr error

// TryCVPixelBufferCreateResolvedAttributesDictionary is like [CVPixelBufferCreateResolvedAttributesDictionary] but returns an error
// instead of panicking if CVPixelBufferCreateResolvedAttributesDictionary is unavailable at run time.
func TryCVPixelBufferCreateResolvedAttributesDictionary(allocator corefoundation.CFAllocatorRef, attributes corefoundation.CFArrayRef, resolvedDictionaryOut *corefoundation.CFDictionaryRef) (CVReturn, error) {
	if _cVPixelBufferCreateResolvedAttributesDictionarySymbol == 0 {
		return *new(CVReturn), symbolCallError("CVPixelBufferCreateResolvedAttributesDictionary", "10.4", _cVPixelBufferCreateResolvedAttributesDictionaryErr)
	}
	_r1 := appleffi.Call3(_cVPixelBufferCreateResolvedAttributesDictionarySymbol, uintptr(allocator), uintptr(attributes), uintptr(unsafe.Pointer(resolvedDictionaryOut)))
	return CVReturn(_r1), nil
}

// CVPixelBufferCreateResolvedAttributesDictionary resolves an array of [CFDictionary] objects describing various pixel buffer attributes into a single dictionary.
//
// It panics if CVPixelBufferCreateResolvedAttributesDictionary is unavailable at run time;
// use [TryCVPixelBufferCreateResolvedAttributesDictionary] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferCreateResolvedAttributesDictionary(_:_:_:)
func CVPixelBufferCreateResolvedAttributesDictionary(allocator corefoundation.CFAllocatorRef, attributes corefoundation.CFArrayRef, resolvedDictionaryOut *corefoundation.CFDictionaryRef) CVReturn {
	result, callErr := TryCVPixelBufferCreateResolvedAttributesDictionary(allocator, attributes, resolvedDictionaryOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferCreateWithBytes func(allocator corefoundation.CFAllocatorRef, width uintptr, height uintptr, pixelFormatType uint32, baseAddress unsafe.Pointer, bytesPerRow uintptr, releaseCallback CVPixelBufferReleaseBytesCallback, releaseRefCon unsafe.Pointer, pixelBufferAttributes corefoundation.CFDictionaryRef, pixelBufferOut *CVPixelBufferRef) CVReturn
var _cVPixelBufferCreateWithBytesErr error

// TryCVPixelBufferCreateWithBytes is like [CVPixelBufferCreateWithBytes] but returns an error
// instead of panicking if CVPixelBufferCreateWithBytes is unavailable at run time.
func TryCVPixelBufferCreateWithBytes(allocator corefoundation.CFAllocatorRef, width uintptr, height uintptr, pixelFormatType uint32, baseAddress unsafe.Pointer, bytesPerRow uintptr, releaseCallback CVPixelBufferReleaseBytesCallback, releaseRefCon unsafe.Pointer, pixelBufferAttributes corefoundation.CFDictionaryRef, pixelBufferOut *CVPixelBufferRef) (CVReturn, error) {
	if _cVPixelBufferCreateWithBytes == nil {
		return *new(CVReturn), symbolCallError("CVPixelBufferCreateWithBytes", "10.4", _cVPixelBufferCreateWithBytesErr)
	}
	return _cVPixelBufferCreateWithBytes(allocator, width, height, pixelFormatType, baseAddress, bytesPerRow, releaseCallback, releaseRefCon, pixelBufferAttributes, pixelBufferOut), nil
}

// CVPixelBufferCreateWithBytes creates a pixel buffer for a given size and pixel format containing data specified by a memory location.
//
// It panics if CVPixelBufferCreateWithBytes is unavailable at run time;
// use [TryCVPixelBufferCreateWithBytes] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferCreateWithBytes(_:_:_:_:_:_:_:_:_:_:)
func CVPixelBufferCreateWithBytes(allocator corefoundation.CFAllocatorRef, width uintptr, height uintptr, pixelFormatType uint32, baseAddress unsafe.Pointer, bytesPerRow uintptr, releaseCallback CVPixelBufferReleaseBytesCallback, releaseRefCon unsafe.Pointer, pixelBufferAttributes corefoundation.CFDictionaryRef, pixelBufferOut *CVPixelBufferRef) CVReturn {
	result, callErr := TryCVPixelBufferCreateWithBytes(allocator, width, height, pixelFormatType, baseAddress, bytesPerRow, releaseCallback, releaseRefCon, pixelBufferAttributes, pixelBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferCreateWithIOSurfaceSymbol uintptr
var _cVPixelBufferCreateWithIOSurfaceErr error

// TryCVPixelBufferCreateWithIOSurface is like [CVPixelBufferCreateWithIOSurface] but returns an error
// instead of panicking if CVPixelBufferCreateWithIOSurface is unavailable at run time.
func TryCVPixelBufferCreateWithIOSurface(allocator corefoundation.CFAllocatorRef, surface unsafe.Pointer, pixelBufferAttributes corefoundation.CFDictionaryRef, pixelBufferOut *CVPixelBufferRef) (CVReturn, error) {
	if _cVPixelBufferCreateWithIOSurfaceSymbol == 0 {
		return *new(CVReturn), symbolCallError("CVPixelBufferCreateWithIOSurface", "10.6", _cVPixelBufferCreateWithIOSurfaceErr)
	}
	_r1 := appleffi.Call4(_cVPixelBufferCreateWithIOSurfaceSymbol, uintptr(allocator), uintptr(surface), uintptr(pixelBufferAttributes), uintptr(unsafe.Pointer(pixelBufferOut)))
	return CVReturn(_r1), nil
}

// CVPixelBufferCreateWithIOSurface creates a single pixel buffer for the IO surface that you specify.
//
// It panics if CVPixelBufferCreateWithIOSurface is unavailable at run time;
// use [TryCVPixelBufferCreateWithIOSurface] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferCreateWithIOSurface(_:_:_:_:)
func CVPixelBufferCreateWithIOSurface(allocator corefoundation.CFAllocatorRef, surface unsafe.Pointer, pixelBufferAttributes corefoundation.CFDictionaryRef, pixelBufferOut *CVPixelBufferRef) CVReturn {
	result, callErr := TryCVPixelBufferCreateWithIOSurface(allocator, surface, pixelBufferAttributes, pixelBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferCreateWithPlanarBytes func(allocator corefoundation.CFAllocatorRef, width uintptr, height uintptr, pixelFormatType uint32, dataPtr unsafe.Pointer, dataSize uintptr, numberOfPlanes uintptr, planeBaseAddress unsafe.Pointer, planeWidth *uintptr, planeHeight *uintptr, planeBytesPerRow *uintptr, releaseCallback CVPixelBufferReleasePlanarBytesCallback, releaseRefCon unsafe.Pointer, pixelBufferAttributes corefoundation.CFDictionaryRef, pixelBufferOut *CVPixelBufferRef) CVReturn
var _cVPixelBufferCreateWithPlanarBytesErr error

// TryCVPixelBufferCreateWithPlanarBytes is like [CVPixelBufferCreateWithPlanarBytes] but returns an error
// instead of panicking if CVPixelBufferCreateWithPlanarBytes is unavailable at run time.
func TryCVPixelBufferCreateWithPlanarBytes(allocator corefoundation.CFAllocatorRef, width uintptr, height uintptr, pixelFormatType uint32, dataPtr unsafe.Pointer, dataSize uintptr, numberOfPlanes uintptr, planeBaseAddress unsafe.Pointer, planeWidth *uintptr, planeHeight *uintptr, planeBytesPerRow *uintptr, releaseCallback CVPixelBufferReleasePlanarBytesCallback, releaseRefCon unsafe.Pointer, pixelBufferAttributes corefoundation.CFDictionaryRef, pixelBufferOut *CVPixelBufferRef) (CVReturn, error) {
	if _cVPixelBufferCreateWithPlanarBytes == nil {
		return *new(CVReturn), symbolCallError("CVPixelBufferCreateWithPlanarBytes", "10.4", _cVPixelBufferCreateWithPlanarBytesErr)
	}
	return _cVPixelBufferCreateWithPlanarBytes(allocator, width, height, pixelFormatType, dataPtr, dataSize, numberOfPlanes, planeBaseAddress, planeWidth, planeHeight, planeBytesPerRow, releaseCallback, releaseRefCon, pixelBufferAttributes, pixelBufferOut), nil
}

// CVPixelBufferCreateWithPlanarBytes creates a single pixel buffer in planar format for a given size and pixel format containing data specified by a memory location.
//
// It panics if CVPixelBufferCreateWithPlanarBytes is unavailable at run time;
// use [TryCVPixelBufferCreateWithPlanarBytes] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferCreateWithPlanarBytes(_:_:_:_:_:_:_:_:_:_:_:_:_:_:_:)
func CVPixelBufferCreateWithPlanarBytes(allocator corefoundation.CFAllocatorRef, width uintptr, height uintptr, pixelFormatType uint32, dataPtr unsafe.Pointer, dataSize uintptr, numberOfPlanes uintptr, planeBaseAddress unsafe.Pointer, planeWidth *uintptr, planeHeight *uintptr, planeBytesPerRow *uintptr, releaseCallback CVPixelBufferReleasePlanarBytesCallback, releaseRefCon unsafe.Pointer, pixelBufferAttributes corefoundation.CFDictionaryRef, pixelBufferOut *CVPixelBufferRef) CVReturn {
	result, callErr := TryCVPixelBufferCreateWithPlanarBytes(allocator, width, height, pixelFormatType, dataPtr, dataSize, numberOfPlanes, planeBaseAddress, planeWidth, planeHeight, planeBytesPerRow, releaseCallback, releaseRefCon, pixelBufferAttributes, pixelBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferFillExtendedPixelsSymbol uintptr
var _cVPixelBufferFillExtendedPixelsErr error

// TryCVPixelBufferFillExtendedPixels is like [CVPixelBufferFillExtendedPixels] but returns an error
// instead of panicking if CVPixelBufferFillExtendedPixels is unavailable at run time.
func TryCVPixelBufferFillExtendedPixels(pixelBuffer CVPixelBufferRef) (CVReturn, error) {
	if _cVPixelBufferFillExtendedPixelsSymbol == 0 {
		return *new(CVReturn), symbolCallError("CVPixelBufferFillExtendedPixels", "10.4", _cVPixelBufferFillExtendedPixelsErr)
	}
	_r1 := appleffi.Call1(_cVPixelBufferFillExtendedPixelsSymbol, uintptr(pixelBuffer))
	return CVReturn(_r1), nil
}

// CVPixelBufferFillExtendedPixels fills the extended pixels of the pixel buffer.
//
// It panics if CVPixelBufferFillExtendedPixels is unavailable at run time;
// use [TryCVPixelBufferFillExtendedPixels] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferFillExtendedPixels(_:)
func CVPixelBufferFillExtendedPixels(pixelBuffer CVPixelBufferRef) CVReturn {
	result, callErr := TryCVPixelBufferFillExtendedPixels(pixelBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferGetBaseAddressSymbol uintptr
var _cVPixelBufferGetBaseAddressErr error

// TryCVPixelBufferGetBaseAddress is like [CVPixelBufferGetBaseAddress] but returns an error
// instead of panicking if CVPixelBufferGetBaseAddress is unavailable at run time.
func TryCVPixelBufferGetBaseAddress(pixelBuffer CVPixelBufferRef) (unsafe.Pointer, error) {
	if _cVPixelBufferGetBaseAddressSymbol == 0 {
		return nil, symbolCallError("CVPixelBufferGetBaseAddress", "10.4", _cVPixelBufferGetBaseAddressErr)
	}
	_r1 := appleffi.Call1(_cVPixelBufferGetBaseAddressSymbol, uintptr(pixelBuffer))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// CVPixelBufferGetBaseAddress returns the base address of the pixel buffer.
//
// It panics if CVPixelBufferGetBaseAddress is unavailable at run time;
// use [TryCVPixelBufferGetBaseAddress] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferGetBaseAddress(_:)
func CVPixelBufferGetBaseAddress(pixelBuffer CVPixelBufferRef) unsafe.Pointer {
	result, callErr := TryCVPixelBufferGetBaseAddress(pixelBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferGetBaseAddressOfPlaneSymbol uintptr
var _cVPixelBufferGetBaseAddressOfPlaneErr error

// TryCVPixelBufferGetBaseAddressOfPlane is like [CVPixelBufferGetBaseAddressOfPlane] but returns an error
// instead of panicking if CVPixelBufferGetBaseAddressOfPlane is unavailable at run time.
func TryCVPixelBufferGetBaseAddressOfPlane(pixelBuffer CVPixelBufferRef, planeIndex uintptr) (unsafe.Pointer, error) {
	if _cVPixelBufferGetBaseAddressOfPlaneSymbol == 0 {
		return nil, symbolCallError("CVPixelBufferGetBaseAddressOfPlane", "10.4", _cVPixelBufferGetBaseAddressOfPlaneErr)
	}
	_r1 := appleffi.Call2(_cVPixelBufferGetBaseAddressOfPlaneSymbol, uintptr(pixelBuffer), planeIndex)
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// CVPixelBufferGetBaseAddressOfPlane returns the base address of the plane at the specified plane index.
//
// It panics if CVPixelBufferGetBaseAddressOfPlane is unavailable at run time;
// use [TryCVPixelBufferGetBaseAddressOfPlane] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferGetBaseAddressOfPlane(_:_:)
func CVPixelBufferGetBaseAddressOfPlane(pixelBuffer CVPixelBufferRef, planeIndex uintptr) unsafe.Pointer {
	result, callErr := TryCVPixelBufferGetBaseAddressOfPlane(pixelBuffer, planeIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferGetBytesPerRowSymbol uintptr
var _cVPixelBufferGetBytesPerRowErr error

// TryCVPixelBufferGetBytesPerRow is like [CVPixelBufferGetBytesPerRow] but returns an error
// instead of panicking if CVPixelBufferGetBytesPerRow is unavailable at run time.
func TryCVPixelBufferGetBytesPerRow(pixelBuffer CVPixelBufferRef) (uintptr, error) {
	if _cVPixelBufferGetBytesPerRowSymbol == 0 {
		return 0, symbolCallError("CVPixelBufferGetBytesPerRow", "10.4", _cVPixelBufferGetBytesPerRowErr)
	}
	_r1 := appleffi.Call1(_cVPixelBufferGetBytesPerRowSymbol, uintptr(pixelBuffer))
	return _r1, nil
}

// CVPixelBufferGetBytesPerRow returns the number of bytes per row of the pixel buffer.
//
// It panics if CVPixelBufferGetBytesPerRow is unavailable at run time;
// use [TryCVPixelBufferGetBytesPerRow] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferGetBytesPerRow(_:)
func CVPixelBufferGetBytesPerRow(pixelBuffer CVPixelBufferRef) uintptr {
	result, callErr := TryCVPixelBufferGetBytesPerRow(pixelBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferGetBytesPerRowOfPlaneSymbol uintptr
var _cVPixelBufferGetBytesPerRowOfPlaneErr error

// TryCVPixelBufferGetBytesPerRowOfPlane is like [CVPixelBufferGetBytesPerRowOfPlane] but returns an error
// instead of panicking if CVPixelBufferGetBytesPerRowOfPlane is unavailable at run time.
func TryCVPixelBufferGetBytesPerRowOfPlane(pixelBuffer CVPixelBufferRef, planeIndex uintptr) (uintptr, error) {
	if _cVPixelBufferGetBytesPerRowOfPlaneSymbol == 0 {
		return 0, symbolCallError("CVPixelBufferGetBytesPerRowOfPlane", "10.4", _cVPixelBufferGetBytesPerRowOfPlaneErr)
	}
	_r1 := appleffi.Call2(_cVPixelBufferGetBytesPerRowOfPlaneSymbol, uintptr(pixelBuffer), planeIndex)
	return _r1, nil
}

// CVPixelBufferGetBytesPerRowOfPlane returns the number of bytes per row for a plane at the specified index in the pixel buffer.
//
// It panics if CVPixelBufferGetBytesPerRowOfPlane is unavailable at run time;
// use [TryCVPixelBufferGetBytesPerRowOfPlane] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferGetBytesPerRowOfPlane(_:_:)
func CVPixelBufferGetBytesPerRowOfPlane(pixelBuffer CVPixelBufferRef, planeIndex uintptr) uintptr {
	result, callErr := TryCVPixelBufferGetBytesPerRowOfPlane(pixelBuffer, planeIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferGetDataSizeSymbol uintptr
var _cVPixelBufferGetDataSizeErr error

// TryCVPixelBufferGetDataSize is like [CVPixelBufferGetDataSize] but returns an error
// instead of panicking if CVPixelBufferGetDataSize is unavailable at run time.
func TryCVPixelBufferGetDataSize(pixelBuffer CVPixelBufferRef) (uintptr, error) {
	if _cVPixelBufferGetDataSizeSymbol == 0 {
		return 0, symbolCallError("CVPixelBufferGetDataSize", "10.4", _cVPixelBufferGetDataSizeErr)
	}
	_r1 := appleffi.Call1(_cVPixelBufferGetDataSizeSymbol, uintptr(pixelBuffer))
	return _r1, nil
}

// CVPixelBufferGetDataSize returns the data size for contiguous planes of the pixel buffer.
//
// It panics if CVPixelBufferGetDataSize is unavailable at run time;
// use [TryCVPixelBufferGetDataSize] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferGetDataSize(_:)
func CVPixelBufferGetDataSize(pixelBuffer CVPixelBufferRef) uintptr {
	result, callErr := TryCVPixelBufferGetDataSize(pixelBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferGetExtendedPixelsSymbol uintptr
var _cVPixelBufferGetExtendedPixelsErr error

// TryCVPixelBufferGetExtendedPixels is like [CVPixelBufferGetExtendedPixels] but returns an error
// instead of panicking if CVPixelBufferGetExtendedPixels is unavailable at run time.
func TryCVPixelBufferGetExtendedPixels(pixelBuffer CVPixelBufferRef, extraColumnsOnLeft *uintptr, extraColumnsOnRight *uintptr, extraRowsOnTop *uintptr, extraRowsOnBottom *uintptr) error {
	if _cVPixelBufferGetExtendedPixelsSymbol == 0 {
		return symbolCallError("CVPixelBufferGetExtendedPixels", "10.4", _cVPixelBufferGetExtendedPixelsErr)
	}
	appleffi.Call5(_cVPixelBufferGetExtendedPixelsSymbol, uintptr(pixelBuffer), uintptr(unsafe.Pointer(extraColumnsOnLeft)), uintptr(unsafe.Pointer(extraColumnsOnRight)), uintptr(unsafe.Pointer(extraRowsOnTop)), uintptr(unsafe.Pointer(extraRowsOnBottom)))
	return nil
}

// CVPixelBufferGetExtendedPixels returns the amount of extended pixel padding in the pixel buffer.
//
// It panics if CVPixelBufferGetExtendedPixels is unavailable at run time;
// use [TryCVPixelBufferGetExtendedPixels] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferGetExtendedPixels(_:_:_:_:_:)
func CVPixelBufferGetExtendedPixels(pixelBuffer CVPixelBufferRef, extraColumnsOnLeft *uintptr, extraColumnsOnRight *uintptr, extraRowsOnTop *uintptr, extraRowsOnBottom *uintptr) {
	if callErr := TryCVPixelBufferGetExtendedPixels(pixelBuffer, extraColumnsOnLeft, extraColumnsOnRight, extraRowsOnTop, extraRowsOnBottom); callErr != nil {
		panic(callErr)
	}
}

var _cVPixelBufferGetHeightSymbol uintptr
var _cVPixelBufferGetHeightErr error

// TryCVPixelBufferGetHeight is like [CVPixelBufferGetHeight] but returns an error
// instead of panicking if CVPixelBufferGetHeight is unavailable at run time.
func TryCVPixelBufferGetHeight(pixelBuffer CVPixelBufferRef) (uintptr, error) {
	if _cVPixelBufferGetHeightSymbol == 0 {
		return 0, symbolCallError("CVPixelBufferGetHeight", "10.4", _cVPixelBufferGetHeightErr)
	}
	_r1 := appleffi.Call1(_cVPixelBufferGetHeightSymbol, uintptr(pixelBuffer))
	return _r1, nil
}

// CVPixelBufferGetHeight returns the height of the pixel buffer.
//
// It panics if CVPixelBufferGetHeight is unavailable at run time;
// use [TryCVPixelBufferGetHeight] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferGetHeight(_:)
func CVPixelBufferGetHeight(pixelBuffer CVPixelBufferRef) uintptr {
	result, callErr := TryCVPixelBufferGetHeight(pixelBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferGetHeightOfPlaneSymbol uintptr
var _cVPixelBufferGetHeightOfPlaneErr error

// TryCVPixelBufferGetHeightOfPlane is like [CVPixelBufferGetHeightOfPlane] but returns an error
// instead of panicking if CVPixelBufferGetHeightOfPlane is unavailable at run time.
func TryCVPixelBufferGetHeightOfPlane(pixelBuffer CVPixelBufferRef, planeIndex uintptr) (uintptr, error) {
	if _cVPixelBufferGetHeightOfPlaneSymbol == 0 {
		return 0, symbolCallError("CVPixelBufferGetHeightOfPlane", "10.4", _cVPixelBufferGetHeightOfPlaneErr)
	}
	_r1 := appleffi.Call2(_cVPixelBufferGetHeightOfPlaneSymbol, uintptr(pixelBuffer), planeIndex)
	return _r1, nil
}

// CVPixelBufferGetHeightOfPlane returns the height of the plane at planeIndex in the pixel buffer.
//
// It panics if CVPixelBufferGetHeightOfPlane is unavailable at run time;
// use [TryCVPixelBufferGetHeightOfPlane] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferGetHeightOfPlane(_:_:)
func CVPixelBufferGetHeightOfPlane(pixelBuffer CVPixelBufferRef, planeIndex uintptr) uintptr {
	result, callErr := TryCVPixelBufferGetHeightOfPlane(pixelBuffer, planeIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferGetIOSurfaceSymbol uintptr
var _cVPixelBufferGetIOSurfaceErr error

// TryCVPixelBufferGetIOSurface is like [CVPixelBufferGetIOSurface] but returns an error
// instead of panicking if CVPixelBufferGetIOSurface is unavailable at run time.
func TryCVPixelBufferGetIOSurface(pixelBuffer CVPixelBufferRef) (unsafe.Pointer, error) {
	if _cVPixelBufferGetIOSurfaceSymbol == 0 {
		return nil, symbolCallError("CVPixelBufferGetIOSurface", "10.6", _cVPixelBufferGetIOSurfaceErr)
	}
	_r1 := appleffi.Call1(_cVPixelBufferGetIOSurfaceSymbol, uintptr(pixelBuffer))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// CVPixelBufferGetIOSurface returns the IOSurface backing the pixel buffer, or [NULL] if it is not backed by an IOSurface.
//
// It panics if CVPixelBufferGetIOSurface is unavailable at run time;
// use [TryCVPixelBufferGetIOSurface] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferGetIOSurface(_:)
func CVPixelBufferGetIOSurface(pixelBuffer CVPixelBufferRef) unsafe.Pointer {
	result, callErr := TryCVPixelBufferGetIOSurface(pixelBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferGetPixelFormatTypeSymbol uintptr
var _cVPixelBufferGetPixelFormatTypeErr error

// TryCVPixelBufferGetPixelFormatType is like [CVPixelBufferGetPixelFormatType] but returns an error
// instead of panicking if CVPixelBufferGetPixelFormatType is unavailable at run time.
func TryCVPixelBufferGetPixelFormatType(pixelBuffer CVPixelBufferRef) (uint32, error) {
	if _cVPixelBufferGetPixelFormatTypeSymbol == 0 {
		return 0, symbolCallError("CVPixelBufferGetPixelFormatType", "10.4", _cVPixelBufferGetPixelFormatTypeErr)
	}
	_r1 := appleffi.Call1(_cVPixelBufferGetPixelFormatTypeSymbol, uintptr(pixelBuffer))
	return uint32(_r1), nil
}

// CVPixelBufferGetPixelFormatType returns the pixel format type of the pixel buffer.
//
// It panics if CVPixelBufferGetPixelFormatType is unavailable at run time;
// use [TryCVPixelBufferGetPixelFormatType] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferGetPixelFormatType(_:)
func CVPixelBufferGetPixelFormatType(pixelBuffer CVPixelBufferRef) uint32 {
	result, callErr := TryCVPixelBufferGetPixelFormatType(pixelBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferGetPlaneCountSymbol uintptr
var _cVPixelBufferGetPlaneCountErr error

// TryCVPixelBufferGetPlaneCount is like [CVPixelBufferGetPlaneCount] but returns an error
// instead of panicking if CVPixelBufferGetPlaneCount is unavailable at run time.
func TryCVPixelBufferGetPlaneCount(pixelBuffer CVPixelBufferRef) (uintptr, error) {
	if _cVPixelBufferGetPlaneCountSymbol == 0 {
		return 0, symbolCallError("CVPixelBufferGetPlaneCount", "10.4", _cVPixelBufferGetPlaneCountErr)
	}
	_r1 := appleffi.Call1(_cVPixelBufferGetPlaneCountSymbol, uintptr(pixelBuffer))
	return _r1, nil
}

// CVPixelBufferGetPlaneCount returns number of planes of the pixel buffer.
//
// It panics if CVPixelBufferGetPlaneCount is unavailable at run time;
// use [TryCVPixelBufferGetPlaneCount] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferGetPlaneCount(_:)
func CVPixelBufferGetPlaneCount(pixelBuffer CVPixelBufferRef) uintptr {
	result, callErr := TryCVPixelBufferGetPlaneCount(pixelBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferGetTypeIDSymbol uintptr
var _cVPixelBufferGetTypeIDErr error

// TryCVPixelBufferGetTypeID is like [CVPixelBufferGetTypeID] but returns an error
// instead of panicking if CVPixelBufferGetTypeID is unavailable at run time.
func TryCVPixelBufferGetTypeID() (uint, error) {
	if _cVPixelBufferGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CVPixelBufferGetTypeID", "10.4", _cVPixelBufferGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cVPixelBufferGetTypeIDSymbol)
	return uint(_r1), nil
}

// CVPixelBufferGetTypeID returns the Core Foundation type identifier of the pixel buffer type.
//
// It panics if CVPixelBufferGetTypeID is unavailable at run time;
// use [TryCVPixelBufferGetTypeID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferGetTypeID()
func CVPixelBufferGetTypeID() uint {
	result, callErr := TryCVPixelBufferGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferGetWidthSymbol uintptr
var _cVPixelBufferGetWidthErr error

// TryCVPixelBufferGetWidth is like [CVPixelBufferGetWidth] but returns an error
// instead of panicking if CVPixelBufferGetWidth is unavailable at run time.
func TryCVPixelBufferGetWidth(pixelBuffer CVPixelBufferRef) (uintptr, error) {
	if _cVPixelBufferGetWidthSymbol == 0 {
		return 0, symbolCallError("CVPixelBufferGetWidth", "10.4", _cVPixelBufferGetWidthErr)
	}
	_r1 := appleffi.Call1(_cVPixelBufferGetWidthSymbol, uintptr(pixelBuffer))
	return _r1, nil
}

// CVPixelBufferGetWidth returns the width of the pixel buffer.
//
// It panics if CVPixelBufferGetWidth is unavailable at run time;
// use [TryCVPixelBufferGetWidth] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferGetWidth(_:)
func CVPixelBufferGetWidth(pixelBuffer CVPixelBufferRef) uintptr {
	result, callErr := TryCVPixelBufferGetWidth(pixelBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferGetWidthOfPlaneSymbol uintptr
var _cVPixelBufferGetWidthOfPlaneErr error

// TryCVPixelBufferGetWidthOfPlane is like [CVPixelBufferGetWidthOfPlane] but returns an error
// instead of panicking if CVPixelBufferGetWidthOfPlane is unavailable at run time.
func TryCVPixelBufferGetWidthOfPlane(pixelBuffer CVPixelBufferRef, planeIndex uintptr) (uintptr, error) {
	if _cVPixelBufferGetWidthOfPlaneSymbol == 0 {
		return 0, symbolCallError("CVPixelBufferGetWidthOfPlane", "10.4", _cVPixelBufferGetWidthOfPlaneErr)
	}
	_r1 := appleffi.Call2(_cVPixelBufferGetWidthOfPlaneSymbol, uintptr(pixelBuffer), planeIndex)
	return _r1, nil
}

// CVPixelBufferGetWidthOfPlane returns the width of the plane at a given index in the pixel buffer.
//
// It panics if CVPixelBufferGetWidthOfPlane is unavailable at run time;
// use [TryCVPixelBufferGetWidthOfPlane] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferGetWidthOfPlane(_:_:)
func CVPixelBufferGetWidthOfPlane(pixelBuffer CVPixelBufferRef, planeIndex uintptr) uintptr {
	result, callErr := TryCVPixelBufferGetWidthOfPlane(pixelBuffer, planeIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferIsCompatibleWithAttributesSymbol uintptr
var _cVPixelBufferIsCompatibleWithAttributesErr error

// TryCVPixelBufferIsCompatibleWithAttributes is like [CVPixelBufferIsCompatibleWithAttributes] but returns an error
// instead of panicking if CVPixelBufferIsCompatibleWithAttributes is unavailable at run time.
func TryCVPixelBufferIsCompatibleWithAttributes(pixelBuffer CVPixelBufferRef, attributes corefoundation.CFDictionaryRef) (bool, error) {
	if _cVPixelBufferIsCompatibleWithAttributesSymbol == 0 {
		return false, symbolCallError("CVPixelBufferIsCompatibleWithAttributes", "10.4", _cVPixelBufferIsCompatibleWithAttributesErr)
	}
	_r1 := appleffi.Call2(_cVPixelBufferIsCompatibleWithAttributesSymbol, uintptr(pixelBuffer), uintptr(attributes))
	return byte(_r1) != 0, nil
}

// CVPixelBufferIsCompatibleWithAttributes.
//
// It panics if CVPixelBufferIsCompatibleWithAttributes is unavailable at run time;
// use [TryCVPixelBufferIsCompatibleWithAttributes] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferIsCompatibleWithAttributes(_:_:)
func CVPixelBufferIsCompatibleWithAttributes(pixelBuffer CVPixelBufferRef, attributes corefoundation.CFDictionaryRef) bool {
	result, callErr := TryCVPixelBufferIsCompatibleWithAttributes(pixelBuffer, attributes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferIsPlanarSymbol uintptr
var _cVPixelBufferIsPlanarErr error

// TryCVPixelBufferIsPlanar is like [CVPixelBufferIsPlanar] but returns an error
// instead of panicking if CVPixelBufferIsPlanar is unavailable at run time.
func TryCVPixelBufferIsPlanar(pixelBuffer CVPixelBufferRef) (bool, error) {
	if _cVPixelBufferIsPlanarSymbol == 0 {
		return false, symbolCallError("CVPixelBufferIsPlanar", "10.4", _cVPixelBufferIsPlanarErr)
	}
	_r1 := appleffi.Call1(_cVPixelBufferIsPlanarSymbol, uintptr(pixelBuffer))
	return byte(_r1) != 0, nil
}

// CVPixelBufferIsPlanar determines whether the pixel buffer is planar.
//
// It panics if CVPixelBufferIsPlanar is unavailable at run time;
// use [TryCVPixelBufferIsPlanar] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferIsPlanar(_:)
func CVPixelBufferIsPlanar(pixelBuffer CVPixelBufferRef) bool {
	result, callErr := TryCVPixelBufferIsPlanar(pixelBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferLockBaseAddressSymbol uintptr
var _cVPixelBufferLockBaseAddressErr error

// TryCVPixelBufferLockBaseAddress is like [CVPixelBufferLockBaseAddress] but returns an error
// instead of panicking if CVPixelBufferLockBaseAddress is unavailable at run time.
func TryCVPixelBufferLockBaseAddress(pixelBuffer CVPixelBufferRef, lockFlags CVPixelBufferLockFlags) (CVReturn, error) {
	if _cVPixelBufferLockBaseAddressSymbol == 0 {
		return *new(CVReturn), symbolCallError("CVPixelBufferLockBaseAddress", "10.4", _cVPixelBufferLockBaseAddressErr)
	}
	_r1 := appleffi.Call2(_cVPixelBufferLockBaseAddressSymbol, uintptr(pixelBuffer), uintptr(lockFlags))
	return CVReturn(_r1), nil
}

// CVPixelBufferLockBaseAddress locks the base address of the pixel buffer.
//
// It panics if CVPixelBufferLockBaseAddress is unavailable at run time;
// use [TryCVPixelBufferLockBaseAddress] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferLockBaseAddress(_:_:)
func CVPixelBufferLockBaseAddress(pixelBuffer CVPixelBufferRef, lockFlags CVPixelBufferLockFlags) CVReturn {
	result, callErr := TryCVPixelBufferLockBaseAddress(pixelBuffer, lockFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferPoolCreateSymbol uintptr
var _cVPixelBufferPoolCreateErr error

// TryCVPixelBufferPoolCreate is like [CVPixelBufferPoolCreate] but returns an error
// instead of panicking if CVPixelBufferPoolCreate is unavailable at run time.
func TryCVPixelBufferPoolCreate(allocator corefoundation.CFAllocatorRef, poolAttributes corefoundation.CFDictionaryRef, pixelBufferAttributes corefoundation.CFDictionaryRef, poolOut *CVPixelBufferPoolRef) (CVReturn, error) {
	if _cVPixelBufferPoolCreateSymbol == 0 {
		return *new(CVReturn), symbolCallError("CVPixelBufferPoolCreate", "10.4", _cVPixelBufferPoolCreateErr)
	}
	_r1 := appleffi.Call4(_cVPixelBufferPoolCreateSymbol, uintptr(allocator), uintptr(poolAttributes), uintptr(pixelBufferAttributes), uintptr(unsafe.Pointer(poolOut)))
	return CVReturn(_r1), nil
}

// CVPixelBufferPoolCreate creates a pixel buffer pool using the allocator and attributes that you specify.
//
// It panics if CVPixelBufferPoolCreate is unavailable at run time;
// use [TryCVPixelBufferPoolCreate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferPoolCreate(_:_:_:_:)
func CVPixelBufferPoolCreate(allocator corefoundation.CFAllocatorRef, poolAttributes corefoundation.CFDictionaryRef, pixelBufferAttributes corefoundation.CFDictionaryRef, poolOut *CVPixelBufferPoolRef) CVReturn {
	result, callErr := TryCVPixelBufferPoolCreate(allocator, poolAttributes, pixelBufferAttributes, poolOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferPoolCreatePixelBuffer func(allocator corefoundation.CFAllocatorRef, pixelBufferPool CVPixelBufferPoolRef, pixelBufferOut *CVPixelBufferRef) CVReturn
var _cVPixelBufferPoolCreatePixelBufferErr error

// TryCVPixelBufferPoolCreatePixelBuffer is like [CVPixelBufferPoolCreatePixelBuffer] but returns an error
// instead of panicking if CVPixelBufferPoolCreatePixelBuffer is unavailable at run time.
func TryCVPixelBufferPoolCreatePixelBuffer(allocator corefoundation.CFAllocatorRef, pixelBufferPool CVPixelBufferPoolRef, pixelBufferOut *CVPixelBufferRef) (CVReturn, error) {
	if _cVPixelBufferPoolCreatePixelBuffer == nil {
		return *new(CVReturn), symbolCallError("CVPixelBufferPoolCreatePixelBuffer", "10.4", _cVPixelBufferPoolCreatePixelBufferErr)
	}
	return _cVPixelBufferPoolCreatePixelBuffer(allocator, pixelBufferPool, pixelBufferOut), nil
}

// CVPixelBufferPoolCreatePixelBuffer creates a pixel buffer from a pixel buffer pool, using the allocator that you specify.
//
// It panics if CVPixelBufferPoolCreatePixelBuffer is unavailable at run time;
// use [TryCVPixelBufferPoolCreatePixelBuffer] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferPoolCreatePixelBuffer(_:_:_:)
func CVPixelBufferPoolCreatePixelBuffer(allocator corefoundation.CFAllocatorRef, pixelBufferPool CVPixelBufferPoolRef, pixelBufferOut *CVPixelBufferRef) CVReturn {
	result, callErr := TryCVPixelBufferPoolCreatePixelBuffer(allocator, pixelBufferPool, pixelBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferPoolCreatePixelBufferWithAuxAttributes func(allocator corefoundation.CFAllocatorRef, pixelBufferPool CVPixelBufferPoolRef, auxAttributes corefoundation.CFDictionaryRef, pixelBufferOut *CVPixelBufferRef) CVReturn
var _cVPixelBufferPoolCreatePixelBufferWithAuxAttributesErr error

// TryCVPixelBufferPoolCreatePixelBufferWithAuxAttributes is like [CVPixelBufferPoolCreatePixelBufferWithAuxAttributes] but returns an error
// instead of panicking if CVPixelBufferPoolCreatePixelBufferWithAuxAttributes is unavailable at run time.
func TryCVPixelBufferPoolCreatePixelBufferWithAuxAttributes(allocator corefoundation.CFAllocatorRef, pixelBufferPool CVPixelBufferPoolRef, auxAttributes corefoundation.CFDictionaryRef, pixelBufferOut *CVPixelBufferRef) (CVReturn, error) {
	if _cVPixelBufferPoolCreatePixelBufferWithAuxAttributes == nil {
		return *new(CVReturn), symbolCallError("CVPixelBufferPoolCreatePixelBufferWithAuxAttributes", "10.7", _cVPixelBufferPoolCreatePixelBufferWithAuxAttributesErr)
	}
	return _cVPixelBufferPoolCreatePixelBufferWithAuxAttributes(allocator, pixelBufferPool, auxAttributes, pixelBufferOut), nil
}

// CVPixelBufferPoolCreatePixelBufferWithAuxAttributes creates a new pixel buffer with auxiliary attributes from the pool.
//
// It panics if CVPixelBufferPoolCreatePixelBufferWithAuxAttributes is unavailable at run time;
// use [TryCVPixelBufferPoolCreatePixelBufferWithAuxAttributes] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferPoolCreatePixelBufferWithAuxAttributes(_:_:_:_:)
func CVPixelBufferPoolCreatePixelBufferWithAuxAttributes(allocator corefoundation.CFAllocatorRef, pixelBufferPool CVPixelBufferPoolRef, auxAttributes corefoundation.CFDictionaryRef, pixelBufferOut *CVPixelBufferRef) CVReturn {
	result, callErr := TryCVPixelBufferPoolCreatePixelBufferWithAuxAttributes(allocator, pixelBufferPool, auxAttributes, pixelBufferOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferPoolFlush func(pool CVPixelBufferPoolRef, options CVPixelBufferPoolFlushFlags)
var _cVPixelBufferPoolFlushErr error

// TryCVPixelBufferPoolFlush is like [CVPixelBufferPoolFlush] but returns an error
// instead of panicking if CVPixelBufferPoolFlush is unavailable at run time.
func TryCVPixelBufferPoolFlush(pool CVPixelBufferPoolRef, options CVPixelBufferPoolFlushFlags) error {
	if _cVPixelBufferPoolFlush == nil {
		return symbolCallError("CVPixelBufferPoolFlush", "10.4", _cVPixelBufferPoolFlushErr)
	}
	_cVPixelBufferPoolFlush(pool, options)
	return nil
}

// CVPixelBufferPoolFlush frees pixel buffers from the pool based on the options that you specify.
//
// It panics if CVPixelBufferPoolFlush is unavailable at run time;
// use [TryCVPixelBufferPoolFlush] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferPoolFlush(_:_:)
func CVPixelBufferPoolFlush(pool CVPixelBufferPoolRef, options CVPixelBufferPoolFlushFlags) {
	if callErr := TryCVPixelBufferPoolFlush(pool, options); callErr != nil {
		panic(callErr)
	}
}

var _cVPixelBufferPoolGetAttributes func(pool CVPixelBufferPoolRef) corefoundation.CFDictionaryRef
var _cVPixelBufferPoolGetAttributesErr error

// TryCVPixelBufferPoolGetAttributes is like [CVPixelBufferPoolGetAttributes] but returns an error
// instead of panicking if CVPixelBufferPoolGetAttributes is unavailable at run time.
func TryCVPixelBufferPoolGetAttributes(pool CVPixelBufferPoolRef) (corefoundation.CFDictionaryRef, error) {
	if _cVPixelBufferPoolGetAttributes == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CVPixelBufferPoolGetAttributes", "10.4", _cVPixelBufferPoolGetAttributesErr)
	}
	return _cVPixelBufferPoolGetAttributes(pool), nil
}

// CVPixelBufferPoolGetAttributes the pool attributes dictionary for a pixel buffer pool.
//
// It panics if CVPixelBufferPoolGetAttributes is unavailable at run time;
// use [TryCVPixelBufferPoolGetAttributes] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferPoolGetAttributes(_:)
func CVPixelBufferPoolGetAttributes(pool CVPixelBufferPoolRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCVPixelBufferPoolGetAttributes(pool)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferPoolGetPixelBufferAttributes func(pool CVPixelBufferPoolRef) corefoundation.CFDictionaryRef
var _cVPixelBufferPoolGetPixelBufferAttributesErr error

// TryCVPixelBufferPoolGetPixelBufferAttributes is like [CVPixelBufferPoolGetPixelBufferAttributes] but returns an error
// instead of panicking if CVPixelBufferPoolGetPixelBufferAttributes is unavailable at run time.
func TryCVPixelBufferPoolGetPixelBufferAttributes(pool CVPixelBufferPoolRef) (corefoundation.CFDictionaryRef, error) {
	if _cVPixelBufferPoolGetPixelBufferAttributes == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CVPixelBufferPoolGetPixelBufferAttributes", "10.4", _cVPixelBufferPoolGetPixelBufferAttributesErr)
	}
	return _cVPixelBufferPoolGetPixelBufferAttributes(pool), nil
}

// CVPixelBufferPoolGetPixelBufferAttributes the attributes of pixel buffers which the system creates using the pool you specify.
//
// It panics if CVPixelBufferPoolGetPixelBufferAttributes is unavailable at run time;
// use [TryCVPixelBufferPoolGetPixelBufferAttributes] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferPoolGetPixelBufferAttributes(_:)
func CVPixelBufferPoolGetPixelBufferAttributes(pool CVPixelBufferPoolRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCVPixelBufferPoolGetPixelBufferAttributes(pool)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferPoolGetTypeIDSymbol uintptr
var _cVPixelBufferPoolGetTypeIDErr error

// TryCVPixelBufferPoolGetTypeID is like [CVPixelBufferPoolGetTypeID] but returns an error
// instead of panicking if CVPixelBufferPoolGetTypeID is unavailable at run time.
func TryCVPixelBufferPoolGetTypeID() (uint, error) {
	if _cVPixelBufferPoolGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CVPixelBufferPoolGetTypeID", "10.4", _cVPixelBufferPoolGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cVPixelBufferPoolGetTypeIDSymbol)
	return uint(_r1), nil
}

// CVPixelBufferPoolGetTypeID returns the Core Foundation type identifier of the pixel buffer pool type.
//
// It panics if CVPixelBufferPoolGetTypeID is unavailable at run time;
// use [TryCVPixelBufferPoolGetTypeID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferPoolGetTypeID()
func CVPixelBufferPoolGetTypeID() uint {
	result, callErr := TryCVPixelBufferPoolGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferPoolRelease func(pixelBufferPool CVPixelBufferPoolRef)
var _cVPixelBufferPoolReleaseErr error

// TryCVPixelBufferPoolRelease is like [CVPixelBufferPoolRelease] but returns an error
// instead of panicking if CVPixelBufferPoolRelease is unavailable at run time.
func TryCVPixelBufferPoolRelease(pixelBufferPool CVPixelBufferPoolRef) error {
	if _cVPixelBufferPoolRelease == nil {
		return symbolCallError("CVPixelBufferPoolRelease", "10.4", _cVPixelBufferPoolReleaseErr)
	}
	_cVPixelBufferPoolRelease(pixelBufferPool)
	return nil
}

// CVPixelBufferPoolRelease releases a pixel buffer pool.
//
// It panics if CVPixelBufferPoolRelease is unavailable at run time;
// use [TryCVPixelBufferPoolRelease] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferPoolRelease
func CVPixelBufferPoolRelease(pixelBufferPool CVPixelBufferPoolRef) {
	if callErr := TryCVPixelBufferPoolRelease(pixelBufferPool); callErr != nil {
		panic(callErr)
	}
}

var _cVPixelBufferPoolRetain func(pixelBufferPool CVPixelBufferPoolRef) CVPixelBufferPoolRef
var _cVPixelBufferPoolRetainErr error

// TryCVPixelBufferPoolRetain is like [CVPixelBufferPoolRetain] but returns an error
// instead of panicking if CVPixelBufferPoolRetain is unavailable at run time.
func TryCVPixelBufferPoolRetain(pixelBufferPool CVPixelBufferPoolRef) (CVPixelBufferPoolRef, error) {
	if _cVPixelBufferPoolRetain == nil {
		return *new(CVPixelBufferPoolRef), symbolCallError("CVPixelBufferPoolRetain", "10.4", _cVPixelBufferPoolRetainErr)
	}
	return _cVPixelBufferPoolRetain(pixelBufferPool), nil
}

// CVPixelBufferPoolRetain retains the pixel buffer pool that you specify.
//
// It panics if CVPixelBufferPoolRetain is unavailable at run time;
// use [TryCVPixelBufferPoolRetain] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferPoolRetain
func CVPixelBufferPoolRetain(pixelBufferPool CVPixelBufferPoolRef) CVPixelBufferPoolRef {
	result, callErr := TryCVPixelBufferPoolRetain(pixelBufferPool)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferReleaseSymbol uintptr
var _cVPixelBufferReleaseErr error

// TryCVPixelBufferRelease is like [CVPixelBufferRelease] but returns an error
// instead of panicking if CVPixelBufferRelease is unavailable at run time.
func TryCVPixelBufferRelease(texture CVPixelBufferRef) error {
	if _cVPixelBufferReleaseSymbol == 0 {
		return symbolCallError("CVPixelBufferRelease", "10.4", _cVPixelBufferReleaseErr)
	}
	appleffi.Call1(_cVPixelBufferReleaseSymbol, uintptr(texture))
	return nil
}

// CVPixelBufferRelease releases a pixel buffer.
//
// It panics if CVPixelBufferRelease is unavailable at run time;
// use [TryCVPixelBufferRelease] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferRelease
func CVPixelBufferRelease(texture CVPixelBufferRef) {
	if callErr := TryCVPixelBufferRelease(texture); callErr != nil {
		panic(callErr)
	}
}

var _cVPixelBufferRetainSymbol uintptr
var _cVPixelBufferRetainErr error

// TryCVPixelBufferRetain is like [CVPixelBufferRetain] but returns an error
// instead of panicking if CVPixelBufferRetain is unavailable at run time.
func TryCVPixelBufferRetain(texture CVPixelBufferRef) (CVPixelBufferRef, error) {
	if _cVPixelBufferRetainSymbol == 0 {
		return *new(CVPixelBufferRef), symbolCallError("CVPixelBufferRetain", "10.4", _cVPixelBufferRetainErr)
	}
	_r1 := appleffi.Call1(_cVPixelBufferRetainSymbol, uintptr(texture))
	return CVPixelBufferRef(_r1), nil
}

// CVPixelBufferRetain retains a pixel buffer.
//
// It panics if CVPixelBufferRetain is unavailable at run time;
// use [TryCVPixelBufferRetain] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferRetain
func CVPixelBufferRetain(texture CVPixelBufferRef) CVPixelBufferRef {
	result, callErr := TryCVPixelBufferRetain(texture)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelBufferUnlockBaseAddressSymbol uintptr
var _cVPixelBufferUnlockBaseAddressErr error

// TryCVPixelBufferUnlockBaseAddress is like [CVPixelBufferUnlockBaseAddress] but returns an error
// instead of panicking if CVPixelBufferUnlockBaseAddress is unavailable at run time.
func TryCVPixelBufferUnlockBaseAddress(pixelBuffer CVPixelBufferRef, unlockFlags CVPixelBufferLockFlags) (CVReturn, error) {
	if _cVPixelBufferUnlockBaseAddressSymbol == 0 {
		return *new(CVReturn), symbolCallError("CVPixelBufferUnlockBaseAddress", "10.4", _cVPixelBufferUnlockBaseAddressErr)
	}
	_r1 := appleffi.Call2(_cVPixelBufferUnlockBaseAddressSymbol, uintptr(pixelBuffer), uintptr(unlockFlags))
	return CVReturn(_r1), nil
}

// CVPixelBufferUnlockBaseAddress unlocks the base address of the pixel buffer.
//
// It panics if CVPixelBufferUnlockBaseAddress is unavailable at run time;
// use [TryCVPixelBufferUnlockBaseAddress] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferUnlockBaseAddress(_:_:)
func CVPixelBufferUnlockBaseAddress(pixelBuffer CVPixelBufferRef, unlockFlags CVPixelBufferLockFlags) CVReturn {
	result, callErr := TryCVPixelBufferUnlockBaseAddress(pixelBuffer, unlockFlags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypesSymbol uintptr
var _cVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypesErr error

// TryCVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypes is like [CVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypes] but returns an error
// instead of panicking if CVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypes is unavailable at run time.
func TryCVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypes(allocator corefoundation.CFAllocatorRef) (corefoundation.CFArrayRef, error) {
	if _cVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("CVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypes", "10.4", _cVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypesErr)
	}
	_r1 := appleffi.Call1(_cVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypesSymbol, uintptr(allocator))
	return corefoundation.CFArrayRef(_r1), nil
}

// CVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypes returns all the pixel format descriptions known to Core Video.
//
// It panics if CVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypes is unavailable at run time;
// use [TryCVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypes] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypes(_:)
func CVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypes(allocator corefoundation.CFAllocatorRef) corefoundation.CFArrayRef {
	result, callErr := TryCVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypes(allocator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelFormatDescriptionCreateWithPixelFormatTypeSymbol uintptr
var _cVPixelFormatDescriptionCreateWithPixelFormatTypeErr error

// TryCVPixelFormatDescriptionCreateWithPixelFormatType is like [CVPixelFormatDescriptionCreateWithPixelFormatType] but returns an error
// instead of panicking if CVPixelFormatDescriptionCreateWithPixelFormatType is unavailable at run time.
func TryCVPixelFormatDescriptionCreateWithPixelFormatType(allocator corefoundation.CFAllocatorRef, pixelFormat uint32) (corefoundation.CFDictionaryRef, error) {
	if _cVPixelFormatDescriptionCreateWithPixelFormatTypeSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CVPixelFormatDescriptionCreateWithPixelFormatType", "10.4", _cVPixelFormatDescriptionCreateWithPixelFormatTypeErr)
	}
	_r1 := appleffi.Call2(_cVPixelFormatDescriptionCreateWithPixelFormatTypeSymbol, uintptr(allocator), uintptr(pixelFormat))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// CVPixelFormatDescriptionCreateWithPixelFormatType creates a pixel format description from a given [OSType] identifier.
//
// It panics if CVPixelFormatDescriptionCreateWithPixelFormatType is unavailable at run time;
// use [TryCVPixelFormatDescriptionCreateWithPixelFormatType] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelFormatDescriptionCreateWithPixelFormatType(_:_:)
func CVPixelFormatDescriptionCreateWithPixelFormatType(allocator corefoundation.CFAllocatorRef, pixelFormat uint32) corefoundation.CFDictionaryRef {
	result, callErr := TryCVPixelFormatDescriptionCreateWithPixelFormatType(allocator, pixelFormat)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVPixelFormatDescriptionRegisterDescriptionWithPixelFormatTypeSymbol uintptr
var _cVPixelFormatDescriptionRegisterDescriptionWithPixelFormatTypeErr error

// TryCVPixelFormatDescriptionRegisterDescriptionWithPixelFormatType is like [CVPixelFormatDescriptionRegisterDescriptionWithPixelFormatType] but returns an error
// instead of panicking if CVPixelFormatDescriptionRegisterDescriptionWithPixelFormatType is unavailable at run time.
func TryCVPixelFormatDescriptionRegisterDescriptionWithPixelFormatType(description corefoundation.CFDictionaryRef, pixelFormat uint32) error {
	if _cVPixelFormatDescriptionRegisterDescriptionWithPixelFormatTypeSymbol == 0 {
		return symbolCallError("CVPixelFormatDescriptionRegisterDescriptionWithPixelFormatType", "10.4", _cVPixelFormatDescriptionRegisterDescriptionWithPixelFormatTypeErr)
	}
	appleffi.Call2(_cVPixelFormatDescriptionRegisterDescriptionWithPixelFormatTypeSymbol, uintptr(description), uintptr(pixelFormat))
	return nil
}

// CVPixelFormatDescriptionRegisterDescriptionWithPixelFormatType registers a pixel format description with Core Video.
//
// It panics if CVPixelFormatDescriptionRegisterDescriptionWithPixelFormatType is unavailable at run time;
// use [TryCVPixelFormatDescriptionRegisterDescriptionWithPixelFormatType] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelFormatDescriptionRegisterDescriptionWithPixelFormatType(_:_:)
func CVPixelFormatDescriptionRegisterDescriptionWithPixelFormatType(description corefoundation.CFDictionaryRef, pixelFormat uint32) {
	if callErr := TryCVPixelFormatDescriptionRegisterDescriptionWithPixelFormatType(description, pixelFormat); callErr != nil {
		panic(callErr)
	}
}

var _cVPixelFormatTypeCopyFourCharCodeStringSymbol uintptr
var _cVPixelFormatTypeCopyFourCharCodeStringErr error

// TryCVPixelFormatTypeCopyFourCharCodeString is like [CVPixelFormatTypeCopyFourCharCodeString] but returns an error
// instead of panicking if CVPixelFormatTypeCopyFourCharCodeString is unavailable at run time.
func TryCVPixelFormatTypeCopyFourCharCodeString(pixelFormat uint32) (corefoundation.CFStringRef, error) {
	if _cVPixelFormatTypeCopyFourCharCodeStringSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("CVPixelFormatTypeCopyFourCharCodeString", "26.0", _cVPixelFormatTypeCopyFourCharCodeStringErr)
	}
	_r1 := appleffi.Call1(_cVPixelFormatTypeCopyFourCharCodeStringSymbol, uintptr(pixelFormat))
	return corefoundation.CFStringRef(_r1), nil
}

// CVPixelFormatTypeCopyFourCharCodeString.
//
// It panics if CVPixelFormatTypeCopyFourCharCodeString is unavailable at run time;
// use [TryCVPixelFormatTypeCopyFourCharCodeString] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVPixelFormatTypeCopyFourCharCodeString(_:)
func CVPixelFormatTypeCopyFourCharCodeString(pixelFormat uint32) corefoundation.CFStringRef {
	result, callErr := TryCVPixelFormatTypeCopyFourCharCodeString(pixelFormat)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVTransferFunctionGetIntegerCodePointForStringSymbol uintptr
var _cVTransferFunctionGetIntegerCodePointForStringErr error

// TryCVTransferFunctionGetIntegerCodePointForString is like [CVTransferFunctionGetIntegerCodePointForString] but returns an error
// instead of panicking if CVTransferFunctionGetIntegerCodePointForString is unavailable at run time.
func TryCVTransferFunctionGetIntegerCodePointForString(transferFunctionString corefoundation.CFStringRef) (int32, error) {
	if _cVTransferFunctionGetIntegerCodePointForStringSymbol == 0 {
		return 0, symbolCallError("CVTransferFunctionGetIntegerCodePointForString", "10.13", _cVTransferFunctionGetIntegerCodePointForStringErr)
	}
	_r1 := appleffi.Call1(_cVTransferFunctionGetIntegerCodePointForStringSymbol, uintptr(transferFunctionString))
	return int32(_r1), nil
}

// CVTransferFunctionGetIntegerCodePointForString returns the standard integer code point corresponding to the Core Video transfer function string that you specify.
//
// It panics if CVTransferFunctionGetIntegerCodePointForString is unavailable at run time;
// use [TryCVTransferFunctionGetIntegerCodePointForString] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVTransferFunctionGetIntegerCodePointForString(_:)
func CVTransferFunctionGetIntegerCodePointForString(transferFunctionString corefoundation.CFStringRef) int32 {
	result, callErr := TryCVTransferFunctionGetIntegerCodePointForString(transferFunctionString)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVTransferFunctionGetStringForIntegerCodePointSymbol uintptr
var _cVTransferFunctionGetStringForIntegerCodePointErr error

// TryCVTransferFunctionGetStringForIntegerCodePoint is like [CVTransferFunctionGetStringForIntegerCodePoint] but returns an error
// instead of panicking if CVTransferFunctionGetStringForIntegerCodePoint is unavailable at run time.
func TryCVTransferFunctionGetStringForIntegerCodePoint(transferFunctionCodePoint int32) (corefoundation.CFStringRef, error) {
	if _cVTransferFunctionGetStringForIntegerCodePointSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("CVTransferFunctionGetStringForIntegerCodePoint", "10.13", _cVTransferFunctionGetStringForIntegerCodePointErr)
	}
	_r1 := appleffi.Call1(_cVTransferFunctionGetStringForIntegerCodePointSymbol, uintptr(transferFunctionCodePoint))
	return corefoundation.CFStringRef(_r1), nil
}

// CVTransferFunctionGetStringForIntegerCodePoint returns the Core Video transfer function string corresponding to the standard integer code point that you specify.
//
// It panics if CVTransferFunctionGetStringForIntegerCodePoint is unavailable at run time;
// use [TryCVTransferFunctionGetStringForIntegerCodePoint] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVTransferFunctionGetStringForIntegerCodePoint(_:)
func CVTransferFunctionGetStringForIntegerCodePoint(transferFunctionCodePoint int32) corefoundation.CFStringRef {
	result, callErr := TryCVTransferFunctionGetStringForIntegerCodePoint(transferFunctionCodePoint)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVYCbCrMatrixGetIntegerCodePointForStringSymbol uintptr
var _cVYCbCrMatrixGetIntegerCodePointForStringErr error

// TryCVYCbCrMatrixGetIntegerCodePointForString is like [CVYCbCrMatrixGetIntegerCodePointForString] but returns an error
// instead of panicking if CVYCbCrMatrixGetIntegerCodePointForString is unavailable at run time.
func TryCVYCbCrMatrixGetIntegerCodePointForString(yCbCrMatrixString corefoundation.CFStringRef) (int32, error) {
	if _cVYCbCrMatrixGetIntegerCodePointForStringSymbol == 0 {
		return 0, symbolCallError("CVYCbCrMatrixGetIntegerCodePointForString", "10.13", _cVYCbCrMatrixGetIntegerCodePointForStringErr)
	}
	_r1 := appleffi.Call1(_cVYCbCrMatrixGetIntegerCodePointForStringSymbol, uintptr(yCbCrMatrixString))
	return int32(_r1), nil
}

// CVYCbCrMatrixGetIntegerCodePointForString returns the standard integer code point corresponding to the Core Video YCbCr matrix string that you specify.
//
// It panics if CVYCbCrMatrixGetIntegerCodePointForString is unavailable at run time;
// use [TryCVYCbCrMatrixGetIntegerCodePointForString] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVYCbCrMatrixGetIntegerCodePointForString(_:)
func CVYCbCrMatrixGetIntegerCodePointForString(yCbCrMatrixString corefoundation.CFStringRef) int32 {
	result, callErr := TryCVYCbCrMatrixGetIntegerCodePointForString(yCbCrMatrixString)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cVYCbCrMatrixGetStringForIntegerCodePointSymbol uintptr
var _cVYCbCrMatrixGetStringForIntegerCodePointErr error

// TryCVYCbCrMatrixGetStringForIntegerCodePoint is like [CVYCbCrMatrixGetStringForIntegerCodePoint] but returns an error
// instead of panicking if CVYCbCrMatrixGetStringForIntegerCodePoint is unavailable at run time.
func TryCVYCbCrMatrixGetStringForIntegerCodePoint(yCbCrMatrixCodePoint int32) (corefoundation.CFStringRef, error) {
	if _cVYCbCrMatrixGetStringForIntegerCodePointSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("CVYCbCrMatrixGetStringForIntegerCodePoint", "10.13", _cVYCbCrMatrixGetStringForIntegerCodePointErr)
	}
	_r1 := appleffi.Call1(_cVYCbCrMatrixGetStringForIntegerCodePointSymbol, uintptr(yCbCrMatrixCodePoint))
	return corefoundation.CFStringRef(_r1), nil
}

// CVYCbCrMatrixGetStringForIntegerCodePoint returns the Core Video YCbCr matrix string corresponding to the standard integer code point that you specify.
//
// It panics if CVYCbCrMatrixGetStringForIntegerCodePoint is unavailable at run time;
// use [TryCVYCbCrMatrixGetStringForIntegerCodePoint] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVYCbCrMatrixGetStringForIntegerCodePoint(_:)
func CVYCbCrMatrixGetStringForIntegerCodePoint(yCbCrMatrixCodePoint int32) corefoundation.CFStringRef {
	result, callErr := TryCVYCbCrMatrixGetStringForIntegerCodePoint(yCbCrMatrixCodePoint)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_cVBufferCopyAttachment, &_cVBufferCopyAttachmentErr, frameworkHandle, "CVBufferCopyAttachment", "12.0")
	registerFunc(&_cVBufferCopyAttachments, &_cVBufferCopyAttachmentsErr, frameworkHandle, "CVBufferCopyAttachments", "12.0")
	registerFunc(&_cVBufferGetAttachment, &_cVBufferGetAttachmentErr, frameworkHandle, "CVBufferGetAttachment", "10.4")
	registerFunc(&_cVBufferGetAttachments, &_cVBufferGetAttachmentsErr, frameworkHandle, "CVBufferGetAttachments", "10.4")
	registerFunc(&_cVBufferHasAttachment, &_cVBufferHasAttachmentErr, frameworkHandle, "CVBufferHasAttachment", "12.0")
	registerFunc(&_cVBufferPropagateAttachments, &_cVBufferPropagateAttachmentsErr, frameworkHandle, "CVBufferPropagateAttachments", "10.4")
	registerFunc(&_cVBufferRelease, &_cVBufferReleaseErr, frameworkHandle, "CVBufferRelease", "10.4")
	registerFunc(&_cVBufferRemoveAllAttachments, &_cVBufferRemoveAllAttachmentsErr, frameworkHandle, "CVBufferRemoveAllAttachments", "10.4")
	registerFunc(&_cVBufferRemoveAttachment, &_cVBufferRemoveAttachmentErr, frameworkHandle, "CVBufferRemoveAttachment", "10.4")
	registerFunc(&_cVBufferRetain, &_cVBufferRetainErr, frameworkHandle, "CVBufferRetain", "10.4")
	registerFunc(&_cVBufferSetAttachment, &_cVBufferSetAttachmentErr, frameworkHandle, "CVBufferSetAttachment", "10.4")
	registerFunc(&_cVBufferSetAttachments, &_cVBufferSetAttachmentsErr, frameworkHandle, "CVBufferSetAttachments", "10.4")
	registerSymbol(&_cVColorPrimariesGetIntegerCodePointForStringSymbol, &_cVColorPrimariesGetIntegerCodePointForStringErr, frameworkHandle, "CVColorPrimariesGetIntegerCodePointForString", "10.13")
	registerSymbol(&_cVColorPrimariesGetStringForIntegerCodePointSymbol, &_cVColorPrimariesGetStringForIntegerCodePointErr, frameworkHandle, "CVColorPrimariesGetStringForIntegerCodePoint", "10.13")
	registerSymbol(&_cVDisplayLinkCreateWithActiveCGDisplaysSymbol, &_cVDisplayLinkCreateWithActiveCGDisplaysErr, frameworkHandle, "CVDisplayLinkCreateWithActiveCGDisplays", "10.4")
	registerSymbol(&_cVDisplayLinkCreateWithCGDisplaySymbol, &_cVDisplayLinkCreateWithCGDisplayErr, frameworkHandle, "CVDisplayLinkCreateWithCGDisplay", "10.4")
	registerSymbol(&_cVDisplayLinkCreateWithCGDisplaysSymbol, &_cVDisplayLinkCreateWithCGDisplaysErr, frameworkHandle, "CVDisplayLinkCreateWithCGDisplays", "10.4")
	registerSymbol(&_cVDisplayLinkCreateWithOpenGLDisplayMaskSymbol, &_cVDisplayLinkCreateWithOpenGLDisplayMaskErr, frameworkHandle, "CVDisplayLinkCreateWithOpenGLDisplayMask", "10.4")
	registerFunc(&_cVDisplayLinkGetActualOutputVideoRefreshPeriod, &_cVDisplayLinkGetActualOutputVideoRefreshPeriodErr, frameworkHandle, "CVDisplayLinkGetActualOutputVideoRefreshPeriod", "10.4")
	registerFunc(&_cVDisplayLinkGetCurrentCGDisplay, &_cVDisplayLinkGetCurrentCGDisplayErr, frameworkHandle, "CVDisplayLinkGetCurrentCGDisplay", "10.4")
	registerFunc(&_cVDisplayLinkGetCurrentTime, &_cVDisplayLinkGetCurrentTimeErr, frameworkHandle, "CVDisplayLinkGetCurrentTime", "10.4")
	registerFunc(&_cVDisplayLinkGetNominalOutputVideoRefreshPeriod, &_cVDisplayLinkGetNominalOutputVideoRefreshPeriodErr, frameworkHandle, "CVDisplayLinkGetNominalOutputVideoRefreshPeriod", "10.4")
	registerFunc(&_cVDisplayLinkGetOutputVideoLatency, &_cVDisplayLinkGetOutputVideoLatencyErr, frameworkHandle, "CVDisplayLinkGetOutputVideoLatency", "10.4")
	registerSymbol(&_cVDisplayLinkGetTypeIDSymbol, &_cVDisplayLinkGetTypeIDErr, frameworkHandle, "CVDisplayLinkGetTypeID", "10.4")
	registerFunc(&_cVDisplayLinkIsRunning, &_cVDisplayLinkIsRunningErr, frameworkHandle, "CVDisplayLinkIsRunning", "10.4")
	registerFunc(&_cVDisplayLinkRelease, &_cVDisplayLinkReleaseErr, frameworkHandle, "CVDisplayLinkRelease", "10.4")
	registerFunc(&_cVDisplayLinkRetain, &_cVDisplayLinkRetainErr, frameworkHandle, "CVDisplayLinkRetain", "10.4")
	registerFunc(&_cVDisplayLinkSetCurrentCGDisplay, &_cVDisplayLinkSetCurrentCGDisplayErr, frameworkHandle, "CVDisplayLinkSetCurrentCGDisplay", "10.4")
	registerFunc(&_cVDisplayLinkSetCurrentCGDisplayFromOpenGLContext, &_cVDisplayLinkSetCurrentCGDisplayFromOpenGLContextErr, frameworkHandle, "CVDisplayLinkSetCurrentCGDisplayFromOpenGLContext", "10.4")
	registerFunc(&_cVDisplayLinkSetOutputCallback, &_cVDisplayLinkSetOutputCallbackErr, frameworkHandle, "CVDisplayLinkSetOutputCallback", "10.4")
	registerFunc(&_cVDisplayLinkSetOutputHandler, &_cVDisplayLinkSetOutputHandlerErr, frameworkHandle, "CVDisplayLinkSetOutputHandler", "10.4")
	registerFunc(&_cVDisplayLinkStart, &_cVDisplayLinkStartErr, frameworkHandle, "CVDisplayLinkStart", "10.4")
	registerFunc(&_cVDisplayLinkStop, &_cVDisplayLinkStopErr, frameworkHandle, "CVDisplayLinkStop", "10.4")
	registerFunc(&_cVDisplayLinkTranslateTime, &_cVDisplayLinkTranslateTimeErr, frameworkHandle, "CVDisplayLinkTranslateTime", "10.4")
	registerSymbol(&_cVGetCurrentHostTimeSymbol, &_cVGetCurrentHostTimeErr, frameworkHandle, "CVGetCurrentHostTime", "10.4")
	registerSymbol(&_cVGetHostClockFrequencySymbol, &_cVGetHostClockFrequencyErr, frameworkHandle, "CVGetHostClockFrequency", "10.4")
	registerSymbol(&_cVGetHostClockMinimumTimeDeltaSymbol, &_cVGetHostClockMinimumTimeDeltaErr, frameworkHandle, "CVGetHostClockMinimumTimeDelta", "10.4")
	registerSymbol(&_cVImageBufferCreateColorSpaceFromAttachmentsSymbol, &_cVImageBufferCreateColorSpaceFromAttachmentsErr, frameworkHandle, "CVImageBufferCreateColorSpaceFromAttachments", "10.8")
	registerFunc(&_cVImageBufferGetCleanRect, &_cVImageBufferGetCleanRectErr, frameworkHandle, "CVImageBufferGetCleanRect", "10.4")
	registerSymbol(&_cVImageBufferGetColorSpaceSymbol, &_cVImageBufferGetColorSpaceErr, frameworkHandle, "CVImageBufferGetColorSpace", "10.4")
	registerFunc(&_cVImageBufferGetDisplaySize, &_cVImageBufferGetDisplaySizeErr, frameworkHandle, "CVImageBufferGetDisplaySize", "10.4")
	registerFunc(&_cVImageBufferGetEncodedSize, &_cVImageBufferGetEncodedSizeErr, frameworkHandle, "CVImageBufferGetEncodedSize", "10.4")
	registerSymbol(&_cVImageBufferIsFlippedSymbol, &_cVImageBufferIsFlippedErr, frameworkHandle, "CVImageBufferIsFlipped", "10.4")
	registerSymbol(&_cVIsCompressedPixelFormatAvailableSymbol, &_cVIsCompressedPixelFormatAvailableErr, frameworkHandle, "CVIsCompressedPixelFormatAvailable", "12.0")
	registerFunc(&_cVMetalBufferCacheCreate, &_cVMetalBufferCacheCreateErr, frameworkHandle, "CVMetalBufferCacheCreate", "15.0")
	registerFunc(&_cVMetalBufferCacheCreateBufferFromImage, &_cVMetalBufferCacheCreateBufferFromImageErr, frameworkHandle, "CVMetalBufferCacheCreateBufferFromImage", "15.0")
	registerFunc(&_cVMetalBufferCacheFlush, &_cVMetalBufferCacheFlushErr, frameworkHandle, "CVMetalBufferCacheFlush", "15.0")
	registerSymbol(&_cVMetalBufferCacheGetTypeIDSymbol, &_cVMetalBufferCacheGetTypeIDErr, frameworkHandle, "CVMetalBufferCacheGetTypeID", "15.0")
	registerFunc(&_cVMetalBufferGetBuffer, &_cVMetalBufferGetBufferErr, frameworkHandle, "CVMetalBufferGetBuffer", "15.0")
	registerSymbol(&_cVMetalBufferGetTypeIDSymbol, &_cVMetalBufferGetTypeIDErr, frameworkHandle, "CVMetalBufferGetTypeID", "15.0")
	registerFunc(&_cVMetalTextureCacheCreate, &_cVMetalTextureCacheCreateErr, frameworkHandle, "CVMetalTextureCacheCreate", "10.11")
	registerFunc(&_cVMetalTextureCacheCreateTextureFromImage, &_cVMetalTextureCacheCreateTextureFromImageErr, frameworkHandle, "CVMetalTextureCacheCreateTextureFromImage", "10.11")
	registerFunc(&_cVMetalTextureCacheFlush, &_cVMetalTextureCacheFlushErr, frameworkHandle, "CVMetalTextureCacheFlush", "10.11")
	registerSymbol(&_cVMetalTextureCacheGetTypeIDSymbol, &_cVMetalTextureCacheGetTypeIDErr, frameworkHandle, "CVMetalTextureCacheGetTypeID", "10.11")
	registerFunc(&_cVMetalTextureGetCleanTexCoords, &_cVMetalTextureGetCleanTexCoordsErr, frameworkHandle, "CVMetalTextureGetCleanTexCoords", "10.11")
	registerFunc(&_cVMetalTextureGetTexture, &_cVMetalTextureGetTextureErr, frameworkHandle, "CVMetalTextureGetTexture", "10.11")
	registerSymbol(&_cVMetalTextureGetTypeIDSymbol, &_cVMetalTextureGetTypeIDErr, frameworkHandle, "CVMetalTextureGetTypeID", "10.11")
	registerSymbol(&_cVMetalTextureIsFlippedSymbol, &_cVMetalTextureIsFlippedErr, frameworkHandle, "CVMetalTextureIsFlipped", "10.11")
	registerSymbol(&_cVOpenGLBufferAttachSymbol, &_cVOpenGLBufferAttachErr, frameworkHandle, "CVOpenGLBufferAttach", "10.4")
	registerSymbol(&_cVOpenGLBufferCreateSymbol, &_cVOpenGLBufferCreateErr, frameworkHandle, "CVOpenGLBufferCreate", "10.4")
	registerSymbol(&_cVOpenGLBufferGetAttributesSymbol, &_cVOpenGLBufferGetAttributesErr, frameworkHandle, "CVOpenGLBufferGetAttributes", "10.4")
	registerSymbol(&_cVOpenGLBufferGetTypeIDSymbol, &_cVOpenGLBufferGetTypeIDErr, frameworkHandle, "CVOpenGLBufferGetTypeID", "10.4")
	registerSymbol(&_cVOpenGLBufferPoolCreateSymbol, &_cVOpenGLBufferPoolCreateErr, frameworkHandle, "CVOpenGLBufferPoolCreate", "10.4")
	registerFunc(&_cVOpenGLBufferPoolCreateOpenGLBuffer, &_cVOpenGLBufferPoolCreateOpenGLBufferErr, frameworkHandle, "CVOpenGLBufferPoolCreateOpenGLBuffer", "10.4")
	registerFunc(&_cVOpenGLBufferPoolGetAttributes, &_cVOpenGLBufferPoolGetAttributesErr, frameworkHandle, "CVOpenGLBufferPoolGetAttributes", "10.4")
	registerFunc(&_cVOpenGLBufferPoolGetOpenGLBufferAttributes, &_cVOpenGLBufferPoolGetOpenGLBufferAttributesErr, frameworkHandle, "CVOpenGLBufferPoolGetOpenGLBufferAttributes", "10.4")
	registerSymbol(&_cVOpenGLBufferPoolGetTypeIDSymbol, &_cVOpenGLBufferPoolGetTypeIDErr, frameworkHandle, "CVOpenGLBufferPoolGetTypeID", "10.4")
	registerFunc(&_cVOpenGLBufferPoolRelease, &_cVOpenGLBufferPoolReleaseErr, frameworkHandle, "CVOpenGLBufferPoolRelease", "10.4")
	registerFunc(&_cVOpenGLBufferPoolRetain, &_cVOpenGLBufferPoolRetainErr, frameworkHandle, "CVOpenGLBufferPoolRetain", "10.4")
	registerSymbol(&_cVOpenGLBufferReleaseSymbol, &_cVOpenGLBufferReleaseErr, frameworkHandle, "CVOpenGLBufferRelease", "10.4")
	registerSymbol(&_cVOpenGLBufferRetainSymbol, &_cVOpenGLBufferRetainErr, frameworkHandle, "CVOpenGLBufferRetain", "10.4")
	registerSymbol(&_cVOpenGLTextureCacheCreateSymbol, &_cVOpenGLTextureCacheCreateErr, frameworkHandle, "CVOpenGLTextureCacheCreate", "10.4")
	registerFunc(&_cVOpenGLTextureCacheCreateTextureFromImage, &_cVOpenGLTextureCacheCreateTextureFromImageErr, frameworkHandle, "CVOpenGLTextureCacheCreateTextureFromImage", "10.4")
	registerFunc(&_cVOpenGLTextureCacheFlush, &_cVOpenGLTextureCacheFlushErr, frameworkHandle, "CVOpenGLTextureCacheFlush", "10.4")
	registerSymbol(&_cVOpenGLTextureCacheGetTypeIDSymbol, &_cVOpenGLTextureCacheGetTypeIDErr, frameworkHandle, "CVOpenGLTextureCacheGetTypeID", "10.4")
	registerFunc(&_cVOpenGLTextureCacheRelease, &_cVOpenGLTextureCacheReleaseErr, frameworkHandle, "CVOpenGLTextureCacheRelease", "10.4")
	registerFunc(&_cVOpenGLTextureCacheRetain, &_cVOpenGLTextureCacheRetainErr, frameworkHandle, "CVOpenGLTextureCacheRetain", "10.4")
	registerSymbol(&_cVOpenGLTextureGetCleanTexCoordsSymbol, &_cVOpenGLTextureGetCleanTexCoordsErr, frameworkHandle, "CVOpenGLTextureGetCleanTexCoords", "10.4")
	registerSymbol(&_cVOpenGLTextureGetNameSymbol, &_cVOpenGLTextureGetNameErr, frameworkHandle, "CVOpenGLTextureGetName", "10.4")
	registerSymbol(&_cVOpenGLTextureGetTargetSymbol, &_cVOpenGLTextureGetTargetErr, frameworkHandle, "CVOpenGLTextureGetTarget", "10.4")
	registerSymbol(&_cVOpenGLTextureGetTypeIDSymbol, &_cVOpenGLTextureGetTypeIDErr, frameworkHandle, "CVOpenGLTextureGetTypeID", "10.4")
	registerSymbol(&_cVOpenGLTextureIsFlippedSymbol, &_cVOpenGLTextureIsFlippedErr, frameworkHandle, "CVOpenGLTextureIsFlipped", "10.4")
	registerSymbol(&_cVOpenGLTextureReleaseSymbol, &_cVOpenGLTextureReleaseErr, frameworkHandle, "CVOpenGLTextureRelease", "10.4")
	registerSymbol(&_cVOpenGLTextureRetainSymbol, &_cVOpenGLTextureRetainErr, frameworkHandle, "CVOpenGLTextureRetain", "10.4")
	registerSymbol(&_cVPixelBufferCopyCreationAttributesSymbol, &_cVPixelBufferCopyCreationAttributesErr, frameworkHandle, "CVPixelBufferCopyCreationAttributes", "12.0")
	registerSymbol(&_cVPixelBufferCreateSymbol, &_cVPixelBufferCreateErr, frameworkHandle, "CVPixelBufferCreate", "10.4")
	registerSymbol(&_cVPixelBufferCreateResolvedAttributesDictionarySymbol, &_cVPixelBufferCreateResolvedAttributesDictionaryErr, frameworkHandle, "CVPixelBufferCreateResolvedAttributesDictionary", "10.4")
	registerFunc(&_cVPixelBufferCreateWithBytes, &_cVPixelBufferCreateWithBytesErr, frameworkHandle, "CVPixelBufferCreateWithBytes", "10.4")
	registerSymbol(&_cVPixelBufferCreateWithIOSurfaceSymbol, &_cVPixelBufferCreateWithIOSurfaceErr, frameworkHandle, "CVPixelBufferCreateWithIOSurface", "10.6")
	registerFunc(&_cVPixelBufferCreateWithPlanarBytes, &_cVPixelBufferCreateWithPlanarBytesErr, frameworkHandle, "CVPixelBufferCreateWithPlanarBytes", "10.4")
	registerSymbol(&_cVPixelBufferFillExtendedPixelsSymbol, &_cVPixelBufferFillExtendedPixelsErr, frameworkHandle, "CVPixelBufferFillExtendedPixels", "10.4")
	registerSymbol(&_cVPixelBufferGetBaseAddressSymbol, &_cVPixelBufferGetBaseAddressErr, frameworkHandle, "CVPixelBufferGetBaseAddress", "10.4")
	registerSymbol(&_cVPixelBufferGetBaseAddressOfPlaneSymbol, &_cVPixelBufferGetBaseAddressOfPlaneErr, frameworkHandle, "CVPixelBufferGetBaseAddressOfPlane", "10.4")
	registerSymbol(&_cVPixelBufferGetBytesPerRowSymbol, &_cVPixelBufferGetBytesPerRowErr, frameworkHandle, "CVPixelBufferGetBytesPerRow", "10.4")
	registerSymbol(&_cVPixelBufferGetBytesPerRowOfPlaneSymbol, &_cVPixelBufferGetBytesPerRowOfPlaneErr, frameworkHandle, "CVPixelBufferGetBytesPerRowOfPlane", "10.4")
	registerSymbol(&_cVPixelBufferGetDataSizeSymbol, &_cVPixelBufferGetDataSizeErr, frameworkHandle, "CVPixelBufferGetDataSize", "10.4")
	registerSymbol(&_cVPixelBufferGetExtendedPixelsSymbol, &_cVPixelBufferGetExtendedPixelsErr, frameworkHandle, "CVPixelBufferGetExtendedPixels", "10.4")
	registerSymbol(&_cVPixelBufferGetHeightSymbol, &_cVPixelBufferGetHeightErr, frameworkHandle, "CVPixelBufferGetHeight", "10.4")
	registerSymbol(&_cVPixelBufferGetHeightOfPlaneSymbol, &_cVPixelBufferGetHeightOfPlaneErr, frameworkHandle, "CVPixelBufferGetHeightOfPlane", "10.4")
	registerSymbol(&_cVPixelBufferGetIOSurfaceSymbol, &_cVPixelBufferGetIOSurfaceErr, frameworkHandle, "CVPixelBufferGetIOSurface", "10.6")
	registerSymbol(&_cVPixelBufferGetPixelFormatTypeSymbol, &_cVPixelBufferGetPixelFormatTypeErr, frameworkHandle, "CVPixelBufferGetPixelFormatType", "10.4")
	registerSymbol(&_cVPixelBufferGetPlaneCountSymbol, &_cVPixelBufferGetPlaneCountErr, frameworkHandle, "CVPixelBufferGetPlaneCount", "10.4")
	registerSymbol(&_cVPixelBufferGetTypeIDSymbol, &_cVPixelBufferGetTypeIDErr, frameworkHandle, "CVPixelBufferGetTypeID", "10.4")
	registerSymbol(&_cVPixelBufferGetWidthSymbol, &_cVPixelBufferGetWidthErr, frameworkHandle, "CVPixelBufferGetWidth", "10.4")
	registerSymbol(&_cVPixelBufferGetWidthOfPlaneSymbol, &_cVPixelBufferGetWidthOfPlaneErr, frameworkHandle, "CVPixelBufferGetWidthOfPlane", "10.4")
	registerSymbol(&_cVPixelBufferIsCompatibleWithAttributesSymbol, &_cVPixelBufferIsCompatibleWithAttributesErr, frameworkHandle, "CVPixelBufferIsCompatibleWithAttributes", "10.4")
	registerSymbol(&_cVPixelBufferIsPlanarSymbol, &_cVPixelBufferIsPlanarErr, frameworkHandle, "CVPixelBufferIsPlanar", "10.4")
	registerSymbol(&_cVPixelBufferLockBaseAddressSymbol, &_cVPixelBufferLockBaseAddressErr, frameworkHandle, "CVPixelBufferLockBaseAddress", "10.4")
	registerSymbol(&_cVPixelBufferPoolCreateSymbol, &_cVPixelBufferPoolCreateErr, frameworkHandle, "CVPixelBufferPoolCreate", "10.4")
	registerFunc(&_cVPixelBufferPoolCreatePixelBuffer, &_cVPixelBufferPoolCreatePixelBufferErr, frameworkHandle, "CVPixelBufferPoolCreatePixelBuffer", "10.4")
	registerFunc(&_cVPixelBufferPoolCreatePixelBufferWithAuxAttributes, &_cVPixelBufferPoolCreatePixelBufferWithAuxAttributesErr, frameworkHandle, "CVPixelBufferPoolCreatePixelBufferWithAuxAttributes", "10.7")
	registerFunc(&_cVPixelBufferPoolFlush, &_cVPixelBufferPoolFlushErr, frameworkHandle, "CVPixelBufferPoolFlush", "10.4")
	registerFunc(&_cVPixelBufferPoolGetAttributes, &_cVPixelBufferPoolGetAttributesErr, frameworkHandle, "CVPixelBufferPoolGetAttributes", "10.4")
	registerFunc(&_cVPixelBufferPoolGetPixelBufferAttributes, &_cVPixelBufferPoolGetPixelBufferAttributesErr, frameworkHandle, "CVPixelBufferPoolGetPixelBufferAttributes", "10.4")
	registerSymbol(&_cVPixelBufferPoolGetTypeIDSymbol, &_cVPixelBufferPoolGetTypeIDErr, frameworkHandle, "CVPixelBufferPoolGetTypeID", "10.4")
	registerFunc(&_cVPixelBufferPoolRelease, &_cVPixelBufferPoolReleaseErr, frameworkHandle, "CVPixelBufferPoolRelease", "10.4")
	registerFunc(&_cVPixelBufferPoolRetain, &_cVPixelBufferPoolRetainErr, frameworkHandle, "CVPixelBufferPoolRetain", "10.4")
	registerSymbol(&_cVPixelBufferReleaseSymbol, &_cVPixelBufferReleaseErr, frameworkHandle, "CVPixelBufferRelease", "10.4")
	registerSymbol(&_cVPixelBufferRetainSymbol, &_cVPixelBufferRetainErr, frameworkHandle, "CVPixelBufferRetain", "10.4")
	registerSymbol(&_cVPixelBufferUnlockBaseAddressSymbol, &_cVPixelBufferUnlockBaseAddressErr, frameworkHandle, "CVPixelBufferUnlockBaseAddress", "10.4")
	registerSymbol(&_cVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypesSymbol, &_cVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypesErr, frameworkHandle, "CVPixelFormatDescriptionArrayCreateWithAllPixelFormatTypes", "10.4")
	registerSymbol(&_cVPixelFormatDescriptionCreateWithPixelFormatTypeSymbol, &_cVPixelFormatDescriptionCreateWithPixelFormatTypeErr, frameworkHandle, "CVPixelFormatDescriptionCreateWithPixelFormatType", "10.4")
	registerSymbol(&_cVPixelFormatDescriptionRegisterDescriptionWithPixelFormatTypeSymbol, &_cVPixelFormatDescriptionRegisterDescriptionWithPixelFormatTypeErr, frameworkHandle, "CVPixelFormatDescriptionRegisterDescriptionWithPixelFormatType", "10.4")
	registerSymbol(&_cVPixelFormatTypeCopyFourCharCodeStringSymbol, &_cVPixelFormatTypeCopyFourCharCodeStringErr, frameworkHandle, "CVPixelFormatTypeCopyFourCharCodeString", "26.0")
	registerSymbol(&_cVTransferFunctionGetIntegerCodePointForStringSymbol, &_cVTransferFunctionGetIntegerCodePointForStringErr, frameworkHandle, "CVTransferFunctionGetIntegerCodePointForString", "10.13")
	registerSymbol(&_cVTransferFunctionGetStringForIntegerCodePointSymbol, &_cVTransferFunctionGetStringForIntegerCodePointErr, frameworkHandle, "CVTransferFunctionGetStringForIntegerCodePoint", "10.13")
	registerSymbol(&_cVYCbCrMatrixGetIntegerCodePointForStringSymbol, &_cVYCbCrMatrixGetIntegerCodePointForStringErr, frameworkHandle, "CVYCbCrMatrixGetIntegerCodePointForString", "10.13")
	registerSymbol(&_cVYCbCrMatrixGetStringForIntegerCodePointSymbol, &_cVYCbCrMatrixGetStringForIntegerCodePointErr, frameworkHandle, "CVYCbCrMatrixGetStringForIntegerCodePoint", "10.13")
}
