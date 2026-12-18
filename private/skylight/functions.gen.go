// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/applicationservices"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/internal/appleffi"
	"github.com/tmc/apple/objectivec"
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
		return fmt.Sprintf("skylight: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("skylight: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("skylight: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("skylight: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in skylight, whether or not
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
		return 0, fmt.Errorf("skylight: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the skylight C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the skylight C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the skylight symbol name into fptr, which must be a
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
			err = fmt.Errorf("skylight: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _cGEventSetWindowLocation func(event coregraphics.CGEvent, point corefoundation.CGPoint)
var _cGEventSetWindowLocationErr error

func tryCGEventSetWindowLocation(event coregraphics.CGEvent, point corefoundation.CGPoint) error {
	if _cGEventSetWindowLocation == nil {
		return symbolCallError("CGEventSetWindowLocation", "", _cGEventSetWindowLocationErr)
	}
	_cGEventSetWindowLocation(event, point)
	return nil
}

// CGEventSetWindowLocation signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func CGEventSetWindowLocation(event coregraphics.CGEvent, point corefoundation.CGPoint) error {
	return tryCGEventSetWindowLocation(event, point)
}

var _cGSMainConnectionIDSymbol uintptr
var _cGSMainConnectionIDErr error

func tryCGSMainConnectionID() (CGSConnectionID, error) {
	if _cGSMainConnectionIDSymbol == 0 {
		return *new(CGSConnectionID), symbolCallError("CGSMainConnectionID", "", _cGSMainConnectionIDErr)
	}
	_r1 := appleffi.Call0(_cGSMainConnectionIDSymbol)
	return CGSConnectionID(_r1), nil
}

// CGSMainConnectionID signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func CGSMainConnectionID() (CGSConnectionID, error) {
	return tryCGSMainConnectionID()
}

var _sLEventPostToPSN func(psn *applicationservices.ProcessSerialNumber, event coregraphics.CGEvent) int32
var _sLEventPostToPSNErr error

func trySLEventPostToPSN(psn *applicationservices.ProcessSerialNumber, event coregraphics.CGEvent) (int32, error) {
	if _sLEventPostToPSN == nil {
		return 0, symbolCallError("SLEventPostToPSN", "", _sLEventPostToPSNErr)
	}
	return _sLEventPostToPSN(psn, event), nil
}

// SLEventPostToPSN signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func SLEventPostToPSN(psn *applicationservices.ProcessSerialNumber, event coregraphics.CGEvent) (int32, error) {
	return trySLEventPostToPSN(psn, event)
}

var _sLEventPostToPid func(pid int32, event coregraphics.CGEvent) int32
var _sLEventPostToPidErr error

func trySLEventPostToPid(pid int32, event coregraphics.CGEvent) (int32, error) {
	if _sLEventPostToPid == nil {
		return 0, symbolCallError("SLEventPostToPid", "", _sLEventPostToPidErr)
	}
	return _sLEventPostToPid(pid, event), nil
}

// SLEventPostToPid signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func SLEventPostToPid(pid int32, event coregraphics.CGEvent) (int32, error) {
	return trySLEventPostToPid(pid, event)
}

var _sLEventSetAuthenticationMessage func(event coregraphics.CGEvent, message objectivec.Object)
var _sLEventSetAuthenticationMessageErr error

func trySLEventSetAuthenticationMessage(event coregraphics.CGEvent, message objectivec.Object) error {
	if _sLEventSetAuthenticationMessage == nil {
		return symbolCallError("SLEventSetAuthenticationMessage", "", _sLEventSetAuthenticationMessageErr)
	}
	_sLEventSetAuthenticationMessage(event, message)
	return nil
}

// SLEventSetAuthenticationMessage signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func SLEventSetAuthenticationMessage(event coregraphics.CGEvent, message objectivec.Object) error {
	return trySLEventSetAuthenticationMessage(event, message)
}

var _sLEventSetIntegerValueField func(event coregraphics.CGEvent, field coregraphics.CGEventField, value int64)
var _sLEventSetIntegerValueFieldErr error

func trySLEventSetIntegerValueField(event coregraphics.CGEvent, field coregraphics.CGEventField, value int64) error {
	if _sLEventSetIntegerValueField == nil {
		return symbolCallError("SLEventSetIntegerValueField", "", _sLEventSetIntegerValueFieldErr)
	}
	_sLEventSetIntegerValueField(event, field, value)
	return nil
}

// SLEventSetIntegerValueField signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func SLEventSetIntegerValueField(event coregraphics.CGEvent, field coregraphics.CGEventField, value int64) error {
	return trySLEventSetIntegerValueField(event, field, value)
}

