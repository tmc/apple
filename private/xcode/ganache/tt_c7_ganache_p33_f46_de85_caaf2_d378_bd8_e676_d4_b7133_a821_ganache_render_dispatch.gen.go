// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheRenderDispatch] class.
var (
	_GanacheRenderDispatchClass     GanacheRenderDispatchClass
	_GanacheRenderDispatchClassOnce sync.Once
)

func getGanacheRenderDispatchClass() GanacheRenderDispatchClass {
	_GanacheRenderDispatchClassOnce.Do(func() {
		_GanacheRenderDispatchClass = GanacheRenderDispatchClass{class: objc.GetClass("_TtC7GanacheP33_F46DE85CAAF2D378BD8E676D4B7133A821GanacheRenderDispatch")}
	})
	return _GanacheRenderDispatchClass
}

// GetGanacheRenderDispatchClass returns the class object for _TtC7GanacheP33_F46DE85CAAF2D378BD8E676D4B7133A821GanacheRenderDispatch.
func GetGanacheRenderDispatchClass() GanacheRenderDispatchClass {
	return getGanacheRenderDispatchClass()
}

type GanacheRenderDispatchClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheRenderDispatchClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheRenderDispatchClass) Alloc() GanacheRenderDispatch {
	rv := objc.SendIfResponds[GanacheRenderDispatch](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheRenderDispatch struct {
	objectivec.Object
}

// GanacheRenderDispatchFromID constructs a [GanacheRenderDispatch] from an objc.ID.
func GanacheRenderDispatchFromID(id objc.ID) GanacheRenderDispatch {
	return GanacheRenderDispatch{objectivec.Object{ID: id}}
}

// Ensure GanacheRenderDispatch implements IGanacheRenderDispatch.
var _ IGanacheRenderDispatch = GanacheRenderDispatch{}

// An interface definition for the [GanacheRenderDispatch] class.
type IGanacheRenderDispatch interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheRenderDispatch) Autorelease() GanacheRenderDispatch {
	rv := objc.SendIfResponds[GanacheRenderDispatch](g.ID, objc.Sel("autorelease"))
	return rv
}
