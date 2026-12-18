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
//   - [DvtVMUProcessObjectGraph._deriveObjcClassStructureRanges]
//   - [DvtVMUProcessObjectGraph._descriptionForRegionAddressWithOffsetShowSegment]
//   - [DvtVMUProcessObjectGraph._generateSymbolStoreFromExistingGraph]
//   - [DvtVMUProcessObjectGraph._reorderLabelsWithNodeNameMap]
//   - [DvtVMUProcessObjectGraph.Backtraces]
//   - [DvtVMUProcessObjectGraph.SetBacktraces]
//   - [DvtVMUProcessObjectGraph.BinaryImagesDescription]
//   - [DvtVMUProcessObjectGraph.BinarySectionNameForAddress]
//   - [DvtVMUProcessObjectGraph.BinarySectionRangeContainingAddress]
//   - [DvtVMUProcessObjectGraph.CopyUserMarked]
//   - [DvtVMUProcessObjectGraph.DebugTimer]
//   - [DvtVMUProcessObjectGraph.SetDebugTimer]
//   - [DvtVMUProcessObjectGraph.DidPhysFootprintDirtyAccounting]
//   - [DvtVMUProcessObjectGraph.SetDidPhysFootprintDirtyAccounting]
//   - [DvtVMUProcessObjectGraph.DyldSharedCacheRange]
//   - [DvtVMUProcessObjectGraph.SetDyldSharedCacheRange]
//   - [DvtVMUProcessObjectGraph.EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock]
//   - [DvtVMUProcessObjectGraph.EnumerateRegionsWithBlock]
//   - [DvtVMUProcessObjectGraph.ExecutablePath]
//   - [DvtVMUProcessObjectGraph.HasLabelsForNodes]
//   - [DvtVMUProcessObjectGraph.HasRootsPresent]
//   - [DvtVMUProcessObjectGraph.SetHasRootsPresent]
//   - [DvtVMUProcessObjectGraph.IdleExitStatus]
//   - [DvtVMUProcessObjectGraph.SetIdleExitStatus]
//   - [DvtVMUProcessObjectGraph.Is64bit]
//   - [DvtVMUProcessObjectGraph.IsTranslatedByRosetta]
//   - [DvtVMUProcessObjectGraph.SetIsTranslatedByRosetta]
//   - [DvtVMUProcessObjectGraph.KernelPageSize]
//   - [DvtVMUProcessObjectGraph.LabelForNode]
//   - [DvtVMUProcessObjectGraph.LeakedNodesGraph]
//   - [DvtVMUProcessObjectGraph.Ledger]
//   - [DvtVMUProcessObjectGraph.SetLedger]
//   - [DvtVMUProcessObjectGraph.LedgerValueForKeyKeyExists]
//   - [DvtVMUProcessObjectGraph.MarkLeafNodes]
//   - [DvtVMUProcessObjectGraph.MarkReachableNodesFromRootsInMap]
//   - [DvtVMUProcessObjectGraph.MarkReachableNodesFromRootsInMapOptions]
//   - [DvtVMUProcessObjectGraph.MarkRootNodes]
//   - [DvtVMUProcessObjectGraph.NodeDescription]
//   - [DvtVMUProcessObjectGraph.NodeDescriptionWithOffset]
//   - [DvtVMUProcessObjectGraph.NodeDescriptionWithOffsetShowLabel]
//   - [DvtVMUProcessObjectGraph.NodeIsAutoreleasePoolContentPage]
//   - [DvtVMUProcessObjectGraph.NodeLabels]
//   - [DvtVMUProcessObjectGraph.NodeReferencedFromDataRegionByGlobalSymbol]
//   - [DvtVMUProcessObjectGraph.ObjectContentLevel]
//   - [DvtVMUProcessObjectGraph.SetObjectContentLevel]
//   - [DvtVMUProcessObjectGraph.ObjectContentLevelForNodeLabels]
//   - [DvtVMUProcessObjectGraph.SetObjectContentLevelForNodeLabels]
//   - [DvtVMUProcessObjectGraph.ParseAddressesFromNodeLabelsIntoSymbolStore]
//   - [DvtVMUProcessObjectGraph.ParseMacOSArchitectureFromProcessDescription]
//   - [DvtVMUProcessObjectGraph.PhysicalFootprint]
//   - [DvtVMUProcessObjectGraph.SetPhysicalFootprint]
//   - [DvtVMUProcessObjectGraph.PhysicalFootprintPeak]
//   - [DvtVMUProcessObjectGraph.SetPhysicalFootprintPeak]
//   - [DvtVMUProcessObjectGraph.Pid]
//   - [DvtVMUProcessObjectGraph.ProcessDescriptionString]
//   - [DvtVMUProcessObjectGraph.ProcessName]
//   - [DvtVMUProcessObjectGraph.RangeForSymbolNameInRegion]
//   - [DvtVMUProcessObjectGraph.RealizedClasses]
//   - [DvtVMUProcessObjectGraph.RefineEdgesWithOptionsMarkingInvalid]
//   - [DvtVMUProcessObjectGraph.RefineTypesWithOverlay]
//   - [DvtVMUProcessObjectGraph.RegionCount]
//   - [DvtVMUProcessObjectGraph.RegionSymbolNameForAddress]
//   - [DvtVMUProcessObjectGraph.RegionSymbolRangeContainingAddress]
//   - [DvtVMUProcessObjectGraph.RemoveWeakEdges]
//   - [DvtVMUProcessObjectGraph.ResymbolicateNonObjectsUsingStackBacktrace]
//   - [DvtVMUProcessObjectGraph.ResymbolicatePrivateMaps]
//   - [DvtVMUProcessObjectGraph.ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError]
//   - [DvtVMUProcessObjectGraph.SampleBacktracesString]
//   - [DvtVMUProcessObjectGraph.Scanner]
//   - [DvtVMUProcessObjectGraph.SetScanner]
//   - [DvtVMUProcessObjectGraph.SerializationOptions]
//   - [DvtVMUProcessObjectGraph.SetSerializationOptions]
//   - [DvtVMUProcessObjectGraph.SetBinaryImagesDescription]
//   - [DvtVMUProcessObjectGraph.SetBinarySectionNameForRange]
//   - [DvtVMUProcessObjectGraph.SetLabelForNode]
//   - [DvtVMUProcessObjectGraph.SetProcessDescriptionString]
//   - [DvtVMUProcessObjectGraph.SetProcessName]
//   - [DvtVMUProcessObjectGraph.SetRegionSymbolNameForRange]
//   - [DvtVMUProcessObjectGraph.SetThreadNameForRange]
//   - [DvtVMUProcessObjectGraph.SetThreadNameForThreadPort]
//   - [DvtVMUProcessObjectGraph.SetUserMarked]
//   - [DvtVMUProcessObjectGraph.ShortLabelForNode]
//   - [DvtVMUProcessObjectGraph.ShortNodeDescription]
//   - [DvtVMUProcessObjectGraph.ShowRawClassNames]
//   - [DvtVMUProcessObjectGraph.SetShowRawClassNames]
//   - [DvtVMUProcessObjectGraph.ShowsPhysFootprint]
//   - [DvtVMUProcessObjectGraph.SetShowsPhysFootprint]
//   - [DvtVMUProcessObjectGraph.SnapshotDate]
//   - [DvtVMUProcessObjectGraph.SetSnapshotDate]
//   - [DvtVMUProcessObjectGraph.SnapshotMachTime]
//   - [DvtVMUProcessObjectGraph.SetSnapshotMachTime]
//   - [DvtVMUProcessObjectGraph.SrcAddressToExtraAutoreleaseCountDict]
//   - [DvtVMUProcessObjectGraph.SetSrcAddressToExtraAutoreleaseCountDict]
//   - [DvtVMUProcessObjectGraph.StackLogReader]
//   - [DvtVMUProcessObjectGraph.SetStackLogReader]
//   - [DvtVMUProcessObjectGraph.SymbolStore]
//   - [DvtVMUProcessObjectGraph.SetSymbolStore]
//   - [DvtVMUProcessObjectGraph.ThreadCount]
//   - [DvtVMUProcessObjectGraph.ThreadNameForAddress]
//   - [DvtVMUProcessObjectGraph.ThreadNameForThreadPort]
//   - [DvtVMUProcessObjectGraph.VmPageSize]
//   - [DvtVMUProcessObjectGraph.VmuVMRegionForAddress]
//   - [DvtVMUProcessObjectGraph.VmuVMRegionForNode]
//   - [DvtVMUProcessObjectGraph.WithContentForNodeBlock]
//   - [DvtVMUProcessObjectGraph.ZoneCount]
//   - [DvtVMUProcessObjectGraph.ZoneNameForIndex]
//   - [DvtVMUProcessObjectGraph.InitWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets]
//   - [DvtVMUProcessObjectGraph.DebugDescription]
//   - [DvtVMUProcessObjectGraph.Description]
//   - [DvtVMUProcessObjectGraph.Hash]
//   - [DvtVMUProcessObjectGraph.Superclass]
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
//   - [IDvtVMUProcessObjectGraph._deriveObjcClassStructureRanges]
//   - [IDvtVMUProcessObjectGraph._descriptionForRegionAddressWithOffsetShowSegment]
//   - [IDvtVMUProcessObjectGraph._generateSymbolStoreFromExistingGraph]
//   - [IDvtVMUProcessObjectGraph._reorderLabelsWithNodeNameMap]
//   - [IDvtVMUProcessObjectGraph.Backtraces]
//   - [IDvtVMUProcessObjectGraph.SetBacktraces]
//   - [IDvtVMUProcessObjectGraph.BinaryImagesDescription]
//   - [IDvtVMUProcessObjectGraph.BinarySectionNameForAddress]
//   - [IDvtVMUProcessObjectGraph.BinarySectionRangeContainingAddress]
//   - [IDvtVMUProcessObjectGraph.CopyUserMarked]
//   - [IDvtVMUProcessObjectGraph.DebugTimer]
//   - [IDvtVMUProcessObjectGraph.SetDebugTimer]
//   - [IDvtVMUProcessObjectGraph.DidPhysFootprintDirtyAccounting]
//   - [IDvtVMUProcessObjectGraph.SetDidPhysFootprintDirtyAccounting]
//   - [IDvtVMUProcessObjectGraph.DyldSharedCacheRange]
//   - [IDvtVMUProcessObjectGraph.SetDyldSharedCacheRange]
//   - [IDvtVMUProcessObjectGraph.EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock]
//   - [IDvtVMUProcessObjectGraph.EnumerateRegionsWithBlock]
//   - [IDvtVMUProcessObjectGraph.ExecutablePath]
//   - [IDvtVMUProcessObjectGraph.HasLabelsForNodes]
//   - [IDvtVMUProcessObjectGraph.HasRootsPresent]
//   - [IDvtVMUProcessObjectGraph.SetHasRootsPresent]
//   - [IDvtVMUProcessObjectGraph.IdleExitStatus]
//   - [IDvtVMUProcessObjectGraph.SetIdleExitStatus]
//   - [IDvtVMUProcessObjectGraph.Is64bit]
//   - [IDvtVMUProcessObjectGraph.IsTranslatedByRosetta]
//   - [IDvtVMUProcessObjectGraph.SetIsTranslatedByRosetta]
//   - [IDvtVMUProcessObjectGraph.KernelPageSize]
//   - [IDvtVMUProcessObjectGraph.LabelForNode]
//   - [IDvtVMUProcessObjectGraph.LeakedNodesGraph]
//   - [IDvtVMUProcessObjectGraph.Ledger]
//   - [IDvtVMUProcessObjectGraph.SetLedger]
//   - [IDvtVMUProcessObjectGraph.LedgerValueForKeyKeyExists]
//   - [IDvtVMUProcessObjectGraph.MarkLeafNodes]
//   - [IDvtVMUProcessObjectGraph.MarkReachableNodesFromRootsInMap]
//   - [IDvtVMUProcessObjectGraph.MarkReachableNodesFromRootsInMapOptions]
//   - [IDvtVMUProcessObjectGraph.MarkRootNodes]
//   - [IDvtVMUProcessObjectGraph.NodeDescription]
//   - [IDvtVMUProcessObjectGraph.NodeDescriptionWithOffset]
//   - [IDvtVMUProcessObjectGraph.NodeDescriptionWithOffsetShowLabel]
//   - [IDvtVMUProcessObjectGraph.NodeIsAutoreleasePoolContentPage]
//   - [IDvtVMUProcessObjectGraph.NodeLabels]
//   - [IDvtVMUProcessObjectGraph.NodeReferencedFromDataRegionByGlobalSymbol]
//   - [IDvtVMUProcessObjectGraph.ObjectContentLevel]
//   - [IDvtVMUProcessObjectGraph.SetObjectContentLevel]
//   - [IDvtVMUProcessObjectGraph.ObjectContentLevelForNodeLabels]
//   - [IDvtVMUProcessObjectGraph.SetObjectContentLevelForNodeLabels]
//   - [IDvtVMUProcessObjectGraph.ParseAddressesFromNodeLabelsIntoSymbolStore]
//   - [IDvtVMUProcessObjectGraph.ParseMacOSArchitectureFromProcessDescription]
//   - [IDvtVMUProcessObjectGraph.PhysicalFootprint]
//   - [IDvtVMUProcessObjectGraph.SetPhysicalFootprint]
//   - [IDvtVMUProcessObjectGraph.PhysicalFootprintPeak]
//   - [IDvtVMUProcessObjectGraph.SetPhysicalFootprintPeak]
//   - [IDvtVMUProcessObjectGraph.Pid]
//   - [IDvtVMUProcessObjectGraph.ProcessDescriptionString]
//   - [IDvtVMUProcessObjectGraph.ProcessName]
//   - [IDvtVMUProcessObjectGraph.RangeForSymbolNameInRegion]
//   - [IDvtVMUProcessObjectGraph.RealizedClasses]
//   - [IDvtVMUProcessObjectGraph.RefineEdgesWithOptionsMarkingInvalid]
//   - [IDvtVMUProcessObjectGraph.RefineTypesWithOverlay]
//   - [IDvtVMUProcessObjectGraph.RegionCount]
//   - [IDvtVMUProcessObjectGraph.RegionSymbolNameForAddress]
//   - [IDvtVMUProcessObjectGraph.RegionSymbolRangeContainingAddress]
//   - [IDvtVMUProcessObjectGraph.RemoveWeakEdges]
//   - [IDvtVMUProcessObjectGraph.ResymbolicateNonObjectsUsingStackBacktrace]
//   - [IDvtVMUProcessObjectGraph.ResymbolicatePrivateMaps]
//   - [IDvtVMUProcessObjectGraph.ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError]
//   - [IDvtVMUProcessObjectGraph.SampleBacktracesString]
//   - [IDvtVMUProcessObjectGraph.Scanner]
//   - [IDvtVMUProcessObjectGraph.SetScanner]
//   - [IDvtVMUProcessObjectGraph.SerializationOptions]
//   - [IDvtVMUProcessObjectGraph.SetSerializationOptions]
//   - [IDvtVMUProcessObjectGraph.SetBinaryImagesDescription]
//   - [IDvtVMUProcessObjectGraph.SetBinarySectionNameForRange]
//   - [IDvtVMUProcessObjectGraph.SetLabelForNode]
//   - [IDvtVMUProcessObjectGraph.SetProcessDescriptionString]
//   - [IDvtVMUProcessObjectGraph.SetProcessName]
//   - [IDvtVMUProcessObjectGraph.SetRegionSymbolNameForRange]
//   - [IDvtVMUProcessObjectGraph.SetThreadNameForRange]
//   - [IDvtVMUProcessObjectGraph.SetThreadNameForThreadPort]
//   - [IDvtVMUProcessObjectGraph.SetUserMarked]
//   - [IDvtVMUProcessObjectGraph.ShortLabelForNode]
//   - [IDvtVMUProcessObjectGraph.ShortNodeDescription]
//   - [IDvtVMUProcessObjectGraph.ShowRawClassNames]
//   - [IDvtVMUProcessObjectGraph.SetShowRawClassNames]
//   - [IDvtVMUProcessObjectGraph.ShowsPhysFootprint]
//   - [IDvtVMUProcessObjectGraph.SetShowsPhysFootprint]
//   - [IDvtVMUProcessObjectGraph.SnapshotDate]
//   - [IDvtVMUProcessObjectGraph.SetSnapshotDate]
//   - [IDvtVMUProcessObjectGraph.SnapshotMachTime]
//   - [IDvtVMUProcessObjectGraph.SetSnapshotMachTime]
//   - [IDvtVMUProcessObjectGraph.SrcAddressToExtraAutoreleaseCountDict]
//   - [IDvtVMUProcessObjectGraph.SetSrcAddressToExtraAutoreleaseCountDict]
//   - [IDvtVMUProcessObjectGraph.StackLogReader]
//   - [IDvtVMUProcessObjectGraph.SetStackLogReader]
//   - [IDvtVMUProcessObjectGraph.SymbolStore]
//   - [IDvtVMUProcessObjectGraph.SetSymbolStore]
//   - [IDvtVMUProcessObjectGraph.ThreadCount]
//   - [IDvtVMUProcessObjectGraph.ThreadNameForAddress]
//   - [IDvtVMUProcessObjectGraph.ThreadNameForThreadPort]
//   - [IDvtVMUProcessObjectGraph.VmPageSize]
//   - [IDvtVMUProcessObjectGraph.VmuVMRegionForAddress]
//   - [IDvtVMUProcessObjectGraph.VmuVMRegionForNode]
//   - [IDvtVMUProcessObjectGraph.WithContentForNodeBlock]
//   - [IDvtVMUProcessObjectGraph.ZoneCount]
//   - [IDvtVMUProcessObjectGraph.ZoneNameForIndex]
//   - [IDvtVMUProcessObjectGraph.InitWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets]
//   - [IDvtVMUProcessObjectGraph.DebugDescription]
//   - [IDvtVMUProcessObjectGraph.Description]
//   - [IDvtVMUProcessObjectGraph.Hash]
//   - [IDvtVMUProcessObjectGraph.Superclass]
type IDvtVMUProcessObjectGraph interface {
	IDvtVMUObjectGraph

	// Topic: Methods

	_deriveObjcClassStructureRanges()
	_descriptionForRegionAddressWithOffsetShowSegment(address uint64, offset uint64, segment bool) objectivec.IObject
	_generateSymbolStoreFromExistingGraph()
	_reorderLabelsWithNodeNameMap(map_ *uint32)
	Backtraces() foundation.INSArray
	SetBacktraces(value foundation.INSArray)
	BinaryImagesDescription() string
	BinarySectionNameForAddress(address uint64) objectivec.IObject
	BinarySectionRangeContainingAddress(address uint64) VMURange
	CopyUserMarked() unsafe.Pointer
	DebugTimer() IDvtVMUDebugTimer
	SetDebugTimer(value IDvtVMUDebugTimer)
	DidPhysFootprintDirtyAccounting() bool
	SetDidPhysFootprintDirtyAccounting(value bool)
	DyldSharedCacheRange() VMURange
	SetDyldSharedCacheRange(value VMURange)
	EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock(region objectivec.IObject, symbol objectivec.IObject, block VoidHandler) uint32
	EnumerateRegionsWithBlock(block VoidHandler) uint32
	ExecutablePath() string
	HasLabelsForNodes() bool
	HasRootsPresent() bool
	SetHasRootsPresent(value bool)
	IdleExitStatus() uint32
	SetIdleExitStatus(value uint32)
	Is64bit() bool
	IsTranslatedByRosetta() bool
	SetIsTranslatedByRosetta(value bool)
	KernelPageSize() uint32
	LabelForNode(node uint32) objectivec.IObject
	LeakedNodesGraph() objectivec.IObject
	Ledger() foundation.INSDictionary
	SetLedger(value foundation.INSDictionary)
	LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64
	MarkLeafNodes(nodes unsafe.Pointer)
	MarkReachableNodesFromRootsInMap(roots unsafe.Pointer, map_ unsafe.Pointer)
	MarkReachableNodesFromRootsInMapOptions(roots unsafe.Pointer, map_ unsafe.Pointer, options uint32)
	MarkRootNodes(nodes unsafe.Pointer)
	NodeDescription(description uint32) objectivec.IObject
	NodeDescriptionWithOffset(description uint32, offset uint64) objectivec.IObject
	NodeDescriptionWithOffsetShowLabel(description uint32, offset uint64, label bool) objectivec.IObject
	NodeIsAutoreleasePoolContentPage(page uint32) bool
	NodeLabels() IDvtVMUNodeToStringMap
	NodeReferencedFromDataRegionByGlobalSymbol(region objectivec.IObject, symbol objectivec.IObject) uint32
	ObjectContentLevel() uint32
	SetObjectContentLevel(value uint32)
	ObjectContentLevelForNodeLabels() uint32
	SetObjectContentLevelForNodeLabels(value uint32)
	ParseAddressesFromNodeLabelsIntoSymbolStore()
	ParseMacOSArchitectureFromProcessDescription() CSArchitecture
	PhysicalFootprint() uint64
	SetPhysicalFootprint(value uint64)
	PhysicalFootprintPeak() uint64
	SetPhysicalFootprintPeak(value uint64)
	Pid() int32
	ProcessDescriptionString() string
	ProcessName() string
	RangeForSymbolNameInRegion(name objectivec.IObject, region objectivec.IObject) VMURange
	RealizedClasses() IDvtVMUClassInfoMap
	RefineEdgesWithOptionsMarkingInvalid(edges uint32, options uint32, invalid unsafe.Pointer)
	RefineTypesWithOverlay(overlay objectivec.IObject)
	RegionCount() uint32
	RegionSymbolNameForAddress(address uint64) objectivec.IObject
	RegionSymbolRangeContainingAddress(address uint64) VMURange
	RemoveWeakEdges()
	ResymbolicateNonObjectsUsingStackBacktrace()
	ResymbolicatePrivateMaps()
	ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError(path objectivec.IObject, names objectivec.IObject, all bool, progress objectivec.IObject, info bool) (bool, error)
	SampleBacktracesString() objectivec.IObject
	Scanner() IDvtVMUTaskMemoryScanner
	SetScanner(value IDvtVMUTaskMemoryScanner)
	SerializationOptions() uint64
	SetSerializationOptions(value uint64)
	SetBinaryImagesDescription(description objectivec.IObject)
	SetBinarySectionNameForRange(name objectivec.IObject, range_ VMURange)
	SetLabelForNode(label objectivec.IObject, node uint32)
	SetProcessDescriptionString(string_ objectivec.IObject)
	SetProcessName(name objectivec.IObject)
	SetRegionSymbolNameForRange(name objectivec.IObject, range_ VMURange)
	SetThreadNameForRange(name objectivec.IObject, range_ VMURange)
	SetThreadNameForThreadPort(name objectivec.IObject, port uint32)
	SetUserMarked(marked unsafe.Pointer)
	ShortLabelForNode(node uint32) objectivec.IObject
	ShortNodeDescription(description uint32) objectivec.IObject
	ShowRawClassNames() bool
	SetShowRawClassNames(value bool)
	ShowsPhysFootprint() bool
	SetShowsPhysFootprint(value bool)
	SnapshotDate() foundation.NSDate
	SetSnapshotDate(value foundation.NSDate)
	SnapshotMachTime() uint64
	SetSnapshotMachTime(value uint64)
	SrcAddressToExtraAutoreleaseCountDict() foundation.INSDictionary
	SetSrcAddressToExtraAutoreleaseCountDict(value foundation.INSDictionary)
	StackLogReader() unsafe.Pointer
	SetStackLogReader(value unsafe.Pointer)
	SymbolStore() IDvtVMUSymbolStore
	SetSymbolStore(value IDvtVMUSymbolStore)
	ThreadCount() uint32
	ThreadNameForAddress(address uint64) objectivec.IObject
	ThreadNameForThreadPort(port uint32) objectivec.IObject
	VmPageSize() uint32
	VmuVMRegionForAddress(address uint64) objectivec.IObject
	VmuVMRegionForNode(node uint32) objectivec.IObject
	WithContentForNodeBlock(node uint32, block VoidHandler)
	ZoneCount() uint32
	ZoneNameForIndex(index uint32) objectivec.IObject
	InitWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets(pid int32, nodes *VMUBlockNode, count uint32, names objectivec.IObject, map_ objectivec.IObject, regions objectivec.IObject, offsets objectivec.IObject, marked unsafe.Pointer, offsets2 *VMUAutoreleasePoolPageLayout) DvtVMUProcessObjectGraph
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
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

func NewDvtVMUProcessObjectGraphWithArchivedVersionOptionsDiskLogsError(archived objectivec.IObject, version int64, options uint64, logs objectivec.IObject) (DvtVMUProcessObjectGraph, error) {
	var errorPtr objc.ID
	instance := getDvtVMUProcessObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUProcessObjectGraph{}, &objc.UnrecognizedSelectorError{Selector: "initWithArchived:version:options:diskLogs:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:"), archived, version, options, logs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUProcessObjectGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUProcessObjectGraph{}, objc.ErrInitFailed
	}
	return DvtVMUProcessObjectGraphFromID(rv), nil
}

