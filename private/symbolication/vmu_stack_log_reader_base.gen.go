// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [VMUStackLogReaderBase._allocationTypeNameForStackIDReturnedBinaryPath]
//   - [VMUStackLogReaderBase.BinaryImagePathForPCaddress]
//   - [VMUStackLogReaderBase.BinaryImageRangeForPCaddress]
//   - [VMUStackLogReaderBase.ColdestFrameIsNotThreadId]
//   - [VMUStackLogReaderBase.EnumerateMSLRecordsAndPayloads]
//   - [VMUStackLogReaderBase.ExcludedFrames]
//   - [VMUStackLogReaderBase.SetExcludedFrames]
//   - [VMUStackLogReaderBase.FunctionNameForPCaddress]
//   - [VMUStackLogReaderBase.FunctionRangeContainingPCaddress]
//   - [VMUStackLogReaderBase.GetFramesForAddressSizeInLiteZoneStackFramesBuffer]
//   - [VMUStackLogReaderBase.GetFramesForNodeInLiteZoneStackFramesBuffer]
//   - [VMUStackLogReaderBase.GetFramesForStackIDStackFramesBuffer]
//   - [VMUStackLogReaderBase.IdentifierForBinaryImagePath]
//   - [VMUStackLogReaderBase.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock]
//   - [VMUStackLogReaderBase.InspectingLiveProcess]
//   - [VMUStackLogReaderBase.Is64bit]
//   - [VMUStackLogReaderBase.RegionTracker]
//   - [VMUStackLogReaderBase.ShouldIgnoreSymbolWithNameBinaryPath]
//   - [VMUStackLogReaderBase.SourceFileNameAndLineNumberForPCaddressFullPath]
//   - [VMUStackLogReaderBase.SourceFileNameForPCaddress]
//   - [VMUStackLogReaderBase.SourceLineNumberForPCaddress]
//   - [VMUStackLogReaderBase.SourcePathForPCaddress]
//   - [VMUStackLogReaderBase.SymbolicatedBacktraceForFramesFrameCountOptions]
//   - [VMUStackLogReaderBase.SymbolicatedBacktraceForStackIDOptions]
//   - [VMUStackLogReaderBase.Symbolicator]
//   - [VMUStackLogReaderBase.Task]
//   - [VMUStackLogReaderBase.UsesCoreFile]
//   - [VMUStackLogReaderBase.UsesLiteMode]
//   - [VMUStackLogReaderBase.VmuTask]
//   - [VMUStackLogReaderBase.VmuVMRegionForAddress]
//   - [VMUStackLogReaderBase.DebugDescription]
//   - [VMUStackLogReaderBase.Description]
//   - [VMUStackLogReaderBase.Hash]
//   - [VMUStackLogReaderBase.Superclass]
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
//   - [IVMUStackLogReaderBase._allocationTypeNameForStackIDReturnedBinaryPath]
//   - [IVMUStackLogReaderBase.BinaryImagePathForPCaddress]
//   - [IVMUStackLogReaderBase.BinaryImageRangeForPCaddress]
//   - [IVMUStackLogReaderBase.ColdestFrameIsNotThreadId]
//   - [IVMUStackLogReaderBase.EnumerateMSLRecordsAndPayloads]
//   - [IVMUStackLogReaderBase.ExcludedFrames]
//   - [IVMUStackLogReaderBase.SetExcludedFrames]
//   - [IVMUStackLogReaderBase.FunctionNameForPCaddress]
//   - [IVMUStackLogReaderBase.FunctionRangeContainingPCaddress]
//   - [IVMUStackLogReaderBase.GetFramesForAddressSizeInLiteZoneStackFramesBuffer]
//   - [IVMUStackLogReaderBase.GetFramesForNodeInLiteZoneStackFramesBuffer]
//   - [IVMUStackLogReaderBase.GetFramesForStackIDStackFramesBuffer]
//   - [IVMUStackLogReaderBase.IdentifierForBinaryImagePath]
//   - [IVMUStackLogReaderBase.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock]
//   - [IVMUStackLogReaderBase.InspectingLiveProcess]
//   - [IVMUStackLogReaderBase.Is64bit]
//   - [IVMUStackLogReaderBase.RegionTracker]
//   - [IVMUStackLogReaderBase.ShouldIgnoreSymbolWithNameBinaryPath]
//   - [IVMUStackLogReaderBase.SourceFileNameAndLineNumberForPCaddressFullPath]
//   - [IVMUStackLogReaderBase.SourceFileNameForPCaddress]
//   - [IVMUStackLogReaderBase.SourceLineNumberForPCaddress]
//   - [IVMUStackLogReaderBase.SourcePathForPCaddress]
//   - [IVMUStackLogReaderBase.SymbolicatedBacktraceForFramesFrameCountOptions]
//   - [IVMUStackLogReaderBase.SymbolicatedBacktraceForStackIDOptions]
//   - [IVMUStackLogReaderBase.Symbolicator]
//   - [IVMUStackLogReaderBase.Task]
//   - [IVMUStackLogReaderBase.UsesCoreFile]
//   - [IVMUStackLogReaderBase.UsesLiteMode]
//   - [IVMUStackLogReaderBase.VmuTask]
//   - [IVMUStackLogReaderBase.VmuVMRegionForAddress]
//   - [IVMUStackLogReaderBase.DebugDescription]
//   - [IVMUStackLogReaderBase.Description]
//   - [IVMUStackLogReaderBase.Hash]
//   - [IVMUStackLogReaderBase.Superclass]
type IVMUStackLogReaderBase interface {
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
	RegionTracker() IVMUVMRegionTracker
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
	VmuTask() IVMUTask
	VmuVMRegionForAddress(address uint64) objectivec.IObject
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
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

func (v VMUStackLogReaderBase) _allocationTypeNameForStackIDReturnedBinaryPath(id uint64, path *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_allocationTypeNameForStackID:returnedBinaryPath:"), id, unsafe.Pointer(path))
	return objectivec.Object{ID: rv}
}

// AllocationTypeNameForStackIDReturnedBinaryPath is an exported wrapper for the private method _allocationTypeNameForStackIDReturnedBinaryPath.
func (v VMUStackLogReaderBase) AllocationTypeNameForStackIDReturnedBinaryPath(id uint64, path *objc.ID) (objectivec.IObject, error) {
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
func (v VMUStackLogReaderBase) BinaryImagePathForPCaddress(pCaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binaryImagePathForPCaddress:"), pCaddress)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogReaderBase) BinaryImageRangeForPCaddress(pCaddress uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](v.ID, objc.Sel("binaryImageRangeForPCaddress:"), pCaddress)
	return VMURange(rv)
}
func (v VMUStackLogReaderBase) EnumerateMSLRecordsAndPayloads(payloads VoidHandler) int32 {
	_block0, _cleanup0 := NewVoidBlock(payloads)
	defer _cleanup0()
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("enumerateMSLRecordsAndPayloads:"), _block0)
	return rv
}
func (v VMUStackLogReaderBase) FunctionNameForPCaddress(pCaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("functionNameForPCaddress:"), pCaddress)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogReaderBase) FunctionRangeContainingPCaddress(pCaddress uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](v.ID, objc.Sel("functionRangeContainingPCaddress:"), pCaddress)
	return VMURange(rv)
}
func (v VMUStackLogReaderBase) GetFramesForAddressSizeInLiteZoneStackFramesBuffer(address uint64, size uint64, zone bool, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("getFramesForAddress:size:inLiteZone:stackFramesBuffer:"), address, size, zone, unsafe.Pointer(buffer))
	return rv
}
func (v VMUStackLogReaderBase) GetFramesForNodeInLiteZoneStackFramesBuffer(node uint32, zone bool, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("getFramesForNode:inLiteZone:stackFramesBuffer:"), node, zone, unsafe.Pointer(buffer))
	return rv
}
func (v VMUStackLogReaderBase) GetFramesForStackIDStackFramesBuffer(id uint64, buffer *uint64) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("getFramesForStackID:stackFramesBuffer:"), id, unsafe.Pointer(buffer))
	return rv
}
func (v VMUStackLogReaderBase) IdentifierForBinaryImagePath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("identifierForBinaryImagePath:"), path)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogReaderBase) IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock(backtraces objectivec.IObject, map_ objectivec.IObject, block VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("identifyNonObjectsUsingStackBacktraces:classInfoMap:classInfoSetterBlock:"), backtraces, map_, _block2)
}
func (v VMUStackLogReaderBase) ShouldIgnoreSymbolWithNameBinaryPath(name objectivec.IObject, path objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("shouldIgnoreSymbolWithName:binaryPath:"), name, path)
	return rv
}
func (v VMUStackLogReaderBase) SourceFileNameAndLineNumberForPCaddressFullPath(pCaddress uint64, path bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sourceFileNameAndLineNumberForPCaddress:fullPath:"), pCaddress, path)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogReaderBase) SourceFileNameForPCaddress(pCaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sourceFileNameForPCaddress:"), pCaddress)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogReaderBase) SourceLineNumberForPCaddress(pCaddress uint64) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("sourceLineNumberForPCaddress:"), pCaddress)
	return rv
}
func (v VMUStackLogReaderBase) SourcePathForPCaddress(pCaddress uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sourcePathForPCaddress:"), pCaddress)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogReaderBase) SymbolicatedBacktraceForFramesFrameCountOptions(frames *uint64, count int64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("symbolicatedBacktraceForFrames:frameCount:options:"), unsafe.Pointer(frames), count, options)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogReaderBase) SymbolicatedBacktraceForStackIDOptions(id uint64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("symbolicatedBacktraceForStackID:options:"), id, options)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogReaderBase) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}

func (v VMUStackLogReaderBase) ColdestFrameIsNotThreadId() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("coldestFrameIsNotThreadId"))
	return rv
}
func (v VMUStackLogReaderBase) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUStackLogReaderBase) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUStackLogReaderBase) ExcludedFrames() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("excludedFrames"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (v VMUStackLogReaderBase) SetExcludedFrames(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setExcludedFrames:"), value)
}
func (v VMUStackLogReaderBase) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}
func (v VMUStackLogReaderBase) InspectingLiveProcess() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("inspectingLiveProcess"))
	return rv
}
func (v VMUStackLogReaderBase) Is64bit() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("is64bit"))
	return rv
}
func (v VMUStackLogReaderBase) RegionTracker() IVMUVMRegionTracker {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("regionTracker"))
	return VMUVMRegionTrackerFromID(objc.ID(rv))
}
func (v VMUStackLogReaderBase) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}
func (v VMUStackLogReaderBase) Symbolicator() CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](v.ID, objc.Sel("symbolicator"))
	return CSTypeRef(rv)
}
func (v VMUStackLogReaderBase) Task() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("task"))
	return rv
}
func (v VMUStackLogReaderBase) UsesCoreFile() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("usesCoreFile"))
	return rv
}
func (v VMUStackLogReaderBase) UsesLiteMode() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("usesLiteMode"))
	return rv
}
func (v VMUStackLogReaderBase) VmuTask() IVMUTask {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuTask"))
	return VMUTaskFromID(objc.ID(rv))
}

// EnumerateMSLRecordsAndPayloadsSync is a synchronous wrapper around [VMUStackLogReaderBase.EnumerateMSLRecordsAndPayloads].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUStackLogReaderBase) EnumerateMSLRecordsAndPayloadsSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateMSLRecordsAndPayloads(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlockSync is a synchronous wrapper around [VMUStackLogReaderBase.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUStackLogReaderBase) IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlockSync(ctx context.Context, backtraces objectivec.IObject, map_ objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	v.IdentifyNonObjectsUsingStackBacktracesClassInfoMapClassInfoSetterBlock(backtraces, map_, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
