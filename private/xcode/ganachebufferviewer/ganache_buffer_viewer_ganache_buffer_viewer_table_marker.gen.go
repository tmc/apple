// Code generated from Apple documentation for ganachebufferviewer. DO NOT EDIT.

package ganachebufferviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheBufferViewerGanacheBufferViewerTableMarker] class.
var (
	_GanacheBufferViewerGanacheBufferViewerTableMarkerClass     GanacheBufferViewerGanacheBufferViewerTableMarkerClass
	_GanacheBufferViewerGanacheBufferViewerTableMarkerClassOnce sync.Once
)

func getGanacheBufferViewerGanacheBufferViewerTableMarkerClass() GanacheBufferViewerGanacheBufferViewerTableMarkerClass {
	_GanacheBufferViewerGanacheBufferViewerTableMarkerClassOnce.Do(func() {
		_GanacheBufferViewerGanacheBufferViewerTableMarkerClass = GanacheBufferViewerGanacheBufferViewerTableMarkerClass{class: objc.GetClass("GanacheBufferViewer.GanacheBufferViewerTableMarker")}
	})
	return _GanacheBufferViewerGanacheBufferViewerTableMarkerClass
}

// GetGanacheBufferViewerGanacheBufferViewerTableMarkerClass returns the class object for GanacheBufferViewer.GanacheBufferViewerTableMarker.
func GetGanacheBufferViewerGanacheBufferViewerTableMarkerClass() GanacheBufferViewerGanacheBufferViewerTableMarkerClass {
	return getGanacheBufferViewerGanacheBufferViewerTableMarkerClass()
}

type GanacheBufferViewerGanacheBufferViewerTableMarkerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheBufferViewerGanacheBufferViewerTableMarkerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheBufferViewerGanacheBufferViewerTableMarkerClass) Alloc() GanacheBufferViewerGanacheBufferViewerTableMarker {
	rv := objc.SendIfResponds[GanacheBufferViewerGanacheBufferViewerTableMarker](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheBufferViewerGanacheBufferViewerTableMarker struct {
	objectivec.Object
}

// GanacheBufferViewerGanacheBufferViewerTableMarkerFromID constructs a [GanacheBufferViewerGanacheBufferViewerTableMarker] from an objc.ID.
func GanacheBufferViewerGanacheBufferViewerTableMarkerFromID(id objc.ID) GanacheBufferViewerGanacheBufferViewerTableMarker {
	return GanacheBufferViewerGanacheBufferViewerTableMarker{objectivec.Object{ID: id}}
}

// Ensure GanacheBufferViewerGanacheBufferViewerTableMarker implements IGanacheBufferViewerGanacheBufferViewerTableMarker.
var _ IGanacheBufferViewerGanacheBufferViewerTableMarker = GanacheBufferViewerGanacheBufferViewerTableMarker{}

// An interface definition for the [GanacheBufferViewerGanacheBufferViewerTableMarker] class.
type IGanacheBufferViewerGanacheBufferViewerTableMarker interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheBufferViewerGanacheBufferViewerTableMarker) Autorelease() GanacheBufferViewerGanacheBufferViewerTableMarker {
	rv := objc.SendIfResponds[GanacheBufferViewerGanacheBufferViewerTableMarker](g.ID, objc.Sel("autorelease"))
	return rv
}
