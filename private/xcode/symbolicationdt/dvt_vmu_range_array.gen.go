// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMURangeArray] class.
var (
	_DvtVMURangeArrayClass     DvtVMURangeArrayClass
	_DvtVMURangeArrayClassOnce sync.Once
)

func getDvtVMURangeArrayClass() DvtVMURangeArrayClass {
	_DvtVMURangeArrayClassOnce.Do(func() {
		_DvtVMURangeArrayClass = DvtVMURangeArrayClass{class: objc.GetClass("DVT_VMURangeArray")}
	})
	return _DvtVMURangeArrayClass
}

// GetDvtVMURangeArrayClass returns the class object for DVT_VMURangeArray.
func GetDvtVMURangeArrayClass() DvtVMURangeArrayClass {
	return getDvtVMURangeArrayClass()
}

type DvtVMURangeArrayClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMURangeArrayClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMURangeArrayClass) Alloc() DvtVMURangeArray {
	rv := objc.SendIfResponds[DvtVMURangeArray](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMURangeArray.Dealloc]
//   - [DvtVMURangeArray.SetCapacity]
//   - [DvtVMURangeArray.Sort]
//   - [DvtVMURangeArray.AddRange]
//   - [DvtVMURangeArray.AddRanges]
//   - [DvtVMURangeArray.RangeAtIndex]
//   - [DvtVMURangeArray.IndexForLocation]
//   - [DvtVMURangeArray.RangeForLocation]
//   - [DvtVMURangeArray.InsertRangeAtIndex]
//   - [DvtVMURangeArray.RemoveRangeAtIndex]
//   - [DvtVMURangeArray.RemoveAllRanges]
//   - [DvtVMURangeArray.ContainsLocation]
//   - [DvtVMURangeArray.IntersectsLocation]
//   - [DvtVMURangeArray.ContainsRange]
//   - [DvtVMURangeArray.IntersectsRange]
//   - [DvtVMURangeArray.SubrangeNotExcludedBySelfForRange]
//   - [DvtVMURangeArray.Range]
//   - [DvtVMURangeArray.LargestRange]
//   - [DvtVMURangeArray.SumLengths]
//   - [DvtVMURangeArray.Ranges]
//   - [DvtVMURangeArray.Count]
//   - [DvtVMURangeArray.InitWithRangesCount]
type DvtVMURangeArray struct {
	objectivec.Object
}

// DvtVMURangeArrayFromID constructs a [DvtVMURangeArray] from an objc.ID.
func DvtVMURangeArrayFromID(id objc.ID) DvtVMURangeArray {
	return DvtVMURangeArray{objectivec.Object{ID: id}}
}

// DVT_VMURangeArrayFromID is an alias for [DvtVMURangeArrayFromID] for cross-framework compatibility.
func DVT_VMURangeArrayFromID(id objc.ID) DvtVMURangeArray { return DvtVMURangeArrayFromID(id) }

// Ensure DvtVMURangeArray implements IDvtVMURangeArray.
var _ IDvtVMURangeArray = DvtVMURangeArray{}

// An interface definition for the [DvtVMURangeArray] class.
//
// # Methods
//
//   - [IDvtVMURangeArray.Dealloc]
//   - [IDvtVMURangeArray.SetCapacity]
//   - [IDvtVMURangeArray.Sort]
//   - [IDvtVMURangeArray.AddRange]
//   - [IDvtVMURangeArray.AddRanges]
//   - [IDvtVMURangeArray.RangeAtIndex]
//   - [IDvtVMURangeArray.IndexForLocation]
//   - [IDvtVMURangeArray.RangeForLocation]
//   - [IDvtVMURangeArray.InsertRangeAtIndex]
//   - [IDvtVMURangeArray.RemoveRangeAtIndex]
//   - [IDvtVMURangeArray.RemoveAllRanges]
//   - [IDvtVMURangeArray.ContainsLocation]
//   - [IDvtVMURangeArray.IntersectsLocation]
//   - [IDvtVMURangeArray.ContainsRange]
//   - [IDvtVMURangeArray.IntersectsRange]
//   - [IDvtVMURangeArray.SubrangeNotExcludedBySelfForRange]
//   - [IDvtVMURangeArray.Range]
//   - [IDvtVMURangeArray.LargestRange]
//   - [IDvtVMURangeArray.SumLengths]
//   - [IDvtVMURangeArray.Ranges]
//   - [IDvtVMURangeArray.Count]
//   - [IDvtVMURangeArray.InitWithRangesCount]
type IDvtVMURangeArray interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	SetCapacity(capacity uint32)
	Sort()
	AddRange(range_ unsafe.Pointer)
	AddRanges(ranges objectivec.IObject)
	RangeAtIndex(index uint32) unsafe.Pointer
	IndexForLocation(location uint64) uint64
	RangeForLocation(location uint64) unsafe.Pointer
	InsertRangeAtIndex(range_ unsafe.Pointer, index uint32)
	RemoveRangeAtIndex(index uint32)
	RemoveAllRanges()
	ContainsLocation(location uint64) bool
	IntersectsLocation(location uint64) bool
	ContainsRange(range_ unsafe.Pointer) bool
	IntersectsRange(range_ unsafe.Pointer) bool
	SubrangeNotExcludedBySelfForRange(range_ unsafe.Pointer) unsafe.Pointer
	Range() unsafe.Pointer
	LargestRange() unsafe.Pointer
	SumLengths() uint64
	Ranges() unsafe.Pointer
	Count() uint32
	InitWithRangesCount(ranges []uintptr, count uint32) DvtVMURangeArray
}

