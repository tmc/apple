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

// The class instance for the [CaptureMTLIntersectionFunctionTable] class.
var (
	_CaptureMTLIntersectionFunctionTableClass     CaptureMTLIntersectionFunctionTableClass
	_CaptureMTLIntersectionFunctionTableClassOnce sync.Once
)

func getCaptureMTLIntersectionFunctionTableClass() CaptureMTLIntersectionFunctionTableClass {
	_CaptureMTLIntersectionFunctionTableClassOnce.Do(func() {
		_CaptureMTLIntersectionFunctionTableClass = CaptureMTLIntersectionFunctionTableClass{class: objc.GetClass("CaptureMTLIntersectionFunctionTable")}
	})
	return _CaptureMTLIntersectionFunctionTableClass
}

// GetCaptureMTLIntersectionFunctionTableClass returns the class object for CaptureMTLIntersectionFunctionTable.
func GetCaptureMTLIntersectionFunctionTableClass() CaptureMTLIntersectionFunctionTableClass {
	return getCaptureMTLIntersectionFunctionTableClass()
}

type CaptureMTLIntersectionFunctionTableClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLIntersectionFunctionTableClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLIntersectionFunctionTableClass) Alloc() CaptureMTLIntersectionFunctionTable {
	rv := objc.SendIfResponds[CaptureMTLIntersectionFunctionTable](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLIntersectionFunctionTable.AllocatedSize]
//   - [CaptureMTLIntersectionFunctionTable.AllocationID]
//   - [CaptureMTLIntersectionFunctionTable.GetBaseObject]
//   - [CaptureMTLIntersectionFunctionTable.BufferAddressAtIndex]
//   - [CaptureMTLIntersectionFunctionTable.CpuCacheMode]
//   - [CaptureMTLIntersectionFunctionTable.Device]
//   - [CaptureMTLIntersectionFunctionTable.DoesAliasAllResourcesCount]
//   - [CaptureMTLIntersectionFunctionTable.DoesAliasAnyResourcesCount]
//   - [CaptureMTLIntersectionFunctionTable.DoesAliasResource]
//   - [CaptureMTLIntersectionFunctionTable.FunctionArray]
//   - [CaptureMTLIntersectionFunctionTable.GlobalBuffer]
//   - [CaptureMTLIntersectionFunctionTable.GlobalBufferOffset]
//   - [CaptureMTLIntersectionFunctionTable.GpuHandle]
//   - [CaptureMTLIntersectionFunctionTable.GpuResourceID]
//   - [CaptureMTLIntersectionFunctionTable.HazardTrackingMode]
//   - [CaptureMTLIntersectionFunctionTable.Heap]
//   - [CaptureMTLIntersectionFunctionTable.HeapOffset]
//   - [CaptureMTLIntersectionFunctionTable.IsAliasable]
//   - [CaptureMTLIntersectionFunctionTable.IsComplete]
//   - [CaptureMTLIntersectionFunctionTable.IsPurgeable]
//   - [CaptureMTLIntersectionFunctionTable.IsWriteComplete]
//   - [CaptureMTLIntersectionFunctionTable.Label]
//   - [CaptureMTLIntersectionFunctionTable.SetLabel]
//   - [CaptureMTLIntersectionFunctionTable.MakeAliasable]
//   - [CaptureMTLIntersectionFunctionTable.OriginalObject]
//   - [CaptureMTLIntersectionFunctionTable.ProtectionOptions]
//   - [CaptureMTLIntersectionFunctionTable.ResourceIndex]
//   - [CaptureMTLIntersectionFunctionTable.ResourceOptions]
//   - [CaptureMTLIntersectionFunctionTable.ResponsibleProcess]
//   - [CaptureMTLIntersectionFunctionTable.SetResponsibleProcess]
//   - [CaptureMTLIntersectionFunctionTable.SetBufferOffsetAtIndex]
//   - [CaptureMTLIntersectionFunctionTable.SetBuffersOffsetsWithRange]
//   - [CaptureMTLIntersectionFunctionTable.SetFunctionAtIndex]
//   - [CaptureMTLIntersectionFunctionTable.SetFunctionsWithRange]
//   - [CaptureMTLIntersectionFunctionTable.SetGlobalBuffer]
//   - [CaptureMTLIntersectionFunctionTable.SetGlobalBufferOffset]
//   - [CaptureMTLIntersectionFunctionTable.SetOpaqueCurveIntersectionFunctionWithSignatureAtIndex]
//   - [CaptureMTLIntersectionFunctionTable.SetOpaqueCurveIntersectionFunctionWithSignatureWithRange]
//   - [CaptureMTLIntersectionFunctionTable.SetOpaqueTriangleIntersectionFunctionWithSignatureAtIndex]
//   - [CaptureMTLIntersectionFunctionTable.SetOpaqueTriangleIntersectionFunctionWithSignatureWithRange]
//   - [CaptureMTLIntersectionFunctionTable.SetPurgeableState]
//   - [CaptureMTLIntersectionFunctionTable.SetVisibleFunctionTableAtBufferIndex]
//   - [CaptureMTLIntersectionFunctionTable.SetVisibleFunctionTablesWithBufferRange]
//   - [CaptureMTLIntersectionFunctionTable.StorageMode]
//   - [CaptureMTLIntersectionFunctionTable.StreamReference]
//   - [CaptureMTLIntersectionFunctionTable.Touch]
//   - [CaptureMTLIntersectionFunctionTable.TraceContext]
//   - [CaptureMTLIntersectionFunctionTable.TraceStream]
//   - [CaptureMTLIntersectionFunctionTable.UnfilteredResourceOptions]
//   - [CaptureMTLIntersectionFunctionTable.UniqueIdentifier]
//   - [CaptureMTLIntersectionFunctionTable.WaitUntilComplete]
//   - [CaptureMTLIntersectionFunctionTable.InitWithBaseObjectCaptureComputePipelineStateDescriptor]
//   - [CaptureMTLIntersectionFunctionTable.InitWithBaseObjectCaptureDeviceDescriptor]
//   - [CaptureMTLIntersectionFunctionTable.InitWithBaseObjectCaptureRenderPipelineStateDescriptor]
//   - [CaptureMTLIntersectionFunctionTable.DebugDescription]
//   - [CaptureMTLIntersectionFunctionTable.Description]
//   - [CaptureMTLIntersectionFunctionTable.Hash]
//   - [CaptureMTLIntersectionFunctionTable.Superclass]
type CaptureMTLIntersectionFunctionTable struct {
	objectivec.Object
}

// CaptureMTLIntersectionFunctionTableFromID constructs a [CaptureMTLIntersectionFunctionTable] from an objc.ID.
func CaptureMTLIntersectionFunctionTableFromID(id objc.ID) CaptureMTLIntersectionFunctionTable {
	return CaptureMTLIntersectionFunctionTable{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLIntersectionFunctionTable implements ICaptureMTLIntersectionFunctionTable.
var _ ICaptureMTLIntersectionFunctionTable = CaptureMTLIntersectionFunctionTable{}

// An interface definition for the [CaptureMTLIntersectionFunctionTable] class.
//
// # Methods
//
//   - [ICaptureMTLIntersectionFunctionTable.AllocatedSize]
//   - [ICaptureMTLIntersectionFunctionTable.AllocationID]
//   - [ICaptureMTLIntersectionFunctionTable.GetBaseObject]
//   - [ICaptureMTLIntersectionFunctionTable.BufferAddressAtIndex]
//   - [ICaptureMTLIntersectionFunctionTable.CpuCacheMode]
//   - [ICaptureMTLIntersectionFunctionTable.Device]
//   - [ICaptureMTLIntersectionFunctionTable.DoesAliasAllResourcesCount]
//   - [ICaptureMTLIntersectionFunctionTable.DoesAliasAnyResourcesCount]
//   - [ICaptureMTLIntersectionFunctionTable.DoesAliasResource]
//   - [ICaptureMTLIntersectionFunctionTable.FunctionArray]
//   - [ICaptureMTLIntersectionFunctionTable.GlobalBuffer]
//   - [ICaptureMTLIntersectionFunctionTable.GlobalBufferOffset]
//   - [ICaptureMTLIntersectionFunctionTable.GpuHandle]
//   - [ICaptureMTLIntersectionFunctionTable.GpuResourceID]
//   - [ICaptureMTLIntersectionFunctionTable.HazardTrackingMode]
//   - [ICaptureMTLIntersectionFunctionTable.Heap]
//   - [ICaptureMTLIntersectionFunctionTable.HeapOffset]
//   - [ICaptureMTLIntersectionFunctionTable.IsAliasable]
//   - [ICaptureMTLIntersectionFunctionTable.IsComplete]
//   - [ICaptureMTLIntersectionFunctionTable.IsPurgeable]
//   - [ICaptureMTLIntersectionFunctionTable.IsWriteComplete]
//   - [ICaptureMTLIntersectionFunctionTable.Label]
//   - [ICaptureMTLIntersectionFunctionTable.SetLabel]
//   - [ICaptureMTLIntersectionFunctionTable.MakeAliasable]
//   - [ICaptureMTLIntersectionFunctionTable.OriginalObject]
//   - [ICaptureMTLIntersectionFunctionTable.ProtectionOptions]
//   - [ICaptureMTLIntersectionFunctionTable.ResourceIndex]
//   - [ICaptureMTLIntersectionFunctionTable.ResourceOptions]
//   - [ICaptureMTLIntersectionFunctionTable.ResponsibleProcess]
//   - [ICaptureMTLIntersectionFunctionTable.SetResponsibleProcess]
//   - [ICaptureMTLIntersectionFunctionTable.SetBufferOffsetAtIndex]
//   - [ICaptureMTLIntersectionFunctionTable.SetBuffersOffsetsWithRange]
//   - [ICaptureMTLIntersectionFunctionTable.SetFunctionAtIndex]
//   - [ICaptureMTLIntersectionFunctionTable.SetFunctionsWithRange]
//   - [ICaptureMTLIntersectionFunctionTable.SetGlobalBuffer]
//   - [ICaptureMTLIntersectionFunctionTable.SetGlobalBufferOffset]
//   - [ICaptureMTLIntersectionFunctionTable.SetOpaqueCurveIntersectionFunctionWithSignatureAtIndex]
//   - [ICaptureMTLIntersectionFunctionTable.SetOpaqueCurveIntersectionFunctionWithSignatureWithRange]
//   - [ICaptureMTLIntersectionFunctionTable.SetOpaqueTriangleIntersectionFunctionWithSignatureAtIndex]
//   - [ICaptureMTLIntersectionFunctionTable.SetOpaqueTriangleIntersectionFunctionWithSignatureWithRange]
//   - [ICaptureMTLIntersectionFunctionTable.SetPurgeableState]
//   - [ICaptureMTLIntersectionFunctionTable.SetVisibleFunctionTableAtBufferIndex]
//   - [ICaptureMTLIntersectionFunctionTable.SetVisibleFunctionTablesWithBufferRange]
//   - [ICaptureMTLIntersectionFunctionTable.StorageMode]
//   - [ICaptureMTLIntersectionFunctionTable.StreamReference]
//   - [ICaptureMTLIntersectionFunctionTable.Touch]
//   - [ICaptureMTLIntersectionFunctionTable.TraceContext]
//   - [ICaptureMTLIntersectionFunctionTable.TraceStream]
//   - [ICaptureMTLIntersectionFunctionTable.UnfilteredResourceOptions]
//   - [ICaptureMTLIntersectionFunctionTable.UniqueIdentifier]
//   - [ICaptureMTLIntersectionFunctionTable.WaitUntilComplete]
//   - [ICaptureMTLIntersectionFunctionTable.InitWithBaseObjectCaptureComputePipelineStateDescriptor]
//   - [ICaptureMTLIntersectionFunctionTable.InitWithBaseObjectCaptureDeviceDescriptor]
//   - [ICaptureMTLIntersectionFunctionTable.InitWithBaseObjectCaptureRenderPipelineStateDescriptor]
//   - [ICaptureMTLIntersectionFunctionTable.DebugDescription]
//   - [ICaptureMTLIntersectionFunctionTable.Description]
//   - [ICaptureMTLIntersectionFunctionTable.Hash]
//   - [ICaptureMTLIntersectionFunctionTable.Superclass]
type ICaptureMTLIntersectionFunctionTable interface {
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
	GlobalBuffer() objectivec.IObject
	GlobalBufferOffset() uint64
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
	SetGlobalBuffer(buffer objectivec.IObject)
	SetGlobalBufferOffset(offset uint64)
	SetOpaqueCurveIntersectionFunctionWithSignatureAtIndex(signature uint64, index uint64)
	SetOpaqueCurveIntersectionFunctionWithSignatureWithRange(signature uint64, range_ foundation.NSRange)
	SetOpaqueTriangleIntersectionFunctionWithSignatureAtIndex(signature uint64, index uint64)
	SetOpaqueTriangleIntersectionFunctionWithSignatureWithRange(signature uint64, range_ foundation.NSRange)
	SetPurgeableState(state uint64) uint64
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
	InitWithBaseObjectCaptureComputePipelineStateDescriptor(object objectivec.IObject, state objectivec.IObject, descriptor objectivec.IObject) CaptureMTLIntersectionFunctionTable
	InitWithBaseObjectCaptureDeviceDescriptor(object objectivec.IObject, device objectivec.IObject, descriptor objectivec.IObject) CaptureMTLIntersectionFunctionTable
	InitWithBaseObjectCaptureRenderPipelineStateDescriptor(object objectivec.IObject, state objectivec.IObject, descriptor objectivec.IObject) CaptureMTLIntersectionFunctionTable
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLIntersectionFunctionTable) Init() CaptureMTLIntersectionFunctionTable {
	rv := objc.SendIfResponds[CaptureMTLIntersectionFunctionTable](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLIntersectionFunctionTable) Autorelease() CaptureMTLIntersectionFunctionTable {
	rv := objc.SendIfResponds[CaptureMTLIntersectionFunctionTable](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLIntersectionFunctionTable creates a new CaptureMTLIntersectionFunctionTable instance.
func NewCaptureMTLIntersectionFunctionTable() CaptureMTLIntersectionFunctionTable {
	class := getCaptureMTLIntersectionFunctionTableClass()
	rv := objc.SendIfResponds[CaptureMTLIntersectionFunctionTable](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLIntersectionFunctionTableWithBaseObjectCaptureComputePipelineStateDescriptor(object objectivec.IObject, state objectivec.IObject, descriptor objectivec.IObject) CaptureMTLIntersectionFunctionTable {
	instance := getCaptureMTLIntersectionFunctionTableClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureComputePipelineState:descriptor:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLIntersectionFunctionTable{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureComputePipelineState:descriptor:"), object, state, descriptor)
	return CaptureMTLIntersectionFunctionTableFromID(rv)
}

func NewCaptureMTLIntersectionFunctionTableWithBaseObjectCaptureDeviceDescriptor(object objectivec.IObject, device objectivec.IObject, descriptor objectivec.IObject) CaptureMTLIntersectionFunctionTable {
	instance := getCaptureMTLIntersectionFunctionTableClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:descriptor:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLIntersectionFunctionTable{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:descriptor:"), object, device, descriptor)
	return CaptureMTLIntersectionFunctionTableFromID(rv)
}

func NewCaptureMTLIntersectionFunctionTableWithBaseObjectCaptureRenderPipelineStateDescriptor(object objectivec.IObject, state objectivec.IObject, descriptor objectivec.IObject) CaptureMTLIntersectionFunctionTable {
	instance := getCaptureMTLIntersectionFunctionTableClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureRenderPipelineState:descriptor:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLIntersectionFunctionTable{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureRenderPipelineState:descriptor:"), object, state, descriptor)
	return CaptureMTLIntersectionFunctionTableFromID(rv)
}

func (c CaptureMTLIntersectionFunctionTable) BufferAddressAtIndex(index uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("bufferAddressAtIndex:"), index)
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) DoesAliasAllResourcesCount(resources []objectivec.IObject, count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasAllResources:count:"), objc.CArray(resources), count)
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) DoesAliasAnyResourcesCount(resources []objectivec.IObject, count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasAnyResources:count:"), objc.CArray(resources), count)
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) DoesAliasResource(resource objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasResource:"), resource)
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) GlobalBuffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("globalBuffer"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIntersectionFunctionTable) GlobalBufferOffset() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("globalBufferOffset"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) GpuHandle() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("gpuHandle"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) IsAliasable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isAliasable"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) IsComplete() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isComplete"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) IsPurgeable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isPurgeable"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) IsWriteComplete() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isWriteComplete"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) MakeAliasable() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("makeAliasable"))
}
func (c CaptureMTLIntersectionFunctionTable) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIntersectionFunctionTable) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceIndex"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) SetBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setBuffer:offset:atIndex:"), buffer, offset, index)
}
func (c CaptureMTLIntersectionFunctionTable) SetBuffersOffsetsWithRange(buffers *objc.ID, offsets *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setBuffers:offsets:withRange:"), unsafe.Pointer(buffers), unsafe.Pointer(offsets), range_)
}
func (c CaptureMTLIntersectionFunctionTable) SetFunctionAtIndex(function objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFunction:atIndex:"), function, index)
}
func (c CaptureMTLIntersectionFunctionTable) SetFunctionsWithRange(functions *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFunctions:withRange:"), unsafe.Pointer(functions), range_)
}
func (c CaptureMTLIntersectionFunctionTable) SetGlobalBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setGlobalBuffer:"), buffer)
}
func (c CaptureMTLIntersectionFunctionTable) SetGlobalBufferOffset(offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setGlobalBufferOffset:"), offset)
}
func (c CaptureMTLIntersectionFunctionTable) SetOpaqueCurveIntersectionFunctionWithSignatureAtIndex(signature uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOpaqueCurveIntersectionFunctionWithSignature:atIndex:"), signature, index)
}
func (c CaptureMTLIntersectionFunctionTable) SetOpaqueCurveIntersectionFunctionWithSignatureWithRange(signature uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOpaqueCurveIntersectionFunctionWithSignature:withRange:"), signature, range_)
}
func (c CaptureMTLIntersectionFunctionTable) SetOpaqueTriangleIntersectionFunctionWithSignatureAtIndex(signature uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOpaqueTriangleIntersectionFunctionWithSignature:atIndex:"), signature, index)
}
func (c CaptureMTLIntersectionFunctionTable) SetOpaqueTriangleIntersectionFunctionWithSignatureWithRange(signature uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOpaqueTriangleIntersectionFunctionWithSignature:withRange:"), signature, range_)
}
func (c CaptureMTLIntersectionFunctionTable) SetPurgeableState(state uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("setPurgeableState:"), state)
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) SetVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (c CaptureMTLIntersectionFunctionTable) SetVisibleFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setVisibleFunctionTables:withBufferRange:"), unsafe.Pointer(tables), range_)
}
func (c CaptureMTLIntersectionFunctionTable) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLIntersectionFunctionTable) UniqueIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("uniqueIdentifier"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) WaitUntilComplete() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitUntilComplete"))
}
func (c CaptureMTLIntersectionFunctionTable) InitWithBaseObjectCaptureComputePipelineStateDescriptor(object objectivec.IObject, state objectivec.IObject, descriptor objectivec.IObject) CaptureMTLIntersectionFunctionTable {
	rv := objc.SendIfResponds[CaptureMTLIntersectionFunctionTable](c.ID, objc.Sel("initWithBaseObject:captureComputePipelineState:descriptor:"), object, state, descriptor)
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) InitWithBaseObjectCaptureDeviceDescriptor(object objectivec.IObject, device objectivec.IObject, descriptor objectivec.IObject) CaptureMTLIntersectionFunctionTable {
	rv := objc.SendIfResponds[CaptureMTLIntersectionFunctionTable](c.ID, objc.Sel("initWithBaseObject:captureDevice:descriptor:"), object, device, descriptor)
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) InitWithBaseObjectCaptureRenderPipelineStateDescriptor(object objectivec.IObject, state objectivec.IObject, descriptor objectivec.IObject) CaptureMTLIntersectionFunctionTable {
	rv := objc.SendIfResponds[CaptureMTLIntersectionFunctionTable](c.ID, objc.Sel("initWithBaseObject:captureRenderPipelineState:descriptor:"), object, state, descriptor)
	return rv
}

func (c CaptureMTLIntersectionFunctionTable) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocatedSize"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) AllocationID() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocationID"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) CpuCacheMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("cpuCacheMode"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIntersectionFunctionTable) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIntersectionFunctionTable) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) FunctionArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("functionArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLIntersectionFunctionTable) GpuResourceID() metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](c.ID, objc.Sel("gpuResourceID"))
	return metal.MTLResourceID(rv)
}
func (c CaptureMTLIntersectionFunctionTable) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) HazardTrackingMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hazardTrackingMode"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) Heap() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("heap"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) HeapOffset() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("heapOffset"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIntersectionFunctionTable) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLIntersectionFunctionTable) ProtectionOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("protectionOptions"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) ResourceOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceOptions"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) ResponsibleProcess() int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("responsibleProcess"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) SetResponsibleProcess(value int32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setResponsibleProcess:"), value)
}
func (c CaptureMTLIntersectionFunctionTable) StorageMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("storageMode"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLIntersectionFunctionTable) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLIntersectionFunctionTable) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
func (c CaptureMTLIntersectionFunctionTable) UnfilteredResourceOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("unfilteredResourceOptions"))
	return rv
}
