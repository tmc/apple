// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerCheckerboard] class.
var (
	_GanacheImageViewerCheckerboardClass     GanacheImageViewerCheckerboardClass
	_GanacheImageViewerCheckerboardClassOnce sync.Once
)

func getGanacheImageViewerCheckerboardClass() GanacheImageViewerCheckerboardClass {
	_GanacheImageViewerCheckerboardClassOnce.Do(func() {
		_GanacheImageViewerCheckerboardClass = GanacheImageViewerCheckerboardClass{class: objc.GetClass("_TtC18GanacheImageViewer30GanacheImageViewerCheckerboard")}
	})
	return _GanacheImageViewerCheckerboardClass
}

// GetGanacheImageViewerCheckerboardClass returns the class object for _TtC18GanacheImageViewer30GanacheImageViewerCheckerboard.
func GetGanacheImageViewerCheckerboardClass() GanacheImageViewerCheckerboardClass {
	return getGanacheImageViewerCheckerboardClass()
}

type GanacheImageViewerCheckerboardClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerCheckerboardClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerCheckerboardClass) Alloc() GanacheImageViewerCheckerboard {
	rv := objc.SendIfResponds[GanacheImageViewerCheckerboard](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerCheckerboard struct {
	objectivec.Object
}

// GanacheImageViewerCheckerboardFromID constructs a [GanacheImageViewerCheckerboard] from an objc.ID.
func GanacheImageViewerCheckerboardFromID(id objc.ID) GanacheImageViewerCheckerboard {
	return GanacheImageViewerCheckerboard{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageViewerCheckerboard struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageViewerCheckerboard embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageViewerCheckerboard] class.
type IGanacheImageViewerCheckerboard interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerCheckerboard) Init() GanacheImageViewerCheckerboard {
	rv := objc.SendIfResponds[GanacheImageViewerCheckerboard](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerCheckerboard) Autorelease() GanacheImageViewerCheckerboard {
	rv := objc.SendIfResponds[GanacheImageViewerCheckerboard](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerCheckerboard creates a new GanacheImageViewerCheckerboard instance.
func NewGanacheImageViewerCheckerboard() GanacheImageViewerCheckerboard {
	class := getGanacheImageViewerCheckerboardClass()
	rv := objc.SendIfResponds[GanacheImageViewerCheckerboard](objc.ID(class.class), objc.Sel("new"))
	return rv
}
