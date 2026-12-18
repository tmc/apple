// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSSigningKey] class.
var (
	_SLSSigningKeyClass     SLSSigningKeyClass
	_SLSSigningKeyClassOnce sync.Once
)

func getSLSSigningKeyClass() SLSSigningKeyClass {
	_SLSSigningKeyClassOnce.Do(func() {
		_SLSSigningKeyClass = SLSSigningKeyClass{class: objc.GetClass("SLSSigningKey")}
	})
	return _SLSSigningKeyClass
}

// GetSLSSigningKeyClass returns the class object for SLSSigningKey.
func GetSLSSigningKeyClass() SLSSigningKeyClass {
	return getSLSSigningKeyClass()
}

type SLSSigningKeyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSSigningKeyClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSSigningKeyClass) Alloc() SLSSigningKey {
	rv := objc.SendIfResponds[SLSSigningKey](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSSigningKey.CreateSignatureForMessage]
//   - [SLSSigningKey.EncodeWithCoder]
//   - [SLSSigningKey.SigningContext]
//   - [SLSSigningKey.InitWithCoder]
//   - [SLSSigningKey.InitWithData]
type SLSSigningKey struct {
	objectivec.Object
}

// SLSSigningKeyFromID constructs a [SLSSigningKey] from an objc.ID.
func SLSSigningKeyFromID(id objc.ID) SLSSigningKey {
	return SLSSigningKey{objectivec.Object{ID: id}}
}

// Ensure SLSSigningKey implements ISLSSigningKey.
var _ ISLSSigningKey = SLSSigningKey{}

// An interface definition for the [SLSSigningKey] class.
//
// # Methods
//
//   - [ISLSSigningKey.CreateSignatureForMessage]
//   - [ISLSSigningKey.EncodeWithCoder]
//   - [ISLSSigningKey.SigningContext]
//   - [ISLSSigningKey.InitWithCoder]
//   - [ISLSSigningKey.InitWithData]
type ISLSSigningKey interface {
	objectivec.IObject

	// Topic: Methods

	CreateSignatureForMessage(message objectivec.IObject) objectivec.IObject
	EncodeWithCoder(coder foundation.INSCoder)
	SigningContext() objectivec.IObject
	InitWithCoder(coder foundation.INSCoder) SLSSigningKey
	InitWithData(data objectivec.IObject) SLSSigningKey
}

// Init initializes the instance.
func (s SLSSigningKey) Init() SLSSigningKey {
	rv := objc.SendIfResponds[SLSSigningKey](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSSigningKey) Autorelease() SLSSigningKey {
	rv := objc.SendIfResponds[SLSSigningKey](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSSigningKey creates a new SLSSigningKey instance.
func NewSLSSigningKey() SLSSigningKey {
	class := getSLSSigningKeyClass()
	rv := objc.SendIfResponds[SLSSigningKey](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSSigningKeyWithCoder(coder objectivec.IObject) SLSSigningKey {
	instance := getSLSSigningKeyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSSigningKey{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SLSSigningKeyFromID(rv)
}

func NewSLSSigningKeyWithData(data objectivec.IObject) SLSSigningKey {
	instance := getSLSSigningKeyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSSigningKey{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithData:"), data)
	return SLSSigningKeyFromID(rv)
}

func (s SLSSigningKey) CreateSignatureForMessage(message objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("createSignatureForMessage:"), message)
	return objectivec.Object{ID: rv}
}
func (s SLSSigningKey) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (s SLSSigningKey) SigningContext() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("signingContext"))
	return objectivec.Object{ID: rv}
}
func (s SLSSigningKey) InitWithCoder(coder foundation.INSCoder) SLSSigningKey {
	rv := objc.SendIfResponds[SLSSigningKey](s.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (s SLSSigningKey) InitWithData(data objectivec.IObject) SLSSigningKey {
	rv := objc.SendIfResponds[SLSSigningKey](s.ID, objc.Sel("initWithData:"), data)
	return rv
}

func (_SLSSigningKeyClass SLSSigningKeyClass) Key() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SLSSigningKeyClass.class), objc.Sel("key"))
	return objectivec.Object{ID: rv}
}
func (_SLSSigningKeyClass SLSSigningKeyClass) KeyWithData(data objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SLSSigningKeyClass.class), objc.Sel("keyWithData:"), data)
	return objectivec.Object{ID: rv}
}
func (_SLSSigningKeyClass SLSSigningKeyClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_SLSSigningKeyClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
