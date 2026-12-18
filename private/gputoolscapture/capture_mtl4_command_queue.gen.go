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

// The class instance for the [CaptureMTL4CommandQueue] class.
var (
	_CaptureMTL4CommandQueueClass     CaptureMTL4CommandQueueClass
	_CaptureMTL4CommandQueueClassOnce sync.Once
)

func getCaptureMTL4CommandQueueClass() CaptureMTL4CommandQueueClass {
	_CaptureMTL4CommandQueueClassOnce.Do(func() {
		_CaptureMTL4CommandQueueClass = CaptureMTL4CommandQueueClass{class: objc.GetClass("CaptureMTL4CommandQueue")}
	})
	return _CaptureMTL4CommandQueueClass
}

// GetCaptureMTL4CommandQueueClass returns the class object for CaptureMTL4CommandQueue.
func GetCaptureMTL4CommandQueueClass() CaptureMTL4CommandQueueClass {
	return getCaptureMTL4CommandQueueClass()
}

type CaptureMTL4CommandQueueClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTL4CommandQueueClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTL4CommandQueueClass) Alloc() CaptureMTL4CommandQueue {
	rv := objc.SendIfResponds[CaptureMTL4CommandQueue](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTL4CommandQueue._addRequestsToDownloadQueueForCommandBuffersCountAtIndex]
//   - [CaptureMTL4CommandQueue._addScheduledTriggerCountAtIndex]
//   - [CaptureMTL4CommandQueue._commitCommandBuffersCountAtIndex]
//   - [CaptureMTL4CommandQueue._encodeDownloadPoint]
//   - [CaptureMTL4CommandQueue._postCommitCount]
//   - [CaptureMTL4CommandQueue._signalCompletionHandlersCount]
//   - [CaptureMTL4CommandQueue._triggerCommitCountAtIndex]
//   - [CaptureMTL4CommandQueue.AddInternalResidencySet]
//   - [CaptureMTL4CommandQueue.AddInternalResidencySetsCount]
//   - [CaptureMTL4CommandQueue.AddResidencySet]
//   - [CaptureMTL4CommandQueue.AddResidencySetsCount]
//   - [CaptureMTL4CommandQueue.GetBaseObject]
//   - [CaptureMTL4CommandQueue.CommitCount]
//   - [CaptureMTL4CommandQueue.CommitCountOptions]
//   - [CaptureMTL4CommandQueue.CommitBlock]
//   - [CaptureMTL4CommandQueue.CopyBufferMappingsFromBufferToBufferOperationsCount]
//   - [CaptureMTL4CommandQueue.CopyTextureMappingsFromTextureToTextureOperationsCount]
//   - [CaptureMTL4CommandQueue.Device]
//   - [CaptureMTL4CommandQueue.GetBackgroundGPUPriority]
//   - [CaptureMTL4CommandQueue.GetGPUPriority]
//   - [CaptureMTL4CommandQueue.Label]
//   - [CaptureMTL4CommandQueue.LastCommittedCommandBuffer]
//   - [CaptureMTL4CommandQueue.LastCommittedCommandBufferGeneration]
//   - [CaptureMTL4CommandQueue.OriginalObject]
//   - [CaptureMTL4CommandQueue.RemoveInternalResidencySet]
//   - [CaptureMTL4CommandQueue.RemoveInternalResidencySetsCount]
//   - [CaptureMTL4CommandQueue.RemoveResidencySet]
//   - [CaptureMTL4CommandQueue.RemoveResidencySetsCount]
//   - [CaptureMTL4CommandQueue.SetBackgroundGPUPriority]
//   - [CaptureMTL4CommandQueue.SetGPUPriority]
//   - [CaptureMTL4CommandQueue.SignalDrawable]
//   - [CaptureMTL4CommandQueue.SignalEventValue]
//   - [CaptureMTL4CommandQueue.StreamReference]
//   - [CaptureMTL4CommandQueue.Touch]
//   - [CaptureMTL4CommandQueue.TraceContext]
//   - [CaptureMTL4CommandQueue.TraceStream]
//   - [CaptureMTL4CommandQueue.UpdateBufferMappingsHeapOperationsCount]
//   - [CaptureMTL4CommandQueue.UpdateTextureMappingsHeapOperationsCount]
//   - [CaptureMTL4CommandQueue.WaitForDrawable]
//   - [CaptureMTL4CommandQueue.WaitForEventValue]
//   - [CaptureMTL4CommandQueue.WaitForEventValueTimeout]
//   - [CaptureMTL4CommandQueue.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTL4CommandQueue.DebugDescription]
//   - [CaptureMTL4CommandQueue.Description]
//   - [CaptureMTL4CommandQueue.Hash]
//   - [CaptureMTL4CommandQueue.Superclass]
type CaptureMTL4CommandQueue struct {
	objectivec.Object
}

// CaptureMTL4CommandQueueFromID constructs a [CaptureMTL4CommandQueue] from an objc.ID.
func CaptureMTL4CommandQueueFromID(id objc.ID) CaptureMTL4CommandQueue {
	return CaptureMTL4CommandQueue{objectivec.Object{ID: id}}
}

// Ensure CaptureMTL4CommandQueue implements ICaptureMTL4CommandQueue.
var _ ICaptureMTL4CommandQueue = CaptureMTL4CommandQueue{}

// An interface definition for the [CaptureMTL4CommandQueue] class.
//
// # Methods
//
//   - [ICaptureMTL4CommandQueue._addRequestsToDownloadQueueForCommandBuffersCountAtIndex]
//   - [ICaptureMTL4CommandQueue._addScheduledTriggerCountAtIndex]
//   - [ICaptureMTL4CommandQueue._commitCommandBuffersCountAtIndex]
//   - [ICaptureMTL4CommandQueue._encodeDownloadPoint]
//   - [ICaptureMTL4CommandQueue._postCommitCount]
//   - [ICaptureMTL4CommandQueue._signalCompletionHandlersCount]
//   - [ICaptureMTL4CommandQueue._triggerCommitCountAtIndex]
//   - [ICaptureMTL4CommandQueue.AddInternalResidencySet]
//   - [ICaptureMTL4CommandQueue.AddInternalResidencySetsCount]
//   - [ICaptureMTL4CommandQueue.AddResidencySet]
//   - [ICaptureMTL4CommandQueue.AddResidencySetsCount]
//   - [ICaptureMTL4CommandQueue.GetBaseObject]
//   - [ICaptureMTL4CommandQueue.CommitCount]
//   - [ICaptureMTL4CommandQueue.CommitCountOptions]
//   - [ICaptureMTL4CommandQueue.CommitBlock]
//   - [ICaptureMTL4CommandQueue.CopyBufferMappingsFromBufferToBufferOperationsCount]
//   - [ICaptureMTL4CommandQueue.CopyTextureMappingsFromTextureToTextureOperationsCount]
//   - [ICaptureMTL4CommandQueue.Device]
//   - [ICaptureMTL4CommandQueue.GetBackgroundGPUPriority]
//   - [ICaptureMTL4CommandQueue.GetGPUPriority]
//   - [ICaptureMTL4CommandQueue.Label]
//   - [ICaptureMTL4CommandQueue.LastCommittedCommandBuffer]
//   - [ICaptureMTL4CommandQueue.LastCommittedCommandBufferGeneration]
//   - [ICaptureMTL4CommandQueue.OriginalObject]
//   - [ICaptureMTL4CommandQueue.RemoveInternalResidencySet]
//   - [ICaptureMTL4CommandQueue.RemoveInternalResidencySetsCount]
//   - [ICaptureMTL4CommandQueue.RemoveResidencySet]
//   - [ICaptureMTL4CommandQueue.RemoveResidencySetsCount]
//   - [ICaptureMTL4CommandQueue.SetBackgroundGPUPriority]
//   - [ICaptureMTL4CommandQueue.SetGPUPriority]
//   - [ICaptureMTL4CommandQueue.SignalDrawable]
//   - [ICaptureMTL4CommandQueue.SignalEventValue]
//   - [ICaptureMTL4CommandQueue.StreamReference]
//   - [ICaptureMTL4CommandQueue.Touch]
//   - [ICaptureMTL4CommandQueue.TraceContext]
//   - [ICaptureMTL4CommandQueue.TraceStream]
//   - [ICaptureMTL4CommandQueue.UpdateBufferMappingsHeapOperationsCount]
//   - [ICaptureMTL4CommandQueue.UpdateTextureMappingsHeapOperationsCount]
//   - [ICaptureMTL4CommandQueue.WaitForDrawable]
//   - [ICaptureMTL4CommandQueue.WaitForEventValue]
//   - [ICaptureMTL4CommandQueue.WaitForEventValueTimeout]
//   - [ICaptureMTL4CommandQueue.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTL4CommandQueue.DebugDescription]
//   - [ICaptureMTL4CommandQueue.Description]
//   - [ICaptureMTL4CommandQueue.Hash]
//   - [ICaptureMTL4CommandQueue.Superclass]
type ICaptureMTL4CommandQueue interface {
	objectivec.IObject

	// Topic: Methods

	_addRequestsToDownloadQueueForCommandBuffersCountAtIndex(buffers []objectivec.IObject, count uint64, index uint64)
	_addScheduledTriggerCountAtIndex(trigger []objectivec.IObject, count uint64, index uint64)
	_commitCommandBuffersCountAtIndex(buffers []objectivec.IObject, count uint64, index uint64)
	_encodeDownloadPoint(point *AprArrayHeader)
	_postCommitCount(commit []objectivec.IObject, count uint64)
	_signalCompletionHandlersCount(handlers []objectivec.IObject, count uint64)
	_triggerCommitCountAtIndex(commit []objectivec.IObject, count uint64, index uint64)
	AddInternalResidencySet(set objectivec.IObject)
	AddInternalResidencySetsCount(sets []objectivec.IObject, count uint64)
	AddResidencySet(set objectivec.IObject)
	AddResidencySetsCount(sets []objectivec.IObject, count uint64)
	GetBaseObject() unsafe.Pointer
	CommitCount(commit []objectivec.IObject, count uint64)
	CommitCountOptions(commit []objectivec.IObject, count uint64, options objectivec.IObject)
	CommitBlock(block VoidHandler)
	CopyBufferMappingsFromBufferToBufferOperationsCount(buffer objectivec.IObject, buffer2 objectivec.IObject, operations unsafe.Pointer, count uint64)
	CopyTextureMappingsFromTextureToTextureOperationsCount(texture objectivec.IObject, texture2 objectivec.IObject, operations unsafe.Pointer, count uint64)
	Device() unsafe.Pointer
	GetBackgroundGPUPriority() uint64
	GetGPUPriority() uint64
	Label() string
	LastCommittedCommandBuffer() objectivec.IObject
	LastCommittedCommandBufferGeneration() uint64
	OriginalObject() objectivec.IObject
	RemoveInternalResidencySet(set objectivec.IObject)
	RemoveInternalResidencySetsCount(sets []objectivec.IObject, count uint64)
	RemoveResidencySet(set objectivec.IObject)
	RemoveResidencySetsCount(sets []objectivec.IObject, count uint64)
	SetBackgroundGPUPriority(gPUPriority uint64) bool
	SetGPUPriority(gPUPriority uint64) bool
	SignalDrawable(drawable objectivec.IObject)
	SignalEventValue(event objectivec.IObject, value uint64)
	StreamReference() uint64
	Touch()
	TraceContext() *GTTraceContext
	TraceStream() *GTTraceStream
	UpdateBufferMappingsHeapOperationsCount(mappings objectivec.IObject, heap objectivec.IObject, operations unsafe.Pointer, count uint64)
	UpdateTextureMappingsHeapOperationsCount(mappings objectivec.IObject, heap objectivec.IObject, operations unsafe.Pointer, count uint64)
	WaitForDrawable(drawable objectivec.IObject)
	WaitForEventValue(event objectivec.IObject, value uint64)
	WaitForEventValueTimeout(event objectivec.IObject, value uint64, timeout uint16)
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTL4CommandQueue
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTL4CommandQueue) Init() CaptureMTL4CommandQueue {
	rv := objc.SendIfResponds[CaptureMTL4CommandQueue](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTL4CommandQueue) Autorelease() CaptureMTL4CommandQueue {
	rv := objc.SendIfResponds[CaptureMTL4CommandQueue](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTL4CommandQueue creates a new CaptureMTL4CommandQueue instance.
func NewCaptureMTL4CommandQueue() CaptureMTL4CommandQueue {
	class := getCaptureMTL4CommandQueueClass()
	rv := objc.SendIfResponds[CaptureMTL4CommandQueue](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTL4CommandQueueWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTL4CommandQueue {
	instance := getCaptureMTL4CommandQueueClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTL4CommandQueue{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTL4CommandQueueFromID(rv)
}

func (c CaptureMTL4CommandQueue) _addRequestsToDownloadQueueForCommandBuffersCountAtIndex(buffers []objectivec.IObject, count uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_addRequestsToDownloadQueueForCommandBuffers:count:atIndex:"), objc.CArray(buffers), count, index)
}

// AddRequestsToDownloadQueueForCommandBuffersCountAtIndex is an exported wrapper for the private method _addRequestsToDownloadQueueForCommandBuffersCountAtIndex.
func (c CaptureMTL4CommandQueue) AddRequestsToDownloadQueueForCommandBuffersCountAtIndex(buffers []objectivec.IObject, count uint64, index uint64) error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_addRequestsToDownloadQueueForCommandBuffers:count:atIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addRequestsToDownloadQueueForCommandBuffers:count:atIndex:"}
		return err
	}
	c._addRequestsToDownloadQueueForCommandBuffersCountAtIndex(buffers, count, index)
	return nil
}

// CanAddRequestsToDownloadQueueForCommandBuffersCountAtIndex reports whether the receiver responds to the private selector _addRequestsToDownloadQueueForCommandBuffers:count:atIndex:.
func (c CaptureMTL4CommandQueue) CanAddRequestsToDownloadQueueForCommandBuffersCountAtIndex() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_addRequestsToDownloadQueueForCommandBuffers:count:atIndex:"))
}
func (c CaptureMTL4CommandQueue) _addScheduledTriggerCountAtIndex(trigger []objectivec.IObject, count uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_addScheduledTrigger:count:atIndex:"), objc.CArray(trigger), count, index)
}

// AddScheduledTriggerCountAtIndex is an exported wrapper for the private method _addScheduledTriggerCountAtIndex.
func (c CaptureMTL4CommandQueue) AddScheduledTriggerCountAtIndex(trigger []objectivec.IObject, count uint64, index uint64) error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_addScheduledTrigger:count:atIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addScheduledTrigger:count:atIndex:"}
		return err
	}
	c._addScheduledTriggerCountAtIndex(trigger, count, index)
	return nil
}

// CanAddScheduledTriggerCountAtIndex reports whether the receiver responds to the private selector _addScheduledTrigger:count:atIndex:.
func (c CaptureMTL4CommandQueue) CanAddScheduledTriggerCountAtIndex() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_addScheduledTrigger:count:atIndex:"))
}
func (c CaptureMTL4CommandQueue) _commitCommandBuffersCountAtIndex(buffers []objectivec.IObject, count uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_commitCommandBuffers:count:atIndex:"), objc.CArray(buffers), count, index)
}

// CommitCommandBuffersCountAtIndex is an exported wrapper for the private method _commitCommandBuffersCountAtIndex.
func (c CaptureMTL4CommandQueue) CommitCommandBuffersCountAtIndex(buffers []objectivec.IObject, count uint64, index uint64) error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_commitCommandBuffers:count:atIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_commitCommandBuffers:count:atIndex:"}
		return err
	}
	c._commitCommandBuffersCountAtIndex(buffers, count, index)
	return nil
}

