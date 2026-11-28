// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheInteractivityMapDebugElement] class.
var (
	_GanacheGanacheInteractivityMapDebugElementClass     GanacheGanacheInteractivityMapDebugElementClass
	_GanacheGanacheInteractivityMapDebugElementClassOnce sync.Once
)

func getGanacheGanacheInteractivityMapDebugElementClass() GanacheGanacheInteractivityMapDebugElementClass {
	_GanacheGanacheInteractivityMapDebugElementClassOnce.Do(func() {
		_GanacheGanacheInteractivityMapDebugElementClass = GanacheGanacheInteractivityMapDebugElementClass{class: objc.GetClass("Ganache.GanacheInteractivityMapDebugElement")}
	})
	return _GanacheGanacheInteractivityMapDebugElementClass
}

// GetGanacheGanacheInteractivityMapDebugElementClass returns the class object for Ganache.GanacheInteractivityMapDebugElement.
func GetGanacheGanacheInteractivityMapDebugElementClass() GanacheGanacheInteractivityMapDebugElementClass {
	return getGanacheGanacheInteractivityMapDebugElementClass()
}

type GanacheGanacheInteractivityMapDebugElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheInteractivityMapDebugElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheInteractivityMapDebugElementClass) Alloc() GanacheGanacheInteractivityMapDebugElement {
	rv := objc.SendIfResponds[GanacheGanacheInteractivityMapDebugElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheInteractivityMapDebugElement struct {
	GanacheGanacheElement
}

// GanacheGanacheInteractivityMapDebugElementFromID constructs a [GanacheGanacheInteractivityMapDebugElement] from an objc.ID.
func GanacheGanacheInteractivityMapDebugElementFromID(id objc.ID) GanacheGanacheInteractivityMapDebugElement {
	return GanacheGanacheInteractivityMapDebugElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheInteractivityMapDebugElement implements IGanacheGanacheInteractivityMapDebugElement.
var _ IGanacheGanacheInteractivityMapDebugElement = GanacheGanacheInteractivityMapDebugElement{}

// An interface definition for the [GanacheGanacheInteractivityMapDebugElement] class.
type IGanacheGanacheInteractivityMapDebugElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheInteractivityMapDebugElement) Autorelease() GanacheGanacheInteractivityMapDebugElement {
	rv := objc.SendIfResponds[GanacheGanacheInteractivityMapDebugElement](g.ID, objc.Sel("autorelease"))
	return rv
}
