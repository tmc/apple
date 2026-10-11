// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUObjectGraph] class.
var (
	_DvtVMUObjectGraphClass     DvtVMUObjectGraphClass
	_DvtVMUObjectGraphClassOnce sync.Once
)

func getDvtVMUObjectGraphClass() DvtVMUObjectGraphClass {
	_DvtVMUObjectGraphClassOnce.Do(func() {
		_DvtVMUObjectGraphClass = DvtVMUObjectGraphClass{class: objc.GetClass("DVT_VMUObjectGraph")}
	})
	return _DvtVMUObjectGraphClass
}

// GetDvtVMUObjectGraphClass returns the class object for DVT_VMUObjectGraph.
func GetDvtVMUObjectGraphClass() DvtVMUObjectGraphClass {
	return getDvtVMUObjectGraphClass()
}

type DvtVMUObjectGraphClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUObjectGraphClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUObjectGraphClass) Alloc() DvtVMUObjectGraph {
	rv := objc.SendIfResponds[DvtVMUObjectGraph](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUObjectGraph.StronglyConnectedComponentSearchWithRecorder]
//   - [DvtVMUObjectGraph.SubgraphWithShortestPathsFromNodeToNodes]
//   - [DvtVMUObjectGraph.SubgraphWithUniquePathsFromNodeToNodes]
//   - [DvtVMUObjectGraph.IsGroupNode]
//   - [DvtVMUObjectGraph.IsRootNode]
//   - [DvtVMUObjectGraph.HasClassInfosDerivedFromStackBacktraces]
//   - [DvtVMUObjectGraph.InternalizeNodes]
//   - [DvtVMUObjectGraph._commonHighAddressBit]
//   - [DvtVMUObjectGraph.SetClassInfoIndexForNode]
//   - [DvtVMUObjectGraph.AddEdgeFromNodeSourceOffsetWithScanTypeToNodeDestinationOffset]
//   - [DvtVMUObjectGraph.ScanTypeOfReferenceWithName]
//   - [DvtVMUObjectGraph.NodeForAddress]
//   - [DvtVMUObjectGraph.EnumerateObjectsWithBlock]
//   - [DvtVMUObjectGraph.EnumerateObjectsOfGroupNodeWithBlock]
//   - [DvtVMUObjectGraph.EnumerateMarkedObjectsWithBlock]
//   - [DvtVMUObjectGraph.EnumerateReferencesWithBlock]
//   - [DvtVMUObjectGraph.EnumerateReferencesOfNodeWithBlock]
//   - [DvtVMUObjectGraph.NodeReferencedFromSourceNodeByIvarWithName]
//   - [DvtVMUObjectGraph.EnumerateObjectsContainedInCollectionWithBlock]
//   - [DvtVMUObjectGraph.NodeDetails]
//   - [DvtVMUObjectGraph.ReferenceInfoWithName]
//   - [DvtVMUObjectGraph._rawReferenceInfoWithName]
//   - [DvtVMUObjectGraph._modifyDerivativeGraphCount]
//   - [DvtVMUObjectGraph._refineTypesWithOverlay]
//   - [DvtVMUObjectGraph._compareWithGraphAndMarkOnMatch]
//   - [DvtVMUObjectGraph.CreateMapForMinusGraph]
//   - [DvtVMUObjectGraph.CreateMapForIntersectGraph]
//   - [DvtVMUObjectGraph.InitWithNodeCountNodeProvider]
//   - [DvtVMUObjectGraph.InitWithNodesNoCopyNodeCount]
//   - [DvtVMUObjectGraph.IndexedClassInfos]
//   - [DvtVMUObjectGraph.SetIndexedClassInfos]
type DvtVMUObjectGraph struct {
	DvtVMUDirectedGraph
}

// DvtVMUObjectGraphFromID constructs a [DvtVMUObjectGraph] from an objc.ID.
func DvtVMUObjectGraphFromID(id objc.ID) DvtVMUObjectGraph {
	return DvtVMUObjectGraph{DvtVMUDirectedGraph: DvtVMUDirectedGraphFromID(id)}
}

// DVT_VMUObjectGraphFromID is an alias for [DvtVMUObjectGraphFromID] for cross-framework compatibility.
func DVT_VMUObjectGraphFromID(id objc.ID) DvtVMUObjectGraph { return DvtVMUObjectGraphFromID(id) }

// Ensure DvtVMUObjectGraph implements IDvtVMUObjectGraph.
var _ IDvtVMUObjectGraph = DvtVMUObjectGraph{}

// An interface definition for the [DvtVMUObjectGraph] class.
//
// # Methods
//
//   - [IDvtVMUObjectGraph.StronglyConnectedComponentSearchWithRecorder]
//   - [IDvtVMUObjectGraph.SubgraphWithShortestPathsFromNodeToNodes]
//   - [IDvtVMUObjectGraph.SubgraphWithUniquePathsFromNodeToNodes]
//   - [IDvtVMUObjectGraph.IsGroupNode]
//   - [IDvtVMUObjectGraph.IsRootNode]
//   - [IDvtVMUObjectGraph.HasClassInfosDerivedFromStackBacktraces]
//   - [IDvtVMUObjectGraph.InternalizeNodes]
//   - [IDvtVMUObjectGraph._commonHighAddressBit]
//   - [IDvtVMUObjectGraph.SetClassInfoIndexForNode]
//   - [IDvtVMUObjectGraph.AddEdgeFromNodeSourceOffsetWithScanTypeToNodeDestinationOffset]
//   - [IDvtVMUObjectGraph.ScanTypeOfReferenceWithName]
//   - [IDvtVMUObjectGraph.NodeForAddress]
//   - [IDvtVMUObjectGraph.EnumerateObjectsWithBlock]
//   - [IDvtVMUObjectGraph.EnumerateObjectsOfGroupNodeWithBlock]
//   - [IDvtVMUObjectGraph.EnumerateMarkedObjectsWithBlock]
//   - [IDvtVMUObjectGraph.EnumerateReferencesWithBlock]
//   - [IDvtVMUObjectGraph.EnumerateReferencesOfNodeWithBlock]
//   - [IDvtVMUObjectGraph.NodeReferencedFromSourceNodeByIvarWithName]
//   - [IDvtVMUObjectGraph.EnumerateObjectsContainedInCollectionWithBlock]
//   - [IDvtVMUObjectGraph.NodeDetails]
//   - [IDvtVMUObjectGraph.ReferenceInfoWithName]
//   - [IDvtVMUObjectGraph._rawReferenceInfoWithName]
//   - [IDvtVMUObjectGraph._modifyDerivativeGraphCount]
//   - [IDvtVMUObjectGraph._refineTypesWithOverlay]
//   - [IDvtVMUObjectGraph._compareWithGraphAndMarkOnMatch]
//   - [IDvtVMUObjectGraph.CreateMapForMinusGraph]
//   - [IDvtVMUObjectGraph.CreateMapForIntersectGraph]
//   - [IDvtVMUObjectGraph.InitWithNodeCountNodeProvider]
//   - [IDvtVMUObjectGraph.InitWithNodesNoCopyNodeCount]
//   - [IDvtVMUObjectGraph.IndexedClassInfos]
//   - [IDvtVMUObjectGraph.SetIndexedClassInfos]
type IDvtVMUObjectGraph interface {
	IDvtVMUDirectedGraph

	// Topic: Methods

	StronglyConnectedComponentSearchWithRecorder(search uint32, recorder unsafe.Pointer)
	SubgraphWithShortestPathsFromNodeToNodes(node uint32, nodes unsafe.Pointer) objectivec.IObject
	SubgraphWithUniquePathsFromNodeToNodes(node uint32, nodes unsafe.Pointer) objectivec.IObject
	IsGroupNode(node uint32) bool
	IsRootNode(node uint32) bool
	HasClassInfosDerivedFromStackBacktraces() bool
	InternalizeNodes()
	_commonHighAddressBit() bool
	SetClassInfoIndexForNode(index uint32, node uint32)
	AddEdgeFromNodeSourceOffsetWithScanTypeToNodeDestinationOffset(node uint32, offset uint64, type_ uint32, node2 uint32, offset2 uint64) uint32
	ScanTypeOfReferenceWithName(name uint32) uint32
	NodeForAddress(address uint64) uint32
	EnumerateObjectsWithBlock(block unsafe.Pointer) uint32
	EnumerateObjectsOfGroupNodeWithBlock(node uint32, block unsafe.Pointer) uint32
	EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block unsafe.Pointer) uint32
	EnumerateReferencesWithBlock(block unsafe.Pointer) uint32
	EnumerateReferencesOfNodeWithBlock(node uint32, block unsafe.Pointer) uint32
	NodeReferencedFromSourceNodeByIvarWithName(node uint32, name objectivec.IObject) uint32
	EnumerateObjectsContainedInCollectionWithBlock(collection uint32, block unsafe.Pointer) uint32
	NodeDetails(details uint32) unsafe.Pointer
	ReferenceInfoWithName(name uint32) unsafe.Pointer
	_rawReferenceInfoWithName(name uint32) unsafe.Pointer
	_modifyDerivativeGraphCount(count int)
	_refineTypesWithOverlay(overlay objectivec.IObject)
	_compareWithGraphAndMarkOnMatch(graph objectivec.IObject, match bool) unsafe.Pointer
	CreateMapForMinusGraph(graph objectivec.IObject) unsafe.Pointer
	CreateMapForIntersectGraph(graph objectivec.IObject) unsafe.Pointer
	InitWithNodeCountNodeProvider(count uint32, provider unsafe.Pointer) DvtVMUObjectGraph
	InitWithNodesNoCopyNodeCount(copy_ *uintptr, count uint32) DvtVMUObjectGraph
	IndexedClassInfos() IDvtVMUClassInfoMap
	SetIndexedClassInfos(value IDvtVMUClassInfoMap)
}

