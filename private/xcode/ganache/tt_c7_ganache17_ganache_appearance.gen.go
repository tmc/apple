// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheAppearance] class.
var (
	_GanacheAppearanceClass     GanacheAppearanceClass
	_GanacheAppearanceClassOnce sync.Once
)

func getGanacheAppearanceClass() GanacheAppearanceClass {
	_GanacheAppearanceClassOnce.Do(func() {
		_GanacheAppearanceClass = GanacheAppearanceClass{class: objc.GetClass("_TtC7Ganache17GanacheAppearance")}
	})
	return _GanacheAppearanceClass
}

// GetGanacheAppearanceClass returns the class object for _TtC7Ganache17GanacheAppearance.
func GetGanacheAppearanceClass() GanacheAppearanceClass {
	return getGanacheAppearanceClass()
}

type GanacheAppearanceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheAppearanceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheAppearanceClass) Alloc() GanacheAppearance {
	rv := objc.SendIfResponds[GanacheAppearance](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheAppearance struct {
	objectivec.Object
}

// GanacheAppearanceFromID constructs a [GanacheAppearance] from an objc.ID.
func GanacheAppearanceFromID(id objc.ID) GanacheAppearance {
	return GanacheAppearance{objectivec.Object{ID: id}}
}

// NOTE: GanacheAppearance struct embeds objectivec.Object (parent type unavailable) but
// IGanacheAppearance embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheAppearance] class.
type IGanacheAppearance interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheAppearance) Init() GanacheAppearance {
	rv := objc.SendIfResponds[GanacheAppearance](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheAppearance) Autorelease() GanacheAppearance {
	rv := objc.SendIfResponds[GanacheAppearance](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheAppearance creates a new GanacheAppearance instance.
func NewGanacheAppearance() GanacheAppearance {
	class := getGanacheAppearanceClass()
	rv := objc.SendIfResponds[GanacheAppearance](objc.ID(class.class), objc.Sel("new"))
	return rv
}
