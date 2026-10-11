// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheRenderList] class.
var (
	_GanacheRenderListClass     GanacheRenderListClass
	_GanacheRenderListClassOnce sync.Once
)

func getGanacheRenderListClass() GanacheRenderListClass {
	_GanacheRenderListClassOnce.Do(func() {
		_GanacheRenderListClass = GanacheRenderListClass{class: objc.GetClass("_TtC7Ganache17GanacheRenderList")}
	})
	return _GanacheRenderListClass
}

// GetGanacheRenderListClass returns the class object for _TtC7Ganache17GanacheRenderList.
func GetGanacheRenderListClass() GanacheRenderListClass {
	return getGanacheRenderListClass()
}

type GanacheRenderListClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheRenderListClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheRenderListClass) Alloc() GanacheRenderList {
	rv := objc.SendIfResponds[GanacheRenderList](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheRenderList struct {
	objectivec.Object
}

// GanacheRenderListFromID constructs a [GanacheRenderList] from an objc.ID.
func GanacheRenderListFromID(id objc.ID) GanacheRenderList {
	return GanacheRenderList{objectivec.Object{ID: id}}
}

// NOTE: GanacheRenderList struct embeds objectivec.Object (parent type unavailable) but
// IGanacheRenderList embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheRenderList] class.
type IGanacheRenderList interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheRenderList) Init() GanacheRenderList {
	rv := objc.SendIfResponds[GanacheRenderList](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheRenderList) Autorelease() GanacheRenderList {
	rv := objc.SendIfResponds[GanacheRenderList](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheRenderList creates a new GanacheRenderList instance.
func NewGanacheRenderList() GanacheRenderList {
	class := getGanacheRenderListClass()
	rv := objc.SendIfResponds[GanacheRenderList](objc.ID(class.class), objc.Sel("new"))
	return rv
}
