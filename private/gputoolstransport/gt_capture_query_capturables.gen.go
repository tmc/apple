// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureQueryCapturables] class.
var (
	_GTCaptureQueryCapturablesClass     GTCaptureQueryCapturablesClass
	_GTCaptureQueryCapturablesClassOnce sync.Once
)

func getGTCaptureQueryCapturablesClass() GTCaptureQueryCapturablesClass {
	_GTCaptureQueryCapturablesClassOnce.Do(func() {
		_GTCaptureQueryCapturablesClass = GTCaptureQueryCapturablesClass{class: objc.GetClass("GTCaptureQueryCapturables")}
	})
	return _GTCaptureQueryCapturablesClass
}

// GetGTCaptureQueryCapturablesClass returns the class object for GTCaptureQueryCapturables.
func GetGTCaptureQueryCapturablesClass() GTCaptureQueryCapturablesClass {
	return getGTCaptureQueryCapturablesClass()
}

type GTCaptureQueryCapturablesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureQueryCapturablesClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureQueryCapturablesClass) Alloc() GTCaptureQueryCapturables {
	rv := objc.SendIfResponds[GTCaptureQueryCapturables](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTCaptureQueryCapturables struct {
	GTCaptureRequest
}

// GTCaptureQueryCapturablesFromID constructs a [GTCaptureQueryCapturables] from an objc.ID.
func GTCaptureQueryCapturablesFromID(id objc.ID) GTCaptureQueryCapturables {
	return GTCaptureQueryCapturables{GTCaptureRequest: GTCaptureRequestFromID(id)}
}

// Ensure GTCaptureQueryCapturables implements IGTCaptureQueryCapturables.
var _ IGTCaptureQueryCapturables = GTCaptureQueryCapturables{}

// An interface definition for the [GTCaptureQueryCapturables] class.
type IGTCaptureQueryCapturables interface {
	IGTCaptureRequest
}

// Init initializes the instance.
func (g GTCaptureQueryCapturables) Init() GTCaptureQueryCapturables {
	rv := objc.SendIfResponds[GTCaptureQueryCapturables](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureQueryCapturables) Autorelease() GTCaptureQueryCapturables {
	rv := objc.SendIfResponds[GTCaptureQueryCapturables](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureQueryCapturables creates a new GTCaptureQueryCapturables instance.
func NewGTCaptureQueryCapturables() GTCaptureQueryCapturables {
	class := getGTCaptureQueryCapturablesClass()
	rv := objc.SendIfResponds[GTCaptureQueryCapturables](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureQueryCapturablesWithCoder(coder objectivec.IObject) GTCaptureQueryCapturables {
	instance := getGTCaptureQueryCapturablesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureQueryCapturables{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureQueryCapturablesFromID(rv)
}

func NewGTCaptureQueryCapturablesWithRequestID(id uint64) GTCaptureQueryCapturables {
	instance := getGTCaptureQueryCapturablesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRequestID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureQueryCapturables{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRequestID:"), id)
	return GTCaptureQueryCapturablesFromID(rv)
}
