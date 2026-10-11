// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineSingleRunner] class.
var (
	_GTTimelineSingleRunnerClass     GTTimelineSingleRunnerClass
	_GTTimelineSingleRunnerClassOnce sync.Once
)

func getGTTimelineSingleRunnerClass() GTTimelineSingleRunnerClass {
	_GTTimelineSingleRunnerClassOnce.Do(func() {
		_GTTimelineSingleRunnerClass = GTTimelineSingleRunnerClass{class: objc.GetClass("_TtC10GTTimeline22GTTimelineSingleRunner")}
	})
	return _GTTimelineSingleRunnerClass
}

// GetGTTimelineSingleRunnerClass returns the class object for _TtC10GTTimeline22GTTimelineSingleRunner.
func GetGTTimelineSingleRunnerClass() GTTimelineSingleRunnerClass {
	return getGTTimelineSingleRunnerClass()
}

type GTTimelineSingleRunnerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineSingleRunnerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineSingleRunnerClass) Alloc() GTTimelineSingleRunner {
	rv := objc.SendIfResponds[GTTimelineSingleRunner](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineSingleRunner.InitWithDataSourcePaletteWantsValueRangeLabelsWantsDynamicValueRangeDynamicValueRangePeerGroupBandSpacingTag]
//   - [GTTimelineSingleRunner.Tag]
//   - [GTTimelineSingleRunner.SetTag]
//   - [GTTimelineSingleRunner.PreferredHeight]
//   - [GTTimelineSingleRunner.Hash]
type GTTimelineSingleRunner struct {
	objectivec.Object
}

// GTTimelineSingleRunnerFromID constructs a [GTTimelineSingleRunner] from an objc.ID.
func GTTimelineSingleRunnerFromID(id objc.ID) GTTimelineSingleRunner {
	return GTTimelineSingleRunner{objectivec.Object{ID: id}}
}

// Ensure GTTimelineSingleRunner implements IGTTimelineSingleRunner.
var _ IGTTimelineSingleRunner = GTTimelineSingleRunner{}

// An interface definition for the [GTTimelineSingleRunner] class.
//
// # Methods
//
//   - [IGTTimelineSingleRunner.InitWithDataSourcePaletteWantsValueRangeLabelsWantsDynamicValueRangeDynamicValueRangePeerGroupBandSpacingTag]
//   - [IGTTimelineSingleRunner.Tag]
//   - [IGTTimelineSingleRunner.SetTag]
//   - [IGTTimelineSingleRunner.PreferredHeight]
//   - [IGTTimelineSingleRunner.Hash]
type IGTTimelineSingleRunner interface {
	objectivec.IObject

	// Topic: Methods

	InitWithDataSourcePaletteWantsValueRangeLabelsWantsDynamicValueRangeDynamicValueRangePeerGroupBandSpacingTag(source objectivec.IObject, palette objectivec.IObject, labels bool, range_ bool, group objectivec.IObject, spacing int64, tag objectivec.IObject) GTTimelineSingleRunner
	Tag() objectivec.IObject
	SetTag(value objectivec.IObject)
	PreferredHeight() int64
	Hash() int64
}

// Init initializes the instance.
func (g GTTimelineSingleRunner) Init() GTTimelineSingleRunner {
	rv := objc.SendIfResponds[GTTimelineSingleRunner](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineSingleRunner) Autorelease() GTTimelineSingleRunner {
	rv := objc.SendIfResponds[GTTimelineSingleRunner](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineSingleRunner creates a new GTTimelineSingleRunner instance.
func NewGTTimelineSingleRunner() GTTimelineSingleRunner {
	class := getGTTimelineSingleRunnerClass()
	rv := objc.SendIfResponds[GTTimelineSingleRunner](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline22GTTimelineSingleRunnerWithDataSourcePaletteWantsValueRangeLabelsWantsDynamicValueRangeDynamicValueRangePeerGroupBandSpacingTag(source objectivec.IObject, palette objectivec.IObject, labels bool, range_ bool, group objectivec.IObject, spacing int64, tag objectivec.IObject) GTTimelineSingleRunner {
	instance := getGTTimelineSingleRunnerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDataSource:palette:wantsValueRangeLabels:wantsDynamicValueRange:dynamicValueRangePeerGroup:bandSpacing:tag:"), source, palette, labels, range_, group, spacing, tag)
	return GTTimelineSingleRunnerFromID(rv)
}

func (g GTTimelineSingleRunner) InitWithDataSourcePaletteWantsValueRangeLabelsWantsDynamicValueRangeDynamicValueRangePeerGroupBandSpacingTag(source objectivec.IObject, palette objectivec.IObject, labels bool, range_ bool, group objectivec.IObject, spacing int64, tag objectivec.IObject) GTTimelineSingleRunner {
	rv := objc.SendIfResponds[GTTimelineSingleRunner](g.ID, objc.Sel("initWithDataSource:palette:wantsValueRangeLabels:wantsDynamicValueRange:dynamicValueRangePeerGroup:bandSpacing:tag:"), source, palette, labels, range_, group, spacing, tag)
	return rv
}

func (g GTTimelineSingleRunner) Tag() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tag"))
	return objectivec.Object{ID: rv}
}
func (g GTTimelineSingleRunner) SetTag(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTag:"), value)
}
func (g GTTimelineSingleRunner) PreferredHeight() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("preferredHeight"))
	return rv
}
func (g GTTimelineSingleRunner) Hash() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("hash"))
	return rv
}
