// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLMonotonicTimer] class.
var (
	_PLMonotonicTimerClass     PLMonotonicTimerClass
	_PLMonotonicTimerClassOnce sync.Once
)

func getPLMonotonicTimerClass() PLMonotonicTimerClass {
	_PLMonotonicTimerClassOnce.Do(func() {
		_PLMonotonicTimerClass = PLMonotonicTimerClass{class: objc.GetClass("PLMonotonicTimer")}
	})
	return _PLMonotonicTimerClass
}

// GetPLMonotonicTimerClass returns the class object for PLMonotonicTimer.
func GetPLMonotonicTimerClass() PLMonotonicTimerClass {
	return getPLMonotonicTimerClass()
}

type PLMonotonicTimerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLMonotonicTimerClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLMonotonicTimerClass) Alloc() PLMonotonicTimer {
	rv := objc.SendIfResponds[PLMonotonicTimer](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLMonotonicTimer._setMonotonicFireDate]
//   - [PLMonotonicTimer.Schedule]
//   - [PLMonotonicTimer.Cancel]
//   - [PLMonotonicTimer.Fire]
//   - [PLMonotonicTimer.TimerFiredForMonotonicFireDate]
//   - [PLMonotonicTimer.Reschedule]
//   - [PLMonotonicTimer.Dealloc]
//   - [PLMonotonicTimer._cancel]
//   - [PLMonotonicTimer.InitWithMonotonicFireDateWithIntervalWithQueueWithBlock]
//   - [PLMonotonicTimer.Interval]
//   - [PLMonotonicTimer.SetInterval]
//   - [PLMonotonicTimer.Queue]
//   - [PLMonotonicTimer.SetQueue]
//   - [PLMonotonicTimer.Block]
//   - [PLMonotonicTimer.SetBlock]
//   - [PLMonotonicTimer.CanceledFireDates]
//   - [PLMonotonicTimer.SetCanceledFireDates]
//   - [PLMonotonicTimer.WakeEntryNotification]
//   - [PLMonotonicTimer.SetWakeEntryNotification]
//   - [PLMonotonicTimer.MonotonicFireDate]
//   - [PLMonotonicTimer.SetMonotonicFireDate]
type PLMonotonicTimer struct {
	objectivec.Object
}

// PLMonotonicTimerFromID constructs a [PLMonotonicTimer] from an objc.ID.
func PLMonotonicTimerFromID(id objc.ID) PLMonotonicTimer {
	return PLMonotonicTimer{objectivec.Object{ID: id}}
}

// Ensure PLMonotonicTimer implements IPLMonotonicTimer.
var _ IPLMonotonicTimer = PLMonotonicTimer{}

// An interface definition for the [PLMonotonicTimer] class.
//
// # Methods
//
//   - [IPLMonotonicTimer._setMonotonicFireDate]
//   - [IPLMonotonicTimer.Schedule]
//   - [IPLMonotonicTimer.Cancel]
//   - [IPLMonotonicTimer.Fire]
//   - [IPLMonotonicTimer.TimerFiredForMonotonicFireDate]
//   - [IPLMonotonicTimer.Reschedule]
//   - [IPLMonotonicTimer.Dealloc]
//   - [IPLMonotonicTimer._cancel]
//   - [IPLMonotonicTimer.InitWithMonotonicFireDateWithIntervalWithQueueWithBlock]
//   - [IPLMonotonicTimer.Interval]
//   - [IPLMonotonicTimer.SetInterval]
//   - [IPLMonotonicTimer.Queue]
//   - [IPLMonotonicTimer.SetQueue]
//   - [IPLMonotonicTimer.Block]
//   - [IPLMonotonicTimer.SetBlock]
//   - [IPLMonotonicTimer.CanceledFireDates]
//   - [IPLMonotonicTimer.SetCanceledFireDates]
//   - [IPLMonotonicTimer.WakeEntryNotification]
//   - [IPLMonotonicTimer.SetWakeEntryNotification]
//   - [IPLMonotonicTimer.MonotonicFireDate]
//   - [IPLMonotonicTimer.SetMonotonicFireDate]
type IPLMonotonicTimer interface {
	objectivec.IObject

	// Topic: Methods

	_setMonotonicFireDate(date objectivec.IObject)
	Schedule()
	Cancel()
	Fire()
	TimerFiredForMonotonicFireDate(date objectivec.IObject)
	Reschedule()
	Dealloc()
	_cancel()
	InitWithMonotonicFireDateWithIntervalWithQueueWithBlock(date objectivec.IObject, interval float64, queue objectivec.IObject, block unsafe.Pointer) PLMonotonicTimer
	Interval() float64
	SetInterval(value float64)
	Queue() objectivec.Object
	SetQueue(value objectivec.Object)
	Block() unsafe.Pointer
	SetBlock(value unsafe.Pointer)
	CanceledFireDates() foundation.INSSet
	SetCanceledFireDates(value foundation.INSSet)
	WakeEntryNotification() IPLEntryNotificationOperatorComposition
	SetWakeEntryNotification(value IPLEntryNotificationOperatorComposition)
	MonotonicFireDate() foundation.NSDate
	SetMonotonicFireDate(value foundation.NSDate)
}

// Init initializes the instance.
func (p PLMonotonicTimer) Init() PLMonotonicTimer {
	rv := objc.SendIfResponds[PLMonotonicTimer](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLMonotonicTimer) Autorelease() PLMonotonicTimer {
	rv := objc.SendIfResponds[PLMonotonicTimer](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLMonotonicTimer creates a new PLMonotonicTimer instance.
func NewPLMonotonicTimer() PLMonotonicTimer {
	class := getPLMonotonicTimerClass()
	rv := objc.SendIfResponds[PLMonotonicTimer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLMonotonicTimerWithMonotonicFireDateWithIntervalWithQueueWithBlock(date objectivec.IObject, interval float64, queue objectivec.IObject, block unsafe.Pointer) PLMonotonicTimer {
	instance := getPLMonotonicTimerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMonotonicFireDate:withInterval:withQueue:withBlock:"), date, interval, queue, block)
	return PLMonotonicTimerFromID(rv)
}

func (p PLMonotonicTimer) _setMonotonicFireDate(date objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("_setMonotonicFireDate:"), date)
}
func (p PLMonotonicTimer) Schedule() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("schedule"))
}
func (p PLMonotonicTimer) Cancel() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("cancel"))
}
func (p PLMonotonicTimer) Fire() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fire"))
}
func (p PLMonotonicTimer) TimerFiredForMonotonicFireDate(date objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("timerFiredForMonotonicFireDate:"), date)
}
func (p PLMonotonicTimer) Reschedule() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("reschedule"))
}
func (p PLMonotonicTimer) Dealloc() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dealloc"))
}
func (p PLMonotonicTimer) _cancel() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("_cancel"))
}
func (p PLMonotonicTimer) InitWithMonotonicFireDateWithIntervalWithQueueWithBlock(date objectivec.IObject, interval float64, queue objectivec.IObject, block unsafe.Pointer) PLMonotonicTimer {
	rv := objc.SendIfResponds[PLMonotonicTimer](p.ID, objc.Sel("initWithMonotonicFireDate:withInterval:withQueue:withBlock:"), date, interval, queue, block)
	return rv
}

