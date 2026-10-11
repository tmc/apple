// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [MLOpGraphFetchWeight] class.
var (
	_MLOpGraphFetchWeightClass     MLOpGraphFetchWeightClass
	_MLOpGraphFetchWeightClassOnce sync.Once
)

func getMLOpGraphFetchWeightClass() MLOpGraphFetchWeightClass {
	_MLOpGraphFetchWeightClassOnce.Do(func() {
		_MLOpGraphFetchWeightClass = MLOpGraphFetchWeightClass{class: objc.GetClass("_TtC9MLOpGraph20MLOpGraphFetchWeight")}
	})
	return _MLOpGraphFetchWeightClass
}

// GetMLOpGraphFetchWeightClass returns the class object for _TtC9MLOpGraph20MLOpGraphFetchWeight.
func GetMLOpGraphFetchWeightClass() MLOpGraphFetchWeightClass {
	return getMLOpGraphFetchWeightClass()
}

type MLOpGraphFetchWeightClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphFetchWeightClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphFetchWeightClass) Alloc() MLOpGraphFetchWeight {
	rv := objc.SendIfResponds[MLOpGraphFetchWeight](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphFetchWeight struct {
	MLOpGraphRequest
}

// MLOpGraphFetchWeightFromID constructs a [MLOpGraphFetchWeight] from an objc.ID.
func MLOpGraphFetchWeightFromID(id objc.ID) MLOpGraphFetchWeight {
	return MLOpGraphFetchWeight{MLOpGraphRequest: MLOpGraphRequestFromID(id)}
}

// Ensure MLOpGraphFetchWeight implements IMLOpGraphFetchWeight.
var _ IMLOpGraphFetchWeight = MLOpGraphFetchWeight{}

// An interface definition for the [MLOpGraphFetchWeight] class.
type IMLOpGraphFetchWeight interface {
	IMLOpGraphRequest
}

// Init initializes the instance.
func (m MLOpGraphFetchWeight) Init() MLOpGraphFetchWeight {
	rv := objc.SendIfResponds[MLOpGraphFetchWeight](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphFetchWeight) Autorelease() MLOpGraphFetchWeight {
	rv := objc.SendIfResponds[MLOpGraphFetchWeight](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphFetchWeight creates a new MLOpGraphFetchWeight instance.
func NewMLOpGraphFetchWeight() MLOpGraphFetchWeight {
	class := getMLOpGraphFetchWeightClass()
	rv := objc.SendIfResponds[MLOpGraphFetchWeight](objc.ID(class.class), objc.Sel("new"))
	return rv
}
