// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZRotationEvent] class.
var (
	_VZRotationEventClass     VZRotationEventClass
	_VZRotationEventClassOnce sync.Once
)

func getVZRotationEventClass() VZRotationEventClass {
	_VZRotationEventClassOnce.Do(func() {
		_VZRotationEventClass = VZRotationEventClass{class: objc.GetClass("_VZRotationEvent")}
	})
	return _VZRotationEventClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZRotationEventClass returns the class object for _VZRotationEvent.
func GetVZRotationEventClass() VZRotationEventClass {
	return getVZRotationEventClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZRotationEventClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZRotationEventClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZRotationEventClass) Alloc() VZRotationEvent {
	rv := objc.SendIfResponds[VZRotationEvent](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZRotationEvent.Phase]
//   - [VZRotationEvent.Rotation]
//   - [VZRotationEvent.InitWithEvent]
//   - [VZRotationEvent.InitWithRotationPhase]
type VZRotationEvent struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZRotationEventFromID constructs a [VZRotationEvent] from an objc.ID.
func VZRotationEventFromID(id objc.ID) VZRotationEvent {
	return VZRotationEvent{objectivec.Object{ID: id}}
}

// Ensure VZRotationEvent implements IVZRotationEvent.
var _ IVZRotationEvent = VZRotationEvent{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZRotationEvent] class.
//
// # Methods
//
//   - [IVZRotationEvent.Phase]
//   - [IVZRotationEvent.Rotation]
//   - [IVZRotationEvent.InitWithEvent]
//   - [IVZRotationEvent.InitWithRotationPhase]
type IVZRotationEvent interface {
	objectivec.IObject

	// Topic: Methods

	Phase() uint64
	Rotation() float64
	InitWithEvent(event objectivec.IObject) VZRotationEvent
	InitWithRotationPhase(rotation float64, phase uint64) VZRotationEvent
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZRotationEvent) Init() VZRotationEvent {
	rv := objc.SendIfResponds[VZRotationEvent](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZRotationEvent) Autorelease() VZRotationEvent {
	rv := objc.SendIfResponds[VZRotationEvent](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZRotationEvent creates a new VZRotationEvent instance.
func NewVZRotationEvent() VZRotationEvent {
	class := getVZRotationEventClass()
	rv := objc.SendIfResponds[VZRotationEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZRotationEventWithEvent(event objectivec.IObject) VZRotationEvent {
	instance := getVZRotationEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEvent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZRotationEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEvent:"), event)
	return VZRotationEventFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZRotationEventWithRotationPhase(rotation float64, phase uint64) VZRotationEvent {
	instance := getVZRotationEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRotation:phase:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZRotationEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRotation:phase:"), rotation, phase)
	return VZRotationEventFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZRotationEvent) InitWithEvent(event objectivec.IObject) VZRotationEvent {
	rv := objc.SendIfResponds[VZRotationEvent](v.ID, objc.Sel("initWithEvent:"), event)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZRotationEvent) InitWithRotationPhase(rotation float64, phase uint64) VZRotationEvent {
	rv := objc.SendIfResponds[VZRotationEvent](v.ID, objc.Sel("initWithRotation:phase:"), rotation, phase)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZRotationEvent) Phase() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("phase"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZRotationEvent) Rotation() float64 {
	rv := objc.SendIfResponds[float64](v.ID, objc.Sel("rotation"))
	return rv
}
