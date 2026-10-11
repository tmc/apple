// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUStackLogReaderBase] class.
var (
	_DvtVMUStackLogReaderBaseClass     DvtVMUStackLogReaderBaseClass
	_DvtVMUStackLogReaderBaseClassOnce sync.Once
)

func getDvtVMUStackLogReaderBaseClass() DvtVMUStackLogReaderBaseClass {
	_DvtVMUStackLogReaderBaseClassOnce.Do(func() {
		_DvtVMUStackLogReaderBaseClass = DvtVMUStackLogReaderBaseClass{class: objc.GetClass("DVT_VMUStackLogReaderBase")}
	})
	return _DvtVMUStackLogReaderBaseClass
}

// GetDvtVMUStackLogReaderBaseClass returns the class object for DVT_VMUStackLogReaderBase.
func GetDvtVMUStackLogReaderBaseClass() DvtVMUStackLogReaderBaseClass {
	return getDvtVMUStackLogReaderBaseClass()
}

type DvtVMUStackLogReaderBaseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUStackLogReaderBaseClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUStackLogReaderBaseClass) Alloc() DvtVMUStackLogReaderBase {
	rv := objc.SendIfResponds[DvtVMUStackLogReaderBase](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUStackLogReaderBase.SymbolicatedBacktraceForNodeNodeDetailsIsLiteZoneOptions]
//   - [DvtVMUStackLogReaderBase.SymbolicatedBacktraceForStackIDOptions]
//   - [DvtVMUStackLogReaderBase.IdentifierForBinaryImagePath]
//   - [DvtVMUStackLogReaderBase.SymbolicatedBacktraceForFramesFrameCountOptions]
//   - [DvtVMUStackLogReaderBase.EnumerateMSLRecordsAndPayloads]
//   - [DvtVMUStackLogReaderBase.GetFramesForNodeInLiteZoneStackFramesBuffer]
//   - [DvtVMUStackLogReaderBase.GetFramesForAddressSizeInLiteZoneStackFramesBuffer]
//   - [DvtVMUStackLogReaderBase.GetFramesForStackIDStackFramesBuffer]
//   - [DvtVMUStackLogReaderBase.BinaryImagePathForPCaddress]
//   - [DvtVMUStackLogReaderBase.BinaryImageRangeForPCaddress]
//   - [DvtVMUStackLogReaderBase.FunctionNameForPCaddress]
//   - [DvtVMUStackLogReaderBase.FunctionRangeContainingPCaddress]
//   - [DvtVMUStackLogReaderBase.SourcePathForPCaddress]
//   - [DvtVMUStackLogReaderBase.SourceFileNameForPCaddress]
//   - [DvtVMUStackLogReaderBase.SourceLineNumberForPCaddress]
//   - [DvtVMUStackLogReaderBase.VmuVMRegionForAddress]
//   - [DvtVMUStackLogReaderBase.SourceFileNameAndLineNumberForPCaddressFullPath]
//   - [DvtVMUStackLogReaderBase.ShouldIgnoreSymbolWithNameBinaryPath]
//   - [DvtVMUStackLogReaderBase._allocationTypeNameForStackIDReturnedBinaryPath]
//   - [DvtVMUStackLogReaderBase.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock]
//   - [DvtVMUStackLogReaderBase.VmuTask]
//   - [DvtVMUStackLogReaderBase.Task]
//   - [DvtVMUStackLogReaderBase.Is64bit]
//   - [DvtVMUStackLogReaderBase.InspectingLiveProcess]
//   - [DvtVMUStackLogReaderBase.UsesLiteMode]
//   - [DvtVMUStackLogReaderBase.UsesCoreFile]
//   - [DvtVMUStackLogReaderBase.ColdestFrameIsNotThreadId]
//   - [DvtVMUStackLogReaderBase.RegionTracker]
//   - [DvtVMUStackLogReaderBase.Symbolicator]
//   - [DvtVMUStackLogReaderBase.ExcludedFrames]
//   - [DvtVMUStackLogReaderBase.SetExcludedFrames]
//   - [DvtVMUStackLogReaderBase.NodesInUniquingTable]
//   - [DvtVMUStackLogReaderBase.Hash]
//   - [DvtVMUStackLogReaderBase.Superclass]
//   - [DvtVMUStackLogReaderBase.Description]
//   - [DvtVMUStackLogReaderBase.DebugDescription]
type DvtVMUStackLogReaderBase struct {
	objectivec.Object
}

// DvtVMUStackLogReaderBaseFromID constructs a [DvtVMUStackLogReaderBase] from an objc.ID.
func DvtVMUStackLogReaderBaseFromID(id objc.ID) DvtVMUStackLogReaderBase {
	return DvtVMUStackLogReaderBase{objectivec.Object{ID: id}}
}

// DVT_VMUStackLogReaderBaseFromID is an alias for [DvtVMUStackLogReaderBaseFromID] for cross-framework compatibility.
func DVT_VMUStackLogReaderBaseFromID(id objc.ID) DvtVMUStackLogReaderBase {
	return DvtVMUStackLogReaderBaseFromID(id)
}

// Ensure DvtVMUStackLogReaderBase implements IDvtVMUStackLogReaderBase.
var _ IDvtVMUStackLogReaderBase = DvtVMUStackLogReaderBase{}

// An interface definition for the [DvtVMUStackLogReaderBase] class.
//
// # Methods
//
//   - [IDvtVMUStackLogReaderBase.SymbolicatedBacktraceForNodeNodeDetailsIsLiteZoneOptions]
//   - [IDvtVMUStackLogReaderBase.SymbolicatedBacktraceForStackIDOptions]
//   - [IDvtVMUStackLogReaderBase.IdentifierForBinaryImagePath]
//   - [IDvtVMUStackLogReaderBase.SymbolicatedBacktraceForFramesFrameCountOptions]
//   - [IDvtVMUStackLogReaderBase.EnumerateMSLRecordsAndPayloads]
//   - [IDvtVMUStackLogReaderBase.GetFramesForNodeInLiteZoneStackFramesBuffer]
//   - [IDvtVMUStackLogReaderBase.GetFramesForAddressSizeInLiteZoneStackFramesBuffer]
//   - [IDvtVMUStackLogReaderBase.GetFramesForStackIDStackFramesBuffer]
//   - [IDvtVMUStackLogReaderBase.BinaryImagePathForPCaddress]
//   - [IDvtVMUStackLogReaderBase.BinaryImageRangeForPCaddress]
//   - [IDvtVMUStackLogReaderBase.FunctionNameForPCaddress]
//   - [IDvtVMUStackLogReaderBase.FunctionRangeContainingPCaddress]
//   - [IDvtVMUStackLogReaderBase.SourcePathForPCaddress]
//   - [IDvtVMUStackLogReaderBase.SourceFileNameForPCaddress]
//   - [IDvtVMUStackLogReaderBase.SourceLineNumberForPCaddress]
//   - [IDvtVMUStackLogReaderBase.VmuVMRegionForAddress]
//   - [IDvtVMUStackLogReaderBase.SourceFileNameAndLineNumberForPCaddressFullPath]
//   - [IDvtVMUStackLogReaderBase.ShouldIgnoreSymbolWithNameBinaryPath]
//   - [IDvtVMUStackLogReaderBase._allocationTypeNameForStackIDReturnedBinaryPath]
//   - [IDvtVMUStackLogReaderBase.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock]
//   - [IDvtVMUStackLogReaderBase.VmuTask]
//   - [IDvtVMUStackLogReaderBase.Task]
//   - [IDvtVMUStackLogReaderBase.Is64bit]
//   - [IDvtVMUStackLogReaderBase.InspectingLiveProcess]
//   - [IDvtVMUStackLogReaderBase.UsesLiteMode]
//   - [IDvtVMUStackLogReaderBase.UsesCoreFile]
//   - [IDvtVMUStackLogReaderBase.ColdestFrameIsNotThreadId]
//   - [IDvtVMUStackLogReaderBase.RegionTracker]
//   - [IDvtVMUStackLogReaderBase.Symbolicator]
//   - [IDvtVMUStackLogReaderBase.ExcludedFrames]
//   - [IDvtVMUStackLogReaderBase.SetExcludedFrames]
//   - [IDvtVMUStackLogReaderBase.NodesInUniquingTable]
//   - [IDvtVMUStackLogReaderBase.Hash]
//   - [IDvtVMUStackLogReaderBase.Superclass]
//   - [IDvtVMUStackLogReaderBase.Description]
//   - [IDvtVMUStackLogReaderBase.DebugDescription]
type IDvtVMUStackLogReaderBase interface {
	objectivec.IObject

	// Topic: Methods

	SymbolicatedBacktraceForNodeNodeDetailsIsLiteZoneOptions(node uint32, details unsafe.Pointer, zone bool, options uint64) objectivec.IObject
	SymbolicatedBacktraceForStackIDOptions(id uint64, options uint64) objectivec.IObject
	IdentifierForBinaryImagePath(path objectivec.IObject) objectivec.IObject
	SymbolicatedBacktraceForFramesFrameCountOptions(frames *uint64, count int64, options uint64) objectivec.IObject
	EnumerateMSLRecordsAndPayloads(payloads unsafe.Pointer) int
	GetFramesForNodeInLiteZoneStackFramesBuffer(node uint32, zone bool, buffer *uint64) int64
	GetFramesForAddressSizeInLiteZoneStackFramesBuffer(address uint64, size uint64, zone bool, buffer *uint64) int64
	GetFramesForStackIDStackFramesBuffer(id uint64, buffer *uint64) int64
	BinaryImagePathForPCaddress(pcaddress uint64) objectivec.IObject
	BinaryImageRangeForPCaddress(pcaddress uint64) unsafe.Pointer
	FunctionNameForPCaddress(pcaddress uint64) objectivec.IObject
	FunctionRangeContainingPCaddress(pcaddress uint64) unsafe.Pointer
	SourcePathForPCaddress(pcaddress uint64) objectivec.IObject
	SourceFileNameForPCaddress(pcaddress uint64) objectivec.IObject
	SourceLineNumberForPCaddress(pcaddress uint64) uint32
	VmuVMRegionForAddress(address uint64) objectivec.IObject
	SourceFileNameAndLineNumberForPCaddressFullPath(pcaddress uint64, path bool) objectivec.IObject
	ShouldIgnoreSymbolWithNameBinaryPath(name objectivec.IObject, path objectivec.IObject) bool
	_allocationTypeNameForStackIDReturnedBinaryPath(id uint64, path []objectivec.IObject) objectivec.IObject
	IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock(backtraces objectivec.IObject, map_ objectivec.IObject, block unsafe.Pointer)
	VmuTask() IDvtVMUTask
	Task() uint32
	Is64bit() bool
	InspectingLiveProcess() bool
	UsesLiteMode() bool
	UsesCoreFile() bool
	ColdestFrameIsNotThreadId() bool
	RegionTracker() IDvtVMUVMRegionTracker
	Symbolicator() unsafe.Pointer
	ExcludedFrames() foundation.INSSet
	SetExcludedFrames(value foundation.INSSet)
	NodesInUniquingTable() uint64
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (d DvtVMUStackLogReaderBase) Init() DvtVMUStackLogReaderBase {
	rv := objc.SendIfResponds[DvtVMUStackLogReaderBase](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUStackLogReaderBase) Autorelease() DvtVMUStackLogReaderBase {
	rv := objc.SendIfResponds[DvtVMUStackLogReaderBase](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUStackLogReaderBase creates a new DvtVMUStackLogReaderBase instance.
func NewDvtVMUStackLogReaderBase() DvtVMUStackLogReaderBase {
	class := getDvtVMUStackLogReaderBaseClass()
	rv := objc.SendIfResponds[DvtVMUStackLogReaderBase](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DvtVMUStackLogReaderBase) SymbolicatedBacktraceForNodeNodeDetailsIsLiteZoneOptions(node uint32, details unsafe.Pointer, zone bool, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("symbolicatedBacktraceForNode:nodeDetails:isLiteZone:options:"), node, details, zone, options)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) SymbolicatedBacktraceForStackIDOptions(id uint64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("symbolicatedBacktraceForStackID:options:"), id, options)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) IdentifierForBinaryImagePath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("identifierForBinaryImagePath:"), path)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) SymbolicatedBacktraceForFramesFrameCountOptions(frames *uint64, count int64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("symbolicatedBacktraceForFrames:frameCount:options:"), unsafe.Pointer(frames), count, options)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) EnumerateMSLRecordsAndPayloads(payloads unsafe.Pointer) int {
	rv := objc.SendIfResponds[int](d.ID, objc.Sel("enumerateMSLRecordsAndPayloads:"), payloads)
	return rv
}
func (d DvtVMUStackLogReaderBase) GetFramesForNodeInLiteZoneStackFramesBuffer(node uint32, zone bool, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("getFramesForNode:inLiteZone:stackFramesBuffer:"), node, zone, unsafe.Pointer(buffer))
	return rv
}
func (d DvtVMUStackLogReaderBase) GetFramesForAddressSizeInLiteZoneStackFramesBuffer(address uint64, size uint64, zone bool, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("getFramesForAddress:size:inLiteZone:stackFramesBuffer:"), address, size, zone, unsafe.Pointer(buffer))
	return rv
}
func (d DvtVMUStackLogReaderBase) GetFramesForStackIDStackFramesBuffer(id uint64, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("getFramesForStackID:stackFramesBuffer:"), id, unsafe.Pointer(buffer))
	return rv
}
func (d DvtVMUStackLogReaderBase) BinaryImagePathForPCaddress(pcaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryImagePathForPCaddress:"), pcaddress)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) BinaryImageRangeForPCaddress(pcaddress uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("binaryImageRangeForPCaddress:"), pcaddress)
	return rv
}
func (d DvtVMUStackLogReaderBase) FunctionNameForPCaddress(pcaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("functionNameForPCaddress:"), pcaddress)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) FunctionRangeContainingPCaddress(pcaddress uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("functionRangeContainingPCaddress:"), pcaddress)
	return rv
}
func (d DvtVMUStackLogReaderBase) SourcePathForPCaddress(pcaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sourcePathForPCaddress:"), pcaddress)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) SourceFileNameForPCaddress(pcaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sourceFileNameForPCaddress:"), pcaddress)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) SourceLineNumberForPCaddress(pcaddress uint64) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("sourceLineNumberForPCaddress:"), pcaddress)
	return rv
}
func (d DvtVMUStackLogReaderBase) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) SourceFileNameAndLineNumberForPCaddressFullPath(pcaddress uint64, path bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sourceFileNameAndLineNumberForPCaddress:fullPath:"), pcaddress, path)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) ShouldIgnoreSymbolWithNameBinaryPath(name objectivec.IObject, path objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("shouldIgnoreSymbolWithName:binaryPath:"), name, path)
	return rv
}
func (d DvtVMUStackLogReaderBase) _allocationTypeNameForStackIDReturnedBinaryPath(id uint64, path []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_allocationTypeNameForStackID:returnedBinaryPath:"), id, objectivec.IObjectSliceToNSArray(path))
	return objectivec.Object{ID: rv}
}

