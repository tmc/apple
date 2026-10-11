// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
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
//   - [DvtVMUKernelCoreMemoryScanner.VmuTask]
//   - [DvtVMUKernelCoreMemoryScanner.UnmapAllRegions]
//   - [DvtVMUKernelCoreMemoryScanner.Dealloc]
//   - [DvtVMUKernelCoreMemoryScanner._withMemoryReaderBlock]
//   - [DvtVMUKernelCoreMemoryScanner._callRemoteMallocEnumeratorsBlock]
//   - [DvtVMUKernelCoreMemoryScanner._destroyLinearClassInfos]
//   - [DvtVMUKernelCoreMemoryScanner._indexForClassInfo]
//   - [DvtVMUKernelCoreMemoryScanner._cachedVariantForGenericInfoVariantKey]
//   - [DvtVMUKernelCoreMemoryScanner._registerVariantForGenericInfoVariantKey]
//   - [DvtVMUKernelCoreMemoryScanner._updateLinearClassInfos]
//   - [DvtVMUKernelCoreMemoryScanner._addThreadNodesFromTask]
//   - [DvtVMUKernelCoreMemoryScanner._addSpecialNodesFromTask]
//   - [DvtVMUKernelCoreMemoryScanner._lengthOfMappedFileOfRegion]
//   - [DvtVMUKernelCoreMemoryScanner._shortenScannableRangeOfMappedFile]
//   - [DvtVMUKernelCoreMemoryScanner.AddRootNodesFromTaskWithError]
//   - [DvtVMUKernelCoreMemoryScanner.AddRootNodesFromTask]
//   - [DvtVMUKernelCoreMemoryScanner._readonlyRegionRanges]
//   - [DvtVMUKernelCoreMemoryScanner._sortBlocks]
//   - [DvtVMUKernelCoreMemoryScanner._enumerateZallocZonesBlocks]
//   - [DvtVMUKernelCoreMemoryScanner.AddMallocNodesFromTaskWithError]
//   - [DvtVMUKernelCoreMemoryScanner.AddMallocNodesFromTask]
//   - [DvtVMUKernelCoreMemoryScanner.AddMallocNodes]
//   - [DvtVMUKernelCoreMemoryScanner.AddAllNodesFromTaskWithError]
//   - [DvtVMUKernelCoreMemoryScanner._initializeRegionMallocBlockCounts]
//   - [DvtVMUKernelCoreMemoryScanner._sortAndClassifyBlocks]
//   - [DvtVMUKernelCoreMemoryScanner._identifyAllocations]
//   - [DvtVMUKernelCoreMemoryScanner.SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress]
//   - [DvtVMUKernelCoreMemoryScanner.PrintRuntimeMetadataInfo]
//   - [DvtVMUKernelCoreMemoryScanner._identifyObjectsUsingIsaPointers]
//   - [DvtVMUKernelCoreMemoryScanner._identifyNonObjectsPointedToByTypedIvars]
//   - [DvtVMUKernelCoreMemoryScanner._typeNameForZoneName]
//   - [DvtVMUKernelCoreMemoryScanner._identifyNonObjectsUsingStackBacktrace]
//   - [DvtVMUKernelCoreMemoryScanner._findMarkedAbandonedBlocks]
//   - [DvtVMUKernelCoreMemoryScanner.RefineTypesWithOverlay]
//   - [DvtVMUKernelCoreMemoryScanner.ApplyTypeOverlayToMutableInfo]
//   - [DvtVMUKernelCoreMemoryScanner._buildRegionFirstBlockIndexOnPageArrays]
//   - [DvtVMUKernelCoreMemoryScanner.GetCachedScanInfoForClassWithIsaClassInfoScanCaches]
//   - [DvtVMUKernelCoreMemoryScanner._withOrderedNodeMapper]
//   - [DvtVMUKernelCoreMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [DvtVMUKernelCoreMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [DvtVMUKernelCoreMemoryScanner.ProcessSnapshotGraphWithOptions]
//   - [DvtVMUKernelCoreMemoryScanner.ProcessSnapshotGraph]
//   - [DvtVMUKernelCoreMemoryScanner.NodeDetails]
//   - [DvtVMUKernelCoreMemoryScanner.VmuVMRegionForAddress]
//   - [DvtVMUKernelCoreMemoryScanner.VmuVMRegionForNode]
//   - [DvtVMUKernelCoreMemoryScanner.ZoneNameForNode]
//   - [DvtVMUKernelCoreMemoryScanner.ZoneNameForIndex]
//   - [DvtVMUKernelCoreMemoryScanner.HasLabelsForNodes]
//   - [DvtVMUKernelCoreMemoryScanner.LabelForNode]
//   - [DvtVMUKernelCoreMemoryScanner.ShortLabelForNode]
//   - [DvtVMUKernelCoreMemoryScanner.WithContentForNodeBlock]
//   - [DvtVMUKernelCoreMemoryScanner.ClassInfoForObjectAtAddress]
//   - [DvtVMUKernelCoreMemoryScanner.AddressIsInDataSegment]
//   - [DvtVMUKernelCoreMemoryScanner.ClearCrashReporterInfoForMappedFileRegion]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateNodesWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateObjectsWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateRegionsWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.EnumerateReferencesWithBlock]
//   - [DvtVMUKernelCoreMemoryScanner.NodeForAddress]
//   - [DvtVMUKernelCoreMemoryScanner._nodeForAddressCheckMaxInteriorOffset]
//   - [DvtVMUKernelCoreMemoryScanner.CopyUserMarked]
//   - [DvtVMUKernelCoreMemoryScanner.LedgerValueForKeyKeyExists]
//   - [DvtVMUKernelCoreMemoryScanner.SetNodeScanningLogger]
//   - [DvtVMUKernelCoreMemoryScanner.SetReferenceScanningLogger]
//   - [DvtVMUKernelCoreMemoryScanner.InitWithVMUTaskOptions]
//   - [DvtVMUKernelCoreMemoryScanner.SuspendTimeContinuous]
//   - [DvtVMUKernelCoreMemoryScanner.MemoryCache]
//   - [DvtVMUKernelCoreMemoryScanner.ObjectIdentifier]
//   - [DvtVMUKernelCoreMemoryScanner.ScanOverlay]
//   - [DvtVMUKernelCoreMemoryScanner.Regions]
//   - [DvtVMUKernelCoreMemoryScanner.Blocks]
//   - [DvtVMUKernelCoreMemoryScanner.AbandonedMarkingEnabled]
//   - [DvtVMUKernelCoreMemoryScanner.SetAbandonedMarkingEnabled]
//   - [DvtVMUKernelCoreMemoryScanner.RecordRuntimeMetadataChunkInfo]
//   - [DvtVMUKernelCoreMemoryScanner.SetRecordRuntimeMetadataChunkInfo]
//   - [DvtVMUKernelCoreMemoryScanner.ExactScanningEnabled]
//   - [DvtVMUKernelCoreMemoryScanner.SetExactScanningEnabled]
//   - [DvtVMUKernelCoreMemoryScanner.MaxInteriorOffset]
//   - [DvtVMUKernelCoreMemoryScanner.SetMaxInteriorOffset]
//   - [DvtVMUKernelCoreMemoryScanner.ScanningMask]
//   - [DvtVMUKernelCoreMemoryScanner.SetScanningMask]
//   - [DvtVMUKernelCoreMemoryScanner.DebugTimer]
//   - [DvtVMUKernelCoreMemoryScanner.SetDebugTimer]
//   - [DvtVMUKernelCoreMemoryScanner.ShowRawClassNames]
//   - [DvtVMUKernelCoreMemoryScanner.SetShowRawClassNames]
//   - [DvtVMUKernelCoreMemoryScanner.ObjectContentLevel]
//   - [DvtVMUKernelCoreMemoryScanner.SetObjectContentLevel]
//   - [DvtVMUKernelCoreMemoryScanner.NodeCount]
//   - [DvtVMUKernelCoreMemoryScanner.ZoneCount]
//   - [DvtVMUKernelCoreMemoryScanner.MallocNodeCount]
//   - [DvtVMUKernelCoreMemoryScanner.RealizedClasses]
//   - [DvtVMUKernelCoreMemoryScanner.Pid]
//   - [DvtVMUKernelCoreMemoryScanner.Is64bit]
//   - [DvtVMUKernelCoreMemoryScanner.IsTranslatedByRosetta]
//   - [DvtVMUKernelCoreMemoryScanner.VmPageSize]
//   - [DvtVMUKernelCoreMemoryScanner.KernelPageSize]
//   - [DvtVMUKernelCoreMemoryScanner.HasClassInfosDerivedFromStackBacktraces]
//   - [DvtVMUKernelCoreMemoryScanner.RegionCount]
//   - [DvtVMUKernelCoreMemoryScanner.NodeNamespaceSize]
//   - [DvtVMUKernelCoreMemoryScanner.ProcessName]
//   - [DvtVMUKernelCoreMemoryScanner.ProcessDescriptionString]
//   - [DvtVMUKernelCoreMemoryScanner.ExecutablePath]
//   - [DvtVMUKernelCoreMemoryScanner.BinaryImagesDescription]
//   - [DvtVMUKernelCoreMemoryScanner.PhysicalFootprint]
//   - [DvtVMUKernelCoreMemoryScanner.PhysicalFootprintPeak]
//   - [DvtVMUKernelCoreMemoryScanner.Ledger]
//   - [DvtVMUKernelCoreMemoryScanner.IdleExitStatus]
//   - [DvtVMUKernelCoreMemoryScanner.Hash]
//   - [DvtVMUKernelCoreMemoryScanner.Superclass]
//   - [DvtVMUKernelCoreMemoryScanner.Description]
//   - [DvtVMUKernelCoreMemoryScanner.DebugDescription]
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
//   - [IDvtVMUKernelCoreMemoryScanner.VmuTask]
//   - [IDvtVMUKernelCoreMemoryScanner.UnmapAllRegions]
//   - [IDvtVMUKernelCoreMemoryScanner.Dealloc]
//   - [IDvtVMUKernelCoreMemoryScanner._withMemoryReaderBlock]
//   - [IDvtVMUKernelCoreMemoryScanner._callRemoteMallocEnumeratorsBlock]
//   - [IDvtVMUKernelCoreMemoryScanner._destroyLinearClassInfos]
//   - [IDvtVMUKernelCoreMemoryScanner._indexForClassInfo]
//   - [IDvtVMUKernelCoreMemoryScanner._cachedVariantForGenericInfoVariantKey]
//   - [IDvtVMUKernelCoreMemoryScanner._registerVariantForGenericInfoVariantKey]
//   - [IDvtVMUKernelCoreMemoryScanner._updateLinearClassInfos]
//   - [IDvtVMUKernelCoreMemoryScanner._addThreadNodesFromTask]
//   - [IDvtVMUKernelCoreMemoryScanner._addSpecialNodesFromTask]
//   - [IDvtVMUKernelCoreMemoryScanner._lengthOfMappedFileOfRegion]
//   - [IDvtVMUKernelCoreMemoryScanner._shortenScannableRangeOfMappedFile]
//   - [IDvtVMUKernelCoreMemoryScanner.AddRootNodesFromTaskWithError]
//   - [IDvtVMUKernelCoreMemoryScanner.AddRootNodesFromTask]
//   - [IDvtVMUKernelCoreMemoryScanner._readonlyRegionRanges]
//   - [IDvtVMUKernelCoreMemoryScanner._sortBlocks]
//   - [IDvtVMUKernelCoreMemoryScanner._enumerateZallocZonesBlocks]
//   - [IDvtVMUKernelCoreMemoryScanner.AddMallocNodesFromTaskWithError]
//   - [IDvtVMUKernelCoreMemoryScanner.AddMallocNodesFromTask]
//   - [IDvtVMUKernelCoreMemoryScanner.AddMallocNodes]
//   - [IDvtVMUKernelCoreMemoryScanner.AddAllNodesFromTaskWithError]
//   - [IDvtVMUKernelCoreMemoryScanner._initializeRegionMallocBlockCounts]
//   - [IDvtVMUKernelCoreMemoryScanner._sortAndClassifyBlocks]
//   - [IDvtVMUKernelCoreMemoryScanner._identifyAllocations]
//   - [IDvtVMUKernelCoreMemoryScanner.SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress]
//   - [IDvtVMUKernelCoreMemoryScanner.PrintRuntimeMetadataInfo]
//   - [IDvtVMUKernelCoreMemoryScanner._identifyObjectsUsingIsaPointers]
//   - [IDvtVMUKernelCoreMemoryScanner._identifyNonObjectsPointedToByTypedIvars]
//   - [IDvtVMUKernelCoreMemoryScanner._typeNameForZoneName]
//   - [IDvtVMUKernelCoreMemoryScanner._identifyNonObjectsUsingStackBacktrace]
//   - [IDvtVMUKernelCoreMemoryScanner._findMarkedAbandonedBlocks]
//   - [IDvtVMUKernelCoreMemoryScanner.RefineTypesWithOverlay]
//   - [IDvtVMUKernelCoreMemoryScanner.ApplyTypeOverlayToMutableInfo]
//   - [IDvtVMUKernelCoreMemoryScanner._buildRegionFirstBlockIndexOnPageArrays]
//   - [IDvtVMUKernelCoreMemoryScanner.GetCachedScanInfoForClassWithIsaClassInfoScanCaches]
//   - [IDvtVMUKernelCoreMemoryScanner._withOrderedNodeMapper]
//   - [IDvtVMUKernelCoreMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [IDvtVMUKernelCoreMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [IDvtVMUKernelCoreMemoryScanner.ProcessSnapshotGraphWithOptions]
//   - [IDvtVMUKernelCoreMemoryScanner.ProcessSnapshotGraph]
//   - [IDvtVMUKernelCoreMemoryScanner.NodeDetails]
//   - [IDvtVMUKernelCoreMemoryScanner.VmuVMRegionForAddress]
//   - [IDvtVMUKernelCoreMemoryScanner.VmuVMRegionForNode]
//   - [IDvtVMUKernelCoreMemoryScanner.ZoneNameForNode]
//   - [IDvtVMUKernelCoreMemoryScanner.ZoneNameForIndex]
//   - [IDvtVMUKernelCoreMemoryScanner.HasLabelsForNodes]
//   - [IDvtVMUKernelCoreMemoryScanner.LabelForNode]
//   - [IDvtVMUKernelCoreMemoryScanner.ShortLabelForNode]
//   - [IDvtVMUKernelCoreMemoryScanner.WithContentForNodeBlock]
//   - [IDvtVMUKernelCoreMemoryScanner.ClassInfoForObjectAtAddress]
//   - [IDvtVMUKernelCoreMemoryScanner.AddressIsInDataSegment]
//   - [IDvtVMUKernelCoreMemoryScanner.ClearCrashReporterInfoForMappedFileRegion]
//   - [IDvtVMUKernelCoreMemoryScanner.EnumerateNodesWithBlock]
//   - [IDvtVMUKernelCoreMemoryScanner.EnumerateObjectsWithBlock]
//   - [IDvtVMUKernelCoreMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [IDvtVMUKernelCoreMemoryScanner.EnumerateRegionsWithBlock]
//   - [IDvtVMUKernelCoreMemoryScanner.EnumerateReferencesWithBlock]
//   - [IDvtVMUKernelCoreMemoryScanner.NodeForAddress]
//   - [IDvtVMUKernelCoreMemoryScanner._nodeForAddressCheckMaxInteriorOffset]
//   - [IDvtVMUKernelCoreMemoryScanner.CopyUserMarked]
//   - [IDvtVMUKernelCoreMemoryScanner.LedgerValueForKeyKeyExists]
//   - [IDvtVMUKernelCoreMemoryScanner.SetNodeScanningLogger]
//   - [IDvtVMUKernelCoreMemoryScanner.SetReferenceScanningLogger]
//   - [IDvtVMUKernelCoreMemoryScanner.InitWithVMUTaskOptions]
//   - [IDvtVMUKernelCoreMemoryScanner.SuspendTimeContinuous]
//   - [IDvtVMUKernelCoreMemoryScanner.MemoryCache]
//   - [IDvtVMUKernelCoreMemoryScanner.ObjectIdentifier]
//   - [IDvtVMUKernelCoreMemoryScanner.ScanOverlay]
//   - [IDvtVMUKernelCoreMemoryScanner.Regions]
//   - [IDvtVMUKernelCoreMemoryScanner.Blocks]
//   - [IDvtVMUKernelCoreMemoryScanner.AbandonedMarkingEnabled]
//   - [IDvtVMUKernelCoreMemoryScanner.SetAbandonedMarkingEnabled]
//   - [IDvtVMUKernelCoreMemoryScanner.RecordRuntimeMetadataChunkInfo]
//   - [IDvtVMUKernelCoreMemoryScanner.SetRecordRuntimeMetadataChunkInfo]
//   - [IDvtVMUKernelCoreMemoryScanner.ExactScanningEnabled]
//   - [IDvtVMUKernelCoreMemoryScanner.SetExactScanningEnabled]
//   - [IDvtVMUKernelCoreMemoryScanner.MaxInteriorOffset]
//   - [IDvtVMUKernelCoreMemoryScanner.SetMaxInteriorOffset]
//   - [IDvtVMUKernelCoreMemoryScanner.ScanningMask]
//   - [IDvtVMUKernelCoreMemoryScanner.SetScanningMask]
//   - [IDvtVMUKernelCoreMemoryScanner.DebugTimer]
//   - [IDvtVMUKernelCoreMemoryScanner.SetDebugTimer]
//   - [IDvtVMUKernelCoreMemoryScanner.ShowRawClassNames]
//   - [IDvtVMUKernelCoreMemoryScanner.SetShowRawClassNames]
//   - [IDvtVMUKernelCoreMemoryScanner.ObjectContentLevel]
//   - [IDvtVMUKernelCoreMemoryScanner.SetObjectContentLevel]
//   - [IDvtVMUKernelCoreMemoryScanner.NodeCount]
//   - [IDvtVMUKernelCoreMemoryScanner.ZoneCount]
//   - [IDvtVMUKernelCoreMemoryScanner.MallocNodeCount]
//   - [IDvtVMUKernelCoreMemoryScanner.RealizedClasses]
//   - [IDvtVMUKernelCoreMemoryScanner.Pid]
//   - [IDvtVMUKernelCoreMemoryScanner.Is64bit]
//   - [IDvtVMUKernelCoreMemoryScanner.IsTranslatedByRosetta]
//   - [IDvtVMUKernelCoreMemoryScanner.VmPageSize]
//   - [IDvtVMUKernelCoreMemoryScanner.KernelPageSize]
//   - [IDvtVMUKernelCoreMemoryScanner.HasClassInfosDerivedFromStackBacktraces]
//   - [IDvtVMUKernelCoreMemoryScanner.RegionCount]
//   - [IDvtVMUKernelCoreMemoryScanner.NodeNamespaceSize]
//   - [IDvtVMUKernelCoreMemoryScanner.ProcessName]
//   - [IDvtVMUKernelCoreMemoryScanner.ProcessDescriptionString]
//   - [IDvtVMUKernelCoreMemoryScanner.ExecutablePath]
//   - [IDvtVMUKernelCoreMemoryScanner.BinaryImagesDescription]
//   - [IDvtVMUKernelCoreMemoryScanner.PhysicalFootprint]
//   - [IDvtVMUKernelCoreMemoryScanner.PhysicalFootprintPeak]
//   - [IDvtVMUKernelCoreMemoryScanner.Ledger]
//   - [IDvtVMUKernelCoreMemoryScanner.IdleExitStatus]
//   - [IDvtVMUKernelCoreMemoryScanner.Hash]
//   - [IDvtVMUKernelCoreMemoryScanner.Superclass]
//   - [IDvtVMUKernelCoreMemoryScanner.Description]
//   - [IDvtVMUKernelCoreMemoryScanner.DebugDescription]
type IDvtVMUKernelCoreMemoryScanner interface {
	objectivec.IObject

	// Topic: Methods

	VmuTask() objectivec.IObject
	UnmapAllRegions()
	Dealloc()
	_withMemoryReaderBlock(block unsafe.Pointer)
	_callRemoteMallocEnumeratorsBlock(enumerators uint32, block unsafe.Pointer)
	_destroyLinearClassInfos()
	_indexForClassInfo(info objectivec.IObject) uint32
	_cachedVariantForGenericInfoVariantKey(info objectivec.IObject, key uint64) objectivec.IObject
	_registerVariantForGenericInfoVariantKey(variant objectivec.IObject, info objectivec.IObject, key uint64)
	_updateLinearClassInfos()
	_addThreadNodesFromTask()
	_addSpecialNodesFromTask()
	_lengthOfMappedFileOfRegion(region objectivec.IObject) uint64
	_shortenScannableRangeOfMappedFile(file uint32)
	AddRootNodesFromTaskWithError() (bool, error)
	AddRootNodesFromTask()
	_readonlyRegionRanges() objectivec.IObject
	_sortBlocks()
	_enumerateZallocZonesBlocks(zones bool, blocks bool)
	AddMallocNodesFromTaskWithError() (bool, error)
	AddMallocNodesFromTask()
	AddMallocNodes(nodes objectivec.IObject)
	AddAllNodesFromTaskWithError() (bool, error)
	_initializeRegionMallocBlockCounts()
	_sortAndClassifyBlocks()
	_identifyAllocations()
	SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress(address unsafe.Pointer, address2 unsafe.Pointer)
	PrintRuntimeMetadataInfo()
	_identifyObjectsUsingIsaPointers()
	_identifyNonObjectsPointedToByTypedIvars(ivars uint32)
	_typeNameForZoneName(name objectivec.IObject) objectivec.IObject
	_identifyNonObjectsUsingStackBacktrace()
	_findMarkedAbandonedBlocks()
	RefineTypesWithOverlay(overlay objectivec.IObject)
	ApplyTypeOverlayToMutableInfo(info objectivec.IObject)
	_buildRegionFirstBlockIndexOnPageArrays()
	GetCachedScanInfoForClassWithIsaClassInfoScanCaches(isa uint32, info objectivec.IObject, caches *uintptr) unsafe.Pointer
	_withOrderedNodeMapper(mapper unsafe.Pointer)
	ScanNodesWithReferenceRecorder(recorder unsafe.Pointer)
	_removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder unsafe.Pointer) uint32
	ProcessSnapshotGraphWithOptions(options uint64) objectivec.IObject
	ProcessSnapshotGraph() objectivec.IObject
	NodeDetails(details uint32) unsafe.Pointer
	VmuVMRegionForAddress(address uint64) objectivec.IObject
	VmuVMRegionForNode(node uint32) objectivec.IObject
	ZoneNameForNode(node uint32) objectivec.IObject
	ZoneNameForIndex(index uint32) objectivec.IObject
	HasLabelsForNodes() bool
	LabelForNode(node uint32) objectivec.IObject
	ShortLabelForNode(node uint32) objectivec.IObject
	WithContentForNodeBlock(node uint32, block unsafe.Pointer)
	ClassInfoForObjectAtAddress(address uint64) objectivec.IObject
	AddressIsInDataSegment(segment uint64) bool
	ClearCrashReporterInfoForMappedFileRegion()
	EnumerateNodesWithBlock(block unsafe.Pointer) uint32
	EnumerateObjectsWithBlock(block unsafe.Pointer) uint32
	EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block unsafe.Pointer) uint32
	EnumerateRegionsWithBlock(block unsafe.Pointer) uint32
	EnumerateReferencesWithBlock(block unsafe.Pointer) uint32
	NodeForAddress(address uint64) uint32
	_nodeForAddressCheckMaxInteriorOffset(address uint64, offset bool) uint32
	CopyUserMarked() unsafe.Pointer
	LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64
	SetNodeScanningLogger(logger unsafe.Pointer)
	SetReferenceScanningLogger(logger unsafe.Pointer)
	InitWithVMUTaskOptions(vmutask objectivec.IObject, options uint64) DvtVMUKernelCoreMemoryScanner
	SuspendTimeContinuous() uint64
	MemoryCache() IDvtVMUTaskMemoryCache
	ObjectIdentifier() IDvtVMUObjectIdentifier
	ScanOverlay() IDvtVMUScanOverlay
	Regions() unsafe.Pointer
	Blocks() unsafe.Pointer
	AbandonedMarkingEnabled() bool
	SetAbandonedMarkingEnabled(value bool)
	RecordRuntimeMetadataChunkInfo() bool
	SetRecordRuntimeMetadataChunkInfo(value bool)
	ExactScanningEnabled() bool
	SetExactScanningEnabled(value bool)
	MaxInteriorOffset() uint64
	SetMaxInteriorOffset(value uint64)
	ScanningMask() uint32
	SetScanningMask(value uint32)
	DebugTimer() IDvtVMUDebugTimer
	SetDebugTimer(value IDvtVMUDebugTimer)
	ShowRawClassNames() bool
	SetShowRawClassNames(value bool)
	ObjectContentLevel() uint32
	SetObjectContentLevel(value uint32)
	NodeCount() uint32
	ZoneCount() uint32
	MallocNodeCount() uint32
	RealizedClasses() IDvtVMUClassInfoMap
	Pid() int
	Is64bit() bool
	IsTranslatedByRosetta() bool
	VmPageSize() uint32
	KernelPageSize() uint32
	HasClassInfosDerivedFromStackBacktraces() bool
	RegionCount() uint32
	NodeNamespaceSize() uint32
	ProcessName() string
	ProcessDescriptionString() string
	ExecutablePath() string
	BinaryImagesDescription() string
	PhysicalFootprint() uint64
	PhysicalFootprintPeak() uint64
	Ledger() foundation.INSDictionary
	IdleExitStatus() uint32
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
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

