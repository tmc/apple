// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4ArgumentTableSPI protocol.
type MTL4ArgumentTableSPI interface {
	objectivec.IObject
}

// MTL4ArgumentTableSPIObject wraps an existing Objective-C object that conforms to the MTL4ArgumentTableSPI protocol.
type MTL4ArgumentTableSPIObject struct {
	objectivec.Object
}

func (o MTL4ArgumentTableSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4ArgumentTableSPIObjectFromID constructs a [MTL4ArgumentTableSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4ArgumentTableSPIObjectFromID(id objc.ID) MTL4ArgumentTableSPIObject {
	return MTL4ArgumentTableSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}
