// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerStencilLineAssistantRenderer] class.
var (
	_GanacheImageViewerStencilLineAssistantRendererClass     GanacheImageViewerStencilLineAssistantRendererClass
	_GanacheImageViewerStencilLineAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerStencilLineAssistantRendererClass() GanacheImageViewerStencilLineAssistantRendererClass {
	_GanacheImageViewerStencilLineAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerStencilLineAssistantRendererClass = GanacheImageViewerStencilLineAssistantRendererClass{class: objc.GetClass("_TtC18GanacheImageViewer46GanacheImageViewerStencilLineAssistantRenderer")}
	})
	return _GanacheImageViewerStencilLineAssistantRendererClass
}

// GetGanacheImageViewerStencilLineAssistantRendererClass returns the class object for _TtC18GanacheImageViewer46GanacheImageViewerStencilLineAssistantRenderer.
func GetGanacheImageViewerStencilLineAssistantRendererClass() GanacheImageViewerStencilLineAssistantRendererClass {
	return getGanacheImageViewerStencilLineAssistantRendererClass()
}

type GanacheImageViewerStencilLineAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerStencilLineAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerStencilLineAssistantRendererClass) Alloc() GanacheImageViewerStencilLineAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerStencilLineAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerStencilLineAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerStencilLineAssistantRendererFromID constructs a [GanacheImageViewerStencilLineAssistantRenderer] from an objc.ID.
func GanacheImageViewerStencilLineAssistantRendererFromID(id objc.ID) GanacheImageViewerStencilLineAssistantRenderer {
	return GanacheImageViewerStencilLineAssistantRenderer{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageViewerStencilLineAssistantRenderer struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageViewerStencilLineAssistantRenderer embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageViewerStencilLineAssistantRenderer] class.
type IGanacheImageViewerStencilLineAssistantRenderer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerStencilLineAssistantRenderer) Init() GanacheImageViewerStencilLineAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerStencilLineAssistantRenderer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerStencilLineAssistantRenderer) Autorelease() GanacheImageViewerStencilLineAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerStencilLineAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerStencilLineAssistantRenderer creates a new GanacheImageViewerStencilLineAssistantRenderer instance.
func NewGanacheImageViewerStencilLineAssistantRenderer() GanacheImageViewerStencilLineAssistantRenderer {
	class := getGanacheImageViewerStencilLineAssistantRendererClass()
	rv := objc.SendIfResponds[GanacheImageViewerStencilLineAssistantRenderer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
