// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [DvtVMUDirectedGraph._adjustAdjacencyMap]
//   - [DvtVMUDirectedGraph._bfsCoreColorsVisitBlockExamineBlock]
//   - [DvtVMUDirectedGraph._dfsCoreColorsVisitBlockExamineBlock]
//   - [DvtVMUDirectedGraph._dumpAdjacencyList]
//   - [DvtVMUDirectedGraph._faultDeadNodeMap]
//   - [DvtVMUDirectedGraph._internalAccessRawEdgesWithBlock]
//   - [DvtVMUDirectedGraph._internalEnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUDirectedGraph._removeEdges]
//   - [DvtVMUDirectedGraph._renameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace]
//   - [DvtVMUDirectedGraph._renormalize]
//   - [DvtVMUDirectedGraph._reorderEdgesNaturally]
//   - [DvtVMUDirectedGraph._searchMainLoopAction]
//   - [DvtVMUDirectedGraph.AddEdgeFromNodeToNode]
//   - [DvtVMUDirectedGraph.AddGroupNodeForNodesCount]
//   - [DvtVMUDirectedGraph.AddNode]
//   - [DvtVMUDirectedGraph.AdditionalProperties]
//   - [DvtVMUDirectedGraph.SetAdditionalProperties]
//   - [DvtVMUDirectedGraph.ArchiveDictionaryRepresentationOptions]
//   - [DvtVMUDirectedGraph.BreadthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [DvtVMUDirectedGraph.DeadNodeMap]
//   - [DvtVMUDirectedGraph.DecapsulateIPSheaderInDataError]
//   - [DvtVMUDirectedGraph.DecapsulatePlistDataError]
//   - [DvtVMUDirectedGraph.DecapsulateSupplementalDataForTag]
//   - [DvtVMUDirectedGraph.DepthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [DvtVMUDirectedGraph.EdgeCount]
//   - [DvtVMUDirectedGraph.EdgeNamespaceSize]
//   - [DvtVMUDirectedGraph.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUDirectedGraph.EnumerateEdgesWithBlock]
//   - [DvtVMUDirectedGraph.EnumerateMembersOfGroupNodeWithBlock]
//   - [DvtVMUDirectedGraph.EnumerateNodesWithBlock]
//   - [DvtVMUDirectedGraph.GraphIs64bit]
//   - [DvtVMUDirectedGraph.InvertEdges]
//   - [DvtVMUDirectedGraph.Inverted]
//   - [DvtVMUDirectedGraph.SetInverted]
//   - [DvtVMUDirectedGraph.InvertedGraph]
//   - [DvtVMUDirectedGraph.IsNodePresent]
//   - [DvtVMUDirectedGraph.NodeCount]
//   - [DvtVMUDirectedGraph.NodeNamespaceSize]
//   - [DvtVMUDirectedGraph.ParentGroupForNode]
//   - [DvtVMUDirectedGraph.PlistRepresentationWithOptions]
//   - [DvtVMUDirectedGraph.PlistRepresentationWithOptionsFromOriginalMemgraph]
//   - [DvtVMUDirectedGraph.PointerSize]
//   - [DvtVMUDirectedGraph.RemoveMarkedEdges]
//   - [DvtVMUDirectedGraph.RemoveMarkedNodes]
//   - [DvtVMUDirectedGraph.RenormalizedGraph]
//   - [DvtVMUDirectedGraph.ReverseEnumerateNodesWithBlock]
//   - [DvtVMUDirectedGraph.SetGraphCompatibilityVersion]
//   - [DvtVMUDirectedGraph.SetGraphVersion]
//   - [DvtVMUDirectedGraph.SubgraphWithMarkedNodes]
//   - [DvtVMUDirectedGraph.UngroupNode]
//   - [DvtVMUDirectedGraph.WithEdgeMarkingMap]
//   - [DvtVMUDirectedGraph.WithNodeMarkingMap]
//   - [DvtVMUDirectedGraph.InitWithArchivedVersionOptionsDiskLogsError]
//   - [DvtVMUDirectedGraph.InitWithNodes]
//   - [DvtVMUDirectedGraph.InitWithPlistRepresentation]
//   - [DvtVMUDirectedGraph.InitWithPlistRepresentationError]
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
//   - [IDvtVMUDirectedGraph._adjustAdjacencyMap]
//   - [IDvtVMUDirectedGraph._bfsCoreColorsVisitBlockExamineBlock]
//   - [IDvtVMUDirectedGraph._dfsCoreColorsVisitBlockExamineBlock]
//   - [IDvtVMUDirectedGraph._dumpAdjacencyList]
//   - [IDvtVMUDirectedGraph._faultDeadNodeMap]
//   - [IDvtVMUDirectedGraph._internalAccessRawEdgesWithBlock]
//   - [IDvtVMUDirectedGraph._internalEnumerateEdgesOfNodeWithBlock]
//   - [IDvtVMUDirectedGraph._removeEdges]
//   - [IDvtVMUDirectedGraph._renameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace]
//   - [IDvtVMUDirectedGraph._renormalize]
//   - [IDvtVMUDirectedGraph._reorderEdgesNaturally]
//   - [IDvtVMUDirectedGraph._searchMainLoopAction]
//   - [IDvtVMUDirectedGraph.AddEdgeFromNodeToNode]
//   - [IDvtVMUDirectedGraph.AddGroupNodeForNodesCount]
//   - [IDvtVMUDirectedGraph.AddNode]
//   - [IDvtVMUDirectedGraph.AdditionalProperties]
//   - [IDvtVMUDirectedGraph.SetAdditionalProperties]
//   - [IDvtVMUDirectedGraph.ArchiveDictionaryRepresentationOptions]
//   - [IDvtVMUDirectedGraph.BreadthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [IDvtVMUDirectedGraph.DeadNodeMap]
//   - [IDvtVMUDirectedGraph.DecapsulateIPSheaderInDataError]
//   - [IDvtVMUDirectedGraph.DecapsulatePlistDataError]
//   - [IDvtVMUDirectedGraph.DecapsulateSupplementalDataForTag]
//   - [IDvtVMUDirectedGraph.DepthFirstSearchNodeVisitBlockEdgeVisitBlock]
//   - [IDvtVMUDirectedGraph.EdgeCount]
//   - [IDvtVMUDirectedGraph.EdgeNamespaceSize]
//   - [IDvtVMUDirectedGraph.EnumerateEdgesOfNodeWithBlock]
//   - [IDvtVMUDirectedGraph.EnumerateEdgesWithBlock]
//   - [IDvtVMUDirectedGraph.EnumerateMembersOfGroupNodeWithBlock]
//   - [IDvtVMUDirectedGraph.EnumerateNodesWithBlock]
//   - [IDvtVMUDirectedGraph.GraphIs64bit]
//   - [IDvtVMUDirectedGraph.InvertEdges]
//   - [IDvtVMUDirectedGraph.Inverted]
//   - [IDvtVMUDirectedGraph.SetInverted]
//   - [IDvtVMUDirectedGraph.InvertedGraph]
//   - [IDvtVMUDirectedGraph.IsNodePresent]
//   - [IDvtVMUDirectedGraph.NodeCount]
//   - [IDvtVMUDirectedGraph.NodeNamespaceSize]
//   - [IDvtVMUDirectedGraph.ParentGroupForNode]
//   - [IDvtVMUDirectedGraph.PlistRepresentationWithOptions]
//   - [IDvtVMUDirectedGraph.PlistRepresentationWithOptionsFromOriginalMemgraph]
//   - [IDvtVMUDirectedGraph.PointerSize]
//   - [IDvtVMUDirectedGraph.RemoveMarkedEdges]
//   - [IDvtVMUDirectedGraph.RemoveMarkedNodes]
//   - [IDvtVMUDirectedGraph.RenormalizedGraph]
//   - [IDvtVMUDirectedGraph.ReverseEnumerateNodesWithBlock]
//   - [IDvtVMUDirectedGraph.SetGraphCompatibilityVersion]
//   - [IDvtVMUDirectedGraph.SetGraphVersion]
//   - [IDvtVMUDirectedGraph.SubgraphWithMarkedNodes]
//   - [IDvtVMUDirectedGraph.UngroupNode]
//   - [IDvtVMUDirectedGraph.WithEdgeMarkingMap]
//   - [IDvtVMUDirectedGraph.WithNodeMarkingMap]
//   - [IDvtVMUDirectedGraph.InitWithArchivedVersionOptionsDiskLogsError]
//   - [IDvtVMUDirectedGraph.InitWithNodes]
//   - [IDvtVMUDirectedGraph.InitWithPlistRepresentation]
//   - [IDvtVMUDirectedGraph.InitWithPlistRepresentationError]
type IDvtVMUDirectedGraph interface {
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
	InitWithArchivedVersionOptionsDiskLogsError(archived objectivec.IObject, version int64, options uint64, logs objectivec.IObject) (DvtVMUDirectedGraph, error)
	InitWithNodes(nodes uint32) DvtVMUDirectedGraph
	InitWithPlistRepresentation(representation objectivec.IObject) DvtVMUDirectedGraph
	InitWithPlistRepresentationError(representation objectivec.IObject) (DvtVMUDirectedGraph, error)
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

func NewDvtVMUDirectedGraphWithArchivedVersionOptionsDiskLogsError(archived objectivec.IObject, version int64, options uint64, logs objectivec.IObject) (DvtVMUDirectedGraph, error) {
	var errorPtr objc.ID
	instance := getDvtVMUDirectedGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUDirectedGraph{}, &objc.UnrecognizedSelectorError{Selector: "initWithArchived:version:options:diskLogs:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:"), archived, version, options, logs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUDirectedGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUDirectedGraph{}, objc.ErrInitFailed
	}
	return DvtVMUDirectedGraphFromID(rv), nil
}

