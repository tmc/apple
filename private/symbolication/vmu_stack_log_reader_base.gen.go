// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUStackLogReaderBase] class.
var (
	_VMUStackLogReaderBaseClass     VMUStackLogReaderBaseClass
	_VMUStackLogReaderBaseClassOnce sync.Once
)

func getVMUStackLogReaderBaseClass() VMUStackLogReaderBaseClass {
	_VMUStackLogReaderBaseClassOnce.Do(func() {
		_VMUStackLogReaderBaseClass = VMUStackLogReaderBaseClass{class: objc.GetClass("VMUStackLogReaderBase")}
	})
	return _VMUStackLogReaderBaseClass
}

// GetVMUStackLogReaderBaseClass returns the class object for VMUStackLogReaderBase.
func GetVMUStackLogReaderBaseClass() VMUStackLogReaderBaseClass {
	return getVMUStackLogReaderBaseClass()
}

type VMUStackLogReaderBaseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUStackLogReaderBaseClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUStackLogReaderBaseClass) Alloc() VMUStackLogReaderBase {
	rv := objc.SendIfResponds[VMUStackLogReaderBase](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUStackLogReaderBase.VmuVMRegionForAddress]
//   - [VMUStackLogReaderBase.BinaryImagePathForPCaddress]
//   - [VMUStackLogReaderBase.SourceFileNameAndLineNumberForPCaddressFullPath]
//   - [VMUStackLogReaderBase.GetFramesForStackIDStackFramesBuffer]
//   - [VMUStackLogReaderBase.BinaryImageRangeForPCaddress]
//   - [VMUStackLogReaderBase.FunctionNameForPCaddress]
//   - [VMUStackLogReaderBase.SourcePathForPCaddress]
//   - [VMUStackLogReaderBase.FunctionRangeContainingPCaddress]
//   - [VMUStackLogReaderBase.EnumerateMSLRecordsAndPayloads]
//   - [VMUStackLogReaderBase.GetFramesForNodeInLiteZoneStackFramesBuffer]
//   - [VMUStackLogReaderBase.GetFramesForAddressSizeInLiteZoneStackFramesBuffer]
//   - [VMUStackLogReaderBase.SourceFileNameForPCaddress]
//   - [VMUStackLogReaderBase.SourceLineNumberForPCaddress]
//   - [VMUStackLogReaderBase._allocationTypeNameForStackIDReturnedBinaryPath]
//   - [VMUStackLogReaderBase.IdentifierForBinaryImagePath]
//   - [VMUStackLogReaderBase.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock]
//   - [VMUStackLogReaderBase.ShouldIgnoreSymbolWithNameBinaryPath]
//   - [VMUStackLogReaderBase.SymbolicatedBacktraceForFramesFrameCountOptions]
//   - [VMUStackLogReaderBase.SymbolicatedBacktraceForNodeNodeDetailsIsLiteZoneOptions]
//   - [VMUStackLogReaderBase.SymbolicatedBacktraceForStackIDOptions]
//   - [VMUStackLogReaderBase.VmuTask]
//   - [VMUStackLogReaderBase.Task]
//   - [VMUStackLogReaderBase.Is64bit]
//   - [VMUStackLogReaderBase.InspectingLiveProcess]
//   - [VMUStackLogReaderBase.UsesLiteMode]
//   - [VMUStackLogReaderBase.UsesCoreFile]
//   - [VMUStackLogReaderBase.ColdestFrameIsNotThreadId]
//   - [VMUStackLogReaderBase.RegionTracker]
//   - [VMUStackLogReaderBase.Symbolicator]
//   - [VMUStackLogReaderBase.ExcludedFrames]
//   - [VMUStackLogReaderBase.SetExcludedFrames]
//   - [VMUStackLogReaderBase.NodesInUniquingTable]
//   - [VMUStackLogReaderBase.Hash]
//   - [VMUStackLogReaderBase.Superclass]
//   - [VMUStackLogReaderBase.Description]
//   - [VMUStackLogReaderBase.DebugDescription]
type VMUStackLogReaderBase struct {
	objectivec.Object
}

// VMUStackLogReaderBaseFromID constructs a [VMUStackLogReaderBase] from an objc.ID.
func VMUStackLogReaderBaseFromID(id objc.ID) VMUStackLogReaderBase {
	return VMUStackLogReaderBase{objectivec.Object{ID: id}}
}

// Ensure VMUStackLogReaderBase implements IVMUStackLogReaderBase.
var _ IVMUStackLogReaderBase = VMUStackLogReaderBase{}

// An interface definition for the [VMUStackLogReaderBase] class.
//
// # Methods
//
//   - [IVMUStackLogReaderBase.VmuVMRegionForAddress]
//   - [IVMUStackLogReaderBase.BinaryImagePathForPCaddress]
//   - [IVMUStackLogReaderBase.SourceFileNameAndLineNumberForPCaddressFullPath]
//   - [IVMUStackLogReaderBase.GetFramesForStackIDStackFramesBuffer]
//   - [IVMUStackLogReaderBase.BinaryImageRangeForPCaddress]
//   - [IVMUStackLogReaderBase.FunctionNameForPCaddress]
//   - [IVMUStackLogReaderBase.SourcePathForPCaddress]
//   - [IVMUStackLogReaderBase.FunctionRangeContainingPCaddress]
//   - [IVMUStackLogReaderBase.EnumerateMSLRecordsAndPayloads]
//   - [IVMUStackLogReaderBase.GetFramesForNodeInLiteZoneStackFramesBuffer]
//   - [IVMUStackLogReaderBase.GetFramesForAddressSizeInLiteZoneStackFramesBuffer]
//   - [IVMUStackLogReaderBase.SourceFileNameForPCaddress]
//   - [IVMUStackLogReaderBase.SourceLineNumberForPCaddress]
//   - [IVMUStackLogReaderBase._allocationTypeNameForStackIDReturnedBinaryPath]
//   - [IVMUStackLogReaderBase.IdentifierForBinaryImagePath]
//   - [IVMUStackLogReaderBase.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock]
//   - [IVMUStackLogReaderBase.ShouldIgnoreSymbolWithNameBinaryPath]
//   - [IVMUStackLogReaderBase.SymbolicatedBacktraceForFramesFrameCountOptions]
//   - [IVMUStackLogReaderBase.SymbolicatedBacktraceForNodeNodeDetailsIsLiteZoneOptions]
//   - [IVMUStackLogReaderBase.SymbolicatedBacktraceForStackIDOptions]
//   - [IVMUStackLogReaderBase.VmuTask]
//   - [IVMUStackLogReaderBase.Task]
//   - [IVMUStackLogReaderBase.Is64bit]
//   - [IVMUStackLogReaderBase.InspectingLiveProcess]
//   - [IVMUStackLogReaderBase.UsesLiteMode]
//   - [IVMUStackLogReaderBase.UsesCoreFile]
//   - [IVMUStackLogReaderBase.ColdestFrameIsNotThreadId]
//   - [IVMUStackLogReaderBase.RegionTracker]
//   - [IVMUStackLogReaderBase.Symbolicator]
//   - [IVMUStackLogReaderBase.ExcludedFrames]
//   - [IVMUStackLogReaderBase.SetExcludedFrames]
//   - [IVMUStackLogReaderBase.NodesInUniquingTable]
//   - [IVMUStackLogReaderBase.Hash]
//   - [IVMUStackLogReaderBase.Superclass]
//   - [IVMUStackLogReaderBase.Description]
//   - [IVMUStackLogReaderBase.DebugDescription]
type IVMUStackLogReaderBase interface {
	objectivec.IObject

	// Topic: Methods

	VmuVMRegionForAddress(address uint64) objectivec.IObject
	BinaryImagePathForPCaddress(pcaddress uint64) objectivec.IObject
	SourceFileNameAndLineNumberForPCaddressFullPath(pcaddress uint64, path bool) objectivec.IObject
	GetFramesForStackIDStackFramesBuffer(id uint64, buffer *uint64) int64
	BinaryImageRangeForPCaddress(pcaddress uint64) unsafe.Pointer
	FunctionNameForPCaddress(pcaddress uint64) objectivec.IObject
	SourcePathForPCaddress(pcaddress uint64) objectivec.IObject
	FunctionRangeContainingPCaddress(pcaddress uint64) unsafe.Pointer
	EnumerateMSLRecordsAndPayloads(payloads unsafe.Pointer) int
	GetFramesForNodeInLiteZoneStackFramesBuffer(node uint32, zone bool, buffer *uint64) int64
	GetFramesForAddressSizeInLiteZoneStackFramesBuffer(address uint64, size uint64, zone bool, buffer *uint64) int64
	SourceFileNameForPCaddress(pcaddress uint64) objectivec.IObject
	SourceLineNumberForPCaddress(pcaddress uint64) uint32
	_allocationTypeNameForStackIDReturnedBinaryPath(id uint64, path []objectivec.IObject) objectivec.IObject
	IdentifierForBinaryImagePath(path objectivec.IObject) objectivec.IObject
	IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock(backtraces objectivec.IObject, map_ objectivec.IObject, block unsafe.Pointer)
	ShouldIgnoreSymbolWithNameBinaryPath(name objectivec.IObject, path objectivec.IObject) bool
	SymbolicatedBacktraceForFramesFrameCountOptions(frames *uint64, count int64, options uint64) objectivec.IObject
	SymbolicatedBacktraceForNodeNodeDetailsIsLiteZoneOptions(node uint32, details unsafe.Pointer, zone bool, options uint64) objectivec.IObject
	SymbolicatedBacktraceForStackIDOptions(id uint64, options uint64) objectivec.IObject
	VmuTask() IVMUTask
	Task() uint32
	Is64bit() bool
	InspectingLiveProcess() bool
	UsesLiteMode() bool
	UsesCoreFile() bool
	ColdestFrameIsNotThreadId() bool
	RegionTracker() IVMUVMRegionTracker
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
func (v VMUStackLogReaderBase) Init() VMUStackLogReaderBase {
	rv := objc.SendIfResponds[VMUStackLogReaderBase](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUStackLogReaderBase) Autorelease() VMUStackLogReaderBase {
	rv := objc.SendIfResponds[VMUStackLogReaderBase](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUStackLogReaderBase creates a new VMUStackLogReaderBase instance.
func NewVMUStackLogReaderBase() VMUStackLogReaderBase {
	class := getVMUStackLogReaderBaseClass()
	rv := objc.SendIfResponds[VMUStackLogReaderBase](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VMUStackLogReaderBase) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogReaderBase) BinaryImagePathForPCaddress(pcaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binaryImagePathForPCaddress:"), pcaddress)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogReaderBase) SourceFileNameAndLineNumberForPCaddressFullPath(pcaddress uint64, path bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sourceFileNameAndLineNumberForPCaddress:fullPath:"), pcaddress, path)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogReaderBase) GetFramesForStackIDStackFramesBuffer(id uint64, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("getFramesForStackID:stackFramesBuffer:"), id, unsafe.Pointer(buffer))
	return rv
}
func (v VMUStackLogReaderBase) BinaryImageRangeForPCaddress(pcaddress uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("binaryImageRangeForPCaddress:"), pcaddress)
	return rv
}
func (v VMUStackLogReaderBase) FunctionNameForPCaddress(pcaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("functionNameForPCaddress:"), pcaddress)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogReaderBase) SourcePathForPCaddress(pcaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sourcePathForPCaddress:"), pcaddress)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogReaderBase) FunctionRangeContainingPCaddress(pcaddress uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("functionRangeContainingPCaddress:"), pcaddress)
	return rv
}
func (v VMUStackLogReaderBase) EnumerateMSLRecordsAndPayloads(payloads unsafe.Pointer) int {
	rv := objc.SendIfResponds[int](v.ID, objc.Sel("enumerateMSLRecordsAndPayloads:"), payloads)
	return rv
}
func (v VMUStackLogReaderBase) GetFramesForNodeInLiteZoneStackFramesBuffer(node uint32, zone bool, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("getFramesForNode:inLiteZone:stackFramesBuffer:"), node, zone, unsafe.Pointer(buffer))
	return rv
}
func (v VMUStackLogReaderBase) GetFramesForAddressSizeInLiteZoneStackFramesBuffer(address uint64, size uint64, zone bool, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("getFramesForAddress:size:inLiteZone:stackFramesBuffer:"), address, size, zone, unsafe.Pointer(buffer))
	return rv
}
func (v VMUStackLogReaderBase) SourceFileNameForPCaddress(pcaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sourceFileNameForPCaddress:"), pcaddress)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogReaderBase) SourceLineNumberForPCaddress(pcaddress uint64) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("sourceLineNumberForPCaddress:"), pcaddress)
	return rv
}
func (v VMUStackLogReaderBase) _allocationTypeNameForStackIDReturnedBinaryPath(id uint64, path []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_allocationTypeNameForStackID:returnedBinaryPath:"), id, objectivec.IObjectSliceToNSArray(path))
	return objectivec.Object{ID: rv}
}

