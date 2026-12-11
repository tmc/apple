// Code generated from Apple documentation for OpenDirectory. DO NOT EDIT.

package opendirectory

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/internal/appleffi"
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
		return fmt.Sprintf("OpenDirectory: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("OpenDirectory: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("OpenDirectory: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("OpenDirectory: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in OpenDirectory, whether or not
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
		return 0, fmt.Errorf("OpenDirectory: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the OpenDirectory C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the OpenDirectory C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the OpenDirectory symbol name into fptr, which must be a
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
			err = fmt.Errorf("OpenDirectory: bind symbol %s: %v", name, r)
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

var _oDContextGetTypeIDSymbol uintptr
var _oDContextGetTypeIDErr error

// TryODContextGetTypeID is like [ODContextGetTypeID] but returns an error
// instead of panicking if ODContextGetTypeID is unavailable at run time.
func TryODContextGetTypeID() (uint, error) {
	if _oDContextGetTypeIDSymbol == 0 {
		return 0, symbolCallError("ODContextGetTypeID", "", _oDContextGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_oDContextGetTypeIDSymbol)
	return uint(_r1), nil
}

// ODContextGetTypeID returns the type ID for the Open Directory context.
//
// It panics if ODContextGetTypeID is unavailable at run time;
// use [TryODContextGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODContextGetTypeID()
func ODContextGetTypeID() uint {
	result, callErr := TryODContextGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeAddAccountPolicy func(node ODNodeRef, policy corefoundation.CFDictionaryRef, category ODPolicyCategoryType, err *corefoundation.CFErrorRef) bool
var _oDNodeAddAccountPolicyErr error

// TryODNodeAddAccountPolicy is like [ODNodeAddAccountPolicy] but returns an error
// instead of panicking if ODNodeAddAccountPolicy is unavailable at run time.
func TryODNodeAddAccountPolicy(node ODNodeRef, policy corefoundation.CFDictionaryRef, category ODPolicyCategoryType, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDNodeAddAccountPolicy == nil {
		return false, symbolCallError("ODNodeAddAccountPolicy", "10.10", _oDNodeAddAccountPolicyErr)
	}
	return _oDNodeAddAccountPolicy(node, policy, category, err), nil
}

// ODNodeAddAccountPolicy.
//
// It panics if ODNodeAddAccountPolicy is unavailable at run time;
// use [TryODNodeAddAccountPolicy] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeAddAccountPolicy(_:_:_:_:)
func ODNodeAddAccountPolicy(node ODNodeRef, policy corefoundation.CFDictionaryRef, category ODPolicyCategoryType, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODNodeAddAccountPolicy(node, policy, category, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCopyAccountPoliciesSymbol uintptr
var _oDNodeCopyAccountPoliciesErr error

// TryODNodeCopyAccountPolicies is like [ODNodeCopyAccountPolicies] but returns an error
// instead of panicking if ODNodeCopyAccountPolicies is unavailable at run time.
func TryODNodeCopyAccountPolicies(node ODNodeRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDNodeCopyAccountPoliciesSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODNodeCopyAccountPolicies", "10.10", _oDNodeCopyAccountPoliciesErr)
	}
	_r1 := appleffi.Call2(_oDNodeCopyAccountPoliciesSymbol, uintptr(node), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// ODNodeCopyAccountPolicies.
//
// It panics if ODNodeCopyAccountPolicies is unavailable at run time;
// use [TryODNodeCopyAccountPolicies] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCopyAccountPolicies(_:_:)
func ODNodeCopyAccountPolicies(node ODNodeRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryODNodeCopyAccountPolicies(node, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCopyDetailsSymbol uintptr
var _oDNodeCopyDetailsErr error

// TryODNodeCopyDetails is like [ODNodeCopyDetails] but returns an error
// instead of panicking if ODNodeCopyDetails is unavailable at run time.
func TryODNodeCopyDetails(node ODNodeRef, keys corefoundation.CFArrayRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDNodeCopyDetailsSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODNodeCopyDetails", "10.6", _oDNodeCopyDetailsErr)
	}
	_r1 := appleffi.Call3(_oDNodeCopyDetailsSymbol, uintptr(node), uintptr(keys), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// ODNodeCopyDetails returns a dictionary containing details about a node.
//
// It panics if ODNodeCopyDetails is unavailable at run time;
// use [TryODNodeCopyDetails] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCopyDetails(_:_:_:)
func ODNodeCopyDetails(node ODNodeRef, keys corefoundation.CFArrayRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryODNodeCopyDetails(node, keys, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCopyPoliciesSymbol uintptr
var _oDNodeCopyPoliciesErr error

// TryODNodeCopyPolicies is like [ODNodeCopyPolicies] but returns an error
// instead of panicking if ODNodeCopyPolicies is unavailable at run time.
func TryODNodeCopyPolicies(node ODNodeRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDNodeCopyPoliciesSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODNodeCopyPolicies", "10.9", _oDNodeCopyPoliciesErr)
	}
	_r1 := appleffi.Call2(_oDNodeCopyPoliciesSymbol, uintptr(node), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// ODNodeCopyPolicies.
//
// It panics if ODNodeCopyPolicies is unavailable at run time;
// use [TryODNodeCopyPolicies] to get an error instead.
//
// Introduced in macOS 10.9.
//
// Deprecated: Deprecated since macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCopyPolicies(_:_:)
func ODNodeCopyPolicies(node ODNodeRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryODNodeCopyPolicies(node, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCopyRecord func(node ODNodeRef, recordType unsafe.Pointer, recordName corefoundation.CFStringRef, attributes corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) ODRecordRef
var _oDNodeCopyRecordErr error

// TryODNodeCopyRecord is like [ODNodeCopyRecord] but returns an error
// instead of panicking if ODNodeCopyRecord is unavailable at run time.
func TryODNodeCopyRecord(node ODNodeRef, recordType unsafe.Pointer, recordName corefoundation.CFStringRef, attributes corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) (ODRecordRef, error) {
	if _oDNodeCopyRecord == nil {
		return *new(ODRecordRef), symbolCallError("ODNodeCopyRecord", "10.6", _oDNodeCopyRecordErr)
	}
	return _oDNodeCopyRecord(node, recordType, recordName, attributes, err), nil
}

// ODNodeCopyRecord returns a reference to a record of a node.
//
// It panics if ODNodeCopyRecord is unavailable at run time;
// use [TryODNodeCopyRecord] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCopyRecord(_:_:_:_:_:)
func ODNodeCopyRecord(node ODNodeRef, recordType unsafe.Pointer, recordName corefoundation.CFStringRef, attributes corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) ODRecordRef {
	result, callErr := TryODNodeCopyRecord(node, recordType, recordName, attributes, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCopySubnodeNamesSymbol uintptr
var _oDNodeCopySubnodeNamesErr error

// TryODNodeCopySubnodeNames is like [ODNodeCopySubnodeNames] but returns an error
// instead of panicking if ODNodeCopySubnodeNames is unavailable at run time.
func TryODNodeCopySubnodeNames(node ODNodeRef, err *corefoundation.CFErrorRef) (corefoundation.CFArrayRef, error) {
	if _oDNodeCopySubnodeNamesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("ODNodeCopySubnodeNames", "10.6", _oDNodeCopySubnodeNamesErr)
	}
	_r1 := appleffi.Call2(_oDNodeCopySubnodeNamesSymbol, uintptr(node), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFArrayRef(_r1), nil
}

// ODNodeCopySubnodeNames returns the names of subnodes for a given node.
//
// It panics if ODNodeCopySubnodeNames is unavailable at run time;
// use [TryODNodeCopySubnodeNames] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCopySubnodeNames(_:_:)
func ODNodeCopySubnodeNames(node ODNodeRef, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef {
	result, callErr := TryODNodeCopySubnodeNames(node, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCopySupportedAttributesSymbol uintptr
var _oDNodeCopySupportedAttributesErr error

// TryODNodeCopySupportedAttributes is like [ODNodeCopySupportedAttributes] but returns an error
// instead of panicking if ODNodeCopySupportedAttributes is unavailable at run time.
func TryODNodeCopySupportedAttributes(node ODNodeRef, recordType unsafe.Pointer, err *corefoundation.CFErrorRef) (corefoundation.CFArrayRef, error) {
	if _oDNodeCopySupportedAttributesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("ODNodeCopySupportedAttributes", "10.6", _oDNodeCopySupportedAttributesErr)
	}
	_r1 := appleffi.Call3(_oDNodeCopySupportedAttributesSymbol, uintptr(node), uintptr(recordType), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFArrayRef(_r1), nil
}

// ODNodeCopySupportedAttributes returns an array of attribute types supported by a given node.
//
// It panics if ODNodeCopySupportedAttributes is unavailable at run time;
// use [TryODNodeCopySupportedAttributes] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCopySupportedAttributes(_:_:_:)
func ODNodeCopySupportedAttributes(node ODNodeRef, recordType unsafe.Pointer, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef {
	result, callErr := TryODNodeCopySupportedAttributes(node, recordType, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCopySupportedPoliciesSymbol uintptr
var _oDNodeCopySupportedPoliciesErr error

// TryODNodeCopySupportedPolicies is like [ODNodeCopySupportedPolicies] but returns an error
// instead of panicking if ODNodeCopySupportedPolicies is unavailable at run time.
func TryODNodeCopySupportedPolicies(node ODNodeRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDNodeCopySupportedPoliciesSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODNodeCopySupportedPolicies", "10.9", _oDNodeCopySupportedPoliciesErr)
	}
	_r1 := appleffi.Call2(_oDNodeCopySupportedPoliciesSymbol, uintptr(node), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// ODNodeCopySupportedPolicies.
//
// It panics if ODNodeCopySupportedPolicies is unavailable at run time;
// use [TryODNodeCopySupportedPolicies] to get an error instead.
//
// Introduced in macOS 10.9.
//
// Deprecated: Deprecated since macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCopySupportedPolicies(_:_:)
func ODNodeCopySupportedPolicies(node ODNodeRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryODNodeCopySupportedPolicies(node, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCopySupportedRecordTypesSymbol uintptr
var _oDNodeCopySupportedRecordTypesErr error

// TryODNodeCopySupportedRecordTypes is like [ODNodeCopySupportedRecordTypes] but returns an error
// instead of panicking if ODNodeCopySupportedRecordTypes is unavailable at run time.
func TryODNodeCopySupportedRecordTypes(node ODNodeRef, err *corefoundation.CFErrorRef) (corefoundation.CFArrayRef, error) {
	if _oDNodeCopySupportedRecordTypesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("ODNodeCopySupportedRecordTypes", "10.6", _oDNodeCopySupportedRecordTypesErr)
	}
	_r1 := appleffi.Call2(_oDNodeCopySupportedRecordTypesSymbol, uintptr(node), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFArrayRef(_r1), nil
}

// ODNodeCopySupportedRecordTypes returns an array of the record types supported by a given node.
//
// It panics if ODNodeCopySupportedRecordTypes is unavailable at run time;
// use [TryODNodeCopySupportedRecordTypes] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCopySupportedRecordTypes(_:_:)
func ODNodeCopySupportedRecordTypes(node ODNodeRef, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef {
	result, callErr := TryODNodeCopySupportedRecordTypes(node, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCopyUnreachableSubnodeNamesSymbol uintptr
var _oDNodeCopyUnreachableSubnodeNamesErr error

// TryODNodeCopyUnreachableSubnodeNames is like [ODNodeCopyUnreachableSubnodeNames] but returns an error
// instead of panicking if ODNodeCopyUnreachableSubnodeNames is unavailable at run time.
func TryODNodeCopyUnreachableSubnodeNames(node ODNodeRef, err *corefoundation.CFErrorRef) (corefoundation.CFArrayRef, error) {
	if _oDNodeCopyUnreachableSubnodeNamesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("ODNodeCopyUnreachableSubnodeNames", "10.6", _oDNodeCopyUnreachableSubnodeNamesErr)
	}
	_r1 := appleffi.Call2(_oDNodeCopyUnreachableSubnodeNamesSymbol, uintptr(node), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFArrayRef(_r1), nil
}

// ODNodeCopyUnreachableSubnodeNames returns an array of the subnodes of a given node that are currently unreachable.
//
// It panics if ODNodeCopyUnreachableSubnodeNames is unavailable at run time;
// use [TryODNodeCopyUnreachableSubnodeNames] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCopyUnreachableSubnodeNames(_:_:)
func ODNodeCopyUnreachableSubnodeNames(node ODNodeRef, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef {
	result, callErr := TryODNodeCopyUnreachableSubnodeNames(node, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCreateCopySymbol uintptr
var _oDNodeCreateCopyErr error

// TryODNodeCreateCopy is like [ODNodeCreateCopy] but returns an error
// instead of panicking if ODNodeCreateCopy is unavailable at run time.
func TryODNodeCreateCopy(allocator corefoundation.CFAllocatorRef, node ODNodeRef, err *corefoundation.CFErrorRef) (ODNodeRef, error) {
	if _oDNodeCreateCopySymbol == 0 {
		return *new(ODNodeRef), symbolCallError("ODNodeCreateCopy", "10.6", _oDNodeCreateCopyErr)
	}
	_r1 := appleffi.Call3(_oDNodeCreateCopySymbol, uintptr(allocator), uintptr(node), uintptr(unsafe.Pointer(err)))
	return ODNodeRef(_r1), nil
}

// ODNodeCreateCopy returns a copy of an existing node.
//
// It panics if ODNodeCreateCopy is unavailable at run time;
// use [TryODNodeCreateCopy] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCreateCopy(_:_:_:)
func ODNodeCreateCopy(allocator corefoundation.CFAllocatorRef, node ODNodeRef, err *corefoundation.CFErrorRef) ODNodeRef {
	result, callErr := TryODNodeCreateCopy(allocator, node, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCreateRecordSymbol uintptr
var _oDNodeCreateRecordErr error

// TryODNodeCreateRecord is like [ODNodeCreateRecord] but returns an error
// instead of panicking if ODNodeCreateRecord is unavailable at run time.
func TryODNodeCreateRecord(node ODNodeRef, recordType unsafe.Pointer, recordName corefoundation.CFStringRef, attributeDict corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) (ODRecordRef, error) {
	if _oDNodeCreateRecordSymbol == 0 {
		return *new(ODRecordRef), symbolCallError("ODNodeCreateRecord", "10.6", _oDNodeCreateRecordErr)
	}
	_r1 := appleffi.Call5(_oDNodeCreateRecordSymbol, uintptr(node), uintptr(recordType), uintptr(recordName), uintptr(attributeDict), uintptr(unsafe.Pointer(err)))
	return ODRecordRef(_r1), nil
}

// ODNodeCreateRecord creates a record in a specified node with specified properties.
//
// It panics if ODNodeCreateRecord is unavailable at run time;
// use [TryODNodeCreateRecord] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCreateRecord(_:_:_:_:_:)
func ODNodeCreateRecord(node ODNodeRef, recordType unsafe.Pointer, recordName corefoundation.CFStringRef, attributeDict corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) ODRecordRef {
	result, callErr := TryODNodeCreateRecord(node, recordType, recordName, attributeDict, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCreateWithNameSymbol uintptr
var _oDNodeCreateWithNameErr error

// TryODNodeCreateWithName is like [ODNodeCreateWithName] but returns an error
// instead of panicking if ODNodeCreateWithName is unavailable at run time.
func TryODNodeCreateWithName(allocator corefoundation.CFAllocatorRef, session ODSessionRef, nodeName corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (ODNodeRef, error) {
	if _oDNodeCreateWithNameSymbol == 0 {
		return *new(ODNodeRef), symbolCallError("ODNodeCreateWithName", "10.6", _oDNodeCreateWithNameErr)
	}
	_r1 := appleffi.Call4(_oDNodeCreateWithNameSymbol, uintptr(allocator), uintptr(session), uintptr(nodeName), uintptr(unsafe.Pointer(err)))
	return ODNodeRef(_r1), nil
}

// ODNodeCreateWithName returns a new node created with a specified name.
//
// It panics if ODNodeCreateWithName is unavailable at run time;
// use [TryODNodeCreateWithName] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCreateWithName(_:_:_:_:)
func ODNodeCreateWithName(allocator corefoundation.CFAllocatorRef, session ODSessionRef, nodeName corefoundation.CFStringRef, err *corefoundation.CFErrorRef) ODNodeRef {
	result, callErr := TryODNodeCreateWithName(allocator, session, nodeName, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCreateWithNodeTypeSymbol uintptr
var _oDNodeCreateWithNodeTypeErr error

// TryODNodeCreateWithNodeType is like [ODNodeCreateWithNodeType] but returns an error
// instead of panicking if ODNodeCreateWithNodeType is unavailable at run time.
func TryODNodeCreateWithNodeType(allocator corefoundation.CFAllocatorRef, session ODSessionRef, nodeType ODNodeType, err *corefoundation.CFErrorRef) (ODNodeRef, error) {
	if _oDNodeCreateWithNodeTypeSymbol == 0 {
		return *new(ODNodeRef), symbolCallError("ODNodeCreateWithNodeType", "10.6", _oDNodeCreateWithNodeTypeErr)
	}
	_r1 := appleffi.Call4(_oDNodeCreateWithNodeTypeSymbol, uintptr(allocator), uintptr(session), uintptr(nodeType), uintptr(unsafe.Pointer(err)))
	return ODNodeRef(_r1), nil
}

// ODNodeCreateWithNodeType returns a new node created with a specified type.
//
// It panics if ODNodeCreateWithNodeType is unavailable at run time;
// use [TryODNodeCreateWithNodeType] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCreateWithNodeType(_:_:_:_:)
func ODNodeCreateWithNodeType(allocator corefoundation.CFAllocatorRef, session ODSessionRef, nodeType ODNodeType, err *corefoundation.CFErrorRef) ODNodeRef {
	result, callErr := TryODNodeCreateWithNodeType(allocator, session, nodeType, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCustomCallSymbol uintptr
var _oDNodeCustomCallErr error

// TryODNodeCustomCall is like [ODNodeCustomCall] but returns an error
// instead of panicking if ODNodeCustomCall is unavailable at run time.
func TryODNodeCustomCall(node ODNodeRef, customCode int, data corefoundation.CFDataRef, err *corefoundation.CFErrorRef) (corefoundation.CFDataRef, error) {
	if _oDNodeCustomCallSymbol == 0 {
		return *new(corefoundation.CFDataRef), symbolCallError("ODNodeCustomCall", "10.6", _oDNodeCustomCallErr)
	}
	_r1 := appleffi.Call4(_oDNodeCustomCallSymbol, uintptr(node), uintptr(customCode), uintptr(data), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFDataRef(_r1), nil
}

// ODNodeCustomCall returns the result of a custom call to a node.
//
// It panics if ODNodeCustomCall is unavailable at run time;
// use [TryODNodeCustomCall] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCustomCall(_:_:_:_:)
func ODNodeCustomCall(node ODNodeRef, customCode int, data corefoundation.CFDataRef, err *corefoundation.CFErrorRef) corefoundation.CFDataRef {
	result, callErr := TryODNodeCustomCall(node, customCode, data, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCustomFunction func(node ODNodeRef, function corefoundation.CFStringRef, payload corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) corefoundation.CFTypeRef
var _oDNodeCustomFunctionErr error

// TryODNodeCustomFunction is like [ODNodeCustomFunction] but returns an error
// instead of panicking if ODNodeCustomFunction is unavailable at run time.
func TryODNodeCustomFunction(node ODNodeRef, function corefoundation.CFStringRef, payload corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) (corefoundation.CFTypeRef, error) {
	if _oDNodeCustomFunction == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("ODNodeCustomFunction", "10.9", _oDNodeCustomFunctionErr)
	}
	return _oDNodeCustomFunction(node, function, payload, err), nil
}

// ODNodeCustomFunction.
//
// It panics if ODNodeCustomFunction is unavailable at run time;
// use [TryODNodeCustomFunction] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCustomFunction(_:_:_:_:)
func ODNodeCustomFunction(node ODNodeRef, function corefoundation.CFStringRef, payload corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) corefoundation.CFTypeRef {
	result, callErr := TryODNodeCustomFunction(node, function, payload, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeGetNameSymbol uintptr
var _oDNodeGetNameErr error

// TryODNodeGetName is like [ODNodeGetName] but returns an error
// instead of panicking if ODNodeGetName is unavailable at run time.
func TryODNodeGetName(node ODNodeRef) (corefoundation.CFStringRef, error) {
	if _oDNodeGetNameSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("ODNodeGetName", "10.6", _oDNodeGetNameErr)
	}
	_r1 := appleffi.Call1(_oDNodeGetNameSymbol, uintptr(node))
	return corefoundation.CFStringRef(_r1), nil
}

// ODNodeGetName returns the name of a node.
//
// It panics if ODNodeGetName is unavailable at run time;
// use [TryODNodeGetName] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeGetName(_:)
func ODNodeGetName(node ODNodeRef) corefoundation.CFStringRef {
	result, callErr := TryODNodeGetName(node)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeGetTypeIDSymbol uintptr
var _oDNodeGetTypeIDErr error

// TryODNodeGetTypeID is like [ODNodeGetTypeID] but returns an error
// instead of panicking if ODNodeGetTypeID is unavailable at run time.
func TryODNodeGetTypeID() (uint, error) {
	if _oDNodeGetTypeIDSymbol == 0 {
		return 0, symbolCallError("ODNodeGetTypeID", "10.6", _oDNodeGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_oDNodeGetTypeIDSymbol)
	return uint(_r1), nil
}

// ODNodeGetTypeID returns the type ID for an Open Directory node.
//
// It panics if ODNodeGetTypeID is unavailable at run time;
// use [TryODNodeGetTypeID] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeGetTypeID()
func ODNodeGetTypeID() uint {
	result, callErr := TryODNodeGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodePasswordContentCheckSymbol uintptr
var _oDNodePasswordContentCheckErr error

// TryODNodePasswordContentCheck is like [ODNodePasswordContentCheck] but returns an error
// instead of panicking if ODNodePasswordContentCheck is unavailable at run time.
func TryODNodePasswordContentCheck(node ODNodeRef, password corefoundation.CFStringRef, recordName corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDNodePasswordContentCheckSymbol == 0 {
		return false, symbolCallError("ODNodePasswordContentCheck", "10.10", _oDNodePasswordContentCheckErr)
	}
	_r1 := appleffi.Call4(_oDNodePasswordContentCheckSymbol, uintptr(node), uintptr(password), uintptr(recordName), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODNodePasswordContentCheck.
//
// It panics if ODNodePasswordContentCheck is unavailable at run time;
// use [TryODNodePasswordContentCheck] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodePasswordContentCheck(_:_:_:_:)
func ODNodePasswordContentCheck(node ODNodeRef, password corefoundation.CFStringRef, recordName corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODNodePasswordContentCheck(node, password, recordName, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeRemoveAccountPolicy func(node ODNodeRef, policy corefoundation.CFDictionaryRef, category ODPolicyCategoryType, err *corefoundation.CFErrorRef) bool
var _oDNodeRemoveAccountPolicyErr error

// TryODNodeRemoveAccountPolicy is like [ODNodeRemoveAccountPolicy] but returns an error
// instead of panicking if ODNodeRemoveAccountPolicy is unavailable at run time.
func TryODNodeRemoveAccountPolicy(node ODNodeRef, policy corefoundation.CFDictionaryRef, category ODPolicyCategoryType, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDNodeRemoveAccountPolicy == nil {
		return false, symbolCallError("ODNodeRemoveAccountPolicy", "10.10", _oDNodeRemoveAccountPolicyErr)
	}
	return _oDNodeRemoveAccountPolicy(node, policy, category, err), nil
}

// ODNodeRemoveAccountPolicy.
//
// It panics if ODNodeRemoveAccountPolicy is unavailable at run time;
// use [TryODNodeRemoveAccountPolicy] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeRemoveAccountPolicy(_:_:_:_:)
func ODNodeRemoveAccountPolicy(node ODNodeRef, policy corefoundation.CFDictionaryRef, category ODPolicyCategoryType, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODNodeRemoveAccountPolicy(node, policy, category, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeRemovePolicy func(node ODNodeRef, policyType ODPolicyType, err *corefoundation.CFErrorRef) bool
var _oDNodeRemovePolicyErr error

// TryODNodeRemovePolicy is like [ODNodeRemovePolicy] but returns an error
// instead of panicking if ODNodeRemovePolicy is unavailable at run time.
func TryODNodeRemovePolicy(node ODNodeRef, policyType ODPolicyType, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDNodeRemovePolicy == nil {
		return false, symbolCallError("ODNodeRemovePolicy", "10.9", _oDNodeRemovePolicyErr)
	}
	return _oDNodeRemovePolicy(node, policyType, err), nil
}

// ODNodeRemovePolicy.
//
// It panics if ODNodeRemovePolicy is unavailable at run time;
// use [TryODNodeRemovePolicy] to get an error instead.
//
// Introduced in macOS 10.9.
//
// Deprecated: Deprecated since macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeRemovePolicy(_:_:_:)
func ODNodeRemovePolicy(node ODNodeRef, policyType ODPolicyType, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODNodeRemovePolicy(node, policyType, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeSetAccountPoliciesSymbol uintptr
var _oDNodeSetAccountPoliciesErr error

// TryODNodeSetAccountPolicies is like [ODNodeSetAccountPolicies] but returns an error
// instead of panicking if ODNodeSetAccountPolicies is unavailable at run time.
func TryODNodeSetAccountPolicies(node ODNodeRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDNodeSetAccountPoliciesSymbol == 0 {
		return false, symbolCallError("ODNodeSetAccountPolicies", "10.10", _oDNodeSetAccountPoliciesErr)
	}
	_r1 := appleffi.Call3(_oDNodeSetAccountPoliciesSymbol, uintptr(node), uintptr(policies), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODNodeSetAccountPolicies.
//
// It panics if ODNodeSetAccountPolicies is unavailable at run time;
// use [TryODNodeSetAccountPolicies] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeSetAccountPolicies(_:_:_:)
func ODNodeSetAccountPolicies(node ODNodeRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODNodeSetAccountPolicies(node, policies, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeSetCredentialsSymbol uintptr
var _oDNodeSetCredentialsErr error

// TryODNodeSetCredentials is like [ODNodeSetCredentials] but returns an error
// instead of panicking if ODNodeSetCredentials is unavailable at run time.
func TryODNodeSetCredentials(node ODNodeRef, recordType unsafe.Pointer, recordName corefoundation.CFStringRef, password corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDNodeSetCredentialsSymbol == 0 {
		return false, symbolCallError("ODNodeSetCredentials", "10.6", _oDNodeSetCredentialsErr)
	}
	_r1 := appleffi.Call5(_oDNodeSetCredentialsSymbol, uintptr(node), uintptr(recordType), uintptr(recordName), uintptr(password), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODNodeSetCredentials sets credentials for interacting with a node.
//
// It panics if ODNodeSetCredentials is unavailable at run time;
// use [TryODNodeSetCredentials] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeSetCredentials(_:_:_:_:_:)
func ODNodeSetCredentials(node ODNodeRef, recordType unsafe.Pointer, recordName corefoundation.CFStringRef, password corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODNodeSetCredentials(node, recordType, recordName, password, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeSetCredentialsExtended func(node ODNodeRef, recordType unsafe.Pointer, authType ODAuthenticationType, authItems corefoundation.CFArrayRef, outAuthItems *corefoundation.CFArrayRef, outContext *ODContextRef, err *corefoundation.CFErrorRef) bool
var _oDNodeSetCredentialsExtendedErr error

// TryODNodeSetCredentialsExtended is like [ODNodeSetCredentialsExtended] but returns an error
// instead of panicking if ODNodeSetCredentialsExtended is unavailable at run time.
func TryODNodeSetCredentialsExtended(node ODNodeRef, recordType unsafe.Pointer, authType ODAuthenticationType, authItems corefoundation.CFArrayRef, outAuthItems *corefoundation.CFArrayRef, outContext *ODContextRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDNodeSetCredentialsExtended == nil {
		return false, symbolCallError("ODNodeSetCredentialsExtended", "10.6", _oDNodeSetCredentialsExtendedErr)
	}
	return _oDNodeSetCredentialsExtended(node, recordType, authType, authItems, outAuthItems, outContext, err), nil
}

// ODNodeSetCredentialsExtended sets credentials for interacting with a node using a specified authentication method.
//
// It panics if ODNodeSetCredentialsExtended is unavailable at run time;
// use [TryODNodeSetCredentialsExtended] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeSetCredentialsExtended(_:_:_:_:_:_:_:)
func ODNodeSetCredentialsExtended(node ODNodeRef, recordType unsafe.Pointer, authType ODAuthenticationType, authItems corefoundation.CFArrayRef, outAuthItems *corefoundation.CFArrayRef, outContext *ODContextRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODNodeSetCredentialsExtended(node, recordType, authType, authItems, outAuthItems, outContext, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeSetCredentialsUsingKerberosCacheSymbol uintptr
var _oDNodeSetCredentialsUsingKerberosCacheErr error

// TryODNodeSetCredentialsUsingKerberosCache is like [ODNodeSetCredentialsUsingKerberosCache] but returns an error
// instead of panicking if ODNodeSetCredentialsUsingKerberosCache is unavailable at run time.
func TryODNodeSetCredentialsUsingKerberosCache(node ODNodeRef, cacheName corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDNodeSetCredentialsUsingKerberosCacheSymbol == 0 {
		return false, symbolCallError("ODNodeSetCredentialsUsingKerberosCache", "10.6", _oDNodeSetCredentialsUsingKerberosCacheErr)
	}
	_r1 := appleffi.Call3(_oDNodeSetCredentialsUsingKerberosCacheSymbol, uintptr(node), uintptr(cacheName), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODNodeSetCredentialsUsingKerberosCache sets credentials for interacting with a node with the Kerberos cache.
//
// It panics if ODNodeSetCredentialsUsingKerberosCache is unavailable at run time;
// use [TryODNodeSetCredentialsUsingKerberosCache] to get an error instead.
//
// Introduced in macOS 10.6.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeSetCredentialsUsingKerberosCache
func ODNodeSetCredentialsUsingKerberosCache(node ODNodeRef, cacheName corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODNodeSetCredentialsUsingKerberosCache(node, cacheName, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeSetPoliciesSymbol uintptr
var _oDNodeSetPoliciesErr error

// TryODNodeSetPolicies is like [ODNodeSetPolicies] but returns an error
// instead of panicking if ODNodeSetPolicies is unavailable at run time.
func TryODNodeSetPolicies(node ODNodeRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDNodeSetPoliciesSymbol == 0 {
		return false, symbolCallError("ODNodeSetPolicies", "10.9", _oDNodeSetPoliciesErr)
	}
	_r1 := appleffi.Call3(_oDNodeSetPoliciesSymbol, uintptr(node), uintptr(policies), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODNodeSetPolicies.
//
// It panics if ODNodeSetPolicies is unavailable at run time;
// use [TryODNodeSetPolicies] to get an error instead.
//
// Introduced in macOS 10.9.
//
// Deprecated: Deprecated since macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeSetPolicies(_:_:_:)
func ODNodeSetPolicies(node ODNodeRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODNodeSetPolicies(node, policies, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeSetPolicy func(node ODNodeRef, policyType ODPolicyType, value corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) bool
var _oDNodeSetPolicyErr error

// TryODNodeSetPolicy is like [ODNodeSetPolicy] but returns an error
// instead of panicking if ODNodeSetPolicy is unavailable at run time.
func TryODNodeSetPolicy(node ODNodeRef, policyType ODPolicyType, value corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDNodeSetPolicy == nil {
		return false, symbolCallError("ODNodeSetPolicy", "10.9", _oDNodeSetPolicyErr)
	}
	return _oDNodeSetPolicy(node, policyType, value, err), nil
}

// ODNodeSetPolicy.
//
// It panics if ODNodeSetPolicy is unavailable at run time;
// use [TryODNodeSetPolicy] to get an error instead.
//
// Introduced in macOS 10.9.
//
// Deprecated: Deprecated since macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeSetPolicy(_:_:_:_:)
func ODNodeSetPolicy(node ODNodeRef, policyType ODPolicyType, value corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODNodeSetPolicy(node, policyType, value, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDQueryCopyResultsSymbol uintptr
var _oDQueryCopyResultsErr error

// TryODQueryCopyResults is like [ODQueryCopyResults] but returns an error
// instead of panicking if ODQueryCopyResults is unavailable at run time.
func TryODQueryCopyResults(query ODQueryRef, allowPartialResults bool, err *corefoundation.CFErrorRef) (corefoundation.CFArrayRef, error) {
	if _oDQueryCopyResultsSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("ODQueryCopyResults", "10.6", _oDQueryCopyResultsErr)
	}
	_r1 := appleffi.Call3(_oDQueryCopyResultsSymbol, uintptr(query), ffiBoolToUintptr(allowPartialResults), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFArrayRef(_r1), nil
}

// ODQueryCopyResults returns results from a query synchronously.
//
// It panics if ODQueryCopyResults is unavailable at run time;
// use [TryODQueryCopyResults] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODQueryCopyResults(_:_:_:)
func ODQueryCopyResults(query ODQueryRef, allowPartialResults bool, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef {
	result, callErr := TryODQueryCopyResults(query, allowPartialResults, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDQueryCreateWithNode func(allocator corefoundation.CFAllocatorRef, node ODNodeRef, recordTypeOrList corefoundation.CFTypeRef, attribute unsafe.Pointer, matchType ODMatchType, queryValueOrList corefoundation.CFTypeRef, returnAttributeOrList corefoundation.CFTypeRef, maxResults int, err *corefoundation.CFErrorRef) ODQueryRef
var _oDQueryCreateWithNodeErr error

// TryODQueryCreateWithNode is like [ODQueryCreateWithNode] but returns an error
// instead of panicking if ODQueryCreateWithNode is unavailable at run time.
func TryODQueryCreateWithNode(allocator corefoundation.CFAllocatorRef, node ODNodeRef, recordTypeOrList corefoundation.CFTypeRef, attribute unsafe.Pointer, matchType ODMatchType, queryValueOrList corefoundation.CFTypeRef, returnAttributeOrList corefoundation.CFTypeRef, maxResults int, err *corefoundation.CFErrorRef) (ODQueryRef, error) {
	if _oDQueryCreateWithNode == nil {
		return *new(ODQueryRef), symbolCallError("ODQueryCreateWithNode", "10.6", _oDQueryCreateWithNodeErr)
	}
	return _oDQueryCreateWithNode(allocator, node, recordTypeOrList, attribute, matchType, queryValueOrList, returnAttributeOrList, maxResults, err), nil
}

// ODQueryCreateWithNode creates a query with a node using provided parameters.
//
// It panics if ODQueryCreateWithNode is unavailable at run time;
// use [TryODQueryCreateWithNode] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODQueryCreateWithNode(_:_:_:_:_:_:_:_:_:)
func ODQueryCreateWithNode(allocator corefoundation.CFAllocatorRef, node ODNodeRef, recordTypeOrList corefoundation.CFTypeRef, attribute unsafe.Pointer, matchType ODMatchType, queryValueOrList corefoundation.CFTypeRef, returnAttributeOrList corefoundation.CFTypeRef, maxResults int, err *corefoundation.CFErrorRef) ODQueryRef {
	result, callErr := TryODQueryCreateWithNode(allocator, node, recordTypeOrList, attribute, matchType, queryValueOrList, returnAttributeOrList, maxResults, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDQueryCreateWithNodeType func(allocator corefoundation.CFAllocatorRef, nodeType ODNodeType, recordTypeOrList corefoundation.CFTypeRef, attribute unsafe.Pointer, matchType ODMatchType, queryValueOrList corefoundation.CFTypeRef, returnAttributeOrList corefoundation.CFTypeRef, maxResults int, err *corefoundation.CFErrorRef) ODQueryRef
var _oDQueryCreateWithNodeTypeErr error

// TryODQueryCreateWithNodeType is like [ODQueryCreateWithNodeType] but returns an error
// instead of panicking if ODQueryCreateWithNodeType is unavailable at run time.
func TryODQueryCreateWithNodeType(allocator corefoundation.CFAllocatorRef, nodeType ODNodeType, recordTypeOrList corefoundation.CFTypeRef, attribute unsafe.Pointer, matchType ODMatchType, queryValueOrList corefoundation.CFTypeRef, returnAttributeOrList corefoundation.CFTypeRef, maxResults int, err *corefoundation.CFErrorRef) (ODQueryRef, error) {
	if _oDQueryCreateWithNodeType == nil {
		return *new(ODQueryRef), symbolCallError("ODQueryCreateWithNodeType", "10.6", _oDQueryCreateWithNodeTypeErr)
	}
	return _oDQueryCreateWithNodeType(allocator, nodeType, recordTypeOrList, attribute, matchType, queryValueOrList, returnAttributeOrList, maxResults, err), nil
}

// ODQueryCreateWithNodeType creates a query for a particular node type using provided parameters.
//
// It panics if ODQueryCreateWithNodeType is unavailable at run time;
// use [TryODQueryCreateWithNodeType] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODQueryCreateWithNodeType(_:_:_:_:_:_:_:_:_:)
func ODQueryCreateWithNodeType(allocator corefoundation.CFAllocatorRef, nodeType ODNodeType, recordTypeOrList corefoundation.CFTypeRef, attribute unsafe.Pointer, matchType ODMatchType, queryValueOrList corefoundation.CFTypeRef, returnAttributeOrList corefoundation.CFTypeRef, maxResults int, err *corefoundation.CFErrorRef) ODQueryRef {
	result, callErr := TryODQueryCreateWithNodeType(allocator, nodeType, recordTypeOrList, attribute, matchType, queryValueOrList, returnAttributeOrList, maxResults, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDQueryGetTypeIDSymbol uintptr
var _oDQueryGetTypeIDErr error

// TryODQueryGetTypeID is like [ODQueryGetTypeID] but returns an error
// instead of panicking if ODQueryGetTypeID is unavailable at run time.
func TryODQueryGetTypeID() (uint, error) {
	if _oDQueryGetTypeIDSymbol == 0 {
		return 0, symbolCallError("ODQueryGetTypeID", "10.6", _oDQueryGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_oDQueryGetTypeIDSymbol)
	return uint(_r1), nil
}

// ODQueryGetTypeID returns the type ID for an Open Directory query.
//
// It panics if ODQueryGetTypeID is unavailable at run time;
// use [TryODQueryGetTypeID] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODQueryGetTypeID()
func ODQueryGetTypeID() uint {
	result, callErr := TryODQueryGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDQueryScheduleWithRunLoopSymbol uintptr
var _oDQueryScheduleWithRunLoopErr error

// TryODQueryScheduleWithRunLoop is like [ODQueryScheduleWithRunLoop] but returns an error
// instead of panicking if ODQueryScheduleWithRunLoop is unavailable at run time.
func TryODQueryScheduleWithRunLoop(query ODQueryRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) error {
	if _oDQueryScheduleWithRunLoopSymbol == 0 {
		return symbolCallError("ODQueryScheduleWithRunLoop", "10.6", _oDQueryScheduleWithRunLoopErr)
	}
	appleffi.Call3(_oDQueryScheduleWithRunLoopSymbol, uintptr(query), uintptr(runLoop), uintptr(runLoopMode))
	return nil
}

// ODQueryScheduleWithRunLoop retrieves results from a query asynchronously by scheduling the query in a run loop.
//
// It panics if ODQueryScheduleWithRunLoop is unavailable at run time;
// use [TryODQueryScheduleWithRunLoop] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODQueryScheduleWithRunLoop(_:_:_:)
func ODQueryScheduleWithRunLoop(query ODQueryRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) {
	if callErr := TryODQueryScheduleWithRunLoop(query, runLoop, runLoopMode); callErr != nil {
		panic(callErr)
	}
}

var _oDQuerySetCallback func(query ODQueryRef, callback ODQueryCallback, userInfo unsafe.Pointer)
var _oDQuerySetCallbackErr error

// TryODQuerySetCallback is like [ODQuerySetCallback] but returns an error
// instead of panicking if ODQuerySetCallback is unavailable at run time.
func TryODQuerySetCallback(query ODQueryRef, callback ODQueryCallback, userInfo unsafe.Pointer) error {
	if _oDQuerySetCallback == nil {
		return symbolCallError("ODQuerySetCallback", "10.6", _oDQuerySetCallbackErr)
	}
	_oDQuerySetCallback(query, callback, userInfo)
	return nil
}

// ODQuerySetCallback sets the callback for an asynchronous query.
//
// It panics if ODQuerySetCallback is unavailable at run time;
// use [TryODQuerySetCallback] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODQuerySetCallback(_:_:_:)
func ODQuerySetCallback(query ODQueryRef, callback ODQueryCallback, userInfo unsafe.Pointer) {
	if callErr := TryODQuerySetCallback(query, callback, userInfo); callErr != nil {
		panic(callErr)
	}
}

var _oDQuerySetDispatchQueue func(query ODQueryRef, queue uintptr)
var _oDQuerySetDispatchQueueErr error

// TryODQuerySetDispatchQueue is like [ODQuerySetDispatchQueue] but returns an error
// instead of panicking if ODQuerySetDispatchQueue is unavailable at run time.
func TryODQuerySetDispatchQueue(query ODQueryRef, queue dispatch.Queue) error {
	if _oDQuerySetDispatchQueue == nil {
		return symbolCallError("ODQuerySetDispatchQueue", "10.6", _oDQuerySetDispatchQueueErr)
	}
	_oDQuerySetDispatchQueue(query, uintptr(queue.Handle()))
	return nil
}

// ODQuerySetDispatchQueue retrieves results from a query asynchronously by adding the query to a dispatch queue.
//
// It panics if ODQuerySetDispatchQueue is unavailable at run time;
// use [TryODQuerySetDispatchQueue] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODQuerySetDispatchQueue(_:_:)
func ODQuerySetDispatchQueue(query ODQueryRef, queue dispatch.Queue) {
	if callErr := TryODQuerySetDispatchQueue(query, queue); callErr != nil {
		panic(callErr)
	}
}

var _oDQuerySynchronizeSymbol uintptr
var _oDQuerySynchronizeErr error

// TryODQuerySynchronize is like [ODQuerySynchronize] but returns an error
// instead of panicking if ODQuerySynchronize is unavailable at run time.
func TryODQuerySynchronize(query ODQueryRef) error {
	if _oDQuerySynchronizeSymbol == 0 {
		return symbolCallError("ODQuerySynchronize", "10.6", _oDQuerySynchronizeErr)
	}
	appleffi.Call1(_oDQuerySynchronizeSymbol, uintptr(query))
	return nil
}

// ODQuerySynchronize restarts a query, disposing of any results it has obtained.
//
// It panics if ODQuerySynchronize is unavailable at run time;
// use [TryODQuerySynchronize] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODQuerySynchronize(_:)
func ODQuerySynchronize(query ODQueryRef) {
	if callErr := TryODQuerySynchronize(query); callErr != nil {
		panic(callErr)
	}
}

var _oDQueryUnscheduleFromRunLoopSymbol uintptr
var _oDQueryUnscheduleFromRunLoopErr error

// TryODQueryUnscheduleFromRunLoop is like [ODQueryUnscheduleFromRunLoop] but returns an error
// instead of panicking if ODQueryUnscheduleFromRunLoop is unavailable at run time.
func TryODQueryUnscheduleFromRunLoop(query ODQueryRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) error {
	if _oDQueryUnscheduleFromRunLoopSymbol == 0 {
		return symbolCallError("ODQueryUnscheduleFromRunLoop", "10.6", _oDQueryUnscheduleFromRunLoopErr)
	}
	appleffi.Call3(_oDQueryUnscheduleFromRunLoopSymbol, uintptr(query), uintptr(runLoop), uintptr(runLoopMode))
	return nil
}

// ODQueryUnscheduleFromRunLoop removes a query from a specified run loop.
//
// It panics if ODQueryUnscheduleFromRunLoop is unavailable at run time;
// use [TryODQueryUnscheduleFromRunLoop] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODQueryUnscheduleFromRunLoop(_:_:_:)
func ODQueryUnscheduleFromRunLoop(query ODQueryRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) {
	if callErr := TryODQueryUnscheduleFromRunLoop(query, runLoop, runLoopMode); callErr != nil {
		panic(callErr)
	}
}

var _oDRecordAddAccountPolicy func(record ODRecordRef, policy corefoundation.CFDictionaryRef, category ODPolicyCategoryType, err *corefoundation.CFErrorRef) bool
var _oDRecordAddAccountPolicyErr error

// TryODRecordAddAccountPolicy is like [ODRecordAddAccountPolicy] but returns an error
// instead of panicking if ODRecordAddAccountPolicy is unavailable at run time.
func TryODRecordAddAccountPolicy(record ODRecordRef, policy corefoundation.CFDictionaryRef, category ODPolicyCategoryType, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordAddAccountPolicy == nil {
		return false, symbolCallError("ODRecordAddAccountPolicy", "10.10", _oDRecordAddAccountPolicyErr)
	}
	return _oDRecordAddAccountPolicy(record, policy, category, err), nil
}

// ODRecordAddAccountPolicy.
//
// It panics if ODRecordAddAccountPolicy is unavailable at run time;
// use [TryODRecordAddAccountPolicy] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordAddAccountPolicy(_:_:_:_:)
func ODRecordAddAccountPolicy(record ODRecordRef, policy corefoundation.CFDictionaryRef, category ODPolicyCategoryType, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordAddAccountPolicy(record, policy, category, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordAddMemberSymbol uintptr
var _oDRecordAddMemberErr error

// TryODRecordAddMember is like [ODRecordAddMember] but returns an error
// instead of panicking if ODRecordAddMember is unavailable at run time.
func TryODRecordAddMember(group ODRecordRef, member ODRecordRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordAddMemberSymbol == 0 {
		return false, symbolCallError("ODRecordAddMember", "10.6", _oDRecordAddMemberErr)
	}
	_r1 := appleffi.Call3(_oDRecordAddMemberSymbol, uintptr(group), uintptr(member), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODRecordAddMember adds a record as a member of a group record.
//
// It panics if ODRecordAddMember is unavailable at run time;
// use [TryODRecordAddMember] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordAddMember(_:_:_:)
func ODRecordAddMember(group ODRecordRef, member ODRecordRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordAddMember(group, member, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordAddValue func(record ODRecordRef, attribute unsafe.Pointer, value corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) bool
var _oDRecordAddValueErr error

// TryODRecordAddValue is like [ODRecordAddValue] but returns an error
// instead of panicking if ODRecordAddValue is unavailable at run time.
func TryODRecordAddValue(record ODRecordRef, attribute unsafe.Pointer, value corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordAddValue == nil {
		return false, symbolCallError("ODRecordAddValue", "10.6", _oDRecordAddValueErr)
	}
	return _oDRecordAddValue(record, attribute, value, err), nil
}

// ODRecordAddValue adds a value to an attribute of a record.
//
// It panics if ODRecordAddValue is unavailable at run time;
// use [TryODRecordAddValue] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordAddValue(_:_:_:_:)
func ODRecordAddValue(record ODRecordRef, attribute unsafe.Pointer, value corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordAddValue(record, attribute, value, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordAuthenticationAllowedSymbol uintptr
var _oDRecordAuthenticationAllowedErr error

// TryODRecordAuthenticationAllowed is like [ODRecordAuthenticationAllowed] but returns an error
// instead of panicking if ODRecordAuthenticationAllowed is unavailable at run time.
func TryODRecordAuthenticationAllowed(record ODRecordRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordAuthenticationAllowedSymbol == 0 {
		return false, symbolCallError("ODRecordAuthenticationAllowed", "10.10", _oDRecordAuthenticationAllowedErr)
	}
	_r1 := appleffi.Call2(_oDRecordAuthenticationAllowedSymbol, uintptr(record), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODRecordAuthenticationAllowed.
//
// It panics if ODRecordAuthenticationAllowed is unavailable at run time;
// use [TryODRecordAuthenticationAllowed] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordAuthenticationAllowed(_:_:)
func ODRecordAuthenticationAllowed(record ODRecordRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordAuthenticationAllowed(record, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordChangePasswordSymbol uintptr
var _oDRecordChangePasswordErr error

// TryODRecordChangePassword is like [ODRecordChangePassword] but returns an error
// instead of panicking if ODRecordChangePassword is unavailable at run time.
func TryODRecordChangePassword(record ODRecordRef, oldPassword corefoundation.CFStringRef, newPassword corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordChangePasswordSymbol == 0 {
		return false, symbolCallError("ODRecordChangePassword", "10.6", _oDRecordChangePasswordErr)
	}
	_r1 := appleffi.Call4(_oDRecordChangePasswordSymbol, uintptr(record), uintptr(oldPassword), uintptr(newPassword), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODRecordChangePassword changes the password of a record.
//
// It panics if ODRecordChangePassword is unavailable at run time;
// use [TryODRecordChangePassword] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordChangePassword(_:_:_:_:)
func ODRecordChangePassword(record ODRecordRef, oldPassword corefoundation.CFStringRef, newPassword corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordChangePassword(record, oldPassword, newPassword, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordContainsMemberSymbol uintptr
var _oDRecordContainsMemberErr error

// TryODRecordContainsMember is like [ODRecordContainsMember] but returns an error
// instead of panicking if ODRecordContainsMember is unavailable at run time.
func TryODRecordContainsMember(group ODRecordRef, member ODRecordRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordContainsMemberSymbol == 0 {
		return false, symbolCallError("ODRecordContainsMember", "10.6", _oDRecordContainsMemberErr)
	}
	_r1 := appleffi.Call3(_oDRecordContainsMemberSymbol, uintptr(group), uintptr(member), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODRecordContainsMember returns whether a group record contains a given record.
//
// It panics if ODRecordContainsMember is unavailable at run time;
// use [TryODRecordContainsMember] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordContainsMember(_:_:_:)
func ODRecordContainsMember(group ODRecordRef, member ODRecordRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordContainsMember(group, member, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordCopyAccountPoliciesSymbol uintptr
var _oDRecordCopyAccountPoliciesErr error

// TryODRecordCopyAccountPolicies is like [ODRecordCopyAccountPolicies] but returns an error
// instead of panicking if ODRecordCopyAccountPolicies is unavailable at run time.
func TryODRecordCopyAccountPolicies(record ODRecordRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDRecordCopyAccountPoliciesSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODRecordCopyAccountPolicies", "10.10", _oDRecordCopyAccountPoliciesErr)
	}
	_r1 := appleffi.Call2(_oDRecordCopyAccountPoliciesSymbol, uintptr(record), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// ODRecordCopyAccountPolicies.
//
// It panics if ODRecordCopyAccountPolicies is unavailable at run time;
// use [TryODRecordCopyAccountPolicies] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordCopyAccountPolicies(_:_:)
func ODRecordCopyAccountPolicies(record ODRecordRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryODRecordCopyAccountPolicies(record, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordCopyDetailsSymbol uintptr
var _oDRecordCopyDetailsErr error

// TryODRecordCopyDetails is like [ODRecordCopyDetails] but returns an error
// instead of panicking if ODRecordCopyDetails is unavailable at run time.
func TryODRecordCopyDetails(record ODRecordRef, attributes corefoundation.CFArrayRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDRecordCopyDetailsSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODRecordCopyDetails", "10.6", _oDRecordCopyDetailsErr)
	}
	_r1 := appleffi.Call3(_oDRecordCopyDetailsSymbol, uintptr(record), uintptr(attributes), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// ODRecordCopyDetails returns the values of a record’s attributes.
//
// It panics if ODRecordCopyDetails is unavailable at run time;
// use [TryODRecordCopyDetails] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordCopyDetails(_:_:_:)
func ODRecordCopyDetails(record ODRecordRef, attributes corefoundation.CFArrayRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryODRecordCopyDetails(record, attributes, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordCopyEffectivePoliciesSymbol uintptr
var _oDRecordCopyEffectivePoliciesErr error

// TryODRecordCopyEffectivePolicies is like [ODRecordCopyEffectivePolicies] but returns an error
// instead of panicking if ODRecordCopyEffectivePolicies is unavailable at run time.
func TryODRecordCopyEffectivePolicies(record ODRecordRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDRecordCopyEffectivePoliciesSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODRecordCopyEffectivePolicies", "10.9", _oDRecordCopyEffectivePoliciesErr)
	}
	_r1 := appleffi.Call2(_oDRecordCopyEffectivePoliciesSymbol, uintptr(record), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// ODRecordCopyEffectivePolicies.
//
// It panics if ODRecordCopyEffectivePolicies is unavailable at run time;
// use [TryODRecordCopyEffectivePolicies] to get an error instead.
//
// Introduced in macOS 10.9.
//
// Deprecated: Deprecated since macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordCopyEffectivePolicies(_:_:)
func ODRecordCopyEffectivePolicies(record ODRecordRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryODRecordCopyEffectivePolicies(record, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordCopyPasswordPolicySymbol uintptr
var _oDRecordCopyPasswordPolicyErr error

// TryODRecordCopyPasswordPolicy is like [ODRecordCopyPasswordPolicy] but returns an error
// instead of panicking if ODRecordCopyPasswordPolicy is unavailable at run time.
func TryODRecordCopyPasswordPolicy(allocator corefoundation.CFAllocatorRef, record ODRecordRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDRecordCopyPasswordPolicySymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODRecordCopyPasswordPolicy", "10.6", _oDRecordCopyPasswordPolicyErr)
	}
	_r1 := appleffi.Call3(_oDRecordCopyPasswordPolicySymbol, uintptr(allocator), uintptr(record), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// ODRecordCopyPasswordPolicy returns the password policies of a record.
//
// It panics if ODRecordCopyPasswordPolicy is unavailable at run time;
// use [TryODRecordCopyPasswordPolicy] to get an error instead.
//
// Introduced in macOS 10.6.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordCopyPasswordPolicy
func ODRecordCopyPasswordPolicy(allocator corefoundation.CFAllocatorRef, record ODRecordRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryODRecordCopyPasswordPolicy(allocator, record, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordCopyPoliciesSymbol uintptr
var _oDRecordCopyPoliciesErr error

// TryODRecordCopyPolicies is like [ODRecordCopyPolicies] but returns an error
// instead of panicking if ODRecordCopyPolicies is unavailable at run time.
func TryODRecordCopyPolicies(record ODRecordRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDRecordCopyPoliciesSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODRecordCopyPolicies", "10.9", _oDRecordCopyPoliciesErr)
	}
	_r1 := appleffi.Call2(_oDRecordCopyPoliciesSymbol, uintptr(record), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// ODRecordCopyPolicies.
//
// It panics if ODRecordCopyPolicies is unavailable at run time;
// use [TryODRecordCopyPolicies] to get an error instead.
//
// Introduced in macOS 10.9.
//
// Deprecated: Deprecated since macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordCopyPolicies(_:_:)
func ODRecordCopyPolicies(record ODRecordRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryODRecordCopyPolicies(record, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordCopySupportedPoliciesSymbol uintptr
var _oDRecordCopySupportedPoliciesErr error

// TryODRecordCopySupportedPolicies is like [ODRecordCopySupportedPolicies] but returns an error
// instead of panicking if ODRecordCopySupportedPolicies is unavailable at run time.
func TryODRecordCopySupportedPolicies(record ODRecordRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDRecordCopySupportedPoliciesSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODRecordCopySupportedPolicies", "10.9", _oDRecordCopySupportedPoliciesErr)
	}
	_r1 := appleffi.Call2(_oDRecordCopySupportedPoliciesSymbol, uintptr(record), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// ODRecordCopySupportedPolicies.
//
// It panics if ODRecordCopySupportedPolicies is unavailable at run time;
// use [TryODRecordCopySupportedPolicies] to get an error instead.
//
// Introduced in macOS 10.9.
//
// Deprecated: Deprecated since macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordCopySupportedPolicies(_:_:)
func ODRecordCopySupportedPolicies(record ODRecordRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryODRecordCopySupportedPolicies(record, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordCopyValuesSymbol uintptr
var _oDRecordCopyValuesErr error

// TryODRecordCopyValues is like [ODRecordCopyValues] but returns an error
// instead of panicking if ODRecordCopyValues is unavailable at run time.
func TryODRecordCopyValues(record ODRecordRef, attribute unsafe.Pointer, err *corefoundation.CFErrorRef) (corefoundation.CFArrayRef, error) {
	if _oDRecordCopyValuesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("ODRecordCopyValues", "10.6", _oDRecordCopyValuesErr)
	}
	_r1 := appleffi.Call3(_oDRecordCopyValuesSymbol, uintptr(record), uintptr(attribute), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFArrayRef(_r1), nil
}

// ODRecordCopyValues returns the value of a single attribute of a record.
//
// It panics if ODRecordCopyValues is unavailable at run time;
// use [TryODRecordCopyValues] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordCopyValues(_:_:_:)
func ODRecordCopyValues(record ODRecordRef, attribute unsafe.Pointer, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef {
	result, callErr := TryODRecordCopyValues(record, attribute, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordDeleteSymbol uintptr
var _oDRecordDeleteErr error

// TryODRecordDelete is like [ODRecordDelete] but returns an error
// instead of panicking if ODRecordDelete is unavailable at run time.
func TryODRecordDelete(record ODRecordRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordDeleteSymbol == 0 {
		return false, symbolCallError("ODRecordDelete", "10.6", _oDRecordDeleteErr)
	}
	_r1 := appleffi.Call2(_oDRecordDeleteSymbol, uintptr(record), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODRecordDelete deletes a record from a node and invalidates the record.
//
// It panics if ODRecordDelete is unavailable at run time;
// use [TryODRecordDelete] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordDelete(_:_:)
func ODRecordDelete(record ODRecordRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordDelete(record, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordGetRecordNameSymbol uintptr
var _oDRecordGetRecordNameErr error

// TryODRecordGetRecordName is like [ODRecordGetRecordName] but returns an error
// instead of panicking if ODRecordGetRecordName is unavailable at run time.
func TryODRecordGetRecordName(record ODRecordRef) (corefoundation.CFStringRef, error) {
	if _oDRecordGetRecordNameSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("ODRecordGetRecordName", "10.6", _oDRecordGetRecordNameErr)
	}
	_r1 := appleffi.Call1(_oDRecordGetRecordNameSymbol, uintptr(record))
	return corefoundation.CFStringRef(_r1), nil
}

// ODRecordGetRecordName returns the official name of a record.
//
// It panics if ODRecordGetRecordName is unavailable at run time;
// use [TryODRecordGetRecordName] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordGetRecordName(_:)
func ODRecordGetRecordName(record ODRecordRef) corefoundation.CFStringRef {
	result, callErr := TryODRecordGetRecordName(record)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordGetRecordTypeSymbol uintptr
var _oDRecordGetRecordTypeErr error

// TryODRecordGetRecordType is like [ODRecordGetRecordType] but returns an error
// instead of panicking if ODRecordGetRecordType is unavailable at run time.
func TryODRecordGetRecordType(record ODRecordRef) (corefoundation.CFStringRef, error) {
	if _oDRecordGetRecordTypeSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("ODRecordGetRecordType", "10.6", _oDRecordGetRecordTypeErr)
	}
	_r1 := appleffi.Call1(_oDRecordGetRecordTypeSymbol, uintptr(record))
	return corefoundation.CFStringRef(_r1), nil
}

// ODRecordGetRecordType returns the type of a record.
//
// It panics if ODRecordGetRecordType is unavailable at run time;
// use [TryODRecordGetRecordType] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordGetRecordType(_:)
func ODRecordGetRecordType(record ODRecordRef) corefoundation.CFStringRef {
	result, callErr := TryODRecordGetRecordType(record)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordGetTypeIDSymbol uintptr
var _oDRecordGetTypeIDErr error

// TryODRecordGetTypeID is like [ODRecordGetTypeID] but returns an error
// instead of panicking if ODRecordGetTypeID is unavailable at run time.
func TryODRecordGetTypeID() (uint, error) {
	if _oDRecordGetTypeIDSymbol == 0 {
		return 0, symbolCallError("ODRecordGetTypeID", "10.6", _oDRecordGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_oDRecordGetTypeIDSymbol)
	return uint(_r1), nil
}

// ODRecordGetTypeID returns the type ID for a record.
//
// It panics if ODRecordGetTypeID is unavailable at run time;
// use [TryODRecordGetTypeID] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordGetTypeID()
func ODRecordGetTypeID() uint {
	result, callErr := TryODRecordGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordPasswordChangeAllowedSymbol uintptr
var _oDRecordPasswordChangeAllowedErr error

// TryODRecordPasswordChangeAllowed is like [ODRecordPasswordChangeAllowed] but returns an error
// instead of panicking if ODRecordPasswordChangeAllowed is unavailable at run time.
func TryODRecordPasswordChangeAllowed(record ODRecordRef, newPassword corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordPasswordChangeAllowedSymbol == 0 {
		return false, symbolCallError("ODRecordPasswordChangeAllowed", "10.10", _oDRecordPasswordChangeAllowedErr)
	}
	_r1 := appleffi.Call3(_oDRecordPasswordChangeAllowedSymbol, uintptr(record), uintptr(newPassword), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODRecordPasswordChangeAllowed.
//
// It panics if ODRecordPasswordChangeAllowed is unavailable at run time;
// use [TryODRecordPasswordChangeAllowed] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordPasswordChangeAllowed(_:_:_:)
func ODRecordPasswordChangeAllowed(record ODRecordRef, newPassword corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordPasswordChangeAllowed(record, newPassword, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordRemoveAccountPolicy func(record ODRecordRef, policy corefoundation.CFDictionaryRef, category ODPolicyCategoryType, err *corefoundation.CFErrorRef) bool
var _oDRecordRemoveAccountPolicyErr error

// TryODRecordRemoveAccountPolicy is like [ODRecordRemoveAccountPolicy] but returns an error
// instead of panicking if ODRecordRemoveAccountPolicy is unavailable at run time.
func TryODRecordRemoveAccountPolicy(record ODRecordRef, policy corefoundation.CFDictionaryRef, category ODPolicyCategoryType, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordRemoveAccountPolicy == nil {
		return false, symbolCallError("ODRecordRemoveAccountPolicy", "10.10", _oDRecordRemoveAccountPolicyErr)
	}
	return _oDRecordRemoveAccountPolicy(record, policy, category, err), nil
}

// ODRecordRemoveAccountPolicy.
//
// It panics if ODRecordRemoveAccountPolicy is unavailable at run time;
// use [TryODRecordRemoveAccountPolicy] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordRemoveAccountPolicy(_:_:_:_:)
func ODRecordRemoveAccountPolicy(record ODRecordRef, policy corefoundation.CFDictionaryRef, category ODPolicyCategoryType, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordRemoveAccountPolicy(record, policy, category, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordRemoveMemberSymbol uintptr
var _oDRecordRemoveMemberErr error

// TryODRecordRemoveMember is like [ODRecordRemoveMember] but returns an error
// instead of panicking if ODRecordRemoveMember is unavailable at run time.
func TryODRecordRemoveMember(group ODRecordRef, member ODRecordRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordRemoveMemberSymbol == 0 {
		return false, symbolCallError("ODRecordRemoveMember", "10.6", _oDRecordRemoveMemberErr)
	}
	_r1 := appleffi.Call3(_oDRecordRemoveMemberSymbol, uintptr(group), uintptr(member), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODRecordRemoveMember removes a record as a member from a specified group record.
//
// It panics if ODRecordRemoveMember is unavailable at run time;
// use [TryODRecordRemoveMember] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordRemoveMember(_:_:_:)
func ODRecordRemoveMember(group ODRecordRef, member ODRecordRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordRemoveMember(group, member, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordRemovePolicy func(record ODRecordRef, policy ODPolicyType, err *corefoundation.CFErrorRef) bool
var _oDRecordRemovePolicyErr error

// TryODRecordRemovePolicy is like [ODRecordRemovePolicy] but returns an error
// instead of panicking if ODRecordRemovePolicy is unavailable at run time.
func TryODRecordRemovePolicy(record ODRecordRef, policy ODPolicyType, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordRemovePolicy == nil {
		return false, symbolCallError("ODRecordRemovePolicy", "10.9", _oDRecordRemovePolicyErr)
	}
	return _oDRecordRemovePolicy(record, policy, err), nil
}

// ODRecordRemovePolicy.
//
// It panics if ODRecordRemovePolicy is unavailable at run time;
// use [TryODRecordRemovePolicy] to get an error instead.
//
// Introduced in macOS 10.9.
//
// Deprecated: Deprecated since macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordRemovePolicy(_:_:_:)
func ODRecordRemovePolicy(record ODRecordRef, policy ODPolicyType, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordRemovePolicy(record, policy, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordRemoveValue func(record ODRecordRef, attribute unsafe.Pointer, value corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) bool
var _oDRecordRemoveValueErr error

// TryODRecordRemoveValue is like [ODRecordRemoveValue] but returns an error
// instead of panicking if ODRecordRemoveValue is unavailable at run time.
func TryODRecordRemoveValue(record ODRecordRef, attribute unsafe.Pointer, value corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordRemoveValue == nil {
		return false, symbolCallError("ODRecordRemoveValue", "10.6", _oDRecordRemoveValueErr)
	}
	return _oDRecordRemoveValue(record, attribute, value, err), nil
}

// ODRecordRemoveValue removes a value from a record’s attribute.
//
// It panics if ODRecordRemoveValue is unavailable at run time;
// use [TryODRecordRemoveValue] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordRemoveValue(_:_:_:_:)
func ODRecordRemoveValue(record ODRecordRef, attribute unsafe.Pointer, value corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordRemoveValue(record, attribute, value, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordSecondsUntilAuthenticationsExpireSymbol uintptr
var _oDRecordSecondsUntilAuthenticationsExpireErr error

// TryODRecordSecondsUntilAuthenticationsExpire is like [ODRecordSecondsUntilAuthenticationsExpire] but returns an error
// instead of panicking if ODRecordSecondsUntilAuthenticationsExpire is unavailable at run time.
func TryODRecordSecondsUntilAuthenticationsExpire(record ODRecordRef) (int64, error) {
	if _oDRecordSecondsUntilAuthenticationsExpireSymbol == 0 {
		return 0, symbolCallError("ODRecordSecondsUntilAuthenticationsExpire", "10.10", _oDRecordSecondsUntilAuthenticationsExpireErr)
	}
	_r1 := appleffi.Call1(_oDRecordSecondsUntilAuthenticationsExpireSymbol, uintptr(record))
	return int64(_r1), nil
}

// ODRecordSecondsUntilAuthenticationsExpire.
//
// It panics if ODRecordSecondsUntilAuthenticationsExpire is unavailable at run time;
// use [TryODRecordSecondsUntilAuthenticationsExpire] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordSecondsUntilAuthenticationsExpire(_:)
func ODRecordSecondsUntilAuthenticationsExpire(record ODRecordRef) int64 {
	result, callErr := TryODRecordSecondsUntilAuthenticationsExpire(record)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordSecondsUntilPasswordExpiresSymbol uintptr
var _oDRecordSecondsUntilPasswordExpiresErr error

// TryODRecordSecondsUntilPasswordExpires is like [ODRecordSecondsUntilPasswordExpires] but returns an error
// instead of panicking if ODRecordSecondsUntilPasswordExpires is unavailable at run time.
func TryODRecordSecondsUntilPasswordExpires(record ODRecordRef) (int64, error) {
	if _oDRecordSecondsUntilPasswordExpiresSymbol == 0 {
		return 0, symbolCallError("ODRecordSecondsUntilPasswordExpires", "10.10", _oDRecordSecondsUntilPasswordExpiresErr)
	}
	_r1 := appleffi.Call1(_oDRecordSecondsUntilPasswordExpiresSymbol, uintptr(record))
	return int64(_r1), nil
}

// ODRecordSecondsUntilPasswordExpires.
//
// It panics if ODRecordSecondsUntilPasswordExpires is unavailable at run time;
// use [TryODRecordSecondsUntilPasswordExpires] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordSecondsUntilPasswordExpires(_:)
func ODRecordSecondsUntilPasswordExpires(record ODRecordRef) int64 {
	result, callErr := TryODRecordSecondsUntilPasswordExpires(record)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordSetAccountPoliciesSymbol uintptr
var _oDRecordSetAccountPoliciesErr error

// TryODRecordSetAccountPolicies is like [ODRecordSetAccountPolicies] but returns an error
// instead of panicking if ODRecordSetAccountPolicies is unavailable at run time.
func TryODRecordSetAccountPolicies(record ODRecordRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordSetAccountPoliciesSymbol == 0 {
		return false, symbolCallError("ODRecordSetAccountPolicies", "10.10", _oDRecordSetAccountPoliciesErr)
	}
	_r1 := appleffi.Call3(_oDRecordSetAccountPoliciesSymbol, uintptr(record), uintptr(policies), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODRecordSetAccountPolicies.
//
// It panics if ODRecordSetAccountPolicies is unavailable at run time;
// use [TryODRecordSetAccountPolicies] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordSetAccountPolicies(_:_:_:)
func ODRecordSetAccountPolicies(record ODRecordRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordSetAccountPolicies(record, policies, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordSetNodeCredentialsSymbol uintptr
var _oDRecordSetNodeCredentialsErr error

// TryODRecordSetNodeCredentials is like [ODRecordSetNodeCredentials] but returns an error
// instead of panicking if ODRecordSetNodeCredentials is unavailable at run time.
func TryODRecordSetNodeCredentials(record ODRecordRef, username corefoundation.CFStringRef, password corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordSetNodeCredentialsSymbol == 0 {
		return false, symbolCallError("ODRecordSetNodeCredentials", "10.6", _oDRecordSetNodeCredentialsErr)
	}
	_r1 := appleffi.Call4(_oDRecordSetNodeCredentialsSymbol, uintptr(record), uintptr(username), uintptr(password), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODRecordSetNodeCredentials sets node authentication credentials for a given record.
//
// It panics if ODRecordSetNodeCredentials is unavailable at run time;
// use [TryODRecordSetNodeCredentials] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordSetNodeCredentials(_:_:_:_:)
func ODRecordSetNodeCredentials(record ODRecordRef, username corefoundation.CFStringRef, password corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordSetNodeCredentials(record, username, password, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordSetNodeCredentialsExtended func(record ODRecordRef, recordType unsafe.Pointer, authType ODAuthenticationType, authItems corefoundation.CFArrayRef, outAuthItems *corefoundation.CFArrayRef, outContext *ODContextRef, err *corefoundation.CFErrorRef) bool
var _oDRecordSetNodeCredentialsExtendedErr error

// TryODRecordSetNodeCredentialsExtended is like [ODRecordSetNodeCredentialsExtended] but returns an error
// instead of panicking if ODRecordSetNodeCredentialsExtended is unavailable at run time.
func TryODRecordSetNodeCredentialsExtended(record ODRecordRef, recordType unsafe.Pointer, authType ODAuthenticationType, authItems corefoundation.CFArrayRef, outAuthItems *corefoundation.CFArrayRef, outContext *ODContextRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordSetNodeCredentialsExtended == nil {
		return false, symbolCallError("ODRecordSetNodeCredentialsExtended", "10.6", _oDRecordSetNodeCredentialsExtendedErr)
	}
	return _oDRecordSetNodeCredentialsExtended(record, recordType, authType, authItems, outAuthItems, outContext, err), nil
}

// ODRecordSetNodeCredentialsExtended sets node authentication credentials for a record using a specified authentication method.
//
// It panics if ODRecordSetNodeCredentialsExtended is unavailable at run time;
// use [TryODRecordSetNodeCredentialsExtended] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordSetNodeCredentialsExtended(_:_:_:_:_:_:_:)
func ODRecordSetNodeCredentialsExtended(record ODRecordRef, recordType unsafe.Pointer, authType ODAuthenticationType, authItems corefoundation.CFArrayRef, outAuthItems *corefoundation.CFArrayRef, outContext *ODContextRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordSetNodeCredentialsExtended(record, recordType, authType, authItems, outAuthItems, outContext, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordSetNodeCredentialsUsingKerberosCacheSymbol uintptr
var _oDRecordSetNodeCredentialsUsingKerberosCacheErr error

// TryODRecordSetNodeCredentialsUsingKerberosCache is like [ODRecordSetNodeCredentialsUsingKerberosCache] but returns an error
// instead of panicking if ODRecordSetNodeCredentialsUsingKerberosCache is unavailable at run time.
func TryODRecordSetNodeCredentialsUsingKerberosCache(record ODRecordRef, cacheName corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordSetNodeCredentialsUsingKerberosCacheSymbol == 0 {
		return false, symbolCallError("ODRecordSetNodeCredentialsUsingKerberosCache", "10.6", _oDRecordSetNodeCredentialsUsingKerberosCacheErr)
	}
	_r1 := appleffi.Call3(_oDRecordSetNodeCredentialsUsingKerberosCacheSymbol, uintptr(record), uintptr(cacheName), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODRecordSetNodeCredentialsUsingKerberosCache sets credentials for interacting with a record’s node with the Kerberos cache.
//
// It panics if ODRecordSetNodeCredentialsUsingKerberosCache is unavailable at run time;
// use [TryODRecordSetNodeCredentialsUsingKerberosCache] to get an error instead.
//
// Introduced in macOS 10.6.
//
// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordSetNodeCredentialsUsingKerberosCache
func ODRecordSetNodeCredentialsUsingKerberosCache(record ODRecordRef, cacheName corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordSetNodeCredentialsUsingKerberosCache(record, cacheName, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordSetPoliciesSymbol uintptr
var _oDRecordSetPoliciesErr error

// TryODRecordSetPolicies is like [ODRecordSetPolicies] but returns an error
// instead of panicking if ODRecordSetPolicies is unavailable at run time.
func TryODRecordSetPolicies(record ODRecordRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordSetPoliciesSymbol == 0 {
		return false, symbolCallError("ODRecordSetPolicies", "10.9", _oDRecordSetPoliciesErr)
	}
	_r1 := appleffi.Call3(_oDRecordSetPoliciesSymbol, uintptr(record), uintptr(policies), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODRecordSetPolicies.
//
// It panics if ODRecordSetPolicies is unavailable at run time;
// use [TryODRecordSetPolicies] to get an error instead.
//
// Introduced in macOS 10.9.
//
// Deprecated: Deprecated since macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordSetPolicies(_:_:_:)
func ODRecordSetPolicies(record ODRecordRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordSetPolicies(record, policies, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordSetPolicy func(record ODRecordRef, policy ODPolicyType, value corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) bool
var _oDRecordSetPolicyErr error

// TryODRecordSetPolicy is like [ODRecordSetPolicy] but returns an error
// instead of panicking if ODRecordSetPolicy is unavailable at run time.
func TryODRecordSetPolicy(record ODRecordRef, policy ODPolicyType, value corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordSetPolicy == nil {
		return false, symbolCallError("ODRecordSetPolicy", "10.9", _oDRecordSetPolicyErr)
	}
	return _oDRecordSetPolicy(record, policy, value, err), nil
}

// ODRecordSetPolicy.
//
// It panics if ODRecordSetPolicy is unavailable at run time;
// use [TryODRecordSetPolicy] to get an error instead.
//
// Introduced in macOS 10.9.
//
// Deprecated: Deprecated since macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordSetPolicy(_:_:_:_:)
func ODRecordSetPolicy(record ODRecordRef, policy ODPolicyType, value corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordSetPolicy(record, policy, value, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordSetValue func(record ODRecordRef, attribute unsafe.Pointer, valueOrValues corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) bool
var _oDRecordSetValueErr error

// TryODRecordSetValue is like [ODRecordSetValue] but returns an error
// instead of panicking if ODRecordSetValue is unavailable at run time.
func TryODRecordSetValue(record ODRecordRef, attribute unsafe.Pointer, valueOrValues corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordSetValue == nil {
		return false, symbolCallError("ODRecordSetValue", "10.6", _oDRecordSetValueErr)
	}
	return _oDRecordSetValue(record, attribute, valueOrValues, err), nil
}

// ODRecordSetValue sets one or more attribute values of a record.
//
// It panics if ODRecordSetValue is unavailable at run time;
// use [TryODRecordSetValue] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordSetValue(_:_:_:_:)
func ODRecordSetValue(record ODRecordRef, attribute unsafe.Pointer, valueOrValues corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordSetValue(record, attribute, valueOrValues, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordSynchronizeSymbol uintptr
var _oDRecordSynchronizeErr error

// TryODRecordSynchronize is like [ODRecordSynchronize] but returns an error
// instead of panicking if ODRecordSynchronize is unavailable at run time.
func TryODRecordSynchronize(record ODRecordRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordSynchronizeSymbol == 0 {
		return false, symbolCallError("ODRecordSynchronize", "10.6", _oDRecordSynchronizeErr)
	}
	_r1 := appleffi.Call2(_oDRecordSynchronizeSymbol, uintptr(record), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODRecordSynchronize synchronizes a record with the directory to get current data and commit changes.
//
// It panics if ODRecordSynchronize is unavailable at run time;
// use [TryODRecordSynchronize] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordSynchronize(_:_:)
func ODRecordSynchronize(record ODRecordRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordSynchronize(record, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordVerifyPasswordSymbol uintptr
var _oDRecordVerifyPasswordErr error

// TryODRecordVerifyPassword is like [ODRecordVerifyPassword] but returns an error
// instead of panicking if ODRecordVerifyPassword is unavailable at run time.
func TryODRecordVerifyPassword(record ODRecordRef, password corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordVerifyPasswordSymbol == 0 {
		return false, symbolCallError("ODRecordVerifyPassword", "10.6", _oDRecordVerifyPasswordErr)
	}
	_r1 := appleffi.Call3(_oDRecordVerifyPasswordSymbol, uintptr(record), uintptr(password), uintptr(unsafe.Pointer(err)))
	return byte(_r1) != 0, nil
}

// ODRecordVerifyPassword verifies a given password for a record.
//
// It panics if ODRecordVerifyPassword is unavailable at run time;
// use [TryODRecordVerifyPassword] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordVerifyPassword(_:_:_:)
func ODRecordVerifyPassword(record ODRecordRef, password corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordVerifyPassword(record, password, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordVerifyPasswordExtended func(record ODRecordRef, authType ODAuthenticationType, authItems corefoundation.CFArrayRef, outAuthItems *corefoundation.CFArrayRef, outContext *ODContextRef, err *corefoundation.CFErrorRef) bool
var _oDRecordVerifyPasswordExtendedErr error

// TryODRecordVerifyPasswordExtended is like [ODRecordVerifyPasswordExtended] but returns an error
// instead of panicking if ODRecordVerifyPasswordExtended is unavailable at run time.
func TryODRecordVerifyPasswordExtended(record ODRecordRef, authType ODAuthenticationType, authItems corefoundation.CFArrayRef, outAuthItems *corefoundation.CFArrayRef, outContext *ODContextRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordVerifyPasswordExtended == nil {
		return false, symbolCallError("ODRecordVerifyPasswordExtended", "10.6", _oDRecordVerifyPasswordExtendedErr)
	}
	return _oDRecordVerifyPasswordExtended(record, authType, authItems, outAuthItems, outContext, err), nil
}

// ODRecordVerifyPasswordExtended verifies a given password for a record given a specified authentication method.
//
// It panics if ODRecordVerifyPasswordExtended is unavailable at run time;
// use [TryODRecordVerifyPasswordExtended] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordVerifyPasswordExtended(_:_:_:_:_:_:)
func ODRecordVerifyPasswordExtended(record ODRecordRef, authType ODAuthenticationType, authItems corefoundation.CFArrayRef, outAuthItems *corefoundation.CFArrayRef, outContext *ODContextRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordVerifyPasswordExtended(record, authType, authItems, outAuthItems, outContext, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordWillAuthenticationsExpireSymbol uintptr
var _oDRecordWillAuthenticationsExpireErr error

// TryODRecordWillAuthenticationsExpire is like [ODRecordWillAuthenticationsExpire] but returns an error
// instead of panicking if ODRecordWillAuthenticationsExpire is unavailable at run time.
func TryODRecordWillAuthenticationsExpire(record ODRecordRef, willExpireIn uint64) (bool, error) {
	if _oDRecordWillAuthenticationsExpireSymbol == 0 {
		return false, symbolCallError("ODRecordWillAuthenticationsExpire", "10.10", _oDRecordWillAuthenticationsExpireErr)
	}
	_r1 := appleffi.Call2(_oDRecordWillAuthenticationsExpireSymbol, uintptr(record), uintptr(willExpireIn))
	return byte(_r1) != 0, nil
}

// ODRecordWillAuthenticationsExpire.
//
// It panics if ODRecordWillAuthenticationsExpire is unavailable at run time;
// use [TryODRecordWillAuthenticationsExpire] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordWillAuthenticationsExpire(_:_:)
func ODRecordWillAuthenticationsExpire(record ODRecordRef, willExpireIn uint64) bool {
	result, callErr := TryODRecordWillAuthenticationsExpire(record, willExpireIn)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordWillPasswordExpireSymbol uintptr
var _oDRecordWillPasswordExpireErr error

// TryODRecordWillPasswordExpire is like [ODRecordWillPasswordExpire] but returns an error
// instead of panicking if ODRecordWillPasswordExpire is unavailable at run time.
func TryODRecordWillPasswordExpire(record ODRecordRef, willExpireIn uint64) (bool, error) {
	if _oDRecordWillPasswordExpireSymbol == 0 {
		return false, symbolCallError("ODRecordWillPasswordExpire", "10.10", _oDRecordWillPasswordExpireErr)
	}
	_r1 := appleffi.Call2(_oDRecordWillPasswordExpireSymbol, uintptr(record), uintptr(willExpireIn))
	return byte(_r1) != 0, nil
}

// ODRecordWillPasswordExpire.
//
// It panics if ODRecordWillPasswordExpire is unavailable at run time;
// use [TryODRecordWillPasswordExpire] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordWillPasswordExpire(_:_:)
func ODRecordWillPasswordExpire(record ODRecordRef, willExpireIn uint64) bool {
	result, callErr := TryODRecordWillPasswordExpire(record, willExpireIn)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDSessionCopyNodeNamesSymbol uintptr
var _oDSessionCopyNodeNamesErr error

// TryODSessionCopyNodeNames is like [ODSessionCopyNodeNames] but returns an error
// instead of panicking if ODSessionCopyNodeNames is unavailable at run time.
func TryODSessionCopyNodeNames(allocator corefoundation.CFAllocatorRef, session ODSessionRef, err *corefoundation.CFErrorRef) (corefoundation.CFArrayRef, error) {
	if _oDSessionCopyNodeNamesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("ODSessionCopyNodeNames", "10.6", _oDSessionCopyNodeNamesErr)
	}
	_r1 := appleffi.Call3(_oDSessionCopyNodeNamesSymbol, uintptr(allocator), uintptr(session), uintptr(unsafe.Pointer(err)))
	return corefoundation.CFArrayRef(_r1), nil
}

// ODSessionCopyNodeNames returns the names of nodes registered in a given session.
//
// It panics if ODSessionCopyNodeNames is unavailable at run time;
// use [TryODSessionCopyNodeNames] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODSessionCopyNodeNames(_:_:_:)
func ODSessionCopyNodeNames(allocator corefoundation.CFAllocatorRef, session ODSessionRef, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef {
	result, callErr := TryODSessionCopyNodeNames(allocator, session, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDSessionCreateSymbol uintptr
var _oDSessionCreateErr error

// TryODSessionCreate is like [ODSessionCreate] but returns an error
// instead of panicking if ODSessionCreate is unavailable at run time.
func TryODSessionCreate(allocator corefoundation.CFAllocatorRef, options corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) (ODSessionRef, error) {
	if _oDSessionCreateSymbol == 0 {
		return *new(ODSessionRef), symbolCallError("ODSessionCreate", "10.6", _oDSessionCreateErr)
	}
	_r1 := appleffi.Call3(_oDSessionCreateSymbol, uintptr(allocator), uintptr(options), uintptr(unsafe.Pointer(err)))
	return ODSessionRef(_r1), nil
}

// ODSessionCreate creates a session to be passed to node functions.
//
// It panics if ODSessionCreate is unavailable at run time;
// use [TryODSessionCreate] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODSessionCreate(_:_:_:)
func ODSessionCreate(allocator corefoundation.CFAllocatorRef, options corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) ODSessionRef {
	result, callErr := TryODSessionCreate(allocator, options, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDSessionGetTypeIDSymbol uintptr
var _oDSessionGetTypeIDErr error

// TryODSessionGetTypeID is like [ODSessionGetTypeID] but returns an error
// instead of panicking if ODSessionGetTypeID is unavailable at run time.
func TryODSessionGetTypeID() (uint, error) {
	if _oDSessionGetTypeIDSymbol == 0 {
		return 0, symbolCallError("ODSessionGetTypeID", "10.6", _oDSessionGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_oDSessionGetTypeIDSymbol)
	return uint(_r1), nil
}

// ODSessionGetTypeID returns the type ID for a session.
//
// It panics if ODSessionGetTypeID is unavailable at run time;
// use [TryODSessionGetTypeID] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODSessionGetTypeID()
func ODSessionGetTypeID() uint {
	result, callErr := TryODSessionGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_oDContextGetTypeIDSymbol, &_oDContextGetTypeIDErr, frameworkHandle, "ODContextGetTypeID", "")
	registerFunc(&_oDNodeAddAccountPolicy, &_oDNodeAddAccountPolicyErr, frameworkHandle, "ODNodeAddAccountPolicy", "10.10")
	registerSymbol(&_oDNodeCopyAccountPoliciesSymbol, &_oDNodeCopyAccountPoliciesErr, frameworkHandle, "ODNodeCopyAccountPolicies", "10.10")
	registerSymbol(&_oDNodeCopyDetailsSymbol, &_oDNodeCopyDetailsErr, frameworkHandle, "ODNodeCopyDetails", "10.6")
	registerSymbol(&_oDNodeCopyPoliciesSymbol, &_oDNodeCopyPoliciesErr, frameworkHandle, "ODNodeCopyPolicies", "10.9")
	registerFunc(&_oDNodeCopyRecord, &_oDNodeCopyRecordErr, frameworkHandle, "ODNodeCopyRecord", "10.6")
	registerSymbol(&_oDNodeCopySubnodeNamesSymbol, &_oDNodeCopySubnodeNamesErr, frameworkHandle, "ODNodeCopySubnodeNames", "10.6")
	registerSymbol(&_oDNodeCopySupportedAttributesSymbol, &_oDNodeCopySupportedAttributesErr, frameworkHandle, "ODNodeCopySupportedAttributes", "10.6")
	registerSymbol(&_oDNodeCopySupportedPoliciesSymbol, &_oDNodeCopySupportedPoliciesErr, frameworkHandle, "ODNodeCopySupportedPolicies", "10.9")
	registerSymbol(&_oDNodeCopySupportedRecordTypesSymbol, &_oDNodeCopySupportedRecordTypesErr, frameworkHandle, "ODNodeCopySupportedRecordTypes", "10.6")
	registerSymbol(&_oDNodeCopyUnreachableSubnodeNamesSymbol, &_oDNodeCopyUnreachableSubnodeNamesErr, frameworkHandle, "ODNodeCopyUnreachableSubnodeNames", "10.6")
	registerSymbol(&_oDNodeCreateCopySymbol, &_oDNodeCreateCopyErr, frameworkHandle, "ODNodeCreateCopy", "10.6")
	registerSymbol(&_oDNodeCreateRecordSymbol, &_oDNodeCreateRecordErr, frameworkHandle, "ODNodeCreateRecord", "10.6")
	registerSymbol(&_oDNodeCreateWithNameSymbol, &_oDNodeCreateWithNameErr, frameworkHandle, "ODNodeCreateWithName", "10.6")
	registerSymbol(&_oDNodeCreateWithNodeTypeSymbol, &_oDNodeCreateWithNodeTypeErr, frameworkHandle, "ODNodeCreateWithNodeType", "10.6")
	registerSymbol(&_oDNodeCustomCallSymbol, &_oDNodeCustomCallErr, frameworkHandle, "ODNodeCustomCall", "10.6")
	registerFunc(&_oDNodeCustomFunction, &_oDNodeCustomFunctionErr, frameworkHandle, "ODNodeCustomFunction", "10.9")
	registerSymbol(&_oDNodeGetNameSymbol, &_oDNodeGetNameErr, frameworkHandle, "ODNodeGetName", "10.6")
	registerSymbol(&_oDNodeGetTypeIDSymbol, &_oDNodeGetTypeIDErr, frameworkHandle, "ODNodeGetTypeID", "10.6")
	registerSymbol(&_oDNodePasswordContentCheckSymbol, &_oDNodePasswordContentCheckErr, frameworkHandle, "ODNodePasswordContentCheck", "10.10")
	registerFunc(&_oDNodeRemoveAccountPolicy, &_oDNodeRemoveAccountPolicyErr, frameworkHandle, "ODNodeRemoveAccountPolicy", "10.10")
	registerFunc(&_oDNodeRemovePolicy, &_oDNodeRemovePolicyErr, frameworkHandle, "ODNodeRemovePolicy", "10.9")
	registerSymbol(&_oDNodeSetAccountPoliciesSymbol, &_oDNodeSetAccountPoliciesErr, frameworkHandle, "ODNodeSetAccountPolicies", "10.10")
	registerSymbol(&_oDNodeSetCredentialsSymbol, &_oDNodeSetCredentialsErr, frameworkHandle, "ODNodeSetCredentials", "10.6")
	registerFunc(&_oDNodeSetCredentialsExtended, &_oDNodeSetCredentialsExtendedErr, frameworkHandle, "ODNodeSetCredentialsExtended", "10.6")
	registerSymbol(&_oDNodeSetCredentialsUsingKerberosCacheSymbol, &_oDNodeSetCredentialsUsingKerberosCacheErr, frameworkHandle, "ODNodeSetCredentialsUsingKerberosCache", "10.6")
	registerSymbol(&_oDNodeSetPoliciesSymbol, &_oDNodeSetPoliciesErr, frameworkHandle, "ODNodeSetPolicies", "10.9")
	registerFunc(&_oDNodeSetPolicy, &_oDNodeSetPolicyErr, frameworkHandle, "ODNodeSetPolicy", "10.9")
	registerSymbol(&_oDQueryCopyResultsSymbol, &_oDQueryCopyResultsErr, frameworkHandle, "ODQueryCopyResults", "10.6")
	registerFunc(&_oDQueryCreateWithNode, &_oDQueryCreateWithNodeErr, frameworkHandle, "ODQueryCreateWithNode", "10.6")
	registerFunc(&_oDQueryCreateWithNodeType, &_oDQueryCreateWithNodeTypeErr, frameworkHandle, "ODQueryCreateWithNodeType", "10.6")
	registerSymbol(&_oDQueryGetTypeIDSymbol, &_oDQueryGetTypeIDErr, frameworkHandle, "ODQueryGetTypeID", "10.6")
	registerSymbol(&_oDQueryScheduleWithRunLoopSymbol, &_oDQueryScheduleWithRunLoopErr, frameworkHandle, "ODQueryScheduleWithRunLoop", "10.6")
	registerFunc(&_oDQuerySetCallback, &_oDQuerySetCallbackErr, frameworkHandle, "ODQuerySetCallback", "10.6")
	registerFunc(&_oDQuerySetDispatchQueue, &_oDQuerySetDispatchQueueErr, frameworkHandle, "ODQuerySetDispatchQueue", "10.6")
	registerSymbol(&_oDQuerySynchronizeSymbol, &_oDQuerySynchronizeErr, frameworkHandle, "ODQuerySynchronize", "10.6")
	registerSymbol(&_oDQueryUnscheduleFromRunLoopSymbol, &_oDQueryUnscheduleFromRunLoopErr, frameworkHandle, "ODQueryUnscheduleFromRunLoop", "10.6")
	registerFunc(&_oDRecordAddAccountPolicy, &_oDRecordAddAccountPolicyErr, frameworkHandle, "ODRecordAddAccountPolicy", "10.10")
	registerSymbol(&_oDRecordAddMemberSymbol, &_oDRecordAddMemberErr, frameworkHandle, "ODRecordAddMember", "10.6")
	registerFunc(&_oDRecordAddValue, &_oDRecordAddValueErr, frameworkHandle, "ODRecordAddValue", "10.6")
	registerSymbol(&_oDRecordAuthenticationAllowedSymbol, &_oDRecordAuthenticationAllowedErr, frameworkHandle, "ODRecordAuthenticationAllowed", "10.10")
	registerSymbol(&_oDRecordChangePasswordSymbol, &_oDRecordChangePasswordErr, frameworkHandle, "ODRecordChangePassword", "10.6")
	registerSymbol(&_oDRecordContainsMemberSymbol, &_oDRecordContainsMemberErr, frameworkHandle, "ODRecordContainsMember", "10.6")
	registerSymbol(&_oDRecordCopyAccountPoliciesSymbol, &_oDRecordCopyAccountPoliciesErr, frameworkHandle, "ODRecordCopyAccountPolicies", "10.10")
	registerSymbol(&_oDRecordCopyDetailsSymbol, &_oDRecordCopyDetailsErr, frameworkHandle, "ODRecordCopyDetails", "10.6")
	registerSymbol(&_oDRecordCopyEffectivePoliciesSymbol, &_oDRecordCopyEffectivePoliciesErr, frameworkHandle, "ODRecordCopyEffectivePolicies", "10.9")
	registerSymbol(&_oDRecordCopyPasswordPolicySymbol, &_oDRecordCopyPasswordPolicyErr, frameworkHandle, "ODRecordCopyPasswordPolicy", "10.6")
	registerSymbol(&_oDRecordCopyPoliciesSymbol, &_oDRecordCopyPoliciesErr, frameworkHandle, "ODRecordCopyPolicies", "10.9")
	registerSymbol(&_oDRecordCopySupportedPoliciesSymbol, &_oDRecordCopySupportedPoliciesErr, frameworkHandle, "ODRecordCopySupportedPolicies", "10.9")
	registerSymbol(&_oDRecordCopyValuesSymbol, &_oDRecordCopyValuesErr, frameworkHandle, "ODRecordCopyValues", "10.6")
	registerSymbol(&_oDRecordDeleteSymbol, &_oDRecordDeleteErr, frameworkHandle, "ODRecordDelete", "10.6")
	registerSymbol(&_oDRecordGetRecordNameSymbol, &_oDRecordGetRecordNameErr, frameworkHandle, "ODRecordGetRecordName", "10.6")
	registerSymbol(&_oDRecordGetRecordTypeSymbol, &_oDRecordGetRecordTypeErr, frameworkHandle, "ODRecordGetRecordType", "10.6")
	registerSymbol(&_oDRecordGetTypeIDSymbol, &_oDRecordGetTypeIDErr, frameworkHandle, "ODRecordGetTypeID", "10.6")
	registerSymbol(&_oDRecordPasswordChangeAllowedSymbol, &_oDRecordPasswordChangeAllowedErr, frameworkHandle, "ODRecordPasswordChangeAllowed", "10.10")
	registerFunc(&_oDRecordRemoveAccountPolicy, &_oDRecordRemoveAccountPolicyErr, frameworkHandle, "ODRecordRemoveAccountPolicy", "10.10")
	registerSymbol(&_oDRecordRemoveMemberSymbol, &_oDRecordRemoveMemberErr, frameworkHandle, "ODRecordRemoveMember", "10.6")
	registerFunc(&_oDRecordRemovePolicy, &_oDRecordRemovePolicyErr, frameworkHandle, "ODRecordRemovePolicy", "10.9")
	registerFunc(&_oDRecordRemoveValue, &_oDRecordRemoveValueErr, frameworkHandle, "ODRecordRemoveValue", "10.6")
	registerSymbol(&_oDRecordSecondsUntilAuthenticationsExpireSymbol, &_oDRecordSecondsUntilAuthenticationsExpireErr, frameworkHandle, "ODRecordSecondsUntilAuthenticationsExpire", "10.10")
	registerSymbol(&_oDRecordSecondsUntilPasswordExpiresSymbol, &_oDRecordSecondsUntilPasswordExpiresErr, frameworkHandle, "ODRecordSecondsUntilPasswordExpires", "10.10")
	registerSymbol(&_oDRecordSetAccountPoliciesSymbol, &_oDRecordSetAccountPoliciesErr, frameworkHandle, "ODRecordSetAccountPolicies", "10.10")
	registerSymbol(&_oDRecordSetNodeCredentialsSymbol, &_oDRecordSetNodeCredentialsErr, frameworkHandle, "ODRecordSetNodeCredentials", "10.6")
	registerFunc(&_oDRecordSetNodeCredentialsExtended, &_oDRecordSetNodeCredentialsExtendedErr, frameworkHandle, "ODRecordSetNodeCredentialsExtended", "10.6")
	registerSymbol(&_oDRecordSetNodeCredentialsUsingKerberosCacheSymbol, &_oDRecordSetNodeCredentialsUsingKerberosCacheErr, frameworkHandle, "ODRecordSetNodeCredentialsUsingKerberosCache", "10.6")
	registerSymbol(&_oDRecordSetPoliciesSymbol, &_oDRecordSetPoliciesErr, frameworkHandle, "ODRecordSetPolicies", "10.9")
	registerFunc(&_oDRecordSetPolicy, &_oDRecordSetPolicyErr, frameworkHandle, "ODRecordSetPolicy", "10.9")
	registerFunc(&_oDRecordSetValue, &_oDRecordSetValueErr, frameworkHandle, "ODRecordSetValue", "10.6")
	registerSymbol(&_oDRecordSynchronizeSymbol, &_oDRecordSynchronizeErr, frameworkHandle, "ODRecordSynchronize", "10.6")
	registerSymbol(&_oDRecordVerifyPasswordSymbol, &_oDRecordVerifyPasswordErr, frameworkHandle, "ODRecordVerifyPassword", "10.6")
	registerFunc(&_oDRecordVerifyPasswordExtended, &_oDRecordVerifyPasswordExtendedErr, frameworkHandle, "ODRecordVerifyPasswordExtended", "10.6")
	registerSymbol(&_oDRecordWillAuthenticationsExpireSymbol, &_oDRecordWillAuthenticationsExpireErr, frameworkHandle, "ODRecordWillAuthenticationsExpire", "10.10")
	registerSymbol(&_oDRecordWillPasswordExpireSymbol, &_oDRecordWillPasswordExpireErr, frameworkHandle, "ODRecordWillPasswordExpire", "10.10")
	registerSymbol(&_oDSessionCopyNodeNamesSymbol, &_oDSessionCopyNodeNamesErr, frameworkHandle, "ODSessionCopyNodeNames", "10.6")
	registerSymbol(&_oDSessionCreateSymbol, &_oDSessionCreateErr, frameworkHandle, "ODSessionCreate", "10.6")
	registerSymbol(&_oDSessionGetTypeIDSymbol, &_oDSessionGetTypeIDErr, frameworkHandle, "ODSessionGetTypeID", "10.6")
}
