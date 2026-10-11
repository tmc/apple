// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageAttributes] class.
var (
	_GanacheImageAttributesClass     GanacheImageAttributesClass
	_GanacheImageAttributesClassOnce sync.Once
)

func getGanacheImageAttributesClass() GanacheImageAttributesClass {
	_GanacheImageAttributesClassOnce.Do(func() {
		_GanacheImageAttributesClass = GanacheImageAttributesClass{class: objc.GetClass("_TtC18GanacheImageViewer22GanacheImageAttributes")}
	})
	return _GanacheImageAttributesClass
}

// GetGanacheImageAttributesClass returns the class object for _TtC18GanacheImageViewer22GanacheImageAttributes.
func GetGanacheImageAttributesClass() GanacheImageAttributesClass {
	return getGanacheImageAttributesClass()
}

type GanacheImageAttributesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageAttributesClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageAttributesClass) Alloc() GanacheImageAttributes {
	rv := objc.SendIfResponds[GanacheImageAttributes](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageAttributes struct {
	objectivec.Object
}

// GanacheImageAttributesFromID constructs a [GanacheImageAttributes] from an objc.ID.
func GanacheImageAttributesFromID(id objc.ID) GanacheImageAttributes {
	return GanacheImageAttributes{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageAttributes struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageAttributes embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageAttributes] class.
type IGanacheImageAttributes interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageAttributes) Init() GanacheImageAttributes {
	rv := objc.SendIfResponds[GanacheImageAttributes](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageAttributes) Autorelease() GanacheImageAttributes {
	rv := objc.SendIfResponds[GanacheImageAttributes](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageAttributes creates a new GanacheImageAttributes instance.
func NewGanacheImageAttributes() GanacheImageAttributes {
	class := getGanacheImageAttributesClass()
	rv := objc.SendIfResponds[GanacheImageAttributes](objc.ID(class.class), objc.Sel("new"))
	return rv
}
