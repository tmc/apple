// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUDirectedGraph] class.
var (
	_DvtVMUDirectedGraphClass     DvtVMUDirectedGraphClass
	_DvtVMUDirectedGraphClassOnce sync.Once
)

func getDvtVMUDirectedGraphClass() DvtVMUDirectedGraphClass {
	_DvtVMUDirectedGraphClassOnce.Do(func() {
		_DvtVMUDirectedGraphClass = DvtVMUDirectedGraphClass{class: objc.GetClass("DVT_VMUDirectedGraph")}
	})
	return _DvtVMUDirectedGraphClass
}

// GetDvtVMUDirectedGraphClass returns the class object for DVT_VMUDirectedGraph.
func GetDvtVMUDirectedGraphClass() DvtVMUDirectedGraphClass {
	return getDvtVMUDirectedGraphClass()
}

type DvtVMUDirectedGraphClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUDirectedGraphClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUDirectedGraphClass) Alloc() DvtVMUDirectedGraph {
	rv := objc.SendIfResponds[DvtVMUDirectedGraph](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUDirectedGraph.SetGraphCompatibilityVersion]
//   - [DvtVMUDirectedGraph.SetGraphVersion]
//   - [DvtVMUDirectedGraph.DecapsulatePlistDataError]
//   - [DvtVMUDirectedGraph.DecapsulateSupplementalDataForTag]
//   - [DvtVMUDirectedGraph.DecapsulateIPSheaderInDataError]
//   - [DvtVMUDirectedGraph.ArchiveDictionaryRepresentationOptions]
//   - [DvtVMUDirectedGraph.PlistRepresentationWithOptions]
//   - [DvtVMUDirectedGraph.PlistRepresentationWithOptionsFromOriginalMemgraph]
//   - [DvtVMUDirectedGraph.Dealloc]
//   - [DvtVMUDirectedGraph.AddNode]
//   - [DvtVMUDirectedGraph.AddEdgeFromNodeToNode]
//   - [DvtVMUDirectedGraph._removeEdges]
//   - [DvtVMUDirectedGraph._faultDeadNodeMap]
//   - [DvtVMUDirectedGraph.DeadNodeMap]
//   - [DvtVMUDirectedGraph.RemoveMarkedNodes]
//   - [DvtVMUDirectedGraph.RemoveMarkedEdges]
//   - [DvtVMUDirectedGraph.IsNodePresent]
//   - [DvtVMUDirectedGraph.AddGroupNodeForNodesCount]
//   - [DvtVMUDirectedGraph.UngroupNode]
//   - [DvtVMUDirectedGraph._adjustAdjacencyMap]
//   - [DvtVMUDirectedGraph._renormalize]
//   - [DvtVMUDirectedGraph._renameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace]
//   - [DvtVMUDirectedGraph.EnumerateNodesWithBlock]
//   - [DvtVMUDirectedGraph.ReverseEnumerateNodesWithBlock]
//   - [DvtVMUDirectedGraph.EnumerateMembersOfGroupNodeWithBlock]
//   - [DvtVMUDirectedGraph.ParentGroupForNode]
//   - [DvtVMUDirectedGraph.EnumerateEdgesWithBlock]
//   - [DvtVMUDirectedGraph._internalAccessRawEdgesWithBlock]
//   - [DvtVMUDirectedGraph._internalEnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUDirectedGraph.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUDirectedGraph.WithNodeMarkingMap]
//   - [DvtVMUDirectedGraph.WithEdgeMarkingMap]
//   - [DvtVMUDirectedGraph._dfsCoreColorsVisitBlockExamineBlock]
//   - [DvtVMUDirectedGraph._bfsCoreColorsVisitBlockExamineBlock]
//   - [DvtVMUDirectedGraph._searchMainLoopAction]
//   - [DvtVMUDirectedGraph.DepthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [DvtVMUDirectedGraph.BreadthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [DvtVMUDirectedGraph._reorderEdgesNaturally]
//   - [DvtVMUDirectedGraph._dumpAdjacencyList]
//   - [DvtVMUDirectedGraph.InvertEdges]
//   - [DvtVMUDirectedGraph.SubgraphWithMarkedNodes]
//   - [DvtVMUDirectedGraph.RenormalizedGraph]
//   - [DvtVMUDirectedGraph.InvertedGraph]
//   - [DvtVMUDirectedGraph.InitWithNodes]
//   - [DvtVMUDirectedGraph.InitWithPlistRepresentation]
//   - [DvtVMUDirectedGraph.InitWithPlistRepresentationError]
//   - [DvtVMUDirectedGraph.InitWithArchivedVersionOptionsDiskLogsError]
//   - [DvtVMUDirectedGraph.Inverted]
//   - [DvtVMUDirectedGraph.SetInverted]
//   - [DvtVMUDirectedGraph.AdditionalProperties]
//   - [DvtVMUDirectedGraph.SetAdditionalProperties]
//   - [DvtVMUDirectedGraph.NodeCount]
//   - [DvtVMUDirectedGraph.EdgeCount]
//   - [DvtVMUDirectedGraph.NodeNamespaceSize]
//   - [DvtVMUDirectedGraph.EdgeNamespaceSize]
//   - [DvtVMUDirectedGraph.GraphIs64bit]
//   - [DvtVMUDirectedGraph.PointerSize]
type DvtVMUDirectedGraph struct {
	objectivec.Object
}

// DvtVMUDirectedGraphFromID constructs a [DvtVMUDirectedGraph] from an objc.ID.
func DvtVMUDirectedGraphFromID(id objc.ID) DvtVMUDirectedGraph {
	return DvtVMUDirectedGraph{objectivec.Object{ID: id}}
}

// DVT_VMUDirectedGraphFromID is an alias for [DvtVMUDirectedGraphFromID] for cross-framework compatibility.
func DVT_VMUDirectedGraphFromID(id objc.ID) DvtVMUDirectedGraph { return DvtVMUDirectedGraphFromID(id) }

// Ensure DvtVMUDirectedGraph implements IDvtVMUDirectedGraph.
var _ IDvtVMUDirectedGraph = DvtVMUDirectedGraph{}

// An interface definition for the [DvtVMUDirectedGraph] class.
//
// # Methods
//
//   - [IDvtVMUDirectedGraph.SetGraphCompatibilityVersion]
//   - [IDvtVMUDirectedGraph.SetGraphVersion]
//   - [IDvtVMUDirectedGraph.DecapsulatePlistDataError]
//   - [IDvtVMUDirectedGraph.DecapsulateSupplementalDataForTag]
//   - [IDvtVMUDirectedGraph.DecapsulateIPSheaderInDataError]
//   - [IDvtVMUDirectedGraph.ArchiveDictionaryRepresentationOptions]
//   - [IDvtVMUDirectedGraph.PlistRepresentationWithOptions]
//   - [IDvtVMUDirectedGraph.PlistRepresentationWithOptionsFromOriginalMemgraph]
//   - [IDvtVMUDirectedGraph.Dealloc]
//   - [IDvtVMUDirectedGraph.AddNode]
//   - [IDvtVMUDirectedGraph.AddEdgeFromNodeToNode]
//   - [IDvtVMUDirectedGraph._removeEdges]
//   - [IDvtVMUDirectedGraph._faultDeadNodeMap]
//   - [IDvtVMUDirectedGraph.DeadNodeMap]
//   - [IDvtVMUDirectedGraph.RemoveMarkedNodes]
//   - [IDvtVMUDirectedGraph.RemoveMarkedEdges]
//   - [IDvtVMUDirectedGraph.IsNodePresent]
//   - [IDvtVMUDirectedGraph.AddGroupNodeForNodesCount]
//   - [IDvtVMUDirectedGraph.UngroupNode]
//   - [IDvtVMUDirectedGraph._adjustAdjacencyMap]
//   - [IDvtVMUDirectedGraph._renormalize]
//   - [IDvtVMUDirectedGraph._renameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace]
//   - [IDvtVMUDirectedGraph.EnumerateNodesWithBlock]
//   - [IDvtVMUDirectedGraph.ReverseEnumerateNodesWithBlock]
//   - [IDvtVMUDirectedGraph.EnumerateMembersOfGroupNodeWithBlock]
//   - [IDvtVMUDirectedGraph.ParentGroupForNode]
//   - [IDvtVMUDirectedGraph.EnumerateEdgesWithBlock]
//   - [IDvtVMUDirectedGraph._internalAccessRawEdgesWithBlock]
//   - [IDvtVMUDirectedGraph._internalEnumerateEdgesOfNodeWithBlock]
//   - [IDvtVMUDirectedGraph.EnumerateEdgesOfNodeWithBlock]
//   - [IDvtVMUDirectedGraph.WithNodeMarkingMap]
//   - [IDvtVMUDirectedGraph.WithEdgeMarkingMap]
//   - [IDvtVMUDirectedGraph._dfsCoreColorsVisitBlockExamineBlock]
//   - [IDvtVMUDirectedGraph._bfsCoreColorsVisitBlockExamineBlock]
//   - [IDvtVMUDirectedGraph._searchMainLoopAction]
//   - [IDvtVMUDirectedGraph.DepthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [IDvtVMUDirectedGraph.BreadthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [IDvtVMUDirectedGraph._reorderEdgesNaturally]
//   - [IDvtVMUDirectedGraph._dumpAdjacencyList]
//   - [IDvtVMUDirectedGraph.InvertEdges]
//   - [IDvtVMUDirectedGraph.SubgraphWithMarkedNodes]
//   - [IDvtVMUDirectedGraph.RenormalizedGraph]
//   - [IDvtVMUDirectedGraph.InvertedGraph]
//   - [IDvtVMUDirectedGraph.InitWithNodes]
//   - [IDvtVMUDirectedGraph.InitWithPlistRepresentation]
//   - [IDvtVMUDirectedGraph.InitWithPlistRepresentationError]
//   - [IDvtVMUDirectedGraph.InitWithArchivedVersionOptionsDiskLogsError]
//   - [IDvtVMUDirectedGraph.Inverted]
//   - [IDvtVMUDirectedGraph.SetInverted]
//   - [IDvtVMUDirectedGraph.AdditionalProperties]
//   - [IDvtVMUDirectedGraph.SetAdditionalProperties]
//   - [IDvtVMUDirectedGraph.NodeCount]
//   - [IDvtVMUDirectedGraph.EdgeCount]
//   - [IDvtVMUDirectedGraph.NodeNamespaceSize]
//   - [IDvtVMUDirectedGraph.EdgeNamespaceSize]
//   - [IDvtVMUDirectedGraph.GraphIs64bit]
//   - [IDvtVMUDirectedGraph.PointerSize]
type IDvtVMUDirectedGraph interface {
	objectivec.IObject

	// Topic: Methods

	SetGraphCompatibilityVersion(version int64)
	SetGraphVersion(version int64)
	DecapsulatePlistDataError(data objectivec.IObject) (objectivec.IObject, error)
	DecapsulateSupplementalDataForTag(data objectivec.IObject, tag string) objectivec.IObject
	DecapsulateIPSheaderInDataError(data objectivec.IObject) (objectivec.IObject, error)
	ArchiveDictionaryRepresentationOptions(representation objectivec.IObject, options uint64)
	PlistRepresentationWithOptions(options uint64) objectivec.IObject
	PlistRepresentationWithOptionsFromOriginalMemgraph(options uint64, memgraph objectivec.IObject) objectivec.IObject
	Dealloc()
	AddNode() uint32
	AddEdgeFromNodeToNode(node uint32, node2 uint32) uint32
	_removeEdges(edges unsafe.Pointer)
	_faultDeadNodeMap()
	DeadNodeMap() unsafe.Pointer
	RemoveMarkedNodes(nodes unsafe.Pointer)
	RemoveMarkedEdges(edges unsafe.Pointer)
	IsNodePresent(present uint32) bool
	AddGroupNodeForNodesCount(nodes []uint32, count uint32) uint32
	UngroupNode(node uint32)
	_adjustAdjacencyMap() bool
	_renormalize()
	_renameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace(map_ *uint32, _namespace uint32, map_2 *uint32, _namespace2 uint32)
	EnumerateNodesWithBlock(block unsafe.Pointer) uint32
	ReverseEnumerateNodesWithBlock(block unsafe.Pointer) uint32
	EnumerateMembersOfGroupNodeWithBlock(node uint32, block unsafe.Pointer) uint32
	ParentGroupForNode(node uint32) uint32
	EnumerateEdgesWithBlock(block unsafe.Pointer) uint32
	_internalAccessRawEdgesWithBlock(block unsafe.Pointer)
	_internalEnumerateEdgesOfNodeWithBlock(node uint32, block unsafe.Pointer) uint32
	EnumerateEdgesOfNodeWithBlock(node uint32, block unsafe.Pointer) uint32
	WithNodeMarkingMap(map_ unsafe.Pointer)
	WithEdgeMarkingMap(map_ unsafe.Pointer)
	_dfsCoreColorsVisitBlockExamineBlock(core uint32, colors string, block unsafe.Pointer, block2 unsafe.Pointer)
	_bfsCoreColorsVisitBlockExamineBlock(core uint32, colors string, block unsafe.Pointer, block2 unsafe.Pointer)
	_searchMainLoopAction(loop uint32, action unsafe.Pointer)
	DepthFirstSearchNodeVisitBlockEdgeVisitBlock(search uint32, block unsafe.Pointer, block2 unsafe.Pointer)
	BreadthFirstSearchNodeVisitBlockEdgeVisitBlock(search uint32, block unsafe.Pointer, block2 unsafe.Pointer)
	_reorderEdgesNaturally()
	_dumpAdjacencyList()
	InvertEdges()
	SubgraphWithMarkedNodes(nodes unsafe.Pointer) objectivec.IObject
	RenormalizedGraph() objectivec.IObject
	InvertedGraph() objectivec.IObject
	InitWithNodes(nodes uint32) DvtVMUDirectedGraph
	InitWithPlistRepresentation(representation objectivec.IObject) DvtVMUDirectedGraph
	InitWithPlistRepresentationError(representation objectivec.IObject) (DvtVMUDirectedGraph, error)
	InitWithArchivedVersionOptionsDiskLogsError(archived objectivec.IObject, version int64, options uint64, logs objectivec.IObject) (DvtVMUDirectedGraph, error)
	Inverted() bool
	SetInverted(value bool)
	AdditionalProperties() foundation.INSDictionary
	SetAdditionalProperties(value foundation.INSDictionary)
	NodeCount() uint32
	EdgeCount() uint32
	NodeNamespaceSize() uint32
	EdgeNamespaceSize() uint32
	GraphIs64bit() bool
	PointerSize() uint32
}

// Init initializes the instance.
func (d DvtVMUDirectedGraph) Init() DvtVMUDirectedGraph {
	rv := objc.SendIfResponds[DvtVMUDirectedGraph](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUDirectedGraph) Autorelease() DvtVMUDirectedGraph {
	rv := objc.SendIfResponds[DvtVMUDirectedGraph](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUDirectedGraph creates a new DvtVMUDirectedGraph instance.
func NewDvtVMUDirectedGraph() DvtVMUDirectedGraph {
	class := getDvtVMUDirectedGraphClass()
	rv := objc.SendIfResponds[DvtVMUDirectedGraph](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUDirectedGraphWithArchivedVersionOptionsDiskLogsError(archived objectivec.IObject, version int64, options uint64, logs objectivec.IObject) (DvtVMUDirectedGraph, error) {
	var errorPtr objc.ID
	instance := getDvtVMUDirectedGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:"), archived, version, options, logs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DvtVMUDirectedGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUDirectedGraph{}, objc.ErrInitFailed
	}
	return DvtVMUDirectedGraphFromID(rv), nil
}

func NewDVT_VMUDirectedGraphWithNodes(nodes uint32) DvtVMUDirectedGraph {
	instance := getDvtVMUDirectedGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodes:"), nodes)
	return DvtVMUDirectedGraphFromID(rv)
}

func NewDVT_VMUDirectedGraphWithPlistRepresentation(representation objectivec.IObject) DvtVMUDirectedGraph {
	instance := getDvtVMUDirectedGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:"), representation)
	return DvtVMUDirectedGraphFromID(rv)
}

func NewDVT_VMUDirectedGraphWithPlistRepresentationError(representation objectivec.IObject) (DvtVMUDirectedGraph, error) {
	var errorPtr objc.ID
	instance := getDvtVMUDirectedGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:error:"), representation, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DvtVMUDirectedGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUDirectedGraph{}, objc.ErrInitFailed
	}
	return DvtVMUDirectedGraphFromID(rv), nil
}

func (d DvtVMUDirectedGraph) SetGraphCompatibilityVersion(version int64) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setGraphCompatibilityVersion:"), version)
}
func (d DvtVMUDirectedGraph) SetGraphVersion(version int64) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setGraphVersion:"), version)
}
func (d DvtVMUDirectedGraph) DecapsulatePlistDataError(data objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](d.ID, objc.Sel("decapsulatePlistData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DvtVMUDirectedGraph) DecapsulateSupplementalDataForTag(data objectivec.IObject, tag string) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("decapsulateSupplementalData:forTag:"), data, unsafe.Pointer(unsafe.StringData(tag+"\x00")))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDirectedGraph) DecapsulateIPSheaderInDataError(data objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](d.ID, objc.Sel("decapsulateIPSheaderInData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DvtVMUDirectedGraph) ArchiveDictionaryRepresentationOptions(representation objectivec.IObject, options uint64) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("archiveDictionaryRepresentation:options:"), representation, options)
}
func (d DvtVMUDirectedGraph) PlistRepresentationWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("plistRepresentationWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDirectedGraph) PlistRepresentationWithOptionsFromOriginalMemgraph(options uint64, memgraph objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("plistRepresentationWithOptions:fromOriginalMemgraph:"), options, memgraph)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDirectedGraph) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUDirectedGraph) AddNode() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("addNode"))
	return rv
}
func (d DvtVMUDirectedGraph) AddEdgeFromNodeToNode(node uint32, node2 uint32) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("addEdgeFromNode:toNode:"), node, node2)
	return rv
}
func (d DvtVMUDirectedGraph) _removeEdges(edges unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_removeEdges:"), edges)
}

