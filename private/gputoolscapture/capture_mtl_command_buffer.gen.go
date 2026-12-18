// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLCommandBuffer] class.
var (
	_CaptureMTLCommandBufferClass     CaptureMTLCommandBufferClass
	_CaptureMTLCommandBufferClassOnce sync.Once
)

func getCaptureMTLCommandBufferClass() CaptureMTLCommandBufferClass {
	_CaptureMTLCommandBufferClassOnce.Do(func() {
		_CaptureMTLCommandBufferClass = CaptureMTLCommandBufferClass{class: objc.GetClass("CaptureMTLCommandBuffer")}
	})
	return _CaptureMTLCommandBufferClass
}

// GetCaptureMTLCommandBufferClass returns the class object for CaptureMTLCommandBuffer.
func GetCaptureMTLCommandBufferClass() CaptureMTLCommandBufferClass {
	return getCaptureMTLCommandBufferClass()
}

type CaptureMTLCommandBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLCommandBufferClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLCommandBufferClass) Alloc() CaptureMTLCommandBuffer {
	rv := objc.SendIfResponds[CaptureMTLCommandBuffer](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLCommandBuffer.GPUEndTime]
//   - [CaptureMTLCommandBuffer.GPUStartTime]
//   - [CaptureMTLCommandBuffer.__waitUntilCompletedAsync]
//   - [CaptureMTLCommandBuffer.__waitUntilScheduledAsync]
//   - [CaptureMTLCommandBuffer._encodeDownloadPoint]
//   - [CaptureMTLCommandBuffer._preCommitWithIndex]
//   - [CaptureMTLCommandBuffer.AccelerationStructureCommandEncoder]
//   - [CaptureMTLCommandBuffer.AccelerationStructureCommandEncoderPreamble]
//   - [CaptureMTLCommandBuffer.AccelerationStructureCommandEncoderWithDescriptor]
//   - [CaptureMTLCommandBuffer.AccelerationStructureDescriptorProcessEvent]
//   - [CaptureMTLCommandBuffer.AddCompletedHandler]
//   - [CaptureMTLCommandBuffer.AddPurgedHeap]
//   - [CaptureMTLCommandBuffer.AddPurgedResource]
//   - [CaptureMTLCommandBuffer.AddRequestsToDownloadQueueWithIndex]
//   - [CaptureMTLCommandBuffer.AddScheduledHandler]
//   - [CaptureMTLCommandBuffer.GetBaseObject]
//   - [CaptureMTLCommandBuffer.BlitCommandEncoder]
//   - [CaptureMTLCommandBuffer.BlitCommandEncoderWithDescriptor]
//   - [CaptureMTLCommandBuffer.CaptureCommandQueue]
//   - [CaptureMTLCommandBuffer.CommandQueue]
//   - [CaptureMTLCommandBuffer.Commit]
//   - [CaptureMTLCommandBuffer.CommitAndHold]
//   - [CaptureMTLCommandBuffer.CommitAndWaitUntilSubmitted]
//   - [CaptureMTLCommandBuffer.CommitAndWaitUntilSubmittedWithDeadline]
//   - [CaptureMTLCommandBuffer.CommitWithDeadline]
//   - [CaptureMTLCommandBuffer.ComputeCommandEncoder]
//   - [CaptureMTLCommandBuffer.ComputeCommandEncoderWithDescriptor]
//   - [CaptureMTLCommandBuffer.ComputeCommandEncoderWithDispatchType]
//   - [CaptureMTLCommandBuffer.ComputeCommandEncoderWithDispatchTypeSubstreamCount]
//   - [CaptureMTLCommandBuffer.ConfigWithCommandBufferDescriptor]
//   - [CaptureMTLCommandBuffer.DeadlineProfile]
//   - [CaptureMTLCommandBuffer.DebugBufferContentsWithLength]
//   - [CaptureMTLCommandBuffer.DebugCommandEncoder]
//   - [CaptureMTLCommandBuffer.Device]
//   - [CaptureMTLCommandBuffer.DoCorruptCBSPI]
//   - [CaptureMTLCommandBuffer.DropResourceGroupsCount]
//   - [CaptureMTLCommandBuffer.EncodeCacheHintFinalizeResourceGroupsCount]
//   - [CaptureMTLCommandBuffer.EncodeCacheHintTagResourceGroupsCount]
//   - [CaptureMTLCommandBuffer.EncodeConditionalAbortEvent]
//   - [CaptureMTLCommandBuffer.EncodeDashboardFinalizeForResourceGroupDashboardValueForIndex]
//   - [CaptureMTLCommandBuffer.EncodeDashboardFinalizeForResourceGroupDashboardValuesIndicesCount]
//   - [CaptureMTLCommandBuffer.EncodeDashboardTagForResourceGroup]
//   - [CaptureMTLCommandBuffer.EncodeSignalEventValue]
//   - [CaptureMTLCommandBuffer.EncodeSignalEventValueAgentMask]
//   - [CaptureMTLCommandBuffer.EncodeSignalEventScheduledValue]
//   - [CaptureMTLCommandBuffer.EncodeWaitForEventValue]
//   - [CaptureMTLCommandBuffer.EncodeWaitForEventValueTimeout]
//   - [CaptureMTLCommandBuffer.Enqueue]
//   - [CaptureMTLCommandBuffer.Error]
//   - [CaptureMTLCommandBuffer.ErrorOptions]
//   - [CaptureMTLCommandBuffer.GlobalTraceObjectID]
//   - [CaptureMTLCommandBuffer.IsCapturing]
//   - [CaptureMTLCommandBuffer.IsCommited]
//   - [CaptureMTLCommandBuffer.SetIsCommited]
//   - [CaptureMTLCommandBuffer.IsEnqueued]
//   - [CaptureMTLCommandBuffer.KernelEndTime]
//   - [CaptureMTLCommandBuffer.KernelStartTime]
//   - [CaptureMTLCommandBuffer.Label]
//   - [CaptureMTLCommandBuffer.SetLabel]
//   - [CaptureMTLCommandBuffer.Logs]
//   - [CaptureMTLCommandBuffer.OriginalObject]
//   - [CaptureMTLCommandBuffer.ParallelRenderCommandEncoderWithDescriptor]
//   - [CaptureMTLCommandBuffer.PopDebugGroup]
//   - [CaptureMTLCommandBuffer.PresentDrawable]
//   - [CaptureMTLCommandBuffer.PresentDrawableAfterMinimumDuration]
//   - [CaptureMTLCommandBuffer.PresentDrawableAtTime]
//   - [CaptureMTLCommandBuffer.PresentDrawableOptions]
//   - [CaptureMTLCommandBuffer.PresentDrawableUsed]
//   - [CaptureMTLCommandBuffer.PrivateData]
//   - [CaptureMTLCommandBuffer.SetPrivateData]
//   - [CaptureMTLCommandBuffer.PrivateDataOffset]
//   - [CaptureMTLCommandBuffer.SetPrivateDataOffset]
//   - [CaptureMTLCommandBuffer.PrivateLoggingBuffer]
//   - [CaptureMTLCommandBuffer.SetPrivateLoggingBuffer]
//   - [CaptureMTLCommandBuffer.ProfilingResults]
//   - [CaptureMTLCommandBuffer.ProtectionOptions]
//   - [CaptureMTLCommandBuffer.PushDebugGroup]
//   - [CaptureMTLCommandBuffer.RenderCommandEncoderWithDescriptor]
//   - [CaptureMTLCommandBuffer.ResourceStateCommandEncoder]
//   - [CaptureMTLCommandBuffer.ResourceStateCommandEncoderWithDescriptor]
//   - [CaptureMTLCommandBuffer.RetainedObjects]
//   - [CaptureMTLCommandBuffer.RetainedReferences]
//   - [CaptureMTLCommandBuffer.SampledComputeCommandEncoderWithDescriptorProgramInfoBufferCapacity]
//   - [CaptureMTLCommandBuffer.SampledComputeCommandEncoderWithDispatchTypeProgramInfoBufferCapacity]
//   - [CaptureMTLCommandBuffer.SampledComputeCommandEncoderWithProgramInfoBufferCapacity]
//   - [CaptureMTLCommandBuffer.SampledRenderCommandEncoderWithDescriptorProgramInfoBufferCapacity]
//   - [CaptureMTLCommandBuffer.SetResourceGroupsCount]
//   - [CaptureMTLCommandBuffer.SetResponsibleTaskIDsCount]
//   - [CaptureMTLCommandBuffer.SharedIndirectionTable]
//   - [CaptureMTLCommandBuffer.SetSharedIndirectionTable]
//   - [CaptureMTLCommandBuffer.Status]
//   - [CaptureMTLCommandBuffer.StreamReference]
//   - [CaptureMTLCommandBuffer.Touch]
//   - [CaptureMTLCommandBuffer.TraceContext]
//   - [CaptureMTLCommandBuffer.TraceStream]
//   - [CaptureMTLCommandBuffer.TrackPresent]
//   - [CaptureMTLCommandBuffer.UnionRetainSet]
//   - [CaptureMTLCommandBuffer.UseResidencySet]
//   - [CaptureMTLCommandBuffer.UseResidencySetsCount]
//   - [CaptureMTLCommandBuffer.UserDictionary]
//   - [CaptureMTLCommandBuffer.VideoCommandEncoder]
//   - [CaptureMTLCommandBuffer.WaitUntilCompleted]
//   - [CaptureMTLCommandBuffer.WaitUntilScheduled]
//   - [CaptureMTLCommandBuffer.InitWithBaseObjectCaptureCommandQueueFuncRef]
//   - [CaptureMTLCommandBuffer.DebugDescription]
//   - [CaptureMTLCommandBuffer.Description]
//   - [CaptureMTLCommandBuffer.Hash]
//   - [CaptureMTLCommandBuffer.ListIndex]
//   - [CaptureMTLCommandBuffer.IsProfilingEnabled]
//   - [CaptureMTLCommandBuffer.SetProfilingEnabled]
//   - [CaptureMTLCommandBuffer.Superclass]
type CaptureMTLCommandBuffer struct {
	objectivec.Object
}

// CaptureMTLCommandBufferFromID constructs a [CaptureMTLCommandBuffer] from an objc.ID.
func CaptureMTLCommandBufferFromID(id objc.ID) CaptureMTLCommandBuffer {
	return CaptureMTLCommandBuffer{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLCommandBuffer implements ICaptureMTLCommandBuffer.
var _ ICaptureMTLCommandBuffer = CaptureMTLCommandBuffer{}

// An interface definition for the [CaptureMTLCommandBuffer] class.
//
// # Methods
//
//   - [ICaptureMTLCommandBuffer.GPUEndTime]
//   - [ICaptureMTLCommandBuffer.GPUStartTime]
//   - [ICaptureMTLCommandBuffer.__waitUntilCompletedAsync]
//   - [ICaptureMTLCommandBuffer.__waitUntilScheduledAsync]
//   - [ICaptureMTLCommandBuffer._encodeDownloadPoint]
//   - [ICaptureMTLCommandBuffer._preCommitWithIndex]
//   - [ICaptureMTLCommandBuffer.AccelerationStructureCommandEncoder]
//   - [ICaptureMTLCommandBuffer.AccelerationStructureCommandEncoderPreamble]
//   - [ICaptureMTLCommandBuffer.AccelerationStructureCommandEncoderWithDescriptor]
//   - [ICaptureMTLCommandBuffer.AccelerationStructureDescriptorProcessEvent]
//   - [ICaptureMTLCommandBuffer.AddCompletedHandler]
//   - [ICaptureMTLCommandBuffer.AddPurgedHeap]
//   - [ICaptureMTLCommandBuffer.AddPurgedResource]
//   - [ICaptureMTLCommandBuffer.AddRequestsToDownloadQueueWithIndex]
//   - [ICaptureMTLCommandBuffer.AddScheduledHandler]
//   - [ICaptureMTLCommandBuffer.GetBaseObject]
//   - [ICaptureMTLCommandBuffer.BlitCommandEncoder]
//   - [ICaptureMTLCommandBuffer.BlitCommandEncoderWithDescriptor]
//   - [ICaptureMTLCommandBuffer.CaptureCommandQueue]
//   - [ICaptureMTLCommandBuffer.CommandQueue]
//   - [ICaptureMTLCommandBuffer.Commit]
//   - [ICaptureMTLCommandBuffer.CommitAndHold]
//   - [ICaptureMTLCommandBuffer.CommitAndWaitUntilSubmitted]
//   - [ICaptureMTLCommandBuffer.CommitAndWaitUntilSubmittedWithDeadline]
//   - [ICaptureMTLCommandBuffer.CommitWithDeadline]
//   - [ICaptureMTLCommandBuffer.ComputeCommandEncoder]
//   - [ICaptureMTLCommandBuffer.ComputeCommandEncoderWithDescriptor]
//   - [ICaptureMTLCommandBuffer.ComputeCommandEncoderWithDispatchType]
//   - [ICaptureMTLCommandBuffer.ComputeCommandEncoderWithDispatchTypeSubstreamCount]
//   - [ICaptureMTLCommandBuffer.ConfigWithCommandBufferDescriptor]
//   - [ICaptureMTLCommandBuffer.DeadlineProfile]
//   - [ICaptureMTLCommandBuffer.DebugBufferContentsWithLength]
//   - [ICaptureMTLCommandBuffer.DebugCommandEncoder]
//   - [ICaptureMTLCommandBuffer.Device]
//   - [ICaptureMTLCommandBuffer.DoCorruptCBSPI]
//   - [ICaptureMTLCommandBuffer.DropResourceGroupsCount]
//   - [ICaptureMTLCommandBuffer.EncodeCacheHintFinalizeResourceGroupsCount]
//   - [ICaptureMTLCommandBuffer.EncodeCacheHintTagResourceGroupsCount]
//   - [ICaptureMTLCommandBuffer.EncodeConditionalAbortEvent]
//   - [ICaptureMTLCommandBuffer.EncodeDashboardFinalizeForResourceGroupDashboardValueForIndex]
//   - [ICaptureMTLCommandBuffer.EncodeDashboardFinalizeForResourceGroupDashboardValuesIndicesCount]
//   - [ICaptureMTLCommandBuffer.EncodeDashboardTagForResourceGroup]
//   - [ICaptureMTLCommandBuffer.EncodeSignalEventValue]
//   - [ICaptureMTLCommandBuffer.EncodeSignalEventValueAgentMask]
//   - [ICaptureMTLCommandBuffer.EncodeSignalEventScheduledValue]
//   - [ICaptureMTLCommandBuffer.EncodeWaitForEventValue]
//   - [ICaptureMTLCommandBuffer.EncodeWaitForEventValueTimeout]
//   - [ICaptureMTLCommandBuffer.Enqueue]
//   - [ICaptureMTLCommandBuffer.Error]
//   - [ICaptureMTLCommandBuffer.ErrorOptions]
//   - [ICaptureMTLCommandBuffer.GlobalTraceObjectID]
//   - [ICaptureMTLCommandBuffer.IsCapturing]
//   - [ICaptureMTLCommandBuffer.IsCommited]
//   - [ICaptureMTLCommandBuffer.SetIsCommited]
//   - [ICaptureMTLCommandBuffer.IsEnqueued]
//   - [ICaptureMTLCommandBuffer.KernelEndTime]
//   - [ICaptureMTLCommandBuffer.KernelStartTime]
//   - [ICaptureMTLCommandBuffer.Label]
//   - [ICaptureMTLCommandBuffer.SetLabel]
//   - [ICaptureMTLCommandBuffer.Logs]
//   - [ICaptureMTLCommandBuffer.OriginalObject]
//   - [ICaptureMTLCommandBuffer.ParallelRenderCommandEncoderWithDescriptor]
//   - [ICaptureMTLCommandBuffer.PopDebugGroup]
//   - [ICaptureMTLCommandBuffer.PresentDrawable]
//   - [ICaptureMTLCommandBuffer.PresentDrawableAfterMinimumDuration]
//   - [ICaptureMTLCommandBuffer.PresentDrawableAtTime]
//   - [ICaptureMTLCommandBuffer.PresentDrawableOptions]
//   - [ICaptureMTLCommandBuffer.PresentDrawableUsed]
//   - [ICaptureMTLCommandBuffer.PrivateData]
//   - [ICaptureMTLCommandBuffer.SetPrivateData]
//   - [ICaptureMTLCommandBuffer.PrivateDataOffset]
//   - [ICaptureMTLCommandBuffer.SetPrivateDataOffset]
//   - [ICaptureMTLCommandBuffer.PrivateLoggingBuffer]
//   - [ICaptureMTLCommandBuffer.SetPrivateLoggingBuffer]
//   - [ICaptureMTLCommandBuffer.ProfilingResults]
//   - [ICaptureMTLCommandBuffer.ProtectionOptions]
//   - [ICaptureMTLCommandBuffer.PushDebugGroup]
//   - [ICaptureMTLCommandBuffer.RenderCommandEncoderWithDescriptor]
//   - [ICaptureMTLCommandBuffer.ResourceStateCommandEncoder]
//   - [ICaptureMTLCommandBuffer.ResourceStateCommandEncoderWithDescriptor]
//   - [ICaptureMTLCommandBuffer.RetainedObjects]
//   - [ICaptureMTLCommandBuffer.RetainedReferences]
//   - [ICaptureMTLCommandBuffer.SampledComputeCommandEncoderWithDescriptorProgramInfoBufferCapacity]
//   - [ICaptureMTLCommandBuffer.SampledComputeCommandEncoderWithDispatchTypeProgramInfoBufferCapacity]
//   - [ICaptureMTLCommandBuffer.SampledComputeCommandEncoderWithProgramInfoBufferCapacity]
//   - [ICaptureMTLCommandBuffer.SampledRenderCommandEncoderWithDescriptorProgramInfoBufferCapacity]
//   - [ICaptureMTLCommandBuffer.SetResourceGroupsCount]
//   - [ICaptureMTLCommandBuffer.SetResponsibleTaskIDsCount]
//   - [ICaptureMTLCommandBuffer.SharedIndirectionTable]
//   - [ICaptureMTLCommandBuffer.SetSharedIndirectionTable]
//   - [ICaptureMTLCommandBuffer.Status]
//   - [ICaptureMTLCommandBuffer.StreamReference]
//   - [ICaptureMTLCommandBuffer.Touch]
//   - [ICaptureMTLCommandBuffer.TraceContext]
//   - [ICaptureMTLCommandBuffer.TraceStream]
//   - [ICaptureMTLCommandBuffer.TrackPresent]
//   - [ICaptureMTLCommandBuffer.UnionRetainSet]
//   - [ICaptureMTLCommandBuffer.UseResidencySet]
//   - [ICaptureMTLCommandBuffer.UseResidencySetsCount]
//   - [ICaptureMTLCommandBuffer.UserDictionary]
//   - [ICaptureMTLCommandBuffer.VideoCommandEncoder]
//   - [ICaptureMTLCommandBuffer.WaitUntilCompleted]
//   - [ICaptureMTLCommandBuffer.WaitUntilScheduled]
//   - [ICaptureMTLCommandBuffer.InitWithBaseObjectCaptureCommandQueueFuncRef]
//   - [ICaptureMTLCommandBuffer.DebugDescription]
//   - [ICaptureMTLCommandBuffer.Description]
//   - [ICaptureMTLCommandBuffer.Hash]
//   - [ICaptureMTLCommandBuffer.ListIndex]
//   - [ICaptureMTLCommandBuffer.IsProfilingEnabled]
//   - [ICaptureMTLCommandBuffer.SetProfilingEnabled]
//   - [ICaptureMTLCommandBuffer.Superclass]
type ICaptureMTLCommandBuffer interface {
	objectivec.IObject

	// Topic: Methods

	GPUEndTime() float64
	GPUStartTime() float64
	__waitUntilCompletedAsync(async VoidHandler)
	__waitUntilScheduledAsync(async VoidHandler)
	_encodeDownloadPoint()
	_preCommitWithIndex(index uint64)
	AccelerationStructureCommandEncoder() objectivec.IObject
	AccelerationStructureCommandEncoderPreamble() uint64
	AccelerationStructureCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	AccelerationStructureDescriptorProcessEvent() unsafe.Pointer
	AddCompletedHandler(handler VoidHandler)
	AddPurgedHeap(heap objectivec.IObject)
	AddPurgedResource(resource objectivec.IObject)
	AddRequestsToDownloadQueueWithIndex(queue objectivec.IObject, index uint64)
	AddScheduledHandler(handler VoidHandler)
	GetBaseObject() unsafe.Pointer
	BlitCommandEncoder() objectivec.IObject
	BlitCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	CaptureCommandQueue() ICaptureMTLCommandQueue
	CommandQueue() unsafe.Pointer
	Commit()
	CommitAndHold()
	CommitAndWaitUntilSubmitted() bool
	CommitAndWaitUntilSubmittedWithDeadline(deadline uint64) bool
	CommitWithDeadline(deadline uint64)
	ComputeCommandEncoder() objectivec.IObject
	ComputeCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	ComputeCommandEncoderWithDispatchType(type_ uint64) objectivec.IObject
	ComputeCommandEncoderWithDispatchTypeSubstreamCount(type_ uint64, count uint32) objectivec.IObject
	ConfigWithCommandBufferDescriptor(descriptor objectivec.IObject)
	DeadlineProfile() unsafe.Pointer
	DebugBufferContentsWithLength(length *uint64) unsafe.Pointer
	DebugCommandEncoder() objectivec.IObject
	Device() unsafe.Pointer
	DoCorruptCBSPI(cbspi int32)
	DropResourceGroupsCount(groups []objectivec.IObject, count uint64)
	EncodeCacheHintFinalizeResourceGroupsCount(finalize uint64, groups []objectivec.IObject, count uint64)
	EncodeCacheHintTagResourceGroupsCount(tag uint64, groups []objectivec.IObject, count uint64)
	EncodeConditionalAbortEvent(event objectivec.IObject)
	EncodeDashboardFinalizeForResourceGroupDashboardValueForIndex(group objectivec.IObject, dashboard uint64, value uint64, index uint64)
	EncodeDashboardFinalizeForResourceGroupDashboardValuesIndicesCount(group objectivec.IObject, dashboard uint64, values *uint64, indices []uint64, count uint64)
	EncodeDashboardTagForResourceGroup(group objectivec.IObject)
	EncodeSignalEventValue(event objectivec.IObject, value uint64)
	EncodeSignalEventValueAgentMask(event objectivec.IObject, value uint64, mask uint64)
	EncodeSignalEventScheduledValue(scheduled objectivec.IObject, value uint64)
	EncodeWaitForEventValue(event objectivec.IObject, value uint64)
	EncodeWaitForEventValueTimeout(event objectivec.IObject, value uint64, timeout uint32)
	Enqueue()
	Error() foundation.NSError
	ErrorOptions() uint64
	GlobalTraceObjectID() uint64
	IsCapturing() bool
	IsCommited() bool
	SetIsCommited(value bool)
	IsEnqueued() bool
	KernelEndTime() float64
	KernelStartTime() float64
	Label() string
	SetLabel(value string)
	Logs() unsafe.Pointer
	OriginalObject() objectivec.IObject
	ParallelRenderCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	PopDebugGroup()
	PresentDrawable(drawable objectivec.IObject)
	PresentDrawableAfterMinimumDuration(drawable objectivec.IObject, duration float64)
	PresentDrawableAtTime(drawable objectivec.IObject, time float64)
	PresentDrawableOptions(drawable objectivec.IObject, options objectivec.IObject)
	PresentDrawableUsed() bool
	PrivateData() unsafe.Pointer
	SetPrivateData(value unsafe.Pointer)
	PrivateDataOffset() uint64
	SetPrivateDataOffset(value uint64)
	PrivateLoggingBuffer() unsafe.Pointer
	SetPrivateLoggingBuffer(value unsafe.Pointer)
	ProfilingResults() foundation.INSDictionary
	ProtectionOptions() uint64
	PushDebugGroup(group objectivec.IObject)
	RenderCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	ResourceStateCommandEncoder() objectivec.IObject
	ResourceStateCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	RetainedObjects() foundation.INSSet
	RetainedReferences() bool
	SampledComputeCommandEncoderWithDescriptorProgramInfoBufferCapacity(descriptor objectivec.IObject, buffer unsafe.Pointer, capacity uint64) objectivec.IObject
	SampledComputeCommandEncoderWithDispatchTypeProgramInfoBufferCapacity(type_ uint64, buffer unsafe.Pointer, capacity uint64) objectivec.IObject
	SampledComputeCommandEncoderWithProgramInfoBufferCapacity(buffer unsafe.Pointer, capacity uint64) objectivec.IObject
	SampledRenderCommandEncoderWithDescriptorProgramInfoBufferCapacity(descriptor objectivec.IObject, buffer unsafe.Pointer, capacity uint64) objectivec.IObject
	SetResourceGroupsCount(groups []objectivec.IObject, count uint64)
	SetResponsibleTaskIDsCount(iDs []uint32, count uint32)
	SharedIndirectionTable() bool
	SetSharedIndirectionTable(value bool)
	Status() uint64
	StreamReference() uint64
	Touch()
	TraceContext() *GTTraceContext
	TraceStream() *GTTraceStream
	TrackPresent(present objectivec.IObject)
	UnionRetainSet(set objectivec.IObject)
	UseResidencySet(set objectivec.IObject)
	UseResidencySetsCount(sets []objectivec.IObject, count uint64)
	UserDictionary() foundation.INSDictionary
	VideoCommandEncoder() objectivec.IObject
	WaitUntilCompleted()
	WaitUntilScheduled()
	InitWithBaseObjectCaptureCommandQueueFuncRef(object objectivec.IObject, queue objectivec.IObject, ref GTTraceFuncRef) CaptureMTLCommandBuffer
	DebugDescription() string
	Description() string
	Hash() uint64
	ListIndex() uint64
	IsProfilingEnabled() bool
	SetProfilingEnabled(value bool)
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLCommandBuffer) Init() CaptureMTLCommandBuffer {
	rv := objc.SendIfResponds[CaptureMTLCommandBuffer](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLCommandBuffer) Autorelease() CaptureMTLCommandBuffer {
	rv := objc.SendIfResponds[CaptureMTLCommandBuffer](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLCommandBuffer creates a new CaptureMTLCommandBuffer instance.
func NewCaptureMTLCommandBuffer() CaptureMTLCommandBuffer {
	class := getCaptureMTLCommandBufferClass()
	rv := objc.SendIfResponds[CaptureMTLCommandBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLCommandBufferWithBaseObjectCaptureCommandQueueFuncRef(object objectivec.IObject, queue objectivec.IObject, ref GTTraceFuncRef) CaptureMTLCommandBuffer {
	instance := getCaptureMTLCommandBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureCommandQueue:funcRef:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLCommandBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureCommandQueue:funcRef:"), object, queue, ref)
	return CaptureMTLCommandBufferFromID(rv)
}

func (c CaptureMTLCommandBuffer) __waitUntilCompletedAsync(async VoidHandler) {
	_block0, _ := NewVoidBlock(async)
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("__waitUntilCompletedAsync:"), _block0)
}

// WaitUntilCompletedAsync is an exported wrapper for the private method __waitUntilCompletedAsync.
func (c CaptureMTLCommandBuffer) WaitUntilCompletedAsync(async VoidHandler) error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("__waitUntilCompletedAsync:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "__waitUntilCompletedAsync:"}
		return err
	}
	c.__waitUntilCompletedAsync(async)
	return nil
}

// CanWaitUntilCompletedAsync reports whether the receiver responds to the private selector __waitUntilCompletedAsync:.
func (c CaptureMTLCommandBuffer) CanWaitUntilCompletedAsync() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("__waitUntilCompletedAsync:"))
}
func (c CaptureMTLCommandBuffer) __waitUntilScheduledAsync(async VoidHandler) {
	_block0, _ := NewVoidBlock(async)
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("__waitUntilScheduledAsync:"), _block0)
}

// WaitUntilScheduledAsync is an exported wrapper for the private method __waitUntilScheduledAsync.
func (c CaptureMTLCommandBuffer) WaitUntilScheduledAsync(async VoidHandler) error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("__waitUntilScheduledAsync:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "__waitUntilScheduledAsync:"}
		return err
	}
	c.__waitUntilScheduledAsync(async)
	return nil
}

// CanWaitUntilScheduledAsync reports whether the receiver responds to the private selector __waitUntilScheduledAsync:.
func (c CaptureMTLCommandBuffer) CanWaitUntilScheduledAsync() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("__waitUntilScheduledAsync:"))
}
func (c CaptureMTLCommandBuffer) _encodeDownloadPoint() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_encodeDownloadPoint"))
}

