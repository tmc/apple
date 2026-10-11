// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineNonTransformedPalette] class.
var (
	_GTTimelineNonTransformedPaletteClass     GTTimelineNonTransformedPaletteClass
	_GTTimelineNonTransformedPaletteClassOnce sync.Once
)

func getGTTimelineNonTransformedPaletteClass() GTTimelineNonTransformedPaletteClass {
	_GTTimelineNonTransformedPaletteClassOnce.Do(func() {
		_GTTimelineNonTransformedPaletteClass = GTTimelineNonTransformedPaletteClass{class: objc.GetClass("_TtC10GTTimeline31GTTimelineNonTransformedPalette")}
	})
	return _GTTimelineNonTransformedPaletteClass
}

// GetGTTimelineNonTransformedPaletteClass returns the class object for _TtC10GTTimeline31GTTimelineNonTransformedPalette.
func GetGTTimelineNonTransformedPaletteClass() GTTimelineNonTransformedPaletteClass {
	return getGTTimelineNonTransformedPaletteClass()
}

type GTTimelineNonTransformedPaletteClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineNonTransformedPaletteClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineNonTransformedPaletteClass) Alloc() GTTimelineNonTransformedPalette {
	rv := objc.SendIfResponds[GTTimelineNonTransformedPalette](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineNonTransformedPalette.InitWithValue]
type GTTimelineNonTransformedPalette struct {
	GTTimelinePalette
}

// GTTimelineNonTransformedPaletteFromID constructs a [GTTimelineNonTransformedPalette] from an objc.ID.
func GTTimelineNonTransformedPaletteFromID(id objc.ID) GTTimelineNonTransformedPalette {
	return GTTimelineNonTransformedPalette{GTTimelinePalette: GTTimelinePaletteFromID(id)}
}

// Ensure GTTimelineNonTransformedPalette implements IGTTimelineNonTransformedPalette.
var _ IGTTimelineNonTransformedPalette = GTTimelineNonTransformedPalette{}

// An interface definition for the [GTTimelineNonTransformedPalette] class.
//
// # Methods
//
//   - [IGTTimelineNonTransformedPalette.InitWithValue]
type IGTTimelineNonTransformedPalette interface {
	IGTTimelinePalette

	// Topic: Methods

	InitWithValue(init_ objectivec.IObject) GTTimelineNonTransformedPalette
}

// Init initializes the instance.
func (g GTTimelineNonTransformedPalette) Init() GTTimelineNonTransformedPalette {
	rv := objc.SendIfResponds[GTTimelineNonTransformedPalette](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineNonTransformedPalette) Autorelease() GTTimelineNonTransformedPalette {
	rv := objc.SendIfResponds[GTTimelineNonTransformedPalette](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineNonTransformedPalette creates a new GTTimelineNonTransformedPalette instance.
func NewGTTimelineNonTransformedPalette() GTTimelineNonTransformedPalette {
	class := getGTTimelineNonTransformedPaletteClass()
	rv := objc.SendIfResponds[GTTimelineNonTransformedPalette](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline31GTTimelineNonTransformedPaletteWithValue(init_ objectivec.IObject) GTTimelineNonTransformedPalette {
	instance := getGTTimelineNonTransformedPaletteClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init:"), init_)
	return GTTimelineNonTransformedPaletteFromID(rv)
}

func (g GTTimelineNonTransformedPalette) InitWithValue(init_ objectivec.IObject) GTTimelineNonTransformedPalette {
	rv := objc.SendIfResponds[GTTimelineNonTransformedPalette](g.ID, objc.Sel("init:"), init_)
	return rv
}
