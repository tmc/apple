// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSConnection] class.
var (
	_NSConnectionClass     NSConnectionClass
	_NSConnectionClassOnce sync.Once
)

func getNSConnectionClass() NSConnectionClass {
	_NSConnectionClassOnce.Do(func() {
		_NSConnectionClass = NSConnectionClass{class: objc.GetClass("NSConnection")}
	})
	return _NSConnectionClass
}

// GetNSConnectionClass returns the class object for NSConnection.
func GetNSConnectionClass() NSConnectionClass {
	return getNSConnectionClass()
}

type NSConnectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSConnectionClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSConnectionClass) Alloc() NSConnection {
	rv := objc.Send[NSConnection](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// An object that manages the communication between objects in different
// threads or between a thread and a process running on a local or remote
// system.
//
// # Overview
//
// Connection objects form the backbone of the distributed objects mechanism
// and normally operate in the background. You use the methods of
// [NSConnection] explicitly when vending an object to other applications,
// when accessing such a vended object through a proxy, and when altering
// default communication parameters. At other times, you simply interact with
// a vended object or its proxy.
//
// A single connection object may be shared by multiple threads and used to
// access a vended object.
//
// # Running the Connection in a New Thread
//
//   - [NSConnection.MultipleThreadsEnabled]: A Boolean value that indicates whether the receiver supports requests from multiple threads.
//
// # Vending a Service
//
//   - [NSConnection.RootObject]: The object that the receiver (or its parent) makes available to other applications or threads.
//   - [NSConnection.SetRootObject]
//
// # Getting a Remote Object
//
//   - [NSConnection.RootProxy]: The proxy for the root object of the receiver’s peer in another application or thread.
//   - [NSConnection.RemoteObjects]: The local proxies for remote objects that have been received over the connection but not deallocated yet.
//   - [NSConnection.LocalObjects]: The local objects that have been sent over the connection and still have proxies at the other end.
//
// # Configuring Instances
//
//   - [NSConnection.RequestTimeout]: The timeout interval for outgoing remote messages.
//   - [NSConnection.SetRequestTimeout]
//   - [NSConnection.ReplyTimeout]: The timeout interval for replies to outgoing remote messages.
//   - [NSConnection.SetReplyTimeout]
//   - [NSConnection.IndependentConversationQueueing]: A Boolean value that indicates whether the receiver handles remote messages atomically.
//   - [NSConnection.SetIndependentConversationQueueing]
//   - [NSConnection.RequestModes]: The set of request modes the receiver’s receive port is registered for with its [NSRunLoop] object.
//   - [NSConnection.IsValid]: A Boolean value that indicates whether the receiver is known to be valid.
//
// # Getting Ports
//
//   - [NSConnection.ReceivePort]: The port on which the receiver receives incoming network messages.
//   - [NSConnection.SendPort]: The port that the connection sends outgoing network messages through.
//
// # Getting Statistics
//
//   - [NSConnection.Statistics]: A dictionary containing various statistics for the receiver.
//
// # Setting the Delegate
//
//   - [NSConnection.Delegate]: The receiver’s delegate.
//   - [NSConnection.SetDelegate]
//
// See: https://developer.apple.com/documentation/Foundation/NSConnection
type NSConnection struct {
	objectivec.Object
}

// NSConnectionFromID constructs a [NSConnection] from an objc.ID.
//
// An object that manages the communication between objects in different
// threads or between a thread and a process running on a local or remote
// system.
func NSConnectionFromID(id objc.ID) NSConnection {
	return NSConnection{objectivec.Object{ID: id}}
}

// Ensure NSConnection implements INSConnection.
var _ INSConnection = NSConnection{}

// An interface definition for the [NSConnection] class.
//
// # Running the Connection in a New Thread
//
//   - [INSConnection.MultipleThreadsEnabled]: A Boolean value that indicates whether the receiver supports requests from multiple threads.
//
// # Vending a Service
//
//   - [INSConnection.RootObject]: The object that the receiver (or its parent) makes available to other applications or threads.
//   - [INSConnection.SetRootObject]
//
// # Getting a Remote Object
//
//   - [INSConnection.RootProxy]: The proxy for the root object of the receiver’s peer in another application or thread.
//   - [INSConnection.RemoteObjects]: The local proxies for remote objects that have been received over the connection but not deallocated yet.
//   - [INSConnection.LocalObjects]: The local objects that have been sent over the connection and still have proxies at the other end.
//
// # Configuring Instances
//
//   - [INSConnection.RequestTimeout]: The timeout interval for outgoing remote messages.
//   - [INSConnection.SetRequestTimeout]
//   - [INSConnection.ReplyTimeout]: The timeout interval for replies to outgoing remote messages.
//   - [INSConnection.SetReplyTimeout]
//   - [INSConnection.IndependentConversationQueueing]: A Boolean value that indicates whether the receiver handles remote messages atomically.
//   - [INSConnection.SetIndependentConversationQueueing]
//   - [INSConnection.RequestModes]: The set of request modes the receiver’s receive port is registered for with its [NSRunLoop] object.
//   - [INSConnection.IsValid]: A Boolean value that indicates whether the receiver is known to be valid.
//
// # Getting Ports
//
//   - [INSConnection.ReceivePort]: The port on which the receiver receives incoming network messages.
//   - [INSConnection.SendPort]: The port that the connection sends outgoing network messages through.
//
// # Getting Statistics
//
//   - [INSConnection.Statistics]: A dictionary containing various statistics for the receiver.
//
// # Setting the Delegate
//
//   - [INSConnection.Delegate]: The receiver’s delegate.
//   - [INSConnection.SetDelegate]
//
// See: https://developer.apple.com/documentation/Foundation/NSConnection
type INSConnection interface {
	objectivec.IObject

	// Topic: Running the Connection in a New Thread

	// A Boolean value that indicates whether the receiver supports requests from multiple threads.
	MultipleThreadsEnabled() bool

	// Topic: Vending a Service

	// The object that the receiver (or its parent) makes available to other applications or threads.
	RootObject() objectivec.IObject
	SetRootObject(value objectivec.IObject)

	// Topic: Getting a Remote Object

	// The proxy for the root object of the receiver’s peer in another application or thread.
	RootProxy() INSDistantObject
	// The local proxies for remote objects that have been received over the connection but not deallocated yet.
	RemoteObjects() INSArray
	// The local objects that have been sent over the connection and still have proxies at the other end.
	LocalObjects() INSArray

	// Topic: Configuring Instances

	// The timeout interval for outgoing remote messages.
	RequestTimeout() float64
	SetRequestTimeout(value float64)
	// The timeout interval for replies to outgoing remote messages.
	ReplyTimeout() float64
	SetReplyTimeout(value float64)
	// A Boolean value that indicates whether the receiver handles remote messages atomically.
	IndependentConversationQueueing() bool
	SetIndependentConversationQueueing(value bool)
	// The set of request modes the receiver’s receive port is registered for with its [NSRunLoop] object.
	RequestModes() []string
	// A Boolean value that indicates whether the receiver is known to be valid.
	IsValid() bool

	// Topic: Getting Ports

	// The port on which the receiver receives incoming network messages.
	ReceivePort() INSPort
	// The port that the connection sends outgoing network messages through.
	SendPort() INSPort

	// Topic: Getting Statistics

	// A dictionary containing various statistics for the receiver.
	Statistics() INSDictionary

	// Topic: Setting the Delegate

	// The receiver’s delegate.
	Delegate() NSConnectionDelegate
	SetDelegate(value NSConnectionDelegate)
}

// Init initializes the instance.
func (c NSConnection) Init() NSConnection {
	rv := objc.Send[NSConnection](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c NSConnection) Autorelease() NSConnection {
	rv := objc.Send[NSConnection](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSConnection creates a new NSConnection instance.
func NewNSConnection() NSConnection {
	class := getNSConnectionClass()
	rv := objc.Send[NSConnection](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSConnection] instead.
//
//go:fix inline
func NewConnection() NSConnection {
	return NewNSConnection()
}

// Returns an [NSConnection] object initialized with given send and receive
// ports.
//
// receivePort: The receive port for the new connection.
//
// sendPort: The send port for the new connection.
//
// # Return Value
//
// An [NSConnection] object initialized with `receivePort` and `sendPort`. The
// returned object might be different than the original receiver.
//
// # Discussion
//
// The new [NSConnection] object adds `receivePort` to the current [NSRunLoop]
// object with [NSDefaultRunLoopMode] as the mode. If the application
// doesn’t use an [NSApplication] object to handle events, it needs to run
// the [NSRunLoop] object with one of its various `run...` messages.
//
// This method posts an [NSConnectionDidInitializeNotification] once the
// connection is initialized.
//
// The `receivePort` and `sendPort` parameters affect initialization as
// follows:
//
// - If an [NSConnection] object with the same ports already exists, returns
// it and discards the original receiver. - If an [NSConnection] object exists
// that uses the same ports, but switched in role, then the new [NSConnection]
// object communicates with it. Messages sent to a proxy held by either
// connection are forwarded through the other [NSConnection] object. This rule
// applies both within and across address spaces.
//
// This behavior is useful for setting up distributed object connections
// between threads within an application. See [Distributed Objects Programming
// Topics] for more information.
//
// - If `receivePort` and `sendPort` are `nil`, deallocates the receiver and
// returns `nil`. - If `receivePort` is `nil`, the [NSConnection] object
// allocates and uses a new port of the same class as `sendPort`. - If
// `sendPort` is `nil` or if both ports are the same, the [NSConnection]
// object uses `receivePort` for both sending and receiving and is useful only
// for vending an object. Use [registerName:] and [NSConnection.RootObject] to
// vend an object. - If an [NSConnection] object exists that uses
// `receivePort` as both of its ports, it’s treated as the parent of the new
// [NSConnection] object, and its root object and all its configuration
// settings are applied to the new [NSConnection] object. You should neither
// register a name for nor set the root object of the new [NSConnection]
// object. See [Configuring a Connection] for more information. - If
// `receivePort` and `sendPort` are different and neither is shared with
// another [NSConnection] object, the receiver can be used to vend an object
// as well as to communicate with other [NSConnection] objects. However, it
// has no other [NSConnection] object to communicate with until one is set up.
// - The `receivePort` parameter can’t be shared by [NSConnection] objects
// in different threads.
//
// This method is the designated initializer for the [NSConnection] class.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnection/initWithReceivePort:sendPort:
//
// [Configuring a Connection]: https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/DistrObjects/Tasks/configuring.html#//apple_ref/doc/uid/20000766
// [Distributed Objects Programming Topics]: https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/DistrObjects/DistrObjects.html#//apple_ref/doc/uid/10000102i
// [NSConnectionDidInitializeNotification]: https://developer.apple.com/documentation/Foundation/NSConnectionDidInitializeNotification
// [registerName:]: https://developer.apple.com/documentation/Foundation/NSConnection/registerName:
func NewNSConnectionWithReceivePortSendPort(receivePort INSPort, sendPort INSPort) NSConnection {
	instance := getNSConnectionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithReceivePort:sendPort:"), receivePort, sendPort)
	return NSConnectionFromID(rv)
}

// Deprecated: Use [NewNSConnectionWithReceivePortSendPort] instead.
//
//go:fix inline
func NewConnectionWithReceivePortSendPort(receivePort INSPort, sendPort INSPort) NSConnection {
	return NewNSConnectionWithReceivePortSendPort(receivePort, sendPort)
}

// A Boolean value that indicates whether the receiver supports requests from
// multiple threads.
//
// # Return Value
//
// true if the receiver supports requests from multiple threads.
//
// # Discussion
//
// true if the receiver supports requests from multiple threads, otherwise
// false.
//
// The default is true.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnection/multipleThreadsEnabled
func (c NSConnection) MultipleThreadsEnabled() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("multipleThreadsEnabled"))
	return rv
}

// The object that the receiver (or its parent) makes available to other
// applications or threads.
//
// # Discussion
//
// The object that the receiver (or its parent) makes available to other
// applications or threads, or `nil` if there is no root object.
//
// To get a proxy to this object in another application or thread, invoke the
// [rootProxyForConnectionWithRegisteredName:host:] class method with the
// appropriate arguments.
//
// Changing the root object only affects new connection requests and
// [NSConnection.RootProxy] messages to established [NSConnection]
// objects—applications that have proxies to the old root object can still
// send messages through it.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnection/rootObject-c.property
//
// [rootProxyForConnectionWithRegisteredName:host:]: https://developer.apple.com/documentation/Foundation/NSConnection/rootProxyForConnectionWithRegisteredName:host:
func (c NSConnection) RootObject() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("rootObject"))
	return objectivec.Object{ID: rv}
}
func (c NSConnection) SetRootObject(value objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setRootObject:"), value)
}

// The proxy for the root object of the receiver’s peer in another
// application or thread.
//
// # Discussion
//
// The proxy returned can change between invocations if the peer
// [NSConnection] object’s root object is changed.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnection/rootProxy
func (c NSConnection) RootProxy() INSDistantObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("rootProxy"))
	return NSDistantObjectFromID(objc.ID(rv))
}

