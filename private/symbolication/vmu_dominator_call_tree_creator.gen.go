// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUDominatorCallTreeCreator] class.
var (
	_VMUDominatorCallTreeCreatorClass     VMUDominatorCallTreeCreatorClass
	_VMUDominatorCallTreeCreatorClassOnce sync.Once
)

func getVMUDominatorCallTreeCreatorClass() VMUDominatorCallTreeCreatorClass {
	_VMUDominatorCallTreeCreatorClassOnce.Do(func() {
		_VMUDominatorCallTreeCreatorClass = VMUDominatorCallTreeCreatorClass{class: objc.GetClass("VMUDominatorCallTreeCreator")}
	})
	return _VMUDominatorCallTreeCreatorClass
}

// GetVMUDominatorCallTreeCreatorClass returns the class object for VMUDominatorCallTreeCreator.
func GetVMUDominatorCallTreeCreatorClass() VMUDominatorCallTreeCreatorClass {
	return getVMUDominatorCallTreeCreatorClass()
}

type VMUDominatorCallTreeCreatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUDominatorCallTreeCreatorClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUDominatorCallTreeCreatorClass) Alloc() VMUDominatorCallTreeCreator {
	rv := objc.SendIfResponds[VMUDominatorCallTreeCreator](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUDominatorCallTreeCreator.RemoveJunkEdges]
//   - [VMUDominatorCallTreeCreator.BuildCallTreeWithRootNodeNames]
//   - [VMUDominatorCallTreeCreator.CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDebugTimer]
//   - [VMUDominatorCallTreeCreator.GroupByNodeNameForNodeParentNodeNameParentNodeTypeReference]
//   - [VMUDominatorCallTreeCreator.RemoveJunkNodes]
//   - [VMUDominatorCallTreeCreator._addNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference]
//   - [VMUDominatorCallTreeCreator.BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter]
//   - [VMUDominatorCallTreeCreator.GroupByTypeNameForNode]
//   - [VMUDominatorCallTreeCreator.ReferenceDecriptionForSourceNodeAddressReferenceInfo]
//   - [VMUDominatorCallTreeCreator.RemainingNodeNames]
//   - [VMUDominatorCallTreeCreator.SizeForNodeNameNodeInfo]
//   - [VMUDominatorCallTreeCreator.ProcessObjectGraph]
//   - [VMUDominatorCallTreeCreator.SetProcessObjectGraph]
//   - [VMUDominatorCallTreeCreator.DominatorGraph]
//   - [VMUDominatorCallTreeCreator.SetDominatorGraph]
//   - [VMUDominatorCallTreeCreator.CallTreeRoot]
//   - [VMUDominatorCallTreeCreator.SetCallTreeRoot]
//   - [VMUDominatorCallTreeCreator.DesiredAddress]
//   - [VMUDominatorCallTreeCreator.SetDesiredAddress]
//   - [VMUDominatorCallTreeCreator.DesiredClassesPattern]
//   - [VMUDominatorCallTreeCreator.SetDesiredClassesPattern]
type VMUDominatorCallTreeCreator struct {
	objectivec.Object
}

// VMUDominatorCallTreeCreatorFromID constructs a [VMUDominatorCallTreeCreator] from an objc.ID.
func VMUDominatorCallTreeCreatorFromID(id objc.ID) VMUDominatorCallTreeCreator {
	return VMUDominatorCallTreeCreator{objectivec.Object{ID: id}}
}

// Ensure VMUDominatorCallTreeCreator implements IVMUDominatorCallTreeCreator.
var _ IVMUDominatorCallTreeCreator = VMUDominatorCallTreeCreator{}

// An interface definition for the [VMUDominatorCallTreeCreator] class.
//
// # Methods
//
//   - [IVMUDominatorCallTreeCreator.RemoveJunkEdges]
//   - [IVMUDominatorCallTreeCreator.BuildCallTreeWithRootNodeNames]
//   - [IVMUDominatorCallTreeCreator.CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDebugTimer]
//   - [IVMUDominatorCallTreeCreator.GroupByNodeNameForNodeParentNodeNameParentNodeTypeReference]
//   - [IVMUDominatorCallTreeCreator.RemoveJunkNodes]
//   - [IVMUDominatorCallTreeCreator._addNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference]
//   - [IVMUDominatorCallTreeCreator.BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter]
//   - [IVMUDominatorCallTreeCreator.GroupByTypeNameForNode]
//   - [IVMUDominatorCallTreeCreator.ReferenceDecriptionForSourceNodeAddressReferenceInfo]
//   - [IVMUDominatorCallTreeCreator.RemainingNodeNames]
//   - [IVMUDominatorCallTreeCreator.SizeForNodeNameNodeInfo]
//   - [IVMUDominatorCallTreeCreator.ProcessObjectGraph]
//   - [IVMUDominatorCallTreeCreator.SetProcessObjectGraph]
//   - [IVMUDominatorCallTreeCreator.DominatorGraph]
//   - [IVMUDominatorCallTreeCreator.SetDominatorGraph]
//   - [IVMUDominatorCallTreeCreator.CallTreeRoot]
//   - [IVMUDominatorCallTreeCreator.SetCallTreeRoot]
//   - [IVMUDominatorCallTreeCreator.DesiredAddress]
//   - [IVMUDominatorCallTreeCreator.SetDesiredAddress]
//   - [IVMUDominatorCallTreeCreator.DesiredClassesPattern]
//   - [IVMUDominatorCallTreeCreator.SetDesiredClassesPattern]
type IVMUDominatorCallTreeCreator interface {
	objectivec.IObject

	// Topic: Methods

	RemoveJunkEdges()
	BuildCallTreeWithRootNodeNames(names objectivec.IObject)
	CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDebugTimer(graph objectivec.IObject, type_ bool, size bool, timer objectivec.IObject) objectivec.IObject
	GroupByNodeNameForNodeParentNodeNameParentNodeTypeReference(node uint32, name uint32, type_ uint32, reference unsafe.Pointer) objectivec.IObject
	RemoveJunkNodes() unsafe.Pointer
	_addNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference(name uint32, info unsafe.Pointer, node objectivec.IObject, name2 uint32, type_ uint32, reference unsafe.Pointer) objectivec.IObject
	BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter(name uint32, node objectivec.IObject, name2 uint32, type_ uint32, reference unsafe.Pointer, filter unsafe.Pointer)
	GroupByTypeNameForNode(node uint32) objectivec.IObject
	ReferenceDecriptionForSourceNodeAddressReferenceInfo(address uint64, info unsafe.Pointer) objectivec.IObject
	RemainingNodeNames() objectivec.IObject
	SizeForNodeNameNodeInfo(name uint32, info unsafe.Pointer) uint64
	ProcessObjectGraph() IVMUProcessObjectGraph
	SetProcessObjectGraph(value IVMUProcessObjectGraph)
	DominatorGraph() IVMUDominatorGraph
	SetDominatorGraph(value IVMUDominatorGraph)
	CallTreeRoot() IVMUCallTreeRoot
	SetCallTreeRoot(value IVMUCallTreeRoot)
	DesiredAddress() foundation.NSNumber
	SetDesiredAddress(value foundation.NSNumber)
	DesiredClassesPattern() IVMUClassPatternMatcher
	SetDesiredClassesPattern(value IVMUClassPatternMatcher)
}

// Init initializes the instance.
func (v VMUDominatorCallTreeCreator) Init() VMUDominatorCallTreeCreator {
	rv := objc.SendIfResponds[VMUDominatorCallTreeCreator](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUDominatorCallTreeCreator) Autorelease() VMUDominatorCallTreeCreator {
	rv := objc.SendIfResponds[VMUDominatorCallTreeCreator](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUDominatorCallTreeCreator creates a new VMUDominatorCallTreeCreator instance.
func NewVMUDominatorCallTreeCreator() VMUDominatorCallTreeCreator {
	class := getVMUDominatorCallTreeCreatorClass()
	rv := objc.SendIfResponds[VMUDominatorCallTreeCreator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VMUDominatorCallTreeCreator) RemoveJunkEdges() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("removeJunkEdges"))
}
func (v VMUDominatorCallTreeCreator) BuildCallTreeWithRootNodeNames(names objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("buildCallTreeWithRootNodeNames:"), names)
}
func (v VMUDominatorCallTreeCreator) CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDebugTimer(graph objectivec.IObject, type_ bool, size bool, timer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("callTreeWithGraph:groupByType:showRegionVirtualSize:debugTimer:"), graph, type_, size, timer)
	return objectivec.Object{ID: rv}
}
func (v VMUDominatorCallTreeCreator) GroupByNodeNameForNodeParentNodeNameParentNodeTypeReference(node uint32, name uint32, type_ uint32, reference unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("groupByNodeNameForNode:parentNodeName:parentNodeType:reference:"), node, name, type_, reference)
	return objectivec.Object{ID: rv}
}
func (v VMUDominatorCallTreeCreator) RemoveJunkNodes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("removeJunkNodes"))
	return rv
}
func (v VMUDominatorCallTreeCreator) _addNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference(name uint32, info unsafe.Pointer, node objectivec.IObject, name2 uint32, type_ uint32, reference unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_addNodeWithNodeName:nodeInfo:callTreeParentNode:parentNodeName:parentNodeType:reference:"), name, info, node, name2, type_, reference)
	return objectivec.Object{ID: rv}
}

// AddNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference is an exported wrapper for the private method _addNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference.
func (v VMUDominatorCallTreeCreator) AddNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference(name uint32, info unsafe.Pointer, node objectivec.IObject, name2 uint32, type_ uint32, reference unsafe.Pointer) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_addNodeWithNodeName:nodeInfo:callTreeParentNode:parentNodeName:parentNodeType:reference:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addNodeWithNodeName:nodeInfo:callTreeParentNode:parentNodeName:parentNodeType:reference:"}
		return nil, err
	}
	return v._addNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference(name, info, node, name2, type_, reference), nil
}

// CanAddNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference reports whether the receiver responds to the private selector _addNodeWithNodeName:nodeInfo:callTreeParentNode:parentNodeName:parentNodeType:reference:.
func (v VMUDominatorCallTreeCreator) CanAddNodeWithNodeNameNodeInfoCallTreeParentNodeParentNodeNameParentNodeTypeReference() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_addNodeWithNodeName:nodeInfo:callTreeParentNode:parentNodeName:parentNodeType:reference:"))
}
func (v VMUDominatorCallTreeCreator) BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter(name uint32, node objectivec.IObject, name2 uint32, type_ uint32, reference unsafe.Pointer, filter unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("buildCallTreeWithNodeName:callTreeParentNode:parentNodeName:parentNodeType:reference:rootNodeFilter:"), name, node, name2, type_, reference, filter)
}
func (v VMUDominatorCallTreeCreator) GroupByTypeNameForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("groupByTypeNameForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUDominatorCallTreeCreator) ReferenceDecriptionForSourceNodeAddressReferenceInfo(address uint64, info unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("referenceDecriptionForSourceNodeAddress:referenceInfo:"), address, info)
	return objectivec.Object{ID: rv}
}
func (v VMUDominatorCallTreeCreator) RemainingNodeNames() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("remainingNodeNames"))
	return objectivec.Object{ID: rv}
}
func (v VMUDominatorCallTreeCreator) SizeForNodeNameNodeInfo(name uint32, info unsafe.Pointer) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("sizeForNodeName:nodeInfo:"), name, info)
	return rv
}

