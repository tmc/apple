// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheTextElement] class.
var (
	_GanacheGanacheTextElementClass     GanacheGanacheTextElementClass
	_GanacheGanacheTextElementClassOnce sync.Once
)

func getGanacheGanacheTextElementClass() GanacheGanacheTextElementClass {
	_GanacheGanacheTextElementClassOnce.Do(func() {
		_GanacheGanacheTextElementClass = GanacheGanacheTextElementClass{class: objc.GetClass("Ganache.GanacheTextElement")}
	})
	return _GanacheGanacheTextElementClass
}

// GetGanacheGanacheTextElementClass returns the class object for Ganache.GanacheTextElement.
func GetGanacheGanacheTextElementClass() GanacheGanacheTextElementClass {
	return getGanacheGanacheTextElementClass()
}

type GanacheGanacheTextElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheTextElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheTextElementClass) Alloc() GanacheGanacheTextElement {
	rv := objc.SendIfResponds[GanacheGanacheTextElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheTextElement struct {
	GanacheGanacheElement
}

// GanacheGanacheTextElementFromID constructs a [GanacheGanacheTextElement] from an objc.ID.
func GanacheGanacheTextElementFromID(id objc.ID) GanacheGanacheTextElement {
	return GanacheGanacheTextElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheTextElement implements IGanacheGanacheTextElement.
var _ IGanacheGanacheTextElement = GanacheGanacheTextElement{}

// An interface definition for the [GanacheGanacheTextElement] class.
type IGanacheGanacheTextElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheTextElement) Autorelease() GanacheGanacheTextElement {
	rv := objc.SendIfResponds[GanacheGanacheTextElement](g.ID, objc.Sel("autorelease"))
	return rv
}
