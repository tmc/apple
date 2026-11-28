// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheVSeparatorElement] class.
var (
	_GanacheVSeparatorElementClass     GanacheVSeparatorElementClass
	_GanacheVSeparatorElementClassOnce sync.Once
)

func getGanacheVSeparatorElementClass() GanacheVSeparatorElementClass {
	_GanacheVSeparatorElementClassOnce.Do(func() {
		_GanacheVSeparatorElementClass = GanacheVSeparatorElementClass{class: objc.GetClass("Ganache.VSeparatorElement")}
	})
	return _GanacheVSeparatorElementClass
}

// GetGanacheVSeparatorElementClass returns the class object for Ganache.VSeparatorElement.
func GetGanacheVSeparatorElementClass() GanacheVSeparatorElementClass {
	return getGanacheVSeparatorElementClass()
}

type GanacheVSeparatorElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheVSeparatorElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheVSeparatorElementClass) Alloc() GanacheVSeparatorElement {
	rv := objc.SendIfResponds[GanacheVSeparatorElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheVSeparatorElement struct {
	GanacheGanacheElement
}

// GanacheVSeparatorElementFromID constructs a [GanacheVSeparatorElement] from an objc.ID.
func GanacheVSeparatorElementFromID(id objc.ID) GanacheVSeparatorElement {
	return GanacheVSeparatorElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheVSeparatorElement implements IGanacheVSeparatorElement.
var _ IGanacheVSeparatorElement = GanacheVSeparatorElement{}

// An interface definition for the [GanacheVSeparatorElement] class.
type IGanacheVSeparatorElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheVSeparatorElement) Autorelease() GanacheVSeparatorElement {
	rv := objc.SendIfResponds[GanacheVSeparatorElement](g.ID, objc.Sel("autorelease"))
	return rv
}
