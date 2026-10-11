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

// The class instance for the [VMUKernelCoreMemoryScanner] class.
var (
	_VMUKernelCoreMemoryScannerClass     VMUKernelCoreMemoryScannerClass
	_VMUKernelCoreMemoryScannerClassOnce sync.Once
)

func getVMUKernelCoreMemoryScannerClass() VMUKernelCoreMemoryScannerClass {
	_VMUKernelCoreMemoryScannerClassOnce.Do(func() {
		_VMUKernelCoreMemoryScannerClass = VMUKernelCoreMemoryScannerClass{class: objc.GetClass("VMUKernelCoreMemoryScanner")}
	})
	return _VMUKernelCoreMemoryScannerClass
}

// GetVMUKernelCoreMemoryScannerClass returns the class object for VMUKernelCoreMemoryScanner.
func GetVMUKernelCoreMemoryScannerClass() VMUKernelCoreMemoryScannerClass {
	return getVMUKernelCoreMemoryScannerClass()
}

type VMUKernelCoreMemoryScannerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUKernelCoreMemoryScannerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUKernelCoreMemoryScannerClass) Alloc() VMUKernelCoreMemoryScanner {
	rv := objc.SendIfResponds[VMUKernelCoreMemoryScanner](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUKernelCoreMemoryScanner.CopyUserMarked]
//   - [VMUKernelCoreMemoryScanner.VmuVMRegionForAddress]
//   - [VMUKernelCoreMemoryScanner.VmuVMRegionForNode]
//   - [VMUKernelCoreMemoryScanner.AddRootNodesFromTaskWithError]
//   - [VMUKernelCoreMemoryScanner.ShortLabelForNode]
//   - [VMUKernelCoreMemoryScanner.LabelForNode]
//   - [VMUKernelCoreMemoryScanner._indexForClassInfo]
//   - [VMUKernelCoreMemoryScanner._lengthOfMappedFileOfRegion]
//   - [VMUKernelCoreMemoryScanner.NodeDetails]
//   - [VMUKernelCoreMemoryScanner._shortenScannableRangeOfMappedFile]
//   - [VMUKernelCoreMemoryScanner.AddRootNodesFromTask]
//   - [VMUKernelCoreMemoryScanner._readonlyRegionRanges]
//   - [VMUKernelCoreMemoryScanner.ZoneNameForNode]
//   - [VMUKernelCoreMemoryScanner.WithContentForNodeBlock]
//   - [VMUKernelCoreMemoryScanner.UnmapAllRegions]
//   - [VMUKernelCoreMemoryScanner._identifyNonObjectsUsingStackBacktrace]
//   - [VMUKernelCoreMemoryScanner.EnumerateObjectsWithBlock]
//   - [VMUKernelCoreMemoryScanner.GetCachedScanInfoForClassWithIsaClassInfoScanCaches]
//   - [VMUKernelCoreMemoryScanner._registerVariantForGenericInfoVariantKey]
//   - [VMUKernelCoreMemoryScanner.AddAllNodesFromTaskWithError]
//   - [VMUKernelCoreMemoryScanner._addThreadNodesFromTask]
//   - [VMUKernelCoreMemoryScanner.HasLabelsForNodes]
//   - [VMUKernelCoreMemoryScanner._nodeForAddressCheckMaxInteriorOffset]
//   - [VMUKernelCoreMemoryScanner.ClassInfoForObjectAtAddress]
//   - [VMUKernelCoreMemoryScanner._sortBlocks]
//   - [VMUKernelCoreMemoryScanner.ProcessSnapshotGraphWithOptions]
//   - [VMUKernelCoreMemoryScanner._identifyObjectsUsingIsaPointers]
//   - [VMUKernelCoreMemoryScanner._findMarkedAbandonedBlocks]
//   - [VMUKernelCoreMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [VMUKernelCoreMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [VMUKernelCoreMemoryScanner.EnumerateRegionsWithBlock]
//   - [VMUKernelCoreMemoryScanner.AddressIsInDataSegment]
//   - [VMUKernelCoreMemoryScanner.ProcessSnapshotGraph]
//   - [VMUKernelCoreMemoryScanner.ClearCrashReporterInfoForMappedFileRegion]
//   - [VMUKernelCoreMemoryScanner.ApplyTypeOverlayToMutableInfo]
//   - [VMUKernelCoreMemoryScanner._updateLinearClassInfos]
//   - [VMUKernelCoreMemoryScanner._withOrderedNodeMapper]
//   - [VMUKernelCoreMemoryScanner._identifyAllocations]
//   - [VMUKernelCoreMemoryScanner.EnumerateReferencesWithBlock]
//   - [VMUKernelCoreMemoryScanner.SetReferenceScanningLogger]
//   - [VMUKernelCoreMemoryScanner.AddMallocNodesFromTask]
//   - [VMUKernelCoreMemoryScanner.AddMallocNodesFromTaskWithError]
//   - [VMUKernelCoreMemoryScanner.LedgerValueForKeyKeyExists]
//   - [VMUKernelCoreMemoryScanner.PrintRuntimeMetadataInfo]
//   - [VMUKernelCoreMemoryScanner._initializeRegionMallocBlockCounts]
//   - [VMUKernelCoreMemoryScanner.ZoneNameForIndex]
//   - [VMUKernelCoreMemoryScanner.SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress]
//   - [VMUKernelCoreMemoryScanner.NodeForAddress]
//   - [VMUKernelCoreMemoryScanner._sortAndClassifyBlocks]
//   - [VMUKernelCoreMemoryScanner.RefineTypesWithOverlay]
//   - [VMUKernelCoreMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [VMUKernelCoreMemoryScanner.Dealloc]
//   - [VMUKernelCoreMemoryScanner.VmuTask]
//   - [VMUKernelCoreMemoryScanner._buildRegionFirstBlockIndexOnPageArrays]
//   - [VMUKernelCoreMemoryScanner.EnumerateNodesWithBlock]
//   - [VMUKernelCoreMemoryScanner.AddMallocNodes]
//   - [VMUKernelCoreMemoryScanner._addSpecialNodesFromTask]
//   - [VMUKernelCoreMemoryScanner._cachedVariantForGenericInfoVariantKey]
//   - [VMUKernelCoreMemoryScanner._destroyLinearClassInfos]
//   - [VMUKernelCoreMemoryScanner.SetNodeScanningLogger]
//   - [VMUKernelCoreMemoryScanner._callRemoteMallocEnumeratorsBlock]
//   - [VMUKernelCoreMemoryScanner._enumerateZallocZonesBlocks]
//   - [VMUKernelCoreMemoryScanner._identifyNonObjectsPointedToByTypedIvars]
//   - [VMUKernelCoreMemoryScanner._typeNameForZoneName]
//   - [VMUKernelCoreMemoryScanner._withMemoryReaderBlock]
//   - [VMUKernelCoreMemoryScanner.InitWithVMUTaskOptions]
//   - [VMUKernelCoreMemoryScanner.SuspendTimeContinuous]
//   - [VMUKernelCoreMemoryScanner.MemoryCache]
//   - [VMUKernelCoreMemoryScanner.ObjectIdentifier]
//   - [VMUKernelCoreMemoryScanner.ScanOverlay]
//   - [VMUKernelCoreMemoryScanner.Regions]
//   - [VMUKernelCoreMemoryScanner.Blocks]
//   - [VMUKernelCoreMemoryScanner.AbandonedMarkingEnabled]
//   - [VMUKernelCoreMemoryScanner.SetAbandonedMarkingEnabled]
//   - [VMUKernelCoreMemoryScanner.RecordRuntimeMetadataChunkInfo]
//   - [VMUKernelCoreMemoryScanner.SetRecordRuntimeMetadataChunkInfo]
//   - [VMUKernelCoreMemoryScanner.ExactScanningEnabled]
//   - [VMUKernelCoreMemoryScanner.SetExactScanningEnabled]
//   - [VMUKernelCoreMemoryScanner.MaxInteriorOffset]
//   - [VMUKernelCoreMemoryScanner.SetMaxInteriorOffset]
//   - [VMUKernelCoreMemoryScanner.ScanningMask]
//   - [VMUKernelCoreMemoryScanner.SetScanningMask]
//   - [VMUKernelCoreMemoryScanner.DebugTimer]
//   - [VMUKernelCoreMemoryScanner.SetDebugTimer]
//   - [VMUKernelCoreMemoryScanner.ShowRawClassNames]
//   - [VMUKernelCoreMemoryScanner.SetShowRawClassNames]
//   - [VMUKernelCoreMemoryScanner.ObjectContentLevel]
//   - [VMUKernelCoreMemoryScanner.SetObjectContentLevel]
//   - [VMUKernelCoreMemoryScanner.NodeCount]
//   - [VMUKernelCoreMemoryScanner.ZoneCount]
//   - [VMUKernelCoreMemoryScanner.MallocNodeCount]
//   - [VMUKernelCoreMemoryScanner.RealizedClasses]
//   - [VMUKernelCoreMemoryScanner.Pid]
//   - [VMUKernelCoreMemoryScanner.Is64bit]
//   - [VMUKernelCoreMemoryScanner.IsTranslatedByRosetta]
//   - [VMUKernelCoreMemoryScanner.VmPageSize]
//   - [VMUKernelCoreMemoryScanner.KernelPageSize]
//   - [VMUKernelCoreMemoryScanner.HasClassInfosDerivedFromStackBacktraces]
//   - [VMUKernelCoreMemoryScanner.RegionCount]
//   - [VMUKernelCoreMemoryScanner.NodeNamespaceSize]
//   - [VMUKernelCoreMemoryScanner.ProcessName]
//   - [VMUKernelCoreMemoryScanner.ProcessDescriptionString]
//   - [VMUKernelCoreMemoryScanner.ExecutablePath]
//   - [VMUKernelCoreMemoryScanner.BinaryImagesDescription]
//   - [VMUKernelCoreMemoryScanner.PhysicalFootprint]
//   - [VMUKernelCoreMemoryScanner.PhysicalFootprintPeak]
//   - [VMUKernelCoreMemoryScanner.Ledger]
//   - [VMUKernelCoreMemoryScanner.IdleExitStatus]
//   - [VMUKernelCoreMemoryScanner.Hash]
//   - [VMUKernelCoreMemoryScanner.Superclass]
//   - [VMUKernelCoreMemoryScanner.Description]
//   - [VMUKernelCoreMemoryScanner.DebugDescription]
type VMUKernelCoreMemoryScanner struct {
	objectivec.Object
}

// VMUKernelCoreMemoryScannerFromID constructs a [VMUKernelCoreMemoryScanner] from an objc.ID.
func VMUKernelCoreMemoryScannerFromID(id objc.ID) VMUKernelCoreMemoryScanner {
	return VMUKernelCoreMemoryScanner{objectivec.Object{ID: id}}
}

// Ensure VMUKernelCoreMemoryScanner implements IVMUKernelCoreMemoryScanner.
var _ IVMUKernelCoreMemoryScanner = VMUKernelCoreMemoryScanner{}

// An interface definition for the [VMUKernelCoreMemoryScanner] class.
//
// # Methods
//
//   - [IVMUKernelCoreMemoryScanner.CopyUserMarked]
//   - [IVMUKernelCoreMemoryScanner.VmuVMRegionForAddress]
//   - [IVMUKernelCoreMemoryScanner.VmuVMRegionForNode]
//   - [IVMUKernelCoreMemoryScanner.AddRootNodesFromTaskWithError]
//   - [IVMUKernelCoreMemoryScanner.ShortLabelForNode]
//   - [IVMUKernelCoreMemoryScanner.LabelForNode]
//   - [IVMUKernelCoreMemoryScanner._indexForClassInfo]
//   - [IVMUKernelCoreMemoryScanner._lengthOfMappedFileOfRegion]
//   - [IVMUKernelCoreMemoryScanner.NodeDetails]
//   - [IVMUKernelCoreMemoryScanner._shortenScannableRangeOfMappedFile]
//   - [IVMUKernelCoreMemoryScanner.AddRootNodesFromTask]
//   - [IVMUKernelCoreMemoryScanner._readonlyRegionRanges]
//   - [IVMUKernelCoreMemoryScanner.ZoneNameForNode]
//   - [IVMUKernelCoreMemoryScanner.WithContentForNodeBlock]
//   - [IVMUKernelCoreMemoryScanner.UnmapAllRegions]
//   - [IVMUKernelCoreMemoryScanner._identifyNonObjectsUsingStackBacktrace]
//   - [IVMUKernelCoreMemoryScanner.EnumerateObjectsWithBlock]
//   - [IVMUKernelCoreMemoryScanner.GetCachedScanInfoForClassWithIsaClassInfoScanCaches]
//   - [IVMUKernelCoreMemoryScanner._registerVariantForGenericInfoVariantKey]
//   - [IVMUKernelCoreMemoryScanner.AddAllNodesFromTaskWithError]
//   - [IVMUKernelCoreMemoryScanner._addThreadNodesFromTask]
//   - [IVMUKernelCoreMemoryScanner.HasLabelsForNodes]
//   - [IVMUKernelCoreMemoryScanner._nodeForAddressCheckMaxInteriorOffset]
//   - [IVMUKernelCoreMemoryScanner.ClassInfoForObjectAtAddress]
//   - [IVMUKernelCoreMemoryScanner._sortBlocks]
//   - [IVMUKernelCoreMemoryScanner.ProcessSnapshotGraphWithOptions]
//   - [IVMUKernelCoreMemoryScanner._identifyObjectsUsingIsaPointers]
//   - [IVMUKernelCoreMemoryScanner._findMarkedAbandonedBlocks]
//   - [IVMUKernelCoreMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [IVMUKernelCoreMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [IVMUKernelCoreMemoryScanner.EnumerateRegionsWithBlock]
//   - [IVMUKernelCoreMemoryScanner.AddressIsInDataSegment]
//   - [IVMUKernelCoreMemoryScanner.ProcessSnapshotGraph]
//   - [IVMUKernelCoreMemoryScanner.ClearCrashReporterInfoForMappedFileRegion]
//   - [IVMUKernelCoreMemoryScanner.ApplyTypeOverlayToMutableInfo]
//   - [IVMUKernelCoreMemoryScanner._updateLinearClassInfos]
//   - [IVMUKernelCoreMemoryScanner._withOrderedNodeMapper]
//   - [IVMUKernelCoreMemoryScanner._identifyAllocations]
//   - [IVMUKernelCoreMemoryScanner.EnumerateReferencesWithBlock]
//   - [IVMUKernelCoreMemoryScanner.SetReferenceScanningLogger]
//   - [IVMUKernelCoreMemoryScanner.AddMallocNodesFromTask]
//   - [IVMUKernelCoreMemoryScanner.AddMallocNodesFromTaskWithError]
//   - [IVMUKernelCoreMemoryScanner.LedgerValueForKeyKeyExists]
//   - [IVMUKernelCoreMemoryScanner.PrintRuntimeMetadataInfo]
//   - [IVMUKernelCoreMemoryScanner._initializeRegionMallocBlockCounts]
//   - [IVMUKernelCoreMemoryScanner.ZoneNameForIndex]
//   - [IVMUKernelCoreMemoryScanner.SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress]
//   - [IVMUKernelCoreMemoryScanner.NodeForAddress]
//   - [IVMUKernelCoreMemoryScanner._sortAndClassifyBlocks]
//   - [IVMUKernelCoreMemoryScanner.RefineTypesWithOverlay]
//   - [IVMUKernelCoreMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [IVMUKernelCoreMemoryScanner.Dealloc]
//   - [IVMUKernelCoreMemoryScanner.VmuTask]
//   - [IVMUKernelCoreMemoryScanner._buildRegionFirstBlockIndexOnPageArrays]
//   - [IVMUKernelCoreMemoryScanner.EnumerateNodesWithBlock]
//   - [IVMUKernelCoreMemoryScanner.AddMallocNodes]
//   - [IVMUKernelCoreMemoryScanner._addSpecialNodesFromTask]
//   - [IVMUKernelCoreMemoryScanner._cachedVariantForGenericInfoVariantKey]
//   - [IVMUKernelCoreMemoryScanner._destroyLinearClassInfos]
//   - [IVMUKernelCoreMemoryScanner.SetNodeScanningLogger]
//   - [IVMUKernelCoreMemoryScanner._callRemoteMallocEnumeratorsBlock]
//   - [IVMUKernelCoreMemoryScanner._enumerateZallocZonesBlocks]
//   - [IVMUKernelCoreMemoryScanner._identifyNonObjectsPointedToByTypedIvars]
//   - [IVMUKernelCoreMemoryScanner._typeNameForZoneName]
//   - [IVMUKernelCoreMemoryScanner._withMemoryReaderBlock]
//   - [IVMUKernelCoreMemoryScanner.InitWithVMUTaskOptions]
//   - [IVMUKernelCoreMemoryScanner.SuspendTimeContinuous]
//   - [IVMUKernelCoreMemoryScanner.MemoryCache]
//   - [IVMUKernelCoreMemoryScanner.ObjectIdentifier]
//   - [IVMUKernelCoreMemoryScanner.ScanOverlay]
//   - [IVMUKernelCoreMemoryScanner.Regions]
//   - [IVMUKernelCoreMemoryScanner.Blocks]
//   - [IVMUKernelCoreMemoryScanner.AbandonedMarkingEnabled]
//   - [IVMUKernelCoreMemoryScanner.SetAbandonedMarkingEnabled]
//   - [IVMUKernelCoreMemoryScanner.RecordRuntimeMetadataChunkInfo]
//   - [IVMUKernelCoreMemoryScanner.SetRecordRuntimeMetadataChunkInfo]
//   - [IVMUKernelCoreMemoryScanner.ExactScanningEnabled]
//   - [IVMUKernelCoreMemoryScanner.SetExactScanningEnabled]
//   - [IVMUKernelCoreMemoryScanner.MaxInteriorOffset]
//   - [IVMUKernelCoreMemoryScanner.SetMaxInteriorOffset]
//   - [IVMUKernelCoreMemoryScanner.ScanningMask]
//   - [IVMUKernelCoreMemoryScanner.SetScanningMask]
//   - [IVMUKernelCoreMemoryScanner.DebugTimer]
//   - [IVMUKernelCoreMemoryScanner.SetDebugTimer]
//   - [IVMUKernelCoreMemoryScanner.ShowRawClassNames]
//   - [IVMUKernelCoreMemoryScanner.SetShowRawClassNames]
//   - [IVMUKernelCoreMemoryScanner.ObjectContentLevel]
//   - [IVMUKernelCoreMemoryScanner.SetObjectContentLevel]
//   - [IVMUKernelCoreMemoryScanner.NodeCount]
//   - [IVMUKernelCoreMemoryScanner.ZoneCount]
//   - [IVMUKernelCoreMemoryScanner.MallocNodeCount]
//   - [IVMUKernelCoreMemoryScanner.RealizedClasses]
//   - [IVMUKernelCoreMemoryScanner.Pid]
//   - [IVMUKernelCoreMemoryScanner.Is64bit]
//   - [IVMUKernelCoreMemoryScanner.IsTranslatedByRosetta]
//   - [IVMUKernelCoreMemoryScanner.VmPageSize]
//   - [IVMUKernelCoreMemoryScanner.KernelPageSize]
//   - [IVMUKernelCoreMemoryScanner.HasClassInfosDerivedFromStackBacktraces]
//   - [IVMUKernelCoreMemoryScanner.RegionCount]
//   - [IVMUKernelCoreMemoryScanner.NodeNamespaceSize]
//   - [IVMUKernelCoreMemoryScanner.ProcessName]
//   - [IVMUKernelCoreMemoryScanner.ProcessDescriptionString]
//   - [IVMUKernelCoreMemoryScanner.ExecutablePath]
//   - [IVMUKernelCoreMemoryScanner.BinaryImagesDescription]
//   - [IVMUKernelCoreMemoryScanner.PhysicalFootprint]
//   - [IVMUKernelCoreMemoryScanner.PhysicalFootprintPeak]
//   - [IVMUKernelCoreMemoryScanner.Ledger]
//   - [IVMUKernelCoreMemoryScanner.IdleExitStatus]
//   - [IVMUKernelCoreMemoryScanner.Hash]
//   - [IVMUKernelCoreMemoryScanner.Superclass]
//   - [IVMUKernelCoreMemoryScanner.Description]
//   - [IVMUKernelCoreMemoryScanner.DebugDescription]
type IVMUKernelCoreMemoryScanner interface {
	objectivec.IObject

	// Topic: Methods

	CopyUserMarked() unsafe.Pointer
	VmuVMRegionForAddress(address uint64) objectivec.IObject
	VmuVMRegionForNode(node uint32) objectivec.IObject
	AddRootNodesFromTaskWithError() (bool, error)
	ShortLabelForNode(node uint32) objectivec.IObject
	LabelForNode(node uint32) objectivec.IObject
	_indexForClassInfo(info objectivec.IObject) uint32
	_lengthOfMappedFileOfRegion(region objectivec.IObject) uint64
	NodeDetails(details uint32) unsafe.Pointer
	_shortenScannableRangeOfMappedFile(file uint32)
	AddRootNodesFromTask()
	_readonlyRegionRanges() objectivec.IObject
	ZoneNameForNode(node uint32) objectivec.IObject
	WithContentForNodeBlock(node uint32, block unsafe.Pointer)
	UnmapAllRegions()
	_identifyNonObjectsUsingStackBacktrace()
	EnumerateObjectsWithBlock(block unsafe.Pointer) uint32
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
	EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block unsafe.Pointer) uint32
	EnumerateRegionsWithBlock(block unsafe.Pointer) uint32
	AddressIsInDataSegment(segment uint64) bool
	ProcessSnapshotGraph() objectivec.IObject
	ClearCrashReporterInfoForMappedFileRegion()
	ApplyTypeOverlayToMutableInfo(info objectivec.IObject)
	_updateLinearClassInfos()
	_withOrderedNodeMapper(mapper unsafe.Pointer)
	_identifyAllocations()
	EnumerateReferencesWithBlock(block unsafe.Pointer) uint32
	SetReferenceScanningLogger(logger unsafe.Pointer)
	AddMallocNodesFromTask()
	AddMallocNodesFromTaskWithError() (bool, error)
	LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64
	PrintRuntimeMetadataInfo()
	_initializeRegionMallocBlockCounts()
	ZoneNameForIndex(index uint32) objectivec.IObject
	SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress(address unsafe.Pointer, address2 unsafe.Pointer)
	NodeForAddress(address uint64) uint32
	_sortAndClassifyBlocks()
	RefineTypesWithOverlay(overlay objectivec.IObject)
	_removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder unsafe.Pointer) uint32
	Dealloc()
	VmuTask() objectivec.IObject
	_buildRegionFirstBlockIndexOnPageArrays()
	EnumerateNodesWithBlock(block unsafe.Pointer) uint32
	AddMallocNodes(nodes objectivec.IObject)
	_addSpecialNodesFromTask()
	_cachedVariantForGenericInfoVariantKey(info objectivec.IObject, key uint64) objectivec.IObject
	_destroyLinearClassInfos()
	SetNodeScanningLogger(logger unsafe.Pointer)
	_callRemoteMallocEnumeratorsBlock(enumerators uint32, block unsafe.Pointer)
	_enumerateZallocZonesBlocks(zones bool, blocks bool)
	_identifyNonObjectsPointedToByTypedIvars(ivars uint32)
	_typeNameForZoneName(name objectivec.IObject) objectivec.IObject
	_withMemoryReaderBlock(block unsafe.Pointer)
	InitWithVMUTaskOptions(vmutask objectivec.IObject, options uint64) VMUKernelCoreMemoryScanner
	SuspendTimeContinuous() uint64
	MemoryCache() IVMUTaskMemoryCache
	ObjectIdentifier() IVMUObjectIdentifier
	ScanOverlay() IVMUScanOverlay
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
func (v VMUKernelCoreMemoryScanner) Init() VMUKernelCoreMemoryScanner {
	rv := objc.SendIfResponds[VMUKernelCoreMemoryScanner](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUKernelCoreMemoryScanner) Autorelease() VMUKernelCoreMemoryScanner {
	rv := objc.SendIfResponds[VMUKernelCoreMemoryScanner](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUKernelCoreMemoryScanner creates a new VMUKernelCoreMemoryScanner instance.
func NewVMUKernelCoreMemoryScanner() VMUKernelCoreMemoryScanner {
	class := getVMUKernelCoreMemoryScannerClass()
	rv := objc.SendIfResponds[VMUKernelCoreMemoryScanner](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUKernelCoreMemoryScannerWithVMUTaskOptions(vmutask objectivec.IObject, options uint64) VMUKernelCoreMemoryScanner {
	instance := getVMUKernelCoreMemoryScannerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:options:"), vmutask, options)
	return VMUKernelCoreMemoryScannerFromID(rv)
}

func (v VMUKernelCoreMemoryScanner) CopyUserMarked() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("copyUserMarked"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) VmuVMRegionForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuVMRegionForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) AddRootNodesFromTaskWithError() (bool, error) {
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
func (v VMUKernelCoreMemoryScanner) ShortLabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("shortLabelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) LabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) _indexForClassInfo(info objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("_indexForClassInfo:"), info)
	return rv
}

// IndexForClassInfo is an exported wrapper for the private method _indexForClassInfo.
func (v VMUKernelCoreMemoryScanner) IndexForClassInfo(info objectivec.IObject) (uint32, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_indexForClassInfo:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_indexForClassInfo:"}
		return 0, err
	}
	return v._indexForClassInfo(info), nil
}

// CanIndexForClassInfo reports whether the receiver responds to the private selector _indexForClassInfo:.
func (v VMUKernelCoreMemoryScanner) CanIndexForClassInfo() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_indexForClassInfo:"))
}
func (v VMUKernelCoreMemoryScanner) _lengthOfMappedFileOfRegion(region objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("_lengthOfMappedFileOfRegion:"), region)
	return rv
}

// LengthOfMappedFileOfRegion is an exported wrapper for the private method _lengthOfMappedFileOfRegion.
func (v VMUKernelCoreMemoryScanner) LengthOfMappedFileOfRegion(region objectivec.IObject) (uint64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_lengthOfMappedFileOfRegion:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_lengthOfMappedFileOfRegion:"}
		return 0, err
	}
	return v._lengthOfMappedFileOfRegion(region), nil
}

// CanLengthOfMappedFileOfRegion reports whether the receiver responds to the private selector _lengthOfMappedFileOfRegion:.
func (v VMUKernelCoreMemoryScanner) CanLengthOfMappedFileOfRegion() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_lengthOfMappedFileOfRegion:"))
}
func (v VMUKernelCoreMemoryScanner) NodeDetails(details uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("nodeDetails:"), details)
	return rv
}
func (v VMUKernelCoreMemoryScanner) _shortenScannableRangeOfMappedFile(file uint32) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_shortenScannableRangeOfMappedFile:"), file)
}

