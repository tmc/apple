// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpNodePortRef] class.
var (
	_MLOpNodePortRefClass     MLOpNodePortRefClass
	_MLOpNodePortRefClassOnce sync.Once
)

func getMLOpNodePortRefClass() MLOpNodePortRefClass {
	_MLOpNodePortRefClassOnce.Do(func() {
		_MLOpNodePortRefClass = MLOpNodePortRefClass{class: objc.GetClass("_TtC9MLOpGraph15MLOpNodePortRef")}
	})
	return _MLOpNodePortRefClass
}

// GetMLOpNodePortRefClass returns the class object for _TtC9MLOpGraph15MLOpNodePortRef.
func GetMLOpNodePortRefClass() MLOpNodePortRefClass {
	return getMLOpNodePortRefClass()
}

type MLOpNodePortRefClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpNodePortRefClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpNodePortRefClass) Alloc() MLOpNodePortRef {
	rv := objc.SendIfResponds[MLOpNodePortRef](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpNodePortRef struct {
	objectivec.Object
}

// MLOpNodePortRefFromID constructs a [MLOpNodePortRef] from an objc.ID.
func MLOpNodePortRefFromID(id objc.ID) MLOpNodePortRef {
	return MLOpNodePortRef{objectivec.Object{ID: id}}
}

// NOTE: MLOpNodePortRef struct embeds objectivec.Object (parent type unavailable) but
// IMLOpNodePortRef embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpNodePortRef] class.
type IMLOpNodePortRef interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpNodePortRef) Init() MLOpNodePortRef {
	rv := objc.SendIfResponds[MLOpNodePortRef](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpNodePortRef) Autorelease() MLOpNodePortRef {
	rv := objc.SendIfResponds[MLOpNodePortRef](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpNodePortRef creates a new MLOpNodePortRef instance.
func NewMLOpNodePortRef() MLOpNodePortRef {
	class := getMLOpNodePortRefClass()
	rv := objc.SendIfResponds[MLOpNodePortRef](objc.ID(class.class), objc.Sel("new"))
	return rv
}
