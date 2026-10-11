// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUObjectGraph] class.
var (
	_VMUObjectGraphClass     VMUObjectGraphClass
	_VMUObjectGraphClassOnce sync.Once
)

func getVMUObjectGraphClass() VMUObjectGraphClass {
	_VMUObjectGraphClassOnce.Do(func() {
		_VMUObjectGraphClass = VMUObjectGraphClass{class: objc.GetClass("VMUObjectGraph")}
	})
	return _VMUObjectGraphClass
}

// GetVMUObjectGraphClass returns the class object for VMUObjectGraph.
func GetVMUObjectGraphClass() VMUObjectGraphClass {
	return getVMUObjectGraphClass()
}

type VMUObjectGraphClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUObjectGraphClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUObjectGraphClass) Alloc() VMUObjectGraph {
	rv := objc.SendIfResponds[VMUObjectGraph](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUObjectGraph.HasClassInfosDerivedFromStackBacktraces]
//   - [VMUObjectGraph.NodeDetails]
//   - [VMUObjectGraph.EnumerateObjectsWithBlock]
//   - [VMUObjectGraph.EnumerateMarkedObjectsWithBlock]
//   - [VMUObjectGraph.EnumerateReferencesWithBlock]
//   - [VMUObjectGraph.NodeForAddress]
//   - [VMUObjectGraph.IsGroupNode]
//   - [VMUObjectGraph._commonHighAddressBit]
//   - [VMUObjectGraph._compareWithGraphAndMarkOnMatch]
//   - [VMUObjectGraph._modifyDerivativeGraphCount]
//   - [VMUObjectGraph._rawReferenceInfoWithName]
//   - [VMUObjectGraph._refineTypesWithOverlay]
//   - [VMUObjectGraph.AddEdgeFromNodeSourceOffsetWithScanTypeToNodeDestinationOffset]
//   - [VMUObjectGraph.CreateMapForIntersectGraph]
//   - [VMUObjectGraph.CreateMapForMinusGraph]
//   - [VMUObjectGraph.EnumerateObjectsContainedInCollectionWithBlock]
//   - [VMUObjectGraph.EnumerateObjectsOfGroupNodeWithBlock]
//   - [VMUObjectGraph.EnumerateReferencesOfNodeWithBlock]
//   - [VMUObjectGraph.InternalizeNodes]
//   - [VMUObjectGraph.IsRootNode]
//   - [VMUObjectGraph.NodeReferencedFromSourceNodeByIvarWithName]
//   - [VMUObjectGraph.ReferenceInfoWithName]
//   - [VMUObjectGraph.ScanTypeOfReferenceWithName]
//   - [VMUObjectGraph.SetClassInfoIndexForNode]
//   - [VMUObjectGraph.StronglyConnectedComponentSearchWithRecorder]
//   - [VMUObjectGraph.SubgraphWithShortestPathsFromNodeToNodes]
//   - [VMUObjectGraph.SubgraphWithUniquePathsFromNodeToNodes]
//   - [VMUObjectGraph.InitWithNodeCountNodeProvider]
//   - [VMUObjectGraph.InitWithNodesNoCopyNodeCount]
//   - [VMUObjectGraph.IndexedClassInfos]
//   - [VMUObjectGraph.SetIndexedClassInfos]
type VMUObjectGraph struct {
	VMUDirectedGraph
}

// VMUObjectGraphFromID constructs a [VMUObjectGraph] from an objc.ID.
func VMUObjectGraphFromID(id objc.ID) VMUObjectGraph {
	return VMUObjectGraph{VMUDirectedGraph: VMUDirectedGraphFromID(id)}
}

// Ensure VMUObjectGraph implements IVMUObjectGraph.
var _ IVMUObjectGraph = VMUObjectGraph{}

// An interface definition for the [VMUObjectGraph] class.
//
// # Methods
//
//   - [IVMUObjectGraph.HasClassInfosDerivedFromStackBacktraces]
//   - [IVMUObjectGraph.NodeDetails]
//   - [IVMUObjectGraph.EnumerateObjectsWithBlock]
//   - [IVMUObjectGraph.EnumerateMarkedObjectsWithBlock]
//   - [IVMUObjectGraph.EnumerateReferencesWithBlock]
//   - [IVMUObjectGraph.NodeForAddress]
//   - [IVMUObjectGraph.IsGroupNode]
//   - [IVMUObjectGraph._commonHighAddressBit]
//   - [IVMUObjectGraph._compareWithGraphAndMarkOnMatch]
//   - [IVMUObjectGraph._modifyDerivativeGraphCount]
//   - [IVMUObjectGraph._rawReferenceInfoWithName]
//   - [IVMUObjectGraph._refineTypesWithOverlay]
//   - [IVMUObjectGraph.AddEdgeFromNodeSourceOffsetWithScanTypeToNodeDestinationOffset]
//   - [IVMUObjectGraph.CreateMapForIntersectGraph]
//   - [IVMUObjectGraph.CreateMapForMinusGraph]
//   - [IVMUObjectGraph.EnumerateObjectsContainedInCollectionWithBlock]
//   - [IVMUObjectGraph.EnumerateObjectsOfGroupNodeWithBlock]
//   - [IVMUObjectGraph.EnumerateReferencesOfNodeWithBlock]
//   - [IVMUObjectGraph.InternalizeNodes]
//   - [IVMUObjectGraph.IsRootNode]
//   - [IVMUObjectGraph.NodeReferencedFromSourceNodeByIvarWithName]
//   - [IVMUObjectGraph.ReferenceInfoWithName]
//   - [IVMUObjectGraph.ScanTypeOfReferenceWithName]
//   - [IVMUObjectGraph.SetClassInfoIndexForNode]
//   - [IVMUObjectGraph.StronglyConnectedComponentSearchWithRecorder]
//   - [IVMUObjectGraph.SubgraphWithShortestPathsFromNodeToNodes]
//   - [IVMUObjectGraph.SubgraphWithUniquePathsFromNodeToNodes]
//   - [IVMUObjectGraph.InitWithNodeCountNodeProvider]
//   - [IVMUObjectGraph.InitWithNodesNoCopyNodeCount]
//   - [IVMUObjectGraph.IndexedClassInfos]
//   - [IVMUObjectGraph.SetIndexedClassInfos]
type IVMUObjectGraph interface {
	IVMUDirectedGraph

	// Topic: Methods

	HasClassInfosDerivedFromStackBacktraces() bool
	NodeDetails(details uint32) unsafe.Pointer
	EnumerateObjectsWithBlock(block unsafe.Pointer) uint32
	EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block unsafe.Pointer) uint32
	EnumerateReferencesWithBlock(block unsafe.Pointer) uint32
	NodeForAddress(address uint64) uint32
	IsGroupNode(node uint32) bool
	_commonHighAddressBit() bool
	_compareWithGraphAndMarkOnMatch(graph objectivec.IObject, match bool) unsafe.Pointer
	_modifyDerivativeGraphCount(count int)
	_rawReferenceInfoWithName(name uint32) unsafe.Pointer
	_refineTypesWithOverlay(overlay objectivec.IObject)
	AddEdgeFromNodeSourceOffsetWithScanTypeToNodeDestinationOffset(node uint32, offset uint64, type_ uint32, node2 uint32, offset2 uint64) uint32
	CreateMapForIntersectGraph(graph objectivec.IObject) unsafe.Pointer
	CreateMapForMinusGraph(graph objectivec.IObject) unsafe.Pointer
	EnumerateObjectsContainedInCollectionWithBlock(collection uint32, block unsafe.Pointer) uint32
	EnumerateObjectsOfGroupNodeWithBlock(node uint32, block unsafe.Pointer) uint32
	EnumerateReferencesOfNodeWithBlock(node uint32, block unsafe.Pointer) uint32
	InternalizeNodes()
	IsRootNode(node uint32) bool
	NodeReferencedFromSourceNodeByIvarWithName(node uint32, name objectivec.IObject) uint32
	ReferenceInfoWithName(name uint32) unsafe.Pointer
	ScanTypeOfReferenceWithName(name uint32) uint32
	SetClassInfoIndexForNode(index uint32, node uint32)
	StronglyConnectedComponentSearchWithRecorder(search uint32, recorder unsafe.Pointer)
	SubgraphWithShortestPathsFromNodeToNodes(node uint32, nodes unsafe.Pointer) objectivec.IObject
	SubgraphWithUniquePathsFromNodeToNodes(node uint32, nodes unsafe.Pointer) objectivec.IObject
	InitWithNodeCountNodeProvider(count uint32, provider unsafe.Pointer) VMUObjectGraph
	InitWithNodesNoCopyNodeCount(copy_ *uintptr, count uint32) VMUObjectGraph
	IndexedClassInfos() IVMUClassInfoMap
	SetIndexedClassInfos(value IVMUClassInfoMap)
}