// RemoveEdges is an exported wrapper for the private method _removeEdges.
func (d DvtVMUDirectedGraph) RemoveEdges(edges unsafe.Pointer) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_removeEdges:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_removeEdges:"}
		return err
	}
	d._removeEdges(edges)
	return nil
}

// CanRemoveEdges reports whether the receiver responds to the private selector _removeEdges:.
func (d DvtVMUDirectedGraph) CanRemoveEdges() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_removeEdges:"))
}
func (d DvtVMUDirectedGraph) _faultDeadNodeMap() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_faultDeadNodeMap"))
}

// FaultDeadNodeMap is an exported wrapper for the private method _faultDeadNodeMap.
func (d DvtVMUDirectedGraph) FaultDeadNodeMap() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_faultDeadNodeMap")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_faultDeadNodeMap"}
		return err
	}
	d._faultDeadNodeMap()
	return nil
}

// CanFaultDeadNodeMap reports whether the receiver responds to the private selector _faultDeadNodeMap.
func (d DvtVMUDirectedGraph) CanFaultDeadNodeMap() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_faultDeadNodeMap"))
}
func (d DvtVMUDirectedGraph) DeadNodeMap() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("deadNodeMap"))
	return rv
}
func (d DvtVMUDirectedGraph) RemoveMarkedNodes(nodes unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("removeMarkedNodes:"), nodes)
}
func (d DvtVMUDirectedGraph) RemoveMarkedEdges(edges unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("removeMarkedEdges:"), edges)
}
func (d DvtVMUDirectedGraph) IsNodePresent(present uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isNodePresent:"), present)
	return rv
}
func (d DvtVMUDirectedGraph) AddGroupNodeForNodesCount(nodes []uint32, count uint32) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("addGroupNodeForNodes:count:"), objc.CArray(nodes), count)
	return rv
}
func (d DvtVMUDirectedGraph) UngroupNode(node uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ungroupNode:"), node)
}
func (d DvtVMUDirectedGraph) _adjustAdjacencyMap() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_adjustAdjacencyMap"))
	return rv
}

