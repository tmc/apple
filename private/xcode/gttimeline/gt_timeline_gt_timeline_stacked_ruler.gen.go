// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineStackedRuler] class.
var (
	_GTTimelineGTTimelineStackedRulerClass     GTTimelineGTTimelineStackedRulerClass
	_GTTimelineGTTimelineStackedRulerClassOnce sync.Once
)

func getGTTimelineGTTimelineStackedRulerClass() GTTimelineGTTimelineStackedRulerClass {
	_GTTimelineGTTimelineStackedRulerClassOnce.Do(func() {
		_GTTimelineGTTimelineStackedRulerClass = GTTimelineGTTimelineStackedRulerClass{class: objc.GetClass("GTTimeline.GTTimelineStackedRuler")}
	})
	return _GTTimelineGTTimelineStackedRulerClass
}

// GetGTTimelineGTTimelineStackedRulerClass returns the class object for GTTimeline.GTTimelineStackedRuler.
func GetGTTimelineGTTimelineStackedRulerClass() GTTimelineGTTimelineStackedRulerClass {
	return getGTTimelineGTTimelineStackedRulerClass()
}

type GTTimelineGTTimelineStackedRulerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineStackedRulerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineStackedRulerClass) Alloc() GTTimelineGTTimelineStackedRuler {
	rv := objc.SendIfResponds[GTTimelineGTTimelineStackedRuler](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineStackedRuler.PreferredHeightWithExtended]
//   - [GTTimelineGTTimelineStackedRuler.TopRunner]
//   - [GTTimelineGTTimelineStackedRuler.SetTopRunner]
//   - [GTTimelineGTTimelineStackedRuler.UnderlayRunner]
//   - [GTTimelineGTTimelineStackedRuler.SetUnderlayRunner]
//   - [GTTimelineGTTimelineStackedRuler.InitWithTimeScales]
type GTTimelineGTTimelineStackedRuler struct {
	objectivec.Object
}

// GTTimelineGTTimelineStackedRulerFromID constructs a [GTTimelineGTTimelineStackedRuler] from an objc.ID.
func GTTimelineGTTimelineStackedRulerFromID(id objc.ID) GTTimelineGTTimelineStackedRuler {
	return GTTimelineGTTimelineStackedRuler{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineStackedRuler implements IGTTimelineGTTimelineStackedRuler.
var _ IGTTimelineGTTimelineStackedRuler = GTTimelineGTTimelineStackedRuler{}

// An interface definition for the [GTTimelineGTTimelineStackedRuler] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineStackedRuler.PreferredHeightWithExtended]
//   - [IGTTimelineGTTimelineStackedRuler.TopRunner]
//   - [IGTTimelineGTTimelineStackedRuler.SetTopRunner]
//   - [IGTTimelineGTTimelineStackedRuler.UnderlayRunner]
//   - [IGTTimelineGTTimelineStackedRuler.SetUnderlayRunner]
//   - [IGTTimelineGTTimelineStackedRuler.InitWithTimeScales]
type IGTTimelineGTTimelineStackedRuler interface {
	objectivec.IObject

	// Topic: Methods

	PreferredHeightWithExtended(extended bool) int64
	TopRunner() unsafe.Pointer
	SetTopRunner(value unsafe.Pointer)
	UnderlayRunner() unsafe.Pointer
	SetUnderlayRunner(value unsafe.Pointer)
	InitWithTimeScales(scales objectivec.IObject) GTTimelineGTTimelineStackedRuler
}

// Init initializes the instance.
func (g GTTimelineGTTimelineStackedRuler) Init() GTTimelineGTTimelineStackedRuler {
	rv := objc.SendIfResponds[GTTimelineGTTimelineStackedRuler](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineStackedRuler) Autorelease() GTTimelineGTTimelineStackedRuler {
	rv := objc.SendIfResponds[GTTimelineGTTimelineStackedRuler](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineStackedRuler creates a new GTTimelineGTTimelineStackedRuler instance.
func NewGTTimelineGTTimelineStackedRuler() GTTimelineGTTimelineStackedRuler {
	class := getGTTimelineGTTimelineStackedRulerClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineStackedRuler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineStackedRulerWithTimeScales(scales objectivec.IObject) GTTimelineGTTimelineStackedRuler {
	instance := getGTTimelineGTTimelineStackedRulerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTimeScales:"), scales)
	return GTTimelineGTTimelineStackedRulerFromID(rv)
}

func (g GTTimelineGTTimelineStackedRuler) PreferredHeightWithExtended(extended bool) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("preferredHeightWithExtended:"), extended)
	return rv
}
func (g GTTimelineGTTimelineStackedRuler) InitWithTimeScales(scales objectivec.IObject) GTTimelineGTTimelineStackedRuler {
	rv := objc.SendIfResponds[GTTimelineGTTimelineStackedRuler](g.ID, objc.Sel("initWithTimeScales:"), scales)
	return rv
}

func (g GTTimelineGTTimelineStackedRuler) TopRunner() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("topRunner"))
	return rv
}
func (g GTTimelineGTTimelineStackedRuler) SetTopRunner(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTopRunner:"), value)
}
func (g GTTimelineGTTimelineStackedRuler) UnderlayRunner() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("underlayRunner"))
	return rv
}
func (g GTTimelineGTTimelineStackedRuler) SetUnderlayRunner(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUnderlayRunner:"), value)
}
