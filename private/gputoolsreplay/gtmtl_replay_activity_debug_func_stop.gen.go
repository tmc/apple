// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplayActivityDebugFuncStop] class.
var (
	_GTMTLReplayActivityDebugFuncStopClass     GTMTLReplayActivityDebugFuncStopClass
	_GTMTLReplayActivityDebugFuncStopClassOnce sync.Once
)

func getGTMTLReplayActivityDebugFuncStopClass() GTMTLReplayActivityDebugFuncStopClass {
	_GTMTLReplayActivityDebugFuncStopClassOnce.Do(func() {
		_GTMTLReplayActivityDebugFuncStopClass = GTMTLReplayActivityDebugFuncStopClass{class: objc.GetClass("GTMTLReplayActivityDebugFuncStop")}
	})
	return _GTMTLReplayActivityDebugFuncStopClass
}

// GetGTMTLReplayActivityDebugFuncStopClass returns the class object for GTMTLReplayActivityDebugFuncStop.
func GetGTMTLReplayActivityDebugFuncStopClass() GTMTLReplayActivityDebugFuncStopClass {
	return getGTMTLReplayActivityDebugFuncStopClass()
}

type GTMTLReplayActivityDebugFuncStopClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplayActivityDebugFuncStopClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplayActivityDebugFuncStopClass) Alloc() GTMTLReplayActivityDebugFuncStop {
	rv := objc.SendIfResponds[GTMTLReplayActivityDebugFuncStop](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplayActivityDebugFuncStop.InitWithCurrentIndexTargetIndex]
type GTMTLReplayActivityDebugFuncStop struct {
	GTMTLReplayActivity
}

// GTMTLReplayActivityDebugFuncStopFromID constructs a [GTMTLReplayActivityDebugFuncStop] from an objc.ID.
func GTMTLReplayActivityDebugFuncStopFromID(id objc.ID) GTMTLReplayActivityDebugFuncStop {
	return GTMTLReplayActivityDebugFuncStop{GTMTLReplayActivity: GTMTLReplayActivityFromID(id)}
}

// Ensure GTMTLReplayActivityDebugFuncStop implements IGTMTLReplayActivityDebugFuncStop.
var _ IGTMTLReplayActivityDebugFuncStop = GTMTLReplayActivityDebugFuncStop{}

// An interface definition for the [GTMTLReplayActivityDebugFuncStop] class.
//
// # Methods
//
//   - [IGTMTLReplayActivityDebugFuncStop.InitWithCurrentIndexTargetIndex]
type IGTMTLReplayActivityDebugFuncStop interface {
	IGTMTLReplayActivity

	// Topic: Methods

	InitWithCurrentIndexTargetIndex(index unsafe.Pointer, index2 unsafe.Pointer) GTMTLReplayActivityDebugFuncStop
}

// Init initializes the instance.
func (g GTMTLReplayActivityDebugFuncStop) Init() GTMTLReplayActivityDebugFuncStop {
	rv := objc.SendIfResponds[GTMTLReplayActivityDebugFuncStop](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplayActivityDebugFuncStop) Autorelease() GTMTLReplayActivityDebugFuncStop {
	rv := objc.SendIfResponds[GTMTLReplayActivityDebugFuncStop](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplayActivityDebugFuncStop creates a new GTMTLReplayActivityDebugFuncStop instance.
func NewGTMTLReplayActivityDebugFuncStop() GTMTLReplayActivityDebugFuncStop {
	class := getGTMTLReplayActivityDebugFuncStopClass()
	rv := objc.SendIfResponds[GTMTLReplayActivityDebugFuncStop](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplayActivityDebugFuncStopWithCurrentIndexTargetIndex(index unsafe.Pointer, index2 unsafe.Pointer) GTMTLReplayActivityDebugFuncStop {
	instance := getGTMTLReplayActivityDebugFuncStopClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCurrentIndex:targetIndex:"), index, index2)
	return GTMTLReplayActivityDebugFuncStopFromID(rv)
}

func NewGTMTLReplayActivityDebugFuncStopWithType(type_ objectivec.IObject) GTMTLReplayActivityDebugFuncStop {
	instance := getGTMTLReplayActivityDebugFuncStopClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:"), type_)
	return GTMTLReplayActivityDebugFuncStopFromID(rv)
}

func (g GTMTLReplayActivityDebugFuncStop) InitWithCurrentIndexTargetIndex(index unsafe.Pointer, index2 unsafe.Pointer) GTMTLReplayActivityDebugFuncStop {
	rv := objc.SendIfResponds[GTMTLReplayActivityDebugFuncStop](g.ID, objc.Sel("initWithCurrentIndex:targetIndex:"), index, index2)
	return rv
}
