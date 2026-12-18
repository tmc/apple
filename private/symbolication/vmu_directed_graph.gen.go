// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUDirectedGraph] class.
var (
	_VMUDirectedGraphClass     VMUDirectedGraphClass
	_VMUDirectedGraphClassOnce sync.Once
)

func getVMUDirectedGraphClass() VMUDirectedGraphClass {
	_VMUDirectedGraphClassOnce.Do(func() {
		_VMUDirectedGraphClass = VMUDirectedGraphClass{class: objc.GetClass("VMUDirectedGraph")}
	})
	return _VMUDirectedGraphClass
}

// GetVMUDirectedGraphClass returns the class object for VMUDirectedGraph.
func GetVMUDirectedGraphClass() VMUDirectedGraphClass {
	return getVMUDirectedGraphClass()
}

type VMUDirectedGraphClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUDirectedGraphClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUDirectedGraphClass) Alloc() VMUDirectedGraph {
	rv := objc.SendIfResponds[VMUDirectedGraph](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUDirectedGraph._adjustAdjacencyMap]
//   - [VMUDirectedGraph._bfsCoreColorsVisitBlockExamineBlock]
//   - [VMUDirectedGraph._dfsCoreColorsVisitBlockExamineBlock]
//   - [VMUDirectedGraph._dumpAdjacencyList]
//   - [VMUDirectedGraph._faultDeadNodeMap]
//   - [VMUDirectedGraph._internalAccessRawEdgesWithBlock]
//   - [VMUDirectedGraph._internalEnumerateEdgesOfNodeWithBlock]
//   - [VMUDirectedGraph._removeEdges]
//   - [VMUDirectedGraph._renameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace]
//   - [VMUDirectedGraph._renormalize]
//   - [VMUDirectedGraph._reorderEdgesNaturally]
//   - [VMUDirectedGraph._searchMainLoopAction]
//   - [VMUDirectedGraph.AddEdgeFromNodeToNode]
//   - [VMUDirectedGraph.AddGroupNodeForNodesCount]
//   - [VMUDirectedGraph.AddNode]
//   - [VMUDirectedGraph.AdditionalProperties]
//   - [VMUDirectedGraph.SetAdditionalProperties]
//   - [VMUDirectedGraph.ArchiveDictionaryRepresentationOptions]
//   - [VMUDirectedGraph.BreadthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [VMUDirectedGraph.DeadNodeMap]
//   - [VMUDirectedGraph.DecapsulateIPSheaderInDataError]
//   - [VMUDirectedGraph.DecapsulatePlistDataError]
//   - [VMUDirectedGraph.DecapsulateSupplementalDataForTag]
//   - [VMUDirectedGraph.DepthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [VMUDirectedGraph.EdgeCount]
//   - [VMUDirectedGraph.EdgeNamespaceSize]
//   - [VMUDirectedGraph.EnumerateEdgesOfNodeWithBlock]
//   - [VMUDirectedGraph.EnumerateEdgesWithBlock]
//   - [VMUDirectedGraph.EnumerateMembersOfGroupNodeWithBlock]
//   - [VMUDirectedGraph.EnumerateNodesWithBlock]
//   - [VMUDirectedGraph.GraphIs64bit]
//   - [VMUDirectedGraph.InvertEdges]
//   - [VMUDirectedGraph.Inverted]
//   - [VMUDirectedGraph.SetInverted]
//   - [VMUDirectedGraph.InvertedGraph]
//   - [VMUDirectedGraph.IsNodePresent]
//   - [VMUDirectedGraph.NodeCount]
//   - [VMUDirectedGraph.NodeNamespaceSize]
//   - [VMUDirectedGraph.ParentGroupForNode]
//   - [VMUDirectedGraph.PlistRepresentationWithOptions]
//   - [VMUDirectedGraph.PlistRepresentationWithOptionsFromOriginalMemgraph]
//   - [VMUDirectedGraph.PointerSize]
//   - [VMUDirectedGraph.RemoveMarkedEdges]
//   - [VMUDirectedGraph.RemoveMarkedNodes]
//   - [VMUDirectedGraph.RenormalizedGraph]
//   - [VMUDirectedGraph.ReverseEnumerateNodesWithBlock]
//   - [VMUDirectedGraph.SetGraphCompatibilityVersion]
//   - [VMUDirectedGraph.SetGraphVersion]
//   - [VMUDirectedGraph.SubgraphWithMarkedNodes]
//   - [VMUDirectedGraph.UngroupNode]
//   - [VMUDirectedGraph.WithEdgeMarkingMap]
//   - [VMUDirectedGraph.WithNodeMarkingMap]
//   - [VMUDirectedGraph.InitWithArchivedVersionOptionsDiskLogsError]
//   - [VMUDirectedGraph.InitWithNodes]
//   - [VMUDirectedGraph.InitWithPlistRepresentation]
//   - [VMUDirectedGraph.InitWithPlistRepresentationError]
type VMUDirectedGraph struct {
	objectivec.Object
}

// VMUDirectedGraphFromID constructs a [VMUDirectedGraph] from an objc.ID.
func VMUDirectedGraphFromID(id objc.ID) VMUDirectedGraph {
	return VMUDirectedGraph{objectivec.Object{ID: id}}
}

// Ensure VMUDirectedGraph implements IVMUDirectedGraph.
var _ IVMUDirectedGraph = VMUDirectedGraph{}

// An interface definition for the [VMUDirectedGraph] class.
//
// # Methods
//
//   - [IVMUDirectedGraph._adjustAdjacencyMap]
//   - [IVMUDirectedGraph._bfsCoreColorsVisitBlockExamineBlock]
//   - [IVMUDirectedGraph._dfsCoreColorsVisitBlockExamineBlock]
//   - [IVMUDirectedGraph._dumpAdjacencyList]
//   - [IVMUDirectedGraph._faultDeadNodeMap]
//   - [IVMUDirectedGraph._internalAccessRawEdgesWithBlock]
//   - [IVMUDirectedGraph._internalEnumerateEdgesOfNodeWithBlock]
//   - [IVMUDirectedGraph._removeEdges]
//   - [IVMUDirectedGraph._renameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace]
//   - [IVMUDirectedGraph._renormalize]
//   - [IVMUDirectedGraph._reorderEdgesNaturally]
//   - [IVMUDirectedGraph._searchMainLoopAction]
//   - [IVMUDirectedGraph.AddEdgeFromNodeToNode]
//   - [IVMUDirectedGraph.AddGroupNodeForNodesCount]
//   - [IVMUDirectedGraph.AddNode]
//   - [IVMUDirectedGraph.AdditionalProperties]
//   - [IVMUDirectedGraph.SetAdditionalProperties]
//   - [IVMUDirectedGraph.ArchiveDictionaryRepresentationOptions]
//   - [IVMUDirectedGraph.BreadthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [IVMUDirectedGraph.DeadNodeMap]
//   - [IVMUDirectedGraph.DecapsulateIPSheaderInDataError]
//   - [IVMUDirectedGraph.DecapsulatePlistDataError]
//   - [IVMUDirectedGraph.DecapsulateSupplementalDataForTag]
//   - [IVMUDirectedGraph.DepthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [IVMUDirectedGraph.EdgeCount]
//   - [IVMUDirectedGraph.EdgeNamespaceSize]
//   - [IVMUDirectedGraph.EnumerateEdgesOfNodeWithBlock]
//   - [IVMUDirectedGraph.EnumerateEdgesWithBlock]
//   - [IVMUDirectedGraph.EnumerateMembersOfGroupNodeWithBlock]
//   - [IVMUDirectedGraph.EnumerateNodesWithBlock]
//   - [IVMUDirectedGraph.GraphIs64bit]
//   - [IVMUDirectedGraph.InvertEdges]
//   - [IVMUDirectedGraph.Inverted]
//   - [IVMUDirectedGraph.SetInverted]
//   - [IVMUDirectedGraph.InvertedGraph]
//   - [IVMUDirectedGraph.IsNodePresent]
//   - [IVMUDirectedGraph.NodeCount]
//   - [IVMUDirectedGraph.NodeNamespaceSize]
//   - [IVMUDirectedGraph.ParentGroupForNode]
//   - [IVMUDirectedGraph.PlistRepresentationWithOptions]
//   - [IVMUDirectedGraph.PlistRepresentationWithOptionsFromOriginalMemgraph]
//   - [IVMUDirectedGraph.PointerSize]
//   - [IVMUDirectedGraph.RemoveMarkedEdges]
//   - [IVMUDirectedGraph.RemoveMarkedNodes]
//   - [IVMUDirectedGraph.RenormalizedGraph]
//   - [IVMUDirectedGraph.ReverseEnumerateNodesWithBlock]
//   - [IVMUDirectedGraph.SetGraphCompatibilityVersion]
//   - [IVMUDirectedGraph.SetGraphVersion]
//   - [IVMUDirectedGraph.SubgraphWithMarkedNodes]
//   - [IVMUDirectedGraph.UngroupNode]
//   - [IVMUDirectedGraph.WithEdgeMarkingMap]
//   - [IVMUDirectedGraph.WithNodeMarkingMap]
//   - [IVMUDirectedGraph.InitWithArchivedVersionOptionsDiskLogsError]
//   - [IVMUDirectedGraph.InitWithNodes]
//   - [IVMUDirectedGraph.InitWithPlistRepresentation]
//   - [IVMUDirectedGraph.InitWithPlistRepresentationError]
type IVMUDirectedGraph interface {
	objectivec.IObject

	// Topic: Methods

	_adjustAdjacencyMap() bool
	_bfsCoreColorsVisitBlockExamineBlock(core uint32, colors string, block VoidHandler, block2 VoidHandler)
	_dfsCoreColorsVisitBlockExamineBlock(core uint32, colors string, block VoidHandler, block2 VoidHandler)
	_dumpAdjacencyList()
	_faultDeadNodeMap()
	_internalAccessRawEdgesWithBlock(block VoidHandler)
	_internalEnumerateEdgesOfNodeWithBlock(node uint32, block VoidHandler) uint32
	_removeEdges(edges VoidHandler)
	_renameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace(map_ *uint32, namespace uint32, map_2 *uint32, namespace2 uint32)
	_renormalize()
	_reorderEdgesNaturally()
	_searchMainLoopAction(loop uint32, action VoidHandler)
	AddEdgeFromNodeToNode(node uint32, node2 uint32) uint32
	AddGroupNodeForNodesCount(nodes []uint32, count uint32) uint32
	AddNode() uint32
	AdditionalProperties() foundation.INSDictionary
	SetAdditionalProperties(value foundation.INSDictionary)
	ArchiveDictionaryRepresentationOptions(representation objectivec.IObject, options uint64)
	BreadthFirstSearchNodeVisitBlockEdgeVisitBlock(search uint32, block VoidHandler, block2 VoidHandler)
	DeadNodeMap() unsafe.Pointer
	DecapsulateIPSheaderInDataError(data objectivec.IObject) (objectivec.IObject, error)
	DecapsulatePlistDataError(data objectivec.IObject) (objectivec.IObject, error)
	DecapsulateSupplementalDataForTag(data objectivec.IObject, tag string) objectivec.IObject
	DepthFirstSearchNodeVisitBlockEdgeVisitBlock(search uint32, block VoidHandler, block2 VoidHandler)
	EdgeCount() uint32
	EdgeNamespaceSize() uint32
	EnumerateEdgesOfNodeWithBlock(node uint32, block VoidHandler) uint32
	EnumerateEdgesWithBlock(block VoidHandler) uint32
	EnumerateMembersOfGroupNodeWithBlock(node uint32, block VoidHandler) uint32
	EnumerateNodesWithBlock(block VoidHandler) uint32
	GraphIs64bit() bool
	InvertEdges()
	Inverted() bool
	SetInverted(value bool)
	InvertedGraph() objectivec.IObject
	IsNodePresent(present uint32) bool
	NodeCount() uint32
	NodeNamespaceSize() uint32
	ParentGroupForNode(node uint32) uint32
	PlistRepresentationWithOptions(options uint64) objectivec.IObject
	PlistRepresentationWithOptionsFromOriginalMemgraph(options uint64, memgraph objectivec.IObject) objectivec.IObject
	PointerSize() uint32
	RemoveMarkedEdges(edges unsafe.Pointer)
	RemoveMarkedNodes(nodes unsafe.Pointer)
	RenormalizedGraph() objectivec.IObject
	ReverseEnumerateNodesWithBlock(block VoidHandler) uint32
	SetGraphCompatibilityVersion(version int64)
	SetGraphVersion(version int64)
	SubgraphWithMarkedNodes(nodes unsafe.Pointer) objectivec.IObject
	UngroupNode(node uint32)
	WithEdgeMarkingMap(map_ VoidHandler)
	WithNodeMarkingMap(map_ VoidHandler)
	InitWithArchivedVersionOptionsDiskLogsError(archived objectivec.IObject, version int64, options uint64, logs objectivec.IObject) (VMUDirectedGraph, error)
	InitWithNodes(nodes uint32) VMUDirectedGraph
	InitWithPlistRepresentation(representation objectivec.IObject) VMUDirectedGraph
	InitWithPlistRepresentationError(representation objectivec.IObject) (VMUDirectedGraph, error)
}

// Init initializes the instance.
func (v VMUDirectedGraph) Init() VMUDirectedGraph {
	rv := objc.SendIfResponds[VMUDirectedGraph](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUDirectedGraph) Autorelease() VMUDirectedGraph {
	rv := objc.SendIfResponds[VMUDirectedGraph](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUDirectedGraph creates a new VMUDirectedGraph instance.
func NewVMUDirectedGraph() VMUDirectedGraph {
	class := getVMUDirectedGraphClass()
	rv := objc.SendIfResponds[VMUDirectedGraph](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUDirectedGraphWithArchivedVersionOptionsDiskLogsError(archived objectivec.IObject, version int64, options uint64, logs objectivec.IObject) (VMUDirectedGraph, error) {
	var errorPtr objc.ID
	instance := getVMUDirectedGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUDirectedGraph{}, &objc.UnrecognizedSelectorError{Selector: "initWithArchived:version:options:diskLogs:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:"), archived, version, options, logs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUDirectedGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUDirectedGraph{}, objc.ErrInitFailed
	}
	return VMUDirectedGraphFromID(rv), nil
}

func NewVMUDirectedGraphWithNodes(nodes uint32) VMUDirectedGraph {
	instance := getVMUDirectedGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithNodes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUDirectedGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodes:"), nodes)
	return VMUDirectedGraphFromID(rv)
}

func NewVMUDirectedGraphWithPlistRepresentation(representation objectivec.IObject) VMUDirectedGraph {
	instance := getVMUDirectedGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlistRepresentation:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUDirectedGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:"), representation)
	return VMUDirectedGraphFromID(rv)
}

func NewVMUDirectedGraphWithPlistRepresentationError(representation objectivec.IObject) (VMUDirectedGraph, error) {
	var errorPtr objc.ID
	instance := getVMUDirectedGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlistRepresentation:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUDirectedGraph{}, &objc.UnrecognizedSelectorError{Selector: "initWithPlistRepresentation:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:error:"), representation, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUDirectedGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUDirectedGraph{}, objc.ErrInitFailed
	}
	return VMUDirectedGraphFromID(rv), nil
}

func (v VMUDirectedGraph) _adjustAdjacencyMap() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_adjustAdjacencyMap"))
	return rv
}

// AdjustAdjacencyMap is an exported wrapper for the private method _adjustAdjacencyMap.
func (v VMUDirectedGraph) AdjustAdjacencyMap() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_adjustAdjacencyMap")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_adjustAdjacencyMap"}
		return false, err
	}
	return v._adjustAdjacencyMap(), nil
}

