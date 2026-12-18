// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayQueryDeviceCapabilities] class.
var (
	_GTReplayQueryDeviceCapabilitiesClass     GTReplayQueryDeviceCapabilitiesClass
	_GTReplayQueryDeviceCapabilitiesClassOnce sync.Once
)

func getGTReplayQueryDeviceCapabilitiesClass() GTReplayQueryDeviceCapabilitiesClass {
	_GTReplayQueryDeviceCapabilitiesClassOnce.Do(func() {
		_GTReplayQueryDeviceCapabilitiesClass = GTReplayQueryDeviceCapabilitiesClass{class: objc.GetClass("GTReplayQueryDeviceCapabilities")}
	})
	return _GTReplayQueryDeviceCapabilitiesClass
}

// GetGTReplayQueryDeviceCapabilitiesClass returns the class object for GTReplayQueryDeviceCapabilities.
func GetGTReplayQueryDeviceCapabilitiesClass() GTReplayQueryDeviceCapabilitiesClass {
	return getGTReplayQueryDeviceCapabilitiesClass()
}

type GTReplayQueryDeviceCapabilitiesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayQueryDeviceCapabilitiesClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayQueryDeviceCapabilitiesClass) Alloc() GTReplayQueryDeviceCapabilities {
	rv := objc.SendIfResponds[GTReplayQueryDeviceCapabilities](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTReplayQueryDeviceCapabilities struct {
	GTReplayRequest
}

// GTReplayQueryDeviceCapabilitiesFromID constructs a [GTReplayQueryDeviceCapabilities] from an objc.ID.
func GTReplayQueryDeviceCapabilitiesFromID(id objc.ID) GTReplayQueryDeviceCapabilities {
	return GTReplayQueryDeviceCapabilities{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayQueryDeviceCapabilities implements IGTReplayQueryDeviceCapabilities.
var _ IGTReplayQueryDeviceCapabilities = GTReplayQueryDeviceCapabilities{}

// An interface definition for the [GTReplayQueryDeviceCapabilities] class.
type IGTReplayQueryDeviceCapabilities interface {
	IGTReplayRequest
}

// Init initializes the instance.
func (g GTReplayQueryDeviceCapabilities) Init() GTReplayQueryDeviceCapabilities {
	rv := objc.SendIfResponds[GTReplayQueryDeviceCapabilities](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayQueryDeviceCapabilities) Autorelease() GTReplayQueryDeviceCapabilities {
	rv := objc.SendIfResponds[GTReplayQueryDeviceCapabilities](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayQueryDeviceCapabilities creates a new GTReplayQueryDeviceCapabilities instance.
func NewGTReplayQueryDeviceCapabilities() GTReplayQueryDeviceCapabilities {
	class := getGTReplayQueryDeviceCapabilitiesClass()
	rv := objc.SendIfResponds[GTReplayQueryDeviceCapabilities](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayQueryDeviceCapabilitiesNoRequestID() GTReplayQueryDeviceCapabilities {
	instance := getGTReplayQueryDeviceCapabilitiesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayQueryDeviceCapabilities{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayQueryDeviceCapabilitiesFromID(rv)
}

func NewGTReplayQueryDeviceCapabilitiesWithCoder(coder objectivec.IObject) GTReplayQueryDeviceCapabilities {
	instance := getGTReplayQueryDeviceCapabilitiesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayQueryDeviceCapabilities{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayQueryDeviceCapabilitiesFromID(rv)
}
