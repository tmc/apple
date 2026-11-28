// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheElementScissorModifierWrapperElement] class.
var (
	_GanacheElementScissorModifierWrapperElementClass     GanacheElementScissorModifierWrapperElementClass
	_GanacheElementScissorModifierWrapperElementClassOnce sync.Once
)

func getGanacheElementScissorModifierWrapperElementClass() GanacheElementScissorModifierWrapperElementClass {
	_GanacheElementScissorModifierWrapperElementClassOnce.Do(func() {
		_GanacheElementScissorModifierWrapperElementClass = GanacheElementScissorModifierWrapperElementClass{class: objc.GetClass("_TtCV7Ganache29GanacheElementScissorModifier14WrapperElement")}
	})
	return _GanacheElementScissorModifierWrapperElementClass
}

// GetGanacheElementScissorModifierWrapperElementClass returns the class object for _TtCV7Ganache29GanacheElementScissorModifier14WrapperElement.
func GetGanacheElementScissorModifierWrapperElementClass() GanacheElementScissorModifierWrapperElementClass {
	return getGanacheElementScissorModifierWrapperElementClass()
}

type GanacheElementScissorModifierWrapperElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheElementScissorModifierWrapperElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheElementScissorModifierWrapperElementClass) Alloc() GanacheElementScissorModifierWrapperElement {
	rv := objc.SendIfResponds[GanacheElementScissorModifierWrapperElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheElementScissorModifierWrapperElement struct {
	GanacheGanacheElement
}

// GanacheElementScissorModifierWrapperElementFromID constructs a [GanacheElementScissorModifierWrapperElement] from an objc.ID.
func GanacheElementScissorModifierWrapperElementFromID(id objc.ID) GanacheElementScissorModifierWrapperElement {
	return GanacheElementScissorModifierWrapperElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheElementScissorModifierWrapperElement implements IGanacheElementScissorModifierWrapperElement.
var _ IGanacheElementScissorModifierWrapperElement = GanacheElementScissorModifierWrapperElement{}

// An interface definition for the [GanacheElementScissorModifierWrapperElement] class.
type IGanacheElementScissorModifierWrapperElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheElementScissorModifierWrapperElement) Autorelease() GanacheElementScissorModifierWrapperElement {
	rv := objc.SendIfResponds[GanacheElementScissorModifierWrapperElement](g.ID, objc.Sel("autorelease"))
	return rv
}
