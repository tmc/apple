// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUNonOverlappingRangeArray] class.
var (
	_DvtVMUNonOverlappingRangeArrayClass     DvtVMUNonOverlappingRangeArrayClass
	_DvtVMUNonOverlappingRangeArrayClassOnce sync.Once
)

func getDvtVMUNonOverlappingRangeArrayClass() DvtVMUNonOverlappingRangeArrayClass {
	_DvtVMUNonOverlappingRangeArrayClassOnce.Do(func() {
		_DvtVMUNonOverlappingRangeArrayClass = DvtVMUNonOverlappingRangeArrayClass{class: objc.GetClass("DVT_VMUNonOverlappingRangeArray")}
	})
	return _DvtVMUNonOverlappingRangeArrayClass
}

// GetDvtVMUNonOverlappingRangeArrayClass returns the class object for DVT_VMUNonOverlappingRangeArray.
func GetDvtVMUNonOverlappingRangeArrayClass() DvtVMUNonOverlappingRangeArrayClass {
	return getDvtVMUNonOverlappingRangeArrayClass()
}

type DvtVMUNonOverlappingRangeArrayClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUNonOverlappingRangeArrayClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUNonOverlappingRangeArrayClass) Alloc() DvtVMUNonOverlappingRangeArray {
	rv := objc.SendIfResponds[DvtVMUNonOverlappingRangeArray](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUNonOverlappingRangeArray.AddOrExtendRange]
//   - [DvtVMUNonOverlappingRangeArray.SortAndMergeRanges]
//   - [DvtVMUNonOverlappingRangeArray.MergeRange]
//   - [DvtVMUNonOverlappingRangeArray.MergeRanges]
//   - [DvtVMUNonOverlappingRangeArray.MergeRangeExcludingRanges]
//   - [DvtVMUNonOverlappingRangeArray.MergeRangesExcludingRanges]
//   - [DvtVMUNonOverlappingRangeArray._mergeAllBitsOfRangeExcludingRangesMergeRanges]
//   - [DvtVMUNonOverlappingRangeArray.SubtractMergeRanges]
type DvtVMUNonOverlappingRangeArray struct {
	DvtVMURangeArray
}

// DvtVMUNonOverlappingRangeArrayFromID constructs a [DvtVMUNonOverlappingRangeArray] from an objc.ID.
func DvtVMUNonOverlappingRangeArrayFromID(id objc.ID) DvtVMUNonOverlappingRangeArray {
	return DvtVMUNonOverlappingRangeArray{DvtVMURangeArray: DvtVMURangeArrayFromID(id)}
}

// DVT_VMUNonOverlappingRangeArrayFromID is an alias for [DvtVMUNonOverlappingRangeArrayFromID] for cross-framework compatibility.
func DVT_VMUNonOverlappingRangeArrayFromID(id objc.ID) DvtVMUNonOverlappingRangeArray {
	return DvtVMUNonOverlappingRangeArrayFromID(id)
}

// Ensure DvtVMUNonOverlappingRangeArray implements IDvtVMUNonOverlappingRangeArray.
var _ IDvtVMUNonOverlappingRangeArray = DvtVMUNonOverlappingRangeArray{}

// An interface definition for the [DvtVMUNonOverlappingRangeArray] class.
//
// # Methods
//
//   - [IDvtVMUNonOverlappingRangeArray.AddOrExtendRange]
//   - [IDvtVMUNonOverlappingRangeArray.SortAndMergeRanges]
//   - [IDvtVMUNonOverlappingRangeArray.MergeRange]
//   - [IDvtVMUNonOverlappingRangeArray.MergeRanges]
//   - [IDvtVMUNonOverlappingRangeArray.MergeRangeExcludingRanges]
//   - [IDvtVMUNonOverlappingRangeArray.MergeRangesExcludingRanges]
//   - [IDvtVMUNonOverlappingRangeArray._mergeAllBitsOfRangeExcludingRangesMergeRanges]
//   - [IDvtVMUNonOverlappingRangeArray.SubtractMergeRanges]
type IDvtVMUNonOverlappingRangeArray interface {
	IDvtVMURangeArray

	// Topic: Methods

	AddOrExtendRange(range_ unsafe.Pointer)
	SortAndMergeRanges()
	MergeRange(range_ unsafe.Pointer)
	MergeRanges(ranges objectivec.IObject)
	MergeRangeExcludingRanges(range_ unsafe.Pointer, ranges objectivec.IObject)
	MergeRangesExcludingRanges(ranges objectivec.IObject, ranges2 objectivec.IObject)
	_mergeAllBitsOfRangeExcludingRangesMergeRanges(range_ unsafe.Pointer, ranges objectivec.IObject, ranges2 bool)
	SubtractMergeRanges(subtract objectivec.IObject, ranges bool) objectivec.IObject
}

// Init initializes the instance.
func (d DvtVMUNonOverlappingRangeArray) Init() DvtVMUNonOverlappingRangeArray {
	rv := objc.SendIfResponds[DvtVMUNonOverlappingRangeArray](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUNonOverlappingRangeArray) Autorelease() DvtVMUNonOverlappingRangeArray {
	rv := objc.SendIfResponds[DvtVMUNonOverlappingRangeArray](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUNonOverlappingRangeArray creates a new DvtVMUNonOverlappingRangeArray instance.
func NewDvtVMUNonOverlappingRangeArray() DvtVMUNonOverlappingRangeArray {
	class := getDvtVMUNonOverlappingRangeArrayClass()
	rv := objc.SendIfResponds[DvtVMUNonOverlappingRangeArray](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUNonOverlappingRangeArrayWithRangesCount(ranges []uintptr, count uint32) DvtVMUNonOverlappingRangeArray {
	instance := getDvtVMUNonOverlappingRangeArrayClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRanges:count:"), objc.CArray(ranges), count)
	return DvtVMUNonOverlappingRangeArrayFromID(rv)
}

func (d DvtVMUNonOverlappingRangeArray) AddOrExtendRange(range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addOrExtendRange:"), range_)
}
func (d DvtVMUNonOverlappingRangeArray) SortAndMergeRanges() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sortAndMergeRanges"))
}
func (d DvtVMUNonOverlappingRangeArray) MergeRange(range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mergeRange:"), range_)
}
func (d DvtVMUNonOverlappingRangeArray) MergeRanges(ranges objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mergeRanges:"), ranges)
}
func (d DvtVMUNonOverlappingRangeArray) MergeRangeExcludingRanges(range_ unsafe.Pointer, ranges objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mergeRange:excludingRanges:"), range_, ranges)
}
func (d DvtVMUNonOverlappingRangeArray) MergeRangesExcludingRanges(ranges objectivec.IObject, ranges2 objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mergeRanges:excludingRanges:"), ranges, ranges2)
}
func (d DvtVMUNonOverlappingRangeArray) _mergeAllBitsOfRangeExcludingRangesMergeRanges(range_ unsafe.Pointer, ranges objectivec.IObject, ranges2 bool) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_mergeAllBitsOfRange:excludingRanges:mergeRanges:"), range_, ranges, ranges2)
}

// MergeAllBitsOfRangeExcludingRangesMergeRanges is an exported wrapper for the private method _mergeAllBitsOfRangeExcludingRangesMergeRanges.
func (d DvtVMUNonOverlappingRangeArray) MergeAllBitsOfRangeExcludingRangesMergeRanges(range_ unsafe.Pointer, ranges objectivec.IObject, ranges2 bool) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_mergeAllBitsOfRange:excludingRanges:mergeRanges:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_mergeAllBitsOfRange:excludingRanges:mergeRanges:"}
		return err
	}
	d._mergeAllBitsOfRangeExcludingRangesMergeRanges(range_, ranges, ranges2)
	return nil
}

// CanMergeAllBitsOfRangeExcludingRangesMergeRanges reports whether the receiver responds to the private selector _mergeAllBitsOfRange:excludingRanges:mergeRanges:.
func (d DvtVMUNonOverlappingRangeArray) CanMergeAllBitsOfRangeExcludingRangesMergeRanges() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_mergeAllBitsOfRange:excludingRanges:mergeRanges:"))
}
func (d DvtVMUNonOverlappingRangeArray) SubtractMergeRanges(subtract objectivec.IObject, ranges bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("subtract:mergeRanges:"), subtract, ranges)
	return objectivec.Object{ID: rv}
}