func NewDvtVMUDirectedGraphWithNodes(nodes uint32) DvtVMUDirectedGraph {
	instance := getDvtVMUDirectedGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithNodes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUDirectedGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodes:"), nodes)
	return DvtVMUDirectedGraphFromID(rv)
}

func NewDvtVMUDirectedGraphWithPlistRepresentation(representation objectivec.IObject) DvtVMUDirectedGraph {
	instance := getDvtVMUDirectedGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlistRepresentation:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUDirectedGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:"), representation)
	return DvtVMUDirectedGraphFromID(rv)
}

func NewDvtVMUDirectedGraphWithPlistRepresentationError(representation objectivec.IObject) (DvtVMUDirectedGraph, error) {
	var errorPtr objc.ID
	instance := getDvtVMUDirectedGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlistRepresentation:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUDirectedGraph{}, &objc.UnrecognizedSelectorError{Selector: "initWithPlistRepresentation:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:error:"), representation, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUDirectedGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUDirectedGraph{}, objc.ErrInitFailed
	}
	return DvtVMUDirectedGraphFromID(rv), nil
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
func (d DvtVMUDirectedGraph) _bfsCoreColorsVisitBlockExamineBlock(core uint32, colors string, block VoidHandler, block2 VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	_block3, _cleanup3 := NewVoidBlock(block2)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_bfsCore:colors:visitBlock:examineBlock:"), core, unsafe.Pointer(unsafe.StringData(colors+"\x00")), _block2, _block3)
}

