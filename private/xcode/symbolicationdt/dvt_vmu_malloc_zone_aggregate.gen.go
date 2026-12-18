// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUMallocZoneAggregate] class.
var (
	_DvtVMUMallocZoneAggregateClass     DvtVMUMallocZoneAggregateClass
	_DvtVMUMallocZoneAggregateClassOnce sync.Once
)

func getDvtVMUMallocZoneAggregateClass() DvtVMUMallocZoneAggregateClass {
	_DvtVMUMallocZoneAggregateClassOnce.Do(func() {
		_DvtVMUMallocZoneAggregateClass = DvtVMUMallocZoneAggregateClass{class: objc.GetClass("DVT_VMUMallocZoneAggregate")}
	})
	return _DvtVMUMallocZoneAggregateClass
}

// GetDvtVMUMallocZoneAggregateClass returns the class object for DVT_VMUMallocZoneAggregate.
func GetDvtVMUMallocZoneAggregateClass() DvtVMUMallocZoneAggregateClass {
	return getDvtVMUMallocZoneAggregateClass()
}

type DvtVMUMallocZoneAggregateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUMallocZoneAggregateClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUMallocZoneAggregateClass) Alloc() DvtVMUMallocZoneAggregate {
	rv := objc.SendIfResponds[DvtVMUMallocZoneAggregate](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUMallocZoneAggregate._classDisplayName]
//   - [DvtVMUMallocZoneAggregate.AllocatedSize]
//   - [DvtVMUMallocZoneAggregate.BlockCount]
//   - [DvtVMUMallocZoneAggregate.ClassInfosSortedByName]
//   - [DvtVMUMallocZoneAggregate.ClassInfosSortedBySizeOrCount]
//   - [DvtVMUMallocZoneAggregate.ClassInfosSortedByTotalInternalFragmentation]
//   - [DvtVMUMallocZoneAggregate.EnumerateAllocationSizesWithBlock]
//   - [DvtVMUMallocZoneAggregate.EnumerateBinaryCountDataSortedByWithBlock]
//   - [DvtVMUMallocZoneAggregate.EnumerateHeapAndVMSortedByWithBlock]
//   - [DvtVMUMallocZoneAggregate.IncrementAllocationCountForClassInfoSize]
//   - [DvtVMUMallocZoneAggregate.IncrementVirtualSize]
//   - [DvtVMUMallocZoneAggregate.ModifySizeCountForClassInfo]
//   - [DvtVMUMallocZoneAggregate.VirtualSize]
//   - [DvtVMUMallocZoneAggregate.InitWithZoneNameOptions]
type DvtVMUMallocZoneAggregate struct {
	objectivec.Object
}

// DvtVMUMallocZoneAggregateFromID constructs a [DvtVMUMallocZoneAggregate] from an objc.ID.
func DvtVMUMallocZoneAggregateFromID(id objc.ID) DvtVMUMallocZoneAggregate {
	return DvtVMUMallocZoneAggregate{objectivec.Object{ID: id}}
}

// DVT_VMUMallocZoneAggregateFromID is an alias for [DvtVMUMallocZoneAggregateFromID] for cross-framework compatibility.
func DVT_VMUMallocZoneAggregateFromID(id objc.ID) DvtVMUMallocZoneAggregate {
	return DvtVMUMallocZoneAggregateFromID(id)
}

// Ensure DvtVMUMallocZoneAggregate implements IDvtVMUMallocZoneAggregate.
var _ IDvtVMUMallocZoneAggregate = DvtVMUMallocZoneAggregate{}

// An interface definition for the [DvtVMUMallocZoneAggregate] class.
//
// # Methods
//
//   - [IDvtVMUMallocZoneAggregate._classDisplayName]
//   - [IDvtVMUMallocZoneAggregate.AllocatedSize]
//   - [IDvtVMUMallocZoneAggregate.BlockCount]
//   - [IDvtVMUMallocZoneAggregate.ClassInfosSortedByName]
//   - [IDvtVMUMallocZoneAggregate.ClassInfosSortedBySizeOrCount]
//   - [IDvtVMUMallocZoneAggregate.ClassInfosSortedByTotalInternalFragmentation]
//   - [IDvtVMUMallocZoneAggregate.EnumerateAllocationSizesWithBlock]
//   - [IDvtVMUMallocZoneAggregate.EnumerateBinaryCountDataSortedByWithBlock]
//   - [IDvtVMUMallocZoneAggregate.EnumerateHeapAndVMSortedByWithBlock]
//   - [IDvtVMUMallocZoneAggregate.IncrementAllocationCountForClassInfoSize]
//   - [IDvtVMUMallocZoneAggregate.IncrementVirtualSize]
//   - [IDvtVMUMallocZoneAggregate.ModifySizeCountForClassInfo]
//   - [IDvtVMUMallocZoneAggregate.VirtualSize]
//   - [IDvtVMUMallocZoneAggregate.InitWithZoneNameOptions]
type IDvtVMUMallocZoneAggregate interface {
	objectivec.IObject

	// Topic: Methods

	_classDisplayName(name objectivec.IObject) objectivec.IObject
	AllocatedSize() uint64
	BlockCount() uint32
	ClassInfosSortedByName() objectivec.IObject
	ClassInfosSortedBySizeOrCount(count uint32) objectivec.IObject
	ClassInfosSortedByTotalInternalFragmentation() objectivec.IObject
	EnumerateAllocationSizesWithBlock(block VoidHandler)
	EnumerateBinaryCountDataSortedByWithBlock(by uint32, block VoidHandler)
	EnumerateHeapAndVMSortedByWithBlock(by uint32, block VoidHandler)
	IncrementAllocationCountForClassInfoSize(info objectivec.IObject, size uint64)
	IncrementVirtualSize(size int64)
	ModifySizeCountForClassInfo(size int64, count int64, info objectivec.IObject)
	VirtualSize() uint64
	InitWithZoneNameOptions(name objectivec.IObject, options objectivec.IObject) DvtVMUMallocZoneAggregate
}

// Init initializes the instance.
func (d DvtVMUMallocZoneAggregate) Init() DvtVMUMallocZoneAggregate {
	rv := objc.SendIfResponds[DvtVMUMallocZoneAggregate](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUMallocZoneAggregate) Autorelease() DvtVMUMallocZoneAggregate {
	rv := objc.SendIfResponds[DvtVMUMallocZoneAggregate](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUMallocZoneAggregate creates a new DvtVMUMallocZoneAggregate instance.
func NewDvtVMUMallocZoneAggregate() DvtVMUMallocZoneAggregate {
	class := getDvtVMUMallocZoneAggregateClass()
	rv := objc.SendIfResponds[DvtVMUMallocZoneAggregate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUMallocZoneAggregateWithZoneNameOptions(name objectivec.IObject, options objectivec.IObject) DvtVMUMallocZoneAggregate {
	instance := getDvtVMUMallocZoneAggregateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithZoneName:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUMallocZoneAggregate{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithZoneName:options:"), name, options)
	return DvtVMUMallocZoneAggregateFromID(rv)
}

func (d DvtVMUMallocZoneAggregate) _classDisplayName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_classDisplayName:"), name)
	return objectivec.Object{ID: rv}
}

// ClassDisplayName is an exported wrapper for the private method _classDisplayName.
func (d DvtVMUMallocZoneAggregate) ClassDisplayName(name objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_classDisplayName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_classDisplayName:"}
		return nil, err
	}
	return d._classDisplayName(name), nil
}

// CanClassDisplayName reports whether the receiver responds to the private selector _classDisplayName:.
func (d DvtVMUMallocZoneAggregate) CanClassDisplayName() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_classDisplayName:"))
}
func (d DvtVMUMallocZoneAggregate) ClassInfosSortedByName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfosSortedByName"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUMallocZoneAggregate) ClassInfosSortedBySizeOrCount(count uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfosSortedBySizeOrCount:"), count)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUMallocZoneAggregate) ClassInfosSortedByTotalInternalFragmentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfosSortedByTotalInternalFragmentation"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUMallocZoneAggregate) EnumerateAllocationSizesWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateAllocationSizesWithBlock:"), _block0)
}
func (d DvtVMUMallocZoneAggregate) EnumerateBinaryCountDataSortedByWithBlock(by uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateBinaryCountDataSortedBy:withBlock:"), by, _block1)
}
func (d DvtVMUMallocZoneAggregate) EnumerateHeapAndVMSortedByWithBlock(by uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateHeapAndVMSortedBy:withBlock:"), by, _block1)
}
func (d DvtVMUMallocZoneAggregate) IncrementAllocationCountForClassInfoSize(info objectivec.IObject, size uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("incrementAllocationCountForClassInfo:size:"), info, size)
}
func (d DvtVMUMallocZoneAggregate) IncrementVirtualSize(size int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("incrementVirtualSize:"), size)
}
func (d DvtVMUMallocZoneAggregate) ModifySizeCountForClassInfo(size int64, count int64, info objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("modifySize:count:forClassInfo:"), size, count, info)
}
func (d DvtVMUMallocZoneAggregate) InitWithZoneNameOptions(name objectivec.IObject, options objectivec.IObject) DvtVMUMallocZoneAggregate {
	rv := objc.SendIfResponds[DvtVMUMallocZoneAggregate](d.ID, objc.Sel("initWithZoneName:options:"), name, options)
	return rv
}

func (d DvtVMUMallocZoneAggregate) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("allocatedSize"))
	return rv
}
func (d DvtVMUMallocZoneAggregate) BlockCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("blockCount"))
	return rv
}
func (d DvtVMUMallocZoneAggregate) VirtualSize() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("virtualSize"))
	return rv
}

// EnumerateAllocationSizesWithBlockSync is a synchronous wrapper around [DvtVMUMallocZoneAggregate.EnumerateAllocationSizesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUMallocZoneAggregate) EnumerateAllocationSizesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateAllocationSizesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateBinaryCountDataSortedByWithBlockSync is a synchronous wrapper around [DvtVMUMallocZoneAggregate.EnumerateBinaryCountDataSortedByWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUMallocZoneAggregate) EnumerateBinaryCountDataSortedByWithBlockSync(ctx context.Context, by uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateBinaryCountDataSortedByWithBlock(by, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateHeapAndVMSortedByWithBlockSync is a synchronous wrapper around [DvtVMUMallocZoneAggregate.EnumerateHeapAndVMSortedByWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUMallocZoneAggregate) EnumerateHeapAndVMSortedByWithBlockSync(ctx context.Context, by uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateHeapAndVMSortedByWithBlock(by, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
