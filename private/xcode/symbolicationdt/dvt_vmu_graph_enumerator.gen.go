// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUGraphEnumerator] class.
var (
	_DvtVMUGraphEnumeratorClass     DvtVMUGraphEnumeratorClass
	_DvtVMUGraphEnumeratorClassOnce sync.Once
)

func getDvtVMUGraphEnumeratorClass() DvtVMUGraphEnumeratorClass {
	_DvtVMUGraphEnumeratorClassOnce.Do(func() {
		_DvtVMUGraphEnumeratorClass = DvtVMUGraphEnumeratorClass{class: objc.GetClass("DVT_VMUGraphEnumerator")}
	})
	return _DvtVMUGraphEnumeratorClass
}

// GetDvtVMUGraphEnumeratorClass returns the class object for DVT_VMUGraphEnumerator.
func GetDvtVMUGraphEnumeratorClass() DvtVMUGraphEnumeratorClass {
	return getDvtVMUGraphEnumeratorClass()
}

type DvtVMUGraphEnumeratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUGraphEnumeratorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUGraphEnumeratorClass) Alloc() DvtVMUGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUGraphEnumerator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUGraphEnumerator.EnumerateDestinationsOfNodeGroupedByWithBlock]
//   - [DvtVMUGraphEnumerator.EnumerateDestinationsOfNodesGroupedByWithBlock]
//   - [DvtVMUGraphEnumerator.EnumerateDestinationsOfGroupGroupedByWithBlock]
//   - [DvtVMUGraphEnumerator.DestinationsOfNodes]
//   - [DvtVMUGraphEnumerator.DestinationsOfGroup]
//   - [DvtVMUGraphEnumerator.StatusDisplayDescription]
//   - [DvtVMUGraphEnumerator.BuildReversePostOrderWithRoots]
//   - [DvtVMUGraphEnumerator.InitWithGraph]
//   - [DvtVMUGraphEnumerator.Graph]
type DvtVMUGraphEnumerator struct {
	objectivec.Object
}

// DvtVMUGraphEnumeratorFromID constructs a [DvtVMUGraphEnumerator] from an objc.ID.
func DvtVMUGraphEnumeratorFromID(id objc.ID) DvtVMUGraphEnumerator {
	return DvtVMUGraphEnumerator{objectivec.Object{ID: id}}
}

// DVT_VMUGraphEnumeratorFromID is an alias for [DvtVMUGraphEnumeratorFromID] for cross-framework compatibility.
func DVT_VMUGraphEnumeratorFromID(id objc.ID) DvtVMUGraphEnumerator {
	return DvtVMUGraphEnumeratorFromID(id)
}

// Ensure DvtVMUGraphEnumerator implements IDvtVMUGraphEnumerator.
var _ IDvtVMUGraphEnumerator = DvtVMUGraphEnumerator{}

// An interface definition for the [DvtVMUGraphEnumerator] class.
//
// # Methods
//
//   - [IDvtVMUGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [IDvtVMUGraphEnumerator.EnumerateDestinationsOfNodeGroupedByWithBlock]
//   - [IDvtVMUGraphEnumerator.EnumerateDestinationsOfNodesGroupedByWithBlock]
//   - [IDvtVMUGraphEnumerator.EnumerateDestinationsOfGroupGroupedByWithBlock]
//   - [IDvtVMUGraphEnumerator.DestinationsOfNodes]
//   - [IDvtVMUGraphEnumerator.DestinationsOfGroup]
//   - [IDvtVMUGraphEnumerator.StatusDisplayDescription]
//   - [IDvtVMUGraphEnumerator.BuildReversePostOrderWithRoots]
//   - [IDvtVMUGraphEnumerator.InitWithGraph]
//   - [IDvtVMUGraphEnumerator.Graph]
type IDvtVMUGraphEnumerator interface {
	objectivec.IObject

	// Topic: Methods

	EnumerateEdgesOfNodeWithBlock(node uint32, block unsafe.Pointer)
	EnumerateDestinationsOfNodeGroupedByWithBlock(node uint32, by objectivec.IObject, block unsafe.Pointer)
	EnumerateDestinationsOfNodesGroupedByWithBlock(nodes unsafe.Pointer, by objectivec.IObject, block unsafe.Pointer)
	EnumerateDestinationsOfGroupGroupedByWithBlock(group objectivec.IObject, by objectivec.IObject, block unsafe.Pointer)
	DestinationsOfNodes(nodes unsafe.Pointer) unsafe.Pointer
	DestinationsOfGroup(group objectivec.IObject) unsafe.Pointer
	StatusDisplayDescription() objectivec.IObject
	BuildReversePostOrderWithRoots(roots unsafe.Pointer) unsafe.Pointer
	InitWithGraph(graph objectivec.IObject) DvtVMUGraphEnumerator
	Graph() IDvtVMUProcessObjectGraph
}

// Init initializes the instance.
func (d DvtVMUGraphEnumerator) Init() DvtVMUGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUGraphEnumerator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUGraphEnumerator) Autorelease() DvtVMUGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUGraphEnumerator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUGraphEnumerator creates a new DvtVMUGraphEnumerator instance.
func NewDvtVMUGraphEnumerator() DvtVMUGraphEnumerator {
	class := getDvtVMUGraphEnumeratorClass()
	rv := objc.SendIfResponds[DvtVMUGraphEnumerator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUGraphEnumeratorWithGraph(graph objectivec.IObject) DvtVMUGraphEnumerator {
	instance := getDvtVMUGraphEnumeratorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return DvtVMUGraphEnumeratorFromID(rv)
}

func (d DvtVMUGraphEnumerator) EnumerateEdgesOfNodeWithBlock(node uint32, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateEdgesOfNode:withBlock:"), node, block)
}
func (d DvtVMUGraphEnumerator) EnumerateDestinationsOfNodeGroupedByWithBlock(node uint32, by objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateDestinationsOfNode:groupedBy:withBlock:"), node, by, block)
}
func (d DvtVMUGraphEnumerator) EnumerateDestinationsOfNodesGroupedByWithBlock(nodes unsafe.Pointer, by objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateDestinationsOfNodes:groupedBy:withBlock:"), nodes, by, block)
}
func (d DvtVMUGraphEnumerator) EnumerateDestinationsOfGroupGroupedByWithBlock(group objectivec.IObject, by objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateDestinationsOfGroup:groupedBy:withBlock:"), group, by, block)
}
func (d DvtVMUGraphEnumerator) DestinationsOfNodes(nodes unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("destinationsOfNodes:"), nodes)
	return rv
}
func (d DvtVMUGraphEnumerator) DestinationsOfGroup(group objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("destinationsOfGroup:"), group)
	return rv
}
func (d DvtVMUGraphEnumerator) StatusDisplayDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("statusDisplayDescription"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUGraphEnumerator) BuildReversePostOrderWithRoots(roots unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("buildReversePostOrderWithRoots:"), roots)
	return rv
}
func (d DvtVMUGraphEnumerator) InitWithGraph(graph objectivec.IObject) DvtVMUGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUGraphEnumerator](d.ID, objc.Sel("initWithGraph:"), graph)
	return rv
}

func (d DvtVMUGraphEnumerator) Graph() IDvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("graph"))
	return DvtVMUProcessObjectGraphFromID(objc.ID(rv))
}
