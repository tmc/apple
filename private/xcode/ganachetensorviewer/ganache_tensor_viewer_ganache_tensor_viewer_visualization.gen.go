// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTensorViewerGanacheTensorViewerVisualization] class.
var (
	_GanacheTensorViewerGanacheTensorViewerVisualizationClass     GanacheTensorViewerGanacheTensorViewerVisualizationClass
	_GanacheTensorViewerGanacheTensorViewerVisualizationClassOnce sync.Once
)

func getGanacheTensorViewerGanacheTensorViewerVisualizationClass() GanacheTensorViewerGanacheTensorViewerVisualizationClass {
	_GanacheTensorViewerGanacheTensorViewerVisualizationClassOnce.Do(func() {
		_GanacheTensorViewerGanacheTensorViewerVisualizationClass = GanacheTensorViewerGanacheTensorViewerVisualizationClass{class: objc.GetClass("GanacheTensorViewer.GanacheTensorViewerVisualization")}
	})
	return _GanacheTensorViewerGanacheTensorViewerVisualizationClass
}

// GetGanacheTensorViewerGanacheTensorViewerVisualizationClass returns the class object for GanacheTensorViewer.GanacheTensorViewerVisualization.
func GetGanacheTensorViewerGanacheTensorViewerVisualizationClass() GanacheTensorViewerGanacheTensorViewerVisualizationClass {
	return getGanacheTensorViewerGanacheTensorViewerVisualizationClass()
}

type GanacheTensorViewerGanacheTensorViewerVisualizationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTensorViewerGanacheTensorViewerVisualizationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTensorViewerGanacheTensorViewerVisualizationClass) Alloc() GanacheTensorViewerGanacheTensorViewerVisualization {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerVisualization](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTensorViewerGanacheTensorViewerVisualization struct {
	objectivec.Object
}

// GanacheTensorViewerGanacheTensorViewerVisualizationFromID constructs a [GanacheTensorViewerGanacheTensorViewerVisualization] from an objc.ID.
func GanacheTensorViewerGanacheTensorViewerVisualizationFromID(id objc.ID) GanacheTensorViewerGanacheTensorViewerVisualization {
	return GanacheTensorViewerGanacheTensorViewerVisualization{objectivec.Object{ID: id}}
}

// Ensure GanacheTensorViewerGanacheTensorViewerVisualization implements IGanacheTensorViewerGanacheTensorViewerVisualization.
var _ IGanacheTensorViewerGanacheTensorViewerVisualization = GanacheTensorViewerGanacheTensorViewerVisualization{}

// An interface definition for the [GanacheTensorViewerGanacheTensorViewerVisualization] class.
type IGanacheTensorViewerGanacheTensorViewerVisualization interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTensorViewerGanacheTensorViewerVisualization) Autorelease() GanacheTensorViewerGanacheTensorViewerVisualization {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerVisualization](g.ID, objc.Sel("autorelease"))
	return rv
}
