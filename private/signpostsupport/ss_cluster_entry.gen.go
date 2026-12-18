// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSClusterEntry] class.
var (
	_SSClusterEntryClass     SSClusterEntryClass
	_SSClusterEntryClassOnce sync.Once
)

func getSSClusterEntryClass() SSClusterEntryClass {
	_SSClusterEntryClassOnce.Do(func() {
		_SSClusterEntryClass = SSClusterEntryClass{class: objc.GetClass("SSClusterEntry")}
	})
	return _SSClusterEntryClass
}

// GetSSClusterEntryClass returns the class object for SSClusterEntry.
func GetSSClusterEntryClass() SSClusterEntryClass {
	return getSSClusterEntryClass()
}

type SSClusterEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSClusterEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSClusterEntryClass) Alloc() SSClusterEntry {
	rv := objc.SendIfResponds[SSClusterEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSClusterEntry._initWithFBParent]
//   - [SSClusterEntry._parentMetrics]
//   - [SSClusterEntry.Deltas]
//   - [SSClusterEntry.DictionaryRepresentation]
//   - [SSClusterEntry.DurationMachContinuousTime]
//   - [SSClusterEntry.DurationMs]
//   - [SSClusterEntry.DurationNanoseconds]
//   - [SSClusterEntry.DurationSeconds]
//   - [SSClusterEntry.EndDate]
//   - [SSClusterEntry.EndMachContinuousTime]
//   - [SSClusterEntry.EndMs]
//   - [SSClusterEntry.EndNanoseconds]
//   - [SSClusterEntry.EndSeconds]
//   - [SSClusterEntry.JsonDescription]
//   - [SSClusterEntry.LostPerfEntries]
//   - [SSClusterEntry.QosEntries]
//   - [SSClusterEntry.ResidencyPercentAtOrAboveNonUI]
//   - [SSClusterEntry.ResidencyPercentAtOrAboveQoSClass]
//   - [SSClusterEntry.ResidencyPercentAtOrAboveUserInitiated]
//   - [SSClusterEntry.StartDate]
//   - [SSClusterEntry.StartMachContinuousTime]
//   - [SSClusterEntry.StartMs]
//   - [SSClusterEntry.StartNanoseconds]
//   - [SSClusterEntry.StartSeconds]
//   - [SSClusterEntry.TimebaseRatio]
//   - [SSClusterEntry.DebugDescription]
//   - [SSClusterEntry.Description]
//   - [SSClusterEntry.Hash]
//   - [SSClusterEntry.Superclass]
type SSClusterEntry struct {
	objectivec.Object
}

// SSClusterEntryFromID constructs a [SSClusterEntry] from an objc.ID.
func SSClusterEntryFromID(id objc.ID) SSClusterEntry {
	return SSClusterEntry{objectivec.Object{ID: id}}
}

// Ensure SSClusterEntry implements ISSClusterEntry.
var _ ISSClusterEntry = SSClusterEntry{}

// An interface definition for the [SSClusterEntry] class.
//
// # Methods
//
//   - [ISSClusterEntry._initWithFBParent]
//   - [ISSClusterEntry._parentMetrics]
//   - [ISSClusterEntry.Deltas]
//   - [ISSClusterEntry.DictionaryRepresentation]
//   - [ISSClusterEntry.DurationMachContinuousTime]
//   - [ISSClusterEntry.DurationMs]
//   - [ISSClusterEntry.DurationNanoseconds]
//   - [ISSClusterEntry.DurationSeconds]
//   - [ISSClusterEntry.EndDate]
//   - [ISSClusterEntry.EndMachContinuousTime]
//   - [ISSClusterEntry.EndMs]
//   - [ISSClusterEntry.EndNanoseconds]
//   - [ISSClusterEntry.EndSeconds]
//   - [ISSClusterEntry.JsonDescription]
//   - [ISSClusterEntry.LostPerfEntries]
//   - [ISSClusterEntry.QosEntries]
//   - [ISSClusterEntry.ResidencyPercentAtOrAboveNonUI]
//   - [ISSClusterEntry.ResidencyPercentAtOrAboveQoSClass]
//   - [ISSClusterEntry.ResidencyPercentAtOrAboveUserInitiated]
//   - [ISSClusterEntry.StartDate]
//   - [ISSClusterEntry.StartMachContinuousTime]
//   - [ISSClusterEntry.StartMs]
//   - [ISSClusterEntry.StartNanoseconds]
//   - [ISSClusterEntry.StartSeconds]
//   - [ISSClusterEntry.TimebaseRatio]
//   - [ISSClusterEntry.DebugDescription]
//   - [ISSClusterEntry.Description]
//   - [ISSClusterEntry.Hash]
//   - [ISSClusterEntry.Superclass]
type ISSClusterEntry interface {
	objectivec.IObject

	// Topic: Methods

	_initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject
	_parentMetrics() ISSPSMMetrics
	Deltas() ISSClusterDeltas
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
	LostPerfEntries() foundation.INSArray
	QosEntries() foundation.INSArray
	ResidencyPercentAtOrAboveNonUI() float64
	ResidencyPercentAtOrAboveQoSClass(sClass byte) float64
	ResidencyPercentAtOrAboveUserInitiated() float64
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
func (s SSClusterEntry) Init() SSClusterEntry {
	rv := objc.SendIfResponds[SSClusterEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSClusterEntry) Autorelease() SSClusterEntry {
	rv := objc.SendIfResponds[SSClusterEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSClusterEntry creates a new SSClusterEntry instance.
func NewSSClusterEntry() SSClusterEntry {
	class := getSSClusterEntryClass()
	rv := objc.SendIfResponds[SSClusterEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSClusterEntry) _initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithFB:parent:"), fb, parent)
	return objectivec.Object{ID: rv}
}

// InitWithFBParent is an exported wrapper for the private method _initWithFBParent.
func (s SSClusterEntry) InitWithFBParent(fb objectivec.IObject, parent objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithFB:parent:"}
		return nil, err
	}
	return s._initWithFBParent(fb, parent), nil
}

// CanInitWithFBParent reports whether the receiver responds to the private selector _initWithFB:parent:.
func (s SSClusterEntry) CanInitWithFBParent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:"))
}
func (s SSClusterEntry) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSClusterEntry) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSClusterEntry) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSClusterEntry) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSClusterEntry) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSClusterEntry) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSClusterEntry) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSClusterEntry) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSClusterEntry) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSClusterEntry) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSClusterEntry) ResidencyPercentAtOrAboveQoSClass(sClass byte) float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("residencyPercentAtOrAboveQoSClass:"), sClass)
	return rv
}
func (s SSClusterEntry) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSClusterEntry) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSClusterEntry) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSClusterEntry) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSClusterEntry) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}

