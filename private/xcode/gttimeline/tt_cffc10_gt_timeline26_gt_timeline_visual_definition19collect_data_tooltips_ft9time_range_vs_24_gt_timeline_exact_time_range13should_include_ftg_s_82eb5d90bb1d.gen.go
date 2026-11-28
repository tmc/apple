// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [TooltipsAtBand] class.
var (
	_TooltipsAtBandClass     TooltipsAtBandClass
	_TooltipsAtBandClassOnce sync.Once
)

func getTooltipsAtBandClass() TooltipsAtBandClass {
	_TooltipsAtBandClassOnce.Do(func() {
		_TooltipsAtBandClass = TooltipsAtBandClass{class: objc.GetClass("_TtCFFC10GTTimeline26GTTimelineVisualDefinition19collectDataTooltipsFT9timeRangeVS_24GTTimelineExactTimeRange13shouldIncludeFTGSqCS_15GTTimelineTrack_CS_22GTTimelineSingleRunnerGSqSi__Sb_GVs10DictionarySiCS_29GTTimelineTooltipsAtVisualTop_U0_FyT_T_L_14TooltipsAtBand")}
	})
	return _TooltipsAtBandClass
}

// GetTooltipsAtBandClass returns the class object for _TtCFFC10GTTimeline26GTTimelineVisualDefinition19collectDataTooltipsFT9timeRangeVS_24GTTimelineExactTimeRange13shouldIncludeFTGSqCS_15GTTimelineTrack_CS_22GTTimelineSingleRunnerGSqSi__Sb_GVs10DictionarySiCS_29GTTimelineTooltipsAtVisualTop_U0_FyT_T_L_14TooltipsAtBand.
func GetTooltipsAtBandClass() TooltipsAtBandClass {
	return getTooltipsAtBandClass()
}

type TooltipsAtBandClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (tc TooltipsAtBandClass) Class() objc.Class {
	return tc.class
}

// Alloc allocates memory for a new instance of the class.
func (tc TooltipsAtBandClass) Alloc() TooltipsAtBand {
	rv := objc.SendIfResponds[TooltipsAtBand](objc.ID(tc.class), objc.Sel("alloc"))
	return rv
}

type TooltipsAtBand struct {
	objectivec.Object
}

// TooltipsAtBandFromID constructs a [TooltipsAtBand] from an objc.ID.
func TooltipsAtBandFromID(id objc.ID) TooltipsAtBand {
	return TooltipsAtBand{objectivec.Object{ID: id}}
}

// Ensure TooltipsAtBand implements ITooltipsAtBand.
var _ ITooltipsAtBand = TooltipsAtBand{}

// An interface definition for the [TooltipsAtBand] class.
type ITooltipsAtBand interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (t TooltipsAtBand) Autorelease() TooltipsAtBand {
	rv := objc.SendIfResponds[TooltipsAtBand](t.ID, objc.Sel("autorelease"))
	return rv
}
