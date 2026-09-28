// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GLKTextureInfo] class.
var (
	_GLKTextureInfoClass     GLKTextureInfoClass
	_GLKTextureInfoClassOnce sync.Once
)

func getGLKTextureInfoClass() GLKTextureInfoClass {
	_GLKTextureInfoClassOnce.Do(func() {
		_GLKTextureInfoClass = GLKTextureInfoClass{class: objc.GetClass("GLKTextureInfo")}
	})
	return _GLKTextureInfoClass
}

// GetGLKTextureInfoClass returns the class object for GLKTextureInfo.
func GetGLKTextureInfoClass() GLKTextureInfoClass {
	return getGLKTextureInfoClass()
}

type GLKTextureInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GLKTextureInfoClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GLKTextureInfoClass) Alloc() GLKTextureInfo {
	rv := objc.Send[GLKTextureInfo](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// Information about OpenGL textures created by the [GLKTextureLoader] class.
//
// # Overview
//
// When your app loads textures using the [GLKTextureLoader] class, the
// texture loader returns information about the textures using
// [GLKTextureInfo] objects. Your app never creates [GLKTextureInfo] objects
// directly.
//
// # Reading Texture Information
//
//   - [GLKTextureInfo.Name]: The OpenGL context’s name for the texture.
//   - [GLKTextureInfo.Target]: The OpenGL binding target for the texture.
//   - [GLKTextureInfo.Height]: The height of the loaded texture.
//   - [GLKTextureInfo.Width]: The width of the loaded texture.
//   - [GLKTextureInfo.TextureOrigin]: The location of the origin in the loaded texture.
//   - [GLKTextureInfo.AlphaState]: The state of the alpha component in the loaded texture.
//   - [GLKTextureInfo.ContainsMipmaps]: A Boolean value that states whether the loaded texture contains mip maps.
//
// # Instance Properties
//
//   - [GLKTextureInfo.ArrayLength]
//   - [GLKTextureInfo.Depth]
//   - [GLKTextureInfo.MimapLevelCount]
//
// See: https://developer.apple.com/documentation/GLKit/GLKTextureInfo
type GLKTextureInfo struct {
	objectivec.Object
}

// GLKTextureInfoFromID constructs a [GLKTextureInfo] from an objc.ID.
//
// Information about OpenGL textures created by the [GLKTextureLoader] class.
func GLKTextureInfoFromID(id objc.ID) GLKTextureInfo {
	return GLKTextureInfo{objectivec.Object{ID: id}}
}

// NOTE: GLKTextureInfo adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GLKTextureInfo] class.
//
// # Reading Texture Information
//
//   - [IGLKTextureInfo.Name]: The OpenGL context’s name for the texture.
//   - [IGLKTextureInfo.Target]: The OpenGL binding target for the texture.
//   - [IGLKTextureInfo.Height]: The height of the loaded texture.
//   - [IGLKTextureInfo.Width]: The width of the loaded texture.
//   - [IGLKTextureInfo.TextureOrigin]: The location of the origin in the loaded texture.
//   - [IGLKTextureInfo.AlphaState]: The state of the alpha component in the loaded texture.
//   - [IGLKTextureInfo.ContainsMipmaps]: A Boolean value that states whether the loaded texture contains mip maps.
//
// # Instance Properties
//
//   - [IGLKTextureInfo.ArrayLength]
//   - [IGLKTextureInfo.Depth]
//   - [IGLKTextureInfo.MimapLevelCount]
//
// See: https://developer.apple.com/documentation/GLKit/GLKTextureInfo
type IGLKTextureInfo interface {
	objectivec.IObject

	// Topic: Reading Texture Information

	// The OpenGL context’s name for the texture.
	Name() unsafe.Pointer
	// The OpenGL binding target for the texture.
	Target() unsafe.Pointer
	// The height of the loaded texture.
	Height() unsafe.Pointer
	// The width of the loaded texture.
	Width() unsafe.Pointer
	// The location of the origin in the loaded texture.
	TextureOrigin() GLKTextureInfoOrigin
	// The state of the alpha component in the loaded texture.
	AlphaState() GLKTextureInfoAlphaState
	// A Boolean value that states whether the loaded texture contains mip maps.
	ContainsMipmaps() bool

	// Topic: Instance Properties

	ArrayLength() unsafe.Pointer
	Depth() unsafe.Pointer
	MimapLevelCount() unsafe.Pointer
}

// Init initializes the instance.
func (g GLKTextureInfo) Init() GLKTextureInfo {
	rv := objc.Send[GLKTextureInfo](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GLKTextureInfo) Autorelease() GLKTextureInfo {
	rv := objc.Send[GLKTextureInfo](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGLKTextureInfo creates a new GLKTextureInfo instance.
func NewGLKTextureInfo() GLKTextureInfo {
	class := getGLKTextureInfoClass()
	rv := objc.Send[GLKTextureInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// The OpenGL context’s name for the texture.
//
// # Discussion
//
// Your app uses this identifier whenever it wants to bind the texture to a
// context.
//
// See: https://developer.apple.com/documentation/GLKit/GLKTextureInfo/name-swift.property
func (g GLKTextureInfo) Name() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("name"))
	return rv
}

// The OpenGL binding target for the texture.
//
// # Discussion
//
// Your app uses this property as the target value when it binds the texture
// to a context.
//
// See: https://developer.apple.com/documentation/GLKit/GLKTextureInfo/target-swift.property
func (g GLKTextureInfo) Target() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("target"))
	return rv
}

// The height of the loaded texture.
//
// See: https://developer.apple.com/documentation/GLKit/GLKTextureInfo/height-swift.property
func (g GLKTextureInfo) Height() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("height"))
	return rv
}

// The width of the loaded texture.
//
// See: https://developer.apple.com/documentation/GLKit/GLKTextureInfo/width-swift.property
func (g GLKTextureInfo) Width() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("width"))
	return rv
}

