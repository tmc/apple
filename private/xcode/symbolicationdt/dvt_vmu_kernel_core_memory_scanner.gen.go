// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUKernelCoreMemoryScanner] class.
var (
	_DvtVMUKernelCoreMemoryScannerClass     DvtVMUKernelCoreMemoryScannerClass
	_DvtVMUKernelCoreMemoryScannerClassOnce sync.Once
)

func getDvtVMUKernelCoreMemoryScannerClass() DvtVMUKernelCoreMemoryScannerClass {
	_DvtVMUKernelCoreMemoryScannerClassOnce.Do(func() {
		_DvtVMUKernelCoreMemoryScannerClass = DvtVMUKernelCoreMemoryScannerClass{class: objc.GetClass("DVT_VMUKernelCoreMemoryScanner")}
	})
	return _DvtVMUKernelCoreMemoryScannerClass
}

// GetDvtVMUKernelCoreMemoryScannerClass returns the class object for DVT_VMUKernelCoreMemoryScanner.
func GetDvtVMUKernelCoreMemoryScannerClass() DvtVMUKernelCoreMemoryScannerClass {
	return getDvtVMUKernelCoreMemoryScannerClass()
}

type DvtVMUKernelCoreMemoryScannerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUKernelCoreMemoryScannerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUKernelCoreMemoryScannerClass) Alloc() DvtVMUKernelCoreMemoryScanner {
	rv := objc.SendIfResponds[DvtVMUKernelCoreMemoryScanner](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUKernelCoreMemoryScanner._addSpecialNodesFromTask]
//   - [DvtVMUKernelCoreMemoryScanner._addThreadNodesFromTask]
//   - [DvtVMUKernelCoreMemoryScanner._buildRegionFirstBlockIndexOnPageArrays]
//   - [DvtVMUKernelCoreMemoryScanner._cachedVariantForGenericInfoVariantKey]
//   - [DvtVMUKernelCoreMemoryScanner._callRemoteMallocEnumeratorsBlock]
//   - [DvtVMUKernelCoreMemoryScanner._destroyLinearClassInfos]
//   - [DvtVMUKernelCoreMemoryScanner._enumerateZallocZonesBlocks]
//   - [DvtVMUKernelCoreMemoryScanner._findMarkedAbandonedBlocks]
//   - [DvtVMUKernelCoreMemoryScanner._identifyAllocations]
//   - [DvtVMUKernelCoreMemoryScanner._identifyNonObjectsPointedToByTypedIvars]
//   - [DvtVMUKernelCoreMemoryScanner._identifyNonObjectsUsingStackBacktrace]
//   - [DvtVMUKernelCoreMemoryScanner._identifyObjectsUsingIsaPointers]
//   - [DvtVMUKernelCoreMemoryScanner._indexForClassInfo]
//   - [DvtVMUKernelCoreMemoryScanner._initializeRegionMallocBlockCounts]
//   - [DvtVMUKernelCoreMemoryScanner._lengthOfMappedFileOfRegion]
//   - [DvtVMUKernelCoreMemoryScanner._nodeForAddressCheckMaxInteriorOffset]
//   - [DvtVMUKernelCoreMemoryScanner._readonlyRegionRanges]
//   - [DvtVMUKernelCoreMemoryScanner._registerVariantForGenericInfoVariantKey]
//   - [DvtVMUKernelCoreMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [DvtVMUKernelCoreMemoryScanner._shortenScannableRangeOfMappedFile]
//   - [DvtVMUKernelCoreMemoryScanner._sortAndClassifyBlocks]
//   - [DvtVMUKernelCoreMemoryScanner._sortBlocks]
//   - [DvtVMUKernelCoreMemoryScanner._typeNameForZoneName]
//   - [DvtVMUKernelCoreMemoryScanner._updateLinearClassInfos]
//   - [DvtVMUKernelCoreMemoryScanner._withMemoryReaderBlock]
//   - [DvtVMUKernelCoreMemoryScanner._withOrderedNodeMapper]
//   - [DvtVMUKernelCoreMemoryScanner.AbandonedMarkingEnabled]
//   - [DvtVMUKernelCoreMemoryScanner.SetAbandonedMarkingEnabled]
//   - [DvtVMUKernelCoreMemoryScanner.AddAllNodesFromTaskWithError]
//   - [DvtVMUKernelCoreMemoryScanner.AddMallocNodes]
//   - [DvtVMUKernelCoreMemoryScanner.AddMallocNodesFromTask]
//   - [DvtVMUKernelCoreMemoryScanner.AddMallocNodesFromTaskWithError]
//   - [DvtVMUKernelCoreMemoryScanner.AddRootNodesFromTask]
//   - [DvtVMUKernelCoreMemoryScanner.AddRootNodesFromTaskWithError]
//   - [DvtVMUKernelCoreMemoryScanner.AddressIsInDataSegment]
//   - [DvtVMUKernelCoreMemoryScanner.ApplyTypeOverlayToMutableInfo]
//   - [DvtVMUKernelCoreMemoryScanner.BinaryImagesDescription]
//   - [DvtVMUKernelCoreMemoryScanner.Blocks]
//   - [DvtVMUKernelCoreMemoryScanner.ClassInfoForObjectAtAddress]
//   - [DvtVMUKernelCoreMemoryScanner.ClearCrashReporterInfoForMappedFileRegion]
//   - [DvtVMUKernelCoreMemoryScanner.CopyUserMarked]
//   - [DvtVMUKernelCoreMemoryScanner.DebugTimer]
//   - [DvtVMUKernelCoreMemoryScanner.SetDebugTimer]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateNodesWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateObjectsWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateReferencesWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateRegionsWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.ExactScanningEnabled]
//   - [DvtVMUKernelCoreMemoryScanner.SetExactScanningEnabled]
//   - [DvtVMUKernelCoreMemoryScanner.ExecutablePath]
//   - [DvtVMUKernelCoreMemoryScanner.GetCachedScanInfoForClassWithIsaClassInfoScanCaches]
//   - [DvtVMUKernelCoreMemoryScanner.HasClassInfosDerivedFromStackBacktraces]
//   - [DvtVMUKernelCoreMemoryScanner.HasLabelsForNodes]
//   - [DvtVMUKernelCoreMemoryScanner.IdleExitStatus]
//   - [DvtVMUKernelCoreMemoryScanner.Is64bit]
//   - [DvtVMUKernelCoreMemoryScanner.IsTranslatedByRosetta]
//   - [DvtVMUKernelCoreMemoryScanner.KernelPageSize]
//   - [DvtVMUKernelCoreMemoryScanner.LabelForNode]
//   - [DvtVMUKernelCoreMemoryScanner.Ledger]
//   - [DvtVMUKernelCoreMemoryScanner.LedgerValueForKeyKeyExists]
//   - [DvtVMUKernelCoreMemoryScanner.MallocNodeCount]
//   - [DvtVMUKernelCoreMemoryScanner.MaxInteriorOffset]
//   - [DvtVMUKernelCoreMemoryScanner.SetMaxInteriorOffset]
//   - [DvtVMUKernelCoreMemoryScanner.MemoryCache]
//   - [DvtVMUKernelCoreMemoryScanner.NodeCount]
//   - [DvtVMUKernelCoreMemoryScanner.NodeForAddress]
//   - [DvtVMUKernelCoreMemoryScanner.NodeNamespaceSize]
//   - [DvtVMUKernelCoreMemoryScanner.ObjectContentLevel]
//   - [DvtVMUKernelCoreMemoryScanner.SetObjectContentLevel]
//   - [DvtVMUKernelCoreMemoryScanner.ObjectIdentifier]
//   - [DvtVMUKernelCoreMemoryScanner.PhysicalFootprint]
//   - [DvtVMUKernelCoreMemoryScanner.PhysicalFootprintPeak]
//   - [DvtVMUKernelCoreMemoryScanner.Pid]
//   - [DvtVMUKernelCoreMemoryScanner.PrintRuntimeMetadataInfo]
//   - [DvtVMUKernelCoreMemoryScanner.ProcessDescriptionString]
//   - [DvtVMUKernelCoreMemoryScanner.ProcessName]
//   - [DvtVMUKernelCoreMemoryScanner.ProcessSnapshotGraph]
//   - [DvtVMUKernelCoreMemoryScanner.ProcessSnapshotGraphWithOptions]
//   - [DvtVMUKernelCoreMemoryScanner.RealizedClasses]
//   - [DvtVMUKernelCoreMemoryScanner.RecordRuntimeMetadataChunkInfo]
//   - [DvtVMUKernelCoreMemoryScanner.SetRecordRuntimeMetadataChunkInfo]
//   - [DvtVMUKernelCoreMemoryScanner.RefineTypesWithOverlay]
//   - [DvtVMUKernelCoreMemoryScanner.RegionCount]
//   - [DvtVMUKernelCoreMemoryScanner.Regions]
//   - [DvtVMUKernelCoreMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [DvtVMUKernelCoreMemoryScanner.ScanOverlay]
//   - [DvtVMUKernelCoreMemoryScanner.ScanningMask]
//   - [DvtVMUKernelCoreMemoryScanner.SetScanningMask]
//   - [DvtVMUKernelCoreMemoryScanner.SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress]
//   - [DvtVMUKernelCoreMemoryScanner.SetNodeScanningLogger]
//   - [DvtVMUKernelCoreMemoryScanner.SetReferenceScanningLogger]
//   - [DvtVMUKernelCoreMemoryScanner.ShortLabelForNode]
//   - [DvtVMUKernelCoreMemoryScanner.ShowRawClassNames]
//   - [DvtVMUKernelCoreMemoryScanner.SetShowRawClassNames]
//   - [DvtVMUKernelCoreMemoryScanner.SuspendTimeContinuous]
//   - [DvtVMUKernelCoreMemoryScanner.ThreadCount]
//   - [DvtVMUKernelCoreMemoryScanner.UnmapAllRegions]
//   - [DvtVMUKernelCoreMemoryScanner.VmPageSize]
//   - [DvtVMUKernelCoreMemoryScanner.VmuTask]
//   - [DvtVMUKernelCoreMemoryScanner.VmuVMRegionForAddress]
//   - [DvtVMUKernelCoreMemoryScanner.VmuVMRegionForNode]
//   - [DvtVMUKernelCoreMemoryScanner.WithContentForNodeBlock]
//   - [DvtVMUKernelCoreMemoryScanner.ZoneCount]
//   - [DvtVMUKernelCoreMemoryScanner.ZoneNameForIndex]
//   - [DvtVMUKernelCoreMemoryScanner.ZoneNameForNode]
//   - [DvtVMUKernelCoreMemoryScanner.InitWithVMUTaskOptions]
//   - [DvtVMUKernelCoreMemoryScanner.DebugDescription]
//   - [DvtVMUKernelCoreMemoryScanner.Description]
//   - [DvtVMUKernelCoreMemoryScanner.Hash]
//   - [DvtVMUKernelCoreMemoryScanner.Superclass]
type DvtVMUKernelCoreMemoryScanner struct {
	objectivec.Object
}

// DvtVMUKernelCoreMemoryScannerFromID constructs a [DvtVMUKernelCoreMemoryScanner] from an objc.ID.
func DvtVMUKernelCoreMemoryScannerFromID(id objc.ID) DvtVMUKernelCoreMemoryScanner {
	return DvtVMUKernelCoreMemoryScanner{objectivec.Object{ID: id}}
}

// DVT_VMUKernelCoreMemoryScannerFromID is an alias for [DvtVMUKernelCoreMemoryScannerFromID] for cross-framework compatibility.
func DVT_VMUKernelCoreMemoryScannerFromID(id objc.ID) DvtVMUKernelCoreMemoryScanner {
	return DvtVMUKernelCoreMemoryScannerFromID(id)
}

// Ensure DvtVMUKernelCoreMemoryScanner implements IDvtVMUKernelCoreMemoryScanner.
var _ IDvtVMUKernelCoreMemoryScanner = DvtVMUKernelCoreMemoryScanner{}

// An interface definition for the [DvtVMUKernelCoreMemoryScanner] class.
//
// # Methods
//
//   - [IDvtVMUKernelCoreMemoryScanner._addSpecialNodesFromTask]
//   - [IDvtVMUKernelCoreMemoryScanner._addThreadNodesFromTask]
//   - [IDvtVMUKernelCoreMemoryScanner._buildRegionFirstBlockIndexOnPageArrays]
//   - [IDvtVMUKernelCoreMemoryScanner._cachedVariantForGenericInfoVariantKey]
//   - [IDvtVMUKernelCoreMemoryScanner._callRemoteMallocEnumeratorsBlock]
//   - [IDvtVMUKernelCoreMemoryScanner._destroyLinearClassInfos]
//   - [IDvtVMUKernelCoreMemoryScanner._enumerateZallocZonesBlocks]
//   - [IDvtVMUKernelCoreMemoryScanner._findMarkedAbandonedBlocks]
//   - [IDvtVMUKernelCoreMemoryScanner._identifyAllocations]
//   - [IDvtVMUKernelCoreMemoryScanner._identifyNonObjectsPointedToByTypedIvars]
//   - [IDvtVMUKernelCoreMemoryScanner._identifyNonObjectsUsingStackBacktrace]
//   - [IDvtVMUKernelCoreMemoryScanner._identifyObjectsUsingIsaPointers]
//   - [IDvtVMUKernelCoreMemoryScanner._indexForClassInfo]
//   - [IDvtVMUKernelCoreMemoryScanner._initializeRegionMallocBlockCounts]
//   - [IDvtVMUKernelCoreMemoryScanner._lengthOfMappedFileOfRegion]
//   - [IDvtVMUKernelCoreMemoryScanner._nodeForAddressCheckMaxInteriorOffset]
//   - [IDvtVMUKernelCoreMemoryScanner._readonlyRegionRanges]
//   - [IDvtVMUKernelCoreMemoryScanner._registerVariantForGenericInfoVariantKey]
//   - [IDvtVMUKernelCoreMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [IDvtVMUKernelCoreMemoryScanner._shortenScannableRangeOfMappedFile]
//   - [IDvtVMUKernelCoreMemoryScanner._sortAndClassifyBlocks]
//   - [IDvtVMUKernelCoreMemoryScanner._sortBlocks]
//   - [IDvtVMUKernelCoreMemoryScanner._typeNameForZoneName]
//   - [IDvtVMUKernelCoreMemoryScanner._updateLinearClassInfos]
//   - [IDvtVMUKernelCoreMemoryScanner._withMemoryReaderBlock]
//   - [IDvtVMUKernelCoreMemoryScanner._withOrderedNodeMapper]
//   - [IDvtVMUKernelCoreMemoryScanner.AbandonedMarkingEnabled]
//   - [IDvtVMUKernelCoreMemoryScanner.SetAbandonedMarkingEnabled]
//   - [IDvtVMUKernelCoreMemoryScanner.AddAllNodesFromTaskWithError]
//   - [IDvtVMUKernelCoreMemoryScanner.AddMallocNodes]
//   - [IDvtVMUKernelCoreMemoryScanner.AddMallocNodesFromTask]
//   - [IDvtVMUKernelCoreMemoryScanner.AddMallocNodesFromTaskWithError]
//   - [IDvtVMUKernelCoreMemoryScanner.AddRootNodesFromTask]
//   - [IDvtVMUKernelCoreMemoryScanner.AddRootNodesFromTaskWithError]
//   - [IDvtVMUKernelCoreMemoryScanner.AddressIsInDataSegment]
//   - [IDvtVMUKernelCoreMemoryScanner.ApplyTypeOverlayToMutableInfo]
//   - [IDvtVMUKernelCoreMemoryScanner.BinaryImagesDescription]
//   - [IDvtVMUKernelCoreMemoryScanner.Blocks]
//   - [IDvtVMUKernelCoreMemoryScanner.ClassInfoForObjectAtAddress]
//   - [IDvtVMUKernelCoreMemoryScanner.ClearCrashReporterInfoForMappedFileRegion]
//   - [IDvtVMUKernelCoreMemoryScanner.CopyUserMarked]
//   - [IDvtVMUKernelCoreMemoryScanner.DebugTimer]
//   - [IDvtVMUKernelCoreMemoryScanner.SetDebugTimer]
//   - [IDvtVMUKernelCoreMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [IDvtVMUKernelCoreMemoryScanner.EnumerateNodesWithBlock]
//   - [IDvtVMUKernelCoreMemoryScanner.EnumerateObjectsWithBlock]
//   - [IDvtVMUKernelCoreMemoryScanner.EnumerateReferencesWithBlock]
//   - [IDvtVMUKernelCoreMemoryScanner.EnumerateRegionsWithBlock]
//   - [IDvtVMUKernelCoreMemoryScanner.ExactScanningEnabled]
//   - [IDvtVMUKernelCoreMemoryScanner.SetExactScanningEnabled]
//   - [IDvtVMUKernelCoreMemoryScanner.ExecutablePath]
//   - [IDvtVMUKernelCoreMemoryScanner.GetCachedScanInfoForClassWithIsaClassInfoScanCaches]
//   - [IDvtVMUKernelCoreMemoryScanner.HasClassInfosDerivedFromStackBacktraces]
//   - [IDvtVMUKernelCoreMemoryScanner.HasLabelsForNodes]
//   - [IDvtVMUKernelCoreMemoryScanner.IdleExitStatus]
//   - [IDvtVMUKernelCoreMemoryScanner.Is64bit]
//   - [IDvtVMUKernelCoreMemoryScanner.IsTranslatedByRosetta]
//   - [IDvtVMUKernelCoreMemoryScanner.KernelPageSize]
//   - [IDvtVMUKernelCoreMemoryScanner.LabelForNode]
//   - [IDvtVMUKernelCoreMemoryScanner.Ledger]
//   - [IDvtVMUKernelCoreMemoryScanner.LedgerValueForKeyKeyExists]
//   - [IDvtVMUKernelCoreMemoryScanner.MallocNodeCount]
//   - [IDvtVMUKernelCoreMemoryScanner.MaxInteriorOffset]
//   - [IDvtVMUKernelCoreMemoryScanner.SetMaxInteriorOffset]
//   - [IDvtVMUKernelCoreMemoryScanner.MemoryCache]
//   - [IDvtVMUKernelCoreMemoryScanner.NodeCount]
//   - [IDvtVMUKernelCoreMemoryScanner.NodeForAddress]
//   - [IDvtVMUKernelCoreMemoryScanner.NodeNamespaceSize]
//   - [IDvtVMUKernelCoreMemoryScanner.ObjectContentLevel]
//   - [IDvtVMUKernelCoreMemoryScanner.SetObjectContentLevel]
//   - [IDvtVMUKernelCoreMemoryScanner.ObjectIdentifier]
//   - [IDvtVMUKernelCoreMemoryScanner.PhysicalFootprint]
//   - [IDvtVMUKernelCoreMemoryScanner.PhysicalFootprintPeak]
//   - [IDvtVMUKernelCoreMemoryScanner.Pid]
//   - [IDvtVMUKernelCoreMemoryScanner.PrintRuntimeMetadataInfo]
//   - [IDvtVMUKernelCoreMemoryScanner.ProcessDescriptionString]
//   - [IDvtVMUKernelCoreMemoryScanner.ProcessName]
//   - [IDvtVMUKernelCoreMemoryScanner.ProcessSnapshotGraph]
//   - [IDvtVMUKernelCoreMemoryScanner.ProcessSnapshotGraphWithOptions]
//   - [IDvtVMUKernelCoreMemoryScanner.RealizedClasses]
//   - [IDvtVMUKernelCoreMemoryScanner.RecordRuntimeMetadataChunkInfo]
//   - [IDvtVMUKernelCoreMemoryScanner.SetRecordRuntimeMetadataChunkInfo]
//   - [IDvtVMUKernelCoreMemoryScanner.RefineTypesWithOverlay]
//   - [IDvtVMUKernelCoreMemoryScanner.RegionCount]
//   - [IDvtVMUKernelCoreMemoryScanner.Regions]
//   - [IDvtVMUKernelCoreMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [IDvtVMUKernelCoreMemoryScanner.ScanOverlay]
//   - [IDvtVMUKernelCoreMemoryScanner.ScanningMask]
//   - [IDvtVMUKernelCoreMemoryScanner.SetScanningMask]
//   - [IDvtVMUKernelCoreMemoryScanner.SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress]
//   - [IDvtVMUKernelCoreMemoryScanner.SetNodeScanningLogger]
//   - [IDvtVMUKernelCoreMemoryScanner.SetReferenceScanningLogger]
//   - [IDvtVMUKernelCoreMemoryScanner.ShortLabelForNode]
//   - [IDvtVMUKernelCoreMemoryScanner.ShowRawClassNames]
//   - [IDvtVMUKernelCoreMemoryScanner.SetShowRawClassNames]
//   - [IDvtVMUKernelCoreMemoryScanner.SuspendTimeContinuous]
//   - [IDvtVMUKernelCoreMemoryScanner.ThreadCount]
//   - [IDvtVMUKernelCoreMemoryScanner.UnmapAllRegions]
//   - [IDvtVMUKernelCoreMemoryScanner.VmPageSize]
//   - [IDvtVMUKernelCoreMemoryScanner.VmuTask]
//   - [IDvtVMUKernelCoreMemoryScanner.VmuVMRegionForAddress]
//   - [IDvtVMUKernelCoreMemoryScanner.VmuVMRegionForNode]
//   - [IDvtVMUKernelCoreMemoryScanner.WithContentForNodeBlock]
//   - [IDvtVMUKernelCoreMemoryScanner.ZoneCount]
//   - [IDvtVMUKernelCoreMemoryScanner.ZoneNameForIndex]
//   - [IDvtVMUKernelCoreMemoryScanner.ZoneNameForNode]
//   - [IDvtVMUKernelCoreMemoryScanner.InitWithVMUTaskOptions]
//   - [IDvtVMUKernelCoreMemoryScanner.DebugDescription]
//   - [IDvtVMUKernelCoreMemoryScanner.Description]
//   - [IDvtVMUKernelCoreMemoryScanner.Hash]
//   - [IDvtVMUKernelCoreMemoryScanner.Superclass]
type IDvtVMUKernelCoreMemoryScanner interface {
	objectivec.IObject

	// Topic: Methods

	_addSpecialNodesFromTask()
	_addThreadNodesFromTask()
	_buildRegionFirstBlockIndexOnPageArrays()
	_cachedVariantForGenericInfoVariantKey(info objectivec.IObject, key uint64) objectivec.IObject
	_callRemoteMallocEnumeratorsBlock(enumerators uint32, block VoidHandler)
	_destroyLinearClassInfos()
	_enumerateZallocZonesBlocks(zones bool, blocks bool)
	_findMarkedAbandonedBlocks()
	_identifyAllocations()
	_identifyNonObjectsPointedToByTypedIvars(ivars uint32)
	_identifyNonObjectsUsingStackBacktrace()
	_identifyObjectsUsingIsaPointers()
	_indexForClassInfo(info objectivec.IObject) uint32
	_initializeRegionMallocBlockCounts()
	_lengthOfMappedFileOfRegion(region objectivec.IObject) uint64
	_nodeForAddressCheckMaxInteriorOffset(address uint64, offset bool) uint32
	_readonlyRegionRanges() objectivec.IObject
	_registerVariantForGenericInfoVariantKey(variant objectivec.IObject, info objectivec.IObject, key uint64)
	_removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder VoidHandler) uint32
	_shortenScannableRangeOfMappedFile(file uint32)
	_sortAndClassifyBlocks()
	_sortBlocks()
	_typeNameForZoneName(name objectivec.IObject) objectivec.IObject
	_updateLinearClassInfos()
	_withMemoryReaderBlock(block VoidHandler)
	_withOrderedNodeMapper(mapper VoidHandler)
	AbandonedMarkingEnabled() bool
	SetAbandonedMarkingEnabled(value bool)
	AddAllNodesFromTaskWithError() (bool, error)
	AddMallocNodes(nodes objectivec.IObject)
	AddMallocNodesFromTask()
	AddMallocNodesFromTaskWithError() (bool, error)
	AddRootNodesFromTask()
	AddRootNodesFromTaskWithError() (bool, error)
	AddressIsInDataSegment(segment uint64) bool
	ApplyTypeOverlayToMutableInfo(info objectivec.IObject)
	BinaryImagesDescription() string
	Blocks() *VMUBlockNode
	ClassInfoForObjectAtAddress(address uint64) objectivec.IObject
	ClearCrashReporterInfoForMappedFileRegion()
	CopyUserMarked() unsafe.Pointer
	DebugTimer() IDvtVMUDebugTimer
	SetDebugTimer(value IDvtVMUDebugTimer)
	EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block VoidHandler) uint32
	EnumerateNodesWithBlock(block VoidHandler) uint32
	EnumerateObjectsWithBlock(block VoidHandler) uint32
	EnumerateReferencesWithBlock(block VoidHandler) uint32
	EnumerateRegionsWithBlock(block VoidHandler) uint32
	ExactScanningEnabled() bool
	SetExactScanningEnabled(value bool)
	ExecutablePath() string
	GetCachedScanInfoForClassWithIsaClassInfoScanCaches(isa uint32, info objectivec.IObject, caches *VMUScanLocationCacheRef) *VMUScanLocationCache
	HasClassInfosDerivedFromStackBacktraces() bool
	HasLabelsForNodes() bool
	IdleExitStatus() uint32
	Is64bit() bool
	IsTranslatedByRosetta() bool
	KernelPageSize() uint32
	LabelForNode(node uint32) objectivec.IObject
	Ledger() foundation.INSDictionary
	LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64
	MallocNodeCount() uint32
	MaxInteriorOffset() uint64
	SetMaxInteriorOffset(value uint64)
	MemoryCache() IDvtVMUTaskMemoryCache
	NodeCount() uint32
	NodeForAddress(address uint64) uint32
	NodeNamespaceSize() uint32
	ObjectContentLevel() uint32
	SetObjectContentLevel(value uint32)
	ObjectIdentifier() IDvtVMUObjectIdentifier
	PhysicalFootprint() uint64
	PhysicalFootprintPeak() uint64
	Pid() int32
	PrintRuntimeMetadataInfo()
	ProcessDescriptionString() string
	ProcessName() string
	ProcessSnapshotGraph() objectivec.IObject
	ProcessSnapshotGraphWithOptions(options uint64) objectivec.IObject
	RealizedClasses() IDvtVMUClassInfoMap
	RecordRuntimeMetadataChunkInfo() bool
	SetRecordRuntimeMetadataChunkInfo(value bool)
	RefineTypesWithOverlay(overlay objectivec.IObject)
	RegionCount() uint32
	Regions() *VMURegionNode
	ScanNodesWithReferenceRecorder(recorder VoidHandler)
	ScanOverlay() IDvtVMUScanOverlay
	ScanningMask() uint32
	SetScanningMask(value uint32)
	SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress(address unsafe.Pointer, address2 unsafe.Pointer)
	SetNodeScanningLogger(logger VoidHandler)
	SetReferenceScanningLogger(logger VoidHandler)
	ShortLabelForNode(node uint32) objectivec.IObject
	ShowRawClassNames() bool
	SetShowRawClassNames(value bool)
	SuspendTimeContinuous() uint64
	ThreadCount() uint32
	UnmapAllRegions()
	VmPageSize() uint32
	VmuTask() objectivec.IObject
	VmuVMRegionForAddress(address uint64) objectivec.IObject
	VmuVMRegionForNode(node uint32) objectivec.IObject
	WithContentForNodeBlock(node uint32, block VoidHandler)
	ZoneCount() uint32
	ZoneNameForIndex(index uint32) objectivec.IObject
	ZoneNameForNode(node uint32) objectivec.IObject
	InitWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) DvtVMUKernelCoreMemoryScanner
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DvtVMUKernelCoreMemoryScanner) Init() DvtVMUKernelCoreMemoryScanner {
	rv := objc.SendIfResponds[DvtVMUKernelCoreMemoryScanner](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUKernelCoreMemoryScanner) Autorelease() DvtVMUKernelCoreMemoryScanner {
	rv := objc.SendIfResponds[DvtVMUKernelCoreMemoryScanner](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUKernelCoreMemoryScanner creates a new DvtVMUKernelCoreMemoryScanner instance.
func NewDvtVMUKernelCoreMemoryScanner() DvtVMUKernelCoreMemoryScanner {
	class := getDvtVMUKernelCoreMemoryScannerClass()
	rv := objc.SendIfResponds[DvtVMUKernelCoreMemoryScanner](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUKernelCoreMemoryScannerWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) DvtVMUKernelCoreMemoryScanner {
	instance := getDvtVMUKernelCoreMemoryScannerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMUTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUKernelCoreMemoryScanner{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:options:"), vMUTask, options)
	return DvtVMUKernelCoreMemoryScannerFromID(rv)
}

func (d DvtVMUKernelCoreMemoryScanner) _addSpecialNodesFromTask() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_addSpecialNodesFromTask"))
}

// AddSpecialNodesFromTask is an exported wrapper for the private method _addSpecialNodesFromTask.
func (d DvtVMUKernelCoreMemoryScanner) AddSpecialNodesFromTask() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_addSpecialNodesFromTask")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addSpecialNodesFromTask"}
		return err
	}
	d._addSpecialNodesFromTask()
	return nil
}

// CanAddSpecialNodesFromTask reports whether the receiver responds to the private selector _addSpecialNodesFromTask.
func (d DvtVMUKernelCoreMemoryScanner) CanAddSpecialNodesFromTask() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_addSpecialNodesFromTask"))
}
func (d DvtVMUKernelCoreMemoryScanner) _addThreadNodesFromTask() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_addThreadNodesFromTask"))
}

