// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZMultiTouchEvent] class.
var (
	_VZMultiTouchEventClass     VZMultiTouchEventClass
	_VZMultiTouchEventClassOnce sync.Once
)

func getVZMultiTouchEventClass() VZMultiTouchEventClass {
	_VZMultiTouchEventClassOnce.Do(func() {
		_VZMultiTouchEventClass = VZMultiTouchEventClass{class: objc.GetClass("_VZMultiTouchEvent")}
	})
	return _VZMultiTouchEventClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMultiTouchEventClass returns the class object for _VZMultiTouchEvent.
func GetVZMultiTouchEventClass() VZMultiTouchEventClass {
	return getVZMultiTouchEventClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMultiTouchEventClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMultiTouchEventClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMultiTouchEventClass) Alloc() VZMultiTouchEvent {
	rv := objc.SendIfResponds[VZMultiTouchEvent](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZMultiTouchEvent.Touches]
//   - [VZMultiTouchEvent.InitWithEventView]
//   - [VZMultiTouchEvent.InitWithTouches]
type VZMultiTouchEvent struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMultiTouchEventFromID constructs a [VZMultiTouchEvent] from an objc.ID.
func VZMultiTouchEventFromID(id objc.ID) VZMultiTouchEvent {
	return VZMultiTouchEvent{objectivec.Object{ID: id}}
}

// Ensure VZMultiTouchEvent implements IVZMultiTouchEvent.
var _ IVZMultiTouchEvent = VZMultiTouchEvent{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMultiTouchEvent] class.
//
// # Methods
//
//   - [IVZMultiTouchEvent.Touches]
//   - [IVZMultiTouchEvent.InitWithEventView]
//   - [IVZMultiTouchEvent.InitWithTouches]
type IVZMultiTouchEvent interface {
	objectivec.IObject

	// Topic: Methods

	Touches() foundation.INSSet
	InitWithEventView(event objectivec.IObject, view objectivec.IObject) VZMultiTouchEvent
	InitWithTouches(touches objectivec.IObject) VZMultiTouchEvent
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMultiTouchEvent) Init() VZMultiTouchEvent {
	rv := objc.SendIfResponds[VZMultiTouchEvent](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMultiTouchEvent) Autorelease() VZMultiTouchEvent {
	rv := objc.SendIfResponds[VZMultiTouchEvent](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMultiTouchEvent creates a new VZMultiTouchEvent instance.
func NewVZMultiTouchEvent() VZMultiTouchEvent {
	class := getVZMultiTouchEventClass()
	rv := objc.SendIfResponds[VZMultiTouchEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZMultiTouchEventWithEventView(event objectivec.IObject, view objectivec.IObject) VZMultiTouchEvent {
	instance := getVZMultiTouchEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEvent:view:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZMultiTouchEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEvent:view:"), event, view)
	return VZMultiTouchEventFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZMultiTouchEventWithTouches(touches objectivec.IObject) VZMultiTouchEvent {
	instance := getVZMultiTouchEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTouches:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZMultiTouchEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTouches:"), touches)
	return VZMultiTouchEventFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMultiTouchEvent) InitWithEventView(event objectivec.IObject, view objectivec.IObject) VZMultiTouchEvent {
	rv := objc.SendIfResponds[VZMultiTouchEvent](v.ID, objc.Sel("initWithEvent:view:"), event, view)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMultiTouchEvent) InitWithTouches(touches objectivec.IObject) VZMultiTouchEvent {
	rv := objc.SendIfResponds[VZMultiTouchEvent](v.ID, objc.Sel("initWithTouches:"), touches)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMultiTouchEvent) Touches() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("touches"))
	return foundation.NSSetFromID(objc.ID(rv))
}
