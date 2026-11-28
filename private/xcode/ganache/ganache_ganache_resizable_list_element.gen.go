// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheResizableListElement] class.
var (
	_GanacheGanacheResizableListElementClass     GanacheGanacheResizableListElementClass
	_GanacheGanacheResizableListElementClassOnce sync.Once
)

func getGanacheGanacheResizableListElementClass() GanacheGanacheResizableListElementClass {
	_GanacheGanacheResizableListElementClassOnce.Do(func() {
		_GanacheGanacheResizableListElementClass = GanacheGanacheResizableListElementClass{class: objc.GetClass("Ganache.GanacheResizableListElement")}
	})
	return _GanacheGanacheResizableListElementClass
}

// GetGanacheGanacheResizableListElementClass returns the class object for Ganache.GanacheResizableListElement.
func GetGanacheGanacheResizableListElementClass() GanacheGanacheResizableListElementClass {
	return getGanacheGanacheResizableListElementClass()
}

type GanacheGanacheResizableListElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheResizableListElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheResizableListElementClass) Alloc() GanacheGanacheResizableListElement {
	rv := objc.SendIfResponds[GanacheGanacheResizableListElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheGanacheResizableListElement.ScrollViewBoundsDidChange]
type GanacheGanacheResizableListElement struct {
	GanacheGanacheElement
}

// GanacheGanacheResizableListElementFromID constructs a [GanacheGanacheResizableListElement] from an objc.ID.
func GanacheGanacheResizableListElementFromID(id objc.ID) GanacheGanacheResizableListElement {
	return GanacheGanacheResizableListElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheResizableListElement implements IGanacheGanacheResizableListElement.
var _ IGanacheGanacheResizableListElement = GanacheGanacheResizableListElement{}

// An interface definition for the [GanacheGanacheResizableListElement] class.
//
// # Methods
//
//   - [IGanacheGanacheResizableListElement.ScrollViewBoundsDidChange]
type IGanacheGanacheResizableListElement interface {
	IGanacheGanacheElement

	// Topic: Methods

	ScrollViewBoundsDidChange(change objectivec.IObject)
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheResizableListElement) Autorelease() GanacheGanacheResizableListElement {
	rv := objc.SendIfResponds[GanacheGanacheResizableListElement](g.ID, objc.Sel("autorelease"))
	return rv
}

func (g GanacheGanacheResizableListElement) ScrollViewBoundsDidChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("scrollViewBoundsDidChange:"), change)
}
