// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerImageRenderer] class.
var (
	_GanacheImageViewerGanacheImageViewerImageRendererClass     GanacheImageViewerGanacheImageViewerImageRendererClass
	_GanacheImageViewerGanacheImageViewerImageRendererClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerImageRendererClass() GanacheImageViewerGanacheImageViewerImageRendererClass {
	_GanacheImageViewerGanacheImageViewerImageRendererClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerImageRendererClass = GanacheImageViewerGanacheImageViewerImageRendererClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerImageRenderer")}
	})
	return _GanacheImageViewerGanacheImageViewerImageRendererClass
}

// GetGanacheImageViewerGanacheImageViewerImageRendererClass returns the class object for GanacheImageViewer.GanacheImageViewerImageRenderer.
func GetGanacheImageViewerGanacheImageViewerImageRendererClass() GanacheImageViewerGanacheImageViewerImageRendererClass {
	return getGanacheImageViewerGanacheImageViewerImageRendererClass()
}

type GanacheImageViewerGanacheImageViewerImageRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerImageRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerImageRendererClass) Alloc() GanacheImageViewerGanacheImageViewerImageRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerImageRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageViewerImageRenderer struct {
	objectivec.Object
}

// GanacheImageViewerGanacheImageViewerImageRendererFromID constructs a [GanacheImageViewerGanacheImageViewerImageRenderer] from an objc.ID.
func GanacheImageViewerGanacheImageViewerImageRendererFromID(id objc.ID) GanacheImageViewerGanacheImageViewerImageRenderer {
	return GanacheImageViewerGanacheImageViewerImageRenderer{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheImageViewerImageRenderer implements IGanacheImageViewerGanacheImageViewerImageRenderer.
var _ IGanacheImageViewerGanacheImageViewerImageRenderer = GanacheImageViewerGanacheImageViewerImageRenderer{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerImageRenderer] class.
type IGanacheImageViewerGanacheImageViewerImageRenderer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerImageRenderer) Autorelease() GanacheImageViewerGanacheImageViewerImageRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerImageRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}
