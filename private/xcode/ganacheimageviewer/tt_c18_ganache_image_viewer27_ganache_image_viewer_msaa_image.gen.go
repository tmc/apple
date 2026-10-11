// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerMSAAImage] class.
var (
	_GanacheImageViewerMSAAImageClass     GanacheImageViewerMSAAImageClass
	_GanacheImageViewerMSAAImageClassOnce sync.Once
)

func getGanacheImageViewerMSAAImageClass() GanacheImageViewerMSAAImageClass {
	_GanacheImageViewerMSAAImageClassOnce.Do(func() {
		_GanacheImageViewerMSAAImageClass = GanacheImageViewerMSAAImageClass{class: objc.GetClass("_TtC18GanacheImageViewer27GanacheImageViewerMSAAImage")}
	})
	return _GanacheImageViewerMSAAImageClass
}

// GetGanacheImageViewerMSAAImageClass returns the class object for _TtC18GanacheImageViewer27GanacheImageViewerMSAAImage.
func GetGanacheImageViewerMSAAImageClass() GanacheImageViewerMSAAImageClass {
	return getGanacheImageViewerMSAAImageClass()
}

type GanacheImageViewerMSAAImageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerMSAAImageClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerMSAAImageClass) Alloc() GanacheImageViewerMSAAImage {
	rv := objc.SendIfResponds[GanacheImageViewerMSAAImage](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerMSAAImage struct {
	objectivec.Object
}

// GanacheImageViewerMSAAImageFromID constructs a [GanacheImageViewerMSAAImage] from an objc.ID.
func GanacheImageViewerMSAAImageFromID(id objc.ID) GanacheImageViewerMSAAImage {
	return GanacheImageViewerMSAAImage{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageViewerMSAAImage struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageViewerMSAAImage embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageViewerMSAAImage] class.
type IGanacheImageViewerMSAAImage interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerMSAAImage) Init() GanacheImageViewerMSAAImage {
	rv := objc.SendIfResponds[GanacheImageViewerMSAAImage](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerMSAAImage) Autorelease() GanacheImageViewerMSAAImage {
	rv := objc.SendIfResponds[GanacheImageViewerMSAAImage](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerMSAAImage creates a new GanacheImageViewerMSAAImage instance.
func NewGanacheImageViewerMSAAImage() GanacheImageViewerMSAAImage {
	class := getGanacheImageViewerMSAAImageClass()
	rv := objc.SendIfResponds[GanacheImageViewerMSAAImage](objc.ID(class.class), objc.Sel("new"))
	return rv
}
