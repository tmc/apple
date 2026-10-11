// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineStackedGroupRunner] class.
var (
	_GTTimelineStackedGroupRunnerClass     GTTimelineStackedGroupRunnerClass
	_GTTimelineStackedGroupRunnerClassOnce sync.Once
)

func getGTTimelineStackedGroupRunnerClass() GTTimelineStackedGroupRunnerClass {
	_GTTimelineStackedGroupRunnerClassOnce.Do(func() {
		_GTTimelineStackedGroupRunnerClass = GTTimelineStackedGroupRunnerClass{class: objc.GetClass("_TtC10GTTimeline28GTTimelineStackedGroupRunner")}
	})
	return _GTTimelineStackedGroupRunnerClass
}

// GetGTTimelineStackedGroupRunnerClass returns the class object for _TtC10GTTimeline28GTTimelineStackedGroupRunner.
func GetGTTimelineStackedGroupRunnerClass() GTTimelineStackedGroupRunnerClass {
	return getGTTimelineStackedGroupRunnerClass()
}

type GTTimelineStackedGroupRunnerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineStackedGroupRunnerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineStackedGroupRunnerClass) Alloc() GTTimelineStackedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineStackedGroupRunner](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineStackedGroupRunner.InitWithSubrunnersRunnerSpacingTag]
//   - [GTTimelineStackedGroupRunner.Tag]
//   - [GTTimelineStackedGroupRunner.SetTag]
//   - [GTTimelineStackedGroupRunner.PreferredHeight]
type GTTimelineStackedGroupRunner struct {
	objectivec.Object
}

// GTTimelineStackedGroupRunnerFromID constructs a [GTTimelineStackedGroupRunner] from an objc.ID.
func GTTimelineStackedGroupRunnerFromID(id objc.ID) GTTimelineStackedGroupRunner {
	return GTTimelineStackedGroupRunner{objectivec.Object{ID: id}}
}

// Ensure GTTimelineStackedGroupRunner implements IGTTimelineStackedGroupRunner.
var _ IGTTimelineStackedGroupRunner = GTTimelineStackedGroupRunner{}

// An interface definition for the [GTTimelineStackedGroupRunner] class.
//
// # Methods
//
//   - [IGTTimelineStackedGroupRunner.InitWithSubrunnersRunnerSpacingTag]
//   - [IGTTimelineStackedGroupRunner.Tag]
//   - [IGTTimelineStackedGroupRunner.SetTag]
//   - [IGTTimelineStackedGroupRunner.PreferredHeight]
type IGTTimelineStackedGroupRunner interface {
	objectivec.IObject

	// Topic: Methods

	InitWithSubrunnersRunnerSpacingTag(subrunners objectivec.IObject, spacing int64, tag objectivec.IObject) GTTimelineStackedGroupRunner
	Tag() objectivec.IObject
	SetTag(value objectivec.IObject)
	PreferredHeight() int64
}

// Init initializes the instance.
func (g GTTimelineStackedGroupRunner) Init() GTTimelineStackedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineStackedGroupRunner](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineStackedGroupRunner) Autorelease() GTTimelineStackedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineStackedGroupRunner](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineStackedGroupRunner creates a new GTTimelineStackedGroupRunner instance.
func NewGTTimelineStackedGroupRunner() GTTimelineStackedGroupRunner {
	class := getGTTimelineStackedGroupRunnerClass()
	rv := objc.SendIfResponds[GTTimelineStackedGroupRunner](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline28GTTimelineStackedGroupRunnerWithSubrunnersRunnerSpacingTag(subrunners objectivec.IObject, spacing int64, tag objectivec.IObject) GTTimelineStackedGroupRunner {
	instance := getGTTimelineStackedGroupRunnerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubrunners:runnerSpacing:tag:"), subrunners, spacing, tag)
	return GTTimelineStackedGroupRunnerFromID(rv)
}

func (g GTTimelineStackedGroupRunner) InitWithSubrunnersRunnerSpacingTag(subrunners objectivec.IObject, spacing int64, tag objectivec.IObject) GTTimelineStackedGroupRunner {
	rv := objc.SendIfResponds[GTTimelineStackedGroupRunner](g.ID, objc.Sel("initWithSubrunners:runnerSpacing:tag:"), subrunners, spacing, tag)
	return rv
}

func (g GTTimelineStackedGroupRunner) Tag() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tag"))
	return objectivec.Object{ID: rv}
}
func (g GTTimelineStackedGroupRunner) SetTag(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTag:"), value)
}
func (g GTTimelineStackedGroupRunner) PreferredHeight() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("preferredHeight"))
	return rv
}
