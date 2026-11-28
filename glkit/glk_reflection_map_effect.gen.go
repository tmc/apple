// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GLKReflectionMapEffect] class.
var (
	_GLKReflectionMapEffectClass     GLKReflectionMapEffectClass
	_GLKReflectionMapEffectClassOnce sync.Once
)

func getGLKReflectionMapEffectClass() GLKReflectionMapEffectClass {
	_GLKReflectionMapEffectClassOnce.Do(func() {
		_GLKReflectionMapEffectClass = GLKReflectionMapEffectClass{class: objc.GetClass("GLKReflectionMapEffect")}
	})
	return _GLKReflectionMapEffectClass
}

// GetGLKReflectionMapEffectClass returns the class object for GLKReflectionMapEffect.
func GetGLKReflectionMapEffectClass() GLKReflectionMapEffectClass {
	return getGLKReflectionMapEffectClass()
}

type GLKReflectionMapEffectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GLKReflectionMapEffectClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GLKReflectionMapEffectClass) Alloc() GLKReflectionMapEffect {
	rv := objc.Send[GLKReflectionMapEffect](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// A lighting and shading system that supports reflection mapping for use in
// shader-based OpenGL rendering.
//
// # Overview
//
// In addition to any of the properties provided by the [GLKBaseEffect] class,
// your application must also configure the properties on the reflection map.
// The default value of the [GLKBaseEffect.TextureOrder] property provided by
// the base effect is modified to include the reflection map as a final
// texturing stage; your application can modify the value of that property to
// change the order in which texturing occurs.
//
// The reflection map effect is calculated in accordance to section 2.11.4 of
// the OpenGL 2.1 specification `GL_REFLECTION_MAP` glTexGen() mode. It
// requires a cube map texture to define the enclosing envelope from which to
// reflection map the scene.
//
// # Effect Properties
//
//   - [GLKReflectionMapEffect.TextureCubeMap]: The texture map to apply in the reflection stage.
//   - [GLKReflectionMapEffect.Matrix]: The reflection matrix to apply to the normals of the submitted vertices.
//   - [GLKReflectionMapEffect.SetMatrix]
//
// See: https://developer.apple.com/documentation/GLKit/GLKReflectionMapEffect
type GLKReflectionMapEffect struct {
	GLKBaseEffect
}

// GLKReflectionMapEffectFromID constructs a [GLKReflectionMapEffect] from an objc.ID.
//
// A lighting and shading system that supports reflection mapping for use in
// shader-based OpenGL rendering.
func GLKReflectionMapEffectFromID(id objc.ID) GLKReflectionMapEffect {
	return GLKReflectionMapEffect{GLKBaseEffect: GLKBaseEffectFromID(id)}
}

// NOTE: GLKReflectionMapEffect adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GLKReflectionMapEffect] class.
//
// # Effect Properties
//
//   - [IGLKReflectionMapEffect.TextureCubeMap]: The texture map to apply in the reflection stage.
//   - [IGLKReflectionMapEffect.Matrix]: The reflection matrix to apply to the normals of the submitted vertices.
//   - [IGLKReflectionMapEffect.SetMatrix]
//
// See: https://developer.apple.com/documentation/GLKit/GLKReflectionMapEffect
type IGLKReflectionMapEffect interface {
	IGLKBaseEffect

	// Topic: Effect Properties

	// The texture map to apply in the reflection stage.
	TextureCubeMap() IGLKEffectPropertyTexture
	// The reflection matrix to apply to the normals of the submitted vertices.
	Matrix() GLKMatrix3
	SetMatrix(value GLKMatrix3)
}

// Init initializes the instance.
func (g GLKReflectionMapEffect) Init() GLKReflectionMapEffect {
	rv := objc.Send[GLKReflectionMapEffect](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GLKReflectionMapEffect) Autorelease() GLKReflectionMapEffect {
	rv := objc.Send[GLKReflectionMapEffect](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGLKReflectionMapEffect creates a new GLKReflectionMapEffect instance.
func NewGLKReflectionMapEffect() GLKReflectionMapEffect {
	class := getGLKReflectionMapEffectClass()
	rv := objc.Send[GLKReflectionMapEffect](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Prepares an effect for OpenGL ES rendering.
//
// # Discussion
//
// An effect binds a compiled shader program to the context and returns. Many
// effects also bind data to other OpenGL state variables—see the
// appropriate reference for each effect class.
//
// See: https://developer.apple.com/documentation/GLKit/GLKNamedEffect/prepareToDraw()
func (g GLKReflectionMapEffect) PrepareToDraw() {
	objc.Send[struct{}](g.ID, objc.Sel("prepareToDraw"))
}

// The texture map to apply in the reflection stage.
//
// # Discussion
//
// Your application should create a complete texture cube map in its
// initialization code. Then, assign the name of this texture to the
// [GLKReflectionMapEffect.TextureCubeMap] property.
//
// See: https://developer.apple.com/documentation/GLKit/GLKReflectionMapEffect/textureCubeMap
func (g GLKReflectionMapEffect) TextureCubeMap() IGLKEffectPropertyTexture {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("textureCubeMap"))
	return GLKEffectPropertyTextureFromID(objc.ID(rv))
}

// The reflection matrix to apply to the normals of the submitted vertices.
//
// See: https://developer.apple.com/documentation/GLKit/GLKReflectionMapEffect/matrix
func (g GLKReflectionMapEffect) Matrix() GLKMatrix3 {
	rv := objc.Send[GLKMatrix3](g.ID, objc.Sel("matrix"))
	return GLKMatrix3(rv)
}
func (g GLKReflectionMapEffect) SetMatrix(value GLKMatrix3) {
	objc.Send[struct{}](g.ID, objc.Sel("setMatrix:"), value)
}
