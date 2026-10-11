// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageLoader] class.
var (
	_GanacheImageLoaderClass     GanacheImageLoaderClass
	_GanacheImageLoaderClassOnce sync.Once
)

func getGanacheImageLoaderClass() GanacheImageLoaderClass {
	_GanacheImageLoaderClassOnce.Do(func() {
		_GanacheImageLoaderClass = GanacheImageLoaderClass{class: objc.GetClass("_TtC18GanacheImageViewer18GanacheImageLoader")}
	})
	return _GanacheImageLoaderClass
}

// GetGanacheImageLoaderClass returns the class object for _TtC18GanacheImageViewer18GanacheImageLoader.
func GetGanacheImageLoaderClass() GanacheImageLoaderClass {
	return getGanacheImageLoaderClass()
}

type GanacheImageLoaderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageLoaderClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageLoaderClass) Alloc() GanacheImageLoader {
	rv := objc.SendIfResponds[GanacheImageLoader](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageLoader struct {
	objectivec.Object
}

// GanacheImageLoaderFromID constructs a [GanacheImageLoader] from an objc.ID.
func GanacheImageLoaderFromID(id objc.ID) GanacheImageLoader {
	return GanacheImageLoader{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageLoader struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageLoader embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageLoader] class.
type IGanacheImageLoader interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageLoader) Init() GanacheImageLoader {
	rv := objc.SendIfResponds[GanacheImageLoader](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageLoader) Autorelease() GanacheImageLoader {
	rv := objc.SendIfResponds[GanacheImageLoader](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageLoader creates a new GanacheImageLoader instance.
func NewGanacheImageLoader() GanacheImageLoader {
	class := getGanacheImageLoaderClass()
	rv := objc.SendIfResponds[GanacheImageLoader](objc.ID(class.class), objc.Sel("new"))
	return rv
}
