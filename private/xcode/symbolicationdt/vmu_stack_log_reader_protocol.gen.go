// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// VMUStackLogReader protocol.
type VMUStackLogReader interface {
	objectivec.IObject

	// BinaryImagePathForPCaddress protocol.
	BinaryImagePathForPCaddress(pCaddress uint64) objectivec.IObject

	// BinaryImageRangeForPCaddress protocol.
	BinaryImageRangeForPCaddress(pCaddress uint64) VMURange

	// ColdestFrameIsNotThreadId protocol.
	ColdestFrameIsNotThreadId() bool

	// EnumerateMSLRecordsAndPayloads protocol.
	EnumerateMSLRecordsAndPayloads(payloads Uint32Uint64Uint64UnsafePointerHandler) int32

	// ExcludedFrames protocol.
	ExcludedFrames() objectivec.IObject

	// FunctionNameForPCaddress protocol.
	FunctionNameForPCaddress(pCaddress uint64) objectivec.IObject

	// FunctionRangeContainingPCaddress protocol.
	FunctionRangeContainingPCaddress(pCaddress uint64) VMURange

	// GetFramesForAddressSizeInLiteZoneStackFramesBuffer protocol.
	GetFramesForAddressSizeInLiteZoneStackFramesBuffer(address uint64, size uint64, zone bool, buffer *uint64) int64

	// GetFramesForNodeInLiteZoneStackFramesBuffer protocol.
	GetFramesForNodeInLiteZoneStackFramesBuffer(node uint32, zone bool, buffer *uint64) int64

	// GetFramesForStackIDStackFramesBuffer protocol.
	GetFramesForStackIDStackFramesBuffer(id uint64, buffer *uint64) int64

	// IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock protocol.
	IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock(backtraces objectivec.IObject, map_ objectivec.IObject, block Uint32Uint32Handler)

	// InspectingLiveProcess protocol.
	InspectingLiveProcess() bool

	// Is64bit protocol.
	Is64bit() bool

	// NodesInUniquingTable protocol.
	NodesInUniquingTable() uint64

	// RegionTracker protocol.
	RegionTracker() objectivec.IObject

	// SetExcludedFrames protocol.
	SetExcludedFrames(frames objectivec.IObject)

	// SourceFileNameAndLineNumberForPCaddressFullPath protocol.
	SourceFileNameAndLineNumberForPCaddressFullPath(pCaddress uint64, path bool) objectivec.IObject

	// SourceFileNameForPCaddress protocol.
	SourceFileNameForPCaddress(pCaddress uint64) objectivec.IObject

	// SourceLineNumberForPCaddress protocol.
	SourceLineNumberForPCaddress(pCaddress uint64) uint32

	// SourcePathForPCaddress protocol.
	SourcePathForPCaddress(pCaddress uint64) objectivec.IObject

	// StackIDForNode protocol.
	StackIDForNode(node uint32) uint64

	// StreamFullStackLogsToBlock protocol.
	StreamFullStackLogsToBlock(block IntUnsafePointerHandler) int32

	// SymbolicatedBacktraceForFramesFrameCountOptions protocol.
	SymbolicatedBacktraceForFramesFrameCountOptions(frames *uint64, count int64, options uint64) objectivec.IObject

	// SymbolicatedBacktraceForStackIDOptions protocol.
	SymbolicatedBacktraceForStackIDOptions(id uint64, options uint64) objectivec.IObject

	// Symbolicator protocol.
	Symbolicator() CSTypeRef

	// Task protocol.
	Task() uint32

	// TimestampForNode protocol.
	TimestampForNode(node uint32) uint64

	// UsesCoreFile protocol.
	UsesCoreFile() bool

	// UsesLiteMode protocol.
	UsesLiteMode() bool

	// VmuVMRegionForAddress protocol.
	VmuVMRegionForAddress(address uint64) objectivec.IObject
}

// VMUStackLogReaderObject wraps an existing Objective-C object that conforms to the VMUStackLogReader protocol.
type VMUStackLogReaderObject struct {
	objectivec.Object
}

func (o VMUStackLogReaderObject) BaseObject() objectivec.Object {
	return o.Object
}

