// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheAnimation] class.
var (
	_GanacheGanacheAnimationClass     GanacheGanacheAnimationClass
	_GanacheGanacheAnimationClassOnce sync.Once
)

func getGanacheGanacheAnimationClass() GanacheGanacheAnimationClass {
	_GanacheGanacheAnimationClassOnce.Do(func() {
		_GanacheGanacheAnimationClass = GanacheGanacheAnimationClass{class: objc.GetClass("Ganache.GanacheAnimation")}
	})
	return _GanacheGanacheAnimationClass
}

// GetGanacheGanacheAnimationClass returns the class object for Ganache.GanacheAnimation.
func GetGanacheGanacheAnimationClass() GanacheGanacheAnimationClass {
	return getGanacheGanacheAnimationClass()
}

type GanacheGanacheAnimationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheAnimationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheAnimationClass) Alloc() GanacheGanacheAnimation {
	rv := objc.SendIfResponds[GanacheGanacheAnimation](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheAnimation struct {
	objectivec.Object
}

// GanacheGanacheAnimationFromID constructs a [GanacheGanacheAnimation] from an objc.ID.
func GanacheGanacheAnimationFromID(id objc.ID) GanacheGanacheAnimation {
	return GanacheGanacheAnimation{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheAnimation implements IGanacheGanacheAnimation.
var _ IGanacheGanacheAnimation = GanacheGanacheAnimation{}

// An interface definition for the [GanacheGanacheAnimation] class.
type IGanacheGanacheAnimation interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheAnimation) Autorelease() GanacheGanacheAnimation {
	rv := objc.SendIfResponds[GanacheGanacheAnimation](g.ID, objc.Sel("autorelease"))
	return rv
}
