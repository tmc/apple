// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLIndirectComputeCommand] class.
var (
	_CaptureMTLIndirectComputeCommandClass     CaptureMTLIndirectComputeCommandClass
	_CaptureMTLIndirectComputeCommandClassOnce sync.Once
)

func getCaptureMTLIndirectComputeCommandClass() CaptureMTLIndirectComputeCommandClass {
	_CaptureMTLIndirectComputeCommandClassOnce.Do(func() {
		_CaptureMTLIndirectComputeCommandClass = CaptureMTLIndirectComputeCommandClass{class: objc.GetClass("CaptureMTLIndirectComputeCommand")}
	})
	return _CaptureMTLIndirectComputeCommandClass
}

// GetCaptureMTLIndirectComputeCommandClass returns the class object for CaptureMTLIndirectComputeCommand.
func GetCaptureMTLIndirectComputeCommandClass() CaptureMTLIndirectComputeCommandClass {
	return getCaptureMTLIndirectComputeCommandClass()
}

type CaptureMTLIndirectComputeCommandClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLIndirectComputeCommandClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLIndirectComputeCommandClass) Alloc() CaptureMTLIndirectComputeCommand {
	rv := objc.SendIfResponds[CaptureMTLIndirectComputeCommand](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLIndirectComputeCommand.GetBaseObject]
//   - [CaptureMTLIndirectComputeCommand.ClearBarrier]
//   - [CaptureMTLIndirectComputeCommand.OriginalObject]
//   - [CaptureMTLIndirectComputeCommand.Reset]
//   - [CaptureMTLIndirectComputeCommand.SetBarrier]
//   - [CaptureMTLIndirectComputeCommand.SetComputePipelineState]
//   - [CaptureMTLIndirectComputeCommand.SetKernelBufferOffsetAtIndex]
//   - [CaptureMTLIndirectComputeCommand.SetKernelBufferOffsetAttributeStrideAtIndex]
//   - [CaptureMTLIndirectComputeCommand.SetThreadgroupMemoryLengthAtIndex]
//   - [CaptureMTLIndirectComputeCommand.StreamReference]
//   - [CaptureMTLIndirectComputeCommand.Touch]
//   - [CaptureMTLIndirectComputeCommand.TraceContext]
//   - [CaptureMTLIndirectComputeCommand.TraceStream]
//   - [CaptureMTLIndirectComputeCommand.InitWithBaseObjectCaptureContext]
//   - [CaptureMTLIndirectComputeCommand.DebugDescription]
//   - [CaptureMTLIndirectComputeCommand.Description]
//   - [CaptureMTLIndirectComputeCommand.Hash]
//   - [CaptureMTLIndirectComputeCommand.Superclass]
type CaptureMTLIndirectComputeCommand struct {
	objectivec.Object
}

// CaptureMTLIndirectComputeCommandFromID constructs a [CaptureMTLIndirectComputeCommand] from an objc.ID.
func CaptureMTLIndirectComputeCommandFromID(id objc.ID) CaptureMTLIndirectComputeCommand {
	return CaptureMTLIndirectComputeCommand{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLIndirectComputeCommand implements ICaptureMTLIndirectComputeCommand.
var _ ICaptureMTLIndirectComputeCommand = CaptureMTLIndirectComputeCommand{}

// An interface definition for the [CaptureMTLIndirectComputeCommand] class.
//
// # Methods
//
//   - [ICaptureMTLIndirectComputeCommand.GetBaseObject]
//   - [ICaptureMTLIndirectComputeCommand.ClearBarrier]
//   - [ICaptureMTLIndirectComputeCommand.OriginalObject]
//   - [ICaptureMTLIndirectComputeCommand.Reset]
//   - [ICaptureMTLIndirectComputeCommand.SetBarrier]
//   - [ICaptureMTLIndirectComputeCommand.SetComputePipelineState]
//   - [ICaptureMTLIndirectComputeCommand.SetKernelBufferOffsetAtIndex]
//   - [ICaptureMTLIndirectComputeCommand.SetKernelBufferOffsetAttributeStrideAtIndex]
//   - [ICaptureMTLIndirectComputeCommand.SetThreadgroupMemoryLengthAtIndex]
//   - [ICaptureMTLIndirectComputeCommand.StreamReference]
//   - [ICaptureMTLIndirectComputeCommand.Touch]
//   - [ICaptureMTLIndirectComputeCommand.TraceContext]
//   - [ICaptureMTLIndirectComputeCommand.TraceStream]
//   - [ICaptureMTLIndirectComputeCommand.InitWithBaseObjectCaptureContext]
//   - [ICaptureMTLIndirectComputeCommand.DebugDescription]
//   - [ICaptureMTLIndirectComputeCommand.Description]
//   - [ICaptureMTLIndirectComputeCommand.Hash]
//   - [ICaptureMTLIndirectComputeCommand.Superclass]
type ICaptureMTLIndirectComputeCommand interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	ClearBarrier()
	OriginalObject() objectivec.IObject
	Reset()
	SetBarrier()
	SetComputePipelineState(state objectivec.IObject)
	SetKernelBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetKernelBufferOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64)
	SetThreadgroupMemoryLengthAtIndex(length uint64, index uint64)
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLIndirectComputeCommand
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLIndirectComputeCommand) Init() CaptureMTLIndirectComputeCommand {
	rv := objc.SendIfResponds[CaptureMTLIndirectComputeCommand](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLIndirectComputeCommand) Autorelease() CaptureMTLIndirectComputeCommand {
	rv := objc.SendIfResponds[CaptureMTLIndirectComputeCommand](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLIndirectComputeCommand creates a new CaptureMTLIndirectComputeCommand instance.
func NewCaptureMTLIndirectComputeCommand() CaptureMTLIndirectComputeCommand {
	class := getCaptureMTLIndirectComputeCommandClass()
	rv := objc.SendIfResponds[CaptureMTLIndirectComputeCommand](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLIndirectComputeCommandWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLIndirectComputeCommand {
	instance := getCaptureMTLIndirectComputeCommandClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLIndirectComputeCommand{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return CaptureMTLIndirectComputeCommandFromID(rv)
}

func (c CaptureMTLIndirectComputeCommand) ClearBarrier() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("clearBarrier"))
}
func (c CaptureMTLIndirectComputeCommand) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectComputeCommand) Reset() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("reset"))
}
func (c CaptureMTLIndirectComputeCommand) SetBarrier() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setBarrier"))
}
func (c CaptureMTLIndirectComputeCommand) SetComputePipelineState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setComputePipelineState:"), state)
}
func (c CaptureMTLIndirectComputeCommand) SetKernelBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setKernelBuffer:offset:atIndex:"), buffer, offset, index)
}
func (c CaptureMTLIndirectComputeCommand) SetKernelBufferOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setKernelBuffer:offset:attributeStride:atIndex:"), buffer, offset, stride, index)
}
func (c CaptureMTLIndirectComputeCommand) SetThreadgroupMemoryLengthAtIndex(length uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setThreadgroupMemoryLength:atIndex:"), length, index)
}
func (c CaptureMTLIndirectComputeCommand) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLIndirectComputeCommand) InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLIndirectComputeCommand {
	rv := objc.SendIfResponds[CaptureMTLIndirectComputeCommand](c.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return rv
}

func (c CaptureMTLIndirectComputeCommand) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLIndirectComputeCommand) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIndirectComputeCommand) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIndirectComputeCommand) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLIndirectComputeCommand) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLIndirectComputeCommand) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLIndirectComputeCommand) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLIndirectComputeCommand) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
