// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZLinearFramebufferGraphicsDisplay] class.
var (
	_VZLinearFramebufferGraphicsDisplayClass     VZLinearFramebufferGraphicsDisplayClass
	_VZLinearFramebufferGraphicsDisplayClassOnce sync.Once
)

func getVZLinearFramebufferGraphicsDisplayClass() VZLinearFramebufferGraphicsDisplayClass {
	_VZLinearFramebufferGraphicsDisplayClassOnce.Do(func() {
		_VZLinearFramebufferGraphicsDisplayClass = VZLinearFramebufferGraphicsDisplayClass{class: objc.GetClass("_VZLinearFramebufferGraphicsDisplay")}
	})
	return _VZLinearFramebufferGraphicsDisplayClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZLinearFramebufferGraphicsDisplayClass returns the class object for _VZLinearFramebufferGraphicsDisplay.
func GetVZLinearFramebufferGraphicsDisplayClass() VZLinearFramebufferGraphicsDisplayClass {
	return getVZLinearFramebufferGraphicsDisplayClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZLinearFramebufferGraphicsDisplayClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZLinearFramebufferGraphicsDisplayClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZLinearFramebufferGraphicsDisplayClass) Alloc() VZLinearFramebufferGraphicsDisplay {
	rv := objc.SendIfResponds[VZLinearFramebufferGraphicsDisplay](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
type VZLinearFramebufferGraphicsDisplay struct {
	publicapi.VZGraphicsDisplay
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZLinearFramebufferGraphicsDisplayFromID constructs a [VZLinearFramebufferGraphicsDisplay] from an objc.ID.
func VZLinearFramebufferGraphicsDisplayFromID(id objc.ID) VZLinearFramebufferGraphicsDisplay {
	return VZLinearFramebufferGraphicsDisplay{VZGraphicsDisplay: publicapi.VZGraphicsDisplayFromID(id)}
}

// Ensure VZLinearFramebufferGraphicsDisplay implements IVZLinearFramebufferGraphicsDisplay.
var _ IVZLinearFramebufferGraphicsDisplay = VZLinearFramebufferGraphicsDisplay{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZLinearFramebufferGraphicsDisplay] class.
//
// # Methods
type IVZLinearFramebufferGraphicsDisplay interface {
	publicapi.IVZGraphicsDisplay

	// Topic: Methods

}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZLinearFramebufferGraphicsDisplay) Init() VZLinearFramebufferGraphicsDisplay {
	rv := objc.SendIfResponds[VZLinearFramebufferGraphicsDisplay](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZLinearFramebufferGraphicsDisplay) Autorelease() VZLinearFramebufferGraphicsDisplay {
	rv := objc.SendIfResponds[VZLinearFramebufferGraphicsDisplay](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZLinearFramebufferGraphicsDisplay creates a new VZLinearFramebufferGraphicsDisplay instance.
func NewVZLinearFramebufferGraphicsDisplay() VZLinearFramebufferGraphicsDisplay {
	class := getVZLinearFramebufferGraphicsDisplayClass()
	rv := objc.SendIfResponds[VZLinearFramebufferGraphicsDisplay](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZLinearFramebufferGraphicsDisplayWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid(machine objectivec.IObject, index uint64, index2 uint64, uuid objectivec.IObject) VZLinearFramebufferGraphicsDisplay {
	instance := getVZLinearFramebufferGraphicsDisplayClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVirtualMachine:graphicsDeviceIndex:framebufferIndex:uuid:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZLinearFramebufferGraphicsDisplay{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVirtualMachine:graphicsDeviceIndex:framebufferIndex:uuid:"), machine, index, index2, uuid)
	return VZLinearFramebufferGraphicsDisplayFromID(rv)
}