// Init initializes the instance.
func (d DvtVMURangeArray) Init() DvtVMURangeArray {
	rv := objc.SendIfResponds[DvtVMURangeArray](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMURangeArray) Autorelease() DvtVMURangeArray {
	rv := objc.SendIfResponds[DvtVMURangeArray](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMURangeArray creates a new DvtVMURangeArray instance.
func NewDvtVMURangeArray() DvtVMURangeArray {
	class := getDvtVMURangeArrayClass()
	rv := objc.SendIfResponds[DvtVMURangeArray](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMURangeArrayWithRangesCount(ranges []uintptr, count uint32) DvtVMURangeArray {
	instance := getDvtVMURangeArrayClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRanges:count:"), objc.CArray(ranges), count)
	return DvtVMURangeArrayFromID(rv)
}

func (d DvtVMURangeArray) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMURangeArray) SetCapacity(capacity uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setCapacity:"), capacity)
}
func (d DvtVMURangeArray) Sort() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sort"))
}
func (d DvtVMURangeArray) AddRange(range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addRange:"), range_)
}
func (d DvtVMURangeArray) AddRanges(ranges objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addRanges:"), ranges)
}
func (d DvtVMURangeArray) RangeAtIndex(index uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("rangeAtIndex:"), index)
	return rv
}
func (d DvtVMURangeArray) IndexForLocation(location uint64) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("indexForLocation:"), location)
	return rv
}
func (d DvtVMURangeArray) RangeForLocation(location uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("rangeForLocation:"), location)
	return rv
}
func (d DvtVMURangeArray) InsertRangeAtIndex(range_ unsafe.Pointer, index uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("insertRange:atIndex:"), range_, index)
}
func (d DvtVMURangeArray) RemoveRangeAtIndex(index uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("removeRangeAtIndex:"), index)
}
func (d DvtVMURangeArray) RemoveAllRanges() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("removeAllRanges"))
}
func (d DvtVMURangeArray) ContainsLocation(location uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("containsLocation:"), location)
	return rv
}
func (d DvtVMURangeArray) IntersectsLocation(location uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("intersectsLocation:"), location)
	return rv
}
func (d DvtVMURangeArray) ContainsRange(range_ unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("containsRange:"), range_)
	return rv
}
func (d DvtVMURangeArray) IntersectsRange(range_ unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("intersectsRange:"), range_)
	return rv
}
func (d DvtVMURangeArray) SubrangeNotExcludedBySelfForRange(range_ unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("subrangeNotExcludedBySelfForRange:"), range_)
	return rv
}
func (d DvtVMURangeArray) Range() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("range"))
	return rv
}
func (d DvtVMURangeArray) LargestRange() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("largestRange"))
	return rv
}
func (d DvtVMURangeArray) SumLengths() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("sumLengths"))
	return rv
}
func (d DvtVMURangeArray) Ranges() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("ranges"))
	return rv
}
func (d DvtVMURangeArray) Count() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("count"))
	return rv
}
func (d DvtVMURangeArray) InitWithRangesCount(ranges []uintptr, count uint32) DvtVMURangeArray {
	rv := objc.SendIfResponds[DvtVMURangeArray](d.ID, objc.Sel("initWithRanges:count:"), objc.CArray(ranges), count)
	return rv
}
