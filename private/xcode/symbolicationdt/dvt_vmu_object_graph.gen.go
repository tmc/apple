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
//   - [DvtVMUObjectGraph._commonHighAddressBit]
//   - [DvtVMUObjectGraph._compareWithGraphAndMarkOnMatch]
//   - [DvtVMUObjectGraph._modifyDerivativeGraphCount]
//   - [DvtVMUObjectGraph._refineTypesWithOverlay]
//   - [DvtVMUObjectGraph.AddEdgeFromNodeSourceOffsetWithScanTypeToNodeDestinationOffset]
//   - [DvtVMUObjectGraph.CreateMapForIntersectGraph]
//   - [DvtVMUObjectGraph.CreateMapForMinusGraph]
//   - [DvtVMUObjectGraph.EnumerateMarkedObjectsWithBlock]
//   - [DvtVMUObjectGraph.EnumerateObjectsContainedInCollectionWithBlock]
//   - [DvtVMUObjectGraph.EnumerateObjectsOfGroupNodeWithBlock]
//   - [DvtVMUObjectGraph.EnumerateObjectsWithBlock]
//   - [DvtVMUObjectGraph.EnumerateReferencesOfNodeWithBlock]
//   - [DvtVMUObjectGraph.EnumerateReferencesWithBlock]
//   - [DvtVMUObjectGraph.HasClassInfosDerivedFromStackBacktraces]
//   - [DvtVMUObjectGraph.IndexedClassInfos]
//   - [DvtVMUObjectGraph.SetIndexedClassInfos]
//   - [DvtVMUObjectGraph.InternalizeNodes]
//   - [DvtVMUObjectGraph.IsGroupNode]
//   - [DvtVMUObjectGraph.IsRootNode]
//   - [DvtVMUObjectGraph.NodeForAddress]
//   - [DvtVMUObjectGraph.NodeReferencedFromSourceNodeByIvarWithName]
//   - [DvtVMUObjectGraph.ScanTypeOfReferenceWithName]
//   - [DvtVMUObjectGraph.SetClassInfoIndexForNode]
//   - [DvtVMUObjectGraph.StronglyConnectedComponentSearchWithRecorder]
//   - [DvtVMUObjectGraph.SubgraphWithShortestPathsFromNodeToNodes]
//   - [DvtVMUObjectGraph.SubgraphWithUniquePathsFromNodeToNodes]
//   - [DvtVMUObjectGraph.InitWithNodeCountNodeProvider]
//   - [DvtVMUObjectGraph.InitWithNodesNoCopyNodeCount]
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
//   - [IDvtVMUObjectGraph._commonHighAddressBit]
//   - [IDvtVMUObjectGraph._compareWithGraphAndMarkOnMatch]
//   - [IDvtVMUObjectGraph._modifyDerivativeGraphCount]
//   - [IDvtVMUObjectGraph._refineTypesWithOverlay]
//   - [IDvtVMUObjectGraph.AddEdgeFromNodeSourceOffsetWithScanTypeToNodeDestinationOffset]
//   - [IDvtVMUObjectGraph.CreateMapForIntersectGraph]
//   - [IDvtVMUObjectGraph.CreateMapForMinusGraph]
//   - [IDvtVMUObjectGraph.EnumerateMarkedObjectsWithBlock]
//   - [IDvtVMUObjectGraph.EnumerateObjectsContainedInCollectionWithBlock]
//   - [IDvtVMUObjectGraph.EnumerateObjectsOfGroupNodeWithBlock]
//   - [IDvtVMUObjectGraph.EnumerateObjectsWithBlock]
//   - [IDvtVMUObjectGraph.EnumerateReferencesOfNodeWithBlock]
//   - [IDvtVMUObjectGraph.EnumerateReferencesWithBlock]
//   - [IDvtVMUObjectGraph.HasClassInfosDerivedFromStackBacktraces]
//   - [IDvtVMUObjectGraph.IndexedClassInfos]
//   - [IDvtVMUObjectGraph.SetIndexedClassInfos]
//   - [IDvtVMUObjectGraph.InternalizeNodes]
//   - [IDvtVMUObjectGraph.IsGroupNode]
//   - [IDvtVMUObjectGraph.IsRootNode]
//   - [IDvtVMUObjectGraph.NodeForAddress]
//   - [IDvtVMUObjectGraph.NodeReferencedFromSourceNodeByIvarWithName]
//   - [IDvtVMUObjectGraph.ScanTypeOfReferenceWithName]
//   - [IDvtVMUObjectGraph.SetClassInfoIndexForNode]
//   - [IDvtVMUObjectGraph.StronglyConnectedComponentSearchWithRecorder]
//   - [IDvtVMUObjectGraph.SubgraphWithShortestPathsFromNodeToNodes]
//   - [IDvtVMUObjectGraph.SubgraphWithUniquePathsFromNodeToNodes]
//   - [IDvtVMUObjectGraph.InitWithNodeCountNodeProvider]
//   - [IDvtVMUObjectGraph.InitWithNodesNoCopyNodeCount]
type IDvtVMUObjectGraph interface {
	IDvtVMUDirectedGraph

	// Topic: Methods

	_commonHighAddressBit() bool
	_compareWithGraphAndMarkOnMatch(graph objectivec.IObject, match bool) unsafe.Pointer
	_modifyDerivativeGraphCount(count int32)
	_refineTypesWithOverlay(overlay objectivec.IObject)
	AddEdgeFromNodeSourceOffsetWithScanTypeToNodeDestinationOffset(node uint32, offset uint64, type_ uint32, node2 uint32, offset2 uint64) uint32
	CreateMapForIntersectGraph(graph objectivec.IObject) unsafe.Pointer
	CreateMapForMinusGraph(graph objectivec.IObject) unsafe.Pointer
	EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block VoidHandler) uint32
	EnumerateObjectsContainedInCollectionWithBlock(collection uint32, block VoidHandler) uint32
	EnumerateObjectsOfGroupNodeWithBlock(node uint32, block VoidHandler) uint32
	EnumerateObjectsWithBlock(block VoidHandler) uint32
	EnumerateReferencesOfNodeWithBlock(node uint32, block VoidHandler) uint32
	EnumerateReferencesWithBlock(block VoidHandler) uint32
	HasClassInfosDerivedFromStackBacktraces() bool
	IndexedClassInfos() IDvtVMUClassInfoMap
	SetIndexedClassInfos(value IDvtVMUClassInfoMap)
	InternalizeNodes()
	IsGroupNode(node uint32) bool
	IsRootNode(node uint32) bool
	NodeForAddress(address uint64) uint32
	NodeReferencedFromSourceNodeByIvarWithName(node uint32, name objectivec.IObject) uint32
	ScanTypeOfReferenceWithName(name uint32) uint32
	SetClassInfoIndexForNode(index uint32, node uint32)
	StronglyConnectedComponentSearchWithRecorder(search uint32, recorder VoidHandler)
	SubgraphWithShortestPathsFromNodeToNodes(node uint32, nodes unsafe.Pointer) objectivec.IObject
	SubgraphWithUniquePathsFromNodeToNodes(node uint32, nodes unsafe.Pointer) objectivec.IObject
	InitWithNodeCountNodeProvider(count uint32, provider VoidHandler) DvtVMUObjectGraph
	InitWithNodesNoCopyNodeCount(copy_ *VMUBlockNode, count uint32) DvtVMUObjectGraph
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

