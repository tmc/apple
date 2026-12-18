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
//   - [VMUKernelCoreMemoryScanner._addSpecialNodesFromTask]
//   - [VMUKernelCoreMemoryScanner._addThreadNodesFromTask]
//   - [VMUKernelCoreMemoryScanner._buildRegionFirstBlockIndexOnPageArrays]
//   - [VMUKernelCoreMemoryScanner._cachedVariantForGenericInfoVariantKey]
//   - [VMUKernelCoreMemoryScanner._callRemoteMallocEnumeratorsBlock]
//   - [VMUKernelCoreMemoryScanner._destroyLinearClassInfos]
//   - [VMUKernelCoreMemoryScanner._enumerateZallocZonesBlocks]
//   - [VMUKernelCoreMemoryScanner._findMarkedAbandonedBlocks]
//   - [VMUKernelCoreMemoryScanner._identifyAllocations]
//   - [VMUKernelCoreMemoryScanner._identifyNonObjectsPointedToByTypedIvars]
//   - [VMUKernelCoreMemoryScanner._identifyNonObjectsUsingStackBacktrace]
//   - [VMUKernelCoreMemoryScanner._identifyObjectsUsingIsaPointers]
//   - [VMUKernelCoreMemoryScanner._indexForClassInfo]
//   - [VMUKernelCoreMemoryScanner._initializeRegionMallocBlockCounts]
//   - [VMUKernelCoreMemoryScanner._lengthOfMappedFileOfRegion]
//   - [VMUKernelCoreMemoryScanner._nodeForAddressCheckMaxInteriorOffset]
//   - [VMUKernelCoreMemoryScanner._readonlyRegionRanges]
//   - [VMUKernelCoreMemoryScanner._registerVariantForGenericInfoVariantKey]
//   - [VMUKernelCoreMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [VMUKernelCoreMemoryScanner._shortenScannableRangeOfMappedFile]
//   - [VMUKernelCoreMemoryScanner._sortAndClassifyBlocks]
//   - [VMUKernelCoreMemoryScanner._sortBlocks]
//   - [VMUKernelCoreMemoryScanner._typeNameForZoneName]
//   - [VMUKernelCoreMemoryScanner._updateLinearClassInfos]
//   - [VMUKernelCoreMemoryScanner._withMemoryReaderBlock]
//   - [VMUKernelCoreMemoryScanner._withOrderedNodeMapper]
//   - [VMUKernelCoreMemoryScanner.AbandonedMarkingEnabled]
//   - [VMUKernelCoreMemoryScanner.SetAbandonedMarkingEnabled]
//   - [VMUKernelCoreMemoryScanner.AddAllNodesFromTaskWithError]
//   - [VMUKernelCoreMemoryScanner.AddMallocNodes]
//   - [VMUKernelCoreMemoryScanner.AddMallocNodesFromTask]
//   - [VMUKernelCoreMemoryScanner.AddMallocNodesFromTaskWithError]
//   - [VMUKernelCoreMemoryScanner.AddRootNodesFromTask]
//   - [VMUKernelCoreMemoryScanner.AddRootNodesFromTaskWithError]
//   - [VMUKernelCoreMemoryScanner.AddressIsInDataSegment]
//   - [VMUKernelCoreMemoryScanner.ApplyTypeOverlayToMutableInfo]
//   - [VMUKernelCoreMemoryScanner.BinaryImagesDescription]
//   - [VMUKernelCoreMemoryScanner.Blocks]
//   - [VMUKernelCoreMemoryScanner.ClassInfoForObjectAtAddress]
//   - [VMUKernelCoreMemoryScanner.ClearCrashReporterInfoForMappedFileRegion]
//   - [VMUKernelCoreMemoryScanner.CopyUserMarked]
//   - [VMUKernelCoreMemoryScanner.DebugTimer]
//   - [VMUKernelCoreMemoryScanner.SetDebugTimer]
//   - [VMUKernelCoreMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [VMUKernelCoreMemoryScanner.EnumerateNodesWithBlock]
//   - [VMUKernelCoreMemoryScanner.EnumerateObjectsWithBlock]
//   - [VMUKernelCoreMemoryScanner.EnumerateReferencesWithBlock]
//   - [VMUKernelCoreMemoryScanner.EnumerateRegionsWithBlock]
//   - [VMUKernelCoreMemoryScanner.ExactScanningEnabled]
//   - [VMUKernelCoreMemoryScanner.SetExactScanningEnabled]
//   - [VMUKernelCoreMemoryScanner.ExecutablePath]
//   - [VMUKernelCoreMemoryScanner.GetCachedScanInfoForClassWithIsaClassInfoScanCaches]
//   - [VMUKernelCoreMemoryScanner.HasClassInfosDerivedFromStackBacktraces]
//   - [VMUKernelCoreMemoryScanner.HasLabelsForNodes]
//   - [VMUKernelCoreMemoryScanner.IdleExitStatus]
//   - [VMUKernelCoreMemoryScanner.Is64bit]
//   - [VMUKernelCoreMemoryScanner.IsTranslatedByRosetta]
//   - [VMUKernelCoreMemoryScanner.KernelPageSize]
//   - [VMUKernelCoreMemoryScanner.LabelForNode]
//   - [VMUKernelCoreMemoryScanner.Ledger]
//   - [VMUKernelCoreMemoryScanner.LedgerValueForKeyKeyExists]
//   - [VMUKernelCoreMemoryScanner.MallocNodeCount]
//   - [VMUKernelCoreMemoryScanner.MaxInteriorOffset]
//   - [VMUKernelCoreMemoryScanner.SetMaxInteriorOffset]
//   - [VMUKernelCoreMemoryScanner.MemoryCache]
//   - [VMUKernelCoreMemoryScanner.NodeCount]
//   - [VMUKernelCoreMemoryScanner.NodeForAddress]
//   - [VMUKernelCoreMemoryScanner.NodeNamespaceSize]
//   - [VMUKernelCoreMemoryScanner.ObjectContentLevel]
//   - [VMUKernelCoreMemoryScanner.SetObjectContentLevel]
//   - [VMUKernelCoreMemoryScanner.ObjectIdentifier]
//   - [VMUKernelCoreMemoryScanner.PhysicalFootprint]
//   - [VMUKernelCoreMemoryScanner.PhysicalFootprintPeak]
//   - [VMUKernelCoreMemoryScanner.Pid]
//   - [VMUKernelCoreMemoryScanner.PrintRuntimeMetadataInfo]
//   - [VMUKernelCoreMemoryScanner.ProcessDescriptionString]
//   - [VMUKernelCoreMemoryScanner.ProcessName]
//   - [VMUKernelCoreMemoryScanner.ProcessSnapshotGraph]
//   - [VMUKernelCoreMemoryScanner.ProcessSnapshotGraphWithOptions]
//   - [VMUKernelCoreMemoryScanner.RealizedClasses]
//   - [VMUKernelCoreMemoryScanner.RecordRuntimeMetadataChunkInfo]
//   - [VMUKernelCoreMemoryScanner.SetRecordRuntimeMetadataChunkInfo]
//   - [VMUKernelCoreMemoryScanner.RefineTypesWithOverlay]
//   - [VMUKernelCoreMemoryScanner.RegionCount]
//   - [VMUKernelCoreMemoryScanner.Regions]
//   - [VMUKernelCoreMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [VMUKernelCoreMemoryScanner.ScanOverlay]
//   - [VMUKernelCoreMemoryScanner.ScanningMask]
//   - [VMUKernelCoreMemoryScanner.SetScanningMask]
//   - [VMUKernelCoreMemoryScanner.SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress]
//   - [VMUKernelCoreMemoryScanner.SetNodeScanningLogger]
//   - [VMUKernelCoreMemoryScanner.SetReferenceScanningLogger]
//   - [VMUKernelCoreMemoryScanner.ShortLabelForNode]
//   - [VMUKernelCoreMemoryScanner.ShowRawClassNames]
//   - [VMUKernelCoreMemoryScanner.SetShowRawClassNames]
//   - [VMUKernelCoreMemoryScanner.SuspendTimeContinuous]
//   - [VMUKernelCoreMemoryScanner.ThreadCount]
//   - [VMUKernelCoreMemoryScanner.UnmapAllRegions]
//   - [VMUKernelCoreMemoryScanner.VmPageSize]
//   - [VMUKernelCoreMemoryScanner.VmuTask]
//   - [VMUKernelCoreMemoryScanner.VmuVMRegionForAddress]
//   - [VMUKernelCoreMemoryScanner.VmuVMRegionForNode]
//   - [VMUKernelCoreMemoryScanner.WithContentForNodeBlock]
//   - [VMUKernelCoreMemoryScanner.ZoneCount]
//   - [VMUKernelCoreMemoryScanner.ZoneNameForIndex]
//   - [VMUKernelCoreMemoryScanner.ZoneNameForNode]
//   - [VMUKernelCoreMemoryScanner.InitWithVMUTaskOptions]
//   - [VMUKernelCoreMemoryScanner.DebugDescription]
//   - [VMUKernelCoreMemoryScanner.Description]
//   - [VMUKernelCoreMemoryScanner.Hash]
//   - [VMUKernelCoreMemoryScanner.Superclass]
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
//   - [IVMUKernelCoreMemoryScanner._addSpecialNodesFromTask]
//   - [IVMUKernelCoreMemoryScanner._addThreadNodesFromTask]
//   - [IVMUKernelCoreMemoryScanner._buildRegionFirstBlockIndexOnPageArrays]
//   - [IVMUKernelCoreMemoryScanner._cachedVariantForGenericInfoVariantKey]
//   - [IVMUKernelCoreMemoryScanner._callRemoteMallocEnumeratorsBlock]
//   - [IVMUKernelCoreMemoryScanner._destroyLinearClassInfos]
//   - [IVMUKernelCoreMemoryScanner._enumerateZallocZonesBlocks]
//   - [IVMUKernelCoreMemoryScanner._findMarkedAbandonedBlocks]
//   - [IVMUKernelCoreMemoryScanner._identifyAllocations]
//   - [IVMUKernelCoreMemoryScanner._identifyNonObjectsPointedToByTypedIvars]
//   - [IVMUKernelCoreMemoryScanner._identifyNonObjectsUsingStackBacktrace]
//   - [IVMUKernelCoreMemoryScanner._identifyObjectsUsingIsaPointers]
//   - [IVMUKernelCoreMemoryScanner._indexForClassInfo]
//   - [IVMUKernelCoreMemoryScanner._initializeRegionMallocBlockCounts]
//   - [IVMUKernelCoreMemoryScanner._lengthOfMappedFileOfRegion]
//   - [IVMUKernelCoreMemoryScanner._nodeForAddressCheckMaxInteriorOffset]
//   - [IVMUKernelCoreMemoryScanner._readonlyRegionRanges]
//   - [IVMUKernelCoreMemoryScanner._registerVariantForGenericInfoVariantKey]
//   - [IVMUKernelCoreMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder]
//   - [IVMUKernelCoreMemoryScanner._shortenScannableRangeOfMappedFile]
//   - [IVMUKernelCoreMemoryScanner._sortAndClassifyBlocks]
//   - [IVMUKernelCoreMemoryScanner._sortBlocks]
//   - [IVMUKernelCoreMemoryScanner._typeNameForZoneName]
//   - [IVMUKernelCoreMemoryScanner._updateLinearClassInfos]
//   - [IVMUKernelCoreMemoryScanner._withMemoryReaderBlock]
//   - [IVMUKernelCoreMemoryScanner._withOrderedNodeMapper]
//   - [IVMUKernelCoreMemoryScanner.AbandonedMarkingEnabled]
//   - [IVMUKernelCoreMemoryScanner.SetAbandonedMarkingEnabled]
//   - [IVMUKernelCoreMemoryScanner.AddAllNodesFromTaskWithError]
//   - [IVMUKernelCoreMemoryScanner.AddMallocNodes]
//   - [IVMUKernelCoreMemoryScanner.AddMallocNodesFromTask]
//   - [IVMUKernelCoreMemoryScanner.AddMallocNodesFromTaskWithError]
//   - [IVMUKernelCoreMemoryScanner.AddRootNodesFromTask]
//   - [IVMUKernelCoreMemoryScanner.AddRootNodesFromTaskWithError]
//   - [IVMUKernelCoreMemoryScanner.AddressIsInDataSegment]
//   - [IVMUKernelCoreMemoryScanner.ApplyTypeOverlayToMutableInfo]
//   - [IVMUKernelCoreMemoryScanner.BinaryImagesDescription]
//   - [IVMUKernelCoreMemoryScanner.Blocks]
//   - [IVMUKernelCoreMemoryScanner.ClassInfoForObjectAtAddress]
//   - [IVMUKernelCoreMemoryScanner.ClearCrashReporterInfoForMappedFileRegion]
//   - [IVMUKernelCoreMemoryScanner.CopyUserMarked]
//   - [IVMUKernelCoreMemoryScanner.DebugTimer]
//   - [IVMUKernelCoreMemoryScanner.SetDebugTimer]
//   - [IVMUKernelCoreMemoryScanner.EnumerateMarkedObjectsWithBlock]
//   - [IVMUKernelCoreMemoryScanner.EnumerateNodesWithBlock]
//   - [IVMUKernelCoreMemoryScanner.EnumerateObjectsWithBlock]
//   - [IVMUKernelCoreMemoryScanner.EnumerateReferencesWithBlock]
//   - [IVMUKernelCoreMemoryScanner.EnumerateRegionsWithBlock]
//   - [IVMUKernelCoreMemoryScanner.ExactScanningEnabled]
//   - [IVMUKernelCoreMemoryScanner.SetExactScanningEnabled]
//   - [IVMUKernelCoreMemoryScanner.ExecutablePath]
//   - [IVMUKernelCoreMemoryScanner.GetCachedScanInfoForClassWithIsaClassInfoScanCaches]
//   - [IVMUKernelCoreMemoryScanner.HasClassInfosDerivedFromStackBacktraces]
//   - [IVMUKernelCoreMemoryScanner.HasLabelsForNodes]
//   - [IVMUKernelCoreMemoryScanner.IdleExitStatus]
//   - [IVMUKernelCoreMemoryScanner.Is64bit]
//   - [IVMUKernelCoreMemoryScanner.IsTranslatedByRosetta]
//   - [IVMUKernelCoreMemoryScanner.KernelPageSize]
//   - [IVMUKernelCoreMemoryScanner.LabelForNode]
//   - [IVMUKernelCoreMemoryScanner.Ledger]
//   - [IVMUKernelCoreMemoryScanner.LedgerValueForKeyKeyExists]
//   - [IVMUKernelCoreMemoryScanner.MallocNodeCount]
//   - [IVMUKernelCoreMemoryScanner.MaxInteriorOffset]
//   - [IVMUKernelCoreMemoryScanner.SetMaxInteriorOffset]
//   - [IVMUKernelCoreMemoryScanner.MemoryCache]
//   - [IVMUKernelCoreMemoryScanner.NodeCount]
//   - [IVMUKernelCoreMemoryScanner.NodeForAddress]
//   - [IVMUKernelCoreMemoryScanner.NodeNamespaceSize]
//   - [IVMUKernelCoreMemoryScanner.ObjectContentLevel]
//   - [IVMUKernelCoreMemoryScanner.SetObjectContentLevel]
//   - [IVMUKernelCoreMemoryScanner.ObjectIdentifier]
//   - [IVMUKernelCoreMemoryScanner.PhysicalFootprint]
//   - [IVMUKernelCoreMemoryScanner.PhysicalFootprintPeak]
//   - [IVMUKernelCoreMemoryScanner.Pid]
//   - [IVMUKernelCoreMemoryScanner.PrintRuntimeMetadataInfo]
//   - [IVMUKernelCoreMemoryScanner.ProcessDescriptionString]
//   - [IVMUKernelCoreMemoryScanner.ProcessName]
//   - [IVMUKernelCoreMemoryScanner.ProcessSnapshotGraph]
//   - [IVMUKernelCoreMemoryScanner.ProcessSnapshotGraphWithOptions]
//   - [IVMUKernelCoreMemoryScanner.RealizedClasses]
//   - [IVMUKernelCoreMemoryScanner.RecordRuntimeMetadataChunkInfo]
//   - [IVMUKernelCoreMemoryScanner.SetRecordRuntimeMetadataChunkInfo]
//   - [IVMUKernelCoreMemoryScanner.RefineTypesWithOverlay]
//   - [IVMUKernelCoreMemoryScanner.RegionCount]
//   - [IVMUKernelCoreMemoryScanner.Regions]
//   - [IVMUKernelCoreMemoryScanner.ScanNodesWithReferenceRecorder]
//   - [IVMUKernelCoreMemoryScanner.ScanOverlay]
//   - [IVMUKernelCoreMemoryScanner.ScanningMask]
//   - [IVMUKernelCoreMemoryScanner.SetScanningMask]
//   - [IVMUKernelCoreMemoryScanner.SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress]
//   - [IVMUKernelCoreMemoryScanner.SetNodeScanningLogger]
//   - [IVMUKernelCoreMemoryScanner.SetReferenceScanningLogger]
//   - [IVMUKernelCoreMemoryScanner.ShortLabelForNode]
//   - [IVMUKernelCoreMemoryScanner.ShowRawClassNames]
//   - [IVMUKernelCoreMemoryScanner.SetShowRawClassNames]
//   - [IVMUKernelCoreMemoryScanner.SuspendTimeContinuous]
//   - [IVMUKernelCoreMemoryScanner.ThreadCount]
//   - [IVMUKernelCoreMemoryScanner.UnmapAllRegions]
//   - [IVMUKernelCoreMemoryScanner.VmPageSize]
//   - [IVMUKernelCoreMemoryScanner.VmuTask]
//   - [IVMUKernelCoreMemoryScanner.VmuVMRegionForAddress]
//   - [IVMUKernelCoreMemoryScanner.VmuVMRegionForNode]
//   - [IVMUKernelCoreMemoryScanner.WithContentForNodeBlock]
//   - [IVMUKernelCoreMemoryScanner.ZoneCount]
//   - [IVMUKernelCoreMemoryScanner.ZoneNameForIndex]
//   - [IVMUKernelCoreMemoryScanner.ZoneNameForNode]
//   - [IVMUKernelCoreMemoryScanner.InitWithVMUTaskOptions]
//   - [IVMUKernelCoreMemoryScanner.DebugDescription]
//   - [IVMUKernelCoreMemoryScanner.Description]
//   - [IVMUKernelCoreMemoryScanner.Hash]
//   - [IVMUKernelCoreMemoryScanner.Superclass]
type IVMUKernelCoreMemoryScanner interface {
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
	DebugTimer() IVMUDebugTimer
	SetDebugTimer(value IVMUDebugTimer)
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
	Regions() *VMURegionNode
	ScanNodesWithReferenceRecorder(recorder VoidHandler)
	ScanOverlay() IVMUScanOverlay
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
	InitWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) VMUKernelCoreMemoryScanner
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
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

func NewVMUKernelCoreMemoryScannerWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) VMUKernelCoreMemoryScanner {
	instance := getVMUKernelCoreMemoryScannerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMUTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUKernelCoreMemoryScanner{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:options:"), vMUTask, options)
	return VMUKernelCoreMemoryScannerFromID(rv)
}

func (v VMUKernelCoreMemoryScanner) _addSpecialNodesFromTask() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_addSpecialNodesFromTask"))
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
func (v VMUKernelCoreMemoryScanner) _addThreadNodesFromTask() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_addThreadNodesFromTask"))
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
func (v VMUKernelCoreMemoryScanner) _buildRegionFirstBlockIndexOnPageArrays() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_buildRegionFirstBlockIndexOnPageArrays"))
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
func (v VMUKernelCoreMemoryScanner) _callRemoteMallocEnumeratorsBlock(enumerators uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_callRemoteMallocEnumerators:block:"), enumerators, _block1)
}

// CallRemoteMallocEnumeratorsBlock is an exported wrapper for the private method _callRemoteMallocEnumeratorsBlock.
func (v VMUKernelCoreMemoryScanner) CallRemoteMallocEnumeratorsBlock(enumerators uint32, block VoidHandler) error {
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
func (v VMUKernelCoreMemoryScanner) _destroyLinearClassInfos() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_destroyLinearClassInfos"))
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
func (v VMUKernelCoreMemoryScanner) _enumerateZallocZonesBlocks(zones bool, blocks bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_enumerateZallocZones:blocks:"), zones, blocks)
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
func (v VMUKernelCoreMemoryScanner) _findMarkedAbandonedBlocks() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_findMarkedAbandonedBlocks"))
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
func (v VMUKernelCoreMemoryScanner) _identifyAllocations() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_identifyAllocations"))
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
func (v VMUKernelCoreMemoryScanner) _identifyNonObjectsPointedToByTypedIvars(ivars uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_identifyNonObjectsPointedToByTypedIvars:"), ivars)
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
func (v VMUKernelCoreMemoryScanner) _identifyNonObjectsUsingStackBacktrace() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_identifyNonObjectsUsingStackBacktrace"))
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
func (v VMUKernelCoreMemoryScanner) _identifyObjectsUsingIsaPointers() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_identifyObjectsUsingIsaPointers"))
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
func (v VMUKernelCoreMemoryScanner) _initializeRegionMallocBlockCounts() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_initializeRegionMallocBlockCounts"))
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
func (v VMUKernelCoreMemoryScanner) _registerVariantForGenericInfoVariantKey(variant objectivec.IObject, info objectivec.IObject, key uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_registerVariant:forGenericInfo:variantKey:"), variant, info, key)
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
func (v VMUKernelCoreMemoryScanner) _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder VoidHandler) uint32 {
	_block2, _cleanup2 := NewVoidBlock(recorder)
	defer _cleanup2()
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("_removeFalsePositiveLeakedVMregionsFromNodes:nodeCount:recorder:"), nodes, count, _block2)
	return rv
}

// RemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder is an exported wrapper for the private method _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder.
func (v VMUKernelCoreMemoryScanner) RemoveFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes *uint32, count uint32, recorder VoidHandler) (uint32, error) {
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
func (v VMUKernelCoreMemoryScanner) _shortenScannableRangeOfMappedFile(file uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_shortenScannableRangeOfMappedFile:"), file)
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
func (v VMUKernelCoreMemoryScanner) _sortAndClassifyBlocks() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_sortAndClassifyBlocks"))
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
func (v VMUKernelCoreMemoryScanner) _sortBlocks() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_sortBlocks"))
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
func (v VMUKernelCoreMemoryScanner) _updateLinearClassInfos() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_updateLinearClassInfos"))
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
func (v VMUKernelCoreMemoryScanner) _withMemoryReaderBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_withMemoryReaderBlock:"), _block0)
}

// WithMemoryReaderBlock is an exported wrapper for the private method _withMemoryReaderBlock.
func (v VMUKernelCoreMemoryScanner) WithMemoryReaderBlock(block VoidHandler) error {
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
func (v VMUKernelCoreMemoryScanner) _withOrderedNodeMapper(mapper VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(mapper)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_withOrderedNodeMapper:"), _block0)
}

// WithOrderedNodeMapper is an exported wrapper for the private method _withOrderedNodeMapper.
func (v VMUKernelCoreMemoryScanner) WithOrderedNodeMapper(mapper VoidHandler) error {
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
func (v VMUKernelCoreMemoryScanner) AddAllNodesFromTaskWithError() (bool, error) {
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
func (v VMUKernelCoreMemoryScanner) AddMallocNodes(nodes objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addMallocNodes:"), nodes)
}
func (v VMUKernelCoreMemoryScanner) AddMallocNodesFromTask() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addMallocNodesFromTask"))
}
func (v VMUKernelCoreMemoryScanner) AddMallocNodesFromTaskWithError() (bool, error) {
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
func (v VMUKernelCoreMemoryScanner) AddRootNodesFromTask() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addRootNodesFromTask"))
}
func (v VMUKernelCoreMemoryScanner) AddRootNodesFromTaskWithError() (bool, error) {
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
func (v VMUKernelCoreMemoryScanner) AddressIsInDataSegment(segment uint64) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("addressIsInDataSegment:"), segment)
	return rv
}
func (v VMUKernelCoreMemoryScanner) ApplyTypeOverlayToMutableInfo(info objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("applyTypeOverlayToMutableInfo:"), info)
}
func (v VMUKernelCoreMemoryScanner) ClassInfoForObjectAtAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForObjectAtAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) ClearCrashReporterInfoForMappedFileRegion() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("clearCrashReporterInfoForMappedFileRegion"))
}
func (v VMUKernelCoreMemoryScanner) CopyUserMarked() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("copyUserMarked"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block VoidHandler) uint32 {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateMarkedObjects:withBlock:"), objects, _block1)
	return rv
}
func (v VMUKernelCoreMemoryScanner) EnumerateNodesWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateNodesWithBlock:"), _block0)
	return rv
}
func (v VMUKernelCoreMemoryScanner) EnumerateObjectsWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateObjectsWithBlock:"), _block0)
	return rv
}
func (v VMUKernelCoreMemoryScanner) EnumerateReferencesWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateReferencesWithBlock:"), _block0)
	return rv
}
func (v VMUKernelCoreMemoryScanner) EnumerateRegionsWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateRegionsWithBlock:"), _block0)
	return rv
}
func (v VMUKernelCoreMemoryScanner) GetCachedScanInfoForClassWithIsaClassInfoScanCaches(isa uint32, info objectivec.IObject, caches *VMUScanLocationCacheRef) *VMUScanLocationCache {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("getCachedScanInfoForClassWithIsa:classInfo:scanCaches:"), isa, info, unsafe.Pointer(caches))
	return (*VMUScanLocationCache)(rv)
}
func (v VMUKernelCoreMemoryScanner) HasLabelsForNodes() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasLabelsForNodes"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) LabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("ledgerValueForKey:keyExists:"), key, exists)
	return rv
}
func (v VMUKernelCoreMemoryScanner) NodeForAddress(address uint64) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeForAddress:"), address)
	return rv
}
func (v VMUKernelCoreMemoryScanner) PrintRuntimeMetadataInfo() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("printRuntimeMetadataInfo"))
}
func (v VMUKernelCoreMemoryScanner) ProcessSnapshotGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processSnapshotGraph"))
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) ProcessSnapshotGraphWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processSnapshotGraphWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) RefineTypesWithOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("refineTypesWithOverlay:"), overlay)
}
func (v VMUKernelCoreMemoryScanner) ScanNodesWithReferenceRecorder(recorder VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(recorder)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("scanNodesWithReferenceRecorder:"), _block0)
}
func (v VMUKernelCoreMemoryScanner) SetClassStructureFieldScanValueAtSourceAddressToCorrectedAddress(address unsafe.Pointer, address2 unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setClassStructureFieldScanValueAtSourceAddress:toCorrectedAddress:"), address, address2)
}
func (v VMUKernelCoreMemoryScanner) SetNodeScanningLogger(logger VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(logger)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setNodeScanningLogger:"), _block0)
}
func (v VMUKernelCoreMemoryScanner) SetReferenceScanningLogger(logger VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(logger)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setReferenceScanningLogger:"), _block0)
}
func (v VMUKernelCoreMemoryScanner) ShortLabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("shortLabelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) UnmapAllRegions() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("unmapAllRegions"))
}
func (v VMUKernelCoreMemoryScanner) VmuTask() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuTask"))
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) VmuVMRegionForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuVMRegionForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) WithContentForNodeBlock(node uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("withContentForNode:block:"), node, _block1)
}
func (v VMUKernelCoreMemoryScanner) ZoneNameForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("zoneNameForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) ZoneNameForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("zoneNameForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUKernelCoreMemoryScanner) InitWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) VMUKernelCoreMemoryScanner {
	rv := objc.SendIfResponds[VMUKernelCoreMemoryScanner](v.ID, objc.Sel("initWithVMUTask:options:"), vMUTask, options)
	return rv
}

