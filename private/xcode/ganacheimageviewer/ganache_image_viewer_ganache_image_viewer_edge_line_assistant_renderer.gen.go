// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerEdgeLineAssistantRenderer] class.
var (
	_GanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererClass     GanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererClass
	_GanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererClass() GanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererClass {
	_GanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererClass = GanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerEdgeLineAssistantRenderer")}
	})
	return _GanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererClass
}

// GetGanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererClass returns the class object for GanacheImageViewer.GanacheImageViewerEdgeLineAssistantRenderer.
func GetGanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererClass() GanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererClass {
	return getGanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererClass()
}

type GanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererClass) Alloc() GanacheImageViewerGanacheImageViewerEdgeLineAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerEdgeLineAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageViewerEdgeLineAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererFromID constructs a [GanacheImageViewerGanacheImageViewerEdgeLineAssistantRenderer] from an objc.ID.
func GanacheImageViewerGanacheImageViewerEdgeLineAssistantRendererFromID(id objc.ID) GanacheImageViewerGanacheImageViewerEdgeLineAssistantRenderer {
	return GanacheImageViewerGanacheImageViewerEdgeLineAssistantRenderer{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheImageViewerEdgeLineAssistantRenderer implements IGanacheImageViewerGanacheImageViewerEdgeLineAssistantRenderer.
var _ IGanacheImageViewerGanacheImageViewerEdgeLineAssistantRenderer = GanacheImageViewerGanacheImageViewerEdgeLineAssistantRenderer{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerEdgeLineAssistantRenderer] class.
type IGanacheImageViewerGanacheImageViewerEdgeLineAssistantRenderer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerEdgeLineAssistantRenderer) Autorelease() GanacheImageViewerGanacheImageViewerEdgeLineAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerEdgeLineAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}
