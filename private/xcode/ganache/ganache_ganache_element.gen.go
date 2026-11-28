// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheElement] class.
var (
	_GanacheGanacheElementClass     GanacheGanacheElementClass
	_GanacheGanacheElementClassOnce sync.Once
)

func getGanacheGanacheElementClass() GanacheGanacheElementClass {
	_GanacheGanacheElementClassOnce.Do(func() {
		_GanacheGanacheElementClass = GanacheGanacheElementClass{class: objc.GetClass("Ganache.GanacheElement")}
	})
	return _GanacheGanacheElementClass
}

// GetGanacheGanacheElementClass returns the class object for Ganache.GanacheElement.
func GetGanacheGanacheElementClass() GanacheGanacheElementClass {
	return getGanacheGanacheElementClass()
}

type GanacheGanacheElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheElementClass) Alloc() GanacheGanacheElement {
	rv := objc.SendIfResponds[GanacheGanacheElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheElement struct {
	objectivec.Object
}

// GanacheGanacheElementFromID constructs a [GanacheGanacheElement] from an objc.ID.
func GanacheGanacheElementFromID(id objc.ID) GanacheGanacheElement {
	return GanacheGanacheElement{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheElement implements IGanacheGanacheElement.
var _ IGanacheGanacheElement = GanacheGanacheElement{}

// An interface definition for the [GanacheGanacheElement] class.
type IGanacheGanacheElement interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheElement) Autorelease() GanacheGanacheElement {
	rv := objc.SendIfResponds[GanacheGanacheElement](g.ID, objc.Sel("autorelease"))
	return rv
}
