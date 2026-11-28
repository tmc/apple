// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheTapGesture] class.
var (
	_GanacheGanacheTapGestureClass     GanacheGanacheTapGestureClass
	_GanacheGanacheTapGestureClassOnce sync.Once
)

func getGanacheGanacheTapGestureClass() GanacheGanacheTapGestureClass {
	_GanacheGanacheTapGestureClassOnce.Do(func() {
		_GanacheGanacheTapGestureClass = GanacheGanacheTapGestureClass{class: objc.GetClass("Ganache.GanacheTapGesture")}
	})
	return _GanacheGanacheTapGestureClass
}

// GetGanacheGanacheTapGestureClass returns the class object for Ganache.GanacheTapGesture.
func GetGanacheGanacheTapGestureClass() GanacheGanacheTapGestureClass {
	return getGanacheGanacheTapGestureClass()
}

type GanacheGanacheTapGestureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheTapGestureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheTapGestureClass) Alloc() GanacheGanacheTapGesture {
	rv := objc.SendIfResponds[GanacheGanacheTapGesture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheTapGesture struct {
	objectivec.Object
}

// GanacheGanacheTapGestureFromID constructs a [GanacheGanacheTapGesture] from an objc.ID.
func GanacheGanacheTapGestureFromID(id objc.ID) GanacheGanacheTapGesture {
	return GanacheGanacheTapGesture{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheTapGesture implements IGanacheGanacheTapGesture.
var _ IGanacheGanacheTapGesture = GanacheGanacheTapGesture{}

// An interface definition for the [GanacheGanacheTapGesture] class.
type IGanacheGanacheTapGesture interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheTapGesture) Autorelease() GanacheGanacheTapGesture {
	rv := objc.SendIfResponds[GanacheGanacheTapGesture](g.ID, objc.Sel("autorelease"))
	return rv
}
