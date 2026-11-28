// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheDragGesture] class.
var (
	_GanacheGanacheDragGestureClass     GanacheGanacheDragGestureClass
	_GanacheGanacheDragGestureClassOnce sync.Once
)

func getGanacheGanacheDragGestureClass() GanacheGanacheDragGestureClass {
	_GanacheGanacheDragGestureClassOnce.Do(func() {
		_GanacheGanacheDragGestureClass = GanacheGanacheDragGestureClass{class: objc.GetClass("Ganache.GanacheDragGesture")}
	})
	return _GanacheGanacheDragGestureClass
}

// GetGanacheGanacheDragGestureClass returns the class object for Ganache.GanacheDragGesture.
func GetGanacheGanacheDragGestureClass() GanacheGanacheDragGestureClass {
	return getGanacheGanacheDragGestureClass()
}

type GanacheGanacheDragGestureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheDragGestureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheDragGestureClass) Alloc() GanacheGanacheDragGesture {
	rv := objc.SendIfResponds[GanacheGanacheDragGesture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheDragGesture struct {
	objectivec.Object
}

// GanacheGanacheDragGestureFromID constructs a [GanacheGanacheDragGesture] from an objc.ID.
func GanacheGanacheDragGestureFromID(id objc.ID) GanacheGanacheDragGesture {
	return GanacheGanacheDragGesture{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheDragGesture implements IGanacheGanacheDragGesture.
var _ IGanacheGanacheDragGesture = GanacheGanacheDragGesture{}

// An interface definition for the [GanacheGanacheDragGesture] class.
type IGanacheGanacheDragGesture interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheDragGesture) Autorelease() GanacheGanacheDragGesture {
	rv := objc.SendIfResponds[GanacheGanacheDragGesture](g.ID, objc.Sel("autorelease"))
	return rv
}
