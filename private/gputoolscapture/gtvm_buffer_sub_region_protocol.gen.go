// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTVMBufferSubRegion protocol.
type GTVMBufferSubRegion interface {
	objectivec.IObject

	// GTGPUToolsData protocol.
	GTGPUToolsData() objectivec.IObject
}

// GTVMBufferSubRegionObject wraps an existing Objective-C object that conforms to the GTVMBufferSubRegion protocol.
type GTVMBufferSubRegionObject struct {
	objectivec.Object
}

func (o GTVMBufferSubRegionObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTVMBufferSubRegionObjectFromID constructs a [GTVMBufferSubRegionObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTVMBufferSubRegionObjectFromID(id objc.ID) GTVMBufferSubRegionObject {
	return GTVMBufferSubRegionObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTVMBufferSubRegionObject) GTGPUToolsData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("GTGPUToolsData"))
	return objectivec.Object{ID: rv}
}