// BfsCoreColorsVisitBlockExamineBlock is an exported wrapper for the private method _bfsCoreColorsVisitBlockExamineBlock.
func (d DvtVMUDirectedGraph) BfsCoreColorsVisitBlockExamineBlock(core uint32, colors string, block VoidHandler, block2 VoidHandler) error {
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
func (d DvtVMUDirectedGraph) _dfsCoreColorsVisitBlockExamineBlock(core uint32, colors string, block VoidHandler, block2 VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	_block3, _cleanup3 := NewVoidBlock(block2)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_dfsCore:colors:visitBlock:examineBlock:"), core, unsafe.Pointer(unsafe.StringData(colors+"\x00")), _block2, _block3)
}

// DfsCoreColorsVisitBlockExamineBlock is an exported wrapper for the private method _dfsCoreColorsVisitBlockExamineBlock.
func (d DvtVMUDirectedGraph) DfsCoreColorsVisitBlockExamineBlock(core uint32, colors string, block VoidHandler, block2 VoidHandler) error {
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
func (d DvtVMUDirectedGraph) _dumpAdjacencyList() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_dumpAdjacencyList"))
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
func (d DvtVMUDirectedGraph) _faultDeadNodeMap() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_faultDeadNodeMap"))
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
func (d DvtVMUDirectedGraph) _internalAccessRawEdgesWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_internalAccessRawEdgesWithBlock:"), _block0)
}

// InternalAccessRawEdgesWithBlock is an exported wrapper for the private method _internalAccessRawEdgesWithBlock.
func (d DvtVMUDirectedGraph) InternalAccessRawEdgesWithBlock(block VoidHandler) error {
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
func (d DvtVMUDirectedGraph) _internalEnumerateEdgesOfNodeWithBlock(node uint32, block VoidHandler) uint32 {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_internalEnumerateEdgesOfNode:withBlock:"), node, _block1)
	return rv
}

// InternalEnumerateEdgesOfNodeWithBlock is an exported wrapper for the private method _internalEnumerateEdgesOfNodeWithBlock.
func (d DvtVMUDirectedGraph) InternalEnumerateEdgesOfNodeWithBlock(node uint32, block VoidHandler) (uint32, error) {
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
func (d DvtVMUDirectedGraph) _removeEdges(edges VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(edges)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_removeEdges:"), _block0)
}

// RemoveEdges is an exported wrapper for the private method _removeEdges.
func (d DvtVMUDirectedGraph) RemoveEdges(edges VoidHandler) error {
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
func (d DvtVMUDirectedGraph) _renameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace(map_ *uint32, namespace uint32, map_2 *uint32, namespace2 uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_renameWithNodeMap:nodeNamespace:edgeMap:edgeNamespace:"), unsafe.Pointer(map_), namespace, unsafe.Pointer(map_2), namespace2)
}

// RenameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace is an exported wrapper for the private method _renameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace.
func (d DvtVMUDirectedGraph) RenameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace(map_ *uint32, namespace uint32, map_2 *uint32, namespace2 uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_renameWithNodeMap:nodeNamespace:edgeMap:edgeNamespace:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_renameWithNodeMap:nodeNamespace:edgeMap:edgeNamespace:"}
		return err
	}
	d._renameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace(map_, namespace, map_2, namespace2)
	return nil
}

// CanRenameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace reports whether the receiver responds to the private selector _renameWithNodeMap:nodeNamespace:edgeMap:edgeNamespace:.
func (d DvtVMUDirectedGraph) CanRenameWithNodeMapNodeNamespaceEdgeMapEdgeNamespace() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_renameWithNodeMap:nodeNamespace:edgeMap:edgeNamespace:"))
}
func (d DvtVMUDirectedGraph) _renormalize() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_renormalize"))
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
func (d DvtVMUDirectedGraph) _reorderEdgesNaturally() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_reorderEdgesNaturally"))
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
func (d DvtVMUDirectedGraph) _searchMainLoopAction(loop uint32, action VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(action)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_searchMainLoop:action:"), loop, _block1)
}

// SearchMainLoopAction is an exported wrapper for the private method _searchMainLoopAction.
func (d DvtVMUDirectedGraph) SearchMainLoopAction(loop uint32, action VoidHandler) error {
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
func (d DvtVMUDirectedGraph) AddEdgeFromNodeToNode(node uint32, node2 uint32) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("addEdgeFromNode:toNode:"), node, node2)
	return rv
}
func (d DvtVMUDirectedGraph) AddGroupNodeForNodesCount(nodes []uint32, count uint32) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("addGroupNodeForNodes:count:"), objc.CArray(nodes), count)
	return rv
}
func (d DvtVMUDirectedGraph) AddNode() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("addNode"))
	return rv
}
func (d DvtVMUDirectedGraph) ArchiveDictionaryRepresentationOptions(representation objectivec.IObject, options uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("archiveDictionaryRepresentation:options:"), representation, options)
}
func (d DvtVMUDirectedGraph) BreadthFirstSearchNodeVisitBlockEdgeVisitBlock(search uint32, block VoidHandler, block2 VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	_block2, _cleanup2 := NewVoidBlock(block2)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("breadthFirstSearch:nodeVisitBlock:edgeVisitBlock:"), search, _block1, _block2)
}
func (d DvtVMUDirectedGraph) DeadNodeMap() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("deadNodeMap"))
	return rv
}
func (d DvtVMUDirectedGraph) DecapsulateIPSheaderInDataError(data objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("decapsulateIPSheaderInData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DvtVMUDirectedGraph) DecapsulatePlistDataError(data objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("decapsulatePlistData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DvtVMUDirectedGraph) DecapsulateSupplementalDataForTag(data objectivec.IObject, tag string) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("decapsulateSupplementalData:forTag:"), data, unsafe.Pointer(unsafe.StringData(tag+"\x00")))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDirectedGraph) DepthFirstSearchNodeVisitBlockEdgeVisitBlock(search uint32, block VoidHandler, block2 VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	_block2, _cleanup2 := NewVoidBlock(block2)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("depthFirstSearch:nodeVisitBlock:edgeVisitBlock:"), search, _block1, _block2)
}
func (d DvtVMUDirectedGraph) EnumerateEdgesOfNodeWithBlock(node uint32, block VoidHandler) uint32 {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateEdgesOfNode:withBlock:"), node, _block1)
	return rv
}
func (d DvtVMUDirectedGraph) EnumerateEdgesWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateEdgesWithBlock:"), _block0)
	return rv
}
func (d DvtVMUDirectedGraph) EnumerateMembersOfGroupNodeWithBlock(node uint32, block VoidHandler) uint32 {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateMembersOfGroupNode:withBlock:"), node, _block1)
	return rv
}
func (d DvtVMUDirectedGraph) EnumerateNodesWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateNodesWithBlock:"), _block0)
	return rv
}
func (d DvtVMUDirectedGraph) InvertEdges() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("invertEdges"))
}
func (d DvtVMUDirectedGraph) InvertedGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("invertedGraph"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDirectedGraph) IsNodePresent(present uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isNodePresent:"), present)
	return rv
}
func (d DvtVMUDirectedGraph) ParentGroupForNode(node uint32) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("parentGroupForNode:"), node)
	return rv
}
func (d DvtVMUDirectedGraph) PlistRepresentationWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("plistRepresentationWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDirectedGraph) PlistRepresentationWithOptionsFromOriginalMemgraph(options uint64, memgraph objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("plistRepresentationWithOptions:fromOriginalMemgraph:"), options, memgraph)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDirectedGraph) RemoveMarkedEdges(edges unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("removeMarkedEdges:"), edges)
}
func (d DvtVMUDirectedGraph) RemoveMarkedNodes(nodes unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("removeMarkedNodes:"), nodes)
}
func (d DvtVMUDirectedGraph) RenormalizedGraph() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("renormalizedGraph"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDirectedGraph) ReverseEnumerateNodesWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("reverseEnumerateNodesWithBlock:"), _block0)
	return rv
}
func (d DvtVMUDirectedGraph) SetGraphCompatibilityVersion(version int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setGraphCompatibilityVersion:"), version)
}
func (d DvtVMUDirectedGraph) SetGraphVersion(version int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setGraphVersion:"), version)
}
func (d DvtVMUDirectedGraph) SubgraphWithMarkedNodes(nodes unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("subgraphWithMarkedNodes:"), nodes)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDirectedGraph) UngroupNode(node uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("ungroupNode:"), node)
}
func (d DvtVMUDirectedGraph) WithEdgeMarkingMap(map_ VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(map_)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("withEdgeMarkingMap:"), _block0)
}
func (d DvtVMUDirectedGraph) WithNodeMarkingMap(map_ VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(map_)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("withNodeMarkingMap:"), _block0)
}
func (d DvtVMUDirectedGraph) InitWithArchivedVersionOptionsDiskLogsError(archived objectivec.IObject, version int64, options uint64, logs objectivec.IObject) (DvtVMUDirectedGraph, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:"), archived, version, options, logs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(DvtVMUDirectedGraph), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUDirectedGraphFromID(rv), nil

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
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithPlistRepresentation:error:"), representation, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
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
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) _unarchivedObjectOfClassOptions(object objectivec.IObject, class objc.Class, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("_unarchivedObject:ofClass:options:"), object, class, options)
	return objectivec.Object{ID: rv}
}

