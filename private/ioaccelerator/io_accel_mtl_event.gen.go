// Code generated from Apple documentation for ioaccelerator. DO NOT EDIT.

package ioaccelerator

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [IOAccelMTLEvent] class.
var (
	_IOAccelMTLEventClass     IOAccelMTLEventClass
	_IOAccelMTLEventClassOnce sync.Once
)

func getIOAccelMTLEventClass() IOAccelMTLEventClass {
	_IOAccelMTLEventClassOnce.Do(func() {
		_IOAccelMTLEventClass = IOAccelMTLEventClass{class: objc.GetClass("IOAccelMTLEvent")}
	})
	return _IOAccelMTLEventClass
}

// GetIOAccelMTLEventClass returns the class object for IOAccelMTLEvent.
func GetIOAccelMTLEventClass() IOAccelMTLEventClass {
	return getIOAccelMTLEventClass()
}

type IOAccelMTLEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ic IOAccelMTLEventClass) Class() objc.Class {
	return ic.class
}

// Alloc allocates memory for a new instance of the class.
func (ic IOAccelMTLEventClass) Alloc() IOAccelMTLEvent {
	rv := objc.SendIfResponds[IOAccelMTLEvent](objc.ID(ic.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [IOAccelMTLEvent.EncodeKernelSignalEventCommandArgsValue]
//   - [IOAccelMTLEvent.EncodeKernelWaitEventCommandArgs]
//   - [IOAccelMTLEvent.EncodeKernelWaitEventCommandArgsValue]
//   - [IOAccelMTLEvent.EncodeKernelWaitEventCommandArgsValueTimeout]
//   - [IOAccelMTLEvent.SupportsRollback]
//   - [IOAccelMTLEvent.InitWithShared]
//   - [IOAccelMTLEvent.InitWithSharedOptions]
type IOAccelMTLEvent struct {
	objectivec.Object
}

// IOAccelMTLEventFromID constructs a [IOAccelMTLEvent] from an objc.ID.
func IOAccelMTLEventFromID(id objc.ID) IOAccelMTLEvent {
	return IOAccelMTLEvent{objectivec.Object{ID: id}}
}

// Ensure IOAccelMTLEvent implements IIOAccelMTLEvent.
var _ IIOAccelMTLEvent = IOAccelMTLEvent{}

// An interface definition for the [IOAccelMTLEvent] class.
//
// # Methods
//
//   - [IIOAccelMTLEvent.EncodeKernelSignalEventCommandArgsValue]
//   - [IIOAccelMTLEvent.EncodeKernelWaitEventCommandArgs]
//   - [IIOAccelMTLEvent.EncodeKernelWaitEventCommandArgsValue]
//   - [IIOAccelMTLEvent.EncodeKernelWaitEventCommandArgsValueTimeout]
//   - [IIOAccelMTLEvent.SupportsRollback]
//   - [IIOAccelMTLEvent.InitWithShared]
//   - [IIOAccelMTLEvent.InitWithSharedOptions]
type IIOAccelMTLEvent interface {
	objectivec.IObject

	// Topic: Methods

	EncodeKernelSignalEventCommandArgsValue(args *IOAccelKernelCommandSignalOrWaitEventArgs, value uint64) uint32
	EncodeKernelWaitEventCommandArgs(args *IOAccelKernelCommandSignalOrWaitEventArgs) uint32
	EncodeKernelWaitEventCommandArgsValue(args *IOAccelKernelCommandSignalOrWaitEventArgs, value uint64) uint32
	EncodeKernelWaitEventCommandArgsValueTimeout(args *IOAccelKernelCommandSignalOrWaitEventArgs, value uint64, timeout uint32) uint32
	SupportsRollback() bool
	InitWithShared(shared *IOAccelShared) IOAccelMTLEvent
	InitWithSharedOptions(shared *IOAccelShared, options uint64) IOAccelMTLEvent
}

// Init initializes the instance.
func (i IOAccelMTLEvent) Init() IOAccelMTLEvent {
	rv := objc.SendIfResponds[IOAccelMTLEvent](i.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (i IOAccelMTLEvent) Autorelease() IOAccelMTLEvent {
	rv := objc.SendIfResponds[IOAccelMTLEvent](i.ID, objc.Sel("autorelease"))
	return rv
}

// NewIOAccelMTLEvent creates a new IOAccelMTLEvent instance.
func NewIOAccelMTLEvent() IOAccelMTLEvent {
	class := getIOAccelMTLEventClass()
	rv := objc.SendIfResponds[IOAccelMTLEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewIOAccelMTLEventWithShared(shared *IOAccelShared) IOAccelMTLEvent {
	instance := getIOAccelMTLEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithShared:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return IOAccelMTLEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithShared:"), shared)
	return IOAccelMTLEventFromID(rv)
}

func NewIOAccelMTLEventWithSharedOptions(shared *IOAccelShared, options uint64) IOAccelMTLEvent {
	instance := getIOAccelMTLEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithShared:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return IOAccelMTLEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithShared:options:"), shared, options)
	return IOAccelMTLEventFromID(rv)
}

func (i IOAccelMTLEvent) EncodeKernelSignalEventCommandArgsValue(args *IOAccelKernelCommandSignalOrWaitEventArgs, value uint64) uint32 {
	rv := objc.SendIfResponds[uint32](i.ID, objc.Sel("encodeKernelSignalEventCommandArgs:value:"), unsafe.Pointer(args), value)
	return rv
}
func (i IOAccelMTLEvent) EncodeKernelWaitEventCommandArgs(args *IOAccelKernelCommandSignalOrWaitEventArgs) uint32 {
	rv := objc.SendIfResponds[uint32](i.ID, objc.Sel("encodeKernelWaitEventCommandArgs:"), unsafe.Pointer(args))
	return rv
}
func (i IOAccelMTLEvent) EncodeKernelWaitEventCommandArgsValue(args *IOAccelKernelCommandSignalOrWaitEventArgs, value uint64) uint32 {
	rv := objc.SendIfResponds[uint32](i.ID, objc.Sel("encodeKernelWaitEventCommandArgs:value:"), unsafe.Pointer(args), value)
	return rv
}
func (i IOAccelMTLEvent) EncodeKernelWaitEventCommandArgsValueTimeout(args *IOAccelKernelCommandSignalOrWaitEventArgs, value uint64, timeout uint32) uint32 {
	rv := objc.SendIfResponds[uint32](i.ID, objc.Sel("encodeKernelWaitEventCommandArgs:value:timeout:"), unsafe.Pointer(args), value, timeout)
	return rv
}
func (i IOAccelMTLEvent) InitWithShared(shared *IOAccelShared) IOAccelMTLEvent {
	rv := objc.SendIfResponds[IOAccelMTLEvent](i.ID, objc.Sel("initWithShared:"), shared)
	return rv
}
func (i IOAccelMTLEvent) InitWithSharedOptions(shared *IOAccelShared, options uint64) IOAccelMTLEvent {
	rv := objc.SendIfResponds[IOAccelMTLEvent](i.ID, objc.Sel("initWithShared:options:"), shared, options)
	return rv
}

func (i IOAccelMTLEvent) SupportsRollback() bool {
	rv := objc.SendIfResponds[bool](i.ID, objc.Sel("supportsRollback"))
	return rv
}
