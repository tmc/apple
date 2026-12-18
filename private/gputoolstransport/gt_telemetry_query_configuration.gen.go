// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTelemetryQueryConfiguration] class.
var (
	_GTTelemetryQueryConfigurationClass     GTTelemetryQueryConfigurationClass
	_GTTelemetryQueryConfigurationClassOnce sync.Once
)

func getGTTelemetryQueryConfigurationClass() GTTelemetryQueryConfigurationClass {
	_GTTelemetryQueryConfigurationClassOnce.Do(func() {
		_GTTelemetryQueryConfigurationClass = GTTelemetryQueryConfigurationClass{class: objc.GetClass("GTTelemetryQueryConfiguration")}
	})
	return _GTTelemetryQueryConfigurationClass
}

// GetGTTelemetryQueryConfigurationClass returns the class object for GTTelemetryQueryConfiguration.
func GetGTTelemetryQueryConfigurationClass() GTTelemetryQueryConfigurationClass {
	return getGTTelemetryQueryConfigurationClass()
}

type GTTelemetryQueryConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTelemetryQueryConfigurationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTelemetryQueryConfigurationClass) Alloc() GTTelemetryQueryConfiguration {
	rv := objc.SendIfResponds[GTTelemetryQueryConfiguration](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTelemetryQueryConfiguration struct {
	GTTelemetryRequest
}

// GTTelemetryQueryConfigurationFromID constructs a [GTTelemetryQueryConfiguration] from an objc.ID.
func GTTelemetryQueryConfigurationFromID(id objc.ID) GTTelemetryQueryConfiguration {
	return GTTelemetryQueryConfiguration{GTTelemetryRequest: GTTelemetryRequestFromID(id)}
}

// Ensure GTTelemetryQueryConfiguration implements IGTTelemetryQueryConfiguration.
var _ IGTTelemetryQueryConfiguration = GTTelemetryQueryConfiguration{}

// An interface definition for the [GTTelemetryQueryConfiguration] class.
type IGTTelemetryQueryConfiguration interface {
	IGTTelemetryRequest
}

// Init initializes the instance.
func (g GTTelemetryQueryConfiguration) Init() GTTelemetryQueryConfiguration {
	rv := objc.SendIfResponds[GTTelemetryQueryConfiguration](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTelemetryQueryConfiguration) Autorelease() GTTelemetryQueryConfiguration {
	rv := objc.SendIfResponds[GTTelemetryQueryConfiguration](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTelemetryQueryConfiguration creates a new GTTelemetryQueryConfiguration instance.
func NewGTTelemetryQueryConfiguration() GTTelemetryQueryConfiguration {
	class := getGTTelemetryQueryConfigurationClass()
	rv := objc.SendIfResponds[GTTelemetryQueryConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTelemetryQueryConfigurationNoRequestID() GTTelemetryQueryConfiguration {
	instance := getGTTelemetryQueryConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTelemetryQueryConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTTelemetryQueryConfigurationFromID(rv)
}

func NewGTTelemetryQueryConfigurationWithCoder(coder objectivec.IObject) GTTelemetryQueryConfiguration {
	instance := getGTTelemetryQueryConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTelemetryQueryConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTTelemetryQueryConfigurationFromID(rv)
}
