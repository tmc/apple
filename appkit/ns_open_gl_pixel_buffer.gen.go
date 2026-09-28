// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSOpenGLPixelBuffer] class.
var (
	_NSOpenGLPixelBufferClass     NSOpenGLPixelBufferClass
	_NSOpenGLPixelBufferClassOnce sync.Once
)

func getNSOpenGLPixelBufferClass() NSOpenGLPixelBufferClass {
	_NSOpenGLPixelBufferClassOnce.Do(func() {
		_NSOpenGLPixelBufferClass = NSOpenGLPixelBufferClass{class: objc.GetClass("NSOpenGLPixelBuffer")}
	})
	return _NSOpenGLPixelBufferClass
}

// GetNSOpenGLPixelBufferClass returns the class object for NSOpenGLPixelBuffer.
func GetNSOpenGLPixelBufferClass() NSOpenGLPixelBufferClass {
	return getNSOpenGLPixelBufferClass()
}

type NSOpenGLPixelBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSOpenGLPixelBufferClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSOpenGLPixelBufferClass) Alloc() NSOpenGLPixelBuffer {
	rv := objc.Send[NSOpenGLPixelBuffer](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// An object that provides access to accelerated offscreen rendering.
//
// # Overview
//
// Using offscreen rendering you could, for example, draw into the pixel
// buffer, then use the contents as a texture map elsewhere. Typically you
// initialize an [NSOpenGLPixelBuffer] object using the
// [NSOpenGLPixelBuffer.InitWithTextureTargetTextureInternalFormatTextureMaxMipMapLevelPixelsWidePixelsHigh]
// method and attach the resulting object to an OpenGL context with the
// [setPixelBuffer:cubeMapFace:mipMapLevel:currentVirtualScreen:] method of
// [NSOpenGLContext].
//
// Every [NSOpenGLPixelBuffer] object wraps a low-level, platform-specific
// Core OpenGL (CGL) pixel buffer object. Your application can retrieve the
// CGL pixel buffer by calling the [NSOpenGLPixelBuffer.CGLPBufferObj] method.
// For more information on the underling CGL pixel buffer, see [CGL].
//
// # Getting OpenGL Pixel Buffer Information
//
//   - [NSOpenGLPixelBuffer.CGLPBufferObj]: The underlying CGL pixel buffer object associated with the OpenGL pixel buffer object.
//   - [NSOpenGLPixelBuffer.PixelsHigh]: The height of the OpenGL pixel buffer’s texture (in pixels).
//   - [NSOpenGLPixelBuffer.PixelsWide]: The width of the OpenGL pixel buffer’s texture, in pixels.
//   - [NSOpenGLPixelBuffer.TextureInternalFormat]: The internal format of the OpenGL pixel buffer’s texture.
//   - [NSOpenGLPixelBuffer.TextureMaxMipMapLevel]: The maximum mipmap level of the OpenGL pixel buffer’s texture.
//   - [NSOpenGLPixelBuffer.TextureTarget]: The texture target of the OpenGL pixel buffer.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelBuffer
//
// [setPixelBuffer:cubeMapFace:mipMapLevel:currentVirtualScreen:]: https://developer.apple.com/documentation/AppKit/NSOpenGLContext/setPixelBuffer:cubeMapFace:mipMapLevel:currentVirtualScreen:
type NSOpenGLPixelBuffer struct {
	objectivec.Object
}

// NSOpenGLPixelBufferFromID constructs a [NSOpenGLPixelBuffer] from an objc.ID.
//
// An object that provides access to accelerated offscreen rendering.
func NSOpenGLPixelBufferFromID(id objc.ID) NSOpenGLPixelBuffer {
	return NSOpenGLPixelBuffer{objectivec.Object{ID: id}}
}

// Ensure NSOpenGLPixelBuffer implements INSOpenGLPixelBuffer.
var _ INSOpenGLPixelBuffer = NSOpenGLPixelBuffer{}

// An interface definition for the [NSOpenGLPixelBuffer] class.
//
// # Getting OpenGL Pixel Buffer Information
//
//   - [INSOpenGLPixelBuffer.CGLPBufferObj]: The underlying CGL pixel buffer object associated with the OpenGL pixel buffer object.
//   - [INSOpenGLPixelBuffer.PixelsHigh]: The height of the OpenGL pixel buffer’s texture (in pixels).
//   - [INSOpenGLPixelBuffer.PixelsWide]: The width of the OpenGL pixel buffer’s texture, in pixels.
//   - [INSOpenGLPixelBuffer.TextureInternalFormat]: The internal format of the OpenGL pixel buffer’s texture.
//   - [INSOpenGLPixelBuffer.TextureMaxMipMapLevel]: The maximum mipmap level of the OpenGL pixel buffer’s texture.
//   - [INSOpenGLPixelBuffer.TextureTarget]: The texture target of the OpenGL pixel buffer.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelBuffer
type INSOpenGLPixelBuffer interface {
	objectivec.IObject

	// Topic: Getting OpenGL Pixel Buffer Information

	// The underlying CGL pixel buffer object associated with the OpenGL pixel buffer object.
	CGLPBufferObj() unsafe.Pointer
	// The height of the OpenGL pixel buffer’s texture (in pixels).
	PixelsHigh() int32
	// The width of the OpenGL pixel buffer’s texture, in pixels.
	PixelsWide() int32
	// The internal format of the OpenGL pixel buffer’s texture.
	TextureInternalFormat() uint32
	// The maximum mipmap level of the OpenGL pixel buffer’s texture.
	TextureMaxMipMapLevel() int32
	// The texture target of the OpenGL pixel buffer.
	TextureTarget() uint32
}

// Init initializes the instance.
func (o NSOpenGLPixelBuffer) Init() NSOpenGLPixelBuffer {
	rv := objc.Send[NSOpenGLPixelBuffer](o.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (o NSOpenGLPixelBuffer) Autorelease() NSOpenGLPixelBuffer {
	rv := objc.Send[NSOpenGLPixelBuffer](o.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSOpenGLPixelBuffer creates a new NSOpenGLPixelBuffer instance.
func NewNSOpenGLPixelBuffer() NSOpenGLPixelBuffer {
	class := getNSOpenGLPixelBufferClass()
	rv := objc.Send[NSOpenGLPixelBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSOpenGLPixelBuffer] instead.
//
//go:fix inline
func NewOpenGLPixelBuffer() NSOpenGLPixelBuffer {
	return NewNSOpenGLPixelBuffer()
}

// Initializes and returns an OpenGL pixel buffer object that encapsulates an
// existing CGL pixel buffer object.
//
// pbuffer: The CGL pixel buffer object to wrap.
//
// # Return Value
//
// An initialized [NSOpenGLPixelBuffer] object.
//
// # Discussion
//
// If your application already has a CGL pixel buffer object, you can wrap it
// inside an [NSOpenGLPixelBuffer] object by using this initializer. This
// method retains the CGL pixel buffer object by calling the
// [CGLRetainPBuffer] function.
//
// Your application should not call [CGLDestroyPBuffer] to dispose of the CGL
// pixel buffer object. Instead, your application should call
// [CGLReleasePBuffer] to decrement its reference count.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelBuffer/initWithCGLPBufferObj:
func NewNSOpenGLPixelBufferWithCGLPBufferObj(pbuffer unsafe.Pointer) NSOpenGLPixelBuffer {
	instance := getNSOpenGLPixelBufferClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCGLPBufferObj:"), pbuffer)
	return NSOpenGLPixelBufferFromID(rv)
}

// Deprecated: Use [NewNSOpenGLPixelBufferWithCGLPBufferObj] instead.
//
//go:fix inline
func NewOpenGLPixelBufferWithCGLPBufferObj(pbuffer unsafe.Pointer) NSOpenGLPixelBuffer {
	return NewNSOpenGLPixelBufferWithCGLPBufferObj(pbuffer)
}

// Returns an [NSOpenGLPixelBuffer] object initialized with the specified
// parameters.
//
// target: The texture object. This value should be one of the following:
// `GL_TEXTURE_2D`,`GL_TEXTURE_CUBE_MAP`, or `GL_TEXTURE_RECTANGLE_EXT`.
//
// format: The base internal format of the texture. This value should be `GL_RGB`,
// `GL_RGBA`, or `GL_DEPTH_COMPONENT`.
//
// maxLevel: The desired maximum mipmap level of the structure, starting with zero.
//
// pixelsWide: The width of the texture (in pixels) in the pixel buffer.
//
// pixelsHigh: The height of the texture (in pixels) in the pixel buffer.
//
// # Return Value
//
// An initialized [NSOpenGLPixelBuffer] object or `nil` if the initialization
// failed. Initialization can fail if there is inconsistency among the
// parameter values. See the OpenGL documentation for `glTexImage2D` for more
// information.
//
// # Discussion
//
// The value you pass to the `target` parameter defines several other
// constraints that are then applied to the remaining parameters. The list
// below gives the values you can pass to `target` and the additional
// constraints.
//
// - `GL_TEXTURE_2D` - `GL_TEXTURE_CUBE_MAP` - the values in `pixelsWide` and
// `pixelsHigh` must be equal. - `GL_TEXTURE_RECTANGLE_EXT` - `maxLevel` must
// be zero.
//
// Normally, when using the `GL_TEXTURE_2D` and `GL_TEXTURE_CUBE_MAP` targets,
// you must specify width and height values that are powers of two. When the
// `ARB_texture_non_power_of_two` extension is present, however, some types of
// hardware can support values that are not powers of two. You should check
// for the presence of this extension before specifying non power-of-two
// values.
//
// If the texture map cannot be created, you can use the `glGetError` function
// to get the error code.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelBuffer/initWithTextureTarget:textureInternalFormat:textureMaxMipMapLevel:pixelsWide:pixelsHigh:
func NewNSOpenGLPixelBufferWithTextureTargetTextureInternalFormatTextureMaxMipMapLevelPixelsWidePixelsHigh(target uint32, format uint32, maxLevel int32, pixelsWide int32, pixelsHigh int32) NSOpenGLPixelBuffer {
	instance := getNSOpenGLPixelBufferClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTextureTarget:textureInternalFormat:textureMaxMipMapLevel:pixelsWide:pixelsHigh:"), target, format, maxLevel, pixelsWide, pixelsHigh)
	return NSOpenGLPixelBufferFromID(rv)
}

// Deprecated: Use [NewNSOpenGLPixelBufferWithTextureTargetTextureInternalFormatTextureMaxMipMapLevelPixelsWidePixelsHigh] instead.
//
//go:fix inline
func NewOpenGLPixelBufferWithTextureTargetTextureInternalFormatTextureMaxMipMapLevelPixelsWidePixelsHigh(target uint32, format uint32, maxLevel int32, pixelsWide int32, pixelsHigh int32) NSOpenGLPixelBuffer {
	return NewNSOpenGLPixelBufferWithTextureTargetTextureInternalFormatTextureMaxMipMapLevelPixelsWidePixelsHigh(target, format, maxLevel, pixelsWide, pixelsHigh)
}

// The underlying CGL pixel buffer object associated with the OpenGL pixel
// buffer object.
//
// # Return Value
//
// The CGL pixel buffer object that encapsulates the actual pixel buffer.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelBuffer/CGLPBufferObj
func (o NSOpenGLPixelBuffer) CGLPBufferObj() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](o.ID, objc.Sel("CGLPBufferObj"))
	return rv
}

// The height of the OpenGL pixel buffer’s texture (in pixels).
//
// # Return Value
//
// The height of the texture (in pixels).
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelBuffer/pixelsHigh
func (o NSOpenGLPixelBuffer) PixelsHigh() int32 {
	rv := objc.Send[int32](o.ID, objc.Sel("pixelsHigh"))
	return rv
}

// The width of the OpenGL pixel buffer’s texture, in pixels.
//
// # Return Value
//
// The width of the texture (in pixels).
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelBuffer/pixelsWide
func (o NSOpenGLPixelBuffer) PixelsWide() int32 {
	rv := objc.Send[int32](o.ID, objc.Sel("pixelsWide"))
	return rv
}

// The internal format of the OpenGL pixel buffer’s texture.
//
// # Return Value
//
// The texture format, which can be one of the following values: `GL_RGB`,
// `GL_RGBA`, or `GL_DEPTH_COMPONENT`.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelBuffer/textureInternalFormat
func (o NSOpenGLPixelBuffer) TextureInternalFormat() uint32 {
	rv := objc.Send[uint32](o.ID, objc.Sel("textureInternalFormat"))
	return rv
}

// The maximum mipmap level of the OpenGL pixel buffer’s texture.
//
// # Return Value
//
// The maximum mipmap level.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelBuffer/textureMaxMipMapLevel
func (o NSOpenGLPixelBuffer) TextureMaxMipMapLevel() int32 {
	rv := objc.Send[int32](o.ID, objc.Sel("textureMaxMipMapLevel"))
	return rv
}

// The texture target of the OpenGL pixel buffer.
//
// # Return Value
//
// The texture target, which can be one of the following values:
// `GL_TEXTURE_2D`, `GL_TEXTURE_CUBE_MAP`, or `GL_TEXTURE_RECTANGLE_EXT`.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelBuffer/textureTarget
func (o NSOpenGLPixelBuffer) TextureTarget() uint32 {
	rv := objc.Send[uint32](o.ID, objc.Sel("textureTarget"))
	return rv
}
