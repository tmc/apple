// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTStashSession] class.
var (
	_GTStashSessionClass     GTStashSessionClass
	_GTStashSessionClassOnce sync.Once
)

func getGTStashSessionClass() GTStashSessionClass {
	_GTStashSessionClassOnce.Do(func() {
		_GTStashSessionClass = GTStashSessionClass{class: objc.GetClass("GTStashSession")}
	})
	return _GTStashSessionClass
}

// GetGTStashSessionClass returns the class object for GTStashSession.
func GetGTStashSessionClass() GTStashSessionClass {
	return getGTStashSessionClass()
}

type GTStashSessionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTStashSessionClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTStashSessionClass) Alloc() GTStashSession {
	rv := objc.SendIfResponds[GTStashSession](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTStashSession.EncodeWithCoder]
//   - [GTStashSession.SessionDirectory]
//   - [GTStashSession.SetSessionDirectory]
//   - [GTStashSession.SessionId]
//   - [GTStashSession.SetSessionId]
//   - [GTStashSession.InitWithCoder]
type GTStashSession struct {
	objectivec.Object
}

// GTStashSessionFromID constructs a [GTStashSession] from an objc.ID.
func GTStashSessionFromID(id objc.ID) GTStashSession {
	return GTStashSession{objectivec.Object{ID: id}}
}

// Ensure GTStashSession implements IGTStashSession.
var _ IGTStashSession = GTStashSession{}

// An interface definition for the [GTStashSession] class.
//
// # Methods
//
//   - [IGTStashSession.EncodeWithCoder]
//   - [IGTStashSession.SessionDirectory]
//   - [IGTStashSession.SetSessionDirectory]
//   - [IGTStashSession.SessionId]
//   - [IGTStashSession.SetSessionId]
//   - [IGTStashSession.InitWithCoder]
type IGTStashSession interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	SessionDirectory() foundation.NSURL
	SetSessionDirectory(value foundation.NSURL)
	SessionId() uint64
	SetSessionId(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTStashSession
}

// Init initializes the instance.
func (g GTStashSession) Init() GTStashSession {
	rv := objc.SendIfResponds[GTStashSession](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTStashSession) Autorelease() GTStashSession {
	rv := objc.SendIfResponds[GTStashSession](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTStashSession creates a new GTStashSession instance.
func NewGTStashSession() GTStashSession {
	class := getGTStashSessionClass()
	rv := objc.SendIfResponds[GTStashSession](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTStashSessionWithCoder(coder objectivec.IObject) GTStashSession {
	instance := getGTStashSessionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTStashSession{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTStashSessionFromID(rv)
}

func (g GTStashSession) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTStashSession) InitWithCoder(coder foundation.INSCoder) GTStashSession {
	rv := objc.SendIfResponds[GTStashSession](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTStashSessionClass GTStashSessionClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTStashSessionClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTStashSessionClass GTStashSessionClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTStashSessionClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTStashSession) SessionDirectory() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sessionDirectory"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (g GTStashSession) SetSessionDirectory(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSessionDirectory:"), value)
}
func (g GTStashSession) SessionId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("sessionId"))
	return rv
}
func (g GTStashSession) SetSessionId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSessionId:"), value)
}
