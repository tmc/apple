// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLTimer] class.
var (
	_PLTimerClass     PLTimerClass
	_PLTimerClassOnce sync.Once
)

func getPLTimerClass() PLTimerClass {
	_PLTimerClassOnce.Do(func() {
		_PLTimerClass = PLTimerClass{class: objc.GetClass("PLTimer")}
	})
	return _PLTimerClass
}

// GetPLTimerClass returns the class object for PLTimer.
func GetPLTimerClass() PLTimerClass {
	return getPLTimerClass()
}

type PLTimerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLTimerClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLTimerClass) Alloc() PLTimer {
	rv := objc.SendIfResponds[PLTimer](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLTimer.Arm]
//   - [PLTimer.Fire]
//   - [PLTimer.FireDate]
//   - [PLTimer.SetFireDate]
//   - [PLTimer.HandleTimerFire]
//   - [PLTimer.Interval]
//   - [PLTimer.SetInterval]
//   - [PLTimer.Invalidate]
//   - [PLTimer.LastSleepTime]
//   - [PLTimer.SetLastSleepTime]
//   - [PLTimer.Queue]
//   - [PLTimer.SetQueue]
//   - [PLTimer.Repeats]
//   - [PLTimer.SetRepeats]
//   - [PLTimer.SetBlock]
//   - [PLTimer.SleepEntryNotification]
//   - [PLTimer.SetSleepEntryNotification]
//   - [PLTimer.Timer]
//   - [PLTimer.SetTimer]
//   - [PLTimer.TimerActive]
//   - [PLTimer.SetTimerActive]
//   - [PLTimer.Tolerance]
//   - [PLTimer.SetTolerance]
//   - [PLTimer.UserInfo]
//   - [PLTimer.SetUserInfo]
//   - [PLTimer.WakeEntryNotification]
//   - [PLTimer.SetWakeEntryNotification]
//   - [PLTimer.InitWithFireDateWithIntervalWithToleranceRepeatsWithUserInfoWithQueueWithBlock]
type PLTimer struct {
	objectivec.Object
}

// PLTimerFromID constructs a [PLTimer] from an objc.ID.
func PLTimerFromID(id objc.ID) PLTimer {
	return PLTimer{objectivec.Object{ID: id}}
}

// Ensure PLTimer implements IPLTimer.
var _ IPLTimer = PLTimer{}

// An interface definition for the [PLTimer] class.
//
// # Methods
//
//   - [IPLTimer.Arm]
//   - [IPLTimer.Fire]
//   - [IPLTimer.FireDate]
//   - [IPLTimer.SetFireDate]
//   - [IPLTimer.HandleTimerFire]
//   - [IPLTimer.Interval]
//   - [IPLTimer.SetInterval]
//   - [IPLTimer.Invalidate]
//   - [IPLTimer.LastSleepTime]
//   - [IPLTimer.SetLastSleepTime]
//   - [IPLTimer.Queue]
//   - [IPLTimer.SetQueue]
//   - [IPLTimer.Repeats]
//   - [IPLTimer.SetRepeats]
//   - [IPLTimer.SetBlock]
//   - [IPLTimer.SleepEntryNotification]
//   - [IPLTimer.SetSleepEntryNotification]
//   - [IPLTimer.Timer]
//   - [IPLTimer.SetTimer]
//   - [IPLTimer.TimerActive]
//   - [IPLTimer.SetTimerActive]
//   - [IPLTimer.Tolerance]
//   - [IPLTimer.SetTolerance]
//   - [IPLTimer.UserInfo]
//   - [IPLTimer.SetUserInfo]
//   - [IPLTimer.WakeEntryNotification]
//   - [IPLTimer.SetWakeEntryNotification]
//   - [IPLTimer.InitWithFireDateWithIntervalWithToleranceRepeatsWithUserInfoWithQueueWithBlock]
type IPLTimer interface {
	objectivec.IObject

	// Topic: Methods

	Arm()
	Fire()
	FireDate() foundation.NSDate
	SetFireDate(value foundation.NSDate)
	HandleTimerFire()
	Interval() float64
	SetInterval(value float64)
	Invalidate()
	LastSleepTime() foundation.NSDate
	SetLastSleepTime(value foundation.NSDate)
	Queue() objectivec.Object
	SetQueue(value objectivec.Object)
	Repeats() bool
	SetRepeats(value bool)
	SetBlock(block VoidHandler)
	SleepEntryNotification() IPLEntryNotificationOperatorComposition
	SetSleepEntryNotification(value IPLEntryNotificationOperatorComposition)
	Timer() objectivec.Object
	SetTimer(value objectivec.Object)
	TimerActive() bool
	SetTimerActive(value bool)
	Tolerance() float64
	SetTolerance(value float64)
	UserInfo() objectivec.IObject
	SetUserInfo(value objectivec.IObject)
	WakeEntryNotification() IPLEntryNotificationOperatorComposition
	SetWakeEntryNotification(value IPLEntryNotificationOperatorComposition)
	InitWithFireDateWithIntervalWithToleranceRepeatsWithUserInfoWithQueueWithBlock(date objectivec.IObject, interval float64, tolerance float64, repeats bool, info objectivec.IObject, queue objectivec.IObject, block VoidHandler) PLTimer
}

// Init initializes the instance.
func (p PLTimer) Init() PLTimer {
	rv := objc.SendIfResponds[PLTimer](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLTimer) Autorelease() PLTimer {
	rv := objc.SendIfResponds[PLTimer](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLTimer creates a new PLTimer instance.
func NewPLTimer() PLTimer {
	class := getPLTimerClass()
	rv := objc.SendIfResponds[PLTimer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLTimer) Arm() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("arm"))
}
func (p PLTimer) Fire() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("fire"))
}
func (p PLTimer) HandleTimerFire() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("handleTimerFire"))
}
func (p PLTimer) Invalidate() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("invalidate"))
}

