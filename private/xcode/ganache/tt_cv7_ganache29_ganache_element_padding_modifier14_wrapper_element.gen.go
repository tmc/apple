// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheElementPaddingModifierWrapperElement] class.
var (
	_GanacheElementPaddingModifierWrapperElementClass     GanacheElementPaddingModifierWrapperElementClass
	_GanacheElementPaddingModifierWrapperElementClassOnce sync.Once
)

func getGanacheElementPaddingModifierWrapperElementClass() GanacheElementPaddingModifierWrapperElementClass {
	_GanacheElementPaddingModifierWrapperElementClassOnce.Do(func() {
		_GanacheElementPaddingModifierWrapperElementClass = GanacheElementPaddingModifierWrapperElementClass{class: objc.GetClass("_TtCV7Ganache29GanacheElementPaddingModifier14WrapperElement")}
	})
	return _GanacheElementPaddingModifierWrapperElementClass
}

// GetGanacheElementPaddingModifierWrapperElementClass returns the class object for _TtCV7Ganache29GanacheElementPaddingModifier14WrapperElement.
func GetGanacheElementPaddingModifierWrapperElementClass() GanacheElementPaddingModifierWrapperElementClass {
	return getGanacheElementPaddingModifierWrapperElementClass()
}

type GanacheElementPaddingModifierWrapperElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheElementPaddingModifierWrapperElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheElementPaddingModifierWrapperElementClass) Alloc() GanacheElementPaddingModifierWrapperElement {
	rv := objc.SendIfResponds[GanacheElementPaddingModifierWrapperElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheElementPaddingModifierWrapperElement struct {
	GanacheGanacheElement
}

// GanacheElementPaddingModifierWrapperElementFromID constructs a [GanacheElementPaddingModifierWrapperElement] from an objc.ID.
func GanacheElementPaddingModifierWrapperElementFromID(id objc.ID) GanacheElementPaddingModifierWrapperElement {
	return GanacheElementPaddingModifierWrapperElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheElementPaddingModifierWrapperElement implements IGanacheElementPaddingModifierWrapperElement.
var _ IGanacheElementPaddingModifierWrapperElement = GanacheElementPaddingModifierWrapperElement{}

// An interface definition for the [GanacheElementPaddingModifierWrapperElement] class.
type IGanacheElementPaddingModifierWrapperElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheElementPaddingModifierWrapperElement) Autorelease() GanacheElementPaddingModifierWrapperElement {
	rv := objc.SendIfResponds[GanacheElementPaddingModifierWrapperElement](g.ID, objc.Sel("autorelease"))
	return rv
}
