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

// The class instance for the [DvtVMUProcessObjectGraph] class.
var (
	_DvtVMUProcessObjectGraphClass     DvtVMUProcessObjectGraphClass
	_DvtVMUProcessObjectGraphClassOnce sync.Once
)

func getDvtVMUProcessObjectGraphClass() DvtVMUProcessObjectGraphClass {
	_DvtVMUProcessObjectGraphClassOnce.Do(func() {
		_DvtVMUProcessObjectGraphClass = DvtVMUProcessObjectGraphClass{class: objc.GetClass("DVT_VMUProcessObjectGraph")}
	})
	return _DvtVMUProcessObjectGraphClass
}

// GetDvtVMUProcessObjectGraphClass returns the class object for DVT_VMUProcessObjectGraph.
func GetDvtVMUProcessObjectGraphClass() DvtVMUProcessObjectGraphClass {
	return getDvtVMUProcessObjectGraphClass()
}

type DvtVMUProcessObjectGraphClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUProcessObjectGraphClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUProcessObjectGraphClass) Alloc() DvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[DvtVMUProcessObjectGraph](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUProcessObjectGraph.SetThreadNameForThreadPort]
//   - [DvtVMUProcessObjectGraph.ThreadNameForThreadPort]
//   - [DvtVMUProcessObjectGraph.SetThreadNameForRange]
//   - [DvtVMUProcessObjectGraph.ThreadNameForAddress]
//   - [DvtVMUProcessObjectGraph.SetBinarySectionNameForRange]
//   - [DvtVMUProcessObjectGraph.BinarySectionNameForAddress]
//   - [DvtVMUProcessObjectGraph.BinarySectionRangeContainingAddress]
//   - [DvtVMUProcessObjectGraph._deriveObjcClassStructureRanges]
//   - [DvtVMUProcessObjectGraph.SetRegionSymbolNameForRange]
//   - [DvtVMUProcessObjectGraph.RegionSymbolNameForAddress]
//   - [DvtVMUProcessObjectGraph.RegionSymbolRangeContainingAddress]
//   - [DvtVMUProcessObjectGraph.RangeForSymbolNameInRegion]
//   - [DvtVMUProcessObjectGraph.EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock]
//   - [DvtVMUProcessObjectGraph.NodeReferencedFromDataRegionByGlobalSymbol]
//   - [DvtVMUProcessObjectGraph.SetLabelForNode]
//   - [DvtVMUProcessObjectGraph.LabelForNode]
//   - [DvtVMUProcessObjectGraph.HasLabelsForNodes]
//   - [DvtVMUProcessObjectGraph.WithContentForNodeBlock]
//   - [DvtVMUProcessObjectGraph.ShortLabelForNode]
//   - [DvtVMUProcessObjectGraph.ZoneNameForIndex]
//   - [DvtVMUProcessObjectGraph.EnumerateRegionsWithBlock]
//   - [DvtVMUProcessObjectGraph._reorderLabelsWithNodeNameMap]
//   - [DvtVMUProcessObjectGraph.CopyUserMarked]
//   - [DvtVMUProcessObjectGraph.SetUserMarked]
//   - [DvtVMUProcessObjectGraph.SampleBacktracesString]
//   - [DvtVMUProcessObjectGraph.LedgerValueForKeyKeyExists]
//   - [DvtVMUProcessObjectGraph._descriptionForRegionAddressWithOffsetShowSegment]
//   - [DvtVMUProcessObjectGraph.VmuVMRegionForAddress]
//   - [DvtVMUProcessObjectGraph.VmuVMRegionForNode]
//   - [DvtVMUProcessObjectGraph.ShortNodeDescription]
//   - [DvtVMUProcessObjectGraph.NodeDescription]
//   - [DvtVMUProcessObjectGraph.NodeDescriptionWithOffset]
//   - [DvtVMUProcessObjectGraph.NodeDescriptionWithOffsetShowLabel]
//   - [DvtVMUProcessObjectGraph.NodeDescriptionWithDestinationNodeReferenceInfo]
//   - [DvtVMUProcessObjectGraph.NodeOffsetDescriptionWithSourceNodeDestinationNode]
//   - [DvtVMUProcessObjectGraph._detailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing]
//   - [DvtVMUProcessObjectGraph.ReferenceDescriptionWithSourceNodeDestinationNodeAlignmentSpacing]
//   - [DvtVMUProcessObjectGraph.RefineTypesWithOverlay]
//   - [DvtVMUProcessObjectGraph.RefineEdgesWithOptionsMarkingInvalid]
//   - [DvtVMUProcessObjectGraph.MarkReachableNodesFromRootsInMap]
//   - [DvtVMUProcessObjectGraph.MarkReachableNodesFromRootsInMapOptions]
//   - [DvtVMUProcessObjectGraph.LeakedNodesGraph]
//   - [DvtVMUProcessObjectGraph.NodeIsAutoreleasePoolContentPage]
//   - [DvtVMUProcessObjectGraph.AutoreleasePoolOffsets]
//   - [DvtVMUProcessObjectGraph.NodeDetailIsAutoreleasePoolContentPage]
//   - [DvtVMUProcessObjectGraph.RemoveWeakEdges]
//   - [DvtVMUProcessObjectGraph.MarkRootNodes]
//   - [DvtVMUProcessObjectGraph.MarkLeafNodes]
//   - [DvtVMUProcessObjectGraph.ResymbolicatePrivateMaps]
//   - [DvtVMUProcessObjectGraph.ResymbolicateNonObjectsUsingStackBacktrace]
//   - [DvtVMUProcessObjectGraph.ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError]
//   - [DvtVMUProcessObjectGraph.ParseMacOSArchitectureFromProcessDescription]
//   - [DvtVMUProcessObjectGraph.ParseAddressesFromNodeLabelsIntoSymbolStore]
//   - [DvtVMUProcessObjectGraph._generateSymbolStoreFromExistingGraph]
//   - [DvtVMUProcessObjectGraph.InitWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets]
//   - [DvtVMUProcessObjectGraph.SnapshotDate]
//   - [DvtVMUProcessObjectGraph.SetSnapshotDate]
//   - [DvtVMUProcessObjectGraph.SnapshotMachTime]
//   - [DvtVMUProcessObjectGraph.SetSnapshotMachTime]
//   - [DvtVMUProcessObjectGraph.PhysicalFootprint]
//   - [DvtVMUProcessObjectGraph.SetPhysicalFootprint]
//   - [DvtVMUProcessObjectGraph.PhysicalFootprintPeak]
//   - [DvtVMUProcessObjectGraph.SetPhysicalFootprintPeak]
//   - [DvtVMUProcessObjectGraph.Ledger]
//   - [DvtVMUProcessObjectGraph.SetLedger]
//   - [DvtVMUProcessObjectGraph.IdleExitStatus]
//   - [DvtVMUProcessObjectGraph.SetIdleExitStatus]
//   - [DvtVMUProcessObjectGraph.SrcAddressToExtraAutoreleaseCountDict]
//   - [DvtVMUProcessObjectGraph.SetSrcAddressToExtraAutoreleaseCountDict]
//   - [DvtVMUProcessObjectGraph.IsTranslatedByRosetta]
//   - [DvtVMUProcessObjectGraph.SetIsTranslatedByRosetta]
//   - [DvtVMUProcessObjectGraph.Backtraces]
//   - [DvtVMUProcessObjectGraph.SetBacktraces]
//   - [DvtVMUProcessObjectGraph.SymbolStore]
//   - [DvtVMUProcessObjectGraph.SetSymbolStore]
//   - [DvtVMUProcessObjectGraph.DyldSharedCacheRange]
//   - [DvtVMUProcessObjectGraph.SetDyldSharedCacheRange]
//   - [DvtVMUProcessObjectGraph.ShowsPhysFootprint]
//   - [DvtVMUProcessObjectGraph.SetShowsPhysFootprint]
//   - [DvtVMUProcessObjectGraph.DidPhysFootprintDirtyAccounting]
//   - [DvtVMUProcessObjectGraph.SetDidPhysFootprintDirtyAccounting]
//   - [DvtVMUProcessObjectGraph.Scanner]
//   - [DvtVMUProcessObjectGraph.SetScanner]
//   - [DvtVMUProcessObjectGraph.DebugTimer]
//   - [DvtVMUProcessObjectGraph.SetDebugTimer]
//   - [DvtVMUProcessObjectGraph.StackLogReader]
//   - [DvtVMUProcessObjectGraph.SetStackLogReader]
//   - [DvtVMUProcessObjectGraph.ShowRawClassNames]
//   - [DvtVMUProcessObjectGraph.SetShowRawClassNames]
//   - [DvtVMUProcessObjectGraph.ObjectContentLevel]
//   - [DvtVMUProcessObjectGraph.SetObjectContentLevel]
//   - [DvtVMUProcessObjectGraph.ObjectContentLevelForNodeLabels]
//   - [DvtVMUProcessObjectGraph.SetObjectContentLevelForNodeLabels]
//   - [DvtVMUProcessObjectGraph.SerializationOptions]
//   - [DvtVMUProcessObjectGraph.SetSerializationOptions]
//   - [DvtVMUProcessObjectGraph.NodeLabels]
//   - [DvtVMUProcessObjectGraph.Pid]
//   - [DvtVMUProcessObjectGraph.Is64bit]
//   - [DvtVMUProcessObjectGraph.VmPageSize]
//   - [DvtVMUProcessObjectGraph.KernelPageSize]
//   - [DvtVMUProcessObjectGraph.RealizedClasses]
//   - [DvtVMUProcessObjectGraph.ZoneCount]
//   - [DvtVMUProcessObjectGraph.RegionCount]
//   - [DvtVMUProcessObjectGraph.ProcessName]
//   - [DvtVMUProcessObjectGraph.ProcessDescriptionString]
//   - [DvtVMUProcessObjectGraph.ExecutablePath]
//   - [DvtVMUProcessObjectGraph.BinaryImagesDescription]
//   - [DvtVMUProcessObjectGraph.Hash]
//   - [DvtVMUProcessObjectGraph.Superclass]
//   - [DvtVMUProcessObjectGraph.Description]
//   - [DvtVMUProcessObjectGraph.DebugDescription]
type DvtVMUProcessObjectGraph struct {
	DvtVMUObjectGraph
}

