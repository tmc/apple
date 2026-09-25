// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/applicationservices"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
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

var _cGSMainConnectionID func() CGSConnectionID
var _cGSMainConnectionIDErr error

func tryCGSMainConnectionID() (CGSConnectionID, error) {
	if _cGSMainConnectionID == nil {
		return *new(CGSConnectionID), symbolCallError("CGSMainConnectionID", "", _cGSMainConnectionIDErr)
	}
	return _cGSMainConnectionID(), nil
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

var _sLSCopySpacesForWindows func(cid CGSConnectionID, mask uint, wids corefoundation.CFArrayRef) corefoundation.CFArrayRef
var _sLSCopySpacesForWindowsErr error

func trySLSCopySpacesForWindows(cid CGSConnectionID, mask uint, wids corefoundation.CFArrayRef) (corefoundation.CFArrayRef, error) {
	if _sLSCopySpacesForWindows == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("SLSCopySpacesForWindows", "", _sLSCopySpacesForWindowsErr)
	}
	return _sLSCopySpacesForWindows(cid, mask, wids), nil
}

// SLSCopySpacesForWindows signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func SLSCopySpacesForWindows(cid CGSConnectionID, mask uint, wids corefoundation.CFArrayRef) (corefoundation.CFArrayRef, error) {
	return trySLSCopySpacesForWindows(cid, mask, wids)
}

var _sLSGetActiveSpace func(cid CGSConnectionID) uint64
var _sLSGetActiveSpaceErr error

func trySLSGetActiveSpace(cid CGSConnectionID) (uint64, error) {
	if _sLSGetActiveSpace == nil {
		return 0, symbolCallError("SLSGetActiveSpace", "", _sLSGetActiveSpaceErr)
	}
	return _sLSGetActiveSpace(cid), nil
}

// SLSGetActiveSpace signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func SLSGetActiveSpace(cid CGSConnectionID) (uint64, error) {
	return trySLSGetActiveSpace(cid)
}

var _sLSGetConnectionPSN func(cid CGSConnectionID, psn *applicationservices.ProcessSerialNumber) coregraphics.CGError
var _sLSGetConnectionPSNErr error

func trySLSGetConnectionPSN(cid CGSConnectionID, psn *applicationservices.ProcessSerialNumber) (coregraphics.CGError, error) {
	if _sLSGetConnectionPSN == nil {
		return *new(coregraphics.CGError), symbolCallError("SLSGetConnectionPSN", "", _sLSGetConnectionPSNErr)
	}
	return _sLSGetConnectionPSN(cid, psn), nil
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

var _sLSMainConnectionID func() CGSConnectionID
var _sLSMainConnectionIDErr error

func trySLSMainConnectionID() (CGSConnectionID, error) {
	if _sLSMainConnectionID == nil {
		return *new(CGSConnectionID), symbolCallError("SLSMainConnectionID", "", _sLSMainConnectionIDErr)
	}
	return _sLSMainConnectionID(), nil
}

// SLSMainConnectionID signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func SLSMainConnectionID() (CGSConnectionID, error) {
	return trySLSMainConnectionID()
}

var _sLPSGetFrontProcess func(psn *applicationservices.ProcessSerialNumber) int32
var _sLPSGetFrontProcessErr error

func trySLPSGetFrontProcess(psn *applicationservices.ProcessSerialNumber) (int32, error) {
	if _sLPSGetFrontProcess == nil {
		return 0, symbolCallError("_SLPSGetFrontProcess", "", _sLPSGetFrontProcessErr)
	}
	return _sLPSGetFrontProcess(psn), nil
}

// SLPSGetFrontProcess signature evidence: none recorded; the argument count, order, and types are unverified and may all be wrong.
func SLPSGetFrontProcess(psn *applicationservices.ProcessSerialNumber) (int32, error) {
	return trySLPSGetFrontProcess(psn)
}

var _sLPSSetFrontProcessWithOptions func(psn *applicationservices.ProcessSerialNumber, wid uint32, mode uint32) int32
var _sLPSSetFrontProcessWithOptionsErr error

func trySLPSSetFrontProcessWithOptions(psn *applicationservices.ProcessSerialNumber, wid uint32, mode uint32) (int32, error) {
	if _sLPSSetFrontProcessWithOptions == nil {
		return 0, symbolCallError("_SLPSSetFrontProcessWithOptions", "", _sLPSSetFrontProcessWithOptionsErr)
	}
	return _sLPSSetFrontProcessWithOptions(psn, wid, mode), nil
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
	registerFunc(&_cGSMainConnectionID, &_cGSMainConnectionIDErr, frameworkHandle, "CGSMainConnectionID", "")
	registerFunc(&_sLEventPostToPSN, &_sLEventPostToPSNErr, frameworkHandle, "SLEventPostToPSN", "")
	registerFunc(&_sLEventPostToPid, &_sLEventPostToPidErr, frameworkHandle, "SLEventPostToPid", "")
	registerFunc(&_sLEventSetAuthenticationMessage, &_sLEventSetAuthenticationMessageErr, frameworkHandle, "SLEventSetAuthenticationMessage", "")
	registerFunc(&_sLEventSetIntegerValueField, &_sLEventSetIntegerValueFieldErr, frameworkHandle, "SLEventSetIntegerValueField", "")
	registerFunc(&_sLPSPostEventRecordTo, &_sLPSPostEventRecordToErr, frameworkHandle, "SLPSPostEventRecordTo", "")
	registerFunc(&_sLSCopySpacesForWindows, &_sLSCopySpacesForWindowsErr, frameworkHandle, "SLSCopySpacesForWindows", "")
	registerFunc(&_sLSGetActiveSpace, &_sLSGetActiveSpaceErr, frameworkHandle, "SLSGetActiveSpace", "")
	registerFunc(&_sLSGetConnectionPSN, &_sLSGetConnectionPSNErr, frameworkHandle, "SLSGetConnectionPSN", "")
	registerFunc(&_sLSGetWindowOwner, &_sLSGetWindowOwnerErr, frameworkHandle, "SLSGetWindowOwner", "")
	registerFunc(&_sLSMainConnectionID, &_sLSMainConnectionIDErr, frameworkHandle, "SLSMainConnectionID", "")
	registerFunc(&_sLPSGetFrontProcess, &_sLPSGetFrontProcessErr, frameworkHandle, "_SLPSGetFrontProcess", "")
	registerFunc(&_sLPSSetFrontProcessWithOptions, &_sLPSSetFrontProcessWithOptionsErr, frameworkHandle, "_SLPSSetFrontProcessWithOptions", "")
}