// The local proxies for remote objects that have been received over the
// connection but not deallocated yet.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnection/remoteObjects
func (c NSConnection) RemoteObjects() INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("remoteObjects"))
	return NSArrayFromID(objc.ID(rv))
}

// The local objects that have been sent over the connection and still have
// proxies at the other end.
//
// # Discussion
//
// When an object’s remote proxy is deallocated, a message is sent back to
// the receiver to notify it that the local object is no longer shared over
// the connection.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnection/localObjects
func (c NSConnection) LocalObjects() INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("localObjects"))
	return NSArrayFromID(objc.ID(rv))
}

// The timeout interval for outgoing remote messages.
//
// # Discussion
//
// If a remote message can’t be sent before the timeout, an
// [portTimeoutException] is raised. The default timeout is the maximum
// possible value.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnection/requestTimeout
//
// [portTimeoutException]: https://developer.apple.com/documentation/Foundation/NSExceptionName/portTimeoutException
func (c NSConnection) RequestTimeout() float64 {
	rv := objc.Send[NSTimeInterval](c.ID, objc.Sel("requestTimeout"))
	return float64(rv)
}
func (c NSConnection) SetRequestTimeout(value float64) {
	objc.Send[struct{}](c.ID, objc.Sel("setRequestTimeout:"), value)
}

