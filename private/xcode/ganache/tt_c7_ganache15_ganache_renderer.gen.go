// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheRenderer] class.
var (
	_GanacheRendererClass     GanacheRendererClass
	_GanacheRendererClassOnce sync.Once
)

func getGanacheRendererClass() GanacheRendererClass {
	_GanacheRendererClassOnce.Do(func() {
		_GanacheRendererClass = GanacheRendererClass{class: objc.GetClass("_TtC7Ganache15GanacheRenderer")}
	})
	return _GanacheRendererClass
}

// GetGanacheRendererClass returns the class object for _TtC7Ganache15GanacheRenderer.
func GetGanacheRendererClass() GanacheRendererClass {
	return getGanacheRendererClass()
}

type GanacheRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheRendererClass) Alloc() GanacheRenderer {
	rv := objc.SendIfResponds[GanacheRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheRenderer struct {
	objectivec.Object
}

// GanacheRendererFromID constructs a [GanacheRenderer] from an objc.ID.
func GanacheRendererFromID(id objc.ID) GanacheRenderer {
	return GanacheRenderer{objectivec.Object{ID: id}}
}

// NOTE: GanacheRenderer struct embeds objectivec.Object (parent type unavailable) but
// IGanacheRenderer embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheRenderer] class.
type IGanacheRenderer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheRenderer) Init() GanacheRenderer {
	rv := objc.SendIfResponds[GanacheRenderer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheRenderer) Autorelease() GanacheRenderer {
	rv := objc.SendIfResponds[GanacheRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheRenderer creates a new GanacheRenderer instance.
func NewGanacheRenderer() GanacheRenderer {
	class := getGanacheRendererClass()
	rv := objc.SendIfResponds[GanacheRenderer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
