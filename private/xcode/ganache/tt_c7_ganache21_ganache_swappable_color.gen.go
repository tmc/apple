// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheSwappableColor] class.
var (
	_GanacheSwappableColorClass     GanacheSwappableColorClass
	_GanacheSwappableColorClassOnce sync.Once
)

func getGanacheSwappableColorClass() GanacheSwappableColorClass {
	_GanacheSwappableColorClassOnce.Do(func() {
		_GanacheSwappableColorClass = GanacheSwappableColorClass{class: objc.GetClass("_TtC7Ganache21GanacheSwappableColor")}
	})
	return _GanacheSwappableColorClass
}

// GetGanacheSwappableColorClass returns the class object for _TtC7Ganache21GanacheSwappableColor.
func GetGanacheSwappableColorClass() GanacheSwappableColorClass {
	return getGanacheSwappableColorClass()
}

type GanacheSwappableColorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheSwappableColorClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheSwappableColorClass) Alloc() GanacheSwappableColor {
	rv := objc.SendIfResponds[GanacheSwappableColor](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheSwappableColor struct {
	objectivec.Object
}

// GanacheSwappableColorFromID constructs a [GanacheSwappableColor] from an objc.ID.
func GanacheSwappableColorFromID(id objc.ID) GanacheSwappableColor {
	return GanacheSwappableColor{objectivec.Object{ID: id}}
}

// NOTE: GanacheSwappableColor struct embeds objectivec.Object (parent type unavailable) but
// IGanacheSwappableColor embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheSwappableColor] class.
type IGanacheSwappableColor interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheSwappableColor) Init() GanacheSwappableColor {
	rv := objc.SendIfResponds[GanacheSwappableColor](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheSwappableColor) Autorelease() GanacheSwappableColor {
	rv := objc.SendIfResponds[GanacheSwappableColor](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheSwappableColor creates a new GanacheSwappableColor instance.
func NewGanacheSwappableColor() GanacheSwappableColor {
	class := getGanacheSwappableColorClass()
	rv := objc.SendIfResponds[GanacheSwappableColor](objc.ID(class.class), objc.Sel("new"))
	return rv
}
