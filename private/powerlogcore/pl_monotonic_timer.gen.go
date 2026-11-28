// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"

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
//   - [PLMonotonicTimer._cancel]
//   - [PLMonotonicTimer._setMonotonicFireDate]
//   - [PLMonotonicTimer.Cancel]
//   - [PLMonotonicTimer.CanceledFireDates]
//   - [PLMonotonicTimer.SetCanceledFireDates]
//   - [PLMonotonicTimer.Fire]
//   - [PLMonotonicTimer.Interval]
//   - [PLMonotonicTimer.SetInterval]
//   - [PLMonotonicTimer.MonotonicFireDate]
//   - [PLMonotonicTimer.SetMonotonicFireDate]
//   - [PLMonotonicTimer.Queue]
//   - [PLMonotonicTimer.SetQueue]
//   - [PLMonotonicTimer.Reschedule]
//   - [PLMonotonicTimer.Schedule]
//   - [PLMonotonicTimer.SetBlock]
//   - [PLMonotonicTimer.TimerFiredForMonotonicFireDate]
//   - [PLMonotonicTimer.WakeEntryNotification]
//   - [PLMonotonicTimer.SetWakeEntryNotification]
//   - [PLMonotonicTimer.InitWithMonotonicFireDateWithIntervalWithQueueWithBlock]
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
//   - [IPLMonotonicTimer._cancel]
//   - [IPLMonotonicTimer._setMonotonicFireDate]
//   - [IPLMonotonicTimer.Cancel]
//   - [IPLMonotonicTimer.CanceledFireDates]
//   - [IPLMonotonicTimer.SetCanceledFireDates]
//   - [IPLMonotonicTimer.Fire]
//   - [IPLMonotonicTimer.Interval]
//   - [IPLMonotonicTimer.SetInterval]
//   - [IPLMonotonicTimer.MonotonicFireDate]
//   - [IPLMonotonicTimer.SetMonotonicFireDate]
//   - [IPLMonotonicTimer.Queue]
//   - [IPLMonotonicTimer.SetQueue]
//   - [IPLMonotonicTimer.Reschedule]
//   - [IPLMonotonicTimer.Schedule]
//   - [IPLMonotonicTimer.SetBlock]
//   - [IPLMonotonicTimer.TimerFiredForMonotonicFireDate]
//   - [IPLMonotonicTimer.WakeEntryNotification]
//   - [IPLMonotonicTimer.SetWakeEntryNotification]
//   - [IPLMonotonicTimer.InitWithMonotonicFireDateWithIntervalWithQueueWithBlock]
type IPLMonotonicTimer interface {
	objectivec.IObject

	// Topic: Methods

	_cancel()
	_setMonotonicFireDate(date objectivec.IObject)
	Cancel()
	CanceledFireDates() foundation.INSSet
	SetCanceledFireDates(value foundation.INSSet)
	Fire()
	Interval() float64
	SetInterval(value float64)
	MonotonicFireDate() foundation.NSDate
	SetMonotonicFireDate(value foundation.NSDate)
	Queue() objectivec.Object
	SetQueue(value objectivec.Object)
	Reschedule()
	Schedule()
	SetBlock(block VoidHandler)
	TimerFiredForMonotonicFireDate(date objectivec.IObject)
	WakeEntryNotification() IPLEntryNotificationOperatorComposition
	SetWakeEntryNotification(value IPLEntryNotificationOperatorComposition)
	InitWithMonotonicFireDateWithIntervalWithQueueWithBlock(date objectivec.IObject, interval float64, queue objectivec.IObject, block VoidHandler) PLMonotonicTimer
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

func (p PLMonotonicTimer) _cancel() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("_cancel"))
}
func (p PLMonotonicTimer) _setMonotonicFireDate(date objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("_setMonotonicFireDate:"), date)
}
func (p PLMonotonicTimer) Cancel() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("cancel"))
}
func (p PLMonotonicTimer) Fire() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("fire"))
}
func (p PLMonotonicTimer) Reschedule() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("reschedule"))
}
func (p PLMonotonicTimer) Schedule() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("schedule"))
}

var _plmonotonictimer_setblock_p0_key byte

