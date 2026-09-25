// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/security"
)

// The class instance for the [VZWrappingKey] class.
var (
	_VZWrappingKeyClass     VZWrappingKeyClass
	_VZWrappingKeyClassOnce sync.Once
)

func getVZWrappingKeyClass() VZWrappingKeyClass {
	_VZWrappingKeyClassOnce.Do(func() {
		_VZWrappingKeyClass = VZWrappingKeyClass{class: objc.GetClass("_VZWrappingKey")}
	})
	return _VZWrappingKeyClass
}

// GetVZWrappingKeyClass returns the class object for _VZWrappingKey.
func GetVZWrappingKeyClass() VZWrappingKeyClass {
	return getVZWrappingKeyClass()
}

type VZWrappingKeyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VZWrappingKeyClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VZWrappingKeyClass) Alloc() VZWrappingKey {
	rv := objc.SendIfResponds[VZWrappingKey](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VZWrappingKey.InitWithAESKeyError]
//   - [VZWrappingKey.InitWithAsymmetricKeyError]
//   - [VZWrappingKey.InitWithPasswordError]
type VZWrappingKey struct {
	objectivec.Object
}

// VZWrappingKeyFromID constructs a [VZWrappingKey] from an objc.ID.
func VZWrappingKeyFromID(id objc.ID) VZWrappingKey {
	return VZWrappingKey{objectivec.Object{ID: id}}
}

// Ensure VZWrappingKey implements IVZWrappingKey.
var _ IVZWrappingKey = VZWrappingKey{}

// An interface definition for the [VZWrappingKey] class.
//
// # Methods
//
//   - [IVZWrappingKey.InitWithAESKeyError]
//   - [IVZWrappingKey.InitWithAsymmetricKeyError]
//   - [IVZWrappingKey.InitWithPasswordError]
type IVZWrappingKey interface {
	objectivec.IObject

	// Topic: Methods

	InitWithAESKeyError(aESKey objectivec.IObject) (VZWrappingKey, error)
	InitWithAsymmetricKeyError(key security.SecKeyRef) (VZWrappingKey, error)
	InitWithPasswordError(password objectivec.IObject) (VZWrappingKey, error)
}

// Init initializes the instance.
func (v VZWrappingKey) Init() VZWrappingKey {
	rv := objc.SendIfResponds[VZWrappingKey](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VZWrappingKey) Autorelease() VZWrappingKey {
	rv := objc.SendIfResponds[VZWrappingKey](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVZWrappingKey creates a new VZWrappingKey instance.
func NewVZWrappingKey() VZWrappingKey {
	class := getVZWrappingKeyClass()
	rv := objc.SendIfResponds[VZWrappingKey](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVZWrappingKeyWithAESKeyError(aESKey objectivec.IObject) (VZWrappingKey, error) {
	var errorPtr objc.ID
	instance := getVZWrappingKeyClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithAESKey:error:"), aESKey, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VZWrappingKey{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VZWrappingKey{}, objc.ErrInitFailed
	}
	return VZWrappingKeyFromID(rv), nil
}

func NewVZWrappingKeyWithAsymmetricKeyError(key security.SecKeyRef) (VZWrappingKey, error) {
	var errorPtr objc.ID
	instance := getVZWrappingKeyClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithAsymmetricKey:error:"), key, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VZWrappingKey{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VZWrappingKey{}, objc.ErrInitFailed
	}
	return VZWrappingKeyFromID(rv), nil
}

func NewVZWrappingKeyWithPasswordError(password objectivec.IObject) (VZWrappingKey, error) {
	var errorPtr objc.ID
	instance := getVZWrappingKeyClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPassword:error:"), password, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VZWrappingKey{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VZWrappingKey{}, objc.ErrInitFailed
	}
	return VZWrappingKeyFromID(rv), nil
}

func (v VZWrappingKey) InitWithAESKeyError(aESKey objectivec.IObject) (VZWrappingKey, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithAESKey:error:"), aESKey, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(VZWrappingKey), foundation.NSErrorFrom(errorPtr)
	}
	return VZWrappingKeyFromID(rv), nil

}
func (v VZWrappingKey) InitWithAsymmetricKeyError(key security.SecKeyRef) (VZWrappingKey, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithAsymmetricKey:error:"), key, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(VZWrappingKey), foundation.NSErrorFrom(errorPtr)
	}
	return VZWrappingKeyFromID(rv), nil

}
func (v VZWrappingKey) InitWithPasswordError(password objectivec.IObject) (VZWrappingKey, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithPassword:error:"), password, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(VZWrappingKey), foundation.NSErrorFrom(errorPtr)
	}
	return VZWrappingKeyFromID(rv), nil

}
