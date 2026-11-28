// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheTableRowElement] class.
var (
	_GanacheGanacheTableRowElementClass     GanacheGanacheTableRowElementClass
	_GanacheGanacheTableRowElementClassOnce sync.Once
)

func getGanacheGanacheTableRowElementClass() GanacheGanacheTableRowElementClass {
	_GanacheGanacheTableRowElementClassOnce.Do(func() {
		_GanacheGanacheTableRowElementClass = GanacheGanacheTableRowElementClass{class: objc.GetClass("Ganache.GanacheTableRowElement")}
	})
	return _GanacheGanacheTableRowElementClass
}

// GetGanacheGanacheTableRowElementClass returns the class object for Ganache.GanacheTableRowElement.
func GetGanacheGanacheTableRowElementClass() GanacheGanacheTableRowElementClass {
	return getGanacheGanacheTableRowElementClass()
}

type GanacheGanacheTableRowElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheTableRowElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheTableRowElementClass) Alloc() GanacheGanacheTableRowElement {
	rv := objc.SendIfResponds[GanacheGanacheTableRowElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheTableRowElement struct {
	GanacheGanacheElement
}

// GanacheGanacheTableRowElementFromID constructs a [GanacheGanacheTableRowElement] from an objc.ID.
func GanacheGanacheTableRowElementFromID(id objc.ID) GanacheGanacheTableRowElement {
	return GanacheGanacheTableRowElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheTableRowElement implements IGanacheGanacheTableRowElement.
var _ IGanacheGanacheTableRowElement = GanacheGanacheTableRowElement{}

// An interface definition for the [GanacheGanacheTableRowElement] class.
type IGanacheGanacheTableRowElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheTableRowElement) Autorelease() GanacheGanacheTableRowElement {
	rv := objc.SendIfResponds[GanacheGanacheTableRowElement](g.ID, objc.Sel("autorelease"))
	return rv
}
