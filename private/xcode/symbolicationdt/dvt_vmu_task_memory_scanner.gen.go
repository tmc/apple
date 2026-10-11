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

// The class instance for the [DvtVMUTaskMemoryScanner] class.
var (
	_DvtVMUTaskMemoryScannerClass     DvtVMUTaskMemoryScannerClass
	_DvtVMUTaskMemoryScannerClassOnce sync.Once
)

func getDvtVMUTaskMemoryScannerClass() DvtVMUTaskMemoryScannerClass {
	_DvtVMUTaskMemoryScannerClassOnce.Do(func() {
		_DvtVMUTaskMemoryScannerClass = DvtVMUTaskMemoryScannerClass{class: objc.GetClass("DVT_VMUTaskMemoryScanner")}
	})
	return _DvtVMUTaskMemoryScannerClass
}

// GetDvtVMUTaskMemoryScannerClass returns the class object for DVT_VMUTaskMemoryScanner.
func GetDvtVMUTaskMemoryScannerClass() DvtVMUTaskMemoryScannerClass {
	return getDvtVMUTaskMemoryScannerClass()
}

type DvtVMUTaskMemoryScannerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUTaskMemoryScannerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUTaskMemoryScannerClass) Alloc() DvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[DvtVMUTaskMemoryScanner](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUTaskMemoryScanner.UnmapAllRegions]
//   - [DvtVMUTaskMemoryScanner._initWithTaskOptions]
//   - [DvtVMUTaskMemoryScanner.DoesTargetProcessHaveObjCPatches]
//   - [DvtVMUTaskMemoryScanner.MapDyldSharedCacheFromTargetWithRegions]
//   - [DvtVMUTaskMemoryScanner._suspend]
//   - [DvtVMUTaskMemoryScanner.DetachFromTask]
//   - [DvtVMUTaskMemoryScanner.Dealloc]
//   - [DvtVMUTaskMemoryScanner._withReaderBlockForHeapEnumeration]
//   - [DvtVMUTaskMemoryScanner._callRemoteMallocEnumeratorsErrorBlock]
//   - [DvtVMUTaskMemoryScanner._destroyLinearClassInfos]
//   - [DvtVMUTaskMemoryScanner._indexForClassInfo]
//   - [DvtVMUTaskMemoryScanner._cachedVariantForGenericInfoVariantKey]
//   - [DvtVMUTaskMemoryScanner._registerVariantForGenericInfoVariantKey]
//   - [DvtVMUTaskMemoryScanner._updateLinearClassInfos]
//   - [DvtVMUTaskMemoryScanner._addThreadNodesFromTask]
//   - [DvtVMUTaskMemoryScanner._addSpecialNodesFromTask]
//   - [DvtVMUTaskMemoryScanner._lengthOfMappedFileOfRegion]
//   - [DvtVMUTaskMemoryScanner._shortenScannableRangeOfMappedFile]
//   - [DvtVMUTaskMemoryScanner.AddRootNodesFromTaskWithError]
//   - [DvtVMUTaskMemoryScanner.AddRootNodesFromTask]
//   - [DvtVMUTaskMemoryScanner._readonlyRegionRanges]
//   - [DvtVMUTaskMemoryScanner._sortBlocks]
//   - [DvtVMUTaskMemoryScanner.AddMallocNodesFromTaskWithError]
//   - [DvtVMUTaskMemoryScanner.AddMallocNodesFromTask]
//   - [DvtVMUTaskMemoryScanner.AddMallocNodes]
//   - [DvtVMUTaskMemoryScanner.AddAllNodesFromTaskWithError]
//   - [DvtVMUTaskMemoryScanner._initializeRegionMallocBlockCounts]
//   - [DvtVMUTaskMemoryScanner._sortAndClassifyBlocks]
//   - [DvtVMUTaskMemoryScanner._identifyAllocations]
//   - [DvtVMUTaskMemoryScanner.SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress]
//   - [DvtVMUTaskMemoryScanner._identifyObjCClassStructureBlocks]
//   - [DvtVMUTaskMemoryScanner.PrintRuntimeMetadataInfo]
//   - [DvtVMUTaskMemoryScanner._findSwiftClassesInExclaveCore]
//   - [DvtVMUTaskMemoryScanner._identifyObjectsUsingIsaPointers]
//   - [DvtVMUTaskMemoryScanner._identifySwiftTypeNameCache]
//   - [DvtVMUTaskMemoryScanner._untypedMallocBlockNodeReferencedFromAddress]
//   - [DvtVMUTaskMemoryScanner._identifyXPCDictionaryStorageReferencedByBlock]
//   - [DvtVMUTaskMemoryScanner._identifyNonObjectsPointedToByTypedIvars]
//   - [DvtVMUTaskMemoryScanner._identifyNonObjectsPointingToSwiftMetadata]
//   - [DvtVMUTaskMemoryScanner._recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel]
//   - [DvtVMUTaskMemoryScanner._identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable]
//   - [DvtVMUTaskMemoryScanner._identifySwiftAsyncTaskSlabs]
//   - [DvtVMUTaskMemoryScanner._identifyNonObjectsUsingStackBacktrace]
//   - [DvtVMUTaskMemoryScanner._findMarkedAbandonedBlocks]
//   - [DvtVMUTaskMemoryScanner.RefineTypesWithOverlay]
//   - [DvtVMUTaskMemoryScanner.ApplyTypeOverlayToMutableInfo]
//   - [DvtVMUTaskMemoryScanner._buildRegionFirstBlockIndexOnPageArrays]
//   - [DvtVMUTaskMemoryScanner.GetCachedScanInfoForClassWithIsaClassInfoScanCaches]
//   - [DvtVMUTaskMemoryScanner._withOrderedNodeMapper]
//   - [DvtVMUTaskMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [DvtVMUTaskMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [DvtVMUTaskMemoryScanner.ProcessSnapshotGraphWithOptions]
//   - [DvtVMUTaskMemoryScanner.ProcessSnapshotGraph]
//   - [DvtVMUTaskMemoryScanner.NodeDetails]
//   - [DvtVMUTaskMemoryScanner.VmuVMRegionForAddress]
//   - [DvtVMUTaskMemoryScanner.VmuVMRegionForNode]
//   - [DvtVMUTaskMemoryScanner.ZoneNameForNode]
//   - [DvtVMUTaskMemoryScanner.ZoneNameForIndex]
//   - [DvtVMUTaskMemoryScanner.HasLabelsForNodes]
//   - [DvtVMUTaskMemoryScanner.LabelForNode]
//   - [DvtVMUTaskMemoryScanner.ShortLabelForNode]
//   - [DvtVMUTaskMemoryScanner.WithContentForNodeBlock]
//   - [DvtVMUTaskMemoryScanner.ClassInfoForObjectAtAddress]
//   - [DvtVMUTaskMemoryScanner._rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa]
//   - [DvtVMUTaskMemoryScanner.ValidateAddressRangeForSwiftRemoteMirrorAllowUnusedSplitLibs]
//   - [DvtVMUTaskMemoryScanner.AddressIsInDataSegment]
//   - [DvtVMUTaskMemoryScanner.ClearCrashReporterInfoForMappedFileRegion]
//   - [DvtVMUTaskMemoryScanner.EnumerateNodesWithBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateObjectsWithBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateRegionsWithBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateReferencesWithBlock]
//   - [DvtVMUTaskMemoryScanner.NodeForAddress]
//   - [DvtVMUTaskMemoryScanner._nodeForAddressCheckMaxInteriorOffset]
//   - [DvtVMUTaskMemoryScanner.CopyUserMarked]
//   - [DvtVMUTaskMemoryScanner.LedgerValueForKeyKeyExists]
//   - [DvtVMUTaskMemoryScanner.SetNodeScanningLogger]
//   - [DvtVMUTaskMemoryScanner.SetReferenceScanningLogger]
//   - [DvtVMUTaskMemoryScanner.InitWithVMUTaskOptions]
//   - [DvtVMUTaskMemoryScanner.InitWithSelfTaskAndOptions]
//   - [DvtVMUTaskMemoryScanner.InitWithTaskOptions]
//   - [DvtVMUTaskMemoryScanner.InitFullyWithTaskError]
//   - [DvtVMUTaskMemoryScanner.InitWithTask]
//   - [DvtVMUTaskMemoryScanner.SuspendTimeContinuous]
//   - [DvtVMUTaskMemoryScanner.MemoryCache]
//   - [DvtVMUTaskMemoryScanner.ObjectIdentifier]
//   - [DvtVMUTaskMemoryScanner.RegionIdentifier]
//   - [DvtVMUTaskMemoryScanner.ScanOverlay]
//   - [DvtVMUTaskMemoryScanner.MallocEnumerationShouldFail]
//   - [DvtVMUTaskMemoryScanner.SetMallocEnumerationShouldFail]
//   - [DvtVMUTaskMemoryScanner.Regions]
//   - [DvtVMUTaskMemoryScanner.Blocks]
//   - [DvtVMUTaskMemoryScanner.AbandonedMarkingEnabled]
//   - [DvtVMUTaskMemoryScanner.SetAbandonedMarkingEnabled]
//   - [DvtVMUTaskMemoryScanner.RecordRuntimeMetadataChunkInfo]
//   - [DvtVMUTaskMemoryScanner.SetRecordRuntimeMetadataChunkInfo]
//   - [DvtVMUTaskMemoryScanner.ExactScanningEnabled]
//   - [DvtVMUTaskMemoryScanner.SetExactScanningEnabled]
//   - [DvtVMUTaskMemoryScanner.MaxInteriorOffset]
//   - [DvtVMUTaskMemoryScanner.SetMaxInteriorOffset]
//   - [DvtVMUTaskMemoryScanner.ScanningMask]
//   - [DvtVMUTaskMemoryScanner.SetScanningMask]
//   - [DvtVMUTaskMemoryScanner.DebugTimer]
//   - [DvtVMUTaskMemoryScanner.SetDebugTimer]
//   - [DvtVMUTaskMemoryScanner.ShowRawClassNames]
//   - [DvtVMUTaskMemoryScanner.SetShowRawClassNames]
//   - [DvtVMUTaskMemoryScanner.ObjectContentLevel]
//   - [DvtVMUTaskMemoryScanner.SetObjectContentLevel]
//   - [DvtVMUTaskMemoryScanner.NodeCount]
//   - [DvtVMUTaskMemoryScanner.ZoneCount]
//   - [DvtVMUTaskMemoryScanner.MallocNodeCount]
//   - [DvtVMUTaskMemoryScanner.RealizedClasses]
//   - [DvtVMUTaskMemoryScanner.Task]
//   - [DvtVMUTaskMemoryScanner.VmuTask]
//   - [DvtVMUTaskMemoryScanner.Pid]
//   - [DvtVMUTaskMemoryScanner.Is64bit]
//   - [DvtVMUTaskMemoryScanner.IsTranslatedByRosetta]
//   - [DvtVMUTaskMemoryScanner.VmPageSize]
//   - [DvtVMUTaskMemoryScanner.KernelPageSize]
//   - [DvtVMUTaskMemoryScanner.HasClassInfosDerivedFromStackBacktraces]
//   - [DvtVMUTaskMemoryScanner.RegionCount]
//   - [DvtVMUTaskMemoryScanner.NodeNamespaceSize]
//   - [DvtVMUTaskMemoryScanner.ProcessName]
//   - [DvtVMUTaskMemoryScanner.ProcessDescriptionString]
//   - [DvtVMUTaskMemoryScanner.ExecutablePath]
//   - [DvtVMUTaskMemoryScanner.BinaryImagesDescription]
//   - [DvtVMUTaskMemoryScanner.PhysicalFootprint]
//   - [DvtVMUTaskMemoryScanner.PhysicalFootprintPeak]
//   - [DvtVMUTaskMemoryScanner.Ledger]
//   - [DvtVMUTaskMemoryScanner.IdleExitStatus]
//   - [DvtVMUTaskMemoryScanner.Hash]
//   - [DvtVMUTaskMemoryScanner.Superclass]
//   - [DvtVMUTaskMemoryScanner.Description]
//   - [DvtVMUTaskMemoryScanner.DebugDescription]
type DvtVMUTaskMemoryScanner struct {
	objectivec.Object
}

