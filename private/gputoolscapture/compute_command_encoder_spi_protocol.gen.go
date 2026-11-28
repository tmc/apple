// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLComputeCommandEncoderSPI protocol.
type MTLComputeCommandEncoderSPI interface {
	objectivec.IObject

	// BeginVirtualSubstream protocol.
	BeginVirtualSubstream()

	// DispatchThreadsWithIndirectBufferIndirectBufferOffset protocol.
	DispatchThreadsWithIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, offset uint64)

	// EnableNullBufferBinds protocol.
	EnableNullBufferBinds(binds bool)

	// EncodeEndDoWhileOffsetComparisonReferenceValue protocol.
	EncodeEndDoWhileOffsetComparisonReferenceValue(while objectivec.IObject, offset uint64, comparison uint64, value uint32) bool

	// EncodeEndIf protocol.
	EncodeEndIf() bool

	// EncodeEndWhile protocol.
	EncodeEndWhile() bool

	// EncodeStartDoWhile protocol.
	EncodeStartDoWhile()

	// EncodeStartElse protocol.
	EncodeStartElse()

	// EncodeStartIfOffsetComparisonReferenceValue protocol.
	EncodeStartIfOffsetComparisonReferenceValue(if_ objectivec.IObject, offset uint64, comparison uint64, value uint32)

	// EncodeStartWhileOffsetComparisonReferenceValue protocol.
	EncodeStartWhileOffsetComparisonReferenceValue(while objectivec.IObject, offset uint64, comparison uint64, value uint32)

	// EndVirtualSubstream protocol.
	EndVirtualSubstream()

	// InsertCompressedTextureReinterpretationFlush protocol.
	InsertCompressedTextureReinterpretationFlush()

	// InsertUncompressedToCompressedFlush protocol.
	InsertUncompressedToCompressedFlush()

	// NewKernelDebugInfo protocol.
	NewKernelDebugInfo() objectivec.IObject

	// NextVirtualSubstream protocol.
	NextVirtualSubstream() uint64

	// SetSubstream protocol.
	SetSubstream(substream uint32)

	// SetThreadgroupDistributionMode protocol.
	SetThreadgroupDistributionMode(mode int64)

	// SetThreadgroupDistributionModeWithClusterGroupIndex protocol.
	SetThreadgroupDistributionModeWithClusterGroupIndex(index uint32)

	// SetThreadgroupPackingDisabled protocol.
	SetThreadgroupPackingDisabled(disabled bool)

	// SetToolsDispatchBufferSPIAtIndex protocol.
	SetToolsDispatchBufferSPIAtIndex(spi uint64, index uint64)

	// SignalProgress protocol.
	SignalProgress(progress uint32)

	// UseResidencySet protocol.
	UseResidencySet(set objectivec.IObject)

	// UseResidencySetsCount protocol.
	UseResidencySetsCount(sets []objectivec.IObject, count uint64)

	// UseResourceGroupUsage protocol.
	UseResourceGroupUsage(group objectivec.IObject, usage uint64)

	// WaitForProgress protocol.
	WaitForProgress(progress uint32)

	// WaitForVirtualSubstream protocol.
	WaitForVirtualSubstream(substream uint64)
}

// MTLComputeCommandEncoderSPIObject wraps an existing Objective-C object that conforms to the MTLComputeCommandEncoderSPI protocol.
type MTLComputeCommandEncoderSPIObject struct {
	objectivec.Object
}

func (o MTLComputeCommandEncoderSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLComputeCommandEncoderSPIObjectFromID constructs a [MTLComputeCommandEncoderSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLComputeCommandEncoderSPIObjectFromID(id objc.ID) MTLComputeCommandEncoderSPIObject {
	return MTLComputeCommandEncoderSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLComputeCommandEncoderSPIObject) BeginVirtualSubstream() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("beginVirtualSubstream"))
}
func (o MTLComputeCommandEncoderSPIObject) DispatchThreadsWithIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("dispatchThreadsWithIndirectBuffer:indirectBufferOffset:"), buffer, offset)
}
func (o MTLComputeCommandEncoderSPIObject) EnableNullBufferBinds(binds bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("enableNullBufferBinds:"), binds)
}
func (o MTLComputeCommandEncoderSPIObject) EncodeEndDoWhileOffsetComparisonReferenceValue(while objectivec.IObject, offset uint64, comparison uint64, value uint32) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("encodeEndDoWhile:offset:comparison:referenceValue:"), while, offset, comparison, value)
	return rv
}
func (o MTLComputeCommandEncoderSPIObject) EncodeEndIf() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("encodeEndIf"))
	return rv
}
func (o MTLComputeCommandEncoderSPIObject) EncodeEndWhile() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("encodeEndWhile"))
	return rv
}
func (o MTLComputeCommandEncoderSPIObject) EncodeStartDoWhile() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeStartDoWhile"))
}
func (o MTLComputeCommandEncoderSPIObject) EncodeStartElse() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeStartElse"))
}
func (o MTLComputeCommandEncoderSPIObject) EncodeStartIfOffsetComparisonReferenceValue(if_ objectivec.IObject, offset uint64, comparison uint64, value uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeStartIf:offset:comparison:referenceValue:"), if_, offset, comparison, value)
}
func (o MTLComputeCommandEncoderSPIObject) EncodeStartWhileOffsetComparisonReferenceValue(while objectivec.IObject, offset uint64, comparison uint64, value uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeStartWhile:offset:comparison:referenceValue:"), while, offset, comparison, value)
}
func (o MTLComputeCommandEncoderSPIObject) EndVirtualSubstream() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("endVirtualSubstream"))
}
func (o MTLComputeCommandEncoderSPIObject) InsertCompressedTextureReinterpretationFlush() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("insertCompressedTextureReinterpretationFlush"))
}
func (o MTLComputeCommandEncoderSPIObject) InsertUncompressedToCompressedFlush() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("insertUncompressedToCompressedFlush"))
}
func (o MTLComputeCommandEncoderSPIObject) NewKernelDebugInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newKernelDebugInfo"))
	return objectivec.Object{ID: rv}
}
func (o MTLComputeCommandEncoderSPIObject) NextVirtualSubstream() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("nextVirtualSubstream"))
	return rv
}
func (o MTLComputeCommandEncoderSPIObject) SetSubstream(substream uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setSubstream:"), substream)
}
func (o MTLComputeCommandEncoderSPIObject) SetThreadgroupDistributionMode(mode int64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setThreadgroupDistributionMode:"), mode)
}
func (o MTLComputeCommandEncoderSPIObject) SetThreadgroupDistributionModeWithClusterGroupIndex(index uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setThreadgroupDistributionModeWithClusterGroupIndex:"), index)
}
func (o MTLComputeCommandEncoderSPIObject) SetThreadgroupPackingDisabled(disabled bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setThreadgroupPackingDisabled:"), disabled)
}
func (o MTLComputeCommandEncoderSPIObject) SetToolsDispatchBufferSPIAtIndex(spi uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setToolsDispatchBufferSPI:atIndex:"), spi, index)
}
func (o MTLComputeCommandEncoderSPIObject) SignalProgress(progress uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("signalProgress:"), progress)
}
func (o MTLComputeCommandEncoderSPIObject) UseResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("useResidencySet:"), set)
}
func (o MTLComputeCommandEncoderSPIObject) UseResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("useResidencySets:count:"), objc.CArray(sets), count)
}
func (o MTLComputeCommandEncoderSPIObject) UseResourceGroupUsage(group objectivec.IObject, usage uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("useResourceGroup:usage:"), group, usage)
}
func (o MTLComputeCommandEncoderSPIObject) WaitForProgress(progress uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("waitForProgress:"), progress)
}
func (o MTLComputeCommandEncoderSPIObject) WaitForVirtualSubstream(substream uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("waitForVirtualSubstream:"), substream)
}
