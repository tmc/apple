// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSMovie] class.
var (
	_NSMovieClass     NSMovieClass
	_NSMovieClassOnce sync.Once
)

func getNSMovieClass() NSMovieClass {
	_NSMovieClassOnce.Do(func() {
		_NSMovieClass = NSMovieClass{class: objc.GetClass("NSMovie")}
	})
	return _NSMovieClass
}

// GetNSMovieClass returns the class object for NSMovie.
func GetNSMovieClass() NSMovieClass {
	return getNSMovieClass()
}

type NSMovieClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSMovieClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSMovieClass) Alloc() NSMovie {
	rv := objc.Send[NSMovie](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// See: https://developer.apple.com/documentation/AppKit/NSMovie
type NSMovie struct {
	objectivec.Object
}

// NSMovieFromID constructs a [NSMovie] from an objc.ID.
func NSMovieFromID(id objc.ID) NSMovie {
	return NSMovie{objectivec.Object{ID: id}}
}

// NOTE: NSMovie adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSMovie] class.
//
// See: https://developer.apple.com/documentation/AppKit/NSMovie
type INSMovie interface {
	objectivec.IObject

	EncodeWithCoder(coder foundation.INSCoder)
}

// Init initializes the instance.
func (m NSMovie) Init() NSMovie {
	rv := objc.Send[NSMovie](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m NSMovie) Autorelease() NSMovie {
	rv := objc.Send[NSMovie](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSMovie creates a new NSMovie instance.
func NewNSMovie() NSMovie {
	class := getNSMovieClass()
	rv := objc.Send[NSMovie](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSMovie] instead.
//
//go:fix inline
func NewMovie() NSMovie {
	return NewNSMovie()
}

// See: https://developer.apple.com/documentation/AppKit/NSMovie/initWithCoder:
func NewNSMovieWithCoder(coder foundation.INSCoder) NSMovie {
	instance := getNSMovieClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NSMovieFromID(rv)
}

// Deprecated: Use [NewNSMovieWithCoder] instead.
//
//go:fix inline
func NewMovieWithCoder(coder foundation.INSCoder) NSMovie {
	return NewNSMovieWithCoder(coder)
}

// See: https://developer.apple.com/documentation/AppKit/NSMovie/initWithMovie:
func NewNSMovieWithMovie(movie *uintptr) NSMovie {
	instance := getNSMovieClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithMovie:"), movie)
	return NSMovieFromID(rv)
}

// Deprecated: Use [NewNSMovieWithMovie] instead.
//
//go:fix inline
func NewMovieWithMovie(movie *uintptr) NSMovie {
	return NewNSMovieWithMovie(movie)
}

func (m NSMovie) EncodeWithCoder(coder foundation.INSCoder) {
	objc.Send[struct{}](m.ID, objc.Sel("encodeWithCoder:"), coder)
}