func NewDvtVMUObjectGraphWithArchivedVersionOptionsDiskLogsError(archived objectivec.IObject, version int64, options uint64, logs objectivec.IObject) (DvtVMUObjectGraph, error) {
	var errorPtr objc.ID
	instance := getDvtVMUObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUObjectGraph{}, &objc.UnrecognizedSelectorError{Selector: "initWithArchived:version:options:diskLogs:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:"), archived, version, options, logs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUObjectGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUObjectGraph{}, objc.ErrInitFailed
	}
	return DvtVMUObjectGraphFromID(rv), nil
}

func NewDvtVMUObjectGraphWithNodes(nodes uint32) DvtVMUObjectGraph {
	instance := getDvtVMUObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithNodes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUObjectGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodes:"), nodes)
	return DvtVMUObjectGraphFromID(rv)
}

func NewDvtVMUObjectGraphWithNodesNoCopyNodeCount(copy_ *VMUBlockNode, count uint32) DvtVMUObjectGraph {
	instance := getDvtVMUObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithNodesNoCopy:nodeCount:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUObjectGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodesNoCopy:nodeCount:"), unsafe.Pointer(copy_), count)
	return DvtVMUObjectGraphFromID(rv)
}

func NewDvtVMUObjectGraphWithPlistRepresentation(representation objectivec.IObject) DvtVMUObjectGraph {
	instance := getDvtVMUObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlistRepresentation:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUObjectGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:"), representation)
	return DvtVMUObjectGraphFromID(rv)
}

