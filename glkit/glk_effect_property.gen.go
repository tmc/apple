// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GLKEffectProperty] class.
var (
	_GLKEffectPropertyClass     GLKEffectPropertyClass
	_GLKEffectPropertyClassOnce sync.Once
)

func getGLKEffectPropertyClass() GLKEffectPropertyClass {
	_GLKEffectPropertyClassOnce.Do(func() {
		_GLKEffectPropertyClass = GLKEffectPropertyClass{class: objc.GetClass("GLKEffectProperty")}
	})
	return _GLKEffectPropertyClass
}

// GetGLKEffectPropertyClass returns the class object for GLKEffectProperty.
func GetGLKEffectPropertyClass() GLKEffectPropertyClass {
	return getGLKEffectPropertyClass()
}

type GLKEffectPropertyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GLKEffectPropertyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GLKEffectPropertyClass) Alloc() GLKEffectProperty {
	rv := objc.Send[GLKEffectProperty](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// The abstract superclass for configuration information used in GLKit
// rendering effects.
//
// # Overview
//
// Subclasses of [GLKEffectProperty] provide one or more Objective-C
// properties that define how that state can be configured for an effect.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectProperty
type GLKEffectProperty struct {
	objectivec.Object
}

// GLKEffectPropertyFromID constructs a [GLKEffectProperty] from an objc.ID.
//
// The abstract superclass for configuration information used in GLKit
// rendering effects.
func GLKEffectPropertyFromID(id objc.ID) GLKEffectProperty {
	return GLKEffectProperty{objectivec.Object{ID: id}}
}

// NOTE: GLKEffectProperty adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GLKEffectProperty] class.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectProperty
type IGLKEffectProperty interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GLKEffectProperty) Init() GLKEffectProperty {
	rv := objc.Send[GLKEffectProperty](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GLKEffectProperty) Autorelease() GLKEffectProperty {
	rv := objc.Send[GLKEffectProperty](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGLKEffectProperty creates a new GLKEffectProperty instance.
func NewGLKEffectProperty() GLKEffectProperty {
	class := getGLKEffectPropertyClass()
	rv := objc.Send[GLKEffectProperty](objc.ID(class.class), objc.Sel("new"))
	return rv
}
