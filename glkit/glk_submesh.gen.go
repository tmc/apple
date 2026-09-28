// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GLKSubmesh] class.
var (
	_GLKSubmeshClass     GLKSubmeshClass
	_GLKSubmeshClassOnce sync.Once
)

func getGLKSubmeshClass() GLKSubmeshClass {
	_GLKSubmeshClassOnce.Do(func() {
		_GLKSubmeshClass = GLKSubmeshClass{class: objc.GetClass("GLKSubmesh")}
	})
	return _GLKSubmeshClass
}

// GetGLKSubmeshClass returns the class object for GLKSubmesh.
func GetGLKSubmeshClass() GLKSubmeshClass {
	return getGLKSubmeshClass()
}

type GLKSubmeshClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GLKSubmeshClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GLKSubmeshClass) Alloc() GLKSubmesh {
	rv := objc.Send[GLKSubmesh](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [GLKSubmesh.ElementBuffer]
//   - [GLKSubmesh.ElementCount]
//   - [GLKSubmesh.Mesh]
//   - [GLKSubmesh.Mode]
//   - [GLKSubmesh.Name]
//   - [GLKSubmesh.Type]
//
// See: https://developer.apple.com/documentation/GLKit/GLKSubmesh
type GLKSubmesh struct {
	objectivec.Object
}

// GLKSubmeshFromID constructs a [GLKSubmesh] from an objc.ID.
func GLKSubmeshFromID(id objc.ID) GLKSubmesh {
	return GLKSubmesh{objectivec.Object{ID: id}}
}

// NOTE: GLKSubmesh adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GLKSubmesh] class.
//
// # Instance Properties
//
//   - [IGLKSubmesh.ElementBuffer]
//   - [IGLKSubmesh.ElementCount]
//   - [IGLKSubmesh.Mesh]
//   - [IGLKSubmesh.Mode]
//   - [IGLKSubmesh.Name]
//   - [IGLKSubmesh.Type]
//
// See: https://developer.apple.com/documentation/GLKit/GLKSubmesh
type IGLKSubmesh interface {
	objectivec.IObject

	// Topic: Instance Properties

	ElementBuffer() IGLKMeshBuffer
	ElementCount() unsafe.Pointer
	Mesh() IGLKMesh
	Mode() unsafe.Pointer
	Name() string
	Type() unsafe.Pointer
}

// Init initializes the instance.
func (g GLKSubmesh) Init() GLKSubmesh {
	rv := objc.Send[GLKSubmesh](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GLKSubmesh) Autorelease() GLKSubmesh {
	rv := objc.Send[GLKSubmesh](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGLKSubmesh creates a new GLKSubmesh instance.
func NewGLKSubmesh() GLKSubmesh {
	class := getGLKSubmeshClass()
	rv := objc.Send[GLKSubmesh](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/GLKit/GLKSubmesh/elementBuffer
func (g GLKSubmesh) ElementBuffer() IGLKMeshBuffer {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("elementBuffer"))
	return GLKMeshBufferFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/GLKit/GLKSubmesh/elementCount
func (g GLKSubmesh) ElementCount() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("elementCount"))
	return rv
}

// See: https://developer.apple.com/documentation/GLKit/GLKSubmesh/mesh
func (g GLKSubmesh) Mesh() IGLKMesh {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("mesh"))
	return GLKMeshFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/GLKit/GLKSubmesh/mode
func (g GLKSubmesh) Mode() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("mode"))
	return rv
}

// See: https://developer.apple.com/documentation/GLKit/GLKSubmesh/name
func (g GLKSubmesh) Name() string {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/GLKit/GLKSubmesh/type
func (g GLKSubmesh) Type() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("type"))
	return rv
}
