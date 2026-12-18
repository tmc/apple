// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSClusterDeltasAggregation] class.
var (
	_SSClusterDeltasAggregationClass     SSClusterDeltasAggregationClass
	_SSClusterDeltasAggregationClassOnce sync.Once
)

func getSSClusterDeltasAggregationClass() SSClusterDeltasAggregationClass {
	_SSClusterDeltasAggregationClassOnce.Do(func() {
		_SSClusterDeltasAggregationClass = SSClusterDeltasAggregationClass{class: objc.GetClass("SSClusterDeltasAggregation")}
	})
	return _SSClusterDeltasAggregationClass
}

// GetSSClusterDeltasAggregationClass returns the class object for SSClusterDeltasAggregation.
func GetSSClusterDeltasAggregationClass() SSClusterDeltasAggregationClass {
	return getSSClusterDeltasAggregationClass()
}

type SSClusterDeltasAggregationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSClusterDeltasAggregationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSClusterDeltasAggregationClass) Alloc() SSClusterDeltasAggregation {
	rv := objc.SendIfResponds[SSClusterDeltasAggregation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSClusterDeltasAggregation._addDeltasDurationMs]
//   - [SSClusterDeltasAggregation._init]
//   - [SSClusterDeltasAggregation._totalDurationMs]
//   - [SSClusterDeltasAggregation.Set_totalDurationMs]
//   - [SSClusterDeltasAggregation._totalDurationNs]
//   - [SSClusterDeltasAggregation._totalDurationSeconds]
//   - [SSClusterDeltasAggregation.AverageMilliWatts]
//   - [SSClusterDeltasAggregation.Cycles]
//   - [SSClusterDeltasAggregation.SetCycles]
//   - [SSClusterDeltasAggregation.CyclesPerSecond]
//   - [SSClusterDeltasAggregation.DictionaryRepresentation]
//   - [SSClusterDeltasAggregation.Instructions]
//   - [SSClusterDeltasAggregation.SetInstructions]
//   - [SSClusterDeltasAggregation.InstructionsPerCycle]
//   - [SSClusterDeltasAggregation.InstructionsPerSecond]
//   - [SSClusterDeltasAggregation.JsonDescription]
//   - [SSClusterDeltasAggregation.NanoJoules]
//   - [SSClusterDeltasAggregation.SetNanoJoules]
//   - [SSClusterDeltasAggregation.DebugDescription]
//   - [SSClusterDeltasAggregation.Description]
//   - [SSClusterDeltasAggregation.Hash]
//   - [SSClusterDeltasAggregation.Superclass]
type SSClusterDeltasAggregation struct {
	objectivec.Object
}

// SSClusterDeltasAggregationFromID constructs a [SSClusterDeltasAggregation] from an objc.ID.
func SSClusterDeltasAggregationFromID(id objc.ID) SSClusterDeltasAggregation {
	return SSClusterDeltasAggregation{objectivec.Object{ID: id}}
}

// Ensure SSClusterDeltasAggregation implements ISSClusterDeltasAggregation.
var _ ISSClusterDeltasAggregation = SSClusterDeltasAggregation{}

// An interface definition for the [SSClusterDeltasAggregation] class.
//
// # Methods
//
//   - [ISSClusterDeltasAggregation._addDeltasDurationMs]
//   - [ISSClusterDeltasAggregation._init]
//   - [ISSClusterDeltasAggregation._totalDurationMs]
//   - [ISSClusterDeltasAggregation.Set_totalDurationMs]
//   - [ISSClusterDeltasAggregation._totalDurationNs]
//   - [ISSClusterDeltasAggregation._totalDurationSeconds]
//   - [ISSClusterDeltasAggregation.AverageMilliWatts]
//   - [ISSClusterDeltasAggregation.Cycles]
//   - [ISSClusterDeltasAggregation.SetCycles]
//   - [ISSClusterDeltasAggregation.CyclesPerSecond]
//   - [ISSClusterDeltasAggregation.DictionaryRepresentation]
//   - [ISSClusterDeltasAggregation.Instructions]
//   - [ISSClusterDeltasAggregation.SetInstructions]
//   - [ISSClusterDeltasAggregation.InstructionsPerCycle]
//   - [ISSClusterDeltasAggregation.InstructionsPerSecond]
//   - [ISSClusterDeltasAggregation.JsonDescription]
//   - [ISSClusterDeltasAggregation.NanoJoules]
//   - [ISSClusterDeltasAggregation.SetNanoJoules]
//   - [ISSClusterDeltasAggregation.DebugDescription]
//   - [ISSClusterDeltasAggregation.Description]
//   - [ISSClusterDeltasAggregation.Hash]
//   - [ISSClusterDeltasAggregation.Superclass]
type ISSClusterDeltasAggregation interface {
	objectivec.IObject

	// Topic: Methods

	_addDeltasDurationMs(deltas objectivec.IObject, ms float64)
	_init() objectivec.IObject
	_totalDurationMs() float64
	Set_totalDurationMs(value float64)
	_totalDurationNs() float64
	_totalDurationSeconds() float64
	AverageMilliWatts() float64
	Cycles() uint64
	SetCycles(value uint64)
	CyclesPerSecond() float64
	DictionaryRepresentation() objectivec.IObject
	Instructions() uint64
	SetInstructions(value uint64)
	InstructionsPerCycle() float64
	InstructionsPerSecond() float64
	JsonDescription(description uint64) objectivec.IObject
	NanoJoules() uint64
	SetNanoJoules(value uint64)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSClusterDeltasAggregation) Init() SSClusterDeltasAggregation {
	rv := objc.SendIfResponds[SSClusterDeltasAggregation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSClusterDeltasAggregation) Autorelease() SSClusterDeltasAggregation {
	rv := objc.SendIfResponds[SSClusterDeltasAggregation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSClusterDeltasAggregation creates a new SSClusterDeltasAggregation instance.
func NewSSClusterDeltasAggregation() SSClusterDeltasAggregation {
	class := getSSClusterDeltasAggregationClass()
	rv := objc.SendIfResponds[SSClusterDeltasAggregation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSClusterDeltasAggregation) _addDeltasDurationMs(deltas objectivec.IObject, ms float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_addDeltas:durationMs:"), deltas, ms)
}

// AddDeltasDurationMs is an exported wrapper for the private method _addDeltasDurationMs.
func (s SSClusterDeltasAggregation) AddDeltasDurationMs(deltas objectivec.IObject, ms float64) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_addDeltas:durationMs:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addDeltas:durationMs:"}
		return err
	}
	s._addDeltasDurationMs(deltas, ms)
	return nil
}

// CanAddDeltasDurationMs reports whether the receiver responds to the private selector _addDeltas:durationMs:.
func (s SSClusterDeltasAggregation) CanAddDeltasDurationMs() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_addDeltas:durationMs:"))
}
func (s SSClusterDeltasAggregation) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}
func (s SSClusterDeltasAggregation) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSClusterDeltasAggregation) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}

