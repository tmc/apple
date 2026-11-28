// Code generated from Apple documentation for gpurawcounter. DO NOT EDIT.

package gpurawcounter

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GPURawCounterSourceTrigger protocol.
type GPURawCounterSourceTriggerProtocol interface {
	objectivec.IObject

	// Description protocol.
	Description() objectivec.IObject

	// Name protocol.
	Name() objectivec.IObject

	// Options protocol.
	Options() objectivec.IObject
}

// GPURawCounterSourceTriggerProtocolObject wraps an existing Objective-C object that conforms to the GPURawCounterSourceTriggerProtocol protocol.
type GPURawCounterSourceTriggerProtocolObject struct {
	objectivec.Object
}

func (o GPURawCounterSourceTriggerProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// GPURawCounterSourceTriggerProtocolObjectFromID constructs a [GPURawCounterSourceTriggerProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GPURawCounterSourceTriggerProtocolObjectFromID(id objc.ID) GPURawCounterSourceTriggerProtocolObject {
	return GPURawCounterSourceTriggerProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GPURawCounterSourceTriggerProtocolObject) Description() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("description"))
	return objectivec.Object{ID: rv}
}
func (o GPURawCounterSourceTriggerProtocolObject) Name() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("name"))
	return objectivec.Object{ID: rv}
}
func (o GPURawCounterSourceTriggerProtocolObject) Options() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("options"))
	return objectivec.Object{ID: rv}
}
