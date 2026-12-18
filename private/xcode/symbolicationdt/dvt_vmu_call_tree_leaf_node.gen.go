// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUCallTreeLeafNode] class.
var (
	_DvtVMUCallTreeLeafNodeClass     DvtVMUCallTreeLeafNodeClass
	_DvtVMUCallTreeLeafNodeClassOnce sync.Once
)

func getDvtVMUCallTreeLeafNodeClass() DvtVMUCallTreeLeafNodeClass {
	_DvtVMUCallTreeLeafNodeClassOnce.Do(func() {
		_DvtVMUCallTreeLeafNodeClass = DvtVMUCallTreeLeafNodeClass{class: objc.GetClass("DVT_VMUCallTreeLeafNode")}
	})
	return _DvtVMUCallTreeLeafNodeClass
}

// GetDvtVMUCallTreeLeafNodeClass returns the class object for DVT_VMUCallTreeLeafNode.
func GetDvtVMUCallTreeLeafNodeClass() DvtVMUCallTreeLeafNodeClass {
	return getDvtVMUCallTreeLeafNodeClass()
}

type DvtVMUCallTreeLeafNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUCallTreeLeafNodeClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUCallTreeLeafNodeClass) Alloc() DvtVMUCallTreeLeafNode {
	rv := objc.SendIfResponds[DvtVMUCallTreeLeafNode](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUCallTreeLeafNode.AddAddress]
type DvtVMUCallTreeLeafNode struct {
	DvtVMUCallTreeNode
}

// DvtVMUCallTreeLeafNodeFromID constructs a [DvtVMUCallTreeLeafNode] from an objc.ID.
func DvtVMUCallTreeLeafNodeFromID(id objc.ID) DvtVMUCallTreeLeafNode {
	return DvtVMUCallTreeLeafNode{DvtVMUCallTreeNode: DvtVMUCallTreeNodeFromID(id)}
}

// DVT_VMUCallTreeLeafNodeFromID is an alias for [DvtVMUCallTreeLeafNodeFromID] for cross-framework compatibility.
func DVT_VMUCallTreeLeafNodeFromID(id objc.ID) DvtVMUCallTreeLeafNode {
	return DvtVMUCallTreeLeafNodeFromID(id)
}

// Ensure DvtVMUCallTreeLeafNode implements IDvtVMUCallTreeLeafNode.
var _ IDvtVMUCallTreeLeafNode = DvtVMUCallTreeLeafNode{}

// An interface definition for the [DvtVMUCallTreeLeafNode] class.
//
// # Methods
//
//   - [IDvtVMUCallTreeLeafNode.AddAddress]
type IDvtVMUCallTreeLeafNode interface {
	IDvtVMUCallTreeNode

	// Topic: Methods

	AddAddress(address uint64)
}

// Init initializes the instance.
func (d DvtVMUCallTreeLeafNode) Init() DvtVMUCallTreeLeafNode {
	rv := objc.SendIfResponds[DvtVMUCallTreeLeafNode](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUCallTreeLeafNode) Autorelease() DvtVMUCallTreeLeafNode {
	rv := objc.SendIfResponds[DvtVMUCallTreeLeafNode](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUCallTreeLeafNode creates a new DvtVMUCallTreeLeafNode instance.
func NewDvtVMUCallTreeLeafNode() DvtVMUCallTreeLeafNode {
	class := getDvtVMUCallTreeLeafNodeClass()
	rv := objc.SendIfResponds[DvtVMUCallTreeLeafNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUCallTreeLeafNodeWithNameAddressCountNumBytes(name objectivec.IObject, address []uint64, count uint32, bytes uint64) DvtVMUCallTreeLeafNode {
	instance := getDvtVMUCallTreeLeafNodeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:address:count:numBytes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUCallTreeLeafNode{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:address:count:numBytes:"), name, objc.CArray(address), count, bytes)
	return DvtVMUCallTreeLeafNodeFromID(rv)
}

func (d DvtVMUCallTreeLeafNode) AddAddress(address uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addAddress:"), address)
}
