// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheInteractivityMap] class.
var (
	_GanacheGanacheInteractivityMapClass     GanacheGanacheInteractivityMapClass
	_GanacheGanacheInteractivityMapClassOnce sync.Once
)

func getGanacheGanacheInteractivityMapClass() GanacheGanacheInteractivityMapClass {
	_GanacheGanacheInteractivityMapClassOnce.Do(func() {
		_GanacheGanacheInteractivityMapClass = GanacheGanacheInteractivityMapClass{class: objc.GetClass("Ganache.GanacheInteractivityMap")}
	})
	return _GanacheGanacheInteractivityMapClass
}

// GetGanacheGanacheInteractivityMapClass returns the class object for Ganache.GanacheInteractivityMap.
func GetGanacheGanacheInteractivityMapClass() GanacheGanacheInteractivityMapClass {
	return getGanacheGanacheInteractivityMapClass()
}

type GanacheGanacheInteractivityMapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheInteractivityMapClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheInteractivityMapClass) Alloc() GanacheGanacheInteractivityMap {
	rv := objc.SendIfResponds[GanacheGanacheInteractivityMap](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheInteractivityMap struct {
	objectivec.Object
}

// GanacheGanacheInteractivityMapFromID constructs a [GanacheGanacheInteractivityMap] from an objc.ID.
func GanacheGanacheInteractivityMapFromID(id objc.ID) GanacheGanacheInteractivityMap {
	return GanacheGanacheInteractivityMap{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheInteractivityMap implements IGanacheGanacheInteractivityMap.
var _ IGanacheGanacheInteractivityMap = GanacheGanacheInteractivityMap{}

// An interface definition for the [GanacheGanacheInteractivityMap] class.
type IGanacheGanacheInteractivityMap interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheInteractivityMap) Autorelease() GanacheGanacheInteractivityMap {
	rv := objc.SendIfResponds[GanacheGanacheInteractivityMap](g.ID, objc.Sel("autorelease"))
	return rv
}
