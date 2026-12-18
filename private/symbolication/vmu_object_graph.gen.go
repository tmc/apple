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
//   - [VMUObjectGraph._commonHighAddressBit]
//   - [VMUObjectGraph._compareWithGraphAndMarkOnMatch]
//   - [VMUObjectGraph._modifyDerivativeGraphCount]
//   - [VMUObjectGraph._refineTypesWithOverlay]
//   - [VMUObjectGraph.AddEdgeFromNodeSourceOffsetWithScanTypeToNodeDestinationOffset]
//   - [VMUObjectGraph.CreateMapForIntersectGraph]
//   - [VMUObjectGraph.CreateMapForMinusGraph]
//   - [VMUObjectGraph.EnumerateMarkedObjectsWithBlock]
//   - [VMUObjectGraph.EnumerateObjectsContainedInCollectionWithBlock]
//   - [VMUObjectGraph.EnumerateObjectsOfGroupNodeWithBlock]
//   - [VMUObjectGraph.EnumerateObjectsWithBlock]
//   - [VMUObjectGraph.EnumerateReferencesOfNodeWithBlock]
//   - [VMUObjectGraph.EnumerateReferencesWithBlock]
//   - [VMUObjectGraph.HasClassInfosDerivedFromStackBacktraces]
//   - [VMUObjectGraph.IndexedClassInfos]
//   - [VMUObjectGraph.SetIndexedClassInfos]
//   - [VMUObjectGraph.InternalizeNodes]
//   - [VMUObjectGraph.IsGroupNode]
//   - [VMUObjectGraph.IsRootNode]
//   - [VMUObjectGraph.NodeForAddress]
//   - [VMUObjectGraph.NodeReferencedFromSourceNodeByIvarWithName]
//   - [VMUObjectGraph.ScanTypeOfReferenceWithName]
//   - [VMUObjectGraph.SetClassInfoIndexForNode]
//   - [VMUObjectGraph.StronglyConnectedComponentSearchWithRecorder]
//   - [VMUObjectGraph.SubgraphWithShortestPathsFromNodeToNodes]
//   - [VMUObjectGraph.SubgraphWithUniquePathsFromNodeToNodes]
//   - [VMUObjectGraph.InitWithNodeCountNodeProvider]
//   - [VMUObjectGraph.InitWithNodesNoCopyNodeCount]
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
//   - [IVMUObjectGraph._commonHighAddressBit]
//   - [IVMUObjectGraph._compareWithGraphAndMarkOnMatch]
//   - [IVMUObjectGraph._modifyDerivativeGraphCount]
//   - [IVMUObjectGraph._refineTypesWithOverlay]
//   - [IVMUObjectGraph.AddEdgeFromNodeSourceOffsetWithScanTypeToNodeDestinationOffset]
//   - [IVMUObjectGraph.CreateMapForIntersectGraph]
//   - [IVMUObjectGraph.CreateMapForMinusGraph]
//   - [IVMUObjectGraph.EnumerateMarkedObjectsWithBlock]
//   - [IVMUObjectGraph.EnumerateObjectsContainedInCollectionWithBlock]
//   - [IVMUObjectGraph.EnumerateObjectsOfGroupNodeWithBlock]
//   - [IVMUObjectGraph.EnumerateObjectsWithBlock]
//   - [IVMUObjectGraph.EnumerateReferencesOfNodeWithBlock]
//   - [IVMUObjectGraph.EnumerateReferencesWithBlock]
//   - [IVMUObjectGraph.HasClassInfosDerivedFromStackBacktraces]
//   - [IVMUObjectGraph.IndexedClassInfos]
//   - [IVMUObjectGraph.SetIndexedClassInfos]
//   - [IVMUObjectGraph.InternalizeNodes]
//   - [IVMUObjectGraph.IsGroupNode]
//   - [IVMUObjectGraph.IsRootNode]
//   - [IVMUObjectGraph.NodeForAddress]
//   - [IVMUObjectGraph.NodeReferencedFromSourceNodeByIvarWithName]
//   - [IVMUObjectGraph.ScanTypeOfReferenceWithName]
//   - [IVMUObjectGraph.SetClassInfoIndexForNode]
//   - [IVMUObjectGraph.StronglyConnectedComponentSearchWithRecorder]
//   - [IVMUObjectGraph.SubgraphWithShortestPathsFromNodeToNodes]
//   - [IVMUObjectGraph.SubgraphWithUniquePathsFromNodeToNodes]
//   - [IVMUObjectGraph.InitWithNodeCountNodeProvider]
//   - [IVMUObjectGraph.InitWithNodesNoCopyNodeCount]
type IVMUObjectGraph interface {
	IVMUDirectedGraph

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
	IndexedClassInfos() IVMUClassInfoMap
	SetIndexedClassInfos(value IVMUClassInfoMap)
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
	InitWithNodeCountNodeProvider(count uint32, provider VoidHandler) VMUObjectGraph
	InitWithNodesNoCopyNodeCount(copy_ *VMUBlockNode, count uint32) VMUObjectGraph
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithArchived:version:options:diskLogs:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUObjectGraph{}, &objc.UnrecognizedSelectorError{Selector: "initWithArchived:version:options:diskLogs:error:"}
	}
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

