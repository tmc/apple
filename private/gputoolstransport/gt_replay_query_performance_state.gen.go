// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayQueryPerformanceState] class.
var (
	_GTReplayQueryPerformanceStateClass     GTReplayQueryPerformanceStateClass
	_GTReplayQueryPerformanceStateClassOnce sync.Once
)

func getGTReplayQueryPerformanceStateClass() GTReplayQueryPerformanceStateClass {
	_GTReplayQueryPerformanceStateClassOnce.Do(func() {
		_GTReplayQueryPerformanceStateClass = GTReplayQueryPerformanceStateClass{class: objc.GetClass("GTReplayQueryPerformanceState")}
	})
	return _GTReplayQueryPerformanceStateClass
}

// GetGTReplayQueryPerformanceStateClass returns the class object for GTReplayQueryPerformanceState.
func GetGTReplayQueryPerformanceStateClass() GTReplayQueryPerformanceStateClass {
	return getGTReplayQueryPerformanceStateClass()
}

type GTReplayQueryPerformanceStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayQueryPerformanceStateClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayQueryPerformanceStateClass) Alloc() GTReplayQueryPerformanceState {
	rv := objc.SendIfResponds[GTReplayQueryPerformanceState](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTReplayQueryPerformanceState struct {
	GTReplayRequest
}

// GTReplayQueryPerformanceStateFromID constructs a [GTReplayQueryPerformanceState] from an objc.ID.
func GTReplayQueryPerformanceStateFromID(id objc.ID) GTReplayQueryPerformanceState {
	return GTReplayQueryPerformanceState{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayQueryPerformanceState implements IGTReplayQueryPerformanceState.
var _ IGTReplayQueryPerformanceState = GTReplayQueryPerformanceState{}

// An interface definition for the [GTReplayQueryPerformanceState] class.
type IGTReplayQueryPerformanceState interface {
	IGTReplayRequest
}

// Init initializes the instance.
func (g GTReplayQueryPerformanceState) Init() GTReplayQueryPerformanceState {
	rv := objc.SendIfResponds[GTReplayQueryPerformanceState](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayQueryPerformanceState) Autorelease() GTReplayQueryPerformanceState {
	rv := objc.SendIfResponds[GTReplayQueryPerformanceState](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayQueryPerformanceState creates a new GTReplayQueryPerformanceState instance.
func NewGTReplayQueryPerformanceState() GTReplayQueryPerformanceState {
	class := getGTReplayQueryPerformanceStateClass()
	rv := objc.SendIfResponds[GTReplayQueryPerformanceState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayQueryPerformanceStateNoRequestID() GTReplayQueryPerformanceState {
	instance := getGTReplayQueryPerformanceStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayQueryPerformanceState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayQueryPerformanceStateFromID(rv)
}

func NewGTReplayQueryPerformanceStateWithCoder(coder objectivec.IObject) GTReplayQueryPerformanceState {
	instance := getGTReplayQueryPerformanceStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayQueryPerformanceState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayQueryPerformanceStateFromID(rv)
}
