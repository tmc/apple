// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanachePressGesture] class.
var (
	_GanacheGanachePressGestureClass     GanacheGanachePressGestureClass
	_GanacheGanachePressGestureClassOnce sync.Once
)

func getGanacheGanachePressGestureClass() GanacheGanachePressGestureClass {
	_GanacheGanachePressGestureClassOnce.Do(func() {
		_GanacheGanachePressGestureClass = GanacheGanachePressGestureClass{class: objc.GetClass("Ganache.GanachePressGesture")}
	})
	return _GanacheGanachePressGestureClass
}

// GetGanacheGanachePressGestureClass returns the class object for Ganache.GanachePressGesture.
func GetGanacheGanachePressGestureClass() GanacheGanachePressGestureClass {
	return getGanacheGanachePressGestureClass()
}

type GanacheGanachePressGestureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanachePressGestureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanachePressGestureClass) Alloc() GanacheGanachePressGesture {
	rv := objc.SendIfResponds[GanacheGanachePressGesture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanachePressGesture struct {
	objectivec.Object
}

// GanacheGanachePressGestureFromID constructs a [GanacheGanachePressGesture] from an objc.ID.
func GanacheGanachePressGestureFromID(id objc.ID) GanacheGanachePressGesture {
	return GanacheGanachePressGesture{objectivec.Object{ID: id}}
}

// Ensure GanacheGanachePressGesture implements IGanacheGanachePressGesture.
var _ IGanacheGanachePressGesture = GanacheGanachePressGesture{}

// An interface definition for the [GanacheGanachePressGesture] class.
type IGanacheGanachePressGesture interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanachePressGesture) Autorelease() GanacheGanachePressGesture {
	rv := objc.SendIfResponds[GanacheGanachePressGesture](g.ID, objc.Sel("autorelease"))
	return rv
}