// AllocationTypeNameForStackIDReturnedBinaryPath is an exported wrapper for the private method _allocationTypeNameForStackIDReturnedBinaryPath.
func (v VMUStackLogReaderBase) AllocationTypeNameForStackIDReturnedBinaryPath(id uint64, path []objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_allocationTypeNameForStackID:returnedBinaryPath:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_allocationTypeNameForStackID:returnedBinaryPath:"}
		return nil, err
	}
	return v._allocationTypeNameForStackIDReturnedBinaryPath(id, path), nil
}

// CanAllocationTypeNameForStackIDReturnedBinaryPath reports whether the receiver responds to the private selector _allocationTypeNameForStackID:returnedBinaryPath:.
func (v VMUStackLogReaderBase) CanAllocationTypeNameForStackIDReturnedBinaryPath() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_allocationTypeNameForStackID:returnedBinaryPath:"))
}
func (v VMUStackLogReaderBase) IdentifierForBinaryImagePath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("identifierForBinaryImagePath:"), path)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogReaderBase) IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock(backtraces objectivec.IObject, map_ objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("identifyNonObjectsUsingStackBacktraces:classInfoMap:classInfoSetterBlock:"), backtraces, map_, block)
}
func (v VMUStackLogReaderBase) ShouldIgnoreSymbolWithNameBinaryPath(name objectivec.IObject, path objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("shouldIgnoreSymbolWithName:binaryPath:"), name, path)
	return rv
}
func (v VMUStackLogReaderBase) SymbolicatedBacktraceForFramesFrameCountOptions(frames *uint64, count int64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("symbolicatedBacktraceForFrames:frameCount:options:"), unsafe.Pointer(frames), count, options)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogReaderBase) SymbolicatedBacktraceForNodeNodeDetailsIsLiteZoneOptions(node uint32, details unsafe.Pointer, zone bool, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("symbolicatedBacktraceForNode:nodeDetails:isLiteZone:options:"), node, details, zone, options)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogReaderBase) SymbolicatedBacktraceForStackIDOptions(id uint64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("symbolicatedBacktraceForStackID:options:"), id, options)
	return objectivec.Object{ID: rv}
}

