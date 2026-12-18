// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// BSServiceConnectionListenerDelegate protocol.
type BSServiceConnectionListenerDelegate interface {
	objectivec.IObject

	// ListenerDidReceiveConnectionWithContext protocol.
	ListenerDidReceiveConnectionWithContext(listener objectivec.IObject, connection objectivec.IObject, context objectivec.IObject)
}

// BSServiceConnectionListenerDelegateObject wraps an existing Objective-C object that conforms to the BSServiceConnectionListenerDelegate protocol.
type BSServiceConnectionListenerDelegateObject struct {
	objectivec.Object
}

func (o BSServiceConnectionListenerDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// BSServiceConnectionListenerDelegateObjectFromID constructs a [BSServiceConnectionListenerDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func BSServiceConnectionListenerDelegateObjectFromID(id objc.ID) BSServiceConnectionListenerDelegateObject {
	return BSServiceConnectionListenerDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o BSServiceConnectionListenerDelegateObject) ListenerDidReceiveConnectionWithContext(listener objectivec.IObject, connection objectivec.IObject, context objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("listener:didReceiveConnection:withContext:"), listener, connection, context)
}

// BSServiceConnectionListenerDelegateConfig holds optional typed callbacks for [BSServiceConnectionListenerDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type BSServiceConnectionListenerDelegateConfig struct {

	// Other Methods
	ListenerDidReceiveConnectionWithContext func(listener objectivec.IObject, connection objectivec.IObject, context objectivec.IObject)
}

// NewBSServiceConnectionListenerDelegate creates an Objective-C object implementing the [BSServiceConnectionListenerDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [BSServiceConnectionListenerDelegateObject] satisfies the [BSServiceConnectionListenerDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewBSServiceConnectionListenerDelegate(config BSServiceConnectionListenerDelegateConfig) BSServiceConnectionListenerDelegateObject {
	instance, err := delegateClassBSServiceConnectionListenerDelegate.New(&config, []bool{
		config.ListenerDidReceiveConnectionWithContext != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewBSServiceConnectionListenerDelegate: %v", err))
	}
	return BSServiceConnectionListenerDelegateObjectFromID(instance)
}

// delegateClassBSServiceConnectionListenerDelegate holds the Objective-C classes behind
// [NewBSServiceConnectionListenerDelegate]. Its methods are shared by every object and find the
// object's [BSServiceConnectionListenerDelegateConfig] with [objc.DelegateConfig].
var delegateClassBSServiceConnectionListenerDelegate = objc.NewDelegateClass("BSServiceConnectionListenerDelegate",
	objc.DelegateMethod{
		Selector: "listener:didReceiveConnection:withContext:",
		Fn: func(self objc.ID, _cmd objc.SEL, listenerID objc.ID, connectionID objc.ID, contextID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*BSServiceConnectionListenerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ListenerDidReceiveConnectionWithContext == nil {
				return
			}
			fn := _delegateConfig.ListenerDidReceiveConnectionWithContext
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("BSServiceConnectionListenerDelegate", "listener:didReceiveConnection:withContext:")
				}
			}()
			listener := objectivec.ObjectFromID(listenerID)
			connection := objectivec.ObjectFromID(connectionID)
			context := objectivec.ObjectFromID(contextID)
			fn(listener, connection, context)
			_delegateDone = true
		},
	},
)
