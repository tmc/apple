// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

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

// The class instance for the [VMUTaskMemoryScanner] class.
var (
	_VMUTaskMemoryScannerClass     VMUTaskMemoryScannerClass
	_VMUTaskMemoryScannerClassOnce sync.Once
)

func getVMUTaskMemoryScannerClass() VMUTaskMemoryScannerClass {
	_VMUTaskMemoryScannerClassOnce.Do(func() {
		_VMUTaskMemoryScannerClass = VMUTaskMemoryScannerClass{class: objc.GetClass("VMUTaskMemoryScanner")}
	})
	return _VMUTaskMemoryScannerClass
}

// GetVMUTaskMemoryScannerClass returns the class object for VMUTaskMemoryScanner.
func GetVMUTaskMemoryScannerClass() VMUTaskMemoryScannerClass {
	return getVMUTaskMemoryScannerClass()
}

type VMUTaskMemoryScannerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUTaskMemoryScannerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUTaskMemoryScannerClass) Alloc() VMUTaskMemoryScanner {
	rv := objc.SendIfResponds[VMUTaskMemoryScanner](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUTaskMemoryScanner._addSpecialNodesFromTask]
//   - [VMUTaskMemoryScanner._addThreadNodesFromTask]
//   - [VMUTaskMemoryScanner._attemptIdentifySwiftMetadataBlocks]
//   - [VMUTaskMemoryScanner._buildRegionFirstBlockIndexOnPageArrays]
//   - [VMUTaskMemoryScanner._cachedVariantForGenericInfoVariantKey]
//   - [VMUTaskMemoryScanner._callRemoteMallocEnumeratorsErrorBlock]
//   - [VMUTaskMemoryScanner._destroyLinearClassInfos]
//   - [VMUTaskMemoryScanner._findMarkedAbandonedBlocks]
//   - [VMUTaskMemoryScanner._findSwiftClassesInExclaveCore]
//   - [VMUTaskMemoryScanner._generateMetadataClassInfoIsaIndexes]
//   - [VMUTaskMemoryScanner._identifyAdditionalSwiftMetadataBlocks]
//   - [VMUTaskMemoryScanner._identifyAllocations]
//   - [VMUTaskMemoryScanner._identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable]
//   - [VMUTaskMemoryScanner._identifyNonObjectsPointedToByTypedIvars]
//   - [VMUTaskMemoryScanner._identifyNonObjectsPointingToSwiftMetadata]
//   - [VMUTaskMemoryScanner._identifyNonObjectsUsingStackBacktrace]
//   - [VMUTaskMemoryScanner._identifyObjCClassStructureBlocks]
//   - [VMUTaskMemoryScanner._identifyObjectsUsingIsaPointers]
//   - [VMUTaskMemoryScanner._identifySwiftAsyncTaskSlabs]
//   - [VMUTaskMemoryScanner._identifySwiftTypeNameCache]
//   - [VMUTaskMemoryScanner._identifyXPCDictionaryStorageReferencedByBlock]
//   - [VMUTaskMemoryScanner._indexForClassInfo]
//   - [VMUTaskMemoryScanner._initWithTaskOptions]
//   - [VMUTaskMemoryScanner._initializeRegionMallocBlockCounts]
//   - [VMUTaskMemoryScanner._lengthOfMappedFileOfRegion]
//   - [VMUTaskMemoryScanner._nodeForAddressCheckMaxInteriorOffset]
//   - [VMUTaskMemoryScanner._nodeIsPossibleSwiftMetadataHeapBlock]
//   - [VMUTaskMemoryScanner._rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa]
//   - [VMUTaskMemoryScanner._readonlyRegionRanges]
//   - [VMUTaskMemoryScanner._recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel]
//   - [VMUTaskMemoryScanner._registerVariantForGenericInfoVariantKey]
//   - [VMUTaskMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [VMUTaskMemoryScanner._shortenScannableRangeOfMappedFile]
//   - [VMUTaskMemoryScanner._sortAndClassifyBlocks]
//   - [VMUTaskMemoryScanner._sortBlocks]
//   - [VMUTaskMemoryScanner._suspend]
//   - [VMUTaskMemoryScanner._untypedMallocBlockNodeReferencedFromAddress]
//   - [VMUTaskMemoryScanner._updateLinearClassInfos]
//   - [VMUTaskMemoryScanner._withOrderedNodeMapper]
//   - [VMUTaskMemoryScanner._withReaderBlockForHeapEnumeration]
//   - [VMUTaskMemoryScanner.AbandonedMarkingEnabled]
//   - [VMUTaskMemoryScanner.SetAbandonedMarkingEnabled]
//   - [VMUTaskMemoryScanner.AddAllNodesFromTaskWithError]
//   - [VMUTaskMemoryScanner.AddMallocNodes]
//   - [VMUTaskMemoryScanner.AddMallocNodesFromTask]
//   - [VMUTaskMemoryScanner.AddMallocNodesFromTaskWithError]
//   - [VMUTaskMemoryScanner.AddRootNodesFromTask]
//   - [VMUTaskMemoryScanner.AddRootNodesFromTaskWithError]
//   - [VMUTaskMemoryScanner.AddressIsInDataSegment]
//   - [VMUTaskMemoryScanner.ApplyTypeOverlayToMutableInfo]
//   - [VMUTaskMemoryScanner.BinaryImagesDescription]
//   - [VMUTaskMemoryScanner.Blocks]
//   - [VMUTaskMemoryScanner.ClassInfoForObjectAtAddress]
//   - [VMUTaskMemoryScanner.ClearCrashReporterInfoForMappedFileRegion]
//   - [VMUTaskMemoryScanner.CopyUserMarked]
//   - [VMUTaskMemoryScanner.DebugTimer]
//   - [VMUTaskMemoryScanner.SetDebugTimer]
//   - [VMUTaskMemoryScanner.DetachFromTask]
//   - [VMUTaskMemoryScanner.DoesTargetProcessHaveObjCPatches]
//   - [VMUTaskMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [VMUTaskMemoryScanner.EnumerateNodesWithBlock]
//   - [VMUTaskMemoryScanner.EnumerateObjectsWithBlock]
//   - [VMUTaskMemoryScanner.EnumerateReferencesWithBlock]
//   - [VMUTaskMemoryScanner.EnumerateRegionsWithBlock]
//   - [VMUTaskMemoryScanner.ExactScanningEnabled]
//   - [VMUTaskMemoryScanner.SetExactScanningEnabled]
//   - [VMUTaskMemoryScanner.ExecutablePath]
//   - [VMUTaskMemoryScanner.GetCachedScanInfoForClassWithIsaClassInfoScanCaches]
//   - [VMUTaskMemoryScanner.HasClassInfosDerivedFromStackBacktraces]
//   - [VMUTaskMemoryScanner.HasLabelsForNodes]
//   - [VMUTaskMemoryScanner.IdleExitStatus]
//   - [VMUTaskMemoryScanner.Is64bit]
//   - [VMUTaskMemoryScanner.IsTranslatedByRosetta]
//   - [VMUTaskMemoryScanner.KernelPageSize]
//   - [VMUTaskMemoryScanner.LabelForNode]
//   - [VMUTaskMemoryScanner.Ledger]
//   - [VMUTaskMemoryScanner.LedgerValueForKeyKeyExists]
//   - [VMUTaskMemoryScanner.MallocEnumerationShouldFail]
//   - [VMUTaskMemoryScanner.SetMallocEnumerationShouldFail]
//   - [VMUTaskMemoryScanner.MallocNodeCount]
//   - [VMUTaskMemoryScanner.MaxInteriorOffset]
//   - [VMUTaskMemoryScanner.SetMaxInteriorOffset]
//   - [VMUTaskMemoryScanner.MemoryCache]
//   - [VMUTaskMemoryScanner.NodeCount]
//   - [VMUTaskMemoryScanner.NodeForAddress]
//   - [VMUTaskMemoryScanner.NodeNamespaceSize]
//   - [VMUTaskMemoryScanner.ObjectContentLevel]
//   - [VMUTaskMemoryScanner.SetObjectContentLevel]
//   - [VMUTaskMemoryScanner.ObjectIdentifier]
//   - [VMUTaskMemoryScanner.PhysicalFootprint]
//   - [VMUTaskMemoryScanner.PhysicalFootprintPeak]
//   - [VMUTaskMemoryScanner.Pid]
//   - [VMUTaskMemoryScanner.PrintRuntimeMetadataInfo]
//   - [VMUTaskMemoryScanner.ProcessDescriptionString]
//   - [VMUTaskMemoryScanner.ProcessName]
//   - [VMUTaskMemoryScanner.ProcessSnapshotGraph]
//   - [VMUTaskMemoryScanner.ProcessSnapshotGraphWithOptions]
//   - [VMUTaskMemoryScanner.RealizedClasses]
//   - [VMUTaskMemoryScanner.RecordRuntimeMetadataChunkInfo]
//   - [VMUTaskMemoryScanner.SetRecordRuntimeMetadataChunkInfo]
//   - [VMUTaskMemoryScanner.RefineTypesWithOverlay]
//   - [VMUTaskMemoryScanner.RegionCount]
//   - [VMUTaskMemoryScanner.RegionIdentifier]
//   - [VMUTaskMemoryScanner.Regions]
//   - [VMUTaskMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [VMUTaskMemoryScanner.ScanOverlay]
//   - [VMUTaskMemoryScanner.ScanningMask]
//   - [VMUTaskMemoryScanner.SetScanningMask]
//   - [VMUTaskMemoryScanner.SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress]
//   - [VMUTaskMemoryScanner.SetDyldSharedCacheMemoryMappingOverridesWithRegions]
//   - [VMUTaskMemoryScanner.SetNodeScanningLogger]
//   - [VMUTaskMemoryScanner.SetReferenceScanningLogger]
//   - [VMUTaskMemoryScanner.ShortLabelForNode]
//   - [VMUTaskMemoryScanner.ShowRawClassNames]
//   - [VMUTaskMemoryScanner.SetShowRawClassNames]
//   - [VMUTaskMemoryScanner.SuspendTimeContinuous]
//   - [VMUTaskMemoryScanner.Task]
//   - [VMUTaskMemoryScanner.ThreadCount]
//   - [VMUTaskMemoryScanner.UnmapAllRegions]
//   - [VMUTaskMemoryScanner.ValidateAddressRangeForSwiftRemoteMirrorAllowUnusedSplitLibs]
//   - [VMUTaskMemoryScanner.VmPageSize]
//   - [VMUTaskMemoryScanner.VmuTask]
//   - [VMUTaskMemoryScanner.VmuVMRegionForAddress]
//   - [VMUTaskMemoryScanner.VmuVMRegionForNode]
//   - [VMUTaskMemoryScanner.WithContentForNodeBlock]
//   - [VMUTaskMemoryScanner.ZoneCount]
//   - [VMUTaskMemoryScanner.ZoneNameForIndex]
//   - [VMUTaskMemoryScanner.ZoneNameForNode]
//   - [VMUTaskMemoryScanner.InitFullyWithTaskError]
//   - [VMUTaskMemoryScanner.InitWithSelfTaskAndOptions]
//   - [VMUTaskMemoryScanner.InitWithTask]
//   - [VMUTaskMemoryScanner.InitWithTaskOptions]
//   - [VMUTaskMemoryScanner.InitWithVMUTaskOptions]
//   - [VMUTaskMemoryScanner.DebugDescription]
//   - [VMUTaskMemoryScanner.Description]
//   - [VMUTaskMemoryScanner.Hash]
//   - [VMUTaskMemoryScanner.Superclass]
type VMUTaskMemoryScanner struct {
	objectivec.Object
}

// VMUTaskMemoryScannerFromID constructs a [VMUTaskMemoryScanner] from an objc.ID.
func VMUTaskMemoryScannerFromID(id objc.ID) VMUTaskMemoryScanner {
	return VMUTaskMemoryScanner{objectivec.Object{ID: id}}
}

// Ensure VMUTaskMemoryScanner implements IVMUTaskMemoryScanner.
var _ IVMUTaskMemoryScanner = VMUTaskMemoryScanner{}

// An interface definition for the [VMUTaskMemoryScanner] class.
//
// # Methods
//
//   - [IVMUTaskMemoryScanner._addSpecialNodesFromTask]
//   - [IVMUTaskMemoryScanner._addThreadNodesFromTask]
//   - [IVMUTaskMemoryScanner._attemptIdentifySwiftMetadataBlocks]
//   - [IVMUTaskMemoryScanner._buildRegionFirstBlockIndexOnPageArrays]
//   - [IVMUTaskMemoryScanner._cachedVariantForGenericInfoVariantKey]
//   - [IVMUTaskMemoryScanner._callRemoteMallocEnumeratorsErrorBlock]
//   - [IVMUTaskMemoryScanner._destroyLinearClassInfos]
//   - [IVMUTaskMemoryScanner._findMarkedAbandonedBlocks]
//   - [IVMUTaskMemoryScanner._findSwiftClassesInExclaveCore]
//   - [IVMUTaskMemoryScanner._generateMetadataClassInfoIsaIndexes]
//   - [IVMUTaskMemoryScanner._identifyAdditionalSwiftMetadataBlocks]
//   - [IVMUTaskMemoryScanner._identifyAllocations]
//   - [IVMUTaskMemoryScanner._identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable]
//   - [IVMUTaskMemoryScanner._identifyNonObjectsPointedToByTypedIvars]
//   - [IVMUTaskMemoryScanner._identifyNonObjectsPointingToSwiftMetadata]
//   - [IVMUTaskMemoryScanner._identifyNonObjectsUsingStackBacktrace]
//   - [IVMUTaskMemoryScanner._identifyObjCClassStructureBlocks]
//   - [IVMUTaskMemoryScanner._identifyObjectsUsingIsaPointers]
//   - [IVMUTaskMemoryScanner._identifySwiftAsyncTaskSlabs]
//   - [IVMUTaskMemoryScanner._identifySwiftTypeNameCache]
//   - [IVMUTaskMemoryScanner._identifyXPCDictionaryStorageReferencedByBlock]
//   - [IVMUTaskMemoryScanner._indexForClassInfo]
//   - [IVMUTaskMemoryScanner._initWithTaskOptions]
//   - [IVMUTaskMemoryScanner._initializeRegionMallocBlockCounts]
//   - [IVMUTaskMemoryScanner._lengthOfMappedFileOfRegion]
//   - [IVMUTaskMemoryScanner._nodeForAddressCheckMaxInteriorOffset]
//   - [IVMUTaskMemoryScanner._nodeIsPossibleSwiftMetadataHeapBlock]
//   - [IVMUTaskMemoryScanner._rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa]
//   - [IVMUTaskMemoryScanner._readonlyRegionRanges]
//   - [IVMUTaskMemoryScanner._recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel]
//   - [IVMUTaskMemoryScanner._registerVariantForGenericInfoVariantKey]
//   - [IVMUTaskMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [IVMUTaskMemoryScanner._shortenScannableRangeOfMappedFile]
//   - [IVMUTaskMemoryScanner._sortAndClassifyBlocks]
//   - [IVMUTaskMemoryScanner._sortBlocks]
//   - [IVMUTaskMemoryScanner._suspend]
//   - [IVMUTaskMemoryScanner._untypedMallocBlockNodeReferencedFromAddress]
//   - [IVMUTaskMemoryScanner._updateLinearClassInfos]
//   - [IVMUTaskMemoryScanner._withOrderedNodeMapper]
//   - [IVMUTaskMemoryScanner._withReaderBlockForHeapEnumeration]
//   - [IVMUTaskMemoryScanner.AbandonedMarkingEnabled]
//   - [IVMUTaskMemoryScanner.SetAbandonedMarkingEnabled]
//   - [IVMUTaskMemoryScanner.AddAllNodesFromTaskWithError]
//   - [IVMUTaskMemoryScanner.AddMallocNodes]
//   - [IVMUTaskMemoryScanner.AddMallocNodesFromTask]
//   - [IVMUTaskMemoryScanner.AddMallocNodesFromTaskWithError]
//   - [IVMUTaskMemoryScanner.AddRootNodesFromTask]
//   - [IVMUTaskMemoryScanner.AddRootNodesFromTaskWithError]
//   - [IVMUTaskMemoryScanner.AddressIsInDataSegment]
//   - [IVMUTaskMemoryScanner.ApplyTypeOverlayToMutableInfo]
//   - [IVMUTaskMemoryScanner.BinaryImagesDescription]
//   - [IVMUTaskMemoryScanner.Blocks]
//   - [IVMUTaskMemoryScanner.ClassInfoForObjectAtAddress]
//   - [IVMUTaskMemoryScanner.ClearCrashReporterInfoForMappedFileRegion]
//   - [IVMUTaskMemoryScanner.CopyUserMarked]
//   - [IVMUTaskMemoryScanner.DebugTimer]
//   - [IVMUTaskMemoryScanner.SetDebugTimer]
//   - [IVMUTaskMemoryScanner.DetachFromTask]
//   - [IVMUTaskMemoryScanner.DoesTargetProcessHaveObjCPatches]
//   - [IVMUTaskMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [IVMUTaskMemoryScanner.EnumerateNodesWithBlock]
//   - [IVMUTaskMemoryScanner.EnumerateObjectsWithBlock]
//   - [IVMUTaskMemoryScanner.EnumerateReferencesWithBlock]
//   - [IVMUTaskMemoryScanner.EnumerateRegionsWithBlock]
//   - [IVMUTaskMemoryScanner.ExactScanningEnabled]
//   - [IVMUTaskMemoryScanner.SetExactScanningEnabled]
//   - [IVMUTaskMemoryScanner.ExecutablePath]
//   - [IVMUTaskMemoryScanner.GetCachedScanInfoForClassWithIsaClassInfoScanCaches]
//   - [IVMUTaskMemoryScanner.HasClassInfosDerivedFromStackBacktraces]
//   - [IVMUTaskMemoryScanner.HasLabelsForNodes]
//   - [IVMUTaskMemoryScanner.IdleExitStatus]
//   - [IVMUTaskMemoryScanner.Is64bit]
//   - [IVMUTaskMemoryScanner.IsTranslatedByRosetta]
//   - [IVMUTaskMemoryScanner.KernelPageSize]
//   - [IVMUTaskMemoryScanner.LabelForNode]
//   - [IVMUTaskMemoryScanner.Ledger]
//   - [IVMUTaskMemoryScanner.LedgerValueForKeyKeyExists]
//   - [IVMUTaskMemoryScanner.MallocEnumerationShouldFail]
//   - [IVMUTaskMemoryScanner.SetMallocEnumerationShouldFail]
//   - [IVMUTaskMemoryScanner.MallocNodeCount]
//   - [IVMUTaskMemoryScanner.MaxInteriorOffset]
//   - [IVMUTaskMemoryScanner.SetMaxInteriorOffset]
//   - [IVMUTaskMemoryScanner.MemoryCache]
//   - [IVMUTaskMemoryScanner.NodeCount]
//   - [IVMUTaskMemoryScanner.NodeForAddress]
//   - [IVMUTaskMemoryScanner.NodeNamespaceSize]
//   - [IVMUTaskMemoryScanner.ObjectContentLevel]
//   - [IVMUTaskMemoryScanner.SetObjectContentLevel]
//   - [IVMUTaskMemoryScanner.ObjectIdentifier]
//   - [IVMUTaskMemoryScanner.PhysicalFootprint]
//   - [IVMUTaskMemoryScanner.PhysicalFootprintPeak]
//   - [IVMUTaskMemoryScanner.Pid]
//   - [IVMUTaskMemoryScanner.PrintRuntimeMetadataInfo]
//   - [IVMUTaskMemoryScanner.ProcessDescriptionString]
//   - [IVMUTaskMemoryScanner.ProcessName]
//   - [IVMUTaskMemoryScanner.ProcessSnapshotGraph]
//   - [IVMUTaskMemoryScanner.ProcessSnapshotGraphWithOptions]
//   - [IVMUTaskMemoryScanner.RealizedClasses]
//   - [IVMUTaskMemoryScanner.RecordRuntimeMetadataChunkInfo]
//   - [IVMUTaskMemoryScanner.SetRecordRuntimeMetadataChunkInfo]
//   - [IVMUTaskMemoryScanner.RefineTypesWithOverlay]
//   - [IVMUTaskMemoryScanner.RegionCount]
//   - [IVMUTaskMemoryScanner.RegionIdentifier]
//   - [IVMUTaskMemoryScanner.Regions]
//   - [IVMUTaskMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [IVMUTaskMemoryScanner.ScanOverlay]
//   - [IVMUTaskMemoryScanner.ScanningMask]
//   - [IVMUTaskMemoryScanner.SetScanningMask]
//   - [IVMUTaskMemoryScanner.SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress]
//   - [IVMUTaskMemoryScanner.SetDyldSharedCacheMemoryMappingOverridesWithRegions]
//   - [IVMUTaskMemoryScanner.SetNodeScanningLogger]
//   - [IVMUTaskMemoryScanner.SetReferenceScanningLogger]
//   - [IVMUTaskMemoryScanner.ShortLabelForNode]
//   - [IVMUTaskMemoryScanner.ShowRawClassNames]
//   - [IVMUTaskMemoryScanner.SetShowRawClassNames]
//   - [IVMUTaskMemoryScanner.SuspendTimeContinuous]
//   - [IVMUTaskMemoryScanner.Task]
//   - [IVMUTaskMemoryScanner.ThreadCount]
//   - [IVMUTaskMemoryScanner.UnmapAllRegions]
//   - [IVMUTaskMemoryScanner.ValidateAddressRangeForSwiftRemoteMirrorAllowUnusedSplitLibs]
//   - [IVMUTaskMemoryScanner.VmPageSize]
//   - [IVMUTaskMemoryScanner.VmuTask]
//   - [IVMUTaskMemoryScanner.VmuVMRegionForAddress]
//   - [IVMUTaskMemoryScanner.VmuVMRegionForNode]
//   - [IVMUTaskMemoryScanner.WithContentForNodeBlock]
//   - [IVMUTaskMemoryScanner.ZoneCount]
//   - [IVMUTaskMemoryScanner.ZoneNameForIndex]
//   - [IVMUTaskMemoryScanner.ZoneNameForNode]
//   - [IVMUTaskMemoryScanner.InitFullyWithTaskError]
//   - [IVMUTaskMemoryScanner.InitWithSelfTaskAndOptions]
//   - [IVMUTaskMemoryScanner.InitWithTask]
//   - [IVMUTaskMemoryScanner.InitWithTaskOptions]
//   - [IVMUTaskMemoryScanner.InitWithVMUTaskOptions]
//   - [IVMUTaskMemoryScanner.DebugDescription]
//   - [IVMUTaskMemoryScanner.Description]
//   - [IVMUTaskMemoryScanner.Hash]
//   - [IVMUTaskMemoryScanner.Superclass]
type IVMUTaskMemoryScanner interface {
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
	DebugTimer() IVMUDebugTimer
	SetDebugTimer(value IVMUDebugTimer)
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
	MemoryCache() IVMUTaskMemoryCache
	NodeCount() uint32
	NodeForAddress(address uint64) uint32
	NodeNamespaceSize() uint32
	ObjectContentLevel() uint32
	SetObjectContentLevel(value uint32)
	ObjectIdentifier() IVMUObjectIdentifier
	PhysicalFootprint() uint64
	PhysicalFootprintPeak() uint64
	Pid() int32
	PrintRuntimeMetadataInfo()
	ProcessDescriptionString() string
	ProcessName() string
	ProcessSnapshotGraph() objectivec.IObject
	ProcessSnapshotGraphWithOptions(options uint64) objectivec.IObject
	RealizedClasses() IVMUClassInfoMap
	RecordRuntimeMetadataChunkInfo() bool
	SetRecordRuntimeMetadataChunkInfo(value bool)
	RefineTypesWithOverlay(overlay objectivec.IObject)
	RegionCount() uint32
	RegionIdentifier() IVMUVMRegionIdentifier
	Regions() *VMURegionNode
	ScanNodesWithReferenceRecorder(recorder VoidHandler)
	ScanOverlay() IVMUScanOverlay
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
	VmuTask() IVMUTask
	VmuVMRegionForAddress(address uint64) objectivec.IObject
	VmuVMRegionForNode(node uint32) objectivec.IObject
	WithContentForNodeBlock(node uint32, block VoidHandler)
	ZoneCount() uint32
	ZoneNameForIndex(index uint32) objectivec.IObject
	ZoneNameForNode(node uint32) objectivec.IObject
	InitFullyWithTaskError(task uint32) (VMUTaskMemoryScanner, error)
	InitWithSelfTaskAndOptions(options uint64) VMUTaskMemoryScanner
	InitWithTask(task uint32) VMUTaskMemoryScanner
	InitWithTaskOptions(task uint32, options uint64) VMUTaskMemoryScanner
	InitWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) VMUTaskMemoryScanner
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (v VMUTaskMemoryScanner) Init() VMUTaskMemoryScanner {
	rv := objc.SendIfResponds[VMUTaskMemoryScanner](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUTaskMemoryScanner) Autorelease() VMUTaskMemoryScanner {
	rv := objc.SendIfResponds[VMUTaskMemoryScanner](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUTaskMemoryScanner creates a new VMUTaskMemoryScanner instance.
func NewVMUTaskMemoryScanner() VMUTaskMemoryScanner {
	class := getVMUTaskMemoryScannerClass()
	rv := objc.SendIfResponds[VMUTaskMemoryScanner](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUTaskMemoryScannerFullyWithTaskError(task uint32) (VMUTaskMemoryScanner, error) {
	var errorPtr objc.ID
	instance := getVMUTaskMemoryScannerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initFullyWithTask:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUTaskMemoryScanner{}, &objc.UnrecognizedSelectorError{Selector: "initFullyWithTask:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initFullyWithTask:error:"), task, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VMUTaskMemoryScanner{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUTaskMemoryScanner{}, objc.ErrInitFailed
	}
	return VMUTaskMemoryScannerFromID(rv), nil
}

func NewVMUTaskMemoryScannerWithSelfTaskAndOptions(options uint64) VMUTaskMemoryScanner {
	instance := getVMUTaskMemoryScannerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSelfTaskAndOptions:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUTaskMemoryScanner{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSelfTaskAndOptions:"), options)
	return VMUTaskMemoryScannerFromID(rv)
}

func NewVMUTaskMemoryScannerWithTask(task uint32) VMUTaskMemoryScanner {
	instance := getVMUTaskMemoryScannerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUTaskMemoryScanner{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return VMUTaskMemoryScannerFromID(rv)
}

func NewVMUTaskMemoryScannerWithTaskOptions(task uint32, options uint64) VMUTaskMemoryScanner {
	instance := getVMUTaskMemoryScannerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUTaskMemoryScanner{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:options:"), task, options)
	return VMUTaskMemoryScannerFromID(rv)
}

func NewVMUTaskMemoryScannerWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) VMUTaskMemoryScanner {
	instance := getVMUTaskMemoryScannerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMUTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUTaskMemoryScanner{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:options:"), vMUTask, options)
	return VMUTaskMemoryScannerFromID(rv)
}

func (v VMUTaskMemoryScanner) _addSpecialNodesFromTask() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_addSpecialNodesFromTask"))
}

// AddSpecialNodesFromTask is an exported wrapper for the private method _addSpecialNodesFromTask.
func (v VMUTaskMemoryScanner) AddSpecialNodesFromTask() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_addSpecialNodesFromTask")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addSpecialNodesFromTask"}
		return err
	}
	v._addSpecialNodesFromTask()
	return nil
}

// CanAddSpecialNodesFromTask reports whether the receiver responds to the private selector _addSpecialNodesFromTask.
func (v VMUTaskMemoryScanner) CanAddSpecialNodesFromTask() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_addSpecialNodesFromTask"))
}
func (v VMUTaskMemoryScanner) _addThreadNodesFromTask() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_addThreadNodesFromTask"))
}

// AddThreadNodesFromTask is an exported wrapper for the private method _addThreadNodesFromTask.
func (v VMUTaskMemoryScanner) AddThreadNodesFromTask() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_addThreadNodesFromTask")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addThreadNodesFromTask"}
		return err
	}
	v._addThreadNodesFromTask()
	return nil
}

