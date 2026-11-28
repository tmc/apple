// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheDraggingDestination] class.
var (
	_GanacheGanacheDraggingDestinationClass     GanacheGanacheDraggingDestinationClass
	_GanacheGanacheDraggingDestinationClassOnce sync.Once
)

func getGanacheGanacheDraggingDestinationClass() GanacheGanacheDraggingDestinationClass {
	_GanacheGanacheDraggingDestinationClassOnce.Do(func() {
		_GanacheGanacheDraggingDestinationClass = GanacheGanacheDraggingDestinationClass{class: objc.GetClass("Ganache.GanacheDraggingDestination")}
	})
	return _GanacheGanacheDraggingDestinationClass
}

// GetGanacheGanacheDraggingDestinationClass returns the class object for Ganache.GanacheDraggingDestination.
func GetGanacheGanacheDraggingDestinationClass() GanacheGanacheDraggingDestinationClass {
	return getGanacheGanacheDraggingDestinationClass()
}

type GanacheGanacheDraggingDestinationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheDraggingDestinationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheDraggingDestinationClass) Alloc() GanacheGanacheDraggingDestination {
	rv := objc.SendIfResponds[GanacheGanacheDraggingDestination](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheDraggingDestination struct {
	objectivec.Object
}

// GanacheGanacheDraggingDestinationFromID constructs a [GanacheGanacheDraggingDestination] from an objc.ID.
func GanacheGanacheDraggingDestinationFromID(id objc.ID) GanacheGanacheDraggingDestination {
	return GanacheGanacheDraggingDestination{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheDraggingDestination implements IGanacheGanacheDraggingDestination.
var _ IGanacheGanacheDraggingDestination = GanacheGanacheDraggingDestination{}

// An interface definition for the [GanacheGanacheDraggingDestination] class.
type IGanacheGanacheDraggingDestination interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheDraggingDestination) Autorelease() GanacheGanacheDraggingDestination {
	rv := objc.SendIfResponds[GanacheGanacheDraggingDestination](g.ID, objc.Sel("autorelease"))
	return rv
}
