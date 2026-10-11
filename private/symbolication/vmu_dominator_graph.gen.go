// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUDominatorGraph] class.
var (
	_VMUDominatorGraphClass     VMUDominatorGraphClass
	_VMUDominatorGraphClassOnce sync.Once
)

func getVMUDominatorGraphClass() VMUDominatorGraphClass {
	_VMUDominatorGraphClassOnce.Do(func() {
		_VMUDominatorGraphClass = VMUDominatorGraphClass{class: objc.GetClass("VMUDominatorGraph")}
	})
	return _VMUDominatorGraphClass
}

// GetVMUDominatorGraphClass returns the class object for VMUDominatorGraph.
func GetVMUDominatorGraphClass() VMUDominatorGraphClass {
	return getVMUDominatorGraphClass()
}

type VMUDominatorGraphClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUDominatorGraphClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUDominatorGraphClass) Alloc() VMUDominatorGraph {
	rv := objc.SendIfResponds[VMUDominatorGraph](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUDominatorGraph.Export]
//   - [VMUDominatorGraph._computeDominatorsRootsReversePostOrderDebugTimer]
//   - [VMUDominatorGraph._computeDominees]
//   - [VMUDominatorGraph.CopyDict]
//   - [VMUDominatorGraph.Dominator]
//   - [VMUDominatorGraph.EnumerateDirectDomineesForNodeNameWithBlock]
//   - [VMUDominatorGraph.EnumerateDominatorRootsWithBlock]
//   - [VMUDominatorGraph.EnumerateDomineesForNodeNameWithBlock]
//   - [VMUDominatorGraph.FastDFSGraph]
//   - [VMUDominatorGraph.HasAnyDirectDomineesForNodeName]
//   - [VMUDominatorGraph.IterDirectDomineesForNodeName]
//   - [VMUDominatorGraph.IterDominatorRoots]
//   - [VMUDominatorGraph.InitWithGraph]
//   - [VMUDominatorGraph.InitWithDict]
//   - [VMUDominatorGraph.InitWithGraphDebugTimer]
//   - [VMUDominatorGraph.NodeNamespaceSize]
//   - [VMUDominatorGraph.SetNodeNamespaceSize]
//   - [VMUDominatorGraph.Dominators]
//   - [VMUDominatorGraph.SetDominators]
//   - [VMUDominatorGraph.FirstDominates]
//   - [VMUDominatorGraph.SetFirstDominates]
//   - [VMUDominatorGraph.NextDominates]
//   - [VMUDominatorGraph.SetNextDominates]
//   - [VMUDominatorGraph.Dominators_data]
//   - [VMUDominatorGraph.SetDominators_data]
//   - [VMUDominatorGraph.FirstDominates_data]
//   - [VMUDominatorGraph.SetFirstDominates_data]
//   - [VMUDominatorGraph.NextDominates_data]
//   - [VMUDominatorGraph.SetNextDominates_data]
type VMUDominatorGraph struct {
	objectivec.Object
}

// VMUDominatorGraphFromID constructs a [VMUDominatorGraph] from an objc.ID.
func VMUDominatorGraphFromID(id objc.ID) VMUDominatorGraph {
	return VMUDominatorGraph{objectivec.Object{ID: id}}
}

// Ensure VMUDominatorGraph implements IVMUDominatorGraph.
var _ IVMUDominatorGraph = VMUDominatorGraph{}

// An interface definition for the [VMUDominatorGraph] class.
//
// # Methods
//
//   - [IVMUDominatorGraph.Export]
//   - [IVMUDominatorGraph._computeDominatorsRootsReversePostOrderDebugTimer]
//   - [IVMUDominatorGraph._computeDominees]
//   - [IVMUDominatorGraph.CopyDict]
//   - [IVMUDominatorGraph.Dominator]
//   - [IVMUDominatorGraph.EnumerateDirectDomineesForNodeNameWithBlock]
//   - [IVMUDominatorGraph.EnumerateDominatorRootsWithBlock]
//   - [IVMUDominatorGraph.EnumerateDomineesForNodeNameWithBlock]
//   - [IVMUDominatorGraph.FastDFSGraph]
//   - [IVMUDominatorGraph.HasAnyDirectDomineesForNodeName]
//   - [IVMUDominatorGraph.IterDirectDomineesForNodeName]
//   - [IVMUDominatorGraph.IterDominatorRoots]
//   - [IVMUDominatorGraph.InitWithGraph]
//   - [IVMUDominatorGraph.InitWithDict]
//   - [IVMUDominatorGraph.InitWithGraphDebugTimer]
//   - [IVMUDominatorGraph.NodeNamespaceSize]
//   - [IVMUDominatorGraph.SetNodeNamespaceSize]
//   - [IVMUDominatorGraph.Dominators]
//   - [IVMUDominatorGraph.SetDominators]
//   - [IVMUDominatorGraph.FirstDominates]
//   - [IVMUDominatorGraph.SetFirstDominates]
//   - [IVMUDominatorGraph.NextDominates]
//   - [IVMUDominatorGraph.SetNextDominates]
//   - [IVMUDominatorGraph.Dominators_data]
//   - [IVMUDominatorGraph.SetDominators_data]
//   - [IVMUDominatorGraph.FirstDominates_data]
//   - [IVMUDominatorGraph.SetFirstDominates_data]
//   - [IVMUDominatorGraph.NextDominates_data]
//   - [IVMUDominatorGraph.SetNextDominates_data]
type IVMUDominatorGraph interface {
	objectivec.IObject

	// Topic: Methods

	Export(_export objectivec.IObject) objectivec.IObject
	_computeDominatorsRootsReversePostOrderDebugTimer(dominators objectivec.IObject, roots unsafe.Pointer, order *uint32, timer objectivec.IObject) objectivec.IObject
	_computeDominees(dominees objectivec.IObject)
	CopyDict() objectivec.IObject
	Dominator(dominator uint32) uint32
	EnumerateDirectDomineesForNodeNameWithBlock(name uint32, block unsafe.Pointer)
	EnumerateDominatorRootsWithBlock(block unsafe.Pointer)
	EnumerateDomineesForNodeNameWithBlock(name uint32, block unsafe.Pointer)
	FastDFSGraph(dfs unsafe.Pointer, graph objectivec.IObject) objectivec.IObject
	HasAnyDirectDomineesForNodeName(name uint32) bool
	IterDirectDomineesForNodeName(name uint32) objectivec.IObject
	IterDominatorRoots() objectivec.IObject
	InitWithGraph(graph objectivec.IObject) VMUDominatorGraph
	InitWithDict(dict objectivec.IObject) VMUDominatorGraph
	InitWithGraphDebugTimer(graph objectivec.IObject, timer objectivec.IObject) VMUDominatorGraph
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
func (v VMUDominatorGraph) Init() VMUDominatorGraph {
	rv := objc.SendIfResponds[VMUDominatorGraph](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUDominatorGraph) Autorelease() VMUDominatorGraph {
	rv := objc.SendIfResponds[VMUDominatorGraph](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUDominatorGraph creates a new VMUDominatorGraph instance.
func NewVMUDominatorGraph() VMUDominatorGraph {
	class := getVMUDominatorGraphClass()
	rv := objc.SendIfResponds[VMUDominatorGraph](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUDominatorGraphWithDict(dict objectivec.IObject) VMUDominatorGraph {
	instance := getVMUDominatorGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDict:"), dict)
	return VMUDominatorGraphFromID(rv)
}

func NewVMUDominatorGraphWithGraph(graph objectivec.IObject) VMUDominatorGraph {
	instance := getVMUDominatorGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return VMUDominatorGraphFromID(rv)
}

func NewVMUDominatorGraphWithGraphDebugTimer(graph objectivec.IObject, timer objectivec.IObject) VMUDominatorGraph {
	instance := getVMUDominatorGraphClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:debugTimer:"), graph, timer)
	return VMUDominatorGraphFromID(rv)
}

func (v VMUDominatorGraph) Export(_export objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("export:"), _export)
	return objectivec.Object{ID: rv}
}
func (v VMUDominatorGraph) _computeDominatorsRootsReversePostOrderDebugTimer(dominators objectivec.IObject, roots unsafe.Pointer, order *uint32, timer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_computeDominators:roots:reversePostOrder:debugTimer:"), dominators, roots, unsafe.Pointer(order), timer)
	return objectivec.Object{ID: rv}
}

// ComputeDominatorsRootsReversePostOrderDebugTimer is an exported wrapper for the private method _computeDominatorsRootsReversePostOrderDebugTimer.
func (v VMUDominatorGraph) ComputeDominatorsRootsReversePostOrderDebugTimer(dominators objectivec.IObject, roots unsafe.Pointer, order *uint32, timer objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_computeDominators:roots:reversePostOrder:debugTimer:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_computeDominators:roots:reversePostOrder:debugTimer:"}
		return nil, err
	}
	return v._computeDominatorsRootsReversePostOrderDebugTimer(dominators, roots, order, timer), nil
}

// CanComputeDominatorsRootsReversePostOrderDebugTimer reports whether the receiver responds to the private selector _computeDominators:roots:reversePostOrder:debugTimer:.
func (v VMUDominatorGraph) CanComputeDominatorsRootsReversePostOrderDebugTimer() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_computeDominators:roots:reversePostOrder:debugTimer:"))
}
func (v VMUDominatorGraph) _computeDominees(dominees objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_computeDominees:"), dominees)
}

// ComputeDominees is an exported wrapper for the private method _computeDominees.
func (v VMUDominatorGraph) ComputeDominees(dominees objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_computeDominees:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_computeDominees:"}
		return err
	}
	v._computeDominees(dominees)
	return nil
}

// CanComputeDominees reports whether the receiver responds to the private selector _computeDominees:.
func (v VMUDominatorGraph) CanComputeDominees() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_computeDominees:"))
}
func (v VMUDominatorGraph) CopyDict() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("copyDict"))
	return objectivec.Object{ID: rv}
}
func (v VMUDominatorGraph) Dominator(dominator uint32) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("dominator:"), dominator)
	return rv
}
func (v VMUDominatorGraph) EnumerateDirectDomineesForNodeNameWithBlock(name uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateDirectDomineesForNodeName:withBlock:"), name, block)
}
func (v VMUDominatorGraph) EnumerateDominatorRootsWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateDominatorRootsWithBlock:"), block)
}
func (v VMUDominatorGraph) EnumerateDomineesForNodeNameWithBlock(name uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateDomineesForNodeName:withBlock:"), name, block)
}
func (v VMUDominatorGraph) FastDFSGraph(dfs unsafe.Pointer, graph objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("fastDFS:graph:"), dfs, graph)
	return objectivec.Object{ID: rv}
}
func (v VMUDominatorGraph) HasAnyDirectDomineesForNodeName(name uint32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasAnyDirectDomineesForNodeName:"), name)
	return rv
}
func (v VMUDominatorGraph) IterDirectDomineesForNodeName(name uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("iterDirectDomineesForNodeName:"), name)
	return objectivec.Object{ID: rv}
}
func (v VMUDominatorGraph) IterDominatorRoots() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("iterDominatorRoots"))
	return objectivec.Object{ID: rv}
}
func (v VMUDominatorGraph) InitWithGraph(graph objectivec.IObject) VMUDominatorGraph {
	rv := objc.SendIfResponds[VMUDominatorGraph](v.ID, objc.Sel("initWithGraph:"), graph)
	return rv
}
func (v VMUDominatorGraph) InitWithDict(dict objectivec.IObject) VMUDominatorGraph {
	rv := objc.SendIfResponds[VMUDominatorGraph](v.ID, objc.Sel("initWithDict:"), dict)
	return rv
}
func (v VMUDominatorGraph) InitWithGraphDebugTimer(graph objectivec.IObject, timer objectivec.IObject) VMUDominatorGraph {
	rv := objc.SendIfResponds[VMUDominatorGraph](v.ID, objc.Sel("initWithGraph:debugTimer:"), graph, timer)
	return rv
}

