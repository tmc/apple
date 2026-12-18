// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// PLActivityCriterionDelegate protocol.
type PLActivityCriterionDelegate interface {
	objectivec.IObject

	// DidChangeCriterion protocol.
	DidChangeCriterion(criterion objectivec.IObject)

	// LastCompletedDate protocol.
	LastCompletedDate() objectivec.IObject
}

// PLActivityCriterionDelegateObject wraps an existing Objective-C object that conforms to the PLActivityCriterionDelegate protocol.
type PLActivityCriterionDelegateObject struct {
	objectivec.Object
}

func (o PLActivityCriterionDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// PLActivityCriterionDelegateObjectFromID constructs a [PLActivityCriterionDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func PLActivityCriterionDelegateObjectFromID(id objc.ID) PLActivityCriterionDelegateObject {
	return PLActivityCriterionDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o PLActivityCriterionDelegateObject) DidChangeCriterion(criterion objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("didChangeCriterion:"), criterion)
}
func (o PLActivityCriterionDelegateObject) LastCompletedDate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("lastCompletedDate"))
	return objectivec.Object{ID: rv}
}

// PLActivityCriterionDelegateConfig holds optional typed callbacks for [PLActivityCriterionDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type PLActivityCriterionDelegateConfig struct {

	// Other Methods
	DidChangeCriterion func(criterion objectivec.IObject)
}

// NewPLActivityCriterionDelegate creates an Objective-C object implementing the [PLActivityCriterionDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [PLActivityCriterionDelegateObject] satisfies the [PLActivityCriterionDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewPLActivityCriterionDelegate(config PLActivityCriterionDelegateConfig) PLActivityCriterionDelegateObject {
	instance, err := delegateClassPLActivityCriterionDelegate.New(&config, []bool{
		config.DidChangeCriterion != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewPLActivityCriterionDelegate: %v", err))
	}
	return PLActivityCriterionDelegateObjectFromID(instance)
}

// delegateClassPLActivityCriterionDelegate holds the Objective-C classes behind
// [NewPLActivityCriterionDelegate]. Its methods are shared by every object and find the
// object's [PLActivityCriterionDelegateConfig] with [objc.DelegateConfig].
var delegateClassPLActivityCriterionDelegate = objc.NewDelegateClass("PLActivityCriterionDelegate",
	objc.DelegateMethod{
		Selector: "didChangeCriterion:",
		Fn: func(self objc.ID, _cmd objc.SEL, criterionID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*PLActivityCriterionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidChangeCriterion == nil {
				return
			}
			fn := _delegateConfig.DidChangeCriterion
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("PLActivityCriterionDelegate", "didChangeCriterion:")
				}
			}()
			criterion := objectivec.ObjectFromID(criterionID)
			fn(criterion)
			_delegateDone = true
		},
	},
)