// DvtVMUProcessObjectGraphFromID constructs a [DvtVMUProcessObjectGraph] from an objc.ID.
func DvtVMUProcessObjectGraphFromID(id objc.ID) DvtVMUProcessObjectGraph {
	return DvtVMUProcessObjectGraph{DvtVMUObjectGraph: DvtVMUObjectGraphFromID(id)}
}

// DVT_VMUProcessObjectGraphFromID is an alias for [DvtVMUProcessObjectGraphFromID] for cross-framework compatibility.
func DVT_VMUProcessObjectGraphFromID(id objc.ID) DvtVMUProcessObjectGraph {
	return DvtVMUProcessObjectGraphFromID(id)
}

// Ensure DvtVMUProcessObjectGraph implements IDvtVMUProcessObjectGraph.
var _ IDvtVMUProcessObjectGraph = DvtVMUProcessObjectGraph{}

// An interface definition for the [DvtVMUProcessObjectGraph] class.
//
// # Methods
//
//   - [IDvtVMUProcessObjectGraph.SetThreadNameForThreadPort]
//   - [IDvtVMUProcessObjectGraph.ThreadNameForThreadPort]
//   - [IDvtVMUProcessObjectGraph.SetThreadNameForRange]
//   - [IDvtVMUProcessObjectGraph.ThreadNameForAddress]
//   - [IDvtVMUProcessObjectGraph.SetBinarySectionNameForRange]
//   - [IDvtVMUProcessObjectGraph.BinarySectionNameForAddress]
//   - [IDvtVMUProcessObjectGraph.BinarySectionRangeContainingAddress]
//   - [IDvtVMUProcessObjectGraph._deriveObjcClassStructureRanges]
//   - [IDvtVMUProcessObjectGraph.SetRegionSymbolNameForRange]
//   - [IDvtVMUProcessObjectGraph.RegionSymbolNameForAddress]
//   - [IDvtVMUProcessObjectGraph.RegionSymbolRangeContainingAddress]
//   - [IDvtVMUProcessObjectGraph.RangeForSymbolNameInRegion]
//   - [IDvtVMUProcessObjectGraph.EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock]
//   - [IDvtVMUProcessObjectGraph.NodeReferencedFromDataRegionByGlobalSymbol]
//   - [IDvtVMUProcessObjectGraph.SetLabelForNode]
//   - [IDvtVMUProcessObjectGraph.LabelForNode]
//   - [IDvtVMUProcessObjectGraph.HasLabelsForNodes]
//   - [IDvtVMUProcessObjectGraph.WithContentForNodeBlock]
//   - [IDvtVMUProcessObjectGraph.ShortLabelForNode]
//   - [IDvtVMUProcessObjectGraph.ZoneNameForIndex]
//   - [IDvtVMUProcessObjectGraph.EnumerateRegionsWithBlock]
//   - [IDvtVMUProcessObjectGraph._reorderLabelsWithNodeNameMap]
//   - [IDvtVMUProcessObjectGraph.CopyUserMarked]
//   - [IDvtVMUProcessObjectGraph.SetUserMarked]
//   - [IDvtVMUProcessObjectGraph.SampleBacktracesString]
//   - [IDvtVMUProcessObjectGraph.LedgerValueForKeyKeyExists]
//   - [IDvtVMUProcessObjectGraph._descriptionForRegionAddressWithOffsetShowSegment]
//   - [IDvtVMUProcessObjectGraph.VmuVMRegionForAddress]
//   - [IDvtVMUProcessObjectGraph.VmuVMRegionForNode]
//   - [IDvtVMUProcessObjectGraph.ShortNodeDescription]
//   - [IDvtVMUProcessObjectGraph.NodeDescription]
//   - [IDvtVMUProcessObjectGraph.NodeDescriptionWithOffset]
//   - [IDvtVMUProcessObjectGraph.NodeDescriptionWithOffsetShowLabel]
//   - [IDvtVMUProcessObjectGraph.NodeDescriptionWithDestinationNodeReferenceInfo]
//   - [IDvtVMUProcessObjectGraph.NodeOffsetDescriptionWithSourceNodeDestinationNode]
//   - [IDvtVMUProcessObjectGraph._detailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing]
//   - [IDvtVMUProcessObjectGraph.ReferenceDescriptionWithSourceNodeDestinationNodeAlignmentSpacing]
//   - [IDvtVMUProcessObjectGraph.RefineTypesWithOverlay]
//   - [IDvtVMUProcessObjectGraph.RefineEdgesWithOptionsMarkingInvalid]
//   - [IDvtVMUProcessObjectGraph.MarkReachableNodesFromRootsInMap]
//   - [IDvtVMUProcessObjectGraph.MarkReachableNodesFromRootsInMapOptions]
//   - [IDvtVMUProcessObjectGraph.LeakedNodesGraph]
//   - [IDvtVMUProcessObjectGraph.NodeIsAutoreleasePoolContentPage]
//   - [IDvtVMUProcessObjectGraph.AutoreleasePoolOffsets]
//   - [IDvtVMUProcessObjectGraph.NodeDetailIsAutoreleasePoolContentPage]
//   - [IDvtVMUProcessObjectGraph.RemoveWeakEdges]
//   - [IDvtVMUProcessObjectGraph.MarkRootNodes]
//   - [IDvtVMUProcessObjectGraph.MarkLeafNodes]
//   - [IDvtVMUProcessObjectGraph.ResymbolicatePrivateMaps]
//   - [IDvtVMUProcessObjectGraph.ResymbolicateNonObjectsUsingStackBacktrace]
//   - [IDvtVMUProcessObjectGraph.ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError]
//   - [IDvtVMUProcessObjectGraph.ParseMacOSArchitectureFromProcessDescription]
//   - [IDvtVMUProcessObjectGraph.ParseAddressesFromNodeLabelsIntoSymbolStore]
//   - [IDvtVMUProcessObjectGraph._generateSymbolStoreFromExistingGraph]
//   - [IDvtVMUProcessObjectGraph.InitWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets]
//   - [IDvtVMUProcessObjectGraph.SnapshotDate]
//   - [IDvtVMUProcessObjectGraph.SetSnapshotDate]
//   - [IDvtVMUProcessObjectGraph.SnapshotMachTime]
//   - [IDvtVMUProcessObjectGraph.SetSnapshotMachTime]
//   - [IDvtVMUProcessObjectGraph.PhysicalFootprint]
//   - [IDvtVMUProcessObjectGraph.SetPhysicalFootprint]
//   - [IDvtVMUProcessObjectGraph.PhysicalFootprintPeak]
//   - [IDvtVMUProcessObjectGraph.SetPhysicalFootprintPeak]
//   - [IDvtVMUProcessObjectGraph.Ledger]
//   - [IDvtVMUProcessObjectGraph.SetLedger]
//   - [IDvtVMUProcessObjectGraph.IdleExitStatus]
//   - [IDvtVMUProcessObjectGraph.SetIdleExitStatus]
//   - [IDvtVMUProcessObjectGraph.SrcAddressToExtraAutoreleaseCountDict]
//   - [IDvtVMUProcessObjectGraph.SetSrcAddressToExtraAutoreleaseCountDict]
//   - [IDvtVMUProcessObjectGraph.IsTranslatedByRosetta]
//   - [IDvtVMUProcessObjectGraph.SetIsTranslatedByRosetta]
//   - [IDvtVMUProcessObjectGraph.Backtraces]
//   - [IDvtVMUProcessObjectGraph.SetBacktraces]
//   - [IDvtVMUProcessObjectGraph.SymbolStore]
//   - [IDvtVMUProcessObjectGraph.SetSymbolStore]
//   - [IDvtVMUProcessObjectGraph.DyldSharedCacheRange]
//   - [IDvtVMUProcessObjectGraph.SetDyldSharedCacheRange]
//   - [IDvtVMUProcessObjectGraph.ShowsPhysFootprint]
//   - [IDvtVMUProcessObjectGraph.SetShowsPhysFootprint]
//   - [IDvtVMUProcessObjectGraph.DidPhysFootprintDirtyAccounting]
//   - [IDvtVMUProcessObjectGraph.SetDidPhysFootprintDirtyAccounting]
//   - [IDvtVMUProcessObjectGraph.Scanner]
//   - [IDvtVMUProcessObjectGraph.SetScanner]
//   - [IDvtVMUProcessObjectGraph.DebugTimer]
//   - [IDvtVMUProcessObjectGraph.SetDebugTimer]
//   - [IDvtVMUProcessObjectGraph.StackLogReader]
//   - [IDvtVMUProcessObjectGraph.SetStackLogReader]
//   - [IDvtVMUProcessObjectGraph.ShowRawClassNames]
//   - [IDvtVMUProcessObjectGraph.SetShowRawClassNames]
//   - [IDvtVMUProcessObjectGraph.ObjectContentLevel]
//   - [IDvtVMUProcessObjectGraph.SetObjectContentLevel]
//   - [IDvtVMUProcessObjectGraph.ObjectContentLevelForNodeLabels]
//   - [IDvtVMUProcessObjectGraph.SetObjectContentLevelForNodeLabels]
//   - [IDvtVMUProcessObjectGraph.SerializationOptions]
//   - [IDvtVMUProcessObjectGraph.SetSerializationOptions]
//   - [IDvtVMUProcessObjectGraph.NodeLabels]
//   - [IDvtVMUProcessObjectGraph.Pid]
//   - [IDvtVMUProcessObjectGraph.Is64bit]
//   - [IDvtVMUProcessObjectGraph.VmPageSize]
//   - [IDvtVMUProcessObjectGraph.KernelPageSize]
//   - [IDvtVMUProcessObjectGraph.RealizedClasses]
//   - [IDvtVMUProcessObjectGraph.ZoneCount]
//   - [IDvtVMUProcessObjectGraph.RegionCount]
//   - [IDvtVMUProcessObjectGraph.ProcessName]
//   - [IDvtVMUProcessObjectGraph.ProcessDescriptionString]
//   - [IDvtVMUProcessObjectGraph.ExecutablePath]
//   - [IDvtVMUProcessObjectGraph.BinaryImagesDescription]
//   - [IDvtVMUProcessObjectGraph.Hash]
//   - [IDvtVMUProcessObjectGraph.Superclass]
//   - [IDvtVMUProcessObjectGraph.Description]
//   - [IDvtVMUProcessObjectGraph.DebugDescription]
type IDvtVMUProcessObjectGraph interface {
	IDvtVMUObjectGraph

	// Topic: Methods

	SetThreadNameForThreadPort(name objectivec.IObject, port uint32)
	ThreadNameForThreadPort(port uint32) objectivec.IObject
	SetThreadNameForRange(name objectivec.IObject, range_ unsafe.Pointer)
	ThreadNameForAddress(address uint64) objectivec.IObject
	SetBinarySectionNameForRange(name objectivec.IObject, range_ unsafe.Pointer)
	BinarySectionNameForAddress(address uint64) objectivec.IObject
	BinarySectionRangeContainingAddress(address uint64) unsafe.Pointer
	_deriveObjcClassStructureRanges()
	SetRegionSymbolNameForRange(name objectivec.IObject, range_ unsafe.Pointer)
	RegionSymbolNameForAddress(address uint64) objectivec.IObject
	RegionSymbolRangeContainingAddress(address uint64) unsafe.Pointer
	RangeForSymbolNameInRegion(name objectivec.IObject, region objectivec.IObject) unsafe.Pointer
	EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock(region objectivec.IObject, symbol objectivec.IObject, block unsafe.Pointer) uint32
	NodeReferencedFromDataRegionByGlobalSymbol(region objectivec.IObject, symbol objectivec.IObject) uint32
	SetLabelForNode(label objectivec.IObject, node uint32)
	LabelForNode(node uint32) objectivec.IObject
	HasLabelsForNodes() bool
	WithContentForNodeBlock(node uint32, block unsafe.Pointer)
	ShortLabelForNode(node uint32) objectivec.IObject
	ZoneNameForIndex(index uint32) objectivec.IObject
	EnumerateRegionsWithBlock(block unsafe.Pointer) uint32
	_reorderLabelsWithNodeNameMap(map_ *uint32)
	CopyUserMarked() unsafe.Pointer
	SetUserMarked(marked unsafe.Pointer)
	SampleBacktracesString() objectivec.IObject
	LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64
	_descriptionForRegionAddressWithOffsetShowSegment(address uint64, offset uint64, segment bool) objectivec.IObject
	VmuVMRegionForAddress(address uint64) objectivec.IObject
	VmuVMRegionForNode(node uint32) objectivec.IObject
	ShortNodeDescription(description uint32) objectivec.IObject
	NodeDescription(description uint32) objectivec.IObject
	NodeDescriptionWithOffset(description uint32, offset uint64) objectivec.IObject
	NodeDescriptionWithOffsetShowLabel(description uint32, offset uint64, label bool) objectivec.IObject
	NodeDescriptionWithDestinationNodeReferenceInfo(description uint32, node uint32, info unsafe.Pointer) objectivec.IObject
	NodeOffsetDescriptionWithSourceNodeDestinationNode(description unsafe.Pointer, node uint32, node2 uint32) objectivec.IObject
	_detailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing(description unsafe.Pointer, node uint32, node2 uint32, spacing uint32) objectivec.IObject
	ReferenceDescriptionWithSourceNodeDestinationNodeAlignmentSpacing(description unsafe.Pointer, node uint32, node2 uint32, spacing uint32) objectivec.IObject
	RefineTypesWithOverlay(overlay objectivec.IObject)
	RefineEdgesWithOptionsMarkingInvalid(edges uint32, options uint32, invalid unsafe.Pointer)
	MarkReachableNodesFromRootsInMap(roots unsafe.Pointer, map_ unsafe.Pointer)
	MarkReachableNodesFromRootsInMapOptions(roots unsafe.Pointer, map_ unsafe.Pointer, options uint32)
	LeakedNodesGraph() objectivec.IObject
	NodeIsAutoreleasePoolContentPage(page uint32) bool
	AutoreleasePoolOffsets() unsafe.Pointer
	NodeDetailIsAutoreleasePoolContentPage(page unsafe.Pointer) bool
	RemoveWeakEdges()
	MarkRootNodes(nodes unsafe.Pointer)
	MarkLeafNodes(nodes unsafe.Pointer)
	ResymbolicatePrivateMaps()
	ResymbolicateNonObjectsUsingStackBacktrace()
	ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError(path objectivec.IObject, names objectivec.IObject, all bool, progress objectivec.IObject, info bool) (bool, error)
	ParseMacOSArchitectureFromProcessDescription() unsafe.Pointer
	ParseAddressesFromNodeLabelsIntoSymbolStore()
	_generateSymbolStoreFromExistingGraph()
	InitWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets(pid int, nodes *uintptr, count uint32, names objectivec.IObject, map_ objectivec.IObject, regions objectivec.IObject, offsets objectivec.IObject, marked unsafe.Pointer, offsets2 *uintptr) DvtVMUProcessObjectGraph
	SnapshotDate() foundation.NSDate
	SetSnapshotDate(value foundation.NSDate)
	SnapshotMachTime() uint64
	SetSnapshotMachTime(value uint64)
	PhysicalFootprint() uint64
	SetPhysicalFootprint(value uint64)
	PhysicalFootprintPeak() uint64
	SetPhysicalFootprintPeak(value uint64)
	Ledger() foundation.INSDictionary
	SetLedger(value foundation.INSDictionary)
	IdleExitStatus() uint32
	SetIdleExitStatus(value uint32)
	SrcAddressToExtraAutoreleaseCountDict() foundation.INSDictionary
	SetSrcAddressToExtraAutoreleaseCountDict(value foundation.INSDictionary)
	IsTranslatedByRosetta() bool
	SetIsTranslatedByRosetta(value bool)
	Backtraces() foundation.INSArray
	SetBacktraces(value foundation.INSArray)
	SymbolStore() IDvtVMUSymbolStore
	SetSymbolStore(value IDvtVMUSymbolStore)
	DyldSharedCacheRange() unsafe.Pointer
	SetDyldSharedCacheRange(value unsafe.Pointer)
	ShowsPhysFootprint() bool
	SetShowsPhysFootprint(value bool)
	DidPhysFootprintDirtyAccounting() bool
	SetDidPhysFootprintDirtyAccounting(value bool)
	Scanner() IDvtVMUTaskMemoryScanner
	SetScanner(value IDvtVMUTaskMemoryScanner)
	DebugTimer() IDvtVMUDebugTimer
	SetDebugTimer(value IDvtVMUDebugTimer)
	StackLogReader() unsafe.Pointer
	SetStackLogReader(value unsafe.Pointer)
	ShowRawClassNames() bool
	SetShowRawClassNames(value bool)
	ObjectContentLevel() uint32
	SetObjectContentLevel(value uint32)
	ObjectContentLevelForNodeLabels() uint32
	SetObjectContentLevelForNodeLabels(value uint32)
	SerializationOptions() uint64
	SetSerializationOptions(value uint64)
	NodeLabels() IDvtVMUNodeToStringMap
	Pid() int
	Is64bit() bool
	VmPageSize() uint32
	KernelPageSize() uint32
	RealizedClasses() IDvtVMUClassInfoMap
	ZoneCount() uint32
	RegionCount() uint32
	ProcessName() string
	ProcessDescriptionString() string
	ExecutablePath() string
	BinaryImagesDescription() string
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (d DvtVMUProcessObjectGraph) Init() DvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[DvtVMUProcessObjectGraph](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUProcessObjectGraph) Autorelease() DvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[DvtVMUProcessObjectGraph](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUProcessObjectGraph creates a new DvtVMUProcessObjectGraph instance.
func NewDvtVMUProcessObjectGraph() DvtVMUProcessObjectGraph {
	class := getDvtVMUProcessObjectGraphClass()
	rv := objc.SendIfResponds[DvtVMUProcessObjectGraph](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUProcessObjectGraphWithArchivedVersionOptionsDiskLogsError(archived objectivec.IObject, version int64, options uint64, logs objectivec.IObject) (DvtVMUProcessObjectGraph, error) {
	var errorPtr objc.ID
	instance := getDvtVMUProcessObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:"), archived, version, options, logs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DvtVMUProcessObjectGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUProcessObjectGraph{}, objc.ErrInitFailed
	}
	return DvtVMUProcessObjectGraphFromID(rv), nil
}

func NewDVT_VMUProcessObjectGraphWithNodeCountNodeProvider(count uint32, provider unsafe.Pointer) DvtVMUProcessObjectGraph {
	instance := getDvtVMUProcessObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodeCount:nodeProvider:"), count, provider)
	return DvtVMUProcessObjectGraphFromID(rv)
}

func NewDVT_VMUProcessObjectGraphWithNodes(nodes uint32) DvtVMUProcessObjectGraph {
	instance := getDvtVMUProcessObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodes:"), nodes)
	return DvtVMUProcessObjectGraphFromID(rv)
}

func NewDVT_VMUProcessObjectGraphWithNodesNoCopyNodeCount(copy_ *uintptr, count uint32) DvtVMUProcessObjectGraph {
	instance := getDvtVMUProcessObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodesNoCopy:nodeCount:"), copy_, count)
	return DvtVMUProcessObjectGraphFromID(rv)
}

func NewDVT_VMUProcessObjectGraphWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets(pid int, nodes *uintptr, count uint32, names objectivec.IObject, map_ objectivec.IObject, regions objectivec.IObject, offsets objectivec.IObject, marked unsafe.Pointer, offsets2 *uintptr) DvtVMUProcessObjectGraph {
	instance := getDvtVMUProcessObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPid:nodes:nodeCount:zoneNames:classInfoMap:regions:pthreadOffsets:userMarked:autoreleasePoolOffsets:"), pid, nodes, count, names, map_, regions, offsets, marked, offsets2)
	return DvtVMUProcessObjectGraphFromID(rv)
}

func NewDVT_VMUProcessObjectGraphWithPlistRepresentation(representation objectivec.IObject) DvtVMUProcessObjectGraph {
	instance := getDvtVMUProcessObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:"), representation)
	return DvtVMUProcessObjectGraphFromID(rv)
}

func NewDVT_VMUProcessObjectGraphWithPlistRepresentationError(representation objectivec.IObject) (DvtVMUProcessObjectGraph, error) {
	var errorPtr objc.ID
	instance := getDvtVMUProcessObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:error:"), representation, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DvtVMUProcessObjectGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUProcessObjectGraph{}, objc.ErrInitFailed
	}
	return DvtVMUProcessObjectGraphFromID(rv), nil
}

func (d DvtVMUProcessObjectGraph) SetThreadNameForThreadPort(name objectivec.IObject, port uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setThreadName:forThreadPort:"), name, port)
}
func (d DvtVMUProcessObjectGraph) ThreadNameForThreadPort(port uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("threadNameForThreadPort:"), port)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) SetThreadNameForRange(name objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setThreadName:forRange:"), name, range_)
}
func (d DvtVMUProcessObjectGraph) ThreadNameForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("threadNameForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) SetBinarySectionNameForRange(name objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setBinarySectionName:forRange:"), name, range_)
}
func (d DvtVMUProcessObjectGraph) BinarySectionNameForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binarySectionNameForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) BinarySectionRangeContainingAddress(address uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("binarySectionRangeContainingAddress:"), address)
	return rv
}
func (d DvtVMUProcessObjectGraph) _deriveObjcClassStructureRanges() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_deriveObjcClassStructureRanges"))
}

