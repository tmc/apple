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

// The class instance for the [CaptureMTLTensor] class.
var (
	_CaptureMTLTensorClass     CaptureMTLTensorClass
	_CaptureMTLTensorClassOnce sync.Once
)

func getCaptureMTLTensorClass() CaptureMTLTensorClass {
	_CaptureMTLTensorClassOnce.Do(func() {
		_CaptureMTLTensorClass = CaptureMTLTensorClass{class: objc.GetClass("CaptureMTLTensor")}
	})
	return _CaptureMTLTensorClass
}

// GetCaptureMTLTensorClass returns the class object for CaptureMTLTensor.
func GetCaptureMTLTensorClass() CaptureMTLTensorClass {
	return getCaptureMTLTensorClass()
}

type CaptureMTLTensorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLTensorClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLTensorClass) Alloc() CaptureMTLTensor {
	rv := objc.SendIfResponds[CaptureMTLTensor](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLTensor.AllocatedSize]
//   - [CaptureMTLTensor.AllocationID]
//   - [CaptureMTLTensor.AuxiliaryPlanes]
//   - [CaptureMTLTensor.GetBaseObject]
//   - [CaptureMTLTensor.Buffer]
//   - [CaptureMTLTensor.BufferOffset]
//   - [CaptureMTLTensor.CpuCacheMode]
//   - [CaptureMTLTensor.DataType]
//   - [CaptureMTLTensor.Device]
//   - [CaptureMTLTensor.Dimensions]
//   - [CaptureMTLTensor.DoesAliasAllResourcesCount]
//   - [CaptureMTLTensor.DoesAliasAnyResourcesCount]
//   - [CaptureMTLTensor.DoesAliasResource]
//   - [CaptureMTLTensor.GetBytesStridesFromSliceOriginSliceDimensions]
//   - [CaptureMTLTensor.GetBytesStridesFromSliceOriginSliceDimensionsPlane]
//   - [CaptureMTLTensor.GpuResourceID]
//   - [CaptureMTLTensor.HazardTrackingMode]
//   - [CaptureMTLTensor.Heap]
//   - [CaptureMTLTensor.HeapOffset]
//   - [CaptureMTLTensor.IsAliasable]
//   - [CaptureMTLTensor.IsComplete]
//   - [CaptureMTLTensor.IsPurgeable]
//   - [CaptureMTLTensor.IsTensorViewableWithReshapedDescriptor]
//   - [CaptureMTLTensor.IsWriteComplete]
//   - [CaptureMTLTensor.Label]
//   - [CaptureMTLTensor.SetLabel]
//   - [CaptureMTLTensor.MakeAliasable]
//   - [CaptureMTLTensor.NewTensorViewWithReshapedDescriptorError]
//   - [CaptureMTLTensor.NewTensorViewWithSliceError]
//   - [CaptureMTLTensor.Offset]
//   - [CaptureMTLTensor.OriginalObject]
//   - [CaptureMTLTensor.ParentTensor]
//   - [CaptureMTLTensor.ProtectionOptions]
//   - [CaptureMTLTensor.ReplaceSliceOriginSliceDimensionsPlaneWithBytesStrides]
//   - [CaptureMTLTensor.ReplaceSliceOriginSliceDimensionsWithBytesStrides]
//   - [CaptureMTLTensor.ResourceIndex]
//   - [CaptureMTLTensor.ResourceOptions]
//   - [CaptureMTLTensor.ResponsibleProcess]
//   - [CaptureMTLTensor.SetResponsibleProcess]
//   - [CaptureMTLTensor.SetOwnerWithIdentity]
//   - [CaptureMTLTensor.SetPurgeableState]
//   - [CaptureMTLTensor.StorageMode]
//   - [CaptureMTLTensor.StreamReference]
//   - [CaptureMTLTensor.Strides]
//   - [CaptureMTLTensor.Touch]
//   - [CaptureMTLTensor.TraceContext]
//   - [CaptureMTLTensor.TraceStream]
//   - [CaptureMTLTensor.UnfilteredResourceOptions]
//   - [CaptureMTLTensor.Usage]
//   - [CaptureMTLTensor.WaitUntilComplete]
//   - [CaptureMTLTensor.WrapAuxiliaryPlanesWithAttachments]
//   - [CaptureMTLTensor.InitWithBaseObjectAttachments]
//   - [CaptureMTLTensor.InitWithBaseObjectCaptureBuffer]
//   - [CaptureMTLTensor.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLTensor.InitWithBaseObjectCaptureTensor]
//   - [CaptureMTLTensor.DebugDescription]
//   - [CaptureMTLTensor.Description]
//   - [CaptureMTLTensor.Hash]
//   - [CaptureMTLTensor.Superclass]
type CaptureMTLTensor struct {
	objectivec.Object
}

// CaptureMTLTensorFromID constructs a [CaptureMTLTensor] from an objc.ID.
func CaptureMTLTensorFromID(id objc.ID) CaptureMTLTensor {
	return CaptureMTLTensor{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLTensor implements ICaptureMTLTensor.
var _ ICaptureMTLTensor = CaptureMTLTensor{}

// An interface definition for the [CaptureMTLTensor] class.
//
// # Methods
//
//   - [ICaptureMTLTensor.AllocatedSize]
//   - [ICaptureMTLTensor.AllocationID]
//   - [ICaptureMTLTensor.AuxiliaryPlanes]
//   - [ICaptureMTLTensor.GetBaseObject]
//   - [ICaptureMTLTensor.Buffer]
//   - [ICaptureMTLTensor.BufferOffset]
//   - [ICaptureMTLTensor.CpuCacheMode]
//   - [ICaptureMTLTensor.DataType]
//   - [ICaptureMTLTensor.Device]
//   - [ICaptureMTLTensor.Dimensions]
//   - [ICaptureMTLTensor.DoesAliasAllResourcesCount]
//   - [ICaptureMTLTensor.DoesAliasAnyResourcesCount]
//   - [ICaptureMTLTensor.DoesAliasResource]
//   - [ICaptureMTLTensor.GetBytesStridesFromSliceOriginSliceDimensions]
//   - [ICaptureMTLTensor.GetBytesStridesFromSliceOriginSliceDimensionsPlane]
//   - [ICaptureMTLTensor.GpuResourceID]
//   - [ICaptureMTLTensor.HazardTrackingMode]
//   - [ICaptureMTLTensor.Heap]
//   - [ICaptureMTLTensor.HeapOffset]
//   - [ICaptureMTLTensor.IsAliasable]
//   - [ICaptureMTLTensor.IsComplete]
//   - [ICaptureMTLTensor.IsPurgeable]
//   - [ICaptureMTLTensor.IsTensorViewableWithReshapedDescriptor]
//   - [ICaptureMTLTensor.IsWriteComplete]
//   - [ICaptureMTLTensor.Label]
//   - [ICaptureMTLTensor.SetLabel]
//   - [ICaptureMTLTensor.MakeAliasable]
//   - [ICaptureMTLTensor.NewTensorViewWithReshapedDescriptorError]
//   - [ICaptureMTLTensor.NewTensorViewWithSliceError]
//   - [ICaptureMTLTensor.Offset]
//   - [ICaptureMTLTensor.OriginalObject]
//   - [ICaptureMTLTensor.ParentTensor]
//   - [ICaptureMTLTensor.ProtectionOptions]
//   - [ICaptureMTLTensor.ReplaceSliceOriginSliceDimensionsPlaneWithBytesStrides]
//   - [ICaptureMTLTensor.ReplaceSliceOriginSliceDimensionsWithBytesStrides]
//   - [ICaptureMTLTensor.ResourceIndex]
//   - [ICaptureMTLTensor.ResourceOptions]
//   - [ICaptureMTLTensor.ResponsibleProcess]
//   - [ICaptureMTLTensor.SetResponsibleProcess]
//   - [ICaptureMTLTensor.SetOwnerWithIdentity]
//   - [ICaptureMTLTensor.SetPurgeableState]
//   - [ICaptureMTLTensor.StorageMode]
//   - [ICaptureMTLTensor.StreamReference]
//   - [ICaptureMTLTensor.Strides]
//   - [ICaptureMTLTensor.Touch]
//   - [ICaptureMTLTensor.TraceContext]
//   - [ICaptureMTLTensor.TraceStream]
//   - [ICaptureMTLTensor.UnfilteredResourceOptions]
//   - [ICaptureMTLTensor.Usage]
//   - [ICaptureMTLTensor.WaitUntilComplete]
//   - [ICaptureMTLTensor.WrapAuxiliaryPlanesWithAttachments]
//   - [ICaptureMTLTensor.InitWithBaseObjectAttachments]
//   - [ICaptureMTLTensor.InitWithBaseObjectCaptureBuffer]
//   - [ICaptureMTLTensor.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLTensor.InitWithBaseObjectCaptureTensor]
//   - [ICaptureMTLTensor.DebugDescription]
//   - [ICaptureMTLTensor.Description]
//   - [ICaptureMTLTensor.Hash]
//   - [ICaptureMTLTensor.Superclass]
type ICaptureMTLTensor interface {
	objectivec.IObject

	// Topic: Methods

	AllocatedSize() uint64
	AllocationID() uint64
	AuxiliaryPlanes() foundation.INSArray
	GetBaseObject() unsafe.Pointer
	Buffer() unsafe.Pointer
	BufferOffset() uint64
	CpuCacheMode() uint64
	DataType() int64
	Device() unsafe.Pointer
	Dimensions() metal.MTLTensorExtents
	DoesAliasAllResourcesCount(resources []objectivec.IObject, count uint64) bool
	DoesAliasAnyResourcesCount(resources []objectivec.IObject, count uint64) bool
	DoesAliasResource(resource objectivec.IObject) bool
	GetBytesStridesFromSliceOriginSliceDimensions(bytes unsafe.Pointer, strides objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject)
	GetBytesStridesFromSliceOriginSliceDimensionsPlane(bytes unsafe.Pointer, strides objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject, plane int64)
	GpuResourceID() metal.MTLResourceID
	HazardTrackingMode() uint64
	Heap() unsafe.Pointer
	HeapOffset() uint64
	IsAliasable() bool
	IsComplete() bool
	IsPurgeable() bool
	IsTensorViewableWithReshapedDescriptor(descriptor objectivec.IObject) bool
	IsWriteComplete() bool
	Label() string
	SetLabel(value string)
	MakeAliasable()
	NewTensorViewWithReshapedDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewTensorViewWithSliceError(slice MTLTensorSlice) (objectivec.IObject, error)
	Offset() uint64
	OriginalObject() objectivec.IObject
	ParentTensor() objectivec.IObject
	ProtectionOptions() uint64
	ReplaceSliceOriginSliceDimensionsPlaneWithBytesStrides(origin objectivec.IObject, dimensions objectivec.IObject, plane int64, bytes unsafe.Pointer, strides objectivec.IObject)
	ReplaceSliceOriginSliceDimensionsWithBytesStrides(origin objectivec.IObject, dimensions objectivec.IObject, bytes unsafe.Pointer, strides objectivec.IObject)
	ResourceIndex() uint64
	ResourceOptions() uint64
	ResponsibleProcess() int32
	SetResponsibleProcess(value int32)
	SetOwnerWithIdentity(identity uint32) int32
	SetPurgeableState(state uint64) uint64
	StorageMode() uint64
	StreamReference() uint64
	Strides() metal.MTLTensorExtents
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	UnfilteredResourceOptions() uint64
	Usage() uint64
	WaitUntilComplete()
	WrapAuxiliaryPlanesWithAttachments(attachments objectivec.IObject)
	InitWithBaseObjectAttachments(object objectivec.IObject, attachments objectivec.IObject) CaptureMTLTensor
	InitWithBaseObjectCaptureBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLTensor
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLTensor
	InitWithBaseObjectCaptureTensor(object objectivec.IObject, tensor objectivec.IObject) CaptureMTLTensor
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLTensor) Init() CaptureMTLTensor {
	rv := objc.SendIfResponds[CaptureMTLTensor](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLTensor) Autorelease() CaptureMTLTensor {
	rv := objc.SendIfResponds[CaptureMTLTensor](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLTensor creates a new CaptureMTLTensor instance.
func NewCaptureMTLTensor() CaptureMTLTensor {
	class := getCaptureMTLTensorClass()
	rv := objc.SendIfResponds[CaptureMTLTensor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLTensorWithBaseObjectAttachments(object objectivec.IObject, attachments objectivec.IObject) CaptureMTLTensor {
	instance := getCaptureMTLTensorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:attachments:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLTensor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:attachments:"), object, attachments)
	return CaptureMTLTensorFromID(rv)
}

func NewCaptureMTLTensorWithBaseObjectCaptureBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLTensor {
	instance := getCaptureMTLTensorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLTensor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureBuffer:"), object, buffer)
	return CaptureMTLTensorFromID(rv)
}

func NewCaptureMTLTensorWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLTensor {
	instance := getCaptureMTLTensorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLTensor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLTensorFromID(rv)
}

func NewCaptureMTLTensorWithBaseObjectCaptureTensor(object objectivec.IObject, tensor objectivec.IObject) CaptureMTLTensor {
	instance := getCaptureMTLTensorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureTensor:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLTensor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureTensor:"), object, tensor)
	return CaptureMTLTensorFromID(rv)
}

func (c CaptureMTLTensor) DoesAliasAllResourcesCount(resources []objectivec.IObject, count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasAllResources:count:"), objc.CArray(resources), count)
	return rv
}
func (c CaptureMTLTensor) DoesAliasAnyResourcesCount(resources []objectivec.IObject, count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasAnyResources:count:"), objc.CArray(resources), count)
	return rv
}
func (c CaptureMTLTensor) DoesAliasResource(resource objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasResource:"), resource)
	return rv
}
func (c CaptureMTLTensor) GetBytesStridesFromSliceOriginSliceDimensions(bytes unsafe.Pointer, strides objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("getBytes:strides:fromSliceOrigin:sliceDimensions:"), bytes, strides, origin, dimensions)
}
func (c CaptureMTLTensor) GetBytesStridesFromSliceOriginSliceDimensionsPlane(bytes unsafe.Pointer, strides objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject, plane int64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("getBytes:strides:fromSliceOrigin:sliceDimensions:plane:"), bytes, strides, origin, dimensions, plane)
}
func (c CaptureMTLTensor) IsAliasable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isAliasable"))
	return rv
}
func (c CaptureMTLTensor) IsComplete() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isComplete"))
	return rv
}
func (c CaptureMTLTensor) IsPurgeable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isPurgeable"))
	return rv
}
func (c CaptureMTLTensor) IsTensorViewableWithReshapedDescriptor(descriptor objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isTensorViewableWithReshapedDescriptor:"), descriptor)
	return rv
}
func (c CaptureMTLTensor) IsWriteComplete() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isWriteComplete"))
	return rv
}
func (c CaptureMTLTensor) MakeAliasable() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("makeAliasable"))
}
func (c CaptureMTLTensor) NewTensorViewWithReshapedDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTensorViewWithReshapedDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLTensor) NewTensorViewWithSliceError(slice MTLTensorSlice) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTensorViewWithSlice:error:"), slice, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLTensor) Offset() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("offset"))
	return rv
}
func (c CaptureMTLTensor) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLTensor) ParentTensor() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("parentTensor"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLTensor) ReplaceSliceOriginSliceDimensionsPlaneWithBytesStrides(origin objectivec.IObject, dimensions objectivec.IObject, plane int64, bytes unsafe.Pointer, strides objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("replaceSliceOrigin:sliceDimensions:plane:withBytes:strides:"), origin, dimensions, plane, bytes, strides)
}
func (c CaptureMTLTensor) ReplaceSliceOriginSliceDimensionsWithBytesStrides(origin objectivec.IObject, dimensions objectivec.IObject, bytes unsafe.Pointer, strides objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("replaceSliceOrigin:sliceDimensions:withBytes:strides:"), origin, dimensions, bytes, strides)
}
func (c CaptureMTLTensor) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceIndex"))
	return rv
}
func (c CaptureMTLTensor) SetOwnerWithIdentity(identity uint32) int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("setOwnerWithIdentity:"), identity)
	return rv
}
func (c CaptureMTLTensor) SetPurgeableState(state uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("setPurgeableState:"), state)
	return rv
}
func (c CaptureMTLTensor) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLTensor) WaitUntilComplete() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitUntilComplete"))
}
func (c CaptureMTLTensor) WrapAuxiliaryPlanesWithAttachments(attachments objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("wrapAuxiliaryPlanesWithAttachments:"), attachments)
}
func (c CaptureMTLTensor) InitWithBaseObjectAttachments(object objectivec.IObject, attachments objectivec.IObject) CaptureMTLTensor {
	rv := objc.SendIfResponds[CaptureMTLTensor](c.ID, objc.Sel("initWithBaseObject:attachments:"), object, attachments)
	return rv
}
func (c CaptureMTLTensor) InitWithBaseObjectCaptureBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLTensor {
	rv := objc.SendIfResponds[CaptureMTLTensor](c.ID, objc.Sel("initWithBaseObject:captureBuffer:"), object, buffer)
	return rv
}
func (c CaptureMTLTensor) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLTensor {
	rv := objc.SendIfResponds[CaptureMTLTensor](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}
func (c CaptureMTLTensor) InitWithBaseObjectCaptureTensor(object objectivec.IObject, tensor objectivec.IObject) CaptureMTLTensor {
	rv := objc.SendIfResponds[CaptureMTLTensor](c.ID, objc.Sel("initWithBaseObject:captureTensor:"), object, tensor)
	return rv
}

func (c CaptureMTLTensor) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocatedSize"))
	return rv
}
func (c CaptureMTLTensor) AllocationID() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocationID"))
	return rv
}
func (c CaptureMTLTensor) AuxiliaryPlanes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("auxiliaryPlanes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLTensor) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLTensor) Buffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("buffer"))
	return rv
}
func (c CaptureMTLTensor) BufferOffset() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("bufferOffset"))
	return rv
}
func (c CaptureMTLTensor) CpuCacheMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("cpuCacheMode"))
	return rv
}
func (c CaptureMTLTensor) DataType() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("dataType"))
	return rv
}
func (c CaptureMTLTensor) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLTensor) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLTensor) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLTensor) Dimensions() metal.MTLTensorExtents {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("dimensions"))
	return metal.MTLTensorExtentsFromID(objc.ID(rv))
}
func (c CaptureMTLTensor) GpuResourceID() metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](c.ID, objc.Sel("gpuResourceID"))
	return metal.MTLResourceID(rv)
}
func (c CaptureMTLTensor) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLTensor) HazardTrackingMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hazardTrackingMode"))
	return rv
}
func (c CaptureMTLTensor) Heap() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("heap"))
	return rv
}
func (c CaptureMTLTensor) HeapOffset() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("heapOffset"))
	return rv
}
func (c CaptureMTLTensor) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLTensor) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLTensor) ProtectionOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("protectionOptions"))
	return rv
}
func (c CaptureMTLTensor) ResourceOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceOptions"))
	return rv
}
func (c CaptureMTLTensor) ResponsibleProcess() int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("responsibleProcess"))
	return rv
}
func (c CaptureMTLTensor) SetResponsibleProcess(value int32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setResponsibleProcess:"), value)
}
func (c CaptureMTLTensor) StorageMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("storageMode"))
	return rv
}
func (c CaptureMTLTensor) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLTensor) Strides() metal.MTLTensorExtents {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("strides"))
	return metal.MTLTensorExtentsFromID(objc.ID(rv))
}
func (c CaptureMTLTensor) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLTensor) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLTensor) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
func (c CaptureMTLTensor) UnfilteredResourceOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("unfilteredResourceOptions"))
	return rv
}
func (c CaptureMTLTensor) Usage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("usage"))
	return rv
}
