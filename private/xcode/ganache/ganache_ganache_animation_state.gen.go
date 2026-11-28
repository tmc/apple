// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheAnimationState] class.
var (
	_GanacheGanacheAnimationStateClass     GanacheGanacheAnimationStateClass
	_GanacheGanacheAnimationStateClassOnce sync.Once
)

func getGanacheGanacheAnimationStateClass() GanacheGanacheAnimationStateClass {
	_GanacheGanacheAnimationStateClassOnce.Do(func() {
		_GanacheGanacheAnimationStateClass = GanacheGanacheAnimationStateClass{class: objc.GetClass("Ganache.GanacheAnimationState")}
	})
	return _GanacheGanacheAnimationStateClass
}

// GetGanacheGanacheAnimationStateClass returns the class object for Ganache.GanacheAnimationState.
func GetGanacheGanacheAnimationStateClass() GanacheGanacheAnimationStateClass {
	return getGanacheGanacheAnimationStateClass()
}

type GanacheGanacheAnimationStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheAnimationStateClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheAnimationStateClass) Alloc() GanacheGanacheAnimationState {
	rv := objc.SendIfResponds[GanacheGanacheAnimationState](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheAnimationState struct {
	objectivec.Object
}

// GanacheGanacheAnimationStateFromID constructs a [GanacheGanacheAnimationState] from an objc.ID.
func GanacheGanacheAnimationStateFromID(id objc.ID) GanacheGanacheAnimationState {
	return GanacheGanacheAnimationState{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheAnimationState implements IGanacheGanacheAnimationState.
var _ IGanacheGanacheAnimationState = GanacheGanacheAnimationState{}

// An interface definition for the [GanacheGanacheAnimationState] class.
type IGanacheGanacheAnimationState interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheAnimationState) Autorelease() GanacheGanacheAnimationState {
	rv := objc.SendIfResponds[GanacheGanacheAnimationState](g.ID, objc.Sel("autorelease"))
	return rv
}
