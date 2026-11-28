// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerCheckerboard] class.
var (
	_GanacheImageViewerGanacheImageViewerCheckerboardClass     GanacheImageViewerGanacheImageViewerCheckerboardClass
	_GanacheImageViewerGanacheImageViewerCheckerboardClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerCheckerboardClass() GanacheImageViewerGanacheImageViewerCheckerboardClass {
	_GanacheImageViewerGanacheImageViewerCheckerboardClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerCheckerboardClass = GanacheImageViewerGanacheImageViewerCheckerboardClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerCheckerboard")}
	})
	return _GanacheImageViewerGanacheImageViewerCheckerboardClass
}

// GetGanacheImageViewerGanacheImageViewerCheckerboardClass returns the class object for GanacheImageViewer.GanacheImageViewerCheckerboard.
func GetGanacheImageViewerGanacheImageViewerCheckerboardClass() GanacheImageViewerGanacheImageViewerCheckerboardClass {
	return getGanacheImageViewerGanacheImageViewerCheckerboardClass()
}

type GanacheImageViewerGanacheImageViewerCheckerboardClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerCheckerboardClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerCheckerboardClass) Alloc() GanacheImageViewerGanacheImageViewerCheckerboard {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerCheckerboard](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageViewerCheckerboard struct {
	objectivec.Object
}

// GanacheImageViewerGanacheImageViewerCheckerboardFromID constructs a [GanacheImageViewerGanacheImageViewerCheckerboard] from an objc.ID.
func GanacheImageViewerGanacheImageViewerCheckerboardFromID(id objc.ID) GanacheImageViewerGanacheImageViewerCheckerboard {
	return GanacheImageViewerGanacheImageViewerCheckerboard{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheImageViewerCheckerboard implements IGanacheImageViewerGanacheImageViewerCheckerboard.
var _ IGanacheImageViewerGanacheImageViewerCheckerboard = GanacheImageViewerGanacheImageViewerCheckerboard{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerCheckerboard] class.
type IGanacheImageViewerGanacheImageViewerCheckerboard interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerCheckerboard) Autorelease() GanacheImageViewerGanacheImageViewerCheckerboard {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerCheckerboard](g.ID, objc.Sel("autorelease"))
	return rv
}
