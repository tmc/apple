// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GLKEffectPropertyTransform] class.
var (
	_GLKEffectPropertyTransformClass     GLKEffectPropertyTransformClass
	_GLKEffectPropertyTransformClassOnce sync.Once
)

func getGLKEffectPropertyTransformClass() GLKEffectPropertyTransformClass {
	_GLKEffectPropertyTransformClassOnce.Do(func() {
		_GLKEffectPropertyTransformClass = GLKEffectPropertyTransformClass{class: objc.GetClass("GLKEffectPropertyTransform")}
	})
	return _GLKEffectPropertyTransformClass
}

// GetGLKEffectPropertyTransformClass returns the class object for GLKEffectPropertyTransform.
func GetGLKEffectPropertyTransformClass() GLKEffectPropertyTransformClass {
	return getGLKEffectPropertyTransformClass()
}

type GLKEffectPropertyTransformClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GLKEffectPropertyTransformClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GLKEffectPropertyTransformClass) Alloc() GLKEffectPropertyTransform {
	rv := objc.Send[GLKEffectPropertyTransform](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// Coordinate transform information for use in GLKit rendering effects.
//
// # Overview
//
// The [GLKEffectPropertyTransform] class defines properties that provide the
// coordinate transformations to be performed when rendering the effect.
//
// # Configuring Modelview Properties
//
//   - [GLKEffectPropertyTransform.ModelviewMatrix]: The matrix used to transform position coordinates from world space to eye space.
//   - [GLKEffectPropertyTransform.SetModelviewMatrix]
//   - [GLKEffectPropertyTransform.NormalMatrix]: The matrix used to transform normal coordinates from world space to eye space.
//
// # Configuring the Projection Matrix
//
//   - [GLKEffectPropertyTransform.ProjectionMatrix]: The matrix used to transform position coordinates from eye space to projection space.
//   - [GLKEffectPropertyTransform.SetProjectionMatrix]
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyTransform
type GLKEffectPropertyTransform struct {
	GLKEffectProperty
}

// GLKEffectPropertyTransformFromID constructs a [GLKEffectPropertyTransform] from an objc.ID.
//
// Coordinate transform information for use in GLKit rendering effects.
func GLKEffectPropertyTransformFromID(id objc.ID) GLKEffectPropertyTransform {
	return GLKEffectPropertyTransform{GLKEffectProperty: GLKEffectPropertyFromID(id)}
}

// NOTE: GLKEffectPropertyTransform adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GLKEffectPropertyTransform] class.
//
// # Configuring Modelview Properties
//
//   - [IGLKEffectPropertyTransform.ModelviewMatrix]: The matrix used to transform position coordinates from world space to eye space.
//   - [IGLKEffectPropertyTransform.SetModelviewMatrix]
//   - [IGLKEffectPropertyTransform.NormalMatrix]: The matrix used to transform normal coordinates from world space to eye space.
//
// # Configuring the Projection Matrix
//
//   - [IGLKEffectPropertyTransform.ProjectionMatrix]: The matrix used to transform position coordinates from eye space to projection space.
//   - [IGLKEffectPropertyTransform.SetProjectionMatrix]
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyTransform
type IGLKEffectPropertyTransform interface {
	IGLKEffectProperty

	// Topic: Configuring Modelview Properties

	// The matrix used to transform position coordinates from world space to eye space.
	ModelviewMatrix() GLKMatrix4
	SetModelviewMatrix(value GLKMatrix4)
	// The matrix used to transform normal coordinates from world space to eye space.
	NormalMatrix() GLKMatrix3

	// Topic: Configuring the Projection Matrix

	// The matrix used to transform position coordinates from eye space to projection space.
	ProjectionMatrix() GLKMatrix4
	SetProjectionMatrix(value GLKMatrix4)
}

// Init initializes the instance.
func (g GLKEffectPropertyTransform) Init() GLKEffectPropertyTransform {
	rv := objc.Send[GLKEffectPropertyTransform](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GLKEffectPropertyTransform) Autorelease() GLKEffectPropertyTransform {
	rv := objc.Send[GLKEffectPropertyTransform](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGLKEffectPropertyTransform creates a new GLKEffectPropertyTransform instance.
func NewGLKEffectPropertyTransform() GLKEffectPropertyTransform {
	class := getGLKEffectPropertyTransformClass()
	rv := objc.Send[GLKEffectPropertyTransform](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// The matrix used to transform position coordinates from world space to eye
// space.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyTransform/modelviewMatrix
func (g GLKEffectPropertyTransform) ModelviewMatrix() GLKMatrix4 {
	rv := objc.Send[GLKMatrix4](g.ID, objc.Sel("modelviewMatrix"))
	return GLKMatrix4(rv)
}
func (g GLKEffectPropertyTransform) SetModelviewMatrix(value GLKMatrix4) {
	objc.Send[struct{}](g.ID, objc.Sel("setModelviewMatrix:"), value)
}

// The matrix used to transform normal coordinates from world space to eye
// space.
//
// # Discussion
//
// The normal matrix is derived from the
// [GLKEffectPropertyTransform.ModelviewMatrix] property and is automatically
// calculated when needed.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyTransform/normalMatrix
func (g GLKEffectPropertyTransform) NormalMatrix() GLKMatrix3 {
	rv := objc.Send[GLKMatrix3](g.ID, objc.Sel("normalMatrix"))
	return GLKMatrix3(rv)
}

// The matrix used to transform position coordinates from eye space to
// projection space.
//
// # Discussion
//
// Convenience functions for creating perspective and orthographic projection
// matrices can be found in [GLKMatrix4].
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyTransform/projectionMatrix
//
// [GLKMatrix4]: https://developer.apple.com/documentation/GLKit/glkmatrix4-pce
func (g GLKEffectPropertyTransform) ProjectionMatrix() GLKMatrix4 {
	rv := objc.Send[GLKMatrix4](g.ID, objc.Sel("projectionMatrix"))
	return GLKMatrix4(rv)
}
func (g GLKEffectPropertyTransform) SetProjectionMatrix(value GLKMatrix4) {
	objc.Send[struct{}](g.ID, objc.Sel("setProjectionMatrix:"), value)
}
