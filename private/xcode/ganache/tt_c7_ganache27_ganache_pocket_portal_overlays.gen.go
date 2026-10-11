// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanachePocketPortalOverlays] class.
var (
	_GanachePocketPortalOverlaysClass     GanachePocketPortalOverlaysClass
	_GanachePocketPortalOverlaysClassOnce sync.Once
)

func getGanachePocketPortalOverlaysClass() GanachePocketPortalOverlaysClass {
	_GanachePocketPortalOverlaysClassOnce.Do(func() {
		_GanachePocketPortalOverlaysClass = GanachePocketPortalOverlaysClass{class: objc.GetClass("_TtC7Ganache27GanachePocketPortalOverlays")}
	})
	return _GanachePocketPortalOverlaysClass
}

// GetGanachePocketPortalOverlaysClass returns the class object for _TtC7Ganache27GanachePocketPortalOverlays.
func GetGanachePocketPortalOverlaysClass() GanachePocketPortalOverlaysClass {
	return getGanachePocketPortalOverlaysClass()
}

type GanachePocketPortalOverlaysClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanachePocketPortalOverlaysClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanachePocketPortalOverlaysClass) Alloc() GanachePocketPortalOverlays {
	rv := objc.SendIfResponds[GanachePocketPortalOverlays](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanachePocketPortalOverlays struct {
	objectivec.Object
}

// GanachePocketPortalOverlaysFromID constructs a [GanachePocketPortalOverlays] from an objc.ID.
func GanachePocketPortalOverlaysFromID(id objc.ID) GanachePocketPortalOverlays {
	return GanachePocketPortalOverlays{objectivec.Object{ID: id}}
}

// NOTE: GanachePocketPortalOverlays struct embeds objectivec.Object (parent type unavailable) but
// IGanachePocketPortalOverlays embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanachePocketPortalOverlays] class.
type IGanachePocketPortalOverlays interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanachePocketPortalOverlays) Init() GanachePocketPortalOverlays {
	rv := objc.SendIfResponds[GanachePocketPortalOverlays](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanachePocketPortalOverlays) Autorelease() GanachePocketPortalOverlays {
	rv := objc.SendIfResponds[GanachePocketPortalOverlays](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanachePocketPortalOverlays creates a new GanachePocketPortalOverlays instance.
func NewGanachePocketPortalOverlays() GanachePocketPortalOverlays {
	class := getGanachePocketPortalOverlaysClass()
	rv := objc.SendIfResponds[GanachePocketPortalOverlays](objc.ID(class.class), objc.Sel("new"))
	return rv
}
