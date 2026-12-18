// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTProcessControlBackgroundFetchEvent] class.
var (
	_DTProcessControlBackgroundFetchEventClass     DTProcessControlBackgroundFetchEventClass
	_DTProcessControlBackgroundFetchEventClassOnce sync.Once
)

func getDTProcessControlBackgroundFetchEventClass() DTProcessControlBackgroundFetchEventClass {
	_DTProcessControlBackgroundFetchEventClassOnce.Do(func() {
		_DTProcessControlBackgroundFetchEventClass = DTProcessControlBackgroundFetchEventClass{class: objc.GetClass("DTProcessControlBackgroundFetchEvent")}
	})
	return _DTProcessControlBackgroundFetchEventClass
}

// GetDTProcessControlBackgroundFetchEventClass returns the class object for DTProcessControlBackgroundFetchEvent.
func GetDTProcessControlBackgroundFetchEventClass() DTProcessControlBackgroundFetchEventClass {
	return getDTProcessControlBackgroundFetchEventClass()
}

type DTProcessControlBackgroundFetchEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTProcessControlBackgroundFetchEventClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTProcessControlBackgroundFetchEventClass) Alloc() DTProcessControlBackgroundFetchEvent {
	rv := objc.SendIfResponds[DTProcessControlBackgroundFetchEvent](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTProcessControlBackgroundFetchEvent struct {
	DTProcessControlEvent
}

// DTProcessControlBackgroundFetchEventFromID constructs a [DTProcessControlBackgroundFetchEvent] from an objc.ID.
func DTProcessControlBackgroundFetchEventFromID(id objc.ID) DTProcessControlBackgroundFetchEvent {
	return DTProcessControlBackgroundFetchEvent{DTProcessControlEvent: DTProcessControlEventFromID(id)}
}

// Ensure DTProcessControlBackgroundFetchEvent implements IDTProcessControlBackgroundFetchEvent.
var _ IDTProcessControlBackgroundFetchEvent = DTProcessControlBackgroundFetchEvent{}

// An interface definition for the [DTProcessControlBackgroundFetchEvent] class.
type IDTProcessControlBackgroundFetchEvent interface {
	IDTProcessControlEvent
}

// Init initializes the instance.
func (d DTProcessControlBackgroundFetchEvent) Init() DTProcessControlBackgroundFetchEvent {
	rv := objc.SendIfResponds[DTProcessControlBackgroundFetchEvent](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTProcessControlBackgroundFetchEvent) Autorelease() DTProcessControlBackgroundFetchEvent {
	rv := objc.SendIfResponds[DTProcessControlBackgroundFetchEvent](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTProcessControlBackgroundFetchEvent creates a new DTProcessControlBackgroundFetchEvent instance.
func NewDTProcessControlBackgroundFetchEvent() DTProcessControlBackgroundFetchEvent {
	class := getDTProcessControlBackgroundFetchEventClass()
	rv := objc.SendIfResponds[DTProcessControlBackgroundFetchEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTProcessControlBackgroundFetchEventWithCoder(coder objectivec.IObject) DTProcessControlBackgroundFetchEvent {
	instance := getDTProcessControlBackgroundFetchEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTProcessControlBackgroundFetchEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DTProcessControlBackgroundFetchEventFromID(rv)
}