// DeriveObjcClassStructureRanges is an exported wrapper for the private method _deriveObjcClassStructureRanges.
func (d DvtVMUProcessObjectGraph) DeriveObjcClassStructureRanges() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_deriveObjcClassStructureRanges")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_deriveObjcClassStructureRanges"}
		return err
	}
	d._deriveObjcClassStructureRanges()
	return nil
}

// CanDeriveObjcClassStructureRanges reports whether the receiver responds to the private selector _deriveObjcClassStructureRanges.
func (d DvtVMUProcessObjectGraph) CanDeriveObjcClassStructureRanges() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_deriveObjcClassStructureRanges"))
}
func (d DvtVMUProcessObjectGraph) SetRegionSymbolNameForRange(name objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setRegionSymbolName:forRange:"), name, range_)
}
func (d DvtVMUProcessObjectGraph) RegionSymbolNameForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("regionSymbolNameForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) RegionSymbolRangeContainingAddress(address uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("regionSymbolRangeContainingAddress:"), address)
	return rv
}
func (d DvtVMUProcessObjectGraph) RangeForSymbolNameInRegion(name objectivec.IObject, region objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("rangeForSymbolName:inRegion:"), name, region)
	return rv
}
func (d DvtVMUProcessObjectGraph) EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock(region objectivec.IObject, symbol objectivec.IObject, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateReferencesFromDataRegion:atGlobalSymbol:withBlock:"), region, symbol, block)
	return rv
}
func (d DvtVMUProcessObjectGraph) NodeReferencedFromDataRegionByGlobalSymbol(region objectivec.IObject, symbol objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeReferencedFromDataRegion:byGlobalSymbol:"), region, symbol)
	return rv
}
func (d DvtVMUProcessObjectGraph) SetLabelForNode(label objectivec.IObject, node uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setLabel:forNode:"), label, node)
}
func (d DvtVMUProcessObjectGraph) LabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) HasLabelsForNodes() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasLabelsForNodes"))
	return rv
}
func (d DvtVMUProcessObjectGraph) WithContentForNodeBlock(node uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("withContentForNode:block:"), node, block)
}
func (d DvtVMUProcessObjectGraph) ShortLabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("shortLabelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) ZoneNameForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("zoneNameForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) EnumerateRegionsWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateRegionsWithBlock:"), block)
	return rv
}
func (d DvtVMUProcessObjectGraph) _reorderLabelsWithNodeNameMap(map_ *uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_reorderLabelsWithNodeNameMap:"), unsafe.Pointer(map_))
}

