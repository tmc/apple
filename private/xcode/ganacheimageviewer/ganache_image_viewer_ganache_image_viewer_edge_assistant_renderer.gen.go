// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerEdgeAssistantRenderer] class.
var (
	_GanacheImageViewerGanacheImageViewerEdgeAssistantRendererClass     GanacheImageViewerGanacheImageViewerEdgeAssistantRendererClass
	_GanacheImageViewerGanacheImageViewerEdgeAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerEdgeAssistantRendererClass() GanacheImageViewerGanacheImageViewerEdgeAssistantRendererClass {
	_GanacheImageViewerGanacheImageViewerEdgeAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerEdgeAssistantRendererClass = GanacheImageViewerGanacheImageViewerEdgeAssistantRendererClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerEdgeAssistantRenderer")}
	})
	return _GanacheImageViewerGanacheImageViewerEdgeAssistantRendererClass
}

// GetGanacheImageViewerGanacheImageViewerEdgeAssistantRendererClass returns the class object for GanacheImageViewer.GanacheImageViewerEdgeAssistantRenderer.
func GetGanacheImageViewerGanacheImageViewerEdgeAssistantRendererClass() GanacheImageViewerGanacheImageViewerEdgeAssistantRendererClass {
	return getGanacheImageViewerGanacheImageViewerEdgeAssistantRendererClass()
}

type GanacheImageViewerGanacheImageViewerEdgeAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerEdgeAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerEdgeAssistantRendererClass) Alloc() GanacheImageViewerGanacheImageViewerEdgeAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerEdgeAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageViewerEdgeAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerGanacheImageViewerEdgeAssistantRendererFromID constructs a [GanacheImageViewerGanacheImageViewerEdgeAssistantRenderer] from an objc.ID.
func GanacheImageViewerGanacheImageViewerEdgeAssistantRendererFromID(id objc.ID) GanacheImageViewerGanacheImageViewerEdgeAssistantRenderer {
	return GanacheImageViewerGanacheImageViewerEdgeAssistantRenderer{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheImageViewerEdgeAssistantRenderer implements IGanacheImageViewerGanacheImageViewerEdgeAssistantRenderer.
var _ IGanacheImageViewerGanacheImageViewerEdgeAssistantRenderer = GanacheImageViewerGanacheImageViewerEdgeAssistantRenderer{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerEdgeAssistantRenderer] class.
type IGanacheImageViewerGanacheImageViewerEdgeAssistantRenderer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerEdgeAssistantRenderer) Autorelease() GanacheImageViewerGanacheImageViewerEdgeAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerEdgeAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}
