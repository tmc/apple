// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMEntry] class.
var (
	_SSPSMEntryClass     SSPSMEntryClass
	_SSPSMEntryClassOnce sync.Once
)

func getSSPSMEntryClass() SSPSMEntryClass {
	_SSPSMEntryClassOnce.Do(func() {
		_SSPSMEntryClass = SSPSMEntryClass{class: objc.GetClass("SSPSMEntry")}
	})
	return _SSPSMEntryClass
}

// GetSSPSMEntryClass returns the class object for SSPSMEntry.
func GetSSPSMEntryClass() SSPSMEntryClass {
	return getSSPSMEntryClass()
}

type SSPSMEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMEntryClass) Alloc() SSPSMEntry {
	rv := objc.SendIfResponds[SSPSMEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMEntry._initWithAccumulatedMsParent]
//   - [SSPSMEntry._initWithResidencyPercentRawParent]
//   - [SSPSMEntry._parentMetrics]
//   - [SSPSMEntry.AccumulatedMilliSeconds]
//   - [SSPSMEntry.SetAccumulatedMilliSeconds]
//   - [SSPSMEntry.DictionaryRepresentation]
//   - [SSPSMEntry.DurationMachContinuousTime]
//   - [SSPSMEntry.DurationMs]
//   - [SSPSMEntry.DurationNanoseconds]
//   - [SSPSMEntry.DurationSeconds]
//   - [SSPSMEntry.EndDate]
//   - [SSPSMEntry.EndMachContinuousTime]
//   - [SSPSMEntry.EndMs]
//   - [SSPSMEntry.EndNanoseconds]
//   - [SSPSMEntry.EndSeconds]
//   - [SSPSMEntry.JsonDescription]
//   - [SSPSMEntry.ResidencyPercent]
//   - [SSPSMEntry.SetResidencyPercent]
//   - [SSPSMEntry.StartDate]
//   - [SSPSMEntry.StartMachContinuousTime]
//   - [SSPSMEntry.StartMs]
//   - [SSPSMEntry.StartNanoseconds]
//   - [SSPSMEntry.StartSeconds]
//   - [SSPSMEntry.TimebaseRatio]
//   - [SSPSMEntry.DebugDescription]
//   - [SSPSMEntry.Description]
//   - [SSPSMEntry.Hash]
//   - [SSPSMEntry.Superclass]
type SSPSMEntry struct {
	objectivec.Object
}

// SSPSMEntryFromID constructs a [SSPSMEntry] from an objc.ID.
func SSPSMEntryFromID(id objc.ID) SSPSMEntry {
	return SSPSMEntry{objectivec.Object{ID: id}}
}

// Ensure SSPSMEntry implements ISSPSMEntry.
var _ ISSPSMEntry = SSPSMEntry{}

// An interface definition for the [SSPSMEntry] class.
//
// # Methods
//
//   - [ISSPSMEntry._initWithAccumulatedMsParent]
//   - [ISSPSMEntry._initWithResidencyPercentRawParent]
//   - [ISSPSMEntry._parentMetrics]
//   - [ISSPSMEntry.AccumulatedMilliSeconds]
//   - [ISSPSMEntry.SetAccumulatedMilliSeconds]
//   - [ISSPSMEntry.DictionaryRepresentation]
//   - [ISSPSMEntry.DurationMachContinuousTime]
//   - [ISSPSMEntry.DurationMs]
//   - [ISSPSMEntry.DurationNanoseconds]
//   - [ISSPSMEntry.DurationSeconds]
//   - [ISSPSMEntry.EndDate]
//   - [ISSPSMEntry.EndMachContinuousTime]
//   - [ISSPSMEntry.EndMs]
//   - [ISSPSMEntry.EndNanoseconds]
//   - [ISSPSMEntry.EndSeconds]
//   - [ISSPSMEntry.JsonDescription]
//   - [ISSPSMEntry.ResidencyPercent]
//   - [ISSPSMEntry.SetResidencyPercent]
//   - [ISSPSMEntry.StartDate]
//   - [ISSPSMEntry.StartMachContinuousTime]
//   - [ISSPSMEntry.StartMs]
//   - [ISSPSMEntry.StartNanoseconds]
//   - [ISSPSMEntry.StartSeconds]
//   - [ISSPSMEntry.TimebaseRatio]
//   - [ISSPSMEntry.DebugDescription]
//   - [ISSPSMEntry.Description]
//   - [ISSPSMEntry.Hash]
//   - [ISSPSMEntry.Superclass]
type ISSPSMEntry interface {
	objectivec.IObject

	// Topic: Methods

	_initWithAccumulatedMsParent(ms float64, parent objectivec.IObject) objectivec.IObject
	_initWithResidencyPercentRawParent(raw byte, parent objectivec.IObject) objectivec.IObject
	_parentMetrics() ISSPSMMetrics
	AccumulatedMilliSeconds() float64
	SetAccumulatedMilliSeconds(value float64)
	DictionaryRepresentation() objectivec.IObject
	DurationMachContinuousTime() uint64
	DurationMs() float64
	DurationNanoseconds() uint64
	DurationSeconds() float32
	EndDate() foundation.NSDate
	EndMachContinuousTime() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	JsonDescription(description uint64) objectivec.IObject
	ResidencyPercent() float64
	SetResidencyPercent(value float64)
	StartDate() foundation.NSDate
	StartMachContinuousTime() uint64
	StartMs() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	TimebaseRatio() float64
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSPSMEntry) Init() SSPSMEntry {
	rv := objc.SendIfResponds[SSPSMEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMEntry) Autorelease() SSPSMEntry {
	rv := objc.SendIfResponds[SSPSMEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMEntry creates a new SSPSMEntry instance.
func NewSSPSMEntry() SSPSMEntry {
	class := getSSPSMEntryClass()
	rv := objc.SendIfResponds[SSPSMEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSPSMEntry) _initWithAccumulatedMsParent(ms float64, parent objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithAccumulatedMs:parent:"), ms, parent)
	return objectivec.Object{ID: rv}
}

// InitWithAccumulatedMsParent is an exported wrapper for the private method _initWithAccumulatedMsParent.
func (s SSPSMEntry) InitWithAccumulatedMsParent(ms float64, parent objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithAccumulatedMs:parent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithAccumulatedMs:parent:"}
		return nil, err
	}
	return s._initWithAccumulatedMsParent(ms, parent), nil
}

// CanInitWithAccumulatedMsParent reports whether the receiver responds to the private selector _initWithAccumulatedMs:parent:.
func (s SSPSMEntry) CanInitWithAccumulatedMsParent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithAccumulatedMs:parent:"))
}
func (s SSPSMEntry) _initWithResidencyPercentRawParent(raw byte, parent objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithResidencyPercentRaw:parent:"), raw, parent)
	return objectivec.Object{ID: rv}
}

// InitWithResidencyPercentRawParent is an exported wrapper for the private method _initWithResidencyPercentRawParent.
func (s SSPSMEntry) InitWithResidencyPercentRawParent(raw byte, parent objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithResidencyPercentRaw:parent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithResidencyPercentRaw:parent:"}
		return nil, err
	}
	return s._initWithResidencyPercentRawParent(raw, parent), nil
}

// CanInitWithResidencyPercentRawParent reports whether the receiver responds to the private selector _initWithResidencyPercentRaw:parent:.
func (s SSPSMEntry) CanInitWithResidencyPercentRawParent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithResidencyPercentRaw:parent:"))
}
func (s SSPSMEntry) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMEntry) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSPSMEntry) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSPSMEntry) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSPSMEntry) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSPSMEntry) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSPSMEntry) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSPSMEntry) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSPSMEntry) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSPSMEntry) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSPSMEntry) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSPSMEntry) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSPSMEntry) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSPSMEntry) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSPSMEntry) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}

func (s SSPSMEntry) _parentMetrics() ISSPSMMetrics {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_parentMetrics"))
	return SSPSMMetricsFromID(objc.ID(rv))
}

// CanParentMetrics reports whether the receiver responds to the private selector _parentMetrics.
func (s SSPSMEntry) CanParentMetrics() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_parentMetrics"))
}

// ParentMetrics is an exported wrapper for the private property _parentMetrics.
func (s SSPSMEntry) ParentMetrics() (ISSPSMMetrics, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_parentMetrics")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_parentMetrics"}
	}
	return s._parentMetrics(), nil
}
func (s SSPSMEntry) AccumulatedMilliSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("accumulatedMilliSeconds"))
	return rv
}
func (s SSPSMEntry) SetAccumulatedMilliSeconds(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setAccumulatedMilliSeconds:"), value)
}
func (s SSPSMEntry) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSPSMEntry) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSPSMEntry) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSPSMEntry) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSPSMEntry) ResidencyPercent() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("residencyPercent"))
	return rv
}
func (s SSPSMEntry) SetResidencyPercent(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setResidencyPercent:"), value)
}
func (s SSPSMEntry) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSPSMEntry) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