// EncodeDownloadPoint is an exported wrapper for the private method _encodeDownloadPoint.
func (c CaptureMTLCommandBuffer) EncodeDownloadPoint() error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_encodeDownloadPoint")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_encodeDownloadPoint"}
		return err
	}
	c._encodeDownloadPoint()
	return nil
}

// CanEncodeDownloadPoint reports whether the receiver responds to the private selector _encodeDownloadPoint.
func (c CaptureMTLCommandBuffer) CanEncodeDownloadPoint() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_encodeDownloadPoint"))
}
func (c CaptureMTLCommandBuffer) _preCommitWithIndex(index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_preCommitWithIndex:"), index)
}

// PreCommitWithIndex is an exported wrapper for the private method _preCommitWithIndex.
func (c CaptureMTLCommandBuffer) PreCommitWithIndex(index uint64) error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_preCommitWithIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_preCommitWithIndex:"}
		return err
	}
	c._preCommitWithIndex(index)
	return nil
}

// CanPreCommitWithIndex reports whether the receiver responds to the private selector _preCommitWithIndex:.
func (c CaptureMTLCommandBuffer) CanPreCommitWithIndex() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_preCommitWithIndex:"))
}
func (c CaptureMTLCommandBuffer) AccelerationStructureCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("accelerationStructureCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) AccelerationStructureCommandEncoderPreamble() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("accelerationStructureCommandEncoderPreamble"))
	return rv
}
func (c CaptureMTLCommandBuffer) AccelerationStructureCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("accelerationStructureCommandEncoderWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) AddCompletedHandler(handler VoidHandler) {
	_block0, _ := NewVoidBlock(handler)
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addCompletedHandler:"), _block0)
}
func (c CaptureMTLCommandBuffer) AddPurgedHeap(heap objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addPurgedHeap:"), heap)
}
func (c CaptureMTLCommandBuffer) AddPurgedResource(resource objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addPurgedResource:"), resource)
}
func (c CaptureMTLCommandBuffer) AddRequestsToDownloadQueueWithIndex(queue objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addRequestsToDownloadQueue:withIndex:"), queue, index)
}
func (c CaptureMTLCommandBuffer) AddScheduledHandler(handler VoidHandler) {
	_block0, _ := NewVoidBlock(handler)
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addScheduledHandler:"), _block0)
}
func (c CaptureMTLCommandBuffer) BlitCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("blitCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) BlitCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("blitCommandEncoderWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) Commit() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("commit"))
}
func (c CaptureMTLCommandBuffer) CommitAndHold() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("commitAndHold"))
}
func (c CaptureMTLCommandBuffer) CommitAndWaitUntilSubmitted() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("commitAndWaitUntilSubmitted"))
	return rv
}
func (c CaptureMTLCommandBuffer) CommitAndWaitUntilSubmittedWithDeadline(deadline uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("commitAndWaitUntilSubmittedWithDeadline:"), deadline)
	return rv
}
func (c CaptureMTLCommandBuffer) CommitWithDeadline(deadline uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("commitWithDeadline:"), deadline)
}
func (c CaptureMTLCommandBuffer) ComputeCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("computeCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) ComputeCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("computeCommandEncoderWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) ComputeCommandEncoderWithDispatchType(type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("computeCommandEncoderWithDispatchType:"), type_)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) ComputeCommandEncoderWithDispatchTypeSubstreamCount(type_ uint64, count uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("computeCommandEncoderWithDispatchType:substreamCount:"), type_, count)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) ConfigWithCommandBufferDescriptor(descriptor objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("configWithCommandBufferDescriptor:"), descriptor)
}
func (c CaptureMTLCommandBuffer) DebugBufferContentsWithLength(length *uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("debugBufferContentsWithLength:"), unsafe.Pointer(length))
	return rv
}
func (c CaptureMTLCommandBuffer) DebugCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) DoCorruptCBSPI(cbspi int32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("doCorruptCBSPI:"), cbspi)
}
func (c CaptureMTLCommandBuffer) DropResourceGroupsCount(groups []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("dropResourceGroups:count:"), objc.CArray(groups), count)
}
func (c CaptureMTLCommandBuffer) EncodeCacheHintFinalizeResourceGroupsCount(finalize uint64, groups []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeCacheHintFinalize:resourceGroups:count:"), finalize, objc.CArray(groups), count)
}
func (c CaptureMTLCommandBuffer) EncodeCacheHintTagResourceGroupsCount(tag uint64, groups []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeCacheHintTag:resourceGroups:count:"), tag, objc.CArray(groups), count)
}
func (c CaptureMTLCommandBuffer) EncodeConditionalAbortEvent(event objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeConditionalAbortEvent:"), event)
}
func (c CaptureMTLCommandBuffer) EncodeDashboardFinalizeForResourceGroupDashboardValueForIndex(group objectivec.IObject, dashboard uint64, value uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeDashboardFinalizeForResourceGroup:dashboard:value:forIndex:"), group, dashboard, value, index)
}
func (c CaptureMTLCommandBuffer) EncodeDashboardFinalizeForResourceGroupDashboardValuesIndicesCount(group objectivec.IObject, dashboard uint64, values *uint64, indices []uint64, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeDashboardFinalizeForResourceGroup:dashboard:values:indices:count:"), group, dashboard, objc.CArray(values), objc.CArray(indices), count)
}
func (c CaptureMTLCommandBuffer) EncodeDashboardTagForResourceGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeDashboardTagForResourceGroup:"), group)
}
func (c CaptureMTLCommandBuffer) EncodeSignalEventValue(event objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeSignalEvent:value:"), event, value)
}
func (c CaptureMTLCommandBuffer) EncodeSignalEventValueAgentMask(event objectivec.IObject, value uint64, mask uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeSignalEvent:value:agentMask:"), event, value, mask)
}
func (c CaptureMTLCommandBuffer) EncodeSignalEventScheduledValue(scheduled objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeSignalEventScheduled:value:"), scheduled, value)
}
func (c CaptureMTLCommandBuffer) EncodeWaitForEventValue(event objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeWaitForEvent:value:"), event, value)
}
func (c CaptureMTLCommandBuffer) EncodeWaitForEventValueTimeout(event objectivec.IObject, value uint64, timeout uint32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeWaitForEvent:value:timeout:"), event, value, timeout)
}
func (c CaptureMTLCommandBuffer) Enqueue() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("enqueue"))
}
func (c CaptureMTLCommandBuffer) IsEnqueued() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isEnqueued"))
	return rv
}
func (c CaptureMTLCommandBuffer) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) ParallelRenderCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("parallelRenderCommandEncoderWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) PopDebugGroup() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("popDebugGroup"))
}
func (c CaptureMTLCommandBuffer) PresentDrawable(drawable objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("presentDrawable:"), drawable)
}
func (c CaptureMTLCommandBuffer) PresentDrawableAfterMinimumDuration(drawable objectivec.IObject, duration float64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("presentDrawable:afterMinimumDuration:"), drawable, duration)
}
func (c CaptureMTLCommandBuffer) PresentDrawableAtTime(drawable objectivec.IObject, time float64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("presentDrawable:atTime:"), drawable, time)
}
func (c CaptureMTLCommandBuffer) PresentDrawableOptions(drawable objectivec.IObject, options objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("presentDrawable:options:"), drawable, options)
}
func (c CaptureMTLCommandBuffer) ProtectionOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("protectionOptions"))
	return rv
}
func (c CaptureMTLCommandBuffer) PushDebugGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("pushDebugGroup:"), group)
}
func (c CaptureMTLCommandBuffer) RenderCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("renderCommandEncoderWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) ResourceStateCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("resourceStateCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) ResourceStateCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("resourceStateCommandEncoderWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) SampledComputeCommandEncoderWithDescriptorProgramInfoBufferCapacity(descriptor objectivec.IObject, buffer unsafe.Pointer, capacity uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("sampledComputeCommandEncoderWithDescriptor:programInfoBuffer:capacity:"), descriptor, buffer, capacity)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) SampledComputeCommandEncoderWithDispatchTypeProgramInfoBufferCapacity(type_ uint64, buffer unsafe.Pointer, capacity uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("sampledComputeCommandEncoderWithDispatchType:programInfoBuffer:capacity:"), type_, buffer, capacity)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) SampledComputeCommandEncoderWithProgramInfoBufferCapacity(buffer unsafe.Pointer, capacity uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("sampledComputeCommandEncoderWithProgramInfoBuffer:capacity:"), buffer, capacity)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) SampledRenderCommandEncoderWithDescriptorProgramInfoBufferCapacity(descriptor objectivec.IObject, buffer unsafe.Pointer, capacity uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("sampledRenderCommandEncoderWithDescriptor:programInfoBuffer:capacity:"), descriptor, buffer, capacity)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) SetResourceGroupsCount(groups []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setResourceGroups:count:"), objc.CArray(groups), count)
}
func (c CaptureMTLCommandBuffer) SetResponsibleTaskIDsCount(iDs []uint32, count uint32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setResponsibleTaskIDs:count:"), objc.CArray(iDs), count)
}
func (c CaptureMTLCommandBuffer) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLCommandBuffer) TrackPresent(present objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("trackPresent:"), present)
}
func (c CaptureMTLCommandBuffer) UnionRetainSet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("unionRetainSet:"), set)
}
func (c CaptureMTLCommandBuffer) UseResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("useResidencySet:"), set)
}
func (c CaptureMTLCommandBuffer) UseResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("useResidencySets:count:"), objc.CArray(sets), count)
}
func (c CaptureMTLCommandBuffer) VideoCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("videoCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandBuffer) WaitUntilCompleted() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitUntilCompleted"))
}
func (c CaptureMTLCommandBuffer) WaitUntilScheduled() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitUntilScheduled"))
}
func (c CaptureMTLCommandBuffer) InitWithBaseObjectCaptureCommandQueueFuncRef(object objectivec.IObject, queue objectivec.IObject, ref GTTraceFuncRef) CaptureMTLCommandBuffer {
	rv := objc.SendIfResponds[CaptureMTLCommandBuffer](c.ID, objc.Sel("initWithBaseObject:captureCommandQueue:funcRef:"), object, queue, ref)
	return rv
}

