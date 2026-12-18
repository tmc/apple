// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZQuickLookEvent] class.
var (
	_VZQuickLookEventClass     VZQuickLookEventClass
	_VZQuickLookEventClassOnce sync.Once
)

func getVZQuickLookEventClass() VZQuickLookEventClass {
	_VZQuickLookEventClassOnce.Do(func() {
		_VZQuickLookEventClass = VZQuickLookEventClass{class: objc.GetClass("_VZQuickLookEvent")}
	})
	return _VZQuickLookEventClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZQuickLookEventClass returns the class object for _VZQuickLookEvent.
func GetVZQuickLookEventClass() VZQuickLookEventClass {
	return getVZQuickLookEventClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZQuickLookEventClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZQuickLookEventClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZQuickLookEventClass) Alloc() VZQuickLookEvent {
	rv := objc.SendIfResponds[VZQuickLookEvent](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZQuickLookEvent.InitWithEvent]
type VZQuickLookEvent struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZQuickLookEventFromID constructs a [VZQuickLookEvent] from an objc.ID.
func VZQuickLookEventFromID(id objc.ID) VZQuickLookEvent {
	return VZQuickLookEvent{objectivec.Object{ID: id}}
}

// Ensure VZQuickLookEvent implements IVZQuickLookEvent.
var _ IVZQuickLookEvent = VZQuickLookEvent{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZQuickLookEvent] class.
//
// # Methods
//
//   - [IVZQuickLookEvent.InitWithEvent]
type IVZQuickLookEvent interface {
	objectivec.IObject

	// Topic: Methods

	InitWithEvent(event objectivec.IObject) VZQuickLookEvent
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZQuickLookEvent) Init() VZQuickLookEvent {
	rv := objc.SendIfResponds[VZQuickLookEvent](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZQuickLookEvent) Autorelease() VZQuickLookEvent {
	rv := objc.SendIfResponds[VZQuickLookEvent](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZQuickLookEvent creates a new VZQuickLookEvent instance.
func NewVZQuickLookEvent() VZQuickLookEvent {
	class := getVZQuickLookEventClass()
	rv := objc.SendIfResponds[VZQuickLookEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZQuickLookEventWithEvent(event objectivec.IObject) VZQuickLookEvent {
	instance := getVZQuickLookEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEvent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZQuickLookEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEvent:"), event)
	return VZQuickLookEventFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZQuickLookEvent) InitWithEvent(event objectivec.IObject) VZQuickLookEvent {
	rv := objc.SendIfResponds[VZQuickLookEvent](v.ID, objc.Sel("initWithEvent:"), event)
	return rv
}
