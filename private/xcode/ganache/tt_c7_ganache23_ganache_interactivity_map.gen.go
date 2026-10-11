// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheInteractivityMap] class.
var (
	_GanacheInteractivityMapClass     GanacheInteractivityMapClass
	_GanacheInteractivityMapClassOnce sync.Once
)

func getGanacheInteractivityMapClass() GanacheInteractivityMapClass {
	_GanacheInteractivityMapClassOnce.Do(func() {
		_GanacheInteractivityMapClass = GanacheInteractivityMapClass{class: objc.GetClass("_TtC7Ganache23GanacheInteractivityMap")}
	})
	return _GanacheInteractivityMapClass
}

// GetGanacheInteractivityMapClass returns the class object for _TtC7Ganache23GanacheInteractivityMap.
func GetGanacheInteractivityMapClass() GanacheInteractivityMapClass {
	return getGanacheInteractivityMapClass()
}

type GanacheInteractivityMapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheInteractivityMapClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheInteractivityMapClass) Alloc() GanacheInteractivityMap {
	rv := objc.SendIfResponds[GanacheInteractivityMap](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheInteractivityMap struct {
	objectivec.Object
}

// GanacheInteractivityMapFromID constructs a [GanacheInteractivityMap] from an objc.ID.
func GanacheInteractivityMapFromID(id objc.ID) GanacheInteractivityMap {
	return GanacheInteractivityMap{objectivec.Object{ID: id}}
}

// NOTE: GanacheInteractivityMap struct embeds objectivec.Object (parent type unavailable) but
// IGanacheInteractivityMap embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheInteractivityMap] class.
type IGanacheInteractivityMap interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheInteractivityMap) Init() GanacheInteractivityMap {
	rv := objc.SendIfResponds[GanacheInteractivityMap](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheInteractivityMap) Autorelease() GanacheInteractivityMap {
	rv := objc.SendIfResponds[GanacheInteractivityMap](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheInteractivityMap creates a new GanacheInteractivityMap instance.
func NewGanacheInteractivityMap() GanacheInteractivityMap {
	class := getGanacheInteractivityMapClass()
	rv := objc.SendIfResponds[GanacheInteractivityMap](objc.ID(class.class), objc.Sel("new"))
	return rv
}
