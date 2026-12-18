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
//   - [SSCAMetalLayerConfiguration.DictionaryRepresentation]
//   - [SSCAMetalLayerConfiguration.DurationMachContinuousTime]
//   - [SSCAMetalLayerConfiguration.DurationMs]
//   - [SSCAMetalLayerConfiguration.DurationNanoseconds]
//   - [SSCAMetalLayerConfiguration.DurationSeconds]
//   - [SSCAMetalLayerConfiguration.EndDate]
//   - [SSCAMetalLayerConfiguration.SetEndDate]
//   - [SSCAMetalLayerConfiguration.EndMachContinuousTime]
//   - [SSCAMetalLayerConfiguration.SetEndMachContinuousTime]
//   - [SSCAMetalLayerConfiguration.EndMs]
//   - [SSCAMetalLayerConfiguration.EndNanoseconds]
//   - [SSCAMetalLayerConfiguration.EndSeconds]
//   - [SSCAMetalLayerConfiguration.HasEqualConfiguration]
//   - [SSCAMetalLayerConfiguration.HeightPixels]
//   - [SSCAMetalLayerConfiguration.IncludeTimelines]
//   - [SSCAMetalLayerConfiguration.JsonDescription]
//   - [SSCAMetalLayerConfiguration.LayerName]
//   - [SSCAMetalLayerConfiguration.MtlPixelFormat]
//   - [SSCAMetalLayerConfiguration.MtlPixelFormatName]
//   - [SSCAMetalLayerConfiguration.StartDate]
//   - [SSCAMetalLayerConfiguration.SetStartDate]
//   - [SSCAMetalLayerConfiguration.StartMachContinuousTime]
//   - [SSCAMetalLayerConfiguration.SetStartMachContinuousTime]
//   - [SSCAMetalLayerConfiguration.StartMs]
//   - [SSCAMetalLayerConfiguration.StartNanoseconds]
//   - [SSCAMetalLayerConfiguration.StartSeconds]
//   - [SSCAMetalLayerConfiguration.TimebaseRatio]
//   - [SSCAMetalLayerConfiguration.UpdateTimeRange]
//   - [SSCAMetalLayerConfiguration.WidthPixels]
//   - [SSCAMetalLayerConfiguration.InitWithInterval]
//   - [SSCAMetalLayerConfiguration.InitWithLayerNameHeightInPixelsWidthInPixelsMtlPixelFormatMtlPixelFormatNameStartMachContinuousTimeStartDateEndMachContinuousTimeEndDateTimebaseRatio]
//   - [SSCAMetalLayerConfiguration.DebugDescription]
//   - [SSCAMetalLayerConfiguration.Description]
//   - [SSCAMetalLayerConfiguration.Hash]
//   - [SSCAMetalLayerConfiguration.Superclass]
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
//   - [ISSCAMetalLayerConfiguration.DictionaryRepresentation]
//   - [ISSCAMetalLayerConfiguration.DurationMachContinuousTime]
//   - [ISSCAMetalLayerConfiguration.DurationMs]
//   - [ISSCAMetalLayerConfiguration.DurationNanoseconds]
//   - [ISSCAMetalLayerConfiguration.DurationSeconds]
//   - [ISSCAMetalLayerConfiguration.EndDate]
//   - [ISSCAMetalLayerConfiguration.SetEndDate]
//   - [ISSCAMetalLayerConfiguration.EndMachContinuousTime]
//   - [ISSCAMetalLayerConfiguration.SetEndMachContinuousTime]
//   - [ISSCAMetalLayerConfiguration.EndMs]
//   - [ISSCAMetalLayerConfiguration.EndNanoseconds]
//   - [ISSCAMetalLayerConfiguration.EndSeconds]
//   - [ISSCAMetalLayerConfiguration.HasEqualConfiguration]
//   - [ISSCAMetalLayerConfiguration.HeightPixels]
//   - [ISSCAMetalLayerConfiguration.IncludeTimelines]
//   - [ISSCAMetalLayerConfiguration.JsonDescription]
//   - [ISSCAMetalLayerConfiguration.LayerName]
//   - [ISSCAMetalLayerConfiguration.MtlPixelFormat]
//   - [ISSCAMetalLayerConfiguration.MtlPixelFormatName]
//   - [ISSCAMetalLayerConfiguration.StartDate]
//   - [ISSCAMetalLayerConfiguration.SetStartDate]
//   - [ISSCAMetalLayerConfiguration.StartMachContinuousTime]
//   - [ISSCAMetalLayerConfiguration.SetStartMachContinuousTime]
//   - [ISSCAMetalLayerConfiguration.StartMs]
//   - [ISSCAMetalLayerConfiguration.StartNanoseconds]
//   - [ISSCAMetalLayerConfiguration.StartSeconds]
//   - [ISSCAMetalLayerConfiguration.TimebaseRatio]
//   - [ISSCAMetalLayerConfiguration.UpdateTimeRange]
//   - [ISSCAMetalLayerConfiguration.WidthPixels]
//   - [ISSCAMetalLayerConfiguration.InitWithInterval]
//   - [ISSCAMetalLayerConfiguration.InitWithLayerNameHeightInPixelsWidthInPixelsMtlPixelFormatMtlPixelFormatNameStartMachContinuousTimeStartDateEndMachContinuousTimeEndDateTimebaseRatio]
//   - [ISSCAMetalLayerConfiguration.DebugDescription]
//   - [ISSCAMetalLayerConfiguration.Description]
//   - [ISSCAMetalLayerConfiguration.Hash]
//   - [ISSCAMetalLayerConfiguration.Superclass]
type ISSCAMetalLayerConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	DictionaryRepresentation() objectivec.IObject
	DurationMachContinuousTime() uint64
	DurationMs() float64
	DurationNanoseconds() uint64
	DurationSeconds() float32
	EndDate() foundation.NSDate
	SetEndDate(value foundation.NSDate)
	EndMachContinuousTime() uint64
	SetEndMachContinuousTime(value uint64)
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	HasEqualConfiguration(configuration objectivec.IObject) bool
	HeightPixels() foundation.NSNumber
	IncludeTimelines() bool
	JsonDescription(description uint64) objectivec.IObject
	LayerName() string
	MtlPixelFormat() foundation.NSNumber
	MtlPixelFormatName() string
	StartDate() foundation.NSDate
	SetStartDate(value foundation.NSDate)
	StartMachContinuousTime() uint64
	SetStartMachContinuousTime(value uint64)
	StartMs() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	TimebaseRatio() float64
	UpdateTimeRange(range_ objectivec.IObject)
	WidthPixels() foundation.NSNumber
	InitWithInterval(interval objectivec.IObject) SSCAMetalLayerConfiguration
	InitWithLayerNameHeightInPixelsWidthInPixelsMtlPixelFormatMtlPixelFormatNameStartMachContinuousTimeStartDateEndMachContinuousTimeEndDateTimebaseRatio(name objectivec.IObject, pixels objectivec.IObject, pixels2 objectivec.IObject, format objectivec.IObject, name2 objectivec.IObject, time uint64, date objectivec.IObject, time2 uint64, date2 objectivec.IObject, ratio float64) SSCAMetalLayerConfiguration
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMetalLayerConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:"), interval)
	return SSCAMetalLayerConfigurationFromID(rv)
}