// CanAdjustAdjacencyMap reports whether the receiver responds to the private selector _adjustAdjacencyMap.
func (v VMUDirectedGraph) CanAdjustAdjacencyMap() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_adjustAdjacencyMap"))
}
func (v VMUDirectedGraph) _bfsCoreColorsVisitBlockExamineBlock(core uint32, colors string, block VoidHandler, block2 VoidHandler) {
	_block2, _ := NewVoidBlock(block)
	_block3, _ := NewVoidBlock(block2)
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_bfsCore:colors:visitBlock:examineBlock:"), core, unsafe.Pointer(unsafe.StringData(colors+"\x00")), _block2, _block3)
}

// BfsCoreColorsVisitBlockExamineBlock is an exported wrapper for the private method _bfsCoreColorsVisitBlockExamineBlock.
func (v VMUDirectedGraph) BfsCoreColorsVisitBlockExamineBlock(core uint32, colors string, block VoidHandler, block2 VoidHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_bfsCore:colors:visitBlock:examineBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_bfsCore:colors:visitBlock:examineBlock:"}
		return err
	}
	v._bfsCoreColorsVisitBlockExamineBlock(core, colors, block, block2)
	return nil
}

// CanBfsCoreColorsVisitBlockExamineBlock reports whether the receiver responds to the private selector _bfsCore:colors:visitBlock:examineBlock:.
func (v VMUDirectedGraph) CanBfsCoreColorsVisitBlockExamineBlock() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_bfsCore:colors:visitBlock:examineBlock:"))
}
func (v VMUDirectedGraph) _dfsCoreColorsVisitBlockExamineBlock(core uint32, colors string, block VoidHandler, block2 VoidHandler) {
	_block2, _ := NewVoidBlock(block)
	_block3, _ := NewVoidBlock(block2)
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_dfsCore:colors:visitBlock:examineBlock:"), core, unsafe.Pointer(unsafe.StringData(colors+"\x00")), _block2, _block3)
}

