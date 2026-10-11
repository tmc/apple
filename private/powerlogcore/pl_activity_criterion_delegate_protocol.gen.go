// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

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
