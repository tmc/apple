// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUAnalyticsEvent] class.
var (
	_VMUAnalyticsEventClass     VMUAnalyticsEventClass
	_VMUAnalyticsEventClassOnce sync.Once
)

func getVMUAnalyticsEventClass() VMUAnalyticsEventClass {
	_VMUAnalyticsEventClassOnce.Do(func() {
		_VMUAnalyticsEventClass = VMUAnalyticsEventClass{class: objc.GetClass("VMUAnalyticsEvent")}
	})
	return _VMUAnalyticsEventClass
}

// GetVMUAnalyticsEventClass returns the class object for VMUAnalyticsEvent.
func GetVMUAnalyticsEventClass() VMUAnalyticsEventClass {
	return getVMUAnalyticsEventClass()
}

type VMUAnalyticsEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUAnalyticsEventClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUAnalyticsEventClass) Alloc() VMUAnalyticsEvent {
	rv := objc.SendIfResponds[VMUAnalyticsEvent](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUAnalyticsEvent.AddEnabledOptionValue]
//   - [VMUAnalyticsEvent.ExitStatus]
//   - [VMUAnalyticsEvent.SetExitStatus]
//   - [VMUAnalyticsEvent.PopulateInfoFromGraph]
//   - [VMUAnalyticsEvent.PopulateInfoFromTask]
//   - [VMUAnalyticsEvent.Send]
type VMUAnalyticsEvent struct {
	objectivec.Object
}

// VMUAnalyticsEventFromID constructs a [VMUAnalyticsEvent] from an objc.ID.
func VMUAnalyticsEventFromID(id objc.ID) VMUAnalyticsEvent {
	return VMUAnalyticsEvent{objectivec.Object{ID: id}}
}

// Ensure VMUAnalyticsEvent implements IVMUAnalyticsEvent.
var _ IVMUAnalyticsEvent = VMUAnalyticsEvent{}

// An interface definition for the [VMUAnalyticsEvent] class.
//
// # Methods
//
//   - [IVMUAnalyticsEvent.AddEnabledOptionValue]
//   - [IVMUAnalyticsEvent.ExitStatus]
//   - [IVMUAnalyticsEvent.SetExitStatus]
//   - [IVMUAnalyticsEvent.PopulateInfoFromGraph]
//   - [IVMUAnalyticsEvent.PopulateInfoFromTask]
//   - [IVMUAnalyticsEvent.Send]
type IVMUAnalyticsEvent interface {
	objectivec.IObject

	// Topic: Methods

	AddEnabledOptionValue(option objectivec.IObject, value objectivec.IObject)
	ExitStatus() int32
	SetExitStatus(value int32)
	PopulateInfoFromGraph(graph objectivec.IObject)
	PopulateInfoFromTask(task objectivec.IObject)
	Send()
}

// Init initializes the instance.
func (v VMUAnalyticsEvent) Init() VMUAnalyticsEvent {
	rv := objc.SendIfResponds[VMUAnalyticsEvent](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUAnalyticsEvent) Autorelease() VMUAnalyticsEvent {
	rv := objc.SendIfResponds[VMUAnalyticsEvent](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUAnalyticsEvent creates a new VMUAnalyticsEvent instance.
func NewVMUAnalyticsEvent() VMUAnalyticsEvent {
	class := getVMUAnalyticsEventClass()
	rv := objc.SendIfResponds[VMUAnalyticsEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VMUAnalyticsEvent) AddEnabledOptionValue(option objectivec.IObject, value objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addEnabledOption:value:"), option, value)
}
func (v VMUAnalyticsEvent) PopulateInfoFromGraph(graph objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("populateInfoFromGraph:"), graph)
}
func (v VMUAnalyticsEvent) PopulateInfoFromTask(task objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("populateInfoFromTask:"), task)
}
func (v VMUAnalyticsEvent) Send() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("send"))
}

func (v VMUAnalyticsEvent) ExitStatus() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("exitStatus"))
	return rv
}
func (v VMUAnalyticsEvent) SetExitStatus(value int32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setExitStatus:"), value)
}