// DvtVMUTaskMemoryScannerFromID constructs a [DvtVMUTaskMemoryScanner] from an objc.ID.
func DvtVMUTaskMemoryScannerFromID(id objc.ID) DvtVMUTaskMemoryScanner {
	return DvtVMUTaskMemoryScanner{objectivec.Object{ID: id}}
}

// DVT_VMUTaskMemoryScannerFromID is an alias for [DvtVMUTaskMemoryScannerFromID] for cross-framework compatibility.
func DVT_VMUTaskMemoryScannerFromID(id objc.ID) DvtVMUTaskMemoryScanner {
	return DvtVMUTaskMemoryScannerFromID(id)
}

// Ensure DvtVMUTaskMemoryScanner implements IDvtVMUTaskMemoryScanner.
var _ IDvtVMUTaskMemoryScanner = DvtVMUTaskMemoryScanner{}

// An interface definition for the [DvtVMUTaskMemoryScanner] class.
//
// # Methods
//
//   - [IDvtVMUTaskMemoryScanner.UnmapAllRegions]
//   - [IDvtVMUTaskMemoryScanner._initWithTaskOptions]
//   - [IDvtVMUTaskMemoryScanner.DoesTargetProcessHaveObjCPatches]
//   - [IDvtVMUTaskMemoryScanner.MapDyldSharedCacheFromTargetWithRegions]
//   - [IDvtVMUTaskMemoryScanner._suspend]
//   - [IDvtVMUTaskMemoryScanner.DetachFromTask]
//   - [IDvtVMUTaskMemoryScanner.Dealloc]
//   - [IDvtVMUTaskMemoryScanner._withReaderBlockForHeapEnumeration]
//   - [IDvtVMUTaskMemoryScanner._callRemoteMallocEnumeratorsErrorBlock]
//   - [IDvtVMUTaskMemoryScanner._destroyLinearClassInfos]
//   - [IDvtVMUTaskMemoryScanner._indexForClassInfo]
//   - [IDvtVMUTaskMemoryScanner._cachedVariantForGenericInfoVariantKey]
//   - [IDvtVMUTaskMemoryScanner._registerVariantForGenericInfoVariantKey]
//   - [IDvtVMUTaskMemoryScanner._updateLinearClassInfos]
//   - [IDvtVMUTaskMemoryScanner._addThreadNodesFromTask]
//   - [IDvtVMUTaskMemoryScanner._addSpecialNodesFromTask]
//   - [IDvtVMUTaskMemoryScanner._lengthOfMappedFileOfRegion]
//   - [IDvtVMUTaskMemoryScanner._shortenScannableRangeOfMappedFile]
//   - [IDvtVMUTaskMemoryScanner.AddRootNodesFromTaskWithError]
//   - [IDvtVMUTaskMemoryScanner.AddRootNodesFromTask]
//   - [IDvtVMUTaskMemoryScanner._readonlyRegionRanges]
//   - [IDvtVMUTaskMemoryScanner._sortBlocks]
//   - [IDvtVMUTaskMemoryScanner.AddMallocNodesFromTaskWithError]
//   - [IDvtVMUTaskMemoryScanner.AddMallocNodesFromTask]
//   - [IDvtVMUTaskMemoryScanner.AddMallocNodes]
//   - [IDvtVMUTaskMemoryScanner.AddAllNodesFromTaskWithError]
//   - [IDvtVMUTaskMemoryScanner._initializeRegionMallocBlockCounts]
//   - [IDvtVMUTaskMemoryScanner._sortAndClassifyBlocks]
//   - [IDvtVMUTaskMemoryScanner._identifyAllocations]
//   - [IDvtVMUTaskMemoryScanner.SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress]
//   - [IDvtVMUTaskMemoryScanner._identifyObjCClassStructureBlocks]
//   - [IDvtVMUTaskMemoryScanner.PrintRuntimeMetadataInfo]
//   - [IDvtVMUTaskMemoryScanner._findSwiftClassesInExclaveCore]
//   - [IDvtVMUTaskMemoryScanner._identifyObjectsUsingIsaPointers]
//   - [IDvtVMUTaskMemoryScanner._identifySwiftTypeNameCache]
//   - [IDvtVMUTaskMemoryScanner._untypedMallocBlockNodeReferencedFromAddress]
//   - [IDvtVMUTaskMemoryScanner._identifyXPCDictionaryStorageReferencedByBlock]
//   - [IDvtVMUTaskMemoryScanner._identifyNonObjectsPointedToByTypedIvars]
//   - [IDvtVMUTaskMemoryScanner._identifyNonObjectsPointingToSwiftMetadata]
//   - [IDvtVMUTaskMemoryScanner._recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel]
//   - [IDvtVMUTaskMemoryScanner._identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable]
//   - [IDvtVMUTaskMemoryScanner._identifySwiftAsyncTaskSlabs]
//   - [IDvtVMUTaskMemoryScanner._identifyNonObjectsUsingStackBacktrace]
//   - [IDvtVMUTaskMemoryScanner._findMarkedAbandonedBlocks]
//   - [IDvtVMUTaskMemoryScanner.RefineTypesWithOverlay]
//   - [IDvtVMUTaskMemoryScanner.ApplyTypeOverlayToMutableInfo]
//   - [IDvtVMUTaskMemoryScanner._buildRegionFirstBlockIndexOnPageArrays]
//   - [IDvtVMUTaskMemoryScanner.GetCachedScanInfoForClassWithIsaClassInfoScanCaches]
//   - [IDvtVMUTaskMemoryScanner._withOrderedNodeMapper]
//   - [IDvtVMUTaskMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [IDvtVMUTaskMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [IDvtVMUTaskMemoryScanner.ProcessSnapshotGraphWithOptions]
//   - [IDvtVMUTaskMemoryScanner.ProcessSnapshotGraph]
//   - [IDvtVMUTaskMemoryScanner.NodeDetails]
//   - [IDvtVMUTaskMemoryScanner.VmuVMRegionForAddress]
//   - [IDvtVMUTaskMemoryScanner.VmuVMRegionForNode]
//   - [IDvtVMUTaskMemoryScanner.ZoneNameForNode]
//   - [IDvtVMUTaskMemoryScanner.ZoneNameForIndex]
//   - [IDvtVMUTaskMemoryScanner.HasLabelsForNodes]
//   - [IDvtVMUTaskMemoryScanner.LabelForNode]
//   - [IDvtVMUTaskMemoryScanner.ShortLabelForNode]
//   - [IDvtVMUTaskMemoryScanner.WithContentForNodeBlock]
//   - [IDvtVMUTaskMemoryScanner.ClassInfoForObjectAtAddress]
//   - [IDvtVMUTaskMemoryScanner._rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa]
//   - [IDvtVMUTaskMemoryScanner.ValidateAddressRangeForSwiftRemoteMirrorAllowUnusedSplitLibs]
//   - [IDvtVMUTaskMemoryScanner.AddressIsInDataSegment]
//   - [IDvtVMUTaskMemoryScanner.ClearCrashReporterInfoForMappedFileRegion]
//   - [IDvtVMUTaskMemoryScanner.EnumerateNodesWithBlock]
//   - [IDvtVMUTaskMemoryScanner.EnumerateObjectsWithBlock]
//   - [IDvtVMUTaskMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [IDvtVMUTaskMemoryScanner.EnumerateRegionsWithBlock]
//   - [IDvtVMUTaskMemoryScanner.EnumerateReferencesWithBlock]
//   - [IDvtVMUTaskMemoryScanner.NodeForAddress]
//   - [IDvtVMUTaskMemoryScanner._nodeForAddressCheckMaxInteriorOffset]
//   - [IDvtVMUTaskMemoryScanner.CopyUserMarked]
//   - [IDvtVMUTaskMemoryScanner.LedgerValueForKeyKeyExists]
//   - [IDvtVMUTaskMemoryScanner.SetNodeScanningLogger]
//   - [IDvtVMUTaskMemoryScanner.SetReferenceScanningLogger]
//   - [IDvtVMUTaskMemoryScanner.InitWithVMUTaskOptions]
//   - [IDvtVMUTaskMemoryScanner.InitWithSelfTaskAndOptions]
//   - [IDvtVMUTaskMemoryScanner.InitWithTaskOptions]
//   - [IDvtVMUTaskMemoryScanner.InitFullyWithTaskError]
//   - [IDvtVMUTaskMemoryScanner.InitWithTask]
//   - [IDvtVMUTaskMemoryScanner.SuspendTimeContinuous]
//   - [IDvtVMUTaskMemoryScanner.MemoryCache]
//   - [IDvtVMUTaskMemoryScanner.ObjectIdentifier]
//   - [IDvtVMUTaskMemoryScanner.RegionIdentifier]
//   - [IDvtVMUTaskMemoryScanner.ScanOverlay]
//   - [IDvtVMUTaskMemoryScanner.MallocEnumerationShouldFail]
//   - [IDvtVMUTaskMemoryScanner.SetMallocEnumerationShouldFail]
//   - [IDvtVMUTaskMemoryScanner.Regions]
//   - [IDvtVMUTaskMemoryScanner.Blocks]
//   - [IDvtVMUTaskMemoryScanner.AbandonedMarkingEnabled]
//   - [IDvtVMUTaskMemoryScanner.SetAbandonedMarkingEnabled]
//   - [IDvtVMUTaskMemoryScanner.RecordRuntimeMetadataChunkInfo]
//   - [IDvtVMUTaskMemoryScanner.SetRecordRuntimeMetadataChunkInfo]
//   - [IDvtVMUTaskMemoryScanner.ExactScanningEnabled]
//   - [IDvtVMUTaskMemoryScanner.SetExactScanningEnabled]
//   - [IDvtVMUTaskMemoryScanner.MaxInteriorOffset]
//   - [IDvtVMUTaskMemoryScanner.SetMaxInteriorOffset]
//   - [IDvtVMUTaskMemoryScanner.ScanningMask]
//   - [IDvtVMUTaskMemoryScanner.SetScanningMask]
//   - [IDvtVMUTaskMemoryScanner.DebugTimer]
//   - [IDvtVMUTaskMemoryScanner.SetDebugTimer]
//   - [IDvtVMUTaskMemoryScanner.ShowRawClassNames]
//   - [IDvtVMUTaskMemoryScanner.SetShowRawClassNames]
//   - [IDvtVMUTaskMemoryScanner.ObjectContentLevel]
//   - [IDvtVMUTaskMemoryScanner.SetObjectContentLevel]
//   - [IDvtVMUTaskMemoryScanner.NodeCount]
//   - [IDvtVMUTaskMemoryScanner.ZoneCount]
//   - [IDvtVMUTaskMemoryScanner.MallocNodeCount]
//   - [IDvtVMUTaskMemoryScanner.RealizedClasses]
//   - [IDvtVMUTaskMemoryScanner.Task]
//   - [IDvtVMUTaskMemoryScanner.VmuTask]
//   - [IDvtVMUTaskMemoryScanner.Pid]
//   - [IDvtVMUTaskMemoryScanner.Is64bit]
//   - [IDvtVMUTaskMemoryScanner.IsTranslatedByRosetta]
//   - [IDvtVMUTaskMemoryScanner.VmPageSize]
//   - [IDvtVMUTaskMemoryScanner.KernelPageSize]
//   - [IDvtVMUTaskMemoryScanner.HasClassInfosDerivedFromStackBacktraces]
//   - [IDvtVMUTaskMemoryScanner.RegionCount]
//   - [IDvtVMUTaskMemoryScanner.NodeNamespaceSize]
//   - [IDvtVMUTaskMemoryScanner.ProcessName]
//   - [IDvtVMUTaskMemoryScanner.ProcessDescriptionString]
//   - [IDvtVMUTaskMemoryScanner.ExecutablePath]
//   - [IDvtVMUTaskMemoryScanner.BinaryImagesDescription]
//   - [IDvtVMUTaskMemoryScanner.PhysicalFootprint]
//   - [IDvtVMUTaskMemoryScanner.PhysicalFootprintPeak]
//   - [IDvtVMUTaskMemoryScanner.Ledger]
//   - [IDvtVMUTaskMemoryScanner.IdleExitStatus]
//   - [IDvtVMUTaskMemoryScanner.Hash]
//   - [IDvtVMUTaskMemoryScanner.Superclass]
//   - [IDvtVMUTaskMemoryScanner.Description]
//   - [IDvtVMUTaskMemoryScanner.DebugDescription]
type IDvtVMUTaskMemoryScanner interface {
	objectivec.IObject

	// Topic: Methods

	UnmapAllRegions()
	_initWithTaskOptions(task uint32, options uint64) objectivec.IObject
	DoesTargetProcessHaveObjCPatches() bool
	MapDyldSharedCacheFromTargetWithRegions(regions objectivec.IObject)
	_suspend() bool
	DetachFromTask()
	Dealloc()
	_withReaderBlockForHeapEnumeration(enumeration unsafe.Pointer)
	_callRemoteMallocEnumeratorsErrorBlock(enumerators uint32, error_ []objectivec.IObject, block unsafe.Pointer) bool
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
	AddMallocNodesFromTaskWithError() (bool, error)
	AddMallocNodesFromTask()
	AddMallocNodes(nodes objectivec.IObject)
	AddAllNodesFromTaskWithError() (bool, error)
	_initializeRegionMallocBlockCounts()
	_sortAndClassifyBlocks()
	_identifyAllocations()
	SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress(address unsafe.Pointer, address2 unsafe.Pointer)
	_identifyObjCClassStructureBlocks()
	PrintRuntimeMetadataInfo()
	_findSwiftClassesInExclaveCore()
	_identifyObjectsUsingIsaPointers()
	_identifySwiftTypeNameCache()
	_untypedMallocBlockNodeReferencedFromAddress(address unsafe.Pointer) unsafe.Pointer
	_identifyXPCDictionaryStorageReferencedByBlock(block *uintptr)
	_identifyNonObjectsPointedToByTypedIvars()
	_identifyNonObjectsPointingToSwiftMetadata()
	_recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel(slabs uint64, range_ unsafe.Pointer, block uint64, block2 unsafe.Pointer, isa uint64, level uint32) objectivec.IObject
	_identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable()
	_identifySwiftAsyncTaskSlabs()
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
	_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa(isa uint64) unsafe.Pointer
	ValidateAddressRangeForSwiftRemoteMirrorAllowUnusedSplitLibs(mirror unsafe.Pointer, libs bool) unsafe.Pointer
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
	InitWithVMUTaskOptions(vmutask objectivec.IObject, options uint64) DvtVMUTaskMemoryScanner
	InitWithSelfTaskAndOptions(options uint64) DvtVMUTaskMemoryScanner
	InitWithTaskOptions(task uint32, options uint64) DvtVMUTaskMemoryScanner
	InitFullyWithTaskError(task uint32) (DvtVMUTaskMemoryScanner, error)
	InitWithTask(task uint32) DvtVMUTaskMemoryScanner
	SuspendTimeContinuous() uint64
	MemoryCache() IDvtVMUTaskMemoryCache
	ObjectIdentifier() IDvtVMUObjectIdentifier
	RegionIdentifier() IDvtVMUVMRegionIdentifier
	ScanOverlay() IDvtVMUScanOverlay
	MallocEnumerationShouldFail() bool
	SetMallocEnumerationShouldFail(value bool)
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
	Task() uint32
	VmuTask() IDvtVMUTask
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
func (d DvtVMUTaskMemoryScanner) Init() DvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[DvtVMUTaskMemoryScanner](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUTaskMemoryScanner) Autorelease() DvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[DvtVMUTaskMemoryScanner](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUTaskMemoryScanner creates a new DvtVMUTaskMemoryScanner instance.
func NewDvtVMUTaskMemoryScanner() DvtVMUTaskMemoryScanner {
	class := getDvtVMUTaskMemoryScannerClass()
	rv := objc.SendIfResponds[DvtVMUTaskMemoryScanner](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUTaskMemoryScannerFullyWithTaskError(task uint32) (DvtVMUTaskMemoryScanner, error) {
	var errorPtr objc.ID
	instance := getDvtVMUTaskMemoryScannerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initFullyWithTask:error:"), task, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DvtVMUTaskMemoryScanner{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUTaskMemoryScanner{}, objc.ErrInitFailed
	}
	return DvtVMUTaskMemoryScannerFromID(rv), nil
}

func NewDVT_VMUTaskMemoryScannerWithSelfTaskAndOptions(options uint64) DvtVMUTaskMemoryScanner {
	instance := getDvtVMUTaskMemoryScannerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSelfTaskAndOptions:"), options)
	return DvtVMUTaskMemoryScannerFromID(rv)
}

func NewDVT_VMUTaskMemoryScannerWithTask(task uint32) DvtVMUTaskMemoryScanner {
	instance := getDvtVMUTaskMemoryScannerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return DvtVMUTaskMemoryScannerFromID(rv)
}

func NewDVT_VMUTaskMemoryScannerWithTaskOptions(task uint32, options uint64) DvtVMUTaskMemoryScanner {
	instance := getDvtVMUTaskMemoryScannerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:options:"), task, options)
	return DvtVMUTaskMemoryScannerFromID(rv)
}

func NewDVT_VMUTaskMemoryScannerWithVMUTaskOptions(vmutask objectivec.IObject, options uint64) DvtVMUTaskMemoryScanner {
	instance := getDvtVMUTaskMemoryScannerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:options:"), vmutask, options)
	return DvtVMUTaskMemoryScannerFromID(rv)
}

func (d DvtVMUTaskMemoryScanner) UnmapAllRegions() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("unmapAllRegions"))
}
func (d DvtVMUTaskMemoryScanner) _initWithTaskOptions(task uint32, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_initWithTask:options:"), task, options)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) DoesTargetProcessHaveObjCPatches() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("doesTargetProcessHaveObjCPatches"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) MapDyldSharedCacheFromTargetWithRegions(regions objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mapDyldSharedCacheFromTargetWithRegions:"), regions)
}
func (d DvtVMUTaskMemoryScanner) _suspend() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_suspend"))
	return rv
}