func (c CaptureMTLCommandBuffer) GPUEndTime() float64 {
	rv := objc.SendIfResponds[float64](c.ID, objc.Sel("GPUEndTime"))
	return rv
}
func (c CaptureMTLCommandBuffer) GPUStartTime() float64 {
	rv := objc.SendIfResponds[float64](c.ID, objc.Sel("GPUStartTime"))
	return rv
}
func (c CaptureMTLCommandBuffer) AccelerationStructureDescriptorProcessEvent() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("accelerationStructureDescriptorProcessEvent"))
	return rv
}
func (c CaptureMTLCommandBuffer) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLCommandBuffer) CaptureCommandQueue() ICaptureMTLCommandQueue {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("captureCommandQueue"))
	return CaptureMTLCommandQueueFromID(objc.ID(rv))
}
func (c CaptureMTLCommandBuffer) CommandQueue() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("commandQueue"))
	return rv
}
func (c CaptureMTLCommandBuffer) DeadlineProfile() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("deadlineProfile"))
	return rv
}
func (c CaptureMTLCommandBuffer) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLCommandBuffer) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLCommandBuffer) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLCommandBuffer) Error() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("error"))
	return foundation.NSErrorFromID(objc.ID(rv))
}
func (c CaptureMTLCommandBuffer) ErrorOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("errorOptions"))
	return rv
}
func (c CaptureMTLCommandBuffer) GlobalTraceObjectID() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("globalTraceObjectID"))
	return rv
}
func (c CaptureMTLCommandBuffer) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLCommandBuffer) IsCapturing() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isCapturing"))
	return rv
}
func (c CaptureMTLCommandBuffer) IsCommited() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isCommited"))
	return rv
}
func (c CaptureMTLCommandBuffer) SetIsCommited(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setIsCommited:"), value)
}
func (c CaptureMTLCommandBuffer) KernelEndTime() float64 {
	rv := objc.SendIfResponds[float64](c.ID, objc.Sel("kernelEndTime"))
	return rv
}
func (c CaptureMTLCommandBuffer) KernelStartTime() float64 {
	rv := objc.SendIfResponds[float64](c.ID, objc.Sel("kernelStartTime"))
	return rv
}
func (c CaptureMTLCommandBuffer) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLCommandBuffer) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLCommandBuffer) ListIndex() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getListIndex"))
	return rv
}
func (c CaptureMTLCommandBuffer) Logs() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("logs"))
	return rv
}
func (c CaptureMTLCommandBuffer) PresentDrawableUsed() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("presentDrawableUsed"))
	return rv
}
func (c CaptureMTLCommandBuffer) PrivateData() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("privateData"))
	return rv
}
func (c CaptureMTLCommandBuffer) SetPrivateData(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setPrivateData:"), value)
}
func (c CaptureMTLCommandBuffer) PrivateDataOffset() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("privateDataOffset"))
	return rv
}
func (c CaptureMTLCommandBuffer) SetPrivateDataOffset(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setPrivateDataOffset:"), value)
}
func (c CaptureMTLCommandBuffer) PrivateLoggingBuffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("privateLoggingBuffer"))
	return rv
}
func (c CaptureMTLCommandBuffer) SetPrivateLoggingBuffer(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setPrivateLoggingBuffer:"), value)
}
func (c CaptureMTLCommandBuffer) IsProfilingEnabled() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isProfilingEnabled"))
	return rv
}
func (c CaptureMTLCommandBuffer) SetProfilingEnabled(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setProfilingEnabled:"), value)
}
func (c CaptureMTLCommandBuffer) ProfilingResults() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("profilingResults"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (c CaptureMTLCommandBuffer) RetainedObjects() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("retainedObjects"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (c CaptureMTLCommandBuffer) RetainedReferences() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("retainedReferences"))
	return rv
}
func (c CaptureMTLCommandBuffer) SharedIndirectionTable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("sharedIndirectionTable"))
	return rv
}
func (c CaptureMTLCommandBuffer) SetSharedIndirectionTable(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSharedIndirectionTable:"), value)
}
func (c CaptureMTLCommandBuffer) Status() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("status"))
	return rv
}
func (c CaptureMTLCommandBuffer) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLCommandBuffer) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLCommandBuffer) TraceContext() *GTTraceContext {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceContext"))
	return (*GTTraceContext)(rv)
}
func (c CaptureMTLCommandBuffer) TraceStream() *GTTraceStream {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceStream"))
	return (*GTTraceStream)(rv)
}
func (c CaptureMTLCommandBuffer) UserDictionary() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("userDictionary"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// __waitUntilCompletedAsyncSync is a synchronous wrapper around [CaptureMTLCommandBuffer.__waitUntilCompletedAsync].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLCommandBuffer) __waitUntilCompletedAsyncSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	c.__waitUntilCompletedAsync(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// __waitUntilScheduledAsyncSync is a synchronous wrapper around [CaptureMTLCommandBuffer.__waitUntilScheduledAsync].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLCommandBuffer) __waitUntilScheduledAsyncSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	c.__waitUntilScheduledAsync(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// AddCompletedHandlerSync is a synchronous wrapper around [CaptureMTLCommandBuffer.AddCompletedHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLCommandBuffer) AddCompletedHandlerSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	c.AddCompletedHandler(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// AddScheduledHandlerSync is a synchronous wrapper around [CaptureMTLCommandBuffer.AddScheduledHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLCommandBuffer) AddScheduledHandlerSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	c.AddScheduledHandler(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
