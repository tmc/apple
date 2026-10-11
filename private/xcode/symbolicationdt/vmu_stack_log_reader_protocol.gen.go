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

	// EnumerateMSLRecordsAndPayloads protocol.
	EnumerateMSLRecordsAndPayloads(payloads unsafe.Pointer) int

	// GetFramesForNodeInLiteZoneStackFramesBuffer protocol.
	GetFramesForNodeInLiteZoneStackFramesBuffer(node uint32, zone bool, buffer *uint64) int64

	// GetFramesForAddressSizeInLiteZoneStackFramesBuffer protocol.
	GetFramesForAddressSizeInLiteZoneStackFramesBuffer(address uint64, size uint64, zone bool, buffer *uint64) int64

	// GetFramesForStackIDStackFramesBuffer protocol.
	GetFramesForStackIDStackFramesBuffer(id uint64, buffer *uint64) int64

	// BinaryImagePathForPCaddress protocol.
	BinaryImagePathForPCaddress(pcaddress uint64) objectivec.IObject

	// BinaryImageRangeForPCaddress protocol.
	BinaryImageRangeForPCaddress(pcaddress uint64) unsafe.Pointer

	// FunctionNameForPCaddress protocol.
	FunctionNameForPCaddress(pcaddress uint64) objectivec.IObject

	// FunctionRangeContainingPCaddress protocol.
	FunctionRangeContainingPCaddress(pcaddress uint64) unsafe.Pointer

	// SourcePathForPCaddress protocol.
	SourcePathForPCaddress(pcaddress uint64) objectivec.IObject

	// SourceFileNameForPCaddress protocol.
	SourceFileNameForPCaddress(pcaddress uint64) objectivec.IObject

	// SourceLineNumberForPCaddress protocol.
	SourceLineNumberForPCaddress(pcaddress uint64) uint32

	// SourceFileNameAndLineNumberForPCaddressFullPath protocol.
	SourceFileNameAndLineNumberForPCaddressFullPath(pcaddress uint64, path bool) objectivec.IObject

	// VmuVMRegionForAddress protocol.
	VmuVMRegionForAddress(address uint64) objectivec.IObject

	// SymbolicatedBacktraceForNodeNodeDetailsIsLiteZoneOptions protocol.
	SymbolicatedBacktraceForNodeNodeDetailsIsLiteZoneOptions(node uint32, details unsafe.Pointer, zone bool, options uint64) objectivec.IObject

	// SymbolicatedBacktraceForStackIDOptions protocol.
	SymbolicatedBacktraceForStackIDOptions(id uint64, options uint64) objectivec.IObject

	// SymbolicatedBacktraceForFramesFrameCountOptions protocol.
	SymbolicatedBacktraceForFramesFrameCountOptions(frames *uint64, count int64, options uint64) objectivec.IObject

	// StackIDForNode protocol.
	StackIDForNode(node uint32) uint64

	// TimestampForNode protocol.
	TimestampForNode(node uint32) uint64

	// LiteMSLPayloadforMallocAddressSize protocol.
	LiteMSLPayloadforMallocAddressSize(address uint64, size uint64) unsafe.Pointer

	// LiteMSLPayloadforVMregionAddress protocol.
	LiteMSLPayloadforVMregionAddress(address uint64) unsafe.Pointer

	// StreamFullStackLogsToBlock protocol.
	StreamFullStackLogsToBlock(block unsafe.Pointer) int

	// IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock protocol.
	IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock(backtraces objectivec.IObject, map_ objectivec.IObject, block unsafe.Pointer)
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

func (o VMUStackLogReaderObject) EnumerateMSLRecordsAndPayloads(payloads unsafe.Pointer) int {
	rv := objc.SendIfResponds[int](o.ID, objc.Sel("enumerateMSLRecordsAndPayloads:"), payloads)
	return rv
}
func (o VMUStackLogReaderObject) GetFramesForNodeInLiteZoneStackFramesBuffer(node uint32, zone bool, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("getFramesForNode:inLiteZone:stackFramesBuffer:"), node, zone, unsafe.Pointer(buffer))
	return rv
}
func (o VMUStackLogReaderObject) GetFramesForAddressSizeInLiteZoneStackFramesBuffer(address uint64, size uint64, zone bool, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("getFramesForAddress:size:inLiteZone:stackFramesBuffer:"), address, size, zone, unsafe.Pointer(buffer))
	return rv
}
func (o VMUStackLogReaderObject) GetFramesForStackIDStackFramesBuffer(id uint64, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("getFramesForStackID:stackFramesBuffer:"), id, unsafe.Pointer(buffer))
	return rv
}
func (o VMUStackLogReaderObject) BinaryImagePathForPCaddress(pcaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("binaryImagePathForPCaddress:"), pcaddress)
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) BinaryImageRangeForPCaddress(pcaddress uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("binaryImageRangeForPCaddress:"), pcaddress)
	return rv
}
func (o VMUStackLogReaderObject) FunctionNameForPCaddress(pcaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionNameForPCaddress:"), pcaddress)
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) FunctionRangeContainingPCaddress(pcaddress uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("functionRangeContainingPCaddress:"), pcaddress)
	return rv
}
func (o VMUStackLogReaderObject) SourcePathForPCaddress(pcaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sourcePathForPCaddress:"), pcaddress)
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) SourceFileNameForPCaddress(pcaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sourceFileNameForPCaddress:"), pcaddress)
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) SourceLineNumberForPCaddress(pcaddress uint64) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("sourceLineNumberForPCaddress:"), pcaddress)
	return rv
}
func (o VMUStackLogReaderObject) SourceFileNameAndLineNumberForPCaddressFullPath(pcaddress uint64, path bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sourceFileNameAndLineNumberForPCaddress:fullPath:"), pcaddress, path)
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) SymbolicatedBacktraceForNodeNodeDetailsIsLiteZoneOptions(node uint32, details unsafe.Pointer, zone bool, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("symbolicatedBacktraceForNode:nodeDetails:isLiteZone:options:"), node, details, zone, options)
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) SymbolicatedBacktraceForStackIDOptions(id uint64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("symbolicatedBacktraceForStackID:options:"), id, options)
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) SymbolicatedBacktraceForFramesFrameCountOptions(frames *uint64, count int64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("symbolicatedBacktraceForFrames:frameCount:options:"), unsafe.Pointer(frames), count, options)
	return objectivec.Object{ID: rv}
}
func (o VMUStackLogReaderObject) StackIDForNode(node uint32) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("stackIDForNode:"), node)
	return rv
}
func (o VMUStackLogReaderObject) TimestampForNode(node uint32) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("timestampForNode:"), node)
	return rv
}
func (o VMUStackLogReaderObject) LiteMSLPayloadforMallocAddressSize(address uint64, size uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("liteMSLPayloadforMallocAddress:size:"), address, size)
	return rv
}
func (o VMUStackLogReaderObject) LiteMSLPayloadforVMregionAddress(address uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("liteMSLPayloadforVMregionAddress:"), address)
	return rv
}
func (o VMUStackLogReaderObject) StreamFullStackLogsToBlock(block unsafe.Pointer) int {
	rv := objc.SendIfResponds[int](o.ID, objc.Sel("streamFullStackLogsToBlock:"), block)
	return rv
}
func (o VMUStackLogReaderObject) IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock(backtraces objectivec.IObject, map_ objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("identifyNonObjectsUsingStackBacktraces:classInfoMap:classInfoSetterBlock:"), backtraces, map_, block)
}
