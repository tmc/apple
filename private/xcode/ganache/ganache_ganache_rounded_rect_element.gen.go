// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheRoundedRectElement] class.
var (
	_GanacheGanacheRoundedRectElementClass     GanacheGanacheRoundedRectElementClass
	_GanacheGanacheRoundedRectElementClassOnce sync.Once
)

func getGanacheGanacheRoundedRectElementClass() GanacheGanacheRoundedRectElementClass {
	_GanacheGanacheRoundedRectElementClassOnce.Do(func() {
		_GanacheGanacheRoundedRectElementClass = GanacheGanacheRoundedRectElementClass{class: objc.GetClass("Ganache.GanacheRoundedRectElement")}
	})
	return _GanacheGanacheRoundedRectElementClass
}

// GetGanacheGanacheRoundedRectElementClass returns the class object for Ganache.GanacheRoundedRectElement.
func GetGanacheGanacheRoundedRectElementClass() GanacheGanacheRoundedRectElementClass {
	return getGanacheGanacheRoundedRectElementClass()
}

type GanacheGanacheRoundedRectElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheRoundedRectElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheRoundedRectElementClass) Alloc() GanacheGanacheRoundedRectElement {
	rv := objc.SendIfResponds[GanacheGanacheRoundedRectElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheRoundedRectElement struct {
	GanacheGanacheElement
}

// GanacheGanacheRoundedRectElementFromID constructs a [GanacheGanacheRoundedRectElement] from an objc.ID.
func GanacheGanacheRoundedRectElementFromID(id objc.ID) GanacheGanacheRoundedRectElement {
	return GanacheGanacheRoundedRectElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheRoundedRectElement implements IGanacheGanacheRoundedRectElement.
var _ IGanacheGanacheRoundedRectElement = GanacheGanacheRoundedRectElement{}

// An interface definition for the [GanacheGanacheRoundedRectElement] class.
type IGanacheGanacheRoundedRectElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheRoundedRectElement) Autorelease() GanacheGanacheRoundedRectElement {
	rv := objc.SendIfResponds[GanacheGanacheRoundedRectElement](g.ID, objc.Sel("autorelease"))
	return rv
}
