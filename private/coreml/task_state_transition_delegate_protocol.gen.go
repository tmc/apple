// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// SPI: undocumented; may change or disappear between OS releases.
//
// MLTaskStateTransitionDelegate protocol.
type MLTaskStateTransitionDelegate interface {
	objectivec.IObject

	// OnCancellation protocol.
	OnCancellation()

	// OnCompletionWithTaskContext protocol.
	OnCompletionWithTaskContext(context objectivec.IObject)

	// OnFailureWithTaskContext protocol.
	OnFailureWithTaskContext(context objectivec.IObject)

	// OnResumptionWithTaskContext protocol.
	OnResumptionWithTaskContext(context objectivec.IObject)

	// OnSuspensionWithTaskContext protocol.
	OnSuspensionWithTaskContext(context objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLTaskStateTransitionDelegateObject wraps an existing Objective-C object that conforms to the MLTaskStateTransitionDelegate protocol.
type MLTaskStateTransitionDelegateObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLTaskStateTransitionDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLTaskStateTransitionDelegateObjectFromID constructs a [MLTaskStateTransitionDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLTaskStateTransitionDelegateObjectFromID(id objc.ID) MLTaskStateTransitionDelegateObject {
	return MLTaskStateTransitionDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLTaskStateTransitionDelegateObject) OnCancellation() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("onCancellation"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLTaskStateTransitionDelegateObject) OnCompletionWithTaskContext(context objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("onCompletionWithTaskContext:"), context)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLTaskStateTransitionDelegateObject) OnFailureWithTaskContext(context objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("onFailureWithTaskContext:"), context)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLTaskStateTransitionDelegateObject) OnResumptionWithTaskContext(context objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("onResumptionWithTaskContext:"), context)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLTaskStateTransitionDelegateObject) OnSuspensionWithTaskContext(context objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("onSuspensionWithTaskContext:"), context)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLTaskStateTransitionDelegateConfig holds optional typed callbacks for [MLTaskStateTransitionDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type MLTaskStateTransitionDelegateConfig struct {

	// Other Methods
	OnCancellation              func()
	OnCompletionWithTaskContext func(context objectivec.IObject)
	OnFailureWithTaskContext    func(context objectivec.IObject)
	OnResumptionWithTaskContext func(context objectivec.IObject)
	OnSuspensionWithTaskContext func(context objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLTaskStateTransitionDelegate creates an Objective-C object implementing the [MLTaskStateTransitionDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [MLTaskStateTransitionDelegateObject] satisfies the [MLTaskStateTransitionDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewMLTaskStateTransitionDelegate(config MLTaskStateTransitionDelegateConfig) MLTaskStateTransitionDelegateObject {
	instance, err := delegateClassMLTaskStateTransitionDelegate.New(&config, []bool{
		config.OnCancellation != nil,
		config.OnCompletionWithTaskContext != nil,
		config.OnFailureWithTaskContext != nil,
		config.OnResumptionWithTaskContext != nil,
		config.OnSuspensionWithTaskContext != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewMLTaskStateTransitionDelegate: %v", err))
	}
	return MLTaskStateTransitionDelegateObjectFromID(instance)
}

// delegateClassMLTaskStateTransitionDelegate holds the Objective-C classes behind
// [NewMLTaskStateTransitionDelegate]. Its methods are shared by every object and find the
// object's [MLTaskStateTransitionDelegateConfig] with [objc.DelegateConfig].
var delegateClassMLTaskStateTransitionDelegate = objc.NewDelegateClass("MLTaskStateTransitionDelegate",
	objc.DelegateMethod{
		Selector: "onCancellation",
		Fn: func(self objc.ID, _cmd objc.SEL) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MLTaskStateTransitionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.OnCancellation == nil {
				return
			}
			fn := _delegateConfig.OnCancellation
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MLTaskStateTransitionDelegate", "onCancellation")
				}
			}()
			fn()
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "onCompletionWithTaskContext:",
		Fn: func(self objc.ID, _cmd objc.SEL, contextID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MLTaskStateTransitionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.OnCompletionWithTaskContext == nil {
				return
			}
			fn := _delegateConfig.OnCompletionWithTaskContext
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MLTaskStateTransitionDelegate", "onCompletionWithTaskContext:")
				}
			}()
			context := objectivec.ObjectFromID(contextID)
			fn(context)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "onFailureWithTaskContext:",
		Fn: func(self objc.ID, _cmd objc.SEL, contextID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MLTaskStateTransitionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.OnFailureWithTaskContext == nil {
				return
			}
			fn := _delegateConfig.OnFailureWithTaskContext
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MLTaskStateTransitionDelegate", "onFailureWithTaskContext:")
				}
			}()
			context := objectivec.ObjectFromID(contextID)
			fn(context)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "onResumptionWithTaskContext:",
		Fn: func(self objc.ID, _cmd objc.SEL, contextID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MLTaskStateTransitionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.OnResumptionWithTaskContext == nil {
				return
			}
			fn := _delegateConfig.OnResumptionWithTaskContext
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MLTaskStateTransitionDelegate", "onResumptionWithTaskContext:")
				}
			}()
			context := objectivec.ObjectFromID(contextID)
			fn(context)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "onSuspensionWithTaskContext:",
		Fn: func(self objc.ID, _cmd objc.SEL, contextID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MLTaskStateTransitionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.OnSuspensionWithTaskContext == nil {
				return
			}
			fn := _delegateConfig.OnSuspensionWithTaskContext
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MLTaskStateTransitionDelegate", "onSuspensionWithTaskContext:")
				}
			}()
			context := objectivec.ObjectFromID(contextID)
			fn(context)
			_delegateDone = true
		},
	},
)
