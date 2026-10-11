// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpNode] class.
var (
	_MLOpNodeClass     MLOpNodeClass
	_MLOpNodeClassOnce sync.Once
)

func getMLOpNodeClass() MLOpNodeClass {
	_MLOpNodeClassOnce.Do(func() {
		_MLOpNodeClass = MLOpNodeClass{class: objc.GetClass("_TtC9MLOpGraph8MLOpNode")}
	})
	return _MLOpNodeClass
}

// GetMLOpNodeClass returns the class object for _TtC9MLOpGraph8MLOpNode.
func GetMLOpNodeClass() MLOpNodeClass {
	return getMLOpNodeClass()
}

type MLOpNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpNodeClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpNodeClass) Alloc() MLOpNode {
	rv := objc.SendIfResponds[MLOpNode](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpNode struct {
	objectivec.Object
}

// MLOpNodeFromID constructs a [MLOpNode] from an objc.ID.
func MLOpNodeFromID(id objc.ID) MLOpNode {
	return MLOpNode{objectivec.Object{ID: id}}
}

// NOTE: MLOpNode struct embeds objectivec.Object (parent type unavailable) but
// IMLOpNode embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpNode] class.
type IMLOpNode interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpNode) Init() MLOpNode {
	rv := objc.SendIfResponds[MLOpNode](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpNode) Autorelease() MLOpNode {
	rv := objc.SendIfResponds[MLOpNode](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpNode creates a new MLOpNode instance.
func NewMLOpNode() MLOpNode {
	class := getMLOpNodeClass()
	rv := objc.SendIfResponds[MLOpNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}
