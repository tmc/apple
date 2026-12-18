// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLBuffer] class.
var (
	_CaptureMTLBufferClass     CaptureMTLBufferClass
	_CaptureMTLBufferClassOnce sync.Once
)

func getCaptureMTLBufferClass() CaptureMTLBufferClass {
	_CaptureMTLBufferClassOnce.Do(func() {
		_CaptureMTLBufferClass = CaptureMTLBufferClass{class: objc.GetClass("CaptureMTLBuffer")}
	})
	return _CaptureMTLBufferClass
}

// GetCaptureMTLBufferClass returns the class object for CaptureMTLBuffer.
func GetCaptureMTLBufferClass() CaptureMTLBufferClass {
	return getCaptureMTLBufferClass()
}

type CaptureMTLBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLBufferClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLBufferClass) Alloc() CaptureMTLBuffer {
	rv := objc.SendIfResponds[CaptureMTLBuffer](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLBuffer._aneIOSurface]
//   - [CaptureMTLBuffer._quicklookData]
//   - [CaptureMTLBuffer.AddDebugMarkerRange]
//   - [CaptureMTLBuffer.AllocatedSize]
//   - [CaptureMTLBuffer.AllocationID]
//   - [CaptureMTLBuffer.GetBaseObject]
//   - [CaptureMTLBuffer.CaptureDevice]
//   - [CaptureMTLBuffer.Contents]
//   - [CaptureMTLBuffer.CpuCacheMode]
//   - [CaptureMTLBuffer.Device]
//   - [CaptureMTLBuffer.DidModifyRange]
//   - [CaptureMTLBuffer.DoesAliasAllResourcesCount]
//   - [CaptureMTLBuffer.DoesAliasAnyResourcesCount]
//   - [CaptureMTLBuffer.DoesAliasResource]
//   - [CaptureMTLBuffer.GpuAddress]
//   - [CaptureMTLBuffer.HazardTrackingMode]
//   - [CaptureMTLBuffer.Heap]
//   - [CaptureMTLBuffer.HeapOffset]
//   - [CaptureMTLBuffer.Iosurface]
//   - [CaptureMTLBuffer.IsAliasable]
//   - [CaptureMTLBuffer.IsComplete]
//   - [CaptureMTLBuffer.IsPurgeable]
//   - [CaptureMTLBuffer.IsWriteComplete]
//   - [CaptureMTLBuffer.Label]
//   - [CaptureMTLBuffer.SetLabel]
//   - [CaptureMTLBuffer.Length]
//   - [CaptureMTLBuffer.MakeAliasable]
//   - [CaptureMTLBuffer.NewLinearTextureWithDescriptorOffsetBytesPerRowBytesPerImage]
//   - [CaptureMTLBuffer.NewRemoteBufferViewForDevice]
//   - [CaptureMTLBuffer.NewTensorWithDescriptorOffsetError]
//   - [CaptureMTLBuffer.NewTextureWithDescriptorOffsetBytesPerRow]
//   - [CaptureMTLBuffer.NewTiledTextureWithDescriptorOffsetBytesPerRow]
//   - [CaptureMTLBuffer.OriginalObject]
//   - [CaptureMTLBuffer.ParentGPUAddress]
//   - [CaptureMTLBuffer.SetParentGPUAddress]
//   - [CaptureMTLBuffer.ParentGPUSize]
//   - [CaptureMTLBuffer.SetParentGPUSize]
//   - [CaptureMTLBuffer.RemoteStorageBuffer]
//   - [CaptureMTLBuffer.RemoveAllDebugMarkers]
//   - [CaptureMTLBuffer.ResourceIndex]
//   - [CaptureMTLBuffer.ResourceOptions]
//   - [CaptureMTLBuffer.ResponsibleProcess]
//   - [CaptureMTLBuffer.SetResponsibleProcess]
//   - [CaptureMTLBuffer.SetPurgeableState]
//   - [CaptureMTLBuffer.SparseBufferTier]
//   - [CaptureMTLBuffer.StorageMode]
//   - [CaptureMTLBuffer.StreamReference]
//   - [CaptureMTLBuffer.Touch]
//   - [CaptureMTLBuffer.TraceContext]
//   - [CaptureMTLBuffer.TraceStream]
//   - [CaptureMTLBuffer.UnfilteredResourceOptions]
//   - [CaptureMTLBuffer.WaitUntilComplete]
//   - [CaptureMTLBuffer.InitWithBaseObjectCaptureBuffer]
//   - [CaptureMTLBuffer.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLBuffer.InitWithBaseObjectCaptureHeap]
//   - [CaptureMTLBuffer.DebugDescription]
//   - [CaptureMTLBuffer.Description]
//   - [CaptureMTLBuffer.Hash]
//   - [CaptureMTLBuffer.Superclass]
type CaptureMTLBuffer struct {
	objectivec.Object
}

// CaptureMTLBufferFromID constructs a [CaptureMTLBuffer] from an objc.ID.
func CaptureMTLBufferFromID(id objc.ID) CaptureMTLBuffer {
	return CaptureMTLBuffer{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLBuffer implements ICaptureMTLBuffer.
var _ ICaptureMTLBuffer = CaptureMTLBuffer{}

// An interface definition for the [CaptureMTLBuffer] class.
//
// # Methods
//
//   - [ICaptureMTLBuffer._aneIOSurface]
//   - [ICaptureMTLBuffer._quicklookData]
//   - [ICaptureMTLBuffer.AddDebugMarkerRange]
//   - [ICaptureMTLBuffer.AllocatedSize]
//   - [ICaptureMTLBuffer.AllocationID]
//   - [ICaptureMTLBuffer.GetBaseObject]
//   - [ICaptureMTLBuffer.CaptureDevice]
//   - [ICaptureMTLBuffer.Contents]
//   - [ICaptureMTLBuffer.CpuCacheMode]
//   - [ICaptureMTLBuffer.Device]
//   - [ICaptureMTLBuffer.DidModifyRange]
//   - [ICaptureMTLBuffer.DoesAliasAllResourcesCount]
//   - [ICaptureMTLBuffer.DoesAliasAnyResourcesCount]
//   - [ICaptureMTLBuffer.DoesAliasResource]
//   - [ICaptureMTLBuffer.GpuAddress]
//   - [ICaptureMTLBuffer.HazardTrackingMode]
//   - [ICaptureMTLBuffer.Heap]
//   - [ICaptureMTLBuffer.HeapOffset]
//   - [ICaptureMTLBuffer.Iosurface]
//   - [ICaptureMTLBuffer.IsAliasable]
//   - [ICaptureMTLBuffer.IsComplete]
//   - [ICaptureMTLBuffer.IsPurgeable]
//   - [ICaptureMTLBuffer.IsWriteComplete]
//   - [ICaptureMTLBuffer.Label]
//   - [ICaptureMTLBuffer.SetLabel]
//   - [ICaptureMTLBuffer.Length]
//   - [ICaptureMTLBuffer.MakeAliasable]
//   - [ICaptureMTLBuffer.NewLinearTextureWithDescriptorOffsetBytesPerRowBytesPerImage]
//   - [ICaptureMTLBuffer.NewRemoteBufferViewForDevice]
//   - [ICaptureMTLBuffer.NewTensorWithDescriptorOffsetError]
//   - [ICaptureMTLBuffer.NewTextureWithDescriptorOffsetBytesPerRow]
//   - [ICaptureMTLBuffer.NewTiledTextureWithDescriptorOffsetBytesPerRow]
//   - [ICaptureMTLBuffer.OriginalObject]
//   - [ICaptureMTLBuffer.ParentGPUAddress]
//   - [ICaptureMTLBuffer.SetParentGPUAddress]
//   - [ICaptureMTLBuffer.ParentGPUSize]
//   - [ICaptureMTLBuffer.SetParentGPUSize]
//   - [ICaptureMTLBuffer.RemoteStorageBuffer]
//   - [ICaptureMTLBuffer.RemoveAllDebugMarkers]
//   - [ICaptureMTLBuffer.ResourceIndex]
//   - [ICaptureMTLBuffer.ResourceOptions]
//   - [ICaptureMTLBuffer.ResponsibleProcess]
//   - [ICaptureMTLBuffer.SetResponsibleProcess]
//   - [ICaptureMTLBuffer.SetPurgeableState]
//   - [ICaptureMTLBuffer.SparseBufferTier]
//   - [ICaptureMTLBuffer.StorageMode]
//   - [ICaptureMTLBuffer.StreamReference]
//   - [ICaptureMTLBuffer.Touch]
//   - [ICaptureMTLBuffer.TraceContext]
//   - [ICaptureMTLBuffer.TraceStream]
//   - [ICaptureMTLBuffer.UnfilteredResourceOptions]
//   - [ICaptureMTLBuffer.WaitUntilComplete]
//   - [ICaptureMTLBuffer.InitWithBaseObjectCaptureBuffer]
//   - [ICaptureMTLBuffer.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLBuffer.InitWithBaseObjectCaptureHeap]
//   - [ICaptureMTLBuffer.DebugDescription]
//   - [ICaptureMTLBuffer.Description]
//   - [ICaptureMTLBuffer.Hash]
//   - [ICaptureMTLBuffer.Superclass]
type ICaptureMTLBuffer interface {
	objectivec.IObject

	// Topic: Methods

	_aneIOSurface() iosurface.IOSurfaceRef
	_quicklookData() objectivec.IObject
	AddDebugMarkerRange(marker objectivec.IObject, range_ foundation.NSRange)
	AllocatedSize() uint64
	AllocationID() uint64
	GetBaseObject() unsafe.Pointer
	CaptureDevice() ICaptureMTLDevice
	Contents() unsafe.Pointer
	CpuCacheMode() uint64
	Device() unsafe.Pointer
	DidModifyRange(range_ foundation.NSRange)
	DoesAliasAllResourcesCount(resources []objectivec.IObject, count uint64) bool
	DoesAliasAnyResourcesCount(resources []objectivec.IObject, count uint64) bool
	DoesAliasResource(resource objectivec.IObject) bool
	GpuAddress() uint64
	HazardTrackingMode() uint64
	Heap() unsafe.Pointer
	HeapOffset() uint64
	Iosurface() iosurface.IOSurfaceRef
	IsAliasable() bool
	IsComplete() bool
	IsPurgeable() bool
	IsWriteComplete() bool
	Label() string
	SetLabel(value string)
	Length() uint64
	MakeAliasable()
	NewLinearTextureWithDescriptorOffsetBytesPerRowBytesPerImage(descriptor objectivec.IObject, offset uint64, row uint64, image uint64) objectivec.IObject
	NewRemoteBufferViewForDevice(device objectivec.IObject) objectivec.IObject
	NewTensorWithDescriptorOffsetError(descriptor objectivec.IObject, offset uint64) (objectivec.IObject, error)
	NewTextureWithDescriptorOffsetBytesPerRow(descriptor objectivec.IObject, offset uint64, row uint64) objectivec.IObject
	NewTiledTextureWithDescriptorOffsetBytesPerRow(descriptor objectivec.IObject, offset uint64, row uint64) objectivec.IObject
	OriginalObject() objectivec.IObject
	ParentGPUAddress() uint64
	SetParentGPUAddress(value uint64)
	ParentGPUSize() uint64
	SetParentGPUSize(value uint64)
	RemoteStorageBuffer() unsafe.Pointer
	RemoveAllDebugMarkers()
	ResourceIndex() uint64
	ResourceOptions() uint64
	ResponsibleProcess() int32
	SetResponsibleProcess(value int32)
	SetPurgeableState(state uint64) uint64
	SparseBufferTier() int64
	StorageMode() uint64
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	UnfilteredResourceOptions() uint64
	WaitUntilComplete()
	InitWithBaseObjectCaptureBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLBuffer
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLBuffer
	InitWithBaseObjectCaptureHeap(object objectivec.IObject, heap objectivec.IObject) CaptureMTLBuffer
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLBuffer) Init() CaptureMTLBuffer {
	rv := objc.SendIfResponds[CaptureMTLBuffer](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLBuffer) Autorelease() CaptureMTLBuffer {
	rv := objc.SendIfResponds[CaptureMTLBuffer](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLBuffer creates a new CaptureMTLBuffer instance.
func NewCaptureMTLBuffer() CaptureMTLBuffer {
	class := getCaptureMTLBufferClass()
	rv := objc.SendIfResponds[CaptureMTLBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLBufferWithBaseObjectCaptureBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLBuffer {
	instance := getCaptureMTLBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureBuffer:"), object, buffer)
	return CaptureMTLBufferFromID(rv)
}

func NewCaptureMTLBufferWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLBuffer {
	instance := getCaptureMTLBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLBufferFromID(rv)
}

func NewCaptureMTLBufferWithBaseObjectCaptureHeap(object objectivec.IObject, heap objectivec.IObject) CaptureMTLBuffer {
	instance := getCaptureMTLBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureHeap:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureHeap:"), object, heap)
	return CaptureMTLBufferFromID(rv)
}

func (c CaptureMTLBuffer) _aneIOSurface() iosurface.IOSurfaceRef {
	rv := objc.SendIfResponds[iosurface.IOSurfaceRef](c.ID, objc.Sel("_aneIOSurface"))
	return iosurface.IOSurfaceRef(rv)
}

// AneIOSurface is an exported wrapper for the private method _aneIOSurface.
func (c CaptureMTLBuffer) AneIOSurface() (iosurface.IOSurfaceRef, error) {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_aneIOSurface")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_aneIOSurface"}
		return *new(iosurface.IOSurfaceRef), err
	}
	return c._aneIOSurface(), nil
}

// CanAneIOSurface reports whether the receiver responds to the private selector _aneIOSurface.
func (c CaptureMTLBuffer) CanAneIOSurface() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_aneIOSurface"))
}
func (c CaptureMTLBuffer) _quicklookData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("_quicklookData"))
	return objectivec.Object{ID: rv}
}

// QuicklookData is an exported wrapper for the private method _quicklookData.
func (c CaptureMTLBuffer) QuicklookData() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_quicklookData")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_quicklookData"}
		return nil, err
	}
	return c._quicklookData(), nil
}

