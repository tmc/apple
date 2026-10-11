// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineStackedMembersHeightSpecifiedGroupRunner] class.
var (
	_GTTimelineStackedMembersHeightSpecifiedGroupRunnerClass     GTTimelineStackedMembersHeightSpecifiedGroupRunnerClass
	_GTTimelineStackedMembersHeightSpecifiedGroupRunnerClassOnce sync.Once
)

func getGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass() GTTimelineStackedMembersHeightSpecifiedGroupRunnerClass {
	_GTTimelineStackedMembersHeightSpecifiedGroupRunnerClassOnce.Do(func() {
		_GTTimelineStackedMembersHeightSpecifiedGroupRunnerClass = GTTimelineStackedMembersHeightSpecifiedGroupRunnerClass{class: objc.GetClass("_TtC10GTTimeline50GTTimelineStackedMembersHeightSpecifiedGroupRunner")}
	})
	return _GTTimelineStackedMembersHeightSpecifiedGroupRunnerClass
}

// GetGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass returns the class object for _TtC10GTTimeline50GTTimelineStackedMembersHeightSpecifiedGroupRunner.
func GetGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass() GTTimelineStackedMembersHeightSpecifiedGroupRunnerClass {
	return getGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass()
}

type GTTimelineStackedMembersHeightSpecifiedGroupRunnerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineStackedMembersHeightSpecifiedGroupRunnerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineStackedMembersHeightSpecifiedGroupRunnerClass) Alloc() GTTimelineStackedMembersHeightSpecifiedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineStackedMembersHeightSpecifiedGroupRunner](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineStackedMembersHeightSpecifiedGroupRunner.InitWithSubrunnersHeightsInterRunnerDistanceDrawsBordersTag]
//   - [GTTimelineStackedMembersHeightSpecifiedGroupRunner.Tag]
//   - [GTTimelineStackedMembersHeightSpecifiedGroupRunner.SetTag]
//   - [GTTimelineStackedMembersHeightSpecifiedGroupRunner.PreferredHeight]
type GTTimelineStackedMembersHeightSpecifiedGroupRunner struct {
	objectivec.Object
}

// GTTimelineStackedMembersHeightSpecifiedGroupRunnerFromID constructs a [GTTimelineStackedMembersHeightSpecifiedGroupRunner] from an objc.ID.
func GTTimelineStackedMembersHeightSpecifiedGroupRunnerFromID(id objc.ID) GTTimelineStackedMembersHeightSpecifiedGroupRunner {
	return GTTimelineStackedMembersHeightSpecifiedGroupRunner{objectivec.Object{ID: id}}
}

// Ensure GTTimelineStackedMembersHeightSpecifiedGroupRunner implements IGTTimelineStackedMembersHeightSpecifiedGroupRunner.
var _ IGTTimelineStackedMembersHeightSpecifiedGroupRunner = GTTimelineStackedMembersHeightSpecifiedGroupRunner{}

// An interface definition for the [GTTimelineStackedMembersHeightSpecifiedGroupRunner] class.
//
// # Methods
//
//   - [IGTTimelineStackedMembersHeightSpecifiedGroupRunner.InitWithSubrunnersHeightsInterRunnerDistanceDrawsBordersTag]
//   - [IGTTimelineStackedMembersHeightSpecifiedGroupRunner.Tag]
//   - [IGTTimelineStackedMembersHeightSpecifiedGroupRunner.SetTag]
//   - [IGTTimelineStackedMembersHeightSpecifiedGroupRunner.PreferredHeight]
type IGTTimelineStackedMembersHeightSpecifiedGroupRunner interface {
	objectivec.IObject

	// Topic: Methods

	InitWithSubrunnersHeightsInterRunnerDistanceDrawsBordersTag(subrunners objectivec.IObject, heights objectivec.IObject, distance int64, borders bool, tag objectivec.IObject) GTTimelineStackedMembersHeightSpecifiedGroupRunner
	Tag() objectivec.IObject
	SetTag(value objectivec.IObject)
	PreferredHeight() int64
}

// Init initializes the instance.
func (g GTTimelineStackedMembersHeightSpecifiedGroupRunner) Init() GTTimelineStackedMembersHeightSpecifiedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineStackedMembersHeightSpecifiedGroupRunner](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineStackedMembersHeightSpecifiedGroupRunner) Autorelease() GTTimelineStackedMembersHeightSpecifiedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineStackedMembersHeightSpecifiedGroupRunner](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineStackedMembersHeightSpecifiedGroupRunner creates a new GTTimelineStackedMembersHeightSpecifiedGroupRunner instance.
func NewGTTimelineStackedMembersHeightSpecifiedGroupRunner() GTTimelineStackedMembersHeightSpecifiedGroupRunner {
	class := getGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass()
	rv := objc.SendIfResponds[GTTimelineStackedMembersHeightSpecifiedGroupRunner](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline50GTTimelineStackedMembersHeightSpecifiedGroupRunnerWithSubrunnersHeightsInterRunnerDistanceDrawsBordersTag(subrunners objectivec.IObject, heights objectivec.IObject, distance int64, borders bool, tag objectivec.IObject) GTTimelineStackedMembersHeightSpecifiedGroupRunner {
	instance := getGTTimelineStackedMembersHeightSpecifiedGroupRunnerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubrunners:heights:interRunnerDistance:drawsBorders:tag:"), subrunners, heights, distance, borders, tag)
	return GTTimelineStackedMembersHeightSpecifiedGroupRunnerFromID(rv)
}

func (g GTTimelineStackedMembersHeightSpecifiedGroupRunner) InitWithSubrunnersHeightsInterRunnerDistanceDrawsBordersTag(subrunners objectivec.IObject, heights objectivec.IObject, distance int64, borders bool, tag objectivec.IObject) GTTimelineStackedMembersHeightSpecifiedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineStackedMembersHeightSpecifiedGroupRunner](g.ID, objc.Sel("initWithSubrunners:heights:interRunnerDistance:drawsBorders:tag:"), subrunners, heights, distance, borders, tag)
	return rv
}

func (g GTTimelineStackedMembersHeightSpecifiedGroupRunner) Tag() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tag"))
	return objectivec.Object{ID: rv}
}
func (g GTTimelineStackedMembersHeightSpecifiedGroupRunner) SetTag(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTag:"), value)
}
func (g GTTimelineStackedMembersHeightSpecifiedGroupRunner) PreferredHeight() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("preferredHeight"))
	return rv
}