// Suspend is an exported wrapper for the private method _suspend.
func (d DvtVMUTaskMemoryScanner) Suspend() (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_suspend")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_suspend"}
		return false, err
	}
	return d._suspend(), nil
}

// CanSuspend reports whether the receiver responds to the private selector _suspend.
func (d DvtVMUTaskMemoryScanner) CanSuspend() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_suspend"))
}
func (d DvtVMUTaskMemoryScanner) DetachFromTask() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("detachFromTask"))
}
func (d DvtVMUTaskMemoryScanner) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUTaskMemoryScanner) _withReaderBlockForHeapEnumeration(enumeration unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_withReaderBlockForHeapEnumeration:"), enumeration)
}

// WithReaderBlockForHeapEnumeration is an exported wrapper for the private method _withReaderBlockForHeapEnumeration.
func (d DvtVMUTaskMemoryScanner) WithReaderBlockForHeapEnumeration(enumeration unsafe.Pointer) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_withReaderBlockForHeapEnumeration:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_withReaderBlockForHeapEnumeration:"}
		return err
	}
	d._withReaderBlockForHeapEnumeration(enumeration)
	return nil
}

// CanWithReaderBlockForHeapEnumeration reports whether the receiver responds to the private selector _withReaderBlockForHeapEnumeration:.
func (d DvtVMUTaskMemoryScanner) CanWithReaderBlockForHeapEnumeration() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_withReaderBlockForHeapEnumeration:"))
}
func (d DvtVMUTaskMemoryScanner) _callRemoteMallocEnumeratorsErrorBlock(enumerators uint32, error_ []objectivec.IObject, block unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_callRemoteMallocEnumerators:error:block:"), enumerators, objectivec.IObjectSliceToNSArray(error_), block)
	return rv
}

