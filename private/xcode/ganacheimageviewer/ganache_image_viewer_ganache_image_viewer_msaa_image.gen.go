// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerMSAAImage] class.
var (
	_GanacheImageViewerGanacheImageViewerMSAAImageClass     GanacheImageViewerGanacheImageViewerMSAAImageClass
	_GanacheImageViewerGanacheImageViewerMSAAImageClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerMSAAImageClass() GanacheImageViewerGanacheImageViewerMSAAImageClass {
	_GanacheImageViewerGanacheImageViewerMSAAImageClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerMSAAImageClass = GanacheImageViewerGanacheImageViewerMSAAImageClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerMSAAImage")}
	})
	return _GanacheImageViewerGanacheImageViewerMSAAImageClass
}

// GetGanacheImageViewerGanacheImageViewerMSAAImageClass returns the class object for GanacheImageViewer.GanacheImageViewerMSAAImage.
func GetGanacheImageViewerGanacheImageViewerMSAAImageClass() GanacheImageViewerGanacheImageViewerMSAAImageClass {
	return getGanacheImageViewerGanacheImageViewerMSAAImageClass()
}

type GanacheImageViewerGanacheImageViewerMSAAImageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerMSAAImageClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerMSAAImageClass) Alloc() GanacheImageViewerGanacheImageViewerMSAAImage {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerMSAAImage](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageViewerMSAAImage struct {
	objectivec.Object
}

// GanacheImageViewerGanacheImageViewerMSAAImageFromID constructs a [GanacheImageViewerGanacheImageViewerMSAAImage] from an objc.ID.
func GanacheImageViewerGanacheImageViewerMSAAImageFromID(id objc.ID) GanacheImageViewerGanacheImageViewerMSAAImage {
	return GanacheImageViewerGanacheImageViewerMSAAImage{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheImageViewerMSAAImage implements IGanacheImageViewerGanacheImageViewerMSAAImage.
var _ IGanacheImageViewerGanacheImageViewerMSAAImage = GanacheImageViewerGanacheImageViewerMSAAImage{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerMSAAImage] class.
type IGanacheImageViewerGanacheImageViewerMSAAImage interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerMSAAImage) Autorelease() GanacheImageViewerGanacheImageViewerMSAAImage {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerMSAAImage](g.ID, objc.Sel("autorelease"))
	return rv
}
