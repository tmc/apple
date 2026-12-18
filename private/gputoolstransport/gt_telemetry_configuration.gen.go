// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTelemetryConfiguration] class.
var (
	_GTTelemetryConfigurationClass     GTTelemetryConfigurationClass
	_GTTelemetryConfigurationClassOnce sync.Once
)

func getGTTelemetryConfigurationClass() GTTelemetryConfigurationClass {
	_GTTelemetryConfigurationClassOnce.Do(func() {
		_GTTelemetryConfigurationClass = GTTelemetryConfigurationClass{class: objc.GetClass("GTTelemetryConfiguration")}
	})
	return _GTTelemetryConfigurationClass
}

// GetGTTelemetryConfigurationClass returns the class object for GTTelemetryConfiguration.
func GetGTTelemetryConfigurationClass() GTTelemetryConfigurationClass {
	return getGTTelemetryConfigurationClass()
}

type GTTelemetryConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTelemetryConfigurationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTelemetryConfigurationClass) Alloc() GTTelemetryConfiguration {
	rv := objc.SendIfResponds[GTTelemetryConfiguration](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTelemetryConfiguration.EncodeWithCoder]
//   - [GTTelemetryConfiguration.ReportFrequencyInSeconds]
//   - [GTTelemetryConfiguration.SetReportFrequencyInSeconds]
//   - [GTTelemetryConfiguration.InitWithCoder]
type GTTelemetryConfiguration struct {
	objectivec.Object
}

// GTTelemetryConfigurationFromID constructs a [GTTelemetryConfiguration] from an objc.ID.
func GTTelemetryConfigurationFromID(id objc.ID) GTTelemetryConfiguration {
	return GTTelemetryConfiguration{objectivec.Object{ID: id}}
}

// Ensure GTTelemetryConfiguration implements IGTTelemetryConfiguration.
var _ IGTTelemetryConfiguration = GTTelemetryConfiguration{}

// An interface definition for the [GTTelemetryConfiguration] class.
//
// # Methods
//
//   - [IGTTelemetryConfiguration.EncodeWithCoder]
//   - [IGTTelemetryConfiguration.ReportFrequencyInSeconds]
//   - [IGTTelemetryConfiguration.SetReportFrequencyInSeconds]
//   - [IGTTelemetryConfiguration.InitWithCoder]
type IGTTelemetryConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	ReportFrequencyInSeconds() float32
	SetReportFrequencyInSeconds(value float32)
	InitWithCoder(coder foundation.INSCoder) GTTelemetryConfiguration
}

// Init initializes the instance.
func (g GTTelemetryConfiguration) Init() GTTelemetryConfiguration {
	rv := objc.SendIfResponds[GTTelemetryConfiguration](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTelemetryConfiguration) Autorelease() GTTelemetryConfiguration {
	rv := objc.SendIfResponds[GTTelemetryConfiguration](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTelemetryConfiguration creates a new GTTelemetryConfiguration instance.
func NewGTTelemetryConfiguration() GTTelemetryConfiguration {
	class := getGTTelemetryConfigurationClass()
	rv := objc.SendIfResponds[GTTelemetryConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTelemetryConfigurationWithCoder(coder objectivec.IObject) GTTelemetryConfiguration {
	instance := getGTTelemetryConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTelemetryConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTTelemetryConfigurationFromID(rv)
}

func (g GTTelemetryConfiguration) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTTelemetryConfiguration) InitWithCoder(coder foundation.INSCoder) GTTelemetryConfiguration {
	rv := objc.SendIfResponds[GTTelemetryConfiguration](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTTelemetryConfigurationClass GTTelemetryConfigurationClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTTelemetryConfigurationClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTTelemetryConfiguration) ReportFrequencyInSeconds() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("reportFrequencyInSeconds"))
	return rv
}
func (g GTTelemetryConfiguration) SetReportFrequencyInSeconds(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReportFrequencyInSeconds:"), value)
}
