// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUGroupBy] class.
var (
	_DvtVMUGroupByClass     DvtVMUGroupByClass
	_DvtVMUGroupByClassOnce sync.Once
)

func getDvtVMUGroupByClass() DvtVMUGroupByClass {
	_DvtVMUGroupByClassOnce.Do(func() {
		_DvtVMUGroupByClass = DvtVMUGroupByClass{class: objc.GetClass("DVT_VMUGroupBy")}
	})
	return _DvtVMUGroupByClass
}

// GetDvtVMUGroupByClass returns the class object for DVT_VMUGroupBy.
func GetDvtVMUGroupByClass() DvtVMUGroupByClass {
	return getDvtVMUGroupByClass()
}

type DvtVMUGroupByClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUGroupByClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUGroupByClass) Alloc() DvtVMUGroupBy {
	rv := objc.SendIfResponds[DvtVMUGroupBy](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUGroupBy.TypeNameForNode]
//   - [DvtVMUGroupBy.EnumerateGroupsWithBlock]
//   - [DvtVMUGroupBy.InitWithGraph]
//   - [DvtVMUGroupBy.Graph]
type DvtVMUGroupBy struct {
	objectivec.Object
}

// DvtVMUGroupByFromID constructs a [DvtVMUGroupBy] from an objc.ID.
func DvtVMUGroupByFromID(id objc.ID) DvtVMUGroupBy {
	return DvtVMUGroupBy{objectivec.Object{ID: id}}
}

// DVT_VMUGroupByFromID is an alias for [DvtVMUGroupByFromID] for cross-framework compatibility.
func DVT_VMUGroupByFromID(id objc.ID) DvtVMUGroupBy { return DvtVMUGroupByFromID(id) }

// Ensure DvtVMUGroupBy implements IDvtVMUGroupBy.
var _ IDvtVMUGroupBy = DvtVMUGroupBy{}

// An interface definition for the [DvtVMUGroupBy] class.
//
// # Methods
//
//   - [IDvtVMUGroupBy.TypeNameForNode]
//   - [IDvtVMUGroupBy.EnumerateGroupsWithBlock]
//   - [IDvtVMUGroupBy.InitWithGraph]
//   - [IDvtVMUGroupBy.Graph]
type IDvtVMUGroupBy interface {
	objectivec.IObject

	// Topic: Methods

	TypeNameForNode(node uint32) objectivec.IObject
	EnumerateGroupsWithBlock(groups unsafe.Pointer, block unsafe.Pointer)
	InitWithGraph(graph objectivec.IObject) DvtVMUGroupBy
	Graph() IDvtVMUProcessObjectGraph
}

// Init initializes the instance.
func (d DvtVMUGroupBy) Init() DvtVMUGroupBy {
	rv := objc.SendIfResponds[DvtVMUGroupBy](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUGroupBy) Autorelease() DvtVMUGroupBy {
	rv := objc.SendIfResponds[DvtVMUGroupBy](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUGroupBy creates a new DvtVMUGroupBy instance.
func NewDvtVMUGroupBy() DvtVMUGroupBy {
	class := getDvtVMUGroupByClass()
	rv := objc.SendIfResponds[DvtVMUGroupBy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUGroupByWithGraph(graph objectivec.IObject) DvtVMUGroupBy {
	instance := getDvtVMUGroupByClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return DvtVMUGroupByFromID(rv)
}

func (d DvtVMUGroupBy) TypeNameForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("typeNameForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUGroupBy) EnumerateGroupsWithBlock(groups unsafe.Pointer, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateGroups:withBlock:"), groups, block)
}
func (d DvtVMUGroupBy) InitWithGraph(graph objectivec.IObject) DvtVMUGroupBy {
	rv := objc.SendIfResponds[DvtVMUGroupBy](d.ID, objc.Sel("initWithGraph:"), graph)
	return rv
}

func (d DvtVMUGroupBy) Graph() IDvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("graph"))
	return DvtVMUProcessObjectGraphFromID(objc.ID(rv))
}