func (v VMUStackLogReaderBase) VmuTask() IVMUTask {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuTask"))
	return VMUTaskFromID(objc.ID(rv))
}
func (v VMUStackLogReaderBase) Task() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("task"))
	return rv
}
func (v VMUStackLogReaderBase) Is64bit() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("is64bit"))
	return rv
}
func (v VMUStackLogReaderBase) InspectingLiveProcess() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("inspectingLiveProcess"))
	return rv
}
func (v VMUStackLogReaderBase) UsesLiteMode() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("usesLiteMode"))
	return rv
}
func (v VMUStackLogReaderBase) UsesCoreFile() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("usesCoreFile"))
	return rv
}
func (v VMUStackLogReaderBase) ColdestFrameIsNotThreadId() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("coldestFrameIsNotThreadId"))
	return rv
}
func (v VMUStackLogReaderBase) RegionTracker() IVMUVMRegionTracker {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("regionTracker"))
	return VMUVMRegionTrackerFromID(objc.ID(rv))
}
func (v VMUStackLogReaderBase) Symbolicator() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("symbolicator"))
	return rv
}
func (v VMUStackLogReaderBase) ExcludedFrames() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("excludedFrames"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (v VMUStackLogReaderBase) SetExcludedFrames(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setExcludedFrames:"), value)
}
func (v VMUStackLogReaderBase) NodesInUniquingTable() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("nodesInUniquingTable"))
	return rv
}
func (v VMUStackLogReaderBase) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}
func (v VMUStackLogReaderBase) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](v.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (v VMUStackLogReaderBase) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUStackLogReaderBase) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
