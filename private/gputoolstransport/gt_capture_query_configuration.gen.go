// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureQueryConfiguration] class.
var (
	_GTCaptureQueryConfigurationClass     GTCaptureQueryConfigurationClass
	_GTCaptureQueryConfigurationClassOnce sync.Once
)

func getGTCaptureQueryConfigurationClass() GTCaptureQueryConfigurationClass {
	_GTCaptureQueryConfigurationClassOnce.Do(func() {
		_GTCaptureQueryConfigurationClass = GTCaptureQueryConfigurationClass{class: objc.GetClass("GTCaptureQueryConfiguration")}
	})
	return _GTCaptureQueryConfigurationClass
}

// GetGTCaptureQueryConfigurationClass returns the class object for GTCaptureQueryConfiguration.
func GetGTCaptureQueryConfigurationClass() GTCaptureQueryConfigurationClass {
	return getGTCaptureQueryConfigurationClass()
}

type GTCaptureQueryConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureQueryConfigurationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureQueryConfigurationClass) Alloc() GTCaptureQueryConfiguration {
	rv := objc.SendIfResponds[GTCaptureQueryConfiguration](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTCaptureQueryConfiguration struct {
	GTCaptureRequest
}

// GTCaptureQueryConfigurationFromID constructs a [GTCaptureQueryConfiguration] from an objc.ID.
func GTCaptureQueryConfigurationFromID(id objc.ID) GTCaptureQueryConfiguration {
	return GTCaptureQueryConfiguration{GTCaptureRequest: GTCaptureRequestFromID(id)}
}

// Ensure GTCaptureQueryConfiguration implements IGTCaptureQueryConfiguration.
var _ IGTCaptureQueryConfiguration = GTCaptureQueryConfiguration{}

// An interface definition for the [GTCaptureQueryConfiguration] class.
type IGTCaptureQueryConfiguration interface {
	IGTCaptureRequest
}

// Init initializes the instance.
func (g GTCaptureQueryConfiguration) Init() GTCaptureQueryConfiguration {
	rv := objc.SendIfResponds[GTCaptureQueryConfiguration](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureQueryConfiguration) Autorelease() GTCaptureQueryConfiguration {
	rv := objc.SendIfResponds[GTCaptureQueryConfiguration](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureQueryConfiguration creates a new GTCaptureQueryConfiguration instance.
func NewGTCaptureQueryConfiguration() GTCaptureQueryConfiguration {
	class := getGTCaptureQueryConfigurationClass()
	rv := objc.SendIfResponds[GTCaptureQueryConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureQueryConfigurationWithCoder(coder objectivec.IObject) GTCaptureQueryConfiguration {
	instance := getGTCaptureQueryConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureQueryConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureQueryConfigurationFromID(rv)
}

func NewGTCaptureQueryConfigurationWithRequestID(id uint64) GTCaptureQueryConfiguration {
	instance := getGTCaptureQueryConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRequestID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureQueryConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRequestID:"), id)
	return GTCaptureQueryConfigurationFromID(rv)
}
