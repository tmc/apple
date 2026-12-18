// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplaySharedBufferRange] class.
var (
	_GTMTLReplaySharedBufferRangeClass     GTMTLReplaySharedBufferRangeClass
	_GTMTLReplaySharedBufferRangeClassOnce sync.Once
)

func getGTMTLReplaySharedBufferRangeClass() GTMTLReplaySharedBufferRangeClass {
	_GTMTLReplaySharedBufferRangeClassOnce.Do(func() {
		_GTMTLReplaySharedBufferRangeClass = GTMTLReplaySharedBufferRangeClass{class: objc.GetClass("GTMTLReplaySharedBufferRange")}
	})
	return _GTMTLReplaySharedBufferRangeClass
}

// GetGTMTLReplaySharedBufferRangeClass returns the class object for GTMTLReplaySharedBufferRange.
func GetGTMTLReplaySharedBufferRangeClass() GTMTLReplaySharedBufferRangeClass {
	return getGTMTLReplaySharedBufferRangeClass()
}

type GTMTLReplaySharedBufferRangeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplaySharedBufferRangeClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplaySharedBufferRangeClass) Alloc() GTMTLReplaySharedBufferRange {
	rv := objc.SendIfResponds[GTMTLReplaySharedBufferRange](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplaySharedBufferRange.Contents]
//   - [GTMTLReplaySharedBufferRange.Data]
//   - [GTMTLReplaySharedBufferRange.DataWithLength]
//   - [GTMTLReplaySharedBufferRange.HeapBuffer]
//   - [GTMTLReplaySharedBufferRange.HeapLocation]
//   - [GTMTLReplaySharedBufferRange.Length]
//   - [GTMTLReplaySharedBufferRange.TensorAlias]
//   - [GTMTLReplaySharedBufferRange.InitWithBuffer]
//   - [GTMTLReplaySharedBufferRange.InitWithHeapRange]
type GTMTLReplaySharedBufferRange struct {
	objectivec.Object
}

// GTMTLReplaySharedBufferRangeFromID constructs a [GTMTLReplaySharedBufferRange] from an objc.ID.
func GTMTLReplaySharedBufferRangeFromID(id objc.ID) GTMTLReplaySharedBufferRange {
	return GTMTLReplaySharedBufferRange{objectivec.Object{ID: id}}
}

// Ensure GTMTLReplaySharedBufferRange implements IGTMTLReplaySharedBufferRange.
var _ IGTMTLReplaySharedBufferRange = GTMTLReplaySharedBufferRange{}

// An interface definition for the [GTMTLReplaySharedBufferRange] class.
//
// # Methods
//
//   - [IGTMTLReplaySharedBufferRange.Contents]
//   - [IGTMTLReplaySharedBufferRange.Data]
//   - [IGTMTLReplaySharedBufferRange.DataWithLength]
//   - [IGTMTLReplaySharedBufferRange.HeapBuffer]
//   - [IGTMTLReplaySharedBufferRange.HeapLocation]
//   - [IGTMTLReplaySharedBufferRange.Length]
//   - [IGTMTLReplaySharedBufferRange.TensorAlias]
//   - [IGTMTLReplaySharedBufferRange.InitWithBuffer]
//   - [IGTMTLReplaySharedBufferRange.InitWithHeapRange]
type IGTMTLReplaySharedBufferRange interface {
	objectivec.IObject

	// Topic: Methods

	Contents() unsafe.Pointer
	Data() objectivec.IObject
	DataWithLength(length uint64) objectivec.IObject
	HeapBuffer() objectivec.IObject
	HeapLocation() uint64
	Length() uint64
	TensorAlias(alias objectivec.IObject) objectivec.IObject
	InitWithBuffer(buffer objectivec.IObject) GTMTLReplaySharedBufferRange
	InitWithHeapRange(heap objectivec.IObject, range_ foundation.NSRange) GTMTLReplaySharedBufferRange
}

// Init initializes the instance.
func (g GTMTLReplaySharedBufferRange) Init() GTMTLReplaySharedBufferRange {
	rv := objc.SendIfResponds[GTMTLReplaySharedBufferRange](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplaySharedBufferRange) Autorelease() GTMTLReplaySharedBufferRange {
	rv := objc.SendIfResponds[GTMTLReplaySharedBufferRange](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplaySharedBufferRange creates a new GTMTLReplaySharedBufferRange instance.
func NewGTMTLReplaySharedBufferRange() GTMTLReplaySharedBufferRange {
	class := getGTMTLReplaySharedBufferRangeClass()
	rv := objc.SendIfResponds[GTMTLReplaySharedBufferRange](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplaySharedBufferRangeWithBuffer(buffer objectivec.IObject) GTMTLReplaySharedBufferRange {
	instance := getGTMTLReplaySharedBufferRangeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplaySharedBufferRange{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBuffer:"), buffer)
	return GTMTLReplaySharedBufferRangeFromID(rv)
}

func NewGTMTLReplaySharedBufferRangeWithHeapRange(heap objectivec.IObject, range_ foundation.NSRange) GTMTLReplaySharedBufferRange {
	instance := getGTMTLReplaySharedBufferRangeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithHeap:range:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplaySharedBufferRange{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithHeap:range:"), heap, range_)
	return GTMTLReplaySharedBufferRangeFromID(rv)
}

func (g GTMTLReplaySharedBufferRange) Contents() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("contents"))
	return rv
}
func (g GTMTLReplaySharedBufferRange) Data() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("data"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplaySharedBufferRange) DataWithLength(length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dataWithLength:"), length)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplaySharedBufferRange) HeapBuffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("heapBuffer"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplaySharedBufferRange) HeapLocation() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("heapLocation"))
	return rv
}
func (g GTMTLReplaySharedBufferRange) Length() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("length"))
	return rv
}
func (g GTMTLReplaySharedBufferRange) TensorAlias(alias objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tensorAlias:"), alias)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplaySharedBufferRange) InitWithBuffer(buffer objectivec.IObject) GTMTLReplaySharedBufferRange {
	rv := objc.SendIfResponds[GTMTLReplaySharedBufferRange](g.ID, objc.Sel("initWithBuffer:"), buffer)
	return rv
}
func (g GTMTLReplaySharedBufferRange) InitWithHeapRange(heap objectivec.IObject, range_ foundation.NSRange) GTMTLReplaySharedBufferRange {
	rv := objc.SendIfResponds[GTMTLReplaySharedBufferRange](g.ID, objc.Sel("initWithHeap:range:"), heap, range_)
	return rv
}