// CanAddThreadNodesFromTask reports whether the receiver responds to the private selector _addThreadNodesFromTask.
func (v VMUTaskMemoryScanner) CanAddThreadNodesFromTask() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_addThreadNodesFromTask"))
}
func (v VMUTaskMemoryScanner) _attemptIdentifySwiftMetadataBlocks() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_attemptIdentifySwiftMetadataBlocks"))
}

// AttemptIdentifySwiftMetadataBlocks is an exported wrapper for the private method _attemptIdentifySwiftMetadataBlocks.
func (v VMUTaskMemoryScanner) AttemptIdentifySwiftMetadataBlocks() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_attemptIdentifySwiftMetadataBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_attemptIdentifySwiftMetadataBlocks"}
		return err
	}
	v._attemptIdentifySwiftMetadataBlocks()
	return nil
}

// CanAttemptIdentifySwiftMetadataBlocks reports whether the receiver responds to the private selector _attemptIdentifySwiftMetadataBlocks.
func (v VMUTaskMemoryScanner) CanAttemptIdentifySwiftMetadataBlocks() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_attemptIdentifySwiftMetadataBlocks"))
}
func (v VMUTaskMemoryScanner) _buildRegionFirstBlockIndexOnPageArrays() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_buildRegionFirstBlockIndexOnPageArrays"))
}

