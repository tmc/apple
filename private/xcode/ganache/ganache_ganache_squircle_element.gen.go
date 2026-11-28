// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheSquircleElement] class.
var (
	_GanacheGanacheSquircleElementClass     GanacheGanacheSquircleElementClass
	_GanacheGanacheSquircleElementClassOnce sync.Once
)

func getGanacheGanacheSquircleElementClass() GanacheGanacheSquircleElementClass {
	_GanacheGanacheSquircleElementClassOnce.Do(func() {
		_GanacheGanacheSquircleElementClass = GanacheGanacheSquircleElementClass{class: objc.GetClass("Ganache.GanacheSquircleElement")}
	})
	return _GanacheGanacheSquircleElementClass
}

// GetGanacheGanacheSquircleElementClass returns the class object for Ganache.GanacheSquircleElement.
func GetGanacheGanacheSquircleElementClass() GanacheGanacheSquircleElementClass {
	return getGanacheGanacheSquircleElementClass()
}

type GanacheGanacheSquircleElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheSquircleElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheSquircleElementClass) Alloc() GanacheGanacheSquircleElement {
	rv := objc.SendIfResponds[GanacheGanacheSquircleElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheSquircleElement struct {
	GanacheGanacheElement
}

// GanacheGanacheSquircleElementFromID constructs a [GanacheGanacheSquircleElement] from an objc.ID.
func GanacheGanacheSquircleElementFromID(id objc.ID) GanacheGanacheSquircleElement {
	return GanacheGanacheSquircleElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheSquircleElement implements IGanacheGanacheSquircleElement.
var _ IGanacheGanacheSquircleElement = GanacheGanacheSquircleElement{}

// An interface definition for the [GanacheGanacheSquircleElement] class.
type IGanacheGanacheSquircleElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheSquircleElement) Autorelease() GanacheGanacheSquircleElement {
	rv := objc.SendIfResponds[GanacheGanacheSquircleElement](g.ID, objc.Sel("autorelease"))
	return rv
}
