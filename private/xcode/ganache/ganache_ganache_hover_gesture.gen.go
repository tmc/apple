// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheHoverGesture] class.
var (
	_GanacheGanacheHoverGestureClass     GanacheGanacheHoverGestureClass
	_GanacheGanacheHoverGestureClassOnce sync.Once
)

func getGanacheGanacheHoverGestureClass() GanacheGanacheHoverGestureClass {
	_GanacheGanacheHoverGestureClassOnce.Do(func() {
		_GanacheGanacheHoverGestureClass = GanacheGanacheHoverGestureClass{class: objc.GetClass("Ganache.GanacheHoverGesture")}
	})
	return _GanacheGanacheHoverGestureClass
}

// GetGanacheGanacheHoverGestureClass returns the class object for Ganache.GanacheHoverGesture.
func GetGanacheGanacheHoverGestureClass() GanacheGanacheHoverGestureClass {
	return getGanacheGanacheHoverGestureClass()
}

type GanacheGanacheHoverGestureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheHoverGestureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheHoverGestureClass) Alloc() GanacheGanacheHoverGesture {
	rv := objc.SendIfResponds[GanacheGanacheHoverGesture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheHoverGesture struct {
	objectivec.Object
}

// GanacheGanacheHoverGestureFromID constructs a [GanacheGanacheHoverGesture] from an objc.ID.
func GanacheGanacheHoverGestureFromID(id objc.ID) GanacheGanacheHoverGesture {
	return GanacheGanacheHoverGesture{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheHoverGesture implements IGanacheGanacheHoverGesture.
var _ IGanacheGanacheHoverGesture = GanacheGanacheHoverGesture{}

// An interface definition for the [GanacheGanacheHoverGesture] class.
type IGanacheGanacheHoverGesture interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheHoverGesture) Autorelease() GanacheGanacheHoverGesture {
	rv := objc.SendIfResponds[GanacheGanacheHoverGesture](g.ID, objc.Sel("autorelease"))
	return rv
}