// BuildRegionFirstBlockIndexOnPageArrays is an exported wrapper for the private method _buildRegionFirstBlockIndexOnPageArrays.
func (v VMUTaskMemoryScanner) BuildRegionFirstBlockIndexOnPageArrays() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_buildRegionFirstBlockIndexOnPageArrays")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_buildRegionFirstBlockIndexOnPageArrays"}
		return err
	}
	v._buildRegionFirstBlockIndexOnPageArrays()
	return nil
}

// CanBuildRegionFirstBlockIndexOnPageArrays reports whether the receiver responds to the private selector _buildRegionFirstBlockIndexOnPageArrays.
func (v VMUTaskMemoryScanner) CanBuildRegionFirstBlockIndexOnPageArrays() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_buildRegionFirstBlockIndexOnPageArrays"))
}
func (v VMUTaskMemoryScanner) _cachedVariantForGenericInfoVariantKey(info objectivec.IObject, key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_cachedVariantForGenericInfo:variantKey:"), info, key)
	return objectivec.Object{ID: rv}
}

// CachedVariantForGenericInfoVariantKey is an exported wrapper for the private method _cachedVariantForGenericInfoVariantKey.
func (v VMUTaskMemoryScanner) CachedVariantForGenericInfoVariantKey(info objectivec.IObject, key uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_cachedVariantForGenericInfo:variantKey:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_cachedVariantForGenericInfo:variantKey:"}
		return nil, err
	}
	return v._cachedVariantForGenericInfoVariantKey(info, key), nil
}

