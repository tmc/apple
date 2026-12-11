// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GLKMeshBuffer] class.
var (
	_GLKMeshBufferClass     GLKMeshBufferClass
	_GLKMeshBufferClassOnce sync.Once
)

func getGLKMeshBufferClass() GLKMeshBufferClass {
	_GLKMeshBufferClassOnce.Do(func() {
		_GLKMeshBufferClass = GLKMeshBufferClass{class: objc.GetClass("GLKMeshBuffer")}
	})
	return _GLKMeshBufferClass
}

// GetGLKMeshBufferClass returns the class object for GLKMeshBuffer.
func GetGLKMeshBufferClass() GLKMeshBufferClass {
	return getGLKMeshBufferClass()
}

type GLKMeshBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GLKMeshBufferClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GLKMeshBufferClass) Alloc() GLKMeshBuffer {
	rv := objc.Send[GLKMeshBuffer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [GLKMeshBuffer.Allocator]
//   - [GLKMeshBuffer.GlBufferName]
//   - [GLKMeshBuffer.Length]
//   - [GLKMeshBuffer.Offset]
//   - [GLKMeshBuffer.Type]
//
// See: https://developer.apple.com/documentation/GLKit/GLKMeshBuffer
type GLKMeshBuffer struct {
	objectivec.Object
}

// GLKMeshBufferFromID constructs a [GLKMeshBuffer] from an objc.ID.
func GLKMeshBufferFromID(id objc.ID) GLKMeshBuffer {
	return GLKMeshBuffer{objectivec.Object{ID: id}}
}

// NOTE: GLKMeshBuffer adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GLKMeshBuffer] class.
//
// # Instance Properties
//
//   - [IGLKMeshBuffer.Allocator]
//   - [IGLKMeshBuffer.GlBufferName]
//   - [IGLKMeshBuffer.Length]
//   - [IGLKMeshBuffer.Offset]
//   - [IGLKMeshBuffer.Type]
//
// See: https://developer.apple.com/documentation/GLKit/GLKMeshBuffer
type IGLKMeshBuffer interface {
	objectivec.IObject

	// Topic: Instance Properties

	Allocator() IGLKMeshBufferAllocator
	GlBufferName() unsafe.Pointer
	Length() uint
	Offset() uint
	Type() uint
}

// Init initializes the instance.
func (g GLKMeshBuffer) Init() GLKMeshBuffer {
	rv := objc.Send[GLKMeshBuffer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GLKMeshBuffer) Autorelease() GLKMeshBuffer {
	rv := objc.Send[GLKMeshBuffer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGLKMeshBuffer creates a new GLKMeshBuffer instance.
func NewGLKMeshBuffer() GLKMeshBuffer {
	class := getGLKMeshBufferClass()
	rv := objc.Send[GLKMeshBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/GLKit/GLKMeshBuffer/allocator
func (g GLKMeshBuffer) Allocator() IGLKMeshBufferAllocator {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("allocator"))
	return GLKMeshBufferAllocatorFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/GLKit/GLKMeshBuffer/glBufferName
func (g GLKMeshBuffer) GlBufferName() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("glBufferName"))
	return rv
}

// See: https://developer.apple.com/documentation/GLKit/GLKMeshBuffer/length
func (g GLKMeshBuffer) Length() uint {
	rv := objc.Send[uint](g.ID, objc.Sel("length"))
	return rv
}

// See: https://developer.apple.com/documentation/GLKit/GLKMeshBuffer/offset
func (g GLKMeshBuffer) Offset() uint {
	rv := objc.Send[uint](g.ID, objc.Sel("offset"))
	return rv
}

// See: https://developer.apple.com/documentation/GLKit/GLKMeshBuffer/type
func (g GLKMeshBuffer) Type() uint {
	rv := objc.Send[uint](g.ID, objc.Sel("type"))
	return rv
}
