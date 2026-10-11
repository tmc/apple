// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineOverlayedMembersHeightSpecifiedGroupRunner] class.
var (
	_GTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass     GTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass
	_GTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClassOnce sync.Once
)

func getGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass() GTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass {
	_GTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClassOnce.Do(func() {
		_GTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass = GTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass{class: objc.GetClass("_TtC10GTTimeline52GTTimelineOverlayedMembersHeightSpecifiedGroupRunner")}
	})
	return _GTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass
}

// GetGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass returns the class object for _TtC10GTTimeline52GTTimelineOverlayedMembersHeightSpecifiedGroupRunner.
func GetGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass() GTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass {
	return getGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass()
}

type GTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass) Alloc() GTTimelineOverlayedMembersHeightSpecifiedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineOverlayedMembersHeightSpecifiedGroupRunner](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineOverlayedMembersHeightSpecifiedGroupRunner.InitWithSubrunnersHeightsTag]
//   - [GTTimelineOverlayedMembersHeightSpecifiedGroupRunner.Tag]
//   - [GTTimelineOverlayedMembersHeightSpecifiedGroupRunner.SetTag]
//   - [GTTimelineOverlayedMembersHeightSpecifiedGroupRunner.PreferredHeight]
type GTTimelineOverlayedMembersHeightSpecifiedGroupRunner struct {
	objectivec.Object
}

// GTTimelineOverlayedMembersHeightSpecifiedGroupRunnerFromID constructs a [GTTimelineOverlayedMembersHeightSpecifiedGroupRunner] from an objc.ID.
func GTTimelineOverlayedMembersHeightSpecifiedGroupRunnerFromID(id objc.ID) GTTimelineOverlayedMembersHeightSpecifiedGroupRunner {
	return GTTimelineOverlayedMembersHeightSpecifiedGroupRunner{objectivec.Object{ID: id}}
}

// Ensure GTTimelineOverlayedMembersHeightSpecifiedGroupRunner implements IGTTimelineOverlayedMembersHeightSpecifiedGroupRunner.
var _ IGTTimelineOverlayedMembersHeightSpecifiedGroupRunner = GTTimelineOverlayedMembersHeightSpecifiedGroupRunner{}

// An interface definition for the [GTTimelineOverlayedMembersHeightSpecifiedGroupRunner] class.
//
// # Methods
//
//   - [IGTTimelineOverlayedMembersHeightSpecifiedGroupRunner.InitWithSubrunnersHeightsTag]
//   - [IGTTimelineOverlayedMembersHeightSpecifiedGroupRunner.Tag]
//   - [IGTTimelineOverlayedMembersHeightSpecifiedGroupRunner.SetTag]
//   - [IGTTimelineOverlayedMembersHeightSpecifiedGroupRunner.PreferredHeight]
type IGTTimelineOverlayedMembersHeightSpecifiedGroupRunner interface {
	objectivec.IObject

	// Topic: Methods

	InitWithSubrunnersHeightsTag(subrunners objectivec.IObject, heights objectivec.IObject, tag objectivec.IObject) GTTimelineOverlayedMembersHeightSpecifiedGroupRunner
	Tag() objectivec.IObject
	SetTag(value objectivec.IObject)
	PreferredHeight() int64
}

// Init initializes the instance.
func (g GTTimelineOverlayedMembersHeightSpecifiedGroupRunner) Init() GTTimelineOverlayedMembersHeightSpecifiedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineOverlayedMembersHeightSpecifiedGroupRunner](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineOverlayedMembersHeightSpecifiedGroupRunner) Autorelease() GTTimelineOverlayedMembersHeightSpecifiedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineOverlayedMembersHeightSpecifiedGroupRunner](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineOverlayedMembersHeightSpecifiedGroupRunner creates a new GTTimelineOverlayedMembersHeightSpecifiedGroupRunner instance.
func NewGTTimelineOverlayedMembersHeightSpecifiedGroupRunner() GTTimelineOverlayedMembersHeightSpecifiedGroupRunner {
	class := getGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass()
	rv := objc.SendIfResponds[GTTimelineOverlayedMembersHeightSpecifiedGroupRunner](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline52GTTimelineOverlayedMembersHeightSpecifiedGroupRunnerWithSubrunnersHeightsTag(subrunners objectivec.IObject, heights objectivec.IObject, tag objectivec.IObject) GTTimelineOverlayedMembersHeightSpecifiedGroupRunner {
	instance := getGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubrunners:heights:tag:"), subrunners, heights, tag)
	return GTTimelineOverlayedMembersHeightSpecifiedGroupRunnerFromID(rv)
}

func (g GTTimelineOverlayedMembersHeightSpecifiedGroupRunner) InitWithSubrunnersHeightsTag(subrunners objectivec.IObject, heights objectivec.IObject, tag objectivec.IObject) GTTimelineOverlayedMembersHeightSpecifiedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineOverlayedMembersHeightSpecifiedGroupRunner](g.ID, objc.Sel("initWithSubrunners:heights:tag:"), subrunners, heights, tag)
	return rv
}

func (g GTTimelineOverlayedMembersHeightSpecifiedGroupRunner) Tag() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tag"))
	return objectivec.Object{ID: rv}
}
func (g GTTimelineOverlayedMembersHeightSpecifiedGroupRunner) SetTag(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTag:"), value)
}
func (g GTTimelineOverlayedMembersHeightSpecifiedGroupRunner) PreferredHeight() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("preferredHeight"))
	return rv
}
