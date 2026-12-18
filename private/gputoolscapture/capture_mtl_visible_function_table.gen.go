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

// The class instance for the [CaptureMTLVisibleFunctionTable] class.
var (
	_CaptureMTLVisibleFunctionTableClass     CaptureMTLVisibleFunctionTableClass
	_CaptureMTLVisibleFunctionTableClassOnce sync.Once
)

func getCaptureMTLVisibleFunctionTableClass() CaptureMTLVisibleFunctionTableClass {
	_CaptureMTLVisibleFunctionTableClassOnce.Do(func() {
		_CaptureMTLVisibleFunctionTableClass = CaptureMTLVisibleFunctionTableClass{class: objc.GetClass("CaptureMTLVisibleFunctionTable")}
	})
	return _CaptureMTLVisibleFunctionTableClass
}

// GetCaptureMTLVisibleFunctionTableClass returns the class object for CaptureMTLVisibleFunctionTable.
func GetCaptureMTLVisibleFunctionTableClass() CaptureMTLVisibleFunctionTableClass {
	return getCaptureMTLVisibleFunctionTableClass()
}

type CaptureMTLVisibleFunctionTableClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLVisibleFunctionTableClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLVisibleFunctionTableClass) Alloc() CaptureMTLVisibleFunctionTable {
	rv := objc.SendIfResponds[CaptureMTLVisibleFunctionTable](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLVisibleFunctionTable.AllocatedSize]
//   - [CaptureMTLVisibleFunctionTable.AllocationID]
//   - [CaptureMTLVisibleFunctionTable.GetBaseObject]
//   - [CaptureMTLVisibleFunctionTable.BufferAddressAtIndex]
//   - [CaptureMTLVisibleFunctionTable.CpuCacheMode]
//   - [CaptureMTLVisibleFunctionTable.Device]
//   - [CaptureMTLVisibleFunctionTable.DoesAliasAllResourcesCount]
//   - [CaptureMTLVisibleFunctionTable.DoesAliasAnyResourcesCount]
//   - [CaptureMTLVisibleFunctionTable.DoesAliasResource]
//   - [CaptureMTLVisibleFunctionTable.FunctionArray]
//   - [CaptureMTLVisibleFunctionTable.GlobalBuffer]
//   - [CaptureMTLVisibleFunctionTable.SetGlobalBuffer]
//   - [CaptureMTLVisibleFunctionTable.GlobalBufferOffset]
//   - [CaptureMTLVisibleFunctionTable.SetGlobalBufferOffset]
//   - [CaptureMTLVisibleFunctionTable.GpuAddress]
//   - [CaptureMTLVisibleFunctionTable.GpuHandle]
//   - [CaptureMTLVisibleFunctionTable.GpuResourceID]
//   - [CaptureMTLVisibleFunctionTable.HazardTrackingMode]
//   - [CaptureMTLVisibleFunctionTable.Heap]
//   - [CaptureMTLVisibleFunctionTable.HeapOffset]
//   - [CaptureMTLVisibleFunctionTable.IsAliasable]
//   - [CaptureMTLVisibleFunctionTable.IsComplete]
//   - [CaptureMTLVisibleFunctionTable.IsPurgeable]
//   - [CaptureMTLVisibleFunctionTable.IsWriteComplete]
//   - [CaptureMTLVisibleFunctionTable.Label]
//   - [CaptureMTLVisibleFunctionTable.SetLabel]
//   - [CaptureMTLVisibleFunctionTable.MakeAliasable]
//   - [CaptureMTLVisibleFunctionTable.OriginalObject]
//   - [CaptureMTLVisibleFunctionTable.ProtectionOptions]
//   - [CaptureMTLVisibleFunctionTable.ResourceIndex]
//   - [CaptureMTLVisibleFunctionTable.ResourceOptions]
//   - [CaptureMTLVisibleFunctionTable.ResponsibleProcess]
//   - [CaptureMTLVisibleFunctionTable.SetResponsibleProcess]
//   - [CaptureMTLVisibleFunctionTable.SetBufferOffsetAtIndex]
//   - [CaptureMTLVisibleFunctionTable.SetBuffersOffsetsWithRange]
//   - [CaptureMTLVisibleFunctionTable.SetFunctionAtIndex]
//   - [CaptureMTLVisibleFunctionTable.SetFunctionsWithRange]
//   - [CaptureMTLVisibleFunctionTable.SetPurgeableState]
//   - [CaptureMTLVisibleFunctionTable.SetValueAtIndex]
//   - [CaptureMTLVisibleFunctionTable.SetValueWithRange]
//   - [CaptureMTLVisibleFunctionTable.SetVisibleFunctionTableAtBufferIndex]
//   - [CaptureMTLVisibleFunctionTable.SetVisibleFunctionTablesWithBufferRange]
//   - [CaptureMTLVisibleFunctionTable.StorageMode]
//   - [CaptureMTLVisibleFunctionTable.StreamReference]
//   - [CaptureMTLVisibleFunctionTable.Touch]
//   - [CaptureMTLVisibleFunctionTable.TraceContext]
//   - [CaptureMTLVisibleFunctionTable.TraceStream]
//   - [CaptureMTLVisibleFunctionTable.UnfilteredResourceOptions]
//   - [CaptureMTLVisibleFunctionTable.UniqueIdentifier]
//   - [CaptureMTLVisibleFunctionTable.WaitUntilComplete]
//   - [CaptureMTLVisibleFunctionTable.InitWithBaseObjectCaptureComputePipelineStateDescriptor]
//   - [CaptureMTLVisibleFunctionTable.InitWithBaseObjectCaptureRenderPipelineStateDescriptor]
//   - [CaptureMTLVisibleFunctionTable.DebugDescription]
//   - [CaptureMTLVisibleFunctionTable.Description]
//   - [CaptureMTLVisibleFunctionTable.Hash]
//   - [CaptureMTLVisibleFunctionTable.Superclass]
type CaptureMTLVisibleFunctionTable struct {
	objectivec.Object
}

// CaptureMTLVisibleFunctionTableFromID constructs a [CaptureMTLVisibleFunctionTable] from an objc.ID.
func CaptureMTLVisibleFunctionTableFromID(id objc.ID) CaptureMTLVisibleFunctionTable {
	return CaptureMTLVisibleFunctionTable{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLVisibleFunctionTable implements ICaptureMTLVisibleFunctionTable.
var _ ICaptureMTLVisibleFunctionTable = CaptureMTLVisibleFunctionTable{}

// An interface definition for the [CaptureMTLVisibleFunctionTable] class.
//
// # Methods
//
//   - [ICaptureMTLVisibleFunctionTable.AllocatedSize]
//   - [ICaptureMTLVisibleFunctionTable.AllocationID]
//   - [ICaptureMTLVisibleFunctionTable.GetBaseObject]
//   - [ICaptureMTLVisibleFunctionTable.BufferAddressAtIndex]
//   - [ICaptureMTLVisibleFunctionTable.CpuCacheMode]
//   - [ICaptureMTLVisibleFunctionTable.Device]
//   - [ICaptureMTLVisibleFunctionTable.DoesAliasAllResourcesCount]
//   - [ICaptureMTLVisibleFunctionTable.DoesAliasAnyResourcesCount]
//   - [ICaptureMTLVisibleFunctionTable.DoesAliasResource]
//   - [ICaptureMTLVisibleFunctionTable.FunctionArray]
//   - [ICaptureMTLVisibleFunctionTable.GlobalBuffer]
//   - [ICaptureMTLVisibleFunctionTable.SetGlobalBuffer]
//   - [ICaptureMTLVisibleFunctionTable.GlobalBufferOffset]
//   - [ICaptureMTLVisibleFunctionTable.SetGlobalBufferOffset]
//   - [ICaptureMTLVisibleFunctionTable.GpuAddress]
//   - [ICaptureMTLVisibleFunctionTable.GpuHandle]
//   - [ICaptureMTLVisibleFunctionTable.GpuResourceID]
//   - [ICaptureMTLVisibleFunctionTable.HazardTrackingMode]
//   - [ICaptureMTLVisibleFunctionTable.Heap]
//   - [ICaptureMTLVisibleFunctionTable.HeapOffset]
//   - [ICaptureMTLVisibleFunctionTable.IsAliasable]
//   - [ICaptureMTLVisibleFunctionTable.IsComplete]
//   - [ICaptureMTLVisibleFunctionTable.IsPurgeable]
//   - [ICaptureMTLVisibleFunctionTable.IsWriteComplete]
//   - [ICaptureMTLVisibleFunctionTable.Label]
//   - [ICaptureMTLVisibleFunctionTable.SetLabel]
//   - [ICaptureMTLVisibleFunctionTable.MakeAliasable]
//   - [ICaptureMTLVisibleFunctionTable.OriginalObject]
//   - [ICaptureMTLVisibleFunctionTable.ProtectionOptions]
//   - [ICaptureMTLVisibleFunctionTable.ResourceIndex]
//   - [ICaptureMTLVisibleFunctionTable.ResourceOptions]
//   - [ICaptureMTLVisibleFunctionTable.ResponsibleProcess]
//   - [ICaptureMTLVisibleFunctionTable.SetResponsibleProcess]
//   - [ICaptureMTLVisibleFunctionTable.SetBufferOffsetAtIndex]
//   - [ICaptureMTLVisibleFunctionTable.SetBuffersOffsetsWithRange]
//   - [ICaptureMTLVisibleFunctionTable.SetFunctionAtIndex]
//   - [ICaptureMTLVisibleFunctionTable.SetFunctionsWithRange]
//   - [ICaptureMTLVisibleFunctionTable.SetPurgeableState]
//   - [ICaptureMTLVisibleFunctionTable.SetValueAtIndex]
//   - [ICaptureMTLVisibleFunctionTable.SetValueWithRange]
//   - [ICaptureMTLVisibleFunctionTable.SetVisibleFunctionTableAtBufferIndex]
//   - [ICaptureMTLVisibleFunctionTable.SetVisibleFunctionTablesWithBufferRange]
//   - [ICaptureMTLVisibleFunctionTable.StorageMode]
//   - [ICaptureMTLVisibleFunctionTable.StreamReference]
//   - [ICaptureMTLVisibleFunctionTable.Touch]
//   - [ICaptureMTLVisibleFunctionTable.TraceContext]
//   - [ICaptureMTLVisibleFunctionTable.TraceStream]
//   - [ICaptureMTLVisibleFunctionTable.UnfilteredResourceOptions]
//   - [ICaptureMTLVisibleFunctionTable.UniqueIdentifier]
//   - [ICaptureMTLVisibleFunctionTable.WaitUntilComplete]
//   - [ICaptureMTLVisibleFunctionTable.InitWithBaseObjectCaptureComputePipelineStateDescriptor]
//   - [ICaptureMTLVisibleFunctionTable.InitWithBaseObjectCaptureRenderPipelineStateDescriptor]
//   - [ICaptureMTLVisibleFunctionTable.DebugDescription]
//   - [ICaptureMTLVisibleFunctionTable.Description]
//   - [ICaptureMTLVisibleFunctionTable.Hash]
//   - [ICaptureMTLVisibleFunctionTable.Superclass]
type ICaptureMTLVisibleFunctionTable interface {
	objectivec.IObject

	// Topic: Methods

	AllocatedSize() uint64
	AllocationID() uint64
	GetBaseObject() unsafe.Pointer
	BufferAddressAtIndex(index uint64) uint64
	CpuCacheMode() uint64
	Device() unsafe.Pointer
	DoesAliasAllResourcesCount(resources []objectivec.IObject, count uint64) bool
	DoesAliasAnyResourcesCount(resources []objectivec.IObject, count uint64) bool
	DoesAliasResource(resource objectivec.IObject) bool
	FunctionArray() foundation.INSArray
	GlobalBuffer() unsafe.Pointer
	SetGlobalBuffer(value unsafe.Pointer)
	GlobalBufferOffset() uint64
	SetGlobalBufferOffset(value uint64)
	GpuAddress() uint64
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
	SetBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetBuffersOffsetsWithRange(buffers *objc.ID, offsets *uint64, range_ foundation.NSRange)
	SetFunctionAtIndex(function objectivec.IObject, index uint64)
	SetFunctionsWithRange(functions *objc.ID, range_ foundation.NSRange)
	SetPurgeableState(state uint64) uint64
	SetValueAtIndex(value uint64, index uint64)
	SetValueWithRange(value uint64, range_ foundation.NSRange)
	SetVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetVisibleFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange)
	StorageMode() uint64
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	UnfilteredResourceOptions() uint64
	UniqueIdentifier() uint64
	WaitUntilComplete()
	InitWithBaseObjectCaptureComputePipelineStateDescriptor(object objectivec.IObject, state objectivec.IObject, descriptor objectivec.IObject) CaptureMTLVisibleFunctionTable
	InitWithBaseObjectCaptureRenderPipelineStateDescriptor(object objectivec.IObject, state objectivec.IObject, descriptor objectivec.IObject) CaptureMTLVisibleFunctionTable
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLVisibleFunctionTable) Init() CaptureMTLVisibleFunctionTable {
	rv := objc.SendIfResponds[CaptureMTLVisibleFunctionTable](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLVisibleFunctionTable) Autorelease() CaptureMTLVisibleFunctionTable {
	rv := objc.SendIfResponds[CaptureMTLVisibleFunctionTable](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLVisibleFunctionTable creates a new CaptureMTLVisibleFunctionTable instance.
func NewCaptureMTLVisibleFunctionTable() CaptureMTLVisibleFunctionTable {
	class := getCaptureMTLVisibleFunctionTableClass()
	rv := objc.SendIfResponds[CaptureMTLVisibleFunctionTable](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLVisibleFunctionTableWithBaseObjectCaptureComputePipelineStateDescriptor(object objectivec.IObject, state objectivec.IObject, descriptor objectivec.IObject) CaptureMTLVisibleFunctionTable {
	instance := getCaptureMTLVisibleFunctionTableClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureComputePipelineState:descriptor:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLVisibleFunctionTable{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureComputePipelineState:descriptor:"), object, state, descriptor)
	return CaptureMTLVisibleFunctionTableFromID(rv)
}

func NewCaptureMTLVisibleFunctionTableWithBaseObjectCaptureRenderPipelineStateDescriptor(object objectivec.IObject, state objectivec.IObject, descriptor objectivec.IObject) CaptureMTLVisibleFunctionTable {
	instance := getCaptureMTLVisibleFunctionTableClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureRenderPipelineState:descriptor:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLVisibleFunctionTable{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureRenderPipelineState:descriptor:"), object, state, descriptor)
	return CaptureMTLVisibleFunctionTableFromID(rv)
}

func (c CaptureMTLVisibleFunctionTable) BufferAddressAtIndex(index uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("bufferAddressAtIndex:"), index)
	return rv
}
func (c CaptureMTLVisibleFunctionTable) DoesAliasAllResourcesCount(resources []objectivec.IObject, count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasAllResources:count:"), objc.CArray(resources), count)
	return rv
}
func (c CaptureMTLVisibleFunctionTable) DoesAliasAnyResourcesCount(resources []objectivec.IObject, count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasAnyResources:count:"), objc.CArray(resources), count)
	return rv
}
func (c CaptureMTLVisibleFunctionTable) DoesAliasResource(resource objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasResource:"), resource)
	return rv
}
func (c CaptureMTLVisibleFunctionTable) IsAliasable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isAliasable"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) IsComplete() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isComplete"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) IsPurgeable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isPurgeable"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) IsWriteComplete() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isWriteComplete"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) MakeAliasable() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("makeAliasable"))
}
func (c CaptureMTLVisibleFunctionTable) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLVisibleFunctionTable) SetBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setBuffer:offset:atIndex:"), buffer, offset, index)
}
func (c CaptureMTLVisibleFunctionTable) SetBuffersOffsetsWithRange(buffers *objc.ID, offsets *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setBuffers:offsets:withRange:"), unsafe.Pointer(buffers), unsafe.Pointer(offsets), range_)
}
func (c CaptureMTLVisibleFunctionTable) SetFunctionAtIndex(function objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFunction:atIndex:"), function, index)
}
func (c CaptureMTLVisibleFunctionTable) SetFunctionsWithRange(functions *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFunctions:withRange:"), unsafe.Pointer(functions), range_)
}
func (c CaptureMTLVisibleFunctionTable) SetPurgeableState(state uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("setPurgeableState:"), state)
	return rv
}
func (c CaptureMTLVisibleFunctionTable) SetValueAtIndex(value uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setValue:atIndex:"), value, index)
}
func (c CaptureMTLVisibleFunctionTable) SetValueWithRange(value uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setValue:withRange:"), value, range_)
}
func (c CaptureMTLVisibleFunctionTable) SetVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (c CaptureMTLVisibleFunctionTable) SetVisibleFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setVisibleFunctionTables:withBufferRange:"), unsafe.Pointer(tables), range_)
}
func (c CaptureMTLVisibleFunctionTable) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLVisibleFunctionTable) WaitUntilComplete() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitUntilComplete"))
}
func (c CaptureMTLVisibleFunctionTable) InitWithBaseObjectCaptureComputePipelineStateDescriptor(object objectivec.IObject, state objectivec.IObject, descriptor objectivec.IObject) CaptureMTLVisibleFunctionTable {
	rv := objc.SendIfResponds[CaptureMTLVisibleFunctionTable](c.ID, objc.Sel("initWithBaseObject:captureComputePipelineState:descriptor:"), object, state, descriptor)
	return rv
}
func (c CaptureMTLVisibleFunctionTable) InitWithBaseObjectCaptureRenderPipelineStateDescriptor(object objectivec.IObject, state objectivec.IObject, descriptor objectivec.IObject) CaptureMTLVisibleFunctionTable {
	rv := objc.SendIfResponds[CaptureMTLVisibleFunctionTable](c.ID, objc.Sel("initWithBaseObject:captureRenderPipelineState:descriptor:"), object, state, descriptor)
	return rv
}

