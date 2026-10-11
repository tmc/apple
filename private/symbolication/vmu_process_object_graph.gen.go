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

// The class instance for the [VMUProcessObjectGraph] class.
var (
	_VMUProcessObjectGraphClass     VMUProcessObjectGraphClass
	_VMUProcessObjectGraphClassOnce sync.Once
)

func getVMUProcessObjectGraphClass() VMUProcessObjectGraphClass {
	_VMUProcessObjectGraphClassOnce.Do(func() {
		_VMUProcessObjectGraphClass = VMUProcessObjectGraphClass{class: objc.GetClass("VMUProcessObjectGraph")}
	})
	return _VMUProcessObjectGraphClass
}

// GetVMUProcessObjectGraphClass returns the class object for VMUProcessObjectGraph.
func GetVMUProcessObjectGraphClass() VMUProcessObjectGraphClass {
	return getVMUProcessObjectGraphClass()
}

type VMUProcessObjectGraphClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUProcessObjectGraphClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUProcessObjectGraphClass) Alloc() VMUProcessObjectGraph {
	rv := objc.SendIfResponds[VMUProcessObjectGraph](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUProcessObjectGraph.CopyUserMarked]
//   - [VMUProcessObjectGraph.VmuVMRegionForAddress]
//   - [VMUProcessObjectGraph.VmuVMRegionForNode]
//   - [VMUProcessObjectGraph.ShortLabelForNode]
//   - [VMUProcessObjectGraph.SetThreadNameForRange]
//   - [VMUProcessObjectGraph._reorderLabelsWithNodeNameMap]
//   - [VMUProcessObjectGraph.ResymbolicateNonObjectsUsingStackBacktrace]
//   - [VMUProcessObjectGraph.LabelForNode]
//   - [VMUProcessObjectGraph.AutoreleasePoolOffsets]
//   - [VMUProcessObjectGraph._generateSymbolStoreFromExistingGraph]
//   - [VMUProcessObjectGraph.ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError]
//   - [VMUProcessObjectGraph.ReferenceDescriptionWithSourceNodeDestinationNodeAlignmentSpacing]
//   - [VMUProcessObjectGraph.MarkLeafNodes]
//   - [VMUProcessObjectGraph.MarkReachableNodesFromRootsInMapOptions]
//   - [VMUProcessObjectGraph.SampleBacktracesString]
//   - [VMUProcessObjectGraph.BinarySectionNameForAddress]
//   - [VMUProcessObjectGraph.RegionSymbolNameForAddress]
//   - [VMUProcessObjectGraph.ResymbolicatePrivateMaps]
//   - [VMUProcessObjectGraph.WithContentForNodeBlock]
//   - [VMUProcessObjectGraph.ThreadNameForAddress]
//   - [VMUProcessObjectGraph.NodeIsAutoreleasePoolContentPage]
//   - [VMUProcessObjectGraph.RemoveWeakEdges]
//   - [VMUProcessObjectGraph.RangeForSymbolNameInRegion]
//   - [VMUProcessObjectGraph.BinarySectionRangeContainingAddress]
//   - [VMUProcessObjectGraph.NodeOffsetDescriptionWithSourceNodeDestinationNode]
//   - [VMUProcessObjectGraph.MarkReachableNodesFromRootsInMap]
//   - [VMUProcessObjectGraph._deriveObjcClassStructureRanges]
//   - [VMUProcessObjectGraph.HasLabelsForNodes]
//   - [VMUProcessObjectGraph.NodeDescriptionWithOffsetShowLabel]
//   - [VMUProcessObjectGraph.MarkRootNodes]
//   - [VMUProcessObjectGraph._descriptionForRegionAddressWithOffsetShowSegment]
//   - [VMUProcessObjectGraph.EnumerateRegionsWithBlock]
//   - [VMUProcessObjectGraph.SetBinarySectionNameForRange]
//   - [VMUProcessObjectGraph._detailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing]
//   - [VMUProcessObjectGraph.NodeReferencedFromDataRegionByGlobalSymbol]
//   - [VMUProcessObjectGraph.NodeDescription]
//   - [VMUProcessObjectGraph.SetLabelForNode]
//   - [VMUProcessObjectGraph.EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock]
//   - [VMUProcessObjectGraph.NodeDetailIsAutoreleasePoolContentPage]
//   - [VMUProcessObjectGraph.NodeDescriptionWithOffset]
//   - [VMUProcessObjectGraph.ThreadNameForThreadPort]
//   - [VMUProcessObjectGraph.LedgerValueForKeyKeyExists]
//   - [VMUProcessObjectGraph.LeakedNodesGraph]
//   - [VMUProcessObjectGraph.SetThreadNameForThreadPort]
//   - [VMUProcessObjectGraph.RegionSymbolRangeContainingAddress]
//   - [VMUProcessObjectGraph.ZoneNameForIndex]
//   - [VMUProcessObjectGraph.SetRegionSymbolNameForRange]
//   - [VMUProcessObjectGraph.NodeDescriptionWithDestinationNodeReferenceInfo]
//   - [VMUProcessObjectGraph.RefineEdgesWithOptionsMarkingInvalid]
//   - [VMUProcessObjectGraph.ShortNodeDescription]
//   - [VMUProcessObjectGraph.RefineTypesWithOverlay]
//   - [VMUProcessObjectGraph.ParseAddressesFromNodeLabelsIntoSymbolStore]
//   - [VMUProcessObjectGraph.ParseMacOSArchitectureFromProcessDescription]
//   - [VMUProcessObjectGraph.SetUserMarked]
//   - [VMUProcessObjectGraph.InitWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets]
//   - [VMUProcessObjectGraph.SnapshotDate]
//   - [VMUProcessObjectGraph.SetSnapshotDate]
//   - [VMUProcessObjectGraph.SnapshotMachTime]
//   - [VMUProcessObjectGraph.SetSnapshotMachTime]
//   - [VMUProcessObjectGraph.PhysicalFootprint]
//   - [VMUProcessObjectGraph.SetPhysicalFootprint]
//   - [VMUProcessObjectGraph.PhysicalFootprintPeak]
//   - [VMUProcessObjectGraph.SetPhysicalFootprintPeak]
//   - [VMUProcessObjectGraph.Ledger]
//   - [VMUProcessObjectGraph.SetLedger]
//   - [VMUProcessObjectGraph.IdleExitStatus]
//   - [VMUProcessObjectGraph.SetIdleExitStatus]
//   - [VMUProcessObjectGraph.SrcAddressToExtraAutoreleaseCountDict]
//   - [VMUProcessObjectGraph.SetSrcAddressToExtraAutoreleaseCountDict]
//   - [VMUProcessObjectGraph.IsTranslatedByRosetta]
//   - [VMUProcessObjectGraph.SetIsTranslatedByRosetta]
//   - [VMUProcessObjectGraph.Backtraces]
//   - [VMUProcessObjectGraph.SetBacktraces]
//   - [VMUProcessObjectGraph.SymbolStore]
//   - [VMUProcessObjectGraph.SetSymbolStore]
//   - [VMUProcessObjectGraph.DyldSharedCacheRange]
//   - [VMUProcessObjectGraph.SetDyldSharedCacheRange]
//   - [VMUProcessObjectGraph.ShowsPhysFootprint]
//   - [VMUProcessObjectGraph.SetShowsPhysFootprint]
//   - [VMUProcessObjectGraph.DidPhysFootprintDirtyAccounting]
//   - [VMUProcessObjectGraph.SetDidPhysFootprintDirtyAccounting]
//   - [VMUProcessObjectGraph.Scanner]
//   - [VMUProcessObjectGraph.SetScanner]
//   - [VMUProcessObjectGraph.DebugTimer]
//   - [VMUProcessObjectGraph.SetDebugTimer]
//   - [VMUProcessObjectGraph.StackLogReader]
//   - [VMUProcessObjectGraph.SetStackLogReader]
//   - [VMUProcessObjectGraph.ShowRawClassNames]
//   - [VMUProcessObjectGraph.SetShowRawClassNames]
//   - [VMUProcessObjectGraph.ObjectContentLevel]
//   - [VMUProcessObjectGraph.SetObjectContentLevel]
//   - [VMUProcessObjectGraph.ObjectContentLevelForNodeLabels]
//   - [VMUProcessObjectGraph.SetObjectContentLevelForNodeLabels]
//   - [VMUProcessObjectGraph.SerializationOptions]
//   - [VMUProcessObjectGraph.SetSerializationOptions]
//   - [VMUProcessObjectGraph.NodeLabels]
//   - [VMUProcessObjectGraph.Pid]
//   - [VMUProcessObjectGraph.Is64bit]
//   - [VMUProcessObjectGraph.VmPageSize]
//   - [VMUProcessObjectGraph.KernelPageSize]
//   - [VMUProcessObjectGraph.RealizedClasses]
//   - [VMUProcessObjectGraph.ZoneCount]
//   - [VMUProcessObjectGraph.RegionCount]
//   - [VMUProcessObjectGraph.ProcessName]
//   - [VMUProcessObjectGraph.ProcessDescriptionString]
//   - [VMUProcessObjectGraph.ExecutablePath]
//   - [VMUProcessObjectGraph.BinaryImagesDescription]
//   - [VMUProcessObjectGraph.Hash]
//   - [VMUProcessObjectGraph.Superclass]
//   - [VMUProcessObjectGraph.Description]
//   - [VMUProcessObjectGraph.DebugDescription]
type VMUProcessObjectGraph struct {
	VMUObjectGraph
}

// VMUProcessObjectGraphFromID constructs a [VMUProcessObjectGraph] from an objc.ID.
func VMUProcessObjectGraphFromID(id objc.ID) VMUProcessObjectGraph {
	return VMUProcessObjectGraph{VMUObjectGraph: VMUObjectGraphFromID(id)}
}

// Ensure VMUProcessObjectGraph implements IVMUProcessObjectGraph.
var _ IVMUProcessObjectGraph = VMUProcessObjectGraph{}

// An interface definition for the [VMUProcessObjectGraph] class.
//
// # Methods
//
//   - [IVMUProcessObjectGraph.CopyUserMarked]
//   - [IVMUProcessObjectGraph.VmuVMRegionForAddress]
//   - [IVMUProcessObjectGraph.VmuVMRegionForNode]
//   - [IVMUProcessObjectGraph.ShortLabelForNode]
//   - [IVMUProcessObjectGraph.SetThreadNameForRange]
//   - [IVMUProcessObjectGraph._reorderLabelsWithNodeNameMap]
//   - [IVMUProcessObjectGraph.ResymbolicateNonObjectsUsingStackBacktrace]
//   - [IVMUProcessObjectGraph.LabelForNode]
//   - [IVMUProcessObjectGraph.AutoreleasePoolOffsets]
//   - [IVMUProcessObjectGraph._generateSymbolStoreFromExistingGraph]
//   - [IVMUProcessObjectGraph.ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError]
//   - [IVMUProcessObjectGraph.ReferenceDescriptionWithSourceNodeDestinationNodeAlignmentSpacing]
//   - [IVMUProcessObjectGraph.MarkLeafNodes]
//   - [IVMUProcessObjectGraph.MarkReachableNodesFromRootsInMapOptions]
//   - [IVMUProcessObjectGraph.SampleBacktracesString]
//   - [IVMUProcessObjectGraph.BinarySectionNameForAddress]
//   - [IVMUProcessObjectGraph.RegionSymbolNameForAddress]
//   - [IVMUProcessObjectGraph.ResymbolicatePrivateMaps]
//   - [IVMUProcessObjectGraph.WithContentForNodeBlock]
//   - [IVMUProcessObjectGraph.ThreadNameForAddress]
//   - [IVMUProcessObjectGraph.NodeIsAutoreleasePoolContentPage]
//   - [IVMUProcessObjectGraph.RemoveWeakEdges]
//   - [IVMUProcessObjectGraph.RangeForSymbolNameInRegion]
//   - [IVMUProcessObjectGraph.BinarySectionRangeContainingAddress]
//   - [IVMUProcessObjectGraph.NodeOffsetDescriptionWithSourceNodeDestinationNode]
//   - [IVMUProcessObjectGraph.MarkReachableNodesFromRootsInMap]
//   - [IVMUProcessObjectGraph._deriveObjcClassStructureRanges]
//   - [IVMUProcessObjectGraph.HasLabelsForNodes]
//   - [IVMUProcessObjectGraph.NodeDescriptionWithOffsetShowLabel]
//   - [IVMUProcessObjectGraph.MarkRootNodes]
//   - [IVMUProcessObjectGraph._descriptionForRegionAddressWithOffsetShowSegment]
//   - [IVMUProcessObjectGraph.EnumerateRegionsWithBlock]
//   - [IVMUProcessObjectGraph.SetBinarySectionNameForRange]
//   - [IVMUProcessObjectGraph._detailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing]
//   - [IVMUProcessObjectGraph.NodeReferencedFromDataRegionByGlobalSymbol]
//   - [IVMUProcessObjectGraph.NodeDescription]
//   - [IVMUProcessObjectGraph.SetLabelForNode]
//   - [IVMUProcessObjectGraph.EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock]
//   - [IVMUProcessObjectGraph.NodeDetailIsAutoreleasePoolContentPage]
//   - [IVMUProcessObjectGraph.NodeDescriptionWithOffset]
//   - [IVMUProcessObjectGraph.ThreadNameForThreadPort]
//   - [IVMUProcessObjectGraph.LedgerValueForKeyKeyExists]
//   - [IVMUProcessObjectGraph.LeakedNodesGraph]
//   - [IVMUProcessObjectGraph.SetThreadNameForThreadPort]
//   - [IVMUProcessObjectGraph.RegionSymbolRangeContainingAddress]
//   - [IVMUProcessObjectGraph.ZoneNameForIndex]
//   - [IVMUProcessObjectGraph.SetRegionSymbolNameForRange]
//   - [IVMUProcessObjectGraph.NodeDescriptionWithDestinationNodeReferenceInfo]
//   - [IVMUProcessObjectGraph.RefineEdgesWithOptionsMarkingInvalid]
//   - [IVMUProcessObjectGraph.ShortNodeDescription]
//   - [IVMUProcessObjectGraph.RefineTypesWithOverlay]
//   - [IVMUProcessObjectGraph.ParseAddressesFromNodeLabelsIntoSymbolStore]
//   - [IVMUProcessObjectGraph.ParseMacOSArchitectureFromProcessDescription]
//   - [IVMUProcessObjectGraph.SetUserMarked]
//   - [IVMUProcessObjectGraph.InitWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets]
//   - [IVMUProcessObjectGraph.SnapshotDate]
//   - [IVMUProcessObjectGraph.SetSnapshotDate]
//   - [IVMUProcessObjectGraph.SnapshotMachTime]
//   - [IVMUProcessObjectGraph.SetSnapshotMachTime]
//   - [IVMUProcessObjectGraph.PhysicalFootprint]
//   - [IVMUProcessObjectGraph.SetPhysicalFootprint]
//   - [IVMUProcessObjectGraph.PhysicalFootprintPeak]
//   - [IVMUProcessObjectGraph.SetPhysicalFootprintPeak]
//   - [IVMUProcessObjectGraph.Ledger]
//   - [IVMUProcessObjectGraph.SetLedger]
//   - [IVMUProcessObjectGraph.IdleExitStatus]
//   - [IVMUProcessObjectGraph.SetIdleExitStatus]
//   - [IVMUProcessObjectGraph.SrcAddressToExtraAutoreleaseCountDict]
//   - [IVMUProcessObjectGraph.SetSrcAddressToExtraAutoreleaseCountDict]
//   - [IVMUProcessObjectGraph.IsTranslatedByRosetta]
//   - [IVMUProcessObjectGraph.SetIsTranslatedByRosetta]
//   - [IVMUProcessObjectGraph.Backtraces]
//   - [IVMUProcessObjectGraph.SetBacktraces]
//   - [IVMUProcessObjectGraph.SymbolStore]
//   - [IVMUProcessObjectGraph.SetSymbolStore]
//   - [IVMUProcessObjectGraph.DyldSharedCacheRange]
//   - [IVMUProcessObjectGraph.SetDyldSharedCacheRange]
//   - [IVMUProcessObjectGraph.ShowsPhysFootprint]
//   - [IVMUProcessObjectGraph.SetShowsPhysFootprint]
//   - [IVMUProcessObjectGraph.DidPhysFootprintDirtyAccounting]
//   - [IVMUProcessObjectGraph.SetDidPhysFootprintDirtyAccounting]
//   - [IVMUProcessObjectGraph.Scanner]
//   - [IVMUProcessObjectGraph.SetScanner]
//   - [IVMUProcessObjectGraph.DebugTimer]
//   - [IVMUProcessObjectGraph.SetDebugTimer]
//   - [IVMUProcessObjectGraph.StackLogReader]
//   - [IVMUProcessObjectGraph.SetStackLogReader]
//   - [IVMUProcessObjectGraph.ShowRawClassNames]
//   - [IVMUProcessObjectGraph.SetShowRawClassNames]
//   - [IVMUProcessObjectGraph.ObjectContentLevel]
//   - [IVMUProcessObjectGraph.SetObjectContentLevel]
//   - [IVMUProcessObjectGraph.ObjectContentLevelForNodeLabels]
//   - [IVMUProcessObjectGraph.SetObjectContentLevelForNodeLabels]
//   - [IVMUProcessObjectGraph.SerializationOptions]
//   - [IVMUProcessObjectGraph.SetSerializationOptions]
//   - [IVMUProcessObjectGraph.NodeLabels]
//   - [IVMUProcessObjectGraph.Pid]
//   - [IVMUProcessObjectGraph.Is64bit]
//   - [IVMUProcessObjectGraph.VmPageSize]
//   - [IVMUProcessObjectGraph.KernelPageSize]
//   - [IVMUProcessObjectGraph.RealizedClasses]
//   - [IVMUProcessObjectGraph.ZoneCount]
//   - [IVMUProcessObjectGraph.RegionCount]
//   - [IVMUProcessObjectGraph.ProcessName]
//   - [IVMUProcessObjectGraph.ProcessDescriptionString]
//   - [IVMUProcessObjectGraph.ExecutablePath]
//   - [IVMUProcessObjectGraph.BinaryImagesDescription]
//   - [IVMUProcessObjectGraph.Hash]
//   - [IVMUProcessObjectGraph.Superclass]
//   - [IVMUProcessObjectGraph.Description]
//   - [IVMUProcessObjectGraph.DebugDescription]
type IVMUProcessObjectGraph interface {
	IVMUObjectGraph

	// Topic: Methods

	CopyUserMarked() unsafe.Pointer
	VmuVMRegionForAddress(address uint64) objectivec.IObject
	VmuVMRegionForNode(node uint32) objectivec.IObject
	ShortLabelForNode(node uint32) objectivec.IObject
	SetThreadNameForRange(name objectivec.IObject, range_ unsafe.Pointer)
	_reorderLabelsWithNodeNameMap(map_ *uint32)
	ResymbolicateNonObjectsUsingStackBacktrace()
	LabelForNode(node uint32) objectivec.IObject
	AutoreleasePoolOffsets() unsafe.Pointer
	_generateSymbolStoreFromExistingGraph()
	ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError(path objectivec.IObject, names objectivec.IObject, all bool, progress objectivec.IObject, info bool) (bool, error)
	ReferenceDescriptionWithSourceNodeDestinationNodeAlignmentSpacing(description unsafe.Pointer, node uint32, node2 uint32, spacing uint32) objectivec.IObject
	MarkLeafNodes(nodes unsafe.Pointer)
	MarkReachableNodesFromRootsInMapOptions(roots unsafe.Pointer, map_ unsafe.Pointer, options uint32)
	SampleBacktracesString() objectivec.IObject
	BinarySectionNameForAddress(address uint64) objectivec.IObject
	RegionSymbolNameForAddress(address uint64) objectivec.IObject
	ResymbolicatePrivateMaps()
	WithContentForNodeBlock(node uint32, block unsafe.Pointer)
	ThreadNameForAddress(address uint64) objectivec.IObject
	NodeIsAutoreleasePoolContentPage(page uint32) bool
	RemoveWeakEdges()
	RangeForSymbolNameInRegion(name objectivec.IObject, region objectivec.IObject) unsafe.Pointer
	BinarySectionRangeContainingAddress(address uint64) unsafe.Pointer
	NodeOffsetDescriptionWithSourceNodeDestinationNode(description unsafe.Pointer, node uint32, node2 uint32) objectivec.IObject
	MarkReachableNodesFromRootsInMap(roots unsafe.Pointer, map_ unsafe.Pointer)
	_deriveObjcClassStructureRanges()
	HasLabelsForNodes() bool
	NodeDescriptionWithOffsetShowLabel(description uint32, offset uint64, label bool) objectivec.IObject
	MarkRootNodes(nodes unsafe.Pointer)
	_descriptionForRegionAddressWithOffsetShowSegment(address uint64, offset uint64, segment bool) objectivec.IObject
	EnumerateRegionsWithBlock(block unsafe.Pointer) uint32
	SetBinarySectionNameForRange(name objectivec.IObject, range_ unsafe.Pointer)
	_detailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing(description unsafe.Pointer, node uint32, node2 uint32, spacing uint32) objectivec.IObject
	NodeReferencedFromDataRegionByGlobalSymbol(region objectivec.IObject, symbol objectivec.IObject) uint32
	NodeDescription(description uint32) objectivec.IObject
	SetLabelForNode(label objectivec.IObject, node uint32)
	EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock(region objectivec.IObject, symbol objectivec.IObject, block unsafe.Pointer) uint32
	NodeDetailIsAutoreleasePoolContentPage(page unsafe.Pointer) bool
	NodeDescriptionWithOffset(description uint32, offset uint64) objectivec.IObject
	ThreadNameForThreadPort(port uint32) objectivec.IObject
	LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64
	LeakedNodesGraph() objectivec.IObject
	SetThreadNameForThreadPort(name objectivec.IObject, port uint32)
	RegionSymbolRangeContainingAddress(address uint64) unsafe.Pointer
	ZoneNameForIndex(index uint32) objectivec.IObject
	SetRegionSymbolNameForRange(name objectivec.IObject, range_ unsafe.Pointer)
	NodeDescriptionWithDestinationNodeReferenceInfo(description uint32, node uint32, info unsafe.Pointer) objectivec.IObject
	RefineEdgesWithOptionsMarkingInvalid(edges uint32, options uint32, invalid unsafe.Pointer)
	ShortNodeDescription(description uint32) objectivec.IObject
	RefineTypesWithOverlay(overlay objectivec.IObject)
	ParseAddressesFromNodeLabelsIntoSymbolStore()
	ParseMacOSArchitectureFromProcessDescription() unsafe.Pointer
	SetUserMarked(marked unsafe.Pointer)
	InitWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets(pid int, nodes *uintptr, count uint32, names objectivec.IObject, map_ objectivec.IObject, regions objectivec.IObject, offsets objectivec.IObject, marked unsafe.Pointer, offsets2 *uintptr) VMUProcessObjectGraph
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
	SymbolStore() IVMUSymbolStore
	SetSymbolStore(value IVMUSymbolStore)
	DyldSharedCacheRange() unsafe.Pointer
	SetDyldSharedCacheRange(value unsafe.Pointer)
	ShowsPhysFootprint() bool
	SetShowsPhysFootprint(value bool)
	DidPhysFootprintDirtyAccounting() bool
	SetDidPhysFootprintDirtyAccounting(value bool)
	Scanner() IVMUTaskMemoryScanner
	SetScanner(value IVMUTaskMemoryScanner)
	DebugTimer() IVMUDebugTimer
	SetDebugTimer(value IVMUDebugTimer)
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
	NodeLabels() IVMUNodeToStringMap
	Pid() int
	Is64bit() bool
	VmPageSize() uint32
	KernelPageSize() uint32
	RealizedClasses() IVMUClassInfoMap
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
func (v VMUProcessObjectGraph) Init() VMUProcessObjectGraph {
	rv := objc.SendIfResponds[VMUProcessObjectGraph](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUProcessObjectGraph) Autorelease() VMUProcessObjectGraph {
	rv := objc.SendIfResponds[VMUProcessObjectGraph](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUProcessObjectGraph creates a new VMUProcessObjectGraph instance.
func NewVMUProcessObjectGraph() VMUProcessObjectGraph {
	class := getVMUProcessObjectGraphClass()
	rv := objc.SendIfResponds[VMUProcessObjectGraph](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUProcessObjectGraphWithArchivedVersionOptionsDiskLogsError(archived objectivec.IObject, version int64, options uint64, logs objectivec.IObject) (VMUProcessObjectGraph, error) {
	var errorPtr objc.ID
	instance := getVMUProcessObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:"), archived, version, options, logs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUProcessObjectGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUProcessObjectGraph{}, objc.ErrInitFailed
	}
	return VMUProcessObjectGraphFromID(rv), nil
}

func NewVMUProcessObjectGraphWithNodeCountNodeProvider(count uint32, provider unsafe.Pointer) VMUProcessObjectGraph {
	instance := getVMUProcessObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodeCount:nodeProvider:"), count, provider)
	return VMUProcessObjectGraphFromID(rv)
}

func NewVMUProcessObjectGraphWithNodes(nodes uint32) VMUProcessObjectGraph {
	instance := getVMUProcessObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodes:"), nodes)
	return VMUProcessObjectGraphFromID(rv)
}

func NewVMUProcessObjectGraphWithNodesNoCopyNodeCount(copy_ *uintptr, count uint32) VMUProcessObjectGraph {
	instance := getVMUProcessObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodesNoCopy:nodeCount:"), copy_, count)
	return VMUProcessObjectGraphFromID(rv)
}

func NewVMUProcessObjectGraphWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets(pid int, nodes *uintptr, count uint32, names objectivec.IObject, map_ objectivec.IObject, regions objectivec.IObject, offsets objectivec.IObject, marked unsafe.Pointer, offsets2 *uintptr) VMUProcessObjectGraph {
	instance := getVMUProcessObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPid:nodes:nodeCount:zoneNames:classInfoMap:regions:pthreadOffsets:userMarked:autoreleasePoolOffsets:"), pid, nodes, count, names, map_, regions, offsets, marked, offsets2)
	return VMUProcessObjectGraphFromID(rv)
}

func NewVMUProcessObjectGraphWithPlistRepresentation(representation objectivec.IObject) VMUProcessObjectGraph {
	instance := getVMUProcessObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:"), representation)
	return VMUProcessObjectGraphFromID(rv)
}

func NewVMUProcessObjectGraphWithPlistRepresentationError(representation objectivec.IObject) (VMUProcessObjectGraph, error) {
	var errorPtr objc.ID
	instance := getVMUProcessObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:error:"), representation, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUProcessObjectGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUProcessObjectGraph{}, objc.ErrInitFailed
	}
	return VMUProcessObjectGraphFromID(rv), nil
}

func (v VMUProcessObjectGraph) CopyUserMarked() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("copyUserMarked"))
	return rv
}
func (v VMUProcessObjectGraph) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) VmuVMRegionForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuVMRegionForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) ShortLabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("shortLabelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) SetThreadNameForRange(name objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setThreadName:forRange:"), name, range_)
}
func (v VMUProcessObjectGraph) _reorderLabelsWithNodeNameMap(map_ *uint32) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_reorderLabelsWithNodeNameMap:"), unsafe.Pointer(map_))
}

