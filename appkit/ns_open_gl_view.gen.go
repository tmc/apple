// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [NSOpenGLView] class.
var (
	_NSOpenGLViewClass     NSOpenGLViewClass
	_NSOpenGLViewClassOnce sync.Once
)

func getNSOpenGLViewClass() NSOpenGLViewClass {
	_NSOpenGLViewClassOnce.Do(func() {
		_NSOpenGLViewClass = NSOpenGLViewClass{class: objc.GetClass("NSOpenGLView")}
	})
	return _NSOpenGLViewClass
}

// GetNSOpenGLViewClass returns the class object for NSOpenGLView.
func GetNSOpenGLViewClass() NSOpenGLViewClass {
	return getNSOpenGLViewClass()
}

type NSOpenGLViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSOpenGLViewClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSOpenGLViewClass) Alloc() NSOpenGLView {
	rv := objc.Send[NSOpenGLView](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A view that displays OpenGL content in a view.
//
// # Overview
//
// An [NSOpenGLView] object maintains an [NSOpenGLPixelFormat] and
// [NSOpenGLContext] object into which OpenGL calls can be rendered. The view
// provides methods for accessing and managing the [NSOpenGLPixelFormat] and
// [NSOpenGLContext] objects, as well as notifications of visible region
// changes.
//
// An [NSOpenGLView] object cannot have subviews. You can, however, divide a
// single [NSOpenGLView] into multiple rendering areas using the `glViewport`
// function.
//
// When creating an [NSOpenGLView] object in Interface Builder, you use the
// inspector window to specify the pixel format attributes you want for the
// view. Only those attributes listed in the Interface Builder inspector are
// set when the view is instantiated.
//
// # Managing the NSOpenGLPixelFormat
//
//   - [NSOpenGLView.PixelFormat]: The [NSOpenGLPixelFormat](<https://developer.apple.com/documentation/AppKit/NSOpenGLPixelFormat>) object associated with the receiver.
//   - [NSOpenGLView.SetPixelFormat]
//
// # Managing the NSOpenGLContext
//
//   - [NSOpenGLView.OpenGLContext]: The [NSOpenGLContext](<https://developer.apple.com/documentation/AppKit/NSOpenGLContext>) object associated with the receiver.
//   - [NSOpenGLView.SetOpenGLContext]
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLView
type NSOpenGLView struct {
	NSView
}

// NSOpenGLViewFromID constructs a [NSOpenGLView] from an objc.ID.
//
// A view that displays OpenGL content in a view.
func NSOpenGLViewFromID(id objc.ID) NSOpenGLView {
	return NSOpenGLView{NSView: NSViewFromID(id)}
}

// NOTE: NSOpenGLView adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSOpenGLView] class.
//
// # Managing the NSOpenGLPixelFormat
//
//   - [INSOpenGLView.PixelFormat]: The [NSOpenGLPixelFormat](<https://developer.apple.com/documentation/AppKit/NSOpenGLPixelFormat>) object associated with the receiver.
//   - [INSOpenGLView.SetPixelFormat]
//
// # Managing the NSOpenGLContext
//
//   - [INSOpenGLView.OpenGLContext]: The [NSOpenGLContext](<https://developer.apple.com/documentation/AppKit/NSOpenGLContext>) object associated with the receiver.
//   - [INSOpenGLView.SetOpenGLContext]
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLView
type INSOpenGLView interface {
	INSView

	// Topic: Managing the NSOpenGLPixelFormat

	// The [NSOpenGLPixelFormat](<https://developer.apple.com/documentation/AppKit/NSOpenGLPixelFormat>) object associated with the receiver.
	PixelFormat() INSOpenGLPixelFormat
	SetPixelFormat(value INSOpenGLPixelFormat)

	// Topic: Managing the NSOpenGLContext

	// The [NSOpenGLContext](<https://developer.apple.com/documentation/AppKit/NSOpenGLContext>) object associated with the receiver.
	OpenGLContext() INSOpenGLContext
	SetOpenGLContext(value INSOpenGLContext)
}

// Init initializes the instance.
func (o NSOpenGLView) Init() NSOpenGLView {
	rv := objc.Send[NSOpenGLView](o.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (o NSOpenGLView) Autorelease() NSOpenGLView {
	rv := objc.Send[NSOpenGLView](o.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSOpenGLView creates a new NSOpenGLView instance.
func NewNSOpenGLView() NSOpenGLView {
	class := getNSOpenGLViewClass()
	rv := objc.Send[NSOpenGLView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSOpenGLView] instead.
//
//go:fix inline
func NewOpenGLView() NSOpenGLView {
	return NewNSOpenGLView()
}

// Initializes a view using from data in the specified coder object.
//
// coder: The coder object that contains the view’s configuration details.
//
// # Return Value
//
// An initialized view or `nil` if AppKit couldn’t create the object.
//
// See: https://developer.apple.com/documentation/AppKit/NSView/init(coder:)
func NewNSOpenGLViewWithCoder(coder foundation.INSCoder) NSOpenGLView {
	instance := getNSOpenGLViewClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NSOpenGLViewFromID(rv)
}

// Deprecated: Use [NewNSOpenGLViewWithCoder] instead.
//
//go:fix inline
func NewOpenGLViewWithCoder(coder foundation.INSCoder) NSOpenGLView {
	return NewNSOpenGLViewWithCoder(coder)
}

// Initializes and returns a newly allocated [NSView] object with a specified
// frame rectangle.
//
// frameRect: The frame rectangle for the created view object.
//
// # Return Value
//
// An initialized view or `nil` if AppKit couldn’t create the object.
//
// # Discussion
//
// Insert the view into your window’s view hieararchy before you can do
// anything with it. This method is the designated initializer for the
// [NSView] class.
//
// See: https://developer.apple.com/documentation/AppKit/NSView/init(frame:)
func NewNSOpenGLViewWithFrame(frameRect corefoundation.CGRect) NSOpenGLView {
	instance := getNSOpenGLViewClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frameRect)
	return NSOpenGLViewFromID(rv)
}

// Deprecated: Use [NewNSOpenGLViewWithFrame] instead.
//
//go:fix inline
func NewOpenGLViewWithFrame(frameRect corefoundation.CGRect) NSOpenGLView {
	return NewNSOpenGLViewWithFrame(frameRect)
}

// Returns an [NSOpenGLView] object initialized with the specified frame
// rectangle and pixel format.
//
// frameRect: The frame rectangle for the view, specified in the coordinate system of its
// parent view.
//
// format: The pixel format to use when creating the view’s [NSOpenGLContext]
// object.
//
// # Return Value
//
// An initialized [NSOpenGLView] object, or `nil` if the object could not be
// initialized.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLView/init(frame:pixelFormat:)
func NewNSOpenGLViewWithFramePixelFormat(frameRect corefoundation.CGRect, format INSOpenGLPixelFormat) NSOpenGLView {
	instance := getNSOpenGLViewClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFrame:pixelFormat:"), frameRect, format)
	return NSOpenGLViewFromID(rv)
}

// Deprecated: Use [NewNSOpenGLViewWithFramePixelFormat] instead.
//
//go:fix inline
func NewOpenGLViewWithFramePixelFormat(frameRect corefoundation.CGRect, format INSOpenGLPixelFormat) NSOpenGLView {
	return NewNSOpenGLViewWithFramePixelFormat(frameRect, format)
}

// The [NSOpenGLPixelFormat] object associated with the receiver.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLView/pixelFormat
func (o NSOpenGLView) PixelFormat() INSOpenGLPixelFormat {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("pixelFormat"))
	return NSOpenGLPixelFormatFromID(objc.ID(rv))
}
func (o NSOpenGLView) SetPixelFormat(value INSOpenGLPixelFormat) {
	objc.Send[struct{}](o.ID, objc.Sel("setPixelFormat:"), value)
}

// The [NSOpenGLContext] object associated with the receiver.
//
// # Discussion
//
// If the receiver has no associated context object, a new [NSOpenGLContext]
// object is created. The new object is initialized with the receiver’s
// pixel format information.
//
// See: https://developer.apple.com/documentation/AppKit/NSOpenGLView/openGLContext
func (o NSOpenGLView) OpenGLContext() INSOpenGLContext {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("openGLContext"))
	return NSOpenGLContextFromID(objc.ID(rv))
}
func (o NSOpenGLView) SetOpenGLContext(value INSOpenGLContext) {
	objc.Send[struct{}](o.ID, objc.Sel("setOpenGLContext:"), value)
}
