// Code generated from Apple documentation for JavaScriptCore. DO NOT EDIT.

package javascriptcore

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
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
		return fmt.Sprintf("JavaScriptCore: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("JavaScriptCore: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("JavaScriptCore: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("JavaScriptCore: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in JavaScriptCore, whether or not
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
		return 0, fmt.Errorf("JavaScriptCore: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// BindFunc binds the JavaScriptCore symbol name into fptr, which must be a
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
			err = fmt.Errorf("JavaScriptCore: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _jSBigIntCreateWithDouble func(ctx JSContextRef, value float64, exception *JSValueRef) JSValueRef
var _jSBigIntCreateWithDoubleErr error

// TryJSBigIntCreateWithDouble is like [JSBigIntCreateWithDouble] but returns an error
// instead of panicking if JSBigIntCreateWithDouble is unavailable at run time.
func TryJSBigIntCreateWithDouble(ctx JSContextRef, value float64, exception *JSValueRef) (JSValueRef, error) {
	if _jSBigIntCreateWithDouble == nil {
		return *new(JSValueRef), symbolCallError("JSBigIntCreateWithDouble", "15.0", _jSBigIntCreateWithDoubleErr)
	}
	return _jSBigIntCreateWithDouble(ctx, value, exception), nil
}

// JSBigIntCreateWithDouble.
//
// It panics if JSBigIntCreateWithDouble is unavailable at run time;
// use [TryJSBigIntCreateWithDouble] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSBigIntCreateWithDouble(_:_:_:)
func JSBigIntCreateWithDouble(ctx JSContextRef, value float64, exception *JSValueRef) JSValueRef {
	result, callErr := TryJSBigIntCreateWithDouble(ctx, value, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSBigIntCreateWithInt64 func(ctx JSContextRef, integer int64, exception *JSValueRef) JSValueRef
var _jSBigIntCreateWithInt64Err error

// TryJSBigIntCreateWithInt64 is like [JSBigIntCreateWithInt64] but returns an error
// instead of panicking if JSBigIntCreateWithInt64 is unavailable at run time.
func TryJSBigIntCreateWithInt64(ctx JSContextRef, integer int64, exception *JSValueRef) (JSValueRef, error) {
	if _jSBigIntCreateWithInt64 == nil {
		return *new(JSValueRef), symbolCallError("JSBigIntCreateWithInt64", "15.0", _jSBigIntCreateWithInt64Err)
	}
	return _jSBigIntCreateWithInt64(ctx, integer, exception), nil
}

// JSBigIntCreateWithInt64.
//
// It panics if JSBigIntCreateWithInt64 is unavailable at run time;
// use [TryJSBigIntCreateWithInt64] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSBigIntCreateWithInt64(_:_:_:)
func JSBigIntCreateWithInt64(ctx JSContextRef, integer int64, exception *JSValueRef) JSValueRef {
	result, callErr := TryJSBigIntCreateWithInt64(ctx, integer, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSBigIntCreateWithString func(ctx JSContextRef, string_ JSStringRef, exception *JSValueRef) JSValueRef
var _jSBigIntCreateWithStringErr error

// TryJSBigIntCreateWithString is like [JSBigIntCreateWithString] but returns an error
// instead of panicking if JSBigIntCreateWithString is unavailable at run time.
func TryJSBigIntCreateWithString(ctx JSContextRef, string_ JSStringRef, exception *JSValueRef) (JSValueRef, error) {
	if _jSBigIntCreateWithString == nil {
		return *new(JSValueRef), symbolCallError("JSBigIntCreateWithString", "15.0", _jSBigIntCreateWithStringErr)
	}
	return _jSBigIntCreateWithString(ctx, string_, exception), nil
}

// JSBigIntCreateWithString.
//
// It panics if JSBigIntCreateWithString is unavailable at run time;
// use [TryJSBigIntCreateWithString] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSBigIntCreateWithString(_:_:_:)
func JSBigIntCreateWithString(ctx JSContextRef, string_ JSStringRef, exception *JSValueRef) JSValueRef {
	result, callErr := TryJSBigIntCreateWithString(ctx, string_, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSBigIntCreateWithUInt64 func(ctx JSContextRef, integer uint64, exception *JSValueRef) JSValueRef
var _jSBigIntCreateWithUInt64Err error

// TryJSBigIntCreateWithUInt64 is like [JSBigIntCreateWithUInt64] but returns an error
// instead of panicking if JSBigIntCreateWithUInt64 is unavailable at run time.
func TryJSBigIntCreateWithUInt64(ctx JSContextRef, integer uint64, exception *JSValueRef) (JSValueRef, error) {
	if _jSBigIntCreateWithUInt64 == nil {
		return *new(JSValueRef), symbolCallError("JSBigIntCreateWithUInt64", "15.0", _jSBigIntCreateWithUInt64Err)
	}
	return _jSBigIntCreateWithUInt64(ctx, integer, exception), nil
}

// JSBigIntCreateWithUInt64.
//
// It panics if JSBigIntCreateWithUInt64 is unavailable at run time;
// use [TryJSBigIntCreateWithUInt64] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSBigIntCreateWithUInt64(_:_:_:)
func JSBigIntCreateWithUInt64(ctx JSContextRef, integer uint64, exception *JSValueRef) JSValueRef {
	result, callErr := TryJSBigIntCreateWithUInt64(ctx, integer, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSCheckScriptSyntax func(ctx JSContextRef, script JSStringRef, sourceURL JSStringRef, startingLineNumber int32, exception *JSValueRef) bool
var _jSCheckScriptSyntaxErr error

// TryJSCheckScriptSyntax is like [JSCheckScriptSyntax] but returns an error
// instead of panicking if JSCheckScriptSyntax is unavailable at run time.
func TryJSCheckScriptSyntax(ctx JSContextRef, script JSStringRef, sourceURL JSStringRef, startingLineNumber int32, exception *JSValueRef) (bool, error) {
	if _jSCheckScriptSyntax == nil {
		return false, symbolCallError("JSCheckScriptSyntax", "10.5", _jSCheckScriptSyntaxErr)
	}
	return _jSCheckScriptSyntax(ctx, script, sourceURL, startingLineNumber, exception), nil
}

// JSCheckScriptSyntax checks for syntax errors in a string of JavaScript.
//
// It panics if JSCheckScriptSyntax is unavailable at run time;
// use [TryJSCheckScriptSyntax] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSCheckScriptSyntax(_:_:_:_:_:)
func JSCheckScriptSyntax(ctx JSContextRef, script JSStringRef, sourceURL JSStringRef, startingLineNumber int32, exception *JSValueRef) bool {
	result, callErr := TryJSCheckScriptSyntax(ctx, script, sourceURL, startingLineNumber, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSClassCreate func(definition *JSClassDefinition) JSClassRef
var _jSClassCreateErr error

// TryJSClassCreate is like [JSClassCreate] but returns an error
// instead of panicking if JSClassCreate is unavailable at run time.
func TryJSClassCreate(definition *JSClassDefinition) (JSClassRef, error) {
	if _jSClassCreate == nil {
		return *new(JSClassRef), symbolCallError("JSClassCreate", "10.5", _jSClassCreateErr)
	}
	return _jSClassCreate(definition), nil
}

// JSClassCreate creates a JavaScript class.
//
// It panics if JSClassCreate is unavailable at run time;
// use [TryJSClassCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSClassCreate(_:)
func JSClassCreate(definition *JSClassDefinition) JSClassRef {
	result, callErr := TryJSClassCreate(definition)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSClassRelease func(jsClass JSClassRef)
var _jSClassReleaseErr error

// TryJSClassRelease is like [JSClassRelease] but returns an error
// instead of panicking if JSClassRelease is unavailable at run time.
func TryJSClassRelease(jsClass JSClassRef) error {
	if _jSClassRelease == nil {
		return symbolCallError("JSClassRelease", "10.5", _jSClassReleaseErr)
	}
	_jSClassRelease(jsClass)
	return nil
}

// JSClassRelease releases a JavaScript class.
//
// It panics if JSClassRelease is unavailable at run time;
// use [TryJSClassRelease] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSClassRelease(_:)
func JSClassRelease(jsClass JSClassRef) {
	if callErr := TryJSClassRelease(jsClass); callErr != nil {
		panic(callErr)
	}
}

var _jSClassRetain func(jsClass JSClassRef) JSClassRef
var _jSClassRetainErr error

// TryJSClassRetain is like [JSClassRetain] but returns an error
// instead of panicking if JSClassRetain is unavailable at run time.
func TryJSClassRetain(jsClass JSClassRef) (JSClassRef, error) {
	if _jSClassRetain == nil {
		return *new(JSClassRef), symbolCallError("JSClassRetain", "10.5", _jSClassRetainErr)
	}
	return _jSClassRetain(jsClass), nil
}

// JSClassRetain retains a JavaScript class.
//
// It panics if JSClassRetain is unavailable at run time;
// use [TryJSClassRetain] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSClassRetain(_:)
func JSClassRetain(jsClass JSClassRef) JSClassRef {
	result, callErr := TryJSClassRetain(jsClass)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSContextGetGlobalContext func(ctx JSContextRef) JSGlobalContextRef
var _jSContextGetGlobalContextErr error

// TryJSContextGetGlobalContext is like [JSContextGetGlobalContext] but returns an error
// instead of panicking if JSContextGetGlobalContext is unavailable at run time.
func TryJSContextGetGlobalContext(ctx JSContextRef) (JSGlobalContextRef, error) {
	if _jSContextGetGlobalContext == nil {
		return *new(JSGlobalContextRef), symbolCallError("JSContextGetGlobalContext", "10.7", _jSContextGetGlobalContextErr)
	}
	return _jSContextGetGlobalContext(ctx), nil
}

// JSContextGetGlobalContext gets the global context of a JavaScript execution context.
//
// It panics if JSContextGetGlobalContext is unavailable at run time;
// use [TryJSContextGetGlobalContext] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSContextGetGlobalContext(_:)
func JSContextGetGlobalContext(ctx JSContextRef) JSGlobalContextRef {
	result, callErr := TryJSContextGetGlobalContext(ctx)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSContextGetGlobalObject func(ctx JSContextRef) JSObjectRef
var _jSContextGetGlobalObjectErr error

// TryJSContextGetGlobalObject is like [JSContextGetGlobalObject] but returns an error
// instead of panicking if JSContextGetGlobalObject is unavailable at run time.
func TryJSContextGetGlobalObject(ctx JSContextRef) (JSObjectRef, error) {
	if _jSContextGetGlobalObject == nil {
		return *new(JSObjectRef), symbolCallError("JSContextGetGlobalObject", "10.5", _jSContextGetGlobalObjectErr)
	}
	return _jSContextGetGlobalObject(ctx), nil
}

// JSContextGetGlobalObject gets the global object of a JavaScript execution context.
//
// It panics if JSContextGetGlobalObject is unavailable at run time;
// use [TryJSContextGetGlobalObject] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSContextGetGlobalObject(_:)
func JSContextGetGlobalObject(ctx JSContextRef) JSObjectRef {
	result, callErr := TryJSContextGetGlobalObject(ctx)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSContextGetGroup func(ctx JSContextRef) JSContextGroupRef
var _jSContextGetGroupErr error

// TryJSContextGetGroup is like [JSContextGetGroup] but returns an error
// instead of panicking if JSContextGetGroup is unavailable at run time.
func TryJSContextGetGroup(ctx JSContextRef) (JSContextGroupRef, error) {
	if _jSContextGetGroup == nil {
		return *new(JSContextGroupRef), symbolCallError("JSContextGetGroup", "10.6", _jSContextGetGroupErr)
	}
	return _jSContextGetGroup(ctx), nil
}

// JSContextGetGroup gets the context group that a JavaScript execution context belongs to.
//
// It panics if JSContextGetGroup is unavailable at run time;
// use [TryJSContextGetGroup] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSContextGetGroup(_:)
func JSContextGetGroup(ctx JSContextRef) JSContextGroupRef {
	result, callErr := TryJSContextGetGroup(ctx)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSContextGroupCreate func() JSContextGroupRef
var _jSContextGroupCreateErr error

// TryJSContextGroupCreate is like [JSContextGroupCreate] but returns an error
// instead of panicking if JSContextGroupCreate is unavailable at run time.
func TryJSContextGroupCreate() (JSContextGroupRef, error) {
	if _jSContextGroupCreate == nil {
		return *new(JSContextGroupRef), symbolCallError("JSContextGroupCreate", "10.6", _jSContextGroupCreateErr)
	}
	return _jSContextGroupCreate(), nil
}

// JSContextGroupCreate creates a JavaScript context group.
//
// It panics if JSContextGroupCreate is unavailable at run time;
// use [TryJSContextGroupCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSContextGroupCreate()
func JSContextGroupCreate() JSContextGroupRef {
	result, callErr := TryJSContextGroupCreate()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSContextGroupRelease func(group JSContextGroupRef)
var _jSContextGroupReleaseErr error

// TryJSContextGroupRelease is like [JSContextGroupRelease] but returns an error
// instead of panicking if JSContextGroupRelease is unavailable at run time.
func TryJSContextGroupRelease(group JSContextGroupRef) error {
	if _jSContextGroupRelease == nil {
		return symbolCallError("JSContextGroupRelease", "10.6", _jSContextGroupReleaseErr)
	}
	_jSContextGroupRelease(group)
	return nil
}

// JSContextGroupRelease releases a JavaScript context group.
//
// It panics if JSContextGroupRelease is unavailable at run time;
// use [TryJSContextGroupRelease] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSContextGroupRelease(_:)
func JSContextGroupRelease(group JSContextGroupRef) {
	if callErr := TryJSContextGroupRelease(group); callErr != nil {
		panic(callErr)
	}
}

var _jSContextGroupRetain func(group JSContextGroupRef) JSContextGroupRef
var _jSContextGroupRetainErr error

// TryJSContextGroupRetain is like [JSContextGroupRetain] but returns an error
// instead of panicking if JSContextGroupRetain is unavailable at run time.
func TryJSContextGroupRetain(group JSContextGroupRef) (JSContextGroupRef, error) {
	if _jSContextGroupRetain == nil {
		return *new(JSContextGroupRef), symbolCallError("JSContextGroupRetain", "10.6", _jSContextGroupRetainErr)
	}
	return _jSContextGroupRetain(group), nil
}

// JSContextGroupRetain retains a JavaScript context group.
//
// It panics if JSContextGroupRetain is unavailable at run time;
// use [TryJSContextGroupRetain] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSContextGroupRetain(_:)
func JSContextGroupRetain(group JSContextGroupRef) JSContextGroupRef {
	result, callErr := TryJSContextGroupRetain(group)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSEvaluateScript func(ctx JSContextRef, script JSStringRef, thisObject JSObjectRef, sourceURL JSStringRef, startingLineNumber int32, exception *JSValueRef) JSValueRef
var _jSEvaluateScriptErr error

// TryJSEvaluateScript is like [JSEvaluateScript] but returns an error
// instead of panicking if JSEvaluateScript is unavailable at run time.
func TryJSEvaluateScript(ctx JSContextRef, script JSStringRef, thisObject JSObjectRef, sourceURL JSStringRef, startingLineNumber int32, exception *JSValueRef) (JSValueRef, error) {
	if _jSEvaluateScript == nil {
		return *new(JSValueRef), symbolCallError("JSEvaluateScript", "10.5", _jSEvaluateScriptErr)
	}
	return _jSEvaluateScript(ctx, script, thisObject, sourceURL, startingLineNumber, exception), nil
}

// JSEvaluateScript evaluates a string of JavaScript.
//
// It panics if JSEvaluateScript is unavailable at run time;
// use [TryJSEvaluateScript] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSEvaluateScript(_:_:_:_:_:_:)
func JSEvaluateScript(ctx JSContextRef, script JSStringRef, thisObject JSObjectRef, sourceURL JSStringRef, startingLineNumber int32, exception *JSValueRef) JSValueRef {
	result, callErr := TryJSEvaluateScript(ctx, script, thisObject, sourceURL, startingLineNumber, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSGarbageCollect func(ctx JSContextRef)
var _jSGarbageCollectErr error

// TryJSGarbageCollect is like [JSGarbageCollect] but returns an error
// instead of panicking if JSGarbageCollect is unavailable at run time.
func TryJSGarbageCollect(ctx JSContextRef) error {
	if _jSGarbageCollect == nil {
		return symbolCallError("JSGarbageCollect", "10.5", _jSGarbageCollectErr)
	}
	_jSGarbageCollect(ctx)
	return nil
}

// JSGarbageCollect performs a JavaScript garbage collection.
//
// It panics if JSGarbageCollect is unavailable at run time;
// use [TryJSGarbageCollect] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSGarbageCollect(_:)
func JSGarbageCollect(ctx JSContextRef) {
	if callErr := TryJSGarbageCollect(ctx); callErr != nil {
		panic(callErr)
	}
}

var _jSGlobalContextCopyName func(ctx JSGlobalContextRef) JSStringRef
var _jSGlobalContextCopyNameErr error

// TryJSGlobalContextCopyName is like [JSGlobalContextCopyName] but returns an error
// instead of panicking if JSGlobalContextCopyName is unavailable at run time.
func TryJSGlobalContextCopyName(ctx JSGlobalContextRef) (JSStringRef, error) {
	if _jSGlobalContextCopyName == nil {
		return *new(JSStringRef), symbolCallError("JSGlobalContextCopyName", "10.10", _jSGlobalContextCopyNameErr)
	}
	return _jSGlobalContextCopyName(ctx), nil
}

// JSGlobalContextCopyName gets a copy of the name of a context.
//
// It panics if JSGlobalContextCopyName is unavailable at run time;
// use [TryJSGlobalContextCopyName] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSGlobalContextCopyName(_:)
func JSGlobalContextCopyName(ctx JSGlobalContextRef) JSStringRef {
	result, callErr := TryJSGlobalContextCopyName(ctx)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSGlobalContextCreate func(globalObjectClass JSClassRef) JSGlobalContextRef
var _jSGlobalContextCreateErr error

// TryJSGlobalContextCreate is like [JSGlobalContextCreate] but returns an error
// instead of panicking if JSGlobalContextCreate is unavailable at run time.
func TryJSGlobalContextCreate(globalObjectClass JSClassRef) (JSGlobalContextRef, error) {
	if _jSGlobalContextCreate == nil {
		return *new(JSGlobalContextRef), symbolCallError("JSGlobalContextCreate", "10.5", _jSGlobalContextCreateErr)
	}
	return _jSGlobalContextCreate(globalObjectClass), nil
}

// JSGlobalContextCreate creates a global JavaScript execution context.
//
// It panics if JSGlobalContextCreate is unavailable at run time;
// use [TryJSGlobalContextCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSGlobalContextCreate(_:)
func JSGlobalContextCreate(globalObjectClass JSClassRef) JSGlobalContextRef {
	result, callErr := TryJSGlobalContextCreate(globalObjectClass)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSGlobalContextCreateInGroup func(group JSContextGroupRef, globalObjectClass JSClassRef) JSGlobalContextRef
var _jSGlobalContextCreateInGroupErr error

// TryJSGlobalContextCreateInGroup is like [JSGlobalContextCreateInGroup] but returns an error
// instead of panicking if JSGlobalContextCreateInGroup is unavailable at run time.
func TryJSGlobalContextCreateInGroup(group JSContextGroupRef, globalObjectClass JSClassRef) (JSGlobalContextRef, error) {
	if _jSGlobalContextCreateInGroup == nil {
		return *new(JSGlobalContextRef), symbolCallError("JSGlobalContextCreateInGroup", "10.6", _jSGlobalContextCreateInGroupErr)
	}
	return _jSGlobalContextCreateInGroup(group, globalObjectClass), nil
}

// JSGlobalContextCreateInGroup creates a global JavaScript execution context in the provided context group.
//
// It panics if JSGlobalContextCreateInGroup is unavailable at run time;
// use [TryJSGlobalContextCreateInGroup] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSGlobalContextCreateInGroup(_:_:)
func JSGlobalContextCreateInGroup(group JSContextGroupRef, globalObjectClass JSClassRef) JSGlobalContextRef {
	result, callErr := TryJSGlobalContextCreateInGroup(group, globalObjectClass)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSGlobalContextIsInspectable func(ctx JSGlobalContextRef) bool
var _jSGlobalContextIsInspectableErr error

// TryJSGlobalContextIsInspectable is like [JSGlobalContextIsInspectable] but returns an error
// instead of panicking if JSGlobalContextIsInspectable is unavailable at run time.
func TryJSGlobalContextIsInspectable(ctx JSGlobalContextRef) (bool, error) {
	if _jSGlobalContextIsInspectable == nil {
		return false, symbolCallError("JSGlobalContextIsInspectable", "13.3", _jSGlobalContextIsInspectableErr)
	}
	return _jSGlobalContextIsInspectable(ctx), nil
}

// JSGlobalContextIsInspectable returns a Boolean value that indicates whether the JavaScript context is inspectable.
//
// It panics if JSGlobalContextIsInspectable is unavailable at run time;
// use [TryJSGlobalContextIsInspectable] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSGlobalContextIsInspectable(_:)
func JSGlobalContextIsInspectable(ctx JSGlobalContextRef) bool {
	result, callErr := TryJSGlobalContextIsInspectable(ctx)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSGlobalContextRelease func(ctx JSGlobalContextRef)
var _jSGlobalContextReleaseErr error

// TryJSGlobalContextRelease is like [JSGlobalContextRelease] but returns an error
// instead of panicking if JSGlobalContextRelease is unavailable at run time.
func TryJSGlobalContextRelease(ctx JSGlobalContextRef) error {
	if _jSGlobalContextRelease == nil {
		return symbolCallError("JSGlobalContextRelease", "10.5", _jSGlobalContextReleaseErr)
	}
	_jSGlobalContextRelease(ctx)
	return nil
}

// JSGlobalContextRelease releases a global JavaScript execution context.
//
// It panics if JSGlobalContextRelease is unavailable at run time;
// use [TryJSGlobalContextRelease] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSGlobalContextRelease(_:)
func JSGlobalContextRelease(ctx JSGlobalContextRef) {
	if callErr := TryJSGlobalContextRelease(ctx); callErr != nil {
		panic(callErr)
	}
}

var _jSGlobalContextRetain func(ctx JSGlobalContextRef) JSGlobalContextRef
var _jSGlobalContextRetainErr error

// TryJSGlobalContextRetain is like [JSGlobalContextRetain] but returns an error
// instead of panicking if JSGlobalContextRetain is unavailable at run time.
func TryJSGlobalContextRetain(ctx JSGlobalContextRef) (JSGlobalContextRef, error) {
	if _jSGlobalContextRetain == nil {
		return *new(JSGlobalContextRef), symbolCallError("JSGlobalContextRetain", "10.5", _jSGlobalContextRetainErr)
	}
	return _jSGlobalContextRetain(ctx), nil
}

// JSGlobalContextRetain retains a global JavaScript execution context.
//
// It panics if JSGlobalContextRetain is unavailable at run time;
// use [TryJSGlobalContextRetain] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSGlobalContextRetain(_:)
func JSGlobalContextRetain(ctx JSGlobalContextRef) JSGlobalContextRef {
	result, callErr := TryJSGlobalContextRetain(ctx)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSGlobalContextSetInspectable func(ctx JSGlobalContextRef, inspectable bool)
var _jSGlobalContextSetInspectableErr error

// TryJSGlobalContextSetInspectable is like [JSGlobalContextSetInspectable] but returns an error
// instead of panicking if JSGlobalContextSetInspectable is unavailable at run time.
func TryJSGlobalContextSetInspectable(ctx JSGlobalContextRef, inspectable bool) error {
	if _jSGlobalContextSetInspectable == nil {
		return symbolCallError("JSGlobalContextSetInspectable", "13.3", _jSGlobalContextSetInspectableErr)
	}
	_jSGlobalContextSetInspectable(ctx, inspectable)
	return nil
}

// JSGlobalContextSetInspectable sets a JavaScript context to be either inspectable or not inspectable.
//
// It panics if JSGlobalContextSetInspectable is unavailable at run time;
// use [TryJSGlobalContextSetInspectable] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSGlobalContextSetInspectable(_:_:)
func JSGlobalContextSetInspectable(ctx JSGlobalContextRef, inspectable bool) {
	if callErr := TryJSGlobalContextSetInspectable(ctx, inspectable); callErr != nil {
		panic(callErr)
	}
}

var _jSGlobalContextSetName func(ctx JSGlobalContextRef, name JSStringRef)
var _jSGlobalContextSetNameErr error

// TryJSGlobalContextSetName is like [JSGlobalContextSetName] but returns an error
// instead of panicking if JSGlobalContextSetName is unavailable at run time.
func TryJSGlobalContextSetName(ctx JSGlobalContextRef, name JSStringRef) error {
	if _jSGlobalContextSetName == nil {
		return symbolCallError("JSGlobalContextSetName", "10.10", _jSGlobalContextSetNameErr)
	}
	_jSGlobalContextSetName(ctx, name)
	return nil
}

// JSGlobalContextSetName sets the remote debugging name for a context.
//
// It panics if JSGlobalContextSetName is unavailable at run time;
// use [TryJSGlobalContextSetName] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSGlobalContextSetName(_:_:)
func JSGlobalContextSetName(ctx JSGlobalContextRef, name JSStringRef) {
	if callErr := TryJSGlobalContextSetName(ctx, name); callErr != nil {
		panic(callErr)
	}
}

var _jSObjectCallAsConstructor func(ctx JSContextRef, object JSObjectRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) JSObjectRef
var _jSObjectCallAsConstructorErr error

// TryJSObjectCallAsConstructor is like [JSObjectCallAsConstructor] but returns an error
// instead of panicking if JSObjectCallAsConstructor is unavailable at run time.
func TryJSObjectCallAsConstructor(ctx JSContextRef, object JSObjectRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) (JSObjectRef, error) {
	if _jSObjectCallAsConstructor == nil {
		return *new(JSObjectRef), symbolCallError("JSObjectCallAsConstructor", "10.5", _jSObjectCallAsConstructorErr)
	}
	return _jSObjectCallAsConstructor(ctx, object, argumentCount, arguments, exception), nil
}

// JSObjectCallAsConstructor calls an object as a constructor.
//
// It panics if JSObjectCallAsConstructor is unavailable at run time;
// use [TryJSObjectCallAsConstructor] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectCallAsConstructor(_:_:_:_:_:)
func JSObjectCallAsConstructor(ctx JSContextRef, object JSObjectRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) JSObjectRef {
	result, callErr := TryJSObjectCallAsConstructor(ctx, object, argumentCount, arguments, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectCallAsFunction func(ctx JSContextRef, object JSObjectRef, thisObject JSObjectRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) JSValueRef
var _jSObjectCallAsFunctionErr error

// TryJSObjectCallAsFunction is like [JSObjectCallAsFunction] but returns an error
// instead of panicking if JSObjectCallAsFunction is unavailable at run time.
func TryJSObjectCallAsFunction(ctx JSContextRef, object JSObjectRef, thisObject JSObjectRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) (JSValueRef, error) {
	if _jSObjectCallAsFunction == nil {
		return *new(JSValueRef), symbolCallError("JSObjectCallAsFunction", "10.5", _jSObjectCallAsFunctionErr)
	}
	return _jSObjectCallAsFunction(ctx, object, thisObject, argumentCount, arguments, exception), nil
}

// JSObjectCallAsFunction calls an object as a function.
//
// It panics if JSObjectCallAsFunction is unavailable at run time;
// use [TryJSObjectCallAsFunction] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectCallAsFunction(_:_:_:_:_:_:)
func JSObjectCallAsFunction(ctx JSContextRef, object JSObjectRef, thisObject JSObjectRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) JSValueRef {
	result, callErr := TryJSObjectCallAsFunction(ctx, object, thisObject, argumentCount, arguments, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectCopyPropertyNames func(ctx JSContextRef, object JSObjectRef) JSPropertyNameArrayRef
var _jSObjectCopyPropertyNamesErr error

// TryJSObjectCopyPropertyNames is like [JSObjectCopyPropertyNames] but returns an error
// instead of panicking if JSObjectCopyPropertyNames is unavailable at run time.
func TryJSObjectCopyPropertyNames(ctx JSContextRef, object JSObjectRef) (JSPropertyNameArrayRef, error) {
	if _jSObjectCopyPropertyNames == nil {
		return *new(JSPropertyNameArrayRef), symbolCallError("JSObjectCopyPropertyNames", "10.5", _jSObjectCopyPropertyNamesErr)
	}
	return _jSObjectCopyPropertyNames(ctx, object), nil
}

// JSObjectCopyPropertyNames gets the names of an object’s enumerable properties.
//
// It panics if JSObjectCopyPropertyNames is unavailable at run time;
// use [TryJSObjectCopyPropertyNames] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectCopyPropertyNames(_:_:)
func JSObjectCopyPropertyNames(ctx JSContextRef, object JSObjectRef) JSPropertyNameArrayRef {
	result, callErr := TryJSObjectCopyPropertyNames(ctx, object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectDeleteProperty func(ctx JSContextRef, object JSObjectRef, propertyName JSStringRef, exception *JSValueRef) bool
var _jSObjectDeletePropertyErr error

// TryJSObjectDeleteProperty is like [JSObjectDeleteProperty] but returns an error
// instead of panicking if JSObjectDeleteProperty is unavailable at run time.
func TryJSObjectDeleteProperty(ctx JSContextRef, object JSObjectRef, propertyName JSStringRef, exception *JSValueRef) (bool, error) {
	if _jSObjectDeleteProperty == nil {
		return false, symbolCallError("JSObjectDeleteProperty", "10.5", _jSObjectDeletePropertyErr)
	}
	return _jSObjectDeleteProperty(ctx, object, propertyName, exception), nil
}

// JSObjectDeleteProperty deletes a property from an object.
//
// It panics if JSObjectDeleteProperty is unavailable at run time;
// use [TryJSObjectDeleteProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectDeleteProperty(_:_:_:_:)
func JSObjectDeleteProperty(ctx JSContextRef, object JSObjectRef, propertyName JSStringRef, exception *JSValueRef) bool {
	result, callErr := TryJSObjectDeleteProperty(ctx, object, propertyName, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectDeletePropertyForKey func(ctx JSContextRef, object JSObjectRef, propertyKey JSValueRef, exception *JSValueRef) bool
var _jSObjectDeletePropertyForKeyErr error

// TryJSObjectDeletePropertyForKey is like [JSObjectDeletePropertyForKey] but returns an error
// instead of panicking if JSObjectDeletePropertyForKey is unavailable at run time.
func TryJSObjectDeletePropertyForKey(ctx JSContextRef, object JSObjectRef, propertyKey JSValueRef, exception *JSValueRef) (bool, error) {
	if _jSObjectDeletePropertyForKey == nil {
		return false, symbolCallError("JSObjectDeletePropertyForKey", "10.15", _jSObjectDeletePropertyForKeyErr)
	}
	return _jSObjectDeletePropertyForKey(ctx, object, propertyKey, exception), nil
}

// JSObjectDeletePropertyForKey deletes a property from an object using a JavaScript value as the property key.
//
// It panics if JSObjectDeletePropertyForKey is unavailable at run time;
// use [TryJSObjectDeletePropertyForKey] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectDeletePropertyForKey(_:_:_:_:)
func JSObjectDeletePropertyForKey(ctx JSContextRef, object JSObjectRef, propertyKey JSValueRef, exception *JSValueRef) bool {
	result, callErr := TryJSObjectDeletePropertyForKey(ctx, object, propertyKey, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectGetArrayBufferByteLength func(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) uintptr
var _jSObjectGetArrayBufferByteLengthErr error

// TryJSObjectGetArrayBufferByteLength is like [JSObjectGetArrayBufferByteLength] but returns an error
// instead of panicking if JSObjectGetArrayBufferByteLength is unavailable at run time.
func TryJSObjectGetArrayBufferByteLength(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) (uintptr, error) {
	if _jSObjectGetArrayBufferByteLength == nil {
		return 0, symbolCallError("JSObjectGetArrayBufferByteLength", "10.12", _jSObjectGetArrayBufferByteLengthErr)
	}
	return _jSObjectGetArrayBufferByteLength(ctx, object, exception), nil
}

// JSObjectGetArrayBufferByteLength returns the number of bytes in a JavaScript data object.
//
// It panics if JSObjectGetArrayBufferByteLength is unavailable at run time;
// use [TryJSObjectGetArrayBufferByteLength] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectGetArrayBufferByteLength(_:_:_:)
func JSObjectGetArrayBufferByteLength(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) uintptr {
	result, callErr := TryJSObjectGetArrayBufferByteLength(ctx, object, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectGetArrayBufferBytesPtr func(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) unsafe.Pointer
var _jSObjectGetArrayBufferBytesPtrErr error

// TryJSObjectGetArrayBufferBytesPtr is like [JSObjectGetArrayBufferBytesPtr] but returns an error
// instead of panicking if JSObjectGetArrayBufferBytesPtr is unavailable at run time.
func TryJSObjectGetArrayBufferBytesPtr(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) (unsafe.Pointer, error) {
	if _jSObjectGetArrayBufferBytesPtr == nil {
		return nil, symbolCallError("JSObjectGetArrayBufferBytesPtr", "10.12", _jSObjectGetArrayBufferBytesPtrErr)
	}
	return _jSObjectGetArrayBufferBytesPtr(ctx, object, exception), nil
}

// JSObjectGetArrayBufferBytesPtr returns a pointer to the data buffer that serves as the backing store for a JavaScript typed array object.
//
// It panics if JSObjectGetArrayBufferBytesPtr is unavailable at run time;
// use [TryJSObjectGetArrayBufferBytesPtr] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectGetArrayBufferBytesPtr(_:_:_:)
func JSObjectGetArrayBufferBytesPtr(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) unsafe.Pointer {
	result, callErr := TryJSObjectGetArrayBufferBytesPtr(ctx, object, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectGetPrivate func(object JSObjectRef) unsafe.Pointer
var _jSObjectGetPrivateErr error

// TryJSObjectGetPrivate is like [JSObjectGetPrivate] but returns an error
// instead of panicking if JSObjectGetPrivate is unavailable at run time.
func TryJSObjectGetPrivate(object JSObjectRef) (unsafe.Pointer, error) {
	if _jSObjectGetPrivate == nil {
		return nil, symbolCallError("JSObjectGetPrivate", "10.5", _jSObjectGetPrivateErr)
	}
	return _jSObjectGetPrivate(object), nil
}

// JSObjectGetPrivate gets an object’s private data.
//
// It panics if JSObjectGetPrivate is unavailable at run time;
// use [TryJSObjectGetPrivate] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectGetPrivate(_:)
func JSObjectGetPrivate(object JSObjectRef) unsafe.Pointer {
	result, callErr := TryJSObjectGetPrivate(object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectGetProperty func(ctx JSContextRef, object JSObjectRef, propertyName JSStringRef, exception *JSValueRef) JSValueRef
var _jSObjectGetPropertyErr error

// TryJSObjectGetProperty is like [JSObjectGetProperty] but returns an error
// instead of panicking if JSObjectGetProperty is unavailable at run time.
func TryJSObjectGetProperty(ctx JSContextRef, object JSObjectRef, propertyName JSStringRef, exception *JSValueRef) (JSValueRef, error) {
	if _jSObjectGetProperty == nil {
		return *new(JSValueRef), symbolCallError("JSObjectGetProperty", "10.5", _jSObjectGetPropertyErr)
	}
	return _jSObjectGetProperty(ctx, object, propertyName, exception), nil
}

// JSObjectGetProperty gets a property from an object.
//
// It panics if JSObjectGetProperty is unavailable at run time;
// use [TryJSObjectGetProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectGetProperty(_:_:_:_:)
func JSObjectGetProperty(ctx JSContextRef, object JSObjectRef, propertyName JSStringRef, exception *JSValueRef) JSValueRef {
	result, callErr := TryJSObjectGetProperty(ctx, object, propertyName, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectGetPropertyAtIndex func(ctx JSContextRef, object JSObjectRef, propertyIndex uint32, exception *JSValueRef) JSValueRef
var _jSObjectGetPropertyAtIndexErr error

// TryJSObjectGetPropertyAtIndex is like [JSObjectGetPropertyAtIndex] but returns an error
// instead of panicking if JSObjectGetPropertyAtIndex is unavailable at run time.
func TryJSObjectGetPropertyAtIndex(ctx JSContextRef, object JSObjectRef, propertyIndex uint32, exception *JSValueRef) (JSValueRef, error) {
	if _jSObjectGetPropertyAtIndex == nil {
		return *new(JSValueRef), symbolCallError("JSObjectGetPropertyAtIndex", "10.5", _jSObjectGetPropertyAtIndexErr)
	}
	return _jSObjectGetPropertyAtIndex(ctx, object, propertyIndex, exception), nil
}

// JSObjectGetPropertyAtIndex gets a property from an object by numeric index.
//
// It panics if JSObjectGetPropertyAtIndex is unavailable at run time;
// use [TryJSObjectGetPropertyAtIndex] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectGetPropertyAtIndex(_:_:_:_:)
func JSObjectGetPropertyAtIndex(ctx JSContextRef, object JSObjectRef, propertyIndex uint32, exception *JSValueRef) JSValueRef {
	result, callErr := TryJSObjectGetPropertyAtIndex(ctx, object, propertyIndex, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectGetPropertyForKey func(ctx JSContextRef, object JSObjectRef, propertyKey JSValueRef, exception *JSValueRef) JSValueRef
var _jSObjectGetPropertyForKeyErr error

// TryJSObjectGetPropertyForKey is like [JSObjectGetPropertyForKey] but returns an error
// instead of panicking if JSObjectGetPropertyForKey is unavailable at run time.
func TryJSObjectGetPropertyForKey(ctx JSContextRef, object JSObjectRef, propertyKey JSValueRef, exception *JSValueRef) (JSValueRef, error) {
	if _jSObjectGetPropertyForKey == nil {
		return *new(JSValueRef), symbolCallError("JSObjectGetPropertyForKey", "10.15", _jSObjectGetPropertyForKeyErr)
	}
	return _jSObjectGetPropertyForKey(ctx, object, propertyKey, exception), nil
}

// JSObjectGetPropertyForKey gets a property from an object using a JavaScript value as the property key.
//
// It panics if JSObjectGetPropertyForKey is unavailable at run time;
// use [TryJSObjectGetPropertyForKey] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectGetPropertyForKey(_:_:_:_:)
func JSObjectGetPropertyForKey(ctx JSContextRef, object JSObjectRef, propertyKey JSValueRef, exception *JSValueRef) JSValueRef {
	result, callErr := TryJSObjectGetPropertyForKey(ctx, object, propertyKey, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectGetPrototype func(ctx JSContextRef, object JSObjectRef) JSValueRef
var _jSObjectGetPrototypeErr error

// TryJSObjectGetPrototype is like [JSObjectGetPrototype] but returns an error
// instead of panicking if JSObjectGetPrototype is unavailable at run time.
func TryJSObjectGetPrototype(ctx JSContextRef, object JSObjectRef) (JSValueRef, error) {
	if _jSObjectGetPrototype == nil {
		return *new(JSValueRef), symbolCallError("JSObjectGetPrototype", "10.5", _jSObjectGetPrototypeErr)
	}
	return _jSObjectGetPrototype(ctx, object), nil
}

// JSObjectGetPrototype gets an object’s prototype.
//
// It panics if JSObjectGetPrototype is unavailable at run time;
// use [TryJSObjectGetPrototype] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectGetPrototype(_:_:)
func JSObjectGetPrototype(ctx JSContextRef, object JSObjectRef) JSValueRef {
	result, callErr := TryJSObjectGetPrototype(ctx, object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectGetTypedArrayBuffer func(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) JSObjectRef
var _jSObjectGetTypedArrayBufferErr error

// TryJSObjectGetTypedArrayBuffer is like [JSObjectGetTypedArrayBuffer] but returns an error
// instead of panicking if JSObjectGetTypedArrayBuffer is unavailable at run time.
func TryJSObjectGetTypedArrayBuffer(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) (JSObjectRef, error) {
	if _jSObjectGetTypedArrayBuffer == nil {
		return *new(JSObjectRef), symbolCallError("JSObjectGetTypedArrayBuffer", "10.12", _jSObjectGetTypedArrayBufferErr)
	}
	return _jSObjectGetTypedArrayBuffer(ctx, object, exception), nil
}

// JSObjectGetTypedArrayBuffer returns the JavaScript array buffer object to use as the backing of a JavaScript typed array object.
//
// It panics if JSObjectGetTypedArrayBuffer is unavailable at run time;
// use [TryJSObjectGetTypedArrayBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectGetTypedArrayBuffer(_:_:_:)
func JSObjectGetTypedArrayBuffer(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) JSObjectRef {
	result, callErr := TryJSObjectGetTypedArrayBuffer(ctx, object, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectGetTypedArrayByteLength func(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) uintptr
var _jSObjectGetTypedArrayByteLengthErr error

// TryJSObjectGetTypedArrayByteLength is like [JSObjectGetTypedArrayByteLength] but returns an error
// instead of panicking if JSObjectGetTypedArrayByteLength is unavailable at run time.
func TryJSObjectGetTypedArrayByteLength(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) (uintptr, error) {
	if _jSObjectGetTypedArrayByteLength == nil {
		return 0, symbolCallError("JSObjectGetTypedArrayByteLength", "10.12", _jSObjectGetTypedArrayByteLengthErr)
	}
	return _jSObjectGetTypedArrayByteLength(ctx, object, exception), nil
}

// JSObjectGetTypedArrayByteLength returns the byte length of a JavaScript typed array object.
//
// It panics if JSObjectGetTypedArrayByteLength is unavailable at run time;
// use [TryJSObjectGetTypedArrayByteLength] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectGetTypedArrayByteLength(_:_:_:)
func JSObjectGetTypedArrayByteLength(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) uintptr {
	result, callErr := TryJSObjectGetTypedArrayByteLength(ctx, object, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectGetTypedArrayByteOffset func(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) uintptr
var _jSObjectGetTypedArrayByteOffsetErr error

// TryJSObjectGetTypedArrayByteOffset is like [JSObjectGetTypedArrayByteOffset] but returns an error
// instead of panicking if JSObjectGetTypedArrayByteOffset is unavailable at run time.
func TryJSObjectGetTypedArrayByteOffset(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) (uintptr, error) {
	if _jSObjectGetTypedArrayByteOffset == nil {
		return 0, symbolCallError("JSObjectGetTypedArrayByteOffset", "10.12", _jSObjectGetTypedArrayByteOffsetErr)
	}
	return _jSObjectGetTypedArrayByteOffset(ctx, object, exception), nil
}

// JSObjectGetTypedArrayByteOffset returns the byte offset of a JavaScript typed array object.
//
// It panics if JSObjectGetTypedArrayByteOffset is unavailable at run time;
// use [TryJSObjectGetTypedArrayByteOffset] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectGetTypedArrayByteOffset(_:_:_:)
func JSObjectGetTypedArrayByteOffset(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) uintptr {
	result, callErr := TryJSObjectGetTypedArrayByteOffset(ctx, object, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectGetTypedArrayBytesPtr func(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) unsafe.Pointer
var _jSObjectGetTypedArrayBytesPtrErr error

// TryJSObjectGetTypedArrayBytesPtr is like [JSObjectGetTypedArrayBytesPtr] but returns an error
// instead of panicking if JSObjectGetTypedArrayBytesPtr is unavailable at run time.
func TryJSObjectGetTypedArrayBytesPtr(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) (unsafe.Pointer, error) {
	if _jSObjectGetTypedArrayBytesPtr == nil {
		return nil, symbolCallError("JSObjectGetTypedArrayBytesPtr", "10.12", _jSObjectGetTypedArrayBytesPtrErr)
	}
	return _jSObjectGetTypedArrayBytesPtr(ctx, object, exception), nil
}

// JSObjectGetTypedArrayBytesPtr returns a temporary pointer to the backing store of a JavaScript typed array object.
//
// It panics if JSObjectGetTypedArrayBytesPtr is unavailable at run time;
// use [TryJSObjectGetTypedArrayBytesPtr] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectGetTypedArrayBytesPtr(_:_:_:)
func JSObjectGetTypedArrayBytesPtr(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) unsafe.Pointer {
	result, callErr := TryJSObjectGetTypedArrayBytesPtr(ctx, object, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectGetTypedArrayLength func(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) uintptr
var _jSObjectGetTypedArrayLengthErr error

// TryJSObjectGetTypedArrayLength is like [JSObjectGetTypedArrayLength] but returns an error
// instead of panicking if JSObjectGetTypedArrayLength is unavailable at run time.
func TryJSObjectGetTypedArrayLength(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) (uintptr, error) {
	if _jSObjectGetTypedArrayLength == nil {
		return 0, symbolCallError("JSObjectGetTypedArrayLength", "10.12", _jSObjectGetTypedArrayLengthErr)
	}
	return _jSObjectGetTypedArrayLength(ctx, object, exception), nil
}

// JSObjectGetTypedArrayLength returns the length of a JavaScript typed array object.
//
// It panics if JSObjectGetTypedArrayLength is unavailable at run time;
// use [TryJSObjectGetTypedArrayLength] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectGetTypedArrayLength(_:_:_:)
func JSObjectGetTypedArrayLength(ctx JSContextRef, object JSObjectRef, exception *JSValueRef) uintptr {
	result, callErr := TryJSObjectGetTypedArrayLength(ctx, object, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectHasProperty func(ctx JSContextRef, object JSObjectRef, propertyName JSStringRef) bool
var _jSObjectHasPropertyErr error

// TryJSObjectHasProperty is like [JSObjectHasProperty] but returns an error
// instead of panicking if JSObjectHasProperty is unavailable at run time.
func TryJSObjectHasProperty(ctx JSContextRef, object JSObjectRef, propertyName JSStringRef) (bool, error) {
	if _jSObjectHasProperty == nil {
		return false, symbolCallError("JSObjectHasProperty", "10.5", _jSObjectHasPropertyErr)
	}
	return _jSObjectHasProperty(ctx, object, propertyName), nil
}

// JSObjectHasProperty tests whether an object has a specified property.
//
// It panics if JSObjectHasProperty is unavailable at run time;
// use [TryJSObjectHasProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectHasProperty(_:_:_:)
func JSObjectHasProperty(ctx JSContextRef, object JSObjectRef, propertyName JSStringRef) bool {
	result, callErr := TryJSObjectHasProperty(ctx, object, propertyName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectHasPropertyForKey func(ctx JSContextRef, object JSObjectRef, propertyKey JSValueRef, exception *JSValueRef) bool
var _jSObjectHasPropertyForKeyErr error

// TryJSObjectHasPropertyForKey is like [JSObjectHasPropertyForKey] but returns an error
// instead of panicking if JSObjectHasPropertyForKey is unavailable at run time.
func TryJSObjectHasPropertyForKey(ctx JSContextRef, object JSObjectRef, propertyKey JSValueRef, exception *JSValueRef) (bool, error) {
	if _jSObjectHasPropertyForKey == nil {
		return false, symbolCallError("JSObjectHasPropertyForKey", "10.15", _jSObjectHasPropertyForKeyErr)
	}
	return _jSObjectHasPropertyForKey(ctx, object, propertyKey, exception), nil
}

// JSObjectHasPropertyForKey tests whether an object has the specified property using a JavaScript value as the property key.
//
// It panics if JSObjectHasPropertyForKey is unavailable at run time;
// use [TryJSObjectHasPropertyForKey] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectHasPropertyForKey(_:_:_:_:)
func JSObjectHasPropertyForKey(ctx JSContextRef, object JSObjectRef, propertyKey JSValueRef, exception *JSValueRef) bool {
	result, callErr := TryJSObjectHasPropertyForKey(ctx, object, propertyKey, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectIsConstructor func(ctx JSContextRef, object JSObjectRef) bool
var _jSObjectIsConstructorErr error

// TryJSObjectIsConstructor is like [JSObjectIsConstructor] but returns an error
// instead of panicking if JSObjectIsConstructor is unavailable at run time.
func TryJSObjectIsConstructor(ctx JSContextRef, object JSObjectRef) (bool, error) {
	if _jSObjectIsConstructor == nil {
		return false, symbolCallError("JSObjectIsConstructor", "10.5", _jSObjectIsConstructorErr)
	}
	return _jSObjectIsConstructor(ctx, object), nil
}

// JSObjectIsConstructor tests whether you can call an object as a constructor.
//
// It panics if JSObjectIsConstructor is unavailable at run time;
// use [TryJSObjectIsConstructor] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectIsConstructor(_:_:)
func JSObjectIsConstructor(ctx JSContextRef, object JSObjectRef) bool {
	result, callErr := TryJSObjectIsConstructor(ctx, object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectIsFunction func(ctx JSContextRef, object JSObjectRef) bool
var _jSObjectIsFunctionErr error

// TryJSObjectIsFunction is like [JSObjectIsFunction] but returns an error
// instead of panicking if JSObjectIsFunction is unavailable at run time.
func TryJSObjectIsFunction(ctx JSContextRef, object JSObjectRef) (bool, error) {
	if _jSObjectIsFunction == nil {
		return false, symbolCallError("JSObjectIsFunction", "10.5", _jSObjectIsFunctionErr)
	}
	return _jSObjectIsFunction(ctx, object), nil
}

// JSObjectIsFunction tests whether you can call an object as a function.
//
// It panics if JSObjectIsFunction is unavailable at run time;
// use [TryJSObjectIsFunction] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectIsFunction(_:_:)
func JSObjectIsFunction(ctx JSContextRef, object JSObjectRef) bool {
	result, callErr := TryJSObjectIsFunction(ctx, object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectMake func(ctx JSContextRef, jsClass JSClassRef, data unsafe.Pointer) JSObjectRef
var _jSObjectMakeErr error

// TryJSObjectMake is like [JSObjectMake] but returns an error
// instead of panicking if JSObjectMake is unavailable at run time.
func TryJSObjectMake(ctx JSContextRef, jsClass JSClassRef, data unsafe.Pointer) (JSObjectRef, error) {
	if _jSObjectMake == nil {
		return *new(JSObjectRef), symbolCallError("JSObjectMake", "10.5", _jSObjectMakeErr)
	}
	return _jSObjectMake(ctx, jsClass, data), nil
}

// JSObjectMake creates a JavaScript object.
//
// It panics if JSObjectMake is unavailable at run time;
// use [TryJSObjectMake] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectMake(_:_:_:)
func JSObjectMake(ctx JSContextRef, jsClass JSClassRef, data unsafe.Pointer) JSObjectRef {
	result, callErr := TryJSObjectMake(ctx, jsClass, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectMakeArray func(ctx JSContextRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) JSObjectRef
var _jSObjectMakeArrayErr error

// TryJSObjectMakeArray is like [JSObjectMakeArray] but returns an error
// instead of panicking if JSObjectMakeArray is unavailable at run time.
func TryJSObjectMakeArray(ctx JSContextRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) (JSObjectRef, error) {
	if _jSObjectMakeArray == nil {
		return *new(JSObjectRef), symbolCallError("JSObjectMakeArray", "10.6", _jSObjectMakeArrayErr)
	}
	return _jSObjectMakeArray(ctx, argumentCount, arguments, exception), nil
}

// JSObjectMakeArray creates a JavaScript array object.
//
// It panics if JSObjectMakeArray is unavailable at run time;
// use [TryJSObjectMakeArray] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectMakeArray(_:_:_:_:)
func JSObjectMakeArray(ctx JSContextRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) JSObjectRef {
	result, callErr := TryJSObjectMakeArray(ctx, argumentCount, arguments, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectMakeArrayBufferWithBytesNoCopy func(ctx JSContextRef, bytes unsafe.Pointer, byteLength uintptr, bytesDeallocator JSTypedArrayBytesDeallocator, deallocatorContext unsafe.Pointer, exception *JSValueRef) JSObjectRef
var _jSObjectMakeArrayBufferWithBytesNoCopyErr error

// TryJSObjectMakeArrayBufferWithBytesNoCopy is like [JSObjectMakeArrayBufferWithBytesNoCopy] but returns an error
// instead of panicking if JSObjectMakeArrayBufferWithBytesNoCopy is unavailable at run time.
func TryJSObjectMakeArrayBufferWithBytesNoCopy(ctx JSContextRef, bytes unsafe.Pointer, byteLength uintptr, bytesDeallocator JSTypedArrayBytesDeallocator, deallocatorContext unsafe.Pointer, exception *JSValueRef) (JSObjectRef, error) {
	if _jSObjectMakeArrayBufferWithBytesNoCopy == nil {
		return *new(JSObjectRef), symbolCallError("JSObjectMakeArrayBufferWithBytesNoCopy", "10.12", _jSObjectMakeArrayBufferWithBytesNoCopyErr)
	}
	return _jSObjectMakeArrayBufferWithBytesNoCopy(ctx, bytes, byteLength, bytesDeallocator, deallocatorContext, exception), nil
}

// JSObjectMakeArrayBufferWithBytesNoCopy creates a JavaScript array buffer object from an existing pointer.
//
// It panics if JSObjectMakeArrayBufferWithBytesNoCopy is unavailable at run time;
// use [TryJSObjectMakeArrayBufferWithBytesNoCopy] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectMakeArrayBufferWithBytesNoCopy(_:_:_:_:_:_:)
func JSObjectMakeArrayBufferWithBytesNoCopy(ctx JSContextRef, bytes unsafe.Pointer, byteLength uintptr, bytesDeallocator JSTypedArrayBytesDeallocator, deallocatorContext unsafe.Pointer, exception *JSValueRef) JSObjectRef {
	result, callErr := TryJSObjectMakeArrayBufferWithBytesNoCopy(ctx, bytes, byteLength, bytesDeallocator, deallocatorContext, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectMakeConstructor func(ctx JSContextRef, jsClass JSClassRef, callAsConstructor JSObjectCallAsConstructorCallback) JSObjectRef
var _jSObjectMakeConstructorErr error

// TryJSObjectMakeConstructor is like [JSObjectMakeConstructor] but returns an error
// instead of panicking if JSObjectMakeConstructor is unavailable at run time.
func TryJSObjectMakeConstructor(ctx JSContextRef, jsClass JSClassRef, callAsConstructor JSObjectCallAsConstructorCallback) (JSObjectRef, error) {
	if _jSObjectMakeConstructor == nil {
		return *new(JSObjectRef), symbolCallError("JSObjectMakeConstructor", "10.5", _jSObjectMakeConstructorErr)
	}
	return _jSObjectMakeConstructor(ctx, jsClass, callAsConstructor), nil
}

// JSObjectMakeConstructor creates a JavaScript constructor.
//
// It panics if JSObjectMakeConstructor is unavailable at run time;
// use [TryJSObjectMakeConstructor] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectMakeConstructor(_:_:_:)
func JSObjectMakeConstructor(ctx JSContextRef, jsClass JSClassRef, callAsConstructor JSObjectCallAsConstructorCallback) JSObjectRef {
	result, callErr := TryJSObjectMakeConstructor(ctx, jsClass, callAsConstructor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectMakeDate func(ctx JSContextRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) JSObjectRef
var _jSObjectMakeDateErr error

// TryJSObjectMakeDate is like [JSObjectMakeDate] but returns an error
// instead of panicking if JSObjectMakeDate is unavailable at run time.
func TryJSObjectMakeDate(ctx JSContextRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) (JSObjectRef, error) {
	if _jSObjectMakeDate == nil {
		return *new(JSObjectRef), symbolCallError("JSObjectMakeDate", "10.6", _jSObjectMakeDateErr)
	}
	return _jSObjectMakeDate(ctx, argumentCount, arguments, exception), nil
}

// JSObjectMakeDate creates a JavaScript date object as though invoking the built-in date constructor.
//
// It panics if JSObjectMakeDate is unavailable at run time;
// use [TryJSObjectMakeDate] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectMakeDate(_:_:_:_:)
func JSObjectMakeDate(ctx JSContextRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) JSObjectRef {
	result, callErr := TryJSObjectMakeDate(ctx, argumentCount, arguments, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectMakeDeferredPromise func(ctx JSContextRef, resolve *JSObjectRef, reject *JSObjectRef, exception *JSValueRef) JSObjectRef
var _jSObjectMakeDeferredPromiseErr error

// TryJSObjectMakeDeferredPromise is like [JSObjectMakeDeferredPromise] but returns an error
// instead of panicking if JSObjectMakeDeferredPromise is unavailable at run time.
func TryJSObjectMakeDeferredPromise(ctx JSContextRef, resolve *JSObjectRef, reject *JSObjectRef, exception *JSValueRef) (JSObjectRef, error) {
	if _jSObjectMakeDeferredPromise == nil {
		return *new(JSObjectRef), symbolCallError("JSObjectMakeDeferredPromise", "10.15", _jSObjectMakeDeferredPromiseErr)
	}
	return _jSObjectMakeDeferredPromise(ctx, resolve, reject, exception), nil
}

// JSObjectMakeDeferredPromise creates a JavaScript promise object by invoking the provided executor.
//
// It panics if JSObjectMakeDeferredPromise is unavailable at run time;
// use [TryJSObjectMakeDeferredPromise] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectMakeDeferredPromise(_:_:_:_:)
func JSObjectMakeDeferredPromise(ctx JSContextRef, resolve *JSObjectRef, reject *JSObjectRef, exception *JSValueRef) JSObjectRef {
	result, callErr := TryJSObjectMakeDeferredPromise(ctx, resolve, reject, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectMakeError func(ctx JSContextRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) JSObjectRef
var _jSObjectMakeErrorErr error

// TryJSObjectMakeError is like [JSObjectMakeError] but returns an error
// instead of panicking if JSObjectMakeError is unavailable at run time.
func TryJSObjectMakeError(ctx JSContextRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) (JSObjectRef, error) {
	if _jSObjectMakeError == nil {
		return *new(JSObjectRef), symbolCallError("JSObjectMakeError", "10.6", _jSObjectMakeErrorErr)
	}
	return _jSObjectMakeError(ctx, argumentCount, arguments, exception), nil
}

// JSObjectMakeError creates a JavaScript error object as though invoking the built-in error constructor.
//
// It panics if JSObjectMakeError is unavailable at run time;
// use [TryJSObjectMakeError] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectMakeError(_:_:_:_:)
func JSObjectMakeError(ctx JSContextRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) JSObjectRef {
	result, callErr := TryJSObjectMakeError(ctx, argumentCount, arguments, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectMakeFunction func(ctx JSContextRef, name JSStringRef, parameterCount uint32, parameterNames *JSStringRef, body JSStringRef, sourceURL JSStringRef, startingLineNumber int32, exception *JSValueRef) JSObjectRef
var _jSObjectMakeFunctionErr error

// TryJSObjectMakeFunction is like [JSObjectMakeFunction] but returns an error
// instead of panicking if JSObjectMakeFunction is unavailable at run time.
func TryJSObjectMakeFunction(ctx JSContextRef, name JSStringRef, parameterCount uint32, parameterNames *JSStringRef, body JSStringRef, sourceURL JSStringRef, startingLineNumber int32, exception *JSValueRef) (JSObjectRef, error) {
	if _jSObjectMakeFunction == nil {
		return *new(JSObjectRef), symbolCallError("JSObjectMakeFunction", "10.5", _jSObjectMakeFunctionErr)
	}
	return _jSObjectMakeFunction(ctx, name, parameterCount, parameterNames, body, sourceURL, startingLineNumber, exception), nil
}

// JSObjectMakeFunction creates a function with a specified script as its body.
//
// It panics if JSObjectMakeFunction is unavailable at run time;
// use [TryJSObjectMakeFunction] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectMakeFunction(_:_:_:_:_:_:_:_:)
func JSObjectMakeFunction(ctx JSContextRef, name JSStringRef, parameterCount uint32, parameterNames *JSStringRef, body JSStringRef, sourceURL JSStringRef, startingLineNumber int32, exception *JSValueRef) JSObjectRef {
	result, callErr := TryJSObjectMakeFunction(ctx, name, parameterCount, parameterNames, body, sourceURL, startingLineNumber, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectMakeFunctionWithCallback func(ctx JSContextRef, name JSStringRef, callAsFunction JSObjectCallAsFunctionCallback) JSObjectRef
var _jSObjectMakeFunctionWithCallbackErr error

// TryJSObjectMakeFunctionWithCallback is like [JSObjectMakeFunctionWithCallback] but returns an error
// instead of panicking if JSObjectMakeFunctionWithCallback is unavailable at run time.
func TryJSObjectMakeFunctionWithCallback(ctx JSContextRef, name JSStringRef, callAsFunction JSObjectCallAsFunctionCallback) (JSObjectRef, error) {
	if _jSObjectMakeFunctionWithCallback == nil {
		return *new(JSObjectRef), symbolCallError("JSObjectMakeFunctionWithCallback", "10.5", _jSObjectMakeFunctionWithCallbackErr)
	}
	return _jSObjectMakeFunctionWithCallback(ctx, name, callAsFunction), nil
}

// JSObjectMakeFunctionWithCallback creates a JavaScript function with a specified callback as its implementation.
//
// It panics if JSObjectMakeFunctionWithCallback is unavailable at run time;
// use [TryJSObjectMakeFunctionWithCallback] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectMakeFunctionWithCallback(_:_:_:)
func JSObjectMakeFunctionWithCallback(ctx JSContextRef, name JSStringRef, callAsFunction JSObjectCallAsFunctionCallback) JSObjectRef {
	result, callErr := TryJSObjectMakeFunctionWithCallback(ctx, name, callAsFunction)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectMakeRegExp func(ctx JSContextRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) JSObjectRef
var _jSObjectMakeRegExpErr error

// TryJSObjectMakeRegExp is like [JSObjectMakeRegExp] but returns an error
// instead of panicking if JSObjectMakeRegExp is unavailable at run time.
func TryJSObjectMakeRegExp(ctx JSContextRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) (JSObjectRef, error) {
	if _jSObjectMakeRegExp == nil {
		return *new(JSObjectRef), symbolCallError("JSObjectMakeRegExp", "10.6", _jSObjectMakeRegExpErr)
	}
	return _jSObjectMakeRegExp(ctx, argumentCount, arguments, exception), nil
}

// JSObjectMakeRegExp creates a JavaScript regular expression object as though invoking the built-in regular expression constructor.
//
// It panics if JSObjectMakeRegExp is unavailable at run time;
// use [TryJSObjectMakeRegExp] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectMakeRegExp(_:_:_:_:)
func JSObjectMakeRegExp(ctx JSContextRef, argumentCount uintptr, arguments *JSValueRef, exception *JSValueRef) JSObjectRef {
	result, callErr := TryJSObjectMakeRegExp(ctx, argumentCount, arguments, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectMakeTypedArray func(ctx JSContextRef, arrayType JSTypedArrayType, length uintptr, exception *JSValueRef) JSObjectRef
var _jSObjectMakeTypedArrayErr error

// TryJSObjectMakeTypedArray is like [JSObjectMakeTypedArray] but returns an error
// instead of panicking if JSObjectMakeTypedArray is unavailable at run time.
func TryJSObjectMakeTypedArray(ctx JSContextRef, arrayType JSTypedArrayType, length uintptr, exception *JSValueRef) (JSObjectRef, error) {
	if _jSObjectMakeTypedArray == nil {
		return *new(JSObjectRef), symbolCallError("JSObjectMakeTypedArray", "10.12", _jSObjectMakeTypedArrayErr)
	}
	return _jSObjectMakeTypedArray(ctx, arrayType, length, exception), nil
}

// JSObjectMakeTypedArray creates a JavaScript typed array object with the specified number of elements.
//
// It panics if JSObjectMakeTypedArray is unavailable at run time;
// use [TryJSObjectMakeTypedArray] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectMakeTypedArray(_:_:_:_:)
func JSObjectMakeTypedArray(ctx JSContextRef, arrayType JSTypedArrayType, length uintptr, exception *JSValueRef) JSObjectRef {
	result, callErr := TryJSObjectMakeTypedArray(ctx, arrayType, length, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectMakeTypedArrayWithArrayBuffer func(ctx JSContextRef, arrayType JSTypedArrayType, buffer JSObjectRef, exception *JSValueRef) JSObjectRef
var _jSObjectMakeTypedArrayWithArrayBufferErr error

// TryJSObjectMakeTypedArrayWithArrayBuffer is like [JSObjectMakeTypedArrayWithArrayBuffer] but returns an error
// instead of panicking if JSObjectMakeTypedArrayWithArrayBuffer is unavailable at run time.
func TryJSObjectMakeTypedArrayWithArrayBuffer(ctx JSContextRef, arrayType JSTypedArrayType, buffer JSObjectRef, exception *JSValueRef) (JSObjectRef, error) {
	if _jSObjectMakeTypedArrayWithArrayBuffer == nil {
		return *new(JSObjectRef), symbolCallError("JSObjectMakeTypedArrayWithArrayBuffer", "10.12", _jSObjectMakeTypedArrayWithArrayBufferErr)
	}
	return _jSObjectMakeTypedArrayWithArrayBuffer(ctx, arrayType, buffer, exception), nil
}

// JSObjectMakeTypedArrayWithArrayBuffer creates a JavaScript typed array object from an existing JavaScript array buffer object.
//
// It panics if JSObjectMakeTypedArrayWithArrayBuffer is unavailable at run time;
// use [TryJSObjectMakeTypedArrayWithArrayBuffer] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectMakeTypedArrayWithArrayBuffer(_:_:_:_:)
func JSObjectMakeTypedArrayWithArrayBuffer(ctx JSContextRef, arrayType JSTypedArrayType, buffer JSObjectRef, exception *JSValueRef) JSObjectRef {
	result, callErr := TryJSObjectMakeTypedArrayWithArrayBuffer(ctx, arrayType, buffer, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectMakeTypedArrayWithArrayBufferAndOffset func(ctx JSContextRef, arrayType JSTypedArrayType, buffer JSObjectRef, byteOffset uintptr, length uintptr, exception *JSValueRef) JSObjectRef
var _jSObjectMakeTypedArrayWithArrayBufferAndOffsetErr error

// TryJSObjectMakeTypedArrayWithArrayBufferAndOffset is like [JSObjectMakeTypedArrayWithArrayBufferAndOffset] but returns an error
// instead of panicking if JSObjectMakeTypedArrayWithArrayBufferAndOffset is unavailable at run time.
func TryJSObjectMakeTypedArrayWithArrayBufferAndOffset(ctx JSContextRef, arrayType JSTypedArrayType, buffer JSObjectRef, byteOffset uintptr, length uintptr, exception *JSValueRef) (JSObjectRef, error) {
	if _jSObjectMakeTypedArrayWithArrayBufferAndOffset == nil {
		return *new(JSObjectRef), symbolCallError("JSObjectMakeTypedArrayWithArrayBufferAndOffset", "10.12", _jSObjectMakeTypedArrayWithArrayBufferAndOffsetErr)
	}
	return _jSObjectMakeTypedArrayWithArrayBufferAndOffset(ctx, arrayType, buffer, byteOffset, length, exception), nil
}

// JSObjectMakeTypedArrayWithArrayBufferAndOffset creates a JavaScript typed array object from an existing JavaScript array buffer object with the specified offset and length.
//
// It panics if JSObjectMakeTypedArrayWithArrayBufferAndOffset is unavailable at run time;
// use [TryJSObjectMakeTypedArrayWithArrayBufferAndOffset] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectMakeTypedArrayWithArrayBufferAndOffset(_:_:_:_:_:_:)
func JSObjectMakeTypedArrayWithArrayBufferAndOffset(ctx JSContextRef, arrayType JSTypedArrayType, buffer JSObjectRef, byteOffset uintptr, length uintptr, exception *JSValueRef) JSObjectRef {
	result, callErr := TryJSObjectMakeTypedArrayWithArrayBufferAndOffset(ctx, arrayType, buffer, byteOffset, length, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectMakeTypedArrayWithBytesNoCopy func(ctx JSContextRef, arrayType JSTypedArrayType, bytes unsafe.Pointer, byteLength uintptr, bytesDeallocator JSTypedArrayBytesDeallocator, deallocatorContext unsafe.Pointer, exception *JSValueRef) JSObjectRef
var _jSObjectMakeTypedArrayWithBytesNoCopyErr error

// TryJSObjectMakeTypedArrayWithBytesNoCopy is like [JSObjectMakeTypedArrayWithBytesNoCopy] but returns an error
// instead of panicking if JSObjectMakeTypedArrayWithBytesNoCopy is unavailable at run time.
func TryJSObjectMakeTypedArrayWithBytesNoCopy(ctx JSContextRef, arrayType JSTypedArrayType, bytes unsafe.Pointer, byteLength uintptr, bytesDeallocator JSTypedArrayBytesDeallocator, deallocatorContext unsafe.Pointer, exception *JSValueRef) (JSObjectRef, error) {
	if _jSObjectMakeTypedArrayWithBytesNoCopy == nil {
		return *new(JSObjectRef), symbolCallError("JSObjectMakeTypedArrayWithBytesNoCopy", "10.12", _jSObjectMakeTypedArrayWithBytesNoCopyErr)
	}
	return _jSObjectMakeTypedArrayWithBytesNoCopy(ctx, arrayType, bytes, byteLength, bytesDeallocator, deallocatorContext, exception), nil
}

// JSObjectMakeTypedArrayWithBytesNoCopy creates a JavaScript typed array object from an existing pointer.
//
// It panics if JSObjectMakeTypedArrayWithBytesNoCopy is unavailable at run time;
// use [TryJSObjectMakeTypedArrayWithBytesNoCopy] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectMakeTypedArrayWithBytesNoCopy(_:_:_:_:_:_:_:)
func JSObjectMakeTypedArrayWithBytesNoCopy(ctx JSContextRef, arrayType JSTypedArrayType, bytes unsafe.Pointer, byteLength uintptr, bytesDeallocator JSTypedArrayBytesDeallocator, deallocatorContext unsafe.Pointer, exception *JSValueRef) JSObjectRef {
	result, callErr := TryJSObjectMakeTypedArrayWithBytesNoCopy(ctx, arrayType, bytes, byteLength, bytesDeallocator, deallocatorContext, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectSetPrivate func(object JSObjectRef, data unsafe.Pointer) bool
var _jSObjectSetPrivateErr error

// TryJSObjectSetPrivate is like [JSObjectSetPrivate] but returns an error
// instead of panicking if JSObjectSetPrivate is unavailable at run time.
func TryJSObjectSetPrivate(object JSObjectRef, data unsafe.Pointer) (bool, error) {
	if _jSObjectSetPrivate == nil {
		return false, symbolCallError("JSObjectSetPrivate", "10.5", _jSObjectSetPrivateErr)
	}
	return _jSObjectSetPrivate(object, data), nil
}

// JSObjectSetPrivate sets a pointer to private data on an object.
//
// It panics if JSObjectSetPrivate is unavailable at run time;
// use [TryJSObjectSetPrivate] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectSetPrivate(_:_:)
func JSObjectSetPrivate(object JSObjectRef, data unsafe.Pointer) bool {
	result, callErr := TryJSObjectSetPrivate(object, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSObjectSetProperty func(ctx JSContextRef, object JSObjectRef, propertyName JSStringRef, value JSValueRef, attributes JSPropertyAttributes, exception *JSValueRef)
var _jSObjectSetPropertyErr error

// TryJSObjectSetProperty is like [JSObjectSetProperty] but returns an error
// instead of panicking if JSObjectSetProperty is unavailable at run time.
func TryJSObjectSetProperty(ctx JSContextRef, object JSObjectRef, propertyName JSStringRef, value JSValueRef, attributes JSPropertyAttributes, exception *JSValueRef) error {
	if _jSObjectSetProperty == nil {
		return symbolCallError("JSObjectSetProperty", "10.5", _jSObjectSetPropertyErr)
	}
	_jSObjectSetProperty(ctx, object, propertyName, value, attributes, exception)
	return nil
}

// JSObjectSetProperty sets a property on an object.
//
// It panics if JSObjectSetProperty is unavailable at run time;
// use [TryJSObjectSetProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectSetProperty(_:_:_:_:_:_:)
func JSObjectSetProperty(ctx JSContextRef, object JSObjectRef, propertyName JSStringRef, value JSValueRef, attributes JSPropertyAttributes, exception *JSValueRef) {
	if callErr := TryJSObjectSetProperty(ctx, object, propertyName, value, attributes, exception); callErr != nil {
		panic(callErr)
	}
}

var _jSObjectSetPropertyAtIndex func(ctx JSContextRef, object JSObjectRef, propertyIndex uint32, value JSValueRef, exception *JSValueRef)
var _jSObjectSetPropertyAtIndexErr error

// TryJSObjectSetPropertyAtIndex is like [JSObjectSetPropertyAtIndex] but returns an error
// instead of panicking if JSObjectSetPropertyAtIndex is unavailable at run time.
func TryJSObjectSetPropertyAtIndex(ctx JSContextRef, object JSObjectRef, propertyIndex uint32, value JSValueRef, exception *JSValueRef) error {
	if _jSObjectSetPropertyAtIndex == nil {
		return symbolCallError("JSObjectSetPropertyAtIndex", "10.5", _jSObjectSetPropertyAtIndexErr)
	}
	_jSObjectSetPropertyAtIndex(ctx, object, propertyIndex, value, exception)
	return nil
}

// JSObjectSetPropertyAtIndex sets a property on an object by numeric index.
//
// It panics if JSObjectSetPropertyAtIndex is unavailable at run time;
// use [TryJSObjectSetPropertyAtIndex] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectSetPropertyAtIndex(_:_:_:_:_:)
func JSObjectSetPropertyAtIndex(ctx JSContextRef, object JSObjectRef, propertyIndex uint32, value JSValueRef, exception *JSValueRef) {
	if callErr := TryJSObjectSetPropertyAtIndex(ctx, object, propertyIndex, value, exception); callErr != nil {
		panic(callErr)
	}
}

var _jSObjectSetPropertyForKey func(ctx JSContextRef, object JSObjectRef, propertyKey JSValueRef, value JSValueRef, attributes JSPropertyAttributes, exception *JSValueRef)
var _jSObjectSetPropertyForKeyErr error

// TryJSObjectSetPropertyForKey is like [JSObjectSetPropertyForKey] but returns an error
// instead of panicking if JSObjectSetPropertyForKey is unavailable at run time.
func TryJSObjectSetPropertyForKey(ctx JSContextRef, object JSObjectRef, propertyKey JSValueRef, value JSValueRef, attributes JSPropertyAttributes, exception *JSValueRef) error {
	if _jSObjectSetPropertyForKey == nil {
		return symbolCallError("JSObjectSetPropertyForKey", "10.15", _jSObjectSetPropertyForKeyErr)
	}
	_jSObjectSetPropertyForKey(ctx, object, propertyKey, value, attributes, exception)
	return nil
}

// JSObjectSetPropertyForKey sets a property on an object using a JavaScript value as the property key.
//
// It panics if JSObjectSetPropertyForKey is unavailable at run time;
// use [TryJSObjectSetPropertyForKey] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectSetPropertyForKey(_:_:_:_:_:_:)
func JSObjectSetPropertyForKey(ctx JSContextRef, object JSObjectRef, propertyKey JSValueRef, value JSValueRef, attributes JSPropertyAttributes, exception *JSValueRef) {
	if callErr := TryJSObjectSetPropertyForKey(ctx, object, propertyKey, value, attributes, exception); callErr != nil {
		panic(callErr)
	}
}

var _jSObjectSetPrototype func(ctx JSContextRef, object JSObjectRef, value JSValueRef)
var _jSObjectSetPrototypeErr error

// TryJSObjectSetPrototype is like [JSObjectSetPrototype] but returns an error
// instead of panicking if JSObjectSetPrototype is unavailable at run time.
func TryJSObjectSetPrototype(ctx JSContextRef, object JSObjectRef, value JSValueRef) error {
	if _jSObjectSetPrototype == nil {
		return symbolCallError("JSObjectSetPrototype", "10.5", _jSObjectSetPrototypeErr)
	}
	_jSObjectSetPrototype(ctx, object, value)
	return nil
}

// JSObjectSetPrototype sets an object’s prototype.
//
// It panics if JSObjectSetPrototype is unavailable at run time;
// use [TryJSObjectSetPrototype] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSObjectSetPrototype(_:_:_:)
func JSObjectSetPrototype(ctx JSContextRef, object JSObjectRef, value JSValueRef) {
	if callErr := TryJSObjectSetPrototype(ctx, object, value); callErr != nil {
		panic(callErr)
	}
}

var _jSPropertyNameAccumulatorAddName func(accumulator JSPropertyNameAccumulatorRef, propertyName JSStringRef)
var _jSPropertyNameAccumulatorAddNameErr error

// TryJSPropertyNameAccumulatorAddName is like [JSPropertyNameAccumulatorAddName] but returns an error
// instead of panicking if JSPropertyNameAccumulatorAddName is unavailable at run time.
func TryJSPropertyNameAccumulatorAddName(accumulator JSPropertyNameAccumulatorRef, propertyName JSStringRef) error {
	if _jSPropertyNameAccumulatorAddName == nil {
		return symbolCallError("JSPropertyNameAccumulatorAddName", "10.5", _jSPropertyNameAccumulatorAddNameErr)
	}
	_jSPropertyNameAccumulatorAddName(accumulator, propertyName)
	return nil
}

// JSPropertyNameAccumulatorAddName adds a property name to a JavaScript property name accumulator.
//
// It panics if JSPropertyNameAccumulatorAddName is unavailable at run time;
// use [TryJSPropertyNameAccumulatorAddName] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSPropertyNameAccumulatorAddName(_:_:)
func JSPropertyNameAccumulatorAddName(accumulator JSPropertyNameAccumulatorRef, propertyName JSStringRef) {
	if callErr := TryJSPropertyNameAccumulatorAddName(accumulator, propertyName); callErr != nil {
		panic(callErr)
	}
}

var _jSPropertyNameArrayGetCount func(array JSPropertyNameArrayRef) uintptr
var _jSPropertyNameArrayGetCountErr error

// TryJSPropertyNameArrayGetCount is like [JSPropertyNameArrayGetCount] but returns an error
// instead of panicking if JSPropertyNameArrayGetCount is unavailable at run time.
func TryJSPropertyNameArrayGetCount(array JSPropertyNameArrayRef) (uintptr, error) {
	if _jSPropertyNameArrayGetCount == nil {
		return 0, symbolCallError("JSPropertyNameArrayGetCount", "10.5", _jSPropertyNameArrayGetCountErr)
	}
	return _jSPropertyNameArrayGetCount(array), nil
}

// JSPropertyNameArrayGetCount gets a count of the number of items in a JavaScript property name array.
//
// It panics if JSPropertyNameArrayGetCount is unavailable at run time;
// use [TryJSPropertyNameArrayGetCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSPropertyNameArrayGetCount(_:)
func JSPropertyNameArrayGetCount(array JSPropertyNameArrayRef) uintptr {
	result, callErr := TryJSPropertyNameArrayGetCount(array)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSPropertyNameArrayGetNameAtIndex func(array JSPropertyNameArrayRef, index uintptr) JSStringRef
var _jSPropertyNameArrayGetNameAtIndexErr error

// TryJSPropertyNameArrayGetNameAtIndex is like [JSPropertyNameArrayGetNameAtIndex] but returns an error
// instead of panicking if JSPropertyNameArrayGetNameAtIndex is unavailable at run time.
func TryJSPropertyNameArrayGetNameAtIndex(array JSPropertyNameArrayRef, index uintptr) (JSStringRef, error) {
	if _jSPropertyNameArrayGetNameAtIndex == nil {
		return *new(JSStringRef), symbolCallError("JSPropertyNameArrayGetNameAtIndex", "10.5", _jSPropertyNameArrayGetNameAtIndexErr)
	}
	return _jSPropertyNameArrayGetNameAtIndex(array, index), nil
}

// JSPropertyNameArrayGetNameAtIndex gets a property name at a specified index in a JavaScript property name array.
//
// It panics if JSPropertyNameArrayGetNameAtIndex is unavailable at run time;
// use [TryJSPropertyNameArrayGetNameAtIndex] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSPropertyNameArrayGetNameAtIndex(_:_:)
func JSPropertyNameArrayGetNameAtIndex(array JSPropertyNameArrayRef, index uintptr) JSStringRef {
	result, callErr := TryJSPropertyNameArrayGetNameAtIndex(array, index)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSPropertyNameArrayRelease func(array JSPropertyNameArrayRef)
var _jSPropertyNameArrayReleaseErr error

// TryJSPropertyNameArrayRelease is like [JSPropertyNameArrayRelease] but returns an error
// instead of panicking if JSPropertyNameArrayRelease is unavailable at run time.
func TryJSPropertyNameArrayRelease(array JSPropertyNameArrayRef) error {
	if _jSPropertyNameArrayRelease == nil {
		return symbolCallError("JSPropertyNameArrayRelease", "10.5", _jSPropertyNameArrayReleaseErr)
	}
	_jSPropertyNameArrayRelease(array)
	return nil
}

// JSPropertyNameArrayRelease releases a JavaScript property name array.
//
// It panics if JSPropertyNameArrayRelease is unavailable at run time;
// use [TryJSPropertyNameArrayRelease] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSPropertyNameArrayRelease(_:)
func JSPropertyNameArrayRelease(array JSPropertyNameArrayRef) {
	if callErr := TryJSPropertyNameArrayRelease(array); callErr != nil {
		panic(callErr)
	}
}

var _jSPropertyNameArrayRetain func(array JSPropertyNameArrayRef) JSPropertyNameArrayRef
var _jSPropertyNameArrayRetainErr error

// TryJSPropertyNameArrayRetain is like [JSPropertyNameArrayRetain] but returns an error
// instead of panicking if JSPropertyNameArrayRetain is unavailable at run time.
func TryJSPropertyNameArrayRetain(array JSPropertyNameArrayRef) (JSPropertyNameArrayRef, error) {
	if _jSPropertyNameArrayRetain == nil {
		return *new(JSPropertyNameArrayRef), symbolCallError("JSPropertyNameArrayRetain", "10.5", _jSPropertyNameArrayRetainErr)
	}
	return _jSPropertyNameArrayRetain(array), nil
}

// JSPropertyNameArrayRetain retains a JavaScript property name array.
//
// It panics if JSPropertyNameArrayRetain is unavailable at run time;
// use [TryJSPropertyNameArrayRetain] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSPropertyNameArrayRetain(_:)
func JSPropertyNameArrayRetain(array JSPropertyNameArrayRef) JSPropertyNameArrayRef {
	result, callErr := TryJSPropertyNameArrayRetain(array)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSStringCopyCFString func(alloc corefoundation.CFAllocatorRef, string_ JSStringRef) corefoundation.CFStringRef
var _jSStringCopyCFStringErr error

// TryJSStringCopyCFString is like [JSStringCopyCFString] but returns an error
// instead of panicking if JSStringCopyCFString is unavailable at run time.
func TryJSStringCopyCFString(alloc corefoundation.CFAllocatorRef, string_ JSStringRef) (corefoundation.CFStringRef, error) {
	if _jSStringCopyCFString == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("JSStringCopyCFString", "10.5", _jSStringCopyCFStringErr)
	}
	return _jSStringCopyCFString(alloc, string_), nil
}

// JSStringCopyCFString creates a Core Foundation string from a JavaScript string.
//
// It panics if JSStringCopyCFString is unavailable at run time;
// use [TryJSStringCopyCFString] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSStringCopyCFString(_:_:)
func JSStringCopyCFString(alloc corefoundation.CFAllocatorRef, string_ JSStringRef) corefoundation.CFStringRef {
	result, callErr := TryJSStringCopyCFString(alloc, string_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSStringCreateWithCFString func(string_ corefoundation.CFStringRef) JSStringRef
var _jSStringCreateWithCFStringErr error

// TryJSStringCreateWithCFString is like [JSStringCreateWithCFString] but returns an error
// instead of panicking if JSStringCreateWithCFString is unavailable at run time.
func TryJSStringCreateWithCFString(string_ corefoundation.CFStringRef) (JSStringRef, error) {
	if _jSStringCreateWithCFString == nil {
		return *new(JSStringRef), symbolCallError("JSStringCreateWithCFString", "10.5", _jSStringCreateWithCFStringErr)
	}
	return _jSStringCreateWithCFString(string_), nil
}

// JSStringCreateWithCFString creates a JavaScript string from a Core Foundation string.
//
// It panics if JSStringCreateWithCFString is unavailable at run time;
// use [TryJSStringCreateWithCFString] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSStringCreateWithCFString(_:)
func JSStringCreateWithCFString(string_ corefoundation.CFStringRef) JSStringRef {
	result, callErr := TryJSStringCreateWithCFString(string_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSStringCreateWithCharacters func(chars *JSChar, numChars uintptr) JSStringRef
var _jSStringCreateWithCharactersErr error

// TryJSStringCreateWithCharacters is like [JSStringCreateWithCharacters] but returns an error
// instead of panicking if JSStringCreateWithCharacters is unavailable at run time.
func TryJSStringCreateWithCharacters(chars *JSChar, numChars uintptr) (JSStringRef, error) {
	if _jSStringCreateWithCharacters == nil {
		return *new(JSStringRef), symbolCallError("JSStringCreateWithCharacters", "10.5", _jSStringCreateWithCharactersErr)
	}
	return _jSStringCreateWithCharacters(chars, numChars), nil
}

// JSStringCreateWithCharacters creates a JavaScript string from a buffer of Unicode characters.
//
// It panics if JSStringCreateWithCharacters is unavailable at run time;
// use [TryJSStringCreateWithCharacters] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSStringCreateWithCharacters(_:_:)
func JSStringCreateWithCharacters(chars *JSChar, numChars uintptr) JSStringRef {
	result, callErr := TryJSStringCreateWithCharacters(chars, numChars)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSStringCreateWithUTF8CString func(string_ string) JSStringRef
var _jSStringCreateWithUTF8CStringErr error

// TryJSStringCreateWithUTF8CString is like [JSStringCreateWithUTF8CString] but returns an error
// instead of panicking if JSStringCreateWithUTF8CString is unavailable at run time.
func TryJSStringCreateWithUTF8CString(string_ string) (JSStringRef, error) {
	if _jSStringCreateWithUTF8CString == nil {
		return *new(JSStringRef), symbolCallError("JSStringCreateWithUTF8CString", "10.5", _jSStringCreateWithUTF8CStringErr)
	}
	return _jSStringCreateWithUTF8CString(string_), nil
}

// JSStringCreateWithUTF8CString creates a JavaScript string from a null-terminated UTF-8 string.
//
// It panics if JSStringCreateWithUTF8CString is unavailable at run time;
// use [TryJSStringCreateWithUTF8CString] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSStringCreateWithUTF8CString(_:)
func JSStringCreateWithUTF8CString(string_ string) JSStringRef {
	result, callErr := TryJSStringCreateWithUTF8CString(string_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSStringGetCharactersPtr func(string_ JSStringRef) *JSChar
var _jSStringGetCharactersPtrErr error

// TryJSStringGetCharactersPtr is like [JSStringGetCharactersPtr] but returns an error
// instead of panicking if JSStringGetCharactersPtr is unavailable at run time.
func TryJSStringGetCharactersPtr(string_ JSStringRef) (*JSChar, error) {
	if _jSStringGetCharactersPtr == nil {
		return nil, symbolCallError("JSStringGetCharactersPtr", "10.5", _jSStringGetCharactersPtrErr)
	}
	return _jSStringGetCharactersPtr(string_), nil
}

// JSStringGetCharactersPtr returns a pointer to the Unicode character buffer that serves as the backing store for a JavaScript string.
//
// It panics if JSStringGetCharactersPtr is unavailable at run time;
// use [TryJSStringGetCharactersPtr] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSStringGetCharactersPtr(_:)
func JSStringGetCharactersPtr(string_ JSStringRef) *JSChar {
	result, callErr := TryJSStringGetCharactersPtr(string_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSStringGetLength func(string_ JSStringRef) uintptr
var _jSStringGetLengthErr error

// TryJSStringGetLength is like [JSStringGetLength] but returns an error
// instead of panicking if JSStringGetLength is unavailable at run time.
func TryJSStringGetLength(string_ JSStringRef) (uintptr, error) {
	if _jSStringGetLength == nil {
		return 0, symbolCallError("JSStringGetLength", "10.5", _jSStringGetLengthErr)
	}
	return _jSStringGetLength(string_), nil
}

// JSStringGetLength returns the number of Unicode characters in a JavaScript string.
//
// It panics if JSStringGetLength is unavailable at run time;
// use [TryJSStringGetLength] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSStringGetLength(_:)
func JSStringGetLength(string_ JSStringRef) uintptr {
	result, callErr := TryJSStringGetLength(string_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSStringGetMaximumUTF8CStringSize func(string_ JSStringRef) uintptr
var _jSStringGetMaximumUTF8CStringSizeErr error

// TryJSStringGetMaximumUTF8CStringSize is like [JSStringGetMaximumUTF8CStringSize] but returns an error
// instead of panicking if JSStringGetMaximumUTF8CStringSize is unavailable at run time.
func TryJSStringGetMaximumUTF8CStringSize(string_ JSStringRef) (uintptr, error) {
	if _jSStringGetMaximumUTF8CStringSize == nil {
		return 0, symbolCallError("JSStringGetMaximumUTF8CStringSize", "10.5", _jSStringGetMaximumUTF8CStringSizeErr)
	}
	return _jSStringGetMaximumUTF8CStringSize(string_), nil
}

// JSStringGetMaximumUTF8CStringSize returns the maximum number of bytes a JavaScript string uses when you convert it into a null-terminated UTF-8 string.
//
// It panics if JSStringGetMaximumUTF8CStringSize is unavailable at run time;
// use [TryJSStringGetMaximumUTF8CStringSize] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSStringGetMaximumUTF8CStringSize(_:)
func JSStringGetMaximumUTF8CStringSize(string_ JSStringRef) uintptr {
	result, callErr := TryJSStringGetMaximumUTF8CStringSize(string_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSStringGetUTF8CString func(string_ JSStringRef, buffer *byte, bufferSize uintptr) uintptr
var _jSStringGetUTF8CStringErr error

// TryJSStringGetUTF8CString is like [JSStringGetUTF8CString] but returns an error
// instead of panicking if JSStringGetUTF8CString is unavailable at run time.
func TryJSStringGetUTF8CString(string_ JSStringRef, buffer *byte, bufferSize uintptr) (uintptr, error) {
	if _jSStringGetUTF8CString == nil {
		return 0, symbolCallError("JSStringGetUTF8CString", "10.5", _jSStringGetUTF8CStringErr)
	}
	return _jSStringGetUTF8CString(string_, buffer, bufferSize), nil
}

// JSStringGetUTF8CString converts a JavaScript string into a null-terminated UTF-8 string, and copies the result into an external byte buffer.
//
// It panics if JSStringGetUTF8CString is unavailable at run time;
// use [TryJSStringGetUTF8CString] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSStringGetUTF8CString(_:_:_:)
func JSStringGetUTF8CString(string_ JSStringRef, buffer *byte, bufferSize uintptr) uintptr {
	result, callErr := TryJSStringGetUTF8CString(string_, buffer, bufferSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSStringIsEqual func(a JSStringRef, b JSStringRef) bool
var _jSStringIsEqualErr error

// TryJSStringIsEqual is like [JSStringIsEqual] but returns an error
// instead of panicking if JSStringIsEqual is unavailable at run time.
func TryJSStringIsEqual(a JSStringRef, b JSStringRef) (bool, error) {
	if _jSStringIsEqual == nil {
		return false, symbolCallError("JSStringIsEqual", "10.5", _jSStringIsEqualErr)
	}
	return _jSStringIsEqual(a, b), nil
}

// JSStringIsEqual tests whether two JavaScript strings match.
//
// It panics if JSStringIsEqual is unavailable at run time;
// use [TryJSStringIsEqual] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSStringIsEqual(_:_:)
func JSStringIsEqual(a JSStringRef, b JSStringRef) bool {
	result, callErr := TryJSStringIsEqual(a, b)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSStringIsEqualToUTF8CString func(a JSStringRef, b string) bool
var _jSStringIsEqualToUTF8CStringErr error

// TryJSStringIsEqualToUTF8CString is like [JSStringIsEqualToUTF8CString] but returns an error
// instead of panicking if JSStringIsEqualToUTF8CString is unavailable at run time.
func TryJSStringIsEqualToUTF8CString(a JSStringRef, b string) (bool, error) {
	if _jSStringIsEqualToUTF8CString == nil {
		return false, symbolCallError("JSStringIsEqualToUTF8CString", "10.5", _jSStringIsEqualToUTF8CStringErr)
	}
	return _jSStringIsEqualToUTF8CString(a, b), nil
}

// JSStringIsEqualToUTF8CString tests whether a JavaScript string matches a null-terminated UTF-8 string.
//
// It panics if JSStringIsEqualToUTF8CString is unavailable at run time;
// use [TryJSStringIsEqualToUTF8CString] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSStringIsEqualToUTF8CString(_:_:)
func JSStringIsEqualToUTF8CString(a JSStringRef, b string) bool {
	result, callErr := TryJSStringIsEqualToUTF8CString(a, b)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSStringRelease func(string_ JSStringRef)
var _jSStringReleaseErr error

// TryJSStringRelease is like [JSStringRelease] but returns an error
// instead of panicking if JSStringRelease is unavailable at run time.
func TryJSStringRelease(string_ JSStringRef) error {
	if _jSStringRelease == nil {
		return symbolCallError("JSStringRelease", "10.5", _jSStringReleaseErr)
	}
	_jSStringRelease(string_)
	return nil
}

// JSStringRelease releases a JavaScript string.
//
// It panics if JSStringRelease is unavailable at run time;
// use [TryJSStringRelease] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSStringRelease(_:)
func JSStringRelease(string_ JSStringRef) {
	if callErr := TryJSStringRelease(string_); callErr != nil {
		panic(callErr)
	}
}

var _jSStringRetain func(string_ JSStringRef) JSStringRef
var _jSStringRetainErr error

// TryJSStringRetain is like [JSStringRetain] but returns an error
// instead of panicking if JSStringRetain is unavailable at run time.
func TryJSStringRetain(string_ JSStringRef) (JSStringRef, error) {
	if _jSStringRetain == nil {
		return *new(JSStringRef), symbolCallError("JSStringRetain", "10.5", _jSStringRetainErr)
	}
	return _jSStringRetain(string_), nil
}

// JSStringRetain retains a JavaScript string.
//
// It panics if JSStringRetain is unavailable at run time;
// use [TryJSStringRetain] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSStringRetain(_:)
func JSStringRetain(string_ JSStringRef) JSStringRef {
	result, callErr := TryJSStringRetain(string_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueCompare func(ctx JSContextRef, left JSValueRef, right JSValueRef, exception *JSValueRef) JSRelationCondition
var _jSValueCompareErr error

// TryJSValueCompare is like [JSValueCompare] but returns an error
// instead of panicking if JSValueCompare is unavailable at run time.
func TryJSValueCompare(ctx JSContextRef, left JSValueRef, right JSValueRef, exception *JSValueRef) (JSRelationCondition, error) {
	if _jSValueCompare == nil {
		return *new(JSRelationCondition), symbolCallError("JSValueCompare", "15.0", _jSValueCompareErr)
	}
	return _jSValueCompare(ctx, left, right, exception), nil
}

// JSValueCompare.
//
// It panics if JSValueCompare is unavailable at run time;
// use [TryJSValueCompare] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueCompare(_:_:_:_:)
func JSValueCompare(ctx JSContextRef, left JSValueRef, right JSValueRef, exception *JSValueRef) JSRelationCondition {
	result, callErr := TryJSValueCompare(ctx, left, right, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueCompareDouble func(ctx JSContextRef, left JSValueRef, right float64, exception *JSValueRef) JSRelationCondition
var _jSValueCompareDoubleErr error

// TryJSValueCompareDouble is like [JSValueCompareDouble] but returns an error
// instead of panicking if JSValueCompareDouble is unavailable at run time.
func TryJSValueCompareDouble(ctx JSContextRef, left JSValueRef, right float64, exception *JSValueRef) (JSRelationCondition, error) {
	if _jSValueCompareDouble == nil {
		return *new(JSRelationCondition), symbolCallError("JSValueCompareDouble", "15.0", _jSValueCompareDoubleErr)
	}
	return _jSValueCompareDouble(ctx, left, right, exception), nil
}

// JSValueCompareDouble.
//
// It panics if JSValueCompareDouble is unavailable at run time;
// use [TryJSValueCompareDouble] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueCompareDouble(_:_:_:_:)
func JSValueCompareDouble(ctx JSContextRef, left JSValueRef, right float64, exception *JSValueRef) JSRelationCondition {
	result, callErr := TryJSValueCompareDouble(ctx, left, right, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueCompareInt64 func(ctx JSContextRef, left JSValueRef, right int64, exception *JSValueRef) JSRelationCondition
var _jSValueCompareInt64Err error

// TryJSValueCompareInt64 is like [JSValueCompareInt64] but returns an error
// instead of panicking if JSValueCompareInt64 is unavailable at run time.
func TryJSValueCompareInt64(ctx JSContextRef, left JSValueRef, right int64, exception *JSValueRef) (JSRelationCondition, error) {
	if _jSValueCompareInt64 == nil {
		return *new(JSRelationCondition), symbolCallError("JSValueCompareInt64", "15.0", _jSValueCompareInt64Err)
	}
	return _jSValueCompareInt64(ctx, left, right, exception), nil
}

// JSValueCompareInt64.
//
// It panics if JSValueCompareInt64 is unavailable at run time;
// use [TryJSValueCompareInt64] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueCompareInt64(_:_:_:_:)
func JSValueCompareInt64(ctx JSContextRef, left JSValueRef, right int64, exception *JSValueRef) JSRelationCondition {
	result, callErr := TryJSValueCompareInt64(ctx, left, right, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueCompareUInt64 func(ctx JSContextRef, left JSValueRef, right uint64, exception *JSValueRef) JSRelationCondition
var _jSValueCompareUInt64Err error

// TryJSValueCompareUInt64 is like [JSValueCompareUInt64] but returns an error
// instead of panicking if JSValueCompareUInt64 is unavailable at run time.
func TryJSValueCompareUInt64(ctx JSContextRef, left JSValueRef, right uint64, exception *JSValueRef) (JSRelationCondition, error) {
	if _jSValueCompareUInt64 == nil {
		return *new(JSRelationCondition), symbolCallError("JSValueCompareUInt64", "15.0", _jSValueCompareUInt64Err)
	}
	return _jSValueCompareUInt64(ctx, left, right, exception), nil
}

// JSValueCompareUInt64.
//
// It panics if JSValueCompareUInt64 is unavailable at run time;
// use [TryJSValueCompareUInt64] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueCompareUInt64(_:_:_:_:)
func JSValueCompareUInt64(ctx JSContextRef, left JSValueRef, right uint64, exception *JSValueRef) JSRelationCondition {
	result, callErr := TryJSValueCompareUInt64(ctx, left, right, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueCreateJSONString func(ctx JSContextRef, value JSValueRef, indent uint32, exception *JSValueRef) JSStringRef
var _jSValueCreateJSONStringErr error

// TryJSValueCreateJSONString is like [JSValueCreateJSONString] but returns an error
// instead of panicking if JSValueCreateJSONString is unavailable at run time.
func TryJSValueCreateJSONString(ctx JSContextRef, value JSValueRef, indent uint32, exception *JSValueRef) (JSStringRef, error) {
	if _jSValueCreateJSONString == nil {
		return *new(JSStringRef), symbolCallError("JSValueCreateJSONString", "10.7", _jSValueCreateJSONStringErr)
	}
	return _jSValueCreateJSONString(ctx, value, indent, exception), nil
}

// JSValueCreateJSONString creates a JavaScript string that contains the JSON-serialized representation of a JavaScript value.
//
// It panics if JSValueCreateJSONString is unavailable at run time;
// use [TryJSValueCreateJSONString] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueCreateJSONString(_:_:_:_:)
func JSValueCreateJSONString(ctx JSContextRef, value JSValueRef, indent uint32, exception *JSValueRef) JSStringRef {
	result, callErr := TryJSValueCreateJSONString(ctx, value, indent, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueGetType func(ctx JSContextRef, value JSValueRef) JSType
var _jSValueGetTypeErr error

// TryJSValueGetType is like [JSValueGetType] but returns an error
// instead of panicking if JSValueGetType is unavailable at run time.
func TryJSValueGetType(ctx JSContextRef, value JSValueRef) (JSType, error) {
	if _jSValueGetType == nil {
		return *new(JSType), symbolCallError("JSValueGetType", "10.5", _jSValueGetTypeErr)
	}
	return _jSValueGetType(ctx, value), nil
}

// JSValueGetType returns a JavaScript value’s type.
//
// It panics if JSValueGetType is unavailable at run time;
// use [TryJSValueGetType] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueGetType(_:_:)
func JSValueGetType(ctx JSContextRef, value JSValueRef) JSType {
	result, callErr := TryJSValueGetType(ctx, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueGetTypedArrayType func(ctx JSContextRef, value JSValueRef, exception *JSValueRef) JSTypedArrayType
var _jSValueGetTypedArrayTypeErr error

// TryJSValueGetTypedArrayType is like [JSValueGetTypedArrayType] but returns an error
// instead of panicking if JSValueGetTypedArrayType is unavailable at run time.
func TryJSValueGetTypedArrayType(ctx JSContextRef, value JSValueRef, exception *JSValueRef) (JSTypedArrayType, error) {
	if _jSValueGetTypedArrayType == nil {
		return *new(JSTypedArrayType), symbolCallError("JSValueGetTypedArrayType", "10.12", _jSValueGetTypedArrayTypeErr)
	}
	return _jSValueGetTypedArrayType(ctx, value, exception), nil
}

// JSValueGetTypedArrayType returns a JavaScript value’s typed array type.
//
// It panics if JSValueGetTypedArrayType is unavailable at run time;
// use [TryJSValueGetTypedArrayType] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueGetTypedArrayType(_:_:_:)
func JSValueGetTypedArrayType(ctx JSContextRef, value JSValueRef, exception *JSValueRef) JSTypedArrayType {
	result, callErr := TryJSValueGetTypedArrayType(ctx, value, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueIsArray func(ctx JSContextRef, value JSValueRef) bool
var _jSValueIsArrayErr error

// TryJSValueIsArray is like [JSValueIsArray] but returns an error
// instead of panicking if JSValueIsArray is unavailable at run time.
func TryJSValueIsArray(ctx JSContextRef, value JSValueRef) (bool, error) {
	if _jSValueIsArray == nil {
		return false, symbolCallError("JSValueIsArray", "10.11", _jSValueIsArrayErr)
	}
	return _jSValueIsArray(ctx, value), nil
}

// JSValueIsArray tests whether a JavaScript value is an array.
//
// It panics if JSValueIsArray is unavailable at run time;
// use [TryJSValueIsArray] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueIsArray(_:_:)
func JSValueIsArray(ctx JSContextRef, value JSValueRef) bool {
	result, callErr := TryJSValueIsArray(ctx, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueIsBigInt func(ctx JSContextRef, value JSValueRef) bool
var _jSValueIsBigIntErr error

// TryJSValueIsBigInt is like [JSValueIsBigInt] but returns an error
// instead of panicking if JSValueIsBigInt is unavailable at run time.
func TryJSValueIsBigInt(ctx JSContextRef, value JSValueRef) (bool, error) {
	if _jSValueIsBigInt == nil {
		return false, symbolCallError("JSValueIsBigInt", "15.0", _jSValueIsBigIntErr)
	}
	return _jSValueIsBigInt(ctx, value), nil
}

// JSValueIsBigInt.
//
// It panics if JSValueIsBigInt is unavailable at run time;
// use [TryJSValueIsBigInt] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueIsBigInt(_:_:)
func JSValueIsBigInt(ctx JSContextRef, value JSValueRef) bool {
	result, callErr := TryJSValueIsBigInt(ctx, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueIsBoolean func(ctx JSContextRef, value JSValueRef) bool
var _jSValueIsBooleanErr error

// TryJSValueIsBoolean is like [JSValueIsBoolean] but returns an error
// instead of panicking if JSValueIsBoolean is unavailable at run time.
func TryJSValueIsBoolean(ctx JSContextRef, value JSValueRef) (bool, error) {
	if _jSValueIsBoolean == nil {
		return false, symbolCallError("JSValueIsBoolean", "10.5", _jSValueIsBooleanErr)
	}
	return _jSValueIsBoolean(ctx, value), nil
}

// JSValueIsBoolean tests whether a JavaScript value is Boolean.
//
// It panics if JSValueIsBoolean is unavailable at run time;
// use [TryJSValueIsBoolean] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueIsBoolean(_:_:)
func JSValueIsBoolean(ctx JSContextRef, value JSValueRef) bool {
	result, callErr := TryJSValueIsBoolean(ctx, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueIsDate func(ctx JSContextRef, value JSValueRef) bool
var _jSValueIsDateErr error

// TryJSValueIsDate is like [JSValueIsDate] but returns an error
// instead of panicking if JSValueIsDate is unavailable at run time.
func TryJSValueIsDate(ctx JSContextRef, value JSValueRef) (bool, error) {
	if _jSValueIsDate == nil {
		return false, symbolCallError("JSValueIsDate", "10.11", _jSValueIsDateErr)
	}
	return _jSValueIsDate(ctx, value), nil
}

// JSValueIsDate tests whether a JavaScript value is a date.
//
// It panics if JSValueIsDate is unavailable at run time;
// use [TryJSValueIsDate] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueIsDate(_:_:)
func JSValueIsDate(ctx JSContextRef, value JSValueRef) bool {
	result, callErr := TryJSValueIsDate(ctx, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueIsEqual func(ctx JSContextRef, a JSValueRef, b JSValueRef, exception *JSValueRef) bool
var _jSValueIsEqualErr error

// TryJSValueIsEqual is like [JSValueIsEqual] but returns an error
// instead of panicking if JSValueIsEqual is unavailable at run time.
func TryJSValueIsEqual(ctx JSContextRef, a JSValueRef, b JSValueRef, exception *JSValueRef) (bool, error) {
	if _jSValueIsEqual == nil {
		return false, symbolCallError("JSValueIsEqual", "10.5", _jSValueIsEqualErr)
	}
	return _jSValueIsEqual(ctx, a, b, exception), nil
}

// JSValueIsEqual tests whether two JavaScript values are equal.
//
// It panics if JSValueIsEqual is unavailable at run time;
// use [TryJSValueIsEqual] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueIsEqual(_:_:_:_:)
func JSValueIsEqual(ctx JSContextRef, a JSValueRef, b JSValueRef, exception *JSValueRef) bool {
	result, callErr := TryJSValueIsEqual(ctx, a, b, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueIsInstanceOfConstructor func(ctx JSContextRef, value JSValueRef, constructor JSObjectRef, exception *JSValueRef) bool
var _jSValueIsInstanceOfConstructorErr error

// TryJSValueIsInstanceOfConstructor is like [JSValueIsInstanceOfConstructor] but returns an error
// instead of panicking if JSValueIsInstanceOfConstructor is unavailable at run time.
func TryJSValueIsInstanceOfConstructor(ctx JSContextRef, value JSValueRef, constructor JSObjectRef, exception *JSValueRef) (bool, error) {
	if _jSValueIsInstanceOfConstructor == nil {
		return false, symbolCallError("JSValueIsInstanceOfConstructor", "10.5", _jSValueIsInstanceOfConstructorErr)
	}
	return _jSValueIsInstanceOfConstructor(ctx, value, constructor, exception), nil
}

// JSValueIsInstanceOfConstructor tests whether a JavaScript value is an object that the specified constructor creates.
//
// It panics if JSValueIsInstanceOfConstructor is unavailable at run time;
// use [TryJSValueIsInstanceOfConstructor] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueIsInstanceOfConstructor(_:_:_:_:)
func JSValueIsInstanceOfConstructor(ctx JSContextRef, value JSValueRef, constructor JSObjectRef, exception *JSValueRef) bool {
	result, callErr := TryJSValueIsInstanceOfConstructor(ctx, value, constructor, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueIsNull func(ctx JSContextRef, value JSValueRef) bool
var _jSValueIsNullErr error

// TryJSValueIsNull is like [JSValueIsNull] but returns an error
// instead of panicking if JSValueIsNull is unavailable at run time.
func TryJSValueIsNull(ctx JSContextRef, value JSValueRef) (bool, error) {
	if _jSValueIsNull == nil {
		return false, symbolCallError("JSValueIsNull", "10.5", _jSValueIsNullErr)
	}
	return _jSValueIsNull(ctx, value), nil
}

// JSValueIsNull tests whether a JavaScript value’s type is the null type.
//
// It panics if JSValueIsNull is unavailable at run time;
// use [TryJSValueIsNull] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueIsNull(_:_:)
func JSValueIsNull(ctx JSContextRef, value JSValueRef) bool {
	result, callErr := TryJSValueIsNull(ctx, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueIsNumber func(ctx JSContextRef, value JSValueRef) bool
var _jSValueIsNumberErr error

// TryJSValueIsNumber is like [JSValueIsNumber] but returns an error
// instead of panicking if JSValueIsNumber is unavailable at run time.
func TryJSValueIsNumber(ctx JSContextRef, value JSValueRef) (bool, error) {
	if _jSValueIsNumber == nil {
		return false, symbolCallError("JSValueIsNumber", "10.5", _jSValueIsNumberErr)
	}
	return _jSValueIsNumber(ctx, value), nil
}

// JSValueIsNumber tests whether a JavaScript value’s type is the number type.
//
// It panics if JSValueIsNumber is unavailable at run time;
// use [TryJSValueIsNumber] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueIsNumber(_:_:)
func JSValueIsNumber(ctx JSContextRef, value JSValueRef) bool {
	result, callErr := TryJSValueIsNumber(ctx, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueIsObject func(ctx JSContextRef, value JSValueRef) bool
var _jSValueIsObjectErr error

// TryJSValueIsObject is like [JSValueIsObject] but returns an error
// instead of panicking if JSValueIsObject is unavailable at run time.
func TryJSValueIsObject(ctx JSContextRef, value JSValueRef) (bool, error) {
	if _jSValueIsObject == nil {
		return false, symbolCallError("JSValueIsObject", "10.5", _jSValueIsObjectErr)
	}
	return _jSValueIsObject(ctx, value), nil
}

// JSValueIsObject tests whether a JavaScript value’s type is the object type.
//
// It panics if JSValueIsObject is unavailable at run time;
// use [TryJSValueIsObject] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueIsObject(_:_:)
func JSValueIsObject(ctx JSContextRef, value JSValueRef) bool {
	result, callErr := TryJSValueIsObject(ctx, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueIsObjectOfClass func(ctx JSContextRef, value JSValueRef, jsClass JSClassRef) bool
var _jSValueIsObjectOfClassErr error

// TryJSValueIsObjectOfClass is like [JSValueIsObjectOfClass] but returns an error
// instead of panicking if JSValueIsObjectOfClass is unavailable at run time.
func TryJSValueIsObjectOfClass(ctx JSContextRef, value JSValueRef, jsClass JSClassRef) (bool, error) {
	if _jSValueIsObjectOfClass == nil {
		return false, symbolCallError("JSValueIsObjectOfClass", "10.5", _jSValueIsObjectOfClassErr)
	}
	return _jSValueIsObjectOfClass(ctx, value, jsClass), nil
}

// JSValueIsObjectOfClass tests whether a JavaScript value is an object with a specified class in its class chain.
//
// It panics if JSValueIsObjectOfClass is unavailable at run time;
// use [TryJSValueIsObjectOfClass] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueIsObjectOfClass(_:_:_:)
func JSValueIsObjectOfClass(ctx JSContextRef, value JSValueRef, jsClass JSClassRef) bool {
	result, callErr := TryJSValueIsObjectOfClass(ctx, value, jsClass)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueIsStrictEqual func(ctx JSContextRef, a JSValueRef, b JSValueRef) bool
var _jSValueIsStrictEqualErr error

// TryJSValueIsStrictEqual is like [JSValueIsStrictEqual] but returns an error
// instead of panicking if JSValueIsStrictEqual is unavailable at run time.
func TryJSValueIsStrictEqual(ctx JSContextRef, a JSValueRef, b JSValueRef) (bool, error) {
	if _jSValueIsStrictEqual == nil {
		return false, symbolCallError("JSValueIsStrictEqual", "10.5", _jSValueIsStrictEqualErr)
	}
	return _jSValueIsStrictEqual(ctx, a, b), nil
}

// JSValueIsStrictEqual tests whether two JavaScript values are strict equal.
//
// It panics if JSValueIsStrictEqual is unavailable at run time;
// use [TryJSValueIsStrictEqual] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueIsStrictEqual(_:_:_:)
func JSValueIsStrictEqual(ctx JSContextRef, a JSValueRef, b JSValueRef) bool {
	result, callErr := TryJSValueIsStrictEqual(ctx, a, b)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueIsString func(ctx JSContextRef, value JSValueRef) bool
var _jSValueIsStringErr error

// TryJSValueIsString is like [JSValueIsString] but returns an error
// instead of panicking if JSValueIsString is unavailable at run time.
func TryJSValueIsString(ctx JSContextRef, value JSValueRef) (bool, error) {
	if _jSValueIsString == nil {
		return false, symbolCallError("JSValueIsString", "10.5", _jSValueIsStringErr)
	}
	return _jSValueIsString(ctx, value), nil
}

// JSValueIsString tests whether a JavaScript value’s type is the string type.
//
// It panics if JSValueIsString is unavailable at run time;
// use [TryJSValueIsString] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueIsString(_:_:)
func JSValueIsString(ctx JSContextRef, value JSValueRef) bool {
	result, callErr := TryJSValueIsString(ctx, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueIsSymbol func(ctx JSContextRef, value JSValueRef) bool
var _jSValueIsSymbolErr error

// TryJSValueIsSymbol is like [JSValueIsSymbol] but returns an error
// instead of panicking if JSValueIsSymbol is unavailable at run time.
func TryJSValueIsSymbol(ctx JSContextRef, value JSValueRef) (bool, error) {
	if _jSValueIsSymbol == nil {
		return false, symbolCallError("JSValueIsSymbol", "10.15", _jSValueIsSymbolErr)
	}
	return _jSValueIsSymbol(ctx, value), nil
}

// JSValueIsSymbol tests whether a JavaScript value’s type is the symbol type.
//
// It panics if JSValueIsSymbol is unavailable at run time;
// use [TryJSValueIsSymbol] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueIsSymbol(_:_:)
func JSValueIsSymbol(ctx JSContextRef, value JSValueRef) bool {
	result, callErr := TryJSValueIsSymbol(ctx, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueIsUndefined func(ctx JSContextRef, value JSValueRef) bool
var _jSValueIsUndefinedErr error

// TryJSValueIsUndefined is like [JSValueIsUndefined] but returns an error
// instead of panicking if JSValueIsUndefined is unavailable at run time.
func TryJSValueIsUndefined(ctx JSContextRef, value JSValueRef) (bool, error) {
	if _jSValueIsUndefined == nil {
		return false, symbolCallError("JSValueIsUndefined", "10.5", _jSValueIsUndefinedErr)
	}
	return _jSValueIsUndefined(ctx, value), nil
}

// JSValueIsUndefined tests whether a JavaScript value’s type is the undefined type.
//
// It panics if JSValueIsUndefined is unavailable at run time;
// use [TryJSValueIsUndefined] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueIsUndefined(_:_:)
func JSValueIsUndefined(ctx JSContextRef, value JSValueRef) bool {
	result, callErr := TryJSValueIsUndefined(ctx, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueMakeBoolean func(ctx JSContextRef, boolean bool) JSValueRef
var _jSValueMakeBooleanErr error

// TryJSValueMakeBoolean is like [JSValueMakeBoolean] but returns an error
// instead of panicking if JSValueMakeBoolean is unavailable at run time.
func TryJSValueMakeBoolean(ctx JSContextRef, boolean bool) (JSValueRef, error) {
	if _jSValueMakeBoolean == nil {
		return *new(JSValueRef), symbolCallError("JSValueMakeBoolean", "10.5", _jSValueMakeBooleanErr)
	}
	return _jSValueMakeBoolean(ctx, boolean), nil
}

// JSValueMakeBoolean creates a JavaScript Boolean value.
//
// It panics if JSValueMakeBoolean is unavailable at run time;
// use [TryJSValueMakeBoolean] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueMakeBoolean(_:_:)
func JSValueMakeBoolean(ctx JSContextRef, boolean bool) JSValueRef {
	result, callErr := TryJSValueMakeBoolean(ctx, boolean)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueMakeFromJSONString func(ctx JSContextRef, string_ JSStringRef) JSValueRef
var _jSValueMakeFromJSONStringErr error

// TryJSValueMakeFromJSONString is like [JSValueMakeFromJSONString] but returns an error
// instead of panicking if JSValueMakeFromJSONString is unavailable at run time.
func TryJSValueMakeFromJSONString(ctx JSContextRef, string_ JSStringRef) (JSValueRef, error) {
	if _jSValueMakeFromJSONString == nil {
		return *new(JSValueRef), symbolCallError("JSValueMakeFromJSONString", "10.7", _jSValueMakeFromJSONStringErr)
	}
	return _jSValueMakeFromJSONString(ctx, string_), nil
}

// JSValueMakeFromJSONString creates a JavaScript value from a JSON-formatted string.
//
// It panics if JSValueMakeFromJSONString is unavailable at run time;
// use [TryJSValueMakeFromJSONString] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueMakeFromJSONString(_:_:)
func JSValueMakeFromJSONString(ctx JSContextRef, string_ JSStringRef) JSValueRef {
	result, callErr := TryJSValueMakeFromJSONString(ctx, string_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueMakeNull func(ctx JSContextRef) JSValueRef
var _jSValueMakeNullErr error

// TryJSValueMakeNull is like [JSValueMakeNull] but returns an error
// instead of panicking if JSValueMakeNull is unavailable at run time.
func TryJSValueMakeNull(ctx JSContextRef) (JSValueRef, error) {
	if _jSValueMakeNull == nil {
		return *new(JSValueRef), symbolCallError("JSValueMakeNull", "10.5", _jSValueMakeNullErr)
	}
	return _jSValueMakeNull(ctx), nil
}

// JSValueMakeNull creates a JavaScript value of the null type.
//
// It panics if JSValueMakeNull is unavailable at run time;
// use [TryJSValueMakeNull] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueMakeNull(_:)
func JSValueMakeNull(ctx JSContextRef) JSValueRef {
	result, callErr := TryJSValueMakeNull(ctx)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueMakeNumber func(ctx JSContextRef, number float64) JSValueRef
var _jSValueMakeNumberErr error

// TryJSValueMakeNumber is like [JSValueMakeNumber] but returns an error
// instead of panicking if JSValueMakeNumber is unavailable at run time.
func TryJSValueMakeNumber(ctx JSContextRef, number float64) (JSValueRef, error) {
	if _jSValueMakeNumber == nil {
		return *new(JSValueRef), symbolCallError("JSValueMakeNumber", "10.5", _jSValueMakeNumberErr)
	}
	return _jSValueMakeNumber(ctx, number), nil
}

// JSValueMakeNumber creates a JavaScript value of the number type.
//
// It panics if JSValueMakeNumber is unavailable at run time;
// use [TryJSValueMakeNumber] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueMakeNumber(_:_:)
func JSValueMakeNumber(ctx JSContextRef, number float64) JSValueRef {
	result, callErr := TryJSValueMakeNumber(ctx, number)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueMakeString func(ctx JSContextRef, string_ JSStringRef) JSValueRef
var _jSValueMakeStringErr error

// TryJSValueMakeString is like [JSValueMakeString] but returns an error
// instead of panicking if JSValueMakeString is unavailable at run time.
func TryJSValueMakeString(ctx JSContextRef, string_ JSStringRef) (JSValueRef, error) {
	if _jSValueMakeString == nil {
		return *new(JSValueRef), symbolCallError("JSValueMakeString", "10.5", _jSValueMakeStringErr)
	}
	return _jSValueMakeString(ctx, string_), nil
}

// JSValueMakeString creates a JavaScript value of the string type.
//
// It panics if JSValueMakeString is unavailable at run time;
// use [TryJSValueMakeString] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueMakeString(_:_:)
func JSValueMakeString(ctx JSContextRef, string_ JSStringRef) JSValueRef {
	result, callErr := TryJSValueMakeString(ctx, string_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueMakeSymbol func(ctx JSContextRef, description JSStringRef) JSValueRef
var _jSValueMakeSymbolErr error

// TryJSValueMakeSymbol is like [JSValueMakeSymbol] but returns an error
// instead of panicking if JSValueMakeSymbol is unavailable at run time.
func TryJSValueMakeSymbol(ctx JSContextRef, description JSStringRef) (JSValueRef, error) {
	if _jSValueMakeSymbol == nil {
		return *new(JSValueRef), symbolCallError("JSValueMakeSymbol", "10.15", _jSValueMakeSymbolErr)
	}
	return _jSValueMakeSymbol(ctx, description), nil
}

// JSValueMakeSymbol creates a JavaScript value of the symbol type.
//
// It panics if JSValueMakeSymbol is unavailable at run time;
// use [TryJSValueMakeSymbol] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueMakeSymbol(_:_:)
func JSValueMakeSymbol(ctx JSContextRef, description JSStringRef) JSValueRef {
	result, callErr := TryJSValueMakeSymbol(ctx, description)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueMakeUndefined func(ctx JSContextRef) JSValueRef
var _jSValueMakeUndefinedErr error

// TryJSValueMakeUndefined is like [JSValueMakeUndefined] but returns an error
// instead of panicking if JSValueMakeUndefined is unavailable at run time.
func TryJSValueMakeUndefined(ctx JSContextRef) (JSValueRef, error) {
	if _jSValueMakeUndefined == nil {
		return *new(JSValueRef), symbolCallError("JSValueMakeUndefined", "10.5", _jSValueMakeUndefinedErr)
	}
	return _jSValueMakeUndefined(ctx), nil
}

// JSValueMakeUndefined creates a JavaScript value of the undefined type.
//
// It panics if JSValueMakeUndefined is unavailable at run time;
// use [TryJSValueMakeUndefined] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueMakeUndefined(_:)
func JSValueMakeUndefined(ctx JSContextRef) JSValueRef {
	result, callErr := TryJSValueMakeUndefined(ctx)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueProtect func(ctx JSContextRef, value JSValueRef)
var _jSValueProtectErr error

// TryJSValueProtect is like [JSValueProtect] but returns an error
// instead of panicking if JSValueProtect is unavailable at run time.
func TryJSValueProtect(ctx JSContextRef, value JSValueRef) error {
	if _jSValueProtect == nil {
		return symbolCallError("JSValueProtect", "10.5", _jSValueProtectErr)
	}
	_jSValueProtect(ctx, value)
	return nil
}

// JSValueProtect protects a JavaScript value from garbage collection.
//
// It panics if JSValueProtect is unavailable at run time;
// use [TryJSValueProtect] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueProtect(_:_:)
func JSValueProtect(ctx JSContextRef, value JSValueRef) {
	if callErr := TryJSValueProtect(ctx, value); callErr != nil {
		panic(callErr)
	}
}

var _jSValueToBoolean func(ctx JSContextRef, value JSValueRef) bool
var _jSValueToBooleanErr error

// TryJSValueToBoolean is like [JSValueToBoolean] but returns an error
// instead of panicking if JSValueToBoolean is unavailable at run time.
func TryJSValueToBoolean(ctx JSContextRef, value JSValueRef) (bool, error) {
	if _jSValueToBoolean == nil {
		return false, symbolCallError("JSValueToBoolean", "10.5", _jSValueToBooleanErr)
	}
	return _jSValueToBoolean(ctx, value), nil
}

// JSValueToBoolean converts a JavaScript value to a Boolean and returns the resulting Boolean.
//
// It panics if JSValueToBoolean is unavailable at run time;
// use [TryJSValueToBoolean] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueToBoolean(_:_:)
func JSValueToBoolean(ctx JSContextRef, value JSValueRef) bool {
	result, callErr := TryJSValueToBoolean(ctx, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueToInt32 func(ctx JSContextRef, value JSValueRef, exception *JSValueRef) int32
var _jSValueToInt32Err error

// TryJSValueToInt32 is like [JSValueToInt32] but returns an error
// instead of panicking if JSValueToInt32 is unavailable at run time.
func TryJSValueToInt32(ctx JSContextRef, value JSValueRef, exception *JSValueRef) (int32, error) {
	if _jSValueToInt32 == nil {
		return 0, symbolCallError("JSValueToInt32", "15.0", _jSValueToInt32Err)
	}
	return _jSValueToInt32(ctx, value, exception), nil
}

// JSValueToInt32.
//
// It panics if JSValueToInt32 is unavailable at run time;
// use [TryJSValueToInt32] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueToInt32(_:_:_:)
func JSValueToInt32(ctx JSContextRef, value JSValueRef, exception *JSValueRef) int32 {
	result, callErr := TryJSValueToInt32(ctx, value, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueToInt64 func(ctx JSContextRef, value JSValueRef, exception *JSValueRef) int64
var _jSValueToInt64Err error

// TryJSValueToInt64 is like [JSValueToInt64] but returns an error
// instead of panicking if JSValueToInt64 is unavailable at run time.
func TryJSValueToInt64(ctx JSContextRef, value JSValueRef, exception *JSValueRef) (int64, error) {
	if _jSValueToInt64 == nil {
		return 0, symbolCallError("JSValueToInt64", "15.0", _jSValueToInt64Err)
	}
	return _jSValueToInt64(ctx, value, exception), nil
}

// JSValueToInt64.
//
// It panics if JSValueToInt64 is unavailable at run time;
// use [TryJSValueToInt64] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueToInt64(_:_:_:)
func JSValueToInt64(ctx JSContextRef, value JSValueRef, exception *JSValueRef) int64 {
	result, callErr := TryJSValueToInt64(ctx, value, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueToNumber func(ctx JSContextRef, value JSValueRef, exception *JSValueRef) float64
var _jSValueToNumberErr error

// TryJSValueToNumber is like [JSValueToNumber] but returns an error
// instead of panicking if JSValueToNumber is unavailable at run time.
func TryJSValueToNumber(ctx JSContextRef, value JSValueRef, exception *JSValueRef) (float64, error) {
	if _jSValueToNumber == nil {
		return 0.0, symbolCallError("JSValueToNumber", "10.5", _jSValueToNumberErr)
	}
	return _jSValueToNumber(ctx, value, exception), nil
}

// JSValueToNumber converts a JavaScript value to a number and returns the resulting number.
//
// It panics if JSValueToNumber is unavailable at run time;
// use [TryJSValueToNumber] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueToNumber(_:_:_:)
func JSValueToNumber(ctx JSContextRef, value JSValueRef, exception *JSValueRef) float64 {
	result, callErr := TryJSValueToNumber(ctx, value, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueToObject func(ctx JSContextRef, value JSValueRef, exception *JSValueRef) JSObjectRef
var _jSValueToObjectErr error

// TryJSValueToObject is like [JSValueToObject] but returns an error
// instead of panicking if JSValueToObject is unavailable at run time.
func TryJSValueToObject(ctx JSContextRef, value JSValueRef, exception *JSValueRef) (JSObjectRef, error) {
	if _jSValueToObject == nil {
		return *new(JSObjectRef), symbolCallError("JSValueToObject", "10.5", _jSValueToObjectErr)
	}
	return _jSValueToObject(ctx, value, exception), nil
}

// JSValueToObject converts a JavaScript value to an object and returns the resulting object.
//
// It panics if JSValueToObject is unavailable at run time;
// use [TryJSValueToObject] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueToObject(_:_:_:)
func JSValueToObject(ctx JSContextRef, value JSValueRef, exception *JSValueRef) JSObjectRef {
	result, callErr := TryJSValueToObject(ctx, value, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueToStringCopy func(ctx JSContextRef, value JSValueRef, exception *JSValueRef) JSStringRef
var _jSValueToStringCopyErr error

// TryJSValueToStringCopy is like [JSValueToStringCopy] but returns an error
// instead of panicking if JSValueToStringCopy is unavailable at run time.
func TryJSValueToStringCopy(ctx JSContextRef, value JSValueRef, exception *JSValueRef) (JSStringRef, error) {
	if _jSValueToStringCopy == nil {
		return *new(JSStringRef), symbolCallError("JSValueToStringCopy", "10.5", _jSValueToStringCopyErr)
	}
	return _jSValueToStringCopy(ctx, value, exception), nil
}

// JSValueToStringCopy converts a JavaScript value to a string and copies the result into a JavaScript string.
//
// It panics if JSValueToStringCopy is unavailable at run time;
// use [TryJSValueToStringCopy] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueToStringCopy(_:_:_:)
func JSValueToStringCopy(ctx JSContextRef, value JSValueRef, exception *JSValueRef) JSStringRef {
	result, callErr := TryJSValueToStringCopy(ctx, value, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueToUInt32 func(ctx JSContextRef, value JSValueRef, exception *JSValueRef) uint32
var _jSValueToUInt32Err error

// TryJSValueToUInt32 is like [JSValueToUInt32] but returns an error
// instead of panicking if JSValueToUInt32 is unavailable at run time.
func TryJSValueToUInt32(ctx JSContextRef, value JSValueRef, exception *JSValueRef) (uint32, error) {
	if _jSValueToUInt32 == nil {
		return 0, symbolCallError("JSValueToUInt32", "15.0", _jSValueToUInt32Err)
	}
	return _jSValueToUInt32(ctx, value, exception), nil
}

// JSValueToUInt32.
//
// It panics if JSValueToUInt32 is unavailable at run time;
// use [TryJSValueToUInt32] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueToUInt32(_:_:_:)
func JSValueToUInt32(ctx JSContextRef, value JSValueRef, exception *JSValueRef) uint32 {
	result, callErr := TryJSValueToUInt32(ctx, value, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueToUInt64 func(ctx JSContextRef, value JSValueRef, exception *JSValueRef) uint64
var _jSValueToUInt64Err error

// TryJSValueToUInt64 is like [JSValueToUInt64] but returns an error
// instead of panicking if JSValueToUInt64 is unavailable at run time.
func TryJSValueToUInt64(ctx JSContextRef, value JSValueRef, exception *JSValueRef) (uint64, error) {
	if _jSValueToUInt64 == nil {
		return 0, symbolCallError("JSValueToUInt64", "15.0", _jSValueToUInt64Err)
	}
	return _jSValueToUInt64(ctx, value, exception), nil
}

// JSValueToUInt64.
//
// It panics if JSValueToUInt64 is unavailable at run time;
// use [TryJSValueToUInt64] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueToUInt64(_:_:_:)
func JSValueToUInt64(ctx JSContextRef, value JSValueRef, exception *JSValueRef) uint64 {
	result, callErr := TryJSValueToUInt64(ctx, value, exception)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _jSValueUnprotect func(ctx JSContextRef, value JSValueRef)
var _jSValueUnprotectErr error

// TryJSValueUnprotect is like [JSValueUnprotect] but returns an error
// instead of panicking if JSValueUnprotect is unavailable at run time.
func TryJSValueUnprotect(ctx JSContextRef, value JSValueRef) error {
	if _jSValueUnprotect == nil {
		return symbolCallError("JSValueUnprotect", "10.5", _jSValueUnprotectErr)
	}
	_jSValueUnprotect(ctx, value)
	return nil
}

// JSValueUnprotect unprotects a JavaScript value from garbage collection.
//
// It panics if JSValueUnprotect is unavailable at run time;
// use [TryJSValueUnprotect] to get an error instead.
//
// See: https://developer.apple.com/documentation/JavaScriptCore/JSValueUnprotect(_:_:)
func JSValueUnprotect(ctx JSContextRef, value JSValueRef) {
	if callErr := TryJSValueUnprotect(ctx, value); callErr != nil {
		panic(callErr)
	}
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_jSBigIntCreateWithDouble, &_jSBigIntCreateWithDoubleErr, frameworkHandle, "JSBigIntCreateWithDouble", "15.0")
	registerFunc(&_jSBigIntCreateWithInt64, &_jSBigIntCreateWithInt64Err, frameworkHandle, "JSBigIntCreateWithInt64", "15.0")
	registerFunc(&_jSBigIntCreateWithString, &_jSBigIntCreateWithStringErr, frameworkHandle, "JSBigIntCreateWithString", "15.0")
	registerFunc(&_jSBigIntCreateWithUInt64, &_jSBigIntCreateWithUInt64Err, frameworkHandle, "JSBigIntCreateWithUInt64", "15.0")
	registerFunc(&_jSCheckScriptSyntax, &_jSCheckScriptSyntaxErr, frameworkHandle, "JSCheckScriptSyntax", "10.5")
	registerFunc(&_jSClassCreate, &_jSClassCreateErr, frameworkHandle, "JSClassCreate", "10.5")
	registerFunc(&_jSClassRelease, &_jSClassReleaseErr, frameworkHandle, "JSClassRelease", "10.5")
	registerFunc(&_jSClassRetain, &_jSClassRetainErr, frameworkHandle, "JSClassRetain", "10.5")
	registerFunc(&_jSContextGetGlobalContext, &_jSContextGetGlobalContextErr, frameworkHandle, "JSContextGetGlobalContext", "10.7")
	registerFunc(&_jSContextGetGlobalObject, &_jSContextGetGlobalObjectErr, frameworkHandle, "JSContextGetGlobalObject", "10.5")
	registerFunc(&_jSContextGetGroup, &_jSContextGetGroupErr, frameworkHandle, "JSContextGetGroup", "10.6")
	registerFunc(&_jSContextGroupCreate, &_jSContextGroupCreateErr, frameworkHandle, "JSContextGroupCreate", "10.6")
	registerFunc(&_jSContextGroupRelease, &_jSContextGroupReleaseErr, frameworkHandle, "JSContextGroupRelease", "10.6")
	registerFunc(&_jSContextGroupRetain, &_jSContextGroupRetainErr, frameworkHandle, "JSContextGroupRetain", "10.6")
	registerFunc(&_jSEvaluateScript, &_jSEvaluateScriptErr, frameworkHandle, "JSEvaluateScript", "10.5")
	registerFunc(&_jSGarbageCollect, &_jSGarbageCollectErr, frameworkHandle, "JSGarbageCollect", "10.5")
	registerFunc(&_jSGlobalContextCopyName, &_jSGlobalContextCopyNameErr, frameworkHandle, "JSGlobalContextCopyName", "10.10")
	registerFunc(&_jSGlobalContextCreate, &_jSGlobalContextCreateErr, frameworkHandle, "JSGlobalContextCreate", "10.5")
	registerFunc(&_jSGlobalContextCreateInGroup, &_jSGlobalContextCreateInGroupErr, frameworkHandle, "JSGlobalContextCreateInGroup", "10.6")
	registerFunc(&_jSGlobalContextIsInspectable, &_jSGlobalContextIsInspectableErr, frameworkHandle, "JSGlobalContextIsInspectable", "13.3")
	registerFunc(&_jSGlobalContextRelease, &_jSGlobalContextReleaseErr, frameworkHandle, "JSGlobalContextRelease", "10.5")
	registerFunc(&_jSGlobalContextRetain, &_jSGlobalContextRetainErr, frameworkHandle, "JSGlobalContextRetain", "10.5")
	registerFunc(&_jSGlobalContextSetInspectable, &_jSGlobalContextSetInspectableErr, frameworkHandle, "JSGlobalContextSetInspectable", "13.3")
	registerFunc(&_jSGlobalContextSetName, &_jSGlobalContextSetNameErr, frameworkHandle, "JSGlobalContextSetName", "10.10")
	registerFunc(&_jSObjectCallAsConstructor, &_jSObjectCallAsConstructorErr, frameworkHandle, "JSObjectCallAsConstructor", "10.5")
	registerFunc(&_jSObjectCallAsFunction, &_jSObjectCallAsFunctionErr, frameworkHandle, "JSObjectCallAsFunction", "10.5")
	registerFunc(&_jSObjectCopyPropertyNames, &_jSObjectCopyPropertyNamesErr, frameworkHandle, "JSObjectCopyPropertyNames", "10.5")
	registerFunc(&_jSObjectDeleteProperty, &_jSObjectDeletePropertyErr, frameworkHandle, "JSObjectDeleteProperty", "10.5")
	registerFunc(&_jSObjectDeletePropertyForKey, &_jSObjectDeletePropertyForKeyErr, frameworkHandle, "JSObjectDeletePropertyForKey", "10.15")
	registerFunc(&_jSObjectGetArrayBufferByteLength, &_jSObjectGetArrayBufferByteLengthErr, frameworkHandle, "JSObjectGetArrayBufferByteLength", "10.12")
	registerFunc(&_jSObjectGetArrayBufferBytesPtr, &_jSObjectGetArrayBufferBytesPtrErr, frameworkHandle, "JSObjectGetArrayBufferBytesPtr", "10.12")
	registerFunc(&_jSObjectGetPrivate, &_jSObjectGetPrivateErr, frameworkHandle, "JSObjectGetPrivate", "10.5")
	registerFunc(&_jSObjectGetProperty, &_jSObjectGetPropertyErr, frameworkHandle, "JSObjectGetProperty", "10.5")
	registerFunc(&_jSObjectGetPropertyAtIndex, &_jSObjectGetPropertyAtIndexErr, frameworkHandle, "JSObjectGetPropertyAtIndex", "10.5")
	registerFunc(&_jSObjectGetPropertyForKey, &_jSObjectGetPropertyForKeyErr, frameworkHandle, "JSObjectGetPropertyForKey", "10.15")
	registerFunc(&_jSObjectGetPrototype, &_jSObjectGetPrototypeErr, frameworkHandle, "JSObjectGetPrototype", "10.5")
	registerFunc(&_jSObjectGetTypedArrayBuffer, &_jSObjectGetTypedArrayBufferErr, frameworkHandle, "JSObjectGetTypedArrayBuffer", "10.12")
	registerFunc(&_jSObjectGetTypedArrayByteLength, &_jSObjectGetTypedArrayByteLengthErr, frameworkHandle, "JSObjectGetTypedArrayByteLength", "10.12")
	registerFunc(&_jSObjectGetTypedArrayByteOffset, &_jSObjectGetTypedArrayByteOffsetErr, frameworkHandle, "JSObjectGetTypedArrayByteOffset", "10.12")
	registerFunc(&_jSObjectGetTypedArrayBytesPtr, &_jSObjectGetTypedArrayBytesPtrErr, frameworkHandle, "JSObjectGetTypedArrayBytesPtr", "10.12")
	registerFunc(&_jSObjectGetTypedArrayLength, &_jSObjectGetTypedArrayLengthErr, frameworkHandle, "JSObjectGetTypedArrayLength", "10.12")
	registerFunc(&_jSObjectHasProperty, &_jSObjectHasPropertyErr, frameworkHandle, "JSObjectHasProperty", "10.5")
	registerFunc(&_jSObjectHasPropertyForKey, &_jSObjectHasPropertyForKeyErr, frameworkHandle, "JSObjectHasPropertyForKey", "10.15")
	registerFunc(&_jSObjectIsConstructor, &_jSObjectIsConstructorErr, frameworkHandle, "JSObjectIsConstructor", "10.5")
	registerFunc(&_jSObjectIsFunction, &_jSObjectIsFunctionErr, frameworkHandle, "JSObjectIsFunction", "10.5")
	registerFunc(&_jSObjectMake, &_jSObjectMakeErr, frameworkHandle, "JSObjectMake", "10.5")
	registerFunc(&_jSObjectMakeArray, &_jSObjectMakeArrayErr, frameworkHandle, "JSObjectMakeArray", "10.6")
	registerFunc(&_jSObjectMakeArrayBufferWithBytesNoCopy, &_jSObjectMakeArrayBufferWithBytesNoCopyErr, frameworkHandle, "JSObjectMakeArrayBufferWithBytesNoCopy", "10.12")
	registerFunc(&_jSObjectMakeConstructor, &_jSObjectMakeConstructorErr, frameworkHandle, "JSObjectMakeConstructor", "10.5")
	registerFunc(&_jSObjectMakeDate, &_jSObjectMakeDateErr, frameworkHandle, "JSObjectMakeDate", "10.6")
	registerFunc(&_jSObjectMakeDeferredPromise, &_jSObjectMakeDeferredPromiseErr, frameworkHandle, "JSObjectMakeDeferredPromise", "10.15")
	registerFunc(&_jSObjectMakeError, &_jSObjectMakeErrorErr, frameworkHandle, "JSObjectMakeError", "10.6")
	registerFunc(&_jSObjectMakeFunction, &_jSObjectMakeFunctionErr, frameworkHandle, "JSObjectMakeFunction", "10.5")
	registerFunc(&_jSObjectMakeFunctionWithCallback, &_jSObjectMakeFunctionWithCallbackErr, frameworkHandle, "JSObjectMakeFunctionWithCallback", "10.5")
	registerFunc(&_jSObjectMakeRegExp, &_jSObjectMakeRegExpErr, frameworkHandle, "JSObjectMakeRegExp", "10.6")
	registerFunc(&_jSObjectMakeTypedArray, &_jSObjectMakeTypedArrayErr, frameworkHandle, "JSObjectMakeTypedArray", "10.12")
	registerFunc(&_jSObjectMakeTypedArrayWithArrayBuffer, &_jSObjectMakeTypedArrayWithArrayBufferErr, frameworkHandle, "JSObjectMakeTypedArrayWithArrayBuffer", "10.12")
	registerFunc(&_jSObjectMakeTypedArrayWithArrayBufferAndOffset, &_jSObjectMakeTypedArrayWithArrayBufferAndOffsetErr, frameworkHandle, "JSObjectMakeTypedArrayWithArrayBufferAndOffset", "10.12")
	registerFunc(&_jSObjectMakeTypedArrayWithBytesNoCopy, &_jSObjectMakeTypedArrayWithBytesNoCopyErr, frameworkHandle, "JSObjectMakeTypedArrayWithBytesNoCopy", "10.12")
	registerFunc(&_jSObjectSetPrivate, &_jSObjectSetPrivateErr, frameworkHandle, "JSObjectSetPrivate", "10.5")
	registerFunc(&_jSObjectSetProperty, &_jSObjectSetPropertyErr, frameworkHandle, "JSObjectSetProperty", "10.5")
	registerFunc(&_jSObjectSetPropertyAtIndex, &_jSObjectSetPropertyAtIndexErr, frameworkHandle, "JSObjectSetPropertyAtIndex", "10.5")
	registerFunc(&_jSObjectSetPropertyForKey, &_jSObjectSetPropertyForKeyErr, frameworkHandle, "JSObjectSetPropertyForKey", "10.15")
	registerFunc(&_jSObjectSetPrototype, &_jSObjectSetPrototypeErr, frameworkHandle, "JSObjectSetPrototype", "10.5")
	registerFunc(&_jSPropertyNameAccumulatorAddName, &_jSPropertyNameAccumulatorAddNameErr, frameworkHandle, "JSPropertyNameAccumulatorAddName", "10.5")
	registerFunc(&_jSPropertyNameArrayGetCount, &_jSPropertyNameArrayGetCountErr, frameworkHandle, "JSPropertyNameArrayGetCount", "10.5")
	registerFunc(&_jSPropertyNameArrayGetNameAtIndex, &_jSPropertyNameArrayGetNameAtIndexErr, frameworkHandle, "JSPropertyNameArrayGetNameAtIndex", "10.5")
	registerFunc(&_jSPropertyNameArrayRelease, &_jSPropertyNameArrayReleaseErr, frameworkHandle, "JSPropertyNameArrayRelease", "10.5")
	registerFunc(&_jSPropertyNameArrayRetain, &_jSPropertyNameArrayRetainErr, frameworkHandle, "JSPropertyNameArrayRetain", "10.5")
	registerFunc(&_jSStringCopyCFString, &_jSStringCopyCFStringErr, frameworkHandle, "JSStringCopyCFString", "10.5")
	registerFunc(&_jSStringCreateWithCFString, &_jSStringCreateWithCFStringErr, frameworkHandle, "JSStringCreateWithCFString", "10.5")
	registerFunc(&_jSStringCreateWithCharacters, &_jSStringCreateWithCharactersErr, frameworkHandle, "JSStringCreateWithCharacters", "10.5")
	registerFunc(&_jSStringCreateWithUTF8CString, &_jSStringCreateWithUTF8CStringErr, frameworkHandle, "JSStringCreateWithUTF8CString", "10.5")
	registerFunc(&_jSStringGetCharactersPtr, &_jSStringGetCharactersPtrErr, frameworkHandle, "JSStringGetCharactersPtr", "10.5")
	registerFunc(&_jSStringGetLength, &_jSStringGetLengthErr, frameworkHandle, "JSStringGetLength", "10.5")
	registerFunc(&_jSStringGetMaximumUTF8CStringSize, &_jSStringGetMaximumUTF8CStringSizeErr, frameworkHandle, "JSStringGetMaximumUTF8CStringSize", "10.5")
	registerFunc(&_jSStringGetUTF8CString, &_jSStringGetUTF8CStringErr, frameworkHandle, "JSStringGetUTF8CString", "10.5")
	registerFunc(&_jSStringIsEqual, &_jSStringIsEqualErr, frameworkHandle, "JSStringIsEqual", "10.5")
	registerFunc(&_jSStringIsEqualToUTF8CString, &_jSStringIsEqualToUTF8CStringErr, frameworkHandle, "JSStringIsEqualToUTF8CString", "10.5")
	registerFunc(&_jSStringRelease, &_jSStringReleaseErr, frameworkHandle, "JSStringRelease", "10.5")
	registerFunc(&_jSStringRetain, &_jSStringRetainErr, frameworkHandle, "JSStringRetain", "10.5")
	registerFunc(&_jSValueCompare, &_jSValueCompareErr, frameworkHandle, "JSValueCompare", "15.0")
	registerFunc(&_jSValueCompareDouble, &_jSValueCompareDoubleErr, frameworkHandle, "JSValueCompareDouble", "15.0")
	registerFunc(&_jSValueCompareInt64, &_jSValueCompareInt64Err, frameworkHandle, "JSValueCompareInt64", "15.0")
	registerFunc(&_jSValueCompareUInt64, &_jSValueCompareUInt64Err, frameworkHandle, "JSValueCompareUInt64", "15.0")
	registerFunc(&_jSValueCreateJSONString, &_jSValueCreateJSONStringErr, frameworkHandle, "JSValueCreateJSONString", "10.7")
	registerFunc(&_jSValueGetType, &_jSValueGetTypeErr, frameworkHandle, "JSValueGetType", "10.5")
	registerFunc(&_jSValueGetTypedArrayType, &_jSValueGetTypedArrayTypeErr, frameworkHandle, "JSValueGetTypedArrayType", "10.12")
	registerFunc(&_jSValueIsArray, &_jSValueIsArrayErr, frameworkHandle, "JSValueIsArray", "10.11")
	registerFunc(&_jSValueIsBigInt, &_jSValueIsBigIntErr, frameworkHandle, "JSValueIsBigInt", "15.0")
	registerFunc(&_jSValueIsBoolean, &_jSValueIsBooleanErr, frameworkHandle, "JSValueIsBoolean", "10.5")
	registerFunc(&_jSValueIsDate, &_jSValueIsDateErr, frameworkHandle, "JSValueIsDate", "10.11")
	registerFunc(&_jSValueIsEqual, &_jSValueIsEqualErr, frameworkHandle, "JSValueIsEqual", "10.5")
	registerFunc(&_jSValueIsInstanceOfConstructor, &_jSValueIsInstanceOfConstructorErr, frameworkHandle, "JSValueIsInstanceOfConstructor", "10.5")
	registerFunc(&_jSValueIsNull, &_jSValueIsNullErr, frameworkHandle, "JSValueIsNull", "10.5")
	registerFunc(&_jSValueIsNumber, &_jSValueIsNumberErr, frameworkHandle, "JSValueIsNumber", "10.5")
	registerFunc(&_jSValueIsObject, &_jSValueIsObjectErr, frameworkHandle, "JSValueIsObject", "10.5")
	registerFunc(&_jSValueIsObjectOfClass, &_jSValueIsObjectOfClassErr, frameworkHandle, "JSValueIsObjectOfClass", "10.5")
	registerFunc(&_jSValueIsStrictEqual, &_jSValueIsStrictEqualErr, frameworkHandle, "JSValueIsStrictEqual", "10.5")
	registerFunc(&_jSValueIsString, &_jSValueIsStringErr, frameworkHandle, "JSValueIsString", "10.5")
	registerFunc(&_jSValueIsSymbol, &_jSValueIsSymbolErr, frameworkHandle, "JSValueIsSymbol", "10.15")
	registerFunc(&_jSValueIsUndefined, &_jSValueIsUndefinedErr, frameworkHandle, "JSValueIsUndefined", "10.5")
	registerFunc(&_jSValueMakeBoolean, &_jSValueMakeBooleanErr, frameworkHandle, "JSValueMakeBoolean", "10.5")
	registerFunc(&_jSValueMakeFromJSONString, &_jSValueMakeFromJSONStringErr, frameworkHandle, "JSValueMakeFromJSONString", "10.7")
	registerFunc(&_jSValueMakeNull, &_jSValueMakeNullErr, frameworkHandle, "JSValueMakeNull", "10.5")
	registerFunc(&_jSValueMakeNumber, &_jSValueMakeNumberErr, frameworkHandle, "JSValueMakeNumber", "10.5")
	registerFunc(&_jSValueMakeString, &_jSValueMakeStringErr, frameworkHandle, "JSValueMakeString", "10.5")
	registerFunc(&_jSValueMakeSymbol, &_jSValueMakeSymbolErr, frameworkHandle, "JSValueMakeSymbol", "10.15")
	registerFunc(&_jSValueMakeUndefined, &_jSValueMakeUndefinedErr, frameworkHandle, "JSValueMakeUndefined", "10.5")
	registerFunc(&_jSValueProtect, &_jSValueProtectErr, frameworkHandle, "JSValueProtect", "10.5")
	registerFunc(&_jSValueToBoolean, &_jSValueToBooleanErr, frameworkHandle, "JSValueToBoolean", "10.5")
	registerFunc(&_jSValueToInt32, &_jSValueToInt32Err, frameworkHandle, "JSValueToInt32", "15.0")
	registerFunc(&_jSValueToInt64, &_jSValueToInt64Err, frameworkHandle, "JSValueToInt64", "15.0")
	registerFunc(&_jSValueToNumber, &_jSValueToNumberErr, frameworkHandle, "JSValueToNumber", "10.5")
	registerFunc(&_jSValueToObject, &_jSValueToObjectErr, frameworkHandle, "JSValueToObject", "10.5")
	registerFunc(&_jSValueToStringCopy, &_jSValueToStringCopyErr, frameworkHandle, "JSValueToStringCopy", "10.5")
	registerFunc(&_jSValueToUInt32, &_jSValueToUInt32Err, frameworkHandle, "JSValueToUInt32", "15.0")
	registerFunc(&_jSValueToUInt64, &_jSValueToUInt64Err, frameworkHandle, "JSValueToUInt64", "15.0")
	registerFunc(&_jSValueUnprotect, &_jSValueUnprotectErr, frameworkHandle, "JSValueUnprotect", "10.5")
}
