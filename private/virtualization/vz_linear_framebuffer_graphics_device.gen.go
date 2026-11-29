// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZLinearFramebufferGraphicsDevice] class.
var (
	_VZLinearFramebufferGraphicsDeviceClass     VZLinearFramebufferGraphicsDeviceClass
	_VZLinearFramebufferGraphicsDeviceClassOnce sync.Once
)

func getVZLinearFramebufferGraphicsDeviceClass() VZLinearFramebufferGraphicsDeviceClass {
	_VZLinearFramebufferGraphicsDeviceClassOnce.Do(func() {
		_VZLinearFramebufferGraphicsDeviceClass = VZLinearFramebufferGraphicsDeviceClass{class: objc.GetClass("_VZLinearFramebufferGraphicsDevice")}
	})
	return _VZLinearFramebufferGraphicsDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZLinearFramebufferGraphicsDeviceClass returns the class object for _VZLinearFramebufferGraphicsDevice.
func GetVZLinearFramebufferGraphicsDeviceClass() VZLinearFramebufferGraphicsDeviceClass {
	return getVZLinearFramebufferGraphicsDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZLinearFramebufferGraphicsDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZLinearFramebufferGraphicsDeviceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZLinearFramebufferGraphicsDeviceClass) Alloc() VZLinearFramebufferGraphicsDevice {
	rv := objc.SendIfResponds[VZLinearFramebufferGraphicsDevice](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZLinearFramebufferGraphicsDevice struct {
	publicapi.VZGraphicsDevice
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZLinearFramebufferGraphicsDeviceFromID constructs a [VZLinearFramebufferGraphicsDevice] from an objc.ID.
func VZLinearFramebufferGraphicsDeviceFromID(id objc.ID) VZLinearFramebufferGraphicsDevice {
	return VZLinearFramebufferGraphicsDevice{VZGraphicsDevice: publicapi.VZGraphicsDeviceFromID(id)}
}

// Ensure VZLinearFramebufferGraphicsDevice implements IVZLinearFramebufferGraphicsDevice.
var _ IVZLinearFramebufferGraphicsDevice = VZLinearFramebufferGraphicsDevice{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZLinearFramebufferGraphicsDevice] class.
type IVZLinearFramebufferGraphicsDevice interface {
	publicapi.IVZGraphicsDevice
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZLinearFramebufferGraphicsDevice) Init() VZLinearFramebufferGraphicsDevice {
	rv := objc.SendIfResponds[VZLinearFramebufferGraphicsDevice](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZLinearFramebufferGraphicsDevice) Autorelease() VZLinearFramebufferGraphicsDevice {
	rv := objc.SendIfResponds[VZLinearFramebufferGraphicsDevice](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZLinearFramebufferGraphicsDevice creates a new VZLinearFramebufferGraphicsDevice instance.
func NewVZLinearFramebufferGraphicsDevice() VZLinearFramebufferGraphicsDevice {
	class := getVZLinearFramebufferGraphicsDeviceClass()
	rv := objc.SendIfResponds[VZLinearFramebufferGraphicsDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}
