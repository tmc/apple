// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageAttributes] class.
var (
	_GanacheImageViewerGanacheImageAttributesClass     GanacheImageViewerGanacheImageAttributesClass
	_GanacheImageViewerGanacheImageAttributesClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageAttributesClass() GanacheImageViewerGanacheImageAttributesClass {
	_GanacheImageViewerGanacheImageAttributesClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageAttributesClass = GanacheImageViewerGanacheImageAttributesClass{class: objc.GetClass("GanacheImageViewer.GanacheImageAttributes")}
	})
	return _GanacheImageViewerGanacheImageAttributesClass
}

// GetGanacheImageViewerGanacheImageAttributesClass returns the class object for GanacheImageViewer.GanacheImageAttributes.
func GetGanacheImageViewerGanacheImageAttributesClass() GanacheImageViewerGanacheImageAttributesClass {
	return getGanacheImageViewerGanacheImageAttributesClass()
}

type GanacheImageViewerGanacheImageAttributesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageAttributesClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageAttributesClass) Alloc() GanacheImageViewerGanacheImageAttributes {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageAttributes](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageAttributes struct {
	objectivec.Object
}

// GanacheImageViewerGanacheImageAttributesFromID constructs a [GanacheImageViewerGanacheImageAttributes] from an objc.ID.
func GanacheImageViewerGanacheImageAttributesFromID(id objc.ID) GanacheImageViewerGanacheImageAttributes {
	return GanacheImageViewerGanacheImageAttributes{objectivec.Object{ID: id}}
}

// Ensure GanacheImageViewerGanacheImageAttributes implements IGanacheImageViewerGanacheImageAttributes.
var _ IGanacheImageViewerGanacheImageAttributes = GanacheImageViewerGanacheImageAttributes{}

// An interface definition for the [GanacheImageViewerGanacheImageAttributes] class.
type IGanacheImageViewerGanacheImageAttributes interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageAttributes) Autorelease() GanacheImageViewerGanacheImageAttributes {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageAttributes](g.ID, objc.Sel("autorelease"))
	return rv
}