// CanCommitCommandBuffersCountAtIndex reports whether the receiver responds to the private selector _commitCommandBuffers:count:atIndex:.
func (c CaptureMTL4CommandQueue) CanCommitCommandBuffersCountAtIndex() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_commitCommandBuffers:count:atIndex:"))
}
func (c CaptureMTL4CommandQueue) _encodeDownloadPoint(point *AprArrayHeader) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_encodeDownloadPoint:"), unsafe.Pointer(point))
}

// EncodeDownloadPoint is an exported wrapper for the private method _encodeDownloadPoint.
func (c CaptureMTL4CommandQueue) EncodeDownloadPoint(point *AprArrayHeader) error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_encodeDownloadPoint:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_encodeDownloadPoint:"}
		return err
	}
	c._encodeDownloadPoint(point)
	return nil
}

// CanEncodeDownloadPoint reports whether the receiver responds to the private selector _encodeDownloadPoint:.
func (c CaptureMTL4CommandQueue) CanEncodeDownloadPoint() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_encodeDownloadPoint:"))
}
func (c CaptureMTL4CommandQueue) _postCommitCount(commit []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_postCommit:count:"), objc.CArray(commit), count)
}

// PostCommitCount is an exported wrapper for the private method _postCommitCount.
func (c CaptureMTL4CommandQueue) PostCommitCount(commit []objectivec.IObject, count uint64) error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_postCommit:count:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_postCommit:count:"}
		return err
	}
	c._postCommitCount(commit, count)
	return nil
}