// DfsCoreColorsVisitBlockExamineBlock is an exported wrapper for the private method _dfsCoreColorsVisitBlockExamineBlock.
func (v VMUDirectedGraph) DfsCoreColorsVisitBlockExamineBlock(core uint32, colors string, block VoidHandler, block2 VoidHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_dfsCore:colors:visitBlock:examineBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dfsCore:colors:visitBlock:examineBlock:"}
		return err
	}
	v._dfsCoreColorsVisitBlockExamineBlock(core, colors, block, block2)
	return nil
}

// CanDfsCoreColorsVisitBlockExamineBlock reports whether the receiver responds to the private selector _dfsCore:colors:visitBlock:examineBlock:.
func (v VMUDirectedGraph) CanDfsCoreColorsVisitBlockExamineBlock() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_dfsCore:colors:visitBlock:examineBlock:"))
}
func (v VMUDirectedGraph) _dumpAdjacencyList() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_dumpAdjacencyList"))
}

// DumpAdjacencyList is an exported wrapper for the private method _dumpAdjacencyList.
func (v VMUDirectedGraph) DumpAdjacencyList() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_dumpAdjacencyList")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dumpAdjacencyList"}
		return err
	}
	v._dumpAdjacencyList()
	return nil
}

// CanDumpAdjacencyList reports whether the receiver responds to the private selector _dumpAdjacencyList.
func (v VMUDirectedGraph) CanDumpAdjacencyList() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_dumpAdjacencyList"))
}
func (v VMUDirectedGraph) _faultDeadNodeMap() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_faultDeadNodeMap"))
}