// ReorderLabelsWithNodeNameMap is an exported wrapper for the private method _reorderLabelsWithNodeNameMap.
func (v VMUProcessObjectGraph) ReorderLabelsWithNodeNameMap(map_ *uint32) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_reorderLabelsWithNodeNameMap:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_reorderLabelsWithNodeNameMap:"}
		return err
	}
	v._reorderLabelsWithNodeNameMap(map_)
	return nil
}

// CanReorderLabelsWithNodeNameMap reports whether the receiver responds to the private selector _reorderLabelsWithNodeNameMap:.
func (v VMUProcessObjectGraph) CanReorderLabelsWithNodeNameMap() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_reorderLabelsWithNodeNameMap:"))
}
func (v VMUProcessObjectGraph) ResymbolicateNonObjectsUsingStackBacktrace() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("resymbolicateNonObjectsUsingStackBacktrace"))
}
func (v VMUProcessObjectGraph) LabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) AutoreleasePoolOffsets() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("autoreleasePoolOffsets"))
	return rv
}
func (v VMUProcessObjectGraph) _generateSymbolStoreFromExistingGraph() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_generateSymbolStoreFromExistingGraph"))
}

// GenerateSymbolStoreFromExistingGraph is an exported wrapper for the private method _generateSymbolStoreFromExistingGraph.
func (v VMUProcessObjectGraph) GenerateSymbolStoreFromExistingGraph() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_generateSymbolStoreFromExistingGraph")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_generateSymbolStoreFromExistingGraph"}
		return err
	}
	v._generateSymbolStoreFromExistingGraph()
	return nil
}