func (_PLMonotonicTimerClass PLMonotonicTimerClass) DebugScheduledTimerWithMonotonicFireDateWithIntervalWithQueueWithBlock(date objectivec.IObject, interval float64, queue objectivec.IObject, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLMonotonicTimerClass.class), objc.Sel("debugScheduledTimerWithMonotonicFireDate:withInterval:withQueue:withBlock:"), date, interval, queue, block)
	return objectivec.Object{ID: rv}
}
func (_PLMonotonicTimerClass PLMonotonicTimerClass) DebugInstance() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLMonotonicTimerClass.class), objc.Sel("debugInstance"))
	return rv
}
func (_PLMonotonicTimerClass PLMonotonicTimerClass) ScheduledTimerWithMonotonicFireDateWithIntervalWithQueueWithBlock(date objectivec.IObject, interval float64, queue objectivec.IObject, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLMonotonicTimerClass.class), objc.Sel("scheduledTimerWithMonotonicFireDate:withInterval:withQueue:withBlock:"), date, interval, queue, block)
	return objectivec.Object{ID: rv}
}

func (p PLMonotonicTimer) Interval() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("interval"))
	return rv
}
func (p PLMonotonicTimer) SetInterval(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setInterval:"), value)
}
func (p PLMonotonicTimer) Queue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("queue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLMonotonicTimer) SetQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setQueue:"), value)
}
func (p PLMonotonicTimer) Block() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("block"))
	return rv
}
func (p PLMonotonicTimer) SetBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBlock:"), value)
}
func (p PLMonotonicTimer) CanceledFireDates() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("canceledFireDates"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (p PLMonotonicTimer) SetCanceledFireDates(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCanceledFireDates:"), value)
}
func (p PLMonotonicTimer) WakeEntryNotification() IPLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("wakeEntryNotification"))
	return PLEntryNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PLMonotonicTimer) SetWakeEntryNotification(value IPLEntryNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWakeEntryNotification:"), value)
}
func (p PLMonotonicTimer) MonotonicFireDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("monotonicFireDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLMonotonicTimer) SetMonotonicFireDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMonotonicFireDate:"), value)
}
