// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLHeap] class.
var (
	_CaptureMTLHeapClass     CaptureMTLHeapClass
	_CaptureMTLHeapClassOnce sync.Once
)

func getCaptureMTLHeapClass() CaptureMTLHeapClass {
	_CaptureMTLHeapClassOnce.Do(func() {
		_CaptureMTLHeapClass = CaptureMTLHeapClass{class: objc.GetClass("CaptureMTLHeap")}
	})
	return _CaptureMTLHeapClass
}

// GetCaptureMTLHeapClass returns the class object for CaptureMTLHeap.
func GetCaptureMTLHeapClass() CaptureMTLHeapClass {
	return getCaptureMTLHeapClass()
}

type CaptureMTLHeapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLHeapClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLHeapClass) Alloc() CaptureMTLHeap {
	rv := objc.SendIfResponds[CaptureMTLHeap](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLHeap.AccelerationStructures]
//   - [CaptureMTLHeap.AllocatedSize]
//   - [CaptureMTLHeap.Backbuffer]
//   - [CaptureMTLHeap.GetBaseObject]
//   - [CaptureMTLHeap.CaptureDevice]
//   - [CaptureMTLHeap.CpuCacheMode]
//   - [CaptureMTLHeap.CurrentAllocatedSize]
//   - [CaptureMTLHeap.Device]
//   - [CaptureMTLHeap.FormattedDescription]
//   - [CaptureMTLHeap.GpuAddress]
//   - [CaptureMTLHeap.HazardTrackingMode]
//   - [CaptureMTLHeap.Label]
//   - [CaptureMTLHeap.SetLabel]
//   - [CaptureMTLHeap.MaxAvailableSizeWithAlignment]
//   - [CaptureMTLHeap.MemoryPoolId]
//   - [CaptureMTLHeap.NewAccelerationStructureWithDescriptor]
//   - [CaptureMTLHeap.NewAccelerationStructureWithDescriptorOffset]
//   - [CaptureMTLHeap.NewAccelerationStructureWithSize]
//   - [CaptureMTLHeap.NewAccelerationStructureWithSizeOffset]
//   - [CaptureMTLHeap.NewAccelerationStructureWithSizeOffsetResourceIndex]
//   - [CaptureMTLHeap.NewAccelerationStructureWithSizeResourceIndex]
//   - [CaptureMTLHeap.NewBufferWithLengthOptions]
//   - [CaptureMTLHeap.NewBufferWithLengthOptionsOffset]
//   - [CaptureMTLHeap.NewTextureWithDescriptor]
//   - [CaptureMTLHeap.NewTextureWithDescriptorOffset]
//   - [CaptureMTLHeap.OriginalObject]
//   - [CaptureMTLHeap.ProtectionOptions]
//   - [CaptureMTLHeap.ResourceOptions]
//   - [CaptureMTLHeap.SetPurgeableState]
//   - [CaptureMTLHeap.Size]
//   - [CaptureMTLHeap.StorageMode]
//   - [CaptureMTLHeap.StreamReference]
//   - [CaptureMTLHeap.Touch]
//   - [CaptureMTLHeap.TraceContext]
//   - [CaptureMTLHeap.TraceStream]
//   - [CaptureMTLHeap.Type]
//   - [CaptureMTLHeap.UnfilteredResourceOptions]
//   - [CaptureMTLHeap.UsedSize]
//   - [CaptureMTLHeap.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLHeap.DebugDescription]
//   - [CaptureMTLHeap.Description]
//   - [CaptureMTLHeap.Hash]
//   - [CaptureMTLHeap.Superclass]
type CaptureMTLHeap struct {
	objectivec.Object
}

// CaptureMTLHeapFromID constructs a [CaptureMTLHeap] from an objc.ID.
func CaptureMTLHeapFromID(id objc.ID) CaptureMTLHeap {
	return CaptureMTLHeap{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLHeap implements ICaptureMTLHeap.
var _ ICaptureMTLHeap = CaptureMTLHeap{}

// An interface definition for the [CaptureMTLHeap] class.
//
// # Methods
//
//   - [ICaptureMTLHeap.AccelerationStructures]
//   - [ICaptureMTLHeap.AllocatedSize]
//   - [ICaptureMTLHeap.Backbuffer]
//   - [ICaptureMTLHeap.GetBaseObject]
//   - [ICaptureMTLHeap.CaptureDevice]
//   - [ICaptureMTLHeap.CpuCacheMode]
//   - [ICaptureMTLHeap.CurrentAllocatedSize]
//   - [ICaptureMTLHeap.Device]
//   - [ICaptureMTLHeap.FormattedDescription]
//   - [ICaptureMTLHeap.GpuAddress]
//   - [ICaptureMTLHeap.HazardTrackingMode]
//   - [ICaptureMTLHeap.Label]
//   - [ICaptureMTLHeap.SetLabel]
//   - [ICaptureMTLHeap.MaxAvailableSizeWithAlignment]
//   - [ICaptureMTLHeap.MemoryPoolId]
//   - [ICaptureMTLHeap.NewAccelerationStructureWithDescriptor]
//   - [ICaptureMTLHeap.NewAccelerationStructureWithDescriptorOffset]
//   - [ICaptureMTLHeap.NewAccelerationStructureWithSize]
//   - [ICaptureMTLHeap.NewAccelerationStructureWithSizeOffset]
//   - [ICaptureMTLHeap.NewAccelerationStructureWithSizeOffsetResourceIndex]
//   - [ICaptureMTLHeap.NewAccelerationStructureWithSizeResourceIndex]
//   - [ICaptureMTLHeap.NewBufferWithLengthOptions]
//   - [ICaptureMTLHeap.NewBufferWithLengthOptionsOffset]
//   - [ICaptureMTLHeap.NewTextureWithDescriptor]
//   - [ICaptureMTLHeap.NewTextureWithDescriptorOffset]
//   - [ICaptureMTLHeap.OriginalObject]
//   - [ICaptureMTLHeap.ProtectionOptions]
//   - [ICaptureMTLHeap.ResourceOptions]
//   - [ICaptureMTLHeap.SetPurgeableState]
//   - [ICaptureMTLHeap.Size]
//   - [ICaptureMTLHeap.StorageMode]
//   - [ICaptureMTLHeap.StreamReference]
//   - [ICaptureMTLHeap.Touch]
//   - [ICaptureMTLHeap.TraceContext]
//   - [ICaptureMTLHeap.TraceStream]
//   - [ICaptureMTLHeap.Type]
//   - [ICaptureMTLHeap.UnfilteredResourceOptions]
//   - [ICaptureMTLHeap.UsedSize]
//   - [ICaptureMTLHeap.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLHeap.DebugDescription]
//   - [ICaptureMTLHeap.Description]
//   - [ICaptureMTLHeap.Hash]
//   - [ICaptureMTLHeap.Superclass]
type ICaptureMTLHeap interface {
	objectivec.IObject

	// Topic: Methods

	AccelerationStructures() foundation.INSDictionary
	AllocatedSize() uint64
	Backbuffer() unsafe.Pointer
	GetBaseObject() unsafe.Pointer
	CaptureDevice() ICaptureMTLDevice
	CpuCacheMode() uint64
	CurrentAllocatedSize() uint64
	Device() unsafe.Pointer
	FormattedDescription(description uint64) objectivec.IObject
	GpuAddress() uint64
	HazardTrackingMode() uint64
	Label() string
	SetLabel(value string)
	MaxAvailableSizeWithAlignment(alignment uint64) uint64
	MemoryPoolId() uint64
	NewAccelerationStructureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewAccelerationStructureWithDescriptorOffset(descriptor objectivec.IObject, offset uint64) objectivec.IObject
	NewAccelerationStructureWithSize(size uint64) objectivec.IObject
	NewAccelerationStructureWithSizeOffset(size uint64, offset uint64) objectivec.IObject
	NewAccelerationStructureWithSizeOffsetResourceIndex(size uint64, offset uint64, index uint64) objectivec.IObject
	NewAccelerationStructureWithSizeResourceIndex(size uint64, index uint64) objectivec.IObject
	NewBufferWithLengthOptions(length uint64, options uint64) objectivec.IObject
	NewBufferWithLengthOptionsOffset(length uint64, options uint64, offset uint64) objectivec.IObject
	NewTextureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewTextureWithDescriptorOffset(descriptor objectivec.IObject, offset uint64) objectivec.IObject
	OriginalObject() objectivec.IObject
	ProtectionOptions() uint64
	ResourceOptions() uint64
	SetPurgeableState(state uint64) uint64
	Size() uint64
	StorageMode() uint64
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	Type() int64
	UnfilteredResourceOptions() uint64
	UsedSize() uint64
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLHeap
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLHeap) Init() CaptureMTLHeap {
	rv := objc.SendIfResponds[CaptureMTLHeap](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLHeap) Autorelease() CaptureMTLHeap {
	rv := objc.SendIfResponds[CaptureMTLHeap](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLHeap creates a new CaptureMTLHeap instance.
func NewCaptureMTLHeap() CaptureMTLHeap {
	class := getCaptureMTLHeapClass()
	rv := objc.SendIfResponds[CaptureMTLHeap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLHeapWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLHeap {
	instance := getCaptureMTLHeapClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLHeap{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLHeapFromID(rv)
}

func (c CaptureMTLHeap) FormattedDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("formattedDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLHeap) GpuAddress() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("gpuAddress"))
	return rv
}
func (c CaptureMTLHeap) MaxAvailableSizeWithAlignment(alignment uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxAvailableSizeWithAlignment:"), alignment)
	return rv
}
func (c CaptureMTLHeap) MemoryPoolId() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("memoryPoolId"))
	return rv
}
func (c CaptureMTLHeap) NewAccelerationStructureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newAccelerationStructureWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLHeap) NewAccelerationStructureWithDescriptorOffset(descriptor objectivec.IObject, offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newAccelerationStructureWithDescriptor:offset:"), descriptor, offset)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLHeap) NewAccelerationStructureWithSize(size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newAccelerationStructureWithSize:"), size)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLHeap) NewAccelerationStructureWithSizeOffset(size uint64, offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newAccelerationStructureWithSize:offset:"), size, offset)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLHeap) NewAccelerationStructureWithSizeOffsetResourceIndex(size uint64, offset uint64, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newAccelerationStructureWithSize:offset:resourceIndex:"), size, offset, index)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLHeap) NewAccelerationStructureWithSizeResourceIndex(size uint64, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newAccelerationStructureWithSize:resourceIndex:"), size, index)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLHeap) NewBufferWithLengthOptions(length uint64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newBufferWithLength:options:"), length, options)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLHeap) NewBufferWithLengthOptionsOffset(length uint64, options uint64, offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newBufferWithLength:options:offset:"), length, options, offset)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLHeap) NewTextureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTextureWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLHeap) NewTextureWithDescriptorOffset(descriptor objectivec.IObject, offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTextureWithDescriptor:offset:"), descriptor, offset)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLHeap) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLHeap) ProtectionOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("protectionOptions"))
	return rv
}
func (c CaptureMTLHeap) SetPurgeableState(state uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("setPurgeableState:"), state)
	return rv
}
func (c CaptureMTLHeap) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLHeap) UnfilteredResourceOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("unfilteredResourceOptions"))
	return rv
}
func (c CaptureMTLHeap) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLHeap {
	rv := objc.SendIfResponds[CaptureMTLHeap](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLHeap) AccelerationStructures() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("accelerationStructures"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (c CaptureMTLHeap) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocatedSize"))
	return rv
}
func (c CaptureMTLHeap) Backbuffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("backbuffer"))
	return rv
}
func (c CaptureMTLHeap) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLHeap) CaptureDevice() ICaptureMTLDevice {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("captureDevice"))
	return CaptureMTLDeviceFromID(objc.ID(rv))
}
func (c CaptureMTLHeap) CpuCacheMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("cpuCacheMode"))
	return rv
}
func (c CaptureMTLHeap) CurrentAllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("currentAllocatedSize"))
	return rv
}
func (c CaptureMTLHeap) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLHeap) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLHeap) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLHeap) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLHeap) HazardTrackingMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hazardTrackingMode"))
	return rv
}
func (c CaptureMTLHeap) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLHeap) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLHeap) ResourceOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceOptions"))
	return rv
}
func (c CaptureMTLHeap) Size() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("size"))
	return rv
}
func (c CaptureMTLHeap) StorageMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("storageMode"))
	return rv
}
func (c CaptureMTLHeap) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLHeap) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLHeap) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLHeap) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
func (c CaptureMTLHeap) Type() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("type"))
	return rv
}
func (c CaptureMTLHeap) UsedSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("usedSize"))
	return rv
}
