// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GLKMesh] class.
var (
	_GLKMeshClass     GLKMeshClass
	_GLKMeshClassOnce sync.Once
)

func getGLKMeshClass() GLKMeshClass {
	_GLKMeshClassOnce.Do(func() {
		_GLKMeshClass = GLKMeshClass{class: objc.GetClass("GLKMesh")}
	})
	return _GLKMeshClass
}

// GetGLKMeshClass returns the class object for GLKMesh.
func GetGLKMeshClass() GLKMeshClass {
	return getGLKMeshClass()
}

type GLKMeshClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GLKMeshClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GLKMeshClass) Alloc() GLKMesh {
	rv := objc.Send[GLKMesh](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [GLKMesh.Name]
//   - [GLKMesh.Submeshes]
//   - [GLKMesh.VertexBuffers]
//   - [GLKMesh.VertexCount]
//   - [GLKMesh.VertexDescriptor]
//
// See: https://developer.apple.com/documentation/GLKit/GLKMesh
type GLKMesh struct {
	objectivec.Object
}

// GLKMeshFromID constructs a [GLKMesh] from an objc.ID.
func GLKMeshFromID(id objc.ID) GLKMesh {
	return GLKMesh{objectivec.Object{ID: id}}
}

// NOTE: GLKMesh adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GLKMesh] class.
//
// # Instance Properties
//
//   - [IGLKMesh.Name]
//   - [IGLKMesh.Submeshes]
//   - [IGLKMesh.VertexBuffers]
//   - [IGLKMesh.VertexCount]
//   - [IGLKMesh.VertexDescriptor]
//
// See: https://developer.apple.com/documentation/GLKit/GLKMesh
type IGLKMesh interface {
	objectivec.IObject

	// Topic: Instance Properties

	Name() string
	Submeshes() []GLKSubmesh
	VertexBuffers() []GLKMeshBuffer
	VertexCount() uint
	VertexDescriptor() objc.ID
}

// Init initializes the instance.
func (g GLKMesh) Init() GLKMesh {
	rv := objc.Send[GLKMesh](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GLKMesh) Autorelease() GLKMesh {
	rv := objc.Send[GLKMesh](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGLKMesh creates a new GLKMesh instance.
func NewGLKMesh() GLKMesh {
	class := getGLKMeshClass()
	rv := objc.Send[GLKMesh](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/GLKit/GLKMesh/init(mesh:)
func NewGLKMeshWithMeshError(mesh objectivec.IObject) (GLKMesh, error) {
	var errorPtr objc.ID
	instance := getGLKMeshClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithMesh:error:"), mesh, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return GLKMesh{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return GLKMesh{}, objc.ErrInitFailed
	}
	return GLKMeshFromID(rv), nil
}

// See: https://developer.apple.com/documentation/GLKit/GLKMesh/name
func (g GLKMesh) Name() string {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/GLKit/GLKMesh/submeshes
func (g GLKMesh) Submeshes() []GLKSubmesh {
	rv := objc.Send[[]objc.ID](g.ID, objc.Sel("submeshes"))
	return objc.ConvertSlice(rv, func(id objc.ID) GLKSubmesh {
		return GLKSubmeshFromID(id)
	})
}

// See: https://developer.apple.com/documentation/GLKit/GLKMesh/vertexBuffers
func (g GLKMesh) VertexBuffers() []GLKMeshBuffer {
	rv := objc.Send[[]objc.ID](g.ID, objc.Sel("vertexBuffers"))
	return objc.ConvertSlice(rv, func(id objc.ID) GLKMeshBuffer {
		return GLKMeshBufferFromID(id)
	})
}

// See: https://developer.apple.com/documentation/GLKit/GLKMesh/vertexCount
func (g GLKMesh) VertexCount() uint {
	rv := objc.Send[uint](g.ID, objc.Sel("vertexCount"))
	return rv
}

// See: https://developer.apple.com/documentation/GLKit/GLKMesh/vertexDescriptor
func (g GLKMesh) VertexDescriptor() objc.ID {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("vertexDescriptor"))
	return rv
}