// AddThreadNodesFromTask is an exported wrapper for the private method _addThreadNodesFromTask.
func (d DvtVMUKernelCoreMemoryScanner) AddThreadNodesFromTask() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_addThreadNodesFromTask")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addThreadNodesFromTask"}
		return err
	}
	d._addThreadNodesFromTask()
	return nil
}

// CanAddThreadNodesFromTask reports whether the receiver responds to the private selector _addThreadNodesFromTask.
func (d DvtVMUKernelCoreMemoryScanner) CanAddThreadNodesFromTask() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_addThreadNodesFromTask"))
}
func (d DvtVMUKernelCoreMemoryScanner) _buildRegionFirstBlockIndexOnPageArrays() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_buildRegionFirstBlockIndexOnPageArrays"))
}

// BuildRegionFirstBlockIndexOnPageArrays is an exported wrapper for the private method _buildRegionFirstBlockIndexOnPageArrays.
func (d DvtVMUKernelCoreMemoryScanner) BuildRegionFirstBlockIndexOnPageArrays() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_buildRegionFirstBlockIndexOnPageArrays")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_buildRegionFirstBlockIndexOnPageArrays"}
		return err
	}
	d._buildRegionFirstBlockIndexOnPageArrays()
	return nil
}

// CanBuildRegionFirstBlockIndexOnPageArrays reports whether the receiver responds to the private selector _buildRegionFirstBlockIndexOnPageArrays.
func (d DvtVMUKernelCoreMemoryScanner) CanBuildRegionFirstBlockIndexOnPageArrays() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_buildRegionFirstBlockIndexOnPageArrays"))
}
func (d DvtVMUKernelCoreMemoryScanner) _cachedVariantForGenericInfoVariantKey(info objectivec.IObject, key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_cachedVariantForGenericInfo:variantKey:"), info, key)
	return objectivec.Object{ID: rv}
}