// VMUStackLogReaderObjectFromID constructs a [VMUStackLogReaderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VMUStackLogReaderObjectFromID(id objc.ID) VMUStackLogReaderObject {
	return VMUStackLogReaderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o VMUStackLogReaderObject) BinaryImagePathForPCaddress(pCaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("binaryImagePathForPCaddress:"), pCaddress)
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) BinaryImageRangeForPCaddress(pCaddress uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](o.ID, objc.Sel("binaryImageRangeForPCaddress:"), pCaddress)
	return rv
}
func (o VMUStackLogReaderObject) ColdestFrameIsNotThreadId() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("coldestFrameIsNotThreadId"))
	return rv
}
func (o VMUStackLogReaderObject) EnumerateMSLRecordsAndPayloads(payloads Uint32Uint64Uint64UnsafePointerHandler) int32 {
	_block0, _cleanup0 := NewUint32Uint64Uint64UnsafePointerBlock(payloads)
	defer _cleanup0()
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("enumerateMSLRecordsAndPayloads:"), objc.ID(_block0))
	return rv
}
func (o VMUStackLogReaderObject) ExcludedFrames() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("excludedFrames"))
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) FunctionNameForPCaddress(pCaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionNameForPCaddress:"), pCaddress)
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) FunctionRangeContainingPCaddress(pCaddress uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](o.ID, objc.Sel("functionRangeContainingPCaddress:"), pCaddress)
	return rv
}
func (o VMUStackLogReaderObject) GetFramesForAddressSizeInLiteZoneStackFramesBuffer(address uint64, size uint64, zone bool, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("getFramesForAddress:size:inLiteZone:stackFramesBuffer:"), address, size, zone, unsafe.Pointer(buffer))
	return rv
}
func (o VMUStackLogReaderObject) GetFramesForNodeInLiteZoneStackFramesBuffer(node uint32, zone bool, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("getFramesForNode:inLiteZone:stackFramesBuffer:"), node, zone, unsafe.Pointer(buffer))
	return rv
}
func (o VMUStackLogReaderObject) GetFramesForStackIDStackFramesBuffer(id uint64, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("getFramesForStackID:stackFramesBuffer:"), id, unsafe.Pointer(buffer))
	return rv
}
func (o VMUStackLogReaderObject) IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock(backtraces objectivec.IObject, map_ objectivec.IObject, block Uint32Uint32Handler) {
	_block2, _cleanup2 := NewUint32Uint32Block(block)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("identifyNonObjectsUsingStackBacktraces:classInfoMap:classInfoSetterBlock:"), backtraces, map_, objc.ID(_block2))
}
func (o VMUStackLogReaderObject) InspectingLiveProcess() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("inspectingLiveProcess"))
	return rv
}
func (o VMUStackLogReaderObject) Is64bit() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("is64bit"))
	return rv
}
func (o VMUStackLogReaderObject) NodesInUniquingTable() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("nodesInUniquingTable"))
	return rv
}
func (o VMUStackLogReaderObject) RegionTracker() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("regionTracker"))
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) SetExcludedFrames(frames objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setExcludedFrames:"), frames)
}
func (o VMUStackLogReaderObject) SourceFileNameAndLineNumberForPCaddressFullPath(pCaddress uint64, path bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sourceFileNameAndLineNumberForPCaddress:fullPath:"), pCaddress, path)
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) SourceFileNameForPCaddress(pCaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sourceFileNameForPCaddress:"), pCaddress)
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) SourceLineNumberForPCaddress(pCaddress uint64) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("sourceLineNumberForPCaddress:"), pCaddress)
	return rv
}
func (o VMUStackLogReaderObject) SourcePathForPCaddress(pCaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sourcePathForPCaddress:"), pCaddress)
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) StackIDForNode(node uint32) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("stackIDForNode:"), node)
	return rv
}
func (o VMUStackLogReaderObject) StreamFullStackLogsToBlock(block IntUnsafePointerHandler) int32 {
	_block0, _cleanup0 := NewIntUnsafePointerBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("streamFullStackLogsToBlock:"), objc.ID(_block0))
	return rv
}
func (o VMUStackLogReaderObject) SymbolicatedBacktraceForFramesFrameCountOptions(frames *uint64, count int64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("symbolicatedBacktraceForFrames:frameCount:options:"), unsafe.Pointer(frames), count, options)
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) SymbolicatedBacktraceForStackIDOptions(id uint64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("symbolicatedBacktraceForStackID:options:"), id, options)
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) Symbolicator() CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](o.ID, objc.Sel("symbolicator"))
	return rv
}
func (o VMUStackLogReaderObject) Task() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("task"))
	return rv
}
func (o VMUStackLogReaderObject) TimestampForNode(node uint32) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("timestampForNode:"), node)
	return rv
}
func (o VMUStackLogReaderObject) UsesCoreFile() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("usesCoreFile"))
	return rv
}
func (o VMUStackLogReaderObject) UsesLiteMode() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("usesLiteMode"))
	return rv
}
func (o VMUStackLogReaderObject) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
