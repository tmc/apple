// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerEmptyAssistantRenderer] class.
var (
	_GanacheImageViewerEmptyAssistantRendererClass     GanacheImageViewerEmptyAssistantRendererClass
	_GanacheImageViewerEmptyAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerEmptyAssistantRendererClass() GanacheImageViewerEmptyAssistantRendererClass {
	_GanacheImageViewerEmptyAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerEmptyAssistantRendererClass = GanacheImageViewerEmptyAssistantRendererClass{class: objc.GetClass("_TtC18GanacheImageViewer40GanacheImageViewerEmptyAssistantRenderer")}
	})
	return _GanacheImageViewerEmptyAssistantRendererClass
}

// GetGanacheImageViewerEmptyAssistantRendererClass returns the class object for _TtC18GanacheImageViewer40GanacheImageViewerEmptyAssistantRenderer.
func GetGanacheImageViewerEmptyAssistantRendererClass() GanacheImageViewerEmptyAssistantRendererClass {
	return getGanacheImageViewerEmptyAssistantRendererClass()
}

type GanacheImageViewerEmptyAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerEmptyAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerEmptyAssistantRendererClass) Alloc() GanacheImageViewerEmptyAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerEmptyAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerEmptyAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerEmptyAssistantRendererFromID constructs a [GanacheImageViewerEmptyAssistantRenderer] from an objc.ID.
func GanacheImageViewerEmptyAssistantRendererFromID(id objc.ID) GanacheImageViewerEmptyAssistantRenderer {
	return GanacheImageViewerEmptyAssistantRenderer{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageViewerEmptyAssistantRenderer struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageViewerEmptyAssistantRenderer embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageViewerEmptyAssistantRenderer] class.
type IGanacheImageViewerEmptyAssistantRenderer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerEmptyAssistantRenderer) Init() GanacheImageViewerEmptyAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerEmptyAssistantRenderer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerEmptyAssistantRenderer) Autorelease() GanacheImageViewerEmptyAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerEmptyAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerEmptyAssistantRenderer creates a new GanacheImageViewerEmptyAssistantRenderer instance.
func NewGanacheImageViewerEmptyAssistantRenderer() GanacheImageViewerEmptyAssistantRenderer {
	class := getGanacheImageViewerEmptyAssistantRendererClass()
	rv := objc.SendIfResponds[GanacheImageViewerEmptyAssistantRenderer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
