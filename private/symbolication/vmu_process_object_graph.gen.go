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
//   - [VMUProcessObjectGraph._deriveObjcClassStructureRanges]
//   - [VMUProcessObjectGraph._descriptionForRegionAddressWithOffsetShowSegment]
//   - [VMUProcessObjectGraph._generateSymbolStoreFromExistingGraph]
//   - [VMUProcessObjectGraph._reorderLabelsWithNodeNameMap]
//   - [VMUProcessObjectGraph.Backtraces]
//   - [VMUProcessObjectGraph.SetBacktraces]
//   - [VMUProcessObjectGraph.BinaryImagesDescription]
//   - [VMUProcessObjectGraph.BinarySectionNameForAddress]
//   - [VMUProcessObjectGraph.BinarySectionRangeContainingAddress]
//   - [VMUProcessObjectGraph.CopyUserMarked]
//   - [VMUProcessObjectGraph.DebugTimer]
//   - [VMUProcessObjectGraph.SetDebugTimer]
//   - [VMUProcessObjectGraph.DidPhysFootprintDirtyAccounting]
//   - [VMUProcessObjectGraph.SetDidPhysFootprintDirtyAccounting]
//   - [VMUProcessObjectGraph.DyldSharedCacheRange]
//   - [VMUProcessObjectGraph.SetDyldSharedCacheRange]
//   - [VMUProcessObjectGraph.EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock]
//   - [VMUProcessObjectGraph.EnumerateRegionsWithBlock]
//   - [VMUProcessObjectGraph.ExecutablePath]
//   - [VMUProcessObjectGraph.HasLabelsForNodes]
//   - [VMUProcessObjectGraph.HasRootsPresent]
//   - [VMUProcessObjectGraph.SetHasRootsPresent]
//   - [VMUProcessObjectGraph.IdleExitStatus]
//   - [VMUProcessObjectGraph.SetIdleExitStatus]
//   - [VMUProcessObjectGraph.Is64bit]
//   - [VMUProcessObjectGraph.IsTranslatedByRosetta]
//   - [VMUProcessObjectGraph.SetIsTranslatedByRosetta]
//   - [VMUProcessObjectGraph.KernelPageSize]
//   - [VMUProcessObjectGraph.LabelForNode]
//   - [VMUProcessObjectGraph.LeakedNodesGraph]
//   - [VMUProcessObjectGraph.Ledger]
//   - [VMUProcessObjectGraph.SetLedger]
//   - [VMUProcessObjectGraph.LedgerValueForKeyKeyExists]
//   - [VMUProcessObjectGraph.MarkLeafNodes]
//   - [VMUProcessObjectGraph.MarkReachableNodesFromRootsInMap]
//   - [VMUProcessObjectGraph.MarkReachableNodesFromRootsInMapOptions]
//   - [VMUProcessObjectGraph.MarkRootNodes]
//   - [VMUProcessObjectGraph.NodeDescription]
//   - [VMUProcessObjectGraph.NodeDescriptionWithOffset]
//   - [VMUProcessObjectGraph.NodeDescriptionWithOffsetShowLabel]
//   - [VMUProcessObjectGraph.NodeIsAutoreleasePoolContentPage]
//   - [VMUProcessObjectGraph.NodeLabels]
//   - [VMUProcessObjectGraph.NodeReferencedFromDataRegionByGlobalSymbol]
//   - [VMUProcessObjectGraph.ObjectContentLevel]
//   - [VMUProcessObjectGraph.SetObjectContentLevel]
//   - [VMUProcessObjectGraph.ObjectContentLevelForNodeLabels]
//   - [VMUProcessObjectGraph.SetObjectContentLevelForNodeLabels]
//   - [VMUProcessObjectGraph.ParseAddressesFromNodeLabelsIntoSymbolStore]
//   - [VMUProcessObjectGraph.ParseMacOSArchitectureFromProcessDescription]
//   - [VMUProcessObjectGraph.PhysicalFootprint]
//   - [VMUProcessObjectGraph.SetPhysicalFootprint]
//   - [VMUProcessObjectGraph.PhysicalFootprintPeak]
//   - [VMUProcessObjectGraph.SetPhysicalFootprintPeak]
//   - [VMUProcessObjectGraph.Pid]
//   - [VMUProcessObjectGraph.ProcessDescriptionString]
//   - [VMUProcessObjectGraph.ProcessName]
//   - [VMUProcessObjectGraph.RangeForSymbolNameInRegion]
//   - [VMUProcessObjectGraph.RealizedClasses]
//   - [VMUProcessObjectGraph.RefineEdgesWithOptionsMarkingInvalid]
//   - [VMUProcessObjectGraph.RefineTypesWithOverlay]
//   - [VMUProcessObjectGraph.RegionCount]
//   - [VMUProcessObjectGraph.RegionSymbolNameForAddress]
//   - [VMUProcessObjectGraph.RegionSymbolRangeContainingAddress]
//   - [VMUProcessObjectGraph.RemoveWeakEdges]
//   - [VMUProcessObjectGraph.ResymbolicateNonObjectsUsingStackBacktrace]
//   - [VMUProcessObjectGraph.ResymbolicatePrivateMaps]
//   - [VMUProcessObjectGraph.ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError]
//   - [VMUProcessObjectGraph.SampleBacktracesString]
//   - [VMUProcessObjectGraph.Scanner]
//   - [VMUProcessObjectGraph.SetScanner]
//   - [VMUProcessObjectGraph.SerializationOptions]
//   - [VMUProcessObjectGraph.SetSerializationOptions]
//   - [VMUProcessObjectGraph.SetBinaryImagesDescription]
//   - [VMUProcessObjectGraph.SetBinarySectionNameForRange]
//   - [VMUProcessObjectGraph.SetLabelForNode]
//   - [VMUProcessObjectGraph.SetProcessDescriptionString]
//   - [VMUProcessObjectGraph.SetProcessName]
//   - [VMUProcessObjectGraph.SetRegionSymbolNameForRange]
//   - [VMUProcessObjectGraph.SetThreadNameForRange]
//   - [VMUProcessObjectGraph.SetThreadNameForThreadPort]
//   - [VMUProcessObjectGraph.SetUserMarked]
//   - [VMUProcessObjectGraph.ShortLabelForNode]
//   - [VMUProcessObjectGraph.ShortNodeDescription]
//   - [VMUProcessObjectGraph.ShowRawClassNames]
//   - [VMUProcessObjectGraph.SetShowRawClassNames]
//   - [VMUProcessObjectGraph.ShowsPhysFootprint]
//   - [VMUProcessObjectGraph.SetShowsPhysFootprint]
//   - [VMUProcessObjectGraph.SnapshotDate]
//   - [VMUProcessObjectGraph.SetSnapshotDate]
//   - [VMUProcessObjectGraph.SnapshotMachTime]
//   - [VMUProcessObjectGraph.SetSnapshotMachTime]
//   - [VMUProcessObjectGraph.SrcAddressToExtraAutoreleaseCountDict]
//   - [VMUProcessObjectGraph.SetSrcAddressToExtraAutoreleaseCountDict]
//   - [VMUProcessObjectGraph.StackLogReader]
//   - [VMUProcessObjectGraph.SetStackLogReader]
//   - [VMUProcessObjectGraph.SymbolStore]
//   - [VMUProcessObjectGraph.SetSymbolStore]
//   - [VMUProcessObjectGraph.ThreadCount]
//   - [VMUProcessObjectGraph.ThreadNameForAddress]
//   - [VMUProcessObjectGraph.ThreadNameForThreadPort]
//   - [VMUProcessObjectGraph.VmPageSize]
//   - [VMUProcessObjectGraph.VmuVMRegionForAddress]
//   - [VMUProcessObjectGraph.VmuVMRegionForNode]
//   - [VMUProcessObjectGraph.WithContentForNodeBlock]
//   - [VMUProcessObjectGraph.ZoneCount]
//   - [VMUProcessObjectGraph.ZoneNameForIndex]
//   - [VMUProcessObjectGraph.InitWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets]
//   - [VMUProcessObjectGraph.DebugDescription]
//   - [VMUProcessObjectGraph.Description]
//   - [VMUProcessObjectGraph.Hash]
//   - [VMUProcessObjectGraph.Superclass]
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
//   - [IVMUProcessObjectGraph._deriveObjcClassStructureRanges]
//   - [IVMUProcessObjectGraph._descriptionForRegionAddressWithOffsetShowSegment]
//   - [IVMUProcessObjectGraph._generateSymbolStoreFromExistingGraph]
//   - [IVMUProcessObjectGraph._reorderLabelsWithNodeNameMap]
//   - [IVMUProcessObjectGraph.Backtraces]
//   - [IVMUProcessObjectGraph.SetBacktraces]
//   - [IVMUProcessObjectGraph.BinaryImagesDescription]
//   - [IVMUProcessObjectGraph.BinarySectionNameForAddress]
//   - [IVMUProcessObjectGraph.BinarySectionRangeContainingAddress]
//   - [IVMUProcessObjectGraph.CopyUserMarked]
//   - [IVMUProcessObjectGraph.DebugTimer]
//   - [IVMUProcessObjectGraph.SetDebugTimer]
//   - [IVMUProcessObjectGraph.DidPhysFootprintDirtyAccounting]
//   - [IVMUProcessObjectGraph.SetDidPhysFootprintDirtyAccounting]
//   - [IVMUProcessObjectGraph.DyldSharedCacheRange]
//   - [IVMUProcessObjectGraph.SetDyldSharedCacheRange]
//   - [IVMUProcessObjectGraph.EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock]
//   - [IVMUProcessObjectGraph.EnumerateRegionsWithBlock]
//   - [IVMUProcessObjectGraph.ExecutablePath]
//   - [IVMUProcessObjectGraph.HasLabelsForNodes]
//   - [IVMUProcessObjectGraph.HasRootsPresent]
//   - [IVMUProcessObjectGraph.SetHasRootsPresent]
//   - [IVMUProcessObjectGraph.IdleExitStatus]
//   - [IVMUProcessObjectGraph.SetIdleExitStatus]
//   - [IVMUProcessObjectGraph.Is64bit]
//   - [IVMUProcessObjectGraph.IsTranslatedByRosetta]
//   - [IVMUProcessObjectGraph.SetIsTranslatedByRosetta]
//   - [IVMUProcessObjectGraph.KernelPageSize]
//   - [IVMUProcessObjectGraph.LabelForNode]
//   - [IVMUProcessObjectGraph.LeakedNodesGraph]
//   - [IVMUProcessObjectGraph.Ledger]
//   - [IVMUProcessObjectGraph.SetLedger]
//   - [IVMUProcessObjectGraph.LedgerValueForKeyKeyExists]
//   - [IVMUProcessObjectGraph.MarkLeafNodes]
//   - [IVMUProcessObjectGraph.MarkReachableNodesFromRootsInMap]
//   - [IVMUProcessObjectGraph.MarkReachableNodesFromRootsInMapOptions]
//   - [IVMUProcessObjectGraph.MarkRootNodes]
//   - [IVMUProcessObjectGraph.NodeDescription]
//   - [IVMUProcessObjectGraph.NodeDescriptionWithOffset]
//   - [IVMUProcessObjectGraph.NodeDescriptionWithOffsetShowLabel]
//   - [IVMUProcessObjectGraph.NodeIsAutoreleasePoolContentPage]
//   - [IVMUProcessObjectGraph.NodeLabels]
//   - [IVMUProcessObjectGraph.NodeReferencedFromDataRegionByGlobalSymbol]
//   - [IVMUProcessObjectGraph.ObjectContentLevel]
//   - [IVMUProcessObjectGraph.SetObjectContentLevel]
//   - [IVMUProcessObjectGraph.ObjectContentLevelForNodeLabels]
//   - [IVMUProcessObjectGraph.SetObjectContentLevelForNodeLabels]
//   - [IVMUProcessObjectGraph.ParseAddressesFromNodeLabelsIntoSymbolStore]
//   - [IVMUProcessObjectGraph.ParseMacOSArchitectureFromProcessDescription]
//   - [IVMUProcessObjectGraph.PhysicalFootprint]
//   - [IVMUProcessObjectGraph.SetPhysicalFootprint]
//   - [IVMUProcessObjectGraph.PhysicalFootprintPeak]
//   - [IVMUProcessObjectGraph.SetPhysicalFootprintPeak]
//   - [IVMUProcessObjectGraph.Pid]
//   - [IVMUProcessObjectGraph.ProcessDescriptionString]
//   - [IVMUProcessObjectGraph.ProcessName]
//   - [IVMUProcessObjectGraph.RangeForSymbolNameInRegion]
//   - [IVMUProcessObjectGraph.RealizedClasses]
//   - [IVMUProcessObjectGraph.RefineEdgesWithOptionsMarkingInvalid]
//   - [IVMUProcessObjectGraph.RefineTypesWithOverlay]
//   - [IVMUProcessObjectGraph.RegionCount]
//   - [IVMUProcessObjectGraph.RegionSymbolNameForAddress]
//   - [IVMUProcessObjectGraph.RegionSymbolRangeContainingAddress]
//   - [IVMUProcessObjectGraph.RemoveWeakEdges]
//   - [IVMUProcessObjectGraph.ResymbolicateNonObjectsUsingStackBacktrace]
//   - [IVMUProcessObjectGraph.ResymbolicatePrivateMaps]
//   - [IVMUProcessObjectGraph.ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError]
//   - [IVMUProcessObjectGraph.SampleBacktracesString]
//   - [IVMUProcessObjectGraph.Scanner]
//   - [IVMUProcessObjectGraph.SetScanner]
//   - [IVMUProcessObjectGraph.SerializationOptions]
//   - [IVMUProcessObjectGraph.SetSerializationOptions]
//   - [IVMUProcessObjectGraph.SetBinaryImagesDescription]
//   - [IVMUProcessObjectGraph.SetBinarySectionNameForRange]
//   - [IVMUProcessObjectGraph.SetLabelForNode]
//   - [IVMUProcessObjectGraph.SetProcessDescriptionString]
//   - [IVMUProcessObjectGraph.SetProcessName]
//   - [IVMUProcessObjectGraph.SetRegionSymbolNameForRange]
//   - [IVMUProcessObjectGraph.SetThreadNameForRange]
//   - [IVMUProcessObjectGraph.SetThreadNameForThreadPort]
//   - [IVMUProcessObjectGraph.SetUserMarked]
//   - [IVMUProcessObjectGraph.ShortLabelForNode]
//   - [IVMUProcessObjectGraph.ShortNodeDescription]
//   - [IVMUProcessObjectGraph.ShowRawClassNames]
//   - [IVMUProcessObjectGraph.SetShowRawClassNames]
//   - [IVMUProcessObjectGraph.ShowsPhysFootprint]
//   - [IVMUProcessObjectGraph.SetShowsPhysFootprint]
//   - [IVMUProcessObjectGraph.SnapshotDate]
//   - [IVMUProcessObjectGraph.SetSnapshotDate]
//   - [IVMUProcessObjectGraph.SnapshotMachTime]
//   - [IVMUProcessObjectGraph.SetSnapshotMachTime]
//   - [IVMUProcessObjectGraph.SrcAddressToExtraAutoreleaseCountDict]
//   - [IVMUProcessObjectGraph.SetSrcAddressToExtraAutoreleaseCountDict]
//   - [IVMUProcessObjectGraph.StackLogReader]
//   - [IVMUProcessObjectGraph.SetStackLogReader]
//   - [IVMUProcessObjectGraph.SymbolStore]
//   - [IVMUProcessObjectGraph.SetSymbolStore]
//   - [IVMUProcessObjectGraph.ThreadCount]
//   - [IVMUProcessObjectGraph.ThreadNameForAddress]
//   - [IVMUProcessObjectGraph.ThreadNameForThreadPort]
//   - [IVMUProcessObjectGraph.VmPageSize]
//   - [IVMUProcessObjectGraph.VmuVMRegionForAddress]
//   - [IVMUProcessObjectGraph.VmuVMRegionForNode]
//   - [IVMUProcessObjectGraph.WithContentForNodeBlock]
//   - [IVMUProcessObjectGraph.ZoneCount]
//   - [IVMUProcessObjectGraph.ZoneNameForIndex]
//   - [IVMUProcessObjectGraph.InitWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets]
//   - [IVMUProcessObjectGraph.DebugDescription]
//   - [IVMUProcessObjectGraph.Description]
//   - [IVMUProcessObjectGraph.Hash]
//   - [IVMUProcessObjectGraph.Superclass]
type IVMUProcessObjectGraph interface {
	IVMUObjectGraph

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
	DebugTimer() IVMUDebugTimer
	SetDebugTimer(value IVMUDebugTimer)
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
	NodeLabels() IVMUNodeToStringMap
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
	RealizedClasses() IVMUClassInfoMap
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
	Scanner() IVMUTaskMemoryScanner
	SetScanner(value IVMUTaskMemoryScanner)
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
	SymbolStore() IVMUSymbolStore
	SetSymbolStore(value IVMUSymbolStore)
	ThreadCount() uint32
	ThreadNameForAddress(address uint64) objectivec.IObject
	ThreadNameForThreadPort(port uint32) objectivec.IObject
	VmPageSize() uint32
	VmuVMRegionForAddress(address uint64) objectivec.IObject
	VmuVMRegionForNode(node uint32) objectivec.IObject
	WithContentForNodeBlock(node uint32, block VoidHandler)
	ZoneCount() uint32
	ZoneNameForIndex(index uint32) objectivec.IObject
	InitWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets(pid int32, nodes *VMUBlockNode, count uint32, names objectivec.IObject, map_ objectivec.IObject, regions objectivec.IObject, offsets objectivec.IObject, marked unsafe.Pointer, offsets2 *VMUAutoreleasePoolPageLayout) VMUProcessObjectGraph
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUProcessObjectGraph{}, &objc.UnrecognizedSelectorError{Selector: "initWithArchived:version:options:diskLogs:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:"), archived, version, options, logs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VMUProcessObjectGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUProcessObjectGraph{}, objc.ErrInitFailed
	}
	return VMUProcessObjectGraphFromID(rv), nil
}