// CanGenerateSymbolStoreFromExistingGraph reports whether the receiver responds to the private selector _generateSymbolStoreFromExistingGraph.
func (v VMUProcessObjectGraph) CanGenerateSymbolStoreFromExistingGraph() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_generateSymbolStoreFromExistingGraph"))
}
func (v VMUProcessObjectGraph) ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError(path objectivec.IObject, names objectivec.IObject, all bool, progress objectivec.IObject, info bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("resymbolicateWithDsymPath:libraryNames:all:progress:showDebugInfo:error:"), path, names, all, progress, info, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("resymbolicateWithDsymPath:libraryNames:all:progress:showDebugInfo:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUProcessObjectGraph) ReferenceDescriptionWithSourceNodeDestinationNodeAlignmentSpacing(description unsafe.Pointer, node uint32, node2 uint32, spacing uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("referenceDescription:withSourceNode:destinationNode:alignmentSpacing:"), description, node, node2, spacing)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) MarkLeafNodes(nodes unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("markLeafNodes:"), nodes)
}
func (v VMUProcessObjectGraph) MarkReachableNodesFromRootsInMapOptions(roots unsafe.Pointer, map_ unsafe.Pointer, options uint32) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("markReachableNodesFromRoots:inMap:options:"), roots, map_, options)
}
func (v VMUProcessObjectGraph) SampleBacktracesString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sampleBacktracesString"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) BinarySectionNameForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binarySectionNameForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) RegionSymbolNameForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("regionSymbolNameForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) ResymbolicatePrivateMaps() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("resymbolicatePrivateMaps"))
}
func (v VMUProcessObjectGraph) WithContentForNodeBlock(node uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("withContentForNode:block:"), node, block)
}
func (v VMUProcessObjectGraph) ThreadNameForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("threadNameForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) NodeIsAutoreleasePoolContentPage(page uint32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("nodeIsAutoreleasePoolContentPage:"), page)
	return rv
}
func (v VMUProcessObjectGraph) RemoveWeakEdges() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("removeWeakEdges"))
}
func (v VMUProcessObjectGraph) RangeForSymbolNameInRegion(name objectivec.IObject, region objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("rangeForSymbolName:inRegion:"), name, region)
	return rv
}
func (v VMUProcessObjectGraph) BinarySectionRangeContainingAddress(address uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("binarySectionRangeContainingAddress:"), address)
	return rv
}
func (v VMUProcessObjectGraph) NodeOffsetDescriptionWithSourceNodeDestinationNode(description unsafe.Pointer, node uint32, node2 uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nodeOffsetDescription:withSourceNode:destinationNode:"), description, node, node2)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) MarkReachableNodesFromRootsInMap(roots unsafe.Pointer, map_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("markReachableNodesFromRoots:inMap:"), roots, map_)
}
func (v VMUProcessObjectGraph) _deriveObjcClassStructureRanges() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_deriveObjcClassStructureRanges"))
}

