// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerImageAssistantRenderer] class.
var (
	_GanacheImageViewerGanacheImageViewerImageAssistantRendererClass     GanacheImageViewerGanacheImageViewerImageAssistantRendererClass
	_GanacheImageViewerGanacheImageViewerImageAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerImageAssistantRendererClass() GanacheImageViewerGanacheImageViewerImageAssistantRendererClass {
	_GanacheImageViewerGanacheImageViewerImageAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerImageAssistantRendererClass = GanacheImageViewerGanacheImageViewerImageAssistantRendererClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerImageAssistantRenderer")}
	})
	return _GanacheImageViewerGanacheImageViewerImageAssistantRendererClass
}

// GetGanacheImageViewerGanacheImageViewerImageAssistantRendererClass returns the class object for GanacheImageViewer.GanacheImageViewerImageAssistantRenderer.
func GetGanacheImageViewerGanacheImageViewerImageAssistantRendererClass() GanacheImageViewerGanacheImageViewerImageAssistantRendererClass {
	return getGanacheImageViewerGanacheImageViewerImageAssistantRendererClass()
}

type GanacheImageViewerGanacheImageViewerImageAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerImageAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerImageAssistantRendererClass) Alloc() GanacheImageViewerGanacheImageViewerImageAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerImageAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageViewerImageAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerGanacheImageViewerImageAssistantRendererFromID constructs a [GanacheImageViewerGanacheImageViewerImageAssistantRenderer] from an objc.ID.
func GanacheImageViewerGanacheImageViewerImageAssistantRendererFromID(id objc.ID) GanacheImageViewerGanacheImageViewerImageAssistantRenderer {
	return GanacheImageViewerGanacheImageViewerImageAssistantRenderer{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheImageViewerImageAssistantRenderer implements IGanacheImageViewerGanacheImageViewerImageAssistantRenderer.
var _ IGanacheImageViewerGanacheImageViewerImageAssistantRenderer = GanacheImageViewerGanacheImageViewerImageAssistantRenderer{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerImageAssistantRenderer] class.
type IGanacheImageViewerGanacheImageViewerImageAssistantRenderer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerImageAssistantRenderer) Autorelease() GanacheImageViewerGanacheImageViewerImageAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerImageAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}
