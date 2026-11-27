// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DeviceBufferAllocator] class.
var (
	_DeviceBufferAllocatorClass     DeviceBufferAllocatorClass
	_DeviceBufferAllocatorClassOnce sync.Once
)

func getDeviceBufferAllocatorClass() DeviceBufferAllocatorClass {
	_DeviceBufferAllocatorClassOnce.Do(func() {
		_DeviceBufferAllocatorClass = DeviceBufferAllocatorClass{class: objc.GetClass("_TtCC6CoreML20MetalBufferAllocatorP33_A51CFE3A15A17F772B9DA6A512713F5921DeviceBufferAllocator")}
	})
	return _DeviceBufferAllocatorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetDeviceBufferAllocatorClass returns the class object for _TtCC6CoreML20MetalBufferAllocatorP33_A51CFE3A15A17F772B9DA6A512713F5921DeviceBufferAllocator.
func GetDeviceBufferAllocatorClass() DeviceBufferAllocatorClass {
	return getDeviceBufferAllocatorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type DeviceBufferAllocatorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (dc DeviceBufferAllocatorClass) Class() objc.Class {
	return dc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (dc DeviceBufferAllocatorClass) Alloc() DeviceBufferAllocator {
	rv := objc.SendIfResponds[DeviceBufferAllocator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type DeviceBufferAllocator struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DeviceBufferAllocatorFromID constructs a [DeviceBufferAllocator] from an objc.ID.
func DeviceBufferAllocatorFromID(id objc.ID) DeviceBufferAllocator {
	return DeviceBufferAllocator{objectivec.Object{ID: id}}
}

// Ensure DeviceBufferAllocator implements IDeviceBufferAllocator.
var _ IDeviceBufferAllocator = DeviceBufferAllocator{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [DeviceBufferAllocator] class.
type IDeviceBufferAllocator interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (d DeviceBufferAllocator) Init() DeviceBufferAllocator {
	rv := objc.SendIfResponds[DeviceBufferAllocator](d.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (d DeviceBufferAllocator) Autorelease() DeviceBufferAllocator {
	rv := objc.SendIfResponds[DeviceBufferAllocator](d.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewDeviceBufferAllocator creates a new DeviceBufferAllocator instance.
func NewDeviceBufferAllocator() DeviceBufferAllocator {
	class := getDeviceBufferAllocatorClass()
	rv := objc.SendIfResponds[DeviceBufferAllocator](objc.ID(class.class), objc.Sel("new"))
	return rv
}
