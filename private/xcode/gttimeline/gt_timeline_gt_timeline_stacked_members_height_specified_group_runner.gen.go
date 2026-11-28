// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner] class.
var (
	_GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass     GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass
	_GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClassOnce sync.Once
)

func getGTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass() GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass {
	_GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClassOnce.Do(func() {
		_GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass = GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass{class: objc.GetClass("GTTimeline.GTTimelineStackedMembersHeightSpecifiedGroupRunner")}
	})
	return _GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass
}

// GetGTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass returns the class object for GTTimeline.GTTimelineStackedMembersHeightSpecifiedGroupRunner.
func GetGTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass() GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass {
	return getGTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass()
}

type GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass) Alloc() GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner.PreferredHeight]
//   - [GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner.Tag]
//   - [GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner.SetTag]
//   - [GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner.InitWithSubrunnersHeightsInterRunnerDistanceDrawsBordersTag]
type GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner struct {
	objectivec.Object
}

// GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerFromID constructs a [GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner] from an objc.ID.
func GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerFromID(id objc.ID) GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner {
	return GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner implements IGTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner.
var _ IGTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner = GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner{}

// An interface definition for the [GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner.PreferredHeight]
//   - [IGTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner.Tag]
//   - [IGTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner.SetTag]
//   - [IGTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner.InitWithSubrunnersHeightsInterRunnerDistanceDrawsBordersTag]
type IGTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner interface {
	objectivec.IObject

	// Topic: Methods

	PreferredHeight() int64
	Tag() objectivec.IObject
	SetTag(value objectivec.IObject)
	InitWithSubrunnersHeightsInterRunnerDistanceDrawsBordersTag(subrunners objectivec.IObject, heights objectivec.IObject, distance int64, borders bool, tag objectivec.IObject) GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner
}

// Init initializes the instance.
func (g GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner) Init() GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner) Autorelease() GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner creates a new GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner instance.
func NewGTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner() GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner {
	class := getGTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerWithSubrunnersHeightsInterRunnerDistanceDrawsBordersTag(subrunners objectivec.IObject, heights objectivec.IObject, distance int64, borders bool, tag objectivec.IObject) GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner {
	instance := getGTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubrunners:heights:interRunnerDistance:drawsBorders:tag:"), subrunners, heights, distance, borders, tag)
	return GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunnerFromID(rv)
}

func (g GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner) InitWithSubrunnersHeightsInterRunnerDistanceDrawsBordersTag(subrunners objectivec.IObject, heights objectivec.IObject, distance int64, borders bool, tag objectivec.IObject) GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner](g.ID, objc.Sel("initWithSubrunners:heights:interRunnerDistance:drawsBorders:tag:"), subrunners, heights, distance, borders, tag)
	return rv
}

func (g GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner) PreferredHeight() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("preferredHeight"))
	return rv
}
func (g GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner) Tag() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tag"))
	return objectivec.Object{ID: rv}
}
func (g GTTimelineGTTimelineStackedMembersHeightSpecifiedGroupRunner) SetTag(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTag:"), value)
}
