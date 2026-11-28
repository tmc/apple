// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerStencilAssistantRenderer] class.
var (
	_GanacheImageViewerGanacheImageViewerStencilAssistantRendererClass     GanacheImageViewerGanacheImageViewerStencilAssistantRendererClass
	_GanacheImageViewerGanacheImageViewerStencilAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerStencilAssistantRendererClass() GanacheImageViewerGanacheImageViewerStencilAssistantRendererClass {
	_GanacheImageViewerGanacheImageViewerStencilAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerStencilAssistantRendererClass = GanacheImageViewerGanacheImageViewerStencilAssistantRendererClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerStencilAssistantRenderer")}
	})
	return _GanacheImageViewerGanacheImageViewerStencilAssistantRendererClass
}

// GetGanacheImageViewerGanacheImageViewerStencilAssistantRendererClass returns the class object for GanacheImageViewer.GanacheImageViewerStencilAssistantRenderer.
func GetGanacheImageViewerGanacheImageViewerStencilAssistantRendererClass() GanacheImageViewerGanacheImageViewerStencilAssistantRendererClass {
	return getGanacheImageViewerGanacheImageViewerStencilAssistantRendererClass()
}

type GanacheImageViewerGanacheImageViewerStencilAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerStencilAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerStencilAssistantRendererClass) Alloc() GanacheImageViewerGanacheImageViewerStencilAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerStencilAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageViewerStencilAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerGanacheImageViewerStencilAssistantRendererFromID constructs a [GanacheImageViewerGanacheImageViewerStencilAssistantRenderer] from an objc.ID.
func GanacheImageViewerGanacheImageViewerStencilAssistantRendererFromID(id objc.ID) GanacheImageViewerGanacheImageViewerStencilAssistantRenderer {
	return GanacheImageViewerGanacheImageViewerStencilAssistantRenderer{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheImageViewerStencilAssistantRenderer implements IGanacheImageViewerGanacheImageViewerStencilAssistantRenderer.
var _ IGanacheImageViewerGanacheImageViewerStencilAssistantRenderer = GanacheImageViewerGanacheImageViewerStencilAssistantRenderer{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerStencilAssistantRenderer] class.
type IGanacheImageViewerGanacheImageViewerStencilAssistantRenderer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerStencilAssistantRenderer) Autorelease() GanacheImageViewerGanacheImageViewerStencilAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerStencilAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}