// DeriveObjcClassStructureRanges is an exported wrapper for the private method _deriveObjcClassStructureRanges.
func (v VMUProcessObjectGraph) DeriveObjcClassStructureRanges() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_deriveObjcClassStructureRanges")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_deriveObjcClassStructureRanges"}
		return err
	}
	v._deriveObjcClassStructureRanges()
	return nil
}

// CanDeriveObjcClassStructureRanges reports whether the receiver responds to the private selector _deriveObjcClassStructureRanges.
func (v VMUProcessObjectGraph) CanDeriveObjcClassStructureRanges() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_deriveObjcClassStructureRanges"))
}
func (v VMUProcessObjectGraph) HasLabelsForNodes() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasLabelsForNodes"))
	return rv
}
func (v VMUProcessObjectGraph) NodeDescriptionWithOffsetShowLabel(description uint32, offset uint64, label bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nodeDescription:withOffset:showLabel:"), description, offset, label)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) MarkRootNodes(nodes unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("markRootNodes:"), nodes)
}
func (v VMUProcessObjectGraph) _descriptionForRegionAddressWithOffsetShowSegment(address uint64, offset uint64, segment bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_descriptionForRegionAddress:withOffset:showSegment:"), address, offset, segment)
	return objectivec.Object{ID: rv}
}

