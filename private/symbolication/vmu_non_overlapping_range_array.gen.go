// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUNonOverlappingRangeArray] class.
var (
	_VMUNonOverlappingRangeArrayClass     VMUNonOverlappingRangeArrayClass
	_VMUNonOverlappingRangeArrayClassOnce sync.Once
)

func getVMUNonOverlappingRangeArrayClass() VMUNonOverlappingRangeArrayClass {
	_VMUNonOverlappingRangeArrayClassOnce.Do(func() {
		_VMUNonOverlappingRangeArrayClass = VMUNonOverlappingRangeArrayClass{class: objc.GetClass("VMUNonOverlappingRangeArray")}
	})
	return _VMUNonOverlappingRangeArrayClass
}

// GetVMUNonOverlappingRangeArrayClass returns the class object for VMUNonOverlappingRangeArray.
func GetVMUNonOverlappingRangeArrayClass() VMUNonOverlappingRangeArrayClass {
	return getVMUNonOverlappingRangeArrayClass()
}

type VMUNonOverlappingRangeArrayClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUNonOverlappingRangeArrayClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUNonOverlappingRangeArrayClass) Alloc() VMUNonOverlappingRangeArray {
	rv := objc.SendIfResponds[VMUNonOverlappingRangeArray](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUNonOverlappingRangeArray._mergeAllBitsOfRangeExcludingRangesMergeRanges]
//   - [VMUNonOverlappingRangeArray.SortAndMergeRanges]
//   - [VMUNonOverlappingRangeArray.MergeRanges]
//   - [VMUNonOverlappingRangeArray.MergeRangeExcludingRanges]
//   - [VMUNonOverlappingRangeArray.MergeRangesExcludingRanges]
//   - [VMUNonOverlappingRangeArray.MergeRange]
//   - [VMUNonOverlappingRangeArray.SubtractMergeRanges]
//   - [VMUNonOverlappingRangeArray.AddOrExtendRange]
type VMUNonOverlappingRangeArray struct {
	VMURangeArray
}

// VMUNonOverlappingRangeArrayFromID constructs a [VMUNonOverlappingRangeArray] from an objc.ID.
func VMUNonOverlappingRangeArrayFromID(id objc.ID) VMUNonOverlappingRangeArray {
	return VMUNonOverlappingRangeArray{VMURangeArray: VMURangeArrayFromID(id)}
}

// Ensure VMUNonOverlappingRangeArray implements IVMUNonOverlappingRangeArray.
var _ IVMUNonOverlappingRangeArray = VMUNonOverlappingRangeArray{}

// An interface definition for the [VMUNonOverlappingRangeArray] class.
//
// # Methods
//
//   - [IVMUNonOverlappingRangeArray._mergeAllBitsOfRangeExcludingRangesMergeRanges]
//   - [IVMUNonOverlappingRangeArray.SortAndMergeRanges]
//   - [IVMUNonOverlappingRangeArray.MergeRanges]
//   - [IVMUNonOverlappingRangeArray.MergeRangeExcludingRanges]
//   - [IVMUNonOverlappingRangeArray.MergeRangesExcludingRanges]
//   - [IVMUNonOverlappingRangeArray.MergeRange]
//   - [IVMUNonOverlappingRangeArray.SubtractMergeRanges]
//   - [IVMUNonOverlappingRangeArray.AddOrExtendRange]
type IVMUNonOverlappingRangeArray interface {
	IVMURangeArray

	// Topic: Methods

	_mergeAllBitsOfRangeExcludingRangesMergeRanges(range_ unsafe.Pointer, ranges objectivec.IObject, ranges2 bool)
	SortAndMergeRanges()
	MergeRanges(ranges objectivec.IObject)
	MergeRangeExcludingRanges(range_ unsafe.Pointer, ranges objectivec.IObject)
	MergeRangesExcludingRanges(ranges objectivec.IObject, ranges2 objectivec.IObject)
	MergeRange(range_ unsafe.Pointer)
	SubtractMergeRanges(subtract objectivec.IObject, ranges bool) objectivec.IObject
	AddOrExtendRange(range_ unsafe.Pointer)
}

// Init initializes the instance.
func (v VMUNonOverlappingRangeArray) Init() VMUNonOverlappingRangeArray {
	rv := objc.SendIfResponds[VMUNonOverlappingRangeArray](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUNonOverlappingRangeArray) Autorelease() VMUNonOverlappingRangeArray {
	rv := objc.SendIfResponds[VMUNonOverlappingRangeArray](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUNonOverlappingRangeArray creates a new VMUNonOverlappingRangeArray instance.
func NewVMUNonOverlappingRangeArray() VMUNonOverlappingRangeArray {
	class := getVMUNonOverlappingRangeArrayClass()
	rv := objc.SendIfResponds[VMUNonOverlappingRangeArray](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUNonOverlappingRangeArrayWithRangesCount(ranges []uintptr, count uint32) VMUNonOverlappingRangeArray {
	instance := getVMUNonOverlappingRangeArrayClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRanges:count:"), objc.CArray(ranges), count)
	return VMUNonOverlappingRangeArrayFromID(rv)
}

func (v VMUNonOverlappingRangeArray) _mergeAllBitsOfRangeExcludingRangesMergeRanges(range_ unsafe.Pointer, ranges objectivec.IObject, ranges2 bool) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_mergeAllBitsOfRange:excludingRanges:mergeRanges:"), range_, ranges, ranges2)
}

// MergeAllBitsOfRangeExcludingRangesMergeRanges is an exported wrapper for the private method _mergeAllBitsOfRangeExcludingRangesMergeRanges.
func (v VMUNonOverlappingRangeArray) MergeAllBitsOfRangeExcludingRangesMergeRanges(range_ unsafe.Pointer, ranges objectivec.IObject, ranges2 bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_mergeAllBitsOfRange:excludingRanges:mergeRanges:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_mergeAllBitsOfRange:excludingRanges:mergeRanges:"}
		return err
	}
	v._mergeAllBitsOfRangeExcludingRangesMergeRanges(range_, ranges, ranges2)
	return nil
}

// CanMergeAllBitsOfRangeExcludingRangesMergeRanges reports whether the receiver responds to the private selector _mergeAllBitsOfRange:excludingRanges:mergeRanges:.
func (v VMUNonOverlappingRangeArray) CanMergeAllBitsOfRangeExcludingRangesMergeRanges() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_mergeAllBitsOfRange:excludingRanges:mergeRanges:"))
}
func (v VMUNonOverlappingRangeArray) SortAndMergeRanges() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sortAndMergeRanges"))
}
func (v VMUNonOverlappingRangeArray) MergeRanges(ranges objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("mergeRanges:"), ranges)
}
func (v VMUNonOverlappingRangeArray) MergeRangeExcludingRanges(range_ unsafe.Pointer, ranges objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("mergeRange:excludingRanges:"), range_, ranges)
}
func (v VMUNonOverlappingRangeArray) MergeRangesExcludingRanges(ranges objectivec.IObject, ranges2 objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("mergeRanges:excludingRanges:"), ranges, ranges2)
}
func (v VMUNonOverlappingRangeArray) MergeRange(range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("mergeRange:"), range_)
}
func (v VMUNonOverlappingRangeArray) SubtractMergeRanges(subtract objectivec.IObject, ranges bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("subtract:mergeRanges:"), subtract, ranges)
	return objectivec.Object{ID: rv}
}
func (v VMUNonOverlappingRangeArray) AddOrExtendRange(range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addOrExtendRange:"), range_)
}
