// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZKeyEvent] class.
var (
	_VZKeyEventClass     VZKeyEventClass
	_VZKeyEventClassOnce sync.Once
)

func getVZKeyEventClass() VZKeyEventClass {
	_VZKeyEventClassOnce.Do(func() {
		_VZKeyEventClass = VZKeyEventClass{class: objc.GetClass("_VZKeyEvent")}
	})
	return _VZKeyEventClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZKeyEventClass returns the class object for _VZKeyEvent.
func GetVZKeyEventClass() VZKeyEventClass {
	return getVZKeyEventClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZKeyEventClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZKeyEventClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZKeyEventClass) Alloc() VZKeyEvent {
	rv := objc.SendIfResponds[VZKeyEvent](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZKeyEvent.KeyCode]
//   - [VZKeyEvent.Type]
//   - [VZKeyEvent.InitWithEvent]
//   - [VZKeyEvent.InitWithTypeKeyCode]
type VZKeyEvent struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZKeyEventFromID constructs a [VZKeyEvent] from an objc.ID.
func VZKeyEventFromID(id objc.ID) VZKeyEvent {
	return VZKeyEvent{objectivec.Object{ID: id}}
}

// Ensure VZKeyEvent implements IVZKeyEvent.
var _ IVZKeyEvent = VZKeyEvent{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZKeyEvent] class.
//
// # Methods
//
//   - [IVZKeyEvent.KeyCode]
//   - [IVZKeyEvent.Type]
//   - [IVZKeyEvent.InitWithEvent]
//   - [IVZKeyEvent.InitWithTypeKeyCode]
type IVZKeyEvent interface {
	objectivec.IObject

	// Topic: Methods

	KeyCode() uint16
	Type() int64
	InitWithEvent(event objectivec.IObject) VZKeyEvent
	InitWithTypeKeyCode(type_ int64, code uint16) VZKeyEvent
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZKeyEvent) Init() VZKeyEvent {
	rv := objc.SendIfResponds[VZKeyEvent](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZKeyEvent) Autorelease() VZKeyEvent {
	rv := objc.SendIfResponds[VZKeyEvent](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZKeyEvent creates a new VZKeyEvent instance.
func NewVZKeyEvent() VZKeyEvent {
	class := getVZKeyEventClass()
	rv := objc.SendIfResponds[VZKeyEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZKeyEventWithEvent(event objectivec.IObject) VZKeyEvent {
	instance := getVZKeyEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEvent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZKeyEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEvent:"), event)
	return VZKeyEventFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZKeyEventWithTypeKeyCode(type_ int64, code uint16) VZKeyEvent {
	instance := getVZKeyEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithType:keyCode:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZKeyEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:keyCode:"), type_, code)
	return VZKeyEventFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZKeyEvent) InitWithEvent(event objectivec.IObject) VZKeyEvent {
	rv := objc.SendIfResponds[VZKeyEvent](v.ID, objc.Sel("initWithEvent:"), event)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZKeyEvent) InitWithTypeKeyCode(type_ int64, code uint16) VZKeyEvent {
	rv := objc.SendIfResponds[VZKeyEvent](v.ID, objc.Sel("initWithType:keyCode:"), type_, code)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZKeyEvent) KeyCode() uint16 {
	rv := objc.SendIfResponds[uint16](v.ID, objc.Sel("keyCode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZKeyEvent) Type() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("type"))
	return rv
}