func NewVMUObjectGraphWithNodes(nodes uint32) VMUObjectGraph {
	instance := getVMUObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithNodes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUObjectGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodes:"), nodes)
	return VMUObjectGraphFromID(rv)
}

func NewVMUObjectGraphWithNodesNoCopyNodeCount(copy_ *VMUBlockNode, count uint32) VMUObjectGraph {
	instance := getVMUObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithNodesNoCopy:nodeCount:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUObjectGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNodesNoCopy:nodeCount:"), unsafe.Pointer(copy_), count)
	return VMUObjectGraphFromID(rv)
}

func NewVMUObjectGraphWithPlistRepresentation(representation objectivec.IObject) VMUObjectGraph {
	instance := getVMUObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlistRepresentation:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUObjectGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlistRepresentation:"), representation)
	return VMUObjectGraphFromID(rv)
}

func NewVMUObjectGraphWithPlistRepresentationError(representation objectivec.IObject) (VMUObjectGraph, error) {
	var errorPtr objc.ID
	instance := getVMUObjectGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlistRepresentation:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUObjectGraph{}, &objc.UnrecognizedSelectorError{Selector: "initWithPlistRepresentation:error:"}
	}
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
func (v VMUObjectGraph) _modifyDerivativeGraphCount(count int32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_modifyDerivativeGraphCount:"), count)
}

// ModifyDerivativeGraphCount is an exported wrapper for the private method _modifyDerivativeGraphCount.
func (v VMUObjectGraph) ModifyDerivativeGraphCount(count int32) error {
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
func (v VMUObjectGraph) _refineTypesWithOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_refineTypesWithOverlay:"), overlay)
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
func (v VMUObjectGraph) EnumerateMarkedObjectsWithBlock(objects unsafe.Pointer, block VoidHandler) uint32 {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateMarkedObjects:withBlock:"), objects, _block1)
	return rv
}
func (v VMUObjectGraph) EnumerateObjectsContainedInCollectionWithBlock(collection uint32, block VoidHandler) uint32 {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateObjectsContainedInCollection:withBlock:"), collection, _block1)
	return rv
}
func (v VMUObjectGraph) EnumerateObjectsOfGroupNodeWithBlock(node uint32, block VoidHandler) uint32 {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateObjectsOfGroupNode:withBlock:"), node, _block1)
	return rv
}
func (v VMUObjectGraph) EnumerateObjectsWithBlock(block VoidHandler) uint32 {
	_block0, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateObjectsWithBlock:"), _block0)
	return rv
}
func (v VMUObjectGraph) EnumerateReferencesOfNodeWithBlock(node uint32, block VoidHandler) uint32 {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateReferencesOfNode:withBlock:"), node, _block1)
	return rv
}
func (v VMUObjectGraph) EnumerateReferencesWithBlock(block VoidHandler) uint32 {
	_block0, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("enumerateReferencesWithBlock:"), _block0)
	return rv
}
func (v VMUObjectGraph) HasClassInfosDerivedFromStackBacktraces() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasClassInfosDerivedFromStackBacktraces"))
	return rv
}
func (v VMUObjectGraph) InternalizeNodes() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("internalizeNodes"))
}
func (v VMUObjectGraph) IsGroupNode(node uint32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isGroupNode:"), node)
	return rv
}
func (v VMUObjectGraph) IsRootNode(node uint32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isRootNode:"), node)
	return rv
}
func (v VMUObjectGraph) NodeForAddress(address uint64) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeForAddress:"), address)
	return rv
}
func (v VMUObjectGraph) NodeReferencedFromSourceNodeByIvarWithName(node uint32, name objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeReferencedFromSourceNode:byIvarWithName:"), node, name)
	return rv
}
func (v VMUObjectGraph) ScanTypeOfReferenceWithName(name uint32) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("scanTypeOfReferenceWithName:"), name)
	return rv
}
func (v VMUObjectGraph) SetClassInfoIndexForNode(index uint32, node uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setClassInfoIndex:forNode:"), index, node)
}
func (v VMUObjectGraph) StronglyConnectedComponentSearchWithRecorder(search uint32, recorder VoidHandler) {
	_block1, _ := NewVoidBlock(recorder)
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("stronglyConnectedComponentSearch:withRecorder:"), search, _block1)
}
func (v VMUObjectGraph) SubgraphWithShortestPathsFromNodeToNodes(node uint32, nodes unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("subgraphWithShortestPathsFromNode:toNodes:"), node, nodes)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectGraph) SubgraphWithUniquePathsFromNodeToNodes(node uint32, nodes unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("subgraphWithUniquePathsFromNode:toNodes:"), node, nodes)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectGraph) InitWithNodeCountNodeProvider(count uint32, provider VoidHandler) VMUObjectGraph {
	_block1, _ := NewVoidBlock(provider)
	rv := objc.SendIfResponds[VMUObjectGraph](v.ID, objc.Sel("initWithNodeCount:nodeProvider:"), count, _block1)
	return rv
}
func (v VMUObjectGraph) InitWithNodesNoCopyNodeCount(copy_ *VMUBlockNode, count uint32) VMUObjectGraph {
	rv := objc.SendIfResponds[VMUObjectGraph](v.ID, objc.Sel("initWithNodesNoCopy:nodeCount:"), unsafe.Pointer(copy_), count)
	return rv
}

