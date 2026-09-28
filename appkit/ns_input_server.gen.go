// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSInputServer] class.
var (
	_NSInputServerClass     NSInputServerClass
	_NSInputServerClassOnce sync.Once
)

func getNSInputServerClass() NSInputServerClass {
	_NSInputServerClassOnce.Do(func() {
		_NSInputServerClass = NSInputServerClass{class: objc.GetClass("NSInputServer")}
	})
	return _NSInputServerClass
}

// GetNSInputServerClass returns the class object for NSInputServer.
func GetNSInputServerClass() NSInputServerClass {
	return getNSInputServerClass()
}

type NSInputServerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSInputServerClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSInputServerClass) Alloc() NSInputServer {
	rv := objc.Send[NSInputServer](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServer
type NSInputServer struct {
	objectivec.Object
}

// NSInputServerFromID constructs a [NSInputServer] from an objc.ID.
func NSInputServerFromID(id objc.ID) NSInputServer {
	return NSInputServer{objectivec.Object{ID: id}}
}

// NOTE: NSInputServer adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSInputServer] class.
//
// See: https://developer.apple.com/documentation/AppKit/NSInputServer
type INSInputServer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (i NSInputServer) Init() NSInputServer {
	rv := objc.Send[NSInputServer](i.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (i NSInputServer) Autorelease() NSInputServer {
	rv := objc.Send[NSInputServer](i.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSInputServer creates a new NSInputServer instance.
func NewNSInputServer() NSInputServer {
	class := getNSInputServerClass()
	rv := objc.Send[NSInputServer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSInputServer] instead.
//
//go:fix inline
func NewInputServer() NSInputServer {
	return NewNSInputServer()
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServer/initWithDelegate:name:
func NewNSInputServerWithDelegateName(delegate objectivec.IObject, name string) NSInputServer {
	instance := getNSInputServerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDelegate:name:"), delegate, objc.String(name))
	return NSInputServerFromID(rv)
}

// Deprecated: Use [NewNSInputServerWithDelegateName] instead.
//
//go:fix inline
func NewInputServerWithDelegateName(delegate objectivec.IObject, name string) NSInputServer {
	return NewNSInputServerWithDelegateName(delegate, name)
}

// Protocol methods for NSInputServerMouseTracker

// Protocol methods for NSInputServiceProvider