func (s SSClusterEntry) _parentMetrics() ISSPSMMetrics {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_parentMetrics"))
	return SSPSMMetricsFromID(objc.ID(rv))
}

// CanParentMetrics reports whether the receiver responds to the private selector _parentMetrics.
func (s SSClusterEntry) CanParentMetrics() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_parentMetrics"))
}

// ParentMetrics is an exported wrapper for the private property _parentMetrics.
func (s SSClusterEntry) ParentMetrics() (ISSPSMMetrics, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_parentMetrics")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_parentMetrics"}
	}
	return s._parentMetrics(), nil
}
func (s SSClusterEntry) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSClusterEntry) Deltas() ISSClusterDeltas {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("deltas"))
	return SSClusterDeltasFromID(objc.ID(rv))
}
func (s SSClusterEntry) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSClusterEntry) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSClusterEntry) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSClusterEntry) LostPerfEntries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("lostPerfEntries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSClusterEntry) QosEntries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("qosEntries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSClusterEntry) ResidencyPercentAtOrAboveNonUI() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("residencyPercentAtOrAboveNonUI"))
	return rv
}
func (s SSClusterEntry) ResidencyPercentAtOrAboveUserInitiated() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("residencyPercentAtOrAboveUserInitiated"))
	return rv
}
func (s SSClusterEntry) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSClusterEntry) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
