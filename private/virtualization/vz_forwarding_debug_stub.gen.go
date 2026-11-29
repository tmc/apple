// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZForwardingDebugStub] class.
var (
	_VZForwardingDebugStubClass     VZForwardingDebugStubClass
	_VZForwardingDebugStubClassOnce sync.Once
)

func getVZForwardingDebugStubClass() VZForwardingDebugStubClass {
	_VZForwardingDebugStubClassOnce.Do(func() {
		_VZForwardingDebugStubClass = VZForwardingDebugStubClass{class: objc.GetClass("_VZForwardingDebugStub")}
	})
	return _VZForwardingDebugStubClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZForwardingDebugStubClass returns the class object for _VZForwardingDebugStub.
func GetVZForwardingDebugStubClass() VZForwardingDebugStubClass {
	return getVZForwardingDebugStubClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZForwardingDebugStubClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZForwardingDebugStubClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZForwardingDebugStubClass) Alloc() VZForwardingDebugStub {
	rv := objc.SendIfResponds[VZForwardingDebugStub](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZForwardingDebugStub._initWithDebugStub]
type VZForwardingDebugStub struct {
	VZDebugStub
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZForwardingDebugStubFromID constructs a [VZForwardingDebugStub] from an objc.ID.
func VZForwardingDebugStubFromID(id objc.ID) VZForwardingDebugStub {
	return VZForwardingDebugStub{VZDebugStub: VZDebugStubFromID(id)}
}

// Ensure VZForwardingDebugStub implements IVZForwardingDebugStub.
var _ IVZForwardingDebugStub = VZForwardingDebugStub{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZForwardingDebugStub] class.
//
// # Methods
//
//   - [IVZForwardingDebugStub._initWithDebugStub]
type IVZForwardingDebugStub interface {
	IVZDebugStub

	// Topic: Methods

	_initWithDebugStub(stub *DebugStub) objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZForwardingDebugStub) Init() VZForwardingDebugStub {
	rv := objc.SendIfResponds[VZForwardingDebugStub](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZForwardingDebugStub) Autorelease() VZForwardingDebugStub {
	rv := objc.SendIfResponds[VZForwardingDebugStub](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZForwardingDebugStub creates a new VZForwardingDebugStub instance.
func NewVZForwardingDebugStub() VZForwardingDebugStub {
	class := getVZForwardingDebugStubClass()
	rv := objc.SendIfResponds[VZForwardingDebugStub](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZForwardingDebugStub) _initWithDebugStub(stub *DebugStub) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithDebugStub:"), unsafe.Pointer(stub))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithDebugStub is an exported wrapper for the private method _initWithDebugStub.
func (v VZForwardingDebugStub) InitWithDebugStub(stub *DebugStub) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initWithDebugStub:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithDebugStub:"}
		return nil, err
	}
	return v._initWithDebugStub(stub), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitWithDebugStub reports whether the receiver responds to the private selector _initWithDebugStub:.
func (v VZForwardingDebugStub) CanInitWithDebugStub() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initWithDebugStub:"))
}
