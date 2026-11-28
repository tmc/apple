// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpNode] class.
var (
	_MLOpGraphMLOpNodeClass     MLOpGraphMLOpNodeClass
	_MLOpGraphMLOpNodeClassOnce sync.Once
)

func getMLOpGraphMLOpNodeClass() MLOpGraphMLOpNodeClass {
	_MLOpGraphMLOpNodeClassOnce.Do(func() {
		_MLOpGraphMLOpNodeClass = MLOpGraphMLOpNodeClass{class: objc.GetClass("MLOpGraph.MLOpNode")}
	})
	return _MLOpGraphMLOpNodeClass
}

// GetMLOpGraphMLOpNodeClass returns the class object for MLOpGraph.MLOpNode.
func GetMLOpGraphMLOpNodeClass() MLOpGraphMLOpNodeClass {
	return getMLOpGraphMLOpNodeClass()
}

type MLOpGraphMLOpNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpNodeClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpNodeClass) Alloc() MLOpGraphMLOpNode {
	rv := objc.SendIfResponds[MLOpGraphMLOpNode](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpNode struct {
	objectivec.Object
}

// MLOpGraphMLOpNodeFromID constructs a [MLOpGraphMLOpNode] from an objc.ID.
func MLOpGraphMLOpNodeFromID(id objc.ID) MLOpGraphMLOpNode {
	return MLOpGraphMLOpNode{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpNode implements IMLOpGraphMLOpNode.
var _ IMLOpGraphMLOpNode = MLOpGraphMLOpNode{}

// An interface definition for the [MLOpGraphMLOpNode] class.
type IMLOpGraphMLOpNode interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpNode) Autorelease() MLOpGraphMLOpNode {
	rv := objc.SendIfResponds[MLOpGraphMLOpNode](m.ID, objc.Sel("autorelease"))
	return rv
}