// Init initializes the instance.
func (v VMUObjectGraph) Init() VMUObjectGraph {
	rv := objc.SendIfResponds[VMUObjectGraph](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUObjectGraph) Autorelease() VMUObjectGraph {
	rv := objc.SendIfResponds[VMUObjectGraph](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUObjectGraph creates a new VMUObjectGraph instance.
func NewVMUObjectGraph() VMUObjectGraph {
	class := getVMUObjectGraphClass()
	rv := objc.SendIfResponds[VMUObjectGraph](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUObjectGraphWithArchivedVersionOptionsDiskLogsError(archived objectivec.IObject, version int64, options uint64, logs objectivec.IObject) (VMUObjectGraph, error) {
	var errorPtr objc.ID
	instance := getVMUObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:"), archived, version, options, logs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUObjectGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUObjectGraph{}, objc.ErrInitFailed
	}
	return VMUObjectGraphFromID(rv), nil
}

func NewVMUObjectGraphWithNodeCountNodeProvider(count uint32, provider unsafe.Pointer) VMUObjectGraph {
	instance := getVMUObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodeCount:nodeProvider:"), count, provider)
	return VMUObjectGraphFromID(rv)
}

func NewVMUObjectGraphWithNodes(nodes uint32) VMUObjectGraph {
	instance := getVMUObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodes:"), nodes)
	return VMUObjectGraphFromID(rv)
}

func NewVMUObjectGraphWithNodesNoCopyNodeCount(copy_ *uintptr, count uint32) VMUObjectGraph {
	instance := getVMUObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodesNoCopy:nodeCount:"), copy_, count)
	return VMUObjectGraphFromID(rv)
}

func NewVMUObjectGraphWithPlistRepresentation(representation objectivec.IObject) VMUObjectGraph {
	instance := getVMUObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:"), representation)
	return VMUObjectGraphFromID(rv)
}

func NewVMUObjectGraphWithPlistRepresentationError(representation objectivec.IObject) (VMUObjectGraph, error) {
	var errorPtr objc.ID
	instance := getVMUObjectGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:error:"), representation, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUObjectGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUObjectGraph{}, objc.ErrInitFailed
	}
	return VMUObjectGraphFromID(rv), nil
}

func (v VMUObjectGraph) HasClassInfosDerivedFromStackBacktraces() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasClassInfosDerivedFromStackBacktraces"))
	return rv
}
func (v VMUObjectGraph) NodeDetails(details uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("nodeDetails:"), details)
	return rv
}
func (v VMUObjectGraph) EnumerateObjectsWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateObjectsWithBlock:"), block)
	return rv
}
func (v VMUObjectGraph) EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateMarkedObjects:withBlock:"), objects, block)
	return rv
}
func (v VMUObjectGraph) EnumerateReferencesWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateReferencesWithBlock:"), block)
	return rv
}
func (v VMUObjectGraph) NodeForAddress(address uint64) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeForAddress:"), address)
	return rv
}
func (v VMUObjectGraph) IsGroupNode(node uint32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isGroupNode:"), node)
	return rv
}
func (v VMUObjectGraph) _commonHighAddressBit() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_commonHighAddressBit"))
	return rv
}

