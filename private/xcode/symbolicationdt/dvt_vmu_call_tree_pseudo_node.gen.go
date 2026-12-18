// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUCallTreePseudoNode] class.
var (
	_DvtVMUCallTreePseudoNodeClass     DvtVMUCallTreePseudoNodeClass
	_DvtVMUCallTreePseudoNodeClassOnce sync.Once
)

func getDvtVMUCallTreePseudoNodeClass() DvtVMUCallTreePseudoNodeClass {
	_DvtVMUCallTreePseudoNodeClassOnce.Do(func() {
		_DvtVMUCallTreePseudoNodeClass = DvtVMUCallTreePseudoNodeClass{class: objc.GetClass("DVT_VMUCallTreePseudoNode")}
	})
	return _DvtVMUCallTreePseudoNodeClass
}

// GetDvtVMUCallTreePseudoNodeClass returns the class object for DVT_VMUCallTreePseudoNode.
func GetDvtVMUCallTreePseudoNodeClass() DvtVMUCallTreePseudoNodeClass {
	return getDvtVMUCallTreePseudoNodeClass()
}

type DvtVMUCallTreePseudoNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUCallTreePseudoNodeClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUCallTreePseudoNodeClass) Alloc() DvtVMUCallTreePseudoNode {
	rv := objc.SendIfResponds[DvtVMUCallTreePseudoNode](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DvtVMUCallTreePseudoNode struct {
	DvtVMUCallTreeNode
}

// DvtVMUCallTreePseudoNodeFromID constructs a [DvtVMUCallTreePseudoNode] from an objc.ID.
func DvtVMUCallTreePseudoNodeFromID(id objc.ID) DvtVMUCallTreePseudoNode {
	return DvtVMUCallTreePseudoNode{DvtVMUCallTreeNode: DvtVMUCallTreeNodeFromID(id)}
}

// DVT_VMUCallTreePseudoNodeFromID is an alias for [DvtVMUCallTreePseudoNodeFromID] for cross-framework compatibility.
func DVT_VMUCallTreePseudoNodeFromID(id objc.ID) DvtVMUCallTreePseudoNode {
	return DvtVMUCallTreePseudoNodeFromID(id)
}

// Ensure DvtVMUCallTreePseudoNode implements IDvtVMUCallTreePseudoNode.
var _ IDvtVMUCallTreePseudoNode = DvtVMUCallTreePseudoNode{}

// An interface definition for the [DvtVMUCallTreePseudoNode] class.
type IDvtVMUCallTreePseudoNode interface {
	IDvtVMUCallTreeNode
}

// Init initializes the instance.
func (d DvtVMUCallTreePseudoNode) Init() DvtVMUCallTreePseudoNode {
	rv := objc.SendIfResponds[DvtVMUCallTreePseudoNode](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUCallTreePseudoNode) Autorelease() DvtVMUCallTreePseudoNode {
	rv := objc.SendIfResponds[DvtVMUCallTreePseudoNode](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUCallTreePseudoNode creates a new DvtVMUCallTreePseudoNode instance.
func NewDvtVMUCallTreePseudoNode() DvtVMUCallTreePseudoNode {
	class := getDvtVMUCallTreePseudoNodeClass()
	rv := objc.SendIfResponds[DvtVMUCallTreePseudoNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUCallTreePseudoNodeWithNameAddressCountNumBytes(name objectivec.IObject, address []uint64, count uint32, bytes uint64) DvtVMUCallTreePseudoNode {
	instance := getDvtVMUCallTreePseudoNodeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:address:count:numBytes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUCallTreePseudoNode{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:address:count:numBytes:"), name, objc.CArray(address), count, bytes)
	return DvtVMUCallTreePseudoNodeFromID(rv)
}