// ShortenScannableRangeOfMappedFile is an exported wrapper for the private method _shortenScannableRangeOfMappedFile.
func (v VMUKernelCoreMemoryScanner) ShortenScannableRangeOfMappedFile(file uint32) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_shortenScannableRangeOfMappedFile:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_shortenScannableRangeOfMappedFile:"}
		return err
	}
	v._shortenScannableRangeOfMappedFile(file)
	return nil
}

// CanShortenScannableRangeOfMappedFile reports whether the receiver responds to the private selector _shortenScannableRangeOfMappedFile:.
func (v VMUKernelCoreMemoryScanner) CanShortenScannableRangeOfMappedFile() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_shortenScannableRangeOfMappedFile:"))
}
func (v VMUKernelCoreMemoryScanner) AddRootNodesFromTask() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addRootNodesFromTask"))
}
func (v VMUKernelCoreMemoryScanner) _readonlyRegionRanges() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_readonlyRegionRanges"))
	return objectivec.Object{ID: rv}
}

// ReadonlyRegionRanges is an exported wrapper for the private method _readonlyRegionRanges.
func (v VMUKernelCoreMemoryScanner) ReadonlyRegionRanges() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_readonlyRegionRanges")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_readonlyRegionRanges"}
		return nil, err
	}
	return v._readonlyRegionRanges(), nil
}

