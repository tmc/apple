// Code generated from Apple documentation for gpurawcounter. DO NOT EDIT.

package gpurawcounter

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GPURawCounter protocol.
type GPURawCounterProtocol interface {
	objectivec.IObject

	// CounterValueType protocol.
	CounterValueType() uint64

	// Description protocol.
	Description() objectivec.IObject

	// Name protocol.
	Name() objectivec.IObject

	// SubEventList protocol.
	SubEventList() objectivec.IObject
}

// GPURawCounterProtocolObject wraps an existing Objective-C object that conforms to the GPURawCounterProtocol protocol.
type GPURawCounterProtocolObject struct {
	objectivec.Object
}

func (o GPURawCounterProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// GPURawCounterProtocolObjectFromID constructs a [GPURawCounterProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GPURawCounterProtocolObjectFromID(id objc.ID) GPURawCounterProtocolObject {
	return GPURawCounterProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GPURawCounterProtocolObject) CounterValueType() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("counterValueType"))
	return rv
}
func (o GPURawCounterProtocolObject) Description() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("description"))
	return objectivec.Object{ID: rv}
}
func (o GPURawCounterProtocolObject) Name() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("name"))
	return objectivec.Object{ID: rv}
}
func (o GPURawCounterProtocolObject) SubEventList() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("subEventList"))
	return objectivec.Object{ID: rv}
}
