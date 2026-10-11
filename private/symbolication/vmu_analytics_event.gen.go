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
//   - [VMUAnalyticsEvent.Send]
//   - [VMUAnalyticsEvent.AddEnabledOptionValue]
//   - [VMUAnalyticsEvent.PopulateInfoFromGraph]
//   - [VMUAnalyticsEvent.PopulateInfoFromTask]
//   - [VMUAnalyticsEvent.ExitStatus]
//   - [VMUAnalyticsEvent.SetExitStatus]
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
//   - [IVMUAnalyticsEvent.Send]
//   - [IVMUAnalyticsEvent.AddEnabledOptionValue]
//   - [IVMUAnalyticsEvent.PopulateInfoFromGraph]
//   - [IVMUAnalyticsEvent.PopulateInfoFromTask]
//   - [IVMUAnalyticsEvent.ExitStatus]
//   - [IVMUAnalyticsEvent.SetExitStatus]
type IVMUAnalyticsEvent interface {
	objectivec.IObject

	// Topic: Methods

	Send()
	AddEnabledOptionValue(option objectivec.IObject, value objectivec.IObject)
	PopulateInfoFromGraph(graph objectivec.IObject)
	PopulateInfoFromTask(task objectivec.IObject)
	ExitStatus() int
	SetExitStatus(value int)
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

func (v VMUAnalyticsEvent) Send() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("send"))
}
func (v VMUAnalyticsEvent) AddEnabledOptionValue(option objectivec.IObject, value objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addEnabledOption:value:"), option, value)
}
func (v VMUAnalyticsEvent) PopulateInfoFromGraph(graph objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("populateInfoFromGraph:"), graph)
}
func (v VMUAnalyticsEvent) PopulateInfoFromTask(task objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("populateInfoFromTask:"), task)
}

func (v VMUAnalyticsEvent) ExitStatus() int {
	rv := objc.SendIfResponds[int](v.ID, objc.Sel("exitStatus"))
	return rv
}
func (v VMUAnalyticsEvent) SetExitStatus(value int) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setExitStatus:"), value)
}
