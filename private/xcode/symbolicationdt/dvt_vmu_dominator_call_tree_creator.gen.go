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
//   - [DvtVMUDominatorCallTreeCreator.BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter]
//   - [DvtVMUDominatorCallTreeCreator.BuildCallTreeWithRootNodeNames]
//   - [DvtVMUDominatorCallTreeCreator.CallTreeRoot]
//   - [DvtVMUDominatorCallTreeCreator.SetCallTreeRoot]
//   - [DvtVMUDominatorCallTreeCreator.CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDebugTimer]
//   - [DvtVMUDominatorCallTreeCreator.DesiredAddress]
//   - [DvtVMUDominatorCallTreeCreator.SetDesiredAddress]
//   - [DvtVMUDominatorCallTreeCreator.DesiredClassesPattern]
//   - [DvtVMUDominatorCallTreeCreator.SetDesiredClassesPattern]
//   - [DvtVMUDominatorCallTreeCreator.DominatorGraph]
//   - [DvtVMUDominatorCallTreeCreator.SetDominatorGraph]
//   - [DvtVMUDominatorCallTreeCreator.GroupByNodeNameForNodeParentNodeNameParentNodeTypeReference]
//   - [DvtVMUDominatorCallTreeCreator.GroupByTypeNameForNode]
//   - [DvtVMUDominatorCallTreeCreator.ProcessObjectGraph]
//   - [DvtVMUDominatorCallTreeCreator.SetProcessObjectGraph]
//   - [DvtVMUDominatorCallTreeCreator.RemainingNodeNames]
//   - [DvtVMUDominatorCallTreeCreator.RemoveJunkEdges]
//   - [DvtVMUDominatorCallTreeCreator.RemoveJunkNodes]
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
//   - [IDvtVMUDominatorCallTreeCreator.BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter]
//   - [IDvtVMUDominatorCallTreeCreator.BuildCallTreeWithRootNodeNames]
//   - [IDvtVMUDominatorCallTreeCreator.CallTreeRoot]
//   - [IDvtVMUDominatorCallTreeCreator.SetCallTreeRoot]
//   - [IDvtVMUDominatorCallTreeCreator.CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDebugTimer]
//   - [IDvtVMUDominatorCallTreeCreator.DesiredAddress]
//   - [IDvtVMUDominatorCallTreeCreator.SetDesiredAddress]
//   - [IDvtVMUDominatorCallTreeCreator.DesiredClassesPattern]
//   - [IDvtVMUDominatorCallTreeCreator.SetDesiredClassesPattern]
//   - [IDvtVMUDominatorCallTreeCreator.DominatorGraph]
//   - [IDvtVMUDominatorCallTreeCreator.SetDominatorGraph]
//   - [IDvtVMUDominatorCallTreeCreator.GroupByNodeNameForNodeParentNodeNameParentNodeTypeReference]
//   - [IDvtVMUDominatorCallTreeCreator.GroupByTypeNameForNode]
//   - [IDvtVMUDominatorCallTreeCreator.ProcessObjectGraph]
//   - [IDvtVMUDominatorCallTreeCreator.SetProcessObjectGraph]
//   - [IDvtVMUDominatorCallTreeCreator.RemainingNodeNames]
//   - [IDvtVMUDominatorCallTreeCreator.RemoveJunkEdges]
//   - [IDvtVMUDominatorCallTreeCreator.RemoveJunkNodes]
type IDvtVMUDominatorCallTreeCreator interface {
	objectivec.IObject

	// Topic: Methods

	BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter(name uint32, node objectivec.IObject, name2 uint32, type_ uint32, reference unsafe.Pointer, filter VoidHandler)
	BuildCallTreeWithRootNodeNames(names objectivec.IObject)
	CallTreeRoot() IDvtVMUCallTreeRoot
	SetCallTreeRoot(value IDvtVMUCallTreeRoot)
	CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDebugTimer(graph objectivec.IObject, type_ bool, size bool, timer objectivec.IObject) objectivec.IObject
	DesiredAddress() foundation.NSNumber
	SetDesiredAddress(value foundation.NSNumber)
	DesiredClassesPattern() IDvtVMUClassPatternMatcher
	SetDesiredClassesPattern(value IDvtVMUClassPatternMatcher)
	DominatorGraph() IDvtVMUDominatorGraph
	SetDominatorGraph(value IDvtVMUDominatorGraph)
	GroupByNodeNameForNodeParentNodeNameParentNodeTypeReference(node uint32, name uint32, type_ uint32, reference unsafe.Pointer) objectivec.IObject
	GroupByTypeNameForNode(node uint32) objectivec.IObject
	ProcessObjectGraph() IDvtVMUProcessObjectGraph
	SetProcessObjectGraph(value IDvtVMUProcessObjectGraph)
	RemainingNodeNames() objectivec.IObject
	RemoveJunkEdges()
	RemoveJunkNodes() unsafe.Pointer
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

func (d DvtVMUDominatorCallTreeCreator) BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter(name uint32, node objectivec.IObject, name2 uint32, type_ uint32, reference unsafe.Pointer, filter VoidHandler) {
	_block5, _cleanup5 := NewVoidBlock(filter)
	defer _cleanup5()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("buildCallTreeWithNodeName:callTreeParentNode:parentNodeName:parentNodeType:reference:rootNodeFilter:"), name, node, name2, type_, reference, _block5)
}
func (d DvtVMUDominatorCallTreeCreator) BuildCallTreeWithRootNodeNames(names objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("buildCallTreeWithRootNodeNames:"), names)
}
func (d DvtVMUDominatorCallTreeCreator) CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDebugTimer(graph objectivec.IObject, type_ bool, size bool, timer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("callTreeWithGraph:groupByType:showRegionVirtualSize:debugTimer:"), graph, type_, size, timer)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDominatorCallTreeCreator) GroupByNodeNameForNodeParentNodeNameParentNodeTypeReference(node uint32, name uint32, type_ uint32, reference unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("groupByNodeNameForNode:parentNodeName:parentNodeType:reference:"), node, name, type_, reference)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDominatorCallTreeCreator) GroupByTypeNameForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("groupByTypeNameForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDominatorCallTreeCreator) RemainingNodeNames() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("remainingNodeNames"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDominatorCallTreeCreator) RemoveJunkEdges() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("removeJunkEdges"))
}
func (d DvtVMUDominatorCallTreeCreator) RemoveJunkNodes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("removeJunkNodes"))
	return rv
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
func (d DvtVMUDominatorCallTreeCreator) DominatorGraph() IDvtVMUDominatorGraph {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dominatorGraph"))
	return DvtVMUDominatorGraphFromID(objc.ID(rv))
}
func (d DvtVMUDominatorCallTreeCreator) SetDominatorGraph(value IDvtVMUDominatorGraph) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDominatorGraph:"), value)
}
func (d DvtVMUDominatorCallTreeCreator) ProcessObjectGraph() IDvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processObjectGraph"))
	return DvtVMUProcessObjectGraphFromID(objc.ID(rv))
}
func (d DvtVMUDominatorCallTreeCreator) SetProcessObjectGraph(value IDvtVMUProcessObjectGraph) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProcessObjectGraph:"), value)
}

// BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilterSync is a synchronous wrapper around [DvtVMUDominatorCallTreeCreator.BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUDominatorCallTreeCreator) BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilterSync(ctx context.Context, name uint32, node objectivec.IObject, name2 uint32, type_ uint32, reference unsafe.Pointer) error {
	done := objcresult.New(func(*struct{}) {})
	d.BuildCallTreeWithNodeNameCallTreeParentNodeParentNodeNameParentNodeTypeReferenceRootNodeFilter(name, node, name2, type_, reference, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
