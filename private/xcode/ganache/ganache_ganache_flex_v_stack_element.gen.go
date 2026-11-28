// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheFlexVStackElement] class.
var (
	_GanacheGanacheFlexVStackElementClass     GanacheGanacheFlexVStackElementClass
	_GanacheGanacheFlexVStackElementClassOnce sync.Once
)

func getGanacheGanacheFlexVStackElementClass() GanacheGanacheFlexVStackElementClass {
	_GanacheGanacheFlexVStackElementClassOnce.Do(func() {
		_GanacheGanacheFlexVStackElementClass = GanacheGanacheFlexVStackElementClass{class: objc.GetClass("Ganache.GanacheFlexVStackElement")}
	})
	return _GanacheGanacheFlexVStackElementClass
}

// GetGanacheGanacheFlexVStackElementClass returns the class object for Ganache.GanacheFlexVStackElement.
func GetGanacheGanacheFlexVStackElementClass() GanacheGanacheFlexVStackElementClass {
	return getGanacheGanacheFlexVStackElementClass()
}

type GanacheGanacheFlexVStackElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheFlexVStackElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheFlexVStackElementClass) Alloc() GanacheGanacheFlexVStackElement {
	rv := objc.SendIfResponds[GanacheGanacheFlexVStackElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheFlexVStackElement struct {
	GanacheGanacheElement
}

// GanacheGanacheFlexVStackElementFromID constructs a [GanacheGanacheFlexVStackElement] from an objc.ID.
func GanacheGanacheFlexVStackElementFromID(id objc.ID) GanacheGanacheFlexVStackElement {
	return GanacheGanacheFlexVStackElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheFlexVStackElement implements IGanacheGanacheFlexVStackElement.
var _ IGanacheGanacheFlexVStackElement = GanacheGanacheFlexVStackElement{}

// An interface definition for the [GanacheGanacheFlexVStackElement] class.
type IGanacheGanacheFlexVStackElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheFlexVStackElement) Autorelease() GanacheGanacheFlexVStackElement {
	rv := objc.SendIfResponds[GanacheGanacheFlexVStackElement](g.ID, objc.Sel("autorelease"))
	return rv
}
