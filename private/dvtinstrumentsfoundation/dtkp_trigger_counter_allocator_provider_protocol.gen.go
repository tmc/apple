// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTKPTriggerCounterAllocatorProvider protocol.
type DTKPTriggerCounterAllocatorProvider interface {
	objectivec.IObject

	// CounterAllocator protocol.
	CounterAllocator() objectivec.IObject

	// QueryCounterAllocator protocol.
	QueryCounterAllocator() objectivec.IObject
}

// DTKPTriggerCounterAllocatorProviderObject wraps an existing Objective-C object that conforms to the DTKPTriggerCounterAllocatorProvider protocol.
type DTKPTriggerCounterAllocatorProviderObject struct {
	objectivec.Object
}

func (o DTKPTriggerCounterAllocatorProviderObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTKPTriggerCounterAllocatorProviderObjectFromID constructs a [DTKPTriggerCounterAllocatorProviderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTKPTriggerCounterAllocatorProviderObjectFromID(id objc.ID) DTKPTriggerCounterAllocatorProviderObject {
	return DTKPTriggerCounterAllocatorProviderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTKPTriggerCounterAllocatorProviderObject) CounterAllocator() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("counterAllocator"))
	return objectivec.Object{ID: rv}
}
func (o DTKPTriggerCounterAllocatorProviderObject) QueryCounterAllocator() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("queryCounterAllocator"))
	return objectivec.Object{ID: rv}
}
