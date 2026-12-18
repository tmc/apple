// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// GTAGX2BatchIdFilteredCounterDelegate protocol.
type GTAGX2BatchIdFilteredCounterDelegate interface {
	objectivec.IObject

	// StreamDataProcessorBatchIdFilteredCountersUpdatedObserverInfo protocol.
	StreamDataProcessorBatchIdFilteredCountersUpdatedObserverInfo(updated objectivec.IObject, info objectivec.IObject)
}

// GTAGX2BatchIdFilteredCounterDelegateObject wraps an existing Objective-C object that conforms to the GTAGX2BatchIdFilteredCounterDelegate protocol.
type GTAGX2BatchIdFilteredCounterDelegateObject struct {
	objectivec.Object
}

func (o GTAGX2BatchIdFilteredCounterDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTAGX2BatchIdFilteredCounterDelegateObjectFromID constructs a [GTAGX2BatchIdFilteredCounterDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTAGX2BatchIdFilteredCounterDelegateObjectFromID(id objc.ID) GTAGX2BatchIdFilteredCounterDelegateObject {
	return GTAGX2BatchIdFilteredCounterDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTAGX2BatchIdFilteredCounterDelegateObject) StreamDataProcessorBatchIdFilteredCountersUpdatedObserverInfo(updated objectivec.IObject, info objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("streamDataProcessorBatchIdFilteredCountersUpdated:observerInfo:"), updated, info)
}

// GTAGX2BatchIdFilteredCounterDelegateConfig holds optional typed callbacks for [GTAGX2BatchIdFilteredCounterDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type GTAGX2BatchIdFilteredCounterDelegateConfig struct {

	// Other Methods
	StreamDataProcessorBatchIdFilteredCountersUpdatedObserverInfo func(updated objectivec.IObject, info objectivec.IObject)
}

// NewGTAGX2BatchIdFilteredCounterDelegate creates an Objective-C object implementing the [GTAGX2BatchIdFilteredCounterDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [GTAGX2BatchIdFilteredCounterDelegateObject] satisfies the [GTAGX2BatchIdFilteredCounterDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewGTAGX2BatchIdFilteredCounterDelegate(config GTAGX2BatchIdFilteredCounterDelegateConfig) GTAGX2BatchIdFilteredCounterDelegateObject {
	instance, err := delegateClassGTAGX2BatchIdFilteredCounterDelegate.New(&config, []bool{
		config.StreamDataProcessorBatchIdFilteredCountersUpdatedObserverInfo != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewGTAGX2BatchIdFilteredCounterDelegate: %v", err))
	}
	return GTAGX2BatchIdFilteredCounterDelegateObjectFromID(instance)
}

// delegateClassGTAGX2BatchIdFilteredCounterDelegate holds the Objective-C classes behind
// [NewGTAGX2BatchIdFilteredCounterDelegate]. Its methods are shared by every object and find the
// object's [GTAGX2BatchIdFilteredCounterDelegateConfig] with [objc.DelegateConfig].
var delegateClassGTAGX2BatchIdFilteredCounterDelegate = objc.NewDelegateClass("GTAGX2BatchIdFilteredCounterDelegate",
	objc.DelegateMethod{
		Selector: "streamDataProcessorBatchIdFilteredCountersUpdated:observerInfo:",
		Fn: func(self objc.ID, _cmd objc.SEL, updatedID objc.ID, infoID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*GTAGX2BatchIdFilteredCounterDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.StreamDataProcessorBatchIdFilteredCountersUpdatedObserverInfo == nil {
				return
			}
			fn := _delegateConfig.StreamDataProcessorBatchIdFilteredCountersUpdatedObserverInfo
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("GTAGX2BatchIdFilteredCounterDelegate", "streamDataProcessorBatchIdFilteredCountersUpdated:observerInfo:")
				}
			}()
			updated := objectivec.ObjectFromID(updatedID)
			info := objectivec.ObjectFromID(infoID)
			fn(updated, info)
			_delegateDone = true
		},
	},
)
