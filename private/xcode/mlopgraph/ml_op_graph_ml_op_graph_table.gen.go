// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpGraphTable] class.
var (
	_MLOpGraphMLOpGraphTableClass     MLOpGraphMLOpGraphTableClass
	_MLOpGraphMLOpGraphTableClassOnce sync.Once
)

func getMLOpGraphMLOpGraphTableClass() MLOpGraphMLOpGraphTableClass {
	_MLOpGraphMLOpGraphTableClassOnce.Do(func() {
		_MLOpGraphMLOpGraphTableClass = MLOpGraphMLOpGraphTableClass{class: objc.GetClass("MLOpGraph.MLOpGraphTable")}
	})
	return _MLOpGraphMLOpGraphTableClass
}

// GetMLOpGraphMLOpGraphTableClass returns the class object for MLOpGraph.MLOpGraphTable.
func GetMLOpGraphMLOpGraphTableClass() MLOpGraphMLOpGraphTableClass {
	return getMLOpGraphMLOpGraphTableClass()
}

type MLOpGraphMLOpGraphTableClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpGraphTableClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpGraphTableClass) Alloc() MLOpGraphMLOpGraphTable {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphTable](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpGraphTable struct {
	objectivec.Object
}

// MLOpGraphMLOpGraphTableFromID constructs a [MLOpGraphMLOpGraphTable] from an objc.ID.
func MLOpGraphMLOpGraphTableFromID(id objc.ID) MLOpGraphMLOpGraphTable {
	return MLOpGraphMLOpGraphTable{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpGraphTable implements IMLOpGraphMLOpGraphTable.
var _ IMLOpGraphMLOpGraphTable = MLOpGraphMLOpGraphTable{}

// An interface definition for the [MLOpGraphMLOpGraphTable] class.
type IMLOpGraphMLOpGraphTable interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpGraphTable) Autorelease() MLOpGraphMLOpGraphTable {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphTable](m.ID, objc.Sel("autorelease"))
	return rv
}
