// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineDataChunkInBandLabel] class.
var (
	_GTTimelineDataChunkInBandLabelClass     GTTimelineDataChunkInBandLabelClass
	_GTTimelineDataChunkInBandLabelClassOnce sync.Once
)

func getGTTimelineDataChunkInBandLabelClass() GTTimelineDataChunkInBandLabelClass {
	_GTTimelineDataChunkInBandLabelClassOnce.Do(func() {
		_GTTimelineDataChunkInBandLabelClass = GTTimelineDataChunkInBandLabelClass{class: objc.GetClass("_TtC10GTTimeline30GTTimelineDataChunkInBandLabel")}
	})
	return _GTTimelineDataChunkInBandLabelClass
}

// GetGTTimelineDataChunkInBandLabelClass returns the class object for _TtC10GTTimeline30GTTimelineDataChunkInBandLabel.
func GetGTTimelineDataChunkInBandLabelClass() GTTimelineDataChunkInBandLabelClass {
	return getGTTimelineDataChunkInBandLabelClass()
}

type GTTimelineDataChunkInBandLabelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineDataChunkInBandLabelClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineDataChunkInBandLabelClass) Alloc() GTTimelineDataChunkInBandLabel {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandLabel](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineDataChunkInBandLabel.InitWithLabelBeginTimeEndTimeAlignmentTruncationModeLeftPaddingRightPaddingVerticalAlignment]
type GTTimelineDataChunkInBandLabel struct {
	objectivec.Object
}

// GTTimelineDataChunkInBandLabelFromID constructs a [GTTimelineDataChunkInBandLabel] from an objc.ID.
func GTTimelineDataChunkInBandLabelFromID(id objc.ID) GTTimelineDataChunkInBandLabel {
	return GTTimelineDataChunkInBandLabel{objectivec.Object{ID: id}}
}

// Ensure GTTimelineDataChunkInBandLabel implements IGTTimelineDataChunkInBandLabel.
var _ IGTTimelineDataChunkInBandLabel = GTTimelineDataChunkInBandLabel{}

// An interface definition for the [GTTimelineDataChunkInBandLabel] class.
//
// # Methods
//
//   - [IGTTimelineDataChunkInBandLabel.InitWithLabelBeginTimeEndTimeAlignmentTruncationModeLeftPaddingRightPaddingVerticalAlignment]
type IGTTimelineDataChunkInBandLabel interface {
	objectivec.IObject

	// Topic: Methods

	InitWithLabelBeginTimeEndTimeAlignmentTruncationModeLeftPaddingRightPaddingVerticalAlignment(label objectivec.IObject, time uint64, time2 uint64, alignment int64, mode uint32, padding int64, padding2 int64, alignment2 int64) GTTimelineDataChunkInBandLabel
}

// Init initializes the instance.
func (g GTTimelineDataChunkInBandLabel) Init() GTTimelineDataChunkInBandLabel {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandLabel](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineDataChunkInBandLabel) Autorelease() GTTimelineDataChunkInBandLabel {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandLabel](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineDataChunkInBandLabel creates a new GTTimelineDataChunkInBandLabel instance.
func NewGTTimelineDataChunkInBandLabel() GTTimelineDataChunkInBandLabel {
	class := getGTTimelineDataChunkInBandLabelClass()
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandLabel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline30GTTimelineDataChunkInBandLabelWithLabelBeginTimeEndTimeAlignmentTruncationModeLeftPaddingRightPaddingVerticalAlignment(label objectivec.IObject, time uint64, time2 uint64, alignment int64, mode uint32, padding int64, padding2 int64, alignment2 int64) GTTimelineDataChunkInBandLabel {
	instance := getGTTimelineDataChunkInBandLabelClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLabel:beginTime:endTime:alignment:truncationMode:leftPadding:rightPadding:verticalAlignment:"), label, time, time2, alignment, mode, padding, padding2, alignment2)
	return GTTimelineDataChunkInBandLabelFromID(rv)
}

func (g GTTimelineDataChunkInBandLabel) InitWithLabelBeginTimeEndTimeAlignmentTruncationModeLeftPaddingRightPaddingVerticalAlignment(label objectivec.IObject, time uint64, time2 uint64, alignment int64, mode uint32, padding int64, padding2 int64, alignment2 int64) GTTimelineDataChunkInBandLabel {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandLabel](g.ID, objc.Sel("initWithLabel:beginTime:endTime:alignment:truncationMode:leftPadding:rightPadding:verticalAlignment:"), label, time, time2, alignment, mode, padding, padding2, alignment2)
	return rv
}
