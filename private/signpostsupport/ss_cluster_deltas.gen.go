// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSClusterDeltas] class.
var (
	_SSClusterDeltasClass     SSClusterDeltasClass
	_SSClusterDeltasClassOnce sync.Once
)

func getSSClusterDeltasClass() SSClusterDeltasClass {
	_SSClusterDeltasClassOnce.Do(func() {
		_SSClusterDeltasClass = SSClusterDeltasClass{class: objc.GetClass("SSClusterDeltas")}
	})
	return _SSClusterDeltasClass
}

// GetSSClusterDeltasClass returns the class object for SSClusterDeltas.
func GetSSClusterDeltasClass() SSClusterDeltasClass {
	return getSSClusterDeltasClass()
}

type SSClusterDeltasClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSClusterDeltasClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSClusterDeltasClass) Alloc() SSClusterDeltas {
	rv := objc.SendIfResponds[SSClusterDeltas](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSClusterDeltas._initWithFBParent]
//   - [SSClusterDeltas._parentMetrics]
//   - [SSClusterDeltas.AverageMilliWatts]
//   - [SSClusterDeltas.Cycles]
//   - [SSClusterDeltas.CyclesPerSecond]
//   - [SSClusterDeltas.DictionaryRepresentation]
//   - [SSClusterDeltas.DurationMachContinuousTime]
//   - [SSClusterDeltas.DurationMs]
//   - [SSClusterDeltas.DurationNanoseconds]
//   - [SSClusterDeltas.DurationSeconds]
//   - [SSClusterDeltas.EndDate]
//   - [SSClusterDeltas.EndMachContinuousTime]
//   - [SSClusterDeltas.EndMs]
//   - [SSClusterDeltas.EndNanoseconds]
//   - [SSClusterDeltas.EndSeconds]
//   - [SSClusterDeltas.Instructions]
//   - [SSClusterDeltas.InstructionsPerCycle]
//   - [SSClusterDeltas.InstructionsPerSecond]
//   - [SSClusterDeltas.JsonDescription]
//   - [SSClusterDeltas.NanoJoules]
//   - [SSClusterDeltas.StartDate]
//   - [SSClusterDeltas.StartMachContinuousTime]
//   - [SSClusterDeltas.StartMs]
//   - [SSClusterDeltas.StartNanoseconds]
//   - [SSClusterDeltas.StartSeconds]
//   - [SSClusterDeltas.TimebaseRatio]
//   - [SSClusterDeltas.DebugDescription]
//   - [SSClusterDeltas.Description]
//   - [SSClusterDeltas.Hash]
//   - [SSClusterDeltas.Superclass]
type SSClusterDeltas struct {
	objectivec.Object
}

// SSClusterDeltasFromID constructs a [SSClusterDeltas] from an objc.ID.
func SSClusterDeltasFromID(id objc.ID) SSClusterDeltas {
	return SSClusterDeltas{objectivec.Object{ID: id}}
}

// Ensure SSClusterDeltas implements ISSClusterDeltas.
var _ ISSClusterDeltas = SSClusterDeltas{}

// An interface definition for the [SSClusterDeltas] class.
//
// # Methods
//
//   - [ISSClusterDeltas._initWithFBParent]
//   - [ISSClusterDeltas._parentMetrics]
//   - [ISSClusterDeltas.AverageMilliWatts]
//   - [ISSClusterDeltas.Cycles]
//   - [ISSClusterDeltas.CyclesPerSecond]
//   - [ISSClusterDeltas.DictionaryRepresentation]
//   - [ISSClusterDeltas.DurationMachContinuousTime]
//   - [ISSClusterDeltas.DurationMs]
//   - [ISSClusterDeltas.DurationNanoseconds]
//   - [ISSClusterDeltas.DurationSeconds]
//   - [ISSClusterDeltas.EndDate]
//   - [ISSClusterDeltas.EndMachContinuousTime]
//   - [ISSClusterDeltas.EndMs]
//   - [ISSClusterDeltas.EndNanoseconds]
//   - [ISSClusterDeltas.EndSeconds]
//   - [ISSClusterDeltas.Instructions]
//   - [ISSClusterDeltas.InstructionsPerCycle]
//   - [ISSClusterDeltas.InstructionsPerSecond]
//   - [ISSClusterDeltas.JsonDescription]
//   - [ISSClusterDeltas.NanoJoules]
//   - [ISSClusterDeltas.StartDate]
//   - [ISSClusterDeltas.StartMachContinuousTime]
//   - [ISSClusterDeltas.StartMs]
//   - [ISSClusterDeltas.StartNanoseconds]
//   - [ISSClusterDeltas.StartSeconds]
//   - [ISSClusterDeltas.TimebaseRatio]
//   - [ISSClusterDeltas.DebugDescription]
//   - [ISSClusterDeltas.Description]
//   - [ISSClusterDeltas.Hash]
//   - [ISSClusterDeltas.Superclass]
type ISSClusterDeltas interface {
	objectivec.IObject

	// Topic: Methods

	_initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject
	_parentMetrics() ISSPSMMetrics
	AverageMilliWatts() float64
	Cycles() uint64
	CyclesPerSecond() float64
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
	Instructions() uint64
	InstructionsPerCycle() float64
	InstructionsPerSecond() float64
	JsonDescription(description uint64) objectivec.IObject
	NanoJoules() uint64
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
func (s SSClusterDeltas) Init() SSClusterDeltas {
	rv := objc.SendIfResponds[SSClusterDeltas](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSClusterDeltas) Autorelease() SSClusterDeltas {
	rv := objc.SendIfResponds[SSClusterDeltas](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSClusterDeltas creates a new SSClusterDeltas instance.
func NewSSClusterDeltas() SSClusterDeltas {
	class := getSSClusterDeltasClass()
	rv := objc.SendIfResponds[SSClusterDeltas](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSClusterDeltas) _initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithFB:parent:"), fb, parent)
	return objectivec.Object{ID: rv}
}

// InitWithFBParent is an exported wrapper for the private method _initWithFBParent.
func (s SSClusterDeltas) InitWithFBParent(fb objectivec.IObject, parent objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithFB:parent:"}
		return nil, err
	}
	return s._initWithFBParent(fb, parent), nil
}

// CanInitWithFBParent reports whether the receiver responds to the private selector _initWithFB:parent:.
func (s SSClusterDeltas) CanInitWithFBParent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:"))
}
func (s SSClusterDeltas) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSClusterDeltas) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSClusterDeltas) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSClusterDeltas) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSClusterDeltas) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSClusterDeltas) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSClusterDeltas) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSClusterDeltas) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSClusterDeltas) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSClusterDeltas) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSClusterDeltas) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSClusterDeltas) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSClusterDeltas) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSClusterDeltas) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSClusterDeltas) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}

