// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheImageAttributeGroup] class.
var (
	_GanacheImageAttributeGroupClass     GanacheImageAttributeGroupClass
	_GanacheImageAttributeGroupClassOnce sync.Once
)

func getGanacheImageAttributeGroupClass() GanacheImageAttributeGroupClass {
	_GanacheImageAttributeGroupClassOnce.Do(func() {
		_GanacheImageAttributeGroupClass = GanacheImageAttributeGroupClass{class: objc.GetClass("_TtC18GanacheImageViewer26GanacheImageAttributeGroup")}
	})
	return _GanacheImageAttributeGroupClass
}

// GetGanacheImageAttributeGroupClass returns the class object for _TtC18GanacheImageViewer26GanacheImageAttributeGroup.
func GetGanacheImageAttributeGroupClass() GanacheImageAttributeGroupClass {
	return getGanacheImageAttributeGroupClass()
}

type GanacheImageAttributeGroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageAttributeGroupClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageAttributeGroupClass) Alloc() GanacheImageAttributeGroup {
	rv := objc.SendIfResponds[GanacheImageAttributeGroup](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageAttributeGroup struct {
	GanacheImageAttributes
}

// GanacheImageAttributeGroupFromID constructs a [GanacheImageAttributeGroup] from an objc.ID.
func GanacheImageAttributeGroupFromID(id objc.ID) GanacheImageAttributeGroup {
	return GanacheImageAttributeGroup{GanacheImageAttributes: GanacheImageAttributesFromID(id)}
}

// Ensure GanacheImageAttributeGroup implements IGanacheImageAttributeGroup.
var _ IGanacheImageAttributeGroup = GanacheImageAttributeGroup{}

// An interface definition for the [GanacheImageAttributeGroup] class.
type IGanacheImageAttributeGroup interface {
	IGanacheImageAttributes
}

// Init initializes the instance.
func (g GanacheImageAttributeGroup) Init() GanacheImageAttributeGroup {
	rv := objc.SendIfResponds[GanacheImageAttributeGroup](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageAttributeGroup) Autorelease() GanacheImageAttributeGroup {
	rv := objc.SendIfResponds[GanacheImageAttributeGroup](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageAttributeGroup creates a new GanacheImageAttributeGroup instance.
func NewGanacheImageAttributeGroup() GanacheImageAttributeGroup {
	class := getGanacheImageAttributeGroupClass()
	rv := objc.SendIfResponds[GanacheImageAttributeGroup](objc.ID(class.class), objc.Sel("new"))
	return rv
}
