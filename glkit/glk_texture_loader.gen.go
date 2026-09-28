// Code generated from Apple documentation for GLKit. DO NOT EDIT.

package glkit

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GLKTextureLoader] class.
var (
	_GLKTextureLoaderClass     GLKTextureLoaderClass
	_GLKTextureLoaderClassOnce sync.Once
)

func getGLKTextureLoaderClass() GLKTextureLoaderClass {
	_GLKTextureLoaderClassOnce.Do(func() {
		_GLKTextureLoaderClass = GLKTextureLoaderClass{class: objc.GetClass("GLKTextureLoader")}
	})
	return _GLKTextureLoaderClass
}

// GetGLKTextureLoaderClass returns the class object for GLKTextureLoader.
func GetGLKTextureLoaderClass() GLKTextureLoaderClass {
	return getGLKTextureLoaderClass()
}

type GLKTextureLoaderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GLKTextureLoaderClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GLKTextureLoaderClass) Alloc() GLKTextureLoader {
	rv := objc.Send[GLKTextureLoader](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// A utility class that simplifies loading OpenGL or OpenGL ES texture datas
// from a variety of image file formats.
//
// # Overview
//
// The [GLKTextureLoader] class can load two-dimensional or cubemap textures
// in most image formats supported by the Image I/O framework. In iOS, it can
// also load textures compressed in the PVRTC format. It can load the data
// synchronously or asynchronously.
//
// To load textures synchronously, make a context with the desired sharegroup
// the current context, and then call one or more of the class methods. The
// returned texture info object includes details about the loaded texture.
//
// To load textures asynchronously, your initialization code allocates and
// initializes a new [GLKTextureLoader] object using the sharegroup object
// that should be the destination for new textures. Then, to load a texture,
// your app calls one of the texture loader’s instance methods, passing in a
// completion handler block to be called when the texture has been loaded.
//
// The following OpenGL properties are set for a newly created, non-mipmapped
// texture:
//
// - `GL_TEXTURE_MIN_FILTER`:`GL_LINEAR` - `GL_TEXTURE_MAG_FILTER`:`GL_LINEAR`
// - `GL_TEXTURE_WRAP_S`:`GL_CLAMP_TO_EDGE` -
// `GL_TEXTURE_WRAP_T`:`GL_CLAMP_TO_EDGE`
//
// The following OpenGL properties are set for a newly created, mipmapped
// texture:
//
// - `GL_TEXTURE_MIN_FILTER`:`GL_LINEAR_MIPMAP_LINEAR` -
// `GL_TEXTURE_MAG_FILTER`:`GL_LINEAR` -
// `GL_TEXTURE_WRAP_S`:`GL_CLAMP_TO_EDGE` -
// `GL_TEXTURE_WRAP_T`:`GL_CLAMP_TO_EDGE`
//
// The [GLKTextureLoader] and [GLKTextureInfo] classes do not manage the
// OpenGL texture for you. Once the texture is returned to your app, you are
// responsible for it. This means that after your app is finished using an
// OpenGL texture, it must explicitly deallocate it by calling the
// `glDeleteTextures` function.
//
// See: https://developer.apple.com/documentation/GLKit/GLKTextureLoader
type GLKTextureLoader struct {
	objectivec.Object
}

// GLKTextureLoaderFromID constructs a [GLKTextureLoader] from an objc.ID.
//
// A utility class that simplifies loading OpenGL or OpenGL ES texture datas
// from a variety of image file formats.
func GLKTextureLoaderFromID(id objc.ID) GLKTextureLoader {
	return GLKTextureLoader{objectivec.Object{ID: id}}
}

// NOTE: GLKTextureLoader adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GLKTextureLoader] class.
//
// See: https://developer.apple.com/documentation/GLKit/GLKTextureLoader
type IGLKTextureLoader interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GLKTextureLoader) Init() GLKTextureLoader {
	rv := objc.Send[GLKTextureLoader](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GLKTextureLoader) Autorelease() GLKTextureLoader {
	rv := objc.Send[GLKTextureLoader](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGLKTextureLoader creates a new GLKTextureLoader instance.
func NewGLKTextureLoader() GLKTextureLoader {
	class := getGLKTextureLoaderClass()
	rv := objc.Send[GLKTextureLoader](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Initializes a new texture loader object.
//
// context: The share context used to store new textures.
//
// # Return Value
//
// A newly initialized texture loader.
//
// # Discussion
//
// You only create a texture loader object when your app needs to load
// textures asynchronously.
//
// See: https://developer.apple.com/documentation/GLKit/GLKTextureLoader/init(share:)
func NewGLKTextureLoaderWithShareContext(context appkit.NSOpenGLContext) GLKTextureLoader {
	instance := getGLKTextureLoaderClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithShareContext:"), context)
	return GLKTextureLoaderFromID(rv)
}

// Initializes a new texture loader object.
//
// sharegroup: The sharegroup used to store new textures.
//
// # Return Value
//
// A newly initialized texture loader.
//
// # Discussion
//
// You only create a texture loader object when your app needs to load
// textures asynchronously.
//
// See: https://developer.apple.com/documentation/GLKit/GLKTextureLoader/init(sharegroup:)
func NewGLKTextureLoaderWithSharegroup(sharegroup objectivec.IObject) GLKTextureLoader {
	instance := getGLKTextureLoaderClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithSharegroup:"), sharegroup)
	return GLKTextureLoaderFromID(rv)
}
