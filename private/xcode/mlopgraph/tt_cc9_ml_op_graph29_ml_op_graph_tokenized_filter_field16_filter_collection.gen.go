// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [FilterCollection] class.
var (
	_FilterCollectionClass     FilterCollectionClass
	_FilterCollectionClassOnce sync.Once
)

func getFilterCollectionClass() FilterCollectionClass {
	_FilterCollectionClassOnce.Do(func() {
		_FilterCollectionClass = FilterCollectionClass{class: objc.GetClass("_TtCC9MLOpGraph29MLOpGraphTokenizedFilterField16FilterCollection")}
	})
	return _FilterCollectionClass
}

// GetFilterCollectionClass returns the class object for _TtCC9MLOpGraph29MLOpGraphTokenizedFilterField16FilterCollection.
func GetFilterCollectionClass() FilterCollectionClass {
	return getFilterCollectionClass()
}

type FilterCollectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (fc FilterCollectionClass) Class() objc.Class {
	return fc.class
}

// Alloc allocates memory for a new instance of the class.
func (fc FilterCollectionClass) Alloc() FilterCollection {
	rv := objc.SendIfResponds[FilterCollection](objc.ID(fc.class), objc.Sel("alloc"))
	return rv
}

type FilterCollection struct {
	objectivec.Object
}

// FilterCollectionFromID constructs a [FilterCollection] from an objc.ID.
func FilterCollectionFromID(id objc.ID) FilterCollection {
	return FilterCollection{objectivec.Object{ID: id}}
}

// NOTE: FilterCollection struct embeds objectivec.Object (parent type unavailable) but
// IFilterCollection embeds the parent interface; skip compile-time assertion.

// An interface definition for the [FilterCollection] class.
type IFilterCollection interface {
	objectivec.IObject
}

// Init initializes the instance.
func (f FilterCollection) Init() FilterCollection {
	rv := objc.SendIfResponds[FilterCollection](f.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (f FilterCollection) Autorelease() FilterCollection {
	rv := objc.SendIfResponds[FilterCollection](f.ID, objc.Sel("autorelease"))
	return rv
}

// NewFilterCollection creates a new FilterCollection instance.
func NewFilterCollection() FilterCollection {
	class := getFilterCollectionClass()
	rv := objc.SendIfResponds[FilterCollection](objc.ID(class.class), objc.Sel("new"))
	return rv
}
