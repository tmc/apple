// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheFlexHStackElement] class.
var (
	_GanacheGanacheFlexHStackElementClass     GanacheGanacheFlexHStackElementClass
	_GanacheGanacheFlexHStackElementClassOnce sync.Once
)

func getGanacheGanacheFlexHStackElementClass() GanacheGanacheFlexHStackElementClass {
	_GanacheGanacheFlexHStackElementClassOnce.Do(func() {
		_GanacheGanacheFlexHStackElementClass = GanacheGanacheFlexHStackElementClass{class: objc.GetClass("Ganache.GanacheFlexHStackElement")}
	})
	return _GanacheGanacheFlexHStackElementClass
}

// GetGanacheGanacheFlexHStackElementClass returns the class object for Ganache.GanacheFlexHStackElement.
func GetGanacheGanacheFlexHStackElementClass() GanacheGanacheFlexHStackElementClass {
	return getGanacheGanacheFlexHStackElementClass()
}

type GanacheGanacheFlexHStackElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheFlexHStackElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheFlexHStackElementClass) Alloc() GanacheGanacheFlexHStackElement {
	rv := objc.SendIfResponds[GanacheGanacheFlexHStackElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheFlexHStackElement struct {
	GanacheGanacheElement
}

// GanacheGanacheFlexHStackElementFromID constructs a [GanacheGanacheFlexHStackElement] from an objc.ID.
func GanacheGanacheFlexHStackElementFromID(id objc.ID) GanacheGanacheFlexHStackElement {
	return GanacheGanacheFlexHStackElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheFlexHStackElement implements IGanacheGanacheFlexHStackElement.
var _ IGanacheGanacheFlexHStackElement = GanacheGanacheFlexHStackElement{}

// An interface definition for the [GanacheGanacheFlexHStackElement] class.
type IGanacheGanacheFlexHStackElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheFlexHStackElement) Autorelease() GanacheGanacheFlexHStackElement {
	rv := objc.SendIfResponds[GanacheGanacheFlexHStackElement](g.ID, objc.Sel("autorelease"))
	return rv
}
