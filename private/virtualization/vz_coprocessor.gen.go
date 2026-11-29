// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZCoprocessor] class.
var (
	_VZCoprocessorClass     VZCoprocessorClass
	_VZCoprocessorClassOnce sync.Once
)

func getVZCoprocessorClass() VZCoprocessorClass {
	_VZCoprocessorClassOnce.Do(func() {
		_VZCoprocessorClass = VZCoprocessorClass{class: objc.GetClass("_VZCoprocessor")}
	})
	return _VZCoprocessorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCoprocessorClass returns the class object for _VZCoprocessor.
func GetVZCoprocessorClass() VZCoprocessorClass {
	return getVZCoprocessorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCoprocessorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCoprocessorClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCoprocessorClass) Alloc() VZCoprocessor {
	rv := objc.SendIfResponds[VZCoprocessor](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZCoprocessor._init]
type VZCoprocessor struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCoprocessorFromID constructs a [VZCoprocessor] from an objc.ID.
func VZCoprocessorFromID(id objc.ID) VZCoprocessor {
	return VZCoprocessor{objectivec.Object{ID: id}}
}

// Ensure VZCoprocessor implements IVZCoprocessor.
var _ IVZCoprocessor = VZCoprocessor{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCoprocessor] class.
//
// # Methods
//
//   - [IVZCoprocessor._init]
type IVZCoprocessor interface {
	objectivec.IObject

	// Topic: Methods

	_init() objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZCoprocessor) Init() VZCoprocessor {
	rv := objc.SendIfResponds[VZCoprocessor](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCoprocessor) Autorelease() VZCoprocessor {
	rv := objc.SendIfResponds[VZCoprocessor](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCoprocessor creates a new VZCoprocessor instance.
func NewVZCoprocessor() VZCoprocessor {
	class := getVZCoprocessorClass()
	rv := objc.SendIfResponds[VZCoprocessor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZCoprocessor) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}