// ReorderLabelsWithNodeNameMap is an exported wrapper for the private method _reorderLabelsWithNodeNameMap.
func (d DvtVMUProcessObjectGraph) ReorderLabelsWithNodeNameMap(map_ *uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_reorderLabelsWithNodeNameMap:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_reorderLabelsWithNodeNameMap:"}
		return err
	}
	d._reorderLabelsWithNodeNameMap(map_)
	return nil
}

// CanReorderLabelsWithNodeNameMap reports whether the receiver responds to the private selector _reorderLabelsWithNodeNameMap:.
func (d DvtVMUProcessObjectGraph) CanReorderLabelsWithNodeNameMap() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_reorderLabelsWithNodeNameMap:"))
}
func (d DvtVMUProcessObjectGraph) CopyUserMarked() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("copyUserMarked"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetUserMarked(marked unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setUserMarked:"), marked)
}
func (d DvtVMUProcessObjectGraph) SampleBacktracesString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sampleBacktracesString"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("ledgerValueForKey:keyExists:"), key, exists)
	return rv
}
func (d DvtVMUProcessObjectGraph) _descriptionForRegionAddressWithOffsetShowSegment(address uint64, offset uint64, segment bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_descriptionForRegionAddress:withOffset:showSegment:"), address, offset, segment)
	return objectivec.Object{ID: rv}
}

