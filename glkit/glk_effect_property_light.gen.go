// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GLKEffectPropertyLight] class.
var (
	_GLKEffectPropertyLightClass     GLKEffectPropertyLightClass
	_GLKEffectPropertyLightClassOnce sync.Once
)

func getGLKEffectPropertyLightClass() GLKEffectPropertyLightClass {
	_GLKEffectPropertyLightClassOnce.Do(func() {
		_GLKEffectPropertyLightClass = GLKEffectPropertyLightClass{class: objc.GetClass("GLKEffectPropertyLight")}
	})
	return _GLKEffectPropertyLightClass
}

// GetGLKEffectPropertyLightClass returns the class object for GLKEffectPropertyLight.
func GetGLKEffectPropertyLightClass() GLKEffectPropertyLightClass {
	return getGLKEffectPropertyLightClass()
}

type GLKEffectPropertyLightClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GLKEffectPropertyLightClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GLKEffectPropertyLightClass) Alloc() GLKEffectPropertyLight {
	rv := objc.Send[GLKEffectPropertyLight](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// Lighting information for use in GLKit rendering effects.
//
// # Overview
//
// The lighting model implemented by [GLKEffectPropertyLight] is identical to
// the lighting model implemented in OpenGL ES 1.1; each light interacts with
// any material properties on the effect to determine the intensity and color
// that particular light contributes to the scene at a fragment.
//
// There are three basic kinds of lights: directional, point and spotlights.
//
// - A directional light is considered to be infinitely far away, and always
// directs light in the same direction. To create a directional light, set the
// [GLKEffectPropertyLight.Position] property to a vector whose `x`, `y`, and
// `z` components specify the direction to the light (that is, the negation of
// the direction the light is travelling in), and whose `w` component is set
// to `0.0`. - A point light is placed at a position within the scene, and
// emits light in all directions. To create a directional light, set the
// [GLKEffectPropertyLight.Position] property to a vector whose `x`, `y`, `z`
// and `w` components specify the homogenous coordinates for the position of
// the light in the scene. The `w` component is typically set to `1.0` and
// must not be set to `0.0`.
//
// The intensity of a point light is adjusted using an distance attenuation
// function. This function is controlled by adjusting the
// [GLKEffectPropertyLight.ConstantAttenuation],
// [GLKEffectPropertyLight.LinearAttenuation] or
// [GLKEffectPropertyLight.QuadraticAttenuation] properties. The default
// values for these properties create a light whose intensity is constant over
// distance.
//
// - A spotlight is placed at a position within the scene, and emits light in
// a specific direction in a cone. To create a spotlight, set the
// [GLKEffectPropertyLight.Position] property to a vector whose `x`, `y`, `z`
// and `w` components specify the homogenous coordinates for the position of
// the light in the scene. The `w` component must not be set to `0.0`. Then,
// set the [GLKEffectPropertyLight.SpotDirection] property to a vector that
// specifies the direction of the light and the
// [GLKEffectPropertyLight.SpotCutoff] to a value less than `180.0`.
//
// Like a point light, a spotlight’s intensity can be adjusted using the
// distance attenuation properties. A spotlight’s intensity can also be
// changed as a function of the spotlight angle by setting the
// [GLKEffectPropertyLight.SpotExponent] property. The default value for a
// spotlight creates a spotlight whose intensity is not affected by the angle.
// That is, the spotlight radiates the same amount of light at the center and
// at the edge of the cone.
//
// Lighting calculations are performed in eye-space coordinates. The eye-space
// coordinates for the position and the spot direction are calculated at the
// precise moment that new position values are specified and may be affected
// by other properties of the effect. For more information, see
// [GLKBaseEffect].
//
// # Configuring Common Lighting Properties
//
//   - [GLKEffectPropertyLight.Enabled]: A Boolean value that indicates whether calculations should be performed on this light.
//   - [GLKEffectPropertyLight.SetEnabled]
//   - [GLKEffectPropertyLight.Position]: The position of the light in world coordinates.
//   - [GLKEffectPropertyLight.SetPosition]
//   - [GLKEffectPropertyLight.Transform]: A transform applied to the light’s position and direction before calculating the contribution of the light.
//   - [GLKEffectPropertyLight.SetTransform]
//
// # Configuring Light Colors
//
//   - [GLKEffectPropertyLight.AmbientColor]: The ambient portion of the light.
//   - [GLKEffectPropertyLight.SetAmbientColor]
//   - [GLKEffectPropertyLight.DiffuseColor]: The diffuse portion of the light.
//   - [GLKEffectPropertyLight.SetDiffuseColor]
//   - [GLKEffectPropertyLight.SpecularColor]: The specular portion of the light.
//   - [GLKEffectPropertyLight.SetSpecularColor]
//
// # Configuring Lighting Attenuation
//
//   - [GLKEffectPropertyLight.ConstantAttenuation]: A constant factor applied to the attenuation of a point light or spotlight.
//   - [GLKEffectPropertyLight.SetConstantAttenuation]
//   - [GLKEffectPropertyLight.LinearAttenuation]: A linear factor applied to the attenuation of a point light or spotlight.
//   - [GLKEffectPropertyLight.SetLinearAttenuation]
//   - [GLKEffectPropertyLight.QuadraticAttenuation]: A quadratic factor applied to the attenuation of a point light or spotlight.
//   - [GLKEffectPropertyLight.SetQuadraticAttenuation]
//
// # Configuring Spotlight Properties
//
//   - [GLKEffectPropertyLight.SpotCutoff]: The angle in degrees where the spotlight is cut off.
//   - [GLKEffectPropertyLight.SetSpotCutoff]
//   - [GLKEffectPropertyLight.SpotDirection]: A vector indicating the direction the spotlight is projecting.
//   - [GLKEffectPropertyLight.SetSpotDirection]
//   - [GLKEffectPropertyLight.SpotExponent]: A value indicating how focused the spotlight is.
//   - [GLKEffectPropertyLight.SetSpotExponent]
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyLight
type GLKEffectPropertyLight struct {
	GLKEffectProperty
}

// GLKEffectPropertyLightFromID constructs a [GLKEffectPropertyLight] from an objc.ID.
//
// Lighting information for use in GLKit rendering effects.
func GLKEffectPropertyLightFromID(id objc.ID) GLKEffectPropertyLight {
	return GLKEffectPropertyLight{GLKEffectProperty: GLKEffectPropertyFromID(id)}
}

// NOTE: GLKEffectPropertyLight adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GLKEffectPropertyLight] class.
//
// # Configuring Common Lighting Properties
//
//   - [IGLKEffectPropertyLight.Enabled]: A Boolean value that indicates whether calculations should be performed on this light.
//   - [IGLKEffectPropertyLight.SetEnabled]
//   - [IGLKEffectPropertyLight.Position]: The position of the light in world coordinates.
//   - [IGLKEffectPropertyLight.SetPosition]
//   - [IGLKEffectPropertyLight.Transform]: A transform applied to the light’s position and direction before calculating the contribution of the light.
//   - [IGLKEffectPropertyLight.SetTransform]
//
// # Configuring Light Colors
//
//   - [IGLKEffectPropertyLight.AmbientColor]: The ambient portion of the light.
//   - [IGLKEffectPropertyLight.SetAmbientColor]
//   - [IGLKEffectPropertyLight.DiffuseColor]: The diffuse portion of the light.
//   - [IGLKEffectPropertyLight.SetDiffuseColor]
//   - [IGLKEffectPropertyLight.SpecularColor]: The specular portion of the light.
//   - [IGLKEffectPropertyLight.SetSpecularColor]
//
// # Configuring Lighting Attenuation
//
//   - [IGLKEffectPropertyLight.ConstantAttenuation]: A constant factor applied to the attenuation of a point light or spotlight.
//   - [IGLKEffectPropertyLight.SetConstantAttenuation]
//   - [IGLKEffectPropertyLight.LinearAttenuation]: A linear factor applied to the attenuation of a point light or spotlight.
//   - [IGLKEffectPropertyLight.SetLinearAttenuation]
//   - [IGLKEffectPropertyLight.QuadraticAttenuation]: A quadratic factor applied to the attenuation of a point light or spotlight.
//   - [IGLKEffectPropertyLight.SetQuadraticAttenuation]
//
// # Configuring Spotlight Properties
//
//   - [IGLKEffectPropertyLight.SpotCutoff]: The angle in degrees where the spotlight is cut off.
//   - [IGLKEffectPropertyLight.SetSpotCutoff]
//   - [IGLKEffectPropertyLight.SpotDirection]: A vector indicating the direction the spotlight is projecting.
//   - [IGLKEffectPropertyLight.SetSpotDirection]
//   - [IGLKEffectPropertyLight.SpotExponent]: A value indicating how focused the spotlight is.
//   - [IGLKEffectPropertyLight.SetSpotExponent]
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyLight
type IGLKEffectPropertyLight interface {
	IGLKEffectProperty

	// Topic: Configuring Common Lighting Properties

	// A Boolean value that indicates whether calculations should be performed on this light.
	Enabled() unsafe.Pointer
	SetEnabled(value unsafe.Pointer)
	// The position of the light in world coordinates.
	Position() GLKVector4
	SetPosition(value GLKVector4)
	// A transform applied to the light’s position and direction before calculating the contribution of the light.
	Transform() IGLKEffectPropertyTransform
	SetTransform(value IGLKEffectPropertyTransform)

	// Topic: Configuring Light Colors

	// The ambient portion of the light.
	AmbientColor() GLKVector4
	SetAmbientColor(value GLKVector4)
	// The diffuse portion of the light.
	DiffuseColor() GLKVector4
	SetDiffuseColor(value GLKVector4)
	// The specular portion of the light.
	SpecularColor() GLKVector4
	SetSpecularColor(value GLKVector4)

	// Topic: Configuring Lighting Attenuation

	// A constant factor applied to the attenuation of a point light or spotlight.
	ConstantAttenuation() unsafe.Pointer
	SetConstantAttenuation(value unsafe.Pointer)
	// A linear factor applied to the attenuation of a point light or spotlight.
	LinearAttenuation() unsafe.Pointer
	SetLinearAttenuation(value unsafe.Pointer)
	// A quadratic factor applied to the attenuation of a point light or spotlight.
	QuadraticAttenuation() unsafe.Pointer
	SetQuadraticAttenuation(value unsafe.Pointer)

	// Topic: Configuring Spotlight Properties

	// The angle in degrees where the spotlight is cut off.
	SpotCutoff() unsafe.Pointer
	SetSpotCutoff(value unsafe.Pointer)
	// A vector indicating the direction the spotlight is projecting.
	SpotDirection() GLKVector3
	SetSpotDirection(value GLKVector3)
	// A value indicating how focused the spotlight is.
	SpotExponent() unsafe.Pointer
	SetSpotExponent(value unsafe.Pointer)
}

// Init initializes the instance.
func (g GLKEffectPropertyLight) Init() GLKEffectPropertyLight {
	rv := objc.Send[GLKEffectPropertyLight](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GLKEffectPropertyLight) Autorelease() GLKEffectPropertyLight {
	rv := objc.Send[GLKEffectPropertyLight](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGLKEffectPropertyLight creates a new GLKEffectPropertyLight instance.
func NewGLKEffectPropertyLight() GLKEffectPropertyLight {
	class := getGLKEffectPropertyLightClass()
	rv := objc.Send[GLKEffectPropertyLight](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// A Boolean value that indicates whether calculations should be performed on
// this light.
//
// # Discussion
//
// If the value of [GLKEffectPropertyLight.Enabled] is `GL_TRUE`, then
// lighting calculations are performed for this light. If the value is
// `GL_FALSE`, this light is skipped when computing the fragment color.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyLight/enabled
func (g GLKEffectPropertyLight) Enabled() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("enabled"))
	return rv
}
func (g GLKEffectPropertyLight) SetEnabled(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setEnabled:"), value)
}

// The position of the light in world coordinates.
//
// # Discussion
//
// If the `w` component of the position is `0.0`, the light is calculated
// using the directional light formula. The `x`, `y`, and `z` components of
// the vector specify the direction the light shines. The light is assumed to
// be infinitely far away; attenuation and spotlight properties are ignored.
//
// If the `w` component of the position is a non-zero value, the coordinates
// specify the position of the light in homogenous coordinates, and the light
// is either calculated as a point light or a spotlight, depending on the
// value of the [GLKEffectPropertyLight.SpotCutoff] property.
//
// The default value is `[0.0, 0.0, 1.0, 0.0]`.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyLight/position
func (g GLKEffectPropertyLight) Position() GLKVector4 {
	rv := objc.Send[GLKVector4](g.ID, objc.Sel("position"))
	return GLKVector4(rv)
}
func (g GLKEffectPropertyLight) SetPosition(value GLKVector4) {
	objc.Send[struct{}](g.ID, objc.Sel("setPosition:"), value)
}

// A transform applied to the light’s position and direction before
// calculating the contribution of the light.
//
// # Discussion
//
// The default value is the identity matrix.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyLight/transform
func (g GLKEffectPropertyLight) Transform() IGLKEffectPropertyTransform {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("transform"))
	return GLKEffectPropertyTransformFromID(objc.ID(rv))
}
func (g GLKEffectPropertyLight) SetTransform(value IGLKEffectPropertyTransform) {
	objc.Send[struct{}](g.ID, objc.Sel("setTransform:"), value)
}

// The ambient portion of the light.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyLight/ambientColor
func (g GLKEffectPropertyLight) AmbientColor() GLKVector4 {
	rv := objc.Send[GLKVector4](g.ID, objc.Sel("ambientColor"))
	return GLKVector4(rv)
}
func (g GLKEffectPropertyLight) SetAmbientColor(value GLKVector4) {
	objc.Send[struct{}](g.ID, objc.Sel("setAmbientColor:"), value)
}

// The diffuse portion of the light.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyLight/diffuseColor
func (g GLKEffectPropertyLight) DiffuseColor() GLKVector4 {
	rv := objc.Send[GLKVector4](g.ID, objc.Sel("diffuseColor"))
	return GLKVector4(rv)
}
func (g GLKEffectPropertyLight) SetDiffuseColor(value GLKVector4) {
	objc.Send[struct{}](g.ID, objc.Sel("setDiffuseColor:"), value)
}

// The specular portion of the light.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyLight/specularColor
func (g GLKEffectPropertyLight) SpecularColor() GLKVector4 {
	rv := objc.Send[GLKVector4](g.ID, objc.Sel("specularColor"))
	return GLKVector4(rv)
}
func (g GLKEffectPropertyLight) SetSpecularColor(value GLKVector4) {
	objc.Send[struct{}](g.ID, objc.Sel("setSpecularColor:"), value)
}

// A constant factor applied to the attenuation of a point light or spotlight.
//
// # Discussion
//
// The distance attenuation factor is calculated as `1.0 / (k0 + k1 * d + k2 *
// d * d)`, where `d` represents the distance from the light to the point
// being lit. The [GLKEffectPropertyLight.ConstantAttenuation] property is
// represented in this calculation as `k0`. The default value is `1.0`.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyLight/constantAttenuation
func (g GLKEffectPropertyLight) ConstantAttenuation() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("constantAttenuation"))
	return rv
}
func (g GLKEffectPropertyLight) SetConstantAttenuation(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setConstantAttenuation:"), value)
}

// A linear factor applied to the attenuation of a point light or spotlight.
//
// # Discussion
//
// The distance attenuation factor is calculated as `1.0 / (k0 + k1 * d + k2 *
// d * d)`, where `d` represents the distance from the light to the point
// being lit. The [GLKEffectPropertyLight.LinearAttenuation] property is
// represented in this calculation as `k1`. The default value is `0.0`.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyLight/linearAttenuation
func (g GLKEffectPropertyLight) LinearAttenuation() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("linearAttenuation"))
	return rv
}
func (g GLKEffectPropertyLight) SetLinearAttenuation(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setLinearAttenuation:"), value)
}