// CanCachedVariantForGenericInfoVariantKey reports whether the receiver responds to the private selector _cachedVariantForGenericInfo:variantKey:.
func (v VMUTaskMemoryScanner) CanCachedVariantForGenericInfoVariantKey() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_cachedVariantForGenericInfo:variantKey:"))
}
func (v VMUTaskMemoryScanner) _callRemoteMallocEnumeratorsErrorBlock(enumerators uint32, error_ *objc.ID, block VoidHandler) bool {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_callRemoteMallocEnumerators:error:block:"), enumerators, error_, _block2)
	return rv
}

// CallRemoteMallocEnumeratorsErrorBlock is an exported wrapper for the private method _callRemoteMallocEnumeratorsErrorBlock.
func (v VMUTaskMemoryScanner) CallRemoteMallocEnumeratorsErrorBlock(enumerators uint32, error_ *objc.ID, block VoidHandler) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_callRemoteMallocEnumerators:error:block:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_callRemoteMallocEnumerators:error:block:"}
		return false, err
	}
	return v._callRemoteMallocEnumeratorsErrorBlock(enumerators, error_, block), nil
}

// CanCallRemoteMallocEnumeratorsErrorBlock reports whether the receiver responds to the private selector _callRemoteMallocEnumerators:error:block:.
func (v VMUTaskMemoryScanner) CanCallRemoteMallocEnumeratorsErrorBlock() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_callRemoteMallocEnumerators:error:block:"))
}
func (v VMUTaskMemoryScanner) _destroyLinearClassInfos() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_destroyLinearClassInfos"))
}

// DestroyLinearClassInfos is an exported wrapper for the private method _destroyLinearClassInfos.
func (v VMUTaskMemoryScanner) DestroyLinearClassInfos() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_destroyLinearClassInfos")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_destroyLinearClassInfos"}
		return err
	}
	v._destroyLinearClassInfos()
	return nil
}

// CanDestroyLinearClassInfos reports whether the receiver responds to the private selector _destroyLinearClassInfos.
func (v VMUTaskMemoryScanner) CanDestroyLinearClassInfos() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_destroyLinearClassInfos"))
}
func (v VMUTaskMemoryScanner) _findMarkedAbandonedBlocks() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_findMarkedAbandonedBlocks"))
}

// FindMarkedAbandonedBlocks is an exported wrapper for the private method _findMarkedAbandonedBlocks.
func (v VMUTaskMemoryScanner) FindMarkedAbandonedBlocks() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_findMarkedAbandonedBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_findMarkedAbandonedBlocks"}
		return err
	}
	v._findMarkedAbandonedBlocks()
	return nil
}

// CanFindMarkedAbandonedBlocks reports whether the receiver responds to the private selector _findMarkedAbandonedBlocks.
func (v VMUTaskMemoryScanner) CanFindMarkedAbandonedBlocks() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_findMarkedAbandonedBlocks"))
}
func (v VMUTaskMemoryScanner) _findSwiftClassesInExclaveCore() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_findSwiftClassesInExclaveCore"))
}

// FindSwiftClassesInExclaveCore is an exported wrapper for the private method _findSwiftClassesInExclaveCore.
func (v VMUTaskMemoryScanner) FindSwiftClassesInExclaveCore() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_findSwiftClassesInExclaveCore")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_findSwiftClassesInExclaveCore"}
		return err
	}
	v._findSwiftClassesInExclaveCore()
	return nil
}

// CanFindSwiftClassesInExclaveCore reports whether the receiver responds to the private selector _findSwiftClassesInExclaveCore.
func (v VMUTaskMemoryScanner) CanFindSwiftClassesInExclaveCore() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_findSwiftClassesInExclaveCore"))
}
func (v VMUTaskMemoryScanner) _generateMetadataClassInfoIsaIndexes() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_generateMetadataClassInfoIsaIndexes"))
}

// GenerateMetadataClassInfoIsaIndexes is an exported wrapper for the private method _generateMetadataClassInfoIsaIndexes.
func (v VMUTaskMemoryScanner) GenerateMetadataClassInfoIsaIndexes() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_generateMetadataClassInfoIsaIndexes")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_generateMetadataClassInfoIsaIndexes"}
		return err
	}
	v._generateMetadataClassInfoIsaIndexes()
	return nil
}

// CanGenerateMetadataClassInfoIsaIndexes reports whether the receiver responds to the private selector _generateMetadataClassInfoIsaIndexes.
func (v VMUTaskMemoryScanner) CanGenerateMetadataClassInfoIsaIndexes() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_generateMetadataClassInfoIsaIndexes"))
}
func (v VMUTaskMemoryScanner) _identifyAdditionalSwiftMetadataBlocks() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_identifyAdditionalSwiftMetadataBlocks"))
}

// IdentifyAdditionalSwiftMetadataBlocks is an exported wrapper for the private method _identifyAdditionalSwiftMetadataBlocks.
func (v VMUTaskMemoryScanner) IdentifyAdditionalSwiftMetadataBlocks() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_identifyAdditionalSwiftMetadataBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyAdditionalSwiftMetadataBlocks"}
		return err
	}
	v._identifyAdditionalSwiftMetadataBlocks()
	return nil
}

// CanIdentifyAdditionalSwiftMetadataBlocks reports whether the receiver responds to the private selector _identifyAdditionalSwiftMetadataBlocks.
func (v VMUTaskMemoryScanner) CanIdentifyAdditionalSwiftMetadataBlocks() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_identifyAdditionalSwiftMetadataBlocks"))
}
func (v VMUTaskMemoryScanner) _identifyAllocations() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_identifyAllocations"))
}

// IdentifyAllocations is an exported wrapper for the private method _identifyAllocations.
func (v VMUTaskMemoryScanner) IdentifyAllocations() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_identifyAllocations")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyAllocations"}
		return err
	}
	v._identifyAllocations()
	return nil
}

// CanIdentifyAllocations reports whether the receiver responds to the private selector _identifyAllocations.
func (v VMUTaskMemoryScanner) CanIdentifyAllocations() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_identifyAllocations"))
}
func (v VMUTaskMemoryScanner) _identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable"))
}

// IdentifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable is an exported wrapper for the private method _identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable.
func (v VMUTaskMemoryScanner) IdentifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable"}
		return err
	}
	v._identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable()
	return nil
}

// CanIdentifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable reports whether the receiver responds to the private selector _identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable.
func (v VMUTaskMemoryScanner) CanIdentifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable"))
}
func (v VMUTaskMemoryScanner) _identifyNonObjectsPointedToByTypedIvars() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_identifyNonObjectsPointedToByTypedIvars"))
}

// IdentifyNonObjectsPointedToByTypedIvars is an exported wrapper for the private method _identifyNonObjectsPointedToByTypedIvars.
func (v VMUTaskMemoryScanner) IdentifyNonObjectsPointedToByTypedIvars() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_identifyNonObjectsPointedToByTypedIvars")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyNonObjectsPointedToByTypedIvars"}
		return err
	}
	v._identifyNonObjectsPointedToByTypedIvars()
	return nil
}

// CanIdentifyNonObjectsPointedToByTypedIvars reports whether the receiver responds to the private selector _identifyNonObjectsPointedToByTypedIvars.
func (v VMUTaskMemoryScanner) CanIdentifyNonObjectsPointedToByTypedIvars() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_identifyNonObjectsPointedToByTypedIvars"))
}
func (v VMUTaskMemoryScanner) _identifyNonObjectsPointingToSwiftMetadata() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_identifyNonObjectsPointingToSwiftMetadata"))
}

// IdentifyNonObjectsPointingToSwiftMetadata is an exported wrapper for the private method _identifyNonObjectsPointingToSwiftMetadata.
func (v VMUTaskMemoryScanner) IdentifyNonObjectsPointingToSwiftMetadata() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_identifyNonObjectsPointingToSwiftMetadata")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyNonObjectsPointingToSwiftMetadata"}
		return err
	}
	v._identifyNonObjectsPointingToSwiftMetadata()
	return nil
}

// CanIdentifyNonObjectsPointingToSwiftMetadata reports whether the receiver responds to the private selector _identifyNonObjectsPointingToSwiftMetadata.
func (v VMUTaskMemoryScanner) CanIdentifyNonObjectsPointingToSwiftMetadata() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_identifyNonObjectsPointingToSwiftMetadata"))
}
func (v VMUTaskMemoryScanner) _identifyNonObjectsUsingStackBacktrace() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_identifyNonObjectsUsingStackBacktrace"))
}

// IdentifyNonObjectsUsingStackBacktrace is an exported wrapper for the private method _identifyNonObjectsUsingStackBacktrace.
func (v VMUTaskMemoryScanner) IdentifyNonObjectsUsingStackBacktrace() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_identifyNonObjectsUsingStackBacktrace")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyNonObjectsUsingStackBacktrace"}
		return err
	}
	v._identifyNonObjectsUsingStackBacktrace()
	return nil
}

// CanIdentifyNonObjectsUsingStackBacktrace reports whether the receiver responds to the private selector _identifyNonObjectsUsingStackBacktrace.
func (v VMUTaskMemoryScanner) CanIdentifyNonObjectsUsingStackBacktrace() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_identifyNonObjectsUsingStackBacktrace"))
}
func (v VMUTaskMemoryScanner) _identifyObjCClassStructureBlocks() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_identifyObjCClassStructureBlocks"))
}

// IdentifyObjCClassStructureBlocks is an exported wrapper for the private method _identifyObjCClassStructureBlocks.
func (v VMUTaskMemoryScanner) IdentifyObjCClassStructureBlocks() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_identifyObjCClassStructureBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyObjCClassStructureBlocks"}
		return err
	}
	v._identifyObjCClassStructureBlocks()
	return nil
}

// CanIdentifyObjCClassStructureBlocks reports whether the receiver responds to the private selector _identifyObjCClassStructureBlocks.
func (v VMUTaskMemoryScanner) CanIdentifyObjCClassStructureBlocks() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_identifyObjCClassStructureBlocks"))
}
func (v VMUTaskMemoryScanner) _identifyObjectsUsingIsaPointers() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_identifyObjectsUsingIsaPointers"))
}

// IdentifyObjectsUsingIsaPointers is an exported wrapper for the private method _identifyObjectsUsingIsaPointers.
func (v VMUTaskMemoryScanner) IdentifyObjectsUsingIsaPointers() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_identifyObjectsUsingIsaPointers")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyObjectsUsingIsaPointers"}
		return err
	}
	v._identifyObjectsUsingIsaPointers()
	return nil
}

// CanIdentifyObjectsUsingIsaPointers reports whether the receiver responds to the private selector _identifyObjectsUsingIsaPointers.
func (v VMUTaskMemoryScanner) CanIdentifyObjectsUsingIsaPointers() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_identifyObjectsUsingIsaPointers"))
}
func (v VMUTaskMemoryScanner) _identifySwiftAsyncTaskSlabs() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_identifySwiftAsyncTaskSlabs"))
}

// IdentifySwiftAsyncTaskSlabs is an exported wrapper for the private method _identifySwiftAsyncTaskSlabs.
func (v VMUTaskMemoryScanner) IdentifySwiftAsyncTaskSlabs() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_identifySwiftAsyncTaskSlabs")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifySwiftAsyncTaskSlabs"}
		return err
	}
	v._identifySwiftAsyncTaskSlabs()
	return nil
}

// CanIdentifySwiftAsyncTaskSlabs reports whether the receiver responds to the private selector _identifySwiftAsyncTaskSlabs.
func (v VMUTaskMemoryScanner) CanIdentifySwiftAsyncTaskSlabs() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_identifySwiftAsyncTaskSlabs"))
}
func (v VMUTaskMemoryScanner) _identifySwiftTypeNameCache() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_identifySwiftTypeNameCache"))
}

// IdentifySwiftTypeNameCache is an exported wrapper for the private method _identifySwiftTypeNameCache.
func (v VMUTaskMemoryScanner) IdentifySwiftTypeNameCache() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_identifySwiftTypeNameCache")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifySwiftTypeNameCache"}
		return err
	}
	v._identifySwiftTypeNameCache()
	return nil
}

// CanIdentifySwiftTypeNameCache reports whether the receiver responds to the private selector _identifySwiftTypeNameCache.
func (v VMUTaskMemoryScanner) CanIdentifySwiftTypeNameCache() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_identifySwiftTypeNameCache"))
}
func (v VMUTaskMemoryScanner) _identifyXPCDictionaryStorageReferencedByBlock(block *VMUBlockNode) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_identifyXPCDictionaryStorageReferencedByBlock:"), unsafe.Pointer(block))
}

// IdentifyXPCDictionaryStorageReferencedByBlock is an exported wrapper for the private method _identifyXPCDictionaryStorageReferencedByBlock.
func (v VMUTaskMemoryScanner) IdentifyXPCDictionaryStorageReferencedByBlock(block *VMUBlockNode) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_identifyXPCDictionaryStorageReferencedByBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyXPCDictionaryStorageReferencedByBlock:"}
		return err
	}
	v._identifyXPCDictionaryStorageReferencedByBlock(block)
	return nil
}

// CanIdentifyXPCDictionaryStorageReferencedByBlock reports whether the receiver responds to the private selector _identifyXPCDictionaryStorageReferencedByBlock:.
func (v VMUTaskMemoryScanner) CanIdentifyXPCDictionaryStorageReferencedByBlock() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_identifyXPCDictionaryStorageReferencedByBlock:"))
}
func (v VMUTaskMemoryScanner) _indexForClassInfo(info objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("_indexForClassInfo:"), info)
	return rv
}

// IndexForClassInfo is an exported wrapper for the private method _indexForClassInfo.
func (v VMUTaskMemoryScanner) IndexForClassInfo(info objectivec.IObject) (uint32, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_indexForClassInfo:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_indexForClassInfo:"}
		return 0, err
	}
	return v._indexForClassInfo(info), nil
}

// CanIndexForClassInfo reports whether the receiver responds to the private selector _indexForClassInfo:.
func (v VMUTaskMemoryScanner) CanIndexForClassInfo() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_indexForClassInfo:"))
}
func (v VMUTaskMemoryScanner) _initWithTaskOptions(task uint32, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithTask:options:"), task, options)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) _initializeRegionMallocBlockCounts() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_initializeRegionMallocBlockCounts"))
}

// InitializeRegionMallocBlockCounts is an exported wrapper for the private method _initializeRegionMallocBlockCounts.
func (v VMUTaskMemoryScanner) InitializeRegionMallocBlockCounts() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initializeRegionMallocBlockCounts")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initializeRegionMallocBlockCounts"}
		return err
	}
	v._initializeRegionMallocBlockCounts()
	return nil
}

// CanInitializeRegionMallocBlockCounts reports whether the receiver responds to the private selector _initializeRegionMallocBlockCounts.
func (v VMUTaskMemoryScanner) CanInitializeRegionMallocBlockCounts() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initializeRegionMallocBlockCounts"))
}
func (v VMUTaskMemoryScanner) _lengthOfMappedFileOfRegion(region objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("_lengthOfMappedFileOfRegion:"), region)
	return rv
}

// LengthOfMappedFileOfRegion is an exported wrapper for the private method _lengthOfMappedFileOfRegion.
func (v VMUTaskMemoryScanner) LengthOfMappedFileOfRegion(region objectivec.IObject) (uint64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_lengthOfMappedFileOfRegion:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_lengthOfMappedFileOfRegion:"}
		return 0, err
	}
	return v._lengthOfMappedFileOfRegion(region), nil
}

