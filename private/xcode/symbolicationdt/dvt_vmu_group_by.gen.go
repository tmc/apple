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
//   - [DvtVMUGroupBy.EnumerateGroupsWithBlock]
//   - [DvtVMUGroupBy.Graph]
//   - [DvtVMUGroupBy.TypeNameForNode]
//   - [DvtVMUGroupBy.InitWithGraph]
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
//   - [IDvtVMUGroupBy.EnumerateGroupsWithBlock]
//   - [IDvtVMUGroupBy.Graph]
//   - [IDvtVMUGroupBy.TypeNameForNode]
//   - [IDvtVMUGroupBy.InitWithGraph]
type IDvtVMUGroupBy interface {
	objectivec.IObject

	// Topic: Methods

	EnumerateGroupsWithBlock(groups unsafe.Pointer, block VoidHandler)
	Graph() IDvtVMUProcessObjectGraph
	TypeNameForNode(node uint32) objectivec.IObject
	InitWithGraph(graph objectivec.IObject) DvtVMUGroupBy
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

func NewDvtVMUGroupByWithGraph(graph objectivec.IObject) DvtVMUGroupBy {
	instance := getDvtVMUGroupByClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUGroupBy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return DvtVMUGroupByFromID(rv)
}

func (d DvtVMUGroupBy) EnumerateGroupsWithBlock(groups unsafe.Pointer, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateGroups:withBlock:"), groups, _block1)
}
func (d DvtVMUGroupBy) TypeNameForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("typeNameForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUGroupBy) InitWithGraph(graph objectivec.IObject) DvtVMUGroupBy {
	rv := objc.SendIfResponds[DvtVMUGroupBy](d.ID, objc.Sel("initWithGraph:"), graph)
	return rv
}

func (d DvtVMUGroupBy) Graph() IDvtVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("graph"))
	return DvtVMUProcessObjectGraphFromID(objc.ID(rv))
}

// EnumerateGroupsWithBlockSync is a synchronous wrapper around [DvtVMUGroupBy.EnumerateGroupsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUGroupBy) EnumerateGroupsWithBlockSync(ctx context.Context, groups unsafe.Pointer) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateGroupsWithBlock(groups, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
