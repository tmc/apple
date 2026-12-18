// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureUpdateHighlight] class.
var (
	_GTCaptureUpdateHighlightClass     GTCaptureUpdateHighlightClass
	_GTCaptureUpdateHighlightClassOnce sync.Once
)

func getGTCaptureUpdateHighlightClass() GTCaptureUpdateHighlightClass {
	_GTCaptureUpdateHighlightClassOnce.Do(func() {
		_GTCaptureUpdateHighlightClass = GTCaptureUpdateHighlightClass{class: objc.GetClass("GTCaptureUpdateHighlight")}
	})
	return _GTCaptureUpdateHighlightClass
}

// GetGTCaptureUpdateHighlightClass returns the class object for GTCaptureUpdateHighlight.
func GetGTCaptureUpdateHighlightClass() GTCaptureUpdateHighlightClass {
	return getGTCaptureUpdateHighlightClass()
}

type GTCaptureUpdateHighlightClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureUpdateHighlightClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureUpdateHighlightClass) Alloc() GTCaptureUpdateHighlight {
	rv := objc.SendIfResponds[GTCaptureUpdateHighlight](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCaptureUpdateHighlight.Enable]
//   - [GTCaptureUpdateHighlight.SetEnable]
//   - [GTCaptureUpdateHighlight.StreamRef]
//   - [GTCaptureUpdateHighlight.SetStreamRef]
type GTCaptureUpdateHighlight struct {
	GTCaptureRequest
}

// GTCaptureUpdateHighlightFromID constructs a [GTCaptureUpdateHighlight] from an objc.ID.
func GTCaptureUpdateHighlightFromID(id objc.ID) GTCaptureUpdateHighlight {
	return GTCaptureUpdateHighlight{GTCaptureRequest: GTCaptureRequestFromID(id)}
}

// Ensure GTCaptureUpdateHighlight implements IGTCaptureUpdateHighlight.
var _ IGTCaptureUpdateHighlight = GTCaptureUpdateHighlight{}

// An interface definition for the [GTCaptureUpdateHighlight] class.
//
// # Methods
//
//   - [IGTCaptureUpdateHighlight.Enable]
//   - [IGTCaptureUpdateHighlight.SetEnable]
//   - [IGTCaptureUpdateHighlight.StreamRef]
//   - [IGTCaptureUpdateHighlight.SetStreamRef]
type IGTCaptureUpdateHighlight interface {
	IGTCaptureRequest

	// Topic: Methods

	Enable() bool
	SetEnable(value bool)
	StreamRef() uint64
	SetStreamRef(value uint64)
}

// Init initializes the instance.
func (g GTCaptureUpdateHighlight) Init() GTCaptureUpdateHighlight {
	rv := objc.SendIfResponds[GTCaptureUpdateHighlight](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureUpdateHighlight) Autorelease() GTCaptureUpdateHighlight {
	rv := objc.SendIfResponds[GTCaptureUpdateHighlight](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureUpdateHighlight creates a new GTCaptureUpdateHighlight instance.
func NewGTCaptureUpdateHighlight() GTCaptureUpdateHighlight {
	class := getGTCaptureUpdateHighlightClass()
	rv := objc.SendIfResponds[GTCaptureUpdateHighlight](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureUpdateHighlightWithCoder(coder objectivec.IObject) GTCaptureUpdateHighlight {
	instance := getGTCaptureUpdateHighlightClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureUpdateHighlight{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureUpdateHighlightFromID(rv)
}

func NewGTCaptureUpdateHighlightWithRequestID(id uint64) GTCaptureUpdateHighlight {
	instance := getGTCaptureUpdateHighlightClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRequestID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureUpdateHighlight{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRequestID:"), id)
	return GTCaptureUpdateHighlightFromID(rv)
}

func (g GTCaptureUpdateHighlight) Enable() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("enable"))
	return rv
}
func (g GTCaptureUpdateHighlight) SetEnable(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEnable:"), value)
}
func (g GTCaptureUpdateHighlight) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTCaptureUpdateHighlight) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
