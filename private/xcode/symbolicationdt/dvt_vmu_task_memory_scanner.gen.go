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
//   - [DvtVMUTaskMemoryScanner._addSpecialNodesFromTask]
//   - [DvtVMUTaskMemoryScanner._addThreadNodesFromTask]
//   - [DvtVMUTaskMemoryScanner._attemptIdentifySwiftMetadataBlocks]
//   - [DvtVMUTaskMemoryScanner._buildRegionFirstBlockIndexOnPageArrays]
//   - [DvtVMUTaskMemoryScanner._cachedVariantForGenericInfoVariantKey]
//   - [DvtVMUTaskMemoryScanner._callRemoteMallocEnumeratorsErrorBlock]
//   - [DvtVMUTaskMemoryScanner._destroyLinearClassInfos]
//   - [DvtVMUTaskMemoryScanner._findMarkedAbandonedBlocks]
//   - [DvtVMUTaskMemoryScanner._findSwiftClassesInExclaveCore]
//   - [DvtVMUTaskMemoryScanner._generateMetadataClassInfoIsaIndexes]
//   - [DvtVMUTaskMemoryScanner._identifyAdditionalSwiftMetadataBlocks]
//   - [DvtVMUTaskMemoryScanner._identifyAllocations]
//   - [DvtVMUTaskMemoryScanner._identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable]
//   - [DvtVMUTaskMemoryScanner._identifyNonObjectsPointedToByTypedIvars]
//   - [DvtVMUTaskMemoryScanner._identifyNonObjectsPointingToSwiftMetadata]
//   - [DvtVMUTaskMemoryScanner._identifyNonObjectsUsingStackBacktrace]
//   - [DvtVMUTaskMemoryScanner._identifyObjCClassStructureBlocks]
//   - [DvtVMUTaskMemoryScanner._identifyObjectsUsingIsaPointers]
//   - [DvtVMUTaskMemoryScanner._identifySwiftAsyncTaskSlabs]
//   - [DvtVMUTaskMemoryScanner._identifySwiftTypeNameCache]
//   - [DvtVMUTaskMemoryScanner._identifyXPCDictionaryStorageReferencedByBlock]
//   - [DvtVMUTaskMemoryScanner._indexForClassInfo]
//   - [DvtVMUTaskMemoryScanner._initWithTaskOptions]
//   - [DvtVMUTaskMemoryScanner._initializeRegionMallocBlockCounts]
//   - [DvtVMUTaskMemoryScanner._lengthOfMappedFileOfRegion]
//   - [DvtVMUTaskMemoryScanner._nodeForAddressCheckMaxInteriorOffset]
//   - [DvtVMUTaskMemoryScanner._nodeIsPossibleSwiftMetadataHeapBlock]
//   - [DvtVMUTaskMemoryScanner._rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa]
//   - [DvtVMUTaskMemoryScanner._readonlyRegionRanges]
//   - [DvtVMUTaskMemoryScanner._recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel]
//   - [DvtVMUTaskMemoryScanner._registerVariantForGenericInfoVariantKey]
//   - [DvtVMUTaskMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [DvtVMUTaskMemoryScanner._shortenScannableRangeOfMappedFile]
//   - [DvtVMUTaskMemoryScanner._sortAndClassifyBlocks]
//   - [DvtVMUTaskMemoryScanner._sortBlocks]
//   - [DvtVMUTaskMemoryScanner._suspend]
//   - [DvtVMUTaskMemoryScanner._untypedMallocBlockNodeReferencedFromAddress]
//   - [DvtVMUTaskMemoryScanner._updateLinearClassInfos]
//   - [DvtVMUTaskMemoryScanner._withOrderedNodeMapper]
//   - [DvtVMUTaskMemoryScanner._withReaderBlockForHeapEnumeration]
//   - [DvtVMUTaskMemoryScanner.AbandonedMarkingEnabled]
//   - [DvtVMUTaskMemoryScanner.SetAbandonedMarkingEnabled]
//   - [DvtVMUTaskMemoryScanner.AddAllNodesFromTaskWithError]
//   - [DvtVMUTaskMemoryScanner.AddMallocNodes]
//   - [DvtVMUTaskMemoryScanner.AddMallocNodesFromTask]
//   - [DvtVMUTaskMemoryScanner.AddMallocNodesFromTaskWithError]
//   - [DvtVMUTaskMemoryScanner.AddRootNodesFromTask]
//   - [DvtVMUTaskMemoryScanner.AddRootNodesFromTaskWithError]
//   - [DvtVMUTaskMemoryScanner.AddressIsInDataSegment]
//   - [DvtVMUTaskMemoryScanner.ApplyTypeOverlayToMutableInfo]
//   - [DvtVMUTaskMemoryScanner.BinaryImagesDescription]
//   - [DvtVMUTaskMemoryScanner.Blocks]
//   - [DvtVMUTaskMemoryScanner.ClassInfoForObjectAtAddress]
//   - [DvtVMUTaskMemoryScanner.ClearCrashReporterInfoForMappedFileRegion]
//   - [DvtVMUTaskMemoryScanner.CopyUserMarked]
//   - [DvtVMUTaskMemoryScanner.DebugTimer]
//   - [DvtVMUTaskMemoryScanner.SetDebugTimer]
//   - [DvtVMUTaskMemoryScanner.DetachFromTask]
//   - [DvtVMUTaskMemoryScanner.DoesTargetProcessHaveObjCPatches]
//   - [DvtVMUTaskMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateNodesWithBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateObjectsWithBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateReferencesWithBlock]
//   - [DvtVMUTaskMemoryScanner.EnumerateRegionsWithBlock]
//   - [DvtVMUTaskMemoryScanner.ExactScanningEnabled]
//   - [DvtVMUTaskMemoryScanner.SetExactScanningEnabled]
//   - [DvtVMUTaskMemoryScanner.ExecutablePath]
//   - [DvtVMUTaskMemoryScanner.GetCachedScanInfoForClassWithIsaClassInfoScanCaches]
//   - [DvtVMUTaskMemoryScanner.HasClassInfosDerivedFromStackBacktraces]
//   - [DvtVMUTaskMemoryScanner.HasLabelsForNodes]
//   - [DvtVMUTaskMemoryScanner.IdleExitStatus]
//   - [DvtVMUTaskMemoryScanner.Is64bit]
//   - [DvtVMUTaskMemoryScanner.IsTranslatedByRosetta]
//   - [DvtVMUTaskMemoryScanner.KernelPageSize]
//   - [DvtVMUTaskMemoryScanner.LabelForNode]
//   - [DvtVMUTaskMemoryScanner.Ledger]
//   - [DvtVMUTaskMemoryScanner.LedgerValueForKeyKeyExists]
//   - [DvtVMUTaskMemoryScanner.MallocEnumerationShouldFail]
//   - [DvtVMUTaskMemoryScanner.SetMallocEnumerationShouldFail]
//   - [DvtVMUTaskMemoryScanner.MallocNodeCount]
//   - [DvtVMUTaskMemoryScanner.MaxInteriorOffset]
//   - [DvtVMUTaskMemoryScanner.SetMaxInteriorOffset]
//   - [DvtVMUTaskMemoryScanner.MemoryCache]
//   - [DvtVMUTaskMemoryScanner.NodeCount]
//   - [DvtVMUTaskMemoryScanner.NodeForAddress]
//   - [DvtVMUTaskMemoryScanner.NodeNamespaceSize]
//   - [DvtVMUTaskMemoryScanner.ObjectContentLevel]
//   - [DvtVMUTaskMemoryScanner.SetObjectContentLevel]
//   - [DvtVMUTaskMemoryScanner.ObjectIdentifier]
//   - [DvtVMUTaskMemoryScanner.PhysicalFootprint]
//   - [DvtVMUTaskMemoryScanner.PhysicalFootprintPeak]
//   - [DvtVMUTaskMemoryScanner.Pid]
//   - [DvtVMUTaskMemoryScanner.PrintRuntimeMetadataInfo]
//   - [DvtVMUTaskMemoryScanner.ProcessDescriptionString]
//   - [DvtVMUTaskMemoryScanner.ProcessName]
//   - [DvtVMUTaskMemoryScanner.ProcessSnapshotGraph]
//   - [DvtVMUTaskMemoryScanner.ProcessSnapshotGraphWithOptions]
//   - [DvtVMUTaskMemoryScanner.RealizedClasses]
//   - [DvtVMUTaskMemoryScanner.RecordRuntimeMetadataChunkInfo]
//   - [DvtVMUTaskMemoryScanner.SetRecordRuntimeMetadataChunkInfo]
//   - [DvtVMUTaskMemoryScanner.RefineTypesWithOverlay]
//   - [DvtVMUTaskMemoryScanner.RegionCount]
//   - [DvtVMUTaskMemoryScanner.RegionIdentifier]
//   - [DvtVMUTaskMemoryScanner.Regions]
//   - [DvtVMUTaskMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [DvtVMUTaskMemoryScanner.ScanOverlay]
//   - [DvtVMUTaskMemoryScanner.ScanningMask]
//   - [DvtVMUTaskMemoryScanner.SetScanningMask]
//   - [DvtVMUTaskMemoryScanner.SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress]
//   - [DvtVMUTaskMemoryScanner.SetDyldSharedCacheMemoryMappingOverridesWithRegions]
//   - [DvtVMUTaskMemoryScanner.SetNodeScanningLogger]
//   - [DvtVMUTaskMemoryScanner.SetReferenceScanningLogger]
//   - [DvtVMUTaskMemoryScanner.ShortLabelForNode]
//   - [DvtVMUTaskMemoryScanner.ShowRawClassNames]
//   - [DvtVMUTaskMemoryScanner.SetShowRawClassNames]
//   - [DvtVMUTaskMemoryScanner.SuspendTimeContinuous]
//   - [DvtVMUTaskMemoryScanner.Task]
//   - [DvtVMUTaskMemoryScanner.ThreadCount]
//   - [DvtVMUTaskMemoryScanner.UnmapAllRegions]
//   - [DvtVMUTaskMemoryScanner.ValidateAddressRangeForSwiftRemoteMirrorAllowUnusedSplitLibs]
//   - [DvtVMUTaskMemoryScanner.VmPageSize]
//   - [DvtVMUTaskMemoryScanner.VmuTask]
//   - [DvtVMUTaskMemoryScanner.VmuVMRegionForAddress]
//   - [DvtVMUTaskMemoryScanner.VmuVMRegionForNode]
//   - [DvtVMUTaskMemoryScanner.WithContentForNodeBlock]
//   - [DvtVMUTaskMemoryScanner.ZoneCount]
//   - [DvtVMUTaskMemoryScanner.ZoneNameForIndex]
//   - [DvtVMUTaskMemoryScanner.ZoneNameForNode]
//   - [DvtVMUTaskMemoryScanner.InitFullyWithTaskError]
//   - [DvtVMUTaskMemoryScanner.InitWithSelfTaskAndOptions]
//   - [DvtVMUTaskMemoryScanner.InitWithTask]
//   - [DvtVMUTaskMemoryScanner.InitWithTaskOptions]
//   - [DvtVMUTaskMemoryScanner.InitWithVMUTaskOptions]
//   - [DvtVMUTaskMemoryScanner.DebugDescription]
//   - [DvtVMUTaskMemoryScanner.Description]
//   - [DvtVMUTaskMemoryScanner.Hash]
//   - [DvtVMUTaskMemoryScanner.Superclass]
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
//   - [IDvtVMUTaskMemoryScanner._addSpecialNodesFromTask]
//   - [IDvtVMUTaskMemoryScanner._addThreadNodesFromTask]
//   - [IDvtVMUTaskMemoryScanner._attemptIdentifySwiftMetadataBlocks]
//   - [IDvtVMUTaskMemoryScanner._buildRegionFirstBlockIndexOnPageArrays]
//   - [IDvtVMUTaskMemoryScanner._cachedVariantForGenericInfoVariantKey]
//   - [IDvtVMUTaskMemoryScanner._callRemoteMallocEnumeratorsErrorBlock]
//   - [IDvtVMUTaskMemoryScanner._destroyLinearClassInfos]
//   - [IDvtVMUTaskMemoryScanner._findMarkedAbandonedBlocks]
//   - [IDvtVMUTaskMemoryScanner._findSwiftClassesInExclaveCore]
//   - [IDvtVMUTaskMemoryScanner._generateMetadataClassInfoIsaIndexes]
//   - [IDvtVMUTaskMemoryScanner._identifyAdditionalSwiftMetadataBlocks]
//   - [IDvtVMUTaskMemoryScanner._identifyAllocations]
//   - [IDvtVMUTaskMemoryScanner._identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable]
//   - [IDvtVMUTaskMemoryScanner._identifyNonObjectsPointedToByTypedIvars]
//   - [IDvtVMUTaskMemoryScanner._identifyNonObjectsPointingToSwiftMetadata]
//   - [IDvtVMUTaskMemoryScanner._identifyNonObjectsUsingStackBacktrace]
//   - [IDvtVMUTaskMemoryScanner._identifyObjCClassStructureBlocks]
//   - [IDvtVMUTaskMemoryScanner._identifyObjectsUsingIsaPointers]
//   - [IDvtVMUTaskMemoryScanner._identifySwiftAsyncTaskSlabs]
//   - [IDvtVMUTaskMemoryScanner._identifySwiftTypeNameCache]
//   - [IDvtVMUTaskMemoryScanner._identifyXPCDictionaryStorageReferencedByBlock]
//   - [IDvtVMUTaskMemoryScanner._indexForClassInfo]
//   - [IDvtVMUTaskMemoryScanner._initWithTaskOptions]
//   - [IDvtVMUTaskMemoryScanner._initializeRegionMallocBlockCounts]
//   - [IDvtVMUTaskMemoryScanner._lengthOfMappedFileOfRegion]
//   - [IDvtVMUTaskMemoryScanner._nodeForAddressCheckMaxInteriorOffset]
//   - [IDvtVMUTaskMemoryScanner._nodeIsPossibleSwiftMetadataHeapBlock]
//   - [IDvtVMUTaskMemoryScanner._rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa]
//   - [IDvtVMUTaskMemoryScanner._readonlyRegionRanges]
//   - [IDvtVMUTaskMemoryScanner._recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel]
//   - [IDvtVMUTaskMemoryScanner._registerVariantForGenericInfoVariantKey]
//   - [IDvtVMUTaskMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [IDvtVMUTaskMemoryScanner._shortenScannableRangeOfMappedFile]
//   - [IDvtVMUTaskMemoryScanner._sortAndClassifyBlocks]
//   - [IDvtVMUTaskMemoryScanner._sortBlocks]
//   - [IDvtVMUTaskMemoryScanner._suspend]
//   - [IDvtVMUTaskMemoryScanner._untypedMallocBlockNodeReferencedFromAddress]
//   - [IDvtVMUTaskMemoryScanner._updateLinearClassInfos]
//   - [IDvtVMUTaskMemoryScanner._withOrderedNodeMapper]
//   - [IDvtVMUTaskMemoryScanner._withReaderBlockForHeapEnumeration]
//   - [IDvtVMUTaskMemoryScanner.AbandonedMarkingEnabled]
//   - [IDvtVMUTaskMemoryScanner.SetAbandonedMarkingEnabled]
//   - [IDvtVMUTaskMemoryScanner.AddAllNodesFromTaskWithError]
//   - [IDvtVMUTaskMemoryScanner.AddMallocNodes]
//   - [IDvtVMUTaskMemoryScanner.AddMallocNodesFromTask]
//   - [IDvtVMUTaskMemoryScanner.AddMallocNodesFromTaskWithError]
//   - [IDvtVMUTaskMemoryScanner.AddRootNodesFromTask]
//   - [IDvtVMUTaskMemoryScanner.AddRootNodesFromTaskWithError]
//   - [IDvtVMUTaskMemoryScanner.AddressIsInDataSegment]
//   - [IDvtVMUTaskMemoryScanner.ApplyTypeOverlayToMutableInfo]
//   - [IDvtVMUTaskMemoryScanner.BinaryImagesDescription]
//   - [IDvtVMUTaskMemoryScanner.Blocks]
//   - [IDvtVMUTaskMemoryScanner.ClassInfoForObjectAtAddress]
//   - [IDvtVMUTaskMemoryScanner.ClearCrashReporterInfoForMappedFileRegion]
//   - [IDvtVMUTaskMemoryScanner.CopyUserMarked]
//   - [IDvtVMUTaskMemoryScanner.DebugTimer]
//   - [IDvtVMUTaskMemoryScanner.SetDebugTimer]
//   - [IDvtVMUTaskMemoryScanner.DetachFromTask]
//   - [IDvtVMUTaskMemoryScanner.DoesTargetProcessHaveObjCPatches]
//   - [IDvtVMUTaskMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [IDvtVMUTaskMemoryScanner.EnumerateNodesWithBlock]
//   - [IDvtVMUTaskMemoryScanner.EnumerateObjectsWithBlock]
//   - [IDvtVMUTaskMemoryScanner.EnumerateReferencesWithBlock]
//   - [IDvtVMUTaskMemoryScanner.EnumerateRegionsWithBlock]
//   - [IDvtVMUTaskMemoryScanner.ExactScanningEnabled]
//   - [IDvtVMUTaskMemoryScanner.SetExactScanningEnabled]
//   - [IDvtVMUTaskMemoryScanner.ExecutablePath]
//   - [IDvtVMUTaskMemoryScanner.GetCachedScanInfoForClassWithIsaClassInfoScanCaches]
//   - [IDvtVMUTaskMemoryScanner.HasClassInfosDerivedFromStackBacktraces]
//   - [IDvtVMUTaskMemoryScanner.HasLabelsForNodes]
//   - [IDvtVMUTaskMemoryScanner.IdleExitStatus]
//   - [IDvtVMUTaskMemoryScanner.Is64bit]
//   - [IDvtVMUTaskMemoryScanner.IsTranslatedByRosetta]
//   - [IDvtVMUTaskMemoryScanner.KernelPageSize]
//   - [IDvtVMUTaskMemoryScanner.LabelForNode]
//   - [IDvtVMUTaskMemoryScanner.Ledger]
//   - [IDvtVMUTaskMemoryScanner.LedgerValueForKeyKeyExists]
//   - [IDvtVMUTaskMemoryScanner.MallocEnumerationShouldFail]
//   - [IDvtVMUTaskMemoryScanner.SetMallocEnumerationShouldFail]
//   - [IDvtVMUTaskMemoryScanner.MallocNodeCount]
//   - [IDvtVMUTaskMemoryScanner.MaxInteriorOffset]
//   - [IDvtVMUTaskMemoryScanner.SetMaxInteriorOffset]
//   - [IDvtVMUTaskMemoryScanner.MemoryCache]
//   - [IDvtVMUTaskMemoryScanner.NodeCount]
//   - [IDvtVMUTaskMemoryScanner.NodeForAddress]
//   - [IDvtVMUTaskMemoryScanner.NodeNamespaceSize]
//   - [IDvtVMUTaskMemoryScanner.ObjectContentLevel]
//   - [IDvtVMUTaskMemoryScanner.SetObjectContentLevel]
//   - [IDvtVMUTaskMemoryScanner.ObjectIdentifier]
//   - [IDvtVMUTaskMemoryScanner.PhysicalFootprint]
//   - [IDvtVMUTaskMemoryScanner.PhysicalFootprintPeak]
//   - [IDvtVMUTaskMemoryScanner.Pid]
//   - [IDvtVMUTaskMemoryScanner.PrintRuntimeMetadataInfo]
//   - [IDvtVMUTaskMemoryScanner.ProcessDescriptionString]
//   - [IDvtVMUTaskMemoryScanner.ProcessName]
//   - [IDvtVMUTaskMemoryScanner.ProcessSnapshotGraph]
//   - [IDvtVMUTaskMemoryScanner.ProcessSnapshotGraphWithOptions]
//   - [IDvtVMUTaskMemoryScanner.RealizedClasses]
//   - [IDvtVMUTaskMemoryScanner.RecordRuntimeMetadataChunkInfo]
//   - [IDvtVMUTaskMemoryScanner.SetRecordRuntimeMetadataChunkInfo]
//   - [IDvtVMUTaskMemoryScanner.RefineTypesWithOverlay]
//   - [IDvtVMUTaskMemoryScanner.RegionCount]
//   - [IDvtVMUTaskMemoryScanner.RegionIdentifier]
//   - [IDvtVMUTaskMemoryScanner.Regions]
//   - [IDvtVMUTaskMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [IDvtVMUTaskMemoryScanner.ScanOverlay]
//   - [IDvtVMUTaskMemoryScanner.ScanningMask]
//   - [IDvtVMUTaskMemoryScanner.SetScanningMask]
//   - [IDvtVMUTaskMemoryScanner.SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress]
//   - [IDvtVMUTaskMemoryScanner.SetDyldSharedCacheMemoryMappingOverridesWithRegions]
//   - [IDvtVMUTaskMemoryScanner.SetNodeScanningLogger]
//   - [IDvtVMUTaskMemoryScanner.SetReferenceScanningLogger]
//   - [IDvtVMUTaskMemoryScanner.ShortLabelForNode]
//   - [IDvtVMUTaskMemoryScanner.ShowRawClassNames]
//   - [IDvtVMUTaskMemoryScanner.SetShowRawClassNames]
//   - [IDvtVMUTaskMemoryScanner.SuspendTimeContinuous]
//   - [IDvtVMUTaskMemoryScanner.Task]
//   - [IDvtVMUTaskMemoryScanner.ThreadCount]
//   - [IDvtVMUTaskMemoryScanner.UnmapAllRegions]
//   - [IDvtVMUTaskMemoryScanner.ValidateAddressRangeForSwiftRemoteMirrorAllowUnusedSplitLibs]
//   - [IDvtVMUTaskMemoryScanner.VmPageSize]
//   - [IDvtVMUTaskMemoryScanner.VmuTask]
//   - [IDvtVMUTaskMemoryScanner.VmuVMRegionForAddress]
//   - [IDvtVMUTaskMemoryScanner.VmuVMRegionForNode]
//   - [IDvtVMUTaskMemoryScanner.WithContentForNodeBlock]
//   - [IDvtVMUTaskMemoryScanner.ZoneCount]
//   - [IDvtVMUTaskMemoryScanner.ZoneNameForIndex]
//   - [IDvtVMUTaskMemoryScanner.ZoneNameForNode]
//   - [IDvtVMUTaskMemoryScanner.InitFullyWithTaskError]
//   - [IDvtVMUTaskMemoryScanner.InitWithSelfTaskAndOptions]
//   - [IDvtVMUTaskMemoryScanner.InitWithTask]
//   - [IDvtVMUTaskMemoryScanner.InitWithTaskOptions]
//   - [IDvtVMUTaskMemoryScanner.InitWithVMUTaskOptions]
//   - [IDvtVMUTaskMemoryScanner.DebugDescription]
//   - [IDvtVMUTaskMemoryScanner.Description]
//   - [IDvtVMUTaskMemoryScanner.Hash]
//   - [IDvtVMUTaskMemoryScanner.Superclass]
type IDvtVMUTaskMemoryScanner interface {
	objectivec.IObject

	// Topic: Methods

	_addSpecialNodesFromTask()
	_addThreadNodesFromTask()
	_attemptIdentifySwiftMetadataBlocks()
	_buildRegionFirstBlockIndexOnPageArrays()
	_cachedVariantForGenericInfoVariantKey(info objectivec.IObject, key uint64) objectivec.IObject
	_callRemoteMallocEnumeratorsErrorBlock(enumerators uint32, error_ *objc.ID, block VoidHandler) bool
	_destroyLinearClassInfos()
	_findMarkedAbandonedBlocks()
	_findSwiftClassesInExclaveCore()
	_generateMetadataClassInfoIsaIndexes()
	_identifyAdditionalSwiftMetadataBlocks()
	_identifyAllocations()
	_identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable()
	_identifyNonObjectsPointedToByTypedIvars()
	_identifyNonObjectsPointingToSwiftMetadata()
	_identifyNonObjectsUsingStackBacktrace()
	_identifyObjCClassStructureBlocks()
	_identifyObjectsUsingIsaPointers()
	_identifySwiftAsyncTaskSlabs()
	_identifySwiftTypeNameCache()
	_identifyXPCDictionaryStorageReferencedByBlock(block *VMUBlockNode)
	_indexForClassInfo(info objectivec.IObject) uint32
	_initWithTaskOptions(task uint32, options uint64) objectivec.IObject
	_initializeRegionMallocBlockCounts()
	_lengthOfMappedFileOfRegion(region objectivec.IObject) uint64
	_nodeForAddressCheckMaxInteriorOffset(address uint64, offset bool) uint32
	_nodeIsPossibleSwiftMetadataHeapBlock(block uint32) bool
	_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa(isa uint64) VMURange
	_readonlyRegionRanges() objectivec.IObject
	_recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel(slabs uint64, range_ VMURange, block uint64, block2 unsafe.Pointer, isa uint64, level uint32) objectivec.IObject
	_registerVariantForGenericInfoVariantKey(variant objectivec.IObject, info objectivec.IObject, key uint64)
	_removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder VoidHandler) uint32
	_shortenScannableRangeOfMappedFile(file uint32)
	_sortAndClassifyBlocks()
	_sortBlocks()
	_suspend() bool
	_untypedMallocBlockNodeReferencedFromAddress(address unsafe.Pointer) *VMUBlockNode
	_updateLinearClassInfos()
	_withOrderedNodeMapper(mapper VoidHandler)
	_withReaderBlockForHeapEnumeration(enumeration VoidHandler)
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
	DetachFromTask()
	DoesTargetProcessHaveObjCPatches() bool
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
	MallocEnumerationShouldFail() bool
	SetMallocEnumerationShouldFail(value bool)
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
	RegionIdentifier() IDvtVMUVMRegionIdentifier
	Regions() *VMURegionNode
	ScanNodesWithReferenceRecorder(recorder VoidHandler)
	ScanOverlay() IDvtVMUScanOverlay
	ScanningMask() uint32
	SetScanningMask(value uint32)
	SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress(address unsafe.Pointer, address2 unsafe.Pointer)
	SetDyldSharedCacheMemoryMappingOverridesWithRegions(regions objectivec.IObject)
	SetNodeScanningLogger(logger VoidHandler)
	SetReferenceScanningLogger(logger VoidHandler)
	ShortLabelForNode(node uint32) objectivec.IObject
	ShowRawClassNames() bool
	SetShowRawClassNames(value bool)
	SuspendTimeContinuous() uint64
	Task() uint32
	ThreadCount() uint32
	UnmapAllRegions()
	ValidateAddressRangeForSwiftRemoteMirrorAllowUnusedSplitLibs(mirror VMURange, libs bool) *VMURegionNode
	VmPageSize() uint32
	VmuTask() IDvtVMUTask
	VmuVMRegionForAddress(address uint64) objectivec.IObject
	VmuVMRegionForNode(node uint32) objectivec.IObject
	WithContentForNodeBlock(node uint32, block VoidHandler)
	ZoneCount() uint32
	ZoneNameForIndex(index uint32) objectivec.IObject
	ZoneNameForNode(node uint32) objectivec.IObject
	InitFullyWithTaskError(task uint32) (DvtVMUTaskMemoryScanner, error)
	InitWithSelfTaskAndOptions(options uint64) DvtVMUTaskMemoryScanner
	InitWithTask(task uint32) DvtVMUTaskMemoryScanner
	InitWithTaskOptions(task uint32, options uint64) DvtVMUTaskMemoryScanner
	InitWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) DvtVMUTaskMemoryScanner
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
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

