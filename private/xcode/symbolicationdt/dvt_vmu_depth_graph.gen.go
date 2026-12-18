// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUDepthGraph] class.
var (
	_DvtVMUDepthGraphClass     DvtVMUDepthGraphClass
	_DvtVMUDepthGraphClassOnce sync.Once
)

func getDvtVMUDepthGraphClass() DvtVMUDepthGraphClass {
	_DvtVMUDepthGraphClassOnce.Do(func() {
		_DvtVMUDepthGraphClass = DvtVMUDepthGraphClass{class: objc.GetClass("DVT_VMUDepthGraph")}
	})
	return _DvtVMUDepthGraphClass
}

// GetDvtVMUDepthGraphClass returns the class object for DVT_VMUDepthGraph.
func GetDvtVMUDepthGraphClass() DvtVMUDepthGraphClass {
	return getDvtVMUDepthGraphClass()
}

type DvtVMUDepthGraphClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUDepthGraphClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUDepthGraphClass) Alloc() DvtVMUDepthGraph {
	rv := objc.SendIfResponds[DvtVMUDepthGraph](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUDepthGraph._buildDepthMap]
//   - [DvtVMUDepthGraph._buildNextDepthIntoDepth]
//   - [DvtVMUDepthGraph._processNodesWithDepth]
//   - [DvtVMUDepthGraph.DepthOfNode]
//   - [DvtVMUDepthGraph.MarkNodesAtDepth]
//   - [DvtVMUDepthGraph.InitWithGraph]
type DvtVMUDepthGraph struct {
	objectivec.Object
}

// DvtVMUDepthGraphFromID constructs a [DvtVMUDepthGraph] from an objc.ID.
func DvtVMUDepthGraphFromID(id objc.ID) DvtVMUDepthGraph {
	return DvtVMUDepthGraph{objectivec.Object{ID: id}}
}

// DVT_VMUDepthGraphFromID is an alias for [DvtVMUDepthGraphFromID] for cross-framework compatibility.
func DVT_VMUDepthGraphFromID(id objc.ID) DvtVMUDepthGraph { return DvtVMUDepthGraphFromID(id) }

// Ensure DvtVMUDepthGraph implements IDvtVMUDepthGraph.
var _ IDvtVMUDepthGraph = DvtVMUDepthGraph{}

// An interface definition for the [DvtVMUDepthGraph] class.
//
// # Methods
//
//   - [IDvtVMUDepthGraph._buildDepthMap]
//   - [IDvtVMUDepthGraph._buildNextDepthIntoDepth]
//   - [IDvtVMUDepthGraph._processNodesWithDepth]
//   - [IDvtVMUDepthGraph.DepthOfNode]
//   - [IDvtVMUDepthGraph.MarkNodesAtDepth]
//   - [IDvtVMUDepthGraph.InitWithGraph]
type IDvtVMUDepthGraph interface {
	objectivec.IObject

	// Topic: Methods

	_buildDepthMap()
	_buildNextDepthIntoDepth(depth objectivec.IObject, into objectivec.IObject, depth2 uint32)
	_processNodesWithDepth(nodes unsafe.Pointer, depth uint32)
	DepthOfNode(node uint32) uint32
	MarkNodesAtDepth(nodes unsafe.Pointer, depth uint32) int64
	InitWithGraph(graph objectivec.IObject) DvtVMUDepthGraph
}

// Init initializes the instance.
func (d DvtVMUDepthGraph) Init() DvtVMUDepthGraph {
	rv := objc.SendIfResponds[DvtVMUDepthGraph](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUDepthGraph) Autorelease() DvtVMUDepthGraph {
	rv := objc.SendIfResponds[DvtVMUDepthGraph](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUDepthGraph creates a new DvtVMUDepthGraph instance.
func NewDvtVMUDepthGraph() DvtVMUDepthGraph {
	class := getDvtVMUDepthGraphClass()
	rv := objc.SendIfResponds[DvtVMUDepthGraph](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUDepthGraphWithGraph(graph objectivec.IObject) DvtVMUDepthGraph {
	instance := getDvtVMUDepthGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUDepthGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return DvtVMUDepthGraphFromID(rv)
}

func (d DvtVMUDepthGraph) _buildDepthMap() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_buildDepthMap"))
}

// BuildDepthMap is an exported wrapper for the private method _buildDepthMap.
func (d DvtVMUDepthGraph) BuildDepthMap() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_buildDepthMap")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_buildDepthMap"}
		return err
	}
	d._buildDepthMap()
	return nil
}

// CanBuildDepthMap reports whether the receiver responds to the private selector _buildDepthMap.
func (d DvtVMUDepthGraph) CanBuildDepthMap() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_buildDepthMap"))
}
func (d DvtVMUDepthGraph) _buildNextDepthIntoDepth(depth objectivec.IObject, into objectivec.IObject, depth2 uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_buildNextDepth:into:depth:"), depth, into, depth2)
}

// BuildNextDepthIntoDepth is an exported wrapper for the private method _buildNextDepthIntoDepth.
func (d DvtVMUDepthGraph) BuildNextDepthIntoDepth(depth objectivec.IObject, into objectivec.IObject, depth2 uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_buildNextDepth:into:depth:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_buildNextDepth:into:depth:"}
		return err
	}
	d._buildNextDepthIntoDepth(depth, into, depth2)
	return nil
}

// CanBuildNextDepthIntoDepth reports whether the receiver responds to the private selector _buildNextDepth:into:depth:.
func (d DvtVMUDepthGraph) CanBuildNextDepthIntoDepth() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_buildNextDepth:into:depth:"))
}
func (d DvtVMUDepthGraph) _processNodesWithDepth(nodes unsafe.Pointer, depth uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_processNodes:withDepth:"), nodes, depth)
}

// ProcessNodesWithDepth is an exported wrapper for the private method _processNodesWithDepth.
func (d DvtVMUDepthGraph) ProcessNodesWithDepth(nodes unsafe.Pointer, depth uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_processNodes:withDepth:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processNodes:withDepth:"}
		return err
	}
	d._processNodesWithDepth(nodes, depth)
	return nil
}

// CanProcessNodesWithDepth reports whether the receiver responds to the private selector _processNodes:withDepth:.
func (d DvtVMUDepthGraph) CanProcessNodesWithDepth() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_processNodes:withDepth:"))
}
func (d DvtVMUDepthGraph) DepthOfNode(node uint32) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("depthOfNode:"), node)
	return rv
}
func (d DvtVMUDepthGraph) MarkNodesAtDepth(nodes unsafe.Pointer, depth uint32) int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("markNodes:atDepth:"), nodes, depth)
	return rv
}
func (d DvtVMUDepthGraph) InitWithGraph(graph objectivec.IObject) DvtVMUDepthGraph {
	rv := objc.SendIfResponds[DvtVMUDepthGraph](d.ID, objc.Sel("initWithGraph:"), graph)
	return rv
}
