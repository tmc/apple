// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZMagnifyEvent] class.
var (
	_VZMagnifyEventClass     VZMagnifyEventClass
	_VZMagnifyEventClassOnce sync.Once
)

func getVZMagnifyEventClass() VZMagnifyEventClass {
	_VZMagnifyEventClassOnce.Do(func() {
		_VZMagnifyEventClass = VZMagnifyEventClass{class: objc.GetClass("_VZMagnifyEvent")}
	})
	return _VZMagnifyEventClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMagnifyEventClass returns the class object for _VZMagnifyEvent.
func GetVZMagnifyEventClass() VZMagnifyEventClass {
	return getVZMagnifyEventClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMagnifyEventClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMagnifyEventClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMagnifyEventClass) Alloc() VZMagnifyEvent {
	rv := objc.SendIfResponds[VZMagnifyEvent](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZMagnifyEvent.Magnification]
//   - [VZMagnifyEvent.Phase]
//   - [VZMagnifyEvent.InitWithEvent]
//   - [VZMagnifyEvent.InitWithMagnificationPhase]
type VZMagnifyEvent struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMagnifyEventFromID constructs a [VZMagnifyEvent] from an objc.ID.
func VZMagnifyEventFromID(id objc.ID) VZMagnifyEvent {
	return VZMagnifyEvent{objectivec.Object{ID: id}}
}

// Ensure VZMagnifyEvent implements IVZMagnifyEvent.
var _ IVZMagnifyEvent = VZMagnifyEvent{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMagnifyEvent] class.
//
// # Methods
//
//   - [IVZMagnifyEvent.Magnification]
//   - [IVZMagnifyEvent.Phase]
//   - [IVZMagnifyEvent.InitWithEvent]
//   - [IVZMagnifyEvent.InitWithMagnificationPhase]
type IVZMagnifyEvent interface {
	objectivec.IObject

	// Topic: Methods

	Magnification() float64
	Phase() uint64
	InitWithEvent(event objectivec.IObject) VZMagnifyEvent
	InitWithMagnificationPhase(magnification float64, phase uint64) VZMagnifyEvent
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMagnifyEvent) Init() VZMagnifyEvent {
	rv := objc.SendIfResponds[VZMagnifyEvent](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMagnifyEvent) Autorelease() VZMagnifyEvent {
	rv := objc.SendIfResponds[VZMagnifyEvent](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMagnifyEvent creates a new VZMagnifyEvent instance.
func NewVZMagnifyEvent() VZMagnifyEvent {
	class := getVZMagnifyEventClass()
	rv := objc.SendIfResponds[VZMagnifyEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZMagnifyEventWithEvent(event objectivec.IObject) VZMagnifyEvent {
	instance := getVZMagnifyEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEvent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZMagnifyEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEvent:"), event)
	return VZMagnifyEventFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZMagnifyEventWithMagnificationPhase(magnification float64, phase uint64) VZMagnifyEvent {
	instance := getVZMagnifyEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMagnification:phase:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZMagnifyEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMagnification:phase:"), magnification, phase)
	return VZMagnifyEventFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMagnifyEvent) InitWithEvent(event objectivec.IObject) VZMagnifyEvent {
	rv := objc.SendIfResponds[VZMagnifyEvent](v.ID, objc.Sel("initWithEvent:"), event)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMagnifyEvent) InitWithMagnificationPhase(magnification float64, phase uint64) VZMagnifyEvent {
	rv := objc.SendIfResponds[VZMagnifyEvent](v.ID, objc.Sel("initWithMagnification:phase:"), magnification, phase)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMagnifyEvent) Magnification() float64 {
	rv := objc.SendIfResponds[float64](v.ID, objc.Sel("magnification"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMagnifyEvent) Phase() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("phase"))
	return rv
}
