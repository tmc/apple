// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// WMWindowDelegate protocol.
type WMWindowDelegate interface {
	objectivec.IObject

	// WindowDidUpdateWithChangedProperties protocol.
	WindowDidUpdateWithChangedProperties(window objectivec.IObject, properties uint64)

	// WindowDidUpdateWithChangedServerProperties protocol.
	WindowDidUpdateWithChangedServerProperties(window objectivec.IObject, properties uint64)
}

// WMWindowDelegateObject wraps an existing Objective-C object that conforms to the WMWindowDelegate protocol.
type WMWindowDelegateObject struct {
	objectivec.Object
}

func (o WMWindowDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// WMWindowDelegateObjectFromID constructs a [WMWindowDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WMWindowDelegateObjectFromID(id objc.ID) WMWindowDelegateObject {
	return WMWindowDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o WMWindowDelegateObject) WindowDidUpdateWithChangedProperties(window objectivec.IObject, properties uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("window:didUpdateWithChangedProperties:"), window, properties)
}
func (o WMWindowDelegateObject) WindowDidUpdateWithChangedServerProperties(window objectivec.IObject, properties uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("window:didUpdateWithChangedServerProperties:"), window, properties)
}

// WMWindowDelegateConfig holds optional typed callbacks for [WMWindowDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type WMWindowDelegateConfig struct {

	// Other Methods
	WindowDidUpdateWithChangedProperties       func(window objectivec.IObject, properties uint64)
	WindowDidUpdateWithChangedServerProperties func(window objectivec.IObject, properties uint64)
}

// NewWMWindowDelegate creates an Objective-C object implementing the [WMWindowDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [WMWindowDelegateObject] satisfies the [WMWindowDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewWMWindowDelegate(config WMWindowDelegateConfig) WMWindowDelegateObject {
	instance, err := delegateClassWMWindowDelegate.New(&config, []bool{
		config.WindowDidUpdateWithChangedProperties != nil,
		config.WindowDidUpdateWithChangedServerProperties != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewWMWindowDelegate: %v", err))
	}
	return WMWindowDelegateObjectFromID(instance)
}

// delegateClassWMWindowDelegate holds the Objective-C classes behind
// [NewWMWindowDelegate]. Its methods are shared by every object and find the
// object's [WMWindowDelegateConfig] with [objc.DelegateConfig].
var delegateClassWMWindowDelegate = objc.NewDelegateClass("WMWindowDelegate",
	objc.DelegateMethod{
		Selector: "window:didUpdateWithChangedProperties:",
		Fn: func(self objc.ID, _cmd objc.SEL, windowID objc.ID, properties uint64) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WMWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WindowDidUpdateWithChangedProperties == nil {
				return
			}
			fn := _delegateConfig.WindowDidUpdateWithChangedProperties
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WMWindowDelegate", "window:didUpdateWithChangedProperties:")
				}
			}()
			window := objectivec.ObjectFromID(windowID)
			fn(window, properties)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "window:didUpdateWithChangedServerProperties:",
		Fn: func(self objc.ID, _cmd objc.SEL, windowID objc.ID, properties uint64) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WMWindowDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WindowDidUpdateWithChangedServerProperties == nil {
				return
			}
			fn := _delegateConfig.WindowDidUpdateWithChangedServerProperties
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WMWindowDelegate", "window:didUpdateWithChangedServerProperties:")
				}
			}()
			window := objectivec.ObjectFromID(windowID)
			fn(window, properties)
			_delegateDone = true
		},
	},
)
