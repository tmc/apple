// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUNodeGroup] class.
var (
	_VMUNodeGroupClass     VMUNodeGroupClass
	_VMUNodeGroupClassOnce sync.Once
)

func getVMUNodeGroupClass() VMUNodeGroupClass {
	_VMUNodeGroupClassOnce.Do(func() {
		_VMUNodeGroupClass = VMUNodeGroupClass{class: objc.GetClass("VMUNodeGroup")}
	})
	return _VMUNodeGroupClass
}

// GetVMUNodeGroupClass returns the class object for VMUNodeGroup.
func GetVMUNodeGroupClass() VMUNodeGroupClass {
	return getVMUNodeGroupClass()
}

type VMUNodeGroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUNodeGroupClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUNodeGroupClass) Alloc() VMUNodeGroup {
	rv := objc.SendIfResponds[VMUNodeGroup](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUNodeGroup._createGroup]
//   - [VMUNodeGroup.AddNode]
//   - [VMUNodeGroup.Count]
//   - [VMUNodeGroup.EnumerateNodesWithBlock]
//   - [VMUNodeGroup.Name]
//   - [VMUNodeGroup.Nodes]
//   - [VMUNodeGroup.InitWithNameGraph]
type VMUNodeGroup struct {
	objectivec.Object
}

// VMUNodeGroupFromID constructs a [VMUNodeGroup] from an objc.ID.
func VMUNodeGroupFromID(id objc.ID) VMUNodeGroup {
	return VMUNodeGroup{objectivec.Object{ID: id}}
}

// Ensure VMUNodeGroup implements IVMUNodeGroup.
var _ IVMUNodeGroup = VMUNodeGroup{}

// An interface definition for the [VMUNodeGroup] class.
//
// # Methods
//
//   - [IVMUNodeGroup._createGroup]
//   - [IVMUNodeGroup.AddNode]
//   - [IVMUNodeGroup.Count]
//   - [IVMUNodeGroup.EnumerateNodesWithBlock]
//   - [IVMUNodeGroup.Name]
//   - [IVMUNodeGroup.Nodes]
//   - [IVMUNodeGroup.InitWithNameGraph]
type IVMUNodeGroup interface {
	objectivec.IObject

	// Topic: Methods

	_createGroup()
	AddNode(node uint32)
	Count() int64
	EnumerateNodesWithBlock(block VoidHandler)
	Name() string
	Nodes() unsafe.Pointer
	InitWithNameGraph(name objectivec.IObject, graph objectivec.IObject) VMUNodeGroup
}

// Init initializes the instance.
func (v VMUNodeGroup) Init() VMUNodeGroup {
	rv := objc.SendIfResponds[VMUNodeGroup](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUNodeGroup) Autorelease() VMUNodeGroup {
	rv := objc.SendIfResponds[VMUNodeGroup](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUNodeGroup creates a new VMUNodeGroup instance.
func NewVMUNodeGroup() VMUNodeGroup {
	class := getVMUNodeGroupClass()
	rv := objc.SendIfResponds[VMUNodeGroup](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUNodeGroupWithNameGraph(name objectivec.IObject, graph objectivec.IObject) VMUNodeGroup {
	instance := getVMUNodeGroupClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:graph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUNodeGroup{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:graph:"), name, graph)
	return VMUNodeGroupFromID(rv)
}

func (v VMUNodeGroup) _createGroup() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_createGroup"))
}

// CreateGroup is an exported wrapper for the private method _createGroup.
func (v VMUNodeGroup) CreateGroup() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_createGroup")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createGroup"}
		return err
	}
	v._createGroup()
	return nil
}

// CanCreateGroup reports whether the receiver responds to the private selector _createGroup.
func (v VMUNodeGroup) CanCreateGroup() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_createGroup"))
}
func (v VMUNodeGroup) AddNode(node uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addNode:"), node)
}
func (v VMUNodeGroup) Count() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("count"))
	return rv
}
func (v VMUNodeGroup) EnumerateNodesWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("enumerateNodesWithBlock:"), _block0)
}
func (v VMUNodeGroup) Nodes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("nodes"))
	return rv
}
func (v VMUNodeGroup) InitWithNameGraph(name objectivec.IObject, graph objectivec.IObject) VMUNodeGroup {
	rv := objc.SendIfResponds[VMUNodeGroup](v.ID, objc.Sel("initWithName:graph:"), name, graph)
	return rv
}

func (v VMUNodeGroup) Name() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}

// EnumerateNodesWithBlockSync is a synchronous wrapper around [VMUNodeGroup.EnumerateNodesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUNodeGroup) EnumerateNodesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateNodesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
