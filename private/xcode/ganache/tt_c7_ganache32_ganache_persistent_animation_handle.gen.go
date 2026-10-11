// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanachePersistentAnimationHandle] class.
var (
	_GanachePersistentAnimationHandleClass     GanachePersistentAnimationHandleClass
	_GanachePersistentAnimationHandleClassOnce sync.Once
)

func getGanachePersistentAnimationHandleClass() GanachePersistentAnimationHandleClass {
	_GanachePersistentAnimationHandleClassOnce.Do(func() {
		_GanachePersistentAnimationHandleClass = GanachePersistentAnimationHandleClass{class: objc.GetClass("_TtC7Ganache32GanachePersistentAnimationHandle")}
	})
	return _GanachePersistentAnimationHandleClass
}

// GetGanachePersistentAnimationHandleClass returns the class object for _TtC7Ganache32GanachePersistentAnimationHandle.
func GetGanachePersistentAnimationHandleClass() GanachePersistentAnimationHandleClass {
	return getGanachePersistentAnimationHandleClass()
}

type GanachePersistentAnimationHandleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanachePersistentAnimationHandleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanachePersistentAnimationHandleClass) Alloc() GanachePersistentAnimationHandle {
	rv := objc.SendIfResponds[GanachePersistentAnimationHandle](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanachePersistentAnimationHandle struct {
	objectivec.Object
}

// GanachePersistentAnimationHandleFromID constructs a [GanachePersistentAnimationHandle] from an objc.ID.
func GanachePersistentAnimationHandleFromID(id objc.ID) GanachePersistentAnimationHandle {
	return GanachePersistentAnimationHandle{objectivec.Object{ID: id}}
}

// NOTE: GanachePersistentAnimationHandle struct embeds objectivec.Object (parent type unavailable) but
// IGanachePersistentAnimationHandle embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanachePersistentAnimationHandle] class.
type IGanachePersistentAnimationHandle interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanachePersistentAnimationHandle) Init() GanachePersistentAnimationHandle {
	rv := objc.SendIfResponds[GanachePersistentAnimationHandle](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanachePersistentAnimationHandle) Autorelease() GanachePersistentAnimationHandle {
	rv := objc.SendIfResponds[GanachePersistentAnimationHandle](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanachePersistentAnimationHandle creates a new GanachePersistentAnimationHandle instance.
func NewGanachePersistentAnimationHandle() GanachePersistentAnimationHandle {
	class := getGanachePersistentAnimationHandleClass()
	rv := objc.SendIfResponds[GanachePersistentAnimationHandle](objc.ID(class.class), objc.Sel("new"))
	return rv
}
