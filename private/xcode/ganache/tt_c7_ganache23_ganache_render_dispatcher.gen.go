// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheRenderDispatcher] class.
var (
	_GanacheRenderDispatcherClass     GanacheRenderDispatcherClass
	_GanacheRenderDispatcherClassOnce sync.Once
)

func getGanacheRenderDispatcherClass() GanacheRenderDispatcherClass {
	_GanacheRenderDispatcherClassOnce.Do(func() {
		_GanacheRenderDispatcherClass = GanacheRenderDispatcherClass{class: objc.GetClass("_TtC7Ganache23GanacheRenderDispatcher")}
	})
	return _GanacheRenderDispatcherClass
}

// GetGanacheRenderDispatcherClass returns the class object for _TtC7Ganache23GanacheRenderDispatcher.
func GetGanacheRenderDispatcherClass() GanacheRenderDispatcherClass {
	return getGanacheRenderDispatcherClass()
}

type GanacheRenderDispatcherClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheRenderDispatcherClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheRenderDispatcherClass) Alloc() GanacheRenderDispatcher {
	rv := objc.SendIfResponds[GanacheRenderDispatcher](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheRenderDispatcher struct {
	objectivec.Object
}

// GanacheRenderDispatcherFromID constructs a [GanacheRenderDispatcher] from an objc.ID.
func GanacheRenderDispatcherFromID(id objc.ID) GanacheRenderDispatcher {
	return GanacheRenderDispatcher{objectivec.Object{ID: id}}
}

// NOTE: GanacheRenderDispatcher struct embeds objectivec.Object (parent type unavailable) but
// IGanacheRenderDispatcher embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheRenderDispatcher] class.
type IGanacheRenderDispatcher interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheRenderDispatcher) Init() GanacheRenderDispatcher {
	rv := objc.SendIfResponds[GanacheRenderDispatcher](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheRenderDispatcher) Autorelease() GanacheRenderDispatcher {
	rv := objc.SendIfResponds[GanacheRenderDispatcher](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheRenderDispatcher creates a new GanacheRenderDispatcher instance.
func NewGanacheRenderDispatcher() GanacheRenderDispatcher {
	class := getGanacheRenderDispatcherClass()
	rv := objc.SendIfResponds[GanacheRenderDispatcher](objc.ID(class.class), objc.Sel("new"))
	return rv
}
