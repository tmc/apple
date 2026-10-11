// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUDominatorCallTreeCreator] class.
var (
	_DvtVMUDominatorCallTreeCreatorClass     DvtVMUDominatorCallTreeCreatorClass
	_DvtVMUDominatorCallTreeCreatorClassOnce sync.Once
)

func getDvtVMUDominatorCallTreeCreatorClass() DvtVMUDominatorCallTreeCreatorClass {
	_DvtVMUDominatorCallTreeCreatorClassOnce.Do(func() {
		_DvtVMUDominatorCallTreeCreatorClass = DvtVMUDominatorCallTreeCreatorClass{class: objc.GetClass("DVT_VMUDominatorCallTreeCreator")}
	})
	return _DvtVMUDominatorCallTreeCreatorClass
}

// GetDvtVMUDominatorCallTreeCreatorClass returns the class object for DVT_VMUDominatorCallTreeCreator.
func GetDvtVMUDominatorCallTreeCreatorClass() DvtVMUDominatorCallTreeCreatorClass {
	return getDvtVMUDominatorCallTreeCreatorClass()
}

type DvtVMUDominatorCallTreeCreatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUDominatorCallTreeCreatorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUDominatorCallTreeCreatorClass) Alloc() DvtVMUDominatorCallTreeCreator {
	rv := objc.SendIfResponds[DvtVMUDominatorCallTreeCreator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUDominatorCallTreeCreator.RemoveJunkEdges]
//   - [DvtVMUDominatorCallTreeCreator.RemoveJunkNodes]
//   - [DvtVMUDominatorCallTreeCreator.SizeForNodeNameNodeInfo]
//   - [DvtVMUDominatorCallTreeCreator.CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDebugTimer]
//   - [DvtVMUDominatorCallTreeCreator.BuildCallTreeWithRootNodeNames]
//   - [DvtVMUDominatorCallTreeCreator.RemainingNodeNames]
//   - [DvtVMUDominatorCallTreeCreator._addNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference]
//   - [DvtVMUDominatorCallTreeCreator.BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter]
//   - [DvtVMUDominatorCallTreeCreator.ReferenceDecriptionForSourceNodeAddressReferenceInfo]
//   - [DvtVMUDominatorCallTreeCreator.GroupByTypeNameForNode]
//   - [DvtVMUDominatorCallTreeCreator.GroupByNodeNameForNodeParentNodeNameParentNodeTypeReference]
//   - [DvtVMUDominatorCallTreeCreator.ProcessObjectGraph]
//   - [DvtVMUDominatorCallTreeCreator.SetProcessObjectGraph]
//   - [DvtVMUDominatorCallTreeCreator.DominatorGraph]
//   - [DvtVMUDominatorCallTreeCreator.SetDominatorGraph]
//   - [DvtVMUDominatorCallTreeCreator.CallTreeRoot]
//   - [DvtVMUDominatorCallTreeCreator.SetCallTreeRoot]
//   - [DvtVMUDominatorCallTreeCreator.DesiredAddress]
//   - [DvtVMUDominatorCallTreeCreator.SetDesiredAddress]
//   - [DvtVMUDominatorCallTreeCreator.DesiredClassesPattern]
//   - [DvtVMUDominatorCallTreeCreator.SetDesiredClassesPattern]
type DvtVMUDominatorCallTreeCreator struct {
	objectivec.Object
}

// DvtVMUDominatorCallTreeCreatorFromID constructs a [DvtVMUDominatorCallTreeCreator] from an objc.ID.
func DvtVMUDominatorCallTreeCreatorFromID(id objc.ID) DvtVMUDominatorCallTreeCreator {
	return DvtVMUDominatorCallTreeCreator{objectivec.Object{ID: id}}
}

// DVT_VMUDominatorCallTreeCreatorFromID is an alias for [DvtVMUDominatorCallTreeCreatorFromID] for cross-framework compatibility.
func DVT_VMUDominatorCallTreeCreatorFromID(id objc.ID) DvtVMUDominatorCallTreeCreator {
	return DvtVMUDominatorCallTreeCreatorFromID(id)
}

// Ensure DvtVMUDominatorCallTreeCreator implements IDvtVMUDominatorCallTreeCreator.
var _ IDvtVMUDominatorCallTreeCreator = DvtVMUDominatorCallTreeCreator{}

// An interface definition for the [DvtVMUDominatorCallTreeCreator] class.
//
// # Methods
//
//   - [IDvtVMUDominatorCallTreeCreator.RemoveJunkEdges]
//   - [IDvtVMUDominatorCallTreeCreator.RemoveJunkNodes]
//   - [IDvtVMUDominatorCallTreeCreator.SizeForNodeNameNodeInfo]
//   - [IDvtVMUDominatorCallTreeCreator.CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDebugTimer]
//   - [IDvtVMUDominatorCallTreeCreator.BuildCallTreeWithRootNodeNames]
//   - [IDvtVMUDominatorCallTreeCreator.RemainingNodeNames]
//   - [IDvtVMUDominatorCallTreeCreator._addNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference]
//   - [IDvtVMUDominatorCallTreeCreator.BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter]
//   - [IDvtVMUDominatorCallTreeCreator.ReferenceDecriptionForSourceNodeAddressReferenceInfo]
//   - [IDvtVMUDominatorCallTreeCreator.GroupByTypeNameForNode]
//   - [IDvtVMUDominatorCallTreeCreator.GroupByNodeNameForNodeParentNodeNameParentNodeTypeReference]
//   - [IDvtVMUDominatorCallTreeCreator.ProcessObjectGraph]
//   - [IDvtVMUDominatorCallTreeCreator.SetProcessObjectGraph]
//   - [IDvtVMUDominatorCallTreeCreator.DominatorGraph]
//   - [IDvtVMUDominatorCallTreeCreator.SetDominatorGraph]
//   - [IDvtVMUDominatorCallTreeCreator.CallTreeRoot]
//   - [IDvtVMUDominatorCallTreeCreator.SetCallTreeRoot]
//   - [IDvtVMUDominatorCallTreeCreator.DesiredAddress]
//   - [IDvtVMUDominatorCallTreeCreator.SetDesiredAddress]
//   - [IDvtVMUDominatorCallTreeCreator.DesiredClassesPattern]
//   - [IDvtVMUDominatorCallTreeCreator.SetDesiredClassesPattern]
type IDvtVMUDominatorCallTreeCreator interface {
	objectivec.IObject

	// Topic: Methods

	RemoveJunkEdges()
	RemoveJunkNodes() unsafe.Pointer
	SizeForNodeNameNodeInfo(name uint32, info unsafe.Pointer) uint64
	CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDebugTimer(graph objectivec.IObject, type_ bool, size bool, timer objectivec.IObject) objectivec.IObject
	BuildCallTreeWithRootNodeNames(names objectivec.IObject)
	RemainingNodeNames() objectivec.IObject
	_addNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference(name uint32, info unsafe.Pointer, node objectivec.IObject, name2 uint32, type_ uint32, reference unsafe.Pointer) objectivec.IObject
	BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter(name uint32, node objectivec.IObject, name2 uint32, type_ uint32, reference unsafe.Pointer, filter unsafe.Pointer)
	ReferenceDecriptionForSourceNodeAddressReferenceInfo(address uint64, info unsafe.Pointer) objectivec.IObject
	GroupByTypeNameForNode(node uint32) objectivec.IObject
	GroupByNodeNameForNodeParentNodeNameParentNodeTypeReference(node uint32, name uint32, type_ uint32, reference unsafe.Pointer) objectivec.IObject
	ProcessObjectGraph() IDvtVMUProcessObjectGraph
	SetProcessObjectGraph(value IDvtVMUProcessObjectGraph)
	DominatorGraph() IDvtVMUDominatorGraph
	SetDominatorGraph(value IDvtVMUDominatorGraph)
	CallTreeRoot() IDvtVMUCallTreeRoot
	SetCallTreeRoot(value IDvtVMUCallTreeRoot)
	DesiredAddress() foundation.NSNumber
	SetDesiredAddress(value foundation.NSNumber)
	DesiredClassesPattern() IDvtVMUClassPatternMatcher
	SetDesiredClassesPattern(value IDvtVMUClassPatternMatcher)
}

// Init initializes the instance.
func (d DvtVMUDominatorCallTreeCreator) Init() DvtVMUDominatorCallTreeCreator {
	rv := objc.SendIfResponds[DvtVMUDominatorCallTreeCreator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUDominatorCallTreeCreator) Autorelease() DvtVMUDominatorCallTreeCreator {
	rv := objc.SendIfResponds[DvtVMUDominatorCallTreeCreator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUDominatorCallTreeCreator creates a new DvtVMUDominatorCallTreeCreator instance.
func NewDvtVMUDominatorCallTreeCreator() DvtVMUDominatorCallTreeCreator {
	class := getDvtVMUDominatorCallTreeCreatorClass()
	rv := objc.SendIfResponds[DvtVMUDominatorCallTreeCreator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DvtVMUDominatorCallTreeCreator) RemoveJunkEdges() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("removeJunkEdges"))
}
func (d DvtVMUDominatorCallTreeCreator) RemoveJunkNodes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("removeJunkNodes"))
	return rv
}
func (d DvtVMUDominatorCallTreeCreator) SizeForNodeNameNodeInfo(name uint32, info unsafe.Pointer) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("sizeForNodeName:nodeInfo:"), name, info)
	return rv
}
func (d DvtVMUDominatorCallTreeCreator) CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDebugTimer(graph objectivec.IObject, type_ bool, size bool, timer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("callTreeWithGraph:groupByType:showRegionVirtualSize:debugTimer:"), graph, type_, size, timer)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDominatorCallTreeCreator) BuildCallTreeWithRootNodeNames(names objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("buildCallTreeWithRootNodeNames:"), names)
}
func (d DvtVMUDominatorCallTreeCreator) RemainingNodeNames() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("remainingNodeNames"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDominatorCallTreeCreator) _addNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference(name uint32, info unsafe.Pointer, node objectivec.IObject, name2 uint32, type_ uint32, reference unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_addNodeWithNodeName:nodeInfo:callTreeParentNode:parentNodeName:parentNodeType:reference:"), name, info, node, name2, type_, reference)
	return objectivec.Object{ID: rv}
}

// AddNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference is an exported wrapper for the private method _addNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference.
func (d DvtVMUDominatorCallTreeCreator) AddNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference(name uint32, info unsafe.Pointer, node objectivec.IObject, name2 uint32, type_ uint32, reference unsafe.Pointer) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_addNodeWithNodeName:nodeInfo:callTreeParentNode:parentNodeName:parentNodeType:reference:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addNodeWithNodeName:nodeInfo:callTreeParentNode:parentNodeName:parentNodeType:reference:"}
		return nil, err
	}
	return d._addNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference(name, info, node, name2, type_, reference), nil
}

// CanAddNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference reports whether the receiver responds to the private selector _addNodeWithNodeName:nodeInfo:callTreeParentNode:parentNodeName:parentNodeType:reference:.
func (d DvtVMUDominatorCallTreeCreator) CanAddNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_addNodeWithNodeName:nodeInfo:callTreeParentNode:parentNodeName:parentNodeType:reference:"))
}
func (d DvtVMUDominatorCallTreeCreator) BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter(name uint32, node objectivec.IObject, name2 uint32, type_ uint32, reference unsafe.Pointer, filter unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("buildCallTreeWithNodeName:callTreeParentNode:parentNodeName:parentNodeType:reference:rootNodeFilter:"), name, node, name2, type_, reference, filter)
}
func (d DvtVMUDominatorCallTreeCreator) ReferenceDecriptionForSourceNodeAddressReferenceInfo(address uint64, info unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("referenceDecriptionForSourceNodeAddress:referenceInfo:"), address, info)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDominatorCallTreeCreator) GroupByTypeNameForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("groupByTypeNameForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDominatorCallTreeCreator) GroupByNodeNameForNodeParentNodeNameParentNodeTypeReference(node uint32, name uint32, type_ uint32, reference unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("groupByNodeNameForNode:parentNodeName:parentNodeType:reference:"), node, name, type_, reference)
	return objectivec.Object{ID: rv}
}

