// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// SPI: undocumented; may change or disappear between OS releases.
//
// _VZPluginConnectionDelegate protocol.
type VZPluginConnectionDelegate interface {
	objectivec.IObject

	// HandleConnectionError protocol.
	HandleConnectionError(error_ objectivec.IObject)

	// InvalidateConnection protocol.
	InvalidateConnection()
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZPluginConnectionDelegateObject wraps an existing Objective-C object that conforms to the VZPluginConnectionDelegate protocol.
type VZPluginConnectionDelegateObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZPluginConnectionDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZPluginConnectionDelegateObjectFromID constructs a [VZPluginConnectionDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZPluginConnectionDelegateObjectFromID(id objc.ID) VZPluginConnectionDelegateObject {
	return VZPluginConnectionDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZPluginConnectionDelegateObject) HandleConnectionError(error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("handleConnectionError:"), error_)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZPluginConnectionDelegateObject) InvalidateConnection() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("invalidateConnection"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZPluginConnectionDelegateConfig holds optional typed callbacks for [_VZPluginConnectionDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type VZPluginConnectionDelegateConfig struct {

	// Other Methods
	HandleConnectionError func(error_ objectivec.IObject)
	InvalidateConnection  func()
}

// SPI: undocumented; may change or disappear between OS releases.
//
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
		config.HandleConnectionError != nil,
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
		Selector: "handleConnectionError:",
		Fn: func(self objc.ID, _cmd objc.SEL, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*VZPluginConnectionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.HandleConnectionError == nil {
				return
			}
			fn := _delegateConfig.HandleConnectionError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("_VZPluginConnectionDelegate", "handleConnectionError:")
				}
			}()
			error_ := objectivec.ObjectFromID(error_ID)
			fn(error_)
			_delegateDone = true
		},
	},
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
