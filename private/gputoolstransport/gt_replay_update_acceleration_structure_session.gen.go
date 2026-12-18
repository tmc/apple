// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayUpdateAccelerationStructureSession] class.
var (
	_GTReplayUpdateAccelerationStructureSessionClass     GTReplayUpdateAccelerationStructureSessionClass
	_GTReplayUpdateAccelerationStructureSessionClassOnce sync.Once
)

func getGTReplayUpdateAccelerationStructureSessionClass() GTReplayUpdateAccelerationStructureSessionClass {
	_GTReplayUpdateAccelerationStructureSessionClassOnce.Do(func() {
		_GTReplayUpdateAccelerationStructureSessionClass = GTReplayUpdateAccelerationStructureSessionClass{class: objc.GetClass("GTReplayUpdateAccelerationStructureSession")}
	})
	return _GTReplayUpdateAccelerationStructureSessionClass
}

// GetGTReplayUpdateAccelerationStructureSessionClass returns the class object for GTReplayUpdateAccelerationStructureSession.
func GetGTReplayUpdateAccelerationStructureSessionClass() GTReplayUpdateAccelerationStructureSessionClass {
	return getGTReplayUpdateAccelerationStructureSessionClass()
}

type GTReplayUpdateAccelerationStructureSessionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayUpdateAccelerationStructureSessionClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayUpdateAccelerationStructureSessionClass) Alloc() GTReplayUpdateAccelerationStructureSession {
	rv := objc.SendIfResponds[GTReplayUpdateAccelerationStructureSession](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayUpdateAccelerationStructureSession.Data]
//   - [GTReplayUpdateAccelerationStructureSession.SetData]
//   - [GTReplayUpdateAccelerationStructureSession.SessionsID]
//   - [GTReplayUpdateAccelerationStructureSession.SetSessionsID]
type GTReplayUpdateAccelerationStructureSession struct {
	GTReplayRequest
}

// GTReplayUpdateAccelerationStructureSessionFromID constructs a [GTReplayUpdateAccelerationStructureSession] from an objc.ID.
func GTReplayUpdateAccelerationStructureSessionFromID(id objc.ID) GTReplayUpdateAccelerationStructureSession {
	return GTReplayUpdateAccelerationStructureSession{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayUpdateAccelerationStructureSession implements IGTReplayUpdateAccelerationStructureSession.
var _ IGTReplayUpdateAccelerationStructureSession = GTReplayUpdateAccelerationStructureSession{}

// An interface definition for the [GTReplayUpdateAccelerationStructureSession] class.
//
// # Methods
//
//   - [IGTReplayUpdateAccelerationStructureSession.Data]
//   - [IGTReplayUpdateAccelerationStructureSession.SetData]
//   - [IGTReplayUpdateAccelerationStructureSession.SessionsID]
//   - [IGTReplayUpdateAccelerationStructureSession.SetSessionsID]
type IGTReplayUpdateAccelerationStructureSession interface {
	IGTReplayRequest

	// Topic: Methods

	Data() foundation.NSData
	SetData(value foundation.NSData)
	SessionsID() uint64
	SetSessionsID(value uint64)
}

// Init initializes the instance.
func (g GTReplayUpdateAccelerationStructureSession) Init() GTReplayUpdateAccelerationStructureSession {
	rv := objc.SendIfResponds[GTReplayUpdateAccelerationStructureSession](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayUpdateAccelerationStructureSession) Autorelease() GTReplayUpdateAccelerationStructureSession {
	rv := objc.SendIfResponds[GTReplayUpdateAccelerationStructureSession](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayUpdateAccelerationStructureSession creates a new GTReplayUpdateAccelerationStructureSession instance.
func NewGTReplayUpdateAccelerationStructureSession() GTReplayUpdateAccelerationStructureSession {
	class := getGTReplayUpdateAccelerationStructureSessionClass()
	rv := objc.SendIfResponds[GTReplayUpdateAccelerationStructureSession](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayUpdateAccelerationStructureSessionNoRequestID() GTReplayUpdateAccelerationStructureSession {
	instance := getGTReplayUpdateAccelerationStructureSessionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayUpdateAccelerationStructureSession{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayUpdateAccelerationStructureSessionFromID(rv)
}

func NewGTReplayUpdateAccelerationStructureSessionWithCoder(coder objectivec.IObject) GTReplayUpdateAccelerationStructureSession {
	instance := getGTReplayUpdateAccelerationStructureSessionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayUpdateAccelerationStructureSession{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayUpdateAccelerationStructureSessionFromID(rv)
}

func (g GTReplayUpdateAccelerationStructureSession) Data() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("data"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTReplayUpdateAccelerationStructureSession) SetData(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setData:"), value)
}
func (g GTReplayUpdateAccelerationStructureSession) SessionsID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("sessionsID"))
	return rv
}
func (g GTReplayUpdateAccelerationStructureSession) SetSessionsID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSessionsID:"), value)
}
