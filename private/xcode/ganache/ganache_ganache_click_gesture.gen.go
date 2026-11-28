// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheClickGesture] class.
var (
	_GanacheGanacheClickGestureClass     GanacheGanacheClickGestureClass
	_GanacheGanacheClickGestureClassOnce sync.Once
)

func getGanacheGanacheClickGestureClass() GanacheGanacheClickGestureClass {
	_GanacheGanacheClickGestureClassOnce.Do(func() {
		_GanacheGanacheClickGestureClass = GanacheGanacheClickGestureClass{class: objc.GetClass("Ganache.GanacheClickGesture")}
	})
	return _GanacheGanacheClickGestureClass
}

// GetGanacheGanacheClickGestureClass returns the class object for Ganache.GanacheClickGesture.
func GetGanacheGanacheClickGestureClass() GanacheGanacheClickGestureClass {
	return getGanacheGanacheClickGestureClass()
}

type GanacheGanacheClickGestureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheClickGestureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheClickGestureClass) Alloc() GanacheGanacheClickGesture {
	rv := objc.SendIfResponds[GanacheGanacheClickGesture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheClickGesture struct {
	objectivec.Object
}

// GanacheGanacheClickGestureFromID constructs a [GanacheGanacheClickGesture] from an objc.ID.
func GanacheGanacheClickGestureFromID(id objc.ID) GanacheGanacheClickGesture {
	return GanacheGanacheClickGesture{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheClickGesture implements IGanacheGanacheClickGesture.
var _ IGanacheGanacheClickGesture = GanacheGanacheClickGesture{}

// An interface definition for the [GanacheGanacheClickGesture] class.
type IGanacheGanacheClickGesture interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheClickGesture) Autorelease() GanacheGanacheClickGesture {
	rv := objc.SendIfResponds[GanacheGanacheClickGesture](g.ID, objc.Sel("autorelease"))
	return rv
}
