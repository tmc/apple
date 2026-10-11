// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUHeapAndVMAggregator] class.
var (
	_DvtVMUHeapAndVMAggregatorClass     DvtVMUHeapAndVMAggregatorClass
	_DvtVMUHeapAndVMAggregatorClassOnce sync.Once
)

func getDvtVMUHeapAndVMAggregatorClass() DvtVMUHeapAndVMAggregatorClass {
	_DvtVMUHeapAndVMAggregatorClassOnce.Do(func() {
		_DvtVMUHeapAndVMAggregatorClass = DvtVMUHeapAndVMAggregatorClass{class: objc.GetClass("DVT_VMUHeapAndVMAggregator")}
	})
	return _DvtVMUHeapAndVMAggregatorClass
}

// GetDvtVMUHeapAndVMAggregatorClass returns the class object for DVT_VMUHeapAndVMAggregator.
func GetDvtVMUHeapAndVMAggregatorClass() DvtVMUHeapAndVMAggregatorClass {
	return getDvtVMUHeapAndVMAggregatorClass()
}

type DvtVMUHeapAndVMAggregatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUHeapAndVMAggregatorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUHeapAndVMAggregatorClass) Alloc() DvtVMUHeapAndVMAggregator {
	rv := objc.SendIfResponds[DvtVMUHeapAndVMAggregator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUHeapAndVMAggregator._classDisplayName]
//   - [DvtVMUHeapAndVMAggregator._countAllocationInRegion]
//   - [DvtVMUHeapAndVMAggregator.AnalyzeMemgraph]
//   - [DvtVMUHeapAndVMAggregator.EnumerateHeapAndVMSortedByWithBlock]
//   - [DvtVMUHeapAndVMAggregator.EnumerateBinaryCountDataSortedByWithBlock]
//   - [DvtVMUHeapAndVMAggregator.InitWithGraphOptions]
//   - [DvtVMUHeapAndVMAggregator.AllZonesAggregate]
//   - [DvtVMUHeapAndVMAggregator.HeapZoneAggregates]
type DvtVMUHeapAndVMAggregator struct {
	objectivec.Object
}

// DvtVMUHeapAndVMAggregatorFromID constructs a [DvtVMUHeapAndVMAggregator] from an objc.ID.
func DvtVMUHeapAndVMAggregatorFromID(id objc.ID) DvtVMUHeapAndVMAggregator {
	return DvtVMUHeapAndVMAggregator{objectivec.Object{ID: id}}
}

// DVT_VMUHeapAndVMAggregatorFromID is an alias for [DvtVMUHeapAndVMAggregatorFromID] for cross-framework compatibility.
func DVT_VMUHeapAndVMAggregatorFromID(id objc.ID) DvtVMUHeapAndVMAggregator {
	return DvtVMUHeapAndVMAggregatorFromID(id)
}

// Ensure DvtVMUHeapAndVMAggregator implements IDvtVMUHeapAndVMAggregator.
var _ IDvtVMUHeapAndVMAggregator = DvtVMUHeapAndVMAggregator{}

// An interface definition for the [DvtVMUHeapAndVMAggregator] class.
//
// # Methods
//
//   - [IDvtVMUHeapAndVMAggregator._classDisplayName]
//   - [IDvtVMUHeapAndVMAggregator._countAllocationInRegion]
//   - [IDvtVMUHeapAndVMAggregator.AnalyzeMemgraph]
//   - [IDvtVMUHeapAndVMAggregator.EnumerateHeapAndVMSortedByWithBlock]
//   - [IDvtVMUHeapAndVMAggregator.EnumerateBinaryCountDataSortedByWithBlock]
//   - [IDvtVMUHeapAndVMAggregator.InitWithGraphOptions]
//   - [IDvtVMUHeapAndVMAggregator.AllZonesAggregate]
//   - [IDvtVMUHeapAndVMAggregator.HeapZoneAggregates]
type IDvtVMUHeapAndVMAggregator interface {
	objectivec.IObject

	// Topic: Methods

	_classDisplayName(name objectivec.IObject) objectivec.IObject
	_countAllocationInRegion(allocation unsafe.Pointer, region objectivec.IObject)
	AnalyzeMemgraph()
	EnumerateHeapAndVMSortedByWithBlock(by uint32, block unsafe.Pointer)
	EnumerateBinaryCountDataSortedByWithBlock(by uint32, block unsafe.Pointer)
	InitWithGraphOptions(graph objectivec.IObject, options objectivec.IObject) DvtVMUHeapAndVMAggregator
	AllZonesAggregate() IDvtVMUMallocZoneAggregate
	HeapZoneAggregates() foundation.INSArray
}

// Init initializes the instance.
func (d DvtVMUHeapAndVMAggregator) Init() DvtVMUHeapAndVMAggregator {
	rv := objc.SendIfResponds[DvtVMUHeapAndVMAggregator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUHeapAndVMAggregator) Autorelease() DvtVMUHeapAndVMAggregator {
	rv := objc.SendIfResponds[DvtVMUHeapAndVMAggregator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUHeapAndVMAggregator creates a new DvtVMUHeapAndVMAggregator instance.
func NewDvtVMUHeapAndVMAggregator() DvtVMUHeapAndVMAggregator {
	class := getDvtVMUHeapAndVMAggregatorClass()
	rv := objc.SendIfResponds[DvtVMUHeapAndVMAggregator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUHeapAndVMAggregatorWithGraphOptions(graph objectivec.IObject, options objectivec.IObject) DvtVMUHeapAndVMAggregator {
	instance := getDvtVMUHeapAndVMAggregatorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:options:"), graph, options)
	return DvtVMUHeapAndVMAggregatorFromID(rv)
}

func (d DvtVMUHeapAndVMAggregator) _classDisplayName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_classDisplayName:"), name)
	return objectivec.Object{ID: rv}
}

// ClassDisplayName is an exported wrapper for the private method _classDisplayName.
func (d DvtVMUHeapAndVMAggregator) ClassDisplayName(name objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_classDisplayName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_classDisplayName:"}
		return nil, err
	}
	return d._classDisplayName(name), nil
}

// CanClassDisplayName reports whether the receiver responds to the private selector _classDisplayName:.
func (d DvtVMUHeapAndVMAggregator) CanClassDisplayName() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_classDisplayName:"))
}
func (d DvtVMUHeapAndVMAggregator) _countAllocationInRegion(allocation unsafe.Pointer, region objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_countAllocation:inRegion:"), allocation, region)
}

// CountAllocationInRegion is an exported wrapper for the private method _countAllocationInRegion.
func (d DvtVMUHeapAndVMAggregator) CountAllocationInRegion(allocation unsafe.Pointer, region objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_countAllocation:inRegion:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_countAllocation:inRegion:"}
		return err
	}
	d._countAllocationInRegion(allocation, region)
	return nil
}

// CanCountAllocationInRegion reports whether the receiver responds to the private selector _countAllocation:inRegion:.
func (d DvtVMUHeapAndVMAggregator) CanCountAllocationInRegion() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_countAllocation:inRegion:"))
}
func (d DvtVMUHeapAndVMAggregator) AnalyzeMemgraph() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("analyzeMemgraph"))
}
func (d DvtVMUHeapAndVMAggregator) EnumerateHeapAndVMSortedByWithBlock(by uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateHeapAndVMSortedBy:withBlock:"), by, block)
}
func (d DvtVMUHeapAndVMAggregator) EnumerateBinaryCountDataSortedByWithBlock(by uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateBinaryCountDataSortedBy:withBlock:"), by, block)
}
func (d DvtVMUHeapAndVMAggregator) InitWithGraphOptions(graph objectivec.IObject, options objectivec.IObject) DvtVMUHeapAndVMAggregator {
	rv := objc.SendIfResponds[DvtVMUHeapAndVMAggregator](d.ID, objc.Sel("initWithGraph:options:"), graph, options)
	return rv
}

func (d DvtVMUHeapAndVMAggregator) AllZonesAggregate() IDvtVMUMallocZoneAggregate {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allZonesAggregate"))
	return DvtVMUMallocZoneAggregateFromID(objc.ID(rv))
}
func (d DvtVMUHeapAndVMAggregator) HeapZoneAggregates() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("heapZoneAggregates"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
