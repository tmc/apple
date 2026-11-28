// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerPostGlowAssistantRenderer] class.
var (
	_GanacheImageViewerGanacheImageViewerPostGlowAssistantRendererClass     GanacheImageViewerGanacheImageViewerPostGlowAssistantRendererClass
	_GanacheImageViewerGanacheImageViewerPostGlowAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerPostGlowAssistantRendererClass() GanacheImageViewerGanacheImageViewerPostGlowAssistantRendererClass {
	_GanacheImageViewerGanacheImageViewerPostGlowAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerPostGlowAssistantRendererClass = GanacheImageViewerGanacheImageViewerPostGlowAssistantRendererClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerPostGlowAssistantRenderer")}
	})
	return _GanacheImageViewerGanacheImageViewerPostGlowAssistantRendererClass
}

// GetGanacheImageViewerGanacheImageViewerPostGlowAssistantRendererClass returns the class object for GanacheImageViewer.GanacheImageViewerPostGlowAssistantRenderer.
func GetGanacheImageViewerGanacheImageViewerPostGlowAssistantRendererClass() GanacheImageViewerGanacheImageViewerPostGlowAssistantRendererClass {
	return getGanacheImageViewerGanacheImageViewerPostGlowAssistantRendererClass()
}

type GanacheImageViewerGanacheImageViewerPostGlowAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerPostGlowAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerPostGlowAssistantRendererClass) Alloc() GanacheImageViewerGanacheImageViewerPostGlowAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerPostGlowAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageViewerPostGlowAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerGanacheImageViewerPostGlowAssistantRendererFromID constructs a [GanacheImageViewerGanacheImageViewerPostGlowAssistantRenderer] from an objc.ID.
func GanacheImageViewerGanacheImageViewerPostGlowAssistantRendererFromID(id objc.ID) GanacheImageViewerGanacheImageViewerPostGlowAssistantRenderer {
	return GanacheImageViewerGanacheImageViewerPostGlowAssistantRenderer{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheImageViewerPostGlowAssistantRenderer implements IGanacheImageViewerGanacheImageViewerPostGlowAssistantRenderer.
var _ IGanacheImageViewerGanacheImageViewerPostGlowAssistantRenderer = GanacheImageViewerGanacheImageViewerPostGlowAssistantRenderer{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerPostGlowAssistantRenderer] class.
type IGanacheImageViewerGanacheImageViewerPostGlowAssistantRenderer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerPostGlowAssistantRenderer) Autorelease() GanacheImageViewerGanacheImageViewerPostGlowAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerPostGlowAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}
