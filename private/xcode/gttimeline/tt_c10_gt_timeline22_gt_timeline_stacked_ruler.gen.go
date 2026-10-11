// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineStackedRuler] class.
var (
	_GTTimelineStackedRulerClass     GTTimelineStackedRulerClass
	_GTTimelineStackedRulerClassOnce sync.Once
)

func getGTTimelineStackedRulerClass() GTTimelineStackedRulerClass {
	_GTTimelineStackedRulerClassOnce.Do(func() {
		_GTTimelineStackedRulerClass = GTTimelineStackedRulerClass{class: objc.GetClass("_TtC10GTTimeline22GTTimelineStackedRuler")}
	})
	return _GTTimelineStackedRulerClass
}

// GetGTTimelineStackedRulerClass returns the class object for _TtC10GTTimeline22GTTimelineStackedRuler.
func GetGTTimelineStackedRulerClass() GTTimelineStackedRulerClass {
	return getGTTimelineStackedRulerClass()
}

type GTTimelineStackedRulerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineStackedRulerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineStackedRulerClass) Alloc() GTTimelineStackedRuler {
	rv := objc.SendIfResponds[GTTimelineStackedRuler](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineStackedRuler.PreferredHeightWithExtended]
//   - [GTTimelineStackedRuler.InitWithTimeScales]
//   - [GTTimelineStackedRuler.TopRunner]
//   - [GTTimelineStackedRuler.SetTopRunner]
//   - [GTTimelineStackedRuler.UnderlayRunner]
//   - [GTTimelineStackedRuler.SetUnderlayRunner]
type GTTimelineStackedRuler struct {
	objectivec.Object
}

// GTTimelineStackedRulerFromID constructs a [GTTimelineStackedRuler] from an objc.ID.
func GTTimelineStackedRulerFromID(id objc.ID) GTTimelineStackedRuler {
	return GTTimelineStackedRuler{objectivec.Object{ID: id}}
}

// Ensure GTTimelineStackedRuler implements IGTTimelineStackedRuler.
var _ IGTTimelineStackedRuler = GTTimelineStackedRuler{}

// An interface definition for the [GTTimelineStackedRuler] class.
//
// # Methods
//
//   - [IGTTimelineStackedRuler.PreferredHeightWithExtended]
//   - [IGTTimelineStackedRuler.InitWithTimeScales]
//   - [IGTTimelineStackedRuler.TopRunner]
//   - [IGTTimelineStackedRuler.SetTopRunner]
//   - [IGTTimelineStackedRuler.UnderlayRunner]
//   - [IGTTimelineStackedRuler.SetUnderlayRunner]
type IGTTimelineStackedRuler interface {
	objectivec.IObject

	// Topic: Methods

	PreferredHeightWithExtended(extended bool) int64
	InitWithTimeScales(scales objectivec.IObject) GTTimelineStackedRuler
	TopRunner() unsafe.Pointer
	SetTopRunner(value unsafe.Pointer)
	UnderlayRunner() IGTTimelineSingleRunner
	SetUnderlayRunner(value IGTTimelineSingleRunner)
}

// Init initializes the instance.
func (g GTTimelineStackedRuler) Init() GTTimelineStackedRuler {
	rv := objc.SendIfResponds[GTTimelineStackedRuler](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineStackedRuler) Autorelease() GTTimelineStackedRuler {
	rv := objc.SendIfResponds[GTTimelineStackedRuler](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineStackedRuler creates a new GTTimelineStackedRuler instance.
func NewGTTimelineStackedRuler() GTTimelineStackedRuler {
	class := getGTTimelineStackedRulerClass()
	rv := objc.SendIfResponds[GTTimelineStackedRuler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline22GTTimelineStackedRulerWithTimeScales(scales objectivec.IObject) GTTimelineStackedRuler {
	instance := getGTTimelineStackedRulerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTimeScales:"), scales)
	return GTTimelineStackedRulerFromID(rv)
}

func (g GTTimelineStackedRuler) PreferredHeightWithExtended(extended bool) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("preferredHeightWithExtended:"), extended)
	return rv
}
func (g GTTimelineStackedRuler) InitWithTimeScales(scales objectivec.IObject) GTTimelineStackedRuler {
	rv := objc.SendIfResponds[GTTimelineStackedRuler](g.ID, objc.Sel("initWithTimeScales:"), scales)
	return rv
}

func (g GTTimelineStackedRuler) TopRunner() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("topRunner"))
	return rv
}
func (g GTTimelineStackedRuler) SetTopRunner(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTopRunner:"), value)
}
func (g GTTimelineStackedRuler) UnderlayRunner() IGTTimelineSingleRunner {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("underlayRunner"))
	return GTTimelineSingleRunnerFromID(objc.ID(rv))
}
func (g GTTimelineStackedRuler) SetUnderlayRunner(value IGTTimelineSingleRunner) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUnderlayRunner:"), value)
}
