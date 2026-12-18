// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUGroupByNode] class.
var (
	_DvtVMUGroupByNodeClass     DvtVMUGroupByNodeClass
	_DvtVMUGroupByNodeClassOnce sync.Once
)

func getDvtVMUGroupByNodeClass() DvtVMUGroupByNodeClass {
	_DvtVMUGroupByNodeClassOnce.Do(func() {
		_DvtVMUGroupByNodeClass = DvtVMUGroupByNodeClass{class: objc.GetClass("DVT_VMUGroupByNode")}
	})
	return _DvtVMUGroupByNodeClass
}

// GetDvtVMUGroupByNodeClass returns the class object for DVT_VMUGroupByNode.
func GetDvtVMUGroupByNodeClass() DvtVMUGroupByNodeClass {
	return getDvtVMUGroupByNodeClass()
}

type DvtVMUGroupByNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUGroupByNodeClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUGroupByNodeClass) Alloc() DvtVMUGroupByNode {
	rv := objc.SendIfResponds[DvtVMUGroupByNode](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DvtVMUGroupByNode struct {
	DvtVMUGroupBy
}

// DvtVMUGroupByNodeFromID constructs a [DvtVMUGroupByNode] from an objc.ID.
func DvtVMUGroupByNodeFromID(id objc.ID) DvtVMUGroupByNode {
	return DvtVMUGroupByNode{DvtVMUGroupBy: DvtVMUGroupByFromID(id)}
}

// DVT_VMUGroupByNodeFromID is an alias for [DvtVMUGroupByNodeFromID] for cross-framework compatibility.
func DVT_VMUGroupByNodeFromID(id objc.ID) DvtVMUGroupByNode { return DvtVMUGroupByNodeFromID(id) }

// Ensure DvtVMUGroupByNode implements IDvtVMUGroupByNode.
var _ IDvtVMUGroupByNode = DvtVMUGroupByNode{}

// An interface definition for the [DvtVMUGroupByNode] class.
type IDvtVMUGroupByNode interface {
	IDvtVMUGroupBy
}

// Init initializes the instance.
func (d DvtVMUGroupByNode) Init() DvtVMUGroupByNode {
	rv := objc.SendIfResponds[DvtVMUGroupByNode](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUGroupByNode) Autorelease() DvtVMUGroupByNode {
	rv := objc.SendIfResponds[DvtVMUGroupByNode](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUGroupByNode creates a new DvtVMUGroupByNode instance.
func NewDvtVMUGroupByNode() DvtVMUGroupByNode {
	class := getDvtVMUGroupByNodeClass()
	rv := objc.SendIfResponds[DvtVMUGroupByNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUGroupByNodeWithGraph(graph objectivec.IObject) DvtVMUGroupByNode {
	instance := getDvtVMUGroupByNodeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUGroupByNode{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return DvtVMUGroupByNodeFromID(rv)
}
