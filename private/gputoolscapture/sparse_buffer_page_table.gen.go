// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SparseBufferPageTable] class.
var (
	_SparseBufferPageTableClass     SparseBufferPageTableClass
	_SparseBufferPageTableClassOnce sync.Once
)

func getSparseBufferPageTableClass() SparseBufferPageTableClass {
	_SparseBufferPageTableClassOnce.Do(func() {
		_SparseBufferPageTableClass = SparseBufferPageTableClass{class: objc.GetClass("SparseBufferPageTable")}
	})
	return _SparseBufferPageTableClass
}

// GetSparseBufferPageTableClass returns the class object for SparseBufferPageTable.
func GetSparseBufferPageTableClass() SparseBufferPageTableClass {
	return getSparseBufferPageTableClass()
}

type SparseBufferPageTableClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SparseBufferPageTableClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SparseBufferPageTableClass) Alloc() SparseBufferPageTable {
	rv := objc.SendIfResponds[SparseBufferPageTable](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SparseBufferPageTable.ArraySizeWithCopyOpsSourceLengthApiOpCount]
//   - [SparseBufferPageTable.ArraySizeWithUpdateOpsApiOpCount]
//   - [SparseBufferPageTable.Buffer]
//   - [SparseBufferPageTable.SetBuffer]
//   - [SparseBufferPageTable.BufferStream]
//   - [SparseBufferPageTable.SetBufferStream]
//   - [SparseBufferPageTable.FillArrayWithCopyOpsSourceLengthApiOpCountGpuOps]
//   - [SparseBufferPageTable.FillArrayWithUpdateOpsApiOpCountGpuOps]
//   - [SparseBufferPageTable.PlacementSparsePageSize]
//   - [SparseBufferPageTable.SetPlacementSparsePageSize]
//   - [SparseBufferPageTable.TargetBufferLength]
//   - [SparseBufferPageTable.SetTargetBufferLength]
//   - [SparseBufferPageTable.InitWithBufferLengthPlacementSparsePageSize]
type SparseBufferPageTable struct {
	objectivec.Object
}

// SparseBufferPageTableFromID constructs a [SparseBufferPageTable] from an objc.ID.
func SparseBufferPageTableFromID(id objc.ID) SparseBufferPageTable {
	return SparseBufferPageTable{objectivec.Object{ID: id}}
}

// Ensure SparseBufferPageTable implements ISparseBufferPageTable.
var _ ISparseBufferPageTable = SparseBufferPageTable{}

// An interface definition for the [SparseBufferPageTable] class.
//
// # Methods
//
//   - [ISparseBufferPageTable.ArraySizeWithCopyOpsSourceLengthApiOpCount]
//   - [ISparseBufferPageTable.ArraySizeWithUpdateOpsApiOpCount]
//   - [ISparseBufferPageTable.Buffer]
//   - [ISparseBufferPageTable.SetBuffer]
//   - [ISparseBufferPageTable.BufferStream]
//   - [ISparseBufferPageTable.SetBufferStream]
//   - [ISparseBufferPageTable.FillArrayWithCopyOpsSourceLengthApiOpCountGpuOps]
//   - [ISparseBufferPageTable.FillArrayWithUpdateOpsApiOpCountGpuOps]
//   - [ISparseBufferPageTable.PlacementSparsePageSize]
//   - [ISparseBufferPageTable.SetPlacementSparsePageSize]
//   - [ISparseBufferPageTable.TargetBufferLength]
//   - [ISparseBufferPageTable.SetTargetBufferLength]
//   - [ISparseBufferPageTable.InitWithBufferLengthPlacementSparsePageSize]
type ISparseBufferPageTable interface {
	objectivec.IObject

	// Topic: Methods

	ArraySizeWithCopyOpsSourceLengthApiOpCount(ops unsafe.Pointer, length uint64, count uint64) uint64
	ArraySizeWithUpdateOpsApiOpCount(ops unsafe.Pointer, count uint64) uint64
	Buffer() unsafe.Pointer
	SetBuffer(value unsafe.Pointer)
	BufferStream() uint64
	SetBufferStream(value uint64)
	FillArrayWithCopyOpsSourceLengthApiOpCountGpuOps(ops unsafe.Pointer, length uint64, count uint64, ops2 *SparsePageTableCopyOpGPU) uint64
	FillArrayWithUpdateOpsApiOpCountGpuOps(ops unsafe.Pointer, count uint64, ops2 *SparsePageTableUpdateOpGPU) uint64
	PlacementSparsePageSize() int64
	SetPlacementSparsePageSize(value int64)
	TargetBufferLength() uint64
	SetTargetBufferLength(value uint64)
	InitWithBufferLengthPlacementSparsePageSize(buffer objectivec.IObject, length uint64, size int64) SparseBufferPageTable
}

// Init initializes the instance.
func (s SparseBufferPageTable) Init() SparseBufferPageTable {
	rv := objc.SendIfResponds[SparseBufferPageTable](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SparseBufferPageTable) Autorelease() SparseBufferPageTable {
	rv := objc.SendIfResponds[SparseBufferPageTable](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSparseBufferPageTable creates a new SparseBufferPageTable instance.
func NewSparseBufferPageTable() SparseBufferPageTable {
	class := getSparseBufferPageTableClass()
	rv := objc.SendIfResponds[SparseBufferPageTable](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSparseBufferPageTableWithBufferLengthPlacementSparsePageSize(buffer objectivec.IObject, length uint64, size int64) SparseBufferPageTable {
	instance := getSparseBufferPageTableClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBuffer:length:placementSparsePageSize:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SparseBufferPageTable{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBuffer:length:placementSparsePageSize:"), buffer, length, size)
	return SparseBufferPageTableFromID(rv)
}

func (s SparseBufferPageTable) ArraySizeWithCopyOpsSourceLengthApiOpCount(ops unsafe.Pointer, length uint64, count uint64) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("arraySizeWithCopyOps:sourceLength:apiOpCount:"), ops, length, count)
	return rv
}
func (s SparseBufferPageTable) ArraySizeWithUpdateOpsApiOpCount(ops unsafe.Pointer, count uint64) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("arraySizeWithUpdateOps:apiOpCount:"), ops, count)
	return rv
}
func (s SparseBufferPageTable) FillArrayWithCopyOpsSourceLengthApiOpCountGpuOps(ops unsafe.Pointer, length uint64, count uint64, ops2 *SparsePageTableCopyOpGPU) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("fillArrayWithCopyOps:sourceLength:apiOpCount:gpuOps:"), ops, length, count, unsafe.Pointer(ops2))
	return rv
}
func (s SparseBufferPageTable) FillArrayWithUpdateOpsApiOpCountGpuOps(ops unsafe.Pointer, count uint64, ops2 *SparsePageTableUpdateOpGPU) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("fillArrayWithUpdateOps:apiOpCount:gpuOps:"), ops, count, unsafe.Pointer(ops2))
	return rv
}
func (s SparseBufferPageTable) InitWithBufferLengthPlacementSparsePageSize(buffer objectivec.IObject, length uint64, size int64) SparseBufferPageTable {
	rv := objc.SendIfResponds[SparseBufferPageTable](s.ID, objc.Sel("initWithBuffer:length:placementSparsePageSize:"), buffer, length, size)
	return rv
}

func (_SparseBufferPageTableClass SparseBufferPageTableClass) ComputeRequiredBufferByteCountWithLengthPlacementSparsePageSize(length uint64, size int64) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_SparseBufferPageTableClass.class), objc.Sel("computeRequiredBufferByteCountWithLength:placementSparsePageSize:"), length, size)
	return rv
}

func (s SparseBufferPageTable) Buffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("buffer"))
	return rv
}
func (s SparseBufferPageTable) SetBuffer(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBuffer:"), value)
}
func (s SparseBufferPageTable) BufferStream() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("bufferStream"))
	return rv
}
func (s SparseBufferPageTable) SetBufferStream(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBufferStream:"), value)
}
func (s SparseBufferPageTable) PlacementSparsePageSize() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("placementSparsePageSize"))
	return rv
}
func (s SparseBufferPageTable) SetPlacementSparsePageSize(value int64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPlacementSparsePageSize:"), value)
}
func (s SparseBufferPageTable) TargetBufferLength() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("targetBufferLength"))
	return rv
}
func (s SparseBufferPageTable) SetTargetBufferLength(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTargetBufferLength:"), value)
}
