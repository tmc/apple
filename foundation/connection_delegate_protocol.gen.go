// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// An interface for interacting with low-level, interprocess connections.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnectionDelegate
type NSConnectionDelegate interface {
	objectivec.IObject

	// Returns a Boolean value that indicates whether given authentication data is valid for a given set of components.
	//
	// See: https://developer.apple.com/documentation/Foundation/NSConnectionDelegate/authenticateComponents:withData:
	AuthenticateComponentsWithData(components INSArray, signature INSData) bool

	// Returns an [NSData] object to be used as an authentication stamp for an outgoing message.
	//
	// See: https://developer.apple.com/documentation/Foundation/NSConnectionDelegate/authenticationDataForComponents:
	AuthenticationDataForComponents(components INSArray) INSData

	// Returns a Boolean value that indicates whether the parent connection should allow a given new connection to be created.
	//
	// See: https://developer.apple.com/documentation/Foundation/NSConnectionDelegate/connection:shouldMakeNewConnection:
	ConnectionShouldMakeNewConnection(ancestor INSConnection, conn INSConnection) bool

	// This method should be implemented by [NSConnection] object delegates that want to intercept distant object requests.
	//
	// See: https://developer.apple.com/documentation/Foundation/NSConnectionDelegate/connection:handleRequest:
	ConnectionHandleRequest(connection INSConnection, doreq INSDistantObjectRequest) bool

	// Returns an arbitrary object identifying a new conversation being created for the connection in the current thread.
	//
	// See: https://developer.apple.com/documentation/Foundation/NSConnectionDelegate/createConversationForConnection:
	CreateConversationForConnection(conn INSConnection) objectivec.IObject

	// Returns a Boolean value that indicates whether the parent should allow a given new connection to be created and configured.
	//
	// See: https://developer.apple.com/documentation/Foundation/NSConnectionDelegate/makeNewConnection:sender:
	MakeNewConnectionSender(conn INSConnection, ancestor INSConnection) bool
}

// NSConnectionDelegateObject wraps an existing Objective-C object that conforms to the NSConnectionDelegate protocol.
type NSConnectionDelegateObject struct {
	objectivec.Object
}

func (o NSConnectionDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSConnectionDelegateObjectFromID constructs a [NSConnectionDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSConnectionDelegateObjectFromID(id objc.ID) NSConnectionDelegateObject {
	return NSConnectionDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Returns a Boolean value that indicates whether given authentication data is
// valid for a given set of components.
//
// components: An array that contains [NSData] and [NSPort] objects belonging to an
// [NSPortMessage] object. See the [NSPortMessage] class specification for
// more information.
//
// signature: Authentication data created by the delegate of the peer [NSConnection]
// object with [AuthenticationDataForComponents].
//
// # Return Value
//
// true if the `signature` provided is valid for `components`, otherwise
// false.
//
// # Discussion
//
// Use this message for validation of incoming messages. An [NSConnection]
// object raises an [NSFailedAuthenticationException] on receipt of a remote
// message the delegate doesn’t authenticate.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnectionDelegate/authenticateComponents:withData:
func (o NSConnectionDelegateObject) AuthenticateComponentsWithData(components INSArray, signature INSData) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("authenticateComponents:withData:"), components, signature)
	return rv
}

// Returns an [NSData] object to be used as an authentication stamp for an
// outgoing message.
//
// components: An array containing the elements of a network message, in the form of
// [NSPort] and [NSData] objects.
//
// # Return Value
//
// An [NSData] object to be used as an authentication stamp for an outgoing
// message.
//
// # Discussion
//
// The delegate should use only the [NSData] elements to create the
// authentication stamp. See the [NSPortMessage] class specification for more
// information on the components.
//
// If [AuthenticationDataForComponents] returns `nil`, an [NSGenericException]
// will be raised. If the delegate determines that the message shouldn’t be
// authenticated, it should return an empty [NSData] object. The delegate on
// the other side of the connection must then be prepared to accept an empty
// [NSData] object as the second parameter to [AuthenticateComponentsWithData]
// and to handle the situation appropriately.
//
// The `components` parameter will be validated on receipt by the delegate of
// the peer [NSConnection] object with [AuthenticateComponentsWithData].
//
// See: https://developer.apple.com/documentation/Foundation/NSConnectionDelegate/authenticationDataForComponents:
func (o NSConnectionDelegateObject) AuthenticationDataForComponents(components INSArray) INSData {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("authenticationDataForComponents:"), components)
	return NSDataFromID(rv)
}

// Returns a Boolean value that indicates whether the parent connection should
// allow a given new connection to be created.
//
// ancestor: The connection object for which the receiver is the delegate.
//
// conn: The new connection.
//
// # Return Value
//
// true if `ancestor` should allow `conn` to be created and set up, false if
// `ancestor` should refuse and immediately release `conn`.
//
// # Discussion
//
// Use this method to limit the amount of [NSConnection] objects created in
// your application or to change the parameters of child [NSConnection]
// objects.
//
// Use [NSConnectionDidInitializeNotification] instead of this delegate method
// if possible.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnectionDelegate/connection:shouldMakeNewConnection:
//
// [NSConnectionDidInitializeNotification]: https://developer.apple.com/documentation/Foundation/NSConnectionDidInitializeNotification
func (o NSConnectionDelegateObject) ConnectionShouldMakeNewConnection(ancestor INSConnection, conn INSConnection) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("connection:shouldMakeNewConnection:"), ancestor, conn)
	return rv
}