// CanLengthOfMappedFileOfRegion reports whether the receiver responds to the private selector _lengthOfMappedFileOfRegion:.
func (v VMUTaskMemoryScanner) CanLengthOfMappedFileOfRegion() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_lengthOfMappedFileOfRegion:"))
}
func (v VMUTaskMemoryScanner) _nodeForAddressCheckMaxInteriorOffset(address uint64, offset bool) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("_nodeForAddress:checkMaxInteriorOffset:"), address, offset)
	return rv
}

// NodeForAddressCheckMaxInteriorOffset is an exported wrapper for the private method _nodeForAddressCheckMaxInteriorOffset.
func (v VMUTaskMemoryScanner) NodeForAddressCheckMaxInteriorOffset(address uint64, offset bool) (uint32, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_nodeForAddress:checkMaxInteriorOffset:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_nodeForAddress:checkMaxInteriorOffset:"}
		return 0, err
	}
	return v._nodeForAddressCheckMaxInteriorOffset(address, offset), nil
}

// CanNodeForAddressCheckMaxInteriorOffset reports whether the receiver responds to the private selector _nodeForAddress:checkMaxInteriorOffset:.
func (v VMUTaskMemoryScanner) CanNodeForAddressCheckMaxInteriorOffset() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_nodeForAddress:checkMaxInteriorOffset:"))
}
func (v VMUTaskMemoryScanner) _nodeIsPossibleSwiftMetadataHeapBlock(block uint32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_nodeIsPossibleSwiftMetadataHeapBlock:"), block)
	return rv
}

// NodeIsPossibleSwiftMetadataHeapBlock is an exported wrapper for the private method _nodeIsPossibleSwiftMetadataHeapBlock.
func (v VMUTaskMemoryScanner) NodeIsPossibleSwiftMetadataHeapBlock(block uint32) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_nodeIsPossibleSwiftMetadataHeapBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_nodeIsPossibleSwiftMetadataHeapBlock:"}
		return false, err
	}
	return v._nodeIsPossibleSwiftMetadataHeapBlock(block), nil
}

// CanNodeIsPossibleSwiftMetadataHeapBlock reports whether the receiver responds to the private selector _nodeIsPossibleSwiftMetadataHeapBlock:.
func (v VMUTaskMemoryScanner) CanNodeIsPossibleSwiftMetadataHeapBlock() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_nodeIsPossibleSwiftMetadataHeapBlock:"))
}
func (v VMUTaskMemoryScanner) _rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa(isa uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](v.ID, objc.Sel("_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:"), isa)
	return VMURange(rv)
}

// RangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa is an exported wrapper for the private method _rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa.
func (v VMUTaskMemoryScanner) RangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa(isa uint64) (VMURange, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:"}
		return VMURange{}, err
	}
	return v._rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa(isa), nil
}

// CanRangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa reports whether the receiver responds to the private selector _rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:.
func (v VMUTaskMemoryScanner) CanRangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:"))
}
func (v VMUTaskMemoryScanner) _readonlyRegionRanges() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_readonlyRegionRanges"))
	return objectivec.Object{ID: rv}
}

// ReadonlyRegionRanges is an exported wrapper for the private method _readonlyRegionRanges.
func (v VMUTaskMemoryScanner) ReadonlyRegionRanges() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_readonlyRegionRanges")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_readonlyRegionRanges"}
		return nil, err
	}
	return v._readonlyRegionRanges(), nil
}

// CanReadonlyRegionRanges reports whether the receiver responds to the private selector _readonlyRegionRanges.
func (v VMUTaskMemoryScanner) CanReadonlyRegionRanges() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_readonlyRegionRanges"))
}
func (v VMUTaskMemoryScanner) _recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel(slabs uint64, range_ VMURange, block uint64, block2 unsafe.Pointer, isa uint64, level uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_recursivelyIdentifySwiftAsyncTaskSlabs:containerRange:remoteBlock:mappedBlock:asyncTaskSlabMetadataIsa:nestingLevel:"), slabs, range_, block, block2, isa, level)
	return objectivec.Object{ID: rv}
}

// RecursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel is an exported wrapper for the private method _recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel.
func (v VMUTaskMemoryScanner) RecursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel(slabs uint64, range_ VMURange, block uint64, block2 unsafe.Pointer, isa uint64, level uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_recursivelyIdentifySwiftAsyncTaskSlabs:containerRange:remoteBlock:mappedBlock:asyncTaskSlabMetadataIsa:nestingLevel:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_recursivelyIdentifySwiftAsyncTaskSlabs:containerRange:remoteBlock:mappedBlock:asyncTaskSlabMetadataIsa:nestingLevel:"}
		return nil, err
	}
	return v._recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel(slabs, range_, block, block2, isa, level), nil
}

// CanRecursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel reports whether the receiver responds to the private selector _recursivelyIdentifySwiftAsyncTaskSlabs:containerRange:remoteBlock:mappedBlock:asyncTaskSlabMetadataIsa:nestingLevel:.
func (v VMUTaskMemoryScanner) CanRecursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_recursivelyIdentifySwiftAsyncTaskSlabs:containerRange:remoteBlock:mappedBlock:asyncTaskSlabMetadataIsa:nestingLevel:"))
}
func (v VMUTaskMemoryScanner) _registerVariantForGenericInfoVariantKey(variant objectivec.IObject, info objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_registerVariant:forGenericInfo:variantKey:"), variant, info, key)
}

// RegisterVariantForGenericInfoVariantKey is an exported wrapper for the private method _registerVariantForGenericInfoVariantKey.
func (v VMUTaskMemoryScanner) RegisterVariantForGenericInfoVariantKey(variant objectivec.IObject, info objectivec.IObject, key uint64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_registerVariant:forGenericInfo:variantKey:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_registerVariant:forGenericInfo:variantKey:"}
		return err
	}
	v._registerVariantForGenericInfoVariantKey(variant, info, key)
	return nil
}

// CanRegisterVariantForGenericInfoVariantKey reports whether the receiver responds to the private selector _registerVariant:forGenericInfo:variantKey:.
func (v VMUTaskMemoryScanner) CanRegisterVariantForGenericInfoVariantKey() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_registerVariant:forGenericInfo:variantKey:"))
}
func (v VMUTaskMemoryScanner) _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder VoidHandler) uint32 {
	_block2, _cleanup2 := NewVoidBlock(recorder)
	defer _cleanup2()
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:"), nodes, count, _block2)
	return rv
}

// RemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder is an exported wrapper for the private method _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder.
func (v VMUTaskMemoryScanner) RemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder VoidHandler) (uint32, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:"}
		return 0, err
	}
	return v._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes, count, recorder), nil
}

// CanRemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder reports whether the receiver responds to the private selector _removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:.
func (v VMUTaskMemoryScanner) CanRemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:"))
}
func (v VMUTaskMemoryScanner) _shortenScannableRangeOfMappedFile(file uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_shortenScannableRangeOfMappedFile:"), file)
}

// ShortenScannableRangeOfMappedFile is an exported wrapper for the private method _shortenScannableRangeOfMappedFile.
func (v VMUTaskMemoryScanner) ShortenScannableRangeOfMappedFile(file uint32) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_shortenScannableRangeOfMappedFile:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_shortenScannableRangeOfMappedFile:"}
		return err
	}
	v._shortenScannableRangeOfMappedFile(file)
	return nil
}

// CanShortenScannableRangeOfMappedFile reports whether the receiver responds to the private selector _shortenScannableRangeOfMappedFile:.
func (v VMUTaskMemoryScanner) CanShortenScannableRangeOfMappedFile() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_shortenScannableRangeOfMappedFile:"))
}
func (v VMUTaskMemoryScanner) _sortAndClassifyBlocks() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_sortAndClassifyBlocks"))
}

// SortAndClassifyBlocks is an exported wrapper for the private method _sortAndClassifyBlocks.
func (v VMUTaskMemoryScanner) SortAndClassifyBlocks() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_sortAndClassifyBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sortAndClassifyBlocks"}
		return err
	}
	v._sortAndClassifyBlocks()
	return nil
}

// CanSortAndClassifyBlocks reports whether the receiver responds to the private selector _sortAndClassifyBlocks.
func (v VMUTaskMemoryScanner) CanSortAndClassifyBlocks() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_sortAndClassifyBlocks"))
}
func (v VMUTaskMemoryScanner) _sortBlocks() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_sortBlocks"))
}

// SortBlocks is an exported wrapper for the private method _sortBlocks.
func (v VMUTaskMemoryScanner) SortBlocks() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_sortBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sortBlocks"}
		return err
	}
	v._sortBlocks()
	return nil
}

// CanSortBlocks reports whether the receiver responds to the private selector _sortBlocks.
func (v VMUTaskMemoryScanner) CanSortBlocks() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_sortBlocks"))
}
func (v VMUTaskMemoryScanner) _suspend() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_suspend"))
	return rv
}

// Suspend is an exported wrapper for the private method _suspend.
func (v VMUTaskMemoryScanner) Suspend() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_suspend")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_suspend"}
		return false, err
	}
	return v._suspend(), nil
}

// CanSuspend reports whether the receiver responds to the private selector _suspend.
func (v VMUTaskMemoryScanner) CanSuspend() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_suspend"))
}
func (v VMUTaskMemoryScanner) _untypedMallocBlockNodeReferencedFromAddress(address unsafe.Pointer) *VMUBlockNode {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("_untypedMallocBlockNodeReferencedFromAddress:"), address)
	return (*VMUBlockNode)(rv)
}

