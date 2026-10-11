// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerStencilAssistantRenderer] class.
var (
	_GanacheImageViewerStencilAssistantRendererClass     GanacheImageViewerStencilAssistantRendererClass
	_GanacheImageViewerStencilAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerStencilAssistantRendererClass() GanacheImageViewerStencilAssistantRendererClass {
	_GanacheImageViewerStencilAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerStencilAssistantRendererClass = GanacheImageViewerStencilAssistantRendererClass{class: objc.GetClass("_TtC18GanacheImageViewer42GanacheImageViewerStencilAssistantRenderer")}
	})
	return _GanacheImageViewerStencilAssistantRendererClass
}

// GetGanacheImageViewerStencilAssistantRendererClass returns the class object for _TtC18GanacheImageViewer42GanacheImageViewerStencilAssistantRenderer.
func GetGanacheImageViewerStencilAssistantRendererClass() GanacheImageViewerStencilAssistantRendererClass {
	return getGanacheImageViewerStencilAssistantRendererClass()
}

type GanacheImageViewerStencilAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerStencilAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerStencilAssistantRendererClass) Alloc() GanacheImageViewerStencilAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerStencilAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerStencilAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerStencilAssistantRendererFromID constructs a [GanacheImageViewerStencilAssistantRenderer] from an objc.ID.
func GanacheImageViewerStencilAssistantRendererFromID(id objc.ID) GanacheImageViewerStencilAssistantRenderer {
	return GanacheImageViewerStencilAssistantRenderer{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageViewerStencilAssistantRenderer struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageViewerStencilAssistantRenderer embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageViewerStencilAssistantRenderer] class.
type IGanacheImageViewerStencilAssistantRenderer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerStencilAssistantRenderer) Init() GanacheImageViewerStencilAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerStencilAssistantRenderer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerStencilAssistantRenderer) Autorelease() GanacheImageViewerStencilAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerStencilAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerStencilAssistantRenderer creates a new GanacheImageViewerStencilAssistantRenderer instance.
func NewGanacheImageViewerStencilAssistantRenderer() GanacheImageViewerStencilAssistantRenderer {
	class := getGanacheImageViewerStencilAssistantRendererClass()
	rv := objc.SendIfResponds[GanacheImageViewerStencilAssistantRenderer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
