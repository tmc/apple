// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GLKBaseEffect] class.
var (
	_GLKBaseEffectClass     GLKBaseEffectClass
	_GLKBaseEffectClassOnce sync.Once
)

func getGLKBaseEffectClass() GLKBaseEffectClass {
	_GLKBaseEffectClassOnce.Do(func() {
		_GLKBaseEffectClass = GLKBaseEffectClass{class: objc.GetClass("GLKBaseEffect")}
	})
	return _GLKBaseEffectClass
}

// GetGLKBaseEffectClass returns the class object for GLKBaseEffect.
func GetGLKBaseEffectClass() GLKBaseEffectClass {
	return getGLKBaseEffectClass()
}

type GLKBaseEffectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GLKBaseEffectClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GLKBaseEffectClass) Alloc() GLKBaseEffect {
	rv := objc.Send[GLKBaseEffect](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// A simple lighting and shading system for use in shader-based OpenGL
// rendering.
//
// # Overview
//
// The [GLKBaseEffect] class provides shaders that mimic many of the behaviors
// provided by the OpenGL ES 1.1 lighting and shading model, including
// materials, lighting and texturing. The base effect allows up to three
// lights and two textures to be applied to a scene.
//
// At initialization time, your application first creates a compatible OpenGL
// or OpenGL ES context and makes it current. Then, it allocates and
// initializes a new effect object, configures its properties, and calls its
// [prepareToDraw()] method. Binding an effect causes a shader to be compiled
// and bound to the current context. The base effect also requires vertex data
// to be supplied by your application. To supply vertex data, create one or
// more vertex array objects. For each attribute required by the shader, the
// vertex array object should enable the attribute and point to data stored in
// a vertex buffer object.
//
// At rendering time, your application calls the effect’s [prepareToDraw()]
// method to prepare the effect. Then, it binds a vertex array object and
// submits one or more drawing commands.
//
// Lighting calculations for the base effect are done in eye-space
// coordinates. The [GLKBaseEffect.Light0], [GLKBaseEffect.Light1] and
// [GLKBaseEffect.Light2] properties hold the position and spot direction of
// the base effect’s lights. The [GLKBaseEffect.Transform] property contains
// the model view matrix assigned to the scene. When a light is assigned a new
// position or spot direction, those values are immediately modified by the
// current model view matrix. Thus, it is important to sequence changes to the
// model view matrix and changes to the lights to achieve the desired light
// positioning. Light positions that need to be transformed in a manner
// similar to scene geometry should be set after the model view matrix is
// updated.
//
// # Subclassing
//
// Although this class can be subclassed, there are no methods your subclass
// can use to directly override the underlying shader generation. Instead,
// your subclass should implement its functionality by changing the values of
// existing properties declared by the base class.
//
// # Naming the Effect
//
//   - [GLKBaseEffect.Label]: A string used to name your effect.
//   - [GLKBaseEffect.SetLabel]
//
// # Configuring the Modelview Transform
//
//   - [GLKBaseEffect.Transform]: The modelview, projection and texture transformations applied to the vertex data when the effect is bound.
//
// # Configuring Lights
//
//   - [GLKBaseEffect.LightingType]: The strategy the effect uses to calculate light values at each fragment. See [GLKLightingType](<https://developer.apple.com/documentation/GLKit/GLKLightingType>).
//   - [GLKBaseEffect.SetLightingType]
//   - [GLKBaseEffect.LightModelTwoSided]: A Boolean value that indicates whether lighting is calculated for both sides of a primitive.
//   - [GLKBaseEffect.SetLightModelTwoSided]
//   - [GLKBaseEffect.Material]: The material properties used when calculating the light values for a rendered primitive.
//   - [GLKBaseEffect.LightModelAmbientColor]: The ambient color applied to all primitives rendered by the effect.
//   - [GLKBaseEffect.SetLightModelAmbientColor]
//   - [GLKBaseEffect.Light0]: The lighting properties for the first light in the scene.
//   - [GLKBaseEffect.Light1]: The lighting properties for the second light in the scene.
//   - [GLKBaseEffect.Light2]: The lighting properties for the third light in the scene.
//
// # Configuring Textures
//
//   - [GLKBaseEffect.Texture2d0]: The properties for the first texture.
//   - [GLKBaseEffect.Texture2d1]: The properties for the second texture.
//   - [GLKBaseEffect.TextureOrder]: The order in which textures are applied to rendered primitives.
//   - [GLKBaseEffect.SetTextureOrder]
//
// # Configuring Fog
//
//   - [GLKBaseEffect.Fog]: The fog properties to apply to the scene.
//
// # Configuring Color Information
//
//   - [GLKBaseEffect.ColorMaterialEnabled]: A Boolean value that indicates whether or not to use the color vertex attribute when calculating the light’s interaction with the material.
//   - [GLKBaseEffect.SetColorMaterialEnabled]
//   - [GLKBaseEffect.UseConstantColor]: A Boolean value that indicates whether or not to use the constant color.
//   - [GLKBaseEffect.SetUseConstantColor]
//   - [GLKBaseEffect.ConstantColor]: A constant color, used when per-vertex color data is not provided.
//   - [GLKBaseEffect.SetConstantColor]
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect
//
// [prepareToDraw()]: https://developer.apple.com/documentation/GLKit/GLKBaseEffect/prepareToDraw()
type GLKBaseEffect struct {
	objectivec.Object
}

// GLKBaseEffectFromID constructs a [GLKBaseEffect] from an objc.ID.
//
// A simple lighting and shading system for use in shader-based OpenGL
// rendering.
func GLKBaseEffectFromID(id objc.ID) GLKBaseEffect {
	return GLKBaseEffect{objectivec.Object{ID: id}}
}

// NOTE: GLKBaseEffect adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GLKBaseEffect] class.
//
// # Naming the Effect
//
//   - [IGLKBaseEffect.Label]: A string used to name your effect.
//   - [IGLKBaseEffect.SetLabel]
//
// # Configuring the Modelview Transform
//
//   - [IGLKBaseEffect.Transform]: The modelview, projection and texture transformations applied to the vertex data when the effect is bound.
//
// # Configuring Lights
//
//   - [IGLKBaseEffect.LightingType]: The strategy the effect uses to calculate light values at each fragment. See [GLKLightingType](<https://developer.apple.com/documentation/GLKit/GLKLightingType>).
//   - [IGLKBaseEffect.SetLightingType]
//   - [IGLKBaseEffect.LightModelTwoSided]: A Boolean value that indicates whether lighting is calculated for both sides of a primitive.
//   - [IGLKBaseEffect.SetLightModelTwoSided]
//   - [IGLKBaseEffect.Material]: The material properties used when calculating the light values for a rendered primitive.
//   - [IGLKBaseEffect.LightModelAmbientColor]: The ambient color applied to all primitives rendered by the effect.
//   - [IGLKBaseEffect.SetLightModelAmbientColor]
//   - [IGLKBaseEffect.Light0]: The lighting properties for the first light in the scene.
//   - [IGLKBaseEffect.Light1]: The lighting properties for the second light in the scene.
//   - [IGLKBaseEffect.Light2]: The lighting properties for the third light in the scene.
//
// # Configuring Textures
//
//   - [IGLKBaseEffect.Texture2d0]: The properties for the first texture.
//   - [IGLKBaseEffect.Texture2d1]: The properties for the second texture.
//   - [IGLKBaseEffect.TextureOrder]: The order in which textures are applied to rendered primitives.
//   - [IGLKBaseEffect.SetTextureOrder]
//
// # Configuring Fog
//
//   - [IGLKBaseEffect.Fog]: The fog properties to apply to the scene.
//
// # Configuring Color Information
//
//   - [IGLKBaseEffect.ColorMaterialEnabled]: A Boolean value that indicates whether or not to use the color vertex attribute when calculating the light’s interaction with the material.
//   - [IGLKBaseEffect.SetColorMaterialEnabled]
//   - [IGLKBaseEffect.UseConstantColor]: A Boolean value that indicates whether or not to use the constant color.
//   - [IGLKBaseEffect.SetUseConstantColor]
//   - [IGLKBaseEffect.ConstantColor]: A constant color, used when per-vertex color data is not provided.
//   - [IGLKBaseEffect.SetConstantColor]
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect
type IGLKBaseEffect interface {
	objectivec.IObject

	// Topic: Naming the Effect

	// A string used to name your effect.
	Label() string
	SetLabel(value string)

	// Topic: Configuring the Modelview Transform

	// The modelview, projection and texture transformations applied to the vertex data when the effect is bound.
	Transform() IGLKEffectPropertyTransform

	// Topic: Configuring Lights

	// The strategy the effect uses to calculate light values at each fragment. See [GLKLightingType](<https://developer.apple.com/documentation/GLKit/GLKLightingType>).
	LightingType() GLKLightingType
	SetLightingType(value GLKLightingType)
	// A Boolean value that indicates whether lighting is calculated for both sides of a primitive.
	LightModelTwoSided() unsafe.Pointer
	SetLightModelTwoSided(value unsafe.Pointer)
	// The material properties used when calculating the light values for a rendered primitive.
	Material() IGLKEffectPropertyMaterial
	// The ambient color applied to all primitives rendered by the effect.
	LightModelAmbientColor() GLKVector4
	SetLightModelAmbientColor(value GLKVector4)
	// The lighting properties for the first light in the scene.
	Light0() IGLKEffectPropertyLight
	// The lighting properties for the second light in the scene.
	Light1() IGLKEffectPropertyLight
	// The lighting properties for the third light in the scene.
	Light2() IGLKEffectPropertyLight

	// Topic: Configuring Textures

	// The properties for the first texture.
	Texture2d0() IGLKEffectPropertyTexture
	// The properties for the second texture.
	Texture2d1() IGLKEffectPropertyTexture
	// The order in which textures are applied to rendered primitives.
	TextureOrder() []GLKEffectPropertyTexture
	SetTextureOrder(value []GLKEffectPropertyTexture)

	// Topic: Configuring Fog

	// The fog properties to apply to the scene.
	Fog() IGLKEffectPropertyFog

	// Topic: Configuring Color Information

	// A Boolean value that indicates whether or not to use the color vertex attribute when calculating the light’s interaction with the material.
	ColorMaterialEnabled() unsafe.Pointer
	SetColorMaterialEnabled(value unsafe.Pointer)
	// A Boolean value that indicates whether or not to use the constant color.
	UseConstantColor() unsafe.Pointer
	SetUseConstantColor(value unsafe.Pointer)
	// A constant color, used when per-vertex color data is not provided.
	ConstantColor() GLKVector4
	SetConstantColor(value GLKVector4)

	// Prepares an effect for OpenGL ES rendering.
	PrepareToDraw()
}

// Init initializes the instance.
func (g GLKBaseEffect) Init() GLKBaseEffect {
	rv := objc.Send[GLKBaseEffect](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GLKBaseEffect) Autorelease() GLKBaseEffect {
	rv := objc.Send[GLKBaseEffect](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGLKBaseEffect creates a new GLKBaseEffect instance.
func NewGLKBaseEffect() GLKBaseEffect {
	class := getGLKBaseEffectClass()
	rv := objc.Send[GLKBaseEffect](objc.ID(class.class), objc.Sel("new"))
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
func (g GLKBaseEffect) PrepareToDraw() {
	objc.Send[objc.ID](g.ID, objc.Sel("prepareToDraw"))
}

// A string used to name your effect.
//
// # Discussion
//
// The name of the effect isn’t used directly by GLKit, but is printed when,
// for example, you log the object to the console via the
// https://developer.apple.com/documentation/foundation/1395275-nslog
// function.
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect/label
func (g GLKBaseEffect) Label() string {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (g GLKBaseEffect) SetLabel(value string) {
	objc.Send[struct{}](g.ID, objc.Sel("setLabel:"), objc.String(value))
}

// The modelview, projection and texture transformations applied to the vertex
// data when the effect is bound.
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect/transform
func (g GLKBaseEffect) Transform() IGLKEffectPropertyTransform {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("transform"))
	return GLKEffectPropertyTransformFromID(objc.ID(rv))
}

// The strategy the effect uses to calculate light values at each fragment.
// See [GLKLightingType].
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect/lightingType
//
// [GLKLightingType]: https://developer.apple.com/documentation/GLKit/GLKLightingType
func (g GLKBaseEffect) LightingType() GLKLightingType {
	rv := objc.Send[GLKLightingType](g.ID, objc.Sel("lightingType"))
	return GLKLightingType(rv)
}
func (g GLKBaseEffect) SetLightingType(value GLKLightingType) {
	objc.Send[struct{}](g.ID, objc.Sel("setLightingType:"), value)
}

// A Boolean value that indicates whether lighting is calculated for both
// sides of a primitive.
//
// # Discussion
//
// If the value is `GL_TRUE` and the back face of a primitive is being
// rendered, the lighting values are calculated by negating the surface
// normals for the primitive. If the value is `GL_FALSE`, then the facing of
// the primitive is ignored when performing the lighting calculation. The
// default value is `GL_FALSE`.
//
// Setting the value of this property to `GL_TRUE` may impact performance.
// Only use two-sided lighting when either side of a primitive could
// theoretically be visible to the camera.
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect/lightModelTwoSided
func (g GLKBaseEffect) LightModelTwoSided() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("lightModelTwoSided"))
	return rv
}
func (g GLKBaseEffect) SetLightModelTwoSided(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setLightModelTwoSided:"), value)
}

// The material properties used when calculating the light values for a
// rendered primitive.
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect/material
func (g GLKBaseEffect) Material() IGLKEffectPropertyMaterial {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("material"))
	return GLKEffectPropertyMaterialFromID(objc.ID(rv))
}

// The ambient color applied to all primitives rendered by the effect.
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect/lightModelAmbientColor
func (g GLKBaseEffect) LightModelAmbientColor() GLKVector4 {
	rv := objc.Send[GLKVector4](g.ID, objc.Sel("lightModelAmbientColor"))
	return GLKVector4(rv)
}
func (g GLKBaseEffect) SetLightModelAmbientColor(value GLKVector4) {
	objc.Send[struct{}](g.ID, objc.Sel("setLightModelAmbientColor:"), value)
}

// The lighting properties for the first light in the scene.
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect/light0
func (g GLKBaseEffect) Light0() IGLKEffectPropertyLight {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("light0"))
	return GLKEffectPropertyLightFromID(objc.ID(rv))
}

// The lighting properties for the second light in the scene.
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect/light1
func (g GLKBaseEffect) Light1() IGLKEffectPropertyLight {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("light1"))
	return GLKEffectPropertyLightFromID(objc.ID(rv))
}

// The lighting properties for the third light in the scene.
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect/light2
func (g GLKBaseEffect) Light2() IGLKEffectPropertyLight {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("light2"))
	return GLKEffectPropertyLightFromID(objc.ID(rv))
}

