// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUDominatorGraph] class.
var (
	_DvtVMUDominatorGraphClass     DvtVMUDominatorGraphClass
	_DvtVMUDominatorGraphClassOnce sync.Once
)

func getDvtVMUDominatorGraphClass() DvtVMUDominatorGraphClass {
	_DvtVMUDominatorGraphClassOnce.Do(func() {
		_DvtVMUDominatorGraphClass = DvtVMUDominatorGraphClass{class: objc.GetClass("DVT_VMUDominatorGraph")}
	})
	return _DvtVMUDominatorGraphClass
}

// GetDvtVMUDominatorGraphClass returns the class object for DVT_VMUDominatorGraph.
func GetDvtVMUDominatorGraphClass() DvtVMUDominatorGraphClass {
	return getDvtVMUDominatorGraphClass()
}

type DvtVMUDominatorGraphClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUDominatorGraphClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUDominatorGraphClass) Alloc() DvtVMUDominatorGraph {
	rv := objc.SendIfResponds[DvtVMUDominatorGraph](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUDominatorGraph.CopyDict]
//   - [DvtVMUDominatorGraph.Export]
//   - [DvtVMUDominatorGraph.FastDFSGraph]
//   - [DvtVMUDominatorGraph._computeDominatorsRootsReversePostOrderDebugTimer]
//   - [DvtVMUDominatorGraph._computeDominees]
//   - [DvtVMUDominatorGraph.Dominator]
//   - [DvtVMUDominatorGraph.EnumerateDomineesForNodeNameWithBlock]
//   - [DvtVMUDominatorGraph.HasAnyDirectDomineesForNodeName]
//   - [DvtVMUDominatorGraph.EnumerateDirectDomineesForNodeNameWithBlock]
//   - [DvtVMUDominatorGraph.EnumerateDominatorRootsWithBlock]
//   - [DvtVMUDominatorGraph.IterDominatorRoots]
//   - [DvtVMUDominatorGraph.IterDirectDomineesForNodeName]
//   - [DvtVMUDominatorGraph.InitWithDict]
//   - [DvtVMUDominatorGraph.InitWithGraph]
//   - [DvtVMUDominatorGraph.InitWithGraphDebugTimer]
//   - [DvtVMUDominatorGraph.NodeNamespaceSize]
//   - [DvtVMUDominatorGraph.SetNodeNamespaceSize]
//   - [DvtVMUDominatorGraph.Dominators]
//   - [DvtVMUDominatorGraph.SetDominators]
//   - [DvtVMUDominatorGraph.FirstDominates]
//   - [DvtVMUDominatorGraph.SetFirstDominates]
//   - [DvtVMUDominatorGraph.NextDominates]
//   - [DvtVMUDominatorGraph.SetNextDominates]
//   - [DvtVMUDominatorGraph.Dominators_data]
//   - [DvtVMUDominatorGraph.SetDominators_data]
//   - [DvtVMUDominatorGraph.FirstDominates_data]
//   - [DvtVMUDominatorGraph.SetFirstDominates_data]
//   - [DvtVMUDominatorGraph.NextDominates_data]
//   - [DvtVMUDominatorGraph.SetNextDominates_data]
type DvtVMUDominatorGraph struct {
	objectivec.Object
}

// DvtVMUDominatorGraphFromID constructs a [DvtVMUDominatorGraph] from an objc.ID.
func DvtVMUDominatorGraphFromID(id objc.ID) DvtVMUDominatorGraph {
	return DvtVMUDominatorGraph{objectivec.Object{ID: id}}
}

// DVT_VMUDominatorGraphFromID is an alias for [DvtVMUDominatorGraphFromID] for cross-framework compatibility.
func DVT_VMUDominatorGraphFromID(id objc.ID) DvtVMUDominatorGraph {
	return DvtVMUDominatorGraphFromID(id)
}

// Ensure DvtVMUDominatorGraph implements IDvtVMUDominatorGraph.
var _ IDvtVMUDominatorGraph = DvtVMUDominatorGraph{}

// An interface definition for the [DvtVMUDominatorGraph] class.
//
// # Methods
//
//   - [IDvtVMUDominatorGraph.CopyDict]
//   - [IDvtVMUDominatorGraph.Export]
//   - [IDvtVMUDominatorGraph.FastDFSGraph]
//   - [IDvtVMUDominatorGraph._computeDominatorsRootsReversePostOrderDebugTimer]
//   - [IDvtVMUDominatorGraph._computeDominees]
//   - [IDvtVMUDominatorGraph.Dominator]
//   - [IDvtVMUDominatorGraph.EnumerateDomineesForNodeNameWithBlock]
//   - [IDvtVMUDominatorGraph.HasAnyDirectDomineesForNodeName]
//   - [IDvtVMUDominatorGraph.EnumerateDirectDomineesForNodeNameWithBlock]
//   - [IDvtVMUDominatorGraph.EnumerateDominatorRootsWithBlock]
//   - [IDvtVMUDominatorGraph.IterDominatorRoots]
//   - [IDvtVMUDominatorGraph.IterDirectDomineesForNodeName]
//   - [IDvtVMUDominatorGraph.InitWithDict]
//   - [IDvtVMUDominatorGraph.InitWithGraph]
//   - [IDvtVMUDominatorGraph.InitWithGraphDebugTimer]
//   - [IDvtVMUDominatorGraph.NodeNamespaceSize]
//   - [IDvtVMUDominatorGraph.SetNodeNamespaceSize]
//   - [IDvtVMUDominatorGraph.Dominators]
//   - [IDvtVMUDominatorGraph.SetDominators]
//   - [IDvtVMUDominatorGraph.FirstDominates]
//   - [IDvtVMUDominatorGraph.SetFirstDominates]
//   - [IDvtVMUDominatorGraph.NextDominates]
//   - [IDvtVMUDominatorGraph.SetNextDominates]
//   - [IDvtVMUDominatorGraph.Dominators_data]
//   - [IDvtVMUDominatorGraph.SetDominators_data]
//   - [IDvtVMUDominatorGraph.FirstDominates_data]
//   - [IDvtVMUDominatorGraph.SetFirstDominates_data]
//   - [IDvtVMUDominatorGraph.NextDominates_data]
//   - [IDvtVMUDominatorGraph.SetNextDominates_data]
type IDvtVMUDominatorGraph interface {
	objectivec.IObject

	// Topic: Methods

	CopyDict() objectivec.IObject
	Export(_export objectivec.IObject) objectivec.IObject
	FastDFSGraph(dfs unsafe.Pointer, graph objectivec.IObject) objectivec.IObject
	_computeDominatorsRootsReversePostOrderDebugTimer(dominators objectivec.IObject, roots unsafe.Pointer, order *uint32, timer objectivec.IObject) objectivec.IObject
	_computeDominees(dominees objectivec.IObject)
	Dominator(dominator uint32) uint32
	EnumerateDomineesForNodeNameWithBlock(name uint32, block unsafe.Pointer)
	HasAnyDirectDomineesForNodeName(name uint32) bool
	EnumerateDirectDomineesForNodeNameWithBlock(name uint32, block unsafe.Pointer)
	EnumerateDominatorRootsWithBlock(block unsafe.Pointer)
	IterDominatorRoots() objectivec.IObject
	IterDirectDomineesForNodeName(name uint32) objectivec.IObject
	InitWithDict(dict objectivec.IObject) DvtVMUDominatorGraph
	InitWithGraph(graph objectivec.IObject) DvtVMUDominatorGraph
	InitWithGraphDebugTimer(graph objectivec.IObject, timer objectivec.IObject) DvtVMUDominatorGraph
	NodeNamespaceSize() uint32
	SetNodeNamespaceSize(value uint32)
	Dominators() unsafe.Pointer
	SetDominators(value *uint32)
	FirstDominates() unsafe.Pointer
	SetFirstDominates(value *uint32)
	NextDominates() unsafe.Pointer
	SetNextDominates(value *uint32)
	Dominators_data() foundation.NSData
	SetDominators_data(value foundation.NSData)
	FirstDominates_data() foundation.NSData
	SetFirstDominates_data(value foundation.NSData)
	NextDominates_data() foundation.NSData
	SetNextDominates_data(value foundation.NSData)
}

// Init initializes the instance.
func (d DvtVMUDominatorGraph) Init() DvtVMUDominatorGraph {
	rv := objc.SendIfResponds[DvtVMUDominatorGraph](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUDominatorGraph) Autorelease() DvtVMUDominatorGraph {
	rv := objc.SendIfResponds[DvtVMUDominatorGraph](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUDominatorGraph creates a new DvtVMUDominatorGraph instance.
func NewDvtVMUDominatorGraph() DvtVMUDominatorGraph {
	class := getDvtVMUDominatorGraphClass()
	rv := objc.SendIfResponds[DvtVMUDominatorGraph](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUDominatorGraphWithDict(dict objectivec.IObject) DvtVMUDominatorGraph {
	instance := getDvtVMUDominatorGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDict:"), dict)
	return DvtVMUDominatorGraphFromID(rv)
}

func NewDVT_VMUDominatorGraphWithGraph(graph objectivec.IObject) DvtVMUDominatorGraph {
	instance := getDvtVMUDominatorGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return DvtVMUDominatorGraphFromID(rv)
}

func NewDVT_VMUDominatorGraphWithGraphDebugTimer(graph objectivec.IObject, timer objectivec.IObject) DvtVMUDominatorGraph {
	instance := getDvtVMUDominatorGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:debugTimer:"), graph, timer)
	return DvtVMUDominatorGraphFromID(rv)
}

func (d DvtVMUDominatorGraph) CopyDict() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("copyDict"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDominatorGraph) Export(_export objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("export:"), _export)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDominatorGraph) FastDFSGraph(dfs unsafe.Pointer, graph objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fastDFS:graph:"), dfs, graph)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDominatorGraph) _computeDominatorsRootsReversePostOrderDebugTimer(dominators objectivec.IObject, roots unsafe.Pointer, order *uint32, timer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_computeDominators:roots:reversePostOrder:debugTimer:"), dominators, roots, unsafe.Pointer(order), timer)
	return objectivec.Object{ID: rv}
}

// ComputeDominatorsRootsReversePostOrderDebugTimer is an exported wrapper for the private method _computeDominatorsRootsReversePostOrderDebugTimer.
func (d DvtVMUDominatorGraph) ComputeDominatorsRootsReversePostOrderDebugTimer(dominators objectivec.IObject, roots unsafe.Pointer, order *uint32, timer objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_computeDominators:roots:reversePostOrder:debugTimer:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_computeDominators:roots:reversePostOrder:debugTimer:"}
		return nil, err
	}
	return d._computeDominatorsRootsReversePostOrderDebugTimer(dominators, roots, order, timer), nil
}

// CanComputeDominatorsRootsReversePostOrderDebugTimer reports whether the receiver responds to the private selector _computeDominators:roots:reversePostOrder:debugTimer:.
func (d DvtVMUDominatorGraph) CanComputeDominatorsRootsReversePostOrderDebugTimer() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_computeDominators:roots:reversePostOrder:debugTimer:"))
}
func (d DvtVMUDominatorGraph) _computeDominees(dominees objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_computeDominees:"), dominees)
}

// ComputeDominees is an exported wrapper for the private method _computeDominees.
func (d DvtVMUDominatorGraph) ComputeDominees(dominees objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_computeDominees:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_computeDominees:"}
		return err
	}
	d._computeDominees(dominees)
	return nil
}

