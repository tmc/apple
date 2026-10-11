// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanachePressGesture] class.
var (
	_GanachePressGestureClass     GanachePressGestureClass
	_GanachePressGestureClassOnce sync.Once
)

func getGanachePressGestureClass() GanachePressGestureClass {
	_GanachePressGestureClassOnce.Do(func() {
		_GanachePressGestureClass = GanachePressGestureClass{class: objc.GetClass("_TtC7Ganache19GanachePressGesture")}
	})
	return _GanachePressGestureClass
}

// GetGanachePressGestureClass returns the class object for _TtC7Ganache19GanachePressGesture.
func GetGanachePressGestureClass() GanachePressGestureClass {
	return getGanachePressGestureClass()
}

type GanachePressGestureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanachePressGestureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanachePressGestureClass) Alloc() GanachePressGesture {
	rv := objc.SendIfResponds[GanachePressGesture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanachePressGesture struct {
	objectivec.Object
}

// GanachePressGestureFromID constructs a [GanachePressGesture] from an objc.ID.
func GanachePressGestureFromID(id objc.ID) GanachePressGesture {
	return GanachePressGesture{objectivec.Object{ID: id}}
}

// NOTE: GanachePressGesture struct embeds objectivec.Object (parent type unavailable) but
// IGanachePressGesture embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanachePressGesture] class.
type IGanachePressGesture interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanachePressGesture) Init() GanachePressGesture {
	rv := objc.SendIfResponds[GanachePressGesture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanachePressGesture) Autorelease() GanachePressGesture {
	rv := objc.SendIfResponds[GanachePressGesture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanachePressGesture creates a new GanachePressGesture instance.
func NewGanachePressGesture() GanachePressGesture {
	class := getGanachePressGestureClass()
	rv := objc.SendIfResponds[GanachePressGesture](objc.ID(class.class), objc.Sel("new"))
	return rv
}