func NewSSCAMetalLayerConfigurationWithLayerNameHeightInPixelsWidthInPixelsMtlPixelFormatMtlPixelFormatNameStartMachContinuousTimeStartDateEndMachContinuousTimeEndDateTimebaseRatio(name objectivec.IObject, pixels objectivec.IObject, pixels2 objectivec.IObject, format objectivec.IObject, name2 objectivec.IObject, time uint64, date objectivec.IObject, time2 uint64, date2 objectivec.IObject, ratio float64) SSCAMetalLayerConfiguration {
	instance := getSSCAMetalLayerConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLayerName:heightInPixels:widthInPixels:mtlPixelFormat:mtlPixelFormatName:startMachContinuousTime:startDate:endMachContinuousTime:endDate:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMetalLayerConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLayerName:heightInPixels:widthInPixels:mtlPixelFormat:mtlPixelFormatName:startMachContinuousTime:startDate:endMachContinuousTime:endDate:timebaseRatio:"), name, pixels, pixels2, format, name2, time, date, time2, date2, ratio)
	return SSCAMetalLayerConfigurationFromID(rv)
}

func (s SSCAMetalLayerConfiguration) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerConfiguration) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerConfiguration) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSCAMetalLayerConfiguration) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSCAMetalLayerConfiguration) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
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
func (s SSCAMetalLayerConfiguration) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerConfiguration) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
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
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("updateTimeRange:"), range_)
}
func (s SSCAMetalLayerConfiguration) InitWithInterval(interval objectivec.IObject) SSCAMetalLayerConfiguration {
	rv := objc.SendIfResponds[SSCAMetalLayerConfiguration](s.ID, objc.Sel("initWithInterval:"), interval)
	return rv
}
func (s SSCAMetalLayerConfiguration) InitWithLayerNameHeightInPixelsWidthInPixelsMtlPixelFormatMtlPixelFormatNameStartMachContinuousTimeStartDateEndMachContinuousTimeEndDateTimebaseRatio(name objectivec.IObject, pixels objectivec.IObject, pixels2 objectivec.IObject, format objectivec.IObject, name2 objectivec.IObject, time uint64, date objectivec.IObject, time2 uint64, date2 objectivec.IObject, ratio float64) SSCAMetalLayerConfiguration {
	rv := objc.SendIfResponds[SSCAMetalLayerConfiguration](s.ID, objc.Sel("initWithLayerName:heightInPixels:widthInPixels:mtlPixelFormat:mtlPixelFormatName:startMachContinuousTime:startDate:endMachContinuousTime:endDate:timebaseRatio:"), name, pixels, pixels2, format, name2, time, date, time2, date2, ratio)
	return rv
}

func (s SSCAMetalLayerConfiguration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerConfiguration) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerConfiguration) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerConfiguration) SetEndDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEndDate:"), value)
}
func (s SSCAMetalLayerConfiguration) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerConfiguration) SetEndMachContinuousTime(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEndMachContinuousTime:"), value)
}
func (s SSCAMetalLayerConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerConfiguration) HeightPixels() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("heightPixels"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerConfiguration) LayerName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("layerName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerConfiguration) MtlPixelFormat() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mtlPixelFormat"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerConfiguration) MtlPixelFormatName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mtlPixelFormatName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerConfiguration) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerConfiguration) SetStartDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setStartDate:"), value)
}
func (s SSCAMetalLayerConfiguration) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerConfiguration) SetStartMachContinuousTime(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setStartMachContinuousTime:"), value)
}
func (s SSCAMetalLayerConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSCAMetalLayerConfiguration) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
func (s SSCAMetalLayerConfiguration) WidthPixels() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("widthPixels"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
