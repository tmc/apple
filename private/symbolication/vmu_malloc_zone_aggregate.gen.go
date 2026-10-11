// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUMallocZoneAggregate] class.
var (
	_VMUMallocZoneAggregateClass     VMUMallocZoneAggregateClass
	_VMUMallocZoneAggregateClassOnce sync.Once
)

func getVMUMallocZoneAggregateClass() VMUMallocZoneAggregateClass {
	_VMUMallocZoneAggregateClassOnce.Do(func() {
		_VMUMallocZoneAggregateClass = VMUMallocZoneAggregateClass{class: objc.GetClass("VMUMallocZoneAggregate")}
	})
	return _VMUMallocZoneAggregateClass
}

// GetVMUMallocZoneAggregateClass returns the class object for VMUMallocZoneAggregate.
func GetVMUMallocZoneAggregateClass() VMUMallocZoneAggregateClass {
	return getVMUMallocZoneAggregateClass()
}

type VMUMallocZoneAggregateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUMallocZoneAggregateClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUMallocZoneAggregateClass) Alloc() VMUMallocZoneAggregate {
	rv := objc.SendIfResponds[VMUMallocZoneAggregate](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUMallocZoneAggregate.Dealloc]
//   - [VMUMallocZoneAggregate._classDisplayName]
//   - [VMUMallocZoneAggregate.ClassInfosSortedByName]
//   - [VMUMallocZoneAggregate.ClassInfosSortedBySizeOrCount]
//   - [VMUMallocZoneAggregate.ClassInfosSortedByTotalInternalFragmentation]
//   - [VMUMallocZoneAggregate.EnumerateAllocationSizesWithBlock]
//   - [VMUMallocZoneAggregate.EnumerateBinaryCountDataSortedByWithBlock]
//   - [VMUMallocZoneAggregate.EnumerateHeapAndVMSortedByWithBlock]
//   - [VMUMallocZoneAggregate.IncrementAllocationCountForClassInfoSize]
//   - [VMUMallocZoneAggregate.IncrementVirtualSize]
//   - [VMUMallocZoneAggregate.ModifySizeCountForClassInfo]
//   - [VMUMallocZoneAggregate.InitWithZoneNameOptions]
//   - [VMUMallocZoneAggregate.VirtualSize]
//   - [VMUMallocZoneAggregate.AllocatedSize]
//   - [VMUMallocZoneAggregate.BlockCount]
type VMUMallocZoneAggregate struct {
	objectivec.Object
}

// VMUMallocZoneAggregateFromID constructs a [VMUMallocZoneAggregate] from an objc.ID.
func VMUMallocZoneAggregateFromID(id objc.ID) VMUMallocZoneAggregate {
	return VMUMallocZoneAggregate{objectivec.Object{ID: id}}
}

// Ensure VMUMallocZoneAggregate implements IVMUMallocZoneAggregate.
var _ IVMUMallocZoneAggregate = VMUMallocZoneAggregate{}

// An interface definition for the [VMUMallocZoneAggregate] class.
//
// # Methods
//
//   - [IVMUMallocZoneAggregate.Dealloc]
//   - [IVMUMallocZoneAggregate._classDisplayName]
//   - [IVMUMallocZoneAggregate.ClassInfosSortedByName]
//   - [IVMUMallocZoneAggregate.ClassInfosSortedBySizeOrCount]
//   - [IVMUMallocZoneAggregate.ClassInfosSortedByTotalInternalFragmentation]
//   - [IVMUMallocZoneAggregate.EnumerateAllocationSizesWithBlock]
//   - [IVMUMallocZoneAggregate.EnumerateBinaryCountDataSortedByWithBlock]
//   - [IVMUMallocZoneAggregate.EnumerateHeapAndVMSortedByWithBlock]
//   - [IVMUMallocZoneAggregate.IncrementAllocationCountForClassInfoSize]
//   - [IVMUMallocZoneAggregate.IncrementVirtualSize]
//   - [IVMUMallocZoneAggregate.ModifySizeCountForClassInfo]
//   - [IVMUMallocZoneAggregate.InitWithZoneNameOptions]
//   - [IVMUMallocZoneAggregate.VirtualSize]
//   - [IVMUMallocZoneAggregate.AllocatedSize]
//   - [IVMUMallocZoneAggregate.BlockCount]
type IVMUMallocZoneAggregate interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	_classDisplayName(name objectivec.IObject) objectivec.IObject
	ClassInfosSortedByName() objectivec.IObject
	ClassInfosSortedBySizeOrCount(count uint32) objectivec.IObject
	ClassInfosSortedByTotalInternalFragmentation() objectivec.IObject
	EnumerateAllocationSizesWithBlock(block unsafe.Pointer)
	EnumerateBinaryCountDataSortedByWithBlock(by uint32, block unsafe.Pointer)
	EnumerateHeapAndVMSortedByWithBlock(by uint32, block unsafe.Pointer)
	IncrementAllocationCountForClassInfoSize(info objectivec.IObject, size uint64)
	IncrementVirtualSize(size int64)
	ModifySizeCountForClassInfo(size int64, count int64, info objectivec.IObject)
	InitWithZoneNameOptions(name objectivec.IObject, options objectivec.IObject) VMUMallocZoneAggregate
	VirtualSize() uint64
	AllocatedSize() uint64
	BlockCount() uint32
}

