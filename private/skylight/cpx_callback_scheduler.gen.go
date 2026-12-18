// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CPXCallbackScheduler] class.
var (
	_CPXCallbackSchedulerClass     CPXCallbackSchedulerClass
	_CPXCallbackSchedulerClassOnce sync.Once
)

func getCPXCallbackSchedulerClass() CPXCallbackSchedulerClass {
	_CPXCallbackSchedulerClassOnce.Do(func() {
		_CPXCallbackSchedulerClass = CPXCallbackSchedulerClass{class: objc.GetClass("CPXCallbackScheduler")}
	})
	return _CPXCallbackSchedulerClass
}

// GetCPXCallbackSchedulerClass returns the class object for CPXCallbackScheduler.
func GetCPXCallbackSchedulerClass() CPXCallbackSchedulerClass {
	return getCPXCallbackSchedulerClass()
}

type CPXCallbackSchedulerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CPXCallbackSchedulerClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CPXCallbackSchedulerClass) Alloc() CPXCallbackScheduler {
	rv := objc.SendIfResponds[CPXCallbackScheduler](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CPXCallbackScheduler.DescheduleForceLogoutCallback]
//   - [CPXCallbackScheduler.DescheduleKillProcessCallback]
//   - [CPXCallbackScheduler.ScheduleFixBadForegroundCallbackForProcess]
//   - [CPXCallbackScheduler.ScheduleForceLogoutCallbackForTime]
//   - [CPXCallbackScheduler.ScheduleKillProcessCallbackForTime]
//   - [CPXCallbackScheduler.InitWithSession]
//   - [CPXCallbackScheduler.DebugDescription]
//   - [CPXCallbackScheduler.Description]
//   - [CPXCallbackScheduler.Hash]
//   - [CPXCallbackScheduler.Superclass]
type CPXCallbackScheduler struct {
	objectivec.Object
}

// CPXCallbackSchedulerFromID constructs a [CPXCallbackScheduler] from an objc.ID.
func CPXCallbackSchedulerFromID(id objc.ID) CPXCallbackScheduler {
	return CPXCallbackScheduler{objectivec.Object{ID: id}}
}

// Ensure CPXCallbackScheduler implements ICPXCallbackScheduler.
var _ ICPXCallbackScheduler = CPXCallbackScheduler{}

// An interface definition for the [CPXCallbackScheduler] class.
//
// # Methods
//
//   - [ICPXCallbackScheduler.DescheduleForceLogoutCallback]
//   - [ICPXCallbackScheduler.DescheduleKillProcessCallback]
//   - [ICPXCallbackScheduler.ScheduleFixBadForegroundCallbackForProcess]
//   - [ICPXCallbackScheduler.ScheduleForceLogoutCallbackForTime]
//   - [ICPXCallbackScheduler.ScheduleKillProcessCallbackForTime]
//   - [ICPXCallbackScheduler.InitWithSession]
//   - [ICPXCallbackScheduler.DebugDescription]
//   - [ICPXCallbackScheduler.Description]
//   - [ICPXCallbackScheduler.Hash]
//   - [ICPXCallbackScheduler.Superclass]
type ICPXCallbackScheduler interface {
	objectivec.IObject

	// Topic: Methods

	DescheduleForceLogoutCallback()
	DescheduleKillProcessCallback()
	ScheduleFixBadForegroundCallbackForProcess(process *CPSProcessRec)
	ScheduleForceLogoutCallbackForTime(time float64)
	ScheduleKillProcessCallbackForTime(time float64)
	InitWithSession(session *CGXSession) CPXCallbackScheduler
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CPXCallbackScheduler) Init() CPXCallbackScheduler {
	rv := objc.SendIfResponds[CPXCallbackScheduler](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CPXCallbackScheduler) Autorelease() CPXCallbackScheduler {
	rv := objc.SendIfResponds[CPXCallbackScheduler](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCPXCallbackScheduler creates a new CPXCallbackScheduler instance.
func NewCPXCallbackScheduler() CPXCallbackScheduler {
	class := getCPXCallbackSchedulerClass()
	rv := objc.SendIfResponds[CPXCallbackScheduler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCPXCallbackSchedulerWithSession(session *CGXSession) CPXCallbackScheduler {
	instance := getCPXCallbackSchedulerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSession:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CPXCallbackScheduler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSession:"), unsafe.Pointer(session))
	return CPXCallbackSchedulerFromID(rv)
}

func (c CPXCallbackScheduler) DescheduleForceLogoutCallback() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("descheduleForceLogoutCallback"))
}
func (c CPXCallbackScheduler) DescheduleKillProcessCallback() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("descheduleKillProcessCallback"))
}
func (c CPXCallbackScheduler) ScheduleFixBadForegroundCallbackForProcess(process *CPSProcessRec) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("scheduleFixBadForegroundCallbackForProcess:"), unsafe.Pointer(process))
}
func (c CPXCallbackScheduler) ScheduleForceLogoutCallbackForTime(time float64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("scheduleForceLogoutCallbackForTime:"), time)
}
func (c CPXCallbackScheduler) ScheduleKillProcessCallbackForTime(time float64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("scheduleKillProcessCallbackForTime:"), time)
}
func (c CPXCallbackScheduler) InitWithSession(session *CGXSession) CPXCallbackScheduler {
	rv := objc.SendIfResponds[CPXCallbackScheduler](c.ID, objc.Sel("initWithSession:"), unsafe.Pointer(session))
	return rv
}

func (c CPXCallbackScheduler) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CPXCallbackScheduler) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CPXCallbackScheduler) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CPXCallbackScheduler) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
