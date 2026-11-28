// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpGraphFilterToken] class.
var (
	_MLOpGraphMLOpGraphFilterTokenClass     MLOpGraphMLOpGraphFilterTokenClass
	_MLOpGraphMLOpGraphFilterTokenClassOnce sync.Once
)

func getMLOpGraphMLOpGraphFilterTokenClass() MLOpGraphMLOpGraphFilterTokenClass {
	_MLOpGraphMLOpGraphFilterTokenClassOnce.Do(func() {
		_MLOpGraphMLOpGraphFilterTokenClass = MLOpGraphMLOpGraphFilterTokenClass{class: objc.GetClass("MLOpGraph.MLOpGraphFilterToken")}
	})
	return _MLOpGraphMLOpGraphFilterTokenClass
}

// GetMLOpGraphMLOpGraphFilterTokenClass returns the class object for MLOpGraph.MLOpGraphFilterToken.
func GetMLOpGraphMLOpGraphFilterTokenClass() MLOpGraphMLOpGraphFilterTokenClass {
	return getMLOpGraphMLOpGraphFilterTokenClass()
}

type MLOpGraphMLOpGraphFilterTokenClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpGraphFilterTokenClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpGraphFilterTokenClass) Alloc() MLOpGraphMLOpGraphFilterToken {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphFilterToken](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpGraphFilterToken struct {
	objectivec.Object
}

// MLOpGraphMLOpGraphFilterTokenFromID constructs a [MLOpGraphMLOpGraphFilterToken] from an objc.ID.
func MLOpGraphMLOpGraphFilterTokenFromID(id objc.ID) MLOpGraphMLOpGraphFilterToken {
	return MLOpGraphMLOpGraphFilterToken{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpGraphFilterToken implements IMLOpGraphMLOpGraphFilterToken.
var _ IMLOpGraphMLOpGraphFilterToken = MLOpGraphMLOpGraphFilterToken{}

// An interface definition for the [MLOpGraphMLOpGraphFilterToken] class.
type IMLOpGraphMLOpGraphFilterToken interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpGraphFilterToken) Autorelease() MLOpGraphMLOpGraphFilterToken {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphFilterToken](m.ID, objc.Sel("autorelease"))
	return rv
}
