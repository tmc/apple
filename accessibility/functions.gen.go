// Code generated from Apple documentation for Accessibility. DO NOT EDIT.

package accessibility

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/foundation"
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
		return fmt.Sprintf("Accessibility: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("Accessibility: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("Accessibility: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("Accessibility: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in Accessibility, whether or not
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
		return 0, fmt.Errorf("Accessibility: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the Accessibility C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the Accessibility C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the Accessibility symbol name into fptr, which must be a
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
			err = fmt.Errorf("Accessibility: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _aXAnimatedImagesEnabledSymbol uintptr
var _aXAnimatedImagesEnabledErr error

// TryAXAnimatedImagesEnabled is like [AXAnimatedImagesEnabled] but returns an error
// instead of panicking if AXAnimatedImagesEnabled is unavailable at run time.
func TryAXAnimatedImagesEnabled() (bool, error) {
	if _aXAnimatedImagesEnabledSymbol == 0 {
		return false, symbolCallError("AXAnimatedImagesEnabled", "14.0", _aXAnimatedImagesEnabledErr)
	}
	_r1 := appleffi.Call0(_aXAnimatedImagesEnabledSymbol)
	return byte(_r1) != 0, nil
}

// AXAnimatedImagesEnabled.
//
// It panics if AXAnimatedImagesEnabled is unavailable at run time;
// use [TryAXAnimatedImagesEnabled] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/Accessibility/AXAnimatedImagesEnabled
func AXAnimatedImagesEnabled() bool {
	result, callErr := TryAXAnimatedImagesEnabled()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXAssistiveAccessEnabledSymbol uintptr
var _aXAssistiveAccessEnabledErr error

// TryAXAssistiveAccessEnabled is like [AXAssistiveAccessEnabled] but returns an error
// instead of panicking if AXAssistiveAccessEnabled is unavailable at run time.
func TryAXAssistiveAccessEnabled() (bool, error) {
	if _aXAssistiveAccessEnabledSymbol == 0 {
		return false, symbolCallError("AXAssistiveAccessEnabled", "15.0", _aXAssistiveAccessEnabledErr)
	}
	_r1 := appleffi.Call0(_aXAssistiveAccessEnabledSymbol)
	return byte(_r1) != 0, nil
}

// AXAssistiveAccessEnabled a Boolean value that indicates whether Assistive Access is running.
//
// It panics if AXAssistiveAccessEnabled is unavailable at run time;
// use [TryAXAssistiveAccessEnabled] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Accessibility/AccessibilitySettings/isAssistiveAccessEnabled
func AXAssistiveAccessEnabled() bool {
	result, callErr := TryAXAssistiveAccessEnabled()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXNameFromColorSymbol uintptr
var _aXNameFromColorErr error

// TryAXNameFromColor is like [AXNameFromColor] but returns an error
// instead of panicking if AXNameFromColor is unavailable at run time.
func TryAXNameFromColor(color coregraphics.CGColorRef) (*foundation.NSString, error) {
	if _aXNameFromColorSymbol == 0 {
		return nil, symbolCallError("AXNameFromColor", "11.0", _aXNameFromColorErr)
	}
	_r1 := appleffi.Call1(_aXNameFromColorSymbol, uintptr(color))
	return *(*(*foundation.NSString))(unsafe.Pointer(&_r1)), nil
}

// AXNameFromColor returns a localized description of the color to use in accessibility attributes.
//
// It panics if AXNameFromColor is unavailable at run time;
// use [TryAXNameFromColor] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Accessibility/AXNameFromColor(_:)
func AXNameFromColor(color coregraphics.CGColorRef) *foundation.NSString {
	result, callErr := TryAXNameFromColor(color)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXOpenSettingsFeatureSymbol uintptr
var _aXOpenSettingsFeatureErr error

// TryAXOpenSettingsFeature is like [AXOpenSettingsFeature] but returns an error
// instead of panicking if AXOpenSettingsFeature is unavailable at run time.
func TryAXOpenSettingsFeature(feature AXSettingsFeature) error {
	if _aXOpenSettingsFeatureSymbol == 0 {
		return symbolCallError("AXOpenSettingsFeature", "15.0", _aXOpenSettingsFeatureErr)
	}
	appleffi.Call1(_aXOpenSettingsFeatureSymbol, uintptr(feature))
	return nil
}

// AXOpenSettingsFeature.
//
// It panics if AXOpenSettingsFeature is unavailable at run time;
// use [TryAXOpenSettingsFeature] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Accessibility/AXOpenSettingsFeature
func AXOpenSettingsFeature(feature AXSettingsFeature) {
	if callErr := TryAXOpenSettingsFeature(feature); callErr != nil {
		panic(callErr)
	}
}

var _aXOpenSettingsFeatureIsSupportedSymbol uintptr
var _aXOpenSettingsFeatureIsSupportedErr error

// TryAXOpenSettingsFeatureIsSupported is like [AXOpenSettingsFeatureIsSupported] but returns an error
// instead of panicking if AXOpenSettingsFeatureIsSupported is unavailable at run time.
func TryAXOpenSettingsFeatureIsSupported(feature AXSettingsFeature) (bool, error) {
	if _aXOpenSettingsFeatureIsSupportedSymbol == 0 {
		return false, symbolCallError("AXOpenSettingsFeatureIsSupported", "26.4", _aXOpenSettingsFeatureIsSupportedErr)
	}
	_r1 := appleffi.Call1(_aXOpenSettingsFeatureIsSupportedSymbol, uintptr(feature))
	return byte(_r1) != 0, nil
}

// AXOpenSettingsFeatureIsSupported.
//
// It panics if AXOpenSettingsFeatureIsSupported is unavailable at run time;
// use [TryAXOpenSettingsFeatureIsSupported] to get an error instead.
//
// Introduced in macOS 26.4.
//
// See: https://developer.apple.com/documentation/Accessibility/AXOpenSettingsFeatureIsSupported
func AXOpenSettingsFeatureIsSupported(feature AXSettingsFeature) bool {
	result, callErr := TryAXOpenSettingsFeatureIsSupported(feature)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXPrefersActionSliderAlternativeSymbol uintptr
var _aXPrefersActionSliderAlternativeErr error

// TryAXPrefersActionSliderAlternative is like [AXPrefersActionSliderAlternative] but returns an error
// instead of panicking if AXPrefersActionSliderAlternative is unavailable at run time.
func TryAXPrefersActionSliderAlternative() (bool, error) {
	if _aXPrefersActionSliderAlternativeSymbol == 0 {
		return false, symbolCallError("AXPrefersActionSliderAlternative", "26.1", _aXPrefersActionSliderAlternativeErr)
	}
	_r1 := appleffi.Call0(_aXPrefersActionSliderAlternativeSymbol)
	return byte(_r1) != 0, nil
}

// AXPrefersActionSliderAlternative.
//
// It panics if AXPrefersActionSliderAlternative is unavailable at run time;
// use [TryAXPrefersActionSliderAlternative] to get an error instead.
//
// Introduced in macOS 26.1.
//
// See: https://developer.apple.com/documentation/Accessibility/AXPrefersActionSliderAlternative
func AXPrefersActionSliderAlternative() bool {
	result, callErr := TryAXPrefersActionSliderAlternative()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXPrefersHorizontalTextLayoutSymbol uintptr
var _aXPrefersHorizontalTextLayoutErr error

// TryAXPrefersHorizontalTextLayout is like [AXPrefersHorizontalTextLayout] but returns an error
// instead of panicking if AXPrefersHorizontalTextLayout is unavailable at run time.
func TryAXPrefersHorizontalTextLayout() (bool, error) {
	if _aXPrefersHorizontalTextLayoutSymbol == 0 {
		return false, symbolCallError("AXPrefersHorizontalTextLayout", "14.0", _aXPrefersHorizontalTextLayoutErr)
	}
	_r1 := appleffi.Call0(_aXPrefersHorizontalTextLayoutSymbol)
	return byte(_r1) != 0, nil
}

// AXPrefersHorizontalTextLayout.
//
// It panics if AXPrefersHorizontalTextLayout is unavailable at run time;
// use [TryAXPrefersHorizontalTextLayout] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/Accessibility/AXPrefersHorizontalTextLayout
func AXPrefersHorizontalTextLayout() bool {
	result, callErr := TryAXPrefersHorizontalTextLayout()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXPrefersNonBlinkingTextInsertionIndicatorSymbol uintptr
var _aXPrefersNonBlinkingTextInsertionIndicatorErr error

// TryAXPrefersNonBlinkingTextInsertionIndicator is like [AXPrefersNonBlinkingTextInsertionIndicator] but returns an error
// instead of panicking if AXPrefersNonBlinkingTextInsertionIndicator is unavailable at run time.
func TryAXPrefersNonBlinkingTextInsertionIndicator() (bool, error) {
	if _aXPrefersNonBlinkingTextInsertionIndicatorSymbol == 0 {
		return false, symbolCallError("AXPrefersNonBlinkingTextInsertionIndicator", "15.0", _aXPrefersNonBlinkingTextInsertionIndicatorErr)
	}
	_r1 := appleffi.Call0(_aXPrefersNonBlinkingTextInsertionIndicatorSymbol)
	return byte(_r1) != 0, nil
}

// AXPrefersNonBlinkingTextInsertionIndicator.
//
// It panics if AXPrefersNonBlinkingTextInsertionIndicator is unavailable at run time;
// use [TryAXPrefersNonBlinkingTextInsertionIndicator] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Accessibility/AXPrefersNonBlinkingTextInsertionIndicator
func AXPrefersNonBlinkingTextInsertionIndicator() bool {
	result, callErr := TryAXPrefersNonBlinkingTextInsertionIndicator()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXReduceHighlightingEffectsEnabledSymbol uintptr
var _aXReduceHighlightingEffectsEnabledErr error

// TryAXReduceHighlightingEffectsEnabled is like [AXReduceHighlightingEffectsEnabled] but returns an error
// instead of panicking if AXReduceHighlightingEffectsEnabled is unavailable at run time.
func TryAXReduceHighlightingEffectsEnabled() (bool, error) {
	if _aXReduceHighlightingEffectsEnabledSymbol == 0 {
		return false, symbolCallError("AXReduceHighlightingEffectsEnabled", "26.4", _aXReduceHighlightingEffectsEnabledErr)
	}
	_r1 := appleffi.Call0(_aXReduceHighlightingEffectsEnabledSymbol)
	return byte(_r1) != 0, nil
}

// AXReduceHighlightingEffectsEnabled.
//
// It panics if AXReduceHighlightingEffectsEnabled is unavailable at run time;
// use [TryAXReduceHighlightingEffectsEnabled] to get an error instead.
//
// Introduced in macOS 26.4.
//
// See: https://developer.apple.com/documentation/Accessibility/AccessibilitySettings/isReduceHighlightingEffectsEnabled
func AXReduceHighlightingEffectsEnabled() bool {
	result, callErr := TryAXReduceHighlightingEffectsEnabled()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _aXShowBordersEnabledSymbol uintptr
var _aXShowBordersEnabledErr error

// TryAXShowBordersEnabled is like [AXShowBordersEnabled] but returns an error
// instead of panicking if AXShowBordersEnabled is unavailable at run time.
func TryAXShowBordersEnabled() (bool, error) {
	if _aXShowBordersEnabledSymbol == 0 {
		return false, symbolCallError("AXShowBordersEnabled", "26.1", _aXShowBordersEnabledErr)
	}
	_r1 := appleffi.Call0(_aXShowBordersEnabledSymbol)
	return byte(_r1) != 0, nil
}

// AXShowBordersEnabled.
//
// It panics if AXShowBordersEnabled is unavailable at run time;
// use [TryAXShowBordersEnabled] to get an error instead.
//
// Introduced in macOS 26.1.
//
// See: https://developer.apple.com/documentation/Accessibility/AXShowBordersEnabled
func AXShowBordersEnabled() bool {
	result, callErr := TryAXShowBordersEnabled()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_aXAnimatedImagesEnabledSymbol, &_aXAnimatedImagesEnabledErr, frameworkHandle, "AXAnimatedImagesEnabled", "14.0")
	registerSymbol(&_aXAssistiveAccessEnabledSymbol, &_aXAssistiveAccessEnabledErr, frameworkHandle, "AXAssistiveAccessEnabled", "15.0")
	registerSymbol(&_aXNameFromColorSymbol, &_aXNameFromColorErr, frameworkHandle, "AXNameFromColor", "11.0")
	registerSymbol(&_aXOpenSettingsFeatureSymbol, &_aXOpenSettingsFeatureErr, frameworkHandle, "AXOpenSettingsFeature", "15.0")
	registerSymbol(&_aXOpenSettingsFeatureIsSupportedSymbol, &_aXOpenSettingsFeatureIsSupportedErr, frameworkHandle, "AXOpenSettingsFeatureIsSupported", "26.4")
	registerSymbol(&_aXPrefersActionSliderAlternativeSymbol, &_aXPrefersActionSliderAlternativeErr, frameworkHandle, "AXPrefersActionSliderAlternative", "26.1")
	registerSymbol(&_aXPrefersHorizontalTextLayoutSymbol, &_aXPrefersHorizontalTextLayoutErr, frameworkHandle, "AXPrefersHorizontalTextLayout", "14.0")
	registerSymbol(&_aXPrefersNonBlinkingTextInsertionIndicatorSymbol, &_aXPrefersNonBlinkingTextInsertionIndicatorErr, frameworkHandle, "AXPrefersNonBlinkingTextInsertionIndicator", "15.0")
	registerSymbol(&_aXReduceHighlightingEffectsEnabledSymbol, &_aXReduceHighlightingEffectsEnabledErr, frameworkHandle, "AXReduceHighlightingEffectsEnabled", "26.4")
	registerSymbol(&_aXShowBordersEnabledSymbol, &_aXShowBordersEnabledErr, frameworkHandle, "AXShowBordersEnabled", "26.1")
}
