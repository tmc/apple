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

// GetMLSecureModelDecryptCredentialClass returns the class object for MLSecureModelDecryptCredential.
func GetMLSecureModelDecryptCredentialClass() MLSecureModelDecryptCredentialClass {
	return getMLSecureModelDecryptCredentialClass()
}

type MLSecureModelDecryptCredentialClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLSecureModelDecryptCredentialClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLSecureModelDecryptCredentialClass) Alloc() MLSecureModelDecryptCredential {
	rv := objc.SendIfResponds[MLSecureModelDecryptCredential](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MLSecureModelDecryptCredential.CryptoKey]
//   - [MLSecureModelDecryptCredential.SetCryptoKey]
//   - [MLSecureModelDecryptCredential.EncodeWithCoder]
//   - [MLSecureModelDecryptCredential.InitWithCoder]
type MLSecureModelDecryptCredential struct {
	objectivec.Object
}

// MLSecureModelDecryptCredentialFromID constructs a [MLSecureModelDecryptCredential] from an objc.ID.
func MLSecureModelDecryptCredentialFromID(id objc.ID) MLSecureModelDecryptCredential {
	return MLSecureModelDecryptCredential{objectivec.Object{ID: id}}
}

// Ensure MLSecureModelDecryptCredential implements IMLSecureModelDecryptCredential.
var _ IMLSecureModelDecryptCredential = MLSecureModelDecryptCredential{}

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

// Init initializes the instance.
func (m MLSecureModelDecryptCredential) Init() MLSecureModelDecryptCredential {
	rv := objc.SendIfResponds[MLSecureModelDecryptCredential](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLSecureModelDecryptCredential) Autorelease() MLSecureModelDecryptCredential {
	rv := objc.SendIfResponds[MLSecureModelDecryptCredential](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLSecureModelDecryptCredential creates a new MLSecureModelDecryptCredential instance.
func NewMLSecureModelDecryptCredential() MLSecureModelDecryptCredential {
	class := getMLSecureModelDecryptCredentialClass()
	rv := objc.SendIfResponds[MLSecureModelDecryptCredential](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMLSecureModelDecryptCredentialWithCoder(coder objectivec.IObject) MLSecureModelDecryptCredential {
	instance := getMLSecureModelDecryptCredentialClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLSecureModelDecryptCredentialFromID(rv)
}

func (m MLSecureModelDecryptCredential) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (m MLSecureModelDecryptCredential) InitWithCoder(coder foundation.INSCoder) MLSecureModelDecryptCredential {
	rv := objc.SendIfResponds[MLSecureModelDecryptCredential](m.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_MLSecureModelDecryptCredentialClass MLSecureModelDecryptCredentialClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLSecureModelDecryptCredentialClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (m MLSecureModelDecryptCredential) CryptoKey() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("cryptoKey"))
	return rv
}
func (m MLSecureModelDecryptCredential) SetCryptoKey(value int64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCryptoKey:"), value)
}