// DescriptionForRegionAddressWithOffsetShowSegment is an exported wrapper for the private method _descriptionForRegionAddressWithOffsetShowSegment.
func (v VMUProcessObjectGraph) DescriptionForRegionAddressWithOffsetShowSegment(address uint64, offset uint64, segment bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_descriptionForRegionAddress:withOffset:showSegment:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_descriptionForRegionAddress:withOffset:showSegment:"}
		return nil, err
	}
	return v._descriptionForRegionAddressWithOffsetShowSegment(address, offset, segment), nil
}

// CanDescriptionForRegionAddressWithOffsetShowSegment reports whether the receiver responds to the private selector _descriptionForRegionAddress:withOffset:showSegment:.
func (v VMUProcessObjectGraph) CanDescriptionForRegionAddressWithOffsetShowSegment() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_descriptionForRegionAddress:withOffset:showSegment:"))
}
func (v VMUProcessObjectGraph) EnumerateRegionsWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateRegionsWithBlock:"), block)
	return rv
}
func (v VMUProcessObjectGraph) SetBinarySectionNameForRange(name objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setBinarySectionName:forRange:"), name, range_)
}
func (v VMUProcessObjectGraph) _detailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing(description unsafe.Pointer, node uint32, node2 uint32, spacing uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_detailedNodeOffsetDescription:withSourceNode:destinationNode:alignmentSpacing:"), description, node, node2, spacing)
	return objectivec.Object{ID: rv}
}

// DetailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing is an exported wrapper for the private method _detailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing.
func (v VMUProcessObjectGraph) DetailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing(description unsafe.Pointer, node uint32, node2 uint32, spacing uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_detailedNodeOffsetDescription:withSourceNode:destinationNode:alignmentSpacing:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_detailedNodeOffsetDescription:withSourceNode:destinationNode:alignmentSpacing:"}
		return nil, err
	}
	return v._detailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing(description, node, node2, spacing), nil
}

// CanDetailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing reports whether the receiver responds to the private selector _detailedNodeOffsetDescription:withSourceNode:destinationNode:alignmentSpacing:.
func (v VMUProcessObjectGraph) CanDetailedNodeOffsetDescriptionWithSourceNodeDestinationNodeAlignmentSpacing() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_detailedNodeOffsetDescription:withSourceNode:destinationNode:alignmentSpacing:"))
}
func (v VMUProcessObjectGraph) NodeReferencedFromDataRegionByGlobalSymbol(region objectivec.IObject, symbol objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeReferencedFromDataRegion:byGlobalSymbol:"), region, symbol)
	return rv
}
func (v VMUProcessObjectGraph) NodeDescription(description uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nodeDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) SetLabelForNode(label objectivec.IObject, node uint32) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setLabel:forNode:"), label, node)
}
func (v VMUProcessObjectGraph) EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock(region objectivec.IObject, symbol objectivec.IObject, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateReferencesFromDataRegion:atGlobalSymbol:withBlock:"), region, symbol, block)
	return rv
}
func (v VMUProcessObjectGraph) NodeDetailIsAutoreleasePoolContentPage(page unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("nodeDetailIsAutoreleasePoolContentPage:"), page)
	return rv
}
func (v VMUProcessObjectGraph) NodeDescriptionWithOffset(description uint32, offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nodeDescription:withOffset:"), description, offset)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) ThreadNameForThreadPort(port uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("threadNameForThreadPort:"), port)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("ledgerValueForKey:keyExists:"), key, exists)
	return rv
}
func (v VMUProcessObjectGraph) LeakedNodesGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("leakedNodesGraph"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) SetThreadNameForThreadPort(name objectivec.IObject, port uint32) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setThreadName:forThreadPort:"), name, port)
}
func (v VMUProcessObjectGraph) RegionSymbolRangeContainingAddress(address uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("regionSymbolRangeContainingAddress:"), address)
	return rv
}
func (v VMUProcessObjectGraph) ZoneNameForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("zoneNameForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) SetRegionSymbolNameForRange(name objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setRegionSymbolName:forRange:"), name, range_)
}
func (v VMUProcessObjectGraph) NodeDescriptionWithDestinationNodeReferenceInfo(description uint32, node uint32, info unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nodeDescription:withDestinationNode:referenceInfo:"), description, node, info)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) RefineEdgesWithOptionsMarkingInvalid(edges uint32, options uint32, invalid unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("refineEdges:withOptions:markingInvalid:"), edges, options, invalid)
}
func (v VMUProcessObjectGraph) ShortNodeDescription(description uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("shortNodeDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) RefineTypesWithOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("refineTypesWithOverlay:"), overlay)
}
func (v VMUProcessObjectGraph) ParseAddressesFromNodeLabelsIntoSymbolStore() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("parseAddressesFromNodeLabelsIntoSymbolStore"))
}
func (v VMUProcessObjectGraph) ParseMacOSArchitectureFromProcessDescription() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("parseMacOSArchitectureFromProcessDescription"))
	return rv
}
func (v VMUProcessObjectGraph) SetUserMarked(marked unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setUserMarked:"), marked)
}
func (v VMUProcessObjectGraph) InitWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets(pid int, nodes *uintptr, count uint32, names objectivec.IObject, map_ objectivec.IObject, regions objectivec.IObject, offsets objectivec.IObject, marked unsafe.Pointer, offsets2 *uintptr) VMUProcessObjectGraph {
	rv := objc.SendIfResponds[VMUProcessObjectGraph](v.ID, objc.Sel("initWithPid:nodes:nodeCount:zoneNames:classInfoMap:regions:pthreadOffsets:userMarked:autoreleasePoolOffsets:"), pid, nodes, count, names, map_, regions, offsets, marked, offsets2)
	return rv
}

