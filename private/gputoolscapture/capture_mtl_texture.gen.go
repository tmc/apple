// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLTexture] class.
var (
	_CaptureMTLTextureClass     CaptureMTLTextureClass
	_CaptureMTLTextureClassOnce sync.Once
)

func getCaptureMTLTextureClass() CaptureMTLTextureClass {
	_CaptureMTLTextureClassOnce.Do(func() {
		_CaptureMTLTextureClass = CaptureMTLTextureClass{class: objc.GetClass("CaptureMTLTexture")}
	})
	return _CaptureMTLTextureClass
}

// GetCaptureMTLTextureClass returns the class object for CaptureMTLTexture.
func GetCaptureMTLTextureClass() CaptureMTLTextureClass {
	return getCaptureMTLTextureClass()
}

type CaptureMTLTextureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLTextureClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLTextureClass) Alloc() CaptureMTLTexture {
	rv := objc.SendIfResponds[CaptureMTLTexture](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLTexture._quicklookData]
//   - [CaptureMTLTexture.AllocatedSize]
//   - [CaptureMTLTexture.AllocationID]
//   - [CaptureMTLTexture.AllowGPUOptimizedContents]
//   - [CaptureMTLTexture.ArrayLength]
//   - [CaptureMTLTexture.GetBaseObject]
//   - [CaptureMTLTexture.Buffer]
//   - [CaptureMTLTexture.BufferBytesPerRow]
//   - [CaptureMTLTexture.BufferOffset]
//   - [CaptureMTLTexture.CanGenerateMipmapLevels]
//   - [CaptureMTLTexture.ColorSpaceConversionMatrix]
//   - [CaptureMTLTexture.CompressionFeedback]
//   - [CaptureMTLTexture.CompressionFootprint]
//   - [CaptureMTLTexture.CompressionType]
//   - [CaptureMTLTexture.CpuCacheMode]
//   - [CaptureMTLTexture.Depth]
//   - [CaptureMTLTexture.Device]
//   - [CaptureMTLTexture.DidModifyData]
//   - [CaptureMTLTexture.DoesAliasAllResourcesCount]
//   - [CaptureMTLTexture.DoesAliasAnyResourcesCount]
//   - [CaptureMTLTexture.DoesAliasResource]
//   - [CaptureMTLTexture.FirstMipmapInTail]
//   - [CaptureMTLTexture.FormattedDescription]
//   - [CaptureMTLTexture.GenerateMipmapLevelSlice]
//   - [CaptureMTLTexture.GpuAddress]
//   - [CaptureMTLTexture.GpuHandle]
//   - [CaptureMTLTexture.GpuResourceID]
//   - [CaptureMTLTexture.HazardTrackingMode]
//   - [CaptureMTLTexture.Heap]
//   - [CaptureMTLTexture.HeapOffset]
//   - [CaptureMTLTexture.Height]
//   - [CaptureMTLTexture.Iosurface]
//   - [CaptureMTLTexture.IosurfacePlane]
//   - [CaptureMTLTexture.IsAliasable]
//   - [CaptureMTLTexture.IsComplete]
//   - [CaptureMTLTexture.IsCompressed]
//   - [CaptureMTLTexture.IsDrawable]
//   - [CaptureMTLTexture.IsPurgeable]
//   - [CaptureMTLTexture.IsSparse]
//   - [CaptureMTLTexture.IsWriteComplete]
//   - [CaptureMTLTexture.Label]
//   - [CaptureMTLTexture.SetLabel]
//   - [CaptureMTLTexture.MakeAliasable]
//   - [CaptureMTLTexture.MinLOD]
//   - [CaptureMTLTexture.MipmapLevelCount]
//   - [CaptureMTLTexture.NewCompressedTextureViewWithPixelFormatTextureTypeLevelSlice]
//   - [CaptureMTLTexture.NewRemoteTextureViewForDevice]
//   - [CaptureMTLTexture.NewSharedTextureHandle]
//   - [CaptureMTLTexture.NewTextureViewWithDescriptor]
//   - [CaptureMTLTexture.NewTextureViewWithPixelFormat]
//   - [CaptureMTLTexture.NewTextureViewWithPixelFormatResourceIndex]
//   - [CaptureMTLTexture.NewTextureViewWithPixelFormatTextureTypeLevelsSlices]
//   - [CaptureMTLTexture.NewTextureViewWithPixelFormatTextureTypeLevelsSlicesResourceIndex]
//   - [CaptureMTLTexture.NumFaces]
//   - [CaptureMTLTexture.OriginalObject]
//   - [CaptureMTLTexture.ParentRelativeLevel]
//   - [CaptureMTLTexture.ParentRelativeSlice]
//   - [CaptureMTLTexture.ParentTexture]
//   - [CaptureMTLTexture.PixelFormat]
//   - [CaptureMTLTexture.RemoteStorageTexture]
//   - [CaptureMTLTexture.ResourceIndex]
//   - [CaptureMTLTexture.ResourceOptions]
//   - [CaptureMTLTexture.ResponsibleProcess]
//   - [CaptureMTLTexture.SetResponsibleProcess]
//   - [CaptureMTLTexture.RootResource]
//   - [CaptureMTLTexture.Rotation]
//   - [CaptureMTLTexture.SampleCount]
//   - [CaptureMTLTexture.SetPurgeableState]
//   - [CaptureMTLTexture.SparseSurfaceDefaultValue]
//   - [CaptureMTLTexture.SparseTextureTier]
//   - [CaptureMTLTexture.StorageMode]
//   - [CaptureMTLTexture.StreamReference]
//   - [CaptureMTLTexture.SwizzleKey]
//   - [CaptureMTLTexture.TailSize]
//   - [CaptureMTLTexture.TailSizeInBytes]
//   - [CaptureMTLTexture.TextureType]
//   - [CaptureMTLTexture.Touch]
//   - [CaptureMTLTexture.TraceContext]
//   - [CaptureMTLTexture.TraceStream]
//   - [CaptureMTLTexture.UnfilteredResourceOptions]
//   - [CaptureMTLTexture.UniqueIdentifier]
//   - [CaptureMTLTexture.Usage]
//   - [CaptureMTLTexture.WaitUntilComplete]
//   - [CaptureMTLTexture.Width]
//   - [CaptureMTLTexture.InitWithBaseObjectCaptureBuffer]
//   - [CaptureMTLTexture.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLTexture.InitWithBaseObjectCaptureHeap]
//   - [CaptureMTLTexture.InitWithBaseObjectCaptureTexture]
//   - [CaptureMTLTexture.DebugDescription]
//   - [CaptureMTLTexture.Description]
//   - [CaptureMTLTexture.IsFramebufferOnly]
//   - [CaptureMTLTexture.Hash]
//   - [CaptureMTLTexture.IsShareable]
//   - [CaptureMTLTexture.Superclass]
type CaptureMTLTexture struct {
	objectivec.Object
}

// CaptureMTLTextureFromID constructs a [CaptureMTLTexture] from an objc.ID.
func CaptureMTLTextureFromID(id objc.ID) CaptureMTLTexture {
	return CaptureMTLTexture{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLTexture implements ICaptureMTLTexture.
var _ ICaptureMTLTexture = CaptureMTLTexture{}

// An interface definition for the [CaptureMTLTexture] class.
//
// # Methods
//
//   - [ICaptureMTLTexture._quicklookData]
//   - [ICaptureMTLTexture.AllocatedSize]
//   - [ICaptureMTLTexture.AllocationID]
//   - [ICaptureMTLTexture.AllowGPUOptimizedContents]
//   - [ICaptureMTLTexture.ArrayLength]
//   - [ICaptureMTLTexture.GetBaseObject]
//   - [ICaptureMTLTexture.Buffer]
//   - [ICaptureMTLTexture.BufferBytesPerRow]
//   - [ICaptureMTLTexture.BufferOffset]
//   - [ICaptureMTLTexture.CanGenerateMipmapLevels]
//   - [ICaptureMTLTexture.ColorSpaceConversionMatrix]
//   - [ICaptureMTLTexture.CompressionFeedback]
//   - [ICaptureMTLTexture.CompressionFootprint]
//   - [ICaptureMTLTexture.CompressionType]
//   - [ICaptureMTLTexture.CpuCacheMode]
//   - [ICaptureMTLTexture.Depth]
//   - [ICaptureMTLTexture.Device]
//   - [ICaptureMTLTexture.DidModifyData]
//   - [ICaptureMTLTexture.DoesAliasAllResourcesCount]
//   - [ICaptureMTLTexture.DoesAliasAnyResourcesCount]
//   - [ICaptureMTLTexture.DoesAliasResource]
//   - [ICaptureMTLTexture.FirstMipmapInTail]
//   - [ICaptureMTLTexture.FormattedDescription]
//   - [ICaptureMTLTexture.GenerateMipmapLevelSlice]
//   - [ICaptureMTLTexture.GpuAddress]
//   - [ICaptureMTLTexture.GpuHandle]
//   - [ICaptureMTLTexture.GpuResourceID]
//   - [ICaptureMTLTexture.HazardTrackingMode]
//   - [ICaptureMTLTexture.Heap]
//   - [ICaptureMTLTexture.HeapOffset]
//   - [ICaptureMTLTexture.Height]
//   - [ICaptureMTLTexture.Iosurface]
//   - [ICaptureMTLTexture.IosurfacePlane]
//   - [ICaptureMTLTexture.IsAliasable]
//   - [ICaptureMTLTexture.IsComplete]
//   - [ICaptureMTLTexture.IsCompressed]
//   - [ICaptureMTLTexture.IsDrawable]
//   - [ICaptureMTLTexture.IsPurgeable]
//   - [ICaptureMTLTexture.IsSparse]
//   - [ICaptureMTLTexture.IsWriteComplete]
//   - [ICaptureMTLTexture.Label]
//   - [ICaptureMTLTexture.SetLabel]
//   - [ICaptureMTLTexture.MakeAliasable]
//   - [ICaptureMTLTexture.MinLOD]
//   - [ICaptureMTLTexture.MipmapLevelCount]
//   - [ICaptureMTLTexture.NewCompressedTextureViewWithPixelFormatTextureTypeLevelSlice]
//   - [ICaptureMTLTexture.NewRemoteTextureViewForDevice]
//   - [ICaptureMTLTexture.NewSharedTextureHandle]
//   - [ICaptureMTLTexture.NewTextureViewWithDescriptor]
//   - [ICaptureMTLTexture.NewTextureViewWithPixelFormat]
//   - [ICaptureMTLTexture.NewTextureViewWithPixelFormatResourceIndex]
//   - [ICaptureMTLTexture.NewTextureViewWithPixelFormatTextureTypeLevelsSlices]
//   - [ICaptureMTLTexture.NewTextureViewWithPixelFormatTextureTypeLevelsSlicesResourceIndex]
//   - [ICaptureMTLTexture.NumFaces]
//   - [ICaptureMTLTexture.OriginalObject]
//   - [ICaptureMTLTexture.ParentRelativeLevel]
//   - [ICaptureMTLTexture.ParentRelativeSlice]
//   - [ICaptureMTLTexture.ParentTexture]
//   - [ICaptureMTLTexture.PixelFormat]
//   - [ICaptureMTLTexture.RemoteStorageTexture]
//   - [ICaptureMTLTexture.ResourceIndex]
//   - [ICaptureMTLTexture.ResourceOptions]
//   - [ICaptureMTLTexture.ResponsibleProcess]
//   - [ICaptureMTLTexture.SetResponsibleProcess]
//   - [ICaptureMTLTexture.RootResource]
//   - [ICaptureMTLTexture.Rotation]
//   - [ICaptureMTLTexture.SampleCount]
//   - [ICaptureMTLTexture.SetPurgeableState]
//   - [ICaptureMTLTexture.SparseSurfaceDefaultValue]
//   - [ICaptureMTLTexture.SparseTextureTier]
//   - [ICaptureMTLTexture.StorageMode]
//   - [ICaptureMTLTexture.StreamReference]
//   - [ICaptureMTLTexture.SwizzleKey]
//   - [ICaptureMTLTexture.TailSize]
//   - [ICaptureMTLTexture.TailSizeInBytes]
//   - [ICaptureMTLTexture.TextureType]
//   - [ICaptureMTLTexture.Touch]
//   - [ICaptureMTLTexture.TraceContext]
//   - [ICaptureMTLTexture.TraceStream]
//   - [ICaptureMTLTexture.UnfilteredResourceOptions]
//   - [ICaptureMTLTexture.UniqueIdentifier]
//   - [ICaptureMTLTexture.Usage]
//   - [ICaptureMTLTexture.WaitUntilComplete]
//   - [ICaptureMTLTexture.Width]
//   - [ICaptureMTLTexture.InitWithBaseObjectCaptureBuffer]
//   - [ICaptureMTLTexture.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLTexture.InitWithBaseObjectCaptureHeap]
//   - [ICaptureMTLTexture.InitWithBaseObjectCaptureTexture]
//   - [ICaptureMTLTexture.DebugDescription]
//   - [ICaptureMTLTexture.Description]
//   - [ICaptureMTLTexture.IsFramebufferOnly]
//   - [ICaptureMTLTexture.Hash]
//   - [ICaptureMTLTexture.IsShareable]
//   - [ICaptureMTLTexture.Superclass]
type ICaptureMTLTexture interface {
	objectivec.IObject

	// Topic: Methods

	_quicklookData() objectivec.IObject
	AllocatedSize() uint64
	AllocationID() uint64
	AllowGPUOptimizedContents() bool
	ArrayLength() uint64
	GetBaseObject() unsafe.Pointer
	Buffer() unsafe.Pointer
	BufferBytesPerRow() uint64
	BufferOffset() uint64
	CanGenerateMipmapLevels() bool
	ColorSpaceConversionMatrix() uint64
	CompressionFeedback() int64
	CompressionFootprint() uint64
	CompressionType() int64
	CpuCacheMode() uint64
	Depth() uint64
	Device() unsafe.Pointer
	DidModifyData()
	DoesAliasAllResourcesCount(resources []objectivec.IObject, count uint64) bool
	DoesAliasAnyResourcesCount(resources []objectivec.IObject, count uint64) bool
	DoesAliasResource(resource objectivec.IObject) bool
	FirstMipmapInTail() uint64
	FormattedDescription(description uint64) objectivec.IObject
	GenerateMipmapLevelSlice(level uint64, slice uint64)
	GpuAddress() uint64
	GpuHandle() uint64
	GpuResourceID() metal.MTLResourceID
	HazardTrackingMode() uint64
	Heap() unsafe.Pointer
	HeapOffset() uint64
	Height() uint64
	Iosurface() iosurface.IOSurfaceRef
	IosurfacePlane() uint64
	IsAliasable() bool
	IsComplete() bool
	IsCompressed() bool
	IsDrawable() bool
	IsPurgeable() bool
	IsSparse() bool
	IsWriteComplete() bool
	Label() string
	SetLabel(value string)
	MakeAliasable()
	MinLOD() float32
	MipmapLevelCount() uint64
	NewCompressedTextureViewWithPixelFormatTextureTypeLevelSlice(format uint64, type_ uint64, level uint64, slice uint64) objectivec.IObject
	NewRemoteTextureViewForDevice(device objectivec.IObject) objectivec.IObject
	NewSharedTextureHandle() objectivec.IObject
	NewTextureViewWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewTextureViewWithPixelFormat(format uint64) objectivec.IObject
	NewTextureViewWithPixelFormatResourceIndex(format uint64, index uint64) objectivec.IObject
	NewTextureViewWithPixelFormatTextureTypeLevelsSlices(format uint64, type_ uint64, levels foundation.NSRange, slices foundation.NSRange) objectivec.IObject
	NewTextureViewWithPixelFormatTextureTypeLevelsSlicesResourceIndex(format uint64, type_ uint64, levels foundation.NSRange, slices foundation.NSRange, index uint64) objectivec.IObject
	NumFaces() uint64
	OriginalObject() objectivec.IObject
	ParentRelativeLevel() uint64
	ParentRelativeSlice() uint64
	ParentTexture() unsafe.Pointer
	PixelFormat() uint64
	RemoteStorageTexture() unsafe.Pointer
	ResourceIndex() uint64
	ResourceOptions() uint64
	ResponsibleProcess() int32
	SetResponsibleProcess(value int32)
	RootResource() unsafe.Pointer
	Rotation() uint64
	SampleCount() uint64
	SetPurgeableState(state uint64) uint64
	SparseSurfaceDefaultValue() uint64
	SparseTextureTier() int64
	StorageMode() uint64
	StreamReference() uint64
	SwizzleKey() uint32
	TailSize() uint64
	TailSizeInBytes() uint64
	TextureType() uint64
	Touch()
	TraceContext() *GTTraceContext
	TraceStream() *GTTraceStream
	UnfilteredResourceOptions() uint64
	UniqueIdentifier() uint64
	Usage() uint64
	WaitUntilComplete()
	Width() uint64
	InitWithBaseObjectCaptureBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLTexture
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLTexture
	InitWithBaseObjectCaptureHeap(object objectivec.IObject, heap objectivec.IObject) CaptureMTLTexture
	InitWithBaseObjectCaptureTexture(object objectivec.IObject, texture objectivec.IObject) CaptureMTLTexture
	DebugDescription() string
	Description() string
	IsFramebufferOnly() bool
	Hash() uint64
	IsShareable() bool
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLTexture) Init() CaptureMTLTexture {
	rv := objc.SendIfResponds[CaptureMTLTexture](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLTexture) Autorelease() CaptureMTLTexture {
	rv := objc.SendIfResponds[CaptureMTLTexture](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLTexture creates a new CaptureMTLTexture instance.
func NewCaptureMTLTexture() CaptureMTLTexture {
	class := getCaptureMTLTextureClass()
	rv := objc.SendIfResponds[CaptureMTLTexture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLTextureWithBaseObjectCaptureBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLTexture {
	instance := getCaptureMTLTextureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLTexture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureBuffer:"), object, buffer)
	return CaptureMTLTextureFromID(rv)
}

func NewCaptureMTLTextureWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLTexture {
	instance := getCaptureMTLTextureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLTexture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLTextureFromID(rv)
}

func NewCaptureMTLTextureWithBaseObjectCaptureHeap(object objectivec.IObject, heap objectivec.IObject) CaptureMTLTexture {
	instance := getCaptureMTLTextureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureHeap:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLTexture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureHeap:"), object, heap)
	return CaptureMTLTextureFromID(rv)
}

func NewCaptureMTLTextureWithBaseObjectCaptureTexture(object objectivec.IObject, texture objectivec.IObject) CaptureMTLTexture {
	instance := getCaptureMTLTextureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureTexture:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLTexture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureTexture:"), object, texture)
	return CaptureMTLTextureFromID(rv)
}

func (c CaptureMTLTexture) _quicklookData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("_quicklookData"))
	return objectivec.Object{ID: rv}
}

// QuicklookData is an exported wrapper for the private method _quicklookData.
func (c CaptureMTLTexture) QuicklookData() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_quicklookData")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_quicklookData"}
		return nil, err
	}
	return c._quicklookData(), nil
}

// CanQuicklookData reports whether the receiver responds to the private selector _quicklookData.
func (c CaptureMTLTexture) CanQuicklookData() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_quicklookData"))
}
func (c CaptureMTLTexture) CanGenerateMipmapLevels() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("canGenerateMipmapLevels"))
	return rv
}
func (c CaptureMTLTexture) DidModifyData() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("didModifyData"))
}
func (c CaptureMTLTexture) DoesAliasAllResourcesCount(resources []objectivec.IObject, count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasAllResources:count:"), objc.CArray(resources), count)
	return rv
}
func (c CaptureMTLTexture) DoesAliasAnyResourcesCount(resources []objectivec.IObject, count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasAnyResources:count:"), objc.CArray(resources), count)
	return rv
}
func (c CaptureMTLTexture) DoesAliasResource(resource objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("doesAliasResource:"), resource)
	return rv
}
func (c CaptureMTLTexture) FormattedDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("formattedDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLTexture) GenerateMipmapLevelSlice(level uint64, slice uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("generateMipmapLevel:slice:"), level, slice)
}
func (c CaptureMTLTexture) IsAliasable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isAliasable"))
	return rv
}
func (c CaptureMTLTexture) IsComplete() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isComplete"))
	return rv
}
func (c CaptureMTLTexture) IsPurgeable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isPurgeable"))
	return rv
}
func (c CaptureMTLTexture) IsWriteComplete() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isWriteComplete"))
	return rv
}
func (c CaptureMTLTexture) MakeAliasable() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("makeAliasable"))
}
func (c CaptureMTLTexture) NewCompressedTextureViewWithPixelFormatTextureTypeLevelSlice(format uint64, type_ uint64, level uint64, slice uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newCompressedTextureViewWithPixelFormat:textureType:level:slice:"), format, type_, level, slice)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLTexture) NewRemoteTextureViewForDevice(device objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRemoteTextureViewForDevice:"), device)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLTexture) NewSharedTextureHandle() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newSharedTextureHandle"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLTexture) NewTextureViewWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTextureViewWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLTexture) NewTextureViewWithPixelFormat(format uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTextureViewWithPixelFormat:"), format)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLTexture) NewTextureViewWithPixelFormatResourceIndex(format uint64, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTextureViewWithPixelFormat:resourceIndex:"), format, index)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLTexture) NewTextureViewWithPixelFormatTextureTypeLevelsSlices(format uint64, type_ uint64, levels foundation.NSRange, slices foundation.NSRange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTextureViewWithPixelFormat:textureType:levels:slices:"), format, type_, levels, slices)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLTexture) NewTextureViewWithPixelFormatTextureTypeLevelsSlicesResourceIndex(format uint64, type_ uint64, levels foundation.NSRange, slices foundation.NSRange, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTextureViewWithPixelFormat:textureType:levels:slices:resourceIndex:"), format, type_, levels, slices, index)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLTexture) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLTexture) SetPurgeableState(state uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("setPurgeableState:"), state)
	return rv
}
func (c CaptureMTLTexture) TailSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("tailSize"))
	return rv
}
func (c CaptureMTLTexture) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLTexture) WaitUntilComplete() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitUntilComplete"))
}
func (c CaptureMTLTexture) InitWithBaseObjectCaptureBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLTexture {
	rv := objc.SendIfResponds[CaptureMTLTexture](c.ID, objc.Sel("initWithBaseObject:captureBuffer:"), object, buffer)
	return rv
}
func (c CaptureMTLTexture) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLTexture {
	rv := objc.SendIfResponds[CaptureMTLTexture](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}
func (c CaptureMTLTexture) InitWithBaseObjectCaptureHeap(object objectivec.IObject, heap objectivec.IObject) CaptureMTLTexture {
	rv := objc.SendIfResponds[CaptureMTLTexture](c.ID, objc.Sel("initWithBaseObject:captureHeap:"), object, heap)
	return rv
}
func (c CaptureMTLTexture) InitWithBaseObjectCaptureTexture(object objectivec.IObject, texture objectivec.IObject) CaptureMTLTexture {
	rv := objc.SendIfResponds[CaptureMTLTexture](c.ID, objc.Sel("initWithBaseObject:captureTexture:"), object, texture)
	return rv
}

func (c CaptureMTLTexture) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocatedSize"))
	return rv
}
func (c CaptureMTLTexture) AllocationID() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocationID"))
	return rv
}
func (c CaptureMTLTexture) AllowGPUOptimizedContents() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("allowGPUOptimizedContents"))
	return rv
}
func (c CaptureMTLTexture) ArrayLength() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("arrayLength"))
	return rv
}
func (c CaptureMTLTexture) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLTexture) Buffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("buffer"))
	return rv
}
func (c CaptureMTLTexture) BufferBytesPerRow() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("bufferBytesPerRow"))
	return rv
}
func (c CaptureMTLTexture) BufferOffset() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("bufferOffset"))
	return rv
}
func (c CaptureMTLTexture) ColorSpaceConversionMatrix() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("colorSpaceConversionMatrix"))
	return rv
}
func (c CaptureMTLTexture) CompressionFeedback() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("compressionFeedback"))
	return rv
}
func (c CaptureMTLTexture) CompressionFootprint() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("compressionFootprint"))
	return rv
}
func (c CaptureMTLTexture) CompressionType() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("compressionType"))
	return rv
}
func (c CaptureMTLTexture) CpuCacheMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("cpuCacheMode"))
	return rv
}
func (c CaptureMTLTexture) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLTexture) Depth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("depth"))
	return rv
}
func (c CaptureMTLTexture) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLTexture) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLTexture) FirstMipmapInTail() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("firstMipmapInTail"))
	return rv
}
func (c CaptureMTLTexture) IsFramebufferOnly() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isFramebufferOnly"))
	return rv
}
func (c CaptureMTLTexture) GpuAddress() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("gpuAddress"))
	return rv
}
func (c CaptureMTLTexture) GpuHandle() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("gpuHandle"))
	return rv
}
func (c CaptureMTLTexture) GpuResourceID() metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](c.ID, objc.Sel("gpuResourceID"))
	return metal.MTLResourceID(rv)
}
func (c CaptureMTLTexture) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLTexture) HazardTrackingMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hazardTrackingMode"))
	return rv
}
func (c CaptureMTLTexture) Heap() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("heap"))
	return rv
}
func (c CaptureMTLTexture) HeapOffset() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("heapOffset"))
	return rv
}
func (c CaptureMTLTexture) Height() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("height"))
	return rv
}
func (c CaptureMTLTexture) Iosurface() iosurface.IOSurfaceRef {
	rv := objc.SendIfResponds[iosurface.IOSurfaceRef](c.ID, objc.Sel("iosurface"))
	return iosurface.IOSurfaceRef(rv)
}
func (c CaptureMTLTexture) IosurfacePlane() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("iosurfacePlane"))
	return rv
}
func (c CaptureMTLTexture) IsCompressed() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isCompressed"))
	return rv
}
func (c CaptureMTLTexture) IsDrawable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isDrawable"))
	return rv
}
func (c CaptureMTLTexture) IsSparse() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isSparse"))
	return rv
}
func (c CaptureMTLTexture) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLTexture) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLTexture) MinLOD() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("minLOD"))
	return rv
}
func (c CaptureMTLTexture) MipmapLevelCount() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("mipmapLevelCount"))
	return rv
}
func (c CaptureMTLTexture) NumFaces() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("numFaces"))
	return rv
}
func (c CaptureMTLTexture) ParentRelativeLevel() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("parentRelativeLevel"))
	return rv
}
func (c CaptureMTLTexture) ParentRelativeSlice() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("parentRelativeSlice"))
	return rv
}
func (c CaptureMTLTexture) ParentTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("parentTexture"))
	return rv
}
func (c CaptureMTLTexture) PixelFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("pixelFormat"))
	return rv
}
func (c CaptureMTLTexture) RemoteStorageTexture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("remoteStorageTexture"))
	return rv
}
func (c CaptureMTLTexture) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceIndex"))
	return rv
}
func (c CaptureMTLTexture) ResourceOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceOptions"))
	return rv
}
func (c CaptureMTLTexture) ResponsibleProcess() int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("responsibleProcess"))
	return rv
}
func (c CaptureMTLTexture) SetResponsibleProcess(value int32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setResponsibleProcess:"), value)
}
func (c CaptureMTLTexture) RootResource() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("rootResource"))
	return rv
}
func (c CaptureMTLTexture) Rotation() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("rotation"))
	return rv
}
func (c CaptureMTLTexture) SampleCount() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("sampleCount"))
	return rv
}
func (c CaptureMTLTexture) IsShareable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isShareable"))
	return rv
}
func (c CaptureMTLTexture) SparseSurfaceDefaultValue() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("sparseSurfaceDefaultValue"))
	return rv
}
func (c CaptureMTLTexture) SparseTextureTier() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("sparseTextureTier"))
	return rv
}
func (c CaptureMTLTexture) StorageMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("storageMode"))
	return rv
}
func (c CaptureMTLTexture) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLTexture) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLTexture) SwizzleKey() uint32 {
	rv := objc.SendIfResponds[uint32](c.ID, objc.Sel("swizzleKey"))
	return rv
}
func (c CaptureMTLTexture) TailSizeInBytes() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("tailSizeInBytes"))
	return rv
}
func (c CaptureMTLTexture) TextureType() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("textureType"))
	return rv
}
func (c CaptureMTLTexture) TraceContext() *GTTraceContext {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceContext"))
	return (*GTTraceContext)(rv)
}
func (c CaptureMTLTexture) TraceStream() *GTTraceStream {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceStream"))
	return (*GTTraceStream)(rv)
}
func (c CaptureMTLTexture) UnfilteredResourceOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("unfilteredResourceOptions"))
	return rv
}
func (c CaptureMTLTexture) UniqueIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("uniqueIdentifier"))
	return rv
}
func (c CaptureMTLTexture) Usage() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("usage"))
	return rv
}
func (c CaptureMTLTexture) Width() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("width"))
	return rv
}
