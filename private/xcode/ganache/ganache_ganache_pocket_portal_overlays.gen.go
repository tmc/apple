// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanachePocketPortalOverlays] class.
var (
	_GanacheGanachePocketPortalOverlaysClass     GanacheGanachePocketPortalOverlaysClass
	_GanacheGanachePocketPortalOverlaysClassOnce sync.Once
)

func getGanacheGanachePocketPortalOverlaysClass() GanacheGanachePocketPortalOverlaysClass {
	_GanacheGanachePocketPortalOverlaysClassOnce.Do(func() {
		_GanacheGanachePocketPortalOverlaysClass = GanacheGanachePocketPortalOverlaysClass{class: objc.GetClass("Ganache.GanachePocketPortalOverlays")}
	})
	return _GanacheGanachePocketPortalOverlaysClass
}

// GetGanacheGanachePocketPortalOverlaysClass returns the class object for Ganache.GanachePocketPortalOverlays.
func GetGanacheGanachePocketPortalOverlaysClass() GanacheGanachePocketPortalOverlaysClass {
	return getGanacheGanachePocketPortalOverlaysClass()
}

type GanacheGanachePocketPortalOverlaysClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanachePocketPortalOverlaysClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanachePocketPortalOverlaysClass) Alloc() GanacheGanachePocketPortalOverlays {
	rv := objc.SendIfResponds[GanacheGanachePocketPortalOverlays](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanachePocketPortalOverlays struct {
	objectivec.Object
}

// GanacheGanachePocketPortalOverlaysFromID constructs a [GanacheGanachePocketPortalOverlays] from an objc.ID.
func GanacheGanachePocketPortalOverlaysFromID(id objc.ID) GanacheGanachePocketPortalOverlays {
	return GanacheGanachePocketPortalOverlays{objectivec.Object{ID: id}}
}

// Ensure GanacheGanachePocketPortalOverlays implements IGanacheGanachePocketPortalOverlays.
var _ IGanacheGanachePocketPortalOverlays = GanacheGanachePocketPortalOverlays{}

// An interface definition for the [GanacheGanachePocketPortalOverlays] class.
type IGanacheGanachePocketPortalOverlays interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanachePocketPortalOverlays) Autorelease() GanacheGanachePocketPortalOverlays {
	rv := objc.SendIfResponds[GanacheGanachePocketPortalOverlays](g.ID, objc.Sel("autorelease"))
	return rv
}
