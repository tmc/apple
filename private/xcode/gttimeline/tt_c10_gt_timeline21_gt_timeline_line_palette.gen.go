// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineLinePalette] class.
var (
	_GTTimelineLinePaletteClass     GTTimelineLinePaletteClass
	_GTTimelineLinePaletteClassOnce sync.Once
)

func getGTTimelineLinePaletteClass() GTTimelineLinePaletteClass {
	_GTTimelineLinePaletteClassOnce.Do(func() {
		_GTTimelineLinePaletteClass = GTTimelineLinePaletteClass{class: objc.GetClass("_TtC10GTTimeline21GTTimelineLinePalette")}
	})
	return _GTTimelineLinePaletteClass
}

// GetGTTimelineLinePaletteClass returns the class object for _TtC10GTTimeline21GTTimelineLinePalette.
func GetGTTimelineLinePaletteClass() GTTimelineLinePaletteClass {
	return getGTTimelineLinePaletteClass()
}

type GTTimelineLinePaletteClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineLinePaletteClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineLinePaletteClass) Alloc() GTTimelineLinePalette {
	rv := objc.SendIfResponds[GTTimelineLinePalette](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineLinePalette.InitTransform]
type GTTimelineLinePalette struct {
	GTTimelinePalette
}

// GTTimelineLinePaletteFromID constructs a [GTTimelineLinePalette] from an objc.ID.
func GTTimelineLinePaletteFromID(id objc.ID) GTTimelineLinePalette {
	return GTTimelineLinePalette{GTTimelinePalette: GTTimelinePaletteFromID(id)}
}

// Ensure GTTimelineLinePalette implements IGTTimelineLinePalette.
var _ IGTTimelineLinePalette = GTTimelineLinePalette{}

// An interface definition for the [GTTimelineLinePalette] class.
//
// # Methods
//
//   - [IGTTimelineLinePalette.InitTransform]
type IGTTimelineLinePalette interface {
	IGTTimelinePalette

	// Topic: Methods

	InitTransform(init_ objectivec.IObject, transform unsafe.Pointer) GTTimelineLinePalette
}

// Init initializes the instance.
func (g GTTimelineLinePalette) Init() GTTimelineLinePalette {
	rv := objc.SendIfResponds[GTTimelineLinePalette](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineLinePalette) Autorelease() GTTimelineLinePalette {
	rv := objc.SendIfResponds[GTTimelineLinePalette](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineLinePalette creates a new GTTimelineLinePalette instance.
func NewGTTimelineLinePalette() GTTimelineLinePalette {
	class := getGTTimelineLinePaletteClass()
	rv := objc.SendIfResponds[GTTimelineLinePalette](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline21GTTimelineLinePaletteTransform(init_ objectivec.IObject, transform unsafe.Pointer) GTTimelineLinePalette {
	instance := getGTTimelineLinePaletteClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init:transform:"), init_, transform)
	return GTTimelineLinePaletteFromID(rv)
}

func (g GTTimelineLinePalette) InitTransform(init_ objectivec.IObject, transform unsafe.Pointer) GTTimelineLinePalette {
	rv := objc.SendIfResponds[GTTimelineLinePalette](g.ID, objc.Sel("init:transform:"), init_, transform)
	return rv
}
