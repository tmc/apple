// Code generated from Apple documentation for Security. DO NOT EDIT.

package security

import (
	"fmt"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
)

type unavailableSymbolError struct {
	symbol     string
	introduced string
	cause      error
}

// SPI: undocumented; may change or disappear between OS releases.
func (e *unavailableSymbolError) Error() string {
	if e == nil {
		return ""
	}
	if e.introduced != "" {
		return fmt.Sprintf("Security: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("Security: symbol %s unavailable on this system", e.symbol)
}

// SPI: undocumented; may change or disappear between OS releases.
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
		return fmt.Errorf("Security: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("Security: register symbol %s: %v", name, r)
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

// SPI: undocumented; may change or disappear between OS releases.
//
// SymbolAddress returns the address of name in Security, whether or not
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
		return 0, fmt.Errorf("Security: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SymbolAvailable reports whether the Security C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SymbolError returns the error from resolving the Security C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// SPI: undocumented; may change or disappear between OS releases.
//
// BindFunc binds the Security symbol name into fptr, which must be a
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
			err = fmt.Errorf("Security: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _secKeyCreateDecapsulatedKey func(key SecKeyRef, algorithm SecKeyAlgorithm, ciphertext corefoundation.CFDataRef, errOut *corefoundation.CFErrorRef) corefoundation.CFDataRef
var _secKeyCreateDecapsulatedKeyErr error

func trySecKeyCreateDecapsulatedKey(key SecKeyRef, algorithm SecKeyAlgorithm, ciphertext corefoundation.CFDataRef, errOut *corefoundation.CFErrorRef) (corefoundation.CFDataRef, error) {
	if _secKeyCreateDecapsulatedKey == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("SecKeyCreateDecapsulatedKey", "", _secKeyCreateDecapsulatedKeyErr)
	}
	return _secKeyCreateDecapsulatedKey(key, algorithm, ciphertext, errOut), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SecKeyCreateDecapsulatedKey.
func SecKeyCreateDecapsulatedKey(key SecKeyRef, algorithm SecKeyAlgorithm, ciphertext corefoundation.CFDataRef, errOut *corefoundation.CFErrorRef) (corefoundation.CFDataRef, error) {
	return trySecKeyCreateDecapsulatedKey(key, algorithm, ciphertext, errOut)
}

var _secKeyCreateMLDSASignature func(key SecKeyRef, algorithm SecKeyAlgorithm, signedData corefoundation.CFDataRef, parameters corefoundation.CFDictionaryRef, errOut *corefoundation.CFErrorRef) corefoundation.CFDataRef
var _secKeyCreateMLDSASignatureErr error

func trySecKeyCreateMLDSASignature(key SecKeyRef, algorithm SecKeyAlgorithm, signedData corefoundation.CFDataRef, parameters corefoundation.CFDictionaryRef, errOut *corefoundation.CFErrorRef) (corefoundation.CFDataRef, error) {
	if _secKeyCreateMLDSASignature == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("SecKeyCreateMLDSASignature", "", _secKeyCreateMLDSASignatureErr)
	}
	return _secKeyCreateMLDSASignature(key, algorithm, signedData, parameters, errOut), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SecKeyCreateMLDSASignature.
func SecKeyCreateMLDSASignature(key SecKeyRef, algorithm SecKeyAlgorithm, signedData corefoundation.CFDataRef, parameters corefoundation.CFDictionaryRef, errOut *corefoundation.CFErrorRef) (corefoundation.CFDataRef, error) {
	return trySecKeyCreateMLDSASignature(key, algorithm, signedData, parameters, errOut)
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_secKeyCreateDecapsulatedKey, &_secKeyCreateDecapsulatedKeyErr, frameworkHandle, "SecKeyCreateDecapsulatedKey", "")
	registerFunc(&_secKeyCreateMLDSASignature, &_secKeyCreateMLDSASignatureErr, frameworkHandle, "SecKeyCreateMLDSASignature", "")
}