func NewDvtVMUTaskMemoryScannerFullyWithTaskError(task uint32) (DvtVMUTaskMemoryScanner, error) {
	var errorPtr objc.ID
	instance := getDvtVMUTaskMemoryScannerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initFullyWithTask:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUTaskMemoryScanner{}, &objc.UnrecognizedSelectorError{Selector: "initFullyWithTask:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initFullyWithTask:error:"), task, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUTaskMemoryScanner{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUTaskMemoryScanner{}, objc.ErrInitFailed
	}
	return DvtVMUTaskMemoryScannerFromID(rv), nil
}

func NewDvtVMUTaskMemoryScannerWithSelfTaskAndOptions(options uint64) DvtVMUTaskMemoryScanner {
	instance := getDvtVMUTaskMemoryScannerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSelfTaskAndOptions:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUTaskMemoryScanner{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSelfTaskAndOptions:"), options)
	return DvtVMUTaskMemoryScannerFromID(rv)
}

func NewDvtVMUTaskMemoryScannerWithTask(task uint32) DvtVMUTaskMemoryScanner {
	instance := getDvtVMUTaskMemoryScannerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUTaskMemoryScanner{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return DvtVMUTaskMemoryScannerFromID(rv)
}

func NewDvtVMUTaskMemoryScannerWithTaskOptions(task uint32, options uint64) DvtVMUTaskMemoryScanner {
	instance := getDvtVMUTaskMemoryScannerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUTaskMemoryScanner{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:options:"), task, options)
	return DvtVMUTaskMemoryScannerFromID(rv)
}

func NewDvtVMUTaskMemoryScannerWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) DvtVMUTaskMemoryScanner {
	instance := getDvtVMUTaskMemoryScannerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMUTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUTaskMemoryScanner{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:options:"), vMUTask, options)
	return DvtVMUTaskMemoryScannerFromID(rv)
}

func (d DvtVMUTaskMemoryScanner) _addSpecialNodesFromTask() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_addSpecialNodesFromTask"))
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
func (d DvtVMUTaskMemoryScanner) _addThreadNodesFromTask() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_addThreadNodesFromTask"))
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
func (d DvtVMUTaskMemoryScanner) _attemptIdentifySwiftMetadataBlocks() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_attemptIdentifySwiftMetadataBlocks"))
}

// AttemptIdentifySwiftMetadataBlocks is an exported wrapper for the private method _attemptIdentifySwiftMetadataBlocks.
func (d DvtVMUTaskMemoryScanner) AttemptIdentifySwiftMetadataBlocks() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_attemptIdentifySwiftMetadataBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_attemptIdentifySwiftMetadataBlocks"}
		return err
	}
	d._attemptIdentifySwiftMetadataBlocks()
	return nil
}

