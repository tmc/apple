// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheTabularElement] class.
var (
	_GanacheGanacheTabularElementClass     GanacheGanacheTabularElementClass
	_GanacheGanacheTabularElementClassOnce sync.Once
)

func getGanacheGanacheTabularElementClass() GanacheGanacheTabularElementClass {
	_GanacheGanacheTabularElementClassOnce.Do(func() {
		_GanacheGanacheTabularElementClass = GanacheGanacheTabularElementClass{class: objc.GetClass("Ganache.GanacheTabularElement")}
	})
	return _GanacheGanacheTabularElementClass
}

// GetGanacheGanacheTabularElementClass returns the class object for Ganache.GanacheTabularElement.
func GetGanacheGanacheTabularElementClass() GanacheGanacheTabularElementClass {
	return getGanacheGanacheTabularElementClass()
}

type GanacheGanacheTabularElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheTabularElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheTabularElementClass) Alloc() GanacheGanacheTabularElement {
	rv := objc.SendIfResponds[GanacheGanacheTabularElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheTabularElement struct {
	GanacheGanacheElement
}

// GanacheGanacheTabularElementFromID constructs a [GanacheGanacheTabularElement] from an objc.ID.
func GanacheGanacheTabularElementFromID(id objc.ID) GanacheGanacheTabularElement {
	return GanacheGanacheTabularElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheTabularElement implements IGanacheGanacheTabularElement.
var _ IGanacheGanacheTabularElement = GanacheGanacheTabularElement{}

// An interface definition for the [GanacheGanacheTabularElement] class.
type IGanacheGanacheTabularElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheTabularElement) Autorelease() GanacheGanacheTabularElement {
	rv := objc.SendIfResponds[GanacheGanacheTabularElement](g.ID, objc.Sel("autorelease"))
	return rv
}