// CanComputeDominees reports whether the receiver responds to the private selector _computeDominees:.
func (d DvtVMUDominatorGraph) CanComputeDominees() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_computeDominees:"))
}
func (d DvtVMUDominatorGraph) Dominator(dominator uint32) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("dominator:"), dominator)
	return rv
}
func (d DvtVMUDominatorGraph) EnumerateDomineesForNodeNameWithBlock(name uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateDomineesForNodeName:withBlock:"), name, block)
}
func (d DvtVMUDominatorGraph) HasAnyDirectDomineesForNodeName(name uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasAnyDirectDomineesForNodeName:"), name)
	return rv
}
func (d DvtVMUDominatorGraph) EnumerateDirectDomineesForNodeNameWithBlock(name uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateDirectDomineesForNodeName:withBlock:"), name, block)
}
func (d DvtVMUDominatorGraph) EnumerateDominatorRootsWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateDominatorRootsWithBlock:"), block)
}
func (d DvtVMUDominatorGraph) IterDominatorRoots() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("iterDominatorRoots"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDominatorGraph) IterDirectDomineesForNodeName(name uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("iterDirectDomineesForNodeName:"), name)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDominatorGraph) InitWithDict(dict objectivec.IObject) DvtVMUDominatorGraph {
	rv := objc.SendIfResponds[DvtVMUDominatorGraph](d.ID, objc.Sel("initWithDict:"), dict)
	return rv
}
func (d DvtVMUDominatorGraph) InitWithGraph(graph objectivec.IObject) DvtVMUDominatorGraph {
	rv := objc.SendIfResponds[DvtVMUDominatorGraph](d.ID, objc.Sel("initWithGraph:"), graph)
	return rv
}
func (d DvtVMUDominatorGraph) InitWithGraphDebugTimer(graph objectivec.IObject, timer objectivec.IObject) DvtVMUDominatorGraph {
	rv := objc.SendIfResponds[DvtVMUDominatorGraph](d.ID, objc.Sel("initWithGraph:debugTimer:"), graph, timer)
	return rv
}

