// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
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
//   - [VMUTaskMemoryScanner.CopyUserMarked]
//   - [VMUTaskMemoryScanner.VmuVMRegionForAddress]
//   - [VMUTaskMemoryScanner.VmuVMRegionForNode]
//   - [VMUTaskMemoryScanner.AddRootNodesFromTaskWithError]
//   - [VMUTaskMemoryScanner.ShortLabelForNode]
//   - [VMUTaskMemoryScanner.LabelForNode]
//   - [VMUTaskMemoryScanner._indexForClassInfo]
//   - [VMUTaskMemoryScanner._recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel]
//   - [VMUTaskMemoryScanner._lengthOfMappedFileOfRegion]
//   - [VMUTaskMemoryScanner.NodeDetails]
//   - [VMUTaskMemoryScanner._identifySwiftTypeNameCache]
//   - [VMUTaskMemoryScanner._shortenScannableRangeOfMappedFile]
//   - [VMUTaskMemoryScanner.AddRootNodesFromTask]
//   - [VMUTaskMemoryScanner._initWithTaskOptions]
//   - [VMUTaskMemoryScanner.DetachFromTask]
//   - [VMUTaskMemoryScanner._readonlyRegionRanges]
//   - [VMUTaskMemoryScanner.ZoneNameForNode]
//   - [VMUTaskMemoryScanner._findSwiftClassesInExclaveCore]
//   - [VMUTaskMemoryScanner.WithContentForNodeBlock]
//   - [VMUTaskMemoryScanner._rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa]
//   - [VMUTaskMemoryScanner._callRemoteMallocEnumeratorsErrorBlock]
//   - [VMUTaskMemoryScanner.DoesTargetProcessHaveObjCPatches]
//   - [VMUTaskMemoryScanner._identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable]
//   - [VMUTaskMemoryScanner.UnmapAllRegions]
//   - [VMUTaskMemoryScanner._identifyNonObjectsUsingStackBacktrace]
//   - [VMUTaskMemoryScanner.EnumerateObjectsWithBlock]
//   - [VMUTaskMemoryScanner._identifySwiftAsyncTaskSlabs]
//   - [VMUTaskMemoryScanner.GetCachedScanInfoForClassWithIsaClassInfoScanCaches]
//   - [VMUTaskMemoryScanner._registerVariantForGenericInfoVariantKey]
//   - [VMUTaskMemoryScanner.AddAllNodesFromTaskWithError]
//   - [VMUTaskMemoryScanner._addThreadNodesFromTask]
//   - [VMUTaskMemoryScanner.HasLabelsForNodes]
//   - [VMUTaskMemoryScanner._nodeForAddressCheckMaxInteriorOffset]
//   - [VMUTaskMemoryScanner.ClassInfoForObjectAtAddress]
//   - [VMUTaskMemoryScanner._sortBlocks]
//   - [VMUTaskMemoryScanner.ProcessSnapshotGraphWithOptions]
//   - [VMUTaskMemoryScanner._identifyObjectsUsingIsaPointers]
//   - [VMUTaskMemoryScanner._findMarkedAbandonedBlocks]
//   - [VMUTaskMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [VMUTaskMemoryScanner._untypedMallocBlockNodeReferencedFromAddress]
//   - [VMUTaskMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [VMUTaskMemoryScanner._identifyXPCDictionaryStorageReferencedByBlock]
//   - [VMUTaskMemoryScanner.EnumerateRegionsWithBlock]
//   - [VMUTaskMemoryScanner.AddressIsInDataSegment]
//   - [VMUTaskMemoryScanner.ValidateAddressRangeForSwiftRemoteMirrorAllowUnusedSplitLibs]
//   - [VMUTaskMemoryScanner._identifyObjCClassStructureBlocks]
//   - [VMUTaskMemoryScanner.ProcessSnapshotGraph]
//   - [VMUTaskMemoryScanner.ClearCrashReporterInfoForMappedFileRegion]
//   - [VMUTaskMemoryScanner.ApplyTypeOverlayToMutableInfo]
//   - [VMUTaskMemoryScanner._updateLinearClassInfos]
//   - [VMUTaskMemoryScanner._withOrderedNodeMapper]
//   - [VMUTaskMemoryScanner._identifyAllocations]
//   - [VMUTaskMemoryScanner.EnumerateReferencesWithBlock]
//   - [VMUTaskMemoryScanner._identifyNonObjectsPointedToByTypedIvars]
//   - [VMUTaskMemoryScanner.SetReferenceScanningLogger]
//   - [VMUTaskMemoryScanner.AddMallocNodesFromTask]
//   - [VMUTaskMemoryScanner.AddMallocNodesFromTaskWithError]
//   - [VMUTaskMemoryScanner.LedgerValueForKeyKeyExists]
//   - [VMUTaskMemoryScanner._suspend]
//   - [VMUTaskMemoryScanner.PrintRuntimeMetadataInfo]
//   - [VMUTaskMemoryScanner._initializeRegionMallocBlockCounts]
//   - [VMUTaskMemoryScanner.ZoneNameForIndex]
//   - [VMUTaskMemoryScanner.SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress]
//   - [VMUTaskMemoryScanner._withReaderBlockForHeapEnumeration]
//   - [VMUTaskMemoryScanner.NodeForAddress]
//   - [VMUTaskMemoryScanner._sortAndClassifyBlocks]
//   - [VMUTaskMemoryScanner.RefineTypesWithOverlay]
//   - [VMUTaskMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [VMUTaskMemoryScanner.Dealloc]
//   - [VMUTaskMemoryScanner._buildRegionFirstBlockIndexOnPageArrays]
//   - [VMUTaskMemoryScanner.EnumerateNodesWithBlock]
//   - [VMUTaskMemoryScanner.AddMallocNodes]
//   - [VMUTaskMemoryScanner._addSpecialNodesFromTask]
//   - [VMUTaskMemoryScanner._cachedVariantForGenericInfoVariantKey]
//   - [VMUTaskMemoryScanner._destroyLinearClassInfos]
//   - [VMUTaskMemoryScanner._identifyNonObjectsPointingToSwiftMetadata]
//   - [VMUTaskMemoryScanner.SetNodeScanningLogger]
//   - [VMUTaskMemoryScanner.MapDyldSharedCacheFromTargetWithRegions]
//   - [VMUTaskMemoryScanner.InitWithVMUTaskOptions]
//   - [VMUTaskMemoryScanner.InitWithSelfTaskAndOptions]
//   - [VMUTaskMemoryScanner.InitWithTask]
//   - [VMUTaskMemoryScanner.InitWithTaskOptions]
//   - [VMUTaskMemoryScanner.InitFullyWithTaskError]
//   - [VMUTaskMemoryScanner.SuspendTimeContinuous]
//   - [VMUTaskMemoryScanner.MemoryCache]
//   - [VMUTaskMemoryScanner.ObjectIdentifier]
//   - [VMUTaskMemoryScanner.RegionIdentifier]
//   - [VMUTaskMemoryScanner.ScanOverlay]
//   - [VMUTaskMemoryScanner.MallocEnumerationShouldFail]
//   - [VMUTaskMemoryScanner.SetMallocEnumerationShouldFail]
//   - [VMUTaskMemoryScanner.Regions]
//   - [VMUTaskMemoryScanner.Blocks]
//   - [VMUTaskMemoryScanner.AbandonedMarkingEnabled]
//   - [VMUTaskMemoryScanner.SetAbandonedMarkingEnabled]
//   - [VMUTaskMemoryScanner.RecordRuntimeMetadataChunkInfo]
//   - [VMUTaskMemoryScanner.SetRecordRuntimeMetadataChunkInfo]
//   - [VMUTaskMemoryScanner.ExactScanningEnabled]
//   - [VMUTaskMemoryScanner.SetExactScanningEnabled]
//   - [VMUTaskMemoryScanner.MaxInteriorOffset]
//   - [VMUTaskMemoryScanner.SetMaxInteriorOffset]
//   - [VMUTaskMemoryScanner.ScanningMask]
//   - [VMUTaskMemoryScanner.SetScanningMask]
//   - [VMUTaskMemoryScanner.DebugTimer]
//   - [VMUTaskMemoryScanner.SetDebugTimer]
//   - [VMUTaskMemoryScanner.ShowRawClassNames]
//   - [VMUTaskMemoryScanner.SetShowRawClassNames]
//   - [VMUTaskMemoryScanner.ObjectContentLevel]
//   - [VMUTaskMemoryScanner.SetObjectContentLevel]
//   - [VMUTaskMemoryScanner.NodeCount]
//   - [VMUTaskMemoryScanner.ZoneCount]
//   - [VMUTaskMemoryScanner.MallocNodeCount]
//   - [VMUTaskMemoryScanner.RealizedClasses]
//   - [VMUTaskMemoryScanner.Task]
//   - [VMUTaskMemoryScanner.VmuTask]
//   - [VMUTaskMemoryScanner.Pid]
//   - [VMUTaskMemoryScanner.Is64bit]
//   - [VMUTaskMemoryScanner.IsTranslatedByRosetta]
//   - [VMUTaskMemoryScanner.VmPageSize]
//   - [VMUTaskMemoryScanner.KernelPageSize]
//   - [VMUTaskMemoryScanner.HasClassInfosDerivedFromStackBacktraces]
//   - [VMUTaskMemoryScanner.RegionCount]
//   - [VMUTaskMemoryScanner.NodeNamespaceSize]
//   - [VMUTaskMemoryScanner.ProcessName]
//   - [VMUTaskMemoryScanner.ProcessDescriptionString]
//   - [VMUTaskMemoryScanner.ExecutablePath]
//   - [VMUTaskMemoryScanner.BinaryImagesDescription]
//   - [VMUTaskMemoryScanner.PhysicalFootprint]
//   - [VMUTaskMemoryScanner.PhysicalFootprintPeak]
//   - [VMUTaskMemoryScanner.Ledger]
//   - [VMUTaskMemoryScanner.IdleExitStatus]
//   - [VMUTaskMemoryScanner.Hash]
//   - [VMUTaskMemoryScanner.Superclass]
//   - [VMUTaskMemoryScanner.Description]
//   - [VMUTaskMemoryScanner.DebugDescription]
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
//   - [IVMUTaskMemoryScanner.CopyUserMarked]
//   - [IVMUTaskMemoryScanner.VmuVMRegionForAddress]
//   - [IVMUTaskMemoryScanner.VmuVMRegionForNode]
//   - [IVMUTaskMemoryScanner.AddRootNodesFromTaskWithError]
//   - [IVMUTaskMemoryScanner.ShortLabelForNode]
//   - [IVMUTaskMemoryScanner.LabelForNode]
//   - [IVMUTaskMemoryScanner._indexForClassInfo]
//   - [IVMUTaskMemoryScanner._recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel]
//   - [IVMUTaskMemoryScanner._lengthOfMappedFileOfRegion]
//   - [IVMUTaskMemoryScanner.NodeDetails]
//   - [IVMUTaskMemoryScanner._identifySwiftTypeNameCache]
//   - [IVMUTaskMemoryScanner._shortenScannableRangeOfMappedFile]
//   - [IVMUTaskMemoryScanner.AddRootNodesFromTask]
//   - [IVMUTaskMemoryScanner._initWithTaskOptions]
//   - [IVMUTaskMemoryScanner.DetachFromTask]
//   - [IVMUTaskMemoryScanner._readonlyRegionRanges]
//   - [IVMUTaskMemoryScanner.ZoneNameForNode]
//   - [IVMUTaskMemoryScanner._findSwiftClassesInExclaveCore]
//   - [IVMUTaskMemoryScanner.WithContentForNodeBlock]
//   - [IVMUTaskMemoryScanner._rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa]
//   - [IVMUTaskMemoryScanner._callRemoteMallocEnumeratorsErrorBlock]
//   - [IVMUTaskMemoryScanner.DoesTargetProcessHaveObjCPatches]
//   - [IVMUTaskMemoryScanner._identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable]
//   - [IVMUTaskMemoryScanner.UnmapAllRegions]
//   - [IVMUTaskMemoryScanner._identifyNonObjectsUsingStackBacktrace]
//   - [IVMUTaskMemoryScanner.EnumerateObjectsWithBlock]
//   - [IVMUTaskMemoryScanner._identifySwiftAsyncTaskSlabs]
//   - [IVMUTaskMemoryScanner.GetCachedScanInfoForClassWithIsaClassInfoScanCaches]
//   - [IVMUTaskMemoryScanner._registerVariantForGenericInfoVariantKey]
//   - [IVMUTaskMemoryScanner.AddAllNodesFromTaskWithError]
//   - [IVMUTaskMemoryScanner._addThreadNodesFromTask]
//   - [IVMUTaskMemoryScanner.HasLabelsForNodes]
//   - [IVMUTaskMemoryScanner._nodeForAddressCheckMaxInteriorOffset]
//   - [IVMUTaskMemoryScanner.ClassInfoForObjectAtAddress]
//   - [IVMUTaskMemoryScanner._sortBlocks]
//   - [IVMUTaskMemoryScanner.ProcessSnapshotGraphWithOptions]
//   - [IVMUTaskMemoryScanner._identifyObjectsUsingIsaPointers]
//   - [IVMUTaskMemoryScanner._findMarkedAbandonedBlocks]
//   - [IVMUTaskMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [IVMUTaskMemoryScanner._untypedMallocBlockNodeReferencedFromAddress]
//   - [IVMUTaskMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [IVMUTaskMemoryScanner._identifyXPCDictionaryStorageReferencedByBlock]
//   - [IVMUTaskMemoryScanner.EnumerateRegionsWithBlock]
//   - [IVMUTaskMemoryScanner.AddressIsInDataSegment]
//   - [IVMUTaskMemoryScanner.ValidateAddressRangeForSwiftRemoteMirrorAllowUnusedSplitLibs]
//   - [IVMUTaskMemoryScanner._identifyObjCClassStructureBlocks]
//   - [IVMUTaskMemoryScanner.ProcessSnapshotGraph]
//   - [IVMUTaskMemoryScanner.ClearCrashReporterInfoForMappedFileRegion]
//   - [IVMUTaskMemoryScanner.ApplyTypeOverlayToMutableInfo]
//   - [IVMUTaskMemoryScanner._updateLinearClassInfos]
//   - [IVMUTaskMemoryScanner._withOrderedNodeMapper]
//   - [IVMUTaskMemoryScanner._identifyAllocations]
//   - [IVMUTaskMemoryScanner.EnumerateReferencesWithBlock]
//   - [IVMUTaskMemoryScanner._identifyNonObjectsPointedToByTypedIvars]
//   - [IVMUTaskMemoryScanner.SetReferenceScanningLogger]
//   - [IVMUTaskMemoryScanner.AddMallocNodesFromTask]
//   - [IVMUTaskMemoryScanner.AddMallocNodesFromTaskWithError]
//   - [IVMUTaskMemoryScanner.LedgerValueForKeyKeyExists]
//   - [IVMUTaskMemoryScanner._suspend]
//   - [IVMUTaskMemoryScanner.PrintRuntimeMetadataInfo]
//   - [IVMUTaskMemoryScanner._initializeRegionMallocBlockCounts]
//   - [IVMUTaskMemoryScanner.ZoneNameForIndex]
//   - [IVMUTaskMemoryScanner.SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress]
//   - [IVMUTaskMemoryScanner._withReaderBlockForHeapEnumeration]
//   - [IVMUTaskMemoryScanner.NodeForAddress]
//   - [IVMUTaskMemoryScanner._sortAndClassifyBlocks]
//   - [IVMUTaskMemoryScanner.RefineTypesWithOverlay]
//   - [IVMUTaskMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [IVMUTaskMemoryScanner.Dealloc]
//   - [IVMUTaskMemoryScanner._buildRegionFirstBlockIndexOnPageArrays]
//   - [IVMUTaskMemoryScanner.EnumerateNodesWithBlock]
//   - [IVMUTaskMemoryScanner.AddMallocNodes]
//   - [IVMUTaskMemoryScanner._addSpecialNodesFromTask]
//   - [IVMUTaskMemoryScanner._cachedVariantForGenericInfoVariantKey]
//   - [IVMUTaskMemoryScanner._destroyLinearClassInfos]
//   - [IVMUTaskMemoryScanner._identifyNonObjectsPointingToSwiftMetadata]
//   - [IVMUTaskMemoryScanner.SetNodeScanningLogger]
//   - [IVMUTaskMemoryScanner.MapDyldSharedCacheFromTargetWithRegions]
//   - [IVMUTaskMemoryScanner.InitWithVMUTaskOptions]
//   - [IVMUTaskMemoryScanner.InitWithSelfTaskAndOptions]
//   - [IVMUTaskMemoryScanner.InitWithTask]
//   - [IVMUTaskMemoryScanner.InitWithTaskOptions]
//   - [IVMUTaskMemoryScanner.InitFullyWithTaskError]
//   - [IVMUTaskMemoryScanner.SuspendTimeContinuous]
//   - [IVMUTaskMemoryScanner.MemoryCache]
//   - [IVMUTaskMemoryScanner.ObjectIdentifier]
//   - [IVMUTaskMemoryScanner.RegionIdentifier]
//   - [IVMUTaskMemoryScanner.ScanOverlay]
//   - [IVMUTaskMemoryScanner.MallocEnumerationShouldFail]
//   - [IVMUTaskMemoryScanner.SetMallocEnumerationShouldFail]
//   - [IVMUTaskMemoryScanner.Regions]
//   - [IVMUTaskMemoryScanner.Blocks]
//   - [IVMUTaskMemoryScanner.AbandonedMarkingEnabled]
//   - [IVMUTaskMemoryScanner.SetAbandonedMarkingEnabled]
//   - [IVMUTaskMemoryScanner.RecordRuntimeMetadataChunkInfo]
//   - [IVMUTaskMemoryScanner.SetRecordRuntimeMetadataChunkInfo]
//   - [IVMUTaskMemoryScanner.ExactScanningEnabled]
//   - [IVMUTaskMemoryScanner.SetExactScanningEnabled]
//   - [IVMUTaskMemoryScanner.MaxInteriorOffset]
//   - [IVMUTaskMemoryScanner.SetMaxInteriorOffset]
//   - [IVMUTaskMemoryScanner.ScanningMask]
//   - [IVMUTaskMemoryScanner.SetScanningMask]
//   - [IVMUTaskMemoryScanner.DebugTimer]
//   - [IVMUTaskMemoryScanner.SetDebugTimer]
//   - [IVMUTaskMemoryScanner.ShowRawClassNames]
//   - [IVMUTaskMemoryScanner.SetShowRawClassNames]
//   - [IVMUTaskMemoryScanner.ObjectContentLevel]
//   - [IVMUTaskMemoryScanner.SetObjectContentLevel]
//   - [IVMUTaskMemoryScanner.NodeCount]
//   - [IVMUTaskMemoryScanner.ZoneCount]
//   - [IVMUTaskMemoryScanner.MallocNodeCount]
//   - [IVMUTaskMemoryScanner.RealizedClasses]
//   - [IVMUTaskMemoryScanner.Task]
//   - [IVMUTaskMemoryScanner.VmuTask]
//   - [IVMUTaskMemoryScanner.Pid]
//   - [IVMUTaskMemoryScanner.Is64bit]
//   - [IVMUTaskMemoryScanner.IsTranslatedByRosetta]
//   - [IVMUTaskMemoryScanner.VmPageSize]
//   - [IVMUTaskMemoryScanner.KernelPageSize]
//   - [IVMUTaskMemoryScanner.HasClassInfosDerivedFromStackBacktraces]
//   - [IVMUTaskMemoryScanner.RegionCount]
//   - [IVMUTaskMemoryScanner.NodeNamespaceSize]
//   - [IVMUTaskMemoryScanner.ProcessName]
//   - [IVMUTaskMemoryScanner.ProcessDescriptionString]
//   - [IVMUTaskMemoryScanner.ExecutablePath]
//   - [IVMUTaskMemoryScanner.BinaryImagesDescription]
//   - [IVMUTaskMemoryScanner.PhysicalFootprint]
//   - [IVMUTaskMemoryScanner.PhysicalFootprintPeak]
//   - [IVMUTaskMemoryScanner.Ledger]
//   - [IVMUTaskMemoryScanner.IdleExitStatus]
//   - [IVMUTaskMemoryScanner.Hash]
//   - [IVMUTaskMemoryScanner.Superclass]
//   - [IVMUTaskMemoryScanner.Description]
//   - [IVMUTaskMemoryScanner.DebugDescription]
type IVMUTaskMemoryScanner interface {
	objectivec.IObject

	// Topic: Methods

	CopyUserMarked() unsafe.Pointer
	VmuVMRegionForAddress(address uint64) objectivec.IObject
	VmuVMRegionForNode(node uint32) objectivec.IObject
	AddRootNodesFromTaskWithError() (bool, error)
	ShortLabelForNode(node uint32) objectivec.IObject
	LabelForNode(node uint32) objectivec.IObject
	_indexForClassInfo(info objectivec.IObject) uint32
	_recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel(slabs uint64, range_ unsafe.Pointer, block uint64, block2 unsafe.Pointer, isa uint64, level uint32) objectivec.IObject
	_lengthOfMappedFileOfRegion(region objectivec.IObject) uint64
	NodeDetails(details uint32) unsafe.Pointer
	_identifySwiftTypeNameCache()
	_shortenScannableRangeOfMappedFile(file uint32)
	AddRootNodesFromTask()
	_initWithTaskOptions(task uint32, options uint64) objectivec.IObject
	DetachFromTask()
	_readonlyRegionRanges() objectivec.IObject
	ZoneNameForNode(node uint32) objectivec.IObject
	_findSwiftClassesInExclaveCore()
	WithContentForNodeBlock(node uint32, block unsafe.Pointer)
	_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa(isa uint64) unsafe.Pointer
	_callRemoteMallocEnumeratorsErrorBlock(enumerators uint32, error_ []objectivec.IObject, block unsafe.Pointer) bool
	DoesTargetProcessHaveObjCPatches() bool
	_identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable()
	UnmapAllRegions()
	_identifyNonObjectsUsingStackBacktrace()
	EnumerateObjectsWithBlock(block unsafe.Pointer) uint32
	_identifySwiftAsyncTaskSlabs()
	GetCachedScanInfoForClassWithIsaClassInfoScanCaches(isa uint32, info objectivec.IObject, caches *uintptr) unsafe.Pointer
	_registerVariantForGenericInfoVariantKey(variant objectivec.IObject, info objectivec.IObject, key uint64)
	AddAllNodesFromTaskWithError() (bool, error)
	_addThreadNodesFromTask()
	HasLabelsForNodes() bool
	_nodeForAddressCheckMaxInteriorOffset(address uint64, offset bool) uint32
	ClassInfoForObjectAtAddress(address uint64) objectivec.IObject
	_sortBlocks()
	ProcessSnapshotGraphWithOptions(options uint64) objectivec.IObject
	_identifyObjectsUsingIsaPointers()
	_findMarkedAbandonedBlocks()
	ScanNodesWithReferenceRecorder(recorder unsafe.Pointer)
	_untypedMallocBlockNodeReferencedFromAddress(address unsafe.Pointer) unsafe.Pointer
	EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block unsafe.Pointer) uint32
	_identifyXPCDictionaryStorageReferencedByBlock(block *uintptr)
	EnumerateRegionsWithBlock(block unsafe.Pointer) uint32
	AddressIsInDataSegment(segment uint64) bool
	ValidateAddressRangeForSwiftRemoteMirrorAllowUnusedSplitLibs(mirror unsafe.Pointer, libs bool) unsafe.Pointer
	_identifyObjCClassStructureBlocks()
	ProcessSnapshotGraph() objectivec.IObject
	ClearCrashReporterInfoForMappedFileRegion()
	ApplyTypeOverlayToMutableInfo(info objectivec.IObject)
	_updateLinearClassInfos()
	_withOrderedNodeMapper(mapper unsafe.Pointer)
	_identifyAllocations()
	EnumerateReferencesWithBlock(block unsafe.Pointer) uint32
	_identifyNonObjectsPointedToByTypedIvars()
	SetReferenceScanningLogger(logger unsafe.Pointer)
	AddMallocNodesFromTask()
	AddMallocNodesFromTaskWithError() (bool, error)
	LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64
	_suspend() bool
	PrintRuntimeMetadataInfo()
	_initializeRegionMallocBlockCounts()
	ZoneNameForIndex(index uint32) objectivec.IObject
	SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress(address unsafe.Pointer, address2 unsafe.Pointer)
	_withReaderBlockForHeapEnumeration(enumeration unsafe.Pointer)
	NodeForAddress(address uint64) uint32
	_sortAndClassifyBlocks()
	RefineTypesWithOverlay(overlay objectivec.IObject)
	_removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder unsafe.Pointer) uint32
	Dealloc()
	_buildRegionFirstBlockIndexOnPageArrays()
	EnumerateNodesWithBlock(block unsafe.Pointer) uint32
	AddMallocNodes(nodes objectivec.IObject)
	_addSpecialNodesFromTask()
	_cachedVariantForGenericInfoVariantKey(info objectivec.IObject, key uint64) objectivec.IObject
	_destroyLinearClassInfos()
	_identifyNonObjectsPointingToSwiftMetadata()
	SetNodeScanningLogger(logger unsafe.Pointer)
	MapDyldSharedCacheFromTargetWithRegions(regions objectivec.IObject)
	InitWithVMUTaskOptions(vmutask objectivec.IObject, options uint64) VMUTaskMemoryScanner
	InitWithSelfTaskAndOptions(options uint64) VMUTaskMemoryScanner
	InitWithTask(task uint32) VMUTaskMemoryScanner
	InitWithTaskOptions(task uint32, options uint64) VMUTaskMemoryScanner
	InitFullyWithTaskError(task uint32) (VMUTaskMemoryScanner, error)
	SuspendTimeContinuous() uint64
	MemoryCache() IVMUTaskMemoryCache
	ObjectIdentifier() IVMUObjectIdentifier
	RegionIdentifier() IVMUVMRegionIdentifier
	ScanOverlay() IVMUScanOverlay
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
	DebugTimer() IVMUDebugTimer
	SetDebugTimer(value IVMUDebugTimer)
	ShowRawClassNames() bool
	SetShowRawClassNames(value bool)
	ObjectContentLevel() uint32
	SetObjectContentLevel(value uint32)
	NodeCount() uint32
	ZoneCount() uint32
	MallocNodeCount() uint32
	RealizedClasses() IVMUClassInfoMap
	Task() uint32
	VmuTask() IVMUTask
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initFullyWithTask:error:"), task, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUTaskMemoryScanner{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUTaskMemoryScanner{}, objc.ErrInitFailed
	}
	return VMUTaskMemoryScannerFromID(rv), nil
}

