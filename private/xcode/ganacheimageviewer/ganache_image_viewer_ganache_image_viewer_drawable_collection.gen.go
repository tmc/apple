// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerDrawableCollection] class.
var (
	_GanacheImageViewerGanacheImageViewerDrawableCollectionClass     GanacheImageViewerGanacheImageViewerDrawableCollectionClass
	_GanacheImageViewerGanacheImageViewerDrawableCollectionClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerDrawableCollectionClass() GanacheImageViewerGanacheImageViewerDrawableCollectionClass {
	_GanacheImageViewerGanacheImageViewerDrawableCollectionClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerDrawableCollectionClass = GanacheImageViewerGanacheImageViewerDrawableCollectionClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerDrawableCollection")}
	})
	return _GanacheImageViewerGanacheImageViewerDrawableCollectionClass
}

// GetGanacheImageViewerGanacheImageViewerDrawableCollectionClass returns the class object for GanacheImageViewer.GanacheImageViewerDrawableCollection.
func GetGanacheImageViewerGanacheImageViewerDrawableCollectionClass() GanacheImageViewerGanacheImageViewerDrawableCollectionClass {
	return getGanacheImageViewerGanacheImageViewerDrawableCollectionClass()
}

type GanacheImageViewerGanacheImageViewerDrawableCollectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerDrawableCollectionClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerDrawableCollectionClass) Alloc() GanacheImageViewerGanacheImageViewerDrawableCollection {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerDrawableCollection](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageViewerDrawableCollection struct {
	objectivec.Object
}

// GanacheImageViewerGanacheImageViewerDrawableCollectionFromID constructs a [GanacheImageViewerGanacheImageViewerDrawableCollection] from an objc.ID.
func GanacheImageViewerGanacheImageViewerDrawableCollectionFromID(id objc.ID) GanacheImageViewerGanacheImageViewerDrawableCollection {
	return GanacheImageViewerGanacheImageViewerDrawableCollection{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheImageViewerDrawableCollection implements IGanacheImageViewerGanacheImageViewerDrawableCollection.
var _ IGanacheImageViewerGanacheImageViewerDrawableCollection = GanacheImageViewerGanacheImageViewerDrawableCollection{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerDrawableCollection] class.
type IGanacheImageViewerGanacheImageViewerDrawableCollection interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerDrawableCollection) Autorelease() GanacheImageViewerGanacheImageViewerDrawableCollection {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerDrawableCollection](g.ID, objc.Sel("autorelease"))
	return rv
}