func (_DvtVMUDominatorGraphClass DvtVMUDominatorGraphClass) Consolidate(consolidate objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUDominatorGraphClass.class), objc.Sel("consolidate:"), consolidate)
	return objectivec.Object{ID: rv}
}
func (_DvtVMUDominatorGraphClass DvtVMUDominatorGraphClass) CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDesiredAddressDebugTimer(graph objectivec.IObject, type_ bool, size bool, address objectivec.IObject, timer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUDominatorGraphClass.class), objc.Sel("callTreeWithGraph:groupByType:showRegionVirtualSize:desiredAddress:debugTimer:"), graph, type_, size, address, timer)
	return objectivec.Object{ID: rv}
}
func (_DvtVMUDominatorGraphClass DvtVMUDominatorGraphClass) CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDesiredClassesPatternDebugTimer(graph objectivec.IObject, type_ bool, size bool, pattern objectivec.IObject, timer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUDominatorGraphClass.class), objc.Sel("callTreeWithGraph:groupByType:showRegionVirtualSize:desiredClassesPattern:debugTimer:"), graph, type_, size, pattern, timer)
	return objectivec.Object{ID: rv}
}

func (d DvtVMUDominatorGraph) NodeNamespaceSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nodeNamespaceSize"))
	return rv
}
func (d DvtVMUDominatorGraph) SetNodeNamespaceSize(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setNodeNamespaceSize:"), value)
}
func (d DvtVMUDominatorGraph) Dominators() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("dominators"))
	return rv
}
func (d DvtVMUDominatorGraph) SetDominators(value *uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDominators:"), value)
}
func (d DvtVMUDominatorGraph) FirstDominates() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("firstDominates"))
	return rv
}
func (d DvtVMUDominatorGraph) SetFirstDominates(value *uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFirstDominates:"), value)
}
func (d DvtVMUDominatorGraph) NextDominates() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("nextDominates"))
	return rv
}
func (d DvtVMUDominatorGraph) SetNextDominates(value *uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setNextDominates:"), value)
}
func (d DvtVMUDominatorGraph) Dominators_data() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dominators_data"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DvtVMUDominatorGraph) SetDominators_data(value foundation.NSData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDominators_data:"), value)
}
func (d DvtVMUDominatorGraph) FirstDominates_data() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("firstDominates_data"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DvtVMUDominatorGraph) SetFirstDominates_data(value foundation.NSData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFirstDominates_data:"), value)
}
func (d DvtVMUDominatorGraph) NextDominates_data() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nextDominates_data"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DvtVMUDominatorGraph) SetNextDominates_data(value foundation.NSData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setNextDominates_data:"), value)
}
