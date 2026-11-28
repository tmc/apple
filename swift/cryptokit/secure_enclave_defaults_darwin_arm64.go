//go:build darwin && arm64

package cryptokit

import (
	"errors"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/security"
)

// Resolve the same Security constant used by CryptoKit's Swift default.
// Its client-local default generator is not a callable framework export.
var secureEnclaveDefault = sync.OnceValues(func() (func() security.SecAccessControlRef, func(uintptr)) {
	protectionAddr, err := purego.Dlsym(purego.RTLD_DEFAULT, "kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly")
	if err != nil || protectionAddr == 0 {
		return nil, nil
	}
	protection := uintptr(objc.IDValueAt(protectionAddr))
	if protection == 0 {
		return nil, nil
	}
	createAddr, createErr := purego.Dlsym(purego.RTLD_DEFAULT, "SecAccessControlCreateWithFlags")
	releaseAddr, releaseErr := purego.Dlsym(purego.RTLD_DEFAULT, "CFRelease")
	if createErr != nil || releaseErr != nil || createAddr == 0 || releaseAddr == 0 {
		return nil, nil
	}
	var create func(uintptr, uintptr, uint64, *uintptr) security.SecAccessControlRef
	var release func(uintptr)
	purego.RegisterFunc(&create, createAddr)
	purego.RegisterFunc(&release, releaseAddr)
	return func() security.SecAccessControlRef { return create(0, protection, 0, nil) }, release
})

func withSecureEnclaveDefault[T any](create func(security.SecAccessControlRef) (*T, error)) (*T, error) {
	factory, release := secureEnclaveDefault()
	if factory == nil {
		return nil, errors.New("resolve Secure Enclave default access control")
	}
	control := factory()
	if control == 0 {
		return nil, errors.New("create Secure Enclave default access control")
	}
	defer release(uintptr(control))
	return create(control)
}

// NewSecureEnclaveP256SigningPrivateKey uses CryptoKit's default access control and compact representation.
func NewSecureEnclaveP256SigningPrivateKey() (*SecureEnclaveP256SigningPrivateKey, error) {
	return withSecureEnclaveDefault(func(control security.SecAccessControlRef) (*SecureEnclaveP256SigningPrivateKey, error) {
		return NewSecureEnclaveP256SigningPrivateKeyCompactRepresentableAccessControl(true, control)
	})
}

// NewSecureEnclaveP256KeyAgreementPrivateKey uses CryptoKit's default access control and compact representation.
func NewSecureEnclaveP256KeyAgreementPrivateKey() (*SecureEnclaveP256KeyAgreementPrivateKey, error) {
	return withSecureEnclaveDefault(func(control security.SecAccessControlRef) (*SecureEnclaveP256KeyAgreementPrivateKey, error) {
		return NewSecureEnclaveP256KeyAgreementPrivateKeyCompactRepresentableAccessControl(true, control)
	})
}

// NewSecureEnclaveMLDSA65PrivateKey uses CryptoKit's default access control.
func NewSecureEnclaveMLDSA65PrivateKey() (*SecureEnclaveMLDSA65PrivateKey, error) {
	return withSecureEnclaveDefault(NewSecureEnclaveMLDSA65PrivateKeyAccessControl)
}

// NewSecureEnclaveMLDSA87PrivateKey uses CryptoKit's default access control.
func NewSecureEnclaveMLDSA87PrivateKey() (*SecureEnclaveMLDSA87PrivateKey, error) {
	return withSecureEnclaveDefault(NewSecureEnclaveMLDSA87PrivateKeyAccessControl)
}

// NewSecureEnclaveMLKEM768PrivateKey uses CryptoKit's default access control.
func NewSecureEnclaveMLKEM768PrivateKey() (*SecureEnclaveMLKEM768PrivateKey, error) {
	return withSecureEnclaveDefault(NewSecureEnclaveMLKEM768PrivateKeyAccessControl)
}

// NewSecureEnclaveMLKEM1024PrivateKey uses CryptoKit's default access control.
func NewSecureEnclaveMLKEM1024PrivateKey() (*SecureEnclaveMLKEM1024PrivateKey, error) {
	return withSecureEnclaveDefault(NewSecureEnclaveMLKEM1024PrivateKeyAccessControl)
}
