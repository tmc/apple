// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphTable] class.
var (
	_MLOpGraphTableClass     MLOpGraphTableClass
	_MLOpGraphTableClassOnce sync.Once
)

func getMLOpGraphTableClass() MLOpGraphTableClass {
	_MLOpGraphTableClassOnce.Do(func() {
		_MLOpGraphTableClass = MLOpGraphTableClass{class: objc.GetClass("_TtC9MLOpGraph14MLOpGraphTable")}
	})
	return _MLOpGraphTableClass
}

// GetMLOpGraphTableClass returns the class object for _TtC9MLOpGraph14MLOpGraphTable.
func GetMLOpGraphTableClass() MLOpGraphTableClass {
	return getMLOpGraphTableClass()
}

type MLOpGraphTableClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphTableClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphTableClass) Alloc() MLOpGraphTable {
	rv := objc.SendIfResponds[MLOpGraphTable](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphTable struct {
	objectivec.Object
}

// MLOpGraphTableFromID constructs a [MLOpGraphTable] from an objc.ID.
func MLOpGraphTableFromID(id objc.ID) MLOpGraphTable {
	return MLOpGraphTable{objectivec.Object{ID: id}}
}

// NOTE: MLOpGraphTable struct embeds objectivec.Object (parent type unavailable) but
// IMLOpGraphTable embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpGraphTable] class.
type IMLOpGraphTable interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpGraphTable) Init() MLOpGraphTable {
	rv := objc.SendIfResponds[MLOpGraphTable](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphTable) Autorelease() MLOpGraphTable {
	rv := objc.SendIfResponds[MLOpGraphTable](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphTable creates a new MLOpGraphTable instance.
func NewMLOpGraphTable() MLOpGraphTable {
	class := getMLOpGraphTableClass()
	rv := objc.SendIfResponds[MLOpGraphTable](objc.ID(class.class), objc.Sel("new"))
	return rv
}
