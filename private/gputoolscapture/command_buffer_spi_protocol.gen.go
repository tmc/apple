// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLCommandBufferSPI protocol.
type MTLCommandBufferSPI interface {
	objectivec.IObject

	// GPUEndTime protocol.
	GPUEndTime() float64

	// GPUStartTime protocol.
	GPUStartTime() float64

	// AddPurgedHeap protocol.
	AddPurgedHeap(heap objectivec.IObject)

	// AddPurgedResource protocol.
	AddPurgedResource(resource objectivec.IObject)

	// CommitAndHold protocol.
	CommitAndHold()

	// CommitAndWaitUntilSubmitted protocol.
	CommitAndWaitUntilSubmitted() bool

	// CommitAndWaitUntilSubmittedWithDeadline protocol.
	CommitAndWaitUntilSubmittedWithDeadline(deadline uint64) bool

	// CommitWithDeadline protocol.
	CommitWithDeadline(deadline uint64)

	// ComputeCommandEncoderWithDispatchTypeSubstreamCount protocol.
	ComputeCommandEncoderWithDispatchTypeSubstreamCount(type_ uint64, count uint32) objectivec.IObject

	// ConfigWithCommandBufferDescriptor protocol.
	ConfigWithCommandBufferDescriptor(descriptor objectivec.IObject)

	// DeadlineProfile protocol.
	DeadlineProfile() objectivec.IObject

	// DebugBufferContentsWithLength protocol.
	DebugBufferContentsWithLength(length *uint64) unsafe.Pointer

	// DebugCommandEncoder protocol.
	DebugCommandEncoder() objectivec.IObject

	// DoCorruptCBSPI protocol.
	DoCorruptCBSPI(cbspi int32)

	// DropResourceGroupsCount protocol.
	DropResourceGroupsCount(groups []objectivec.IObject, count uint64)

	// EncodeCacheHintFinalizeResourceGroupsCount protocol.
	EncodeCacheHintFinalizeResourceGroupsCount(finalize uint64, groups []objectivec.IObject, count uint64)

	// EncodeCacheHintTagResourceGroupsCount protocol.
	EncodeCacheHintTagResourceGroupsCount(tag uint64, groups []objectivec.IObject, count uint64)

	// EncodeConditionalAbortEvent protocol.
	EncodeConditionalAbortEvent(event objectivec.IObject)

	// EncodeDashboardFinalizeForResourceGroupDashboardValueForIndex protocol.
	EncodeDashboardFinalizeForResourceGroupDashboardValueForIndex(group objectivec.IObject, dashboard uint64, value uint64, index uint64)

	// EncodeDashboardFinalizeForResourceGroupDashboardValuesIndicesCount protocol.
	EncodeDashboardFinalizeForResourceGroupDashboardValuesIndicesCount(group objectivec.IObject, dashboard uint64, values *uint64, indices *uint64, count uint64)

	// EncodeDashboardTagForResourceGroup protocol.
	EncodeDashboardTagForResourceGroup(group objectivec.IObject)

	// EncodeSignalEventValueAgentMask protocol.
	EncodeSignalEventValueAgentMask(event objectivec.IObject, value uint64, mask uint64)

	// EncodeSignalEventScheduledValue protocol.
	EncodeSignalEventScheduledValue(scheduled objectivec.IObject, value uint64)

	// EncodeWaitForEventValueTimeout protocol.
	EncodeWaitForEventValueTimeout(event objectivec.IObject, value uint64, timeout uint32)

	// GetListIndex protocol.
	GetListIndex() uint64

	// GlobalTraceObjectID protocol.
	GlobalTraceObjectID() uint64

	// IsProfilingEnabled protocol.
	IsProfilingEnabled() bool

	// KernelEndTime protocol.
	KernelEndTime() float64

	// KernelStartTime protocol.
	KernelStartTime() float64

	// PresentDrawableOptions protocol.
	PresentDrawableOptions(drawable objectivec.IObject, options objectivec.IObject)

	// PrivateData protocol.
	PrivateData() objectivec.IObject

	// PrivateDataOffset protocol.
	PrivateDataOffset() uint64

	// PrivateLoggingBuffer protocol.
	PrivateLoggingBuffer() objectivec.IObject

	// ProfilingResults protocol.
	ProfilingResults() objectivec.IObject

	// ProtectionOptions protocol.
	ProtectionOptions() uint64

	// SampledAccelerationStructureCommandEncoderCapacity protocol.
	SampledAccelerationStructureCommandEncoderCapacity(encoder unsafe.Pointer, capacity uint64) objectivec.IObject

	// SampledAccelerationStructureCommandEncoderWithDescriptorProgramInfoBufferCapacity protocol.
	SampledAccelerationStructureCommandEncoderWithDescriptorProgramInfoBufferCapacity(descriptor objectivec.IObject, buffer unsafe.Pointer, capacity uint64) objectivec.IObject

	// SampledBlitCommandEncoderCapacity protocol.
	SampledBlitCommandEncoderCapacity(encoder unsafe.Pointer, capacity uint64) objectivec.IObject

	// SampledBlitCommandEncoderWithDescriptorProgramInfoBufferCapacity protocol.
	SampledBlitCommandEncoderWithDescriptorProgramInfoBufferCapacity(descriptor objectivec.IObject, buffer unsafe.Pointer, capacity uint64) objectivec.IObject

	// SampledComputeCommandEncoderWithDescriptorProgramInfoBufferCapacity protocol.
	SampledComputeCommandEncoderWithDescriptorProgramInfoBufferCapacity(descriptor objectivec.IObject, buffer unsafe.Pointer, capacity uint64) objectivec.IObject

	// SampledComputeCommandEncoderWithDispatchTypeProgramInfoBufferCapacity protocol.
	SampledComputeCommandEncoderWithDispatchTypeProgramInfoBufferCapacity(type_ uint64, buffer unsafe.Pointer, capacity uint64) objectivec.IObject

	// SampledComputeCommandEncoderWithProgramInfoBufferCapacity protocol.
	SampledComputeCommandEncoderWithProgramInfoBufferCapacity(buffer unsafe.Pointer, capacity uint64) objectivec.IObject

	// SampledRenderCommandEncoderWithDescriptorProgramInfoBufferCapacity protocol.
	SampledRenderCommandEncoderWithDescriptorProgramInfoBufferCapacity(descriptor objectivec.IObject, buffer unsafe.Pointer, capacity uint64) objectivec.IObject

	// SetLogs protocol.
	SetLogs(logs objectivec.IObject)

	// SetPrivateData protocol.
	SetPrivateData(data objectivec.IObject)

	// SetPrivateDataOffset protocol.
	SetPrivateDataOffset(offset uint64)

	// SetPrivateLoggingBuffer protocol.
	SetPrivateLoggingBuffer(buffer objectivec.IObject)

	// SetProfilingEnabled protocol.
	SetProfilingEnabled(enabled bool)

	// SetProtectionOptions protocol.
	SetProtectionOptions(options uint64)

	// SetResourceGroupsCount protocol.
	SetResourceGroupsCount(groups []objectivec.IObject, count uint64)

	// SetResponsibleTaskIDsCount protocol.
	SetResponsibleTaskIDsCount(iDs *uint32, count uint32)

	// SetSharedIndirectionTable protocol.
	SetSharedIndirectionTable(table bool)

	// SharedIndirectionTable protocol.
	SharedIndirectionTable() bool

	// UserDictionary protocol.
	UserDictionary() objectivec.IObject

	// VideoCommandEncoder protocol.
	VideoCommandEncoder() objectivec.IObject
}

