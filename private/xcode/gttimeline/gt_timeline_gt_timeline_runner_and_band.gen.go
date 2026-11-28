// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineRunnerAndBand] class.
var (
	_GTTimelineGTTimelineRunnerAndBandClass     GTTimelineGTTimelineRunnerAndBandClass
	_GTTimelineGTTimelineRunnerAndBandClassOnce sync.Once
)

func getGTTimelineGTTimelineRunnerAndBandClass() GTTimelineGTTimelineRunnerAndBandClass {
	_GTTimelineGTTimelineRunnerAndBandClassOnce.Do(func() {
		_GTTimelineGTTimelineRunnerAndBandClass = GTTimelineGTTimelineRunnerAndBandClass{class: objc.GetClass("GTTimeline.GTTimelineRunnerAndBand")}
	})
	return _GTTimelineGTTimelineRunnerAndBandClass
}

// GetGTTimelineGTTimelineRunnerAndBandClass returns the class object for GTTimeline.GTTimelineRunnerAndBand.
func GetGTTimelineGTTimelineRunnerAndBandClass() GTTimelineGTTimelineRunnerAndBandClass {
	return getGTTimelineGTTimelineRunnerAndBandClass()
}

type GTTimelineGTTimelineRunnerAndBandClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineRunnerAndBandClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineRunnerAndBandClass) Alloc() GTTimelineGTTimelineRunnerAndBand {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRunnerAndBand](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineRunnerAndBand.Band]
//   - [GTTimelineGTTimelineRunnerAndBand.Runner]
type GTTimelineGTTimelineRunnerAndBand struct {
	objectivec.Object
}

// GTTimelineGTTimelineRunnerAndBandFromID constructs a [GTTimelineGTTimelineRunnerAndBand] from an objc.ID.
func GTTimelineGTTimelineRunnerAndBandFromID(id objc.ID) GTTimelineGTTimelineRunnerAndBand {
	return GTTimelineGTTimelineRunnerAndBand{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineRunnerAndBand implements IGTTimelineGTTimelineRunnerAndBand.
var _ IGTTimelineGTTimelineRunnerAndBand = GTTimelineGTTimelineRunnerAndBand{}

// An interface definition for the [GTTimelineGTTimelineRunnerAndBand] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineRunnerAndBand.Band]
//   - [IGTTimelineGTTimelineRunnerAndBand.Runner]
type IGTTimelineGTTimelineRunnerAndBand interface {
	objectivec.IObject

	// Topic: Methods

	Band() foundation.NSNumber
	Runner() unsafe.Pointer
}

// Init initializes the instance.
func (g GTTimelineGTTimelineRunnerAndBand) Init() GTTimelineGTTimelineRunnerAndBand {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRunnerAndBand](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineRunnerAndBand) Autorelease() GTTimelineGTTimelineRunnerAndBand {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRunnerAndBand](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineRunnerAndBand creates a new GTTimelineGTTimelineRunnerAndBand instance.
func NewGTTimelineGTTimelineRunnerAndBand() GTTimelineGTTimelineRunnerAndBand {
	class := getGTTimelineGTTimelineRunnerAndBandClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineRunnerAndBand](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTTimelineGTTimelineRunnerAndBand) Band() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("band"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (g GTTimelineGTTimelineRunnerAndBand) Runner() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("runner"))
	return rv
}
