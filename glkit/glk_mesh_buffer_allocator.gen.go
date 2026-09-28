// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GLKMeshBufferAllocator] class.
var (
	_GLKMeshBufferAllocatorClass     GLKMeshBufferAllocatorClass
	_GLKMeshBufferAllocatorClassOnce sync.Once
)

func getGLKMeshBufferAllocatorClass() GLKMeshBufferAllocatorClass {
	_GLKMeshBufferAllocatorClassOnce.Do(func() {
		_GLKMeshBufferAllocatorClass = GLKMeshBufferAllocatorClass{class: objc.GetClass("GLKMeshBufferAllocator")}
	})
	return _GLKMeshBufferAllocatorClass
}

// GetGLKMeshBufferAllocatorClass returns the class object for GLKMeshBufferAllocator.
func GetGLKMeshBufferAllocatorClass() GLKMeshBufferAllocatorClass {
	return getGLKMeshBufferAllocatorClass()
}

type GLKMeshBufferAllocatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GLKMeshBufferAllocatorClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GLKMeshBufferAllocatorClass) Alloc() GLKMeshBufferAllocator {
	rv := objc.Send[GLKMeshBufferAllocator](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// See: https://developer.apple.com/documentation/GLKit/GLKMeshBufferAllocator
type GLKMeshBufferAllocator struct {
	objectivec.Object
}

// GLKMeshBufferAllocatorFromID constructs a [GLKMeshBufferAllocator] from an objc.ID.
func GLKMeshBufferAllocatorFromID(id objc.ID) GLKMeshBufferAllocator {
	return GLKMeshBufferAllocator{objectivec.Object{ID: id}}
}

// NOTE: GLKMeshBufferAllocator adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GLKMeshBufferAllocator] class.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMeshBufferAllocator
type IGLKMeshBufferAllocator interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GLKMeshBufferAllocator) Init() GLKMeshBufferAllocator {
	rv := objc.Send[GLKMeshBufferAllocator](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GLKMeshBufferAllocator) Autorelease() GLKMeshBufferAllocator {
	rv := objc.Send[GLKMeshBufferAllocator](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGLKMeshBufferAllocator creates a new GLKMeshBufferAllocator instance.
func NewGLKMeshBufferAllocator() GLKMeshBufferAllocator {
	class := getGLKMeshBufferAllocatorClass()
	rv := objc.Send[GLKMeshBufferAllocator](objc.ID(class.class), objc.Sel("new"))
	return rv
}