// CanReadonlyRegionRanges reports whether the receiver responds to the private selector _readonlyRegionRanges.
func (v VMUKernelCoreMemoryScanner) CanReadonlyRegionRanges() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_readonlyRegionRanges"))
}
func (v VMUKernelCoreMemoryScanner) ZoneNameForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("zoneNameForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) WithContentForNodeBlock(node uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("withContentForNode:block:"), node, block)
}
func (v VMUKernelCoreMemoryScanner) UnmapAllRegions() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("unmapAllRegions"))
}
func (v VMUKernelCoreMemoryScanner) _identifyNonObjectsUsingStackBacktrace() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_identifyNonObjectsUsingStackBacktrace"))
}

// IdentifyNonObjectsUsingStackBacktrace is an exported wrapper for the private method _identifyNonObjectsUsingStackBacktrace.
func (v VMUKernelCoreMemoryScanner) IdentifyNonObjectsUsingStackBacktrace() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_identifyNonObjectsUsingStackBacktrace")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyNonObjectsUsingStackBacktrace"}
		return err
	}
	v._identifyNonObjectsUsingStackBacktrace()
	return nil
}

// CanIdentifyNonObjectsUsingStackBacktrace reports whether the receiver responds to the private selector _identifyNonObjectsUsingStackBacktrace.
func (v VMUKernelCoreMemoryScanner) CanIdentifyNonObjectsUsingStackBacktrace() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_identifyNonObjectsUsingStackBacktrace"))
}
func (v VMUKernelCoreMemoryScanner) EnumerateObjectsWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateObjectsWithBlock:"), block)
	return rv
}
func (v VMUKernelCoreMemoryScanner) GetCachedScanInfoForClassWithIsaClassInfoScanCaches(isa uint32, info objectivec.IObject, caches *uintptr) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("getCachedScanInfoForClassWithIsa:classInfo:scanCaches:"), isa, info, caches)
	return rv
}
func (v VMUKernelCoreMemoryScanner) _registerVariantForGenericInfoVariantKey(variant objectivec.IObject, info objectivec.IObject, key uint64) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_registerVariant:forGenericInfo:variantKey:"), variant, info, key)
}