// DescriptionForRegionAddressWithOffsetShowSegment is an exported wrapper for the private method _descriptionForRegionAddressWithOffsetShowSegment.
func (d DvtVMUProcessObjectGraph) DescriptionForRegionAddressWithOffsetShowSegment(address uint64, offset uint64, segment bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_descriptionForRegionAddress:withOffset:showSegment:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_descriptionForRegionAddress:withOffset:showSegment:"}
		return nil, err
	}
	return d._descriptionForRegionAddressWithOffsetShowSegment(address, offset, segment), nil
}

// CanDescriptionForRegionAddressWithOffsetShowSegment reports whether the receiver responds to the private selector _descriptionForRegionAddress:withOffset:showSegment:.
func (d DvtVMUProcessObjectGraph) CanDescriptionForRegionAddressWithOffsetShowSegment() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_descriptionForRegionAddress:withOffset:showSegment:"))
}
func (d DvtVMUProcessObjectGraph) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) VmuVMRegionForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuVMRegionForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) ShortNodeDescription(description uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("shortNodeDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) NodeDescription(description uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nodeDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) NodeDescriptionWithOffset(description uint32, offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nodeDescription:withOffset:"), description, offset)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) NodeDescriptionWithOffsetShowLabel(description uint32, offset uint64, label bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nodeDescription:withOffset:showLabel:"), description, offset, label)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) NodeDescriptionWithDestinationNodeReferenceInfo(description uint32, node uint32, info unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nodeDescription:withDestinationNode:referenceInfo:"), description, node, info)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) NodeOffsetDescriptionWithSourceNodeDestinationNode(description unsafe.Pointer, node uint32, node2 uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nodeOffsetDescription:withSourceNode:destinationNode:"), description, node, node2)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) _detailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing(description unsafe.Pointer, node uint32, node2 uint32, spacing uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_detailedNodeOffsetDescription:withSourceNode:destinationNode:alignmentSpacing:"), description, node, node2, spacing)
	return objectivec.Object{ID: rv}
}

// DetailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing is an exported wrapper for the private method _detailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing.
func (d DvtVMUProcessObjectGraph) DetailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing(description unsafe.Pointer, node uint32, node2 uint32, spacing uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_detailedNodeOffsetDescription:withSourceNode:destinationNode:alignmentSpacing:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_detailedNodeOffsetDescription:withSourceNode:destinationNode:alignmentSpacing:"}
		return nil, err
	}
	return d._detailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing(description, node, node2, spacing), nil
}

// CanDetailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing reports whether the receiver responds to the private selector _detailedNodeOffsetDescription:withSourceNode:destinationNode:alignmentSpacing:.
func (d DvtVMUProcessObjectGraph) CanDetailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_detailedNodeOffsetDescription:withSourceNode:destinationNode:alignmentSpacing:"))
}
func (d DvtVMUProcessObjectGraph) ReferenceDescriptionWithSourceNodeDestinationNodeAlignmentSpacing(description unsafe.Pointer, node uint32, node2 uint32, spacing uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("referenceDescription:withSourceNode:destinationNode:alignmentSpacing:"), description, node, node2, spacing)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) RefineTypesWithOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("refineTypesWithOverlay:"), overlay)
}
func (d DvtVMUProcessObjectGraph) RefineEdgesWithOptionsMarkingInvalid(edges uint32, options uint32, invalid unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("refineEdges:withOptions:markingInvalid:"), edges, options, invalid)
}
func (d DvtVMUProcessObjectGraph) MarkReachableNodesFromRootsInMap(roots unsafe.Pointer, map_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("markReachableNodesFromRoots:inMap:"), roots, map_)
}
func (d DvtVMUProcessObjectGraph) MarkReachableNodesFromRootsInMapOptions(roots unsafe.Pointer, map_ unsafe.Pointer, options uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("markReachableNodesFromRoots:inMap:options:"), roots, map_, options)
}
func (d DvtVMUProcessObjectGraph) LeakedNodesGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("leakedNodesGraph"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) NodeIsAutoreleasePoolContentPage(page uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("nodeIsAutoreleasePoolContentPage:"), page)
	return rv
}
func (d DvtVMUProcessObjectGraph) AutoreleasePoolOffsets() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("autoreleasePoolOffsets"))
	return rv
}
func (d DvtVMUProcessObjectGraph) NodeDetailIsAutoreleasePoolContentPage(page unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("nodeDetailIsAutoreleasePoolContentPage:"), page)
	return rv
}
func (d DvtVMUProcessObjectGraph) RemoveWeakEdges() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("removeWeakEdges"))
}
func (d DvtVMUProcessObjectGraph) MarkRootNodes(nodes unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("markRootNodes:"), nodes)
}
func (d DvtVMUProcessObjectGraph) MarkLeafNodes(nodes unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("markLeafNodes:"), nodes)
}
func (d DvtVMUProcessObjectGraph) ResymbolicatePrivateMaps() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("resymbolicatePrivateMaps"))
}
func (d DvtVMUProcessObjectGraph) ResymbolicateNonObjectsUsingStackBacktrace() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("resymbolicateNonObjectsUsingStackBacktrace"))
}
func (d DvtVMUProcessObjectGraph) ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError(path objectivec.IObject, names objectivec.IObject, all bool, progress objectivec.IObject, info bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](d.ID, objc.Sel("resymbolicateWithDsymPath:libraryNames:all:progress:showDebugInfo:error:"), path, names, all, progress, info, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("resymbolicateWithDsymPath:libraryNames:all:progress:showDebugInfo:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUProcessObjectGraph) ParseMacOSArchitectureFromProcessDescription() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("parseMacOSArchitectureFromProcessDescription"))
	return rv
}
func (d DvtVMUProcessObjectGraph) ParseAddressesFromNodeLabelsIntoSymbolStore() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parseAddressesFromNodeLabelsIntoSymbolStore"))
}
func (d DvtVMUProcessObjectGraph) _generateSymbolStoreFromExistingGraph() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_generateSymbolStoreFromExistingGraph"))
}

