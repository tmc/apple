// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [MLOpGraphMLOpGraphFetchWeight] class.
var (
	_MLOpGraphMLOpGraphFetchWeightClass     MLOpGraphMLOpGraphFetchWeightClass
	_MLOpGraphMLOpGraphFetchWeightClassOnce sync.Once
)

func getMLOpGraphMLOpGraphFetchWeightClass() MLOpGraphMLOpGraphFetchWeightClass {
	_MLOpGraphMLOpGraphFetchWeightClassOnce.Do(func() {
		_MLOpGraphMLOpGraphFetchWeightClass = MLOpGraphMLOpGraphFetchWeightClass{class: objc.GetClass("MLOpGraph.MLOpGraphFetchWeight")}
	})
	return _MLOpGraphMLOpGraphFetchWeightClass
}

// GetMLOpGraphMLOpGraphFetchWeightClass returns the class object for MLOpGraph.MLOpGraphFetchWeight.
func GetMLOpGraphMLOpGraphFetchWeightClass() MLOpGraphMLOpGraphFetchWeightClass {
	return getMLOpGraphMLOpGraphFetchWeightClass()
}

type MLOpGraphMLOpGraphFetchWeightClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpGraphFetchWeightClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpGraphFetchWeightClass) Alloc() MLOpGraphMLOpGraphFetchWeight {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphFetchWeight](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpGraphFetchWeight struct {
	MLOpGraphMLOpGraphRequest
}

// MLOpGraphMLOpGraphFetchWeightFromID constructs a [MLOpGraphMLOpGraphFetchWeight] from an objc.ID.
func MLOpGraphMLOpGraphFetchWeightFromID(id objc.ID) MLOpGraphMLOpGraphFetchWeight {
	return MLOpGraphMLOpGraphFetchWeight{MLOpGraphMLOpGraphRequest: MLOpGraphMLOpGraphRequestFromID(id)}
}

// Ensure MLOpGraphMLOpGraphFetchWeight implements IMLOpGraphMLOpGraphFetchWeight.
var _ IMLOpGraphMLOpGraphFetchWeight = MLOpGraphMLOpGraphFetchWeight{}

// An interface definition for the [MLOpGraphMLOpGraphFetchWeight] class.
type IMLOpGraphMLOpGraphFetchWeight interface {
	IMLOpGraphMLOpGraphRequest
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpGraphFetchWeight) Autorelease() MLOpGraphMLOpGraphFetchWeight {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphFetchWeight](m.ID, objc.Sel("autorelease"))
	return rv
}
