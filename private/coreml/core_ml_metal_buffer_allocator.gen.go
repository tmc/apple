// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLMetalBufferAllocator] class.
var (
	_CoreMLMetalBufferAllocatorClass     CoreMLMetalBufferAllocatorClass
	_CoreMLMetalBufferAllocatorClassOnce sync.Once
)

func getCoreMLMetalBufferAllocatorClass() CoreMLMetalBufferAllocatorClass {
	_CoreMLMetalBufferAllocatorClassOnce.Do(func() {
		_CoreMLMetalBufferAllocatorClass = CoreMLMetalBufferAllocatorClass{class: objc.GetClass("CoreML.MetalBufferAllocator")}
	})
	return _CoreMLMetalBufferAllocatorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLMetalBufferAllocatorClass returns the class object for CoreML.MetalBufferAllocator.
func GetCoreMLMetalBufferAllocatorClass() CoreMLMetalBufferAllocatorClass {
	return getCoreMLMetalBufferAllocatorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMetalBufferAllocatorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLMetalBufferAllocatorClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLMetalBufferAllocatorClass) Alloc() CoreMLMetalBufferAllocator {
	rv := objc.SendIfResponds[CoreMLMetalBufferAllocator](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMetalBufferAllocator struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLMetalBufferAllocatorFromID constructs a [CoreMLMetalBufferAllocator] from an objc.ID.
func CoreMLMetalBufferAllocatorFromID(id objc.ID) CoreMLMetalBufferAllocator {
	return CoreMLMetalBufferAllocator{objectivec.Object{ID: id}}
}

// Ensure CoreMLMetalBufferAllocator implements ICoreMLMetalBufferAllocator.
var _ ICoreMLMetalBufferAllocator = CoreMLMetalBufferAllocator{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLMetalBufferAllocator] class.
type ICoreMLMetalBufferAllocator interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLMetalBufferAllocator) Init() CoreMLMetalBufferAllocator {
	rv := objc.SendIfResponds[CoreMLMetalBufferAllocator](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLMetalBufferAllocator) Autorelease() CoreMLMetalBufferAllocator {
	rv := objc.SendIfResponds[CoreMLMetalBufferAllocator](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLMetalBufferAllocator creates a new CoreMLMetalBufferAllocator instance.
func NewCoreMLMetalBufferAllocator() CoreMLMetalBufferAllocator {
	class := getCoreMLMetalBufferAllocatorClass()
	rv := objc.SendIfResponds[CoreMLMetalBufferAllocator](objc.ID(class.class), objc.Sel("new"))
	return rv
}
