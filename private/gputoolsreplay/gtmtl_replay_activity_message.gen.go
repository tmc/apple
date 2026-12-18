// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplayActivityMessage] class.
var (
	_GTMTLReplayActivityMessageClass     GTMTLReplayActivityMessageClass
	_GTMTLReplayActivityMessageClassOnce sync.Once
)

func getGTMTLReplayActivityMessageClass() GTMTLReplayActivityMessageClass {
	_GTMTLReplayActivityMessageClassOnce.Do(func() {
		_GTMTLReplayActivityMessageClass = GTMTLReplayActivityMessageClass{class: objc.GetClass("GTMTLReplayActivityMessage")}
	})
	return _GTMTLReplayActivityMessageClass
}

// GetGTMTLReplayActivityMessageClass returns the class object for GTMTLReplayActivityMessage.
func GetGTMTLReplayActivityMessageClass() GTMTLReplayActivityMessageClass {
	return getGTMTLReplayActivityMessageClass()
}

type GTMTLReplayActivityMessageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplayActivityMessageClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplayActivityMessageClass) Alloc() GTMTLReplayActivityMessage {
	rv := objc.SendIfResponds[GTMTLReplayActivityMessage](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplayActivityMessage.InitWithMessage]
type GTMTLReplayActivityMessage struct {
	GTMTLReplayActivity
}

// GTMTLReplayActivityMessageFromID constructs a [GTMTLReplayActivityMessage] from an objc.ID.
func GTMTLReplayActivityMessageFromID(id objc.ID) GTMTLReplayActivityMessage {
	return GTMTLReplayActivityMessage{GTMTLReplayActivity: GTMTLReplayActivityFromID(id)}
}

// Ensure GTMTLReplayActivityMessage implements IGTMTLReplayActivityMessage.
var _ IGTMTLReplayActivityMessage = GTMTLReplayActivityMessage{}

// An interface definition for the [GTMTLReplayActivityMessage] class.
//
// # Methods
//
//   - [IGTMTLReplayActivityMessage.InitWithMessage]
type IGTMTLReplayActivityMessage interface {
	IGTMTLReplayActivity

	// Topic: Methods

	InitWithMessage(message objectivec.IObject) GTMTLReplayActivityMessage
}

// Init initializes the instance.
func (g GTMTLReplayActivityMessage) Init() GTMTLReplayActivityMessage {
	rv := objc.SendIfResponds[GTMTLReplayActivityMessage](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplayActivityMessage) Autorelease() GTMTLReplayActivityMessage {
	rv := objc.SendIfResponds[GTMTLReplayActivityMessage](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplayActivityMessage creates a new GTMTLReplayActivityMessage instance.
func NewGTMTLReplayActivityMessage() GTMTLReplayActivityMessage {
	class := getGTMTLReplayActivityMessageClass()
	rv := objc.SendIfResponds[GTMTLReplayActivityMessage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplayActivityMessageWithMessage(message objectivec.IObject) GTMTLReplayActivityMessage {
	instance := getGTMTLReplayActivityMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMessage:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayActivityMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMessage:"), message)
	return GTMTLReplayActivityMessageFromID(rv)
}

func NewGTMTLReplayActivityMessageWithType(type_ objectivec.IObject) GTMTLReplayActivityMessage {
	instance := getGTMTLReplayActivityMessageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayActivityMessage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:"), type_)
	return GTMTLReplayActivityMessageFromID(rv)
}

func (g GTMTLReplayActivityMessage) InitWithMessage(message objectivec.IObject) GTMTLReplayActivityMessage {
	rv := objc.SendIfResponds[GTMTLReplayActivityMessage](g.ID, objc.Sel("initWithMessage:"), message)
	return rv
}
