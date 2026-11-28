// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTransportMessageReplyContinuationCapture] class.
var (
	_GTTransportMessageReplyContinuationCaptureClass     GTTransportMessageReplyContinuationCaptureClass
	_GTTransportMessageReplyContinuationCaptureClassOnce sync.Once
)

func getGTTransportMessageReplyContinuationCaptureClass() GTTransportMessageReplyContinuationCaptureClass {
	_GTTransportMessageReplyContinuationCaptureClassOnce.Do(func() {
		_GTTransportMessageReplyContinuationCaptureClass = GTTransportMessageReplyContinuationCaptureClass{class: objc.GetClass("GTTransportMessageReplyContinuation_capture")}
	})
	return _GTTransportMessageReplyContinuationCaptureClass
}

// GetGTTransportMessageReplyContinuationCaptureClass returns the class object for GTTransportMessageReplyContinuation_capture.
func GetGTTransportMessageReplyContinuationCaptureClass() GTTransportMessageReplyContinuationCaptureClass {
	return getGTTransportMessageReplyContinuationCaptureClass()
}

type GTTransportMessageReplyContinuationCaptureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTransportMessageReplyContinuationCaptureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTransportMessageReplyContinuationCaptureClass) Alloc() GTTransportMessageReplyContinuationCapture {
	rv := objc.SendIfResponds[GTTransportMessageReplyContinuationCapture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTransportMessageReplyContinuationCapture.DispatchError]
type GTTransportMessageReplyContinuationCapture struct {
	GTContinuationCapture
}

// GTTransportMessageReplyContinuationCaptureFromID constructs a [GTTransportMessageReplyContinuationCapture] from an objc.ID.
func GTTransportMessageReplyContinuationCaptureFromID(id objc.ID) GTTransportMessageReplyContinuationCapture {
	return GTTransportMessageReplyContinuationCapture{GTContinuationCapture: GTContinuationCaptureFromID(id)}
}

// GTTransportMessageReplyContinuation_captureFromID is an alias for [GTTransportMessageReplyContinuationCaptureFromID] for cross-framework compatibility.
func GTTransportMessageReplyContinuation_captureFromID(id objc.ID) GTTransportMessageReplyContinuationCapture {
	return GTTransportMessageReplyContinuationCaptureFromID(id)
}

// Ensure GTTransportMessageReplyContinuationCapture implements IGTTransportMessageReplyContinuationCapture.
var _ IGTTransportMessageReplyContinuationCapture = GTTransportMessageReplyContinuationCapture{}

// An interface definition for the [GTTransportMessageReplyContinuationCapture] class.
//
// # Methods
//
//   - [IGTTransportMessageReplyContinuationCapture.DispatchError]
type IGTTransportMessageReplyContinuationCapture interface {
	IGTContinuationCapture

	// Topic: Methods

	DispatchError(error_ objectivec.IObject)
}

// Init initializes the instance.
func (g GTTransportMessageReplyContinuationCapture) Init() GTTransportMessageReplyContinuationCapture {
	rv := objc.SendIfResponds[GTTransportMessageReplyContinuationCapture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTransportMessageReplyContinuationCapture) Autorelease() GTTransportMessageReplyContinuationCapture {
	rv := objc.SendIfResponds[GTTransportMessageReplyContinuationCapture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTransportMessageReplyContinuationCapture creates a new GTTransportMessageReplyContinuationCapture instance.
func NewGTTransportMessageReplyContinuationCapture() GTTransportMessageReplyContinuationCapture {
	class := getGTTransportMessageReplyContinuationCaptureClass()
	rv := objc.SendIfResponds[GTTransportMessageReplyContinuationCapture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTTransportMessageReplyContinuationCapture) DispatchError(error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("dispatchError:"), error_)
}