func (p PLMonotonicTimer) SetBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBlock:"), _block0)
}
func (p PLMonotonicTimer) TimerFiredForMonotonicFireDate(date objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("timerFiredForMonotonicFireDate:"), date)
}
func (p PLMonotonicTimer) InitWithMonotonicFireDateWithIntervalWithQueueWithBlock(date objectivec.IObject, interval float64, queue objectivec.IObject, block VoidHandler) PLMonotonicTimer {
	_block3, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLMonotonicTimer](p.ID, objc.Sel("initWithMonotonicFireDate:withInterval:withQueue:withBlock:"), date, interval, queue, _block3)
	return rv
}

func (_PLMonotonicTimerClass PLMonotonicTimerClass) DebugInstance() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLMonotonicTimerClass.class), objc.Sel("debugInstance"))
	return rv
}
func (_PLMonotonicTimerClass PLMonotonicTimerClass) DebugScheduledTimerWithMonotonicFireDateWithIntervalWithQueueWithBlock(date objectivec.IObject, interval float64, queue objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block3, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLMonotonicTimerClass.class), objc.Sel("debugScheduledTimerWithMonotonicFireDate:withInterval:withQueue:withBlock:"), date, interval, queue, _block3)
	return objectivec.Object{ID: rv}
}
func (_PLMonotonicTimerClass PLMonotonicTimerClass) ScheduledTimerWithMonotonicFireDateWithIntervalWithQueueWithBlock(date objectivec.IObject, interval float64, queue objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block3, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLMonotonicTimerClass.class), objc.Sel("scheduledTimerWithMonotonicFireDate:withInterval:withQueue:withBlock:"), date, interval, queue, _block3)
	return objectivec.Object{ID: rv}
}

func (p PLMonotonicTimer) CanceledFireDates() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("canceledFireDates"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (p PLMonotonicTimer) SetCanceledFireDates(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCanceledFireDates:"), value)
}
func (p PLMonotonicTimer) Interval() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("interval"))
	return rv
}
func (p PLMonotonicTimer) SetInterval(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setInterval:"), value)
}
func (p PLMonotonicTimer) MonotonicFireDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("monotonicFireDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLMonotonicTimer) SetMonotonicFireDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMonotonicFireDate:"), value)
}
func (p PLMonotonicTimer) Queue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("queue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLMonotonicTimer) SetQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setQueue:"), value)
}
func (p PLMonotonicTimer) WakeEntryNotification() IPLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("wakeEntryNotification"))
	return PLEntryNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PLMonotonicTimer) SetWakeEntryNotification(value IPLEntryNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWakeEntryNotification:"), value)
}

// SetBlockSync is a synchronous wrapper around [PLMonotonicTimer.SetBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLMonotonicTimer) SetBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	p.SetBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithMonotonicFireDateWithIntervalWithQueueWithBlockSync is a synchronous wrapper around [PLMonotonicTimer.InitWithMonotonicFireDateWithIntervalWithQueueWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLMonotonicTimer) InitWithMonotonicFireDateWithIntervalWithQueueWithBlockSync(ctx context.Context, date objectivec.IObject, interval float64, queue objectivec.IObject) error {
	done := make(chan struct{}, 1)
	p.InitWithMonotonicFireDateWithIntervalWithQueueWithBlock(date, interval, queue, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// DebugScheduledTimerWithMonotonicFireDateWithIntervalWithQueueWithBlockSync is a synchronous wrapper around [PLMonotonicTimer.DebugScheduledTimerWithMonotonicFireDateWithIntervalWithQueueWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLMonotonicTimerClass) DebugScheduledTimerWithMonotonicFireDateWithIntervalWithQueueWithBlockSync(ctx context.Context, date objectivec.IObject, interval float64, queue objectivec.IObject) error {
	done := make(chan struct{}, 1)
	pc.DebugScheduledTimerWithMonotonicFireDateWithIntervalWithQueueWithBlock(date, interval, queue, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// ScheduledTimerWithMonotonicFireDateWithIntervalWithQueueWithBlockSync is a synchronous wrapper around [PLMonotonicTimer.ScheduledTimerWithMonotonicFireDateWithIntervalWithQueueWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLMonotonicTimerClass) ScheduledTimerWithMonotonicFireDateWithIntervalWithQueueWithBlockSync(ctx context.Context, date objectivec.IObject, interval float64, queue objectivec.IObject) error {
	done := make(chan struct{}, 1)
	pc.ScheduledTimerWithMonotonicFireDateWithIntervalWithQueueWithBlock(date, interval, queue, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
