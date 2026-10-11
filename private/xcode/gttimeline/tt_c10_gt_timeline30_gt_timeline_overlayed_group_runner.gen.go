// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineOverlayedGroupRunner] class.
var (
	_GTTimelineOverlayedGroupRunnerClass     GTTimelineOverlayedGroupRunnerClass
	_GTTimelineOverlayedGroupRunnerClassOnce sync.Once
)

func getGTTimelineOverlayedGroupRunnerClass() GTTimelineOverlayedGroupRunnerClass {
	_GTTimelineOverlayedGroupRunnerClassOnce.Do(func() {
		_GTTimelineOverlayedGroupRunnerClass = GTTimelineOverlayedGroupRunnerClass{class: objc.GetClass("_TtC10GTTimeline30GTTimelineOverlayedGroupRunner")}
	})
	return _GTTimelineOverlayedGroupRunnerClass
}

// GetGTTimelineOverlayedGroupRunnerClass returns the class object for _TtC10GTTimeline30GTTimelineOverlayedGroupRunner.
func GetGTTimelineOverlayedGroupRunnerClass() GTTimelineOverlayedGroupRunnerClass {
	return getGTTimelineOverlayedGroupRunnerClass()
}

type GTTimelineOverlayedGroupRunnerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineOverlayedGroupRunnerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineOverlayedGroupRunnerClass) Alloc() GTTimelineOverlayedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineOverlayedGroupRunner](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineOverlayedGroupRunner.InitWithSubrunnersTag]
//   - [GTTimelineOverlayedGroupRunner.Tag]
//   - [GTTimelineOverlayedGroupRunner.SetTag]
//   - [GTTimelineOverlayedGroupRunner.PreferredHeight]
type GTTimelineOverlayedGroupRunner struct {
	objectivec.Object
}

// GTTimelineOverlayedGroupRunnerFromID constructs a [GTTimelineOverlayedGroupRunner] from an objc.ID.
func GTTimelineOverlayedGroupRunnerFromID(id objc.ID) GTTimelineOverlayedGroupRunner {
	return GTTimelineOverlayedGroupRunner{objectivec.Object{ID: id}}
}

// Ensure GTTimelineOverlayedGroupRunner implements IGTTimelineOverlayedGroupRunner.
var _ IGTTimelineOverlayedGroupRunner = GTTimelineOverlayedGroupRunner{}

// An interface definition for the [GTTimelineOverlayedGroupRunner] class.
//
// # Methods
//
//   - [IGTTimelineOverlayedGroupRunner.InitWithSubrunnersTag]
//   - [IGTTimelineOverlayedGroupRunner.Tag]
//   - [IGTTimelineOverlayedGroupRunner.SetTag]
//   - [IGTTimelineOverlayedGroupRunner.PreferredHeight]
type IGTTimelineOverlayedGroupRunner interface {
	objectivec.IObject

	// Topic: Methods

	InitWithSubrunnersTag(subrunners objectivec.IObject, tag objectivec.IObject) GTTimelineOverlayedGroupRunner
	Tag() objectivec.IObject
	SetTag(value objectivec.IObject)
	PreferredHeight() int64
}

// Init initializes the instance.
func (g GTTimelineOverlayedGroupRunner) Init() GTTimelineOverlayedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineOverlayedGroupRunner](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineOverlayedGroupRunner) Autorelease() GTTimelineOverlayedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineOverlayedGroupRunner](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineOverlayedGroupRunner creates a new GTTimelineOverlayedGroupRunner instance.
func NewGTTimelineOverlayedGroupRunner() GTTimelineOverlayedGroupRunner {
	class := getGTTimelineOverlayedGroupRunnerClass()
	rv := objc.SendIfResponds[GTTimelineOverlayedGroupRunner](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline30GTTimelineOverlayedGroupRunnerWithSubrunnersTag(subrunners objectivec.IObject, tag objectivec.IObject) GTTimelineOverlayedGroupRunner {
	instance := getGTTimelineOverlayedGroupRunnerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubrunners:tag:"), subrunners, tag)
	return GTTimelineOverlayedGroupRunnerFromID(rv)
}

func (g GTTimelineOverlayedGroupRunner) InitWithSubrunnersTag(subrunners objectivec.IObject, tag objectivec.IObject) GTTimelineOverlayedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineOverlayedGroupRunner](g.ID, objc.Sel("initWithSubrunners:tag:"), subrunners, tag)
	return rv
}

func (g GTTimelineOverlayedGroupRunner) Tag() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tag"))
	return objectivec.Object{ID: rv}
}
func (g GTTimelineOverlayedGroupRunner) SetTag(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTag:"), value)
}
func (g GTTimelineOverlayedGroupRunner) PreferredHeight() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("preferredHeight"))
	return rv
}
