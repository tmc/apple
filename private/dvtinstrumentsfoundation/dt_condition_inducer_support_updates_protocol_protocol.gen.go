// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTConditionInducerSupportUpdatesProtocol protocol.
type DTConditionInducerSupportUpdatesProtocol interface {
	objectivec.IObject

	// ActiveConditionsDidStop protocol.
	ActiveConditionsDidStop()

	// ActiveConditionsWillStop protocol.
	ActiveConditionsWillStop()
}

// DTConditionInducerSupportUpdatesProtocolObject wraps an existing Objective-C object that conforms to the DTConditionInducerSupportUpdatesProtocol protocol.
type DTConditionInducerSupportUpdatesProtocolObject struct {
	objectivec.Object
}

func (o DTConditionInducerSupportUpdatesProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTConditionInducerSupportUpdatesProtocolObjectFromID constructs a [DTConditionInducerSupportUpdatesProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTConditionInducerSupportUpdatesProtocolObjectFromID(id objc.ID) DTConditionInducerSupportUpdatesProtocolObject {
	return DTConditionInducerSupportUpdatesProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTConditionInducerSupportUpdatesProtocolObject) ActiveConditionsDidStop() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("activeConditionsDidStop"))
}
func (o DTConditionInducerSupportUpdatesProtocolObject) ActiveConditionsWillStop() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("activeConditionsWillStop"))
}
