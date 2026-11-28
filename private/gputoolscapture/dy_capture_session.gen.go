// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYCaptureSession] class.
var (
	_DYCaptureSessionClass     DYCaptureSessionClass
	_DYCaptureSessionClassOnce sync.Once
)

func getDYCaptureSessionClass() DYCaptureSessionClass {
	_DYCaptureSessionClassOnce.Do(func() {
		_DYCaptureSessionClass = DYCaptureSessionClass{class: objc.GetClass("DYCaptureSession")}
	})
	return _DYCaptureSessionClass
}

// GetDYCaptureSessionClass returns the class object for DYCaptureSession.
func GetDYCaptureSessionClass() DYCaptureSessionClass {
	return getDYCaptureSessionClass()
}

type DYCaptureSessionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYCaptureSessionClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYCaptureSessionClass) Alloc() DYCaptureSession {
	rv := objc.SendIfResponds[DYCaptureSession](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DYCaptureSession struct {
	objectivec.Object
}

// DYCaptureSessionFromID constructs a [DYCaptureSession] from an objc.ID.
func DYCaptureSessionFromID(id objc.ID) DYCaptureSession {
	return DYCaptureSession{objectivec.Object{ID: id}}
}

// Ensure DYCaptureSession implements IDYCaptureSession.
var _ IDYCaptureSession = DYCaptureSession{}

// An interface definition for the [DYCaptureSession] class.
type IDYCaptureSession interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DYCaptureSession) Init() DYCaptureSession {
	rv := objc.SendIfResponds[DYCaptureSession](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYCaptureSession) Autorelease() DYCaptureSession {
	rv := objc.SendIfResponds[DYCaptureSession](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYCaptureSession creates a new DYCaptureSession instance.
func NewDYCaptureSession() DYCaptureSession {
	class := getDYCaptureSessionClass()
	rv := objc.SendIfResponds[DYCaptureSession](objc.ID(class.class), objc.Sel("new"))
	return rv
}
