// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplayActivityPerformFrameTiming] class.
var (
	_GTMTLReplayActivityPerformFrameTimingClass     GTMTLReplayActivityPerformFrameTimingClass
	_GTMTLReplayActivityPerformFrameTimingClassOnce sync.Once
)

func getGTMTLReplayActivityPerformFrameTimingClass() GTMTLReplayActivityPerformFrameTimingClass {
	_GTMTLReplayActivityPerformFrameTimingClassOnce.Do(func() {
		_GTMTLReplayActivityPerformFrameTimingClass = GTMTLReplayActivityPerformFrameTimingClass{class: objc.GetClass("GTMTLReplayActivityPerformFrameTiming")}
	})
	return _GTMTLReplayActivityPerformFrameTimingClass
}

// GetGTMTLReplayActivityPerformFrameTimingClass returns the class object for GTMTLReplayActivityPerformFrameTiming.
func GetGTMTLReplayActivityPerformFrameTimingClass() GTMTLReplayActivityPerformFrameTimingClass {
	return getGTMTLReplayActivityPerformFrameTimingClass()
}

type GTMTLReplayActivityPerformFrameTimingClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplayActivityPerformFrameTimingClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplayActivityPerformFrameTimingClass) Alloc() GTMTLReplayActivityPerformFrameTiming {
	rv := objc.SendIfResponds[GTMTLReplayActivityPerformFrameTiming](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplayActivityPerformFrameTiming.InitWithIndex]
type GTMTLReplayActivityPerformFrameTiming struct {
	GTMTLReplayActivity
}

// GTMTLReplayActivityPerformFrameTimingFromID constructs a [GTMTLReplayActivityPerformFrameTiming] from an objc.ID.
func GTMTLReplayActivityPerformFrameTimingFromID(id objc.ID) GTMTLReplayActivityPerformFrameTiming {
	return GTMTLReplayActivityPerformFrameTiming{GTMTLReplayActivity: GTMTLReplayActivityFromID(id)}
}

// Ensure GTMTLReplayActivityPerformFrameTiming implements IGTMTLReplayActivityPerformFrameTiming.
var _ IGTMTLReplayActivityPerformFrameTiming = GTMTLReplayActivityPerformFrameTiming{}

// An interface definition for the [GTMTLReplayActivityPerformFrameTiming] class.
//
// # Methods
//
//   - [IGTMTLReplayActivityPerformFrameTiming.InitWithIndex]
type IGTMTLReplayActivityPerformFrameTiming interface {
	IGTMTLReplayActivity

	// Topic: Methods

	InitWithIndex(index int32) GTMTLReplayActivityPerformFrameTiming
}

// Init initializes the instance.
func (g GTMTLReplayActivityPerformFrameTiming) Init() GTMTLReplayActivityPerformFrameTiming {
	rv := objc.SendIfResponds[GTMTLReplayActivityPerformFrameTiming](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplayActivityPerformFrameTiming) Autorelease() GTMTLReplayActivityPerformFrameTiming {
	rv := objc.SendIfResponds[GTMTLReplayActivityPerformFrameTiming](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplayActivityPerformFrameTiming creates a new GTMTLReplayActivityPerformFrameTiming instance.
func NewGTMTLReplayActivityPerformFrameTiming() GTMTLReplayActivityPerformFrameTiming {
	class := getGTMTLReplayActivityPerformFrameTimingClass()
	rv := objc.SendIfResponds[GTMTLReplayActivityPerformFrameTiming](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplayActivityPerformFrameTimingWithIndex(index int32) GTMTLReplayActivityPerformFrameTiming {
	instance := getGTMTLReplayActivityPerformFrameTimingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIndex:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayActivityPerformFrameTiming{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIndex:"), index)
	return GTMTLReplayActivityPerformFrameTimingFromID(rv)
}

func NewGTMTLReplayActivityPerformFrameTimingWithType(type_ objectivec.IObject) GTMTLReplayActivityPerformFrameTiming {
	instance := getGTMTLReplayActivityPerformFrameTimingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayActivityPerformFrameTiming{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:"), type_)
	return GTMTLReplayActivityPerformFrameTimingFromID(rv)
}

func (g GTMTLReplayActivityPerformFrameTiming) InitWithIndex(index int32) GTMTLReplayActivityPerformFrameTiming {
	rv := objc.SendIfResponds[GTMTLReplayActivityPerformFrameTiming](g.ID, objc.Sel("initWithIndex:"), index)
	return rv
}