// CallRemoteMallocEnumeratorsErrorBlock is an exported wrapper for the private method _callRemoteMallocEnumeratorsErrorBlock.
func (d DvtVMUTaskMemoryScanner) CallRemoteMallocEnumeratorsErrorBlock(enumerators uint32, error_ []objectivec.IObject, block unsafe.Pointer) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_callRemoteMallocEnumerators:error:block:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_callRemoteMallocEnumerators:error:block:"}
		return false, err
	}
	return d._callRemoteMallocEnumeratorsErrorBlock(enumerators, error_, block), nil
}

// CanCallRemoteMallocEnumeratorsErrorBlock reports whether the receiver responds to the private selector _callRemoteMallocEnumerators:error:block:.
func (d DvtVMUTaskMemoryScanner) CanCallRemoteMallocEnumeratorsErrorBlock() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_callRemoteMallocEnumerators:error:block:"))
}
func (d DvtVMUTaskMemoryScanner) _destroyLinearClassInfos() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_destroyLinearClassInfos"))
}

// DestroyLinearClassInfos is an exported wrapper for the private method _destroyLinearClassInfos.
func (d DvtVMUTaskMemoryScanner) DestroyLinearClassInfos() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_destroyLinearClassInfos")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_destroyLinearClassInfos"}
		return err
	}
	d._destroyLinearClassInfos()
	return nil
}

// CanDestroyLinearClassInfos reports whether the receiver responds to the private selector _destroyLinearClassInfos.
func (d DvtVMUTaskMemoryScanner) CanDestroyLinearClassInfos() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_destroyLinearClassInfos"))
}
func (d DvtVMUTaskMemoryScanner) _indexForClassInfo(info objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_indexForClassInfo:"), info)
	return rv
}

// IndexForClassInfo is an exported wrapper for the private method _indexForClassInfo.
func (d DvtVMUTaskMemoryScanner) IndexForClassInfo(info objectivec.IObject) (uint32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_indexForClassInfo:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_indexForClassInfo:"}
		return 0, err
	}
	return d._indexForClassInfo(info), nil
}

// CanIndexForClassInfo reports whether the receiver responds to the private selector _indexForClassInfo:.
func (d DvtVMUTaskMemoryScanner) CanIndexForClassInfo() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_indexForClassInfo:"))
}
func (d DvtVMUTaskMemoryScanner) _cachedVariantForGenericInfoVariantKey(info objectivec.IObject, key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_cachedVariantForGenericInfo:variantKey:"), info, key)
	return objectivec.Object{ID: rv}
}