// CommonHighAddressBit is an exported wrapper for the private method _commonHighAddressBit.
func (v VMUObjectGraph) CommonHighAddressBit() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_commonHighAddressBit")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_commonHighAddressBit"}
		return false, err
	}
	return v._commonHighAddressBit(), nil
}

// CanCommonHighAddressBit reports whether the receiver responds to the private selector _commonHighAddressBit.
func (v VMUObjectGraph) CanCommonHighAddressBit() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_commonHighAddressBit"))
}
func (v VMUObjectGraph) _compareWithGraphAndMarkOnMatch(graph objectivec.IObject, match bool) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("_compareWithGraph:andMarkOnMatch:"), graph, match)
	return rv
}

// CompareWithGraphAndMarkOnMatch is an exported wrapper for the private method _compareWithGraphAndMarkOnMatch.
func (v VMUObjectGraph) CompareWithGraphAndMarkOnMatch(graph objectivec.IObject, match bool) (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_compareWithGraph:andMarkOnMatch:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_compareWithGraph:andMarkOnMatch:"}
		return nil, err
	}
	return v._compareWithGraphAndMarkOnMatch(graph, match), nil
}

// CanCompareWithGraphAndMarkOnMatch reports whether the receiver responds to the private selector _compareWithGraph:andMarkOnMatch:.
func (v VMUObjectGraph) CanCompareWithGraphAndMarkOnMatch() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_compareWithGraph:andMarkOnMatch:"))
}
func (v VMUObjectGraph) _modifyDerivativeGraphCount(count int) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_modifyDerivativeGraphCount:"), count)
}

// ModifyDerivativeGraphCount is an exported wrapper for the private method _modifyDerivativeGraphCount.
func (v VMUObjectGraph) ModifyDerivativeGraphCount(count int) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_modifyDerivativeGraphCount:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_modifyDerivativeGraphCount:"}
		return err
	}
	v._modifyDerivativeGraphCount(count)
	return nil
}

// CanModifyDerivativeGraphCount reports whether the receiver responds to the private selector _modifyDerivativeGraphCount:.
func (v VMUObjectGraph) CanModifyDerivativeGraphCount() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_modifyDerivativeGraphCount:"))
}
func (v VMUObjectGraph) _rawReferenceInfoWithName(name uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("_rawReferenceInfoWithName:"), name)
	return rv
}

