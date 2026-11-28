// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheElementFrameModifierWrapperElement] class.
var (
	_GanacheElementFrameModifierWrapperElementClass     GanacheElementFrameModifierWrapperElementClass
	_GanacheElementFrameModifierWrapperElementClassOnce sync.Once
)

func getGanacheElementFrameModifierWrapperElementClass() GanacheElementFrameModifierWrapperElementClass {
	_GanacheElementFrameModifierWrapperElementClassOnce.Do(func() {
		_GanacheElementFrameModifierWrapperElementClass = GanacheElementFrameModifierWrapperElementClass{class: objc.GetClass("_TtCV7Ganache27GanacheElementFrameModifier14WrapperElement")}
	})
	return _GanacheElementFrameModifierWrapperElementClass
}

// GetGanacheElementFrameModifierWrapperElementClass returns the class object for _TtCV7Ganache27GanacheElementFrameModifier14WrapperElement.
func GetGanacheElementFrameModifierWrapperElementClass() GanacheElementFrameModifierWrapperElementClass {
	return getGanacheElementFrameModifierWrapperElementClass()
}

type GanacheElementFrameModifierWrapperElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheElementFrameModifierWrapperElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheElementFrameModifierWrapperElementClass) Alloc() GanacheElementFrameModifierWrapperElement {
	rv := objc.SendIfResponds[GanacheElementFrameModifierWrapperElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheElementFrameModifierWrapperElement struct {
	GanacheGanacheElement
}

// GanacheElementFrameModifierWrapperElementFromID constructs a [GanacheElementFrameModifierWrapperElement] from an objc.ID.
func GanacheElementFrameModifierWrapperElementFromID(id objc.ID) GanacheElementFrameModifierWrapperElement {
	return GanacheElementFrameModifierWrapperElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheElementFrameModifierWrapperElement implements IGanacheElementFrameModifierWrapperElement.
var _ IGanacheElementFrameModifierWrapperElement = GanacheElementFrameModifierWrapperElement{}

// An interface definition for the [GanacheElementFrameModifierWrapperElement] class.
type IGanacheElementFrameModifierWrapperElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheElementFrameModifierWrapperElement) Autorelease() GanacheElementFrameModifierWrapperElement {
	rv := objc.SendIfResponds[GanacheElementFrameModifierWrapperElement](g.ID, objc.Sel("autorelease"))
	return rv
}
