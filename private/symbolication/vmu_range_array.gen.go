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
//   - [VMURangeArray.Range]
//   - [VMURangeArray.AddRange]
//   - [VMURangeArray.ContainsLocation]
//   - [VMURangeArray.SetCapacity]
//   - [VMURangeArray.RangeAtIndex]
//   - [VMURangeArray.Ranges]
//   - [VMURangeArray.ContainsRange]
//   - [VMURangeArray.Sort]
//   - [VMURangeArray.Count]
//   - [VMURangeArray.Dealloc]
//   - [VMURangeArray.IntersectsRange]
//   - [VMURangeArray.InsertRangeAtIndex]
//   - [VMURangeArray.RemoveRangeAtIndex]
//   - [VMURangeArray.RemoveAllRanges]
//   - [VMURangeArray.AddRanges]
//   - [VMURangeArray.IndexForLocation]
//   - [VMURangeArray.IntersectsLocation]
//   - [VMURangeArray.LargestRange]
//   - [VMURangeArray.RangeForLocation]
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
//   - [IVMURangeArray.Range]
//   - [IVMURangeArray.AddRange]
//   - [IVMURangeArray.ContainsLocation]
//   - [IVMURangeArray.SetCapacity]
//   - [IVMURangeArray.RangeAtIndex]
//   - [IVMURangeArray.Ranges]
//   - [IVMURangeArray.ContainsRange]
//   - [IVMURangeArray.Sort]
//   - [IVMURangeArray.Count]
//   - [IVMURangeArray.Dealloc]
//   - [IVMURangeArray.IntersectsRange]
//   - [IVMURangeArray.InsertRangeAtIndex]
//   - [IVMURangeArray.RemoveRangeAtIndex]
//   - [IVMURangeArray.RemoveAllRanges]
//   - [IVMURangeArray.AddRanges]
//   - [IVMURangeArray.IndexForLocation]
//   - [IVMURangeArray.IntersectsLocation]
//   - [IVMURangeArray.LargestRange]
//   - [IVMURangeArray.RangeForLocation]
//   - [IVMURangeArray.SubrangeNotExcludedBySelfForRange]
//   - [IVMURangeArray.SumLengths]
//   - [IVMURangeArray.InitWithRangesCount]
type IVMURangeArray interface {
	objectivec.IObject

	// Topic: Methods

	Range() unsafe.Pointer
	AddRange(range_ unsafe.Pointer)
	ContainsLocation(location uint64) bool
	SetCapacity(capacity uint32)
	RangeAtIndex(index uint32) unsafe.Pointer
	Ranges() unsafe.Pointer
	ContainsRange(range_ unsafe.Pointer) bool
	Sort()
	Count() uint32
	Dealloc()
	IntersectsRange(range_ unsafe.Pointer) bool
	InsertRangeAtIndex(range_ unsafe.Pointer, index uint32)
	RemoveRangeAtIndex(index uint32)
	RemoveAllRanges()
	AddRanges(ranges objectivec.IObject)
	IndexForLocation(location uint64) uint64
	IntersectsLocation(location uint64) bool
	LargestRange() unsafe.Pointer
	RangeForLocation(location uint64) unsafe.Pointer
	SubrangeNotExcludedBySelfForRange(range_ unsafe.Pointer) unsafe.Pointer
	SumLengths() uint64
	InitWithRangesCount(ranges []uintptr, count uint32) VMURangeArray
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

func NewVMURangeArrayWithRangesCount(ranges []uintptr, count uint32) VMURangeArray {
	instance := getVMURangeArrayClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRanges:count:"), objc.CArray(ranges), count)
	return VMURangeArrayFromID(rv)
}

func (v VMURangeArray) Range() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("range"))
	return rv
}
func (v VMURangeArray) AddRange(range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addRange:"), range_)
}
func (v VMURangeArray) ContainsLocation(location uint64) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("containsLocation:"), location)
	return rv
}
func (v VMURangeArray) SetCapacity(capacity uint32) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setCapacity:"), capacity)
}
func (v VMURangeArray) RangeAtIndex(index uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("rangeAtIndex:"), index)
	return rv
}
func (v VMURangeArray) Ranges() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("ranges"))
	return rv
}
func (v VMURangeArray) ContainsRange(range_ unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("containsRange:"), range_)
	return rv
}
func (v VMURangeArray) Sort() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sort"))
}
func (v VMURangeArray) Count() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("count"))
	return rv
}
func (v VMURangeArray) Dealloc() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dealloc"))
}
func (v VMURangeArray) IntersectsRange(range_ unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("intersectsRange:"), range_)
	return rv
}
func (v VMURangeArray) InsertRangeAtIndex(range_ unsafe.Pointer, index uint32) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("insertRange:atIndex:"), range_, index)
}
func (v VMURangeArray) RemoveRangeAtIndex(index uint32) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("removeRangeAtIndex:"), index)
}
func (v VMURangeArray) RemoveAllRanges() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("removeAllRanges"))
}
func (v VMURangeArray) AddRanges(ranges objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addRanges:"), ranges)
}
func (v VMURangeArray) IndexForLocation(location uint64) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("indexForLocation:"), location)
	return rv
}
func (v VMURangeArray) IntersectsLocation(location uint64) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("intersectsLocation:"), location)
	return rv
}
func (v VMURangeArray) LargestRange() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("largestRange"))
	return rv
}
func (v VMURangeArray) RangeForLocation(location uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("rangeForLocation:"), location)
	return rv
}
func (v VMURangeArray) SubrangeNotExcludedBySelfForRange(range_ unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("subrangeNotExcludedBySelfForRange:"), range_)
	return rv
}
func (v VMURangeArray) SumLengths() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("sumLengths"))
	return rv
}
func (v VMURangeArray) InitWithRangesCount(ranges []uintptr, count uint32) VMURangeArray {
	rv := objc.SendIfResponds[VMURangeArray](v.ID, objc.Sel("initWithRanges:count:"), objc.CArray(ranges), count)
	return rv
}
