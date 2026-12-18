// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTProcessControlEvent] class.
var (
	_DTProcessControlEventClass     DTProcessControlEventClass
	_DTProcessControlEventClassOnce sync.Once
)

func getDTProcessControlEventClass() DTProcessControlEventClass {
	_DTProcessControlEventClassOnce.Do(func() {
		_DTProcessControlEventClass = DTProcessControlEventClass{class: objc.GetClass("DTProcessControlEvent")}
	})
	return _DTProcessControlEventClass
}

// GetDTProcessControlEventClass returns the class object for DTProcessControlEvent.
func GetDTProcessControlEventClass() DTProcessControlEventClass {
	return getDTProcessControlEventClass()
}

type DTProcessControlEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTProcessControlEventClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTProcessControlEventClass) Alloc() DTProcessControlEvent {
	rv := objc.SendIfResponds[DTProcessControlEvent](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTProcessControlEvent.EncodeWithCoder]
//   - [DTProcessControlEvent.InitWithCoder]
type DTProcessControlEvent struct {
	objectivec.Object
}

// DTProcessControlEventFromID constructs a [DTProcessControlEvent] from an objc.ID.
func DTProcessControlEventFromID(id objc.ID) DTProcessControlEvent {
	return DTProcessControlEvent{objectivec.Object{ID: id}}
}

// Ensure DTProcessControlEvent implements IDTProcessControlEvent.
var _ IDTProcessControlEvent = DTProcessControlEvent{}

// An interface definition for the [DTProcessControlEvent] class.
//
// # Methods
//
//   - [IDTProcessControlEvent.EncodeWithCoder]
//   - [IDTProcessControlEvent.InitWithCoder]
type IDTProcessControlEvent interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	InitWithCoder(coder foundation.INSCoder) DTProcessControlEvent
}

// Init initializes the instance.
func (d DTProcessControlEvent) Init() DTProcessControlEvent {
	rv := objc.SendIfResponds[DTProcessControlEvent](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTProcessControlEvent) Autorelease() DTProcessControlEvent {
	rv := objc.SendIfResponds[DTProcessControlEvent](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTProcessControlEvent creates a new DTProcessControlEvent instance.
func NewDTProcessControlEvent() DTProcessControlEvent {
	class := getDTProcessControlEventClass()
	rv := objc.SendIfResponds[DTProcessControlEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTProcessControlEventWithCoder(coder objectivec.IObject) DTProcessControlEvent {
	instance := getDTProcessControlEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTProcessControlEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DTProcessControlEventFromID(rv)
}

func (d DTProcessControlEvent) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DTProcessControlEvent) InitWithCoder(coder foundation.INSCoder) DTProcessControlEvent {
	rv := objc.SendIfResponds[DTProcessControlEvent](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DTProcessControlEventClass DTProcessControlEventClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DTProcessControlEventClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
