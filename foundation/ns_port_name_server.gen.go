// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSPortNameServer] class.
var (
	_NSPortNameServerClass     NSPortNameServerClass
	_NSPortNameServerClassOnce sync.Once
)

func getNSPortNameServerClass() NSPortNameServerClass {
	_NSPortNameServerClassOnce.Do(func() {
		_NSPortNameServerClass = NSPortNameServerClass{class: objc.GetClass("NSPortNameServer")}
	})
	return _NSPortNameServerClass
}

// GetNSPortNameServerClass returns the class object for NSPortNameServer.
func GetNSPortNameServerClass() NSPortNameServerClass {
	return getNSPortNameServerClass()
}

type NSPortNameServerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSPortNameServerClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSPortNameServerClass) Alloc() NSPortNameServer {
	rv := objc.Send[NSPortNameServer](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// An object-oriented interface to the port registration service used by the
// distributed objects system.
//
// # Overview
//
// [NSConnection] objects use this interface to contact each other and to
// distribute objects over the network; you should rarely need to interact
// directly with an [NSPortNameServer].
//
// You get an [NSPortNameServer] object by using the
// [systemDefaultPortNameServer] class method—never allocate and initialize
// an instance directly. With the default server object you can register an
// [NSPort] object under a given name, making it available on the network, and
// also unregister it so that it can’t be looked up (although other
// applications that have already looked up the [NSPort] object can still use
// it until it becomes invalid). See the [NSPort] class specification for more
// information.
//
// See: https://developer.apple.com/documentation/Foundation/NSPortNameServer
//
// [systemDefaultPortNameServer]: https://developer.apple.com/documentation/Foundation/NSPortNameServer/systemDefaultPortNameServer
type NSPortNameServer struct {
	objectivec.Object
}

// NSPortNameServerFromID constructs a [NSPortNameServer] from an objc.ID.
//
// An object-oriented interface to the port registration service used by the
// distributed objects system.
func NSPortNameServerFromID(id objc.ID) NSPortNameServer {
	return NSPortNameServer{objectivec.Object{ID: id}}
}

// Ensure NSPortNameServer implements INSPortNameServer.
var _ INSPortNameServer = NSPortNameServer{}

// An interface definition for the [NSPortNameServer] class.
//
// See: https://developer.apple.com/documentation/Foundation/NSPortNameServer
type INSPortNameServer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (p NSPortNameServer) Init() NSPortNameServer {
	rv := objc.Send[NSPortNameServer](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p NSPortNameServer) Autorelease() NSPortNameServer {
	rv := objc.Send[NSPortNameServer](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSPortNameServer creates a new NSPortNameServer instance.
func NewNSPortNameServer() NSPortNameServer {
	class := getNSPortNameServerClass()
	rv := objc.Send[NSPortNameServer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSPortNameServer] instead.
//
//go:fix inline
func NewPortNameServer() NSPortNameServer {
	return NewNSPortNameServer()
}
