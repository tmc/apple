// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheElementFlexModifierWrapperElement] class.
var (
	_GanacheElementFlexModifierWrapperElementClass     GanacheElementFlexModifierWrapperElementClass
	_GanacheElementFlexModifierWrapperElementClassOnce sync.Once
)

func getGanacheElementFlexModifierWrapperElementClass() GanacheElementFlexModifierWrapperElementClass {
	_GanacheElementFlexModifierWrapperElementClassOnce.Do(func() {
		_GanacheElementFlexModifierWrapperElementClass = GanacheElementFlexModifierWrapperElementClass{class: objc.GetClass("_TtCV7Ganache26GanacheElementFlexModifier14WrapperElement")}
	})
	return _GanacheElementFlexModifierWrapperElementClass
}

// GetGanacheElementFlexModifierWrapperElementClass returns the class object for _TtCV7Ganache26GanacheElementFlexModifier14WrapperElement.
func GetGanacheElementFlexModifierWrapperElementClass() GanacheElementFlexModifierWrapperElementClass {
	return getGanacheElementFlexModifierWrapperElementClass()
}

type GanacheElementFlexModifierWrapperElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheElementFlexModifierWrapperElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheElementFlexModifierWrapperElementClass) Alloc() GanacheElementFlexModifierWrapperElement {
	rv := objc.SendIfResponds[GanacheElementFlexModifierWrapperElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheElementFlexModifierWrapperElement struct {
	GanacheGanacheElement
}

// GanacheElementFlexModifierWrapperElementFromID constructs a [GanacheElementFlexModifierWrapperElement] from an objc.ID.
func GanacheElementFlexModifierWrapperElementFromID(id objc.ID) GanacheElementFlexModifierWrapperElement {
	return GanacheElementFlexModifierWrapperElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheElementFlexModifierWrapperElement implements IGanacheElementFlexModifierWrapperElement.
var _ IGanacheElementFlexModifierWrapperElement = GanacheElementFlexModifierWrapperElement{}

// An interface definition for the [GanacheElementFlexModifierWrapperElement] class.
type IGanacheElementFlexModifierWrapperElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheElementFlexModifierWrapperElement) Autorelease() GanacheElementFlexModifierWrapperElement {
	rv := objc.SendIfResponds[GanacheElementFlexModifierWrapperElement](g.ID, objc.Sel("autorelease"))
	return rv
}