// UntypedMallocBlockNodeReferencedFromAddress is an exported wrapper for the private method _untypedMallocBlockNodeReferencedFromAddress.
func (v VMUTaskMemoryScanner) UntypedMallocBlockNodeReferencedFromAddress(address unsafe.Pointer) (*VMUBlockNode, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_untypedMallocBlockNodeReferencedFromAddress:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_untypedMallocBlockNodeReferencedFromAddress:"}
		return nil, err
	}
	return v._untypedMallocBlockNodeReferencedFromAddress(address), nil
}

// CanUntypedMallocBlockNodeReferencedFromAddress reports whether the receiver responds to the private selector _untypedMallocBlockNodeReferencedFromAddress:.
func (v VMUTaskMemoryScanner) CanUntypedMallocBlockNodeReferencedFromAddress() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_untypedMallocBlockNodeReferencedFromAddress:"))
}
func (v VMUTaskMemoryScanner) _updateLinearClassInfos() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_updateLinearClassInfos"))
}

// UpdateLinearClassInfos is an exported wrapper for the private method _updateLinearClassInfos.
func (v VMUTaskMemoryScanner) UpdateLinearClassInfos() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_updateLinearClassInfos")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateLinearClassInfos"}
		return err
	}
	v._updateLinearClassInfos()
	return nil
}

// CanUpdateLinearClassInfos reports whether the receiver responds to the private selector _updateLinearClassInfos.
func (v VMUTaskMemoryScanner) CanUpdateLinearClassInfos() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_updateLinearClassInfos"))
}
func (v VMUTaskMemoryScanner) _withOrderedNodeMapper(mapper VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(mapper)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_withOrderedNodeMapper:"), _block0)
}

// WithOrderedNodeMapper is an exported wrapper for the private method _withOrderedNodeMapper.
func (v VMUTaskMemoryScanner) WithOrderedNodeMapper(mapper VoidHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_withOrderedNodeMapper:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_withOrderedNodeMapper:"}
		return err
	}
	v._withOrderedNodeMapper(mapper)
	return nil
}

// CanWithOrderedNodeMapper reports whether the receiver responds to the private selector _withOrderedNodeMapper:.
func (v VMUTaskMemoryScanner) CanWithOrderedNodeMapper() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_withOrderedNodeMapper:"))
}
func (v VMUTaskMemoryScanner) _withReaderBlockForHeapEnumeration(enumeration VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(enumeration)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_withReaderBlockForHeapEnumeration:"), _block0)
}

// WithReaderBlockForHeapEnumeration is an exported wrapper for the private method _withReaderBlockForHeapEnumeration.
func (v VMUTaskMemoryScanner) WithReaderBlockForHeapEnumeration(enumeration VoidHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_withReaderBlockForHeapEnumeration:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_withReaderBlockForHeapEnumeration:"}
		return err
	}
	v._withReaderBlockForHeapEnumeration(enumeration)
	return nil
}

// CanWithReaderBlockForHeapEnumeration reports whether the receiver responds to the private selector _withReaderBlockForHeapEnumeration:.
func (v VMUTaskMemoryScanner) CanWithReaderBlockForHeapEnumeration() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_withReaderBlockForHeapEnumeration:"))
}
func (v VMUTaskMemoryScanner) AddAllNodesFromTaskWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("addAllNodesFromTaskWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addAllNodesFromTaskWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryScanner) AddMallocNodes(nodes objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addMallocNodes:"), nodes)
}
func (v VMUTaskMemoryScanner) AddMallocNodesFromTask() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addMallocNodesFromTask"))
}
func (v VMUTaskMemoryScanner) AddMallocNodesFromTaskWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("addMallocNodesFromTaskWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addMallocNodesFromTaskWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryScanner) AddRootNodesFromTask() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addRootNodesFromTask"))
}
func (v VMUTaskMemoryScanner) AddRootNodesFromTaskWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("addRootNodesFromTaskWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addRootNodesFromTaskWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryScanner) AddressIsInDataSegment(segment uint64) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("addressIsInDataSegment:"), segment)
	return rv
}
func (v VMUTaskMemoryScanner) ApplyTypeOverlayToMutableInfo(info objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("applyTypeOverlayToMutableInfo:"), info)
}
func (v VMUTaskMemoryScanner) ClassInfoForObjectAtAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForObjectAtAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) ClearCrashReporterInfoForMappedFileRegion() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("clearCrashReporterInfoForMappedFileRegion"))
}
func (v VMUTaskMemoryScanner) CopyUserMarked() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("copyUserMarked"))
	return rv
}
func (v VMUTaskMemoryScanner) DetachFromTask() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("detachFromTask"))
}
func (v VMUTaskMemoryScanner) DoesTargetProcessHaveObjCPatches() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("doesTargetProcessHaveObjCPatches"))
	return rv
}
func (v VMUTaskMemoryScanner) EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block VoidHandler) uint32 {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateMarkedObjects:withBlock:"), objects, _block1)
	return rv
}
func (v VMUTaskMemoryScanner) EnumerateNodesWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateNodesWithBlock:"), _block0)
	return rv
}
func (v VMUTaskMemoryScanner) EnumerateObjectsWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateObjectsWithBlock:"), _block0)
	return rv
}
func (v VMUTaskMemoryScanner) EnumerateReferencesWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateReferencesWithBlock:"), _block0)
	return rv
}
func (v VMUTaskMemoryScanner) EnumerateRegionsWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateRegionsWithBlock:"), _block0)
	return rv
}
func (v VMUTaskMemoryScanner) GetCachedScanInfoForClassWithIsaClassInfoScanCaches(isa uint32, info objectivec.IObject, caches *VMUScanLocationCacheRef) *VMUScanLocationCache {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("getCachedScanInfoForClassWithIsa:classInfo:scanCaches:"), isa, info, unsafe.Pointer(caches))
	return (*VMUScanLocationCache)(rv)
}
func (v VMUTaskMemoryScanner) HasLabelsForNodes() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasLabelsForNodes"))
	return rv
}
func (v VMUTaskMemoryScanner) LabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("ledgerValueForKey:keyExists:"), key, exists)
	return rv
}
func (v VMUTaskMemoryScanner) NodeForAddress(address uint64) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeForAddress:"), address)
	return rv
}
func (v VMUTaskMemoryScanner) PrintRuntimeMetadataInfo() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("printRuntimeMetadataInfo"))
}
func (v VMUTaskMemoryScanner) ProcessSnapshotGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processSnapshotGraph"))
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) ProcessSnapshotGraphWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processSnapshotGraphWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) RefineTypesWithOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("refineTypesWithOverlay:"), overlay)
}
func (v VMUTaskMemoryScanner) ScanNodesWithReferenceRecorder(recorder VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(recorder)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("scanNodesWithReferenceRecorder:"), _block0)
}
func (v VMUTaskMemoryScanner) SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress(address unsafe.Pointer, address2 unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setClassStructureFieldScanValueAtSourceAddress:toCorrectedAddress:"), address, address2)
}
func (v VMUTaskMemoryScanner) SetDyldSharedCacheMemoryMappingOverridesWithRegions(regions objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDyldSharedCacheMemoryMappingOverridesWithRegions:"), regions)
}
func (v VMUTaskMemoryScanner) SetNodeScanningLogger(logger VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(logger)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setNodeScanningLogger:"), _block0)
}
func (v VMUTaskMemoryScanner) SetReferenceScanningLogger(logger VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(logger)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setReferenceScanningLogger:"), _block0)
}
func (v VMUTaskMemoryScanner) ShortLabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("shortLabelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) UnmapAllRegions() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("unmapAllRegions"))
}
func (v VMUTaskMemoryScanner) ValidateAddressRangeForSwiftRemoteMirrorAllowUnusedSplitLibs(mirror VMURange, libs bool) *VMURegionNode {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("validateAddressRangeForSwiftRemoteMirror:allowUnusedSplitLibs:"), mirror, libs)
	return (*VMURegionNode)(rv)
}
func (v VMUTaskMemoryScanner) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) VmuVMRegionForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuVMRegionForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) WithContentForNodeBlock(node uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("withContentForNode:block:"), node, _block1)
}
func (v VMUTaskMemoryScanner) ZoneNameForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("zoneNameForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) ZoneNameForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("zoneNameForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) InitFullyWithTaskError(task uint32) (VMUTaskMemoryScanner, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initFullyWithTask:error:"), task, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VMUTaskMemoryScanner{}, foundation.NSErrorFrom(errorPtr)
	}
	return VMUTaskMemoryScannerFromID(rv), nil

}
func (v VMUTaskMemoryScanner) InitWithSelfTaskAndOptions(options uint64) VMUTaskMemoryScanner {
	rv := objc.SendIfResponds[VMUTaskMemoryScanner](v.ID, objc.Sel("initWithSelfTaskAndOptions:"), options)
	return rv
}
func (v VMUTaskMemoryScanner) InitWithTask(task uint32) VMUTaskMemoryScanner {
	rv := objc.SendIfResponds[VMUTaskMemoryScanner](v.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (v VMUTaskMemoryScanner) InitWithTaskOptions(task uint32, options uint64) VMUTaskMemoryScanner {
	rv := objc.SendIfResponds[VMUTaskMemoryScanner](v.ID, objc.Sel("initWithTask:options:"), task, options)
	return rv
}
func (v VMUTaskMemoryScanner) InitWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) VMUTaskMemoryScanner {
	rv := objc.SendIfResponds[VMUTaskMemoryScanner](v.ID, objc.Sel("initWithVMUTask:options:"), vMUTask, options)
	return rv
}

func (v VMUTaskMemoryScanner) AbandonedMarkingEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("abandonedMarkingEnabled"))
	return rv
}
func (v VMUTaskMemoryScanner) SetAbandonedMarkingEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAbandonedMarkingEnabled:"), value)
}
func (v VMUTaskMemoryScanner) BinaryImagesDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binaryImagesDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUTaskMemoryScanner) Blocks() *VMUBlockNode {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("blocks"))
	return (*VMUBlockNode)(rv)
}
func (v VMUTaskMemoryScanner) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUTaskMemoryScanner) DebugTimer() IVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugTimer"))
	return VMUDebugTimerFromID(objc.ID(rv))
}
func (v VMUTaskMemoryScanner) SetDebugTimer(value IVMUDebugTimer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDebugTimer:"), value)
}
func (v VMUTaskMemoryScanner) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUTaskMemoryScanner) ExactScanningEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("exactScanningEnabled"))
	return rv
}
func (v VMUTaskMemoryScanner) SetExactScanningEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setExactScanningEnabled:"), value)
}
func (v VMUTaskMemoryScanner) ExecutablePath() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("executablePath"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUTaskMemoryScanner) HasClassInfosDerivedFromStackBacktraces() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasClassInfosDerivedFromStackBacktraces"))
	return rv
}
func (v VMUTaskMemoryScanner) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}
func (v VMUTaskMemoryScanner) IdleExitStatus() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("idleExitStatus"))
	return rv
}
func (v VMUTaskMemoryScanner) Is64bit() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("is64bit"))
	return rv
}
func (v VMUTaskMemoryScanner) IsTranslatedByRosetta() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isTranslatedByRosetta"))
	return rv
}
func (v VMUTaskMemoryScanner) KernelPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("kernelPageSize"))
	return rv
}
func (v VMUTaskMemoryScanner) Ledger() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("ledger"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (v VMUTaskMemoryScanner) MallocEnumerationShouldFail() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("mallocEnumerationShouldFail"))
	return rv
}
func (v VMUTaskMemoryScanner) SetMallocEnumerationShouldFail(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setMallocEnumerationShouldFail:"), value)
}
func (v VMUTaskMemoryScanner) MallocNodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("mallocNodeCount"))
	return rv
}
func (v VMUTaskMemoryScanner) MaxInteriorOffset() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("maxInteriorOffset"))
	return rv
}
func (v VMUTaskMemoryScanner) SetMaxInteriorOffset(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setMaxInteriorOffset:"), value)
}
func (v VMUTaskMemoryScanner) MemoryCache() IVMUTaskMemoryCache {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("memoryCache"))
	return VMUTaskMemoryCacheFromID(objc.ID(rv))
}
func (v VMUTaskMemoryScanner) NodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeCount"))
	return rv
}
func (v VMUTaskMemoryScanner) NodeNamespaceSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeNamespaceSize"))
	return rv
}
func (v VMUTaskMemoryScanner) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (v VMUTaskMemoryScanner) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (v VMUTaskMemoryScanner) ObjectIdentifier() IVMUObjectIdentifier {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("objectIdentifier"))
	return VMUObjectIdentifierFromID(objc.ID(rv))
}
func (v VMUTaskMemoryScanner) PhysicalFootprint() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("physicalFootprint"))
	return rv
}
func (v VMUTaskMemoryScanner) PhysicalFootprintPeak() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("physicalFootprintPeak"))
	return rv
}
func (v VMUTaskMemoryScanner) Pid() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("pid"))
	return rv
}
func (v VMUTaskMemoryScanner) ProcessDescriptionString() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processDescriptionString"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUTaskMemoryScanner) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUTaskMemoryScanner) RealizedClasses() IVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("realizedClasses"))
	return VMUClassInfoMapFromID(objc.ID(rv))
}
func (v VMUTaskMemoryScanner) RecordRuntimeMetadataChunkInfo() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("recordRuntimeMetadataChunkInfo"))
	return rv
}
func (v VMUTaskMemoryScanner) SetRecordRuntimeMetadataChunkInfo(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setRecordRuntimeMetadataChunkInfo:"), value)
}
func (v VMUTaskMemoryScanner) RegionCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("regionCount"))
	return rv
}
func (v VMUTaskMemoryScanner) RegionIdentifier() IVMUVMRegionIdentifier {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("regionIdentifier"))
	return VMUVMRegionIdentifierFromID(objc.ID(rv))
}
func (v VMUTaskMemoryScanner) Regions() *VMURegionNode {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("regions"))
	return (*VMURegionNode)(rv)
}
func (v VMUTaskMemoryScanner) ScanOverlay() IVMUScanOverlay {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("scanOverlay"))
	return VMUScanOverlayFromID(objc.ID(rv))
}
func (v VMUTaskMemoryScanner) ScanningMask() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("scanningMask"))
	return rv
}
func (v VMUTaskMemoryScanner) SetScanningMask(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setScanningMask:"), value)
}
func (v VMUTaskMemoryScanner) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (v VMUTaskMemoryScanner) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (v VMUTaskMemoryScanner) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}
func (v VMUTaskMemoryScanner) SuspendTimeContinuous() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("suspendTimeContinuous"))
	return rv
}
func (v VMUTaskMemoryScanner) Task() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("task"))
	return rv
}
func (v VMUTaskMemoryScanner) ThreadCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("threadCount"))
	return rv
}
func (v VMUTaskMemoryScanner) VmPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("vmPageSize"))
	return rv
}
func (v VMUTaskMemoryScanner) VmuTask() IVMUTask {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuTask"))
	return VMUTaskFromID(objc.ID(rv))
}
func (v VMUTaskMemoryScanner) ZoneCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("zoneCount"))
	return rv
}

