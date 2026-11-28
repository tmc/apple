// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheFileImage] class.
var (
	_GanacheImageViewerGanacheFileImageClass     GanacheImageViewerGanacheFileImageClass
	_GanacheImageViewerGanacheFileImageClassOnce sync.Once
)

func getGanacheImageViewerGanacheFileImageClass() GanacheImageViewerGanacheFileImageClass {
	_GanacheImageViewerGanacheFileImageClassOnce.Do(func() {
		_GanacheImageViewerGanacheFileImageClass = GanacheImageViewerGanacheFileImageClass{class: objc.GetClass("GanacheImageViewer.GanacheFileImage")}
	})
	return _GanacheImageViewerGanacheFileImageClass
}

// GetGanacheImageViewerGanacheFileImageClass returns the class object for GanacheImageViewer.GanacheFileImage.
func GetGanacheImageViewerGanacheFileImageClass() GanacheImageViewerGanacheFileImageClass {
	return getGanacheImageViewerGanacheFileImageClass()
}

type GanacheImageViewerGanacheFileImageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheFileImageClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheFileImageClass) Alloc() GanacheImageViewerGanacheFileImage {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheFileImage](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheFileImage struct {
	objectivec.Object
}

// GanacheImageViewerGanacheFileImageFromID constructs a [GanacheImageViewerGanacheFileImage] from an objc.ID.
func GanacheImageViewerGanacheFileImageFromID(id objc.ID) GanacheImageViewerGanacheFileImage {
	return GanacheImageViewerGanacheFileImage{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheFileImage implements IGanacheImageViewerGanacheFileImage.
var _ IGanacheImageViewerGanacheFileImage = GanacheImageViewerGanacheFileImage{}

// An interface definition for the [GanacheImageViewerGanacheFileImage] class.
type IGanacheImageViewerGanacheFileImage interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheFileImage) Autorelease() GanacheImageViewerGanacheFileImage {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheFileImage](g.ID, objc.Sel("autorelease"))
	return rv
}
