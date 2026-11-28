// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheTableListElement] class.
var (
	_GanacheTableListElementClass     GanacheTableListElementClass
	_GanacheTableListElementClassOnce sync.Once
)

func getGanacheTableListElementClass() GanacheTableListElementClass {
	_GanacheTableListElementClassOnce.Do(func() {
		_GanacheTableListElementClass = GanacheTableListElementClass{class: objc.GetClass("_TtC7GanacheP33_EBDC2A639A0045C6C2F55459FAFDAA8323GanacheTableListElement")}
	})
	return _GanacheTableListElementClass
}

// GetGanacheTableListElementClass returns the class object for _TtC7GanacheP33_EBDC2A639A0045C6C2F55459FAFDAA8323GanacheTableListElement.
func GetGanacheTableListElementClass() GanacheTableListElementClass {
	return getGanacheTableListElementClass()
}

type GanacheTableListElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTableListElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTableListElementClass) Alloc() GanacheTableListElement {
	rv := objc.SendIfResponds[GanacheTableListElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTableListElement struct {
	GanacheGanacheElement
}

// GanacheTableListElementFromID constructs a [GanacheTableListElement] from an objc.ID.
func GanacheTableListElementFromID(id objc.ID) GanacheTableListElement {
	return GanacheTableListElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheTableListElement implements IGanacheTableListElement.
var _ IGanacheTableListElement = GanacheTableListElement{}

// An interface definition for the [GanacheTableListElement] class.
type IGanacheTableListElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTableListElement) Autorelease() GanacheTableListElement {
	rv := objc.SendIfResponds[GanacheTableListElement](g.ID, objc.Sel("autorelease"))
	return rv
}