func (v VMUDominatorCallTreeCreator) ProcessObjectGraph() IVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processObjectGraph"))
	return VMUProcessObjectGraphFromID(objc.ID(rv))
}
func (v VMUDominatorCallTreeCreator) SetProcessObjectGraph(value IVMUProcessObjectGraph) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setProcessObjectGraph:"), value)
}
func (v VMUDominatorCallTreeCreator) DominatorGraph() IVMUDominatorGraph {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dominatorGraph"))
	return VMUDominatorGraphFromID(objc.ID(rv))
}
func (v VMUDominatorCallTreeCreator) SetDominatorGraph(value IVMUDominatorGraph) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDominatorGraph:"), value)
}
func (v VMUDominatorCallTreeCreator) CallTreeRoot() IVMUCallTreeRoot {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("callTreeRoot"))
	return VMUCallTreeRootFromID(objc.ID(rv))
}
func (v VMUDominatorCallTreeCreator) SetCallTreeRoot(value IVMUCallTreeRoot) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setCallTreeRoot:"), value)
}
func (v VMUDominatorCallTreeCreator) DesiredAddress() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("desiredAddress"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (v VMUDominatorCallTreeCreator) SetDesiredAddress(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDesiredAddress:"), value)
}
func (v VMUDominatorCallTreeCreator) DesiredClassesPattern() IVMUClassPatternMatcher {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("desiredClassesPattern"))
	return VMUClassPatternMatcherFromID(objc.ID(rv))
}
func (v VMUDominatorCallTreeCreator) SetDesiredClassesPattern(value IVMUClassPatternMatcher) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDesiredClassesPattern:"), value)
}