// CachedVariantForGenericInfoVariantKey is an exported wrapper for the private method _cachedVariantForGenericInfoVariantKey.
func (d DvtVMUKernelCoreMemoryScanner) CachedVariantForGenericInfoVariantKey(info objectivec.IObject, key uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_cachedVariantForGenericInfo:variantKey:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_cachedVariantForGenericInfo:variantKey:"}
		return nil, err
	}
	return d._cachedVariantForGenericInfoVariantKey(info, key), nil
}

// CanCachedVariantForGenericInfoVariantKey reports whether the receiver responds to the private selector _cachedVariantForGenericInfo:variantKey:.
func (d DvtVMUKernelCoreMemoryScanner) CanCachedVariantForGenericInfoVariantKey() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_cachedVariantForGenericInfo:variantKey:"))
}
func (d DvtVMUKernelCoreMemoryScanner) _callRemoteMallocEnumeratorsBlock(enumerators uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_callRemoteMallocEnumerators:block:"), enumerators, _block1)
}

// CallRemoteMallocEnumeratorsBlock is an exported wrapper for the private method _callRemoteMallocEnumeratorsBlock.
func (d DvtVMUKernelCoreMemoryScanner) CallRemoteMallocEnumeratorsBlock(enumerators uint32, block VoidHandler) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_callRemoteMallocEnumerators:block:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_callRemoteMallocEnumerators:block:"}
		return err
	}
	d._callRemoteMallocEnumeratorsBlock(enumerators, block)
	return nil
}

