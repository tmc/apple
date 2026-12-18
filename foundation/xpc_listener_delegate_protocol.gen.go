// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// The protocol that delegates to the XPC listener use to accept or reject new connections.
//
// See: https://developer.apple.com/documentation/Foundation/NSXPCListenerDelegate
type NSXPCListenerDelegate interface {
	objectivec.IObject
}

// NSXPCListenerDelegateObject wraps an existing Objective-C object that conforms to the NSXPCListenerDelegate protocol.
type NSXPCListenerDelegateObject struct {
	objectivec.Object
}

func (o NSXPCListenerDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSXPCListenerDelegateObjectFromID constructs a [NSXPCListenerDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSXPCListenerDelegateObjectFromID(id objc.ID) NSXPCListenerDelegateObject {
	return NSXPCListenerDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Accepts or rejects a new connection to the listener.
//
// # Discussion
//
// To accept the connection, first configure the connection if desired, then
// call [NSXPCConnection.Resume] on the new connection, then return true.
//
// To reject the connect, return a value of false. This causes the connection
// object to be invalidated.
//
// In this method, you can also set up properties on the connection object,
// such as its exported object and interfaces. Be sure to call
// [NSXPCConnection.Resume] when you are finished configuring the connection
// object and are ready for it to receive messages.
//
// See: https://developer.apple.com/documentation/Foundation/NSXPCListenerDelegate/listener(_:shouldAcceptNewConnection:)
func (o NSXPCListenerDelegateObject) ListenerShouldAcceptNewConnection(listener INSXPCListener, newConnection INSXPCConnection) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("listener:shouldAcceptNewConnection:"), listener, newConnection)
	return rv
}

// NSXPCListenerDelegateConfig holds optional typed callbacks for [NSXPCListenerDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsxpclistenerdelegate
type NSXPCListenerDelegateConfig struct {

	// Instance Methods
	// ListenerShouldAcceptNewConnection — Accepts or rejects a new connection to the listener.
	ListenerShouldAcceptNewConnection func(listener NSXPCListener, newConnection NSXPCConnection) bool
}

// NewNSXPCListenerDelegate creates an Objective-C object implementing the [NSXPCListenerDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSXPCListenerDelegateObject] satisfies the [NSXPCListenerDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsxpclistenerdelegate
func NewNSXPCListenerDelegate(config NSXPCListenerDelegateConfig) NSXPCListenerDelegateObject {
	instance, err := delegateClassNSXPCListenerDelegate.New(&config, []bool{
		config.ListenerShouldAcceptNewConnection != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSXPCListenerDelegate: %v", err))
	}
	return NSXPCListenerDelegateObjectFromID(instance)
}

// delegateClassNSXPCListenerDelegate holds the Objective-C classes behind
// [NewNSXPCListenerDelegate]. Its methods are shared by every object and find the
// object's [NSXPCListenerDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSXPCListenerDelegate = objc.NewDelegateClass("NSXPCListenerDelegate",
	objc.DelegateMethod{
		Selector: "listener:shouldAcceptNewConnection:",
		Fn: func(self objc.ID, _cmd objc.SEL, listenerID objc.ID, newConnectionID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXPCListenerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ListenerShouldAcceptNewConnection == nil {
				return
			}
			fn := _delegateConfig.ListenerShouldAcceptNewConnection
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXPCListenerDelegate", "listener:shouldAcceptNewConnection:")
				}
			}()
			listener := NSXPCListenerFromID(listenerID)
			newConnection := NSXPCConnectionFromID(newConnectionID)
			_delegateResult = fn(listener, newConnection)
			_delegateDone = true
			return _delegateResult
		},
	},
)