func NewDVT_VMUKernelCoreMemoryScannerWithVMUTaskOptions(vmutask objectivec.IObject, options uint64) DvtVMUKernelCoreMemoryScanner {
	instance := getDvtVMUKernelCoreMemoryScannerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:options:"), vmutask, options)
	return DvtVMUKernelCoreMemoryScannerFromID(rv)
}

func (d DvtVMUKernelCoreMemoryScanner) VmuTask() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuTask"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) UnmapAllRegions() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("unmapAllRegions"))
}
func (d DvtVMUKernelCoreMemoryScanner) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUKernelCoreMemoryScanner) _withMemoryReaderBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_withMemoryReaderBlock:"), block)
}

// WithMemoryReaderBlock is an exported wrapper for the private method _withMemoryReaderBlock.
func (d DvtVMUKernelCoreMemoryScanner) WithMemoryReaderBlock(block unsafe.Pointer) error {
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
func (d DvtVMUKernelCoreMemoryScanner) _callRemoteMallocEnumeratorsBlock(enumerators uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_callRemoteMallocEnumerators:block:"), enumerators, block)
}

// CallRemoteMallocEnumeratorsBlock is an exported wrapper for the private method _callRemoteMallocEnumeratorsBlock.
func (d DvtVMUKernelCoreMemoryScanner) CallRemoteMallocEnumeratorsBlock(enumerators uint32, block unsafe.Pointer) error {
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
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_destroyLinearClassInfos"))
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
func (d DvtVMUKernelCoreMemoryScanner) _registerVariantForGenericInfoVariantKey(variant objectivec.IObject, info objectivec.IObject, key uint64) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_registerVariant:forGenericInfo:variantKey:"), variant, info, key)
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
func (d DvtVMUKernelCoreMemoryScanner) _updateLinearClassInfos() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_updateLinearClassInfos"))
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
func (d DvtVMUKernelCoreMemoryScanner) _addThreadNodesFromTask() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_addThreadNodesFromTask"))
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
func (d DvtVMUKernelCoreMemoryScanner) _addSpecialNodesFromTask() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_addSpecialNodesFromTask"))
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
func (d DvtVMUKernelCoreMemoryScanner) _shortenScannableRangeOfMappedFile(file uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_shortenScannableRangeOfMappedFile:"), file)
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
func (d DvtVMUKernelCoreMemoryScanner) AddRootNodesFromTaskWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](d.ID, objc.Sel("addRootNodesFromTaskWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addRootNodesFromTaskWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUKernelCoreMemoryScanner) AddRootNodesFromTask() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addRootNodesFromTask"))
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
func (d DvtVMUKernelCoreMemoryScanner) _sortBlocks() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_sortBlocks"))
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
func (d DvtVMUKernelCoreMemoryScanner) _enumerateZallocZonesBlocks(zones bool, blocks bool) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_enumerateZallocZones:blocks:"), zones, blocks)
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
func (d DvtVMUKernelCoreMemoryScanner) AddMallocNodesFromTaskWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](d.ID, objc.Sel("addMallocNodesFromTaskWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addMallocNodesFromTaskWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUKernelCoreMemoryScanner) AddMallocNodesFromTask() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addMallocNodesFromTask"))
}
func (d DvtVMUKernelCoreMemoryScanner) AddMallocNodes(nodes objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addMallocNodes:"), nodes)
}
func (d DvtVMUKernelCoreMemoryScanner) AddAllNodesFromTaskWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](d.ID, objc.Sel("addAllNodesFromTaskWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addAllNodesFromTaskWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUKernelCoreMemoryScanner) _initializeRegionMallocBlockCounts() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_initializeRegionMallocBlockCounts"))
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
func (d DvtVMUKernelCoreMemoryScanner) _sortAndClassifyBlocks() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_sortAndClassifyBlocks"))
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
func (d DvtVMUKernelCoreMemoryScanner) _identifyAllocations() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_identifyAllocations"))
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
func (d DvtVMUKernelCoreMemoryScanner) SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress(address unsafe.Pointer, address2 unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setClassStructureFieldScanValueAtSourceAddress:toCorrectedAddress:"), address, address2)
}
func (d DvtVMUKernelCoreMemoryScanner) PrintRuntimeMetadataInfo() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("printRuntimeMetadataInfo"))
}
func (d DvtVMUKernelCoreMemoryScanner) _identifyObjectsUsingIsaPointers() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_identifyObjectsUsingIsaPointers"))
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
func (d DvtVMUKernelCoreMemoryScanner) _identifyNonObjectsPointedToByTypedIvars(ivars uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_identifyNonObjectsPointedToByTypedIvars:"), ivars)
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
func (d DvtVMUKernelCoreMemoryScanner) _identifyNonObjectsUsingStackBacktrace() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_identifyNonObjectsUsingStackBacktrace"))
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
func (d DvtVMUKernelCoreMemoryScanner) _findMarkedAbandonedBlocks() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_findMarkedAbandonedBlocks"))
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
func (d DvtVMUKernelCoreMemoryScanner) RefineTypesWithOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("refineTypesWithOverlay:"), overlay)
}
func (d DvtVMUKernelCoreMemoryScanner) ApplyTypeOverlayToMutableInfo(info objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("applyTypeOverlayToMutableInfo:"), info)
}
func (d DvtVMUKernelCoreMemoryScanner) _buildRegionFirstBlockIndexOnPageArrays() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_buildRegionFirstBlockIndexOnPageArrays"))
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
func (d DvtVMUKernelCoreMemoryScanner) GetCachedScanInfoForClassWithIsaClassInfoScanCaches(isa uint32, info objectivec.IObject, caches *uintptr) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("getCachedScanInfoForClassWithIsa:classInfo:scanCaches:"), isa, info, caches)
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) _withOrderedNodeMapper(mapper unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_withOrderedNodeMapper:"), mapper)
}

