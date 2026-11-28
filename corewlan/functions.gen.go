// Code generated from Apple documentation for CoreWLAN. DO NOT EDIT.

package corewlan

import (
	"fmt"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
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
		return fmt.Sprintf("CoreWLAN: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("CoreWLAN: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("CoreWLAN: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("CoreWLAN: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in CoreWLAN, whether or not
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
		return 0, fmt.Errorf("CoreWLAN: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// BindFunc binds the CoreWLAN symbol name into fptr, which must be a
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
			err = fmt.Errorf("CoreWLAN: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _cWKeychainCopyEAPIdentity func(ssidData corefoundation.CFDataRef, identity *security.SecIdentityRef) int32
var _cWKeychainCopyEAPIdentityErr error

// TryCWKeychainCopyEAPIdentity is like [CWKeychainCopyEAPIdentity] but returns an error
// instead of panicking if CWKeychainCopyEAPIdentity is unavailable at run time.
func TryCWKeychainCopyEAPIdentity(ssidData corefoundation.CFDataRef, identity *security.SecIdentityRef) (int32, error) {
	if _cWKeychainCopyEAPIdentity == nil {
		return 0, symbolCallError("CWKeychainCopyEAPIdentity", "10.7", _cWKeychainCopyEAPIdentityErr)
	}
	return _cWKeychainCopyEAPIdentity(ssidData, identity), nil
}

// CWKeychainCopyEAPIdentity finds and returns the identity stored for corresponding network with the specified SSID.
//
// It panics if CWKeychainCopyEAPIdentity is unavailable at run time;
// use [TryCWKeychainCopyEAPIdentity] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWKeychainCopyEAPIdentity
func CWKeychainCopyEAPIdentity(ssidData corefoundation.CFDataRef, identity *security.SecIdentityRef) int32 {
	result, callErr := TryCWKeychainCopyEAPIdentity(ssidData, identity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cWKeychainCopyEAPIdentityList func(list *corefoundation.CFArrayRef) int32
var _cWKeychainCopyEAPIdentityListErr error

// TryCWKeychainCopyEAPIdentityList is like [CWKeychainCopyEAPIdentityList] but returns an error
// instead of panicking if CWKeychainCopyEAPIdentityList is unavailable at run time.
func TryCWKeychainCopyEAPIdentityList(list *corefoundation.CFArrayRef) (int32, error) {
	if _cWKeychainCopyEAPIdentityList == nil {
		return 0, symbolCallError("CWKeychainCopyEAPIdentityList", "10.7", _cWKeychainCopyEAPIdentityListErr)
	}
	return _cWKeychainCopyEAPIdentityList(list), nil
}

// CWKeychainCopyEAPIdentityList finds and returns the available identities stored in the keychain.
//
// It panics if CWKeychainCopyEAPIdentityList is unavailable at run time;
// use [TryCWKeychainCopyEAPIdentityList] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWKeychainCopyEAPIdentityList(_:)
func CWKeychainCopyEAPIdentityList(list *corefoundation.CFArrayRef) int32 {
	result, callErr := TryCWKeychainCopyEAPIdentityList(list)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cWKeychainCopyEAPUsernameAndPassword func(ssidData corefoundation.CFDataRef, username *corefoundation.CFStringRef, password *corefoundation.CFStringRef) int32
var _cWKeychainCopyEAPUsernameAndPasswordErr error

// TryCWKeychainCopyEAPUsernameAndPassword is like [CWKeychainCopyEAPUsernameAndPassword] but returns an error
// instead of panicking if CWKeychainCopyEAPUsernameAndPassword is unavailable at run time.
func TryCWKeychainCopyEAPUsernameAndPassword(ssidData corefoundation.CFDataRef, username *corefoundation.CFStringRef, password *corefoundation.CFStringRef) (int32, error) {
	if _cWKeychainCopyEAPUsernameAndPassword == nil {
		return 0, symbolCallError("CWKeychainCopyEAPUsernameAndPassword", "10.7", _cWKeychainCopyEAPUsernameAndPasswordErr)
	}
	return _cWKeychainCopyEAPUsernameAndPassword(ssidData, username, password), nil
}

// CWKeychainCopyEAPUsernameAndPassword finds and returns the username and password stored for corresponding network with the specified SSID.
//
// It panics if CWKeychainCopyEAPUsernameAndPassword is unavailable at run time;
// use [TryCWKeychainCopyEAPUsernameAndPassword] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWKeychainCopyEAPUsernameAndPassword
func CWKeychainCopyEAPUsernameAndPassword(ssidData corefoundation.CFDataRef, username *corefoundation.CFStringRef, password *corefoundation.CFStringRef) int32 {
	result, callErr := TryCWKeychainCopyEAPUsernameAndPassword(ssidData, username, password)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cWKeychainCopyPassword func(ssidData corefoundation.CFDataRef, password *corefoundation.CFStringRef) int32
var _cWKeychainCopyPasswordErr error

// TryCWKeychainCopyPassword is like [CWKeychainCopyPassword] but returns an error
// instead of panicking if CWKeychainCopyPassword is unavailable at run time.
func TryCWKeychainCopyPassword(ssidData corefoundation.CFDataRef, password *corefoundation.CFStringRef) (int32, error) {
	if _cWKeychainCopyPassword == nil {
		return 0, symbolCallError("CWKeychainCopyPassword", "10.7", _cWKeychainCopyPasswordErr)
	}
	return _cWKeychainCopyPassword(ssidData, password), nil
}

// CWKeychainCopyPassword finds and returns the keychain password stored for the corresponding network with the specified SSID.
//
// It panics if CWKeychainCopyPassword is unavailable at run time;
// use [TryCWKeychainCopyPassword] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWKeychainCopyPassword
func CWKeychainCopyPassword(ssidData corefoundation.CFDataRef, password *corefoundation.CFStringRef) int32 {
	result, callErr := TryCWKeychainCopyPassword(ssidData, password)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cWKeychainCopyWiFiEAPIdentity func(domain CWKeychainDomain, ssid *foundation.NSData, identity *security.SecIdentityRef) int32
var _cWKeychainCopyWiFiEAPIdentityErr error

// TryCWKeychainCopyWiFiEAPIdentity is like [CWKeychainCopyWiFiEAPIdentity] but returns an error
// instead of panicking if CWKeychainCopyWiFiEAPIdentity is unavailable at run time.
func TryCWKeychainCopyWiFiEAPIdentity(domain CWKeychainDomain, ssid *foundation.NSData, identity *security.SecIdentityRef) (int32, error) {
	if _cWKeychainCopyWiFiEAPIdentity == nil {
		return 0, symbolCallError("CWKeychainCopyWiFiEAPIdentity", "10.9", _cWKeychainCopyWiFiEAPIdentityErr)
	}
	return _cWKeychainCopyWiFiEAPIdentity(domain, ssid, identity), nil
}

// CWKeychainCopyWiFiEAPIdentity finds and returns the identity stored for the SSID and keychain domain you specify.
//
// It panics if CWKeychainCopyWiFiEAPIdentity is unavailable at run time;
// use [TryCWKeychainCopyWiFiEAPIdentity] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWKeychainCopyWiFiEAPIdentity(_:_:_:)
func CWKeychainCopyWiFiEAPIdentity(domain CWKeychainDomain, ssid *foundation.NSData, identity *security.SecIdentityRef) int32 {
	result, callErr := TryCWKeychainCopyWiFiEAPIdentity(domain, ssid, identity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cWKeychainDeleteEAPUsernameAndPassword func(ssidData corefoundation.CFDataRef) int32
var _cWKeychainDeleteEAPUsernameAndPasswordErr error

// TryCWKeychainDeleteEAPUsernameAndPassword is like [CWKeychainDeleteEAPUsernameAndPassword] but returns an error
// instead of panicking if CWKeychainDeleteEAPUsernameAndPassword is unavailable at run time.
func TryCWKeychainDeleteEAPUsernameAndPassword(ssidData corefoundation.CFDataRef) (int32, error) {
	if _cWKeychainDeleteEAPUsernameAndPassword == nil {
		return 0, symbolCallError("CWKeychainDeleteEAPUsernameAndPassword", "10.7", _cWKeychainDeleteEAPUsernameAndPasswordErr)
	}
	return _cWKeychainDeleteEAPUsernameAndPassword(ssidData), nil
}

// CWKeychainDeleteEAPUsernameAndPassword deletes the keychain item containing the 802.1X username and password for the specified SSID.
//
// It panics if CWKeychainDeleteEAPUsernameAndPassword is unavailable at run time;
// use [TryCWKeychainDeleteEAPUsernameAndPassword] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWKeychainDeleteEAPUsernameAndPassword
func CWKeychainDeleteEAPUsernameAndPassword(ssidData corefoundation.CFDataRef) int32 {
	result, callErr := TryCWKeychainDeleteEAPUsernameAndPassword(ssidData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cWKeychainDeletePassword func(ssidData corefoundation.CFDataRef) int32
var _cWKeychainDeletePasswordErr error

// TryCWKeychainDeletePassword is like [CWKeychainDeletePassword] but returns an error
// instead of panicking if CWKeychainDeletePassword is unavailable at run time.
func TryCWKeychainDeletePassword(ssidData corefoundation.CFDataRef) (int32, error) {
	if _cWKeychainDeletePassword == nil {
		return 0, symbolCallError("CWKeychainDeletePassword", "10.7", _cWKeychainDeletePasswordErr)
	}
	return _cWKeychainDeletePassword(ssidData), nil
}

// CWKeychainDeletePassword deletes the network password for the specified SSID from the default keychain.
//
// It panics if CWKeychainDeletePassword is unavailable at run time;
// use [TryCWKeychainDeletePassword] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWKeychainDeletePassword
func CWKeychainDeletePassword(ssidData corefoundation.CFDataRef) int32 {
	result, callErr := TryCWKeychainDeletePassword(ssidData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cWKeychainDeleteWiFiEAPUsernameAndPassword func(domain CWKeychainDomain, ssid *foundation.NSData) int32
var _cWKeychainDeleteWiFiEAPUsernameAndPasswordErr error

// TryCWKeychainDeleteWiFiEAPUsernameAndPassword is like [CWKeychainDeleteWiFiEAPUsernameAndPassword] but returns an error
// instead of panicking if CWKeychainDeleteWiFiEAPUsernameAndPassword is unavailable at run time.
func TryCWKeychainDeleteWiFiEAPUsernameAndPassword(domain CWKeychainDomain, ssid *foundation.NSData) (int32, error) {
	if _cWKeychainDeleteWiFiEAPUsernameAndPassword == nil {
		return 0, symbolCallError("CWKeychainDeleteWiFiEAPUsernameAndPassword", "10.9", _cWKeychainDeleteWiFiEAPUsernameAndPasswordErr)
	}
	return _cWKeychainDeleteWiFiEAPUsernameAndPassword(domain, ssid), nil
}

// CWKeychainDeleteWiFiEAPUsernameAndPassword deletes the 802.1X username and password for the SSID and keychain domain you specify.
//
// It panics if CWKeychainDeleteWiFiEAPUsernameAndPassword is unavailable at run time;
// use [TryCWKeychainDeleteWiFiEAPUsernameAndPassword] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWKeychainDeleteWiFiEAPUsernameAndPassword(_:_:)
func CWKeychainDeleteWiFiEAPUsernameAndPassword(domain CWKeychainDomain, ssid *foundation.NSData) int32 {
	result, callErr := TryCWKeychainDeleteWiFiEAPUsernameAndPassword(domain, ssid)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cWKeychainDeleteWiFiPassword func(domain CWKeychainDomain, ssid *foundation.NSData) int32
var _cWKeychainDeleteWiFiPasswordErr error

// TryCWKeychainDeleteWiFiPassword is like [CWKeychainDeleteWiFiPassword] but returns an error
// instead of panicking if CWKeychainDeleteWiFiPassword is unavailable at run time.
func TryCWKeychainDeleteWiFiPassword(domain CWKeychainDomain, ssid *foundation.NSData) (int32, error) {
	if _cWKeychainDeleteWiFiPassword == nil {
		return 0, symbolCallError("CWKeychainDeleteWiFiPassword", "10.9", _cWKeychainDeleteWiFiPasswordErr)
	}
	return _cWKeychainDeleteWiFiPassword(domain, ssid), nil
}

// CWKeychainDeleteWiFiPassword deletes the password for the SSID and keychain domain you specify.
//
// It panics if CWKeychainDeleteWiFiPassword is unavailable at run time;
// use [TryCWKeychainDeleteWiFiPassword] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWKeychainDeleteWiFiPassword(_:_:)
func CWKeychainDeleteWiFiPassword(domain CWKeychainDomain, ssid *foundation.NSData) int32 {
	result, callErr := TryCWKeychainDeleteWiFiPassword(domain, ssid)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cWKeychainFindWiFiEAPUsernameAndPassword func(domain CWKeychainDomain, ssid *foundation.NSData, username foundation.NSString, password foundation.NSString) int32
var _cWKeychainFindWiFiEAPUsernameAndPasswordErr error

// TryCWKeychainFindWiFiEAPUsernameAndPassword is like [CWKeychainFindWiFiEAPUsernameAndPassword] but returns an error
// instead of panicking if CWKeychainFindWiFiEAPUsernameAndPassword is unavailable at run time.
func TryCWKeychainFindWiFiEAPUsernameAndPassword(domain CWKeychainDomain, ssid *foundation.NSData, username foundation.NSString, password foundation.NSString) (int32, error) {
	if _cWKeychainFindWiFiEAPUsernameAndPassword == nil {
		return 0, symbolCallError("CWKeychainFindWiFiEAPUsernameAndPassword", "10.9", _cWKeychainFindWiFiEAPUsernameAndPasswordErr)
	}
	return _cWKeychainFindWiFiEAPUsernameAndPassword(domain, ssid, username, password), nil
}

// CWKeychainFindWiFiEAPUsernameAndPassword finds and returns the 802.1X username and password stored for the SSID and keychain domain you specify.
//
// It panics if CWKeychainFindWiFiEAPUsernameAndPassword is unavailable at run time;
// use [TryCWKeychainFindWiFiEAPUsernameAndPassword] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWKeychainFindWiFiEAPUsernameAndPassword(_:_:_:_:)
func CWKeychainFindWiFiEAPUsernameAndPassword(domain CWKeychainDomain, ssid *foundation.NSData, username foundation.NSString, password foundation.NSString) int32 {
	result, callErr := TryCWKeychainFindWiFiEAPUsernameAndPassword(domain, ssid, username, password)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cWKeychainFindWiFiPassword func(domain CWKeychainDomain, ssid *foundation.NSData, password foundation.NSString) int32
var _cWKeychainFindWiFiPasswordErr error

// TryCWKeychainFindWiFiPassword is like [CWKeychainFindWiFiPassword] but returns an error
// instead of panicking if CWKeychainFindWiFiPassword is unavailable at run time.
func TryCWKeychainFindWiFiPassword(domain CWKeychainDomain, ssid *foundation.NSData, password foundation.NSString) (int32, error) {
	if _cWKeychainFindWiFiPassword == nil {
		return 0, symbolCallError("CWKeychainFindWiFiPassword", "10.9", _cWKeychainFindWiFiPasswordErr)
	}
	return _cWKeychainFindWiFiPassword(domain, ssid, password), nil
}

// CWKeychainFindWiFiPassword finds and returns, by reference, the password for the SSID and keychain domain you specify.
//
// It panics if CWKeychainFindWiFiPassword is unavailable at run time;
// use [TryCWKeychainFindWiFiPassword] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWKeychainFindWiFiPassword(_:_:_:)
func CWKeychainFindWiFiPassword(domain CWKeychainDomain, ssid *foundation.NSData, password foundation.NSString) int32 {
	result, callErr := TryCWKeychainFindWiFiPassword(domain, ssid, password)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cWKeychainSetEAPIdentity func(ssidData corefoundation.CFDataRef, identity security.SecIdentityRef) int32
var _cWKeychainSetEAPIdentityErr error

// TryCWKeychainSetEAPIdentity is like [CWKeychainSetEAPIdentity] but returns an error
// instead of panicking if CWKeychainSetEAPIdentity is unavailable at run time.
func TryCWKeychainSetEAPIdentity(ssidData corefoundation.CFDataRef, identity security.SecIdentityRef) (int32, error) {
	if _cWKeychainSetEAPIdentity == nil {
		return 0, symbolCallError("CWKeychainSetEAPIdentity", "10.7", _cWKeychainSetEAPIdentityErr)
	}
	return _cWKeychainSetEAPIdentity(ssidData, identity), nil
}

// CWKeychainSetEAPIdentity associates an exisiting identity item to the specified SSID.
//
// It panics if CWKeychainSetEAPIdentity is unavailable at run time;
// use [TryCWKeychainSetEAPIdentity] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWKeychainSetEAPIdentity
func CWKeychainSetEAPIdentity(ssidData corefoundation.CFDataRef, identity security.SecIdentityRef) int32 {
	result, callErr := TryCWKeychainSetEAPIdentity(ssidData, identity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cWKeychainSetEAPUsernameAndPassword func(ssidData corefoundation.CFDataRef, username corefoundation.CFStringRef, password corefoundation.CFStringRef) int32
var _cWKeychainSetEAPUsernameAndPasswordErr error

// TryCWKeychainSetEAPUsernameAndPassword is like [CWKeychainSetEAPUsernameAndPassword] but returns an error
// instead of panicking if CWKeychainSetEAPUsernameAndPassword is unavailable at run time.
func TryCWKeychainSetEAPUsernameAndPassword(ssidData corefoundation.CFDataRef, username corefoundation.CFStringRef, password corefoundation.CFStringRef) (int32, error) {
	if _cWKeychainSetEAPUsernameAndPassword == nil {
		return 0, symbolCallError("CWKeychainSetEAPUsernameAndPassword", "10.7", _cWKeychainSetEAPUsernameAndPasswordErr)
	}
	return _cWKeychainSetEAPUsernameAndPassword(ssidData, username, password), nil
}

// CWKeychainSetEAPUsernameAndPassword sets the keychain item containing the 802.1X username and password for the specified SSID.
//
// It panics if CWKeychainSetEAPUsernameAndPassword is unavailable at run time;
// use [TryCWKeychainSetEAPUsernameAndPassword] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWKeychainSetEAPUsernameAndPassword
func CWKeychainSetEAPUsernameAndPassword(ssidData corefoundation.CFDataRef, username corefoundation.CFStringRef, password corefoundation.CFStringRef) int32 {
	result, callErr := TryCWKeychainSetEAPUsernameAndPassword(ssidData, username, password)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cWKeychainSetPassword func(ssidData corefoundation.CFDataRef, password corefoundation.CFStringRef) int32
var _cWKeychainSetPasswordErr error

// TryCWKeychainSetPassword is like [CWKeychainSetPassword] but returns an error
// instead of panicking if CWKeychainSetPassword is unavailable at run time.
func TryCWKeychainSetPassword(ssidData corefoundation.CFDataRef, password corefoundation.CFStringRef) (int32, error) {
	if _cWKeychainSetPassword == nil {
		return 0, symbolCallError("CWKeychainSetPassword", "10.7", _cWKeychainSetPasswordErr)
	}
	return _cWKeychainSetPassword(ssidData, password), nil
}

// CWKeychainSetPassword sets the network keychain password for the specified SSID.
//
// It panics if CWKeychainSetPassword is unavailable at run time;
// use [TryCWKeychainSetPassword] to get an error instead.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWKeychainSetPassword
func CWKeychainSetPassword(ssidData corefoundation.CFDataRef, password corefoundation.CFStringRef) int32 {
	result, callErr := TryCWKeychainSetPassword(ssidData, password)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cWKeychainSetWiFiEAPIdentity func(domain CWKeychainDomain, ssid *foundation.NSData, identity security.SecIdentityRef) int32
var _cWKeychainSetWiFiEAPIdentityErr error

// TryCWKeychainSetWiFiEAPIdentity is like [CWKeychainSetWiFiEAPIdentity] but returns an error
// instead of panicking if CWKeychainSetWiFiEAPIdentity is unavailable at run time.
func TryCWKeychainSetWiFiEAPIdentity(domain CWKeychainDomain, ssid *foundation.NSData, identity security.SecIdentityRef) (int32, error) {
	if _cWKeychainSetWiFiEAPIdentity == nil {
		return 0, symbolCallError("CWKeychainSetWiFiEAPIdentity", "10.9", _cWKeychainSetWiFiEAPIdentityErr)
	}
	return _cWKeychainSetWiFiEAPIdentity(domain, ssid, identity), nil
}

// CWKeychainSetWiFiEAPIdentity associates an identity to the SSID and keychain domain you specify.
//
// It panics if CWKeychainSetWiFiEAPIdentity is unavailable at run time;
// use [TryCWKeychainSetWiFiEAPIdentity] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWKeychainSetWiFiEAPIdentity(_:_:_:)
func CWKeychainSetWiFiEAPIdentity(domain CWKeychainDomain, ssid *foundation.NSData, identity security.SecIdentityRef) int32 {
	result, callErr := TryCWKeychainSetWiFiEAPIdentity(domain, ssid, identity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cWKeychainSetWiFiEAPUsernameAndPassword func(domain CWKeychainDomain, ssid *foundation.NSData, username *foundation.NSString, password *foundation.NSString) int32
var _cWKeychainSetWiFiEAPUsernameAndPasswordErr error

// TryCWKeychainSetWiFiEAPUsernameAndPassword is like [CWKeychainSetWiFiEAPUsernameAndPassword] but returns an error
// instead of panicking if CWKeychainSetWiFiEAPUsernameAndPassword is unavailable at run time.
func TryCWKeychainSetWiFiEAPUsernameAndPassword(domain CWKeychainDomain, ssid *foundation.NSData, username *foundation.NSString, password *foundation.NSString) (int32, error) {
	if _cWKeychainSetWiFiEAPUsernameAndPassword == nil {
		return 0, symbolCallError("CWKeychainSetWiFiEAPUsernameAndPassword", "10.9", _cWKeychainSetWiFiEAPUsernameAndPasswordErr)
	}
	return _cWKeychainSetWiFiEAPUsernameAndPassword(domain, ssid, username, password), nil
}

// CWKeychainSetWiFiEAPUsernameAndPassword sets the 802.1X username and password for the SSID and keychain domain you specify.
//
// It panics if CWKeychainSetWiFiEAPUsernameAndPassword is unavailable at run time;
// use [TryCWKeychainSetWiFiEAPUsernameAndPassword] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWKeychainSetWiFiEAPUsernameAndPassword(_:_:_:_:)
func CWKeychainSetWiFiEAPUsernameAndPassword(domain CWKeychainDomain, ssid *foundation.NSData, username *foundation.NSString, password *foundation.NSString) int32 {
	result, callErr := TryCWKeychainSetWiFiEAPUsernameAndPassword(domain, ssid, username, password)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cWKeychainSetWiFiPassword func(domain CWKeychainDomain, ssid *foundation.NSData, password *foundation.NSString) int32
var _cWKeychainSetWiFiPasswordErr error

// TryCWKeychainSetWiFiPassword is like [CWKeychainSetWiFiPassword] but returns an error
// instead of panicking if CWKeychainSetWiFiPassword is unavailable at run time.
func TryCWKeychainSetWiFiPassword(domain CWKeychainDomain, ssid *foundation.NSData, password *foundation.NSString) (int32, error) {
	if _cWKeychainSetWiFiPassword == nil {
		return 0, symbolCallError("CWKeychainSetWiFiPassword", "10.9", _cWKeychainSetWiFiPasswordErr)
	}
	return _cWKeychainSetWiFiPassword(domain, ssid, password), nil
}

// CWKeychainSetWiFiPassword sets the Wi-Fi network keychain password for the SSID and keychain domain you specify.
//
// It panics if CWKeychainSetWiFiPassword is unavailable at run time;
// use [TryCWKeychainSetWiFiPassword] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWKeychainSetWiFiPassword(_:_:_:)
func CWKeychainSetWiFiPassword(domain CWKeychainDomain, ssid *foundation.NSData, password *foundation.NSString) int32 {
	result, callErr := TryCWKeychainSetWiFiPassword(domain, ssid, password)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cWMergeNetworks func(networks foundation.INSSet) foundation.INSSet
var _cWMergeNetworksErr error

// TryCWMergeNetworks is like [CWMergeNetworks] but returns an error
// instead of panicking if CWMergeNetworks is unavailable at run time.
func TryCWMergeNetworks(networks foundation.INSSet) (foundation.INSSet, error) {
	if _cWMergeNetworks == nil {
		return nil, symbolCallError("CWMergeNetworks", "10.7", _cWMergeNetworksErr)
	}
	return _cWMergeNetworks(networks), nil
}

// CWMergeNetworks merges the specified set of CWNetwork objects.
//
// It panics if CWMergeNetworks is unavailable at run time;
// use [TryCWMergeNetworks] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWMergeNetworks(_:)
func CWMergeNetworks(networks foundation.INSSet) foundation.INSSet {
	result, callErr := TryCWMergeNetworks(networks)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_cWKeychainCopyEAPIdentity, &_cWKeychainCopyEAPIdentityErr, frameworkHandle, "CWKeychainCopyEAPIdentity", "10.7")
	registerFunc(&_cWKeychainCopyEAPIdentityList, &_cWKeychainCopyEAPIdentityListErr, frameworkHandle, "CWKeychainCopyEAPIdentityList", "10.7")
	registerFunc(&_cWKeychainCopyEAPUsernameAndPassword, &_cWKeychainCopyEAPUsernameAndPasswordErr, frameworkHandle, "CWKeychainCopyEAPUsernameAndPassword", "10.7")
	registerFunc(&_cWKeychainCopyPassword, &_cWKeychainCopyPasswordErr, frameworkHandle, "CWKeychainCopyPassword", "10.7")
	registerFunc(&_cWKeychainCopyWiFiEAPIdentity, &_cWKeychainCopyWiFiEAPIdentityErr, frameworkHandle, "CWKeychainCopyWiFiEAPIdentity", "10.9")
	registerFunc(&_cWKeychainDeleteEAPUsernameAndPassword, &_cWKeychainDeleteEAPUsernameAndPasswordErr, frameworkHandle, "CWKeychainDeleteEAPUsernameAndPassword", "10.7")
	registerFunc(&_cWKeychainDeletePassword, &_cWKeychainDeletePasswordErr, frameworkHandle, "CWKeychainDeletePassword", "10.7")
	registerFunc(&_cWKeychainDeleteWiFiEAPUsernameAndPassword, &_cWKeychainDeleteWiFiEAPUsernameAndPasswordErr, frameworkHandle, "CWKeychainDeleteWiFiEAPUsernameAndPassword", "10.9")
	registerFunc(&_cWKeychainDeleteWiFiPassword, &_cWKeychainDeleteWiFiPasswordErr, frameworkHandle, "CWKeychainDeleteWiFiPassword", "10.9")
	registerFunc(&_cWKeychainFindWiFiEAPUsernameAndPassword, &_cWKeychainFindWiFiEAPUsernameAndPasswordErr, frameworkHandle, "CWKeychainFindWiFiEAPUsernameAndPassword", "10.9")
	registerFunc(&_cWKeychainFindWiFiPassword, &_cWKeychainFindWiFiPasswordErr, frameworkHandle, "CWKeychainFindWiFiPassword", "10.9")
	registerFunc(&_cWKeychainSetEAPIdentity, &_cWKeychainSetEAPIdentityErr, frameworkHandle, "CWKeychainSetEAPIdentity", "10.7")
	registerFunc(&_cWKeychainSetEAPUsernameAndPassword, &_cWKeychainSetEAPUsernameAndPasswordErr, frameworkHandle, "CWKeychainSetEAPUsernameAndPassword", "10.7")
	registerFunc(&_cWKeychainSetPassword, &_cWKeychainSetPasswordErr, frameworkHandle, "CWKeychainSetPassword", "10.7")
	registerFunc(&_cWKeychainSetWiFiEAPIdentity, &_cWKeychainSetWiFiEAPIdentityErr, frameworkHandle, "CWKeychainSetWiFiEAPIdentity", "10.9")
	registerFunc(&_cWKeychainSetWiFiEAPUsernameAndPassword, &_cWKeychainSetWiFiEAPUsernameAndPasswordErr, frameworkHandle, "CWKeychainSetWiFiEAPUsernameAndPassword", "10.9")
	registerFunc(&_cWKeychainSetWiFiPassword, &_cWKeychainSetWiFiPasswordErr, frameworkHandle, "CWKeychainSetWiFiPassword", "10.9")
	registerFunc(&_cWMergeNetworks, &_cWMergeNetworksErr, frameworkHandle, "CWMergeNetworks", "10.7")
}