// RegisterVariantForGenericInfoVariantKey is an exported wrapper for the private method _registerVariantForGenericInfoVariantKey.
func (v VMUKernelCoreMemoryScanner) RegisterVariantForGenericInfoVariantKey(variant objectivec.IObject, info objectivec.IObject, key uint64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_registerVariant:forGenericInfo:variantKey:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_registerVariant:forGenericInfo:variantKey:"}
		return err
	}
	v._registerVariantForGenericInfoVariantKey(variant, info, key)
	return nil
}

// CanRegisterVariantForGenericInfoVariantKey reports whether the receiver responds to the private selector _registerVariant:forGenericInfo:variantKey:.
func (v VMUKernelCoreMemoryScanner) CanRegisterVariantForGenericInfoVariantKey() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_registerVariant:forGenericInfo:variantKey:"))
}
func (v VMUKernelCoreMemoryScanner) AddAllNodesFromTaskWithError() (bool, error) {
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
func (v VMUKernelCoreMemoryScanner) _addThreadNodesFromTask() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_addThreadNodesFromTask"))
}

// AddThreadNodesFromTask is an exported wrapper for the private method _addThreadNodesFromTask.
func (v VMUKernelCoreMemoryScanner) AddThreadNodesFromTask() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_addThreadNodesFromTask")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addThreadNodesFromTask"}
		return err
	}
	v._addThreadNodesFromTask()
	return nil
}