func NewDvtVMUObjectGraphWithPlistRepresentationError(representation objectivec.IObject) (DvtVMUObjectGraph, error) {
	var errorPtr objc.ID
	instance := getDvtVMUObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlistRepresentation:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUObjectGraph{}, &objc.UnrecognizedSelectorError{Selector: "initWithPlistRepresentation:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:error:"), representation, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUObjectGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUObjectGraph{}, objc.ErrInitFailed
	}
	return DvtVMUObjectGraphFromID(rv), nil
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
func (d DvtVMUObjectGraph) _modifyDerivativeGraphCount(count int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_modifyDerivativeGraphCount:"), count)
}

// ModifyDerivativeGraphCount is an exported wrapper for the private method _modifyDerivativeGraphCount.
func (d DvtVMUObjectGraph) ModifyDerivativeGraphCount(count int32) error {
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
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_refineTypesWithOverlay:"), overlay)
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
func (d DvtVMUObjectGraph) AddEdgeFromNodeSourceOffsetWithScanTypeToNodeDestinationOffset(node uint32, offset uint64, type_ uint32, node2 uint32, offset2 uint64) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("addEdgeFromNode:sourceOffset:withScanType:toNode:destinationOffset:"), node, offset, type_, node2, offset2)
	return rv
}
func (d DvtVMUObjectGraph) CreateMapForIntersectGraph(graph objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("createMapForIntersectGraph:"), graph)
	return rv
}
func (d DvtVMUObjectGraph) CreateMapForMinusGraph(graph objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("createMapForMinusGraph:"), graph)
	return rv
}
func (d DvtVMUObjectGraph) EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block VoidHandler) uint32 {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateMarkedObjects:withBlock:"), objects, _block1)
	return rv
}
func (d DvtVMUObjectGraph) EnumerateObjectsContainedInCollectionWithBlock(collection uint32, block VoidHandler) uint32 {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateObjectsContainedInCollection:withBlock:"), collection, _block1)
	return rv
}
func (d DvtVMUObjectGraph) EnumerateObjectsOfGroupNodeWithBlock(node uint32, block VoidHandler) uint32 {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateObjectsOfGroupNode:withBlock:"), node, _block1)
	return rv
}
func (d DvtVMUObjectGraph) EnumerateObjectsWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateObjectsWithBlock:"), _block0)
	return rv
}
func (d DvtVMUObjectGraph) EnumerateReferencesOfNodeWithBlock(node uint32, block VoidHandler) uint32 {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateReferencesOfNode:withBlock:"), node, _block1)
	return rv
}
func (d DvtVMUObjectGraph) EnumerateReferencesWithBlock(block VoidHandler) uint32 {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enumerateReferencesWithBlock:"), _block0)
	return rv
}
func (d DvtVMUObjectGraph) HasClassInfosDerivedFromStackBacktraces() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasClassInfosDerivedFromStackBacktraces"))
	return rv
}
func (d DvtVMUObjectGraph) InternalizeNodes() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("internalizeNodes"))
}
func (d DvtVMUObjectGraph) IsGroupNode(node uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isGroupNode:"), node)
	return rv
}
func (d DvtVMUObjectGraph) IsRootNode(node uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isRootNode:"), node)
	return rv
}
func (d DvtVMUObjectGraph) NodeForAddress(address uint64) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeForAddress:"), address)
	return rv
}
func (d DvtVMUObjectGraph) NodeReferencedFromSourceNodeByIvarWithName(node uint32, name objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeReferencedFromSourceNode:byIvarWithName:"), node, name)
	return rv
}
func (d DvtVMUObjectGraph) ScanTypeOfReferenceWithName(name uint32) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("scanTypeOfReferenceWithName:"), name)
	return rv
}
func (d DvtVMUObjectGraph) SetClassInfoIndexForNode(index uint32, node uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setClassInfoIndex:forNode:"), index, node)
}
func (d DvtVMUObjectGraph) StronglyConnectedComponentSearchWithRecorder(search uint32, recorder VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(recorder)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stronglyConnectedComponentSearch:withRecorder:"), search, _block1)
}
func (d DvtVMUObjectGraph) SubgraphWithShortestPathsFromNodeToNodes(node uint32, nodes unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("subgraphWithShortestPathsFromNode:toNodes:"), node, nodes)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectGraph) SubgraphWithUniquePathsFromNodeToNodes(node uint32, nodes unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("subgraphWithUniquePathsFromNode:toNodes:"), node, nodes)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUObjectGraph) InitWithNodeCountNodeProvider(count uint32, provider VoidHandler) DvtVMUObjectGraph {
	_block1, _cleanup1 := NewVoidBlock(provider)
	defer _cleanup1()
	rv := objc.SendIfResponds[DvtVMUObjectGraph](d.ID, objc.Sel("initWithNodeCount:nodeProvider:"), count, _block1)
	return rv
}
func (d DvtVMUObjectGraph) InitWithNodesNoCopyNodeCount(copy_ *VMUBlockNode, count uint32) DvtVMUObjectGraph {
	rv := objc.SendIfResponds[DvtVMUObjectGraph](d.ID, objc.Sel("initWithNodesNoCopy:nodeCount:"), unsafe.Pointer(copy_), count)
	return rv
}