// CanCallRemoteMallocEnumeratorsBlock reports whether the receiver responds to the private selector _callRemoteMallocEnumerators:block:.
func (d DvtVMUKernelCoreMemoryScanner) CanCallRemoteMallocEnumeratorsBlock() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_callRemoteMallocEnumerators:block:"))
}
func (d DvtVMUKernelCoreMemoryScanner) _destroyLinearClassInfos() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_destroyLinearClassInfos"))
}

// DestroyLinearClassInfos is an exported wrapper for the private method _destroyLinearClassInfos.
func (d DvtVMUKernelCoreMemoryScanner) DestroyLinearClassInfos() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_destroyLinearClassInfos")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_destroyLinearClassInfos"}
		return err
	}
	d._destroyLinearClassInfos()
	return nil
}

// CanDestroyLinearClassInfos reports whether the receiver responds to the private selector _destroyLinearClassInfos.
func (d DvtVMUKernelCoreMemoryScanner) CanDestroyLinearClassInfos() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_destroyLinearClassInfos"))
}
func (d DvtVMUKernelCoreMemoryScanner) _enumerateZallocZonesBlocks(zones bool, blocks bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_enumerateZallocZones:blocks:"), zones, blocks)
}

// EnumerateZallocZonesBlocks is an exported wrapper for the private method _enumerateZallocZonesBlocks.
func (d DvtVMUKernelCoreMemoryScanner) EnumerateZallocZonesBlocks(zones bool, blocks bool) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_enumerateZallocZones:blocks:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_enumerateZallocZones:blocks:"}
		return err
	}
	d._enumerateZallocZonesBlocks(zones, blocks)
	return nil
}

