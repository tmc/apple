// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [NSPortCoder] class.
var (
	_NSPortCoderClass     NSPortCoderClass
	_NSPortCoderClassOnce sync.Once
)

func getNSPortCoderClass() NSPortCoderClass {
	_NSPortCoderClassOnce.Do(func() {
		_NSPortCoderClass = NSPortCoderClass{class: objc.GetClass("NSPortCoder")}
	})
	return _NSPortCoderClass
}

// GetNSPortCoderClass returns the class object for NSPortCoder.
func GetNSPortCoderClass() NSPortCoderClass {
	return getNSPortCoderClass()
}

type NSPortCoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSPortCoderClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSPortCoderClass) Alloc() NSPortCoder {
	rv := objc.Send[NSPortCoder](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A coder used to transmit object proxies (and sometimes objects themselves)
// between connections.
//
// # Overview
//
// [NSPortCoder] is a concrete subclass of [NSCoder] used in the distributed
// objects system to transmit object proxies (and sometimes objects
// themselves) between [NSConnection] objects. An [NSPortCoder] instance is
// always created and used by an [NSConnection] object; you should never need
// to explicitly create or use one directly yourself.
//
// See: https://developer.apple.com/documentation/Foundation/NSPortCoder
type NSPortCoder struct {
	NSCoder
}

// NSPortCoderFromID constructs a [NSPortCoder] from an objc.ID.
//
// A coder used to transmit object proxies (and sometimes objects themselves)
// between connections.
func NSPortCoderFromID(id objc.ID) NSPortCoder {
	return NSPortCoder{NSCoder: NSCoderFromID(id)}
}

// Ensure NSPortCoder implements INSPortCoder.
var _ INSPortCoder = NSPortCoder{}

// An interface definition for the [NSPortCoder] class.
//
// See: https://developer.apple.com/documentation/Foundation/NSPortCoder
type INSPortCoder interface {
	INSCoder
}

// Init initializes the instance.
func (p NSPortCoder) Init() NSPortCoder {
	rv := objc.Send[NSPortCoder](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p NSPortCoder) Autorelease() NSPortCoder {
	rv := objc.Send[NSPortCoder](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSPortCoder creates a new NSPortCoder instance.
func NewNSPortCoder() NSPortCoder {
	class := getNSPortCoderClass()
	rv := objc.Send[NSPortCoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSPortCoder] instead.
//
//go:fix inline
func NewPortCoder() NSPortCoder {
	return NewNSPortCoder()
}

// Initializes and returns an [NSPortCoder] object.
//
// rcvPort: The receive port.
//
// sndPort: The send port.
//
// comps: An array containing an encoded distributed objects message.
//
// # Discussion
//
// Initializes a newly allocated [NSPortCoder] object connected to the
// communication ports `rcvPort` and `sndPort`, with an encoded distributed
// objects message stored in `comps`.
//
// See: https://developer.apple.com/documentation/Foundation/NSPortCoder/initWithReceivePort:sendPort:components:
func NewNSPortCoderWithReceivePortSendPortComponents(rcvPort INSPort, sndPort INSPort, comps INSArray) NSPortCoder {
	instance := getNSPortCoderClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithReceivePort:sendPort:components:"), rcvPort, sndPort, comps)
	return NSPortCoderFromID(rv)
}

// Deprecated: Use [NewNSPortCoderWithReceivePortSendPortComponents] instead.
//
//go:fix inline
func NewPortCoderWithReceivePortSendPortComponents(rcvPort INSPort, sndPort INSPort, comps INSArray) NSPortCoder {
	return NewNSPortCoderWithReceivePortSendPortComponents(rcvPort, sndPort, comps)
}
