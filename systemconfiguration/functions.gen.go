// Code generated from Apple documentation for SystemConfiguration. DO NOT EDIT.

package systemconfiguration

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/dispatch"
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
		return fmt.Sprintf("SystemConfiguration: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("SystemConfiguration: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("SystemConfiguration: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("SystemConfiguration: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in SystemConfiguration, whether or not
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
		return 0, fmt.Errorf("SystemConfiguration: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the SystemConfiguration C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the SystemConfiguration C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the SystemConfiguration symbol name into fptr, which must be a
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
			err = fmt.Errorf("SystemConfiguration: bind symbol %s: %v", name, r)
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

var _cNCopySupportedInterfacesSymbol uintptr
var _cNCopySupportedInterfacesErr error

// TryCNCopySupportedInterfaces is like [CNCopySupportedInterfaces] but returns an error
// instead of panicking if CNCopySupportedInterfaces is unavailable at run time.
func TryCNCopySupportedInterfaces() (corefoundation.CFArrayRef, error) {
	if _cNCopySupportedInterfacesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("CNCopySupportedInterfaces", "10.8", _cNCopySupportedInterfacesErr)
	}
	_r1 := appleffi.Call0(_cNCopySupportedInterfacesSymbol)
	return corefoundation.CFArrayRef(_r1), nil
}

// CNCopySupportedInterfaces returns the names of all network interfaces Captive Network Support is monitoring.
//
// It panics if CNCopySupportedInterfaces is unavailable at run time;
// use [TryCNCopySupportedInterfaces] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/CNCopySupportedInterfaces
func CNCopySupportedInterfaces() corefoundation.CFArrayRef {
	result, callErr := TryCNCopySupportedInterfaces()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cNMarkPortalOfflineSymbol uintptr
var _cNMarkPortalOfflineErr error

// TryCNMarkPortalOffline is like [CNMarkPortalOffline] but returns an error
// instead of panicking if CNMarkPortalOffline is unavailable at run time.
func TryCNMarkPortalOffline(interfaceName corefoundation.CFStringRef) (bool, error) {
	if _cNMarkPortalOfflineSymbol == 0 {
		return false, symbolCallError("CNMarkPortalOffline", "10.8", _cNMarkPortalOfflineErr)
	}
	_r1 := appleffi.Call1(_cNMarkPortalOfflineSymbol, uintptr(interfaceName))
	return byte(_r1) != 0, nil
}

// CNMarkPortalOffline informs Captive Network Support that the device is not authenticated on a captive network.
//
// It panics if CNMarkPortalOffline is unavailable at run time;
// use [TryCNMarkPortalOffline] to get an error instead.
//
// Introduced in macOS 10.8.
//
// Deprecated: Deprecated.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/CNMarkPortalOffline
func CNMarkPortalOffline(interfaceName corefoundation.CFStringRef) bool {
	result, callErr := TryCNMarkPortalOffline(interfaceName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cNMarkPortalOnlineSymbol uintptr
var _cNMarkPortalOnlineErr error

// TryCNMarkPortalOnline is like [CNMarkPortalOnline] but returns an error
// instead of panicking if CNMarkPortalOnline is unavailable at run time.
func TryCNMarkPortalOnline(interfaceName corefoundation.CFStringRef) (bool, error) {
	if _cNMarkPortalOnlineSymbol == 0 {
		return false, symbolCallError("CNMarkPortalOnline", "10.8", _cNMarkPortalOnlineErr)
	}
	_r1 := appleffi.Call1(_cNMarkPortalOnlineSymbol, uintptr(interfaceName))
	return byte(_r1) != 0, nil
}

// CNMarkPortalOnline informs Captive Network Support that the application has successfully authenticated the device to a captive network.
//
// It panics if CNMarkPortalOnline is unavailable at run time;
// use [TryCNMarkPortalOnline] to get an error instead.
//
// Introduced in macOS 10.8.
//
// Deprecated: Deprecated.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/CNMarkPortalOnline
func CNMarkPortalOnline(interfaceName corefoundation.CFStringRef) bool {
	result, callErr := TryCNMarkPortalOnline(interfaceName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cNSetSupportedSSIDsSymbol uintptr
var _cNSetSupportedSSIDsErr error

// TryCNSetSupportedSSIDs is like [CNSetSupportedSSIDs] but returns an error
// instead of panicking if CNSetSupportedSSIDs is unavailable at run time.
func TryCNSetSupportedSSIDs(ssidArray corefoundation.CFArrayRef) (bool, error) {
	if _cNSetSupportedSSIDsSymbol == 0 {
		return false, symbolCallError("CNSetSupportedSSIDs", "10.8", _cNSetSupportedSSIDsErr)
	}
	_r1 := appleffi.Call1(_cNSetSupportedSSIDsSymbol, uintptr(ssidArray))
	return byte(_r1) != 0, nil
}

// CNSetSupportedSSIDs specifies an updated list of captive network SSIDs that the application performs authentication on.
//
// It panics if CNSetSupportedSSIDs is unavailable at run time;
// use [TryCNSetSupportedSSIDs] to get an error instead.
//
// Introduced in macOS 10.8.
//
// Deprecated: Deprecated.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/CNSetSupportedSSIDs
func CNSetSupportedSSIDs(ssidArray corefoundation.CFArrayRef) bool {
	result, callErr := TryCNSetSupportedSSIDs(ssidArray)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dHCPClientPreferencesCopyApplicationOptionsSymbol uintptr
var _dHCPClientPreferencesCopyApplicationOptionsErr error

// TryDHCPClientPreferencesCopyApplicationOptions is like [DHCPClientPreferencesCopyApplicationOptions] but returns an error
// instead of panicking if DHCPClientPreferencesCopyApplicationOptions is unavailable at run time.
func TryDHCPClientPreferencesCopyApplicationOptions(applicationID corefoundation.CFStringRef, count *int) (*uint8, error) {
	if _dHCPClientPreferencesCopyApplicationOptionsSymbol == 0 {
		return nil, symbolCallError("DHCPClientPreferencesCopyApplicationOptions", "10.1", _dHCPClientPreferencesCopyApplicationOptionsErr)
	}
	_r1 := appleffi.Call2(_dHCPClientPreferencesCopyApplicationOptionsSymbol, uintptr(applicationID), uintptr(unsafe.Pointer(count)))
	return *(*(*uint8))(unsafe.Pointer(&_r1)), nil
}

// DHCPClientPreferencesCopyApplicationOptions returns the list of options for the specified application ID.
//
// It panics if DHCPClientPreferencesCopyApplicationOptions is unavailable at run time;
// use [TryDHCPClientPreferencesCopyApplicationOptions] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/DHCPClientPreferencesCopyApplicationOptions
func DHCPClientPreferencesCopyApplicationOptions(applicationID corefoundation.CFStringRef, count *int) *uint8 {
	result, callErr := TryDHCPClientPreferencesCopyApplicationOptions(applicationID, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dHCPClientPreferencesSetApplicationOptions func(applicationID corefoundation.CFStringRef, options *byte, count int) bool
var _dHCPClientPreferencesSetApplicationOptionsErr error

// TryDHCPClientPreferencesSetApplicationOptions is like [DHCPClientPreferencesSetApplicationOptions] but returns an error
// instead of panicking if DHCPClientPreferencesSetApplicationOptions is unavailable at run time.
func TryDHCPClientPreferencesSetApplicationOptions(applicationID corefoundation.CFStringRef, options []byte, count int) (bool, error) {
	if _dHCPClientPreferencesSetApplicationOptions == nil {
		return false, symbolCallError("DHCPClientPreferencesSetApplicationOptions", "10.1", _dHCPClientPreferencesSetApplicationOptionsErr)
	}
	return _dHCPClientPreferencesSetApplicationOptions(applicationID, unsafe.SliceData(options), count), nil
}

// DHCPClientPreferencesSetApplicationOptions updates the DHCP client preferences to include the specified list of options for the specified application ID.
//
// It panics if DHCPClientPreferencesSetApplicationOptions is unavailable at run time;
// use [TryDHCPClientPreferencesSetApplicationOptions] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/DHCPClientPreferencesSetApplicationOptions
func DHCPClientPreferencesSetApplicationOptions(applicationID corefoundation.CFStringRef, options []byte, count int) bool {
	result, callErr := TryDHCPClientPreferencesSetApplicationOptions(applicationID, options, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dHCPInfoGetLeaseExpirationTimeSymbol uintptr
var _dHCPInfoGetLeaseExpirationTimeErr error

// TryDHCPInfoGetLeaseExpirationTime is like [DHCPInfoGetLeaseExpirationTime] but returns an error
// instead of panicking if DHCPInfoGetLeaseExpirationTime is unavailable at run time.
func TryDHCPInfoGetLeaseExpirationTime(info corefoundation.CFDictionaryRef) (corefoundation.CFDateRef, error) {
	if _dHCPInfoGetLeaseExpirationTimeSymbol == 0 {
		return *new(corefoundation.CFDateRef), symbolCallError("DHCPInfoGetLeaseExpirationTime", "10.8", _dHCPInfoGetLeaseExpirationTimeErr)
	}
	_r1 := appleffi.Call1(_dHCPInfoGetLeaseExpirationTimeSymbol, uintptr(info))
	return corefoundation.CFDateRef(_r1), nil
}

// DHCPInfoGetLeaseExpirationTime returns the lease expiration time data.
//
// It panics if DHCPInfoGetLeaseExpirationTime is unavailable at run time;
// use [TryDHCPInfoGetLeaseExpirationTime] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/DHCPInfoGetLeaseExpirationTime
func DHCPInfoGetLeaseExpirationTime(info corefoundation.CFDictionaryRef) corefoundation.CFDateRef {
	result, callErr := TryDHCPInfoGetLeaseExpirationTime(info)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dHCPInfoGetLeaseStartTimeSymbol uintptr
var _dHCPInfoGetLeaseStartTimeErr error

// TryDHCPInfoGetLeaseStartTime is like [DHCPInfoGetLeaseStartTime] but returns an error
// instead of panicking if DHCPInfoGetLeaseStartTime is unavailable at run time.
func TryDHCPInfoGetLeaseStartTime(info corefoundation.CFDictionaryRef) (corefoundation.CFDateRef, error) {
	if _dHCPInfoGetLeaseStartTimeSymbol == 0 {
		return *new(corefoundation.CFDateRef), symbolCallError("DHCPInfoGetLeaseStartTime", "10.1", _dHCPInfoGetLeaseStartTimeErr)
	}
	_r1 := appleffi.Call1(_dHCPInfoGetLeaseStartTimeSymbol, uintptr(info))
	return corefoundation.CFDateRef(_r1), nil
}

// DHCPInfoGetLeaseStartTime returns the lease start time data.
//
// It panics if DHCPInfoGetLeaseStartTime is unavailable at run time;
// use [TryDHCPInfoGetLeaseStartTime] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/DHCPInfoGetLeaseStartTime
func DHCPInfoGetLeaseStartTime(info corefoundation.CFDictionaryRef) corefoundation.CFDateRef {
	result, callErr := TryDHCPInfoGetLeaseStartTime(info)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _dHCPInfoGetOptionDataSymbol uintptr
var _dHCPInfoGetOptionDataErr error

// TryDHCPInfoGetOptionData is like [DHCPInfoGetOptionData] but returns an error
// instead of panicking if DHCPInfoGetOptionData is unavailable at run time.
func TryDHCPInfoGetOptionData(info corefoundation.CFDictionaryRef, code uint8) (corefoundation.CFDataRef, error) {
	if _dHCPInfoGetOptionDataSymbol == 0 {
		return *new(corefoundation.CFDataRef), symbolCallError("DHCPInfoGetOptionData", "10.1", _dHCPInfoGetOptionDataErr)
	}
	_r1 := appleffi.Call2(_dHCPInfoGetOptionDataSymbol, uintptr(info), uintptr(code))
	return corefoundation.CFDataRef(_r1), nil
}

// DHCPInfoGetOptionData returns DHCP option data, if present.
//
// It panics if DHCPInfoGetOptionData is unavailable at run time;
// use [TryDHCPInfoGetOptionData] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/DHCPInfoGetOptionData
func DHCPInfoGetOptionData(info corefoundation.CFDictionaryRef, code uint8) corefoundation.CFDataRef {
	result, callErr := TryDHCPInfoGetOptionData(info, code)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCBondInterfaceCopyAllSymbol uintptr
var _sCBondInterfaceCopyAllErr error

// TrySCBondInterfaceCopyAll is like [SCBondInterfaceCopyAll] but returns an error
// instead of panicking if SCBondInterfaceCopyAll is unavailable at run time.
func TrySCBondInterfaceCopyAll(prefs SCPreferencesRef) (corefoundation.CFArrayRef, error) {
	if _sCBondInterfaceCopyAllSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCBondInterfaceCopyAll", "10.5", _sCBondInterfaceCopyAllErr)
	}
	_r1 := appleffi.Call1(_sCBondInterfaceCopyAllSymbol, uintptr(prefs))
	return corefoundation.CFArrayRef(_r1), nil
}

// SCBondInterfaceCopyAll returns all Ethernet bond interfaces on the system.
//
// It panics if SCBondInterfaceCopyAll is unavailable at run time;
// use [TrySCBondInterfaceCopyAll] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCBondInterfaceCopyAll(_:)
func SCBondInterfaceCopyAll(prefs SCPreferencesRef) corefoundation.CFArrayRef {
	result, callErr := TrySCBondInterfaceCopyAll(prefs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCBondInterfaceCopyAvailableMemberInterfacesSymbol uintptr
var _sCBondInterfaceCopyAvailableMemberInterfacesErr error

// TrySCBondInterfaceCopyAvailableMemberInterfaces is like [SCBondInterfaceCopyAvailableMemberInterfaces] but returns an error
// instead of panicking if SCBondInterfaceCopyAvailableMemberInterfaces is unavailable at run time.
func TrySCBondInterfaceCopyAvailableMemberInterfaces(prefs SCPreferencesRef) (corefoundation.CFArrayRef, error) {
	if _sCBondInterfaceCopyAvailableMemberInterfacesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCBondInterfaceCopyAvailableMemberInterfaces", "10.5", _sCBondInterfaceCopyAvailableMemberInterfacesErr)
	}
	_r1 := appleffi.Call1(_sCBondInterfaceCopyAvailableMemberInterfacesSymbol, uintptr(prefs))
	return corefoundation.CFArrayRef(_r1), nil
}

// SCBondInterfaceCopyAvailableMemberInterfaces returns all network capable devices on the system that can be added to an Ethernet bond interface.
//
// It panics if SCBondInterfaceCopyAvailableMemberInterfaces is unavailable at run time;
// use [TrySCBondInterfaceCopyAvailableMemberInterfaces] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCBondInterfaceCopyAvailableMemberInterfaces(_:)
func SCBondInterfaceCopyAvailableMemberInterfaces(prefs SCPreferencesRef) corefoundation.CFArrayRef {
	result, callErr := TrySCBondInterfaceCopyAvailableMemberInterfaces(prefs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCBondInterfaceCopyStatusSymbol uintptr
var _sCBondInterfaceCopyStatusErr error

// TrySCBondInterfaceCopyStatus is like [SCBondInterfaceCopyStatus] but returns an error
// instead of panicking if SCBondInterfaceCopyStatus is unavailable at run time.
func TrySCBondInterfaceCopyStatus(bond SCBondInterfaceRef) (SCBondStatusRef, error) {
	if _sCBondInterfaceCopyStatusSymbol == 0 {
		return *new(SCBondStatusRef), symbolCallError("SCBondInterfaceCopyStatus", "10.5", _sCBondInterfaceCopyStatusErr)
	}
	_r1 := appleffi.Call1(_sCBondInterfaceCopyStatusSymbol, uintptr(bond))
	return SCBondStatusRef(_r1), nil
}

// SCBondInterfaceCopyStatus returns the status of the specified Ethernet bond interface.
//
// It panics if SCBondInterfaceCopyStatus is unavailable at run time;
// use [TrySCBondInterfaceCopyStatus] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCBondInterfaceCopyStatus(_:)
func SCBondInterfaceCopyStatus(bond SCBondInterfaceRef) SCBondStatusRef {
	result, callErr := TrySCBondInterfaceCopyStatus(bond)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCBondInterfaceCreateSymbol uintptr
var _sCBondInterfaceCreateErr error

// TrySCBondInterfaceCreate is like [SCBondInterfaceCreate] but returns an error
// instead of panicking if SCBondInterfaceCreate is unavailable at run time.
func TrySCBondInterfaceCreate(prefs SCPreferencesRef) (SCBondInterfaceRef, error) {
	if _sCBondInterfaceCreateSymbol == 0 {
		return *new(SCBondInterfaceRef), symbolCallError("SCBondInterfaceCreate", "10.5", _sCBondInterfaceCreateErr)
	}
	_r1 := appleffi.Call1(_sCBondInterfaceCreateSymbol, uintptr(prefs))
	return SCBondInterfaceRef(_r1), nil
}

// SCBondInterfaceCreate creates a new Ethernet bond interface.
//
// It panics if SCBondInterfaceCreate is unavailable at run time;
// use [TrySCBondInterfaceCreate] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCBondInterfaceCreate(_:)
func SCBondInterfaceCreate(prefs SCPreferencesRef) SCBondInterfaceRef {
	result, callErr := TrySCBondInterfaceCreate(prefs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCBondInterfaceGetMemberInterfacesSymbol uintptr
var _sCBondInterfaceGetMemberInterfacesErr error

// TrySCBondInterfaceGetMemberInterfaces is like [SCBondInterfaceGetMemberInterfaces] but returns an error
// instead of panicking if SCBondInterfaceGetMemberInterfaces is unavailable at run time.
func TrySCBondInterfaceGetMemberInterfaces(bond SCBondInterfaceRef) (corefoundation.CFArrayRef, error) {
	if _sCBondInterfaceGetMemberInterfacesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCBondInterfaceGetMemberInterfaces", "10.5", _sCBondInterfaceGetMemberInterfacesErr)
	}
	_r1 := appleffi.Call1(_sCBondInterfaceGetMemberInterfacesSymbol, uintptr(bond))
	return corefoundation.CFArrayRef(_r1), nil
}

// SCBondInterfaceGetMemberInterfaces returns the member interfaces for the specified Ethernet bond interface.
//
// It panics if SCBondInterfaceGetMemberInterfaces is unavailable at run time;
// use [TrySCBondInterfaceGetMemberInterfaces] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCBondInterfaceGetMemberInterfaces(_:)
func SCBondInterfaceGetMemberInterfaces(bond SCBondInterfaceRef) corefoundation.CFArrayRef {
	result, callErr := TrySCBondInterfaceGetMemberInterfaces(bond)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCBondInterfaceGetOptionsSymbol uintptr
var _sCBondInterfaceGetOptionsErr error

// TrySCBondInterfaceGetOptions is like [SCBondInterfaceGetOptions] but returns an error
// instead of panicking if SCBondInterfaceGetOptions is unavailable at run time.
func TrySCBondInterfaceGetOptions(bond SCBondInterfaceRef) (corefoundation.CFDictionaryRef, error) {
	if _sCBondInterfaceGetOptionsSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("SCBondInterfaceGetOptions", "10.5", _sCBondInterfaceGetOptionsErr)
	}
	_r1 := appleffi.Call1(_sCBondInterfaceGetOptionsSymbol, uintptr(bond))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// SCBondInterfaceGetOptions returns the configuration settings associated with the specified Ethernet bond interface.
//
// It panics if SCBondInterfaceGetOptions is unavailable at run time;
// use [TrySCBondInterfaceGetOptions] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCBondInterfaceGetOptions(_:)
func SCBondInterfaceGetOptions(bond SCBondInterfaceRef) corefoundation.CFDictionaryRef {
	result, callErr := TrySCBondInterfaceGetOptions(bond)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCBondInterfaceRemoveSymbol uintptr
var _sCBondInterfaceRemoveErr error

// TrySCBondInterfaceRemove is like [SCBondInterfaceRemove] but returns an error
// instead of panicking if SCBondInterfaceRemove is unavailable at run time.
func TrySCBondInterfaceRemove(bond SCBondInterfaceRef) (bool, error) {
	if _sCBondInterfaceRemoveSymbol == 0 {
		return false, symbolCallError("SCBondInterfaceRemove", "10.5", _sCBondInterfaceRemoveErr)
	}
	_r1 := appleffi.Call1(_sCBondInterfaceRemoveSymbol, uintptr(bond))
	return byte(_r1) != 0, nil
}

// SCBondInterfaceRemove removes the Ethernet bond interface from the configuration.
//
// It panics if SCBondInterfaceRemove is unavailable at run time;
// use [TrySCBondInterfaceRemove] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCBondInterfaceRemove(_:)
func SCBondInterfaceRemove(bond SCBondInterfaceRef) bool {
	result, callErr := TrySCBondInterfaceRemove(bond)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCBondInterfaceSetLocalizedDisplayNameSymbol uintptr
var _sCBondInterfaceSetLocalizedDisplayNameErr error

// TrySCBondInterfaceSetLocalizedDisplayName is like [SCBondInterfaceSetLocalizedDisplayName] but returns an error
// instead of panicking if SCBondInterfaceSetLocalizedDisplayName is unavailable at run time.
func TrySCBondInterfaceSetLocalizedDisplayName(bond SCBondInterfaceRef, newName corefoundation.CFStringRef) (bool, error) {
	if _sCBondInterfaceSetLocalizedDisplayNameSymbol == 0 {
		return false, symbolCallError("SCBondInterfaceSetLocalizedDisplayName", "10.5", _sCBondInterfaceSetLocalizedDisplayNameErr)
	}
	_r1 := appleffi.Call2(_sCBondInterfaceSetLocalizedDisplayNameSymbol, uintptr(bond), uintptr(newName))
	return byte(_r1) != 0, nil
}

// SCBondInterfaceSetLocalizedDisplayName sets the localized display name for the specified Ethernet bond interface.
//
// It panics if SCBondInterfaceSetLocalizedDisplayName is unavailable at run time;
// use [TrySCBondInterfaceSetLocalizedDisplayName] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCBondInterfaceSetLocalizedDisplayName(_:_:)
func SCBondInterfaceSetLocalizedDisplayName(bond SCBondInterfaceRef, newName corefoundation.CFStringRef) bool {
	result, callErr := TrySCBondInterfaceSetLocalizedDisplayName(bond, newName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCBondInterfaceSetMemberInterfacesSymbol uintptr
var _sCBondInterfaceSetMemberInterfacesErr error

// TrySCBondInterfaceSetMemberInterfaces is like [SCBondInterfaceSetMemberInterfaces] but returns an error
// instead of panicking if SCBondInterfaceSetMemberInterfaces is unavailable at run time.
func TrySCBondInterfaceSetMemberInterfaces(bond SCBondInterfaceRef, members corefoundation.CFArrayRef) (bool, error) {
	if _sCBondInterfaceSetMemberInterfacesSymbol == 0 {
		return false, symbolCallError("SCBondInterfaceSetMemberInterfaces", "10.5", _sCBondInterfaceSetMemberInterfacesErr)
	}
	_r1 := appleffi.Call2(_sCBondInterfaceSetMemberInterfacesSymbol, uintptr(bond), uintptr(members))
	return byte(_r1) != 0, nil
}

// SCBondInterfaceSetMemberInterfaces sets the member interfaces for the specified Ethernet bond interface.
//
// It panics if SCBondInterfaceSetMemberInterfaces is unavailable at run time;
// use [TrySCBondInterfaceSetMemberInterfaces] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCBondInterfaceSetMemberInterfaces(_:_:)
func SCBondInterfaceSetMemberInterfaces(bond SCBondInterfaceRef, members corefoundation.CFArrayRef) bool {
	result, callErr := TrySCBondInterfaceSetMemberInterfaces(bond, members)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCBondInterfaceSetOptionsSymbol uintptr
var _sCBondInterfaceSetOptionsErr error

// TrySCBondInterfaceSetOptions is like [SCBondInterfaceSetOptions] but returns an error
// instead of panicking if SCBondInterfaceSetOptions is unavailable at run time.
func TrySCBondInterfaceSetOptions(bond SCBondInterfaceRef, newOptions corefoundation.CFDictionaryRef) (bool, error) {
	if _sCBondInterfaceSetOptionsSymbol == 0 {
		return false, symbolCallError("SCBondInterfaceSetOptions", "10.5", _sCBondInterfaceSetOptionsErr)
	}
	_r1 := appleffi.Call2(_sCBondInterfaceSetOptionsSymbol, uintptr(bond), uintptr(newOptions))
	return byte(_r1) != 0, nil
}

// SCBondInterfaceSetOptions sets the configuration settings for the specified Ethernet bond interface.
//
// It panics if SCBondInterfaceSetOptions is unavailable at run time;
// use [TrySCBondInterfaceSetOptions] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCBondInterfaceSetOptions(_:_:)
func SCBondInterfaceSetOptions(bond SCBondInterfaceRef, newOptions corefoundation.CFDictionaryRef) bool {
	result, callErr := TrySCBondInterfaceSetOptions(bond, newOptions)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCBondStatusGetInterfaceStatusSymbol uintptr
var _sCBondStatusGetInterfaceStatusErr error

// TrySCBondStatusGetInterfaceStatus is like [SCBondStatusGetInterfaceStatus] but returns an error
// instead of panicking if SCBondStatusGetInterfaceStatus is unavailable at run time.
func TrySCBondStatusGetInterfaceStatus(bondStatus SCBondStatusRef, interface_ SCNetworkInterfaceRef) (corefoundation.CFDictionaryRef, error) {
	if _sCBondStatusGetInterfaceStatusSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("SCBondStatusGetInterfaceStatus", "10.5", _sCBondStatusGetInterfaceStatusErr)
	}
	_r1 := appleffi.Call2(_sCBondStatusGetInterfaceStatusSymbol, uintptr(bondStatus), uintptr(interface_))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// SCBondStatusGetInterfaceStatus returns the status of the specified member interface of an Ethernet bond or the status of the bond as a whole.
//
// It panics if SCBondStatusGetInterfaceStatus is unavailable at run time;
// use [TrySCBondStatusGetInterfaceStatus] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCBondStatusGetInterfaceStatus(_:_:)
func SCBondStatusGetInterfaceStatus(bondStatus SCBondStatusRef, interface_ SCNetworkInterfaceRef) corefoundation.CFDictionaryRef {
	result, callErr := TrySCBondStatusGetInterfaceStatus(bondStatus, interface_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCBondStatusGetMemberInterfacesSymbol uintptr
var _sCBondStatusGetMemberInterfacesErr error

// TrySCBondStatusGetMemberInterfaces is like [SCBondStatusGetMemberInterfaces] but returns an error
// instead of panicking if SCBondStatusGetMemberInterfaces is unavailable at run time.
func TrySCBondStatusGetMemberInterfaces(bondStatus SCBondStatusRef) (corefoundation.CFArrayRef, error) {
	if _sCBondStatusGetMemberInterfacesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCBondStatusGetMemberInterfaces", "10.5", _sCBondStatusGetMemberInterfacesErr)
	}
	_r1 := appleffi.Call1(_sCBondStatusGetMemberInterfacesSymbol, uintptr(bondStatus))
	return corefoundation.CFArrayRef(_r1), nil
}

// SCBondStatusGetMemberInterfaces returns the member interfaces that are represented with the Ethernet bond interface.
//
// It panics if SCBondStatusGetMemberInterfaces is unavailable at run time;
// use [TrySCBondStatusGetMemberInterfaces] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCBondStatusGetMemberInterfaces(_:)
func SCBondStatusGetMemberInterfaces(bondStatus SCBondStatusRef) corefoundation.CFArrayRef {
	result, callErr := TrySCBondStatusGetMemberInterfaces(bondStatus)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCBondStatusGetTypeIDSymbol uintptr
var _sCBondStatusGetTypeIDErr error

// TrySCBondStatusGetTypeID is like [SCBondStatusGetTypeID] but returns an error
// instead of panicking if SCBondStatusGetTypeID is unavailable at run time.
func TrySCBondStatusGetTypeID() (uint, error) {
	if _sCBondStatusGetTypeIDSymbol == 0 {
		return 0, symbolCallError("SCBondStatusGetTypeID", "10.5", _sCBondStatusGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_sCBondStatusGetTypeIDSymbol)
	return uint(_r1), nil
}

// SCBondStatusGetTypeID returns the type identifier of all [SCBondStatusRef] instances.
//
// It panics if SCBondStatusGetTypeID is unavailable at run time;
// use [TrySCBondStatusGetTypeID] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCBondStatusGetTypeID()
func SCBondStatusGetTypeID() uint {
	result, callErr := TrySCBondStatusGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCCopyLastErrorSymbol uintptr
var _sCCopyLastErrorErr error

// TrySCCopyLastError is like [SCCopyLastError] but returns an error
// instead of panicking if SCCopyLastError is unavailable at run time.
func TrySCCopyLastError() (corefoundation.CFErrorRef, error) {
	if _sCCopyLastErrorSymbol == 0 {
		return *new(corefoundation.CFErrorRef), symbolCallError("SCCopyLastError", "10.5", _sCCopyLastErrorErr)
	}
	_r1 := appleffi.Call0(_sCCopyLastErrorSymbol)
	return corefoundation.CFErrorRef(_r1), nil
}

// SCCopyLastError returns an error or status code associated with the most recent function call.
//
// It panics if SCCopyLastError is unavailable at run time;
// use [TrySCCopyLastError] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCCopyLastError()
func SCCopyLastError() corefoundation.CFErrorRef {
	result, callErr := TrySCCopyLastError()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreAddTemporaryValueSymbol uintptr
var _sCDynamicStoreAddTemporaryValueErr error

// TrySCDynamicStoreAddTemporaryValue is like [SCDynamicStoreAddTemporaryValue] but returns an error
// instead of panicking if SCDynamicStoreAddTemporaryValue is unavailable at run time.
func TrySCDynamicStoreAddTemporaryValue(store SCDynamicStoreRef, key corefoundation.CFStringRef, value corefoundation.CFPropertyListRef) (bool, error) {
	if _sCDynamicStoreAddTemporaryValueSymbol == 0 {
		return false, symbolCallError("SCDynamicStoreAddTemporaryValue", "10.1", _sCDynamicStoreAddTemporaryValueErr)
	}
	_r1 := appleffi.Call3(_sCDynamicStoreAddTemporaryValueSymbol, uintptr(store), uintptr(key), uintptr(value))
	return byte(_r1) != 0, nil
}

// SCDynamicStoreAddTemporaryValue temporarily adds the specified key-value pair to the dynamic store, if no such key already exists.
//
// It panics if SCDynamicStoreAddTemporaryValue is unavailable at run time;
// use [TrySCDynamicStoreAddTemporaryValue] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreAddTemporaryValue(_:_:_:)
func SCDynamicStoreAddTemporaryValue(store SCDynamicStoreRef, key corefoundation.CFStringRef, value corefoundation.CFPropertyListRef) bool {
	result, callErr := TrySCDynamicStoreAddTemporaryValue(store, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreAddValueSymbol uintptr
var _sCDynamicStoreAddValueErr error

// TrySCDynamicStoreAddValue is like [SCDynamicStoreAddValue] but returns an error
// instead of panicking if SCDynamicStoreAddValue is unavailable at run time.
func TrySCDynamicStoreAddValue(store SCDynamicStoreRef, key corefoundation.CFStringRef, value corefoundation.CFPropertyListRef) (bool, error) {
	if _sCDynamicStoreAddValueSymbol == 0 {
		return false, symbolCallError("SCDynamicStoreAddValue", "10.1", _sCDynamicStoreAddValueErr)
	}
	_r1 := appleffi.Call3(_sCDynamicStoreAddValueSymbol, uintptr(store), uintptr(key), uintptr(value))
	return byte(_r1) != 0, nil
}

// SCDynamicStoreAddValue adds the specified key-value pair to the dynamic store, if no such key already exists.
//
// It panics if SCDynamicStoreAddValue is unavailable at run time;
// use [TrySCDynamicStoreAddValue] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreAddValue(_:_:_:)
func SCDynamicStoreAddValue(store SCDynamicStoreRef, key corefoundation.CFStringRef, value corefoundation.CFPropertyListRef) bool {
	result, callErr := TrySCDynamicStoreAddValue(store, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreCopyComputerNameSymbol uintptr
var _sCDynamicStoreCopyComputerNameErr error

// TrySCDynamicStoreCopyComputerName is like [SCDynamicStoreCopyComputerName] but returns an error
// instead of panicking if SCDynamicStoreCopyComputerName is unavailable at run time.
func TrySCDynamicStoreCopyComputerName(store SCDynamicStoreRef, nameEncoding *uint32) (corefoundation.CFStringRef, error) {
	if _sCDynamicStoreCopyComputerNameSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCDynamicStoreCopyComputerName", "10.1", _sCDynamicStoreCopyComputerNameErr)
	}
	_r1 := appleffi.Call2(_sCDynamicStoreCopyComputerNameSymbol, uintptr(store), uintptr(unsafe.Pointer(nameEncoding)))
	return corefoundation.CFStringRef(_r1), nil
}

// SCDynamicStoreCopyComputerName returns the current computer name.
//
// It panics if SCDynamicStoreCopyComputerName is unavailable at run time;
// use [TrySCDynamicStoreCopyComputerName] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreCopyComputerName(_:_:)
func SCDynamicStoreCopyComputerName(store SCDynamicStoreRef, nameEncoding *uint32) corefoundation.CFStringRef {
	result, callErr := TrySCDynamicStoreCopyComputerName(store, nameEncoding)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreCopyConsoleUserSymbol uintptr
var _sCDynamicStoreCopyConsoleUserErr error

// TrySCDynamicStoreCopyConsoleUser is like [SCDynamicStoreCopyConsoleUser] but returns an error
// instead of panicking if SCDynamicStoreCopyConsoleUser is unavailable at run time.
func TrySCDynamicStoreCopyConsoleUser(store SCDynamicStoreRef, uid *uint32, gid *uint32) (corefoundation.CFStringRef, error) {
	if _sCDynamicStoreCopyConsoleUserSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCDynamicStoreCopyConsoleUser", "10.1", _sCDynamicStoreCopyConsoleUserErr)
	}
	_r1 := appleffi.Call3(_sCDynamicStoreCopyConsoleUserSymbol, uintptr(store), uintptr(unsafe.Pointer(uid)), uintptr(unsafe.Pointer(gid)))
	return corefoundation.CFStringRef(_r1), nil
}

// SCDynamicStoreCopyConsoleUser returns information about the user currently logged into the system.
//
// It panics if SCDynamicStoreCopyConsoleUser is unavailable at run time;
// use [TrySCDynamicStoreCopyConsoleUser] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreCopyConsoleUser(_:_:_:)
func SCDynamicStoreCopyConsoleUser(store SCDynamicStoreRef, uid *uint32, gid *uint32) corefoundation.CFStringRef {
	result, callErr := TrySCDynamicStoreCopyConsoleUser(store, uid, gid)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreCopyDHCPInfoSymbol uintptr
var _sCDynamicStoreCopyDHCPInfoErr error

// TrySCDynamicStoreCopyDHCPInfo is like [SCDynamicStoreCopyDHCPInfo] but returns an error
// instead of panicking if SCDynamicStoreCopyDHCPInfo is unavailable at run time.
func TrySCDynamicStoreCopyDHCPInfo(store SCDynamicStoreRef, serviceID corefoundation.CFStringRef) (corefoundation.CFDictionaryRef, error) {
	if _sCDynamicStoreCopyDHCPInfoSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("SCDynamicStoreCopyDHCPInfo", "10.1", _sCDynamicStoreCopyDHCPInfoErr)
	}
	_r1 := appleffi.Call2(_sCDynamicStoreCopyDHCPInfoSymbol, uintptr(store), uintptr(serviceID))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// SCDynamicStoreCopyDHCPInfo returns the DHCP information for the specified service.
//
// It panics if SCDynamicStoreCopyDHCPInfo is unavailable at run time;
// use [TrySCDynamicStoreCopyDHCPInfo] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreCopyDHCPInfo
func SCDynamicStoreCopyDHCPInfo(store SCDynamicStoreRef, serviceID corefoundation.CFStringRef) corefoundation.CFDictionaryRef {
	result, callErr := TrySCDynamicStoreCopyDHCPInfo(store, serviceID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreCopyKeyListSymbol uintptr
var _sCDynamicStoreCopyKeyListErr error

// TrySCDynamicStoreCopyKeyList is like [SCDynamicStoreCopyKeyList] but returns an error
// instead of panicking if SCDynamicStoreCopyKeyList is unavailable at run time.
func TrySCDynamicStoreCopyKeyList(store SCDynamicStoreRef, pattern corefoundation.CFStringRef) (corefoundation.CFArrayRef, error) {
	if _sCDynamicStoreCopyKeyListSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCDynamicStoreCopyKeyList", "10.1", _sCDynamicStoreCopyKeyListErr)
	}
	_r1 := appleffi.Call2(_sCDynamicStoreCopyKeyListSymbol, uintptr(store), uintptr(pattern))
	return corefoundation.CFArrayRef(_r1), nil
}

// SCDynamicStoreCopyKeyList returns the keys that represent the current dynamic store entries that match the specified pattern.
//
// It panics if SCDynamicStoreCopyKeyList is unavailable at run time;
// use [TrySCDynamicStoreCopyKeyList] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreCopyKeyList(_:_:)
func SCDynamicStoreCopyKeyList(store SCDynamicStoreRef, pattern corefoundation.CFStringRef) corefoundation.CFArrayRef {
	result, callErr := TrySCDynamicStoreCopyKeyList(store, pattern)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreCopyLocalHostNameSymbol uintptr
var _sCDynamicStoreCopyLocalHostNameErr error

// TrySCDynamicStoreCopyLocalHostName is like [SCDynamicStoreCopyLocalHostName] but returns an error
// instead of panicking if SCDynamicStoreCopyLocalHostName is unavailable at run time.
func TrySCDynamicStoreCopyLocalHostName(store SCDynamicStoreRef) (corefoundation.CFStringRef, error) {
	if _sCDynamicStoreCopyLocalHostNameSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCDynamicStoreCopyLocalHostName", "10.1", _sCDynamicStoreCopyLocalHostNameErr)
	}
	_r1 := appleffi.Call1(_sCDynamicStoreCopyLocalHostNameSymbol, uintptr(store))
	return corefoundation.CFStringRef(_r1), nil
}

// SCDynamicStoreCopyLocalHostName returns the current local host name.
//
// It panics if SCDynamicStoreCopyLocalHostName is unavailable at run time;
// use [TrySCDynamicStoreCopyLocalHostName] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreCopyLocalHostName(_:)
func SCDynamicStoreCopyLocalHostName(store SCDynamicStoreRef) corefoundation.CFStringRef {
	result, callErr := TrySCDynamicStoreCopyLocalHostName(store)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreCopyLocationSymbol uintptr
var _sCDynamicStoreCopyLocationErr error

// TrySCDynamicStoreCopyLocation is like [SCDynamicStoreCopyLocation] but returns an error
// instead of panicking if SCDynamicStoreCopyLocation is unavailable at run time.
func TrySCDynamicStoreCopyLocation(store SCDynamicStoreRef) (corefoundation.CFStringRef, error) {
	if _sCDynamicStoreCopyLocationSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCDynamicStoreCopyLocation", "10.1", _sCDynamicStoreCopyLocationErr)
	}
	_r1 := appleffi.Call1(_sCDynamicStoreCopyLocationSymbol, uintptr(store))
	return corefoundation.CFStringRef(_r1), nil
}

// SCDynamicStoreCopyLocation returns the current location identifier.
//
// It panics if SCDynamicStoreCopyLocation is unavailable at run time;
// use [TrySCDynamicStoreCopyLocation] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreCopyLocation(_:)
func SCDynamicStoreCopyLocation(store SCDynamicStoreRef) corefoundation.CFStringRef {
	result, callErr := TrySCDynamicStoreCopyLocation(store)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreCopyMultipleSymbol uintptr
var _sCDynamicStoreCopyMultipleErr error

// TrySCDynamicStoreCopyMultiple is like [SCDynamicStoreCopyMultiple] but returns an error
// instead of panicking if SCDynamicStoreCopyMultiple is unavailable at run time.
func TrySCDynamicStoreCopyMultiple(store SCDynamicStoreRef, keys corefoundation.CFArrayRef, patterns corefoundation.CFArrayRef) (corefoundation.CFDictionaryRef, error) {
	if _sCDynamicStoreCopyMultipleSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("SCDynamicStoreCopyMultiple", "10.1", _sCDynamicStoreCopyMultipleErr)
	}
	_r1 := appleffi.Call3(_sCDynamicStoreCopyMultipleSymbol, uintptr(store), uintptr(keys), uintptr(patterns))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// SCDynamicStoreCopyMultiple returns the key-value pairs that match the specified keys and key patterns.
//
// It panics if SCDynamicStoreCopyMultiple is unavailable at run time;
// use [TrySCDynamicStoreCopyMultiple] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreCopyMultiple(_:_:_:)
func SCDynamicStoreCopyMultiple(store SCDynamicStoreRef, keys corefoundation.CFArrayRef, patterns corefoundation.CFArrayRef) corefoundation.CFDictionaryRef {
	result, callErr := TrySCDynamicStoreCopyMultiple(store, keys, patterns)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreCopyNotifiedKeysSymbol uintptr
var _sCDynamicStoreCopyNotifiedKeysErr error

// TrySCDynamicStoreCopyNotifiedKeys is like [SCDynamicStoreCopyNotifiedKeys] but returns an error
// instead of panicking if SCDynamicStoreCopyNotifiedKeys is unavailable at run time.
func TrySCDynamicStoreCopyNotifiedKeys(store SCDynamicStoreRef) (corefoundation.CFArrayRef, error) {
	if _sCDynamicStoreCopyNotifiedKeysSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCDynamicStoreCopyNotifiedKeys", "10.1", _sCDynamicStoreCopyNotifiedKeysErr)
	}
	_r1 := appleffi.Call1(_sCDynamicStoreCopyNotifiedKeysSymbol, uintptr(store))
	return corefoundation.CFArrayRef(_r1), nil
}

// SCDynamicStoreCopyNotifiedKeys returns the keys that have changed since the last call to this function.
//
// It panics if SCDynamicStoreCopyNotifiedKeys is unavailable at run time;
// use [TrySCDynamicStoreCopyNotifiedKeys] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreCopyNotifiedKeys(_:)
func SCDynamicStoreCopyNotifiedKeys(store SCDynamicStoreRef) corefoundation.CFArrayRef {
	result, callErr := TrySCDynamicStoreCopyNotifiedKeys(store)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreCopyProxiesSymbol uintptr
var _sCDynamicStoreCopyProxiesErr error

// TrySCDynamicStoreCopyProxies is like [SCDynamicStoreCopyProxies] but returns an error
// instead of panicking if SCDynamicStoreCopyProxies is unavailable at run time.
func TrySCDynamicStoreCopyProxies(store SCDynamicStoreRef) (corefoundation.CFDictionaryRef, error) {
	if _sCDynamicStoreCopyProxiesSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("SCDynamicStoreCopyProxies", "10.1", _sCDynamicStoreCopyProxiesErr)
	}
	_r1 := appleffi.Call1(_sCDynamicStoreCopyProxiesSymbol, uintptr(store))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// SCDynamicStoreCopyProxies returns the key-value pairs that represent the current internet proxy settings.
//
// It panics if SCDynamicStoreCopyProxies is unavailable at run time;
// use [TrySCDynamicStoreCopyProxies] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreCopyProxies(_:)
func SCDynamicStoreCopyProxies(store SCDynamicStoreRef) corefoundation.CFDictionaryRef {
	result, callErr := TrySCDynamicStoreCopyProxies(store)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreCopyValueSymbol uintptr
var _sCDynamicStoreCopyValueErr error

// TrySCDynamicStoreCopyValue is like [SCDynamicStoreCopyValue] but returns an error
// instead of panicking if SCDynamicStoreCopyValue is unavailable at run time.
func TrySCDynamicStoreCopyValue(store SCDynamicStoreRef, key corefoundation.CFStringRef) (corefoundation.CFPropertyListRef, error) {
	if _sCDynamicStoreCopyValueSymbol == 0 {
		return *new(corefoundation.CFPropertyListRef), symbolCallError("SCDynamicStoreCopyValue", "10.1", _sCDynamicStoreCopyValueErr)
	}
	_r1 := appleffi.Call2(_sCDynamicStoreCopyValueSymbol, uintptr(store), uintptr(key))
	return corefoundation.CFPropertyListRef(_r1), nil
}

// SCDynamicStoreCopyValue returns the value associated with the specified key.
//
// It panics if SCDynamicStoreCopyValue is unavailable at run time;
// use [TrySCDynamicStoreCopyValue] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreCopyValue(_:_:)
func SCDynamicStoreCopyValue(store SCDynamicStoreRef, key corefoundation.CFStringRef) corefoundation.CFPropertyListRef {
	result, callErr := TrySCDynamicStoreCopyValue(store, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreCreate func(allocator corefoundation.CFAllocatorRef, name corefoundation.CFStringRef, callout SCDynamicStoreCallBack, context *SCDynamicStoreContext) SCDynamicStoreRef
var _sCDynamicStoreCreateErr error

// TrySCDynamicStoreCreate is like [SCDynamicStoreCreate] but returns an error
// instead of panicking if SCDynamicStoreCreate is unavailable at run time.
func TrySCDynamicStoreCreate(allocator corefoundation.CFAllocatorRef, name corefoundation.CFStringRef, callout SCDynamicStoreCallBack, context *SCDynamicStoreContext) (SCDynamicStoreRef, error) {
	if _sCDynamicStoreCreate == nil {
		return *new(SCDynamicStoreRef), symbolCallError("SCDynamicStoreCreate", "10.1", _sCDynamicStoreCreateErr)
	}
	return _sCDynamicStoreCreate(allocator, name, callout, context), nil
}

// SCDynamicStoreCreate creates a new session used to interact with the dynamic store maintained by the System Configuration server.
//
// It panics if SCDynamicStoreCreate is unavailable at run time;
// use [TrySCDynamicStoreCreate] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreCreate(_:_:_:_:)
func SCDynamicStoreCreate(allocator corefoundation.CFAllocatorRef, name corefoundation.CFStringRef, callout SCDynamicStoreCallBack, context *SCDynamicStoreContext) SCDynamicStoreRef {
	result, callErr := TrySCDynamicStoreCreate(allocator, name, callout, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreCreateRunLoopSourceSymbol uintptr
var _sCDynamicStoreCreateRunLoopSourceErr error

// TrySCDynamicStoreCreateRunLoopSource is like [SCDynamicStoreCreateRunLoopSource] but returns an error
// instead of panicking if SCDynamicStoreCreateRunLoopSource is unavailable at run time.
func TrySCDynamicStoreCreateRunLoopSource(allocator corefoundation.CFAllocatorRef, store SCDynamicStoreRef, order int) (corefoundation.CFRunLoopSourceRef, error) {
	if _sCDynamicStoreCreateRunLoopSourceSymbol == 0 {
		return *new(corefoundation.CFRunLoopSourceRef), symbolCallError("SCDynamicStoreCreateRunLoopSource", "10.1", _sCDynamicStoreCreateRunLoopSourceErr)
	}
	_r1 := appleffi.Call3(_sCDynamicStoreCreateRunLoopSourceSymbol, uintptr(allocator), uintptr(store), uintptr(order))
	return corefoundation.CFRunLoopSourceRef(_r1), nil
}

// SCDynamicStoreCreateRunLoopSource creates a run loop source object that can be added to the application’s run loop.
//
// It panics if SCDynamicStoreCreateRunLoopSource is unavailable at run time;
// use [TrySCDynamicStoreCreateRunLoopSource] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreCreateRunLoopSource(_:_:_:)
func SCDynamicStoreCreateRunLoopSource(allocator corefoundation.CFAllocatorRef, store SCDynamicStoreRef, order int) corefoundation.CFRunLoopSourceRef {
	result, callErr := TrySCDynamicStoreCreateRunLoopSource(allocator, store, order)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreCreateWithOptions func(allocator corefoundation.CFAllocatorRef, name corefoundation.CFStringRef, storeOptions corefoundation.CFDictionaryRef, callout SCDynamicStoreCallBack, context *SCDynamicStoreContext) SCDynamicStoreRef
var _sCDynamicStoreCreateWithOptionsErr error

// TrySCDynamicStoreCreateWithOptions is like [SCDynamicStoreCreateWithOptions] but returns an error
// instead of panicking if SCDynamicStoreCreateWithOptions is unavailable at run time.
func TrySCDynamicStoreCreateWithOptions(allocator corefoundation.CFAllocatorRef, name corefoundation.CFStringRef, storeOptions corefoundation.CFDictionaryRef, callout SCDynamicStoreCallBack, context *SCDynamicStoreContext) (SCDynamicStoreRef, error) {
	if _sCDynamicStoreCreateWithOptions == nil {
		return *new(SCDynamicStoreRef), symbolCallError("SCDynamicStoreCreateWithOptions", "10.4", _sCDynamicStoreCreateWithOptionsErr)
	}
	return _sCDynamicStoreCreateWithOptions(allocator, name, storeOptions, callout, context), nil
}

// SCDynamicStoreCreateWithOptions creates a new session used to interact with the dynamic store maintained by the System Configuration server.
//
// It panics if SCDynamicStoreCreateWithOptions is unavailable at run time;
// use [TrySCDynamicStoreCreateWithOptions] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreCreateWithOptions(_:_:_:_:_:)
func SCDynamicStoreCreateWithOptions(allocator corefoundation.CFAllocatorRef, name corefoundation.CFStringRef, storeOptions corefoundation.CFDictionaryRef, callout SCDynamicStoreCallBack, context *SCDynamicStoreContext) SCDynamicStoreRef {
	result, callErr := TrySCDynamicStoreCreateWithOptions(allocator, name, storeOptions, callout, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreGetTypeIDSymbol uintptr
var _sCDynamicStoreGetTypeIDErr error

// TrySCDynamicStoreGetTypeID is like [SCDynamicStoreGetTypeID] but returns an error
// instead of panicking if SCDynamicStoreGetTypeID is unavailable at run time.
func TrySCDynamicStoreGetTypeID() (uint, error) {
	if _sCDynamicStoreGetTypeIDSymbol == 0 {
		return 0, symbolCallError("SCDynamicStoreGetTypeID", "10.1", _sCDynamicStoreGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_sCDynamicStoreGetTypeIDSymbol)
	return uint(_r1), nil
}

// SCDynamicStoreGetTypeID returns the type identifier of all [SCDynamicStore] instances.
//
// It panics if SCDynamicStoreGetTypeID is unavailable at run time;
// use [TrySCDynamicStoreGetTypeID] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreGetTypeID()
func SCDynamicStoreGetTypeID() uint {
	result, callErr := TrySCDynamicStoreGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreKeyCreateComputerNameSymbol uintptr
var _sCDynamicStoreKeyCreateComputerNameErr error

// TrySCDynamicStoreKeyCreateComputerName is like [SCDynamicStoreKeyCreateComputerName] but returns an error
// instead of panicking if SCDynamicStoreKeyCreateComputerName is unavailable at run time.
func TrySCDynamicStoreKeyCreateComputerName(allocator corefoundation.CFAllocatorRef) (corefoundation.CFStringRef, error) {
	if _sCDynamicStoreKeyCreateComputerNameSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCDynamicStoreKeyCreateComputerName", "10.1", _sCDynamicStoreKeyCreateComputerNameErr)
	}
	_r1 := appleffi.Call1(_sCDynamicStoreKeyCreateComputerNameSymbol, uintptr(allocator))
	return corefoundation.CFStringRef(_r1), nil
}

// SCDynamicStoreKeyCreateComputerName creates a key that can be used to receive notifications when the current computer name changes.
//
// It panics if SCDynamicStoreKeyCreateComputerName is unavailable at run time;
// use [TrySCDynamicStoreKeyCreateComputerName] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreKeyCreateComputerName(_:)
func SCDynamicStoreKeyCreateComputerName(allocator corefoundation.CFAllocatorRef) corefoundation.CFStringRef {
	result, callErr := TrySCDynamicStoreKeyCreateComputerName(allocator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreKeyCreateConsoleUserSymbol uintptr
var _sCDynamicStoreKeyCreateConsoleUserErr error

// TrySCDynamicStoreKeyCreateConsoleUser is like [SCDynamicStoreKeyCreateConsoleUser] but returns an error
// instead of panicking if SCDynamicStoreKeyCreateConsoleUser is unavailable at run time.
func TrySCDynamicStoreKeyCreateConsoleUser(allocator corefoundation.CFAllocatorRef) (corefoundation.CFStringRef, error) {
	if _sCDynamicStoreKeyCreateConsoleUserSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCDynamicStoreKeyCreateConsoleUser", "10.1", _sCDynamicStoreKeyCreateConsoleUserErr)
	}
	_r1 := appleffi.Call1(_sCDynamicStoreKeyCreateConsoleUserSymbol, uintptr(allocator))
	return corefoundation.CFStringRef(_r1), nil
}

// SCDynamicStoreKeyCreateConsoleUser creates a key that can be used to receive notifications when the current console user changes.
//
// It panics if SCDynamicStoreKeyCreateConsoleUser is unavailable at run time;
// use [TrySCDynamicStoreKeyCreateConsoleUser] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreKeyCreateConsoleUser(_:)
func SCDynamicStoreKeyCreateConsoleUser(allocator corefoundation.CFAllocatorRef) corefoundation.CFStringRef {
	result, callErr := TrySCDynamicStoreKeyCreateConsoleUser(allocator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreKeyCreateHostNamesSymbol uintptr
var _sCDynamicStoreKeyCreateHostNamesErr error

// TrySCDynamicStoreKeyCreateHostNames is like [SCDynamicStoreKeyCreateHostNames] but returns an error
// instead of panicking if SCDynamicStoreKeyCreateHostNames is unavailable at run time.
func TrySCDynamicStoreKeyCreateHostNames(allocator corefoundation.CFAllocatorRef) (corefoundation.CFStringRef, error) {
	if _sCDynamicStoreKeyCreateHostNamesSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCDynamicStoreKeyCreateHostNames", "10.2", _sCDynamicStoreKeyCreateHostNamesErr)
	}
	_r1 := appleffi.Call1(_sCDynamicStoreKeyCreateHostNamesSymbol, uintptr(allocator))
	return corefoundation.CFStringRef(_r1), nil
}

// SCDynamicStoreKeyCreateHostNames creates a key that can be used to receive notifications when the [HostNames] entity changes.
//
// It panics if SCDynamicStoreKeyCreateHostNames is unavailable at run time;
// use [TrySCDynamicStoreKeyCreateHostNames] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreKeyCreateHostNames(_:)
func SCDynamicStoreKeyCreateHostNames(allocator corefoundation.CFAllocatorRef) corefoundation.CFStringRef {
	result, callErr := TrySCDynamicStoreKeyCreateHostNames(allocator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreKeyCreateLocationSymbol uintptr
var _sCDynamicStoreKeyCreateLocationErr error

// TrySCDynamicStoreKeyCreateLocation is like [SCDynamicStoreKeyCreateLocation] but returns an error
// instead of panicking if SCDynamicStoreKeyCreateLocation is unavailable at run time.
func TrySCDynamicStoreKeyCreateLocation(allocator corefoundation.CFAllocatorRef) (corefoundation.CFStringRef, error) {
	if _sCDynamicStoreKeyCreateLocationSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCDynamicStoreKeyCreateLocation", "10.2", _sCDynamicStoreKeyCreateLocationErr)
	}
	_r1 := appleffi.Call1(_sCDynamicStoreKeyCreateLocationSymbol, uintptr(allocator))
	return corefoundation.CFStringRef(_r1), nil
}

// SCDynamicStoreKeyCreateLocation creates a key that can be used to receive notifications when the location identifier changes.
//
// It panics if SCDynamicStoreKeyCreateLocation is unavailable at run time;
// use [TrySCDynamicStoreKeyCreateLocation] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreKeyCreateLocation(_:)
func SCDynamicStoreKeyCreateLocation(allocator corefoundation.CFAllocatorRef) corefoundation.CFStringRef {
	result, callErr := TrySCDynamicStoreKeyCreateLocation(allocator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreKeyCreateNetworkGlobalEntitySymbol uintptr
var _sCDynamicStoreKeyCreateNetworkGlobalEntityErr error

// TrySCDynamicStoreKeyCreateNetworkGlobalEntity is like [SCDynamicStoreKeyCreateNetworkGlobalEntity] but returns an error
// instead of panicking if SCDynamicStoreKeyCreateNetworkGlobalEntity is unavailable at run time.
func TrySCDynamicStoreKeyCreateNetworkGlobalEntity(allocator corefoundation.CFAllocatorRef, domain corefoundation.CFStringRef, entity corefoundation.CFStringRef) (corefoundation.CFStringRef, error) {
	if _sCDynamicStoreKeyCreateNetworkGlobalEntitySymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCDynamicStoreKeyCreateNetworkGlobalEntity", "10.1", _sCDynamicStoreKeyCreateNetworkGlobalEntityErr)
	}
	_r1 := appleffi.Call3(_sCDynamicStoreKeyCreateNetworkGlobalEntitySymbol, uintptr(allocator), uintptr(domain), uintptr(entity))
	return corefoundation.CFStringRef(_r1), nil
}

// SCDynamicStoreKeyCreateNetworkGlobalEntity creates a dynamic store key that can be used to access a specific global (as opposed to a per-service or per-interface) network configuration entity.
//
// It panics if SCDynamicStoreKeyCreateNetworkGlobalEntity is unavailable at run time;
// use [TrySCDynamicStoreKeyCreateNetworkGlobalEntity] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreKeyCreateNetworkGlobalEntity(_:_:_:)
func SCDynamicStoreKeyCreateNetworkGlobalEntity(allocator corefoundation.CFAllocatorRef, domain corefoundation.CFStringRef, entity corefoundation.CFStringRef) corefoundation.CFStringRef {
	result, callErr := TrySCDynamicStoreKeyCreateNetworkGlobalEntity(allocator, domain, entity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreKeyCreateNetworkInterfaceSymbol uintptr
var _sCDynamicStoreKeyCreateNetworkInterfaceErr error

// TrySCDynamicStoreKeyCreateNetworkInterface is like [SCDynamicStoreKeyCreateNetworkInterface] but returns an error
// instead of panicking if SCDynamicStoreKeyCreateNetworkInterface is unavailable at run time.
func TrySCDynamicStoreKeyCreateNetworkInterface(allocator corefoundation.CFAllocatorRef, domain corefoundation.CFStringRef) (corefoundation.CFStringRef, error) {
	if _sCDynamicStoreKeyCreateNetworkInterfaceSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCDynamicStoreKeyCreateNetworkInterface", "10.1", _sCDynamicStoreKeyCreateNetworkInterfaceErr)
	}
	_r1 := appleffi.Call2(_sCDynamicStoreKeyCreateNetworkInterfaceSymbol, uintptr(allocator), uintptr(domain))
	return corefoundation.CFStringRef(_r1), nil
}

// SCDynamicStoreKeyCreateNetworkInterface creates a dynamic store key that can be used to access the network interface configuration information in the dynamic store.
//
// It panics if SCDynamicStoreKeyCreateNetworkInterface is unavailable at run time;
// use [TrySCDynamicStoreKeyCreateNetworkInterface] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreKeyCreateNetworkInterface(_:_:)
func SCDynamicStoreKeyCreateNetworkInterface(allocator corefoundation.CFAllocatorRef, domain corefoundation.CFStringRef) corefoundation.CFStringRef {
	result, callErr := TrySCDynamicStoreKeyCreateNetworkInterface(allocator, domain)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreKeyCreateNetworkInterfaceEntitySymbol uintptr
var _sCDynamicStoreKeyCreateNetworkInterfaceEntityErr error

// TrySCDynamicStoreKeyCreateNetworkInterfaceEntity is like [SCDynamicStoreKeyCreateNetworkInterfaceEntity] but returns an error
// instead of panicking if SCDynamicStoreKeyCreateNetworkInterfaceEntity is unavailable at run time.
func TrySCDynamicStoreKeyCreateNetworkInterfaceEntity(allocator corefoundation.CFAllocatorRef, domain corefoundation.CFStringRef, ifname corefoundation.CFStringRef, entity corefoundation.CFStringRef) (corefoundation.CFStringRef, error) {
	if _sCDynamicStoreKeyCreateNetworkInterfaceEntitySymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCDynamicStoreKeyCreateNetworkInterfaceEntity", "10.1", _sCDynamicStoreKeyCreateNetworkInterfaceEntityErr)
	}
	_r1 := appleffi.Call4(_sCDynamicStoreKeyCreateNetworkInterfaceEntitySymbol, uintptr(allocator), uintptr(domain), uintptr(ifname), uintptr(entity))
	return corefoundation.CFStringRef(_r1), nil
}

// SCDynamicStoreKeyCreateNetworkInterfaceEntity creates a dynamic store key that can be used to access the per-interface network configuration information in the dynamic store.
//
// It panics if SCDynamicStoreKeyCreateNetworkInterfaceEntity is unavailable at run time;
// use [TrySCDynamicStoreKeyCreateNetworkInterfaceEntity] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreKeyCreateNetworkInterfaceEntity(_:_:_:_:)
func SCDynamicStoreKeyCreateNetworkInterfaceEntity(allocator corefoundation.CFAllocatorRef, domain corefoundation.CFStringRef, ifname corefoundation.CFStringRef, entity corefoundation.CFStringRef) corefoundation.CFStringRef {
	result, callErr := TrySCDynamicStoreKeyCreateNetworkInterfaceEntity(allocator, domain, ifname, entity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreKeyCreateNetworkServiceEntitySymbol uintptr
var _sCDynamicStoreKeyCreateNetworkServiceEntityErr error

// TrySCDynamicStoreKeyCreateNetworkServiceEntity is like [SCDynamicStoreKeyCreateNetworkServiceEntity] but returns an error
// instead of panicking if SCDynamicStoreKeyCreateNetworkServiceEntity is unavailable at run time.
func TrySCDynamicStoreKeyCreateNetworkServiceEntity(allocator corefoundation.CFAllocatorRef, domain corefoundation.CFStringRef, serviceID corefoundation.CFStringRef, entity corefoundation.CFStringRef) (corefoundation.CFStringRef, error) {
	if _sCDynamicStoreKeyCreateNetworkServiceEntitySymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCDynamicStoreKeyCreateNetworkServiceEntity", "10.1", _sCDynamicStoreKeyCreateNetworkServiceEntityErr)
	}
	_r1 := appleffi.Call4(_sCDynamicStoreKeyCreateNetworkServiceEntitySymbol, uintptr(allocator), uintptr(domain), uintptr(serviceID), uintptr(entity))
	return corefoundation.CFStringRef(_r1), nil
}

// SCDynamicStoreKeyCreateNetworkServiceEntity creates a dynamic store key that can be used to access the per-service network configuration information.
//
// It panics if SCDynamicStoreKeyCreateNetworkServiceEntity is unavailable at run time;
// use [TrySCDynamicStoreKeyCreateNetworkServiceEntity] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreKeyCreateNetworkServiceEntity(_:_:_:_:)
func SCDynamicStoreKeyCreateNetworkServiceEntity(allocator corefoundation.CFAllocatorRef, domain corefoundation.CFStringRef, serviceID corefoundation.CFStringRef, entity corefoundation.CFStringRef) corefoundation.CFStringRef {
	result, callErr := TrySCDynamicStoreKeyCreateNetworkServiceEntity(allocator, domain, serviceID, entity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreKeyCreateProxiesSymbol uintptr
var _sCDynamicStoreKeyCreateProxiesErr error

// TrySCDynamicStoreKeyCreateProxies is like [SCDynamicStoreKeyCreateProxies] but returns an error
// instead of panicking if SCDynamicStoreKeyCreateProxies is unavailable at run time.
func TrySCDynamicStoreKeyCreateProxies(allocator corefoundation.CFAllocatorRef) (corefoundation.CFStringRef, error) {
	if _sCDynamicStoreKeyCreateProxiesSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCDynamicStoreKeyCreateProxies", "10.1", _sCDynamicStoreKeyCreateProxiesErr)
	}
	_r1 := appleffi.Call1(_sCDynamicStoreKeyCreateProxiesSymbol, uintptr(allocator))
	return corefoundation.CFStringRef(_r1), nil
}

// SCDynamicStoreKeyCreateProxies creates a key that can be used to receive notifications when the current network proxy settings are changed.
//
// It panics if SCDynamicStoreKeyCreateProxies is unavailable at run time;
// use [TrySCDynamicStoreKeyCreateProxies] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreKeyCreateProxies(_:)
func SCDynamicStoreKeyCreateProxies(allocator corefoundation.CFAllocatorRef) corefoundation.CFStringRef {
	result, callErr := TrySCDynamicStoreKeyCreateProxies(allocator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreNotifyValueSymbol uintptr
var _sCDynamicStoreNotifyValueErr error

// TrySCDynamicStoreNotifyValue is like [SCDynamicStoreNotifyValue] but returns an error
// instead of panicking if SCDynamicStoreNotifyValue is unavailable at run time.
func TrySCDynamicStoreNotifyValue(store SCDynamicStoreRef, key corefoundation.CFStringRef) (bool, error) {
	if _sCDynamicStoreNotifyValueSymbol == 0 {
		return false, symbolCallError("SCDynamicStoreNotifyValue", "10.1", _sCDynamicStoreNotifyValueErr)
	}
	_r1 := appleffi.Call2(_sCDynamicStoreNotifyValueSymbol, uintptr(store), uintptr(key))
	return byte(_r1) != 0, nil
}

// SCDynamicStoreNotifyValue causes a notification to be delivered for the specified key in the dynamic store.
//
// It panics if SCDynamicStoreNotifyValue is unavailable at run time;
// use [TrySCDynamicStoreNotifyValue] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreNotifyValue(_:_:)
func SCDynamicStoreNotifyValue(store SCDynamicStoreRef, key corefoundation.CFStringRef) bool {
	result, callErr := TrySCDynamicStoreNotifyValue(store, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreRemoveValueSymbol uintptr
var _sCDynamicStoreRemoveValueErr error

// TrySCDynamicStoreRemoveValue is like [SCDynamicStoreRemoveValue] but returns an error
// instead of panicking if SCDynamicStoreRemoveValue is unavailable at run time.
func TrySCDynamicStoreRemoveValue(store SCDynamicStoreRef, key corefoundation.CFStringRef) (bool, error) {
	if _sCDynamicStoreRemoveValueSymbol == 0 {
		return false, symbolCallError("SCDynamicStoreRemoveValue", "10.1", _sCDynamicStoreRemoveValueErr)
	}
	_r1 := appleffi.Call2(_sCDynamicStoreRemoveValueSymbol, uintptr(store), uintptr(key))
	return byte(_r1) != 0, nil
}

// SCDynamicStoreRemoveValue removes the value of the specified key from the dynamic store.
//
// It panics if SCDynamicStoreRemoveValue is unavailable at run time;
// use [TrySCDynamicStoreRemoveValue] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreRemoveValue(_:_:)
func SCDynamicStoreRemoveValue(store SCDynamicStoreRef, key corefoundation.CFStringRef) bool {
	result, callErr := TrySCDynamicStoreRemoveValue(store, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreSetDispatchQueue func(store SCDynamicStoreRef, queue uintptr) bool
var _sCDynamicStoreSetDispatchQueueErr error

// TrySCDynamicStoreSetDispatchQueue is like [SCDynamicStoreSetDispatchQueue] but returns an error
// instead of panicking if SCDynamicStoreSetDispatchQueue is unavailable at run time.
func TrySCDynamicStoreSetDispatchQueue(store SCDynamicStoreRef, queue dispatch.Queue) (bool, error) {
	if _sCDynamicStoreSetDispatchQueue == nil {
		return false, symbolCallError("SCDynamicStoreSetDispatchQueue", "10.6", _sCDynamicStoreSetDispatchQueueErr)
	}
	return _sCDynamicStoreSetDispatchQueue(store, uintptr(queue.Handle())), nil
}

// SCDynamicStoreSetDispatchQueue initiates notifications for the notification keys, using the specified dispatch queue for the callback.
//
// It panics if SCDynamicStoreSetDispatchQueue is unavailable at run time;
// use [TrySCDynamicStoreSetDispatchQueue] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreSetDispatchQueue(_:_:)
func SCDynamicStoreSetDispatchQueue(store SCDynamicStoreRef, queue dispatch.Queue) bool {
	result, callErr := TrySCDynamicStoreSetDispatchQueue(store, queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreSetMultipleSymbol uintptr
var _sCDynamicStoreSetMultipleErr error

// TrySCDynamicStoreSetMultiple is like [SCDynamicStoreSetMultiple] but returns an error
// instead of panicking if SCDynamicStoreSetMultiple is unavailable at run time.
func TrySCDynamicStoreSetMultiple(store SCDynamicStoreRef, keysToSet corefoundation.CFDictionaryRef, keysToRemove corefoundation.CFArrayRef, keysToNotify corefoundation.CFArrayRef) (bool, error) {
	if _sCDynamicStoreSetMultipleSymbol == 0 {
		return false, symbolCallError("SCDynamicStoreSetMultiple", "10.1", _sCDynamicStoreSetMultipleErr)
	}
	_r1 := appleffi.Call4(_sCDynamicStoreSetMultipleSymbol, uintptr(store), uintptr(keysToSet), uintptr(keysToRemove), uintptr(keysToNotify))
	return byte(_r1) != 0, nil
}

// SCDynamicStoreSetMultiple updates multiple values in the dynamic store.
//
// It panics if SCDynamicStoreSetMultiple is unavailable at run time;
// use [TrySCDynamicStoreSetMultiple] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreSetMultiple(_:_:_:_:)
func SCDynamicStoreSetMultiple(store SCDynamicStoreRef, keysToSet corefoundation.CFDictionaryRef, keysToRemove corefoundation.CFArrayRef, keysToNotify corefoundation.CFArrayRef) bool {
	result, callErr := TrySCDynamicStoreSetMultiple(store, keysToSet, keysToRemove, keysToNotify)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreSetNotificationKeysSymbol uintptr
var _sCDynamicStoreSetNotificationKeysErr error

// TrySCDynamicStoreSetNotificationKeys is like [SCDynamicStoreSetNotificationKeys] but returns an error
// instead of panicking if SCDynamicStoreSetNotificationKeys is unavailable at run time.
func TrySCDynamicStoreSetNotificationKeys(store SCDynamicStoreRef, keys corefoundation.CFArrayRef, patterns corefoundation.CFArrayRef) (bool, error) {
	if _sCDynamicStoreSetNotificationKeysSymbol == 0 {
		return false, symbolCallError("SCDynamicStoreSetNotificationKeys", "10.1", _sCDynamicStoreSetNotificationKeysErr)
	}
	_r1 := appleffi.Call3(_sCDynamicStoreSetNotificationKeysSymbol, uintptr(store), uintptr(keys), uintptr(patterns))
	return byte(_r1) != 0, nil
}

// SCDynamicStoreSetNotificationKeys specifies a set of keys and key patterns that should be monitored for changes.
//
// It panics if SCDynamicStoreSetNotificationKeys is unavailable at run time;
// use [TrySCDynamicStoreSetNotificationKeys] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreSetNotificationKeys(_:_:_:)
func SCDynamicStoreSetNotificationKeys(store SCDynamicStoreRef, keys corefoundation.CFArrayRef, patterns corefoundation.CFArrayRef) bool {
	result, callErr := TrySCDynamicStoreSetNotificationKeys(store, keys, patterns)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCDynamicStoreSetValueSymbol uintptr
var _sCDynamicStoreSetValueErr error

// TrySCDynamicStoreSetValue is like [SCDynamicStoreSetValue] but returns an error
// instead of panicking if SCDynamicStoreSetValue is unavailable at run time.
func TrySCDynamicStoreSetValue(store SCDynamicStoreRef, key corefoundation.CFStringRef, value corefoundation.CFPropertyListRef) (bool, error) {
	if _sCDynamicStoreSetValueSymbol == 0 {
		return false, symbolCallError("SCDynamicStoreSetValue", "10.1", _sCDynamicStoreSetValueErr)
	}
	_r1 := appleffi.Call3(_sCDynamicStoreSetValueSymbol, uintptr(store), uintptr(key), uintptr(value))
	return byte(_r1) != 0, nil
}

// SCDynamicStoreSetValue adds or replaces a value in the dynamic store for the specified key.
//
// It panics if SCDynamicStoreSetValue is unavailable at run time;
// use [TrySCDynamicStoreSetValue] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCDynamicStoreSetValue(_:_:_:)
func SCDynamicStoreSetValue(store SCDynamicStoreRef, key corefoundation.CFStringRef, value corefoundation.CFPropertyListRef) bool {
	result, callErr := TrySCDynamicStoreSetValue(store, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCErrorSymbol uintptr
var _sCErrorErr error

// TrySCError is like [SCError] but returns an error
// instead of panicking if SCError is unavailable at run time.
func TrySCError() (int32, error) {
	if _sCErrorSymbol == 0 {
		return 0, symbolCallError("SCError", "10.1", _sCErrorErr)
	}
	_r1 := appleffi.Call0(_sCErrorSymbol)
	return int32(_r1), nil
}

// SCError returns an error or status code associated with the most recent function call.
//
// It panics if SCError is unavailable at run time;
// use [TrySCError] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCError()
func SCError() int32 {
	result, callErr := TrySCError()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCErrorStringSymbol uintptr
var _sCErrorStringErr error

// TrySCErrorString is like [SCErrorString] but returns an error
// instead of panicking if SCErrorString is unavailable at run time.
func TrySCErrorString(status int32) (*byte, error) {
	if _sCErrorStringSymbol == 0 {
		return nil, symbolCallError("SCErrorString", "10.1", _sCErrorStringErr)
	}
	_r1 := appleffi.Call1(_sCErrorStringSymbol, uintptr(status))
	return *(*(*byte))(unsafe.Pointer(&_r1)), nil
}

// SCErrorString returns a string describing the specified status code or error code.
//
// It panics if SCErrorString is unavailable at run time;
// use [TrySCErrorString] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCErrorString(_:)
func SCErrorString(status int32) *byte {
	result, callErr := TrySCErrorString(status)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkCheckReachabilityByAddressSymbol uintptr
var _sCNetworkCheckReachabilityByAddressErr error

// TrySCNetworkCheckReachabilityByAddress is like [SCNetworkCheckReachabilityByAddress] but returns an error
// instead of panicking if SCNetworkCheckReachabilityByAddress is unavailable at run time.
func TrySCNetworkCheckReachabilityByAddress(address unsafe.Pointer, addrlen uint32, flags *SCNetworkConnectionFlags) (bool, error) {
	if _sCNetworkCheckReachabilityByAddressSymbol == 0 {
		return false, symbolCallError("SCNetworkCheckReachabilityByAddress", "10.1", _sCNetworkCheckReachabilityByAddressErr)
	}
	_r1 := appleffi.Call3(_sCNetworkCheckReachabilityByAddressSymbol, uintptr(address), uintptr(addrlen), uintptr(unsafe.Pointer(flags)))
	return byte(_r1) != 0, nil
}

// SCNetworkCheckReachabilityByAddress determines whether the specified network address is reachable using the current network configuration.
//
// It panics if SCNetworkCheckReachabilityByAddress is unavailable at run time;
// use [TrySCNetworkCheckReachabilityByAddress] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.6. See the discussion for a coding alternative.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkCheckReachabilityByAddress
func SCNetworkCheckReachabilityByAddress(address unsafe.Pointer, addrlen uint32, flags *SCNetworkConnectionFlags) bool {
	result, callErr := TrySCNetworkCheckReachabilityByAddress(address, addrlen, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkCheckReachabilityByName func(nodename string, flags *SCNetworkConnectionFlags) bool
var _sCNetworkCheckReachabilityByNameErr error

// TrySCNetworkCheckReachabilityByName is like [SCNetworkCheckReachabilityByName] but returns an error
// instead of panicking if SCNetworkCheckReachabilityByName is unavailable at run time.
func TrySCNetworkCheckReachabilityByName(nodename string, flags *SCNetworkConnectionFlags) (bool, error) {
	if _sCNetworkCheckReachabilityByName == nil {
		return false, symbolCallError("SCNetworkCheckReachabilityByName", "10.1", _sCNetworkCheckReachabilityByNameErr)
	}
	return _sCNetworkCheckReachabilityByName(nodename, flags), nil
}

// SCNetworkCheckReachabilityByName determines whether the specified network host or node name is reachable using the current network configuration.
//
// It panics if SCNetworkCheckReachabilityByName is unavailable at run time;
// use [TrySCNetworkCheckReachabilityByName] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.6. See the discussion for a coding alternative.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkCheckReachabilityByName
func SCNetworkCheckReachabilityByName(nodename string, flags *SCNetworkConnectionFlags) bool {
	result, callErr := TrySCNetworkCheckReachabilityByName(nodename, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkConnectionCopyExtendedStatusSymbol uintptr
var _sCNetworkConnectionCopyExtendedStatusErr error

// TrySCNetworkConnectionCopyExtendedStatus is like [SCNetworkConnectionCopyExtendedStatus] but returns an error
// instead of panicking if SCNetworkConnectionCopyExtendedStatus is unavailable at run time.
func TrySCNetworkConnectionCopyExtendedStatus(connection SCNetworkConnectionRef) (corefoundation.CFDictionaryRef, error) {
	if _sCNetworkConnectionCopyExtendedStatusSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("SCNetworkConnectionCopyExtendedStatus", "10.3", _sCNetworkConnectionCopyExtendedStatusErr)
	}
	_r1 := appleffi.Call1(_sCNetworkConnectionCopyExtendedStatusSymbol, uintptr(connection))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// SCNetworkConnectionCopyExtendedStatus returns the extended status of the connection.
//
// It panics if SCNetworkConnectionCopyExtendedStatus is unavailable at run time;
// use [TrySCNetworkConnectionCopyExtendedStatus] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkConnectionCopyExtendedStatus(_:)
func SCNetworkConnectionCopyExtendedStatus(connection SCNetworkConnectionRef) corefoundation.CFDictionaryRef {
	result, callErr := TrySCNetworkConnectionCopyExtendedStatus(connection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkConnectionCopyServiceIDSymbol uintptr
var _sCNetworkConnectionCopyServiceIDErr error

// TrySCNetworkConnectionCopyServiceID is like [SCNetworkConnectionCopyServiceID] but returns an error
// instead of panicking if SCNetworkConnectionCopyServiceID is unavailable at run time.
func TrySCNetworkConnectionCopyServiceID(connection SCNetworkConnectionRef) (corefoundation.CFStringRef, error) {
	if _sCNetworkConnectionCopyServiceIDSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCNetworkConnectionCopyServiceID", "10.3", _sCNetworkConnectionCopyServiceIDErr)
	}
	_r1 := appleffi.Call1(_sCNetworkConnectionCopyServiceIDSymbol, uintptr(connection))
	return corefoundation.CFStringRef(_r1), nil
}

// SCNetworkConnectionCopyServiceID returns the service ID associated with the specified network connection.
//
// It panics if SCNetworkConnectionCopyServiceID is unavailable at run time;
// use [TrySCNetworkConnectionCopyServiceID] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkConnectionCopyServiceID(_:)
func SCNetworkConnectionCopyServiceID(connection SCNetworkConnectionRef) corefoundation.CFStringRef {
	result, callErr := TrySCNetworkConnectionCopyServiceID(connection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkConnectionCopyStatisticsSymbol uintptr
var _sCNetworkConnectionCopyStatisticsErr error

// TrySCNetworkConnectionCopyStatistics is like [SCNetworkConnectionCopyStatistics] but returns an error
// instead of panicking if SCNetworkConnectionCopyStatistics is unavailable at run time.
func TrySCNetworkConnectionCopyStatistics(connection SCNetworkConnectionRef) (corefoundation.CFDictionaryRef, error) {
	if _sCNetworkConnectionCopyStatisticsSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("SCNetworkConnectionCopyStatistics", "10.3", _sCNetworkConnectionCopyStatisticsErr)
	}
	_r1 := appleffi.Call1(_sCNetworkConnectionCopyStatisticsSymbol, uintptr(connection))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// SCNetworkConnectionCopyStatistics returns the statistics of the specified connection.
//
// It panics if SCNetworkConnectionCopyStatistics is unavailable at run time;
// use [TrySCNetworkConnectionCopyStatistics] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkConnectionCopyStatistics(_:)
func SCNetworkConnectionCopyStatistics(connection SCNetworkConnectionRef) corefoundation.CFDictionaryRef {
	result, callErr := TrySCNetworkConnectionCopyStatistics(connection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkConnectionCopyUserOptionsSymbol uintptr
var _sCNetworkConnectionCopyUserOptionsErr error

// TrySCNetworkConnectionCopyUserOptions is like [SCNetworkConnectionCopyUserOptions] but returns an error
// instead of panicking if SCNetworkConnectionCopyUserOptions is unavailable at run time.
func TrySCNetworkConnectionCopyUserOptions(connection SCNetworkConnectionRef) (corefoundation.CFDictionaryRef, error) {
	if _sCNetworkConnectionCopyUserOptionsSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("SCNetworkConnectionCopyUserOptions", "10.3", _sCNetworkConnectionCopyUserOptionsErr)
	}
	_r1 := appleffi.Call1(_sCNetworkConnectionCopyUserOptionsSymbol, uintptr(connection))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// SCNetworkConnectionCopyUserOptions gets the user options used to start the specified connection.
//
// It panics if SCNetworkConnectionCopyUserOptions is unavailable at run time;
// use [TrySCNetworkConnectionCopyUserOptions] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkConnectionCopyUserOptions(_:)
func SCNetworkConnectionCopyUserOptions(connection SCNetworkConnectionRef) corefoundation.CFDictionaryRef {
	result, callErr := TrySCNetworkConnectionCopyUserOptions(connection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkConnectionCopyUserPreferencesSymbol uintptr
var _sCNetworkConnectionCopyUserPreferencesErr error

// TrySCNetworkConnectionCopyUserPreferences is like [SCNetworkConnectionCopyUserPreferences] but returns an error
// instead of panicking if SCNetworkConnectionCopyUserPreferences is unavailable at run time.
func TrySCNetworkConnectionCopyUserPreferences(selectionOptions corefoundation.CFDictionaryRef, serviceID *corefoundation.CFStringRef, userOptions *corefoundation.CFDictionaryRef) (bool, error) {
	if _sCNetworkConnectionCopyUserPreferencesSymbol == 0 {
		return false, symbolCallError("SCNetworkConnectionCopyUserPreferences", "10.3", _sCNetworkConnectionCopyUserPreferencesErr)
	}
	_r1 := appleffi.Call3(_sCNetworkConnectionCopyUserPreferencesSymbol, uintptr(selectionOptions), uintptr(unsafe.Pointer(serviceID)), uintptr(unsafe.Pointer(userOptions)))
	return byte(_r1) != 0, nil
}

// SCNetworkConnectionCopyUserPreferences provides the default service ID and a dictionary of user options for the specified connection.
//
// It panics if SCNetworkConnectionCopyUserPreferences is unavailable at run time;
// use [TrySCNetworkConnectionCopyUserPreferences] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkConnectionCopyUserPreferences(_:_:_:)
func SCNetworkConnectionCopyUserPreferences(selectionOptions corefoundation.CFDictionaryRef, serviceID *corefoundation.CFStringRef, userOptions *corefoundation.CFDictionaryRef) bool {
	result, callErr := TrySCNetworkConnectionCopyUserPreferences(selectionOptions, serviceID, userOptions)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkConnectionCreateWithServiceID func(allocator corefoundation.CFAllocatorRef, serviceID corefoundation.CFStringRef, callout SCNetworkConnectionCallBack, context *SCNetworkConnectionContext) SCNetworkConnectionRef
var _sCNetworkConnectionCreateWithServiceIDErr error

// TrySCNetworkConnectionCreateWithServiceID is like [SCNetworkConnectionCreateWithServiceID] but returns an error
// instead of panicking if SCNetworkConnectionCreateWithServiceID is unavailable at run time.
func TrySCNetworkConnectionCreateWithServiceID(allocator corefoundation.CFAllocatorRef, serviceID corefoundation.CFStringRef, callout SCNetworkConnectionCallBack, context *SCNetworkConnectionContext) (SCNetworkConnectionRef, error) {
	if _sCNetworkConnectionCreateWithServiceID == nil {
		return *new(SCNetworkConnectionRef), symbolCallError("SCNetworkConnectionCreateWithServiceID", "10.3", _sCNetworkConnectionCreateWithServiceIDErr)
	}
	return _sCNetworkConnectionCreateWithServiceID(allocator, serviceID, callout, context), nil
}

// SCNetworkConnectionCreateWithServiceID creates a new connection reference to use for getting the status or for connecting or disconnecting the associated service.
//
// It panics if SCNetworkConnectionCreateWithServiceID is unavailable at run time;
// use [TrySCNetworkConnectionCreateWithServiceID] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkConnectionCreateWithServiceID(_:_:_:_:)
func SCNetworkConnectionCreateWithServiceID(allocator corefoundation.CFAllocatorRef, serviceID corefoundation.CFStringRef, callout SCNetworkConnectionCallBack, context *SCNetworkConnectionContext) SCNetworkConnectionRef {
	result, callErr := TrySCNetworkConnectionCreateWithServiceID(allocator, serviceID, callout, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkConnectionGetStatusSymbol uintptr
var _sCNetworkConnectionGetStatusErr error

// TrySCNetworkConnectionGetStatus is like [SCNetworkConnectionGetStatus] but returns an error
// instead of panicking if SCNetworkConnectionGetStatus is unavailable at run time.
func TrySCNetworkConnectionGetStatus(connection SCNetworkConnectionRef) (SCNetworkConnectionStatus, error) {
	if _sCNetworkConnectionGetStatusSymbol == 0 {
		return *new(SCNetworkConnectionStatus), symbolCallError("SCNetworkConnectionGetStatus", "10.3", _sCNetworkConnectionGetStatusErr)
	}
	_r1 := appleffi.Call1(_sCNetworkConnectionGetStatusSymbol, uintptr(connection))
	return SCNetworkConnectionStatus(_r1), nil
}

// SCNetworkConnectionGetStatus returns the status of the specified network connection.
//
// It panics if SCNetworkConnectionGetStatus is unavailable at run time;
// use [TrySCNetworkConnectionGetStatus] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkConnectionGetStatus(_:)
func SCNetworkConnectionGetStatus(connection SCNetworkConnectionRef) SCNetworkConnectionStatus {
	result, callErr := TrySCNetworkConnectionGetStatus(connection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkConnectionGetTypeIDSymbol uintptr
var _sCNetworkConnectionGetTypeIDErr error

// TrySCNetworkConnectionGetTypeID is like [SCNetworkConnectionGetTypeID] but returns an error
// instead of panicking if SCNetworkConnectionGetTypeID is unavailable at run time.
func TrySCNetworkConnectionGetTypeID() (uint, error) {
	if _sCNetworkConnectionGetTypeIDSymbol == 0 {
		return 0, symbolCallError("SCNetworkConnectionGetTypeID", "10.3", _sCNetworkConnectionGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_sCNetworkConnectionGetTypeIDSymbol)
	return uint(_r1), nil
}

// SCNetworkConnectionGetTypeID returns the type identifier of all [SCNetworkConnection] instances.
//
// It panics if SCNetworkConnectionGetTypeID is unavailable at run time;
// use [TrySCNetworkConnectionGetTypeID] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkConnectionGetTypeID()
func SCNetworkConnectionGetTypeID() uint {
	result, callErr := TrySCNetworkConnectionGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkConnectionScheduleWithRunLoopSymbol uintptr
var _sCNetworkConnectionScheduleWithRunLoopErr error

// TrySCNetworkConnectionScheduleWithRunLoop is like [SCNetworkConnectionScheduleWithRunLoop] but returns an error
// instead of panicking if SCNetworkConnectionScheduleWithRunLoop is unavailable at run time.
func TrySCNetworkConnectionScheduleWithRunLoop(connection SCNetworkConnectionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) (bool, error) {
	if _sCNetworkConnectionScheduleWithRunLoopSymbol == 0 {
		return false, symbolCallError("SCNetworkConnectionScheduleWithRunLoop", "10.3", _sCNetworkConnectionScheduleWithRunLoopErr)
	}
	_r1 := appleffi.Call3(_sCNetworkConnectionScheduleWithRunLoopSymbol, uintptr(connection), uintptr(runLoop), uintptr(runLoopMode))
	return byte(_r1) != 0, nil
}

// SCNetworkConnectionScheduleWithRunLoop schedules the specified connection with the specified run loop.
//
// It panics if SCNetworkConnectionScheduleWithRunLoop is unavailable at run time;
// use [TrySCNetworkConnectionScheduleWithRunLoop] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkConnectionScheduleWithRunLoop(_:_:_:)
func SCNetworkConnectionScheduleWithRunLoop(connection SCNetworkConnectionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) bool {
	result, callErr := TrySCNetworkConnectionScheduleWithRunLoop(connection, runLoop, runLoopMode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkConnectionSetDispatchQueue func(connection SCNetworkConnectionRef, queue uintptr) bool
var _sCNetworkConnectionSetDispatchQueueErr error

// TrySCNetworkConnectionSetDispatchQueue is like [SCNetworkConnectionSetDispatchQueue] but returns an error
// instead of panicking if SCNetworkConnectionSetDispatchQueue is unavailable at run time.
func TrySCNetworkConnectionSetDispatchQueue(connection SCNetworkConnectionRef, queue dispatch.Queue) (bool, error) {
	if _sCNetworkConnectionSetDispatchQueue == nil {
		return false, symbolCallError("SCNetworkConnectionSetDispatchQueue", "10.6", _sCNetworkConnectionSetDispatchQueueErr)
	}
	return _sCNetworkConnectionSetDispatchQueue(connection, uintptr(queue.Handle())), nil
}

// SCNetworkConnectionSetDispatchQueue specifies a dispatch queue to use for the connection’s callback function and enables notifications.
//
// It panics if SCNetworkConnectionSetDispatchQueue is unavailable at run time;
// use [TrySCNetworkConnectionSetDispatchQueue] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkConnectionSetDispatchQueue(_:_:)
func SCNetworkConnectionSetDispatchQueue(connection SCNetworkConnectionRef, queue dispatch.Queue) bool {
	result, callErr := TrySCNetworkConnectionSetDispatchQueue(connection, queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkConnectionStartSymbol uintptr
var _sCNetworkConnectionStartErr error

// TrySCNetworkConnectionStart is like [SCNetworkConnectionStart] but returns an error
// instead of panicking if SCNetworkConnectionStart is unavailable at run time.
func TrySCNetworkConnectionStart(connection SCNetworkConnectionRef, userOptions corefoundation.CFDictionaryRef, linger bool) (bool, error) {
	if _sCNetworkConnectionStartSymbol == 0 {
		return false, symbolCallError("SCNetworkConnectionStart", "10.3", _sCNetworkConnectionStartErr)
	}
	_r1 := appleffi.Call3(_sCNetworkConnectionStartSymbol, uintptr(connection), uintptr(userOptions), ffiBoolToUintptr(linger))
	return byte(_r1) != 0, nil
}

// SCNetworkConnectionStart starts the connection process for the specified network connection.
//
// It panics if SCNetworkConnectionStart is unavailable at run time;
// use [TrySCNetworkConnectionStart] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkConnectionStart(_:_:_:)
func SCNetworkConnectionStart(connection SCNetworkConnectionRef, userOptions corefoundation.CFDictionaryRef, linger bool) bool {
	result, callErr := TrySCNetworkConnectionStart(connection, userOptions, linger)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkConnectionStopSymbol uintptr
var _sCNetworkConnectionStopErr error

// TrySCNetworkConnectionStop is like [SCNetworkConnectionStop] but returns an error
// instead of panicking if SCNetworkConnectionStop is unavailable at run time.
func TrySCNetworkConnectionStop(connection SCNetworkConnectionRef, forceDisconnect bool) (bool, error) {
	if _sCNetworkConnectionStopSymbol == 0 {
		return false, symbolCallError("SCNetworkConnectionStop", "10.3", _sCNetworkConnectionStopErr)
	}
	_r1 := appleffi.Call2(_sCNetworkConnectionStopSymbol, uintptr(connection), ffiBoolToUintptr(forceDisconnect))
	return byte(_r1) != 0, nil
}

// SCNetworkConnectionStop stops the connection process for the specified network connection.
//
// It panics if SCNetworkConnectionStop is unavailable at run time;
// use [TrySCNetworkConnectionStop] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkConnectionStop(_:_:)
func SCNetworkConnectionStop(connection SCNetworkConnectionRef, forceDisconnect bool) bool {
	result, callErr := TrySCNetworkConnectionStop(connection, forceDisconnect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkConnectionUnscheduleFromRunLoopSymbol uintptr
var _sCNetworkConnectionUnscheduleFromRunLoopErr error

// TrySCNetworkConnectionUnscheduleFromRunLoop is like [SCNetworkConnectionUnscheduleFromRunLoop] but returns an error
// instead of panicking if SCNetworkConnectionUnscheduleFromRunLoop is unavailable at run time.
func TrySCNetworkConnectionUnscheduleFromRunLoop(connection SCNetworkConnectionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) (bool, error) {
	if _sCNetworkConnectionUnscheduleFromRunLoopSymbol == 0 {
		return false, symbolCallError("SCNetworkConnectionUnscheduleFromRunLoop", "10.3", _sCNetworkConnectionUnscheduleFromRunLoopErr)
	}
	_r1 := appleffi.Call3(_sCNetworkConnectionUnscheduleFromRunLoopSymbol, uintptr(connection), uintptr(runLoop), uintptr(runLoopMode))
	return byte(_r1) != 0, nil
}

// SCNetworkConnectionUnscheduleFromRunLoop unschedules the specified connection from the specified run loop.
//
// It panics if SCNetworkConnectionUnscheduleFromRunLoop is unavailable at run time;
// use [TrySCNetworkConnectionUnscheduleFromRunLoop] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkConnectionUnscheduleFromRunLoop(_:_:_:)
func SCNetworkConnectionUnscheduleFromRunLoop(connection SCNetworkConnectionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) bool {
	result, callErr := TrySCNetworkConnectionUnscheduleFromRunLoop(connection, runLoop, runLoopMode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceCopyAllSymbol uintptr
var _sCNetworkInterfaceCopyAllErr error

// TrySCNetworkInterfaceCopyAll is like [SCNetworkInterfaceCopyAll] but returns an error
// instead of panicking if SCNetworkInterfaceCopyAll is unavailable at run time.
func TrySCNetworkInterfaceCopyAll() (corefoundation.CFArrayRef, error) {
	if _sCNetworkInterfaceCopyAllSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCNetworkInterfaceCopyAll", "10.4", _sCNetworkInterfaceCopyAllErr)
	}
	_r1 := appleffi.Call0(_sCNetworkInterfaceCopyAllSymbol)
	return corefoundation.CFArrayRef(_r1), nil
}

// SCNetworkInterfaceCopyAll returns all network-capable interfaces on the system.
//
// It panics if SCNetworkInterfaceCopyAll is unavailable at run time;
// use [TrySCNetworkInterfaceCopyAll] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceCopyAll()
func SCNetworkInterfaceCopyAll() corefoundation.CFArrayRef {
	result, callErr := TrySCNetworkInterfaceCopyAll()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceCopyMTUSymbol uintptr
var _sCNetworkInterfaceCopyMTUErr error

// TrySCNetworkInterfaceCopyMTU is like [SCNetworkInterfaceCopyMTU] but returns an error
// instead of panicking if SCNetworkInterfaceCopyMTU is unavailable at run time.
func TrySCNetworkInterfaceCopyMTU(interface_ SCNetworkInterfaceRef, mtu_cur *int32, mtu_min *int32, mtu_max *int32) (bool, error) {
	if _sCNetworkInterfaceCopyMTUSymbol == 0 {
		return false, symbolCallError("SCNetworkInterfaceCopyMTU", "10.5", _sCNetworkInterfaceCopyMTUErr)
	}
	_r1 := appleffi.Call4(_sCNetworkInterfaceCopyMTUSymbol, uintptr(interface_), uintptr(unsafe.Pointer(mtu_cur)), uintptr(unsafe.Pointer(mtu_min)), uintptr(unsafe.Pointer(mtu_max)))
	return byte(_r1) != 0, nil
}

// SCNetworkInterfaceCopyMTU returns the current MTU setting and the range of allowable values for the specified network interface.
//
// It panics if SCNetworkInterfaceCopyMTU is unavailable at run time;
// use [TrySCNetworkInterfaceCopyMTU] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceCopyMTU(_:_:_:_:)
func SCNetworkInterfaceCopyMTU(interface_ SCNetworkInterfaceRef, mtu_cur *int32, mtu_min *int32, mtu_max *int32) bool {
	result, callErr := TrySCNetworkInterfaceCopyMTU(interface_, mtu_cur, mtu_min, mtu_max)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceCopyMediaOptionsSymbol uintptr
var _sCNetworkInterfaceCopyMediaOptionsErr error

// TrySCNetworkInterfaceCopyMediaOptions is like [SCNetworkInterfaceCopyMediaOptions] but returns an error
// instead of panicking if SCNetworkInterfaceCopyMediaOptions is unavailable at run time.
func TrySCNetworkInterfaceCopyMediaOptions(interface_ SCNetworkInterfaceRef, current *corefoundation.CFDictionaryRef, active *corefoundation.CFDictionaryRef, available *corefoundation.CFArrayRef, filter bool) (bool, error) {
	if _sCNetworkInterfaceCopyMediaOptionsSymbol == 0 {
		return false, symbolCallError("SCNetworkInterfaceCopyMediaOptions", "10.5", _sCNetworkInterfaceCopyMediaOptionsErr)
	}
	_r1 := appleffi.Call5(_sCNetworkInterfaceCopyMediaOptionsSymbol, uintptr(interface_), uintptr(unsafe.Pointer(current)), uintptr(unsafe.Pointer(active)), uintptr(unsafe.Pointer(available)), ffiBoolToUintptr(filter))
	return byte(_r1) != 0, nil
}

// SCNetworkInterfaceCopyMediaOptions returns information media options for the specified network interface.
//
// It panics if SCNetworkInterfaceCopyMediaOptions is unavailable at run time;
// use [TrySCNetworkInterfaceCopyMediaOptions] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceCopyMediaOptions(_:_:_:_:_:)
func SCNetworkInterfaceCopyMediaOptions(interface_ SCNetworkInterfaceRef, current *corefoundation.CFDictionaryRef, active *corefoundation.CFDictionaryRef, available *corefoundation.CFArrayRef, filter bool) bool {
	result, callErr := TrySCNetworkInterfaceCopyMediaOptions(interface_, current, active, available, filter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceCopyMediaSubTypeOptionsSymbol uintptr
var _sCNetworkInterfaceCopyMediaSubTypeOptionsErr error

// TrySCNetworkInterfaceCopyMediaSubTypeOptions is like [SCNetworkInterfaceCopyMediaSubTypeOptions] but returns an error
// instead of panicking if SCNetworkInterfaceCopyMediaSubTypeOptions is unavailable at run time.
func TrySCNetworkInterfaceCopyMediaSubTypeOptions(available corefoundation.CFArrayRef, subType corefoundation.CFStringRef) (corefoundation.CFArrayRef, error) {
	if _sCNetworkInterfaceCopyMediaSubTypeOptionsSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCNetworkInterfaceCopyMediaSubTypeOptions", "10.5", _sCNetworkInterfaceCopyMediaSubTypeOptionsErr)
	}
	_r1 := appleffi.Call2(_sCNetworkInterfaceCopyMediaSubTypeOptionsSymbol, uintptr(available), uintptr(subType))
	return corefoundation.CFArrayRef(_r1), nil
}

// SCNetworkInterfaceCopyMediaSubTypeOptions returns a list of available media options for the specified interface configuration options and subtype.
//
// It panics if SCNetworkInterfaceCopyMediaSubTypeOptions is unavailable at run time;
// use [TrySCNetworkInterfaceCopyMediaSubTypeOptions] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceCopyMediaSubTypeOptions(_:_:)
func SCNetworkInterfaceCopyMediaSubTypeOptions(available corefoundation.CFArrayRef, subType corefoundation.CFStringRef) corefoundation.CFArrayRef {
	result, callErr := TrySCNetworkInterfaceCopyMediaSubTypeOptions(available, subType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceCopyMediaSubTypesSymbol uintptr
var _sCNetworkInterfaceCopyMediaSubTypesErr error

// TrySCNetworkInterfaceCopyMediaSubTypes is like [SCNetworkInterfaceCopyMediaSubTypes] but returns an error
// instead of panicking if SCNetworkInterfaceCopyMediaSubTypes is unavailable at run time.
func TrySCNetworkInterfaceCopyMediaSubTypes(available corefoundation.CFArrayRef) (corefoundation.CFArrayRef, error) {
	if _sCNetworkInterfaceCopyMediaSubTypesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCNetworkInterfaceCopyMediaSubTypes", "10.5", _sCNetworkInterfaceCopyMediaSubTypesErr)
	}
	_r1 := appleffi.Call1(_sCNetworkInterfaceCopyMediaSubTypesSymbol, uintptr(available))
	return corefoundation.CFArrayRef(_r1), nil
}

// SCNetworkInterfaceCopyMediaSubTypes returns a list of available media subtypes for the specified interface configuration options.
//
// It panics if SCNetworkInterfaceCopyMediaSubTypes is unavailable at run time;
// use [TrySCNetworkInterfaceCopyMediaSubTypes] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceCopyMediaSubTypes(_:)
func SCNetworkInterfaceCopyMediaSubTypes(available corefoundation.CFArrayRef) corefoundation.CFArrayRef {
	result, callErr := TrySCNetworkInterfaceCopyMediaSubTypes(available)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceCreateWithInterfaceSymbol uintptr
var _sCNetworkInterfaceCreateWithInterfaceErr error

// TrySCNetworkInterfaceCreateWithInterface is like [SCNetworkInterfaceCreateWithInterface] but returns an error
// instead of panicking if SCNetworkInterfaceCreateWithInterface is unavailable at run time.
func TrySCNetworkInterfaceCreateWithInterface(interface_ SCNetworkInterfaceRef, interfaceType corefoundation.CFStringRef) (SCNetworkInterfaceRef, error) {
	if _sCNetworkInterfaceCreateWithInterfaceSymbol == 0 {
		return *new(SCNetworkInterfaceRef), symbolCallError("SCNetworkInterfaceCreateWithInterface", "10.4", _sCNetworkInterfaceCreateWithInterfaceErr)
	}
	_r1 := appleffi.Call2(_sCNetworkInterfaceCreateWithInterfaceSymbol, uintptr(interface_), uintptr(interfaceType))
	return SCNetworkInterfaceRef(_r1), nil
}

// SCNetworkInterfaceCreateWithInterface creates a new network interface layered on top of the specified interface.
//
// It panics if SCNetworkInterfaceCreateWithInterface is unavailable at run time;
// use [TrySCNetworkInterfaceCreateWithInterface] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceCreateWithInterface(_:_:)
func SCNetworkInterfaceCreateWithInterface(interface_ SCNetworkInterfaceRef, interfaceType corefoundation.CFStringRef) SCNetworkInterfaceRef {
	result, callErr := TrySCNetworkInterfaceCreateWithInterface(interface_, interfaceType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceForceConfigurationRefreshSymbol uintptr
var _sCNetworkInterfaceForceConfigurationRefreshErr error

// TrySCNetworkInterfaceForceConfigurationRefresh is like [SCNetworkInterfaceForceConfigurationRefresh] but returns an error
// instead of panicking if SCNetworkInterfaceForceConfigurationRefresh is unavailable at run time.
func TrySCNetworkInterfaceForceConfigurationRefresh(interface_ SCNetworkInterfaceRef) (bool, error) {
	if _sCNetworkInterfaceForceConfigurationRefreshSymbol == 0 {
		return false, symbolCallError("SCNetworkInterfaceForceConfigurationRefresh", "10.5", _sCNetworkInterfaceForceConfigurationRefreshErr)
	}
	_r1 := appleffi.Call1(_sCNetworkInterfaceForceConfigurationRefreshSymbol, uintptr(interface_))
	return byte(_r1) != 0, nil
}

// SCNetworkInterfaceForceConfigurationRefresh sends a notification to interested network configuration agents to immediately retry their configuration.
//
// It panics if SCNetworkInterfaceForceConfigurationRefresh is unavailable at run time;
// use [TrySCNetworkInterfaceForceConfigurationRefresh] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceForceConfigurationRefresh(_:)
func SCNetworkInterfaceForceConfigurationRefresh(interface_ SCNetworkInterfaceRef) bool {
	result, callErr := TrySCNetworkInterfaceForceConfigurationRefresh(interface_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceGetBSDNameSymbol uintptr
var _sCNetworkInterfaceGetBSDNameErr error

// TrySCNetworkInterfaceGetBSDName is like [SCNetworkInterfaceGetBSDName] but returns an error
// instead of panicking if SCNetworkInterfaceGetBSDName is unavailable at run time.
func TrySCNetworkInterfaceGetBSDName(interface_ SCNetworkInterfaceRef) (corefoundation.CFStringRef, error) {
	if _sCNetworkInterfaceGetBSDNameSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCNetworkInterfaceGetBSDName", "10.4", _sCNetworkInterfaceGetBSDNameErr)
	}
	_r1 := appleffi.Call1(_sCNetworkInterfaceGetBSDNameSymbol, uintptr(interface_))
	return corefoundation.CFStringRef(_r1), nil
}

// SCNetworkInterfaceGetBSDName returns the BSD interface or device name for the specified interface.
//
// It panics if SCNetworkInterfaceGetBSDName is unavailable at run time;
// use [TrySCNetworkInterfaceGetBSDName] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceGetBSDName(_:)
func SCNetworkInterfaceGetBSDName(interface_ SCNetworkInterfaceRef) corefoundation.CFStringRef {
	result, callErr := TrySCNetworkInterfaceGetBSDName(interface_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceGetConfigurationSymbol uintptr
var _sCNetworkInterfaceGetConfigurationErr error

// TrySCNetworkInterfaceGetConfiguration is like [SCNetworkInterfaceGetConfiguration] but returns an error
// instead of panicking if SCNetworkInterfaceGetConfiguration is unavailable at run time.
func TrySCNetworkInterfaceGetConfiguration(interface_ SCNetworkInterfaceRef) (corefoundation.CFDictionaryRef, error) {
	if _sCNetworkInterfaceGetConfigurationSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("SCNetworkInterfaceGetConfiguration", "10.4", _sCNetworkInterfaceGetConfigurationErr)
	}
	_r1 := appleffi.Call1(_sCNetworkInterfaceGetConfigurationSymbol, uintptr(interface_))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// SCNetworkInterfaceGetConfiguration returns the configuration settings associated with the specified interface.
//
// It panics if SCNetworkInterfaceGetConfiguration is unavailable at run time;
// use [TrySCNetworkInterfaceGetConfiguration] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceGetConfiguration(_:)
func SCNetworkInterfaceGetConfiguration(interface_ SCNetworkInterfaceRef) corefoundation.CFDictionaryRef {
	result, callErr := TrySCNetworkInterfaceGetConfiguration(interface_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceGetExtendedConfigurationSymbol uintptr
var _sCNetworkInterfaceGetExtendedConfigurationErr error

// TrySCNetworkInterfaceGetExtendedConfiguration is like [SCNetworkInterfaceGetExtendedConfiguration] but returns an error
// instead of panicking if SCNetworkInterfaceGetExtendedConfiguration is unavailable at run time.
func TrySCNetworkInterfaceGetExtendedConfiguration(interface_ SCNetworkInterfaceRef, extendedType corefoundation.CFStringRef) (corefoundation.CFDictionaryRef, error) {
	if _sCNetworkInterfaceGetExtendedConfigurationSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("SCNetworkInterfaceGetExtendedConfiguration", "10.5", _sCNetworkInterfaceGetExtendedConfigurationErr)
	}
	_r1 := appleffi.Call2(_sCNetworkInterfaceGetExtendedConfigurationSymbol, uintptr(interface_), uintptr(extendedType))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// SCNetworkInterfaceGetExtendedConfiguration returns the extended configuration settings associated with the specified interface.
//
// It panics if SCNetworkInterfaceGetExtendedConfiguration is unavailable at run time;
// use [TrySCNetworkInterfaceGetExtendedConfiguration] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceGetExtendedConfiguration(_:_:)
func SCNetworkInterfaceGetExtendedConfiguration(interface_ SCNetworkInterfaceRef, extendedType corefoundation.CFStringRef) corefoundation.CFDictionaryRef {
	result, callErr := TrySCNetworkInterfaceGetExtendedConfiguration(interface_, extendedType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceGetHardwareAddressStringSymbol uintptr
var _sCNetworkInterfaceGetHardwareAddressStringErr error

// TrySCNetworkInterfaceGetHardwareAddressString is like [SCNetworkInterfaceGetHardwareAddressString] but returns an error
// instead of panicking if SCNetworkInterfaceGetHardwareAddressString is unavailable at run time.
func TrySCNetworkInterfaceGetHardwareAddressString(interface_ SCNetworkInterfaceRef) (corefoundation.CFStringRef, error) {
	if _sCNetworkInterfaceGetHardwareAddressStringSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCNetworkInterfaceGetHardwareAddressString", "10.4", _sCNetworkInterfaceGetHardwareAddressStringErr)
	}
	_r1 := appleffi.Call1(_sCNetworkInterfaceGetHardwareAddressStringSymbol, uintptr(interface_))
	return corefoundation.CFStringRef(_r1), nil
}

// SCNetworkInterfaceGetHardwareAddressString returns a displayable link layer address for the specified interface.
//
// It panics if SCNetworkInterfaceGetHardwareAddressString is unavailable at run time;
// use [TrySCNetworkInterfaceGetHardwareAddressString] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceGetHardwareAddressString(_:)
func SCNetworkInterfaceGetHardwareAddressString(interface_ SCNetworkInterfaceRef) corefoundation.CFStringRef {
	result, callErr := TrySCNetworkInterfaceGetHardwareAddressString(interface_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceGetInterfaceSymbol uintptr
var _sCNetworkInterfaceGetInterfaceErr error

// TrySCNetworkInterfaceGetInterface is like [SCNetworkInterfaceGetInterface] but returns an error
// instead of panicking if SCNetworkInterfaceGetInterface is unavailable at run time.
func TrySCNetworkInterfaceGetInterface(interface_ SCNetworkInterfaceRef) (SCNetworkInterfaceRef, error) {
	if _sCNetworkInterfaceGetInterfaceSymbol == 0 {
		return *new(SCNetworkInterfaceRef), symbolCallError("SCNetworkInterfaceGetInterface", "10.4", _sCNetworkInterfaceGetInterfaceErr)
	}
	_r1 := appleffi.Call1(_sCNetworkInterfaceGetInterfaceSymbol, uintptr(interface_))
	return SCNetworkInterfaceRef(_r1), nil
}

// SCNetworkInterfaceGetInterface returns the underlying interface, for layered network interfaces.
//
// It panics if SCNetworkInterfaceGetInterface is unavailable at run time;
// use [TrySCNetworkInterfaceGetInterface] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceGetInterface(_:)
func SCNetworkInterfaceGetInterface(interface_ SCNetworkInterfaceRef) SCNetworkInterfaceRef {
	result, callErr := TrySCNetworkInterfaceGetInterface(interface_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceGetInterfaceTypeSymbol uintptr
var _sCNetworkInterfaceGetInterfaceTypeErr error

// TrySCNetworkInterfaceGetInterfaceType is like [SCNetworkInterfaceGetInterfaceType] but returns an error
// instead of panicking if SCNetworkInterfaceGetInterfaceType is unavailable at run time.
func TrySCNetworkInterfaceGetInterfaceType(interface_ SCNetworkInterfaceRef) (corefoundation.CFStringRef, error) {
	if _sCNetworkInterfaceGetInterfaceTypeSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCNetworkInterfaceGetInterfaceType", "10.4", _sCNetworkInterfaceGetInterfaceTypeErr)
	}
	_r1 := appleffi.Call1(_sCNetworkInterfaceGetInterfaceTypeSymbol, uintptr(interface_))
	return corefoundation.CFStringRef(_r1), nil
}

// SCNetworkInterfaceGetInterfaceType returns the network interface type of the specified interface.
//
// It panics if SCNetworkInterfaceGetInterfaceType is unavailable at run time;
// use [TrySCNetworkInterfaceGetInterfaceType] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceGetInterfaceType(_:)
func SCNetworkInterfaceGetInterfaceType(interface_ SCNetworkInterfaceRef) corefoundation.CFStringRef {
	result, callErr := TrySCNetworkInterfaceGetInterfaceType(interface_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceGetLocalizedDisplayNameSymbol uintptr
var _sCNetworkInterfaceGetLocalizedDisplayNameErr error

// TrySCNetworkInterfaceGetLocalizedDisplayName is like [SCNetworkInterfaceGetLocalizedDisplayName] but returns an error
// instead of panicking if SCNetworkInterfaceGetLocalizedDisplayName is unavailable at run time.
func TrySCNetworkInterfaceGetLocalizedDisplayName(interface_ SCNetworkInterfaceRef) (corefoundation.CFStringRef, error) {
	if _sCNetworkInterfaceGetLocalizedDisplayNameSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCNetworkInterfaceGetLocalizedDisplayName", "10.4", _sCNetworkInterfaceGetLocalizedDisplayNameErr)
	}
	_r1 := appleffi.Call1(_sCNetworkInterfaceGetLocalizedDisplayNameSymbol, uintptr(interface_))
	return corefoundation.CFStringRef(_r1), nil
}

// SCNetworkInterfaceGetLocalizedDisplayName returns the localized display name, such as “Ethernet” or “FireWire”, for the specified interface.
//
// It panics if SCNetworkInterfaceGetLocalizedDisplayName is unavailable at run time;
// use [TrySCNetworkInterfaceGetLocalizedDisplayName] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceGetLocalizedDisplayName(_:)
func SCNetworkInterfaceGetLocalizedDisplayName(interface_ SCNetworkInterfaceRef) corefoundation.CFStringRef {
	result, callErr := TrySCNetworkInterfaceGetLocalizedDisplayName(interface_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceGetSupportedInterfaceTypesSymbol uintptr
var _sCNetworkInterfaceGetSupportedInterfaceTypesErr error

// TrySCNetworkInterfaceGetSupportedInterfaceTypes is like [SCNetworkInterfaceGetSupportedInterfaceTypes] but returns an error
// instead of panicking if SCNetworkInterfaceGetSupportedInterfaceTypes is unavailable at run time.
func TrySCNetworkInterfaceGetSupportedInterfaceTypes(interface_ SCNetworkInterfaceRef) (corefoundation.CFArrayRef, error) {
	if _sCNetworkInterfaceGetSupportedInterfaceTypesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCNetworkInterfaceGetSupportedInterfaceTypes", "10.4", _sCNetworkInterfaceGetSupportedInterfaceTypesErr)
	}
	_r1 := appleffi.Call1(_sCNetworkInterfaceGetSupportedInterfaceTypesSymbol, uintptr(interface_))
	return corefoundation.CFArrayRef(_r1), nil
}

// SCNetworkInterfaceGetSupportedInterfaceTypes identifies all of the network interface types, such as PPP, that can be layered on top of the specified interface.
//
// It panics if SCNetworkInterfaceGetSupportedInterfaceTypes is unavailable at run time;
// use [TrySCNetworkInterfaceGetSupportedInterfaceTypes] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceGetSupportedInterfaceTypes(_:)
func SCNetworkInterfaceGetSupportedInterfaceTypes(interface_ SCNetworkInterfaceRef) corefoundation.CFArrayRef {
	result, callErr := TrySCNetworkInterfaceGetSupportedInterfaceTypes(interface_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceGetSupportedProtocolTypesSymbol uintptr
var _sCNetworkInterfaceGetSupportedProtocolTypesErr error

// TrySCNetworkInterfaceGetSupportedProtocolTypes is like [SCNetworkInterfaceGetSupportedProtocolTypes] but returns an error
// instead of panicking if SCNetworkInterfaceGetSupportedProtocolTypes is unavailable at run time.
func TrySCNetworkInterfaceGetSupportedProtocolTypes(interface_ SCNetworkInterfaceRef) (corefoundation.CFArrayRef, error) {
	if _sCNetworkInterfaceGetSupportedProtocolTypesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCNetworkInterfaceGetSupportedProtocolTypes", "10.4", _sCNetworkInterfaceGetSupportedProtocolTypesErr)
	}
	_r1 := appleffi.Call1(_sCNetworkInterfaceGetSupportedProtocolTypesSymbol, uintptr(interface_))
	return corefoundation.CFArrayRef(_r1), nil
}

// SCNetworkInterfaceGetSupportedProtocolTypes identifies all of the network protocol types, such as IPv4 and IPv6, that can be layered on top of the specified interface.
//
// It panics if SCNetworkInterfaceGetSupportedProtocolTypes is unavailable at run time;
// use [TrySCNetworkInterfaceGetSupportedProtocolTypes] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceGetSupportedProtocolTypes(_:)
func SCNetworkInterfaceGetSupportedProtocolTypes(interface_ SCNetworkInterfaceRef) corefoundation.CFArrayRef {
	result, callErr := TrySCNetworkInterfaceGetSupportedProtocolTypes(interface_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceGetTypeIDSymbol uintptr
var _sCNetworkInterfaceGetTypeIDErr error

// TrySCNetworkInterfaceGetTypeID is like [SCNetworkInterfaceGetTypeID] but returns an error
// instead of panicking if SCNetworkInterfaceGetTypeID is unavailable at run time.
func TrySCNetworkInterfaceGetTypeID() (uint, error) {
	if _sCNetworkInterfaceGetTypeIDSymbol == 0 {
		return 0, symbolCallError("SCNetworkInterfaceGetTypeID", "10.4", _sCNetworkInterfaceGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_sCNetworkInterfaceGetTypeIDSymbol)
	return uint(_r1), nil
}

// SCNetworkInterfaceGetTypeID returns the type identifier of all [SCNetworkInterface] instances.
//
// It panics if SCNetworkInterfaceGetTypeID is unavailable at run time;
// use [TrySCNetworkInterfaceGetTypeID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceGetTypeID()
func SCNetworkInterfaceGetTypeID() uint {
	result, callErr := TrySCNetworkInterfaceGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceRefreshConfigurationSymbol uintptr
var _sCNetworkInterfaceRefreshConfigurationErr error

// TrySCNetworkInterfaceRefreshConfiguration is like [SCNetworkInterfaceRefreshConfiguration] but returns an error
// instead of panicking if SCNetworkInterfaceRefreshConfiguration is unavailable at run time.
func TrySCNetworkInterfaceRefreshConfiguration(ifName corefoundation.CFStringRef) (bool, error) {
	if _sCNetworkInterfaceRefreshConfigurationSymbol == 0 {
		return false, symbolCallError("SCNetworkInterfaceRefreshConfiguration", "10.1", _sCNetworkInterfaceRefreshConfigurationErr)
	}
	_r1 := appleffi.Call1(_sCNetworkInterfaceRefreshConfigurationSymbol, uintptr(ifName))
	return byte(_r1) != 0, nil
}

// SCNetworkInterfaceRefreshConfiguration sends a notification to interested configuration agents to have them immediately retry their configuration over a particular network interface.
//
// It panics if SCNetworkInterfaceRefreshConfiguration is unavailable at run time;
// use [TrySCNetworkInterfaceRefreshConfiguration] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.5. Use the [SCNetworkInterfaceForceConfigurationRefresh(_:)](<https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceForceConfigurationRefresh(_:)>) function instead.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceRefreshConfiguration
func SCNetworkInterfaceRefreshConfiguration(ifName corefoundation.CFStringRef) bool {
	result, callErr := TrySCNetworkInterfaceRefreshConfiguration(ifName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceSetConfigurationSymbol uintptr
var _sCNetworkInterfaceSetConfigurationErr error

// TrySCNetworkInterfaceSetConfiguration is like [SCNetworkInterfaceSetConfiguration] but returns an error
// instead of panicking if SCNetworkInterfaceSetConfiguration is unavailable at run time.
func TrySCNetworkInterfaceSetConfiguration(interface_ SCNetworkInterfaceRef, config corefoundation.CFDictionaryRef) (bool, error) {
	if _sCNetworkInterfaceSetConfigurationSymbol == 0 {
		return false, symbolCallError("SCNetworkInterfaceSetConfiguration", "10.4", _sCNetworkInterfaceSetConfigurationErr)
	}
	_r1 := appleffi.Call2(_sCNetworkInterfaceSetConfigurationSymbol, uintptr(interface_), uintptr(config))
	return byte(_r1) != 0, nil
}

// SCNetworkInterfaceSetConfiguration stores the configuration settings for the specified interface.
//
// It panics if SCNetworkInterfaceSetConfiguration is unavailable at run time;
// use [TrySCNetworkInterfaceSetConfiguration] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceSetConfiguration(_:_:)
func SCNetworkInterfaceSetConfiguration(interface_ SCNetworkInterfaceRef, config corefoundation.CFDictionaryRef) bool {
	result, callErr := TrySCNetworkInterfaceSetConfiguration(interface_, config)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceSetExtendedConfigurationSymbol uintptr
var _sCNetworkInterfaceSetExtendedConfigurationErr error

// TrySCNetworkInterfaceSetExtendedConfiguration is like [SCNetworkInterfaceSetExtendedConfiguration] but returns an error
// instead of panicking if SCNetworkInterfaceSetExtendedConfiguration is unavailable at run time.
func TrySCNetworkInterfaceSetExtendedConfiguration(interface_ SCNetworkInterfaceRef, extendedType corefoundation.CFStringRef, config corefoundation.CFDictionaryRef) (bool, error) {
	if _sCNetworkInterfaceSetExtendedConfigurationSymbol == 0 {
		return false, symbolCallError("SCNetworkInterfaceSetExtendedConfiguration", "10.5", _sCNetworkInterfaceSetExtendedConfigurationErr)
	}
	_r1 := appleffi.Call3(_sCNetworkInterfaceSetExtendedConfigurationSymbol, uintptr(interface_), uintptr(extendedType), uintptr(config))
	return byte(_r1) != 0, nil
}

// SCNetworkInterfaceSetExtendedConfiguration stores the extended configuration settings for the specified interface.
//
// It panics if SCNetworkInterfaceSetExtendedConfiguration is unavailable at run time;
// use [TrySCNetworkInterfaceSetExtendedConfiguration] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceSetExtendedConfiguration(_:_:_:)
func SCNetworkInterfaceSetExtendedConfiguration(interface_ SCNetworkInterfaceRef, extendedType corefoundation.CFStringRef, config corefoundation.CFDictionaryRef) bool {
	result, callErr := TrySCNetworkInterfaceSetExtendedConfiguration(interface_, extendedType, config)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceSetMTUSymbol uintptr
var _sCNetworkInterfaceSetMTUErr error

// TrySCNetworkInterfaceSetMTU is like [SCNetworkInterfaceSetMTU] but returns an error
// instead of panicking if SCNetworkInterfaceSetMTU is unavailable at run time.
func TrySCNetworkInterfaceSetMTU(interface_ SCNetworkInterfaceRef, mtu int32) (bool, error) {
	if _sCNetworkInterfaceSetMTUSymbol == 0 {
		return false, symbolCallError("SCNetworkInterfaceSetMTU", "10.5", _sCNetworkInterfaceSetMTUErr)
	}
	_r1 := appleffi.Call2(_sCNetworkInterfaceSetMTUSymbol, uintptr(interface_), uintptr(mtu))
	return byte(_r1) != 0, nil
}

// SCNetworkInterfaceSetMTU sets the requested MTU setting for the specified network interface.
//
// It panics if SCNetworkInterfaceSetMTU is unavailable at run time;
// use [TrySCNetworkInterfaceSetMTU] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceSetMTU(_:_:)
func SCNetworkInterfaceSetMTU(interface_ SCNetworkInterfaceRef, mtu int32) bool {
	result, callErr := TrySCNetworkInterfaceSetMTU(interface_, mtu)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkInterfaceSetMediaOptionsSymbol uintptr
var _sCNetworkInterfaceSetMediaOptionsErr error

// TrySCNetworkInterfaceSetMediaOptions is like [SCNetworkInterfaceSetMediaOptions] but returns an error
// instead of panicking if SCNetworkInterfaceSetMediaOptions is unavailable at run time.
func TrySCNetworkInterfaceSetMediaOptions(interface_ SCNetworkInterfaceRef, subtype corefoundation.CFStringRef, options corefoundation.CFArrayRef) (bool, error) {
	if _sCNetworkInterfaceSetMediaOptionsSymbol == 0 {
		return false, symbolCallError("SCNetworkInterfaceSetMediaOptions", "10.5", _sCNetworkInterfaceSetMediaOptionsErr)
	}
	_r1 := appleffi.Call3(_sCNetworkInterfaceSetMediaOptionsSymbol, uintptr(interface_), uintptr(subtype), uintptr(options))
	return byte(_r1) != 0, nil
}

// SCNetworkInterfaceSetMediaOptions sets the requested media subtype and options for the specified network interface.
//
// It panics if SCNetworkInterfaceSetMediaOptions is unavailable at run time;
// use [TrySCNetworkInterfaceSetMediaOptions] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkInterfaceSetMediaOptions(_:_:_:)
func SCNetworkInterfaceSetMediaOptions(interface_ SCNetworkInterfaceRef, subtype corefoundation.CFStringRef, options corefoundation.CFArrayRef) bool {
	result, callErr := TrySCNetworkInterfaceSetMediaOptions(interface_, subtype, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkProtocolGetConfigurationSymbol uintptr
var _sCNetworkProtocolGetConfigurationErr error

// TrySCNetworkProtocolGetConfiguration is like [SCNetworkProtocolGetConfiguration] but returns an error
// instead of panicking if SCNetworkProtocolGetConfiguration is unavailable at run time.
func TrySCNetworkProtocolGetConfiguration(protocol_ SCNetworkProtocolRef) (corefoundation.CFDictionaryRef, error) {
	if _sCNetworkProtocolGetConfigurationSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("SCNetworkProtocolGetConfiguration", "10.4", _sCNetworkProtocolGetConfigurationErr)
	}
	_r1 := appleffi.Call1(_sCNetworkProtocolGetConfigurationSymbol, uintptr(protocol_))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// SCNetworkProtocolGetConfiguration returns the configuration settings associated with the specified protocol.
//
// It panics if SCNetworkProtocolGetConfiguration is unavailable at run time;
// use [TrySCNetworkProtocolGetConfiguration] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkProtocolGetConfiguration(_:)
func SCNetworkProtocolGetConfiguration(protocol_ SCNetworkProtocolRef) corefoundation.CFDictionaryRef {
	result, callErr := TrySCNetworkProtocolGetConfiguration(protocol_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkProtocolGetEnabledSymbol uintptr
var _sCNetworkProtocolGetEnabledErr error

// TrySCNetworkProtocolGetEnabled is like [SCNetworkProtocolGetEnabled] but returns an error
// instead of panicking if SCNetworkProtocolGetEnabled is unavailable at run time.
func TrySCNetworkProtocolGetEnabled(protocol_ SCNetworkProtocolRef) (bool, error) {
	if _sCNetworkProtocolGetEnabledSymbol == 0 {
		return false, symbolCallError("SCNetworkProtocolGetEnabled", "10.4", _sCNetworkProtocolGetEnabledErr)
	}
	_r1 := appleffi.Call1(_sCNetworkProtocolGetEnabledSymbol, uintptr(protocol_))
	return byte(_r1) != 0, nil
}

// SCNetworkProtocolGetEnabled returns a Boolean value indicating whether the specified protocol is enabled.
//
// It panics if SCNetworkProtocolGetEnabled is unavailable at run time;
// use [TrySCNetworkProtocolGetEnabled] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkProtocolGetEnabled(_:)
func SCNetworkProtocolGetEnabled(protocol_ SCNetworkProtocolRef) bool {
	result, callErr := TrySCNetworkProtocolGetEnabled(protocol_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkProtocolGetProtocolTypeSymbol uintptr
var _sCNetworkProtocolGetProtocolTypeErr error

// TrySCNetworkProtocolGetProtocolType is like [SCNetworkProtocolGetProtocolType] but returns an error
// instead of panicking if SCNetworkProtocolGetProtocolType is unavailable at run time.
func TrySCNetworkProtocolGetProtocolType(protocol_ SCNetworkProtocolRef) (corefoundation.CFStringRef, error) {
	if _sCNetworkProtocolGetProtocolTypeSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCNetworkProtocolGetProtocolType", "10.4", _sCNetworkProtocolGetProtocolTypeErr)
	}
	_r1 := appleffi.Call1(_sCNetworkProtocolGetProtocolTypeSymbol, uintptr(protocol_))
	return corefoundation.CFStringRef(_r1), nil
}

// SCNetworkProtocolGetProtocolType returns the type of the specified network protocol.
//
// It panics if SCNetworkProtocolGetProtocolType is unavailable at run time;
// use [TrySCNetworkProtocolGetProtocolType] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkProtocolGetProtocolType(_:)
func SCNetworkProtocolGetProtocolType(protocol_ SCNetworkProtocolRef) corefoundation.CFStringRef {
	result, callErr := TrySCNetworkProtocolGetProtocolType(protocol_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkProtocolGetTypeIDSymbol uintptr
var _sCNetworkProtocolGetTypeIDErr error

// TrySCNetworkProtocolGetTypeID is like [SCNetworkProtocolGetTypeID] but returns an error
// instead of panicking if SCNetworkProtocolGetTypeID is unavailable at run time.
func TrySCNetworkProtocolGetTypeID() (uint, error) {
	if _sCNetworkProtocolGetTypeIDSymbol == 0 {
		return 0, symbolCallError("SCNetworkProtocolGetTypeID", "10.4", _sCNetworkProtocolGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_sCNetworkProtocolGetTypeIDSymbol)
	return uint(_r1), nil
}

// SCNetworkProtocolGetTypeID returns the type identifier of all [SCNetworkProtocol] instances.
//
// It panics if SCNetworkProtocolGetTypeID is unavailable at run time;
// use [TrySCNetworkProtocolGetTypeID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkProtocolGetTypeID()
func SCNetworkProtocolGetTypeID() uint {
	result, callErr := TrySCNetworkProtocolGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkProtocolSetConfigurationSymbol uintptr
var _sCNetworkProtocolSetConfigurationErr error

// TrySCNetworkProtocolSetConfiguration is like [SCNetworkProtocolSetConfiguration] but returns an error
// instead of panicking if SCNetworkProtocolSetConfiguration is unavailable at run time.
func TrySCNetworkProtocolSetConfiguration(protocol_ SCNetworkProtocolRef, config corefoundation.CFDictionaryRef) (bool, error) {
	if _sCNetworkProtocolSetConfigurationSymbol == 0 {
		return false, symbolCallError("SCNetworkProtocolSetConfiguration", "10.4", _sCNetworkProtocolSetConfigurationErr)
	}
	_r1 := appleffi.Call2(_sCNetworkProtocolSetConfigurationSymbol, uintptr(protocol_), uintptr(config))
	return byte(_r1) != 0, nil
}

// SCNetworkProtocolSetConfiguration stores the configuration settings for the specified network protocol.
//
// It panics if SCNetworkProtocolSetConfiguration is unavailable at run time;
// use [TrySCNetworkProtocolSetConfiguration] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkProtocolSetConfiguration(_:_:)
func SCNetworkProtocolSetConfiguration(protocol_ SCNetworkProtocolRef, config corefoundation.CFDictionaryRef) bool {
	result, callErr := TrySCNetworkProtocolSetConfiguration(protocol_, config)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkProtocolSetEnabledSymbol uintptr
var _sCNetworkProtocolSetEnabledErr error

// TrySCNetworkProtocolSetEnabled is like [SCNetworkProtocolSetEnabled] but returns an error
// instead of panicking if SCNetworkProtocolSetEnabled is unavailable at run time.
func TrySCNetworkProtocolSetEnabled(protocol_ SCNetworkProtocolRef, enabled bool) (bool, error) {
	if _sCNetworkProtocolSetEnabledSymbol == 0 {
		return false, symbolCallError("SCNetworkProtocolSetEnabled", "10.4", _sCNetworkProtocolSetEnabledErr)
	}
	_r1 := appleffi.Call2(_sCNetworkProtocolSetEnabledSymbol, uintptr(protocol_), ffiBoolToUintptr(enabled))
	return byte(_r1) != 0, nil
}

// SCNetworkProtocolSetEnabled enables or disables the specified protocol.
//
// It panics if SCNetworkProtocolSetEnabled is unavailable at run time;
// use [TrySCNetworkProtocolSetEnabled] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkProtocolSetEnabled(_:_:)
func SCNetworkProtocolSetEnabled(protocol_ SCNetworkProtocolRef, enabled bool) bool {
	result, callErr := TrySCNetworkProtocolSetEnabled(protocol_, enabled)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkReachabilityCreateWithAddressSymbol uintptr
var _sCNetworkReachabilityCreateWithAddressErr error

// TrySCNetworkReachabilityCreateWithAddress is like [SCNetworkReachabilityCreateWithAddress] but returns an error
// instead of panicking if SCNetworkReachabilityCreateWithAddress is unavailable at run time.
func TrySCNetworkReachabilityCreateWithAddress(allocator corefoundation.CFAllocatorRef, address unsafe.Pointer) (SCNetworkReachabilityRef, error) {
	if _sCNetworkReachabilityCreateWithAddressSymbol == 0 {
		return *new(SCNetworkReachabilityRef), symbolCallError("SCNetworkReachabilityCreateWithAddress", "10.3", _sCNetworkReachabilityCreateWithAddressErr)
	}
	_r1 := appleffi.Call2(_sCNetworkReachabilityCreateWithAddressSymbol, uintptr(allocator), uintptr(address))
	return SCNetworkReachabilityRef(_r1), nil
}

// SCNetworkReachabilityCreateWithAddress creates a reachability reference to the specified network address.
//
// It panics if SCNetworkReachabilityCreateWithAddress is unavailable at run time;
// use [TrySCNetworkReachabilityCreateWithAddress] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 14.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkReachabilityCreateWithAddress(_:_:)
func SCNetworkReachabilityCreateWithAddress(allocator corefoundation.CFAllocatorRef, address unsafe.Pointer) SCNetworkReachabilityRef {
	result, callErr := TrySCNetworkReachabilityCreateWithAddress(allocator, address)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkReachabilityCreateWithAddressPairSymbol uintptr
var _sCNetworkReachabilityCreateWithAddressPairErr error

// TrySCNetworkReachabilityCreateWithAddressPair is like [SCNetworkReachabilityCreateWithAddressPair] but returns an error
// instead of panicking if SCNetworkReachabilityCreateWithAddressPair is unavailable at run time.
func TrySCNetworkReachabilityCreateWithAddressPair(allocator corefoundation.CFAllocatorRef, localAddress unsafe.Pointer, remoteAddress unsafe.Pointer) (SCNetworkReachabilityRef, error) {
	if _sCNetworkReachabilityCreateWithAddressPairSymbol == 0 {
		return *new(SCNetworkReachabilityRef), symbolCallError("SCNetworkReachabilityCreateWithAddressPair", "10.3", _sCNetworkReachabilityCreateWithAddressPairErr)
	}
	_r1 := appleffi.Call3(_sCNetworkReachabilityCreateWithAddressPairSymbol, uintptr(allocator), uintptr(localAddress), uintptr(remoteAddress))
	return SCNetworkReachabilityRef(_r1), nil
}

// SCNetworkReachabilityCreateWithAddressPair creates a reachability reference to the specified network address.
//
// It panics if SCNetworkReachabilityCreateWithAddressPair is unavailable at run time;
// use [TrySCNetworkReachabilityCreateWithAddressPair] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 14.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkReachabilityCreateWithAddressPair(_:_:_:)
func SCNetworkReachabilityCreateWithAddressPair(allocator corefoundation.CFAllocatorRef, localAddress unsafe.Pointer, remoteAddress unsafe.Pointer) SCNetworkReachabilityRef {
	result, callErr := TrySCNetworkReachabilityCreateWithAddressPair(allocator, localAddress, remoteAddress)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkReachabilityCreateWithName func(allocator corefoundation.CFAllocatorRef, nodename string) SCNetworkReachabilityRef
var _sCNetworkReachabilityCreateWithNameErr error

// TrySCNetworkReachabilityCreateWithName is like [SCNetworkReachabilityCreateWithName] but returns an error
// instead of panicking if SCNetworkReachabilityCreateWithName is unavailable at run time.
func TrySCNetworkReachabilityCreateWithName(allocator corefoundation.CFAllocatorRef, nodename string) (SCNetworkReachabilityRef, error) {
	if _sCNetworkReachabilityCreateWithName == nil {
		return *new(SCNetworkReachabilityRef), symbolCallError("SCNetworkReachabilityCreateWithName", "10.3", _sCNetworkReachabilityCreateWithNameErr)
	}
	return _sCNetworkReachabilityCreateWithName(allocator, nodename), nil
}

// SCNetworkReachabilityCreateWithName creates a reachability reference to the specified network host or node name.
//
// It panics if SCNetworkReachabilityCreateWithName is unavailable at run time;
// use [TrySCNetworkReachabilityCreateWithName] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 14.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkReachabilityCreateWithName(_:_:)
func SCNetworkReachabilityCreateWithName(allocator corefoundation.CFAllocatorRef, nodename string) SCNetworkReachabilityRef {
	result, callErr := TrySCNetworkReachabilityCreateWithName(allocator, nodename)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkReachabilityGetFlagsSymbol uintptr
var _sCNetworkReachabilityGetFlagsErr error

// TrySCNetworkReachabilityGetFlags is like [SCNetworkReachabilityGetFlags] but returns an error
// instead of panicking if SCNetworkReachabilityGetFlags is unavailable at run time.
func TrySCNetworkReachabilityGetFlags(target SCNetworkReachabilityRef, flags *SCNetworkReachabilityFlags) (bool, error) {
	if _sCNetworkReachabilityGetFlagsSymbol == 0 {
		return false, symbolCallError("SCNetworkReachabilityGetFlags", "10.3", _sCNetworkReachabilityGetFlagsErr)
	}
	_r1 := appleffi.Call2(_sCNetworkReachabilityGetFlagsSymbol, uintptr(target), uintptr(unsafe.Pointer(flags)))
	return byte(_r1) != 0, nil
}

// SCNetworkReachabilityGetFlags determines if the specified network target is reachable using the current network configuration.
//
// It panics if SCNetworkReachabilityGetFlags is unavailable at run time;
// use [TrySCNetworkReachabilityGetFlags] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 14.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkReachabilityGetFlags(_:_:)
func SCNetworkReachabilityGetFlags(target SCNetworkReachabilityRef, flags *SCNetworkReachabilityFlags) bool {
	result, callErr := TrySCNetworkReachabilityGetFlags(target, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkReachabilityGetTypeIDSymbol uintptr
var _sCNetworkReachabilityGetTypeIDErr error

// TrySCNetworkReachabilityGetTypeID is like [SCNetworkReachabilityGetTypeID] but returns an error
// instead of panicking if SCNetworkReachabilityGetTypeID is unavailable at run time.
func TrySCNetworkReachabilityGetTypeID() (uint, error) {
	if _sCNetworkReachabilityGetTypeIDSymbol == 0 {
		return 0, symbolCallError("SCNetworkReachabilityGetTypeID", "10.3", _sCNetworkReachabilityGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_sCNetworkReachabilityGetTypeIDSymbol)
	return uint(_r1), nil
}

// SCNetworkReachabilityGetTypeID returns the type identifier of all [SCNetworkReachability] instances.
//
// It panics if SCNetworkReachabilityGetTypeID is unavailable at run time;
// use [TrySCNetworkReachabilityGetTypeID] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 14.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkReachabilityGetTypeID()
func SCNetworkReachabilityGetTypeID() uint {
	result, callErr := TrySCNetworkReachabilityGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkReachabilityScheduleWithRunLoopSymbol uintptr
var _sCNetworkReachabilityScheduleWithRunLoopErr error

// TrySCNetworkReachabilityScheduleWithRunLoop is like [SCNetworkReachabilityScheduleWithRunLoop] but returns an error
// instead of panicking if SCNetworkReachabilityScheduleWithRunLoop is unavailable at run time.
func TrySCNetworkReachabilityScheduleWithRunLoop(target SCNetworkReachabilityRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) (bool, error) {
	if _sCNetworkReachabilityScheduleWithRunLoopSymbol == 0 {
		return false, symbolCallError("SCNetworkReachabilityScheduleWithRunLoop", "10.3", _sCNetworkReachabilityScheduleWithRunLoopErr)
	}
	_r1 := appleffi.Call3(_sCNetworkReachabilityScheduleWithRunLoopSymbol, uintptr(target), uintptr(runLoop), uintptr(runLoopMode))
	return byte(_r1) != 0, nil
}

// SCNetworkReachabilityScheduleWithRunLoop schedules the specified network target with the specified run loop and mode.
//
// It panics if SCNetworkReachabilityScheduleWithRunLoop is unavailable at run time;
// use [TrySCNetworkReachabilityScheduleWithRunLoop] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 14.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkReachabilityScheduleWithRunLoop(_:_:_:)
func SCNetworkReachabilityScheduleWithRunLoop(target SCNetworkReachabilityRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) bool {
	result, callErr := TrySCNetworkReachabilityScheduleWithRunLoop(target, runLoop, runLoopMode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkReachabilitySetCallback func(target SCNetworkReachabilityRef, callout SCNetworkReachabilityCallBack, context *SCNetworkReachabilityContext) bool
var _sCNetworkReachabilitySetCallbackErr error

// TrySCNetworkReachabilitySetCallback is like [SCNetworkReachabilitySetCallback] but returns an error
// instead of panicking if SCNetworkReachabilitySetCallback is unavailable at run time.
func TrySCNetworkReachabilitySetCallback(target SCNetworkReachabilityRef, callout SCNetworkReachabilityCallBack, context *SCNetworkReachabilityContext) (bool, error) {
	if _sCNetworkReachabilitySetCallback == nil {
		return false, symbolCallError("SCNetworkReachabilitySetCallback", "10.3", _sCNetworkReachabilitySetCallbackErr)
	}
	return _sCNetworkReachabilitySetCallback(target, callout, context), nil
}

// SCNetworkReachabilitySetCallback assigns a client to the specified target, which receives callbacks when the reachability of the target changes.
//
// It panics if SCNetworkReachabilitySetCallback is unavailable at run time;
// use [TrySCNetworkReachabilitySetCallback] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 14.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkReachabilitySetCallback(_:_:_:)
func SCNetworkReachabilitySetCallback(target SCNetworkReachabilityRef, callout SCNetworkReachabilityCallBack, context *SCNetworkReachabilityContext) bool {
	result, callErr := TrySCNetworkReachabilitySetCallback(target, callout, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkReachabilitySetDispatchQueue func(target SCNetworkReachabilityRef, queue uintptr) bool
var _sCNetworkReachabilitySetDispatchQueueErr error

// TrySCNetworkReachabilitySetDispatchQueue is like [SCNetworkReachabilitySetDispatchQueue] but returns an error
// instead of panicking if SCNetworkReachabilitySetDispatchQueue is unavailable at run time.
func TrySCNetworkReachabilitySetDispatchQueue(target SCNetworkReachabilityRef, queue dispatch.Queue) (bool, error) {
	if _sCNetworkReachabilitySetDispatchQueue == nil {
		return false, symbolCallError("SCNetworkReachabilitySetDispatchQueue", "10.6", _sCNetworkReachabilitySetDispatchQueueErr)
	}
	return _sCNetworkReachabilitySetDispatchQueue(target, uintptr(queue.Handle())), nil
}

// SCNetworkReachabilitySetDispatchQueue schedules callbacks for the specified target on the specified dispatch queue.
//
// It panics if SCNetworkReachabilitySetDispatchQueue is unavailable at run time;
// use [TrySCNetworkReachabilitySetDispatchQueue] to get an error instead.
//
// Introduced in macOS 10.6.
//
// Deprecated: Deprecated since macOS 14.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkReachabilitySetDispatchQueue(_:_:)
func SCNetworkReachabilitySetDispatchQueue(target SCNetworkReachabilityRef, queue dispatch.Queue) bool {
	result, callErr := TrySCNetworkReachabilitySetDispatchQueue(target, queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkReachabilityUnscheduleFromRunLoopSymbol uintptr
var _sCNetworkReachabilityUnscheduleFromRunLoopErr error

// TrySCNetworkReachabilityUnscheduleFromRunLoop is like [SCNetworkReachabilityUnscheduleFromRunLoop] but returns an error
// instead of panicking if SCNetworkReachabilityUnscheduleFromRunLoop is unavailable at run time.
func TrySCNetworkReachabilityUnscheduleFromRunLoop(target SCNetworkReachabilityRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) (bool, error) {
	if _sCNetworkReachabilityUnscheduleFromRunLoopSymbol == 0 {
		return false, symbolCallError("SCNetworkReachabilityUnscheduleFromRunLoop", "10.3", _sCNetworkReachabilityUnscheduleFromRunLoopErr)
	}
	_r1 := appleffi.Call3(_sCNetworkReachabilityUnscheduleFromRunLoopSymbol, uintptr(target), uintptr(runLoop), uintptr(runLoopMode))
	return byte(_r1) != 0, nil
}

// SCNetworkReachabilityUnscheduleFromRunLoop unschedules the specified target from the specified run loop and mode.
//
// It panics if SCNetworkReachabilityUnscheduleFromRunLoop is unavailable at run time;
// use [TrySCNetworkReachabilityUnscheduleFromRunLoop] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 14.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkReachabilityUnscheduleFromRunLoop(_:_:_:)
func SCNetworkReachabilityUnscheduleFromRunLoop(target SCNetworkReachabilityRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) bool {
	result, callErr := TrySCNetworkReachabilityUnscheduleFromRunLoop(target, runLoop, runLoopMode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkServiceAddProtocolTypeSymbol uintptr
var _sCNetworkServiceAddProtocolTypeErr error

// TrySCNetworkServiceAddProtocolType is like [SCNetworkServiceAddProtocolType] but returns an error
// instead of panicking if SCNetworkServiceAddProtocolType is unavailable at run time.
func TrySCNetworkServiceAddProtocolType(service SCNetworkServiceRef, protocolType corefoundation.CFStringRef) (bool, error) {
	if _sCNetworkServiceAddProtocolTypeSymbol == 0 {
		return false, symbolCallError("SCNetworkServiceAddProtocolType", "10.4", _sCNetworkServiceAddProtocolTypeErr)
	}
	_r1 := appleffi.Call2(_sCNetworkServiceAddProtocolTypeSymbol, uintptr(service), uintptr(protocolType))
	return byte(_r1) != 0, nil
}

// SCNetworkServiceAddProtocolType adds the network protocol of the specified type to the specified service.
//
// It panics if SCNetworkServiceAddProtocolType is unavailable at run time;
// use [TrySCNetworkServiceAddProtocolType] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkServiceAddProtocolType(_:_:)
func SCNetworkServiceAddProtocolType(service SCNetworkServiceRef, protocolType corefoundation.CFStringRef) bool {
	result, callErr := TrySCNetworkServiceAddProtocolType(service, protocolType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkServiceCopySymbol uintptr
var _sCNetworkServiceCopyErr error

// TrySCNetworkServiceCopy is like [SCNetworkServiceCopy] but returns an error
// instead of panicking if SCNetworkServiceCopy is unavailable at run time.
func TrySCNetworkServiceCopy(prefs SCPreferencesRef, serviceID corefoundation.CFStringRef) (SCNetworkServiceRef, error) {
	if _sCNetworkServiceCopySymbol == 0 {
		return *new(SCNetworkServiceRef), symbolCallError("SCNetworkServiceCopy", "10.4", _sCNetworkServiceCopyErr)
	}
	_r1 := appleffi.Call2(_sCNetworkServiceCopySymbol, uintptr(prefs), uintptr(serviceID))
	return SCNetworkServiceRef(_r1), nil
}

// SCNetworkServiceCopy returns the network service with the specified identifier.
//
// It panics if SCNetworkServiceCopy is unavailable at run time;
// use [TrySCNetworkServiceCopy] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkServiceCopy(_:_:)
func SCNetworkServiceCopy(prefs SCPreferencesRef, serviceID corefoundation.CFStringRef) SCNetworkServiceRef {
	result, callErr := TrySCNetworkServiceCopy(prefs, serviceID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkServiceCopyAllSymbol uintptr
var _sCNetworkServiceCopyAllErr error

// TrySCNetworkServiceCopyAll is like [SCNetworkServiceCopyAll] but returns an error
// instead of panicking if SCNetworkServiceCopyAll is unavailable at run time.
func TrySCNetworkServiceCopyAll(prefs SCPreferencesRef) (corefoundation.CFArrayRef, error) {
	if _sCNetworkServiceCopyAllSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCNetworkServiceCopyAll", "10.4", _sCNetworkServiceCopyAllErr)
	}
	_r1 := appleffi.Call1(_sCNetworkServiceCopyAllSymbol, uintptr(prefs))
	return corefoundation.CFArrayRef(_r1), nil
}

// SCNetworkServiceCopyAll returns all available network services for the specified preferences.
//
// It panics if SCNetworkServiceCopyAll is unavailable at run time;
// use [TrySCNetworkServiceCopyAll] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkServiceCopyAll(_:)
func SCNetworkServiceCopyAll(prefs SCPreferencesRef) corefoundation.CFArrayRef {
	result, callErr := TrySCNetworkServiceCopyAll(prefs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkServiceCopyProtocolSymbol uintptr
var _sCNetworkServiceCopyProtocolErr error

// TrySCNetworkServiceCopyProtocol is like [SCNetworkServiceCopyProtocol] but returns an error
// instead of panicking if SCNetworkServiceCopyProtocol is unavailable at run time.
func TrySCNetworkServiceCopyProtocol(service SCNetworkServiceRef, protocolType corefoundation.CFStringRef) (SCNetworkProtocolRef, error) {
	if _sCNetworkServiceCopyProtocolSymbol == 0 {
		return *new(SCNetworkProtocolRef), symbolCallError("SCNetworkServiceCopyProtocol", "10.4", _sCNetworkServiceCopyProtocolErr)
	}
	_r1 := appleffi.Call2(_sCNetworkServiceCopyProtocolSymbol, uintptr(service), uintptr(protocolType))
	return SCNetworkProtocolRef(_r1), nil
}

// SCNetworkServiceCopyProtocol returns the network protocol of the specified type for the specified service.
//
// It panics if SCNetworkServiceCopyProtocol is unavailable at run time;
// use [TrySCNetworkServiceCopyProtocol] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkServiceCopyProtocol(_:_:)
func SCNetworkServiceCopyProtocol(service SCNetworkServiceRef, protocolType corefoundation.CFStringRef) SCNetworkProtocolRef {
	result, callErr := TrySCNetworkServiceCopyProtocol(service, protocolType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkServiceCopyProtocolsSymbol uintptr
var _sCNetworkServiceCopyProtocolsErr error

// TrySCNetworkServiceCopyProtocols is like [SCNetworkServiceCopyProtocols] but returns an error
// instead of panicking if SCNetworkServiceCopyProtocols is unavailable at run time.
func TrySCNetworkServiceCopyProtocols(service SCNetworkServiceRef) (corefoundation.CFArrayRef, error) {
	if _sCNetworkServiceCopyProtocolsSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCNetworkServiceCopyProtocols", "10.4", _sCNetworkServiceCopyProtocolsErr)
	}
	_r1 := appleffi.Call1(_sCNetworkServiceCopyProtocolsSymbol, uintptr(service))
	return corefoundation.CFArrayRef(_r1), nil
}

// SCNetworkServiceCopyProtocols returns all network protocols associated with the specified service.
//
// It panics if SCNetworkServiceCopyProtocols is unavailable at run time;
// use [TrySCNetworkServiceCopyProtocols] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkServiceCopyProtocols(_:)
func SCNetworkServiceCopyProtocols(service SCNetworkServiceRef) corefoundation.CFArrayRef {
	result, callErr := TrySCNetworkServiceCopyProtocols(service)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkServiceCreateSymbol uintptr
var _sCNetworkServiceCreateErr error

// TrySCNetworkServiceCreate is like [SCNetworkServiceCreate] but returns an error
// instead of panicking if SCNetworkServiceCreate is unavailable at run time.
func TrySCNetworkServiceCreate(prefs SCPreferencesRef, interface_ SCNetworkInterfaceRef) (SCNetworkServiceRef, error) {
	if _sCNetworkServiceCreateSymbol == 0 {
		return *new(SCNetworkServiceRef), symbolCallError("SCNetworkServiceCreate", "10.4", _sCNetworkServiceCreateErr)
	}
	_r1 := appleffi.Call2(_sCNetworkServiceCreateSymbol, uintptr(prefs), uintptr(interface_))
	return SCNetworkServiceRef(_r1), nil
}

// SCNetworkServiceCreate creates a new network service for the specified interface in the configuration.
//
// It panics if SCNetworkServiceCreate is unavailable at run time;
// use [TrySCNetworkServiceCreate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkServiceCreate(_:_:)
func SCNetworkServiceCreate(prefs SCPreferencesRef, interface_ SCNetworkInterfaceRef) SCNetworkServiceRef {
	result, callErr := TrySCNetworkServiceCreate(prefs, interface_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkServiceEstablishDefaultConfigurationSymbol uintptr
var _sCNetworkServiceEstablishDefaultConfigurationErr error

// TrySCNetworkServiceEstablishDefaultConfiguration is like [SCNetworkServiceEstablishDefaultConfiguration] but returns an error
// instead of panicking if SCNetworkServiceEstablishDefaultConfiguration is unavailable at run time.
func TrySCNetworkServiceEstablishDefaultConfiguration(service SCNetworkServiceRef) (bool, error) {
	if _sCNetworkServiceEstablishDefaultConfigurationSymbol == 0 {
		return false, symbolCallError("SCNetworkServiceEstablishDefaultConfiguration", "10.5", _sCNetworkServiceEstablishDefaultConfigurationErr)
	}
	_r1 := appleffi.Call1(_sCNetworkServiceEstablishDefaultConfigurationSymbol, uintptr(service))
	return byte(_r1) != 0, nil
}

// SCNetworkServiceEstablishDefaultConfiguration establishes the default configuration for the specified network service.
//
// It panics if SCNetworkServiceEstablishDefaultConfiguration is unavailable at run time;
// use [TrySCNetworkServiceEstablishDefaultConfiguration] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkServiceEstablishDefaultConfiguration(_:)
func SCNetworkServiceEstablishDefaultConfiguration(service SCNetworkServiceRef) bool {
	result, callErr := TrySCNetworkServiceEstablishDefaultConfiguration(service)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkServiceGetEnabledSymbol uintptr
var _sCNetworkServiceGetEnabledErr error

// TrySCNetworkServiceGetEnabled is like [SCNetworkServiceGetEnabled] but returns an error
// instead of panicking if SCNetworkServiceGetEnabled is unavailable at run time.
func TrySCNetworkServiceGetEnabled(service SCNetworkServiceRef) (bool, error) {
	if _sCNetworkServiceGetEnabledSymbol == 0 {
		return false, symbolCallError("SCNetworkServiceGetEnabled", "10.4", _sCNetworkServiceGetEnabledErr)
	}
	_r1 := appleffi.Call1(_sCNetworkServiceGetEnabledSymbol, uintptr(service))
	return byte(_r1) != 0, nil
}

// SCNetworkServiceGetEnabled returns a Boolean value indicating whether the specified service is enabled.
//
// It panics if SCNetworkServiceGetEnabled is unavailable at run time;
// use [TrySCNetworkServiceGetEnabled] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkServiceGetEnabled(_:)
func SCNetworkServiceGetEnabled(service SCNetworkServiceRef) bool {
	result, callErr := TrySCNetworkServiceGetEnabled(service)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkServiceGetInterfaceSymbol uintptr
var _sCNetworkServiceGetInterfaceErr error

// TrySCNetworkServiceGetInterface is like [SCNetworkServiceGetInterface] but returns an error
// instead of panicking if SCNetworkServiceGetInterface is unavailable at run time.
func TrySCNetworkServiceGetInterface(service SCNetworkServiceRef) (SCNetworkInterfaceRef, error) {
	if _sCNetworkServiceGetInterfaceSymbol == 0 {
		return *new(SCNetworkInterfaceRef), symbolCallError("SCNetworkServiceGetInterface", "10.4", _sCNetworkServiceGetInterfaceErr)
	}
	_r1 := appleffi.Call1(_sCNetworkServiceGetInterfaceSymbol, uintptr(service))
	return SCNetworkInterfaceRef(_r1), nil
}

// SCNetworkServiceGetInterface returns the network interface associated with the specified service.
//
// It panics if SCNetworkServiceGetInterface is unavailable at run time;
// use [TrySCNetworkServiceGetInterface] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkServiceGetInterface(_:)
func SCNetworkServiceGetInterface(service SCNetworkServiceRef) SCNetworkInterfaceRef {
	result, callErr := TrySCNetworkServiceGetInterface(service)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkServiceGetNameSymbol uintptr
var _sCNetworkServiceGetNameErr error

// TrySCNetworkServiceGetName is like [SCNetworkServiceGetName] but returns an error
// instead of panicking if SCNetworkServiceGetName is unavailable at run time.
func TrySCNetworkServiceGetName(service SCNetworkServiceRef) (corefoundation.CFStringRef, error) {
	if _sCNetworkServiceGetNameSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCNetworkServiceGetName", "10.4", _sCNetworkServiceGetNameErr)
	}
	_r1 := appleffi.Call1(_sCNetworkServiceGetNameSymbol, uintptr(service))
	return corefoundation.CFStringRef(_r1), nil
}

// SCNetworkServiceGetName returns the user-specified name associated with the specified service.
//
// It panics if SCNetworkServiceGetName is unavailable at run time;
// use [TrySCNetworkServiceGetName] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkServiceGetName(_:)
func SCNetworkServiceGetName(service SCNetworkServiceRef) corefoundation.CFStringRef {
	result, callErr := TrySCNetworkServiceGetName(service)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkServiceGetServiceIDSymbol uintptr
var _sCNetworkServiceGetServiceIDErr error

// TrySCNetworkServiceGetServiceID is like [SCNetworkServiceGetServiceID] but returns an error
// instead of panicking if SCNetworkServiceGetServiceID is unavailable at run time.
func TrySCNetworkServiceGetServiceID(service SCNetworkServiceRef) (corefoundation.CFStringRef, error) {
	if _sCNetworkServiceGetServiceIDSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCNetworkServiceGetServiceID", "10.4", _sCNetworkServiceGetServiceIDErr)
	}
	_r1 := appleffi.Call1(_sCNetworkServiceGetServiceIDSymbol, uintptr(service))
	return corefoundation.CFStringRef(_r1), nil
}

// SCNetworkServiceGetServiceID returns the identifier for the specified service.
//
// It panics if SCNetworkServiceGetServiceID is unavailable at run time;
// use [TrySCNetworkServiceGetServiceID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkServiceGetServiceID(_:)
func SCNetworkServiceGetServiceID(service SCNetworkServiceRef) corefoundation.CFStringRef {
	result, callErr := TrySCNetworkServiceGetServiceID(service)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkServiceGetTypeIDSymbol uintptr
var _sCNetworkServiceGetTypeIDErr error

// TrySCNetworkServiceGetTypeID is like [SCNetworkServiceGetTypeID] but returns an error
// instead of panicking if SCNetworkServiceGetTypeID is unavailable at run time.
func TrySCNetworkServiceGetTypeID() (uint, error) {
	if _sCNetworkServiceGetTypeIDSymbol == 0 {
		return 0, symbolCallError("SCNetworkServiceGetTypeID", "10.4", _sCNetworkServiceGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_sCNetworkServiceGetTypeIDSymbol)
	return uint(_r1), nil
}

// SCNetworkServiceGetTypeID returns the type identifier of all [SCNetworkService] instances.
//
// It panics if SCNetworkServiceGetTypeID is unavailable at run time;
// use [TrySCNetworkServiceGetTypeID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkServiceGetTypeID()
func SCNetworkServiceGetTypeID() uint {
	result, callErr := TrySCNetworkServiceGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkServiceRemoveSymbol uintptr
var _sCNetworkServiceRemoveErr error

// TrySCNetworkServiceRemove is like [SCNetworkServiceRemove] but returns an error
// instead of panicking if SCNetworkServiceRemove is unavailable at run time.
func TrySCNetworkServiceRemove(service SCNetworkServiceRef) (bool, error) {
	if _sCNetworkServiceRemoveSymbol == 0 {
		return false, symbolCallError("SCNetworkServiceRemove", "10.4", _sCNetworkServiceRemoveErr)
	}
	_r1 := appleffi.Call1(_sCNetworkServiceRemoveSymbol, uintptr(service))
	return byte(_r1) != 0, nil
}

// SCNetworkServiceRemove removes the specified network service from the configuration.
//
// It panics if SCNetworkServiceRemove is unavailable at run time;
// use [TrySCNetworkServiceRemove] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkServiceRemove(_:)
func SCNetworkServiceRemove(service SCNetworkServiceRef) bool {
	result, callErr := TrySCNetworkServiceRemove(service)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkServiceRemoveProtocolTypeSymbol uintptr
var _sCNetworkServiceRemoveProtocolTypeErr error

// TrySCNetworkServiceRemoveProtocolType is like [SCNetworkServiceRemoveProtocolType] but returns an error
// instead of panicking if SCNetworkServiceRemoveProtocolType is unavailable at run time.
func TrySCNetworkServiceRemoveProtocolType(service SCNetworkServiceRef, protocolType corefoundation.CFStringRef) (bool, error) {
	if _sCNetworkServiceRemoveProtocolTypeSymbol == 0 {
		return false, symbolCallError("SCNetworkServiceRemoveProtocolType", "10.4", _sCNetworkServiceRemoveProtocolTypeErr)
	}
	_r1 := appleffi.Call2(_sCNetworkServiceRemoveProtocolTypeSymbol, uintptr(service), uintptr(protocolType))
	return byte(_r1) != 0, nil
}

// SCNetworkServiceRemoveProtocolType removes the network protocol of the specified type from the specified service.
//
// It panics if SCNetworkServiceRemoveProtocolType is unavailable at run time;
// use [TrySCNetworkServiceRemoveProtocolType] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkServiceRemoveProtocolType(_:_:)
func SCNetworkServiceRemoveProtocolType(service SCNetworkServiceRef, protocolType corefoundation.CFStringRef) bool {
	result, callErr := TrySCNetworkServiceRemoveProtocolType(service, protocolType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkServiceSetEnabledSymbol uintptr
var _sCNetworkServiceSetEnabledErr error

// TrySCNetworkServiceSetEnabled is like [SCNetworkServiceSetEnabled] but returns an error
// instead of panicking if SCNetworkServiceSetEnabled is unavailable at run time.
func TrySCNetworkServiceSetEnabled(service SCNetworkServiceRef, enabled bool) (bool, error) {
	if _sCNetworkServiceSetEnabledSymbol == 0 {
		return false, symbolCallError("SCNetworkServiceSetEnabled", "10.4", _sCNetworkServiceSetEnabledErr)
	}
	_r1 := appleffi.Call2(_sCNetworkServiceSetEnabledSymbol, uintptr(service), ffiBoolToUintptr(enabled))
	return byte(_r1) != 0, nil
}

// SCNetworkServiceSetEnabled enables or disables the specified service.
//
// It panics if SCNetworkServiceSetEnabled is unavailable at run time;
// use [TrySCNetworkServiceSetEnabled] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkServiceSetEnabled(_:_:)
func SCNetworkServiceSetEnabled(service SCNetworkServiceRef, enabled bool) bool {
	result, callErr := TrySCNetworkServiceSetEnabled(service, enabled)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkServiceSetNameSymbol uintptr
var _sCNetworkServiceSetNameErr error

// TrySCNetworkServiceSetName is like [SCNetworkServiceSetName] but returns an error
// instead of panicking if SCNetworkServiceSetName is unavailable at run time.
func TrySCNetworkServiceSetName(service SCNetworkServiceRef, name corefoundation.CFStringRef) (bool, error) {
	if _sCNetworkServiceSetNameSymbol == 0 {
		return false, symbolCallError("SCNetworkServiceSetName", "10.4", _sCNetworkServiceSetNameErr)
	}
	_r1 := appleffi.Call2(_sCNetworkServiceSetNameSymbol, uintptr(service), uintptr(name))
	return byte(_r1) != 0, nil
}

// SCNetworkServiceSetName stores the user-specified name for the specified service.
//
// It panics if SCNetworkServiceSetName is unavailable at run time;
// use [TrySCNetworkServiceSetName] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkServiceSetName(_:_:)
func SCNetworkServiceSetName(service SCNetworkServiceRef, name corefoundation.CFStringRef) bool {
	result, callErr := TrySCNetworkServiceSetName(service, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkSetAddServiceSymbol uintptr
var _sCNetworkSetAddServiceErr error

// TrySCNetworkSetAddService is like [SCNetworkSetAddService] but returns an error
// instead of panicking if SCNetworkSetAddService is unavailable at run time.
func TrySCNetworkSetAddService(set SCNetworkSetRef, service SCNetworkServiceRef) (bool, error) {
	if _sCNetworkSetAddServiceSymbol == 0 {
		return false, symbolCallError("SCNetworkSetAddService", "10.4", _sCNetworkSetAddServiceErr)
	}
	_r1 := appleffi.Call2(_sCNetworkSetAddServiceSymbol, uintptr(set), uintptr(service))
	return byte(_r1) != 0, nil
}

// SCNetworkSetAddService adds the specified network service to the specified set.
//
// It panics if SCNetworkSetAddService is unavailable at run time;
// use [TrySCNetworkSetAddService] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkSetAddService(_:_:)
func SCNetworkSetAddService(set SCNetworkSetRef, service SCNetworkServiceRef) bool {
	result, callErr := TrySCNetworkSetAddService(set, service)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkSetContainsInterfaceSymbol uintptr
var _sCNetworkSetContainsInterfaceErr error

// TrySCNetworkSetContainsInterface is like [SCNetworkSetContainsInterface] but returns an error
// instead of panicking if SCNetworkSetContainsInterface is unavailable at run time.
func TrySCNetworkSetContainsInterface(set SCNetworkSetRef, interface_ SCNetworkInterfaceRef) (bool, error) {
	if _sCNetworkSetContainsInterfaceSymbol == 0 {
		return false, symbolCallError("SCNetworkSetContainsInterface", "10.5", _sCNetworkSetContainsInterfaceErr)
	}
	_r1 := appleffi.Call2(_sCNetworkSetContainsInterfaceSymbol, uintptr(set), uintptr(interface_))
	return byte(_r1) != 0, nil
}

// SCNetworkSetContainsInterface returns a Boolean value indicating whether the specified interface is represented by at least one network service in the specified set.
//
// It panics if SCNetworkSetContainsInterface is unavailable at run time;
// use [TrySCNetworkSetContainsInterface] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkSetContainsInterface(_:_:)
func SCNetworkSetContainsInterface(set SCNetworkSetRef, interface_ SCNetworkInterfaceRef) bool {
	result, callErr := TrySCNetworkSetContainsInterface(set, interface_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkSetCopySymbol uintptr
var _sCNetworkSetCopyErr error

// TrySCNetworkSetCopy is like [SCNetworkSetCopy] but returns an error
// instead of panicking if SCNetworkSetCopy is unavailable at run time.
func TrySCNetworkSetCopy(prefs SCPreferencesRef, setID corefoundation.CFStringRef) (SCNetworkSetRef, error) {
	if _sCNetworkSetCopySymbol == 0 {
		return *new(SCNetworkSetRef), symbolCallError("SCNetworkSetCopy", "10.4", _sCNetworkSetCopyErr)
	}
	_r1 := appleffi.Call2(_sCNetworkSetCopySymbol, uintptr(prefs), uintptr(setID))
	return SCNetworkSetRef(_r1), nil
}

// SCNetworkSetCopy returns the set with the specified identifier.
//
// It panics if SCNetworkSetCopy is unavailable at run time;
// use [TrySCNetworkSetCopy] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkSetCopy(_:_:)
func SCNetworkSetCopy(prefs SCPreferencesRef, setID corefoundation.CFStringRef) SCNetworkSetRef {
	result, callErr := TrySCNetworkSetCopy(prefs, setID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkSetCopyAllSymbol uintptr
var _sCNetworkSetCopyAllErr error

// TrySCNetworkSetCopyAll is like [SCNetworkSetCopyAll] but returns an error
// instead of panicking if SCNetworkSetCopyAll is unavailable at run time.
func TrySCNetworkSetCopyAll(prefs SCPreferencesRef) (corefoundation.CFArrayRef, error) {
	if _sCNetworkSetCopyAllSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCNetworkSetCopyAll", "10.4", _sCNetworkSetCopyAllErr)
	}
	_r1 := appleffi.Call1(_sCNetworkSetCopyAllSymbol, uintptr(prefs))
	return corefoundation.CFArrayRef(_r1), nil
}

// SCNetworkSetCopyAll returns all available sets for the specified preferences session.
//
// It panics if SCNetworkSetCopyAll is unavailable at run time;
// use [TrySCNetworkSetCopyAll] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkSetCopyAll(_:)
func SCNetworkSetCopyAll(prefs SCPreferencesRef) corefoundation.CFArrayRef {
	result, callErr := TrySCNetworkSetCopyAll(prefs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkSetCopyCurrentSymbol uintptr
var _sCNetworkSetCopyCurrentErr error

// TrySCNetworkSetCopyCurrent is like [SCNetworkSetCopyCurrent] but returns an error
// instead of panicking if SCNetworkSetCopyCurrent is unavailable at run time.
func TrySCNetworkSetCopyCurrent(prefs SCPreferencesRef) (SCNetworkSetRef, error) {
	if _sCNetworkSetCopyCurrentSymbol == 0 {
		return *new(SCNetworkSetRef), symbolCallError("SCNetworkSetCopyCurrent", "10.4", _sCNetworkSetCopyCurrentErr)
	}
	_r1 := appleffi.Call1(_sCNetworkSetCopyCurrentSymbol, uintptr(prefs))
	return SCNetworkSetRef(_r1), nil
}

// SCNetworkSetCopyCurrent returns the current set.
//
// It panics if SCNetworkSetCopyCurrent is unavailable at run time;
// use [TrySCNetworkSetCopyCurrent] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkSetCopyCurrent(_:)
func SCNetworkSetCopyCurrent(prefs SCPreferencesRef) SCNetworkSetRef {
	result, callErr := TrySCNetworkSetCopyCurrent(prefs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkSetCopyServicesSymbol uintptr
var _sCNetworkSetCopyServicesErr error

// TrySCNetworkSetCopyServices is like [SCNetworkSetCopyServices] but returns an error
// instead of panicking if SCNetworkSetCopyServices is unavailable at run time.
func TrySCNetworkSetCopyServices(set SCNetworkSetRef) (corefoundation.CFArrayRef, error) {
	if _sCNetworkSetCopyServicesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCNetworkSetCopyServices", "10.4", _sCNetworkSetCopyServicesErr)
	}
	_r1 := appleffi.Call1(_sCNetworkSetCopyServicesSymbol, uintptr(set))
	return corefoundation.CFArrayRef(_r1), nil
}

// SCNetworkSetCopyServices returns all network services associated with the specified set.
//
// It panics if SCNetworkSetCopyServices is unavailable at run time;
// use [TrySCNetworkSetCopyServices] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkSetCopyServices(_:)
func SCNetworkSetCopyServices(set SCNetworkSetRef) corefoundation.CFArrayRef {
	result, callErr := TrySCNetworkSetCopyServices(set)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkSetCreateSymbol uintptr
var _sCNetworkSetCreateErr error

// TrySCNetworkSetCreate is like [SCNetworkSetCreate] but returns an error
// instead of panicking if SCNetworkSetCreate is unavailable at run time.
func TrySCNetworkSetCreate(prefs SCPreferencesRef) (SCNetworkSetRef, error) {
	if _sCNetworkSetCreateSymbol == 0 {
		return *new(SCNetworkSetRef), symbolCallError("SCNetworkSetCreate", "10.4", _sCNetworkSetCreateErr)
	}
	_r1 := appleffi.Call1(_sCNetworkSetCreateSymbol, uintptr(prefs))
	return SCNetworkSetRef(_r1), nil
}

// SCNetworkSetCreate creates a new set in the configuration.
//
// It panics if SCNetworkSetCreate is unavailable at run time;
// use [TrySCNetworkSetCreate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkSetCreate(_:)
func SCNetworkSetCreate(prefs SCPreferencesRef) SCNetworkSetRef {
	result, callErr := TrySCNetworkSetCreate(prefs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkSetGetNameSymbol uintptr
var _sCNetworkSetGetNameErr error

// TrySCNetworkSetGetName is like [SCNetworkSetGetName] but returns an error
// instead of panicking if SCNetworkSetGetName is unavailable at run time.
func TrySCNetworkSetGetName(set SCNetworkSetRef) (corefoundation.CFStringRef, error) {
	if _sCNetworkSetGetNameSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCNetworkSetGetName", "10.4", _sCNetworkSetGetNameErr)
	}
	_r1 := appleffi.Call1(_sCNetworkSetGetNameSymbol, uintptr(set))
	return corefoundation.CFStringRef(_r1), nil
}

// SCNetworkSetGetName returns the user-specified name associated with the specified set.
//
// It panics if SCNetworkSetGetName is unavailable at run time;
// use [TrySCNetworkSetGetName] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkSetGetName(_:)
func SCNetworkSetGetName(set SCNetworkSetRef) corefoundation.CFStringRef {
	result, callErr := TrySCNetworkSetGetName(set)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkSetGetServiceOrderSymbol uintptr
var _sCNetworkSetGetServiceOrderErr error

// TrySCNetworkSetGetServiceOrder is like [SCNetworkSetGetServiceOrder] but returns an error
// instead of panicking if SCNetworkSetGetServiceOrder is unavailable at run time.
func TrySCNetworkSetGetServiceOrder(set SCNetworkSetRef) (corefoundation.CFArrayRef, error) {
	if _sCNetworkSetGetServiceOrderSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCNetworkSetGetServiceOrder", "10.4", _sCNetworkSetGetServiceOrderErr)
	}
	_r1 := appleffi.Call1(_sCNetworkSetGetServiceOrderSymbol, uintptr(set))
	return corefoundation.CFArrayRef(_r1), nil
}

// SCNetworkSetGetServiceOrder returns the user-specified ordering of network services within the specified set.
//
// It panics if SCNetworkSetGetServiceOrder is unavailable at run time;
// use [TrySCNetworkSetGetServiceOrder] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkSetGetServiceOrder(_:)
func SCNetworkSetGetServiceOrder(set SCNetworkSetRef) corefoundation.CFArrayRef {
	result, callErr := TrySCNetworkSetGetServiceOrder(set)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkSetGetSetIDSymbol uintptr
var _sCNetworkSetGetSetIDErr error

// TrySCNetworkSetGetSetID is like [SCNetworkSetGetSetID] but returns an error
// instead of panicking if SCNetworkSetGetSetID is unavailable at run time.
func TrySCNetworkSetGetSetID(set SCNetworkSetRef) (corefoundation.CFStringRef, error) {
	if _sCNetworkSetGetSetIDSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCNetworkSetGetSetID", "10.4", _sCNetworkSetGetSetIDErr)
	}
	_r1 := appleffi.Call1(_sCNetworkSetGetSetIDSymbol, uintptr(set))
	return corefoundation.CFStringRef(_r1), nil
}

// SCNetworkSetGetSetID returns the identifier for the specified set.
//
// It panics if SCNetworkSetGetSetID is unavailable at run time;
// use [TrySCNetworkSetGetSetID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkSetGetSetID(_:)
func SCNetworkSetGetSetID(set SCNetworkSetRef) corefoundation.CFStringRef {
	result, callErr := TrySCNetworkSetGetSetID(set)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkSetGetTypeIDSymbol uintptr
var _sCNetworkSetGetTypeIDErr error

// TrySCNetworkSetGetTypeID is like [SCNetworkSetGetTypeID] but returns an error
// instead of panicking if SCNetworkSetGetTypeID is unavailable at run time.
func TrySCNetworkSetGetTypeID() (uint, error) {
	if _sCNetworkSetGetTypeIDSymbol == 0 {
		return 0, symbolCallError("SCNetworkSetGetTypeID", "10.4", _sCNetworkSetGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_sCNetworkSetGetTypeIDSymbol)
	return uint(_r1), nil
}

// SCNetworkSetGetTypeID returns the type identifier of all [SCNetworkSet] instances.
//
// It panics if SCNetworkSetGetTypeID is unavailable at run time;
// use [TrySCNetworkSetGetTypeID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkSetGetTypeID()
func SCNetworkSetGetTypeID() uint {
	result, callErr := TrySCNetworkSetGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkSetRemoveSymbol uintptr
var _sCNetworkSetRemoveErr error

// TrySCNetworkSetRemove is like [SCNetworkSetRemove] but returns an error
// instead of panicking if SCNetworkSetRemove is unavailable at run time.
func TrySCNetworkSetRemove(set SCNetworkSetRef) (bool, error) {
	if _sCNetworkSetRemoveSymbol == 0 {
		return false, symbolCallError("SCNetworkSetRemove", "10.4", _sCNetworkSetRemoveErr)
	}
	_r1 := appleffi.Call1(_sCNetworkSetRemoveSymbol, uintptr(set))
	return byte(_r1) != 0, nil
}

// SCNetworkSetRemove removes the specified set from the configuration.
//
// It panics if SCNetworkSetRemove is unavailable at run time;
// use [TrySCNetworkSetRemove] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkSetRemove(_:)
func SCNetworkSetRemove(set SCNetworkSetRef) bool {
	result, callErr := TrySCNetworkSetRemove(set)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkSetRemoveServiceSymbol uintptr
var _sCNetworkSetRemoveServiceErr error

// TrySCNetworkSetRemoveService is like [SCNetworkSetRemoveService] but returns an error
// instead of panicking if SCNetworkSetRemoveService is unavailable at run time.
func TrySCNetworkSetRemoveService(set SCNetworkSetRef, service SCNetworkServiceRef) (bool, error) {
	if _sCNetworkSetRemoveServiceSymbol == 0 {
		return false, symbolCallError("SCNetworkSetRemoveService", "10.4", _sCNetworkSetRemoveServiceErr)
	}
	_r1 := appleffi.Call2(_sCNetworkSetRemoveServiceSymbol, uintptr(set), uintptr(service))
	return byte(_r1) != 0, nil
}

// SCNetworkSetRemoveService removes the specified network service from the specified set.
//
// It panics if SCNetworkSetRemoveService is unavailable at run time;
// use [TrySCNetworkSetRemoveService] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkSetRemoveService(_:_:)
func SCNetworkSetRemoveService(set SCNetworkSetRef, service SCNetworkServiceRef) bool {
	result, callErr := TrySCNetworkSetRemoveService(set, service)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkSetSetCurrentSymbol uintptr
var _sCNetworkSetSetCurrentErr error

// TrySCNetworkSetSetCurrent is like [SCNetworkSetSetCurrent] but returns an error
// instead of panicking if SCNetworkSetSetCurrent is unavailable at run time.
func TrySCNetworkSetSetCurrent(set SCNetworkSetRef) (bool, error) {
	if _sCNetworkSetSetCurrentSymbol == 0 {
		return false, symbolCallError("SCNetworkSetSetCurrent", "10.4", _sCNetworkSetSetCurrentErr)
	}
	_r1 := appleffi.Call1(_sCNetworkSetSetCurrentSymbol, uintptr(set))
	return byte(_r1) != 0, nil
}

// SCNetworkSetSetCurrent specifies the set that should be the current set.
//
// It panics if SCNetworkSetSetCurrent is unavailable at run time;
// use [TrySCNetworkSetSetCurrent] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkSetSetCurrent(_:)
func SCNetworkSetSetCurrent(set SCNetworkSetRef) bool {
	result, callErr := TrySCNetworkSetSetCurrent(set)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkSetSetNameSymbol uintptr
var _sCNetworkSetSetNameErr error

// TrySCNetworkSetSetName is like [SCNetworkSetSetName] but returns an error
// instead of panicking if SCNetworkSetSetName is unavailable at run time.
func TrySCNetworkSetSetName(set SCNetworkSetRef, name corefoundation.CFStringRef) (bool, error) {
	if _sCNetworkSetSetNameSymbol == 0 {
		return false, symbolCallError("SCNetworkSetSetName", "10.4", _sCNetworkSetSetNameErr)
	}
	_r1 := appleffi.Call2(_sCNetworkSetSetNameSymbol, uintptr(set), uintptr(name))
	return byte(_r1) != 0, nil
}

// SCNetworkSetSetName stores the user-specified name for the specified set.
//
// It panics if SCNetworkSetSetName is unavailable at run time;
// use [TrySCNetworkSetSetName] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkSetSetName(_:_:)
func SCNetworkSetSetName(set SCNetworkSetRef, name corefoundation.CFStringRef) bool {
	result, callErr := TrySCNetworkSetSetName(set, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCNetworkSetSetServiceOrderSymbol uintptr
var _sCNetworkSetSetServiceOrderErr error

// TrySCNetworkSetSetServiceOrder is like [SCNetworkSetSetServiceOrder] but returns an error
// instead of panicking if SCNetworkSetSetServiceOrder is unavailable at run time.
func TrySCNetworkSetSetServiceOrder(set SCNetworkSetRef, newOrder corefoundation.CFArrayRef) (bool, error) {
	if _sCNetworkSetSetServiceOrderSymbol == 0 {
		return false, symbolCallError("SCNetworkSetSetServiceOrder", "10.4", _sCNetworkSetSetServiceOrderErr)
	}
	_r1 := appleffi.Call2(_sCNetworkSetSetServiceOrderSymbol, uintptr(set), uintptr(newOrder))
	return byte(_r1) != 0, nil
}

// SCNetworkSetSetServiceOrder stores the user-specified ordering of network services for the specified set.
//
// It panics if SCNetworkSetSetServiceOrder is unavailable at run time;
// use [TrySCNetworkSetSetServiceOrder] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCNetworkSetSetServiceOrder(_:_:)
func SCNetworkSetSetServiceOrder(set SCNetworkSetRef, newOrder corefoundation.CFArrayRef) bool {
	result, callErr := TrySCNetworkSetSetServiceOrder(set, newOrder)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesAddValueSymbol uintptr
var _sCPreferencesAddValueErr error

// TrySCPreferencesAddValue is like [SCPreferencesAddValue] but returns an error
// instead of panicking if SCPreferencesAddValue is unavailable at run time.
func TrySCPreferencesAddValue(prefs SCPreferencesRef, key corefoundation.CFStringRef, value corefoundation.CFPropertyListRef) (bool, error) {
	if _sCPreferencesAddValueSymbol == 0 {
		return false, symbolCallError("SCPreferencesAddValue", "10.1", _sCPreferencesAddValueErr)
	}
	_r1 := appleffi.Call3(_sCPreferencesAddValueSymbol, uintptr(prefs), uintptr(key), uintptr(value))
	return byte(_r1) != 0, nil
}

// SCPreferencesAddValue associates the specified value with the specified preference key.
//
// It panics if SCPreferencesAddValue is unavailable at run time;
// use [TrySCPreferencesAddValue] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesAddValue(_:_:_:)
func SCPreferencesAddValue(prefs SCPreferencesRef, key corefoundation.CFStringRef, value corefoundation.CFPropertyListRef) bool {
	result, callErr := TrySCPreferencesAddValue(prefs, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesApplyChangesSymbol uintptr
var _sCPreferencesApplyChangesErr error

// TrySCPreferencesApplyChanges is like [SCPreferencesApplyChanges] but returns an error
// instead of panicking if SCPreferencesApplyChanges is unavailable at run time.
func TrySCPreferencesApplyChanges(prefs SCPreferencesRef) (bool, error) {
	if _sCPreferencesApplyChangesSymbol == 0 {
		return false, symbolCallError("SCPreferencesApplyChanges", "10.1", _sCPreferencesApplyChangesErr)
	}
	_r1 := appleffi.Call1(_sCPreferencesApplyChangesSymbol, uintptr(prefs))
	return byte(_r1) != 0, nil
}

// SCPreferencesApplyChanges requests that the currently stored configuration preferences be applied to the active configuration.
//
// It panics if SCPreferencesApplyChanges is unavailable at run time;
// use [TrySCPreferencesApplyChanges] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesApplyChanges(_:)
func SCPreferencesApplyChanges(prefs SCPreferencesRef) bool {
	result, callErr := TrySCPreferencesApplyChanges(prefs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesCommitChangesSymbol uintptr
var _sCPreferencesCommitChangesErr error

// TrySCPreferencesCommitChanges is like [SCPreferencesCommitChanges] but returns an error
// instead of panicking if SCPreferencesCommitChanges is unavailable at run time.
func TrySCPreferencesCommitChanges(prefs SCPreferencesRef) (bool, error) {
	if _sCPreferencesCommitChangesSymbol == 0 {
		return false, symbolCallError("SCPreferencesCommitChanges", "10.1", _sCPreferencesCommitChangesErr)
	}
	_r1 := appleffi.Call1(_sCPreferencesCommitChangesSymbol, uintptr(prefs))
	return byte(_r1) != 0, nil
}

// SCPreferencesCommitChanges commits changes made to the configuration preferences to persistent storage.
//
// It panics if SCPreferencesCommitChanges is unavailable at run time;
// use [TrySCPreferencesCommitChanges] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesCommitChanges(_:)
func SCPreferencesCommitChanges(prefs SCPreferencesRef) bool {
	result, callErr := TrySCPreferencesCommitChanges(prefs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesCopyKeyListSymbol uintptr
var _sCPreferencesCopyKeyListErr error

// TrySCPreferencesCopyKeyList is like [SCPreferencesCopyKeyList] but returns an error
// instead of panicking if SCPreferencesCopyKeyList is unavailable at run time.
func TrySCPreferencesCopyKeyList(prefs SCPreferencesRef) (corefoundation.CFArrayRef, error) {
	if _sCPreferencesCopyKeyListSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCPreferencesCopyKeyList", "10.1", _sCPreferencesCopyKeyListErr)
	}
	_r1 := appleffi.Call1(_sCPreferencesCopyKeyListSymbol, uintptr(prefs))
	return corefoundation.CFArrayRef(_r1), nil
}

// SCPreferencesCopyKeyList returns the currently defined preference keys.
//
// It panics if SCPreferencesCopyKeyList is unavailable at run time;
// use [TrySCPreferencesCopyKeyList] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesCopyKeyList(_:)
func SCPreferencesCopyKeyList(prefs SCPreferencesRef) corefoundation.CFArrayRef {
	result, callErr := TrySCPreferencesCopyKeyList(prefs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesCreateSymbol uintptr
var _sCPreferencesCreateErr error

// TrySCPreferencesCreate is like [SCPreferencesCreate] but returns an error
// instead of panicking if SCPreferencesCreate is unavailable at run time.
func TrySCPreferencesCreate(allocator corefoundation.CFAllocatorRef, name corefoundation.CFStringRef, prefsID corefoundation.CFStringRef) (SCPreferencesRef, error) {
	if _sCPreferencesCreateSymbol == 0 {
		return *new(SCPreferencesRef), symbolCallError("SCPreferencesCreate", "10.1", _sCPreferencesCreateErr)
	}
	_r1 := appleffi.Call3(_sCPreferencesCreateSymbol, uintptr(allocator), uintptr(name), uintptr(prefsID))
	return SCPreferencesRef(_r1), nil
}

// SCPreferencesCreate initiates access to the per-system set of configuration preferences.
//
// It panics if SCPreferencesCreate is unavailable at run time;
// use [TrySCPreferencesCreate] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesCreate(_:_:_:)
func SCPreferencesCreate(allocator corefoundation.CFAllocatorRef, name corefoundation.CFStringRef, prefsID corefoundation.CFStringRef) SCPreferencesRef {
	result, callErr := TrySCPreferencesCreate(allocator, name, prefsID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesCreateWithAuthorizationSymbol uintptr
var _sCPreferencesCreateWithAuthorizationErr error

// TrySCPreferencesCreateWithAuthorization is like [SCPreferencesCreateWithAuthorization] but returns an error
// instead of panicking if SCPreferencesCreateWithAuthorization is unavailable at run time.
func TrySCPreferencesCreateWithAuthorization(allocator corefoundation.CFAllocatorRef, name corefoundation.CFStringRef, prefsID corefoundation.CFStringRef, authorization security.AuthorizationRef) (SCPreferencesRef, error) {
	if _sCPreferencesCreateWithAuthorizationSymbol == 0 {
		return *new(SCPreferencesRef), symbolCallError("SCPreferencesCreateWithAuthorization", "10.5", _sCPreferencesCreateWithAuthorizationErr)
	}
	_r1 := appleffi.Call4(_sCPreferencesCreateWithAuthorizationSymbol, uintptr(allocator), uintptr(name), uintptr(prefsID), uintptr(authorization))
	return SCPreferencesRef(_r1), nil
}

// SCPreferencesCreateWithAuthorization initiates access to the per-system set of configuration preferences with the specified authorization.
//
// It panics if SCPreferencesCreateWithAuthorization is unavailable at run time;
// use [TrySCPreferencesCreateWithAuthorization] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesCreateWithAuthorization(_:_:_:_:)
func SCPreferencesCreateWithAuthorization(allocator corefoundation.CFAllocatorRef, name corefoundation.CFStringRef, prefsID corefoundation.CFStringRef, authorization security.AuthorizationRef) SCPreferencesRef {
	result, callErr := TrySCPreferencesCreateWithAuthorization(allocator, name, prefsID, authorization)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesGetSignatureSymbol uintptr
var _sCPreferencesGetSignatureErr error

// TrySCPreferencesGetSignature is like [SCPreferencesGetSignature] but returns an error
// instead of panicking if SCPreferencesGetSignature is unavailable at run time.
func TrySCPreferencesGetSignature(prefs SCPreferencesRef) (corefoundation.CFDataRef, error) {
	if _sCPreferencesGetSignatureSymbol == 0 {
		return *new(corefoundation.CFDataRef), symbolCallError("SCPreferencesGetSignature", "10.1", _sCPreferencesGetSignatureErr)
	}
	_r1 := appleffi.Call1(_sCPreferencesGetSignatureSymbol, uintptr(prefs))
	return corefoundation.CFDataRef(_r1), nil
}

// SCPreferencesGetSignature returns a value that can be used to determine if the saved configuration preferences have changed.
//
// It panics if SCPreferencesGetSignature is unavailable at run time;
// use [TrySCPreferencesGetSignature] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesGetSignature(_:)
func SCPreferencesGetSignature(prefs SCPreferencesRef) corefoundation.CFDataRef {
	result, callErr := TrySCPreferencesGetSignature(prefs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesGetTypeIDSymbol uintptr
var _sCPreferencesGetTypeIDErr error

// TrySCPreferencesGetTypeID is like [SCPreferencesGetTypeID] but returns an error
// instead of panicking if SCPreferencesGetTypeID is unavailable at run time.
func TrySCPreferencesGetTypeID() (uint, error) {
	if _sCPreferencesGetTypeIDSymbol == 0 {
		return 0, symbolCallError("SCPreferencesGetTypeID", "10.1", _sCPreferencesGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_sCPreferencesGetTypeIDSymbol)
	return uint(_r1), nil
}

// SCPreferencesGetTypeID returns the type identifier of all [SCPreferences] instances.
//
// It panics if SCPreferencesGetTypeID is unavailable at run time;
// use [TrySCPreferencesGetTypeID] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesGetTypeID()
func SCPreferencesGetTypeID() uint {
	result, callErr := TrySCPreferencesGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesGetValueSymbol uintptr
var _sCPreferencesGetValueErr error

// TrySCPreferencesGetValue is like [SCPreferencesGetValue] but returns an error
// instead of panicking if SCPreferencesGetValue is unavailable at run time.
func TrySCPreferencesGetValue(prefs SCPreferencesRef, key corefoundation.CFStringRef) (corefoundation.CFPropertyListRef, error) {
	if _sCPreferencesGetValueSymbol == 0 {
		return *new(corefoundation.CFPropertyListRef), symbolCallError("SCPreferencesGetValue", "10.1", _sCPreferencesGetValueErr)
	}
	_r1 := appleffi.Call2(_sCPreferencesGetValueSymbol, uintptr(prefs), uintptr(key))
	return corefoundation.CFPropertyListRef(_r1), nil
}

// SCPreferencesGetValue retrieves the value associated with the specified preference key.
//
// It panics if SCPreferencesGetValue is unavailable at run time;
// use [TrySCPreferencesGetValue] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesGetValue(_:_:)
func SCPreferencesGetValue(prefs SCPreferencesRef, key corefoundation.CFStringRef) corefoundation.CFPropertyListRef {
	result, callErr := TrySCPreferencesGetValue(prefs, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesLockSymbol uintptr
var _sCPreferencesLockErr error

// TrySCPreferencesLock is like [SCPreferencesLock] but returns an error
// instead of panicking if SCPreferencesLock is unavailable at run time.
func TrySCPreferencesLock(prefs SCPreferencesRef, wait bool) (bool, error) {
	if _sCPreferencesLockSymbol == 0 {
		return false, symbolCallError("SCPreferencesLock", "10.1", _sCPreferencesLockErr)
	}
	_r1 := appleffi.Call2(_sCPreferencesLockSymbol, uintptr(prefs), ffiBoolToUintptr(wait))
	return byte(_r1) != 0, nil
}

// SCPreferencesLock locks access to the configuration preferences.
//
// It panics if SCPreferencesLock is unavailable at run time;
// use [TrySCPreferencesLock] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesLock(_:_:)
func SCPreferencesLock(prefs SCPreferencesRef, wait bool) bool {
	result, callErr := TrySCPreferencesLock(prefs, wait)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesPathCreateUniqueChildSymbol uintptr
var _sCPreferencesPathCreateUniqueChildErr error

// TrySCPreferencesPathCreateUniqueChild is like [SCPreferencesPathCreateUniqueChild] but returns an error
// instead of panicking if SCPreferencesPathCreateUniqueChild is unavailable at run time.
func TrySCPreferencesPathCreateUniqueChild(prefs SCPreferencesRef, prefix corefoundation.CFStringRef) (corefoundation.CFStringRef, error) {
	if _sCPreferencesPathCreateUniqueChildSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCPreferencesPathCreateUniqueChild", "10.1", _sCPreferencesPathCreateUniqueChildErr)
	}
	_r1 := appleffi.Call2(_sCPreferencesPathCreateUniqueChildSymbol, uintptr(prefs), uintptr(prefix))
	return corefoundation.CFStringRef(_r1), nil
}

// SCPreferencesPathCreateUniqueChild creates a new path component rooted at the specified path in the dictionary hierarchy.
//
// It panics if SCPreferencesPathCreateUniqueChild is unavailable at run time;
// use [TrySCPreferencesPathCreateUniqueChild] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesPathCreateUniqueChild(_:_:)
func SCPreferencesPathCreateUniqueChild(prefs SCPreferencesRef, prefix corefoundation.CFStringRef) corefoundation.CFStringRef {
	result, callErr := TrySCPreferencesPathCreateUniqueChild(prefs, prefix)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesPathGetLinkSymbol uintptr
var _sCPreferencesPathGetLinkErr error

// TrySCPreferencesPathGetLink is like [SCPreferencesPathGetLink] but returns an error
// instead of panicking if SCPreferencesPathGetLink is unavailable at run time.
func TrySCPreferencesPathGetLink(prefs SCPreferencesRef, path corefoundation.CFStringRef) (corefoundation.CFStringRef, error) {
	if _sCPreferencesPathGetLinkSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("SCPreferencesPathGetLink", "10.1", _sCPreferencesPathGetLinkErr)
	}
	_r1 := appleffi.Call2(_sCPreferencesPathGetLinkSymbol, uintptr(prefs), uintptr(path))
	return corefoundation.CFStringRef(_r1), nil
}

// SCPreferencesPathGetLink returns the link associated with the specified path.
//
// It panics if SCPreferencesPathGetLink is unavailable at run time;
// use [TrySCPreferencesPathGetLink] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesPathGetLink(_:_:)
func SCPreferencesPathGetLink(prefs SCPreferencesRef, path corefoundation.CFStringRef) corefoundation.CFStringRef {
	result, callErr := TrySCPreferencesPathGetLink(prefs, path)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesPathGetValueSymbol uintptr
var _sCPreferencesPathGetValueErr error

// TrySCPreferencesPathGetValue is like [SCPreferencesPathGetValue] but returns an error
// instead of panicking if SCPreferencesPathGetValue is unavailable at run time.
func TrySCPreferencesPathGetValue(prefs SCPreferencesRef, path corefoundation.CFStringRef) (corefoundation.CFDictionaryRef, error) {
	if _sCPreferencesPathGetValueSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("SCPreferencesPathGetValue", "10.1", _sCPreferencesPathGetValueErr)
	}
	_r1 := appleffi.Call2(_sCPreferencesPathGetValueSymbol, uintptr(prefs), uintptr(path))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// SCPreferencesPathGetValue returns the dictionary associated with the specified path.
//
// It panics if SCPreferencesPathGetValue is unavailable at run time;
// use [TrySCPreferencesPathGetValue] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesPathGetValue(_:_:)
func SCPreferencesPathGetValue(prefs SCPreferencesRef, path corefoundation.CFStringRef) corefoundation.CFDictionaryRef {
	result, callErr := TrySCPreferencesPathGetValue(prefs, path)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesPathRemoveValueSymbol uintptr
var _sCPreferencesPathRemoveValueErr error

// TrySCPreferencesPathRemoveValue is like [SCPreferencesPathRemoveValue] but returns an error
// instead of panicking if SCPreferencesPathRemoveValue is unavailable at run time.
func TrySCPreferencesPathRemoveValue(prefs SCPreferencesRef, path corefoundation.CFStringRef) (bool, error) {
	if _sCPreferencesPathRemoveValueSymbol == 0 {
		return false, symbolCallError("SCPreferencesPathRemoveValue", "10.1", _sCPreferencesPathRemoveValueErr)
	}
	_r1 := appleffi.Call2(_sCPreferencesPathRemoveValueSymbol, uintptr(prefs), uintptr(path))
	return byte(_r1) != 0, nil
}

// SCPreferencesPathRemoveValue removes the data associated with the specified path.
//
// It panics if SCPreferencesPathRemoveValue is unavailable at run time;
// use [TrySCPreferencesPathRemoveValue] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesPathRemoveValue(_:_:)
func SCPreferencesPathRemoveValue(prefs SCPreferencesRef, path corefoundation.CFStringRef) bool {
	result, callErr := TrySCPreferencesPathRemoveValue(prefs, path)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesPathSetLinkSymbol uintptr
var _sCPreferencesPathSetLinkErr error

// TrySCPreferencesPathSetLink is like [SCPreferencesPathSetLink] but returns an error
// instead of panicking if SCPreferencesPathSetLink is unavailable at run time.
func TrySCPreferencesPathSetLink(prefs SCPreferencesRef, path corefoundation.CFStringRef, link corefoundation.CFStringRef) (bool, error) {
	if _sCPreferencesPathSetLinkSymbol == 0 {
		return false, symbolCallError("SCPreferencesPathSetLink", "10.1", _sCPreferencesPathSetLinkErr)
	}
	_r1 := appleffi.Call3(_sCPreferencesPathSetLinkSymbol, uintptr(prefs), uintptr(path), uintptr(link))
	return byte(_r1) != 0, nil
}

// SCPreferencesPathSetLink associates a link to a second dictionary at the specified path.
//
// It panics if SCPreferencesPathSetLink is unavailable at run time;
// use [TrySCPreferencesPathSetLink] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesPathSetLink(_:_:_:)
func SCPreferencesPathSetLink(prefs SCPreferencesRef, path corefoundation.CFStringRef, link corefoundation.CFStringRef) bool {
	result, callErr := TrySCPreferencesPathSetLink(prefs, path, link)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesPathSetValueSymbol uintptr
var _sCPreferencesPathSetValueErr error

// TrySCPreferencesPathSetValue is like [SCPreferencesPathSetValue] but returns an error
// instead of panicking if SCPreferencesPathSetValue is unavailable at run time.
func TrySCPreferencesPathSetValue(prefs SCPreferencesRef, path corefoundation.CFStringRef, value corefoundation.CFDictionaryRef) (bool, error) {
	if _sCPreferencesPathSetValueSymbol == 0 {
		return false, symbolCallError("SCPreferencesPathSetValue", "10.1", _sCPreferencesPathSetValueErr)
	}
	_r1 := appleffi.Call3(_sCPreferencesPathSetValueSymbol, uintptr(prefs), uintptr(path), uintptr(value))
	return byte(_r1) != 0, nil
}

// SCPreferencesPathSetValue associates the specified dictionary with the specified path.
//
// It panics if SCPreferencesPathSetValue is unavailable at run time;
// use [TrySCPreferencesPathSetValue] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesPathSetValue(_:_:_:)
func SCPreferencesPathSetValue(prefs SCPreferencesRef, path corefoundation.CFStringRef, value corefoundation.CFDictionaryRef) bool {
	result, callErr := TrySCPreferencesPathSetValue(prefs, path, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesRemoveValueSymbol uintptr
var _sCPreferencesRemoveValueErr error

// TrySCPreferencesRemoveValue is like [SCPreferencesRemoveValue] but returns an error
// instead of panicking if SCPreferencesRemoveValue is unavailable at run time.
func TrySCPreferencesRemoveValue(prefs SCPreferencesRef, key corefoundation.CFStringRef) (bool, error) {
	if _sCPreferencesRemoveValueSymbol == 0 {
		return false, symbolCallError("SCPreferencesRemoveValue", "10.1", _sCPreferencesRemoveValueErr)
	}
	_r1 := appleffi.Call2(_sCPreferencesRemoveValueSymbol, uintptr(prefs), uintptr(key))
	return byte(_r1) != 0, nil
}

// SCPreferencesRemoveValue removes the data associated with the specified preference key.
//
// It panics if SCPreferencesRemoveValue is unavailable at run time;
// use [TrySCPreferencesRemoveValue] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesRemoveValue(_:_:)
func SCPreferencesRemoveValue(prefs SCPreferencesRef, key corefoundation.CFStringRef) bool {
	result, callErr := TrySCPreferencesRemoveValue(prefs, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesScheduleWithRunLoopSymbol uintptr
var _sCPreferencesScheduleWithRunLoopErr error

// TrySCPreferencesScheduleWithRunLoop is like [SCPreferencesScheduleWithRunLoop] but returns an error
// instead of panicking if SCPreferencesScheduleWithRunLoop is unavailable at run time.
func TrySCPreferencesScheduleWithRunLoop(prefs SCPreferencesRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) (bool, error) {
	if _sCPreferencesScheduleWithRunLoopSymbol == 0 {
		return false, symbolCallError("SCPreferencesScheduleWithRunLoop", "10.4", _sCPreferencesScheduleWithRunLoopErr)
	}
	_r1 := appleffi.Call3(_sCPreferencesScheduleWithRunLoopSymbol, uintptr(prefs), uintptr(runLoop), uintptr(runLoopMode))
	return byte(_r1) != 0, nil
}

// SCPreferencesScheduleWithRunLoop schedules commit and apply notifications for the specified preferences session using the specified run loop and mode.
//
// It panics if SCPreferencesScheduleWithRunLoop is unavailable at run time;
// use [TrySCPreferencesScheduleWithRunLoop] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesScheduleWithRunLoop(_:_:_:)
func SCPreferencesScheduleWithRunLoop(prefs SCPreferencesRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) bool {
	result, callErr := TrySCPreferencesScheduleWithRunLoop(prefs, runLoop, runLoopMode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesSetCallback func(prefs SCPreferencesRef, callout SCPreferencesCallBack, context *SCPreferencesContext) bool
var _sCPreferencesSetCallbackErr error

// TrySCPreferencesSetCallback is like [SCPreferencesSetCallback] but returns an error
// instead of panicking if SCPreferencesSetCallback is unavailable at run time.
func TrySCPreferencesSetCallback(prefs SCPreferencesRef, callout SCPreferencesCallBack, context *SCPreferencesContext) (bool, error) {
	if _sCPreferencesSetCallback == nil {
		return false, symbolCallError("SCPreferencesSetCallback", "10.4", _sCPreferencesSetCallbackErr)
	}
	return _sCPreferencesSetCallback(prefs, callout, context), nil
}

// SCPreferencesSetCallback assigns the specified callback to the specified preferences session.
//
// It panics if SCPreferencesSetCallback is unavailable at run time;
// use [TrySCPreferencesSetCallback] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesSetCallback(_:_:_:)
func SCPreferencesSetCallback(prefs SCPreferencesRef, callout SCPreferencesCallBack, context *SCPreferencesContext) bool {
	result, callErr := TrySCPreferencesSetCallback(prefs, callout, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesSetComputerNameSymbol uintptr
var _sCPreferencesSetComputerNameErr error

// TrySCPreferencesSetComputerName is like [SCPreferencesSetComputerName] but returns an error
// instead of panicking if SCPreferencesSetComputerName is unavailable at run time.
func TrySCPreferencesSetComputerName(prefs SCPreferencesRef, name corefoundation.CFStringRef, nameEncoding uint32) (bool, error) {
	if _sCPreferencesSetComputerNameSymbol == 0 {
		return false, symbolCallError("SCPreferencesSetComputerName", "10.1", _sCPreferencesSetComputerNameErr)
	}
	_r1 := appleffi.Call3(_sCPreferencesSetComputerNameSymbol, uintptr(prefs), uintptr(name), uintptr(nameEncoding))
	return byte(_r1) != 0, nil
}

// SCPreferencesSetComputerName sets the computer name preference to the specified name.
//
// It panics if SCPreferencesSetComputerName is unavailable at run time;
// use [TrySCPreferencesSetComputerName] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesSetComputerName(_:_:_:)
func SCPreferencesSetComputerName(prefs SCPreferencesRef, name corefoundation.CFStringRef, nameEncoding uint32) bool {
	result, callErr := TrySCPreferencesSetComputerName(prefs, name, nameEncoding)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesSetDispatchQueue func(prefs SCPreferencesRef, queue uintptr) bool
var _sCPreferencesSetDispatchQueueErr error

// TrySCPreferencesSetDispatchQueue is like [SCPreferencesSetDispatchQueue] but returns an error
// instead of panicking if SCPreferencesSetDispatchQueue is unavailable at run time.
func TrySCPreferencesSetDispatchQueue(prefs SCPreferencesRef, queue dispatch.Queue) (bool, error) {
	if _sCPreferencesSetDispatchQueue == nil {
		return false, symbolCallError("SCPreferencesSetDispatchQueue", "10.6", _sCPreferencesSetDispatchQueueErr)
	}
	return _sCPreferencesSetDispatchQueue(prefs, uintptr(queue.Handle())), nil
}

// SCPreferencesSetDispatchQueue schedules commit and apply notifications for the specified preferences session using the specified dispatch queue.
//
// It panics if SCPreferencesSetDispatchQueue is unavailable at run time;
// use [TrySCPreferencesSetDispatchQueue] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesSetDispatchQueue(_:_:)
func SCPreferencesSetDispatchQueue(prefs SCPreferencesRef, queue dispatch.Queue) bool {
	result, callErr := TrySCPreferencesSetDispatchQueue(prefs, queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesSetLocalHostNameSymbol uintptr
var _sCPreferencesSetLocalHostNameErr error

// TrySCPreferencesSetLocalHostName is like [SCPreferencesSetLocalHostName] but returns an error
// instead of panicking if SCPreferencesSetLocalHostName is unavailable at run time.
func TrySCPreferencesSetLocalHostName(prefs SCPreferencesRef, name corefoundation.CFStringRef) (bool, error) {
	if _sCPreferencesSetLocalHostNameSymbol == 0 {
		return false, symbolCallError("SCPreferencesSetLocalHostName", "10.2", _sCPreferencesSetLocalHostNameErr)
	}
	_r1 := appleffi.Call2(_sCPreferencesSetLocalHostNameSymbol, uintptr(prefs), uintptr(name))
	return byte(_r1) != 0, nil
}

// SCPreferencesSetLocalHostName sets the local host name to the specified name.
//
// It panics if SCPreferencesSetLocalHostName is unavailable at run time;
// use [TrySCPreferencesSetLocalHostName] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesSetLocalHostName(_:_:)
func SCPreferencesSetLocalHostName(prefs SCPreferencesRef, name corefoundation.CFStringRef) bool {
	result, callErr := TrySCPreferencesSetLocalHostName(prefs, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesSetValueSymbol uintptr
var _sCPreferencesSetValueErr error

// TrySCPreferencesSetValue is like [SCPreferencesSetValue] but returns an error
// instead of panicking if SCPreferencesSetValue is unavailable at run time.
func TrySCPreferencesSetValue(prefs SCPreferencesRef, key corefoundation.CFStringRef, value corefoundation.CFPropertyListRef) (bool, error) {
	if _sCPreferencesSetValueSymbol == 0 {
		return false, symbolCallError("SCPreferencesSetValue", "10.1", _sCPreferencesSetValueErr)
	}
	_r1 := appleffi.Call3(_sCPreferencesSetValueSymbol, uintptr(prefs), uintptr(key), uintptr(value))
	return byte(_r1) != 0, nil
}

// SCPreferencesSetValue updates the data associated with the specified preference key with the specified value.
//
// It panics if SCPreferencesSetValue is unavailable at run time;
// use [TrySCPreferencesSetValue] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesSetValue(_:_:_:)
func SCPreferencesSetValue(prefs SCPreferencesRef, key corefoundation.CFStringRef, value corefoundation.CFPropertyListRef) bool {
	result, callErr := TrySCPreferencesSetValue(prefs, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesSynchronizeSymbol uintptr
var _sCPreferencesSynchronizeErr error

// TrySCPreferencesSynchronize is like [SCPreferencesSynchronize] but returns an error
// instead of panicking if SCPreferencesSynchronize is unavailable at run time.
func TrySCPreferencesSynchronize(prefs SCPreferencesRef) error {
	if _sCPreferencesSynchronizeSymbol == 0 {
		return symbolCallError("SCPreferencesSynchronize", "10.4", _sCPreferencesSynchronizeErr)
	}
	appleffi.Call1(_sCPreferencesSynchronizeSymbol, uintptr(prefs))
	return nil
}

// SCPreferencesSynchronize synchronizes accessed preferences with committed changes.
//
// It panics if SCPreferencesSynchronize is unavailable at run time;
// use [TrySCPreferencesSynchronize] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesSynchronize(_:)
func SCPreferencesSynchronize(prefs SCPreferencesRef) {
	if callErr := TrySCPreferencesSynchronize(prefs); callErr != nil {
		panic(callErr)
	}
}

var _sCPreferencesUnlockSymbol uintptr
var _sCPreferencesUnlockErr error

// TrySCPreferencesUnlock is like [SCPreferencesUnlock] but returns an error
// instead of panicking if SCPreferencesUnlock is unavailable at run time.
func TrySCPreferencesUnlock(prefs SCPreferencesRef) (bool, error) {
	if _sCPreferencesUnlockSymbol == 0 {
		return false, symbolCallError("SCPreferencesUnlock", "10.1", _sCPreferencesUnlockErr)
	}
	_r1 := appleffi.Call1(_sCPreferencesUnlockSymbol, uintptr(prefs))
	return byte(_r1) != 0, nil
}

// SCPreferencesUnlock releases exclusive access to the configuration preferences.
//
// It panics if SCPreferencesUnlock is unavailable at run time;
// use [TrySCPreferencesUnlock] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesUnlock(_:)
func SCPreferencesUnlock(prefs SCPreferencesRef) bool {
	result, callErr := TrySCPreferencesUnlock(prefs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCPreferencesUnscheduleFromRunLoopSymbol uintptr
var _sCPreferencesUnscheduleFromRunLoopErr error

// TrySCPreferencesUnscheduleFromRunLoop is like [SCPreferencesUnscheduleFromRunLoop] but returns an error
// instead of panicking if SCPreferencesUnscheduleFromRunLoop is unavailable at run time.
func TrySCPreferencesUnscheduleFromRunLoop(prefs SCPreferencesRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) (bool, error) {
	if _sCPreferencesUnscheduleFromRunLoopSymbol == 0 {
		return false, symbolCallError("SCPreferencesUnscheduleFromRunLoop", "10.4", _sCPreferencesUnscheduleFromRunLoopErr)
	}
	_r1 := appleffi.Call3(_sCPreferencesUnscheduleFromRunLoopSymbol, uintptr(prefs), uintptr(runLoop), uintptr(runLoopMode))
	return byte(_r1) != 0, nil
}

// SCPreferencesUnscheduleFromRunLoop unschedules commit and apply notifications for the specified preferences session from the specified run loop and mode.
//
// It panics if SCPreferencesUnscheduleFromRunLoop is unavailable at run time;
// use [TrySCPreferencesUnscheduleFromRunLoop] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCPreferencesUnscheduleFromRunLoop(_:_:_:)
func SCPreferencesUnscheduleFromRunLoop(prefs SCPreferencesRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) bool {
	result, callErr := TrySCPreferencesUnscheduleFromRunLoop(prefs, runLoop, runLoopMode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCVLANInterfaceCopyAllSymbol uintptr
var _sCVLANInterfaceCopyAllErr error

// TrySCVLANInterfaceCopyAll is like [SCVLANInterfaceCopyAll] but returns an error
// instead of panicking if SCVLANInterfaceCopyAll is unavailable at run time.
func TrySCVLANInterfaceCopyAll(prefs SCPreferencesRef) (corefoundation.CFArrayRef, error) {
	if _sCVLANInterfaceCopyAllSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCVLANInterfaceCopyAll", "10.5", _sCVLANInterfaceCopyAllErr)
	}
	_r1 := appleffi.Call1(_sCVLANInterfaceCopyAllSymbol, uintptr(prefs))
	return corefoundation.CFArrayRef(_r1), nil
}

// SCVLANInterfaceCopyAll returns all virtual LAN (VLAN) interfaces on the system.
//
// It panics if SCVLANInterfaceCopyAll is unavailable at run time;
// use [TrySCVLANInterfaceCopyAll] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCVLANInterfaceCopyAll(_:)
func SCVLANInterfaceCopyAll(prefs SCPreferencesRef) corefoundation.CFArrayRef {
	result, callErr := TrySCVLANInterfaceCopyAll(prefs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCVLANInterfaceCopyAvailablePhysicalInterfacesSymbol uintptr
var _sCVLANInterfaceCopyAvailablePhysicalInterfacesErr error

// TrySCVLANInterfaceCopyAvailablePhysicalInterfaces is like [SCVLANInterfaceCopyAvailablePhysicalInterfaces] but returns an error
// instead of panicking if SCVLANInterfaceCopyAvailablePhysicalInterfaces is unavailable at run time.
func TrySCVLANInterfaceCopyAvailablePhysicalInterfaces() (corefoundation.CFArrayRef, error) {
	if _sCVLANInterfaceCopyAvailablePhysicalInterfacesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("SCVLANInterfaceCopyAvailablePhysicalInterfaces", "10.5", _sCVLANInterfaceCopyAvailablePhysicalInterfacesErr)
	}
	_r1 := appleffi.Call0(_sCVLANInterfaceCopyAvailablePhysicalInterfacesSymbol)
	return corefoundation.CFArrayRef(_r1), nil
}

// SCVLANInterfaceCopyAvailablePhysicalInterfaces returns the network capable devices on the system that can be associated with a virtual LAN (VLAN) interface.
//
// It panics if SCVLANInterfaceCopyAvailablePhysicalInterfaces is unavailable at run time;
// use [TrySCVLANInterfaceCopyAvailablePhysicalInterfaces] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCVLANInterfaceCopyAvailablePhysicalInterfaces()
func SCVLANInterfaceCopyAvailablePhysicalInterfaces() corefoundation.CFArrayRef {
	result, callErr := TrySCVLANInterfaceCopyAvailablePhysicalInterfaces()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCVLANInterfaceCreateSymbol uintptr
var _sCVLANInterfaceCreateErr error

// TrySCVLANInterfaceCreate is like [SCVLANInterfaceCreate] but returns an error
// instead of panicking if SCVLANInterfaceCreate is unavailable at run time.
func TrySCVLANInterfaceCreate(prefs SCPreferencesRef, physical SCNetworkInterfaceRef, tag corefoundation.CFNumberRef) (SCVLANInterfaceRef, error) {
	if _sCVLANInterfaceCreateSymbol == 0 {
		return *new(SCVLANInterfaceRef), symbolCallError("SCVLANInterfaceCreate", "10.5", _sCVLANInterfaceCreateErr)
	}
	_r1 := appleffi.Call3(_sCVLANInterfaceCreateSymbol, uintptr(prefs), uintptr(physical), uintptr(tag))
	return SCVLANInterfaceRef(_r1), nil
}

// SCVLANInterfaceCreate creates a new virtual LAN (VLAN) interface.
//
// It panics if SCVLANInterfaceCreate is unavailable at run time;
// use [TrySCVLANInterfaceCreate] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCVLANInterfaceCreate(_:_:_:)
func SCVLANInterfaceCreate(prefs SCPreferencesRef, physical SCNetworkInterfaceRef, tag corefoundation.CFNumberRef) SCVLANInterfaceRef {
	result, callErr := TrySCVLANInterfaceCreate(prefs, physical, tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCVLANInterfaceGetOptionsSymbol uintptr
var _sCVLANInterfaceGetOptionsErr error

// TrySCVLANInterfaceGetOptions is like [SCVLANInterfaceGetOptions] but returns an error
// instead of panicking if SCVLANInterfaceGetOptions is unavailable at run time.
func TrySCVLANInterfaceGetOptions(vlan SCVLANInterfaceRef) (corefoundation.CFDictionaryRef, error) {
	if _sCVLANInterfaceGetOptionsSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("SCVLANInterfaceGetOptions", "10.5", _sCVLANInterfaceGetOptionsErr)
	}
	_r1 := appleffi.Call1(_sCVLANInterfaceGetOptionsSymbol, uintptr(vlan))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// SCVLANInterfaceGetOptions returns the configuration settings associated with the virtual LAN (VLAN) interface.
//
// It panics if SCVLANInterfaceGetOptions is unavailable at run time;
// use [TrySCVLANInterfaceGetOptions] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCVLANInterfaceGetOptions(_:)
func SCVLANInterfaceGetOptions(vlan SCVLANInterfaceRef) corefoundation.CFDictionaryRef {
	result, callErr := TrySCVLANInterfaceGetOptions(vlan)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCVLANInterfaceGetPhysicalInterfaceSymbol uintptr
var _sCVLANInterfaceGetPhysicalInterfaceErr error

// TrySCVLANInterfaceGetPhysicalInterface is like [SCVLANInterfaceGetPhysicalInterface] but returns an error
// instead of panicking if SCVLANInterfaceGetPhysicalInterface is unavailable at run time.
func TrySCVLANInterfaceGetPhysicalInterface(vlan SCVLANInterfaceRef) (SCNetworkInterfaceRef, error) {
	if _sCVLANInterfaceGetPhysicalInterfaceSymbol == 0 {
		return *new(SCNetworkInterfaceRef), symbolCallError("SCVLANInterfaceGetPhysicalInterface", "10.5", _sCVLANInterfaceGetPhysicalInterfaceErr)
	}
	_r1 := appleffi.Call1(_sCVLANInterfaceGetPhysicalInterfaceSymbol, uintptr(vlan))
	return SCNetworkInterfaceRef(_r1), nil
}

// SCVLANInterfaceGetPhysicalInterface returns the physical interface for the specified virtual LAN (VLAN) interface.
//
// It panics if SCVLANInterfaceGetPhysicalInterface is unavailable at run time;
// use [TrySCVLANInterfaceGetPhysicalInterface] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCVLANInterfaceGetPhysicalInterface(_:)
func SCVLANInterfaceGetPhysicalInterface(vlan SCVLANInterfaceRef) SCNetworkInterfaceRef {
	result, callErr := TrySCVLANInterfaceGetPhysicalInterface(vlan)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCVLANInterfaceGetTagSymbol uintptr
var _sCVLANInterfaceGetTagErr error

// TrySCVLANInterfaceGetTag is like [SCVLANInterfaceGetTag] but returns an error
// instead of panicking if SCVLANInterfaceGetTag is unavailable at run time.
func TrySCVLANInterfaceGetTag(vlan SCVLANInterfaceRef) (corefoundation.CFNumberRef, error) {
	if _sCVLANInterfaceGetTagSymbol == 0 {
		return *new(corefoundation.CFNumberRef), symbolCallError("SCVLANInterfaceGetTag", "10.5", _sCVLANInterfaceGetTagErr)
	}
	_r1 := appleffi.Call1(_sCVLANInterfaceGetTagSymbol, uintptr(vlan))
	return corefoundation.CFNumberRef(_r1), nil
}

// SCVLANInterfaceGetTag returns the tag for the specified virtual LAN (VLAN) interface.
//
// It panics if SCVLANInterfaceGetTag is unavailable at run time;
// use [TrySCVLANInterfaceGetTag] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCVLANInterfaceGetTag(_:)
func SCVLANInterfaceGetTag(vlan SCVLANInterfaceRef) corefoundation.CFNumberRef {
	result, callErr := TrySCVLANInterfaceGetTag(vlan)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCVLANInterfaceRemoveSymbol uintptr
var _sCVLANInterfaceRemoveErr error

// TrySCVLANInterfaceRemove is like [SCVLANInterfaceRemove] but returns an error
// instead of panicking if SCVLANInterfaceRemove is unavailable at run time.
func TrySCVLANInterfaceRemove(vlan SCVLANInterfaceRef) (bool, error) {
	if _sCVLANInterfaceRemoveSymbol == 0 {
		return false, symbolCallError("SCVLANInterfaceRemove", "10.5", _sCVLANInterfaceRemoveErr)
	}
	_r1 := appleffi.Call1(_sCVLANInterfaceRemoveSymbol, uintptr(vlan))
	return byte(_r1) != 0, nil
}

// SCVLANInterfaceRemove removes the virtual LAN (VLAN) interface from the configuration.
//
// It panics if SCVLANInterfaceRemove is unavailable at run time;
// use [TrySCVLANInterfaceRemove] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCVLANInterfaceRemove(_:)
func SCVLANInterfaceRemove(vlan SCVLANInterfaceRef) bool {
	result, callErr := TrySCVLANInterfaceRemove(vlan)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCVLANInterfaceSetLocalizedDisplayNameSymbol uintptr
var _sCVLANInterfaceSetLocalizedDisplayNameErr error

// TrySCVLANInterfaceSetLocalizedDisplayName is like [SCVLANInterfaceSetLocalizedDisplayName] but returns an error
// instead of panicking if SCVLANInterfaceSetLocalizedDisplayName is unavailable at run time.
func TrySCVLANInterfaceSetLocalizedDisplayName(vlan SCVLANInterfaceRef, newName corefoundation.CFStringRef) (bool, error) {
	if _sCVLANInterfaceSetLocalizedDisplayNameSymbol == 0 {
		return false, symbolCallError("SCVLANInterfaceSetLocalizedDisplayName", "10.5", _sCVLANInterfaceSetLocalizedDisplayNameErr)
	}
	_r1 := appleffi.Call2(_sCVLANInterfaceSetLocalizedDisplayNameSymbol, uintptr(vlan), uintptr(newName))
	return byte(_r1) != 0, nil
}

// SCVLANInterfaceSetLocalizedDisplayName sets the localized display name for the specified virtual LAN (VLAN) interface.
//
// It panics if SCVLANInterfaceSetLocalizedDisplayName is unavailable at run time;
// use [TrySCVLANInterfaceSetLocalizedDisplayName] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCVLANInterfaceSetLocalizedDisplayName(_:_:)
func SCVLANInterfaceSetLocalizedDisplayName(vlan SCVLANInterfaceRef, newName corefoundation.CFStringRef) bool {
	result, callErr := TrySCVLANInterfaceSetLocalizedDisplayName(vlan, newName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCVLANInterfaceSetOptionsSymbol uintptr
var _sCVLANInterfaceSetOptionsErr error

// TrySCVLANInterfaceSetOptions is like [SCVLANInterfaceSetOptions] but returns an error
// instead of panicking if SCVLANInterfaceSetOptions is unavailable at run time.
func TrySCVLANInterfaceSetOptions(vlan SCVLANInterfaceRef, newOptions corefoundation.CFDictionaryRef) (bool, error) {
	if _sCVLANInterfaceSetOptionsSymbol == 0 {
		return false, symbolCallError("SCVLANInterfaceSetOptions", "10.5", _sCVLANInterfaceSetOptionsErr)
	}
	_r1 := appleffi.Call2(_sCVLANInterfaceSetOptionsSymbol, uintptr(vlan), uintptr(newOptions))
	return byte(_r1) != 0, nil
}

// SCVLANInterfaceSetOptions sets the specified configuration settings for the specified virtual LAN (VLAN) interface.
//
// It panics if SCVLANInterfaceSetOptions is unavailable at run time;
// use [TrySCVLANInterfaceSetOptions] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCVLANInterfaceSetOptions(_:_:)
func SCVLANInterfaceSetOptions(vlan SCVLANInterfaceRef, newOptions corefoundation.CFDictionaryRef) bool {
	result, callErr := TrySCVLANInterfaceSetOptions(vlan, newOptions)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _sCVLANInterfaceSetPhysicalInterfaceAndTagSymbol uintptr
var _sCVLANInterfaceSetPhysicalInterfaceAndTagErr error

// TrySCVLANInterfaceSetPhysicalInterfaceAndTag is like [SCVLANInterfaceSetPhysicalInterfaceAndTag] but returns an error
// instead of panicking if SCVLANInterfaceSetPhysicalInterfaceAndTag is unavailable at run time.
func TrySCVLANInterfaceSetPhysicalInterfaceAndTag(vlan SCVLANInterfaceRef, physical SCNetworkInterfaceRef, tag corefoundation.CFNumberRef) (bool, error) {
	if _sCVLANInterfaceSetPhysicalInterfaceAndTagSymbol == 0 {
		return false, symbolCallError("SCVLANInterfaceSetPhysicalInterfaceAndTag", "10.5", _sCVLANInterfaceSetPhysicalInterfaceAndTagErr)
	}
	_r1 := appleffi.Call3(_sCVLANInterfaceSetPhysicalInterfaceAndTagSymbol, uintptr(vlan), uintptr(physical), uintptr(tag))
	return byte(_r1) != 0, nil
}

// SCVLANInterfaceSetPhysicalInterfaceAndTag updates the specified virtual LAN (VLAN) interface with the specified information.
//
// It panics if SCVLANInterfaceSetPhysicalInterfaceAndTag is unavailable at run time;
// use [TrySCVLANInterfaceSetPhysicalInterfaceAndTag] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/SystemConfiguration/SCVLANInterfaceSetPhysicalInterfaceAndTag(_:_:_:)
func SCVLANInterfaceSetPhysicalInterfaceAndTag(vlan SCVLANInterfaceRef, physical SCNetworkInterfaceRef, tag corefoundation.CFNumberRef) bool {
	result, callErr := TrySCVLANInterfaceSetPhysicalInterfaceAndTag(vlan, physical, tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_cNCopySupportedInterfacesSymbol, &_cNCopySupportedInterfacesErr, frameworkHandle, "CNCopySupportedInterfaces", "10.8")
	registerSymbol(&_cNMarkPortalOfflineSymbol, &_cNMarkPortalOfflineErr, frameworkHandle, "CNMarkPortalOffline", "10.8")
	registerSymbol(&_cNMarkPortalOnlineSymbol, &_cNMarkPortalOnlineErr, frameworkHandle, "CNMarkPortalOnline", "10.8")
	registerSymbol(&_cNSetSupportedSSIDsSymbol, &_cNSetSupportedSSIDsErr, frameworkHandle, "CNSetSupportedSSIDs", "10.8")
	registerSymbol(&_dHCPClientPreferencesCopyApplicationOptionsSymbol, &_dHCPClientPreferencesCopyApplicationOptionsErr, frameworkHandle, "DHCPClientPreferencesCopyApplicationOptions", "10.1")
	registerFunc(&_dHCPClientPreferencesSetApplicationOptions, &_dHCPClientPreferencesSetApplicationOptionsErr, frameworkHandle, "DHCPClientPreferencesSetApplicationOptions", "10.1")
	registerSymbol(&_dHCPInfoGetLeaseExpirationTimeSymbol, &_dHCPInfoGetLeaseExpirationTimeErr, frameworkHandle, "DHCPInfoGetLeaseExpirationTime", "10.8")
	registerSymbol(&_dHCPInfoGetLeaseStartTimeSymbol, &_dHCPInfoGetLeaseStartTimeErr, frameworkHandle, "DHCPInfoGetLeaseStartTime", "10.1")
	registerSymbol(&_dHCPInfoGetOptionDataSymbol, &_dHCPInfoGetOptionDataErr, frameworkHandle, "DHCPInfoGetOptionData", "10.1")
	registerSymbol(&_sCBondInterfaceCopyAllSymbol, &_sCBondInterfaceCopyAllErr, frameworkHandle, "SCBondInterfaceCopyAll", "10.5")
	registerSymbol(&_sCBondInterfaceCopyAvailableMemberInterfacesSymbol, &_sCBondInterfaceCopyAvailableMemberInterfacesErr, frameworkHandle, "SCBondInterfaceCopyAvailableMemberInterfaces", "10.5")
	registerSymbol(&_sCBondInterfaceCopyStatusSymbol, &_sCBondInterfaceCopyStatusErr, frameworkHandle, "SCBondInterfaceCopyStatus", "10.5")
	registerSymbol(&_sCBondInterfaceCreateSymbol, &_sCBondInterfaceCreateErr, frameworkHandle, "SCBondInterfaceCreate", "10.5")
	registerSymbol(&_sCBondInterfaceGetMemberInterfacesSymbol, &_sCBondInterfaceGetMemberInterfacesErr, frameworkHandle, "SCBondInterfaceGetMemberInterfaces", "10.5")
	registerSymbol(&_sCBondInterfaceGetOptionsSymbol, &_sCBondInterfaceGetOptionsErr, frameworkHandle, "SCBondInterfaceGetOptions", "10.5")
	registerSymbol(&_sCBondInterfaceRemoveSymbol, &_sCBondInterfaceRemoveErr, frameworkHandle, "SCBondInterfaceRemove", "10.5")
	registerSymbol(&_sCBondInterfaceSetLocalizedDisplayNameSymbol, &_sCBondInterfaceSetLocalizedDisplayNameErr, frameworkHandle, "SCBondInterfaceSetLocalizedDisplayName", "10.5")
	registerSymbol(&_sCBondInterfaceSetMemberInterfacesSymbol, &_sCBondInterfaceSetMemberInterfacesErr, frameworkHandle, "SCBondInterfaceSetMemberInterfaces", "10.5")
	registerSymbol(&_sCBondInterfaceSetOptionsSymbol, &_sCBondInterfaceSetOptionsErr, frameworkHandle, "SCBondInterfaceSetOptions", "10.5")
	registerSymbol(&_sCBondStatusGetInterfaceStatusSymbol, &_sCBondStatusGetInterfaceStatusErr, frameworkHandle, "SCBondStatusGetInterfaceStatus", "10.5")
	registerSymbol(&_sCBondStatusGetMemberInterfacesSymbol, &_sCBondStatusGetMemberInterfacesErr, frameworkHandle, "SCBondStatusGetMemberInterfaces", "10.5")
	registerSymbol(&_sCBondStatusGetTypeIDSymbol, &_sCBondStatusGetTypeIDErr, frameworkHandle, "SCBondStatusGetTypeID", "10.5")
	registerSymbol(&_sCCopyLastErrorSymbol, &_sCCopyLastErrorErr, frameworkHandle, "SCCopyLastError", "10.5")
	registerSymbol(&_sCDynamicStoreAddTemporaryValueSymbol, &_sCDynamicStoreAddTemporaryValueErr, frameworkHandle, "SCDynamicStoreAddTemporaryValue", "10.1")
	registerSymbol(&_sCDynamicStoreAddValueSymbol, &_sCDynamicStoreAddValueErr, frameworkHandle, "SCDynamicStoreAddValue", "10.1")
	registerSymbol(&_sCDynamicStoreCopyComputerNameSymbol, &_sCDynamicStoreCopyComputerNameErr, frameworkHandle, "SCDynamicStoreCopyComputerName", "10.1")
	registerSymbol(&_sCDynamicStoreCopyConsoleUserSymbol, &_sCDynamicStoreCopyConsoleUserErr, frameworkHandle, "SCDynamicStoreCopyConsoleUser", "10.1")
	registerSymbol(&_sCDynamicStoreCopyDHCPInfoSymbol, &_sCDynamicStoreCopyDHCPInfoErr, frameworkHandle, "SCDynamicStoreCopyDHCPInfo", "10.1")
	registerSymbol(&_sCDynamicStoreCopyKeyListSymbol, &_sCDynamicStoreCopyKeyListErr, frameworkHandle, "SCDynamicStoreCopyKeyList", "10.1")
	registerSymbol(&_sCDynamicStoreCopyLocalHostNameSymbol, &_sCDynamicStoreCopyLocalHostNameErr, frameworkHandle, "SCDynamicStoreCopyLocalHostName", "10.1")
	registerSymbol(&_sCDynamicStoreCopyLocationSymbol, &_sCDynamicStoreCopyLocationErr, frameworkHandle, "SCDynamicStoreCopyLocation", "10.1")
	registerSymbol(&_sCDynamicStoreCopyMultipleSymbol, &_sCDynamicStoreCopyMultipleErr, frameworkHandle, "SCDynamicStoreCopyMultiple", "10.1")
	registerSymbol(&_sCDynamicStoreCopyNotifiedKeysSymbol, &_sCDynamicStoreCopyNotifiedKeysErr, frameworkHandle, "SCDynamicStoreCopyNotifiedKeys", "10.1")
	registerSymbol(&_sCDynamicStoreCopyProxiesSymbol, &_sCDynamicStoreCopyProxiesErr, frameworkHandle, "SCDynamicStoreCopyProxies", "10.1")
	registerSymbol(&_sCDynamicStoreCopyValueSymbol, &_sCDynamicStoreCopyValueErr, frameworkHandle, "SCDynamicStoreCopyValue", "10.1")
	registerFunc(&_sCDynamicStoreCreate, &_sCDynamicStoreCreateErr, frameworkHandle, "SCDynamicStoreCreate", "10.1")
	registerSymbol(&_sCDynamicStoreCreateRunLoopSourceSymbol, &_sCDynamicStoreCreateRunLoopSourceErr, frameworkHandle, "SCDynamicStoreCreateRunLoopSource", "10.1")
	registerFunc(&_sCDynamicStoreCreateWithOptions, &_sCDynamicStoreCreateWithOptionsErr, frameworkHandle, "SCDynamicStoreCreateWithOptions", "10.4")
	registerSymbol(&_sCDynamicStoreGetTypeIDSymbol, &_sCDynamicStoreGetTypeIDErr, frameworkHandle, "SCDynamicStoreGetTypeID", "10.1")
	registerSymbol(&_sCDynamicStoreKeyCreateComputerNameSymbol, &_sCDynamicStoreKeyCreateComputerNameErr, frameworkHandle, "SCDynamicStoreKeyCreateComputerName", "10.1")
	registerSymbol(&_sCDynamicStoreKeyCreateConsoleUserSymbol, &_sCDynamicStoreKeyCreateConsoleUserErr, frameworkHandle, "SCDynamicStoreKeyCreateConsoleUser", "10.1")
	registerSymbol(&_sCDynamicStoreKeyCreateHostNamesSymbol, &_sCDynamicStoreKeyCreateHostNamesErr, frameworkHandle, "SCDynamicStoreKeyCreateHostNames", "10.2")
	registerSymbol(&_sCDynamicStoreKeyCreateLocationSymbol, &_sCDynamicStoreKeyCreateLocationErr, frameworkHandle, "SCDynamicStoreKeyCreateLocation", "10.2")
	registerSymbol(&_sCDynamicStoreKeyCreateNetworkGlobalEntitySymbol, &_sCDynamicStoreKeyCreateNetworkGlobalEntityErr, frameworkHandle, "SCDynamicStoreKeyCreateNetworkGlobalEntity", "10.1")
	registerSymbol(&_sCDynamicStoreKeyCreateNetworkInterfaceSymbol, &_sCDynamicStoreKeyCreateNetworkInterfaceErr, frameworkHandle, "SCDynamicStoreKeyCreateNetworkInterface", "10.1")
	registerSymbol(&_sCDynamicStoreKeyCreateNetworkInterfaceEntitySymbol, &_sCDynamicStoreKeyCreateNetworkInterfaceEntityErr, frameworkHandle, "SCDynamicStoreKeyCreateNetworkInterfaceEntity", "10.1")
	registerSymbol(&_sCDynamicStoreKeyCreateNetworkServiceEntitySymbol, &_sCDynamicStoreKeyCreateNetworkServiceEntityErr, frameworkHandle, "SCDynamicStoreKeyCreateNetworkServiceEntity", "10.1")
	registerSymbol(&_sCDynamicStoreKeyCreateProxiesSymbol, &_sCDynamicStoreKeyCreateProxiesErr, frameworkHandle, "SCDynamicStoreKeyCreateProxies", "10.1")
	registerSymbol(&_sCDynamicStoreNotifyValueSymbol, &_sCDynamicStoreNotifyValueErr, frameworkHandle, "SCDynamicStoreNotifyValue", "10.1")
	registerSymbol(&_sCDynamicStoreRemoveValueSymbol, &_sCDynamicStoreRemoveValueErr, frameworkHandle, "SCDynamicStoreRemoveValue", "10.1")
	registerFunc(&_sCDynamicStoreSetDispatchQueue, &_sCDynamicStoreSetDispatchQueueErr, frameworkHandle, "SCDynamicStoreSetDispatchQueue", "10.6")
	registerSymbol(&_sCDynamicStoreSetMultipleSymbol, &_sCDynamicStoreSetMultipleErr, frameworkHandle, "SCDynamicStoreSetMultiple", "10.1")
	registerSymbol(&_sCDynamicStoreSetNotificationKeysSymbol, &_sCDynamicStoreSetNotificationKeysErr, frameworkHandle, "SCDynamicStoreSetNotificationKeys", "10.1")
	registerSymbol(&_sCDynamicStoreSetValueSymbol, &_sCDynamicStoreSetValueErr, frameworkHandle, "SCDynamicStoreSetValue", "10.1")
	registerSymbol(&_sCErrorSymbol, &_sCErrorErr, frameworkHandle, "SCError", "10.1")
	registerSymbol(&_sCErrorStringSymbol, &_sCErrorStringErr, frameworkHandle, "SCErrorString", "10.1")
	registerSymbol(&_sCNetworkCheckReachabilityByAddressSymbol, &_sCNetworkCheckReachabilityByAddressErr, frameworkHandle, "SCNetworkCheckReachabilityByAddress", "10.1")
	registerFunc(&_sCNetworkCheckReachabilityByName, &_sCNetworkCheckReachabilityByNameErr, frameworkHandle, "SCNetworkCheckReachabilityByName", "10.1")
	registerSymbol(&_sCNetworkConnectionCopyExtendedStatusSymbol, &_sCNetworkConnectionCopyExtendedStatusErr, frameworkHandle, "SCNetworkConnectionCopyExtendedStatus", "10.3")
	registerSymbol(&_sCNetworkConnectionCopyServiceIDSymbol, &_sCNetworkConnectionCopyServiceIDErr, frameworkHandle, "SCNetworkConnectionCopyServiceID", "10.3")
	registerSymbol(&_sCNetworkConnectionCopyStatisticsSymbol, &_sCNetworkConnectionCopyStatisticsErr, frameworkHandle, "SCNetworkConnectionCopyStatistics", "10.3")
	registerSymbol(&_sCNetworkConnectionCopyUserOptionsSymbol, &_sCNetworkConnectionCopyUserOptionsErr, frameworkHandle, "SCNetworkConnectionCopyUserOptions", "10.3")
	registerSymbol(&_sCNetworkConnectionCopyUserPreferencesSymbol, &_sCNetworkConnectionCopyUserPreferencesErr, frameworkHandle, "SCNetworkConnectionCopyUserPreferences", "10.3")
	registerFunc(&_sCNetworkConnectionCreateWithServiceID, &_sCNetworkConnectionCreateWithServiceIDErr, frameworkHandle, "SCNetworkConnectionCreateWithServiceID", "10.3")
	registerSymbol(&_sCNetworkConnectionGetStatusSymbol, &_sCNetworkConnectionGetStatusErr, frameworkHandle, "SCNetworkConnectionGetStatus", "10.3")
	registerSymbol(&_sCNetworkConnectionGetTypeIDSymbol, &_sCNetworkConnectionGetTypeIDErr, frameworkHandle, "SCNetworkConnectionGetTypeID", "10.3")
	registerSymbol(&_sCNetworkConnectionScheduleWithRunLoopSymbol, &_sCNetworkConnectionScheduleWithRunLoopErr, frameworkHandle, "SCNetworkConnectionScheduleWithRunLoop", "10.3")
	registerFunc(&_sCNetworkConnectionSetDispatchQueue, &_sCNetworkConnectionSetDispatchQueueErr, frameworkHandle, "SCNetworkConnectionSetDispatchQueue", "10.6")
	registerSymbol(&_sCNetworkConnectionStartSymbol, &_sCNetworkConnectionStartErr, frameworkHandle, "SCNetworkConnectionStart", "10.3")
	registerSymbol(&_sCNetworkConnectionStopSymbol, &_sCNetworkConnectionStopErr, frameworkHandle, "SCNetworkConnectionStop", "10.3")
	registerSymbol(&_sCNetworkConnectionUnscheduleFromRunLoopSymbol, &_sCNetworkConnectionUnscheduleFromRunLoopErr, frameworkHandle, "SCNetworkConnectionUnscheduleFromRunLoop", "10.3")
	registerSymbol(&_sCNetworkInterfaceCopyAllSymbol, &_sCNetworkInterfaceCopyAllErr, frameworkHandle, "SCNetworkInterfaceCopyAll", "10.4")
	registerSymbol(&_sCNetworkInterfaceCopyMTUSymbol, &_sCNetworkInterfaceCopyMTUErr, frameworkHandle, "SCNetworkInterfaceCopyMTU", "10.5")
	registerSymbol(&_sCNetworkInterfaceCopyMediaOptionsSymbol, &_sCNetworkInterfaceCopyMediaOptionsErr, frameworkHandle, "SCNetworkInterfaceCopyMediaOptions", "10.5")
	registerSymbol(&_sCNetworkInterfaceCopyMediaSubTypeOptionsSymbol, &_sCNetworkInterfaceCopyMediaSubTypeOptionsErr, frameworkHandle, "SCNetworkInterfaceCopyMediaSubTypeOptions", "10.5")
	registerSymbol(&_sCNetworkInterfaceCopyMediaSubTypesSymbol, &_sCNetworkInterfaceCopyMediaSubTypesErr, frameworkHandle, "SCNetworkInterfaceCopyMediaSubTypes", "10.5")
	registerSymbol(&_sCNetworkInterfaceCreateWithInterfaceSymbol, &_sCNetworkInterfaceCreateWithInterfaceErr, frameworkHandle, "SCNetworkInterfaceCreateWithInterface", "10.4")
	registerSymbol(&_sCNetworkInterfaceForceConfigurationRefreshSymbol, &_sCNetworkInterfaceForceConfigurationRefreshErr, frameworkHandle, "SCNetworkInterfaceForceConfigurationRefresh", "10.5")
	registerSymbol(&_sCNetworkInterfaceGetBSDNameSymbol, &_sCNetworkInterfaceGetBSDNameErr, frameworkHandle, "SCNetworkInterfaceGetBSDName", "10.4")
	registerSymbol(&_sCNetworkInterfaceGetConfigurationSymbol, &_sCNetworkInterfaceGetConfigurationErr, frameworkHandle, "SCNetworkInterfaceGetConfiguration", "10.4")
	registerSymbol(&_sCNetworkInterfaceGetExtendedConfigurationSymbol, &_sCNetworkInterfaceGetExtendedConfigurationErr, frameworkHandle, "SCNetworkInterfaceGetExtendedConfiguration", "10.5")
	registerSymbol(&_sCNetworkInterfaceGetHardwareAddressStringSymbol, &_sCNetworkInterfaceGetHardwareAddressStringErr, frameworkHandle, "SCNetworkInterfaceGetHardwareAddressString", "10.4")
	registerSymbol(&_sCNetworkInterfaceGetInterfaceSymbol, &_sCNetworkInterfaceGetInterfaceErr, frameworkHandle, "SCNetworkInterfaceGetInterface", "10.4")
	registerSymbol(&_sCNetworkInterfaceGetInterfaceTypeSymbol, &_sCNetworkInterfaceGetInterfaceTypeErr, frameworkHandle, "SCNetworkInterfaceGetInterfaceType", "10.4")
	registerSymbol(&_sCNetworkInterfaceGetLocalizedDisplayNameSymbol, &_sCNetworkInterfaceGetLocalizedDisplayNameErr, frameworkHandle, "SCNetworkInterfaceGetLocalizedDisplayName", "10.4")
	registerSymbol(&_sCNetworkInterfaceGetSupportedInterfaceTypesSymbol, &_sCNetworkInterfaceGetSupportedInterfaceTypesErr, frameworkHandle, "SCNetworkInterfaceGetSupportedInterfaceTypes", "10.4")
	registerSymbol(&_sCNetworkInterfaceGetSupportedProtocolTypesSymbol, &_sCNetworkInterfaceGetSupportedProtocolTypesErr, frameworkHandle, "SCNetworkInterfaceGetSupportedProtocolTypes", "10.4")
	registerSymbol(&_sCNetworkInterfaceGetTypeIDSymbol, &_sCNetworkInterfaceGetTypeIDErr, frameworkHandle, "SCNetworkInterfaceGetTypeID", "10.4")
	registerSymbol(&_sCNetworkInterfaceRefreshConfigurationSymbol, &_sCNetworkInterfaceRefreshConfigurationErr, frameworkHandle, "SCNetworkInterfaceRefreshConfiguration", "10.1")
	registerSymbol(&_sCNetworkInterfaceSetConfigurationSymbol, &_sCNetworkInterfaceSetConfigurationErr, frameworkHandle, "SCNetworkInterfaceSetConfiguration", "10.4")
	registerSymbol(&_sCNetworkInterfaceSetExtendedConfigurationSymbol, &_sCNetworkInterfaceSetExtendedConfigurationErr, frameworkHandle, "SCNetworkInterfaceSetExtendedConfiguration", "10.5")
	registerSymbol(&_sCNetworkInterfaceSetMTUSymbol, &_sCNetworkInterfaceSetMTUErr, frameworkHandle, "SCNetworkInterfaceSetMTU", "10.5")
	registerSymbol(&_sCNetworkInterfaceSetMediaOptionsSymbol, &_sCNetworkInterfaceSetMediaOptionsErr, frameworkHandle, "SCNetworkInterfaceSetMediaOptions", "10.5")
	registerSymbol(&_sCNetworkProtocolGetConfigurationSymbol, &_sCNetworkProtocolGetConfigurationErr, frameworkHandle, "SCNetworkProtocolGetConfiguration", "10.4")
	registerSymbol(&_sCNetworkProtocolGetEnabledSymbol, &_sCNetworkProtocolGetEnabledErr, frameworkHandle, "SCNetworkProtocolGetEnabled", "10.4")
	registerSymbol(&_sCNetworkProtocolGetProtocolTypeSymbol, &_sCNetworkProtocolGetProtocolTypeErr, frameworkHandle, "SCNetworkProtocolGetProtocolType", "10.4")
	registerSymbol(&_sCNetworkProtocolGetTypeIDSymbol, &_sCNetworkProtocolGetTypeIDErr, frameworkHandle, "SCNetworkProtocolGetTypeID", "10.4")
	registerSymbol(&_sCNetworkProtocolSetConfigurationSymbol, &_sCNetworkProtocolSetConfigurationErr, frameworkHandle, "SCNetworkProtocolSetConfiguration", "10.4")
	registerSymbol(&_sCNetworkProtocolSetEnabledSymbol, &_sCNetworkProtocolSetEnabledErr, frameworkHandle, "SCNetworkProtocolSetEnabled", "10.4")
	registerSymbol(&_sCNetworkReachabilityCreateWithAddressSymbol, &_sCNetworkReachabilityCreateWithAddressErr, frameworkHandle, "SCNetworkReachabilityCreateWithAddress", "10.3")
	registerSymbol(&_sCNetworkReachabilityCreateWithAddressPairSymbol, &_sCNetworkReachabilityCreateWithAddressPairErr, frameworkHandle, "SCNetworkReachabilityCreateWithAddressPair", "10.3")
	registerFunc(&_sCNetworkReachabilityCreateWithName, &_sCNetworkReachabilityCreateWithNameErr, frameworkHandle, "SCNetworkReachabilityCreateWithName", "10.3")
	registerSymbol(&_sCNetworkReachabilityGetFlagsSymbol, &_sCNetworkReachabilityGetFlagsErr, frameworkHandle, "SCNetworkReachabilityGetFlags", "10.3")
	registerSymbol(&_sCNetworkReachabilityGetTypeIDSymbol, &_sCNetworkReachabilityGetTypeIDErr, frameworkHandle, "SCNetworkReachabilityGetTypeID", "10.3")
	registerSymbol(&_sCNetworkReachabilityScheduleWithRunLoopSymbol, &_sCNetworkReachabilityScheduleWithRunLoopErr, frameworkHandle, "SCNetworkReachabilityScheduleWithRunLoop", "10.3")
	registerFunc(&_sCNetworkReachabilitySetCallback, &_sCNetworkReachabilitySetCallbackErr, frameworkHandle, "SCNetworkReachabilitySetCallback", "10.3")
	registerFunc(&_sCNetworkReachabilitySetDispatchQueue, &_sCNetworkReachabilitySetDispatchQueueErr, frameworkHandle, "SCNetworkReachabilitySetDispatchQueue", "10.6")
	registerSymbol(&_sCNetworkReachabilityUnscheduleFromRunLoopSymbol, &_sCNetworkReachabilityUnscheduleFromRunLoopErr, frameworkHandle, "SCNetworkReachabilityUnscheduleFromRunLoop", "10.3")
	registerSymbol(&_sCNetworkServiceAddProtocolTypeSymbol, &_sCNetworkServiceAddProtocolTypeErr, frameworkHandle, "SCNetworkServiceAddProtocolType", "10.4")
	registerSymbol(&_sCNetworkServiceCopySymbol, &_sCNetworkServiceCopyErr, frameworkHandle, "SCNetworkServiceCopy", "10.4")
	registerSymbol(&_sCNetworkServiceCopyAllSymbol, &_sCNetworkServiceCopyAllErr, frameworkHandle, "SCNetworkServiceCopyAll", "10.4")
	registerSymbol(&_sCNetworkServiceCopyProtocolSymbol, &_sCNetworkServiceCopyProtocolErr, frameworkHandle, "SCNetworkServiceCopyProtocol", "10.4")
	registerSymbol(&_sCNetworkServiceCopyProtocolsSymbol, &_sCNetworkServiceCopyProtocolsErr, frameworkHandle, "SCNetworkServiceCopyProtocols", "10.4")
	registerSymbol(&_sCNetworkServiceCreateSymbol, &_sCNetworkServiceCreateErr, frameworkHandle, "SCNetworkServiceCreate", "10.4")
	registerSymbol(&_sCNetworkServiceEstablishDefaultConfigurationSymbol, &_sCNetworkServiceEstablishDefaultConfigurationErr, frameworkHandle, "SCNetworkServiceEstablishDefaultConfiguration", "10.5")
	registerSymbol(&_sCNetworkServiceGetEnabledSymbol, &_sCNetworkServiceGetEnabledErr, frameworkHandle, "SCNetworkServiceGetEnabled", "10.4")
	registerSymbol(&_sCNetworkServiceGetInterfaceSymbol, &_sCNetworkServiceGetInterfaceErr, frameworkHandle, "SCNetworkServiceGetInterface", "10.4")
	registerSymbol(&_sCNetworkServiceGetNameSymbol, &_sCNetworkServiceGetNameErr, frameworkHandle, "SCNetworkServiceGetName", "10.4")
	registerSymbol(&_sCNetworkServiceGetServiceIDSymbol, &_sCNetworkServiceGetServiceIDErr, frameworkHandle, "SCNetworkServiceGetServiceID", "10.4")
	registerSymbol(&_sCNetworkServiceGetTypeIDSymbol, &_sCNetworkServiceGetTypeIDErr, frameworkHandle, "SCNetworkServiceGetTypeID", "10.4")
	registerSymbol(&_sCNetworkServiceRemoveSymbol, &_sCNetworkServiceRemoveErr, frameworkHandle, "SCNetworkServiceRemove", "10.4")
	registerSymbol(&_sCNetworkServiceRemoveProtocolTypeSymbol, &_sCNetworkServiceRemoveProtocolTypeErr, frameworkHandle, "SCNetworkServiceRemoveProtocolType", "10.4")
	registerSymbol(&_sCNetworkServiceSetEnabledSymbol, &_sCNetworkServiceSetEnabledErr, frameworkHandle, "SCNetworkServiceSetEnabled", "10.4")
	registerSymbol(&_sCNetworkServiceSetNameSymbol, &_sCNetworkServiceSetNameErr, frameworkHandle, "SCNetworkServiceSetName", "10.4")
	registerSymbol(&_sCNetworkSetAddServiceSymbol, &_sCNetworkSetAddServiceErr, frameworkHandle, "SCNetworkSetAddService", "10.4")
	registerSymbol(&_sCNetworkSetContainsInterfaceSymbol, &_sCNetworkSetContainsInterfaceErr, frameworkHandle, "SCNetworkSetContainsInterface", "10.5")
	registerSymbol(&_sCNetworkSetCopySymbol, &_sCNetworkSetCopyErr, frameworkHandle, "SCNetworkSetCopy", "10.4")
	registerSymbol(&_sCNetworkSetCopyAllSymbol, &_sCNetworkSetCopyAllErr, frameworkHandle, "SCNetworkSetCopyAll", "10.4")
	registerSymbol(&_sCNetworkSetCopyCurrentSymbol, &_sCNetworkSetCopyCurrentErr, frameworkHandle, "SCNetworkSetCopyCurrent", "10.4")
	registerSymbol(&_sCNetworkSetCopyServicesSymbol, &_sCNetworkSetCopyServicesErr, frameworkHandle, "SCNetworkSetCopyServices", "10.4")
	registerSymbol(&_sCNetworkSetCreateSymbol, &_sCNetworkSetCreateErr, frameworkHandle, "SCNetworkSetCreate", "10.4")
	registerSymbol(&_sCNetworkSetGetNameSymbol, &_sCNetworkSetGetNameErr, frameworkHandle, "SCNetworkSetGetName", "10.4")
	registerSymbol(&_sCNetworkSetGetServiceOrderSymbol, &_sCNetworkSetGetServiceOrderErr, frameworkHandle, "SCNetworkSetGetServiceOrder", "10.4")
	registerSymbol(&_sCNetworkSetGetSetIDSymbol, &_sCNetworkSetGetSetIDErr, frameworkHandle, "SCNetworkSetGetSetID", "10.4")
	registerSymbol(&_sCNetworkSetGetTypeIDSymbol, &_sCNetworkSetGetTypeIDErr, frameworkHandle, "SCNetworkSetGetTypeID", "10.4")
	registerSymbol(&_sCNetworkSetRemoveSymbol, &_sCNetworkSetRemoveErr, frameworkHandle, "SCNetworkSetRemove", "10.4")
	registerSymbol(&_sCNetworkSetRemoveServiceSymbol, &_sCNetworkSetRemoveServiceErr, frameworkHandle, "SCNetworkSetRemoveService", "10.4")
	registerSymbol(&_sCNetworkSetSetCurrentSymbol, &_sCNetworkSetSetCurrentErr, frameworkHandle, "SCNetworkSetSetCurrent", "10.4")
	registerSymbol(&_sCNetworkSetSetNameSymbol, &_sCNetworkSetSetNameErr, frameworkHandle, "SCNetworkSetSetName", "10.4")
	registerSymbol(&_sCNetworkSetSetServiceOrderSymbol, &_sCNetworkSetSetServiceOrderErr, frameworkHandle, "SCNetworkSetSetServiceOrder", "10.4")
	registerSymbol(&_sCPreferencesAddValueSymbol, &_sCPreferencesAddValueErr, frameworkHandle, "SCPreferencesAddValue", "10.1")
	registerSymbol(&_sCPreferencesApplyChangesSymbol, &_sCPreferencesApplyChangesErr, frameworkHandle, "SCPreferencesApplyChanges", "10.1")
	registerSymbol(&_sCPreferencesCommitChangesSymbol, &_sCPreferencesCommitChangesErr, frameworkHandle, "SCPreferencesCommitChanges", "10.1")
	registerSymbol(&_sCPreferencesCopyKeyListSymbol, &_sCPreferencesCopyKeyListErr, frameworkHandle, "SCPreferencesCopyKeyList", "10.1")
	registerSymbol(&_sCPreferencesCreateSymbol, &_sCPreferencesCreateErr, frameworkHandle, "SCPreferencesCreate", "10.1")
	registerSymbol(&_sCPreferencesCreateWithAuthorizationSymbol, &_sCPreferencesCreateWithAuthorizationErr, frameworkHandle, "SCPreferencesCreateWithAuthorization", "10.5")
	registerSymbol(&_sCPreferencesGetSignatureSymbol, &_sCPreferencesGetSignatureErr, frameworkHandle, "SCPreferencesGetSignature", "10.1")
	registerSymbol(&_sCPreferencesGetTypeIDSymbol, &_sCPreferencesGetTypeIDErr, frameworkHandle, "SCPreferencesGetTypeID", "10.1")
	registerSymbol(&_sCPreferencesGetValueSymbol, &_sCPreferencesGetValueErr, frameworkHandle, "SCPreferencesGetValue", "10.1")
	registerSymbol(&_sCPreferencesLockSymbol, &_sCPreferencesLockErr, frameworkHandle, "SCPreferencesLock", "10.1")
	registerSymbol(&_sCPreferencesPathCreateUniqueChildSymbol, &_sCPreferencesPathCreateUniqueChildErr, frameworkHandle, "SCPreferencesPathCreateUniqueChild", "10.1")
	registerSymbol(&_sCPreferencesPathGetLinkSymbol, &_sCPreferencesPathGetLinkErr, frameworkHandle, "SCPreferencesPathGetLink", "10.1")
	registerSymbol(&_sCPreferencesPathGetValueSymbol, &_sCPreferencesPathGetValueErr, frameworkHandle, "SCPreferencesPathGetValue", "10.1")
	registerSymbol(&_sCPreferencesPathRemoveValueSymbol, &_sCPreferencesPathRemoveValueErr, frameworkHandle, "SCPreferencesPathRemoveValue", "10.1")
	registerSymbol(&_sCPreferencesPathSetLinkSymbol, &_sCPreferencesPathSetLinkErr, frameworkHandle, "SCPreferencesPathSetLink", "10.1")
	registerSymbol(&_sCPreferencesPathSetValueSymbol, &_sCPreferencesPathSetValueErr, frameworkHandle, "SCPreferencesPathSetValue", "10.1")
	registerSymbol(&_sCPreferencesRemoveValueSymbol, &_sCPreferencesRemoveValueErr, frameworkHandle, "SCPreferencesRemoveValue", "10.1")
	registerSymbol(&_sCPreferencesScheduleWithRunLoopSymbol, &_sCPreferencesScheduleWithRunLoopErr, frameworkHandle, "SCPreferencesScheduleWithRunLoop", "10.4")
	registerFunc(&_sCPreferencesSetCallback, &_sCPreferencesSetCallbackErr, frameworkHandle, "SCPreferencesSetCallback", "10.4")
	registerSymbol(&_sCPreferencesSetComputerNameSymbol, &_sCPreferencesSetComputerNameErr, frameworkHandle, "SCPreferencesSetComputerName", "10.1")
	registerFunc(&_sCPreferencesSetDispatchQueue, &_sCPreferencesSetDispatchQueueErr, frameworkHandle, "SCPreferencesSetDispatchQueue", "10.6")
	registerSymbol(&_sCPreferencesSetLocalHostNameSymbol, &_sCPreferencesSetLocalHostNameErr, frameworkHandle, "SCPreferencesSetLocalHostName", "10.2")
	registerSymbol(&_sCPreferencesSetValueSymbol, &_sCPreferencesSetValueErr, frameworkHandle, "SCPreferencesSetValue", "10.1")
	registerSymbol(&_sCPreferencesSynchronizeSymbol, &_sCPreferencesSynchronizeErr, frameworkHandle, "SCPreferencesSynchronize", "10.4")
	registerSymbol(&_sCPreferencesUnlockSymbol, &_sCPreferencesUnlockErr, frameworkHandle, "SCPreferencesUnlock", "10.1")
	registerSymbol(&_sCPreferencesUnscheduleFromRunLoopSymbol, &_sCPreferencesUnscheduleFromRunLoopErr, frameworkHandle, "SCPreferencesUnscheduleFromRunLoop", "10.4")
	registerSymbol(&_sCVLANInterfaceCopyAllSymbol, &_sCVLANInterfaceCopyAllErr, frameworkHandle, "SCVLANInterfaceCopyAll", "10.5")
	registerSymbol(&_sCVLANInterfaceCopyAvailablePhysicalInterfacesSymbol, &_sCVLANInterfaceCopyAvailablePhysicalInterfacesErr, frameworkHandle, "SCVLANInterfaceCopyAvailablePhysicalInterfaces", "10.5")
	registerSymbol(&_sCVLANInterfaceCreateSymbol, &_sCVLANInterfaceCreateErr, frameworkHandle, "SCVLANInterfaceCreate", "10.5")
	registerSymbol(&_sCVLANInterfaceGetOptionsSymbol, &_sCVLANInterfaceGetOptionsErr, frameworkHandle, "SCVLANInterfaceGetOptions", "10.5")
	registerSymbol(&_sCVLANInterfaceGetPhysicalInterfaceSymbol, &_sCVLANInterfaceGetPhysicalInterfaceErr, frameworkHandle, "SCVLANInterfaceGetPhysicalInterface", "10.5")
	registerSymbol(&_sCVLANInterfaceGetTagSymbol, &_sCVLANInterfaceGetTagErr, frameworkHandle, "SCVLANInterfaceGetTag", "10.5")
	registerSymbol(&_sCVLANInterfaceRemoveSymbol, &_sCVLANInterfaceRemoveErr, frameworkHandle, "SCVLANInterfaceRemove", "10.5")
	registerSymbol(&_sCVLANInterfaceSetLocalizedDisplayNameSymbol, &_sCVLANInterfaceSetLocalizedDisplayNameErr, frameworkHandle, "SCVLANInterfaceSetLocalizedDisplayName", "10.5")
	registerSymbol(&_sCVLANInterfaceSetOptionsSymbol, &_sCVLANInterfaceSetOptionsErr, frameworkHandle, "SCVLANInterfaceSetOptions", "10.5")
	registerSymbol(&_sCVLANInterfaceSetPhysicalInterfaceAndTagSymbol, &_sCVLANInterfaceSetPhysicalInterfaceAndTagErr, frameworkHandle, "SCVLANInterfaceSetPhysicalInterfaceAndTag", "10.5")
}
