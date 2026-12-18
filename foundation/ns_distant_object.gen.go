// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSDistantObject] class.
var (
	_NSDistantObjectClass     NSDistantObjectClass
	_NSDistantObjectClassOnce sync.Once
)

func getNSDistantObjectClass() NSDistantObjectClass {
	_NSDistantObjectClassOnce.Do(func() {
		_NSDistantObjectClass = NSDistantObjectClass{class: objc.GetClass("NSDistantObject")}
	})
	return _NSDistantObjectClass
}

// GetNSDistantObjectClass returns the class object for NSDistantObject.
func GetNSDistantObjectClass() NSDistantObjectClass {
	return getNSDistantObjectClass()
}

type NSDistantObjectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSDistantObjectClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSDistantObjectClass) Alloc() NSDistantObject {
	rv := objc.Send[NSDistantObject](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A proxy for objects in other applications or threads.
//
// # Overview
//
// When a distant object receives a message, in most cases it forwards the
// message through its [NSConnection] object to the real object in another
// application, supplying the return value to the sender of the message if one
// is received, and propagating any exception back to the invoker of the
// method that raised it.
//
// [NSDistantObject] is a concrete subclass of [NSProxy], adding two useful
// instance methods of its own: [NSDistantObject.ConnectionForProxy] returns
// the [NSConnection] object that handles the receiver; [setProtocolForProxy:]
// establishes the set of methods the real object is known to respond to,
// saving the network traffic required to determine the argument and return
// types the first time a particular selector is forwarded to the remote
// proxy.
//
// There are two kinds of distant object: local proxies and remote proxies. A
// local proxy is created by an [NSConnection] object the first time an object
// is sent to another application. It is used by the connection for
// bookkeeping purposes and should be considered private. The local proxy is
// transmitted over the network using the [NSCoding] protocol to create the
// remote proxy, which is the object that the other application uses.
// [NSDistantObject] defines methods for an [NSConnection] object to create
// instances, but they’re intended only for subclasses to override—you
// should never invoke them directly. Use the
// [rootProxyForConnectionWithRegisteredName:host:] method of [NSConnection],
// which sets up all the required state for an object-proxy pair.
//
// # Getting a Proxy’s NSConnection
//
//   - [NSDistantObject.ConnectionForProxy]: Returns the connection used by the receiver.
//
// See: https://developer.apple.com/documentation/Foundation/NSDistantObject
//
// [rootProxyForConnectionWithRegisteredName:host:]: https://developer.apple.com/documentation/Foundation/NSConnection/rootProxyForConnectionWithRegisteredName:host:
// [setProtocolForProxy:]: https://developer.apple.com/documentation/Foundation/NSDistantObject/setProtocolForProxy:
type NSDistantObject struct {
	NSProxy
}

// NSDistantObjectFromID constructs a [NSDistantObject] from an objc.ID.
//
// A proxy for objects in other applications or threads.
func NSDistantObjectFromID(id objc.ID) NSDistantObject {
	return NSDistantObject{NSProxy: NSProxyFromID(id)}
}

// NOTE: NSDistantObject adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSDistantObject] class.
//
// # Getting a Proxy’s NSConnection
//
//   - [INSDistantObject.ConnectionForProxy]: Returns the connection used by the receiver.
//
// See: https://developer.apple.com/documentation/Foundation/NSDistantObject
type INSDistantObject interface {
	INSProxy

	// Topic: Getting a Proxy’s NSConnection

	// Returns the connection used by the receiver.
	ConnectionForProxy() INSConnection
}

// Init initializes the instance.
func (d NSDistantObject) Init() NSDistantObject {
	rv := objc.Send[NSDistantObject](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d NSDistantObject) Autorelease() NSDistantObject {
	rv := objc.Send[NSDistantObject](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSDistantObject creates a new NSDistantObject instance.
func NewNSDistantObject() NSDistantObject {
	class := getNSDistantObjectClass()
	rv := objc.Send[NSDistantObject](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSDistantObject] instead.
//
//go:fix inline
func NewDistantObject() NSDistantObject {
	return NewNSDistantObject()
}

// See: https://developer.apple.com/documentation/Foundation/NSDistantObject/initWithCoder:
func NewNSDistantObjectWithCoder(inCoder INSCoder) NSDistantObject {
	instance := getNSDistantObjectClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), inCoder)
	return NSDistantObjectFromID(rv)
}

// Deprecated: Use [NewNSDistantObjectWithCoder] instead.
//
//go:fix inline
func NewDistantObjectWithCoder(inCoder INSCoder) NSDistantObject {
	return NewNSDistantObjectWithCoder(inCoder)
}

// Initializes an [NSDistantObject] object as a local proxy for a given
// object.
//
// target: An object in the receiver’s address space.
//
// connection: The connection for the returned proxy.
//
// # Return Value
//
// An initialized [NSDistantObject] object that serves as a local proxy for
// `target`. If a proxy for `target` and `connection` already exists, the
// receiver is released and the existing proxy is retained and returned.
//
// # Discussion
//
// Other applications connect to the proxy using the [NSConnection]
// [connectionWithRegisteredName:host:] class method.
//
// Local proxies should be considered private to their [NSConnection] objects.
// Only an [NSConnection] object should use this method to create them, and
// your code shouldn’t retain or otherwise use local proxies.
//
// This is the designated initializer for local proxies. It returns an
// initialized object, which might be different than the original receiver
//
// See: https://developer.apple.com/documentation/Foundation/NSDistantObject/initWithLocal:connection:
//
// [connectionWithRegisteredName:host:]: https://developer.apple.com/documentation/Foundation/NSConnection/connectionWithRegisteredName:host:
func NewNSDistantObjectWithLocalConnection(target objectivec.IObject, connection INSConnection) NSDistantObject {
	instance := getNSDistantObjectClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithLocal:connection:"), target, connection)
	return NSDistantObjectFromID(rv)
}

// Deprecated: Use [NewNSDistantObjectWithLocalConnection] instead.
//
//go:fix inline
func NewDistantObjectWithLocalConnection(target objectivec.IObject, connection INSConnection) NSDistantObject {
	return NewNSDistantObjectWithLocalConnection(target, connection)
}

// Initializes a newly allocated NSDistantObject as a remote proxy for
// `target`, which is an id in another thread or another application’s
// address space.
//
// target: An object in another thread or another application’s address space.
//
// connection: The connection to set as the [NSConnection] object for the returned
// proxy—it should have been created using the
// [connectionWithRegisteredName:host:] class method.
//
// # Return Value
//
// An [NSDistantObject] object initialized as a remote proxy for `target`. If
// a proxy for `target` and `connection` already exists, the receiver is
// released and the existing proxy is retained and returned.
//
// # Discussion
//
// A remote proxy can’t be used until its connection’s peer has a local
// proxy representing `target` in the other application.
//
// This is the designated initializer for remote proxies. It returns an
// initialized object, which might be different than the original receiver.
//
// See: https://developer.apple.com/documentation/Foundation/NSDistantObject/initWithTarget:connection:
//
// [connectionWithRegisteredName:host:]: https://developer.apple.com/documentation/Foundation/NSConnection/connectionWithRegisteredName:host:
func NewNSDistantObjectWithTargetConnection(target objectivec.IObject, connection INSConnection) NSDistantObject {
	instance := getNSDistantObjectClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTarget:connection:"), target, connection)
	return NSDistantObjectFromID(rv)
}

// Deprecated: Use [NewNSDistantObjectWithTargetConnection] instead.
//
//go:fix inline
func NewDistantObjectWithTargetConnection(target objectivec.IObject, connection INSConnection) NSDistantObject {
	return NewNSDistantObjectWithTargetConnection(target, connection)
}

// Returns the connection used by the receiver.
//
// # Return Value
//
// The connection used by the receiver.
//
// See: https://developer.apple.com/documentation/Foundation/NSDistantObject/connectionForProxy
func (d NSDistantObject) ConnectionForProxy() INSConnection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("connectionForProxy"))
	return NSConnectionFromID(objc.ID(rv))
}

// Protocol methods for NSCoding
