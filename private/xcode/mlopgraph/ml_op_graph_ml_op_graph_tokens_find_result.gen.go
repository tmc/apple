// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpGraphTokensFindResult] class.
var (
	_MLOpGraphMLOpGraphTokensFindResultClass     MLOpGraphMLOpGraphTokensFindResultClass
	_MLOpGraphMLOpGraphTokensFindResultClassOnce sync.Once
)

func getMLOpGraphMLOpGraphTokensFindResultClass() MLOpGraphMLOpGraphTokensFindResultClass {
	_MLOpGraphMLOpGraphTokensFindResultClassOnce.Do(func() {
		_MLOpGraphMLOpGraphTokensFindResultClass = MLOpGraphMLOpGraphTokensFindResultClass{class: objc.GetClass("MLOpGraph.MLOpGraphTokensFindResult")}
	})
	return _MLOpGraphMLOpGraphTokensFindResultClass
}

// GetMLOpGraphMLOpGraphTokensFindResultClass returns the class object for MLOpGraph.MLOpGraphTokensFindResult.
func GetMLOpGraphMLOpGraphTokensFindResultClass() MLOpGraphMLOpGraphTokensFindResultClass {
	return getMLOpGraphMLOpGraphTokensFindResultClass()
}

type MLOpGraphMLOpGraphTokensFindResultClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpGraphTokensFindResultClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpGraphTokensFindResultClass) Alloc() MLOpGraphMLOpGraphTokensFindResult {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphTokensFindResult](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpGraphTokensFindResult struct {
	objectivec.Object
}

// MLOpGraphMLOpGraphTokensFindResultFromID constructs a [MLOpGraphMLOpGraphTokensFindResult] from an objc.ID.
func MLOpGraphMLOpGraphTokensFindResultFromID(id objc.ID) MLOpGraphMLOpGraphTokensFindResult {
	return MLOpGraphMLOpGraphTokensFindResult{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpGraphTokensFindResult implements IMLOpGraphMLOpGraphTokensFindResult.
var _ IMLOpGraphMLOpGraphTokensFindResult = MLOpGraphMLOpGraphTokensFindResult{}

// An interface definition for the [MLOpGraphMLOpGraphTokensFindResult] class.
type IMLOpGraphMLOpGraphTokensFindResult interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpGraphTokensFindResult) Autorelease() MLOpGraphMLOpGraphTokensFindResult {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphTokensFindResult](m.ID, objc.Sel("autorelease"))
	return rv
}
