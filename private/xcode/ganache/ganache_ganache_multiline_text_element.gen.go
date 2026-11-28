// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheGanacheMultilineTextElement] class.
var (
	_GanacheGanacheMultilineTextElementClass     GanacheGanacheMultilineTextElementClass
	_GanacheGanacheMultilineTextElementClassOnce sync.Once
)

func getGanacheGanacheMultilineTextElementClass() GanacheGanacheMultilineTextElementClass {
	_GanacheGanacheMultilineTextElementClassOnce.Do(func() {
		_GanacheGanacheMultilineTextElementClass = GanacheGanacheMultilineTextElementClass{class: objc.GetClass("Ganache.GanacheMultilineTextElement")}
	})
	return _GanacheGanacheMultilineTextElementClass
}

// GetGanacheGanacheMultilineTextElementClass returns the class object for Ganache.GanacheMultilineTextElement.
func GetGanacheGanacheMultilineTextElementClass() GanacheGanacheMultilineTextElementClass {
	return getGanacheGanacheMultilineTextElementClass()
}

type GanacheGanacheMultilineTextElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheMultilineTextElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheMultilineTextElementClass) Alloc() GanacheGanacheMultilineTextElement {
	rv := objc.SendIfResponds[GanacheGanacheMultilineTextElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheMultilineTextElement struct {
	GanacheGanacheElement
}

// GanacheGanacheMultilineTextElementFromID constructs a [GanacheGanacheMultilineTextElement] from an objc.ID.
func GanacheGanacheMultilineTextElementFromID(id objc.ID) GanacheGanacheMultilineTextElement {
	return GanacheGanacheMultilineTextElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheGanacheMultilineTextElement implements IGanacheGanacheMultilineTextElement.
var _ IGanacheGanacheMultilineTextElement = GanacheGanacheMultilineTextElement{}

// An interface definition for the [GanacheGanacheMultilineTextElement] class.
type IGanacheGanacheMultilineTextElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheMultilineTextElement) Autorelease() GanacheGanacheMultilineTextElement {
	rv := objc.SendIfResponds[GanacheGanacheMultilineTextElement](g.ID, objc.Sel("autorelease"))
	return rv
}