func NewVMUProcessObjectGraphWithNodes(nodes uint32) VMUProcessObjectGraph {
	instance := getVMUProcessObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithNodes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUProcessObjectGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodes:"), nodes)
	return VMUProcessObjectGraphFromID(rv)
}

func NewVMUProcessObjectGraphWithNodesNoCopyNodeCount(copy_ *VMUBlockNode, count uint32) VMUProcessObjectGraph {
	instance := getVMUProcessObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithNodesNoCopy:nodeCount:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUProcessObjectGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodesNoCopy:nodeCount:"), unsafe.Pointer(copy_), count)
	return VMUProcessObjectGraphFromID(rv)
}

func NewVMUProcessObjectGraphWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets(pid int32, nodes *VMUBlockNode, count uint32, names objectivec.IObject, map_ objectivec.IObject, regions objectivec.IObject, offsets objectivec.IObject, marked unsafe.Pointer, offsets2 *VMUAutoreleasePoolPageLayout) VMUProcessObjectGraph {
	instance := getVMUProcessObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPid:nodes:nodeCount:zoneNames:classInfoMap:regions:pthreadOffsets:userMarked:autoreleasePoolOffsets:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUProcessObjectGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPid:nodes:nodeCount:zoneNames:classInfoMap:regions:pthreadOffsets:userMarked:autoreleasePoolOffsets:"), pid, unsafe.Pointer(nodes), count, names, map_, regions, offsets, marked, unsafe.Pointer(offsets2))
	return VMUProcessObjectGraphFromID(rv)
}

