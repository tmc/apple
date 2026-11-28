// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSOpenGLPixelFormat] class.
var (
	_NSOpenGLPixelFormatClass     NSOpenGLPixelFormatClass
	_NSOpenGLPixelFormatClassOnce sync.Once
)

func getNSOpenGLPixelFormatClass() NSOpenGLPixelFormatClass {
	_NSOpenGLPixelFormatClassOnce.Do(func() {
		_NSOpenGLPixelFormatClass = NSOpenGLPixelFormatClass{class: objc.GetClass("NSOpenGLPixelFormat")}
	})
	return _NSOpenGLPixelFormatClass
}

// GetNSOpenGLPixelFormatClass returns the class object for NSOpenGLPixelFormat.
func GetNSOpenGLPixelFormatClass() NSOpenGLPixelFormatClass {
	return getNSOpenGLPixelFormatClass()
}

type NSOpenGLPixelFormatClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSOpenGLPixelFormatClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSOpenGLPixelFormatClass) Alloc() NSOpenGLPixelFormat {
	rv := objc.Send[NSOpenGLPixelFormat](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// An object that specifies the types of buffers and other attributes of the
// OpenGL context.
//
// # Overview
//
// To render with OpenGL into an [NSOpenGLContext], you must specify the
// context’s pixel format.
//
// Every [NSOpenGLPixelFormat] object wraps a low-level, platform-specific
// Core OpenGL (CGL) pixel format object. Your application can retrieve the
// CGL pixel format object by calling the
// [NSOpenGLPixelFormat.CGLPixelFormatObj] method. For more information on the
// underling CGL pixel format object, see [CGL].
//
// # Managing the Pixel Format
//
//   - [NSOpenGLPixelFormat.CGLPixelFormatObj]: The low-level, platform-specific Core OpenGL (CGL) pixel format object represented by the receiver.
//   - [NSOpenGLPixelFormat.NumberOfVirtualScreens]: The number of virtual screens associated with the OpenGL pixel format.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelFormat
type NSOpenGLPixelFormat struct {
	objectivec.Object
}

// NSOpenGLPixelFormatFromID constructs a [NSOpenGLPixelFormat] from an objc.ID.
//
// An object that specifies the types of buffers and other attributes of the
// OpenGL context.
func NSOpenGLPixelFormatFromID(id objc.ID) NSOpenGLPixelFormat {
	return NSOpenGLPixelFormat{objectivec.Object{ID: id}}
}

// NOTE: NSOpenGLPixelFormat adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSOpenGLPixelFormat] class.
//
// # Managing the Pixel Format
//
//   - [INSOpenGLPixelFormat.CGLPixelFormatObj]: The low-level, platform-specific Core OpenGL (CGL) pixel format object represented by the receiver.
//   - [INSOpenGLPixelFormat.NumberOfVirtualScreens]: The number of virtual screens associated with the OpenGL pixel format.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelFormat
type INSOpenGLPixelFormat interface {
	objectivec.IObject

	// Topic: Managing the Pixel Format

	// The low-level, platform-specific Core OpenGL (CGL) pixel format object represented by the receiver.
	CGLPixelFormatObj() unsafe.Pointer
	// The number of virtual screens associated with the OpenGL pixel format.
	NumberOfVirtualScreens() int32

	EncodeWithCoder(coder foundation.INSCoder)
}

// Init initializes the instance.
func (o NSOpenGLPixelFormat) Init() NSOpenGLPixelFormat {
	rv := objc.Send[NSOpenGLPixelFormat](o.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (o NSOpenGLPixelFormat) Autorelease() NSOpenGLPixelFormat {
	rv := objc.Send[NSOpenGLPixelFormat](o.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSOpenGLPixelFormat creates a new NSOpenGLPixelFormat instance.
func NewNSOpenGLPixelFormat() NSOpenGLPixelFormat {
	class := getNSOpenGLPixelFormatClass()
	rv := objc.Send[NSOpenGLPixelFormat](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSOpenGLPixelFormat] instead.
//
//go:fix inline
func NewOpenGLPixelFormat() NSOpenGLPixelFormat {
	return NewNSOpenGLPixelFormat()
}

// Returns an OpenGL pixel format object initialized with specified pixel
// format attributes.
//
// attribs: A 0-terminated array containing Boolean and integer attribute constants.
// The presence of a Boolean attribute implies a value of true while its
// absence implies a value of false. Integer constants must be followed by the
// desired value. For a listing of attribute constants, see the constants in
// [OpenGL Pixel Format Attributes].
//
// # Return Value
//
// An initialized [NSOpenGLPixelFormat] object whose attributes match the
// desired attributes as close as possible, or `nil` if an object with the
// desired attributes could not be initialized.
//
// # Discussion
//
// On return, the Boolean attributes of the receiver match the values
// specified in `attribs`, and the integer attributes are as close to the
// specified values as can be provided by the system.
//
// The existence of a Boolean attribute constant in `attribs` implies a true
// value. The Boolean attribute constants are:
//
// - [NSOpenGLPFAAllRenderers] - [NSOpenGLPFADoubleBuffer] -
// [NSOpenGLPFAStereo] - [NSOpenGLPFAMinimumPolicy] -
// [NSOpenGLPFAMaximumPolicy] - [NSOpenGLPFAOffScreen] -
// [NSOpenGLPFAFullScreen] - [NSOpenGLPFASingleRenderer] -
// [NSOpenGLPFANoRecovery] - [NSOpenGLPFAAccelerated] -
// [NSOpenGLPFAClosestPolicy] - [NSOpenGLPFARobust] -
// [NSOpenGLPFABackingStore] - [NSOpenGLPFAWindow] - [NSOpenGLPFAMultiScreen]
// - [NSOpenGLPFACompliant] - [NSOpenGLPFAPixelBuffer]
//
// The integer constants must be followed by a value. These constants are:
//
// - [NSOpenGLPFAAuxBuffers] - [NSOpenGLPFAColorSize] - [NSOpenGLPFAAlphaSize]
// - [NSOpenGLPFADepthSize] - [NSOpenGLPFAStencilSize] -
// [NSOpenGLPFAAccumSize] - [NSOpenGLPFARendererID] - [NSOpenGLPFAScreenMask]
//
// This code fragment creates a double-buffered pixel format with a 32-bit
// depth buffer:
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelFormat/init(attributes:)
//
// [OpenGL Pixel Format Attributes]: https://developer.apple.com/documentation/AppKit/opengl-pixel-format-attributes
func NewNSOpenGLPixelFormatWithAttributes(attribs NSOpenGLPixelFormatAttribute) NSOpenGLPixelFormat {
	instance := getNSOpenGLPixelFormatClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithAttributes:"), attribs)
	return NSOpenGLPixelFormatFromID(rv)
}

// Deprecated: Use [NewNSOpenGLPixelFormatWithAttributes] instead.
//
//go:fix inline
func NewOpenGLPixelFormatWithAttributes(attribs NSOpenGLPixelFormatAttribute) NSOpenGLPixelFormat {
	return NewNSOpenGLPixelFormatWithAttributes(attribs)
}

// Returns an OpenGL pixel format object initialized with using an existing
// CGL pixel format object.
//
// format: An existing CGL pixel format object.
//
// # Return Value
//
// An intialized [NSOpenGLPixelFormat] object that wraps the CGL pixel format
// object.
//
// # Discussion
//
// If your application already has a low-level CGL pixel format object, you
// can create an [NSOpenGLPixelFormat] object to wrap it by calling this
// initializer. The [NSOpenGLPixelFormat] object retains the CGL pixel format
// object by calling the `CGLRetainPixelFormat(_:)` function.
//
// Your application should not call `CGLDestroyPixelFormat(_:)` to dispose of
// the CGL pixel format object. Instead, your application should call
// `CGLReleasePixelFormat(_:)` to decrement its reference count.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelFormat/init(cglPixelFormatObj:)
func NewNSOpenGLPixelFormatWithCGLPixelFormatObj(format unsafe.Pointer) NSOpenGLPixelFormat {
	instance := getNSOpenGLPixelFormatClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCGLPixelFormatObj:"), format)
	return NSOpenGLPixelFormatFromID(rv)
}

// Deprecated: Use [NewNSOpenGLPixelFormatWithCGLPixelFormatObj] instead.
//
//go:fix inline
func NewOpenGLPixelFormatWithCGLPixelFormatObj(format unsafe.Pointer) NSOpenGLPixelFormat {
	return NewNSOpenGLPixelFormatWithCGLPixelFormatObj(format)
}

// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelFormat/init(coder:)
func NewNSOpenGLPixelFormatWithCoder(coder foundation.INSCoder) NSOpenGLPixelFormat {
	instance := getNSOpenGLPixelFormatClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NSOpenGLPixelFormatFromID(rv)
}

// Deprecated: Use [NewNSOpenGLPixelFormatWithCoder] instead.
//
//go:fix inline
func NewOpenGLPixelFormatWithCoder(coder foundation.INSCoder) NSOpenGLPixelFormat {
	return NewNSOpenGLPixelFormatWithCoder(coder)
}

// Returns an OpenGL pixel format object initialized with specified pixel
// format attribute data.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelFormat/initWithData:
func NewNSOpenGLPixelFormatWithData(attribs foundation.NSData) NSOpenGLPixelFormat {
	instance := getNSOpenGLPixelFormatClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithData:"), attribs)
	return NSOpenGLPixelFormatFromID(rv)
}

// Deprecated: Use [NewNSOpenGLPixelFormatWithData] instead.
//
//go:fix inline
func NewOpenGLPixelFormatWithData(attribs foundation.NSData) NSOpenGLPixelFormat {
	return NewNSOpenGLPixelFormatWithData(attribs)
}

func (o NSOpenGLPixelFormat) EncodeWithCoder(coder foundation.INSCoder) {
	objc.Send[struct{}](o.ID, objc.Sel("encodeWithCoder:"), coder)
}

// The low-level, platform-specific Core OpenGL (CGL) pixel format object
// represented by the receiver.
//
// # Return Value
//
// A pointer to the underlying [CGLPixelFormatObj] object.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelFormat/cglPixelFormatObj
func (o NSOpenGLPixelFormat) CGLPixelFormatObj() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](o.ID, objc.Sel("CGLPixelFormatObj"))
	return rv
}

// The number of virtual screens associated with the OpenGL pixel format.
//
// # Return Value
//
// The number of virtual screens.
//
// # Discussion
//
// When the attributes are set, OpenGL searches for drivers matching the
// requested attributes. Each matching driver drives a set of displays. For
// example, a graphics card in a portable computer might drive the internal
// screen and an external display. This portable computer would have one
// virtual screen. A desktop computer might have two different graphics cards,
// each driving one or more displays. The pairing of an OpenGL driver with its
// set of associated displays corresponds to one virtual screen. In the above
// examples, the portable computer would have one virtual screen, while the
// desktop computer would have two. Another desktop computer with a video card
// driving two displays at once would have one virtual screen.
//
// For more information on virtual screens, consult [OpenGL Programming Guide
// for Mac].
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLPixelFormat/numberOfVirtualScreens
//
// [OpenGL Programming Guide for Mac]: https://developer.apple.com/library/archive/documentation/GraphicsImaging/Conceptual/OpenGL-MacProgGuide/opengl_intro/opengl_intro.html#//apple_ref/doc/uid/TP40001987
func (o NSOpenGLPixelFormat) NumberOfVirtualScreens() int32 {
	rv := objc.Send[int32](o.ID, objc.Sel("numberOfVirtualScreens"))
	return rv
}