// CanAddThreadNodesFromTask reports whether the receiver responds to the private selector _addThreadNodesFromTask.
func (v VMUKernelCoreMemoryScanner) CanAddThreadNodesFromTask() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_addThreadNodesFromTask"))
}
func (v VMUKernelCoreMemoryScanner) HasLabelsForNodes() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasLabelsForNodes"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) _nodeForAddressCheckMaxInteriorOffset(address uint64, offset bool) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("_nodeForAddress:checkMaxInteriorOffset:"), address, offset)
	return rv
}

// NodeForAddressCheckMaxInteriorOffset is an exported wrapper for the private method _nodeForAddressCheckMaxInteriorOffset.
func (v VMUKernelCoreMemoryScanner) NodeForAddressCheckMaxInteriorOffset(address uint64, offset bool) (uint32, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_nodeForAddress:checkMaxInteriorOffset:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_nodeForAddress:checkMaxInteriorOffset:"}
		return 0, err
	}
	return v._nodeForAddressCheckMaxInteriorOffset(address, offset), nil
}

// CanNodeForAddressCheckMaxInteriorOffset reports whether the receiver responds to the private selector _nodeForAddress:checkMaxInteriorOffset:.
func (v VMUKernelCoreMemoryScanner) CanNodeForAddressCheckMaxInteriorOffset() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_nodeForAddress:checkMaxInteriorOffset:"))
}
func (v VMUKernelCoreMemoryScanner) ClassInfoForObjectAtAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForObjectAtAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) _sortBlocks() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_sortBlocks"))
}

// SortBlocks is an exported wrapper for the private method _sortBlocks.
func (v VMUKernelCoreMemoryScanner) SortBlocks() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_sortBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sortBlocks"}
		return err
	}
	v._sortBlocks()
	return nil
}

