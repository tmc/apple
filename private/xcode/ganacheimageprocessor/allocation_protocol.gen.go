// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLAllocation protocol.
type MTLAllocation interface {
	objectivec.IObject
}

// MTLAllocationObject wraps an existing Objective-C object that conforms to the MTLAllocation protocol.
type MTLAllocationObject struct {
	objectivec.Object
}

func (o MTLAllocationObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLAllocationObjectFromID constructs a [MTLAllocationObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLAllocationObjectFromID(id objc.ID) MTLAllocationObject {
	return MTLAllocationObject{
		Object: objectivec.ObjectFromID(id),
	}
}
