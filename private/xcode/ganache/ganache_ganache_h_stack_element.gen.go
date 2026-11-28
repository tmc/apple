// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheHStackElement] class.
var (
	_GanacheGanacheHStackElementClass     GanacheGanacheHStackElementClass
	_GanacheGanacheHStackElementClassOnce sync.Once
)

func getGanacheGanacheHStackElementClass() GanacheGanacheHStackElementClass {
	_GanacheGanacheHStackElementClassOnce.Do(func() {
		_GanacheGanacheHStackElementClass = GanacheGanacheHStackElementClass{class: objc.GetClass("Ganache.GanacheHStackElement")}
	})
	return _GanacheGanacheHStackElementClass
}

// GetGanacheGanacheHStackElementClass returns the class object for Ganache.GanacheHStackElement.
func GetGanacheGanacheHStackElementClass() GanacheGanacheHStackElementClass {
	return getGanacheGanacheHStackElementClass()
}

type GanacheGanacheHStackElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheHStackElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheHStackElementClass) Alloc() GanacheGanacheHStackElement {
	rv := objc.SendIfResponds[GanacheGanacheHStackElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheHStackElement struct {
	GanacheGanacheElement
}

// GanacheGanacheHStackElementFromID constructs a [GanacheGanacheHStackElement] from an objc.ID.
func GanacheGanacheHStackElementFromID(id objc.ID) GanacheGanacheHStackElement {
	return GanacheGanacheHStackElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheHStackElement implements IGanacheGanacheHStackElement.
var _ IGanacheGanacheHStackElement = GanacheGanacheHStackElement{}

// An interface definition for the [GanacheGanacheHStackElement] class.
type IGanacheGanacheHStackElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheHStackElement) Autorelease() GanacheGanacheHStackElement {
	rv := objc.SendIfResponds[GanacheGanacheHStackElement](g.ID, objc.Sel("autorelease"))
	return rv
}