// The location of the origin in the loaded texture.
//
// See: https://developer.apple.com/documentation/GLKit/GLKTextureInfo/textureOrigin-swift.property
func (g GLKTextureInfo) TextureOrigin() GLKTextureInfoOrigin {
	rv := objc.Send[GLKTextureInfoOrigin](g.ID, objc.Sel("textureOrigin"))
	return GLKTextureInfoOrigin(rv)
}

// The state of the alpha component in the loaded texture.
//
// See: https://developer.apple.com/documentation/GLKit/GLKTextureInfo/alphaState-swift.property
func (g GLKTextureInfo) AlphaState() GLKTextureInfoAlphaState {
	rv := objc.Send[GLKTextureInfoAlphaState](g.ID, objc.Sel("alphaState"))
	return GLKTextureInfoAlphaState(rv)
}

// A Boolean value that states whether the loaded texture contains mip maps.
//
// See: https://developer.apple.com/documentation/GLKit/GLKTextureInfo/containsMipmaps-swift.property
func (g GLKTextureInfo) ContainsMipmaps() bool {
	rv := objc.Send[bool](g.ID, objc.Sel("containsMipmaps"))
	return rv
}

// See: https://developer.apple.com/documentation/GLKit/GLKTextureInfo/arrayLength-swift.property
func (g GLKTextureInfo) ArrayLength() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("arrayLength"))
	return rv
}

// See: https://developer.apple.com/documentation/GLKit/GLKTextureInfo/depth-swift.property
func (g GLKTextureInfo) Depth() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("depth"))
	return rv
}

// See: https://developer.apple.com/documentation/GLKit/GLKTextureInfo/mimapLevelCount-swift.property
func (g GLKTextureInfo) MimapLevelCount() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](g.ID, objc.Sel("mimapLevelCount"))
	return rv
}
