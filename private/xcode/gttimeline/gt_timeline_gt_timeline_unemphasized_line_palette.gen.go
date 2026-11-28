// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GTTimelineGTTimelineUnemphasizedLinePalette] class.
var (
	_GTTimelineGTTimelineUnemphasizedLinePaletteClass     GTTimelineGTTimelineUnemphasizedLinePaletteClass
	_GTTimelineGTTimelineUnemphasizedLinePaletteClassOnce sync.Once
)

func getGTTimelineGTTimelineUnemphasizedLinePaletteClass() GTTimelineGTTimelineUnemphasizedLinePaletteClass {
	_GTTimelineGTTimelineUnemphasizedLinePaletteClassOnce.Do(func() {
		_GTTimelineGTTimelineUnemphasizedLinePaletteClass = GTTimelineGTTimelineUnemphasizedLinePaletteClass{class: objc.GetClass("GTTimeline.GTTimelineUnemphasizedLinePalette")}
	})
	return _GTTimelineGTTimelineUnemphasizedLinePaletteClass
}

// GetGTTimelineGTTimelineUnemphasizedLinePaletteClass returns the class object for GTTimeline.GTTimelineUnemphasizedLinePalette.
func GetGTTimelineGTTimelineUnemphasizedLinePaletteClass() GTTimelineGTTimelineUnemphasizedLinePaletteClass {
	return getGTTimelineGTTimelineUnemphasizedLinePaletteClass()
}

type GTTimelineGTTimelineUnemphasizedLinePaletteClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineUnemphasizedLinePaletteClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineUnemphasizedLinePaletteClass) Alloc() GTTimelineGTTimelineUnemphasizedLinePalette {
	rv := objc.SendIfResponds[GTTimelineGTTimelineUnemphasizedLinePalette](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineUnemphasizedLinePalette struct {
	GTTimelineGTTimelineLinePalette
}

// GTTimelineGTTimelineUnemphasizedLinePaletteFromID constructs a [GTTimelineGTTimelineUnemphasizedLinePalette] from an objc.ID.
func GTTimelineGTTimelineUnemphasizedLinePaletteFromID(id objc.ID) GTTimelineGTTimelineUnemphasizedLinePalette {
	return GTTimelineGTTimelineUnemphasizedLinePalette{GTTimelineGTTimelineLinePalette: GTTimelineGTTimelineLinePaletteFromID(id)}
}

// Ensure GTTimelineGTTimelineUnemphasizedLinePalette implements IGTTimelineGTTimelineUnemphasizedLinePalette.
var _ IGTTimelineGTTimelineUnemphasizedLinePalette = GTTimelineGTTimelineUnemphasizedLinePalette{}

// An interface definition for the [GTTimelineGTTimelineUnemphasizedLinePalette] class.
type IGTTimelineGTTimelineUnemphasizedLinePalette interface {
	IGTTimelineGTTimelineLinePalette
}

// Init initializes the instance.
func (g GTTimelineGTTimelineUnemphasizedLinePalette) Init() GTTimelineGTTimelineUnemphasizedLinePalette {
	rv := objc.SendIfResponds[GTTimelineGTTimelineUnemphasizedLinePalette](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineUnemphasizedLinePalette) Autorelease() GTTimelineGTTimelineUnemphasizedLinePalette {
	rv := objc.SendIfResponds[GTTimelineGTTimelineUnemphasizedLinePalette](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineUnemphasizedLinePalette creates a new GTTimelineGTTimelineUnemphasizedLinePalette instance.
func NewGTTimelineGTTimelineUnemphasizedLinePalette() GTTimelineGTTimelineUnemphasizedLinePalette {
	class := getGTTimelineGTTimelineUnemphasizedLinePaletteClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineUnemphasizedLinePalette](objc.ID(class.class), objc.Sel("new"))
	return rv
}
