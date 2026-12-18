// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUCallTreePseudoNode] class.
var (
	_VMUCallTreePseudoNodeClass     VMUCallTreePseudoNodeClass
	_VMUCallTreePseudoNodeClassOnce sync.Once
)

func getVMUCallTreePseudoNodeClass() VMUCallTreePseudoNodeClass {
	_VMUCallTreePseudoNodeClassOnce.Do(func() {
		_VMUCallTreePseudoNodeClass = VMUCallTreePseudoNodeClass{class: objc.GetClass("VMUCallTreePseudoNode")}
	})
	return _VMUCallTreePseudoNodeClass
}

// GetVMUCallTreePseudoNodeClass returns the class object for VMUCallTreePseudoNode.
func GetVMUCallTreePseudoNodeClass() VMUCallTreePseudoNodeClass {
	return getVMUCallTreePseudoNodeClass()
}

type VMUCallTreePseudoNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUCallTreePseudoNodeClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUCallTreePseudoNodeClass) Alloc() VMUCallTreePseudoNode {
	rv := objc.SendIfResponds[VMUCallTreePseudoNode](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type VMUCallTreePseudoNode struct {
	VMUCallTreeNode
}

// VMUCallTreePseudoNodeFromID constructs a [VMUCallTreePseudoNode] from an objc.ID.
func VMUCallTreePseudoNodeFromID(id objc.ID) VMUCallTreePseudoNode {
	return VMUCallTreePseudoNode{VMUCallTreeNode: VMUCallTreeNodeFromID(id)}
}

// Ensure VMUCallTreePseudoNode implements IVMUCallTreePseudoNode.
var _ IVMUCallTreePseudoNode = VMUCallTreePseudoNode{}

// An interface definition for the [VMUCallTreePseudoNode] class.
type IVMUCallTreePseudoNode interface {
	IVMUCallTreeNode
}

// Init initializes the instance.
func (v VMUCallTreePseudoNode) Init() VMUCallTreePseudoNode {
	rv := objc.SendIfResponds[VMUCallTreePseudoNode](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUCallTreePseudoNode) Autorelease() VMUCallTreePseudoNode {
	rv := objc.SendIfResponds[VMUCallTreePseudoNode](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUCallTreePseudoNode creates a new VMUCallTreePseudoNode instance.
func NewVMUCallTreePseudoNode() VMUCallTreePseudoNode {
	class := getVMUCallTreePseudoNodeClass()
	rv := objc.SendIfResponds[VMUCallTreePseudoNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUCallTreePseudoNodeWithNameAddressCountNumBytes(name objectivec.IObject, address []uint64, count uint32, bytes uint64) VMUCallTreePseudoNode {
	instance := getVMUCallTreePseudoNodeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:address:count:numBytes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUCallTreePseudoNode{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:address:count:numBytes:"), name, objc.CArray(address), count, bytes)
	return VMUCallTreePseudoNodeFromID(rv)
}
