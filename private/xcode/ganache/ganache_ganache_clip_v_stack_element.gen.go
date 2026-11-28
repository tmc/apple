// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheClipVStackElement] class.
var (
	_GanacheGanacheClipVStackElementClass     GanacheGanacheClipVStackElementClass
	_GanacheGanacheClipVStackElementClassOnce sync.Once
)

func getGanacheGanacheClipVStackElementClass() GanacheGanacheClipVStackElementClass {
	_GanacheGanacheClipVStackElementClassOnce.Do(func() {
		_GanacheGanacheClipVStackElementClass = GanacheGanacheClipVStackElementClass{class: objc.GetClass("Ganache.GanacheClipVStackElement")}
	})
	return _GanacheGanacheClipVStackElementClass
}

// GetGanacheGanacheClipVStackElementClass returns the class object for Ganache.GanacheClipVStackElement.
func GetGanacheGanacheClipVStackElementClass() GanacheGanacheClipVStackElementClass {
	return getGanacheGanacheClipVStackElementClass()
}

type GanacheGanacheClipVStackElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheClipVStackElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheClipVStackElementClass) Alloc() GanacheGanacheClipVStackElement {
	rv := objc.SendIfResponds[GanacheGanacheClipVStackElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheClipVStackElement struct {
	GanacheGanacheElement
}

// GanacheGanacheClipVStackElementFromID constructs a [GanacheGanacheClipVStackElement] from an objc.ID.
func GanacheGanacheClipVStackElementFromID(id objc.ID) GanacheGanacheClipVStackElement {
	return GanacheGanacheClipVStackElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheClipVStackElement implements IGanacheGanacheClipVStackElement.
var _ IGanacheGanacheClipVStackElement = GanacheGanacheClipVStackElement{}

// An interface definition for the [GanacheGanacheClipVStackElement] class.
type IGanacheGanacheClipVStackElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheClipVStackElement) Autorelease() GanacheGanacheClipVStackElement {
	rv := objc.SendIfResponds[GanacheGanacheClipVStackElement](g.ID, objc.Sel("autorelease"))
	return rv
}
