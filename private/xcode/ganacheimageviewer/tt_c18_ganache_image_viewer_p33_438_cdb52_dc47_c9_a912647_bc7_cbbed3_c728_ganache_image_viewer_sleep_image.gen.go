// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerSleepImage] class.
var (
	_GanacheImageViewerSleepImageClass     GanacheImageViewerSleepImageClass
	_GanacheImageViewerSleepImageClassOnce sync.Once
)

func getGanacheImageViewerSleepImageClass() GanacheImageViewerSleepImageClass {
	_GanacheImageViewerSleepImageClassOnce.Do(func() {
		_GanacheImageViewerSleepImageClass = GanacheImageViewerSleepImageClass{class: objc.GetClass("_TtC18GanacheImageViewerP33_438CDB52DC47C9A912647BC7CBBED3C728GanacheImageViewerSleepImage")}
	})
	return _GanacheImageViewerSleepImageClass
}

// GetGanacheImageViewerSleepImageClass returns the class object for _TtC18GanacheImageViewerP33_438CDB52DC47C9A912647BC7CBBED3C728GanacheImageViewerSleepImage.
func GetGanacheImageViewerSleepImageClass() GanacheImageViewerSleepImageClass {
	return getGanacheImageViewerSleepImageClass()
}

type GanacheImageViewerSleepImageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerSleepImageClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerSleepImageClass) Alloc() GanacheImageViewerSleepImage {
	rv := objc.SendIfResponds[GanacheImageViewerSleepImage](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerSleepImage struct {
	objectivec.Object
}

// GanacheImageViewerSleepImageFromID constructs a [GanacheImageViewerSleepImage] from an objc.ID.
func GanacheImageViewerSleepImageFromID(id objc.ID) GanacheImageViewerSleepImage {
	return GanacheImageViewerSleepImage{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageViewerSleepImage struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageViewerSleepImage embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageViewerSleepImage] class.
type IGanacheImageViewerSleepImage interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerSleepImage) Init() GanacheImageViewerSleepImage {
	rv := objc.SendIfResponds[GanacheImageViewerSleepImage](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerSleepImage) Autorelease() GanacheImageViewerSleepImage {
	rv := objc.SendIfResponds[GanacheImageViewerSleepImage](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerSleepImage creates a new GanacheImageViewerSleepImage instance.
func NewGanacheImageViewerSleepImage() GanacheImageViewerSleepImage {
	class := getGanacheImageViewerSleepImageClass()
	rv := objc.SendIfResponds[GanacheImageViewerSleepImage](objc.ID(class.class), objc.Sel("new"))
	return rv
}
