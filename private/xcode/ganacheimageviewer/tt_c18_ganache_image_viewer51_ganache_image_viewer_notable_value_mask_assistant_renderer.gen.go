// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerNotableValueMaskAssistantRenderer] class.
var (
	_GanacheImageViewerNotableValueMaskAssistantRendererClass     GanacheImageViewerNotableValueMaskAssistantRendererClass
	_GanacheImageViewerNotableValueMaskAssistantRendererClassOnce sync.Once
)

func getGanacheImageViewerNotableValueMaskAssistantRendererClass() GanacheImageViewerNotableValueMaskAssistantRendererClass {
	_GanacheImageViewerNotableValueMaskAssistantRendererClassOnce.Do(func() {
		_GanacheImageViewerNotableValueMaskAssistantRendererClass = GanacheImageViewerNotableValueMaskAssistantRendererClass{class: objc.GetClass("_TtC18GanacheImageViewer51GanacheImageViewerNotableValueMaskAssistantRenderer")}
	})
	return _GanacheImageViewerNotableValueMaskAssistantRendererClass
}

// GetGanacheImageViewerNotableValueMaskAssistantRendererClass returns the class object for _TtC18GanacheImageViewer51GanacheImageViewerNotableValueMaskAssistantRenderer.
func GetGanacheImageViewerNotableValueMaskAssistantRendererClass() GanacheImageViewerNotableValueMaskAssistantRendererClass {
	return getGanacheImageViewerNotableValueMaskAssistantRendererClass()
}

type GanacheImageViewerNotableValueMaskAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerNotableValueMaskAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerNotableValueMaskAssistantRendererClass) Alloc() GanacheImageViewerNotableValueMaskAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerNotableValueMaskAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerNotableValueMaskAssistantRenderer struct {
	objectivec.Object
}

// GanacheImageViewerNotableValueMaskAssistantRendererFromID constructs a [GanacheImageViewerNotableValueMaskAssistantRenderer] from an objc.ID.
func GanacheImageViewerNotableValueMaskAssistantRendererFromID(id objc.ID) GanacheImageViewerNotableValueMaskAssistantRenderer {
	return GanacheImageViewerNotableValueMaskAssistantRenderer{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageViewerNotableValueMaskAssistantRenderer struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageViewerNotableValueMaskAssistantRenderer embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageViewerNotableValueMaskAssistantRenderer] class.
type IGanacheImageViewerNotableValueMaskAssistantRenderer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerNotableValueMaskAssistantRenderer) Init() GanacheImageViewerNotableValueMaskAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerNotableValueMaskAssistantRenderer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerNotableValueMaskAssistantRenderer) Autorelease() GanacheImageViewerNotableValueMaskAssistantRenderer {
	rv := objc.SendIfResponds[GanacheImageViewerNotableValueMaskAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerNotableValueMaskAssistantRenderer creates a new GanacheImageViewerNotableValueMaskAssistantRenderer instance.
func NewGanacheImageViewerNotableValueMaskAssistantRenderer() GanacheImageViewerNotableValueMaskAssistantRenderer {
	class := getGanacheImageViewerNotableValueMaskAssistantRendererClass()
	rv := objc.SendIfResponds[GanacheImageViewerNotableValueMaskAssistantRenderer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
