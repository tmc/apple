// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GLKEffectPropertyFog] class.
var (
	_GLKEffectPropertyFogClass     GLKEffectPropertyFogClass
	_GLKEffectPropertyFogClassOnce sync.Once
)

func getGLKEffectPropertyFogClass() GLKEffectPropertyFogClass {
	_GLKEffectPropertyFogClassOnce.Do(func() {
		_GLKEffectPropertyFogClass = GLKEffectPropertyFogClass{class: objc.GetClass("GLKEffectPropertyFog")}
	})
	return _GLKEffectPropertyFogClass
}

// GetGLKEffectPropertyFogClass returns the class object for GLKEffectPropertyFog.
func GetGLKEffectPropertyFogClass() GLKEffectPropertyFogClass {
	return getGLKEffectPropertyFogClass()
}

type GLKEffectPropertyFogClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GLKEffectPropertyFogClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GLKEffectPropertyFogClass) Alloc() GLKEffectPropertyFog {
	rv := objc.Send[GLKEffectPropertyFog](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// Fog drawing information for use in GLKit rendering effects.
//
// # Overview
//
// These properties are specifically designed to mimic the fog calculations
// provided by OpenGL ES 1.1.
//
// When fog is enabled, the fog component is calculated and clamped to a range
// from `0.0` to `1.0`. Then, the fog value is used as a blending factor
// between the computed fragment color and the fog color.
//
// # Enabling Fog
//
//   - [GLKEffectPropertyFog.Enabled]: A Boolean value that indicates whether fog is applied to the fragment color.
//   - [GLKEffectPropertyFog.SetEnabled]
//
// # Choosing the Fog Mode
//
//   - [GLKEffectPropertyFog.Mode]: The algorithm used to compute the density of the fog applied to the fragment color.
//   - [GLKEffectPropertyFog.SetMode]
//
// # Fog Properties
//
//   - [GLKEffectPropertyFog.Color]: The color of the fog at maximum density.
//   - [GLKEffectPropertyFog.SetColor]
//   - [GLKEffectPropertyFog.Density]: The rate at which the fog exponent increases.
//   - [GLKEffectPropertyFog.SetDensity]
//   - [GLKEffectPropertyFog.Start]: The minimum distance in eye coordinates before fog is applied to the fragment color.
//   - [GLKEffectPropertyFog.SetStart]
//   - [GLKEffectPropertyFog.End]: The distance in eye coordinates where fog completely covers the color fragment.
//   - [GLKEffectPropertyFog.SetEnd]
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyFog
type GLKEffectPropertyFog struct {
	GLKEffectProperty
}

// GLKEffectPropertyFogFromID constructs a [GLKEffectPropertyFog] from an objc.ID.
//
// Fog drawing information for use in GLKit rendering effects.
func GLKEffectPropertyFogFromID(id objc.ID) GLKEffectPropertyFog {
	return GLKEffectPropertyFog{GLKEffectProperty: GLKEffectPropertyFromID(id)}
}

// NOTE: GLKEffectPropertyFog adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GLKEffectPropertyFog] class.
//
// # Enabling Fog
//
//   - [IGLKEffectPropertyFog.Enabled]: A Boolean value that indicates whether fog is applied to the fragment color.
//   - [IGLKEffectPropertyFog.SetEnabled]
//
// # Choosing the Fog Mode
//
//   - [IGLKEffectPropertyFog.Mode]: The algorithm used to compute the density of the fog applied to the fragment color.
//   - [IGLKEffectPropertyFog.SetMode]
//
// # Fog Properties
//
//   - [IGLKEffectPropertyFog.Color]: The color of the fog at maximum density.
//   - [IGLKEffectPropertyFog.SetColor]
//   - [IGLKEffectPropertyFog.Density]: The rate at which the fog exponent increases.
//   - [IGLKEffectPropertyFog.SetDensity]
//   - [IGLKEffectPropertyFog.Start]: The minimum distance in eye coordinates before fog is applied to the fragment color.
//   - [IGLKEffectPropertyFog.SetStart]
//   - [IGLKEffectPropertyFog.End]: The distance in eye coordinates where fog completely covers the color fragment.
//   - [IGLKEffectPropertyFog.SetEnd]
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyFog
type IGLKEffectPropertyFog interface {
	IGLKEffectProperty

	// Topic: Enabling Fog

	// A Boolean value that indicates whether fog is applied to the fragment color.
	Enabled() unsafe.Pointer
	SetEnabled(value unsafe.Pointer)

	// Topic: Choosing the Fog Mode

	// The algorithm used to compute the density of the fog applied to the fragment color.
	Mode() unsafe.Pointer
	SetMode(value unsafe.Pointer)

	// Topic: Fog Properties

	// The color of the fog at maximum density.
	Color() GLKVector4
	SetColor(value GLKVector4)
	// The rate at which the fog exponent increases.
	Density() unsafe.Pointer
	SetDensity(value unsafe.Pointer)
	// The minimum distance in eye coordinates before fog is applied to the fragment color.
	Start() unsafe.Pointer
	SetStart(value unsafe.Pointer)
	// The distance in eye coordinates where fog completely covers the color fragment.
	End() unsafe.Pointer
	SetEnd(value unsafe.Pointer)
}

// Init initializes the instance.
func (g GLKEffectPropertyFog) Init() GLKEffectPropertyFog {
	rv := objc.Send[GLKEffectPropertyFog](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GLKEffectPropertyFog) Autorelease() GLKEffectPropertyFog {
	rv := objc.Send[GLKEffectPropertyFog](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGLKEffectPropertyFog creates a new GLKEffectPropertyFog instance.
func NewGLKEffectPropertyFog() GLKEffectPropertyFog {
	class := getGLKEffectPropertyFogClass()
	rv := objc.Send[GLKEffectPropertyFog](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// A Boolean value that indicates whether fog is applied to the fragment
// color.
//
// # Discussion
//
// If the value of this property is `GL_TRUE`, then fog calculations are
// performed each time a fragment is computed. If the value of this property
// is `GL_FALSE`, then fog calculations are skipped. The default value is
// `GL_TRUE`.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyFog/enabled
func (g GLKEffectPropertyFog) Enabled() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("enabled"))
	return rv
}
func (g GLKEffectPropertyFog) SetEnabled(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setEnabled:"), value)
}

// The algorithm used to compute the density of the fog applied to the
// fragment color.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyFog/mode
func (g GLKEffectPropertyFog) Mode() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("mode"))
	return rv
}
func (g GLKEffectPropertyFog) SetMode(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setMode:"), value)
}

// The color of the fog at maximum density.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyFog/color
func (g GLKEffectPropertyFog) Color() GLKVector4 {
	rv := objc.Send[GLKVector4](g.ID, objc.Sel("color"))
	return GLKVector4(rv)
}
func (g GLKEffectPropertyFog) SetColor(value GLKVector4) {
	objc.Send[struct{}](g.ID, objc.Sel("setColor:"), value)
}

// The rate at which the fog exponent increases.
//
// # Discussion
//
// This property is ignored when the [GLKEffectPropertyFog.Mode] property is
// set to [GLKFogMode.linear].
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyFog/density
//
// [GLKFogMode.linear]: https://developer.apple.com/documentation/GLKit/GLKFogMode/linear
func (g GLKEffectPropertyFog) Density() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("density"))
	return rv
}
func (g GLKEffectPropertyFog) SetDensity(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setDensity:"), value)
}

// The minimum distance in eye coordinates before fog is applied to the
// fragment color.
//
// # Discussion
//
// This property is ignored when the [GLKEffectPropertyFog.Mode] property is
// set to [GLKFogMode.exp] or [GLKFogMode.exp2].
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyFog/start
//
// [GLKFogMode.exp2]: https://developer.apple.com/documentation/GLKit/GLKFogMode/exp2
// [GLKFogMode.exp]: https://developer.apple.com/documentation/GLKit/GLKFogMode/exp
func (g GLKEffectPropertyFog) Start() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("start"))
	return rv
}
func (g GLKEffectPropertyFog) SetStart(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setStart:"), value)
}

// The distance in eye coordinates where fog completely covers the color
// fragment.
//
// # Discussion
//
// This property is ignored when the [GLKEffectPropertyFog.Mode] property is
// set to [GLKFogMode.exp] or [GLKFogMode.exp2].
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyFog/end
//
// [GLKFogMode.exp2]: https://developer.apple.com/documentation/GLKit/GLKFogMode/exp2
// [GLKFogMode.exp]: https://developer.apple.com/documentation/GLKit/GLKFogMode/exp
func (g GLKEffectPropertyFog) End() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("end"))
	return rv
}
func (g GLKEffectPropertyFog) SetEnd(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setEnd:"), value)
}
