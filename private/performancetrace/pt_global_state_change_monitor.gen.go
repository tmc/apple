// Code generated from Apple documentation for performancetrace. DO NOT EDIT.

package performancetrace

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PTGlobalStateChangeMonitor] class.
var (
	_PTGlobalStateChangeMonitorClass     PTGlobalStateChangeMonitorClass
	_PTGlobalStateChangeMonitorClassOnce sync.Once
)

func getPTGlobalStateChangeMonitorClass() PTGlobalStateChangeMonitorClass {
	_PTGlobalStateChangeMonitorClassOnce.Do(func() {
		_PTGlobalStateChangeMonitorClass = PTGlobalStateChangeMonitorClass{class: objc.GetClass("PTGlobalStateChangeMonitor")}
	})
	return _PTGlobalStateChangeMonitorClass
}

// GetPTGlobalStateChangeMonitorClass returns the class object for PTGlobalStateChangeMonitor.
func GetPTGlobalStateChangeMonitorClass() PTGlobalStateChangeMonitorClass {
	return getPTGlobalStateChangeMonitorClass()
}

type PTGlobalStateChangeMonitorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PTGlobalStateChangeMonitorClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PTGlobalStateChangeMonitorClass) Alloc() PTGlobalStateChangeMonitor {
	rv := objc.SendIfResponds[PTGlobalStateChangeMonitor](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PTGlobalStateChangeMonitor.Dealloc]
//   - [PTGlobalStateChangeMonitor.InitWithQueueStateChangeBlock]
//   - [PTGlobalStateChangeMonitor.StateChangeBlock]
//   - [PTGlobalStateChangeMonitor.Notify_token]
//   - [PTGlobalStateChangeMonitor.TargetQueue]
type PTGlobalStateChangeMonitor struct {
	objectivec.Object
}

// PTGlobalStateChangeMonitorFromID constructs a [PTGlobalStateChangeMonitor] from an objc.ID.
func PTGlobalStateChangeMonitorFromID(id objc.ID) PTGlobalStateChangeMonitor {
	return PTGlobalStateChangeMonitor{objectivec.Object{ID: id}}
}

// Ensure PTGlobalStateChangeMonitor implements IPTGlobalStateChangeMonitor.
var _ IPTGlobalStateChangeMonitor = PTGlobalStateChangeMonitor{}

// An interface definition for the [PTGlobalStateChangeMonitor] class.
//
// # Methods
//
//   - [IPTGlobalStateChangeMonitor.Dealloc]
//   - [IPTGlobalStateChangeMonitor.InitWithQueueStateChangeBlock]
//   - [IPTGlobalStateChangeMonitor.StateChangeBlock]
//   - [IPTGlobalStateChangeMonitor.Notify_token]
//   - [IPTGlobalStateChangeMonitor.TargetQueue]
type IPTGlobalStateChangeMonitor interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	InitWithQueueStateChangeBlock(queue objectivec.IObject, block unsafe.Pointer) PTGlobalStateChangeMonitor
	StateChangeBlock() unsafe.Pointer
	Notify_token() foundation.NSNumber
	TargetQueue() objectivec.Object
}

// Init initializes the instance.
func (p PTGlobalStateChangeMonitor) Init() PTGlobalStateChangeMonitor {
	rv := objc.SendIfResponds[PTGlobalStateChangeMonitor](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PTGlobalStateChangeMonitor) Autorelease() PTGlobalStateChangeMonitor {
	rv := objc.SendIfResponds[PTGlobalStateChangeMonitor](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPTGlobalStateChangeMonitor creates a new PTGlobalStateChangeMonitor instance.
func NewPTGlobalStateChangeMonitor() PTGlobalStateChangeMonitor {
	class := getPTGlobalStateChangeMonitorClass()
	rv := objc.SendIfResponds[PTGlobalStateChangeMonitor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPTGlobalStateChangeMonitorWithQueueStateChangeBlock(queue objectivec.IObject, block unsafe.Pointer) PTGlobalStateChangeMonitor {
	instance := getPTGlobalStateChangeMonitorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithQueue:stateChangeBlock:"), queue, block)
	return PTGlobalStateChangeMonitorFromID(rv)
}

func (p PTGlobalStateChangeMonitor) Dealloc() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dealloc"))
}
func (p PTGlobalStateChangeMonitor) InitWithQueueStateChangeBlock(queue objectivec.IObject, block unsafe.Pointer) PTGlobalStateChangeMonitor {
	rv := objc.SendIfResponds[PTGlobalStateChangeMonitor](p.ID, objc.Sel("initWithQueue:stateChangeBlock:"), queue, block)
	return rv
}

func (p PTGlobalStateChangeMonitor) StateChangeBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("stateChangeBlock"))
	return rv
}
func (p PTGlobalStateChangeMonitor) Notify_token() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("notify_token"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (p PTGlobalStateChangeMonitor) TargetQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("targetQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
