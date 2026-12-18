// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// DTTapServiceDelegate protocol.
type DTTapServiceDelegate interface {
	objectivec.IObject

	// CreateConfigWithPlist protocol.
	CreateConfigWithPlist(plist objectivec.IObject) objectivec.IObject

	// DidStop protocol.
	DidStop()

	// RegisterCapabilities protocol.
	RegisterCapabilities(capabilities objectivec.IObject)

	// RequiresExpiredPIDCacheForConfig protocol.
	RequiresExpiredPIDCacheForConfig(config objectivec.IObject) bool

	// WillStartWithConfig protocol.
	WillStartWithConfig(config objectivec.IObject) objectivec.IObject
}

// DTTapServiceDelegateObject wraps an existing Objective-C object that conforms to the DTTapServiceDelegate protocol.
type DTTapServiceDelegateObject struct {
	objectivec.Object
}

func (o DTTapServiceDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTTapServiceDelegateObjectFromID constructs a [DTTapServiceDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTTapServiceDelegateObjectFromID(id objc.ID) DTTapServiceDelegateObject {
	return DTTapServiceDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTTapServiceDelegateObject) CreateConfigWithPlist(plist objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("createConfigWithPlist:"), plist)
	return objectivec.Object{ID: rv}
}
func (o DTTapServiceDelegateObject) DidStop() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("didStop"))
}
func (o DTTapServiceDelegateObject) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("registerCapabilities:"), capabilities)
}
func (o DTTapServiceDelegateObject) RequiresExpiredPIDCacheForConfig(config objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("requiresExpiredPIDCacheForConfig:"), config)
	return rv
}
func (o DTTapServiceDelegateObject) WillStartWithConfig(config objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("willStartWithConfig:"), config)
	return objectivec.Object{ID: rv}
}

// DTTapServiceDelegateConfig holds optional typed callbacks for [DTTapServiceDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type DTTapServiceDelegateConfig struct {

	// Other Methods
	DidStop                          func()
	RegisterCapabilities             func(capabilities objectivec.IObject)
	RequiresExpiredPIDCacheForConfig func(config objectivec.IObject) bool
}

// NewDTTapServiceDelegate creates an Objective-C object implementing the [DTTapServiceDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [DTTapServiceDelegateObject] satisfies the [DTTapServiceDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewDTTapServiceDelegate(config DTTapServiceDelegateConfig) DTTapServiceDelegateObject {
	instance, err := delegateClassDTTapServiceDelegate.New(&config, []bool{
		config.DidStop != nil,
		config.RegisterCapabilities != nil,
		config.RequiresExpiredPIDCacheForConfig != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewDTTapServiceDelegate: %v", err))
	}
	return DTTapServiceDelegateObjectFromID(instance)
}

// delegateClassDTTapServiceDelegate holds the Objective-C classes behind
// [NewDTTapServiceDelegate]. Its methods are shared by every object and find the
// object's [DTTapServiceDelegateConfig] with [objc.DelegateConfig].
var delegateClassDTTapServiceDelegate = objc.NewDelegateClass("DTTapServiceDelegate",
	objc.DelegateMethod{
		Selector: "didStop",
		Fn: func(self objc.ID, _cmd objc.SEL) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DTTapServiceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidStop == nil {
				return
			}
			fn := _delegateConfig.DidStop
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DTTapServiceDelegate", "didStop")
				}
			}()
			fn()
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "registerCapabilities:",
		Fn: func(self objc.ID, _cmd objc.SEL, capabilitiesID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DTTapServiceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RegisterCapabilities == nil {
				return
			}
			fn := _delegateConfig.RegisterCapabilities
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DTTapServiceDelegate", "registerCapabilities:")
				}
			}()
			capabilities := objectivec.ObjectFromID(capabilitiesID)
			fn(capabilities)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "requiresExpiredPIDCacheForConfig:",
		Fn: func(self objc.ID, _cmd objc.SEL, configID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DTTapServiceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RequiresExpiredPIDCacheForConfig == nil {
				return
			}
			fn := _delegateConfig.RequiresExpiredPIDCacheForConfig
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DTTapServiceDelegate", "requiresExpiredPIDCacheForConfig:")
				}
			}()
			config := objectivec.ObjectFromID(configID)
			_delegateResult = fn(config)
			_delegateDone = true
			return _delegateResult
		},
	},
)
