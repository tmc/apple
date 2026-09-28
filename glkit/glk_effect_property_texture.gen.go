// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GLKEffectPropertyTexture] class.
var (
	_GLKEffectPropertyTextureClass     GLKEffectPropertyTextureClass
	_GLKEffectPropertyTextureClassOnce sync.Once
)

func getGLKEffectPropertyTextureClass() GLKEffectPropertyTextureClass {
	_GLKEffectPropertyTextureClassOnce.Do(func() {
		_GLKEffectPropertyTextureClass = GLKEffectPropertyTextureClass{class: objc.GetClass("GLKEffectPropertyTexture")}
	})
	return _GLKEffectPropertyTextureClass
}

// GetGLKEffectPropertyTextureClass returns the class object for GLKEffectPropertyTexture.
func GetGLKEffectPropertyTextureClass() GLKEffectPropertyTextureClass {
	return getGLKEffectPropertyTextureClass()
}

type GLKEffectPropertyTextureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GLKEffectPropertyTextureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GLKEffectPropertyTextureClass) Alloc() GLKEffectPropertyTexture {
	rv := objc.Send[GLKEffectPropertyTexture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// Texture drawing parameters for use in GLKit rendering effects.
//
// # Overview
//
// The [GLKEffectPropertyTexture] class defines properties that are used to
// configure an OpenGL texturing operation. The texturing operation combines
// an input color and a color sampled from the texture and outputs a new color
// to the next stage of calculations. The [GLKEffectPropertyTexture.EnvMode]
// property determines the function used to calculate the output color from
// the two input colors.
//
// If an effect only includes a single texture property, then the input color
// is the lighting color calculated by the lighting stage of the graphics
// pipeline. An effect can also include multiple [GLKEffectPropertyTexture]
// objects. When an effect includes multiple properties, the first texture
// stage uses the lighting color as the first input color. Each texture stage
// after that uses the output of the previous stage as the input color.
//
// # Configuring Texture Properties
//
//   - [GLKEffectPropertyTexture.Enabled]: A Boolean value that indicates whether this texture is used to texture drawn primitives.
//   - [GLKEffectPropertyTexture.SetEnabled]
//   - [GLKEffectPropertyTexture.EnvMode]: The mode the texture uses to compute its output fragment color. See [GLKTextureEnvMode](<https://developer.apple.com/documentation/GLKit/GLKTextureEnvMode>).
//   - [GLKEffectPropertyTexture.SetEnvMode]
//   - [GLKEffectPropertyTexture.Name]: The OpenGL name for the texture being sampled by this texture stage.
//   - [GLKEffectPropertyTexture.SetName]
//   - [GLKEffectPropertyTexture.Target]: The kind of texture pointed to by the texture stage. See [GLKTextureTarget](<https://developer.apple.com/documentation/GLKit/GLKTextureTarget>).
//   - [GLKEffectPropertyTexture.SetTarget]
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyTexture
type GLKEffectPropertyTexture struct {
	GLKEffectProperty
}

// GLKEffectPropertyTextureFromID constructs a [GLKEffectPropertyTexture] from an objc.ID.
//
// Texture drawing parameters for use in GLKit rendering effects.
func GLKEffectPropertyTextureFromID(id objc.ID) GLKEffectPropertyTexture {
	return GLKEffectPropertyTexture{GLKEffectProperty: GLKEffectPropertyFromID(id)}
}

// NOTE: GLKEffectPropertyTexture adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GLKEffectPropertyTexture] class.
//
// # Configuring Texture Properties
//
//   - [IGLKEffectPropertyTexture.Enabled]: A Boolean value that indicates whether this texture is used to texture drawn primitives.
//   - [IGLKEffectPropertyTexture.SetEnabled]
//   - [IGLKEffectPropertyTexture.EnvMode]: The mode the texture uses to compute its output fragment color. See [GLKTextureEnvMode](<https://developer.apple.com/documentation/GLKit/GLKTextureEnvMode>).
//   - [IGLKEffectPropertyTexture.SetEnvMode]
//   - [IGLKEffectPropertyTexture.Name]: The OpenGL name for the texture being sampled by this texture stage.
//   - [IGLKEffectPropertyTexture.SetName]
//   - [IGLKEffectPropertyTexture.Target]: The kind of texture pointed to by the texture stage. See [GLKTextureTarget](<https://developer.apple.com/documentation/GLKit/GLKTextureTarget>).
//   - [IGLKEffectPropertyTexture.SetTarget]
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyTexture
type IGLKEffectPropertyTexture interface {
	IGLKEffectProperty

	// Topic: Configuring Texture Properties

	// A Boolean value that indicates whether this texture is used to texture drawn primitives.
	Enabled() unsafe.Pointer
	SetEnabled(value unsafe.Pointer)
	// The mode the texture uses to compute its output fragment color. See [GLKTextureEnvMode](<https://developer.apple.com/documentation/GLKit/GLKTextureEnvMode>).
	EnvMode() GLKTextureEnvMode
	SetEnvMode(value GLKTextureEnvMode)
	// The OpenGL name for the texture being sampled by this texture stage.
	Name() unsafe.Pointer
	SetName(value unsafe.Pointer)
	// The kind of texture pointed to by the texture stage. See [GLKTextureTarget](<https://developer.apple.com/documentation/GLKit/GLKTextureTarget>).
	Target() GLKTextureTarget
	SetTarget(value GLKTextureTarget)
}

// Init initializes the instance.
func (g GLKEffectPropertyTexture) Init() GLKEffectPropertyTexture {
	rv := objc.Send[GLKEffectPropertyTexture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GLKEffectPropertyTexture) Autorelease() GLKEffectPropertyTexture {
	rv := objc.Send[GLKEffectPropertyTexture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGLKEffectPropertyTexture creates a new GLKEffectPropertyTexture instance.
func NewGLKEffectPropertyTexture() GLKEffectPropertyTexture {
	class := getGLKEffectPropertyTextureClass()
	rv := objc.Send[GLKEffectPropertyTexture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// A Boolean value that indicates whether this texture is used to texture
// drawn primitives.
//
// # Discussion
//
// If the value is `GL_TRUE`, then the texture is applied to the primitive. If
// the value is `GL_FALSE`, the texture is skipped. The default value is
// `GL_TRUE`.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyTexture/enabled
func (g GLKEffectPropertyTexture) Enabled() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("enabled"))
	return rv
}
func (g GLKEffectPropertyTexture) SetEnabled(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setEnabled:"), value)
}

// The mode the texture uses to compute its output fragment color. See
// [GLKTextureEnvMode].
//
// # Discussion
//
// The default value is [GLKTextureEnvMode.modulate].
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyTexture/envMode
//
// [GLKTextureEnvMode]: https://developer.apple.com/documentation/GLKit/GLKTextureEnvMode
// [GLKTextureEnvMode.modulate]: https://developer.apple.com/documentation/GLKit/GLKTextureEnvMode/modulate
func (g GLKEffectPropertyTexture) EnvMode() GLKTextureEnvMode {
	rv := objc.Send[GLKTextureEnvMode](g.ID, objc.Sel("envMode"))
	return GLKTextureEnvMode(rv)
}
func (g GLKEffectPropertyTexture) SetEnvMode(value GLKTextureEnvMode) {
	objc.Send[struct{}](g.ID, objc.Sel("setEnvMode:"), value)
}

// The OpenGL name for the texture being sampled by this texture stage.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyTexture/name
func (g GLKEffectPropertyTexture) Name() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("name"))
	return rv
}
func (g GLKEffectPropertyTexture) SetName(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setName:"), value)
}

// The kind of texture pointed to by the texture stage. See
// [GLKTextureTarget].
//
// # Discussion
//
// The default value is [GLKTextureTarget.target2D].
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyTexture/target
//
// [GLKTextureTarget]: https://developer.apple.com/documentation/GLKit/GLKTextureTarget
// [GLKTextureTarget.target2D]: https://developer.apple.com/documentation/GLKit/GLKTextureTarget/target2D
func (g GLKEffectPropertyTexture) Target() GLKTextureTarget {
	rv := objc.Send[GLKTextureTarget](g.ID, objc.Sel("target"))
	return GLKTextureTarget(rv)
}
func (g GLKEffectPropertyTexture) SetTarget(value GLKTextureTarget) {
	objc.Send[struct{}](g.ID, objc.Sel("setTarget:"), value)
}