// MTLCommandBufferSPIObject wraps an existing Objective-C object that conforms to the MTLCommandBufferSPI protocol.
type MTLCommandBufferSPIObject struct {
	objectivec.Object
}

func (o MTLCommandBufferSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLCommandBufferSPIObjectFromID constructs a [MTLCommandBufferSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLCommandBufferSPIObjectFromID(id objc.ID) MTLCommandBufferSPIObject {
	return MTLCommandBufferSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLCommandBufferSPIObject) GPUEndTime() float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("GPUEndTime"))
	return rv
}
func (o MTLCommandBufferSPIObject) GPUStartTime() float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("GPUStartTime"))
	return rv
}
func (o MTLCommandBufferSPIObject) AddPurgedHeap(heap objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("addPurgedHeap:"), heap)
}
func (o MTLCommandBufferSPIObject) AddPurgedResource(resource objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("addPurgedResource:"), resource)
}
func (o MTLCommandBufferSPIObject) CommitAndHold() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("commitAndHold"))
}
func (o MTLCommandBufferSPIObject) CommitAndWaitUntilSubmitted() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("commitAndWaitUntilSubmitted"))
	return rv
}
func (o MTLCommandBufferSPIObject) CommitAndWaitUntilSubmittedWithDeadline(deadline uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("commitAndWaitUntilSubmittedWithDeadline:"), deadline)
	return rv
}
func (o MTLCommandBufferSPIObject) CommitWithDeadline(deadline uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("commitWithDeadline:"), deadline)
}
func (o MTLCommandBufferSPIObject) ComputeCommandEncoderWithDispatchTypeSubstreamCount(type_ uint64, count uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("computeCommandEncoderWithDispatchType:substreamCount:"), type_, count)
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferSPIObject) ConfigWithCommandBufferDescriptor(descriptor objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("configWithCommandBufferDescriptor:"), descriptor)
}
func (o MTLCommandBufferSPIObject) DeadlineProfile() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("deadlineProfile"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferSPIObject) DebugBufferContentsWithLength(length *uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("debugBufferContentsWithLength:"), unsafe.Pointer(length))
	return rv
}
func (o MTLCommandBufferSPIObject) DebugCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("debugCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferSPIObject) DoCorruptCBSPI(cbspi int32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("doCorruptCBSPI:"), cbspi)
}
func (o MTLCommandBufferSPIObject) DropResourceGroupsCount(groups []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("dropResourceGroups:count:"), objc.CArray(groups), count)
}
func (o MTLCommandBufferSPIObject) EncodeCacheHintFinalizeResourceGroupsCount(finalize uint64, groups []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeCacheHintFinalize:resourceGroups:count:"), finalize, objc.CArray(groups), count)
}
func (o MTLCommandBufferSPIObject) EncodeCacheHintTagResourceGroupsCount(tag uint64, groups []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeCacheHintTag:resourceGroups:count:"), tag, objc.CArray(groups), count)
}
func (o MTLCommandBufferSPIObject) EncodeConditionalAbortEvent(event objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeConditionalAbortEvent:"), event)
}
func (o MTLCommandBufferSPIObject) EncodeDashboardFinalizeForResourceGroupDashboardValueForIndex(group objectivec.IObject, dashboard uint64, value uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeDashboardFinalizeForResourceGroup:dashboard:value:forIndex:"), group, dashboard, value, index)
}
func (o MTLCommandBufferSPIObject) EncodeDashboardFinalizeForResourceGroupDashboardValuesIndicesCount(group objectivec.IObject, dashboard uint64, values *uint64, indices *uint64, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeDashboardFinalizeForResourceGroup:dashboard:values:indices:count:"), group, dashboard, objc.CArray(values), objc.CArray(indices), count)
}
func (o MTLCommandBufferSPIObject) EncodeDashboardTagForResourceGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeDashboardTagForResourceGroup:"), group)
}
func (o MTLCommandBufferSPIObject) EncodeSignalEventValueAgentMask(event objectivec.IObject, value uint64, mask uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeSignalEvent:value:agentMask:"), event, value, mask)
}
func (o MTLCommandBufferSPIObject) EncodeSignalEventScheduledValue(scheduled objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeSignalEventScheduled:value:"), scheduled, value)
}
func (o MTLCommandBufferSPIObject) EncodeWaitForEventValueTimeout(event objectivec.IObject, value uint64, timeout uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeWaitForEvent:value:timeout:"), event, value, timeout)
}
func (o MTLCommandBufferSPIObject) GetListIndex() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("getListIndex"))
	return rv
}
func (o MTLCommandBufferSPIObject) GlobalTraceObjectID() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("globalTraceObjectID"))
	return rv
}
func (o MTLCommandBufferSPIObject) IsProfilingEnabled() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isProfilingEnabled"))
	return rv
}
func (o MTLCommandBufferSPIObject) KernelEndTime() float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("kernelEndTime"))
	return rv
}
func (o MTLCommandBufferSPIObject) KernelStartTime() float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("kernelStartTime"))
	return rv
}
func (o MTLCommandBufferSPIObject) PresentDrawableOptions(drawable objectivec.IObject, options objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("presentDrawable:options:"), drawable, options)
}
func (o MTLCommandBufferSPIObject) PrivateData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("privateData"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferSPIObject) PrivateDataOffset() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("privateDataOffset"))
	return rv
}
func (o MTLCommandBufferSPIObject) PrivateLoggingBuffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("privateLoggingBuffer"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferSPIObject) ProfilingResults() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("profilingResults"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferSPIObject) ProtectionOptions() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("protectionOptions"))
	return rv
}
func (o MTLCommandBufferSPIObject) SampledAccelerationStructureCommandEncoderCapacity(encoder unsafe.Pointer, capacity uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sampledAccelerationStructureCommandEncoder:capacity:"), encoder, capacity)
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferSPIObject) SampledAccelerationStructureCommandEncoderWithDescriptorProgramInfoBufferCapacity(descriptor objectivec.IObject, buffer unsafe.Pointer, capacity uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sampledAccelerationStructureCommandEncoderWithDescriptor:programInfoBuffer:capacity:"), descriptor, buffer, capacity)
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferSPIObject) SampledBlitCommandEncoderCapacity(encoder unsafe.Pointer, capacity uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sampledBlitCommandEncoder:capacity:"), encoder, capacity)
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferSPIObject) SampledBlitCommandEncoderWithDescriptorProgramInfoBufferCapacity(descriptor objectivec.IObject, buffer unsafe.Pointer, capacity uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sampledBlitCommandEncoderWithDescriptor:programInfoBuffer:capacity:"), descriptor, buffer, capacity)
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferSPIObject) SampledComputeCommandEncoderWithDescriptorProgramInfoBufferCapacity(descriptor objectivec.IObject, buffer unsafe.Pointer, capacity uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sampledComputeCommandEncoderWithDescriptor:programInfoBuffer:capacity:"), descriptor, buffer, capacity)
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferSPIObject) SampledComputeCommandEncoderWithDispatchTypeProgramInfoBufferCapacity(type_ uint64, buffer unsafe.Pointer, capacity uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sampledComputeCommandEncoderWithDispatchType:programInfoBuffer:capacity:"), type_, buffer, capacity)
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferSPIObject) SampledComputeCommandEncoderWithProgramInfoBufferCapacity(buffer unsafe.Pointer, capacity uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sampledComputeCommandEncoderWithProgramInfoBuffer:capacity:"), buffer, capacity)
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferSPIObject) SampledRenderCommandEncoderWithDescriptorProgramInfoBufferCapacity(descriptor objectivec.IObject, buffer unsafe.Pointer, capacity uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sampledRenderCommandEncoderWithDescriptor:programInfoBuffer:capacity:"), descriptor, buffer, capacity)
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferSPIObject) SetLogs(logs objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setLogs:"), logs)
}
func (o MTLCommandBufferSPIObject) SetPrivateData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setPrivateData:"), data)
}
func (o MTLCommandBufferSPIObject) SetPrivateDataOffset(offset uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setPrivateDataOffset:"), offset)
}
func (o MTLCommandBufferSPIObject) SetPrivateLoggingBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setPrivateLoggingBuffer:"), buffer)
}
func (o MTLCommandBufferSPIObject) SetProfilingEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setProfilingEnabled:"), enabled)
}
func (o MTLCommandBufferSPIObject) SetProtectionOptions(options uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setProtectionOptions:"), options)
}
func (o MTLCommandBufferSPIObject) SetResourceGroupsCount(groups []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setResourceGroups:count:"), objc.CArray(groups), count)
}
func (o MTLCommandBufferSPIObject) SetResponsibleTaskIDsCount(iDs *uint32, count uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setResponsibleTaskIDs:count:"), objc.CArray(iDs), count)
}
func (o MTLCommandBufferSPIObject) SetSharedIndirectionTable(table bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setSharedIndirectionTable:"), table)
}
func (o MTLCommandBufferSPIObject) SharedIndirectionTable() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("sharedIndirectionTable"))
	return rv
}
func (o MTLCommandBufferSPIObject) UserDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("userDictionary"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferSPIObject) VideoCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("videoCommandEncoder"))
	return objectivec.Object{ID: rv}
}
