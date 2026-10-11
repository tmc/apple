// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelinePalette] class.
var (
	_GTTimelinePaletteClass     GTTimelinePaletteClass
	_GTTimelinePaletteClassOnce sync.Once
)

func getGTTimelinePaletteClass() GTTimelinePaletteClass {
	_GTTimelinePaletteClassOnce.Do(func() {
		_GTTimelinePaletteClass = GTTimelinePaletteClass{class: objc.GetClass("_TtC10GTTimeline17GTTimelinePalette")}
	})
	return _GTTimelinePaletteClass
}

// GetGTTimelinePaletteClass returns the class object for _TtC10GTTimeline17GTTimelinePalette.
func GetGTTimelinePaletteClass() GTTimelinePaletteClass {
	return getGTTimelinePaletteClass()
}

type GTTimelinePaletteClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelinePaletteClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelinePaletteClass) Alloc() GTTimelinePalette {
	rv := objc.SendIfResponds[GTTimelinePalette](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelinePalette struct {
	objectivec.Object
}

// GTTimelinePaletteFromID constructs a [GTTimelinePalette] from an objc.ID.
func GTTimelinePaletteFromID(id objc.ID) GTTimelinePalette {
	return GTTimelinePalette{objectivec.Object{ID: id}}
}

// Ensure GTTimelinePalette implements IGTTimelinePalette.
var _ IGTTimelinePalette = GTTimelinePalette{}

// An interface definition for the [GTTimelinePalette] class.
type IGTTimelinePalette interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelinePalette) Init() GTTimelinePalette {
	rv := objc.SendIfResponds[GTTimelinePalette](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelinePalette) Autorelease() GTTimelinePalette {
	rv := objc.SendIfResponds[GTTimelinePalette](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelinePalette creates a new GTTimelinePalette instance.
func NewGTTimelinePalette() GTTimelinePalette {
	class := getGTTimelinePaletteClass()
	rv := objc.SendIfResponds[GTTimelinePalette](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_GTTimelinePaletteClass GTTimelinePaletteClass) DefaultThemeColors() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTimelinePaletteClass.class), objc.Sel("defaultThemeColors"))
	return objectivec.Object{ID: rv}
}
func (_GTTimelinePaletteClass GTTimelinePaletteClass) DefaultPalette() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTTimelinePaletteClass.class), objc.Sel("defaultPalette"))
	return objectivec.Object{ID: rv}
}
func (_GTTimelinePaletteClass GTTimelinePaletteClass) TransformGPUTimelineColor() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](objc.ID(_GTTimelinePaletteClass.class), objc.Sel("transformGPUTimelineColor"))
	return rv
}
func (_GTTimelinePaletteClass GTTimelinePaletteClass) TransformInstrumentsColor() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](objc.ID(_GTTimelinePaletteClass.class), objc.Sel("transformInstrumentsColor"))
	return rv
}
