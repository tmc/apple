// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSCAMetalLayerConfiguration] class.
var (
	_SSCAMetalLayerConfigurationClass     SSCAMetalLayerConfigurationClass
	_SSCAMetalLayerConfigurationClassOnce sync.Once
)

func getSSCAMetalLayerConfigurationClass() SSCAMetalLayerConfigurationClass {
	_SSCAMetalLayerConfigurationClassOnce.Do(func() {
		_SSCAMetalLayerConfigurationClass = SSCAMetalLayerConfigurationClass{class: objc.GetClass("SSCAMetalLayerConfiguration")}
	})
	return _SSCAMetalLayerConfigurationClass
}

// GetSSCAMetalLayerConfigurationClass returns the class object for SSCAMetalLayerConfiguration.
func GetSSCAMetalLayerConfigurationClass() SSCAMetalLayerConfigurationClass {
	return getSSCAMetalLayerConfigurationClass()
}

type SSCAMetalLayerConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSCAMetalLayerConfigurationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSCAMetalLayerConfigurationClass) Alloc() SSCAMetalLayerConfiguration {
	rv := objc.SendIfResponds[SSCAMetalLayerConfiguration](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSCAMetalLayerConfiguration.DurationSeconds]
//   - [SSCAMetalLayerConfiguration.DurationMachContinuousTime]
//   - [SSCAMetalLayerConfiguration.DictionaryRepresentation]
//   - [SSCAMetalLayerConfiguration.DurationMs]
//   - [SSCAMetalLayerConfiguration.JsonDescription]
//   - [SSCAMetalLayerConfiguration.StartMs]
//   - [SSCAMetalLayerConfiguration.DurationNanoseconds]
//   - [SSCAMetalLayerConfiguration.EndMs]
//   - [SSCAMetalLayerConfiguration.EndNanoseconds]
//   - [SSCAMetalLayerConfiguration.EndSeconds]
//   - [SSCAMetalLayerConfiguration.HasEqualConfiguration]
//   - [SSCAMetalLayerConfiguration.IncludeTimelines]
//   - [SSCAMetalLayerConfiguration.StartNanoseconds]
//   - [SSCAMetalLayerConfiguration.StartSeconds]
//   - [SSCAMetalLayerConfiguration.UpdateTimeRange]
//   - [SSCAMetalLayerConfiguration.InitWithInterval]
//   - [SSCAMetalLayerConfiguration.InitWithLayerNameHeightInPixelsWidthInPixelsMtlPixelFormatStartMachContinuousTimeStartDateEndMachContinuousTimeEndDateTimebaseRatio]
//   - [SSCAMetalLayerConfiguration.StartDate]
//   - [SSCAMetalLayerConfiguration.SetStartDate]
//   - [SSCAMetalLayerConfiguration.EndDate]
//   - [SSCAMetalLayerConfiguration.SetEndDate]
//   - [SSCAMetalLayerConfiguration.StartMachContinuousTime]
//   - [SSCAMetalLayerConfiguration.SetStartMachContinuousTime]
//   - [SSCAMetalLayerConfiguration.EndMachContinuousTime]
//   - [SSCAMetalLayerConfiguration.SetEndMachContinuousTime]
//   - [SSCAMetalLayerConfiguration.TimebaseRatio]
//   - [SSCAMetalLayerConfiguration.LayerName]
//   - [SSCAMetalLayerConfiguration.HeightPixels]
//   - [SSCAMetalLayerConfiguration.WidthPixels]
//   - [SSCAMetalLayerConfiguration.MtlPixelFormat]
//   - [SSCAMetalLayerConfiguration.Hash]
//   - [SSCAMetalLayerConfiguration.Superclass]
//   - [SSCAMetalLayerConfiguration.Description]
//   - [SSCAMetalLayerConfiguration.DebugDescription]
type SSCAMetalLayerConfiguration struct {
	objectivec.Object
}

// SSCAMetalLayerConfigurationFromID constructs a [SSCAMetalLayerConfiguration] from an objc.ID.
func SSCAMetalLayerConfigurationFromID(id objc.ID) SSCAMetalLayerConfiguration {
	return SSCAMetalLayerConfiguration{objectivec.Object{ID: id}}
}

// Ensure SSCAMetalLayerConfiguration implements ISSCAMetalLayerConfiguration.
var _ ISSCAMetalLayerConfiguration = SSCAMetalLayerConfiguration{}

// An interface definition for the [SSCAMetalLayerConfiguration] class.
//
// # Methods
//
//   - [ISSCAMetalLayerConfiguration.DurationSeconds]
//   - [ISSCAMetalLayerConfiguration.DurationMachContinuousTime]
//   - [ISSCAMetalLayerConfiguration.DictionaryRepresentation]
//   - [ISSCAMetalLayerConfiguration.DurationMs]
//   - [ISSCAMetalLayerConfiguration.JsonDescription]
//   - [ISSCAMetalLayerConfiguration.StartMs]
//   - [ISSCAMetalLayerConfiguration.DurationNanoseconds]
//   - [ISSCAMetalLayerConfiguration.EndMs]
//   - [ISSCAMetalLayerConfiguration.EndNanoseconds]
//   - [ISSCAMetalLayerConfiguration.EndSeconds]
//   - [ISSCAMetalLayerConfiguration.HasEqualConfiguration]
//   - [ISSCAMetalLayerConfiguration.IncludeTimelines]
//   - [ISSCAMetalLayerConfiguration.StartNanoseconds]
//   - [ISSCAMetalLayerConfiguration.StartSeconds]
//   - [ISSCAMetalLayerConfiguration.UpdateTimeRange]
//   - [ISSCAMetalLayerConfiguration.InitWithInterval]
//   - [ISSCAMetalLayerConfiguration.InitWithLayerNameHeightInPixelsWidthInPixelsMtlPixelFormatStartMachContinuousTimeStartDateEndMachContinuousTimeEndDateTimebaseRatio]
//   - [ISSCAMetalLayerConfiguration.StartDate]
//   - [ISSCAMetalLayerConfiguration.SetStartDate]
//   - [ISSCAMetalLayerConfiguration.EndDate]
//   - [ISSCAMetalLayerConfiguration.SetEndDate]
//   - [ISSCAMetalLayerConfiguration.StartMachContinuousTime]
//   - [ISSCAMetalLayerConfiguration.SetStartMachContinuousTime]
//   - [ISSCAMetalLayerConfiguration.EndMachContinuousTime]
//   - [ISSCAMetalLayerConfiguration.SetEndMachContinuousTime]
//   - [ISSCAMetalLayerConfiguration.TimebaseRatio]
//   - [ISSCAMetalLayerConfiguration.LayerName]
//   - [ISSCAMetalLayerConfiguration.HeightPixels]
//   - [ISSCAMetalLayerConfiguration.WidthPixels]
//   - [ISSCAMetalLayerConfiguration.MtlPixelFormat]
//   - [ISSCAMetalLayerConfiguration.Hash]
//   - [ISSCAMetalLayerConfiguration.Superclass]
//   - [ISSCAMetalLayerConfiguration.Description]
//   - [ISSCAMetalLayerConfiguration.DebugDescription]
type ISSCAMetalLayerConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	DurationSeconds() float32
	DurationMachContinuousTime() uint64
	DictionaryRepresentation() objectivec.IObject
	DurationMs() float64
	JsonDescription(description uint64) objectivec.IObject
	StartMs() float64
	DurationNanoseconds() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	HasEqualConfiguration(configuration objectivec.IObject) bool
	IncludeTimelines() bool
	StartNanoseconds() uint64
	StartSeconds() float64
	UpdateTimeRange(range_ objectivec.IObject)
	InitWithInterval(interval objectivec.IObject) SSCAMetalLayerConfiguration
	InitWithLayerNameHeightInPixelsWidthInPixelsMtlPixelFormatStartMachContinuousTimeStartDateEndMachContinuousTimeEndDateTimebaseRatio(name objectivec.IObject, pixels objectivec.IObject, pixels2 objectivec.IObject, format objectivec.IObject, time uint64, date objectivec.IObject, time2 uint64, date2 objectivec.IObject, ratio float64) SSCAMetalLayerConfiguration
	StartDate() foundation.NSDate
	SetStartDate(value foundation.NSDate)
	EndDate() foundation.NSDate
	SetEndDate(value foundation.NSDate)
	StartMachContinuousTime() uint64
	SetStartMachContinuousTime(value uint64)
	EndMachContinuousTime() uint64
	SetEndMachContinuousTime(value uint64)
	TimebaseRatio() float64
	LayerName() string
	HeightPixels() foundation.NSNumber
	WidthPixels() foundation.NSNumber
	MtlPixelFormat() foundation.NSNumber
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (s SSCAMetalLayerConfiguration) Init() SSCAMetalLayerConfiguration {
	rv := objc.SendIfResponds[SSCAMetalLayerConfiguration](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSCAMetalLayerConfiguration) Autorelease() SSCAMetalLayerConfiguration {
	rv := objc.SendIfResponds[SSCAMetalLayerConfiguration](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSCAMetalLayerConfiguration creates a new SSCAMetalLayerConfiguration instance.
func NewSSCAMetalLayerConfiguration() SSCAMetalLayerConfiguration {
	class := getSSCAMetalLayerConfigurationClass()
	rv := objc.SendIfResponds[SSCAMetalLayerConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSCAMetalLayerConfigurationWithInterval(interval objectivec.IObject) SSCAMetalLayerConfiguration {
	instance := getSSCAMetalLayerConfigurationClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:"), interval)
	return SSCAMetalLayerConfigurationFromID(rv)
}

func NewSSCAMetalLayerConfigurationWithLayerNameHeightInPixelsWidthInPixelsMtlPixelFormatStartMachContinuousTimeStartDateEndMachContinuousTimeEndDateTimebaseRatio(name objectivec.IObject, pixels objectivec.IObject, pixels2 objectivec.IObject, format objectivec.IObject, time uint64, date objectivec.IObject, time2 uint64, date2 objectivec.IObject, ratio float64) SSCAMetalLayerConfiguration {
	instance := getSSCAMetalLayerConfigurationClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLayerName:heightInPixels:widthInPixels:mtlPixelFormat:startMachContinuousTime:startDate:endMachContinuousTime:endDate:timebaseRatio:"), name, pixels, pixels2, format, time, date, time2, date2, ratio)
	return SSCAMetalLayerConfigurationFromID(rv)
}

func (s SSCAMetalLayerConfiguration) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSCAMetalLayerConfiguration) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerConfiguration) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerConfiguration) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSCAMetalLayerConfiguration) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerConfiguration) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSCAMetalLayerConfiguration) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSCAMetalLayerConfiguration) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSCAMetalLayerConfiguration) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSCAMetalLayerConfiguration) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSCAMetalLayerConfiguration) HasEqualConfiguration(configuration objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("hasEqualConfiguration:"), configuration)
	return rv
}
func (s SSCAMetalLayerConfiguration) IncludeTimelines() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("includeTimelines"))
	return rv
}
func (s SSCAMetalLayerConfiguration) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSCAMetalLayerConfiguration) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSCAMetalLayerConfiguration) UpdateTimeRange(range_ objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("updateTimeRange:"), range_)
}
func (s SSCAMetalLayerConfiguration) InitWithInterval(interval objectivec.IObject) SSCAMetalLayerConfiguration {
	rv := objc.SendIfResponds[SSCAMetalLayerConfiguration](s.ID, objc.Sel("initWithInterval:"), interval)
	return rv
}
func (s SSCAMetalLayerConfiguration) InitWithLayerNameHeightInPixelsWidthInPixelsMtlPixelFormatStartMachContinuousTimeStartDateEndMachContinuousTimeEndDateTimebaseRatio(name objectivec.IObject, pixels objectivec.IObject, pixels2 objectivec.IObject, format objectivec.IObject, time uint64, date objectivec.IObject, time2 uint64, date2 objectivec.IObject, ratio float64) SSCAMetalLayerConfiguration {
	rv := objc.SendIfResponds[SSCAMetalLayerConfiguration](s.ID, objc.Sel("initWithLayerName:heightInPixels:widthInPixels:mtlPixelFormat:startMachContinuousTime:startDate:endMachContinuousTime:endDate:timebaseRatio:"), name, pixels, pixels2, format, time, date, time2, date2, ratio)
	return rv
}

func (s SSCAMetalLayerConfiguration) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerConfiguration) SetStartDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setStartDate:"), value)
}
func (s SSCAMetalLayerConfiguration) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerConfiguration) SetEndDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEndDate:"), value)
}
func (s SSCAMetalLayerConfiguration) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerConfiguration) SetStartMachContinuousTime(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setStartMachContinuousTime:"), value)
}
func (s SSCAMetalLayerConfiguration) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerConfiguration) SetEndMachContinuousTime(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEndMachContinuousTime:"), value)
}
func (s SSCAMetalLayerConfiguration) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
func (s SSCAMetalLayerConfiguration) LayerName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("layerName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerConfiguration) HeightPixels() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("heightPixels"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerConfiguration) WidthPixels() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("widthPixels"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerConfiguration) MtlPixelFormat() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mtlPixelFormat"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerConfiguration) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](s.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (s SSCAMetalLayerConfiguration) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerConfiguration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
