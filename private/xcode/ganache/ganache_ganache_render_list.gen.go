// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheRenderList] class.
var (
	_GanacheGanacheRenderListClass     GanacheGanacheRenderListClass
	_GanacheGanacheRenderListClassOnce sync.Once
)

func getGanacheGanacheRenderListClass() GanacheGanacheRenderListClass {
	_GanacheGanacheRenderListClassOnce.Do(func() {
		_GanacheGanacheRenderListClass = GanacheGanacheRenderListClass{class: objc.GetClass("Ganache.GanacheRenderList")}
	})
	return _GanacheGanacheRenderListClass
}

// GetGanacheGanacheRenderListClass returns the class object for Ganache.GanacheRenderList.
func GetGanacheGanacheRenderListClass() GanacheGanacheRenderListClass {
	return getGanacheGanacheRenderListClass()
}

type GanacheGanacheRenderListClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheRenderListClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheRenderListClass) Alloc() GanacheGanacheRenderList {
	rv := objc.SendIfResponds[GanacheGanacheRenderList](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheRenderList struct {
	objectivec.Object
}

// GanacheGanacheRenderListFromID constructs a [GanacheGanacheRenderList] from an objc.ID.
func GanacheGanacheRenderListFromID(id objc.ID) GanacheGanacheRenderList {
	return GanacheGanacheRenderList{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheRenderList implements IGanacheGanacheRenderList.
var _ IGanacheGanacheRenderList = GanacheGanacheRenderList{}

// An interface definition for the [GanacheGanacheRenderList] class.
type IGanacheGanacheRenderList interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheRenderList) Autorelease() GanacheGanacheRenderList {
	rv := objc.SendIfResponds[GanacheGanacheRenderList](g.ID, objc.Sel("autorelease"))
	return rv
}
