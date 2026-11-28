// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerGridAssistantRenderer] class.
var (
	_GanacheImageViewerGanacheImageViewerGridAssistantRendererClass     GanacheImageViewerGanacheImageViewerGridAssistantRendererClass
	_GanacheImageViewerGanacheImageViewerGridAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerGridAssistantRendererClass() GanacheImageViewerGanacheImageViewerGridAssistantRendererClass {
	_GanacheImageViewerGanacheImageViewerGridAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerGridAssistantRendererClass = GanacheImageViewerGanacheImageViewerGridAssistantRendererClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerGridAssistantRenderer")}
	})
	return _GanacheImageViewerGanacheImageViewerGridAssistantRendererClass
}

// GetGanacheImageViewerGanacheImageViewerGridAssistantRendererClass returns the class object for GanacheImageViewer.GanacheImageViewerGridAssistantRenderer.
func GetGanacheImageViewerGanacheImageViewerGridAssistantRendererClass() GanacheImageViewerGanacheImageViewerGridAssistantRendererClass {
	return getGanacheImageViewerGanacheImageViewerGridAssistantRendererClass()
}

type GanacheImageViewerGanacheImageViewerGridAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerGridAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerGridAssistantRendererClass) Alloc() GanacheImageViewerGanacheImageViewerGridAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerGridAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageViewerGridAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerGanacheImageViewerGridAssistantRendererFromID constructs a [GanacheImageViewerGanacheImageViewerGridAssistantRenderer] from an objc.ID.
func GanacheImageViewerGanacheImageViewerGridAssistantRendererFromID(id objc.ID) GanacheImageViewerGanacheImageViewerGridAssistantRenderer {
	return GanacheImageViewerGanacheImageViewerGridAssistantRenderer{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheImageViewerGridAssistantRenderer implements IGanacheImageViewerGanacheImageViewerGridAssistantRenderer.
var _ IGanacheImageViewerGanacheImageViewerGridAssistantRenderer = GanacheImageViewerGanacheImageViewerGridAssistantRenderer{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerGridAssistantRenderer] class.
type IGanacheImageViewerGanacheImageViewerGridAssistantRenderer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerGridAssistantRenderer) Autorelease() GanacheImageViewerGanacheImageViewerGridAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerGridAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}
