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
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyTransform
type IGLKEffectPropertyTransform interface {
	IGLKEffectProperty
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
