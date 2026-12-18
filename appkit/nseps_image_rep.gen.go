// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [NSEPSImageRep] class.
var (
	_NSEPSImageRepClass     NSEPSImageRepClass
	_NSEPSImageRepClassOnce sync.Once
)

func getNSEPSImageRepClass() NSEPSImageRepClass {
	_NSEPSImageRepClassOnce.Do(func() {
		_NSEPSImageRepClass = NSEPSImageRepClass{class: objc.GetClass("NSEPSImageRep")}
	})
	return _NSEPSImageRepClass
}

// GetNSEPSImageRepClass returns the class object for NSEPSImageRep.
func GetNSEPSImageRepClass() NSEPSImageRepClass {
	return getNSEPSImageRepClass()
}

type NSEPSImageRepClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSEPSImageRepClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSEPSImageRepClass) Alloc() NSEPSImageRep {
	rv := objc.Send[NSEPSImageRep](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// An object that can render an image from encapsulated PostScript (EPS) code.
//
// # Getting Data
//
//   - [NSEPSImageRep.BoundingBox]: The rectangle that bounds the image representation.
//   - [NSEPSImageRep.EPSRepresentation]: The EPS representation of the image representation.
//
// See: https://developer.apple.com/documentation/AppKit/NSEPSImageRep
type NSEPSImageRep struct {
	NSImageRep
}

// NSEPSImageRepFromID constructs a [NSEPSImageRep] from an objc.ID.
//
// An object that can render an image from encapsulated PostScript (EPS) code.
func NSEPSImageRepFromID(id objc.ID) NSEPSImageRep {
	return NSEPSImageRep{NSImageRep: NSImageRepFromID(id)}
}

// NOTE: NSEPSImageRep adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSEPSImageRep] class.
//
// # Getting Data
//
//   - [INSEPSImageRep.BoundingBox]: The rectangle that bounds the image representation.
//   - [INSEPSImageRep.EPSRepresentation]: The EPS representation of the image representation.
//
// See: https://developer.apple.com/documentation/AppKit/NSEPSImageRep
type INSEPSImageRep interface {
	INSImageRep

	// Topic: Getting Data

	// The rectangle that bounds the image representation.
	BoundingBox() corefoundation.CGRect
	// The EPS representation of the image representation.
	EPSRepresentation() foundation.NSData
}

// Init initializes the instance.
func (e NSEPSImageRep) Init() NSEPSImageRep {
	rv := objc.Send[NSEPSImageRep](e.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (e NSEPSImageRep) Autorelease() NSEPSImageRep {
	rv := objc.Send[NSEPSImageRep](e.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSEPSImageRep creates a new NSEPSImageRep instance.
func NewNSEPSImageRep() NSEPSImageRep {
	class := getNSEPSImageRepClass()
	rv := objc.Send[NSEPSImageRep](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSEPSImageRep] instead.
//
//go:fix inline
func NewEPSImageRep() NSEPSImageRep {
	return NewNSEPSImageRep()
}

// Creates and returns an image representation object from data in an
// unarchiver.
//
// See: https://developer.apple.com/documentation/AppKit/NSImageRep/init(coder:)
func NewNSEPSImageRepWithCoder(coder foundation.INSCoder) NSEPSImageRep {
	instance := getNSEPSImageRepClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NSEPSImageRepFromID(rv)
}

// Deprecated: Use [NewNSEPSImageRepWithCoder] instead.
//
//go:fix inline
func NewEPSImageRepWithCoder(coder foundation.INSCoder) NSEPSImageRep {
	return NewNSEPSImageRepWithCoder(coder)
}

// Returns a representation of an image initialized with the specified EPS
// data.
//
// epsData: The EPS data representing the desired image.
//
// # Return Value
//
// The initialized [NSEPSImageRep] object or `nil` if the object could not be
// initialized
//
// # Discussion
//
// The size of the receiver is set using the bounding box information
// specified in the EPS header comments.
//
// See: https://developer.apple.com/documentation/AppKit/NSEPSImageRep/init(data:)
func NewNSEPSImageRepWithData(epsData foundation.NSData) NSEPSImageRep {
	instance := getNSEPSImageRepClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithData:"), epsData)
	return NSEPSImageRepFromID(rv)
}

// Deprecated: Use [NewNSEPSImageRepWithData] instead.
//
//go:fix inline
func NewEPSImageRepWithData(epsData foundation.NSData) NSEPSImageRep {
	return NewNSEPSImageRepWithData(epsData)
}

// The rectangle that bounds the image representation.
//
// See: https://developer.apple.com/documentation/AppKit/NSEPSImageRep/boundingBox
func (e NSEPSImageRep) BoundingBox() corefoundation.CGRect {
	rv := objc.Send[corefoundation.CGRect](e.ID, objc.Sel("boundingBox"))
	return corefoundation.CGRect(rv)
}

// The EPS representation of the image representation.
//
// See: https://developer.apple.com/documentation/AppKit/NSEPSImageRep/epsRepresentation
func (e NSEPSImageRep) EPSRepresentation() foundation.NSData {
	rv := objc.Send[objc.ID](e.ID, objc.Sel("EPSRepresentation"))
	return foundation.NSDataFromID(objc.ID(rv))
}
