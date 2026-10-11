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
//   - [IOAccelMTLEvent.Dealloc]
//   - [IOAccelMTLEvent.EncodeKernelSignalEventCommandArgsValue]
//   - [IOAccelMTLEvent.EncodeKernelWaitEventCommandArgs]
//   - [IOAccelMTLEvent.EncodeKernelWaitEventCommandArgsValue]
//   - [IOAccelMTLEvent.EncodeKernelWaitEventCommandArgsValueTimeout]
//   - [IOAccelMTLEvent.InitWithShared]
//   - [IOAccelMTLEvent.InitWithSharedOptions]
//   - [IOAccelMTLEvent.SupportsRollback]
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
//   - [IIOAccelMTLEvent.Dealloc]
//   - [IIOAccelMTLEvent.EncodeKernelSignalEventCommandArgsValue]
//   - [IIOAccelMTLEvent.EncodeKernelWaitEventCommandArgs]
//   - [IIOAccelMTLEvent.EncodeKernelWaitEventCommandArgsValue]
//   - [IIOAccelMTLEvent.EncodeKernelWaitEventCommandArgsValueTimeout]
//   - [IIOAccelMTLEvent.InitWithShared]
//   - [IIOAccelMTLEvent.InitWithSharedOptions]
//   - [IIOAccelMTLEvent.SupportsRollback]
type IIOAccelMTLEvent interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	EncodeKernelSignalEventCommandArgsValue(args *uintptr, value uint64) uint32
	EncodeKernelWaitEventCommandArgs(args *uintptr) uint32
	EncodeKernelWaitEventCommandArgsValue(args *uintptr, value uint64) uint32
	EncodeKernelWaitEventCommandArgsValueTimeout(args *uintptr, value uint64, timeout uint32) uint32
	InitWithShared(shared unsafe.Pointer) IOAccelMTLEvent
	InitWithSharedOptions(shared unsafe.Pointer, options uint64) IOAccelMTLEvent
	SupportsRollback() bool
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

func NewAccelMTLEventWithShared(shared unsafe.Pointer) IOAccelMTLEvent {
	instance := getIOAccelMTLEventClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithShared:"), shared)
	return IOAccelMTLEventFromID(rv)
}

func NewAccelMTLEventWithSharedOptions(shared unsafe.Pointer, options uint64) IOAccelMTLEvent {
	instance := getIOAccelMTLEventClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithShared:options:"), shared, options)
	return IOAccelMTLEventFromID(rv)
}

func (i IOAccelMTLEvent) Dealloc() {
	objc.SendIfResponds[objc.ID](i.ID, objc.Sel("dealloc"))
}
func (i IOAccelMTLEvent) EncodeKernelSignalEventCommandArgsValue(args *uintptr, value uint64) uint32 {
	rv := objc.SendIfResponds[uint32](i.ID, objc.Sel("encodeKernelSignalEventCommandArgs:value:"), args, value)
	return rv
}
func (i IOAccelMTLEvent) EncodeKernelWaitEventCommandArgs(args *uintptr) uint32 {
	rv := objc.SendIfResponds[uint32](i.ID, objc.Sel("encodeKernelWaitEventCommandArgs:"), args)
	return rv
}
func (i IOAccelMTLEvent) EncodeKernelWaitEventCommandArgsValue(args *uintptr, value uint64) uint32 {
	rv := objc.SendIfResponds[uint32](i.ID, objc.Sel("encodeKernelWaitEventCommandArgs:value:"), args, value)
	return rv
}
func (i IOAccelMTLEvent) EncodeKernelWaitEventCommandArgsValueTimeout(args *uintptr, value uint64, timeout uint32) uint32 {
	rv := objc.SendIfResponds[uint32](i.ID, objc.Sel("encodeKernelWaitEventCommandArgs:value:timeout:"), args, value, timeout)
	return rv
}
func (i IOAccelMTLEvent) InitWithShared(shared unsafe.Pointer) IOAccelMTLEvent {
	rv := objc.SendIfResponds[IOAccelMTLEvent](i.ID, objc.Sel("initWithShared:"), shared)
	return rv
}
func (i IOAccelMTLEvent) InitWithSharedOptions(shared unsafe.Pointer, options uint64) IOAccelMTLEvent {
	rv := objc.SendIfResponds[IOAccelMTLEvent](i.ID, objc.Sel("initWithShared:options:"), shared, options)
	return rv
}

func (i IOAccelMTLEvent) SupportsRollback() bool {
	rv := objc.SendIfResponds[bool](i.ID, objc.Sel("supportsRollback"))
	return rv
}
