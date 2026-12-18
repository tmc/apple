// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLResidencySet] class.
var (
	_CaptureMTLResidencySetClass     CaptureMTLResidencySetClass
	_CaptureMTLResidencySetClassOnce sync.Once
)

func getCaptureMTLResidencySetClass() CaptureMTLResidencySetClass {
	_CaptureMTLResidencySetClassOnce.Do(func() {
		_CaptureMTLResidencySetClass = CaptureMTLResidencySetClass{class: objc.GetClass("CaptureMTLResidencySet")}
	})
	return _CaptureMTLResidencySetClass
}

// GetCaptureMTLResidencySetClass returns the class object for CaptureMTLResidencySet.
func GetCaptureMTLResidencySetClass() CaptureMTLResidencySetClass {
	return getCaptureMTLResidencySetClass()
}

type CaptureMTLResidencySetClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLResidencySetClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLResidencySetClass) Alloc() CaptureMTLResidencySet {
	rv := objc.SendIfResponds[CaptureMTLResidencySet](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLResidencySet.AddAllocation]
//   - [CaptureMTLResidencySet.AddAllocationsCount]
//   - [CaptureMTLResidencySet.AllAllocations]
//   - [CaptureMTLResidencySet.AllCommittedAllocations]
//   - [CaptureMTLResidencySet.AllocatedSize]
//   - [CaptureMTLResidencySet.AllocationCount]
//   - [CaptureMTLResidencySet.GetBaseObject]
//   - [CaptureMTLResidencySet.Commit]
//   - [CaptureMTLResidencySet.ContainsAllocation]
//   - [CaptureMTLResidencySet.CurrentGeneration]
//   - [CaptureMTLResidencySet.SetCurrentGeneration]
//   - [CaptureMTLResidencySet.Device]
//   - [CaptureMTLResidencySet.EndResidency]
//   - [CaptureMTLResidencySet.ExpiredGeneration]
//   - [CaptureMTLResidencySet.SetExpiredGeneration]
//   - [CaptureMTLResidencySet.GenerationForAllocation]
//   - [CaptureMTLResidencySet.Label]
//   - [CaptureMTLResidencySet.OriginalObject]
//   - [CaptureMTLResidencySet.RemoveAllAllocations]
//   - [CaptureMTLResidencySet.RemoveAllocation]
//   - [CaptureMTLResidencySet.RemoveAllocationsCount]
//   - [CaptureMTLResidencySet.RequestResidency]
//   - [CaptureMTLResidencySet.StreamReference]
//   - [CaptureMTLResidencySet.Touch]
//   - [CaptureMTLResidencySet.TraceContext]
//   - [CaptureMTLResidencySet.TraceStream]
//   - [CaptureMTLResidencySet.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLResidencySet.DebugDescription]
//   - [CaptureMTLResidencySet.Description]
//   - [CaptureMTLResidencySet.Hash]
//   - [CaptureMTLResidencySet.Superclass]
type CaptureMTLResidencySet struct {
	objectivec.Object
}

// CaptureMTLResidencySetFromID constructs a [CaptureMTLResidencySet] from an objc.ID.
func CaptureMTLResidencySetFromID(id objc.ID) CaptureMTLResidencySet {
	return CaptureMTLResidencySet{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLResidencySet implements ICaptureMTLResidencySet.
var _ ICaptureMTLResidencySet = CaptureMTLResidencySet{}

// An interface definition for the [CaptureMTLResidencySet] class.
//
// # Methods
//
//   - [ICaptureMTLResidencySet.AddAllocation]
//   - [ICaptureMTLResidencySet.AddAllocationsCount]
//   - [ICaptureMTLResidencySet.AllAllocations]
//   - [ICaptureMTLResidencySet.AllCommittedAllocations]
//   - [ICaptureMTLResidencySet.AllocatedSize]
//   - [ICaptureMTLResidencySet.AllocationCount]
//   - [ICaptureMTLResidencySet.GetBaseObject]
//   - [ICaptureMTLResidencySet.Commit]
//   - [ICaptureMTLResidencySet.ContainsAllocation]
//   - [ICaptureMTLResidencySet.CurrentGeneration]
//   - [ICaptureMTLResidencySet.SetCurrentGeneration]
//   - [ICaptureMTLResidencySet.Device]
//   - [ICaptureMTLResidencySet.EndResidency]
//   - [ICaptureMTLResidencySet.ExpiredGeneration]
//   - [ICaptureMTLResidencySet.SetExpiredGeneration]
//   - [ICaptureMTLResidencySet.GenerationForAllocation]
//   - [ICaptureMTLResidencySet.Label]
//   - [ICaptureMTLResidencySet.OriginalObject]
//   - [ICaptureMTLResidencySet.RemoveAllAllocations]
//   - [ICaptureMTLResidencySet.RemoveAllocation]
//   - [ICaptureMTLResidencySet.RemoveAllocationsCount]
//   - [ICaptureMTLResidencySet.RequestResidency]
//   - [ICaptureMTLResidencySet.StreamReference]
//   - [ICaptureMTLResidencySet.Touch]
//   - [ICaptureMTLResidencySet.TraceContext]
//   - [ICaptureMTLResidencySet.TraceStream]
//   - [ICaptureMTLResidencySet.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLResidencySet.DebugDescription]
//   - [ICaptureMTLResidencySet.Description]
//   - [ICaptureMTLResidencySet.Hash]
//   - [ICaptureMTLResidencySet.Superclass]
type ICaptureMTLResidencySet interface {
	objectivec.IObject

	// Topic: Methods

	AddAllocation(allocation objectivec.IObject)
	AddAllocationsCount(allocations []objectivec.IObject, count uint64)
	AllAllocations() foundation.INSArray
	AllCommittedAllocations() foundation.INSArray
	AllocatedSize() uint64
	AllocationCount() uint64
	GetBaseObject() unsafe.Pointer
	Commit()
	ContainsAllocation(allocation objectivec.IObject) bool
	CurrentGeneration() uint64
	SetCurrentGeneration(value uint64)
	Device() unsafe.Pointer
	EndResidency()
	ExpiredGeneration() uint64
	SetExpiredGeneration(value uint64)
	GenerationForAllocation(allocation objectivec.IObject) uint64
	Label() string
	OriginalObject() objectivec.IObject
	RemoveAllAllocations()
	RemoveAllocation(allocation objectivec.IObject)
	RemoveAllocationsCount(allocations []objectivec.IObject, count uint64)
	RequestResidency()
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLResidencySet
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLResidencySet) Init() CaptureMTLResidencySet {
	rv := objc.SendIfResponds[CaptureMTLResidencySet](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLResidencySet) Autorelease() CaptureMTLResidencySet {
	rv := objc.SendIfResponds[CaptureMTLResidencySet](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLResidencySet creates a new CaptureMTLResidencySet instance.
func NewCaptureMTLResidencySet() CaptureMTLResidencySet {
	class := getCaptureMTLResidencySetClass()
	rv := objc.SendIfResponds[CaptureMTLResidencySet](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLResidencySetWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLResidencySet {
	instance := getCaptureMTLResidencySetClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLResidencySet{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLResidencySetFromID(rv)
}

func (c CaptureMTLResidencySet) AddAllocation(allocation objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addAllocation:"), allocation)
}
func (c CaptureMTLResidencySet) AddAllocationsCount(allocations []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addAllocations:count:"), objc.CArray(allocations), count)
}
func (c CaptureMTLResidencySet) Commit() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("commit"))
}
func (c CaptureMTLResidencySet) ContainsAllocation(allocation objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("containsAllocation:"), allocation)
	return rv
}
func (c CaptureMTLResidencySet) EndResidency() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("endResidency"))
}
func (c CaptureMTLResidencySet) GenerationForAllocation(allocation objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("generationForAllocation:"), allocation)
	return rv
}
func (c CaptureMTLResidencySet) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLResidencySet) RemoveAllAllocations() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("removeAllAllocations"))
}
func (c CaptureMTLResidencySet) RemoveAllocation(allocation objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("removeAllocation:"), allocation)
}
func (c CaptureMTLResidencySet) RemoveAllocationsCount(allocations []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("removeAllocations:count:"), objc.CArray(allocations), count)
}
func (c CaptureMTLResidencySet) RequestResidency() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("requestResidency"))
}
func (c CaptureMTLResidencySet) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLResidencySet) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLResidencySet {
	rv := objc.SendIfResponds[CaptureMTLResidencySet](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLResidencySet) AllAllocations() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("allAllocations"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLResidencySet) AllCommittedAllocations() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("allCommittedAllocations"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLResidencySet) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocatedSize"))
	return rv
}
func (c CaptureMTLResidencySet) AllocationCount() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocationCount"))
	return rv
}
func (c CaptureMTLResidencySet) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLResidencySet) CurrentGeneration() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("currentGeneration"))
	return rv
}
func (c CaptureMTLResidencySet) SetCurrentGeneration(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setCurrentGeneration:"), value)
}
func (c CaptureMTLResidencySet) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLResidencySet) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLResidencySet) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLResidencySet) ExpiredGeneration() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("expiredGeneration"))
	return rv
}
func (c CaptureMTLResidencySet) SetExpiredGeneration(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setExpiredGeneration:"), value)
}
func (c CaptureMTLResidencySet) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLResidencySet) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLResidencySet) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLResidencySet) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLResidencySet) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLResidencySet) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
