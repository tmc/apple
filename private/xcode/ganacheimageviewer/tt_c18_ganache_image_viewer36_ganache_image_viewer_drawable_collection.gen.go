// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerDrawableCollection] class.
var (
	_GanacheImageViewerDrawableCollectionClass     GanacheImageViewerDrawableCollectionClass
	_GanacheImageViewerDrawableCollectionClassOnce sync.Once
)

func getGanacheImageViewerDrawableCollectionClass() GanacheImageViewerDrawableCollectionClass {
	_GanacheImageViewerDrawableCollectionClassOnce.Do(func() {
		_GanacheImageViewerDrawableCollectionClass = GanacheImageViewerDrawableCollectionClass{class: objc.GetClass("_TtC18GanacheImageViewer36GanacheImageViewerDrawableCollection")}
	})
	return _GanacheImageViewerDrawableCollectionClass
}

// GetGanacheImageViewerDrawableCollectionClass returns the class object for _TtC18GanacheImageViewer36GanacheImageViewerDrawableCollection.
func GetGanacheImageViewerDrawableCollectionClass() GanacheImageViewerDrawableCollectionClass {
	return getGanacheImageViewerDrawableCollectionClass()
}

type GanacheImageViewerDrawableCollectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerDrawableCollectionClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerDrawableCollectionClass) Alloc() GanacheImageViewerDrawableCollection {
	rv := objc.SendIfResponds[GanacheImageViewerDrawableCollection](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerDrawableCollection struct {
	objectivec.Object
}

// GanacheImageViewerDrawableCollectionFromID constructs a [GanacheImageViewerDrawableCollection] from an objc.ID.
func GanacheImageViewerDrawableCollectionFromID(id objc.ID) GanacheImageViewerDrawableCollection {
	return GanacheImageViewerDrawableCollection{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageViewerDrawableCollection struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageViewerDrawableCollection embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageViewerDrawableCollection] class.
type IGanacheImageViewerDrawableCollection interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerDrawableCollection) Init() GanacheImageViewerDrawableCollection {
	rv := objc.SendIfResponds[GanacheImageViewerDrawableCollection](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerDrawableCollection) Autorelease() GanacheImageViewerDrawableCollection {
	rv := objc.SendIfResponds[GanacheImageViewerDrawableCollection](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerDrawableCollection creates a new GanacheImageViewerDrawableCollection instance.
func NewGanacheImageViewerDrawableCollection() GanacheImageViewerDrawableCollection {
	class := getGanacheImageViewerDrawableCollectionClass()
	rv := objc.SendIfResponds[GanacheImageViewerDrawableCollection](objc.ID(class.class), objc.Sel("new"))
	return rv
}
