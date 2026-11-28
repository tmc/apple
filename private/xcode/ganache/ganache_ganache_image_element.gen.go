// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheImageElement] class.
var (
	_GanacheGanacheImageElementClass     GanacheGanacheImageElementClass
	_GanacheGanacheImageElementClassOnce sync.Once
)

func getGanacheGanacheImageElementClass() GanacheGanacheImageElementClass {
	_GanacheGanacheImageElementClassOnce.Do(func() {
		_GanacheGanacheImageElementClass = GanacheGanacheImageElementClass{class: objc.GetClass("Ganache.GanacheImageElement")}
	})
	return _GanacheGanacheImageElementClass
}

// GetGanacheGanacheImageElementClass returns the class object for Ganache.GanacheImageElement.
func GetGanacheGanacheImageElementClass() GanacheGanacheImageElementClass {
	return getGanacheGanacheImageElementClass()
}

type GanacheGanacheImageElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheImageElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheImageElementClass) Alloc() GanacheGanacheImageElement {
	rv := objc.SendIfResponds[GanacheGanacheImageElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheImageElement struct {
	GanacheGanacheElement
}

// GanacheGanacheImageElementFromID constructs a [GanacheGanacheImageElement] from an objc.ID.
func GanacheGanacheImageElementFromID(id objc.ID) GanacheGanacheImageElement {
	return GanacheGanacheImageElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheImageElement implements IGanacheGanacheImageElement.
var _ IGanacheGanacheImageElement = GanacheGanacheImageElement{}

// An interface definition for the [GanacheGanacheImageElement] class.
type IGanacheGanacheImageElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheImageElement) Autorelease() GanacheGanacheImageElement {
	rv := objc.SendIfResponds[GanacheGanacheImageElement](g.ID, objc.Sel("autorelease"))
	return rv
}