// CanQuicklookData reports whether the receiver responds to the private selector _quicklookData.
func (c CaptureMTLBuffer) CanQuicklookData() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_quicklookData"))
}
func (c CaptureMTLBuffer) AddDebugMarkerRange(marker objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addDebugMarker:range:"), marker, range_)
}
func (c CaptureMTLBuffer) Contents() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("contents"))
	return rv
}
func (c CaptureMTLBuffer) DidModifyRange(range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("didModifyRange:"), range_)
}
func (c CaptureMTLBuffer) DoesAliasAllResourcesCount(resources []objectivec.IObject, count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasAllResources:count:"), objc.CArray(resources), count)
	return rv
}
func (c CaptureMTLBuffer) DoesAliasAnyResourcesCount(resources []objectivec.IObject, count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasAnyResources:count:"), objc.CArray(resources), count)
	return rv
}
func (c CaptureMTLBuffer) DoesAliasResource(resource objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasResource:"), resource)
	return rv
}
func (c CaptureMTLBuffer) IsAliasable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isAliasable"))
	return rv
}
func (c CaptureMTLBuffer) IsComplete() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isComplete"))
	return rv
}
func (c CaptureMTLBuffer) IsPurgeable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isPurgeable"))
	return rv
}
func (c CaptureMTLBuffer) IsWriteComplete() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isWriteComplete"))
	return rv
}
func (c CaptureMTLBuffer) MakeAliasable() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("makeAliasable"))
}
func (c CaptureMTLBuffer) NewLinearTextureWithDescriptorOffsetBytesPerRowBytesPerImage(descriptor objectivec.IObject, offset uint64, row uint64, image uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLinearTextureWithDescriptor:offset:bytesPerRow:bytesPerImage:"), descriptor, offset, row, image)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLBuffer) NewRemoteBufferViewForDevice(device objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRemoteBufferViewForDevice:"), device)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLBuffer) NewTensorWithDescriptorOffsetError(descriptor objectivec.IObject, offset uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTensorWithDescriptor:offset:error:"), descriptor, offset, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLBuffer) NewTextureWithDescriptorOffsetBytesPerRow(descriptor objectivec.IObject, offset uint64, row uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTextureWithDescriptor:offset:bytesPerRow:"), descriptor, offset, row)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLBuffer) NewTiledTextureWithDescriptorOffsetBytesPerRow(descriptor objectivec.IObject, offset uint64, row uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTiledTextureWithDescriptor:offset:bytesPerRow:"), descriptor, offset, row)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLBuffer) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLBuffer) RemoveAllDebugMarkers() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("removeAllDebugMarkers"))
}
func (c CaptureMTLBuffer) SetPurgeableState(state uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("setPurgeableState:"), state)
	return rv
}
func (c CaptureMTLBuffer) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLBuffer) WaitUntilComplete() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitUntilComplete"))
}
func (c CaptureMTLBuffer) InitWithBaseObjectCaptureBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLBuffer {
	rv := objc.SendIfResponds[CaptureMTLBuffer](c.ID, objc.Sel("initWithBaseObject:captureBuffer:"), object, buffer)
	return rv
}
func (c CaptureMTLBuffer) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLBuffer {
	rv := objc.SendIfResponds[CaptureMTLBuffer](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}
func (c CaptureMTLBuffer) InitWithBaseObjectCaptureHeap(object objectivec.IObject, heap objectivec.IObject) CaptureMTLBuffer {
	rv := objc.SendIfResponds[CaptureMTLBuffer](c.ID, objc.Sel("initWithBaseObject:captureHeap:"), object, heap)
	return rv
}

func (c CaptureMTLBuffer) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocatedSize"))
	return rv
}
func (c CaptureMTLBuffer) AllocationID() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocationID"))
	return rv
}
func (c CaptureMTLBuffer) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLBuffer) CaptureDevice() ICaptureMTLDevice {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("captureDevice"))
	return CaptureMTLDeviceFromID(objc.ID(rv))
}
func (c CaptureMTLBuffer) CpuCacheMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("cpuCacheMode"))
	return rv
}
func (c CaptureMTLBuffer) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLBuffer) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLBuffer) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLBuffer) GpuAddress() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("gpuAddress"))
	return rv
}
func (c CaptureMTLBuffer) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLBuffer) HazardTrackingMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hazardTrackingMode"))
	return rv
}
func (c CaptureMTLBuffer) Heap() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("heap"))
	return rv
}
func (c CaptureMTLBuffer) HeapOffset() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("heapOffset"))
	return rv
}
func (c CaptureMTLBuffer) Iosurface() iosurface.IOSurfaceRef {
	rv := objc.SendIfResponds[iosurface.IOSurfaceRef](c.ID, objc.Sel("iosurface"))
	return iosurface.IOSurfaceRef(rv)
}
func (c CaptureMTLBuffer) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLBuffer) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLBuffer) Length() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("length"))
	return rv
}
func (c CaptureMTLBuffer) ParentGPUAddress() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("parentGPUAddress"))
	return rv
}
func (c CaptureMTLBuffer) SetParentGPUAddress(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setParentGPUAddress:"), value)
}
func (c CaptureMTLBuffer) ParentGPUSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("parentGPUSize"))
	return rv
}
func (c CaptureMTLBuffer) SetParentGPUSize(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setParentGPUSize:"), value)
}
func (c CaptureMTLBuffer) RemoteStorageBuffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("remoteStorageBuffer"))
	return rv
}
func (c CaptureMTLBuffer) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceIndex"))
	return rv
}
func (c CaptureMTLBuffer) ResourceOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceOptions"))
	return rv
}
func (c CaptureMTLBuffer) ResponsibleProcess() int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("responsibleProcess"))
	return rv
}
func (c CaptureMTLBuffer) SetResponsibleProcess(value int32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setResponsibleProcess:"), value)
}
func (c CaptureMTLBuffer) SparseBufferTier() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("sparseBufferTier"))
	return rv
}
func (c CaptureMTLBuffer) StorageMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("storageMode"))
	return rv
}
func (c CaptureMTLBuffer) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLBuffer) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLBuffer) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLBuffer) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
func (c CaptureMTLBuffer) UnfilteredResourceOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("unfilteredResourceOptions"))
	return rv
}