// AdjustAdjacencyMap is an exported wrapper for the private method _adjustAdjacencyMap.
func (d DvtVMUDirectedGraph) AdjustAdjacencyMap() (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_adjustAdjacencyMap")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_adjustAdjacencyMap"}
		return false, err
	}
	return d._adjustAdjacencyMap(), nil
}

// CanAdjustAdjacencyMap reports whether the receiver responds to the private selector _adjustAdjacencyMap.
func (d DvtVMUDirectedGraph) CanAdjustAdjacencyMap() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_adjustAdjacencyMap"))
}
func (d DvtVMUDirectedGraph) _renormalize() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_renormalize"))
}

// Renormalize is an exported wrapper for the private method _renormalize.
func (d DvtVMUDirectedGraph) Renormalize() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_renormalize")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_renormalize"}
		return err
	}
	d._renormalize()
	return nil
}

// CanRenormalize reports whether the receiver responds to the private selector _renormalize.
func (d DvtVMUDirectedGraph) CanRenormalize() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_renormalize"))
}
func (d DvtVMUDirectedGraph) _renameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace(map_ *uint32, _namespace uint32, map_2 *uint32, _namespace2 uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_renameWithNodeMap:nodeNamespace:edgeMap:edgeNamespace:"), unsafe.Pointer(map_), _namespace, unsafe.Pointer(map_2), _namespace2)
}

// RenameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace is an exported wrapper for the private method _renameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace.
func (d DvtVMUDirectedGraph) RenameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace(map_ *uint32, _namespace uint32, map_2 *uint32, _namespace2 uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_renameWithNodeMap:nodeNamespace:edgeMap:edgeNamespace:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_renameWithNodeMap:nodeNamespace:edgeMap:edgeNamespace:"}
		return err
	}
	d._renameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace(map_, _namespace, map_2, _namespace2)
	return nil
}

// CanRenameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace reports whether the receiver responds to the private selector _renameWithNodeMap:nodeNamespace:edgeMap:edgeNamespace:.
func (d DvtVMUDirectedGraph) CanRenameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_renameWithNodeMap:nodeNamespace:edgeMap:edgeNamespace:"))
}
func (d DvtVMUDirectedGraph) EnumerateNodesWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateNodesWithBlock:"), block)
	return rv
}
func (d DvtVMUDirectedGraph) ReverseEnumerateNodesWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("reverseEnumerateNodesWithBlock:"), block)
	return rv
}
func (d DvtVMUDirectedGraph) EnumerateMembersOfGroupNodeWithBlock(node uint32, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateMembersOfGroupNode:withBlock:"), node, block)
	return rv
}
func (d DvtVMUDirectedGraph) ParentGroupForNode(node uint32) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("parentGroupForNode:"), node)
	return rv
}
func (d DvtVMUDirectedGraph) EnumerateEdgesWithBlock(block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateEdgesWithBlock:"), block)
	return rv
}
func (d DvtVMUDirectedGraph) _internalAccessRawEdgesWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_internalAccessRawEdgesWithBlock:"), block)
}

