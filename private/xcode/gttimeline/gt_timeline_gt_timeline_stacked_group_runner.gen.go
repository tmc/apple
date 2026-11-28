// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineStackedGroupRunner] class.
var (
	_GTTimelineGTTimelineStackedGroupRunnerClass     GTTimelineGTTimelineStackedGroupRunnerClass
	_GTTimelineGTTimelineStackedGroupRunnerClassOnce sync.Once
)

func getGTTimelineGTTimelineStackedGroupRunnerClass() GTTimelineGTTimelineStackedGroupRunnerClass {
	_GTTimelineGTTimelineStackedGroupRunnerClassOnce.Do(func() {
		_GTTimelineGTTimelineStackedGroupRunnerClass = GTTimelineGTTimelineStackedGroupRunnerClass{class: objc.GetClass("GTTimeline.GTTimelineStackedGroupRunner")}
	})
	return _GTTimelineGTTimelineStackedGroupRunnerClass
}

// GetGTTimelineGTTimelineStackedGroupRunnerClass returns the class object for GTTimeline.GTTimelineStackedGroupRunner.
func GetGTTimelineGTTimelineStackedGroupRunnerClass() GTTimelineGTTimelineStackedGroupRunnerClass {
	return getGTTimelineGTTimelineStackedGroupRunnerClass()
}

type GTTimelineGTTimelineStackedGroupRunnerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineStackedGroupRunnerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineStackedGroupRunnerClass) Alloc() GTTimelineGTTimelineStackedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineStackedGroupRunner](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineStackedGroupRunner.PreferredHeight]
//   - [GTTimelineGTTimelineStackedGroupRunner.Tag]
//   - [GTTimelineGTTimelineStackedGroupRunner.SetTag]
//   - [GTTimelineGTTimelineStackedGroupRunner.InitWithSubrunnersRunnerSpacingTag]
type GTTimelineGTTimelineStackedGroupRunner struct {
	objectivec.Object
}

// GTTimelineGTTimelineStackedGroupRunnerFromID constructs a [GTTimelineGTTimelineStackedGroupRunner] from an objc.ID.
func GTTimelineGTTimelineStackedGroupRunnerFromID(id objc.ID) GTTimelineGTTimelineStackedGroupRunner {
	return GTTimelineGTTimelineStackedGroupRunner{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineStackedGroupRunner implements IGTTimelineGTTimelineStackedGroupRunner.
var _ IGTTimelineGTTimelineStackedGroupRunner = GTTimelineGTTimelineStackedGroupRunner{}

// An interface definition for the [GTTimelineGTTimelineStackedGroupRunner] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineStackedGroupRunner.PreferredHeight]
//   - [IGTTimelineGTTimelineStackedGroupRunner.Tag]
//   - [IGTTimelineGTTimelineStackedGroupRunner.SetTag]
//   - [IGTTimelineGTTimelineStackedGroupRunner.InitWithSubrunnersRunnerSpacingTag]
type IGTTimelineGTTimelineStackedGroupRunner interface {
	objectivec.IObject

	// Topic: Methods

	PreferredHeight() int64
	Tag() objectivec.IObject
	SetTag(value objectivec.IObject)
	InitWithSubrunnersRunnerSpacingTag(subrunners objectivec.IObject, spacing int64, tag objectivec.IObject) GTTimelineGTTimelineStackedGroupRunner
}

// Init initializes the instance.
func (g GTTimelineGTTimelineStackedGroupRunner) Init() GTTimelineGTTimelineStackedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineStackedGroupRunner](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineStackedGroupRunner) Autorelease() GTTimelineGTTimelineStackedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineStackedGroupRunner](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineStackedGroupRunner creates a new GTTimelineGTTimelineStackedGroupRunner instance.
func NewGTTimelineGTTimelineStackedGroupRunner() GTTimelineGTTimelineStackedGroupRunner {
	class := getGTTimelineGTTimelineStackedGroupRunnerClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineStackedGroupRunner](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineStackedGroupRunnerWithSubrunnersRunnerSpacingTag(subrunners objectivec.IObject, spacing int64, tag objectivec.IObject) GTTimelineGTTimelineStackedGroupRunner {
	instance := getGTTimelineGTTimelineStackedGroupRunnerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubrunners:runnerSpacing:tag:"), subrunners, spacing, tag)
	return GTTimelineGTTimelineStackedGroupRunnerFromID(rv)
}

func (g GTTimelineGTTimelineStackedGroupRunner) InitWithSubrunnersRunnerSpacingTag(subrunners objectivec.IObject, spacing int64, tag objectivec.IObject) GTTimelineGTTimelineStackedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineStackedGroupRunner](g.ID, objc.Sel("initWithSubrunners:runnerSpacing:tag:"), subrunners, spacing, tag)
	return rv
}

func (g GTTimelineGTTimelineStackedGroupRunner) PreferredHeight() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("preferredHeight"))
	return rv
}
func (g GTTimelineGTTimelineStackedGroupRunner) Tag() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tag"))
	return objectivec.Object{ID: rv}
}
func (g GTTimelineGTTimelineStackedGroupRunner) SetTag(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTag:"), value)
}
