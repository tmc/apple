// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheDraggingSource] class.
var (
	_GanacheDraggingSourceClass     GanacheDraggingSourceClass
	_GanacheDraggingSourceClassOnce sync.Once
)

func getGanacheDraggingSourceClass() GanacheDraggingSourceClass {
	_GanacheDraggingSourceClassOnce.Do(func() {
		_GanacheDraggingSourceClass = GanacheDraggingSourceClass{class: objc.GetClass("_TtC7Ganache21GanacheDraggingSource")}
	})
	return _GanacheDraggingSourceClass
}

// GetGanacheDraggingSourceClass returns the class object for _TtC7Ganache21GanacheDraggingSource.
func GetGanacheDraggingSourceClass() GanacheDraggingSourceClass {
	return getGanacheDraggingSourceClass()
}

type GanacheDraggingSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheDraggingSourceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheDraggingSourceClass) Alloc() GanacheDraggingSource {
	rv := objc.SendIfResponds[GanacheDraggingSource](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheDraggingSource struct {
	objectivec.Object
}

// GanacheDraggingSourceFromID constructs a [GanacheDraggingSource] from an objc.ID.
func GanacheDraggingSourceFromID(id objc.ID) GanacheDraggingSource {
	return GanacheDraggingSource{objectivec.Object{ID: id}}
}

// NOTE: GanacheDraggingSource struct embeds objectivec.Object (parent type unavailable) but
// IGanacheDraggingSource embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheDraggingSource] class.
type IGanacheDraggingSource interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheDraggingSource) Init() GanacheDraggingSource {
	rv := objc.SendIfResponds[GanacheDraggingSource](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheDraggingSource) Autorelease() GanacheDraggingSource {
	rv := objc.SendIfResponds[GanacheDraggingSource](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheDraggingSource creates a new GanacheDraggingSource instance.
func NewGanacheDraggingSource() GanacheDraggingSource {
	class := getGanacheDraggingSourceClass()
	rv := objc.SendIfResponds[GanacheDraggingSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}