var _sLPSPostEventRecordTo func(psn *applicationservices.ProcessSerialNumber, record *byte) int32
var _sLPSPostEventRecordToErr error

func trySLPSPostEventRecordTo(psn *applicationservices.ProcessSerialNumber, record []byte) (int32, error) {
	if _sLPSPostEventRecordTo == nil {
		return 0, symbolCallError("SLPSPostEventRecordTo", "", _sLPSPostEventRecordToErr)
	}
	return _sLPSPostEventRecordTo(psn, unsafe.SliceData(record)), nil
}

// SLPSPostEventRecordTo signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func SLPSPostEventRecordTo(psn *applicationservices.ProcessSerialNumber, record []byte) (int32, error) {
	return trySLPSPostEventRecordTo(psn, record)
}

var _sLSCopySpacesForWindowsSymbol uintptr
var _sLSCopySpacesForWindowsErr error

func trySLSCopySpacesForWindows(cid CGSConnectionID, mask uint, wids corefoundation.CFArrayRef) (corefoundation.CFArrayRef, error) {
	if _sLSCopySpacesForWindowsSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SLSCopySpacesForWindows", "", _sLSCopySpacesForWindowsErr)
	}
	_r1 := appleffi.Call3(_sLSCopySpacesForWindowsSymbol, uintptr(cid), uintptr(mask), uintptr(wids))
	return corefoundation.CFArrayRef(_r1), nil
}

// SLSCopySpacesForWindows signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func SLSCopySpacesForWindows(cid CGSConnectionID, mask uint, wids corefoundation.CFArrayRef) (corefoundation.CFArrayRef, error) {
	return trySLSCopySpacesForWindows(cid, mask, wids)
}

var _sLSGetActiveSpaceSymbol uintptr
var _sLSGetActiveSpaceErr error

func trySLSGetActiveSpace(cid CGSConnectionID) (uint64, error) {
	if _sLSGetActiveSpaceSymbol == 0 {
		return 0, symbolCallError("SLSGetActiveSpace", "", _sLSGetActiveSpaceErr)
	}
	_r1 := appleffi.Call1(_sLSGetActiveSpaceSymbol, uintptr(cid))
	return uint64(_r1), nil
}

// SLSGetActiveSpace signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func SLSGetActiveSpace(cid CGSConnectionID) (uint64, error) {
	return trySLSGetActiveSpace(cid)
}

var _sLSGetConnectionPSNSymbol uintptr
var _sLSGetConnectionPSNErr error

func trySLSGetConnectionPSN(cid CGSConnectionID, psn *applicationservices.ProcessSerialNumber) (coregraphics.CGError, error) {
	if _sLSGetConnectionPSNSymbol == 0 {
		return *new(coregraphics.CGError), symbolCallError("SLSGetConnectionPSN", "", _sLSGetConnectionPSNErr)
	}
	_r1 := appleffi.Call2(_sLSGetConnectionPSNSymbol, uintptr(cid), uintptr(unsafe.Pointer(psn)))
	return coregraphics.CGError(_r1), nil
}

// SLSGetConnectionPSN signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func SLSGetConnectionPSN(cid CGSConnectionID, psn *applicationservices.ProcessSerialNumber) (coregraphics.CGError, error) {
	return trySLSGetConnectionPSN(cid, psn)
}

var _sLSGetWindowOwner func(cid CGSConnectionID, wid coregraphics.CGWindowID, owner *CGSConnectionID) coregraphics.CGError
var _sLSGetWindowOwnerErr error

func trySLSGetWindowOwner(cid CGSConnectionID, wid coregraphics.CGWindowID, owner *CGSConnectionID) (coregraphics.CGError, error) {
	if _sLSGetWindowOwner == nil {
		return *new(coregraphics.CGError), symbolCallError("SLSGetWindowOwner", "", _sLSGetWindowOwnerErr)
	}
	return _sLSGetWindowOwner(cid, wid, owner), nil
}

// SLSGetWindowOwner signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func SLSGetWindowOwner(cid CGSConnectionID, wid coregraphics.CGWindowID, owner *CGSConnectionID) (coregraphics.CGError, error) {
	return trySLSGetWindowOwner(cid, wid, owner)
}

var _sLSMainConnectionIDSymbol uintptr
var _sLSMainConnectionIDErr error