func NewDvtVMUProcessObjectGraphWithNodes(nodes uint32) DvtVMUProcessObjectGraph {
	instance := getDvtVMUProcessObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithNodes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUProcessObjectGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodes:"), nodes)
	return DvtVMUProcessObjectGraphFromID(rv)
}

func NewDvtVMUProcessObjectGraphWithNodesNoCopyNodeCount(copy_ *VMUBlockNode, count uint32) DvtVMUProcessObjectGraph {
	instance := getDvtVMUProcessObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithNodesNoCopy:nodeCount:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUProcessObjectGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodesNoCopy:nodeCount:"), unsafe.Pointer(copy_), count)
	return DvtVMUProcessObjectGraphFromID(rv)
}

func NewDvtVMUProcessObjectGraphWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets(pid int32, nodes *VMUBlockNode, count uint32, names objectivec.IObject, map_ objectivec.IObject, regions objectivec.IObject, offsets objectivec.IObject, marked unsafe.Pointer, offsets2 *VMUAutoreleasePoolPageLayout) DvtVMUProcessObjectGraph {
	instance := getDvtVMUProcessObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPid:nodes:nodeCount:zoneNames:classInfoMap:regions:pthreadOffsets:userMarked:autoreleasePoolOffsets:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUProcessObjectGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPid:nodes:nodeCount:zoneNames:classInfoMap:regions:pthreadOffsets:userMarked:autoreleasePoolOffsets:"), pid, unsafe.Pointer(nodes), count, names, map_, regions, offsets, marked, unsafe.Pointer(offsets2))
	return DvtVMUProcessObjectGraphFromID(rv)
}

