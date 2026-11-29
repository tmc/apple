// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZMacHardwareModelDescriptor] class.
var (
	_VZMacHardwareModelDescriptorClass     VZMacHardwareModelDescriptorClass
	_VZMacHardwareModelDescriptorClassOnce sync.Once
)

func getVZMacHardwareModelDescriptorClass() VZMacHardwareModelDescriptorClass {
	_VZMacHardwareModelDescriptorClassOnce.Do(func() {
		_VZMacHardwareModelDescriptorClass = VZMacHardwareModelDescriptorClass{class: objc.GetClass("_VZMacHardwareModelDescriptor")}
	})
	return _VZMacHardwareModelDescriptorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacHardwareModelDescriptorClass returns the class object for _VZMacHardwareModelDescriptor.
func GetVZMacHardwareModelDescriptorClass() VZMacHardwareModelDescriptorClass {
	return getVZMacHardwareModelDescriptorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacHardwareModelDescriptorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacHardwareModelDescriptorClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMacHardwareModelDescriptorClass) Alloc() VZMacHardwareModelDescriptor {
	rv := objc.SendIfResponds[VZMacHardwareModelDescriptor](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZMacHardwareModelDescriptor.SetBoardID]
//   - [VZMacHardwareModelDescriptor.SetISA]
//   - [VZMacHardwareModelDescriptor.SetPlatformVersion]
//   - [VZMacHardwareModelDescriptor.SetVariantIDVariantName]
type VZMacHardwareModelDescriptor struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacHardwareModelDescriptorFromID constructs a [VZMacHardwareModelDescriptor] from an objc.ID.
func VZMacHardwareModelDescriptorFromID(id objc.ID) VZMacHardwareModelDescriptor {
	return VZMacHardwareModelDescriptor{objectivec.Object{ID: id}}
}

// Ensure VZMacHardwareModelDescriptor implements IVZMacHardwareModelDescriptor.
var _ IVZMacHardwareModelDescriptor = VZMacHardwareModelDescriptor{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMacHardwareModelDescriptor] class.
//
// # Methods
//
//   - [IVZMacHardwareModelDescriptor.SetBoardID]
//   - [IVZMacHardwareModelDescriptor.SetISA]
//   - [IVZMacHardwareModelDescriptor.SetPlatformVersion]
//   - [IVZMacHardwareModelDescriptor.SetVariantIDVariantName]
type IVZMacHardwareModelDescriptor interface {
	objectivec.IObject

	// Topic: Methods

	SetBoardID(id uint32)
	SetISA(isa int64)
	SetPlatformVersion(version uint32)
	SetVariantIDVariantName(id uint32, name objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMacHardwareModelDescriptor) Init() VZMacHardwareModelDescriptor {
	rv := objc.SendIfResponds[VZMacHardwareModelDescriptor](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMacHardwareModelDescriptor) Autorelease() VZMacHardwareModelDescriptor {
	rv := objc.SendIfResponds[VZMacHardwareModelDescriptor](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMacHardwareModelDescriptor creates a new VZMacHardwareModelDescriptor instance.
func NewVZMacHardwareModelDescriptor() VZMacHardwareModelDescriptor {
	class := getVZMacHardwareModelDescriptorClass()
	rv := objc.SendIfResponds[VZMacHardwareModelDescriptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacHardwareModelDescriptor) SetBoardID(id uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setBoardID:"), id)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacHardwareModelDescriptor) SetISA(isa int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setISA:"), isa)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacHardwareModelDescriptor) SetPlatformVersion(version uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setPlatformVersion:"), version)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacHardwareModelDescriptor) SetVariantIDVariantName(id uint32, name objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setVariantID:variantName:"), id, name)
}
