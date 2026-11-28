// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLHeap protocol.
type MTLHeap interface {
	objectivec.IObject

	// CpuCacheMode protocol.
	CpuCacheMode() uint64

	// CurrentAllocatedSize protocol.
	CurrentAllocatedSize() uint64

	// Device protocol.
	Device() objectivec.IObject

	// HazardTrackingMode protocol.
	HazardTrackingMode() uint64

	// Label protocol.
	Label() objectivec.IObject

	// MaxAvailableSizeWithAlignment protocol.
	MaxAvailableSizeWithAlignment(alignment uint64) uint64

	// NewAccelerationStructureWithDescriptor protocol.
	NewAccelerationStructureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewAccelerationStructureWithDescriptorOffset protocol.
	NewAccelerationStructureWithDescriptorOffset(descriptor objectivec.IObject, offset uint64) objectivec.IObject

	// NewAccelerationStructureWithSize protocol.
	NewAccelerationStructureWithSize(size uint64) objectivec.IObject

	// NewAccelerationStructureWithSizeOffset protocol.
	NewAccelerationStructureWithSizeOffset(size uint64, offset uint64) objectivec.IObject

	// NewBufferWithLengthOptions protocol.
	NewBufferWithLengthOptions(length uint64, options uint64) objectivec.IObject

	// NewBufferWithLengthOptionsOffset protocol.
	NewBufferWithLengthOptionsOffset(length uint64, options uint64, offset uint64) objectivec.IObject

	// NewTextureWithDescriptor protocol.
	NewTextureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewTextureWithDescriptorOffset protocol.
	NewTextureWithDescriptorOffset(descriptor objectivec.IObject, offset uint64) objectivec.IObject

	// ResourceOptions protocol.
	ResourceOptions() uint64

	// SetLabel protocol.
	SetLabel(label objectivec.IObject)

	// SetPurgeableState protocol.
	SetPurgeableState(state uint64) uint64

	// Size protocol.
	Size() uint64

	// StorageMode protocol.
	StorageMode() uint64

	// Type protocol.
	Type() int64

	// UsedSize protocol.
	UsedSize() uint64
}

// MTLHeapObject wraps an existing Objective-C object that conforms to the MTLHeap protocol.
type MTLHeapObject struct {
	objectivec.Object
}

func (o MTLHeapObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLHeapObjectFromID constructs a [MTLHeapObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLHeapObjectFromID(id objc.ID) MTLHeapObject {
	return MTLHeapObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLHeapObject) CpuCacheMode() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("cpuCacheMode"))
	return rv
}
func (o MTLHeapObject) CurrentAllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("currentAllocatedSize"))
	return rv
}
func (o MTLHeapObject) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (o MTLHeapObject) HazardTrackingMode() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("hazardTrackingMode"))
	return rv
}
func (o MTLHeapObject) Label() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("label"))
	return objectivec.Object{ID: rv}
}
func (o MTLHeapObject) MaxAvailableSizeWithAlignment(alignment uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxAvailableSizeWithAlignment:"), alignment)
	return rv
}
func (o MTLHeapObject) NewAccelerationStructureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newAccelerationStructureWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLHeapObject) NewAccelerationStructureWithDescriptorOffset(descriptor objectivec.IObject, offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newAccelerationStructureWithDescriptor:offset:"), descriptor, offset)
	return objectivec.Object{ID: rv}
}
func (o MTLHeapObject) NewAccelerationStructureWithSize(size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newAccelerationStructureWithSize:"), size)
	return objectivec.Object{ID: rv}
}
func (o MTLHeapObject) NewAccelerationStructureWithSizeOffset(size uint64, offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newAccelerationStructureWithSize:offset:"), size, offset)
	return objectivec.Object{ID: rv}
}
func (o MTLHeapObject) NewBufferWithLengthOptions(length uint64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newBufferWithLength:options:"), length, options)
	return objectivec.Object{ID: rv}
}
func (o MTLHeapObject) NewBufferWithLengthOptionsOffset(length uint64, options uint64, offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newBufferWithLength:options:offset:"), length, options, offset)
	return objectivec.Object{ID: rv}
}
func (o MTLHeapObject) NewTextureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTextureWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLHeapObject) NewTextureWithDescriptorOffset(descriptor objectivec.IObject, offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTextureWithDescriptor:offset:"), descriptor, offset)
	return objectivec.Object{ID: rv}
}
func (o MTLHeapObject) ResourceOptions() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("resourceOptions"))
	return rv
}
func (o MTLHeapObject) SetLabel(label objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setLabel:"), label)
}
func (o MTLHeapObject) SetPurgeableState(state uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("setPurgeableState:"), state)
	return rv
}
func (o MTLHeapObject) Size() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("size"))
	return rv
}
func (o MTLHeapObject) StorageMode() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("storageMode"))
	return rv
}
func (o MTLHeapObject) Type() int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("type"))
	return rv
}
func (o MTLHeapObject) UsedSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("usedSize"))
	return rv
}
