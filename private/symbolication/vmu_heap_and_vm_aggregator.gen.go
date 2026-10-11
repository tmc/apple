// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUHeapAndVMAggregator] class.
var (
	_VMUHeapAndVMAggregatorClass     VMUHeapAndVMAggregatorClass
	_VMUHeapAndVMAggregatorClassOnce sync.Once
)

func getVMUHeapAndVMAggregatorClass() VMUHeapAndVMAggregatorClass {
	_VMUHeapAndVMAggregatorClassOnce.Do(func() {
		_VMUHeapAndVMAggregatorClass = VMUHeapAndVMAggregatorClass{class: objc.GetClass("VMUHeapAndVMAggregator")}
	})
	return _VMUHeapAndVMAggregatorClass
}

// GetVMUHeapAndVMAggregatorClass returns the class object for VMUHeapAndVMAggregator.
func GetVMUHeapAndVMAggregatorClass() VMUHeapAndVMAggregatorClass {
	return getVMUHeapAndVMAggregatorClass()
}

type VMUHeapAndVMAggregatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUHeapAndVMAggregatorClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUHeapAndVMAggregatorClass) Alloc() VMUHeapAndVMAggregator {
	rv := objc.SendIfResponds[VMUHeapAndVMAggregator](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUHeapAndVMAggregator.AnalyzeMemgraph]
//   - [VMUHeapAndVMAggregator._classDisplayName]
//   - [VMUHeapAndVMAggregator._countAllocationInRegion]
//   - [VMUHeapAndVMAggregator.EnumerateBinaryCountDataSortedByWithBlock]
//   - [VMUHeapAndVMAggregator.EnumerateHeapAndVMSortedByWithBlock]
//   - [VMUHeapAndVMAggregator.InitWithGraphOptions]
//   - [VMUHeapAndVMAggregator.AllZonesAggregate]
//   - [VMUHeapAndVMAggregator.HeapZoneAggregates]
type VMUHeapAndVMAggregator struct {
	objectivec.Object
}

// VMUHeapAndVMAggregatorFromID constructs a [VMUHeapAndVMAggregator] from an objc.ID.
func VMUHeapAndVMAggregatorFromID(id objc.ID) VMUHeapAndVMAggregator {
	return VMUHeapAndVMAggregator{objectivec.Object{ID: id}}
}

// Ensure VMUHeapAndVMAggregator implements IVMUHeapAndVMAggregator.
var _ IVMUHeapAndVMAggregator = VMUHeapAndVMAggregator{}

// An interface definition for the [VMUHeapAndVMAggregator] class.
//
// # Methods
//
//   - [IVMUHeapAndVMAggregator.AnalyzeMemgraph]
//   - [IVMUHeapAndVMAggregator._classDisplayName]
//   - [IVMUHeapAndVMAggregator._countAllocationInRegion]
//   - [IVMUHeapAndVMAggregator.EnumerateBinaryCountDataSortedByWithBlock]
//   - [IVMUHeapAndVMAggregator.EnumerateHeapAndVMSortedByWithBlock]
//   - [IVMUHeapAndVMAggregator.InitWithGraphOptions]
//   - [IVMUHeapAndVMAggregator.AllZonesAggregate]
//   - [IVMUHeapAndVMAggregator.HeapZoneAggregates]
type IVMUHeapAndVMAggregator interface {
	objectivec.IObject

	// Topic: Methods

	AnalyzeMemgraph()
	_classDisplayName(name objectivec.IObject) objectivec.IObject
	_countAllocationInRegion(allocation unsafe.Pointer, region objectivec.IObject)
	EnumerateBinaryCountDataSortedByWithBlock(by uint32, block unsafe.Pointer)
	EnumerateHeapAndVMSortedByWithBlock(by uint32, block unsafe.Pointer)
	InitWithGraphOptions(graph objectivec.IObject, options objectivec.IObject) VMUHeapAndVMAggregator
	AllZonesAggregate() IVMUMallocZoneAggregate
	HeapZoneAggregates() foundation.INSArray
}

// Init initializes the instance.
func (v VMUHeapAndVMAggregator) Init() VMUHeapAndVMAggregator {
	rv := objc.SendIfResponds[VMUHeapAndVMAggregator](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUHeapAndVMAggregator) Autorelease() VMUHeapAndVMAggregator {
	rv := objc.SendIfResponds[VMUHeapAndVMAggregator](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUHeapAndVMAggregator creates a new VMUHeapAndVMAggregator instance.
func NewVMUHeapAndVMAggregator() VMUHeapAndVMAggregator {
	class := getVMUHeapAndVMAggregatorClass()
	rv := objc.SendIfResponds[VMUHeapAndVMAggregator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUHeapAndVMAggregatorWithGraphOptions(graph objectivec.IObject, options objectivec.IObject) VMUHeapAndVMAggregator {
	instance := getVMUHeapAndVMAggregatorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:options:"), graph, options)
	return VMUHeapAndVMAggregatorFromID(rv)
}

func (v VMUHeapAndVMAggregator) AnalyzeMemgraph() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("analyzeMemgraph"))
}
func (v VMUHeapAndVMAggregator) _classDisplayName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_classDisplayName:"), name)
	return objectivec.Object{ID: rv}
}

// ClassDisplayName is an exported wrapper for the private method _classDisplayName.
func (v VMUHeapAndVMAggregator) ClassDisplayName(name objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_classDisplayName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_classDisplayName:"}
		return nil, err
	}
	return v._classDisplayName(name), nil
}

// CanClassDisplayName reports whether the receiver responds to the private selector _classDisplayName:.
func (v VMUHeapAndVMAggregator) CanClassDisplayName() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_classDisplayName:"))
}
func (v VMUHeapAndVMAggregator) _countAllocationInRegion(allocation unsafe.Pointer, region objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_countAllocation:inRegion:"), allocation, region)
}

// CountAllocationInRegion is an exported wrapper for the private method _countAllocationInRegion.
func (v VMUHeapAndVMAggregator) CountAllocationInRegion(allocation unsafe.Pointer, region objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_countAllocation:inRegion:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_countAllocation:inRegion:"}
		return err
	}
	v._countAllocationInRegion(allocation, region)
	return nil
}

// CanCountAllocationInRegion reports whether the receiver responds to the private selector _countAllocation:inRegion:.
func (v VMUHeapAndVMAggregator) CanCountAllocationInRegion() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_countAllocation:inRegion:"))
}
func (v VMUHeapAndVMAggregator) EnumerateBinaryCountDataSortedByWithBlock(by uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateBinaryCountDataSortedBy:withBlock:"), by, block)
}
func (v VMUHeapAndVMAggregator) EnumerateHeapAndVMSortedByWithBlock(by uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateHeapAndVMSortedBy:withBlock:"), by, block)
}
func (v VMUHeapAndVMAggregator) InitWithGraphOptions(graph objectivec.IObject, options objectivec.IObject) VMUHeapAndVMAggregator {
	rv := objc.SendIfResponds[VMUHeapAndVMAggregator](v.ID, objc.Sel("initWithGraph:options:"), graph, options)
	return rv
}

func (v VMUHeapAndVMAggregator) AllZonesAggregate() IVMUMallocZoneAggregate {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("allZonesAggregate"))
	return VMUMallocZoneAggregateFromID(objc.ID(rv))
}
func (v VMUHeapAndVMAggregator) HeapZoneAggregates() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("heapZoneAggregates"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