// CanEnumerateZallocZonesBlocks reports whether the receiver responds to the private selector _enumerateZallocZones:blocks:.
func (d DvtVMUKernelCoreMemoryScanner) CanEnumerateZallocZonesBlocks() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_enumerateZallocZones:blocks:"))
}
func (d DvtVMUKernelCoreMemoryScanner) _findMarkedAbandonedBlocks() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_findMarkedAbandonedBlocks"))
}

// FindMarkedAbandonedBlocks is an exported wrapper for the private method _findMarkedAbandonedBlocks.
func (d DvtVMUKernelCoreMemoryScanner) FindMarkedAbandonedBlocks() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_findMarkedAbandonedBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_findMarkedAbandonedBlocks"}
		return err
	}
	d._findMarkedAbandonedBlocks()
	return nil
}

// CanFindMarkedAbandonedBlocks reports whether the receiver responds to the private selector _findMarkedAbandonedBlocks.
func (d DvtVMUKernelCoreMemoryScanner) CanFindMarkedAbandonedBlocks() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_findMarkedAbandonedBlocks"))
}
func (d DvtVMUKernelCoreMemoryScanner) _identifyAllocations() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_identifyAllocations"))
}

// IdentifyAllocations is an exported wrapper for the private method _identifyAllocations.
func (d DvtVMUKernelCoreMemoryScanner) IdentifyAllocations() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_identifyAllocations")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyAllocations"}
		return err
	}
	d._identifyAllocations()
	return nil
}

// CanIdentifyAllocations reports whether the receiver responds to the private selector _identifyAllocations.
func (d DvtVMUKernelCoreMemoryScanner) CanIdentifyAllocations() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_identifyAllocations"))
}
func (d DvtVMUKernelCoreMemoryScanner) _identifyNonObjectsPointedToByTypedIvars(ivars uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_identifyNonObjectsPointedToByTypedIvars:"), ivars)
}

// IdentifyNonObjectsPointedToByTypedIvars is an exported wrapper for the private method _identifyNonObjectsPointedToByTypedIvars.
func (d DvtVMUKernelCoreMemoryScanner) IdentifyNonObjectsPointedToByTypedIvars(ivars uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_identifyNonObjectsPointedToByTypedIvars:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyNonObjectsPointedToByTypedIvars:"}
		return err
	}
	d._identifyNonObjectsPointedToByTypedIvars(ivars)
	return nil
}

// CanIdentifyNonObjectsPointedToByTypedIvars reports whether the receiver responds to the private selector _identifyNonObjectsPointedToByTypedIvars:.
func (d DvtVMUKernelCoreMemoryScanner) CanIdentifyNonObjectsPointedToByTypedIvars() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_identifyNonObjectsPointedToByTypedIvars:"))
}
func (d DvtVMUKernelCoreMemoryScanner) _identifyNonObjectsUsingStackBacktrace() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_identifyNonObjectsUsingStackBacktrace"))
}

// IdentifyNonObjectsUsingStackBacktrace is an exported wrapper for the private method _identifyNonObjectsUsingStackBacktrace.
func (d DvtVMUKernelCoreMemoryScanner) IdentifyNonObjectsUsingStackBacktrace() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_identifyNonObjectsUsingStackBacktrace")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyNonObjectsUsingStackBacktrace"}
		return err
	}
	d._identifyNonObjectsUsingStackBacktrace()
	return nil
}

// CanIdentifyNonObjectsUsingStackBacktrace reports whether the receiver responds to the private selector _identifyNonObjectsUsingStackBacktrace.
func (d DvtVMUKernelCoreMemoryScanner) CanIdentifyNonObjectsUsingStackBacktrace() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_identifyNonObjectsUsingStackBacktrace"))
}
func (d DvtVMUKernelCoreMemoryScanner) _identifyObjectsUsingIsaPointers() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_identifyObjectsUsingIsaPointers"))
}

