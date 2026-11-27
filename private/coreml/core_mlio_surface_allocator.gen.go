// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLIOSurfaceAllocator] class.
var (
	_CoreMLIOSurfaceAllocatorClass     CoreMLIOSurfaceAllocatorClass
	_CoreMLIOSurfaceAllocatorClassOnce sync.Once
)

func getCoreMLIOSurfaceAllocatorClass() CoreMLIOSurfaceAllocatorClass {
	_CoreMLIOSurfaceAllocatorClassOnce.Do(func() {
		_CoreMLIOSurfaceAllocatorClass = CoreMLIOSurfaceAllocatorClass{class: objc.GetClass("CoreML.IOSurfaceAllocator")}
	})
	return _CoreMLIOSurfaceAllocatorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLIOSurfaceAllocatorClass returns the class object for CoreML.IOSurfaceAllocator.
func GetCoreMLIOSurfaceAllocatorClass() CoreMLIOSurfaceAllocatorClass {
	return getCoreMLIOSurfaceAllocatorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLIOSurfaceAllocatorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLIOSurfaceAllocatorClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLIOSurfaceAllocatorClass) Alloc() CoreMLIOSurfaceAllocator {
	rv := objc.SendIfResponds[CoreMLIOSurfaceAllocator](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLIOSurfaceAllocator struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLIOSurfaceAllocatorFromID constructs a [CoreMLIOSurfaceAllocator] from an objc.ID.
func CoreMLIOSurfaceAllocatorFromID(id objc.ID) CoreMLIOSurfaceAllocator {
	return CoreMLIOSurfaceAllocator{objectivec.Object{ID: id}}
}

// Ensure CoreMLIOSurfaceAllocator implements ICoreMLIOSurfaceAllocator.
var _ ICoreMLIOSurfaceAllocator = CoreMLIOSurfaceAllocator{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLIOSurfaceAllocator] class.
type ICoreMLIOSurfaceAllocator interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLIOSurfaceAllocator) Init() CoreMLIOSurfaceAllocator {
	rv := objc.SendIfResponds[CoreMLIOSurfaceAllocator](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLIOSurfaceAllocator) Autorelease() CoreMLIOSurfaceAllocator {
	rv := objc.SendIfResponds[CoreMLIOSurfaceAllocator](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLIOSurfaceAllocator creates a new CoreMLIOSurfaceAllocator instance.
func NewCoreMLIOSurfaceAllocator() CoreMLIOSurfaceAllocator {
	class := getCoreMLIOSurfaceAllocatorClass()
	rv := objc.SendIfResponds[CoreMLIOSurfaceAllocator](objc.ID(class.class), objc.Sel("new"))
	return rv
}