func NewVMUTaskMemoryScannerWithSelfTaskAndOptions(options uint64) VMUTaskMemoryScanner {
	instance := getVMUTaskMemoryScannerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSelfTaskAndOptions:"), options)
	return VMUTaskMemoryScannerFromID(rv)
}

func NewVMUTaskMemoryScannerWithTask(task uint32) VMUTaskMemoryScanner {
	instance := getVMUTaskMemoryScannerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return VMUTaskMemoryScannerFromID(rv)
}

func NewVMUTaskMemoryScannerWithTaskOptions(task uint32, options uint64) VMUTaskMemoryScanner {
	instance := getVMUTaskMemoryScannerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:options:"), task, options)
	return VMUTaskMemoryScannerFromID(rv)
}

func NewVMUTaskMemoryScannerWithVMUTaskOptions(vmutask objectivec.IObject, options uint64) VMUTaskMemoryScanner {
	instance := getVMUTaskMemoryScannerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:options:"), vmutask, options)
	return VMUTaskMemoryScannerFromID(rv)
}

func (v VMUTaskMemoryScanner) CopyUserMarked() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("copyUserMarked"))
	return rv
}
func (v VMUTaskMemoryScanner) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) VmuVMRegionForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuVMRegionForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) AddRootNodesFromTaskWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("addRootNodesFromTaskWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addRootNodesFromTaskWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryScanner) ShortLabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("shortLabelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) LabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNode:"), node)
	return objectivec.Object{ID: rv}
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
func (v VMUTaskMemoryScanner) _recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel(slabs uint64, range_ unsafe.Pointer, block uint64, block2 unsafe.Pointer, isa uint64, level uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_recursivelyIdentifySwiftAsyncTaskSlabs:containerRange:remoteBlock:mappedBlock:asyncTaskSlabMetadataIsa:nestingLevel:"), slabs, range_, block, block2, isa, level)
	return objectivec.Object{ID: rv}
}

// RecursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel is an exported wrapper for the private method _recursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel.
func (v VMUTaskMemoryScanner) RecursivelyIdentifySwiftAsyncTaskSlabsContainerRangeRemoteBlockMappedBlockAsyncTaskSlabMetadataIsaNestingLevel(slabs uint64, range_ unsafe.Pointer, block uint64, block2 unsafe.Pointer, isa uint64, level uint32) (objectivec.IObject, error) {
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
func (v VMUTaskMemoryScanner) NodeDetails(details uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("nodeDetails:"), details)
	return rv
}
func (v VMUTaskMemoryScanner) _identifySwiftTypeNameCache() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_identifySwiftTypeNameCache"))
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
func (v VMUTaskMemoryScanner) _shortenScannableRangeOfMappedFile(file uint32) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_shortenScannableRangeOfMappedFile:"), file)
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
func (v VMUTaskMemoryScanner) AddRootNodesFromTask() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addRootNodesFromTask"))
}
func (v VMUTaskMemoryScanner) _initWithTaskOptions(task uint32, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithTask:options:"), task, options)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) DetachFromTask() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("detachFromTask"))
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
func (v VMUTaskMemoryScanner) ZoneNameForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("zoneNameForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) _findSwiftClassesInExclaveCore() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_findSwiftClassesInExclaveCore"))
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
func (v VMUTaskMemoryScanner) WithContentForNodeBlock(node uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("withContentForNode:block:"), node, block)
}
func (v VMUTaskMemoryScanner) _rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa(isa uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:"), isa)
	return rv
}

// RangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa is an exported wrapper for the private method _rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa.
func (v VMUTaskMemoryScanner) RangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa(isa uint64) (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:"}
		return nil, err
	}
	return v._rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa(isa), nil
}

// CanRangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa reports whether the receiver responds to the private selector _rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:.
func (v VMUTaskMemoryScanner) CanRangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_rangeOfClassStructureForPossibleUnrealizedSwiftClassWithIsa:"))
}
func (v VMUTaskMemoryScanner) _callRemoteMallocEnumeratorsErrorBlock(enumerators uint32, error_ []objectivec.IObject, block unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_callRemoteMallocEnumerators:error:block:"), enumerators, objectivec.IObjectSliceToNSArray(error_), block)
	return rv
}

// CallRemoteMallocEnumeratorsErrorBlock is an exported wrapper for the private method _callRemoteMallocEnumeratorsErrorBlock.
func (v VMUTaskMemoryScanner) CallRemoteMallocEnumeratorsErrorBlock(enumerators uint32, error_ []objectivec.IObject, block unsafe.Pointer) (bool, error) {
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
func (v VMUTaskMemoryScanner) DoesTargetProcessHaveObjCPatches() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("doesTargetProcessHaveObjCPatches"))
	return rv
}
func (v VMUTaskMemoryScanner) _identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_identifyAttributeGraphAllocationsIfPreciseIdentificationIsUnavailable"))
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
func (v VMUTaskMemoryScanner) UnmapAllRegions() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("unmapAllRegions"))
}
func (v VMUTaskMemoryScanner) _identifyNonObjectsUsingStackBacktrace() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_identifyNonObjectsUsingStackBacktrace"))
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
func (v VMUTaskMemoryScanner) EnumerateObjectsWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateObjectsWithBlock:"), block)
	return rv
}
func (v VMUTaskMemoryScanner) _identifySwiftAsyncTaskSlabs() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_identifySwiftAsyncTaskSlabs"))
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
func (v VMUTaskMemoryScanner) GetCachedScanInfoForClassWithIsaClassInfoScanCaches(isa uint32, info objectivec.IObject, caches *uintptr) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("getCachedScanInfoForClassWithIsa:classInfo:scanCaches:"), isa, info, caches)
	return rv
}
func (v VMUTaskMemoryScanner) _registerVariantForGenericInfoVariantKey(variant objectivec.IObject, info objectivec.IObject, key uint64) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_registerVariant:forGenericInfo:variantKey:"), variant, info, key)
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
func (v VMUTaskMemoryScanner) AddAllNodesFromTaskWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("addAllNodesFromTaskWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addAllNodesFromTaskWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryScanner) _addThreadNodesFromTask() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_addThreadNodesFromTask"))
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
func (v VMUTaskMemoryScanner) HasLabelsForNodes() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasLabelsForNodes"))
	return rv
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
func (v VMUTaskMemoryScanner) ClassInfoForObjectAtAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForObjectAtAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) _sortBlocks() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_sortBlocks"))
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
func (v VMUTaskMemoryScanner) ProcessSnapshotGraphWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processSnapshotGraphWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) _identifyObjectsUsingIsaPointers() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_identifyObjectsUsingIsaPointers"))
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
func (v VMUTaskMemoryScanner) _findMarkedAbandonedBlocks() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_findMarkedAbandonedBlocks"))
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
func (v VMUTaskMemoryScanner) ScanNodesWithReferenceRecorder(recorder unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("scanNodesWithReferenceRecorder:"), recorder)
}
func (v VMUTaskMemoryScanner) _untypedMallocBlockNodeReferencedFromAddress(address unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("_untypedMallocBlockNodeReferencedFromAddress:"), address)
	return rv
}

