// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheMagnificationGesture] class.
var (
	_GanacheMagnificationGestureClass     GanacheMagnificationGestureClass
	_GanacheMagnificationGestureClassOnce sync.Once
)

func getGanacheMagnificationGestureClass() GanacheMagnificationGestureClass {
	_GanacheMagnificationGestureClassOnce.Do(func() {
		_GanacheMagnificationGestureClass = GanacheMagnificationGestureClass{class: objc.GetClass("_TtC7Ganache27GanacheMagnificationGesture")}
	})
	return _GanacheMagnificationGestureClass
}

// GetGanacheMagnificationGestureClass returns the class object for _TtC7Ganache27GanacheMagnificationGesture.
func GetGanacheMagnificationGestureClass() GanacheMagnificationGestureClass {
	return getGanacheMagnificationGestureClass()
}

type GanacheMagnificationGestureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheMagnificationGestureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheMagnificationGestureClass) Alloc() GanacheMagnificationGesture {
	rv := objc.SendIfResponds[GanacheMagnificationGesture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheMagnificationGesture struct {
	objectivec.Object
}

// GanacheMagnificationGestureFromID constructs a [GanacheMagnificationGesture] from an objc.ID.
func GanacheMagnificationGestureFromID(id objc.ID) GanacheMagnificationGesture {
	return GanacheMagnificationGesture{objectivec.Object{ID: id}}
}

// NOTE: GanacheMagnificationGesture struct embeds objectivec.Object (parent type unavailable) but
// IGanacheMagnificationGesture embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheMagnificationGesture] class.
type IGanacheMagnificationGesture interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheMagnificationGesture) Init() GanacheMagnificationGesture {
	rv := objc.SendIfResponds[GanacheMagnificationGesture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheMagnificationGesture) Autorelease() GanacheMagnificationGesture {
	rv := objc.SendIfResponds[GanacheMagnificationGesture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheMagnificationGesture creates a new GanacheMagnificationGesture instance.
func NewGanacheMagnificationGesture() GanacheMagnificationGesture {
	class := getGanacheMagnificationGestureClass()
	rv := objc.SendIfResponds[GanacheMagnificationGesture](objc.ID(class.class), objc.Sel("new"))
	return rv
}