// FaultDeadNodeMap is an exported wrapper for the private method _faultDeadNodeMap.
func (v VMUDirectedGraph) FaultDeadNodeMap() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_faultDeadNodeMap")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_faultDeadNodeMap"}
		return err
	}
	v._faultDeadNodeMap()
	return nil
}

// CanFaultDeadNodeMap reports whether the receiver responds to the private selector _faultDeadNodeMap.
func (v VMUDirectedGraph) CanFaultDeadNodeMap() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_faultDeadNodeMap"))
}
func (v VMUDirectedGraph) _internalAccessRawEdgesWithBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_internalAccessRawEdgesWithBlock:"), _block0)
}

// InternalAccessRawEdgesWithBlock is an exported wrapper for the private method _internalAccessRawEdgesWithBlock.
func (v VMUDirectedGraph) InternalAccessRawEdgesWithBlock(block VoidHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_internalAccessRawEdgesWithBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_internalAccessRawEdgesWithBlock:"}
		return err
	}
	v._internalAccessRawEdgesWithBlock(block)
	return nil
}

// CanInternalAccessRawEdgesWithBlock reports whether the receiver responds to the private selector _internalAccessRawEdgesWithBlock:.
func (v VMUDirectedGraph) CanInternalAccessRawEdgesWithBlock() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_internalAccessRawEdgesWithBlock:"))
}
func (v VMUDirectedGraph) _internalEnumerateEdgesOfNodeWithBlock(node uint32, block VoidHandler) uint32 {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("_internalEnumerateEdgesOfNode:withBlock:"), node, _block1)
	return rv
}

// InternalEnumerateEdgesOfNodeWithBlock is an exported wrapper for the private method _internalEnumerateEdgesOfNodeWithBlock.
func (v VMUDirectedGraph) InternalEnumerateEdgesOfNodeWithBlock(node uint32, block VoidHandler) (uint32, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_internalEnumerateEdgesOfNode:withBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_internalEnumerateEdgesOfNode:withBlock:"}
		return 0, err
	}
	return v._internalEnumerateEdgesOfNodeWithBlock(node, block), nil
}

// CanInternalEnumerateEdgesOfNodeWithBlock reports whether the receiver responds to the private selector _internalEnumerateEdgesOfNode:withBlock:.
func (v VMUDirectedGraph) CanInternalEnumerateEdgesOfNodeWithBlock() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_internalEnumerateEdgesOfNode:withBlock:"))
}
func (v VMUDirectedGraph) _removeEdges(edges VoidHandler) {
	_block0, _ := NewVoidBlock(edges)
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_removeEdges:"), _block0)
}

// RemoveEdges is an exported wrapper for the private method _removeEdges.
func (v VMUDirectedGraph) RemoveEdges(edges VoidHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_removeEdges:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_removeEdges:"}
		return err
	}
	v._removeEdges(edges)
	return nil
}

