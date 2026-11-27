// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZVirtioSoundDevice] class.
var (
	_VZVirtioSoundDeviceClass     VZVirtioSoundDeviceClass
	_VZVirtioSoundDeviceClassOnce sync.Once
)

func getVZVirtioSoundDeviceClass() VZVirtioSoundDeviceClass {
	_VZVirtioSoundDeviceClassOnce.Do(func() {
		_VZVirtioSoundDeviceClass = VZVirtioSoundDeviceClass{class: objc.GetClass("_VZVirtioSoundDevice")}
	})
	return _VZVirtioSoundDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVirtioSoundDeviceClass returns the class object for _VZVirtioSoundDevice.
func GetVZVirtioSoundDeviceClass() VZVirtioSoundDeviceClass {
	return getVZVirtioSoundDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtioSoundDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVirtioSoundDeviceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZVirtioSoundDeviceClass) Alloc() VZVirtioSoundDevice {
	rv := objc.SendIfResponds[VZVirtioSoundDevice](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtioSoundDevice struct {
	VZAudioDevice
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtioSoundDeviceFromID constructs a [VZVirtioSoundDevice] from an objc.ID.
func VZVirtioSoundDeviceFromID(id objc.ID) VZVirtioSoundDevice {
	return VZVirtioSoundDevice{VZAudioDevice: VZAudioDeviceFromID(id)}
}

// Ensure VZVirtioSoundDevice implements IVZVirtioSoundDevice.
var _ IVZVirtioSoundDevice = VZVirtioSoundDevice{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZVirtioSoundDevice] class.
type IVZVirtioSoundDevice interface {
	IVZAudioDevice
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZVirtioSoundDevice) Init() VZVirtioSoundDevice {
	rv := objc.SendIfResponds[VZVirtioSoundDevice](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZVirtioSoundDevice) Autorelease() VZVirtioSoundDevice {
	rv := objc.SendIfResponds[VZVirtioSoundDevice](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVirtioSoundDevice creates a new VZVirtioSoundDevice instance.
func NewVZVirtioSoundDevice() VZVirtioSoundDevice {
	class := getVZVirtioSoundDeviceClass()
	rv := objc.SendIfResponds[VZVirtioSoundDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}