var _pltimer_setblock_p0_key byte

func (p PLTimer) SetBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBlock:"), _block0)
}
func (p PLTimer) InitWithFireDateWithIntervalWithToleranceRepeatsWithUserInfoWithQueueWithBlock(date objectivec.IObject, interval float64, tolerance float64, repeats bool, info objectivec.IObject, queue objectivec.IObject, block VoidHandler) PLTimer {
	_block6, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLTimer](p.ID, objc.Sel("initWithFireDate:withInterval:withTolerance:repeats:withUserInfo:withQueue:withBlock:"), date, interval, tolerance, repeats, info, queue, _block6)
	return rv
}

func (p PLTimer) FireDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fireDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLTimer) SetFireDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFireDate:"), value)
}
func (p PLTimer) Interval() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("interval"))
	return rv
}
func (p PLTimer) SetInterval(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setInterval:"), value)
}
func (p PLTimer) LastSleepTime() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastSleepTime"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLTimer) SetLastSleepTime(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastSleepTime:"), value)
}
func (p PLTimer) Queue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("queue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLTimer) SetQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setQueue:"), value)
}
func (p PLTimer) Repeats() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("repeats"))
	return rv
}
func (p PLTimer) SetRepeats(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRepeats:"), value)
}
func (p PLTimer) SleepEntryNotification() IPLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("sleepEntryNotification"))
	return PLEntryNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PLTimer) SetSleepEntryNotification(value IPLEntryNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSleepEntryNotification:"), value)
}
func (p PLTimer) Timer() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("timer"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLTimer) SetTimer(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTimer:"), value)
}
func (p PLTimer) TimerActive() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("timerActive"))
	return rv
}
func (p PLTimer) SetTimerActive(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTimerActive:"), value)
}
func (p PLTimer) Tolerance() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("tolerance"))
	return rv
}
func (p PLTimer) SetTolerance(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTolerance:"), value)
}
func (p PLTimer) UserInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("userInfo"))
	return objectivec.Object{ID: rv}
}
func (p PLTimer) SetUserInfo(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setUserInfo:"), value)
}
func (p PLTimer) WakeEntryNotification() IPLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("wakeEntryNotification"))
	return PLEntryNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PLTimer) SetWakeEntryNotification(value IPLEntryNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWakeEntryNotification:"), value)
}

// SetBlockSync is a synchronous wrapper around [PLTimer.SetBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLTimer) SetBlockSync(ctx context.Context) error {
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

// InitWithFireDateWithIntervalWithToleranceRepeatsWithUserInfoWithQueueWithBlockSync is a synchronous wrapper around [PLTimer.InitWithFireDateWithIntervalWithToleranceRepeatsWithUserInfoWithQueueWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLTimer) InitWithFireDateWithIntervalWithToleranceRepeatsWithUserInfoWithQueueWithBlockSync(ctx context.Context, date objectivec.IObject, interval float64, tolerance float64, repeats bool, info objectivec.IObject, queue objectivec.IObject) error {
	done := make(chan struct{}, 1)
	p.InitWithFireDateWithIntervalWithToleranceRepeatsWithUserInfoWithQueueWithBlock(date, interval, tolerance, repeats, info, queue, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
