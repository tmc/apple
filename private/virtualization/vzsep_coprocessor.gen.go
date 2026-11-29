// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZSEPCoprocessor] class.
var (
	_VZSEPCoprocessorClass     VZSEPCoprocessorClass
	_VZSEPCoprocessorClassOnce sync.Once
)

func getVZSEPCoprocessorClass() VZSEPCoprocessorClass {
	_VZSEPCoprocessorClassOnce.Do(func() {
		_VZSEPCoprocessorClass = VZSEPCoprocessorClass{class: objc.GetClass("_VZSEPCoprocessor")}
	})
	return _VZSEPCoprocessorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZSEPCoprocessorClass returns the class object for _VZSEPCoprocessor.
func GetVZSEPCoprocessorClass() VZSEPCoprocessorClass {
	return getVZSEPCoprocessorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZSEPCoprocessorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZSEPCoprocessorClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZSEPCoprocessorClass) Alloc() VZSEPCoprocessor {
	rv := objc.SendIfResponds[VZSEPCoprocessor](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZSEPCoprocessor.DebugStub]
type VZSEPCoprocessor struct {
	VZCoprocessor
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZSEPCoprocessorFromID constructs a [VZSEPCoprocessor] from an objc.ID.
func VZSEPCoprocessorFromID(id objc.ID) VZSEPCoprocessor {
	return VZSEPCoprocessor{VZCoprocessor: VZCoprocessorFromID(id)}
}

// Ensure VZSEPCoprocessor implements IVZSEPCoprocessor.
var _ IVZSEPCoprocessor = VZSEPCoprocessor{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZSEPCoprocessor] class.
//
// # Methods
//
//   - [IVZSEPCoprocessor.DebugStub]
type IVZSEPCoprocessor interface {
	IVZCoprocessor

	// Topic: Methods

	DebugStub() IVZDebugStub
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZSEPCoprocessor) Init() VZSEPCoprocessor {
	rv := objc.SendIfResponds[VZSEPCoprocessor](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZSEPCoprocessor) Autorelease() VZSEPCoprocessor {
	rv := objc.SendIfResponds[VZSEPCoprocessor](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZSEPCoprocessor creates a new VZSEPCoprocessor instance.
func NewVZSEPCoprocessor() VZSEPCoprocessor {
	class := getVZSEPCoprocessorClass()
	rv := objc.SendIfResponds[VZSEPCoprocessor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSEPCoprocessor) DebugStub() IVZDebugStub {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugStub"))
	return VZDebugStubFromID(objc.ID(rv))
}
