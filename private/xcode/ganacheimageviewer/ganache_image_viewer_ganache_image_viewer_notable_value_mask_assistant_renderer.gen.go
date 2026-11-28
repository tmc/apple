// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRenderer] class.
var (
	_GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererClass     GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererClass
	_GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererClass() GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererClass {
	_GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererClass = GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerNotableValueMaskAssistantRenderer")}
	})
	return _GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererClass
}

// GetGanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererClass returns the class object for GanacheImageViewer.GanacheImageViewerNotableValueMaskAssistantRenderer.
func GetGanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererClass() GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererClass {
	return getGanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererClass()
}

type GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererClass) Alloc() GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererFromID constructs a [GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRenderer] from an objc.ID.
func GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRendererFromID(id objc.ID) GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRenderer {
	return GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRenderer{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRenderer implements IGanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRenderer.
var _ IGanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRenderer = GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRenderer{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRenderer] class.
type IGanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRenderer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRenderer) Autorelease() GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerNotableValueMaskAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}
