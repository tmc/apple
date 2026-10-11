// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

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
//   - [SparseTexturePageTable.DumpPageTableWithLabelWaitOnQueueTimeoutMS]
//   - [SparseTexturePageTable.InitWithBufferDescriptor]
//   - [SparseTexturePageTable.Buffer]
//   - [SparseTexturePageTable.SetBuffer]
//   - [SparseTexturePageTable.Descriptor]
//   - [SparseTexturePageTable.SetDescriptor]
//   - [SparseTexturePageTable.TextureStream]
//   - [SparseTexturePageTable.SetTextureStream]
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
//   - [ISparseTexturePageTable.DumpPageTableWithLabelWaitOnQueueTimeoutMS]
//   - [ISparseTexturePageTable.InitWithBufferDescriptor]
//   - [ISparseTexturePageTable.Buffer]
//   - [ISparseTexturePageTable.SetBuffer]
//   - [ISparseTexturePageTable.Descriptor]
//   - [ISparseTexturePageTable.SetDescriptor]
//   - [ISparseTexturePageTable.TextureStream]
//   - [ISparseTexturePageTable.SetTextureStream]
type ISparseTexturePageTable interface {
	objectivec.IObject

	// Topic: Methods

	DumpPageTableWithLabelWaitOnQueueTimeoutMS(label objectivec.IObject, queue objectivec.IObject, timeoutMS uint64)
	InitWithBufferDescriptor(buffer objectivec.IObject, descriptor objectivec.IObject) SparseTexturePageTable
	Buffer() objectivec.IObject
	SetBuffer(value objectivec.IObject)
	Descriptor() objectivec.IObject
	SetDescriptor(value objectivec.IObject)
	TextureStream() uint64
	SetTextureStream(value uint64)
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

func NewSparseTexturePageTableWithBufferDescriptor(buffer objectivec.IObject, descriptor objectivec.IObject) SparseTexturePageTable {
	instance := getSparseTexturePageTableClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBuffer:descriptor:"), buffer, descriptor)
	return SparseTexturePageTableFromID(rv)
}

func (s SparseTexturePageTable) DumpPageTableWithLabelWaitOnQueueTimeoutMS(label objectivec.IObject, queue objectivec.IObject, timeoutMS uint64) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dumpPageTableWithLabel:waitOnQueue:timeoutMS:"), label, queue, timeoutMS)
}
func (s SparseTexturePageTable) InitWithBufferDescriptor(buffer objectivec.IObject, descriptor objectivec.IObject) SparseTexturePageTable {
	rv := objc.SendIfResponds[SparseTexturePageTable](s.ID, objc.Sel("initWithBuffer:descriptor:"), buffer, descriptor)
	return rv
}

func (_SparseTexturePageTableClass SparseTexturePageTableClass) SliceCountForDescriptor(descriptor objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_SparseTexturePageTableClass.class), objc.Sel("sliceCountForDescriptor:"), descriptor)
	return rv
}
func (_SparseTexturePageTableClass SparseTexturePageTableClass) ComputeRequiredBufferByteCountWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_SparseTexturePageTableClass.class), objc.Sel("computeRequiredBufferByteCountWithDevice:descriptor:"), device, descriptor)
	return rv
}

func (s SparseTexturePageTable) Buffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("buffer"))
	return objectivec.Object{ID: rv}
}
func (s SparseTexturePageTable) SetBuffer(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBuffer:"), value)
}
func (s SparseTexturePageTable) Descriptor() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("descriptor"))
	return objectivec.Object{ID: rv}
}
func (s SparseTexturePageTable) SetDescriptor(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDescriptor:"), value)
}
func (s SparseTexturePageTable) TextureStream() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("textureStream"))
	return rv
}
func (s SparseTexturePageTable) SetTextureStream(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTextureStream:"), value)
}
