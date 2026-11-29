// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZGDBDebugStub] class.
var (
	_VZGDBDebugStubClass     VZGDBDebugStubClass
	_VZGDBDebugStubClassOnce sync.Once
)

func getVZGDBDebugStubClass() VZGDBDebugStubClass {
	_VZGDBDebugStubClassOnce.Do(func() {
		_VZGDBDebugStubClass = VZGDBDebugStubClass{class: objc.GetClass("_VZGDBDebugStub")}
	})
	return _VZGDBDebugStubClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZGDBDebugStubClass returns the class object for _VZGDBDebugStub.
func GetVZGDBDebugStubClass() VZGDBDebugStubClass {
	return getVZGDBDebugStubClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZGDBDebugStubClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZGDBDebugStubClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZGDBDebugStubClass) Alloc() VZGDBDebugStub {
	rv := objc.SendIfResponds[VZGDBDebugStub](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZGDBDebugStub.Delegate]
//   - [VZGDBDebugStub.SetDelegate]
//   - [VZGDBDebugStub.Port]
type VZGDBDebugStub struct {
	VZDebugStub
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZGDBDebugStubFromID constructs a [VZGDBDebugStub] from an objc.ID.
func VZGDBDebugStubFromID(id objc.ID) VZGDBDebugStub {
	return VZGDBDebugStub{VZDebugStub: VZDebugStubFromID(id)}
}

// Ensure VZGDBDebugStub implements IVZGDBDebugStub.
var _ IVZGDBDebugStub = VZGDBDebugStub{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZGDBDebugStub] class.
//
// # Methods
//
//   - [IVZGDBDebugStub.Delegate]
//   - [IVZGDBDebugStub.SetDelegate]
//   - [IVZGDBDebugStub.Port]
type IVZGDBDebugStub interface {
	IVZDebugStub

	// Topic: Methods

	Delegate() unsafe.Pointer
	SetDelegate(value unsafe.Pointer)
	Port() uint16
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZGDBDebugStub) Init() VZGDBDebugStub {
	rv := objc.SendIfResponds[VZGDBDebugStub](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZGDBDebugStub) Autorelease() VZGDBDebugStub {
	rv := objc.SendIfResponds[VZGDBDebugStub](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZGDBDebugStub creates a new VZGDBDebugStub instance.
func NewVZGDBDebugStub() VZGDBDebugStub {
	class := getVZGDBDebugStubClass()
	rv := objc.SendIfResponds[VZGDBDebugStub](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZGDBDebugStub) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("delegate"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZGDBDebugStub) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDelegate:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZGDBDebugStub) Port() uint16 {
	rv := objc.SendIfResponds[uint16](v.ID, objc.Sel("port"))
	return rv
}