// The timeout interval for replies to outgoing remote messages.
//
// # Discussion
//
// If a non-oneway remote message is sent and no reply is received by the
// timeout, an [portTimeoutException] is raised. The default timeout is the
// maximum possible value.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnection/replyTimeout
//
// [portTimeoutException]: https://developer.apple.com/documentation/Foundation/NSExceptionName/portTimeoutException
func (c NSConnection) ReplyTimeout() float64 {
	rv := objc.Send[NSTimeInterval](c.ID, objc.Sel("replyTimeout"))
	return float64(rv)
}
func (c NSConnection) SetReplyTimeout(value float64) {
	objc.Send[struct{}](c.ID, objc.Sel("setReplyTimeout:"), value)
}

// A Boolean value that indicates whether the receiver handles remote messages
// atomically.
//
// # Discussion
//
// true if the receiver handles remote messages atomically, otherwise false.
//
// The default is false. An [NSConnection] object normally forwards remote
// message to the intended recipients as they come in. See [Configuring a
// Connection] for more information.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnection/independentConversationQueueing
//
// [Configuring a Connection]: https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/DistrObjects/Tasks/configuring.html#//apple_ref/doc/uid/20000766
func (c NSConnection) IndependentConversationQueueing() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("independentConversationQueueing"))
	return rv
}
func (c NSConnection) SetIndependentConversationQueueing(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setIndependentConversationQueueing:"), value)
}