// CanRemoveEdges reports whether the receiver responds to the private selector _removeEdges:.
func (v VMUDirectedGraph) CanRemoveEdges() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_removeEdges:"))
}
func (v VMUDirectedGraph) _renameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace(map_ *uint32, namespace uint32, map_2 *uint32, namespace2 uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_renameWithNodeMap:nodeNamespace:edgeMap:edgeNamespace:"), unsafe.Pointer(map_), namespace, unsafe.Pointer(map_2), namespace2)
}

// RenameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace is an exported wrapper for the private method _renameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace.
func (v VMUDirectedGraph) RenameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace(map_ *uint32, namespace uint32, map_2 *uint32, namespace2 uint32) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_renameWithNodeMap:nodeNamespace:edgeMap:edgeNamespace:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_renameWithNodeMap:nodeNamespace:edgeMap:edgeNamespace:"}
		return err
	}
	v._renameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace(map_, namespace, map_2, namespace2)
	return nil
}

// CanRenameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace reports whether the receiver responds to the private selector _renameWithNodeMap:nodeNamespace:edgeMap:edgeNamespace:.
func (v VMUDirectedGraph) CanRenameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_renameWithNodeMap:nodeNamespace:edgeMap:edgeNamespace:"))
}
func (v VMUDirectedGraph) _renormalize() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_renormalize"))
}

// Renormalize is an exported wrapper for the private method _renormalize.
func (v VMUDirectedGraph) Renormalize() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_renormalize")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_renormalize"}
		return err
	}
	v._renormalize()
	return nil
}

// CanRenormalize reports whether the receiver responds to the private selector _renormalize.
func (v VMUDirectedGraph) CanRenormalize() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_renormalize"))
}
func (v VMUDirectedGraph) _reorderEdgesNaturally() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_reorderEdgesNaturally"))
}

// ReorderEdgesNaturally is an exported wrapper for the private method _reorderEdgesNaturally.
func (v VMUDirectedGraph) ReorderEdgesNaturally() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_reorderEdgesNaturally")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_reorderEdgesNaturally"}
		return err
	}
	v._reorderEdgesNaturally()
	return nil
}

// CanReorderEdgesNaturally reports whether the receiver responds to the private selector _reorderEdgesNaturally.
func (v VMUDirectedGraph) CanReorderEdgesNaturally() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_reorderEdgesNaturally"))
}
func (v VMUDirectedGraph) _searchMainLoopAction(loop uint32, action VoidHandler) {
	_block1, _ := NewVoidBlock(action)
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_searchMainLoop:action:"), loop, _block1)
}

// SearchMainLoopAction is an exported wrapper for the private method _searchMainLoopAction.
func (v VMUDirectedGraph) SearchMainLoopAction(loop uint32, action VoidHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_searchMainLoop:action:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_searchMainLoop:action:"}
		return err
	}
	v._searchMainLoopAction(loop, action)
	return nil
}

