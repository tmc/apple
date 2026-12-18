// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTelemetryRequestUnknown] class.
var (
	_GTTelemetryRequestUnknownClass     GTTelemetryRequestUnknownClass
	_GTTelemetryRequestUnknownClassOnce sync.Once
)

func getGTTelemetryRequestUnknownClass() GTTelemetryRequestUnknownClass {
	_GTTelemetryRequestUnknownClassOnce.Do(func() {
		_GTTelemetryRequestUnknownClass = GTTelemetryRequestUnknownClass{class: objc.GetClass("GTTelemetryRequestUnknown")}
	})
	return _GTTelemetryRequestUnknownClass
}

// GetGTTelemetryRequestUnknownClass returns the class object for GTTelemetryRequestUnknown.
func GetGTTelemetryRequestUnknownClass() GTTelemetryRequestUnknownClass {
	return getGTTelemetryRequestUnknownClass()
}

type GTTelemetryRequestUnknownClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTelemetryRequestUnknownClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTelemetryRequestUnknownClass) Alloc() GTTelemetryRequestUnknown {
	rv := objc.SendIfResponds[GTTelemetryRequestUnknown](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTelemetryRequestUnknown struct {
	GTTelemetryRequest
}

// GTTelemetryRequestUnknownFromID constructs a [GTTelemetryRequestUnknown] from an objc.ID.
func GTTelemetryRequestUnknownFromID(id objc.ID) GTTelemetryRequestUnknown {
	return GTTelemetryRequestUnknown{GTTelemetryRequest: GTTelemetryRequestFromID(id)}
}

// Ensure GTTelemetryRequestUnknown implements IGTTelemetryRequestUnknown.
var _ IGTTelemetryRequestUnknown = GTTelemetryRequestUnknown{}

// An interface definition for the [GTTelemetryRequestUnknown] class.
type IGTTelemetryRequestUnknown interface {
	IGTTelemetryRequest
}

// Init initializes the instance.
func (g GTTelemetryRequestUnknown) Init() GTTelemetryRequestUnknown {
	rv := objc.SendIfResponds[GTTelemetryRequestUnknown](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTelemetryRequestUnknown) Autorelease() GTTelemetryRequestUnknown {
	rv := objc.SendIfResponds[GTTelemetryRequestUnknown](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTelemetryRequestUnknown creates a new GTTelemetryRequestUnknown instance.
func NewGTTelemetryRequestUnknown() GTTelemetryRequestUnknown {
	class := getGTTelemetryRequestUnknownClass()
	rv := objc.SendIfResponds[GTTelemetryRequestUnknown](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTelemetryRequestUnknownNoRequestID() GTTelemetryRequestUnknown {
	instance := getGTTelemetryRequestUnknownClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTelemetryRequestUnknown{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTTelemetryRequestUnknownFromID(rv)
}

func NewGTTelemetryRequestUnknownWithCoder(coder objectivec.IObject) GTTelemetryRequestUnknown {
	instance := getGTTelemetryRequestUnknownClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTelemetryRequestUnknown{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTTelemetryRequestUnknownFromID(rv)
}
