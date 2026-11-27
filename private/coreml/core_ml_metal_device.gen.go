// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLMetalDevice] class.
var (
	_CoreMLMetalDeviceClass     CoreMLMetalDeviceClass
	_CoreMLMetalDeviceClassOnce sync.Once
)

func getCoreMLMetalDeviceClass() CoreMLMetalDeviceClass {
	_CoreMLMetalDeviceClassOnce.Do(func() {
		_CoreMLMetalDeviceClass = CoreMLMetalDeviceClass{class: objc.GetClass("CoreML.MetalDevice")}
	})
	return _CoreMLMetalDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLMetalDeviceClass returns the class object for CoreML.MetalDevice.
func GetCoreMLMetalDeviceClass() CoreMLMetalDeviceClass {
	return getCoreMLMetalDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMetalDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLMetalDeviceClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLMetalDeviceClass) Alloc() CoreMLMetalDevice {
	rv := objc.SendIfResponds[CoreMLMetalDevice](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMetalDevice struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLMetalDeviceFromID constructs a [CoreMLMetalDevice] from an objc.ID.
func CoreMLMetalDeviceFromID(id objc.ID) CoreMLMetalDevice {
	return CoreMLMetalDevice{objectivec.Object{ID: id}}
}

// Ensure CoreMLMetalDevice implements ICoreMLMetalDevice.
var _ ICoreMLMetalDevice = CoreMLMetalDevice{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLMetalDevice] class.
type ICoreMLMetalDevice interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLMetalDevice) Init() CoreMLMetalDevice {
	rv := objc.SendIfResponds[CoreMLMetalDevice](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLMetalDevice) Autorelease() CoreMLMetalDevice {
	rv := objc.SendIfResponds[CoreMLMetalDevice](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLMetalDevice creates a new CoreMLMetalDevice instance.
func NewCoreMLMetalDevice() CoreMLMetalDevice {
	class := getCoreMLMetalDeviceClass()
	rv := objc.SendIfResponds[CoreMLMetalDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}
