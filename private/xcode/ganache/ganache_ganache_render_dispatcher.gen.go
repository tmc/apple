// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheRenderDispatcher] class.
var (
	_GanacheGanacheRenderDispatcherClass     GanacheGanacheRenderDispatcherClass
	_GanacheGanacheRenderDispatcherClassOnce sync.Once
)

func getGanacheGanacheRenderDispatcherClass() GanacheGanacheRenderDispatcherClass {
	_GanacheGanacheRenderDispatcherClassOnce.Do(func() {
		_GanacheGanacheRenderDispatcherClass = GanacheGanacheRenderDispatcherClass{class: objc.GetClass("Ganache.GanacheRenderDispatcher")}
	})
	return _GanacheGanacheRenderDispatcherClass
}

// GetGanacheGanacheRenderDispatcherClass returns the class object for Ganache.GanacheRenderDispatcher.
func GetGanacheGanacheRenderDispatcherClass() GanacheGanacheRenderDispatcherClass {
	return getGanacheGanacheRenderDispatcherClass()
}

type GanacheGanacheRenderDispatcherClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheRenderDispatcherClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheRenderDispatcherClass) Alloc() GanacheGanacheRenderDispatcher {
	rv := objc.SendIfResponds[GanacheGanacheRenderDispatcher](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheRenderDispatcher struct {
	objectivec.Object
}

// GanacheGanacheRenderDispatcherFromID constructs a [GanacheGanacheRenderDispatcher] from an objc.ID.
func GanacheGanacheRenderDispatcherFromID(id objc.ID) GanacheGanacheRenderDispatcher {
	return GanacheGanacheRenderDispatcher{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheRenderDispatcher implements IGanacheGanacheRenderDispatcher.
var _ IGanacheGanacheRenderDispatcher = GanacheGanacheRenderDispatcher{}

// An interface definition for the [GanacheGanacheRenderDispatcher] class.
type IGanacheGanacheRenderDispatcher interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheRenderDispatcher) Autorelease() GanacheGanacheRenderDispatcher {
	rv := objc.SendIfResponds[GanacheGanacheRenderDispatcher](g.ID, objc.Sel("autorelease"))
	return rv
}
