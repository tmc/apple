// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheImageViewerGanacheImageAttributeGroup] class.
var (
	_GanacheImageViewerGanacheImageAttributeGroupClass     GanacheImageViewerGanacheImageAttributeGroupClass
	_GanacheImageViewerGanacheImageAttributeGroupClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageAttributeGroupClass() GanacheImageViewerGanacheImageAttributeGroupClass {
	_GanacheImageViewerGanacheImageAttributeGroupClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageAttributeGroupClass = GanacheImageViewerGanacheImageAttributeGroupClass{class: objc.GetClass("GanacheImageViewer.GanacheImageAttributeGroup")}
	})
	return _GanacheImageViewerGanacheImageAttributeGroupClass
}

// GetGanacheImageViewerGanacheImageAttributeGroupClass returns the class object for GanacheImageViewer.GanacheImageAttributeGroup.
func GetGanacheImageViewerGanacheImageAttributeGroupClass() GanacheImageViewerGanacheImageAttributeGroupClass {
	return getGanacheImageViewerGanacheImageAttributeGroupClass()
}

type GanacheImageViewerGanacheImageAttributeGroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageAttributeGroupClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageAttributeGroupClass) Alloc() GanacheImageViewerGanacheImageAttributeGroup {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageAttributeGroup](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageAttributeGroup struct {
	GanacheImageViewerGanacheImageAttributes
}

// GanacheImageViewerGanacheImageAttributeGroupFromID constructs a [GanacheImageViewerGanacheImageAttributeGroup] from an objc.ID.
func GanacheImageViewerGanacheImageAttributeGroupFromID(id objc.ID) GanacheImageViewerGanacheImageAttributeGroup {
	return GanacheImageViewerGanacheImageAttributeGroup{GanacheImageViewerGanacheImageAttributes: GanacheImageViewerGanacheImageAttributesFromID(id)}
}

// Ensure GanacheImageViewerGanacheImageAttributeGroup implements IGanacheImageViewerGanacheImageAttributeGroup.
var _ IGanacheImageViewerGanacheImageAttributeGroup = GanacheImageViewerGanacheImageAttributeGroup{}

// An interface definition for the [GanacheImageViewerGanacheImageAttributeGroup] class.
type IGanacheImageViewerGanacheImageAttributeGroup interface {
	IGanacheImageViewerGanacheImageAttributes
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageAttributeGroup) Autorelease() GanacheImageViewerGanacheImageAttributeGroup {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageAttributeGroup](g.ID, objc.Sel("autorelease"))
	return rv
}