// UntypedMallocBlockNodeReferencedFromAddress is an exported wrapper for the private method _untypedMallocBlockNodeReferencedFromAddress.
func (v VMUTaskMemoryScanner) UntypedMallocBlockNodeReferencedFromAddress(address unsafe.Pointer) (unsafe.Pointer, error) {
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
func (v VMUTaskMemoryScanner) EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateMarkedObjects:withBlock:"), objects, block)
	return rv
}
func (v VMUTaskMemoryScanner) _identifyXPCDictionaryStorageReferencedByBlock(block *uintptr) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_identifyXPCDictionaryStorageReferencedByBlock:"), block)
}

// IdentifyXPCDictionaryStorageReferencedByBlock is an exported wrapper for the private method _identifyXPCDictionaryStorageReferencedByBlock.
func (v VMUTaskMemoryScanner) IdentifyXPCDictionaryStorageReferencedByBlock(block *uintptr) error {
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
func (v VMUTaskMemoryScanner) EnumerateRegionsWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateRegionsWithBlock:"), block)
	return rv
}
func (v VMUTaskMemoryScanner) AddressIsInDataSegment(segment uint64) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("addressIsInDataSegment:"), segment)
	return rv
}
func (v VMUTaskMemoryScanner) ValidateAddressRangeForSwiftRemoteMirrorAllowUnusedSplitLibs(mirror unsafe.Pointer, libs bool) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("validateAddressRangeForSwiftRemoteMirror:allowUnusedSplitLibs:"), mirror, libs)
	return rv
}
func (v VMUTaskMemoryScanner) _identifyObjCClassStructureBlocks() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_identifyObjCClassStructureBlocks"))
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
func (v VMUTaskMemoryScanner) ProcessSnapshotGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processSnapshotGraph"))
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) ClearCrashReporterInfoForMappedFileRegion() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("clearCrashReporterInfoForMappedFileRegion"))
}
func (v VMUTaskMemoryScanner) ApplyTypeOverlayToMutableInfo(info objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("applyTypeOverlayToMutableInfo:"), info)
}
func (v VMUTaskMemoryScanner) _updateLinearClassInfos() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_updateLinearClassInfos"))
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
func (v VMUTaskMemoryScanner) _withOrderedNodeMapper(mapper unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_withOrderedNodeMapper:"), mapper)
}

