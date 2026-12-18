// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [NSMessagePortNameServer] class.
var (
	_NSMessagePortNameServerClass     NSMessagePortNameServerClass
	_NSMessagePortNameServerClassOnce sync.Once
)

func getNSMessagePortNameServerClass() NSMessagePortNameServerClass {
	_NSMessagePortNameServerClassOnce.Do(func() {
		_NSMessagePortNameServerClass = NSMessagePortNameServerClass{class: objc.GetClass("NSMessagePortNameServer")}
	})
	return _NSMessagePortNameServerClass
}

// GetNSMessagePortNameServerClass returns the class object for NSMessagePortNameServer.
func GetNSMessagePortNameServerClass() NSMessagePortNameServerClass {
	return getNSMessagePortNameServerClass()
}

type NSMessagePortNameServerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSMessagePortNameServerClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSMessagePortNameServerClass) Alloc() NSMessagePortNameServer {
	rv := objc.Send[NSMessagePortNameServer](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A server takes and returns message ports.
//
// # Overview
//
// This port name server takes and returns instances of [NSMessagePort]. Port
// removal functionality is not supported in [NSMessagePortNameServer]; if you
// want to cancel a service, you have to destroy the port (invalidate the
// [NSMessagePort] object given to [registerPort:name:]).
//
// See: https://developer.apple.com/documentation/Foundation/NSMessagePortNameServer
//
// [registerPort:name:]: https://developer.apple.com/documentation/Foundation/NSPortNameServer/registerPort:name:
type NSMessagePortNameServer struct {
	NSPortNameServer
}

// NSMessagePortNameServerFromID constructs a [NSMessagePortNameServer] from an objc.ID.
//
// A server takes and returns message ports.
func NSMessagePortNameServerFromID(id objc.ID) NSMessagePortNameServer {
	return NSMessagePortNameServer{NSPortNameServer: NSPortNameServerFromID(id)}
}

// Ensure NSMessagePortNameServer implements INSMessagePortNameServer.
var _ INSMessagePortNameServer = NSMessagePortNameServer{}

// An interface definition for the [NSMessagePortNameServer] class.
//
// See: https://developer.apple.com/documentation/Foundation/NSMessagePortNameServer
type INSMessagePortNameServer interface {
	INSPortNameServer
}

// Init initializes the instance.
func (m NSMessagePortNameServer) Init() NSMessagePortNameServer {
	rv := objc.Send[NSMessagePortNameServer](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m NSMessagePortNameServer) Autorelease() NSMessagePortNameServer {
	rv := objc.Send[NSMessagePortNameServer](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSMessagePortNameServer creates a new NSMessagePortNameServer instance.
func NewNSMessagePortNameServer() NSMessagePortNameServer {
	class := getNSMessagePortNameServerClass()
	rv := objc.Send[NSMessagePortNameServer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSMessagePortNameServer] instead.
//
//go:fix inline
func NewMessagePortNameServer() NSMessagePortNameServer {
	return NewNSMessagePortNameServer()
}