func trySLSMainConnectionID() (CGSConnectionID, error) {
	if _sLSMainConnectionIDSymbol == 0 {
		return *new(CGSConnectionID), symbolCallError("SLSMainConnectionID", "", _sLSMainConnectionIDErr)
	}
	_r1 := appleffi.Call0(_sLSMainConnectionIDSymbol)
	return CGSConnectionID(_r1), nil
}

// SLSMainConnectionID signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func SLSMainConnectionID() (CGSConnectionID, error) {
	return trySLSMainConnectionID()
}

var _sLPSGetFrontProcessSymbol uintptr
var _sLPSGetFrontProcessErr error

func trySLPSGetFrontProcess(psn *applicationservices.ProcessSerialNumber) (int32, error) {
	if _sLPSGetFrontProcessSymbol == 0 {
		return 0, symbolCallError("_SLPSGetFrontProcess", "", _sLPSGetFrontProcessErr)
	}
	_r1 := appleffi.Call1(_sLPSGetFrontProcessSymbol, uintptr(unsafe.Pointer(psn)))
	return int32(_r1), nil
}

// SLPSGetFrontProcess signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func SLPSGetFrontProcess(psn *applicationservices.ProcessSerialNumber) (int32, error) {
	return trySLPSGetFrontProcess(psn)
}

var _sLPSSetFrontProcessWithOptionsSymbol uintptr
var _sLPSSetFrontProcessWithOptionsErr error

func trySLPSSetFrontProcessWithOptions(psn *applicationservices.ProcessSerialNumber, wid uint32, mode uint32) (int32, error) {
	if _sLPSSetFrontProcessWithOptionsSymbol == 0 {
		return 0, symbolCallError("_SLPSSetFrontProcessWithOptions", "", _sLPSSetFrontProcessWithOptionsErr)
	}
	_r1 := appleffi.Call3(_sLPSSetFrontProcessWithOptionsSymbol, uintptr(unsafe.Pointer(psn)), uintptr(wid), uintptr(mode))
	return int32(_r1), nil
}

// SLPSSetFrontProcessWithOptions signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func SLPSSetFrontProcessWithOptions(psn *applicationservices.ProcessSerialNumber, wid uint32, mode uint32) (int32, error) {
	return trySLPSSetFrontProcessWithOptions(psn, wid, mode)
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_cGEventSetWindowLocation, &_cGEventSetWindowLocationErr, frameworkHandle, "CGEventSetWindowLocation", "")
	registerSymbol(&_cGSMainConnectionIDSymbol, &_cGSMainConnectionIDErr, frameworkHandle, "CGSMainConnectionID", "")
	registerFunc(&_sLEventPostToPSN, &_sLEventPostToPSNErr, frameworkHandle, "SLEventPostToPSN", "")
	registerFunc(&_sLEventPostToPid, &_sLEventPostToPidErr, frameworkHandle, "SLEventPostToPid", "")
	registerFunc(&_sLEventSetAuthenticationMessage, &_sLEventSetAuthenticationMessageErr, frameworkHandle, "SLEventSetAuthenticationMessage", "")
	registerFunc(&_sLEventSetIntegerValueField, &_sLEventSetIntegerValueFieldErr, frameworkHandle, "SLEventSetIntegerValueField", "")
	registerFunc(&_sLPSPostEventRecordTo, &_sLPSPostEventRecordToErr, frameworkHandle, "SLPSPostEventRecordTo", "")
	registerSymbol(&_sLSCopySpacesForWindowsSymbol, &_sLSCopySpacesForWindowsErr, frameworkHandle, "SLSCopySpacesForWindows", "")
	registerSymbol(&_sLSGetActiveSpaceSymbol, &_sLSGetActiveSpaceErr, frameworkHandle, "SLSGetActiveSpace", "")
	registerSymbol(&_sLSGetConnectionPSNSymbol, &_sLSGetConnectionPSNErr, frameworkHandle, "SLSGetConnectionPSN", "")
	registerFunc(&_sLSGetWindowOwner, &_sLSGetWindowOwnerErr, frameworkHandle, "SLSGetWindowOwner", "")
	registerSymbol(&_sLSMainConnectionIDSymbol, &_sLSMainConnectionIDErr, frameworkHandle, "SLSMainConnectionID", "")
	registerSymbol(&_sLPSGetFrontProcessSymbol, &_sLPSGetFrontProcessErr, frameworkHandle, "_SLPSGetFrontProcess", "")
	registerSymbol(&_sLPSSetFrontProcessWithOptionsSymbol, &_sLPSSetFrontProcessWithOptionsErr, frameworkHandle, "_SLPSSetFrontProcessWithOptions", "")
}
