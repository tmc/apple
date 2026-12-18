// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [NSCachedImageRep] class.
var (
	_NSCachedImageRepClass     NSCachedImageRepClass
	_NSCachedImageRepClassOnce sync.Once
)

func getNSCachedImageRepClass() NSCachedImageRepClass {
	_NSCachedImageRepClassOnce.Do(func() {
		_NSCachedImageRepClass = NSCachedImageRepClass{class: objc.GetClass("NSCachedImageRep")}
	})
	return _NSCachedImageRepClass
}

// GetNSCachedImageRepClass returns the class object for NSCachedImageRep.
func GetNSCachedImageRepClass() NSCachedImageRepClass {
	return getNSCachedImageRepClass()
}

type NSCachedImageRepClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSCachedImageRepClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSCachedImageRepClass) Alloc() NSCachedImageRep {
	rv := objc.Send[NSCachedImageRep](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// An object that stores image data in a form that can be readily transferred
// to the screen.
//
// # Overview
//
// An [NSCachedImageRep] object differs from other image representation
// objects in that it simply stores the already rendered image, whereas other
// image representation objects generally have knowledge about how to render
// the image from source data.
//
// You typically do not use this class directly. Instead, [NSImage] and its
// other image representation objects create instances of [NSCachedImageRep]
// as needed to cache versions of the rendered image. This caching speeds up
// screen-based drawing for existing images during subsequent rendering
// operations. Cached image representations are also used to capture drawing
// commands for images created programmatically by locking focus on an image.
//
// See: https://developer.apple.com/documentation/AppKit/NSCachedImageRep
type NSCachedImageRep struct {
	NSImageRep
}

// NSCachedImageRepFromID constructs a [NSCachedImageRep] from an objc.ID.
//
// An object that stores image data in a form that can be readily transferred
// to the screen.
func NSCachedImageRepFromID(id objc.ID) NSCachedImageRep {
	return NSCachedImageRep{NSImageRep: NSImageRepFromID(id)}
}

// Ensure NSCachedImageRep implements INSCachedImageRep.
var _ INSCachedImageRep = NSCachedImageRep{}

// An interface definition for the [NSCachedImageRep] class.
//
// See: https://developer.apple.com/documentation/AppKit/NSCachedImageRep
type INSCachedImageRep interface {
	INSImageRep
}

// Init initializes the instance.
func (c NSCachedImageRep) Init() NSCachedImageRep {
	rv := objc.Send[NSCachedImageRep](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c NSCachedImageRep) Autorelease() NSCachedImageRep {
	rv := objc.Send[NSCachedImageRep](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSCachedImageRep creates a new NSCachedImageRep instance.
func NewNSCachedImageRep() NSCachedImageRep {
	class := getNSCachedImageRepClass()
	rv := objc.Send[NSCachedImageRep](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSCachedImageRep] instead.
//
//go:fix inline
func NewCachedImageRep() NSCachedImageRep {
	return NewNSCachedImageRep()
}

// Creates and returns an image representation object from data in an
// unarchiver.
//
// See: https://developer.apple.com/documentation/AppKit/NSImageRep/init(coder:)
func NewNSCachedImageRepWithCoder(coder foundation.INSCoder) NSCachedImageRep {
	instance := getNSCachedImageRepClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NSCachedImageRepFromID(rv)
}

// Deprecated: Use [NewNSCachedImageRepWithCoder] instead.
//
//go:fix inline
func NewCachedImageRepWithCoder(coder foundation.INSCoder) NSCachedImageRep {
	return NewNSCachedImageRepWithCoder(coder)
}

// Returns a cached image representation initialized with the specified image
// characteristics.
//
// size: The size of the image, measured in points.
//
// depth: The bit depth of the image. Specify 0 if you want the image to be the same
// depth as the deepest screen on the current system.
//
// flag: true if the receiver should use a separate offscreen window to store the
// image; otherwise, false if the receiver should use a shared window.
//
// alpha: true if the image includes transparency information; otherwise, false.
//
// # Return Value
//
// The initialized [NSCachedImageRep] object or `nil` if the object could not
// be initialized.
//
// See: https://developer.apple.com/documentation/AppKit/NSCachedImageRep/initWithSize:depth:separate:alpha:
func NewNSCachedImageRepWithSizeDepthSeparateAlpha(size corefoundation.CGSize, depth NSWindowDepth, flag bool, alpha bool) NSCachedImageRep {
	instance := getNSCachedImageRepClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithSize:depth:separate:alpha:"), size, depth, flag, alpha)
	return NSCachedImageRepFromID(rv)
}

// Deprecated: Use [NewNSCachedImageRepWithSizeDepthSeparateAlpha] instead.
//
//go:fix inline
func NewCachedImageRepWithSizeDepthSeparateAlpha(size corefoundation.CGSize, depth NSWindowDepth, flag bool, alpha bool) NSCachedImageRep {
	return NewNSCachedImageRepWithSizeDepthSeparateAlpha(size, depth, flag, alpha)
}

// Returns a cached image representation initialized for drawing in the
// specified window.
//
// win: The window (typically offscreen) in which the image is to be rendered. The
// window is retained by the receiver.
//
// rect: The position and size of the image in the specified window. This rectangle
// should be specified in the base coordinate system of the window.
//
// # Discussion
//
// You must draw the image yourself in the designated part of the window.
// There are no [NSCachedImageRep] methods for this purpose.
//
// See: https://developer.apple.com/documentation/AppKit/NSCachedImageRep/initWithWindow:rect:
func NewNSCachedImageRepWithWindowRect(win INSWindow, rect corefoundation.CGRect) NSCachedImageRep {
	instance := getNSCachedImageRepClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithWindow:rect:"), win, rect)
	return NSCachedImageRepFromID(rv)
}

// Deprecated: Use [NewNSCachedImageRepWithWindowRect] instead.
//
//go:fix inline
func NewCachedImageRepWithWindowRect(win INSWindow, rect corefoundation.CGRect) NSCachedImageRep {
	return NewNSCachedImageRepWithWindowRect(win, rect)
}