// RawReferenceInfoWithName is an exported wrapper for the private method _rawReferenceInfoWithName.
func (v VMUObjectGraph) RawReferenceInfoWithName(name uint32) (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_rawReferenceInfoWithName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_rawReferenceInfoWithName:"}
		return nil, err
	}
	return v._rawReferenceInfoWithName(name), nil
}

// CanRawReferenceInfoWithName reports whether the receiver responds to the private selector _rawReferenceInfoWithName:.
func (v VMUObjectGraph) CanRawReferenceInfoWithName() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_rawReferenceInfoWithName:"))
}
func (v VMUObjectGraph) _refineTypesWithOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_refineTypesWithOverlay:"), overlay)
}

// RefineTypesWithOverlay is an exported wrapper for the private method _refineTypesWithOverlay.
func (v VMUObjectGraph) RefineTypesWithOverlay(overlay objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_refineTypesWithOverlay:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_refineTypesWithOverlay:"}
		return err
	}
	v._refineTypesWithOverlay(overlay)
	return nil
}

// CanRefineTypesWithOverlay reports whether the receiver responds to the private selector _refineTypesWithOverlay:.
func (v VMUObjectGraph) CanRefineTypesWithOverlay() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_refineTypesWithOverlay:"))
}
func (v VMUObjectGraph) AddEdgeFromNodeSourceOffsetWithScanTypeToNodeDestinationOffset(node uint32, offset uint64, type_ uint32, node2 uint32, offset2 uint64) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("addEdgeFromNode:sourceOffset:withScanType:toNode:destinationOffset:"), node, offset, type_, node2, offset2)
	return rv
}
func (v VMUObjectGraph) CreateMapForIntersectGraph(graph objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("createMapForIntersectGraph:"), graph)
	return rv
}
func (v VMUObjectGraph) CreateMapForMinusGraph(graph objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("createMapForMinusGraph:"), graph)
	return rv
}
func (v VMUObjectGraph) EnumerateObjectsContainedInCollectionWithBlock(collection uint32, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateObjectsContainedInCollection:withBlock:"), collection, block)
	return rv
}
func (v VMUObjectGraph) EnumerateObjectsOfGroupNodeWithBlock(node uint32, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateObjectsOfGroupNode:withBlock:"), node, block)
	return rv
}
func (v VMUObjectGraph) EnumerateReferencesOfNodeWithBlock(node uint32, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateReferencesOfNode:withBlock:"), node, block)
	return rv
}
func (v VMUObjectGraph) InternalizeNodes() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("internalizeNodes"))
}
func (v VMUObjectGraph) IsRootNode(node uint32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isRootNode:"), node)
	return rv
}
func (v VMUObjectGraph) NodeReferencedFromSourceNodeByIvarWithName(node uint32, name objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeReferencedFromSourceNode:byIvarWithName:"), node, name)
	return rv
}
func (v VMUObjectGraph) ReferenceInfoWithName(name uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("referenceInfoWithName:"), name)
	return rv
}
func (v VMUObjectGraph) ScanTypeOfReferenceWithName(name uint32) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("scanTypeOfReferenceWithName:"), name)
	return rv
}
func (v VMUObjectGraph) SetClassInfoIndexForNode(index uint32, node uint32) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setClassInfoIndex:forNode:"), index, node)
}
func (v VMUObjectGraph) StronglyConnectedComponentSearchWithRecorder(search uint32, recorder unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("stronglyConnectedComponentSearch:withRecorder:"), search, recorder)
}
func (v VMUObjectGraph) SubgraphWithShortestPathsFromNodeToNodes(node uint32, nodes unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("subgraphWithShortestPathsFromNode:toNodes:"), node, nodes)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectGraph) SubgraphWithUniquePathsFromNodeToNodes(node uint32, nodes unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("subgraphWithUniquePathsFromNode:toNodes:"), node, nodes)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectGraph) InitWithNodeCountNodeProvider(count uint32, provider unsafe.Pointer) VMUObjectGraph {
	rv := objc.SendIfResponds[VMUObjectGraph](v.ID, objc.Sel("initWithNodeCount:nodeProvider:"), count, provider)
	return rv
}
func (v VMUObjectGraph) InitWithNodesNoCopyNodeCount(copy_ *uintptr, count uint32) VMUObjectGraph {
	rv := objc.SendIfResponds[VMUObjectGraph](v.ID, objc.Sel("initWithNodesNoCopy:nodeCount:"), copy_, count)
	return rv
}

func (v VMUObjectGraph) IndexedClassInfos() IVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("indexedClassInfos"))
	return VMUClassInfoMapFromID(objc.ID(rv))
}
func (v VMUObjectGraph) SetIndexedClassInfos(value IVMUClassInfoMap) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setIndexedClassInfos:"), value)
}
