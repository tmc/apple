// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLTextureViewPool protocol.
type MTLTextureViewPool interface {
	objectivec.IObject

	// SetTextureViewAtIndex protocol.
	SetTextureViewAtIndex(view objectivec.IObject, index uint64) metal.MTLResourceID

	// SetTextureViewDescriptorAtIndex protocol.
	SetTextureViewDescriptorAtIndex(view objectivec.IObject, descriptor objectivec.IObject, index uint64) metal.MTLResourceID

	// SetTextureViewFromBufferDescriptorOffsetBytesPerRowAtIndex protocol.
	SetTextureViewFromBufferDescriptorOffsetBytesPerRowAtIndex(buffer objectivec.IObject, descriptor objectivec.IObject, offset uint64, row uint64, index uint64) metal.MTLResourceID
}

// MTLTextureViewPoolObject wraps an existing Objective-C object that conforms to the MTLTextureViewPool protocol.
type MTLTextureViewPoolObject struct {
	objectivec.Object
}

func (o MTLTextureViewPoolObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLTextureViewPoolObjectFromID constructs a [MTLTextureViewPoolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLTextureViewPoolObjectFromID(id objc.ID) MTLTextureViewPoolObject {
	return MTLTextureViewPoolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLTextureViewPoolObject) SetTextureViewAtIndex(view objectivec.IObject, index uint64) metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](o.ID, objc.Sel("setTextureView:atIndex:"), view, index)
	return rv
}
func (o MTLTextureViewPoolObject) SetTextureViewDescriptorAtIndex(view objectivec.IObject, descriptor objectivec.IObject, index uint64) metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](o.ID, objc.Sel("setTextureView:descriptor:atIndex:"), view, descriptor, index)
	return rv
}
func (o MTLTextureViewPoolObject) SetTextureViewFromBufferDescriptorOffsetBytesPerRowAtIndex(buffer objectivec.IObject, descriptor objectivec.IObject, offset uint64, row uint64, index uint64) metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](o.ID, objc.Sel("setTextureViewFromBuffer:descriptor:offset:bytesPerRow:atIndex:"), buffer, descriptor, offset, row, index)
	return rv
}