// InternalAccessRawEdgesWithBlock is an exported wrapper for the private method _internalAccessRawEdgesWithBlock.
func (d DvtVMUDirectedGraph) InternalAccessRawEdgesWithBlock(block unsafe.Pointer) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_internalAccessRawEdgesWithBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_internalAccessRawEdgesWithBlock:"}
		return err
	}
	d._internalAccessRawEdgesWithBlock(block)
	return nil
}

// CanInternalAccessRawEdgesWithBlock reports whether the receiver responds to the private selector _internalAccessRawEdgesWithBlock:.
func (d DvtVMUDirectedGraph) CanInternalAccessRawEdgesWithBlock() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_internalAccessRawEdgesWithBlock:"))
}
func (d DvtVMUDirectedGraph) _internalEnumerateEdgesOfNodeWithBlock(node uint32, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_internalEnumerateEdgesOfNode:withBlock:"), node, block)
	return rv
}

// InternalEnumerateEdgesOfNodeWithBlock is an exported wrapper for the private method _internalEnumerateEdgesOfNodeWithBlock.
func (d DvtVMUDirectedGraph) InternalEnumerateEdgesOfNodeWithBlock(node uint32, block unsafe.Pointer) (uint32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_internalEnumerateEdgesOfNode:withBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_internalEnumerateEdgesOfNode:withBlock:"}
		return 0, err
	}
	return d._internalEnumerateEdgesOfNodeWithBlock(node, block), nil
}