// CanAttemptIdentifySwiftMetadataBlocks reports whether the receiver responds to the private selector _attemptIdentifySwiftMetadataBlocks.
func (d DvtVMUTaskMemoryScanner) CanAttemptIdentifySwiftMetadataBlocks() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_attemptIdentifySwiftMetadataBlocks"))
}
func (d DvtVMUTaskMemoryScanner) _buildRegionFirstBlockIndexOnPageArrays() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_buildRegionFirstBlockIndexOnPageArrays"))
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
func (d DvtVMUTaskMemoryScanner) _callRemoteMallocEnumeratorsErrorBlock(enumerators uint32, error_ *objc.ID, block VoidHandler) bool {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_callRemoteMallocEnumerators:error:block:"), enumerators, error_, _block2)
	return rv
}

// CallRemoteMallocEnumeratorsErrorBlock is an exported wrapper for the private method _callRemoteMallocEnumeratorsErrorBlock.
func (d DvtVMUTaskMemoryScanner) CallRemoteMallocEnumeratorsErrorBlock(enumerators uint32, error_ *objc.ID, block VoidHandler) (bool, error) {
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
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_destroyLinearClassInfos"))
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
func (d DvtVMUTaskMemoryScanner) _findMarkedAbandonedBlocks() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_findMarkedAbandonedBlocks"))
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
func (d DvtVMUTaskMemoryScanner) _findSwiftClassesInExclaveCore() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_findSwiftClassesInExclaveCore"))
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
func (d DvtVMUTaskMemoryScanner) _generateMetadataClassInfoIsaIndexes() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_generateMetadataClassInfoIsaIndexes"))
}

