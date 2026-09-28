// Code generated from Apple documentation for ColorSync. DO NOT EDIT.

package colorsync

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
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
		return fmt.Sprintf("ColorSync: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("ColorSync: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("ColorSync: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("ColorSync: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in ColorSync, whether or not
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
		return 0, fmt.Errorf("ColorSync: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// BindFunc binds the ColorSync symbol name into fptr, which must be a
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
			err = fmt.Errorf("ColorSync: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _cGDisplayCreateUUIDFromDisplayID func(displayID uint32) corefoundation.CFUUID
var _cGDisplayCreateUUIDFromDisplayIDErr error

// TryCGDisplayCreateUUIDFromDisplayID is like [CGDisplayCreateUUIDFromDisplayID] but returns an error
// instead of panicking if CGDisplayCreateUUIDFromDisplayID is unavailable at run time.
func TryCGDisplayCreateUUIDFromDisplayID(displayID uint32) (corefoundation.CFUUID, error) {
	if _cGDisplayCreateUUIDFromDisplayID == nil {
		return *new(corefoundation.CFUUID), symbolCallError("CGDisplayCreateUUIDFromDisplayID", "10.13", _cGDisplayCreateUUIDFromDisplayIDErr)
	}
	return _cGDisplayCreateUUIDFromDisplayID(displayID), nil
}

// CGDisplayCreateUUIDFromDisplayID.
//
// It panics if CGDisplayCreateUUIDFromDisplayID is unavailable at run time;
// use [TryCGDisplayCreateUUIDFromDisplayID] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/CGDisplayCreateUUIDFromDisplayID(_:)
func CGDisplayCreateUUIDFromDisplayID(displayID uint32) corefoundation.CFUUID {
	result, callErr := TryCGDisplayCreateUUIDFromDisplayID(displayID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayGetDisplayIDFromUUID func(uuid corefoundation.CFUUIDRef) uint32
var _cGDisplayGetDisplayIDFromUUIDErr error

// TryCGDisplayGetDisplayIDFromUUID is like [CGDisplayGetDisplayIDFromUUID] but returns an error
// instead of panicking if CGDisplayGetDisplayIDFromUUID is unavailable at run time.
func TryCGDisplayGetDisplayIDFromUUID(uuid corefoundation.CFUUIDRef) (uint32, error) {
	if _cGDisplayGetDisplayIDFromUUID == nil {
		return 0, symbolCallError("CGDisplayGetDisplayIDFromUUID", "10.13", _cGDisplayGetDisplayIDFromUUIDErr)
	}
	return _cGDisplayGetDisplayIDFromUUID(uuid), nil
}

// CGDisplayGetDisplayIDFromUUID.
//
// It panics if CGDisplayGetDisplayIDFromUUID is unavailable at run time;
// use [TryCGDisplayGetDisplayIDFromUUID] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/CGDisplayGetDisplayIDFromUUID(_:)
func CGDisplayGetDisplayIDFromUUID(uuid corefoundation.CFUUIDRef) uint32 {
	result, callErr := TryCGDisplayGetDisplayIDFromUUID(uuid)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncAPIVersion func() uint32
var _colorSyncAPIVersionErr error

// TryColorSyncAPIVersion is like [ColorSyncAPIVersion] but returns an error
// instead of panicking if ColorSyncAPIVersion is unavailable at run time.
func TryColorSyncAPIVersion() (uint32, error) {
	if _colorSyncAPIVersion == nil {
		return 0, symbolCallError("ColorSyncAPIVersion", "10.13", _colorSyncAPIVersionErr)
	}
	return _colorSyncAPIVersion(), nil
}

// ColorSyncAPIVersion returns the version of the ColorSync API.
//
// It panics if ColorSyncAPIVersion is unavailable at run time;
// use [TryColorSyncAPIVersion] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncAPIVersion()
func ColorSyncAPIVersion() uint32 {
	result, callErr := TryColorSyncAPIVersion()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncCMMCopyCMMIdentifier func(arg0 unsafe.Pointer) corefoundation.CFStringRef
var _colorSyncCMMCopyCMMIdentifierErr error

// TryColorSyncCMMCopyCMMIdentifier is like [ColorSyncCMMCopyCMMIdentifier] but returns an error
// instead of panicking if ColorSyncCMMCopyCMMIdentifier is unavailable at run time.
func TryColorSyncCMMCopyCMMIdentifier(arg0 unsafe.Pointer) (corefoundation.CFStringRef, error) {
	if _colorSyncCMMCopyCMMIdentifier == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("ColorSyncCMMCopyCMMIdentifier", "10.13", _colorSyncCMMCopyCMMIdentifierErr)
	}
	return _colorSyncCMMCopyCMMIdentifier(arg0), nil
}

// ColorSyncCMMCopyCMMIdentifier copies the identifier of a CMM.
//
// It panics if ColorSyncCMMCopyCMMIdentifier is unavailable at run time;
// use [TryColorSyncCMMCopyCMMIdentifier] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncCMMCopyCMMIdentifier(_:)
func ColorSyncCMMCopyCMMIdentifier(arg0 unsafe.Pointer) corefoundation.CFStringRef {
	result, callErr := TryColorSyncCMMCopyCMMIdentifier(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncCMMCopyLocalizedName func(arg0 unsafe.Pointer) corefoundation.CFStringRef
var _colorSyncCMMCopyLocalizedNameErr error

// TryColorSyncCMMCopyLocalizedName is like [ColorSyncCMMCopyLocalizedName] but returns an error
// instead of panicking if ColorSyncCMMCopyLocalizedName is unavailable at run time.
func TryColorSyncCMMCopyLocalizedName(arg0 unsafe.Pointer) (corefoundation.CFStringRef, error) {
	if _colorSyncCMMCopyLocalizedName == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("ColorSyncCMMCopyLocalizedName", "10.13", _colorSyncCMMCopyLocalizedNameErr)
	}
	return _colorSyncCMMCopyLocalizedName(arg0), nil
}

// ColorSyncCMMCopyLocalizedName copies the localized name of a CMM.
//
// It panics if ColorSyncCMMCopyLocalizedName is unavailable at run time;
// use [TryColorSyncCMMCopyLocalizedName] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncCMMCopyLocalizedName(_:)
func ColorSyncCMMCopyLocalizedName(arg0 unsafe.Pointer) corefoundation.CFStringRef {
	result, callErr := TryColorSyncCMMCopyLocalizedName(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncCMMCreate func(cmmBundle corefoundation.CFBundleRef) unsafe.Pointer
var _colorSyncCMMCreateErr error

// TryColorSyncCMMCreate is like [ColorSyncCMMCreate] but returns an error
// instead of panicking if ColorSyncCMMCreate is unavailable at run time.
func TryColorSyncCMMCreate(cmmBundle corefoundation.CFBundleRef) (unsafe.Pointer, error) {
	if _colorSyncCMMCreate == nil {
		return nil, symbolCallError("ColorSyncCMMCreate", "10.13", _colorSyncCMMCreateErr)
	}
	return _colorSyncCMMCreate(cmmBundle), nil
}

// ColorSyncCMMCreate creates a CMM object from a CMM bundle.
//
// It panics if ColorSyncCMMCreate is unavailable at run time;
// use [TryColorSyncCMMCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncCMMCreate(_:)
func ColorSyncCMMCreate(cmmBundle corefoundation.CFBundleRef) unsafe.Pointer {
	result, callErr := TryColorSyncCMMCreate(cmmBundle)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncCMMGetBundle func(arg0 unsafe.Pointer) corefoundation.CFBundle
var _colorSyncCMMGetBundleErr error

// TryColorSyncCMMGetBundle is like [ColorSyncCMMGetBundle] but returns an error
// instead of panicking if ColorSyncCMMGetBundle is unavailable at run time.
func TryColorSyncCMMGetBundle(arg0 unsafe.Pointer) (corefoundation.CFBundle, error) {
	if _colorSyncCMMGetBundle == nil {
		return *new(corefoundation.CFBundle), symbolCallError("ColorSyncCMMGetBundle", "10.13", _colorSyncCMMGetBundleErr)
	}
	return _colorSyncCMMGetBundle(arg0), nil
}

// ColorSyncCMMGetBundle returns the bundle associated with a CMM.
//
// It panics if ColorSyncCMMGetBundle is unavailable at run time;
// use [TryColorSyncCMMGetBundle] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncCMMGetBundle(_:)
func ColorSyncCMMGetBundle(arg0 unsafe.Pointer) corefoundation.CFBundle {
	result, callErr := TryColorSyncCMMGetBundle(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncCMMGetTypeID func() uint
var _colorSyncCMMGetTypeIDErr error

// TryColorSyncCMMGetTypeID is like [ColorSyncCMMGetTypeID] but returns an error
// instead of panicking if ColorSyncCMMGetTypeID is unavailable at run time.
func TryColorSyncCMMGetTypeID() (uint, error) {
	if _colorSyncCMMGetTypeID == nil {
		return 0, symbolCallError("ColorSyncCMMGetTypeID", "10.13", _colorSyncCMMGetTypeIDErr)
	}
	return _colorSyncCMMGetTypeID(), nil
}

// ColorSyncCMMGetTypeID returns the [CFTypeID] for [ColorSyncCMM]s.
//
// It panics if ColorSyncCMMGetTypeID is unavailable at run time;
// use [TryColorSyncCMMGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncCMMGetTypeID()
func ColorSyncCMMGetTypeID() uint {
	result, callErr := TryColorSyncCMMGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncCreateCodeFragment func(profileSequence corefoundation.CFArrayRef, options corefoundation.CFDictionaryRef) corefoundation.CFTypeRef
var _colorSyncCreateCodeFragmentErr error

// TryColorSyncCreateCodeFragment is like [ColorSyncCreateCodeFragment] but returns an error
// instead of panicking if ColorSyncCreateCodeFragment is unavailable at run time.
func TryColorSyncCreateCodeFragment(profileSequence corefoundation.CFArrayRef, options corefoundation.CFDictionaryRef) (corefoundation.CFTypeRef, error) {
	if _colorSyncCreateCodeFragment == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("ColorSyncCreateCodeFragment", "10.13", _colorSyncCreateCodeFragmentErr)
	}
	return _colorSyncCreateCodeFragment(profileSequence, options), nil
}

// ColorSyncCreateCodeFragment creates a code fragment from a sequence of profiles.
//
// It panics if ColorSyncCreateCodeFragment is unavailable at run time;
// use [TryColorSyncCreateCodeFragment] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncCreateCodeFragment(_:_:)
func ColorSyncCreateCodeFragment(profileSequence corefoundation.CFArrayRef, options corefoundation.CFDictionaryRef) corefoundation.CFTypeRef {
	result, callErr := TryColorSyncCreateCodeFragment(profileSequence, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncDeviceCopyDeviceInfo func(deviceClass corefoundation.CFStringRef, devID corefoundation.CFUUIDRef) corefoundation.CFDictionaryRef
var _colorSyncDeviceCopyDeviceInfoErr error

// TryColorSyncDeviceCopyDeviceInfo is like [ColorSyncDeviceCopyDeviceInfo] but returns an error
// instead of panicking if ColorSyncDeviceCopyDeviceInfo is unavailable at run time.
func TryColorSyncDeviceCopyDeviceInfo(deviceClass corefoundation.CFStringRef, devID corefoundation.CFUUIDRef) (corefoundation.CFDictionaryRef, error) {
	if _colorSyncDeviceCopyDeviceInfo == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("ColorSyncDeviceCopyDeviceInfo", "10.13", _colorSyncDeviceCopyDeviceInfoErr)
	}
	return _colorSyncDeviceCopyDeviceInfo(deviceClass, devID), nil
}

// ColorSyncDeviceCopyDeviceInfo copies information about a device, resolved for the current host and current user.
//
// It panics if ColorSyncDeviceCopyDeviceInfo is unavailable at run time;
// use [TryColorSyncDeviceCopyDeviceInfo] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncDeviceCopyDeviceInfo(_:_:)
func ColorSyncDeviceCopyDeviceInfo(deviceClass corefoundation.CFStringRef, devID corefoundation.CFUUIDRef) corefoundation.CFDictionaryRef {
	result, callErr := TryColorSyncDeviceCopyDeviceInfo(deviceClass, devID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncDeviceSetCustomProfiles func(deviceClass corefoundation.CFStringRef, deviceID corefoundation.CFUUIDRef, profileInfo corefoundation.CFDictionaryRef) bool
var _colorSyncDeviceSetCustomProfilesErr error

// TryColorSyncDeviceSetCustomProfiles is like [ColorSyncDeviceSetCustomProfiles] but returns an error
// instead of panicking if ColorSyncDeviceSetCustomProfiles is unavailable at run time.
func TryColorSyncDeviceSetCustomProfiles(deviceClass corefoundation.CFStringRef, deviceID corefoundation.CFUUIDRef, profileInfo corefoundation.CFDictionaryRef) (bool, error) {
	if _colorSyncDeviceSetCustomProfiles == nil {
		return false, symbolCallError("ColorSyncDeviceSetCustomProfiles", "10.13", _colorSyncDeviceSetCustomProfilesErr)
	}
	return _colorSyncDeviceSetCustomProfiles(deviceClass, deviceID, profileInfo), nil
}

// ColorSyncDeviceSetCustomProfiles sets custom profiles for a device in lieu of its factory profiles.
//
// It panics if ColorSyncDeviceSetCustomProfiles is unavailable at run time;
// use [TryColorSyncDeviceSetCustomProfiles] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncDeviceSetCustomProfiles(_:_:_:)
func ColorSyncDeviceSetCustomProfiles(deviceClass corefoundation.CFStringRef, deviceID corefoundation.CFUUIDRef, profileInfo corefoundation.CFDictionaryRef) bool {
	result, callErr := TryColorSyncDeviceSetCustomProfiles(deviceClass, deviceID, profileInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncIterateDeviceProfiles func(callBack ColorSyncDeviceProfileIterateCallback, userInfo unsafe.Pointer)
var _colorSyncIterateDeviceProfilesErr error

// TryColorSyncIterateDeviceProfiles is like [ColorSyncIterateDeviceProfiles] but returns an error
// instead of panicking if ColorSyncIterateDeviceProfiles is unavailable at run time.
func TryColorSyncIterateDeviceProfiles(callBack ColorSyncDeviceProfileIterateCallback, userInfo unsafe.Pointer) error {
	if _colorSyncIterateDeviceProfiles == nil {
		return symbolCallError("ColorSyncIterateDeviceProfiles", "10.13", _colorSyncIterateDeviceProfilesErr)
	}
	_colorSyncIterateDeviceProfiles(callBack, userInfo)
	return nil
}

// ColorSyncIterateDeviceProfiles iterates over the profiles registered for all devices, invoking a callback for each.
//
// It panics if ColorSyncIterateDeviceProfiles is unavailable at run time;
// use [TryColorSyncIterateDeviceProfiles] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncIterateDeviceProfiles(_:_:)
func ColorSyncIterateDeviceProfiles(callBack ColorSyncDeviceProfileIterateCallback, userInfo unsafe.Pointer) {
	if callErr := TryColorSyncIterateDeviceProfiles(callBack, userInfo); callErr != nil {
		panic(callErr)
	}
}

var _colorSyncIterateInstalledCMMs func(callBack ColorSyncCMMIterateCallback, userInfo unsafe.Pointer)
var _colorSyncIterateInstalledCMMsErr error

// TryColorSyncIterateInstalledCMMs is like [ColorSyncIterateInstalledCMMs] but returns an error
// instead of panicking if ColorSyncIterateInstalledCMMs is unavailable at run time.
func TryColorSyncIterateInstalledCMMs(callBack ColorSyncCMMIterateCallback, userInfo unsafe.Pointer) error {
	if _colorSyncIterateInstalledCMMs == nil {
		return symbolCallError("ColorSyncIterateInstalledCMMs", "10.13", _colorSyncIterateInstalledCMMsErr)
	}
	_colorSyncIterateInstalledCMMs(callBack, userInfo)
	return nil
}

// ColorSyncIterateInstalledCMMs iterates over the installed CMMs, invoking a callback for each one.
//
// It panics if ColorSyncIterateInstalledCMMs is unavailable at run time;
// use [TryColorSyncIterateInstalledCMMs] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncIterateInstalledCMMs(_:_:)
func ColorSyncIterateInstalledCMMs(callBack ColorSyncCMMIterateCallback, userInfo unsafe.Pointer) {
	if callErr := TryColorSyncIterateInstalledCMMs(callBack, userInfo); callErr != nil {
		panic(callErr)
	}
}

var _colorSyncIterateInstalledProfiles func(callBack ColorSyncProfileIterateCallback, seed *uint32, userInfo unsafe.Pointer, err *corefoundation.CFErrorRef)
var _colorSyncIterateInstalledProfilesErr error

// TryColorSyncIterateInstalledProfiles is like [ColorSyncIterateInstalledProfiles] but returns an error
// instead of panicking if ColorSyncIterateInstalledProfiles is unavailable at run time.
func TryColorSyncIterateInstalledProfiles(callBack ColorSyncProfileIterateCallback, seed *uint32, userInfo unsafe.Pointer, err *corefoundation.CFErrorRef) error {
	if _colorSyncIterateInstalledProfiles == nil {
		return symbolCallError("ColorSyncIterateInstalledProfiles", "10.13", _colorSyncIterateInstalledProfilesErr)
	}
	_colorSyncIterateInstalledProfiles(callBack, seed, userInfo, err)
	return nil
}

// ColorSyncIterateInstalledProfiles iterates over the installed profiles.
//
// It panics if ColorSyncIterateInstalledProfiles is unavailable at run time;
// use [TryColorSyncIterateInstalledProfiles] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncIterateInstalledProfiles(_:_:_:_:)
func ColorSyncIterateInstalledProfiles(callBack ColorSyncProfileIterateCallback, seed *uint32, userInfo unsafe.Pointer, err *corefoundation.CFErrorRef) {
	if callErr := TryColorSyncIterateInstalledProfiles(callBack, seed, userInfo, err); callErr != nil {
		panic(callErr)
	}
}

var _colorSyncIterateInstalledProfilesWithOptions func(callBack ColorSyncProfileIterateCallback, seed *uint32, userInfo unsafe.Pointer, options corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef)
var _colorSyncIterateInstalledProfilesWithOptionsErr error

// TryColorSyncIterateInstalledProfilesWithOptions is like [ColorSyncIterateInstalledProfilesWithOptions] but returns an error
// instead of panicking if ColorSyncIterateInstalledProfilesWithOptions is unavailable at run time.
func TryColorSyncIterateInstalledProfilesWithOptions(callBack ColorSyncProfileIterateCallback, seed *uint32, userInfo unsafe.Pointer, options corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) error {
	if _colorSyncIterateInstalledProfilesWithOptions == nil {
		return symbolCallError("ColorSyncIterateInstalledProfilesWithOptions", "10.13", _colorSyncIterateInstalledProfilesWithOptionsErr)
	}
	_colorSyncIterateInstalledProfilesWithOptions(callBack, seed, userInfo, options, err)
	return nil
}

// ColorSyncIterateInstalledProfilesWithOptions iterates over the installed profiles, using the given options.
//
// It panics if ColorSyncIterateInstalledProfilesWithOptions is unavailable at run time;
// use [TryColorSyncIterateInstalledProfilesWithOptions] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncIterateInstalledProfilesWithOptions(_:_:_:_:_:)
func ColorSyncIterateInstalledProfilesWithOptions(callBack ColorSyncProfileIterateCallback, seed *uint32, userInfo unsafe.Pointer, options corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) {
	if callErr := TryColorSyncIterateInstalledProfilesWithOptions(callBack, seed, userInfo, options, err); callErr != nil {
		panic(callErr)
	}
}

var _colorSyncProfileContainsTag func(prof coregraphics.ColorSyncProfileRef, signature corefoundation.CFStringRef) bool
var _colorSyncProfileContainsTagErr error

// TryColorSyncProfileContainsTag is like [ColorSyncProfileContainsTag] but returns an error
// instead of panicking if ColorSyncProfileContainsTag is unavailable at run time.
func TryColorSyncProfileContainsTag(prof coregraphics.ColorSyncProfileRef, signature corefoundation.CFStringRef) (bool, error) {
	if _colorSyncProfileContainsTag == nil {
		return false, symbolCallError("ColorSyncProfileContainsTag", "10.13", _colorSyncProfileContainsTagErr)
	}
	return _colorSyncProfileContainsTag(prof, signature), nil
}

// ColorSyncProfileContainsTag returns a Boolean value indicating whether a profile contains a given tag.
//
// It panics if ColorSyncProfileContainsTag is unavailable at run time;
// use [TryColorSyncProfileContainsTag] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileContainsTag(_:_:)
func ColorSyncProfileContainsTag(prof coregraphics.ColorSyncProfileRef, signature corefoundation.CFStringRef) bool {
	result, callErr := TryColorSyncProfileContainsTag(prof, signature)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileCopyData func(prof coregraphics.ColorSyncProfileRef, err *corefoundation.CFErrorRef) corefoundation.CFDataRef
var _colorSyncProfileCopyDataErr error

// TryColorSyncProfileCopyData is like [ColorSyncProfileCopyData] but returns an error
// instead of panicking if ColorSyncProfileCopyData is unavailable at run time.
func TryColorSyncProfileCopyData(prof coregraphics.ColorSyncProfileRef, err *corefoundation.CFErrorRef) (corefoundation.CFDataRef, error) {
	if _colorSyncProfileCopyData == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("ColorSyncProfileCopyData", "10.13", _colorSyncProfileCopyDataErr)
	}
	return _colorSyncProfileCopyData(prof, err), nil
}

// ColorSyncProfileCopyData copies the flattened data from a profile.
//
// It panics if ColorSyncProfileCopyData is unavailable at run time;
// use [TryColorSyncProfileCopyData] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileCopyData(_:_:)
func ColorSyncProfileCopyData(prof coregraphics.ColorSyncProfileRef, err *corefoundation.CFErrorRef) corefoundation.CFDataRef {
	result, callErr := TryColorSyncProfileCopyData(prof, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileCopyDescriptionString func(prof coregraphics.ColorSyncProfileRef) corefoundation.CFStringRef
var _colorSyncProfileCopyDescriptionStringErr error

// TryColorSyncProfileCopyDescriptionString is like [ColorSyncProfileCopyDescriptionString] but returns an error
// instead of panicking if ColorSyncProfileCopyDescriptionString is unavailable at run time.
func TryColorSyncProfileCopyDescriptionString(prof coregraphics.ColorSyncProfileRef) (corefoundation.CFStringRef, error) {
	if _colorSyncProfileCopyDescriptionString == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("ColorSyncProfileCopyDescriptionString", "10.13", _colorSyncProfileCopyDescriptionStringErr)
	}
	return _colorSyncProfileCopyDescriptionString(prof), nil
}

// ColorSyncProfileCopyDescriptionString copies the localized description string of a profile.
//
// It panics if ColorSyncProfileCopyDescriptionString is unavailable at run time;
// use [TryColorSyncProfileCopyDescriptionString] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileCopyDescriptionString(_:)
func ColorSyncProfileCopyDescriptionString(prof coregraphics.ColorSyncProfileRef) corefoundation.CFStringRef {
	result, callErr := TryColorSyncProfileCopyDescriptionString(prof)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileCopyHeader func(prof coregraphics.ColorSyncProfileRef) corefoundation.CFDataRef
var _colorSyncProfileCopyHeaderErr error

// TryColorSyncProfileCopyHeader is like [ColorSyncProfileCopyHeader] but returns an error
// instead of panicking if ColorSyncProfileCopyHeader is unavailable at run time.
func TryColorSyncProfileCopyHeader(prof coregraphics.ColorSyncProfileRef) (corefoundation.CFDataRef, error) {
	if _colorSyncProfileCopyHeader == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("ColorSyncProfileCopyHeader", "10.13", _colorSyncProfileCopyHeaderErr)
	}
	return _colorSyncProfileCopyHeader(prof), nil
}

// ColorSyncProfileCopyHeader copies the header from a profile.
//
// It panics if ColorSyncProfileCopyHeader is unavailable at run time;
// use [TryColorSyncProfileCopyHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileCopyHeader(_:)
func ColorSyncProfileCopyHeader(prof coregraphics.ColorSyncProfileRef) corefoundation.CFDataRef {
	result, callErr := TryColorSyncProfileCopyHeader(prof)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileCopyTag func(prof coregraphics.ColorSyncProfileRef, signature corefoundation.CFStringRef) corefoundation.CFDataRef
var _colorSyncProfileCopyTagErr error

// TryColorSyncProfileCopyTag is like [ColorSyncProfileCopyTag] but returns an error
// instead of panicking if ColorSyncProfileCopyTag is unavailable at run time.
func TryColorSyncProfileCopyTag(prof coregraphics.ColorSyncProfileRef, signature corefoundation.CFStringRef) (corefoundation.CFDataRef, error) {
	if _colorSyncProfileCopyTag == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("ColorSyncProfileCopyTag", "10.13", _colorSyncProfileCopyTagErr)
	}
	return _colorSyncProfileCopyTag(prof, signature), nil
}

// ColorSyncProfileCopyTag copies a tag from a profile.
//
// It panics if ColorSyncProfileCopyTag is unavailable at run time;
// use [TryColorSyncProfileCopyTag] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileCopyTag(_:_:)
func ColorSyncProfileCopyTag(prof coregraphics.ColorSyncProfileRef, signature corefoundation.CFStringRef) corefoundation.CFDataRef {
	result, callErr := TryColorSyncProfileCopyTag(prof, signature)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileCopyTagSignatures func(prof coregraphics.ColorSyncProfileRef) corefoundation.CFArrayRef
var _colorSyncProfileCopyTagSignaturesErr error

// TryColorSyncProfileCopyTagSignatures is like [ColorSyncProfileCopyTagSignatures] but returns an error
// instead of panicking if ColorSyncProfileCopyTagSignatures is unavailable at run time.
func TryColorSyncProfileCopyTagSignatures(prof coregraphics.ColorSyncProfileRef) (corefoundation.CFArrayRef, error) {
	if _colorSyncProfileCopyTagSignatures == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("ColorSyncProfileCopyTagSignatures", "10.13", _colorSyncProfileCopyTagSignaturesErr)
	}
	return _colorSyncProfileCopyTagSignatures(prof), nil
}

// ColorSyncProfileCopyTagSignatures copies the tag signatures of a profile.
//
// It panics if ColorSyncProfileCopyTagSignatures is unavailable at run time;
// use [TryColorSyncProfileCopyTagSignatures] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileCopyTagSignatures(_:)
func ColorSyncProfileCopyTagSignatures(prof coregraphics.ColorSyncProfileRef) corefoundation.CFArrayRef {
	result, callErr := TryColorSyncProfileCopyTagSignatures(prof)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileCreate func(data corefoundation.CFDataRef, err *corefoundation.CFErrorRef) coregraphics.ColorSyncProfileRef
var _colorSyncProfileCreateErr error

// TryColorSyncProfileCreate is like [ColorSyncProfileCreate] but returns an error
// instead of panicking if ColorSyncProfileCreate is unavailable at run time.
func TryColorSyncProfileCreate(data corefoundation.CFDataRef, err *corefoundation.CFErrorRef) (coregraphics.ColorSyncProfileRef, error) {
	if _colorSyncProfileCreate == nil {
		return *new(coregraphics.ColorSyncProfileRef), symbolCallError("ColorSyncProfileCreate", "10.13", _colorSyncProfileCreateErr)
	}
	return _colorSyncProfileCreate(data, err), nil
}

// ColorSyncProfileCreate creates a profile from ICC profile data.
//
// It panics if ColorSyncProfileCreate is unavailable at run time;
// use [TryColorSyncProfileCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileCreate(_:_:)
func ColorSyncProfileCreate(data corefoundation.CFDataRef, err *corefoundation.CFErrorRef) coregraphics.ColorSyncProfileRef {
	result, callErr := TryColorSyncProfileCreate(data, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileCreateDeviceProfile func(deviceClass corefoundation.CFStringRef, deviceID corefoundation.CFUUIDRef, profileID corefoundation.CFTypeRef) coregraphics.ColorSyncProfileRef
var _colorSyncProfileCreateDeviceProfileErr error

// TryColorSyncProfileCreateDeviceProfile is like [ColorSyncProfileCreateDeviceProfile] but returns an error
// instead of panicking if ColorSyncProfileCreateDeviceProfile is unavailable at run time.
func TryColorSyncProfileCreateDeviceProfile(deviceClass corefoundation.CFStringRef, deviceID corefoundation.CFUUIDRef, profileID corefoundation.CFTypeRef) (coregraphics.ColorSyncProfileRef, error) {
	if _colorSyncProfileCreateDeviceProfile == nil {
		return *new(coregraphics.ColorSyncProfileRef), symbolCallError("ColorSyncProfileCreateDeviceProfile", "10.13", _colorSyncProfileCreateDeviceProfileErr)
	}
	return _colorSyncProfileCreateDeviceProfile(deviceClass, deviceID, profileID), nil
}

// ColorSyncProfileCreateDeviceProfile creates a profile for a device registered with ColorSync.
//
// It panics if ColorSyncProfileCreateDeviceProfile is unavailable at run time;
// use [TryColorSyncProfileCreateDeviceProfile] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileCreateDeviceProfile(_:_:_:)
func ColorSyncProfileCreateDeviceProfile(deviceClass corefoundation.CFStringRef, deviceID corefoundation.CFUUIDRef, profileID corefoundation.CFTypeRef) coregraphics.ColorSyncProfileRef {
	result, callErr := TryColorSyncProfileCreateDeviceProfile(deviceClass, deviceID, profileID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileCreateDisplayTransferTablesFromVCGT func(profile coregraphics.ColorSyncProfileRef, nSamplesPerChannel *uintptr) corefoundation.CFDataRef
var _colorSyncProfileCreateDisplayTransferTablesFromVCGTErr error

// TryColorSyncProfileCreateDisplayTransferTablesFromVCGT is like [ColorSyncProfileCreateDisplayTransferTablesFromVCGT] but returns an error
// instead of panicking if ColorSyncProfileCreateDisplayTransferTablesFromVCGT is unavailable at run time.
func TryColorSyncProfileCreateDisplayTransferTablesFromVCGT(profile coregraphics.ColorSyncProfileRef, nSamplesPerChannel *uintptr) (corefoundation.CFDataRef, error) {
	if _colorSyncProfileCreateDisplayTransferTablesFromVCGT == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("ColorSyncProfileCreateDisplayTransferTablesFromVCGT", "10.13", _colorSyncProfileCreateDisplayTransferTablesFromVCGTErr)
	}
	return _colorSyncProfileCreateDisplayTransferTablesFromVCGT(profile, nSamplesPerChannel), nil
}

// ColorSyncProfileCreateDisplayTransferTablesFromVCGT creates display transfer tables from the profile’s `vcgt` tag.
//
// It panics if ColorSyncProfileCreateDisplayTransferTablesFromVCGT is unavailable at run time;
// use [TryColorSyncProfileCreateDisplayTransferTablesFromVCGT] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileCreateDisplayTransferTablesFromVCGT(_:_:)
func ColorSyncProfileCreateDisplayTransferTablesFromVCGT(profile coregraphics.ColorSyncProfileRef, nSamplesPerChannel *uintptr) corefoundation.CFDataRef {
	result, callErr := TryColorSyncProfileCreateDisplayTransferTablesFromVCGT(profile, nSamplesPerChannel)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileCreateLink func(profileInfo corefoundation.CFArrayRef, options corefoundation.CFDictionaryRef) coregraphics.ColorSyncProfileRef
var _colorSyncProfileCreateLinkErr error

// TryColorSyncProfileCreateLink is like [ColorSyncProfileCreateLink] but returns an error
// instead of panicking if ColorSyncProfileCreateLink is unavailable at run time.
func TryColorSyncProfileCreateLink(profileInfo corefoundation.CFArrayRef, options corefoundation.CFDictionaryRef) (coregraphics.ColorSyncProfileRef, error) {
	if _colorSyncProfileCreateLink == nil {
		return *new(coregraphics.ColorSyncProfileRef), symbolCallError("ColorSyncProfileCreateLink", "10.13", _colorSyncProfileCreateLinkErr)
	}
	return _colorSyncProfileCreateLink(profileInfo, options), nil
}

// ColorSyncProfileCreateLink creates a device link profile from an array of profiles.
//
// It panics if ColorSyncProfileCreateLink is unavailable at run time;
// use [TryColorSyncProfileCreateLink] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileCreateLink(_:_:)
func ColorSyncProfileCreateLink(profileInfo corefoundation.CFArrayRef, options corefoundation.CFDictionaryRef) coregraphics.ColorSyncProfileRef {
	result, callErr := TryColorSyncProfileCreateLink(profileInfo, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileCreateMutable func() unsafe.Pointer
var _colorSyncProfileCreateMutableErr error

// TryColorSyncProfileCreateMutable is like [ColorSyncProfileCreateMutable] but returns an error
// instead of panicking if ColorSyncProfileCreateMutable is unavailable at run time.
func TryColorSyncProfileCreateMutable() (unsafe.Pointer, error) {
	if _colorSyncProfileCreateMutable == nil {
		return nil, symbolCallError("ColorSyncProfileCreateMutable", "10.13", _colorSyncProfileCreateMutableErr)
	}
	return _colorSyncProfileCreateMutable(), nil
}

// ColorSyncProfileCreateMutable creates an empty mutable profile.
//
// It panics if ColorSyncProfileCreateMutable is unavailable at run time;
// use [TryColorSyncProfileCreateMutable] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileCreateMutable()
func ColorSyncProfileCreateMutable() unsafe.Pointer {
	result, callErr := TryColorSyncProfileCreateMutable()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileCreateMutableCopy func(prof coregraphics.ColorSyncProfileRef) unsafe.Pointer
var _colorSyncProfileCreateMutableCopyErr error

// TryColorSyncProfileCreateMutableCopy is like [ColorSyncProfileCreateMutableCopy] but returns an error
// instead of panicking if ColorSyncProfileCreateMutableCopy is unavailable at run time.
func TryColorSyncProfileCreateMutableCopy(prof coregraphics.ColorSyncProfileRef) (unsafe.Pointer, error) {
	if _colorSyncProfileCreateMutableCopy == nil {
		return nil, symbolCallError("ColorSyncProfileCreateMutableCopy", "10.13", _colorSyncProfileCreateMutableCopyErr)
	}
	return _colorSyncProfileCreateMutableCopy(prof), nil
}

// ColorSyncProfileCreateMutableCopy creates a mutable copy of a profile.
//
// It panics if ColorSyncProfileCreateMutableCopy is unavailable at run time;
// use [TryColorSyncProfileCreateMutableCopy] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileCreateMutableCopy(_:)
func ColorSyncProfileCreateMutableCopy(prof coregraphics.ColorSyncProfileRef) unsafe.Pointer {
	result, callErr := TryColorSyncProfileCreateMutableCopy(prof)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileCreateWithDisplayID func(displayID uint32) coregraphics.ColorSyncProfileRef
var _colorSyncProfileCreateWithDisplayIDErr error

// TryColorSyncProfileCreateWithDisplayID is like [ColorSyncProfileCreateWithDisplayID] but returns an error
// instead of panicking if ColorSyncProfileCreateWithDisplayID is unavailable at run time.
func TryColorSyncProfileCreateWithDisplayID(displayID uint32) (coregraphics.ColorSyncProfileRef, error) {
	if _colorSyncProfileCreateWithDisplayID == nil {
		return *new(coregraphics.ColorSyncProfileRef), symbolCallError("ColorSyncProfileCreateWithDisplayID", "10.13", _colorSyncProfileCreateWithDisplayIDErr)
	}
	return _colorSyncProfileCreateWithDisplayID(displayID), nil
}

// ColorSyncProfileCreateWithDisplayID creates a profile for the specified display.
//
// It panics if ColorSyncProfileCreateWithDisplayID is unavailable at run time;
// use [TryColorSyncProfileCreateWithDisplayID] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileCreateWithDisplayID(_:)
func ColorSyncProfileCreateWithDisplayID(displayID uint32) coregraphics.ColorSyncProfileRef {
	result, callErr := TryColorSyncProfileCreateWithDisplayID(displayID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileCreateWithName func(name corefoundation.CFStringRef) coregraphics.ColorSyncProfileRef
var _colorSyncProfileCreateWithNameErr error

// TryColorSyncProfileCreateWithName is like [ColorSyncProfileCreateWithName] but returns an error
// instead of panicking if ColorSyncProfileCreateWithName is unavailable at run time.
func TryColorSyncProfileCreateWithName(name corefoundation.CFStringRef) (coregraphics.ColorSyncProfileRef, error) {
	if _colorSyncProfileCreateWithName == nil {
		return *new(coregraphics.ColorSyncProfileRef), symbolCallError("ColorSyncProfileCreateWithName", "10.13", _colorSyncProfileCreateWithNameErr)
	}
	return _colorSyncProfileCreateWithName(name), nil
}

// ColorSyncProfileCreateWithName creates a profile from a predefined profile name.
//
// It panics if ColorSyncProfileCreateWithName is unavailable at run time;
// use [TryColorSyncProfileCreateWithName] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileCreateWithName(_:)
func ColorSyncProfileCreateWithName(name corefoundation.CFStringRef) coregraphics.ColorSyncProfileRef {
	result, callErr := TryColorSyncProfileCreateWithName(name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileCreateWithURL func(url corefoundation.CFURLRef, err *corefoundation.CFErrorRef) coregraphics.ColorSyncProfileRef
var _colorSyncProfileCreateWithURLErr error

// TryColorSyncProfileCreateWithURL is like [ColorSyncProfileCreateWithURL] but returns an error
// instead of panicking if ColorSyncProfileCreateWithURL is unavailable at run time.
func TryColorSyncProfileCreateWithURL(url corefoundation.CFURLRef, err *corefoundation.CFErrorRef) (coregraphics.ColorSyncProfileRef, error) {
	if _colorSyncProfileCreateWithURL == nil {
		return *new(coregraphics.ColorSyncProfileRef), symbolCallError("ColorSyncProfileCreateWithURL", "10.13", _colorSyncProfileCreateWithURLErr)
	}
	return _colorSyncProfileCreateWithURL(url, err), nil
}

// ColorSyncProfileCreateWithURL creates a profile from ICC profile data at a URL.
//
// It panics if ColorSyncProfileCreateWithURL is unavailable at run time;
// use [TryColorSyncProfileCreateWithURL] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileCreateWithURL(_:_:)
func ColorSyncProfileCreateWithURL(url corefoundation.CFURLRef, err *corefoundation.CFErrorRef) coregraphics.ColorSyncProfileRef {
	result, callErr := TryColorSyncProfileCreateWithURL(url, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileCreateWithURLAndOptions func(url corefoundation.CFURLRef, options corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) coregraphics.ColorSyncProfileRef
var _colorSyncProfileCreateWithURLAndOptionsErr error

// TryColorSyncProfileCreateWithURLAndOptions is like [ColorSyncProfileCreateWithURLAndOptions] but returns an error
// instead of panicking if ColorSyncProfileCreateWithURLAndOptions is unavailable at run time.
func TryColorSyncProfileCreateWithURLAndOptions(url corefoundation.CFURLRef, options corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) (coregraphics.ColorSyncProfileRef, error) {
	if _colorSyncProfileCreateWithURLAndOptions == nil {
		return *new(coregraphics.ColorSyncProfileRef), symbolCallError("ColorSyncProfileCreateWithURLAndOptions", "10.13", _colorSyncProfileCreateWithURLAndOptionsErr)
	}
	return _colorSyncProfileCreateWithURLAndOptions(url, options, err), nil
}

// ColorSyncProfileCreateWithURLAndOptions creates a profile from ICC profile data at a URL, using the given options.
//
// It panics if ColorSyncProfileCreateWithURLAndOptions is unavailable at run time;
// use [TryColorSyncProfileCreateWithURLAndOptions] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileCreateWithURLAndOptions(_:_:_:)
func ColorSyncProfileCreateWithURLAndOptions(url corefoundation.CFURLRef, options corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) coregraphics.ColorSyncProfileRef {
	result, callErr := TryColorSyncProfileCreateWithURLAndOptions(url, options, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileEstimateGamma func(prof coregraphics.ColorSyncProfileRef, err *corefoundation.CFErrorRef) float32
var _colorSyncProfileEstimateGammaErr error

// TryColorSyncProfileEstimateGamma is like [ColorSyncProfileEstimateGamma] but returns an error
// instead of panicking if ColorSyncProfileEstimateGamma is unavailable at run time.
func TryColorSyncProfileEstimateGamma(prof coregraphics.ColorSyncProfileRef, err *corefoundation.CFErrorRef) (float32, error) {
	if _colorSyncProfileEstimateGamma == nil {
		return 0.0, symbolCallError("ColorSyncProfileEstimateGamma", "10.13", _colorSyncProfileEstimateGammaErr)
	}
	return _colorSyncProfileEstimateGamma(prof, err), nil
}

// ColorSyncProfileEstimateGamma estimates the gamma of a profile.
//
// It panics if ColorSyncProfileEstimateGamma is unavailable at run time;
// use [TryColorSyncProfileEstimateGamma] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileEstimateGamma(_:_:)
func ColorSyncProfileEstimateGamma(prof coregraphics.ColorSyncProfileRef, err *corefoundation.CFErrorRef) float32 {
	result, callErr := TryColorSyncProfileEstimateGamma(prof, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileEstimateGammaWithDisplayID func(displayID int32, err *corefoundation.CFErrorRef) float32
var _colorSyncProfileEstimateGammaWithDisplayIDErr error

// TryColorSyncProfileEstimateGammaWithDisplayID is like [ColorSyncProfileEstimateGammaWithDisplayID] but returns an error
// instead of panicking if ColorSyncProfileEstimateGammaWithDisplayID is unavailable at run time.
func TryColorSyncProfileEstimateGammaWithDisplayID(displayID int32, err *corefoundation.CFErrorRef) (float32, error) {
	if _colorSyncProfileEstimateGammaWithDisplayID == nil {
		return 0.0, symbolCallError("ColorSyncProfileEstimateGammaWithDisplayID", "10.13", _colorSyncProfileEstimateGammaWithDisplayIDErr)
	}
	return _colorSyncProfileEstimateGammaWithDisplayID(displayID, err), nil
}

// ColorSyncProfileEstimateGammaWithDisplayID estimates the gamma of the profile for the specified display.
//
// It panics if ColorSyncProfileEstimateGammaWithDisplayID is unavailable at run time;
// use [TryColorSyncProfileEstimateGammaWithDisplayID] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileEstimateGammaWithDisplayID(_:_:)
func ColorSyncProfileEstimateGammaWithDisplayID(displayID int32, err *corefoundation.CFErrorRef) float32 {
	result, callErr := TryColorSyncProfileEstimateGammaWithDisplayID(displayID, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileGetDisplayTransferFormulaFromVCGT func(profile coregraphics.ColorSyncProfileRef, redMin *float32, redMax *float32, redGamma *float32, greenMin *float32, greenMax *float32, greenGamma *float32, blueMin *float32, blueMax *float32, blueGamma *float32) bool
var _colorSyncProfileGetDisplayTransferFormulaFromVCGTErr error

// TryColorSyncProfileGetDisplayTransferFormulaFromVCGT is like [ColorSyncProfileGetDisplayTransferFormulaFromVCGT] but returns an error
// instead of panicking if ColorSyncProfileGetDisplayTransferFormulaFromVCGT is unavailable at run time.
func TryColorSyncProfileGetDisplayTransferFormulaFromVCGT(profile coregraphics.ColorSyncProfileRef, redMin []float32, redMax []float32, redGamma []float32, greenMin []float32, greenMax []float32, greenGamma []float32, blueMin []float32, blueMax []float32, blueGamma []float32) (bool, error) {
	if _colorSyncProfileGetDisplayTransferFormulaFromVCGT == nil {
		return false, symbolCallError("ColorSyncProfileGetDisplayTransferFormulaFromVCGT", "10.13", _colorSyncProfileGetDisplayTransferFormulaFromVCGTErr)
	}
	return _colorSyncProfileGetDisplayTransferFormulaFromVCGT(profile, unsafe.SliceData(redMin), unsafe.SliceData(redMax), unsafe.SliceData(redGamma), unsafe.SliceData(greenMin), unsafe.SliceData(greenMax), unsafe.SliceData(greenGamma), unsafe.SliceData(blueMin), unsafe.SliceData(blueMax), unsafe.SliceData(blueGamma)), nil
}

// ColorSyncProfileGetDisplayTransferFormulaFromVCGT converts the profile’s `vcgt` tag to formula components used by [CGSetDisplayTransferByFormula].
//
// It panics if ColorSyncProfileGetDisplayTransferFormulaFromVCGT is unavailable at run time;
// use [TryColorSyncProfileGetDisplayTransferFormulaFromVCGT] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileGetDisplayTransferFormulaFromVCGT(_:_:_:_:_:_:_:_:_:_:)
func ColorSyncProfileGetDisplayTransferFormulaFromVCGT(profile coregraphics.ColorSyncProfileRef, redMin []float32, redMax []float32, redGamma []float32, greenMin []float32, greenMax []float32, greenGamma []float32, blueMin []float32, blueMax []float32, blueGamma []float32) bool {
	result, callErr := TryColorSyncProfileGetDisplayTransferFormulaFromVCGT(profile, redMin, redMax, redGamma, greenMin, greenMax, greenGamma, blueMin, blueMax, blueGamma)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileGetMD5 func(prof coregraphics.ColorSyncProfileRef) ColorSyncMD5
var _colorSyncProfileGetMD5Err error

// TryColorSyncProfileGetMD5 is like [ColorSyncProfileGetMD5] but returns an error
// instead of panicking if ColorSyncProfileGetMD5 is unavailable at run time.
func TryColorSyncProfileGetMD5(prof coregraphics.ColorSyncProfileRef) (ColorSyncMD5, error) {
	if _colorSyncProfileGetMD5 == nil {
		return ColorSyncMD5{}, symbolCallError("ColorSyncProfileGetMD5", "10.13", _colorSyncProfileGetMD5Err)
	}
	return _colorSyncProfileGetMD5(prof), nil
}

// ColorSyncProfileGetMD5 returns the MD5 digest for a profile.
//
// It panics if ColorSyncProfileGetMD5 is unavailable at run time;
// use [TryColorSyncProfileGetMD5] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileGetMD5(_:)
func ColorSyncProfileGetMD5(prof coregraphics.ColorSyncProfileRef) ColorSyncMD5 {
	result, callErr := TryColorSyncProfileGetMD5(prof)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileGetTypeID func() uint
var _colorSyncProfileGetTypeIDErr error

// TryColorSyncProfileGetTypeID is like [ColorSyncProfileGetTypeID] but returns an error
// instead of panicking if ColorSyncProfileGetTypeID is unavailable at run time.
func TryColorSyncProfileGetTypeID() (uint, error) {
	if _colorSyncProfileGetTypeID == nil {
		return 0, symbolCallError("ColorSyncProfileGetTypeID", "10.13", _colorSyncProfileGetTypeIDErr)
	}
	return _colorSyncProfileGetTypeID(), nil
}

// ColorSyncProfileGetTypeID returns the unique identifier for the ColorSync profile opaque type.
//
// It panics if ColorSyncProfileGetTypeID is unavailable at run time;
// use [TryColorSyncProfileGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileGetTypeID()
func ColorSyncProfileGetTypeID() uint {
	result, callErr := TryColorSyncProfileGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileGetURL func(prof coregraphics.ColorSyncProfileRef, err *corefoundation.CFErrorRef) corefoundation.CFURLRef
var _colorSyncProfileGetURLErr error

// TryColorSyncProfileGetURL is like [ColorSyncProfileGetURL] but returns an error
// instead of panicking if ColorSyncProfileGetURL is unavailable at run time.
func TryColorSyncProfileGetURL(prof coregraphics.ColorSyncProfileRef, err *corefoundation.CFErrorRef) (corefoundation.CFURLRef, error) {
	if _colorSyncProfileGetURL == nil {
		return *new(corefoundation.CFURLRef), symbolCallError("ColorSyncProfileGetURL", "10.13", _colorSyncProfileGetURLErr)
	}
	return _colorSyncProfileGetURL(prof, err), nil
}

// ColorSyncProfileGetURL returns the URL of a profile.
//
// It panics if ColorSyncProfileGetURL is unavailable at run time;
// use [TryColorSyncProfileGetURL] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileGetURL(_:_:)
func ColorSyncProfileGetURL(prof coregraphics.ColorSyncProfileRef, err *corefoundation.CFErrorRef) corefoundation.CFURLRef {
	result, callErr := TryColorSyncProfileGetURL(prof, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileInstall func(profile coregraphics.ColorSyncProfileRef, domain corefoundation.CFStringRef, subpath corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool
var _colorSyncProfileInstallErr error

// TryColorSyncProfileInstall is like [ColorSyncProfileInstall] but returns an error
// instead of panicking if ColorSyncProfileInstall is unavailable at run time.
func TryColorSyncProfileInstall(profile coregraphics.ColorSyncProfileRef, domain corefoundation.CFStringRef, subpath corefoundation.CFStringRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _colorSyncProfileInstall == nil {
		return false, symbolCallError("ColorSyncProfileInstall", "10.13", _colorSyncProfileInstallErr)
	}
	return _colorSyncProfileInstall(profile, domain, subpath, err), nil
}

// ColorSyncProfileInstall installs a profile in the specified domain.
//
// It panics if ColorSyncProfileInstall is unavailable at run time;
// use [TryColorSyncProfileInstall] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileInstall(_:_:_:_:)
func ColorSyncProfileInstall(profile coregraphics.ColorSyncProfileRef, domain corefoundation.CFStringRef, subpath corefoundation.CFStringRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryColorSyncProfileInstall(profile, domain, subpath, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileIsHLGBased func(arg0 coregraphics.ColorSyncProfileRef) bool
var _colorSyncProfileIsHLGBasedErr error

// TryColorSyncProfileIsHLGBased is like [ColorSyncProfileIsHLGBased] but returns an error
// instead of panicking if ColorSyncProfileIsHLGBased is unavailable at run time.
func TryColorSyncProfileIsHLGBased(arg0 coregraphics.ColorSyncProfileRef) (bool, error) {
	if _colorSyncProfileIsHLGBased == nil {
		return false, symbolCallError("ColorSyncProfileIsHLGBased", "10.13", _colorSyncProfileIsHLGBasedErr)
	}
	return _colorSyncProfileIsHLGBased(arg0), nil
}

// ColorSyncProfileIsHLGBased returns a Boolean value indicating whether the profile uses ITU BT.2100 HLG transfer functions.
//
// It panics if ColorSyncProfileIsHLGBased is unavailable at run time;
// use [TryColorSyncProfileIsHLGBased] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileIsHLGBased(_:)
func ColorSyncProfileIsHLGBased(arg0 coregraphics.ColorSyncProfileRef) bool {
	result, callErr := TryColorSyncProfileIsHLGBased(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileIsMatrixBased func(arg0 coregraphics.ColorSyncProfileRef) bool
var _colorSyncProfileIsMatrixBasedErr error

// TryColorSyncProfileIsMatrixBased is like [ColorSyncProfileIsMatrixBased] but returns an error
// instead of panicking if ColorSyncProfileIsMatrixBased is unavailable at run time.
func TryColorSyncProfileIsMatrixBased(arg0 coregraphics.ColorSyncProfileRef) (bool, error) {
	if _colorSyncProfileIsMatrixBased == nil {
		return false, symbolCallError("ColorSyncProfileIsMatrixBased", "10.13", _colorSyncProfileIsMatrixBasedErr)
	}
	return _colorSyncProfileIsMatrixBased(arg0), nil
}

// ColorSyncProfileIsMatrixBased returns a Boolean value indicating whether the profile is matrix-based.
//
// It panics if ColorSyncProfileIsMatrixBased is unavailable at run time;
// use [TryColorSyncProfileIsMatrixBased] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileIsMatrixBased(_:)
func ColorSyncProfileIsMatrixBased(arg0 coregraphics.ColorSyncProfileRef) bool {
	result, callErr := TryColorSyncProfileIsMatrixBased(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileIsPQBased func(arg0 coregraphics.ColorSyncProfileRef) bool
var _colorSyncProfileIsPQBasedErr error

// TryColorSyncProfileIsPQBased is like [ColorSyncProfileIsPQBased] but returns an error
// instead of panicking if ColorSyncProfileIsPQBased is unavailable at run time.
func TryColorSyncProfileIsPQBased(arg0 coregraphics.ColorSyncProfileRef) (bool, error) {
	if _colorSyncProfileIsPQBased == nil {
		return false, symbolCallError("ColorSyncProfileIsPQBased", "10.13", _colorSyncProfileIsPQBasedErr)
	}
	return _colorSyncProfileIsPQBased(arg0), nil
}

// ColorSyncProfileIsPQBased returns a Boolean value indicating whether the profile uses ITU BT.2100 PQ transfer functions.
//
// It panics if ColorSyncProfileIsPQBased is unavailable at run time;
// use [TryColorSyncProfileIsPQBased] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileIsPQBased(_:)
func ColorSyncProfileIsPQBased(arg0 coregraphics.ColorSyncProfileRef) bool {
	result, callErr := TryColorSyncProfileIsPQBased(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileIsWideGamut func(arg0 coregraphics.ColorSyncProfileRef) bool
var _colorSyncProfileIsWideGamutErr error

// TryColorSyncProfileIsWideGamut is like [ColorSyncProfileIsWideGamut] but returns an error
// instead of panicking if ColorSyncProfileIsWideGamut is unavailable at run time.
func TryColorSyncProfileIsWideGamut(arg0 coregraphics.ColorSyncProfileRef) (bool, error) {
	if _colorSyncProfileIsWideGamut == nil {
		return false, symbolCallError("ColorSyncProfileIsWideGamut", "10.13", _colorSyncProfileIsWideGamutErr)
	}
	return _colorSyncProfileIsWideGamut(arg0), nil
}

// ColorSyncProfileIsWideGamut returns a Boolean value indicating whether the display profile describes a wide-gamut color space.
//
// It panics if ColorSyncProfileIsWideGamut is unavailable at run time;
// use [TryColorSyncProfileIsWideGamut] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileIsWideGamut(_:)
func ColorSyncProfileIsWideGamut(arg0 coregraphics.ColorSyncProfileRef) bool {
	result, callErr := TryColorSyncProfileIsWideGamut(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileRemoveTag func(prof unsafe.Pointer, signature corefoundation.CFStringRef)
var _colorSyncProfileRemoveTagErr error

// TryColorSyncProfileRemoveTag is like [ColorSyncProfileRemoveTag] but returns an error
// instead of panicking if ColorSyncProfileRemoveTag is unavailable at run time.
func TryColorSyncProfileRemoveTag(prof unsafe.Pointer, signature corefoundation.CFStringRef) error {
	if _colorSyncProfileRemoveTag == nil {
		return symbolCallError("ColorSyncProfileRemoveTag", "10.13", _colorSyncProfileRemoveTagErr)
	}
	_colorSyncProfileRemoveTag(prof, signature)
	return nil
}

// ColorSyncProfileRemoveTag removes a tag from a mutable profile.
//
// It panics if ColorSyncProfileRemoveTag is unavailable at run time;
// use [TryColorSyncProfileRemoveTag] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileRemoveTag(_:_:)
func ColorSyncProfileRemoveTag(prof unsafe.Pointer, signature corefoundation.CFStringRef) {
	if callErr := TryColorSyncProfileRemoveTag(prof, signature); callErr != nil {
		panic(callErr)
	}
}

var _colorSyncProfileSetHeader func(prof unsafe.Pointer, header corefoundation.CFDataRef)
var _colorSyncProfileSetHeaderErr error

// TryColorSyncProfileSetHeader is like [ColorSyncProfileSetHeader] but returns an error
// instead of panicking if ColorSyncProfileSetHeader is unavailable at run time.
func TryColorSyncProfileSetHeader(prof unsafe.Pointer, header corefoundation.CFDataRef) error {
	if _colorSyncProfileSetHeader == nil {
		return symbolCallError("ColorSyncProfileSetHeader", "10.13", _colorSyncProfileSetHeaderErr)
	}
	_colorSyncProfileSetHeader(prof, header)
	return nil
}

// ColorSyncProfileSetHeader sets the header of a mutable profile.
//
// It panics if ColorSyncProfileSetHeader is unavailable at run time;
// use [TryColorSyncProfileSetHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileSetHeader(_:_:)
func ColorSyncProfileSetHeader(prof unsafe.Pointer, header corefoundation.CFDataRef) {
	if callErr := TryColorSyncProfileSetHeader(prof, header); callErr != nil {
		panic(callErr)
	}
}

var _colorSyncProfileSetTag func(prof unsafe.Pointer, signature corefoundation.CFStringRef, data corefoundation.CFDataRef)
var _colorSyncProfileSetTagErr error

// TryColorSyncProfileSetTag is like [ColorSyncProfileSetTag] but returns an error
// instead of panicking if ColorSyncProfileSetTag is unavailable at run time.
func TryColorSyncProfileSetTag(prof unsafe.Pointer, signature corefoundation.CFStringRef, data corefoundation.CFDataRef) error {
	if _colorSyncProfileSetTag == nil {
		return symbolCallError("ColorSyncProfileSetTag", "10.13", _colorSyncProfileSetTagErr)
	}
	_colorSyncProfileSetTag(prof, signature, data)
	return nil
}

// ColorSyncProfileSetTag sets a tag in a mutable profile.
//
// It panics if ColorSyncProfileSetTag is unavailable at run time;
// use [TryColorSyncProfileSetTag] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileSetTag(_:_:_:)
func ColorSyncProfileSetTag(prof unsafe.Pointer, signature corefoundation.CFStringRef, data corefoundation.CFDataRef) {
	if callErr := TryColorSyncProfileSetTag(prof, signature, data); callErr != nil {
		panic(callErr)
	}
}

var _colorSyncProfileUninstall func(profile coregraphics.ColorSyncProfileRef, err *corefoundation.CFErrorRef) bool
var _colorSyncProfileUninstallErr error

// TryColorSyncProfileUninstall is like [ColorSyncProfileUninstall] but returns an error
// instead of panicking if ColorSyncProfileUninstall is unavailable at run time.
func TryColorSyncProfileUninstall(profile coregraphics.ColorSyncProfileRef, err *corefoundation.CFErrorRef) (bool, error) {
	if _colorSyncProfileUninstall == nil {
		return false, symbolCallError("ColorSyncProfileUninstall", "10.13", _colorSyncProfileUninstallErr)
	}
	return _colorSyncProfileUninstall(profile, err), nil
}

// ColorSyncProfileUninstall uninstalls a profile.
//
// It panics if ColorSyncProfileUninstall is unavailable at run time;
// use [TryColorSyncProfileUninstall] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileUninstall(_:_:)
func ColorSyncProfileUninstall(profile coregraphics.ColorSyncProfileRef, err *corefoundation.CFErrorRef) bool {
	result, callErr := TryColorSyncProfileUninstall(profile, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncProfileVerify func(prof coregraphics.ColorSyncProfileRef, errors *corefoundation.CFErrorRef, warnings *corefoundation.CFErrorRef) bool
var _colorSyncProfileVerifyErr error

// TryColorSyncProfileVerify is like [ColorSyncProfileVerify] but returns an error
// instead of panicking if ColorSyncProfileVerify is unavailable at run time.
func TryColorSyncProfileVerify(prof coregraphics.ColorSyncProfileRef, errors *corefoundation.CFErrorRef, warnings *corefoundation.CFErrorRef) (bool, error) {
	if _colorSyncProfileVerify == nil {
		return false, symbolCallError("ColorSyncProfileVerify", "10.13", _colorSyncProfileVerifyErr)
	}
	return _colorSyncProfileVerify(prof, errors, warnings), nil
}

// ColorSyncProfileVerify verifies whether a profile can be used.
//
// It panics if ColorSyncProfileVerify is unavailable at run time;
// use [TryColorSyncProfileVerify] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncProfileVerify(_:_:_:)
func ColorSyncProfileVerify(prof coregraphics.ColorSyncProfileRef, errors *corefoundation.CFErrorRef, warnings *corefoundation.CFErrorRef) bool {
	result, callErr := TryColorSyncProfileVerify(prof, errors, warnings)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncRegisterDevice func(deviceClass corefoundation.CFStringRef, deviceID corefoundation.CFUUIDRef, deviceInfo corefoundation.CFDictionaryRef) bool
var _colorSyncRegisterDeviceErr error

// TryColorSyncRegisterDevice is like [ColorSyncRegisterDevice] but returns an error
// instead of panicking if ColorSyncRegisterDevice is unavailable at run time.
func TryColorSyncRegisterDevice(deviceClass corefoundation.CFStringRef, deviceID corefoundation.CFUUIDRef, deviceInfo corefoundation.CFDictionaryRef) (bool, error) {
	if _colorSyncRegisterDevice == nil {
		return false, symbolCallError("ColorSyncRegisterDevice", "10.13", _colorSyncRegisterDeviceErr)
	}
	return _colorSyncRegisterDevice(deviceClass, deviceID, deviceInfo), nil
}

// ColorSyncRegisterDevice registers a device of the given class with ColorSync.
//
// It panics if ColorSyncRegisterDevice is unavailable at run time;
// use [TryColorSyncRegisterDevice] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncRegisterDevice(_:_:_:)
func ColorSyncRegisterDevice(deviceClass corefoundation.CFStringRef, deviceID corefoundation.CFUUIDRef, deviceInfo corefoundation.CFDictionaryRef) bool {
	result, callErr := TryColorSyncRegisterDevice(deviceClass, deviceID, deviceInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncTransformConvert func(transform unsafe.Pointer, width uintptr, height uintptr, dst unsafe.Pointer, dstDepth ColorSyncDataDepth, dstLayout uint32, dstBytesPerRow uintptr, src unsafe.Pointer, srcDepth ColorSyncDataDepth, srcLayout uint32, srcBytesPerRow uintptr, options corefoundation.CFDictionaryRef) bool
var _colorSyncTransformConvertErr error

// TryColorSyncTransformConvert is like [ColorSyncTransformConvert] but returns an error
// instead of panicking if ColorSyncTransformConvert is unavailable at run time.
func TryColorSyncTransformConvert(transform unsafe.Pointer, width uintptr, height uintptr, dst unsafe.Pointer, dstDepth ColorSyncDataDepth, dstLayout uint32, dstBytesPerRow uintptr, src unsafe.Pointer, srcDepth ColorSyncDataDepth, srcLayout uint32, srcBytesPerRow uintptr, options corefoundation.CFDictionaryRef) (bool, error) {
	if _colorSyncTransformConvert == nil {
		return false, symbolCallError("ColorSyncTransformConvert", "10.13", _colorSyncTransformConvertErr)
	}
	return _colorSyncTransformConvert(transform, width, height, dst, dstDepth, dstLayout, dstBytesPerRow, src, srcDepth, srcLayout, srcBytesPerRow, options), nil
}

// ColorSyncTransformConvert converts color data from a source layout to a destination layout using a color transform.
//
// It panics if ColorSyncTransformConvert is unavailable at run time;
// use [TryColorSyncTransformConvert] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncTransformConvert(_:_:_:_:_:_:_:_:_:_:_:_:)
func ColorSyncTransformConvert(transform unsafe.Pointer, width uintptr, height uintptr, dst unsafe.Pointer, dstDepth ColorSyncDataDepth, dstLayout uint32, dstBytesPerRow uintptr, src unsafe.Pointer, srcDepth ColorSyncDataDepth, srcLayout uint32, srcBytesPerRow uintptr, options corefoundation.CFDictionaryRef) bool {
	result, callErr := TryColorSyncTransformConvert(transform, width, height, dst, dstDepth, dstLayout, dstBytesPerRow, src, srcDepth, srcLayout, srcBytesPerRow, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncTransformCopyProperty func(transform unsafe.Pointer, key corefoundation.CFTypeRef, options corefoundation.CFDictionaryRef) corefoundation.CFTypeRef
var _colorSyncTransformCopyPropertyErr error

// TryColorSyncTransformCopyProperty is like [ColorSyncTransformCopyProperty] but returns an error
// instead of panicking if ColorSyncTransformCopyProperty is unavailable at run time.
func TryColorSyncTransformCopyProperty(transform unsafe.Pointer, key corefoundation.CFTypeRef, options corefoundation.CFDictionaryRef) (corefoundation.CFTypeRef, error) {
	if _colorSyncTransformCopyProperty == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("ColorSyncTransformCopyProperty", "10.13", _colorSyncTransformCopyPropertyErr)
	}
	return _colorSyncTransformCopyProperty(transform, key, options), nil
}

// ColorSyncTransformCopyProperty copies a property from a color transform.
//
// It panics if ColorSyncTransformCopyProperty is unavailable at run time;
// use [TryColorSyncTransformCopyProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncTransformCopyProperty(_:_:_:)
func ColorSyncTransformCopyProperty(transform unsafe.Pointer, key corefoundation.CFTypeRef, options corefoundation.CFDictionaryRef) corefoundation.CFTypeRef {
	result, callErr := TryColorSyncTransformCopyProperty(transform, key, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncTransformCreate func(profileSequence corefoundation.CFArrayRef, options corefoundation.CFDictionaryRef) unsafe.Pointer
var _colorSyncTransformCreateErr error

// TryColorSyncTransformCreate is like [ColorSyncTransformCreate] but returns an error
// instead of panicking if ColorSyncTransformCreate is unavailable at run time.
func TryColorSyncTransformCreate(profileSequence corefoundation.CFArrayRef, options corefoundation.CFDictionaryRef) (unsafe.Pointer, error) {
	if _colorSyncTransformCreate == nil {
		return nil, symbolCallError("ColorSyncTransformCreate", "10.13", _colorSyncTransformCreateErr)
	}
	return _colorSyncTransformCreate(profileSequence, options), nil
}

// ColorSyncTransformCreate creates a color transform from a sequence of profiles.
//
// It panics if ColorSyncTransformCreate is unavailable at run time;
// use [TryColorSyncTransformCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncTransformCreate(_:_:)
func ColorSyncTransformCreate(profileSequence corefoundation.CFArrayRef, options corefoundation.CFDictionaryRef) unsafe.Pointer {
	result, callErr := TryColorSyncTransformCreate(profileSequence, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncTransformGetProfileSequence func(transform unsafe.Pointer) corefoundation.CFArrayRef
var _colorSyncTransformGetProfileSequenceErr error

// TryColorSyncTransformGetProfileSequence is like [ColorSyncTransformGetProfileSequence] but returns an error
// instead of panicking if ColorSyncTransformGetProfileSequence is unavailable at run time.
func TryColorSyncTransformGetProfileSequence(transform unsafe.Pointer) (corefoundation.CFArrayRef, error) {
	if _colorSyncTransformGetProfileSequence == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("ColorSyncTransformGetProfileSequence", "10.13", _colorSyncTransformGetProfileSequenceErr)
	}
	return _colorSyncTransformGetProfileSequence(transform), nil
}

// ColorSyncTransformGetProfileSequence returns the profile sequence used to create a color transform.
//
// It panics if ColorSyncTransformGetProfileSequence is unavailable at run time;
// use [TryColorSyncTransformGetProfileSequence] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncTransformGetProfileSequence(_:)
func ColorSyncTransformGetProfileSequence(transform unsafe.Pointer) corefoundation.CFArrayRef {
	result, callErr := TryColorSyncTransformGetProfileSequence(transform)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncTransformGetTypeID func() uint
var _colorSyncTransformGetTypeIDErr error

// TryColorSyncTransformGetTypeID is like [ColorSyncTransformGetTypeID] but returns an error
// instead of panicking if ColorSyncTransformGetTypeID is unavailable at run time.
func TryColorSyncTransformGetTypeID() (uint, error) {
	if _colorSyncTransformGetTypeID == nil {
		return 0, symbolCallError("ColorSyncTransformGetTypeID", "10.13", _colorSyncTransformGetTypeIDErr)
	}
	return _colorSyncTransformGetTypeID(), nil
}

// ColorSyncTransformGetTypeID returns the type identifier for the [ColorSyncTransform] opaque type.
//
// It panics if ColorSyncTransformGetTypeID is unavailable at run time;
// use [TryColorSyncTransformGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncTransformGetTypeID()
func ColorSyncTransformGetTypeID() uint {
	result, callErr := TryColorSyncTransformGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _colorSyncTransformSetProperty func(transform unsafe.Pointer, key corefoundation.CFTypeRef, property corefoundation.CFTypeRef)
var _colorSyncTransformSetPropertyErr error

// TryColorSyncTransformSetProperty is like [ColorSyncTransformSetProperty] but returns an error
// instead of panicking if ColorSyncTransformSetProperty is unavailable at run time.
func TryColorSyncTransformSetProperty(transform unsafe.Pointer, key corefoundation.CFTypeRef, property corefoundation.CFTypeRef) error {
	if _colorSyncTransformSetProperty == nil {
		return symbolCallError("ColorSyncTransformSetProperty", "10.13", _colorSyncTransformSetPropertyErr)
	}
	_colorSyncTransformSetProperty(transform, key, property)
	return nil
}

// ColorSyncTransformSetProperty sets a property on a color transform.
//
// It panics if ColorSyncTransformSetProperty is unavailable at run time;
// use [TryColorSyncTransformSetProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncTransformSetProperty(_:_:_:)
func ColorSyncTransformSetProperty(transform unsafe.Pointer, key corefoundation.CFTypeRef, property corefoundation.CFTypeRef) {
	if callErr := TryColorSyncTransformSetProperty(transform, key, property); callErr != nil {
		panic(callErr)
	}
}

var _colorSyncUnregisterDevice func(deviceClass corefoundation.CFStringRef, deviceID corefoundation.CFUUIDRef) bool
var _colorSyncUnregisterDeviceErr error

// TryColorSyncUnregisterDevice is like [ColorSyncUnregisterDevice] but returns an error
// instead of panicking if ColorSyncUnregisterDevice is unavailable at run time.
func TryColorSyncUnregisterDevice(deviceClass corefoundation.CFStringRef, deviceID corefoundation.CFUUIDRef) (bool, error) {
	if _colorSyncUnregisterDevice == nil {
		return false, symbolCallError("ColorSyncUnregisterDevice", "10.13", _colorSyncUnregisterDeviceErr)
	}
	return _colorSyncUnregisterDevice(deviceClass, deviceID), nil
}

// ColorSyncUnregisterDevice unregisters a device of the given class and identifier.
//
// It panics if ColorSyncUnregisterDevice is unavailable at run time;
// use [TryColorSyncUnregisterDevice] to get an error instead.
//
// See: https://developer.apple.com/documentation/ColorSync/ColorSyncUnregisterDevice(_:_:)
func ColorSyncUnregisterDevice(deviceClass corefoundation.CFStringRef, deviceID corefoundation.CFUUIDRef) bool {
	result, callErr := TryColorSyncUnregisterDevice(deviceClass, deviceID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_cGDisplayCreateUUIDFromDisplayID, &_cGDisplayCreateUUIDFromDisplayIDErr, frameworkHandle, "CGDisplayCreateUUIDFromDisplayID", "10.13")
	registerFunc(&_cGDisplayGetDisplayIDFromUUID, &_cGDisplayGetDisplayIDFromUUIDErr, frameworkHandle, "CGDisplayGetDisplayIDFromUUID", "10.13")
	registerFunc(&_colorSyncAPIVersion, &_colorSyncAPIVersionErr, frameworkHandle, "ColorSyncAPIVersion", "10.13")
	registerFunc(&_colorSyncCMMCopyCMMIdentifier, &_colorSyncCMMCopyCMMIdentifierErr, frameworkHandle, "ColorSyncCMMCopyCMMIdentifier", "10.13")
	registerFunc(&_colorSyncCMMCopyLocalizedName, &_colorSyncCMMCopyLocalizedNameErr, frameworkHandle, "ColorSyncCMMCopyLocalizedName", "10.13")
	registerFunc(&_colorSyncCMMCreate, &_colorSyncCMMCreateErr, frameworkHandle, "ColorSyncCMMCreate", "10.13")
	registerFunc(&_colorSyncCMMGetBundle, &_colorSyncCMMGetBundleErr, frameworkHandle, "ColorSyncCMMGetBundle", "10.13")
	registerFunc(&_colorSyncCMMGetTypeID, &_colorSyncCMMGetTypeIDErr, frameworkHandle, "ColorSyncCMMGetTypeID", "10.13")
	registerFunc(&_colorSyncCreateCodeFragment, &_colorSyncCreateCodeFragmentErr, frameworkHandle, "ColorSyncCreateCodeFragment", "10.13")
	registerFunc(&_colorSyncDeviceCopyDeviceInfo, &_colorSyncDeviceCopyDeviceInfoErr, frameworkHandle, "ColorSyncDeviceCopyDeviceInfo", "10.13")
	registerFunc(&_colorSyncDeviceSetCustomProfiles, &_colorSyncDeviceSetCustomProfilesErr, frameworkHandle, "ColorSyncDeviceSetCustomProfiles", "10.13")
	registerFunc(&_colorSyncIterateDeviceProfiles, &_colorSyncIterateDeviceProfilesErr, frameworkHandle, "ColorSyncIterateDeviceProfiles", "10.13")
	registerFunc(&_colorSyncIterateInstalledCMMs, &_colorSyncIterateInstalledCMMsErr, frameworkHandle, "ColorSyncIterateInstalledCMMs", "10.13")
	registerFunc(&_colorSyncIterateInstalledProfiles, &_colorSyncIterateInstalledProfilesErr, frameworkHandle, "ColorSyncIterateInstalledProfiles", "10.13")
	registerFunc(&_colorSyncIterateInstalledProfilesWithOptions, &_colorSyncIterateInstalledProfilesWithOptionsErr, frameworkHandle, "ColorSyncIterateInstalledProfilesWithOptions", "10.13")
	registerFunc(&_colorSyncProfileContainsTag, &_colorSyncProfileContainsTagErr, frameworkHandle, "ColorSyncProfileContainsTag", "10.13")
	registerFunc(&_colorSyncProfileCopyData, &_colorSyncProfileCopyDataErr, frameworkHandle, "ColorSyncProfileCopyData", "10.13")
	registerFunc(&_colorSyncProfileCopyDescriptionString, &_colorSyncProfileCopyDescriptionStringErr, frameworkHandle, "ColorSyncProfileCopyDescriptionString", "10.13")
	registerFunc(&_colorSyncProfileCopyHeader, &_colorSyncProfileCopyHeaderErr, frameworkHandle, "ColorSyncProfileCopyHeader", "10.13")
	registerFunc(&_colorSyncProfileCopyTag, &_colorSyncProfileCopyTagErr, frameworkHandle, "ColorSyncProfileCopyTag", "10.13")
	registerFunc(&_colorSyncProfileCopyTagSignatures, &_colorSyncProfileCopyTagSignaturesErr, frameworkHandle, "ColorSyncProfileCopyTagSignatures", "10.13")
	registerFunc(&_colorSyncProfileCreate, &_colorSyncProfileCreateErr, frameworkHandle, "ColorSyncProfileCreate", "10.13")
	registerFunc(&_colorSyncProfileCreateDeviceProfile, &_colorSyncProfileCreateDeviceProfileErr, frameworkHandle, "ColorSyncProfileCreateDeviceProfile", "10.13")
	registerFunc(&_colorSyncProfileCreateDisplayTransferTablesFromVCGT, &_colorSyncProfileCreateDisplayTransferTablesFromVCGTErr, frameworkHandle, "ColorSyncProfileCreateDisplayTransferTablesFromVCGT", "10.13")
	registerFunc(&_colorSyncProfileCreateLink, &_colorSyncProfileCreateLinkErr, frameworkHandle, "ColorSyncProfileCreateLink", "10.13")
	registerFunc(&_colorSyncProfileCreateMutable, &_colorSyncProfileCreateMutableErr, frameworkHandle, "ColorSyncProfileCreateMutable", "10.13")
	registerFunc(&_colorSyncProfileCreateMutableCopy, &_colorSyncProfileCreateMutableCopyErr, frameworkHandle, "ColorSyncProfileCreateMutableCopy", "10.13")
	registerFunc(&_colorSyncProfileCreateWithDisplayID, &_colorSyncProfileCreateWithDisplayIDErr, frameworkHandle, "ColorSyncProfileCreateWithDisplayID", "10.13")
	registerFunc(&_colorSyncProfileCreateWithName, &_colorSyncProfileCreateWithNameErr, frameworkHandle, "ColorSyncProfileCreateWithName", "10.13")
	registerFunc(&_colorSyncProfileCreateWithURL, &_colorSyncProfileCreateWithURLErr, frameworkHandle, "ColorSyncProfileCreateWithURL", "10.13")
	registerFunc(&_colorSyncProfileCreateWithURLAndOptions, &_colorSyncProfileCreateWithURLAndOptionsErr, frameworkHandle, "ColorSyncProfileCreateWithURLAndOptions", "10.13")
	registerFunc(&_colorSyncProfileEstimateGamma, &_colorSyncProfileEstimateGammaErr, frameworkHandle, "ColorSyncProfileEstimateGamma", "10.13")
	registerFunc(&_colorSyncProfileEstimateGammaWithDisplayID, &_colorSyncProfileEstimateGammaWithDisplayIDErr, frameworkHandle, "ColorSyncProfileEstimateGammaWithDisplayID", "10.13")
	registerFunc(&_colorSyncProfileGetDisplayTransferFormulaFromVCGT, &_colorSyncProfileGetDisplayTransferFormulaFromVCGTErr, frameworkHandle, "ColorSyncProfileGetDisplayTransferFormulaFromVCGT", "10.13")
	registerFunc(&_colorSyncProfileGetMD5, &_colorSyncProfileGetMD5Err, frameworkHandle, "ColorSyncProfileGetMD5", "10.13")
	registerFunc(&_colorSyncProfileGetTypeID, &_colorSyncProfileGetTypeIDErr, frameworkHandle, "ColorSyncProfileGetTypeID", "10.13")
	registerFunc(&_colorSyncProfileGetURL, &_colorSyncProfileGetURLErr, frameworkHandle, "ColorSyncProfileGetURL", "10.13")
	registerFunc(&_colorSyncProfileInstall, &_colorSyncProfileInstallErr, frameworkHandle, "ColorSyncProfileInstall", "10.13")
	registerFunc(&_colorSyncProfileIsHLGBased, &_colorSyncProfileIsHLGBasedErr, frameworkHandle, "ColorSyncProfileIsHLGBased", "10.13")
	registerFunc(&_colorSyncProfileIsMatrixBased, &_colorSyncProfileIsMatrixBasedErr, frameworkHandle, "ColorSyncProfileIsMatrixBased", "10.13")
	registerFunc(&_colorSyncProfileIsPQBased, &_colorSyncProfileIsPQBasedErr, frameworkHandle, "ColorSyncProfileIsPQBased", "10.13")
	registerFunc(&_colorSyncProfileIsWideGamut, &_colorSyncProfileIsWideGamutErr, frameworkHandle, "ColorSyncProfileIsWideGamut", "10.13")
	registerFunc(&_colorSyncProfileRemoveTag, &_colorSyncProfileRemoveTagErr, frameworkHandle, "ColorSyncProfileRemoveTag", "10.13")
	registerFunc(&_colorSyncProfileSetHeader, &_colorSyncProfileSetHeaderErr, frameworkHandle, "ColorSyncProfileSetHeader", "10.13")
	registerFunc(&_colorSyncProfileSetTag, &_colorSyncProfileSetTagErr, frameworkHandle, "ColorSyncProfileSetTag", "10.13")
	registerFunc(&_colorSyncProfileUninstall, &_colorSyncProfileUninstallErr, frameworkHandle, "ColorSyncProfileUninstall", "10.13")
	registerFunc(&_colorSyncProfileVerify, &_colorSyncProfileVerifyErr, frameworkHandle, "ColorSyncProfileVerify", "10.13")
	registerFunc(&_colorSyncRegisterDevice, &_colorSyncRegisterDeviceErr, frameworkHandle, "ColorSyncRegisterDevice", "10.13")
	registerFunc(&_colorSyncTransformConvert, &_colorSyncTransformConvertErr, frameworkHandle, "ColorSyncTransformConvert", "10.13")
	registerFunc(&_colorSyncTransformCopyProperty, &_colorSyncTransformCopyPropertyErr, frameworkHandle, "ColorSyncTransformCopyProperty", "10.13")
	registerFunc(&_colorSyncTransformCreate, &_colorSyncTransformCreateErr, frameworkHandle, "ColorSyncTransformCreate", "10.13")
	registerFunc(&_colorSyncTransformGetProfileSequence, &_colorSyncTransformGetProfileSequenceErr, frameworkHandle, "ColorSyncTransformGetProfileSequence", "10.13")
	registerFunc(&_colorSyncTransformGetTypeID, &_colorSyncTransformGetTypeIDErr, frameworkHandle, "ColorSyncTransformGetTypeID", "10.13")
	registerFunc(&_colorSyncTransformSetProperty, &_colorSyncTransformSetPropertyErr, frameworkHandle, "ColorSyncTransformSetProperty", "10.13")
	registerFunc(&_colorSyncUnregisterDevice, &_colorSyncUnregisterDeviceErr, frameworkHandle, "ColorSyncUnregisterDevice", "10.13")
}
