// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpNavigatorNode] class.
var (
	_MLOpGraphMLOpNavigatorNodeClass     MLOpGraphMLOpNavigatorNodeClass
	_MLOpGraphMLOpNavigatorNodeClassOnce sync.Once
)

func getMLOpGraphMLOpNavigatorNodeClass() MLOpGraphMLOpNavigatorNodeClass {
	_MLOpGraphMLOpNavigatorNodeClassOnce.Do(func() {
		_MLOpGraphMLOpNavigatorNodeClass = MLOpGraphMLOpNavigatorNodeClass{class: objc.GetClass("MLOpGraph.MLOpNavigatorNode")}
	})
	return _MLOpGraphMLOpNavigatorNodeClass
}

// GetMLOpGraphMLOpNavigatorNodeClass returns the class object for MLOpGraph.MLOpNavigatorNode.
func GetMLOpGraphMLOpNavigatorNodeClass() MLOpGraphMLOpNavigatorNodeClass {
	return getMLOpGraphMLOpNavigatorNodeClass()
}

type MLOpGraphMLOpNavigatorNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpNavigatorNodeClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpNavigatorNodeClass) Alloc() MLOpGraphMLOpNavigatorNode {
	rv := objc.SendIfResponds[MLOpGraphMLOpNavigatorNode](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpNavigatorNode struct {
	objectivec.Object
}

// MLOpGraphMLOpNavigatorNodeFromID constructs a [MLOpGraphMLOpNavigatorNode] from an objc.ID.
func MLOpGraphMLOpNavigatorNodeFromID(id objc.ID) MLOpGraphMLOpNavigatorNode {
	return MLOpGraphMLOpNavigatorNode{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpNavigatorNode implements IMLOpGraphMLOpNavigatorNode.
var _ IMLOpGraphMLOpNavigatorNode = MLOpGraphMLOpNavigatorNode{}

// An interface definition for the [MLOpGraphMLOpNavigatorNode] class.
type IMLOpGraphMLOpNavigatorNode interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpNavigatorNode) Autorelease() MLOpGraphMLOpNavigatorNode {
	rv := objc.SendIfResponds[MLOpGraphMLOpNavigatorNode](m.ID, objc.Sel("autorelease"))
	return rv
}
