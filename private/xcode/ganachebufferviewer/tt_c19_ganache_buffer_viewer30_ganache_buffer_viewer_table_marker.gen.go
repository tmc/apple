// Code generated from Apple documentation for ganachebufferviewer. DO NOT EDIT.

package ganachebufferviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheBufferViewerTableMarker] class.
var (
	_GanacheBufferViewerTableMarkerClass     GanacheBufferViewerTableMarkerClass
	_GanacheBufferViewerTableMarkerClassOnce sync.Once
)

func getGanacheBufferViewerTableMarkerClass() GanacheBufferViewerTableMarkerClass {
	_GanacheBufferViewerTableMarkerClassOnce.Do(func() {
		_GanacheBufferViewerTableMarkerClass = GanacheBufferViewerTableMarkerClass{class: objc.GetClass("_TtC19GanacheBufferViewer30GanacheBufferViewerTableMarker")}
	})
	return _GanacheBufferViewerTableMarkerClass
}

// GetGanacheBufferViewerTableMarkerClass returns the class object for _TtC19GanacheBufferViewer30GanacheBufferViewerTableMarker.
func GetGanacheBufferViewerTableMarkerClass() GanacheBufferViewerTableMarkerClass {
	return getGanacheBufferViewerTableMarkerClass()
}

type GanacheBufferViewerTableMarkerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheBufferViewerTableMarkerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheBufferViewerTableMarkerClass) Alloc() GanacheBufferViewerTableMarker {
	rv := objc.SendIfResponds[GanacheBufferViewerTableMarker](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheBufferViewerTableMarker struct {
	objectivec.Object
}

// GanacheBufferViewerTableMarkerFromID constructs a [GanacheBufferViewerTableMarker] from an objc.ID.
func GanacheBufferViewerTableMarkerFromID(id objc.ID) GanacheBufferViewerTableMarker {
	return GanacheBufferViewerTableMarker{objectivec.Object{ID: id}}
}

// NOTE: GanacheBufferViewerTableMarker struct embeds objectivec.Object (parent type unavailable) but
// IGanacheBufferViewerTableMarker embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheBufferViewerTableMarker] class.
type IGanacheBufferViewerTableMarker interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheBufferViewerTableMarker) Init() GanacheBufferViewerTableMarker {
	rv := objc.SendIfResponds[GanacheBufferViewerTableMarker](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheBufferViewerTableMarker) Autorelease() GanacheBufferViewerTableMarker {
	rv := objc.SendIfResponds[GanacheBufferViewerTableMarker](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheBufferViewerTableMarker creates a new GanacheBufferViewerTableMarker instance.
func NewGanacheBufferViewerTableMarker() GanacheBufferViewerTableMarker {
	class := getGanacheBufferViewerTableMarkerClass()
	rv := objc.SendIfResponds[GanacheBufferViewerTableMarker](objc.ID(class.class), objc.Sel("new"))
	return rv
}
