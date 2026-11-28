// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheZStackElement] class.
var (
	_GanacheGanacheZStackElementClass     GanacheGanacheZStackElementClass
	_GanacheGanacheZStackElementClassOnce sync.Once
)

func getGanacheGanacheZStackElementClass() GanacheGanacheZStackElementClass {
	_GanacheGanacheZStackElementClassOnce.Do(func() {
		_GanacheGanacheZStackElementClass = GanacheGanacheZStackElementClass{class: objc.GetClass("Ganache.GanacheZStackElement")}
	})
	return _GanacheGanacheZStackElementClass
}

// GetGanacheGanacheZStackElementClass returns the class object for Ganache.GanacheZStackElement.
func GetGanacheGanacheZStackElementClass() GanacheGanacheZStackElementClass {
	return getGanacheGanacheZStackElementClass()
}

type GanacheGanacheZStackElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheZStackElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheZStackElementClass) Alloc() GanacheGanacheZStackElement {
	rv := objc.SendIfResponds[GanacheGanacheZStackElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheZStackElement struct {
	GanacheGanacheElement
}

// GanacheGanacheZStackElementFromID constructs a [GanacheGanacheZStackElement] from an objc.ID.
func GanacheGanacheZStackElementFromID(id objc.ID) GanacheGanacheZStackElement {
	return GanacheGanacheZStackElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheZStackElement implements IGanacheGanacheZStackElement.
var _ IGanacheGanacheZStackElement = GanacheGanacheZStackElement{}

// An interface definition for the [GanacheGanacheZStackElement] class.
type IGanacheGanacheZStackElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheZStackElement) Autorelease() GanacheGanacheZStackElement {
	rv := objc.SendIfResponds[GanacheGanacheZStackElement](g.ID, objc.Sel("autorelease"))
	return rv
}
