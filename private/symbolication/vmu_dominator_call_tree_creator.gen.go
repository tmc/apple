// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [VMUDominatorCallTreeCreator.BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter]
//   - [VMUDominatorCallTreeCreator.BuildCallTreeWithRootNodeNames]
//   - [VMUDominatorCallTreeCreator.CallTreeRoot]
//   - [VMUDominatorCallTreeCreator.SetCallTreeRoot]
//   - [VMUDominatorCallTreeCreator.CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDebugTimer]
//   - [VMUDominatorCallTreeCreator.DesiredAddress]
//   - [VMUDominatorCallTreeCreator.SetDesiredAddress]
//   - [VMUDominatorCallTreeCreator.DesiredClassesPattern]
//   - [VMUDominatorCallTreeCreator.SetDesiredClassesPattern]
//   - [VMUDominatorCallTreeCreator.DominatorGraph]
//   - [VMUDominatorCallTreeCreator.SetDominatorGraph]
//   - [VMUDominatorCallTreeCreator.GroupByNodeNameForNodeParentNodeNameParentNodeTypeReference]
//   - [VMUDominatorCallTreeCreator.GroupByTypeNameForNode]
//   - [VMUDominatorCallTreeCreator.ProcessObjectGraph]
//   - [VMUDominatorCallTreeCreator.SetProcessObjectGraph]
//   - [VMUDominatorCallTreeCreator.RemainingNodeNames]
//   - [VMUDominatorCallTreeCreator.RemoveJunkEdges]
//   - [VMUDominatorCallTreeCreator.RemoveJunkNodes]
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
//   - [IVMUDominatorCallTreeCreator.BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter]
//   - [IVMUDominatorCallTreeCreator.BuildCallTreeWithRootNodeNames]
//   - [IVMUDominatorCallTreeCreator.CallTreeRoot]
//   - [IVMUDominatorCallTreeCreator.SetCallTreeRoot]
//   - [IVMUDominatorCallTreeCreator.CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDebugTimer]
//   - [IVMUDominatorCallTreeCreator.DesiredAddress]
//   - [IVMUDominatorCallTreeCreator.SetDesiredAddress]
//   - [IVMUDominatorCallTreeCreator.DesiredClassesPattern]
//   - [IVMUDominatorCallTreeCreator.SetDesiredClassesPattern]
//   - [IVMUDominatorCallTreeCreator.DominatorGraph]
//   - [IVMUDominatorCallTreeCreator.SetDominatorGraph]
//   - [IVMUDominatorCallTreeCreator.GroupByNodeNameForNodeParentNodeNameParentNodeTypeReference]
//   - [IVMUDominatorCallTreeCreator.GroupByTypeNameForNode]
//   - [IVMUDominatorCallTreeCreator.ProcessObjectGraph]
//   - [IVMUDominatorCallTreeCreator.SetProcessObjectGraph]
//   - [IVMUDominatorCallTreeCreator.RemainingNodeNames]
//   - [IVMUDominatorCallTreeCreator.RemoveJunkEdges]
//   - [IVMUDominatorCallTreeCreator.RemoveJunkNodes]
type IVMUDominatorCallTreeCreator interface {
	objectivec.IObject

	// Topic: Methods

	BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter(name uint32, node objectivec.IObject, name2 uint32, type_ uint32, reference unsafe.Pointer, filter VoidHandler)
	BuildCallTreeWithRootNodeNames(names objectivec.IObject)
	CallTreeRoot() IVMUCallTreeRoot
	SetCallTreeRoot(value IVMUCallTreeRoot)
	CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDebugTimer(graph objectivec.IObject, type_ bool, size bool, timer objectivec.IObject) objectivec.IObject
	DesiredAddress() foundation.NSNumber
	SetDesiredAddress(value foundation.NSNumber)
	DesiredClassesPattern() IVMUClassPatternMatcher
	SetDesiredClassesPattern(value IVMUClassPatternMatcher)
	DominatorGraph() IVMUDominatorGraph
	SetDominatorGraph(value IVMUDominatorGraph)
	GroupByNodeNameForNodeParentNodeNameParentNodeTypeReference(node uint32, name uint32, type_ uint32, reference unsafe.Pointer) objectivec.IObject
	GroupByTypeNameForNode(node uint32) objectivec.IObject
	ProcessObjectGraph() IVMUProcessObjectGraph
	SetProcessObjectGraph(value IVMUProcessObjectGraph)
	RemainingNodeNames() objectivec.IObject
	RemoveJunkEdges()
	RemoveJunkNodes() unsafe.Pointer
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

func (v VMUDominatorCallTreeCreator) BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter(name uint32, node objectivec.IObject, name2 uint32, type_ uint32, reference unsafe.Pointer, filter VoidHandler) {
	_block5, _cleanup5 := NewVoidBlock(filter)
	defer _cleanup5()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("buildCallTreeWithNodeName:callTreeParentNode:parentNodeName:parentNodeType:reference:rootNodeFilter:"), name, node, name2, type_, reference, _block5)
}
func (v VMUDominatorCallTreeCreator) BuildCallTreeWithRootNodeNames(names objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("buildCallTreeWithRootNodeNames:"), names)
}
func (v VMUDominatorCallTreeCreator) CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDebugTimer(graph objectivec.IObject, type_ bool, size bool, timer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("callTreeWithGraph:groupByType:showRegionVirtualSize:debugTimer:"), graph, type_, size, timer)
	return objectivec.Object{ID: rv}
}
func (v VMUDominatorCallTreeCreator) GroupByNodeNameForNodeParentNodeNameParentNodeTypeReference(node uint32, name uint32, type_ uint32, reference unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("groupByNodeNameForNode:parentNodeName:parentNodeType:reference:"), node, name, type_, reference)
	return objectivec.Object{ID: rv}
}
func (v VMUDominatorCallTreeCreator) GroupByTypeNameForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("groupByTypeNameForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUDominatorCallTreeCreator) RemainingNodeNames() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("remainingNodeNames"))
	return objectivec.Object{ID: rv}
}
func (v VMUDominatorCallTreeCreator) RemoveJunkEdges() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("removeJunkEdges"))
}
func (v VMUDominatorCallTreeCreator) RemoveJunkNodes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("removeJunkNodes"))
	return rv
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
func (v VMUDominatorCallTreeCreator) DominatorGraph() IVMUDominatorGraph {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dominatorGraph"))
	return VMUDominatorGraphFromID(objc.ID(rv))
}
func (v VMUDominatorCallTreeCreator) SetDominatorGraph(value IVMUDominatorGraph) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDominatorGraph:"), value)
}
func (v VMUDominatorCallTreeCreator) ProcessObjectGraph() IVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("processObjectGraph"))
	return VMUProcessObjectGraphFromID(objc.ID(rv))
}
func (v VMUDominatorCallTreeCreator) SetProcessObjectGraph(value IVMUProcessObjectGraph) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setProcessObjectGraph:"), value)
}

// BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilterSync is a synchronous wrapper around [VMUDominatorCallTreeCreator.BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUDominatorCallTreeCreator) BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilterSync(ctx context.Context, name uint32, node objectivec.IObject, name2 uint32, type_ uint32, reference unsafe.Pointer) error {
	done := objcresult.New(func(*struct{}) {})
	v.BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter(name, node, name2, type_, reference, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