// CanSearchMainLoopAction reports whether the receiver responds to the private selector _searchMainLoop:action:.
func (v VMUDirectedGraph) CanSearchMainLoopAction() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_searchMainLoop:action:"))
}
func (v VMUDirectedGraph) AddEdgeFromNodeToNode(node uint32, node2 uint32) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("addEdgeFromNode:toNode:"), node, node2)
	return rv
}
func (v VMUDirectedGraph) AddGroupNodeForNodesCount(nodes []uint32, count uint32) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("addGroupNodeForNodes:count:"), objc.CArray(nodes), count)
	return rv
}
func (v VMUDirectedGraph) AddNode() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("addNode"))
	return rv
}
func (v VMUDirectedGraph) ArchiveDictionaryRepresentationOptions(representation objectivec.IObject, options uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("archiveDictionaryRepresentation:options:"), representation, options)
}
func (v VMUDirectedGraph) BreadthFirstSearchNodeVisitBlockEdgeVisitBlock(search uint32, block VoidHandler, block2 VoidHandler) {
	_block1, _ := NewVoidBlock(block)
	_block2, _ := NewVoidBlock(block2)
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("breadthFirstSearch:nodeVisitBlock:edgeVisitBlock:"), search, _block1, _block2)
}
func (v VMUDirectedGraph) DeadNodeMap() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("deadNodeMap"))
	return rv
}
func (v VMUDirectedGraph) DecapsulateIPSheaderInDataError(data objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("decapsulateIPSheaderInData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (v VMUDirectedGraph) DecapsulatePlistDataError(data objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("decapsulatePlistData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (v VMUDirectedGraph) DecapsulateSupplementalDataForTag(data objectivec.IObject, tag string) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("decapsulateSupplementalData:forTag:"), data, unsafe.Pointer(unsafe.StringData(tag+"\x00")))
	return objectivec.Object{ID: rv}
}
func (v VMUDirectedGraph) DepthFirstSearchNodeVisitBlockEdgeVisitBlock(search uint32, block VoidHandler, block2 VoidHandler) {
	_block1, _ := NewVoidBlock(block)
	_block2, _ := NewVoidBlock(block2)
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("depthFirstSearch:nodeVisitBlock:edgeVisitBlock:"), search, _block1, _block2)
}
func (v VMUDirectedGraph) EnumerateEdgesOfNodeWithBlock(node uint32, block VoidHandler) uint32 {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateEdgesOfNode:withBlock:"), node, _block1)
	return rv
}
func (v VMUDirectedGraph) EnumerateEdgesWithBlock(block VoidHandler) uint32 {
	_block0, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateEdgesWithBlock:"), _block0)
	return rv
}
func (v VMUDirectedGraph) EnumerateMembersOfGroupNodeWithBlock(node uint32, block VoidHandler) uint32 {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateMembersOfGroupNode:withBlock:"), node, _block1)
	return rv
}
func (v VMUDirectedGraph) EnumerateNodesWithBlock(block VoidHandler) uint32 {
	_block0, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateNodesWithBlock:"), _block0)
	return rv
}
func (v VMUDirectedGraph) InvertEdges() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("invertEdges"))
}
func (v VMUDirectedGraph) InvertedGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("invertedGraph"))
	return objectivec.Object{ID: rv}
}
func (v VMUDirectedGraph) IsNodePresent(present uint32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isNodePresent:"), present)
	return rv
}
func (v VMUDirectedGraph) ParentGroupForNode(node uint32) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("parentGroupForNode:"), node)
	return rv
}
func (v VMUDirectedGraph) PlistRepresentationWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("plistRepresentationWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (v VMUDirectedGraph) PlistRepresentationWithOptionsFromOriginalMemgraph(options uint64, memgraph objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("plistRepresentationWithOptions:fromOriginalMemgraph:"), options, memgraph)
	return objectivec.Object{ID: rv}
}
func (v VMUDirectedGraph) RemoveMarkedEdges(edges unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("removeMarkedEdges:"), edges)
}
func (v VMUDirectedGraph) RemoveMarkedNodes(nodes unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("removeMarkedNodes:"), nodes)
}
func (v VMUDirectedGraph) RenormalizedGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("renormalizedGraph"))
	return objectivec.Object{ID: rv}
}
func (v VMUDirectedGraph) ReverseEnumerateNodesWithBlock(block VoidHandler) uint32 {
	_block0, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("reverseEnumerateNodesWithBlock:"), _block0)
	return rv
}
func (v VMUDirectedGraph) SetGraphCompatibilityVersion(version int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setGraphCompatibilityVersion:"), version)
}
func (v VMUDirectedGraph) SetGraphVersion(version int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setGraphVersion:"), version)
}
func (v VMUDirectedGraph) SubgraphWithMarkedNodes(nodes unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("subgraphWithMarkedNodes:"), nodes)
	return objectivec.Object{ID: rv}
}
func (v VMUDirectedGraph) UngroupNode(node uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("ungroupNode:"), node)
}
func (v VMUDirectedGraph) WithEdgeMarkingMap(map_ VoidHandler) {
	_block0, _ := NewVoidBlock(map_)
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("withEdgeMarkingMap:"), _block0)
}
func (v VMUDirectedGraph) WithNodeMarkingMap(map_ VoidHandler) {
	_block0, _ := NewVoidBlock(map_)
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("withNodeMarkingMap:"), _block0)
}
func (v VMUDirectedGraph) InitWithArchivedVersionOptionsDiskLogsError(archived objectivec.IObject, version int64, options uint64, logs objectivec.IObject) (VMUDirectedGraph, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:"), archived, version, options, logs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUDirectedGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	return VMUDirectedGraphFromID(rv), nil

}
func (v VMUDirectedGraph) InitWithNodes(nodes uint32) VMUDirectedGraph {
	rv := objc.SendIfResponds[VMUDirectedGraph](v.ID, objc.Sel("initWithNodes:"), nodes)
	return rv
}
func (v VMUDirectedGraph) InitWithPlistRepresentation(representation objectivec.IObject) VMUDirectedGraph {
	rv := objc.SendIfResponds[VMUDirectedGraph](v.ID, objc.Sel("initWithPlistRepresentation:"), representation)
	return rv
}
func (v VMUDirectedGraph) InitWithPlistRepresentationError(representation objectivec.IObject) (VMUDirectedGraph, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithPlistRepresentation:error:"), representation, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUDirectedGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	return VMUDirectedGraphFromID(rv), nil

}

func (_VMUDirectedGraphClass VMUDirectedGraphClass) _archivedBytesLengthOptions(bytes []byte, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUDirectedGraphClass.class), objc.Sel("_archivedBytes:length:options:"), objc.BytesPointer(bytes), uint(len(bytes)), options)
	return objectivec.Object{ID: rv}
}

// ArchivedBytesLengthOptions is an exported wrapper for the private method _archivedBytesLengthOptions.
func (_VMUDirectedGraphClass VMUDirectedGraphClass) ArchivedBytesLengthOptions(bytes []byte, options uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_VMUDirectedGraphClass.class), objc.Sel("_archivedBytes:length:options:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_archivedBytes:length:options:"}
		return nil, err
	}
	return _VMUDirectedGraphClass._archivedBytesLengthOptions(bytes, options), nil
}

// CanArchivedBytesLengthOptions reports whether the receiver responds to the private selector _archivedBytes:length:options:.
func (_VMUDirectedGraphClass VMUDirectedGraphClass) CanArchivedBytesLengthOptions() bool {
	return objc.RespondsToSelector(objc.ID(_VMUDirectedGraphClass.class), objc.Sel("_archivedBytes:length:options:"))
}
func (_VMUDirectedGraphClass VMUDirectedGraphClass) _archivedObjectOptions(object objectivec.IObject, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUDirectedGraphClass.class), objc.Sel("_archivedObject:options:"), object, options)
	return objectivec.Object{ID: rv}
}

// ArchivedObjectOptions is an exported wrapper for the private method _archivedObjectOptions.
func (_VMUDirectedGraphClass VMUDirectedGraphClass) ArchivedObjectOptions(object objectivec.IObject, options uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_VMUDirectedGraphClass.class), objc.Sel("_archivedObject:options:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_archivedObject:options:"}
		return nil, err
	}
	return _VMUDirectedGraphClass._archivedObjectOptions(object, options), nil
}

