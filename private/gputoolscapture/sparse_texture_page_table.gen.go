// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SparseTexturePageTable] class.
var (
	_SparseTexturePageTableClass     SparseTexturePageTableClass
	_SparseTexturePageTableClassOnce sync.Once
)

func getSparseTexturePageTableClass() SparseTexturePageTableClass {
	_SparseTexturePageTableClassOnce.Do(func() {
		_SparseTexturePageTableClass = SparseTexturePageTableClass{class: objc.GetClass("SparseTexturePageTable")}
	})
	return _SparseTexturePageTableClass
}

// GetSparseTexturePageTableClass returns the class object for SparseTexturePageTable.
func GetSparseTexturePageTableClass() SparseTexturePageTableClass {
	return getSparseTexturePageTableClass()
}

type SparseTexturePageTableClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SparseTexturePageTableClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SparseTexturePageTableClass) Alloc() SparseTexturePageTable {
	rv := objc.SendIfResponds[SparseTexturePageTable](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SparseTexturePageTable.ArraySizeWithCopyOpsFromPageTableApiOpCount]
//   - [SparseTexturePageTable.ArraySizeWithUpdateOpsApiOpCount]
//   - [SparseTexturePageTable.Buffer]
//   - [SparseTexturePageTable.SetBuffer]
//   - [SparseTexturePageTable.DecomposePageIndexOutRegionOutLevelOutSlice]
//   - [SparseTexturePageTable.Descriptor]
//   - [SparseTexturePageTable.SetDescriptor]
//   - [SparseTexturePageTable.DumpPageTableWithLabelWaitOnQueueTimeoutMS]
//   - [SparseTexturePageTable.FillArrayWithCopyOpsFromPageTableApiOpCountGpuOps]
//   - [SparseTexturePageTable.FillArrayWithUpdateOpsApiOpCountGpuOps]
//   - [SparseTexturePageTable.FirstMipmapInTail]
//   - [SparseTexturePageTable.SetFirstMipmapInTail]
//   - [SparseTexturePageTable.TailSizeInTiles]
//   - [SparseTexturePageTable.TextureStream]
//   - [SparseTexturePageTable.SetTextureStream]
//   - [SparseTexturePageTable.InitWithBufferDescriptorTexture]
type SparseTexturePageTable struct {
	objectivec.Object
}

// SparseTexturePageTableFromID constructs a [SparseTexturePageTable] from an objc.ID.
func SparseTexturePageTableFromID(id objc.ID) SparseTexturePageTable {
	return SparseTexturePageTable{objectivec.Object{ID: id}}
}

// Ensure SparseTexturePageTable implements ISparseTexturePageTable.
var _ ISparseTexturePageTable = SparseTexturePageTable{}

// An interface definition for the [SparseTexturePageTable] class.
//
// # Methods
//
//   - [ISparseTexturePageTable.ArraySizeWithCopyOpsFromPageTableApiOpCount]
//   - [ISparseTexturePageTable.ArraySizeWithUpdateOpsApiOpCount]
//   - [ISparseTexturePageTable.Buffer]
//   - [ISparseTexturePageTable.SetBuffer]
//   - [ISparseTexturePageTable.DecomposePageIndexOutRegionOutLevelOutSlice]
//   - [ISparseTexturePageTable.Descriptor]
//   - [ISparseTexturePageTable.SetDescriptor]
//   - [ISparseTexturePageTable.DumpPageTableWithLabelWaitOnQueueTimeoutMS]
//   - [ISparseTexturePageTable.FillArrayWithCopyOpsFromPageTableApiOpCountGpuOps]
//   - [ISparseTexturePageTable.FillArrayWithUpdateOpsApiOpCountGpuOps]
//   - [ISparseTexturePageTable.FirstMipmapInTail]
//   - [ISparseTexturePageTable.SetFirstMipmapInTail]
//   - [ISparseTexturePageTable.TailSizeInTiles]
//   - [ISparseTexturePageTable.TextureStream]
//   - [ISparseTexturePageTable.SetTextureStream]
//   - [ISparseTexturePageTable.InitWithBufferDescriptorTexture]
type ISparseTexturePageTable interface {
	objectivec.IObject

	// Topic: Methods

	ArraySizeWithCopyOpsFromPageTableApiOpCount(ops unsafe.Pointer, table objectivec.IObject, count uint64) uint64
	ArraySizeWithUpdateOpsApiOpCount(ops unsafe.Pointer, count uint64) uint64
	Buffer() unsafe.Pointer
	SetBuffer(value unsafe.Pointer)
	DecomposePageIndexOutRegionOutLevelOutSlice(index int32, region unsafe.Pointer, level *uint64, slice *uint64)
	Descriptor() metal.MTLTextureDescriptor
	SetDescriptor(value metal.MTLTextureDescriptor)
	DumpPageTableWithLabelWaitOnQueueTimeoutMS(label objectivec.IObject, queue objectivec.IObject, ms uint64)
	FillArrayWithCopyOpsFromPageTableApiOpCountGpuOps(ops unsafe.Pointer, table objectivec.IObject, count uint64, ops2 *SparsePageTableCopyOpGPU) uint64
	FillArrayWithUpdateOpsApiOpCountGpuOps(ops unsafe.Pointer, count uint64, ops2 *SparsePageTableUpdateOpGPU) uint64
	FirstMipmapInTail() uint64
	SetFirstMipmapInTail(value uint64)
	TailSizeInTiles() uint64
	TextureStream() uint64
	SetTextureStream(value uint64)
	InitWithBufferDescriptorTexture(buffer objectivec.IObject, descriptor objectivec.IObject, texture objectivec.IObject) SparseTexturePageTable
}

// Init initializes the instance.
func (s SparseTexturePageTable) Init() SparseTexturePageTable {
	rv := objc.SendIfResponds[SparseTexturePageTable](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SparseTexturePageTable) Autorelease() SparseTexturePageTable {
	rv := objc.SendIfResponds[SparseTexturePageTable](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSparseTexturePageTable creates a new SparseTexturePageTable instance.
func NewSparseTexturePageTable() SparseTexturePageTable {
	class := getSparseTexturePageTableClass()
	rv := objc.SendIfResponds[SparseTexturePageTable](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSparseTexturePageTableWithBufferDescriptorTexture(buffer objectivec.IObject, descriptor objectivec.IObject, texture objectivec.IObject) SparseTexturePageTable {
	instance := getSparseTexturePageTableClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBuffer:descriptor:texture:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SparseTexturePageTable{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBuffer:descriptor:texture:"), buffer, descriptor, texture)
	return SparseTexturePageTableFromID(rv)
}

func (s SparseTexturePageTable) ArraySizeWithCopyOpsFromPageTableApiOpCount(ops unsafe.Pointer, table objectivec.IObject, count uint64) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("arraySizeWithCopyOps:fromPageTable:apiOpCount:"), ops, table, count)
	return rv
}
func (s SparseTexturePageTable) ArraySizeWithUpdateOpsApiOpCount(ops unsafe.Pointer, count uint64) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("arraySizeWithUpdateOps:apiOpCount:"), ops, count)
	return rv
}
func (s SparseTexturePageTable) DecomposePageIndexOutRegionOutLevelOutSlice(index int32, region unsafe.Pointer, level *uint64, slice *uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("decomposePageIndex:outRegion:outLevel:outSlice:"), index, region, unsafe.Pointer(level), unsafe.Pointer(slice))
}
func (s SparseTexturePageTable) DumpPageTableWithLabelWaitOnQueueTimeoutMS(label objectivec.IObject, queue objectivec.IObject, ms uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("dumpPageTableWithLabel:waitOnQueue:timeoutMS:"), label, queue, ms)
}
func (s SparseTexturePageTable) FillArrayWithCopyOpsFromPageTableApiOpCountGpuOps(ops unsafe.Pointer, table objectivec.IObject, count uint64, ops2 *SparsePageTableCopyOpGPU) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("fillArrayWithCopyOps:fromPageTable:apiOpCount:gpuOps:"), ops, table, count, unsafe.Pointer(ops2))
	return rv
}
func (s SparseTexturePageTable) FillArrayWithUpdateOpsApiOpCountGpuOps(ops unsafe.Pointer, count uint64, ops2 *SparsePageTableUpdateOpGPU) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("fillArrayWithUpdateOps:apiOpCount:gpuOps:"), ops, count, unsafe.Pointer(ops2))
	return rv
}
func (s SparseTexturePageTable) InitWithBufferDescriptorTexture(buffer objectivec.IObject, descriptor objectivec.IObject, texture objectivec.IObject) SparseTexturePageTable {
	rv := objc.SendIfResponds[SparseTexturePageTable](s.ID, objc.Sel("initWithBuffer:descriptor:texture:"), buffer, descriptor, texture)
	return rv
}