// GenerateMetadataClassInfoIsaIndexes is an exported wrapper for the private method _generateMetadataClassInfoIsaIndexes.
func (d DvtVMUTaskMemoryScanner) GenerateMetadataClassInfoIsaIndexes() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_generateMetadataClassInfoIsaIndexes")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_generateMetadataClassInfoIsaIndexes"}
		return err
	}
	d._generateMetadataClassInfoIsaIndexes()
	return nil
}

// CanGenerateMetadataClassInfoIsaIndexes reports whether the receiver responds to the private selector _generateMetadataClassInfoIsaIndexes.
func (d DvtVMUTaskMemoryScanner) CanGenerateMetadataClassInfoIsaIndexes() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_generateMetadataClassInfoIsaIndexes"))
}
func (d DvtVMUTaskMemoryScanner) _identifyAdditionalSwiftMetadataBlocks() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_identifyAdditionalSwiftMetadataBlocks"))
}

// IdentifyAdditionalSwiftMetadataBlocks is an exported wrapper for the private method _identifyAdditionalSwiftMetadataBlocks.
func (d DvtVMUTaskMemoryScanner) IdentifyAdditionalSwiftMetadataBlocks() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_identifyAdditionalSwiftMetadataBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyAdditionalSwiftMetadataBlocks"}
		return err
	}
	d._identifyAdditionalSwiftMetadataBlocks()
	return nil
}

