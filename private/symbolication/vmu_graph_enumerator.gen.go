// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUGraphEnumerator] class.
var (
	_VMUGraphEnumeratorClass     VMUGraphEnumeratorClass
	_VMUGraphEnumeratorClassOnce sync.Once
)

func getVMUGraphEnumeratorClass() VMUGraphEnumeratorClass {
	_VMUGraphEnumeratorClassOnce.Do(func() {
		_VMUGraphEnumeratorClass = VMUGraphEnumeratorClass{class: objc.GetClass("VMUGraphEnumerator")}
	})
	return _VMUGraphEnumeratorClass
}

// GetVMUGraphEnumeratorClass returns the class object for VMUGraphEnumerator.
func GetVMUGraphEnumeratorClass() VMUGraphEnumeratorClass {
	return getVMUGraphEnumeratorClass()
}

type VMUGraphEnumeratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUGraphEnumeratorClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUGraphEnumeratorClass) Alloc() VMUGraphEnumerator {
	rv := objc.SendIfResponds[VMUGraphEnumerator](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [VMUGraphEnumerator.BuildReversePostOrderWithRoots]
//   - [VMUGraphEnumerator.DestinationsOfGroup]
//   - [VMUGraphEnumerator.DestinationsOfNodes]
//   - [VMUGraphEnumerator.EnumerateDestinationsOfGroupGroupedByWithBlock]
//   - [VMUGraphEnumerator.EnumerateDestinationsOfNodeGroupedByWithBlock]
//   - [VMUGraphEnumerator.EnumerateDestinationsOfNodesGroupedByWithBlock]
//   - [VMUGraphEnumerator.StatusDisplayDescription]
//   - [VMUGraphEnumerator.InitWithGraph]
//   - [VMUGraphEnumerator.Graph]
type VMUGraphEnumerator struct {
	objectivec.Object
}

// VMUGraphEnumeratorFromID constructs a [VMUGraphEnumerator] from an objc.ID.
func VMUGraphEnumeratorFromID(id objc.ID) VMUGraphEnumerator {
	return VMUGraphEnumerator{objectivec.Object{ID: id}}
}

// Ensure VMUGraphEnumerator implements IVMUGraphEnumerator.
var _ IVMUGraphEnumerator = VMUGraphEnumerator{}

// An interface definition for the [VMUGraphEnumerator] class.
//
// # Methods
//
//   - [IVMUGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [IVMUGraphEnumerator.BuildReversePostOrderWithRoots]
//   - [IVMUGraphEnumerator.DestinationsOfGroup]
//   - [IVMUGraphEnumerator.DestinationsOfNodes]
//   - [IVMUGraphEnumerator.EnumerateDestinationsOfGroupGroupedByWithBlock]
//   - [IVMUGraphEnumerator.EnumerateDestinationsOfNodeGroupedByWithBlock]
//   - [IVMUGraphEnumerator.EnumerateDestinationsOfNodesGroupedByWithBlock]
//   - [IVMUGraphEnumerator.StatusDisplayDescription]
//   - [IVMUGraphEnumerator.InitWithGraph]
//   - [IVMUGraphEnumerator.Graph]
type IVMUGraphEnumerator interface {
	objectivec.IObject

	// Topic: Methods

	EnumerateEdgesOfNodeWithBlock(node uint32, block unsafe.Pointer)
	BuildReversePostOrderWithRoots(roots unsafe.Pointer) unsafe.Pointer
	DestinationsOfGroup(group objectivec.IObject) unsafe.Pointer
	DestinationsOfNodes(nodes unsafe.Pointer) unsafe.Pointer
	EnumerateDestinationsOfGroupGroupedByWithBlock(group objectivec.IObject, by objectivec.IObject, block unsafe.Pointer)
	EnumerateDestinationsOfNodeGroupedByWithBlock(node uint32, by objectivec.IObject, block unsafe.Pointer)
	EnumerateDestinationsOfNodesGroupedByWithBlock(nodes unsafe.Pointer, by objectivec.IObject, block unsafe.Pointer)
	StatusDisplayDescription() objectivec.IObject
	InitWithGraph(graph objectivec.IObject) VMUGraphEnumerator
	Graph() IVMUProcessObjectGraph
}

// Init initializes the instance.
func (v VMUGraphEnumerator) Init() VMUGraphEnumerator {
	rv := objc.SendIfResponds[VMUGraphEnumerator](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUGraphEnumerator) Autorelease() VMUGraphEnumerator {
	rv := objc.SendIfResponds[VMUGraphEnumerator](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUGraphEnumerator creates a new VMUGraphEnumerator instance.
func NewVMUGraphEnumerator() VMUGraphEnumerator {
	class := getVMUGraphEnumeratorClass()
	rv := objc.SendIfResponds[VMUGraphEnumerator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUGraphEnumeratorWithGraph(graph objectivec.IObject) VMUGraphEnumerator {
	instance := getVMUGraphEnumeratorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return VMUGraphEnumeratorFromID(rv)
}

func (v VMUGraphEnumerator) EnumerateEdgesOfNodeWithBlock(node uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateEdgesOfNode:withBlock:"), node, block)
}
func (v VMUGraphEnumerator) BuildReversePostOrderWithRoots(roots unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("buildReversePostOrderWithRoots:"), roots)
	return rv
}
func (v VMUGraphEnumerator) DestinationsOfGroup(group objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("destinationsOfGroup:"), group)
	return rv
}
func (v VMUGraphEnumerator) DestinationsOfNodes(nodes unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("destinationsOfNodes:"), nodes)
	return rv
}
func (v VMUGraphEnumerator) EnumerateDestinationsOfGroupGroupedByWithBlock(group objectivec.IObject, by objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateDestinationsOfGroup:groupedBy:withBlock:"), group, by, block)
}
func (v VMUGraphEnumerator) EnumerateDestinationsOfNodeGroupedByWithBlock(node uint32, by objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateDestinationsOfNode:groupedBy:withBlock:"), node, by, block)
}
func (v VMUGraphEnumerator) EnumerateDestinationsOfNodesGroupedByWithBlock(nodes unsafe.Pointer, by objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateDestinationsOfNodes:groupedBy:withBlock:"), nodes, by, block)
}
func (v VMUGraphEnumerator) StatusDisplayDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("statusDisplayDescription"))
	return objectivec.Object{ID: rv}
}
func (v VMUGraphEnumerator) InitWithGraph(graph objectivec.IObject) VMUGraphEnumerator {
	rv := objc.SendIfResponds[VMUGraphEnumerator](v.ID, objc.Sel("initWithGraph:"), graph)
	return rv
}

func (v VMUGraphEnumerator) Graph() IVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("graph"))
	return VMUProcessObjectGraphFromID(objc.ID(rv))
}