// IdentifyObjectsUsingIsaPointers is an exported wrapper for the private method _identifyObjectsUsingIsaPointers.
func (d DvtVMUKernelCoreMemoryScanner) IdentifyObjectsUsingIsaPointers() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_identifyObjectsUsingIsaPointers")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyObjectsUsingIsaPointers"}
		return err
	}
	d._identifyObjectsUsingIsaPointers()
	return nil
}

// CanIdentifyObjectsUsingIsaPointers reports whether the receiver responds to the private selector _identifyObjectsUsingIsaPointers.
func (d DvtVMUKernelCoreMemoryScanner) CanIdentifyObjectsUsingIsaPointers() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_identifyObjectsUsingIsaPointers"))
}
func (d DvtVMUKernelCoreMemoryScanner) _indexForClassInfo(info objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_indexForClassInfo:"), info)
	return rv
}

// IndexForClassInfo is an exported wrapper for the private method _indexForClassInfo.
func (d DvtVMUKernelCoreMemoryScanner) IndexForClassInfo(info objectivec.IObject) (uint32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_indexForClassInfo:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_indexForClassInfo:"}
		return 0, err
	}
	return d._indexForClassInfo(info), nil
}

// CanIndexForClassInfo reports whether the receiver responds to the private selector _indexForClassInfo:.
func (d DvtVMUKernelCoreMemoryScanner) CanIndexForClassInfo() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_indexForClassInfo:"))
}
func (d DvtVMUKernelCoreMemoryScanner) _initializeRegionMallocBlockCounts() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_initializeRegionMallocBlockCounts"))
}

// InitializeRegionMallocBlockCounts is an exported wrapper for the private method _initializeRegionMallocBlockCounts.
func (d DvtVMUKernelCoreMemoryScanner) InitializeRegionMallocBlockCounts() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_initializeRegionMallocBlockCounts")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initializeRegionMallocBlockCounts"}
		return err
	}
	d._initializeRegionMallocBlockCounts()
	return nil
}

// CanInitializeRegionMallocBlockCounts reports whether the receiver responds to the private selector _initializeRegionMallocBlockCounts.
func (d DvtVMUKernelCoreMemoryScanner) CanInitializeRegionMallocBlockCounts() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_initializeRegionMallocBlockCounts"))
}
func (d DvtVMUKernelCoreMemoryScanner) _lengthOfMappedFileOfRegion(region objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("_lengthOfMappedFileOfRegion:"), region)
	return rv
}

// LengthOfMappedFileOfRegion is an exported wrapper for the private method _lengthOfMappedFileOfRegion.
func (d DvtVMUKernelCoreMemoryScanner) LengthOfMappedFileOfRegion(region objectivec.IObject) (uint64, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_lengthOfMappedFileOfRegion:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_lengthOfMappedFileOfRegion:"}
		return 0, err
	}
	return d._lengthOfMappedFileOfRegion(region), nil
}

// CanLengthOfMappedFileOfRegion reports whether the receiver responds to the private selector _lengthOfMappedFileOfRegion:.
func (d DvtVMUKernelCoreMemoryScanner) CanLengthOfMappedFileOfRegion() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_lengthOfMappedFileOfRegion:"))
}
func (d DvtVMUKernelCoreMemoryScanner) _nodeForAddressCheckMaxInteriorOffset(address uint64, offset bool) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_nodeForAddress:checkMaxInteriorOffset:"), address, offset)
	return rv
}

// NodeForAddressCheckMaxInteriorOffset is an exported wrapper for the private method _nodeForAddressCheckMaxInteriorOffset.
func (d DvtVMUKernelCoreMemoryScanner) NodeForAddressCheckMaxInteriorOffset(address uint64, offset bool) (uint32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_nodeForAddress:checkMaxInteriorOffset:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_nodeForAddress:checkMaxInteriorOffset:"}
		return 0, err
	}
	return d._nodeForAddressCheckMaxInteriorOffset(address, offset), nil
}

// CanNodeForAddressCheckMaxInteriorOffset reports whether the receiver responds to the private selector _nodeForAddress:checkMaxInteriorOffset:.
func (d DvtVMUKernelCoreMemoryScanner) CanNodeForAddressCheckMaxInteriorOffset() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_nodeForAddress:checkMaxInteriorOffset:"))
}
func (d DvtVMUKernelCoreMemoryScanner) _readonlyRegionRanges() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_readonlyRegionRanges"))
	return objectivec.Object{ID: rv}
}

// ReadonlyRegionRanges is an exported wrapper for the private method _readonlyRegionRanges.
func (d DvtVMUKernelCoreMemoryScanner) ReadonlyRegionRanges() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_readonlyRegionRanges")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_readonlyRegionRanges"}
		return nil, err
	}
	return d._readonlyRegionRanges(), nil
}

// CanReadonlyRegionRanges reports whether the receiver responds to the private selector _readonlyRegionRanges.
func (d DvtVMUKernelCoreMemoryScanner) CanReadonlyRegionRanges() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_readonlyRegionRanges"))
}
func (d DvtVMUKernelCoreMemoryScanner) _registerVariantForGenericInfoVariantKey(variant objectivec.IObject, info objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_registerVariant:forGenericInfo:variantKey:"), variant, info, key)
}

// RegisterVariantForGenericInfoVariantKey is an exported wrapper for the private method _registerVariantForGenericInfoVariantKey.
func (d DvtVMUKernelCoreMemoryScanner) RegisterVariantForGenericInfoVariantKey(variant objectivec.IObject, info objectivec.IObject, key uint64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_registerVariant:forGenericInfo:variantKey:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_registerVariant:forGenericInfo:variantKey:"}
		return err
	}
	d._registerVariantForGenericInfoVariantKey(variant, info, key)
	return nil
}

// CanRegisterVariantForGenericInfoVariantKey reports whether the receiver responds to the private selector _registerVariant:forGenericInfo:variantKey:.
func (d DvtVMUKernelCoreMemoryScanner) CanRegisterVariantForGenericInfoVariantKey() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_registerVariant:forGenericInfo:variantKey:"))
}
func (d DvtVMUKernelCoreMemoryScanner) _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder VoidHandler) uint32 {
	_block2, _cleanup2 := NewVoidBlock(recorder)
	defer _cleanup2()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:"), nodes, count, _block2)
	return rv
}

// RemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder is an exported wrapper for the private method _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder.
func (d DvtVMUKernelCoreMemoryScanner) RemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder VoidHandler) (uint32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:"}
		return 0, err
	}
	return d._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes, count, recorder), nil
}

// CanRemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder reports whether the receiver responds to the private selector _removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:.
func (d DvtVMUKernelCoreMemoryScanner) CanRemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:"))
}
func (d DvtVMUKernelCoreMemoryScanner) _shortenScannableRangeOfMappedFile(file uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_shortenScannableRangeOfMappedFile:"), file)
}

// ShortenScannableRangeOfMappedFile is an exported wrapper for the private method _shortenScannableRangeOfMappedFile.
func (d DvtVMUKernelCoreMemoryScanner) ShortenScannableRangeOfMappedFile(file uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_shortenScannableRangeOfMappedFile:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_shortenScannableRangeOfMappedFile:"}
		return err
	}
	d._shortenScannableRangeOfMappedFile(file)
	return nil
}

// CanShortenScannableRangeOfMappedFile reports whether the receiver responds to the private selector _shortenScannableRangeOfMappedFile:.
func (d DvtVMUKernelCoreMemoryScanner) CanShortenScannableRangeOfMappedFile() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_shortenScannableRangeOfMappedFile:"))
}
func (d DvtVMUKernelCoreMemoryScanner) _sortAndClassifyBlocks() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_sortAndClassifyBlocks"))
}

