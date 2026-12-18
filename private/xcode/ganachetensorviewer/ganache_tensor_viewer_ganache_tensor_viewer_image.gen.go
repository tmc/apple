// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTensorViewerGanacheTensorViewerImage] class.
var (
	_GanacheTensorViewerGanacheTensorViewerImageClass     GanacheTensorViewerGanacheTensorViewerImageClass
	_GanacheTensorViewerGanacheTensorViewerImageClassOnce sync.Once
)

func getGanacheTensorViewerGanacheTensorViewerImageClass() GanacheTensorViewerGanacheTensorViewerImageClass {
	_GanacheTensorViewerGanacheTensorViewerImageClassOnce.Do(func() {
		_GanacheTensorViewerGanacheTensorViewerImageClass = GanacheTensorViewerGanacheTensorViewerImageClass{class: objc.GetClass("GanacheTensorViewer.GanacheTensorViewerImage")}
	})
	return _GanacheTensorViewerGanacheTensorViewerImageClass
}

// GetGanacheTensorViewerGanacheTensorViewerImageClass returns the class object for GanacheTensorViewer.GanacheTensorViewerImage.
func GetGanacheTensorViewerGanacheTensorViewerImageClass() GanacheTensorViewerGanacheTensorViewerImageClass {
	return getGanacheTensorViewerGanacheTensorViewerImageClass()
}

type GanacheTensorViewerGanacheTensorViewerImageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTensorViewerGanacheTensorViewerImageClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTensorViewerGanacheTensorViewerImageClass) Alloc() GanacheTensorViewerGanacheTensorViewerImage {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerImage](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTensorViewerGanacheTensorViewerImage struct {
	objectivec.Object
}

// GanacheTensorViewerGanacheTensorViewerImageFromID constructs a [GanacheTensorViewerGanacheTensorViewerImage] from an objc.ID.
func GanacheTensorViewerGanacheTensorViewerImageFromID(id objc.ID) GanacheTensorViewerGanacheTensorViewerImage {
	return GanacheTensorViewerGanacheTensorViewerImage{objectivec.Object{ID: id}}
}

// Ensure GanacheTensorViewerGanacheTensorViewerImage implements IGanacheTensorViewerGanacheTensorViewerImage.
var _ IGanacheTensorViewerGanacheTensorViewerImage = GanacheTensorViewerGanacheTensorViewerImage{}

// An interface definition for the [GanacheTensorViewerGanacheTensorViewerImage] class.
type IGanacheTensorViewerGanacheTensorViewerImage interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTensorViewerGanacheTensorViewerImage) Autorelease() GanacheTensorViewerGanacheTensorViewerImage {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerImage](g.ID, objc.Sel("autorelease"))
	return rv
}
