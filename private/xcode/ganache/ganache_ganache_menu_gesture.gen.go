// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheMenuGesture] class.
var (
	_GanacheGanacheMenuGestureClass     GanacheGanacheMenuGestureClass
	_GanacheGanacheMenuGestureClassOnce sync.Once
)

func getGanacheGanacheMenuGestureClass() GanacheGanacheMenuGestureClass {
	_GanacheGanacheMenuGestureClassOnce.Do(func() {
		_GanacheGanacheMenuGestureClass = GanacheGanacheMenuGestureClass{class: objc.GetClass("Ganache.GanacheMenuGesture")}
	})
	return _GanacheGanacheMenuGestureClass
}

// GetGanacheGanacheMenuGestureClass returns the class object for Ganache.GanacheMenuGesture.
func GetGanacheGanacheMenuGestureClass() GanacheGanacheMenuGestureClass {
	return getGanacheGanacheMenuGestureClass()
}

type GanacheGanacheMenuGestureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheMenuGestureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheMenuGestureClass) Alloc() GanacheGanacheMenuGesture {
	rv := objc.SendIfResponds[GanacheGanacheMenuGesture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheMenuGesture struct {
	objectivec.Object
}

// GanacheGanacheMenuGestureFromID constructs a [GanacheGanacheMenuGesture] from an objc.ID.
func GanacheGanacheMenuGestureFromID(id objc.ID) GanacheGanacheMenuGesture {
	return GanacheGanacheMenuGesture{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheMenuGesture implements IGanacheGanacheMenuGesture.
var _ IGanacheGanacheMenuGesture = GanacheGanacheMenuGesture{}

// An interface definition for the [GanacheGanacheMenuGesture] class.
type IGanacheGanacheMenuGesture interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheMenuGesture) Autorelease() GanacheGanacheMenuGesture {
	rv := objc.SendIfResponds[GanacheGanacheMenuGesture](g.ID, objc.Sel("autorelease"))
	return rv
}
