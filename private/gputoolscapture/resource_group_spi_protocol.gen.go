// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLResourceGroupSPI protocol.
type MTLResourceGroupSPI interface {
	objectivec.IObject

	// ContainsResource protocol.
	ContainsResource(resource objectivec.IObject) bool
}

// MTLResourceGroupSPIObject wraps an existing Objective-C object that conforms to the MTLResourceGroupSPI protocol.
type MTLResourceGroupSPIObject struct {
	objectivec.Object
}

func (o MTLResourceGroupSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLResourceGroupSPIObjectFromID constructs a [MTLResourceGroupSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLResourceGroupSPIObjectFromID(id objc.ID) MTLResourceGroupSPIObject {
	return MTLResourceGroupSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLResourceGroupSPIObject) ContainsResource(resource objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("containsResource:"), resource)
	return rv
}
