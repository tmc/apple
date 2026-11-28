// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerStencilLineAssistantRenderer] class.
var (
	_GanacheImageViewerGanacheImageViewerStencilLineAssistantRendererClass     GanacheImageViewerGanacheImageViewerStencilLineAssistantRendererClass
	_GanacheImageViewerGanacheImageViewerStencilLineAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerStencilLineAssistantRendererClass() GanacheImageViewerGanacheImageViewerStencilLineAssistantRendererClass {
	_GanacheImageViewerGanacheImageViewerStencilLineAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerStencilLineAssistantRendererClass = GanacheImageViewerGanacheImageViewerStencilLineAssistantRendererClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerStencilLineAssistantRenderer")}
	})
	return _GanacheImageViewerGanacheImageViewerStencilLineAssistantRendererClass
}

// GetGanacheImageViewerGanacheImageViewerStencilLineAssistantRendererClass returns the class object for GanacheImageViewer.GanacheImageViewerStencilLineAssistantRenderer.
func GetGanacheImageViewerGanacheImageViewerStencilLineAssistantRendererClass() GanacheImageViewerGanacheImageViewerStencilLineAssistantRendererClass {
	return getGanacheImageViewerGanacheImageViewerStencilLineAssistantRendererClass()
}

type GanacheImageViewerGanacheImageViewerStencilLineAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerStencilLineAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerStencilLineAssistantRendererClass) Alloc() GanacheImageViewerGanacheImageViewerStencilLineAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerStencilLineAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageViewerStencilLineAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerGanacheImageViewerStencilLineAssistantRendererFromID constructs a [GanacheImageViewerGanacheImageViewerStencilLineAssistantRenderer] from an objc.ID.
func GanacheImageViewerGanacheImageViewerStencilLineAssistantRendererFromID(id objc.ID) GanacheImageViewerGanacheImageViewerStencilLineAssistantRenderer {
	return GanacheImageViewerGanacheImageViewerStencilLineAssistantRenderer{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheImageViewerStencilLineAssistantRenderer implements IGanacheImageViewerGanacheImageViewerStencilLineAssistantRenderer.
var _ IGanacheImageViewerGanacheImageViewerStencilLineAssistantRenderer = GanacheImageViewerGanacheImageViewerStencilLineAssistantRenderer{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerStencilLineAssistantRenderer] class.
type IGanacheImageViewerGanacheImageViewerStencilLineAssistantRenderer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerStencilLineAssistantRenderer) Autorelease() GanacheImageViewerGanacheImageViewerStencilLineAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerStencilLineAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}
