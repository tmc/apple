// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheScrollableElement] class.
var (
	_GanacheGanacheScrollableElementClass     GanacheGanacheScrollableElementClass
	_GanacheGanacheScrollableElementClassOnce sync.Once
)

func getGanacheGanacheScrollableElementClass() GanacheGanacheScrollableElementClass {
	_GanacheGanacheScrollableElementClassOnce.Do(func() {
		_GanacheGanacheScrollableElementClass = GanacheGanacheScrollableElementClass{class: objc.GetClass("Ganache.GanacheScrollableElement")}
	})
	return _GanacheGanacheScrollableElementClass
}

// GetGanacheGanacheScrollableElementClass returns the class object for Ganache.GanacheScrollableElement.
func GetGanacheGanacheScrollableElementClass() GanacheGanacheScrollableElementClass {
	return getGanacheGanacheScrollableElementClass()
}

type GanacheGanacheScrollableElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheScrollableElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheScrollableElementClass) Alloc() GanacheGanacheScrollableElement {
	rv := objc.SendIfResponds[GanacheGanacheScrollableElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheGanacheScrollableElement.ScrollViewBoundsDidChange]
type GanacheGanacheScrollableElement struct {
	GanacheGanacheElement
}

// GanacheGanacheScrollableElementFromID constructs a [GanacheGanacheScrollableElement] from an objc.ID.
func GanacheGanacheScrollableElementFromID(id objc.ID) GanacheGanacheScrollableElement {
	return GanacheGanacheScrollableElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheScrollableElement implements IGanacheGanacheScrollableElement.
var _ IGanacheGanacheScrollableElement = GanacheGanacheScrollableElement{}

// An interface definition for the [GanacheGanacheScrollableElement] class.
//
// # Methods
//
//   - [IGanacheGanacheScrollableElement.ScrollViewBoundsDidChange]
type IGanacheGanacheScrollableElement interface {
	IGanacheGanacheElement

	// Topic: Methods

	ScrollViewBoundsDidChange(change objectivec.IObject)
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheScrollableElement) Autorelease() GanacheGanacheScrollableElement {
	rv := objc.SendIfResponds[GanacheGanacheScrollableElement](g.ID, objc.Sel("autorelease"))
	return rv
}

func (g GanacheGanacheScrollableElement) ScrollViewBoundsDidChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("scrollViewBoundsDidChange:"), change)
}
