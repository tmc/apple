// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUTaskThreadStates] class.
var (
	_DvtVMUTaskThreadStatesClass     DvtVMUTaskThreadStatesClass
	_DvtVMUTaskThreadStatesClassOnce sync.Once
)

func getDvtVMUTaskThreadStatesClass() DvtVMUTaskThreadStatesClass {
	_DvtVMUTaskThreadStatesClassOnce.Do(func() {
		_DvtVMUTaskThreadStatesClass = DvtVMUTaskThreadStatesClass{class: objc.GetClass("DVT_VMUTaskThreadStates")}
	})
	return _DvtVMUTaskThreadStatesClass
}

// GetDvtVMUTaskThreadStatesClass returns the class object for DVT_VMUTaskThreadStates.
func GetDvtVMUTaskThreadStatesClass() DvtVMUTaskThreadStatesClass {
	return getDvtVMUTaskThreadStatesClass()
}

type DvtVMUTaskThreadStatesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUTaskThreadStatesClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUTaskThreadStatesClass) Alloc() DvtVMUTaskThreadStates {
	rv := objc.SendIfResponds[DvtVMUTaskThreadStates](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUTaskThreadStates.Dealloc]
//   - [DvtVMUTaskThreadStates.ThreadStateForThreadNum]
//   - [DvtVMUTaskThreadStates.StackPointerForThreadNum]
//   - [DvtVMUTaskThreadStates.InitWithPidTask]
//   - [DvtVMUTaskThreadStates.InitWithVMUTask]
//   - [DvtVMUTaskThreadStates.ThreadCount]
//   - [DvtVMUTaskThreadStates.ThreadStateSize]
type DvtVMUTaskThreadStates struct {
	objectivec.Object
}

// DvtVMUTaskThreadStatesFromID constructs a [DvtVMUTaskThreadStates] from an objc.ID.
func DvtVMUTaskThreadStatesFromID(id objc.ID) DvtVMUTaskThreadStates {
	return DvtVMUTaskThreadStates{objectivec.Object{ID: id}}
}

// DVT_VMUTaskThreadStatesFromID is an alias for [DvtVMUTaskThreadStatesFromID] for cross-framework compatibility.
func DVT_VMUTaskThreadStatesFromID(id objc.ID) DvtVMUTaskThreadStates {
	return DvtVMUTaskThreadStatesFromID(id)
}

// Ensure DvtVMUTaskThreadStates implements IDvtVMUTaskThreadStates.
var _ IDvtVMUTaskThreadStates = DvtVMUTaskThreadStates{}

// An interface definition for the [DvtVMUTaskThreadStates] class.
//
// # Methods
//
//   - [IDvtVMUTaskThreadStates.Dealloc]
//   - [IDvtVMUTaskThreadStates.ThreadStateForThreadNum]
//   - [IDvtVMUTaskThreadStates.StackPointerForThreadNum]
//   - [IDvtVMUTaskThreadStates.InitWithPidTask]
//   - [IDvtVMUTaskThreadStates.InitWithVMUTask]
//   - [IDvtVMUTaskThreadStates.ThreadCount]
//   - [IDvtVMUTaskThreadStates.ThreadStateSize]
type IDvtVMUTaskThreadStates interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	ThreadStateForThreadNum(num uint32) unsafe.Pointer
	StackPointerForThreadNum(num uint32) uint64
	InitWithPidTask(pid int, task uint32) DvtVMUTaskThreadStates
	InitWithVMUTask(vmutask objectivec.IObject) DvtVMUTaskThreadStates
	ThreadCount() uint32
	ThreadStateSize() uint32
}

// Init initializes the instance.
func (d DvtVMUTaskThreadStates) Init() DvtVMUTaskThreadStates {
	rv := objc.SendIfResponds[DvtVMUTaskThreadStates](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUTaskThreadStates) Autorelease() DvtVMUTaskThreadStates {
	rv := objc.SendIfResponds[DvtVMUTaskThreadStates](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUTaskThreadStates creates a new DvtVMUTaskThreadStates instance.
func NewDvtVMUTaskThreadStates() DvtVMUTaskThreadStates {
	class := getDvtVMUTaskThreadStatesClass()
	rv := objc.SendIfResponds[DvtVMUTaskThreadStates](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUTaskThreadStatesWithPidTask(pid int, task uint32) DvtVMUTaskThreadStates {
	instance := getDvtVMUTaskThreadStatesClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPid:task:"), pid, task)
	return DvtVMUTaskThreadStatesFromID(rv)
}

func NewDVT_VMUTaskThreadStatesWithVMUTask(vmutask objectivec.IObject) DvtVMUTaskThreadStates {
	instance := getDvtVMUTaskThreadStatesClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:"), vmutask)
	return DvtVMUTaskThreadStatesFromID(rv)
}

func (d DvtVMUTaskThreadStates) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUTaskThreadStates) ThreadStateForThreadNum(num uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("threadStateForThreadNum:"), num)
	return rv
}
func (d DvtVMUTaskThreadStates) StackPointerForThreadNum(num uint32) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("stackPointerForThreadNum:"), num)
	return rv
}
func (d DvtVMUTaskThreadStates) InitWithPidTask(pid int, task uint32) DvtVMUTaskThreadStates {
	rv := objc.SendIfResponds[DvtVMUTaskThreadStates](d.ID, objc.Sel("initWithPid:task:"), pid, task)
	return rv
}
func (d DvtVMUTaskThreadStates) InitWithVMUTask(vmutask objectivec.IObject) DvtVMUTaskThreadStates {
	rv := objc.SendIfResponds[DvtVMUTaskThreadStates](d.ID, objc.Sel("initWithVMUTask:"), vmutask)
	return rv
}

func (d DvtVMUTaskThreadStates) ThreadCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("threadCount"))
	return rv
}
func (d DvtVMUTaskThreadStates) ThreadStateSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("threadStateSize"))
	return rv
}
