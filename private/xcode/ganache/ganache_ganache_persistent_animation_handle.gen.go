// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanachePersistentAnimationHandle] class.
var (
	_GanacheGanachePersistentAnimationHandleClass     GanacheGanachePersistentAnimationHandleClass
	_GanacheGanachePersistentAnimationHandleClassOnce sync.Once
)

func getGanacheGanachePersistentAnimationHandleClass() GanacheGanachePersistentAnimationHandleClass {
	_GanacheGanachePersistentAnimationHandleClassOnce.Do(func() {
		_GanacheGanachePersistentAnimationHandleClass = GanacheGanachePersistentAnimationHandleClass{class: objc.GetClass("Ganache.GanachePersistentAnimationHandle")}
	})
	return _GanacheGanachePersistentAnimationHandleClass
}

// GetGanacheGanachePersistentAnimationHandleClass returns the class object for Ganache.GanachePersistentAnimationHandle.
func GetGanacheGanachePersistentAnimationHandleClass() GanacheGanachePersistentAnimationHandleClass {
	return getGanacheGanachePersistentAnimationHandleClass()
}

type GanacheGanachePersistentAnimationHandleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanachePersistentAnimationHandleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanachePersistentAnimationHandleClass) Alloc() GanacheGanachePersistentAnimationHandle {
	rv := objc.SendIfResponds[GanacheGanachePersistentAnimationHandle](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanachePersistentAnimationHandle struct {
	objectivec.Object
}

// GanacheGanachePersistentAnimationHandleFromID constructs a [GanacheGanachePersistentAnimationHandle] from an objc.ID.
func GanacheGanachePersistentAnimationHandleFromID(id objc.ID) GanacheGanachePersistentAnimationHandle {
	return GanacheGanachePersistentAnimationHandle{objectivec.Object{ID: id}}
}

// Ensure GanacheGanachePersistentAnimationHandle implements IGanacheGanachePersistentAnimationHandle.
var _ IGanacheGanachePersistentAnimationHandle = GanacheGanachePersistentAnimationHandle{}

// An interface definition for the [GanacheGanachePersistentAnimationHandle] class.
type IGanacheGanachePersistentAnimationHandle interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanachePersistentAnimationHandle) Autorelease() GanacheGanachePersistentAnimationHandle {
	rv := objc.SendIfResponds[GanacheGanachePersistentAnimationHandle](g.ID, objc.Sel("autorelease"))
	return rv
}
