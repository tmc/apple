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

// The class instance for the [CaptureMTLCommandQueue] class.
var (
	_CaptureMTLCommandQueueClass     CaptureMTLCommandQueueClass
	_CaptureMTLCommandQueueClassOnce sync.Once
)

func getCaptureMTLCommandQueueClass() CaptureMTLCommandQueueClass {
	_CaptureMTLCommandQueueClassOnce.Do(func() {
		_CaptureMTLCommandQueueClass = CaptureMTLCommandQueueClass{class: objc.GetClass("CaptureMTLCommandQueue")}
	})
	return _CaptureMTLCommandQueueClass
}

// GetCaptureMTLCommandQueueClass returns the class object for CaptureMTLCommandQueue.
func GetCaptureMTLCommandQueueClass() CaptureMTLCommandQueueClass {
	return getCaptureMTLCommandQueueClass()
}

type CaptureMTLCommandQueueClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLCommandQueueClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLCommandQueueClass) Alloc() CaptureMTLCommandQueue {
	rv := objc.SendIfResponds[CaptureMTLCommandQueue](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLCommandQueue.StatLocations]
//   - [CaptureMTLCommandQueue.SetStatLocations]
//   - [CaptureMTLCommandQueue.StatOptions]
//   - [CaptureMTLCommandQueue.SetStatOptions]
//   - [CaptureMTLCommandQueue.AccelerationStructureDescriptorDownloadQueue]
//   - [CaptureMTLCommandQueue.AddPerfSampleHandler]
//   - [CaptureMTLCommandQueue.AddResidencySet]
//   - [CaptureMTLCommandQueue.AddResidencySetsCount]
//   - [CaptureMTLCommandQueue.AvailableCounters]
//   - [CaptureMTLCommandQueue.AvailableCountersAndDict]
//   - [CaptureMTLCommandQueue.BackgroundTrackingPID]
//   - [CaptureMTLCommandQueue.SetBackgroundTrackingPID]
//   - [CaptureMTLCommandQueue.GetBaseObject]
//   - [CaptureMTLCommandQueue.CaptureDevice]
//   - [CaptureMTLCommandQueue.CommandBuffer]
//   - [CaptureMTLCommandQueue.CommandBufferWithDescriptor]
//   - [CaptureMTLCommandQueue.CommandBufferWithUnretainedReferences]
//   - [CaptureMTLCommandQueue.CommitCommandBufferWithIndex]
//   - [CaptureMTLCommandQueue.CommitQueue]
//   - [CaptureMTLCommandQueue.CommitSynchronously]
//   - [CaptureMTLCommandQueue.CommitsWithQoS]
//   - [CaptureMTLCommandQueue.CompletionQueue]
//   - [CaptureMTLCommandQueue.CounterInfo]
//   - [CaptureMTLCommandQueue.SetCounterInfo]
//   - [CaptureMTLCommandQueue.Device]
//   - [CaptureMTLCommandQueue.DisableCrossQueueHazardTracking]
//   - [CaptureMTLCommandQueue.DownloadQueue]
//   - [CaptureMTLCommandQueue.EnqueueCommandBuffer]
//   - [CaptureMTLCommandQueue.EnqueuedCommandBuffers]
//   - [CaptureMTLCommandQueue.ExecutionEnabled]
//   - [CaptureMTLCommandQueue.SetExecutionEnabled]
//   - [CaptureMTLCommandQueue.Finish]
//   - [CaptureMTLCommandQueue.GetBackgroundGPUPriority]
//   - [CaptureMTLCommandQueue.GetGPUPriority]
//   - [CaptureMTLCommandQueue.GetRequestedCounters]
//   - [CaptureMTLCommandQueue.InsertDebugCaptureBoundary]
//   - [CaptureMTLCommandQueue.IsOpenGLQueue]
//   - [CaptureMTLCommandQueue.Label]
//   - [CaptureMTLCommandQueue.SetLabel]
//   - [CaptureMTLCommandQueue.MaxCommandBufferCount]
//   - [CaptureMTLCommandQueue.NumInternalSampleCounters]
//   - [CaptureMTLCommandQueue.SetNumInternalSampleCounters]
//   - [CaptureMTLCommandQueue.NumRequestedCounters]
//   - [CaptureMTLCommandQueue.SetNumRequestedCounters]
//   - [CaptureMTLCommandQueue.OriginalObject]
//   - [CaptureMTLCommandQueue.QosLevel]
//   - [CaptureMTLCommandQueue.RemoveResidencySet]
//   - [CaptureMTLCommandQueue.RemoveResidencySetsCount]
//   - [CaptureMTLCommandQueue.RequestCounters]
//   - [CaptureMTLCommandQueue.RequestCountersWithIndex]
//   - [CaptureMTLCommandQueue.SetBackgroundGPUPriority]
//   - [CaptureMTLCommandQueue.SetBackgroundGPUPriorityOffset]
//   - [CaptureMTLCommandQueue.SetCompletionQueue]
//   - [CaptureMTLCommandQueue.SetGPUPriority]
//   - [CaptureMTLCommandQueue.SetGPUPriorityOffset]
//   - [CaptureMTLCommandQueue.SetSubmissionQueue]
//   - [CaptureMTLCommandQueue.SkipRender]
//   - [CaptureMTLCommandQueue.SetSkipRender]
//   - [CaptureMTLCommandQueue.StreamReference]
//   - [CaptureMTLCommandQueue.SubdivideCounterList]
//   - [CaptureMTLCommandQueue.Touch]
//   - [CaptureMTLCommandQueue.TraceContext]
//   - [CaptureMTLCommandQueue.TraceStream]
//   - [CaptureMTLCommandQueue.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLCommandQueue.IsStatEnabled]
//   - [CaptureMTLCommandQueue.SetStatEnabled]
//   - [CaptureMTLCommandQueue.DebugDescription]
//   - [CaptureMTLCommandQueue.Description]
//   - [CaptureMTLCommandQueue.Hash]
//   - [CaptureMTLCommandQueue.IsProfilingEnabled]
//   - [CaptureMTLCommandQueue.SetProfilingEnabled]
//   - [CaptureMTLCommandQueue.Superclass]
type CaptureMTLCommandQueue struct {
	objectivec.Object
}

// CaptureMTLCommandQueueFromID constructs a [CaptureMTLCommandQueue] from an objc.ID.
func CaptureMTLCommandQueueFromID(id objc.ID) CaptureMTLCommandQueue {
	return CaptureMTLCommandQueue{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLCommandQueue implements ICaptureMTLCommandQueue.
var _ ICaptureMTLCommandQueue = CaptureMTLCommandQueue{}

// An interface definition for the [CaptureMTLCommandQueue] class.
//
// # Methods
//
//   - [ICaptureMTLCommandQueue.StatLocations]
//   - [ICaptureMTLCommandQueue.SetStatLocations]
//   - [ICaptureMTLCommandQueue.StatOptions]
//   - [ICaptureMTLCommandQueue.SetStatOptions]
//   - [ICaptureMTLCommandQueue.AccelerationStructureDescriptorDownloadQueue]
//   - [ICaptureMTLCommandQueue.AddPerfSampleHandler]
//   - [ICaptureMTLCommandQueue.AddResidencySet]
//   - [ICaptureMTLCommandQueue.AddResidencySetsCount]
//   - [ICaptureMTLCommandQueue.AvailableCounters]
//   - [ICaptureMTLCommandQueue.AvailableCountersAndDict]
//   - [ICaptureMTLCommandQueue.BackgroundTrackingPID]
//   - [ICaptureMTLCommandQueue.SetBackgroundTrackingPID]
//   - [ICaptureMTLCommandQueue.GetBaseObject]
//   - [ICaptureMTLCommandQueue.CaptureDevice]
//   - [ICaptureMTLCommandQueue.CommandBuffer]
//   - [ICaptureMTLCommandQueue.CommandBufferWithDescriptor]
//   - [ICaptureMTLCommandQueue.CommandBufferWithUnretainedReferences]
//   - [ICaptureMTLCommandQueue.CommitCommandBufferWithIndex]
//   - [ICaptureMTLCommandQueue.CommitQueue]
//   - [ICaptureMTLCommandQueue.CommitSynchronously]
//   - [ICaptureMTLCommandQueue.CommitsWithQoS]
//   - [ICaptureMTLCommandQueue.CompletionQueue]
//   - [ICaptureMTLCommandQueue.CounterInfo]
//   - [ICaptureMTLCommandQueue.SetCounterInfo]
//   - [ICaptureMTLCommandQueue.Device]
//   - [ICaptureMTLCommandQueue.DisableCrossQueueHazardTracking]
//   - [ICaptureMTLCommandQueue.DownloadQueue]
//   - [ICaptureMTLCommandQueue.EnqueueCommandBuffer]
//   - [ICaptureMTLCommandQueue.EnqueuedCommandBuffers]
//   - [ICaptureMTLCommandQueue.ExecutionEnabled]
//   - [ICaptureMTLCommandQueue.SetExecutionEnabled]
//   - [ICaptureMTLCommandQueue.Finish]
//   - [ICaptureMTLCommandQueue.GetBackgroundGPUPriority]
//   - [ICaptureMTLCommandQueue.GetGPUPriority]
//   - [ICaptureMTLCommandQueue.GetRequestedCounters]
//   - [ICaptureMTLCommandQueue.InsertDebugCaptureBoundary]
//   - [ICaptureMTLCommandQueue.IsOpenGLQueue]
//   - [ICaptureMTLCommandQueue.Label]
//   - [ICaptureMTLCommandQueue.SetLabel]
//   - [ICaptureMTLCommandQueue.MaxCommandBufferCount]
//   - [ICaptureMTLCommandQueue.NumInternalSampleCounters]
//   - [ICaptureMTLCommandQueue.SetNumInternalSampleCounters]
//   - [ICaptureMTLCommandQueue.NumRequestedCounters]
//   - [ICaptureMTLCommandQueue.SetNumRequestedCounters]
//   - [ICaptureMTLCommandQueue.OriginalObject]
//   - [ICaptureMTLCommandQueue.QosLevel]
//   - [ICaptureMTLCommandQueue.RemoveResidencySet]
//   - [ICaptureMTLCommandQueue.RemoveResidencySetsCount]
//   - [ICaptureMTLCommandQueue.RequestCounters]
//   - [ICaptureMTLCommandQueue.RequestCountersWithIndex]
//   - [ICaptureMTLCommandQueue.SetBackgroundGPUPriority]
//   - [ICaptureMTLCommandQueue.SetBackgroundGPUPriorityOffset]
//   - [ICaptureMTLCommandQueue.SetCompletionQueue]
//   - [ICaptureMTLCommandQueue.SetGPUPriority]
//   - [ICaptureMTLCommandQueue.SetGPUPriorityOffset]
//   - [ICaptureMTLCommandQueue.SetSubmissionQueue]
//   - [ICaptureMTLCommandQueue.SkipRender]
//   - [ICaptureMTLCommandQueue.SetSkipRender]
//   - [ICaptureMTLCommandQueue.StreamReference]
//   - [ICaptureMTLCommandQueue.SubdivideCounterList]
//   - [ICaptureMTLCommandQueue.Touch]
//   - [ICaptureMTLCommandQueue.TraceContext]
//   - [ICaptureMTLCommandQueue.TraceStream]
//   - [ICaptureMTLCommandQueue.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLCommandQueue.IsStatEnabled]
//   - [ICaptureMTLCommandQueue.SetStatEnabled]
//   - [ICaptureMTLCommandQueue.DebugDescription]
//   - [ICaptureMTLCommandQueue.Description]
//   - [ICaptureMTLCommandQueue.Hash]
//   - [ICaptureMTLCommandQueue.IsProfilingEnabled]
//   - [ICaptureMTLCommandQueue.SetProfilingEnabled]
//   - [ICaptureMTLCommandQueue.Superclass]
type ICaptureMTLCommandQueue interface {
	objectivec.IObject

	// Topic: Methods

	StatLocations() uint64
	SetStatLocations(value uint64)
	StatOptions() uint64
	SetStatOptions(value uint64)
	AccelerationStructureDescriptorDownloadQueue() unsafe.Pointer
	AddPerfSampleHandler(handler VoidHandler)
	AddResidencySet(set objectivec.IObject)
	AddResidencySetsCount(sets []objectivec.IObject, count uint64)
	AvailableCounters() objectivec.IObject
	AvailableCountersAndDict() objectivec.IObject
	BackgroundTrackingPID() int32
	SetBackgroundTrackingPID(value int32)
	GetBaseObject() unsafe.Pointer
	CaptureDevice() ICaptureMTLDevice
	CommandBuffer() objectivec.IObject
	CommandBufferWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	CommandBufferWithUnretainedReferences() objectivec.IObject
	CommitCommandBufferWithIndex(buffer objectivec.IObject, index uint64)
	CommitQueue() objectivec.Object
	CommitSynchronously() bool
	CommitsWithQoS() bool
	CompletionQueue() objectivec.Object
	CounterInfo() foundation.INSDictionary
	SetCounterInfo(value foundation.INSDictionary)
	Device() unsafe.Pointer
	DisableCrossQueueHazardTracking() bool
	DownloadQueue() unsafe.Pointer
	EnqueueCommandBuffer(buffer objectivec.IObject)
	EnqueuedCommandBuffers() foundation.INSArray
	ExecutionEnabled() bool
	SetExecutionEnabled(value bool)
	Finish()
	GetBackgroundGPUPriority() uint64
	GetGPUPriority() uint64
	GetRequestedCounters() objectivec.IObject
	InsertDebugCaptureBoundary()
	IsOpenGLQueue() bool
	Label() string
	SetLabel(value string)
	MaxCommandBufferCount() uint64
	NumInternalSampleCounters() uint64
	SetNumInternalSampleCounters(value uint64)
	NumRequestedCounters() uint64
	SetNumRequestedCounters(value uint64)
	OriginalObject() objectivec.IObject
	QosLevel() uint64
	RemoveResidencySet(set objectivec.IObject)
	RemoveResidencySetsCount(sets []objectivec.IObject, count uint64)
	RequestCounters(counters objectivec.IObject) int32
	RequestCountersWithIndex(counters objectivec.IObject, index uint64) int32
	SetBackgroundGPUPriority(gPUPriority uint64) bool
	SetBackgroundGPUPriorityOffset(gPUPriority uint64, offset uint16) bool
	SetCompletionQueue(queue objectivec.IObject)
	SetGPUPriority(gPUPriority uint64) bool
	SetGPUPriorityOffset(gPUPriority uint64, offset uint16) bool
	SetSubmissionQueue(queue objectivec.IObject)
	SkipRender() bool
	SetSkipRender(value bool)
	StreamReference() uint64
	SubdivideCounterList(list objectivec.IObject) objectivec.IObject
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLCommandQueue
	IsStatEnabled() bool
	SetStatEnabled(value bool)
	DebugDescription() string
	Description() string
	Hash() uint64
	IsProfilingEnabled() bool
	SetProfilingEnabled(value bool)
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLCommandQueue) Init() CaptureMTLCommandQueue {
	rv := objc.SendIfResponds[CaptureMTLCommandQueue](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLCommandQueue) Autorelease() CaptureMTLCommandQueue {
	rv := objc.SendIfResponds[CaptureMTLCommandQueue](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLCommandQueue creates a new CaptureMTLCommandQueue instance.
func NewCaptureMTLCommandQueue() CaptureMTLCommandQueue {
	class := getCaptureMTLCommandQueueClass()
	rv := objc.SendIfResponds[CaptureMTLCommandQueue](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLCommandQueueWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLCommandQueue {
	instance := getCaptureMTLCommandQueueClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLCommandQueue{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLCommandQueueFromID(rv)
}

func (c CaptureMTLCommandQueue) AddPerfSampleHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addPerfSampleHandler:"), _block0)
}
func (c CaptureMTLCommandQueue) AddResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addResidencySet:"), set)
}
func (c CaptureMTLCommandQueue) AddResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addResidencySets:count:"), objc.CArray(sets), count)
}
func (c CaptureMTLCommandQueue) AvailableCounters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("availableCounters"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandQueue) AvailableCountersAndDict() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("availableCountersAndDict"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandQueue) CommandBuffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("commandBuffer"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandQueue) CommandBufferWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("commandBufferWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandQueue) CommandBufferWithUnretainedReferences() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("commandBufferWithUnretainedReferences"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandQueue) CommitCommandBufferWithIndex(buffer objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("commitCommandBuffer:withIndex:"), buffer, index)
}
func (c CaptureMTLCommandQueue) EnqueueCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("enqueueCommandBuffer:"), buffer)
}
func (c CaptureMTLCommandQueue) Finish() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("finish"))
}
func (c CaptureMTLCommandQueue) GetBackgroundGPUPriority() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getBackgroundGPUPriority"))
	return rv
}
func (c CaptureMTLCommandQueue) GetGPUPriority() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getGPUPriority"))
	return rv
}
func (c CaptureMTLCommandQueue) GetRequestedCounters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("getRequestedCounters"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandQueue) InsertDebugCaptureBoundary() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("insertDebugCaptureBoundary"))
}
func (c CaptureMTLCommandQueue) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandQueue) RemoveResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("removeResidencySet:"), set)
}
func (c CaptureMTLCommandQueue) RemoveResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("removeResidencySets:count:"), objc.CArray(sets), count)
}
func (c CaptureMTLCommandQueue) RequestCounters(counters objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("requestCounters:"), counters)
	return rv
}
func (c CaptureMTLCommandQueue) RequestCountersWithIndex(counters objectivec.IObject, index uint64) int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("requestCounters:withIndex:"), counters, index)
	return rv
}
func (c CaptureMTLCommandQueue) SetBackgroundGPUPriority(gPUPriority uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setBackgroundGPUPriority:"), gPUPriority)
	return rv
}
func (c CaptureMTLCommandQueue) SetBackgroundGPUPriorityOffset(gPUPriority uint64, offset uint16) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setBackgroundGPUPriority:offset:"), gPUPriority, offset)
	return rv
}
func (c CaptureMTLCommandQueue) SetCompletionQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setCompletionQueue:"), queue)
}
func (c CaptureMTLCommandQueue) SetGPUPriority(gPUPriority uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setGPUPriority:"), gPUPriority)
	return rv
}
func (c CaptureMTLCommandQueue) SetGPUPriorityOffset(gPUPriority uint64, offset uint16) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setGPUPriority:offset:"), gPUPriority, offset)
	return rv
}
func (c CaptureMTLCommandQueue) SetSubmissionQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSubmissionQueue:"), queue)
}
func (c CaptureMTLCommandQueue) SubdivideCounterList(list objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("subdivideCounterList:"), list)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandQueue) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLCommandQueue) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLCommandQueue {
	rv := objc.SendIfResponds[CaptureMTLCommandQueue](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLCommandQueue) IsStatEnabled() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isStatEnabled"))
	return rv
}
func (c CaptureMTLCommandQueue) SetStatEnabled(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setStatEnabled:"), value)
}
func (c CaptureMTLCommandQueue) StatLocations() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getStatLocations"))
	return rv
}
func (c CaptureMTLCommandQueue) SetStatLocations(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setStatLocations:"), value)
}
func (c CaptureMTLCommandQueue) StatOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getStatOptions"))
	return rv
}
func (c CaptureMTLCommandQueue) SetStatOptions(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setStatOptions:"), value)
}
func (c CaptureMTLCommandQueue) AccelerationStructureDescriptorDownloadQueue() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("accelerationStructureDescriptorDownloadQueue"))
	return rv
}
func (c CaptureMTLCommandQueue) BackgroundTrackingPID() int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("backgroundTrackingPID"))
	return rv
}
func (c CaptureMTLCommandQueue) SetBackgroundTrackingPID(value int32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setBackgroundTrackingPID:"), value)
}
func (c CaptureMTLCommandQueue) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLCommandQueue) CaptureDevice() ICaptureMTLDevice {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("captureDevice"))
	return CaptureMTLDeviceFromID(objc.ID(rv))
}
func (c CaptureMTLCommandQueue) CommitQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("commitQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (c CaptureMTLCommandQueue) CommitSynchronously() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("commitSynchronously"))
	return rv
}
func (c CaptureMTLCommandQueue) CommitsWithQoS() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("commitsWithQoS"))
	return rv
}
func (c CaptureMTLCommandQueue) CompletionQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("completionQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (c CaptureMTLCommandQueue) CounterInfo() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("counterInfo"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (c CaptureMTLCommandQueue) SetCounterInfo(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setCounterInfo:"), value)
}
func (c CaptureMTLCommandQueue) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLCommandQueue) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLCommandQueue) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLCommandQueue) DisableCrossQueueHazardTracking() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("disableCrossQueueHazardTracking"))
	return rv
}
func (c CaptureMTLCommandQueue) DownloadQueue() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("downloadQueue"))
	return rv
}
func (c CaptureMTLCommandQueue) EnqueuedCommandBuffers() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("enqueuedCommandBuffers"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLCommandQueue) ExecutionEnabled() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("executionEnabled"))
	return rv
}
func (c CaptureMTLCommandQueue) SetExecutionEnabled(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setExecutionEnabled:"), value)
}
func (c CaptureMTLCommandQueue) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLCommandQueue) IsOpenGLQueue() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isOpenGLQueue"))
	return rv
}
func (c CaptureMTLCommandQueue) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLCommandQueue) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLCommandQueue) MaxCommandBufferCount() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxCommandBufferCount"))
	return rv
}
func (c CaptureMTLCommandQueue) NumInternalSampleCounters() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("numInternalSampleCounters"))
	return rv
}
func (c CaptureMTLCommandQueue) SetNumInternalSampleCounters(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setNumInternalSampleCounters:"), value)
}
func (c CaptureMTLCommandQueue) NumRequestedCounters() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("numRequestedCounters"))
	return rv
}
func (c CaptureMTLCommandQueue) SetNumRequestedCounters(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setNumRequestedCounters:"), value)
}
func (c CaptureMTLCommandQueue) IsProfilingEnabled() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isProfilingEnabled"))
	return rv
}
func (c CaptureMTLCommandQueue) SetProfilingEnabled(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setProfilingEnabled:"), value)
}
func (c CaptureMTLCommandQueue) QosLevel() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("qosLevel"))
	return rv
}
func (c CaptureMTLCommandQueue) SkipRender() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("skipRender"))
	return rv
}
func (c CaptureMTLCommandQueue) SetSkipRender(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSkipRender:"), value)
}
func (c CaptureMTLCommandQueue) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLCommandQueue) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLCommandQueue) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLCommandQueue) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

// AddPerfSampleHandlerSync is a synchronous wrapper around [CaptureMTLCommandQueue.AddPerfSampleHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLCommandQueue) AddPerfSampleHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	c.AddPerfSampleHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