// CanIdentifyAdditionalSwiftMetadataBlocks reports whether the receiver responds to the private selector _identifyAdditionalSwiftMetadataBlocks.
func (d DvtVMUTaskMemoryScanner) CanIdentifyAdditionalSwiftMetadataBlocks() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_identifyAdditionalSwiftMetadataBlocks"))
}
func (d DvtVMUTaskMemoryScanner) _identifyAllocations() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_identifyAllocations"))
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
func (d DvtVMUTaskMemoryScanner) _identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable"))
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
func (d DvtVMUTaskMemoryScanner) _identifyNonObjectsPointedToByTypedIvars() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_identifyNonObjectsPointedToByTypedIvars"))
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
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_identifyNonObjectsPointingToSwiftMetadata"))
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
func (d DvtVMUTaskMemoryScanner) _identifyNonObjectsUsingStackBacktrace() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_identifyNonObjectsUsingStackBacktrace"))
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
func (d DvtVMUTaskMemoryScanner) _identifyObjCClassStructureBlocks() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_identifyObjCClassStructureBlocks"))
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
func (d DvtVMUTaskMemoryScanner) _identifyObjectsUsingIsaPointers() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_identifyObjectsUsingIsaPointers"))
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
func (d DvtVMUTaskMemoryScanner) _identifySwiftAsyncTaskSlabs() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_identifySwiftAsyncTaskSlabs"))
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
func (d DvtVMUTaskMemoryScanner) _identifySwiftTypeNameCache() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_identifySwiftTypeNameCache"))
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
func (d DvtVMUTaskMemoryScanner) _identifyXPCDictionaryStorageReferencedByBlock(block *VMUBlockNode) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_identifyXPCDictionaryStorageReferencedByBlock:"), unsafe.Pointer(block))
}