// A quadratic factor applied to the attenuation of a point light or
// spotlight.
//
// # Discussion
//
// The distance attenuation factor is calculated as `1.0 / (k0 + k1 * d + k2 *
// d * d)`, where `d` represents the distance from the light to the point
// being lit. The [GLKEffectPropertyLight.QuadraticAttenuation] property is
// represented in this calculation as `k2`. The default value is `0.0`.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyLight/quadraticAttenuation
func (g GLKEffectPropertyLight) QuadraticAttenuation() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("quadraticAttenuation"))
	return rv
}
func (g GLKEffectPropertyLight) SetQuadraticAttenuation(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setQuadraticAttenuation:"), value)
}

// The angle in degrees where the spotlight is cut off.
//
// # Discussion
//
// If the `w` component of the position is not equal to `0.0`, the value of
// the [GLKEffectPropertyLight.SpotCutoff] property determines whether the
// light is a point light or a spotlight. A cutoff value of `180.0` indicates
// that the light is a point light; for a point light, the
// [GLKEffectPropertyLight.SpotDirection] and
// [GLKEffectPropertyLight.SpotExponent] properties are ignored. Otherwise,
// the [GLKEffectPropertyLight.SpotCutoff] property represents the maximum
// angle at which the light contributes lighting to the scene. The angle is
// measured between the vector provided by the
// [GLKEffectPropertyLight.SpotDirection] property and a vector drawn from the
// light’s position to the point being lit. If the angle exceeds this
// amount, then the light contributes no light to the scene.
//
// The default value is `180.0`.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyLight/spotCutoff
func (g GLKEffectPropertyLight) SpotCutoff() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("spotCutoff"))
	return rv
}
func (g GLKEffectPropertyLight) SetSpotCutoff(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setSpotCutoff:"), value)
}

// A vector indicating the direction the spotlight is projecting.
//
// # Discussion
//
// The default direction is `[0.0, 0.0, -1.0]`.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyLight/spotDirection
func (g GLKEffectPropertyLight) SpotDirection() GLKVector3 {
	rv := objc.Send[GLKVector3](g.ID, objc.Sel("spotDirection"))
	return GLKVector3(rv)
}
func (g GLKEffectPropertyLight) SetSpotDirection(value GLKVector3) {
	objc.Send[struct{}](g.ID, objc.Sel("setSpotDirection:"), value)
}

// A value indicating how focused the spotlight is.
//
// # Discussion
//
// The higher the value stored in the [GLKEffectPropertyLight.SpotExponent]
// property, the tighter the focus of the spotlight. The default value is
// `0.0`.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyLight/spotExponent
func (g GLKEffectPropertyLight) SpotExponent() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("spotExponent"))
	return rv
}
func (g GLKEffectPropertyLight) SetSpotExponent(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setSpotExponent:"), value)
}
