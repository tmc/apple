// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerMTKTXDrawable] class.
var (
	_GanacheImageViewerMTKTXDrawableClass     GanacheImageViewerMTKTXDrawableClass
	_GanacheImageViewerMTKTXDrawableClassOnce sync.Once
)

func getGanacheImageViewerMTKTXDrawableClass() GanacheImageViewerMTKTXDrawableClass {
	_GanacheImageViewerMTKTXDrawableClassOnce.Do(func() {
		_GanacheImageViewerMTKTXDrawableClass = GanacheImageViewerMTKTXDrawableClass{class: objc.GetClass("GanacheImageViewer.MTKTXDrawable")}
	})
	return _GanacheImageViewerMTKTXDrawableClass
}

// GetGanacheImageViewerMTKTXDrawableClass returns the class object for GanacheImageViewer.MTKTXDrawable.
func GetGanacheImageViewerMTKTXDrawableClass() GanacheImageViewerMTKTXDrawableClass {
	return getGanacheImageViewerMTKTXDrawableClass()
}

type GanacheImageViewerMTKTXDrawableClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerMTKTXDrawableClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerMTKTXDrawableClass) Alloc() GanacheImageViewerMTKTXDrawable {
	rv := objc.SendIfResponds[GanacheImageViewerMTKTXDrawable](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerMTKTXDrawable struct {
	objectivec.Object
}

// GanacheImageViewerMTKTXDrawableFromID constructs a [GanacheImageViewerMTKTXDrawable] from an objc.ID.
func GanacheImageViewerMTKTXDrawableFromID(id objc.ID) GanacheImageViewerMTKTXDrawable {
	return GanacheImageViewerMTKTXDrawable{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerMTKTXDrawable implements IGanacheImageViewerMTKTXDrawable.
var _ IGanacheImageViewerMTKTXDrawable = GanacheImageViewerMTKTXDrawable{}

// An interface definition for the [GanacheImageViewerMTKTXDrawable] class.
type IGanacheImageViewerMTKTXDrawable interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerMTKTXDrawable) Autorelease() GanacheImageViewerMTKTXDrawable {
	rv := objc.SendIfResponds[GanacheImageViewerMTKTXDrawable](g.ID, objc.Sel("autorelease"))
	return rv
}