// CachedVariantForGenericInfoVariantKey is an exported wrapper for the private method _cachedVariantForGenericInfoVariantKey.
func (d DvtVMUTaskMemoryScanner) CachedVariantForGenericInfoVariantKey(info objectivec.IObject, key uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_cachedVariantForGenericInfo:variantKey:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_cachedVariantForGenericInfo:variantKey:"}
		return nil, err
	}
	return d._cachedVariantForGenericInfoVariantKey(info, key), nil
}

// CanCachedVariantForGenericInfoVariantKey reports whether the receiver responds to the private selector _cachedVariantForGenericInfo:variantKey:.
func (d DvtVMUTaskMemoryScanner) CanCachedVariantForGenericInfoVariantKey() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_cachedVariantForGenericInfo:variantKey:"))
}
func (d DvtVMUTaskMemoryScanner) _registerVariantForGenericInfoVariantKey(variant objectivec.IObject, info objectivec.IObject, key uint64) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_registerVariant:forGenericInfo:variantKey:"), variant, info, key)
}

// RegisterVariantForGenericInfoVariantKey is an exported wrapper for the private method _registerVariantForGenericInfoVariantKey.
func (d DvtVMUTaskMemoryScanner) RegisterVariantForGenericInfoVariantKey(variant objectivec.IObject, info objectivec.IObject, key uint64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_registerVariant:forGenericInfo:variantKey:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_registerVariant:forGenericInfo:variantKey:"}
		return err
	}
	d._registerVariantForGenericInfoVariantKey(variant, info, key)
	return nil
}

// CanRegisterVariantForGenericInfoVariantKey reports whether the receiver responds to the private selector _registerVariant:forGenericInfo:variantKey:.
func (d DvtVMUTaskMemoryScanner) CanRegisterVariantForGenericInfoVariantKey() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_registerVariant:forGenericInfo:variantKey:"))
}
func (d DvtVMUTaskMemoryScanner) _updateLinearClassInfos() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_updateLinearClassInfos"))
}

// UpdateLinearClassInfos is an exported wrapper for the private method _updateLinearClassInfos.
func (d DvtVMUTaskMemoryScanner) UpdateLinearClassInfos() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_updateLinearClassInfos")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateLinearClassInfos"}
		return err
	}
	d._updateLinearClassInfos()
	return nil
}

// CanUpdateLinearClassInfos reports whether the receiver responds to the private selector _updateLinearClassInfos.
func (d DvtVMUTaskMemoryScanner) CanUpdateLinearClassInfos() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_updateLinearClassInfos"))
}
func (d DvtVMUTaskMemoryScanner) _addThreadNodesFromTask() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_addThreadNodesFromTask"))
}

// AddThreadNodesFromTask is an exported wrapper for the private method _addThreadNodesFromTask.
func (d DvtVMUTaskMemoryScanner) AddThreadNodesFromTask() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_addThreadNodesFromTask")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addThreadNodesFromTask"}
		return err
	}
	d._addThreadNodesFromTask()
	return nil
}

// CanAddThreadNodesFromTask reports whether the receiver responds to the private selector _addThreadNodesFromTask.
func (d DvtVMUTaskMemoryScanner) CanAddThreadNodesFromTask() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_addThreadNodesFromTask"))
}
func (d DvtVMUTaskMemoryScanner) _addSpecialNodesFromTask() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_addSpecialNodesFromTask"))
}

// AddSpecialNodesFromTask is an exported wrapper for the private method _addSpecialNodesFromTask.
func (d DvtVMUTaskMemoryScanner) AddSpecialNodesFromTask() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_addSpecialNodesFromTask")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addSpecialNodesFromTask"}
		return err
	}
	d._addSpecialNodesFromTask()
	return nil
}

// CanAddSpecialNodesFromTask reports whether the receiver responds to the private selector _addSpecialNodesFromTask.
func (d DvtVMUTaskMemoryScanner) CanAddSpecialNodesFromTask() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_addSpecialNodesFromTask"))
}
func (d DvtVMUTaskMemoryScanner) _lengthOfMappedFileOfRegion(region objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("_lengthOfMappedFileOfRegion:"), region)
	return rv
}

// LengthOfMappedFileOfRegion is an exported wrapper for the private method _lengthOfMappedFileOfRegion.
func (d DvtVMUTaskMemoryScanner) LengthOfMappedFileOfRegion(region objectivec.IObject) (uint64, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_lengthOfMappedFileOfRegion:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_lengthOfMappedFileOfRegion:"}
		return 0, err
	}
	return d._lengthOfMappedFileOfRegion(region), nil
}

// CanLengthOfMappedFileOfRegion reports whether the receiver responds to the private selector _lengthOfMappedFileOfRegion:.
func (d DvtVMUTaskMemoryScanner) CanLengthOfMappedFileOfRegion() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_lengthOfMappedFileOfRegion:"))
}
func (d DvtVMUTaskMemoryScanner) _shortenScannableRangeOfMappedFile(file uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_shortenScannableRangeOfMappedFile:"), file)
}

// ShortenScannableRangeOfMappedFile is an exported wrapper for the private method _shortenScannableRangeOfMappedFile.
func (d DvtVMUTaskMemoryScanner) ShortenScannableRangeOfMappedFile(file uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_shortenScannableRangeOfMappedFile:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_shortenScannableRangeOfMappedFile:"}
		return err
	}
	d._shortenScannableRangeOfMappedFile(file)
	return nil
}

// CanShortenScannableRangeOfMappedFile reports whether the receiver responds to the private selector _shortenScannableRangeOfMappedFile:.
func (d DvtVMUTaskMemoryScanner) CanShortenScannableRangeOfMappedFile() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_shortenScannableRangeOfMappedFile:"))
}
func (d DvtVMUTaskMemoryScanner) AddRootNodesFromTaskWithError() (bool, error) {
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
func (d DvtVMUTaskMemoryScanner) AddRootNodesFromTask() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addRootNodesFromTask"))
}
func (d DvtVMUTaskMemoryScanner) _readonlyRegionRanges() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_readonlyRegionRanges"))
	return objectivec.Object{ID: rv}
}

// ReadonlyRegionRanges is an exported wrapper for the private method _readonlyRegionRanges.
func (d DvtVMUTaskMemoryScanner) ReadonlyRegionRanges() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_readonlyRegionRanges")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_readonlyRegionRanges"}
		return nil, err
	}
	return d._readonlyRegionRanges(), nil
}

// CanReadonlyRegionRanges reports whether the receiver responds to the private selector _readonlyRegionRanges.
func (d DvtVMUTaskMemoryScanner) CanReadonlyRegionRanges() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_readonlyRegionRanges"))
}
func (d DvtVMUTaskMemoryScanner) _sortBlocks() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_sortBlocks"))
}

// SortBlocks is an exported wrapper for the private method _sortBlocks.
func (d DvtVMUTaskMemoryScanner) SortBlocks() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_sortBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sortBlocks"}
		return err
	}
	d._sortBlocks()
	return nil
}

// CanSortBlocks reports whether the receiver responds to the private selector _sortBlocks.
func (d DvtVMUTaskMemoryScanner) CanSortBlocks() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_sortBlocks"))
}
func (d DvtVMUTaskMemoryScanner) AddMallocNodesFromTaskWithError() (bool, error) {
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
func (d DvtVMUTaskMemoryScanner) AddMallocNodesFromTask() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addMallocNodesFromTask"))
}
func (d DvtVMUTaskMemoryScanner) AddMallocNodes(nodes objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addMallocNodes:"), nodes)
}
func (d DvtVMUTaskMemoryScanner) AddAllNodesFromTaskWithError() (bool, error) {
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
func (d DvtVMUTaskMemoryScanner) _initializeRegionMallocBlockCounts() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_initializeRegionMallocBlockCounts"))
}

// InitializeRegionMallocBlockCounts is an exported wrapper for the private method _initializeRegionMallocBlockCounts.
func (d DvtVMUTaskMemoryScanner) InitializeRegionMallocBlockCounts() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_initializeRegionMallocBlockCounts")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initializeRegionMallocBlockCounts"}
		return err
	}
	d._initializeRegionMallocBlockCounts()
	return nil
}

// CanInitializeRegionMallocBlockCounts reports whether the receiver responds to the private selector _initializeRegionMallocBlockCounts.
func (d DvtVMUTaskMemoryScanner) CanInitializeRegionMallocBlockCounts() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_initializeRegionMallocBlockCounts"))
}
func (d DvtVMUTaskMemoryScanner) _sortAndClassifyBlocks() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_sortAndClassifyBlocks"))
}

