// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLSecureModelDecryptCredential] class.
var (
	_MLSecureModelDecryptCredentialClass     MLSecureModelDecryptCredentialClass
	_MLSecureModelDecryptCredentialClassOnce sync.Once
)

func getMLSecureModelDecryptCredentialClass() MLSecureModelDecryptCredentialClass {
	_MLSecureModelDecryptCredentialClassOnce.Do(func() {
		_MLSecureModelDecryptCredentialClass = MLSecureModelDecryptCredentialClass{class: objc.GetClass("MLSecureModelDecryptCredential")}
	})
	return _MLSecureModelDecryptCredentialClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLSecureModelDecryptCredentialClass returns the class object for MLSecureModelDecryptCredential.
func GetMLSecureModelDecryptCredentialClass() MLSecureModelDecryptCredentialClass {
	return getMLSecureModelDecryptCredentialClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSecureModelDecryptCredentialClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLSecureModelDecryptCredentialClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLSecureModelDecryptCredentialClass) Alloc() MLSecureModelDecryptCredential {
	rv := objc.SendIfResponds[MLSecureModelDecryptCredential](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLSecureModelDecryptCredential.CryptoKey]
//   - [MLSecureModelDecryptCredential.SetCryptoKey]
//   - [MLSecureModelDecryptCredential.EncodeWithCoder]
//   - [MLSecureModelDecryptCredential.InitWithCoder]
type MLSecureModelDecryptCredential struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSecureModelDecryptCredentialFromID constructs a [MLSecureModelDecryptCredential] from an objc.ID.
func MLSecureModelDecryptCredentialFromID(id objc.ID) MLSecureModelDecryptCredential {
	return MLSecureModelDecryptCredential{objectivec.Object{ID: id}}
}

// Ensure MLSecureModelDecryptCredential implements IMLSecureModelDecryptCredential.
var _ IMLSecureModelDecryptCredential = MLSecureModelDecryptCredential{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLSecureModelDecryptCredential] class.
//
// # Methods
//
//   - [IMLSecureModelDecryptCredential.CryptoKey]
//   - [IMLSecureModelDecryptCredential.SetCryptoKey]
//   - [IMLSecureModelDecryptCredential.EncodeWithCoder]
//   - [IMLSecureModelDecryptCredential.InitWithCoder]
type IMLSecureModelDecryptCredential interface {
	objectivec.IObject

	// Topic: Methods

	CryptoKey() int64
	SetCryptoKey(value int64)
	EncodeWithCoder(coder foundation.INSCoder)
	InitWithCoder(coder foundation.INSCoder) MLSecureModelDecryptCredential
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLSecureModelDecryptCredential) Init() MLSecureModelDecryptCredential {
	rv := objc.SendIfResponds[MLSecureModelDecryptCredential](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLSecureModelDecryptCredential) Autorelease() MLSecureModelDecryptCredential {
	rv := objc.SendIfResponds[MLSecureModelDecryptCredential](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLSecureModelDecryptCredential creates a new MLSecureModelDecryptCredential instance.
func NewMLSecureModelDecryptCredential() MLSecureModelDecryptCredential {
	class := getMLSecureModelDecryptCredentialClass()
	rv := objc.SendIfResponds[MLSecureModelDecryptCredential](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLSecureModelDecryptCredentialWithCoder(coder objectivec.IObject) MLSecureModelDecryptCredential {
	instance := getMLSecureModelDecryptCredentialClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLSecureModelDecryptCredential{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLSecureModelDecryptCredentialFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSecureModelDecryptCredential) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("encodeWithCoder:"), coder)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSecureModelDecryptCredential) InitWithCoder(coder foundation.INSCoder) MLSecureModelDecryptCredential {
	rv := objc.SendIfResponds[MLSecureModelDecryptCredential](m.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLSecureModelDecryptCredentialClass MLSecureModelDecryptCredentialClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLSecureModelDecryptCredentialClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSecureModelDecryptCredential) CryptoKey() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("cryptoKey"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSecureModelDecryptCredential) SetCryptoKey(value int64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCryptoKey:"), value)
}