// CanInternalEnumerateEdgesOfNodeWithBlock reports whether the receiver responds to the private selector _internalEnumerateEdgesOfNode:withBlock:.
func (d DvtVMUDirectedGraph) CanInternalEnumerateEdgesOfNodeWithBlock() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_internalEnumerateEdgesOfNode:withBlock:"))
}
func (d DvtVMUDirectedGraph) EnumerateEdgesOfNodeWithBlock(node uint32, block unsafe.Pointer) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateEdgesOfNode:withBlock:"), node, block)
	return rv
}
func (d DvtVMUDirectedGraph) WithNodeMarkingMap(map_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("withNodeMarkingMap:"), map_)
}
func (d DvtVMUDirectedGraph) WithEdgeMarkingMap(map_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("withEdgeMarkingMap:"), map_)
}
func (d DvtVMUDirectedGraph) _dfsCoreColorsVisitBlockExamineBlock(core uint32, colors string, block unsafe.Pointer, block2 unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_dfsCore:colors:visitBlock:examineBlock:"), core, unsafe.Pointer(unsafe.StringData(colors+"\x00")), block, block2)
}

// DfsCoreColorsVisitBlockExamineBlock is an exported wrapper for the private method _dfsCoreColorsVisitBlockExamineBlock.
func (d DvtVMUDirectedGraph) DfsCoreColorsVisitBlockExamineBlock(core uint32, colors string, block unsafe.Pointer, block2 unsafe.Pointer) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_dfsCore:colors:visitBlock:examineBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dfsCore:colors:visitBlock:examineBlock:"}
		return err
	}
	d._dfsCoreColorsVisitBlockExamineBlock(core, colors, block, block2)
	return nil
}

// CanDfsCoreColorsVisitBlockExamineBlock reports whether the receiver responds to the private selector _dfsCore:colors:visitBlock:examineBlock:.
func (d DvtVMUDirectedGraph) CanDfsCoreColorsVisitBlockExamineBlock() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_dfsCore:colors:visitBlock:examineBlock:"))
}
func (d DvtVMUDirectedGraph) _bfsCoreColorsVisitBlockExamineBlock(core uint32, colors string, block unsafe.Pointer, block2 unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_bfsCore:colors:visitBlock:examineBlock:"), core, unsafe.Pointer(unsafe.StringData(colors+"\x00")), block, block2)
}

// BfsCoreColorsVisitBlockExamineBlock is an exported wrapper for the private method _bfsCoreColorsVisitBlockExamineBlock.
func (d DvtVMUDirectedGraph) BfsCoreColorsVisitBlockExamineBlock(core uint32, colors string, block unsafe.Pointer, block2 unsafe.Pointer) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_bfsCore:colors:visitBlock:examineBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_bfsCore:colors:visitBlock:examineBlock:"}
		return err
	}
	d._bfsCoreColorsVisitBlockExamineBlock(core, colors, block, block2)
	return nil
}

// CanBfsCoreColorsVisitBlockExamineBlock reports whether the receiver responds to the private selector _bfsCore:colors:visitBlock:examineBlock:.
func (d DvtVMUDirectedGraph) CanBfsCoreColorsVisitBlockExamineBlock() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_bfsCore:colors:visitBlock:examineBlock:"))
}
func (d DvtVMUDirectedGraph) _searchMainLoopAction(loop uint32, action unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_searchMainLoop:action:"), loop, action)
}

// SearchMainLoopAction is an exported wrapper for the private method _searchMainLoopAction.
func (d DvtVMUDirectedGraph) SearchMainLoopAction(loop uint32, action unsafe.Pointer) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_searchMainLoop:action:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_searchMainLoop:action:"}
		return err
	}
	d._searchMainLoopAction(loop, action)
	return nil
}

