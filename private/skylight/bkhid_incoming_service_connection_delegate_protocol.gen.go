// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// BKHIDIncomingServiceConnectionDelegate protocol.
type BKHIDIncomingServiceConnectionDelegate interface {
	objectivec.IObject

	// IncomingServiceConnectionDidRevoke protocol.
	IncomingServiceConnectionDidRevoke(revoke objectivec.IObject)
}

// BKHIDIncomingServiceConnectionDelegateObject wraps an existing Objective-C object that conforms to the BKHIDIncomingServiceConnectionDelegate protocol.
type BKHIDIncomingServiceConnectionDelegateObject struct {
	objectivec.Object
}

func (o BKHIDIncomingServiceConnectionDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// BKHIDIncomingServiceConnectionDelegateObjectFromID constructs a [BKHIDIncomingServiceConnectionDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func BKHIDIncomingServiceConnectionDelegateObjectFromID(id objc.ID) BKHIDIncomingServiceConnectionDelegateObject {
	return BKHIDIncomingServiceConnectionDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o BKHIDIncomingServiceConnectionDelegateObject) IncomingServiceConnectionDidRevoke(revoke objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("incomingServiceConnectionDidRevoke:"), revoke)
}

// BKHIDIncomingServiceConnectionDelegateConfig holds optional typed callbacks for [BKHIDIncomingServiceConnectionDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type BKHIDIncomingServiceConnectionDelegateConfig struct {

	// Other Methods
	IncomingServiceConnectionDidRevoke func(revoke objectivec.IObject)
}

// NewBKHIDIncomingServiceConnectionDelegate creates an Objective-C object implementing the [BKHIDIncomingServiceConnectionDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [BKHIDIncomingServiceConnectionDelegateObject] satisfies the [BKHIDIncomingServiceConnectionDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewBKHIDIncomingServiceConnectionDelegate(config BKHIDIncomingServiceConnectionDelegateConfig) BKHIDIncomingServiceConnectionDelegateObject {
	instance, err := delegateClassBKHIDIncomingServiceConnectionDelegate.New(&config, []bool{
		config.IncomingServiceConnectionDidRevoke != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewBKHIDIncomingServiceConnectionDelegate: %v", err))
	}
	return BKHIDIncomingServiceConnectionDelegateObjectFromID(instance)
}

// delegateClassBKHIDIncomingServiceConnectionDelegate holds the Objective-C classes behind
// [NewBKHIDIncomingServiceConnectionDelegate]. Its methods are shared by every object and find the
// object's [BKHIDIncomingServiceConnectionDelegateConfig] with [objc.DelegateConfig].
var delegateClassBKHIDIncomingServiceConnectionDelegate = objc.NewDelegateClass("BKHIDIncomingServiceConnectionDelegate",
	objc.DelegateMethod{
		Selector: "incomingServiceConnectionDidRevoke:",
		Fn: func(self objc.ID, _cmd objc.SEL, revokeID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*BKHIDIncomingServiceConnectionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.IncomingServiceConnectionDidRevoke == nil {
				return
			}
			fn := _delegateConfig.IncomingServiceConnectionDidRevoke
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("BKHIDIncomingServiceConnectionDelegate", "incomingServiceConnectionDidRevoke:")
				}
			}()
			revoke := objectivec.ObjectFromID(revokeID)
			fn(revoke)
			_delegateDone = true
		},
	},
)
