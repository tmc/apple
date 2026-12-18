// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureRequestUnknown] class.
var (
	_GTCaptureRequestUnknownClass     GTCaptureRequestUnknownClass
	_GTCaptureRequestUnknownClassOnce sync.Once
)

func getGTCaptureRequestUnknownClass() GTCaptureRequestUnknownClass {
	_GTCaptureRequestUnknownClassOnce.Do(func() {
		_GTCaptureRequestUnknownClass = GTCaptureRequestUnknownClass{class: objc.GetClass("GTCaptureRequestUnknown")}
	})
	return _GTCaptureRequestUnknownClass
}

// GetGTCaptureRequestUnknownClass returns the class object for GTCaptureRequestUnknown.
func GetGTCaptureRequestUnknownClass() GTCaptureRequestUnknownClass {
	return getGTCaptureRequestUnknownClass()
}

type GTCaptureRequestUnknownClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureRequestUnknownClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureRequestUnknownClass) Alloc() GTCaptureRequestUnknown {
	rv := objc.SendIfResponds[GTCaptureRequestUnknown](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTCaptureRequestUnknown struct {
	GTCaptureRequest
}

// GTCaptureRequestUnknownFromID constructs a [GTCaptureRequestUnknown] from an objc.ID.
func GTCaptureRequestUnknownFromID(id objc.ID) GTCaptureRequestUnknown {
	return GTCaptureRequestUnknown{GTCaptureRequest: GTCaptureRequestFromID(id)}
}

// Ensure GTCaptureRequestUnknown implements IGTCaptureRequestUnknown.
var _ IGTCaptureRequestUnknown = GTCaptureRequestUnknown{}

// An interface definition for the [GTCaptureRequestUnknown] class.
type IGTCaptureRequestUnknown interface {
	IGTCaptureRequest
}

// Init initializes the instance.
func (g GTCaptureRequestUnknown) Init() GTCaptureRequestUnknown {
	rv := objc.SendIfResponds[GTCaptureRequestUnknown](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureRequestUnknown) Autorelease() GTCaptureRequestUnknown {
	rv := objc.SendIfResponds[GTCaptureRequestUnknown](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureRequestUnknown creates a new GTCaptureRequestUnknown instance.
func NewGTCaptureRequestUnknown() GTCaptureRequestUnknown {
	class := getGTCaptureRequestUnknownClass()
	rv := objc.SendIfResponds[GTCaptureRequestUnknown](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureRequestUnknownWithCoder(coder objectivec.IObject) GTCaptureRequestUnknown {
	instance := getGTCaptureRequestUnknownClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureRequestUnknown{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureRequestUnknownFromID(rv)
}

func NewGTCaptureRequestUnknownWithRequestID(id uint64) GTCaptureRequestUnknown {
	instance := getGTCaptureRequestUnknownClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRequestID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureRequestUnknown{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRequestID:"), id)
	return GTCaptureRequestUnknownFromID(rv)
}
