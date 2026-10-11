// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheMagnificationAnimatable] class.
var (
	_GanacheMagnificationAnimatableClass     GanacheMagnificationAnimatableClass
	_GanacheMagnificationAnimatableClassOnce sync.Once
)

func getGanacheMagnificationAnimatableClass() GanacheMagnificationAnimatableClass {
	_GanacheMagnificationAnimatableClassOnce.Do(func() {
		_GanacheMagnificationAnimatableClass = GanacheMagnificationAnimatableClass{class: objc.GetClass("_TtC7Ganache30GanacheMagnificationAnimatable")}
	})
	return _GanacheMagnificationAnimatableClass
}

// GetGanacheMagnificationAnimatableClass returns the class object for _TtC7Ganache30GanacheMagnificationAnimatable.
func GetGanacheMagnificationAnimatableClass() GanacheMagnificationAnimatableClass {
	return getGanacheMagnificationAnimatableClass()
}

type GanacheMagnificationAnimatableClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheMagnificationAnimatableClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheMagnificationAnimatableClass) Alloc() GanacheMagnificationAnimatable {
	rv := objc.SendIfResponds[GanacheMagnificationAnimatable](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheMagnificationAnimatable struct {
	objectivec.Object
}

// GanacheMagnificationAnimatableFromID constructs a [GanacheMagnificationAnimatable] from an objc.ID.
func GanacheMagnificationAnimatableFromID(id objc.ID) GanacheMagnificationAnimatable {
	return GanacheMagnificationAnimatable{objectivec.Object{ID: id}}
}

// NOTE: GanacheMagnificationAnimatable struct embeds objectivec.Object (parent type unavailable) but
// IGanacheMagnificationAnimatable embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheMagnificationAnimatable] class.
type IGanacheMagnificationAnimatable interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheMagnificationAnimatable) Init() GanacheMagnificationAnimatable {
	rv := objc.SendIfResponds[GanacheMagnificationAnimatable](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheMagnificationAnimatable) Autorelease() GanacheMagnificationAnimatable {
	rv := objc.SendIfResponds[GanacheMagnificationAnimatable](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheMagnificationAnimatable creates a new GanacheMagnificationAnimatable instance.
func NewGanacheMagnificationAnimatable() GanacheMagnificationAnimatable {
	class := getGanacheMagnificationAnimatableClass()
	rv := objc.SendIfResponds[GanacheMagnificationAnimatable](objc.ID(class.class), objc.Sel("new"))
	return rv
}
