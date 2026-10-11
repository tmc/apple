// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUTaskThreadStates] class.
var (
	_VMUTaskThreadStatesClass     VMUTaskThreadStatesClass
	_VMUTaskThreadStatesClassOnce sync.Once
)

func getVMUTaskThreadStatesClass() VMUTaskThreadStatesClass {
	_VMUTaskThreadStatesClassOnce.Do(func() {
		_VMUTaskThreadStatesClass = VMUTaskThreadStatesClass{class: objc.GetClass("VMUTaskThreadStates")}
	})
	return _VMUTaskThreadStatesClass
}

// GetVMUTaskThreadStatesClass returns the class object for VMUTaskThreadStates.
func GetVMUTaskThreadStatesClass() VMUTaskThreadStatesClass {
	return getVMUTaskThreadStatesClass()
}

type VMUTaskThreadStatesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUTaskThreadStatesClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUTaskThreadStatesClass) Alloc() VMUTaskThreadStates {
	rv := objc.SendIfResponds[VMUTaskThreadStates](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUTaskThreadStates.ThreadStateForThreadNum]
//   - [VMUTaskThreadStates.StackPointerForThreadNum]
//   - [VMUTaskThreadStates.Dealloc]
//   - [VMUTaskThreadStates.InitWithVMUTask]
//   - [VMUTaskThreadStates.InitWithPidTask]
//   - [VMUTaskThreadStates.ThreadCount]
//   - [VMUTaskThreadStates.ThreadStateSize]
type VMUTaskThreadStates struct {
	objectivec.Object
}

// VMUTaskThreadStatesFromID constructs a [VMUTaskThreadStates] from an objc.ID.
func VMUTaskThreadStatesFromID(id objc.ID) VMUTaskThreadStates {
	return VMUTaskThreadStates{objectivec.Object{ID: id}}
}

// Ensure VMUTaskThreadStates implements IVMUTaskThreadStates.
var _ IVMUTaskThreadStates = VMUTaskThreadStates{}

// An interface definition for the [VMUTaskThreadStates] class.
//
// # Methods
//
//   - [IVMUTaskThreadStates.ThreadStateForThreadNum]
//   - [IVMUTaskThreadStates.StackPointerForThreadNum]
//   - [IVMUTaskThreadStates.Dealloc]
//   - [IVMUTaskThreadStates.InitWithVMUTask]
//   - [IVMUTaskThreadStates.InitWithPidTask]
//   - [IVMUTaskThreadStates.ThreadCount]
//   - [IVMUTaskThreadStates.ThreadStateSize]
type IVMUTaskThreadStates interface {
	objectivec.IObject

	// Topic: Methods

	ThreadStateForThreadNum(num uint32) unsafe.Pointer
	StackPointerForThreadNum(num uint32) uint64
	Dealloc()
	InitWithVMUTask(vmutask objectivec.IObject) VMUTaskThreadStates
	InitWithPidTask(pid int, task uint32) VMUTaskThreadStates
	ThreadCount() uint32
	ThreadStateSize() uint32
}

// Init initializes the instance.
func (v VMUTaskThreadStates) Init() VMUTaskThreadStates {
	rv := objc.SendIfResponds[VMUTaskThreadStates](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUTaskThreadStates) Autorelease() VMUTaskThreadStates {
	rv := objc.SendIfResponds[VMUTaskThreadStates](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUTaskThreadStates creates a new VMUTaskThreadStates instance.
func NewVMUTaskThreadStates() VMUTaskThreadStates {
	class := getVMUTaskThreadStatesClass()
	rv := objc.SendIfResponds[VMUTaskThreadStates](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUTaskThreadStatesWithPidTask(pid int, task uint32) VMUTaskThreadStates {
	instance := getVMUTaskThreadStatesClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPid:task:"), pid, task)
	return VMUTaskThreadStatesFromID(rv)
}

func NewVMUTaskThreadStatesWithVMUTask(vmutask objectivec.IObject) VMUTaskThreadStates {
	instance := getVMUTaskThreadStatesClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:"), vmutask)
	return VMUTaskThreadStatesFromID(rv)
}

func (v VMUTaskThreadStates) ThreadStateForThreadNum(num uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("threadStateForThreadNum:"), num)
	return rv
}
func (v VMUTaskThreadStates) StackPointerForThreadNum(num uint32) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("stackPointerForThreadNum:"), num)
	return rv
}
func (v VMUTaskThreadStates) Dealloc() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dealloc"))
}
func (v VMUTaskThreadStates) InitWithVMUTask(vmutask objectivec.IObject) VMUTaskThreadStates {
	rv := objc.SendIfResponds[VMUTaskThreadStates](v.ID, objc.Sel("initWithVMUTask:"), vmutask)
	return rv
}
func (v VMUTaskThreadStates) InitWithPidTask(pid int, task uint32) VMUTaskThreadStates {
	rv := objc.SendIfResponds[VMUTaskThreadStates](v.ID, objc.Sel("initWithPid:task:"), pid, task)
	return rv
}

func (v VMUTaskThreadStates) ThreadCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("threadCount"))
	return rv
}
func (v VMUTaskThreadStates) ThreadStateSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("threadStateSize"))
	return rv
}