func (v VMUKernelCoreMemoryScanner) AbandonedMarkingEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("abandonedMarkingEnabled"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) SetAbandonedMarkingEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAbandonedMarkingEnabled:"), value)
}
func (v VMUKernelCoreMemoryScanner) BinaryImagesDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binaryImagesDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUKernelCoreMemoryScanner) Blocks() *VMUBlockNode {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("blocks"))
	return (*VMUBlockNode)(rv)
}
func (v VMUKernelCoreMemoryScanner) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUKernelCoreMemoryScanner) DebugTimer() IVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugTimer"))
	return VMUDebugTimerFromID(objc.ID(rv))
}
func (v VMUKernelCoreMemoryScanner) SetDebugTimer(value IVMUDebugTimer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDebugTimer:"), value)
}
func (v VMUKernelCoreMemoryScanner) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUKernelCoreMemoryScanner) ExactScanningEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("exactScanningEnabled"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) SetExactScanningEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setExactScanningEnabled:"), value)
}
func (v VMUKernelCoreMemoryScanner) ExecutablePath() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("executablePath"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUKernelCoreMemoryScanner) HasClassInfosDerivedFromStackBacktraces() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasClassInfosDerivedFromStackBacktraces"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) IdleExitStatus() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("idleExitStatus"))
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
func (v VMUKernelCoreMemoryScanner) KernelPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("kernelPageSize"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) Ledger() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("ledger"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (v VMUKernelCoreMemoryScanner) MallocNodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("mallocNodeCount"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) MaxInteriorOffset() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("maxInteriorOffset"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) SetMaxInteriorOffset(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setMaxInteriorOffset:"), value)
}
func (v VMUKernelCoreMemoryScanner) MemoryCache() IVMUTaskMemoryCache {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("memoryCache"))
	return VMUTaskMemoryCacheFromID(objc.ID(rv))
}
func (v VMUKernelCoreMemoryScanner) NodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeCount"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) NodeNamespaceSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeNamespaceSize"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (v VMUKernelCoreMemoryScanner) ObjectIdentifier() IVMUObjectIdentifier {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("objectIdentifier"))
	return VMUObjectIdentifierFromID(objc.ID(rv))
}
func (v VMUKernelCoreMemoryScanner) PhysicalFootprint() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("physicalFootprint"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) PhysicalFootprintPeak() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("physicalFootprintPeak"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) Pid() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("pid"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) ProcessDescriptionString() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processDescriptionString"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUKernelCoreMemoryScanner) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUKernelCoreMemoryScanner) RealizedClasses() IVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("realizedClasses"))
	return VMUClassInfoMapFromID(objc.ID(rv))
}
func (v VMUKernelCoreMemoryScanner) RecordRuntimeMetadataChunkInfo() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("recordRuntimeMetadataChunkInfo"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) SetRecordRuntimeMetadataChunkInfo(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setRecordRuntimeMetadataChunkInfo:"), value)
}
func (v VMUKernelCoreMemoryScanner) RegionCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("regionCount"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) Regions() *VMURegionNode {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("regions"))
	return (*VMURegionNode)(rv)
}
func (v VMUKernelCoreMemoryScanner) ScanOverlay() IVMUScanOverlay {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("scanOverlay"))
	return VMUScanOverlayFromID(objc.ID(rv))
}
func (v VMUKernelCoreMemoryScanner) ScanningMask() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("scanningMask"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) SetScanningMask(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setScanningMask:"), value)
}
func (v VMUKernelCoreMemoryScanner) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (v VMUKernelCoreMemoryScanner) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) SuspendTimeContinuous() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("suspendTimeContinuous"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) ThreadCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("threadCount"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) VmPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("vmPageSize"))
	return rv
}
func (v VMUKernelCoreMemoryScanner) ZoneCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("zoneCount"))
	return rv
}

