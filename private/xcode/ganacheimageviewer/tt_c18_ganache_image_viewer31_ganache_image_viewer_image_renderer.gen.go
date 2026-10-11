// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerImageRenderer] class.
var (
	_GanacheImageViewerImageRendererClass     GanacheImageViewerImageRendererClass
	_GanacheImageViewerImageRendererClassOnce sync.Once
)

func getGanacheImageViewerImageRendererClass() GanacheImageViewerImageRendererClass {
	_GanacheImageViewerImageRendererClassOnce.Do(func() {
		_GanacheImageViewerImageRendererClass = GanacheImageViewerImageRendererClass{class: objc.GetClass("_TtC18GanacheImageViewer31GanacheImageViewerImageRenderer")}
	})
	return _GanacheImageViewerImageRendererClass
}

// GetGanacheImageViewerImageRendererClass returns the class object for _TtC18GanacheImageViewer31GanacheImageViewerImageRenderer.
func GetGanacheImageViewerImageRendererClass() GanacheImageViewerImageRendererClass {
	return getGanacheImageViewerImageRendererClass()
}

type GanacheImageViewerImageRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerImageRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerImageRendererClass) Alloc() GanacheImageViewerImageRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerImageRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerImageRenderer struct {
	objectivec.Object
}

// GanacheImageViewerImageRendererFromID constructs a [GanacheImageViewerImageRenderer] from an objc.ID.
func GanacheImageViewerImageRendererFromID(id objc.ID) GanacheImageViewerImageRenderer {
	return GanacheImageViewerImageRenderer{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageViewerImageRenderer struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageViewerImageRenderer embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageViewerImageRenderer] class.
type IGanacheImageViewerImageRenderer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerImageRenderer) Init() GanacheImageViewerImageRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerImageRenderer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerImageRenderer) Autorelease() GanacheImageViewerImageRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerImageRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerImageRenderer creates a new GanacheImageViewerImageRenderer instance.
func NewGanacheImageViewerImageRenderer() GanacheImageViewerImageRenderer {
	class := getGanacheImageViewerImageRendererClass()
	rv := objc.SendIfResponds[GanacheImageViewerImageRenderer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