// AllocationTypeNameForStackIDReturnedBinaryPath is an exported wrapper for the private method _allocationTypeNameForStackIDReturnedBinaryPath.
func (d DvtVMUStackLogReaderBase) AllocationTypeNameForStackIDReturnedBinaryPath(id uint64, path []objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_allocationTypeNameForStackID:returnedBinaryPath:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_allocationTypeNameForStackID:returnedBinaryPath:"}
		return nil, err
	}
	return d._allocationTypeNameForStackIDReturnedBinaryPath(id, path), nil
}

// CanAllocationTypeNameForStackIDReturnedBinaryPath reports whether the receiver responds to the private selector _allocationTypeNameForStackID:returnedBinaryPath:.
func (d DvtVMUStackLogReaderBase) CanAllocationTypeNameForStackIDReturnedBinaryPath() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_allocationTypeNameForStackID:returnedBinaryPath:"))
}
func (d DvtVMUStackLogReaderBase) IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock(backtraces objectivec.IObject, map_ objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("identifyNonObjectsUsingStackBacktraces:classInfoMap:classInfoSetterBlock:"), backtraces, map_, block)
}

func (d DvtVMUStackLogReaderBase) VmuTask() IDvtVMUTask {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuTask"))
	return DvtVMUTaskFromID(objc.ID(rv))
}
func (d DvtVMUStackLogReaderBase) Task() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("task"))
	return rv
}
func (d DvtVMUStackLogReaderBase) Is64bit() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("is64bit"))
	return rv
}
func (d DvtVMUStackLogReaderBase) InspectingLiveProcess() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("inspectingLiveProcess"))
	return rv
}
func (d DvtVMUStackLogReaderBase) UsesLiteMode() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("usesLiteMode"))
	return rv
}
func (d DvtVMUStackLogReaderBase) UsesCoreFile() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("usesCoreFile"))
	return rv
}
func (d DvtVMUStackLogReaderBase) ColdestFrameIsNotThreadId() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("coldestFrameIsNotThreadId"))
	return rv
}
func (d DvtVMUStackLogReaderBase) RegionTracker() IDvtVMUVMRegionTracker {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("regionTracker"))
	return DvtVMUVMRegionTrackerFromID(objc.ID(rv))
}
func (d DvtVMUStackLogReaderBase) Symbolicator() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("symbolicator"))
	return rv
}
func (d DvtVMUStackLogReaderBase) ExcludedFrames() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("excludedFrames"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (d DvtVMUStackLogReaderBase) SetExcludedFrames(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setExcludedFrames:"), value)
}
func (d DvtVMUStackLogReaderBase) NodesInUniquingTable() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("nodesInUniquingTable"))
	return rv
}
func (d DvtVMUStackLogReaderBase) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DvtVMUStackLogReaderBase) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](d.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (d DvtVMUStackLogReaderBase) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUStackLogReaderBase) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
