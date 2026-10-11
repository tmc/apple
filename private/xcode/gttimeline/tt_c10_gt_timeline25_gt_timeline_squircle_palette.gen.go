// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineSquirclePalette] class.
var (
	_GTTimelineSquirclePaletteClass     GTTimelineSquirclePaletteClass
	_GTTimelineSquirclePaletteClassOnce sync.Once
)

func getGTTimelineSquirclePaletteClass() GTTimelineSquirclePaletteClass {
	_GTTimelineSquirclePaletteClassOnce.Do(func() {
		_GTTimelineSquirclePaletteClass = GTTimelineSquirclePaletteClass{class: objc.GetClass("_TtC10GTTimeline25GTTimelineSquirclePalette")}
	})
	return _GTTimelineSquirclePaletteClass
}

// GetGTTimelineSquirclePaletteClass returns the class object for _TtC10GTTimeline25GTTimelineSquirclePalette.
func GetGTTimelineSquirclePaletteClass() GTTimelineSquirclePaletteClass {
	return getGTTimelineSquirclePaletteClass()
}

type GTTimelineSquirclePaletteClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineSquirclePaletteClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineSquirclePaletteClass) Alloc() GTTimelineSquirclePalette {
	rv := objc.SendIfResponds[GTTimelineSquirclePalette](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineSquirclePalette.InitTransform]
//   - [GTTimelineSquirclePalette.InitWithNumberOfColorsGenerate]
type GTTimelineSquirclePalette struct {
	GTTimelinePalette
}

// GTTimelineSquirclePaletteFromID constructs a [GTTimelineSquirclePalette] from an objc.ID.
func GTTimelineSquirclePaletteFromID(id objc.ID) GTTimelineSquirclePalette {
	return GTTimelineSquirclePalette{GTTimelinePalette: GTTimelinePaletteFromID(id)}
}

// Ensure GTTimelineSquirclePalette implements IGTTimelineSquirclePalette.
var _ IGTTimelineSquirclePalette = GTTimelineSquirclePalette{}

// An interface definition for the [GTTimelineSquirclePalette] class.
//
// # Methods
//
//   - [IGTTimelineSquirclePalette.InitTransform]
//   - [IGTTimelineSquirclePalette.InitWithNumberOfColorsGenerate]
type IGTTimelineSquirclePalette interface {
	IGTTimelinePalette

	// Topic: Methods

	InitTransform(init_ objectivec.IObject, transform unsafe.Pointer) GTTimelineSquirclePalette
	InitWithNumberOfColorsGenerate(colors int64, generate unsafe.Pointer) GTTimelineSquirclePalette
}

// Init initializes the instance.
func (g GTTimelineSquirclePalette) Init() GTTimelineSquirclePalette {
	rv := objc.SendIfResponds[GTTimelineSquirclePalette](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineSquirclePalette) Autorelease() GTTimelineSquirclePalette {
	rv := objc.SendIfResponds[GTTimelineSquirclePalette](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineSquirclePalette creates a new GTTimelineSquirclePalette instance.
func NewGTTimelineSquirclePalette() GTTimelineSquirclePalette {
	class := getGTTimelineSquirclePaletteClass()
	rv := objc.SendIfResponds[GTTimelineSquirclePalette](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline25GTTimelineSquirclePaletteTransform(init_ objectivec.IObject, transform unsafe.Pointer) GTTimelineSquirclePalette {
	instance := getGTTimelineSquirclePaletteClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init:transform:"), init_, transform)
	return GTTimelineSquirclePaletteFromID(rv)
}

func NewTtC10GTTimeline25GTTimelineSquirclePaletteWithNumberOfColorsGenerate(colors int64, generate unsafe.Pointer) GTTimelineSquirclePalette {
	instance := getGTTimelineSquirclePaletteClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNumberOfColors:generate:"), colors, generate)
	return GTTimelineSquirclePaletteFromID(rv)
}

func (g GTTimelineSquirclePalette) InitTransform(init_ objectivec.IObject, transform unsafe.Pointer) GTTimelineSquirclePalette {
	rv := objc.SendIfResponds[GTTimelineSquirclePalette](g.ID, objc.Sel("init:transform:"), init_, transform)
	return rv
}
func (g GTTimelineSquirclePalette) InitWithNumberOfColorsGenerate(colors int64, generate unsafe.Pointer) GTTimelineSquirclePalette {
	rv := objc.SendIfResponds[GTTimelineSquirclePalette](g.ID, objc.Sel("initWithNumberOfColors:generate:"), colors, generate)
	return rv
}
