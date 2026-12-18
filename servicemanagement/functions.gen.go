// Code generated from Apple documentation for ServiceManagement. DO NOT EDIT.

package servicemanagement

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/internal/appleffi"
	"github.com/tmc/apple/security"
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
		return fmt.Sprintf("ServiceManagement: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("ServiceManagement: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("ServiceManagement: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("ServiceManagement: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in ServiceManagement, whether or not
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
		return 0, fmt.Errorf("ServiceManagement: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the ServiceManagement C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the ServiceManagement C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the ServiceManagement symbol name into fptr, which must be a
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
			err = fmt.Errorf("ServiceManagement: bind symbol %s: %v", name, r)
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

var _sMCopyAllJobDictionariesSymbol uintptr
var _sMCopyAllJobDictionariesErr error

// TrySMCopyAllJobDictionaries is like [SMCopyAllJobDictionaries] but returns an error
// instead of panicking if SMCopyAllJobDictionaries is unavailable at run time.
func TrySMCopyAllJobDictionaries(domain corefoundation.CFStringRef) (corefoundation.CFArrayRef, error) {
	if _sMCopyAllJobDictionariesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SMCopyAllJobDictionaries", "10.6", _sMCopyAllJobDictionariesErr)
	}
	_r1 := appleffi.Call1(_sMCopyAllJobDictionariesSymbol, uintptr(domain))
	return corefoundation.CFArrayRef(_r1), nil
}

// SMCopyAllJobDictionaries copies the job description dictionaries for all jobs in the specified domain.
//
// It panics if SMCopyAllJobDictionaries is unavailable at run time;
// use [TrySMCopyAllJobDictionaries] to get an error instead.
//
// Introduced in macOS 10.6.
//
// Deprecated: Deprecated since macOS 10.10.
//
// See: https://developer.apple.com/documentation/ServiceManagement/SMCopyAllJobDictionaries(_:)
func SMCopyAllJobDictionaries(domain corefoundation.CFStringRef) corefoundation.CFArrayRef {
	result, callErr := TrySMCopyAllJobDictionaries(domain)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sMJobBlessSymbol uintptr
var _sMJobBlessErr error

// TrySMJobBless is like [SMJobBless] but returns an error
// instead of panicking if SMJobBless is unavailable at run time.
func TrySMJobBless(domain corefoundation.CFStringRef, executableLabel corefoundation.CFStringRef, auth security.AuthorizationRef, outError *corefoundation.CFErrorRef) (bool, error) {
	if _sMJobBlessSymbol == 0 {
		return false, symbolCallError("SMJobBless", "10.6", _sMJobBlessErr)
	}
	_r1 := appleffi.Call4(_sMJobBlessSymbol, uintptr(domain), uintptr(executableLabel), uintptr(auth), uintptr(unsafe.Pointer(outError)))
	return byte(_r1) != 0, nil
}

// SMJobBless submits the executable for the given label as a job to `launchd`.
//
// It panics if SMJobBless is unavailable at run time;
// use [TrySMJobBless] to get an error instead.
//
// Introduced in macOS 10.6.
//
// Deprecated: Deprecated since macOS 13.0. Please use SMAppService instead
//
// See: https://developer.apple.com/documentation/ServiceManagement/SMJobBless(_:_:_:_:)
func SMJobBless(domain corefoundation.CFStringRef, executableLabel corefoundation.CFStringRef, auth security.AuthorizationRef, outError *corefoundation.CFErrorRef) bool {
	result, callErr := TrySMJobBless(domain, executableLabel, auth, outError)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sMJobCopyDictionarySymbol uintptr
var _sMJobCopyDictionaryErr error

// TrySMJobCopyDictionary is like [SMJobCopyDictionary] but returns an error
// instead of panicking if SMJobCopyDictionary is unavailable at run time.
func TrySMJobCopyDictionary(domain corefoundation.CFStringRef, jobLabel corefoundation.CFStringRef) (corefoundation.CFDictionaryRef, error) {
	if _sMJobCopyDictionarySymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("SMJobCopyDictionary", "10.6", _sMJobCopyDictionaryErr)
	}
	_r1 := appleffi.Call2(_sMJobCopyDictionarySymbol, uintptr(domain), uintptr(jobLabel))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// SMJobCopyDictionary copies the job description dictionary for the specified job label.
//
// It panics if SMJobCopyDictionary is unavailable at run time;
// use [TrySMJobCopyDictionary] to get an error instead.
//
// Introduced in macOS 10.6.
//
// Deprecated: Deprecated since macOS 10.10.
//
// See: https://developer.apple.com/documentation/ServiceManagement/SMJobCopyDictionary(_:_:)
func SMJobCopyDictionary(domain corefoundation.CFStringRef, jobLabel corefoundation.CFStringRef) corefoundation.CFDictionaryRef {
	result, callErr := TrySMJobCopyDictionary(domain, jobLabel)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sMJobRemoveSymbol uintptr
var _sMJobRemoveErr error

// TrySMJobRemove is like [SMJobRemove] but returns an error
// instead of panicking if SMJobRemove is unavailable at run time.
func TrySMJobRemove(domain corefoundation.CFStringRef, jobLabel corefoundation.CFStringRef, auth security.AuthorizationRef, wait bool, outError *corefoundation.CFErrorRef) (bool, error) {
	if _sMJobRemoveSymbol == 0 {
		return false, symbolCallError("SMJobRemove", "10.6", _sMJobRemoveErr)
	}
	_r1 := appleffi.Call5(_sMJobRemoveSymbol, uintptr(domain), uintptr(jobLabel), uintptr(auth), ffiBoolToUintptr(wait), uintptr(unsafe.Pointer(outError)))
	return byte(_r1) != 0, nil
}

// SMJobRemove removes the job with the specified label from the specified domain.
//
// It panics if SMJobRemove is unavailable at run time;
// use [TrySMJobRemove] to get an error instead.
//
// Introduced in macOS 10.6.
//
// Deprecated: Deprecated since macOS 10.10.
//
// See: https://developer.apple.com/documentation/ServiceManagement/SMJobRemove(_:_:_:_:_:)
func SMJobRemove(domain corefoundation.CFStringRef, jobLabel corefoundation.CFStringRef, auth security.AuthorizationRef, wait bool, outError *corefoundation.CFErrorRef) bool {
	result, callErr := TrySMJobRemove(domain, jobLabel, auth, wait, outError)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sMJobSubmitSymbol uintptr
var _sMJobSubmitErr error

// TrySMJobSubmit is like [SMJobSubmit] but returns an error
// instead of panicking if SMJobSubmit is unavailable at run time.
func TrySMJobSubmit(domain corefoundation.CFStringRef, job corefoundation.CFDictionaryRef, auth security.AuthorizationRef, outError *corefoundation.CFErrorRef) (bool, error) {
	if _sMJobSubmitSymbol == 0 {
		return false, symbolCallError("SMJobSubmit", "10.6", _sMJobSubmitErr)
	}
	_r1 := appleffi.Call4(_sMJobSubmitSymbol, uintptr(domain), uintptr(job), uintptr(auth), uintptr(unsafe.Pointer(outError)))
	return byte(_r1) != 0, nil
}

// SMJobSubmit submits the specified job to the specified domain.
//
// It panics if SMJobSubmit is unavailable at run time;
// use [TrySMJobSubmit] to get an error instead.
//
// Introduced in macOS 10.6.
//
// Deprecated: Deprecated since macOS 10.10.
//
// See: https://developer.apple.com/documentation/ServiceManagement/SMJobSubmit(_:_:_:_:)
func SMJobSubmit(domain corefoundation.CFStringRef, job corefoundation.CFDictionaryRef, auth security.AuthorizationRef, outError *corefoundation.CFErrorRef) bool {
	result, callErr := TrySMJobSubmit(domain, job, auth, outError)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sMLoginItemSetEnabledSymbol uintptr
var _sMLoginItemSetEnabledErr error

// TrySMLoginItemSetEnabled is like [SMLoginItemSetEnabled] but returns an error
// instead of panicking if SMLoginItemSetEnabled is unavailable at run time.
func TrySMLoginItemSetEnabled(identifier corefoundation.CFStringRef, enabled bool) (bool, error) {
	if _sMLoginItemSetEnabledSymbol == 0 {
		return false, symbolCallError("SMLoginItemSetEnabled", "10.6", _sMLoginItemSetEnabledErr)
	}
	_r1 := appleffi.Call2(_sMLoginItemSetEnabledSymbol, uintptr(identifier), ffiBoolToUintptr(enabled))
	return byte(_r1) != 0, nil
}

// SMLoginItemSetEnabled enables a helper executable in the main app-bundle directory.
//
// It panics if SMLoginItemSetEnabled is unavailable at run time;
// use [TrySMLoginItemSetEnabled] to get an error instead.
//
// Introduced in macOS 10.6.
//
// Deprecated: Deprecated since macOS 13.0. Please use SMAppService instead
//
// See: https://developer.apple.com/documentation/ServiceManagement/SMLoginItemSetEnabled(_:_:)
func SMLoginItemSetEnabled(identifier corefoundation.CFStringRef, enabled bool) bool {
	result, callErr := TrySMLoginItemSetEnabled(identifier, enabled)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_sMCopyAllJobDictionariesSymbol, &_sMCopyAllJobDictionariesErr, frameworkHandle, "SMCopyAllJobDictionaries", "10.6")
	registerSymbol(&_sMJobBlessSymbol, &_sMJobBlessErr, frameworkHandle, "SMJobBless", "10.6")
	registerSymbol(&_sMJobCopyDictionarySymbol, &_sMJobCopyDictionaryErr, frameworkHandle, "SMJobCopyDictionary", "10.6")
	registerSymbol(&_sMJobRemoveSymbol, &_sMJobRemoveErr, frameworkHandle, "SMJobRemove", "10.6")
	registerSymbol(&_sMJobSubmitSymbol, &_sMJobSubmitErr, frameworkHandle, "SMJobSubmit", "10.6")
	registerSymbol(&_sMLoginItemSetEnabledSymbol, &_sMLoginItemSetEnabledErr, frameworkHandle, "SMLoginItemSetEnabled", "10.6")
}
