// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTConditionInducerServiceAPI protocol.
type DTConditionInducerServiceAPI interface {
	objectivec.IObject

	// AvailableConditionInducers protocol.
	AvailableConditionInducers() objectivec.IObject

	// DisableActiveCondition protocol.
	DisableActiveCondition() objectivec.IObject

	// DisableConditionWithIdentifier protocol.
	DisableConditionWithIdentifier(identifier objectivec.IObject) objectivec.IObject

	// EnableConditionWithIdentifierProfileIdentifier protocol.
	EnableConditionWithIdentifierProfileIdentifier(identifier objectivec.IObject, identifier2 objectivec.IObject) objectivec.IObject
}

// DTConditionInducerServiceAPIObject wraps an existing Objective-C object that conforms to the DTConditionInducerServiceAPI protocol.
type DTConditionInducerServiceAPIObject struct {
	objectivec.Object
}

func (o DTConditionInducerServiceAPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTConditionInducerServiceAPIObjectFromID constructs a [DTConditionInducerServiceAPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTConditionInducerServiceAPIObjectFromID(id objc.ID) DTConditionInducerServiceAPIObject {
	return DTConditionInducerServiceAPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTConditionInducerServiceAPIObject) AvailableConditionInducers() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("availableConditionInducers"))
	return objectivec.Object{ID: rv}
}
func (o DTConditionInducerServiceAPIObject) DisableActiveCondition() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("disableActiveCondition"))
	return objectivec.Object{ID: rv}
}
func (o DTConditionInducerServiceAPIObject) DisableConditionWithIdentifier(identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("disableConditionWithIdentifier:"), identifier)
	return objectivec.Object{ID: rv}
}
func (o DTConditionInducerServiceAPIObject) EnableConditionWithIdentifierProfileIdentifier(identifier objectivec.IObject, identifier2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("enableConditionWithIdentifier:profileIdentifier:"), identifier, identifier2)
	return objectivec.Object{ID: rv}
}
