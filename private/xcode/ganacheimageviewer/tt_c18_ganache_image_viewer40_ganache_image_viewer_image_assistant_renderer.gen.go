// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerImageAssistantRenderer] class.
var (
	_GanacheImageViewerImageAssistantRendererClass     GanacheImageViewerImageAssistantRendererClass
	_GanacheImageViewerImageAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerImageAssistantRendererClass() GanacheImageViewerImageAssistantRendererClass {
	_GanacheImageViewerImageAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerImageAssistantRendererClass = GanacheImageViewerImageAssistantRendererClass{class: objc.GetClass("_TtC18GanacheImageViewer40GanacheImageViewerImageAssistantRenderer")}
	})
	return _GanacheImageViewerImageAssistantRendererClass
}

// GetGanacheImageViewerImageAssistantRendererClass returns the class object for _TtC18GanacheImageViewer40GanacheImageViewerImageAssistantRenderer.
func GetGanacheImageViewerImageAssistantRendererClass() GanacheImageViewerImageAssistantRendererClass {
	return getGanacheImageViewerImageAssistantRendererClass()
}

type GanacheImageViewerImageAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerImageAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerImageAssistantRendererClass) Alloc() GanacheImageViewerImageAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerImageAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerImageAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerImageAssistantRendererFromID constructs a [GanacheImageViewerImageAssistantRenderer] from an objc.ID.
func GanacheImageViewerImageAssistantRendererFromID(id objc.ID) GanacheImageViewerImageAssistantRenderer {
	return GanacheImageViewerImageAssistantRenderer{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageViewerImageAssistantRenderer struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageViewerImageAssistantRenderer embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageViewerImageAssistantRenderer] class.
type IGanacheImageViewerImageAssistantRenderer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerImageAssistantRenderer) Init() GanacheImageViewerImageAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerImageAssistantRenderer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerImageAssistantRenderer) Autorelease() GanacheImageViewerImageAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerImageAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerImageAssistantRenderer creates a new GanacheImageViewerImageAssistantRenderer instance.
func NewGanacheImageViewerImageAssistantRenderer() GanacheImageViewerImageAssistantRenderer {
	class := getGanacheImageViewerImageAssistantRendererClass()
	rv := objc.SendIfResponds[GanacheImageViewerImageAssistantRenderer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
