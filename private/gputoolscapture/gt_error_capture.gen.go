// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTErrorCapture] class.
var (
	_GTErrorCaptureClass     GTErrorCaptureClass
	_GTErrorCaptureClassOnce sync.Once
)

func getGTErrorCaptureClass() GTErrorCaptureClass {
	_GTErrorCaptureClassOnce.Do(func() {
		_GTErrorCaptureClass = GTErrorCaptureClass{class: objc.GetClass("GTError_capture")}
	})
	return _GTErrorCaptureClass
}

// GetGTErrorCaptureClass returns the class object for GTError_capture.
func GetGTErrorCaptureClass() GTErrorCaptureClass {
	return getGTErrorCaptureClass()
}

type GTErrorCaptureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTErrorCaptureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTErrorCaptureClass) Alloc() GTErrorCapture {
	rv := objc.SendIfResponds[GTErrorCapture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTErrorCapture.Dy_errorSignature]
type GTErrorCapture struct {
	foundation.NSError
}

// GTErrorCaptureFromID constructs a [GTErrorCapture] from an objc.ID.
func GTErrorCaptureFromID(id objc.ID) GTErrorCapture {
	return GTErrorCapture{NSError: foundation.NSErrorFromID(id)}
}

// GTError_captureFromID is an alias for [GTErrorCaptureFromID] for cross-framework compatibility.
func GTError_captureFromID(id objc.ID) GTErrorCapture { return GTErrorCaptureFromID(id) }

// Ensure GTErrorCapture implements IGTErrorCapture.
var _ IGTErrorCapture = GTErrorCapture{}

// An interface definition for the [GTErrorCapture] class.
//
// # Methods
//
//   - [IGTErrorCapture.Dy_errorSignature]
type IGTErrorCapture interface {
	foundation.INSError

	// Topic: Methods

	Dy_errorSignature() objectivec.IObject
}

// Init initializes the instance.
func (g GTErrorCapture) Init() GTErrorCapture {
	rv := objc.SendIfResponds[GTErrorCapture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTErrorCapture) Autorelease() GTErrorCapture {
	rv := objc.SendIfResponds[GTErrorCapture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTErrorCapture creates a new GTErrorCapture instance.
func NewGTErrorCapture() GTErrorCapture {
	class := getGTErrorCaptureClass()
	rv := objc.SendIfResponds[GTErrorCapture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTErrorCapture) Dy_errorSignature() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dy_errorSignature"))
	return objectivec.Object{ID: rv}
}
