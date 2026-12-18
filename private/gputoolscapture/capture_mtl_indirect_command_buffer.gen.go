// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLIndirectCommandBuffer] class.
var (
	_CaptureMTLIndirectCommandBufferClass     CaptureMTLIndirectCommandBufferClass
	_CaptureMTLIndirectCommandBufferClassOnce sync.Once
)

func getCaptureMTLIndirectCommandBufferClass() CaptureMTLIndirectCommandBufferClass {
	_CaptureMTLIndirectCommandBufferClassOnce.Do(func() {
		_CaptureMTLIndirectCommandBufferClass = CaptureMTLIndirectCommandBufferClass{class: objc.GetClass("CaptureMTLIndirectCommandBuffer")}
	})
	return _CaptureMTLIndirectCommandBufferClass
}

// GetCaptureMTLIndirectCommandBufferClass returns the class object for CaptureMTLIndirectCommandBuffer.
func GetCaptureMTLIndirectCommandBufferClass() CaptureMTLIndirectCommandBufferClass {
	return getCaptureMTLIndirectCommandBufferClass()
}

type CaptureMTLIndirectCommandBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLIndirectCommandBufferClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLIndirectCommandBufferClass) Alloc() CaptureMTLIndirectCommandBuffer {
	rv := objc.SendIfResponds[CaptureMTLIndirectCommandBuffer](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLIndirectCommandBuffer.AllocatedSize]
//   - [CaptureMTLIndirectCommandBuffer.AllocationID]
//   - [CaptureMTLIndirectCommandBuffer.GetBaseObject]
//   - [CaptureMTLIndirectCommandBuffer.CpuCacheMode]
//   - [CaptureMTLIndirectCommandBuffer.Device]
//   - [CaptureMTLIndirectCommandBuffer.DoesAliasAllResourcesCount]
//   - [CaptureMTLIndirectCommandBuffer.DoesAliasAnyResourcesCount]
//   - [CaptureMTLIndirectCommandBuffer.DoesAliasResource]
//   - [CaptureMTLIndirectCommandBuffer.GetHeaderHeaderSize]
//   - [CaptureMTLIndirectCommandBuffer.GpuAddress]
//   - [CaptureMTLIndirectCommandBuffer.GpuHandle]
//   - [CaptureMTLIndirectCommandBuffer.GpuResourceID]
//   - [CaptureMTLIndirectCommandBuffer.HazardTrackingMode]
//   - [CaptureMTLIndirectCommandBuffer.Heap]
//   - [CaptureMTLIndirectCommandBuffer.HeapOffset]
//   - [CaptureMTLIndirectCommandBuffer.IndirectComputeCommandAtIndex]
//   - [CaptureMTLIndirectCommandBuffer.IndirectRenderCommandAtIndex]
//   - [CaptureMTLIndirectCommandBuffer.IsAliasable]
//   - [CaptureMTLIndirectCommandBuffer.IsComplete]
//   - [CaptureMTLIndirectCommandBuffer.IsPurgeable]
//   - [CaptureMTLIndirectCommandBuffer.IsWriteComplete]
//   - [CaptureMTLIndirectCommandBuffer.Label]
//   - [CaptureMTLIndirectCommandBuffer.SetLabel]
//   - [CaptureMTLIndirectCommandBuffer.MakeAliasable]
//   - [CaptureMTLIndirectCommandBuffer.OriginalObject]
//   - [CaptureMTLIndirectCommandBuffer.ResetWithRange]
//   - [CaptureMTLIndirectCommandBuffer.ResourceIndex]
//   - [CaptureMTLIndirectCommandBuffer.ResourceOptions]
//   - [CaptureMTLIndirectCommandBuffer.ResponsibleProcess]
//   - [CaptureMTLIndirectCommandBuffer.SetResponsibleProcess]
//   - [CaptureMTLIndirectCommandBuffer.SetPurgeableState]
//   - [CaptureMTLIndirectCommandBuffer.Size]
//   - [CaptureMTLIndirectCommandBuffer.StorageMode]
//   - [CaptureMTLIndirectCommandBuffer.StreamReference]
//   - [CaptureMTLIndirectCommandBuffer.Touch]
//   - [CaptureMTLIndirectCommandBuffer.TraceContext]
//   - [CaptureMTLIndirectCommandBuffer.TraceStream]
//   - [CaptureMTLIndirectCommandBuffer.UnfilteredResourceOptions]
//   - [CaptureMTLIndirectCommandBuffer.UniqueIdentifier]
//   - [CaptureMTLIndirectCommandBuffer.WaitUntilComplete]
//   - [CaptureMTLIndirectCommandBuffer.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLIndirectCommandBuffer.DebugDescription]
//   - [CaptureMTLIndirectCommandBuffer.Description]
//   - [CaptureMTLIndirectCommandBuffer.Hash]
//   - [CaptureMTLIndirectCommandBuffer.Superclass]
type CaptureMTLIndirectCommandBuffer struct {
	objectivec.Object
}

// CaptureMTLIndirectCommandBufferFromID constructs a [CaptureMTLIndirectCommandBuffer] from an objc.ID.
func CaptureMTLIndirectCommandBufferFromID(id objc.ID) CaptureMTLIndirectCommandBuffer {
	return CaptureMTLIndirectCommandBuffer{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLIndirectCommandBuffer implements ICaptureMTLIndirectCommandBuffer.
var _ ICaptureMTLIndirectCommandBuffer = CaptureMTLIndirectCommandBuffer{}

// An interface definition for the [CaptureMTLIndirectCommandBuffer] class.
//
// # Methods
//
//   - [ICaptureMTLIndirectCommandBuffer.AllocatedSize]
//   - [ICaptureMTLIndirectCommandBuffer.AllocationID]
//   - [ICaptureMTLIndirectCommandBuffer.GetBaseObject]
//   - [ICaptureMTLIndirectCommandBuffer.CpuCacheMode]
//   - [ICaptureMTLIndirectCommandBuffer.Device]
//   - [ICaptureMTLIndirectCommandBuffer.DoesAliasAllResourcesCount]
//   - [ICaptureMTLIndirectCommandBuffer.DoesAliasAnyResourcesCount]
//   - [ICaptureMTLIndirectCommandBuffer.DoesAliasResource]
//   - [ICaptureMTLIndirectCommandBuffer.GetHeaderHeaderSize]
//   - [ICaptureMTLIndirectCommandBuffer.GpuAddress]
//   - [ICaptureMTLIndirectCommandBuffer.GpuHandle]
//   - [ICaptureMTLIndirectCommandBuffer.GpuResourceID]
//   - [ICaptureMTLIndirectCommandBuffer.HazardTrackingMode]
//   - [ICaptureMTLIndirectCommandBuffer.Heap]
//   - [ICaptureMTLIndirectCommandBuffer.HeapOffset]
//   - [ICaptureMTLIndirectCommandBuffer.IndirectComputeCommandAtIndex]
//   - [ICaptureMTLIndirectCommandBuffer.IndirectRenderCommandAtIndex]
//   - [ICaptureMTLIndirectCommandBuffer.IsAliasable]
//   - [ICaptureMTLIndirectCommandBuffer.IsComplete]
//   - [ICaptureMTLIndirectCommandBuffer.IsPurgeable]
//   - [ICaptureMTLIndirectCommandBuffer.IsWriteComplete]
//   - [ICaptureMTLIndirectCommandBuffer.Label]
//   - [ICaptureMTLIndirectCommandBuffer.SetLabel]
//   - [ICaptureMTLIndirectCommandBuffer.MakeAliasable]
//   - [ICaptureMTLIndirectCommandBuffer.OriginalObject]
//   - [ICaptureMTLIndirectCommandBuffer.ResetWithRange]
//   - [ICaptureMTLIndirectCommandBuffer.ResourceIndex]
//   - [ICaptureMTLIndirectCommandBuffer.ResourceOptions]
//   - [ICaptureMTLIndirectCommandBuffer.ResponsibleProcess]
//   - [ICaptureMTLIndirectCommandBuffer.SetResponsibleProcess]
//   - [ICaptureMTLIndirectCommandBuffer.SetPurgeableState]
//   - [ICaptureMTLIndirectCommandBuffer.Size]
//   - [ICaptureMTLIndirectCommandBuffer.StorageMode]
//   - [ICaptureMTLIndirectCommandBuffer.StreamReference]
//   - [ICaptureMTLIndirectCommandBuffer.Touch]
//   - [ICaptureMTLIndirectCommandBuffer.TraceContext]
//   - [ICaptureMTLIndirectCommandBuffer.TraceStream]
//   - [ICaptureMTLIndirectCommandBuffer.UnfilteredResourceOptions]
//   - [ICaptureMTLIndirectCommandBuffer.UniqueIdentifier]
//   - [ICaptureMTLIndirectCommandBuffer.WaitUntilComplete]
//   - [ICaptureMTLIndirectCommandBuffer.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLIndirectCommandBuffer.DebugDescription]
//   - [ICaptureMTLIndirectCommandBuffer.Description]
//   - [ICaptureMTLIndirectCommandBuffer.Hash]
//   - [ICaptureMTLIndirectCommandBuffer.Superclass]
type ICaptureMTLIndirectCommandBuffer interface {
	objectivec.IObject

	// Topic: Methods

	AllocatedSize() uint64
	AllocationID() uint64
	GetBaseObject() unsafe.Pointer
	CpuCacheMode() uint64
	Device() unsafe.Pointer
	DoesAliasAllResourcesCount(resources []objectivec.IObject, count uint64) bool
	DoesAliasAnyResourcesCount(resources []objectivec.IObject, count uint64) bool
	DoesAliasResource(resource objectivec.IObject) bool
	GetHeaderHeaderSize(header unsafe.Pointer, size *uint64)
	GpuAddress() uint64
	GpuHandle() uint64
	GpuResourceID() metal.MTLResourceID
	HazardTrackingMode() uint64
	Heap() unsafe.Pointer
	HeapOffset() uint64
	IndirectComputeCommandAtIndex(index uint64) objectivec.IObject
	IndirectRenderCommandAtIndex(index uint64) objectivec.IObject
	IsAliasable() bool
	IsComplete() bool
	IsPurgeable() bool
	IsWriteComplete() bool
	Label() string
	SetLabel(value string)
	MakeAliasable()
	OriginalObject() objectivec.IObject
	ResetWithRange(range_ foundation.NSRange)
	ResourceIndex() uint64
	ResourceOptions() uint64
	ResponsibleProcess() int32
	SetResponsibleProcess(value int32)
	SetPurgeableState(state uint64) uint64
	Size() uint64
	StorageMode() uint64
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	UnfilteredResourceOptions() uint64
	UniqueIdentifier() uint64
	WaitUntilComplete()
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLIndirectCommandBuffer
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLIndirectCommandBuffer) Init() CaptureMTLIndirectCommandBuffer {
	rv := objc.SendIfResponds[CaptureMTLIndirectCommandBuffer](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLIndirectCommandBuffer) Autorelease() CaptureMTLIndirectCommandBuffer {
	rv := objc.SendIfResponds[CaptureMTLIndirectCommandBuffer](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLIndirectCommandBuffer creates a new CaptureMTLIndirectCommandBuffer instance.
func NewCaptureMTLIndirectCommandBuffer() CaptureMTLIndirectCommandBuffer {
	class := getCaptureMTLIndirectCommandBufferClass()
	rv := objc.SendIfResponds[CaptureMTLIndirectCommandBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLIndirectCommandBufferWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLIndirectCommandBuffer {
	instance := getCaptureMTLIndirectCommandBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLIndirectCommandBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLIndirectCommandBufferFromID(rv)
}

func (c CaptureMTLIndirectCommandBuffer) DoesAliasAllResourcesCount(resources []objectivec.IObject, count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasAllResources:count:"), objc.CArray(resources), count)
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) DoesAliasAnyResourcesCount(resources []objectivec.IObject, count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasAnyResources:count:"), objc.CArray(resources), count)
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) DoesAliasResource(resource objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasResource:"), resource)
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) GetHeaderHeaderSize(header unsafe.Pointer, size *uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("getHeader:headerSize:"), header, unsafe.Pointer(size))
}
func (c CaptureMTLIndirectCommandBuffer) GpuAddress() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("gpuAddress"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) GpuHandle() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("gpuHandle"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) IndirectComputeCommandAtIndex(index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("indirectComputeCommandAtIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectCommandBuffer) IndirectRenderCommandAtIndex(index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("indirectRenderCommandAtIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectCommandBuffer) IsAliasable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isAliasable"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) IsComplete() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isComplete"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) IsPurgeable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isPurgeable"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) IsWriteComplete() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isWriteComplete"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) MakeAliasable() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("makeAliasable"))
}
func (c CaptureMTLIndirectCommandBuffer) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectCommandBuffer) ResetWithRange(range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("resetWithRange:"), range_)
}
func (c CaptureMTLIndirectCommandBuffer) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceIndex"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) SetPurgeableState(state uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("setPurgeableState:"), state)
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLIndirectCommandBuffer) UniqueIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("uniqueIdentifier"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) WaitUntilComplete() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitUntilComplete"))
}
func (c CaptureMTLIndirectCommandBuffer) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLIndirectCommandBuffer {
	rv := objc.SendIfResponds[CaptureMTLIndirectCommandBuffer](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLIndirectCommandBuffer) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocatedSize"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) AllocationID() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocationID"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) CpuCacheMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("cpuCacheMode"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIndirectCommandBuffer) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIndirectCommandBuffer) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) GpuResourceID() metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](c.ID, objc.Sel("gpuResourceID"))
	return metal.MTLResourceID(rv)
}
func (c CaptureMTLIndirectCommandBuffer) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) HazardTrackingMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hazardTrackingMode"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) Heap() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("heap"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) HeapOffset() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("heapOffset"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIndirectCommandBuffer) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLIndirectCommandBuffer) ResourceOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceOptions"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) ResponsibleProcess() int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("responsibleProcess"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) SetResponsibleProcess(value int32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setResponsibleProcess:"), value)
}
func (c CaptureMTLIndirectCommandBuffer) Size() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("size"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) StorageMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("storageMode"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLIndirectCommandBuffer) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLIndirectCommandBuffer) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
func (c CaptureMTLIndirectCommandBuffer) UnfilteredResourceOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("unfilteredResourceOptions"))
	return rv
}
