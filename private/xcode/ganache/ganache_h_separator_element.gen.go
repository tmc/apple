// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheHSeparatorElement] class.
var (
	_GanacheHSeparatorElementClass     GanacheHSeparatorElementClass
	_GanacheHSeparatorElementClassOnce sync.Once
)

func getGanacheHSeparatorElementClass() GanacheHSeparatorElementClass {
	_GanacheHSeparatorElementClassOnce.Do(func() {
		_GanacheHSeparatorElementClass = GanacheHSeparatorElementClass{class: objc.GetClass("Ganache.HSeparatorElement")}
	})
	return _GanacheHSeparatorElementClass
}

// GetGanacheHSeparatorElementClass returns the class object for Ganache.HSeparatorElement.
func GetGanacheHSeparatorElementClass() GanacheHSeparatorElementClass {
	return getGanacheHSeparatorElementClass()
}

type GanacheHSeparatorElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheHSeparatorElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheHSeparatorElementClass) Alloc() GanacheHSeparatorElement {
	rv := objc.SendIfResponds[GanacheHSeparatorElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheHSeparatorElement struct {
	GanacheGanacheElement
}

// GanacheHSeparatorElementFromID constructs a [GanacheHSeparatorElement] from an objc.ID.
func GanacheHSeparatorElementFromID(id objc.ID) GanacheHSeparatorElement {
	return GanacheHSeparatorElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheHSeparatorElement implements IGanacheHSeparatorElement.
var _ IGanacheHSeparatorElement = GanacheHSeparatorElement{}

// An interface definition for the [GanacheHSeparatorElement] class.
type IGanacheHSeparatorElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheHSeparatorElement) Autorelease() GanacheHSeparatorElement {
	rv := objc.SendIfResponds[GanacheHSeparatorElement](g.ID, objc.Sel("autorelease"))
	return rv
}