// SortAndClassifyBlocks is an exported wrapper for the private method _sortAndClassifyBlocks.
func (d DvtVMUKernelCoreMemoryScanner) SortAndClassifyBlocks() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_sortAndClassifyBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sortAndClassifyBlocks"}
		return err
	}
	d._sortAndClassifyBlocks()
	return nil
}

// CanSortAndClassifyBlocks reports whether the receiver responds to the private selector _sortAndClassifyBlocks.
func (d DvtVMUKernelCoreMemoryScanner) CanSortAndClassifyBlocks() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_sortAndClassifyBlocks"))
}
func (d DvtVMUKernelCoreMemoryScanner) _sortBlocks() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_sortBlocks"))
}

// SortBlocks is an exported wrapper for the private method _sortBlocks.
func (d DvtVMUKernelCoreMemoryScanner) SortBlocks() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_sortBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sortBlocks"}
		return err
	}
	d._sortBlocks()
	return nil
}

// CanSortBlocks reports whether the receiver responds to the private selector _sortBlocks.
func (d DvtVMUKernelCoreMemoryScanner) CanSortBlocks() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_sortBlocks"))
}
func (d DvtVMUKernelCoreMemoryScanner) _typeNameForZoneName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_typeNameForZoneName:"), name)
	return objectivec.Object{ID: rv}
}

// TypeNameForZoneName is an exported wrapper for the private method _typeNameForZoneName.
func (d DvtVMUKernelCoreMemoryScanner) TypeNameForZoneName(name objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_typeNameForZoneName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_typeNameForZoneName:"}
		return nil, err
	}
	return d._typeNameForZoneName(name), nil
}

// CanTypeNameForZoneName reports whether the receiver responds to the private selector _typeNameForZoneName:.
func (d DvtVMUKernelCoreMemoryScanner) CanTypeNameForZoneName() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_typeNameForZoneName:"))
}
func (d DvtVMUKernelCoreMemoryScanner) _updateLinearClassInfos() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_updateLinearClassInfos"))
}

// UpdateLinearClassInfos is an exported wrapper for the private method _updateLinearClassInfos.
func (d DvtVMUKernelCoreMemoryScanner) UpdateLinearClassInfos() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_updateLinearClassInfos")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateLinearClassInfos"}
		return err
	}
	d._updateLinearClassInfos()
	return nil
}

// CanUpdateLinearClassInfos reports whether the receiver responds to the private selector _updateLinearClassInfos.
func (d DvtVMUKernelCoreMemoryScanner) CanUpdateLinearClassInfos() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_updateLinearClassInfos"))
}
func (d DvtVMUKernelCoreMemoryScanner) _withMemoryReaderBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_withMemoryReaderBlock:"), _block0)
}

// WithMemoryReaderBlock is an exported wrapper for the private method _withMemoryReaderBlock.
func (d DvtVMUKernelCoreMemoryScanner) WithMemoryReaderBlock(block VoidHandler) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_withMemoryReaderBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_withMemoryReaderBlock:"}
		return err
	}
	d._withMemoryReaderBlock(block)
	return nil
}

// CanWithMemoryReaderBlock reports whether the receiver responds to the private selector _withMemoryReaderBlock:.
func (d DvtVMUKernelCoreMemoryScanner) CanWithMemoryReaderBlock() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_withMemoryReaderBlock:"))
}
func (d DvtVMUKernelCoreMemoryScanner) _withOrderedNodeMapper(mapper VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(mapper)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_withOrderedNodeMapper:"), _block0)
}

// WithOrderedNodeMapper is an exported wrapper for the private method _withOrderedNodeMapper.
func (d DvtVMUKernelCoreMemoryScanner) WithOrderedNodeMapper(mapper VoidHandler) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_withOrderedNodeMapper:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_withOrderedNodeMapper:"}
		return err
	}
	d._withOrderedNodeMapper(mapper)
	return nil
}

// CanWithOrderedNodeMapper reports whether the receiver responds to the private selector _withOrderedNodeMapper:.
func (d DvtVMUKernelCoreMemoryScanner) CanWithOrderedNodeMapper() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_withOrderedNodeMapper:"))
}
func (d DvtVMUKernelCoreMemoryScanner) AddAllNodesFromTaskWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("addAllNodesFromTaskWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addAllNodesFromTaskWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUKernelCoreMemoryScanner) AddMallocNodes(nodes objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addMallocNodes:"), nodes)
}
func (d DvtVMUKernelCoreMemoryScanner) AddMallocNodesFromTask() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addMallocNodesFromTask"))
}
func (d DvtVMUKernelCoreMemoryScanner) AddMallocNodesFromTaskWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("addMallocNodesFromTaskWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addMallocNodesFromTaskWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUKernelCoreMemoryScanner) AddRootNodesFromTask() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addRootNodesFromTask"))
}
func (d DvtVMUKernelCoreMemoryScanner) AddRootNodesFromTaskWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("addRootNodesFromTaskWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addRootNodesFromTaskWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUKernelCoreMemoryScanner) AddressIsInDataSegment(segment uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("addressIsInDataSegment:"), segment)
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) ApplyTypeOverlayToMutableInfo(info objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("applyTypeOverlayToMutableInfo:"), info)
}
func (d DvtVMUKernelCoreMemoryScanner) ClassInfoForObjectAtAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForObjectAtAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) ClearCrashReporterInfoForMappedFileRegion() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("clearCrashReporterInfoForMappedFileRegion"))
}
func (d DvtVMUKernelCoreMemoryScanner) CopyUserMarked() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("copyUserMarked"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block VoidHandler) uint32 {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateMarkedObjects:withBlock:"), objects, _block1)
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) EnumerateNodesWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateNodesWithBlock:"), _block0)
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) EnumerateObjectsWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateObjectsWithBlock:"), _block0)
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) EnumerateReferencesWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateReferencesWithBlock:"), _block0)
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) EnumerateRegionsWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateRegionsWithBlock:"), _block0)
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) GetCachedScanInfoForClassWithIsaClassInfoScanCaches(isa uint32, info objectivec.IObject, caches *VMUScanLocationCacheRef) *VMUScanLocationCache {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("getCachedScanInfoForClassWithIsa:classInfo:scanCaches:"), isa, info, unsafe.Pointer(caches))
	return (*VMUScanLocationCache)(rv)
}
func (d DvtVMUKernelCoreMemoryScanner) HasLabelsForNodes() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasLabelsForNodes"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) LabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("ledgerValueForKey:keyExists:"), key, exists)
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) NodeForAddress(address uint64) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeForAddress:"), address)
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) PrintRuntimeMetadataInfo() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("printRuntimeMetadataInfo"))
}
func (d DvtVMUKernelCoreMemoryScanner) ProcessSnapshotGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processSnapshotGraph"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) ProcessSnapshotGraphWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processSnapshotGraphWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) RefineTypesWithOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("refineTypesWithOverlay:"), overlay)
}
func (d DvtVMUKernelCoreMemoryScanner) ScanNodesWithReferenceRecorder(recorder VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(recorder)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("scanNodesWithReferenceRecorder:"), _block0)
}
func (d DvtVMUKernelCoreMemoryScanner) SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress(address unsafe.Pointer, address2 unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setClassStructureFieldScanValueAtSourceAddress:toCorrectedAddress:"), address, address2)
}
func (d DvtVMUKernelCoreMemoryScanner) SetNodeScanningLogger(logger VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(logger)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setNodeScanningLogger:"), _block0)
}
func (d DvtVMUKernelCoreMemoryScanner) SetReferenceScanningLogger(logger VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(logger)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setReferenceScanningLogger:"), _block0)
}
func (d DvtVMUKernelCoreMemoryScanner) ShortLabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("shortLabelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) UnmapAllRegions() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unmapAllRegions"))
}
func (d DvtVMUKernelCoreMemoryScanner) VmuTask() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuTask"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) VmuVMRegionForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuVMRegionForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) WithContentForNodeBlock(node uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("withContentForNode:block:"), node, _block1)
}
func (d DvtVMUKernelCoreMemoryScanner) ZoneNameForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("zoneNameForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) ZoneNameForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("zoneNameForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) InitWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) DvtVMUKernelCoreMemoryScanner {
	rv := objc.SendIfResponds[DvtVMUKernelCoreMemoryScanner](d.ID, objc.Sel("initWithVMUTask:options:"), vMUTask, options)
	return rv
}

