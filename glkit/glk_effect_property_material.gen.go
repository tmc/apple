// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GLKEffectPropertyMaterial] class.
var (
	_GLKEffectPropertyMaterialClass     GLKEffectPropertyMaterialClass
	_GLKEffectPropertyMaterialClassOnce sync.Once
)

func getGLKEffectPropertyMaterialClass() GLKEffectPropertyMaterialClass {
	_GLKEffectPropertyMaterialClassOnce.Do(func() {
		_GLKEffectPropertyMaterialClass = GLKEffectPropertyMaterialClass{class: objc.GetClass("GLKEffectPropertyMaterial")}
	})
	return _GLKEffectPropertyMaterialClass
}

// GetGLKEffectPropertyMaterialClass returns the class object for GLKEffectPropertyMaterial.
func GetGLKEffectPropertyMaterialClass() GLKEffectPropertyMaterialClass {
	return getGLKEffectPropertyMaterialClass()
}

type GLKEffectPropertyMaterialClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GLKEffectPropertyMaterialClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GLKEffectPropertyMaterialClass) Alloc() GLKEffectPropertyMaterial {
	rv := objc.Send[GLKEffectPropertyMaterial](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// Surface appearance properties for use in GLKit rendering effects.
//
// # Overview
//
// The [GLKEffectPropertyMaterial] class defines properties used to configure
// the characteristics of the surface being lit. The material properties for
// an effect interact with light properties on the same effect to determine
// how that surface is lit within the scene. The behavior of this class
// matches the material properties and lighting calculations defined in the
// OpenGL ES 1.1 specification.
//
// # Material Properties
//
//   - [GLKEffectPropertyMaterial.AmbientColor]: The ambient color of the material.
//   - [GLKEffectPropertyMaterial.SetAmbientColor]
//   - [GLKEffectPropertyMaterial.DiffuseColor]: The diffuse color of the material.
//   - [GLKEffectPropertyMaterial.SetDiffuseColor]
//   - [GLKEffectPropertyMaterial.EmissiveColor]: The emissive color of the material.
//   - [GLKEffectPropertyMaterial.SetEmissiveColor]
//   - [GLKEffectPropertyMaterial.Shininess]: The shininess of the material, used when calculating specular lighting effects.
//   - [GLKEffectPropertyMaterial.SetShininess]
//   - [GLKEffectPropertyMaterial.SpecularColor]: The specular color of the material.
//   - [GLKEffectPropertyMaterial.SetSpecularColor]
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyMaterial
type GLKEffectPropertyMaterial struct {
	GLKEffectProperty
}

// GLKEffectPropertyMaterialFromID constructs a [GLKEffectPropertyMaterial] from an objc.ID.
//
// Surface appearance properties for use in GLKit rendering effects.
func GLKEffectPropertyMaterialFromID(id objc.ID) GLKEffectPropertyMaterial {
	return GLKEffectPropertyMaterial{GLKEffectProperty: GLKEffectPropertyFromID(id)}
}

// NOTE: GLKEffectPropertyMaterial adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GLKEffectPropertyMaterial] class.
//
// # Material Properties
//
//   - [IGLKEffectPropertyMaterial.AmbientColor]: The ambient color of the material.
//   - [IGLKEffectPropertyMaterial.SetAmbientColor]
//   - [IGLKEffectPropertyMaterial.DiffuseColor]: The diffuse color of the material.
//   - [IGLKEffectPropertyMaterial.SetDiffuseColor]
//   - [IGLKEffectPropertyMaterial.EmissiveColor]: The emissive color of the material.
//   - [IGLKEffectPropertyMaterial.SetEmissiveColor]
//   - [IGLKEffectPropertyMaterial.Shininess]: The shininess of the material, used when calculating specular lighting effects.
//   - [IGLKEffectPropertyMaterial.SetShininess]
//   - [IGLKEffectPropertyMaterial.SpecularColor]: The specular color of the material.
//   - [IGLKEffectPropertyMaterial.SetSpecularColor]
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyMaterial
type IGLKEffectPropertyMaterial interface {
	IGLKEffectProperty

	// Topic: Material Properties

	// The ambient color of the material.
	AmbientColor() GLKVector4
	SetAmbientColor(value GLKVector4)
	// The diffuse color of the material.
	DiffuseColor() GLKVector4
	SetDiffuseColor(value GLKVector4)
	// The emissive color of the material.
	EmissiveColor() GLKVector4
	SetEmissiveColor(value GLKVector4)
	// The shininess of the material, used when calculating specular lighting effects.
	Shininess() unsafe.Pointer
	SetShininess(value unsafe.Pointer)
	// The specular color of the material.
	SpecularColor() GLKVector4
	SetSpecularColor(value GLKVector4)
}

// Init initializes the instance.
func (g GLKEffectPropertyMaterial) Init() GLKEffectPropertyMaterial {
	rv := objc.Send[GLKEffectPropertyMaterial](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GLKEffectPropertyMaterial) Autorelease() GLKEffectPropertyMaterial {
	rv := objc.Send[GLKEffectPropertyMaterial](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGLKEffectPropertyMaterial creates a new GLKEffectPropertyMaterial instance.
func NewGLKEffectPropertyMaterial() GLKEffectPropertyMaterial {
	class := getGLKEffectPropertyMaterialClass()
	rv := objc.Send[GLKEffectPropertyMaterial](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// The ambient color of the material.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyMaterial/ambientColor
func (g GLKEffectPropertyMaterial) AmbientColor() GLKVector4 {
	rv := objc.Send[GLKVector4](g.ID, objc.Sel("ambientColor"))
	return GLKVector4(rv)
}
func (g GLKEffectPropertyMaterial) SetAmbientColor(value GLKVector4) {
	objc.Send[struct{}](g.ID, objc.Sel("setAmbientColor:"), value)
}

// The diffuse color of the material.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyMaterial/diffuseColor
func (g GLKEffectPropertyMaterial) DiffuseColor() GLKVector4 {
	rv := objc.Send[GLKVector4](g.ID, objc.Sel("diffuseColor"))
	return GLKVector4(rv)
}
func (g GLKEffectPropertyMaterial) SetDiffuseColor(value GLKVector4) {
	objc.Send[struct{}](g.ID, objc.Sel("setDiffuseColor:"), value)
}

// The emissive color of the material.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyMaterial/emissiveColor
func (g GLKEffectPropertyMaterial) EmissiveColor() GLKVector4 {
	rv := objc.Send[GLKVector4](g.ID, objc.Sel("emissiveColor"))
	return GLKVector4(rv)
}
func (g GLKEffectPropertyMaterial) SetEmissiveColor(value GLKVector4) {
	objc.Send[struct{}](g.ID, objc.Sel("setEmissiveColor:"), value)
}

// The shininess of the material, used when calculating specular lighting
// effects.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyMaterial/shininess
func (g GLKEffectPropertyMaterial) Shininess() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("shininess"))
	return rv
}
func (g GLKEffectPropertyMaterial) SetShininess(value unsafe.Pointer) {
	objc.Send[struct{}](g.ID, objc.Sel("setShininess:"), value)
}

// The specular color of the material.
//
// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyMaterial/specularColor
func (g GLKEffectPropertyMaterial) SpecularColor() GLKVector4 {
	rv := objc.Send[GLKVector4](g.ID, objc.Sel("specularColor"))
	return GLKVector4(rv)
}
func (g GLKEffectPropertyMaterial) SetSpecularColor(value GLKVector4) {
	objc.Send[struct{}](g.ID, objc.Sel("setSpecularColor:"), value)
}
