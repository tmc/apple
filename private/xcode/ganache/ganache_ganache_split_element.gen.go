// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheSplitElement] class.
var (
	_GanacheGanacheSplitElementClass     GanacheGanacheSplitElementClass
	_GanacheGanacheSplitElementClassOnce sync.Once
)

func getGanacheGanacheSplitElementClass() GanacheGanacheSplitElementClass {
	_GanacheGanacheSplitElementClassOnce.Do(func() {
		_GanacheGanacheSplitElementClass = GanacheGanacheSplitElementClass{class: objc.GetClass("Ganache.GanacheSplitElement")}
	})
	return _GanacheGanacheSplitElementClass
}

// GetGanacheGanacheSplitElementClass returns the class object for Ganache.GanacheSplitElement.
func GetGanacheGanacheSplitElementClass() GanacheGanacheSplitElementClass {
	return getGanacheGanacheSplitElementClass()
}

type GanacheGanacheSplitElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheSplitElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheSplitElementClass) Alloc() GanacheGanacheSplitElement {
	rv := objc.SendIfResponds[GanacheGanacheSplitElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheSplitElement struct {
	GanacheGanacheElement
}

// GanacheGanacheSplitElementFromID constructs a [GanacheGanacheSplitElement] from an objc.ID.
func GanacheGanacheSplitElementFromID(id objc.ID) GanacheGanacheSplitElement {
	return GanacheGanacheSplitElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheSplitElement implements IGanacheGanacheSplitElement.
var _ IGanacheGanacheSplitElement = GanacheGanacheSplitElement{}

// An interface definition for the [GanacheGanacheSplitElement] class.
type IGanacheGanacheSplitElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheSplitElement) Autorelease() GanacheGanacheSplitElement {
	rv := objc.SendIfResponds[GanacheGanacheSplitElement](g.ID, objc.Sel("autorelease"))
	return rv
}
