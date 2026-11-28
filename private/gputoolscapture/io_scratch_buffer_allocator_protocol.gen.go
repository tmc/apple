// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLIOScratchBufferAllocator protocol.
type MTLIOScratchBufferAllocator interface {
	objectivec.IObject

	// NewScratchBufferWithMinimumSize protocol.
	NewScratchBufferWithMinimumSize(size uint64) objectivec.IObject
}

// MTLIOScratchBufferAllocatorObject wraps an existing Objective-C object that conforms to the MTLIOScratchBufferAllocator protocol.
type MTLIOScratchBufferAllocatorObject struct {
	objectivec.Object
}

func (o MTLIOScratchBufferAllocatorObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLIOScratchBufferAllocatorObjectFromID constructs a [MTLIOScratchBufferAllocatorObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLIOScratchBufferAllocatorObjectFromID(id objc.ID) MTLIOScratchBufferAllocatorObject {
	return MTLIOScratchBufferAllocatorObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLIOScratchBufferAllocatorObject) NewScratchBufferWithMinimumSize(size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newScratchBufferWithMinimumSize:"), size)
	return objectivec.Object{ID: rv}
}
