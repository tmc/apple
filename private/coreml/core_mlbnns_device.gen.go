// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLBNNSDevice] class.
var (
	_CoreMLBNNSDeviceClass     CoreMLBNNSDeviceClass
	_CoreMLBNNSDeviceClassOnce sync.Once
)

func getCoreMLBNNSDeviceClass() CoreMLBNNSDeviceClass {
	_CoreMLBNNSDeviceClassOnce.Do(func() {
		_CoreMLBNNSDeviceClass = CoreMLBNNSDeviceClass{class: objc.GetClass("CoreML.BNNSDevice")}
	})
	return _CoreMLBNNSDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLBNNSDeviceClass returns the class object for CoreML.BNNSDevice.
func GetCoreMLBNNSDeviceClass() CoreMLBNNSDeviceClass {
	return getCoreMLBNNSDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLBNNSDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLBNNSDeviceClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLBNNSDeviceClass) Alloc() CoreMLBNNSDevice {
	rv := objc.SendIfResponds[CoreMLBNNSDevice](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLBNNSDevice struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLBNNSDeviceFromID constructs a [CoreMLBNNSDevice] from an objc.ID.
func CoreMLBNNSDeviceFromID(id objc.ID) CoreMLBNNSDevice {
	return CoreMLBNNSDevice{objectivec.Object{ID: id}}
}

// Ensure CoreMLBNNSDevice implements ICoreMLBNNSDevice.
var _ ICoreMLBNNSDevice = CoreMLBNNSDevice{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLBNNSDevice] class.
type ICoreMLBNNSDevice interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLBNNSDevice) Init() CoreMLBNNSDevice {
	rv := objc.SendIfResponds[CoreMLBNNSDevice](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLBNNSDevice) Autorelease() CoreMLBNNSDevice {
	rv := objc.SendIfResponds[CoreMLBNNSDevice](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLBNNSDevice creates a new CoreMLBNNSDevice instance.
func NewCoreMLBNNSDevice() CoreMLBNNSDevice {
	class := getCoreMLBNNSDeviceClass()
	rv := objc.SendIfResponds[CoreMLBNNSDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}