// WithOrderedNodeMapper is an exported wrapper for the private method _withOrderedNodeMapper.
func (d DvtVMUKernelCoreMemoryScanner) WithOrderedNodeMapper(mapper unsafe.Pointer) error {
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
func (d DvtVMUKernelCoreMemoryScanner) ScanNodesWithReferenceRecorder(recorder unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("scanNodesWithReferenceRecorder:"), recorder)
}
func (d DvtVMUKernelCoreMemoryScanner) _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:"), unsafe.Pointer(nodes), count, recorder)
	return rv
}

// RemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder is an exported wrapper for the private method _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder.
func (d DvtVMUKernelCoreMemoryScanner) RemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder unsafe.Pointer) (uint32, error) {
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
func (d DvtVMUKernelCoreMemoryScanner) ProcessSnapshotGraphWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processSnapshotGraphWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) ProcessSnapshotGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processSnapshotGraph"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) NodeDetails(details uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("nodeDetails:"), details)
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) VmuVMRegionForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuVMRegionForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) ZoneNameForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("zoneNameForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) ZoneNameForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("zoneNameForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) HasLabelsForNodes() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasLabelsForNodes"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) LabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) ShortLabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("shortLabelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) WithContentForNodeBlock(node uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("withContentForNode:block:"), node, block)
}
func (d DvtVMUKernelCoreMemoryScanner) ClassInfoForObjectAtAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForObjectAtAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUKernelCoreMemoryScanner) AddressIsInDataSegment(segment uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("addressIsInDataSegment:"), segment)
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) ClearCrashReporterInfoForMappedFileRegion() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("clearCrashReporterInfoForMappedFileRegion"))
}
func (d DvtVMUKernelCoreMemoryScanner) EnumerateNodesWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateNodesWithBlock:"), block)
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) EnumerateObjectsWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateObjectsWithBlock:"), block)
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateMarkedObjects:withBlock:"), objects, block)
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) EnumerateRegionsWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateRegionsWithBlock:"), block)
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) EnumerateReferencesWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateReferencesWithBlock:"), block)
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) NodeForAddress(address uint64) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeForAddress:"), address)
	return rv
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
func (d DvtVMUKernelCoreMemoryScanner) CopyUserMarked() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("copyUserMarked"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("ledgerValueForKey:keyExists:"), key, exists)
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) SetNodeScanningLogger(logger unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setNodeScanningLogger:"), logger)
}
func (d DvtVMUKernelCoreMemoryScanner) SetReferenceScanningLogger(logger unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setReferenceScanningLogger:"), logger)
}
func (d DvtVMUKernelCoreMemoryScanner) InitWithVMUTaskOptions(vmutask objectivec.IObject, options uint64) DvtVMUKernelCoreMemoryScanner {
	rv := objc.SendIfResponds[DvtVMUKernelCoreMemoryScanner](d.ID, objc.Sel("initWithVMUTask:options:"), vmutask, options)
	return rv
}

