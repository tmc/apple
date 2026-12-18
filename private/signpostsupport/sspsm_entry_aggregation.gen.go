// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMEntryAggregation] class.
var (
	_SSPSMEntryAggregationClass     SSPSMEntryAggregationClass
	_SSPSMEntryAggregationClassOnce sync.Once
)

func getSSPSMEntryAggregationClass() SSPSMEntryAggregationClass {
	_SSPSMEntryAggregationClassOnce.Do(func() {
		_SSPSMEntryAggregationClass = SSPSMEntryAggregationClass{class: objc.GetClass("SSPSMEntryAggregation")}
	})
	return _SSPSMEntryAggregationClass
}

// GetSSPSMEntryAggregationClass returns the class object for SSPSMEntryAggregation.
func GetSSPSMEntryAggregationClass() SSPSMEntryAggregationClass {
	return getSSPSMEntryAggregationClass()
}

type SSPSMEntryAggregationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMEntryAggregationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMEntryAggregationClass) Alloc() SSPSMEntryAggregation {
	rv := objc.SendIfResponds[SSPSMEntryAggregation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMEntryAggregation._addEntry]
//   - [SSPSMEntryAggregation._init]
//   - [SSPSMEntryAggregation._totalDurationMs]
//   - [SSPSMEntryAggregation.Set_totalDurationMs]
//   - [SSPSMEntryAggregation.AccumulatedMilliSeconds]
//   - [SSPSMEntryAggregation.SetAccumulatedMilliSeconds]
//   - [SSPSMEntryAggregation.DictionaryRepresentation]
//   - [SSPSMEntryAggregation.JsonDescription]
//   - [SSPSMEntryAggregation.ResidencyPercent]
//   - [SSPSMEntryAggregation.DebugDescription]
//   - [SSPSMEntryAggregation.Description]
//   - [SSPSMEntryAggregation.Hash]
//   - [SSPSMEntryAggregation.Superclass]
type SSPSMEntryAggregation struct {
	objectivec.Object
}

// SSPSMEntryAggregationFromID constructs a [SSPSMEntryAggregation] from an objc.ID.
func SSPSMEntryAggregationFromID(id objc.ID) SSPSMEntryAggregation {
	return SSPSMEntryAggregation{objectivec.Object{ID: id}}
}

// Ensure SSPSMEntryAggregation implements ISSPSMEntryAggregation.
var _ ISSPSMEntryAggregation = SSPSMEntryAggregation{}

// An interface definition for the [SSPSMEntryAggregation] class.
//
// # Methods
//
//   - [ISSPSMEntryAggregation._addEntry]
//   - [ISSPSMEntryAggregation._init]
//   - [ISSPSMEntryAggregation._totalDurationMs]
//   - [ISSPSMEntryAggregation.Set_totalDurationMs]
//   - [ISSPSMEntryAggregation.AccumulatedMilliSeconds]
//   - [ISSPSMEntryAggregation.SetAccumulatedMilliSeconds]
//   - [ISSPSMEntryAggregation.DictionaryRepresentation]
//   - [ISSPSMEntryAggregation.JsonDescription]
//   - [ISSPSMEntryAggregation.ResidencyPercent]
//   - [ISSPSMEntryAggregation.DebugDescription]
//   - [ISSPSMEntryAggregation.Description]
//   - [ISSPSMEntryAggregation.Hash]
//   - [ISSPSMEntryAggregation.Superclass]
type ISSPSMEntryAggregation interface {
	objectivec.IObject

	// Topic: Methods

	_addEntry(entry objectivec.IObject)
	_init() objectivec.IObject
	_totalDurationMs() float64
	Set_totalDurationMs(value float64)
	AccumulatedMilliSeconds() float64
	SetAccumulatedMilliSeconds(value float64)
	DictionaryRepresentation() objectivec.IObject
	JsonDescription(description uint64) objectivec.IObject
	ResidencyPercent() float64
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSPSMEntryAggregation) Init() SSPSMEntryAggregation {
	rv := objc.SendIfResponds[SSPSMEntryAggregation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMEntryAggregation) Autorelease() SSPSMEntryAggregation {
	rv := objc.SendIfResponds[SSPSMEntryAggregation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMEntryAggregation creates a new SSPSMEntryAggregation instance.
func NewSSPSMEntryAggregation() SSPSMEntryAggregation {
	class := getSSPSMEntryAggregationClass()
	rv := objc.SendIfResponds[SSPSMEntryAggregation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSPSMEntryAggregation) _addEntry(entry objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_addEntry:"), entry)
}

// AddEntry is an exported wrapper for the private method _addEntry.
func (s SSPSMEntryAggregation) AddEntry(entry objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_addEntry:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addEntry:"}
		return err
	}
	s._addEntry(entry)
	return nil
}

// CanAddEntry reports whether the receiver responds to the private selector _addEntry:.
func (s SSPSMEntryAggregation) CanAddEntry() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_addEntry:"))
}
func (s SSPSMEntryAggregation) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMEntryAggregation) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMEntryAggregation) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}

func (s SSPSMEntryAggregation) _totalDurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("_totalDurationMs"))
	return rv
}

// CanTotalDurationMs reports whether the receiver responds to the private selector _totalDurationMs.
func (s SSPSMEntryAggregation) CanTotalDurationMs() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_totalDurationMs"))
}

// TotalDurationMs is an exported wrapper for the private property _totalDurationMs.
func (s SSPSMEntryAggregation) TotalDurationMs() (float64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_totalDurationMs")) {
		return 0.0, &objc.UnrecognizedSelectorError{Selector: "_totalDurationMs"}
	}
	return s._totalDurationMs(), nil
}
func (s SSPSMEntryAggregation) Set_totalDurationMs(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_totalDurationMs:"), value)
}
func (s SSPSMEntryAggregation) AccumulatedMilliSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("accumulatedMilliSeconds"))
	return rv
}
func (s SSPSMEntryAggregation) SetAccumulatedMilliSeconds(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setAccumulatedMilliSeconds:"), value)
}
func (s SSPSMEntryAggregation) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSPSMEntryAggregation) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSPSMEntryAggregation) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSPSMEntryAggregation) ResidencyPercent() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("residencyPercent"))
	return rv
}
func (s SSPSMEntryAggregation) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
