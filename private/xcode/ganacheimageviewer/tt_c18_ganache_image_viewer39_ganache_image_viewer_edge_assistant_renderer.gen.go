// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerEdgeAssistantRenderer] class.
var (
	_GanacheImageViewerEdgeAssistantRendererClass     GanacheImageViewerEdgeAssistantRendererClass
	_GanacheImageViewerEdgeAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerEdgeAssistantRendererClass() GanacheImageViewerEdgeAssistantRendererClass {
	_GanacheImageViewerEdgeAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerEdgeAssistantRendererClass = GanacheImageViewerEdgeAssistantRendererClass{class: objc.GetClass("_TtC18GanacheImageViewer39GanacheImageViewerEdgeAssistantRenderer")}
	})
	return _GanacheImageViewerEdgeAssistantRendererClass
}

// GetGanacheImageViewerEdgeAssistantRendererClass returns the class object for _TtC18GanacheImageViewer39GanacheImageViewerEdgeAssistantRenderer.
func GetGanacheImageViewerEdgeAssistantRendererClass() GanacheImageViewerEdgeAssistantRendererClass {
	return getGanacheImageViewerEdgeAssistantRendererClass()
}

type GanacheImageViewerEdgeAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerEdgeAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerEdgeAssistantRendererClass) Alloc() GanacheImageViewerEdgeAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerEdgeAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerEdgeAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerEdgeAssistantRendererFromID constructs a [GanacheImageViewerEdgeAssistantRenderer] from an objc.ID.
func GanacheImageViewerEdgeAssistantRendererFromID(id objc.ID) GanacheImageViewerEdgeAssistantRenderer {
	return GanacheImageViewerEdgeAssistantRenderer{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageViewerEdgeAssistantRenderer struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageViewerEdgeAssistantRenderer embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageViewerEdgeAssistantRenderer] class.
type IGanacheImageViewerEdgeAssistantRenderer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerEdgeAssistantRenderer) Init() GanacheImageViewerEdgeAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerEdgeAssistantRenderer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerEdgeAssistantRenderer) Autorelease() GanacheImageViewerEdgeAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerEdgeAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerEdgeAssistantRenderer creates a new GanacheImageViewerEdgeAssistantRenderer instance.
func NewGanacheImageViewerEdgeAssistantRenderer() GanacheImageViewerEdgeAssistantRenderer {
	class := getGanacheImageViewerEdgeAssistantRendererClass()
	rv := objc.SendIfResponds[GanacheImageViewerEdgeAssistantRenderer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