// The properties for the first texture.
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect/texture2d0
func (g GLKBaseEffect) Texture2d0() IGLKEffectPropertyTexture {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("texture2d0"))
	return GLKEffectPropertyTextureFromID(objc.ID(rv))
}

// The properties for the second texture.
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect/texture2d1
func (g GLKBaseEffect) Texture2d1() IGLKEffectPropertyTexture {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("texture2d1"))
	return GLKEffectPropertyTextureFromID(objc.ID(rv))
}

// The order in which textures are applied to rendered primitives.
//
// # Discussion
//
// The value of this property should be an array whose contents are all
// [GLKEffectPropertyTexture] objects provided by the effect. The order of
// these objects in the array determines the order in which the textures are
// applied in the shader. For example, to reverse the order that the textures
// are applied to a scene, your application would use the following code:
//
// The default value is an array that executes the texture stages in
// increasing order, skipping any texture stages that are not enabled.
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect/textureOrder
func (g GLKBaseEffect) TextureOrder() []GLKEffectPropertyTexture {
	rv := objc.Send[[]objc.ID](g.ID, objc.Sel("textureOrder"))
	return objc.ConvertSlice(rv, func(id objc.ID) GLKEffectPropertyTexture {
		return GLKEffectPropertyTextureFromID(id)
	})
}
func (g GLKBaseEffect) SetTextureOrder(value []GLKEffectPropertyTexture) {
	objc.Send[struct{}](g.ID, objc.Sel("setTextureOrder:"), objectivec.IObjectSliceToNSArray(value))
}

