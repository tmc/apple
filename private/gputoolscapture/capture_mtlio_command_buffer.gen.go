// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLIOCommandBuffer] class.
var (
	_CaptureMTLIOCommandBufferClass     CaptureMTLIOCommandBufferClass
	_CaptureMTLIOCommandBufferClassOnce sync.Once
)

func getCaptureMTLIOCommandBufferClass() CaptureMTLIOCommandBufferClass {
	_CaptureMTLIOCommandBufferClassOnce.Do(func() {
		_CaptureMTLIOCommandBufferClass = CaptureMTLIOCommandBufferClass{class: objc.GetClass("CaptureMTLIOCommandBuffer")}
	})
	return _CaptureMTLIOCommandBufferClass
}

// GetCaptureMTLIOCommandBufferClass returns the class object for CaptureMTLIOCommandBuffer.
func GetCaptureMTLIOCommandBufferClass() CaptureMTLIOCommandBufferClass {
	return getCaptureMTLIOCommandBufferClass()
}

type CaptureMTLIOCommandBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLIOCommandBufferClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLIOCommandBufferClass) Alloc() CaptureMTLIOCommandBuffer {
	rv := objc.SendIfResponds[CaptureMTLIOCommandBuffer](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLIOCommandBuffer._preCommitWithIndex]
//   - [CaptureMTLIOCommandBuffer._recordBlockStartWithFunctionIndex]
//   - [CaptureMTLIOCommandBuffer.AddBarrier]
//   - [CaptureMTLIOCommandBuffer.AddCompletedHandler]
//   - [CaptureMTLIOCommandBuffer.GetBaseObject]
//   - [CaptureMTLIOCommandBuffer.Commit]
//   - [CaptureMTLIOCommandBuffer.CopyStatusToBufferOffset]
//   - [CaptureMTLIOCommandBuffer.EncodeSignalEventValue]
//   - [CaptureMTLIOCommandBuffer.EncodeWaitForEventValue]
//   - [CaptureMTLIOCommandBuffer.Enqueue]
//   - [CaptureMTLIOCommandBuffer.Error]
//   - [CaptureMTLIOCommandBuffer.GlobalTraceObjectID]
//   - [CaptureMTLIOCommandBuffer.IsCapturing]
//   - [CaptureMTLIOCommandBuffer.IsCommited]
//   - [CaptureMTLIOCommandBuffer.SetIsCommited]
//   - [CaptureMTLIOCommandBuffer.Label]
//   - [CaptureMTLIOCommandBuffer.SetLabel]
//   - [CaptureMTLIOCommandBuffer.LoadBufferOffsetSizeSourceHandleSourceHandleOffset]
//   - [CaptureMTLIOCommandBuffer.LoadBytesSizeSourceHandleSourceHandleOffset]
//   - [CaptureMTLIOCommandBuffer.OriginalObject]
//   - [CaptureMTLIOCommandBuffer.PopDebugGroup]
//   - [CaptureMTLIOCommandBuffer.PushDebugGroup]
//   - [CaptureMTLIOCommandBuffer.RetainedObjects]
//   - [CaptureMTLIOCommandBuffer.SignalEventValue]
//   - [CaptureMTLIOCommandBuffer.Status]
//   - [CaptureMTLIOCommandBuffer.StreamReference]
//   - [CaptureMTLIOCommandBuffer.Touch]
//   - [CaptureMTLIOCommandBuffer.TraceContext]
//   - [CaptureMTLIOCommandBuffer.TraceStream]
//   - [CaptureMTLIOCommandBuffer.TryCancel]
//   - [CaptureMTLIOCommandBuffer.WaitForEventValue]
//   - [CaptureMTLIOCommandBuffer.WaitUntilCompleted]
//   - [CaptureMTLIOCommandBuffer.InitWithBaseObjectCaptureIOCommandQueue]
//   - [CaptureMTLIOCommandBuffer.DebugDescription]
//   - [CaptureMTLIOCommandBuffer.Description]
//   - [CaptureMTLIOCommandBuffer.Hash]
//   - [CaptureMTLIOCommandBuffer.Superclass]
type CaptureMTLIOCommandBuffer struct {
	objectivec.Object
}

// CaptureMTLIOCommandBufferFromID constructs a [CaptureMTLIOCommandBuffer] from an objc.ID.
func CaptureMTLIOCommandBufferFromID(id objc.ID) CaptureMTLIOCommandBuffer {
	return CaptureMTLIOCommandBuffer{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLIOCommandBuffer implements ICaptureMTLIOCommandBuffer.
var _ ICaptureMTLIOCommandBuffer = CaptureMTLIOCommandBuffer{}

// An interface definition for the [CaptureMTLIOCommandBuffer] class.
//
// # Methods
//
//   - [ICaptureMTLIOCommandBuffer._preCommitWithIndex]
//   - [ICaptureMTLIOCommandBuffer._recordBlockStartWithFunctionIndex]
//   - [ICaptureMTLIOCommandBuffer.AddBarrier]
//   - [ICaptureMTLIOCommandBuffer.AddCompletedHandler]
//   - [ICaptureMTLIOCommandBuffer.GetBaseObject]
//   - [ICaptureMTLIOCommandBuffer.Commit]
//   - [ICaptureMTLIOCommandBuffer.CopyStatusToBufferOffset]
//   - [ICaptureMTLIOCommandBuffer.EncodeSignalEventValue]
//   - [ICaptureMTLIOCommandBuffer.EncodeWaitForEventValue]
//   - [ICaptureMTLIOCommandBuffer.Enqueue]
//   - [ICaptureMTLIOCommandBuffer.Error]
//   - [ICaptureMTLIOCommandBuffer.GlobalTraceObjectID]
//   - [ICaptureMTLIOCommandBuffer.IsCapturing]
//   - [ICaptureMTLIOCommandBuffer.IsCommited]
//   - [ICaptureMTLIOCommandBuffer.SetIsCommited]
//   - [ICaptureMTLIOCommandBuffer.Label]
//   - [ICaptureMTLIOCommandBuffer.SetLabel]
//   - [ICaptureMTLIOCommandBuffer.LoadBufferOffsetSizeSourceHandleSourceHandleOffset]
//   - [ICaptureMTLIOCommandBuffer.LoadBytesSizeSourceHandleSourceHandleOffset]
//   - [ICaptureMTLIOCommandBuffer.OriginalObject]
//   - [ICaptureMTLIOCommandBuffer.PopDebugGroup]
//   - [ICaptureMTLIOCommandBuffer.PushDebugGroup]
//   - [ICaptureMTLIOCommandBuffer.RetainedObjects]
//   - [ICaptureMTLIOCommandBuffer.SignalEventValue]
//   - [ICaptureMTLIOCommandBuffer.Status]
//   - [ICaptureMTLIOCommandBuffer.StreamReference]
//   - [ICaptureMTLIOCommandBuffer.Touch]
//   - [ICaptureMTLIOCommandBuffer.TraceContext]
//   - [ICaptureMTLIOCommandBuffer.TraceStream]
//   - [ICaptureMTLIOCommandBuffer.TryCancel]
//   - [ICaptureMTLIOCommandBuffer.WaitForEventValue]
//   - [ICaptureMTLIOCommandBuffer.WaitUntilCompleted]
//   - [ICaptureMTLIOCommandBuffer.InitWithBaseObjectCaptureIOCommandQueue]
//   - [ICaptureMTLIOCommandBuffer.DebugDescription]
//   - [ICaptureMTLIOCommandBuffer.Description]
//   - [ICaptureMTLIOCommandBuffer.Hash]
//   - [ICaptureMTLIOCommandBuffer.Superclass]
type ICaptureMTLIOCommandBuffer interface {
	objectivec.IObject

	// Topic: Methods

	_preCommitWithIndex(index uint64)
	_recordBlockStartWithFunctionIndex(index uint64)
	AddBarrier()
	AddCompletedHandler(handler VoidHandler)
	GetBaseObject() unsafe.Pointer
	Commit()
	CopyStatusToBufferOffset(buffer objectivec.IObject, offset uint64)
	EncodeSignalEventValue(event objectivec.IObject, value uint64)
	EncodeWaitForEventValue(event objectivec.IObject, value uint64)
	Enqueue()
	Error() foundation.NSError
	GlobalTraceObjectID() uint64
	IsCapturing() bool
	IsCommited() bool
	SetIsCommited(value bool)
	Label() string
	SetLabel(value string)
	LoadBufferOffsetSizeSourceHandleSourceHandleOffset(buffer objectivec.IObject, offset uint64, size uint64, handle objectivec.IObject, offset2 uint64)
	LoadBytesSizeSourceHandleSourceHandleOffset(bytes unsafe.Pointer, size uint64, handle objectivec.IObject, offset uint64)
	OriginalObject() objectivec.IObject
	PopDebugGroup()
	PushDebugGroup(group objectivec.IObject)
	RetainedObjects() foundation.INSSet
	SignalEventValue(event objectivec.IObject, value uint64)
	Status() int64
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	TryCancel()
	WaitForEventValue(event objectivec.IObject, value uint64)
	WaitUntilCompleted()
	InitWithBaseObjectCaptureIOCommandQueue(object objectivec.IObject, queue objectivec.IObject) CaptureMTLIOCommandBuffer
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLIOCommandBuffer) Init() CaptureMTLIOCommandBuffer {
	rv := objc.SendIfResponds[CaptureMTLIOCommandBuffer](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLIOCommandBuffer) Autorelease() CaptureMTLIOCommandBuffer {
	rv := objc.SendIfResponds[CaptureMTLIOCommandBuffer](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLIOCommandBuffer creates a new CaptureMTLIOCommandBuffer instance.
func NewCaptureMTLIOCommandBuffer() CaptureMTLIOCommandBuffer {
	class := getCaptureMTLIOCommandBufferClass()
	rv := objc.SendIfResponds[CaptureMTLIOCommandBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLIOCommandBufferWithBaseObjectCaptureIOCommandQueue(object objectivec.IObject, queue objectivec.IObject) CaptureMTLIOCommandBuffer {
	instance := getCaptureMTLIOCommandBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureIOCommandQueue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLIOCommandBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureIOCommandQueue:"), object, queue)
	return CaptureMTLIOCommandBufferFromID(rv)
}

func (c CaptureMTLIOCommandBuffer) _preCommitWithIndex(index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_preCommitWithIndex:"), index)
}

// PreCommitWithIndex is an exported wrapper for the private method _preCommitWithIndex.
func (c CaptureMTLIOCommandBuffer) PreCommitWithIndex(index uint64) error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_preCommitWithIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_preCommitWithIndex:"}
		return err
	}
	c._preCommitWithIndex(index)
	return nil
}

// CanPreCommitWithIndex reports whether the receiver responds to the private selector _preCommitWithIndex:.
func (c CaptureMTLIOCommandBuffer) CanPreCommitWithIndex() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_preCommitWithIndex:"))
}
func (c CaptureMTLIOCommandBuffer) _recordBlockStartWithFunctionIndex(index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_recordBlockStartWithFunctionIndex:"), index)
}

// RecordBlockStartWithFunctionIndex is an exported wrapper for the private method _recordBlockStartWithFunctionIndex.
func (c CaptureMTLIOCommandBuffer) RecordBlockStartWithFunctionIndex(index uint64) error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_recordBlockStartWithFunctionIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_recordBlockStartWithFunctionIndex:"}
		return err
	}
	c._recordBlockStartWithFunctionIndex(index)
	return nil
}

// CanRecordBlockStartWithFunctionIndex reports whether the receiver responds to the private selector _recordBlockStartWithFunctionIndex:.
func (c CaptureMTLIOCommandBuffer) CanRecordBlockStartWithFunctionIndex() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_recordBlockStartWithFunctionIndex:"))
}
func (c CaptureMTLIOCommandBuffer) AddBarrier() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addBarrier"))
}
func (c CaptureMTLIOCommandBuffer) AddCompletedHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addCompletedHandler:"), _block0)
}
func (c CaptureMTLIOCommandBuffer) Commit() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("commit"))
}
func (c CaptureMTLIOCommandBuffer) CopyStatusToBufferOffset(buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyStatusToBuffer:offset:"), buffer, offset)
}
func (c CaptureMTLIOCommandBuffer) EncodeSignalEventValue(event objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeSignalEvent:value:"), event, value)
}
func (c CaptureMTLIOCommandBuffer) EncodeWaitForEventValue(event objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeWaitForEvent:value:"), event, value)
}
func (c CaptureMTLIOCommandBuffer) Enqueue() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("enqueue"))
}
func (c CaptureMTLIOCommandBuffer) LoadBufferOffsetSizeSourceHandleSourceHandleOffset(buffer objectivec.IObject, offset uint64, size uint64, handle objectivec.IObject, offset2 uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("loadBuffer:offset:size:sourceHandle:sourceHandleOffset:"), buffer, offset, size, handle, offset2)
}
func (c CaptureMTLIOCommandBuffer) LoadBytesSizeSourceHandleSourceHandleOffset(bytes unsafe.Pointer, size uint64, handle objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("loadBytes:size:sourceHandle:sourceHandleOffset:"), bytes, size, handle, offset)
}
func (c CaptureMTLIOCommandBuffer) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIOCommandBuffer) PopDebugGroup() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("popDebugGroup"))
}
func (c CaptureMTLIOCommandBuffer) PushDebugGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("pushDebugGroup:"), group)
}
func (c CaptureMTLIOCommandBuffer) SignalEventValue(event objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("signalEvent:value:"), event, value)
}
func (c CaptureMTLIOCommandBuffer) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLIOCommandBuffer) TryCancel() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("tryCancel"))
}
func (c CaptureMTLIOCommandBuffer) WaitForEventValue(event objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitForEvent:value:"), event, value)
}
func (c CaptureMTLIOCommandBuffer) WaitUntilCompleted() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitUntilCompleted"))
}
func (c CaptureMTLIOCommandBuffer) InitWithBaseObjectCaptureIOCommandQueue(object objectivec.IObject, queue objectivec.IObject) CaptureMTLIOCommandBuffer {
	rv := objc.SendIfResponds[CaptureMTLIOCommandBuffer](c.ID, objc.Sel("initWithBaseObject:captureIOCommandQueue:"), object, queue)
	return rv
}

