// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureUpdateConfiguration] class.
var (
	_GTCaptureUpdateConfigurationClass     GTCaptureUpdateConfigurationClass
	_GTCaptureUpdateConfigurationClassOnce sync.Once
)

func getGTCaptureUpdateConfigurationClass() GTCaptureUpdateConfigurationClass {
	_GTCaptureUpdateConfigurationClassOnce.Do(func() {
		_GTCaptureUpdateConfigurationClass = GTCaptureUpdateConfigurationClass{class: objc.GetClass("GTCaptureUpdateConfiguration")}
	})
	return _GTCaptureUpdateConfigurationClass
}

// GetGTCaptureUpdateConfigurationClass returns the class object for GTCaptureUpdateConfiguration.
func GetGTCaptureUpdateConfigurationClass() GTCaptureUpdateConfigurationClass {
	return getGTCaptureUpdateConfigurationClass()
}

type GTCaptureUpdateConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureUpdateConfigurationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureUpdateConfigurationClass) Alloc() GTCaptureUpdateConfiguration {
	rv := objc.SendIfResponds[GTCaptureUpdateConfiguration](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCaptureUpdateConfiguration.Configuration]
//   - [GTCaptureUpdateConfiguration.SetConfiguration]
type GTCaptureUpdateConfiguration struct {
	GTCaptureRequest
}

// GTCaptureUpdateConfigurationFromID constructs a [GTCaptureUpdateConfiguration] from an objc.ID.
func GTCaptureUpdateConfigurationFromID(id objc.ID) GTCaptureUpdateConfiguration {
	return GTCaptureUpdateConfiguration{GTCaptureRequest: GTCaptureRequestFromID(id)}
}

// Ensure GTCaptureUpdateConfiguration implements IGTCaptureUpdateConfiguration.
var _ IGTCaptureUpdateConfiguration = GTCaptureUpdateConfiguration{}

// An interface definition for the [GTCaptureUpdateConfiguration] class.
//
// # Methods
//
//   - [IGTCaptureUpdateConfiguration.Configuration]
//   - [IGTCaptureUpdateConfiguration.SetConfiguration]
type IGTCaptureUpdateConfiguration interface {
	IGTCaptureRequest

	// Topic: Methods

	Configuration() IGTCaptureConfiguration
	SetConfiguration(value IGTCaptureConfiguration)
}

// Init initializes the instance.
func (g GTCaptureUpdateConfiguration) Init() GTCaptureUpdateConfiguration {
	rv := objc.SendIfResponds[GTCaptureUpdateConfiguration](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureUpdateConfiguration) Autorelease() GTCaptureUpdateConfiguration {
	rv := objc.SendIfResponds[GTCaptureUpdateConfiguration](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureUpdateConfiguration creates a new GTCaptureUpdateConfiguration instance.
func NewGTCaptureUpdateConfiguration() GTCaptureUpdateConfiguration {
	class := getGTCaptureUpdateConfigurationClass()
	rv := objc.SendIfResponds[GTCaptureUpdateConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureUpdateConfigurationWithCoder(coder objectivec.IObject) GTCaptureUpdateConfiguration {
	instance := getGTCaptureUpdateConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureUpdateConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureUpdateConfigurationFromID(rv)
}

func NewGTCaptureUpdateConfigurationWithRequestID(id uint64) GTCaptureUpdateConfiguration {
	instance := getGTCaptureUpdateConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRequestID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureUpdateConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRequestID:"), id)
	return GTCaptureUpdateConfigurationFromID(rv)
}

func (g GTCaptureUpdateConfiguration) Configuration() IGTCaptureConfiguration {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("configuration"))
	return GTCaptureConfigurationFromID(objc.ID(rv))
}
func (g GTCaptureUpdateConfiguration) SetConfiguration(value IGTCaptureConfiguration) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setConfiguration:"), value)
}
