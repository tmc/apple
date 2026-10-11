// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerPostGlowAssistantRenderer] class.
var (
	_GanacheImageViewerPostGlowAssistantRendererClass     GanacheImageViewerPostGlowAssistantRendererClass
	_GanacheImageViewerPostGlowAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerPostGlowAssistantRendererClass() GanacheImageViewerPostGlowAssistantRendererClass {
	_GanacheImageViewerPostGlowAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerPostGlowAssistantRendererClass = GanacheImageViewerPostGlowAssistantRendererClass{class: objc.GetClass("_TtC18GanacheImageViewer43GanacheImageViewerPostGlowAssistantRenderer")}
	})
	return _GanacheImageViewerPostGlowAssistantRendererClass
}

// GetGanacheImageViewerPostGlowAssistantRendererClass returns the class object for _TtC18GanacheImageViewer43GanacheImageViewerPostGlowAssistantRenderer.
func GetGanacheImageViewerPostGlowAssistantRendererClass() GanacheImageViewerPostGlowAssistantRendererClass {
	return getGanacheImageViewerPostGlowAssistantRendererClass()
}

type GanacheImageViewerPostGlowAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerPostGlowAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerPostGlowAssistantRendererClass) Alloc() GanacheImageViewerPostGlowAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerPostGlowAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerPostGlowAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerPostGlowAssistantRendererFromID constructs a [GanacheImageViewerPostGlowAssistantRenderer] from an objc.ID.
func GanacheImageViewerPostGlowAssistantRendererFromID(id objc.ID) GanacheImageViewerPostGlowAssistantRenderer {
	return GanacheImageViewerPostGlowAssistantRenderer{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageViewerPostGlowAssistantRenderer struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageViewerPostGlowAssistantRenderer embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageViewerPostGlowAssistantRenderer] class.
type IGanacheImageViewerPostGlowAssistantRenderer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerPostGlowAssistantRenderer) Init() GanacheImageViewerPostGlowAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerPostGlowAssistantRenderer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerPostGlowAssistantRenderer) Autorelease() GanacheImageViewerPostGlowAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerPostGlowAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerPostGlowAssistantRenderer creates a new GanacheImageViewerPostGlowAssistantRenderer instance.
func NewGanacheImageViewerPostGlowAssistantRenderer() GanacheImageViewerPostGlowAssistantRenderer {
	class := getGanacheImageViewerPostGlowAssistantRendererClass()
	rv := objc.SendIfResponds[GanacheImageViewerPostGlowAssistantRenderer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