// CanSortBlocks reports whether the receiver responds to the private selector _sortBlocks.
func (v VMUKernelCoreMemoryScanner) CanSortBlocks() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_sortBlocks"))
}
func (v VMUKernelCoreMemoryScanner) ProcessSnapshotGraphWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processSnapshotGraphWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) _identifyObjectsUsingIsaPointers() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_identifyObjectsUsingIsaPointers"))
}

// IdentifyObjectsUsingIsaPointers is an exported wrapper for the private method _identifyObjectsUsingIsaPointers.
func (v VMUKernelCoreMemoryScanner) IdentifyObjectsUsingIsaPointers() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_identifyObjectsUsingIsaPointers")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyObjectsUsingIsaPointers"}
		return err
	}
	v._identifyObjectsUsingIsaPointers()
	return nil
}

// CanIdentifyObjectsUsingIsaPointers reports whether the receiver responds to the private selector _identifyObjectsUsingIsaPointers.
func (v VMUKernelCoreMemoryScanner) CanIdentifyObjectsUsingIsaPointers() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_identifyObjectsUsingIsaPointers"))
}
func (v VMUKernelCoreMemoryScanner) _findMarkedAbandonedBlocks() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_findMarkedAbandonedBlocks"))
}

// FindMarkedAbandonedBlocks is an exported wrapper for the private method _findMarkedAbandonedBlocks.
func (v VMUKernelCoreMemoryScanner) FindMarkedAbandonedBlocks() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_findMarkedAbandonedBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_findMarkedAbandonedBlocks"}
		return err
	}
	v._findMarkedAbandonedBlocks()
	return nil
}

// CanFindMarkedAbandonedBlocks reports whether the receiver responds to the private selector _findMarkedAbandonedBlocks.
func (v VMUKernelCoreMemoryScanner) CanFindMarkedAbandonedBlocks() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_findMarkedAbandonedBlocks"))
}
func (v VMUKernelCoreMemoryScanner) ScanNodesWithReferenceRecorder(recorder unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("scanNodesWithReferenceRecorder:"), recorder)
}
func (v VMUKernelCoreMemoryScanner) EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateMarkedObjects:withBlock:"), objects, block)
	return rv
}
func (v VMUKernelCoreMemoryScanner) EnumerateRegionsWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateRegionsWithBlock:"), block)
	return rv
}
func (v VMUKernelCoreMemoryScanner) AddressIsInDataSegment(segment uint64) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("addressIsInDataSegment:"), segment)
	return rv
}
func (v VMUKernelCoreMemoryScanner) ProcessSnapshotGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processSnapshotGraph"))
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) ClearCrashReporterInfoForMappedFileRegion() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("clearCrashReporterInfoForMappedFileRegion"))
}
func (v VMUKernelCoreMemoryScanner) ApplyTypeOverlayToMutableInfo(info objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("applyTypeOverlayToMutableInfo:"), info)
}
func (v VMUKernelCoreMemoryScanner) _updateLinearClassInfos() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_updateLinearClassInfos"))
}

// UpdateLinearClassInfos is an exported wrapper for the private method _updateLinearClassInfos.
func (v VMUKernelCoreMemoryScanner) UpdateLinearClassInfos() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_updateLinearClassInfos")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateLinearClassInfos"}
		return err
	}
	v._updateLinearClassInfos()
	return nil
}

// CanUpdateLinearClassInfos reports whether the receiver responds to the private selector _updateLinearClassInfos.
func (v VMUKernelCoreMemoryScanner) CanUpdateLinearClassInfos() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_updateLinearClassInfos"))
}
func (v VMUKernelCoreMemoryScanner) _withOrderedNodeMapper(mapper unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_withOrderedNodeMapper:"), mapper)
}

// WithOrderedNodeMapper is an exported wrapper for the private method _withOrderedNodeMapper.
func (v VMUKernelCoreMemoryScanner) WithOrderedNodeMapper(mapper unsafe.Pointer) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_withOrderedNodeMapper:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_withOrderedNodeMapper:"}
		return err
	}
	v._withOrderedNodeMapper(mapper)
	return nil
}

// CanWithOrderedNodeMapper reports whether the receiver responds to the private selector _withOrderedNodeMapper:.
func (v VMUKernelCoreMemoryScanner) CanWithOrderedNodeMapper() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_withOrderedNodeMapper:"))
}
func (v VMUKernelCoreMemoryScanner) _identifyAllocations() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_identifyAllocations"))
}

// IdentifyAllocations is an exported wrapper for the private method _identifyAllocations.
func (v VMUKernelCoreMemoryScanner) IdentifyAllocations() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_identifyAllocations")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyAllocations"}
		return err
	}
	v._identifyAllocations()
	return nil
}

// CanIdentifyAllocations reports whether the receiver responds to the private selector _identifyAllocations.
func (v VMUKernelCoreMemoryScanner) CanIdentifyAllocations() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_identifyAllocations"))
}
func (v VMUKernelCoreMemoryScanner) EnumerateReferencesWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateReferencesWithBlock:"), block)
	return rv
}
func (v VMUKernelCoreMemoryScanner) SetReferenceScanningLogger(logger unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setReferenceScanningLogger:"), logger)
}
func (v VMUKernelCoreMemoryScanner) AddMallocNodesFromTask() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addMallocNodesFromTask"))
}
func (v VMUKernelCoreMemoryScanner) AddMallocNodesFromTaskWithError() (bool, error) {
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
func (v VMUKernelCoreMemoryScanner) LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("ledgerValueForKey:keyExists:"), key, exists)
	return rv
}
func (v VMUKernelCoreMemoryScanner) PrintRuntimeMetadataInfo() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("printRuntimeMetadataInfo"))
}
func (v VMUKernelCoreMemoryScanner) _initializeRegionMallocBlockCounts() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initializeRegionMallocBlockCounts"))
}

// InitializeRegionMallocBlockCounts is an exported wrapper for the private method _initializeRegionMallocBlockCounts.
func (v VMUKernelCoreMemoryScanner) InitializeRegionMallocBlockCounts() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initializeRegionMallocBlockCounts")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initializeRegionMallocBlockCounts"}
		return err
	}
	v._initializeRegionMallocBlockCounts()
	return nil
}

// CanInitializeRegionMallocBlockCounts reports whether the receiver responds to the private selector _initializeRegionMallocBlockCounts.
func (v VMUKernelCoreMemoryScanner) CanInitializeRegionMallocBlockCounts() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initializeRegionMallocBlockCounts"))
}
func (v VMUKernelCoreMemoryScanner) ZoneNameForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("zoneNameForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress(address unsafe.Pointer, address2 unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setClassStructureFieldScanValueAtSourceAddress:toCorrectedAddress:"), address, address2)
}
func (v VMUKernelCoreMemoryScanner) NodeForAddress(address uint64) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeForAddress:"), address)
	return rv
}
func (v VMUKernelCoreMemoryScanner) _sortAndClassifyBlocks() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_sortAndClassifyBlocks"))
}