func (_VMUProcessObjectGraphClass VMUProcessObjectGraphClass) CreateWithTaskError(task uint32) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](objc.ID(_VMUProcessObjectGraphClass.class), objc.Sel("createWithTask:error:"), task, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

func (v VMUProcessObjectGraph) SnapshotDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("snapshotDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (v VMUProcessObjectGraph) SetSnapshotDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSnapshotDate:"), value)
}
func (v VMUProcessObjectGraph) SnapshotMachTime() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("snapshotMachTime"))
	return rv
}
func (v VMUProcessObjectGraph) SetSnapshotMachTime(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSnapshotMachTime:"), value)
}
func (v VMUProcessObjectGraph) PhysicalFootprint() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("physicalFootprint"))
	return rv
}
func (v VMUProcessObjectGraph) SetPhysicalFootprint(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setPhysicalFootprint:"), value)
}
func (v VMUProcessObjectGraph) PhysicalFootprintPeak() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("physicalFootprintPeak"))
	return rv
}
func (v VMUProcessObjectGraph) SetPhysicalFootprintPeak(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setPhysicalFootprintPeak:"), value)
}
func (v VMUProcessObjectGraph) Ledger() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("ledger"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (v VMUProcessObjectGraph) SetLedger(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setLedger:"), value)
}
func (v VMUProcessObjectGraph) IdleExitStatus() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("idleExitStatus"))
	return rv
}
func (v VMUProcessObjectGraph) SetIdleExitStatus(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setIdleExitStatus:"), value)
}
func (v VMUProcessObjectGraph) SrcAddressToExtraAutoreleaseCountDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("srcAddressToExtraAutoreleaseCountDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (v VMUProcessObjectGraph) SetSrcAddressToExtraAutoreleaseCountDict(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSrcAddressToExtraAutoreleaseCountDict:"), value)
}
func (v VMUProcessObjectGraph) IsTranslatedByRosetta() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isTranslatedByRosetta"))
	return rv
}
func (v VMUProcessObjectGraph) SetIsTranslatedByRosetta(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setIsTranslatedByRosetta:"), value)
}
func (v VMUProcessObjectGraph) Backtraces() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("backtraces"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (v VMUProcessObjectGraph) SetBacktraces(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setBacktraces:"), value)
}
func (v VMUProcessObjectGraph) SymbolStore() IVMUSymbolStore {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("symbolStore"))
	return VMUSymbolStoreFromID(objc.ID(rv))
}
func (v VMUProcessObjectGraph) SetSymbolStore(value IVMUSymbolStore) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSymbolStore:"), value)
}
func (v VMUProcessObjectGraph) DyldSharedCacheRange() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("dyldSharedCacheRange"))
	return rv
}
func (v VMUProcessObjectGraph) SetDyldSharedCacheRange(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDyldSharedCacheRange:"), value)
}
func (v VMUProcessObjectGraph) ShowsPhysFootprint() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showsPhysFootprint"))
	return rv
}
func (v VMUProcessObjectGraph) SetShowsPhysFootprint(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowsPhysFootprint:"), value)
}
func (v VMUProcessObjectGraph) DidPhysFootprintDirtyAccounting() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("didPhysFootprintDirtyAccounting"))
	return rv
}
func (v VMUProcessObjectGraph) SetDidPhysFootprintDirtyAccounting(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDidPhysFootprintDirtyAccounting:"), value)
}
func (v VMUProcessObjectGraph) Scanner() IVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("scanner"))
	return VMUTaskMemoryScannerFromID(objc.ID(rv))
}
func (v VMUProcessObjectGraph) SetScanner(value IVMUTaskMemoryScanner) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setScanner:"), value)
}
func (v VMUProcessObjectGraph) DebugTimer() IVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugTimer"))
	return VMUDebugTimerFromID(objc.ID(rv))
}
func (v VMUProcessObjectGraph) SetDebugTimer(value IVMUDebugTimer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDebugTimer:"), value)
}
func (v VMUProcessObjectGraph) StackLogReader() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("stackLogReader"))
	return rv
}
func (v VMUProcessObjectGraph) SetStackLogReader(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setStackLogReader:"), value)
}
func (v VMUProcessObjectGraph) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (v VMUProcessObjectGraph) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (v VMUProcessObjectGraph) ObjectContentLevel() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("objectContentLevel"))
	return rv
}
func (v VMUProcessObjectGraph) SetObjectContentLevel(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setObjectContentLevel:"), value)
}
func (v VMUProcessObjectGraph) ObjectContentLevelForNodeLabels() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("objectContentLevelForNodeLabels"))
	return rv
}
func (v VMUProcessObjectGraph) SetObjectContentLevelForNodeLabels(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setObjectContentLevelForNodeLabels:"), value)
}
func (v VMUProcessObjectGraph) SerializationOptions() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("serializationOptions"))
	return rv
}
func (v VMUProcessObjectGraph) SetSerializationOptions(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSerializationOptions:"), value)
}
func (v VMUProcessObjectGraph) NodeLabels() IVMUNodeToStringMap {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nodeLabels"))
	return VMUNodeToStringMapFromID(objc.ID(rv))
}
func (v VMUProcessObjectGraph) Pid() int {
	rv := objc.SendIfResponds[int](v.ID, objc.Sel("pid"))
	return rv
}
func (v VMUProcessObjectGraph) Is64bit() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("is64bit"))
	return rv
}
func (v VMUProcessObjectGraph) VmPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("vmPageSize"))
	return rv
}
func (v VMUProcessObjectGraph) KernelPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("kernelPageSize"))
	return rv
}
func (v VMUProcessObjectGraph) RealizedClasses() IVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("realizedClasses"))
	return VMUClassInfoMapFromID(objc.ID(rv))
}
func (v VMUProcessObjectGraph) ZoneCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("zoneCount"))
	return rv
}
func (v VMUProcessObjectGraph) RegionCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("regionCount"))
	return rv
}
func (v VMUProcessObjectGraph) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUProcessObjectGraph) ProcessDescriptionString() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processDescriptionString"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUProcessObjectGraph) ExecutablePath() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("executablePath"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUProcessObjectGraph) BinaryImagesDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binaryImagesDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUProcessObjectGraph) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}
func (v VMUProcessObjectGraph) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](v.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (v VMUProcessObjectGraph) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUProcessObjectGraph) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