func NewVMUProcessObjectGraphWithPlistRepresentation(representation objectivec.IObject) VMUProcessObjectGraph {
	instance := getVMUProcessObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlistRepresentation:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUProcessObjectGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:"), representation)
	return VMUProcessObjectGraphFromID(rv)
}

func NewVMUProcessObjectGraphWithPlistRepresentationError(representation objectivec.IObject) (VMUProcessObjectGraph, error) {
	var errorPtr objc.ID
	instance := getVMUProcessObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlistRepresentation:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUProcessObjectGraph{}, &objc.UnrecognizedSelectorError{Selector: "initWithPlistRepresentation:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:error:"), representation, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VMUProcessObjectGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUProcessObjectGraph{}, objc.ErrInitFailed
	}
	return VMUProcessObjectGraphFromID(rv), nil
}

func (v VMUProcessObjectGraph) _deriveObjcClassStructureRanges() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_deriveObjcClassStructureRanges"))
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
func (v VMUProcessObjectGraph) _generateSymbolStoreFromExistingGraph() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_generateSymbolStoreFromExistingGraph"))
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
func (v VMUProcessObjectGraph) _reorderLabelsWithNodeNameMap(map_ *uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_reorderLabelsWithNodeNameMap:"), unsafe.Pointer(map_))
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
func (v VMUProcessObjectGraph) BinarySectionNameForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binarySectionNameForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) BinarySectionRangeContainingAddress(address uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](v.ID, objc.Sel("binarySectionRangeContainingAddress:"), address)
	return VMURange(rv)
}
func (v VMUProcessObjectGraph) CopyUserMarked() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("copyUserMarked"))
	return rv
}
func (v VMUProcessObjectGraph) EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock(region objectivec.IObject, symbol objectivec.IObject, block VoidHandler) uint32 {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateReferencesFromDataRegion:atGlobalSymbol:withBlock:"), region, symbol, _block2)
	return rv
}
func (v VMUProcessObjectGraph) EnumerateRegionsWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateRegionsWithBlock:"), _block0)
	return rv
}
func (v VMUProcessObjectGraph) HasLabelsForNodes() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasLabelsForNodes"))
	return rv
}
func (v VMUProcessObjectGraph) LabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) LeakedNodesGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("leakedNodesGraph"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) LedgerValueForKeyKeyExists(key objectivec.IObject, exists *bool) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("ledgerValueForKey:keyExists:"), key, exists)
	return rv
}
func (v VMUProcessObjectGraph) MarkLeafNodes(nodes unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("markLeafNodes:"), nodes)
}
func (v VMUProcessObjectGraph) MarkReachableNodesFromRootsInMap(roots unsafe.Pointer, map_ unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("markReachableNodesFromRoots:inMap:"), roots, map_)
}
func (v VMUProcessObjectGraph) MarkReachableNodesFromRootsInMapOptions(roots unsafe.Pointer, map_ unsafe.Pointer, options uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("markReachableNodesFromRoots:inMap:options:"), roots, map_, options)
}
func (v VMUProcessObjectGraph) MarkRootNodes(nodes unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("markRootNodes:"), nodes)
}
func (v VMUProcessObjectGraph) NodeDescription(description uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nodeDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) NodeDescriptionWithOffset(description uint32, offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nodeDescription:withOffset:"), description, offset)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) NodeDescriptionWithOffsetShowLabel(description uint32, offset uint64, label bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nodeDescription:withOffset:showLabel:"), description, offset, label)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) NodeIsAutoreleasePoolContentPage(page uint32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("nodeIsAutoreleasePoolContentPage:"), page)
	return rv
}
func (v VMUProcessObjectGraph) NodeReferencedFromDataRegionByGlobalSymbol(region objectivec.IObject, symbol objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeReferencedFromDataRegion:byGlobalSymbol:"), region, symbol)
	return rv
}
func (v VMUProcessObjectGraph) ParseAddressesFromNodeLabelsIntoSymbolStore() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("parseAddressesFromNodeLabelsIntoSymbolStore"))
}
func (v VMUProcessObjectGraph) ParseMacOSArchitectureFromProcessDescription() CSArchitecture {
	rv := objc.SendIfResponds[CSArchitecture](v.ID, objc.Sel("parseMacOSArchitectureFromProcessDescription"))
	return CSArchitecture(rv)
}
func (v VMUProcessObjectGraph) RangeForSymbolNameInRegion(name objectivec.IObject, region objectivec.IObject) VMURange {
	rv := objc.SendIfResponds[VMURange](v.ID, objc.Sel("rangeForSymbolName:inRegion:"), name, region)
	return VMURange(rv)
}
func (v VMUProcessObjectGraph) RefineEdgesWithOptionsMarkingInvalid(edges uint32, options uint32, invalid unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("refineEdges:withOptions:markingInvalid:"), edges, options, invalid)
}
func (v VMUProcessObjectGraph) RefineTypesWithOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("refineTypesWithOverlay:"), overlay)
}
func (v VMUProcessObjectGraph) RegionSymbolNameForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("regionSymbolNameForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) RegionSymbolRangeContainingAddress(address uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](v.ID, objc.Sel("regionSymbolRangeContainingAddress:"), address)
	return VMURange(rv)
}
func (v VMUProcessObjectGraph) RemoveWeakEdges() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("removeWeakEdges"))
}
func (v VMUProcessObjectGraph) ResymbolicateNonObjectsUsingStackBacktrace() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("resymbolicateNonObjectsUsingStackBacktrace"))
}
func (v VMUProcessObjectGraph) ResymbolicatePrivateMaps() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("resymbolicatePrivateMaps"))
}
func (v VMUProcessObjectGraph) ResymbolicateWithDsymPathLibraryNamesAllProgressShowDebugInfoError(path objectivec.IObject, names objectivec.IObject, all bool, progress objectivec.IObject, info bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("resymbolicateWithDsymPath:libraryNames:all:progress:showDebugInfo:error:"), path, names, all, progress, info, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("resymbolicateWithDsymPath:libraryNames:all:progress:showDebugInfo:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUProcessObjectGraph) SampleBacktracesString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sampleBacktracesString"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) SetBinaryImagesDescription(description objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setBinaryImagesDescription:"), description)
}
func (v VMUProcessObjectGraph) SetBinarySectionNameForRange(name objectivec.IObject, range_ VMURange) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setBinarySectionName:forRange:"), name, range_)
}
func (v VMUProcessObjectGraph) SetLabelForNode(label objectivec.IObject, node uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setLabel:forNode:"), label, node)
}
func (v VMUProcessObjectGraph) SetProcessDescriptionString(string_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setProcessDescriptionString:"), string_)
}
func (v VMUProcessObjectGraph) SetProcessName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setProcessName:"), name)
}
func (v VMUProcessObjectGraph) SetRegionSymbolNameForRange(name objectivec.IObject, range_ VMURange) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setRegionSymbolName:forRange:"), name, range_)
}
func (v VMUProcessObjectGraph) SetThreadNameForRange(name objectivec.IObject, range_ VMURange) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setThreadName:forRange:"), name, range_)
}
func (v VMUProcessObjectGraph) SetThreadNameForThreadPort(name objectivec.IObject, port uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setThreadName:forThreadPort:"), name, port)
}
func (v VMUProcessObjectGraph) SetUserMarked(marked unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setUserMarked:"), marked)
}
func (v VMUProcessObjectGraph) ShortLabelForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("shortLabelForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) ShortNodeDescription(description uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("shortNodeDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) ThreadNameForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("threadNameForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) ThreadNameForThreadPort(port uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("threadNameForThreadPort:"), port)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) VmuVMRegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuVMRegionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) VmuVMRegionForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuVMRegionForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) WithContentForNodeBlock(node uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("withContentForNode:block:"), node, _block1)
}
func (v VMUProcessObjectGraph) ZoneNameForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("zoneNameForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (v VMUProcessObjectGraph) InitWithPidNodesNodeCountZoneNamesClassInfoMapRegionsPthreadOffsetsUserMarkedAutoreleasePoolOffsets(pid int32, nodes *VMUBlockNode, count uint32, names objectivec.IObject, map_ objectivec.IObject, regions objectivec.IObject, offsets objectivec.IObject, marked unsafe.Pointer, offsets2 *VMUAutoreleasePoolPageLayout) VMUProcessObjectGraph {
	rv := objc.SendIfResponds[VMUProcessObjectGraph](v.ID, objc.Sel("initWithPid:nodes:nodeCount:zoneNames:classInfoMap:regions:pthreadOffsets:userMarked:autoreleasePoolOffsets:"), pid, unsafe.Pointer(nodes), count, names, map_, regions, offsets, marked, unsafe.Pointer(offsets2))
	return rv
}