// IdentifyXPCDictionaryStorageReferencedByBlock is an exported wrapper for the private method _identifyXPCDictionaryStorageReferencedByBlock.
func (d DvtVMUTaskMemoryScanner) IdentifyXPCDictionaryStorageReferencedByBlock(block *VMUBlockNode) error {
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
func (d DvtVMUTaskMemoryScanner) _initWithTaskOptions(task uint32, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_initWithTask:options:"), task, options)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) _initializeRegionMallocBlockCounts() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_initializeRegionMallocBlockCounts"))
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
func (d DvtVMUTaskMemoryScanner) _nodeIsPossibleSwiftMetadataHeapBlock(block uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_nodeIsPossibleSwiftMetadataHeapBlock:"), block)
	return rv
}

// NodeIsPossibleSwiftMetadataHeapBlock is an exported wrapper for the private method _nodeIsPossibleSwiftMetadataHeapBlock.
func (d DvtVMUTaskMemoryScanner) NodeIsPossibleSwiftMetadataHeapBlock(block uint32) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_nodeIsPossibleSwiftMetadataHeapBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_nodeIsPossibleSwiftMetadataHeapBlock:"}
		return false, err
	}
	return d._nodeIsPossibleSwiftMetadataHeapBlock(block), nil
}

// CanNodeIsPossibleSwiftMetadataHeapBlock reports whether the receiver responds to the private selector _nodeIsPossibleSwiftMetadataHeapBlock:.
func (d DvtVMUTaskMemoryScanner) CanNodeIsPossibleSwiftMetadataHeapBlock() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_nodeIsPossibleSwiftMetadataHeapBlock:"))
}
func (d DvtVMUTaskMemoryScanner) _rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa(isa uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:"), isa)
	return VMURange(rv)
}

// RangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa is an exported wrapper for the private method _rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa.
func (d DvtVMUTaskMemoryScanner) RangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa(isa uint64) (VMURange, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:"}
		return VMURange{}, err
	}
	return d._rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa(isa), nil
}

// CanRangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa reports whether the receiver responds to the private selector _rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:.
func (d DvtVMUTaskMemoryScanner) CanRangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:"))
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
func (d DvtVMUTaskMemoryScanner) _recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel(slabs uint64, range_ VMURange, block uint64, block2 unsafe.Pointer, isa uint64, level uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_recursivelyIdentifySwiftAsyncTaskSlabs:containerRange:remoteBlock:mappedBlock:asyncTaskSlabMetadataIsa:nestingLevel:"), slabs, range_, block, block2, isa, level)
	return objectivec.Object{ID: rv}
}

// RecursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel is an exported wrapper for the private method _recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel.
func (d DvtVMUTaskMemoryScanner) RecursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel(slabs uint64, range_ VMURange, block uint64, block2 unsafe.Pointer, isa uint64, level uint32) (objectivec.IObject, error) {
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
func (d DvtVMUTaskMemoryScanner) _registerVariantForGenericInfoVariantKey(variant objectivec.IObject, info objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_registerVariant:forGenericInfo:variantKey:"), variant, info, key)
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
func (d DvtVMUTaskMemoryScanner) _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder VoidHandler) uint32 {
	_block2, _cleanup2 := NewVoidBlock(recorder)
	defer _cleanup2()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:"), nodes, count, _block2)
	return rv
}

// RemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder is an exported wrapper for the private method _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder.
func (d DvtVMUTaskMemoryScanner) RemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder VoidHandler) (uint32, error) {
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
func (d DvtVMUTaskMemoryScanner) _shortenScannableRangeOfMappedFile(file uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_shortenScannableRangeOfMappedFile:"), file)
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
func (d DvtVMUTaskMemoryScanner) _sortAndClassifyBlocks() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_sortAndClassifyBlocks"))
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
func (d DvtVMUTaskMemoryScanner) _sortBlocks() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_sortBlocks"))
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
func (d DvtVMUTaskMemoryScanner) _untypedMallocBlockNodeReferencedFromAddress(address unsafe.Pointer) *VMUBlockNode {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("_untypedMallocBlockNodeReferencedFromAddress:"), address)
	return (*VMUBlockNode)(rv)
}

// UntypedMallocBlockNodeReferencedFromAddress is an exported wrapper for the private method _untypedMallocBlockNodeReferencedFromAddress.
func (d DvtVMUTaskMemoryScanner) UntypedMallocBlockNodeReferencedFromAddress(address unsafe.Pointer) (*VMUBlockNode, error) {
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
func (d DvtVMUTaskMemoryScanner) _updateLinearClassInfos() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_updateLinearClassInfos"))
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
func (d DvtVMUTaskMemoryScanner) _withOrderedNodeMapper(mapper VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(mapper)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_withOrderedNodeMapper:"), _block0)
}

// WithOrderedNodeMapper is an exported wrapper for the private method _withOrderedNodeMapper.
func (d DvtVMUTaskMemoryScanner) WithOrderedNodeMapper(mapper VoidHandler) error {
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
func (d DvtVMUTaskMemoryScanner) _withReaderBlockForHeapEnumeration(enumeration VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(enumeration)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_withReaderBlockForHeapEnumeration:"), _block0)
}

// WithReaderBlockForHeapEnumeration is an exported wrapper for the private method _withReaderBlockForHeapEnumeration.
func (d DvtVMUTaskMemoryScanner) WithReaderBlockForHeapEnumeration(enumeration VoidHandler) error {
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
func (d DvtVMUTaskMemoryScanner) AddAllNodesFromTaskWithError() (bool, error) {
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
func (d DvtVMUTaskMemoryScanner) AddMallocNodes(nodes objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addMallocNodes:"), nodes)
}
func (d DvtVMUTaskMemoryScanner) AddMallocNodesFromTask() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addMallocNodesFromTask"))
}
func (d DvtVMUTaskMemoryScanner) AddMallocNodesFromTaskWithError() (bool, error) {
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
func (d DvtVMUTaskMemoryScanner) AddRootNodesFromTask() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addRootNodesFromTask"))
}
func (d DvtVMUTaskMemoryScanner) AddRootNodesFromTaskWithError() (bool, error) {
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
func (d DvtVMUTaskMemoryScanner) AddressIsInDataSegment(segment uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("addressIsInDataSegment:"), segment)
	return rv
}
func (d DvtVMUTaskMemoryScanner) ApplyTypeOverlayToMutableInfo(info objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("applyTypeOverlayToMutableInfo:"), info)
}
func (d DvtVMUTaskMemoryScanner) ClassInfoForObjectAtAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForObjectAtAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) ClearCrashReporterInfoForMappedFileRegion() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("clearCrashReporterInfoForMappedFileRegion"))
}
func (d DvtVMUTaskMemoryScanner) CopyUserMarked() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("copyUserMarked"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) DetachFromTask() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("detachFromTask"))
}
func (d DvtVMUTaskMemoryScanner) DoesTargetProcessHaveObjCPatches() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("doesTargetProcessHaveObjCPatches"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block VoidHandler) uint32 {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateMarkedObjects:withBlock:"), objects, _block1)
	return rv
}
func (d DvtVMUTaskMemoryScanner) EnumerateNodesWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateNodesWithBlock:"), _block0)
	return rv
}
func (d DvtVMUTaskMemoryScanner) EnumerateObjectsWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateObjectsWithBlock:"), _block0)
	return rv
}
func (d DvtVMUTaskMemoryScanner) EnumerateReferencesWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateReferencesWithBlock:"), _block0)
	return rv
}
func (d DvtVMUTaskMemoryScanner) EnumerateRegionsWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateRegionsWithBlock:"), _block0)
	return rv
}
func (d DvtVMUTaskMemoryScanner) GetCachedScanInfoForClassWithIsaClassInfoScanCaches(isa uint32, info objectivec.IObject, caches *VMUScanLocationCacheRef) *VMUScanLocationCache {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("getCachedScanInfoForClassWithIsa:classInfo:scanCaches:"), isa, info, unsafe.Pointer(caches))
	return (*VMUScanLocationCache)(rv)
}
func (d DvtVMUTaskMemoryScanner) HasLabelsForNodes() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasLabelsForNodes"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) LabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("ledgerValueForKey:keyExists:"), key, exists)
	return rv
}
func (d DvtVMUTaskMemoryScanner) NodeForAddress(address uint64) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeForAddress:"), address)
	return rv
}
func (d DvtVMUTaskMemoryScanner) PrintRuntimeMetadataInfo() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("printRuntimeMetadataInfo"))
}
func (d DvtVMUTaskMemoryScanner) ProcessSnapshotGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processSnapshotGraph"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) ProcessSnapshotGraphWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processSnapshotGraphWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) RefineTypesWithOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("refineTypesWithOverlay:"), overlay)
}
func (d DvtVMUTaskMemoryScanner) ScanNodesWithReferenceRecorder(recorder VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(recorder)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("scanNodesWithReferenceRecorder:"), _block0)
}
func (d DvtVMUTaskMemoryScanner) SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress(address unsafe.Pointer, address2 unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setClassStructureFieldScanValueAtSourceAddress:toCorrectedAddress:"), address, address2)
}
func (d DvtVMUTaskMemoryScanner) SetDyldSharedCacheMemoryMappingOverridesWithRegions(regions objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDyldSharedCacheMemoryMappingOverridesWithRegions:"), regions)
}
func (d DvtVMUTaskMemoryScanner) SetNodeScanningLogger(logger VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(logger)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setNodeScanningLogger:"), _block0)
}
func (d DvtVMUTaskMemoryScanner) SetReferenceScanningLogger(logger VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(logger)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setReferenceScanningLogger:"), _block0)
}
func (d DvtVMUTaskMemoryScanner) ShortLabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("shortLabelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) UnmapAllRegions() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unmapAllRegions"))
}
func (d DvtVMUTaskMemoryScanner) ValidateAddressRangeForSwiftRemoteMirrorAllowUnusedSplitLibs(mirror VMURange, libs bool) *VMURegionNode {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("validateAddressRangeForSwiftRemoteMirror:allowUnusedSplitLibs:"), mirror, libs)
	return (*VMURegionNode)(rv)
}
func (d DvtVMUTaskMemoryScanner) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) VmuVMRegionForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuVMRegionForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) WithContentForNodeBlock(node uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("withContentForNode:block:"), node, _block1)
}
func (d DvtVMUTaskMemoryScanner) ZoneNameForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("zoneNameForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) ZoneNameForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("zoneNameForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryScanner) InitFullyWithTaskError(task uint32) (DvtVMUTaskMemoryScanner, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initFullyWithTask:error:"), task, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(DvtVMUTaskMemoryScanner), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUTaskMemoryScannerFromID(rv), nil

}
func (d DvtVMUTaskMemoryScanner) InitWithSelfTaskAndOptions(options uint64) DvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[DvtVMUTaskMemoryScanner](d.ID, objc.Sel("initWithSelfTaskAndOptions:"), options)
	return rv
}
func (d DvtVMUTaskMemoryScanner) InitWithTask(task uint32) DvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[DvtVMUTaskMemoryScanner](d.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (d DvtVMUTaskMemoryScanner) InitWithTaskOptions(task uint32, options uint64) DvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[DvtVMUTaskMemoryScanner](d.ID, objc.Sel("initWithTask:options:"), task, options)
	return rv
}
func (d DvtVMUTaskMemoryScanner) InitWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) DvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[DvtVMUTaskMemoryScanner](d.ID, objc.Sel("initWithVMUTask:options:"), vMUTask, options)
	return rv
}

