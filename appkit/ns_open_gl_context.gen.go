// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSOpenGLContext] class.
var (
	_NSOpenGLContextClass     NSOpenGLContextClass
	_NSOpenGLContextClassOnce sync.Once
)

func getNSOpenGLContextClass() NSOpenGLContextClass {
	_NSOpenGLContextClassOnce.Do(func() {
		_NSOpenGLContextClass = NSOpenGLContextClass{class: objc.GetClass("NSOpenGLContext")}
	})
	return _NSOpenGLContextClass
}

// GetNSOpenGLContextClass returns the class object for NSOpenGLContext.
func GetNSOpenGLContextClass() NSOpenGLContextClass {
	return getNSOpenGLContextClass()
}

type NSOpenGLContextClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSOpenGLContextClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSOpenGLContextClass) Alloc() NSOpenGLContext {
	rv := objc.Send[NSOpenGLContext](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// An object that represents an OpenGL graphics context, into which all OpenGL
// calls are rendered.
//
// # Overview
//
// An OpenGL context is created using an [NSOpenGLPixelFormat]object that
// specifies the context’s buffer types and other attributes. A context can
// be full-screen, offscreen, or associated with an [NSView] object. A context
// draws into its drawable object, which is the frame buffer that is the
// target of OpenGL drawing operations.
//
// Every [NSOpenGLContext] object wraps a low-level, platform-specific Core
// OpenGL (CGL) context. Your application can retrieve the CGL context by
// calling the [NSOpenGLContext.CGLContextObj] method. For more information on
// the underling CGL context, see [CGL].
//
// # Managing the Drawable Object
//
//   - [NSOpenGLContext.View]: Returns the OpenGL context’s view.
//   - [NSOpenGLContext.SetView]
//
// # Working with Virtual Screens
//
//   - [NSOpenGLContext.CurrentVirtualScreen]: Returns the current virtual screen for the OpenGL context.
//   - [NSOpenGLContext.SetCurrentVirtualScreen]
//
// # Getting the CGL Context Object
//
//   - [NSOpenGLContext.CGLContextObj]: Returns the low-level, platform-specific Core OpenGL (CGL) context object represented by the receiver.
//
// # Getting the Pixel Format
//
//   - [NSOpenGLContext.PixelFormat]: The pixel format of the OpenGL context.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLContext
type NSOpenGLContext struct {
	objectivec.Object
}

// NSOpenGLContextFromID constructs a [NSOpenGLContext] from an objc.ID.
//
// An object that represents an OpenGL graphics context, into which all OpenGL
// calls are rendered.
func NSOpenGLContextFromID(id objc.ID) NSOpenGLContext {
	return NSOpenGLContext{objectivec.Object{ID: id}}
}

// NOTE: NSOpenGLContext adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSOpenGLContext] class.
//
// # Managing the Drawable Object
//
//   - [INSOpenGLContext.View]: Returns the OpenGL context’s view.
//   - [INSOpenGLContext.SetView]
//
// # Working with Virtual Screens
//
//   - [INSOpenGLContext.CurrentVirtualScreen]: Returns the current virtual screen for the OpenGL context.
//   - [INSOpenGLContext.SetCurrentVirtualScreen]
//
// # Getting the CGL Context Object
//
//   - [INSOpenGLContext.CGLContextObj]: Returns the low-level, platform-specific Core OpenGL (CGL) context object represented by the receiver.
//
// # Getting the Pixel Format
//
//   - [INSOpenGLContext.PixelFormat]: The pixel format of the OpenGL context.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLContext
type INSOpenGLContext interface {
	objectivec.IObject

	// Topic: Managing the Drawable Object

	// Returns the OpenGL context’s view.
	View() INSView
	SetView(value INSView)

	// Topic: Working with Virtual Screens

	// Returns the current virtual screen for the OpenGL context.
	CurrentVirtualScreen() int32
	SetCurrentVirtualScreen(value int32)

	// Topic: Getting the CGL Context Object

	// Returns the low-level, platform-specific Core OpenGL (CGL) context object represented by the receiver.
	CGLContextObj() unsafe.Pointer

	// Topic: Getting the Pixel Format

	// The pixel format of the OpenGL context.
	PixelFormat() INSOpenGLPixelFormat
}

// Init initializes the instance.
func (o NSOpenGLContext) Init() NSOpenGLContext {
	rv := objc.Send[NSOpenGLContext](o.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (o NSOpenGLContext) Autorelease() NSOpenGLContext {
	rv := objc.Send[NSOpenGLContext](o.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSOpenGLContext creates a new NSOpenGLContext instance.
func NewNSOpenGLContext() NSOpenGLContext {
	class := getNSOpenGLContextClass()
	rv := objc.Send[NSOpenGLContext](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSOpenGLContext] instead.
//
//go:fix inline
func NewOpenGLContext() NSOpenGLContext {
	return NewNSOpenGLContext()
}

// Initializes and returns an OpenGL context object using an existing CGL
// context.
//
// context: The CGL context to wrap inside the [NSOpenGLContext] object.
//
// # Return Value
//
// An initialized context.
//
// # Discussion
//
// If your application already has a CGL context, you can wrap a
// [NSOpenGLContext] object around it using this method. This method retains
// the CGL context by calling `CGLRetainContext(_:)`.
//
// Only one [NSOpenGLContext] object can wrap a specific context.
//
// Your application should not call `CGLDestroyContext(_:)` to dispose of the
// CGL context. Instead, your application should call `CGLReleaseContext(_:)`
// to decrement its reference count.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLContext/init(cglContextObj:)
func NewNSOpenGLContextWithCGLContextObj(context unsafe.Pointer) NSOpenGLContext {
	instance := getNSOpenGLContextClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCGLContextObj:"), context)
	return NSOpenGLContextFromID(rv)
}

// Deprecated: Use [NewNSOpenGLContextWithCGLContextObj] instead.
//
//go:fix inline
func NewOpenGLContextWithCGLContextObj(context unsafe.Pointer) NSOpenGLContext {
	return NewNSOpenGLContextWithCGLContextObj(context)
}

// Returns an OpenGL context object initialized with the specified pixel
// format information.
//
// format: The pixel format to request for the OpenGL graphics context.
//
// share: Another OpenGL graphics context whose texture namespace and display lists
// you want to share with the receiver. If you do not want to share those
// features with another graphics context, you may pass `nil` for this
// parameter.
//
// # Return Value
//
// An [NSOpenGLContext] object initialized with the specified parameters, or
// `nil` if the object could not be created.
//
// # Discussion
//
// If the parameters contain invalid information, this method returns `nil`.
// This may happen if one of the following situations occurs:
//
// - The `format` parameter is `nil` or contains an invalid pixel format. -
// The `share` parameter is not `nil` and contains an invalid context. - The
// `share` parameter contains a context with a pixel format that is
// incompatible with the one in `format`.
//
// Pixel formats are incompatible if they use different renderers; this can
// happen if, for example, one format required an accumulation buffer that
// could only be provided by the software renderer, and the other format did
// not.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLContext/init(format:share:)
func NewNSOpenGLContextWithFormatShareContext(format INSOpenGLPixelFormat, share INSOpenGLContext) NSOpenGLContext {
	instance := getNSOpenGLContextClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFormat:shareContext:"), format, share)
	return NSOpenGLContextFromID(rv)
}

// Deprecated: Use [NewNSOpenGLContextWithFormatShareContext] instead.
//
//go:fix inline
func NewOpenGLContextWithFormatShareContext(format INSOpenGLPixelFormat, share INSOpenGLContext) NSOpenGLContext {
	return NewNSOpenGLContextWithFormatShareContext(format, share)
}

// Returns the OpenGL context’s view.
//
// # Return Value
//
// The view, or `nil` if the receiver has no drawable object, is in
// full-screen mode, or is in offscreen mode.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLContext/view
func (o NSOpenGLContext) View() INSView {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("view"))
	return NSViewFromID(objc.ID(rv))
}
func (o NSOpenGLContext) SetView(value INSView) {
	objc.Send[struct{}](o.ID, objc.Sel("setView:"), value)
}

// Returns the current virtual screen for the OpenGL context.
//
// # Return Value
//
// The virtual screen number, which is a value between 0 and the number of
// virtual screens minus one.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLContext/currentVirtualScreen
func (o NSOpenGLContext) CurrentVirtualScreen() int32 {
	rv := objc.Send[int32](o.ID, objc.Sel("currentVirtualScreen"))
	return rv
}
func (o NSOpenGLContext) SetCurrentVirtualScreen(value int32) {
	objc.Send[struct{}](o.ID, objc.Sel("setCurrentVirtualScreen:"), value)
}

// Returns the low-level, platform-specific Core OpenGL (CGL) context object
// represented by the receiver.
//
// # Return Value
//
// A pointer to the CGLContextObj data type represented by the receiver.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLContext/cglContextObj
func (o NSOpenGLContext) CGLContextObj() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](o.ID, objc.Sel("CGLContextObj"))
	return rv
}

// The pixel format of the OpenGL context.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLContext/pixelFormat
func (o NSOpenGLContext) PixelFormat() INSOpenGLPixelFormat {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("pixelFormat"))
	return NSOpenGLPixelFormatFromID(objc.ID(rv))
}

// Returns the current OpenGL graphics context.
//
// # Return Value
//
// The current OpenGL graphics context, or `nil` if no such object has been
// set.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLContext/current
func (_NSOpenGLContextClass NSOpenGLContextClass) CurrentContext() NSOpenGLContext {
	rv := objc.Send[objc.ID](objc.ID(_NSOpenGLContextClass.class), objc.Sel("currentContext"))
	return NSOpenGLContextFromID(objc.ID(rv))
}

// IsNSOpenGLContext marks NSOpenGLContext and its subclasses for cross-framework inputs.
func (NSOpenGLContext) IsNSOpenGLContext() {}
