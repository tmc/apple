// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMURangeArray] class.
var (
	_VMURangeArrayClass     VMURangeArrayClass
	_VMURangeArrayClassOnce sync.Once
)

func getVMURangeArrayClass() VMURangeArrayClass {
	_VMURangeArrayClassOnce.Do(func() {
		_VMURangeArrayClass = VMURangeArrayClass{class: objc.GetClass("VMURangeArray")}
	})
	return _VMURangeArrayClass
}

// GetVMURangeArrayClass returns the class object for VMURangeArray.
func GetVMURangeArrayClass() VMURangeArrayClass {
	return getVMURangeArrayClass()
}

type VMURangeArrayClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMURangeArrayClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMURangeArrayClass) Alloc() VMURangeArray {
	rv := objc.SendIfResponds[VMURangeArray](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMURangeArray.AddRange]
//   - [VMURangeArray.AddRanges]
//   - [VMURangeArray.ContainsLocation]
//   - [VMURangeArray.ContainsRange]
//   - [VMURangeArray.Count]
//   - [VMURangeArray.IndexForLocation]
//   - [VMURangeArray.InsertRangeAtIndex]
//   - [VMURangeArray.IntersectsLocation]
//   - [VMURangeArray.IntersectsRange]
//   - [VMURangeArray.LargestRange]
//   - [VMURangeArray.Range]
//   - [VMURangeArray.RangeAtIndex]
//   - [VMURangeArray.RangeForLocation]
//   - [VMURangeArray.Ranges]
//   - [VMURangeArray.RemoveAllRanges]
//   - [VMURangeArray.RemoveRangeAtIndex]
//   - [VMURangeArray.SetCapacity]
//   - [VMURangeArray.Sort]
//   - [VMURangeArray.SubrangeNotExcludedBySelfForRange]
//   - [VMURangeArray.SumLengths]
//   - [VMURangeArray.InitWithRangesCount]
type VMURangeArray struct {
	objectivec.Object
}

// VMURangeArrayFromID constructs a [VMURangeArray] from an objc.ID.
func VMURangeArrayFromID(id objc.ID) VMURangeArray {
	return VMURangeArray{objectivec.Object{ID: id}}
}

// Ensure VMURangeArray implements IVMURangeArray.
var _ IVMURangeArray = VMURangeArray{}

// An interface definition for the [VMURangeArray] class.
//
// # Methods
//
//   - [IVMURangeArray.AddRange]
//   - [IVMURangeArray.AddRanges]
//   - [IVMURangeArray.ContainsLocation]
//   - [IVMURangeArray.ContainsRange]
//   - [IVMURangeArray.Count]
//   - [IVMURangeArray.IndexForLocation]
//   - [IVMURangeArray.InsertRangeAtIndex]
//   - [IVMURangeArray.IntersectsLocation]
//   - [IVMURangeArray.IntersectsRange]
//   - [IVMURangeArray.LargestRange]
//   - [IVMURangeArray.Range]
//   - [IVMURangeArray.RangeAtIndex]
//   - [IVMURangeArray.RangeForLocation]
//   - [IVMURangeArray.Ranges]
//   - [IVMURangeArray.RemoveAllRanges]
//   - [IVMURangeArray.RemoveRangeAtIndex]
//   - [IVMURangeArray.SetCapacity]
//   - [IVMURangeArray.Sort]
//   - [IVMURangeArray.SubrangeNotExcludedBySelfForRange]
//   - [IVMURangeArray.SumLengths]
//   - [IVMURangeArray.InitWithRangesCount]
type IVMURangeArray interface {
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
	InitWithRangesCount(ranges []VMURange, count uint32) VMURangeArray
}

// Init initializes the instance.
func (v VMURangeArray) Init() VMURangeArray {
	rv := objc.SendIfResponds[VMURangeArray](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMURangeArray) Autorelease() VMURangeArray {
	rv := objc.SendIfResponds[VMURangeArray](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMURangeArray creates a new VMURangeArray instance.
func NewVMURangeArray() VMURangeArray {
	class := getVMURangeArrayClass()
	rv := objc.SendIfResponds[VMURangeArray](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMURangeArrayWithRangesCount(ranges []VMURange, count uint32) VMURangeArray {
	instance := getVMURangeArrayClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRanges:count:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMURangeArray{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRanges:count:"), objc.CArray(ranges), count)
	return VMURangeArrayFromID(rv)
}

func (v VMURangeArray) AddRange(range_ VMURange) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addRange:"), range_)
}
func (v VMURangeArray) AddRanges(ranges objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addRanges:"), ranges)
}
func (v VMURangeArray) ContainsLocation(location uint64) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("containsLocation:"), location)
	return rv
}
func (v VMURangeArray) ContainsRange(range_ VMURange) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("containsRange:"), range_)
	return rv
}
func (v VMURangeArray) Count() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("count"))
	return rv
}
func (v VMURangeArray) IndexForLocation(location uint64) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("indexForLocation:"), location)
	return rv
}
func (v VMURangeArray) InsertRangeAtIndex(range_ VMURange, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("insertRange:atIndex:"), range_, index)
}
func (v VMURangeArray) IntersectsLocation(location uint64) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("intersectsLocation:"), location)
	return rv
}
func (v VMURangeArray) IntersectsRange(range_ VMURange) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("intersectsRange:"), range_)
	return rv
}
func (v VMURangeArray) LargestRange() VMURange {
	rv := objc.SendIfResponds[VMURange](v.ID, objc.Sel("largestRange"))
	return VMURange(rv)
}
func (v VMURangeArray) Range() VMURange {
	rv := objc.SendIfResponds[VMURange](v.ID, objc.Sel("range"))
	return VMURange(rv)
}
func (v VMURangeArray) RangeAtIndex(index uint32) VMURange {
	rv := objc.SendIfResponds[VMURange](v.ID, objc.Sel("rangeAtIndex:"), index)
	return VMURange(rv)
}
func (v VMURangeArray) RangeForLocation(location uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](v.ID, objc.Sel("rangeForLocation:"), location)
	return VMURange(rv)
}
func (v VMURangeArray) Ranges() *VMURange {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("ranges"))
	return (*VMURange)(rv)
}
func (v VMURangeArray) RemoveAllRanges() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("removeAllRanges"))
}
func (v VMURangeArray) RemoveRangeAtIndex(index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("removeRangeAtIndex:"), index)
}
func (v VMURangeArray) SetCapacity(capacity uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setCapacity:"), capacity)
}
func (v VMURangeArray) Sort() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sort"))
}
func (v VMURangeArray) SubrangeNotExcludedBySelfForRange(range_ VMURange) VMURange {
	rv := objc.SendIfResponds[VMURange](v.ID, objc.Sel("subrangeNotExcludedBySelfForRange:"), range_)
	return VMURange(rv)
}
func (v VMURangeArray) SumLengths() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("sumLengths"))
	return rv
}
func (v VMURangeArray) InitWithRangesCount(ranges []VMURange, count uint32) VMURangeArray {
	rv := objc.SendIfResponds[VMURangeArray](v.ID, objc.Sel("initWithRanges:count:"), objc.CArray(ranges), count)
	return rv
}