func (_SparseTexturePageTableClass SparseTexturePageTableClass) ComputeRequiredBufferByteCountWithDeviceDescriptorTexture(device objectivec.IObject, descriptor objectivec.IObject, texture objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_SparseTexturePageTableClass.class), objc.Sel("computeRequiredBufferByteCountWithDevice:descriptor:texture:"), device, descriptor, texture)
	return rv
}
func (_SparseTexturePageTableClass SparseTexturePageTableClass) SliceCountForDescriptor(descriptor objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_SparseTexturePageTableClass.class), objc.Sel("sliceCountForDescriptor:"), descriptor)
	return rv
}

func (s SparseTexturePageTable) Buffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("buffer"))
	return rv
}
func (s SparseTexturePageTable) SetBuffer(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBuffer:"), value)
}
func (s SparseTexturePageTable) Descriptor() metal.MTLTextureDescriptor {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("descriptor"))
	return metal.MTLTextureDescriptorFromID(objc.ID(rv))
}
func (s SparseTexturePageTable) SetDescriptor(value metal.MTLTextureDescriptor) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDescriptor:"), value)
}
func (s SparseTexturePageTable) FirstMipmapInTail() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("firstMipmapInTail"))
	return rv
}
func (s SparseTexturePageTable) SetFirstMipmapInTail(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFirstMipmapInTail:"), value)
}
func (s SparseTexturePageTable) TailSizeInTiles() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("tailSizeInTiles"))
	return rv
}
func (s SparseTexturePageTable) TextureStream() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("textureStream"))
	return rv
}
func (s SparseTexturePageTable) SetTextureStream(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTextureStream:"), value)
}