func (s SSClusterDeltasAggregation) _totalDurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("_totalDurationMs"))
	return rv
}

// CanTotalDurationMs reports whether the receiver responds to the private selector _totalDurationMs.
func (s SSClusterDeltasAggregation) CanTotalDurationMs() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_totalDurationMs"))
}

// TotalDurationMs is an exported wrapper for the private property _totalDurationMs.
func (s SSClusterDeltasAggregation) TotalDurationMs() (float64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_totalDurationMs")) {
		return 0.0, &objc.UnrecognizedSelectorError{Selector: "_totalDurationMs"}
	}
	return s._totalDurationMs(), nil
}
func (s SSClusterDeltasAggregation) Set_totalDurationMs(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_totalDurationMs:"), value)
}
func (s SSClusterDeltasAggregation) _totalDurationNs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("_totalDurationNs"))
	return rv
}

// CanTotalDurationNs reports whether the receiver responds to the private selector _totalDurationNs.
func (s SSClusterDeltasAggregation) CanTotalDurationNs() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_totalDurationNs"))
}

// TotalDurationNs is an exported wrapper for the private property _totalDurationNs.
func (s SSClusterDeltasAggregation) TotalDurationNs() (float64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_totalDurationNs")) {
		return 0.0, &objc.UnrecognizedSelectorError{Selector: "_totalDurationNs"}
	}
	return s._totalDurationNs(), nil
}
func (s SSClusterDeltasAggregation) _totalDurationSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("_totalDurationSeconds"))
	return rv
}

// CanTotalDurationSeconds reports whether the receiver responds to the private selector _totalDurationSeconds.
func (s SSClusterDeltasAggregation) CanTotalDurationSeconds() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_totalDurationSeconds"))
}

// TotalDurationSeconds is an exported wrapper for the private property _totalDurationSeconds.
func (s SSClusterDeltasAggregation) TotalDurationSeconds() (float64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_totalDurationSeconds")) {
		return 0.0, &objc.UnrecognizedSelectorError{Selector: "_totalDurationSeconds"}
	}
	return s._totalDurationSeconds(), nil
}
func (s SSClusterDeltasAggregation) AverageMilliWatts() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageMilliWatts"))
	return rv
}
func (s SSClusterDeltasAggregation) Cycles() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("cycles"))
	return rv
}
func (s SSClusterDeltasAggregation) SetCycles(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCycles:"), value)
}
func (s SSClusterDeltasAggregation) CyclesPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("cyclesPerSecond"))
	return rv
}
func (s SSClusterDeltasAggregation) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSClusterDeltasAggregation) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSClusterDeltasAggregation) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSClusterDeltasAggregation) Instructions() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("instructions"))
	return rv
}
func (s SSClusterDeltasAggregation) SetInstructions(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setInstructions:"), value)
}
func (s SSClusterDeltasAggregation) InstructionsPerCycle() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("instructionsPerCycle"))
	return rv
}
func (s SSClusterDeltasAggregation) InstructionsPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("instructionsPerSecond"))
	return rv
}
func (s SSClusterDeltasAggregation) NanoJoules() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("nanoJoules"))
	return rv
}
func (s SSClusterDeltasAggregation) SetNanoJoules(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setNanoJoules:"), value)
}
func (s SSClusterDeltasAggregation) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
