// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/internal/objcresult"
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
//   - [DvtVMUGraphEnumerator.BuildReversePostOrderWithRoots]
//   - [DvtVMUGraphEnumerator.DestinationsOfGroup]
//   - [DvtVMUGraphEnumerator.DestinationsOfNodes]
//   - [DvtVMUGraphEnumerator.EnumerateDestinationsOfGroupGroupedByWithBlock]
//   - [DvtVMUGraphEnumerator.EnumerateDestinationsOfNodeGroupedByWithBlock]
//   - [DvtVMUGraphEnumerator.EnumerateDestinationsOfNodesGroupedByWithBlock]
//   - [DvtVMUGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [DvtVMUGraphEnumerator.Graph]
//   - [DvtVMUGraphEnumerator.StatusDisplayDescription]
//   - [DvtVMUGraphEnumerator.InitWithGraph]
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
//   - [IDvtVMUGraphEnumerator.BuildReversePostOrderWithRoots]
//   - [IDvtVMUGraphEnumerator.DestinationsOfGroup]
//   - [IDvtVMUGraphEnumerator.DestinationsOfNodes]
//   - [IDvtVMUGraphEnumerator.EnumerateDestinationsOfGroupGroupedByWithBlock]
//   - [IDvtVMUGraphEnumerator.EnumerateDestinationsOfNodeGroupedByWithBlock]
//   - [IDvtVMUGraphEnumerator.EnumerateDestinationsOfNodesGroupedByWithBlock]
//   - [IDvtVMUGraphEnumerator.EnumerateEdgesOfNodeWithBlock]
//   - [IDvtVMUGraphEnumerator.Graph]
//   - [IDvtVMUGraphEnumerator.StatusDisplayDescription]
//   - [IDvtVMUGraphEnumerator.InitWithGraph]
type IDvtVMUGraphEnumerator interface {
	objectivec.IObject

	// Topic: Methods

	BuildReversePostOrderWithRoots(roots unsafe.Pointer) unsafe.Pointer
	DestinationsOfGroup(group objectivec.IObject) unsafe.Pointer
	DestinationsOfNodes(nodes unsafe.Pointer) unsafe.Pointer
	EnumerateDestinationsOfGroupGroupedByWithBlock(group objectivec.IObject, by objectivec.IObject, block VoidHandler)
	EnumerateDestinationsOfNodeGroupedByWithBlock(node uint32, by objectivec.IObject, block VoidHandler)
	EnumerateDestinationsOfNodesGroupedByWithBlock(nodes unsafe.Pointer, by objectivec.IObject, block VoidHandler)
	EnumerateEdgesOfNodeWithBlock(node uint32, block VoidHandler)
	Graph() IDvtVMUProcessObjectGraph
	StatusDisplayDescription() objectivec.IObject
	InitWithGraph(graph objectivec.IObject) DvtVMUGraphEnumerator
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

func NewDvtVMUGraphEnumeratorWithGraph(graph objectivec.IObject) DvtVMUGraphEnumerator {
	instance := getDvtVMUGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return DvtVMUGraphEnumeratorFromID(rv)
}

func (d DvtVMUGraphEnumerator) BuildReversePostOrderWithRoots(roots unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("buildReversePostOrderWithRoots:"), roots)
	return rv
}
func (d DvtVMUGraphEnumerator) DestinationsOfGroup(group objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("destinationsOfGroup:"), group)
	return rv
}
func (d DvtVMUGraphEnumerator) DestinationsOfNodes(nodes unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("destinationsOfNodes:"), nodes)
	return rv
}
func (d DvtVMUGraphEnumerator) EnumerateDestinationsOfGroupGroupedByWithBlock(group objectivec.IObject, by objectivec.IObject, block VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateDestinationsOfGroup:groupedBy:withBlock:"), group, by, _block2)
}
func (d DvtVMUGraphEnumerator) EnumerateDestinationsOfNodeGroupedByWithBlock(node uint32, by objectivec.IObject, block VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateDestinationsOfNode:groupedBy:withBlock:"), node, by, _block2)
}
func (d DvtVMUGraphEnumerator) EnumerateDestinationsOfNodesGroupedByWithBlock(nodes unsafe.Pointer, by objectivec.IObject, block VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateDestinationsOfNodes:groupedBy:withBlock:"), nodes, by, _block2)
}
func (d DvtVMUGraphEnumerator) EnumerateEdgesOfNodeWithBlock(node uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateEdgesOfNode:withBlock:"), node, _block1)
}
func (d DvtVMUGraphEnumerator) StatusDisplayDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("statusDisplayDescription"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUGraphEnumerator) InitWithGraph(graph objectivec.IObject) DvtVMUGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUGraphEnumerator](d.ID, objc.Sel("initWithGraph:"), graph)
	return rv
}

func (d DvtVMUGraphEnumerator) Graph() IDvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("graph"))
	return DvtVMUProcessObjectGraphFromID(objc.ID(rv))
}

// EnumerateDestinationsOfGroupGroupedByWithBlockSync is a synchronous wrapper around [DvtVMUGraphEnumerator.EnumerateDestinationsOfGroupGroupedByWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUGraphEnumerator) EnumerateDestinationsOfGroupGroupedByWithBlockSync(ctx context.Context, group objectivec.IObject, by objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateDestinationsOfGroupGroupedByWithBlock(group, by, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateDestinationsOfNodeGroupedByWithBlockSync is a synchronous wrapper around [DvtVMUGraphEnumerator.EnumerateDestinationsOfNodeGroupedByWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUGraphEnumerator) EnumerateDestinationsOfNodeGroupedByWithBlockSync(ctx context.Context, node uint32, by objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateDestinationsOfNodeGroupedByWithBlock(node, by, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateDestinationsOfNodesGroupedByWithBlockSync is a synchronous wrapper around [DvtVMUGraphEnumerator.EnumerateDestinationsOfNodesGroupedByWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUGraphEnumerator) EnumerateDestinationsOfNodesGroupedByWithBlockSync(ctx context.Context, nodes unsafe.Pointer, by objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateDestinationsOfNodesGroupedByWithBlock(nodes, by, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateEdgesOfNodeWithBlockSync is a synchronous wrapper around [DvtVMUGraphEnumerator.EnumerateEdgesOfNodeWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUGraphEnumerator) EnumerateEdgesOfNodeWithBlockSync(ctx context.Context, node uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateEdgesOfNodeWithBlock(node, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
