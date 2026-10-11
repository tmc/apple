// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheHoverGesture] class.
var (
	_GanacheHoverGestureClass     GanacheHoverGestureClass
	_GanacheHoverGestureClassOnce sync.Once
)

func getGanacheHoverGestureClass() GanacheHoverGestureClass {
	_GanacheHoverGestureClassOnce.Do(func() {
		_GanacheHoverGestureClass = GanacheHoverGestureClass{class: objc.GetClass("_TtC7Ganache19GanacheHoverGesture")}
	})
	return _GanacheHoverGestureClass
}

// GetGanacheHoverGestureClass returns the class object for _TtC7Ganache19GanacheHoverGesture.
func GetGanacheHoverGestureClass() GanacheHoverGestureClass {
	return getGanacheHoverGestureClass()
}

type GanacheHoverGestureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheHoverGestureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheHoverGestureClass) Alloc() GanacheHoverGesture {
	rv := objc.SendIfResponds[GanacheHoverGesture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheHoverGesture struct {
	objectivec.Object
}

// GanacheHoverGestureFromID constructs a [GanacheHoverGesture] from an objc.ID.
func GanacheHoverGestureFromID(id objc.ID) GanacheHoverGesture {
	return GanacheHoverGesture{objectivec.Object{ID: id}}
}

// NOTE: GanacheHoverGesture struct embeds objectivec.Object (parent type unavailable) but
// IGanacheHoverGesture embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheHoverGesture] class.
type IGanacheHoverGesture interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheHoverGesture) Init() GanacheHoverGesture {
	rv := objc.SendIfResponds[GanacheHoverGesture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheHoverGesture) Autorelease() GanacheHoverGesture {
	rv := objc.SendIfResponds[GanacheHoverGesture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheHoverGesture creates a new GanacheHoverGesture instance.
func NewGanacheHoverGesture() GanacheHoverGesture {
	class := getGanacheHoverGestureClass()
	rv := objc.SendIfResponds[GanacheHoverGesture](objc.ID(class.class), objc.Sel("new"))
	return rv
}
