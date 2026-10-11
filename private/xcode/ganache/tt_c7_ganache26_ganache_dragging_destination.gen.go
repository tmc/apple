// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheDraggingDestination] class.
var (
	_GanacheDraggingDestinationClass     GanacheDraggingDestinationClass
	_GanacheDraggingDestinationClassOnce sync.Once
)

func getGanacheDraggingDestinationClass() GanacheDraggingDestinationClass {
	_GanacheDraggingDestinationClassOnce.Do(func() {
		_GanacheDraggingDestinationClass = GanacheDraggingDestinationClass{class: objc.GetClass("_TtC7Ganache26GanacheDraggingDestination")}
	})
	return _GanacheDraggingDestinationClass
}

// GetGanacheDraggingDestinationClass returns the class object for _TtC7Ganache26GanacheDraggingDestination.
func GetGanacheDraggingDestinationClass() GanacheDraggingDestinationClass {
	return getGanacheDraggingDestinationClass()
}

type GanacheDraggingDestinationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheDraggingDestinationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheDraggingDestinationClass) Alloc() GanacheDraggingDestination {
	rv := objc.SendIfResponds[GanacheDraggingDestination](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheDraggingDestination struct {
	objectivec.Object
}

// GanacheDraggingDestinationFromID constructs a [GanacheDraggingDestination] from an objc.ID.
func GanacheDraggingDestinationFromID(id objc.ID) GanacheDraggingDestination {
	return GanacheDraggingDestination{objectivec.Object{ID: id}}
}

// NOTE: GanacheDraggingDestination struct embeds objectivec.Object (parent type unavailable) but
// IGanacheDraggingDestination embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheDraggingDestination] class.
type IGanacheDraggingDestination interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheDraggingDestination) Init() GanacheDraggingDestination {
	rv := objc.SendIfResponds[GanacheDraggingDestination](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheDraggingDestination) Autorelease() GanacheDraggingDestination {
	rv := objc.SendIfResponds[GanacheDraggingDestination](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheDraggingDestination creates a new GanacheDraggingDestination instance.
func NewGanacheDraggingDestination() GanacheDraggingDestination {
	class := getGanacheDraggingDestinationClass()
	rv := objc.SendIfResponds[GanacheDraggingDestination](objc.ID(class.class), objc.Sel("new"))
	return rv
}