// SortAndClassifyBlocks is an exported wrapper for the private method _sortAndClassifyBlocks.
func (d DvtVMUTaskMemoryScanner) SortAndClassifyBlocks() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_sortAndClassifyBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sortAndClassifyBlocks"}
		return err
	}
	d._sortAndClassifyBlocks()
	return nil
}

// CanSortAndClassifyBlocks reports whether the receiver responds to the private selector _sortAndClassifyBlocks.
func (d DvtVMUTaskMemoryScanner) CanSortAndClassifyBlocks() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_sortAndClassifyBlocks"))
}
func (d DvtVMUTaskMemoryScanner) _identifyAllocations() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_identifyAllocations"))
}

// IdentifyAllocations is an exported wrapper for the private method _identifyAllocations.
func (d DvtVMUTaskMemoryScanner) IdentifyAllocations() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_identifyAllocations")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyAllocations"}
		return err
	}
	d._identifyAllocations()
	return nil
}

// CanIdentifyAllocations reports whether the receiver responds to the private selector _identifyAllocations.
func (d DvtVMUTaskMemoryScanner) CanIdentifyAllocations() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_identifyAllocations"))
}
func (d DvtVMUTaskMemoryScanner) SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress(address unsafe.Pointer, address2 unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setClassStructureFieldScanValueAtSourceAddress:toCorrectedAddress:"), address, address2)
}
func (d DvtVMUTaskMemoryScanner) _identifyObjCClassStructureBlocks() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_identifyObjCClassStructureBlocks"))
}

// IdentifyObjCClassStructureBlocks is an exported wrapper for the private method _identifyObjCClassStructureBlocks.
func (d DvtVMUTaskMemoryScanner) IdentifyObjCClassStructureBlocks() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_identifyObjCClassStructureBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyObjCClassStructureBlocks"}
		return err
	}
	d._identifyObjCClassStructureBlocks()
	return nil
}

// CanIdentifyObjCClassStructureBlocks reports whether the receiver responds to the private selector _identifyObjCClassStructureBlocks.
func (d DvtVMUTaskMemoryScanner) CanIdentifyObjCClassStructureBlocks() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_identifyObjCClassStructureBlocks"))
}
func (d DvtVMUTaskMemoryScanner) PrintRuntimeMetadataInfo() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("printRuntimeMetadataInfo"))
}
func (d DvtVMUTaskMemoryScanner) _findSwiftClassesInExclaveCore() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_findSwiftClassesInExclaveCore"))
}

// FindSwiftClassesInExclaveCore is an exported wrapper for the private method _findSwiftClassesInExclaveCore.
func (d DvtVMUTaskMemoryScanner) FindSwiftClassesInExclaveCore() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_findSwiftClassesInExclaveCore")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_findSwiftClassesInExclaveCore"}
		return err
	}
	d._findSwiftClassesInExclaveCore()
	return nil
}

// CanFindSwiftClassesInExclaveCore reports whether the receiver responds to the private selector _findSwiftClassesInExclaveCore.
func (d DvtVMUTaskMemoryScanner) CanFindSwiftClassesInExclaveCore() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_findSwiftClassesInExclaveCore"))
}
func (d DvtVMUTaskMemoryScanner) _identifyObjectsUsingIsaPointers() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_identifyObjectsUsingIsaPointers"))
}

// IdentifyObjectsUsingIsaPointers is an exported wrapper for the private method _identifyObjectsUsingIsaPointers.
func (d DvtVMUTaskMemoryScanner) IdentifyObjectsUsingIsaPointers() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_identifyObjectsUsingIsaPointers")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyObjectsUsingIsaPointers"}
		return err
	}
	d._identifyObjectsUsingIsaPointers()
	return nil
}

// CanIdentifyObjectsUsingIsaPointers reports whether the receiver responds to the private selector _identifyObjectsUsingIsaPointers.
func (d DvtVMUTaskMemoryScanner) CanIdentifyObjectsUsingIsaPointers() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_identifyObjectsUsingIsaPointers"))
}
func (d DvtVMUTaskMemoryScanner) _identifySwiftTypeNameCache() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_identifySwiftTypeNameCache"))
}

// IdentifySwiftTypeNameCache is an exported wrapper for the private method _identifySwiftTypeNameCache.
func (d DvtVMUTaskMemoryScanner) IdentifySwiftTypeNameCache() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_identifySwiftTypeNameCache")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifySwiftTypeNameCache"}
		return err
	}
	d._identifySwiftTypeNameCache()
	return nil
}

// CanIdentifySwiftTypeNameCache reports whether the receiver responds to the private selector _identifySwiftTypeNameCache.
func (d DvtVMUTaskMemoryScanner) CanIdentifySwiftTypeNameCache() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_identifySwiftTypeNameCache"))
}
func (d DvtVMUTaskMemoryScanner) _untypedMallocBlockNodeReferencedFromAddress(address unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("_untypedMallocBlockNodeReferencedFromAddress:"), address)
	return rv
}

// UntypedMallocBlockNodeReferencedFromAddress is an exported wrapper for the private method _untypedMallocBlockNodeReferencedFromAddress.
func (d DvtVMUTaskMemoryScanner) UntypedMallocBlockNodeReferencedFromAddress(address unsafe.Pointer) (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_untypedMallocBlockNodeReferencedFromAddress:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_untypedMallocBlockNodeReferencedFromAddress:"}
		return nil, err
	}
	return d._untypedMallocBlockNodeReferencedFromAddress(address), nil
}

// CanUntypedMallocBlockNodeReferencedFromAddress reports whether the receiver responds to the private selector _untypedMallocBlockNodeReferencedFromAddress:.
func (d DvtVMUTaskMemoryScanner) CanUntypedMallocBlockNodeReferencedFromAddress() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_untypedMallocBlockNodeReferencedFromAddress:"))
}
func (d DvtVMUTaskMemoryScanner) _identifyXPCDictionaryStorageReferencedByBlock(block *uintptr) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_identifyXPCDictionaryStorageReferencedByBlock:"), block)
}

// IdentifyXPCDictionaryStorageReferencedByBlock is an exported wrapper for the private method _identifyXPCDictionaryStorageReferencedByBlock.
func (d DvtVMUTaskMemoryScanner) IdentifyXPCDictionaryStorageReferencedByBlock(block *uintptr) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_identifyXPCDictionaryStorageReferencedByBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyXPCDictionaryStorageReferencedByBlock:"}
		return err
	}
	d._identifyXPCDictionaryStorageReferencedByBlock(block)
	return nil
}

// CanIdentifyXPCDictionaryStorageReferencedByBlock reports whether the receiver responds to the private selector _identifyXPCDictionaryStorageReferencedByBlock:.
func (d DvtVMUTaskMemoryScanner) CanIdentifyXPCDictionaryStorageReferencedByBlock() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_identifyXPCDictionaryStorageReferencedByBlock:"))
}
func (d DvtVMUTaskMemoryScanner) _identifyNonObjectsPointedToByTypedIvars() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_identifyNonObjectsPointedToByTypedIvars"))
}

// IdentifyNonObjectsPointedToByTypedIvars is an exported wrapper for the private method _identifyNonObjectsPointedToByTypedIvars.
func (d DvtVMUTaskMemoryScanner) IdentifyNonObjectsPointedToByTypedIvars() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_identifyNonObjectsPointedToByTypedIvars")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyNonObjectsPointedToByTypedIvars"}
		return err
	}
	d._identifyNonObjectsPointedToByTypedIvars()
	return nil
}

// CanIdentifyNonObjectsPointedToByTypedIvars reports whether the receiver responds to the private selector _identifyNonObjectsPointedToByTypedIvars.
func (d DvtVMUTaskMemoryScanner) CanIdentifyNonObjectsPointedToByTypedIvars() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_identifyNonObjectsPointedToByTypedIvars"))
}
func (d DvtVMUTaskMemoryScanner) _identifyNonObjectsPointingToSwiftMetadata() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_identifyNonObjectsPointingToSwiftMetadata"))
}

// IdentifyNonObjectsPointingToSwiftMetadata is an exported wrapper for the private method _identifyNonObjectsPointingToSwiftMetadata.
func (d DvtVMUTaskMemoryScanner) IdentifyNonObjectsPointingToSwiftMetadata() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_identifyNonObjectsPointingToSwiftMetadata")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyNonObjectsPointingToSwiftMetadata"}
		return err
	}
	d._identifyNonObjectsPointingToSwiftMetadata()
	return nil
}