// UnarchivedObjectOfClassOptions is an exported wrapper for the private method _unarchivedObjectOfClassOptions.
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) UnarchivedObjectOfClassOptions(object objectivec.IObject, class objc.Class, options uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("_unarchivedObject:ofClass:options:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_unarchivedObject:ofClass:options:"}
		return nil, err
	}
	return _DvtVMUDirectedGraphClass._unarchivedObjectOfClassOptions(object, class, options), nil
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
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("directedGraphWithData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_DvtVMUDirectedGraphClass DvtVMUDirectedGraphClass) EncapsulateDataToWithSupplementalDataTagErrorDataGeneratorBlock(data objectivec.IObject, to objectivec.IObject, tag string, error_ *objc.ID, block VoidHandler) bool {
	_block4, _cleanup4 := NewVoidBlock(block)
	defer _cleanup4()
	rv := objc.SendIfResponds[bool](objc.ID(_DvtVMUDirectedGraphClass.class), objc.Sel("encapsulateData:to:withSupplementalDataTag:error:dataGeneratorBlock:"), data, to, unsafe.Pointer(unsafe.StringData(tag+"\x00")), error_, _block4)
	return rv
}

func (d DvtVMUDirectedGraph) AdditionalProperties() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("additionalProperties"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DvtVMUDirectedGraph) SetAdditionalProperties(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAdditionalProperties:"), value)
}
func (d DvtVMUDirectedGraph) EdgeCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("edgeCount"))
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
func (d DvtVMUDirectedGraph) Inverted() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("inverted"))
	return rv
}
func (d DvtVMUDirectedGraph) SetInverted(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInverted:"), value)
}
func (d DvtVMUDirectedGraph) NodeCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeCount"))
	return rv
}
func (d DvtVMUDirectedGraph) NodeNamespaceSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeNamespaceSize"))
	return rv
}
func (d DvtVMUDirectedGraph) PointerSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("pointerSize"))
	return rv
}