// The set of request modes the receiver’s receive port is registered for
// with its [NSRunLoop] object.
//
// # Discussion
//
// An array of [NSString] objects that represents the set of request modes the
// receiver’s receive port is registered for with its [NSRunLoop] object.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnection/requestModes-c.property
func (c NSConnection) RequestModes() []string {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("requestModes"))
	return objc.ConvertSliceToStrings(rv)
}

// A Boolean value that indicates whether the receiver is known to be valid.
//
// # Discussion
//
// true if the receiver is known to be valid, otherwise false.
//
// An [NSConnection] object becomes invalid when either of its ports becomes
// invalid, but only notes that it has become invalid when it tries to send or
// receive a message. When this happens it posts an
// [NSConnectionDidDieNotification] to the default notification center.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnection/valid
//
// [NSConnectionDidDieNotification]: https://developer.apple.com/documentation/Foundation/NSConnectionDidDieNotification
func (c NSConnection) IsValid() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isValid"))
	return rv
}

// The port on which the receiver receives incoming network messages.
//
// # Discussion
//
// You can inspect this object for debugging purposes or use it to create
// another [NSConnection] object, but shouldn’t use it to send or receive
// messages explicitly. Don’t set the delegate of the receive port; it
// already has a delegate established by the [NSConnection] object.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnection/receivePort-c.property
func (c NSConnection) ReceivePort() INSPort {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("receivePort"))
	return NSPortFromID(objc.ID(rv))
}

// The port that the connection sends outgoing network messages through.
//
// # Discussion
//
// You can inspect this object for debugging purposes or use it to create
// another [NSConnection] object, but shouldn’t use it to send or receive
// messages explicitly. Don’t set the delegate of the send port—it already
// has a delegate established by the [NSConnection] object.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnection/sendPort-c.property
func (c NSConnection) SendPort() INSPort {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("sendPort"))
	return NSPortFromID(objc.ID(rv))
}

// A dictionary containing various statistics for the receiver.
//
// # Discussion
//
// An [NSDictionary] object containing various statistics for the receiver,
// such as the number of vended objects, the number of requests and replies,
// and so on.
//
// The statistics dictionary should be used only for debugging purposes.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnection/statistics-c.property
func (c NSConnection) Statistics() INSDictionary {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("statistics"))
	return NSDictionaryFromID(objc.ID(rv))
}

// The receiver’s delegate.
//
// # Discussion
//
// A connection’s delegate can process incoming messages itself instead of
// letting [NSConnection] object handle them. The delegate can also
// authenticate messages and accept, deny, or modify new connections.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnection/delegate-c.property
func (c NSConnection) Delegate() NSConnectionDelegate {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("delegate"))
	return NSConnectionDelegateObjectFromID(rv)
}
func (c NSConnection) SetDelegate(value NSConnectionDelegate) {
	objc.Send[struct{}](c.ID, objc.Sel("setDelegate:"), value)
}
