// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUDepthGraph] class.
var (
	_VMUDepthGraphClass     VMUDepthGraphClass
	_VMUDepthGraphClassOnce sync.Once
)

func getVMUDepthGraphClass() VMUDepthGraphClass {
	_VMUDepthGraphClassOnce.Do(func() {
		_VMUDepthGraphClass = VMUDepthGraphClass{class: objc.GetClass("VMUDepthGraph")}
	})
	return _VMUDepthGraphClass
}

// GetVMUDepthGraphClass returns the class object for VMUDepthGraph.
func GetVMUDepthGraphClass() VMUDepthGraphClass {
	return getVMUDepthGraphClass()
}

type VMUDepthGraphClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUDepthGraphClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUDepthGraphClass) Alloc() VMUDepthGraph {
	rv := objc.SendIfResponds[VMUDepthGraph](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUDepthGraph._buildDepthMap]
//   - [VMUDepthGraph._buildNextDepthIntoDepth]
//   - [VMUDepthGraph._processNodesWithDepth]
//   - [VMUDepthGraph.DepthOfNode]
//   - [VMUDepthGraph.MarkNodesAtDepth]
//   - [VMUDepthGraph.InitWithGraph]
type VMUDepthGraph struct {
	objectivec.Object
}

// VMUDepthGraphFromID constructs a [VMUDepthGraph] from an objc.ID.
func VMUDepthGraphFromID(id objc.ID) VMUDepthGraph {
	return VMUDepthGraph{objectivec.Object{ID: id}}
}

// Ensure VMUDepthGraph implements IVMUDepthGraph.
var _ IVMUDepthGraph = VMUDepthGraph{}

// An interface definition for the [VMUDepthGraph] class.
//
// # Methods
//
//   - [IVMUDepthGraph._buildDepthMap]
//   - [IVMUDepthGraph._buildNextDepthIntoDepth]
//   - [IVMUDepthGraph._processNodesWithDepth]
//   - [IVMUDepthGraph.DepthOfNode]
//   - [IVMUDepthGraph.MarkNodesAtDepth]
//   - [IVMUDepthGraph.InitWithGraph]
type IVMUDepthGraph interface {
	objectivec.IObject

	// Topic: Methods

	_buildDepthMap()
	_buildNextDepthIntoDepth(depth objectivec.IObject, into objectivec.IObject, depth2 uint32)
	_processNodesWithDepth(nodes unsafe.Pointer, depth uint32)
	DepthOfNode(node uint32) uint32
	MarkNodesAtDepth(nodes unsafe.Pointer, depth uint32) int64
	InitWithGraph(graph objectivec.IObject) VMUDepthGraph
}

// Init initializes the instance.
func (v VMUDepthGraph) Init() VMUDepthGraph {
	rv := objc.SendIfResponds[VMUDepthGraph](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUDepthGraph) Autorelease() VMUDepthGraph {
	rv := objc.SendIfResponds[VMUDepthGraph](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUDepthGraph creates a new VMUDepthGraph instance.
func NewVMUDepthGraph() VMUDepthGraph {
	class := getVMUDepthGraphClass()
	rv := objc.SendIfResponds[VMUDepthGraph](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUDepthGraphWithGraph(graph objectivec.IObject) VMUDepthGraph {
	instance := getVMUDepthGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUDepthGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return VMUDepthGraphFromID(rv)
}

func (v VMUDepthGraph) _buildDepthMap() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_buildDepthMap"))
}

// BuildDepthMap is an exported wrapper for the private method _buildDepthMap.
func (v VMUDepthGraph) BuildDepthMap() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_buildDepthMap")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_buildDepthMap"}
		return err
	}
	v._buildDepthMap()
	return nil
}

// CanBuildDepthMap reports whether the receiver responds to the private selector _buildDepthMap.
func (v VMUDepthGraph) CanBuildDepthMap() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_buildDepthMap"))
}
func (v VMUDepthGraph) _buildNextDepthIntoDepth(depth objectivec.IObject, into objectivec.IObject, depth2 uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_buildNextDepth:into:depth:"), depth, into, depth2)
}

// BuildNextDepthIntoDepth is an exported wrapper for the private method _buildNextDepthIntoDepth.
func (v VMUDepthGraph) BuildNextDepthIntoDepth(depth objectivec.IObject, into objectivec.IObject, depth2 uint32) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_buildNextDepth:into:depth:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_buildNextDepth:into:depth:"}
		return err
	}
	v._buildNextDepthIntoDepth(depth, into, depth2)
	return nil
}

// CanBuildNextDepthIntoDepth reports whether the receiver responds to the private selector _buildNextDepth:into:depth:.
func (v VMUDepthGraph) CanBuildNextDepthIntoDepth() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_buildNextDepth:into:depth:"))
}
func (v VMUDepthGraph) _processNodesWithDepth(nodes unsafe.Pointer, depth uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_processNodes:withDepth:"), nodes, depth)
}

// ProcessNodesWithDepth is an exported wrapper for the private method _processNodesWithDepth.
func (v VMUDepthGraph) ProcessNodesWithDepth(nodes unsafe.Pointer, depth uint32) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_processNodes:withDepth:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processNodes:withDepth:"}
		return err
	}
	v._processNodesWithDepth(nodes, depth)
	return nil
}

// CanProcessNodesWithDepth reports whether the receiver responds to the private selector _processNodes:withDepth:.
func (v VMUDepthGraph) CanProcessNodesWithDepth() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_processNodes:withDepth:"))
}
func (v VMUDepthGraph) DepthOfNode(node uint32) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("depthOfNode:"), node)
	return rv
}
func (v VMUDepthGraph) MarkNodesAtDepth(nodes unsafe.Pointer, depth uint32) int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("markNodes:atDepth:"), nodes, depth)
	return rv
}
func (v VMUDepthGraph) InitWithGraph(graph objectivec.IObject) VMUDepthGraph {
	rv := objc.SendIfResponds[VMUDepthGraph](v.ID, objc.Sel("initWithGraph:"), graph)
	return rv
}
