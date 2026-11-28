// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineNonTransformedPalette] class.
var (
	_GTTimelineGTTimelineNonTransformedPaletteClass     GTTimelineGTTimelineNonTransformedPaletteClass
	_GTTimelineGTTimelineNonTransformedPaletteClassOnce sync.Once
)

func getGTTimelineGTTimelineNonTransformedPaletteClass() GTTimelineGTTimelineNonTransformedPaletteClass {
	_GTTimelineGTTimelineNonTransformedPaletteClassOnce.Do(func() {
		_GTTimelineGTTimelineNonTransformedPaletteClass = GTTimelineGTTimelineNonTransformedPaletteClass{class: objc.GetClass("GTTimeline.GTTimelineNonTransformedPalette")}
	})
	return _GTTimelineGTTimelineNonTransformedPaletteClass
}

// GetGTTimelineGTTimelineNonTransformedPaletteClass returns the class object for GTTimeline.GTTimelineNonTransformedPalette.
func GetGTTimelineGTTimelineNonTransformedPaletteClass() GTTimelineGTTimelineNonTransformedPaletteClass {
	return getGTTimelineGTTimelineNonTransformedPaletteClass()
}

type GTTimelineGTTimelineNonTransformedPaletteClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineNonTransformedPaletteClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineNonTransformedPaletteClass) Alloc() GTTimelineGTTimelineNonTransformedPalette {
	rv := objc.SendIfResponds[GTTimelineGTTimelineNonTransformedPalette](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineNonTransformedPalette.InitWithValue]
type GTTimelineGTTimelineNonTransformedPalette struct {
	GTTimelineGTTimelinePalette
}

// GTTimelineGTTimelineNonTransformedPaletteFromID constructs a [GTTimelineGTTimelineNonTransformedPalette] from an objc.ID.
func GTTimelineGTTimelineNonTransformedPaletteFromID(id objc.ID) GTTimelineGTTimelineNonTransformedPalette {
	return GTTimelineGTTimelineNonTransformedPalette{GTTimelineGTTimelinePalette: GTTimelineGTTimelinePaletteFromID(id)}
}

// Ensure GTTimelineGTTimelineNonTransformedPalette implements IGTTimelineGTTimelineNonTransformedPalette.
var _ IGTTimelineGTTimelineNonTransformedPalette = GTTimelineGTTimelineNonTransformedPalette{}

// An interface definition for the [GTTimelineGTTimelineNonTransformedPalette] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineNonTransformedPalette.InitWithValue]
type IGTTimelineGTTimelineNonTransformedPalette interface {
	IGTTimelineGTTimelinePalette

	// Topic: Methods

	InitWithValue(init_ objectivec.IObject) GTTimelineGTTimelineNonTransformedPalette
}

// Init initializes the instance.
func (g GTTimelineGTTimelineNonTransformedPalette) Init() GTTimelineGTTimelineNonTransformedPalette {
	rv := objc.SendIfResponds[GTTimelineGTTimelineNonTransformedPalette](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineNonTransformedPalette) Autorelease() GTTimelineGTTimelineNonTransformedPalette {
	rv := objc.SendIfResponds[GTTimelineGTTimelineNonTransformedPalette](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineNonTransformedPalette creates a new GTTimelineGTTimelineNonTransformedPalette instance.
func NewGTTimelineGTTimelineNonTransformedPalette() GTTimelineGTTimelineNonTransformedPalette {
	class := getGTTimelineGTTimelineNonTransformedPaletteClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineNonTransformedPalette](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineNonTransformedPaletteWithValue(init_ objectivec.IObject) GTTimelineGTTimelineNonTransformedPalette {
	instance := getGTTimelineGTTimelineNonTransformedPaletteClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init:"), init_)
	return GTTimelineGTTimelineNonTransformedPaletteFromID(rv)
}

func (g GTTimelineGTTimelineNonTransformedPalette) InitWithValue(init_ objectivec.IObject) GTTimelineGTTimelineNonTransformedPalette {
	rv := objc.SendIfResponds[GTTimelineGTTimelineNonTransformedPalette](g.ID, objc.Sel("init:"), init_)
	return rv
}
