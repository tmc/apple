// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZMouseEvent] class.
var (
	_VZMouseEventClass     VZMouseEventClass
	_VZMouseEventClassOnce sync.Once
)

func getVZMouseEventClass() VZMouseEventClass {
	_VZMouseEventClassOnce.Do(func() {
		_VZMouseEventClass = VZMouseEventClass{class: objc.GetClass("_VZMouseEvent")}
	})
	return _VZMouseEventClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMouseEventClass returns the class object for _VZMouseEvent.
func GetVZMouseEventClass() VZMouseEventClass {
	return getVZMouseEventClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMouseEventClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMouseEventClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMouseEventClass) Alloc() VZMouseEvent {
	rv := objc.SendIfResponds[VZMouseEvent](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZMouseEvent.InitWithPressedButtonsDeltaXDeltaY]
type VZMouseEvent struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMouseEventFromID constructs a [VZMouseEvent] from an objc.ID.
func VZMouseEventFromID(id objc.ID) VZMouseEvent {
	return VZMouseEvent{objectivec.Object{ID: id}}
}

// Ensure VZMouseEvent implements IVZMouseEvent.
var _ IVZMouseEvent = VZMouseEvent{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMouseEvent] class.
//
// # Methods
//
//   - [IVZMouseEvent.InitWithPressedButtonsDeltaXDeltaY]
type IVZMouseEvent interface {
	objectivec.IObject

	// Topic: Methods

	InitWithPressedButtonsDeltaXDeltaY(buttons int64, x float64, y float64) VZMouseEvent
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMouseEvent) Init() VZMouseEvent {
	rv := objc.SendIfResponds[VZMouseEvent](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMouseEvent) Autorelease() VZMouseEvent {
	rv := objc.SendIfResponds[VZMouseEvent](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMouseEvent creates a new VZMouseEvent instance.
func NewVZMouseEvent() VZMouseEvent {
	class := getVZMouseEventClass()
	rv := objc.SendIfResponds[VZMouseEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZMouseEventWithPressedButtonsDeltaXDeltaY(buttons int64, x float64, y float64) VZMouseEvent {
	instance := getVZMouseEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPressedButtons:deltaX:deltaY:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZMouseEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPressedButtons:deltaX:deltaY:"), buttons, x, y)
	return VZMouseEventFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMouseEvent) InitWithPressedButtonsDeltaXDeltaY(buttons int64, x float64, y float64) VZMouseEvent {
	rv := objc.SendIfResponds[VZMouseEvent](v.ID, objc.Sel("initWithPressedButtons:deltaX:deltaY:"), buttons, x, y)
	return rv
}
