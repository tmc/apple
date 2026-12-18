// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZScreenCoordinatePointerEvent] class.
var (
	_VZScreenCoordinatePointerEventClass     VZScreenCoordinatePointerEventClass
	_VZScreenCoordinatePointerEventClassOnce sync.Once
)

func getVZScreenCoordinatePointerEventClass() VZScreenCoordinatePointerEventClass {
	_VZScreenCoordinatePointerEventClassOnce.Do(func() {
		_VZScreenCoordinatePointerEventClass = VZScreenCoordinatePointerEventClass{class: objc.GetClass("_VZScreenCoordinatePointerEvent")}
	})
	return _VZScreenCoordinatePointerEventClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZScreenCoordinatePointerEventClass returns the class object for _VZScreenCoordinatePointerEvent.
func GetVZScreenCoordinatePointerEventClass() VZScreenCoordinatePointerEventClass {
	return getVZScreenCoordinatePointerEventClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZScreenCoordinatePointerEventClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZScreenCoordinatePointerEventClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZScreenCoordinatePointerEventClass) Alloc() VZScreenCoordinatePointerEvent {
	rv := objc.SendIfResponds[VZScreenCoordinatePointerEvent](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZScreenCoordinatePointerEvent.Location]
//   - [VZScreenCoordinatePointerEvent.PressedButtons]
//   - [VZScreenCoordinatePointerEvent.InitWithEventView]
//   - [VZScreenCoordinatePointerEvent.InitWithLocationPressedButtons]
type VZScreenCoordinatePointerEvent struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZScreenCoordinatePointerEventFromID constructs a [VZScreenCoordinatePointerEvent] from an objc.ID.
func VZScreenCoordinatePointerEventFromID(id objc.ID) VZScreenCoordinatePointerEvent {
	return VZScreenCoordinatePointerEvent{objectivec.Object{ID: id}}
}

// Ensure VZScreenCoordinatePointerEvent implements IVZScreenCoordinatePointerEvent.
var _ IVZScreenCoordinatePointerEvent = VZScreenCoordinatePointerEvent{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZScreenCoordinatePointerEvent] class.
//
// # Methods
//
//   - [IVZScreenCoordinatePointerEvent.Location]
//   - [IVZScreenCoordinatePointerEvent.PressedButtons]
//   - [IVZScreenCoordinatePointerEvent.InitWithEventView]
//   - [IVZScreenCoordinatePointerEvent.InitWithLocationPressedButtons]
type IVZScreenCoordinatePointerEvent interface {
	objectivec.IObject

	// Topic: Methods

	Location() corefoundation.CGPoint
	PressedButtons() int64
	InitWithEventView(event objectivec.IObject, view objectivec.IObject) VZScreenCoordinatePointerEvent
	InitWithLocationPressedButtons(location corefoundation.CGPoint, buttons int64) VZScreenCoordinatePointerEvent
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZScreenCoordinatePointerEvent) Init() VZScreenCoordinatePointerEvent {
	rv := objc.SendIfResponds[VZScreenCoordinatePointerEvent](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZScreenCoordinatePointerEvent) Autorelease() VZScreenCoordinatePointerEvent {
	rv := objc.SendIfResponds[VZScreenCoordinatePointerEvent](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZScreenCoordinatePointerEvent creates a new VZScreenCoordinatePointerEvent instance.
func NewVZScreenCoordinatePointerEvent() VZScreenCoordinatePointerEvent {
	class := getVZScreenCoordinatePointerEventClass()
	rv := objc.SendIfResponds[VZScreenCoordinatePointerEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZScreenCoordinatePointerEventWithEventView(event objectivec.IObject, view objectivec.IObject) VZScreenCoordinatePointerEvent {
	instance := getVZScreenCoordinatePointerEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEvent:view:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZScreenCoordinatePointerEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEvent:view:"), event, view)
	return VZScreenCoordinatePointerEventFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZScreenCoordinatePointerEventWithLocationPressedButtons(location corefoundation.CGPoint, buttons int64) VZScreenCoordinatePointerEvent {
	instance := getVZScreenCoordinatePointerEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLocation:pressedButtons:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZScreenCoordinatePointerEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLocation:pressedButtons:"), location, buttons)
	return VZScreenCoordinatePointerEventFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZScreenCoordinatePointerEvent) InitWithEventView(event objectivec.IObject, view objectivec.IObject) VZScreenCoordinatePointerEvent {
	rv := objc.SendIfResponds[VZScreenCoordinatePointerEvent](v.ID, objc.Sel("initWithEvent:view:"), event, view)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZScreenCoordinatePointerEvent) InitWithLocationPressedButtons(location corefoundation.CGPoint, buttons int64) VZScreenCoordinatePointerEvent {
	rv := objc.SendIfResponds[VZScreenCoordinatePointerEvent](v.ID, objc.Sel("initWithLocation:pressedButtons:"), location, buttons)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZScreenCoordinatePointerEvent) Location() corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](v.ID, objc.Sel("location"))
	return corefoundation.CGPoint(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZScreenCoordinatePointerEvent) PressedButtons() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("pressedButtons"))
	return rv
}