// Init initializes the instance.
func (d DvtVMUObjectGraph) Init() DvtVMUObjectGraph {
	rv := objc.SendIfResponds[DvtVMUObjectGraph](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUObjectGraph) Autorelease() DvtVMUObjectGraph {
	rv := objc.SendIfResponds[DvtVMUObjectGraph](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUObjectGraph creates a new DvtVMUObjectGraph instance.
func NewDvtVMUObjectGraph() DvtVMUObjectGraph {
	class := getDvtVMUObjectGraphClass()
	rv := objc.SendIfResponds[DvtVMUObjectGraph](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUObjectGraphWithArchivedVersionOptionsDiskLogsError(archived objectivec.IObject, version int64, options uint64, logs objectivec.IObject) (DvtVMUObjectGraph, error) {
	var errorPtr objc.ID
	instance := getDvtVMUObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:"), archived, version, options, logs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DvtVMUObjectGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUObjectGraph{}, objc.ErrInitFailed
	}
	return DvtVMUObjectGraphFromID(rv), nil
}

func NewDVT_VMUObjectGraphWithNodeCountNodeProvider(count uint32, provider unsafe.Pointer) DvtVMUObjectGraph {
	instance := getDvtVMUObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodeCount:nodeProvider:"), count, provider)
	return DvtVMUObjectGraphFromID(rv)
}

func NewDVT_VMUObjectGraphWithNodes(nodes uint32) DvtVMUObjectGraph {
	instance := getDvtVMUObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodes:"), nodes)
	return DvtVMUObjectGraphFromID(rv)
}

func NewDVT_VMUObjectGraphWithNodesNoCopyNodeCount(copy_ *uintptr, count uint32) DvtVMUObjectGraph {
	instance := getDvtVMUObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodesNoCopy:nodeCount:"), copy_, count)
	return DvtVMUObjectGraphFromID(rv)
}

func NewDVT_VMUObjectGraphWithPlistRepresentation(representation objectivec.IObject) DvtVMUObjectGraph {
	instance := getDvtVMUObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:"), representation)
	return DvtVMUObjectGraphFromID(rv)
}

func NewDVT_VMUObjectGraphWithPlistRepresentationError(representation objectivec.IObject) (DvtVMUObjectGraph, error) {
	var errorPtr objc.ID
	instance := getDvtVMUObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:error:"), representation, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DvtVMUObjectGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUObjectGraph{}, objc.ErrInitFailed
	}
	return DvtVMUObjectGraphFromID(rv), nil
}

func (d DvtVMUObjectGraph) StronglyConnectedComponentSearchWithRecorder(search uint32, recorder unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stronglyConnectedComponentSearch:withRecorder:"), search, recorder)
}
func (d DvtVMUObjectGraph) SubgraphWithShortestPathsFromNodeToNodes(node uint32, nodes unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("subgraphWithShortestPathsFromNode:toNodes:"), node, nodes)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectGraph) SubgraphWithUniquePathsFromNodeToNodes(node uint32, nodes unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("subgraphWithUniquePathsFromNode:toNodes:"), node, nodes)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectGraph) IsGroupNode(node uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isGroupNode:"), node)
	return rv
}
func (d DvtVMUObjectGraph) IsRootNode(node uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isRootNode:"), node)
	return rv
}
func (d DvtVMUObjectGraph) HasClassInfosDerivedFromStackBacktraces() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasClassInfosDerivedFromStackBacktraces"))
	return rv
}
func (d DvtVMUObjectGraph) InternalizeNodes() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("internalizeNodes"))
}
func (d DvtVMUObjectGraph) _commonHighAddressBit() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_commonHighAddressBit"))
	return rv
}

