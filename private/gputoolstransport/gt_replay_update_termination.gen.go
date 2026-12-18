// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayUpdateTermination] class.
var (
	_GTReplayUpdateTerminationClass     GTReplayUpdateTerminationClass
	_GTReplayUpdateTerminationClassOnce sync.Once
)

func getGTReplayUpdateTerminationClass() GTReplayUpdateTerminationClass {
	_GTReplayUpdateTerminationClassOnce.Do(func() {
		_GTReplayUpdateTerminationClass = GTReplayUpdateTerminationClass{class: objc.GetClass("GTReplayUpdateTermination")}
	})
	return _GTReplayUpdateTerminationClass
}

// GetGTReplayUpdateTerminationClass returns the class object for GTReplayUpdateTermination.
func GetGTReplayUpdateTerminationClass() GTReplayUpdateTerminationClass {
	return getGTReplayUpdateTerminationClass()
}

type GTReplayUpdateTerminationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayUpdateTerminationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayUpdateTerminationClass) Alloc() GTReplayUpdateTermination {
	rv := objc.SendIfResponds[GTReplayUpdateTermination](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayUpdateTermination.Connection]
//   - [GTReplayUpdateTermination.SetConnection]
//   - [GTReplayUpdateTermination.Path]
//   - [GTReplayUpdateTermination.SetPath]
type GTReplayUpdateTermination struct {
	GTReplayRequest
}

// GTReplayUpdateTerminationFromID constructs a [GTReplayUpdateTermination] from an objc.ID.
func GTReplayUpdateTerminationFromID(id objc.ID) GTReplayUpdateTermination {
	return GTReplayUpdateTermination{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayUpdateTermination implements IGTReplayUpdateTermination.
var _ IGTReplayUpdateTermination = GTReplayUpdateTermination{}

// An interface definition for the [GTReplayUpdateTermination] class.
//
// # Methods
//
//   - [IGTReplayUpdateTermination.Connection]
//   - [IGTReplayUpdateTermination.SetConnection]
//   - [IGTReplayUpdateTermination.Path]
//   - [IGTReplayUpdateTermination.SetPath]
type IGTReplayUpdateTermination interface {
	IGTReplayRequest

	// Topic: Methods

	Connection() objectivec.Object
	SetConnection(value objectivec.Object)
	Path() objectivec.Object
	SetPath(value objectivec.Object)
}

// Init initializes the instance.
func (g GTReplayUpdateTermination) Init() GTReplayUpdateTermination {
	rv := objc.SendIfResponds[GTReplayUpdateTermination](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayUpdateTermination) Autorelease() GTReplayUpdateTermination {
	rv := objc.SendIfResponds[GTReplayUpdateTermination](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayUpdateTermination creates a new GTReplayUpdateTermination instance.
func NewGTReplayUpdateTermination() GTReplayUpdateTermination {
	class := getGTReplayUpdateTerminationClass()
	rv := objc.SendIfResponds[GTReplayUpdateTermination](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayUpdateTerminationNoRequestID() GTReplayUpdateTermination {
	instance := getGTReplayUpdateTerminationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayUpdateTermination{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayUpdateTerminationFromID(rv)
}

func NewGTReplayUpdateTerminationWithCoder(coder objectivec.IObject) GTReplayUpdateTermination {
	instance := getGTReplayUpdateTerminationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayUpdateTermination{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayUpdateTerminationFromID(rv)
}

func (g GTReplayUpdateTermination) Connection() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("connection"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (g GTReplayUpdateTermination) SetConnection(value objectivec.Object) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setConnection:"), value)
}
func (g GTReplayUpdateTermination) Path() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("path"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (g GTReplayUpdateTermination) SetPath(value objectivec.Object) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPath:"), value)
}
