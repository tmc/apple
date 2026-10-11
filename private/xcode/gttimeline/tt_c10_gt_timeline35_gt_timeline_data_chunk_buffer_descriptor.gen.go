// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineDataChunkBufferDescriptor] class.
var (
	_GTTimelineDataChunkBufferDescriptorClass     GTTimelineDataChunkBufferDescriptorClass
	_GTTimelineDataChunkBufferDescriptorClassOnce sync.Once
)

func getGTTimelineDataChunkBufferDescriptorClass() GTTimelineDataChunkBufferDescriptorClass {
	_GTTimelineDataChunkBufferDescriptorClassOnce.Do(func() {
		_GTTimelineDataChunkBufferDescriptorClass = GTTimelineDataChunkBufferDescriptorClass{class: objc.GetClass("_TtC10GTTimeline35GTTimelineDataChunkBufferDescriptor")}
	})
	return _GTTimelineDataChunkBufferDescriptorClass
}

// GetGTTimelineDataChunkBufferDescriptorClass returns the class object for _TtC10GTTimeline35GTTimelineDataChunkBufferDescriptor.
func GetGTTimelineDataChunkBufferDescriptorClass() GTTimelineDataChunkBufferDescriptorClass {
	return getGTTimelineDataChunkBufferDescriptorClass()
}

type GTTimelineDataChunkBufferDescriptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineDataChunkBufferDescriptorClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineDataChunkBufferDescriptorClass) Alloc() GTTimelineDataChunkBufferDescriptor {
	rv := objc.SendIfResponds[GTTimelineDataChunkBufferDescriptor](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineDataChunkBufferDescriptor.InitWithBandSpanBeginTimeSpanEndTimeNumSamples]
//   - [GTTimelineDataChunkBufferDescriptor.InitWithBandNumSamples]
//   - [GTTimelineDataChunkBufferDescriptor.NumSamples]
//   - [GTTimelineDataChunkBufferDescriptor.SetNumSamples]
type GTTimelineDataChunkBufferDescriptor struct {
	objectivec.Object
}

// GTTimelineDataChunkBufferDescriptorFromID constructs a [GTTimelineDataChunkBufferDescriptor] from an objc.ID.
func GTTimelineDataChunkBufferDescriptorFromID(id objc.ID) GTTimelineDataChunkBufferDescriptor {
	return GTTimelineDataChunkBufferDescriptor{objectivec.Object{ID: id}}
}

// Ensure GTTimelineDataChunkBufferDescriptor implements IGTTimelineDataChunkBufferDescriptor.
var _ IGTTimelineDataChunkBufferDescriptor = GTTimelineDataChunkBufferDescriptor{}

// An interface definition for the [GTTimelineDataChunkBufferDescriptor] class.
//
// # Methods
//
//   - [IGTTimelineDataChunkBufferDescriptor.InitWithBandSpanBeginTimeSpanEndTimeNumSamples]
//   - [IGTTimelineDataChunkBufferDescriptor.InitWithBandNumSamples]
//   - [IGTTimelineDataChunkBufferDescriptor.NumSamples]
//   - [IGTTimelineDataChunkBufferDescriptor.SetNumSamples]
type IGTTimelineDataChunkBufferDescriptor interface {
	objectivec.IObject

	// Topic: Methods

	InitWithBandSpanBeginTimeSpanEndTimeNumSamples(band int64, time uint64, time2 uint64, samples int64) GTTimelineDataChunkBufferDescriptor
	InitWithBandNumSamples(band int64, samples int64) GTTimelineDataChunkBufferDescriptor
	NumSamples() int64
	SetNumSamples(value int64)
}

// Init initializes the instance.
func (g GTTimelineDataChunkBufferDescriptor) Init() GTTimelineDataChunkBufferDescriptor {
	rv := objc.SendIfResponds[GTTimelineDataChunkBufferDescriptor](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineDataChunkBufferDescriptor) Autorelease() GTTimelineDataChunkBufferDescriptor {
	rv := objc.SendIfResponds[GTTimelineDataChunkBufferDescriptor](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineDataChunkBufferDescriptor creates a new GTTimelineDataChunkBufferDescriptor instance.
func NewGTTimelineDataChunkBufferDescriptor() GTTimelineDataChunkBufferDescriptor {
	class := getGTTimelineDataChunkBufferDescriptorClass()
	rv := objc.SendIfResponds[GTTimelineDataChunkBufferDescriptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline35GTTimelineDataChunkBufferDescriptorWithBandNumSamples(band int64, samples int64) GTTimelineDataChunkBufferDescriptor {
	instance := getGTTimelineDataChunkBufferDescriptorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBand:numSamples:"), band, samples)
	return GTTimelineDataChunkBufferDescriptorFromID(rv)
}

func NewTtC10GTTimeline35GTTimelineDataChunkBufferDescriptorWithBandSpanBeginTimeSpanEndTimeNumSamples(band int64, time uint64, time2 uint64, samples int64) GTTimelineDataChunkBufferDescriptor {
	instance := getGTTimelineDataChunkBufferDescriptorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBand:spanBeginTime:spanEndTime:numSamples:"), band, time, time2, samples)
	return GTTimelineDataChunkBufferDescriptorFromID(rv)
}

func (g GTTimelineDataChunkBufferDescriptor) InitWithBandSpanBeginTimeSpanEndTimeNumSamples(band int64, time uint64, time2 uint64, samples int64) GTTimelineDataChunkBufferDescriptor {
	rv := objc.SendIfResponds[GTTimelineDataChunkBufferDescriptor](g.ID, objc.Sel("initWithBand:spanBeginTime:spanEndTime:numSamples:"), band, time, time2, samples)
	return rv
}
func (g GTTimelineDataChunkBufferDescriptor) InitWithBandNumSamples(band int64, samples int64) GTTimelineDataChunkBufferDescriptor {
	rv := objc.SendIfResponds[GTTimelineDataChunkBufferDescriptor](g.ID, objc.Sel("initWithBand:numSamples:"), band, samples)
	return rv
}

func (g GTTimelineDataChunkBufferDescriptor) NumSamples() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("numSamples"))
	return rv
}
func (g GTTimelineDataChunkBufferDescriptor) SetNumSamples(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setNumSamples:"), value)
}