func (v VMUObjectGraph) IndexedClassInfos() IVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("indexedClassInfos"))
	return VMUClassInfoMapFromID(objc.ID(rv))
}
func (v VMUObjectGraph) SetIndexedClassInfos(value IVMUClassInfoMap) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setIndexedClassInfos:"), value)
}

// EnumerateMarkedObjectsWithBlockSync is a synchronous wrapper around [VMUObjectGraph.EnumerateMarkedObjectsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUObjectGraph) EnumerateMarkedObjectsWithBlockSync(ctx context.Context, objects unsafe.Pointer) error {
	done := make(chan struct{}, 1)
	v.EnumerateMarkedObjectsWithBlock(objects, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// EnumerateObjectsContainedInCollectionWithBlockSync is a synchronous wrapper around [VMUObjectGraph.EnumerateObjectsContainedInCollectionWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUObjectGraph) EnumerateObjectsContainedInCollectionWithBlockSync(ctx context.Context, collection uint32) error {
	done := make(chan struct{}, 1)
	v.EnumerateObjectsContainedInCollectionWithBlock(collection, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// EnumerateObjectsOfGroupNodeWithBlockSync is a synchronous wrapper around [VMUObjectGraph.EnumerateObjectsOfGroupNodeWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUObjectGraph) EnumerateObjectsOfGroupNodeWithBlockSync(ctx context.Context, node uint32) error {
	done := make(chan struct{}, 1)
	v.EnumerateObjectsOfGroupNodeWithBlock(node, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// EnumerateObjectsWithBlockSync is a synchronous wrapper around [VMUObjectGraph.EnumerateObjectsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUObjectGraph) EnumerateObjectsWithBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	v.EnumerateObjectsWithBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// EnumerateReferencesOfNodeWithBlockSync is a synchronous wrapper around [VMUObjectGraph.EnumerateReferencesOfNodeWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUObjectGraph) EnumerateReferencesOfNodeWithBlockSync(ctx context.Context, node uint32) error {
	done := make(chan struct{}, 1)
	v.EnumerateReferencesOfNodeWithBlock(node, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// EnumerateReferencesWithBlockSync is a synchronous wrapper around [VMUObjectGraph.EnumerateReferencesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUObjectGraph) EnumerateReferencesWithBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	v.EnumerateReferencesWithBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// StronglyConnectedComponentSearchWithRecorderSync is a synchronous wrapper around [VMUObjectGraph.StronglyConnectedComponentSearchWithRecorder].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUObjectGraph) StronglyConnectedComponentSearchWithRecorderSync(ctx context.Context, search uint32) error {
	done := make(chan struct{}, 1)
	v.StronglyConnectedComponentSearchWithRecorder(search, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithNodeCountNodeProviderSync is a synchronous wrapper around [VMUObjectGraph.InitWithNodeCountNodeProvider].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUObjectGraph) InitWithNodeCountNodeProviderSync(ctx context.Context, count uint32) error {
	done := make(chan struct{}, 1)
	v.InitWithNodeCountNodeProvider(count, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