func (_VMUDominatorGraphClass VMUDominatorGraphClass) CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDesiredAddressDebugTimer(graph objectivec.IObject, type_ bool, size bool, address objectivec.IObject, timer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUDominatorGraphClass.class), objc.Sel("callTreeWithGraph:groupByType:showRegionVirtualSize:desiredAddress:debugTimer:"), graph, type_, size, address, timer)
	return objectivec.Object{ID: rv}
}
func (_VMUDominatorGraphClass VMUDominatorGraphClass) CallTreeWithGraphGroupByTypeShowRegionVirtualSizeDesiredClassesPatternDebugTimer(graph objectivec.IObject, type_ bool, size bool, pattern objectivec.IObject, timer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUDominatorGraphClass.class), objc.Sel("callTreeWithGraph:groupByType:showRegionVirtualSize:desiredClassesPattern:debugTimer:"), graph, type_, size, pattern, timer)
	return objectivec.Object{ID: rv}
}
func (_VMUDominatorGraphClass VMUDominatorGraphClass) Consolidate(consolidate objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUDominatorGraphClass.class), objc.Sel("consolidate:"), consolidate)
	return objectivec.Object{ID: rv}
}

func (v VMUDominatorGraph) NodeNamespaceSize() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("nodeNamespaceSize"))
	return rv
}
func (v VMUDominatorGraph) SetNodeNamespaceSize(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setNodeNamespaceSize:"), value)
}
func (v VMUDominatorGraph) Dominators() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("dominators"))
	return rv
}
func (v VMUDominatorGraph) SetDominators(value *uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDominators:"), value)
}
func (v VMUDominatorGraph) FirstDominates() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("firstDominates"))
	return rv
}
func (v VMUDominatorGraph) SetFirstDominates(value *uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setFirstDominates:"), value)
}
func (v VMUDominatorGraph) NextDominates() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("nextDominates"))
	return rv
}
func (v VMUDominatorGraph) SetNextDominates(value *uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setNextDominates:"), value)
}
func (v VMUDominatorGraph) Dominators_data() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dominators_data"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (v VMUDominatorGraph) SetDominators_data(value foundation.NSData) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDominators_data:"), value)
}
func (v VMUDominatorGraph) FirstDominates_data() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("firstDominates_data"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (v VMUDominatorGraph) SetFirstDominates_data(value foundation.NSData) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setFirstDominates_data:"), value)
}
func (v VMUDominatorGraph) NextDominates_data() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nextDominates_data"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (v VMUDominatorGraph) SetNextDominates_data(value foundation.NSData) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setNextDominates_data:"), value)
}