// SortAndClassifyBlocks is an exported wrapper for the private method _sortAndClassifyBlocks.
func (v VMUKernelCoreMemoryScanner) SortAndClassifyBlocks() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_sortAndClassifyBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sortAndClassifyBlocks"}
		return err
	}
	v._sortAndClassifyBlocks()
	return nil
}

// CanSortAndClassifyBlocks reports whether the receiver responds to the private selector _sortAndClassifyBlocks.
func (v VMUKernelCoreMemoryScanner) CanSortAndClassifyBlocks() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_sortAndClassifyBlocks"))
}
func (v VMUKernelCoreMemoryScanner) RefineTypesWithOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("refineTypesWithOverlay:"), overlay)
}
func (v VMUKernelCoreMemoryScanner) _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:"), unsafe.Pointer(nodes), count, recorder)
	return rv
}

// RemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder is an exported wrapper for the private method _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder.
func (v VMUKernelCoreMemoryScanner) RemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder unsafe.Pointer) (uint32, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:"}
		return 0, err
	}
	return v._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes, count, recorder), nil
}

// CanRemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder reports whether the receiver responds to the private selector _removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:.
func (v VMUKernelCoreMemoryScanner) CanRemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:"))
}
func (v VMUKernelCoreMemoryScanner) Dealloc() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dealloc"))
}
func (v VMUKernelCoreMemoryScanner) VmuTask() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuTask"))
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) _buildRegionFirstBlockIndexOnPageArrays() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_buildRegionFirstBlockIndexOnPageArrays"))
}

// BuildRegionFirstBlockIndexOnPageArrays is an exported wrapper for the private method _buildRegionFirstBlockIndexOnPageArrays.
func (v VMUKernelCoreMemoryScanner) BuildRegionFirstBlockIndexOnPageArrays() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_buildRegionFirstBlockIndexOnPageArrays")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_buildRegionFirstBlockIndexOnPageArrays"}
		return err
	}
	v._buildRegionFirstBlockIndexOnPageArrays()
	return nil
}

// CanBuildRegionFirstBlockIndexOnPageArrays reports whether the receiver responds to the private selector _buildRegionFirstBlockIndexOnPageArrays.
func (v VMUKernelCoreMemoryScanner) CanBuildRegionFirstBlockIndexOnPageArrays() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_buildRegionFirstBlockIndexOnPageArrays"))
}
func (v VMUKernelCoreMemoryScanner) EnumerateNodesWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateNodesWithBlock:"), block)
	return rv
}
func (v VMUKernelCoreMemoryScanner) AddMallocNodes(nodes objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addMallocNodes:"), nodes)
}
func (v VMUKernelCoreMemoryScanner) _addSpecialNodesFromTask() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_addSpecialNodesFromTask"))
}

// AddSpecialNodesFromTask is an exported wrapper for the private method _addSpecialNodesFromTask.
func (v VMUKernelCoreMemoryScanner) AddSpecialNodesFromTask() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_addSpecialNodesFromTask")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addSpecialNodesFromTask"}
		return err
	}
	v._addSpecialNodesFromTask()
	return nil
}

// CanAddSpecialNodesFromTask reports whether the receiver responds to the private selector _addSpecialNodesFromTask.
func (v VMUKernelCoreMemoryScanner) CanAddSpecialNodesFromTask() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_addSpecialNodesFromTask"))
}
func (v VMUKernelCoreMemoryScanner) _cachedVariantForGenericInfoVariantKey(info objectivec.IObject, key uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_cachedVariantForGenericInfo:variantKey:"), info, key)
	return objectivec.Object{ID: rv}
}

// CachedVariantForGenericInfoVariantKey is an exported wrapper for the private method _cachedVariantForGenericInfoVariantKey.
func (v VMUKernelCoreMemoryScanner) CachedVariantForGenericInfoVariantKey(info objectivec.IObject, key uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_cachedVariantForGenericInfo:variantKey:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_cachedVariantForGenericInfo:variantKey:"}
		return nil, err
	}
	return v._cachedVariantForGenericInfoVariantKey(info, key), nil
}

// CanCachedVariantForGenericInfoVariantKey reports whether the receiver responds to the private selector _cachedVariantForGenericInfo:variantKey:.
func (v VMUKernelCoreMemoryScanner) CanCachedVariantForGenericInfoVariantKey() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_cachedVariantForGenericInfo:variantKey:"))
}
func (v VMUKernelCoreMemoryScanner) _destroyLinearClassInfos() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_destroyLinearClassInfos"))
}

// DestroyLinearClassInfos is an exported wrapper for the private method _destroyLinearClassInfos.
func (v VMUKernelCoreMemoryScanner) DestroyLinearClassInfos() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_destroyLinearClassInfos")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_destroyLinearClassInfos"}
		return err
	}
	v._destroyLinearClassInfos()
	return nil
}

// CanDestroyLinearClassInfos reports whether the receiver responds to the private selector _destroyLinearClassInfos.
func (v VMUKernelCoreMemoryScanner) CanDestroyLinearClassInfos() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_destroyLinearClassInfos"))
}
func (v VMUKernelCoreMemoryScanner) SetNodeScanningLogger(logger unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setNodeScanningLogger:"), logger)
}
func (v VMUKernelCoreMemoryScanner) _callRemoteMallocEnumeratorsBlock(enumerators uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_callRemoteMallocEnumerators:block:"), enumerators, block)
}

// CallRemoteMallocEnumeratorsBlock is an exported wrapper for the private method _callRemoteMallocEnumeratorsBlock.
func (v VMUKernelCoreMemoryScanner) CallRemoteMallocEnumeratorsBlock(enumerators uint32, block unsafe.Pointer) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_callRemoteMallocEnumerators:block:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_callRemoteMallocEnumerators:block:"}
		return err
	}
	v._callRemoteMallocEnumeratorsBlock(enumerators, block)
	return nil
}

// CanCallRemoteMallocEnumeratorsBlock reports whether the receiver responds to the private selector _callRemoteMallocEnumerators:block:.
func (v VMUKernelCoreMemoryScanner) CanCallRemoteMallocEnumeratorsBlock() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_callRemoteMallocEnumerators:block:"))
}
func (v VMUKernelCoreMemoryScanner) _enumerateZallocZonesBlocks(zones bool, blocks bool) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_enumerateZallocZones:blocks:"), zones, blocks)
}

// EnumerateZallocZonesBlocks is an exported wrapper for the private method _enumerateZallocZonesBlocks.
func (v VMUKernelCoreMemoryScanner) EnumerateZallocZonesBlocks(zones bool, blocks bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_enumerateZallocZones:blocks:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_enumerateZallocZones:blocks:"}
		return err
	}
	v._enumerateZallocZonesBlocks(zones, blocks)
	return nil
}