// CanArchivedObjectOptions reports whether the receiver responds to the private selector _archivedObject:options:.
func (_VMUDirectedGraphClass VMUDirectedGraphClass) CanArchivedObjectOptions() bool {
	return objc.RespondsToSelector(objc.ID(_VMUDirectedGraphClass.class), objc.Sel("_archivedObject:options:"))
}
func (_VMUDirectedGraphClass VMUDirectedGraphClass) _copyUnarchivedLengthOptions(unarchived objectivec.IObject, length *uint64, options uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](objc.ID(_VMUDirectedGraphClass.class), objc.Sel("_copyUnarchived:length:options:"), unarchived, unsafe.Pointer(length), options)
	return rv
}

// CopyUnarchivedLengthOptions is an exported wrapper for the private method _copyUnarchivedLengthOptions.
func (_VMUDirectedGraphClass VMUDirectedGraphClass) CopyUnarchivedLengthOptions(unarchived objectivec.IObject, length *uint64, options uint64) (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(objc.ID(_VMUDirectedGraphClass.class), objc.Sel("_copyUnarchived:length:options:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_copyUnarchived:length:options:"}
		return nil, err
	}
	return _VMUDirectedGraphClass._copyUnarchivedLengthOptions(unarchived, length, options), nil
}

// CanCopyUnarchivedLengthOptions reports whether the receiver responds to the private selector _copyUnarchived:length:options:.
func (_VMUDirectedGraphClass VMUDirectedGraphClass) CanCopyUnarchivedLengthOptions() bool {
	return objc.RespondsToSelector(objc.ID(_VMUDirectedGraphClass.class), objc.Sel("_copyUnarchived:length:options:"))
}
func (_VMUDirectedGraphClass VMUDirectedGraphClass) _unarchivedObjectOfClassOptions(object objectivec.IObject, class objc.Class, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUDirectedGraphClass.class), objc.Sel("_unarchivedObject:ofClass:options:"), object, class, options)
	return objectivec.Object{ID: rv}
}

// UnarchivedObjectOfClassOptions is an exported wrapper for the private method _unarchivedObjectOfClassOptions.
func (_VMUDirectedGraphClass VMUDirectedGraphClass) UnarchivedObjectOfClassOptions(object objectivec.IObject, class objc.Class, options uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_VMUDirectedGraphClass.class), objc.Sel("_unarchivedObject:ofClass:options:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_unarchivedObject:ofClass:options:"}
		return nil, err
	}
	return _VMUDirectedGraphClass._unarchivedObjectOfClassOptions(object, class, options), nil
}

// CanUnarchivedObjectOfClassOptions reports whether the receiver responds to the private selector _unarchivedObject:ofClass:options:.
func (_VMUDirectedGraphClass VMUDirectedGraphClass) CanUnarchivedObjectOfClassOptions() bool {
	return objc.RespondsToSelector(objc.ID(_VMUDirectedGraphClass.class), objc.Sel("_unarchivedObject:ofClass:options:"))
}
func (_VMUDirectedGraphClass VMUDirectedGraphClass) _unarchivedObjectOfClassesOptions(object objectivec.IObject, classes objectivec.IObject, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUDirectedGraphClass.class), objc.Sel("_unarchivedObject:ofClasses:options:"), object, classes, options)
	return objectivec.Object{ID: rv}
}

// UnarchivedObjectOfClassesOptions is an exported wrapper for the private method _unarchivedObjectOfClassesOptions.
func (_VMUDirectedGraphClass VMUDirectedGraphClass) UnarchivedObjectOfClassesOptions(object objectivec.IObject, classes objectivec.IObject, options uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_VMUDirectedGraphClass.class), objc.Sel("_unarchivedObject:ofClasses:options:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_unarchivedObject:ofClasses:options:"}
		return nil, err
	}
	return _VMUDirectedGraphClass._unarchivedObjectOfClassesOptions(object, classes, options), nil
}

// CanUnarchivedObjectOfClassesOptions reports whether the receiver responds to the private selector _unarchivedObject:ofClasses:options:.
func (_VMUDirectedGraphClass VMUDirectedGraphClass) CanUnarchivedObjectOfClassesOptions() bool {
	return objc.RespondsToSelector(objc.ID(_VMUDirectedGraphClass.class), objc.Sel("_unarchivedObject:ofClasses:options:"))
}
func (_VMUDirectedGraphClass VMUDirectedGraphClass) DirectedGraphWithDataError(data objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUDirectedGraphClass.class), objc.Sel("directedGraphWithData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_VMUDirectedGraphClass VMUDirectedGraphClass) EncapsulateDataToWithSupplementalDataTagErrorDataGeneratorBlock(data objectivec.IObject, to objectivec.IObject, tag string, error_ *objc.ID, block VoidHandler) bool {
	_block4, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[bool](objc.ID(_VMUDirectedGraphClass.class), objc.Sel("encapsulateData:to:withSupplementalDataTag:error:dataGeneratorBlock:"), data, to, unsafe.Pointer(unsafe.StringData(tag+"\x00")), error_, _block4)
	return rv
}

func (v VMUDirectedGraph) AdditionalProperties() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("additionalProperties"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (v VMUDirectedGraph) SetAdditionalProperties(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAdditionalProperties:"), value)
}
func (v VMUDirectedGraph) EdgeCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("edgeCount"))
	return rv
}
func (v VMUDirectedGraph) EdgeNamespaceSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("edgeNamespaceSize"))
	return rv
}
func (v VMUDirectedGraph) GraphIs64bit() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("graphIs64bit"))
	return rv
}
func (v VMUDirectedGraph) Inverted() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("inverted"))
	return rv
}
func (v VMUDirectedGraph) SetInverted(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setInverted:"), value)
}
func (v VMUDirectedGraph) NodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeCount"))
	return rv
}
func (v VMUDirectedGraph) NodeNamespaceSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeNamespaceSize"))
	return rv
}
func (v VMUDirectedGraph) PointerSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("pointerSize"))
	return rv
}

