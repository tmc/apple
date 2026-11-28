// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineOverlayedGroupRunner] class.
var (
	_GTTimelineGTTimelineOverlayedGroupRunnerClass     GTTimelineGTTimelineOverlayedGroupRunnerClass
	_GTTimelineGTTimelineOverlayedGroupRunnerClassOnce sync.Once
)

func getGTTimelineGTTimelineOverlayedGroupRunnerClass() GTTimelineGTTimelineOverlayedGroupRunnerClass {
	_GTTimelineGTTimelineOverlayedGroupRunnerClassOnce.Do(func() {
		_GTTimelineGTTimelineOverlayedGroupRunnerClass = GTTimelineGTTimelineOverlayedGroupRunnerClass{class: objc.GetClass("GTTimeline.GTTimelineOverlayedGroupRunner")}
	})
	return _GTTimelineGTTimelineOverlayedGroupRunnerClass
}

// GetGTTimelineGTTimelineOverlayedGroupRunnerClass returns the class object for GTTimeline.GTTimelineOverlayedGroupRunner.
func GetGTTimelineGTTimelineOverlayedGroupRunnerClass() GTTimelineGTTimelineOverlayedGroupRunnerClass {
	return getGTTimelineGTTimelineOverlayedGroupRunnerClass()
}

type GTTimelineGTTimelineOverlayedGroupRunnerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineOverlayedGroupRunnerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineOverlayedGroupRunnerClass) Alloc() GTTimelineGTTimelineOverlayedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineOverlayedGroupRunner](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineOverlayedGroupRunner.PreferredHeight]
//   - [GTTimelineGTTimelineOverlayedGroupRunner.Tag]
//   - [GTTimelineGTTimelineOverlayedGroupRunner.SetTag]
//   - [GTTimelineGTTimelineOverlayedGroupRunner.InitWithSubrunnersTag]
type GTTimelineGTTimelineOverlayedGroupRunner struct {
	objectivec.Object
}

// GTTimelineGTTimelineOverlayedGroupRunnerFromID constructs a [GTTimelineGTTimelineOverlayedGroupRunner] from an objc.ID.
func GTTimelineGTTimelineOverlayedGroupRunnerFromID(id objc.ID) GTTimelineGTTimelineOverlayedGroupRunner {
	return GTTimelineGTTimelineOverlayedGroupRunner{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineOverlayedGroupRunner implements IGTTimelineGTTimelineOverlayedGroupRunner.
var _ IGTTimelineGTTimelineOverlayedGroupRunner = GTTimelineGTTimelineOverlayedGroupRunner{}

// An interface definition for the [GTTimelineGTTimelineOverlayedGroupRunner] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineOverlayedGroupRunner.PreferredHeight]
//   - [IGTTimelineGTTimelineOverlayedGroupRunner.Tag]
//   - [IGTTimelineGTTimelineOverlayedGroupRunner.SetTag]
//   - [IGTTimelineGTTimelineOverlayedGroupRunner.InitWithSubrunnersTag]
type IGTTimelineGTTimelineOverlayedGroupRunner interface {
	objectivec.IObject

	// Topic: Methods

	PreferredHeight() int64
	Tag() objectivec.IObject
	SetTag(value objectivec.IObject)
	InitWithSubrunnersTag(subrunners objectivec.IObject, tag objectivec.IObject) GTTimelineGTTimelineOverlayedGroupRunner
}

// Init initializes the instance.
func (g GTTimelineGTTimelineOverlayedGroupRunner) Init() GTTimelineGTTimelineOverlayedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineOverlayedGroupRunner](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineOverlayedGroupRunner) Autorelease() GTTimelineGTTimelineOverlayedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineOverlayedGroupRunner](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineOverlayedGroupRunner creates a new GTTimelineGTTimelineOverlayedGroupRunner instance.
func NewGTTimelineGTTimelineOverlayedGroupRunner() GTTimelineGTTimelineOverlayedGroupRunner {
	class := getGTTimelineGTTimelineOverlayedGroupRunnerClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineOverlayedGroupRunner](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineOverlayedGroupRunnerWithSubrunnersTag(subrunners objectivec.IObject, tag objectivec.IObject) GTTimelineGTTimelineOverlayedGroupRunner {
	instance := getGTTimelineGTTimelineOverlayedGroupRunnerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubrunners:tag:"), subrunners, tag)
	return GTTimelineGTTimelineOverlayedGroupRunnerFromID(rv)
}

func (g GTTimelineGTTimelineOverlayedGroupRunner) InitWithSubrunnersTag(subrunners objectivec.IObject, tag objectivec.IObject) GTTimelineGTTimelineOverlayedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineOverlayedGroupRunner](g.ID, objc.Sel("initWithSubrunners:tag:"), subrunners, tag)
	return rv
}

func (g GTTimelineGTTimelineOverlayedGroupRunner) PreferredHeight() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("preferredHeight"))
	return rv
}
func (g GTTimelineGTTimelineOverlayedGroupRunner) Tag() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tag"))
	return objectivec.Object{ID: rv}
}
func (g GTTimelineGTTimelineOverlayedGroupRunner) SetTag(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTag:"), value)
}
