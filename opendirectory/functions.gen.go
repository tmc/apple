// Code generated from Apple documentation for OpenDirectory. DO NOT EDIT.

package opendirectory

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/dispatch"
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

var _oDContextGetTypeID func() uint
var _oDContextGetTypeIDErr error

// TryODContextGetTypeID is like [ODContextGetTypeID] but returns an error
// instead of panicking if ODContextGetTypeID is unavailable at run time.
func TryODContextGetTypeID() (uint, error) {
	if _oDContextGetTypeID == nil {
		return 0, symbolCallError("ODContextGetTypeID", "", _oDContextGetTypeIDErr)
	}
	return _oDContextGetTypeID(), nil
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
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeAddAccountPolicy(_:_:_:_:)
func ODNodeAddAccountPolicy(node ODNodeRef, policy corefoundation.CFDictionaryRef, category ODPolicyCategoryType, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODNodeAddAccountPolicy(node, policy, category, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCopyAccountPolicies func(node ODNodeRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef
var _oDNodeCopyAccountPoliciesErr error

// TryODNodeCopyAccountPolicies is like [ODNodeCopyAccountPolicies] but returns an error
// instead of panicking if ODNodeCopyAccountPolicies is unavailable at run time.
func TryODNodeCopyAccountPolicies(node ODNodeRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDNodeCopyAccountPolicies == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODNodeCopyAccountPolicies", "10.10", _oDNodeCopyAccountPoliciesErr)
	}
	return _oDNodeCopyAccountPolicies(node, err), nil
}

// ODNodeCopyAccountPolicies.
//
// It panics if ODNodeCopyAccountPolicies is unavailable at run time;
// use [TryODNodeCopyAccountPolicies] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCopyAccountPolicies(_:_:)
func ODNodeCopyAccountPolicies(node ODNodeRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryODNodeCopyAccountPolicies(node, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCopyDetails func(node ODNodeRef, keys corefoundation.CFArrayRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef
var _oDNodeCopyDetailsErr error

// TryODNodeCopyDetails is like [ODNodeCopyDetails] but returns an error
// instead of panicking if ODNodeCopyDetails is unavailable at run time.
func TryODNodeCopyDetails(node ODNodeRef, keys corefoundation.CFArrayRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDNodeCopyDetails == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODNodeCopyDetails", "10.6", _oDNodeCopyDetailsErr)
	}
	return _oDNodeCopyDetails(node, keys, err), nil
}

// ODNodeCopyDetails returns a dictionary containing details about a node.
//
// It panics if ODNodeCopyDetails is unavailable at run time;
// use [TryODNodeCopyDetails] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCopyDetails(_:_:_:)
func ODNodeCopyDetails(node ODNodeRef, keys corefoundation.CFArrayRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryODNodeCopyDetails(node, keys, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCopyPolicies func(node ODNodeRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef
var _oDNodeCopyPoliciesErr error

// TryODNodeCopyPolicies is like [ODNodeCopyPolicies] but returns an error
// instead of panicking if ODNodeCopyPolicies is unavailable at run time.
func TryODNodeCopyPolicies(node ODNodeRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDNodeCopyPolicies == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODNodeCopyPolicies", "10.9", _oDNodeCopyPoliciesErr)
	}
	return _oDNodeCopyPolicies(node, err), nil
}

// ODNodeCopyPolicies.
//
// It panics if ODNodeCopyPolicies is unavailable at run time;
// use [TryODNodeCopyPolicies] to get an error instead.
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
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCopyRecord(_:_:_:_:_:)
func ODNodeCopyRecord(node ODNodeRef, recordType unsafe.Pointer, recordName corefoundation.CFStringRef, attributes corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) ODRecordRef {
	result, callErr := TryODNodeCopyRecord(node, recordType, recordName, attributes, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCopySubnodeNames func(node ODNodeRef, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef
var _oDNodeCopySubnodeNamesErr error

// TryODNodeCopySubnodeNames is like [ODNodeCopySubnodeNames] but returns an error
// instead of panicking if ODNodeCopySubnodeNames is unavailable at run time.
func TryODNodeCopySubnodeNames(node ODNodeRef, err *corefoundation.CFErrorRef) (corefoundation.CFArrayRef, error) {
	if _oDNodeCopySubnodeNames == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("ODNodeCopySubnodeNames", "10.6", _oDNodeCopySubnodeNamesErr)
	}
	return _oDNodeCopySubnodeNames(node, err), nil
}

// ODNodeCopySubnodeNames returns the names of subnodes for a given node.
//
// It panics if ODNodeCopySubnodeNames is unavailable at run time;
// use [TryODNodeCopySubnodeNames] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCopySubnodeNames(_:_:)
func ODNodeCopySubnodeNames(node ODNodeRef, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef {
	result, callErr := TryODNodeCopySubnodeNames(node, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCopySupportedAttributes func(node ODNodeRef, recordType unsafe.Pointer, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef
var _oDNodeCopySupportedAttributesErr error

// TryODNodeCopySupportedAttributes is like [ODNodeCopySupportedAttributes] but returns an error
// instead of panicking if ODNodeCopySupportedAttributes is unavailable at run time.
func TryODNodeCopySupportedAttributes(node ODNodeRef, recordType unsafe.Pointer, err *corefoundation.CFErrorRef) (corefoundation.CFArrayRef, error) {
	if _oDNodeCopySupportedAttributes == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("ODNodeCopySupportedAttributes", "10.6", _oDNodeCopySupportedAttributesErr)
	}
	return _oDNodeCopySupportedAttributes(node, recordType, err), nil
}

// ODNodeCopySupportedAttributes returns an array of attribute types supported by a given node.
//
// It panics if ODNodeCopySupportedAttributes is unavailable at run time;
// use [TryODNodeCopySupportedAttributes] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCopySupportedAttributes(_:_:_:)
func ODNodeCopySupportedAttributes(node ODNodeRef, recordType unsafe.Pointer, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef {
	result, callErr := TryODNodeCopySupportedAttributes(node, recordType, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCopySupportedPolicies func(node ODNodeRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef
var _oDNodeCopySupportedPoliciesErr error

// TryODNodeCopySupportedPolicies is like [ODNodeCopySupportedPolicies] but returns an error
// instead of panicking if ODNodeCopySupportedPolicies is unavailable at run time.
func TryODNodeCopySupportedPolicies(node ODNodeRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDNodeCopySupportedPolicies == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODNodeCopySupportedPolicies", "10.9", _oDNodeCopySupportedPoliciesErr)
	}
	return _oDNodeCopySupportedPolicies(node, err), nil
}

// ODNodeCopySupportedPolicies.
//
// It panics if ODNodeCopySupportedPolicies is unavailable at run time;
// use [TryODNodeCopySupportedPolicies] to get an error instead.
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

var _oDNodeCopySupportedRecordTypes func(node ODNodeRef, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef
var _oDNodeCopySupportedRecordTypesErr error

// TryODNodeCopySupportedRecordTypes is like [ODNodeCopySupportedRecordTypes] but returns an error
// instead of panicking if ODNodeCopySupportedRecordTypes is unavailable at run time.
func TryODNodeCopySupportedRecordTypes(node ODNodeRef, err *corefoundation.CFErrorRef) (corefoundation.CFArrayRef, error) {
	if _oDNodeCopySupportedRecordTypes == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("ODNodeCopySupportedRecordTypes", "10.6", _oDNodeCopySupportedRecordTypesErr)
	}
	return _oDNodeCopySupportedRecordTypes(node, err), nil
}

// ODNodeCopySupportedRecordTypes returns an array of the record types supported by a given node.
//
// It panics if ODNodeCopySupportedRecordTypes is unavailable at run time;
// use [TryODNodeCopySupportedRecordTypes] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCopySupportedRecordTypes(_:_:)
func ODNodeCopySupportedRecordTypes(node ODNodeRef, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef {
	result, callErr := TryODNodeCopySupportedRecordTypes(node, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCopyUnreachableSubnodeNames func(node ODNodeRef, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef
var _oDNodeCopyUnreachableSubnodeNamesErr error

// TryODNodeCopyUnreachableSubnodeNames is like [ODNodeCopyUnreachableSubnodeNames] but returns an error
// instead of panicking if ODNodeCopyUnreachableSubnodeNames is unavailable at run time.
func TryODNodeCopyUnreachableSubnodeNames(node ODNodeRef, err *corefoundation.CFErrorRef) (corefoundation.CFArrayRef, error) {
	if _oDNodeCopyUnreachableSubnodeNames == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("ODNodeCopyUnreachableSubnodeNames", "10.6", _oDNodeCopyUnreachableSubnodeNamesErr)
	}
	return _oDNodeCopyUnreachableSubnodeNames(node, err), nil
}

// ODNodeCopyUnreachableSubnodeNames returns an array of the subnodes of a given node that are currently unreachable.
//
// It panics if ODNodeCopyUnreachableSubnodeNames is unavailable at run time;
// use [TryODNodeCopyUnreachableSubnodeNames] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCopyUnreachableSubnodeNames(_:_:)
func ODNodeCopyUnreachableSubnodeNames(node ODNodeRef, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef {
	result, callErr := TryODNodeCopyUnreachableSubnodeNames(node, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCreateCopy func(allocator corefoundation.CFAllocatorRef, node ODNodeRef, err *corefoundation.CFErrorRef) ODNodeRef
var _oDNodeCreateCopyErr error

// TryODNodeCreateCopy is like [ODNodeCreateCopy] but returns an error
// instead of panicking if ODNodeCreateCopy is unavailable at run time.
func TryODNodeCreateCopy(allocator corefoundation.CFAllocatorRef, node ODNodeRef, err *corefoundation.CFErrorRef) (ODNodeRef, error) {
	if _oDNodeCreateCopy == nil {
		return *new(ODNodeRef), symbolCallError("ODNodeCreateCopy", "10.6", _oDNodeCreateCopyErr)
	}
	return _oDNodeCreateCopy(allocator, node, err), nil
}

// ODNodeCreateCopy returns a copy of an existing node.
//
// It panics if ODNodeCreateCopy is unavailable at run time;
// use [TryODNodeCreateCopy] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCreateCopy(_:_:_:)
func ODNodeCreateCopy(allocator corefoundation.CFAllocatorRef, node ODNodeRef, err *corefoundation.CFErrorRef) ODNodeRef {
	result, callErr := TryODNodeCreateCopy(allocator, node, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCreateRecord func(node ODNodeRef, recordType unsafe.Pointer, recordName corefoundation.CFStringRef, attributeDict corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) ODRecordRef
var _oDNodeCreateRecordErr error

// TryODNodeCreateRecord is like [ODNodeCreateRecord] but returns an error
// instead of panicking if ODNodeCreateRecord is unavailable at run time.
func TryODNodeCreateRecord(node ODNodeRef, recordType unsafe.Pointer, recordName corefoundation.CFStringRef, attributeDict corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) (ODRecordRef, error) {
	if _oDNodeCreateRecord == nil {
		return *new(ODRecordRef), symbolCallError("ODNodeCreateRecord", "10.6", _oDNodeCreateRecordErr)
	}
	return _oDNodeCreateRecord(node, recordType, recordName, attributeDict, err), nil
}

// ODNodeCreateRecord creates a record in a specified node with specified properties.
//
// It panics if ODNodeCreateRecord is unavailable at run time;
// use [TryODNodeCreateRecord] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCreateRecord(_:_:_:_:_:)
func ODNodeCreateRecord(node ODNodeRef, recordType unsafe.Pointer, recordName corefoundation.CFStringRef, attributeDict corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) ODRecordRef {
	result, callErr := TryODNodeCreateRecord(node, recordType, recordName, attributeDict, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCreateWithName func(allocator corefoundation.CFAllocatorRef, session ODSessionRef, nodeName corefoundation.CFStringRef, err *corefoundation.CFErrorRef) ODNodeRef
var _oDNodeCreateWithNameErr error

// TryODNodeCreateWithName is like [ODNodeCreateWithName] but returns an error
// instead of panicking if ODNodeCreateWithName is unavailable at run time.
func TryODNodeCreateWithName(allocator corefoundation.CFAllocatorRef, session ODSessionRef, nodeName corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (ODNodeRef, error) {
	if _oDNodeCreateWithName == nil {
		return *new(ODNodeRef), symbolCallError("ODNodeCreateWithName", "10.6", _oDNodeCreateWithNameErr)
	}
	return _oDNodeCreateWithName(allocator, session, nodeName, err), nil
}

// ODNodeCreateWithName returns a new node created with a specified name.
//
// It panics if ODNodeCreateWithName is unavailable at run time;
// use [TryODNodeCreateWithName] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCreateWithName(_:_:_:_:)
func ODNodeCreateWithName(allocator corefoundation.CFAllocatorRef, session ODSessionRef, nodeName corefoundation.CFStringRef, err *corefoundation.CFErrorRef) ODNodeRef {
	result, callErr := TryODNodeCreateWithName(allocator, session, nodeName, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCreateWithNodeType func(allocator corefoundation.CFAllocatorRef, session ODSessionRef, nodeType ODNodeType, err *corefoundation.CFErrorRef) ODNodeRef
var _oDNodeCreateWithNodeTypeErr error

// TryODNodeCreateWithNodeType is like [ODNodeCreateWithNodeType] but returns an error
// instead of panicking if ODNodeCreateWithNodeType is unavailable at run time.
func TryODNodeCreateWithNodeType(allocator corefoundation.CFAllocatorRef, session ODSessionRef, nodeType ODNodeType, err *corefoundation.CFErrorRef) (ODNodeRef, error) {
	if _oDNodeCreateWithNodeType == nil {
		return *new(ODNodeRef), symbolCallError("ODNodeCreateWithNodeType", "10.6", _oDNodeCreateWithNodeTypeErr)
	}
	return _oDNodeCreateWithNodeType(allocator, session, nodeType, err), nil
}

// ODNodeCreateWithNodeType returns a new node created with a specified type.
//
// It panics if ODNodeCreateWithNodeType is unavailable at run time;
// use [TryODNodeCreateWithNodeType] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCreateWithNodeType(_:_:_:_:)
func ODNodeCreateWithNodeType(allocator corefoundation.CFAllocatorRef, session ODSessionRef, nodeType ODNodeType, err *corefoundation.CFErrorRef) ODNodeRef {
	result, callErr := TryODNodeCreateWithNodeType(allocator, session, nodeType, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeCustomCall func(node ODNodeRef, customCode int, data corefoundation.CFDataRef, err *corefoundation.CFErrorRef) corefoundation.CFDataRef
var _oDNodeCustomCallErr error

// TryODNodeCustomCall is like [ODNodeCustomCall] but returns an error
// instead of panicking if ODNodeCustomCall is unavailable at run time.
func TryODNodeCustomCall(node ODNodeRef, customCode int, data corefoundation.CFDataRef, err *corefoundation.CFErrorRef) (corefoundation.CFDataRef, error) {
	if _oDNodeCustomCall == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("ODNodeCustomCall", "10.6", _oDNodeCustomCallErr)
	}
	return _oDNodeCustomCall(node, customCode, data, err), nil
}

// ODNodeCustomCall returns the result of a custom call to a node.
//
// It panics if ODNodeCustomCall is unavailable at run time;
// use [TryODNodeCustomCall] to get an error instead.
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
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeCustomFunction(_:_:_:_:)
func ODNodeCustomFunction(node ODNodeRef, function corefoundation.CFStringRef, payload corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) corefoundation.CFTypeRef {
	result, callErr := TryODNodeCustomFunction(node, function, payload, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeGetName func(node ODNodeRef) corefoundation.CFStringRef
var _oDNodeGetNameErr error

// TryODNodeGetName is like [ODNodeGetName] but returns an error
// instead of panicking if ODNodeGetName is unavailable at run time.
func TryODNodeGetName(node ODNodeRef) (corefoundation.CFStringRef, error) {
	if _oDNodeGetName == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("ODNodeGetName", "10.6", _oDNodeGetNameErr)
	}
	return _oDNodeGetName(node), nil
}

// ODNodeGetName returns the name of a node.
//
// It panics if ODNodeGetName is unavailable at run time;
// use [TryODNodeGetName] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeGetName(_:)
func ODNodeGetName(node ODNodeRef) corefoundation.CFStringRef {
	result, callErr := TryODNodeGetName(node)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeGetTypeID func() uint
var _oDNodeGetTypeIDErr error

// TryODNodeGetTypeID is like [ODNodeGetTypeID] but returns an error
// instead of panicking if ODNodeGetTypeID is unavailable at run time.
func TryODNodeGetTypeID() (uint, error) {
	if _oDNodeGetTypeID == nil {
		return 0, symbolCallError("ODNodeGetTypeID", "10.6", _oDNodeGetTypeIDErr)
	}
	return _oDNodeGetTypeID(), nil
}

// ODNodeGetTypeID returns the type ID for an Open Directory node.
//
// It panics if ODNodeGetTypeID is unavailable at run time;
// use [TryODNodeGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeGetTypeID()
func ODNodeGetTypeID() uint {
	result, callErr := TryODNodeGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodePasswordContentCheck func(node ODNodeRef, password corefoundation.CFStringRef, recordName corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool
var _oDNodePasswordContentCheckErr error

// TryODNodePasswordContentCheck is like [ODNodePasswordContentCheck] but returns an error
// instead of panicking if ODNodePasswordContentCheck is unavailable at run time.
func TryODNodePasswordContentCheck(node ODNodeRef, password corefoundation.CFStringRef, recordName corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDNodePasswordContentCheck == nil {
		return false, symbolCallError("ODNodePasswordContentCheck", "10.10", _oDNodePasswordContentCheckErr)
	}
	return _oDNodePasswordContentCheck(node, password, recordName, err), nil
}

// ODNodePasswordContentCheck.
//
// It panics if ODNodePasswordContentCheck is unavailable at run time;
// use [TryODNodePasswordContentCheck] to get an error instead.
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

var _oDNodeSetAccountPolicies func(node ODNodeRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) bool
var _oDNodeSetAccountPoliciesErr error

// TryODNodeSetAccountPolicies is like [ODNodeSetAccountPolicies] but returns an error
// instead of panicking if ODNodeSetAccountPolicies is unavailable at run time.
func TryODNodeSetAccountPolicies(node ODNodeRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDNodeSetAccountPolicies == nil {
		return false, symbolCallError("ODNodeSetAccountPolicies", "10.10", _oDNodeSetAccountPoliciesErr)
	}
	return _oDNodeSetAccountPolicies(node, policies, err), nil
}

// ODNodeSetAccountPolicies.
//
// It panics if ODNodeSetAccountPolicies is unavailable at run time;
// use [TryODNodeSetAccountPolicies] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeSetAccountPolicies(_:_:_:)
func ODNodeSetAccountPolicies(node ODNodeRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODNodeSetAccountPolicies(node, policies, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeSetCredentials func(node ODNodeRef, recordType unsafe.Pointer, recordName corefoundation.CFStringRef, password corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool
var _oDNodeSetCredentialsErr error

// TryODNodeSetCredentials is like [ODNodeSetCredentials] but returns an error
// instead of panicking if ODNodeSetCredentials is unavailable at run time.
func TryODNodeSetCredentials(node ODNodeRef, recordType unsafe.Pointer, recordName corefoundation.CFStringRef, password corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDNodeSetCredentials == nil {
		return false, symbolCallError("ODNodeSetCredentials", "10.6", _oDNodeSetCredentialsErr)
	}
	return _oDNodeSetCredentials(node, recordType, recordName, password, err), nil
}

// ODNodeSetCredentials sets credentials for interacting with a node.
//
// It panics if ODNodeSetCredentials is unavailable at run time;
// use [TryODNodeSetCredentials] to get an error instead.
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
// See: https://developer.apple.com/documentation/OpenDirectory/ODNodeSetCredentialsExtended(_:_:_:_:_:_:_:)
func ODNodeSetCredentialsExtended(node ODNodeRef, recordType unsafe.Pointer, authType ODAuthenticationType, authItems corefoundation.CFArrayRef, outAuthItems *corefoundation.CFArrayRef, outContext *ODContextRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODNodeSetCredentialsExtended(node, recordType, authType, authItems, outAuthItems, outContext, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDNodeSetCredentialsUsingKerberosCache func(node ODNodeRef, cacheName corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool
var _oDNodeSetCredentialsUsingKerberosCacheErr error

// TryODNodeSetCredentialsUsingKerberosCache is like [ODNodeSetCredentialsUsingKerberosCache] but returns an error
// instead of panicking if ODNodeSetCredentialsUsingKerberosCache is unavailable at run time.
func TryODNodeSetCredentialsUsingKerberosCache(node ODNodeRef, cacheName corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDNodeSetCredentialsUsingKerberosCache == nil {
		return false, symbolCallError("ODNodeSetCredentialsUsingKerberosCache", "10.6", _oDNodeSetCredentialsUsingKerberosCacheErr)
	}
	return _oDNodeSetCredentialsUsingKerberosCache(node, cacheName, err), nil
}

// ODNodeSetCredentialsUsingKerberosCache sets credentials for interacting with a node with the Kerberos cache.
//
// It panics if ODNodeSetCredentialsUsingKerberosCache is unavailable at run time;
// use [TryODNodeSetCredentialsUsingKerberosCache] to get an error instead.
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

var _oDNodeSetPolicies func(node ODNodeRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) bool
var _oDNodeSetPoliciesErr error

// TryODNodeSetPolicies is like [ODNodeSetPolicies] but returns an error
// instead of panicking if ODNodeSetPolicies is unavailable at run time.
func TryODNodeSetPolicies(node ODNodeRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDNodeSetPolicies == nil {
		return false, symbolCallError("ODNodeSetPolicies", "10.9", _oDNodeSetPoliciesErr)
	}
	return _oDNodeSetPolicies(node, policies, err), nil
}

// ODNodeSetPolicies.
//
// It panics if ODNodeSetPolicies is unavailable at run time;
// use [TryODNodeSetPolicies] to get an error instead.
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

var _oDQueryCopyResults func(query ODQueryRef, allowPartialResults bool, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef
var _oDQueryCopyResultsErr error

// TryODQueryCopyResults is like [ODQueryCopyResults] but returns an error
// instead of panicking if ODQueryCopyResults is unavailable at run time.
func TryODQueryCopyResults(query ODQueryRef, allowPartialResults bool, err *corefoundation.CFErrorRef) (corefoundation.CFArrayRef, error) {
	if _oDQueryCopyResults == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("ODQueryCopyResults", "10.6", _oDQueryCopyResultsErr)
	}
	return _oDQueryCopyResults(query, allowPartialResults, err), nil
}

// ODQueryCopyResults returns results from a query synchronously.
//
// It panics if ODQueryCopyResults is unavailable at run time;
// use [TryODQueryCopyResults] to get an error instead.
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
// See: https://developer.apple.com/documentation/OpenDirectory/ODQueryCreateWithNodeType(_:_:_:_:_:_:_:_:_:)
func ODQueryCreateWithNodeType(allocator corefoundation.CFAllocatorRef, nodeType ODNodeType, recordTypeOrList corefoundation.CFTypeRef, attribute unsafe.Pointer, matchType ODMatchType, queryValueOrList corefoundation.CFTypeRef, returnAttributeOrList corefoundation.CFTypeRef, maxResults int, err *corefoundation.CFErrorRef) ODQueryRef {
	result, callErr := TryODQueryCreateWithNodeType(allocator, nodeType, recordTypeOrList, attribute, matchType, queryValueOrList, returnAttributeOrList, maxResults, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDQueryGetTypeID func() uint
var _oDQueryGetTypeIDErr error

// TryODQueryGetTypeID is like [ODQueryGetTypeID] but returns an error
// instead of panicking if ODQueryGetTypeID is unavailable at run time.
func TryODQueryGetTypeID() (uint, error) {
	if _oDQueryGetTypeID == nil {
		return 0, symbolCallError("ODQueryGetTypeID", "10.6", _oDQueryGetTypeIDErr)
	}
	return _oDQueryGetTypeID(), nil
}

// ODQueryGetTypeID returns the type ID for an Open Directory query.
//
// It panics if ODQueryGetTypeID is unavailable at run time;
// use [TryODQueryGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODQueryGetTypeID()
func ODQueryGetTypeID() uint {
	result, callErr := TryODQueryGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDQueryScheduleWithRunLoop func(query ODQueryRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef)
var _oDQueryScheduleWithRunLoopErr error

// TryODQueryScheduleWithRunLoop is like [ODQueryScheduleWithRunLoop] but returns an error
// instead of panicking if ODQueryScheduleWithRunLoop is unavailable at run time.
func TryODQueryScheduleWithRunLoop(query ODQueryRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) error {
	if _oDQueryScheduleWithRunLoop == nil {
		return symbolCallError("ODQueryScheduleWithRunLoop", "10.6", _oDQueryScheduleWithRunLoopErr)
	}
	_oDQueryScheduleWithRunLoop(query, runLoop, runLoopMode)
	return nil
}

// ODQueryScheduleWithRunLoop retrieves results from a query asynchronously by scheduling the query in a run loop.
//
// It panics if ODQueryScheduleWithRunLoop is unavailable at run time;
// use [TryODQueryScheduleWithRunLoop] to get an error instead.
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
// See: https://developer.apple.com/documentation/OpenDirectory/ODQuerySetDispatchQueue(_:_:)
func ODQuerySetDispatchQueue(query ODQueryRef, queue dispatch.Queue) {
	if callErr := TryODQuerySetDispatchQueue(query, queue); callErr != nil {
		panic(callErr)
	}
}

var _oDQuerySynchronize func(query ODQueryRef)
var _oDQuerySynchronizeErr error

// TryODQuerySynchronize is like [ODQuerySynchronize] but returns an error
// instead of panicking if ODQuerySynchronize is unavailable at run time.
func TryODQuerySynchronize(query ODQueryRef) error {
	if _oDQuerySynchronize == nil {
		return symbolCallError("ODQuerySynchronize", "10.6", _oDQuerySynchronizeErr)
	}
	_oDQuerySynchronize(query)
	return nil
}

// ODQuerySynchronize restarts a query, disposing of any results it has obtained.
//
// It panics if ODQuerySynchronize is unavailable at run time;
// use [TryODQuerySynchronize] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODQuerySynchronize(_:)
func ODQuerySynchronize(query ODQueryRef) {
	if callErr := TryODQuerySynchronize(query); callErr != nil {
		panic(callErr)
	}
}

var _oDQueryUnscheduleFromRunLoop func(query ODQueryRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef)
var _oDQueryUnscheduleFromRunLoopErr error

// TryODQueryUnscheduleFromRunLoop is like [ODQueryUnscheduleFromRunLoop] but returns an error
// instead of panicking if ODQueryUnscheduleFromRunLoop is unavailable at run time.
func TryODQueryUnscheduleFromRunLoop(query ODQueryRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) error {
	if _oDQueryUnscheduleFromRunLoop == nil {
		return symbolCallError("ODQueryUnscheduleFromRunLoop", "10.6", _oDQueryUnscheduleFromRunLoopErr)
	}
	_oDQueryUnscheduleFromRunLoop(query, runLoop, runLoopMode)
	return nil
}

// ODQueryUnscheduleFromRunLoop removes a query from a specified run loop.
//
// It panics if ODQueryUnscheduleFromRunLoop is unavailable at run time;
// use [TryODQueryUnscheduleFromRunLoop] to get an error instead.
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
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordAddAccountPolicy(_:_:_:_:)
func ODRecordAddAccountPolicy(record ODRecordRef, policy corefoundation.CFDictionaryRef, category ODPolicyCategoryType, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordAddAccountPolicy(record, policy, category, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordAddMember func(group ODRecordRef, member ODRecordRef, err *corefoundation.CFErrorRef) bool
var _oDRecordAddMemberErr error

// TryODRecordAddMember is like [ODRecordAddMember] but returns an error
// instead of panicking if ODRecordAddMember is unavailable at run time.
func TryODRecordAddMember(group ODRecordRef, member ODRecordRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordAddMember == nil {
		return false, symbolCallError("ODRecordAddMember", "10.6", _oDRecordAddMemberErr)
	}
	return _oDRecordAddMember(group, member, err), nil
}

// ODRecordAddMember adds a record as a member of a group record.
//
// It panics if ODRecordAddMember is unavailable at run time;
// use [TryODRecordAddMember] to get an error instead.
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
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordAddValue(_:_:_:_:)
func ODRecordAddValue(record ODRecordRef, attribute unsafe.Pointer, value corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordAddValue(record, attribute, value, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordAuthenticationAllowed func(record ODRecordRef, err *corefoundation.CFErrorRef) bool
var _oDRecordAuthenticationAllowedErr error

// TryODRecordAuthenticationAllowed is like [ODRecordAuthenticationAllowed] but returns an error
// instead of panicking if ODRecordAuthenticationAllowed is unavailable at run time.
func TryODRecordAuthenticationAllowed(record ODRecordRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordAuthenticationAllowed == nil {
		return false, symbolCallError("ODRecordAuthenticationAllowed", "10.10", _oDRecordAuthenticationAllowedErr)
	}
	return _oDRecordAuthenticationAllowed(record, err), nil
}

// ODRecordAuthenticationAllowed.
//
// It panics if ODRecordAuthenticationAllowed is unavailable at run time;
// use [TryODRecordAuthenticationAllowed] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordAuthenticationAllowed(_:_:)
func ODRecordAuthenticationAllowed(record ODRecordRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordAuthenticationAllowed(record, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordChangePassword func(record ODRecordRef, oldPassword corefoundation.CFStringRef, newPassword corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool
var _oDRecordChangePasswordErr error

// TryODRecordChangePassword is like [ODRecordChangePassword] but returns an error
// instead of panicking if ODRecordChangePassword is unavailable at run time.
func TryODRecordChangePassword(record ODRecordRef, oldPassword corefoundation.CFStringRef, newPassword corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordChangePassword == nil {
		return false, symbolCallError("ODRecordChangePassword", "10.6", _oDRecordChangePasswordErr)
	}
	return _oDRecordChangePassword(record, oldPassword, newPassword, err), nil
}

// ODRecordChangePassword changes the password of a record.
//
// It panics if ODRecordChangePassword is unavailable at run time;
// use [TryODRecordChangePassword] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordChangePassword(_:_:_:_:)
func ODRecordChangePassword(record ODRecordRef, oldPassword corefoundation.CFStringRef, newPassword corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordChangePassword(record, oldPassword, newPassword, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordContainsMember func(group ODRecordRef, member ODRecordRef, err *corefoundation.CFErrorRef) bool
var _oDRecordContainsMemberErr error

// TryODRecordContainsMember is like [ODRecordContainsMember] but returns an error
// instead of panicking if ODRecordContainsMember is unavailable at run time.
func TryODRecordContainsMember(group ODRecordRef, member ODRecordRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordContainsMember == nil {
		return false, symbolCallError("ODRecordContainsMember", "10.6", _oDRecordContainsMemberErr)
	}
	return _oDRecordContainsMember(group, member, err), nil
}

// ODRecordContainsMember returns whether a group record contains a given record.
//
// It panics if ODRecordContainsMember is unavailable at run time;
// use [TryODRecordContainsMember] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordContainsMember(_:_:_:)
func ODRecordContainsMember(group ODRecordRef, member ODRecordRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordContainsMember(group, member, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordCopyAccountPolicies func(record ODRecordRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef
var _oDRecordCopyAccountPoliciesErr error

// TryODRecordCopyAccountPolicies is like [ODRecordCopyAccountPolicies] but returns an error
// instead of panicking if ODRecordCopyAccountPolicies is unavailable at run time.
func TryODRecordCopyAccountPolicies(record ODRecordRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDRecordCopyAccountPolicies == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODRecordCopyAccountPolicies", "10.10", _oDRecordCopyAccountPoliciesErr)
	}
	return _oDRecordCopyAccountPolicies(record, err), nil
}

// ODRecordCopyAccountPolicies.
//
// It panics if ODRecordCopyAccountPolicies is unavailable at run time;
// use [TryODRecordCopyAccountPolicies] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordCopyAccountPolicies(_:_:)
func ODRecordCopyAccountPolicies(record ODRecordRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryODRecordCopyAccountPolicies(record, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordCopyDetails func(record ODRecordRef, attributes corefoundation.CFArrayRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef
var _oDRecordCopyDetailsErr error

// TryODRecordCopyDetails is like [ODRecordCopyDetails] but returns an error
// instead of panicking if ODRecordCopyDetails is unavailable at run time.
func TryODRecordCopyDetails(record ODRecordRef, attributes corefoundation.CFArrayRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDRecordCopyDetails == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODRecordCopyDetails", "10.6", _oDRecordCopyDetailsErr)
	}
	return _oDRecordCopyDetails(record, attributes, err), nil
}

// ODRecordCopyDetails returns the values of a record’s attributes.
//
// It panics if ODRecordCopyDetails is unavailable at run time;
// use [TryODRecordCopyDetails] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordCopyDetails(_:_:_:)
func ODRecordCopyDetails(record ODRecordRef, attributes corefoundation.CFArrayRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryODRecordCopyDetails(record, attributes, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordCopyEffectivePolicies func(record ODRecordRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef
var _oDRecordCopyEffectivePoliciesErr error

// TryODRecordCopyEffectivePolicies is like [ODRecordCopyEffectivePolicies] but returns an error
// instead of panicking if ODRecordCopyEffectivePolicies is unavailable at run time.
func TryODRecordCopyEffectivePolicies(record ODRecordRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDRecordCopyEffectivePolicies == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODRecordCopyEffectivePolicies", "10.9", _oDRecordCopyEffectivePoliciesErr)
	}
	return _oDRecordCopyEffectivePolicies(record, err), nil
}

// ODRecordCopyEffectivePolicies.
//
// It panics if ODRecordCopyEffectivePolicies is unavailable at run time;
// use [TryODRecordCopyEffectivePolicies] to get an error instead.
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

var _oDRecordCopyPasswordPolicy func(allocator corefoundation.CFAllocatorRef, record ODRecordRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef
var _oDRecordCopyPasswordPolicyErr error

// TryODRecordCopyPasswordPolicy is like [ODRecordCopyPasswordPolicy] but returns an error
// instead of panicking if ODRecordCopyPasswordPolicy is unavailable at run time.
func TryODRecordCopyPasswordPolicy(allocator corefoundation.CFAllocatorRef, record ODRecordRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDRecordCopyPasswordPolicy == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODRecordCopyPasswordPolicy", "10.6", _oDRecordCopyPasswordPolicyErr)
	}
	return _oDRecordCopyPasswordPolicy(allocator, record, err), nil
}

// ODRecordCopyPasswordPolicy returns the password policies of a record.
//
// It panics if ODRecordCopyPasswordPolicy is unavailable at run time;
// use [TryODRecordCopyPasswordPolicy] to get an error instead.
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

var _oDRecordCopyPolicies func(record ODRecordRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef
var _oDRecordCopyPoliciesErr error

// TryODRecordCopyPolicies is like [ODRecordCopyPolicies] but returns an error
// instead of panicking if ODRecordCopyPolicies is unavailable at run time.
func TryODRecordCopyPolicies(record ODRecordRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDRecordCopyPolicies == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODRecordCopyPolicies", "10.9", _oDRecordCopyPoliciesErr)
	}
	return _oDRecordCopyPolicies(record, err), nil
}

// ODRecordCopyPolicies.
//
// It panics if ODRecordCopyPolicies is unavailable at run time;
// use [TryODRecordCopyPolicies] to get an error instead.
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

var _oDRecordCopySupportedPolicies func(record ODRecordRef, err *corefoundation.CFErrorRef) corefoundation.CFDictionaryRef
var _oDRecordCopySupportedPoliciesErr error

// TryODRecordCopySupportedPolicies is like [ODRecordCopySupportedPolicies] but returns an error
// instead of panicking if ODRecordCopySupportedPolicies is unavailable at run time.
func TryODRecordCopySupportedPolicies(record ODRecordRef, err *corefoundation.CFErrorRef) (corefoundation.CFDictionaryRef, error) {
	if _oDRecordCopySupportedPolicies == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ODRecordCopySupportedPolicies", "10.9", _oDRecordCopySupportedPoliciesErr)
	}
	return _oDRecordCopySupportedPolicies(record, err), nil
}

// ODRecordCopySupportedPolicies.
//
// It panics if ODRecordCopySupportedPolicies is unavailable at run time;
// use [TryODRecordCopySupportedPolicies] to get an error instead.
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

var _oDRecordCopyValues func(record ODRecordRef, attribute unsafe.Pointer, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef
var _oDRecordCopyValuesErr error

// TryODRecordCopyValues is like [ODRecordCopyValues] but returns an error
// instead of panicking if ODRecordCopyValues is unavailable at run time.
func TryODRecordCopyValues(record ODRecordRef, attribute unsafe.Pointer, err *corefoundation.CFErrorRef) (corefoundation.CFArrayRef, error) {
	if _oDRecordCopyValues == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("ODRecordCopyValues", "10.6", _oDRecordCopyValuesErr)
	}
	return _oDRecordCopyValues(record, attribute, err), nil
}

// ODRecordCopyValues returns the value of a single attribute of a record.
//
// It panics if ODRecordCopyValues is unavailable at run time;
// use [TryODRecordCopyValues] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordCopyValues(_:_:_:)
func ODRecordCopyValues(record ODRecordRef, attribute unsafe.Pointer, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef {
	result, callErr := TryODRecordCopyValues(record, attribute, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordDelete func(record ODRecordRef, err *corefoundation.CFErrorRef) bool
var _oDRecordDeleteErr error

// TryODRecordDelete is like [ODRecordDelete] but returns an error
// instead of panicking if ODRecordDelete is unavailable at run time.
func TryODRecordDelete(record ODRecordRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordDelete == nil {
		return false, symbolCallError("ODRecordDelete", "10.6", _oDRecordDeleteErr)
	}
	return _oDRecordDelete(record, err), nil
}

// ODRecordDelete deletes a record from a node and invalidates the record.
//
// It panics if ODRecordDelete is unavailable at run time;
// use [TryODRecordDelete] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordDelete(_:_:)
func ODRecordDelete(record ODRecordRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordDelete(record, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordGetRecordName func(record ODRecordRef) corefoundation.CFStringRef
var _oDRecordGetRecordNameErr error

// TryODRecordGetRecordName is like [ODRecordGetRecordName] but returns an error
// instead of panicking if ODRecordGetRecordName is unavailable at run time.
func TryODRecordGetRecordName(record ODRecordRef) (corefoundation.CFStringRef, error) {
	if _oDRecordGetRecordName == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("ODRecordGetRecordName", "10.6", _oDRecordGetRecordNameErr)
	}
	return _oDRecordGetRecordName(record), nil
}

// ODRecordGetRecordName returns the official name of a record.
//
// It panics if ODRecordGetRecordName is unavailable at run time;
// use [TryODRecordGetRecordName] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordGetRecordName(_:)
func ODRecordGetRecordName(record ODRecordRef) corefoundation.CFStringRef {
	result, callErr := TryODRecordGetRecordName(record)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordGetRecordType func(record ODRecordRef) corefoundation.CFStringRef
var _oDRecordGetRecordTypeErr error

// TryODRecordGetRecordType is like [ODRecordGetRecordType] but returns an error
// instead of panicking if ODRecordGetRecordType is unavailable at run time.
func TryODRecordGetRecordType(record ODRecordRef) (corefoundation.CFStringRef, error) {
	if _oDRecordGetRecordType == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("ODRecordGetRecordType", "10.6", _oDRecordGetRecordTypeErr)
	}
	return _oDRecordGetRecordType(record), nil
}

// ODRecordGetRecordType returns the type of a record.
//
// It panics if ODRecordGetRecordType is unavailable at run time;
// use [TryODRecordGetRecordType] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordGetRecordType(_:)
func ODRecordGetRecordType(record ODRecordRef) corefoundation.CFStringRef {
	result, callErr := TryODRecordGetRecordType(record)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordGetTypeID func() uint
var _oDRecordGetTypeIDErr error

// TryODRecordGetTypeID is like [ODRecordGetTypeID] but returns an error
// instead of panicking if ODRecordGetTypeID is unavailable at run time.
func TryODRecordGetTypeID() (uint, error) {
	if _oDRecordGetTypeID == nil {
		return 0, symbolCallError("ODRecordGetTypeID", "10.6", _oDRecordGetTypeIDErr)
	}
	return _oDRecordGetTypeID(), nil
}

// ODRecordGetTypeID returns the type ID for a record.
//
// It panics if ODRecordGetTypeID is unavailable at run time;
// use [TryODRecordGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordGetTypeID()
func ODRecordGetTypeID() uint {
	result, callErr := TryODRecordGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordPasswordChangeAllowed func(record ODRecordRef, newPassword corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool
var _oDRecordPasswordChangeAllowedErr error

// TryODRecordPasswordChangeAllowed is like [ODRecordPasswordChangeAllowed] but returns an error
// instead of panicking if ODRecordPasswordChangeAllowed is unavailable at run time.
func TryODRecordPasswordChangeAllowed(record ODRecordRef, newPassword corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordPasswordChangeAllowed == nil {
		return false, symbolCallError("ODRecordPasswordChangeAllowed", "10.10", _oDRecordPasswordChangeAllowedErr)
	}
	return _oDRecordPasswordChangeAllowed(record, newPassword, err), nil
}

// ODRecordPasswordChangeAllowed.
//
// It panics if ODRecordPasswordChangeAllowed is unavailable at run time;
// use [TryODRecordPasswordChangeAllowed] to get an error instead.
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
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordRemoveAccountPolicy(_:_:_:_:)
func ODRecordRemoveAccountPolicy(record ODRecordRef, policy corefoundation.CFDictionaryRef, category ODPolicyCategoryType, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordRemoveAccountPolicy(record, policy, category, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordRemoveMember func(group ODRecordRef, member ODRecordRef, err *corefoundation.CFErrorRef) bool
var _oDRecordRemoveMemberErr error

// TryODRecordRemoveMember is like [ODRecordRemoveMember] but returns an error
// instead of panicking if ODRecordRemoveMember is unavailable at run time.
func TryODRecordRemoveMember(group ODRecordRef, member ODRecordRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordRemoveMember == nil {
		return false, symbolCallError("ODRecordRemoveMember", "10.6", _oDRecordRemoveMemberErr)
	}
	return _oDRecordRemoveMember(group, member, err), nil
}

// ODRecordRemoveMember removes a record as a member from a specified group record.
//
// It panics if ODRecordRemoveMember is unavailable at run time;
// use [TryODRecordRemoveMember] to get an error instead.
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
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordRemoveValue(_:_:_:_:)
func ODRecordRemoveValue(record ODRecordRef, attribute unsafe.Pointer, value corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordRemoveValue(record, attribute, value, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordSecondsUntilAuthenticationsExpire func(record ODRecordRef) int64
var _oDRecordSecondsUntilAuthenticationsExpireErr error

// TryODRecordSecondsUntilAuthenticationsExpire is like [ODRecordSecondsUntilAuthenticationsExpire] but returns an error
// instead of panicking if ODRecordSecondsUntilAuthenticationsExpire is unavailable at run time.
func TryODRecordSecondsUntilAuthenticationsExpire(record ODRecordRef) (int64, error) {
	if _oDRecordSecondsUntilAuthenticationsExpire == nil {
		return 0, symbolCallError("ODRecordSecondsUntilAuthenticationsExpire", "10.10", _oDRecordSecondsUntilAuthenticationsExpireErr)
	}
	return _oDRecordSecondsUntilAuthenticationsExpire(record), nil
}

// ODRecordSecondsUntilAuthenticationsExpire.
//
// It panics if ODRecordSecondsUntilAuthenticationsExpire is unavailable at run time;
// use [TryODRecordSecondsUntilAuthenticationsExpire] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordSecondsUntilAuthenticationsExpire(_:)
func ODRecordSecondsUntilAuthenticationsExpire(record ODRecordRef) int64 {
	result, callErr := TryODRecordSecondsUntilAuthenticationsExpire(record)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordSecondsUntilPasswordExpires func(record ODRecordRef) int64
var _oDRecordSecondsUntilPasswordExpiresErr error

// TryODRecordSecondsUntilPasswordExpires is like [ODRecordSecondsUntilPasswordExpires] but returns an error
// instead of panicking if ODRecordSecondsUntilPasswordExpires is unavailable at run time.
func TryODRecordSecondsUntilPasswordExpires(record ODRecordRef) (int64, error) {
	if _oDRecordSecondsUntilPasswordExpires == nil {
		return 0, symbolCallError("ODRecordSecondsUntilPasswordExpires", "10.10", _oDRecordSecondsUntilPasswordExpiresErr)
	}
	return _oDRecordSecondsUntilPasswordExpires(record), nil
}

// ODRecordSecondsUntilPasswordExpires.
//
// It panics if ODRecordSecondsUntilPasswordExpires is unavailable at run time;
// use [TryODRecordSecondsUntilPasswordExpires] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordSecondsUntilPasswordExpires(_:)
func ODRecordSecondsUntilPasswordExpires(record ODRecordRef) int64 {
	result, callErr := TryODRecordSecondsUntilPasswordExpires(record)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordSetAccountPolicies func(record ODRecordRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) bool
var _oDRecordSetAccountPoliciesErr error

// TryODRecordSetAccountPolicies is like [ODRecordSetAccountPolicies] but returns an error
// instead of panicking if ODRecordSetAccountPolicies is unavailable at run time.
func TryODRecordSetAccountPolicies(record ODRecordRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordSetAccountPolicies == nil {
		return false, symbolCallError("ODRecordSetAccountPolicies", "10.10", _oDRecordSetAccountPoliciesErr)
	}
	return _oDRecordSetAccountPolicies(record, policies, err), nil
}

// ODRecordSetAccountPolicies.
//
// It panics if ODRecordSetAccountPolicies is unavailable at run time;
// use [TryODRecordSetAccountPolicies] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordSetAccountPolicies(_:_:_:)
func ODRecordSetAccountPolicies(record ODRecordRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordSetAccountPolicies(record, policies, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordSetNodeCredentials func(record ODRecordRef, username corefoundation.CFStringRef, password corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool
var _oDRecordSetNodeCredentialsErr error

// TryODRecordSetNodeCredentials is like [ODRecordSetNodeCredentials] but returns an error
// instead of panicking if ODRecordSetNodeCredentials is unavailable at run time.
func TryODRecordSetNodeCredentials(record ODRecordRef, username corefoundation.CFStringRef, password corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordSetNodeCredentials == nil {
		return false, symbolCallError("ODRecordSetNodeCredentials", "10.6", _oDRecordSetNodeCredentialsErr)
	}
	return _oDRecordSetNodeCredentials(record, username, password, err), nil
}

// ODRecordSetNodeCredentials sets node authentication credentials for a given record.
//
// It panics if ODRecordSetNodeCredentials is unavailable at run time;
// use [TryODRecordSetNodeCredentials] to get an error instead.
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
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordSetNodeCredentialsExtended(_:_:_:_:_:_:_:)
func ODRecordSetNodeCredentialsExtended(record ODRecordRef, recordType unsafe.Pointer, authType ODAuthenticationType, authItems corefoundation.CFArrayRef, outAuthItems *corefoundation.CFArrayRef, outContext *ODContextRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordSetNodeCredentialsExtended(record, recordType, authType, authItems, outAuthItems, outContext, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordSetNodeCredentialsUsingKerberosCache func(record ODRecordRef, cacheName corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool
var _oDRecordSetNodeCredentialsUsingKerberosCacheErr error

// TryODRecordSetNodeCredentialsUsingKerberosCache is like [ODRecordSetNodeCredentialsUsingKerberosCache] but returns an error
// instead of panicking if ODRecordSetNodeCredentialsUsingKerberosCache is unavailable at run time.
func TryODRecordSetNodeCredentialsUsingKerberosCache(record ODRecordRef, cacheName corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordSetNodeCredentialsUsingKerberosCache == nil {
		return false, symbolCallError("ODRecordSetNodeCredentialsUsingKerberosCache", "10.6", _oDRecordSetNodeCredentialsUsingKerberosCacheErr)
	}
	return _oDRecordSetNodeCredentialsUsingKerberosCache(record, cacheName, err), nil
}

// ODRecordSetNodeCredentialsUsingKerberosCache sets credentials for interacting with a record’s node with the Kerberos cache.
//
// It panics if ODRecordSetNodeCredentialsUsingKerberosCache is unavailable at run time;
// use [TryODRecordSetNodeCredentialsUsingKerberosCache] to get an error instead.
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

var _oDRecordSetPolicies func(record ODRecordRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) bool
var _oDRecordSetPoliciesErr error

// TryODRecordSetPolicies is like [ODRecordSetPolicies] but returns an error
// instead of panicking if ODRecordSetPolicies is unavailable at run time.
func TryODRecordSetPolicies(record ODRecordRef, policies corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordSetPolicies == nil {
		return false, symbolCallError("ODRecordSetPolicies", "10.9", _oDRecordSetPoliciesErr)
	}
	return _oDRecordSetPolicies(record, policies, err), nil
}

// ODRecordSetPolicies.
//
// It panics if ODRecordSetPolicies is unavailable at run time;
// use [TryODRecordSetPolicies] to get an error instead.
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
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordSetValue(_:_:_:_:)
func ODRecordSetValue(record ODRecordRef, attribute unsafe.Pointer, valueOrValues corefoundation.CFTypeRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordSetValue(record, attribute, valueOrValues, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordSynchronize func(record ODRecordRef, err *corefoundation.CFErrorRef) bool
var _oDRecordSynchronizeErr error

// TryODRecordSynchronize is like [ODRecordSynchronize] but returns an error
// instead of panicking if ODRecordSynchronize is unavailable at run time.
func TryODRecordSynchronize(record ODRecordRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordSynchronize == nil {
		return false, symbolCallError("ODRecordSynchronize", "10.6", _oDRecordSynchronizeErr)
	}
	return _oDRecordSynchronize(record, err), nil
}

// ODRecordSynchronize synchronizes a record with the directory to get current data and commit changes.
//
// It panics if ODRecordSynchronize is unavailable at run time;
// use [TryODRecordSynchronize] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordSynchronize(_:_:)
func ODRecordSynchronize(record ODRecordRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordSynchronize(record, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordVerifyPassword func(record ODRecordRef, password corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool
var _oDRecordVerifyPasswordErr error

// TryODRecordVerifyPassword is like [ODRecordVerifyPassword] but returns an error
// instead of panicking if ODRecordVerifyPassword is unavailable at run time.
func TryODRecordVerifyPassword(record ODRecordRef, password corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _oDRecordVerifyPassword == nil {
		return false, symbolCallError("ODRecordVerifyPassword", "10.6", _oDRecordVerifyPasswordErr)
	}
	return _oDRecordVerifyPassword(record, password, err), nil
}

// ODRecordVerifyPassword verifies a given password for a record.
//
// It panics if ODRecordVerifyPassword is unavailable at run time;
// use [TryODRecordVerifyPassword] to get an error instead.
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
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordVerifyPasswordExtended(_:_:_:_:_:_:)
func ODRecordVerifyPasswordExtended(record ODRecordRef, authType ODAuthenticationType, authItems corefoundation.CFArrayRef, outAuthItems *corefoundation.CFArrayRef, outContext *ODContextRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryODRecordVerifyPasswordExtended(record, authType, authItems, outAuthItems, outContext, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordWillAuthenticationsExpire func(record ODRecordRef, willExpireIn uint64) bool
var _oDRecordWillAuthenticationsExpireErr error

// TryODRecordWillAuthenticationsExpire is like [ODRecordWillAuthenticationsExpire] but returns an error
// instead of panicking if ODRecordWillAuthenticationsExpire is unavailable at run time.
func TryODRecordWillAuthenticationsExpire(record ODRecordRef, willExpireIn uint64) (bool, error) {
	if _oDRecordWillAuthenticationsExpire == nil {
		return false, symbolCallError("ODRecordWillAuthenticationsExpire", "10.10", _oDRecordWillAuthenticationsExpireErr)
	}
	return _oDRecordWillAuthenticationsExpire(record, willExpireIn), nil
}

// ODRecordWillAuthenticationsExpire.
//
// It panics if ODRecordWillAuthenticationsExpire is unavailable at run time;
// use [TryODRecordWillAuthenticationsExpire] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordWillAuthenticationsExpire(_:_:)
func ODRecordWillAuthenticationsExpire(record ODRecordRef, willExpireIn uint64) bool {
	result, callErr := TryODRecordWillAuthenticationsExpire(record, willExpireIn)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDRecordWillPasswordExpire func(record ODRecordRef, willExpireIn uint64) bool
var _oDRecordWillPasswordExpireErr error

// TryODRecordWillPasswordExpire is like [ODRecordWillPasswordExpire] but returns an error
// instead of panicking if ODRecordWillPasswordExpire is unavailable at run time.
func TryODRecordWillPasswordExpire(record ODRecordRef, willExpireIn uint64) (bool, error) {
	if _oDRecordWillPasswordExpire == nil {
		return false, symbolCallError("ODRecordWillPasswordExpire", "10.10", _oDRecordWillPasswordExpireErr)
	}
	return _oDRecordWillPasswordExpire(record, willExpireIn), nil
}

// ODRecordWillPasswordExpire.
//
// It panics if ODRecordWillPasswordExpire is unavailable at run time;
// use [TryODRecordWillPasswordExpire] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODRecordWillPasswordExpire(_:_:)
func ODRecordWillPasswordExpire(record ODRecordRef, willExpireIn uint64) bool {
	result, callErr := TryODRecordWillPasswordExpire(record, willExpireIn)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDSessionCopyNodeNames func(allocator corefoundation.CFAllocatorRef, session ODSessionRef, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef
var _oDSessionCopyNodeNamesErr error

// TryODSessionCopyNodeNames is like [ODSessionCopyNodeNames] but returns an error
// instead of panicking if ODSessionCopyNodeNames is unavailable at run time.
func TryODSessionCopyNodeNames(allocator corefoundation.CFAllocatorRef, session ODSessionRef, err *corefoundation.CFErrorRef) (corefoundation.CFArrayRef, error) {
	if _oDSessionCopyNodeNames == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("ODSessionCopyNodeNames", "10.6", _oDSessionCopyNodeNamesErr)
	}
	return _oDSessionCopyNodeNames(allocator, session, err), nil
}

// ODSessionCopyNodeNames returns the names of nodes registered in a given session.
//
// It panics if ODSessionCopyNodeNames is unavailable at run time;
// use [TryODSessionCopyNodeNames] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODSessionCopyNodeNames(_:_:_:)
func ODSessionCopyNodeNames(allocator corefoundation.CFAllocatorRef, session ODSessionRef, err *corefoundation.CFErrorRef) corefoundation.CFArrayRef {
	result, callErr := TryODSessionCopyNodeNames(allocator, session, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDSessionCreate func(allocator corefoundation.CFAllocatorRef, options corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) ODSessionRef
var _oDSessionCreateErr error

// TryODSessionCreate is like [ODSessionCreate] but returns an error
// instead of panicking if ODSessionCreate is unavailable at run time.
func TryODSessionCreate(allocator corefoundation.CFAllocatorRef, options corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) (ODSessionRef, error) {
	if _oDSessionCreate == nil {
		return *new(ODSessionRef), symbolCallError("ODSessionCreate", "10.6", _oDSessionCreateErr)
	}
	return _oDSessionCreate(allocator, options, err), nil
}

// ODSessionCreate creates a session to be passed to node functions.
//
// It panics if ODSessionCreate is unavailable at run time;
// use [TryODSessionCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/OpenDirectory/ODSessionCreate(_:_:_:)
func ODSessionCreate(allocator corefoundation.CFAllocatorRef, options corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) ODSessionRef {
	result, callErr := TryODSessionCreate(allocator, options, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oDSessionGetTypeID func() uint
var _oDSessionGetTypeIDErr error

// TryODSessionGetTypeID is like [ODSessionGetTypeID] but returns an error
// instead of panicking if ODSessionGetTypeID is unavailable at run time.
func TryODSessionGetTypeID() (uint, error) {
	if _oDSessionGetTypeID == nil {
		return 0, symbolCallError("ODSessionGetTypeID", "10.6", _oDSessionGetTypeIDErr)
	}
	return _oDSessionGetTypeID(), nil
}

// ODSessionGetTypeID returns the type ID for a session.
//
// It panics if ODSessionGetTypeID is unavailable at run time;
// use [TryODSessionGetTypeID] to get an error instead.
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
	registerFunc(&_oDContextGetTypeID, &_oDContextGetTypeIDErr, frameworkHandle, "ODContextGetTypeID", "")
	registerFunc(&_oDNodeAddAccountPolicy, &_oDNodeAddAccountPolicyErr, frameworkHandle, "ODNodeAddAccountPolicy", "10.10")
	registerFunc(&_oDNodeCopyAccountPolicies, &_oDNodeCopyAccountPoliciesErr, frameworkHandle, "ODNodeCopyAccountPolicies", "10.10")
	registerFunc(&_oDNodeCopyDetails, &_oDNodeCopyDetailsErr, frameworkHandle, "ODNodeCopyDetails", "10.6")
	registerFunc(&_oDNodeCopyPolicies, &_oDNodeCopyPoliciesErr, frameworkHandle, "ODNodeCopyPolicies", "10.9")
	registerFunc(&_oDNodeCopyRecord, &_oDNodeCopyRecordErr, frameworkHandle, "ODNodeCopyRecord", "10.6")
	registerFunc(&_oDNodeCopySubnodeNames, &_oDNodeCopySubnodeNamesErr, frameworkHandle, "ODNodeCopySubnodeNames", "10.6")
	registerFunc(&_oDNodeCopySupportedAttributes, &_oDNodeCopySupportedAttributesErr, frameworkHandle, "ODNodeCopySupportedAttributes", "10.6")
	registerFunc(&_oDNodeCopySupportedPolicies, &_oDNodeCopySupportedPoliciesErr, frameworkHandle, "ODNodeCopySupportedPolicies", "10.9")
	registerFunc(&_oDNodeCopySupportedRecordTypes, &_oDNodeCopySupportedRecordTypesErr, frameworkHandle, "ODNodeCopySupportedRecordTypes", "10.6")
	registerFunc(&_oDNodeCopyUnreachableSubnodeNames, &_oDNodeCopyUnreachableSubnodeNamesErr, frameworkHandle, "ODNodeCopyUnreachableSubnodeNames", "10.6")
	registerFunc(&_oDNodeCreateCopy, &_oDNodeCreateCopyErr, frameworkHandle, "ODNodeCreateCopy", "10.6")
	registerFunc(&_oDNodeCreateRecord, &_oDNodeCreateRecordErr, frameworkHandle, "ODNodeCreateRecord", "10.6")
	registerFunc(&_oDNodeCreateWithName, &_oDNodeCreateWithNameErr, frameworkHandle, "ODNodeCreateWithName", "10.6")
	registerFunc(&_oDNodeCreateWithNodeType, &_oDNodeCreateWithNodeTypeErr, frameworkHandle, "ODNodeCreateWithNodeType", "10.6")
	registerFunc(&_oDNodeCustomCall, &_oDNodeCustomCallErr, frameworkHandle, "ODNodeCustomCall", "10.6")
	registerFunc(&_oDNodeCustomFunction, &_oDNodeCustomFunctionErr, frameworkHandle, "ODNodeCustomFunction", "10.9")
	registerFunc(&_oDNodeGetName, &_oDNodeGetNameErr, frameworkHandle, "ODNodeGetName", "10.6")
	registerFunc(&_oDNodeGetTypeID, &_oDNodeGetTypeIDErr, frameworkHandle, "ODNodeGetTypeID", "10.6")
	registerFunc(&_oDNodePasswordContentCheck, &_oDNodePasswordContentCheckErr, frameworkHandle, "ODNodePasswordContentCheck", "10.10")
	registerFunc(&_oDNodeRemoveAccountPolicy, &_oDNodeRemoveAccountPolicyErr, frameworkHandle, "ODNodeRemoveAccountPolicy", "10.10")
	registerFunc(&_oDNodeRemovePolicy, &_oDNodeRemovePolicyErr, frameworkHandle, "ODNodeRemovePolicy", "10.9")
	registerFunc(&_oDNodeSetAccountPolicies, &_oDNodeSetAccountPoliciesErr, frameworkHandle, "ODNodeSetAccountPolicies", "10.10")
	registerFunc(&_oDNodeSetCredentials, &_oDNodeSetCredentialsErr, frameworkHandle, "ODNodeSetCredentials", "10.6")
	registerFunc(&_oDNodeSetCredentialsExtended, &_oDNodeSetCredentialsExtendedErr, frameworkHandle, "ODNodeSetCredentialsExtended", "10.6")
	registerFunc(&_oDNodeSetCredentialsUsingKerberosCache, &_oDNodeSetCredentialsUsingKerberosCacheErr, frameworkHandle, "ODNodeSetCredentialsUsingKerberosCache", "10.6")
	registerFunc(&_oDNodeSetPolicies, &_oDNodeSetPoliciesErr, frameworkHandle, "ODNodeSetPolicies", "10.9")
	registerFunc(&_oDNodeSetPolicy, &_oDNodeSetPolicyErr, frameworkHandle, "ODNodeSetPolicy", "10.9")
	registerFunc(&_oDQueryCopyResults, &_oDQueryCopyResultsErr, frameworkHandle, "ODQueryCopyResults", "10.6")
	registerFunc(&_oDQueryCreateWithNode, &_oDQueryCreateWithNodeErr, frameworkHandle, "ODQueryCreateWithNode", "10.6")
	registerFunc(&_oDQueryCreateWithNodeType, &_oDQueryCreateWithNodeTypeErr, frameworkHandle, "ODQueryCreateWithNodeType", "10.6")
	registerFunc(&_oDQueryGetTypeID, &_oDQueryGetTypeIDErr, frameworkHandle, "ODQueryGetTypeID", "10.6")
	registerFunc(&_oDQueryScheduleWithRunLoop, &_oDQueryScheduleWithRunLoopErr, frameworkHandle, "ODQueryScheduleWithRunLoop", "10.6")
	registerFunc(&_oDQuerySetCallback, &_oDQuerySetCallbackErr, frameworkHandle, "ODQuerySetCallback", "10.6")
	registerFunc(&_oDQuerySetDispatchQueue, &_oDQuerySetDispatchQueueErr, frameworkHandle, "ODQuerySetDispatchQueue", "10.6")
	registerFunc(&_oDQuerySynchronize, &_oDQuerySynchronizeErr, frameworkHandle, "ODQuerySynchronize", "10.6")
	registerFunc(&_oDQueryUnscheduleFromRunLoop, &_oDQueryUnscheduleFromRunLoopErr, frameworkHandle, "ODQueryUnscheduleFromRunLoop", "10.6")
	registerFunc(&_oDRecordAddAccountPolicy, &_oDRecordAddAccountPolicyErr, frameworkHandle, "ODRecordAddAccountPolicy", "10.10")
	registerFunc(&_oDRecordAddMember, &_oDRecordAddMemberErr, frameworkHandle, "ODRecordAddMember", "10.6")
	registerFunc(&_oDRecordAddValue, &_oDRecordAddValueErr, frameworkHandle, "ODRecordAddValue", "10.6")
	registerFunc(&_oDRecordAuthenticationAllowed, &_oDRecordAuthenticationAllowedErr, frameworkHandle, "ODRecordAuthenticationAllowed", "10.10")
	registerFunc(&_oDRecordChangePassword, &_oDRecordChangePasswordErr, frameworkHandle, "ODRecordChangePassword", "10.6")
	registerFunc(&_oDRecordContainsMember, &_oDRecordContainsMemberErr, frameworkHandle, "ODRecordContainsMember", "10.6")
	registerFunc(&_oDRecordCopyAccountPolicies, &_oDRecordCopyAccountPoliciesErr, frameworkHandle, "ODRecordCopyAccountPolicies", "10.10")
	registerFunc(&_oDRecordCopyDetails, &_oDRecordCopyDetailsErr, frameworkHandle, "ODRecordCopyDetails", "10.6")
	registerFunc(&_oDRecordCopyEffectivePolicies, &_oDRecordCopyEffectivePoliciesErr, frameworkHandle, "ODRecordCopyEffectivePolicies", "10.9")
	registerFunc(&_oDRecordCopyPasswordPolicy, &_oDRecordCopyPasswordPolicyErr, frameworkHandle, "ODRecordCopyPasswordPolicy", "10.6")
	registerFunc(&_oDRecordCopyPolicies, &_oDRecordCopyPoliciesErr, frameworkHandle, "ODRecordCopyPolicies", "10.9")
	registerFunc(&_oDRecordCopySupportedPolicies, &_oDRecordCopySupportedPoliciesErr, frameworkHandle, "ODRecordCopySupportedPolicies", "10.9")
	registerFunc(&_oDRecordCopyValues, &_oDRecordCopyValuesErr, frameworkHandle, "ODRecordCopyValues", "10.6")
	registerFunc(&_oDRecordDelete, &_oDRecordDeleteErr, frameworkHandle, "ODRecordDelete", "10.6")
	registerFunc(&_oDRecordGetRecordName, &_oDRecordGetRecordNameErr, frameworkHandle, "ODRecordGetRecordName", "10.6")
	registerFunc(&_oDRecordGetRecordType, &_oDRecordGetRecordTypeErr, frameworkHandle, "ODRecordGetRecordType", "10.6")
	registerFunc(&_oDRecordGetTypeID, &_oDRecordGetTypeIDErr, frameworkHandle, "ODRecordGetTypeID", "10.6")
	registerFunc(&_oDRecordPasswordChangeAllowed, &_oDRecordPasswordChangeAllowedErr, frameworkHandle, "ODRecordPasswordChangeAllowed", "10.10")
	registerFunc(&_oDRecordRemoveAccountPolicy, &_oDRecordRemoveAccountPolicyErr, frameworkHandle, "ODRecordRemoveAccountPolicy", "10.10")
	registerFunc(&_oDRecordRemoveMember, &_oDRecordRemoveMemberErr, frameworkHandle, "ODRecordRemoveMember", "10.6")
	registerFunc(&_oDRecordRemovePolicy, &_oDRecordRemovePolicyErr, frameworkHandle, "ODRecordRemovePolicy", "10.9")
	registerFunc(&_oDRecordRemoveValue, &_oDRecordRemoveValueErr, frameworkHandle, "ODRecordRemoveValue", "10.6")
	registerFunc(&_oDRecordSecondsUntilAuthenticationsExpire, &_oDRecordSecondsUntilAuthenticationsExpireErr, frameworkHandle, "ODRecordSecondsUntilAuthenticationsExpire", "10.10")
	registerFunc(&_oDRecordSecondsUntilPasswordExpires, &_oDRecordSecondsUntilPasswordExpiresErr, frameworkHandle, "ODRecordSecondsUntilPasswordExpires", "10.10")
	registerFunc(&_oDRecordSetAccountPolicies, &_oDRecordSetAccountPoliciesErr, frameworkHandle, "ODRecordSetAccountPolicies", "10.10")
	registerFunc(&_oDRecordSetNodeCredentials, &_oDRecordSetNodeCredentialsErr, frameworkHandle, "ODRecordSetNodeCredentials", "10.6")
	registerFunc(&_oDRecordSetNodeCredentialsExtended, &_oDRecordSetNodeCredentialsExtendedErr, frameworkHandle, "ODRecordSetNodeCredentialsExtended", "10.6")
	registerFunc(&_oDRecordSetNodeCredentialsUsingKerberosCache, &_oDRecordSetNodeCredentialsUsingKerberosCacheErr, frameworkHandle, "ODRecordSetNodeCredentialsUsingKerberosCache", "10.6")
	registerFunc(&_oDRecordSetPolicies, &_oDRecordSetPoliciesErr, frameworkHandle, "ODRecordSetPolicies", "10.9")
	registerFunc(&_oDRecordSetPolicy, &_oDRecordSetPolicyErr, frameworkHandle, "ODRecordSetPolicy", "10.9")
	registerFunc(&_oDRecordSetValue, &_oDRecordSetValueErr, frameworkHandle, "ODRecordSetValue", "10.6")
	registerFunc(&_oDRecordSynchronize, &_oDRecordSynchronizeErr, frameworkHandle, "ODRecordSynchronize", "10.6")
	registerFunc(&_oDRecordVerifyPassword, &_oDRecordVerifyPasswordErr, frameworkHandle, "ODRecordVerifyPassword", "10.6")
	registerFunc(&_oDRecordVerifyPasswordExtended, &_oDRecordVerifyPasswordExtendedErr, frameworkHandle, "ODRecordVerifyPasswordExtended", "10.6")
	registerFunc(&_oDRecordWillAuthenticationsExpire, &_oDRecordWillAuthenticationsExpireErr, frameworkHandle, "ODRecordWillAuthenticationsExpire", "10.10")
	registerFunc(&_oDRecordWillPasswordExpire, &_oDRecordWillPasswordExpireErr, frameworkHandle, "ODRecordWillPasswordExpire", "10.10")
	registerFunc(&_oDSessionCopyNodeNames, &_oDSessionCopyNodeNamesErr, frameworkHandle, "ODSessionCopyNodeNames", "10.6")
	registerFunc(&_oDSessionCreate, &_oDSessionCreateErr, frameworkHandle, "ODSessionCreate", "10.6")
	registerFunc(&_oDSessionGetTypeID, &_oDSessionGetTypeIDErr, frameworkHandle, "ODSessionGetTypeID", "10.6")
}