// CommonHighAddressBit is an exported wrapper for the private method _commonHighAddressBit.
func (d DvtVMUObjectGraph) CommonHighAddressBit() (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_commonHighAddressBit")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_commonHighAddressBit"}
		return false, err
	}
	return d._commonHighAddressBit(), nil
}

// CanCommonHighAddressBit reports whether the receiver responds to the private selector _commonHighAddressBit.
func (d DvtVMUObjectGraph) CanCommonHighAddressBit() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_commonHighAddressBit"))
}
func (d DvtVMUObjectGraph) SetClassInfoIndexForNode(index uint32, node uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setClassInfoIndex:forNode:"), index, node)
}
func (d DvtVMUObjectGraph) AddEdgeFromNodeSourceOffsetWithScanTypeToNodeDestinationOffset(node uint32, offset uint64, type_ uint32, node2 uint32, offset2 uint64) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("addEdgeFromNode:sourceOffset:withScanType:toNode:destinationOffset:"), node, offset, type_, node2, offset2)
	return rv
}
func (d DvtVMUObjectGraph) ScanTypeOfReferenceWithName(name uint32) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("scanTypeOfReferenceWithName:"), name)
	return rv
}
func (d DvtVMUObjectGraph) NodeForAddress(address uint64) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeForAddress:"), address)
	return rv
}
func (d DvtVMUObjectGraph) EnumerateObjectsWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateObjectsWithBlock:"), block)
	return rv
}
func (d DvtVMUObjectGraph) EnumerateObjectsOfGroupNodeWithBlock(node uint32, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateObjectsOfGroupNode:withBlock:"), node, block)
	return rv
}
func (d DvtVMUObjectGraph) EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateMarkedObjects:withBlock:"), objects, block)
	return rv
}
func (d DvtVMUObjectGraph) EnumerateReferencesWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateReferencesWithBlock:"), block)
	return rv
}
func (d DvtVMUObjectGraph) EnumerateReferencesOfNodeWithBlock(node uint32, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateReferencesOfNode:withBlock:"), node, block)
	return rv
}
func (d DvtVMUObjectGraph) NodeReferencedFromSourceNodeByIvarWithName(node uint32, name objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeReferencedFromSourceNode:byIvarWithName:"), node, name)
	return rv
}
func (d DvtVMUObjectGraph) EnumerateObjectsContainedInCollectionWithBlock(collection uint32, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateObjectsContainedInCollection:withBlock:"), collection, block)
	return rv
}
func (d DvtVMUObjectGraph) NodeDetails(details uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("nodeDetails:"), details)
	return rv
}
func (d DvtVMUObjectGraph) ReferenceInfoWithName(name uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("referenceInfoWithName:"), name)
	return rv
}
func (d DvtVMUObjectGraph) _rawReferenceInfoWithName(name uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("_rawReferenceInfoWithName:"), name)
	return rv
}