// WithOrderedNodeMapper is an exported wrapper for the private method _withOrderedNodeMapper.
func (v VMUTaskMemoryScanner) WithOrderedNodeMapper(mapper unsafe.Pointer) error {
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
func (v VMUTaskMemoryScanner) _identifyAllocations() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_identifyAllocations"))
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
func (v VMUTaskMemoryScanner) EnumerateReferencesWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateReferencesWithBlock:"), block)
	return rv
}
func (v VMUTaskMemoryScanner) _identifyNonObjectsPointedToByTypedIvars() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_identifyNonObjectsPointedToByTypedIvars"))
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
func (v VMUTaskMemoryScanner) SetReferenceScanningLogger(logger unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setReferenceScanningLogger:"), logger)
}
func (v VMUTaskMemoryScanner) AddMallocNodesFromTask() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addMallocNodesFromTask"))
}
func (v VMUTaskMemoryScanner) AddMallocNodesFromTaskWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("addMallocNodesFromTaskWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addMallocNodesFromTaskWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryScanner) LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("ledgerValueForKey:keyExists:"), key, exists)
	return rv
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
func (v VMUTaskMemoryScanner) PrintRuntimeMetadataInfo() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("printRuntimeMetadataInfo"))
}
func (v VMUTaskMemoryScanner) _initializeRegionMallocBlockCounts() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initializeRegionMallocBlockCounts"))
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
func (v VMUTaskMemoryScanner) ZoneNameForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("zoneNameForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryScanner) SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress(address unsafe.Pointer, address2 unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setClassStructureFieldScanValueAtSourceAddress:toCorrectedAddress:"), address, address2)
}
func (v VMUTaskMemoryScanner) _withReaderBlockForHeapEnumeration(enumeration unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_withReaderBlockForHeapEnumeration:"), enumeration)
}

