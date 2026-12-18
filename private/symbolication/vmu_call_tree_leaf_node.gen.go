// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUCallTreeLeafNode] class.
var (
	_VMUCallTreeLeafNodeClass     VMUCallTreeLeafNodeClass
	_VMUCallTreeLeafNodeClassOnce sync.Once
)

func getVMUCallTreeLeafNodeClass() VMUCallTreeLeafNodeClass {
	_VMUCallTreeLeafNodeClassOnce.Do(func() {
		_VMUCallTreeLeafNodeClass = VMUCallTreeLeafNodeClass{class: objc.GetClass("VMUCallTreeLeafNode")}
	})
	return _VMUCallTreeLeafNodeClass
}

// GetVMUCallTreeLeafNodeClass returns the class object for VMUCallTreeLeafNode.
func GetVMUCallTreeLeafNodeClass() VMUCallTreeLeafNodeClass {
	return getVMUCallTreeLeafNodeClass()
}

type VMUCallTreeLeafNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUCallTreeLeafNodeClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUCallTreeLeafNodeClass) Alloc() VMUCallTreeLeafNode {
	rv := objc.SendIfResponds[VMUCallTreeLeafNode](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUCallTreeLeafNode.AddAddress]
type VMUCallTreeLeafNode struct {
	VMUCallTreeNode
}

// VMUCallTreeLeafNodeFromID constructs a [VMUCallTreeLeafNode] from an objc.ID.
func VMUCallTreeLeafNodeFromID(id objc.ID) VMUCallTreeLeafNode {
	return VMUCallTreeLeafNode{VMUCallTreeNode: VMUCallTreeNodeFromID(id)}
}

// Ensure VMUCallTreeLeafNode implements IVMUCallTreeLeafNode.
var _ IVMUCallTreeLeafNode = VMUCallTreeLeafNode{}

// An interface definition for the [VMUCallTreeLeafNode] class.
//
// # Methods
//
//   - [IVMUCallTreeLeafNode.AddAddress]
type IVMUCallTreeLeafNode interface {
	IVMUCallTreeNode

	// Topic: Methods

	AddAddress(address uint64)
}

// Init initializes the instance.
func (v VMUCallTreeLeafNode) Init() VMUCallTreeLeafNode {
	rv := objc.SendIfResponds[VMUCallTreeLeafNode](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUCallTreeLeafNode) Autorelease() VMUCallTreeLeafNode {
	rv := objc.SendIfResponds[VMUCallTreeLeafNode](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUCallTreeLeafNode creates a new VMUCallTreeLeafNode instance.
func NewVMUCallTreeLeafNode() VMUCallTreeLeafNode {
	class := getVMUCallTreeLeafNodeClass()
	rv := objc.SendIfResponds[VMUCallTreeLeafNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUCallTreeLeafNodeWithNameAddressCountNumBytes(name objectivec.IObject, address []uint64, count uint32, bytes uint64) VMUCallTreeLeafNode {
	instance := getVMUCallTreeLeafNodeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:address:count:numBytes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUCallTreeLeafNode{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:address:count:numBytes:"), name, objc.CArray(address), count, bytes)
	return VMUCallTreeLeafNodeFromID(rv)
}

func (v VMUCallTreeLeafNode) AddAddress(address uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addAddress:"), address)
}
