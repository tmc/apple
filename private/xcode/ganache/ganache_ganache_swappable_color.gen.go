// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheSwappableColor] class.
var (
	_GanacheGanacheSwappableColorClass     GanacheGanacheSwappableColorClass
	_GanacheGanacheSwappableColorClassOnce sync.Once
)

func getGanacheGanacheSwappableColorClass() GanacheGanacheSwappableColorClass {
	_GanacheGanacheSwappableColorClassOnce.Do(func() {
		_GanacheGanacheSwappableColorClass = GanacheGanacheSwappableColorClass{class: objc.GetClass("Ganache.GanacheSwappableColor")}
	})
	return _GanacheGanacheSwappableColorClass
}

// GetGanacheGanacheSwappableColorClass returns the class object for Ganache.GanacheSwappableColor.
func GetGanacheGanacheSwappableColorClass() GanacheGanacheSwappableColorClass {
	return getGanacheGanacheSwappableColorClass()
}

type GanacheGanacheSwappableColorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheSwappableColorClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheSwappableColorClass) Alloc() GanacheGanacheSwappableColor {
	rv := objc.SendIfResponds[GanacheGanacheSwappableColor](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheSwappableColor struct {
	objectivec.Object
}

// GanacheGanacheSwappableColorFromID constructs a [GanacheGanacheSwappableColor] from an objc.ID.
func GanacheGanacheSwappableColorFromID(id objc.ID) GanacheGanacheSwappableColor {
	return GanacheGanacheSwappableColor{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheSwappableColor implements IGanacheGanacheSwappableColor.
var _ IGanacheGanacheSwappableColor = GanacheGanacheSwappableColor{}

// An interface definition for the [GanacheGanacheSwappableColor] class.
type IGanacheGanacheSwappableColor interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheSwappableColor) Autorelease() GanacheGanacheSwappableColor {
	rv := objc.SendIfResponds[GanacheGanacheSwappableColor](g.ID, objc.Sel("autorelease"))
	return rv
}