func (d DvtVMUKernelCoreMemoryScanner) AbandonedMarkingEnabled() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("abandonedMarkingEnabled"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) SetAbandonedMarkingEnabled(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAbandonedMarkingEnabled:"), value)
}
func (d DvtVMUKernelCoreMemoryScanner) BinaryImagesDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryImagesDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUKernelCoreMemoryScanner) Blocks() *VMUBlockNode {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("blocks"))
	return (*VMUBlockNode)(rv)
}
func (d DvtVMUKernelCoreMemoryScanner) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUKernelCoreMemoryScanner) DebugTimer() IDvtVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugTimer"))
	return DvtVMUDebugTimerFromID(objc.ID(rv))
}
func (d DvtVMUKernelCoreMemoryScanner) SetDebugTimer(value IDvtVMUDebugTimer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDebugTimer:"), value)
}
func (d DvtVMUKernelCoreMemoryScanner) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUKernelCoreMemoryScanner) ExactScanningEnabled() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("exactScanningEnabled"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) SetExactScanningEnabled(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setExactScanningEnabled:"), value)
}
func (d DvtVMUKernelCoreMemoryScanner) ExecutablePath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("executablePath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUKernelCoreMemoryScanner) HasClassInfosDerivedFromStackBacktraces() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasClassInfosDerivedFromStackBacktraces"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) IdleExitStatus() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("idleExitStatus"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) Is64bit() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("is64bit"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) IsTranslatedByRosetta() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isTranslatedByRosetta"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) KernelPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("kernelPageSize"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) Ledger() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ledger"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DvtVMUKernelCoreMemoryScanner) MallocNodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("mallocNodeCount"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) MaxInteriorOffset() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("maxInteriorOffset"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) SetMaxInteriorOffset(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMaxInteriorOffset:"), value)
}
func (d DvtVMUKernelCoreMemoryScanner) MemoryCache() IDvtVMUTaskMemoryCache {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("memoryCache"))
	return DvtVMUTaskMemoryCacheFromID(objc.ID(rv))
}
func (d DvtVMUKernelCoreMemoryScanner) NodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeCount"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) NodeNamespaceSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeNamespaceSize"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (d DvtVMUKernelCoreMemoryScanner) ObjectIdentifier() IDvtVMUObjectIdentifier {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("objectIdentifier"))
	return DvtVMUObjectIdentifierFromID(objc.ID(rv))
}
func (d DvtVMUKernelCoreMemoryScanner) PhysicalFootprint() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("physicalFootprint"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) PhysicalFootprintPeak() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("physicalFootprintPeak"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) Pid() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("pid"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) ProcessDescriptionString() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processDescriptionString"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUKernelCoreMemoryScanner) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUKernelCoreMemoryScanner) RealizedClasses() IDvtVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("realizedClasses"))
	return DvtVMUClassInfoMapFromID(objc.ID(rv))
}
func (d DvtVMUKernelCoreMemoryScanner) RecordRuntimeMetadataChunkInfo() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("recordRuntimeMetadataChunkInfo"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) SetRecordRuntimeMetadataChunkInfo(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRecordRuntimeMetadataChunkInfo:"), value)
}
func (d DvtVMUKernelCoreMemoryScanner) RegionCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("regionCount"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) Regions() *VMURegionNode {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("regions"))
	return (*VMURegionNode)(rv)
}
func (d DvtVMUKernelCoreMemoryScanner) ScanOverlay() IDvtVMUScanOverlay {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("scanOverlay"))
	return DvtVMUScanOverlayFromID(objc.ID(rv))
}
func (d DvtVMUKernelCoreMemoryScanner) ScanningMask() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("scanningMask"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) SetScanningMask(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setScanningMask:"), value)
}
func (d DvtVMUKernelCoreMemoryScanner) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (d DvtVMUKernelCoreMemoryScanner) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) SuspendTimeContinuous() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("suspendTimeContinuous"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) ThreadCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("threadCount"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) VmPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("vmPageSize"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) ZoneCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("zoneCount"))
	return rv
}

// _callRemoteMallocEnumeratorsBlockSync is a synchronous wrapper around [DvtVMUKernelCoreMemoryScanner._callRemoteMallocEnumeratorsBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUKernelCoreMemoryScanner) _callRemoteMallocEnumeratorsBlockSync(ctx context.Context, enumerators uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d._callRemoteMallocEnumeratorsBlock(enumerators, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorderSync is a synchronous wrapper around [DvtVMUKernelCoreMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUKernelCoreMemoryScanner) _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorderSync(ctx context.Context, nodes *uint32, count uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes, count, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _withMemoryReaderBlockSync is a synchronous wrapper around [DvtVMUKernelCoreMemoryScanner._withMemoryReaderBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUKernelCoreMemoryScanner) _withMemoryReaderBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d._withMemoryReaderBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _withOrderedNodeMapperSync is a synchronous wrapper around [DvtVMUKernelCoreMemoryScanner._withOrderedNodeMapper].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUKernelCoreMemoryScanner) _withOrderedNodeMapperSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d._withOrderedNodeMapper(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateMarkedObjectsWithBlockSync is a synchronous wrapper around [DvtVMUKernelCoreMemoryScanner.EnumerateMarkedObjectsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUKernelCoreMemoryScanner) EnumerateMarkedObjectsWithBlockSync(ctx context.Context, objects unsafe.Pointer) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateMarkedObjectsWithBlock(objects, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateNodesWithBlockSync is a synchronous wrapper around [DvtVMUKernelCoreMemoryScanner.EnumerateNodesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUKernelCoreMemoryScanner) EnumerateNodesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateNodesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateObjectsWithBlockSync is a synchronous wrapper around [DvtVMUKernelCoreMemoryScanner.EnumerateObjectsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUKernelCoreMemoryScanner) EnumerateObjectsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateObjectsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateReferencesWithBlockSync is a synchronous wrapper around [DvtVMUKernelCoreMemoryScanner.EnumerateReferencesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUKernelCoreMemoryScanner) EnumerateReferencesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateReferencesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateRegionsWithBlockSync is a synchronous wrapper around [DvtVMUKernelCoreMemoryScanner.EnumerateRegionsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUKernelCoreMemoryScanner) EnumerateRegionsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateRegionsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// ScanNodesWithReferenceRecorderSync is a synchronous wrapper around [DvtVMUKernelCoreMemoryScanner.ScanNodesWithReferenceRecorder].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUKernelCoreMemoryScanner) ScanNodesWithReferenceRecorderSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.ScanNodesWithReferenceRecorder(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetNodeScanningLoggerSync is a synchronous wrapper around [DvtVMUKernelCoreMemoryScanner.SetNodeScanningLogger].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUKernelCoreMemoryScanner) SetNodeScanningLoggerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetNodeScanningLogger(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetReferenceScanningLoggerSync is a synchronous wrapper around [DvtVMUKernelCoreMemoryScanner.SetReferenceScanningLogger].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUKernelCoreMemoryScanner) SetReferenceScanningLoggerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetReferenceScanningLogger(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// WithContentForNodeBlockSync is a synchronous wrapper around [DvtVMUKernelCoreMemoryScanner.WithContentForNodeBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUKernelCoreMemoryScanner) WithContentForNodeBlockSync(ctx context.Context, node uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.WithContentForNodeBlock(node, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
