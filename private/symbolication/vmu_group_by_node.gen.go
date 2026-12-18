// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUGroupByNode] class.
var (
	_VMUGroupByNodeClass     VMUGroupByNodeClass
	_VMUGroupByNodeClassOnce sync.Once
)

func getVMUGroupByNodeClass() VMUGroupByNodeClass {
	_VMUGroupByNodeClassOnce.Do(func() {
		_VMUGroupByNodeClass = VMUGroupByNodeClass{class: objc.GetClass("VMUGroupByNode")}
	})
	return _VMUGroupByNodeClass
}

// GetVMUGroupByNodeClass returns the class object for VMUGroupByNode.
func GetVMUGroupByNodeClass() VMUGroupByNodeClass {
	return getVMUGroupByNodeClass()
}

type VMUGroupByNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUGroupByNodeClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUGroupByNodeClass) Alloc() VMUGroupByNode {
	rv := objc.SendIfResponds[VMUGroupByNode](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type VMUGroupByNode struct {
	VMUGroupBy
}

// VMUGroupByNodeFromID constructs a [VMUGroupByNode] from an objc.ID.
func VMUGroupByNodeFromID(id objc.ID) VMUGroupByNode {
	return VMUGroupByNode{VMUGroupBy: VMUGroupByFromID(id)}
}

// Ensure VMUGroupByNode implements IVMUGroupByNode.
var _ IVMUGroupByNode = VMUGroupByNode{}

// An interface definition for the [VMUGroupByNode] class.
type IVMUGroupByNode interface {
	IVMUGroupBy
}

// Init initializes the instance.
func (v VMUGroupByNode) Init() VMUGroupByNode {
	rv := objc.SendIfResponds[VMUGroupByNode](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUGroupByNode) Autorelease() VMUGroupByNode {
	rv := objc.SendIfResponds[VMUGroupByNode](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUGroupByNode creates a new VMUGroupByNode instance.
func NewVMUGroupByNode() VMUGroupByNode {
	class := getVMUGroupByNodeClass()
	rv := objc.SendIfResponds[VMUGroupByNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUGroupByNodeWithGraph(graph objectivec.IObject) VMUGroupByNode {
	instance := getVMUGroupByNodeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUGroupByNode{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return VMUGroupByNodeFromID(rv)
}
