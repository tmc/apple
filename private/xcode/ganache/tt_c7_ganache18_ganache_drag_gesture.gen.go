// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheDragGesture] class.
var (
	_GanacheDragGestureClass     GanacheDragGestureClass
	_GanacheDragGestureClassOnce sync.Once
)

func getGanacheDragGestureClass() GanacheDragGestureClass {
	_GanacheDragGestureClassOnce.Do(func() {
		_GanacheDragGestureClass = GanacheDragGestureClass{class: objc.GetClass("_TtC7Ganache18GanacheDragGesture")}
	})
	return _GanacheDragGestureClass
}

// GetGanacheDragGestureClass returns the class object for _TtC7Ganache18GanacheDragGesture.
func GetGanacheDragGestureClass() GanacheDragGestureClass {
	return getGanacheDragGestureClass()
}

type GanacheDragGestureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheDragGestureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheDragGestureClass) Alloc() GanacheDragGesture {
	rv := objc.SendIfResponds[GanacheDragGesture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheDragGesture struct {
	objectivec.Object
}

// GanacheDragGestureFromID constructs a [GanacheDragGesture] from an objc.ID.
func GanacheDragGestureFromID(id objc.ID) GanacheDragGesture {
	return GanacheDragGesture{objectivec.Object{ID: id}}
}

// NOTE: GanacheDragGesture struct embeds objectivec.Object (parent type unavailable) but
// IGanacheDragGesture embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheDragGesture] class.
type IGanacheDragGesture interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheDragGesture) Init() GanacheDragGesture {
	rv := objc.SendIfResponds[GanacheDragGesture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheDragGesture) Autorelease() GanacheDragGesture {
	rv := objc.SendIfResponds[GanacheDragGesture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheDragGesture creates a new GanacheDragGesture instance.
func NewGanacheDragGesture() GanacheDragGesture {
	class := getGanacheDragGestureClass()
	rv := objc.SendIfResponds[GanacheDragGesture](objc.ID(class.class), objc.Sel("new"))
	return rv
}
