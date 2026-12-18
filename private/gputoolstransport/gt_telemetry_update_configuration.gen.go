// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTelemetryUpdateConfiguration] class.
var (
	_GTTelemetryUpdateConfigurationClass     GTTelemetryUpdateConfigurationClass
	_GTTelemetryUpdateConfigurationClassOnce sync.Once
)

func getGTTelemetryUpdateConfigurationClass() GTTelemetryUpdateConfigurationClass {
	_GTTelemetryUpdateConfigurationClassOnce.Do(func() {
		_GTTelemetryUpdateConfigurationClass = GTTelemetryUpdateConfigurationClass{class: objc.GetClass("GTTelemetryUpdateConfiguration")}
	})
	return _GTTelemetryUpdateConfigurationClass
}

// GetGTTelemetryUpdateConfigurationClass returns the class object for GTTelemetryUpdateConfiguration.
func GetGTTelemetryUpdateConfigurationClass() GTTelemetryUpdateConfigurationClass {
	return getGTTelemetryUpdateConfigurationClass()
}

type GTTelemetryUpdateConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTelemetryUpdateConfigurationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTelemetryUpdateConfigurationClass) Alloc() GTTelemetryUpdateConfiguration {
	rv := objc.SendIfResponds[GTTelemetryUpdateConfiguration](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTelemetryUpdateConfiguration.Configuration]
//   - [GTTelemetryUpdateConfiguration.SetConfiguration]
type GTTelemetryUpdateConfiguration struct {
	GTTelemetryRequest
}

// GTTelemetryUpdateConfigurationFromID constructs a [GTTelemetryUpdateConfiguration] from an objc.ID.
func GTTelemetryUpdateConfigurationFromID(id objc.ID) GTTelemetryUpdateConfiguration {
	return GTTelemetryUpdateConfiguration{GTTelemetryRequest: GTTelemetryRequestFromID(id)}
}

// Ensure GTTelemetryUpdateConfiguration implements IGTTelemetryUpdateConfiguration.
var _ IGTTelemetryUpdateConfiguration = GTTelemetryUpdateConfiguration{}

// An interface definition for the [GTTelemetryUpdateConfiguration] class.
//
// # Methods
//
//   - [IGTTelemetryUpdateConfiguration.Configuration]
//   - [IGTTelemetryUpdateConfiguration.SetConfiguration]
type IGTTelemetryUpdateConfiguration interface {
	IGTTelemetryRequest

	// Topic: Methods

	Configuration() IGTTelemetryConfiguration
	SetConfiguration(value IGTTelemetryConfiguration)
}

// Init initializes the instance.
func (g GTTelemetryUpdateConfiguration) Init() GTTelemetryUpdateConfiguration {
	rv := objc.SendIfResponds[GTTelemetryUpdateConfiguration](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTelemetryUpdateConfiguration) Autorelease() GTTelemetryUpdateConfiguration {
	rv := objc.SendIfResponds[GTTelemetryUpdateConfiguration](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTelemetryUpdateConfiguration creates a new GTTelemetryUpdateConfiguration instance.
func NewGTTelemetryUpdateConfiguration() GTTelemetryUpdateConfiguration {
	class := getGTTelemetryUpdateConfigurationClass()
	rv := objc.SendIfResponds[GTTelemetryUpdateConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTelemetryUpdateConfigurationNoRequestID() GTTelemetryUpdateConfiguration {
	instance := getGTTelemetryUpdateConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTelemetryUpdateConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTTelemetryUpdateConfigurationFromID(rv)
}

func NewGTTelemetryUpdateConfigurationWithCoder(coder objectivec.IObject) GTTelemetryUpdateConfiguration {
	instance := getGTTelemetryUpdateConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTelemetryUpdateConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTTelemetryUpdateConfigurationFromID(rv)
}

func (g GTTelemetryUpdateConfiguration) Configuration() IGTTelemetryConfiguration {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("configuration"))
	return GTTelemetryConfigurationFromID(objc.ID(rv))
}
func (g GTTelemetryUpdateConfiguration) SetConfiguration(value IGTTelemetryConfiguration) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setConfiguration:"), value)
}