// RawReferenceInfoWithName is an exported wrapper for the private method _rawReferenceInfoWithName.
func (d DvtVMUObjectGraph) RawReferenceInfoWithName(name uint32) (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_rawReferenceInfoWithName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_rawReferenceInfoWithName:"}
		return nil, err
	}
	return d._rawReferenceInfoWithName(name), nil
}

// CanRawReferenceInfoWithName reports whether the receiver responds to the private selector _rawReferenceInfoWithName:.
func (d DvtVMUObjectGraph) CanRawReferenceInfoWithName() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_rawReferenceInfoWithName:"))
}
func (d DvtVMUObjectGraph) _modifyDerivativeGraphCount(count int) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_modifyDerivativeGraphCount:"), count)
}

// ModifyDerivativeGraphCount is an exported wrapper for the private method _modifyDerivativeGraphCount.
func (d DvtVMUObjectGraph) ModifyDerivativeGraphCount(count int) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_modifyDerivativeGraphCount:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_modifyDerivativeGraphCount:"}
		return err
	}
	d._modifyDerivativeGraphCount(count)
	return nil
}

// CanModifyDerivativeGraphCount reports whether the receiver responds to the private selector _modifyDerivativeGraphCount:.
func (d DvtVMUObjectGraph) CanModifyDerivativeGraphCount() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_modifyDerivativeGraphCount:"))
}
func (d DvtVMUObjectGraph) _refineTypesWithOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_refineTypesWithOverlay:"), overlay)
}

