// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheAnimationState] class.
var (
	_GanacheAnimationStateClass     GanacheAnimationStateClass
	_GanacheAnimationStateClassOnce sync.Once
)

func getGanacheAnimationStateClass() GanacheAnimationStateClass {
	_GanacheAnimationStateClassOnce.Do(func() {
		_GanacheAnimationStateClass = GanacheAnimationStateClass{class: objc.GetClass("_TtC7Ganache21GanacheAnimationState")}
	})
	return _GanacheAnimationStateClass
}

// GetGanacheAnimationStateClass returns the class object for _TtC7Ganache21GanacheAnimationState.
func GetGanacheAnimationStateClass() GanacheAnimationStateClass {
	return getGanacheAnimationStateClass()
}

type GanacheAnimationStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheAnimationStateClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheAnimationStateClass) Alloc() GanacheAnimationState {
	rv := objc.SendIfResponds[GanacheAnimationState](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheAnimationState struct {
	objectivec.Object
}

// GanacheAnimationStateFromID constructs a [GanacheAnimationState] from an objc.ID.
func GanacheAnimationStateFromID(id objc.ID) GanacheAnimationState {
	return GanacheAnimationState{objectivec.Object{ID: id}}
}

// NOTE: GanacheAnimationState struct embeds objectivec.Object (parent type unavailable) but
// IGanacheAnimationState embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheAnimationState] class.
type IGanacheAnimationState interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheAnimationState) Init() GanacheAnimationState {
	rv := objc.SendIfResponds[GanacheAnimationState](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheAnimationState) Autorelease() GanacheAnimationState {
	rv := objc.SendIfResponds[GanacheAnimationState](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheAnimationState creates a new GanacheAnimationState instance.
func NewGanacheAnimationState() GanacheAnimationState {
	class := getGanacheAnimationStateClass()
	rv := objc.SendIfResponds[GanacheAnimationState](objc.ID(class.class), objc.Sel("new"))
	return rv
}
