// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTelemetryStatistics] class.
var (
	_GTTelemetryStatisticsClass     GTTelemetryStatisticsClass
	_GTTelemetryStatisticsClassOnce sync.Once
)

func getGTTelemetryStatisticsClass() GTTelemetryStatisticsClass {
	_GTTelemetryStatisticsClassOnce.Do(func() {
		_GTTelemetryStatisticsClass = GTTelemetryStatisticsClass{class: objc.GetClass("GTTelemetryStatistics")}
	})
	return _GTTelemetryStatisticsClass
}

// GetGTTelemetryStatisticsClass returns the class object for GTTelemetryStatistics.
func GetGTTelemetryStatisticsClass() GTTelemetryStatisticsClass {
	return getGTTelemetryStatisticsClass()
}

type GTTelemetryStatisticsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTelemetryStatisticsClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTelemetryStatisticsClass) Alloc() GTTelemetryStatistics {
	rv := objc.SendIfResponds[GTTelemetryStatistics](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTelemetryStatistics.Devices]
//   - [GTTelemetryStatistics.SetDevices]
//   - [GTTelemetryStatistics.EncodeWithCoder]
//   - [GTTelemetryStatistics.Layers]
//   - [GTTelemetryStatistics.SetLayers]
//   - [GTTelemetryStatistics.Queues]
//   - [GTTelemetryStatistics.SetQueues]
//   - [GTTelemetryStatistics.TemporalScalers]
//   - [GTTelemetryStatistics.SetTemporalScalers]
//   - [GTTelemetryStatistics.InitWithCoder]
type GTTelemetryStatistics struct {
	objectivec.Object
}

// GTTelemetryStatisticsFromID constructs a [GTTelemetryStatistics] from an objc.ID.
func GTTelemetryStatisticsFromID(id objc.ID) GTTelemetryStatistics {
	return GTTelemetryStatistics{objectivec.Object{ID: id}}
}

// Ensure GTTelemetryStatistics implements IGTTelemetryStatistics.
var _ IGTTelemetryStatistics = GTTelemetryStatistics{}

// An interface definition for the [GTTelemetryStatistics] class.
//
// # Methods
//
//   - [IGTTelemetryStatistics.Devices]
//   - [IGTTelemetryStatistics.SetDevices]
//   - [IGTTelemetryStatistics.EncodeWithCoder]
//   - [IGTTelemetryStatistics.Layers]
//   - [IGTTelemetryStatistics.SetLayers]
//   - [IGTTelemetryStatistics.Queues]
//   - [IGTTelemetryStatistics.SetQueues]
//   - [IGTTelemetryStatistics.TemporalScalers]
//   - [IGTTelemetryStatistics.SetTemporalScalers]
//   - [IGTTelemetryStatistics.InitWithCoder]
type IGTTelemetryStatistics interface {
	objectivec.IObject

	// Topic: Methods

	Devices() foundation.INSArray
	SetDevices(value foundation.INSArray)
	EncodeWithCoder(coder foundation.INSCoder)
	Layers() foundation.INSArray
	SetLayers(value foundation.INSArray)
	Queues() foundation.INSArray
	SetQueues(value foundation.INSArray)
	TemporalScalers() uint64
	SetTemporalScalers(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTTelemetryStatistics
}

// Init initializes the instance.
func (g GTTelemetryStatistics) Init() GTTelemetryStatistics {
	rv := objc.SendIfResponds[GTTelemetryStatistics](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTelemetryStatistics) Autorelease() GTTelemetryStatistics {
	rv := objc.SendIfResponds[GTTelemetryStatistics](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTelemetryStatistics creates a new GTTelemetryStatistics instance.
func NewGTTelemetryStatistics() GTTelemetryStatistics {
	class := getGTTelemetryStatisticsClass()
	rv := objc.SendIfResponds[GTTelemetryStatistics](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTelemetryStatisticsWithCoder(coder objectivec.IObject) GTTelemetryStatistics {
	instance := getGTTelemetryStatisticsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTelemetryStatistics{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTTelemetryStatisticsFromID(rv)
}

func (g GTTelemetryStatistics) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTTelemetryStatistics) InitWithCoder(coder foundation.INSCoder) GTTelemetryStatistics {
	rv := objc.SendIfResponds[GTTelemetryStatistics](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTTelemetryStatisticsClass GTTelemetryStatisticsClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTTelemetryStatisticsClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTTelemetryStatistics) Devices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("devices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTTelemetryStatistics) SetDevices(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDevices:"), value)
}
func (g GTTelemetryStatistics) Layers() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("layers"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTTelemetryStatistics) SetLayers(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLayers:"), value)
}
func (g GTTelemetryStatistics) Queues() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("queues"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTTelemetryStatistics) SetQueues(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setQueues:"), value)
}
func (g GTTelemetryStatistics) TemporalScalers() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("temporalScalers"))
	return rv
}
func (g GTTelemetryStatistics) SetTemporalScalers(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTemporalScalers:"), value)
}
