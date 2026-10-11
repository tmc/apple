// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheClickGesture] class.
var (
	_GanacheClickGestureClass     GanacheClickGestureClass
	_GanacheClickGestureClassOnce sync.Once
)

func getGanacheClickGestureClass() GanacheClickGestureClass {
	_GanacheClickGestureClassOnce.Do(func() {
		_GanacheClickGestureClass = GanacheClickGestureClass{class: objc.GetClass("_TtC7Ganache19GanacheClickGesture")}
	})
	return _GanacheClickGestureClass
}

// GetGanacheClickGestureClass returns the class object for _TtC7Ganache19GanacheClickGesture.
func GetGanacheClickGestureClass() GanacheClickGestureClass {
	return getGanacheClickGestureClass()
}

type GanacheClickGestureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheClickGestureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheClickGestureClass) Alloc() GanacheClickGesture {
	rv := objc.SendIfResponds[GanacheClickGesture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheClickGesture struct {
	objectivec.Object
}

// GanacheClickGestureFromID constructs a [GanacheClickGesture] from an objc.ID.
func GanacheClickGestureFromID(id objc.ID) GanacheClickGesture {
	return GanacheClickGesture{objectivec.Object{ID: id}}
}

// NOTE: GanacheClickGesture struct embeds objectivec.Object (parent type unavailable) but
// IGanacheClickGesture embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheClickGesture] class.
type IGanacheClickGesture interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheClickGesture) Init() GanacheClickGesture {
	rv := objc.SendIfResponds[GanacheClickGesture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheClickGesture) Autorelease() GanacheClickGesture {
	rv := objc.SendIfResponds[GanacheClickGesture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheClickGesture creates a new GanacheClickGesture instance.
func NewGanacheClickGesture() GanacheClickGesture {
	class := getGanacheClickGestureClass()
	rv := objc.SendIfResponds[GanacheClickGesture](objc.ID(class.class), objc.Sel("new"))
	return rv
}
