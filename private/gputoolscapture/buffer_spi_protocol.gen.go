// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLBufferSPI protocol.
type MTLBufferSPI interface {
	objectivec.IObject

	// _aneIOSurface protocol.
	_aneIOSurface() iosurface.IOSurfaceRef

	// DetachBacking protocol.
	DetachBacking() bool

	// DidModifyRange protocol.
	DidModifyRange(range_ foundation.NSRange)

	// Iosurface protocol.
	Iosurface() iosurface.IOSurfaceRef

	// NewLinearTextureWithDescriptorOffsetBytesPerRowBytesPerImage protocol.
	NewLinearTextureWithDescriptorOffsetBytesPerRowBytesPerImage(descriptor objectivec.IObject, offset uint64, row uint64, image uint64) objectivec.IObject

	// NewTiledTextureWithDescriptorOffsetBytesPerRow protocol.
	NewTiledTextureWithDescriptorOffsetBytesPerRow(descriptor objectivec.IObject, offset uint64, row uint64) objectivec.IObject

	// ParentGPUAddress protocol.
	ParentGPUAddress() uint64

	// ParentGPUSize protocol.
	ParentGPUSize() uint64

	// ReplaceBackingWithBytesNoCopyLengthDeallocator protocol.
	ReplaceBackingWithBytesNoCopyLengthDeallocator(copy_ unsafe.Pointer, length uint64, deallocator UnsafePointerUint64Handler) bool

	// ReplaceBackingWithRangesReadOnly protocol.
	ReplaceBackingWithRangesReadOnly(ranges objectivec.IObject, only bool) bool

	// ResourceIndex protocol.
	ResourceIndex() uint64

	// SetParentGPUAddress protocol.
	SetParentGPUAddress(gPUAddress uint64)

	// SetParentGPUSize protocol.
	SetParentGPUSize(gPUSize uint64)
}

// MTLBufferSPIObject wraps an existing Objective-C object that conforms to the MTLBufferSPI protocol.
type MTLBufferSPIObject struct {
	objectivec.Object
}

func (o MTLBufferSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLBufferSPIObjectFromID constructs a [MTLBufferSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLBufferSPIObjectFromID(id objc.ID) MTLBufferSPIObject {
	return MTLBufferSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLBufferSPIObject) _aneIOSurface() iosurface.IOSurfaceRef {
	rv := objc.SendIfResponds[iosurface.IOSurfaceRef](o.ID, objc.Sel("_aneIOSurface"))
	return rv
}
func (o MTLBufferSPIObject) DetachBacking() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("detachBacking"))
	return rv
}
func (o MTLBufferSPIObject) DidModifyRange(range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("didModifyRange:"), range_)
}
func (o MTLBufferSPIObject) Iosurface() iosurface.IOSurfaceRef {
	rv := objc.SendIfResponds[iosurface.IOSurfaceRef](o.ID, objc.Sel("iosurface"))
	return rv
}
func (o MTLBufferSPIObject) NewLinearTextureWithDescriptorOffsetBytesPerRowBytesPerImage(descriptor objectivec.IObject, offset uint64, row uint64, image uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newLinearTextureWithDescriptor:offset:bytesPerRow:bytesPerImage:"), descriptor, offset, row, image)
	return objectivec.Object{ID: rv}
}
func (o MTLBufferSPIObject) NewTiledTextureWithDescriptorOffsetBytesPerRow(descriptor objectivec.IObject, offset uint64, row uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTiledTextureWithDescriptor:offset:bytesPerRow:"), descriptor, offset, row)
	return objectivec.Object{ID: rv}
}
func (o MTLBufferSPIObject) ParentGPUAddress() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("parentGPUAddress"))
	return rv
}
func (o MTLBufferSPIObject) ParentGPUSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("parentGPUSize"))
	return rv
}

var _mtlbufferspiobject_replacebackingwithbytesnocopy_length_deallocator_p2_key byte

func (o MTLBufferSPIObject) ReplaceBackingWithBytesNoCopyLengthDeallocator(copy_ unsafe.Pointer, length uint64, deallocator UnsafePointerUint64Handler) bool {
	_block2, _cleanup2 := NewUnsafePointerUint64Block(deallocator)
	defer _cleanup2()
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("replaceBackingWithBytesNoCopy:length:deallocator:"), copy_, length, objc.ID(_block2))
	objc.AssociateBlockWithReceiver(o.ID, &_mtlbufferspiobject_replacebackingwithbytesnocopy_length_deallocator_p2_key, objc.Block(_block2))
	return rv
}
func (o MTLBufferSPIObject) ReplaceBackingWithRangesReadOnly(ranges objectivec.IObject, only bool) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("replaceBackingWithRanges:readOnly:"), ranges, only)
	return rv
}
func (o MTLBufferSPIObject) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("resourceIndex"))
	return rv
}
func (o MTLBufferSPIObject) SetParentGPUAddress(gPUAddress uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setParentGPUAddress:"), gPUAddress)
}
func (o MTLBufferSPIObject) SetParentGPUSize(gPUSize uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setParentGPUSize:"), gPUSize)
}