func (c CaptureMTLIOCommandBuffer) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLIOCommandBuffer) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIOCommandBuffer) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIOCommandBuffer) Error() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("error"))
	return foundation.NSErrorFromID(objc.ID(rv))
}
func (c CaptureMTLIOCommandBuffer) GlobalTraceObjectID() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("globalTraceObjectID"))
	return rv
}
func (c CaptureMTLIOCommandBuffer) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLIOCommandBuffer) IsCapturing() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isCapturing"))
	return rv
}
func (c CaptureMTLIOCommandBuffer) IsCommited() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isCommited"))
	return rv
}
func (c CaptureMTLIOCommandBuffer) SetIsCommited(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setIsCommited:"), value)
}
func (c CaptureMTLIOCommandBuffer) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIOCommandBuffer) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLIOCommandBuffer) RetainedObjects() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("retainedObjects"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (c CaptureMTLIOCommandBuffer) Status() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("status"))
	return rv
}
func (c CaptureMTLIOCommandBuffer) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLIOCommandBuffer) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLIOCommandBuffer) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLIOCommandBuffer) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

// AddCompletedHandlerSync is a synchronous wrapper around [CaptureMTLIOCommandBuffer.AddCompletedHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLIOCommandBuffer) AddCompletedHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	c.AddCompletedHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
