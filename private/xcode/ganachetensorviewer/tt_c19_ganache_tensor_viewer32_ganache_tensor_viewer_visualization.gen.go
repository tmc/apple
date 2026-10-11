// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTensorViewerVisualization] class.
var (
	_GanacheTensorViewerVisualizationClass     GanacheTensorViewerVisualizationClass
	_GanacheTensorViewerVisualizationClassOnce sync.Once
)

func getGanacheTensorViewerVisualizationClass() GanacheTensorViewerVisualizationClass {
	_GanacheTensorViewerVisualizationClassOnce.Do(func() {
		_GanacheTensorViewerVisualizationClass = GanacheTensorViewerVisualizationClass{class: objc.GetClass("_TtC19GanacheTensorViewer32GanacheTensorViewerVisualization")}
	})
	return _GanacheTensorViewerVisualizationClass
}

// GetGanacheTensorViewerVisualizationClass returns the class object for _TtC19GanacheTensorViewer32GanacheTensorViewerVisualization.
func GetGanacheTensorViewerVisualizationClass() GanacheTensorViewerVisualizationClass {
	return getGanacheTensorViewerVisualizationClass()
}

type GanacheTensorViewerVisualizationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTensorViewerVisualizationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTensorViewerVisualizationClass) Alloc() GanacheTensorViewerVisualization {
	rv := objc.SendIfResponds[GanacheTensorViewerVisualization](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTensorViewerVisualization struct {
	objectivec.Object
}

// GanacheTensorViewerVisualizationFromID constructs a [GanacheTensorViewerVisualization] from an objc.ID.
func GanacheTensorViewerVisualizationFromID(id objc.ID) GanacheTensorViewerVisualization {
	return GanacheTensorViewerVisualization{objectivec.Object{ID: id}}
}

// NOTE: GanacheTensorViewerVisualization struct embeds objectivec.Object (parent type unavailable) but
// IGanacheTensorViewerVisualization embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheTensorViewerVisualization] class.
type IGanacheTensorViewerVisualization interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheTensorViewerVisualization) Init() GanacheTensorViewerVisualization {
	rv := objc.SendIfResponds[GanacheTensorViewerVisualization](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTensorViewerVisualization) Autorelease() GanacheTensorViewerVisualization {
	rv := objc.SendIfResponds[GanacheTensorViewerVisualization](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTensorViewerVisualization creates a new GanacheTensorViewerVisualization instance.
func NewGanacheTensorViewerVisualization() GanacheTensorViewerVisualization {
	class := getGanacheTensorViewerVisualizationClass()
	rv := objc.SendIfResponds[GanacheTensorViewerVisualization](objc.ID(class.class), objc.Sel("new"))
	return rv
}
