// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerHistogram] class.
var (
	_GanacheImageViewerHistogramClass     GanacheImageViewerHistogramClass
	_GanacheImageViewerHistogramClassOnce sync.Once
)

func getGanacheImageViewerHistogramClass() GanacheImageViewerHistogramClass {
	_GanacheImageViewerHistogramClassOnce.Do(func() {
		_GanacheImageViewerHistogramClass = GanacheImageViewerHistogramClass{class: objc.GetClass("_TtC18GanacheImageViewer27GanacheImageViewerHistogram")}
	})
	return _GanacheImageViewerHistogramClass
}

// GetGanacheImageViewerHistogramClass returns the class object for _TtC18GanacheImageViewer27GanacheImageViewerHistogram.
func GetGanacheImageViewerHistogramClass() GanacheImageViewerHistogramClass {
	return getGanacheImageViewerHistogramClass()
}

type GanacheImageViewerHistogramClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerHistogramClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerHistogramClass) Alloc() GanacheImageViewerHistogram {
	rv := objc.SendIfResponds[GanacheImageViewerHistogram](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerHistogram struct {
	objectivec.Object
}

// GanacheImageViewerHistogramFromID constructs a [GanacheImageViewerHistogram] from an objc.ID.
func GanacheImageViewerHistogramFromID(id objc.ID) GanacheImageViewerHistogram {
	return GanacheImageViewerHistogram{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerHistogram implements IGanacheImageViewerHistogram.
var _ IGanacheImageViewerHistogram = GanacheImageViewerHistogram{}

// An interface definition for the [GanacheImageViewerHistogram] class.
type IGanacheImageViewerHistogram interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerHistogram) Init() GanacheImageViewerHistogram {
	rv := objc.SendIfResponds[GanacheImageViewerHistogram](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerHistogram) Autorelease() GanacheImageViewerHistogram {
	rv := objc.SendIfResponds[GanacheImageViewerHistogram](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerHistogram creates a new GanacheImageViewerHistogram instance.
func NewGanacheImageViewerHistogram() GanacheImageViewerHistogram {
	class := getGanacheImageViewerHistogramClass()
	rv := objc.SendIfResponds[GanacheImageViewerHistogram](objc.ID(class.class), objc.Sel("new"))
	return rv
}
