// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLIOScratchBuffer protocol.
type MTLIOScratchBuffer interface {
	objectivec.IObject

	// Buffer protocol.
	Buffer() objectivec.IObject
}

// MTLIOScratchBufferObject wraps an existing Objective-C object that conforms to the MTLIOScratchBuffer protocol.
type MTLIOScratchBufferObject struct {
	objectivec.Object
}

func (o MTLIOScratchBufferObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLIOScratchBufferObjectFromID constructs a [MTLIOScratchBufferObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLIOScratchBufferObjectFromID(id objc.ID) MTLIOScratchBufferObject {
	return MTLIOScratchBufferObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLIOScratchBufferObject) Buffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("buffer"))
	return objectivec.Object{ID: rv}
}
