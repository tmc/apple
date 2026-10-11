// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineRunnerAndBand] class.
var (
	_GTTimelineRunnerAndBandClass     GTTimelineRunnerAndBandClass
	_GTTimelineRunnerAndBandClassOnce sync.Once
)

func getGTTimelineRunnerAndBandClass() GTTimelineRunnerAndBandClass {
	_GTTimelineRunnerAndBandClassOnce.Do(func() {
		_GTTimelineRunnerAndBandClass = GTTimelineRunnerAndBandClass{class: objc.GetClass("_TtC10GTTimeline23GTTimelineRunnerAndBand")}
	})
	return _GTTimelineRunnerAndBandClass
}

// GetGTTimelineRunnerAndBandClass returns the class object for _TtC10GTTimeline23GTTimelineRunnerAndBand.
func GetGTTimelineRunnerAndBandClass() GTTimelineRunnerAndBandClass {
	return getGTTimelineRunnerAndBandClass()
}

type GTTimelineRunnerAndBandClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineRunnerAndBandClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineRunnerAndBandClass) Alloc() GTTimelineRunnerAndBand {
	rv := objc.SendIfResponds[GTTimelineRunnerAndBand](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineRunnerAndBand.Runner]
//   - [GTTimelineRunnerAndBand.Band]
type GTTimelineRunnerAndBand struct {
	objectivec.Object
}

// GTTimelineRunnerAndBandFromID constructs a [GTTimelineRunnerAndBand] from an objc.ID.
func GTTimelineRunnerAndBandFromID(id objc.ID) GTTimelineRunnerAndBand {
	return GTTimelineRunnerAndBand{objectivec.Object{ID: id}}
}

// Ensure GTTimelineRunnerAndBand implements IGTTimelineRunnerAndBand.
var _ IGTTimelineRunnerAndBand = GTTimelineRunnerAndBand{}

// An interface definition for the [GTTimelineRunnerAndBand] class.
//
// # Methods
//
//   - [IGTTimelineRunnerAndBand.Runner]
//   - [IGTTimelineRunnerAndBand.Band]
type IGTTimelineRunnerAndBand interface {
	objectivec.IObject

	// Topic: Methods

	Runner() unsafe.Pointer
	Band() foundation.NSNumber
}

// Init initializes the instance.
func (g GTTimelineRunnerAndBand) Init() GTTimelineRunnerAndBand {
	rv := objc.SendIfResponds[GTTimelineRunnerAndBand](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineRunnerAndBand) Autorelease() GTTimelineRunnerAndBand {
	rv := objc.SendIfResponds[GTTimelineRunnerAndBand](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineRunnerAndBand creates a new GTTimelineRunnerAndBand instance.
func NewGTTimelineRunnerAndBand() GTTimelineRunnerAndBand {
	class := getGTTimelineRunnerAndBandClass()
	rv := objc.SendIfResponds[GTTimelineRunnerAndBand](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTTimelineRunnerAndBand) Runner() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("runner"))
	return rv
}
func (g GTTimelineRunnerAndBand) Band() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("band"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