func (_VMUProcessObjectGraphClass VMUProcessObjectGraphClass) CreateWithTaskError(task uint32) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUProcessObjectGraphClass.class), objc.Sel("createWithTask:error:"), task, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

func (v VMUProcessObjectGraph) Backtraces() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("backtraces"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (v VMUProcessObjectGraph) SetBacktraces(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setBacktraces:"), value)
}
func (v VMUProcessObjectGraph) BinaryImagesDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binaryImagesDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUProcessObjectGraph) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUProcessObjectGraph) DebugTimer() IVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugTimer"))
	return VMUDebugTimerFromID(objc.ID(rv))
}
func (v VMUProcessObjectGraph) SetDebugTimer(value IVMUDebugTimer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDebugTimer:"), value)
}
func (v VMUProcessObjectGraph) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUProcessObjectGraph) DidPhysFootprintDirtyAccounting() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("didPhysFootprintDirtyAccounting"))
	return rv
}
func (v VMUProcessObjectGraph) SetDidPhysFootprintDirtyAccounting(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDidPhysFootprintDirtyAccounting:"), value)
}
func (v VMUProcessObjectGraph) DyldSharedCacheRange() VMURange {
	rv := objc.SendIfResponds[VMURange](v.ID, objc.Sel("dyldSharedCacheRange"))
	return VMURange(rv)
}
func (v VMUProcessObjectGraph) SetDyldSharedCacheRange(value VMURange) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDyldSharedCacheRange:"), value)
}
func (v VMUProcessObjectGraph) ExecutablePath() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("executablePath"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUProcessObjectGraph) HasRootsPresent() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasRootsPresent"))
	return rv
}
func (v VMUProcessObjectGraph) SetHasRootsPresent(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setHasRootsPresent:"), value)
}
func (v VMUProcessObjectGraph) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}
func (v VMUProcessObjectGraph) IdleExitStatus() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("idleExitStatus"))
	return rv
}
func (v VMUProcessObjectGraph) SetIdleExitStatus(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setIdleExitStatus:"), value)
}
func (v VMUProcessObjectGraph) Is64bit() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("is64bit"))
	return rv
}
func (v VMUProcessObjectGraph) IsTranslatedByRosetta() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isTranslatedByRosetta"))
	return rv
}
func (v VMUProcessObjectGraph) SetIsTranslatedByRosetta(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setIsTranslatedByRosetta:"), value)
}
func (v VMUProcessObjectGraph) KernelPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("kernelPageSize"))
	return rv
}
func (v VMUProcessObjectGraph) Ledger() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("ledger"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (v VMUProcessObjectGraph) SetLedger(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setLedger:"), value)
}
func (v VMUProcessObjectGraph) NodeLabels() IVMUNodeToStringMap {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nodeLabels"))
	return VMUNodeToStringMapFromID(objc.ID(rv))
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
func (v VMUProcessObjectGraph) Pid() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("pid"))
	return rv
}
func (v VMUProcessObjectGraph) ProcessDescriptionString() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processDescriptionString"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUProcessObjectGraph) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUProcessObjectGraph) RealizedClasses() IVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("realizedClasses"))
	return VMUClassInfoMapFromID(objc.ID(rv))
}
func (v VMUProcessObjectGraph) RegionCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("regionCount"))
	return rv
}
func (v VMUProcessObjectGraph) Scanner() IVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("scanner"))
	return VMUTaskMemoryScannerFromID(objc.ID(rv))
}
func (v VMUProcessObjectGraph) SetScanner(value IVMUTaskMemoryScanner) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setScanner:"), value)
}
func (v VMUProcessObjectGraph) SerializationOptions() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("serializationOptions"))
	return rv
}
func (v VMUProcessObjectGraph) SetSerializationOptions(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSerializationOptions:"), value)
}
func (v VMUProcessObjectGraph) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (v VMUProcessObjectGraph) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (v VMUProcessObjectGraph) ShowsPhysFootprint() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showsPhysFootprint"))
	return rv
}
func (v VMUProcessObjectGraph) SetShowsPhysFootprint(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowsPhysFootprint:"), value)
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
func (v VMUProcessObjectGraph) SrcAddressToExtraAutoreleaseCountDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("srcAddressToExtraAutoreleaseCountDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (v VMUProcessObjectGraph) SetSrcAddressToExtraAutoreleaseCountDict(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSrcAddressToExtraAutoreleaseCountDict:"), value)
}
func (v VMUProcessObjectGraph) StackLogReader() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("stackLogReader"))
	return rv
}
func (v VMUProcessObjectGraph) SetStackLogReader(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setStackLogReader:"), value)
}
func (v VMUProcessObjectGraph) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}
func (v VMUProcessObjectGraph) SymbolStore() IVMUSymbolStore {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("symbolStore"))
	return VMUSymbolStoreFromID(objc.ID(rv))
}
func (v VMUProcessObjectGraph) SetSymbolStore(value IVMUSymbolStore) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSymbolStore:"), value)
}
func (v VMUProcessObjectGraph) ThreadCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("threadCount"))
	return rv
}
func (v VMUProcessObjectGraph) VmPageSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("vmPageSize"))
	return rv
}
func (v VMUProcessObjectGraph) ZoneCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("zoneCount"))
	return rv
}

// EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlockSync is a synchronous wrapper around [VMUProcessObjectGraph.EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUProcessObjectGraph) EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlockSync(ctx context.Context, region objectivec.IObject, symbol objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateReferencesFromDataRegionAtGlobalSymbolWithBlock(region, symbol, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateRegionsWithBlockSync is a synchronous wrapper around [VMUProcessObjectGraph.EnumerateRegionsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUProcessObjectGraph) EnumerateRegionsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateRegionsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// WithContentForNodeBlockSync is a synchronous wrapper around [VMUProcessObjectGraph.WithContentForNodeBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUProcessObjectGraph) WithContentForNodeBlockSync(ctx context.Context, node uint32) error {
	done := objcresult.New(func(*struct{}) {})
	v.WithContentForNodeBlock(node, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
