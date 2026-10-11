// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheDataImage] class.
var (
	_GanacheDataImageClass     GanacheDataImageClass
	_GanacheDataImageClassOnce sync.Once
)

func getGanacheDataImageClass() GanacheDataImageClass {
	_GanacheDataImageClassOnce.Do(func() {
		_GanacheDataImageClass = GanacheDataImageClass{class: objc.GetClass("_TtC18GanacheImageViewer16GanacheDataImage")}
	})
	return _GanacheDataImageClass
}

// GetGanacheDataImageClass returns the class object for _TtC18GanacheImageViewer16GanacheDataImage.
func GetGanacheDataImageClass() GanacheDataImageClass {
	return getGanacheDataImageClass()
}

type GanacheDataImageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheDataImageClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheDataImageClass) Alloc() GanacheDataImage {
	rv := objc.SendIfResponds[GanacheDataImage](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheDataImage struct {
	objectivec.Object
}

// GanacheDataImageFromID constructs a [GanacheDataImage] from an objc.ID.
func GanacheDataImageFromID(id objc.ID) GanacheDataImage {
	return GanacheDataImage{objectivec.Object{ID: id}}
}

// NOTE: GanacheDataImage struct embeds objectivec.Object (parent type unavailable) but
// IGanacheDataImage embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheDataImage] class.
type IGanacheDataImage interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheDataImage) Init() GanacheDataImage {
	rv := objc.SendIfResponds[GanacheDataImage](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheDataImage) Autorelease() GanacheDataImage {
	rv := objc.SendIfResponds[GanacheDataImage](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheDataImage creates a new GanacheDataImage instance.
func NewGanacheDataImage() GanacheDataImage {
	class := getGanacheDataImageClass()
	rv := objc.SendIfResponds[GanacheDataImage](objc.ID(class.class), objc.Sel("new"))
	return rv
}
