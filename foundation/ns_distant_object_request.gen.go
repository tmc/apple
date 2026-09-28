// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSDistantObjectRequest] class.
var (
	_NSDistantObjectRequestClass     NSDistantObjectRequestClass
	_NSDistantObjectRequestClassOnce sync.Once
)

func getNSDistantObjectRequestClass() NSDistantObjectRequestClass {
	_NSDistantObjectRequestClassOnce.Do(func() {
		_NSDistantObjectRequestClass = NSDistantObjectRequestClass{class: objc.GetClass("NSDistantObjectRequest")}
	})
	return _NSDistantObjectRequestClass
}

// GetNSDistantObjectRequestClass returns the class object for NSDistantObjectRequest.
func GetNSDistantObjectRequestClass() NSDistantObjectRequestClass {
	return getNSDistantObjectRequestClass()
}

type NSDistantObjectRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSDistantObjectRequestClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSDistantObjectRequestClass) Alloc() NSDistantObjectRequest {
	rv := objc.Send[NSDistantObjectRequest](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// An object used by the distributed objects system to help handle invocations
// between different processes.
//
// # Overview
//
// Do not create [NSDistantObjectRequest] objects directly. Unless you are
// getting involved with the low-level details of distributed objects, there
// should never be a need to access an [NSDistantObjectRequest]. To intercept
// and possibly process requests yourself, implement the [NSConnection]
// delegate method [ConnectionHandleRequest].
//
// # Getting Information About a Request
//
//   - [NSDistantObjectRequest.Connection]: Returns the [NSConnection] object involved in the request.
//   - [NSDistantObjectRequest.Conversation]: Returns the token object representing the conversation in which the receiver was created.
//   - [NSDistantObjectRequest.Invocation]: Returns the [NSInvocation] object for the request.
//
// See: https://developer.apple.com/documentation/Foundation/NSDistantObjectRequest
type NSDistantObjectRequest struct {
	objectivec.Object
}

// NSDistantObjectRequestFromID constructs a [NSDistantObjectRequest] from an objc.ID.
//
// An object used by the distributed objects system to help handle invocations
// between different processes.
func NSDistantObjectRequestFromID(id objc.ID) NSDistantObjectRequest {
	return NSDistantObjectRequest{objectivec.Object{ID: id}}
}

// Ensure NSDistantObjectRequest implements INSDistantObjectRequest.
var _ INSDistantObjectRequest = NSDistantObjectRequest{}

// An interface definition for the [NSDistantObjectRequest] class.
//
// # Getting Information About a Request
//
//   - [INSDistantObjectRequest.Connection]: Returns the [NSConnection] object involved in the request.
//   - [INSDistantObjectRequest.Conversation]: Returns the token object representing the conversation in which the receiver was created.
//   - [INSDistantObjectRequest.Invocation]: Returns the [NSInvocation] object for the request.
//
// See: https://developer.apple.com/documentation/Foundation/NSDistantObjectRequest
type INSDistantObjectRequest interface {
	objectivec.IObject

	// Topic: Getting Information About a Request

	// Returns the [NSConnection] object involved in the request.
	Connection() INSConnection
	// Returns the token object representing the conversation in which the receiver was created.
	Conversation() objectivec.IObject
	// Returns the [NSInvocation] object for the request.
	Invocation() INSInvocation
}

// Init initializes the instance.
func (d NSDistantObjectRequest) Init() NSDistantObjectRequest {
	rv := objc.Send[NSDistantObjectRequest](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d NSDistantObjectRequest) Autorelease() NSDistantObjectRequest {
	rv := objc.Send[NSDistantObjectRequest](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSDistantObjectRequest creates a new NSDistantObjectRequest instance.
func NewNSDistantObjectRequest() NSDistantObjectRequest {
	class := getNSDistantObjectRequestClass()
	rv := objc.Send[NSDistantObjectRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSDistantObjectRequest] instead.
//
//go:fix inline
func NewDistantObjectRequest() NSDistantObjectRequest {
	return NewNSDistantObjectRequest()
}

// Returns the [NSConnection] object involved in the request.
//
// # Return Value
//
// The [NSConnection] object involved in the request.
//
// See: https://developer.apple.com/documentation/Foundation/NSDistantObjectRequest/connection
func (d NSDistantObjectRequest) Connection() INSConnection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("connection"))
	return NSConnectionFromID(objc.ID(rv))
}

// Returns the token object representing the conversation in which the
// receiver was created.
//
// # Return Value
//
// The token object representing the conversation in which the receiver was
// created.
//
// # Discussion
//
// If both ends of the distributed objects connection has
// [NSConnection.IndependentConversationQueueing] set to false (the default),
// the conversation object is always `nil`. Otherwise, it is either a proxy
// (or a copy) of the object created by the sender of the message or a locally
// created object, depending which end of the connection has independent
// queueing on.
//
// See: https://developer.apple.com/documentation/Foundation/NSDistantObjectRequest/conversation
func (d NSDistantObjectRequest) Conversation() objectivec.IObject {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("conversation"))
	return objectivec.Object{ID: rv}
}

// Returns the [NSInvocation] object for the request.
//
// # Return Value
//
// The [NSInvocation] object for the request.
//
// See: https://developer.apple.com/documentation/Foundation/NSDistantObjectRequest/invocation
func (d NSDistantObjectRequest) Invocation() INSInvocation {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("invocation"))
	return NSInvocationFromID(objc.ID(rv))
}