func (c CaptureMTLVisibleFunctionTable) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocatedSize"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) AllocationID() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocationID"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) CpuCacheMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("cpuCacheMode"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLVisibleFunctionTable) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLVisibleFunctionTable) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) FunctionArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("functionArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLVisibleFunctionTable) GlobalBuffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("globalBuffer"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) SetGlobalBuffer(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setGlobalBuffer:"), value)
}
func (c CaptureMTLVisibleFunctionTable) GlobalBufferOffset() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("globalBufferOffset"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) SetGlobalBufferOffset(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setGlobalBufferOffset:"), value)
}
func (c CaptureMTLVisibleFunctionTable) GpuAddress() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("gpuAddress"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) GpuHandle() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("gpuHandle"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) GpuResourceID() metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](c.ID, objc.Sel("gpuResourceID"))
	return metal.MTLResourceID(rv)
}
func (c CaptureMTLVisibleFunctionTable) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) HazardTrackingMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hazardTrackingMode"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) Heap() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("heap"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) HeapOffset() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("heapOffset"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLVisibleFunctionTable) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLVisibleFunctionTable) ProtectionOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("protectionOptions"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceIndex"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) ResourceOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceOptions"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) ResponsibleProcess() int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("responsibleProcess"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) SetResponsibleProcess(value int32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setResponsibleProcess:"), value)
}
func (c CaptureMTLVisibleFunctionTable) StorageMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("storageMode"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLVisibleFunctionTable) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
func (c CaptureMTLVisibleFunctionTable) UnfilteredResourceOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("unfilteredResourceOptions"))
	return rv
}
func (c CaptureMTLVisibleFunctionTable) UniqueIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("uniqueIdentifier"))
	return rv
}
