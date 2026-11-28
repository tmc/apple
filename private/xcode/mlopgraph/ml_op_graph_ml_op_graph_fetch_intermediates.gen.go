// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [MLOpGraphMLOpGraphFetchIntermediates] class.
var (
	_MLOpGraphMLOpGraphFetchIntermediatesClass     MLOpGraphMLOpGraphFetchIntermediatesClass
	_MLOpGraphMLOpGraphFetchIntermediatesClassOnce sync.Once
)

func getMLOpGraphMLOpGraphFetchIntermediatesClass() MLOpGraphMLOpGraphFetchIntermediatesClass {
	_MLOpGraphMLOpGraphFetchIntermediatesClassOnce.Do(func() {
		_MLOpGraphMLOpGraphFetchIntermediatesClass = MLOpGraphMLOpGraphFetchIntermediatesClass{class: objc.GetClass("MLOpGraph.MLOpGraphFetchIntermediates")}
	})
	return _MLOpGraphMLOpGraphFetchIntermediatesClass
}

// GetMLOpGraphMLOpGraphFetchIntermediatesClass returns the class object for MLOpGraph.MLOpGraphFetchIntermediates.
func GetMLOpGraphMLOpGraphFetchIntermediatesClass() MLOpGraphMLOpGraphFetchIntermediatesClass {
	return getMLOpGraphMLOpGraphFetchIntermediatesClass()
}

type MLOpGraphMLOpGraphFetchIntermediatesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpGraphFetchIntermediatesClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpGraphFetchIntermediatesClass) Alloc() MLOpGraphMLOpGraphFetchIntermediates {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphFetchIntermediates](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpGraphFetchIntermediates struct {
	MLOpGraphMLOpGraphRequest
}

// MLOpGraphMLOpGraphFetchIntermediatesFromID constructs a [MLOpGraphMLOpGraphFetchIntermediates] from an objc.ID.
func MLOpGraphMLOpGraphFetchIntermediatesFromID(id objc.ID) MLOpGraphMLOpGraphFetchIntermediates {
	return MLOpGraphMLOpGraphFetchIntermediates{MLOpGraphMLOpGraphRequest: MLOpGraphMLOpGraphRequestFromID(id)}
}

// Ensure MLOpGraphMLOpGraphFetchIntermediates implements IMLOpGraphMLOpGraphFetchIntermediates.
var _ IMLOpGraphMLOpGraphFetchIntermediates = MLOpGraphMLOpGraphFetchIntermediates{}

// An interface definition for the [MLOpGraphMLOpGraphFetchIntermediates] class.
type IMLOpGraphMLOpGraphFetchIntermediates interface {
	IMLOpGraphMLOpGraphRequest
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpGraphFetchIntermediates) Autorelease() MLOpGraphMLOpGraphFetchIntermediates {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphFetchIntermediates](m.ID, objc.Sel("autorelease"))
	return rv
}
