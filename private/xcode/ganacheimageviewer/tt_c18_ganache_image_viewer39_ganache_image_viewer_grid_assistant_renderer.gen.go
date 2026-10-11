// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGridAssistantRenderer] class.
var (
	_GanacheImageViewerGridAssistantRendererClass     GanacheImageViewerGridAssistantRendererClass
	_GanacheImageViewerGridAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerGridAssistantRendererClass() GanacheImageViewerGridAssistantRendererClass {
	_GanacheImageViewerGridAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerGridAssistantRendererClass = GanacheImageViewerGridAssistantRendererClass{class: objc.GetClass("_TtC18GanacheImageViewer39GanacheImageViewerGridAssistantRenderer")}
	})
	return _GanacheImageViewerGridAssistantRendererClass
}

// GetGanacheImageViewerGridAssistantRendererClass returns the class object for _TtC18GanacheImageViewer39GanacheImageViewerGridAssistantRenderer.
func GetGanacheImageViewerGridAssistantRendererClass() GanacheImageViewerGridAssistantRendererClass {
	return getGanacheImageViewerGridAssistantRendererClass()
}

type GanacheImageViewerGridAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGridAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGridAssistantRendererClass) Alloc() GanacheImageViewerGridAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGridAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGridAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerGridAssistantRendererFromID constructs a [GanacheImageViewerGridAssistantRenderer] from an objc.ID.
func GanacheImageViewerGridAssistantRendererFromID(id objc.ID) GanacheImageViewerGridAssistantRenderer {
	return GanacheImageViewerGridAssistantRenderer{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageViewerGridAssistantRenderer struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageViewerGridAssistantRenderer embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageViewerGridAssistantRenderer] class.
type IGanacheImageViewerGridAssistantRenderer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerGridAssistantRenderer) Init() GanacheImageViewerGridAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGridAssistantRenderer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGridAssistantRenderer) Autorelease() GanacheImageViewerGridAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGridAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerGridAssistantRenderer creates a new GanacheImageViewerGridAssistantRenderer instance.
func NewGanacheImageViewerGridAssistantRenderer() GanacheImageViewerGridAssistantRenderer {
	class := getGanacheImageViewerGridAssistantRendererClass()
	rv := objc.SendIfResponds[GanacheImageViewerGridAssistantRenderer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
