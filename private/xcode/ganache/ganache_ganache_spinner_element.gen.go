// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheSpinnerElement] class.
var (
	_GanacheGanacheSpinnerElementClass     GanacheGanacheSpinnerElementClass
	_GanacheGanacheSpinnerElementClassOnce sync.Once
)

func getGanacheGanacheSpinnerElementClass() GanacheGanacheSpinnerElementClass {
	_GanacheGanacheSpinnerElementClassOnce.Do(func() {
		_GanacheGanacheSpinnerElementClass = GanacheGanacheSpinnerElementClass{class: objc.GetClass("Ganache.GanacheSpinnerElement")}
	})
	return _GanacheGanacheSpinnerElementClass
}

// GetGanacheGanacheSpinnerElementClass returns the class object for Ganache.GanacheSpinnerElement.
func GetGanacheGanacheSpinnerElementClass() GanacheGanacheSpinnerElementClass {
	return getGanacheGanacheSpinnerElementClass()
}

type GanacheGanacheSpinnerElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheSpinnerElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheSpinnerElementClass) Alloc() GanacheGanacheSpinnerElement {
	rv := objc.SendIfResponds[GanacheGanacheSpinnerElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheSpinnerElement struct {
	GanacheGanacheElement
}

// GanacheGanacheSpinnerElementFromID constructs a [GanacheGanacheSpinnerElement] from an objc.ID.
func GanacheGanacheSpinnerElementFromID(id objc.ID) GanacheGanacheSpinnerElement {
	return GanacheGanacheSpinnerElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheSpinnerElement implements IGanacheGanacheSpinnerElement.
var _ IGanacheGanacheSpinnerElement = GanacheGanacheSpinnerElement{}

// An interface definition for the [GanacheGanacheSpinnerElement] class.
type IGanacheGanacheSpinnerElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheSpinnerElement) Autorelease() GanacheGanacheSpinnerElement {
	rv := objc.SendIfResponds[GanacheGanacheSpinnerElement](g.ID, objc.Sel("autorelease"))
	return rv
}
