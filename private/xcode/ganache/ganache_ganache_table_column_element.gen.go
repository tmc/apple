// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheTableColumnElement] class.
var (
	_GanacheGanacheTableColumnElementClass     GanacheGanacheTableColumnElementClass
	_GanacheGanacheTableColumnElementClassOnce sync.Once
)

func getGanacheGanacheTableColumnElementClass() GanacheGanacheTableColumnElementClass {
	_GanacheGanacheTableColumnElementClassOnce.Do(func() {
		_GanacheGanacheTableColumnElementClass = GanacheGanacheTableColumnElementClass{class: objc.GetClass("Ganache.GanacheTableColumnElement")}
	})
	return _GanacheGanacheTableColumnElementClass
}

// GetGanacheGanacheTableColumnElementClass returns the class object for Ganache.GanacheTableColumnElement.
func GetGanacheGanacheTableColumnElementClass() GanacheGanacheTableColumnElementClass {
	return getGanacheGanacheTableColumnElementClass()
}

type GanacheGanacheTableColumnElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheTableColumnElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheTableColumnElementClass) Alloc() GanacheGanacheTableColumnElement {
	rv := objc.SendIfResponds[GanacheGanacheTableColumnElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheTableColumnElement struct {
	GanacheGanacheElement
}

// GanacheGanacheTableColumnElementFromID constructs a [GanacheGanacheTableColumnElement] from an objc.ID.
func GanacheGanacheTableColumnElementFromID(id objc.ID) GanacheGanacheTableColumnElement {
	return GanacheGanacheTableColumnElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheTableColumnElement implements IGanacheGanacheTableColumnElement.
var _ IGanacheGanacheTableColumnElement = GanacheGanacheTableColumnElement{}

// An interface definition for the [GanacheGanacheTableColumnElement] class.
type IGanacheGanacheTableColumnElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheTableColumnElement) Autorelease() GanacheGanacheTableColumnElement {
	rv := objc.SendIfResponds[GanacheGanacheTableColumnElement](g.ID, objc.Sel("autorelease"))
	return rv
}
