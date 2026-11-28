// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheVStackElement] class.
var (
	_GanacheGanacheVStackElementClass     GanacheGanacheVStackElementClass
	_GanacheGanacheVStackElementClassOnce sync.Once
)

func getGanacheGanacheVStackElementClass() GanacheGanacheVStackElementClass {
	_GanacheGanacheVStackElementClassOnce.Do(func() {
		_GanacheGanacheVStackElementClass = GanacheGanacheVStackElementClass{class: objc.GetClass("Ganache.GanacheVStackElement")}
	})
	return _GanacheGanacheVStackElementClass
}

// GetGanacheGanacheVStackElementClass returns the class object for Ganache.GanacheVStackElement.
func GetGanacheGanacheVStackElementClass() GanacheGanacheVStackElementClass {
	return getGanacheGanacheVStackElementClass()
}

type GanacheGanacheVStackElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheVStackElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheVStackElementClass) Alloc() GanacheGanacheVStackElement {
	rv := objc.SendIfResponds[GanacheGanacheVStackElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheVStackElement struct {
	GanacheGanacheElement
}

// GanacheGanacheVStackElementFromID constructs a [GanacheGanacheVStackElement] from an objc.ID.
func GanacheGanacheVStackElementFromID(id objc.ID) GanacheGanacheVStackElement {
	return GanacheGanacheVStackElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheVStackElement implements IGanacheGanacheVStackElement.
var _ IGanacheGanacheVStackElement = GanacheGanacheVStackElement{}

// An interface definition for the [GanacheGanacheVStackElement] class.
type IGanacheGanacheVStackElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheVStackElement) Autorelease() GanacheGanacheVStackElement {
	rv := objc.SendIfResponds[GanacheGanacheVStackElement](g.ID, objc.Sel("autorelease"))
	return rv
}