// The fog properties to apply to the scene.
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect/fog
func (g GLKBaseEffect) Fog() IGLKEffectPropertyFog {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("fog"))
	return GLKEffectPropertyFogFromID(objc.ID(rv))
}

// A Boolean value that indicates whether or not to use the color vertex
// attribute when calculating the light’s interaction with the material.
//
// # Discussion
//
// If the value is set to `GL_TRUE`, then the color attribute provided in the
// vertex data is used as the material’s color when performing any lighting
// calculations. If the value is set to `GL_FALSE` then the colors stored in
// the [GLKBaseEffect.Material] property are used to light the primitive. The
// default value is `GL_FALSE`.
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect/colorMaterialEnabled
func (g GLKBaseEffect) ColorMaterialEnabled() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("colorMaterialEnabled"))
	return rv
}
func (g GLKBaseEffect) SetColorMaterialEnabled(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setColorMaterialEnabled:"), value)
}

// A Boolean value that indicates whether or not to use the constant color.
//
// # Discussion
//
// If the value is set to `GL_TRUE`, then the value stored in the
// [GLKBaseEffect.ConstantColor] property is used as the color value for each
// vertex. If the value is set to `GL_FALSE`, then your application is
// expected to enable the [GLKVertexAttrib.color] attribute and provide
// per-vertex color data. The default value is `GL_FALSE`.
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect/useConstantColor
//
// [GLKVertexAttrib.color]: https://developer.apple.com/documentation/GLKit/GLKVertexAttrib/color
func (g GLKBaseEffect) UseConstantColor() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("useConstantColor"))
	return rv
}
func (g GLKBaseEffect) SetUseConstantColor(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setUseConstantColor:"), value)
}

// A constant color, used when per-vertex color data is not provided.
//
// See: https://developer.apple.com/documentation/GLKit/GLKBaseEffect/constantColor
func (g GLKBaseEffect) ConstantColor() GLKVector4 {
	rv := objc.Send[GLKVector4](g.ID, objc.Sel("constantColor"))
	return GLKVector4(rv)
}
func (g GLKBaseEffect) SetConstantColor(value GLKVector4) {
	objc.Send[struct{}](g.ID, objc.Sel("setConstantColor:"), value)
}

// Protocol methods for GLKNamedEffect
