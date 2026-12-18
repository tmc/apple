// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUNodeGroup] class.
var (
	_DvtVMUNodeGroupClass     DvtVMUNodeGroupClass
	_DvtVMUNodeGroupClassOnce sync.Once
)

func getDvtVMUNodeGroupClass() DvtVMUNodeGroupClass {
	_DvtVMUNodeGroupClassOnce.Do(func() {
		_DvtVMUNodeGroupClass = DvtVMUNodeGroupClass{class: objc.GetClass("DVT_VMUNodeGroup")}
	})
	return _DvtVMUNodeGroupClass
}

// GetDvtVMUNodeGroupClass returns the class object for DVT_VMUNodeGroup.
func GetDvtVMUNodeGroupClass() DvtVMUNodeGroupClass {
	return getDvtVMUNodeGroupClass()
}

type DvtVMUNodeGroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUNodeGroupClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUNodeGroupClass) Alloc() DvtVMUNodeGroup {
	rv := objc.SendIfResponds[DvtVMUNodeGroup](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUNodeGroup._createGroup]
//   - [DvtVMUNodeGroup.AddNode]
//   - [DvtVMUNodeGroup.Count]
//   - [DvtVMUNodeGroup.EnumerateNodesWithBlock]
//   - [DvtVMUNodeGroup.Name]
//   - [DvtVMUNodeGroup.Nodes]
//   - [DvtVMUNodeGroup.InitWithNameGraph]
type DvtVMUNodeGroup struct {
	objectivec.Object
}

// DvtVMUNodeGroupFromID constructs a [DvtVMUNodeGroup] from an objc.ID.
func DvtVMUNodeGroupFromID(id objc.ID) DvtVMUNodeGroup {
	return DvtVMUNodeGroup{objectivec.Object{ID: id}}
}

// DVT_VMUNodeGroupFromID is an alias for [DvtVMUNodeGroupFromID] for cross-framework compatibility.
func DVT_VMUNodeGroupFromID(id objc.ID) DvtVMUNodeGroup { return DvtVMUNodeGroupFromID(id) }

// Ensure DvtVMUNodeGroup implements IDvtVMUNodeGroup.
var _ IDvtVMUNodeGroup = DvtVMUNodeGroup{}

// An interface definition for the [DvtVMUNodeGroup] class.
//
// # Methods
//
//   - [IDvtVMUNodeGroup._createGroup]
//   - [IDvtVMUNodeGroup.AddNode]
//   - [IDvtVMUNodeGroup.Count]
//   - [IDvtVMUNodeGroup.EnumerateNodesWithBlock]
//   - [IDvtVMUNodeGroup.Name]
//   - [IDvtVMUNodeGroup.Nodes]
//   - [IDvtVMUNodeGroup.InitWithNameGraph]
type IDvtVMUNodeGroup interface {
	objectivec.IObject

	// Topic: Methods

	_createGroup()
	AddNode(node uint32)
	Count() int64
	EnumerateNodesWithBlock(block VoidHandler)
	Name() string
	Nodes() unsafe.Pointer
	InitWithNameGraph(name objectivec.IObject, graph objectivec.IObject) DvtVMUNodeGroup
}

// Init initializes the instance.
func (d DvtVMUNodeGroup) Init() DvtVMUNodeGroup {
	rv := objc.SendIfResponds[DvtVMUNodeGroup](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUNodeGroup) Autorelease() DvtVMUNodeGroup {
	rv := objc.SendIfResponds[DvtVMUNodeGroup](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUNodeGroup creates a new DvtVMUNodeGroup instance.
func NewDvtVMUNodeGroup() DvtVMUNodeGroup {
	class := getDvtVMUNodeGroupClass()
	rv := objc.SendIfResponds[DvtVMUNodeGroup](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUNodeGroupWithNameGraph(name objectivec.IObject, graph objectivec.IObject) DvtVMUNodeGroup {
	instance := getDvtVMUNodeGroupClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:graph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUNodeGroup{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:graph:"), name, graph)
	return DvtVMUNodeGroupFromID(rv)
}

func (d DvtVMUNodeGroup) _createGroup() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_createGroup"))
}

// CreateGroup is an exported wrapper for the private method _createGroup.
func (d DvtVMUNodeGroup) CreateGroup() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_createGroup")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createGroup"}
		return err
	}
	d._createGroup()
	return nil
}

// CanCreateGroup reports whether the receiver responds to the private selector _createGroup.
func (d DvtVMUNodeGroup) CanCreateGroup() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_createGroup"))
}
func (d DvtVMUNodeGroup) AddNode(node uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addNode:"), node)
}
func (d DvtVMUNodeGroup) Count() int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("count"))
	return rv
}
func (d DvtVMUNodeGroup) EnumerateNodesWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateNodesWithBlock:"), _block0)
}
func (d DvtVMUNodeGroup) Nodes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("nodes"))
	return rv
}
func (d DvtVMUNodeGroup) InitWithNameGraph(name objectivec.IObject, graph objectivec.IObject) DvtVMUNodeGroup {
	rv := objc.SendIfResponds[DvtVMUNodeGroup](d.ID, objc.Sel("initWithName:graph:"), name, graph)
	return rv
}

func (d DvtVMUNodeGroup) Name() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}

// EnumerateNodesWithBlockSync is a synchronous wrapper around [DvtVMUNodeGroup.EnumerateNodesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUNodeGroup) EnumerateNodesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateNodesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