// CanEnumerateZallocZonesBlocks reports whether the receiver responds to the private selector _enumerateZallocZones:blocks:.
func (v VMUKernelCoreMemoryScanner) CanEnumerateZallocZonesBlocks() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_enumerateZallocZones:blocks:"))
}
func (v VMUKernelCoreMemoryScanner) _identifyNonObjectsPointedToByTypedIvars(ivars uint32) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_identifyNonObjectsPointedToByTypedIvars:"), ivars)
}

// IdentifyNonObjectsPointedToByTypedIvars is an exported wrapper for the private method _identifyNonObjectsPointedToByTypedIvars.
func (v VMUKernelCoreMemoryScanner) IdentifyNonObjectsPointedToByTypedIvars(ivars uint32) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_identifyNonObjectsPointedToByTypedIvars:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_identifyNonObjectsPointedToByTypedIvars:"}
		return err
	}
	v._identifyNonObjectsPointedToByTypedIvars(ivars)
	return nil
}

// CanIdentifyNonObjectsPointedToByTypedIvars reports whether the receiver responds to the private selector _identifyNonObjectsPointedToByTypedIvars:.
func (v VMUKernelCoreMemoryScanner) CanIdentifyNonObjectsPointedToByTypedIvars() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_identifyNonObjectsPointedToByTypedIvars:"))
}
func (v VMUKernelCoreMemoryScanner) _typeNameForZoneName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_typeNameForZoneName:"), name)
	return objectivec.Object{ID: rv}
}

// TypeNameForZoneName is an exported wrapper for the private method _typeNameForZoneName.
func (v VMUKernelCoreMemoryScanner) TypeNameForZoneName(name objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_typeNameForZoneName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_typeNameForZoneName:"}
		return nil, err
	}
	return v._typeNameForZoneName(name), nil
}

// CanTypeNameForZoneName reports whether the receiver responds to the private selector _typeNameForZoneName:.
func (v VMUKernelCoreMemoryScanner) CanTypeNameForZoneName() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_typeNameForZoneName:"))
}
func (v VMUKernelCoreMemoryScanner) _withMemoryReaderBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_withMemoryReaderBlock:"), block)
}

// WithMemoryReaderBlock is an exported wrapper for the private method _withMemoryReaderBlock.
func (v VMUKernelCoreMemoryScanner) WithMemoryReaderBlock(block unsafe.Pointer) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_withMemoryReaderBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_withMemoryReaderBlock:"}
		return err
	}
	v._withMemoryReaderBlock(block)
	return nil
}

// CanWithMemoryReaderBlock reports whether the receiver responds to the private selector _withMemoryReaderBlock:.
func (v VMUKernelCoreMemoryScanner) CanWithMemoryReaderBlock() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_withMemoryReaderBlock:"))
}
func (v VMUKernelCoreMemoryScanner) InitWithVMUTaskOptions(vmutask objectivec.IObject, options uint64) VMUKernelCoreMemoryScanner {
	rv := objc.SendIfResponds[VMUKernelCoreMemoryScanner](v.ID, objc.Sel("initWithVMUTask:options:"), vmutask, options)
	return rv
}

func (v VMUKernelCoreMemoryScanner) SuspendTimeContinuous() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("suspendTimeContinuous"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) MemoryCache() IVMUTaskMemoryCache {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("memoryCache"))
	return VMUTaskMemoryCacheFromID(objc.ID(rv))
}
func (v VMUKernelCoreMemoryScanner) ObjectIdentifier() IVMUObjectIdentifier {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("objectIdentifier"))
	return VMUObjectIdentifierFromID(objc.ID(rv))
}
func (v VMUKernelCoreMemoryScanner) ScanOverlay() IVMUScanOverlay {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("scanOverlay"))
	return VMUScanOverlayFromID(objc.ID(rv))
}
func (v VMUKernelCoreMemoryScanner) Regions() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("regions"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) Blocks() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("blocks"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) AbandonedMarkingEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("abandonedMarkingEnabled"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) SetAbandonedMarkingEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAbandonedMarkingEnabled:"), value)
}
func (v VMUKernelCoreMemoryScanner) RecordRuntimeMetadataChunkInfo() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("recordRuntimeMetadataChunkInfo"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) SetRecordRuntimeMetadataChunkInfo(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setRecordRuntimeMetadataChunkInfo:"), value)
}
func (v VMUKernelCoreMemoryScanner) ExactScanningEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("exactScanningEnabled"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) SetExactScanningEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setExactScanningEnabled:"), value)
}
func (v VMUKernelCoreMemoryScanner) MaxInteriorOffset() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("maxInteriorOffset"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) SetMaxInteriorOffset(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setMaxInteriorOffset:"), value)
}
func (v VMUKernelCoreMemoryScanner) ScanningMask() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("scanningMask"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) SetScanningMask(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setScanningMask:"), value)
}
func (v VMUKernelCoreMemoryScanner) DebugTimer() IVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugTimer"))
	return VMUDebugTimerFromID(objc.ID(rv))
}
func (v VMUKernelCoreMemoryScanner) SetDebugTimer(value IVMUDebugTimer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDebugTimer:"), value)
}
func (v VMUKernelCoreMemoryScanner) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (v VMUKernelCoreMemoryScanner) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (v VMUKernelCoreMemoryScanner) NodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeCount"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) ZoneCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("zoneCount"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) MallocNodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("mallocNodeCount"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) RealizedClasses() IVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("realizedClasses"))
	return VMUClassInfoMapFromID(objc.ID(rv))
}
func (v VMUKernelCoreMemoryScanner) Pid() int {
	rv := objc.SendIfResponds[int](v.ID, objc.Sel("pid"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) Is64bit() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("is64bit"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) IsTranslatedByRosetta() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isTranslatedByRosetta"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) VmPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("vmPageSize"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) KernelPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("kernelPageSize"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) HasClassInfosDerivedFromStackBacktraces() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasClassInfosDerivedFromStackBacktraces"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) RegionCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("regionCount"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) NodeNamespaceSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeNamespaceSize"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUKernelCoreMemoryScanner) ProcessDescriptionString() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processDescriptionString"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUKernelCoreMemoryScanner) ExecutablePath() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("executablePath"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUKernelCoreMemoryScanner) BinaryImagesDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binaryImagesDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUKernelCoreMemoryScanner) PhysicalFootprint() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("physicalFootprint"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) PhysicalFootprintPeak() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("physicalFootprintPeak"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) Ledger() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("ledger"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (v VMUKernelCoreMemoryScanner) IdleExitStatus() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("idleExitStatus"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](v.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (v VMUKernelCoreMemoryScanner) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUKernelCoreMemoryScanner) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
