// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayQueryConfiguration] class.
var (
	_GTReplayQueryConfigurationClass     GTReplayQueryConfigurationClass
	_GTReplayQueryConfigurationClassOnce sync.Once
)

func getGTReplayQueryConfigurationClass() GTReplayQueryConfigurationClass {
	_GTReplayQueryConfigurationClassOnce.Do(func() {
		_GTReplayQueryConfigurationClass = GTReplayQueryConfigurationClass{class: objc.GetClass("GTReplayQueryConfiguration")}
	})
	return _GTReplayQueryConfigurationClass
}

// GetGTReplayQueryConfigurationClass returns the class object for GTReplayQueryConfiguration.
func GetGTReplayQueryConfigurationClass() GTReplayQueryConfigurationClass {
	return getGTReplayQueryConfigurationClass()
}

type GTReplayQueryConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayQueryConfigurationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayQueryConfigurationClass) Alloc() GTReplayQueryConfiguration {
	rv := objc.SendIfResponds[GTReplayQueryConfiguration](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTReplayQueryConfiguration struct {
	GTReplayRequest
}

// GTReplayQueryConfigurationFromID constructs a [GTReplayQueryConfiguration] from an objc.ID.
func GTReplayQueryConfigurationFromID(id objc.ID) GTReplayQueryConfiguration {
	return GTReplayQueryConfiguration{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayQueryConfiguration implements IGTReplayQueryConfiguration.
var _ IGTReplayQueryConfiguration = GTReplayQueryConfiguration{}

// An interface definition for the [GTReplayQueryConfiguration] class.
type IGTReplayQueryConfiguration interface {
	IGTReplayRequest
}

// Init initializes the instance.
func (g GTReplayQueryConfiguration) Init() GTReplayQueryConfiguration {
	rv := objc.SendIfResponds[GTReplayQueryConfiguration](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayQueryConfiguration) Autorelease() GTReplayQueryConfiguration {
	rv := objc.SendIfResponds[GTReplayQueryConfiguration](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayQueryConfiguration creates a new GTReplayQueryConfiguration instance.
func NewGTReplayQueryConfiguration() GTReplayQueryConfiguration {
	class := getGTReplayQueryConfigurationClass()
	rv := objc.SendIfResponds[GTReplayQueryConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayQueryConfigurationNoRequestID() GTReplayQueryConfiguration {
	instance := getGTReplayQueryConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayQueryConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayQueryConfigurationFromID(rv)
}

func NewGTReplayQueryConfigurationWithCoder(coder objectivec.IObject) GTReplayQueryConfiguration {
	instance := getGTReplayQueryConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayQueryConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayQueryConfigurationFromID(rv)
}
