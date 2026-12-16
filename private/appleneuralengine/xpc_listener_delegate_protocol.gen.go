// Code generated from Apple documentation for appleneuralengine. DO NOT EDIT.

package appleneuralengine

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// NSXPCListenerDelegate protocol.
type NSXPCListenerDelegate interface {
	objectivec.IObject

	// ListenerShouldAcceptNewConnection protocol.
	ListenerShouldAcceptNewConnection(listener objectivec.IObject, connection objectivec.IObject) bool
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

func (o NSXPCListenerDelegateObject) ListenerShouldAcceptNewConnection(listener objectivec.IObject, connection objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("listener:shouldAcceptNewConnection:"), listener, connection)
	return rv
}

// NSXPCListenerDelegateConfig holds optional typed callbacks for [NSXPCListenerDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type NSXPCListenerDelegateConfig struct {

	// Other Methods
	ListenerShouldAcceptNewConnection func(listener objectivec.IObject, connection objectivec.IObject) bool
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
		Fn: func(self objc.ID, _cmd objc.SEL, listenerID objc.ID, connectionID objc.ID) (_delegateResult bool) {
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
			listener := objectivec.ObjectFromID(listenerID)
			connection := objectivec.ObjectFromID(connectionID)
			_delegateResult = fn(listener, connection)
			_delegateDone = true
			return _delegateResult
		},
	},
)
