// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [DvtVMUStackLogReaderBase._allocationTypeNameForStackIDReturnedBinaryPath]
//   - [DvtVMUStackLogReaderBase.BinaryImagePathForPCaddress]
//   - [DvtVMUStackLogReaderBase.BinaryImageRangeForPCaddress]
//   - [DvtVMUStackLogReaderBase.ColdestFrameIsNotThreadId]
//   - [DvtVMUStackLogReaderBase.EnumerateMSLRecordsAndPayloads]
//   - [DvtVMUStackLogReaderBase.ExcludedFrames]
//   - [DvtVMUStackLogReaderBase.SetExcludedFrames]
//   - [DvtVMUStackLogReaderBase.FunctionNameForPCaddress]
//   - [DvtVMUStackLogReaderBase.FunctionRangeContainingPCaddress]
//   - [DvtVMUStackLogReaderBase.GetFramesForAddressSizeInLiteZoneStackFramesBuffer]
//   - [DvtVMUStackLogReaderBase.GetFramesForNodeInLiteZoneStackFramesBuffer]
//   - [DvtVMUStackLogReaderBase.GetFramesForStackIDStackFramesBuffer]
//   - [DvtVMUStackLogReaderBase.IdentifierForBinaryImagePath]
//   - [DvtVMUStackLogReaderBase.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock]
//   - [DvtVMUStackLogReaderBase.InspectingLiveProcess]
//   - [DvtVMUStackLogReaderBase.Is64bit]
//   - [DvtVMUStackLogReaderBase.RegionTracker]
//   - [DvtVMUStackLogReaderBase.ShouldIgnoreSymbolWithNameBinaryPath]
//   - [DvtVMUStackLogReaderBase.SourceFileNameAndLineNumberForPCaddressFullPath]
//   - [DvtVMUStackLogReaderBase.SourceFileNameForPCaddress]
//   - [DvtVMUStackLogReaderBase.SourceLineNumberForPCaddress]
//   - [DvtVMUStackLogReaderBase.SourcePathForPCaddress]
//   - [DvtVMUStackLogReaderBase.SymbolicatedBacktraceForFramesFrameCountOptions]
//   - [DvtVMUStackLogReaderBase.SymbolicatedBacktraceForStackIDOptions]
//   - [DvtVMUStackLogReaderBase.Symbolicator]
//   - [DvtVMUStackLogReaderBase.Task]
//   - [DvtVMUStackLogReaderBase.UsesCoreFile]
//   - [DvtVMUStackLogReaderBase.UsesLiteMode]
//   - [DvtVMUStackLogReaderBase.VmuTask]
//   - [DvtVMUStackLogReaderBase.VmuVMRegionForAddress]
//   - [DvtVMUStackLogReaderBase.DebugDescription]
//   - [DvtVMUStackLogReaderBase.Description]
//   - [DvtVMUStackLogReaderBase.Hash]
//   - [DvtVMUStackLogReaderBase.Superclass]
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
//   - [IDvtVMUStackLogReaderBase._allocationTypeNameForStackIDReturnedBinaryPath]
//   - [IDvtVMUStackLogReaderBase.BinaryImagePathForPCaddress]
//   - [IDvtVMUStackLogReaderBase.BinaryImageRangeForPCaddress]
//   - [IDvtVMUStackLogReaderBase.ColdestFrameIsNotThreadId]
//   - [IDvtVMUStackLogReaderBase.EnumerateMSLRecordsAndPayloads]
//   - [IDvtVMUStackLogReaderBase.ExcludedFrames]
//   - [IDvtVMUStackLogReaderBase.SetExcludedFrames]
//   - [IDvtVMUStackLogReaderBase.FunctionNameForPCaddress]
//   - [IDvtVMUStackLogReaderBase.FunctionRangeContainingPCaddress]
//   - [IDvtVMUStackLogReaderBase.GetFramesForAddressSizeInLiteZoneStackFramesBuffer]
//   - [IDvtVMUStackLogReaderBase.GetFramesForNodeInLiteZoneStackFramesBuffer]
//   - [IDvtVMUStackLogReaderBase.GetFramesForStackIDStackFramesBuffer]
//   - [IDvtVMUStackLogReaderBase.IdentifierForBinaryImagePath]
//   - [IDvtVMUStackLogReaderBase.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock]
//   - [IDvtVMUStackLogReaderBase.InspectingLiveProcess]
//   - [IDvtVMUStackLogReaderBase.Is64bit]
//   - [IDvtVMUStackLogReaderBase.RegionTracker]
//   - [IDvtVMUStackLogReaderBase.ShouldIgnoreSymbolWithNameBinaryPath]
//   - [IDvtVMUStackLogReaderBase.SourceFileNameAndLineNumberForPCaddressFullPath]
//   - [IDvtVMUStackLogReaderBase.SourceFileNameForPCaddress]
//   - [IDvtVMUStackLogReaderBase.SourceLineNumberForPCaddress]
//   - [IDvtVMUStackLogReaderBase.SourcePathForPCaddress]
//   - [IDvtVMUStackLogReaderBase.SymbolicatedBacktraceForFramesFrameCountOptions]
//   - [IDvtVMUStackLogReaderBase.SymbolicatedBacktraceForStackIDOptions]
//   - [IDvtVMUStackLogReaderBase.Symbolicator]
//   - [IDvtVMUStackLogReaderBase.Task]
//   - [IDvtVMUStackLogReaderBase.UsesCoreFile]
//   - [IDvtVMUStackLogReaderBase.UsesLiteMode]
//   - [IDvtVMUStackLogReaderBase.VmuTask]
//   - [IDvtVMUStackLogReaderBase.VmuVMRegionForAddress]
//   - [IDvtVMUStackLogReaderBase.DebugDescription]
//   - [IDvtVMUStackLogReaderBase.Description]
//   - [IDvtVMUStackLogReaderBase.Hash]
//   - [IDvtVMUStackLogReaderBase.Superclass]
type IDvtVMUStackLogReaderBase interface {
	objectivec.IObject

	// Topic: Methods

	_allocationTypeNameForStackIDReturnedBinaryPath(id uint64, path *objc.ID) objectivec.IObject
	BinaryImagePathForPCaddress(pCaddress uint64) objectivec.IObject
	BinaryImageRangeForPCaddress(pCaddress uint64) VMURange
	ColdestFrameIsNotThreadId() bool
	EnumerateMSLRecordsAndPayloads(payloads VoidHandler) int32
	ExcludedFrames() foundation.INSSet
	SetExcludedFrames(value foundation.INSSet)
	FunctionNameForPCaddress(pCaddress uint64) objectivec.IObject
	FunctionRangeContainingPCaddress(pCaddress uint64) VMURange
	GetFramesForAddressSizeInLiteZoneStackFramesBuffer(address uint64, size uint64, zone bool, buffer *uint64) int64
	GetFramesForNodeInLiteZoneStackFramesBuffer(node uint32, zone bool, buffer *uint64) int64
	GetFramesForStackIDStackFramesBuffer(id uint64, buffer *uint64) int64
	IdentifierForBinaryImagePath(path objectivec.IObject) objectivec.IObject
	IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock(backtraces objectivec.IObject, map_ objectivec.IObject, block VoidHandler)
	InspectingLiveProcess() bool
	Is64bit() bool
	RegionTracker() IDvtVMUVMRegionTracker
	ShouldIgnoreSymbolWithNameBinaryPath(name objectivec.IObject, path objectivec.IObject) bool
	SourceFileNameAndLineNumberForPCaddressFullPath(pCaddress uint64, path bool) objectivec.IObject
	SourceFileNameForPCaddress(pCaddress uint64) objectivec.IObject
	SourceLineNumberForPCaddress(pCaddress uint64) uint32
	SourcePathForPCaddress(pCaddress uint64) objectivec.IObject
	SymbolicatedBacktraceForFramesFrameCountOptions(frames *uint64, count int64, options uint64) objectivec.IObject
	SymbolicatedBacktraceForStackIDOptions(id uint64, options uint64) objectivec.IObject
	Symbolicator() CSTypeRef
	Task() uint32
	UsesCoreFile() bool
	UsesLiteMode() bool
	VmuTask() IDvtVMUTask
	VmuVMRegionForAddress(address uint64) objectivec.IObject
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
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

func (d DvtVMUStackLogReaderBase) _allocationTypeNameForStackIDReturnedBinaryPath(id uint64, path *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_allocationTypeNameForStackID:returnedBinaryPath:"), id, unsafe.Pointer(path))
	return objectivec.Object{ID: rv}
}

// AllocationTypeNameForStackIDReturnedBinaryPath is an exported wrapper for the private method _allocationTypeNameForStackIDReturnedBinaryPath.
func (d DvtVMUStackLogReaderBase) AllocationTypeNameForStackIDReturnedBinaryPath(id uint64, path *objc.ID) (objectivec.IObject, error) {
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
func (d DvtVMUStackLogReaderBase) BinaryImagePathForPCaddress(pCaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryImagePathForPCaddress:"), pCaddress)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) BinaryImageRangeForPCaddress(pCaddress uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("binaryImageRangeForPCaddress:"), pCaddress)
	return VMURange(rv)
}
func (d DvtVMUStackLogReaderBase) EnumerateMSLRecordsAndPayloads(payloads VoidHandler) int32 {
	_block0, _cleanup0 := NewVoidBlock(payloads)
	defer _cleanup0()
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("enumerateMSLRecordsAndPayloads:"), _block0)
	return rv
}
func (d DvtVMUStackLogReaderBase) FunctionNameForPCaddress(pCaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("functionNameForPCaddress:"), pCaddress)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) FunctionRangeContainingPCaddress(pCaddress uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("functionRangeContainingPCaddress:"), pCaddress)
	return VMURange(rv)
}
func (d DvtVMUStackLogReaderBase) GetFramesForAddressSizeInLiteZoneStackFramesBuffer(address uint64, size uint64, zone bool, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("getFramesForAddress:size:inLiteZone:stackFramesBuffer:"), address, size, zone, unsafe.Pointer(buffer))
	return rv
}
func (d DvtVMUStackLogReaderBase) GetFramesForNodeInLiteZoneStackFramesBuffer(node uint32, zone bool, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("getFramesForNode:inLiteZone:stackFramesBuffer:"), node, zone, unsafe.Pointer(buffer))
	return rv
}
func (d DvtVMUStackLogReaderBase) GetFramesForStackIDStackFramesBuffer(id uint64, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("getFramesForStackID:stackFramesBuffer:"), id, unsafe.Pointer(buffer))
	return rv
}
func (d DvtVMUStackLogReaderBase) IdentifierForBinaryImagePath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("identifierForBinaryImagePath:"), path)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock(backtraces objectivec.IObject, map_ objectivec.IObject, block VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("identifyNonObjectsUsingStackBacktraces:classInfoMap:classInfoSetterBlock:"), backtraces, map_, _block2)
}
func (d DvtVMUStackLogReaderBase) ShouldIgnoreSymbolWithNameBinaryPath(name objectivec.IObject, path objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("shouldIgnoreSymbolWithName:binaryPath:"), name, path)
	return rv
}
func (d DvtVMUStackLogReaderBase) SourceFileNameAndLineNumberForPCaddressFullPath(pCaddress uint64, path bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sourceFileNameAndLineNumberForPCaddress:fullPath:"), pCaddress, path)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) SourceFileNameForPCaddress(pCaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sourceFileNameForPCaddress:"), pCaddress)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) SourceLineNumberForPCaddress(pCaddress uint64) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("sourceLineNumberForPCaddress:"), pCaddress)
	return rv
}
func (d DvtVMUStackLogReaderBase) SourcePathForPCaddress(pCaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sourcePathForPCaddress:"), pCaddress)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) SymbolicatedBacktraceForFramesFrameCountOptions(frames *uint64, count int64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("symbolicatedBacktraceForFrames:frameCount:options:"), unsafe.Pointer(frames), count, options)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) SymbolicatedBacktraceForStackIDOptions(id uint64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("symbolicatedBacktraceForStackID:options:"), id, options)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogReaderBase) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}

func (d DvtVMUStackLogReaderBase) ColdestFrameIsNotThreadId() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("coldestFrameIsNotThreadId"))
	return rv
}
func (d DvtVMUStackLogReaderBase) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUStackLogReaderBase) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUStackLogReaderBase) ExcludedFrames() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("excludedFrames"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (d DvtVMUStackLogReaderBase) SetExcludedFrames(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setExcludedFrames:"), value)
}
func (d DvtVMUStackLogReaderBase) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DvtVMUStackLogReaderBase) InspectingLiveProcess() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("inspectingLiveProcess"))
	return rv
}
func (d DvtVMUStackLogReaderBase) Is64bit() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("is64bit"))
	return rv
}
func (d DvtVMUStackLogReaderBase) RegionTracker() IDvtVMUVMRegionTracker {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("regionTracker"))
	return DvtVMUVMRegionTrackerFromID(objc.ID(rv))
}
func (d DvtVMUStackLogReaderBase) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
func (d DvtVMUStackLogReaderBase) Symbolicator() CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](d.ID, objc.Sel("symbolicator"))
	return CSTypeRef(rv)
}
func (d DvtVMUStackLogReaderBase) Task() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("task"))
	return rv
}
func (d DvtVMUStackLogReaderBase) UsesCoreFile() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("usesCoreFile"))
	return rv
}
func (d DvtVMUStackLogReaderBase) UsesLiteMode() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("usesLiteMode"))
	return rv
}
func (d DvtVMUStackLogReaderBase) VmuTask() IDvtVMUTask {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuTask"))
	return DvtVMUTaskFromID(objc.ID(rv))
}

// EnumerateMSLRecordsAndPayloadsSync is a synchronous wrapper around [DvtVMUStackLogReaderBase.EnumerateMSLRecordsAndPayloads].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUStackLogReaderBase) EnumerateMSLRecordsAndPayloadsSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateMSLRecordsAndPayloads(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlockSync is a synchronous wrapper around [DvtVMUStackLogReaderBase.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUStackLogReaderBase) IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlockSync(ctx context.Context, backtraces objectivec.IObject, map_ objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock(backtraces, map_, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