// This method should be implemented by [NSConnection] object delegates that
// want to intercept distant object requests.
//
// connection: The connection object for which the receiver is the delegate.
//
// doreq: The distant object request.
//
// # Return Value
//
// true if the request was handled by the delegate, false if the request
// should proceed as if the delegate did not intercept it.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnectionDelegate/connection:handleRequest:
func (o NSConnectionDelegateObject) ConnectionHandleRequest(connection INSConnection, doreq INSDistantObjectRequest) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("connection:handleRequest:"), connection, doreq)
	return rv
}

// Returns an arbitrary object identifying a new conversation being created
// for the connection in the current thread.
//
// conn: The connection object for which the receiver is the delegate.
//
// # Return Value
//
// An arbitrary object identifying a new conversation being created for the
// connection in the current thread.
//
// # Discussion
//
// New conversations are created only if
// [NSConnection.IndependentConversationQueueing] is true for `conn`. If you
// do not implement this method, [NSConnection] object creates an instance of
// [NSObject].
//
// See: https://developer.apple.com/documentation/Foundation/NSConnectionDelegate/createConversationForConnection:
func (o NSConnectionDelegateObject) CreateConversationForConnection(conn INSConnection) objectivec.IObject {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("createConversationForConnection:"), conn)
	return objectivec.Object{ID: rv}
}

// Returns a Boolean value that indicates whether the parent should allow a
// given new connection to be created and configured.
//
// conn: The new connection.
//
// ancestor: The parent connection.
//
// # Return Value
//
// true if `ancestor` should allow `conn` to be created and configured, false
// if `ancestor` should refuse and immediately release `conn`.
//
// # Discussion
//
// Use this method to limit the number of [NSConnection] objects created in
// your application or to change the parameters of child [NSConnection]
// objects.
//
// Use [NSConnectionDidInitializeNotification] instead of this delegate method
// if possible.
//
// See: https://developer.apple.com/documentation/Foundation/NSConnectionDelegate/makeNewConnection:sender:
//
// [NSConnectionDidInitializeNotification]: https://developer.apple.com/documentation/Foundation/NSConnectionDidInitializeNotification
func (o NSConnectionDelegateObject) MakeNewConnectionSender(conn INSConnection, ancestor INSConnection) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("makeNewConnection:sender:"), conn, ancestor)
	return rv
}

// NSConnectionDelegateConfig holds optional typed callbacks for [NSConnectionDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsconnectiondelegate
type NSConnectionDelegateConfig struct {

	// Other Methods
	// ConnectionShouldMakeNewConnection — Returns a Boolean value that indicates whether the parent connection should allow a given new connection to be created.
	ConnectionShouldMakeNewConnection func(ancestor NSConnection, conn NSConnection) bool
	// ConnectionHandleRequest — This method should be implemented by [NSConnection] object delegates that want to intercept distant object requests.
	ConnectionHandleRequest func(connection NSConnection, doreq NSDistantObjectRequest) bool
	// MakeNewConnectionSender — Returns a Boolean value that indicates whether the parent should allow a given new connection to be created and configured.
	MakeNewConnectionSender func(conn NSConnection, ancestor NSConnection) bool
}

// NewNSConnectionDelegate creates an Objective-C object implementing the [NSConnectionDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSConnectionDelegateObject] satisfies the [NSConnectionDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsconnectiondelegate
func NewNSConnectionDelegate(config NSConnectionDelegateConfig) NSConnectionDelegateObject {
	instance, err := delegateClassNSConnectionDelegate.New(&config, []bool{
		config.ConnectionShouldMakeNewConnection != nil,
		config.ConnectionHandleRequest != nil,
		config.MakeNewConnectionSender != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSConnectionDelegate: %v", err))
	}
	return NSConnectionDelegateObjectFromID(instance)
}

// delegateClassNSConnectionDelegate holds the Objective-C classes behind
// [NewNSConnectionDelegate]. Its methods are shared by every object and find the
// object's [NSConnectionDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSConnectionDelegate = objc.NewDelegateClass("NSConnectionDelegate",
	objc.DelegateMethod{
		Selector: "connection:shouldMakeNewConnection:",
		Fn: func(self objc.ID, _cmd objc.SEL, ancestorID objc.ID, connID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSConnectionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ConnectionShouldMakeNewConnection == nil {
				return
			}
			fn := _delegateConfig.ConnectionShouldMakeNewConnection
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSConnectionDelegate", "connection:shouldMakeNewConnection:")
				}
			}()
			ancestor := NSConnectionFromID(ancestorID)
			conn := NSConnectionFromID(connID)
			_delegateResult = fn(ancestor, conn)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "connection:handleRequest:",
		Fn: func(self objc.ID, _cmd objc.SEL, connectionID objc.ID, doreqID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSConnectionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ConnectionHandleRequest == nil {
				return
			}
			fn := _delegateConfig.ConnectionHandleRequest
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSConnectionDelegate", "connection:handleRequest:")
				}
			}()
			connection := NSConnectionFromID(connectionID)
			doreq := NSDistantObjectRequestFromID(doreqID)
			_delegateResult = fn(connection, doreq)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "makeNewConnection:sender:",
		Fn: func(self objc.ID, _cmd objc.SEL, connID objc.ID, ancestorID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSConnectionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.MakeNewConnectionSender == nil {
				return
			}
			fn := _delegateConfig.MakeNewConnectionSender
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSConnectionDelegate", "makeNewConnection:sender:")
				}
			}()
			conn := NSConnectionFromID(connID)
			ancestor := NSConnectionFromID(ancestorID)
			_delegateResult = fn(conn, ancestor)
			_delegateDone = true
			return _delegateResult
		},
	},
)
