// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerHistogram] class.
var (
	_GanacheImageViewerGanacheImageViewerHistogramClass     GanacheImageViewerGanacheImageViewerHistogramClass
	_GanacheImageViewerGanacheImageViewerHistogramClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerHistogramClass() GanacheImageViewerGanacheImageViewerHistogramClass {
	_GanacheImageViewerGanacheImageViewerHistogramClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerHistogramClass = GanacheImageViewerGanacheImageViewerHistogramClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerHistogram")}
	})
	return _GanacheImageViewerGanacheImageViewerHistogramClass
}

// GetGanacheImageViewerGanacheImageViewerHistogramClass returns the class object for GanacheImageViewer.GanacheImageViewerHistogram.
func GetGanacheImageViewerGanacheImageViewerHistogramClass() GanacheImageViewerGanacheImageViewerHistogramClass {
	return getGanacheImageViewerGanacheImageViewerHistogramClass()
}

type GanacheImageViewerGanacheImageViewerHistogramClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerHistogramClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerHistogramClass) Alloc() GanacheImageViewerGanacheImageViewerHistogram {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerHistogram](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageViewerHistogram struct {
	objectivec.Object
}

// GanacheImageViewerGanacheImageViewerHistogramFromID constructs a [GanacheImageViewerGanacheImageViewerHistogram] from an objc.ID.
func GanacheImageViewerGanacheImageViewerHistogramFromID(id objc.ID) GanacheImageViewerGanacheImageViewerHistogram {
	return GanacheImageViewerGanacheImageViewerHistogram{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheImageViewerHistogram implements IGanacheImageViewerGanacheImageViewerHistogram.
var _ IGanacheImageViewerGanacheImageViewerHistogram = GanacheImageViewerGanacheImageViewerHistogram{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerHistogram] class.
type IGanacheImageViewerGanacheImageViewerHistogram interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerGanacheImageViewerHistogram) Init() GanacheImageViewerGanacheImageViewerHistogram {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerHistogram](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerHistogram) Autorelease() GanacheImageViewerGanacheImageViewerHistogram {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerHistogram](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerGanacheImageViewerHistogram creates a new GanacheImageViewerGanacheImageViewerHistogram instance.
func NewGanacheImageViewerGanacheImageViewerHistogram() GanacheImageViewerGanacheImageViewerHistogram {
	class := getGanacheImageViewerGanacheImageViewerHistogramClass()
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerHistogram](objc.ID(class.class), objc.Sel("new"))
	return rv
}
