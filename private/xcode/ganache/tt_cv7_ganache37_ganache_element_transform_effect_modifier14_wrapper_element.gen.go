// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheElementTransformEffectModifierWrapperElement] class.
var (
	_GanacheElementTransformEffectModifierWrapperElementClass     GanacheElementTransformEffectModifierWrapperElementClass
	_GanacheElementTransformEffectModifierWrapperElementClassOnce sync.Once
)

func getGanacheElementTransformEffectModifierWrapperElementClass() GanacheElementTransformEffectModifierWrapperElementClass {
	_GanacheElementTransformEffectModifierWrapperElementClassOnce.Do(func() {
		_GanacheElementTransformEffectModifierWrapperElementClass = GanacheElementTransformEffectModifierWrapperElementClass{class: objc.GetClass("_TtCV7Ganache37GanacheElementTransformEffectModifier14WrapperElement")}
	})
	return _GanacheElementTransformEffectModifierWrapperElementClass
}

// GetGanacheElementTransformEffectModifierWrapperElementClass returns the class object for _TtCV7Ganache37GanacheElementTransformEffectModifier14WrapperElement.
func GetGanacheElementTransformEffectModifierWrapperElementClass() GanacheElementTransformEffectModifierWrapperElementClass {
	return getGanacheElementTransformEffectModifierWrapperElementClass()
}

type GanacheElementTransformEffectModifierWrapperElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheElementTransformEffectModifierWrapperElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheElementTransformEffectModifierWrapperElementClass) Alloc() GanacheElementTransformEffectModifierWrapperElement {
	rv := objc.SendIfResponds[GanacheElementTransformEffectModifierWrapperElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheElementTransformEffectModifierWrapperElement struct {
	GanacheGanacheElement
}

// GanacheElementTransformEffectModifierWrapperElementFromID constructs a [GanacheElementTransformEffectModifierWrapperElement] from an objc.ID.
func GanacheElementTransformEffectModifierWrapperElementFromID(id objc.ID) GanacheElementTransformEffectModifierWrapperElement {
	return GanacheElementTransformEffectModifierWrapperElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure GanacheElementTransformEffectModifierWrapperElement implements IGanacheElementTransformEffectModifierWrapperElement.
var _ IGanacheElementTransformEffectModifierWrapperElement = GanacheElementTransformEffectModifierWrapperElement{}

// An interface definition for the [GanacheElementTransformEffectModifierWrapperElement] class.
type IGanacheElementTransformEffectModifierWrapperElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheElementTransformEffectModifierWrapperElement) Autorelease() GanacheElementTransformEffectModifierWrapperElement {
	rv := objc.SendIfResponds[GanacheElementTransformEffectModifierWrapperElement](g.ID, objc.Sel("autorelease"))
	return rv
}