func NewDvtVMUProcessObjectGraphWithPlistRepresentation(representation objectivec.IObject) DvtVMUProcessObjectGraph {
	instance := getDvtVMUProcessObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlistRepresentation:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUProcessObjectGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:"), representation)
	return DvtVMUProcessObjectGraphFromID(rv)
}

func NewDvtVMUProcessObjectGraphWithPlistRepresentationError(representation objectivec.IObject) (DvtVMUProcessObjectGraph, error) {
	var errorPtr objc.ID
	instance := getDvtVMUProcessObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlistRepresentation:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUProcessObjectGraph{}, &objc.UnrecognizedSelectorError{Selector: "initWithPlistRepresentation:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:error:"), representation, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUProcessObjectGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUProcessObjectGraph{}, objc.ErrInitFailed
	}
	return DvtVMUProcessObjectGraphFromID(rv), nil
}

func (d DvtVMUProcessObjectGraph) _deriveObjcClassStructureRanges() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_deriveObjcClassStructureRanges"))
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
func (d DvtVMUProcessObjectGraph) _generateSymbolStoreFromExistingGraph() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_generateSymbolStoreFromExistingGraph"))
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
func (d DvtVMUProcessObjectGraph) _reorderLabelsWithNodeNameMap(map_ *uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_reorderLabelsWithNodeNameMap:"), unsafe.Pointer(map_))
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
func (d DvtVMUProcessObjectGraph) BinarySectionNameForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binarySectionNameForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) BinarySectionRangeContainingAddress(address uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("binarySectionRangeContainingAddress:"), address)
	return VMURange(rv)
}
func (d DvtVMUProcessObjectGraph) CopyUserMarked() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("copyUserMarked"))
	return rv
}
func (d DvtVMUProcessObjectGraph) EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock(region objectivec.IObject, symbol objectivec.IObject, block VoidHandler) uint32 {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateReferencesFromDataRegion:atGlobalSymbol:withBlock:"), region, symbol, _block2)
	return rv
}
func (d DvtVMUProcessObjectGraph) EnumerateRegionsWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateRegionsWithBlock:"), _block0)
	return rv
}
func (d DvtVMUProcessObjectGraph) HasLabelsForNodes() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasLabelsForNodes"))
	return rv
}
func (d DvtVMUProcessObjectGraph) LabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("labelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) LeakedNodesGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("leakedNodesGraph"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("ledgerValueForKey:keyExists:"), key, exists)
	return rv
}
func (d DvtVMUProcessObjectGraph) MarkLeafNodes(nodes unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("markLeafNodes:"), nodes)
}
func (d DvtVMUProcessObjectGraph) MarkReachableNodesFromRootsInMap(roots unsafe.Pointer, map_ unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("markReachableNodesFromRoots:inMap:"), roots, map_)
}
func (d DvtVMUProcessObjectGraph) MarkReachableNodesFromRootsInMapOptions(roots unsafe.Pointer, map_ unsafe.Pointer, options uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("markReachableNodesFromRoots:inMap:options:"), roots, map_, options)
}
func (d DvtVMUProcessObjectGraph) MarkRootNodes(nodes unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("markRootNodes:"), nodes)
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
func (d DvtVMUProcessObjectGraph) NodeIsAutoreleasePoolContentPage(page uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("nodeIsAutoreleasePoolContentPage:"), page)
	return rv
}
func (d DvtVMUProcessObjectGraph) NodeReferencedFromDataRegionByGlobalSymbol(region objectivec.IObject, symbol objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeReferencedFromDataRegion:byGlobalSymbol:"), region, symbol)
	return rv
}
func (d DvtVMUProcessObjectGraph) ParseAddressesFromNodeLabelsIntoSymbolStore() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("parseAddressesFromNodeLabelsIntoSymbolStore"))
}
func (d DvtVMUProcessObjectGraph) ParseMacOSArchitectureFromProcessDescription() CSArchitecture {
	rv := objc.SendIfResponds[CSArchitecture](d.ID, objc.Sel("parseMacOSArchitectureFromProcessDescription"))
	return CSArchitecture(rv)
}
func (d DvtVMUProcessObjectGraph) RangeForSymbolNameInRegion(name objectivec.IObject, region objectivec.IObject) VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("rangeForSymbolName:inRegion:"), name, region)
	return VMURange(rv)
}
func (d DvtVMUProcessObjectGraph) RefineEdgesWithOptionsMarkingInvalid(edges uint32, options uint32, invalid unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("refineEdges:withOptions:markingInvalid:"), edges, options, invalid)
}
func (d DvtVMUProcessObjectGraph) RefineTypesWithOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("refineTypesWithOverlay:"), overlay)
}
func (d DvtVMUProcessObjectGraph) RegionSymbolNameForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("regionSymbolNameForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) RegionSymbolRangeContainingAddress(address uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("regionSymbolRangeContainingAddress:"), address)
	return VMURange(rv)
}
func (d DvtVMUProcessObjectGraph) RemoveWeakEdges() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("removeWeakEdges"))
}
func (d DvtVMUProcessObjectGraph) ResymbolicateNonObjectsUsingStackBacktrace() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("resymbolicateNonObjectsUsingStackBacktrace"))
}
func (d DvtVMUProcessObjectGraph) ResymbolicatePrivateMaps() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("resymbolicatePrivateMaps"))
}
func (d DvtVMUProcessObjectGraph) ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError(path objectivec.IObject, names objectivec.IObject, all bool, progress objectivec.IObject, info bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("resymbolicateWithDsymPath:libraryNames:all:progress:showDebugInfo:error:"), path, names, all, progress, info, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("resymbolicateWithDsymPath:libraryNames:all:progress:showDebugInfo:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUProcessObjectGraph) SampleBacktracesString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sampleBacktracesString"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) SetBinaryImagesDescription(description objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBinaryImagesDescription:"), description)
}
func (d DvtVMUProcessObjectGraph) SetBinarySectionNameForRange(name objectivec.IObject, range_ VMURange) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBinarySectionName:forRange:"), name, range_)
}
func (d DvtVMUProcessObjectGraph) SetLabelForNode(label objectivec.IObject, node uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLabel:forNode:"), label, node)
}
func (d DvtVMUProcessObjectGraph) SetProcessDescriptionString(string_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProcessDescriptionString:"), string_)
}
func (d DvtVMUProcessObjectGraph) SetProcessName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProcessName:"), name)
}
func (d DvtVMUProcessObjectGraph) SetRegionSymbolNameForRange(name objectivec.IObject, range_ VMURange) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRegionSymbolName:forRange:"), name, range_)
}
func (d DvtVMUProcessObjectGraph) SetThreadNameForRange(name objectivec.IObject, range_ VMURange) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setThreadName:forRange:"), name, range_)
}
func (d DvtVMUProcessObjectGraph) SetThreadNameForThreadPort(name objectivec.IObject, port uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setThreadName:forThreadPort:"), name, port)
}
func (d DvtVMUProcessObjectGraph) SetUserMarked(marked unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setUserMarked:"), marked)
}
func (d DvtVMUProcessObjectGraph) ShortLabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("shortLabelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) ShortNodeDescription(description uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("shortNodeDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) ThreadNameForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("threadNameForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) ThreadNameForThreadPort(port uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("threadNameForThreadPort:"), port)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) VmuVMRegionForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vmuVMRegionForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) WithContentForNodeBlock(node uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("withContentForNode:block:"), node, _block1)
}
func (d DvtVMUProcessObjectGraph) ZoneNameForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("zoneNameForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcessObjectGraph) InitWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets(pid int32, nodes *VMUBlockNode, count uint32, names objectivec.IObject, map_ objectivec.IObject, regions objectivec.IObject, offsets objectivec.IObject, marked unsafe.Pointer, offsets2 *VMUAutoreleasePoolPageLayout) DvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[DvtVMUProcessObjectGraph](d.ID, objc.Sel("initWithPid:nodes:nodeCount:zoneNames:classInfoMap:regions:pthreadOffsets:userMarked:autoreleasePoolOffsets:"), pid, unsafe.Pointer(nodes), count, names, map_, regions, offsets, marked, unsafe.Pointer(offsets2))
	return rv
}