func (d DvtVMUTaskMemoryScanner) AbandonedMarkingEnabled() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("abandonedMarkingEnabled"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) SetAbandonedMarkingEnabled(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAbandonedMarkingEnabled:"), value)
}
func (d DvtVMUTaskMemoryScanner) BinaryImagesDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryImagesDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUTaskMemoryScanner) Blocks() *VMUBlockNode {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("blocks"))
	return (*VMUBlockNode)(rv)
}
func (d DvtVMUTaskMemoryScanner) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUTaskMemoryScanner) DebugTimer() IDvtVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugTimer"))
	return DvtVMUDebugTimerFromID(objc.ID(rv))
}
func (d DvtVMUTaskMemoryScanner) SetDebugTimer(value IDvtVMUDebugTimer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDebugTimer:"), value)
}
func (d DvtVMUTaskMemoryScanner) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUTaskMemoryScanner) ExactScanningEnabled() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("exactScanningEnabled"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) SetExactScanningEnabled(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setExactScanningEnabled:"), value)
}
func (d DvtVMUTaskMemoryScanner) ExecutablePath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("executablePath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUTaskMemoryScanner) HasClassInfosDerivedFromStackBacktraces() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasClassInfosDerivedFromStackBacktraces"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) IdleExitStatus() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("idleExitStatus"))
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
func (d DvtVMUTaskMemoryScanner) KernelPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("kernelPageSize"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) Ledger() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ledger"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DvtVMUTaskMemoryScanner) MallocEnumerationShouldFail() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("mallocEnumerationShouldFail"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) SetMallocEnumerationShouldFail(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMallocEnumerationShouldFail:"), value)
}
func (d DvtVMUTaskMemoryScanner) MallocNodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("mallocNodeCount"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) MaxInteriorOffset() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("maxInteriorOffset"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) SetMaxInteriorOffset(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMaxInteriorOffset:"), value)
}
func (d DvtVMUTaskMemoryScanner) MemoryCache() IDvtVMUTaskMemoryCache {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("memoryCache"))
	return DvtVMUTaskMemoryCacheFromID(objc.ID(rv))
}
func (d DvtVMUTaskMemoryScanner) NodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeCount"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) NodeNamespaceSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeNamespaceSize"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (d DvtVMUTaskMemoryScanner) ObjectIdentifier() IDvtVMUObjectIdentifier {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("objectIdentifier"))
	return DvtVMUObjectIdentifierFromID(objc.ID(rv))
}
func (d DvtVMUTaskMemoryScanner) PhysicalFootprint() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("physicalFootprint"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) PhysicalFootprintPeak() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("physicalFootprintPeak"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) Pid() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("pid"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) ProcessDescriptionString() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processDescriptionString"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUTaskMemoryScanner) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUTaskMemoryScanner) RealizedClasses() IDvtVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("realizedClasses"))
	return DvtVMUClassInfoMapFromID(objc.ID(rv))
}
func (d DvtVMUTaskMemoryScanner) RecordRuntimeMetadataChunkInfo() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("recordRuntimeMetadataChunkInfo"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) SetRecordRuntimeMetadataChunkInfo(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRecordRuntimeMetadataChunkInfo:"), value)
}
func (d DvtVMUTaskMemoryScanner) RegionCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("regionCount"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) RegionIdentifier() IDvtVMUVMRegionIdentifier {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("regionIdentifier"))
	return DvtVMUVMRegionIdentifierFromID(objc.ID(rv))
}
func (d DvtVMUTaskMemoryScanner) Regions() *VMURegionNode {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("regions"))
	return (*VMURegionNode)(rv)
}
func (d DvtVMUTaskMemoryScanner) ScanOverlay() IDvtVMUScanOverlay {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("scanOverlay"))
	return DvtVMUScanOverlayFromID(objc.ID(rv))
}
func (d DvtVMUTaskMemoryScanner) ScanningMask() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("scanningMask"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) SetScanningMask(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setScanningMask:"), value)
}
func (d DvtVMUTaskMemoryScanner) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (d DvtVMUTaskMemoryScanner) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) SuspendTimeContinuous() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("suspendTimeContinuous"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) Task() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("task"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) ThreadCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("threadCount"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) VmPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("vmPageSize"))
	return rv
}
func (d DvtVMUTaskMemoryScanner) VmuTask() IDvtVMUTask {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuTask"))
	return DvtVMUTaskFromID(objc.ID(rv))
}
func (d DvtVMUTaskMemoryScanner) ZoneCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("zoneCount"))
	return rv
}

// _callRemoteMallocEnumeratorsErrorBlockSync is a synchronous wrapper around [DvtVMUTaskMemoryScanner._callRemoteMallocEnumeratorsErrorBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUTaskMemoryScanner) _callRemoteMallocEnumeratorsErrorBlockSync(ctx context.Context, enumerators uint32, error_ *objc.ID) error {
	done := objcresult.New(func(*struct{}) {})
	d._callRemoteMallocEnumeratorsErrorBlock(enumerators, error_, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorderSync is a synchronous wrapper around [DvtVMUTaskMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUTaskMemoryScanner) _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorderSync(ctx context.Context, nodes *uint32, count uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes, count, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _withOrderedNodeMapperSync is a synchronous wrapper around [DvtVMUTaskMemoryScanner._withOrderedNodeMapper].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUTaskMemoryScanner) _withOrderedNodeMapperSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d._withOrderedNodeMapper(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _withReaderBlockForHeapEnumerationSync is a synchronous wrapper around [DvtVMUTaskMemoryScanner._withReaderBlockForHeapEnumeration].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUTaskMemoryScanner) _withReaderBlockForHeapEnumerationSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d._withReaderBlockForHeapEnumeration(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateMarkedObjectsWithBlockSync is a synchronous wrapper around [DvtVMUTaskMemoryScanner.EnumerateMarkedObjectsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUTaskMemoryScanner) EnumerateMarkedObjectsWithBlockSync(ctx context.Context, objects unsafe.Pointer) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateMarkedObjectsWithBlock(objects, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateNodesWithBlockSync is a synchronous wrapper around [DvtVMUTaskMemoryScanner.EnumerateNodesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUTaskMemoryScanner) EnumerateNodesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateNodesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateObjectsWithBlockSync is a synchronous wrapper around [DvtVMUTaskMemoryScanner.EnumerateObjectsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUTaskMemoryScanner) EnumerateObjectsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateObjectsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateReferencesWithBlockSync is a synchronous wrapper around [DvtVMUTaskMemoryScanner.EnumerateReferencesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUTaskMemoryScanner) EnumerateReferencesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateReferencesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateRegionsWithBlockSync is a synchronous wrapper around [DvtVMUTaskMemoryScanner.EnumerateRegionsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUTaskMemoryScanner) EnumerateRegionsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateRegionsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// ScanNodesWithReferenceRecorderSync is a synchronous wrapper around [DvtVMUTaskMemoryScanner.ScanNodesWithReferenceRecorder].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUTaskMemoryScanner) ScanNodesWithReferenceRecorderSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.ScanNodesWithReferenceRecorder(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetNodeScanningLoggerSync is a synchronous wrapper around [DvtVMUTaskMemoryScanner.SetNodeScanningLogger].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUTaskMemoryScanner) SetNodeScanningLoggerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetNodeScanningLogger(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetReferenceScanningLoggerSync is a synchronous wrapper around [DvtVMUTaskMemoryScanner.SetReferenceScanningLogger].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUTaskMemoryScanner) SetReferenceScanningLoggerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetReferenceScanningLogger(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// WithContentForNodeBlockSync is a synchronous wrapper around [DvtVMUTaskMemoryScanner.WithContentForNodeBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUTaskMemoryScanner) WithContentForNodeBlockSync(ctx context.Context, node uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.WithContentForNodeBlock(node, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
