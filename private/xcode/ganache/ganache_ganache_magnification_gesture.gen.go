// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheMagnificationGesture] class.
var (
	_GanacheGanacheMagnificationGestureClass     GanacheGanacheMagnificationGestureClass
	_GanacheGanacheMagnificationGestureClassOnce sync.Once
)

func getGanacheGanacheMagnificationGestureClass() GanacheGanacheMagnificationGestureClass {
	_GanacheGanacheMagnificationGestureClassOnce.Do(func() {
		_GanacheGanacheMagnificationGestureClass = GanacheGanacheMagnificationGestureClass{class: objc.GetClass("Ganache.GanacheMagnificationGesture")}
	})
	return _GanacheGanacheMagnificationGestureClass
}

// GetGanacheGanacheMagnificationGestureClass returns the class object for Ganache.GanacheMagnificationGesture.
func GetGanacheGanacheMagnificationGestureClass() GanacheGanacheMagnificationGestureClass {
	return getGanacheGanacheMagnificationGestureClass()
}

type GanacheGanacheMagnificationGestureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheMagnificationGestureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheMagnificationGestureClass) Alloc() GanacheGanacheMagnificationGesture {
	rv := objc.SendIfResponds[GanacheGanacheMagnificationGesture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheMagnificationGesture struct {
	objectivec.Object
}

// GanacheGanacheMagnificationGestureFromID constructs a [GanacheGanacheMagnificationGesture] from an objc.ID.
func GanacheGanacheMagnificationGestureFromID(id objc.ID) GanacheGanacheMagnificationGesture {
	return GanacheGanacheMagnificationGesture{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheMagnificationGesture implements IGanacheGanacheMagnificationGesture.
var _ IGanacheGanacheMagnificationGesture = GanacheGanacheMagnificationGesture{}

// An interface definition for the [GanacheGanacheMagnificationGesture] class.
type IGanacheGanacheMagnificationGesture interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheMagnificationGesture) Autorelease() GanacheGanacheMagnificationGesture {
	rv := objc.SendIfResponds[GanacheGanacheMagnificationGesture](g.ID, objc.Sel("autorelease"))
	return rv
}
