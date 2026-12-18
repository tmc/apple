// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZSmartMagnifyEvent] class.
var (
	_VZSmartMagnifyEventClass     VZSmartMagnifyEventClass
	_VZSmartMagnifyEventClassOnce sync.Once
)

func getVZSmartMagnifyEventClass() VZSmartMagnifyEventClass {
	_VZSmartMagnifyEventClassOnce.Do(func() {
		_VZSmartMagnifyEventClass = VZSmartMagnifyEventClass{class: objc.GetClass("_VZSmartMagnifyEvent")}
	})
	return _VZSmartMagnifyEventClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZSmartMagnifyEventClass returns the class object for _VZSmartMagnifyEvent.
func GetVZSmartMagnifyEventClass() VZSmartMagnifyEventClass {
	return getVZSmartMagnifyEventClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZSmartMagnifyEventClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZSmartMagnifyEventClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZSmartMagnifyEventClass) Alloc() VZSmartMagnifyEvent {
	rv := objc.SendIfResponds[VZSmartMagnifyEvent](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZSmartMagnifyEvent.InitWithEvent]
type VZSmartMagnifyEvent struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZSmartMagnifyEventFromID constructs a [VZSmartMagnifyEvent] from an objc.ID.
func VZSmartMagnifyEventFromID(id objc.ID) VZSmartMagnifyEvent {
	return VZSmartMagnifyEvent{objectivec.Object{ID: id}}
}

// Ensure VZSmartMagnifyEvent implements IVZSmartMagnifyEvent.
var _ IVZSmartMagnifyEvent = VZSmartMagnifyEvent{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZSmartMagnifyEvent] class.
//
// # Methods
//
//   - [IVZSmartMagnifyEvent.InitWithEvent]
type IVZSmartMagnifyEvent interface {
	objectivec.IObject

	// Topic: Methods

	InitWithEvent(event objectivec.IObject) VZSmartMagnifyEvent
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZSmartMagnifyEvent) Init() VZSmartMagnifyEvent {
	rv := objc.SendIfResponds[VZSmartMagnifyEvent](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZSmartMagnifyEvent) Autorelease() VZSmartMagnifyEvent {
	rv := objc.SendIfResponds[VZSmartMagnifyEvent](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZSmartMagnifyEvent creates a new VZSmartMagnifyEvent instance.
func NewVZSmartMagnifyEvent() VZSmartMagnifyEvent {
	class := getVZSmartMagnifyEventClass()
	rv := objc.SendIfResponds[VZSmartMagnifyEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZSmartMagnifyEventWithEvent(event objectivec.IObject) VZSmartMagnifyEvent {
	instance := getVZSmartMagnifyEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEvent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZSmartMagnifyEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEvent:"), event)
	return VZSmartMagnifyEventFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSmartMagnifyEvent) InitWithEvent(event objectivec.IObject) VZSmartMagnifyEvent {
	rv := objc.SendIfResponds[VZSmartMagnifyEvent](v.ID, objc.Sel("initWithEvent:"), event)
	return rv
}
