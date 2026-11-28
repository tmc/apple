// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineDataChunkInBandLabel] class.
var (
	_GTTimelineGTTimelineDataChunkInBandLabelClass     GTTimelineGTTimelineDataChunkInBandLabelClass
	_GTTimelineGTTimelineDataChunkInBandLabelClassOnce sync.Once
)

func getGTTimelineGTTimelineDataChunkInBandLabelClass() GTTimelineGTTimelineDataChunkInBandLabelClass {
	_GTTimelineGTTimelineDataChunkInBandLabelClassOnce.Do(func() {
		_GTTimelineGTTimelineDataChunkInBandLabelClass = GTTimelineGTTimelineDataChunkInBandLabelClass{class: objc.GetClass("GTTimeline.GTTimelineDataChunkInBandLabel")}
	})
	return _GTTimelineGTTimelineDataChunkInBandLabelClass
}

// GetGTTimelineGTTimelineDataChunkInBandLabelClass returns the class object for GTTimeline.GTTimelineDataChunkInBandLabel.
func GetGTTimelineGTTimelineDataChunkInBandLabelClass() GTTimelineGTTimelineDataChunkInBandLabelClass {
	return getGTTimelineGTTimelineDataChunkInBandLabelClass()
}

type GTTimelineGTTimelineDataChunkInBandLabelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineDataChunkInBandLabelClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineDataChunkInBandLabelClass) Alloc() GTTimelineGTTimelineDataChunkInBandLabel {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandLabel](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineDataChunkInBandLabel.InitWithLabelBeginTimeEndTimeAlignmentTruncationModeLeftPaddingRightPaddingVerticalAlignment]
type GTTimelineGTTimelineDataChunkInBandLabel struct {
	objectivec.Object
}

// GTTimelineGTTimelineDataChunkInBandLabelFromID constructs a [GTTimelineGTTimelineDataChunkInBandLabel] from an objc.ID.
func GTTimelineGTTimelineDataChunkInBandLabelFromID(id objc.ID) GTTimelineGTTimelineDataChunkInBandLabel {
	return GTTimelineGTTimelineDataChunkInBandLabel{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineDataChunkInBandLabel implements IGTTimelineGTTimelineDataChunkInBandLabel.
var _ IGTTimelineGTTimelineDataChunkInBandLabel = GTTimelineGTTimelineDataChunkInBandLabel{}

// An interface definition for the [GTTimelineGTTimelineDataChunkInBandLabel] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineDataChunkInBandLabel.InitWithLabelBeginTimeEndTimeAlignmentTruncationModeLeftPaddingRightPaddingVerticalAlignment]
type IGTTimelineGTTimelineDataChunkInBandLabel interface {
	objectivec.IObject

	// Topic: Methods

	InitWithLabelBeginTimeEndTimeAlignmentTruncationModeLeftPaddingRightPaddingVerticalAlignment(label objectivec.IObject, time uint64, time2 uint64, alignment int64, mode uint32, padding int64, padding2 int64, alignment2 int64) GTTimelineGTTimelineDataChunkInBandLabel
}

// Init initializes the instance.
func (g GTTimelineGTTimelineDataChunkInBandLabel) Init() GTTimelineGTTimelineDataChunkInBandLabel {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandLabel](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineDataChunkInBandLabel) Autorelease() GTTimelineGTTimelineDataChunkInBandLabel {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandLabel](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineDataChunkInBandLabel creates a new GTTimelineGTTimelineDataChunkInBandLabel instance.
func NewGTTimelineGTTimelineDataChunkInBandLabel() GTTimelineGTTimelineDataChunkInBandLabel {
	class := getGTTimelineGTTimelineDataChunkInBandLabelClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandLabel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineDataChunkInBandLabelWithLabelBeginTimeEndTimeAlignmentTruncationModeLeftPaddingRightPaddingVerticalAlignment(label objectivec.IObject, time uint64, time2 uint64, alignment int64, mode uint32, padding int64, padding2 int64, alignment2 int64) GTTimelineGTTimelineDataChunkInBandLabel {
	instance := getGTTimelineGTTimelineDataChunkInBandLabelClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLabel:beginTime:endTime:alignment:truncationMode:leftPadding:rightPadding:verticalAlignment:"), label, time, time2, alignment, mode, padding, padding2, alignment2)
	return GTTimelineGTTimelineDataChunkInBandLabelFromID(rv)
}

func (g GTTimelineGTTimelineDataChunkInBandLabel) InitWithLabelBeginTimeEndTimeAlignmentTruncationModeLeftPaddingRightPaddingVerticalAlignment(label objectivec.IObject, time uint64, time2 uint64, alignment int64, mode uint32, padding int64, padding2 int64, alignment2 int64) GTTimelineGTTimelineDataChunkInBandLabel {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandLabel](g.ID, objc.Sel("initWithLabel:beginTime:endTime:alignment:truncationMode:leftPadding:rightPadding:verticalAlignment:"), label, time, time2, alignment, mode, padding, padding2, alignment2)
	return rv
}