func (d DvtVMUDominatorCallTreeCreator) ProcessObjectGraph() IDvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processObjectGraph"))
	return DvtVMUProcessObjectGraphFromID(objc.ID(rv))
}
func (d DvtVMUDominatorCallTreeCreator) SetProcessObjectGraph(value IDvtVMUProcessObjectGraph) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProcessObjectGraph:"), value)
}
func (d DvtVMUDominatorCallTreeCreator) DominatorGraph() IDvtVMUDominatorGraph {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dominatorGraph"))
	return DvtVMUDominatorGraphFromID(objc.ID(rv))
}
func (d DvtVMUDominatorCallTreeCreator) SetDominatorGraph(value IDvtVMUDominatorGraph) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDominatorGraph:"), value)
}
func (d DvtVMUDominatorCallTreeCreator) CallTreeRoot() IDvtVMUCallTreeRoot {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("callTreeRoot"))
	return DvtVMUCallTreeRootFromID(objc.ID(rv))
}
func (d DvtVMUDominatorCallTreeCreator) SetCallTreeRoot(value IDvtVMUCallTreeRoot) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCallTreeRoot:"), value)
}
func (d DvtVMUDominatorCallTreeCreator) DesiredAddress() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("desiredAddress"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (d DvtVMUDominatorCallTreeCreator) SetDesiredAddress(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDesiredAddress:"), value)
}
func (d DvtVMUDominatorCallTreeCreator) DesiredClassesPattern() IDvtVMUClassPatternMatcher {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("desiredClassesPattern"))
	return DvtVMUClassPatternMatcherFromID(objc.ID(rv))
}
func (d DvtVMUDominatorCallTreeCreator) SetDesiredClassesPattern(value IDvtVMUClassPatternMatcher) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDesiredClassesPattern:"), value)
}
