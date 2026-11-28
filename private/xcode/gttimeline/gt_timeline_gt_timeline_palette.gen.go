// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelinePalette] class.
var (
	_GTTimelineGTTimelinePaletteClass     GTTimelineGTTimelinePaletteClass
	_GTTimelineGTTimelinePaletteClassOnce sync.Once
)

func getGTTimelineGTTimelinePaletteClass() GTTimelineGTTimelinePaletteClass {
	_GTTimelineGTTimelinePaletteClassOnce.Do(func() {
		_GTTimelineGTTimelinePaletteClass = GTTimelineGTTimelinePaletteClass{class: objc.GetClass("GTTimeline.GTTimelinePalette")}
	})
	return _GTTimelineGTTimelinePaletteClass
}

// GetGTTimelineGTTimelinePaletteClass returns the class object for GTTimeline.GTTimelinePalette.
func GetGTTimelineGTTimelinePaletteClass() GTTimelineGTTimelinePaletteClass {
	return getGTTimelineGTTimelinePaletteClass()
}

type GTTimelineGTTimelinePaletteClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelinePaletteClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelinePaletteClass) Alloc() GTTimelineGTTimelinePalette {
	rv := objc.SendIfResponds[GTTimelineGTTimelinePalette](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelinePalette struct {
	objectivec.Object
}

// GTTimelineGTTimelinePaletteFromID constructs a [GTTimelineGTTimelinePalette] from an objc.ID.
func GTTimelineGTTimelinePaletteFromID(id objc.ID) GTTimelineGTTimelinePalette {
	return GTTimelineGTTimelinePalette{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelinePalette implements IGTTimelineGTTimelinePalette.
var _ IGTTimelineGTTimelinePalette = GTTimelineGTTimelinePalette{}

// An interface definition for the [GTTimelineGTTimelinePalette] class.
type IGTTimelineGTTimelinePalette interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineGTTimelinePalette) Init() GTTimelineGTTimelinePalette {
	rv := objc.SendIfResponds[GTTimelineGTTimelinePalette](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelinePalette) Autorelease() GTTimelineGTTimelinePalette {
	rv := objc.SendIfResponds[GTTimelineGTTimelinePalette](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelinePalette creates a new GTTimelineGTTimelinePalette instance.
func NewGTTimelineGTTimelinePalette() GTTimelineGTTimelinePalette {
	class := getGTTimelineGTTimelinePaletteClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelinePalette](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_GTTimelineGTTimelinePaletteClass GTTimelineGTTimelinePaletteClass) DefaultPalette() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTimelineGTTimelinePaletteClass.class), objc.Sel("defaultPalette"))
	return objectivec.Object{ID: rv}
}
func (_GTTimelineGTTimelinePaletteClass GTTimelineGTTimelinePaletteClass) DefaultThemeColors() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTimelineGTTimelinePaletteClass.class), objc.Sel("defaultThemeColors"))
	return objectivec.Object{ID: rv}
}
func (_GTTimelineGTTimelinePaletteClass GTTimelineGTTimelinePaletteClass) TransformGPUTimelineColor() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](objc.ID(_GTTimelineGTTimelinePaletteClass.class), objc.Sel("transformGPUTimelineColor"))
	return rv
}
func (_GTTimelineGTTimelinePaletteClass GTTimelineGTTimelinePaletteClass) TransformInstrumentsColor() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](objc.ID(_GTTimelineGTTimelinePaletteClass.class), objc.Sel("transformInstrumentsColor"))
	return rv
}
