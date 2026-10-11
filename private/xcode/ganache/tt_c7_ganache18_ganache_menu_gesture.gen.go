// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheMenuGesture] class.
var (
	_GanacheMenuGestureClass     GanacheMenuGestureClass
	_GanacheMenuGestureClassOnce sync.Once
)

func getGanacheMenuGestureClass() GanacheMenuGestureClass {
	_GanacheMenuGestureClassOnce.Do(func() {
		_GanacheMenuGestureClass = GanacheMenuGestureClass{class: objc.GetClass("_TtC7Ganache18GanacheMenuGesture")}
	})
	return _GanacheMenuGestureClass
}

// GetGanacheMenuGestureClass returns the class object for _TtC7Ganache18GanacheMenuGesture.
func GetGanacheMenuGestureClass() GanacheMenuGestureClass {
	return getGanacheMenuGestureClass()
}

type GanacheMenuGestureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheMenuGestureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheMenuGestureClass) Alloc() GanacheMenuGesture {
	rv := objc.SendIfResponds[GanacheMenuGesture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheMenuGesture struct {
	objectivec.Object
}

// GanacheMenuGestureFromID constructs a [GanacheMenuGesture] from an objc.ID.
func GanacheMenuGestureFromID(id objc.ID) GanacheMenuGesture {
	return GanacheMenuGesture{objectivec.Object{ID: id}}
}

// NOTE: GanacheMenuGesture struct embeds objectivec.Object (parent type unavailable) but
// IGanacheMenuGesture embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheMenuGesture] class.
type IGanacheMenuGesture interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheMenuGesture) Init() GanacheMenuGesture {
	rv := objc.SendIfResponds[GanacheMenuGesture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheMenuGesture) Autorelease() GanacheMenuGesture {
	rv := objc.SendIfResponds[GanacheMenuGesture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheMenuGesture creates a new GanacheMenuGesture instance.
func NewGanacheMenuGesture() GanacheMenuGesture {
	class := getGanacheMenuGestureClass()
	rv := objc.SendIfResponds[GanacheMenuGesture](objc.ID(class.class), objc.Sel("new"))
	return rv
}
