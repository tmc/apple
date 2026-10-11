// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUDebugTimer] class.
var (
	_VMUDebugTimerClass     VMUDebugTimerClass
	_VMUDebugTimerClassOnce sync.Once
)

func getVMUDebugTimerClass() VMUDebugTimerClass {
	_VMUDebugTimerClassOnce.Do(func() {
		_VMUDebugTimerClass = VMUDebugTimerClass{class: objc.GetClass("VMUDebugTimer")}
	})
	return _VMUDebugTimerClass
}

// GetVMUDebugTimerClass returns the class object for VMUDebugTimer.
func GetVMUDebugTimerClass() VMUDebugTimerClass {
	return getVMUDebugTimerClass()
}

type VMUDebugTimerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUDebugTimerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUDebugTimerClass) Alloc() VMUDebugTimer {
	rv := objc.SendIfResponds[VMUDebugTimer](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUDebugTimer.Stop]
//   - [VMUDebugTimer.EndEvent]
//   - [VMUDebugTimer.StartWithCategoryMessage]
//   - [VMUDebugTimer.StartWithMessage]
//   - [VMUDebugTimer.LogHandle]
//   - [VMUDebugTimer.SignpostID]
type VMUDebugTimer struct {
	objectivec.Object
}

// VMUDebugTimerFromID constructs a [VMUDebugTimer] from an objc.ID.
func VMUDebugTimerFromID(id objc.ID) VMUDebugTimer {
	return VMUDebugTimer{objectivec.Object{ID: id}}
}

// Ensure VMUDebugTimer implements IVMUDebugTimer.
var _ IVMUDebugTimer = VMUDebugTimer{}

// An interface definition for the [VMUDebugTimer] class.
//
// # Methods
//
//   - [IVMUDebugTimer.Stop]
//   - [IVMUDebugTimer.EndEvent]
//   - [IVMUDebugTimer.StartWithCategoryMessage]
//   - [IVMUDebugTimer.StartWithMessage]
//   - [IVMUDebugTimer.LogHandle]
//   - [IVMUDebugTimer.SignpostID]
type IVMUDebugTimer interface {
	objectivec.IObject

	// Topic: Methods

	Stop()
	EndEvent(event string)
	StartWithCategoryMessage(category string, message string)
	StartWithMessage(message string)
	LogHandle() objectivec.Object
	SignpostID() uint64
}

// Init initializes the instance.
func (v VMUDebugTimer) Init() VMUDebugTimer {
	rv := objc.SendIfResponds[VMUDebugTimer](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUDebugTimer) Autorelease() VMUDebugTimer {
	rv := objc.SendIfResponds[VMUDebugTimer](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUDebugTimer creates a new VMUDebugTimer instance.
func NewVMUDebugTimer() VMUDebugTimer {
	class := getVMUDebugTimerClass()
	rv := objc.SendIfResponds[VMUDebugTimer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VMUDebugTimer) Stop() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("stop"))
}
func (v VMUDebugTimer) EndEvent(event string) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("endEvent:"), unsafe.Pointer(unsafe.StringData(event+"\x00")))
}
func (v VMUDebugTimer) StartWithCategoryMessage(category string, message string) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("startWithCategory:message:"), unsafe.Pointer(unsafe.StringData(category+"\x00")), unsafe.Pointer(unsafe.StringData(message+"\x00")))
}
func (v VMUDebugTimer) StartWithMessage(message string) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("startWithMessage:"), unsafe.Pointer(unsafe.StringData(message+"\x00")))
}

func (_VMUDebugTimerClass VMUDebugTimerClass) SharedTimerIfCreated() VMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUDebugTimerClass.class), objc.Sel("sharedTimerIfCreated"))
	return VMUDebugTimerFromID(rv)
}
func (_VMUDebugTimerClass VMUDebugTimerClass) SharedTimer() VMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUDebugTimerClass.class), objc.Sel("sharedTimer"))
	return VMUDebugTimerFromID(rv)
}

func (v VMUDebugTimer) LogHandle() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("logHandle"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (v VMUDebugTimer) SignpostID() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("signpostID"))
	return rv
}
