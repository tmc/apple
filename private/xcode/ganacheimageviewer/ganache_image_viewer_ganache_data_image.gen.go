// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheDataImage] class.
var (
	_GanacheImageViewerGanacheDataImageClass     GanacheImageViewerGanacheDataImageClass
	_GanacheImageViewerGanacheDataImageClassOnce sync.Once
)

func getGanacheImageViewerGanacheDataImageClass() GanacheImageViewerGanacheDataImageClass {
	_GanacheImageViewerGanacheDataImageClassOnce.Do(func() {
		_GanacheImageViewerGanacheDataImageClass = GanacheImageViewerGanacheDataImageClass{class: objc.GetClass("GanacheImageViewer.GanacheDataImage")}
	})
	return _GanacheImageViewerGanacheDataImageClass
}

// GetGanacheImageViewerGanacheDataImageClass returns the class object for GanacheImageViewer.GanacheDataImage.
func GetGanacheImageViewerGanacheDataImageClass() GanacheImageViewerGanacheDataImageClass {
	return getGanacheImageViewerGanacheDataImageClass()
}

type GanacheImageViewerGanacheDataImageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheDataImageClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheDataImageClass) Alloc() GanacheImageViewerGanacheDataImage {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheDataImage](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheDataImage struct {
	objectivec.Object
}

// GanacheImageViewerGanacheDataImageFromID constructs a [GanacheImageViewerGanacheDataImage] from an objc.ID.
func GanacheImageViewerGanacheDataImageFromID(id objc.ID) GanacheImageViewerGanacheDataImage {
	return GanacheImageViewerGanacheDataImage{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheDataImage implements IGanacheImageViewerGanacheDataImage.
var _ IGanacheImageViewerGanacheDataImage = GanacheImageViewerGanacheDataImage{}

// An interface definition for the [GanacheImageViewerGanacheDataImage] class.
type IGanacheImageViewerGanacheDataImage interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheDataImage) Autorelease() GanacheImageViewerGanacheDataImage {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheDataImage](g.ID, objc.Sel("autorelease"))
	return rv
}
