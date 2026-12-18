// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// NSXPCConnectionDelegate protocol.
type NSXPCConnectionDelegate interface {
	objectivec.IObject

	// ConnectionHandleInvocationIsReply protocol.
	ConnectionHandleInvocationIsReply(connection objectivec.IObject, invocation objectivec.IObject, reply bool)

	// ReplacementObjectForXPCConnectionEncoderObject protocol.
	ReplacementObjectForXPCConnectionEncoderObject(xPCConnection objectivec.IObject, encoder objectivec.IObject, object objectivec.IObject) objectivec.IObject
}

// NSXPCConnectionDelegateObject wraps an existing Objective-C object that conforms to the NSXPCConnectionDelegate protocol.
type NSXPCConnectionDelegateObject struct {
	objectivec.Object
}

func (o NSXPCConnectionDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSXPCConnectionDelegateObjectFromID constructs a [NSXPCConnectionDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSXPCConnectionDelegateObjectFromID(id objc.ID) NSXPCConnectionDelegateObject {
	return NSXPCConnectionDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o NSXPCConnectionDelegateObject) ConnectionHandleInvocationIsReply(connection objectivec.IObject, invocation objectivec.IObject, reply bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("connection:handleInvocation:isReply:"), connection, invocation, reply)
}
func (o NSXPCConnectionDelegateObject) ReplacementObjectForXPCConnectionEncoderObject(xPCConnection objectivec.IObject, encoder objectivec.IObject, object objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("replacementObjectForXPCConnection:encoder:object:"), xPCConnection, encoder, object)
	return objectivec.Object{ID: rv}
}

// NSXPCConnectionDelegateConfig holds optional typed callbacks for [NSXPCConnectionDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type NSXPCConnectionDelegateConfig struct {

	// Other Methods
	ConnectionHandleInvocationIsReply func(connection objectivec.IObject, invocation objectivec.IObject, reply bool)
}

// NewNSXPCConnectionDelegate creates an Objective-C object implementing the [NSXPCConnectionDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSXPCConnectionDelegateObject] satisfies the [NSXPCConnectionDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewNSXPCConnectionDelegate(config NSXPCConnectionDelegateConfig) NSXPCConnectionDelegateObject {
	instance, err := delegateClassNSXPCConnectionDelegate.New(&config, []bool{
		config.ConnectionHandleInvocationIsReply != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSXPCConnectionDelegate: %v", err))
	}
	return NSXPCConnectionDelegateObjectFromID(instance)
}

// delegateClassNSXPCConnectionDelegate holds the Objective-C classes behind
// [NewNSXPCConnectionDelegate]. Its methods are shared by every object and find the
// object's [NSXPCConnectionDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSXPCConnectionDelegate = objc.NewDelegateClass("NSXPCConnectionDelegate",
	objc.DelegateMethod{
		Selector: "connection:handleInvocation:isReply:",
		Fn: func(self objc.ID, _cmd objc.SEL, connectionID objc.ID, invocationID objc.ID, reply bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSXPCConnectionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ConnectionHandleInvocationIsReply == nil {
				return
			}
			fn := _delegateConfig.ConnectionHandleInvocationIsReply
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSXPCConnectionDelegate", "connection:handleInvocation:isReply:")
				}
			}()
			connection := objectivec.ObjectFromID(connectionID)
			invocation := objectivec.ObjectFromID(invocationID)
			fn(connection, invocation, reply)
			_delegateDone = true
		},
	},
)
