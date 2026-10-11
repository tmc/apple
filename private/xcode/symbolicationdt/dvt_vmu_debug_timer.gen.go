// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUDebugTimer] class.
var (
	_DvtVMUDebugTimerClass     DvtVMUDebugTimerClass
	_DvtVMUDebugTimerClassOnce sync.Once
)

func getDvtVMUDebugTimerClass() DvtVMUDebugTimerClass {
	_DvtVMUDebugTimerClassOnce.Do(func() {
		_DvtVMUDebugTimerClass = DvtVMUDebugTimerClass{class: objc.GetClass("DVT_VMUDebugTimer")}
	})
	return _DvtVMUDebugTimerClass
}

// GetDvtVMUDebugTimerClass returns the class object for DVT_VMUDebugTimer.
func GetDvtVMUDebugTimerClass() DvtVMUDebugTimerClass {
	return getDvtVMUDebugTimerClass()
}

type DvtVMUDebugTimerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUDebugTimerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUDebugTimerClass) Alloc() DvtVMUDebugTimer {
	rv := objc.SendIfResponds[DvtVMUDebugTimer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUDebugTimer.StartWithMessage]
//   - [DvtVMUDebugTimer.StartWithCategoryMessage]
//   - [DvtVMUDebugTimer.EndEvent]
//   - [DvtVMUDebugTimer.Stop]
//   - [DvtVMUDebugTimer.LogHandle]
//   - [DvtVMUDebugTimer.SignpostID]
type DvtVMUDebugTimer struct {
	objectivec.Object
}

// DvtVMUDebugTimerFromID constructs a [DvtVMUDebugTimer] from an objc.ID.
func DvtVMUDebugTimerFromID(id objc.ID) DvtVMUDebugTimer {
	return DvtVMUDebugTimer{objectivec.Object{ID: id}}
}

// DVT_VMUDebugTimerFromID is an alias for [DvtVMUDebugTimerFromID] for cross-framework compatibility.
func DVT_VMUDebugTimerFromID(id objc.ID) DvtVMUDebugTimer { return DvtVMUDebugTimerFromID(id) }

// Ensure DvtVMUDebugTimer implements IDvtVMUDebugTimer.
var _ IDvtVMUDebugTimer = DvtVMUDebugTimer{}

// An interface definition for the [DvtVMUDebugTimer] class.
//
// # Methods
//
//   - [IDvtVMUDebugTimer.StartWithMessage]
//   - [IDvtVMUDebugTimer.StartWithCategoryMessage]
//   - [IDvtVMUDebugTimer.EndEvent]
//   - [IDvtVMUDebugTimer.Stop]
//   - [IDvtVMUDebugTimer.LogHandle]
//   - [IDvtVMUDebugTimer.SignpostID]
type IDvtVMUDebugTimer interface {
	objectivec.IObject

	// Topic: Methods

	StartWithMessage(message string)
	StartWithCategoryMessage(category string, message string)
	EndEvent(event string)
	Stop()
	LogHandle() objectivec.Object
	SignpostID() uint64
}

// Init initializes the instance.
func (d DvtVMUDebugTimer) Init() DvtVMUDebugTimer {
	rv := objc.SendIfResponds[DvtVMUDebugTimer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUDebugTimer) Autorelease() DvtVMUDebugTimer {
	rv := objc.SendIfResponds[DvtVMUDebugTimer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUDebugTimer creates a new DvtVMUDebugTimer instance.
func NewDvtVMUDebugTimer() DvtVMUDebugTimer {
	class := getDvtVMUDebugTimerClass()
	rv := objc.SendIfResponds[DvtVMUDebugTimer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DvtVMUDebugTimer) StartWithMessage(message string) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("startWithMessage:"), unsafe.Pointer(unsafe.StringData(message+"\x00")))
}
func (d DvtVMUDebugTimer) StartWithCategoryMessage(category string, message string) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("startWithCategory:message:"), unsafe.Pointer(unsafe.StringData(category+"\x00")), unsafe.Pointer(unsafe.StringData(message+"\x00")))
}
func (d DvtVMUDebugTimer) EndEvent(event string) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("endEvent:"), unsafe.Pointer(unsafe.StringData(event+"\x00")))
}
func (d DvtVMUDebugTimer) Stop() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stop"))
}

func (_DvtVMUDebugTimerClass DvtVMUDebugTimerClass) SharedTimer() DvtVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUDebugTimerClass.class), objc.Sel("sharedTimer"))
	return DvtVMUDebugTimerFromID(rv)
}
func (_DvtVMUDebugTimerClass DvtVMUDebugTimerClass) SharedTimerIfCreated() DvtVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUDebugTimerClass.class), objc.Sel("sharedTimerIfCreated"))
	return DvtVMUDebugTimerFromID(rv)
}

func (d DvtVMUDebugTimer) LogHandle() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("logHandle"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DvtVMUDebugTimer) SignpostID() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("signpostID"))
	return rv
}