// CanSearchMainLoopAction reports whether the receiver responds to the private selector _searchMainLoop:action:.
func (d DvtVMUDirectedGraph) CanSearchMainLoopAction() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_searchMainLoop:action:"))
}
func (d DvtVMUDirectedGraph) DepthFirstSearchNodeVisitBlockEdgeVisitBlock(search uint32, block unsafe.Pointer, block2 unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("depthFirstSearch:nodeVisitBlock:edgeVisitBlock:"), search, block, block2)
}
func (d DvtVMUDirectedGraph) BreadthFirstSearchNodeVisitBlockEdgeVisitBlock(search uint32, block unsafe.Pointer, block2 unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("breadthFirstSearch:nodeVisitBlock:edgeVisitBlock:"), search, block, block2)
}
func (d DvtVMUDirectedGraph) _reorderEdgesNaturally() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_reorderEdgesNaturally"))
}

// ReorderEdgesNaturally is an exported wrapper for the private method _reorderEdgesNaturally.
func (d DvtVMUDirectedGraph) ReorderEdgesNaturally() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_reorderEdgesNaturally")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_reorderEdgesNaturally"}
		return err
	}
	d._reorderEdgesNaturally()
	return nil
}

// CanReorderEdgesNaturally reports whether the receiver responds to the private selector _reorderEdgesNaturally.
func (d DvtVMUDirectedGraph) CanReorderEdgesNaturally() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_reorderEdgesNaturally"))
}
func (d DvtVMUDirectedGraph) _dumpAdjacencyList() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_dumpAdjacencyList"))
}

// DumpAdjacencyList is an exported wrapper for the private method _dumpAdjacencyList.
func (d DvtVMUDirectedGraph) DumpAdjacencyList() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_dumpAdjacencyList")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dumpAdjacencyList"}
		return err
	}
	d._dumpAdjacencyList()
	return nil
}

// CanDumpAdjacencyList reports whether the receiver responds to the private selector _dumpAdjacencyList.
func (d DvtVMUDirectedGraph) CanDumpAdjacencyList() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_dumpAdjacencyList"))
}
func (d DvtVMUDirectedGraph) InvertEdges() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("invertEdges"))
}
func (d DvtVMUDirectedGraph) SubgraphWithMarkedNodes(nodes unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("subgraphWithMarkedNodes:"), nodes)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDirectedGraph) RenormalizedGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("renormalizedGraph"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDirectedGraph) InvertedGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("invertedGraph"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDirectedGraph) InitWithNodes(nodes uint32) DvtVMUDirectedGraph {
	rv := objc.SendIfResponds[DvtVMUDirectedGraph](d.ID, objc.Sel("initWithNodes:"), nodes)
	return rv
}
func (d DvtVMUDirectedGraph) InitWithPlistRepresentation(representation objectivec.IObject) DvtVMUDirectedGraph {
	rv := objc.SendIfResponds[DvtVMUDirectedGraph](d.ID, objc.Sel("initWithPlistRepresentation:"), representation)
	return rv
}
func (d DvtVMUDirectedGraph) InitWithPlistRepresentationError(representation objectivec.IObject) (DvtVMUDirectedGraph, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](d.ID, objc.Sel("initWithPlistRepresentation:error:"), representation, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(DvtVMUDirectedGraph), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUDirectedGraphFromID(rv), nil

}
func (d DvtVMUDirectedGraph) InitWithArchivedVersionOptionsDiskLogsError(archived objectivec.IObject, version int64, options uint64, logs objectivec.IObject) (DvtVMUDirectedGraph, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](d.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:"), archived, version, options, logs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(DvtVMUDirectedGraph), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUDirectedGraphFromID(rv), nil

}

func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) _archivedBytesLengthOptions(bytes []byte, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("_archivedBytes:length:options:"), objc.BytesPointer(bytes), uint(len(bytes)), options)
	return objectivec.Object{ID: rv}
}

// ArchivedBytesLengthOptions is an exported wrapper for the private method _archivedBytesLengthOptions.
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) ArchivedBytesLengthOptions(bytes []byte, options uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("_archivedBytes:length:options:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_archivedBytes:length:options:"}
		return nil, err
	}
	return _DvtVMUDirectedGraphClass._archivedBytesLengthOptions(bytes, options), nil
}

// CanArchivedBytesLengthOptions reports whether the receiver responds to the private selector _archivedBytes:length:options:.
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) CanArchivedBytesLengthOptions() bool {
	return objc.RespondsToSelector(objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("_archivedBytes:length:options:"))
}
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) _copyUnarchivedLengthOptions(unarchived objectivec.IObject, length *uint64, options uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("_copyUnarchived:length:options:"), unarchived, unsafe.Pointer(length), options)
	return rv
}

