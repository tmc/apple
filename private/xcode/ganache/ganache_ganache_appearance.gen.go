// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheAppearance] class.
var (
	_GanacheGanacheAppearanceClass     GanacheGanacheAppearanceClass
	_GanacheGanacheAppearanceClassOnce sync.Once
)

func getGanacheGanacheAppearanceClass() GanacheGanacheAppearanceClass {
	_GanacheGanacheAppearanceClassOnce.Do(func() {
		_GanacheGanacheAppearanceClass = GanacheGanacheAppearanceClass{class: objc.GetClass("Ganache.GanacheAppearance")}
	})
	return _GanacheGanacheAppearanceClass
}

// GetGanacheGanacheAppearanceClass returns the class object for Ganache.GanacheAppearance.
func GetGanacheGanacheAppearanceClass() GanacheGanacheAppearanceClass {
	return getGanacheGanacheAppearanceClass()
}

type GanacheGanacheAppearanceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheAppearanceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheAppearanceClass) Alloc() GanacheGanacheAppearance {
	rv := objc.SendIfResponds[GanacheGanacheAppearance](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheAppearance struct {
	objectivec.Object
}

// GanacheGanacheAppearanceFromID constructs a [GanacheGanacheAppearance] from an objc.ID.
func GanacheGanacheAppearanceFromID(id objc.ID) GanacheGanacheAppearance {
	return GanacheGanacheAppearance{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheAppearance implements IGanacheGanacheAppearance.
var _ IGanacheGanacheAppearance = GanacheGanacheAppearance{}

// An interface definition for the [GanacheGanacheAppearance] class.
type IGanacheGanacheAppearance interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheAppearance) Autorelease() GanacheGanacheAppearance {
	rv := objc.SendIfResponds[GanacheGanacheAppearance](g.ID, objc.Sel("autorelease"))
	return rv
}