// CanPostCommitCount reports whether the receiver responds to the private selector _postCommit:count:.
func (c CaptureMTL4CommandQueue) CanPostCommitCount() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_postCommit:count:"))
}
func (c CaptureMTL4CommandQueue) _signalCompletionHandlersCount(handlers []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_signalCompletionHandlers:count:"), objc.CArray(handlers), count)
}

// SignalCompletionHandlersCount is an exported wrapper for the private method _signalCompletionHandlersCount.
func (c CaptureMTL4CommandQueue) SignalCompletionHandlersCount(handlers []objectivec.IObject, count uint64) error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_signalCompletionHandlers:count:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_signalCompletionHandlers:count:"}
		return err
	}
	c._signalCompletionHandlersCount(handlers, count)
	return nil
}

// CanSignalCompletionHandlersCount reports whether the receiver responds to the private selector _signalCompletionHandlers:count:.
func (c CaptureMTL4CommandQueue) CanSignalCompletionHandlersCount() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_signalCompletionHandlers:count:"))
}
func (c CaptureMTL4CommandQueue) _triggerCommitCountAtIndex(commit []objectivec.IObject, count uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_triggerCommit:count:atIndex:"), objc.CArray(commit), count, index)
}

// TriggerCommitCountAtIndex is an exported wrapper for the private method _triggerCommitCountAtIndex.
func (c CaptureMTL4CommandQueue) TriggerCommitCountAtIndex(commit []objectivec.IObject, count uint64, index uint64) error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_triggerCommit:count:atIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_triggerCommit:count:atIndex:"}
		return err
	}
	c._triggerCommitCountAtIndex(commit, count, index)
	return nil
}

