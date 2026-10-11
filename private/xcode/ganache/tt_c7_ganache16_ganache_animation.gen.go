// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheAnimation] class.
var (
	_GanacheAnimationClass     GanacheAnimationClass
	_GanacheAnimationClassOnce sync.Once
)

func getGanacheAnimationClass() GanacheAnimationClass {
	_GanacheAnimationClassOnce.Do(func() {
		_GanacheAnimationClass = GanacheAnimationClass{class: objc.GetClass("_TtC7Ganache16GanacheAnimation")}
	})
	return _GanacheAnimationClass
}

// GetGanacheAnimationClass returns the class object for _TtC7Ganache16GanacheAnimation.
func GetGanacheAnimationClass() GanacheAnimationClass {
	return getGanacheAnimationClass()
}

type GanacheAnimationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheAnimationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheAnimationClass) Alloc() GanacheAnimation {
	rv := objc.SendIfResponds[GanacheAnimation](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheAnimation struct {
	objectivec.Object
}

// GanacheAnimationFromID constructs a [GanacheAnimation] from an objc.ID.
func GanacheAnimationFromID(id objc.ID) GanacheAnimation {
	return GanacheAnimation{objectivec.Object{ID: id}}
}

// NOTE: GanacheAnimation struct embeds objectivec.Object (parent type unavailable) but
// IGanacheAnimation embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheAnimation] class.
type IGanacheAnimation interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheAnimation) Init() GanacheAnimation {
	rv := objc.SendIfResponds[GanacheAnimation](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheAnimation) Autorelease() GanacheAnimation {
	rv := objc.SendIfResponds[GanacheAnimation](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheAnimation creates a new GanacheAnimation instance.
func NewGanacheAnimation() GanacheAnimation {
	class := getGanacheAnimationClass()
	rv := objc.SendIfResponds[GanacheAnimation](objc.ID(class.class), objc.Sel("new"))
	return rv
}
