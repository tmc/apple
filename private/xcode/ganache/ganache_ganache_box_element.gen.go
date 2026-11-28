// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheBoxElement] class.
var (
	_GanacheGanacheBoxElementClass     GanacheGanacheBoxElementClass
	_GanacheGanacheBoxElementClassOnce sync.Once
)

func getGanacheGanacheBoxElementClass() GanacheGanacheBoxElementClass {
	_GanacheGanacheBoxElementClassOnce.Do(func() {
		_GanacheGanacheBoxElementClass = GanacheGanacheBoxElementClass{class: objc.GetClass("Ganache.GanacheBoxElement")}
	})
	return _GanacheGanacheBoxElementClass
}

// GetGanacheGanacheBoxElementClass returns the class object for Ganache.GanacheBoxElement.
func GetGanacheGanacheBoxElementClass() GanacheGanacheBoxElementClass {
	return getGanacheGanacheBoxElementClass()
}

type GanacheGanacheBoxElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheBoxElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheBoxElementClass) Alloc() GanacheGanacheBoxElement {
	rv := objc.SendIfResponds[GanacheGanacheBoxElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheBoxElement struct {
	GanacheGanacheElement
}

// GanacheGanacheBoxElementFromID constructs a [GanacheGanacheBoxElement] from an objc.ID.
func GanacheGanacheBoxElementFromID(id objc.ID) GanacheGanacheBoxElement {
	return GanacheGanacheBoxElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheBoxElement implements IGanacheGanacheBoxElement.
var _ IGanacheGanacheBoxElement = GanacheGanacheBoxElement{}

// An interface definition for the [GanacheGanacheBoxElement] class.
type IGanacheGanacheBoxElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheBoxElement) Autorelease() GanacheGanacheBoxElement {
	rv := objc.SendIfResponds[GanacheGanacheBoxElement](g.ID, objc.Sel("autorelease"))
	return rv
}
