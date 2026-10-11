// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphTokensFindResult] class.
var (
	_MLOpGraphTokensFindResultClass     MLOpGraphTokensFindResultClass
	_MLOpGraphTokensFindResultClassOnce sync.Once
)

func getMLOpGraphTokensFindResultClass() MLOpGraphTokensFindResultClass {
	_MLOpGraphTokensFindResultClassOnce.Do(func() {
		_MLOpGraphTokensFindResultClass = MLOpGraphTokensFindResultClass{class: objc.GetClass("_TtC9MLOpGraph25MLOpGraphTokensFindResult")}
	})
	return _MLOpGraphTokensFindResultClass
}

// GetMLOpGraphTokensFindResultClass returns the class object for _TtC9MLOpGraph25MLOpGraphTokensFindResult.
func GetMLOpGraphTokensFindResultClass() MLOpGraphTokensFindResultClass {
	return getMLOpGraphTokensFindResultClass()
}

type MLOpGraphTokensFindResultClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphTokensFindResultClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphTokensFindResultClass) Alloc() MLOpGraphTokensFindResult {
	rv := objc.SendIfResponds[MLOpGraphTokensFindResult](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphTokensFindResult struct {
	objectivec.Object
}

// MLOpGraphTokensFindResultFromID constructs a [MLOpGraphTokensFindResult] from an objc.ID.
func MLOpGraphTokensFindResultFromID(id objc.ID) MLOpGraphTokensFindResult {
	return MLOpGraphTokensFindResult{objectivec.Object{ID: id}}
}

// NOTE: MLOpGraphTokensFindResult struct embeds objectivec.Object (parent type unavailable) but
// IMLOpGraphTokensFindResult embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpGraphTokensFindResult] class.
type IMLOpGraphTokensFindResult interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpGraphTokensFindResult) Init() MLOpGraphTokensFindResult {
	rv := objc.SendIfResponds[MLOpGraphTokensFindResult](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphTokensFindResult) Autorelease() MLOpGraphTokensFindResult {
	rv := objc.SendIfResponds[MLOpGraphTokensFindResult](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphTokensFindResult creates a new MLOpGraphTokensFindResult instance.
func NewMLOpGraphTokensFindResult() MLOpGraphTokensFindResult {
	class := getMLOpGraphTokensFindResultClass()
	rv := objc.SendIfResponds[MLOpGraphTokensFindResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}
