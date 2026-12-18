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

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZWrappingKeyClass returns the class object for _VZWrappingKey.
func GetVZWrappingKeyClass() VZWrappingKeyClass {
	return getVZWrappingKeyClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZWrappingKeyClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZWrappingKeyClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZWrappingKeyClass) Alloc() VZWrappingKey {
	rv := objc.SendIfResponds[VZWrappingKey](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZWrappingKey.InitWithAESKeyError]
//   - [VZWrappingKey.InitWithAsymmetricKeyError]
//   - [VZWrappingKey.InitWithPasswordError]
type VZWrappingKey struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZWrappingKeyFromID constructs a [VZWrappingKey] from an objc.ID.
func VZWrappingKeyFromID(id objc.ID) VZWrappingKey {
	return VZWrappingKey{objectivec.Object{ID: id}}
}

// Ensure VZWrappingKey implements IVZWrappingKey.
var _ IVZWrappingKey = VZWrappingKey{}

// SPI: undocumented; may change or disappear between OS releases.
//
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

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZWrappingKey) Init() VZWrappingKey {
	rv := objc.SendIfResponds[VZWrappingKey](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZWrappingKey) Autorelease() VZWrappingKey {
	rv := objc.SendIfResponds[VZWrappingKey](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZWrappingKey creates a new VZWrappingKey instance.
func NewVZWrappingKey() VZWrappingKey {
	class := getVZWrappingKeyClass()
	rv := objc.SendIfResponds[VZWrappingKey](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZWrappingKeyWithAESKeyError(aESKey objectivec.IObject) (VZWrappingKey, error) {
	var errorPtr objc.ID
	instance := getVZWrappingKeyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithAESKey:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZWrappingKey{}, &objc.UnrecognizedSelectorError{Selector: "initWithAESKey:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithAESKey:error:"), aESKey, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VZWrappingKey{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VZWrappingKey{}, objc.ErrInitFailed
	}
	return VZWrappingKeyFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZWrappingKeyWithAsymmetricKeyError(key security.SecKeyRef) (VZWrappingKey, error) {
	var errorPtr objc.ID
	instance := getVZWrappingKeyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithAsymmetricKey:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZWrappingKey{}, &objc.UnrecognizedSelectorError{Selector: "initWithAsymmetricKey:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithAsymmetricKey:error:"), key, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VZWrappingKey{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VZWrappingKey{}, objc.ErrInitFailed
	}
	return VZWrappingKeyFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZWrappingKeyWithPasswordError(password objectivec.IObject) (VZWrappingKey, error) {
	var errorPtr objc.ID
	instance := getVZWrappingKeyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPassword:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZWrappingKey{}, &objc.UnrecognizedSelectorError{Selector: "initWithPassword:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPassword:error:"), password, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VZWrappingKey{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VZWrappingKey{}, objc.ErrInitFailed
	}
	return VZWrappingKeyFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZWrappingKey) InitWithAESKeyError(aESKey objectivec.IObject) (VZWrappingKey, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithAESKey:error:"), aESKey, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(VZWrappingKey), foundation.NSErrorFrom(errorPtr)
	}
	return VZWrappingKeyFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZWrappingKey) InitWithAsymmetricKeyError(key security.SecKeyRef) (VZWrappingKey, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithAsymmetricKey:error:"), key, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(VZWrappingKey), foundation.NSErrorFrom(errorPtr)
	}
	return VZWrappingKeyFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZWrappingKey) InitWithPasswordError(password objectivec.IObject) (VZWrappingKey, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithPassword:error:"), password, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(VZWrappingKey), foundation.NSErrorFrom(errorPtr)
	}
	return VZWrappingKeyFromID(rv), nil

}
