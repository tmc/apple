// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUGroupBy] class.
var (
	_VMUGroupByClass     VMUGroupByClass
	_VMUGroupByClassOnce sync.Once
)

func getVMUGroupByClass() VMUGroupByClass {
	_VMUGroupByClassOnce.Do(func() {
		_VMUGroupByClass = VMUGroupByClass{class: objc.GetClass("VMUGroupBy")}
	})
	return _VMUGroupByClass
}

// GetVMUGroupByClass returns the class object for VMUGroupBy.
func GetVMUGroupByClass() VMUGroupByClass {
	return getVMUGroupByClass()
}

type VMUGroupByClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUGroupByClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUGroupByClass) Alloc() VMUGroupBy {
	rv := objc.SendIfResponds[VMUGroupBy](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUGroupBy.EnumerateGroupsWithBlock]
//   - [VMUGroupBy.Graph]
//   - [VMUGroupBy.TypeNameForNode]
//   - [VMUGroupBy.InitWithGraph]
type VMUGroupBy struct {
	objectivec.Object
}

// VMUGroupByFromID constructs a [VMUGroupBy] from an objc.ID.
func VMUGroupByFromID(id objc.ID) VMUGroupBy {
	return VMUGroupBy{objectivec.Object{ID: id}}
}

// Ensure VMUGroupBy implements IVMUGroupBy.
var _ IVMUGroupBy = VMUGroupBy{}

// An interface definition for the [VMUGroupBy] class.
//
// # Methods
//
//   - [IVMUGroupBy.EnumerateGroupsWithBlock]
//   - [IVMUGroupBy.Graph]
//   - [IVMUGroupBy.TypeNameForNode]
//   - [IVMUGroupBy.InitWithGraph]
type IVMUGroupBy interface {
	objectivec.IObject

	// Topic: Methods

	EnumerateGroupsWithBlock(groups unsafe.Pointer, block VoidHandler)
	Graph() IVMUProcessObjectGraph
	TypeNameForNode(node uint32) objectivec.IObject
	InitWithGraph(graph objectivec.IObject) VMUGroupBy
}

// Init initializes the instance.
func (v VMUGroupBy) Init() VMUGroupBy {
	rv := objc.SendIfResponds[VMUGroupBy](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUGroupBy) Autorelease() VMUGroupBy {
	rv := objc.SendIfResponds[VMUGroupBy](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUGroupBy creates a new VMUGroupBy instance.
func NewVMUGroupBy() VMUGroupBy {
	class := getVMUGroupByClass()
	rv := objc.SendIfResponds[VMUGroupBy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUGroupByWithGraph(graph objectivec.IObject) VMUGroupBy {
	instance := getVMUGroupByClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUGroupBy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return VMUGroupByFromID(rv)
}

func (v VMUGroupBy) EnumerateGroupsWithBlock(groups unsafe.Pointer, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("enumerateGroups:withBlock:"), groups, _block1)
}
func (v VMUGroupBy) TypeNameForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("typeNameForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUGroupBy) InitWithGraph(graph objectivec.IObject) VMUGroupBy {
	rv := objc.SendIfResponds[VMUGroupBy](v.ID, objc.Sel("initWithGraph:"), graph)
	return rv
}

func (v VMUGroupBy) Graph() IVMUProcessObjectGraph {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("graph"))
	return VMUProcessObjectGraphFromID(objc.ID(rv))
}

// EnumerateGroupsWithBlockSync is a synchronous wrapper around [VMUGroupBy.EnumerateGroupsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUGroupBy) EnumerateGroupsWithBlockSync(ctx context.Context, groups unsafe.Pointer) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateGroupsWithBlock(groups, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