// _callRemoteMallocEnumeratorsBlockSync is a synchronous wrapper around [VMUKernelCoreMemoryScanner._callRemoteMallocEnumeratorsBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUKernelCoreMemoryScanner) _callRemoteMallocEnumeratorsBlockSync(ctx context.Context, enumerators uint32) error {
	done := objcresult.New(func(*struct{}) {})
	v._callRemoteMallocEnumeratorsBlock(enumerators, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorderSync is a synchronous wrapper around [VMUKernelCoreMemoryScanner._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUKernelCoreMemoryScanner) _removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorderSync(ctx context.Context, nodes *uint32, count uint32) error {
	done := objcresult.New(func(*struct{}) {})
	v._removeFalsePositiveLeakedVMregionsFromNodesNodeCountRecorder(nodes, count, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _withMemoryReaderBlockSync is a synchronous wrapper around [VMUKernelCoreMemoryScanner._withMemoryReaderBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUKernelCoreMemoryScanner) _withMemoryReaderBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v._withMemoryReaderBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _withOrderedNodeMapperSync is a synchronous wrapper around [VMUKernelCoreMemoryScanner._withOrderedNodeMapper].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUKernelCoreMemoryScanner) _withOrderedNodeMapperSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v._withOrderedNodeMapper(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateMarkedObjectsWithBlockSync is a synchronous wrapper around [VMUKernelCoreMemoryScanner.EnumerateMarkedObjectsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUKernelCoreMemoryScanner) EnumerateMarkedObjectsWithBlockSync(ctx context.Context, objects unsafe.Pointer) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateMarkedObjectsWithBlock(objects, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateNodesWithBlockSync is a synchronous wrapper around [VMUKernelCoreMemoryScanner.EnumerateNodesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUKernelCoreMemoryScanner) EnumerateNodesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateNodesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateObjectsWithBlockSync is a synchronous wrapper around [VMUKernelCoreMemoryScanner.EnumerateObjectsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUKernelCoreMemoryScanner) EnumerateObjectsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateObjectsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateReferencesWithBlockSync is a synchronous wrapper around [VMUKernelCoreMemoryScanner.EnumerateReferencesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUKernelCoreMemoryScanner) EnumerateReferencesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateReferencesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateRegionsWithBlockSync is a synchronous wrapper around [VMUKernelCoreMemoryScanner.EnumerateRegionsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUKernelCoreMemoryScanner) EnumerateRegionsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateRegionsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// ScanNodesWithReferenceRecorderSync is a synchronous wrapper around [VMUKernelCoreMemoryScanner.ScanNodesWithReferenceRecorder].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUKernelCoreMemoryScanner) ScanNodesWithReferenceRecorderSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.ScanNodesWithReferenceRecorder(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetNodeScanningLoggerSync is a synchronous wrapper around [VMUKernelCoreMemoryScanner.SetNodeScanningLogger].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUKernelCoreMemoryScanner) SetNodeScanningLoggerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.SetNodeScanningLogger(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetReferenceScanningLoggerSync is a synchronous wrapper around [VMUKernelCoreMemoryScanner.SetReferenceScanningLogger].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUKernelCoreMemoryScanner) SetReferenceScanningLoggerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.SetReferenceScanningLogger(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// WithContentForNodeBlockSync is a synchronous wrapper around [VMUKernelCoreMemoryScanner.WithContentForNodeBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUKernelCoreMemoryScanner) WithContentForNodeBlockSync(ctx context.Context, node uint32) error {
	done := objcresult.New(func(*struct{}) {})
	v.WithContentForNodeBlock(node, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
