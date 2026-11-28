// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineDataChunkBufferDescriptor] class.
var (
	_GTTimelineGTTimelineDataChunkBufferDescriptorClass     GTTimelineGTTimelineDataChunkBufferDescriptorClass
	_GTTimelineGTTimelineDataChunkBufferDescriptorClassOnce sync.Once
)

func getGTTimelineGTTimelineDataChunkBufferDescriptorClass() GTTimelineGTTimelineDataChunkBufferDescriptorClass {
	_GTTimelineGTTimelineDataChunkBufferDescriptorClassOnce.Do(func() {
		_GTTimelineGTTimelineDataChunkBufferDescriptorClass = GTTimelineGTTimelineDataChunkBufferDescriptorClass{class: objc.GetClass("GTTimeline.GTTimelineDataChunkBufferDescriptor")}
	})
	return _GTTimelineGTTimelineDataChunkBufferDescriptorClass
}

// GetGTTimelineGTTimelineDataChunkBufferDescriptorClass returns the class object for GTTimeline.GTTimelineDataChunkBufferDescriptor.
func GetGTTimelineGTTimelineDataChunkBufferDescriptorClass() GTTimelineGTTimelineDataChunkBufferDescriptorClass {
	return getGTTimelineGTTimelineDataChunkBufferDescriptorClass()
}

type GTTimelineGTTimelineDataChunkBufferDescriptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineDataChunkBufferDescriptorClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineDataChunkBufferDescriptorClass) Alloc() GTTimelineGTTimelineDataChunkBufferDescriptor {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkBufferDescriptor](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineDataChunkBufferDescriptor.NumSamples]
//   - [GTTimelineGTTimelineDataChunkBufferDescriptor.SetNumSamples]
//   - [GTTimelineGTTimelineDataChunkBufferDescriptor.InitWithBandNumSamples]
//   - [GTTimelineGTTimelineDataChunkBufferDescriptor.InitWithBandSpanBeginTimeSpanEndTimeNumSamples]
type GTTimelineGTTimelineDataChunkBufferDescriptor struct {
	objectivec.Object
}

// GTTimelineGTTimelineDataChunkBufferDescriptorFromID constructs a [GTTimelineGTTimelineDataChunkBufferDescriptor] from an objc.ID.
func GTTimelineGTTimelineDataChunkBufferDescriptorFromID(id objc.ID) GTTimelineGTTimelineDataChunkBufferDescriptor {
	return GTTimelineGTTimelineDataChunkBufferDescriptor{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineDataChunkBufferDescriptor implements IGTTimelineGTTimelineDataChunkBufferDescriptor.
var _ IGTTimelineGTTimelineDataChunkBufferDescriptor = GTTimelineGTTimelineDataChunkBufferDescriptor{}

// An interface definition for the [GTTimelineGTTimelineDataChunkBufferDescriptor] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineDataChunkBufferDescriptor.NumSamples]
//   - [IGTTimelineGTTimelineDataChunkBufferDescriptor.SetNumSamples]
//   - [IGTTimelineGTTimelineDataChunkBufferDescriptor.InitWithBandNumSamples]
//   - [IGTTimelineGTTimelineDataChunkBufferDescriptor.InitWithBandSpanBeginTimeSpanEndTimeNumSamples]
type IGTTimelineGTTimelineDataChunkBufferDescriptor interface {
	objectivec.IObject

	// Topic: Methods

	NumSamples() int64
	SetNumSamples(value int64)
	InitWithBandNumSamples(band int64, samples int64) GTTimelineGTTimelineDataChunkBufferDescriptor
	InitWithBandSpanBeginTimeSpanEndTimeNumSamples(band int64, time uint64, time2 uint64, samples int64) GTTimelineGTTimelineDataChunkBufferDescriptor
}

// Init initializes the instance.
func (g GTTimelineGTTimelineDataChunkBufferDescriptor) Init() GTTimelineGTTimelineDataChunkBufferDescriptor {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkBufferDescriptor](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineDataChunkBufferDescriptor) Autorelease() GTTimelineGTTimelineDataChunkBufferDescriptor {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkBufferDescriptor](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineDataChunkBufferDescriptor creates a new GTTimelineGTTimelineDataChunkBufferDescriptor instance.
func NewGTTimelineGTTimelineDataChunkBufferDescriptor() GTTimelineGTTimelineDataChunkBufferDescriptor {
	class := getGTTimelineGTTimelineDataChunkBufferDescriptorClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkBufferDescriptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineDataChunkBufferDescriptorWithBandNumSamples(band int64, samples int64) GTTimelineGTTimelineDataChunkBufferDescriptor {
	instance := getGTTimelineGTTimelineDataChunkBufferDescriptorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBand:numSamples:"), band, samples)
	return GTTimelineGTTimelineDataChunkBufferDescriptorFromID(rv)
}

func NewGTTimelineGTTimelineDataChunkBufferDescriptorWithBandSpanBeginTimeSpanEndTimeNumSamples(band int64, time uint64, time2 uint64, samples int64) GTTimelineGTTimelineDataChunkBufferDescriptor {
	instance := getGTTimelineGTTimelineDataChunkBufferDescriptorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBand:spanBeginTime:spanEndTime:numSamples:"), band, time, time2, samples)
	return GTTimelineGTTimelineDataChunkBufferDescriptorFromID(rv)
}

func (g GTTimelineGTTimelineDataChunkBufferDescriptor) InitWithBandNumSamples(band int64, samples int64) GTTimelineGTTimelineDataChunkBufferDescriptor {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkBufferDescriptor](g.ID, objc.Sel("initWithBand:numSamples:"), band, samples)
	return rv
}
func (g GTTimelineGTTimelineDataChunkBufferDescriptor) InitWithBandSpanBeginTimeSpanEndTimeNumSamples(band int64, time uint64, time2 uint64, samples int64) GTTimelineGTTimelineDataChunkBufferDescriptor {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkBufferDescriptor](g.ID, objc.Sel("initWithBand:spanBeginTime:spanEndTime:numSamples:"), band, time, time2, samples)
	return rv
}

func (g GTTimelineGTTimelineDataChunkBufferDescriptor) NumSamples() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("numSamples"))
	return rv
}
func (g GTTimelineGTTimelineDataChunkBufferDescriptor) SetNumSamples(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setNumSamples:"), value)
}
