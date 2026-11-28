// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageLoader] class.
var (
	_GanacheImageViewerGanacheImageLoaderClass     GanacheImageViewerGanacheImageLoaderClass
	_GanacheImageViewerGanacheImageLoaderClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageLoaderClass() GanacheImageViewerGanacheImageLoaderClass {
	_GanacheImageViewerGanacheImageLoaderClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageLoaderClass = GanacheImageViewerGanacheImageLoaderClass{class: objc.GetClass("GanacheImageViewer.GanacheImageLoader")}
	})
	return _GanacheImageViewerGanacheImageLoaderClass
}

// GetGanacheImageViewerGanacheImageLoaderClass returns the class object for GanacheImageViewer.GanacheImageLoader.
func GetGanacheImageViewerGanacheImageLoaderClass() GanacheImageViewerGanacheImageLoaderClass {
	return getGanacheImageViewerGanacheImageLoaderClass()
}

type GanacheImageViewerGanacheImageLoaderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageLoaderClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageLoaderClass) Alloc() GanacheImageViewerGanacheImageLoader {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageLoader](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageLoader struct {
	objectivec.Object
}

// GanacheImageViewerGanacheImageLoaderFromID constructs a [GanacheImageViewerGanacheImageLoader] from an objc.ID.
func GanacheImageViewerGanacheImageLoaderFromID(id objc.ID) GanacheImageViewerGanacheImageLoader {
	return GanacheImageViewerGanacheImageLoader{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheImageLoader implements IGanacheImageViewerGanacheImageLoader.
var _ IGanacheImageViewerGanacheImageLoader = GanacheImageViewerGanacheImageLoader{}

// An interface definition for the [GanacheImageViewerGanacheImageLoader] class.
type IGanacheImageViewerGanacheImageLoader interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageLoader) Autorelease() GanacheImageViewerGanacheImageLoader {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageLoader](g.ID, objc.Sel("autorelease"))
	return rv
}
