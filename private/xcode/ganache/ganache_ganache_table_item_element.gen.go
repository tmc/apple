// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheTableItemElement] class.
var (
	_GanacheGanacheTableItemElementClass     GanacheGanacheTableItemElementClass
	_GanacheGanacheTableItemElementClassOnce sync.Once
)

func getGanacheGanacheTableItemElementClass() GanacheGanacheTableItemElementClass {
	_GanacheGanacheTableItemElementClassOnce.Do(func() {
		_GanacheGanacheTableItemElementClass = GanacheGanacheTableItemElementClass{class: objc.GetClass("Ganache.GanacheTableItemElement")}
	})
	return _GanacheGanacheTableItemElementClass
}

// GetGanacheGanacheTableItemElementClass returns the class object for Ganache.GanacheTableItemElement.
func GetGanacheGanacheTableItemElementClass() GanacheGanacheTableItemElementClass {
	return getGanacheGanacheTableItemElementClass()
}

type GanacheGanacheTableItemElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheTableItemElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheTableItemElementClass) Alloc() GanacheGanacheTableItemElement {
	rv := objc.SendIfResponds[GanacheGanacheTableItemElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheTableItemElement struct {
	GanacheGanacheElement
}

// GanacheGanacheTableItemElementFromID constructs a [GanacheGanacheTableItemElement] from an objc.ID.
func GanacheGanacheTableItemElementFromID(id objc.ID) GanacheGanacheTableItemElement {
	return GanacheGanacheTableItemElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheTableItemElement implements IGanacheGanacheTableItemElement.
var _ IGanacheGanacheTableItemElement = GanacheGanacheTableItemElement{}

// An interface definition for the [GanacheGanacheTableItemElement] class.
type IGanacheGanacheTableItemElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheTableItemElement) Autorelease() GanacheGanacheTableItemElement {
	rv := objc.SendIfResponds[GanacheGanacheTableItemElement](g.ID, objc.Sel("autorelease"))
	return rv
}
