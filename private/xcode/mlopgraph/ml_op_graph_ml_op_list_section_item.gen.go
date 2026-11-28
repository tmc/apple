// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpListSectionItem] class.
var (
	_MLOpGraphMLOpListSectionItemClass     MLOpGraphMLOpListSectionItemClass
	_MLOpGraphMLOpListSectionItemClassOnce sync.Once
)

func getMLOpGraphMLOpListSectionItemClass() MLOpGraphMLOpListSectionItemClass {
	_MLOpGraphMLOpListSectionItemClassOnce.Do(func() {
		_MLOpGraphMLOpListSectionItemClass = MLOpGraphMLOpListSectionItemClass{class: objc.GetClass("MLOpGraph.MLOpListSectionItem")}
	})
	return _MLOpGraphMLOpListSectionItemClass
}

// GetMLOpGraphMLOpListSectionItemClass returns the class object for MLOpGraph.MLOpListSectionItem.
func GetMLOpGraphMLOpListSectionItemClass() MLOpGraphMLOpListSectionItemClass {
	return getMLOpGraphMLOpListSectionItemClass()
}

type MLOpGraphMLOpListSectionItemClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpListSectionItemClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpListSectionItemClass) Alloc() MLOpGraphMLOpListSectionItem {
	rv := objc.SendIfResponds[MLOpGraphMLOpListSectionItem](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpListSectionItem struct {
	objectivec.Object
}

// MLOpGraphMLOpListSectionItemFromID constructs a [MLOpGraphMLOpListSectionItem] from an objc.ID.
func MLOpGraphMLOpListSectionItemFromID(id objc.ID) MLOpGraphMLOpListSectionItem {
	return MLOpGraphMLOpListSectionItem{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpListSectionItem implements IMLOpGraphMLOpListSectionItem.
var _ IMLOpGraphMLOpListSectionItem = MLOpGraphMLOpListSectionItem{}

// An interface definition for the [MLOpGraphMLOpListSectionItem] class.
type IMLOpGraphMLOpListSectionItem interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpListSectionItem) Autorelease() MLOpGraphMLOpListSectionItem {
	rv := objc.SendIfResponds[MLOpGraphMLOpListSectionItem](m.ID, objc.Sel("autorelease"))
	return rv
}