// WithReaderBlockForHeapEnumeration is an exported wrapper for the private method _withReaderBlockForHeapEnumeration.
func (v VMUTaskMemoryScanner) WithReaderBlockForHeapEnumeration(enumeration unsafe.Pointer) error {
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
func (v VMUTaskMemoryScanner) NodeForAddress(address uint64) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeForAddress:"), address)
	return rv
}
func (v VMUTaskMemoryScanner) _sortAndClassifyBlocks() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_sortAndClassifyBlocks"))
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
func (v VMUTaskMemoryScanner) RefineTypesWithOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("refineTypesWithOverlay:"), overlay)
}
func (v VMUTaskMemoryScanner) _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:"), unsafe.Pointer(nodes), count, recorder)
	return rv
}

// RemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder is an exported wrapper for the private method _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder.
func (v VMUTaskMemoryScanner) RemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder unsafe.Pointer) (uint32, error) {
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
func (v VMUTaskMemoryScanner) Dealloc() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dealloc"))
}
func (v VMUTaskMemoryScanner) _buildRegionFirstBlockIndexOnPageArrays() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_buildRegionFirstBlockIndexOnPageArrays"))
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
func (v VMUTaskMemoryScanner) EnumerateNodesWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateNodesWithBlock:"), block)
	return rv
}
func (v VMUTaskMemoryScanner) AddMallocNodes(nodes objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addMallocNodes:"), nodes)
}
func (v VMUTaskMemoryScanner) _addSpecialNodesFromTask() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_addSpecialNodesFromTask"))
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
func (v VMUTaskMemoryScanner) _destroyLinearClassInfos() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_destroyLinearClassInfos"))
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
func (v VMUTaskMemoryScanner) _identifyNonObjectsPointingToSwiftMetadata() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_identifyNonObjectsPointingToSwiftMetadata"))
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
func (v VMUTaskMemoryScanner) SetNodeScanningLogger(logger unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setNodeScanningLogger:"), logger)
}
func (v VMUTaskMemoryScanner) MapDyldSharedCacheFromTargetWithRegions(regions objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("mapDyldSharedCacheFromTargetWithRegions:"), regions)
}
func (v VMUTaskMemoryScanner) InitWithVMUTaskOptions(vmutask objectivec.IObject, options uint64) VMUTaskMemoryScanner {
	rv := objc.SendIfResponds[VMUTaskMemoryScanner](v.ID, objc.Sel("initWithVMUTask:options:"), vmutask, options)
	return rv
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
func (v VMUTaskMemoryScanner) InitFullyWithTaskError(task uint32) (VMUTaskMemoryScanner, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](v.ID, objc.Sel("initFullyWithTask:error:"), task, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUTaskMemoryScanner{}, foundation.NSErrorFrom(errorPtr)
	}
	return VMUTaskMemoryScannerFromID(rv), nil

}

