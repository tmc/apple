// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [MLOpGraphFetchIntermediates] class.
var (
	_MLOpGraphFetchIntermediatesClass     MLOpGraphFetchIntermediatesClass
	_MLOpGraphFetchIntermediatesClassOnce sync.Once
)

func getMLOpGraphFetchIntermediatesClass() MLOpGraphFetchIntermediatesClass {
	_MLOpGraphFetchIntermediatesClassOnce.Do(func() {
		_MLOpGraphFetchIntermediatesClass = MLOpGraphFetchIntermediatesClass{class: objc.GetClass("_TtC9MLOpGraph27MLOpGraphFetchIntermediates")}
	})
	return _MLOpGraphFetchIntermediatesClass
}

// GetMLOpGraphFetchIntermediatesClass returns the class object for _TtC9MLOpGraph27MLOpGraphFetchIntermediates.
func GetMLOpGraphFetchIntermediatesClass() MLOpGraphFetchIntermediatesClass {
	return getMLOpGraphFetchIntermediatesClass()
}

type MLOpGraphFetchIntermediatesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphFetchIntermediatesClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphFetchIntermediatesClass) Alloc() MLOpGraphFetchIntermediates {
	rv := objc.SendIfResponds[MLOpGraphFetchIntermediates](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphFetchIntermediates struct {
	MLOpGraphRequest
}

// MLOpGraphFetchIntermediatesFromID constructs a [MLOpGraphFetchIntermediates] from an objc.ID.
func MLOpGraphFetchIntermediatesFromID(id objc.ID) MLOpGraphFetchIntermediates {
	return MLOpGraphFetchIntermediates{MLOpGraphRequest: MLOpGraphRequestFromID(id)}
}

// Ensure MLOpGraphFetchIntermediates implements IMLOpGraphFetchIntermediates.
var _ IMLOpGraphFetchIntermediates = MLOpGraphFetchIntermediates{}

// An interface definition for the [MLOpGraphFetchIntermediates] class.
type IMLOpGraphFetchIntermediates interface {
	IMLOpGraphRequest
}

// Init initializes the instance.
func (m MLOpGraphFetchIntermediates) Init() MLOpGraphFetchIntermediates {
	rv := objc.SendIfResponds[MLOpGraphFetchIntermediates](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphFetchIntermediates) Autorelease() MLOpGraphFetchIntermediates {
	rv := objc.SendIfResponds[MLOpGraphFetchIntermediates](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphFetchIntermediates creates a new MLOpGraphFetchIntermediates instance.
func NewMLOpGraphFetchIntermediates() MLOpGraphFetchIntermediates {
	class := getMLOpGraphFetchIntermediatesClass()
	rv := objc.SendIfResponds[MLOpGraphFetchIntermediates](objc.ID(class.class), objc.Sel("new"))
	return rv
}
