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
	InvalidateConnection func()
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZPluginConnectionDelegate creates an Objective-C object implementing the [_VZPluginConnectionDelegate] protocol.
//
// Each call registers a unique Objective-C class containing only the methods
// set in config. This means [NSObject.RespondsToSelector] works correctly
// for optional delegate methods — only non-nil callbacks are registered.
//
// The returned [VZPluginConnectionDelegateObject] satisfies the [VZPluginConnectionDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewVZPluginConnectionDelegate(config VZPluginConnectionDelegateConfig) VZPluginConnectionDelegateObject {
	n := delegateClassCounter.Add(1)
	className := fmt.Sprintf("Go_VZPluginConnectionDelegate_%d", n)

	var methods []objc.MethodDef

	if config.InvalidateConnection != nil {
		fn := config.InvalidateConnection
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("invalidateConnection"),
			Fn: func(self objc.ID, _cmd objc.SEL) {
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
		})
	}

	nsObjectClass := objc.GetClass("NSObject")
	proto := objc.GetProtocol("_VZPluginConnectionDelegate")

	var protocols []*objc.Protocol
	if proto != nil {
		protocols = append(protocols, proto)
	}

	cls, err := objc.RegisterClass(className, nsObjectClass, protocols, nil, methods)
	if err != nil {
		panic(fmt.Sprintf("NewVZPluginConnectionDelegate: RegisterClass %s: %v", className, err))
	}

	instance := objc.ID(cls).Send(objc.RegisterName("alloc")).Send(objc.RegisterName("init"))
	return VZPluginConnectionDelegateObjectFromID(instance)
}