func (v VMUTaskMemoryScanner) SuspendTimeContinuous() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("suspendTimeContinuous"))
	return rv
}
func (v VMUTaskMemoryScanner) MemoryCache() IVMUTaskMemoryCache {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("memoryCache"))
	return VMUTaskMemoryCacheFromID(objc.ID(rv))
}
func (v VMUTaskMemoryScanner) ObjectIdentifier() IVMUObjectIdentifier {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("objectIdentifier"))
	return VMUObjectIdentifierFromID(objc.ID(rv))
}
func (v VMUTaskMemoryScanner) RegionIdentifier() IVMUVMRegionIdentifier {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("regionIdentifier"))
	return VMUVMRegionIdentifierFromID(objc.ID(rv))
}
func (v VMUTaskMemoryScanner) ScanOverlay() IVMUScanOverlay {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("scanOverlay"))
	return VMUScanOverlayFromID(objc.ID(rv))
}
func (v VMUTaskMemoryScanner) MallocEnumerationShouldFail() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("mallocEnumerationShouldFail"))
	return rv
}
func (v VMUTaskMemoryScanner) SetMallocEnumerationShouldFail(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setMallocEnumerationShouldFail:"), value)
}
func (v VMUTaskMemoryScanner) Regions() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("regions"))
	return rv
}
func (v VMUTaskMemoryScanner) Blocks() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("blocks"))
	return rv
}
func (v VMUTaskMemoryScanner) AbandonedMarkingEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("abandonedMarkingEnabled"))
	return rv
}
func (v VMUTaskMemoryScanner) SetAbandonedMarkingEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAbandonedMarkingEnabled:"), value)
}
func (v VMUTaskMemoryScanner) RecordRuntimeMetadataChunkInfo() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("recordRuntimeMetadataChunkInfo"))
	return rv
}
func (v VMUTaskMemoryScanner) SetRecordRuntimeMetadataChunkInfo(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setRecordRuntimeMetadataChunkInfo:"), value)
}
func (v VMUTaskMemoryScanner) ExactScanningEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("exactScanningEnabled"))
	return rv
}
func (v VMUTaskMemoryScanner) SetExactScanningEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setExactScanningEnabled:"), value)
}
func (v VMUTaskMemoryScanner) MaxInteriorOffset() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("maxInteriorOffset"))
	return rv
}
func (v VMUTaskMemoryScanner) SetMaxInteriorOffset(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setMaxInteriorOffset:"), value)
}
func (v VMUTaskMemoryScanner) ScanningMask() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("scanningMask"))
	return rv
}
func (v VMUTaskMemoryScanner) SetScanningMask(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setScanningMask:"), value)
}
func (v VMUTaskMemoryScanner) DebugTimer() IVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugTimer"))
	return VMUDebugTimerFromID(objc.ID(rv))
}
func (v VMUTaskMemoryScanner) SetDebugTimer(value IVMUDebugTimer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDebugTimer:"), value)
}
func (v VMUTaskMemoryScanner) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (v VMUTaskMemoryScanner) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (v VMUTaskMemoryScanner) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (v VMUTaskMemoryScanner) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (v VMUTaskMemoryScanner) NodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeCount"))
	return rv
}
func (v VMUTaskMemoryScanner) ZoneCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("zoneCount"))
	return rv
}
func (v VMUTaskMemoryScanner) MallocNodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("mallocNodeCount"))
	return rv
}
func (v VMUTaskMemoryScanner) RealizedClasses() IVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("realizedClasses"))
	return VMUClassInfoMapFromID(objc.ID(rv))
}
func (v VMUTaskMemoryScanner) Task() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("task"))
	return rv
}
func (v VMUTaskMemoryScanner) VmuTask() IVMUTask {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuTask"))
	return VMUTaskFromID(objc.ID(rv))
}
func (v VMUTaskMemoryScanner) Pid() int {
	rv := objc.SendIfResponds[int](v.ID, objc.Sel("pid"))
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
func (v VMUTaskMemoryScanner) VmPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("vmPageSize"))
	return rv
}
func (v VMUTaskMemoryScanner) KernelPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("kernelPageSize"))
	return rv
}
func (v VMUTaskMemoryScanner) HasClassInfosDerivedFromStackBacktraces() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasClassInfosDerivedFromStackBacktraces"))
	return rv
}
func (v VMUTaskMemoryScanner) RegionCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("regionCount"))
	return rv
}
func (v VMUTaskMemoryScanner) NodeNamespaceSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeNamespaceSize"))
	return rv
}
func (v VMUTaskMemoryScanner) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUTaskMemoryScanner) ProcessDescriptionString() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processDescriptionString"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUTaskMemoryScanner) ExecutablePath() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("executablePath"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUTaskMemoryScanner) BinaryImagesDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binaryImagesDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUTaskMemoryScanner) PhysicalFootprint() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("physicalFootprint"))
	return rv
}
func (v VMUTaskMemoryScanner) PhysicalFootprintPeak() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("physicalFootprintPeak"))
	return rv
}
func (v VMUTaskMemoryScanner) Ledger() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("ledger"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (v VMUTaskMemoryScanner) IdleExitStatus() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("idleExitStatus"))
	return rv
}
func (v VMUTaskMemoryScanner) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}
func (v VMUTaskMemoryScanner) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](v.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (v VMUTaskMemoryScanner) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUTaskMemoryScanner) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
