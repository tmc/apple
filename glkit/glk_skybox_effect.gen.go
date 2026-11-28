// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GLKSkyboxEffect] class.
var (
	_GLKSkyboxEffectClass     GLKSkyboxEffectClass
	_GLKSkyboxEffectClassOnce sync.Once
)

func getGLKSkyboxEffectClass() GLKSkyboxEffectClass {
	_GLKSkyboxEffectClassOnce.Do(func() {
		_GLKSkyboxEffectClass = GLKSkyboxEffectClass{class: objc.GetClass("GLKSkyboxEffect")}
	})
	return _GLKSkyboxEffectClass
}

// GetGLKSkyboxEffectClass returns the class object for GLKSkyboxEffect.
func GetGLKSkyboxEffectClass() GLKSkyboxEffectClass {
	return getGLKSkyboxEffectClass()
}

type GLKSkyboxEffectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GLKSkyboxEffectClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GLKSkyboxEffectClass) Alloc() GLKSkyboxEffect {
	rv := objc.Send[GLKSkyboxEffect](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// A simple skybox visual effect for use in shader-based OpenGL rendering.
//
// # Overview
//
// The [GLKSkyboxEffect] provides a standard skybox effect for your
// application. Unlike the [GLKBaseEffect] class, the skybox does not require
// your application to configure and submit vertex data. Instead, it creates
// its own vertex data based on the configuration data you supply.
//
// At initialization time, your application first creates a compatible context
// and makes it current. Then, it creates new skybox effect, configures its
// properties, and calls its [prepareToDraw()] method. Binding the effect
// causes a shader to be compiled and bound to the current context.
//
// At rendering time, your application calls the effect’s [prepareToDraw()]
// method to prepare the effect and then calls its [draw()] method to draw the
// sky box.
//
// # Naming the Effect
//
//   - [GLKSkyboxEffect.Label]: A string used to name your effect.
//   - [GLKSkyboxEffect.SetLabel]
//
// # Configuring the Skybox
//
//   - [GLKSkyboxEffect.TextureCubeMap]: The texture to apply to the skybox.
//   - [GLKSkyboxEffect.Center]: The center of the skybox.
//   - [GLKSkyboxEffect.SetCenter]
//   - [GLKSkyboxEffect.XSize]: The width of the skybox.
//   - [GLKSkyboxEffect.SetXSize]
//   - [GLKSkyboxEffect.YSize]: The height of the skybox.
//   - [GLKSkyboxEffect.SetYSize]
//   - [GLKSkyboxEffect.ZSize]: The depth of the skybox.
//   - [GLKSkyboxEffect.SetZSize]
//
// # Setting the Skybox Transform
//
//   - [GLKSkyboxEffect.Transform]: The transform applied before drawing the skybox.
//
// See: https://developer.apple.com/documentation/GLKit/GLKSkyboxEffect
//
// [draw()]: https://developer.apple.com/documentation/GLKit/GLKSkyboxEffect/draw()
// [prepareToDraw()]: https://developer.apple.com/documentation/GLKit/GLKSkyboxEffect/prepareToDraw()
type GLKSkyboxEffect struct {
	objectivec.Object
}

// GLKSkyboxEffectFromID constructs a [GLKSkyboxEffect] from an objc.ID.
//
// A simple skybox visual effect for use in shader-based OpenGL rendering.
func GLKSkyboxEffectFromID(id objc.ID) GLKSkyboxEffect {
	return GLKSkyboxEffect{objectivec.Object{ID: id}}
}

// NOTE: GLKSkyboxEffect adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GLKSkyboxEffect] class.
//
// # Naming the Effect
//
//   - [IGLKSkyboxEffect.Label]: A string used to name your effect.
//   - [IGLKSkyboxEffect.SetLabel]
//
// # Configuring the Skybox
//
//   - [IGLKSkyboxEffect.TextureCubeMap]: The texture to apply to the skybox.
//   - [IGLKSkyboxEffect.Center]: The center of the skybox.
//   - [IGLKSkyboxEffect.SetCenter]
//   - [IGLKSkyboxEffect.XSize]: The width of the skybox.
//   - [IGLKSkyboxEffect.SetXSize]
//   - [IGLKSkyboxEffect.YSize]: The height of the skybox.
//   - [IGLKSkyboxEffect.SetYSize]
//   - [IGLKSkyboxEffect.ZSize]: The depth of the skybox.
//   - [IGLKSkyboxEffect.SetZSize]
//
// # Setting the Skybox Transform
//
//   - [IGLKSkyboxEffect.Transform]: The transform applied before drawing the skybox.
//
// See: https://developer.apple.com/documentation/GLKit/GLKSkyboxEffect
type IGLKSkyboxEffect interface {
	objectivec.IObject

	// Topic: Naming the Effect

	// A string used to name your effect.
	Label() string
	SetLabel(value string)

	// Topic: Configuring the Skybox

	// The texture to apply to the skybox.
	TextureCubeMap() IGLKEffectPropertyTexture
	// The center of the skybox.
	Center() GLKVector3
	SetCenter(value GLKVector3)
	// The width of the skybox.
	XSize() unsafe.Pointer
	SetXSize(value unsafe.Pointer)
	// The height of the skybox.
	YSize() unsafe.Pointer
	SetYSize(value unsafe.Pointer)
	// The depth of the skybox.
	ZSize() unsafe.Pointer
	SetZSize(value unsafe.Pointer)

	// Topic: Setting the Skybox Transform

	// The transform applied before drawing the skybox.
	Transform() IGLKEffectPropertyTransform

	// Prepares an effect for OpenGL ES rendering.
	PrepareToDraw()
}

// Init initializes the instance.
func (g GLKSkyboxEffect) Init() GLKSkyboxEffect {
	rv := objc.Send[GLKSkyboxEffect](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GLKSkyboxEffect) Autorelease() GLKSkyboxEffect {
	rv := objc.Send[GLKSkyboxEffect](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGLKSkyboxEffect creates a new GLKSkyboxEffect instance.
func NewGLKSkyboxEffect() GLKSkyboxEffect {
	class := getGLKSkyboxEffectClass()
	rv := objc.Send[GLKSkyboxEffect](objc.ID(class.class), objc.Sel("new"))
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
func (g GLKSkyboxEffect) PrepareToDraw() {
	objc.Send[struct{}](g.ID, objc.Sel("prepareToDraw"))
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
// See: https://developer.apple.com/documentation/GLKit/GLKSkyboxEffect/label
func (g GLKSkyboxEffect) Label() string {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (g GLKSkyboxEffect) SetLabel(value string) {
	objc.Send[struct{}](g.ID, objc.Sel("setLabel:"), objc.String(value))
}

// The texture to apply to the skybox.
//
// # Discussion
//
// Your application should create a complete texture cube map in its
// initialization code. Then, assign the name of this texture to the
// [GLKSkyboxEffect.TextureCubeMap] property of the skybox object.
//
// See: https://developer.apple.com/documentation/GLKit/GLKSkyboxEffect/textureCubeMap
func (g GLKSkyboxEffect) TextureCubeMap() IGLKEffectPropertyTexture {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("textureCubeMap"))
	return GLKEffectPropertyTextureFromID(objc.ID(rv))
}

// The center of the skybox.
//
// # Discussion
//
// The property holds the `[x,y,z]` coordinates of the center of the skybox.
//
// See: https://developer.apple.com/documentation/GLKit/GLKSkyboxEffect/center
func (g GLKSkyboxEffect) Center() GLKVector3 {
	rv := objc.Send[GLKVector3](g.ID, objc.Sel("center"))
	return GLKVector3(rv)
}
func (g GLKSkyboxEffect) SetCenter(value GLKVector3) {
	objc.Send[struct{}](g.ID, objc.Sel("setCenter:"), value)
}

// The width of the skybox.
//
// See: https://developer.apple.com/documentation/GLKit/GLKSkyboxEffect/xSize
func (g GLKSkyboxEffect) XSize() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("xSize"))
	return rv
}
func (g GLKSkyboxEffect) SetXSize(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setXSize:"), value)
}

// The height of the skybox.
//
// See: https://developer.apple.com/documentation/GLKit/GLKSkyboxEffect/ySize
func (g GLKSkyboxEffect) YSize() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("ySize"))
	return rv
}
func (g GLKSkyboxEffect) SetYSize(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setYSize:"), value)
}

// The depth of the skybox.
//
// See: https://developer.apple.com/documentation/GLKit/GLKSkyboxEffect/zSize
func (g GLKSkyboxEffect) ZSize() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("zSize"))
	return rv
}
func (g GLKSkyboxEffect) SetZSize(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setZSize:"), value)
}

// The transform applied before drawing the skybox.
//
// # Discussion
//
// Your application uses this transform to set the position and orientation of
// the camera.
//
// See: https://developer.apple.com/documentation/GLKit/GLKSkyboxEffect/transform
func (g GLKSkyboxEffect) Transform() IGLKEffectPropertyTransform {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("transform"))
	return GLKEffectPropertyTransformFromID(objc.ID(rv))
}

// Protocol methods for GLKNamedEffect
