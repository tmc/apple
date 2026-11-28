// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner] class.
var (
	_GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass     GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass
	_GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClassOnce sync.Once
)

func getGTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass() GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass {
	_GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClassOnce.Do(func() {
		_GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass = GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass{class: objc.GetClass("GTTimeline.GTTimelineOverlayedMembersHeightSpecifiedGroupRunner")}
	})
	return _GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass
}

// GetGTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass returns the class object for GTTimeline.GTTimelineOverlayedMembersHeightSpecifiedGroupRunner.
func GetGTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass() GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass {
	return getGTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass()
}

type GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass) Alloc() GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner.PreferredHeight]
//   - [GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner.Tag]
//   - [GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner.SetTag]
//   - [GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner.InitWithSubrunnersHeightsTag]
type GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner struct {
	objectivec.Object
}

// GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerFromID constructs a [GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner] from an objc.ID.
func GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerFromID(id objc.ID) GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner {
	return GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner implements IGTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner.
var _ IGTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner = GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner{}

// An interface definition for the [GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner.PreferredHeight]
//   - [IGTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner.Tag]
//   - [IGTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner.SetTag]
//   - [IGTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner.InitWithSubrunnersHeightsTag]
type IGTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner interface {
	objectivec.IObject

	// Topic: Methods

	PreferredHeight() int64
	Tag() objectivec.IObject
	SetTag(value objectivec.IObject)
	InitWithSubrunnersHeightsTag(subrunners objectivec.IObject, heights objectivec.IObject, tag objectivec.IObject) GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner
}

// Init initializes the instance.
func (g GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner) Init() GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner) Autorelease() GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner creates a new GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner instance.
func NewGTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner() GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner {
	class := getGTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerWithSubrunnersHeightsTag(subrunners objectivec.IObject, heights objectivec.IObject, tag objectivec.IObject) GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner {
	instance := getGTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubrunners:heights:tag:"), subrunners, heights, tag)
	return GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunnerFromID(rv)
}

func (g GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner) InitWithSubrunnersHeightsTag(subrunners objectivec.IObject, heights objectivec.IObject, tag objectivec.IObject) GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner](g.ID, objc.Sel("initWithSubrunners:heights:tag:"), subrunners, heights, tag)
	return rv
}

func (g GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner) PreferredHeight() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("preferredHeight"))
	return rv
}
func (g GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner) Tag() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tag"))
	return objectivec.Object{ID: rv}
}
func (g GTTimelineGTTimelineOverlayedMembersHeightSpecifiedGroupRunner) SetTag(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTag:"), value)
}
