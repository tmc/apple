// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpNavigatorNode] class.
var (
	_MLOpNavigatorNodeClass     MLOpNavigatorNodeClass
	_MLOpNavigatorNodeClassOnce sync.Once
)

func getMLOpNavigatorNodeClass() MLOpNavigatorNodeClass {
	_MLOpNavigatorNodeClassOnce.Do(func() {
		_MLOpNavigatorNodeClass = MLOpNavigatorNodeClass{class: objc.GetClass("_TtC9MLOpGraph17MLOpNavigatorNode")}
	})
	return _MLOpNavigatorNodeClass
}

// GetMLOpNavigatorNodeClass returns the class object for _TtC9MLOpGraph17MLOpNavigatorNode.
func GetMLOpNavigatorNodeClass() MLOpNavigatorNodeClass {
	return getMLOpNavigatorNodeClass()
}

type MLOpNavigatorNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpNavigatorNodeClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpNavigatorNodeClass) Alloc() MLOpNavigatorNode {
	rv := objc.SendIfResponds[MLOpNavigatorNode](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpNavigatorNode struct {
	objectivec.Object
}

// MLOpNavigatorNodeFromID constructs a [MLOpNavigatorNode] from an objc.ID.
func MLOpNavigatorNodeFromID(id objc.ID) MLOpNavigatorNode {
	return MLOpNavigatorNode{objectivec.Object{ID: id}}
}

// NOTE: MLOpNavigatorNode struct embeds objectivec.Object (parent type unavailable) but
// IMLOpNavigatorNode embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpNavigatorNode] class.
type IMLOpNavigatorNode interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpNavigatorNode) Init() MLOpNavigatorNode {
	rv := objc.SendIfResponds[MLOpNavigatorNode](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpNavigatorNode) Autorelease() MLOpNavigatorNode {
	rv := objc.SendIfResponds[MLOpNavigatorNode](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpNavigatorNode creates a new MLOpNavigatorNode instance.
func NewMLOpNavigatorNode() MLOpNavigatorNode {
	class := getMLOpNavigatorNodeClass()
	rv := objc.SendIfResponds[MLOpNavigatorNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}