func (s SSClusterDeltas) _parentMetrics() ISSPSMMetrics {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_parentMetrics"))
	return SSPSMMetricsFromID(objc.ID(rv))
}

// CanParentMetrics reports whether the receiver responds to the private selector _parentMetrics.
func (s SSClusterDeltas) CanParentMetrics() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_parentMetrics"))
}

// ParentMetrics is an exported wrapper for the private property _parentMetrics.
func (s SSClusterDeltas) ParentMetrics() (ISSPSMMetrics, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_parentMetrics")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_parentMetrics"}
	}
	return s._parentMetrics(), nil
}
func (s SSClusterDeltas) AverageMilliWatts() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageMilliWatts"))
	return rv
}
func (s SSClusterDeltas) Cycles() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("cycles"))
	return rv
}
func (s SSClusterDeltas) CyclesPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("cyclesPerSecond"))
	return rv
}
func (s SSClusterDeltas) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSClusterDeltas) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSClusterDeltas) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSClusterDeltas) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSClusterDeltas) Instructions() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("instructions"))
	return rv
}
func (s SSClusterDeltas) InstructionsPerCycle() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("instructionsPerCycle"))
	return rv
}
func (s SSClusterDeltas) InstructionsPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("instructionsPerSecond"))
	return rv
}
func (s SSClusterDeltas) NanoJoules() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("nanoJoules"))
	return rv
}
func (s SSClusterDeltas) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSClusterDeltas) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