func (_DvtVMUProcessObjectGraphClass DvtVMUProcessObjectGraphClass) CreateWithTaskError(task uint32) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUProcessObjectGraphClass.class), objc.Sel("createWithTask:error:"), task, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

func (d DvtVMUProcessObjectGraph) Backtraces() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("backtraces"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DvtVMUProcessObjectGraph) SetBacktraces(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBacktraces:"), value)
}
func (d DvtVMUProcessObjectGraph) BinaryImagesDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryImagesDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUProcessObjectGraph) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUProcessObjectGraph) DebugTimer() IDvtVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugTimer"))
	return DvtVMUDebugTimerFromID(objc.ID(rv))
}
func (d DvtVMUProcessObjectGraph) SetDebugTimer(value IDvtVMUDebugTimer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDebugTimer:"), value)
}
func (d DvtVMUProcessObjectGraph) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUProcessObjectGraph) DidPhysFootprintDirtyAccounting() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("didPhysFootprintDirtyAccounting"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetDidPhysFootprintDirtyAccounting(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDidPhysFootprintDirtyAccounting:"), value)
}
func (d DvtVMUProcessObjectGraph) DyldSharedCacheRange() VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("dyldSharedCacheRange"))
	return VMURange(rv)
}
func (d DvtVMUProcessObjectGraph) SetDyldSharedCacheRange(value VMURange) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDyldSharedCacheRange:"), value)
}
func (d DvtVMUProcessObjectGraph) ExecutablePath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("executablePath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUProcessObjectGraph) HasRootsPresent() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasRootsPresent"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetHasRootsPresent(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setHasRootsPresent:"), value)
}
func (d DvtVMUProcessObjectGraph) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DvtVMUProcessObjectGraph) IdleExitStatus() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("idleExitStatus"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetIdleExitStatus(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIdleExitStatus:"), value)
}
func (d DvtVMUProcessObjectGraph) Is64bit() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("is64bit"))
	return rv
}
func (d DvtVMUProcessObjectGraph) IsTranslatedByRosetta() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isTranslatedByRosetta"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetIsTranslatedByRosetta(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsTranslatedByRosetta:"), value)
}
func (d DvtVMUProcessObjectGraph) KernelPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("kernelPageSize"))
	return rv
}
func (d DvtVMUProcessObjectGraph) Ledger() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ledger"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DvtVMUProcessObjectGraph) SetLedger(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLedger:"), value)
}
func (d DvtVMUProcessObjectGraph) NodeLabels() IDvtVMUNodeToStringMap {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nodeLabels"))
	return DvtVMUNodeToStringMapFromID(objc.ID(rv))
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
func (d DvtVMUProcessObjectGraph) Pid() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("pid"))
	return rv
}
func (d DvtVMUProcessObjectGraph) ProcessDescriptionString() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processDescriptionString"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUProcessObjectGraph) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUProcessObjectGraph) RealizedClasses() IDvtVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("realizedClasses"))
	return DvtVMUClassInfoMapFromID(objc.ID(rv))
}
func (d DvtVMUProcessObjectGraph) RegionCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("regionCount"))
	return rv
}
func (d DvtVMUProcessObjectGraph) Scanner() IDvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("scanner"))
	return DvtVMUTaskMemoryScannerFromID(objc.ID(rv))
}
func (d DvtVMUProcessObjectGraph) SetScanner(value IDvtVMUTaskMemoryScanner) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setScanner:"), value)
}
func (d DvtVMUProcessObjectGraph) SerializationOptions() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("serializationOptions"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetSerializationOptions(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSerializationOptions:"), value)
}
func (d DvtVMUProcessObjectGraph) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (d DvtVMUProcessObjectGraph) ShowsPhysFootprint() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showsPhysFootprint"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetShowsPhysFootprint(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowsPhysFootprint:"), value)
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
func (d DvtVMUProcessObjectGraph) SrcAddressToExtraAutoreleaseCountDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("srcAddressToExtraAutoreleaseCountDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DvtVMUProcessObjectGraph) SetSrcAddressToExtraAutoreleaseCountDict(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSrcAddressToExtraAutoreleaseCountDict:"), value)
}
func (d DvtVMUProcessObjectGraph) StackLogReader() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("stackLogReader"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SetStackLogReader(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setStackLogReader:"), value)
}
func (d DvtVMUProcessObjectGraph) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
func (d DvtVMUProcessObjectGraph) SymbolStore() IDvtVMUSymbolStore {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("symbolStore"))
	return DvtVMUSymbolStoreFromID(objc.ID(rv))
}
func (d DvtVMUProcessObjectGraph) SetSymbolStore(value IDvtVMUSymbolStore) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSymbolStore:"), value)
}
func (d DvtVMUProcessObjectGraph) ThreadCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("threadCount"))
	return rv
}
func (d DvtVMUProcessObjectGraph) VmPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("vmPageSize"))
	return rv
}
func (d DvtVMUProcessObjectGraph) ZoneCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("zoneCount"))
	return rv
}

// EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlockSync is a synchronous wrapper around [DvtVMUProcessObjectGraph.EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUProcessObjectGraph) EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlockSync(ctx context.Context, region objectivec.IObject, symbol objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock(region, symbol, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateRegionsWithBlockSync is a synchronous wrapper around [DvtVMUProcessObjectGraph.EnumerateRegionsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUProcessObjectGraph) EnumerateRegionsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateRegionsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// WithContentForNodeBlockSync is a synchronous wrapper around [DvtVMUProcessObjectGraph.WithContentForNodeBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUProcessObjectGraph) WithContentForNodeBlockSync(ctx context.Context, node uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.WithContentForNodeBlock(node, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