// _bfsCoreColorsVisitBlockExamineBlockSync is a synchronous wrapper around [VMUDirectedGraph._bfsCoreColorsVisitBlockExamineBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDirectedGraph) _bfsCoreColorsVisitBlockExamineBlockSync(ctx context.Context, core uint32, colors string, block VoidHandler) error {
	done := make(chan struct{}, 1)
	v._bfsCoreColorsVisitBlockExamineBlock(core, colors, block, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// _dfsCoreColorsVisitBlockExamineBlockSync is a synchronous wrapper around [VMUDirectedGraph._dfsCoreColorsVisitBlockExamineBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDirectedGraph) _dfsCoreColorsVisitBlockExamineBlockSync(ctx context.Context, core uint32, colors string, block VoidHandler) error {
	done := make(chan struct{}, 1)
	v._dfsCoreColorsVisitBlockExamineBlock(core, colors, block, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// _internalAccessRawEdgesWithBlockSync is a synchronous wrapper around [VMUDirectedGraph._internalAccessRawEdgesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDirectedGraph) _internalAccessRawEdgesWithBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	v._internalAccessRawEdgesWithBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// _internalEnumerateEdgesOfNodeWithBlockSync is a synchronous wrapper around [VMUDirectedGraph._internalEnumerateEdgesOfNodeWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDirectedGraph) _internalEnumerateEdgesOfNodeWithBlockSync(ctx context.Context, node uint32) error {
	done := make(chan struct{}, 1)
	v._internalEnumerateEdgesOfNodeWithBlock(node, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// _removeEdgesSync is a synchronous wrapper around [VMUDirectedGraph._removeEdges].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDirectedGraph) _removeEdgesSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	v._removeEdges(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// _searchMainLoopActionSync is a synchronous wrapper around [VMUDirectedGraph._searchMainLoopAction].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDirectedGraph) _searchMainLoopActionSync(ctx context.Context, loop uint32) error {
	done := make(chan struct{}, 1)
	v._searchMainLoopAction(loop, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// BreadthFirstSearchNodeVisitBlockEdgeVisitBlockSync is a synchronous wrapper around [VMUDirectedGraph.BreadthFirstSearchNodeVisitBlockEdgeVisitBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDirectedGraph) BreadthFirstSearchNodeVisitBlockEdgeVisitBlockSync(ctx context.Context, search uint32, block VoidHandler) error {
	done := make(chan struct{}, 1)
	v.BreadthFirstSearchNodeVisitBlockEdgeVisitBlock(search, block, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// DepthFirstSearchNodeVisitBlockEdgeVisitBlockSync is a synchronous wrapper around [VMUDirectedGraph.DepthFirstSearchNodeVisitBlockEdgeVisitBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDirectedGraph) DepthFirstSearchNodeVisitBlockEdgeVisitBlockSync(ctx context.Context, search uint32, block VoidHandler) error {
	done := make(chan struct{}, 1)
	v.DepthFirstSearchNodeVisitBlockEdgeVisitBlock(search, block, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// EnumerateEdgesOfNodeWithBlockSync is a synchronous wrapper around [VMUDirectedGraph.EnumerateEdgesOfNodeWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDirectedGraph) EnumerateEdgesOfNodeWithBlockSync(ctx context.Context, node uint32) error {
	done := make(chan struct{}, 1)
	v.EnumerateEdgesOfNodeWithBlock(node, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// EnumerateEdgesWithBlockSync is a synchronous wrapper around [VMUDirectedGraph.EnumerateEdgesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDirectedGraph) EnumerateEdgesWithBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	v.EnumerateEdgesWithBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// EnumerateMembersOfGroupNodeWithBlockSync is a synchronous wrapper around [VMUDirectedGraph.EnumerateMembersOfGroupNodeWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDirectedGraph) EnumerateMembersOfGroupNodeWithBlockSync(ctx context.Context, node uint32) error {
	done := make(chan struct{}, 1)
	v.EnumerateMembersOfGroupNodeWithBlock(node, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// EnumerateNodesWithBlockSync is a synchronous wrapper around [VMUDirectedGraph.EnumerateNodesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDirectedGraph) EnumerateNodesWithBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	v.EnumerateNodesWithBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// ReverseEnumerateNodesWithBlockSync is a synchronous wrapper around [VMUDirectedGraph.ReverseEnumerateNodesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDirectedGraph) ReverseEnumerateNodesWithBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	v.ReverseEnumerateNodesWithBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// WithEdgeMarkingMapSync is a synchronous wrapper around [VMUDirectedGraph.WithEdgeMarkingMap].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDirectedGraph) WithEdgeMarkingMapSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	v.WithEdgeMarkingMap(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// WithNodeMarkingMapSync is a synchronous wrapper around [VMUDirectedGraph.WithNodeMarkingMap].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDirectedGraph) WithNodeMarkingMapSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	v.WithNodeMarkingMap(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// EncapsulateDataToWithSupplementalDataTagErrorDataGeneratorBlockSync is a synchronous wrapper around [VMUDirectedGraph.EncapsulateDataToWithSupplementalDataTagErrorDataGeneratorBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (vc VMUDirectedGraphClass) EncapsulateDataToWithSupplementalDataTagErrorDataGeneratorBlockSync(ctx context.Context, data objectivec.IObject, to objectivec.IObject, tag string, error_ *objc.ID) error {
	done := make(chan struct{}, 1)
	vc.EncapsulateDataToWithSupplementalDataTagErrorDataGeneratorBlock(data, to, tag, error_, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
