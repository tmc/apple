// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanachePalette] class.
var (
	_GanachePaletteClass     GanachePaletteClass
	_GanachePaletteClassOnce sync.Once
)

func getGanachePaletteClass() GanachePaletteClass {
	_GanachePaletteClassOnce.Do(func() {
		_GanachePaletteClass = GanachePaletteClass{class: objc.GetClass("_TtCC10GTTimeline25GTTimelineSquirclePalette14GanachePalette")}
	})
	return _GanachePaletteClass
}

// GetGanachePaletteClass returns the class object for _TtCC10GTTimeline25GTTimelineSquirclePalette14GanachePalette.
func GetGanachePaletteClass() GanachePaletteClass {
	return getGanachePaletteClass()
}

type GanachePaletteClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanachePaletteClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanachePaletteClass) Alloc() GanachePalette {
	rv := objc.SendIfResponds[GanachePalette](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanachePalette struct {
	objectivec.Object
}

// GanachePaletteFromID constructs a [GanachePalette] from an objc.ID.
func GanachePaletteFromID(id objc.ID) GanachePalette {
	return GanachePalette{objectivec.Object{ID: id}}
}

// NOTE: GanachePalette struct embeds objectivec.Object (parent type unavailable) but
// IGanachePalette embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanachePalette] class.
type IGanachePalette interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanachePalette) Init() GanachePalette {
	rv := objc.SendIfResponds[GanachePalette](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanachePalette) Autorelease() GanachePalette {
	rv := objc.SendIfResponds[GanachePalette](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanachePalette creates a new GanachePalette instance.
func NewGanachePalette() GanachePalette {
	class := getGanachePaletteClass()
	rv := objc.SendIfResponds[GanachePalette](objc.ID(class.class), objc.Sel("new"))
	return rv
}
