// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpNodePortRef] class.
var (
	_MLOpGraphMLOpNodePortRefClass     MLOpGraphMLOpNodePortRefClass
	_MLOpGraphMLOpNodePortRefClassOnce sync.Once
)

func getMLOpGraphMLOpNodePortRefClass() MLOpGraphMLOpNodePortRefClass {
	_MLOpGraphMLOpNodePortRefClassOnce.Do(func() {
		_MLOpGraphMLOpNodePortRefClass = MLOpGraphMLOpNodePortRefClass{class: objc.GetClass("MLOpGraph.MLOpNodePortRef")}
	})
	return _MLOpGraphMLOpNodePortRefClass
}

// GetMLOpGraphMLOpNodePortRefClass returns the class object for MLOpGraph.MLOpNodePortRef.
func GetMLOpGraphMLOpNodePortRefClass() MLOpGraphMLOpNodePortRefClass {
	return getMLOpGraphMLOpNodePortRefClass()
}

type MLOpGraphMLOpNodePortRefClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpNodePortRefClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpNodePortRefClass) Alloc() MLOpGraphMLOpNodePortRef {
	rv := objc.SendIfResponds[MLOpGraphMLOpNodePortRef](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpNodePortRef struct {
	objectivec.Object
}

// MLOpGraphMLOpNodePortRefFromID constructs a [MLOpGraphMLOpNodePortRef] from an objc.ID.
func MLOpGraphMLOpNodePortRefFromID(id objc.ID) MLOpGraphMLOpNodePortRef {
	return MLOpGraphMLOpNodePortRef{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpNodePortRef implements IMLOpGraphMLOpNodePortRef.
var _ IMLOpGraphMLOpNodePortRef = MLOpGraphMLOpNodePortRef{}

// An interface definition for the [MLOpGraphMLOpNodePortRef] class.
type IMLOpGraphMLOpNodePortRef interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpNodePortRef) Autorelease() MLOpGraphMLOpNodePortRef {
	rv := objc.SendIfResponds[MLOpGraphMLOpNodePortRef](m.ID, objc.Sel("autorelease"))
	return rv
}
