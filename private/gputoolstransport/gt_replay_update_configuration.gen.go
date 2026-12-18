// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayUpdateConfiguration] class.
var (
	_GTReplayUpdateConfigurationClass     GTReplayUpdateConfigurationClass
	_GTReplayUpdateConfigurationClassOnce sync.Once
)

func getGTReplayUpdateConfigurationClass() GTReplayUpdateConfigurationClass {
	_GTReplayUpdateConfigurationClassOnce.Do(func() {
		_GTReplayUpdateConfigurationClass = GTReplayUpdateConfigurationClass{class: objc.GetClass("GTReplayUpdateConfiguration")}
	})
	return _GTReplayUpdateConfigurationClass
}

// GetGTReplayUpdateConfigurationClass returns the class object for GTReplayUpdateConfiguration.
func GetGTReplayUpdateConfigurationClass() GTReplayUpdateConfigurationClass {
	return getGTReplayUpdateConfigurationClass()
}

type GTReplayUpdateConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayUpdateConfigurationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayUpdateConfigurationClass) Alloc() GTReplayUpdateConfiguration {
	rv := objc.SendIfResponds[GTReplayUpdateConfiguration](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayUpdateConfiguration.Configuration]
//   - [GTReplayUpdateConfiguration.SetConfiguration]
type GTReplayUpdateConfiguration struct {
	GTReplayRequest
}

// GTReplayUpdateConfigurationFromID constructs a [GTReplayUpdateConfiguration] from an objc.ID.
func GTReplayUpdateConfigurationFromID(id objc.ID) GTReplayUpdateConfiguration {
	return GTReplayUpdateConfiguration{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayUpdateConfiguration implements IGTReplayUpdateConfiguration.
var _ IGTReplayUpdateConfiguration = GTReplayUpdateConfiguration{}

// An interface definition for the [GTReplayUpdateConfiguration] class.
//
// # Methods
//
//   - [IGTReplayUpdateConfiguration.Configuration]
//   - [IGTReplayUpdateConfiguration.SetConfiguration]
type IGTReplayUpdateConfiguration interface {
	IGTReplayRequest

	// Topic: Methods

	Configuration() IGTReplayConfiguration
	SetConfiguration(value IGTReplayConfiguration)
}

// Init initializes the instance.
func (g GTReplayUpdateConfiguration) Init() GTReplayUpdateConfiguration {
	rv := objc.SendIfResponds[GTReplayUpdateConfiguration](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayUpdateConfiguration) Autorelease() GTReplayUpdateConfiguration {
	rv := objc.SendIfResponds[GTReplayUpdateConfiguration](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayUpdateConfiguration creates a new GTReplayUpdateConfiguration instance.
func NewGTReplayUpdateConfiguration() GTReplayUpdateConfiguration {
	class := getGTReplayUpdateConfigurationClass()
	rv := objc.SendIfResponds[GTReplayUpdateConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayUpdateConfigurationNoRequestID() GTReplayUpdateConfiguration {
	instance := getGTReplayUpdateConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayUpdateConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayUpdateConfigurationFromID(rv)
}

func NewGTReplayUpdateConfigurationWithCoder(coder objectivec.IObject) GTReplayUpdateConfiguration {
	instance := getGTReplayUpdateConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayUpdateConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayUpdateConfigurationFromID(rv)
}

func (g GTReplayUpdateConfiguration) Configuration() IGTReplayConfiguration {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("configuration"))
	return GTReplayConfigurationFromID(objc.ID(rv))
}
func (g GTReplayUpdateConfiguration) SetConfiguration(value IGTReplayConfiguration) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setConfiguration:"), value)
}
