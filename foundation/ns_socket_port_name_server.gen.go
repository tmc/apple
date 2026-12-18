// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [NSSocketPortNameServer] class.
var (
	_NSSocketPortNameServerClass     NSSocketPortNameServerClass
	_NSSocketPortNameServerClassOnce sync.Once
)

func getNSSocketPortNameServerClass() NSSocketPortNameServerClass {
	_NSSocketPortNameServerClassOnce.Do(func() {
		_NSSocketPortNameServerClass = NSSocketPortNameServerClass{class: objc.GetClass("NSSocketPortNameServer")}
	})
	return _NSSocketPortNameServerClass
}

// GetNSSocketPortNameServerClass returns the class object for NSSocketPortNameServer.
func GetNSSocketPortNameServerClass() NSSocketPortNameServerClass {
	return getNSSocketPortNameServerClass()
}

type NSSocketPortNameServerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSSocketPortNameServerClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSSocketPortNameServerClass) Alloc() NSSocketPortNameServer {
	rv := objc.Send[NSSocketPortNameServer](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A port name server that takes and returns socket ports.
//
// # Overview
//
// Port removal functionality is supported by the [removePortForName:] method
// and should be used to remove invalid socket ports.
//
// Unlike the other port name servers, [NSSocketPortNameServer] can operate
// over a network. By registering your socket ports, you make them available
// to other computers on the local network without hard-coding the TCP port
// numbers. Clients just need to know the name of the port.
//
// [NSPortNameServer] is implemented using [NSNetService] and registers ports
// in the local network domain. The registered name of a port must be unique
// within the local domain, not just the local host. The name server only
// supports TCP/IP (either IPv4 or IPv6) sockets.
//
// # Configuring the Default Port Number
//
//   - [NSSocketPortNameServer.DefaultNameServerPortNumber]: Returns the port number used to contact the name server.
//   - [NSSocketPortNameServer.SetDefaultNameServerPortNumber]
//
// See: https://developer.apple.com/documentation/Foundation/NSSocketPortNameServer
//
// [removePortForName:]: https://developer.apple.com/documentation/Foundation/NSSocketPortNameServer/removePortForName:
type NSSocketPortNameServer struct {
	NSPortNameServer
}

// NSSocketPortNameServerFromID constructs a [NSSocketPortNameServer] from an objc.ID.
//
// A port name server that takes and returns socket ports.
func NSSocketPortNameServerFromID(id objc.ID) NSSocketPortNameServer {
	return NSSocketPortNameServer{NSPortNameServer: NSPortNameServerFromID(id)}
}

// Ensure NSSocketPortNameServer implements INSSocketPortNameServer.
var _ INSSocketPortNameServer = NSSocketPortNameServer{}

// An interface definition for the [NSSocketPortNameServer] class.
//
// # Configuring the Default Port Number
//
//   - [INSSocketPortNameServer.DefaultNameServerPortNumber]: Returns the port number used to contact the name server.
//   - [INSSocketPortNameServer.SetDefaultNameServerPortNumber]
//
// See: https://developer.apple.com/documentation/Foundation/NSSocketPortNameServer
type INSSocketPortNameServer interface {
	INSPortNameServer

	// Topic: Configuring the Default Port Number

	// Returns the port number used to contact the name server.
	DefaultNameServerPortNumber() uint16
	SetDefaultNameServerPortNumber(value uint16)
}

// Init initializes the instance.
func (s NSSocketPortNameServer) Init() NSSocketPortNameServer {
	rv := objc.Send[NSSocketPortNameServer](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s NSSocketPortNameServer) Autorelease() NSSocketPortNameServer {
	rv := objc.Send[NSSocketPortNameServer](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSSocketPortNameServer creates a new NSSocketPortNameServer instance.
func NewNSSocketPortNameServer() NSSocketPortNameServer {
	class := getNSSocketPortNameServerClass()
	rv := objc.Send[NSSocketPortNameServer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSSocketPortNameServer] instead.
//
//go:fix inline
func NewSocketPortNameServer() NSSocketPortNameServer {
	return NewNSSocketPortNameServer()
}

// Returns the port number used to contact the name server.
//
// # Return Value
//
// The port number used to contact the name server. This value is currently
// ignored.
//
// See: https://developer.apple.com/documentation/Foundation/NSSocketPortNameServer/defaultNameServerPortNumber
func (s NSSocketPortNameServer) DefaultNameServerPortNumber() uint16 {
	rv := objc.Send[uint16](s.ID, objc.Sel("defaultNameServerPortNumber"))
	return rv
}
func (s NSSocketPortNameServer) SetDefaultNameServerPortNumber(value uint16) {
	objc.Send[struct{}](s.ID, objc.Sel("setDefaultNameServerPortNumber:"), value)
}