func (d DvtVMUKernelCoreMemoryScanner) SuspendTimeContinuous() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("suspendTimeContinuous"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) MemoryCache() IDvtVMUTaskMemoryCache {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("memoryCache"))
	return DvtVMUTaskMemoryCacheFromID(objc.ID(rv))
}
func (d DvtVMUKernelCoreMemoryScanner) ObjectIdentifier() IDvtVMUObjectIdentifier {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("objectIdentifier"))
	return DvtVMUObjectIdentifierFromID(objc.ID(rv))
}
func (d DvtVMUKernelCoreMemoryScanner) ScanOverlay() IDvtVMUScanOverlay {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("scanOverlay"))
	return DvtVMUScanOverlayFromID(objc.ID(rv))
}
func (d DvtVMUKernelCoreMemoryScanner) Regions() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("regions"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) Blocks() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("blocks"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) AbandonedMarkingEnabled() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("abandonedMarkingEnabled"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) SetAbandonedMarkingEnabled(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAbandonedMarkingEnabled:"), value)
}
func (d DvtVMUKernelCoreMemoryScanner) RecordRuntimeMetadataChunkInfo() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("recordRuntimeMetadataChunkInfo"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) SetRecordRuntimeMetadataChunkInfo(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRecordRuntimeMetadataChunkInfo:"), value)
}
func (d DvtVMUKernelCoreMemoryScanner) ExactScanningEnabled() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("exactScanningEnabled"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) SetExactScanningEnabled(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setExactScanningEnabled:"), value)
}
func (d DvtVMUKernelCoreMemoryScanner) MaxInteriorOffset() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("maxInteriorOffset"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) SetMaxInteriorOffset(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMaxInteriorOffset:"), value)
}
func (d DvtVMUKernelCoreMemoryScanner) ScanningMask() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("scanningMask"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) SetScanningMask(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setScanningMask:"), value)
}
func (d DvtVMUKernelCoreMemoryScanner) DebugTimer() IDvtVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugTimer"))
	return DvtVMUDebugTimerFromID(objc.ID(rv))
}
func (d DvtVMUKernelCoreMemoryScanner) SetDebugTimer(value IDvtVMUDebugTimer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDebugTimer:"), value)
}
func (d DvtVMUKernelCoreMemoryScanner) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (d DvtVMUKernelCoreMemoryScanner) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (d DvtVMUKernelCoreMemoryScanner) NodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeCount"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) ZoneCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("zoneCount"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) MallocNodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("mallocNodeCount"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) RealizedClasses() IDvtVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("realizedClasses"))
	return DvtVMUClassInfoMapFromID(objc.ID(rv))
}
func (d DvtVMUKernelCoreMemoryScanner) Pid() int {
	rv := objc.SendIfResponds[int](d.ID, objc.Sel("pid"))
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
func (d DvtVMUKernelCoreMemoryScanner) VmPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("vmPageSize"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) KernelPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("kernelPageSize"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) HasClassInfosDerivedFromStackBacktraces() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasClassInfosDerivedFromStackBacktraces"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) RegionCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("regionCount"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) NodeNamespaceSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeNamespaceSize"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUKernelCoreMemoryScanner) ProcessDescriptionString() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processDescriptionString"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUKernelCoreMemoryScanner) ExecutablePath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("executablePath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUKernelCoreMemoryScanner) BinaryImagesDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryImagesDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUKernelCoreMemoryScanner) PhysicalFootprint() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("physicalFootprint"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) PhysicalFootprintPeak() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("physicalFootprintPeak"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) Ledger() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ledger"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DvtVMUKernelCoreMemoryScanner) IdleExitStatus() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("idleExitStatus"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DvtVMUKernelCoreMemoryScanner) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](d.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (d DvtVMUKernelCoreMemoryScanner) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUKernelCoreMemoryScanner) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
