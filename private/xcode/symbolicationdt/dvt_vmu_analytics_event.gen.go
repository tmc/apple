// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUAnalyticsEvent] class.
var (
	_DvtVMUAnalyticsEventClass     DvtVMUAnalyticsEventClass
	_DvtVMUAnalyticsEventClassOnce sync.Once
)

func getDvtVMUAnalyticsEventClass() DvtVMUAnalyticsEventClass {
	_DvtVMUAnalyticsEventClassOnce.Do(func() {
		_DvtVMUAnalyticsEventClass = DvtVMUAnalyticsEventClass{class: objc.GetClass("DVT_VMUAnalyticsEvent")}
	})
	return _DvtVMUAnalyticsEventClass
}

// GetDvtVMUAnalyticsEventClass returns the class object for DVT_VMUAnalyticsEvent.
func GetDvtVMUAnalyticsEventClass() DvtVMUAnalyticsEventClass {
	return getDvtVMUAnalyticsEventClass()
}

type DvtVMUAnalyticsEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUAnalyticsEventClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUAnalyticsEventClass) Alloc() DvtVMUAnalyticsEvent {
	rv := objc.SendIfResponds[DvtVMUAnalyticsEvent](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUAnalyticsEvent.PopulateInfoFromTask]
//   - [DvtVMUAnalyticsEvent.PopulateInfoFromGraph]
//   - [DvtVMUAnalyticsEvent.AddEnabledOptionValue]
//   - [DvtVMUAnalyticsEvent.Send]
//   - [DvtVMUAnalyticsEvent.ExitStatus]
//   - [DvtVMUAnalyticsEvent.SetExitStatus]
type DvtVMUAnalyticsEvent struct {
	objectivec.Object
}

// DvtVMUAnalyticsEventFromID constructs a [DvtVMUAnalyticsEvent] from an objc.ID.
func DvtVMUAnalyticsEventFromID(id objc.ID) DvtVMUAnalyticsEvent {
	return DvtVMUAnalyticsEvent{objectivec.Object{ID: id}}
}

// DVT_VMUAnalyticsEventFromID is an alias for [DvtVMUAnalyticsEventFromID] for cross-framework compatibility.
func DVT_VMUAnalyticsEventFromID(id objc.ID) DvtVMUAnalyticsEvent {
	return DvtVMUAnalyticsEventFromID(id)
}

// Ensure DvtVMUAnalyticsEvent implements IDvtVMUAnalyticsEvent.
var _ IDvtVMUAnalyticsEvent = DvtVMUAnalyticsEvent{}

// An interface definition for the [DvtVMUAnalyticsEvent] class.
//
// # Methods
//
//   - [IDvtVMUAnalyticsEvent.PopulateInfoFromTask]
//   - [IDvtVMUAnalyticsEvent.PopulateInfoFromGraph]
//   - [IDvtVMUAnalyticsEvent.AddEnabledOptionValue]
//   - [IDvtVMUAnalyticsEvent.Send]
//   - [IDvtVMUAnalyticsEvent.ExitStatus]
//   - [IDvtVMUAnalyticsEvent.SetExitStatus]
type IDvtVMUAnalyticsEvent interface {
	objectivec.IObject

	// Topic: Methods

	PopulateInfoFromTask(task objectivec.IObject)
	PopulateInfoFromGraph(graph objectivec.IObject)
	AddEnabledOptionValue(option objectivec.IObject, value objectivec.IObject)
	Send()
	ExitStatus() int
	SetExitStatus(value int)
}

// Init initializes the instance.
func (d DvtVMUAnalyticsEvent) Init() DvtVMUAnalyticsEvent {
	rv := objc.SendIfResponds[DvtVMUAnalyticsEvent](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUAnalyticsEvent) Autorelease() DvtVMUAnalyticsEvent {
	rv := objc.SendIfResponds[DvtVMUAnalyticsEvent](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUAnalyticsEvent creates a new DvtVMUAnalyticsEvent instance.
func NewDvtVMUAnalyticsEvent() DvtVMUAnalyticsEvent {
	class := getDvtVMUAnalyticsEventClass()
	rv := objc.SendIfResponds[DvtVMUAnalyticsEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DvtVMUAnalyticsEvent) PopulateInfoFromTask(task objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("populateInfoFromTask:"), task)
}
func (d DvtVMUAnalyticsEvent) PopulateInfoFromGraph(graph objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("populateInfoFromGraph:"), graph)
}
func (d DvtVMUAnalyticsEvent) AddEnabledOptionValue(option objectivec.IObject, value objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addEnabledOption:value:"), option, value)
}
func (d DvtVMUAnalyticsEvent) Send() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("send"))
}

func (d DvtVMUAnalyticsEvent) ExitStatus() int {
	rv := objc.SendIfResponds[int](d.ID, objc.Sel("exitStatus"))
	return rv
}
func (d DvtVMUAnalyticsEvent) SetExitStatus(value int) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setExitStatus:"), value)
}
