// Code generated from Apple documentation for CoreText. DO NOT EDIT.

package coretext

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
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
		return fmt.Sprintf("CoreText: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("CoreText: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("CoreText: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("CoreText: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in CoreText, whether or not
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
		return 0, fmt.Errorf("CoreText: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// BindFunc binds the CoreText symbol name into fptr, which must be a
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
			err = fmt.Errorf("CoreText: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _cTFontCollectionCopyExclusionDescriptors func(collection CTFontCollectionRef) corefoundation.CFArrayRef
var _cTFontCollectionCopyExclusionDescriptorsErr error

// TryCTFontCollectionCopyExclusionDescriptors is like [CTFontCollectionCopyExclusionDescriptors] but returns an error
// instead of panicking if CTFontCollectionCopyExclusionDescriptors is unavailable at run time.
func TryCTFontCollectionCopyExclusionDescriptors(collection CTFontCollectionRef) (corefoundation.CFArrayRef, error) {
	if _cTFontCollectionCopyExclusionDescriptors == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontCollectionCopyExclusionDescriptors", "10.7", _cTFontCollectionCopyExclusionDescriptorsErr)
	}
	return _cTFontCollectionCopyExclusionDescriptors(collection), nil
}

// CTFontCollectionCopyExclusionDescriptors retrieves the array of descriptors to exclude from the match.
//
// It panics if CTFontCollectionCopyExclusionDescriptors is unavailable at run time;
// use [TryCTFontCollectionCopyExclusionDescriptors] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCollectionCopyExclusionDescriptors(_:)
func CTFontCollectionCopyExclusionDescriptors(collection CTFontCollectionRef) corefoundation.CFArrayRef {
	result, callErr := TryCTFontCollectionCopyExclusionDescriptors(collection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCollectionCopyFontAttribute func(collection CTFontCollectionRef, attributeName corefoundation.CFStringRef, options CTFontCollectionCopyOptions) corefoundation.CFArrayRef
var _cTFontCollectionCopyFontAttributeErr error

// TryCTFontCollectionCopyFontAttribute is like [CTFontCollectionCopyFontAttribute] but returns an error
// instead of panicking if CTFontCollectionCopyFontAttribute is unavailable at run time.
func TryCTFontCollectionCopyFontAttribute(collection CTFontCollectionRef, attributeName corefoundation.CFStringRef, options CTFontCollectionCopyOptions) (corefoundation.CFArrayRef, error) {
	if _cTFontCollectionCopyFontAttribute == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontCollectionCopyFontAttribute", "10.7", _cTFontCollectionCopyFontAttributeErr)
	}
	return _cTFontCollectionCopyFontAttribute(collection, attributeName, options), nil
}

// CTFontCollectionCopyFontAttribute retrieves an array of font descriptor attribute values.
//
// It panics if CTFontCollectionCopyFontAttribute is unavailable at run time;
// use [TryCTFontCollectionCopyFontAttribute] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCollectionCopyFontAttribute(_:_:_:)
func CTFontCollectionCopyFontAttribute(collection CTFontCollectionRef, attributeName corefoundation.CFStringRef, options CTFontCollectionCopyOptions) corefoundation.CFArrayRef {
	result, callErr := TryCTFontCollectionCopyFontAttribute(collection, attributeName, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCollectionCopyFontAttributes func(collection CTFontCollectionRef, attributeNames corefoundation.CFSetRef, options CTFontCollectionCopyOptions) corefoundation.CFArrayRef
var _cTFontCollectionCopyFontAttributesErr error

// TryCTFontCollectionCopyFontAttributes is like [CTFontCollectionCopyFontAttributes] but returns an error
// instead of panicking if CTFontCollectionCopyFontAttributes is unavailable at run time.
func TryCTFontCollectionCopyFontAttributes(collection CTFontCollectionRef, attributeNames corefoundation.CFSetRef, options CTFontCollectionCopyOptions) (corefoundation.CFArrayRef, error) {
	if _cTFontCollectionCopyFontAttributes == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontCollectionCopyFontAttributes", "10.7", _cTFontCollectionCopyFontAttributesErr)
	}
	return _cTFontCollectionCopyFontAttributes(collection, attributeNames, options), nil
}

// CTFontCollectionCopyFontAttributes retrieves an array of dictionaries containing font descriptor attribute values.
//
// It panics if CTFontCollectionCopyFontAttributes is unavailable at run time;
// use [TryCTFontCollectionCopyFontAttributes] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCollectionCopyFontAttributes(_:_:_:)
func CTFontCollectionCopyFontAttributes(collection CTFontCollectionRef, attributeNames corefoundation.CFSetRef, options CTFontCollectionCopyOptions) corefoundation.CFArrayRef {
	result, callErr := TryCTFontCollectionCopyFontAttributes(collection, attributeNames, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCollectionCopyQueryDescriptors func(collection CTFontCollectionRef) corefoundation.CFArrayRef
var _cTFontCollectionCopyQueryDescriptorsErr error

// TryCTFontCollectionCopyQueryDescriptors is like [CTFontCollectionCopyQueryDescriptors] but returns an error
// instead of panicking if CTFontCollectionCopyQueryDescriptors is unavailable at run time.
func TryCTFontCollectionCopyQueryDescriptors(collection CTFontCollectionRef) (corefoundation.CFArrayRef, error) {
	if _cTFontCollectionCopyQueryDescriptors == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontCollectionCopyQueryDescriptors", "10.7", _cTFontCollectionCopyQueryDescriptorsErr)
	}
	return _cTFontCollectionCopyQueryDescriptors(collection), nil
}

// CTFontCollectionCopyQueryDescriptors retrieves the array of descriptors for font matching.
//
// It panics if CTFontCollectionCopyQueryDescriptors is unavailable at run time;
// use [TryCTFontCollectionCopyQueryDescriptors] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCollectionCopyQueryDescriptors(_:)
func CTFontCollectionCopyQueryDescriptors(collection CTFontCollectionRef) corefoundation.CFArrayRef {
	result, callErr := TryCTFontCollectionCopyQueryDescriptors(collection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCollectionCreateCopyWithFontDescriptors func(original CTFontCollectionRef, queryDescriptors corefoundation.CFArrayRef, options corefoundation.CFDictionaryRef) CTFontCollectionRef
var _cTFontCollectionCreateCopyWithFontDescriptorsErr error

// TryCTFontCollectionCreateCopyWithFontDescriptors is like [CTFontCollectionCreateCopyWithFontDescriptors] but returns an error
// instead of panicking if CTFontCollectionCreateCopyWithFontDescriptors is unavailable at run time.
func TryCTFontCollectionCreateCopyWithFontDescriptors(original CTFontCollectionRef, queryDescriptors corefoundation.CFArrayRef, options corefoundation.CFDictionaryRef) (CTFontCollectionRef, error) {
	if _cTFontCollectionCreateCopyWithFontDescriptors == nil {
		return *new(CTFontCollectionRef), symbolCallError("CTFontCollectionCreateCopyWithFontDescriptors", "10.5", _cTFontCollectionCreateCopyWithFontDescriptorsErr)
	}
	return _cTFontCollectionCreateCopyWithFontDescriptors(original, queryDescriptors, options), nil
}

// CTFontCollectionCreateCopyWithFontDescriptors returns a copy of the original collection augmented with the given new font descriptors.
//
// It panics if CTFontCollectionCreateCopyWithFontDescriptors is unavailable at run time;
// use [TryCTFontCollectionCreateCopyWithFontDescriptors] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCollectionCreateCopyWithFontDescriptors(_:_:_:)
func CTFontCollectionCreateCopyWithFontDescriptors(original CTFontCollectionRef, queryDescriptors corefoundation.CFArrayRef, options corefoundation.CFDictionaryRef) CTFontCollectionRef {
	result, callErr := TryCTFontCollectionCreateCopyWithFontDescriptors(original, queryDescriptors, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCollectionCreateFromAvailableFonts func(options corefoundation.CFDictionaryRef) CTFontCollectionRef
var _cTFontCollectionCreateFromAvailableFontsErr error

// TryCTFontCollectionCreateFromAvailableFonts is like [CTFontCollectionCreateFromAvailableFonts] but returns an error
// instead of panicking if CTFontCollectionCreateFromAvailableFonts is unavailable at run time.
func TryCTFontCollectionCreateFromAvailableFonts(options corefoundation.CFDictionaryRef) (CTFontCollectionRef, error) {
	if _cTFontCollectionCreateFromAvailableFonts == nil {
		return *new(CTFontCollectionRef), symbolCallError("CTFontCollectionCreateFromAvailableFonts", "10.5", _cTFontCollectionCreateFromAvailableFontsErr)
	}
	return _cTFontCollectionCreateFromAvailableFonts(options), nil
}

// CTFontCollectionCreateFromAvailableFonts returns a new font collection containing all available fonts.
//
// It panics if CTFontCollectionCreateFromAvailableFonts is unavailable at run time;
// use [TryCTFontCollectionCreateFromAvailableFonts] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCollectionCreateFromAvailableFonts(_:)
func CTFontCollectionCreateFromAvailableFonts(options corefoundation.CFDictionaryRef) CTFontCollectionRef {
	result, callErr := TryCTFontCollectionCreateFromAvailableFonts(options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCollectionCreateMatchingFontDescriptors func(collection CTFontCollectionRef) corefoundation.CFArrayRef
var _cTFontCollectionCreateMatchingFontDescriptorsErr error

// TryCTFontCollectionCreateMatchingFontDescriptors is like [CTFontCollectionCreateMatchingFontDescriptors] but returns an error
// instead of panicking if CTFontCollectionCreateMatchingFontDescriptors is unavailable at run time.
func TryCTFontCollectionCreateMatchingFontDescriptors(collection CTFontCollectionRef) (corefoundation.CFArrayRef, error) {
	if _cTFontCollectionCreateMatchingFontDescriptors == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontCollectionCreateMatchingFontDescriptors", "10.5", _cTFontCollectionCreateMatchingFontDescriptorsErr)
	}
	return _cTFontCollectionCreateMatchingFontDescriptors(collection), nil
}

// CTFontCollectionCreateMatchingFontDescriptors returns an array of font descriptors matching the collection.
//
// It panics if CTFontCollectionCreateMatchingFontDescriptors is unavailable at run time;
// use [TryCTFontCollectionCreateMatchingFontDescriptors] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCollectionCreateMatchingFontDescriptors(_:)
func CTFontCollectionCreateMatchingFontDescriptors(collection CTFontCollectionRef) corefoundation.CFArrayRef {
	result, callErr := TryCTFontCollectionCreateMatchingFontDescriptors(collection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCollectionCreateMatchingFontDescriptorsForFamily func(collection CTFontCollectionRef, familyName corefoundation.CFStringRef, options corefoundation.CFDictionaryRef) corefoundation.CFArrayRef
var _cTFontCollectionCreateMatchingFontDescriptorsForFamilyErr error

// TryCTFontCollectionCreateMatchingFontDescriptorsForFamily is like [CTFontCollectionCreateMatchingFontDescriptorsForFamily] but returns an error
// instead of panicking if CTFontCollectionCreateMatchingFontDescriptorsForFamily is unavailable at run time.
func TryCTFontCollectionCreateMatchingFontDescriptorsForFamily(collection CTFontCollectionRef, familyName corefoundation.CFStringRef, options corefoundation.CFDictionaryRef) (corefoundation.CFArrayRef, error) {
	if _cTFontCollectionCreateMatchingFontDescriptorsForFamily == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontCollectionCreateMatchingFontDescriptorsForFamily", "10.7", _cTFontCollectionCreateMatchingFontDescriptorsForFamilyErr)
	}
	return _cTFontCollectionCreateMatchingFontDescriptorsForFamily(collection, familyName, options), nil
}

// CTFontCollectionCreateMatchingFontDescriptorsForFamily retrieves an array of font descriptors that match the specified family, one descriptor for each style in the collection.
//
// It panics if CTFontCollectionCreateMatchingFontDescriptorsForFamily is unavailable at run time;
// use [TryCTFontCollectionCreateMatchingFontDescriptorsForFamily] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCollectionCreateMatchingFontDescriptorsForFamily(_:_:_:)
func CTFontCollectionCreateMatchingFontDescriptorsForFamily(collection CTFontCollectionRef, familyName corefoundation.CFStringRef, options corefoundation.CFDictionaryRef) corefoundation.CFArrayRef {
	result, callErr := TryCTFontCollectionCreateMatchingFontDescriptorsForFamily(collection, familyName, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCollectionCreateMatchingFontDescriptorsSortedWithCallback func(collection CTFontCollectionRef, sortCallback CTFontCollectionSortDescriptorsCallback, refCon uintptr) corefoundation.CFArrayRef
var _cTFontCollectionCreateMatchingFontDescriptorsSortedWithCallbackErr error

// TryCTFontCollectionCreateMatchingFontDescriptorsSortedWithCallback is like [CTFontCollectionCreateMatchingFontDescriptorsSortedWithCallback] but returns an error
// instead of panicking if CTFontCollectionCreateMatchingFontDescriptorsSortedWithCallback is unavailable at run time.
func TryCTFontCollectionCreateMatchingFontDescriptorsSortedWithCallback(collection CTFontCollectionRef, sortCallback CTFontCollectionSortDescriptorsCallback, refCon uintptr) (corefoundation.CFArrayRef, error) {
	if _cTFontCollectionCreateMatchingFontDescriptorsSortedWithCallback == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontCollectionCreateMatchingFontDescriptorsSortedWithCallback", "10.5", _cTFontCollectionCreateMatchingFontDescriptorsSortedWithCallbackErr)
	}
	return _cTFontCollectionCreateMatchingFontDescriptorsSortedWithCallback(collection, sortCallback, refCon), nil
}

// CTFontCollectionCreateMatchingFontDescriptorsSortedWithCallback returns the array of matching font descriptors sorted with the callback function.
//
// It panics if CTFontCollectionCreateMatchingFontDescriptorsSortedWithCallback is unavailable at run time;
// use [TryCTFontCollectionCreateMatchingFontDescriptorsSortedWithCallback] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCollectionCreateMatchingFontDescriptorsSortedWithCallback(_:_:_:)
func CTFontCollectionCreateMatchingFontDescriptorsSortedWithCallback(collection CTFontCollectionRef, sortCallback CTFontCollectionSortDescriptorsCallback, refCon uintptr) corefoundation.CFArrayRef {
	result, callErr := TryCTFontCollectionCreateMatchingFontDescriptorsSortedWithCallback(collection, sortCallback, refCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCollectionCreateMatchingFontDescriptorsWithOptions func(collection CTFontCollectionRef, options corefoundation.CFDictionaryRef) corefoundation.CFArrayRef
var _cTFontCollectionCreateMatchingFontDescriptorsWithOptionsErr error

// TryCTFontCollectionCreateMatchingFontDescriptorsWithOptions is like [CTFontCollectionCreateMatchingFontDescriptorsWithOptions] but returns an error
// instead of panicking if CTFontCollectionCreateMatchingFontDescriptorsWithOptions is unavailable at run time.
func TryCTFontCollectionCreateMatchingFontDescriptorsWithOptions(collection CTFontCollectionRef, options corefoundation.CFDictionaryRef) (corefoundation.CFArrayRef, error) {
	if _cTFontCollectionCreateMatchingFontDescriptorsWithOptions == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontCollectionCreateMatchingFontDescriptorsWithOptions", "10.7", _cTFontCollectionCreateMatchingFontDescriptorsWithOptionsErr)
	}
	return _cTFontCollectionCreateMatchingFontDescriptorsWithOptions(collection, options), nil
}

// CTFontCollectionCreateMatchingFontDescriptorsWithOptions creates an array of font descriptors that match the specified collection.
//
// It panics if CTFontCollectionCreateMatchingFontDescriptorsWithOptions is unavailable at run time;
// use [TryCTFontCollectionCreateMatchingFontDescriptorsWithOptions] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCollectionCreateMatchingFontDescriptorsWithOptions(_:_:)
func CTFontCollectionCreateMatchingFontDescriptorsWithOptions(collection CTFontCollectionRef, options corefoundation.CFDictionaryRef) corefoundation.CFArrayRef {
	result, callErr := TryCTFontCollectionCreateMatchingFontDescriptorsWithOptions(collection, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCollectionCreateMutableCopy func(original CTFontCollectionRef) CTMutableFontCollectionRef
var _cTFontCollectionCreateMutableCopyErr error

// TryCTFontCollectionCreateMutableCopy is like [CTFontCollectionCreateMutableCopy] but returns an error
// instead of panicking if CTFontCollectionCreateMutableCopy is unavailable at run time.
func TryCTFontCollectionCreateMutableCopy(original CTFontCollectionRef) (CTMutableFontCollectionRef, error) {
	if _cTFontCollectionCreateMutableCopy == nil {
		return *new(CTMutableFontCollectionRef), symbolCallError("CTFontCollectionCreateMutableCopy", "10.7", _cTFontCollectionCreateMutableCopyErr)
	}
	return _cTFontCollectionCreateMutableCopy(original), nil
}

// CTFontCollectionCreateMutableCopy creates a mutable copy of the original collection.
//
// It panics if CTFontCollectionCreateMutableCopy is unavailable at run time;
// use [TryCTFontCollectionCreateMutableCopy] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCollectionCreateMutableCopy(_:)
func CTFontCollectionCreateMutableCopy(original CTFontCollectionRef) CTMutableFontCollectionRef {
	result, callErr := TryCTFontCollectionCreateMutableCopy(original)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCollectionCreateWithFontDescriptors func(queryDescriptors corefoundation.CFArrayRef, options corefoundation.CFDictionaryRef) CTFontCollectionRef
var _cTFontCollectionCreateWithFontDescriptorsErr error

// TryCTFontCollectionCreateWithFontDescriptors is like [CTFontCollectionCreateWithFontDescriptors] but returns an error
// instead of panicking if CTFontCollectionCreateWithFontDescriptors is unavailable at run time.
func TryCTFontCollectionCreateWithFontDescriptors(queryDescriptors corefoundation.CFArrayRef, options corefoundation.CFDictionaryRef) (CTFontCollectionRef, error) {
	if _cTFontCollectionCreateWithFontDescriptors == nil {
		return *new(CTFontCollectionRef), symbolCallError("CTFontCollectionCreateWithFontDescriptors", "10.5", _cTFontCollectionCreateWithFontDescriptorsErr)
	}
	return _cTFontCollectionCreateWithFontDescriptors(queryDescriptors, options), nil
}

// CTFontCollectionCreateWithFontDescriptors returns a new font collection based on the given array of font descriptors.
//
// It panics if CTFontCollectionCreateWithFontDescriptors is unavailable at run time;
// use [TryCTFontCollectionCreateWithFontDescriptors] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCollectionCreateWithFontDescriptors(_:_:)
func CTFontCollectionCreateWithFontDescriptors(queryDescriptors corefoundation.CFArrayRef, options corefoundation.CFDictionaryRef) CTFontCollectionRef {
	result, callErr := TryCTFontCollectionCreateWithFontDescriptors(queryDescriptors, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCollectionGetTypeID func() uint
var _cTFontCollectionGetTypeIDErr error

// TryCTFontCollectionGetTypeID is like [CTFontCollectionGetTypeID] but returns an error
// instead of panicking if CTFontCollectionGetTypeID is unavailable at run time.
func TryCTFontCollectionGetTypeID() (uint, error) {
	if _cTFontCollectionGetTypeID == nil {
		return 0, symbolCallError("CTFontCollectionGetTypeID", "10.5", _cTFontCollectionGetTypeIDErr)
	}
	return _cTFontCollectionGetTypeID(), nil
}

// CTFontCollectionGetTypeID returns the type identifier for Core Text font collection references.
//
// It panics if CTFontCollectionGetTypeID is unavailable at run time;
// use [TryCTFontCollectionGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCollectionGetTypeID()
func CTFontCollectionGetTypeID() uint {
	result, callErr := TryCTFontCollectionGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCollectionSetExclusionDescriptors func(collection CTMutableFontCollectionRef, descriptors corefoundation.CFArrayRef)
var _cTFontCollectionSetExclusionDescriptorsErr error

// TryCTFontCollectionSetExclusionDescriptors is like [CTFontCollectionSetExclusionDescriptors] but returns an error
// instead of panicking if CTFontCollectionSetExclusionDescriptors is unavailable at run time.
func TryCTFontCollectionSetExclusionDescriptors(collection CTMutableFontCollectionRef, descriptors corefoundation.CFArrayRef) error {
	if _cTFontCollectionSetExclusionDescriptors == nil {
		return symbolCallError("CTFontCollectionSetExclusionDescriptors", "10.7", _cTFontCollectionSetExclusionDescriptorsErr)
	}
	_cTFontCollectionSetExclusionDescriptors(collection, descriptors)
	return nil
}

// CTFontCollectionSetExclusionDescriptors replaces the array of descriptors to exclude from the match.
//
// It panics if CTFontCollectionSetExclusionDescriptors is unavailable at run time;
// use [TryCTFontCollectionSetExclusionDescriptors] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCollectionSetExclusionDescriptors(_:_:)
func CTFontCollectionSetExclusionDescriptors(collection CTMutableFontCollectionRef, descriptors corefoundation.CFArrayRef) {
	if callErr := TryCTFontCollectionSetExclusionDescriptors(collection, descriptors); callErr != nil {
		panic(callErr)
	}
}

var _cTFontCollectionSetQueryDescriptors func(collection CTMutableFontCollectionRef, descriptors corefoundation.CFArrayRef)
var _cTFontCollectionSetQueryDescriptorsErr error

// TryCTFontCollectionSetQueryDescriptors is like [CTFontCollectionSetQueryDescriptors] but returns an error
// instead of panicking if CTFontCollectionSetQueryDescriptors is unavailable at run time.
func TryCTFontCollectionSetQueryDescriptors(collection CTMutableFontCollectionRef, descriptors corefoundation.CFArrayRef) error {
	if _cTFontCollectionSetQueryDescriptors == nil {
		return symbolCallError("CTFontCollectionSetQueryDescriptors", "10.7", _cTFontCollectionSetQueryDescriptorsErr)
	}
	_cTFontCollectionSetQueryDescriptors(collection, descriptors)
	return nil
}

// CTFontCollectionSetQueryDescriptors replaces the array of descriptors for font matching.
//
// It panics if CTFontCollectionSetQueryDescriptors is unavailable at run time;
// use [TryCTFontCollectionSetQueryDescriptors] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCollectionSetQueryDescriptors(_:_:)
func CTFontCollectionSetQueryDescriptors(collection CTMutableFontCollectionRef, descriptors corefoundation.CFArrayRef) {
	if callErr := TryCTFontCollectionSetQueryDescriptors(collection, descriptors); callErr != nil {
		panic(callErr)
	}
}

var _cTFontCopyAttribute func(font CTFontRef, attribute corefoundation.CFStringRef) corefoundation.CFTypeRef
var _cTFontCopyAttributeErr error

// TryCTFontCopyAttribute is like [CTFontCopyAttribute] but returns an error
// instead of panicking if CTFontCopyAttribute is unavailable at run time.
func TryCTFontCopyAttribute(font CTFontRef, attribute corefoundation.CFStringRef) (corefoundation.CFTypeRef, error) {
	if _cTFontCopyAttribute == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("CTFontCopyAttribute", "10.5", _cTFontCopyAttributeErr)
	}
	return _cTFontCopyAttribute(font, attribute), nil
}

// CTFontCopyAttribute returns the value associated with an arbitrary attribute of the given font.
//
// It panics if CTFontCopyAttribute is unavailable at run time;
// use [TryCTFontCopyAttribute] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyAttribute(_:_:)
func CTFontCopyAttribute(font CTFontRef, attribute corefoundation.CFStringRef) corefoundation.CFTypeRef {
	result, callErr := TryCTFontCopyAttribute(font, attribute)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyAvailableTables func(font CTFontRef, options CTFontTableOptions) corefoundation.CFArrayRef
var _cTFontCopyAvailableTablesErr error

// TryCTFontCopyAvailableTables is like [CTFontCopyAvailableTables] but returns an error
// instead of panicking if CTFontCopyAvailableTables is unavailable at run time.
func TryCTFontCopyAvailableTables(font CTFontRef, options CTFontTableOptions) (corefoundation.CFArrayRef, error) {
	if _cTFontCopyAvailableTables == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontCopyAvailableTables", "10.5", _cTFontCopyAvailableTablesErr)
	}
	return _cTFontCopyAvailableTables(font, options), nil
}

// CTFontCopyAvailableTables returns an array of font table tags.
//
// It panics if CTFontCopyAvailableTables is unavailable at run time;
// use [TryCTFontCopyAvailableTables] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyAvailableTables(_:_:)
func CTFontCopyAvailableTables(font CTFontRef, options CTFontTableOptions) corefoundation.CFArrayRef {
	result, callErr := TryCTFontCopyAvailableTables(font, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyCharacterSet func(font CTFontRef) corefoundation.CFCharacterSet
var _cTFontCopyCharacterSetErr error

// TryCTFontCopyCharacterSet is like [CTFontCopyCharacterSet] but returns an error
// instead of panicking if CTFontCopyCharacterSet is unavailable at run time.
func TryCTFontCopyCharacterSet(font CTFontRef) (corefoundation.CFCharacterSet, error) {
	if _cTFontCopyCharacterSet == nil {
		return *new(corefoundation.CFCharacterSet), symbolCallError("CTFontCopyCharacterSet", "10.5", _cTFontCopyCharacterSetErr)
	}
	return _cTFontCopyCharacterSet(font), nil
}

// CTFontCopyCharacterSet returns the Unicode character set of the font.
//
// It panics if CTFontCopyCharacterSet is unavailable at run time;
// use [TryCTFontCopyCharacterSet] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyCharacterSet(_:)
func CTFontCopyCharacterSet(font CTFontRef) corefoundation.CFCharacterSet {
	result, callErr := TryCTFontCopyCharacterSet(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyDefaultCascadeListForLanguages func(font CTFontRef, languagePrefList corefoundation.CFArrayRef) corefoundation.CFArrayRef
var _cTFontCopyDefaultCascadeListForLanguagesErr error

// TryCTFontCopyDefaultCascadeListForLanguages is like [CTFontCopyDefaultCascadeListForLanguages] but returns an error
// instead of panicking if CTFontCopyDefaultCascadeListForLanguages is unavailable at run time.
func TryCTFontCopyDefaultCascadeListForLanguages(font CTFontRef, languagePrefList corefoundation.CFArrayRef) (corefoundation.CFArrayRef, error) {
	if _cTFontCopyDefaultCascadeListForLanguages == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontCopyDefaultCascadeListForLanguages", "10.8", _cTFontCopyDefaultCascadeListForLanguagesErr)
	}
	return _cTFontCopyDefaultCascadeListForLanguages(font, languagePrefList), nil
}

// CTFontCopyDefaultCascadeListForLanguages retrieves an ordered list of font substitution preferences.
//
// It panics if CTFontCopyDefaultCascadeListForLanguages is unavailable at run time;
// use [TryCTFontCopyDefaultCascadeListForLanguages] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyDefaultCascadeListForLanguages(_:_:)
func CTFontCopyDefaultCascadeListForLanguages(font CTFontRef, languagePrefList corefoundation.CFArrayRef) corefoundation.CFArrayRef {
	result, callErr := TryCTFontCopyDefaultCascadeListForLanguages(font, languagePrefList)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyDisplayName func(font CTFontRef) corefoundation.CFStringRef
var _cTFontCopyDisplayNameErr error

// TryCTFontCopyDisplayName is like [CTFontCopyDisplayName] but returns an error
// instead of panicking if CTFontCopyDisplayName is unavailable at run time.
func TryCTFontCopyDisplayName(font CTFontRef) (corefoundation.CFStringRef, error) {
	if _cTFontCopyDisplayName == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CTFontCopyDisplayName", "10.5", _cTFontCopyDisplayNameErr)
	}
	return _cTFontCopyDisplayName(font), nil
}

// CTFontCopyDisplayName returns the display name of the given font.
//
// It panics if CTFontCopyDisplayName is unavailable at run time;
// use [TryCTFontCopyDisplayName] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyDisplayName(_:)
func CTFontCopyDisplayName(font CTFontRef) corefoundation.CFStringRef {
	result, callErr := TryCTFontCopyDisplayName(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyFamilyName func(font CTFontRef) corefoundation.CFStringRef
var _cTFontCopyFamilyNameErr error

// TryCTFontCopyFamilyName is like [CTFontCopyFamilyName] but returns an error
// instead of panicking if CTFontCopyFamilyName is unavailable at run time.
func TryCTFontCopyFamilyName(font CTFontRef) (corefoundation.CFStringRef, error) {
	if _cTFontCopyFamilyName == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CTFontCopyFamilyName", "10.5", _cTFontCopyFamilyNameErr)
	}
	return _cTFontCopyFamilyName(font), nil
}

// CTFontCopyFamilyName returns the family name of the given font.
//
// It panics if CTFontCopyFamilyName is unavailable at run time;
// use [TryCTFontCopyFamilyName] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyFamilyName(_:)
func CTFontCopyFamilyName(font CTFontRef) corefoundation.CFStringRef {
	result, callErr := TryCTFontCopyFamilyName(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyFeatureSettings func(font CTFontRef) corefoundation.CFArrayRef
var _cTFontCopyFeatureSettingsErr error

// TryCTFontCopyFeatureSettings is like [CTFontCopyFeatureSettings] but returns an error
// instead of panicking if CTFontCopyFeatureSettings is unavailable at run time.
func TryCTFontCopyFeatureSettings(font CTFontRef) (corefoundation.CFArrayRef, error) {
	if _cTFontCopyFeatureSettings == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontCopyFeatureSettings", "10.5", _cTFontCopyFeatureSettingsErr)
	}
	return _cTFontCopyFeatureSettings(font), nil
}

// CTFontCopyFeatureSettings returns an array of font feature-setting tuples.
//
// It panics if CTFontCopyFeatureSettings is unavailable at run time;
// use [TryCTFontCopyFeatureSettings] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyFeatureSettings(_:)
func CTFontCopyFeatureSettings(font CTFontRef) corefoundation.CFArrayRef {
	result, callErr := TryCTFontCopyFeatureSettings(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyFeatures func(font CTFontRef) corefoundation.CFArrayRef
var _cTFontCopyFeaturesErr error

// TryCTFontCopyFeatures is like [CTFontCopyFeatures] but returns an error
// instead of panicking if CTFontCopyFeatures is unavailable at run time.
func TryCTFontCopyFeatures(font CTFontRef) (corefoundation.CFArrayRef, error) {
	if _cTFontCopyFeatures == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontCopyFeatures", "10.5", _cTFontCopyFeaturesErr)
	}
	return _cTFontCopyFeatures(font), nil
}

// CTFontCopyFeatures returns an array of font features.
//
// It panics if CTFontCopyFeatures is unavailable at run time;
// use [TryCTFontCopyFeatures] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyFeatures(_:)
func CTFontCopyFeatures(font CTFontRef) corefoundation.CFArrayRef {
	result, callErr := TryCTFontCopyFeatures(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyFontDescriptor func(font CTFontRef) CTFontDescriptorRef
var _cTFontCopyFontDescriptorErr error

// TryCTFontCopyFontDescriptor is like [CTFontCopyFontDescriptor] but returns an error
// instead of panicking if CTFontCopyFontDescriptor is unavailable at run time.
func TryCTFontCopyFontDescriptor(font CTFontRef) (CTFontDescriptorRef, error) {
	if _cTFontCopyFontDescriptor == nil {
		return *new(CTFontDescriptorRef), symbolCallError("CTFontCopyFontDescriptor", "10.5", _cTFontCopyFontDescriptorErr)
	}
	return _cTFontCopyFontDescriptor(font), nil
}

// CTFontCopyFontDescriptor returns the normalized font descriptor for the given font reference.
//
// It panics if CTFontCopyFontDescriptor is unavailable at run time;
// use [TryCTFontCopyFontDescriptor] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyFontDescriptor(_:)
func CTFontCopyFontDescriptor(font CTFontRef) CTFontDescriptorRef {
	result, callErr := TryCTFontCopyFontDescriptor(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyFullName func(font CTFontRef) corefoundation.CFStringRef
var _cTFontCopyFullNameErr error

// TryCTFontCopyFullName is like [CTFontCopyFullName] but returns an error
// instead of panicking if CTFontCopyFullName is unavailable at run time.
func TryCTFontCopyFullName(font CTFontRef) (corefoundation.CFStringRef, error) {
	if _cTFontCopyFullName == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CTFontCopyFullName", "10.5", _cTFontCopyFullNameErr)
	}
	return _cTFontCopyFullName(font), nil
}

// CTFontCopyFullName returns the full name of the given font.
//
// It panics if CTFontCopyFullName is unavailable at run time;
// use [TryCTFontCopyFullName] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyFullName(_:)
func CTFontCopyFullName(font CTFontRef) corefoundation.CFStringRef {
	result, callErr := TryCTFontCopyFullName(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyGraphicsFont func(font CTFontRef, attributes *CTFontDescriptorRef) coregraphics.CGFont
var _cTFontCopyGraphicsFontErr error

// TryCTFontCopyGraphicsFont is like [CTFontCopyGraphicsFont] but returns an error
// instead of panicking if CTFontCopyGraphicsFont is unavailable at run time.
func TryCTFontCopyGraphicsFont(font CTFontRef, attributes *CTFontDescriptorRef) (coregraphics.CGFont, error) {
	if _cTFontCopyGraphicsFont == nil {
		return *new(coregraphics.CGFont), symbolCallError("CTFontCopyGraphicsFont", "10.5", _cTFontCopyGraphicsFontErr)
	}
	return _cTFontCopyGraphicsFont(font, attributes), nil
}

// CTFontCopyGraphicsFont returns a Core Graphics font reference and attributes.
//
// It panics if CTFontCopyGraphicsFont is unavailable at run time;
// use [TryCTFontCopyGraphicsFont] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyGraphicsFont(_:_:)
func CTFontCopyGraphicsFont(font CTFontRef, attributes *CTFontDescriptorRef) coregraphics.CGFont {
	result, callErr := TryCTFontCopyGraphicsFont(font, attributes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyLocalizedName func(font CTFontRef, nameKey corefoundation.CFStringRef, actualLanguage *corefoundation.CFStringRef) corefoundation.CFStringRef
var _cTFontCopyLocalizedNameErr error

// TryCTFontCopyLocalizedName is like [CTFontCopyLocalizedName] but returns an error
// instead of panicking if CTFontCopyLocalizedName is unavailable at run time.
func TryCTFontCopyLocalizedName(font CTFontRef, nameKey corefoundation.CFStringRef, actualLanguage *corefoundation.CFStringRef) (corefoundation.CFStringRef, error) {
	if _cTFontCopyLocalizedName == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CTFontCopyLocalizedName", "10.5", _cTFontCopyLocalizedNameErr)
	}
	return _cTFontCopyLocalizedName(font, nameKey, actualLanguage), nil
}

// CTFontCopyLocalizedName returns a reference to a localized name for the given font.
//
// It panics if CTFontCopyLocalizedName is unavailable at run time;
// use [TryCTFontCopyLocalizedName] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyLocalizedName(_:_:_:)
func CTFontCopyLocalizedName(font CTFontRef, nameKey corefoundation.CFStringRef, actualLanguage *corefoundation.CFStringRef) corefoundation.CFStringRef {
	result, callErr := TryCTFontCopyLocalizedName(font, nameKey, actualLanguage)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyName func(font CTFontRef, nameKey corefoundation.CFStringRef) corefoundation.CFStringRef
var _cTFontCopyNameErr error

// TryCTFontCopyName is like [CTFontCopyName] but returns an error
// instead of panicking if CTFontCopyName is unavailable at run time.
func TryCTFontCopyName(font CTFontRef, nameKey corefoundation.CFStringRef) (corefoundation.CFStringRef, error) {
	if _cTFontCopyName == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CTFontCopyName", "10.5", _cTFontCopyNameErr)
	}
	return _cTFontCopyName(font, nameKey), nil
}

// CTFontCopyName returns a reference to the requested name of the given font.
//
// It panics if CTFontCopyName is unavailable at run time;
// use [TryCTFontCopyName] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyName(_:_:)
func CTFontCopyName(font CTFontRef, nameKey corefoundation.CFStringRef) corefoundation.CFStringRef {
	result, callErr := TryCTFontCopyName(font, nameKey)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyNameForGlyph func(font CTFontRef, glyph uint16) corefoundation.CFStringRef
var _cTFontCopyNameForGlyphErr error

// TryCTFontCopyNameForGlyph is like [CTFontCopyNameForGlyph] but returns an error
// instead of panicking if CTFontCopyNameForGlyph is unavailable at run time.
func TryCTFontCopyNameForGlyph(font CTFontRef, glyph uint16) (corefoundation.CFStringRef, error) {
	if _cTFontCopyNameForGlyph == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CTFontCopyNameForGlyph", "10.8", _cTFontCopyNameForGlyphErr)
	}
	return _cTFontCopyNameForGlyph(font, glyph), nil
}

// CTFontCopyNameForGlyph retrieves the name for the specified glyph.
//
// It panics if CTFontCopyNameForGlyph is unavailable at run time;
// use [TryCTFontCopyNameForGlyph] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyNameForGlyph(_:_:)
func CTFontCopyNameForGlyph(font CTFontRef, glyph uint16) corefoundation.CFStringRef {
	result, callErr := TryCTFontCopyNameForGlyph(font, glyph)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyPostScriptName func(font CTFontRef) corefoundation.CFStringRef
var _cTFontCopyPostScriptNameErr error

// TryCTFontCopyPostScriptName is like [CTFontCopyPostScriptName] but returns an error
// instead of panicking if CTFontCopyPostScriptName is unavailable at run time.
func TryCTFontCopyPostScriptName(font CTFontRef) (corefoundation.CFStringRef, error) {
	if _cTFontCopyPostScriptName == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CTFontCopyPostScriptName", "10.5", _cTFontCopyPostScriptNameErr)
	}
	return _cTFontCopyPostScriptName(font), nil
}

// CTFontCopyPostScriptName returns the PostScript name of the given font.
//
// It panics if CTFontCopyPostScriptName is unavailable at run time;
// use [TryCTFontCopyPostScriptName] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyPostScriptName(_:)
func CTFontCopyPostScriptName(font CTFontRef) corefoundation.CFStringRef {
	result, callErr := TryCTFontCopyPostScriptName(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopySupportedLanguages func(font CTFontRef) corefoundation.CFArrayRef
var _cTFontCopySupportedLanguagesErr error

// TryCTFontCopySupportedLanguages is like [CTFontCopySupportedLanguages] but returns an error
// instead of panicking if CTFontCopySupportedLanguages is unavailable at run time.
func TryCTFontCopySupportedLanguages(font CTFontRef) (corefoundation.CFArrayRef, error) {
	if _cTFontCopySupportedLanguages == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontCopySupportedLanguages", "10.5", _cTFontCopySupportedLanguagesErr)
	}
	return _cTFontCopySupportedLanguages(font), nil
}

// CTFontCopySupportedLanguages returns an array of languages supported by the font.
//
// It panics if CTFontCopySupportedLanguages is unavailable at run time;
// use [TryCTFontCopySupportedLanguages] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopySupportedLanguages(_:)
func CTFontCopySupportedLanguages(font CTFontRef) corefoundation.CFArrayRef {
	result, callErr := TryCTFontCopySupportedLanguages(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyTable func(font CTFontRef, table CTFontTableTag, options CTFontTableOptions) corefoundation.CFDataRef
var _cTFontCopyTableErr error

// TryCTFontCopyTable is like [CTFontCopyTable] but returns an error
// instead of panicking if CTFontCopyTable is unavailable at run time.
func TryCTFontCopyTable(font CTFontRef, table CTFontTableTag, options CTFontTableOptions) (corefoundation.CFDataRef, error) {
	if _cTFontCopyTable == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("CTFontCopyTable", "10.5", _cTFontCopyTableErr)
	}
	return _cTFontCopyTable(font, table, options), nil
}

// CTFontCopyTable returns a reference to the font table data.
//
// It panics if CTFontCopyTable is unavailable at run time;
// use [TryCTFontCopyTable] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyTable(_:_:_:)
func CTFontCopyTable(font CTFontRef, table CTFontTableTag, options CTFontTableOptions) corefoundation.CFDataRef {
	result, callErr := TryCTFontCopyTable(font, table, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyTraits func(font CTFontRef) corefoundation.CFDictionaryRef
var _cTFontCopyTraitsErr error

// TryCTFontCopyTraits is like [CTFontCopyTraits] but returns an error
// instead of panicking if CTFontCopyTraits is unavailable at run time.
func TryCTFontCopyTraits(font CTFontRef) (corefoundation.CFDictionaryRef, error) {
	if _cTFontCopyTraits == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CTFontCopyTraits", "10.5", _cTFontCopyTraitsErr)
	}
	return _cTFontCopyTraits(font), nil
}

// CTFontCopyTraits returns the traits dictionary of the given font.
//
// It panics if CTFontCopyTraits is unavailable at run time;
// use [TryCTFontCopyTraits] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyTraits(_:)
func CTFontCopyTraits(font CTFontRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCTFontCopyTraits(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyVariation func(font CTFontRef) corefoundation.CFDictionaryRef
var _cTFontCopyVariationErr error

// TryCTFontCopyVariation is like [CTFontCopyVariation] but returns an error
// instead of panicking if CTFontCopyVariation is unavailable at run time.
func TryCTFontCopyVariation(font CTFontRef) (corefoundation.CFDictionaryRef, error) {
	if _cTFontCopyVariation == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CTFontCopyVariation", "10.5", _cTFontCopyVariationErr)
	}
	return _cTFontCopyVariation(font), nil
}

// CTFontCopyVariation returns a variation dictionary from the font reference.
//
// It panics if CTFontCopyVariation is unavailable at run time;
// use [TryCTFontCopyVariation] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyVariation(_:)
func CTFontCopyVariation(font CTFontRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCTFontCopyVariation(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCopyVariationAxes func(font CTFontRef) corefoundation.CFArrayRef
var _cTFontCopyVariationAxesErr error

// TryCTFontCopyVariationAxes is like [CTFontCopyVariationAxes] but returns an error
// instead of panicking if CTFontCopyVariationAxes is unavailable at run time.
func TryCTFontCopyVariationAxes(font CTFontRef) (corefoundation.CFArrayRef, error) {
	if _cTFontCopyVariationAxes == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontCopyVariationAxes", "10.5", _cTFontCopyVariationAxesErr)
	}
	return _cTFontCopyVariationAxes(font), nil
}

// CTFontCopyVariationAxes returns an array of variation axes.
//
// It panics if CTFontCopyVariationAxes is unavailable at run time;
// use [TryCTFontCopyVariationAxes] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCopyVariationAxes(_:)
func CTFontCopyVariationAxes(font CTFontRef) corefoundation.CFArrayRef {
	result, callErr := TryCTFontCopyVariationAxes(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCreateCopyWithAttributes func(font CTFontRef, size float64, matrix *corefoundation.CGAffineTransform, attributes CTFontDescriptorRef) CTFontRef
var _cTFontCreateCopyWithAttributesErr error

// TryCTFontCreateCopyWithAttributes is like [CTFontCreateCopyWithAttributes] but returns an error
// instead of panicking if CTFontCreateCopyWithAttributes is unavailable at run time.
func TryCTFontCreateCopyWithAttributes(font CTFontRef, size float64, matrix *corefoundation.CGAffineTransform, attributes CTFontDescriptorRef) (CTFontRef, error) {
	if _cTFontCreateCopyWithAttributes == nil {
		return *new(CTFontRef), symbolCallError("CTFontCreateCopyWithAttributes", "10.5", _cTFontCreateCopyWithAttributesErr)
	}
	return _cTFontCreateCopyWithAttributes(font, size, matrix, attributes), nil
}

// CTFontCreateCopyWithAttributes returns a new font with additional attributes based on the original font.
//
// It panics if CTFontCreateCopyWithAttributes is unavailable at run time;
// use [TryCTFontCreateCopyWithAttributes] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCreateCopyWithAttributes(_:_:_:_:)
func CTFontCreateCopyWithAttributes(font CTFontRef, size float64, matrix *corefoundation.CGAffineTransform, attributes CTFontDescriptorRef) CTFontRef {
	result, callErr := TryCTFontCreateCopyWithAttributes(font, size, matrix, attributes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCreateCopyWithFamily func(font CTFontRef, size float64, matrix *corefoundation.CGAffineTransform, family corefoundation.CFStringRef) CTFontRef
var _cTFontCreateCopyWithFamilyErr error

// TryCTFontCreateCopyWithFamily is like [CTFontCreateCopyWithFamily] but returns an error
// instead of panicking if CTFontCreateCopyWithFamily is unavailable at run time.
func TryCTFontCreateCopyWithFamily(font CTFontRef, size float64, matrix *corefoundation.CGAffineTransform, family corefoundation.CFStringRef) (CTFontRef, error) {
	if _cTFontCreateCopyWithFamily == nil {
		return *new(CTFontRef), symbolCallError("CTFontCreateCopyWithFamily", "10.5", _cTFontCreateCopyWithFamilyErr)
	}
	return _cTFontCreateCopyWithFamily(font, size, matrix, family), nil
}

// CTFontCreateCopyWithFamily returns a new font in the specified family based on the traits of the original font.
//
// It panics if CTFontCreateCopyWithFamily is unavailable at run time;
// use [TryCTFontCreateCopyWithFamily] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCreateCopyWithFamily(_:_:_:_:)
func CTFontCreateCopyWithFamily(font CTFontRef, size float64, matrix *corefoundation.CGAffineTransform, family corefoundation.CFStringRef) CTFontRef {
	result, callErr := TryCTFontCreateCopyWithFamily(font, size, matrix, family)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCreateCopyWithSymbolicTraits func(font CTFontRef, size float64, matrix *corefoundation.CGAffineTransform, symTraitValue CTFontSymbolicTraits, symTraitMask CTFontSymbolicTraits) CTFontRef
var _cTFontCreateCopyWithSymbolicTraitsErr error

// TryCTFontCreateCopyWithSymbolicTraits is like [CTFontCreateCopyWithSymbolicTraits] but returns an error
// instead of panicking if CTFontCreateCopyWithSymbolicTraits is unavailable at run time.
func TryCTFontCreateCopyWithSymbolicTraits(font CTFontRef, size float64, matrix *corefoundation.CGAffineTransform, symTraitValue CTFontSymbolicTraits, symTraitMask CTFontSymbolicTraits) (CTFontRef, error) {
	if _cTFontCreateCopyWithSymbolicTraits == nil {
		return *new(CTFontRef), symbolCallError("CTFontCreateCopyWithSymbolicTraits", "10.5", _cTFontCreateCopyWithSymbolicTraitsErr)
	}
	return _cTFontCreateCopyWithSymbolicTraits(font, size, matrix, symTraitValue, symTraitMask), nil
}

// CTFontCreateCopyWithSymbolicTraits returns a new font in the same font family as the original with the specified symbolic traits.
//
// It panics if CTFontCreateCopyWithSymbolicTraits is unavailable at run time;
// use [TryCTFontCreateCopyWithSymbolicTraits] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCreateCopyWithSymbolicTraits(_:_:_:_:_:)
func CTFontCreateCopyWithSymbolicTraits(font CTFontRef, size float64, matrix *corefoundation.CGAffineTransform, symTraitValue CTFontSymbolicTraits, symTraitMask CTFontSymbolicTraits) CTFontRef {
	result, callErr := TryCTFontCreateCopyWithSymbolicTraits(font, size, matrix, symTraitValue, symTraitMask)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCreateForString func(currentFont CTFontRef, string_ corefoundation.CFStringRef, range_ corefoundation.CFRange) CTFontRef
var _cTFontCreateForStringErr error

// TryCTFontCreateForString is like [CTFontCreateForString] but returns an error
// instead of panicking if CTFontCreateForString is unavailable at run time.
func TryCTFontCreateForString(currentFont CTFontRef, string_ corefoundation.CFStringRef, range_ corefoundation.CFRange) (CTFontRef, error) {
	if _cTFontCreateForString == nil {
		return *new(CTFontRef), symbolCallError("CTFontCreateForString", "10.5", _cTFontCreateForStringErr)
	}
	return _cTFontCreateForString(currentFont, string_, range_), nil
}

// CTFontCreateForString returns a font reference that most accurately maps the string range based on the current font.
//
// It panics if CTFontCreateForString is unavailable at run time;
// use [TryCTFontCreateForString] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCreateForString(_:_:_:)
func CTFontCreateForString(currentFont CTFontRef, string_ corefoundation.CFStringRef, range_ corefoundation.CFRange) CTFontRef {
	result, callErr := TryCTFontCreateForString(currentFont, string_, range_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCreateForStringWithLanguage func(currentFont CTFontRef, string_ corefoundation.CFStringRef, range_ corefoundation.CFRange, language corefoundation.CFStringRef) CTFontRef
var _cTFontCreateForStringWithLanguageErr error

// TryCTFontCreateForStringWithLanguage is like [CTFontCreateForStringWithLanguage] but returns an error
// instead of panicking if CTFontCreateForStringWithLanguage is unavailable at run time.
func TryCTFontCreateForStringWithLanguage(currentFont CTFontRef, string_ corefoundation.CFStringRef, range_ corefoundation.CFRange, language corefoundation.CFStringRef) (CTFontRef, error) {
	if _cTFontCreateForStringWithLanguage == nil {
		return *new(CTFontRef), symbolCallError("CTFontCreateForStringWithLanguage", "10.9", _cTFontCreateForStringWithLanguageErr)
	}
	return _cTFontCreateForStringWithLanguage(currentFont, string_, range_, language), nil
}

// CTFontCreateForStringWithLanguage returns a font reference that most accurately maps the string range based on the current font and language.
//
// It panics if CTFontCreateForStringWithLanguage is unavailable at run time;
// use [TryCTFontCreateForStringWithLanguage] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCreateForStringWithLanguage(_:_:_:_:)
func CTFontCreateForStringWithLanguage(currentFont CTFontRef, string_ corefoundation.CFStringRef, range_ corefoundation.CFRange, language corefoundation.CFStringRef) CTFontRef {
	result, callErr := TryCTFontCreateForStringWithLanguage(currentFont, string_, range_, language)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCreatePathForGlyph func(font CTFontRef, glyph uint16, matrix *corefoundation.CGAffineTransform) coregraphics.CGPathRef
var _cTFontCreatePathForGlyphErr error

// TryCTFontCreatePathForGlyph is like [CTFontCreatePathForGlyph] but returns an error
// instead of panicking if CTFontCreatePathForGlyph is unavailable at run time.
func TryCTFontCreatePathForGlyph(font CTFontRef, glyph uint16, matrix *corefoundation.CGAffineTransform) (coregraphics.CGPathRef, error) {
	if _cTFontCreatePathForGlyph == nil {
		return *new(coregraphics.CGPathRef), symbolCallError("CTFontCreatePathForGlyph", "10.5", _cTFontCreatePathForGlyphErr)
	}
	return _cTFontCreatePathForGlyph(font, glyph, matrix), nil
}

// CTFontCreatePathForGlyph creates a path for the specified glyph.
//
// It panics if CTFontCreatePathForGlyph is unavailable at run time;
// use [TryCTFontCreatePathForGlyph] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCreatePathForGlyph(_:_:_:)
func CTFontCreatePathForGlyph(font CTFontRef, glyph uint16, matrix *corefoundation.CGAffineTransform) coregraphics.CGPathRef {
	result, callErr := TryCTFontCreatePathForGlyph(font, glyph, matrix)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCreateUIFontForLanguage func(uiType CTFontUIFontType, size float64, language corefoundation.CFStringRef) CTFontRef
var _cTFontCreateUIFontForLanguageErr error

// TryCTFontCreateUIFontForLanguage is like [CTFontCreateUIFontForLanguage] but returns an error
// instead of panicking if CTFontCreateUIFontForLanguage is unavailable at run time.
func TryCTFontCreateUIFontForLanguage(uiType CTFontUIFontType, size float64, language corefoundation.CFStringRef) (CTFontRef, error) {
	if _cTFontCreateUIFontForLanguage == nil {
		return *new(CTFontRef), symbolCallError("CTFontCreateUIFontForLanguage", "10.5", _cTFontCreateUIFontForLanguageErr)
	}
	return _cTFontCreateUIFontForLanguage(uiType, size, language), nil
}

// CTFontCreateUIFontForLanguage returns the special user-interface font for the given language and user-interface type.
//
// It panics if CTFontCreateUIFontForLanguage is unavailable at run time;
// use [TryCTFontCreateUIFontForLanguage] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCreateUIFontForLanguage(_:_:_:)
func CTFontCreateUIFontForLanguage(uiType CTFontUIFontType, size float64, language corefoundation.CFStringRef) CTFontRef {
	result, callErr := TryCTFontCreateUIFontForLanguage(uiType, size, language)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCreateWithFontDescriptor func(descriptor CTFontDescriptorRef, size float64, matrix *corefoundation.CGAffineTransform) CTFontRef
var _cTFontCreateWithFontDescriptorErr error

// TryCTFontCreateWithFontDescriptor is like [CTFontCreateWithFontDescriptor] but returns an error
// instead of panicking if CTFontCreateWithFontDescriptor is unavailable at run time.
func TryCTFontCreateWithFontDescriptor(descriptor CTFontDescriptorRef, size float64, matrix *corefoundation.CGAffineTransform) (CTFontRef, error) {
	if _cTFontCreateWithFontDescriptor == nil {
		return *new(CTFontRef), symbolCallError("CTFontCreateWithFontDescriptor", "10.5", _cTFontCreateWithFontDescriptorErr)
	}
	return _cTFontCreateWithFontDescriptor(descriptor, size, matrix), nil
}

// CTFontCreateWithFontDescriptor returns a new font reference that best matches the given font descriptor.
//
// It panics if CTFontCreateWithFontDescriptor is unavailable at run time;
// use [TryCTFontCreateWithFontDescriptor] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCreateWithFontDescriptor(_:_:_:)
func CTFontCreateWithFontDescriptor(descriptor CTFontDescriptorRef, size float64, matrix *corefoundation.CGAffineTransform) CTFontRef {
	result, callErr := TryCTFontCreateWithFontDescriptor(descriptor, size, matrix)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCreateWithFontDescriptorAndOptions func(descriptor CTFontDescriptorRef, size float64, matrix *corefoundation.CGAffineTransform, options CTFontOptions) CTFontRef
var _cTFontCreateWithFontDescriptorAndOptionsErr error

// TryCTFontCreateWithFontDescriptorAndOptions is like [CTFontCreateWithFontDescriptorAndOptions] but returns an error
// instead of panicking if CTFontCreateWithFontDescriptorAndOptions is unavailable at run time.
func TryCTFontCreateWithFontDescriptorAndOptions(descriptor CTFontDescriptorRef, size float64, matrix *corefoundation.CGAffineTransform, options CTFontOptions) (CTFontRef, error) {
	if _cTFontCreateWithFontDescriptorAndOptions == nil {
		return *new(CTFontRef), symbolCallError("CTFontCreateWithFontDescriptorAndOptions", "10.6", _cTFontCreateWithFontDescriptorAndOptionsErr)
	}
	return _cTFontCreateWithFontDescriptorAndOptions(descriptor, size, matrix, options), nil
}

// CTFontCreateWithFontDescriptorAndOptions returns a new font reference that best matches the given font descriptor.
//
// It panics if CTFontCreateWithFontDescriptorAndOptions is unavailable at run time;
// use [TryCTFontCreateWithFontDescriptorAndOptions] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCreateWithFontDescriptorAndOptions(_:_:_:_:)
func CTFontCreateWithFontDescriptorAndOptions(descriptor CTFontDescriptorRef, size float64, matrix *corefoundation.CGAffineTransform, options CTFontOptions) CTFontRef {
	result, callErr := TryCTFontCreateWithFontDescriptorAndOptions(descriptor, size, matrix, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCreateWithGraphicsFont func(graphicsFont coregraphics.CGFont, size float64, matrix *corefoundation.CGAffineTransform, attributes CTFontDescriptorRef) CTFontRef
var _cTFontCreateWithGraphicsFontErr error

// TryCTFontCreateWithGraphicsFont is like [CTFontCreateWithGraphicsFont] but returns an error
// instead of panicking if CTFontCreateWithGraphicsFont is unavailable at run time.
func TryCTFontCreateWithGraphicsFont(graphicsFont coregraphics.CGFont, size float64, matrix *corefoundation.CGAffineTransform, attributes CTFontDescriptorRef) (CTFontRef, error) {
	if _cTFontCreateWithGraphicsFont == nil {
		return *new(CTFontRef), symbolCallError("CTFontCreateWithGraphicsFont", "10.5", _cTFontCreateWithGraphicsFontErr)
	}
	return _cTFontCreateWithGraphicsFont(graphicsFont, size, matrix, attributes), nil
}

// CTFontCreateWithGraphicsFont creates a new font reference from an existing Core Graphics font reference.
//
// It panics if CTFontCreateWithGraphicsFont is unavailable at run time;
// use [TryCTFontCreateWithGraphicsFont] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCreateWithGraphicsFont(_:_:_:_:)
func CTFontCreateWithGraphicsFont(graphicsFont coregraphics.CGFont, size float64, matrix *corefoundation.CGAffineTransform, attributes CTFontDescriptorRef) CTFontRef {
	result, callErr := TryCTFontCreateWithGraphicsFont(graphicsFont, size, matrix, attributes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCreateWithName func(name corefoundation.CFStringRef, size float64, matrix *corefoundation.CGAffineTransform) CTFontRef
var _cTFontCreateWithNameErr error

// TryCTFontCreateWithName is like [CTFontCreateWithName] but returns an error
// instead of panicking if CTFontCreateWithName is unavailable at run time.
func TryCTFontCreateWithName(name corefoundation.CFStringRef, size float64, matrix *corefoundation.CGAffineTransform) (CTFontRef, error) {
	if _cTFontCreateWithName == nil {
		return *new(CTFontRef), symbolCallError("CTFontCreateWithName", "10.5", _cTFontCreateWithNameErr)
	}
	return _cTFontCreateWithName(name, size, matrix), nil
}

// CTFontCreateWithName returns a new font reference for the given name.
//
// It panics if CTFontCreateWithName is unavailable at run time;
// use [TryCTFontCreateWithName] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCreateWithName(_:_:_:)
func CTFontCreateWithName(name corefoundation.CFStringRef, size float64, matrix *corefoundation.CGAffineTransform) CTFontRef {
	result, callErr := TryCTFontCreateWithName(name, size, matrix)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCreateWithNameAndOptions func(name corefoundation.CFStringRef, size float64, matrix *corefoundation.CGAffineTransform, options CTFontOptions) CTFontRef
var _cTFontCreateWithNameAndOptionsErr error

// TryCTFontCreateWithNameAndOptions is like [CTFontCreateWithNameAndOptions] but returns an error
// instead of panicking if CTFontCreateWithNameAndOptions is unavailable at run time.
func TryCTFontCreateWithNameAndOptions(name corefoundation.CFStringRef, size float64, matrix *corefoundation.CGAffineTransform, options CTFontOptions) (CTFontRef, error) {
	if _cTFontCreateWithNameAndOptions == nil {
		return *new(CTFontRef), symbolCallError("CTFontCreateWithNameAndOptions", "10.6", _cTFontCreateWithNameAndOptionsErr)
	}
	return _cTFontCreateWithNameAndOptions(name, size, matrix, options), nil
}

// CTFontCreateWithNameAndOptions returns a new font reference for the given name.
//
// It panics if CTFontCreateWithNameAndOptions is unavailable at run time;
// use [TryCTFontCreateWithNameAndOptions] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCreateWithNameAndOptions(_:_:_:_:)
func CTFontCreateWithNameAndOptions(name corefoundation.CFStringRef, size float64, matrix *corefoundation.CGAffineTransform, options CTFontOptions) CTFontRef {
	result, callErr := TryCTFontCreateWithNameAndOptions(name, size, matrix, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCreateWithPlatformFont func(platformFont ATSFontRef, size float64, matrix *corefoundation.CGAffineTransform, attributes CTFontDescriptorRef) CTFontRef
var _cTFontCreateWithPlatformFontErr error

// TryCTFontCreateWithPlatformFont is like [CTFontCreateWithPlatformFont] but returns an error
// instead of panicking if CTFontCreateWithPlatformFont is unavailable at run time.
func TryCTFontCreateWithPlatformFont(platformFont ATSFontRef, size float64, matrix *corefoundation.CGAffineTransform, attributes CTFontDescriptorRef) (CTFontRef, error) {
	if _cTFontCreateWithPlatformFont == nil {
		return *new(CTFontRef), symbolCallError("CTFontCreateWithPlatformFont", "10.5", _cTFontCreateWithPlatformFontErr)
	}
	return _cTFontCreateWithPlatformFont(platformFont, size, matrix, attributes), nil
}

// CTFontCreateWithPlatformFont creates a new font reference from an ATS font reference.
//
// It panics if CTFontCreateWithPlatformFont is unavailable at run time;
// use [TryCTFontCreateWithPlatformFont] to get an error instead.
//
// Deprecated: Deprecated since macOS 11.0. ATS is deprecated
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCreateWithPlatformFont(_:_:_:_:)
func CTFontCreateWithPlatformFont(platformFont ATSFontRef, size float64, matrix *corefoundation.CGAffineTransform, attributes CTFontDescriptorRef) CTFontRef {
	result, callErr := TryCTFontCreateWithPlatformFont(platformFont, size, matrix, attributes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontCreateWithQuickdrawInstance func(name unsafe.Pointer, identifier int16, style uint8, size float64) CTFontRef
var _cTFontCreateWithQuickdrawInstanceErr error

// TryCTFontCreateWithQuickdrawInstance is like [CTFontCreateWithQuickdrawInstance] but returns an error
// instead of panicking if CTFontCreateWithQuickdrawInstance is unavailable at run time.
func TryCTFontCreateWithQuickdrawInstance(name unsafe.Pointer, identifier int16, style uint8, size float64) (CTFontRef, error) {
	if _cTFontCreateWithQuickdrawInstance == nil {
		return *new(CTFontRef), symbolCallError("CTFontCreateWithQuickdrawInstance", "10.5", _cTFontCreateWithQuickdrawInstanceErr)
	}
	return _cTFontCreateWithQuickdrawInstance(name, identifier, style, size), nil
}

// CTFontCreateWithQuickdrawInstance returns a font reference for the given QuickDraw instance.
//
// It panics if CTFontCreateWithQuickdrawInstance is unavailable at run time;
// use [TryCTFontCreateWithQuickdrawInstance] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.15. Quickdraw font references are deprecated
//
// See: https://developer.apple.com/documentation/CoreText/CTFontCreateWithQuickdrawInstance(_:_:_:_:)
func CTFontCreateWithQuickdrawInstance(name unsafe.Pointer, identifier int16, style uint8, size float64) CTFontRef {
	result, callErr := TryCTFontCreateWithQuickdrawInstance(name, identifier, style, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontDescriptorCopyAttribute func(descriptor CTFontDescriptorRef, attribute corefoundation.CFStringRef) corefoundation.CFTypeRef
var _cTFontDescriptorCopyAttributeErr error

// TryCTFontDescriptorCopyAttribute is like [CTFontDescriptorCopyAttribute] but returns an error
// instead of panicking if CTFontDescriptorCopyAttribute is unavailable at run time.
func TryCTFontDescriptorCopyAttribute(descriptor CTFontDescriptorRef, attribute corefoundation.CFStringRef) (corefoundation.CFTypeRef, error) {
	if _cTFontDescriptorCopyAttribute == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("CTFontDescriptorCopyAttribute", "10.5", _cTFontDescriptorCopyAttributeErr)
	}
	return _cTFontDescriptorCopyAttribute(descriptor, attribute), nil
}

// CTFontDescriptorCopyAttribute returns the value associated with an arbitrary attribute.
//
// It panics if CTFontDescriptorCopyAttribute is unavailable at run time;
// use [TryCTFontDescriptorCopyAttribute] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontDescriptorCopyAttribute(_:_:)
func CTFontDescriptorCopyAttribute(descriptor CTFontDescriptorRef, attribute corefoundation.CFStringRef) corefoundation.CFTypeRef {
	result, callErr := TryCTFontDescriptorCopyAttribute(descriptor, attribute)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontDescriptorCopyAttributes func(descriptor CTFontDescriptorRef) corefoundation.CFDictionaryRef
var _cTFontDescriptorCopyAttributesErr error

// TryCTFontDescriptorCopyAttributes is like [CTFontDescriptorCopyAttributes] but returns an error
// instead of panicking if CTFontDescriptorCopyAttributes is unavailable at run time.
func TryCTFontDescriptorCopyAttributes(descriptor CTFontDescriptorRef) (corefoundation.CFDictionaryRef, error) {
	if _cTFontDescriptorCopyAttributes == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CTFontDescriptorCopyAttributes", "10.5", _cTFontDescriptorCopyAttributesErr)
	}
	return _cTFontDescriptorCopyAttributes(descriptor), nil
}

// CTFontDescriptorCopyAttributes returns the attributes dictionary of the font descriptor.
//
// It panics if CTFontDescriptorCopyAttributes is unavailable at run time;
// use [TryCTFontDescriptorCopyAttributes] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontDescriptorCopyAttributes(_:)
func CTFontDescriptorCopyAttributes(descriptor CTFontDescriptorRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCTFontDescriptorCopyAttributes(descriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontDescriptorCopyLocalizedAttribute func(descriptor CTFontDescriptorRef, attribute corefoundation.CFStringRef, language *corefoundation.CFStringRef) corefoundation.CFTypeRef
var _cTFontDescriptorCopyLocalizedAttributeErr error

// TryCTFontDescriptorCopyLocalizedAttribute is like [CTFontDescriptorCopyLocalizedAttribute] but returns an error
// instead of panicking if CTFontDescriptorCopyLocalizedAttribute is unavailable at run time.
func TryCTFontDescriptorCopyLocalizedAttribute(descriptor CTFontDescriptorRef, attribute corefoundation.CFStringRef, language *corefoundation.CFStringRef) (corefoundation.CFTypeRef, error) {
	if _cTFontDescriptorCopyLocalizedAttribute == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("CTFontDescriptorCopyLocalizedAttribute", "10.5", _cTFontDescriptorCopyLocalizedAttributeErr)
	}
	return _cTFontDescriptorCopyLocalizedAttribute(descriptor, attribute, language), nil
}

// CTFontDescriptorCopyLocalizedAttribute returns a localized value for the requested attribute, if available.
//
// It panics if CTFontDescriptorCopyLocalizedAttribute is unavailable at run time;
// use [TryCTFontDescriptorCopyLocalizedAttribute] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontDescriptorCopyLocalizedAttribute(_:_:_:)
func CTFontDescriptorCopyLocalizedAttribute(descriptor CTFontDescriptorRef, attribute corefoundation.CFStringRef, language *corefoundation.CFStringRef) corefoundation.CFTypeRef {
	result, callErr := TryCTFontDescriptorCopyLocalizedAttribute(descriptor, attribute, language)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontDescriptorCreateCopyWithAttributes func(original CTFontDescriptorRef, attributes corefoundation.CFDictionaryRef) CTFontDescriptorRef
var _cTFontDescriptorCreateCopyWithAttributesErr error

// TryCTFontDescriptorCreateCopyWithAttributes is like [CTFontDescriptorCreateCopyWithAttributes] but returns an error
// instead of panicking if CTFontDescriptorCreateCopyWithAttributes is unavailable at run time.
func TryCTFontDescriptorCreateCopyWithAttributes(original CTFontDescriptorRef, attributes corefoundation.CFDictionaryRef) (CTFontDescriptorRef, error) {
	if _cTFontDescriptorCreateCopyWithAttributes == nil {
		return *new(CTFontDescriptorRef), symbolCallError("CTFontDescriptorCreateCopyWithAttributes", "10.5", _cTFontDescriptorCreateCopyWithAttributesErr)
	}
	return _cTFontDescriptorCreateCopyWithAttributes(original, attributes), nil
}

// CTFontDescriptorCreateCopyWithAttributes creates a copy of the original font descriptor with new attributes.
//
// It panics if CTFontDescriptorCreateCopyWithAttributes is unavailable at run time;
// use [TryCTFontDescriptorCreateCopyWithAttributes] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontDescriptorCreateCopyWithAttributes(_:_:)
func CTFontDescriptorCreateCopyWithAttributes(original CTFontDescriptorRef, attributes corefoundation.CFDictionaryRef) CTFontDescriptorRef {
	result, callErr := TryCTFontDescriptorCreateCopyWithAttributes(original, attributes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontDescriptorCreateCopyWithFamily func(original CTFontDescriptorRef, family corefoundation.CFStringRef) CTFontDescriptorRef
var _cTFontDescriptorCreateCopyWithFamilyErr error

// TryCTFontDescriptorCreateCopyWithFamily is like [CTFontDescriptorCreateCopyWithFamily] but returns an error
// instead of panicking if CTFontDescriptorCreateCopyWithFamily is unavailable at run time.
func TryCTFontDescriptorCreateCopyWithFamily(original CTFontDescriptorRef, family corefoundation.CFStringRef) (CTFontDescriptorRef, error) {
	if _cTFontDescriptorCreateCopyWithFamily == nil {
		return *new(CTFontDescriptorRef), symbolCallError("CTFontDescriptorCreateCopyWithFamily", "10.9", _cTFontDescriptorCreateCopyWithFamilyErr)
	}
	return _cTFontDescriptorCreateCopyWithFamily(original, family), nil
}

// CTFontDescriptorCreateCopyWithFamily creates a copy of the font descriptor in the specified family based on the traits of the original.
//
// It panics if CTFontDescriptorCreateCopyWithFamily is unavailable at run time;
// use [TryCTFontDescriptorCreateCopyWithFamily] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontDescriptorCreateCopyWithFamily(_:_:)
func CTFontDescriptorCreateCopyWithFamily(original CTFontDescriptorRef, family corefoundation.CFStringRef) CTFontDescriptorRef {
	result, callErr := TryCTFontDescriptorCreateCopyWithFamily(original, family)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontDescriptorCreateCopyWithFeature func(original CTFontDescriptorRef, featureTypeIdentifier corefoundation.CFNumberRef, featureSelectorIdentifier corefoundation.CFNumberRef) CTFontDescriptorRef
var _cTFontDescriptorCreateCopyWithFeatureErr error

// TryCTFontDescriptorCreateCopyWithFeature is like [CTFontDescriptorCreateCopyWithFeature] but returns an error
// instead of panicking if CTFontDescriptorCreateCopyWithFeature is unavailable at run time.
func TryCTFontDescriptorCreateCopyWithFeature(original CTFontDescriptorRef, featureTypeIdentifier corefoundation.CFNumberRef, featureSelectorIdentifier corefoundation.CFNumberRef) (CTFontDescriptorRef, error) {
	if _cTFontDescriptorCreateCopyWithFeature == nil {
		return *new(CTFontDescriptorRef), symbolCallError("CTFontDescriptorCreateCopyWithFeature", "10.5", _cTFontDescriptorCreateCopyWithFeatureErr)
	}
	return _cTFontDescriptorCreateCopyWithFeature(original, featureTypeIdentifier, featureSelectorIdentifier), nil
}

// CTFontDescriptorCreateCopyWithFeature copies a font descriptor with new feature settings.
//
// It panics if CTFontDescriptorCreateCopyWithFeature is unavailable at run time;
// use [TryCTFontDescriptorCreateCopyWithFeature] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontDescriptorCreateCopyWithFeature(_:_:_:)
func CTFontDescriptorCreateCopyWithFeature(original CTFontDescriptorRef, featureTypeIdentifier corefoundation.CFNumberRef, featureSelectorIdentifier corefoundation.CFNumberRef) CTFontDescriptorRef {
	result, callErr := TryCTFontDescriptorCreateCopyWithFeature(original, featureTypeIdentifier, featureSelectorIdentifier)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontDescriptorCreateCopyWithSymbolicTraits func(original CTFontDescriptorRef, symTraitValue CTFontSymbolicTraits, symTraitMask CTFontSymbolicTraits) CTFontDescriptorRef
var _cTFontDescriptorCreateCopyWithSymbolicTraitsErr error

// TryCTFontDescriptorCreateCopyWithSymbolicTraits is like [CTFontDescriptorCreateCopyWithSymbolicTraits] but returns an error
// instead of panicking if CTFontDescriptorCreateCopyWithSymbolicTraits is unavailable at run time.
func TryCTFontDescriptorCreateCopyWithSymbolicTraits(original CTFontDescriptorRef, symTraitValue CTFontSymbolicTraits, symTraitMask CTFontSymbolicTraits) (CTFontDescriptorRef, error) {
	if _cTFontDescriptorCreateCopyWithSymbolicTraits == nil {
		return *new(CTFontDescriptorRef), symbolCallError("CTFontDescriptorCreateCopyWithSymbolicTraits", "10.9", _cTFontDescriptorCreateCopyWithSymbolicTraitsErr)
	}
	return _cTFontDescriptorCreateCopyWithSymbolicTraits(original, symTraitValue, symTraitMask), nil
}

// CTFontDescriptorCreateCopyWithSymbolicTraits creates a copy of the font descriptor with the specified symbolic traits as the original.
//
// It panics if CTFontDescriptorCreateCopyWithSymbolicTraits is unavailable at run time;
// use [TryCTFontDescriptorCreateCopyWithSymbolicTraits] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontDescriptorCreateCopyWithSymbolicTraits(_:_:_:)
func CTFontDescriptorCreateCopyWithSymbolicTraits(original CTFontDescriptorRef, symTraitValue CTFontSymbolicTraits, symTraitMask CTFontSymbolicTraits) CTFontDescriptorRef {
	result, callErr := TryCTFontDescriptorCreateCopyWithSymbolicTraits(original, symTraitValue, symTraitMask)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontDescriptorCreateCopyWithVariation func(original CTFontDescriptorRef, variationIdentifier corefoundation.CFNumberRef, variationValue float64) CTFontDescriptorRef
var _cTFontDescriptorCreateCopyWithVariationErr error

// TryCTFontDescriptorCreateCopyWithVariation is like [CTFontDescriptorCreateCopyWithVariation] but returns an error
// instead of panicking if CTFontDescriptorCreateCopyWithVariation is unavailable at run time.
func TryCTFontDescriptorCreateCopyWithVariation(original CTFontDescriptorRef, variationIdentifier corefoundation.CFNumberRef, variationValue float64) (CTFontDescriptorRef, error) {
	if _cTFontDescriptorCreateCopyWithVariation == nil {
		return *new(CTFontDescriptorRef), symbolCallError("CTFontDescriptorCreateCopyWithVariation", "10.5", _cTFontDescriptorCreateCopyWithVariationErr)
	}
	return _cTFontDescriptorCreateCopyWithVariation(original, variationIdentifier, variationValue), nil
}

// CTFontDescriptorCreateCopyWithVariation creates a copy of the original font descriptor with a new variation instance.
//
// It panics if CTFontDescriptorCreateCopyWithVariation is unavailable at run time;
// use [TryCTFontDescriptorCreateCopyWithVariation] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontDescriptorCreateCopyWithVariation(_:_:_:)
func CTFontDescriptorCreateCopyWithVariation(original CTFontDescriptorRef, variationIdentifier corefoundation.CFNumberRef, variationValue float64) CTFontDescriptorRef {
	result, callErr := TryCTFontDescriptorCreateCopyWithVariation(original, variationIdentifier, variationValue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontDescriptorCreateMatchingFontDescriptor func(descriptor CTFontDescriptorRef, mandatoryAttributes corefoundation.CFSetRef) CTFontDescriptorRef
var _cTFontDescriptorCreateMatchingFontDescriptorErr error

// TryCTFontDescriptorCreateMatchingFontDescriptor is like [CTFontDescriptorCreateMatchingFontDescriptor] but returns an error
// instead of panicking if CTFontDescriptorCreateMatchingFontDescriptor is unavailable at run time.
func TryCTFontDescriptorCreateMatchingFontDescriptor(descriptor CTFontDescriptorRef, mandatoryAttributes corefoundation.CFSetRef) (CTFontDescriptorRef, error) {
	if _cTFontDescriptorCreateMatchingFontDescriptor == nil {
		return *new(CTFontDescriptorRef), symbolCallError("CTFontDescriptorCreateMatchingFontDescriptor", "10.5", _cTFontDescriptorCreateMatchingFontDescriptorErr)
	}
	return _cTFontDescriptorCreateMatchingFontDescriptor(descriptor, mandatoryAttributes), nil
}

// CTFontDescriptorCreateMatchingFontDescriptor returns the single preferred matching font descriptor based on the original descriptor and system precedence.
//
// It panics if CTFontDescriptorCreateMatchingFontDescriptor is unavailable at run time;
// use [TryCTFontDescriptorCreateMatchingFontDescriptor] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontDescriptorCreateMatchingFontDescriptor(_:_:)
func CTFontDescriptorCreateMatchingFontDescriptor(descriptor CTFontDescriptorRef, mandatoryAttributes corefoundation.CFSetRef) CTFontDescriptorRef {
	result, callErr := TryCTFontDescriptorCreateMatchingFontDescriptor(descriptor, mandatoryAttributes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontDescriptorCreateMatchingFontDescriptors func(descriptor CTFontDescriptorRef, mandatoryAttributes corefoundation.CFSetRef) corefoundation.CFArrayRef
var _cTFontDescriptorCreateMatchingFontDescriptorsErr error

// TryCTFontDescriptorCreateMatchingFontDescriptors is like [CTFontDescriptorCreateMatchingFontDescriptors] but returns an error
// instead of panicking if CTFontDescriptorCreateMatchingFontDescriptors is unavailable at run time.
func TryCTFontDescriptorCreateMatchingFontDescriptors(descriptor CTFontDescriptorRef, mandatoryAttributes corefoundation.CFSetRef) (corefoundation.CFArrayRef, error) {
	if _cTFontDescriptorCreateMatchingFontDescriptors == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontDescriptorCreateMatchingFontDescriptors", "10.5", _cTFontDescriptorCreateMatchingFontDescriptorsErr)
	}
	return _cTFontDescriptorCreateMatchingFontDescriptors(descriptor, mandatoryAttributes), nil
}

// CTFontDescriptorCreateMatchingFontDescriptors returns an array of normalized font descriptors matching the provided descriptor.
//
// It panics if CTFontDescriptorCreateMatchingFontDescriptors is unavailable at run time;
// use [TryCTFontDescriptorCreateMatchingFontDescriptors] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontDescriptorCreateMatchingFontDescriptors(_:_:)
func CTFontDescriptorCreateMatchingFontDescriptors(descriptor CTFontDescriptorRef, mandatoryAttributes corefoundation.CFSetRef) corefoundation.CFArrayRef {
	result, callErr := TryCTFontDescriptorCreateMatchingFontDescriptors(descriptor, mandatoryAttributes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontDescriptorCreateWithAttributes func(attributes corefoundation.CFDictionaryRef) CTFontDescriptorRef
var _cTFontDescriptorCreateWithAttributesErr error

// TryCTFontDescriptorCreateWithAttributes is like [CTFontDescriptorCreateWithAttributes] but returns an error
// instead of panicking if CTFontDescriptorCreateWithAttributes is unavailable at run time.
func TryCTFontDescriptorCreateWithAttributes(attributes corefoundation.CFDictionaryRef) (CTFontDescriptorRef, error) {
	if _cTFontDescriptorCreateWithAttributes == nil {
		return *new(CTFontDescriptorRef), symbolCallError("CTFontDescriptorCreateWithAttributes", "10.5", _cTFontDescriptorCreateWithAttributesErr)
	}
	return _cTFontDescriptorCreateWithAttributes(attributes), nil
}

// CTFontDescriptorCreateWithAttributes creates a new font descriptor reference from a dictionary of attributes.
//
// It panics if CTFontDescriptorCreateWithAttributes is unavailable at run time;
// use [TryCTFontDescriptorCreateWithAttributes] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontDescriptorCreateWithAttributes(_:)
func CTFontDescriptorCreateWithAttributes(attributes corefoundation.CFDictionaryRef) CTFontDescriptorRef {
	result, callErr := TryCTFontDescriptorCreateWithAttributes(attributes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontDescriptorCreateWithNameAndSize func(name corefoundation.CFStringRef, size float64) CTFontDescriptorRef
var _cTFontDescriptorCreateWithNameAndSizeErr error

// TryCTFontDescriptorCreateWithNameAndSize is like [CTFontDescriptorCreateWithNameAndSize] but returns an error
// instead of panicking if CTFontDescriptorCreateWithNameAndSize is unavailable at run time.
func TryCTFontDescriptorCreateWithNameAndSize(name corefoundation.CFStringRef, size float64) (CTFontDescriptorRef, error) {
	if _cTFontDescriptorCreateWithNameAndSize == nil {
		return *new(CTFontDescriptorRef), symbolCallError("CTFontDescriptorCreateWithNameAndSize", "10.5", _cTFontDescriptorCreateWithNameAndSizeErr)
	}
	return _cTFontDescriptorCreateWithNameAndSize(name, size), nil
}

// CTFontDescriptorCreateWithNameAndSize creates a new font descriptor with the provided PostScript name and size.
//
// It panics if CTFontDescriptorCreateWithNameAndSize is unavailable at run time;
// use [TryCTFontDescriptorCreateWithNameAndSize] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontDescriptorCreateWithNameAndSize(_:_:)
func CTFontDescriptorCreateWithNameAndSize(name corefoundation.CFStringRef, size float64) CTFontDescriptorRef {
	result, callErr := TryCTFontDescriptorCreateWithNameAndSize(name, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontDescriptorGetTypeID func() uint
var _cTFontDescriptorGetTypeIDErr error

// TryCTFontDescriptorGetTypeID is like [CTFontDescriptorGetTypeID] but returns an error
// instead of panicking if CTFontDescriptorGetTypeID is unavailable at run time.
func TryCTFontDescriptorGetTypeID() (uint, error) {
	if _cTFontDescriptorGetTypeID == nil {
		return 0, symbolCallError("CTFontDescriptorGetTypeID", "10.5", _cTFontDescriptorGetTypeIDErr)
	}
	return _cTFontDescriptorGetTypeID(), nil
}

// CTFontDescriptorGetTypeID returns the type identifier for Core Text font descriptor references.
//
// It panics if CTFontDescriptorGetTypeID is unavailable at run time;
// use [TryCTFontDescriptorGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontDescriptorGetTypeID()
func CTFontDescriptorGetTypeID() uint {
	result, callErr := TryCTFontDescriptorGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontDescriptorMatchFontDescriptorsWithProgressHandler func(descriptors corefoundation.CFArrayRef, mandatoryAttributes corefoundation.CFSetRef, progressBlock unsafe.Pointer) bool
var _cTFontDescriptorMatchFontDescriptorsWithProgressHandlerErr error

// TryCTFontDescriptorMatchFontDescriptorsWithProgressHandler is like [CTFontDescriptorMatchFontDescriptorsWithProgressHandler] but returns an error
// instead of panicking if CTFontDescriptorMatchFontDescriptorsWithProgressHandler is unavailable at run time.
func TryCTFontDescriptorMatchFontDescriptorsWithProgressHandler(descriptors corefoundation.CFArrayRef, mandatoryAttributes corefoundation.CFSetRef, progressBlock CTFontDescriptorProgressHandler) (bool, error) {
	if _cTFontDescriptorMatchFontDescriptorsWithProgressHandler == nil {
		return false, symbolCallError("CTFontDescriptorMatchFontDescriptorsWithProgressHandler", "10.9", _cTFontDescriptorMatchFontDescriptorsWithProgressHandlerErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 CTFontDescriptorMatchingState, blockArg1 corefoundation.CFDictionaryRef) bool {
		return progressBlock(blockArg0, blockArg1)
	})
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	return _cTFontDescriptorMatchFontDescriptorsWithProgressHandler(descriptors, mandatoryAttributes, _block0), nil
}

// CTFontDescriptorMatchFontDescriptorsWithProgressHandler matches font descriptors and tracks progress with a progress handler.
//
// It panics if CTFontDescriptorMatchFontDescriptorsWithProgressHandler is unavailable at run time;
// use [TryCTFontDescriptorMatchFontDescriptorsWithProgressHandler] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontDescriptorMatchFontDescriptorsWithProgressHandler(_:_:_:)
func CTFontDescriptorMatchFontDescriptorsWithProgressHandler(descriptors corefoundation.CFArrayRef, mandatoryAttributes corefoundation.CFSetRef, progressBlock CTFontDescriptorProgressHandler) bool {
	result, callErr := TryCTFontDescriptorMatchFontDescriptorsWithProgressHandler(descriptors, mandatoryAttributes, progressBlock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontDrawGlyphs func(font CTFontRef, glyphs unsafe.Pointer, positions *corefoundation.CGPoint, count uintptr, context coregraphics.CGContextRef)
var _cTFontDrawGlyphsErr error

// TryCTFontDrawGlyphs is like [CTFontDrawGlyphs] but returns an error
// instead of panicking if CTFontDrawGlyphs is unavailable at run time.
func TryCTFontDrawGlyphs(font CTFontRef, glyphs unsafe.Pointer, positions *corefoundation.CGPoint, count uintptr, context coregraphics.CGContextRef) error {
	if _cTFontDrawGlyphs == nil {
		return symbolCallError("CTFontDrawGlyphs", "10.7", _cTFontDrawGlyphsErr)
	}
	_cTFontDrawGlyphs(font, glyphs, positions, count, context)
	return nil
}

// CTFontDrawGlyphs renders the given glyphs of a font at the specified positions in the supplied graphics context.
//
// It panics if CTFontDrawGlyphs is unavailable at run time;
// use [TryCTFontDrawGlyphs] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontDrawGlyphs(_:_:_:_:_:)
func CTFontDrawGlyphs(font CTFontRef, glyphs unsafe.Pointer, positions *corefoundation.CGPoint, count uintptr, context coregraphics.CGContextRef) {
	if callErr := TryCTFontDrawGlyphs(font, glyphs, positions, count, context); callErr != nil {
		panic(callErr)
	}
}

var _cTFontDrawImageFromAdaptiveImageProviderAtPoint func(font CTFontRef, provider CTAdaptiveImageProvidingObject, point corefoundation.CGPoint, context coregraphics.CGContextRef)
var _cTFontDrawImageFromAdaptiveImageProviderAtPointErr error

// TryCTFontDrawImageFromAdaptiveImageProviderAtPoint is like [CTFontDrawImageFromAdaptiveImageProviderAtPoint] but returns an error
// instead of panicking if CTFontDrawImageFromAdaptiveImageProviderAtPoint is unavailable at run time.
func TryCTFontDrawImageFromAdaptiveImageProviderAtPoint(font CTFontRef, provider CTAdaptiveImageProvidingObject, point corefoundation.CGPoint, context coregraphics.CGContextRef) error {
	if _cTFontDrawImageFromAdaptiveImageProviderAtPoint == nil {
		return symbolCallError("CTFontDrawImageFromAdaptiveImageProviderAtPoint", "15.0", _cTFontDrawImageFromAdaptiveImageProviderAtPointErr)
	}
	_cTFontDrawImageFromAdaptiveImageProviderAtPoint(font, provider, point, context)
	return nil
}

// CTFontDrawImageFromAdaptiveImageProviderAtPoint.
//
// It panics if CTFontDrawImageFromAdaptiveImageProviderAtPoint is unavailable at run time;
// use [TryCTFontDrawImageFromAdaptiveImageProviderAtPoint] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontDrawImageFromAdaptiveImageProviderAtPoint(_:_:_:_:)
func CTFontDrawImageFromAdaptiveImageProviderAtPoint(font CTFontRef, provider CTAdaptiveImageProvidingObject, point corefoundation.CGPoint, context coregraphics.CGContextRef) {
	if callErr := TryCTFontDrawImageFromAdaptiveImageProviderAtPoint(font, provider, point, context); callErr != nil {
		panic(callErr)
	}
}

var _cTFontGetAdvancesForGlyphs func(font CTFontRef, orientation CTFontOrientation, glyphs unsafe.Pointer, advances *corefoundation.CGSize, count int) float64
var _cTFontGetAdvancesForGlyphsErr error

// TryCTFontGetAdvancesForGlyphs is like [CTFontGetAdvancesForGlyphs] but returns an error
// instead of panicking if CTFontGetAdvancesForGlyphs is unavailable at run time.
func TryCTFontGetAdvancesForGlyphs(font CTFontRef, orientation CTFontOrientation, glyphs unsafe.Pointer, advances *corefoundation.CGSize, count int) (float64, error) {
	if _cTFontGetAdvancesForGlyphs == nil {
		return 0.0, symbolCallError("CTFontGetAdvancesForGlyphs", "10.5", _cTFontGetAdvancesForGlyphsErr)
	}
	return _cTFontGetAdvancesForGlyphs(font, orientation, glyphs, advances, count), nil
}

// CTFontGetAdvancesForGlyphs calculates the advances for an array of glyphs and returns the summed advance.
//
// It panics if CTFontGetAdvancesForGlyphs is unavailable at run time;
// use [TryCTFontGetAdvancesForGlyphs] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetAdvancesForGlyphs(_:_:_:_:_:)
func CTFontGetAdvancesForGlyphs(font CTFontRef, orientation CTFontOrientation, glyphs unsafe.Pointer, advances *corefoundation.CGSize, count int) float64 {
	result, callErr := TryCTFontGetAdvancesForGlyphs(font, orientation, glyphs, advances, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetAscent func(font CTFontRef) float64
var _cTFontGetAscentErr error

// TryCTFontGetAscent is like [CTFontGetAscent] but returns an error
// instead of panicking if CTFontGetAscent is unavailable at run time.
func TryCTFontGetAscent(font CTFontRef) (float64, error) {
	if _cTFontGetAscent == nil {
		return 0.0, symbolCallError("CTFontGetAscent", "10.5", _cTFontGetAscentErr)
	}
	return _cTFontGetAscent(font), nil
}

// CTFontGetAscent returns the scaled font-ascent metric of the given font.
//
// It panics if CTFontGetAscent is unavailable at run time;
// use [TryCTFontGetAscent] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetAscent(_:)
func CTFontGetAscent(font CTFontRef) float64 {
	result, callErr := TryCTFontGetAscent(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetBoundingBox func(font CTFontRef) corefoundation.CGRect
var _cTFontGetBoundingBoxErr error

// TryCTFontGetBoundingBox is like [CTFontGetBoundingBox] but returns an error
// instead of panicking if CTFontGetBoundingBox is unavailable at run time.
func TryCTFontGetBoundingBox(font CTFontRef) (corefoundation.CGRect, error) {
	if _cTFontGetBoundingBox == nil {
		return corefoundation.CGRect{}, symbolCallError("CTFontGetBoundingBox", "10.5", _cTFontGetBoundingBoxErr)
	}
	return _cTFontGetBoundingBox(font), nil
}

// CTFontGetBoundingBox returns the scaled bounding box of the given font.
//
// It panics if CTFontGetBoundingBox is unavailable at run time;
// use [TryCTFontGetBoundingBox] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetBoundingBox(_:)
func CTFontGetBoundingBox(font CTFontRef) corefoundation.CGRect {
	result, callErr := TryCTFontGetBoundingBox(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetBoundingRectsForGlyphs func(font CTFontRef, orientation CTFontOrientation, glyphs unsafe.Pointer, boundingRects *corefoundation.CGRect, count int) corefoundation.CGRect
var _cTFontGetBoundingRectsForGlyphsErr error

// TryCTFontGetBoundingRectsForGlyphs is like [CTFontGetBoundingRectsForGlyphs] but returns an error
// instead of panicking if CTFontGetBoundingRectsForGlyphs is unavailable at run time.
func TryCTFontGetBoundingRectsForGlyphs(font CTFontRef, orientation CTFontOrientation, glyphs unsafe.Pointer, boundingRects *corefoundation.CGRect, count int) (corefoundation.CGRect, error) {
	if _cTFontGetBoundingRectsForGlyphs == nil {
		return corefoundation.CGRect{}, symbolCallError("CTFontGetBoundingRectsForGlyphs", "10.5", _cTFontGetBoundingRectsForGlyphsErr)
	}
	return _cTFontGetBoundingRectsForGlyphs(font, orientation, glyphs, boundingRects, count), nil
}

// CTFontGetBoundingRectsForGlyphs calculates the bounding rects for an array of glyphs and returns the overall bounding rectangle for the glyph run.
//
// It panics if CTFontGetBoundingRectsForGlyphs is unavailable at run time;
// use [TryCTFontGetBoundingRectsForGlyphs] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetBoundingRectsForGlyphs(_:_:_:_:_:)
func CTFontGetBoundingRectsForGlyphs(font CTFontRef, orientation CTFontOrientation, glyphs unsafe.Pointer, boundingRects *corefoundation.CGRect, count int) corefoundation.CGRect {
	result, callErr := TryCTFontGetBoundingRectsForGlyphs(font, orientation, glyphs, boundingRects, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetCapHeight func(font CTFontRef) float64
var _cTFontGetCapHeightErr error

// TryCTFontGetCapHeight is like [CTFontGetCapHeight] but returns an error
// instead of panicking if CTFontGetCapHeight is unavailable at run time.
func TryCTFontGetCapHeight(font CTFontRef) (float64, error) {
	if _cTFontGetCapHeight == nil {
		return 0.0, symbolCallError("CTFontGetCapHeight", "10.5", _cTFontGetCapHeightErr)
	}
	return _cTFontGetCapHeight(font), nil
}

// CTFontGetCapHeight returns the cap-height metric of the given font.
//
// It panics if CTFontGetCapHeight is unavailable at run time;
// use [TryCTFontGetCapHeight] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetCapHeight(_:)
func CTFontGetCapHeight(font CTFontRef) float64 {
	result, callErr := TryCTFontGetCapHeight(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetDescent func(font CTFontRef) float64
var _cTFontGetDescentErr error

// TryCTFontGetDescent is like [CTFontGetDescent] but returns an error
// instead of panicking if CTFontGetDescent is unavailable at run time.
func TryCTFontGetDescent(font CTFontRef) (float64, error) {
	if _cTFontGetDescent == nil {
		return 0.0, symbolCallError("CTFontGetDescent", "10.5", _cTFontGetDescentErr)
	}
	return _cTFontGetDescent(font), nil
}

// CTFontGetDescent returns the scaled font-descent metric of the given font.
//
// It panics if CTFontGetDescent is unavailable at run time;
// use [TryCTFontGetDescent] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetDescent(_:)
func CTFontGetDescent(font CTFontRef) float64 {
	result, callErr := TryCTFontGetDescent(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetGlyphCount func(font CTFontRef) int
var _cTFontGetGlyphCountErr error

// TryCTFontGetGlyphCount is like [CTFontGetGlyphCount] but returns an error
// instead of panicking if CTFontGetGlyphCount is unavailable at run time.
func TryCTFontGetGlyphCount(font CTFontRef) (int, error) {
	if _cTFontGetGlyphCount == nil {
		return 0, symbolCallError("CTFontGetGlyphCount", "10.5", _cTFontGetGlyphCountErr)
	}
	return _cTFontGetGlyphCount(font), nil
}

// CTFontGetGlyphCount returns the number of glyphs of the given font.
//
// It panics if CTFontGetGlyphCount is unavailable at run time;
// use [TryCTFontGetGlyphCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetGlyphCount(_:)
func CTFontGetGlyphCount(font CTFontRef) int {
	result, callErr := TryCTFontGetGlyphCount(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetGlyphWithName func(font CTFontRef, glyphName corefoundation.CFStringRef) uint16
var _cTFontGetGlyphWithNameErr error

// TryCTFontGetGlyphWithName is like [CTFontGetGlyphWithName] but returns an error
// instead of panicking if CTFontGetGlyphWithName is unavailable at run time.
func TryCTFontGetGlyphWithName(font CTFontRef, glyphName corefoundation.CFStringRef) (uint16, error) {
	if _cTFontGetGlyphWithName == nil {
		return 0, symbolCallError("CTFontGetGlyphWithName", "10.5", _cTFontGetGlyphWithNameErr)
	}
	return _cTFontGetGlyphWithName(font, glyphName), nil
}

// CTFontGetGlyphWithName returns the glyph for the specified name.
//
// It panics if CTFontGetGlyphWithName is unavailable at run time;
// use [TryCTFontGetGlyphWithName] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetGlyphWithName(_:_:)
func CTFontGetGlyphWithName(font CTFontRef, glyphName corefoundation.CFStringRef) uint16 {
	result, callErr := TryCTFontGetGlyphWithName(font, glyphName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetGlyphsForCharacters func(font CTFontRef, characters *uint16, glyphs unsafe.Pointer, count int) bool
var _cTFontGetGlyphsForCharactersErr error

// TryCTFontGetGlyphsForCharacters is like [CTFontGetGlyphsForCharacters] but returns an error
// instead of panicking if CTFontGetGlyphsForCharacters is unavailable at run time.
func TryCTFontGetGlyphsForCharacters(font CTFontRef, characters *uint16, glyphs unsafe.Pointer, count int) (bool, error) {
	if _cTFontGetGlyphsForCharacters == nil {
		return false, symbolCallError("CTFontGetGlyphsForCharacters", "10.5", _cTFontGetGlyphsForCharactersErr)
	}
	return _cTFontGetGlyphsForCharacters(font, characters, glyphs, count), nil
}

// CTFontGetGlyphsForCharacters performs basic character-to-glyph mapping.
//
// It panics if CTFontGetGlyphsForCharacters is unavailable at run time;
// use [TryCTFontGetGlyphsForCharacters] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetGlyphsForCharacters(_:_:_:_:)
func CTFontGetGlyphsForCharacters(font CTFontRef, characters *uint16, glyphs unsafe.Pointer, count int) bool {
	result, callErr := TryCTFontGetGlyphsForCharacters(font, characters, glyphs, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetLeading func(font CTFontRef) float64
var _cTFontGetLeadingErr error

// TryCTFontGetLeading is like [CTFontGetLeading] but returns an error
// instead of panicking if CTFontGetLeading is unavailable at run time.
func TryCTFontGetLeading(font CTFontRef) (float64, error) {
	if _cTFontGetLeading == nil {
		return 0.0, symbolCallError("CTFontGetLeading", "10.5", _cTFontGetLeadingErr)
	}
	return _cTFontGetLeading(font), nil
}

// CTFontGetLeading returns the scaled font-leading metric of the given font.
//
// It panics if CTFontGetLeading is unavailable at run time;
// use [TryCTFontGetLeading] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetLeading(_:)
func CTFontGetLeading(font CTFontRef) float64 {
	result, callErr := TryCTFontGetLeading(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetLigatureCaretPositions func(font CTFontRef, glyph uint16, positions *float64, maxPositions int) int
var _cTFontGetLigatureCaretPositionsErr error

// TryCTFontGetLigatureCaretPositions is like [CTFontGetLigatureCaretPositions] but returns an error
// instead of panicking if CTFontGetLigatureCaretPositions is unavailable at run time.
func TryCTFontGetLigatureCaretPositions(font CTFontRef, glyph uint16, positions *float64, maxPositions int) (int, error) {
	if _cTFontGetLigatureCaretPositions == nil {
		return 0, symbolCallError("CTFontGetLigatureCaretPositions", "10.5", _cTFontGetLigatureCaretPositionsErr)
	}
	return _cTFontGetLigatureCaretPositions(font, glyph, positions, maxPositions), nil
}

// CTFontGetLigatureCaretPositions returns caret positions within a glyph.
//
// It panics if CTFontGetLigatureCaretPositions is unavailable at run time;
// use [TryCTFontGetLigatureCaretPositions] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetLigatureCaretPositions(_:_:_:_:)
func CTFontGetLigatureCaretPositions(font CTFontRef, glyph uint16, positions *float64, maxPositions int) int {
	result, callErr := TryCTFontGetLigatureCaretPositions(font, glyph, positions, maxPositions)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetMatrix func(font CTFontRef) corefoundation.CGAffineTransform
var _cTFontGetMatrixErr error

// TryCTFontGetMatrix is like [CTFontGetMatrix] but returns an error
// instead of panicking if CTFontGetMatrix is unavailable at run time.
func TryCTFontGetMatrix(font CTFontRef) (corefoundation.CGAffineTransform, error) {
	if _cTFontGetMatrix == nil {
		return corefoundation.CGAffineTransform{}, symbolCallError("CTFontGetMatrix", "10.5", _cTFontGetMatrixErr)
	}
	return _cTFontGetMatrix(font), nil
}

// CTFontGetMatrix returns the transformation matrix of the given font.
//
// It panics if CTFontGetMatrix is unavailable at run time;
// use [TryCTFontGetMatrix] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetMatrix(_:)
func CTFontGetMatrix(font CTFontRef) corefoundation.CGAffineTransform {
	result, callErr := TryCTFontGetMatrix(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetOpticalBoundsForGlyphs func(font CTFontRef, glyphs unsafe.Pointer, boundingRects *corefoundation.CGRect, count int, options uint) corefoundation.CGRect
var _cTFontGetOpticalBoundsForGlyphsErr error

// TryCTFontGetOpticalBoundsForGlyphs is like [CTFontGetOpticalBoundsForGlyphs] but returns an error
// instead of panicking if CTFontGetOpticalBoundsForGlyphs is unavailable at run time.
func TryCTFontGetOpticalBoundsForGlyphs(font CTFontRef, glyphs unsafe.Pointer, boundingRects *corefoundation.CGRect, count int, options uint) (corefoundation.CGRect, error) {
	if _cTFontGetOpticalBoundsForGlyphs == nil {
		return corefoundation.CGRect{}, symbolCallError("CTFontGetOpticalBoundsForGlyphs", "10.8", _cTFontGetOpticalBoundsForGlyphsErr)
	}
	return _cTFontGetOpticalBoundsForGlyphs(font, glyphs, boundingRects, count, options), nil
}

// CTFontGetOpticalBoundsForGlyphs calculates the optical bounds for an array of glyphs and returns the overall optical bounds for the run.
//
// It panics if CTFontGetOpticalBoundsForGlyphs is unavailable at run time;
// use [TryCTFontGetOpticalBoundsForGlyphs] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetOpticalBoundsForGlyphs(_:_:_:_:_:)
func CTFontGetOpticalBoundsForGlyphs(font CTFontRef, glyphs unsafe.Pointer, boundingRects *corefoundation.CGRect, count int, options uint) corefoundation.CGRect {
	result, callErr := TryCTFontGetOpticalBoundsForGlyphs(font, glyphs, boundingRects, count, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetPlatformFont func(font CTFontRef, attributes *CTFontDescriptorRef) ATSFontRef
var _cTFontGetPlatformFontErr error

// TryCTFontGetPlatformFont is like [CTFontGetPlatformFont] but returns an error
// instead of panicking if CTFontGetPlatformFont is unavailable at run time.
func TryCTFontGetPlatformFont(font CTFontRef, attributes *CTFontDescriptorRef) (ATSFontRef, error) {
	if _cTFontGetPlatformFont == nil {
		return *new(ATSFontRef), symbolCallError("CTFontGetPlatformFont", "10.5", _cTFontGetPlatformFontErr)
	}
	return _cTFontGetPlatformFont(font, attributes), nil
}

// CTFontGetPlatformFont returns an ATS font reference and attributes.
//
// It panics if CTFontGetPlatformFont is unavailable at run time;
// use [TryCTFontGetPlatformFont] to get an error instead.
//
// Deprecated: Deprecated since macOS 11.0. ATS is deprecated
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetPlatformFont(_:_:)
func CTFontGetPlatformFont(font CTFontRef, attributes *CTFontDescriptorRef) ATSFontRef {
	result, callErr := TryCTFontGetPlatformFont(font, attributes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetSize func(font CTFontRef) float64
var _cTFontGetSizeErr error

// TryCTFontGetSize is like [CTFontGetSize] but returns an error
// instead of panicking if CTFontGetSize is unavailable at run time.
func TryCTFontGetSize(font CTFontRef) (float64, error) {
	if _cTFontGetSize == nil {
		return 0.0, symbolCallError("CTFontGetSize", "10.5", _cTFontGetSizeErr)
	}
	return _cTFontGetSize(font), nil
}

// CTFontGetSize returns the point size of the given font.
//
// It panics if CTFontGetSize is unavailable at run time;
// use [TryCTFontGetSize] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetSize(_:)
func CTFontGetSize(font CTFontRef) float64 {
	result, callErr := TryCTFontGetSize(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetSlantAngle func(font CTFontRef) float64
var _cTFontGetSlantAngleErr error

// TryCTFontGetSlantAngle is like [CTFontGetSlantAngle] but returns an error
// instead of panicking if CTFontGetSlantAngle is unavailable at run time.
func TryCTFontGetSlantAngle(font CTFontRef) (float64, error) {
	if _cTFontGetSlantAngle == nil {
		return 0.0, symbolCallError("CTFontGetSlantAngle", "10.5", _cTFontGetSlantAngleErr)
	}
	return _cTFontGetSlantAngle(font), nil
}

// CTFontGetSlantAngle returns the slant angle of the given font.
//
// It panics if CTFontGetSlantAngle is unavailable at run time;
// use [TryCTFontGetSlantAngle] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetSlantAngle(_:)
func CTFontGetSlantAngle(font CTFontRef) float64 {
	result, callErr := TryCTFontGetSlantAngle(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetStringEncoding func(font CTFontRef) uint32
var _cTFontGetStringEncodingErr error

// TryCTFontGetStringEncoding is like [CTFontGetStringEncoding] but returns an error
// instead of panicking if CTFontGetStringEncoding is unavailable at run time.
func TryCTFontGetStringEncoding(font CTFontRef) (uint32, error) {
	if _cTFontGetStringEncoding == nil {
		return 0, symbolCallError("CTFontGetStringEncoding", "10.5", _cTFontGetStringEncodingErr)
	}
	return _cTFontGetStringEncoding(font), nil
}

// CTFontGetStringEncoding returns the best string encoding for legacy format support.
//
// It panics if CTFontGetStringEncoding is unavailable at run time;
// use [TryCTFontGetStringEncoding] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetStringEncoding(_:)
func CTFontGetStringEncoding(font CTFontRef) uint32 {
	result, callErr := TryCTFontGetStringEncoding(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetSymbolicTraits func(font CTFontRef) CTFontSymbolicTraits
var _cTFontGetSymbolicTraitsErr error

// TryCTFontGetSymbolicTraits is like [CTFontGetSymbolicTraits] but returns an error
// instead of panicking if CTFontGetSymbolicTraits is unavailable at run time.
func TryCTFontGetSymbolicTraits(font CTFontRef) (CTFontSymbolicTraits, error) {
	if _cTFontGetSymbolicTraits == nil {
		return *new(CTFontSymbolicTraits), symbolCallError("CTFontGetSymbolicTraits", "10.5", _cTFontGetSymbolicTraitsErr)
	}
	return _cTFontGetSymbolicTraits(font), nil
}

// CTFontGetSymbolicTraits returns the symbolic traits of the given font.
//
// It panics if CTFontGetSymbolicTraits is unavailable at run time;
// use [TryCTFontGetSymbolicTraits] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetSymbolicTraits(_:)
func CTFontGetSymbolicTraits(font CTFontRef) CTFontSymbolicTraits {
	result, callErr := TryCTFontGetSymbolicTraits(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetTypeID func() uint
var _cTFontGetTypeIDErr error

// TryCTFontGetTypeID is like [CTFontGetTypeID] but returns an error
// instead of panicking if CTFontGetTypeID is unavailable at run time.
func TryCTFontGetTypeID() (uint, error) {
	if _cTFontGetTypeID == nil {
		return 0, symbolCallError("CTFontGetTypeID", "10.5", _cTFontGetTypeIDErr)
	}
	return _cTFontGetTypeID(), nil
}

// CTFontGetTypeID returns the type identifier for Core Text font references.
//
// It panics if CTFontGetTypeID is unavailable at run time;
// use [TryCTFontGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetTypeID()
func CTFontGetTypeID() uint {
	result, callErr := TryCTFontGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetTypographicBoundsForAdaptiveImageProvider func(font CTFontRef, provider CTAdaptiveImageProvidingObject) corefoundation.CGRect
var _cTFontGetTypographicBoundsForAdaptiveImageProviderErr error

// TryCTFontGetTypographicBoundsForAdaptiveImageProvider is like [CTFontGetTypographicBoundsForAdaptiveImageProvider] but returns an error
// instead of panicking if CTFontGetTypographicBoundsForAdaptiveImageProvider is unavailable at run time.
func TryCTFontGetTypographicBoundsForAdaptiveImageProvider(font CTFontRef, provider CTAdaptiveImageProvidingObject) (corefoundation.CGRect, error) {
	if _cTFontGetTypographicBoundsForAdaptiveImageProvider == nil {
		return corefoundation.CGRect{}, symbolCallError("CTFontGetTypographicBoundsForAdaptiveImageProvider", "15.0", _cTFontGetTypographicBoundsForAdaptiveImageProviderErr)
	}
	return _cTFontGetTypographicBoundsForAdaptiveImageProvider(font, provider), nil
}

// CTFontGetTypographicBoundsForAdaptiveImageProvider.
//
// It panics if CTFontGetTypographicBoundsForAdaptiveImageProvider is unavailable at run time;
// use [TryCTFontGetTypographicBoundsForAdaptiveImageProvider] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetTypographicBoundsForAdaptiveImageProvider(_:_:)
func CTFontGetTypographicBoundsForAdaptiveImageProvider(font CTFontRef, provider CTAdaptiveImageProvidingObject) corefoundation.CGRect {
	result, callErr := TryCTFontGetTypographicBoundsForAdaptiveImageProvider(font, provider)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetUIFontType func(font CTFontRef) CTFontUIFontType
var _cTFontGetUIFontTypeErr error

// TryCTFontGetUIFontType is like [CTFontGetUIFontType] but returns an error
// instead of panicking if CTFontGetUIFontType is unavailable at run time.
func TryCTFontGetUIFontType(font CTFontRef) (CTFontUIFontType, error) {
	if _cTFontGetUIFontType == nil {
		return *new(CTFontUIFontType), symbolCallError("CTFontGetUIFontType", "10.15", _cTFontGetUIFontTypeErr)
	}
	return _cTFontGetUIFontType(font), nil
}

// CTFontGetUIFontType.
//
// It panics if CTFontGetUIFontType is unavailable at run time;
// use [TryCTFontGetUIFontType] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetUIFontType(_:)
func CTFontGetUIFontType(font CTFontRef) CTFontUIFontType {
	result, callErr := TryCTFontGetUIFontType(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetUnderlinePosition func(font CTFontRef) float64
var _cTFontGetUnderlinePositionErr error

// TryCTFontGetUnderlinePosition is like [CTFontGetUnderlinePosition] but returns an error
// instead of panicking if CTFontGetUnderlinePosition is unavailable at run time.
func TryCTFontGetUnderlinePosition(font CTFontRef) (float64, error) {
	if _cTFontGetUnderlinePosition == nil {
		return 0.0, symbolCallError("CTFontGetUnderlinePosition", "10.5", _cTFontGetUnderlinePositionErr)
	}
	return _cTFontGetUnderlinePosition(font), nil
}

// CTFontGetUnderlinePosition returns the scaled underline position of the given font.
//
// It panics if CTFontGetUnderlinePosition is unavailable at run time;
// use [TryCTFontGetUnderlinePosition] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetUnderlinePosition(_:)
func CTFontGetUnderlinePosition(font CTFontRef) float64 {
	result, callErr := TryCTFontGetUnderlinePosition(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetUnderlineThickness func(font CTFontRef) float64
var _cTFontGetUnderlineThicknessErr error

// TryCTFontGetUnderlineThickness is like [CTFontGetUnderlineThickness] but returns an error
// instead of panicking if CTFontGetUnderlineThickness is unavailable at run time.
func TryCTFontGetUnderlineThickness(font CTFontRef) (float64, error) {
	if _cTFontGetUnderlineThickness == nil {
		return 0.0, symbolCallError("CTFontGetUnderlineThickness", "10.5", _cTFontGetUnderlineThicknessErr)
	}
	return _cTFontGetUnderlineThickness(font), nil
}

// CTFontGetUnderlineThickness returns the scaled underline-thickness metric of the given font.
//
// It panics if CTFontGetUnderlineThickness is unavailable at run time;
// use [TryCTFontGetUnderlineThickness] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetUnderlineThickness(_:)
func CTFontGetUnderlineThickness(font CTFontRef) float64 {
	result, callErr := TryCTFontGetUnderlineThickness(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetUnitsPerEm func(font CTFontRef) uint32
var _cTFontGetUnitsPerEmErr error

// TryCTFontGetUnitsPerEm is like [CTFontGetUnitsPerEm] but returns an error
// instead of panicking if CTFontGetUnitsPerEm is unavailable at run time.
func TryCTFontGetUnitsPerEm(font CTFontRef) (uint32, error) {
	if _cTFontGetUnitsPerEm == nil {
		return 0, symbolCallError("CTFontGetUnitsPerEm", "10.5", _cTFontGetUnitsPerEmErr)
	}
	return _cTFontGetUnitsPerEm(font), nil
}

// CTFontGetUnitsPerEm returns the units-per-em metric of the given font.
//
// It panics if CTFontGetUnitsPerEm is unavailable at run time;
// use [TryCTFontGetUnitsPerEm] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetUnitsPerEm(_:)
func CTFontGetUnitsPerEm(font CTFontRef) uint32 {
	result, callErr := TryCTFontGetUnitsPerEm(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetVerticalTranslationsForGlyphs func(font CTFontRef, glyphs unsafe.Pointer, translations *corefoundation.CGSize, count int)
var _cTFontGetVerticalTranslationsForGlyphsErr error

// TryCTFontGetVerticalTranslationsForGlyphs is like [CTFontGetVerticalTranslationsForGlyphs] but returns an error
// instead of panicking if CTFontGetVerticalTranslationsForGlyphs is unavailable at run time.
func TryCTFontGetVerticalTranslationsForGlyphs(font CTFontRef, glyphs unsafe.Pointer, translations *corefoundation.CGSize, count int) error {
	if _cTFontGetVerticalTranslationsForGlyphs == nil {
		return symbolCallError("CTFontGetVerticalTranslationsForGlyphs", "10.5", _cTFontGetVerticalTranslationsForGlyphsErr)
	}
	_cTFontGetVerticalTranslationsForGlyphs(font, glyphs, translations, count)
	return nil
}

// CTFontGetVerticalTranslationsForGlyphs calculates the offset from the default (horizontal) origin to the vertical origin for an array of glyphs.
//
// It panics if CTFontGetVerticalTranslationsForGlyphs is unavailable at run time;
// use [TryCTFontGetVerticalTranslationsForGlyphs] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetVerticalTranslationsForGlyphs(_:_:_:_:)
func CTFontGetVerticalTranslationsForGlyphs(font CTFontRef, glyphs unsafe.Pointer, translations *corefoundation.CGSize, count int) {
	if callErr := TryCTFontGetVerticalTranslationsForGlyphs(font, glyphs, translations, count); callErr != nil {
		panic(callErr)
	}
}

var _cTFontGetXHeight func(font CTFontRef) float64
var _cTFontGetXHeightErr error

// TryCTFontGetXHeight is like [CTFontGetXHeight] but returns an error
// instead of panicking if CTFontGetXHeight is unavailable at run time.
func TryCTFontGetXHeight(font CTFontRef) (float64, error) {
	if _cTFontGetXHeight == nil {
		return 0.0, symbolCallError("CTFontGetXHeight", "10.5", _cTFontGetXHeightErr)
	}
	return _cTFontGetXHeight(font), nil
}

// CTFontGetXHeight returns the x-height metric of the given font.
//
// It panics if CTFontGetXHeight is unavailable at run time;
// use [TryCTFontGetXHeight] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetXHeight(_:)
func CTFontGetXHeight(font CTFontRef) float64 {
	result, callErr := TryCTFontGetXHeight(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontHasTable func(font CTFontRef, tag CTFontTableTag) bool
var _cTFontHasTableErr error

// TryCTFontHasTable is like [CTFontHasTable] but returns an error
// instead of panicking if CTFontHasTable is unavailable at run time.
func TryCTFontHasTable(font CTFontRef, tag CTFontTableTag) (bool, error) {
	if _cTFontHasTable == nil {
		return false, symbolCallError("CTFontHasTable", "10.15", _cTFontHasTableErr)
	}
	return _cTFontHasTable(font, tag), nil
}

// CTFontHasTable.
//
// It panics if CTFontHasTable is unavailable at run time;
// use [TryCTFontHasTable] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontHasTable(_:_:)
func CTFontHasTable(font CTFontRef, tag CTFontTableTag) bool {
	result, callErr := TryCTFontHasTable(font, tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontManagerCompareFontFamilyNames func(family1 unsafe.Pointer, family2 unsafe.Pointer, context unsafe.Pointer) corefoundation.CFComparisonResult
var _cTFontManagerCompareFontFamilyNamesErr error

// TryCTFontManagerCompareFontFamilyNames is like [CTFontManagerCompareFontFamilyNames] but returns an error
// instead of panicking if CTFontManagerCompareFontFamilyNames is unavailable at run time.
func TryCTFontManagerCompareFontFamilyNames(family1 unsafe.Pointer, family2 unsafe.Pointer, context unsafe.Pointer) (corefoundation.CFComparisonResult, error) {
	if _cTFontManagerCompareFontFamilyNames == nil {
		return *new(corefoundation.CFComparisonResult), symbolCallError("CTFontManagerCompareFontFamilyNames", "10.6", _cTFontManagerCompareFontFamilyNamesErr)
	}
	return _cTFontManagerCompareFontFamilyNames(family1, family2, context), nil
}

// CTFontManagerCompareFontFamilyNames a comparator function to compare font family names and sort them according to Apple guidelines.
//
// It panics if CTFontManagerCompareFontFamilyNames is unavailable at run time;
// use [TryCTFontManagerCompareFontFamilyNames] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerCompareFontFamilyNames(_:_:_:)
func CTFontManagerCompareFontFamilyNames(family1 unsafe.Pointer, family2 unsafe.Pointer, context unsafe.Pointer) corefoundation.CFComparisonResult {
	result, callErr := TryCTFontManagerCompareFontFamilyNames(family1, family2, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontManagerCopyAvailableFontFamilyNames func() corefoundation.CFArrayRef
var _cTFontManagerCopyAvailableFontFamilyNamesErr error

// TryCTFontManagerCopyAvailableFontFamilyNames is like [CTFontManagerCopyAvailableFontFamilyNames] but returns an error
// instead of panicking if CTFontManagerCopyAvailableFontFamilyNames is unavailable at run time.
func TryCTFontManagerCopyAvailableFontFamilyNames() (corefoundation.CFArrayRef, error) {
	if _cTFontManagerCopyAvailableFontFamilyNames == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontManagerCopyAvailableFontFamilyNames", "10.6", _cTFontManagerCopyAvailableFontFamilyNamesErr)
	}
	return _cTFontManagerCopyAvailableFontFamilyNames(), nil
}

// CTFontManagerCopyAvailableFontFamilyNames returns an array of visible font family names sorted for user interface display.
//
// It panics if CTFontManagerCopyAvailableFontFamilyNames is unavailable at run time;
// use [TryCTFontManagerCopyAvailableFontFamilyNames] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerCopyAvailableFontFamilyNames()
func CTFontManagerCopyAvailableFontFamilyNames() corefoundation.CFArrayRef {
	result, callErr := TryCTFontManagerCopyAvailableFontFamilyNames()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontManagerCopyAvailableFontURLs func() corefoundation.CFArrayRef
var _cTFontManagerCopyAvailableFontURLsErr error

// TryCTFontManagerCopyAvailableFontURLs is like [CTFontManagerCopyAvailableFontURLs] but returns an error
// instead of panicking if CTFontManagerCopyAvailableFontURLs is unavailable at run time.
func TryCTFontManagerCopyAvailableFontURLs() (corefoundation.CFArrayRef, error) {
	if _cTFontManagerCopyAvailableFontURLs == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontManagerCopyAvailableFontURLs", "10.6", _cTFontManagerCopyAvailableFontURLsErr)
	}
	return _cTFontManagerCopyAvailableFontURLs(), nil
}

// CTFontManagerCopyAvailableFontURLs returns an array of font URLs.
//
// It panics if CTFontManagerCopyAvailableFontURLs is unavailable at run time;
// use [TryCTFontManagerCopyAvailableFontURLs] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerCopyAvailableFontURLs()
func CTFontManagerCopyAvailableFontURLs() corefoundation.CFArrayRef {
	result, callErr := TryCTFontManagerCopyAvailableFontURLs()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontManagerCopyAvailablePostScriptNames func() corefoundation.CFArrayRef
var _cTFontManagerCopyAvailablePostScriptNamesErr error

// TryCTFontManagerCopyAvailablePostScriptNames is like [CTFontManagerCopyAvailablePostScriptNames] but returns an error
// instead of panicking if CTFontManagerCopyAvailablePostScriptNames is unavailable at run time.
func TryCTFontManagerCopyAvailablePostScriptNames() (corefoundation.CFArrayRef, error) {
	if _cTFontManagerCopyAvailablePostScriptNames == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontManagerCopyAvailablePostScriptNames", "10.6", _cTFontManagerCopyAvailablePostScriptNamesErr)
	}
	return _cTFontManagerCopyAvailablePostScriptNames(), nil
}

// CTFontManagerCopyAvailablePostScriptNames returns an array of unique PostScript font names for the fonts.
//
// It panics if CTFontManagerCopyAvailablePostScriptNames is unavailable at run time;
// use [TryCTFontManagerCopyAvailablePostScriptNames] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerCopyAvailablePostScriptNames()
func CTFontManagerCopyAvailablePostScriptNames() corefoundation.CFArrayRef {
	result, callErr := TryCTFontManagerCopyAvailablePostScriptNames()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontManagerCreateFontDescriptorFromData func(data corefoundation.CFDataRef) CTFontDescriptorRef
var _cTFontManagerCreateFontDescriptorFromDataErr error

// TryCTFontManagerCreateFontDescriptorFromData is like [CTFontManagerCreateFontDescriptorFromData] but returns an error
// instead of panicking if CTFontManagerCreateFontDescriptorFromData is unavailable at run time.
func TryCTFontManagerCreateFontDescriptorFromData(data corefoundation.CFDataRef) (CTFontDescriptorRef, error) {
	if _cTFontManagerCreateFontDescriptorFromData == nil {
		return *new(CTFontDescriptorRef), symbolCallError("CTFontManagerCreateFontDescriptorFromData", "10.7", _cTFontManagerCreateFontDescriptorFromDataErr)
	}
	return _cTFontManagerCreateFontDescriptorFromData(data), nil
}

// CTFontManagerCreateFontDescriptorFromData creates a font descriptor representing the font in the supplied data.
//
// It panics if CTFontManagerCreateFontDescriptorFromData is unavailable at run time;
// use [TryCTFontManagerCreateFontDescriptorFromData] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerCreateFontDescriptorFromData(_:)
func CTFontManagerCreateFontDescriptorFromData(data corefoundation.CFDataRef) CTFontDescriptorRef {
	result, callErr := TryCTFontManagerCreateFontDescriptorFromData(data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontManagerCreateFontDescriptorsFromData func(data corefoundation.CFDataRef) corefoundation.CFArrayRef
var _cTFontManagerCreateFontDescriptorsFromDataErr error

// TryCTFontManagerCreateFontDescriptorsFromData is like [CTFontManagerCreateFontDescriptorsFromData] but returns an error
// instead of panicking if CTFontManagerCreateFontDescriptorsFromData is unavailable at run time.
func TryCTFontManagerCreateFontDescriptorsFromData(data corefoundation.CFDataRef) (corefoundation.CFArrayRef, error) {
	if _cTFontManagerCreateFontDescriptorsFromData == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontManagerCreateFontDescriptorsFromData", "10.13", _cTFontManagerCreateFontDescriptorsFromDataErr)
	}
	return _cTFontManagerCreateFontDescriptorsFromData(data), nil
}

// CTFontManagerCreateFontDescriptorsFromData creates an array of font descriptors for the fonts in the supplied data.
//
// It panics if CTFontManagerCreateFontDescriptorsFromData is unavailable at run time;
// use [TryCTFontManagerCreateFontDescriptorsFromData] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerCreateFontDescriptorsFromData(_:)
func CTFontManagerCreateFontDescriptorsFromData(data corefoundation.CFDataRef) corefoundation.CFArrayRef {
	result, callErr := TryCTFontManagerCreateFontDescriptorsFromData(data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontManagerCreateFontDescriptorsFromURL func(fileURL corefoundation.CFURLRef) corefoundation.CFArrayRef
var _cTFontManagerCreateFontDescriptorsFromURLErr error

// TryCTFontManagerCreateFontDescriptorsFromURL is like [CTFontManagerCreateFontDescriptorsFromURL] but returns an error
// instead of panicking if CTFontManagerCreateFontDescriptorsFromURL is unavailable at run time.
func TryCTFontManagerCreateFontDescriptorsFromURL(fileURL corefoundation.CFURLRef) (corefoundation.CFArrayRef, error) {
	if _cTFontManagerCreateFontDescriptorsFromURL == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFontManagerCreateFontDescriptorsFromURL", "10.6", _cTFontManagerCreateFontDescriptorsFromURLErr)
	}
	return _cTFontManagerCreateFontDescriptorsFromURL(fileURL), nil
}

// CTFontManagerCreateFontDescriptorsFromURL returns an array of font descriptors representing each of the fonts in the specified URL.
//
// It panics if CTFontManagerCreateFontDescriptorsFromURL is unavailable at run time;
// use [TryCTFontManagerCreateFontDescriptorsFromURL] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerCreateFontDescriptorsFromURL(_:)
func CTFontManagerCreateFontDescriptorsFromURL(fileURL corefoundation.CFURLRef) corefoundation.CFArrayRef {
	result, callErr := TryCTFontManagerCreateFontDescriptorsFromURL(fileURL)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontManagerCreateFontRequestRunLoopSource func(sourceOrder int, createMatchesCallback corefoundation.CFArrayRef) corefoundation.CFRunLoopSourceRef
var _cTFontManagerCreateFontRequestRunLoopSourceErr error

// TryCTFontManagerCreateFontRequestRunLoopSource is like [CTFontManagerCreateFontRequestRunLoopSource] but returns an error
// instead of panicking if CTFontManagerCreateFontRequestRunLoopSource is unavailable at run time.
func TryCTFontManagerCreateFontRequestRunLoopSource(sourceOrder int, createMatchesCallback corefoundation.CFArrayRef) (corefoundation.CFRunLoopSourceRef, error) {
	if _cTFontManagerCreateFontRequestRunLoopSource == nil {
		return *new(corefoundation.CFRunLoopSourceRef), symbolCallError("CTFontManagerCreateFontRequestRunLoopSource", "10.6", _cTFontManagerCreateFontRequestRunLoopSourceErr)
	}
	return _cTFontManagerCreateFontRequestRunLoopSource(sourceOrder, createMatchesCallback), nil
}

// CTFontManagerCreateFontRequestRunLoopSource creates a reference to a run loop source used to convey font requests from the Font Manager.
//
// It panics if CTFontManagerCreateFontRequestRunLoopSource is unavailable at run time;
// use [TryCTFontManagerCreateFontRequestRunLoopSource] to get an error instead.
//
// Deprecated: Deprecated since macOS 11.0. This functionality will be removed in a future release
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerCreateFontRequestRunLoopSource(_:_:)
func CTFontManagerCreateFontRequestRunLoopSource(sourceOrder int, createMatchesCallback corefoundation.CFArrayRef) corefoundation.CFRunLoopSourceRef {
	result, callErr := TryCTFontManagerCreateFontRequestRunLoopSource(sourceOrder, createMatchesCallback)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontManagerEnableFontDescriptors func(descriptors corefoundation.CFArrayRef, enable bool)
var _cTFontManagerEnableFontDescriptorsErr error

// TryCTFontManagerEnableFontDescriptors is like [CTFontManagerEnableFontDescriptors] but returns an error
// instead of panicking if CTFontManagerEnableFontDescriptors is unavailable at run time.
func TryCTFontManagerEnableFontDescriptors(descriptors corefoundation.CFArrayRef, enable bool) error {
	if _cTFontManagerEnableFontDescriptors == nil {
		return symbolCallError("CTFontManagerEnableFontDescriptors", "10.6", _cTFontManagerEnableFontDescriptorsErr)
	}
	_cTFontManagerEnableFontDescriptors(descriptors, enable)
	return nil
}

// CTFontManagerEnableFontDescriptors enables or disables the matching font descriptors for font descriptor matching.
//
// It panics if CTFontManagerEnableFontDescriptors is unavailable at run time;
// use [TryCTFontManagerEnableFontDescriptors] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerEnableFontDescriptors(_:_:)
func CTFontManagerEnableFontDescriptors(descriptors corefoundation.CFArrayRef, enable bool) {
	if callErr := TryCTFontManagerEnableFontDescriptors(descriptors, enable); callErr != nil {
		panic(callErr)
	}
}

var _cTFontManagerGetAutoActivationSetting func(bundleIdentifier corefoundation.CFStringRef) CTFontManagerAutoActivationSetting
var _cTFontManagerGetAutoActivationSettingErr error

// TryCTFontManagerGetAutoActivationSetting is like [CTFontManagerGetAutoActivationSetting] but returns an error
// instead of panicking if CTFontManagerGetAutoActivationSetting is unavailable at run time.
func TryCTFontManagerGetAutoActivationSetting(bundleIdentifier corefoundation.CFStringRef) (CTFontManagerAutoActivationSetting, error) {
	if _cTFontManagerGetAutoActivationSetting == nil {
		return *new(CTFontManagerAutoActivationSetting), symbolCallError("CTFontManagerGetAutoActivationSetting", "10.6", _cTFontManagerGetAutoActivationSettingErr)
	}
	return _cTFontManagerGetAutoActivationSetting(bundleIdentifier), nil
}

// CTFontManagerGetAutoActivationSetting gets the auto-activation setting for the specified bundle identifier.
//
// It panics if CTFontManagerGetAutoActivationSetting is unavailable at run time;
// use [TryCTFontManagerGetAutoActivationSetting] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerGetAutoActivationSetting(_:)
func CTFontManagerGetAutoActivationSetting(bundleIdentifier corefoundation.CFStringRef) CTFontManagerAutoActivationSetting {
	result, callErr := TryCTFontManagerGetAutoActivationSetting(bundleIdentifier)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontManagerGetScopeForURL func(fontURL corefoundation.CFURLRef) CTFontManagerScope
var _cTFontManagerGetScopeForURLErr error

// TryCTFontManagerGetScopeForURL is like [CTFontManagerGetScopeForURL] but returns an error
// instead of panicking if CTFontManagerGetScopeForURL is unavailable at run time.
func TryCTFontManagerGetScopeForURL(fontURL corefoundation.CFURLRef) (CTFontManagerScope, error) {
	if _cTFontManagerGetScopeForURL == nil {
		return *new(CTFontManagerScope), symbolCallError("CTFontManagerGetScopeForURL", "10.6", _cTFontManagerGetScopeForURLErr)
	}
	return _cTFontManagerGetScopeForURL(fontURL), nil
}

// CTFontManagerGetScopeForURL returns the registration scope of the specified URL.
//
// It panics if CTFontManagerGetScopeForURL is unavailable at run time;
// use [TryCTFontManagerGetScopeForURL] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerGetScopeForURL(_:)
func CTFontManagerGetScopeForURL(fontURL corefoundation.CFURLRef) CTFontManagerScope {
	result, callErr := TryCTFontManagerGetScopeForURL(fontURL)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontManagerIsSupportedFont func(fontURL corefoundation.CFURLRef) bool
var _cTFontManagerIsSupportedFontErr error

// TryCTFontManagerIsSupportedFont is like [CTFontManagerIsSupportedFont] but returns an error
// instead of panicking if CTFontManagerIsSupportedFont is unavailable at run time.
func TryCTFontManagerIsSupportedFont(fontURL corefoundation.CFURLRef) (bool, error) {
	if _cTFontManagerIsSupportedFont == nil {
		return false, symbolCallError("CTFontManagerIsSupportedFont", "10.6", _cTFontManagerIsSupportedFontErr)
	}
	return _cTFontManagerIsSupportedFont(fontURL), nil
}

// CTFontManagerIsSupportedFont determines whether a file is in a supported font format.
//
// It panics if CTFontManagerIsSupportedFont is unavailable at run time;
// use [TryCTFontManagerIsSupportedFont] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerIsSupportedFont(_:)
func CTFontManagerIsSupportedFont(fontURL corefoundation.CFURLRef) bool {
	result, callErr := TryCTFontManagerIsSupportedFont(fontURL)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontManagerRegisterFontDescriptors func(fontDescriptors corefoundation.CFArrayRef, scope CTFontManagerScope, enabled bool, registrationHandler bool)
var _cTFontManagerRegisterFontDescriptorsErr error

// TryCTFontManagerRegisterFontDescriptors is like [CTFontManagerRegisterFontDescriptors] but returns an error
// instead of panicking if CTFontManagerRegisterFontDescriptors is unavailable at run time.
func TryCTFontManagerRegisterFontDescriptors(fontDescriptors corefoundation.CFArrayRef, scope CTFontManagerScope, enabled bool, registrationHandler bool) error {
	if _cTFontManagerRegisterFontDescriptors == nil {
		return symbolCallError("CTFontManagerRegisterFontDescriptors", "10.15", _cTFontManagerRegisterFontDescriptorsErr)
	}
	_cTFontManagerRegisterFontDescriptors(fontDescriptors, scope, enabled, registrationHandler)
	return nil
}

// CTFontManagerRegisterFontDescriptors registers font descriptors with the font manager.
//
// It panics if CTFontManagerRegisterFontDescriptors is unavailable at run time;
// use [TryCTFontManagerRegisterFontDescriptors] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerRegisterFontDescriptors(_:_:_:_:)
func CTFontManagerRegisterFontDescriptors(fontDescriptors corefoundation.CFArrayRef, scope CTFontManagerScope, enabled bool, registrationHandler bool) {
	if callErr := TryCTFontManagerRegisterFontDescriptors(fontDescriptors, scope, enabled, registrationHandler); callErr != nil {
		panic(callErr)
	}
}

var _cTFontManagerRegisterFontURLs func(fontURLs corefoundation.CFArrayRef, scope CTFontManagerScope, enabled bool, registrationHandler bool)
var _cTFontManagerRegisterFontURLsErr error

// TryCTFontManagerRegisterFontURLs is like [CTFontManagerRegisterFontURLs] but returns an error
// instead of panicking if CTFontManagerRegisterFontURLs is unavailable at run time.
func TryCTFontManagerRegisterFontURLs(fontURLs corefoundation.CFArrayRef, scope CTFontManagerScope, enabled bool, registrationHandler bool) error {
	if _cTFontManagerRegisterFontURLs == nil {
		return symbolCallError("CTFontManagerRegisterFontURLs", "10.15", _cTFontManagerRegisterFontURLsErr)
	}
	_cTFontManagerRegisterFontURLs(fontURLs, scope, enabled, registrationHandler)
	return nil
}

// CTFontManagerRegisterFontURLs registers fonts from the specified font URLs with the font manager.
//
// It panics if CTFontManagerRegisterFontURLs is unavailable at run time;
// use [TryCTFontManagerRegisterFontURLs] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerRegisterFontURLs(_:_:_:_:)
func CTFontManagerRegisterFontURLs(fontURLs corefoundation.CFArrayRef, scope CTFontManagerScope, enabled bool, registrationHandler bool) {
	if callErr := TryCTFontManagerRegisterFontURLs(fontURLs, scope, enabled, registrationHandler); callErr != nil {
		panic(callErr)
	}
}

var _cTFontManagerRegisterFontsForURL func(fontURL corefoundation.CFURLRef, scope CTFontManagerScope, err *corefoundation.CFErrorRef) bool
var _cTFontManagerRegisterFontsForURLErr error

// TryCTFontManagerRegisterFontsForURL is like [CTFontManagerRegisterFontsForURL] but returns an error
// instead of panicking if CTFontManagerRegisterFontsForURL is unavailable at run time.
func TryCTFontManagerRegisterFontsForURL(fontURL corefoundation.CFURLRef, scope CTFontManagerScope, err *corefoundation.CFErrorRef) (bool, error) {
	if _cTFontManagerRegisterFontsForURL == nil {
		return false, symbolCallError("CTFontManagerRegisterFontsForURL", "10.6", _cTFontManagerRegisterFontsForURLErr)
	}
	return _cTFontManagerRegisterFontsForURL(fontURL, scope, err), nil
}

// CTFontManagerRegisterFontsForURL registers fonts from the specified font URL with the Font Manager.
//
// It panics if CTFontManagerRegisterFontsForURL is unavailable at run time;
// use [TryCTFontManagerRegisterFontsForURL] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerRegisterFontsForURL(_:_:_:)
func CTFontManagerRegisterFontsForURL(fontURL corefoundation.CFURLRef, scope CTFontManagerScope, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryCTFontManagerRegisterFontsForURL(fontURL, scope, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontManagerRegisterFontsForURLs func(fontURLs corefoundation.CFArrayRef, scope CTFontManagerScope, errors *corefoundation.CFArrayRef) bool
var _cTFontManagerRegisterFontsForURLsErr error

// TryCTFontManagerRegisterFontsForURLs is like [CTFontManagerRegisterFontsForURLs] but returns an error
// instead of panicking if CTFontManagerRegisterFontsForURLs is unavailable at run time.
func TryCTFontManagerRegisterFontsForURLs(fontURLs corefoundation.CFArrayRef, scope CTFontManagerScope, errors *corefoundation.CFArrayRef) (bool, error) {
	if _cTFontManagerRegisterFontsForURLs == nil {
		return false, symbolCallError("CTFontManagerRegisterFontsForURLs", "10.6", _cTFontManagerRegisterFontsForURLsErr)
	}
	return _cTFontManagerRegisterFontsForURLs(fontURLs, scope, errors), nil
}

// CTFontManagerRegisterFontsForURLs registers fonts from the specified array of font URLs with the Font Manager.
//
// It panics if CTFontManagerRegisterFontsForURLs is unavailable at run time;
// use [TryCTFontManagerRegisterFontsForURLs] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.15.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerRegisterFontsForURLs(_:_:_:)
func CTFontManagerRegisterFontsForURLs(fontURLs corefoundation.CFArrayRef, scope CTFontManagerScope, errors *corefoundation.CFArrayRef) bool {
	result, callErr := TryCTFontManagerRegisterFontsForURLs(fontURLs, scope, errors)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontManagerRegisterGraphicsFont func(font coregraphics.CGFont, err *corefoundation.CFErrorRef) bool
var _cTFontManagerRegisterGraphicsFontErr error

// TryCTFontManagerRegisterGraphicsFont is like [CTFontManagerRegisterGraphicsFont] but returns an error
// instead of panicking if CTFontManagerRegisterGraphicsFont is unavailable at run time.
func TryCTFontManagerRegisterGraphicsFont(font coregraphics.CGFont, err *corefoundation.CFErrorRef) (bool, error) {
	if _cTFontManagerRegisterGraphicsFont == nil {
		return false, symbolCallError("CTFontManagerRegisterGraphicsFont", "10.8", _cTFontManagerRegisterGraphicsFontErr)
	}
	return _cTFontManagerRegisterGraphicsFont(font, err), nil
}

// CTFontManagerRegisterGraphicsFont registers the specified graphics font with the font manager.
//
// It panics if CTFontManagerRegisterGraphicsFont is unavailable at run time;
// use [TryCTFontManagerRegisterGraphicsFont] to get an error instead.
//
// Deprecated: Deprecated since macOS 15.0. Use CTFontManagerCreateFontDescriptorsFromData or CTFontManagerRegisterFontsForURL
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerRegisterGraphicsFont(_:_:)
func CTFontManagerRegisterGraphicsFont(font coregraphics.CGFont, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryCTFontManagerRegisterGraphicsFont(font, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontManagerSetAutoActivationSetting func(bundleIdentifier corefoundation.CFStringRef, setting CTFontManagerAutoActivationSetting)
var _cTFontManagerSetAutoActivationSettingErr error

// TryCTFontManagerSetAutoActivationSetting is like [CTFontManagerSetAutoActivationSetting] but returns an error
// instead of panicking if CTFontManagerSetAutoActivationSetting is unavailable at run time.
func TryCTFontManagerSetAutoActivationSetting(bundleIdentifier corefoundation.CFStringRef, setting CTFontManagerAutoActivationSetting) error {
	if _cTFontManagerSetAutoActivationSetting == nil {
		return symbolCallError("CTFontManagerSetAutoActivationSetting", "10.6", _cTFontManagerSetAutoActivationSettingErr)
	}
	_cTFontManagerSetAutoActivationSetting(bundleIdentifier, setting)
	return nil
}

// CTFontManagerSetAutoActivationSetting sets the auto-activation setting for the specified bundle identifier.
//
// It panics if CTFontManagerSetAutoActivationSetting is unavailable at run time;
// use [TryCTFontManagerSetAutoActivationSetting] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerSetAutoActivationSetting(_:_:)
func CTFontManagerSetAutoActivationSetting(bundleIdentifier corefoundation.CFStringRef, setting CTFontManagerAutoActivationSetting) {
	if callErr := TryCTFontManagerSetAutoActivationSetting(bundleIdentifier, setting); callErr != nil {
		panic(callErr)
	}
}

var _cTFontManagerUnregisterFontDescriptors func(fontDescriptors corefoundation.CFArrayRef, scope CTFontManagerScope, registrationHandler bool)
var _cTFontManagerUnregisterFontDescriptorsErr error

// TryCTFontManagerUnregisterFontDescriptors is like [CTFontManagerUnregisterFontDescriptors] but returns an error
// instead of panicking if CTFontManagerUnregisterFontDescriptors is unavailable at run time.
func TryCTFontManagerUnregisterFontDescriptors(fontDescriptors corefoundation.CFArrayRef, scope CTFontManagerScope, registrationHandler bool) error {
	if _cTFontManagerUnregisterFontDescriptors == nil {
		return symbolCallError("CTFontManagerUnregisterFontDescriptors", "10.15", _cTFontManagerUnregisterFontDescriptorsErr)
	}
	_cTFontManagerUnregisterFontDescriptors(fontDescriptors, scope, registrationHandler)
	return nil
}

// CTFontManagerUnregisterFontDescriptors unregisters font descriptors with the font manager.
//
// It panics if CTFontManagerUnregisterFontDescriptors is unavailable at run time;
// use [TryCTFontManagerUnregisterFontDescriptors] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerUnregisterFontDescriptors(_:_:_:)
func CTFontManagerUnregisterFontDescriptors(fontDescriptors corefoundation.CFArrayRef, scope CTFontManagerScope, registrationHandler bool) {
	if callErr := TryCTFontManagerUnregisterFontDescriptors(fontDescriptors, scope, registrationHandler); callErr != nil {
		panic(callErr)
	}
}

var _cTFontManagerUnregisterFontURLs func(fontURLs corefoundation.CFArrayRef, scope CTFontManagerScope, registrationHandler bool)
var _cTFontManagerUnregisterFontURLsErr error

// TryCTFontManagerUnregisterFontURLs is like [CTFontManagerUnregisterFontURLs] but returns an error
// instead of panicking if CTFontManagerUnregisterFontURLs is unavailable at run time.
func TryCTFontManagerUnregisterFontURLs(fontURLs corefoundation.CFArrayRef, scope CTFontManagerScope, registrationHandler bool) error {
	if _cTFontManagerUnregisterFontURLs == nil {
		return symbolCallError("CTFontManagerUnregisterFontURLs", "10.15", _cTFontManagerUnregisterFontURLsErr)
	}
	_cTFontManagerUnregisterFontURLs(fontURLs, scope, registrationHandler)
	return nil
}

// CTFontManagerUnregisterFontURLs unregisters fonts from the specified font URLs with the font manager.
//
// It panics if CTFontManagerUnregisterFontURLs is unavailable at run time;
// use [TryCTFontManagerUnregisterFontURLs] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerUnregisterFontURLs(_:_:_:)
func CTFontManagerUnregisterFontURLs(fontURLs corefoundation.CFArrayRef, scope CTFontManagerScope, registrationHandler bool) {
	if callErr := TryCTFontManagerUnregisterFontURLs(fontURLs, scope, registrationHandler); callErr != nil {
		panic(callErr)
	}
}

var _cTFontManagerUnregisterFontsForURL func(fontURL corefoundation.CFURLRef, scope CTFontManagerScope, err *corefoundation.CFErrorRef) bool
var _cTFontManagerUnregisterFontsForURLErr error

// TryCTFontManagerUnregisterFontsForURL is like [CTFontManagerUnregisterFontsForURL] but returns an error
// instead of panicking if CTFontManagerUnregisterFontsForURL is unavailable at run time.
func TryCTFontManagerUnregisterFontsForURL(fontURL corefoundation.CFURLRef, scope CTFontManagerScope, err *corefoundation.CFErrorRef) (bool, error) {
	if _cTFontManagerUnregisterFontsForURL == nil {
		return false, symbolCallError("CTFontManagerUnregisterFontsForURL", "10.6", _cTFontManagerUnregisterFontsForURLErr)
	}
	return _cTFontManagerUnregisterFontsForURL(fontURL, scope, err), nil
}

// CTFontManagerUnregisterFontsForURL unregisters fonts from the specified font URL with the Font Manager.
//
// It panics if CTFontManagerUnregisterFontsForURL is unavailable at run time;
// use [TryCTFontManagerUnregisterFontsForURL] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerUnregisterFontsForURL(_:_:_:)
func CTFontManagerUnregisterFontsForURL(fontURL corefoundation.CFURLRef, scope CTFontManagerScope, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryCTFontManagerUnregisterFontsForURL(fontURL, scope, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontManagerUnregisterFontsForURLs func(fontURLs corefoundation.CFArrayRef, scope CTFontManagerScope, errors *corefoundation.CFArrayRef) bool
var _cTFontManagerUnregisterFontsForURLsErr error

// TryCTFontManagerUnregisterFontsForURLs is like [CTFontManagerUnregisterFontsForURLs] but returns an error
// instead of panicking if CTFontManagerUnregisterFontsForURLs is unavailable at run time.
func TryCTFontManagerUnregisterFontsForURLs(fontURLs corefoundation.CFArrayRef, scope CTFontManagerScope, errors *corefoundation.CFArrayRef) (bool, error) {
	if _cTFontManagerUnregisterFontsForURLs == nil {
		return false, symbolCallError("CTFontManagerUnregisterFontsForURLs", "10.6", _cTFontManagerUnregisterFontsForURLsErr)
	}
	return _cTFontManagerUnregisterFontsForURLs(fontURLs, scope, errors), nil
}

// CTFontManagerUnregisterFontsForURLs unregisters fonts from the specified array of font URLs with the Font Manager.
//
// It panics if CTFontManagerUnregisterFontsForURLs is unavailable at run time;
// use [TryCTFontManagerUnregisterFontsForURLs] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.15.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerUnregisterFontsForURLs(_:_:_:)
func CTFontManagerUnregisterFontsForURLs(fontURLs corefoundation.CFArrayRef, scope CTFontManagerScope, errors *corefoundation.CFArrayRef) bool {
	result, callErr := TryCTFontManagerUnregisterFontsForURLs(fontURLs, scope, errors)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontManagerUnregisterGraphicsFont func(font coregraphics.CGFont, err *corefoundation.CFErrorRef) bool
var _cTFontManagerUnregisterGraphicsFontErr error

// TryCTFontManagerUnregisterGraphicsFont is like [CTFontManagerUnregisterGraphicsFont] but returns an error
// instead of panicking if CTFontManagerUnregisterGraphicsFont is unavailable at run time.
func TryCTFontManagerUnregisterGraphicsFont(font coregraphics.CGFont, err *corefoundation.CFErrorRef) (bool, error) {
	if _cTFontManagerUnregisterGraphicsFont == nil {
		return false, symbolCallError("CTFontManagerUnregisterGraphicsFont", "10.8", _cTFontManagerUnregisterGraphicsFontErr)
	}
	return _cTFontManagerUnregisterGraphicsFont(font, err), nil
}

// CTFontManagerUnregisterGraphicsFont unregisters the specified graphics font with the font manager.
//
// It panics if CTFontManagerUnregisterGraphicsFont is unavailable at run time;
// use [TryCTFontManagerUnregisterGraphicsFont] to get an error instead.
//
// Deprecated: Deprecated since macOS 15.0. Use the API corresponding to the one used to register the font
//
// See: https://developer.apple.com/documentation/CoreText/CTFontManagerUnregisterGraphicsFont(_:_:)
func CTFontManagerUnregisterGraphicsFont(font coregraphics.CGFont, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryCTFontManagerUnregisterGraphicsFont(font, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFrameDraw func(frame CTFrameRef, context coregraphics.CGContextRef)
var _cTFrameDrawErr error

// TryCTFrameDraw is like [CTFrameDraw] but returns an error
// instead of panicking if CTFrameDraw is unavailable at run time.
func TryCTFrameDraw(frame CTFrameRef, context coregraphics.CGContextRef) error {
	if _cTFrameDraw == nil {
		return symbolCallError("CTFrameDraw", "10.5", _cTFrameDrawErr)
	}
	_cTFrameDraw(frame, context)
	return nil
}

// CTFrameDraw draws an entire frame into a context.
//
// It panics if CTFrameDraw is unavailable at run time;
// use [TryCTFrameDraw] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFrameDraw(_:_:)
func CTFrameDraw(frame CTFrameRef, context coregraphics.CGContextRef) {
	if callErr := TryCTFrameDraw(frame, context); callErr != nil {
		panic(callErr)
	}
}

var _cTFrameGetFrameAttributes func(frame CTFrameRef) corefoundation.CFDictionaryRef
var _cTFrameGetFrameAttributesErr error

// TryCTFrameGetFrameAttributes is like [CTFrameGetFrameAttributes] but returns an error
// instead of panicking if CTFrameGetFrameAttributes is unavailable at run time.
func TryCTFrameGetFrameAttributes(frame CTFrameRef) (corefoundation.CFDictionaryRef, error) {
	if _cTFrameGetFrameAttributes == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CTFrameGetFrameAttributes", "10.5", _cTFrameGetFrameAttributesErr)
	}
	return _cTFrameGetFrameAttributes(frame), nil
}

// CTFrameGetFrameAttributes returns the frame attributes used to create the frame.
//
// It panics if CTFrameGetFrameAttributes is unavailable at run time;
// use [TryCTFrameGetFrameAttributes] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFrameGetFrameAttributes(_:)
func CTFrameGetFrameAttributes(frame CTFrameRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCTFrameGetFrameAttributes(frame)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFrameGetLineOrigins func(frame CTFrameRef, range_ corefoundation.CFRange, origins *corefoundation.CGPoint)
var _cTFrameGetLineOriginsErr error

// TryCTFrameGetLineOrigins is like [CTFrameGetLineOrigins] but returns an error
// instead of panicking if CTFrameGetLineOrigins is unavailable at run time.
func TryCTFrameGetLineOrigins(frame CTFrameRef, range_ corefoundation.CFRange, origins *corefoundation.CGPoint) error {
	if _cTFrameGetLineOrigins == nil {
		return symbolCallError("CTFrameGetLineOrigins", "10.5", _cTFrameGetLineOriginsErr)
	}
	_cTFrameGetLineOrigins(frame, range_, origins)
	return nil
}

// CTFrameGetLineOrigins copies a range of line origins for a frame.
//
// It panics if CTFrameGetLineOrigins is unavailable at run time;
// use [TryCTFrameGetLineOrigins] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFrameGetLineOrigins(_:_:_:)
func CTFrameGetLineOrigins(frame CTFrameRef, range_ corefoundation.CFRange, origins *corefoundation.CGPoint) {
	if callErr := TryCTFrameGetLineOrigins(frame, range_, origins); callErr != nil {
		panic(callErr)
	}
}

var _cTFrameGetLines func(frame CTFrameRef) corefoundation.CFArrayRef
var _cTFrameGetLinesErr error

// TryCTFrameGetLines is like [CTFrameGetLines] but returns an error
// instead of panicking if CTFrameGetLines is unavailable at run time.
func TryCTFrameGetLines(frame CTFrameRef) (corefoundation.CFArrayRef, error) {
	if _cTFrameGetLines == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTFrameGetLines", "10.5", _cTFrameGetLinesErr)
	}
	return _cTFrameGetLines(frame), nil
}

// CTFrameGetLines returns an array of lines stored in the frame.
//
// It panics if CTFrameGetLines is unavailable at run time;
// use [TryCTFrameGetLines] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFrameGetLines(_:)
func CTFrameGetLines(frame CTFrameRef) corefoundation.CFArrayRef {
	result, callErr := TryCTFrameGetLines(frame)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFrameGetPath func(frame CTFrameRef) coregraphics.CGPathRef
var _cTFrameGetPathErr error

// TryCTFrameGetPath is like [CTFrameGetPath] but returns an error
// instead of panicking if CTFrameGetPath is unavailable at run time.
func TryCTFrameGetPath(frame CTFrameRef) (coregraphics.CGPathRef, error) {
	if _cTFrameGetPath == nil {
		return *new(coregraphics.CGPathRef), symbolCallError("CTFrameGetPath", "10.5", _cTFrameGetPathErr)
	}
	return _cTFrameGetPath(frame), nil
}

// CTFrameGetPath returns the path used to create the frame.
//
// It panics if CTFrameGetPath is unavailable at run time;
// use [TryCTFrameGetPath] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFrameGetPath(_:)
func CTFrameGetPath(frame CTFrameRef) coregraphics.CGPathRef {
	result, callErr := TryCTFrameGetPath(frame)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFrameGetStringRange func(frame CTFrameRef) corefoundation.CFRange
var _cTFrameGetStringRangeErr error

// TryCTFrameGetStringRange is like [CTFrameGetStringRange] but returns an error
// instead of panicking if CTFrameGetStringRange is unavailable at run time.
func TryCTFrameGetStringRange(frame CTFrameRef) (corefoundation.CFRange, error) {
	if _cTFrameGetStringRange == nil {
		return corefoundation.CFRange{}, symbolCallError("CTFrameGetStringRange", "10.5", _cTFrameGetStringRangeErr)
	}
	return _cTFrameGetStringRange(frame), nil
}

// CTFrameGetStringRange returns the range of characters originally requested to fill the frame.
//
// It panics if CTFrameGetStringRange is unavailable at run time;
// use [TryCTFrameGetStringRange] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFrameGetStringRange(_:)
func CTFrameGetStringRange(frame CTFrameRef) corefoundation.CFRange {
	result, callErr := TryCTFrameGetStringRange(frame)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFrameGetTypeID func() uint
var _cTFrameGetTypeIDErr error

// TryCTFrameGetTypeID is like [CTFrameGetTypeID] but returns an error
// instead of panicking if CTFrameGetTypeID is unavailable at run time.
func TryCTFrameGetTypeID() (uint, error) {
	if _cTFrameGetTypeID == nil {
		return 0, symbolCallError("CTFrameGetTypeID", "10.5", _cTFrameGetTypeIDErr)
	}
	return _cTFrameGetTypeID(), nil
}

// CTFrameGetTypeID returns the type identifier for the CTFrame opaque type.
//
// It panics if CTFrameGetTypeID is unavailable at run time;
// use [TryCTFrameGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFrameGetTypeID()
func CTFrameGetTypeID() uint {
	result, callErr := TryCTFrameGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFrameGetVisibleStringRange func(frame CTFrameRef) corefoundation.CFRange
var _cTFrameGetVisibleStringRangeErr error

// TryCTFrameGetVisibleStringRange is like [CTFrameGetVisibleStringRange] but returns an error
// instead of panicking if CTFrameGetVisibleStringRange is unavailable at run time.
func TryCTFrameGetVisibleStringRange(frame CTFrameRef) (corefoundation.CFRange, error) {
	if _cTFrameGetVisibleStringRange == nil {
		return corefoundation.CFRange{}, symbolCallError("CTFrameGetVisibleStringRange", "10.5", _cTFrameGetVisibleStringRangeErr)
	}
	return _cTFrameGetVisibleStringRange(frame), nil
}

// CTFrameGetVisibleStringRange returns the range of characters that actually fit in the frame.
//
// It panics if CTFrameGetVisibleStringRange is unavailable at run time;
// use [TryCTFrameGetVisibleStringRange] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFrameGetVisibleStringRange(_:)
func CTFrameGetVisibleStringRange(frame CTFrameRef) corefoundation.CFRange {
	result, callErr := TryCTFrameGetVisibleStringRange(frame)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFramesetterCreateFrame func(framesetter CTFramesetterRef, stringRange corefoundation.CFRange, path coregraphics.CGPathRef, frameAttributes corefoundation.CFDictionaryRef) CTFrameRef
var _cTFramesetterCreateFrameErr error

// TryCTFramesetterCreateFrame is like [CTFramesetterCreateFrame] but returns an error
// instead of panicking if CTFramesetterCreateFrame is unavailable at run time.
func TryCTFramesetterCreateFrame(framesetter CTFramesetterRef, stringRange corefoundation.CFRange, path coregraphics.CGPathRef, frameAttributes corefoundation.CFDictionaryRef) (CTFrameRef, error) {
	if _cTFramesetterCreateFrame == nil {
		return *new(CTFrameRef), symbolCallError("CTFramesetterCreateFrame", "10.5", _cTFramesetterCreateFrameErr)
	}
	return _cTFramesetterCreateFrame(framesetter, stringRange, path, frameAttributes), nil
}

// CTFramesetterCreateFrame creates an immutable frame using a framesetter.
//
// It panics if CTFramesetterCreateFrame is unavailable at run time;
// use [TryCTFramesetterCreateFrame] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFramesetterCreateFrame(_:_:_:_:)
func CTFramesetterCreateFrame(framesetter CTFramesetterRef, stringRange corefoundation.CFRange, path coregraphics.CGPathRef, frameAttributes corefoundation.CFDictionaryRef) CTFrameRef {
	result, callErr := TryCTFramesetterCreateFrame(framesetter, stringRange, path, frameAttributes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFramesetterCreateWithAttributedString func(attrString corefoundation.CFAttributedStringRef) CTFramesetterRef
var _cTFramesetterCreateWithAttributedStringErr error

// TryCTFramesetterCreateWithAttributedString is like [CTFramesetterCreateWithAttributedString] but returns an error
// instead of panicking if CTFramesetterCreateWithAttributedString is unavailable at run time.
func TryCTFramesetterCreateWithAttributedString(attrString corefoundation.CFAttributedStringRef) (CTFramesetterRef, error) {
	if _cTFramesetterCreateWithAttributedString == nil {
		return *new(CTFramesetterRef), symbolCallError("CTFramesetterCreateWithAttributedString", "10.5", _cTFramesetterCreateWithAttributedStringErr)
	}
	return _cTFramesetterCreateWithAttributedString(attrString), nil
}

// CTFramesetterCreateWithAttributedString creates an immutable framesetter object from an attributed string.
//
// It panics if CTFramesetterCreateWithAttributedString is unavailable at run time;
// use [TryCTFramesetterCreateWithAttributedString] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFramesetterCreateWithAttributedString(_:)
func CTFramesetterCreateWithAttributedString(attrString corefoundation.CFAttributedStringRef) CTFramesetterRef {
	result, callErr := TryCTFramesetterCreateWithAttributedString(attrString)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFramesetterCreateWithTypesetter func(typesetter CTTypesetterRef) CTFramesetterRef
var _cTFramesetterCreateWithTypesetterErr error

// TryCTFramesetterCreateWithTypesetter is like [CTFramesetterCreateWithTypesetter] but returns an error
// instead of panicking if CTFramesetterCreateWithTypesetter is unavailable at run time.
func TryCTFramesetterCreateWithTypesetter(typesetter CTTypesetterRef) (CTFramesetterRef, error) {
	if _cTFramesetterCreateWithTypesetter == nil {
		return *new(CTFramesetterRef), symbolCallError("CTFramesetterCreateWithTypesetter", "10.14", _cTFramesetterCreateWithTypesetterErr)
	}
	return _cTFramesetterCreateWithTypesetter(typesetter), nil
}

// CTFramesetterCreateWithTypesetter creates a framesetter directly from a typesetter.
//
// It panics if CTFramesetterCreateWithTypesetter is unavailable at run time;
// use [TryCTFramesetterCreateWithTypesetter] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFramesetterCreateWithTypesetter(_:)
func CTFramesetterCreateWithTypesetter(typesetter CTTypesetterRef) CTFramesetterRef {
	result, callErr := TryCTFramesetterCreateWithTypesetter(typesetter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFramesetterGetTypeID func() uint
var _cTFramesetterGetTypeIDErr error

// TryCTFramesetterGetTypeID is like [CTFramesetterGetTypeID] but returns an error
// instead of panicking if CTFramesetterGetTypeID is unavailable at run time.
func TryCTFramesetterGetTypeID() (uint, error) {
	if _cTFramesetterGetTypeID == nil {
		return 0, symbolCallError("CTFramesetterGetTypeID", "10.5", _cTFramesetterGetTypeIDErr)
	}
	return _cTFramesetterGetTypeID(), nil
}

// CTFramesetterGetTypeID returns the Core Foundation type identifier of the framesetter object.
//
// It panics if CTFramesetterGetTypeID is unavailable at run time;
// use [TryCTFramesetterGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFramesetterGetTypeID()
func CTFramesetterGetTypeID() uint {
	result, callErr := TryCTFramesetterGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFramesetterGetTypesetter func(framesetter CTFramesetterRef) CTTypesetterRef
var _cTFramesetterGetTypesetterErr error

// TryCTFramesetterGetTypesetter is like [CTFramesetterGetTypesetter] but returns an error
// instead of panicking if CTFramesetterGetTypesetter is unavailable at run time.
func TryCTFramesetterGetTypesetter(framesetter CTFramesetterRef) (CTTypesetterRef, error) {
	if _cTFramesetterGetTypesetter == nil {
		return *new(CTTypesetterRef), symbolCallError("CTFramesetterGetTypesetter", "10.5", _cTFramesetterGetTypesetterErr)
	}
	return _cTFramesetterGetTypesetter(framesetter), nil
}

// CTFramesetterGetTypesetter returns the typesetter object being used by the framesetter.
//
// It panics if CTFramesetterGetTypesetter is unavailable at run time;
// use [TryCTFramesetterGetTypesetter] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFramesetterGetTypesetter(_:)
func CTFramesetterGetTypesetter(framesetter CTFramesetterRef) CTTypesetterRef {
	result, callErr := TryCTFramesetterGetTypesetter(framesetter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFramesetterSuggestFrameSizeWithConstraints func(framesetter CTFramesetterRef, stringRange corefoundation.CFRange, frameAttributes corefoundation.CFDictionaryRef, constraints corefoundation.CGSize, fitRange *corefoundation.CFRange) corefoundation.CGSize
var _cTFramesetterSuggestFrameSizeWithConstraintsErr error

// TryCTFramesetterSuggestFrameSizeWithConstraints is like [CTFramesetterSuggestFrameSizeWithConstraints] but returns an error
// instead of panicking if CTFramesetterSuggestFrameSizeWithConstraints is unavailable at run time.
func TryCTFramesetterSuggestFrameSizeWithConstraints(framesetter CTFramesetterRef, stringRange corefoundation.CFRange, frameAttributes corefoundation.CFDictionaryRef, constraints corefoundation.CGSize, fitRange *corefoundation.CFRange) (corefoundation.CGSize, error) {
	if _cTFramesetterSuggestFrameSizeWithConstraints == nil {
		return corefoundation.CGSize{}, symbolCallError("CTFramesetterSuggestFrameSizeWithConstraints", "10.5", _cTFramesetterSuggestFrameSizeWithConstraintsErr)
	}
	return _cTFramesetterSuggestFrameSizeWithConstraints(framesetter, stringRange, frameAttributes, constraints, fitRange), nil
}

// CTFramesetterSuggestFrameSizeWithConstraints determines the frame size needed for a string range.
//
// It panics if CTFramesetterSuggestFrameSizeWithConstraints is unavailable at run time;
// use [TryCTFramesetterSuggestFrameSizeWithConstraints] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTFramesetterSuggestFrameSizeWithConstraints(_:_:_:_:_:)
func CTFramesetterSuggestFrameSizeWithConstraints(framesetter CTFramesetterRef, stringRange corefoundation.CFRange, frameAttributes corefoundation.CFDictionaryRef, constraints corefoundation.CGSize, fitRange *corefoundation.CFRange) corefoundation.CGSize {
	result, callErr := TryCTFramesetterSuggestFrameSizeWithConstraints(framesetter, stringRange, frameAttributes, constraints, fitRange)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTGetCoreTextVersion func() uint32
var _cTGetCoreTextVersionErr error

// TryCTGetCoreTextVersion is like [CTGetCoreTextVersion] but returns an error
// instead of panicking if CTGetCoreTextVersion is unavailable at run time.
func TryCTGetCoreTextVersion() (uint32, error) {
	if _cTGetCoreTextVersion == nil {
		return 0, symbolCallError("CTGetCoreTextVersion", "10.5", _cTGetCoreTextVersionErr)
	}
	return _cTGetCoreTextVersion(), nil
}

// CTGetCoreTextVersion returns the version of the Core Text framework.
//
// It panics if CTGetCoreTextVersion is unavailable at run time;
// use [TryCTGetCoreTextVersion] to get an error instead.
//
// Deprecated: Deprecated since macOS 11.0. Use -[NSProcessInfo operatingSystemVersion]
//
// See: https://developer.apple.com/documentation/CoreText/CTGetCoreTextVersion()
func CTGetCoreTextVersion() uint32 {
	result, callErr := TryCTGetCoreTextVersion()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTGlyphInfoCreateWithCharacterIdentifier func(cid uint16, collection CTCharacterCollection, baseString corefoundation.CFStringRef) CTGlyphInfoRef
var _cTGlyphInfoCreateWithCharacterIdentifierErr error

// TryCTGlyphInfoCreateWithCharacterIdentifier is like [CTGlyphInfoCreateWithCharacterIdentifier] but returns an error
// instead of panicking if CTGlyphInfoCreateWithCharacterIdentifier is unavailable at run time.
func TryCTGlyphInfoCreateWithCharacterIdentifier(cid uint16, collection CTCharacterCollection, baseString corefoundation.CFStringRef) (CTGlyphInfoRef, error) {
	if _cTGlyphInfoCreateWithCharacterIdentifier == nil {
		return *new(CTGlyphInfoRef), symbolCallError("CTGlyphInfoCreateWithCharacterIdentifier", "10.5", _cTGlyphInfoCreateWithCharacterIdentifierErr)
	}
	return _cTGlyphInfoCreateWithCharacterIdentifier(cid, collection, baseString), nil
}

// CTGlyphInfoCreateWithCharacterIdentifier creates an immutable glyph info object with a character identifier.
//
// It panics if CTGlyphInfoCreateWithCharacterIdentifier is unavailable at run time;
// use [TryCTGlyphInfoCreateWithCharacterIdentifier] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTGlyphInfoCreateWithCharacterIdentifier(_:_:_:)
func CTGlyphInfoCreateWithCharacterIdentifier(cid uint16, collection CTCharacterCollection, baseString corefoundation.CFStringRef) CTGlyphInfoRef {
	result, callErr := TryCTGlyphInfoCreateWithCharacterIdentifier(cid, collection, baseString)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTGlyphInfoCreateWithGlyph func(glyph uint16, font CTFontRef, baseString corefoundation.CFStringRef) CTGlyphInfoRef
var _cTGlyphInfoCreateWithGlyphErr error

// TryCTGlyphInfoCreateWithGlyph is like [CTGlyphInfoCreateWithGlyph] but returns an error
// instead of panicking if CTGlyphInfoCreateWithGlyph is unavailable at run time.
func TryCTGlyphInfoCreateWithGlyph(glyph uint16, font CTFontRef, baseString corefoundation.CFStringRef) (CTGlyphInfoRef, error) {
	if _cTGlyphInfoCreateWithGlyph == nil {
		return *new(CTGlyphInfoRef), symbolCallError("CTGlyphInfoCreateWithGlyph", "10.5", _cTGlyphInfoCreateWithGlyphErr)
	}
	return _cTGlyphInfoCreateWithGlyph(glyph, font, baseString), nil
}

// CTGlyphInfoCreateWithGlyph creates an immutable glyph info object with a glyph index.
//
// It panics if CTGlyphInfoCreateWithGlyph is unavailable at run time;
// use [TryCTGlyphInfoCreateWithGlyph] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTGlyphInfoCreateWithGlyph(_:_:_:)
func CTGlyphInfoCreateWithGlyph(glyph uint16, font CTFontRef, baseString corefoundation.CFStringRef) CTGlyphInfoRef {
	result, callErr := TryCTGlyphInfoCreateWithGlyph(glyph, font, baseString)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTGlyphInfoCreateWithGlyphName func(glyphName corefoundation.CFStringRef, font CTFontRef, baseString corefoundation.CFStringRef) CTGlyphInfoRef
var _cTGlyphInfoCreateWithGlyphNameErr error

// TryCTGlyphInfoCreateWithGlyphName is like [CTGlyphInfoCreateWithGlyphName] but returns an error
// instead of panicking if CTGlyphInfoCreateWithGlyphName is unavailable at run time.
func TryCTGlyphInfoCreateWithGlyphName(glyphName corefoundation.CFStringRef, font CTFontRef, baseString corefoundation.CFStringRef) (CTGlyphInfoRef, error) {
	if _cTGlyphInfoCreateWithGlyphName == nil {
		return *new(CTGlyphInfoRef), symbolCallError("CTGlyphInfoCreateWithGlyphName", "10.5", _cTGlyphInfoCreateWithGlyphNameErr)
	}
	return _cTGlyphInfoCreateWithGlyphName(glyphName, font, baseString), nil
}

// CTGlyphInfoCreateWithGlyphName creates an immutable glyph info object with a glyph name.
//
// It panics if CTGlyphInfoCreateWithGlyphName is unavailable at run time;
// use [TryCTGlyphInfoCreateWithGlyphName] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTGlyphInfoCreateWithGlyphName(_:_:_:)
func CTGlyphInfoCreateWithGlyphName(glyphName corefoundation.CFStringRef, font CTFontRef, baseString corefoundation.CFStringRef) CTGlyphInfoRef {
	result, callErr := TryCTGlyphInfoCreateWithGlyphName(glyphName, font, baseString)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTGlyphInfoGetCharacterCollection func(glyphInfo CTGlyphInfoRef) CTCharacterCollection
var _cTGlyphInfoGetCharacterCollectionErr error

// TryCTGlyphInfoGetCharacterCollection is like [CTGlyphInfoGetCharacterCollection] but returns an error
// instead of panicking if CTGlyphInfoGetCharacterCollection is unavailable at run time.
func TryCTGlyphInfoGetCharacterCollection(glyphInfo CTGlyphInfoRef) (CTCharacterCollection, error) {
	if _cTGlyphInfoGetCharacterCollection == nil {
		return *new(CTCharacterCollection), symbolCallError("CTGlyphInfoGetCharacterCollection", "10.5", _cTGlyphInfoGetCharacterCollectionErr)
	}
	return _cTGlyphInfoGetCharacterCollection(glyphInfo), nil
}

// CTGlyphInfoGetCharacterCollection gets the character collection for a glyph info object.
//
// It panics if CTGlyphInfoGetCharacterCollection is unavailable at run time;
// use [TryCTGlyphInfoGetCharacterCollection] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTGlyphInfoGetCharacterCollection(_:)
func CTGlyphInfoGetCharacterCollection(glyphInfo CTGlyphInfoRef) CTCharacterCollection {
	result, callErr := TryCTGlyphInfoGetCharacterCollection(glyphInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTGlyphInfoGetCharacterIdentifier func(glyphInfo CTGlyphInfoRef) uint16
var _cTGlyphInfoGetCharacterIdentifierErr error

// TryCTGlyphInfoGetCharacterIdentifier is like [CTGlyphInfoGetCharacterIdentifier] but returns an error
// instead of panicking if CTGlyphInfoGetCharacterIdentifier is unavailable at run time.
func TryCTGlyphInfoGetCharacterIdentifier(glyphInfo CTGlyphInfoRef) (uint16, error) {
	if _cTGlyphInfoGetCharacterIdentifier == nil {
		return 0, symbolCallError("CTGlyphInfoGetCharacterIdentifier", "10.5", _cTGlyphInfoGetCharacterIdentifierErr)
	}
	return _cTGlyphInfoGetCharacterIdentifier(glyphInfo), nil
}

// CTGlyphInfoGetCharacterIdentifier gets the character identifier for a glyph info object.
//
// It panics if CTGlyphInfoGetCharacterIdentifier is unavailable at run time;
// use [TryCTGlyphInfoGetCharacterIdentifier] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTGlyphInfoGetCharacterIdentifier(_:)
func CTGlyphInfoGetCharacterIdentifier(glyphInfo CTGlyphInfoRef) uint16 {
	result, callErr := TryCTGlyphInfoGetCharacterIdentifier(glyphInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTGlyphInfoGetGlyph func(glyphInfo CTGlyphInfoRef) uint16
var _cTGlyphInfoGetGlyphErr error

// TryCTGlyphInfoGetGlyph is like [CTGlyphInfoGetGlyph] but returns an error
// instead of panicking if CTGlyphInfoGetGlyph is unavailable at run time.
func TryCTGlyphInfoGetGlyph(glyphInfo CTGlyphInfoRef) (uint16, error) {
	if _cTGlyphInfoGetGlyph == nil {
		return 0, symbolCallError("CTGlyphInfoGetGlyph", "10.15", _cTGlyphInfoGetGlyphErr)
	}
	return _cTGlyphInfoGetGlyph(glyphInfo), nil
}

// CTGlyphInfoGetGlyph retrieves the glyph for a glyph info, if that object exists.
//
// It panics if CTGlyphInfoGetGlyph is unavailable at run time;
// use [TryCTGlyphInfoGetGlyph] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTGlyphInfoGetGlyph(_:)
func CTGlyphInfoGetGlyph(glyphInfo CTGlyphInfoRef) uint16 {
	result, callErr := TryCTGlyphInfoGetGlyph(glyphInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTGlyphInfoGetGlyphName func(glyphInfo CTGlyphInfoRef) corefoundation.CFStringRef
var _cTGlyphInfoGetGlyphNameErr error

// TryCTGlyphInfoGetGlyphName is like [CTGlyphInfoGetGlyphName] but returns an error
// instead of panicking if CTGlyphInfoGetGlyphName is unavailable at run time.
func TryCTGlyphInfoGetGlyphName(glyphInfo CTGlyphInfoRef) (corefoundation.CFStringRef, error) {
	if _cTGlyphInfoGetGlyphName == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CTGlyphInfoGetGlyphName", "10.5", _cTGlyphInfoGetGlyphNameErr)
	}
	return _cTGlyphInfoGetGlyphName(glyphInfo), nil
}

// CTGlyphInfoGetGlyphName retrieves the glyph name for a glyph info object, if that object exists.
//
// It panics if CTGlyphInfoGetGlyphName is unavailable at run time;
// use [TryCTGlyphInfoGetGlyphName] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTGlyphInfoGetGlyphName(_:)
func CTGlyphInfoGetGlyphName(glyphInfo CTGlyphInfoRef) corefoundation.CFStringRef {
	result, callErr := TryCTGlyphInfoGetGlyphName(glyphInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTGlyphInfoGetTypeID func() uint
var _cTGlyphInfoGetTypeIDErr error

// TryCTGlyphInfoGetTypeID is like [CTGlyphInfoGetTypeID] but returns an error
// instead of panicking if CTGlyphInfoGetTypeID is unavailable at run time.
func TryCTGlyphInfoGetTypeID() (uint, error) {
	if _cTGlyphInfoGetTypeID == nil {
		return 0, symbolCallError("CTGlyphInfoGetTypeID", "10.5", _cTGlyphInfoGetTypeIDErr)
	}
	return _cTGlyphInfoGetTypeID(), nil
}

// CTGlyphInfoGetTypeID returns the Core Foundation type identifier of the glyph info object
//
// It panics if CTGlyphInfoGetTypeID is unavailable at run time;
// use [TryCTGlyphInfoGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTGlyphInfoGetTypeID()
func CTGlyphInfoGetTypeID() uint {
	result, callErr := TryCTGlyphInfoGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTLineCreateJustifiedLine func(line CTLineRef, justificationFactor float64, justificationWidth float64) CTLineRef
var _cTLineCreateJustifiedLineErr error

// TryCTLineCreateJustifiedLine is like [CTLineCreateJustifiedLine] but returns an error
// instead of panicking if CTLineCreateJustifiedLine is unavailable at run time.
func TryCTLineCreateJustifiedLine(line CTLineRef, justificationFactor float64, justificationWidth float64) (CTLineRef, error) {
	if _cTLineCreateJustifiedLine == nil {
		return *new(CTLineRef), symbolCallError("CTLineCreateJustifiedLine", "10.5", _cTLineCreateJustifiedLineErr)
	}
	return _cTLineCreateJustifiedLine(line, justificationFactor, justificationWidth), nil
}

// CTLineCreateJustifiedLine creates a justified line from an existing line.
//
// It panics if CTLineCreateJustifiedLine is unavailable at run time;
// use [TryCTLineCreateJustifiedLine] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineCreateJustifiedLine(_:_:_:)
func CTLineCreateJustifiedLine(line CTLineRef, justificationFactor float64, justificationWidth float64) CTLineRef {
	result, callErr := TryCTLineCreateJustifiedLine(line, justificationFactor, justificationWidth)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTLineCreateTruncatedLine func(line CTLineRef, width float64, truncationType CTLineTruncationType, truncationToken CTLineRef) CTLineRef
var _cTLineCreateTruncatedLineErr error

// TryCTLineCreateTruncatedLine is like [CTLineCreateTruncatedLine] but returns an error
// instead of panicking if CTLineCreateTruncatedLine is unavailable at run time.
func TryCTLineCreateTruncatedLine(line CTLineRef, width float64, truncationType CTLineTruncationType, truncationToken CTLineRef) (CTLineRef, error) {
	if _cTLineCreateTruncatedLine == nil {
		return *new(CTLineRef), symbolCallError("CTLineCreateTruncatedLine", "10.5", _cTLineCreateTruncatedLineErr)
	}
	return _cTLineCreateTruncatedLine(line, width, truncationType, truncationToken), nil
}

// CTLineCreateTruncatedLine creates a truncated line from an existing line.
//
// It panics if CTLineCreateTruncatedLine is unavailable at run time;
// use [TryCTLineCreateTruncatedLine] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineCreateTruncatedLine(_:_:_:_:)
func CTLineCreateTruncatedLine(line CTLineRef, width float64, truncationType CTLineTruncationType, truncationToken CTLineRef) CTLineRef {
	result, callErr := TryCTLineCreateTruncatedLine(line, width, truncationType, truncationToken)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTLineCreateWithAttributedString func(attrString corefoundation.CFAttributedStringRef) CTLineRef
var _cTLineCreateWithAttributedStringErr error

// TryCTLineCreateWithAttributedString is like [CTLineCreateWithAttributedString] but returns an error
// instead of panicking if CTLineCreateWithAttributedString is unavailable at run time.
func TryCTLineCreateWithAttributedString(attrString corefoundation.CFAttributedStringRef) (CTLineRef, error) {
	if _cTLineCreateWithAttributedString == nil {
		return *new(CTLineRef), symbolCallError("CTLineCreateWithAttributedString", "10.5", _cTLineCreateWithAttributedStringErr)
	}
	return _cTLineCreateWithAttributedString(attrString), nil
}

// CTLineCreateWithAttributedString creates a single immutable line object from an attributed string.
//
// It panics if CTLineCreateWithAttributedString is unavailable at run time;
// use [TryCTLineCreateWithAttributedString] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineCreateWithAttributedString(_:)
func CTLineCreateWithAttributedString(attrString corefoundation.CFAttributedStringRef) CTLineRef {
	result, callErr := TryCTLineCreateWithAttributedString(attrString)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTLineDraw func(line CTLineRef, context coregraphics.CGContextRef)
var _cTLineDrawErr error

// TryCTLineDraw is like [CTLineDraw] but returns an error
// instead of panicking if CTLineDraw is unavailable at run time.
func TryCTLineDraw(line CTLineRef, context coregraphics.CGContextRef) error {
	if _cTLineDraw == nil {
		return symbolCallError("CTLineDraw", "10.5", _cTLineDrawErr)
	}
	_cTLineDraw(line, context)
	return nil
}

// CTLineDraw draws a complete line.
//
// It panics if CTLineDraw is unavailable at run time;
// use [TryCTLineDraw] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineDraw(_:_:)
func CTLineDraw(line CTLineRef, context coregraphics.CGContextRef) {
	if callErr := TryCTLineDraw(line, context); callErr != nil {
		panic(callErr)
	}
}

var _cTLineEnumerateCaretOffsets func(line CTLineRef)
var _cTLineEnumerateCaretOffsetsErr error

// TryCTLineEnumerateCaretOffsets is like [CTLineEnumerateCaretOffsets] but returns an error
// instead of panicking if CTLineEnumerateCaretOffsets is unavailable at run time.
func TryCTLineEnumerateCaretOffsets(line CTLineRef) error {
	if _cTLineEnumerateCaretOffsets == nil {
		return symbolCallError("CTLineEnumerateCaretOffsets", "10.11", _cTLineEnumerateCaretOffsetsErr)
	}
	_cTLineEnumerateCaretOffsets(line)
	return nil
}

// CTLineEnumerateCaretOffsets enumerates caret offsets for characters in a line.
//
// It panics if CTLineEnumerateCaretOffsets is unavailable at run time;
// use [TryCTLineEnumerateCaretOffsets] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineEnumerateCaretOffsets(_:_:)
func CTLineEnumerateCaretOffsets(line CTLineRef) {
	if callErr := TryCTLineEnumerateCaretOffsets(line); callErr != nil {
		panic(callErr)
	}
}

var _cTLineGetBoundsWithOptions func(line CTLineRef, options CTLineBoundsOptions) corefoundation.CGRect
var _cTLineGetBoundsWithOptionsErr error

// TryCTLineGetBoundsWithOptions is like [CTLineGetBoundsWithOptions] but returns an error
// instead of panicking if CTLineGetBoundsWithOptions is unavailable at run time.
func TryCTLineGetBoundsWithOptions(line CTLineRef, options CTLineBoundsOptions) (corefoundation.CGRect, error) {
	if _cTLineGetBoundsWithOptions == nil {
		return corefoundation.CGRect{}, symbolCallError("CTLineGetBoundsWithOptions", "10.8", _cTLineGetBoundsWithOptionsErr)
	}
	return _cTLineGetBoundsWithOptions(line, options), nil
}

// CTLineGetBoundsWithOptions calculates the bounds for a line.
//
// It panics if CTLineGetBoundsWithOptions is unavailable at run time;
// use [TryCTLineGetBoundsWithOptions] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineGetBoundsWithOptions(_:_:)
func CTLineGetBoundsWithOptions(line CTLineRef, options CTLineBoundsOptions) corefoundation.CGRect {
	result, callErr := TryCTLineGetBoundsWithOptions(line, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTLineGetGlyphCount func(line CTLineRef) int
var _cTLineGetGlyphCountErr error

// TryCTLineGetGlyphCount is like [CTLineGetGlyphCount] but returns an error
// instead of panicking if CTLineGetGlyphCount is unavailable at run time.
func TryCTLineGetGlyphCount(line CTLineRef) (int, error) {
	if _cTLineGetGlyphCount == nil {
		return 0, symbolCallError("CTLineGetGlyphCount", "10.5", _cTLineGetGlyphCountErr)
	}
	return _cTLineGetGlyphCount(line), nil
}

// CTLineGetGlyphCount returns the total glyph count for the line object.
//
// It panics if CTLineGetGlyphCount is unavailable at run time;
// use [TryCTLineGetGlyphCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineGetGlyphCount(_:)
func CTLineGetGlyphCount(line CTLineRef) int {
	result, callErr := TryCTLineGetGlyphCount(line)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTLineGetGlyphRuns func(line CTLineRef) corefoundation.CFArrayRef
var _cTLineGetGlyphRunsErr error

// TryCTLineGetGlyphRuns is like [CTLineGetGlyphRuns] but returns an error
// instead of panicking if CTLineGetGlyphRuns is unavailable at run time.
func TryCTLineGetGlyphRuns(line CTLineRef) (corefoundation.CFArrayRef, error) {
	if _cTLineGetGlyphRuns == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CTLineGetGlyphRuns", "10.5", _cTLineGetGlyphRunsErr)
	}
	return _cTLineGetGlyphRuns(line), nil
}

// CTLineGetGlyphRuns returns the array of glyph runs that make up the line object.
//
// It panics if CTLineGetGlyphRuns is unavailable at run time;
// use [TryCTLineGetGlyphRuns] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineGetGlyphRuns(_:)
func CTLineGetGlyphRuns(line CTLineRef) corefoundation.CFArrayRef {
	result, callErr := TryCTLineGetGlyphRuns(line)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTLineGetImageBounds func(line CTLineRef, context coregraphics.CGContextRef) corefoundation.CGRect
var _cTLineGetImageBoundsErr error

// TryCTLineGetImageBounds is like [CTLineGetImageBounds] but returns an error
// instead of panicking if CTLineGetImageBounds is unavailable at run time.
func TryCTLineGetImageBounds(line CTLineRef, context coregraphics.CGContextRef) (corefoundation.CGRect, error) {
	if _cTLineGetImageBounds == nil {
		return corefoundation.CGRect{}, symbolCallError("CTLineGetImageBounds", "10.5", _cTLineGetImageBoundsErr)
	}
	return _cTLineGetImageBounds(line, context), nil
}

// CTLineGetImageBounds calculates the image bounds for a line.
//
// It panics if CTLineGetImageBounds is unavailable at run time;
// use [TryCTLineGetImageBounds] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineGetImageBounds(_:_:)
func CTLineGetImageBounds(line CTLineRef, context coregraphics.CGContextRef) corefoundation.CGRect {
	result, callErr := TryCTLineGetImageBounds(line, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTLineGetOffsetForStringIndex func(line CTLineRef, charIndex int, secondaryOffset *float64) float64
var _cTLineGetOffsetForStringIndexErr error

// TryCTLineGetOffsetForStringIndex is like [CTLineGetOffsetForStringIndex] but returns an error
// instead of panicking if CTLineGetOffsetForStringIndex is unavailable at run time.
func TryCTLineGetOffsetForStringIndex(line CTLineRef, charIndex int, secondaryOffset *float64) (float64, error) {
	if _cTLineGetOffsetForStringIndex == nil {
		return 0.0, symbolCallError("CTLineGetOffsetForStringIndex", "10.5", _cTLineGetOffsetForStringIndexErr)
	}
	return _cTLineGetOffsetForStringIndex(line, charIndex, secondaryOffset), nil
}

// CTLineGetOffsetForStringIndex determines the graphical offset or offsets for a string index.
//
// It panics if CTLineGetOffsetForStringIndex is unavailable at run time;
// use [TryCTLineGetOffsetForStringIndex] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineGetOffsetForStringIndex(_:_:_:)
func CTLineGetOffsetForStringIndex(line CTLineRef, charIndex int, secondaryOffset *float64) float64 {
	result, callErr := TryCTLineGetOffsetForStringIndex(line, charIndex, secondaryOffset)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTLineGetPenOffsetForFlush func(line CTLineRef, flushFactor float64, flushWidth float64) float64
var _cTLineGetPenOffsetForFlushErr error

// TryCTLineGetPenOffsetForFlush is like [CTLineGetPenOffsetForFlush] but returns an error
// instead of panicking if CTLineGetPenOffsetForFlush is unavailable at run time.
func TryCTLineGetPenOffsetForFlush(line CTLineRef, flushFactor float64, flushWidth float64) (float64, error) {
	if _cTLineGetPenOffsetForFlush == nil {
		return 0.0, symbolCallError("CTLineGetPenOffsetForFlush", "10.5", _cTLineGetPenOffsetForFlushErr)
	}
	return _cTLineGetPenOffsetForFlush(line, flushFactor, flushWidth), nil
}

// CTLineGetPenOffsetForFlush gets the pen offset required to draw flush text.
//
// It panics if CTLineGetPenOffsetForFlush is unavailable at run time;
// use [TryCTLineGetPenOffsetForFlush] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineGetPenOffsetForFlush(_:_:_:)
func CTLineGetPenOffsetForFlush(line CTLineRef, flushFactor float64, flushWidth float64) float64 {
	result, callErr := TryCTLineGetPenOffsetForFlush(line, flushFactor, flushWidth)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTLineGetStringIndexForPosition func(line CTLineRef, position corefoundation.CGPoint) int
var _cTLineGetStringIndexForPositionErr error

// TryCTLineGetStringIndexForPosition is like [CTLineGetStringIndexForPosition] but returns an error
// instead of panicking if CTLineGetStringIndexForPosition is unavailable at run time.
func TryCTLineGetStringIndexForPosition(line CTLineRef, position corefoundation.CGPoint) (int, error) {
	if _cTLineGetStringIndexForPosition == nil {
		return 0, symbolCallError("CTLineGetStringIndexForPosition", "10.5", _cTLineGetStringIndexForPositionErr)
	}
	return _cTLineGetStringIndexForPosition(line, position), nil
}

// CTLineGetStringIndexForPosition performs hit testing.
//
// It panics if CTLineGetStringIndexForPosition is unavailable at run time;
// use [TryCTLineGetStringIndexForPosition] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineGetStringIndexForPosition(_:_:)
func CTLineGetStringIndexForPosition(line CTLineRef, position corefoundation.CGPoint) int {
	result, callErr := TryCTLineGetStringIndexForPosition(line, position)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTLineGetStringRange func(line CTLineRef) corefoundation.CFRange
var _cTLineGetStringRangeErr error

// TryCTLineGetStringRange is like [CTLineGetStringRange] but returns an error
// instead of panicking if CTLineGetStringRange is unavailable at run time.
func TryCTLineGetStringRange(line CTLineRef) (corefoundation.CFRange, error) {
	if _cTLineGetStringRange == nil {
		return corefoundation.CFRange{}, symbolCallError("CTLineGetStringRange", "10.5", _cTLineGetStringRangeErr)
	}
	return _cTLineGetStringRange(line), nil
}

// CTLineGetStringRange gets the range of characters that originally spawned the glyphs in the line.
//
// It panics if CTLineGetStringRange is unavailable at run time;
// use [TryCTLineGetStringRange] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineGetStringRange(_:)
func CTLineGetStringRange(line CTLineRef) corefoundation.CFRange {
	result, callErr := TryCTLineGetStringRange(line)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTLineGetTrailingWhitespaceWidth func(line CTLineRef) float64
var _cTLineGetTrailingWhitespaceWidthErr error

// TryCTLineGetTrailingWhitespaceWidth is like [CTLineGetTrailingWhitespaceWidth] but returns an error
// instead of panicking if CTLineGetTrailingWhitespaceWidth is unavailable at run time.
func TryCTLineGetTrailingWhitespaceWidth(line CTLineRef) (float64, error) {
	if _cTLineGetTrailingWhitespaceWidth == nil {
		return 0.0, symbolCallError("CTLineGetTrailingWhitespaceWidth", "10.5", _cTLineGetTrailingWhitespaceWidthErr)
	}
	return _cTLineGetTrailingWhitespaceWidth(line), nil
}

// CTLineGetTrailingWhitespaceWidth returns the trailing whitespace width for a line.
//
// It panics if CTLineGetTrailingWhitespaceWidth is unavailable at run time;
// use [TryCTLineGetTrailingWhitespaceWidth] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineGetTrailingWhitespaceWidth(_:)
func CTLineGetTrailingWhitespaceWidth(line CTLineRef) float64 {
	result, callErr := TryCTLineGetTrailingWhitespaceWidth(line)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTLineGetTypeID func() uint
var _cTLineGetTypeIDErr error

// TryCTLineGetTypeID is like [CTLineGetTypeID] but returns an error
// instead of panicking if CTLineGetTypeID is unavailable at run time.
func TryCTLineGetTypeID() (uint, error) {
	if _cTLineGetTypeID == nil {
		return 0, symbolCallError("CTLineGetTypeID", "10.5", _cTLineGetTypeIDErr)
	}
	return _cTLineGetTypeID(), nil
}

// CTLineGetTypeID returns the Core Foundation type identifier of the line object.
//
// It panics if CTLineGetTypeID is unavailable at run time;
// use [TryCTLineGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineGetTypeID()
func CTLineGetTypeID() uint {
	result, callErr := TryCTLineGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTLineGetTypographicBounds func(line CTLineRef, ascent *float64, descent *float64, leading *float64) float64
var _cTLineGetTypographicBoundsErr error

// TryCTLineGetTypographicBounds is like [CTLineGetTypographicBounds] but returns an error
// instead of panicking if CTLineGetTypographicBounds is unavailable at run time.
func TryCTLineGetTypographicBounds(line CTLineRef, ascent *float64, descent *float64, leading *float64) (float64, error) {
	if _cTLineGetTypographicBounds == nil {
		return 0.0, symbolCallError("CTLineGetTypographicBounds", "10.5", _cTLineGetTypographicBoundsErr)
	}
	return _cTLineGetTypographicBounds(line, ascent, descent, leading), nil
}

// CTLineGetTypographicBounds calculates the typographic bounds of a line.
//
// It panics if CTLineGetTypographicBounds is unavailable at run time;
// use [TryCTLineGetTypographicBounds] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineGetTypographicBounds(_:_:_:_:)
func CTLineGetTypographicBounds(line CTLineRef, ascent *float64, descent *float64, leading *float64) float64 {
	result, callErr := TryCTLineGetTypographicBounds(line, ascent, descent, leading)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTParagraphStyleCreate func(settings *CTParagraphStyleSetting, settingCount uintptr) CTParagraphStyleRef
var _cTParagraphStyleCreateErr error

// TryCTParagraphStyleCreate is like [CTParagraphStyleCreate] but returns an error
// instead of panicking if CTParagraphStyleCreate is unavailable at run time.
func TryCTParagraphStyleCreate(settings *CTParagraphStyleSetting, settingCount uintptr) (CTParagraphStyleRef, error) {
	if _cTParagraphStyleCreate == nil {
		return *new(CTParagraphStyleRef), symbolCallError("CTParagraphStyleCreate", "10.5", _cTParagraphStyleCreateErr)
	}
	return _cTParagraphStyleCreate(settings, settingCount), nil
}

// CTParagraphStyleCreate creates an immutable paragraph style.
//
// It panics if CTParagraphStyleCreate is unavailable at run time;
// use [TryCTParagraphStyleCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTParagraphStyleCreate(_:_:)
func CTParagraphStyleCreate(settings *CTParagraphStyleSetting, settingCount uintptr) CTParagraphStyleRef {
	result, callErr := TryCTParagraphStyleCreate(settings, settingCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTParagraphStyleCreateCopy func(paragraphStyle CTParagraphStyleRef) CTParagraphStyleRef
var _cTParagraphStyleCreateCopyErr error

// TryCTParagraphStyleCreateCopy is like [CTParagraphStyleCreateCopy] but returns an error
// instead of panicking if CTParagraphStyleCreateCopy is unavailable at run time.
func TryCTParagraphStyleCreateCopy(paragraphStyle CTParagraphStyleRef) (CTParagraphStyleRef, error) {
	if _cTParagraphStyleCreateCopy == nil {
		return *new(CTParagraphStyleRef), symbolCallError("CTParagraphStyleCreateCopy", "10.5", _cTParagraphStyleCreateCopyErr)
	}
	return _cTParagraphStyleCreateCopy(paragraphStyle), nil
}

// CTParagraphStyleCreateCopy creates an immutable copy of a paragraph style.
//
// It panics if CTParagraphStyleCreateCopy is unavailable at run time;
// use [TryCTParagraphStyleCreateCopy] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTParagraphStyleCreateCopy(_:)
func CTParagraphStyleCreateCopy(paragraphStyle CTParagraphStyleRef) CTParagraphStyleRef {
	result, callErr := TryCTParagraphStyleCreateCopy(paragraphStyle)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTParagraphStyleGetTypeID func() uint
var _cTParagraphStyleGetTypeIDErr error

// TryCTParagraphStyleGetTypeID is like [CTParagraphStyleGetTypeID] but returns an error
// instead of panicking if CTParagraphStyleGetTypeID is unavailable at run time.
func TryCTParagraphStyleGetTypeID() (uint, error) {
	if _cTParagraphStyleGetTypeID == nil {
		return 0, symbolCallError("CTParagraphStyleGetTypeID", "10.5", _cTParagraphStyleGetTypeIDErr)
	}
	return _cTParagraphStyleGetTypeID(), nil
}

// CTParagraphStyleGetTypeID returns the Core Foundation type identifier of the paragraph style object.
//
// It panics if CTParagraphStyleGetTypeID is unavailable at run time;
// use [TryCTParagraphStyleGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTParagraphStyleGetTypeID()
func CTParagraphStyleGetTypeID() uint {
	result, callErr := TryCTParagraphStyleGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTParagraphStyleGetValueForSpecifier func(paragraphStyle CTParagraphStyleRef, spec CTParagraphStyleSpecifier, valueBufferSize uintptr, valueBuffer unsafe.Pointer) bool
var _cTParagraphStyleGetValueForSpecifierErr error

// TryCTParagraphStyleGetValueForSpecifier is like [CTParagraphStyleGetValueForSpecifier] but returns an error
// instead of panicking if CTParagraphStyleGetValueForSpecifier is unavailable at run time.
func TryCTParagraphStyleGetValueForSpecifier(paragraphStyle CTParagraphStyleRef, spec CTParagraphStyleSpecifier, valueBufferSize uintptr, valueBuffer unsafe.Pointer) (bool, error) {
	if _cTParagraphStyleGetValueForSpecifier == nil {
		return false, symbolCallError("CTParagraphStyleGetValueForSpecifier", "10.5", _cTParagraphStyleGetValueForSpecifierErr)
	}
	return _cTParagraphStyleGetValueForSpecifier(paragraphStyle, spec, valueBufferSize, valueBuffer), nil
}

// CTParagraphStyleGetValueForSpecifier obtains the current value for a single setting specifier.
//
// It panics if CTParagraphStyleGetValueForSpecifier is unavailable at run time;
// use [TryCTParagraphStyleGetValueForSpecifier] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTParagraphStyleGetValueForSpecifier(_:_:_:_:)
func CTParagraphStyleGetValueForSpecifier(paragraphStyle CTParagraphStyleRef, spec CTParagraphStyleSpecifier, valueBufferSize uintptr, valueBuffer unsafe.Pointer) bool {
	result, callErr := TryCTParagraphStyleGetValueForSpecifier(paragraphStyle, spec, valueBufferSize, valueBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRubyAnnotationCreate func(alignment CTRubyAlignment, overhang CTRubyOverhang, sizeFactor float64, text corefoundation.CFStringRef) CTRubyAnnotationRef
var _cTRubyAnnotationCreateErr error

// TryCTRubyAnnotationCreate is like [CTRubyAnnotationCreate] but returns an error
// instead of panicking if CTRubyAnnotationCreate is unavailable at run time.
func TryCTRubyAnnotationCreate(alignment CTRubyAlignment, overhang CTRubyOverhang, sizeFactor float64, text corefoundation.CFStringRef) (CTRubyAnnotationRef, error) {
	if _cTRubyAnnotationCreate == nil {
		return *new(CTRubyAnnotationRef), symbolCallError("CTRubyAnnotationCreate", "10.10", _cTRubyAnnotationCreateErr)
	}
	return _cTRubyAnnotationCreate(alignment, overhang, sizeFactor, text), nil
}

// CTRubyAnnotationCreate creates an immutable ruby annotation object.
//
// It panics if CTRubyAnnotationCreate is unavailable at run time;
// use [TryCTRubyAnnotationCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRubyAnnotationCreate(_:_:_:_:)
func CTRubyAnnotationCreate(alignment CTRubyAlignment, overhang CTRubyOverhang, sizeFactor float64, text corefoundation.CFStringRef) CTRubyAnnotationRef {
	result, callErr := TryCTRubyAnnotationCreate(alignment, overhang, sizeFactor, text)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRubyAnnotationCreateCopy func(rubyAnnotation CTRubyAnnotationRef) CTRubyAnnotationRef
var _cTRubyAnnotationCreateCopyErr error

// TryCTRubyAnnotationCreateCopy is like [CTRubyAnnotationCreateCopy] but returns an error
// instead of panicking if CTRubyAnnotationCreateCopy is unavailable at run time.
func TryCTRubyAnnotationCreateCopy(rubyAnnotation CTRubyAnnotationRef) (CTRubyAnnotationRef, error) {
	if _cTRubyAnnotationCreateCopy == nil {
		return *new(CTRubyAnnotationRef), symbolCallError("CTRubyAnnotationCreateCopy", "10.10", _cTRubyAnnotationCreateCopyErr)
	}
	return _cTRubyAnnotationCreateCopy(rubyAnnotation), nil
}

// CTRubyAnnotationCreateCopy creates an immutable copy of a ruby annotation object.
//
// It panics if CTRubyAnnotationCreateCopy is unavailable at run time;
// use [TryCTRubyAnnotationCreateCopy] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRubyAnnotationCreateCopy(_:)
func CTRubyAnnotationCreateCopy(rubyAnnotation CTRubyAnnotationRef) CTRubyAnnotationRef {
	result, callErr := TryCTRubyAnnotationCreateCopy(rubyAnnotation)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRubyAnnotationCreateWithAttributes func(alignment CTRubyAlignment, overhang CTRubyOverhang, position CTRubyPosition, string_ corefoundation.CFStringRef, attributes corefoundation.CFDictionaryRef) CTRubyAnnotationRef
var _cTRubyAnnotationCreateWithAttributesErr error

// TryCTRubyAnnotationCreateWithAttributes is like [CTRubyAnnotationCreateWithAttributes] but returns an error
// instead of panicking if CTRubyAnnotationCreateWithAttributes is unavailable at run time.
func TryCTRubyAnnotationCreateWithAttributes(alignment CTRubyAlignment, overhang CTRubyOverhang, position CTRubyPosition, string_ corefoundation.CFStringRef, attributes corefoundation.CFDictionaryRef) (CTRubyAnnotationRef, error) {
	if _cTRubyAnnotationCreateWithAttributes == nil {
		return *new(CTRubyAnnotationRef), symbolCallError("CTRubyAnnotationCreateWithAttributes", "10.12", _cTRubyAnnotationCreateWithAttributesErr)
	}
	return _cTRubyAnnotationCreateWithAttributes(alignment, overhang, position, string_, attributes), nil
}

// CTRubyAnnotationCreateWithAttributes creates an immutable ruby annotation object with the specified attributes.
//
// It panics if CTRubyAnnotationCreateWithAttributes is unavailable at run time;
// use [TryCTRubyAnnotationCreateWithAttributes] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRubyAnnotationCreateWithAttributes(_:_:_:_:_:)
func CTRubyAnnotationCreateWithAttributes(alignment CTRubyAlignment, overhang CTRubyOverhang, position CTRubyPosition, string_ corefoundation.CFStringRef, attributes corefoundation.CFDictionaryRef) CTRubyAnnotationRef {
	result, callErr := TryCTRubyAnnotationCreateWithAttributes(alignment, overhang, position, string_, attributes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRubyAnnotationGetAlignment func(rubyAnnotation CTRubyAnnotationRef) CTRubyAlignment
var _cTRubyAnnotationGetAlignmentErr error

// TryCTRubyAnnotationGetAlignment is like [CTRubyAnnotationGetAlignment] but returns an error
// instead of panicking if CTRubyAnnotationGetAlignment is unavailable at run time.
func TryCTRubyAnnotationGetAlignment(rubyAnnotation CTRubyAnnotationRef) (CTRubyAlignment, error) {
	if _cTRubyAnnotationGetAlignment == nil {
		return *new(CTRubyAlignment), symbolCallError("CTRubyAnnotationGetAlignment", "10.10", _cTRubyAnnotationGetAlignmentErr)
	}
	return _cTRubyAnnotationGetAlignment(rubyAnnotation), nil
}

// CTRubyAnnotationGetAlignment retrieves the alignment value of a ruby annotation object.
//
// It panics if CTRubyAnnotationGetAlignment is unavailable at run time;
// use [TryCTRubyAnnotationGetAlignment] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRubyAnnotationGetAlignment(_:)
func CTRubyAnnotationGetAlignment(rubyAnnotation CTRubyAnnotationRef) CTRubyAlignment {
	result, callErr := TryCTRubyAnnotationGetAlignment(rubyAnnotation)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRubyAnnotationGetOverhang func(rubyAnnotation CTRubyAnnotationRef) CTRubyOverhang
var _cTRubyAnnotationGetOverhangErr error

// TryCTRubyAnnotationGetOverhang is like [CTRubyAnnotationGetOverhang] but returns an error
// instead of panicking if CTRubyAnnotationGetOverhang is unavailable at run time.
func TryCTRubyAnnotationGetOverhang(rubyAnnotation CTRubyAnnotationRef) (CTRubyOverhang, error) {
	if _cTRubyAnnotationGetOverhang == nil {
		return *new(CTRubyOverhang), symbolCallError("CTRubyAnnotationGetOverhang", "10.10", _cTRubyAnnotationGetOverhangErr)
	}
	return _cTRubyAnnotationGetOverhang(rubyAnnotation), nil
}

// CTRubyAnnotationGetOverhang retrieves the overhang value of a ruby annotation object.
//
// It panics if CTRubyAnnotationGetOverhang is unavailable at run time;
// use [TryCTRubyAnnotationGetOverhang] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRubyAnnotationGetOverhang(_:)
func CTRubyAnnotationGetOverhang(rubyAnnotation CTRubyAnnotationRef) CTRubyOverhang {
	result, callErr := TryCTRubyAnnotationGetOverhang(rubyAnnotation)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRubyAnnotationGetSizeFactor func(rubyAnnotation CTRubyAnnotationRef) float64
var _cTRubyAnnotationGetSizeFactorErr error

// TryCTRubyAnnotationGetSizeFactor is like [CTRubyAnnotationGetSizeFactor] but returns an error
// instead of panicking if CTRubyAnnotationGetSizeFactor is unavailable at run time.
func TryCTRubyAnnotationGetSizeFactor(rubyAnnotation CTRubyAnnotationRef) (float64, error) {
	if _cTRubyAnnotationGetSizeFactor == nil {
		return 0.0, symbolCallError("CTRubyAnnotationGetSizeFactor", "10.10", _cTRubyAnnotationGetSizeFactorErr)
	}
	return _cTRubyAnnotationGetSizeFactor(rubyAnnotation), nil
}

// CTRubyAnnotationGetSizeFactor retrieves the size factor of a ruby annotation object.
//
// It panics if CTRubyAnnotationGetSizeFactor is unavailable at run time;
// use [TryCTRubyAnnotationGetSizeFactor] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRubyAnnotationGetSizeFactor(_:)
func CTRubyAnnotationGetSizeFactor(rubyAnnotation CTRubyAnnotationRef) float64 {
	result, callErr := TryCTRubyAnnotationGetSizeFactor(rubyAnnotation)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRubyAnnotationGetTextForPosition func(rubyAnnotation CTRubyAnnotationRef, position CTRubyPosition) corefoundation.CFStringRef
var _cTRubyAnnotationGetTextForPositionErr error

// TryCTRubyAnnotationGetTextForPosition is like [CTRubyAnnotationGetTextForPosition] but returns an error
// instead of panicking if CTRubyAnnotationGetTextForPosition is unavailable at run time.
func TryCTRubyAnnotationGetTextForPosition(rubyAnnotation CTRubyAnnotationRef, position CTRubyPosition) (corefoundation.CFStringRef, error) {
	if _cTRubyAnnotationGetTextForPosition == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CTRubyAnnotationGetTextForPosition", "10.10", _cTRubyAnnotationGetTextForPositionErr)
	}
	return _cTRubyAnnotationGetTextForPosition(rubyAnnotation, position), nil
}

// CTRubyAnnotationGetTextForPosition retrieves the ruby text for a particular position in a ruby annotation.
//
// It panics if CTRubyAnnotationGetTextForPosition is unavailable at run time;
// use [TryCTRubyAnnotationGetTextForPosition] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRubyAnnotationGetTextForPosition(_:_:)
func CTRubyAnnotationGetTextForPosition(rubyAnnotation CTRubyAnnotationRef, position CTRubyPosition) corefoundation.CFStringRef {
	result, callErr := TryCTRubyAnnotationGetTextForPosition(rubyAnnotation, position)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRubyAnnotationGetTypeID func() uint
var _cTRubyAnnotationGetTypeIDErr error

// TryCTRubyAnnotationGetTypeID is like [CTRubyAnnotationGetTypeID] but returns an error
// instead of panicking if CTRubyAnnotationGetTypeID is unavailable at run time.
func TryCTRubyAnnotationGetTypeID() (uint, error) {
	if _cTRubyAnnotationGetTypeID == nil {
		return 0, symbolCallError("CTRubyAnnotationGetTypeID", "10.10", _cTRubyAnnotationGetTypeIDErr)
	}
	return _cTRubyAnnotationGetTypeID(), nil
}

// CTRubyAnnotationGetTypeID retrieves the type of the ruby annotation object.
//
// It panics if CTRubyAnnotationGetTypeID is unavailable at run time;
// use [TryCTRubyAnnotationGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRubyAnnotationGetTypeID()
func CTRubyAnnotationGetTypeID() uint {
	result, callErr := TryCTRubyAnnotationGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRunDelegateCreate func(callbacks *CTRunDelegateCallbacks, refCon uintptr) CTRunDelegateRef
var _cTRunDelegateCreateErr error

// TryCTRunDelegateCreate is like [CTRunDelegateCreate] but returns an error
// instead of panicking if CTRunDelegateCreate is unavailable at run time.
func TryCTRunDelegateCreate(callbacks *CTRunDelegateCallbacks, refCon uintptr) (CTRunDelegateRef, error) {
	if _cTRunDelegateCreate == nil {
		return *new(CTRunDelegateRef), symbolCallError("CTRunDelegateCreate", "10.5", _cTRunDelegateCreateErr)
	}
	return _cTRunDelegateCreate(callbacks, refCon), nil
}

// CTRunDelegateCreate creates an immutable instance of a run delegate.
//
// It panics if CTRunDelegateCreate is unavailable at run time;
// use [TryCTRunDelegateCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunDelegateCreate(_:_:)
func CTRunDelegateCreate(callbacks *CTRunDelegateCallbacks, refCon uintptr) CTRunDelegateRef {
	result, callErr := TryCTRunDelegateCreate(callbacks, refCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRunDelegateGetRefCon func(runDelegate CTRunDelegateRef) unsafe.Pointer
var _cTRunDelegateGetRefConErr error

// TryCTRunDelegateGetRefCon is like [CTRunDelegateGetRefCon] but returns an error
// instead of panicking if CTRunDelegateGetRefCon is unavailable at run time.
func TryCTRunDelegateGetRefCon(runDelegate CTRunDelegateRef) (unsafe.Pointer, error) {
	if _cTRunDelegateGetRefCon == nil {
		return nil, symbolCallError("CTRunDelegateGetRefCon", "10.5", _cTRunDelegateGetRefConErr)
	}
	return _cTRunDelegateGetRefCon(runDelegate), nil
}

// CTRunDelegateGetRefCon returns a run delegate’s “refCon” value.
//
// It panics if CTRunDelegateGetRefCon is unavailable at run time;
// use [TryCTRunDelegateGetRefCon] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunDelegateGetRefCon(_:)
func CTRunDelegateGetRefCon(runDelegate CTRunDelegateRef) unsafe.Pointer {
	result, callErr := TryCTRunDelegateGetRefCon(runDelegate)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRunDelegateGetTypeID func() uint
var _cTRunDelegateGetTypeIDErr error

// TryCTRunDelegateGetTypeID is like [CTRunDelegateGetTypeID] but returns an error
// instead of panicking if CTRunDelegateGetTypeID is unavailable at run time.
func TryCTRunDelegateGetTypeID() (uint, error) {
	if _cTRunDelegateGetTypeID == nil {
		return 0, symbolCallError("CTRunDelegateGetTypeID", "10.5", _cTRunDelegateGetTypeIDErr)
	}
	return _cTRunDelegateGetTypeID(), nil
}

// CTRunDelegateGetTypeID returns the type of CTRunDelegate objects.
//
// It panics if CTRunDelegateGetTypeID is unavailable at run time;
// use [TryCTRunDelegateGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunDelegateGetTypeID()
func CTRunDelegateGetTypeID() uint {
	result, callErr := TryCTRunDelegateGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRunDraw func(run CTRunRef, context coregraphics.CGContextRef, range_ corefoundation.CFRange)
var _cTRunDrawErr error

// TryCTRunDraw is like [CTRunDraw] but returns an error
// instead of panicking if CTRunDraw is unavailable at run time.
func TryCTRunDraw(run CTRunRef, context coregraphics.CGContextRef, range_ corefoundation.CFRange) error {
	if _cTRunDraw == nil {
		return symbolCallError("CTRunDraw", "10.5", _cTRunDrawErr)
	}
	_cTRunDraw(run, context, range_)
	return nil
}

// CTRunDraw draws a complete run or part of one.
//
// It panics if CTRunDraw is unavailable at run time;
// use [TryCTRunDraw] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunDraw(_:_:_:)
func CTRunDraw(run CTRunRef, context coregraphics.CGContextRef, range_ corefoundation.CFRange) {
	if callErr := TryCTRunDraw(run, context, range_); callErr != nil {
		panic(callErr)
	}
}

var _cTRunGetAdvances func(run CTRunRef, range_ corefoundation.CFRange, buffer *corefoundation.CGSize)
var _cTRunGetAdvancesErr error

// TryCTRunGetAdvances is like [CTRunGetAdvances] but returns an error
// instead of panicking if CTRunGetAdvances is unavailable at run time.
func TryCTRunGetAdvances(run CTRunRef, range_ corefoundation.CFRange, buffer *corefoundation.CGSize) error {
	if _cTRunGetAdvances == nil {
		return symbolCallError("CTRunGetAdvances", "10.5", _cTRunGetAdvancesErr)
	}
	_cTRunGetAdvances(run, range_, buffer)
	return nil
}

// CTRunGetAdvances copies a range of glyph advances into a user-provided buffer.
//
// It panics if CTRunGetAdvances is unavailable at run time;
// use [TryCTRunGetAdvances] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunGetAdvances(_:_:_:)
func CTRunGetAdvances(run CTRunRef, range_ corefoundation.CFRange, buffer *corefoundation.CGSize) {
	if callErr := TryCTRunGetAdvances(run, range_, buffer); callErr != nil {
		panic(callErr)
	}
}

var _cTRunGetAdvancesPtr func(run CTRunRef) *corefoundation.CGSize
var _cTRunGetAdvancesPtrErr error

// TryCTRunGetAdvancesPtr is like [CTRunGetAdvancesPtr] but returns an error
// instead of panicking if CTRunGetAdvancesPtr is unavailable at run time.
func TryCTRunGetAdvancesPtr(run CTRunRef) (*corefoundation.CGSize, error) {
	if _cTRunGetAdvancesPtr == nil {
		return nil, symbolCallError("CTRunGetAdvancesPtr", "10.5", _cTRunGetAdvancesPtrErr)
	}
	return _cTRunGetAdvancesPtr(run), nil
}

// CTRunGetAdvancesPtr returns a direct pointer for the glyph advance array stored in the run.
//
// It panics if CTRunGetAdvancesPtr is unavailable at run time;
// use [TryCTRunGetAdvancesPtr] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunGetAdvancesPtr(_:)
func CTRunGetAdvancesPtr(run CTRunRef) *corefoundation.CGSize {
	result, callErr := TryCTRunGetAdvancesPtr(run)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRunGetAttributes func(run CTRunRef) corefoundation.CFDictionaryRef
var _cTRunGetAttributesErr error

// TryCTRunGetAttributes is like [CTRunGetAttributes] but returns an error
// instead of panicking if CTRunGetAttributes is unavailable at run time.
func TryCTRunGetAttributes(run CTRunRef) (corefoundation.CFDictionaryRef, error) {
	if _cTRunGetAttributes == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CTRunGetAttributes", "10.5", _cTRunGetAttributesErr)
	}
	return _cTRunGetAttributes(run), nil
}

// CTRunGetAttributes returns the attribute dictionary that was used to create the glyph run.
//
// It panics if CTRunGetAttributes is unavailable at run time;
// use [TryCTRunGetAttributes] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunGetAttributes(_:)
func CTRunGetAttributes(run CTRunRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCTRunGetAttributes(run)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRunGetBaseAdvancesAndOrigins func(runRef CTRunRef, range_ corefoundation.CFRange, advancesBuffer *corefoundation.CGSize, originsBuffer *corefoundation.CGPoint)
var _cTRunGetBaseAdvancesAndOriginsErr error

// TryCTRunGetBaseAdvancesAndOrigins is like [CTRunGetBaseAdvancesAndOrigins] but returns an error
// instead of panicking if CTRunGetBaseAdvancesAndOrigins is unavailable at run time.
func TryCTRunGetBaseAdvancesAndOrigins(runRef CTRunRef, range_ corefoundation.CFRange, advancesBuffer *corefoundation.CGSize, originsBuffer *corefoundation.CGPoint) error {
	if _cTRunGetBaseAdvancesAndOrigins == nil {
		return symbolCallError("CTRunGetBaseAdvancesAndOrigins", "10.11", _cTRunGetBaseAdvancesAndOriginsErr)
	}
	_cTRunGetBaseAdvancesAndOrigins(runRef, range_, advancesBuffer, originsBuffer)
	return nil
}

// CTRunGetBaseAdvancesAndOrigins copies a range of base advances and origins into user-provided buffers.
//
// It panics if CTRunGetBaseAdvancesAndOrigins is unavailable at run time;
// use [TryCTRunGetBaseAdvancesAndOrigins] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunGetBaseAdvancesAndOrigins(_:_:_:_:)
func CTRunGetBaseAdvancesAndOrigins(runRef CTRunRef, range_ corefoundation.CFRange, advancesBuffer *corefoundation.CGSize, originsBuffer *corefoundation.CGPoint) {
	if callErr := TryCTRunGetBaseAdvancesAndOrigins(runRef, range_, advancesBuffer, originsBuffer); callErr != nil {
		panic(callErr)
	}
}

var _cTRunGetGlyphCount func(run CTRunRef) int
var _cTRunGetGlyphCountErr error

// TryCTRunGetGlyphCount is like [CTRunGetGlyphCount] but returns an error
// instead of panicking if CTRunGetGlyphCount is unavailable at run time.
func TryCTRunGetGlyphCount(run CTRunRef) (int, error) {
	if _cTRunGetGlyphCount == nil {
		return 0, symbolCallError("CTRunGetGlyphCount", "10.5", _cTRunGetGlyphCountErr)
	}
	return _cTRunGetGlyphCount(run), nil
}

// CTRunGetGlyphCount gets the glyph count for the run.
//
// It panics if CTRunGetGlyphCount is unavailable at run time;
// use [TryCTRunGetGlyphCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunGetGlyphCount(_:)
func CTRunGetGlyphCount(run CTRunRef) int {
	result, callErr := TryCTRunGetGlyphCount(run)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRunGetGlyphs func(run CTRunRef, range_ corefoundation.CFRange, buffer unsafe.Pointer)
var _cTRunGetGlyphsErr error

// TryCTRunGetGlyphs is like [CTRunGetGlyphs] but returns an error
// instead of panicking if CTRunGetGlyphs is unavailable at run time.
func TryCTRunGetGlyphs(run CTRunRef, range_ corefoundation.CFRange, buffer unsafe.Pointer) error {
	if _cTRunGetGlyphs == nil {
		return symbolCallError("CTRunGetGlyphs", "10.5", _cTRunGetGlyphsErr)
	}
	_cTRunGetGlyphs(run, range_, buffer)
	return nil
}

// CTRunGetGlyphs copies a range of glyphs into a user-provided buffer.
//
// It panics if CTRunGetGlyphs is unavailable at run time;
// use [TryCTRunGetGlyphs] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunGetGlyphs(_:_:_:)
func CTRunGetGlyphs(run CTRunRef, range_ corefoundation.CFRange, buffer unsafe.Pointer) {
	if callErr := TryCTRunGetGlyphs(run, range_, buffer); callErr != nil {
		panic(callErr)
	}
}

var _cTRunGetGlyphsPtr func(run CTRunRef) unsafe.Pointer
var _cTRunGetGlyphsPtrErr error

// TryCTRunGetGlyphsPtr is like [CTRunGetGlyphsPtr] but returns an error
// instead of panicking if CTRunGetGlyphsPtr is unavailable at run time.
func TryCTRunGetGlyphsPtr(run CTRunRef) (unsafe.Pointer, error) {
	if _cTRunGetGlyphsPtr == nil {
		return nil, symbolCallError("CTRunGetGlyphsPtr", "10.5", _cTRunGetGlyphsPtrErr)
	}
	return _cTRunGetGlyphsPtr(run), nil
}

// CTRunGetGlyphsPtr returns a direct pointer for the glyph array stored in the run.
//
// It panics if CTRunGetGlyphsPtr is unavailable at run time;
// use [TryCTRunGetGlyphsPtr] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunGetGlyphsPtr(_:)
func CTRunGetGlyphsPtr(run CTRunRef) unsafe.Pointer {
	result, callErr := TryCTRunGetGlyphsPtr(run)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRunGetImageBounds func(run CTRunRef, context coregraphics.CGContextRef, range_ corefoundation.CFRange) corefoundation.CGRect
var _cTRunGetImageBoundsErr error

// TryCTRunGetImageBounds is like [CTRunGetImageBounds] but returns an error
// instead of panicking if CTRunGetImageBounds is unavailable at run time.
func TryCTRunGetImageBounds(run CTRunRef, context coregraphics.CGContextRef, range_ corefoundation.CFRange) (corefoundation.CGRect, error) {
	if _cTRunGetImageBounds == nil {
		return corefoundation.CGRect{}, symbolCallError("CTRunGetImageBounds", "10.5", _cTRunGetImageBoundsErr)
	}
	return _cTRunGetImageBounds(run, context, range_), nil
}

// CTRunGetImageBounds calculates the image bounds for a glyph range.
//
// It panics if CTRunGetImageBounds is unavailable at run time;
// use [TryCTRunGetImageBounds] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunGetImageBounds(_:_:_:)
func CTRunGetImageBounds(run CTRunRef, context coregraphics.CGContextRef, range_ corefoundation.CFRange) corefoundation.CGRect {
	result, callErr := TryCTRunGetImageBounds(run, context, range_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRunGetPositions func(run CTRunRef, range_ corefoundation.CFRange, buffer *corefoundation.CGPoint)
var _cTRunGetPositionsErr error

// TryCTRunGetPositions is like [CTRunGetPositions] but returns an error
// instead of panicking if CTRunGetPositions is unavailable at run time.
func TryCTRunGetPositions(run CTRunRef, range_ corefoundation.CFRange, buffer *corefoundation.CGPoint) error {
	if _cTRunGetPositions == nil {
		return symbolCallError("CTRunGetPositions", "10.5", _cTRunGetPositionsErr)
	}
	_cTRunGetPositions(run, range_, buffer)
	return nil
}

// CTRunGetPositions copies a range of glyph positions into a user-provided buffer.
//
// It panics if CTRunGetPositions is unavailable at run time;
// use [TryCTRunGetPositions] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunGetPositions(_:_:_:)
func CTRunGetPositions(run CTRunRef, range_ corefoundation.CFRange, buffer *corefoundation.CGPoint) {
	if callErr := TryCTRunGetPositions(run, range_, buffer); callErr != nil {
		panic(callErr)
	}
}

var _cTRunGetPositionsPtr func(run CTRunRef) *corefoundation.CGPoint
var _cTRunGetPositionsPtrErr error

// TryCTRunGetPositionsPtr is like [CTRunGetPositionsPtr] but returns an error
// instead of panicking if CTRunGetPositionsPtr is unavailable at run time.
func TryCTRunGetPositionsPtr(run CTRunRef) (*corefoundation.CGPoint, error) {
	if _cTRunGetPositionsPtr == nil {
		return nil, symbolCallError("CTRunGetPositionsPtr", "10.5", _cTRunGetPositionsPtrErr)
	}
	return _cTRunGetPositionsPtr(run), nil
}

// CTRunGetPositionsPtr returns a direct pointer for the glyph position array stored in the run.
//
// It panics if CTRunGetPositionsPtr is unavailable at run time;
// use [TryCTRunGetPositionsPtr] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunGetPositionsPtr(_:)
func CTRunGetPositionsPtr(run CTRunRef) *corefoundation.CGPoint {
	result, callErr := TryCTRunGetPositionsPtr(run)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRunGetStatus func(run CTRunRef) CTRunStatus
var _cTRunGetStatusErr error

// TryCTRunGetStatus is like [CTRunGetStatus] but returns an error
// instead of panicking if CTRunGetStatus is unavailable at run time.
func TryCTRunGetStatus(run CTRunRef) (CTRunStatus, error) {
	if _cTRunGetStatus == nil {
		return *new(CTRunStatus), symbolCallError("CTRunGetStatus", "10.5", _cTRunGetStatusErr)
	}
	return _cTRunGetStatus(run), nil
}

// CTRunGetStatus returns the run’s status.
//
// It panics if CTRunGetStatus is unavailable at run time;
// use [TryCTRunGetStatus] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunGetStatus(_:)
func CTRunGetStatus(run CTRunRef) CTRunStatus {
	result, callErr := TryCTRunGetStatus(run)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRunGetStringIndices func(run CTRunRef, range_ corefoundation.CFRange, buffer *int)
var _cTRunGetStringIndicesErr error

// TryCTRunGetStringIndices is like [CTRunGetStringIndices] but returns an error
// instead of panicking if CTRunGetStringIndices is unavailable at run time.
func TryCTRunGetStringIndices(run CTRunRef, range_ corefoundation.CFRange, buffer *int) error {
	if _cTRunGetStringIndices == nil {
		return symbolCallError("CTRunGetStringIndices", "10.5", _cTRunGetStringIndicesErr)
	}
	_cTRunGetStringIndices(run, range_, buffer)
	return nil
}

// CTRunGetStringIndices copies a range of string indices into a user-provided buffer.
//
// It panics if CTRunGetStringIndices is unavailable at run time;
// use [TryCTRunGetStringIndices] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunGetStringIndices(_:_:_:)
func CTRunGetStringIndices(run CTRunRef, range_ corefoundation.CFRange, buffer *int) {
	if callErr := TryCTRunGetStringIndices(run, range_, buffer); callErr != nil {
		panic(callErr)
	}
}

var _cTRunGetStringIndicesPtr func(run CTRunRef) *int
var _cTRunGetStringIndicesPtrErr error

// TryCTRunGetStringIndicesPtr is like [CTRunGetStringIndicesPtr] but returns an error
// instead of panicking if CTRunGetStringIndicesPtr is unavailable at run time.
func TryCTRunGetStringIndicesPtr(run CTRunRef) (*int, error) {
	if _cTRunGetStringIndicesPtr == nil {
		return nil, symbolCallError("CTRunGetStringIndicesPtr", "10.5", _cTRunGetStringIndicesPtrErr)
	}
	return _cTRunGetStringIndicesPtr(run), nil
}

// CTRunGetStringIndicesPtr returns a direct pointer for the string indices stored in the run.
//
// It panics if CTRunGetStringIndicesPtr is unavailable at run time;
// use [TryCTRunGetStringIndicesPtr] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunGetStringIndicesPtr(_:)
func CTRunGetStringIndicesPtr(run CTRunRef) *int {
	result, callErr := TryCTRunGetStringIndicesPtr(run)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRunGetStringRange func(run CTRunRef) corefoundation.CFRange
var _cTRunGetStringRangeErr error

// TryCTRunGetStringRange is like [CTRunGetStringRange] but returns an error
// instead of panicking if CTRunGetStringRange is unavailable at run time.
func TryCTRunGetStringRange(run CTRunRef) (corefoundation.CFRange, error) {
	if _cTRunGetStringRange == nil {
		return corefoundation.CFRange{}, symbolCallError("CTRunGetStringRange", "10.5", _cTRunGetStringRangeErr)
	}
	return _cTRunGetStringRange(run), nil
}

// CTRunGetStringRange gets the range of characters that originally spawned the glyphs in the run.
//
// It panics if CTRunGetStringRange is unavailable at run time;
// use [TryCTRunGetStringRange] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunGetStringRange(_:)
func CTRunGetStringRange(run CTRunRef) corefoundation.CFRange {
	result, callErr := TryCTRunGetStringRange(run)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRunGetTextMatrix func(run CTRunRef) corefoundation.CGAffineTransform
var _cTRunGetTextMatrixErr error

// TryCTRunGetTextMatrix is like [CTRunGetTextMatrix] but returns an error
// instead of panicking if CTRunGetTextMatrix is unavailable at run time.
func TryCTRunGetTextMatrix(run CTRunRef) (corefoundation.CGAffineTransform, error) {
	if _cTRunGetTextMatrix == nil {
		return corefoundation.CGAffineTransform{}, symbolCallError("CTRunGetTextMatrix", "10.5", _cTRunGetTextMatrixErr)
	}
	return _cTRunGetTextMatrix(run), nil
}

// CTRunGetTextMatrix returns the text matrix needed to draw this run.
//
// It panics if CTRunGetTextMatrix is unavailable at run time;
// use [TryCTRunGetTextMatrix] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunGetTextMatrix(_:)
func CTRunGetTextMatrix(run CTRunRef) corefoundation.CGAffineTransform {
	result, callErr := TryCTRunGetTextMatrix(run)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRunGetTypeID func() uint
var _cTRunGetTypeIDErr error

// TryCTRunGetTypeID is like [CTRunGetTypeID] but returns an error
// instead of panicking if CTRunGetTypeID is unavailable at run time.
func TryCTRunGetTypeID() (uint, error) {
	if _cTRunGetTypeID == nil {
		return 0, symbolCallError("CTRunGetTypeID", "10.5", _cTRunGetTypeIDErr)
	}
	return _cTRunGetTypeID(), nil
}

// CTRunGetTypeID returns the Core Foundation type identifier of the run object.
//
// It panics if CTRunGetTypeID is unavailable at run time;
// use [TryCTRunGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunGetTypeID()
func CTRunGetTypeID() uint {
	result, callErr := TryCTRunGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTRunGetTypographicBounds func(run CTRunRef, range_ corefoundation.CFRange, ascent *float64, descent *float64, leading *float64) float64
var _cTRunGetTypographicBoundsErr error

// TryCTRunGetTypographicBounds is like [CTRunGetTypographicBounds] but returns an error
// instead of panicking if CTRunGetTypographicBounds is unavailable at run time.
func TryCTRunGetTypographicBounds(run CTRunRef, range_ corefoundation.CFRange, ascent *float64, descent *float64, leading *float64) (float64, error) {
	if _cTRunGetTypographicBounds == nil {
		return 0.0, symbolCallError("CTRunGetTypographicBounds", "10.5", _cTRunGetTypographicBoundsErr)
	}
	return _cTRunGetTypographicBounds(run, range_, ascent, descent, leading), nil
}

// CTRunGetTypographicBounds gets the typographic bounds of the run.
//
// It panics if CTRunGetTypographicBounds is unavailable at run time;
// use [TryCTRunGetTypographicBounds] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTRunGetTypographicBounds(_:_:_:_:_:)
func CTRunGetTypographicBounds(run CTRunRef, range_ corefoundation.CFRange, ascent *float64, descent *float64, leading *float64) float64 {
	result, callErr := TryCTRunGetTypographicBounds(run, range_, ascent, descent, leading)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTTextTabCreate func(alignment CTTextAlignment, location float64, options corefoundation.CFDictionaryRef) CTTextTabRef
var _cTTextTabCreateErr error

// TryCTTextTabCreate is like [CTTextTabCreate] but returns an error
// instead of panicking if CTTextTabCreate is unavailable at run time.
func TryCTTextTabCreate(alignment CTTextAlignment, location float64, options corefoundation.CFDictionaryRef) (CTTextTabRef, error) {
	if _cTTextTabCreate == nil {
		return *new(CTTextTabRef), symbolCallError("CTTextTabCreate", "10.5", _cTTextTabCreateErr)
	}
	return _cTTextTabCreate(alignment, location, options), nil
}

// CTTextTabCreate creates and initializes a new text tab object.
//
// It panics if CTTextTabCreate is unavailable at run time;
// use [TryCTTextTabCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTTextTabCreate(_:_:_:)
func CTTextTabCreate(alignment CTTextAlignment, location float64, options corefoundation.CFDictionaryRef) CTTextTabRef {
	result, callErr := TryCTTextTabCreate(alignment, location, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTTextTabGetAlignment func(tab CTTextTabRef) CTTextAlignment
var _cTTextTabGetAlignmentErr error

// TryCTTextTabGetAlignment is like [CTTextTabGetAlignment] but returns an error
// instead of panicking if CTTextTabGetAlignment is unavailable at run time.
func TryCTTextTabGetAlignment(tab CTTextTabRef) (CTTextAlignment, error) {
	if _cTTextTabGetAlignment == nil {
		return *new(CTTextAlignment), symbolCallError("CTTextTabGetAlignment", "10.5", _cTTextTabGetAlignmentErr)
	}
	return _cTTextTabGetAlignment(tab), nil
}

// CTTextTabGetAlignment returns the text alignment of the tab.
//
// It panics if CTTextTabGetAlignment is unavailable at run time;
// use [TryCTTextTabGetAlignment] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTTextTabGetAlignment(_:)
func CTTextTabGetAlignment(tab CTTextTabRef) CTTextAlignment {
	result, callErr := TryCTTextTabGetAlignment(tab)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTTextTabGetLocation func(tab CTTextTabRef) float64
var _cTTextTabGetLocationErr error

// TryCTTextTabGetLocation is like [CTTextTabGetLocation] but returns an error
// instead of panicking if CTTextTabGetLocation is unavailable at run time.
func TryCTTextTabGetLocation(tab CTTextTabRef) (float64, error) {
	if _cTTextTabGetLocation == nil {
		return 0.0, symbolCallError("CTTextTabGetLocation", "10.5", _cTTextTabGetLocationErr)
	}
	return _cTTextTabGetLocation(tab), nil
}

// CTTextTabGetLocation returns the tab’s ruler location.
//
// It panics if CTTextTabGetLocation is unavailable at run time;
// use [TryCTTextTabGetLocation] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTTextTabGetLocation(_:)
func CTTextTabGetLocation(tab CTTextTabRef) float64 {
	result, callErr := TryCTTextTabGetLocation(tab)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTTextTabGetOptions func(tab CTTextTabRef) corefoundation.CFDictionaryRef
var _cTTextTabGetOptionsErr error

// TryCTTextTabGetOptions is like [CTTextTabGetOptions] but returns an error
// instead of panicking if CTTextTabGetOptions is unavailable at run time.
func TryCTTextTabGetOptions(tab CTTextTabRef) (corefoundation.CFDictionaryRef, error) {
	if _cTTextTabGetOptions == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CTTextTabGetOptions", "10.5", _cTTextTabGetOptionsErr)
	}
	return _cTTextTabGetOptions(tab), nil
}

// CTTextTabGetOptions returns the dictionary of attributes associated with the tab.
//
// It panics if CTTextTabGetOptions is unavailable at run time;
// use [TryCTTextTabGetOptions] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTTextTabGetOptions(_:)
func CTTextTabGetOptions(tab CTTextTabRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCTTextTabGetOptions(tab)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTTextTabGetTypeID func() uint
var _cTTextTabGetTypeIDErr error

// TryCTTextTabGetTypeID is like [CTTextTabGetTypeID] but returns an error
// instead of panicking if CTTextTabGetTypeID is unavailable at run time.
func TryCTTextTabGetTypeID() (uint, error) {
	if _cTTextTabGetTypeID == nil {
		return 0, symbolCallError("CTTextTabGetTypeID", "10.5", _cTTextTabGetTypeIDErr)
	}
	return _cTTextTabGetTypeID(), nil
}

// CTTextTabGetTypeID returns the Core Foundation type identifier of the text tab object.
//
// It panics if CTTextTabGetTypeID is unavailable at run time;
// use [TryCTTextTabGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTTextTabGetTypeID()
func CTTextTabGetTypeID() uint {
	result, callErr := TryCTTextTabGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTTypesetterCreateLine func(typesetter CTTypesetterRef, stringRange corefoundation.CFRange) CTLineRef
var _cTTypesetterCreateLineErr error

// TryCTTypesetterCreateLine is like [CTTypesetterCreateLine] but returns an error
// instead of panicking if CTTypesetterCreateLine is unavailable at run time.
func TryCTTypesetterCreateLine(typesetter CTTypesetterRef, stringRange corefoundation.CFRange) (CTLineRef, error) {
	if _cTTypesetterCreateLine == nil {
		return *new(CTLineRef), symbolCallError("CTTypesetterCreateLine", "10.5", _cTTypesetterCreateLineErr)
	}
	return _cTTypesetterCreateLine(typesetter, stringRange), nil
}

// CTTypesetterCreateLine creates an immutable line from the typesetter.
//
// It panics if CTTypesetterCreateLine is unavailable at run time;
// use [TryCTTypesetterCreateLine] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTTypesetterCreateLine(_:_:)
func CTTypesetterCreateLine(typesetter CTTypesetterRef, stringRange corefoundation.CFRange) CTLineRef {
	result, callErr := TryCTTypesetterCreateLine(typesetter, stringRange)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTTypesetterCreateLineWithOffset func(typesetter CTTypesetterRef, stringRange corefoundation.CFRange, offset float64) CTLineRef
var _cTTypesetterCreateLineWithOffsetErr error

// TryCTTypesetterCreateLineWithOffset is like [CTTypesetterCreateLineWithOffset] but returns an error
// instead of panicking if CTTypesetterCreateLineWithOffset is unavailable at run time.
func TryCTTypesetterCreateLineWithOffset(typesetter CTTypesetterRef, stringRange corefoundation.CFRange, offset float64) (CTLineRef, error) {
	if _cTTypesetterCreateLineWithOffset == nil {
		return *new(CTLineRef), symbolCallError("CTTypesetterCreateLineWithOffset", "10.6", _cTTypesetterCreateLineWithOffsetErr)
	}
	return _cTTypesetterCreateLineWithOffset(typesetter, stringRange, offset), nil
}

// CTTypesetterCreateLineWithOffset creates an immutable line from the typesetter at a specified line offset.
//
// It panics if CTTypesetterCreateLineWithOffset is unavailable at run time;
// use [TryCTTypesetterCreateLineWithOffset] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTTypesetterCreateLineWithOffset(_:_:_:)
func CTTypesetterCreateLineWithOffset(typesetter CTTypesetterRef, stringRange corefoundation.CFRange, offset float64) CTLineRef {
	result, callErr := TryCTTypesetterCreateLineWithOffset(typesetter, stringRange, offset)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTTypesetterCreateWithAttributedString func(string_ corefoundation.CFAttributedStringRef) CTTypesetterRef
var _cTTypesetterCreateWithAttributedStringErr error

// TryCTTypesetterCreateWithAttributedString is like [CTTypesetterCreateWithAttributedString] but returns an error
// instead of panicking if CTTypesetterCreateWithAttributedString is unavailable at run time.
func TryCTTypesetterCreateWithAttributedString(string_ corefoundation.CFAttributedStringRef) (CTTypesetterRef, error) {
	if _cTTypesetterCreateWithAttributedString == nil {
		return *new(CTTypesetterRef), symbolCallError("CTTypesetterCreateWithAttributedString", "10.5", _cTTypesetterCreateWithAttributedStringErr)
	}
	return _cTTypesetterCreateWithAttributedString(string_), nil
}

// CTTypesetterCreateWithAttributedString creates an immutable typesetter object using an attributed string.
//
// It panics if CTTypesetterCreateWithAttributedString is unavailable at run time;
// use [TryCTTypesetterCreateWithAttributedString] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTTypesetterCreateWithAttributedString(_:)
func CTTypesetterCreateWithAttributedString(string_ corefoundation.CFAttributedStringRef) CTTypesetterRef {
	result, callErr := TryCTTypesetterCreateWithAttributedString(string_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTTypesetterCreateWithAttributedStringAndOptions func(string_ corefoundation.CFAttributedStringRef, options corefoundation.CFDictionaryRef) CTTypesetterRef
var _cTTypesetterCreateWithAttributedStringAndOptionsErr error

// TryCTTypesetterCreateWithAttributedStringAndOptions is like [CTTypesetterCreateWithAttributedStringAndOptions] but returns an error
// instead of panicking if CTTypesetterCreateWithAttributedStringAndOptions is unavailable at run time.
func TryCTTypesetterCreateWithAttributedStringAndOptions(string_ corefoundation.CFAttributedStringRef, options corefoundation.CFDictionaryRef) (CTTypesetterRef, error) {
	if _cTTypesetterCreateWithAttributedStringAndOptions == nil {
		return *new(CTTypesetterRef), symbolCallError("CTTypesetterCreateWithAttributedStringAndOptions", "10.5", _cTTypesetterCreateWithAttributedStringAndOptionsErr)
	}
	return _cTTypesetterCreateWithAttributedStringAndOptions(string_, options), nil
}

// CTTypesetterCreateWithAttributedStringAndOptions creates an immutable typesetter object using an attributed string and a dictionary of options.
//
// It panics if CTTypesetterCreateWithAttributedStringAndOptions is unavailable at run time;
// use [TryCTTypesetterCreateWithAttributedStringAndOptions] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTTypesetterCreateWithAttributedStringAndOptions(_:_:)
func CTTypesetterCreateWithAttributedStringAndOptions(string_ corefoundation.CFAttributedStringRef, options corefoundation.CFDictionaryRef) CTTypesetterRef {
	result, callErr := TryCTTypesetterCreateWithAttributedStringAndOptions(string_, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTTypesetterGetTypeID func() uint
var _cTTypesetterGetTypeIDErr error

// TryCTTypesetterGetTypeID is like [CTTypesetterGetTypeID] but returns an error
// instead of panicking if CTTypesetterGetTypeID is unavailable at run time.
func TryCTTypesetterGetTypeID() (uint, error) {
	if _cTTypesetterGetTypeID == nil {
		return 0, symbolCallError("CTTypesetterGetTypeID", "10.5", _cTTypesetterGetTypeIDErr)
	}
	return _cTTypesetterGetTypeID(), nil
}

// CTTypesetterGetTypeID returns the Core Foundation type identifier of the typesetter object.
//
// It panics if CTTypesetterGetTypeID is unavailable at run time;
// use [TryCTTypesetterGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTTypesetterGetTypeID()
func CTTypesetterGetTypeID() uint {
	result, callErr := TryCTTypesetterGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTTypesetterSuggestClusterBreak func(typesetter CTTypesetterRef, startIndex int, width float64) int
var _cTTypesetterSuggestClusterBreakErr error

// TryCTTypesetterSuggestClusterBreak is like [CTTypesetterSuggestClusterBreak] but returns an error
// instead of panicking if CTTypesetterSuggestClusterBreak is unavailable at run time.
func TryCTTypesetterSuggestClusterBreak(typesetter CTTypesetterRef, startIndex int, width float64) (int, error) {
	if _cTTypesetterSuggestClusterBreak == nil {
		return 0, symbolCallError("CTTypesetterSuggestClusterBreak", "10.5", _cTTypesetterSuggestClusterBreakErr)
	}
	return _cTTypesetterSuggestClusterBreak(typesetter, startIndex, width), nil
}

// CTTypesetterSuggestClusterBreak suggests a cluster line breakpoint based on the width provided.
//
// It panics if CTTypesetterSuggestClusterBreak is unavailable at run time;
// use [TryCTTypesetterSuggestClusterBreak] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTTypesetterSuggestClusterBreak(_:_:_:)
func CTTypesetterSuggestClusterBreak(typesetter CTTypesetterRef, startIndex int, width float64) int {
	result, callErr := TryCTTypesetterSuggestClusterBreak(typesetter, startIndex, width)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTTypesetterSuggestClusterBreakWithOffset func(typesetter CTTypesetterRef, startIndex int, width float64, offset float64) int
var _cTTypesetterSuggestClusterBreakWithOffsetErr error

// TryCTTypesetterSuggestClusterBreakWithOffset is like [CTTypesetterSuggestClusterBreakWithOffset] but returns an error
// instead of panicking if CTTypesetterSuggestClusterBreakWithOffset is unavailable at run time.
func TryCTTypesetterSuggestClusterBreakWithOffset(typesetter CTTypesetterRef, startIndex int, width float64, offset float64) (int, error) {
	if _cTTypesetterSuggestClusterBreakWithOffset == nil {
		return 0, symbolCallError("CTTypesetterSuggestClusterBreakWithOffset", "10.6", _cTTypesetterSuggestClusterBreakWithOffsetErr)
	}
	return _cTTypesetterSuggestClusterBreakWithOffset(typesetter, startIndex, width, offset), nil
}

// CTTypesetterSuggestClusterBreakWithOffset suggests a cluster line breakpoint based on the specified width and line offset.
//
// It panics if CTTypesetterSuggestClusterBreakWithOffset is unavailable at run time;
// use [TryCTTypesetterSuggestClusterBreakWithOffset] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTTypesetterSuggestClusterBreakWithOffset(_:_:_:_:)
func CTTypesetterSuggestClusterBreakWithOffset(typesetter CTTypesetterRef, startIndex int, width float64, offset float64) int {
	result, callErr := TryCTTypesetterSuggestClusterBreakWithOffset(typesetter, startIndex, width, offset)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTTypesetterSuggestLineBreak func(typesetter CTTypesetterRef, startIndex int, width float64) int
var _cTTypesetterSuggestLineBreakErr error

// TryCTTypesetterSuggestLineBreak is like [CTTypesetterSuggestLineBreak] but returns an error
// instead of panicking if CTTypesetterSuggestLineBreak is unavailable at run time.
func TryCTTypesetterSuggestLineBreak(typesetter CTTypesetterRef, startIndex int, width float64) (int, error) {
	if _cTTypesetterSuggestLineBreak == nil {
		return 0, symbolCallError("CTTypesetterSuggestLineBreak", "10.5", _cTTypesetterSuggestLineBreakErr)
	}
	return _cTTypesetterSuggestLineBreak(typesetter, startIndex, width), nil
}

// CTTypesetterSuggestLineBreak suggests a contextual line breakpoint based on the width provided.
//
// It panics if CTTypesetterSuggestLineBreak is unavailable at run time;
// use [TryCTTypesetterSuggestLineBreak] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTTypesetterSuggestLineBreak(_:_:_:)
func CTTypesetterSuggestLineBreak(typesetter CTTypesetterRef, startIndex int, width float64) int {
	result, callErr := TryCTTypesetterSuggestLineBreak(typesetter, startIndex, width)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTTypesetterSuggestLineBreakWithOffset func(typesetter CTTypesetterRef, startIndex int, width float64, offset float64) int
var _cTTypesetterSuggestLineBreakWithOffsetErr error

// TryCTTypesetterSuggestLineBreakWithOffset is like [CTTypesetterSuggestLineBreakWithOffset] but returns an error
// instead of panicking if CTTypesetterSuggestLineBreakWithOffset is unavailable at run time.
func TryCTTypesetterSuggestLineBreakWithOffset(typesetter CTTypesetterRef, startIndex int, width float64, offset float64) (int, error) {
	if _cTTypesetterSuggestLineBreakWithOffset == nil {
		return 0, symbolCallError("CTTypesetterSuggestLineBreakWithOffset", "10.6", _cTTypesetterSuggestLineBreakWithOffsetErr)
	}
	return _cTTypesetterSuggestLineBreakWithOffset(typesetter, startIndex, width, offset), nil
}

// CTTypesetterSuggestLineBreakWithOffset suggests a contextual line breakpoint based on the width provided and the specified offset.
//
// It panics if CTTypesetterSuggestLineBreakWithOffset is unavailable at run time;
// use [TryCTTypesetterSuggestLineBreakWithOffset] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreText/CTTypesetterSuggestLineBreakWithOffset(_:_:_:_:)
func CTTypesetterSuggestLineBreakWithOffset(typesetter CTTypesetterRef, startIndex int, width float64, offset float64) int {
	result, callErr := TryCTTypesetterSuggestLineBreakWithOffset(typesetter, startIndex, width, offset)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_cTFontCollectionCopyExclusionDescriptors, &_cTFontCollectionCopyExclusionDescriptorsErr, frameworkHandle, "CTFontCollectionCopyExclusionDescriptors", "10.7")
	registerFunc(&_cTFontCollectionCopyFontAttribute, &_cTFontCollectionCopyFontAttributeErr, frameworkHandle, "CTFontCollectionCopyFontAttribute", "10.7")
	registerFunc(&_cTFontCollectionCopyFontAttributes, &_cTFontCollectionCopyFontAttributesErr, frameworkHandle, "CTFontCollectionCopyFontAttributes", "10.7")
	registerFunc(&_cTFontCollectionCopyQueryDescriptors, &_cTFontCollectionCopyQueryDescriptorsErr, frameworkHandle, "CTFontCollectionCopyQueryDescriptors", "10.7")
	registerFunc(&_cTFontCollectionCreateCopyWithFontDescriptors, &_cTFontCollectionCreateCopyWithFontDescriptorsErr, frameworkHandle, "CTFontCollectionCreateCopyWithFontDescriptors", "10.5")
	registerFunc(&_cTFontCollectionCreateFromAvailableFonts, &_cTFontCollectionCreateFromAvailableFontsErr, frameworkHandle, "CTFontCollectionCreateFromAvailableFonts", "10.5")
	registerFunc(&_cTFontCollectionCreateMatchingFontDescriptors, &_cTFontCollectionCreateMatchingFontDescriptorsErr, frameworkHandle, "CTFontCollectionCreateMatchingFontDescriptors", "10.5")
	registerFunc(&_cTFontCollectionCreateMatchingFontDescriptorsForFamily, &_cTFontCollectionCreateMatchingFontDescriptorsForFamilyErr, frameworkHandle, "CTFontCollectionCreateMatchingFontDescriptorsForFamily", "10.7")
	registerFunc(&_cTFontCollectionCreateMatchingFontDescriptorsSortedWithCallback, &_cTFontCollectionCreateMatchingFontDescriptorsSortedWithCallbackErr, frameworkHandle, "CTFontCollectionCreateMatchingFontDescriptorsSortedWithCallback", "10.5")
	registerFunc(&_cTFontCollectionCreateMatchingFontDescriptorsWithOptions, &_cTFontCollectionCreateMatchingFontDescriptorsWithOptionsErr, frameworkHandle, "CTFontCollectionCreateMatchingFontDescriptorsWithOptions", "10.7")
	registerFunc(&_cTFontCollectionCreateMutableCopy, &_cTFontCollectionCreateMutableCopyErr, frameworkHandle, "CTFontCollectionCreateMutableCopy", "10.7")
	registerFunc(&_cTFontCollectionCreateWithFontDescriptors, &_cTFontCollectionCreateWithFontDescriptorsErr, frameworkHandle, "CTFontCollectionCreateWithFontDescriptors", "10.5")
	registerFunc(&_cTFontCollectionGetTypeID, &_cTFontCollectionGetTypeIDErr, frameworkHandle, "CTFontCollectionGetTypeID", "10.5")
	registerFunc(&_cTFontCollectionSetExclusionDescriptors, &_cTFontCollectionSetExclusionDescriptorsErr, frameworkHandle, "CTFontCollectionSetExclusionDescriptors", "10.7")
	registerFunc(&_cTFontCollectionSetQueryDescriptors, &_cTFontCollectionSetQueryDescriptorsErr, frameworkHandle, "CTFontCollectionSetQueryDescriptors", "10.7")
	registerFunc(&_cTFontCopyAttribute, &_cTFontCopyAttributeErr, frameworkHandle, "CTFontCopyAttribute", "10.5")
	registerFunc(&_cTFontCopyAvailableTables, &_cTFontCopyAvailableTablesErr, frameworkHandle, "CTFontCopyAvailableTables", "10.5")
	registerFunc(&_cTFontCopyCharacterSet, &_cTFontCopyCharacterSetErr, frameworkHandle, "CTFontCopyCharacterSet", "10.5")
	registerFunc(&_cTFontCopyDefaultCascadeListForLanguages, &_cTFontCopyDefaultCascadeListForLanguagesErr, frameworkHandle, "CTFontCopyDefaultCascadeListForLanguages", "10.8")
	registerFunc(&_cTFontCopyDisplayName, &_cTFontCopyDisplayNameErr, frameworkHandle, "CTFontCopyDisplayName", "10.5")
	registerFunc(&_cTFontCopyFamilyName, &_cTFontCopyFamilyNameErr, frameworkHandle, "CTFontCopyFamilyName", "10.5")
	registerFunc(&_cTFontCopyFeatureSettings, &_cTFontCopyFeatureSettingsErr, frameworkHandle, "CTFontCopyFeatureSettings", "10.5")
	registerFunc(&_cTFontCopyFeatures, &_cTFontCopyFeaturesErr, frameworkHandle, "CTFontCopyFeatures", "10.5")
	registerFunc(&_cTFontCopyFontDescriptor, &_cTFontCopyFontDescriptorErr, frameworkHandle, "CTFontCopyFontDescriptor", "10.5")
	registerFunc(&_cTFontCopyFullName, &_cTFontCopyFullNameErr, frameworkHandle, "CTFontCopyFullName", "10.5")
	registerFunc(&_cTFontCopyGraphicsFont, &_cTFontCopyGraphicsFontErr, frameworkHandle, "CTFontCopyGraphicsFont", "10.5")
	registerFunc(&_cTFontCopyLocalizedName, &_cTFontCopyLocalizedNameErr, frameworkHandle, "CTFontCopyLocalizedName", "10.5")
	registerFunc(&_cTFontCopyName, &_cTFontCopyNameErr, frameworkHandle, "CTFontCopyName", "10.5")
	registerFunc(&_cTFontCopyNameForGlyph, &_cTFontCopyNameForGlyphErr, frameworkHandle, "CTFontCopyNameForGlyph", "10.8")
	registerFunc(&_cTFontCopyPostScriptName, &_cTFontCopyPostScriptNameErr, frameworkHandle, "CTFontCopyPostScriptName", "10.5")
	registerFunc(&_cTFontCopySupportedLanguages, &_cTFontCopySupportedLanguagesErr, frameworkHandle, "CTFontCopySupportedLanguages", "10.5")
	registerFunc(&_cTFontCopyTable, &_cTFontCopyTableErr, frameworkHandle, "CTFontCopyTable", "10.5")
	registerFunc(&_cTFontCopyTraits, &_cTFontCopyTraitsErr, frameworkHandle, "CTFontCopyTraits", "10.5")
	registerFunc(&_cTFontCopyVariation, &_cTFontCopyVariationErr, frameworkHandle, "CTFontCopyVariation", "10.5")
	registerFunc(&_cTFontCopyVariationAxes, &_cTFontCopyVariationAxesErr, frameworkHandle, "CTFontCopyVariationAxes", "10.5")
	registerFunc(&_cTFontCreateCopyWithAttributes, &_cTFontCreateCopyWithAttributesErr, frameworkHandle, "CTFontCreateCopyWithAttributes", "10.5")
	registerFunc(&_cTFontCreateCopyWithFamily, &_cTFontCreateCopyWithFamilyErr, frameworkHandle, "CTFontCreateCopyWithFamily", "10.5")
	registerFunc(&_cTFontCreateCopyWithSymbolicTraits, &_cTFontCreateCopyWithSymbolicTraitsErr, frameworkHandle, "CTFontCreateCopyWithSymbolicTraits", "10.5")
	registerFunc(&_cTFontCreateForString, &_cTFontCreateForStringErr, frameworkHandle, "CTFontCreateForString", "10.5")
	registerFunc(&_cTFontCreateForStringWithLanguage, &_cTFontCreateForStringWithLanguageErr, frameworkHandle, "CTFontCreateForStringWithLanguage", "10.9")
	registerFunc(&_cTFontCreatePathForGlyph, &_cTFontCreatePathForGlyphErr, frameworkHandle, "CTFontCreatePathForGlyph", "10.5")
	registerFunc(&_cTFontCreateUIFontForLanguage, &_cTFontCreateUIFontForLanguageErr, frameworkHandle, "CTFontCreateUIFontForLanguage", "10.5")
	registerFunc(&_cTFontCreateWithFontDescriptor, &_cTFontCreateWithFontDescriptorErr, frameworkHandle, "CTFontCreateWithFontDescriptor", "10.5")
	registerFunc(&_cTFontCreateWithFontDescriptorAndOptions, &_cTFontCreateWithFontDescriptorAndOptionsErr, frameworkHandle, "CTFontCreateWithFontDescriptorAndOptions", "10.6")
	registerFunc(&_cTFontCreateWithGraphicsFont, &_cTFontCreateWithGraphicsFontErr, frameworkHandle, "CTFontCreateWithGraphicsFont", "10.5")
	registerFunc(&_cTFontCreateWithName, &_cTFontCreateWithNameErr, frameworkHandle, "CTFontCreateWithName", "10.5")
	registerFunc(&_cTFontCreateWithNameAndOptions, &_cTFontCreateWithNameAndOptionsErr, frameworkHandle, "CTFontCreateWithNameAndOptions", "10.6")
	registerFunc(&_cTFontCreateWithPlatformFont, &_cTFontCreateWithPlatformFontErr, frameworkHandle, "CTFontCreateWithPlatformFont", "10.5")
	registerFunc(&_cTFontCreateWithQuickdrawInstance, &_cTFontCreateWithQuickdrawInstanceErr, frameworkHandle, "CTFontCreateWithQuickdrawInstance", "10.5")
	registerFunc(&_cTFontDescriptorCopyAttribute, &_cTFontDescriptorCopyAttributeErr, frameworkHandle, "CTFontDescriptorCopyAttribute", "10.5")
	registerFunc(&_cTFontDescriptorCopyAttributes, &_cTFontDescriptorCopyAttributesErr, frameworkHandle, "CTFontDescriptorCopyAttributes", "10.5")
	registerFunc(&_cTFontDescriptorCopyLocalizedAttribute, &_cTFontDescriptorCopyLocalizedAttributeErr, frameworkHandle, "CTFontDescriptorCopyLocalizedAttribute", "10.5")
	registerFunc(&_cTFontDescriptorCreateCopyWithAttributes, &_cTFontDescriptorCreateCopyWithAttributesErr, frameworkHandle, "CTFontDescriptorCreateCopyWithAttributes", "10.5")
	registerFunc(&_cTFontDescriptorCreateCopyWithFamily, &_cTFontDescriptorCreateCopyWithFamilyErr, frameworkHandle, "CTFontDescriptorCreateCopyWithFamily", "10.9")
	registerFunc(&_cTFontDescriptorCreateCopyWithFeature, &_cTFontDescriptorCreateCopyWithFeatureErr, frameworkHandle, "CTFontDescriptorCreateCopyWithFeature", "10.5")
	registerFunc(&_cTFontDescriptorCreateCopyWithSymbolicTraits, &_cTFontDescriptorCreateCopyWithSymbolicTraitsErr, frameworkHandle, "CTFontDescriptorCreateCopyWithSymbolicTraits", "10.9")
	registerFunc(&_cTFontDescriptorCreateCopyWithVariation, &_cTFontDescriptorCreateCopyWithVariationErr, frameworkHandle, "CTFontDescriptorCreateCopyWithVariation", "10.5")
	registerFunc(&_cTFontDescriptorCreateMatchingFontDescriptor, &_cTFontDescriptorCreateMatchingFontDescriptorErr, frameworkHandle, "CTFontDescriptorCreateMatchingFontDescriptor", "10.5")
	registerFunc(&_cTFontDescriptorCreateMatchingFontDescriptors, &_cTFontDescriptorCreateMatchingFontDescriptorsErr, frameworkHandle, "CTFontDescriptorCreateMatchingFontDescriptors", "10.5")
	registerFunc(&_cTFontDescriptorCreateWithAttributes, &_cTFontDescriptorCreateWithAttributesErr, frameworkHandle, "CTFontDescriptorCreateWithAttributes", "10.5")
	registerFunc(&_cTFontDescriptorCreateWithNameAndSize, &_cTFontDescriptorCreateWithNameAndSizeErr, frameworkHandle, "CTFontDescriptorCreateWithNameAndSize", "10.5")
	registerFunc(&_cTFontDescriptorGetTypeID, &_cTFontDescriptorGetTypeIDErr, frameworkHandle, "CTFontDescriptorGetTypeID", "10.5")
	registerFunc(&_cTFontDescriptorMatchFontDescriptorsWithProgressHandler, &_cTFontDescriptorMatchFontDescriptorsWithProgressHandlerErr, frameworkHandle, "CTFontDescriptorMatchFontDescriptorsWithProgressHandler", "10.9")
	registerFunc(&_cTFontDrawGlyphs, &_cTFontDrawGlyphsErr, frameworkHandle, "CTFontDrawGlyphs", "10.7")
	registerFunc(&_cTFontDrawImageFromAdaptiveImageProviderAtPoint, &_cTFontDrawImageFromAdaptiveImageProviderAtPointErr, frameworkHandle, "CTFontDrawImageFromAdaptiveImageProviderAtPoint", "15.0")
	registerFunc(&_cTFontGetAdvancesForGlyphs, &_cTFontGetAdvancesForGlyphsErr, frameworkHandle, "CTFontGetAdvancesForGlyphs", "10.5")
	registerFunc(&_cTFontGetAscent, &_cTFontGetAscentErr, frameworkHandle, "CTFontGetAscent", "10.5")
	registerFunc(&_cTFontGetBoundingBox, &_cTFontGetBoundingBoxErr, frameworkHandle, "CTFontGetBoundingBox", "10.5")
	registerFunc(&_cTFontGetBoundingRectsForGlyphs, &_cTFontGetBoundingRectsForGlyphsErr, frameworkHandle, "CTFontGetBoundingRectsForGlyphs", "10.5")
	registerFunc(&_cTFontGetCapHeight, &_cTFontGetCapHeightErr, frameworkHandle, "CTFontGetCapHeight", "10.5")
	registerFunc(&_cTFontGetDescent, &_cTFontGetDescentErr, frameworkHandle, "CTFontGetDescent", "10.5")
	registerFunc(&_cTFontGetGlyphCount, &_cTFontGetGlyphCountErr, frameworkHandle, "CTFontGetGlyphCount", "10.5")
	registerFunc(&_cTFontGetGlyphWithName, &_cTFontGetGlyphWithNameErr, frameworkHandle, "CTFontGetGlyphWithName", "10.5")
	registerFunc(&_cTFontGetGlyphsForCharacters, &_cTFontGetGlyphsForCharactersErr, frameworkHandle, "CTFontGetGlyphsForCharacters", "10.5")
	registerFunc(&_cTFontGetLeading, &_cTFontGetLeadingErr, frameworkHandle, "CTFontGetLeading", "10.5")
	registerFunc(&_cTFontGetLigatureCaretPositions, &_cTFontGetLigatureCaretPositionsErr, frameworkHandle, "CTFontGetLigatureCaretPositions", "10.5")
	registerFunc(&_cTFontGetMatrix, &_cTFontGetMatrixErr, frameworkHandle, "CTFontGetMatrix", "10.5")
	registerFunc(&_cTFontGetOpticalBoundsForGlyphs, &_cTFontGetOpticalBoundsForGlyphsErr, frameworkHandle, "CTFontGetOpticalBoundsForGlyphs", "10.8")
	registerFunc(&_cTFontGetPlatformFont, &_cTFontGetPlatformFontErr, frameworkHandle, "CTFontGetPlatformFont", "10.5")
	registerFunc(&_cTFontGetSize, &_cTFontGetSizeErr, frameworkHandle, "CTFontGetSize", "10.5")
	registerFunc(&_cTFontGetSlantAngle, &_cTFontGetSlantAngleErr, frameworkHandle, "CTFontGetSlantAngle", "10.5")
	registerFunc(&_cTFontGetStringEncoding, &_cTFontGetStringEncodingErr, frameworkHandle, "CTFontGetStringEncoding", "10.5")
	registerFunc(&_cTFontGetSymbolicTraits, &_cTFontGetSymbolicTraitsErr, frameworkHandle, "CTFontGetSymbolicTraits", "10.5")
	registerFunc(&_cTFontGetTypeID, &_cTFontGetTypeIDErr, frameworkHandle, "CTFontGetTypeID", "10.5")
	registerFunc(&_cTFontGetTypographicBoundsForAdaptiveImageProvider, &_cTFontGetTypographicBoundsForAdaptiveImageProviderErr, frameworkHandle, "CTFontGetTypographicBoundsForAdaptiveImageProvider", "15.0")
	registerFunc(&_cTFontGetUIFontType, &_cTFontGetUIFontTypeErr, frameworkHandle, "CTFontGetUIFontType", "10.15")
	registerFunc(&_cTFontGetUnderlinePosition, &_cTFontGetUnderlinePositionErr, frameworkHandle, "CTFontGetUnderlinePosition", "10.5")
	registerFunc(&_cTFontGetUnderlineThickness, &_cTFontGetUnderlineThicknessErr, frameworkHandle, "CTFontGetUnderlineThickness", "10.5")
	registerFunc(&_cTFontGetUnitsPerEm, &_cTFontGetUnitsPerEmErr, frameworkHandle, "CTFontGetUnitsPerEm", "10.5")
	registerFunc(&_cTFontGetVerticalTranslationsForGlyphs, &_cTFontGetVerticalTranslationsForGlyphsErr, frameworkHandle, "CTFontGetVerticalTranslationsForGlyphs", "10.5")
	registerFunc(&_cTFontGetXHeight, &_cTFontGetXHeightErr, frameworkHandle, "CTFontGetXHeight", "10.5")
	registerFunc(&_cTFontHasTable, &_cTFontHasTableErr, frameworkHandle, "CTFontHasTable", "10.15")
	registerFunc(&_cTFontManagerCompareFontFamilyNames, &_cTFontManagerCompareFontFamilyNamesErr, frameworkHandle, "CTFontManagerCompareFontFamilyNames", "10.6")
	registerFunc(&_cTFontManagerCopyAvailableFontFamilyNames, &_cTFontManagerCopyAvailableFontFamilyNamesErr, frameworkHandle, "CTFontManagerCopyAvailableFontFamilyNames", "10.6")
	registerFunc(&_cTFontManagerCopyAvailableFontURLs, &_cTFontManagerCopyAvailableFontURLsErr, frameworkHandle, "CTFontManagerCopyAvailableFontURLs", "10.6")
	registerFunc(&_cTFontManagerCopyAvailablePostScriptNames, &_cTFontManagerCopyAvailablePostScriptNamesErr, frameworkHandle, "CTFontManagerCopyAvailablePostScriptNames", "10.6")
	registerFunc(&_cTFontManagerCreateFontDescriptorFromData, &_cTFontManagerCreateFontDescriptorFromDataErr, frameworkHandle, "CTFontManagerCreateFontDescriptorFromData", "10.7")
	registerFunc(&_cTFontManagerCreateFontDescriptorsFromData, &_cTFontManagerCreateFontDescriptorsFromDataErr, frameworkHandle, "CTFontManagerCreateFontDescriptorsFromData", "10.13")
	registerFunc(&_cTFontManagerCreateFontDescriptorsFromURL, &_cTFontManagerCreateFontDescriptorsFromURLErr, frameworkHandle, "CTFontManagerCreateFontDescriptorsFromURL", "10.6")
	registerFunc(&_cTFontManagerCreateFontRequestRunLoopSource, &_cTFontManagerCreateFontRequestRunLoopSourceErr, frameworkHandle, "CTFontManagerCreateFontRequestRunLoopSource", "10.6")
	registerFunc(&_cTFontManagerEnableFontDescriptors, &_cTFontManagerEnableFontDescriptorsErr, frameworkHandle, "CTFontManagerEnableFontDescriptors", "10.6")
	registerFunc(&_cTFontManagerGetAutoActivationSetting, &_cTFontManagerGetAutoActivationSettingErr, frameworkHandle, "CTFontManagerGetAutoActivationSetting", "10.6")
	registerFunc(&_cTFontManagerGetScopeForURL, &_cTFontManagerGetScopeForURLErr, frameworkHandle, "CTFontManagerGetScopeForURL", "10.6")
	registerFunc(&_cTFontManagerIsSupportedFont, &_cTFontManagerIsSupportedFontErr, frameworkHandle, "CTFontManagerIsSupportedFont", "10.6")
	registerFunc(&_cTFontManagerRegisterFontDescriptors, &_cTFontManagerRegisterFontDescriptorsErr, frameworkHandle, "CTFontManagerRegisterFontDescriptors", "10.15")
	registerFunc(&_cTFontManagerRegisterFontURLs, &_cTFontManagerRegisterFontURLsErr, frameworkHandle, "CTFontManagerRegisterFontURLs", "10.15")
	registerFunc(&_cTFontManagerRegisterFontsForURL, &_cTFontManagerRegisterFontsForURLErr, frameworkHandle, "CTFontManagerRegisterFontsForURL", "10.6")
	registerFunc(&_cTFontManagerRegisterFontsForURLs, &_cTFontManagerRegisterFontsForURLsErr, frameworkHandle, "CTFontManagerRegisterFontsForURLs", "10.6")
	registerFunc(&_cTFontManagerRegisterGraphicsFont, &_cTFontManagerRegisterGraphicsFontErr, frameworkHandle, "CTFontManagerRegisterGraphicsFont", "10.8")
	registerFunc(&_cTFontManagerSetAutoActivationSetting, &_cTFontManagerSetAutoActivationSettingErr, frameworkHandle, "CTFontManagerSetAutoActivationSetting", "10.6")
	registerFunc(&_cTFontManagerUnregisterFontDescriptors, &_cTFontManagerUnregisterFontDescriptorsErr, frameworkHandle, "CTFontManagerUnregisterFontDescriptors", "10.15")
	registerFunc(&_cTFontManagerUnregisterFontURLs, &_cTFontManagerUnregisterFontURLsErr, frameworkHandle, "CTFontManagerUnregisterFontURLs", "10.15")
	registerFunc(&_cTFontManagerUnregisterFontsForURL, &_cTFontManagerUnregisterFontsForURLErr, frameworkHandle, "CTFontManagerUnregisterFontsForURL", "10.6")
	registerFunc(&_cTFontManagerUnregisterFontsForURLs, &_cTFontManagerUnregisterFontsForURLsErr, frameworkHandle, "CTFontManagerUnregisterFontsForURLs", "10.6")
	registerFunc(&_cTFontManagerUnregisterGraphicsFont, &_cTFontManagerUnregisterGraphicsFontErr, frameworkHandle, "CTFontManagerUnregisterGraphicsFont", "10.8")
	registerFunc(&_cTFrameDraw, &_cTFrameDrawErr, frameworkHandle, "CTFrameDraw", "10.5")
	registerFunc(&_cTFrameGetFrameAttributes, &_cTFrameGetFrameAttributesErr, frameworkHandle, "CTFrameGetFrameAttributes", "10.5")
	registerFunc(&_cTFrameGetLineOrigins, &_cTFrameGetLineOriginsErr, frameworkHandle, "CTFrameGetLineOrigins", "10.5")
	registerFunc(&_cTFrameGetLines, &_cTFrameGetLinesErr, frameworkHandle, "CTFrameGetLines", "10.5")
	registerFunc(&_cTFrameGetPath, &_cTFrameGetPathErr, frameworkHandle, "CTFrameGetPath", "10.5")
	registerFunc(&_cTFrameGetStringRange, &_cTFrameGetStringRangeErr, frameworkHandle, "CTFrameGetStringRange", "10.5")
	registerFunc(&_cTFrameGetTypeID, &_cTFrameGetTypeIDErr, frameworkHandle, "CTFrameGetTypeID", "10.5")
	registerFunc(&_cTFrameGetVisibleStringRange, &_cTFrameGetVisibleStringRangeErr, frameworkHandle, "CTFrameGetVisibleStringRange", "10.5")
	registerFunc(&_cTFramesetterCreateFrame, &_cTFramesetterCreateFrameErr, frameworkHandle, "CTFramesetterCreateFrame", "10.5")
	registerFunc(&_cTFramesetterCreateWithAttributedString, &_cTFramesetterCreateWithAttributedStringErr, frameworkHandle, "CTFramesetterCreateWithAttributedString", "10.5")
	registerFunc(&_cTFramesetterCreateWithTypesetter, &_cTFramesetterCreateWithTypesetterErr, frameworkHandle, "CTFramesetterCreateWithTypesetter", "10.14")
	registerFunc(&_cTFramesetterGetTypeID, &_cTFramesetterGetTypeIDErr, frameworkHandle, "CTFramesetterGetTypeID", "10.5")
	registerFunc(&_cTFramesetterGetTypesetter, &_cTFramesetterGetTypesetterErr, frameworkHandle, "CTFramesetterGetTypesetter", "10.5")
	registerFunc(&_cTFramesetterSuggestFrameSizeWithConstraints, &_cTFramesetterSuggestFrameSizeWithConstraintsErr, frameworkHandle, "CTFramesetterSuggestFrameSizeWithConstraints", "10.5")
	registerFunc(&_cTGetCoreTextVersion, &_cTGetCoreTextVersionErr, frameworkHandle, "CTGetCoreTextVersion", "10.5")
	registerFunc(&_cTGlyphInfoCreateWithCharacterIdentifier, &_cTGlyphInfoCreateWithCharacterIdentifierErr, frameworkHandle, "CTGlyphInfoCreateWithCharacterIdentifier", "10.5")
	registerFunc(&_cTGlyphInfoCreateWithGlyph, &_cTGlyphInfoCreateWithGlyphErr, frameworkHandle, "CTGlyphInfoCreateWithGlyph", "10.5")
	registerFunc(&_cTGlyphInfoCreateWithGlyphName, &_cTGlyphInfoCreateWithGlyphNameErr, frameworkHandle, "CTGlyphInfoCreateWithGlyphName", "10.5")
	registerFunc(&_cTGlyphInfoGetCharacterCollection, &_cTGlyphInfoGetCharacterCollectionErr, frameworkHandle, "CTGlyphInfoGetCharacterCollection", "10.5")
	registerFunc(&_cTGlyphInfoGetCharacterIdentifier, &_cTGlyphInfoGetCharacterIdentifierErr, frameworkHandle, "CTGlyphInfoGetCharacterIdentifier", "10.5")
	registerFunc(&_cTGlyphInfoGetGlyph, &_cTGlyphInfoGetGlyphErr, frameworkHandle, "CTGlyphInfoGetGlyph", "10.15")
	registerFunc(&_cTGlyphInfoGetGlyphName, &_cTGlyphInfoGetGlyphNameErr, frameworkHandle, "CTGlyphInfoGetGlyphName", "10.5")
	registerFunc(&_cTGlyphInfoGetTypeID, &_cTGlyphInfoGetTypeIDErr, frameworkHandle, "CTGlyphInfoGetTypeID", "10.5")
	registerFunc(&_cTLineCreateJustifiedLine, &_cTLineCreateJustifiedLineErr, frameworkHandle, "CTLineCreateJustifiedLine", "10.5")
	registerFunc(&_cTLineCreateTruncatedLine, &_cTLineCreateTruncatedLineErr, frameworkHandle, "CTLineCreateTruncatedLine", "10.5")
	registerFunc(&_cTLineCreateWithAttributedString, &_cTLineCreateWithAttributedStringErr, frameworkHandle, "CTLineCreateWithAttributedString", "10.5")
	registerFunc(&_cTLineDraw, &_cTLineDrawErr, frameworkHandle, "CTLineDraw", "10.5")
	registerFunc(&_cTLineEnumerateCaretOffsets, &_cTLineEnumerateCaretOffsetsErr, frameworkHandle, "CTLineEnumerateCaretOffsets", "10.11")
	registerFunc(&_cTLineGetBoundsWithOptions, &_cTLineGetBoundsWithOptionsErr, frameworkHandle, "CTLineGetBoundsWithOptions", "10.8")
	registerFunc(&_cTLineGetGlyphCount, &_cTLineGetGlyphCountErr, frameworkHandle, "CTLineGetGlyphCount", "10.5")
	registerFunc(&_cTLineGetGlyphRuns, &_cTLineGetGlyphRunsErr, frameworkHandle, "CTLineGetGlyphRuns", "10.5")
	registerFunc(&_cTLineGetImageBounds, &_cTLineGetImageBoundsErr, frameworkHandle, "CTLineGetImageBounds", "10.5")
	registerFunc(&_cTLineGetOffsetForStringIndex, &_cTLineGetOffsetForStringIndexErr, frameworkHandle, "CTLineGetOffsetForStringIndex", "10.5")
	registerFunc(&_cTLineGetPenOffsetForFlush, &_cTLineGetPenOffsetForFlushErr, frameworkHandle, "CTLineGetPenOffsetForFlush", "10.5")
	registerFunc(&_cTLineGetStringIndexForPosition, &_cTLineGetStringIndexForPositionErr, frameworkHandle, "CTLineGetStringIndexForPosition", "10.5")
	registerFunc(&_cTLineGetStringRange, &_cTLineGetStringRangeErr, frameworkHandle, "CTLineGetStringRange", "10.5")
	registerFunc(&_cTLineGetTrailingWhitespaceWidth, &_cTLineGetTrailingWhitespaceWidthErr, frameworkHandle, "CTLineGetTrailingWhitespaceWidth", "10.5")
	registerFunc(&_cTLineGetTypeID, &_cTLineGetTypeIDErr, frameworkHandle, "CTLineGetTypeID", "10.5")
	registerFunc(&_cTLineGetTypographicBounds, &_cTLineGetTypographicBoundsErr, frameworkHandle, "CTLineGetTypographicBounds", "10.5")
	registerFunc(&_cTParagraphStyleCreate, &_cTParagraphStyleCreateErr, frameworkHandle, "CTParagraphStyleCreate", "10.5")
	registerFunc(&_cTParagraphStyleCreateCopy, &_cTParagraphStyleCreateCopyErr, frameworkHandle, "CTParagraphStyleCreateCopy", "10.5")
	registerFunc(&_cTParagraphStyleGetTypeID, &_cTParagraphStyleGetTypeIDErr, frameworkHandle, "CTParagraphStyleGetTypeID", "10.5")
	registerFunc(&_cTParagraphStyleGetValueForSpecifier, &_cTParagraphStyleGetValueForSpecifierErr, frameworkHandle, "CTParagraphStyleGetValueForSpecifier", "10.5")
	registerFunc(&_cTRubyAnnotationCreate, &_cTRubyAnnotationCreateErr, frameworkHandle, "CTRubyAnnotationCreate", "10.10")
	registerFunc(&_cTRubyAnnotationCreateCopy, &_cTRubyAnnotationCreateCopyErr, frameworkHandle, "CTRubyAnnotationCreateCopy", "10.10")
	registerFunc(&_cTRubyAnnotationCreateWithAttributes, &_cTRubyAnnotationCreateWithAttributesErr, frameworkHandle, "CTRubyAnnotationCreateWithAttributes", "10.12")
	registerFunc(&_cTRubyAnnotationGetAlignment, &_cTRubyAnnotationGetAlignmentErr, frameworkHandle, "CTRubyAnnotationGetAlignment", "10.10")
	registerFunc(&_cTRubyAnnotationGetOverhang, &_cTRubyAnnotationGetOverhangErr, frameworkHandle, "CTRubyAnnotationGetOverhang", "10.10")
	registerFunc(&_cTRubyAnnotationGetSizeFactor, &_cTRubyAnnotationGetSizeFactorErr, frameworkHandle, "CTRubyAnnotationGetSizeFactor", "10.10")
	registerFunc(&_cTRubyAnnotationGetTextForPosition, &_cTRubyAnnotationGetTextForPositionErr, frameworkHandle, "CTRubyAnnotationGetTextForPosition", "10.10")
	registerFunc(&_cTRubyAnnotationGetTypeID, &_cTRubyAnnotationGetTypeIDErr, frameworkHandle, "CTRubyAnnotationGetTypeID", "10.10")
	registerFunc(&_cTRunDelegateCreate, &_cTRunDelegateCreateErr, frameworkHandle, "CTRunDelegateCreate", "10.5")
	registerFunc(&_cTRunDelegateGetRefCon, &_cTRunDelegateGetRefConErr, frameworkHandle, "CTRunDelegateGetRefCon", "10.5")
	registerFunc(&_cTRunDelegateGetTypeID, &_cTRunDelegateGetTypeIDErr, frameworkHandle, "CTRunDelegateGetTypeID", "10.5")
	registerFunc(&_cTRunDraw, &_cTRunDrawErr, frameworkHandle, "CTRunDraw", "10.5")
	registerFunc(&_cTRunGetAdvances, &_cTRunGetAdvancesErr, frameworkHandle, "CTRunGetAdvances", "10.5")
	registerFunc(&_cTRunGetAdvancesPtr, &_cTRunGetAdvancesPtrErr, frameworkHandle, "CTRunGetAdvancesPtr", "10.5")
	registerFunc(&_cTRunGetAttributes, &_cTRunGetAttributesErr, frameworkHandle, "CTRunGetAttributes", "10.5")
	registerFunc(&_cTRunGetBaseAdvancesAndOrigins, &_cTRunGetBaseAdvancesAndOriginsErr, frameworkHandle, "CTRunGetBaseAdvancesAndOrigins", "10.11")
	registerFunc(&_cTRunGetGlyphCount, &_cTRunGetGlyphCountErr, frameworkHandle, "CTRunGetGlyphCount", "10.5")
	registerFunc(&_cTRunGetGlyphs, &_cTRunGetGlyphsErr, frameworkHandle, "CTRunGetGlyphs", "10.5")
	registerFunc(&_cTRunGetGlyphsPtr, &_cTRunGetGlyphsPtrErr, frameworkHandle, "CTRunGetGlyphsPtr", "10.5")
	registerFunc(&_cTRunGetImageBounds, &_cTRunGetImageBoundsErr, frameworkHandle, "CTRunGetImageBounds", "10.5")
	registerFunc(&_cTRunGetPositions, &_cTRunGetPositionsErr, frameworkHandle, "CTRunGetPositions", "10.5")
	registerFunc(&_cTRunGetPositionsPtr, &_cTRunGetPositionsPtrErr, frameworkHandle, "CTRunGetPositionsPtr", "10.5")
	registerFunc(&_cTRunGetStatus, &_cTRunGetStatusErr, frameworkHandle, "CTRunGetStatus", "10.5")
	registerFunc(&_cTRunGetStringIndices, &_cTRunGetStringIndicesErr, frameworkHandle, "CTRunGetStringIndices", "10.5")
	registerFunc(&_cTRunGetStringIndicesPtr, &_cTRunGetStringIndicesPtrErr, frameworkHandle, "CTRunGetStringIndicesPtr", "10.5")
	registerFunc(&_cTRunGetStringRange, &_cTRunGetStringRangeErr, frameworkHandle, "CTRunGetStringRange", "10.5")
	registerFunc(&_cTRunGetTextMatrix, &_cTRunGetTextMatrixErr, frameworkHandle, "CTRunGetTextMatrix", "10.5")
	registerFunc(&_cTRunGetTypeID, &_cTRunGetTypeIDErr, frameworkHandle, "CTRunGetTypeID", "10.5")
	registerFunc(&_cTRunGetTypographicBounds, &_cTRunGetTypographicBoundsErr, frameworkHandle, "CTRunGetTypographicBounds", "10.5")
	registerFunc(&_cTTextTabCreate, &_cTTextTabCreateErr, frameworkHandle, "CTTextTabCreate", "10.5")
	registerFunc(&_cTTextTabGetAlignment, &_cTTextTabGetAlignmentErr, frameworkHandle, "CTTextTabGetAlignment", "10.5")
	registerFunc(&_cTTextTabGetLocation, &_cTTextTabGetLocationErr, frameworkHandle, "CTTextTabGetLocation", "10.5")
	registerFunc(&_cTTextTabGetOptions, &_cTTextTabGetOptionsErr, frameworkHandle, "CTTextTabGetOptions", "10.5")
	registerFunc(&_cTTextTabGetTypeID, &_cTTextTabGetTypeIDErr, frameworkHandle, "CTTextTabGetTypeID", "10.5")
	registerFunc(&_cTTypesetterCreateLine, &_cTTypesetterCreateLineErr, frameworkHandle, "CTTypesetterCreateLine", "10.5")
	registerFunc(&_cTTypesetterCreateLineWithOffset, &_cTTypesetterCreateLineWithOffsetErr, frameworkHandle, "CTTypesetterCreateLineWithOffset", "10.6")
	registerFunc(&_cTTypesetterCreateWithAttributedString, &_cTTypesetterCreateWithAttributedStringErr, frameworkHandle, "CTTypesetterCreateWithAttributedString", "10.5")
	registerFunc(&_cTTypesetterCreateWithAttributedStringAndOptions, &_cTTypesetterCreateWithAttributedStringAndOptionsErr, frameworkHandle, "CTTypesetterCreateWithAttributedStringAndOptions", "10.5")
	registerFunc(&_cTTypesetterGetTypeID, &_cTTypesetterGetTypeIDErr, frameworkHandle, "CTTypesetterGetTypeID", "10.5")
	registerFunc(&_cTTypesetterSuggestClusterBreak, &_cTTypesetterSuggestClusterBreakErr, frameworkHandle, "CTTypesetterSuggestClusterBreak", "10.5")
	registerFunc(&_cTTypesetterSuggestClusterBreakWithOffset, &_cTTypesetterSuggestClusterBreakWithOffsetErr, frameworkHandle, "CTTypesetterSuggestClusterBreakWithOffset", "10.6")
	registerFunc(&_cTTypesetterSuggestLineBreak, &_cTTypesetterSuggestLineBreakErr, frameworkHandle, "CTTypesetterSuggestLineBreak", "10.5")
	registerFunc(&_cTTypesetterSuggestLineBreakWithOffset, &_cTTypesetterSuggestLineBreakWithOffsetErr, frameworkHandle, "CTTypesetterSuggestLineBreakWithOffset", "10.6")
}