// Init initializes the instance.
func (v VMUMallocZoneAggregate) Init() VMUMallocZoneAggregate {
	rv := objc.SendIfResponds[VMUMallocZoneAggregate](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUMallocZoneAggregate) Autorelease() VMUMallocZoneAggregate {
	rv := objc.SendIfResponds[VMUMallocZoneAggregate](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUMallocZoneAggregate creates a new VMUMallocZoneAggregate instance.
func NewVMUMallocZoneAggregate() VMUMallocZoneAggregate {
	class := getVMUMallocZoneAggregateClass()
	rv := objc.SendIfResponds[VMUMallocZoneAggregate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUMallocZoneAggregateWithZoneNameOptions(name objectivec.IObject, options objectivec.IObject) VMUMallocZoneAggregate {
	instance := getVMUMallocZoneAggregateClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithZoneName:options:"), name, options)
	return VMUMallocZoneAggregateFromID(rv)
}

func (v VMUMallocZoneAggregate) Dealloc() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dealloc"))
}
func (v VMUMallocZoneAggregate) _classDisplayName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_classDisplayName:"), name)
	return objectivec.Object{ID: rv}
}

// ClassDisplayName is an exported wrapper for the private method _classDisplayName.
func (v VMUMallocZoneAggregate) ClassDisplayName(name objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_classDisplayName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_classDisplayName:"}
		return nil, err
	}
	return v._classDisplayName(name), nil
}

// CanClassDisplayName reports whether the receiver responds to the private selector _classDisplayName:.
func (v VMUMallocZoneAggregate) CanClassDisplayName() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_classDisplayName:"))
}
func (v VMUMallocZoneAggregate) ClassInfosSortedByName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfosSortedByName"))
	return objectivec.Object{ID: rv}
}
func (v VMUMallocZoneAggregate) ClassInfosSortedBySizeOrCount(count uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfosSortedBySizeOrCount:"), count)
	return objectivec.Object{ID: rv}
}
func (v VMUMallocZoneAggregate) ClassInfosSortedByTotalInternalFragmentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfosSortedByTotalInternalFragmentation"))
	return objectivec.Object{ID: rv}
}
func (v VMUMallocZoneAggregate) EnumerateAllocationSizesWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateAllocationSizesWithBlock:"), block)
}
func (v VMUMallocZoneAggregate) EnumerateBinaryCountDataSortedByWithBlock(by uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateBinaryCountDataSortedBy:withBlock:"), by, block)
}
func (v VMUMallocZoneAggregate) EnumerateHeapAndVMSortedByWithBlock(by uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateHeapAndVMSortedBy:withBlock:"), by, block)
}
func (v VMUMallocZoneAggregate) IncrementAllocationCountForClassInfoSize(info objectivec.IObject, size uint64) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("incrementAllocationCountForClassInfo:size:"), info, size)
}
func (v VMUMallocZoneAggregate) IncrementVirtualSize(size int64) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("incrementVirtualSize:"), size)
}
func (v VMUMallocZoneAggregate) ModifySizeCountForClassInfo(size int64, count int64, info objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("modifySize:count:forClassInfo:"), size, count, info)
}
func (v VMUMallocZoneAggregate) InitWithZoneNameOptions(name objectivec.IObject, options objectivec.IObject) VMUMallocZoneAggregate {
	rv := objc.SendIfResponds[VMUMallocZoneAggregate](v.ID, objc.Sel("initWithZoneName:options:"), name, options)
	return rv
}

func (v VMUMallocZoneAggregate) VirtualSize() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("virtualSize"))
	return rv
}
func (v VMUMallocZoneAggregate) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("allocatedSize"))
	return rv
}
func (v VMUMallocZoneAggregate) BlockCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("blockCount"))
	return rv
}
