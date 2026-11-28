// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// _VZPluginConnectionDelegate protocol.
type VZPluginConnectionDelegate interface {
	objectivec.IObject

	// HandleConnectionError protocol.
	HandleConnectionError(error_ objectivec.IObject)

	// InvalidateConnection protocol.
	InvalidateConnection()
}

// VZPluginConnectionDelegateObject wraps an existing Objective-C object that conforms to the VZPluginConnectionDelegate protocol.
type VZPluginConnectionDelegateObject struct {
	objectivec.Object
}

func (o VZPluginConnectionDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// VZPluginConnectionDelegateObjectFromID constructs a [VZPluginConnectionDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZPluginConnectionDelegateObjectFromID(id objc.ID) VZPluginConnectionDelegateObject {
	return VZPluginConnectionDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o VZPluginConnectionDelegateObject) HandleConnectionError(error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("handleConnectionError:"), error_)
}
func (o VZPluginConnectionDelegateObject) InvalidateConnection() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("invalidateConnection"))
}

// VZPluginConnectionDelegateConfig holds optional typed callbacks for [_VZPluginConnectionDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type VZPluginConnectionDelegateConfig struct {

	// Other Methods
	InvalidateConnection func()
}

// NewVZPluginConnectionDelegate creates an Objective-C object implementing the [_VZPluginConnectionDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [VZPluginConnectionDelegateObject] satisfies the [VZPluginConnectionDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewVZPluginConnectionDelegate(config VZPluginConnectionDelegateConfig) VZPluginConnectionDelegateObject {
	instance, err := delegateClassVZPluginConnectionDelegate.New(&config, []bool{
		config.InvalidateConnection != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewVZPluginConnectionDelegate: %v", err))
	}
	return VZPluginConnectionDelegateObjectFromID(instance)
}

// delegateClassVZPluginConnectionDelegate holds the Objective-C classes behind
// [NewVZPluginConnectionDelegate]. Its methods are shared by every object and find the
// object's [VZPluginConnectionDelegateConfig] with [objc.DelegateConfig].
var delegateClassVZPluginConnectionDelegate = objc.NewDelegateClass("_VZPluginConnectionDelegate",
	objc.DelegateMethod{
		Selector: "invalidateConnection",
		Fn: func(self objc.ID, _cmd objc.SEL) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*VZPluginConnectionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.InvalidateConnection == nil {
				return
			}
			fn := _delegateConfig.InvalidateConnection
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("_VZPluginConnectionDelegate", "invalidateConnection")
				}
			}()
			fn()
			_delegateDone = true
		},
	},
)
