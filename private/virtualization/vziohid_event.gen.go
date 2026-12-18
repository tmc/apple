// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZIOHIDEvent] class.
var (
	_VZIOHIDEventClass     VZIOHIDEventClass
	_VZIOHIDEventClassOnce sync.Once
)

func getVZIOHIDEventClass() VZIOHIDEventClass {
	_VZIOHIDEventClassOnce.Do(func() {
		_VZIOHIDEventClass = VZIOHIDEventClass{class: objc.GetClass("_VZIOHIDEvent")}
	})
	return _VZIOHIDEventClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZIOHIDEventClass returns the class object for _VZIOHIDEvent.
func GetVZIOHIDEventClass() VZIOHIDEventClass {
	return getVZIOHIDEventClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZIOHIDEventClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZIOHIDEventClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZIOHIDEventClass) Alloc() VZIOHIDEvent {
	rv := objc.SendIfResponds[VZIOHIDEvent](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZIOHIDEvent.Event]
//   - [VZIOHIDEvent.InitWithIOHIDEvent]
type VZIOHIDEvent struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZIOHIDEventFromID constructs a [VZIOHIDEvent] from an objc.ID.
func VZIOHIDEventFromID(id objc.ID) VZIOHIDEvent {
	return VZIOHIDEvent{objectivec.Object{ID: id}}
}

// Ensure VZIOHIDEvent implements IVZIOHIDEvent.
var _ IVZIOHIDEvent = VZIOHIDEvent{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZIOHIDEvent] class.
//
// # Methods
//
//   - [IVZIOHIDEvent.Event]
//   - [IVZIOHIDEvent.InitWithIOHIDEvent]
type IVZIOHIDEvent interface {
	objectivec.IObject

	// Topic: Methods

	Event() unsafe.Pointer
	InitWithIOHIDEvent(iOHIDEvent unsafe.Pointer) VZIOHIDEvent
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZIOHIDEvent) Init() VZIOHIDEvent {
	rv := objc.SendIfResponds[VZIOHIDEvent](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZIOHIDEvent) Autorelease() VZIOHIDEvent {
	rv := objc.SendIfResponds[VZIOHIDEvent](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZIOHIDEvent creates a new VZIOHIDEvent instance.
func NewVZIOHIDEvent() VZIOHIDEvent {
	class := getVZIOHIDEventClass()
	rv := objc.SendIfResponds[VZIOHIDEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZIOHIDEventWithIOHIDEvent(iOHIDEvent unsafe.Pointer) VZIOHIDEvent {
	instance := getVZIOHIDEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIOHIDEvent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZIOHIDEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIOHIDEvent:"), iOHIDEvent)
	return VZIOHIDEventFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOHIDEvent) InitWithIOHIDEvent(iOHIDEvent unsafe.Pointer) VZIOHIDEvent {
	rv := objc.SendIfResponds[VZIOHIDEvent](v.ID, objc.Sel("initWithIOHIDEvent:"), iOHIDEvent)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOHIDEvent) Event() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("event"))
	return rv
}
