// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerEdgeLineAssistantRenderer] class.
var (
	_GanacheImageViewerEdgeLineAssistantRendererClass     GanacheImageViewerEdgeLineAssistantRendererClass
	_GanacheImageViewerEdgeLineAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerEdgeLineAssistantRendererClass() GanacheImageViewerEdgeLineAssistantRendererClass {
	_GanacheImageViewerEdgeLineAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerEdgeLineAssistantRendererClass = GanacheImageViewerEdgeLineAssistantRendererClass{class: objc.GetClass("_TtC18GanacheImageViewer43GanacheImageViewerEdgeLineAssistantRenderer")}
	})
	return _GanacheImageViewerEdgeLineAssistantRendererClass
}

// GetGanacheImageViewerEdgeLineAssistantRendererClass returns the class object for _TtC18GanacheImageViewer43GanacheImageViewerEdgeLineAssistantRenderer.
func GetGanacheImageViewerEdgeLineAssistantRendererClass() GanacheImageViewerEdgeLineAssistantRendererClass {
	return getGanacheImageViewerEdgeLineAssistantRendererClass()
}

type GanacheImageViewerEdgeLineAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerEdgeLineAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerEdgeLineAssistantRendererClass) Alloc() GanacheImageViewerEdgeLineAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerEdgeLineAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerEdgeLineAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerEdgeLineAssistantRendererFromID constructs a [GanacheImageViewerEdgeLineAssistantRenderer] from an objc.ID.
func GanacheImageViewerEdgeLineAssistantRendererFromID(id objc.ID) GanacheImageViewerEdgeLineAssistantRenderer {
	return GanacheImageViewerEdgeLineAssistantRenderer{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageViewerEdgeLineAssistantRenderer struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageViewerEdgeLineAssistantRenderer embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageViewerEdgeLineAssistantRenderer] class.
type IGanacheImageViewerEdgeLineAssistantRenderer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerEdgeLineAssistantRenderer) Init() GanacheImageViewerEdgeLineAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerEdgeLineAssistantRenderer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerEdgeLineAssistantRenderer) Autorelease() GanacheImageViewerEdgeLineAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerEdgeLineAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerEdgeLineAssistantRenderer creates a new GanacheImageViewerEdgeLineAssistantRenderer instance.
func NewGanacheImageViewerEdgeLineAssistantRenderer() GanacheImageViewerEdgeLineAssistantRenderer {
	class := getGanacheImageViewerEdgeLineAssistantRendererClass()
	rv := objc.SendIfResponds[GanacheImageViewerEdgeLineAssistantRenderer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
