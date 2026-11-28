// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheTableElement] class.
var (
	_GanacheGanacheTableElementClass     GanacheGanacheTableElementClass
	_GanacheGanacheTableElementClassOnce sync.Once
)

func getGanacheGanacheTableElementClass() GanacheGanacheTableElementClass {
	_GanacheGanacheTableElementClassOnce.Do(func() {
		_GanacheGanacheTableElementClass = GanacheGanacheTableElementClass{class: objc.GetClass("Ganache.GanacheTableElement")}
	})
	return _GanacheGanacheTableElementClass
}

// GetGanacheGanacheTableElementClass returns the class object for Ganache.GanacheTableElement.
func GetGanacheGanacheTableElementClass() GanacheGanacheTableElementClass {
	return getGanacheGanacheTableElementClass()
}

type GanacheGanacheTableElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheTableElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheTableElementClass) Alloc() GanacheGanacheTableElement {
	rv := objc.SendIfResponds[GanacheGanacheTableElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheGanacheTableElement.ScrollViewBoundsDidChange]
type GanacheGanacheTableElement struct {
	GanacheGanacheElement
}

// GanacheGanacheTableElementFromID constructs a [GanacheGanacheTableElement] from an objc.ID.
func GanacheGanacheTableElementFromID(id objc.ID) GanacheGanacheTableElement {
	return GanacheGanacheTableElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheTableElement implements IGanacheGanacheTableElement.
var _ IGanacheGanacheTableElement = GanacheGanacheTableElement{}

// An interface definition for the [GanacheGanacheTableElement] class.
//
// # Methods
//
//   - [IGanacheGanacheTableElement.ScrollViewBoundsDidChange]
type IGanacheGanacheTableElement interface {
	IGanacheGanacheElement

	// Topic: Methods

	ScrollViewBoundsDidChange(change objectivec.IObject)
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheTableElement) Autorelease() GanacheGanacheTableElement {
	rv := objc.SendIfResponds[GanacheGanacheTableElement](g.ID, objc.Sel("autorelease"))
	return rv
}

func (g GanacheGanacheTableElement) ScrollViewBoundsDidChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("scrollViewBoundsDidChange:"), change)
}