// RefineTypesWithOverlay is an exported wrapper for the private method _refineTypesWithOverlay.
func (d DvtVMUObjectGraph) RefineTypesWithOverlay(overlay objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_refineTypesWithOverlay:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_refineTypesWithOverlay:"}
		return err
	}
	d._refineTypesWithOverlay(overlay)
	return nil
}

// CanRefineTypesWithOverlay reports whether the receiver responds to the private selector _refineTypesWithOverlay:.
func (d DvtVMUObjectGraph) CanRefineTypesWithOverlay() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_refineTypesWithOverlay:"))
}
func (d DvtVMUObjectGraph) _compareWithGraphAndMarkOnMatch(graph objectivec.IObject, match bool) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("_compareWithGraph:andMarkOnMatch:"), graph, match)
	return rv
}

// CompareWithGraphAndMarkOnMatch is an exported wrapper for the private method _compareWithGraphAndMarkOnMatch.
func (d DvtVMUObjectGraph) CompareWithGraphAndMarkOnMatch(graph objectivec.IObject, match bool) (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_compareWithGraph:andMarkOnMatch:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_compareWithGraph:andMarkOnMatch:"}
		return nil, err
	}
	return d._compareWithGraphAndMarkOnMatch(graph, match), nil
}

// CanCompareWithGraphAndMarkOnMatch reports whether the receiver responds to the private selector _compareWithGraph:andMarkOnMatch:.
func (d DvtVMUObjectGraph) CanCompareWithGraphAndMarkOnMatch() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_compareWithGraph:andMarkOnMatch:"))
}
func (d DvtVMUObjectGraph) CreateMapForMinusGraph(graph objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("createMapForMinusGraph:"), graph)
	return rv
}
func (d DvtVMUObjectGraph) CreateMapForIntersectGraph(graph objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("createMapForIntersectGraph:"), graph)
	return rv
}
func (d DvtVMUObjectGraph) InitWithNodeCountNodeProvider(count uint32, provider unsafe.Pointer) DvtVMUObjectGraph {
	rv := objc.SendIfResponds[DvtVMUObjectGraph](d.ID, objc.Sel("initWithNodeCount:nodeProvider:"), count, provider)
	return rv
}
func (d DvtVMUObjectGraph) InitWithNodesNoCopyNodeCount(copy_ *uintptr, count uint32) DvtVMUObjectGraph {
	rv := objc.SendIfResponds[DvtVMUObjectGraph](d.ID, objc.Sel("initWithNodesNoCopy:nodeCount:"), copy_, count)
	return rv
}

func (d DvtVMUObjectGraph) IndexedClassInfos() IDvtVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("indexedClassInfos"))
	return DvtVMUClassInfoMapFromID(objc.ID(rv))
}
func (d DvtVMUObjectGraph) SetIndexedClassInfos(value IDvtVMUClassInfoMap) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIndexedClassInfos:"), value)
}