// _bfsCoreColorsVisitBlockExamineBlockSync is a synchronous wrapper around [DvtVMUDirectedGraph._bfsCoreColorsVisitBlockExamineBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDirectedGraph) _bfsCoreColorsVisitBlockExamineBlockSync(ctx context.Context, core uint32, colors string, block VoidHandler) error {
	done := objcresult.New(func(*struct{}) {})
	d._bfsCoreColorsVisitBlockExamineBlock(core, colors, block, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _dfsCoreColorsVisitBlockExamineBlockSync is a synchronous wrapper around [DvtVMUDirectedGraph._dfsCoreColorsVisitBlockExamineBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDirectedGraph) _dfsCoreColorsVisitBlockExamineBlockSync(ctx context.Context, core uint32, colors string, block VoidHandler) error {
	done := objcresult.New(func(*struct{}) {})
	d._dfsCoreColorsVisitBlockExamineBlock(core, colors, block, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _internalAccessRawEdgesWithBlockSync is a synchronous wrapper around [DvtVMUDirectedGraph._internalAccessRawEdgesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDirectedGraph) _internalAccessRawEdgesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d._internalAccessRawEdgesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _internalEnumerateEdgesOfNodeWithBlockSync is a synchronous wrapper around [DvtVMUDirectedGraph._internalEnumerateEdgesOfNodeWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDirectedGraph) _internalEnumerateEdgesOfNodeWithBlockSync(ctx context.Context, node uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d._internalEnumerateEdgesOfNodeWithBlock(node, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _removeEdgesSync is a synchronous wrapper around [DvtVMUDirectedGraph._removeEdges].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDirectedGraph) _removeEdgesSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d._removeEdges(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _searchMainLoopActionSync is a synchronous wrapper around [DvtVMUDirectedGraph._searchMainLoopAction].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDirectedGraph) _searchMainLoopActionSync(ctx context.Context, loop uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d._searchMainLoopAction(loop, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// BreadthFirstSearchNodeVisitBlockEdgeVisitBlockSync is a synchronous wrapper around [DvtVMUDirectedGraph.BreadthFirstSearchNodeVisitBlockEdgeVisitBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDirectedGraph) BreadthFirstSearchNodeVisitBlockEdgeVisitBlockSync(ctx context.Context, search uint32, block VoidHandler) error {
	done := objcresult.New(func(*struct{}) {})
	d.BreadthFirstSearchNodeVisitBlockEdgeVisitBlock(search, block, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// DepthFirstSearchNodeVisitBlockEdgeVisitBlockSync is a synchronous wrapper around [DvtVMUDirectedGraph.DepthFirstSearchNodeVisitBlockEdgeVisitBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDirectedGraph) DepthFirstSearchNodeVisitBlockEdgeVisitBlockSync(ctx context.Context, search uint32, block VoidHandler) error {
	done := objcresult.New(func(*struct{}) {})
	d.DepthFirstSearchNodeVisitBlockEdgeVisitBlock(search, block, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateEdgesOfNodeWithBlockSync is a synchronous wrapper around [DvtVMUDirectedGraph.EnumerateEdgesOfNodeWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDirectedGraph) EnumerateEdgesOfNodeWithBlockSync(ctx context.Context, node uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateEdgesOfNodeWithBlock(node, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateEdgesWithBlockSync is a synchronous wrapper around [DvtVMUDirectedGraph.EnumerateEdgesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDirectedGraph) EnumerateEdgesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateEdgesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateMembersOfGroupNodeWithBlockSync is a synchronous wrapper around [DvtVMUDirectedGraph.EnumerateMembersOfGroupNodeWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDirectedGraph) EnumerateMembersOfGroupNodeWithBlockSync(ctx context.Context, node uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateMembersOfGroupNodeWithBlock(node, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateNodesWithBlockSync is a synchronous wrapper around [DvtVMUDirectedGraph.EnumerateNodesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDirectedGraph) EnumerateNodesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateNodesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// ReverseEnumerateNodesWithBlockSync is a synchronous wrapper around [DvtVMUDirectedGraph.ReverseEnumerateNodesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDirectedGraph) ReverseEnumerateNodesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.ReverseEnumerateNodesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// WithEdgeMarkingMapSync is a synchronous wrapper around [DvtVMUDirectedGraph.WithEdgeMarkingMap].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDirectedGraph) WithEdgeMarkingMapSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.WithEdgeMarkingMap(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// WithNodeMarkingMapSync is a synchronous wrapper around [DvtVMUDirectedGraph.WithNodeMarkingMap].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDirectedGraph) WithNodeMarkingMapSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.WithNodeMarkingMap(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EncapsulateDataToWithSupplementalDataTagErrorDataGeneratorBlockSync is a synchronous wrapper around [DvtVMUDirectedGraph.EncapsulateDataToWithSupplementalDataTagErrorDataGeneratorBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (dc DvtVMUDirectedGraphClass) EncapsulateDataToWithSupplementalDataTagErrorDataGeneratorBlockSync(ctx context.Context, data objectivec.IObject, to objectivec.IObject, tag string, error_ *objc.ID) error {
	done := objcresult.New(func(*struct{}) {})
	dc.EncapsulateDataToWithSupplementalDataTagErrorDataGeneratorBlock(data, to, tag, error_, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
