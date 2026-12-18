// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMMetrics] class.
var (
	_SSPSMMetricsClass     SSPSMMetricsClass
	_SSPSMMetricsClassOnce sync.Once
)

func getSSPSMMetricsClass() SSPSMMetricsClass {
	_SSPSMMetricsClassOnce.Do(func() {
		_SSPSMMetricsClass = SSPSMMetricsClass{class: objc.GetClass("SSPSMMetrics")}
	})
	return _SSPSMMetricsClass
}

// GetSSPSMMetricsClass returns the class object for SSPSMMetrics.
func GetSSPSMMetricsClass() SSPSMMetricsClass {
	return getSSPSMMetricsClass()
}

type SSPSMMetricsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMMetricsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMMetricsClass) Alloc() SSPSMMetrics {
	rv := objc.SendIfResponds[SSPSMMetrics](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMMetrics._parseFlatbuffer]
//   - [SSPSMMetrics.DictionaryRepresentation]
//   - [SSPSMMetrics.DurationMachContinuousTime]
//   - [SSPSMMetrics.DurationMs]
//   - [SSPSMMetrics.DurationNanoseconds]
//   - [SSPSMMetrics.DurationSeconds]
//   - [SSPSMMetrics.EndDate]
//   - [SSPSMMetrics.EndMachContinuousTime]
//   - [SSPSMMetrics.EndMs]
//   - [SSPSMMetrics.EndNanoseconds]
//   - [SSPSMMetrics.EndSeconds]
//   - [SSPSMMetrics.FbBuffer]
//   - [SSPSMMetrics.FlatbufferSizeBytes]
//   - [SSPSMMetrics.JsonDescription]
//   - [SSPSMMetrics.StartDate]
//   - [SSPSMMetrics.StartMachContinuousTime]
//   - [SSPSMMetrics.StartMs]
//   - [SSPSMMetrics.StartNanoseconds]
//   - [SSPSMMetrics.StartSeconds]
//   - [SSPSMMetrics.TimebaseRatio]
//   - [SSPSMMetrics.InitWithEventErrorOut]
//   - [SSPSMMetrics.DebugDescription]
//   - [SSPSMMetrics.Description]
//   - [SSPSMMetrics.Hash]
//   - [SSPSMMetrics.Superclass]
type SSPSMMetrics struct {
	objectivec.Object
}

// SSPSMMetricsFromID constructs a [SSPSMMetrics] from an objc.ID.
func SSPSMMetricsFromID(id objc.ID) SSPSMMetrics {
	return SSPSMMetrics{objectivec.Object{ID: id}}
}

// Ensure SSPSMMetrics implements ISSPSMMetrics.
var _ ISSPSMMetrics = SSPSMMetrics{}

// An interface definition for the [SSPSMMetrics] class.
//
// # Methods
//
//   - [ISSPSMMetrics._parseFlatbuffer]
//   - [ISSPSMMetrics.DictionaryRepresentation]
//   - [ISSPSMMetrics.DurationMachContinuousTime]
//   - [ISSPSMMetrics.DurationMs]
//   - [ISSPSMMetrics.DurationNanoseconds]
//   - [ISSPSMMetrics.DurationSeconds]
//   - [ISSPSMMetrics.EndDate]
//   - [ISSPSMMetrics.EndMachContinuousTime]
//   - [ISSPSMMetrics.EndMs]
//   - [ISSPSMMetrics.EndNanoseconds]
//   - [ISSPSMMetrics.EndSeconds]
//   - [ISSPSMMetrics.FbBuffer]
//   - [ISSPSMMetrics.FlatbufferSizeBytes]
//   - [ISSPSMMetrics.JsonDescription]
//   - [ISSPSMMetrics.StartDate]
//   - [ISSPSMMetrics.StartMachContinuousTime]
//   - [ISSPSMMetrics.StartMs]
//   - [ISSPSMMetrics.StartNanoseconds]
//   - [ISSPSMMetrics.StartSeconds]
//   - [ISSPSMMetrics.TimebaseRatio]
//   - [ISSPSMMetrics.InitWithEventErrorOut]
//   - [ISSPSMMetrics.DebugDescription]
//   - [ISSPSMMetrics.Description]
//   - [ISSPSMMetrics.Hash]
//   - [ISSPSMMetrics.Superclass]
type ISSPSMMetrics interface {
	objectivec.IObject

	// Topic: Methods

	_parseFlatbuffer() objectivec.IObject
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
	FbBuffer() foundation.NSData
	FlatbufferSizeBytes() uint64
	JsonDescription(description uint64) objectivec.IObject
	StartDate() foundation.NSDate
	StartMachContinuousTime() uint64
	StartMs() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	TimebaseRatio() float64
	InitWithEventErrorOut(event objectivec.IObject, out *objc.ID) SSPSMMetrics
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSPSMMetrics) Init() SSPSMMetrics {
	rv := objc.SendIfResponds[SSPSMMetrics](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMMetrics) Autorelease() SSPSMMetrics {
	rv := objc.SendIfResponds[SSPSMMetrics](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMMetrics creates a new SSPSMMetrics instance.
func NewSSPSMMetrics() SSPSMMetrics {
	class := getSSPSMMetricsClass()
	rv := objc.SendIfResponds[SSPSMMetrics](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMMetricsWithEventErrorOut(event objectivec.IObject, out *objc.ID) SSPSMMetrics {
	instance := getSSPSMMetricsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEvent:errorOut:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMMetrics{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEvent:errorOut:"), event, unsafe.Pointer(out))
	return SSPSMMetricsFromID(rv)
}

func (s SSPSMMetrics) _parseFlatbuffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_parseFlatbuffer"))
	return objectivec.Object{ID: rv}
}

// ParseFlatbuffer is an exported wrapper for the private method _parseFlatbuffer.
func (s SSPSMMetrics) ParseFlatbuffer() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_parseFlatbuffer")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_parseFlatbuffer"}
		return nil, err
	}
	return s._parseFlatbuffer(), nil
}

// CanParseFlatbuffer reports whether the receiver responds to the private selector _parseFlatbuffer.
func (s SSPSMMetrics) CanParseFlatbuffer() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_parseFlatbuffer"))
}
func (s SSPSMMetrics) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMMetrics) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSPSMMetrics) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSPSMMetrics) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSPSMMetrics) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSPSMMetrics) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSPSMMetrics) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSPSMMetrics) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSPSMMetrics) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSPSMMetrics) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSPSMMetrics) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSPSMMetrics) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSPSMMetrics) InitWithEventErrorOut(event objectivec.IObject, out *objc.ID) SSPSMMetrics {
	rv := objc.SendIfResponds[SSPSMMetrics](s.ID, objc.Sel("initWithEvent:errorOut:"), event, unsafe.Pointer(out))
	return rv
}

func (s SSPSMMetrics) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSPSMMetrics) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSPSMMetrics) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSPSMMetrics) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSPSMMetrics) FbBuffer() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("fbBuffer"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (s SSPSMMetrics) FlatbufferSizeBytes() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("flatbufferSizeBytes"))
	return rv
}
func (s SSPSMMetrics) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSPSMMetrics) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSPSMMetrics) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSPSMMetrics) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSPSMMetrics) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
