// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerEmptyAssistantRenderer] class.
var (
	_GanacheImageViewerGanacheImageViewerEmptyAssistantRendererClass     GanacheImageViewerGanacheImageViewerEmptyAssistantRendererClass
	_GanacheImageViewerGanacheImageViewerEmptyAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerEmptyAssistantRendererClass() GanacheImageViewerGanacheImageViewerEmptyAssistantRendererClass {
	_GanacheImageViewerGanacheImageViewerEmptyAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerEmptyAssistantRendererClass = GanacheImageViewerGanacheImageViewerEmptyAssistantRendererClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerEmptyAssistantRenderer")}
	})
	return _GanacheImageViewerGanacheImageViewerEmptyAssistantRendererClass
}

// GetGanacheImageViewerGanacheImageViewerEmptyAssistantRendererClass returns the class object for GanacheImageViewer.GanacheImageViewerEmptyAssistantRenderer.
func GetGanacheImageViewerGanacheImageViewerEmptyAssistantRendererClass() GanacheImageViewerGanacheImageViewerEmptyAssistantRendererClass {
	return getGanacheImageViewerGanacheImageViewerEmptyAssistantRendererClass()
}

type GanacheImageViewerGanacheImageViewerEmptyAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerEmptyAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerEmptyAssistantRendererClass) Alloc() GanacheImageViewerGanacheImageViewerEmptyAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerEmptyAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageViewerEmptyAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerGanacheImageViewerEmptyAssistantRendererFromID constructs a [GanacheImageViewerGanacheImageViewerEmptyAssistantRenderer] from an objc.ID.
func GanacheImageViewerGanacheImageViewerEmptyAssistantRendererFromID(id objc.ID) GanacheImageViewerGanacheImageViewerEmptyAssistantRenderer {
	return GanacheImageViewerGanacheImageViewerEmptyAssistantRenderer{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheImageViewerEmptyAssistantRenderer implements IGanacheImageViewerGanacheImageViewerEmptyAssistantRenderer.
var _ IGanacheImageViewerGanacheImageViewerEmptyAssistantRenderer = GanacheImageViewerGanacheImageViewerEmptyAssistantRenderer{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerEmptyAssistantRenderer] class.
type IGanacheImageViewerGanacheImageViewerEmptyAssistantRenderer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerEmptyAssistantRenderer) Autorelease() GanacheImageViewerGanacheImageViewerEmptyAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerEmptyAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}
