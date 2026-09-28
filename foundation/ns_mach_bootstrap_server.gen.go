// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [NSMachBootstrapServer] class.
var (
	_NSMachBootstrapServerClass     NSMachBootstrapServerClass
	_NSMachBootstrapServerClassOnce sync.Once
)

func getNSMachBootstrapServerClass() NSMachBootstrapServerClass {
	_NSMachBootstrapServerClassOnce.Do(func() {
		_NSMachBootstrapServerClass = NSMachBootstrapServerClass{class: objc.GetClass("NSMachBootstrapServer")}
	})
	return _NSMachBootstrapServerClass
}

// GetNSMachBootstrapServerClass returns the class object for NSMachBootstrapServer.
func GetNSMachBootstrapServerClass() NSMachBootstrapServerClass {
	return getNSMachBootstrapServerClass()
}

type NSMachBootstrapServerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSMachBootstrapServerClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSMachBootstrapServerClass) Alloc() NSMachBootstrapServer {
	rv := objc.Send[NSMachBootstrapServer](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A port name server that takes and returns Mach port objects.
//
// # Overview
//
// Port removal functionality is not supported in [NSMachBootstrapServer]; if
// you want to cancel a service, you have to destroy the port (invalidate the
// [NSMachPort] given to [registerPort:name:]).
//
// See: https://developer.apple.com/documentation/Foundation/NSMachBootstrapServer
//
// [registerPort:name:]: https://developer.apple.com/documentation/Foundation/NSMachBootstrapServer/registerPort:name:
type NSMachBootstrapServer struct {
	NSPortNameServer
}

// NSMachBootstrapServerFromID constructs a [NSMachBootstrapServer] from an objc.ID.
//
// A port name server that takes and returns Mach port objects.
func NSMachBootstrapServerFromID(id objc.ID) NSMachBootstrapServer {
	return NSMachBootstrapServer{NSPortNameServer: NSPortNameServerFromID(id)}
}

// Ensure NSMachBootstrapServer implements INSMachBootstrapServer.
var _ INSMachBootstrapServer = NSMachBootstrapServer{}

// An interface definition for the [NSMachBootstrapServer] class.
//
// See: https://developer.apple.com/documentation/Foundation/NSMachBootstrapServer
type INSMachBootstrapServer interface {
	INSPortNameServer
}

// Init initializes the instance.
func (m NSMachBootstrapServer) Init() NSMachBootstrapServer {
	rv := objc.Send[NSMachBootstrapServer](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m NSMachBootstrapServer) Autorelease() NSMachBootstrapServer {
	rv := objc.Send[NSMachBootstrapServer](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSMachBootstrapServer creates a new NSMachBootstrapServer instance.
func NewNSMachBootstrapServer() NSMachBootstrapServer {
	class := getNSMachBootstrapServerClass()
	rv := objc.Send[NSMachBootstrapServer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSMachBootstrapServer] instead.
//
//go:fix inline
func NewMachBootstrapServer() NSMachBootstrapServer {
	return NewNSMachBootstrapServer()
}
