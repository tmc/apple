// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineSingleRunner] class.
var (
	_GTTimelineGTTimelineSingleRunnerClass     GTTimelineGTTimelineSingleRunnerClass
	_GTTimelineGTTimelineSingleRunnerClassOnce sync.Once
)

func getGTTimelineGTTimelineSingleRunnerClass() GTTimelineGTTimelineSingleRunnerClass {
	_GTTimelineGTTimelineSingleRunnerClassOnce.Do(func() {
		_GTTimelineGTTimelineSingleRunnerClass = GTTimelineGTTimelineSingleRunnerClass{class: objc.GetClass("GTTimeline.GTTimelineSingleRunner")}
	})
	return _GTTimelineGTTimelineSingleRunnerClass
}

// GetGTTimelineGTTimelineSingleRunnerClass returns the class object for GTTimeline.GTTimelineSingleRunner.
func GetGTTimelineGTTimelineSingleRunnerClass() GTTimelineGTTimelineSingleRunnerClass {
	return getGTTimelineGTTimelineSingleRunnerClass()
}

type GTTimelineGTTimelineSingleRunnerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineSingleRunnerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineSingleRunnerClass) Alloc() GTTimelineGTTimelineSingleRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineSingleRunner](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineSingleRunner.PreferredHeight]
//   - [GTTimelineGTTimelineSingleRunner.Tag]
//   - [GTTimelineGTTimelineSingleRunner.SetTag]
//   - [GTTimelineGTTimelineSingleRunner.InitWithDataSourcePaletteWantsValueRangeLabelsWantsDynamicValueRangeDynamicValueRangePeerGroupBandSpacingTag]
//   - [GTTimelineGTTimelineSingleRunner.Hash]
type GTTimelineGTTimelineSingleRunner struct {
	objectivec.Object
}

// GTTimelineGTTimelineSingleRunnerFromID constructs a [GTTimelineGTTimelineSingleRunner] from an objc.ID.
func GTTimelineGTTimelineSingleRunnerFromID(id objc.ID) GTTimelineGTTimelineSingleRunner {
	return GTTimelineGTTimelineSingleRunner{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineSingleRunner implements IGTTimelineGTTimelineSingleRunner.
var _ IGTTimelineGTTimelineSingleRunner = GTTimelineGTTimelineSingleRunner{}

// An interface definition for the [GTTimelineGTTimelineSingleRunner] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineSingleRunner.PreferredHeight]
//   - [IGTTimelineGTTimelineSingleRunner.Tag]
//   - [IGTTimelineGTTimelineSingleRunner.SetTag]
//   - [IGTTimelineGTTimelineSingleRunner.InitWithDataSourcePaletteWantsValueRangeLabelsWantsDynamicValueRangeDynamicValueRangePeerGroupBandSpacingTag]
//   - [IGTTimelineGTTimelineSingleRunner.Hash]
type IGTTimelineGTTimelineSingleRunner interface {
	objectivec.IObject

	// Topic: Methods

	PreferredHeight() int64
	Tag() objectivec.IObject
	SetTag(value objectivec.IObject)
	InitWithDataSourcePaletteWantsValueRangeLabelsWantsDynamicValueRangeDynamicValueRangePeerGroupBandSpacingTag(source objectivec.IObject, palette objectivec.IObject, labels bool, range_ bool, group objectivec.IObject, spacing int64, tag objectivec.IObject) GTTimelineGTTimelineSingleRunner
	Hash() int64
}

// Init initializes the instance.
func (g GTTimelineGTTimelineSingleRunner) Init() GTTimelineGTTimelineSingleRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineSingleRunner](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineSingleRunner) Autorelease() GTTimelineGTTimelineSingleRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineSingleRunner](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineSingleRunner creates a new GTTimelineGTTimelineSingleRunner instance.
func NewGTTimelineGTTimelineSingleRunner() GTTimelineGTTimelineSingleRunner {
	class := getGTTimelineGTTimelineSingleRunnerClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineSingleRunner](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineSingleRunnerWithDataSourcePaletteWantsValueRangeLabelsWantsDynamicValueRangeDynamicValueRangePeerGroupBandSpacingTag(source objectivec.IObject, palette objectivec.IObject, labels bool, range_ bool, group objectivec.IObject, spacing int64, tag objectivec.IObject) GTTimelineGTTimelineSingleRunner {
	instance := getGTTimelineGTTimelineSingleRunnerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDataSource:palette:wantsValueRangeLabels:wantsDynamicValueRange:dynamicValueRangePeerGroup:bandSpacing:tag:"), source, palette, labels, range_, group, spacing, tag)
	return GTTimelineGTTimelineSingleRunnerFromID(rv)
}

func (g GTTimelineGTTimelineSingleRunner) InitWithDataSourcePaletteWantsValueRangeLabelsWantsDynamicValueRangeDynamicValueRangePeerGroupBandSpacingTag(source objectivec.IObject, palette objectivec.IObject, labels bool, range_ bool, group objectivec.IObject, spacing int64, tag objectivec.IObject) GTTimelineGTTimelineSingleRunner {
	rv := objc.SendIfResponds[GTTimelineGTTimelineSingleRunner](g.ID, objc.Sel("initWithDataSource:palette:wantsValueRangeLabels:wantsDynamicValueRange:dynamicValueRangePeerGroup:bandSpacing:tag:"), source, palette, labels, range_, group, spacing, tag)
	return rv
}

func (g GTTimelineGTTimelineSingleRunner) Hash() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GTTimelineGTTimelineSingleRunner) PreferredHeight() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("preferredHeight"))
	return rv
}
func (g GTTimelineGTTimelineSingleRunner) Tag() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tag"))
	return objectivec.Object{ID: rv}
}
func (g GTTimelineGTTimelineSingleRunner) SetTag(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTag:"), value)
}