// _callRemoteMallocEnumeratorsErrorBlockSync is a synchronous wrapper around [VMUTaskMemoryScanner._callRemoteMallocEnumeratorsErrorBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUTaskMemoryScanner) _callRemoteMallocEnumeratorsErrorBlockSync(ctx context.Context, enumerators uint32, error_ *objc.ID) error {
	done := objcresult.New(func(*struct{}) {})
	v._callRemoteMallocEnumeratorsErrorBlock(enumerators, error_, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorderSync is a synchronous wrapper around [VMUTaskMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUTaskMemoryScanner) _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorderSync(ctx context.Context, nodes *uint32, count uint32) error {
	done := objcresult.New(func(*struct{}) {})
	v._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes, count, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _withOrderedNodeMapperSync is a synchronous wrapper around [VMUTaskMemoryScanner._withOrderedNodeMapper].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUTaskMemoryScanner) _withOrderedNodeMapperSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v._withOrderedNodeMapper(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _withReaderBlockForHeapEnumerationSync is a synchronous wrapper around [VMUTaskMemoryScanner._withReaderBlockForHeapEnumeration].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUTaskMemoryScanner) _withReaderBlockForHeapEnumerationSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v._withReaderBlockForHeapEnumeration(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateMarkedObjectsWithBlockSync is a synchronous wrapper around [VMUTaskMemoryScanner.EnumerateMarkedObjectsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUTaskMemoryScanner) EnumerateMarkedObjectsWithBlockSync(ctx context.Context, objects unsafe.Pointer) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateMarkedObjectsWithBlock(objects, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateNodesWithBlockSync is a synchronous wrapper around [VMUTaskMemoryScanner.EnumerateNodesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUTaskMemoryScanner) EnumerateNodesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateNodesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateObjectsWithBlockSync is a synchronous wrapper around [VMUTaskMemoryScanner.EnumerateObjectsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUTaskMemoryScanner) EnumerateObjectsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateObjectsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateReferencesWithBlockSync is a synchronous wrapper around [VMUTaskMemoryScanner.EnumerateReferencesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUTaskMemoryScanner) EnumerateReferencesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateReferencesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateRegionsWithBlockSync is a synchronous wrapper around [VMUTaskMemoryScanner.EnumerateRegionsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUTaskMemoryScanner) EnumerateRegionsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateRegionsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// ScanNodesWithReferenceRecorderSync is a synchronous wrapper around [VMUTaskMemoryScanner.ScanNodesWithReferenceRecorder].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUTaskMemoryScanner) ScanNodesWithReferenceRecorderSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.ScanNodesWithReferenceRecorder(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetNodeScanningLoggerSync is a synchronous wrapper around [VMUTaskMemoryScanner.SetNodeScanningLogger].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUTaskMemoryScanner) SetNodeScanningLoggerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.SetNodeScanningLogger(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetReferenceScanningLoggerSync is a synchronous wrapper around [VMUTaskMemoryScanner.SetReferenceScanningLogger].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUTaskMemoryScanner) SetReferenceScanningLoggerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.SetReferenceScanningLogger(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// WithContentForNodeBlockSync is a synchronous wrapper around [VMUTaskMemoryScanner.WithContentForNodeBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUTaskMemoryScanner) WithContentForNodeBlockSync(ctx context.Context, node uint32) error {
	done := objcresult.New(func(*struct{}) {})
	v.WithContentForNodeBlock(node, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
