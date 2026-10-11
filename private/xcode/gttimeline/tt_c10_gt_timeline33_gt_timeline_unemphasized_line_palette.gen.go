// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineUnemphasizedLinePalette] class.
var (
	_GTTimelineUnemphasizedLinePaletteClass     GTTimelineUnemphasizedLinePaletteClass
	_GTTimelineUnemphasizedLinePaletteClassOnce sync.Once
)

func getGTTimelineUnemphasizedLinePaletteClass() GTTimelineUnemphasizedLinePaletteClass {
	_GTTimelineUnemphasizedLinePaletteClassOnce.Do(func() {
		_GTTimelineUnemphasizedLinePaletteClass = GTTimelineUnemphasizedLinePaletteClass{class: objc.GetClass("_TtC10GTTimeline33GTTimelineUnemphasizedLinePalette")}
	})
	return _GTTimelineUnemphasizedLinePaletteClass
}

// GetGTTimelineUnemphasizedLinePaletteClass returns the class object for _TtC10GTTimeline33GTTimelineUnemphasizedLinePalette.
func GetGTTimelineUnemphasizedLinePaletteClass() GTTimelineUnemphasizedLinePaletteClass {
	return getGTTimelineUnemphasizedLinePaletteClass()
}

type GTTimelineUnemphasizedLinePaletteClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineUnemphasizedLinePaletteClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineUnemphasizedLinePaletteClass) Alloc() GTTimelineUnemphasizedLinePalette {
	rv := objc.SendIfResponds[GTTimelineUnemphasizedLinePalette](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineUnemphasizedLinePalette struct {
	GTTimelineLinePalette
}

// GTTimelineUnemphasizedLinePaletteFromID constructs a [GTTimelineUnemphasizedLinePalette] from an objc.ID.
func GTTimelineUnemphasizedLinePaletteFromID(id objc.ID) GTTimelineUnemphasizedLinePalette {
	return GTTimelineUnemphasizedLinePalette{GTTimelineLinePalette: GTTimelineLinePaletteFromID(id)}
}

// Ensure GTTimelineUnemphasizedLinePalette implements IGTTimelineUnemphasizedLinePalette.
var _ IGTTimelineUnemphasizedLinePalette = GTTimelineUnemphasizedLinePalette{}

// An interface definition for the [GTTimelineUnemphasizedLinePalette] class.
type IGTTimelineUnemphasizedLinePalette interface {
	IGTTimelineLinePalette
}

// Init initializes the instance.
func (g GTTimelineUnemphasizedLinePalette) Init() GTTimelineUnemphasizedLinePalette {
	rv := objc.SendIfResponds[GTTimelineUnemphasizedLinePalette](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineUnemphasizedLinePalette) Autorelease() GTTimelineUnemphasizedLinePalette {
	rv := objc.SendIfResponds[GTTimelineUnemphasizedLinePalette](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineUnemphasizedLinePalette creates a new GTTimelineUnemphasizedLinePalette instance.
func NewGTTimelineUnemphasizedLinePalette() GTTimelineUnemphasizedLinePalette {
	class := getGTTimelineUnemphasizedLinePaletteClass()
	rv := objc.SendIfResponds[GTTimelineUnemphasizedLinePalette](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline33GTTimelineUnemphasizedLinePaletteTransform(init_ objectivec.IObject, transform unsafe.Pointer) GTTimelineUnemphasizedLinePalette {
	instance := getGTTimelineUnemphasizedLinePaletteClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init:transform:"), init_, transform)
	return GTTimelineUnemphasizedLinePaletteFromID(rv)
}