// CanTriggerCommitCountAtIndex reports whether the receiver responds to the private selector _triggerCommit:count:atIndex:.
func (c CaptureMTL4CommandQueue) CanTriggerCommitCountAtIndex() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_triggerCommit:count:atIndex:"))
}
func (c CaptureMTL4CommandQueue) AddInternalResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addInternalResidencySet:"), set)
}
func (c CaptureMTL4CommandQueue) AddInternalResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addInternalResidencySets:count:"), objc.CArray(sets), count)
}
func (c CaptureMTL4CommandQueue) AddResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addResidencySet:"), set)
}
func (c CaptureMTL4CommandQueue) AddResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addResidencySets:count:"), objc.CArray(sets), count)
}
func (c CaptureMTL4CommandQueue) CommitCount(commit []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("commit:count:"), objc.CArray(commit), count)
}
func (c CaptureMTL4CommandQueue) CommitCountOptions(commit []objectivec.IObject, count uint64, options objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("commit:count:options:"), objc.CArray(commit), count, options)
}
func (c CaptureMTL4CommandQueue) CommitBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("commitBlock:"), _block0)
}
func (c CaptureMTL4CommandQueue) CopyBufferMappingsFromBufferToBufferOperationsCount(buffer objectivec.IObject, buffer2 objectivec.IObject, operations unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyBufferMappingsFromBuffer:toBuffer:operations:count:"), buffer, buffer2, objc.CArray(operations), count)
}
func (c CaptureMTL4CommandQueue) CopyTextureMappingsFromTextureToTextureOperationsCount(texture objectivec.IObject, texture2 objectivec.IObject, operations unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyTextureMappingsFromTexture:toTexture:operations:count:"), texture, texture2, objc.CArray(operations), count)
}
func (c CaptureMTL4CommandQueue) GetBackgroundGPUPriority() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getBackgroundGPUPriority"))
	return rv
}
func (c CaptureMTL4CommandQueue) GetGPUPriority() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getGPUPriority"))
	return rv
}
func (c CaptureMTL4CommandQueue) LastCommittedCommandBuffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("lastCommittedCommandBuffer"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4CommandQueue) LastCommittedCommandBufferGeneration() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("lastCommittedCommandBufferGeneration"))
	return rv
}
func (c CaptureMTL4CommandQueue) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4CommandQueue) RemoveInternalResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("removeInternalResidencySet:"), set)
}
func (c CaptureMTL4CommandQueue) RemoveInternalResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("removeInternalResidencySets:count:"), objc.CArray(sets), count)
}
func (c CaptureMTL4CommandQueue) RemoveResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("removeResidencySet:"), set)
}
func (c CaptureMTL4CommandQueue) RemoveResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("removeResidencySets:count:"), objc.CArray(sets), count)
}
func (c CaptureMTL4CommandQueue) SetBackgroundGPUPriority(gPUPriority uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setBackgroundGPUPriority:"), gPUPriority)
	return rv
}
func (c CaptureMTL4CommandQueue) SetGPUPriority(gPUPriority uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setGPUPriority:"), gPUPriority)
	return rv
}
func (c CaptureMTL4CommandQueue) SignalDrawable(drawable objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("signalDrawable:"), drawable)
}
func (c CaptureMTL4CommandQueue) SignalEventValue(event objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("signalEvent:value:"), event, value)
}
func (c CaptureMTL4CommandQueue) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTL4CommandQueue) UpdateBufferMappingsHeapOperationsCount(mappings objectivec.IObject, heap objectivec.IObject, operations unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("updateBufferMappings:heap:operations:count:"), mappings, heap, objc.CArray(operations), count)
}
func (c CaptureMTL4CommandQueue) UpdateTextureMappingsHeapOperationsCount(mappings objectivec.IObject, heap objectivec.IObject, operations unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("updateTextureMappings:heap:operations:count:"), mappings, heap, objc.CArray(operations), count)
}
func (c CaptureMTL4CommandQueue) WaitForDrawable(drawable objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitForDrawable:"), drawable)
}
func (c CaptureMTL4CommandQueue) WaitForEventValue(event objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitForEvent:value:"), event, value)
}
func (c CaptureMTL4CommandQueue) WaitForEventValueTimeout(event objectivec.IObject, value uint64, timeout uint16) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitForEvent:value:timeout:"), event, value, timeout)
}
func (c CaptureMTL4CommandQueue) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTL4CommandQueue {
	rv := objc.SendIfResponds[CaptureMTL4CommandQueue](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTL4CommandQueue) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTL4CommandQueue) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4CommandQueue) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4CommandQueue) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTL4CommandQueue) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTL4CommandQueue) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4CommandQueue) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTL4CommandQueue) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTL4CommandQueue) TraceContext() *GTTraceContext {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceContext"))
	return (*GTTraceContext)(rv)
}
func (c CaptureMTL4CommandQueue) TraceStream() *GTTraceStream {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceStream"))
	return (*GTTraceStream)(rv)
}

// CommitBlockSync is a synchronous wrapper around [CaptureMTL4CommandQueue.CommitBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTL4CommandQueue) CommitBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	c.CommitBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
