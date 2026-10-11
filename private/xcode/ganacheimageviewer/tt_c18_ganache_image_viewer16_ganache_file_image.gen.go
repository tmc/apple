// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheFileImage] class.
var (
	_GanacheFileImageClass     GanacheFileImageClass
	_GanacheFileImageClassOnce sync.Once
)

func getGanacheFileImageClass() GanacheFileImageClass {
	_GanacheFileImageClassOnce.Do(func() {
		_GanacheFileImageClass = GanacheFileImageClass{class: objc.GetClass("_TtC18GanacheImageViewer16GanacheFileImage")}
	})
	return _GanacheFileImageClass
}

// GetGanacheFileImageClass returns the class object for _TtC18GanacheImageViewer16GanacheFileImage.
func GetGanacheFileImageClass() GanacheFileImageClass {
	return getGanacheFileImageClass()
}

type GanacheFileImageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheFileImageClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheFileImageClass) Alloc() GanacheFileImage {
	rv := objc.SendIfResponds[GanacheFileImage](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheFileImage struct {
	objectivec.Object
}

// GanacheFileImageFromID constructs a [GanacheFileImage] from an objc.ID.
func GanacheFileImageFromID(id objc.ID) GanacheFileImage {
	return GanacheFileImage{objectivec.Object{ID: id}}
}

// NOTE: GanacheFileImage struct embeds objectivec.Object (parent type unavailable) but
// IGanacheFileImage embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheFileImage] class.
type IGanacheFileImage interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheFileImage) Init() GanacheFileImage {
	rv := objc.SendIfResponds[GanacheFileImage](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheFileImage) Autorelease() GanacheFileImage {
	rv := objc.SendIfResponds[GanacheFileImage](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheFileImage creates a new GanacheFileImage instance.
func NewGanacheFileImage() GanacheFileImage {
	class := getGanacheFileImageClass()
	rv := objc.SendIfResponds[GanacheFileImage](objc.ID(class.class), objc.Sel("new"))
	return rv
}
