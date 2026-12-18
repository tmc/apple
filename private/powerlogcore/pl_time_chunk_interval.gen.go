// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLTimeChunkInterval] class.
var (
	_PLTimeChunkIntervalClass     PLTimeChunkIntervalClass
	_PLTimeChunkIntervalClassOnce sync.Once
)

func getPLTimeChunkIntervalClass() PLTimeChunkIntervalClass {
	_PLTimeChunkIntervalClassOnce.Do(func() {
		_PLTimeChunkIntervalClass = PLTimeChunkIntervalClass{class: objc.GetClass("PLTimeChunkInterval")}
	})
	return _PLTimeChunkIntervalClass
}

// GetPLTimeChunkIntervalClass returns the class object for PLTimeChunkInterval.
func GetPLTimeChunkIntervalClass() PLTimeChunkIntervalClass {
	return getPLTimeChunkIntervalClass()
}

type PLTimeChunkIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLTimeChunkIntervalClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLTimeChunkIntervalClass) Alloc() PLTimeChunkInterval {
	rv := objc.SendIfResponds[PLTimeChunkInterval](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLTimeChunkInterval.AggregationKey]
//   - [PLTimeChunkInterval.ChunkDurationSeconds]
//   - [PLTimeChunkInterval.ChunkIndex]
//   - [PLTimeChunkInterval.SetChunkIndex]
//   - [PLTimeChunkInterval.EncodeWithCoder]
//   - [PLTimeChunkInterval.EndTimestamp]
//   - [PLTimeChunkInterval.SetEndTimestamp]
//   - [PLTimeChunkInterval.StartTimestamp]
//   - [PLTimeChunkInterval.SetStartTimestamp]
//   - [PLTimeChunkInterval.ToDictionary]
//   - [PLTimeChunkInterval.ToFilterableDictionary]
//   - [PLTimeChunkInterval.InitWithCoder]
//   - [PLTimeChunkInterval.InitWithStartTimestampEndTimestampChunkIndex]
type PLTimeChunkInterval struct {
	objectivec.Object
}

// PLTimeChunkIntervalFromID constructs a [PLTimeChunkInterval] from an objc.ID.
func PLTimeChunkIntervalFromID(id objc.ID) PLTimeChunkInterval {
	return PLTimeChunkInterval{objectivec.Object{ID: id}}
}

// Ensure PLTimeChunkInterval implements IPLTimeChunkInterval.
var _ IPLTimeChunkInterval = PLTimeChunkInterval{}

// An interface definition for the [PLTimeChunkInterval] class.
//
// # Methods
//
//   - [IPLTimeChunkInterval.AggregationKey]
//   - [IPLTimeChunkInterval.ChunkDurationSeconds]
//   - [IPLTimeChunkInterval.ChunkIndex]
//   - [IPLTimeChunkInterval.SetChunkIndex]
//   - [IPLTimeChunkInterval.EncodeWithCoder]
//   - [IPLTimeChunkInterval.EndTimestamp]
//   - [IPLTimeChunkInterval.SetEndTimestamp]
//   - [IPLTimeChunkInterval.StartTimestamp]
//   - [IPLTimeChunkInterval.SetStartTimestamp]
//   - [IPLTimeChunkInterval.ToDictionary]
//   - [IPLTimeChunkInterval.ToFilterableDictionary]
//   - [IPLTimeChunkInterval.InitWithCoder]
//   - [IPLTimeChunkInterval.InitWithStartTimestampEndTimestampChunkIndex]
type IPLTimeChunkInterval interface {
	objectivec.IObject

	// Topic: Methods

	AggregationKey() string
	ChunkDurationSeconds() float64
	ChunkIndex() uint64
	SetChunkIndex(value uint64)
	EncodeWithCoder(coder foundation.INSCoder)
	EndTimestamp() float64
	SetEndTimestamp(value float64)
	StartTimestamp() float64
	SetStartTimestamp(value float64)
	ToDictionary() objectivec.IObject
	ToFilterableDictionary() objectivec.IObject
	InitWithCoder(coder foundation.INSCoder) PLTimeChunkInterval
	InitWithStartTimestampEndTimestampChunkIndex(timestamp float64, timestamp2 float64, index uint64) PLTimeChunkInterval
}

// Init initializes the instance.
func (p PLTimeChunkInterval) Init() PLTimeChunkInterval {
	rv := objc.SendIfResponds[PLTimeChunkInterval](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLTimeChunkInterval) Autorelease() PLTimeChunkInterval {
	rv := objc.SendIfResponds[PLTimeChunkInterval](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLTimeChunkInterval creates a new PLTimeChunkInterval instance.
func NewPLTimeChunkInterval() PLTimeChunkInterval {
	class := getPLTimeChunkIntervalClass()
	rv := objc.SendIfResponds[PLTimeChunkInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLTimeChunkIntervalWithCoder(coder objectivec.IObject) PLTimeChunkInterval {
	instance := getPLTimeChunkIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLTimeChunkInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PLTimeChunkIntervalFromID(rv)
}

func NewPLTimeChunkIntervalWithStartTimestampEndTimestampChunkIndex(timestamp float64, timestamp2 float64, index uint64) PLTimeChunkInterval {
	instance := getPLTimeChunkIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartTimestamp:endTimestamp:chunkIndex:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLTimeChunkInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartTimestamp:endTimestamp:chunkIndex:"), timestamp, timestamp2, index)
	return PLTimeChunkIntervalFromID(rv)
}

func (p PLTimeChunkInterval) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (p PLTimeChunkInterval) ToDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("toDictionary"))
	return objectivec.Object{ID: rv}
}
func (p PLTimeChunkInterval) ToFilterableDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("toFilterableDictionary"))
	return objectivec.Object{ID: rv}
}
func (p PLTimeChunkInterval) InitWithCoder(coder foundation.INSCoder) PLTimeChunkInterval {
	rv := objc.SendIfResponds[PLTimeChunkInterval](p.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (p PLTimeChunkInterval) InitWithStartTimestampEndTimestampChunkIndex(timestamp float64, timestamp2 float64, index uint64) PLTimeChunkInterval {
	rv := objc.SendIfResponds[PLTimeChunkInterval](p.ID, objc.Sel("initWithStartTimestamp:endTimestamp:chunkIndex:"), timestamp, timestamp2, index)
	return rv
}

func (_PLTimeChunkIntervalClass PLTimeChunkIntervalClass) ChunksForTimeRangeStartEndChunkDuration(start float64, end float64, duration float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLTimeChunkIntervalClass.class), objc.Sel("chunksForTimeRangeStart:end:chunkDuration:"), start, end, duration)
	return objectivec.Object{ID: rv}
}
func (_PLTimeChunkIntervalClass PLTimeChunkIntervalClass) DefaultChunksForEndTime(time float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLTimeChunkIntervalClass.class), objc.Sel("defaultChunksForEndTime:"), time)
	return objectivec.Object{ID: rv}
}
func (_PLTimeChunkIntervalClass PLTimeChunkIntervalClass) IntervalWithStartTimestampEndTimestampChunkIndex(timestamp float64, timestamp2 float64, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLTimeChunkIntervalClass.class), objc.Sel("intervalWithStartTimestamp:endTimestamp:chunkIndex:"), timestamp, timestamp2, index)
	return objectivec.Object{ID: rv}
}
func (_PLTimeChunkIntervalClass PLTimeChunkIntervalClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLTimeChunkIntervalClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (p PLTimeChunkInterval) AggregationKey() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("aggregationKey"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLTimeChunkInterval) ChunkDurationSeconds() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("chunkDurationSeconds"))
	return rv
}
func (p PLTimeChunkInterval) ChunkIndex() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("chunkIndex"))
	return rv
}
func (p PLTimeChunkInterval) SetChunkIndex(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setChunkIndex:"), value)
}
func (p PLTimeChunkInterval) EndTimestamp() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("endTimestamp"))
	return rv
}
func (p PLTimeChunkInterval) SetEndTimestamp(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEndTimestamp:"), value)
}
func (p PLTimeChunkInterval) StartTimestamp() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("startTimestamp"))
	return rv
}
func (p PLTimeChunkInterval) SetStartTimestamp(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStartTimestamp:"), value)
}
