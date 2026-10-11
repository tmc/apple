// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerNotableValueOutlineOverlay] class.
var (
	_GanacheImageViewerNotableValueOutlineOverlayClass     GanacheImageViewerNotableValueOutlineOverlayClass
	_GanacheImageViewerNotableValueOutlineOverlayClassOnce sync.Once
)

func getGanacheImageViewerNotableValueOutlineOverlayClass() GanacheImageViewerNotableValueOutlineOverlayClass {
	_GanacheImageViewerNotableValueOutlineOverlayClassOnce.Do(func() {
		_GanacheImageViewerNotableValueOutlineOverlayClass = GanacheImageViewerNotableValueOutlineOverlayClass{class: objc.GetClass("_TtC18GanacheImageViewerP33_11A3C491B2AA925A24A12BEE81ECFD5A44GanacheImageViewerNotableValueOutlineOverlay")}
	})
	return _GanacheImageViewerNotableValueOutlineOverlayClass
}

// GetGanacheImageViewerNotableValueOutlineOverlayClass returns the class object for _TtC18GanacheImageViewerP33_11A3C491B2AA925A24A12BEE81ECFD5A44GanacheImageViewerNotableValueOutlineOverlay.
func GetGanacheImageViewerNotableValueOutlineOverlayClass() GanacheImageViewerNotableValueOutlineOverlayClass {
	return getGanacheImageViewerNotableValueOutlineOverlayClass()
}

type GanacheImageViewerNotableValueOutlineOverlayClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerNotableValueOutlineOverlayClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerNotableValueOutlineOverlayClass) Alloc() GanacheImageViewerNotableValueOutlineOverlay {
	rv := objc.SendIfResponds[GanacheImageViewerNotableValueOutlineOverlay](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerNotableValueOutlineOverlay struct {
	objectivec.Object
}

// GanacheImageViewerNotableValueOutlineOverlayFromID constructs a [GanacheImageViewerNotableValueOutlineOverlay] from an objc.ID.
func GanacheImageViewerNotableValueOutlineOverlayFromID(id objc.ID) GanacheImageViewerNotableValueOutlineOverlay {
	return GanacheImageViewerNotableValueOutlineOverlay{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageViewerNotableValueOutlineOverlay struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageViewerNotableValueOutlineOverlay embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageViewerNotableValueOutlineOverlay] class.
type IGanacheImageViewerNotableValueOutlineOverlay interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerNotableValueOutlineOverlay) Init() GanacheImageViewerNotableValueOutlineOverlay {
	rv := objc.SendIfResponds[GanacheImageViewerNotableValueOutlineOverlay](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerNotableValueOutlineOverlay) Autorelease() GanacheImageViewerNotableValueOutlineOverlay {
	rv := objc.SendIfResponds[GanacheImageViewerNotableValueOutlineOverlay](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerNotableValueOutlineOverlay creates a new GanacheImageViewerNotableValueOutlineOverlay instance.
func NewGanacheImageViewerNotableValueOutlineOverlay() GanacheImageViewerNotableValueOutlineOverlay {
	class := getGanacheImageViewerNotableValueOutlineOverlayClass()
	rv := objc.SendIfResponds[GanacheImageViewerNotableValueOutlineOverlay](objc.ID(class.class), objc.Sel("new"))
	return rv
}