// GenerateSymbolStoreFromExistingGraph is an exported wrapper for the private method _generateSymbolStoreFromExistingGraph.
func (d DvtVMUProcessObjectGraph) GenerateSymbolStoreFromExistingGraph() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_generateSymbolStoreFromExistingGraph")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_generateSymbolStoreFromExistingGraph"}
		return err
	}
	d._generateSymbolStoreFromExistingGraph()
	return nil
}

// CanGenerateSymbolStoreFromExistingGraph reports whether the receiver responds to the private selector _generateSymbolStoreFromExistingGraph.
func (d DvtVMUProcessObjectGraph) CanGenerateSymbolStoreFromExistingGraph() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_generateSymbolStoreFromExistingGraph"))
}
func (d DvtVMUProcessObjectGraph) InitWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets(pid int, nodes *uintptr, count uint32, names objectivec.IObject, map_ objectivec.IObject, regions objectivec.IObject, offsets objectivec.IObject, marked unsafe.Pointer, offsets2 *uintptr) DvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[DvtVMUProcessObjectGraph](d.ID, objc.Sel("initWithPid:nodes:nodeCount:zoneNames:classInfoMap:regions:pthreadOffsets:userMarked:autoreleasePoolOffsets:"), pid, nodes, count, names, map_, regions, offsets, marked, offsets2)
	return rv
}

