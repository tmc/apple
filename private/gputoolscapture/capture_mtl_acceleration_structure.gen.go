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

// The class instance for the [CaptureMTLAccelerationStructure] class.
var (
	_CaptureMTLAccelerationStructureClass     CaptureMTLAccelerationStructureClass
	_CaptureMTLAccelerationStructureClassOnce sync.Once
)

func getCaptureMTLAccelerationStructureClass() CaptureMTLAccelerationStructureClass {
	_CaptureMTLAccelerationStructureClassOnce.Do(func() {
		_CaptureMTLAccelerationStructureClass = CaptureMTLAccelerationStructureClass{class: objc.GetClass("CaptureMTLAccelerationStructure")}
	})
	return _CaptureMTLAccelerationStructureClass
}

// GetCaptureMTLAccelerationStructureClass returns the class object for CaptureMTLAccelerationStructure.
func GetCaptureMTLAccelerationStructureClass() CaptureMTLAccelerationStructureClass {
	return getCaptureMTLAccelerationStructureClass()
}

type CaptureMTLAccelerationStructureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLAccelerationStructureClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLAccelerationStructureClass) Alloc() CaptureMTLAccelerationStructure {
	rv := objc.SendIfResponds[CaptureMTLAccelerationStructure](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLAccelerationStructure.AccelerationStructureUniqueIdentifier]
//   - [CaptureMTLAccelerationStructure.AllocatedSize]
//   - [CaptureMTLAccelerationStructure.AllocationID]
//   - [CaptureMTLAccelerationStructure.GetBaseObject]
//   - [CaptureMTLAccelerationStructure.Buffer]
//   - [CaptureMTLAccelerationStructure.BufferOffset]
//   - [CaptureMTLAccelerationStructure.CaptureDescriptor]
//   - [CaptureMTLAccelerationStructure.SetCaptureDescriptor]
//   - [CaptureMTLAccelerationStructure.CaptureDevice]
//   - [CaptureMTLAccelerationStructure.CpuCacheMode]
//   - [CaptureMTLAccelerationStructure.Device]
//   - [CaptureMTLAccelerationStructure.DoesAliasAllResourcesCount]
//   - [CaptureMTLAccelerationStructure.DoesAliasAnyResourcesCount]
//   - [CaptureMTLAccelerationStructure.DoesAliasResource]
//   - [CaptureMTLAccelerationStructure.ExtraRetainedObjects]
//   - [CaptureMTLAccelerationStructure.GpuHandle]
//   - [CaptureMTLAccelerationStructure.GpuResourceID]
//   - [CaptureMTLAccelerationStructure.HazardTrackingMode]
//   - [CaptureMTLAccelerationStructure.Heap]
//   - [CaptureMTLAccelerationStructure.HeapOffset]
//   - [CaptureMTLAccelerationStructure.IsAliasable]
//   - [CaptureMTLAccelerationStructure.IsComplete]
//   - [CaptureMTLAccelerationStructure.IsPurgeable]
//   - [CaptureMTLAccelerationStructure.IsWriteComplete]
//   - [CaptureMTLAccelerationStructure.Label]
//   - [CaptureMTLAccelerationStructure.SetLabel]
//   - [CaptureMTLAccelerationStructure.MakeAliasable]
//   - [CaptureMTLAccelerationStructure.OriginalObject]
//   - [CaptureMTLAccelerationStructure.ProtectionOptions]
//   - [CaptureMTLAccelerationStructure.ResourceIndex]
//   - [CaptureMTLAccelerationStructure.ResourceOptions]
//   - [CaptureMTLAccelerationStructure.ResponsibleProcess]
//   - [CaptureMTLAccelerationStructure.SetResponsibleProcess]
//   - [CaptureMTLAccelerationStructure.SetPurgeableState]
//   - [CaptureMTLAccelerationStructure.Size]
//   - [CaptureMTLAccelerationStructure.StateBuffer]
//   - [CaptureMTLAccelerationStructure.SetStateBuffer]
//   - [CaptureMTLAccelerationStructure.StorageMode]
//   - [CaptureMTLAccelerationStructure.StreamReference]
//   - [CaptureMTLAccelerationStructure.Touch]
//   - [CaptureMTLAccelerationStructure.TraceContext]
//   - [CaptureMTLAccelerationStructure.TraceStream]
//   - [CaptureMTLAccelerationStructure.UnfilteredResourceOptions]
//   - [CaptureMTLAccelerationStructure.UniqueIdentifier]
//   - [CaptureMTLAccelerationStructure.WaitUntilComplete]
//   - [CaptureMTLAccelerationStructure.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLAccelerationStructure.InitWithBaseObjectCaptureDeviceCaptureBuffer]
//   - [CaptureMTLAccelerationStructure.InitWithBaseObjectCaptureHeap]
//   - [CaptureMTLAccelerationStructure.DebugDescription]
//   - [CaptureMTLAccelerationStructure.Description]
//   - [CaptureMTLAccelerationStructure.Hash]
//   - [CaptureMTLAccelerationStructure.Superclass]
type CaptureMTLAccelerationStructure struct {
	objectivec.Object
}

// CaptureMTLAccelerationStructureFromID constructs a [CaptureMTLAccelerationStructure] from an objc.ID.
func CaptureMTLAccelerationStructureFromID(id objc.ID) CaptureMTLAccelerationStructure {
	return CaptureMTLAccelerationStructure{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLAccelerationStructure implements ICaptureMTLAccelerationStructure.
var _ ICaptureMTLAccelerationStructure = CaptureMTLAccelerationStructure{}

// An interface definition for the [CaptureMTLAccelerationStructure] class.
//
// # Methods
//
//   - [ICaptureMTLAccelerationStructure.AccelerationStructureUniqueIdentifier]
//   - [ICaptureMTLAccelerationStructure.AllocatedSize]
//   - [ICaptureMTLAccelerationStructure.AllocationID]
//   - [ICaptureMTLAccelerationStructure.GetBaseObject]
//   - [ICaptureMTLAccelerationStructure.Buffer]
//   - [ICaptureMTLAccelerationStructure.BufferOffset]
//   - [ICaptureMTLAccelerationStructure.CaptureDescriptor]
//   - [ICaptureMTLAccelerationStructure.SetCaptureDescriptor]
//   - [ICaptureMTLAccelerationStructure.CaptureDevice]
//   - [ICaptureMTLAccelerationStructure.CpuCacheMode]
//   - [ICaptureMTLAccelerationStructure.Device]
//   - [ICaptureMTLAccelerationStructure.DoesAliasAllResourcesCount]
//   - [ICaptureMTLAccelerationStructure.DoesAliasAnyResourcesCount]
//   - [ICaptureMTLAccelerationStructure.DoesAliasResource]
//   - [ICaptureMTLAccelerationStructure.ExtraRetainedObjects]
//   - [ICaptureMTLAccelerationStructure.GpuHandle]
//   - [ICaptureMTLAccelerationStructure.GpuResourceID]
//   - [ICaptureMTLAccelerationStructure.HazardTrackingMode]
//   - [ICaptureMTLAccelerationStructure.Heap]
//   - [ICaptureMTLAccelerationStructure.HeapOffset]
//   - [ICaptureMTLAccelerationStructure.IsAliasable]
//   - [ICaptureMTLAccelerationStructure.IsComplete]
//   - [ICaptureMTLAccelerationStructure.IsPurgeable]
//   - [ICaptureMTLAccelerationStructure.IsWriteComplete]
//   - [ICaptureMTLAccelerationStructure.Label]
//   - [ICaptureMTLAccelerationStructure.SetLabel]
//   - [ICaptureMTLAccelerationStructure.MakeAliasable]
//   - [ICaptureMTLAccelerationStructure.OriginalObject]
//   - [ICaptureMTLAccelerationStructure.ProtectionOptions]
//   - [ICaptureMTLAccelerationStructure.ResourceIndex]
//   - [ICaptureMTLAccelerationStructure.ResourceOptions]
//   - [ICaptureMTLAccelerationStructure.ResponsibleProcess]
//   - [ICaptureMTLAccelerationStructure.SetResponsibleProcess]
//   - [ICaptureMTLAccelerationStructure.SetPurgeableState]
//   - [ICaptureMTLAccelerationStructure.Size]
//   - [ICaptureMTLAccelerationStructure.StateBuffer]
//   - [ICaptureMTLAccelerationStructure.SetStateBuffer]
//   - [ICaptureMTLAccelerationStructure.StorageMode]
//   - [ICaptureMTLAccelerationStructure.StreamReference]
//   - [ICaptureMTLAccelerationStructure.Touch]
//   - [ICaptureMTLAccelerationStructure.TraceContext]
//   - [ICaptureMTLAccelerationStructure.TraceStream]
//   - [ICaptureMTLAccelerationStructure.UnfilteredResourceOptions]
//   - [ICaptureMTLAccelerationStructure.UniqueIdentifier]
//   - [ICaptureMTLAccelerationStructure.WaitUntilComplete]
//   - [ICaptureMTLAccelerationStructure.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLAccelerationStructure.InitWithBaseObjectCaptureDeviceCaptureBuffer]
//   - [ICaptureMTLAccelerationStructure.InitWithBaseObjectCaptureHeap]
//   - [ICaptureMTLAccelerationStructure.DebugDescription]
//   - [ICaptureMTLAccelerationStructure.Description]
//   - [ICaptureMTLAccelerationStructure.Hash]
//   - [ICaptureMTLAccelerationStructure.Superclass]
type ICaptureMTLAccelerationStructure interface {
	objectivec.IObject

	// Topic: Methods

	AccelerationStructureUniqueIdentifier() uint64
	AllocatedSize() uint64
	AllocationID() uint64
	GetBaseObject() unsafe.Pointer
	Buffer() unsafe.Pointer
	BufferOffset() uint64
	CaptureDescriptor() metal.MTLAccelerationStructureDescriptor
	SetCaptureDescriptor(value metal.MTLAccelerationStructureDescriptor)
	CaptureDevice() ICaptureMTLDevice
	CpuCacheMode() uint64
	Device() unsafe.Pointer
	DoesAliasAllResourcesCount(resources []objectivec.IObject, count uint64) bool
	DoesAliasAnyResourcesCount(resources []objectivec.IObject, count uint64) bool
	DoesAliasResource(resource objectivec.IObject) bool
	ExtraRetainedObjects() foundation.INSSet
	GpuHandle() uint64
	GpuResourceID() metal.MTLResourceID
	HazardTrackingMode() uint64
	Heap() unsafe.Pointer
	HeapOffset() uint64
	IsAliasable() bool
	IsComplete() bool
	IsPurgeable() bool
	IsWriteComplete() bool
	Label() string
	SetLabel(value string)
	MakeAliasable()
	OriginalObject() objectivec.IObject
	ProtectionOptions() uint64
	ResourceIndex() uint64
	ResourceOptions() uint64
	ResponsibleProcess() int32
	SetResponsibleProcess(value int32)
	SetPurgeableState(state uint64) uint64
	Size() uint64
	StateBuffer() unsafe.Pointer
	SetStateBuffer(value unsafe.Pointer)
	StorageMode() uint64
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	UnfilteredResourceOptions() uint64
	UniqueIdentifier() uint64
	WaitUntilComplete()
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLAccelerationStructure
	InitWithBaseObjectCaptureDeviceCaptureBuffer(object objectivec.IObject, device objectivec.IObject, buffer objectivec.IObject) CaptureMTLAccelerationStructure
	InitWithBaseObjectCaptureHeap(object objectivec.IObject, heap objectivec.IObject) CaptureMTLAccelerationStructure
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLAccelerationStructure) Init() CaptureMTLAccelerationStructure {
	rv := objc.SendIfResponds[CaptureMTLAccelerationStructure](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLAccelerationStructure) Autorelease() CaptureMTLAccelerationStructure {
	rv := objc.SendIfResponds[CaptureMTLAccelerationStructure](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLAccelerationStructure creates a new CaptureMTLAccelerationStructure instance.
func NewCaptureMTLAccelerationStructure() CaptureMTLAccelerationStructure {
	class := getCaptureMTLAccelerationStructureClass()
	rv := objc.SendIfResponds[CaptureMTLAccelerationStructure](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLAccelerationStructureWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLAccelerationStructure {
	instance := getCaptureMTLAccelerationStructureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLAccelerationStructure{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLAccelerationStructureFromID(rv)
}

func NewCaptureMTLAccelerationStructureWithBaseObjectCaptureDeviceCaptureBuffer(object objectivec.IObject, device objectivec.IObject, buffer objectivec.IObject) CaptureMTLAccelerationStructure {
	instance := getCaptureMTLAccelerationStructureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:captureBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLAccelerationStructure{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:captureBuffer:"), object, device, buffer)
	return CaptureMTLAccelerationStructureFromID(rv)
}

func NewCaptureMTLAccelerationStructureWithBaseObjectCaptureHeap(object objectivec.IObject, heap objectivec.IObject) CaptureMTLAccelerationStructure {
	instance := getCaptureMTLAccelerationStructureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureHeap:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLAccelerationStructure{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureHeap:"), object, heap)
	return CaptureMTLAccelerationStructureFromID(rv)
}

func (c CaptureMTLAccelerationStructure) DoesAliasAllResourcesCount(resources []objectivec.IObject, count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasAllResources:count:"), objc.CArray(resources), count)
	return rv
}
func (c CaptureMTLAccelerationStructure) DoesAliasAnyResourcesCount(resources []objectivec.IObject, count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasAnyResources:count:"), objc.CArray(resources), count)
	return rv
}
func (c CaptureMTLAccelerationStructure) DoesAliasResource(resource objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasResource:"), resource)
	return rv
}
func (c CaptureMTLAccelerationStructure) IsAliasable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isAliasable"))
	return rv
}
func (c CaptureMTLAccelerationStructure) IsComplete() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isComplete"))
	return rv
}
func (c CaptureMTLAccelerationStructure) IsPurgeable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isPurgeable"))
	return rv
}
func (c CaptureMTLAccelerationStructure) IsWriteComplete() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isWriteComplete"))
	return rv
}
func (c CaptureMTLAccelerationStructure) MakeAliasable() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("makeAliasable"))
}
func (c CaptureMTLAccelerationStructure) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLAccelerationStructure) SetPurgeableState(state uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("setPurgeableState:"), state)
	return rv
}
func (c CaptureMTLAccelerationStructure) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLAccelerationStructure) WaitUntilComplete() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitUntilComplete"))
}
func (c CaptureMTLAccelerationStructure) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLAccelerationStructure {
	rv := objc.SendIfResponds[CaptureMTLAccelerationStructure](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}
func (c CaptureMTLAccelerationStructure) InitWithBaseObjectCaptureDeviceCaptureBuffer(object objectivec.IObject, device objectivec.IObject, buffer objectivec.IObject) CaptureMTLAccelerationStructure {
	rv := objc.SendIfResponds[CaptureMTLAccelerationStructure](c.ID, objc.Sel("initWithBaseObject:captureDevice:captureBuffer:"), object, device, buffer)
	return rv
}
func (c CaptureMTLAccelerationStructure) InitWithBaseObjectCaptureHeap(object objectivec.IObject, heap objectivec.IObject) CaptureMTLAccelerationStructure {
	rv := objc.SendIfResponds[CaptureMTLAccelerationStructure](c.ID, objc.Sel("initWithBaseObject:captureHeap:"), object, heap)
	return rv
}

func (c CaptureMTLAccelerationStructure) AccelerationStructureUniqueIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("accelerationStructureUniqueIdentifier"))
	return rv
}
func (c CaptureMTLAccelerationStructure) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocatedSize"))
	return rv
}
func (c CaptureMTLAccelerationStructure) AllocationID() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocationID"))
	return rv
}
func (c CaptureMTLAccelerationStructure) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLAccelerationStructure) Buffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("buffer"))
	return rv
}
func (c CaptureMTLAccelerationStructure) BufferOffset() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("bufferOffset"))
	return rv
}
func (c CaptureMTLAccelerationStructure) CaptureDescriptor() metal.MTLAccelerationStructureDescriptor {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("captureDescriptor"))
	return metal.MTLAccelerationStructureDescriptorFromID(objc.ID(rv))
}
func (c CaptureMTLAccelerationStructure) SetCaptureDescriptor(value metal.MTLAccelerationStructureDescriptor) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setCaptureDescriptor:"), value)
}
func (c CaptureMTLAccelerationStructure) CaptureDevice() ICaptureMTLDevice {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("captureDevice"))
	return CaptureMTLDeviceFromID(objc.ID(rv))
}
func (c CaptureMTLAccelerationStructure) CpuCacheMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("cpuCacheMode"))
	return rv
}
func (c CaptureMTLAccelerationStructure) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLAccelerationStructure) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLAccelerationStructure) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLAccelerationStructure) ExtraRetainedObjects() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("extraRetainedObjects"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (c CaptureMTLAccelerationStructure) GpuHandle() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("gpuHandle"))
	return rv
}
func (c CaptureMTLAccelerationStructure) GpuResourceID() metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](c.ID, objc.Sel("gpuResourceID"))
	return metal.MTLResourceID(rv)
}
func (c CaptureMTLAccelerationStructure) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLAccelerationStructure) HazardTrackingMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hazardTrackingMode"))
	return rv
}
func (c CaptureMTLAccelerationStructure) Heap() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("heap"))
	return rv
}
func (c CaptureMTLAccelerationStructure) HeapOffset() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("heapOffset"))
	return rv
}
func (c CaptureMTLAccelerationStructure) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLAccelerationStructure) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLAccelerationStructure) ProtectionOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("protectionOptions"))
	return rv
}
func (c CaptureMTLAccelerationStructure) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceIndex"))
	return rv
}
func (c CaptureMTLAccelerationStructure) ResourceOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceOptions"))
	return rv
}
func (c CaptureMTLAccelerationStructure) ResponsibleProcess() int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("responsibleProcess"))
	return rv
}
func (c CaptureMTLAccelerationStructure) SetResponsibleProcess(value int32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setResponsibleProcess:"), value)
}
func (c CaptureMTLAccelerationStructure) Size() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("size"))
	return rv
}
func (c CaptureMTLAccelerationStructure) StateBuffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("stateBuffer"))
	return rv
}
func (c CaptureMTLAccelerationStructure) SetStateBuffer(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setStateBuffer:"), value)
}
func (c CaptureMTLAccelerationStructure) StorageMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("storageMode"))
	return rv
}
func (c CaptureMTLAccelerationStructure) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLAccelerationStructure) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLAccelerationStructure) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLAccelerationStructure) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
func (c CaptureMTLAccelerationStructure) UnfilteredResourceOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("unfilteredResourceOptions"))
	return rv
}
func (c CaptureMTLAccelerationStructure) UniqueIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("uniqueIdentifier"))
	return rv
}
