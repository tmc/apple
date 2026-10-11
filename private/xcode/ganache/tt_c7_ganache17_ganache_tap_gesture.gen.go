// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTapGesture] class.
var (
	_GanacheTapGestureClass     GanacheTapGestureClass
	_GanacheTapGestureClassOnce sync.Once
)

func getGanacheTapGestureClass() GanacheTapGestureClass {
	_GanacheTapGestureClassOnce.Do(func() {
		_GanacheTapGestureClass = GanacheTapGestureClass{class: objc.GetClass("_TtC7Ganache17GanacheTapGesture")}
	})
	return _GanacheTapGestureClass
}

// GetGanacheTapGestureClass returns the class object for _TtC7Ganache17GanacheTapGesture.
func GetGanacheTapGestureClass() GanacheTapGestureClass {
	return getGanacheTapGestureClass()
}

type GanacheTapGestureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTapGestureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTapGestureClass) Alloc() GanacheTapGesture {
	rv := objc.SendIfResponds[GanacheTapGesture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTapGesture struct {
	objectivec.Object
}

// GanacheTapGestureFromID constructs a [GanacheTapGesture] from an objc.ID.
func GanacheTapGestureFromID(id objc.ID) GanacheTapGesture {
	return GanacheTapGesture{objectivec.Object{ID: id}}
}

// NOTE: GanacheTapGesture struct embeds objectivec.Object (parent type unavailable) but
// IGanacheTapGesture embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheTapGesture] class.
type IGanacheTapGesture interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheTapGesture) Init() GanacheTapGesture {
	rv := objc.SendIfResponds[GanacheTapGesture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTapGesture) Autorelease() GanacheTapGesture {
	rv := objc.SendIfResponds[GanacheTapGesture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTapGesture creates a new GanacheTapGesture instance.
func NewGanacheTapGesture() GanacheTapGesture {
	class := getGanacheTapGestureClass()
	rv := objc.SendIfResponds[GanacheTapGesture](objc.ID(class.class), objc.Sel("new"))
	return rv
}
