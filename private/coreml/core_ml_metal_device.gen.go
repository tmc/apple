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

// GetCoreMLMetalDeviceClass returns the class object for CoreML.MetalDevice.
func GetCoreMLMetalDeviceClass() CoreMLMetalDeviceClass {
	return getCoreMLMetalDeviceClass()
}

type CoreMLMetalDeviceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CoreMLMetalDeviceClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CoreMLMetalDeviceClass) Alloc() CoreMLMetalDevice {
	rv := objc.SendIfResponds[CoreMLMetalDevice](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CoreMLMetalDevice struct {
	objectivec.Object
}

// CoreMLMetalDeviceFromID constructs a [CoreMLMetalDevice] from an objc.ID.
func CoreMLMetalDeviceFromID(id objc.ID) CoreMLMetalDevice {
	return CoreMLMetalDevice{objectivec.Object{ID: id}}
}

// Ensure CoreMLMetalDevice implements ICoreMLMetalDevice.
var _ ICoreMLMetalDevice = CoreMLMetalDevice{}

// An interface definition for the [CoreMLMetalDevice] class.
type ICoreMLMetalDevice interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLMetalDevice) Autorelease() CoreMLMetalDevice {
	rv := objc.SendIfResponds[CoreMLMetalDevice](c.ID, objc.Sel("autorelease"))
	return rv
}
