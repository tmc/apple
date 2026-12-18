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
//   - [DvtVMURangeArray.AddRange]
//   - [DvtVMURangeArray.AddRanges]
//   - [DvtVMURangeArray.ContainsLocation]
//   - [DvtVMURangeArray.ContainsRange]
//   - [DvtVMURangeArray.Count]
//   - [DvtVMURangeArray.IndexForLocation]
//   - [DvtVMURangeArray.InsertRangeAtIndex]
//   - [DvtVMURangeArray.IntersectsLocation]
//   - [DvtVMURangeArray.IntersectsRange]
//   - [DvtVMURangeArray.LargestRange]
//   - [DvtVMURangeArray.Range]
//   - [DvtVMURangeArray.RangeAtIndex]
//   - [DvtVMURangeArray.RangeForLocation]
//   - [DvtVMURangeArray.Ranges]
//   - [DvtVMURangeArray.RemoveAllRanges]
//   - [DvtVMURangeArray.RemoveRangeAtIndex]
//   - [DvtVMURangeArray.SetCapacity]
//   - [DvtVMURangeArray.Sort]
//   - [DvtVMURangeArray.SubrangeNotExcludedBySelfForRange]
//   - [DvtVMURangeArray.SumLengths]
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
//   - [IDvtVMURangeArray.AddRange]
//   - [IDvtVMURangeArray.AddRanges]
//   - [IDvtVMURangeArray.ContainsLocation]
//   - [IDvtVMURangeArray.ContainsRange]
//   - [IDvtVMURangeArray.Count]
//   - [IDvtVMURangeArray.IndexForLocation]
//   - [IDvtVMURangeArray.InsertRangeAtIndex]
//   - [IDvtVMURangeArray.IntersectsLocation]
//   - [IDvtVMURangeArray.IntersectsRange]
//   - [IDvtVMURangeArray.LargestRange]
//   - [IDvtVMURangeArray.Range]
//   - [IDvtVMURangeArray.RangeAtIndex]
//   - [IDvtVMURangeArray.RangeForLocation]
//   - [IDvtVMURangeArray.Ranges]
//   - [IDvtVMURangeArray.RemoveAllRanges]
//   - [IDvtVMURangeArray.RemoveRangeAtIndex]
//   - [IDvtVMURangeArray.SetCapacity]
//   - [IDvtVMURangeArray.Sort]
//   - [IDvtVMURangeArray.SubrangeNotExcludedBySelfForRange]
//   - [IDvtVMURangeArray.SumLengths]
//   - [IDvtVMURangeArray.InitWithRangesCount]
type IDvtVMURangeArray interface {
	objectivec.IObject

	// Topic: Methods

	AddRange(range_ VMURange)
	AddRanges(ranges objectivec.IObject)
	ContainsLocation(location uint64) bool
	ContainsRange(range_ VMURange) bool
	Count() uint32
	IndexForLocation(location uint64) uint64
	InsertRangeAtIndex(range_ VMURange, index uint32)
	IntersectsLocation(location uint64) bool
	IntersectsRange(range_ VMURange) bool
	LargestRange() VMURange
	Range() VMURange
	RangeAtIndex(index uint32) VMURange
	RangeForLocation(location uint64) VMURange
	Ranges() *VMURange
	RemoveAllRanges()
	RemoveRangeAtIndex(index uint32)
	SetCapacity(capacity uint32)
	Sort()
	SubrangeNotExcludedBySelfForRange(range_ VMURange) VMURange
	SumLengths() uint64
	InitWithRangesCount(ranges []VMURange, count uint32) DvtVMURangeArray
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

func NewDvtVMURangeArrayWithRangesCount(ranges []VMURange, count uint32) DvtVMURangeArray {
	instance := getDvtVMURangeArrayClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRanges:count:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMURangeArray{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRanges:count:"), objc.CArray(ranges), count)
	return DvtVMURangeArrayFromID(rv)
}

func (d DvtVMURangeArray) AddRange(range_ VMURange) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addRange:"), range_)
}
func (d DvtVMURangeArray) AddRanges(ranges objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addRanges:"), ranges)
}
func (d DvtVMURangeArray) ContainsLocation(location uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("containsLocation:"), location)
	return rv
}
func (d DvtVMURangeArray) ContainsRange(range_ VMURange) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("containsRange:"), range_)
	return rv
}
func (d DvtVMURangeArray) Count() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("count"))
	return rv
}
func (d DvtVMURangeArray) IndexForLocation(location uint64) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("indexForLocation:"), location)
	return rv
}
func (d DvtVMURangeArray) InsertRangeAtIndex(range_ VMURange, index uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("insertRange:atIndex:"), range_, index)
}
func (d DvtVMURangeArray) IntersectsLocation(location uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("intersectsLocation:"), location)
	return rv
}
func (d DvtVMURangeArray) IntersectsRange(range_ VMURange) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("intersectsRange:"), range_)
	return rv
}
func (d DvtVMURangeArray) LargestRange() VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("largestRange"))
	return VMURange(rv)
}
func (d DvtVMURangeArray) Range() VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("range"))
	return VMURange(rv)
}
func (d DvtVMURangeArray) RangeAtIndex(index uint32) VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("rangeAtIndex:"), index)
	return VMURange(rv)
}
func (d DvtVMURangeArray) RangeForLocation(location uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("rangeForLocation:"), location)
	return VMURange(rv)
}
func (d DvtVMURangeArray) Ranges() *VMURange {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("ranges"))
	return (*VMURange)(rv)
}
func (d DvtVMURangeArray) RemoveAllRanges() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("removeAllRanges"))
}
func (d DvtVMURangeArray) RemoveRangeAtIndex(index uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("removeRangeAtIndex:"), index)
}
func (d DvtVMURangeArray) SetCapacity(capacity uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCapacity:"), capacity)
}
func (d DvtVMURangeArray) Sort() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sort"))
}
func (d DvtVMURangeArray) SubrangeNotExcludedBySelfForRange(range_ VMURange) VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("subrangeNotExcludedBySelfForRange:"), range_)
	return VMURange(rv)
}
func (d DvtVMURangeArray) SumLengths() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("sumLengths"))
	return rv
}
func (d DvtVMURangeArray) InitWithRangesCount(ranges []VMURange, count uint32) DvtVMURangeArray {
	rv := objc.SendIfResponds[DvtVMURangeArray](d.ID, objc.Sel("initWithRanges:count:"), objc.CArray(ranges), count)
	return rv
}