func (_DvtVMUProcessObjectGraphClass DvtVMUProcessObjectGraphClass) CreateWithTaskError(task uint32) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](objc.ID(_DvtVMUProcessObjectGraphClass.class), objc.Sel("createWithTask:error:"), task, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

func (d DvtVMUProcessObjectGraph) SnapshotDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("snapshotDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (d DvtVMUProcessObjectGraph) SetSnapshotDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSnapshotDate:"), value)
}
func (d DvtVMUProcessObjectGraph) SnapshotMachTime() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("snapshotMachTime"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetSnapshotMachTime(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSnapshotMachTime:"), value)
}
func (d DvtVMUProcessObjectGraph) PhysicalFootprint() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("physicalFootprint"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetPhysicalFootprint(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPhysicalFootprint:"), value)
}
func (d DvtVMUProcessObjectGraph) PhysicalFootprintPeak() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("physicalFootprintPeak"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetPhysicalFootprintPeak(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPhysicalFootprintPeak:"), value)
}
func (d DvtVMUProcessObjectGraph) Ledger() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ledger"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DvtVMUProcessObjectGraph) SetLedger(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLedger:"), value)
}
func (d DvtVMUProcessObjectGraph) IdleExitStatus() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("idleExitStatus"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetIdleExitStatus(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIdleExitStatus:"), value)
}
func (d DvtVMUProcessObjectGraph) SrcAddressToExtraAutoreleaseCountDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("srcAddressToExtraAutoreleaseCountDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DvtVMUProcessObjectGraph) SetSrcAddressToExtraAutoreleaseCountDict(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSrcAddressToExtraAutoreleaseCountDict:"), value)
}
func (d DvtVMUProcessObjectGraph) IsTranslatedByRosetta() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isTranslatedByRosetta"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetIsTranslatedByRosetta(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsTranslatedByRosetta:"), value)
}
func (d DvtVMUProcessObjectGraph) Backtraces() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("backtraces"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DvtVMUProcessObjectGraph) SetBacktraces(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBacktraces:"), value)
}
func (d DvtVMUProcessObjectGraph) SymbolStore() IDvtVMUSymbolStore {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("symbolStore"))
	return DvtVMUSymbolStoreFromID(objc.ID(rv))
}
func (d DvtVMUProcessObjectGraph) SetSymbolStore(value IDvtVMUSymbolStore) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSymbolStore:"), value)
}
func (d DvtVMUProcessObjectGraph) DyldSharedCacheRange() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("dyldSharedCacheRange"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetDyldSharedCacheRange(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDyldSharedCacheRange:"), value)
}
func (d DvtVMUProcessObjectGraph) ShowsPhysFootprint() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showsPhysFootprint"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetShowsPhysFootprint(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowsPhysFootprint:"), value)
}
func (d DvtVMUProcessObjectGraph) DidPhysFootprintDirtyAccounting() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("didPhysFootprintDirtyAccounting"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetDidPhysFootprintDirtyAccounting(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDidPhysFootprintDirtyAccounting:"), value)
}
func (d DvtVMUProcessObjectGraph) Scanner() IDvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("scanner"))
	return DvtVMUTaskMemoryScannerFromID(objc.ID(rv))
}
func (d DvtVMUProcessObjectGraph) SetScanner(value IDvtVMUTaskMemoryScanner) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setScanner:"), value)
}
func (d DvtVMUProcessObjectGraph) DebugTimer() IDvtVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugTimer"))
	return DvtVMUDebugTimerFromID(objc.ID(rv))
}
func (d DvtVMUProcessObjectGraph) SetDebugTimer(value IDvtVMUDebugTimer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDebugTimer:"), value)
}
func (d DvtVMUProcessObjectGraph) StackLogReader() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("stackLogReader"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetStackLogReader(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setStackLogReader:"), value)
}
func (d DvtVMUProcessObjectGraph) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (d DvtVMUProcessObjectGraph) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (d DvtVMUProcessObjectGraph) ObjectContentLevelForNodeLabels() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("objectContentLevelForNodeLabels"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetObjectContentLevelForNodeLabels(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setObjectContentLevelForNodeLabels:"), value)
}
func (d DvtVMUProcessObjectGraph) SerializationOptions() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("serializationOptions"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetSerializationOptions(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSerializationOptions:"), value)
}
func (d DvtVMUProcessObjectGraph) NodeLabels() IDvtVMUNodeToStringMap {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nodeLabels"))
	return DvtVMUNodeToStringMapFromID(objc.ID(rv))
}
func (d DvtVMUProcessObjectGraph) Pid() int {
	rv := objc.SendIfResponds[int](d.ID, objc.Sel("pid"))
	return rv
}
func (d DvtVMUProcessObjectGraph) Is64bit() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("is64bit"))
	return rv
}
func (d DvtVMUProcessObjectGraph) VmPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("vmPageSize"))
	return rv
}
func (d DvtVMUProcessObjectGraph) KernelPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("kernelPageSize"))
	return rv
}
func (d DvtVMUProcessObjectGraph) RealizedClasses() IDvtVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("realizedClasses"))
	return DvtVMUClassInfoMapFromID(objc.ID(rv))
}
func (d DvtVMUProcessObjectGraph) ZoneCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("zoneCount"))
	return rv
}
func (d DvtVMUProcessObjectGraph) RegionCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("regionCount"))
	return rv
}
func (d DvtVMUProcessObjectGraph) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUProcessObjectGraph) ProcessDescriptionString() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processDescriptionString"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUProcessObjectGraph) ExecutablePath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("executablePath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUProcessObjectGraph) BinaryImagesDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryImagesDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUProcessObjectGraph) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DvtVMUProcessObjectGraph) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](d.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (d DvtVMUProcessObjectGraph) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUProcessObjectGraph) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