func (d DvtVMUObjectGraph) IndexedClassInfos() IDvtVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("indexedClassInfos"))
	return DvtVMUClassInfoMapFromID(objc.ID(rv))
}
func (d DvtVMUObjectGraph) SetIndexedClassInfos(value IDvtVMUClassInfoMap) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIndexedClassInfos:"), value)
}

// EnumerateMarkedObjectsWithBlockSync is a synchronous wrapper around [DvtVMUObjectGraph.EnumerateMarkedObjectsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUObjectGraph) EnumerateMarkedObjectsWithBlockSync(ctx context.Context, objects unsafe.Pointer) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateMarkedObjectsWithBlock(objects, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateObjectsContainedInCollectionWithBlockSync is a synchronous wrapper around [DvtVMUObjectGraph.EnumerateObjectsContainedInCollectionWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUObjectGraph) EnumerateObjectsContainedInCollectionWithBlockSync(ctx context.Context, collection uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateObjectsContainedInCollectionWithBlock(collection, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateObjectsOfGroupNodeWithBlockSync is a synchronous wrapper around [DvtVMUObjectGraph.EnumerateObjectsOfGroupNodeWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUObjectGraph) EnumerateObjectsOfGroupNodeWithBlockSync(ctx context.Context, node uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateObjectsOfGroupNodeWithBlock(node, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateObjectsWithBlockSync is a synchronous wrapper around [DvtVMUObjectGraph.EnumerateObjectsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUObjectGraph) EnumerateObjectsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateObjectsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateReferencesOfNodeWithBlockSync is a synchronous wrapper around [DvtVMUObjectGraph.EnumerateReferencesOfNodeWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUObjectGraph) EnumerateReferencesOfNodeWithBlockSync(ctx context.Context, node uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateReferencesOfNodeWithBlock(node, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateReferencesWithBlockSync is a synchronous wrapper around [DvtVMUObjectGraph.EnumerateReferencesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUObjectGraph) EnumerateReferencesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateReferencesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// StronglyConnectedComponentSearchWithRecorderSync is a synchronous wrapper around [DvtVMUObjectGraph.StronglyConnectedComponentSearchWithRecorder].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUObjectGraph) StronglyConnectedComponentSearchWithRecorderSync(ctx context.Context, search uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.StronglyConnectedComponentSearchWithRecorder(search, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