// CopyUnarchivedLengthOptions is an exported wrapper for the private method _copyUnarchivedLengthOptions.
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) CopyUnarchivedLengthOptions(unarchived objectivec.IObject, length *uint64, options uint64) (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("_copyUnarchived:length:options:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_copyUnarchived:length:options:"}
		return nil, err
	}
	return _DvtVMUDirectedGraphClass._copyUnarchivedLengthOptions(unarchived, length, options), nil
}

// CanCopyUnarchivedLengthOptions reports whether the receiver responds to the private selector _copyUnarchived:length:options:.
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) CanCopyUnarchivedLengthOptions() bool {
	return objc.RespondsToSelector(objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("_copyUnarchived:length:options:"))
}
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) _archivedObjectOptions(object objectivec.IObject, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("_archivedObject:options:"), object, options)
	return objectivec.Object{ID: rv}
}

// ArchivedObjectOptions is an exported wrapper for the private method _archivedObjectOptions.
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) ArchivedObjectOptions(object objectivec.IObject, options uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("_archivedObject:options:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_archivedObject:options:"}
		return nil, err
	}
	return _DvtVMUDirectedGraphClass._archivedObjectOptions(object, options), nil
}

// CanArchivedObjectOptions reports whether the receiver responds to the private selector _archivedObject:options:.
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) CanArchivedObjectOptions() bool {
	return objc.RespondsToSelector(objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("_archivedObject:options:"))
}
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) _unarchivedObjectOfClassOptions(object objectivec.IObject, _class objectivec.Class, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("_unarchivedObject:ofClass:options:"), object, _class, options)
	return objectivec.Object{ID: rv}
}

// UnarchivedObjectOfClassOptions is an exported wrapper for the private method _unarchivedObjectOfClassOptions.
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) UnarchivedObjectOfClassOptions(object objectivec.IObject, _class objectivec.Class, options uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("_unarchivedObject:ofClass:options:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_unarchivedObject:ofClass:options:"}
		return nil, err
	}
	return _DvtVMUDirectedGraphClass._unarchivedObjectOfClassOptions(object, _class, options), nil
}

// CanUnarchivedObjectOfClassOptions reports whether the receiver responds to the private selector _unarchivedObject:ofClass:options:.
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) CanUnarchivedObjectOfClassOptions() bool {
	return objc.RespondsToSelector(objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("_unarchivedObject:ofClass:options:"))
}
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) _unarchivedObjectOfClassesOptions(object objectivec.IObject, classes objectivec.IObject, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("_unarchivedObject:ofClasses:options:"), object, classes, options)
	return objectivec.Object{ID: rv}
}

// UnarchivedObjectOfClassesOptions is an exported wrapper for the private method _unarchivedObjectOfClassesOptions.
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) UnarchivedObjectOfClassesOptions(object objectivec.IObject, classes objectivec.IObject, options uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("_unarchivedObject:ofClasses:options:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_unarchivedObject:ofClasses:options:"}
		return nil, err
	}
	return _DvtVMUDirectedGraphClass._unarchivedObjectOfClassesOptions(object, classes, options), nil
}

// CanUnarchivedObjectOfClassesOptions reports whether the receiver responds to the private selector _unarchivedObject:ofClasses:options:.
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) CanUnarchivedObjectOfClassesOptions() bool {
	return objc.RespondsToSelector(objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("_unarchivedObject:ofClasses:options:"))
}
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) DirectedGraphWithDataError(data objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("directedGraphWithData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) EncapsulateDataToWithSupplementalDataTagErrorDataGeneratorBlock(data objectivec.IObject, to objectivec.IObject, tag string, error_ []objectivec.IObject, block unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("encapsulateData:to:withSupplementalDataTag:error:dataGeneratorBlock:"), data, to, unsafe.Pointer(unsafe.StringData(tag+"\x00")), objectivec.IObjectSliceToNSArray(error_), block)
	return rv
}

func (d DvtVMUDirectedGraph) Inverted() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("inverted"))
	return rv
}
func (d DvtVMUDirectedGraph) SetInverted(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInverted:"), value)
}
func (d DvtVMUDirectedGraph) AdditionalProperties() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("additionalProperties"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DvtVMUDirectedGraph) SetAdditionalProperties(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAdditionalProperties:"), value)
}
func (d DvtVMUDirectedGraph) NodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeCount"))
	return rv
}
func (d DvtVMUDirectedGraph) EdgeCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("edgeCount"))
	return rv
}
func (d DvtVMUDirectedGraph) NodeNamespaceSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeNamespaceSize"))
	return rv
}
func (d DvtVMUDirectedGraph) EdgeNamespaceSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("edgeNamespaceSize"))
	return rv
}
func (d DvtVMUDirectedGraph) GraphIs64bit() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("graphIs64bit"))
	return rv
}
func (d DvtVMUDirectedGraph) PointerSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("pointerSize"))
	return rv
}
