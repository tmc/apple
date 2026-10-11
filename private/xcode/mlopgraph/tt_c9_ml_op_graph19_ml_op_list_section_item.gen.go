// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpListSectionItem] class.
var (
	_MLOpListSectionItemClass     MLOpListSectionItemClass
	_MLOpListSectionItemClassOnce sync.Once
)

func getMLOpListSectionItemClass() MLOpListSectionItemClass {
	_MLOpListSectionItemClassOnce.Do(func() {
		_MLOpListSectionItemClass = MLOpListSectionItemClass{class: objc.GetClass("_TtC9MLOpGraph19MLOpListSectionItem")}
	})
	return _MLOpListSectionItemClass
}

// GetMLOpListSectionItemClass returns the class object for _TtC9MLOpGraph19MLOpListSectionItem.
func GetMLOpListSectionItemClass() MLOpListSectionItemClass {
	return getMLOpListSectionItemClass()
}

type MLOpListSectionItemClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpListSectionItemClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpListSectionItemClass) Alloc() MLOpListSectionItem {
	rv := objc.SendIfResponds[MLOpListSectionItem](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpListSectionItem struct {
	objectivec.Object
}

// MLOpListSectionItemFromID constructs a [MLOpListSectionItem] from an objc.ID.
func MLOpListSectionItemFromID(id objc.ID) MLOpListSectionItem {
	return MLOpListSectionItem{objectivec.Object{ID: id}}
}

// NOTE: MLOpListSectionItem struct embeds objectivec.Object (parent type unavailable) but
// IMLOpListSectionItem embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpListSectionItem] class.
type IMLOpListSectionItem interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpListSectionItem) Init() MLOpListSectionItem {
	rv := objc.SendIfResponds[MLOpListSectionItem](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpListSectionItem) Autorelease() MLOpListSectionItem {
	rv := objc.SendIfResponds[MLOpListSectionItem](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpListSectionItem creates a new MLOpListSectionItem instance.
func NewMLOpListSectionItem() MLOpListSectionItem {
	class := getMLOpListSectionItemClass()
	rv := objc.SendIfResponds[MLOpListSectionItem](objc.ID(class.class), objc.Sel("new"))
	return rv
}