// CanIdentifyNonObjectsPointingToSwiftMetadata reports whether the receiver responds to the private selector _identifyNonObjectsPointingToSwiftMetadata.
func (d DvtVMUTaskMemoryScanner) CanIdentifyNonObjectsPointingToSwiftMetadata() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_identifyNonObjectsPointingToSwiftMetadata"))
}
func (d DvtVMUTaskMemoryScanner) _recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel(slabs uint64, range_ unsafe.Pointer, block uint64, block2 unsafe.Pointer, isa uint64, level uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_recursivelyIdentifySwiftAsyncTaskSlabs:containerRange:remoteBlock:mappedBlock:asyncTaskSlabMetadataIsa:nestingLevel:"), slabs, range_, block, block2, isa, level)
	return objectivec.Object{ID: rv}
}

// RecursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel is an exported wrapper for the private method _recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel.
func (d DvtVMUTaskMemoryScanner) RecursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel(slabs uint64, range_ unsafe.Pointer, block uint64, block2 unsafe.Pointer, isa uint64, level uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_recursivelyIdentifySwiftAsyncTaskSlabs:containerRange:remoteBlock:mappedBlock:asyncTaskSlabMetadataIsa:nestingLevel:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_recursivelyIdentifySwiftAsyncTaskSlabs:containerRange:remoteBlock:mappedBlock:asyncTaskSlabMetadataIsa:nestingLevel:"}
		return nil, err
	}
	return d._recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel(slabs, range_, block, block2, isa, level), nil
}

// CanRecursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel reports whether the receiver responds to the private selector _recursivelyIdentifySwiftAsyncTaskSlabs:containerRange:remoteBlock:mappedBlock:asyncTaskSlabMetadataIsa:nestingLevel:.
func (d DvtVMUTaskMemoryScanner) CanRecursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_recursivelyIdentifySwiftAsyncTaskSlabs:containerRange:remoteBlock:mappedBlock:asyncTaskSlabMetadataIsa:nestingLevel:"))
}
func (d DvtVMUTaskMemoryScanner) _identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable"))
}

// IdentifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable is an exported wrapper for the private method _identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable.
func (d DvtVMUTaskMemoryScanner) IdentifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable"}
		return err
	}
	d._identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable()
	return nil
}

// CanIdentifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable reports whether the receiver responds to the private selector _identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable.
func (d DvtVMUTaskMemoryScanner) CanIdentifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable"))
}
func (d DvtVMUTaskMemoryScanner) _identifySwiftAsyncTaskSlabs() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_identifySwiftAsyncTaskSlabs"))
}

// IdentifySwiftAsyncTaskSlabs is an exported wrapper for the private method _identifySwiftAsyncTaskSlabs.
func (d DvtVMUTaskMemoryScanner) IdentifySwiftAsyncTaskSlabs() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_identifySwiftAsyncTaskSlabs")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifySwiftAsyncTaskSlabs"}
		return err
	}
	d._identifySwiftAsyncTaskSlabs()
	return nil
}

// CanIdentifySwiftAsyncTaskSlabs reports whether the receiver responds to the private selector _identifySwiftAsyncTaskSlabs.
func (d DvtVMUTaskMemoryScanner) CanIdentifySwiftAsyncTaskSlabs() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_identifySwiftAsyncTaskSlabs"))
}
func (d DvtVMUTaskMemoryScanner) _identifyNonObjectsUsingStackBacktrace() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_identifyNonObjectsUsingStackBacktrace"))
}

// IdentifyNonObjectsUsingStackBacktrace is an exported wrapper for the private method _identifyNonObjectsUsingStackBacktrace.
func (d DvtVMUTaskMemoryScanner) IdentifyNonObjectsUsingStackBacktrace() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_identifyNonObjectsUsingStackBacktrace")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyNonObjectsUsingStackBacktrace"}
		return err
	}
	d._identifyNonObjectsUsingStackBacktrace()
	return nil
}

// CanIdentifyNonObjectsUsingStackBacktrace reports whether the receiver responds to the private selector _identifyNonObjectsUsingStackBacktrace.
func (d DvtVMUTaskMemoryScanner) CanIdentifyNonObjectsUsingStackBacktrace() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_identifyNonObjectsUsingStackBacktrace"))
}
func (d DvtVMUTaskMemoryScanner) _findMarkedAbandonedBlocks() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_findMarkedAbandonedBlocks"))
}

// FindMarkedAbandonedBlocks is an exported wrapper for the private method _findMarkedAbandonedBlocks.
func (d DvtVMUTaskMemoryScanner) FindMarkedAbandonedBlocks() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_findMarkedAbandonedBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_findMarkedAbandonedBlocks"}
		return err
	}
	d._findMarkedAbandonedBlocks()
	return nil
}

// CanFindMarkedAbandonedBlocks reports whether the receiver responds to the private selector _findMarkedAbandonedBlocks.
func (d DvtVMUTaskMemoryScanner) CanFindMarkedAbandonedBlocks() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_findMarkedAbandonedBlocks"))
}
func (d DvtVMUTaskMemoryScanner) RefineTypesWithOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("refineTypesWithOverlay:"), overlay)
}
func (d DvtVMUTaskMemoryScanner) ApplyTypeOverlayToMutableInfo(info objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("applyTypeOverlayToMutableInfo:"), info)
}
func (d DvtVMUTaskMemoryScanner) _buildRegionFirstBlockIndexOnPageArrays() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_buildRegionFirstBlockIndexOnPageArrays"))
}

// BuildRegionFirstBlockIndexOnPageArrays is an exported wrapper for the private method _buildRegionFirstBlockIndexOnPageArrays.
func (d DvtVMUTaskMemoryScanner) BuildRegionFirstBlockIndexOnPageArrays() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_buildRegionFirstBlockIndexOnPageArrays")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_buildRegionFirstBlockIndexOnPageArrays"}
		return err
	}
	d._buildRegionFirstBlockIndexOnPageArrays()
	return nil
}

// CanBuildRegionFirstBlockIndexOnPageArrays reports whether the receiver responds to the private selector _buildRegionFirstBlockIndexOnPageArrays.
func (d DvtVMUTaskMemoryScanner) CanBuildRegionFirstBlockIndexOnPageArrays() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_buildRegionFirstBlockIndexOnPageArrays"))
}
func (d DvtVMUTaskMemoryScanner) GetCachedScanInfoForClassWithIsaClassInfoScanCaches(isa uint32, info objectivec.IObject, caches *uintptr) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("getCachedScanInfoForClassWithIsa:classInfo:scanCaches:"), isa, info, caches)
	return rv
}
func (d DvtVMUTaskMemoryScanner) _withOrderedNodeMapper(mapper unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_withOrderedNodeMapper:"), mapper)
}

// WithOrderedNodeMapper is an exported wrapper for the private method _withOrderedNodeMapper.
func (d DvtVMUTaskMemoryScanner) WithOrderedNodeMapper(mapper unsafe.Pointer) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_withOrderedNodeMapper:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_withOrderedNodeMapper:"}
		return err
	}
	d._withOrderedNodeMapper(mapper)
	return nil
}

// CanWithOrderedNodeMapper reports whether the receiver responds to the private selector _withOrderedNodeMapper:.
func (d DvtVMUTaskMemoryScanner) CanWithOrderedNodeMapper() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_withOrderedNodeMapper:"))
}
func (d DvtVMUTaskMemoryScanner) ScanNodesWithReferenceRecorder(recorder unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("scanNodesWithReferenceRecorder:"), recorder)
}
func (d DvtVMUTaskMemoryScanner) _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:"), unsafe.Pointer(nodes), count, recorder)
	return rv
}

// RemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder is an exported wrapper for the private method _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder.
func (d DvtVMUTaskMemoryScanner) RemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder unsafe.Pointer) (uint32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:"}
		return 0, err
	}
	return d._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes, count, recorder), nil
}

// CanRemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder reports whether the receiver responds to the private selector _removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:.
func (d DvtVMUTaskMemoryScanner) CanRemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:"))
}
func (d DvtVMUTaskMemoryScanner) ProcessSnapshotGraphWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processSnapshotGraphWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) ProcessSnapshotGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processSnapshotGraph"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) NodeDetails(details uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("nodeDetails:"), details)
	return rv
}
func (d DvtVMUTaskMemoryScanner) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) VmuVMRegionForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuVMRegionForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) ZoneNameForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("zoneNameForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) ZoneNameForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("zoneNameForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) HasLabelsForNodes() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasLabelsForNodes"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) LabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) ShortLabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("shortLabelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) WithContentForNodeBlock(node uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("withContentForNode:block:"), node, block)
}
func (d DvtVMUTaskMemoryScanner) ClassInfoForObjectAtAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForObjectAtAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) _rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa(isa uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:"), isa)
	return rv
}

// RangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa is an exported wrapper for the private method _rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa.
func (d DvtVMUTaskMemoryScanner) RangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa(isa uint64) (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:"}
		return nil, err
	}
	return d._rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa(isa), nil
}

// CanRangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa reports whether the receiver responds to the private selector _rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:.
func (d DvtVMUTaskMemoryScanner) CanRangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:"))
}
func (d DvtVMUTaskMemoryScanner) ValidateAddressRangeForSwiftRemoteMirrorAllowUnusedSplitLibs(mirror unsafe.Pointer, libs bool) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("validateAddressRangeForSwiftRemoteMirror:allowUnusedSplitLibs:"), mirror, libs)
	return rv
}
func (d DvtVMUTaskMemoryScanner) AddressIsInDataSegment(segment uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("addressIsInDataSegment:"), segment)
	return rv
}
func (d DvtVMUTaskMemoryScanner) ClearCrashReporterInfoForMappedFileRegion() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("clearCrashReporterInfoForMappedFileRegion"))
}
func (d DvtVMUTaskMemoryScanner) EnumerateNodesWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateNodesWithBlock:"), block)
	return rv
}
func (d DvtVMUTaskMemoryScanner) EnumerateObjectsWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateObjectsWithBlock:"), block)
	return rv
}
func (d DvtVMUTaskMemoryScanner) EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateMarkedObjects:withBlock:"), objects, block)
	return rv
}
func (d DvtVMUTaskMemoryScanner) EnumerateRegionsWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateRegionsWithBlock:"), block)
	return rv
}
func (d DvtVMUTaskMemoryScanner) EnumerateReferencesWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateReferencesWithBlock:"), block)
	return rv
}
func (d DvtVMUTaskMemoryScanner) NodeForAddress(address uint64) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeForAddress:"), address)
	return rv
}
func (d DvtVMUTaskMemoryScanner) _nodeForAddressCheckMaxInteriorOffset(address uint64, offset bool) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_nodeForAddress:checkMaxInteriorOffset:"), address, offset)
	return rv
}

// NodeForAddressCheckMaxInteriorOffset is an exported wrapper for the private method _nodeForAddressCheckMaxInteriorOffset.
func (d DvtVMUTaskMemoryScanner) NodeForAddressCheckMaxInteriorOffset(address uint64, offset bool) (uint32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_nodeForAddress:checkMaxInteriorOffset:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_nodeForAddress:checkMaxInteriorOffset:"}
		return 0, err
	}
	return d._nodeForAddressCheckMaxInteriorOffset(address, offset), nil
}

// CanNodeForAddressCheckMaxInteriorOffset reports whether the receiver responds to the private selector _nodeForAddress:checkMaxInteriorOffset:.
func (d DvtVMUTaskMemoryScanner) CanNodeForAddressCheckMaxInteriorOffset() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_nodeForAddress:checkMaxInteriorOffset:"))
}
func (d DvtVMUTaskMemoryScanner) CopyUserMarked() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("copyUserMarked"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("ledgerValueForKey:keyExists:"), key, exists)
	return rv
}
func (d DvtVMUTaskMemoryScanner) SetNodeScanningLogger(logger unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setNodeScanningLogger:"), logger)
}
func (d DvtVMUTaskMemoryScanner) SetReferenceScanningLogger(logger unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setReferenceScanningLogger:"), logger)
}
func (d DvtVMUTaskMemoryScanner) InitWithVMUTaskOptions(vmutask objectivec.IObject, options uint64) DvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[DvtVMUTaskMemoryScanner](d.ID, objc.Sel("initWithVMUTask:options:"), vmutask, options)
	return rv
}
func (d DvtVMUTaskMemoryScanner) InitWithSelfTaskAndOptions(options uint64) DvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[DvtVMUTaskMemoryScanner](d.ID, objc.Sel("initWithSelfTaskAndOptions:"), options)
	return rv
}
func (d DvtVMUTaskMemoryScanner) InitWithTaskOptions(task uint32, options uint64) DvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[DvtVMUTaskMemoryScanner](d.ID, objc.Sel("initWithTask:options:"), task, options)
	return rv
}
func (d DvtVMUTaskMemoryScanner) InitFullyWithTaskError(task uint32) (DvtVMUTaskMemoryScanner, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](d.ID, objc.Sel("initFullyWithTask:error:"), task, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(DvtVMUTaskMemoryScanner), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUTaskMemoryScannerFromID(rv), nil

}
func (d DvtVMUTaskMemoryScanner) InitWithTask(task uint32) DvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[DvtVMUTaskMemoryScanner](d.ID, objc.Sel("initWithTask:"), task)
	return rv
}

func (d DvtVMUTaskMemoryScanner) SuspendTimeContinuous() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("suspendTimeContinuous"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) MemoryCache() IDvtVMUTaskMemoryCache {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("memoryCache"))
	return DvtVMUTaskMemoryCacheFromID(objc.ID(rv))
}
func (d DvtVMUTaskMemoryScanner) ObjectIdentifier() IDvtVMUObjectIdentifier {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("objectIdentifier"))
	return DvtVMUObjectIdentifierFromID(objc.ID(rv))
}
func (d DvtVMUTaskMemoryScanner) RegionIdentifier() IDvtVMUVMRegionIdentifier {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("regionIdentifier"))
	return DvtVMUVMRegionIdentifierFromID(objc.ID(rv))
}
func (d DvtVMUTaskMemoryScanner) ScanOverlay() IDvtVMUScanOverlay {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("scanOverlay"))
	return DvtVMUScanOverlayFromID(objc.ID(rv))
}
func (d DvtVMUTaskMemoryScanner) MallocEnumerationShouldFail() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("mallocEnumerationShouldFail"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) SetMallocEnumerationShouldFail(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMallocEnumerationShouldFail:"), value)
}
func (d DvtVMUTaskMemoryScanner) Regions() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("regions"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) Blocks() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("blocks"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) AbandonedMarkingEnabled() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("abandonedMarkingEnabled"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) SetAbandonedMarkingEnabled(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAbandonedMarkingEnabled:"), value)
}
func (d DvtVMUTaskMemoryScanner) RecordRuntimeMetadataChunkInfo() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("recordRuntimeMetadataChunkInfo"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) SetRecordRuntimeMetadataChunkInfo(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRecordRuntimeMetadataChunkInfo:"), value)
}
func (d DvtVMUTaskMemoryScanner) ExactScanningEnabled() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("exactScanningEnabled"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) SetExactScanningEnabled(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setExactScanningEnabled:"), value)
}
func (d DvtVMUTaskMemoryScanner) MaxInteriorOffset() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("maxInteriorOffset"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) SetMaxInteriorOffset(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMaxInteriorOffset:"), value)
}
func (d DvtVMUTaskMemoryScanner) ScanningMask() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("scanningMask"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) SetScanningMask(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setScanningMask:"), value)
}
func (d DvtVMUTaskMemoryScanner) DebugTimer() IDvtVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugTimer"))
	return DvtVMUDebugTimerFromID(objc.ID(rv))
}
func (d DvtVMUTaskMemoryScanner) SetDebugTimer(value IDvtVMUDebugTimer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDebugTimer:"), value)
}
func (d DvtVMUTaskMemoryScanner) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (d DvtVMUTaskMemoryScanner) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (d DvtVMUTaskMemoryScanner) NodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeCount"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) ZoneCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("zoneCount"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) MallocNodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("mallocNodeCount"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) RealizedClasses() IDvtVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("realizedClasses"))
	return DvtVMUClassInfoMapFromID(objc.ID(rv))
}
func (d DvtVMUTaskMemoryScanner) Task() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("task"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) VmuTask() IDvtVMUTask {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuTask"))
	return DvtVMUTaskFromID(objc.ID(rv))
}
func (d DvtVMUTaskMemoryScanner) Pid() int {
	rv := objc.SendIfResponds[int](d.ID, objc.Sel("pid"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) Is64bit() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("is64bit"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) IsTranslatedByRosetta() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isTranslatedByRosetta"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) VmPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("vmPageSize"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) KernelPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("kernelPageSize"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) HasClassInfosDerivedFromStackBacktraces() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasClassInfosDerivedFromStackBacktraces"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) RegionCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("regionCount"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) NodeNamespaceSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeNamespaceSize"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUTaskMemoryScanner) ProcessDescriptionString() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processDescriptionString"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUTaskMemoryScanner) ExecutablePath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("executablePath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUTaskMemoryScanner) BinaryImagesDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryImagesDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUTaskMemoryScanner) PhysicalFootprint() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("physicalFootprint"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) PhysicalFootprintPeak() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("physicalFootprintPeak"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) Ledger() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ledger"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DvtVMUTaskMemoryScanner) IdleExitStatus() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("idleExitStatus"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](d.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (d DvtVMUTaskMemoryScanner) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUTaskMemoryScanner) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
