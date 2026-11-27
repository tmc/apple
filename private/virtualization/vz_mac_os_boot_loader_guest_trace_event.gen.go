// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZMacOSBootLoaderGuestTraceEvent] class.
var (
	_VZMacOSBootLoaderGuestTraceEventClass     VZMacOSBootLoaderGuestTraceEventClass
	_VZMacOSBootLoaderGuestTraceEventClassOnce sync.Once
)

func getVZMacOSBootLoaderGuestTraceEventClass() VZMacOSBootLoaderGuestTraceEventClass {
	_VZMacOSBootLoaderGuestTraceEventClassOnce.Do(func() {
		_VZMacOSBootLoaderGuestTraceEventClass = VZMacOSBootLoaderGuestTraceEventClass{class: objc.GetClass("_VZMacOSBootLoaderGuestTraceEvent")}
	})
	return _VZMacOSBootLoaderGuestTraceEventClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacOSBootLoaderGuestTraceEventClass returns the class object for _VZMacOSBootLoaderGuestTraceEvent.
func GetVZMacOSBootLoaderGuestTraceEventClass() VZMacOSBootLoaderGuestTraceEventClass {
	return getVZMacOSBootLoaderGuestTraceEventClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacOSBootLoaderGuestTraceEventClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacOSBootLoaderGuestTraceEventClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMacOSBootLoaderGuestTraceEventClass) Alloc() VZMacOSBootLoaderGuestTraceEvent {
	rv := objc.SendIfResponds[VZMacOSBootLoaderGuestTraceEvent](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZMacOSBootLoaderGuestTraceEvent.Data0]
//   - [VZMacOSBootLoaderGuestTraceEvent.Data1]
//   - [VZMacOSBootLoaderGuestTraceEvent.Data2]
//   - [VZMacOSBootLoaderGuestTraceEvent.Status]
type VZMacOSBootLoaderGuestTraceEvent struct {
	VZGuestTraceEvent
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacOSBootLoaderGuestTraceEventFromID constructs a [VZMacOSBootLoaderGuestTraceEvent] from an objc.ID.
func VZMacOSBootLoaderGuestTraceEventFromID(id objc.ID) VZMacOSBootLoaderGuestTraceEvent {
	return VZMacOSBootLoaderGuestTraceEvent{VZGuestTraceEvent: VZGuestTraceEventFromID(id)}
}

// Ensure VZMacOSBootLoaderGuestTraceEvent implements IVZMacOSBootLoaderGuestTraceEvent.
var _ IVZMacOSBootLoaderGuestTraceEvent = VZMacOSBootLoaderGuestTraceEvent{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMacOSBootLoaderGuestTraceEvent] class.
//
// # Methods
//
//   - [IVZMacOSBootLoaderGuestTraceEvent.Data0]
//   - [IVZMacOSBootLoaderGuestTraceEvent.Data1]
//   - [IVZMacOSBootLoaderGuestTraceEvent.Data2]
//   - [IVZMacOSBootLoaderGuestTraceEvent.Status]
type IVZMacOSBootLoaderGuestTraceEvent interface {
	IVZGuestTraceEvent

	// Topic: Methods

	Data0() uint32
	Data1() uint32
	Data2() uint32
	Status() uint32
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMacOSBootLoaderGuestTraceEvent) Init() VZMacOSBootLoaderGuestTraceEvent {
	rv := objc.SendIfResponds[VZMacOSBootLoaderGuestTraceEvent](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMacOSBootLoaderGuestTraceEvent) Autorelease() VZMacOSBootLoaderGuestTraceEvent {
	rv := objc.SendIfResponds[VZMacOSBootLoaderGuestTraceEvent](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMacOSBootLoaderGuestTraceEvent creates a new VZMacOSBootLoaderGuestTraceEvent instance.
func NewVZMacOSBootLoaderGuestTraceEvent() VZMacOSBootLoaderGuestTraceEvent {
	class := getVZMacOSBootLoaderGuestTraceEventClass()
	rv := objc.SendIfResponds[VZMacOSBootLoaderGuestTraceEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacOSBootLoaderGuestTraceEvent) Data0() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("data0"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacOSBootLoaderGuestTraceEvent) Data1() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("data1"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacOSBootLoaderGuestTraceEvent) Data2() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("data2"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacOSBootLoaderGuestTraceEvent) Status() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("status"))
	return rv
}
